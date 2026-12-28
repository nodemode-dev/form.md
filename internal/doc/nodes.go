package doc

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"strings"

	"github.com/reearth/ygo/crdt"

	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/policy"
)

const TitlePart = "title"

type TextEdit struct {
	Block string `json:"block"`
	Part  string `json:"part,omitempty"`
	Runs  []Run  `json:"runs,omitempty"`
	Text  string `json:"text,omitempty"`

	Expect *string `json:"-"`
	Keep   bool    `json:"-"`
}

type TextResult struct {
	Written int
	Missing []string
	Busy    []string
	Kept    []string
	Sums    []string
	Inverse []TextEdit
}

func IsTextblock(name string) bool { return textblocks[name] }

func IsAtom(name string) bool { return atoms[name] }

func (s *Service) PageNodes(ctx context.Context, pageID string) ([]*Node, error) {
	out := []*Node{}
	err := s.withRoom(ctx, pageID, func(r *room) {
		for _, c := range children(r.fragment()) {
			if el, ok := c.(*crdt.YXmlElement); ok {
				out = append(out, toNode(readNode(el)))
			}
		}
	})
	return out, err
}

func sameRuns(a, b []pmRun) bool {
	x, err1 := json.Marshal(toRuns(a))
	y, err2 := json.Marshal(toRuns(b))
	return err1 == nil && err2 == nil && bytes.Equal(x, y)
}

func toRuns(in []pmRun) []Run {
	return toNode(&pmNode{name: "paragraph", runs: in}).Runs
}

var filledIn = map[string][]string{
	"citation": {"text", "rich", "style", "locale", "stale"}, "math_inline": {"html"}, "mention": {"label"},
}

func AtomKey(n *Node) string {
	attrs := map[string]any{}
	for k, v := range n.Attrs {
		attrs[k] = v
	}
	for _, k := range filledIn[n.Name] {
		delete(attrs, k)
	}
	if n.Name == "citation" {
		raw, _ := attrs["items"].(string)
		var items []struct {
			ID      string `json:"id"`
			Locator string `json:"locator"`
			Label   string `json:"label"`
		}
		if json.Unmarshal([]byte(raw), &items) == nil {
			attrs["items"] = items
		}
	}
	b, _ := json.Marshal(attrs)
	return n.Name + string(b)
}

func TextSum(runs []Run) string {
	type piece struct {
		Text  string         `json:"t,omitempty"`
		Marks map[string]any `json:"m,omitempty"`
		Atom  string         `json:"x,omitempty"`
	}
	list := []piece{}
	for _, r := range runs {
		if r.Atom != nil {
			list = append(list, piece{Atom: AtomKey(r.Atom)})
			continue
		}
		if r.Text == "" {
			continue
		}
		if n := len(list); n > 0 && list[n-1].Atom == "" && (len(r.Marks) == 0 && len(list[n-1].Marks) == 0 || reflect.DeepEqual(list[n-1].Marks, r.Marks)) {
			list[n-1].Text += r.Text
			continue
		}
		list = append(list, piece{Text: r.Text, Marks: r.Marks})
	}
	b, _ := json.Marshal(list)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:12])
}

func adopt(next, old []Run) {
	used := make([]bool, len(old))
	for i, r := range next {
		if r.Atom == nil {
			continue
		}
		for k, o := range old {
			if !used[k] && o.Atom != nil && AtomKey(o.Atom) == AtomKey(r.Atom) {
				used[k], next[i].Atom = true, o.Atom
				break
			}
		}
	}
}

func (r *room) setText(frag *crdt.YXmlFragment, who any, ed TextEdit) (inverse *TextEdit, sum string, found bool) {
	l := locate(frag, ed.Block)
	if l == nil {
		return nil, "", false
	}
	el := l.el
	if ed.Part != "" && !(ed.Part == TitlePart && el.NodeName == "toggle") {
		if !atoms[el.NodeName] {
			return nil, "", false
		}
		old := attrString(el, ed.Part)
		sum := TextSum([]Run{{Text: ed.Text}})
		if old == ed.Text {
			return nil, sum, true
		}
		if ed.Expect != nil && *ed.Expect != TextSum([]Run{{Text: old}}) {
			return nil, "", true
		}
		r.doc.Transact(func(txn *crdt.Transaction) { el.SetAttributeValue(txn, ed.Part, ed.Text) }, who)
		return &TextEdit{Block: ed.Block, Part: ed.Part, Text: old}, sum, true
	}
	if ed.Part == TitlePart {
		el = nil
		for _, c := range children(l.el) {
			if t, ok := c.(*crdt.YXmlElement); ok && t.NodeName == "toggle_title" {
				el = t
				break
			}
		}
	}
	if el == nil || !textblocks[el.NodeName] {
		return nil, "", false
	}
	old := readNode(el).runs
	was := toRuns(old)
	runs := slices.Clone(ed.Runs)
	if ed.Keep {
		adopt(runs, was)
	}
	sum, before := TextSum(runs), TextSum(was)
	if ed.Expect != nil && *ed.Expect != before && sum != before {
		return nil, "", true
	}
	next := fromNode(&Node{Name: el.NodeName, Runs: runs})
	if sameRuns(old, next.runs) {
		return nil, sum, true
	}
	r.doc.Transact(func(txn *crdt.Transaction) {
		if n := el.Len(); n > 0 {
			el.Delete(txn, 0, n)
		}
		writeNode(txn, el, &pmNode{name: el.NodeName, runs: next.runs})
	}, who)
	return &TextEdit{Block: ed.Block, Part: ed.Part, Runs: was}, sum, true
}

func (s *Service) SetTexts(ctx context.Context, p *policy.Principal, pageID string, edits []TextEdit, agent *Agent) (*TextResult, error) {
	if _, err := s.pages.CanWrite(ctx, p, pageID); err != nil {
		return nil, err
	}
	for _, ed := range edits {
		n := len(ed.Text)
		for _, r := range ed.Runs {
			n += len(r.Text)
		}
		if n > 4<<20 {
			return nil, httpx.Fail(http.StatusRequestEntityTooLarge, "too_large", "a block can hold up to 4 MB of text")
		}
	}
	res := &TextResult{Sums: make([]string, len(edits))}
	err := s.withRoom(ctx, pageID, func(r *room) {
		who := &origin{user: p.UserID}
		frag := r.fragment()
		last := ""
		for i, ed := range edits {
			ed.Text = strings.ToValidUTF8(ed.Text, "")
			if !p.IsSession() && r.personIn(ed.Block) {
				res.Busy = append(res.Busy, ed.Block)
				continue
			}
			inv, sum, found := r.setText(frag, who, ed)
			if !found {
				res.Missing = append(res.Missing, ed.Block)
				continue
			}
			if sum == "" {
				res.Kept = append(res.Kept, ed.Block)
				continue
			}
			res.Sums[i] = sum
			if inv != nil {
				res.Written++
				res.Inverse = append(res.Inverse, *inv)
				last = ed.Block
			}
		}
		if agent != nil && last != "" {
			r.agentHere(agent, last)
		}
	})
	return res, err
}
