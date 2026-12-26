package cite

import (
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/nodemode-ai/form.md/internal/doc"
)

func rich(markup, plain string) []doc.RichRun {
	root, err := html.ParseFragment(strings.NewReader(markup), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil {
		return nil
	}
	var out []doc.RichRun
	styled := false
	add := func(s string, st doc.RichRun) {
		if s == "" {
			return
		}
		st.Text = s
		if n := len(out); n > 0 {
			last := out[n-1]
			last.Text = st.Text
			if last == st {
				out[n-1].Text += s
				return
			}
		}
		if st.Italic || st.Bold || st.Under || st.Caps || st.Shift != "" {
			styled = true
		}
		out = append(out, st)
	}
	var walk func(n *html.Node, st doc.RichRun)
	walk = func(n *html.Node, st doc.RichRun) {
		if n.Type == html.TextNode {
			add(strings.Join(strings.FieldsFunc(n.Data, func(r rune) bool { return r == '\n' || r == '\t' || r == '\r' }), " "), st)
			return
		}
		if n.Type != html.ElementNode {
			return
		}
		switch n.DataAtom {
		case atom.Script, atom.Style, atom.Template:
			return
		case atom.I, atom.Em:
			st.Italic = true
		case atom.B, atom.Strong:
			st.Bold = true
		case atom.U:
			st.Under = true
		case atom.Sup:
			st.Shift = "sup"
		case atom.Sub:
			st.Shift = "sub"
		case atom.Br:
			add(" ", st)
		}
		block := n.DataAtom == atom.Div || n.DataAtom == atom.P
		if block && len(out) > 0 && !strings.HasSuffix(out[len(out)-1].Text, " ") {
			add(" ", doc.RichRun{})
		}
		for _, a := range n.Attr {
			if a.Key != "style" {
				continue
			}
			for _, d := range strings.Split(strings.ToLower(a.Val), ";") {
				k, v, _ := strings.Cut(d, ":")
				switch strings.TrimSpace(k) + ":" + strings.TrimSpace(v) {
				case "font-style:italic", "font-style:oblique":
					st.Italic = true
				case "font-style:normal":
					st.Italic = false
				case "font-weight:bold", "font-weight:700":
					st.Bold = true
				case "font-weight:normal":
					st.Bold = false
				case "font-variant:small-caps", "font-variant-caps:small-caps":
					st.Caps = true
				case "font-variant:normal":
					st.Caps = false
				case "text-decoration:underline":
					st.Under = true
				case "vertical-align:super":
					st.Shift = "sup"
				case "vertical-align:sub":
					st.Shift = "sub"
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, st)
		}
	}
	for _, n := range root {
		walk(n, doc.RichRun{})
	}
	var all strings.Builder
	for _, r := range out {
		all.WriteString(r.Text)
	}
	if !styled || strings.Join(strings.Fields(all.String()), "") != strings.Join(strings.Fields(plain), "") {
		return nil
	}
	return out
}
