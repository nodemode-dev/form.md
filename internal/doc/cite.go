package doc

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/reearth/ygo/crdt"
)

const SchemaCitations = 1

var citationMarks = [][]byte{[]byte("\x03\x08citation"), []byte("\x03\x0cbibliography")}

func holdsCitations(update []byte) bool {
	for _, m := range citationMarks {
		if bytes.Contains(update, m) {
			return true
		}
	}
	return false
}

type RichRun struct {
	Text   string `json:"t"`
	Italic bool   `json:"i,omitempty"`
	Bold   bool   `json:"b,omitempty"`
	Under  bool   `json:"u,omitempty"`
	Caps   bool   `json:"c,omitempty"`
	Shift  string `json:"v,omitempty"`
}

type BibliographyEntry struct {
	ID   string    `json:"id"`
	Text string    `json:"text"`
	Rich []RichRun `json:"rich,omitempty"`
}

func citationRuns(el *crdt.YXmlElement) []RichRun {
	text := attrString(el, "text")
	var out []RichRun
	if raw := attrString(el, "rich"); raw != "" && json.Unmarshal([]byte(raw), &out) == nil && len(out) > 0 {
		return out
	}
	if text == "" {
		return nil
	}
	return []RichRun{{Text: text}}
}

func bibliographyEntries(el *crdt.YXmlElement) []BibliographyEntry {
	var out []BibliographyEntry
	if json.Unmarshal([]byte(attrString(el, "entries")), &out) != nil {
		return nil
	}
	for i := range out {
		if len(out[i].Rich) == 0 && out[i].Text != "" {
			out[i].Rich = []RichRun{{Text: out[i].Text}}
		}
	}
	return out
}

func (w *htmlWriter) rich(runs []RichRun) {
	for _, r := range runs {
		var tags []string
		if r.Italic {
			tags = append(tags, "i")
		}
		if r.Bold {
			tags = append(tags, "b")
		}
		if r.Under {
			tags = append(tags, "u")
		}
		if r.Shift == "sup" || r.Shift == "sub" {
			tags = append(tags, r.Shift)
		}
		for _, t := range tags {
			w.b.WriteString("<" + t + ">")
		}
		if r.Caps {
			w.b.WriteString(`<span class="cite-caps">` + esc(r.Text) + "</span>")
		} else {
			w.b.WriteString(esc(r.Text))
		}
		for i := len(tags) - 1; i >= 0; i-- {
			w.b.WriteString("</" + tags[i] + ">")
		}
	}
}

func (w *htmlWriter) citation(el *crdt.YXmlElement) {
	if w.pub != nil {
		w.open("span", "class", "citation")
	} else {
		w.open("span", "class", "citation", "contenteditable", "false")
	}
	w.rich(citationRuns(el))
	w.b.WriteString("</span>")
}

func (w *htmlWriter) bibliography(el *crdt.YXmlElement, id string) {
	if w.pub != nil {
		w.open("div", "class", "bibliography", "data-block", id)
	} else {
		w.open("div", "class", "bibliography", "data-block", id, "contenteditable", "false")
	}
	for _, e := range bibliographyEntries(el) {
		w.b.WriteString(`<p class="bibliography__entry">`)
		w.rich(e.Rich)
		w.b.WriteString("</p>")
	}
	w.b.WriteString("</div>")
}

var raised = strings.NewReplacer("0", "⁰", "1", "¹", "2", "²", "3", "³", "4", "⁴", "5", "⁵", "6", "⁶", "7", "⁷", "8", "⁸", "9", "⁹", "+", "⁺", "-", "⁻", "\u2013", "⁻", "(", "⁽", ")", "⁾")

func raise(s string) string {
	for _, r := range s {
		if !strings.ContainsRune("0123456789+-\u2013(), ", r) {
			return s
		}
	}
	return raised.Replace(s)
}

func markdownRuns(rich []RichRun) []run {
	var out []run
	for _, r := range rich {
		marks := map[string]any{}
		if r.Italic {
			marks["em"] = map[string]any{}
		}
		if r.Bold {
			marks["strong"] = map[string]any{}
		}
		text := strings.Join(strings.FieldsFunc(r.Text, func(c rune) bool { return c == '\n' || c == '\r' }), " ")
		if r.Shift == "sup" {
			text = raise(text)
		}
		out = append(out, run{text: text, marks: marks})
	}
	return out
}

func (w *mdWriter) citation(el *crdt.YXmlElement) []run {
	w.addText(attrString(el, "text"))
	return markdownRuns(citationRuns(el))
}

func (w *mdWriter) bibliography(el *crdt.YXmlElement) []string {
	var out []string
	for _, e := range bibliographyEntries(el) {
		w.addText(e.Text)
		w.blockBreak()
		line := renderRuns(markdownRuns(e.Rich), false)
		if line == "" {
			continue
		}
		if len(out) > 0 {
			out = append(out, "")
		}
		out = append(out, line)
	}
	return out
}
