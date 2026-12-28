package tm

import (
	"slices"
	"strings"
	"unicode"
)

const maxSentence = 400

var (
	abbreviations = strings.Fields("mr mrs ms dr st sr jr vs etc e.g i.e p.ej sra dra z.b bzw usw m mme mlle prof ca cf approx resp")
	numbered      = strings.Fields("no nr núm nº fig figs art p pp vol ch sec abb abs kap cap")
)

func isSpace(r rune) bool {
	return unicode.IsSpace(r) || r >= 0x1C && r <= 0x1F
}

func abbreviated(piece, following []rune) bool {
	bare := strings.TrimRightFunc(string(piece), isSpace)
	if !strings.HasSuffix(bare, ".") {
		return false
	}
	list := strings.FieldsFunc(strings.TrimRight(bare, "."), isSpace)
	if len(list) == 0 {
		return false
	}
	last := strings.TrimLeft(list[len(list)-1], "([\"'“‘«")
	if len(last) == 1 && last[0] >= 'A' && last[0] <= 'Z' && len(list) > 1 {
		return true
	}
	low := strings.ToLower(last)
	return slices.Contains(abbreviations, low) ||
		slices.Contains(numbered, low) && len(following) > 0 && isDigit(following[0])
}

func sentenceEnd(rs []rune, from int) (start, end int) {
	for p := max(from, 1); p < len(rs); p++ {
		if !strings.ContainsRune(".!?。！？؟।", rs[p-1]) {
			continue
		}
		q := p
		for q < len(rs) && strings.ContainsRune("\"'”’»)]", rs[q]) {
			q++
		}
		r := q
		for r < len(rs) && isSpace(rs[r]) {
			r++
		}
		if r > q && r < len(rs) {
			return p, r
		}
		if strings.ContainsRune("。！？", rs[p-1]) && !isSpace(rs[p]) && !strings.ContainsRune("。！？」』）”’", rs[p]) {
			return p, p
		}
	}
	return -1, -1
}

func lastOf(rs []rune, set string) int {
	for i := len(rs) - 1; i >= 0; i-- {
		if strings.ContainsRune(set, rs[i]) {
			return i
		}
	}
	return -1
}

func sentences(rs []rune) [][]rune {
	var parts [][]rune
	start, from := 0, 0
	for {
		a, b := sentenceEnd(rs, from)
		if a < 0 {
			break
		}
		from = b
		if a == b {
			from++
		}
		if abbreviated(rs[start:a], rs[b:]) {
			continue
		}
		parts = append(parts, rs[start:b])
		start = b
	}
	if start < len(rs) {
		parts = append(parts, rs[start:])
	}
	var out [][]rune
	for _, p := range parts {
		for len(p) > maxSentence {
			cut := lastOf(p[:maxSentence], ",;，、；") + 1
			if cut <= maxSentence/3 {
				cut = lastOf(p[:maxSentence], " ") + 1
			}
			if cut <= 0 {
				cut = maxSentence
			}
			out = append(out, p[:cut])
			p = p[cut:]
		}
		if len(p) > 0 {
			out = append(out, p)
		}
	}
	return out
}

func Split(text, lang string) []Piece {
	out := []Piece{}
	lead := ""
	gap := func(s string) {
		if len(out) > 0 {
			out[len(out)-1].After += s
		} else {
			lead += s
		}
	}
	for n, line := range strings.Split(clean(text), "\n") {
		if n > 0 {
			gap("\n")
		}
		for _, piece := range sentences([]rune(line)) {
			whole := string(piece)
			rest := strings.TrimLeftFunc(whole, isSpace)
			gap(whole[:len(whole)-len(rest)])
			if body := strings.TrimRightFunc(rest, isSpace); body != "" {
				out = append(out, Piece{KindSentence, body, rest[len(body):]})
			}
		}
	}
	if lead != "" {
		out = append([]Piece{{Kind: KindSpace, Text: lead}}, out...)
	}
	return out
}
