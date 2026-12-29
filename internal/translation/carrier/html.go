package carrier

import (
	"bytes"
	"errors"
	"html"
	"path"
	"regexp"
	"strings"
	"unicode/utf8"

	xhtml "golang.org/x/net/html"
)

func set(names string) map[string]bool {
	m := map[string]bool{}
	for _, n := range strings.Fields(names) {
		m[n] = true
	}
	return m
}

var (
	voids   = set("area base br col embed hr img input link meta param source track wbr")
	inlines = set("a abbr acronym b bdi bdo big cite code data del dfn em font i ins kbd label mark q s samp small span strike strong sub sup time tt u var")
	inAtoms = set("br img svg math input button select object audio video iframe canvas wbr picture ruby")
	skipped = set("script style pre textarea template noscript head svg math")
	closesP = set("address article aside blockquote div dl fieldset figcaption figure footer form h1 h2 h3 h4 h5 h6 header hr main nav ol p pre section table ul")
	htmlTag = regexp.MustCompile(`(?i)<html\b[^>]*>`)
	langAt  = regexp.MustCompile(`(?i)\b((?:xml:)?lang)\s*=\s*("[^"]*"|'[^']*')`)
	spaces  = regexp.MustCompile(`[ \t\r\n\f]+`)
)

func parseHTML(data []byte) (*el, error) {
	if !utf8.Valid(data) {
		return nil, errors.New("save the web page as UTF-8 first")
	}
	z := xhtml.NewTokenizer(bytes.NewReader(data))
	root := &el{hi: len(data), ihi: len(data)}
	stack := []*el{root}
	at := 0
	pop := func(n, lo, hi int) {
		for len(stack) > n {
			e := stack[len(stack)-1]
			e.ihi, e.hi = lo, lo
			if len(stack) == n+1 {
				e.hi = hi
			}
			stack = stack[:len(stack)-1]
		}
	}
	find := func(name string, stop map[string]bool) int {
		for i := len(stack) - 1; i > 0; i-- {
			if stack[i].name == name {
				return i
			}
			if stop[stack[i].name] {
				return -1
			}
		}
		return -1
	}
	for {
		kind := z.Next()
		if kind == xhtml.ErrorToken {
			break
		}
		lo := at
		at += len(z.Raw())
		switch kind {
		case xhtml.TextToken:
			top := stack[len(stack)-1]
			top.kids = append(top.kids, &el{text: html.UnescapeString(string(data[lo:at])), lo: lo, hi: at})
		case xhtml.StartTagToken, xhtml.SelfClosingTagToken:
			t := z.Token()
			if closesP[t.Data] {
				if i := find("p", nil); i > 0 {
					pop(i, lo, lo)
				}
			}
			for _, x := range []struct{ name, stop string }{{"li", "ul ol"}, {"td", "table"}, {"th", "table"}, {"tr", "table"}, {"dt", "dl"}, {"dd", "dl"}, {"option", "select"}} {
				if x.name == t.Data || (x.name == "td" && t.Data == "th") || (x.name == "th" && t.Data == "td") || (t.Data == "tr" && (x.name == "td" || x.name == "th")) || (x.name == "dt" && t.Data == "dd") || (x.name == "dd" && t.Data == "dt") {
					if i := find(x.name, set(x.stop)); i > 0 {
						pop(i, lo, lo)
					}
				}
			}
			e := &el{name: t.Data, attrs: map[string]string{}, lo: lo, ilo: at, ihi: at, hi: at}
			for _, a := range t.Attr {
				e.attrs[a.Key] = a.Val
			}
			top := stack[len(stack)-1]
			top.kids = append(top.kids, e)
			if kind == xhtml.StartTagToken && !voids[t.Data] {
				stack = append(stack, e)
				if len(stack) > 2000 {
					return nil, ErrFile
				}
			}
		case xhtml.EndTagToken:
			t := z.Token()
			if i := find(t.Data, nil); i > 0 {
				pop(i, lo, at)
			}
		}
	}
	pop(1, len(data), len(data))
	return root, nil
}

func htmlUnits(raw []byte, root *el, part int) []*Unit {
	var out []*Unit
	levels := map[string]int{"h1": 1, "h2": 2, "h3": 3, "h4": 3, "h5": 3, "h6": 3, "title": 1}
	inline := func(e *el) bool { return e.name == "" || inlines[e.name] || inAtoms[e.name] }
	var holds func(e *el) bool
	holds = func(e *el) bool {
		for _, k := range e.kids {
			if k.name != "" && (!inline(k) || (inlines[k.name] && holds(k))) {
				return true
			}
		}
		return false
	}
	var walk func(e *el)
	flush := func(e *el, list []*el) {
		for len(list) > 0 && list[0].name == "" && strings.TrimSpace(list[0].text) == "" {
			list = list[1:]
		}
		for len(list) > 0 && list[len(list)-1].name == "" && strings.TrimSpace(list[len(list)-1].text) == "" {
			list = list[:len(list)-1]
		}
		if len(list) == 0 {
			return
		}
		u := &Unit{part: part, Level: levels[e.name], lo: list[0].lo, hi: list[len(list)-1].hi}
		var into func(kids []*el, pre, post string, marks map[string]string, look string)
		into = func(kids []*el, pre, post string, marks map[string]string, look string) {
			for _, k := range kids {
				switch {
				case k.name == "":
					u.add(Slot{Text: spaces.ReplaceAllString(k.text, " "), Marks: marks, Look: look, pre: pre, post: post})
				case inAtoms[k.name]:
					label := map[string]string{"br": Break, "img": "picture", "picture": "picture", "svg": "picture", "math": "formula"}[k.name]
					if label == "" {
						label = k.name
					}
					u.add(Slot{Atom: label, pre: pre, post: post, lo: k.lo, hi: k.hi})
				default:
					next := map[string]string{}
					for a, v := range marks {
						next[a] = v
					}
					name := map[string]string{"b": "strong", "strong": "strong", "i": "em", "em": "em", "cite": "em", "u": "underline", "ins": "underline", "s": "strike", "strike": "strike", "del": "strike", "code": "code", "kbd": "code", "samp": "code", "tt": "code"}[k.name]
					if k.name == "a" {
						next["link"] = k.attrs["href"]
					} else if name != "" {
						next[name] = "1"
					}
					into(k.kids, pre+string(raw[k.lo:k.ilo]), string(raw[k.ihi:k.hi])+post, next, look+"/"+k.name+k.attrs["class"]+k.attrs["style"])
				}
			}
		}
		into(list, "", "", map[string]string{}, "")
		if n := len(u.Slots); n > 0 {
			u.Slots[0].Text = strings.TrimLeft(u.Slots[0].Text, " ")
			u.Slots[n-1].Text = strings.TrimRight(u.Slots[n-1].Text, " ")
			out = append(out, u)
		}
	}
	walk = func(e *el) {
		if e.name == "head" {
			if t := e.child("title"); t != nil {
				flush(t, t.kids)
			}
			return
		}
		if skipped[e.name] || e.attrs["translate"] == "no" {
			return
		}
		var group []*el
		for _, k := range e.kids {
			if inline(k) && !(inlines[k.name] && holds(k)) {
				group = append(group, k)
				continue
			}
			flush(e, group)
			group = nil
			walk(k)
		}
		flush(e, group)
	}
	walk(root)
	return out
}

func inLanguage(page, lang string) string {
	if lang == "" {
		return page
	}
	at := htmlTag.FindStringIndex(page)
	if at == nil {
		return page
	}
	return page[:at[0]] + langAt.ReplaceAllString(page[at[0]:at[1]], `$1="`+lang+`"`) + page[at[1]:]
}

func openHTML(data []byte) (*File, error) {
	root, err := parseHTML(data)
	if err != nil {
		return nil, err
	}
	f := &File{Format: "html", Units: htmlUnits(data, root, 0)}
	f.save = func(out map[*Unit][]Piece, lang string) ([]byte, error) {
		var list []region
		for u, p := range out {
			list = append(list, u.region(p, escapeXML))
		}
		return []byte(inLanguage(splice(data, list), lang)), nil
	}
	return f, nil
}

func openEPUB(data []byte) (*File, error) {
	a, err := openZip(data)
	if err != nil {
		return nil, err
	}
	f := &File{Format: "epub"}
	var opf string
	seen := map[string]bool{}
	page := func(name string) error {
		if seen[name] {
			return nil
		}
		seen[name] = true
		n, raw, err := a.read(name)
		if err != nil || raw == nil {
			return err
		}
		root, err := parseHTML(raw)
		if err != nil {
			return err
		}
		f.Units = append(f.Units, htmlUnits(raw, root, n)...)
		return nil
	}
	if _, c, _ := a.read("META-INF/container.xml"); c != nil {
		if r, err := parseXML(c); err == nil {
			r.each(func(e *el) bool {
				if strings.HasSuffix(e.name, "rootfile") && opf == "" {
					opf = e.attrs["full-path"]
				}
				return true
			})
		}
	}
	n, raw, err := a.read(opf)
	if err != nil || raw == nil {
		return nil, ErrFile
	}
	root, err := parseXML(raw)
	if err != nil {
		return nil, err
	}
	items := map[string]string{}
	var language *el
	var spine []string
	root.each(func(e *el) bool {
		switch strings.TrimPrefix(strings.TrimPrefix(e.name, "opf:"), "dc:") {
		case "item":
			if e.attrs["media-type"] == "application/xhtml+xml" {
				items[e.attrs["id"]] = path.Join(path.Dir(opf), html.UnescapeString(e.attrs["href"]))
			}
		case "itemref":
			spine = append(spine, e.attrs["idref"])
		case "title":
			if len(e.kids) == 1 {
				f.Units = append(f.Units, &Unit{part: n, Level: 1, lo: e.ilo, hi: e.ihi, Slots: []Slot{{Text: strings.TrimSpace(e.words())}}})
			}
		case "language":
			language = e
		}
		return true
	})
	for _, id := range spine {
		if items[id] != "" {
			if err := page(items[id]); err != nil {
				return nil, err
			}
		}
	}
	for _, x := range a.files {
		for _, name := range items {
			if x.Name == name {
				if err := page(name); err != nil {
					return nil, err
				}
			}
		}
		if strings.HasSuffix(x.Name, ".ncx") {
			k, raw, err := a.read(x.Name)
			if err != nil {
				return nil, err
			}
			if r, err := parseXML(raw); err == nil {
				r.each(func(e *el) bool {
					if e.name == "text" && len(e.kids) == 1 {
						f.Units = append(f.Units, &Unit{part: k, lo: e.ilo, hi: e.ihi, Slots: []Slot{{Text: strings.TrimSpace(e.words())}}})
					}
					return true
				})
			}
		}
	}
	f.save = func(out map[*Unit][]Piece, lang string) ([]byte, error) {
		by := map[int][]region{}
		for u, p := range out {
			by[u.part] = append(by[u.part], u.region(p, escapeXML))
		}
		if language != nil && lang != "" {
			by[n] = append(by[n], region{language.ilo, language.ihi, func(func(int, int) string) string { return lang }})
		}
		changed := map[string][]byte{}
		for i, list := range by {
			text := splice(a.open[i].data, list)
			if i != n {
				text = inLanguage(text, lang)
			}
			changed[a.open[i].name] = []byte(text)
		}
		return a.write(changed)
	}
	return f, nil
}
