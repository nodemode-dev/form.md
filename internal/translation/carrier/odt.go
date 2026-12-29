package carrier

import (
	"regexp"
	"strconv"
	"strings"
)

var manySpaces = regexp.MustCompile(` {2,}`)

func escapeODT(s string) string {
	s = strings.ReplaceAll(escapeXML(s), "\n", " ")
	return manySpaces.ReplaceAllStringFunc(s, func(x string) string { return ` <text:s text:c="` + strconv.Itoa(len(x)-1) + `"/>` })
}

func openODT(data []byte) (*File, error) {
	a, err := openZip(data)
	if err != nil {
		return nil, err
	}
	if _, m, _ := a.read("META-INF/manifest.xml"); strings.Contains(string(m), "encryption-data") {
		return nil, ErrLocked
	}
	f := &File{Format: "odt"}
	styles := map[string]map[string]string{}
	type part struct {
		n    int
		raw  []byte
		root *el
	}
	var parts []part
	for _, name := range []string{"content.xml", "styles.xml"} {
		n, raw, err := a.read(name)
		if err != nil {
			return nil, err
		}
		if raw == nil {
			continue
		}
		root, err := parseXML(raw)
		if err != nil {
			return nil, err
		}
		parts = append(parts, part{n, raw, root})
		root.each(func(e *el) bool {
			if e.name != "style:style" {
				return true
			}
			marks := map[string]string{}
			if p := e.child("style:text-properties"); p != nil {
				if v := p.attrs["fo:font-weight"]; v == "bold" || v >= "600" && v <= "900" && len(v) == 3 {
					marks["strong"] = "1"
				}
				if v := p.attrs["fo:font-style"]; v == "italic" || v == "oblique" {
					marks["em"] = "1"
				}
				if v := p.attrs["style:text-underline-style"]; v != "" && v != "none" {
					marks["underline"] = "1"
				}
				if v := p.attrs["style:text-line-through-style"]; v != "" && v != "none" {
					marks["strike"] = "1"
				}
			}
			styles[e.attrs["style:name"]] = marks
			return false
		})
	}
	if len(parts) == 0 || a.open[parts[0].n].name != "content.xml" {
		return nil, ErrFile
	}
	for _, x := range parts {
		x.root.each(func(e *el) bool {
			if e.name == "text:tracked-changes" {
				return false
			}
			if e.name == "text:p" || e.name == "text:h" {
				if u := odtParagraph(x.raw, e, styles); u != nil {
					u.part = x.n
					f.Units = append(f.Units, u)
				}
			}
			return true
		})
	}
	f.save = func(out map[*Unit][]Piece, _ string) ([]byte, error) { return a.save(out, escapeODT, nil) }
	return f, nil
}

func odtParagraph(raw []byte, p *el, styles map[string]map[string]string) *Unit {
	u := &Unit{lo: p.ilo, hi: p.ihi}
	if p.name == "text:h" {
		u.Level = min(3, max(1, number(p.attrs["text:outline-level"])))
	}
	var walk func(e *el, pre, post string, marks map[string]string, look string)
	walk = func(e *el, pre, post string, marks map[string]string, look string) {
		text := func(s string) { u.add(Slot{Text: s, Marks: marks, Look: look, pre: pre, post: post}) }
		for _, k := range e.kids {
			switch k.name {
			case "":
				text(strings.Join(strings.FieldsFunc(k.text+"\x00", func(r rune) bool { return r == '\n' || r == '\r' || r == '\t' }), " "))
				if n := len(u.Slots) - 1; n >= 0 {
					u.Slots[n].Text = manySpaces.ReplaceAllString(strings.ReplaceAll(u.Slots[n].Text, "\x00", ""), " ")
				}
			case "text:s":
				text(strings.Repeat(" ", max(1, min(200, number(k.attrs["text:c"])))))
			case "text:span", "text:a":
				next := map[string]string{}
				for a, v := range marks {
					next[a] = v
				}
				here := look
				if k.name == "text:a" {
					next["link"] = k.attrs["xlink:href"]
				} else {
					for a, v := range styles[k.attrs["text:style-name"]] {
						next[a] = v
					}
					here += "/" + k.attrs["text:style-name"]
				}
				walk(k, pre+string(raw[k.lo:k.ilo]), string(raw[k.ihi:k.hi])+post, next, here)
			case "text:bookmark", "text:bookmark-start", "text:bookmark-end", "text:change", "text:change-start", "text:change-end", "text:soft-page-break", "text:reference-mark-start", "text:reference-mark-end":
				if len(u.Slots) == 0 {
					u.front += string(raw[k.lo:k.hi])
				} else {
					u.back += string(raw[k.lo:k.hi])
				}
			default:
				label := map[string]string{"text:line-break": Break, "text:tab": "tab", "text:note": "note", "draw:frame": "picture", "office:annotation": "comment", "office:annotation-end": "comment"}[k.name]
				if label == "" {
					if label = strings.TrimSpace(k.words()); label == "" || len(label) > 60 {
						label = "field"
					}
				}
				u.add(Slot{Atom: label, pre: pre, post: post, lo: k.lo, hi: k.hi})
			}
		}
	}
	walk(p, "", "", map[string]string{}, "")
	if len(u.Slots) == 0 {
		return nil
	}
	return u
}
