package translation

import (
	"encoding/json"
	"hash/fnv"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/nodemode-ai/form.md/internal/doc"
	"github.com/nodemode-ai/form.md/internal/translation/tm"
)

const (
	tagOpen  = "open"
	tagClose = "close"
	tagAtom  = "atom"
	tagText  = "text"
)

type Tag struct {
	N     int            `json:"n"`
	Kind  string         `json:"kind"`
	Name  string         `json:"name,omitempty"`
	Pair  int            `json:"pair,omitempty"`
	Marks map[string]any `json:"marks,omitempty"`
	Atom  *doc.Node      `json:"atom,omitempty"`
	Text  string         `json:"text,omitempty"`
	Code  *tm.Code       `json:"code,omitempty"`
}

type piece struct {
	source string
	after  string
	tags   []Tag
}

type unit struct {
	block  string
	part   string
	pieces []piece
}

var placeholder = regexp.MustCompile(`\{([1-9]\d{0,5})\}`)

var attrParts = map[string][]string{
	"image": {"caption", "alt"}, "video": {"caption"}, "audio": {"caption"}, "button": {"label"},
}

type token struct {
	text string
	tag  *Tag
}

type group struct {
	id    int
	marks map[string]any
}

func markNames(m map[string]any) string {
	names := make([]string, 0, len(m))
	for k := range m {
		if i := strings.Index(k, "--"); i > 0 {
			k = k[:i]
		}
		names = append(names, k)
	}
	sort.Strings(names)
	return strings.Join(names, " ")
}

func appendText(out []token, s string) []token {
	for s != "" {
		at := placeholder.FindStringIndex(s)
		if at == nil {
			return append(out, token{text: s})
		}
		if at[0] > 0 {
			out = append(out, token{text: s[:at[0]]})
		}
		lit := s[at[0]:at[1]]
		out = append(out, token{tag: &Tag{Kind: tagText, Text: lit}})
		s = s[at[1]:]
	}
	return out
}

func tokens(runs []doc.Run) []token {
	var out []token
	var stack []group
	next := 1
	closeTo := func(n int) {
		for len(stack) > n {
			g := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			out = append(out, token{tag: &Tag{Kind: tagClose, Pair: g.id}})
		}
	}
	open := func(marks map[string]any) {
		if len(marks) == 0 {
			return
		}
		g := group{id: next, marks: marks}
		next++
		stack = append(stack, g)
		out = append(out, token{tag: &Tag{Kind: tagOpen, Pair: g.id, Marks: marks, Name: markNames(marks)}})
	}
	for _, r := range runs {
		if r.Atom == nil && r.Text == "" {
			continue
		}
		if r.Atom != nil {
			out = append(out, token{tag: &Tag{Kind: tagAtom, Atom: r.Atom, Name: r.Atom.Name}})
			continue
		}
		have := map[string]any{}
		keep := len(stack)
		for i, g := range stack {
			same := true
			for k, v := range g.marks {
				if w, ok := r.Marks[k]; !ok || !reflect.DeepEqual(v, w) {
					same = false
				}
			}
			if !same {
				keep = i
				break
			}
			for k, v := range g.marks {
				have[k] = v
			}
		}
		closeTo(keep)
		missing := map[string]any{}
		for k, v := range r.Marks {
			if _, ok := have[k]; !ok {
				missing[k] = v
			}
		}
		open(missing)
		out = appendText(out, r.Text)
	}
	closeTo(0)
	return out
}

func number(toks []token) string {
	var b strings.Builder
	for i, t := range toks {
		if t.tag == nil {
			b.WriteString(t.text)
			continue
		}
		b.WriteString("{" + strconv.Itoa(i+1) + "}")
	}
	return b.String()
}

func localise(text string, toks []token) (string, []Tag) {
	at := placeholder.FindAllStringSubmatchIndex(text, -1)
	if len(at) == 0 {
		return text, nil
	}
	list := make([]*Tag, len(at))
	used := map[int]bool{}
	for i, m := range at {
		n, _ := strconv.Atoi(text[m[2]:m[3]])
		list[i] = toks[n-1].tag
		if list[i].Kind == tagText {
			lit, _ := strconv.Atoi(strings.Trim(list[i].Text, "{}"))
			used[lit] = true
		}
	}
	free := 1
	var b strings.Builder
	var tags []Tag
	seen := map[int]bool{}
	last := 0
	for i, m := range at {
		t := *list[i]
		if t.Kind == tagText {
			t.N, _ = strconv.Atoi(strings.Trim(t.Text, "{}"))
		} else {
			for used[free] {
				free++
			}
			t.N = free
			used[free] = true
		}
		b.WriteString(text[last:m[0]])
		b.WriteString("{" + strconv.Itoa(t.N) + "}")
		last = m[1]
		if !seen[t.N] {
			seen[t.N] = true
			tags = append(tags, t)
		}
	}
	b.WriteString(text[last:])
	return b.String(), tags
}

func cut(text, lang string, whole bool) []tm.Piece {
	one := []tm.Piece{{Kind: tm.KindSentence, Text: text}}
	if whole {
		return one
	}
	list := tm.Split(text, lang)
	var b strings.Builder
	for _, x := range list {
		b.WriteString(x.Text + x.After)
	}
	if b.String() != text {
		return one
	}
	return list
}

func pieces(runs []doc.Run, lang string, whole bool) []piece {
	toks := tokens(runs)
	text := number(toks)
	if text == "" {
		return nil
	}
	var out []piece
	words := false
	for _, x := range cut(text, lang, whole) {
		body := strings.TrimLeft(x.Text, " \t\u00a0")
		lead := x.Text[:len(x.Text)-len(body)]
		trimmed := strings.TrimRight(body, " \t\u00a0")
		after := body[len(trimmed):] + x.After
		if lead != "" || trimmed == "" {
			if len(out) == 0 {
				if trimmed == "" {
					out = append(out, piece{after: lead + after})
					continue
				}
				out = append(out, piece{after: lead})
			} else {
				out[len(out)-1].after += lead
				if trimmed == "" {
					out[len(out)-1].after += after
					continue
				}
			}
		}
		src, tags := localise(trimmed, toks)
		if strings.TrimSpace(placeholder.ReplaceAllString(src, "")) != "" {
			words = true
		}
		out = append(out, piece{source: src, after: after, tags: tags})
	}
	if !words {
		return nil
	}
	return out
}

func plainPieces(text, lang string, whole bool) []piece {
	return pieces([]doc.Run{{Text: text}}, lang, whole)
}

func attr(n *doc.Node, key string) string {
	s, _ := n.Attrs[key].(string)
	return s
}

func units(nodes []*doc.Node, lang string, whole bool) []unit {
	var out []unit
	var walk func(n *doc.Node, owner string)
	walk = func(n *doc.Node, owner string) {
		id := attr(n, "id")
		switch {
		case n.Name == "code_block":
			return
		case doc.IsAtom(n.Name):
			if id == "" {
				return
			}
			for _, part := range attrParts[n.Name] {
				if p := plainPieces(attr(n, part), lang, whole); p != nil {
					out = append(out, unit{block: id, part: part, pieces: p})
				}
			}
			return
		case doc.IsTextblock(n.Name) || len(n.Runs) > 0:
			part := ""
			if n.Name == "toggle_title" {
				id, part = owner, doc.TitlePart
			}
			if id == "" {
				return
			}
			if p := pieces(n.Runs, lang, whole); p != nil {
				out = append(out, unit{block: id, part: part, pieces: p})
			}
			return
		}
		if id != "" {
			owner = id
		}
		for _, k := range n.Kids {
			walk(k, owner)
		}
	}
	for _, n := range nodes {
		walk(n, "")
	}
	return out
}

func spaced(lang string) bool {
	switch base(lang) {
	case "zh", "ja", "th", "lo", "km", "my":
		return false
	}
	return true
}

func between(after, src, tgt string, last bool) string {
	if last || strings.Contains(after, "\n") {
		return after
	}
	switch {
	case !spaced(tgt) && spaced(src) && strings.TrimSpace(after) == "":
		return ""
	case spaced(tgt) && !spaced(src) && after == "":
		return " "
	}
	return after
}

type part struct {
	text  string
	tags  []Tag
	after string
}

func compose(list []part, src, tgt string) []doc.Run {
	out, _ := composeSpans(list, src, tgt)
	return out
}

func composeSpans(list []part, src, tgt string) ([]doc.Run, [][2]int) {
	var out []doc.Run
	var open []group
	size := 0
	spans := make([][2]int, len(list))
	add := func(text string, atom *doc.Node) {
		if text == "" && atom == nil {
			return
		}
		if atom != nil {
			size++
			out = append(out, doc.Run{Atom: atom})
			return
		}
		size += utf8.RuneCountInString(text)
		var marks map[string]any
		for _, g := range open {
			for k, v := range g.marks {
				if marks == nil {
					marks = map[string]any{}
				}
				marks[k] = v
			}
		}
		if n := len(out); n > 0 && out[n-1].Atom == nil && len(out[n-1].Marks) == len(marks) && (len(marks) == 0 || reflect.DeepEqual(out[n-1].Marks, marks)) {
			out[n-1].Text += text
			return
		}
		out = append(out, doc.Run{Text: text, Marks: marks})
	}
	for i, x := range list {
		tags := map[string]Tag{}
		for _, t := range x.tags {
			tags[strconv.Itoa(t.N)] = t
		}
		last := 0
		spans[i][0] = size
		for _, m := range placeholder.FindAllStringSubmatchIndex(x.text, -1) {
			t, ok := tags[x.text[m[2]:m[3]]]
			if !ok {
				continue
			}
			add(x.text[last:m[0]], nil)
			last = m[1]
			switch t.Kind {
			case tagOpen:
				open = append(open, group{id: t.Pair, marks: t.Marks})
			case tagClose:
				for j := len(open) - 1; j >= 0; j-- {
					if open[j].id == t.Pair {
						open = append(open[:j], open[j+1:]...)
						break
					}
				}
			case tagAtom:
				add("", t.Atom)
			case tagText:
				add(t.Text, nil)
			}
		}
		add(x.text[last:], nil)
		spans[i][1] = size
		add(between(x.after, src, tgt, i == len(list)-1), nil)
	}
	return out, spans
}

func plain(runs []doc.Run) string {
	var b strings.Builder
	for _, r := range runs {
		b.WriteString(r.Text)
	}
	return b.String()
}

func unknown(text string, tags []Tag) string {
	have := map[string]bool{}
	for _, t := range tags {
		have["{"+strconv.Itoa(t.N)+"}"] = true
	}
	return placeholder.ReplaceAllStringFunc(text, func(m string) string {
		if have[m] {
			return m
		}
		return ""
	})
}

type mark struct {
	ID  string `json:"i"`
	Sum string `json:"s"`
}

func outline(nodes []*doc.Node) []mark {
	out := []mark{}
	for _, n := range nodes {
		if id := attr(n, "id"); id != "" {
			h := fnv.New64a()
			b, _ := json.Marshal(shape(n))
			_, _ = h.Write(b)
			out = append(out, mark{ID: id, Sum: strconv.FormatUint(h.Sum64(), 36)})
		}
	}
	return out
}

func shape(n *doc.Node) *doc.Node {
	c := &doc.Node{Name: n.Name, Attrs: map[string]any{}}
	skip := map[string]bool{}
	for _, p := range attrParts[n.Name] {
		skip[p] = true
	}
	for k, v := range n.Attrs {
		if !skip[k] && v != nil && v != "" && v != false {
			c.Attrs[k] = v
		}
	}
	for _, k := range n.Kids {
		c.Kids = append(c.Kids, shape(k))
	}
	if n.Name == "code_block" {
		c.Runs = n.Runs
	}
	return c
}

func render(n *doc.Node, owner string, texts map[string][]doc.Run) *doc.Node {
	c := &doc.Node{Name: n.Name, Attrs: map[string]any{}, Runs: n.Runs}
	for k, v := range n.Attrs {
		c.Attrs[k] = v
	}
	id := attr(n, "id")
	for _, p := range attrParts[n.Name] {
		if r, ok := texts[id+"|"+p]; ok {
			c.Attrs[p] = plain(r)
		}
	}
	switch {
	case n.Name == "toggle_title":
		if r, ok := texts[owner+"|"+doc.TitlePart]; ok {
			c.Runs = r
		}
	case n.Name != "code_block" && len(n.Kids) == 0:
		if r, ok := texts[id+"|"]; ok {
			c.Runs = r
		}
	}
	if id != "" {
		owner = id
	}
	for _, k := range n.Kids {
		c.Kids = append(c.Kids, render(k, owner, texts))
	}
	return c
}
