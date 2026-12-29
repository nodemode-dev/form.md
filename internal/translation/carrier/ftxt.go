package carrier

import (
	"bytes"
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strings"
)

var ftxtMarks = map[string]string{"bold": "strong", "italic": "em", "underline": "underline", "strike": "strike", "link": "link"}

func str(m map[string]any, key string) string {
	s, _ := m[key].(string)
	return s
}

func dig(v any, key string) any {
	m, _ := v.(map[string]any)
	return m[key]
}

func openFTXT(data []byte) (*File, error) {
	a, err := openZip(data)
	if err != nil {
		return nil, err
	}
	_, raw, err := a.read("document.json")
	if err != nil || raw == nil {
		return nil, ErrFile
	}
	var root map[string]any
	read := func() error {
		root = nil
		d := json.NewDecoder(bytes.NewReader(raw))
		d.UseNumber()
		if d.Decode(&root) != nil || str(root, "format") != "ftxt" {
			return ErrFile
		}
		return nil
	}
	if err := read(); err != nil {
		return nil, err
	}
	f := &File{Format: "ftxt"}
	f.Units = ftxtUnits(root)
	f.save = func(out map[*Unit][]Piece, lang string) ([]byte, error) {
		at := map[int][]Piece{}
		for u, p := range out {
			at[u.part] = p
		}
		if err := read(); err != nil {
			return nil, err
		}
		for _, u := range ftxtUnits(root) {
			p, ok := at[u.part]
			if !ok {
				continue
			}
			if u.plain != nil {
				u.plain(plainText(p))
				continue
			}
			var list []any
			for _, x := range p {
				if x.Slot < 0 || x.Slot >= len(u.Slots) {
					continue
				}
				n, _ := u.Slots[x.Slot].node.(map[string]any)
				if u.Slots[x.Slot].Atom == "" {
					n = maps.Clone(n)
					n["text"] = x.Text
					if marks, _ := n["marks"].(map[string]any); str(marks, "lang") != "" && str(marks, "lang") != "zxx" && lang != "" {
						marks = maps.Clone(marks)
						marks["lang"] = lang
						n["marks"] = marks
					}
				}
				list = append(list, n)
			}
			u.content(list)
		}
		ftxtSame(root)
		if meta, ok := root["meta"].(map[string]any); ok && lang != "" {
			meta["language"] = lang
		}
		b, err := json.Marshal(root)
		if err != nil {
			return nil, err
		}
		return a.write(map[string][]byte{"document.json": b})
	}
	return f, nil
}

func ftxtSame(root map[string]any) {
	notes := map[string]string{}
	var lists []map[string]any
	var shown func(v any) string
	shown = func(v any) string {
		var lines []string
		list, _ := v.([]any)
		for _, x := range list {
			var b strings.Builder
			runs, _ := dig(x, "content").([]any)
			for _, r := range runs {
				b.WriteString(str(map[string]any{"t": dig(r, "text")}, "t"))
			}
			lines = append(lines, b.String())
		}
		return strings.Join(lines, "\n")
	}
	var walk func(v any)
	walk = func(v any) {
		switch x := v.(type) {
		case []any:
			for _, k := range x {
				walk(k)
			}
		case map[string]any:
			switch str(x, "type") {
			case "noteRef":
				notes["note:"+str(x, "id")] = str(x, "note")
			case "notes":
				lists = append(lists, x)
			case "shape":
				if inside, _ := x["content"].([]any); len(inside) > 0 {
					x["text"] = shown(inside)
				}
			}
			for _, k := range x {
				walk(k)
			}
		}
	}
	walk(root["tabs"])
	for _, b := range lists {
		entries, _ := b["entries"].([]any)
		for _, e := range entries {
			if m, ok := e.(map[string]any); ok && notes[str(m, "target")] != "" {
				m["text"] = notes[str(m, "target")]
			}
		}
	}
}

var ftxtField = regexp.MustCompile(`\{(?:PAGE|NUMPAGES)\}`)

func ftxtFields(m map[string]any) *Unit {
	u := &Unit{content: func(list []any) {
		var b strings.Builder
		for _, x := range list {
			b.WriteString(str(map[string]any{"t": dig(x, "text")}, "t"))
		}
		m["text"] = b.String()
	}}
	s, at := str(m, "text"), 0
	add := func(text, atom string) {
		if text != "" {
			x := Slot{Text: text, Marks: map[string]string{}, node: map[string]any{"text": text}}
			if atom != "" {
				x.Atom, x.Text = atom, ""
			}
			u.Slots = append(u.Slots, x)
		}
	}
	for _, x := range ftxtField.FindAllStringIndex(s, -1) {
		add(s[at:x[0]], "")
		add(s[x[0]:x[1]], "page number")
		at = x[1]
	}
	add(s[at:], "")
	return u
}

func ftxtUnits(root map[string]any) []*Unit {
	var out []*Unit
	put := func(u *Unit) {
		u.part = len(out)
		out = append(out, u)
	}
	plain := func(m map[string]any, key string, level int) {
		if s := str(m, key); strings.TrimSpace(s) != "" {
			put(&Unit{Level: level, Slots: []Slot{{Text: s}}, plain: func(v string) { m[key] = v }})
		}
	}
	plain(root, "title", 1)
	var blocks func(v any)
	paragraph := func(p map[string]any) {
		style := str(p, "style")
		u := &Unit{content: func(list []any) { p["content"] = list }}
		if strings.HasPrefix(style, "Heading") {
			u.Level = min(3, max(1, number(strings.TrimPrefix(style, "Heading"))))
		} else if style == "Title" {
			u.Level = 1
		}
		content, _ := p["content"].([]any)
		var held []map[string]any
		for _, x := range content {
			n, ok := x.(map[string]any)
			if !ok {
				continue
			}
			marks, _ := n["marks"].(map[string]any)
			switch str(n, "type") {
			case "text":
				s := Slot{Text: str(n, "text"), Marks: map[string]string{}, node: n}
				if marks["del"] != nil {
					s.Atom, s.Text = "deleted", ""
				}
				rest := map[string]any{}
				for k, v := range marks {
					name := ftxtMarks[k]
					switch {
					case name == "link":
						href, _ := v.(string)
						if href == "" {
							href = str(map[string]any{"h": dig(v, "href")}, "h")
						}
						s.Marks["link"] = href
					case name != "" && v != false && v != nil:
						s.Marks[name] = "1"
						if v != true {
							rest[k] = v
						}
					default:
						rest[k] = v
					}
				}
				look, _ := json.Marshal(rest)
				s.Look = string(look)
				if s.Atom != "" || s.Text != "" {
					u.Slots = append(u.Slots, s)
				}
			case "break":
				u.Slots = append(u.Slots, Slot{Atom: Break, node: n})
			default:
				label := map[string]string{"image": "picture", "noteRef": "note", "math": "formula", "tab": "tab", "shape": "shape"}[str(n, "type")]
				if label == "" {
					if label = str(n, "text"); label == "" {
						label = str(n, "type")
					}
				}
				u.Slots = append(u.Slots, Slot{Atom: label, node: n})
				if t := str(n, "type"); t == "noteRef" || t == "shape" {
					held = append(held, n)
				}
			}
		}
		if len(u.Slots) > 0 {
			put(u)
		}
		for _, n := range held {
			if str(n, "type") == "noteRef" {
				plain(n, "note", 0)
			} else if inside, _ := n["content"].([]any); len(inside) > 0 {
				blocks(inside)
			} else {
				plain(n, "text", 0)
			}
		}
	}
	blocks = func(v any) {
		list, _ := v.([]any)
		for _, x := range list {
			b, ok := x.(map[string]any)
			if !ok {
				continue
			}
			switch str(b, "type") {
			case "paragraph":
				paragraph(b)
			case "table":
				rows, _ := b["rows"].([]any)
				for _, r := range rows {
					cells, _ := dig(r, "cells").([]any)
					for _, c := range cells {
						blocks(dig(c, "body"))
					}
				}
			case "toc", "tableOfFigures", "index":
				plain(b, "title", 0)
				entries, _ := b["entries"].([]any)
				for _, e := range entries {
					if m, ok := e.(map[string]any); ok {
						plain(m, "text", 0)
					}
				}
			case "chart":
				plain(b, "title", 0)
				names, _ := dig(b["data"], "categories").([]any)
				for i := range names {
					if s, _ := names[i].(string); strings.TrimSpace(s) != "" {
						put(&Unit{Slots: []Slot{{Text: s}}, plain: func(v string) { names[i] = v }})
					}
				}
				series, _ := dig(b["data"], "series").([]any)
				for _, x := range series {
					if m, ok := x.(map[string]any); ok {
						plain(m, "name", 0)
					}
				}
			case "diagram":
				var items func(v any)
				items = func(v any) {
					list, _ := v.([]any)
					for _, x := range list {
						if m, ok := x.(map[string]any); ok {
							plain(m, "text", 0)
							items(m["children"])
						}
					}
				}
				items(b["items"])
			case "code", "mermaid", "notes", "bibliography":
				plain(b, "title", 0)
			default:
				blocks(b["body"])
				blocks(b["blocks"])
			}
		}
	}
	tabs, _ := root["tabs"].([]any)
	for _, t := range tabs {
		if m, ok := t.(map[string]any); ok {
			if len(tabs) > 1 {
				plain(m, "title", 2)
			}
			blocks(m["body"])
		}
	}
	sections, _ := root["sections"].([]any)
	for _, s := range sections {
		for _, kind := range []string{"headers", "footers"} {
			m, _ := dig(s, kind).(map[string]any)
			for _, k := range slices.Sorted(maps.Keys(m)) {
				if h, ok := m[k].(map[string]any); ok && ftxtField.MatchString(str(h, "text")) {
					put(ftxtFields(h))
				} else if ok {
					plain(h, "text", 0)
				}
			}
		}
	}
	return out
}
