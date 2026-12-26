package tm

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math/bits"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const (
	full      = 10000
	inContext = 10100
	noContext = "0000000000000000"
)

var placeholder = regexp.MustCompile(`\{([1-9][0-9]*)\}`)

func isWhite(r rune) bool {
	switch {
	case r >= 0x09 && r <= 0x0D, r == 0x20, r == 0x85, r == 0xA0, r == 0x1680,
		r >= 0x2000 && r <= 0x200A, r == 0x2028, r == 0x2029, r == 0x202F, r == 0x205F, r == 0x3000:
		return true
	}
	return false
}

func normalise(text string) string {
	text = norm.NFC.String(strings.ToValidUTF8(text, ""))
	var b strings.Builder
	b.Grow(len(text))
	gap := false
	for _, r := range text {
		if isWhite(r) {
			gap = b.Len() > 0
			continue
		}
		if gap {
			b.WriteByte(' ')
			gap = false
		}
		b.WriteRune(r)
	}
	return b.String()
}

func langKey(tag string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(tag), "_", "-"))
}

func primary(tag string) string {
	one, _, _ := strings.Cut(langKey(tag), "-")
	return one
}

func fits(one, other string) bool {
	one, other = langKey(one), langKey(other)
	return one == other || strings.HasPrefix(one, other+"-") || strings.HasPrefix(other, one+"-")
}

func byCharacter(tag string) bool {
	switch primary(tag) {
	case "zh", "ja", "th":
		return true
	}
	return false
}

func isAlpha(s string) bool {
	for i := 0; i < len(s); i++ {
		if c := s[i] | 0x20; c < 'a' || c > 'z' {
			return false
		}
	}
	return s != ""
}

func capital(s string) string {
	return strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
}

func tagForm(tag string) string {
	parts := strings.Split(strings.ReplaceAll(strings.TrimSpace(tag), "_", "-"), "-")
	single := len(parts[0]) == 1
	for i, part := range parts {
		switch {
		case i == 0 || single:
			parts[i] = strings.ToLower(part)
		case len(part) == 4 && isAlpha(part):
			parts[i] = capital(part)
		case len(part) == 2 && isAlpha(part):
			parts[i] = strings.ToUpper(part)
		default:
			parts[i] = strings.ToLower(part)
			single = len(part) == 1
		}
	}
	return strings.Join(parts, "-")
}

type token struct {
	text       string
	start, end int
}

func isDropped(r rune) bool {
	return r > 0x7F && r != 0x200C && r != 0x200D && unicode.Is(unicode.Cf, r) || r == 0xAD
}

func isWord(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsNumber(r) || r == 0x200C || r == 0x200D
}

func placeholderAt(rs []rune, at int) int {
	if rs[at] != '{' || at+2 >= len(rs) || rs[at+1] < '1' || rs[at+1] > '9' {
		return 0
	}
	for i := at + 2; i < len(rs); i++ {
		if rs[i] == '}' {
			return i + 1 - at
		}
		if rs[i] < '0' || rs[i] > '9' {
			return 0
		}
	}
	return 0
}

func tokenise(normal string, characters bool) []token {
	rs := make([]rune, 0, len(normal))
	var places []int
	at := 0
	for _, r := range normal {
		if isDropped(r) {
			if places == nil {
				places = make([]int, len(rs), len(normal))
				for i := range places {
					places[i] = i
				}
			}
		} else {
			rs = append(rs, r)
			if places != nil {
				places = append(places, at)
			}
		}
		at++
	}
	place := func(i int) int {
		if places == nil {
			return i
		}
		return places[i]
	}
	out := make([]token, 0, len(rs)/4+1)
	for i := 0; i < len(rs); {
		n := placeholderAt(rs, i)
		switch {
		case n > 0:
		case isWhite(rs[i]):
			i++
			continue
		case !characters && isWord(rs[i]):
			for n = 1; i+n < len(rs) && isWord(rs[i+n]); n++ {
			}
		default:
			n = 1
		}
		out = append(out, token{string(rs[i : i+n]), place(i), place(i+n-1) + 1})
		i += n
	}
	return out
}

func words(ts []token) []string {
	out := make([]string, len(ts))
	for i, t := range ts {
		out[i] = t.text
	}
	return out
}

func lower(s string) string {
	return strings.Map(func(r rune) rune {
		r = unicode.ToLower(r)
		if r == 0x3C2 {
			return 0x3C3
		}
		return r
	}, s)
}

func isDigit(r rune) bool {
	if r < utf8.RuneSelf {
		return r >= '0' && r <= '9'
	}
	return unicode.Is(unicode.Nd, r)
}

func isPlaceholder(s string) bool {
	return len(s) > 2 && s[0] == '{'
}

func mask(s string) string {
	if isPlaceholder(s) || strings.IndexFunc(s, isDigit) < 0 {
		return s
	}
	var b strings.Builder
	run := false
	for _, r := range s {
		if isDigit(r) {
			if !run {
				b.WriteByte('0')
			}
			run = true
			continue
		}
		run = false
		b.WriteRune(r)
	}
	return b.String()
}

func mapped(in []string, fn func(string) string) []string {
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = fn(s)
	}
	return out
}

type prepared struct {
	normal  string
	tokens  []string
	lowered []string
	folded  []string
}

func prepare(normal string, characters bool) prepared {
	p := prepared{normal: normal, tokens: words(tokenise(normal, characters))}
	p.lowered = mapped(p.tokens, lower)
	p.folded = mapped(p.lowered, mask)
	return p
}

func same(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func distance(one, other []string) int {
	if len(one) > len(other) {
		one, other = other, one
	}
	if len(one) == 0 {
		return len(other)
	}
	size := (len(one) + 63) / 64
	at := make(map[string][]uint64, len(one))
	for i, t := range one {
		m := at[t]
		if m == nil {
			m = make([]uint64, size)
			at[t] = m
		}
		m[i/64] |= 1 << (i % 64)
	}
	none := make([]uint64, size)
	plus, minus := make([]uint64, size), make([]uint64, size)
	for i := range plus {
		plus[i] = ^uint64(0)
	}
	last := size - 1
	top := uint64(1) << ((len(one) - 1) % 64)
	cost := len(one)
	for _, t := range other {
		eq := at[t]
		if eq == nil {
			eq = none
		}
		var carry uint64
		upIn, downIn := uint64(1), uint64(0)
		for w := 0; w < size; w++ {
			e, p, m := eq[w], plus[w], minus[w]
			var sum uint64
			sum, carry = bits.Add64(e&p, p, carry)
			zero := (sum ^ p) | e | m
			up := m | ^(zero | p)
			down := p & zero
			if w == last {
				if up&top != 0 {
					cost++
				} else if down&top != 0 {
					cost--
				}
			}
			upOut, downOut := up>>63, down>>63
			up = up<<1 | upIn
			down = down<<1 | downIn
			upIn, downIn = upOut, downOut
			plus[w] = down | ^(zero | up)
			minus[w] = up & zero
		}
	}
	return cost
}

func compare(one, other prepared) int {
	if one.normal == other.normal {
		return full
	}
	if len(one.tokens) > 0 && same(one.folded, other.folded) {
		switch {
		case same(one.lowered, other.lowered):
			return 9900
		case same(mapped(one.tokens, mask), mapped(other.tokens, mask)):
			return 9800
		}
		return 9700
	}
	longest := max(len(one.tokens), len(other.tokens))
	if longest == 0 {
		return 0
	}
	return full * (longest - distance(one.tokens, other.tokens)) / longest
}

func Score(a, la, b, lb string) float64 {
	one := prepare(normalise(a), byCharacter(la))
	other := prepare(normalise(b), byCharacter(lb))
	return float64(compare(one, other)) / full
}

func contextKey(before, after string) string {
	before, after = normalise(before), normalise(after)
	if before == "" && after == "" {
		return ""
	}
	return contextPart(before) + " " + contextPart(after)
}

func contextPart(text string) string {
	if text == "" {
		return noContext
	}
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:8])
}

func hash64(text string) int64 {
	sum := sha256.Sum256([]byte(text))
	return int64(binary.BigEndian.Uint64(sum[:8]))
}

func hashToken(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:6])
}
