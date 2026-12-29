package carrier

import (
	"bytes"
	"strconv"
	"strings"
	"unicode/utf16"

	"golang.org/x/text/encoding/charmap"
)

type rtfTok struct {
	kind   byte
	word   string
	arg    int
	has    bool
	lo, hi int
}

func rtfScan(data []byte) ([]rtfTok, bool) {
	var out []rtfTok
	depth := 0
	for i := 0; i < len(data); {
		c := data[i]
		switch {
		case c == '{' || c == '}':
			if c == '{' {
				depth++
			} else if depth--; depth < 0 {
				return nil, false
			}
			out = append(out, rtfTok{kind: c, lo: i, hi: i + 1})
			i++
		case c == '\r' || c == '\n':
			i++
		case c == '\\' && i+1 < len(data):
			j := i + 1
			if d := data[j]; d < 'a' || d > 'z' {
				if d < 'A' || d > 'Z' {
					if d == '\'' && j+2 < len(data) {
						v, err := strconv.ParseUint(string(data[j+1:j+3]), 16, 8)
						if err != nil {
							return nil, false
						}
						out = append(out, rtfTok{kind: 'x', arg: int(v), lo: i, hi: j + 3})
						i = j + 3
						continue
					}
					out = append(out, rtfTok{kind: 's', word: string(d), lo: i, hi: j + 1})
					i = j + 1
					continue
				}
			}
			for j < len(data) && (data[j] >= 'a' && data[j] <= 'z' || data[j] >= 'A' && data[j] <= 'Z') {
				j++
			}
			t := rtfTok{kind: 'w', word: string(data[i+1 : j]), lo: i}
			k := j
			if k < len(data) && data[k] == '-' {
				k++
			}
			for k < len(data) && data[k] >= '0' && data[k] <= '9' {
				k++
			}
			if n, err := strconv.Atoi(string(data[j:k])); err == nil {
				t.arg, t.has, j = n, true, k
			}
			if j < len(data) && data[j] == ' ' {
				j++
			}
			if t.word == "bin" && t.arg > 0 {
				j = min(len(data), j+t.arg)
			}
			t.hi = j
			out = append(out, t)
			i = j
		default:
			j := i
			for j < len(data) && strings.IndexByte("{}\\\r\n", data[j]) < 0 {
				j++
			}
			out = append(out, rtfTok{kind: 't', lo: i, hi: j})
			i = j
		}
	}
	return out, depth == 0
}

var (
	rtfPages  = map[int]*charmap.Charmap{1250: charmap.Windows1250, 1251: charmap.Windows1251, 1252: charmap.Windows1252, 1253: charmap.Windows1253, 1254: charmap.Windows1254, 1255: charmap.Windows1255, 1256: charmap.Windows1256, 1257: charmap.Windows1257, 1258: charmap.Windows1258, 874: charmap.Windows874}
	rtfSkip   = set("fonttbl colortbl stylesheet info listtable listoverridetable rsidtbl generator themedata colorschememapping latentstyles datastore xmlnstbl mmathPr header footer headerl headerr headerf footerl footerr footerf footnote pict object fldinst revtbl filetbl shp shppict nonshppict listtext pntext pn bkmkstart bkmkend atnid atnauthor annotation atrfstart atrfend")
	rtfEnds   = set("par cell row nestcell nestrow sect page column")
	rtfMarks  = map[string]string{"b": "strong", "i": "em", "ul": "underline", "strike": "strike"}
	rtfSigns  = map[string]string{"emdash": "\u2014", "endash": "\u2013", "lquote": "\u2018", "rquote": "\u2019", "ldblquote": "\u201c", "rdblquote": "\u201d", "bullet": "\u2022"}
	rtfLayout = set("pard plain intbl itap ql qr qc qj li ri fi sa sb sl slmult keep keepn s outlinelevel ls ilvl widctlpar nowidctlpar rtlpar ltrpar trowd cellx trgaph trleft sectd pagebb hyphpar tx tqr tqc tqdec tldot")
)

func escapeRTF(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '\\' || r == '{' || r == '}':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\n':
			b.WriteString(`\line `)
		case r == '\t':
			b.WriteString(`\tab `)
		case r < 0x20:
		case r < 0x80:
			b.WriteRune(r)
		default:
			for _, u := range utf16.Encode([]rune{r}) {
				b.WriteString(`\u` + strconv.Itoa(int(int16(u))) + `?`)
			}
		}
	}
	return b.String()
}

type rtfScope struct {
	words []string
	marks map[string]string
	uc    int
	pre   string
	post  string
	link  string
	depth int
}

func openRTF(data []byte) (*File, error) {
	if !bytes.HasPrefix(data, []byte(`{\rtf`)) {
		return nil, ErrFile
	}
	toks, ok := rtfScan(data)
	if !ok {
		return nil, ErrFile
	}
	page := charmap.Windows1252
	for _, t := range toks {
		if t.word == "ansicpg" {
			if p := rtfPages[t.arg]; p != nil {
				page = p
			}
			break
		}
	}
	end := make([]int, len(toks))
	var open []int
	for i, t := range toks {
		if t.kind == '{' {
			open = append(open, i)
		} else if t.kind == '}' {
			end[open[len(open)-1]] = i
			open = open[:len(open)-1]
		}
	}
	first := func(i int) string {
		for i++; i < len(toks); i++ {
			if toks[i].kind == 's' && toks[i].word == "*" {
				return "*"
			}
			if toks[i].kind == 'w' {
				return toks[i].word
			}
			break
		}
		return ""
	}
	within := func(i int) bool {
		for j := i + 1; j < end[i]; j++ {
			if toks[j].kind == '{' {
				if w := first(j); w == "*" || rtfSkip[w] {
					j = end[j]
					continue
				}
			}
			if toks[j].kind == 'w' && rtfEnds[toks[j].word] {
				return false
			}
		}
		return true
	}
	f := &File{Format: "rtf"}
	var u *Unit
	scope := rtfScope{marks: map[string]string{}, uc: 1}
	var stack []rtfScope
	base := 0
	var tail []string
	level := 0
	begin := func(at int) {
		u = &Unit{lo: at, hi: at, Level: level}
		tail = nil
	}
	finish := func(at int) {
		if u != nil && len(u.Slots) > 0 {
			u.hi = at
			u.back = strings.Join(tail, "")
			f.Units = append(f.Units, u)
		}
		u, tail = nil, nil
		scope.words = nil
		for i := range stack {
			stack[i].words = nil
		}
		base = len(stack)
	}
	text := func(s string, lo int) {
		if s == "" {
			return
		}
		if u == nil {
			if strings.TrimSpace(s) == "" {
				return
			}
			base = len(stack)
			begin(lo)
		}
		marks := map[string]string{}
		for k, v := range scope.marks {
			marks[k] = v
		}
		if scope.link != "" {
			marks["link"] = scope.link
		}
		look := strings.Join(scope.words, "")
		u.add(Slot{Text: s, Marks: marks, Look: look, pre: scope.pre + `{\uc1` + look + " ", post: "}" + scope.post})
	}
	atom := func(label string, lo, hi int) {
		if u == nil {
			return
		}
		u.add(Slot{Atom: label, pre: scope.pre + "{" + strings.Join(scope.words, ""), post: "}" + scope.post, lo: lo, hi: hi})
	}
	skip := 0
	var hexed []byte
	drain := func(lo int) {
		if len(hexed) > 0 {
			s, _ := page.NewDecoder().Bytes(hexed)
			hexed = nil
			text(string(s), lo)
		}
	}
	var units []uint16
	ready := func(lo int) {
		if len(units) > 0 {
			text(string(utf16.Decode(units)), lo)
			units = nil
		}
	}
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		if t.kind != 'x' {
			drain(t.lo)
		}
		if t.kind != 'w' || t.word != "u" {
			if !(skip > 0 && (t.kind == 'x' || t.kind == 't')) {
				ready(t.lo)
			}
		}
		switch t.kind {
		case '{':
			w := first(i)
			if w == "*" || rtfSkip[w] {
				if u != nil && w != "*" {
					label := map[string]string{"pict": "picture", "footnote": "note"}[w]
					if label == "" {
						label = "field"
					}
					atom(label, t.lo, toks[end[i]].hi)
				} else if u != nil && len(u.Slots) == 0 {
					u.front += string(data[t.lo:toks[end[i]].hi])
				} else if u != nil {
					tail = append(tail, string(data[t.lo:toks[end[i]].hi]))
				}
				i = end[i]
				continue
			}
			if u == nil && within(i) {
				base = len(stack)
				begin(t.lo)
			}
			if w == "field" {
				at, link := -1, ""
				for j := i + 1; j < end[i]; j++ {
					if toks[j].kind == '{' && first(j) == "fldrslt" {
						at = j
						break
					}
				}
				inst := string(data[t.lo:toks[end[i]].hi])
				if _, rest, ok := strings.Cut(inst, `HYPERLINK "`); ok {
					link, _, _ = strings.Cut(rest, `"`)
				}
				if link == "" || at < 0 {
					atom("field", t.lo, toks[end[i]].hi)
					i = end[i]
					continue
				}
				stack = append(stack, scope)
				inner := toks[at+1].hi
				scope.pre += string(data[t.lo:inner])
				scope.post = "}}" + scope.post
				scope.link = link
				scope.depth = end[i]
				scope.marks = map[string]string{}
				i = at + 1
				continue
			}
			stack = append(stack, scope)
			scope.words = append([]string(nil), scope.words...)
			m := map[string]string{}
			for k, v := range scope.marks {
				m[k] = v
			}
			scope.marks, scope.depth = m, 0
		case '}':
			if len(stack) == 0 {
				continue
			}
			if scope.depth > 0 {
				i = scope.depth
			}
			scope = stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if u != nil && len(stack) < base {
				finish(t.lo)
			}
		case 'x':
			if skip > 0 {
				skip--
				continue
			}
			hexed = append(hexed, byte(t.arg))
		case 't':
			s := string(data[t.lo:t.hi])
			if skip > 0 {
				n := min(skip, len(s))
				skip -= n
				s = s[n:]
				ready(t.lo)
			}
			text(s, t.lo)
		case 's':
			switch t.word {
			case "~":
				text("\u00a0", t.lo)
			case "_":
				text("\u2011", t.lo)
			case "\\", "{", "}":
				text(t.word, t.lo)
			}
		case 'w':
			skip = 0
			switch {
			case t.word == "u" && t.has:
				if u == nil {
					base = len(stack)
					begin(t.lo)
				}
				units = append(units, uint16(int16(t.arg)))
				skip = scope.uc
			case t.word == "uc":
				scope.uc = t.arg
			case rtfSigns[t.word] != "":
				text(rtfSigns[t.word], t.lo)
			case t.word == "line":
				atom(Break, t.lo, t.hi)
			case t.word == "tab":
				atom("tab", t.lo, t.hi)
			case rtfEnds[t.word]:
				finish(t.lo)
			default:
				if name := rtfMarks[t.word]; name != "" {
					if t.has && t.arg == 0 {
						delete(scope.marks, name)
					} else {
						scope.marks[name] = "1"
					}
				} else if t.word == "ulnone" {
					delete(scope.marks, "underline")
				} else if t.word == "plain" {
					scope.marks = map[string]string{}
				}
				if t.word == "outlinelevel" {
					level = min(3, t.arg+1)
				} else if t.word == "pard" {
					level = 0
				}
				if u != nil {
					word := strings.TrimRight(string(data[t.lo:t.hi]), " ")
					if !rtfLayout[t.word] {
						scope.words = append(scope.words, word)
					}
					if len(stack) == base {
						tail = append(tail, word)
					} else if len(u.Slots) == 0 && rtfLayout[t.word] {
						u.front += word
					}
				}
			}
		}
	}
	f.save = func(out map[*Unit][]Piece, _ string) ([]byte, error) {
		var list []region
		for u, p := range out {
			list = append(list, u.region(p, escapeRTF))
		}
		return []byte(splice(data, list)), nil
	}
	return f, nil
}
