package carrier

import (
	"path"
	"regexp"
	"sort"
	"strings"
)

var (
	docxParts  = regexp.MustCompile(`^word/(document|header\d*|footer\d*|footnotes|endnotes)\.xml$`)
	docxLang   = regexp.MustCompile(`^[A-Za-z0-9-]{2,30}$`)
	docxSpoken = regexp.MustCompile(`<w:lang\b[^>]*>`)
	docxFaint  = regexp.MustCompile(`<w:(noProof|kern|spacing|szCs|bCs|iCs|webHidden|rtl|w|b|i|u|strike)(\s[^>]*)?/>|</?w:rPr>`)
	docxOwn    = regexp.MustCompile(`<w:lang\b[^>]*/>`)
)

func off(e *el) bool {
	switch e.attrs["w:val"] {
	case "0", "false", "off", "none":
		return true
	}
	return false
}

func openDOCX(data []byte) (*File, error) {
	a, err := openZip(data)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, x := range a.files {
		if docxParts.MatchString(x.Name) {
			names = append(names, x.Name)
		}
	}
	order := func(n string) int {
		for i, p := range []string{"word/document", "word/foot", "word/end", "word/header"} {
			if strings.HasPrefix(n, p) {
				return i
			}
		}
		return 9
	}
	sort.SliceStable(names, func(i, j int) bool { return order(names[i]) < order(names[j]) })
	f := &File{Format: "docx"}
	for _, name := range names {
		part, raw, err := a.read(name)
		if err != nil {
			return nil, err
		}
		root, err := parseXML(raw)
		if err != nil {
			return nil, err
		}
		links := map[string]string{}
		if _, rel, _ := a.read("word/_rels/" + path.Base(name) + ".rels"); rel != nil {
			if r, err := parseXML(rel); err == nil {
				r.each(func(e *el) bool {
					if e.attrs["TargetMode"] == "External" {
						links[e.attrs["Id"]] = e.attrs["Target"]
					}
					return true
				})
			}
		}
		root.each(func(e *el) bool {
			if e.name == "w:p" {
				if u := docxParagraph(raw, e, links); u != nil {
					u.part = part
					f.Units = append(f.Units, u)
				}
			}
			return e.name != "mc:Fallback"
		})
	}
	if len(names) == 0 {
		return nil, ErrFile
	}
	f.save = func(out map[*Unit][]Piece, lang string) ([]byte, error) {
		extra := map[string][]byte{}
		if _, raw, _ := a.read("word/styles.xml"); raw != nil && docxLang.MatchString(lang) {
			key := "w:val"
			switch l, _, _ := strings.Cut(lang, "-"); l {
			case "zh", "ja", "ko":
				key = "w:eastAsia"
			case "ar", "he", "fa", "ur":
				key = "w:bidi"
			}
			extra["word/styles.xml"] = docxSpoken.ReplaceAllFunc(raw, func(tag []byte) []byte {
				return regexp.MustCompile(key+`="[^"]*"`).ReplaceAll(tag, []byte(key+`="`+lang+`"`))
			})
		}
		return a.save(out, escapeXML, extra)
	}
	return f, nil
}

var docxSilent = map[string]bool{"w:bookmarkStart": true, "w:bookmarkEnd": true, "w:proofErr": true, "w:commentRangeStart": true, "w:commentRangeEnd": true, "w:permStart": true, "w:permEnd": true, "w:del": true, "w:moveFrom": true, "w:moveFromRangeStart": true, "w:moveFromRangeEnd": true, "w:moveToRangeStart": true, "w:moveToRangeEnd": true}

func docxParagraph(raw []byte, p *el, links map[string]string) *Unit {
	u := &Unit{lo: p.ilo, hi: p.ihi}
	seen := false
	ok := true
	silent := func(e *el) {
		if seen {
			u.back += string(raw[e.lo:e.hi])
		} else {
			u.front += string(raw[e.lo:e.hi])
		}
	}
	fieldEdge := func(r *el) int {
		n := 0
		for _, k := range r.kids {
			if k.name == "w:fldChar" {
				switch k.attrs["w:fldCharType"] {
				case "begin":
					n++
				case "end":
					n--
				}
			}
		}
		return n
	}
	var walk func(e *el, pre, post, link string)
	run := func(r *el, pre, post, link string) {
		open := string(raw[r.lo:r.ilo])
		marks := map[string]string{}
		if link != "" {
			marks["link"] = link
		}
		look := ""
		if pr := r.child("w:rPr"); pr != nil {
			look = docxOwn.ReplaceAllString(string(raw[pr.lo:pr.hi]), "")
			open += look
			look = docxFaint.ReplaceAllString(look, "")
			for tag, name := range map[string]string{"w:b": "strong", "w:i": "em", "w:u": "underline", "w:strike": "strike"} {
				if x := pr.child(tag); x != nil && !off(x) {
					marks[name] = "1"
				}
			}
		}
		for _, k := range r.kids {
			switch k.name {
			case "", "w:rPr", "w:lastRenderedPageBreak":
			case "w:t":
				seen = true
				u.add(Slot{Text: k.words(), Marks: marks, Look: look, pre: pre + open + `<w:t xml:space="preserve">`, post: "</w:t></w:r>" + post})
			default:
				label := strings.TrimPrefix(k.name, "w:")
				switch k.name {
				case "w:br", "w:cr":
					label = Break
				case "w:drawing", "w:pict", "w:object", "mc:AlternateContent":
					label = "picture"
				case "w:footnoteReference", "w:endnoteReference":
					label = "note"
				case "w:commentReference", "w:annotationRef":
					label = "comment"
				}
				seen = true
				u.add(Slot{Atom: label, pre: pre + open, post: "</w:r>" + post, lo: k.lo, hi: k.hi})
			}
		}
	}
	walk = func(e *el, pre, post, link string) {
		for i := 0; i < len(e.kids); i++ {
			k := e.kids[i]
			switch {
			case k.name == "" || k.name == "w:pPr" && e == p:
				if k.name != "" {
					u.front += string(raw[k.lo:k.hi])
				}
			case docxSilent[k.name]:
				silent(k)
			case k.name == "w:r" && fieldEdge(k) > 0:
				depth, j, shown := 0, i, ""
				for ; j < len(e.kids); j++ {
					if e.kids[j].name == "w:r" {
						depth += fieldEdge(e.kids[j])
						if t := e.kids[j].child("w:t"); t != nil {
							shown += t.words()
						}
					}
					if depth <= 0 && e.kids[j].name != "" {
						break
					}
				}
				if j == len(e.kids) {
					ok = false
					return
				}
				if shown == "" {
					shown = "field"
				}
				seen = true
				u.add(Slot{Atom: shown, pre: pre, post: post, lo: k.lo, hi: e.kids[j].hi})
				i = j
			case k.name == "w:r" && fieldEdge(k) < 0:
				ok = false
				return
			case k.name == "w:r":
				run(k, pre, post, link)
			case k.name == "w:hyperlink" || k.name == "w:ins" || k.name == "w:smartTag" || k.name == "w:moveTo":
				to := link
				if k.name == "w:hyperlink" {
					if to = links[k.attrs["r:id"]]; to == "" {
						to = "#" + k.attrs["w:anchor"]
					}
				}
				walk(k, pre+string(raw[k.lo:k.ilo]), string(raw[k.ihi:k.hi])+post, to)
			default:
				seen = true
				label := "field"
				if t := strings.TrimSpace(k.words()); t != "" && len(t) < 60 {
					label = t
				}
				u.add(Slot{Atom: label, pre: pre, post: post, lo: k.lo, hi: k.hi})
			}
		}
	}
	walk(p, "", "", "")
	if !ok || p.ilo == p.ihi {
		return nil
	}
	if pr := p.child("w:pPr"); pr != nil {
		if s := pr.child("w:pStyle"); s != nil {
			v := strings.ToLower(s.attrs["w:val"])
			if strings.HasPrefix(v, "heading") {
				u.Level = min(3, max(1, number(strings.TrimPrefix(v, "heading"))))
			} else if v == "title" {
				u.Level = 1
			}
		}
	}
	return u
}
