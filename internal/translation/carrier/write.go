package carrier

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	Para   = "p"
	Head   = "h"
	Quote  = "quote"
	Code   = "code"
	Item   = "li"
	Table  = "table"
	Rule   = "rule"
	Figure = "picture"
	NewDoc = "new"

	bodyWidth = 468
)

type Run struct {
	Text  string
	Marks map[string]string
	Break bool
	Math  bool
}

type Cell struct {
	Runs   []Run
	Header bool
	Span   int
}

type Picture struct {
	Data   []byte
	Type   string
	Alt    string
	W, H   int
	Shown  int
	Source string
}

type Block struct {
	Kind    string
	Level   int
	List    string
	Checked bool
	Start   int
	Runs    []Run
	Rows    [][]Cell
	Picture *Picture
}

type Paper struct {
	Title  string
	Lang   string
	Author string
	At     time.Time
	Blocks []Block
}

var Writes = []string{"ftxt", "docx", "dotx", "odt", "rtf", "txt", "html", "md", "epub"}

var mimes = map[string]string{
	"ftxt": "application/x-formtxt",
	"docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	"dotx": "application/vnd.openxmlformats-officedocument.wordprocessingml.template",
	"odt":  "application/vnd.oasis.opendocument.text",
	"rtf":  "application/rtf",
	"txt":  "text/plain; charset=utf-8",
	"md":   "text/markdown; charset=utf-8",
	"html": "text/html; charset=utf-8",
	"epub": "application/epub+zip",
}

func Mime(format string) string { return mimes[format] }

func Write(format string, p Paper) ([]byte, error) {
	switch format {
	case "ftxt":
		return p.ftxt()
	case "docx", "dotx":
		return p.docx(format == "dotx")
	case "odt":
		return p.odt()
	case "rtf":
		return p.rtf(), nil
	case "txt":
		return p.txt(), nil
	case "md":
		return p.md(), nil
	case "html":
		return p.html(), nil
	case "epub":
		return p.epub()
	}
	return nil, ErrFormat
}

func place(z *zip.Writer, h zip.FileHeader, data []byte) error {
	raw := data
	if h.Method != zip.Store {
		var b bytes.Buffer
		w, err := flate.NewWriter(&b, flate.BestCompression)
		if err != nil {
			return err
		}
		if _, err := w.Write(data); err != nil {
			return err
		}
		if err := w.Close(); err != nil {
			return err
		}
		raw, h.Method = b.Bytes(), zip.Deflate
	}
	h.CRC32, h.CompressedSize64, h.UncompressedSize64 = crc32.ChecksumIEEE(data), uint64(len(raw)), uint64(len(data))
	w, err := z.CreateRaw(&h)
	if err != nil {
		return err
	}
	_, err = w.Write(raw)
	return err
}

func pack(first string, list []entry, stored map[string]bool) ([]byte, error) {
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	if first != "" {
		list = append([]entry{{"mimetype", []byte(first)}}, list...)
	}
	for _, e := range list {
		h := zip.FileHeader{Name: e.name, Method: zip.Deflate}
		if e.name == "mimetype" || stored[e.name] {
			h.Method = zip.Store
		}
		if err := place(z, h, e.data); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func (x *Picture) ext() string {
	return map[string]string{"image/png": "png", "image/jpeg": "jpg", "image/gif": "gif", "image/webp": "webp", "image/svg+xml": "svg"}[x.Type]
}

func (x *Picture) size() (float64, float64) {
	w, h := float64(x.W)*0.75, float64(x.H)*0.75
	if w <= 0 || h <= 0 {
		return 240, 180
	}
	if x.Shown > 0 {
		w, h = float64(x.Shown)*0.75, h*float64(x.Shown)*0.75/w
	}
	if w > bodyWidth {
		w, h = bodyWidth, h*bodyWidth/w
	}
	if h > 600 {
		w, h = w*600/h, 600
	}
	return w, h
}

func fixed(v float64) string { return strconv.FormatFloat(v, 'f', 1, 64) }

func token(prefix string) string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return prefix + hex.EncodeToString(b)
}

func words(runs []Run) string {
	var b strings.Builder
	for _, r := range runs {
		if r.Break {
			b.WriteByte('\n')
		}
		b.WriteString(r.Text)
	}
	return b.String()
}

type counter struct {
	n    [9]int
	last bool
}

func (c *counter) next(b Block) string {
	if b.Kind != Item {
		c.last = false
		return ""
	}
	if !c.last {
		c.n = [9]int{}
	}
	c.last = true
	l := min(8, b.Level)
	for i := l + 1; i < 9; i++ {
		c.n[i] = 0
	}
	switch b.List {
	case "number":
		if c.n[l] == 0 && b.Start > 1 {
			c.n[l] = b.Start - 1
		}
		c.n[l]++
		return strconv.Itoa(c.n[l]) + "."
	case "check":
		if b.Checked {
			return "\u2611"
		}
		return "\u2610"
	}
	return "\u2022"
}

func (p Paper) txt() []byte {
	var out strings.Builder
	var c counter
	list := false
	for _, b := range p.Blocks {
		mark := c.next(b)
		if out.Len() > 0 && !(list && b.Kind == Item) {
			out.WriteByte('\n')
		}
		list = b.Kind == Item
		switch b.Kind {
		case Item:
			pad := strings.Repeat("  ", b.Level)
			out.WriteString(pad + mark + " " + strings.ReplaceAll(words(b.Runs), "\n", "\n"+pad+"   "))
		case Quote:
			out.WriteString("    " + strings.ReplaceAll(words(b.Runs), "\n", "\n    "))
		case Table:
			for i, r := range b.Rows {
				var cells []string
				for _, x := range r {
					cells = append(cells, strings.ReplaceAll(words(x.Runs), "\n", " "))
				}
				if i > 0 {
					out.WriteByte('\n')
				}
				out.WriteString(strings.Join(cells, "\t"))
			}
		case Rule:
			out.WriteString("---")
		case Figure:
			out.WriteString("[" + b.Picture.Alt + "]")
		case NewDoc:
			continue
		default:
			out.WriteString(words(b.Runs))
		}
		out.WriteByte('\n')
	}
	return []byte(out.String())
}

func runsHTML(runs []Run) string {
	tags := []struct{ mark, tag string }{{"strong", "strong"}, {"em", "em"}, {"underline", "u"}, {"strike", "s"}, {"code", "code"}}
	var b strings.Builder
	for _, r := range runs {
		if r.Break {
			b.WriteString("<br/>")
			continue
		}
		s := escapeXML(r.Text)
		for _, t := range tags {
			if r.Marks[t.mark] != "" {
				s = "<" + t.tag + ">" + s + "</" + t.tag + ">"
			}
		}
		if h := r.Marks["link"]; h != "" {
			s = `<a href="` + attrXML(h) + `">` + s + "</a>"
		}
		b.WriteString(s)
	}
	return b.String()
}

func attrXML(s string) string { return strings.ReplaceAll(escapeXML(s), `"`, "&quot;") }

func bodyHTML(blocks []Block, picture func(*Picture) string) string {
	var b strings.Builder
	var open []string
	shut := func(n int) {
		for len(open) > n {
			b.WriteString("</li></" + open[len(open)-1] + ">\n")
			open = open[:len(open)-1]
		}
	}
	for _, x := range blocks {
		if x.Kind != Item {
			shut(0)
		}
		switch x.Kind {
		case Item:
			tag, start := "ul", ""
			if x.List == "number" {
				tag = "ol"
				if x.Start > 1 {
					start = ` start="` + strconv.Itoa(x.Start) + `"`
				}
			}
			level := min(x.Level, len(open))
			shut(level + 1)
			if len(open) == level+1 && open[level] != tag {
				shut(level)
			}
			if len(open) == level {
				b.WriteString("<" + tag + start + "><li>")
				open = append(open, tag)
			} else {
				b.WriteString("</li><li>")
			}
			if x.List == "check" {
				c := counter{}
				b.WriteString(c.next(x) + " ")
			}
			b.WriteString(runsHTML(x.Runs))
		case Head:
			h := "h" + strconv.Itoa(max(1, min(6, x.Level)))
			b.WriteString("<" + h + ">" + runsHTML(x.Runs) + "</" + h + ">\n")
		case Quote:
			b.WriteString("<blockquote><p>" + runsHTML(x.Runs) + "</p></blockquote>\n")
		case Code:
			b.WriteString("<pre><code>" + escapeXML(words(x.Runs)) + "</code></pre>\n")
		case Rule:
			b.WriteString("<hr/>\n")
		case Figure:
			w, _ := x.Picture.size()
			b.WriteString(`<p><img src="` + picture(x.Picture) + `" alt="` + attrXML(x.Picture.Alt) + `" width="` + strconv.Itoa(int(w/0.75)) + `"/></p>` + "\n")
		case Table:
			b.WriteString("<table>\n")
			for _, r := range x.Rows {
				b.WriteString("<tr>")
				for _, c := range r {
					tag, span := "td", ""
					if c.Header {
						tag = "th"
					}
					if c.Span > 1 {
						span = ` colspan="` + strconv.Itoa(c.Span) + `"`
					}
					b.WriteString("<" + tag + span + ">" + runsHTML(c.Runs) + "</" + tag + ">")
				}
				b.WriteString("</tr>\n")
			}
			b.WriteString("</table>\n")
		case Para:
			b.WriteString("<p>" + runsHTML(x.Runs) + "</p>\n")
		}
	}
	shut(0)
	return b.String()
}

const paperCSS = `body{font-family:serif;line-height:1.5;max-width:42em;margin:2em auto;padding:0 1em}img{max-width:100%;height:auto}table{border-collapse:collapse}td,th{border:1px solid;padding:.3em .6em;text-align:start;vertical-align:top}pre{overflow:auto;white-space:pre-wrap}blockquote{margin-inline:2em}`

func (p Paper) dir() string {
	switch l, _, _ := strings.Cut(strings.ToLower(p.Lang), "-"); l {
	case "ar", "he", "fa", "ur", "yi", "ps", "sd", "ug", "dv":
		return "rtl"
	}
	return "ltr"
}

func (p Paper) html() []byte {
	body := bodyHTML(p.Blocks, func(x *Picture) string {
		return "data:" + x.Type + ";base64," + base64.StdEncoding.EncodeToString(x.Data)
	})
	return []byte("<!DOCTYPE html>\n<html lang=\"" + attrXML(p.Lang) + `" dir="` + p.dir() + "\">\n<head>\n<meta charset=\"utf-8\"/>\n<meta name=\"viewport\" content=\"width=device-width\"/>\n<title>" + escapeXML(p.Title) + "</title>\n<style>" + paperCSS + "</style>\n</head>\n<body>\n" + body + "</body>\n</html>\n")
}

func (p Paper) epub() ([]byte, error) {
	var parts [][]Block
	var names []string
	for _, b := range p.Blocks {
		if len(parts) == 0 || b.Kind == NewDoc || b.Kind == Head && b.Level == 1 && len(parts[len(parts)-1]) > 0 {
			parts, names = append(parts, nil), append(names, "")
		}
		if b.Kind == NewDoc {
			continue
		}
		n := len(parts) - 1
		parts[n] = append(parts[n], b)
		if names[n] == "" && b.Kind == Head {
			names[n] = strings.ReplaceAll(words(b.Runs), "\n", " ")
		}
	}
	var list []entry
	stored := map[string]bool{}
	manifest, spine, nav := "", "", ""
	seen := map[string]bool{}
	picture := func(x *Picture) string {
		sum := sha256.Sum256(x.Data)
		name := "media/" + hex.EncodeToString(sum[:10]) + "." + x.ext()
		if !seen[name] {
			seen[name] = true
			list = append(list, entry{"OEBPS/" + name, x.Data})
			stored["OEBPS/"+name] = true
			manifest += `<item id="m` + strconv.Itoa(len(seen)) + `" href="` + name + `" media-type="` + x.Type + `"/>`
		}
		return name
	}
	head := `<?xml version="1.0" encoding="utf-8"?>` + "\n" + `<!DOCTYPE html>` + "\n" + `<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops" lang="` + attrXML(p.Lang) + `" xml:lang="` + attrXML(p.Lang) + `" dir="` + p.dir() + `"><head><title>`
	for i, x := range parts {
		if len(x) == 0 {
			continue
		}
		file := fmt.Sprintf("part%03d.xhtml", i+1)
		title := names[i]
		if title == "" {
			title = p.Title
		}
		list = append(list, entry{"OEBPS/" + file, []byte(head + escapeXML(title) + `</title><link rel="stylesheet" href="style.css"/></head><body>` + "\n" + bodyHTML(x, picture) + "</body></html>\n")})
		id := "p" + strconv.Itoa(i+1)
		manifest += `<item id="` + id + `" href="` + file + `" media-type="application/xhtml+xml"/>`
		spine += `<itemref idref="` + id + `"/>`
		nav += `<li><a href="` + file + `">` + escapeXML(title) + `</a></li>`
	}
	if nav == "" {
		return nil, ErrFile
	}
	dir := ""
	if p.dir() == "rtl" {
		dir = ` page-progression-direction="rtl"`
	}
	opf := `<?xml version="1.0" encoding="utf-8"?>` + "\n" + `<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="id" xml:lang="` + attrXML(p.Lang) + `"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:identifier id="id">urn:uuid:` + uuid() + `</dc:identifier><dc:title>` + escapeXML(p.Title) + `</dc:title><dc:language>` + escapeXML(p.Lang) + `</dc:language><dc:creator>` + escapeXML(p.Author) + `</dc:creator><meta property="dcterms:modified">` + p.At.UTC().Format("2006-01-02T15:04:05Z") + `</meta></metadata><manifest><item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/><item id="css" href="style.css" media-type="text/css"/>` + manifest + `</manifest><spine` + dir + `>` + spine + `</spine></package>`
	list = append([]entry{
		{"META-INF/container.xml", []byte(`<?xml version="1.0" encoding="utf-8"?><container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`)},
		{"OEBPS/content.opf", []byte(opf)},
		{"OEBPS/nav.xhtml", []byte(head + escapeXML(p.Title) + `</title></head><body><nav epub:type="toc"><ol>` + nav + `</ol></nav></body></html>`)},
		{"OEBPS/style.css", []byte(paperCSS)},
	}, list...)
	return pack(mimes["epub"], list, stored)
}

func uuid() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	h := hex.EncodeToString(b)
	return h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

type obj = map[string]any

func runsFTXT(runs []Run) []obj {
	out := []obj{}
	for _, r := range runs {
		switch {
		case r.Break:
			out = append(out, obj{"type": "break"})
		case r.Math:
			out = append(out, obj{"type": "math", "latex": r.Text})
		case r.Text != "":
			n := obj{"type": "text", "text": r.Text}
			marks := obj{}
			for from, to := range map[string]string{"strong": "bold", "em": "italic", "strike": "strike", "code": "code", "underline": "underline"} {
				if r.Marks[from] != "" {
					marks[to] = true
				}
			}
			if h := r.Marks["link"]; h != "" {
				marks["link"] = h
			}
			if len(marks) > 0 {
				n["marks"] = marks
			}
			out = append(out, n)
		}
	}
	return out
}

func (p Paper) ftxt() ([]byte, error) {
	sec := token("sec_")
	style := func(name, base string, run, para obj) obj {
		s := obj{"type": "paragraph", "name": name, "basedOn": nil, "next": "Normal", "run": run, "para": para}
		if base != "" {
			s["basedOn"] = base
		}
		return s
	}
	heading := func(n int, size, before float64) obj {
		return style("Heading "+strconv.Itoa(n), "Normal", obj{"size": size, "bold": true}, obj{"spaceBefore": before, "spaceAfter": 6, "keepWithNext": true, "outlineLevel": n})
	}
	styles := obj{
		"Normal":   style("Normal", "", obj{"font": "Inter", "size": 11, "color": "#1d1d1f"}, obj{"spaceBefore": 0, "spaceAfter": 8, "lineSpacing": 1.3, "align": "left"}),
		"Title":    style("Title", "Normal", obj{"size": 26, "bold": true}, obj{"spaceAfter": 10}),
		"Subtitle": style("Subtitle", "Normal", obj{"size": 13, "color": "#4a4a4f"}, obj{"spaceAfter": 8}),
		"Quote":    style("Quote", "Normal", obj{"italic": true}, obj{"indentLeft": 24, "indentRight": 24}),
		"Heading1": heading(1, 20, 18), "Heading2": heading(2, 16, 14), "Heading3": heading(3, 13, 12),
		"Heading4": heading(4, 12, 10), "Heading5": heading(5, 11, 10), "Heading6": heading(6, 11, 10),
	}
	media := obj{}
	var files []entry
	stored := map[string]bool{}
	paragraph := func(style string, runs []obj) obj {
		x := obj{"type": "paragraph", "id": token("p_"), "style": style, "section": sec, "content": runs}
		if p.dir() == "rtl" {
			x["props"] = obj{"dir": "rtl", "align": "right"}
		}
		return x
	}
	var tabs []obj
	var body []obj
	fresh := func(title string) {
		body = []obj{}
		tabs = append(tabs, obj{"id": token("tab_"), "title": title, "parent": nil})
	}
	flush := func() {
		if len(tabs) > 0 {
			if len(body) == 0 {
				body = append(body, paragraph("Normal", []obj{}))
			}
			tabs[len(tabs)-1]["body"] = body
		}
	}
	for i, b := range p.Blocks {
		if b.Kind == NewDoc {
			flush()
			fresh(words(b.Runs))
			continue
		}
		if len(tabs) == 0 {
			fresh("Tab 1")
		}
		switch b.Kind {
		case Head:
			name := "Heading" + strconv.Itoa(max(1, min(6, b.Level)))
			if i <= 1 && b.Level == 1 {
				name = "Title"
			}
			body = append(body, paragraph(name, runsFTXT(b.Runs)))
		case Quote:
			body = append(body, paragraph("Quote", runsFTXT(b.Runs)))
		case Item:
			x := paragraph("Normal", runsFTXT(b.Runs))
			list := obj{"kind": b.List, "level": min(8, b.Level)}
			if b.List == "check" {
				list["checked"] = b.Checked
			}
			if b.Start > 1 {
				list["start"] = b.Start
			}
			x["list"] = list
			body = append(body, x)
		case Code:
			body = append(body, obj{"type": "code", "id": token("p_"), "text": words(b.Runs)})
		case Rule:
			x := paragraph("Normal", []obj{})
			x["props"] = obj{"border": "bottom"}
			body = append(body, x)
		case Figure:
			sum := sha256.Sum256(b.Picture.Data)
			name := hex.EncodeToString(sum[:10]) + "." + b.Picture.ext()
			if media[name] == nil {
				media[name] = obj{"type": b.Picture.Type, "bytes": len(b.Picture.Data), "width": b.Picture.W, "height": b.Picture.H}
				files = append(files, entry{"media/" + name, b.Picture.Data})
				stored["media/"+name] = true
			}
			w, h := b.Picture.size()
			body = append(body, paragraph("Normal", []obj{{"type": "image", "media": name, "width": w, "height": h, "alt": b.Picture.Alt}}))
		case Table:
			columns := 0
			for _, r := range b.Rows {
				n := 0
				for _, c := range r {
					n += max(1, c.Span)
				}
				columns = max(columns, n)
			}
			if columns == 0 {
				continue
			}
			widths := make([]float64, columns)
			for k := range widths {
				widths[k] = float64(int(bodyWidth / columns))
			}
			rows := []obj{}
			for _, r := range b.Rows {
				cells := []obj{}
				for _, c := range r {
					cell := obj{"body": []obj{paragraph("Normal", runsFTXT(c.Runs))}}
					if c.Header {
						cell["header"] = true
					}
					if c.Span > 1 {
						cell["colspan"] = c.Span
					}
					cells = append(cells, cell)
				}
				rows = append(rows, obj{"cells": cells})
			}
			body = append(body, obj{"type": "table", "id": token("t_"), "columns": widths, "rows": rows}, paragraph("Normal", []obj{}))
		default:
			body = append(body, paragraph("Normal", runsFTXT(b.Runs)))
		}
	}
	if len(tabs) == 0 {
		fresh("Tab 1")
	}
	flush()
	margins := obj{"top": 72, "right": 72, "bottom": 72, "left": 72, "header": 36, "footer": 36, "gutter": 0}
	at := float64(p.At.Unix())
	title := p.Title
	if utf8.RuneCountInString(title) > 200 {
		title = string([]rune(title)[:200])
	}
	document := obj{
		"format": "ftxt", "formatVersion": 1, "id": token("d_"), "title": title,
		"meta":     obj{"author": p.Author, "created": at, "modified": at, "subject": "", "keywords": []string{}, "language": p.Lang},
		"settings": obj{"pageless": false, "defaultTab": 36, "trackChanges": false}, "styles": styles, "numbering": obj{},
		"sections": []obj{{"id": sec, "page": obj{"size": "letter", "width": 612, "height": 792, "orientation": "portrait"}, "margins": margins, "columns": obj{"count": 1, "gap": 36}, "headers": obj{}, "footers": obj{}, "titlePage": false, "start": "nextPage"}},
		"tabs":     tabs, "notes": obj{"footnotes": obj{}, "endnotes": obj{}}, "comments": obj{}, "media": media,
	}
	b, err := json.Marshal(document)
	if err != nil {
		return nil, err
	}
	return pack(mimes["ftxt"], append([]entry{{"document.json", b}}, files...), stored)
}

func (p Paper) docx(template bool) ([]byte, error) {
	var b strings.Builder
	rels, types := "", ""
	links := map[string]string{}
	shown := map[string]string{}
	var files []entry
	stored := map[string]bool{}
	run := func(r Run) string {
		if r.Break {
			return "<w:r><w:br/></w:r>"
		}
		pr := ""
		link := r.Marks["link"]
		if link != "" {
			pr += `<w:rStyle w:val="Hyperlink"/>`
		}
		if r.Marks["code"] != "" {
			pr += `<w:rFonts w:ascii="Consolas" w:hAnsi="Consolas" w:cs="Consolas"/>`
		}
		for _, x := range []struct{ mark, tag string }{{"strong", `<w:b/><w:bCs/>`}, {"em", `<w:i/><w:iCs/>`}, {"strike", `<w:strike/>`}} {
			if r.Marks[x.mark] != "" {
				pr += x.tag
			}
		}
		if r.Marks["underline"] != "" {
			pr += `<w:u w:val="single"/>`
		}
		if p.dir() == "rtl" {
			pr += `<w:rtl/>`
		}
		if pr != "" {
			pr = "<w:rPr>" + pr + "</w:rPr>"
		}
		s := "<w:r>" + pr + `<w:t xml:space="preserve">` + escapeXML(r.Text) + "</w:t></w:r>"
		if link != "" {
			if links[link] == "" {
				links[link] = "rL" + strconv.Itoa(len(links)+1)
				rels += `<Relationship Id="` + links[link] + `" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/hyperlink" Target="` + attrXML(link) + `" TargetMode="External"/>`
			}
			s = `<w:hyperlink r:id="` + links[link] + `">` + s + "</w:hyperlink>"
		}
		return s
	}
	para := func(style, extra string, runs []Run) string {
		pr := ""
		if style != "" {
			pr = `<w:pStyle w:val="` + style + `"/>`
		}
		if p.dir() == "rtl" {
			if strings.HasPrefix(extra, "<w:ind") {
				extra = "<w:bidi/>" + extra
			} else {
				extra += "<w:bidi/>"
			}
		}
		pr += extra
		if pr != "" {
			pr = "<w:pPr>" + pr + "</w:pPr>"
		}
		s := "<w:p>" + pr
		for _, r := range runs {
			s += run(r)
		}
		return s + "</w:p>"
	}
	nums := ""
	numbers := 0
	numbered := false
	pictures := 0
	for i, x := range p.Blocks {
		if x.Kind != Item {
			numbered = false
		}
		switch x.Kind {
		case Head:
			name := "Heading" + strconv.Itoa(max(1, min(6, x.Level)))
			if i <= 1 && x.Level == 1 {
				name = "Title"
			}
			b.WriteString(para(name, "", x.Runs))
		case Quote:
			b.WriteString(para("Quote", "", x.Runs))
		case Code:
			for _, line := range strings.Split(words(x.Runs), "\n") {
				b.WriteString(para("Code", "", []Run{{Text: line}}))
			}
		case Item:
			id := 1
			runs := x.Runs
			if x.List == "check" {
				id = 0
				c := counter{}
				runs = append([]Run{{Text: c.next(x) + " "}}, runs...)
			}
			if x.List == "number" {
				if !numbered || x.Start > 0 && x.Level == 0 {
					numbers++
					start := max(1, x.Start)
					nums += fmt.Sprintf(`<w:num w:numId="%d"><w:abstractNumId w:val="1"/><w:lvlOverride w:ilvl="0"><w:startOverride w:val="%d"/></w:lvlOverride></w:num>`, numbers+1, start)
				}
				numbered = true
				id = numbers + 1
			}
			level := min(8, x.Level)
			if id == 0 {
				b.WriteString(para("", fmt.Sprintf(`<w:ind w:left="%d" w:hanging="360"/>`, 720+360*level), runs))
			} else {
				b.WriteString(para("", fmt.Sprintf(`<w:numPr><w:ilvl w:val="%d"/><w:numId w:val="%d"/></w:numPr>`, level, id), runs))
			}
		case Rule:
			b.WriteString(para("", `<w:pBdr><w:bottom w:val="single" w:sz="6" w:space="1" w:color="C8C8CC"/></w:pBdr>`, nil))
		case NewDoc:
			if i > 0 {
				b.WriteString(`<w:p><w:r><w:br w:type="page"/></w:r></w:p>`)
			}
		case Figure:
			sum := sha256.Sum256(x.Picture.Data)
			key := hex.EncodeToString(sum[:10])
			ext := x.Picture.ext()
			if ext == "webp" || ext == "svg" || ext == "" {
				b.WriteString(para("", "", []Run{{Text: "[" + x.Picture.Alt + "]"}}))
				continue
			}
			if shown[key] == "" {
				shown[key] = "rP" + strconv.Itoa(len(shown)+1)
				rels += `<Relationship Id="` + shown[key] + `" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/` + key + "." + ext + `"/>`
				files = append(files, entry{"word/media/" + key + "." + ext, x.Picture.Data})
				stored["word/media/"+key+"."+ext] = true
				if t := `<Default Extension="` + ext + `" ContentType="` + x.Picture.Type + `"/>`; !strings.Contains(types, t) {
					types += t
				}
			}
			pictures++
			w, h := x.Picture.size()
			fmt.Fprintf(&b, `<w:p><w:r><w:drawing><wp:inline distT="0" distB="0" distL="0" distR="0"><wp:extent cx="%d" cy="%d"/><wp:docPr id="%d" name="Picture %d" descr="%s"/><a:graphic xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:pic xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:nvPicPr><pic:cNvPr id="%d" name="Picture %d"/><pic:cNvPicPr/></pic:nvPicPr><pic:blipFill><a:blip r:embed="%s"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill><pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="%d" cy="%d"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr></pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r></w:p>`,
				int(w*12700), int(h*12700), pictures, pictures, attrXML(x.Picture.Alt), pictures, pictures, shown[key], int(w*12700), int(h*12700))
		case Table:
			b.WriteString(`<w:tbl><w:tblPr><w:tblStyle w:val="TableGrid"/><w:tblW w:w="5000" w:type="pct"/></w:tblPr><w:tblGrid>`)
			columns := 0
			for _, r := range x.Rows {
				n := 0
				for _, c := range r {
					n += max(1, c.Span)
				}
				columns = max(columns, n)
			}
			for range columns {
				fmt.Fprintf(&b, `<w:gridCol w:w="%d"/>`, 9360/columns)
			}
			b.WriteString("</w:tblGrid>")
			for _, r := range x.Rows {
				b.WriteString("<w:tr>")
				if len(r) > 0 && !slices.ContainsFunc(r, func(c Cell) bool { return !c.Header }) {
					b.WriteString("<w:trPr><w:tblHeader/></w:trPr>")
				}
				used := 0
				for _, c := range r {
					span := ""
					used += max(1, c.Span)
					if c.Span > 1 {
						span = `<w:tcPr><w:gridSpan w:val="` + strconv.Itoa(c.Span) + `"/></w:tcPr>`
					}
					runs := c.Runs
					if c.Header {
						runs = nil
						for _, q := range c.Runs {
							m := map[string]string{"strong": "1"}
							for k, v := range q.Marks {
								m[k] = v
							}
							q.Marks = m
							runs = append(runs, q)
						}
					}
					b.WriteString("<w:tc>" + span + para("", "", runs) + "</w:tc>")
				}
				for ; used < columns; used++ {
					b.WriteString("<w:tc><w:p/></w:tc>")
				}
				b.WriteString("</w:tr>")
			}
			b.WriteString("</w:tbl><w:p/>")
		default:
			b.WriteString(para("", "", x.Runs))
		}
	}
	const xmlHead = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"
	const ns = ` xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing"`
	levels := func(kind string) string {
		s := ""
		for i := range 9 {
			text := []string{"\u2022", "\u25e6", "\u25aa"}[i%3]
			format := "bullet"
			if kind == "number" {
				text, format = "%"+strconv.Itoa(i+1)+".", []string{"decimal", "lowerLetter", "lowerRoman"}[i%3]
			}
			s += fmt.Sprintf(`<w:lvl w:ilvl="%d"><w:start w:val="1"/><w:numFmt w:val="%s"/><w:lvlText w:val="%s"/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="%d" w:hanging="360"/></w:pPr></w:lvl>`, i, format, text, 720+360*i)
		}
		return s
	}
	styled := func(id, name, para, run string) string {
		return `<w:style w:type="paragraph" w:styleId="` + id + `"><w:name w:val="` + name + `"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:qFormat/><w:pPr>` + para + `</w:pPr><w:rPr>` + run + `</w:rPr></w:style>`
	}
	styles := `<w:docDefaults><w:rPrDefault><w:rPr><w:rFonts w:ascii="Calibri" w:hAnsi="Calibri" w:cs="Calibri"/><w:sz w:val="22"/><w:szCs w:val="22"/><w:lang w:val="` + attrXML(p.Lang) + `"/></w:rPr></w:rPrDefault><w:pPrDefault><w:pPr><w:spacing w:after="160" w:line="264" w:lineRule="auto"/></w:pPr></w:pPrDefault></w:docDefaults><w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/><w:qFormat/></w:style>` +
		styled("Title", "Title", `<w:spacing w:after="200"/>`, `<w:b/><w:sz w:val="52"/><w:szCs w:val="52"/>`) + styled("Quote", "Quote", `<w:ind w:left="480" w:right="480"/>`, `<w:i/>`) +
		styled("Code", "Code", `<w:spacing w:after="0"/>`, `<w:rFonts w:ascii="Consolas" w:hAnsi="Consolas" w:cs="Consolas"/><w:sz w:val="19"/>`)
	for i, size := range []int{40, 32, 26, 24, 22, 22} {
		styles += styled("Heading"+strconv.Itoa(i+1), "heading "+strconv.Itoa(i+1), fmt.Sprintf(`<w:keepNext/><w:spacing w:before="280" w:after="120"/><w:outlineLvl w:val="%d"/>`, i), fmt.Sprintf(`<w:b/><w:sz w:val="%d"/><w:szCs w:val="%d"/>`, size, size))
	}
	styles += `<w:style w:type="character" w:styleId="Hyperlink"><w:name w:val="Hyperlink"/><w:rPr><w:color w:val="0563C1"/><w:u w:val="single"/></w:rPr></w:style><w:style w:type="table" w:styleId="TableGrid"><w:name w:val="Table Grid"/><w:tblPr><w:tblBorders>`
	for _, side := range []string{"top", "left", "bottom", "right", "insideH", "insideV"} {
		styles += `<w:` + side + ` w:val="single" w:sz="4" w:space="0" w:color="A6A6A6"/>`
	}
	styles += `</w:tblBorders><w:tblCellMar><w:left w:w="108" w:type="dxa"/><w:right w:w="108" w:type="dxa"/></w:tblCellMar></w:tblPr></w:style>`
	kind := "document"
	if template {
		kind = "template"
	}
	at := p.At.UTC().Format("2006-01-02T15:04:05Z")
	list := append([]entry{
		{"[Content_Types].xml", []byte(xmlHead + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/>` + types + `<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.` + kind + `.main+xml"/><Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/><Override PartName="/word/numbering.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.numbering+xml"/><Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/></Types>`)},
		{"_rels/.rels", []byte(xmlHead + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="docProps/core.xml"/></Relationships>`)},
		{"docProps/core.xml", []byte(xmlHead + `<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:dcterms="http://purl.org/dc/terms/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"><dc:title>` + escapeXML(p.Title) + `</dc:title><dc:creator>` + escapeXML(p.Author) + `</dc:creator><dcterms:created xsi:type="dcterms:W3CDTF">` + at + `</dcterms:created><dcterms:modified xsi:type="dcterms:W3CDTF">` + at + `</dcterms:modified><dc:language>` + escapeXML(p.Lang) + `</dc:language></cp:coreProperties>`)},
		{"word/document.xml", []byte(xmlHead + `<w:document` + ns + `><w:body>` + b.String() + `<w:sectPr><w:pgSz w:w="12240" w:h="15840"/><w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440" w:header="720" w:footer="720" w:gutter="0"/></w:sectPr></w:body></w:document>`)},
		{"word/styles.xml", []byte(xmlHead + `<w:styles` + ns + `>` + styles + `</w:styles>`)},
		{"word/numbering.xml", []byte(xmlHead + `<w:numbering` + ns + `><w:abstractNum w:abstractNumId="0"><w:multiLevelType w:val="multilevel"/>` + levels("bullet") + `</w:abstractNum><w:abstractNum w:abstractNumId="1"><w:multiLevelType w:val="multilevel"/>` + levels("number") + `</w:abstractNum><w:num w:numId="1"><w:abstractNumId w:val="0"/></w:num>` + nums + `</w:numbering>`)},
		{"word/_rels/document.xml.rels", []byte(xmlHead + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/numbering" Target="numbering.xml"/>` + rels + `</Relationships>`)},
	}, files...)
	return pack("", list, stored)
}

func (p Paper) odt() ([]byte, error) {
	var b strings.Builder
	auto := map[string]string{}
	looks := ""
	var files []entry
	stored := map[string]bool{}
	manifest := ""
	run := func(r Run) string {
		if r.Break {
			return "<text:line-break/>"
		}
		props := ""
		for _, x := range []struct{ mark, attr string }{{"strong", ` fo:font-weight="bold" style:font-weight-complex="bold"`}, {"em", ` fo:font-style="italic" style:font-style-complex="italic"`}, {"underline", ` style:text-underline-style="solid" style:text-underline-width="auto" style:text-underline-color="font-color"`}, {"strike", ` style:text-line-through-style="solid"`}, {"code", ` style:font-name="Mono"`}} {
			if r.Marks[x.mark] != "" {
				props += x.attr
			}
		}
		s := strings.ReplaceAll(escapeODT(r.Text), "\t", "<text:tab/>")
		if strings.HasPrefix(s, " ") {
			s = "<text:s/>" + s[1:]
		}
		if props != "" {
			if auto[props] == "" {
				auto[props] = "T" + strconv.Itoa(len(auto)+1)
				looks += `<style:style style:name="` + auto[props] + `" style:family="text"><style:text-properties` + props + `/></style:style>`
			}
			s = `<text:span text:style-name="` + auto[props] + `">` + s + "</text:span>"
		}
		if h := r.Marks["link"]; h != "" {
			s = `<text:a xlink:type="simple" xlink:href="` + attrXML(h) + `">` + s + "</text:a>"
		}
		return s
	}
	line := func(runs []Run) string {
		s := ""
		for i, r := range runs {
			x := run(r)
			if i > 0 && strings.HasPrefix(r.Text, " ") && !strings.HasSuffix(words(runs[:i]), " ") && r.Text != "" {
				x = strings.Replace(x, "<text:s/>", " ", 1)
			}
			s += x
		}
		return s
	}
	var open []string
	shut := func(n int) {
		for len(open) > n {
			b.WriteString("</text:list-item></text:list>")
			open = open[:len(open)-1]
		}
	}
	tables := 0
	for i, x := range p.Blocks {
		if x.Kind != Item {
			shut(0)
		}
		switch x.Kind {
		case NewDoc:
			if i > 0 {
				b.WriteString(`<text:p text:style-name="NewPage"/>`)
			}
		case Head:
			if i <= 1 && x.Level == 1 {
				b.WriteString(`<text:p text:style-name="Title">` + line(x.Runs) + "</text:p>")
				continue
			}
			l := strconv.Itoa(max(1, min(6, x.Level)))
			b.WriteString(`<text:h text:style-name="Heading` + l + `" text:outline-level="` + l + `">` + line(x.Runs) + "</text:h>")
		case Quote:
			b.WriteString(`<text:p text:style-name="Quote">` + line(x.Runs) + "</text:p>")
		case Code:
			for _, s := range strings.Split(words(x.Runs), "\n") {
				b.WriteString(`<text:p text:style-name="Code">` + line([]Run{{Text: s}}) + "</text:p>")
			}
		case Item:
			name := map[string]string{"number": "Numbers", "check": "Checks"}[x.List]
			if name == "" {
				name = "Bullets"
			}
			level := min(x.Level, len(open))
			shut(level + 1)
			if len(open) == level+1 && open[level] != name {
				shut(level)
			}
			start := ""
			if x.Start > 1 {
				start = ` text:start-value="` + strconv.Itoa(x.Start) + `"`
			}
			if len(open) == level {
				b.WriteString(`<text:list text:style-name="` + name + `"><text:list-item` + start + `>`)
				open = append(open, name)
			} else {
				b.WriteString("</text:list-item><text:list-item" + start + ">")
			}
			runs := x.Runs
			if x.List == "check" {
				c := counter{}
				runs = append([]Run{{Text: c.next(x) + " "}}, runs...)
			}
			b.WriteString(`<text:p text:style-name="Item">` + line(runs) + "</text:p>")
		case Rule:
			b.WriteString(`<text:p text:style-name="Rule"/>`)
		case Figure:
			sum := sha256.Sum256(x.Picture.Data)
			name := "Pictures/" + hex.EncodeToString(sum[:10]) + "." + x.Picture.ext()
			if !stored[name] {
				stored[name] = true
				files = append(files, entry{name, x.Picture.Data})
				manifest += `<manifest:file-entry manifest:full-path="` + name + `" manifest:media-type="` + x.Picture.Type + `"/>`
			}
			w, h := x.Picture.size()
			b.WriteString(`<text:p text:style-name="Standard"><draw:frame text:anchor-type="as-char" svg:width="` + fixed(w) + `pt" svg:height="` + fixed(h) + `pt"><draw:image xlink:href="` + name + `" xlink:type="simple" xlink:show="embed" xlink:actuate="onLoad"/><svg:desc>` + escapeXML(x.Picture.Alt) + `</svg:desc></draw:frame></text:p>`)
		case Table:
			columns := 0
			for _, r := range x.Rows {
				n := 0
				for _, c := range r {
					n += max(1, c.Span)
				}
				columns = max(columns, n)
			}
			if columns == 0 {
				continue
			}
			tables++
			fmt.Fprintf(&b, `<table:table table:name="Table%d"><table:table-column table:number-columns-repeated="%d"/>`, tables, columns)
			for _, r := range x.Rows {
				b.WriteString("<table:table-row>")
				for _, c := range r {
					span, name := "", "Standard"
					if c.Span > 1 {
						span = ` table:number-columns-spanned="` + strconv.Itoa(c.Span) + `"`
					}
					if c.Header {
						name = "CellHead"
					}
					b.WriteString(`<table:table-cell table:style-name="Cell" office:value-type="string"` + span + `><text:p text:style-name="` + name + `">` + line(c.Runs) + "</text:p></table:table-cell>" + strings.Repeat("<table:covered-table-cell/>", max(0, c.Span-1)))
				}
				b.WriteString("</table:table-row>")
			}
			b.WriteString("</table:table>")
		default:
			b.WriteString(`<text:p text:style-name="Standard">` + line(x.Runs) + "</text:p>")
		}
	}
	shut(0)
	const ns = ` xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" xmlns:style="urn:oasis:names:tc:opendocument:xmlns:style:1.0" xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0" xmlns:table="urn:oasis:names:tc:opendocument:xmlns:table:1.0" xmlns:draw="urn:oasis:names:tc:opendocument:xmlns:drawing:1.0" xmlns:fo="urn:oasis:names:tc:opendocument:xmlns:xsl-fo-compatible:1.0" xmlns:svg="urn:oasis:names:tc:opendocument:xmlns:svg-compatible:1.0" xmlns:xlink="http://www.w3.org/1999/xlink" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:meta="urn:oasis:names:tc:opendocument:xmlns:meta:1.0" office:version="1.3"`
	const xmlHead = `<?xml version="1.0" encoding="UTF-8"?>` + "\n"
	para := func(name, parent, p, t string) string {
		return `<style:style style:name="` + name + `" style:family="paragraph" style:parent-style-name="` + parent + `"><style:paragraph-properties` + p + `/><style:text-properties` + t + `/></style:style>`
	}
	lang, country, _ := strings.Cut(p.Lang, "-")
	if len(country) != 2 {
		country = "none"
	}
	direction := ""
	if p.dir() == "rtl" {
		direction = ` style:writing-mode="rl-tb" fo:text-align="right"`
	}
	fonts := `<office:font-face-decls><style:font-face style:name="Sans" svg:font-family="Calibri, Carlito, sans-serif"/><style:font-face style:name="Mono" svg:font-family="Consolas, 'Liberation Mono', monospace" style:font-pitch="fixed"/></office:font-face-decls>`
	named := `<style:default-style style:family="paragraph"><style:text-properties style:font-name="Sans" fo:font-size="11pt" fo:language="` + attrXML(lang) + `" fo:country="` + attrXML(country) + `"/></style:default-style><style:style style:name="Standard" style:family="paragraph"><style:paragraph-properties fo:margin-bottom="8pt" fo:line-height="120%"` + direction + `/></style:style>` +
		para("Title", "Standard", ` fo:margin-bottom="10pt"`, ` fo:font-size="26pt" fo:font-weight="bold"`) + para("Quote", "Standard", ` fo:margin-left="24pt" fo:margin-right="24pt"`, ` fo:font-style="italic"`) + para("Code", "Standard", ` fo:margin-bottom="0pt"`, ` style:font-name="Mono" fo:font-size="9.5pt"`) + para("Item", "Standard", ` fo:margin-bottom="3pt"`, "") + para("CellHead", "Standard", "", ` fo:font-weight="bold"`)
	for i, size := range []string{"20", "16", "13", "12", "11", "11"} {
		named += `<style:style style:name="Heading` + strconv.Itoa(i+1) + `" style:display-name="Heading ` + strconv.Itoa(i+1) + `" style:family="paragraph" style:parent-style-name="Standard" style:default-outline-level="` + strconv.Itoa(i+1) + `"><style:paragraph-properties fo:margin-top="14pt" fo:margin-bottom="6pt" fo:keep-with-next="always"/><style:text-properties fo:font-size="` + size + `pt" fo:font-weight="bold"/></style:style>`
	}
	list := func(name string) string {
		s := `<text:list-style style:name="` + name + `">`
		for i := 1; i <= 9; i++ {
			at := `<style:list-level-properties text:list-level-position-and-space-mode="label-alignment"><style:list-level-label-alignment text:label-followed-by="listtab" fo:text-indent="-18pt" fo:margin-left="` + strconv.Itoa(18+18*i) + `pt"/></style:list-level-properties>`
			switch name {
			case "Numbers":
				s += `<text:list-level-style-number text:level="` + strconv.Itoa(i) + `" style:num-format="` + []string{"1", "a", "i"}[(i-1)%3] + `" style:num-suffix=".">` + at + `</text:list-level-style-number>`
			case "Checks":
				s += `<text:list-level-style-number text:level="` + strconv.Itoa(i) + `" style:num-format="">` + at + `</text:list-level-style-number>`
			default:
				s += `<text:list-level-style-bullet text:level="` + strconv.Itoa(i) + `" text:bullet-char="` + "\u2022" + `">` + at + `</text:list-level-style-bullet>`
			}
		}
		return s + `</text:list-style>`
	}
	automatic := `<style:style style:name="NewPage" style:family="paragraph" style:parent-style-name="Standard"><style:paragraph-properties fo:break-before="page"/></style:style><style:style style:name="Rule" style:family="paragraph" style:parent-style-name="Standard"><style:paragraph-properties fo:border-bottom="0.5pt solid #c8c8cc"/></style:style><style:style style:name="Cell" style:family="table-cell"><style:table-cell-properties fo:border="0.5pt solid #a6a6a6" fo:padding="4pt"/></style:style>` + looks + list("Bullets") + list("Numbers") + list("Checks")
	return pack(mimes["odt"], append([]entry{
		{"content.xml", []byte(xmlHead + `<office:document-content` + ns + `>` + fonts + `<office:automatic-styles>` + automatic + `</office:automatic-styles><office:body><office:text>` + b.String() + `</office:text></office:body></office:document-content>`)},
		{"styles.xml", []byte(xmlHead + `<office:document-styles` + ns + `>` + fonts + `<office:styles>` + named + `</office:styles><office:automatic-styles><style:page-layout style:name="Page"><style:page-layout-properties fo:page-width="612pt" fo:page-height="792pt" fo:margin="72pt"/></style:page-layout></office:automatic-styles><office:master-styles><style:master-page style:name="Standard" style:page-layout-name="Page"/></office:master-styles></office:document-styles>`)},
		{"meta.xml", []byte(xmlHead + `<office:document-meta` + ns + `><office:meta><dc:title>` + escapeXML(p.Title) + `</dc:title><dc:creator>` + escapeXML(p.Author) + `</dc:creator><dc:date>` + p.At.UTC().Format("2006-01-02T15:04:05") + `</dc:date><dc:language>` + escapeXML(p.Lang) + `</dc:language></office:meta></office:document-meta>`)},
		{"META-INF/manifest.xml", []byte(xmlHead + `<manifest:manifest xmlns:manifest="urn:oasis:names:tc:opendocument:xmlns:manifest:1.0" manifest:version="1.3"><manifest:file-entry manifest:full-path="/" manifest:version="1.3" manifest:media-type="` + mimes["odt"] + `"/><manifest:file-entry manifest:full-path="content.xml" manifest:media-type="text/xml"/><manifest:file-entry manifest:full-path="styles.xml" manifest:media-type="text/xml"/><manifest:file-entry manifest:full-path="meta.xml" manifest:media-type="text/xml"/>` + manifest + `</manifest:manifest>`)},
	}, files...), stored)
}

func (p Paper) rtf() []byte {
	var b strings.Builder
	b.WriteString(`{\rtf1\ansi\ansicpg1252\deff0{\fonttbl{\f0\fswiss Calibri;}{\f1\fmodern Consolas;}}{\colortbl;\red5\green99\blue193;}{\info{\title ` + escapeRTF(p.Title) + `}{\author ` + escapeRTF(p.Author) + "}}\\paperw12240\\paperh15840\\margl1440\\margr1440\\margt1440\\margb1440\\f0\\fs22\n")
	run := func(r Run) string {
		if r.Break {
			return `\line `
		}
		s := ""
		for _, x := range []struct{ mark, word string }{{"strong", `\b`}, {"em", `\i`}, {"underline", `\ul`}, {"strike", `\strike`}, {"code", `\f1`}} {
			if r.Marks[x.mark] != "" {
				s += x.word
			}
		}
		s = "{\\uc1" + s + " " + escapeRTF(r.Text) + "}"
		if h := r.Marks["link"]; h != "" && !strings.ContainsAny(h, "\"{}\\") {
			s = `{\field{\*\fldinst HYPERLINK "` + escapeRTF(h) + `"}{\fldrslt{\ul\cf1 ` + s + `}}}`
		}
		return s
	}
	line := func(runs []Run) string {
		s := ""
		for _, r := range runs {
			s += run(r)
		}
		return s
	}
	side := `\ql`
	if p.dir() == "rtl" {
		side = `\rtlpar\qr`
	}
	var c counter
	for i, x := range p.Blocks {
		mark := c.next(x)
		start := `\pard\plain\f0\fs22\sa160` + side
		switch x.Kind {
		case NewDoc:
			if i > 0 {
				b.WriteString("\\page\n")
			}
			continue
		case Head:
			l := max(1, min(6, x.Level))
			b.WriteString(start + `\sb240\keepn\outlinelevel` + strconv.Itoa(l-1) + `\b\fs` + strconv.Itoa([]int{40, 32, 26, 24, 22, 22}[l-1]) + " " + line(x.Runs))
		case Quote:
			b.WriteString(start + `\li480\ri480\i ` + line(x.Runs))
		case Code:
			b.WriteString(start + `\f1\fs19 ` + strings.ReplaceAll(escapeRTF(words(x.Runs)), "\n", `\line `))
		case Item:
			in := 720 + 360*min(8, x.Level)
			b.WriteString(`\pard\plain\f0\fs22\sa60` + side + `\li` + strconv.Itoa(in) + `\fi-360\tx` + strconv.Itoa(in) + ` {\uc1 ` + escapeRTF(mark) + `}\tab ` + line(x.Runs))
		case Rule:
			b.WriteString(start + `\brdrb\brdrs\brdrw10 `)
		case Figure:
			kind := map[string]string{"image/png": `\pngblip`, "image/jpeg": `\jpegblip`}[x.Picture.Type]
			if kind == "" {
				b.WriteString(start + " " + escapeRTF("["+x.Picture.Alt+"]"))
				break
			}
			w, h := x.Picture.size()
			fmt.Fprintf(&b, `%s {\pict%s\picw%d\pich%d\picwgoal%d\pichgoal%d %s}`, start, kind, x.Picture.W, x.Picture.H, int(w*20), int(h*20), hex.EncodeToString(x.Picture.Data))
		case Table:
			columns := 1
			for _, r := range x.Rows {
				columns = max(columns, len(r))
			}
			for _, r := range x.Rows {
				b.WriteString(`\trowd\trgaph108`)
				at := 0
				for _, q := range r {
					at += max(1, q.Span) * 9360 / columns
					b.WriteString(`\clbrdrt\brdrs\clbrdrl\brdrs\clbrdrb\brdrs\clbrdrr\brdrs\cellx` + strconv.Itoa(at))
				}
				for _, q := range r {
					bold := ""
					if q.Header {
						bold = `\b`
					}
					b.WriteString(`\pard\plain\intbl\f0\fs22` + side + bold + " " + line(q.Runs) + `\cell`)
				}
				b.WriteString("\\row\n")
			}
			b.WriteString(`\pard`)
		default:
			b.WriteString(start + " " + line(x.Runs))
		}
		b.WriteString("\\par\n")
	}
	b.WriteString("}")
	return []byte(b.String())
}
