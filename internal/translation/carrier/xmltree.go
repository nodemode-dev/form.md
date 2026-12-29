package carrier

import (
	"bytes"
	"encoding/xml"
	"io"
	"strings"
)

type el struct {
	name     string
	attrs    map[string]string
	text     string
	lo, hi   int
	ilo, ihi int
	kids     []*el
}

func parseXML(data []byte) (*el, error) {
	d := xml.NewDecoder(bytes.NewReader(data))
	d.Strict = false
	d.CharsetReader = func(charset string, r io.Reader) (io.Reader, error) {
		if strings.EqualFold(charset, "utf-8") || strings.EqualFold(charset, "us-ascii") {
			return r, nil
		}
		return nil, ErrFile
	}
	root := &el{ihi: len(data), hi: len(data)}
	stack := []*el{root}
	full := func(n xml.Name) string {
		if n.Space != "" {
			return n.Space + ":" + n.Local
		}
		return n.Local
	}
	for {
		lo := int(d.InputOffset())
		tok, err := d.RawToken()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, ErrFile
		}
		hi := int(d.InputOffset())
		top := stack[len(stack)-1]
		switch x := tok.(type) {
		case xml.StartElement:
			e := &el{name: full(x.Name), attrs: map[string]string{}, lo: lo, ilo: hi, ihi: hi, hi: hi}
			for _, a := range x.Attr {
				e.attrs[full(a.Name)] = a.Value
			}
			top.kids = append(top.kids, e)
			stack = append(stack, e)
			if len(stack) > 2000 {
				return nil, ErrFile
			}
		case xml.EndElement:
			if len(stack) < 2 || top.name != full(x.Name) {
				return nil, ErrFile
			}
			top.ihi, top.hi = lo, hi
			stack = stack[:len(stack)-1]
		case xml.CharData:
			top.kids = append(top.kids, &el{text: string(x), lo: lo, hi: hi})
		}
	}
	if len(stack) != 1 {
		return nil, ErrFile
	}
	return root, nil
}

func (e *el) each(fn func(*el) bool) {
	for _, k := range e.kids {
		if k.name != "" && fn(k) {
			k.each(fn)
		}
	}
}

func (e *el) child(name string) *el {
	for _, k := range e.kids {
		if k.name == name {
			return k
		}
	}
	return nil
}

func (e *el) words() string {
	var b strings.Builder
	for _, k := range e.kids {
		if k.name == "" {
			b.WriteString(k.text)
		} else {
			b.WriteString(k.words())
		}
	}
	return b.String()
}

var xmlSafe = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

func escapeXML(s string) string {
	return xmlSafe.Replace(strings.Map(func(r rune) rune {
		if r < 0x20 && r != '\t' && r != '\n' {
			return -1
		}
		return r
	}, s))
}
