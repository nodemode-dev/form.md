package doc

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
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
}

type TextResult struct {
	Written int
	Missing []string
	Busy    []string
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

func (r *room) setText(frag *crdt.YXmlFragment, who any, ed TextEdit) (inverse *TextEdit, found bool) {
	l := locate(frag, ed.Block)
	if l == nil {
		return nil, false
	}
	el := l.el
	if ed.Part != "" && !(ed.Part == TitlePart && el.NodeName == "toggle") {
		if !atoms[el.NodeName] {
			return nil, false
		}
		old := attrString(el, ed.Part)
		if old == ed.Text {
			return nil, true
		}
		r.doc.Transact(func(txn *crdt.Transaction) { el.SetAttributeValue(txn, ed.Part, ed.Text) }, who)
		return &TextEdit{Block: ed.Block, Part: ed.Part, Text: old}, true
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
		return nil, false
	}
	old := readNode(el).runs
	next := fromNode(&Node{Name: el.NodeName, Runs: ed.Runs})
	if sameRuns(old, next.runs) {
		return nil, true
	}
	r.doc.Transact(func(txn *crdt.Transaction) {
		if n := el.Len(); n > 0 {
			el.Delete(txn, 0, n)
		}
		writeNode(txn, el, &pmNode{name: el.NodeName, runs: next.runs})
	}, who)
	return &TextEdit{Block: ed.Block, Part: ed.Part, Runs: toRuns(old)}, true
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
	res := &TextResult{}
	err := s.withRoom(ctx, pageID, func(r *room) {
		who := &origin{user: p.UserID}
		frag := r.fragment()
		last := ""
		for _, ed := range edits {
			ed.Text = strings.ToValidUTF8(ed.Text, "")
			if !p.IsSession() && r.personIn(ed.Block) {
				res.Busy = append(res.Busy, ed.Block)
				continue
			}
			inv, found := r.setText(frag, who, ed)
			if !found {
				res.Missing = append(res.Missing, ed.Block)
				continue
			}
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
