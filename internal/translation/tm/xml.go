package tm

import (
	"bufio"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/unicode"
)

const (
	maxDepth     = 100
	maxMarkup    = 8 << 20
	maxCodes     = 1000
	maxPartText  = 8_000_000
	maxPartNodes = 200_000

	xmlSpace = "http://www.w3.org/XML/1998/namespace"
)

type node struct {
	name     string
	ns       string
	attrs    map[string]string
	children []any
	up       []*node
	line     int
}

func (n *node) nodes(names ...string) []*node {
	var out []*node
	for _, c := range n.children {
		child, ok := c.(*node)
		if !ok {
			continue
		}
		if len(names) == 0 {
			out = append(out, child)
			continue
		}
		for _, name := range names {
			if child.name == name {
				out = append(out, child)
				break
			}
		}
	}
	return out
}

func (n *node) first(name string) *node {
	for _, c := range n.children {
		if child, ok := c.(*node); ok && child.name == name {
			return child
		}
	}
	return nil
}

func (n *node) text() string {
	var b strings.Builder
	n.gather(&b)
	return b.String()
}

func (n *node) gather(b *strings.Builder) {
	for _, c := range n.children {
		switch c := c.(type) {
		case string:
			b.WriteString(c)
		case *node:
			c.gather(b)
		}
	}
}

func (n *node) say(text string) {
	if last := len(n.children) - 1; last >= 0 {
		if before, ok := n.children[last].(string); ok {
			n.children[last] = before + text
			return
		}
	}
	n.children = append(n.children, text)
}

type meter struct {
	r     io.Reader
	left  int64
	since int64
	err   error
}

func (m *meter) Read(p []byte) (int, error) {
	if m.err != nil {
		return 0, m.err
	}
	n, err := m.r.Read(p)
	m.left -= int64(n)
	m.since += int64(n)
	switch {
	case m.left < 0:
		m.err = ErrTooLarge
	case m.since > maxMarkup+1<<17:
		m.err = &FileError{Msg: "the file has one piece of markup that is too long"}
	default:
		return n, err
	}
	return 0, m.err
}

func decoder(r io.Reader, limit int64) (*xml.Decoder, *meter) {
	m := &meter{r: r, left: limit}
	in := bufio.NewReaderSize(m, 1<<16)
	head, _ := in.Peek(3)
	var body io.Reader = in
	wide := false
	switch {
	case len(head) == 3 && head[0] == 0xEF && head[1] == 0xBB && head[2] == 0xBF:
		in.Discard(3)
	case len(head) >= 2 && (head[0] == 0xFF && head[1] == 0xFE || head[0] == 0xFE && head[1] == 0xFF):
		wide = true
		body = bufio.NewReaderSize(unicode.UTF16(unicode.BigEndian, unicode.ExpectBOM).NewDecoder().Reader(in), 1<<16)
	}
	d := xml.NewDecoder(body)
	d.CharsetReader = func(label string, input io.Reader) (io.Reader, error) {
		if wide {
			return input, nil
		}
		switch strings.ToLower(label) {
		case "utf-8", "us-ascii", "ascii":
			return input, nil
		case "iso-8859-1", "latin1":
			return charmap.ISO8859_1.NewDecoder().Reader(input), nil
		case "windows-1252":
			return charmap.Windows1252.NewDecoder().Reader(input), nil
		}
		return nil, fmt.Errorf("the encoding %.40q is not supported", label)
	}
	return d, m
}

func stream(r io.Reader, limit int64, root func(*node) error, wanted []string, take func(*node) error) error {
	d, m := decoder(r, limit)
	want := map[string]bool{}
	for _, name := range wanted {
		want[name] = true
	}
	line := func() int {
		n, _ := d.InputPos()
		return n
	}
	refuse := func(format string, args ...any) error {
		return &FileError{Msg: fmt.Sprintf(format, args...), Line: line()}
	}
	var above, inside []*node
	size, count, seen := 0, 0, false
	for {
		tok, err := d.Token()
		if err == io.EOF && m.err == nil {
			break
		}
		if err != nil {
			if m.err != nil {
				return m.err
			}
			var syntax *xml.SyntaxError
			if errors.As(err, &syntax) {
				return &FileError{Msg: "the file is not well-formed XML: " + syntax.Msg, Line: syntax.Line}
			}
			return refuse("the file cannot be read: %v", err)
		}
		m.since = 0
		switch t := tok.(type) {
		case xml.Directive:
			if seen || !strings.HasPrefix(string(t), "DOCTYPE") || strings.ContainsAny(string(t), "[<") {
				return refuse("the file declares its own entities or elements, which is not allowed")
			}
		case xml.StartElement:
			if len(above)+len(inside) >= maxDepth {
				return refuse("the file has elements more than %d deep", maxDepth)
			}
			n := &node{name: t.Name.Local, ns: t.Name.Space, line: line()}
			if len(t.Attr) > 0 {
				n.attrs = make(map[string]string, len(t.Attr))
			}
			for _, a := range t.Attr {
				switch a.Name.Space {
				case "":
					n.attrs[a.Name.Local] = a.Value
				case "xml", xmlSpace:
					n.attrs["xml:"+a.Name.Local] = a.Value
				case "xmlns":
				default:
					n.attrs[a.Name.Space+" "+a.Name.Local] = a.Value
				}
			}
			switch {
			case len(inside) > 0:
				if count++; count > maxPartNodes {
					return refuse("one part of the file is too large")
				}
				top := inside[len(inside)-1]
				top.children = append(top.children, n)
				inside = append(inside, n)
			case len(above) > 0 && want[n.name] && n.ns == above[0].ns:
				size, count = 0, 0
				n.up = append([]*node(nil), above...)
				inside = append(inside, n)
			default:
				if len(above) == 0 {
					if seen {
						return refuse("the file is not well-formed XML: more than one root element")
					}
					seen = true
					if err := root(n); err != nil {
						return err
					}
				}
				above = append(above, n)
			}
		case xml.EndElement:
			if len(inside) == 0 {
				above = above[:len(above)-1]
				continue
			}
			last := inside[len(inside)-1]
			if inside = inside[:len(inside)-1]; len(inside) == 0 {
				if err := take(last); err != nil {
					return err
				}
			}
		case xml.CharData:
			if len(inside) > 0 {
				if size += len(t); size > maxPartText {
					return refuse("one part of the file is too large")
				}
				inside[len(inside)-1].say(string(t))
			} else if len(above) == 0 && strings.Trim(string(t), " \t\r\n") != "" {
				return refuse("the file is not well-formed XML: text outside the root element")
			}
		}
	}
	if !seen {
		return &FileError{Msg: "the file is not well-formed XML: no element found"}
	}
	return nil
}

func forbidden(r rune) bool {
	return r < 0x20 && r != '\t' && r != '\n' && r != '\r' || r == 0xFFFE || r == 0xFFFF
}

var (
	escapes = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\r", "&#13;")
	quotes  = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\r", "&#13;", `"`, "&quot;", "\n", "&#10;", "\t", "&#9;")
)

func printable(text string) string {
	if utf8.ValidString(text) && strings.IndexFunc(text, forbidden) < 0 {
		return text
	}
	return strings.Map(func(r rune) rune {
		if forbidden(r) {
			return -1
		}
		return r
	}, clean(text))
}

func escape(text string) string {
	return escapes.Replace(printable(text))
}

func attr(name, value string) string {
	if value == "" {
		return ""
	}
	return " " + name + `="` + quotes.Replace(printable(value)) + `"`
}

func content(text string) string {
	text = clean(text)
	if strings.IndexFunc(text, forbidden) < 0 {
		return escapes.Replace(text)
	}
	var b strings.Builder
	for _, r := range text {
		if forbidden(r) {
			fmt.Fprintf(&b, `<cp hex="%04X"/>`, r)
		} else {
			b.WriteString(escapes.Replace(string(r)))
		}
	}
	return b.String()
}

var ownNumber = regexp.MustCompile(`^\{([1-9][0-9]{0,8})\}$`)
