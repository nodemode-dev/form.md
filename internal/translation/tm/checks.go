package tm

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const joints = ".,'\u2019\u00a0\u2009\u202f\u066b\u066c"

var (
	doubleSpace = regexp.MustCompile("[ \u00a0]{2,}")
	lastMarks   = map[rune]string{}
)

func init() {
	for name, set := range map[string]string{
		"stop":        ".。．।۔｡",
		"ellipsis":    "…⋯",
		"question":    "?？؟",
		"exclamation": "!！",
		"colon":       ":：",
		"semicolon":   ";；؛",
		"comma":       ",，、،",
	} {
		for _, r := range set {
			lastMarks[r] = name
		}
	}
}

func withoutPlaceholders(text string) string {
	return placeholder.ReplaceAllString(text, " ")
}

func digitOf(r rune) byte {
	if r < utf8.RuneSelf {
		return byte(r)
	}
	for _, t := range unicode.Nd.R16 {
		if r >= rune(t.Lo) && r <= rune(t.Hi) {
			return '0' + byte((r-rune(t.Lo))%10)
		}
	}
	for _, t := range unicode.Nd.R32 {
		if r >= rune(t.Lo) && r <= rune(t.Hi) {
			return '0' + byte((r-rune(t.Lo))%10)
		}
	}
	return '0'
}

func numbersIn(text string) (runs, groups []string) {
	rs := []rune(withoutPlaceholders(text))
	for i := 0; i < len(rs); {
		if !isDigit(rs[i]) {
			i++
			continue
		}
		var group []byte
		for {
			from := len(group)
			for ; i < len(rs) && isDigit(rs[i]); i++ {
				group = append(group, digitOf(rs[i]))
			}
			runs = append(runs, string(group[from:]))
			if i+1 < len(rs) && strings.ContainsRune(joints, rs[i]) && isDigit(rs[i+1]) {
				i++
				continue
			}
			break
		}
		groups = append(groups, string(group))
	}
	return runs, groups
}

func sameBag(a, b []string) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}

func missingFrom(a, b []string) []string {
	have := map[string]int{}
	for _, s := range b {
		have[s]++
	}
	left := map[string]int{}
	var order []string
	for _, s := range a {
		if left[s] == 0 && !slices.Contains(order, s) {
			order = append(order, s)
		}
		left[s]++
	}
	var out []string
	for _, s := range order {
		for n := left[s] - have[s]; n > 0; n-- {
			out = append(out, s)
		}
	}
	return out
}

func differences(source, target []string) []string {
	out := missingFrom(source, target)
	for _, s := range missingFrom(target, source) {
		out = append(out, "+"+s)
	}
	return out
}

func lastMark(text, lang string) string {
	rs := []rune(withoutPlaceholders(text))
	for end := len(rs); end > 0; end-- {
		r := rs[end-1]
		if r == '"' || r == '\'' || isWhite(r) || unicode.In(r, unicode.Cf, unicode.Pe, unicode.Pf, unicode.Pi) {
			continue
		}
		if r == '.' && end > 1 && rs[end-2] == '.' {
			return "ellipsis"
		}
		if r == ';' && primary(lang) == "el" {
			return "question"
		}
		return either(lastMarks[r], "none")
	}
	return "none"
}

func lengthOf(text string) int {
	return utf8.RuneCountInString(normalise(withoutPlaceholders(text)))
}

func weight(lang string) int {
	if p := primary(lang); p == "zh" || p == "ja" {
		return 2
	}
	return 1
}

type glossary struct {
	terms  []Term
	byHead map[string][]int
	src    string
}

func newGlossary(terms []Term, src, tgt string) *glossary {
	g := &glossary{byHead: map[string][]int{}, src: src}
	for _, t := range terms {
		if t.Src != "" && !fits(t.Src, src) || t.Tgt != "" && !fits(t.Tgt, tgt) {
			continue
		}
		t.Status = cmp.Or(t.Status, StatusPreferred)
		t.Forms, t.SourceForms = formsOf(t.Forms), formsOf(t.SourceForms)
		for _, head := range starts(normalise(t.Source), t.SourceForms, src) {
			g.byHead[head] = append(g.byHead[head], len(g.terms))
		}
		g.terms = append(g.terms, t)
	}
	return g
}

func (g *glossary) find(text string) []spot[Term] {
	if len(g.terms) == 0 {
		return nil
	}
	in := spansOf(text, g.src)
	var at []int
	for _, head := range append(distinct(in.lowered), "*") {
		at = append(at, g.byHead[head]...)
	}
	slices.Sort(at)
	var found []spot[Term]
	for _, i := range slices.Compact(at) {
		t := g.terms[i]
		for _, p := range places(in, normalise(t.Source), t.SourceForms, t.SourceCase == CaseExact, g.src) {
			found = append(found, spot[Term]{p, t})
		}
	}
	return outermost(found)
}

func checkTerms(id string, found []spot[Term], target, tgt string) []Finding {
	var order []string
	bySource := map[string][]Term{}
	for _, f := range found {
		t := f.what
		if bySource[t.Source] == nil {
			order = append(order, t.Source)
		}
		if !slices.ContainsFunc(bySource[t.Source], func(o Term) bool { return o.Target == t.Target && o.Status == t.Status }) {
			bySource[t.Source] = append(bySource[t.Source], t)
		}
	}
	in := spansOf(normalise(target), tgt)
	var missing, wrong []Finding
	for _, source := range order {
		var there []spot[Term]
		var wanted []string
		good := false
		for _, t := range bySource[source] {
			at := places(in, normalise(t.Target), t.Forms, t.Case == CaseExact, tgt)
			for _, p := range at {
				there = append(there, spot[Term]{p, t})
			}
			if t.Status != StatusForbidden {
				wanted = append(wanted, t.Target)
				good = good || len(at) > 0
			}
		}
		if len(wanted) > 0 && !good {
			missing = append(missing, Finding{id, RuleTermMissing,
				fmt.Sprintf("The term for %s is missing: %s", source, strings.Join(wanted, ", ")), append([]string{source}, wanted...)})
		}
		var said []string
		for _, s := range outermost(there) {
			if s.what.Status != StatusForbidden || slices.Contains(said, s.what.Target) {
				continue
			}
			said = append(said, s.what.Target)
			message := fmt.Sprintf("%s is not to be used for %s", s.what.Target, source)
			if len(wanted) > 0 {
				message += ": use " + strings.Join(wanted, ", ")
			}
			wrong = append(wrong, Finding{id, RuleTermForbidden, message, append([]string{s.what.Target}, wanted...)})
		}
	}
	return append(missing, wrong...)
}

func Check(segs []Segment, terms []Term, src, tgt string) []Finding {
	out := []Finding{}
	g := newGlossary(terms, src, tgt)
	for _, s := range segs {
		out = append(out, g.check(s, tgt)...)
	}
	return out
}

func (g *glossary) check(s Segment, tgt string) []Finding {
	one, two := normalise(s.Source), normalise(s.Target)
	if s.Locked || one == "" {
		return nil
	}
	var out []Finding
	say := func(rule, message string, values ...string) {
		if values == nil {
			values = []string{}
		}
		out = append(out, Finding{s.ID, rule, message, values})
	}
	if two == "" {
		say(RuleEmpty, "There is no translation")
		return out
	}
	found := g.find(one)

	if one == two && !fits(g.src, tgt) && strings.IndexFunc(withoutPlaceholders(one), unicode.IsLetter) >= 0 {
		all := utf8.RuneCountInString(one)
		if !slices.ContainsFunc(found, func(f spot[Term]) bool {
			return f.start == 0 && f.end == all && f.what.Status != StatusForbidden && normalise(f.what.Target) == two
		}) {
			say(RuleSameAsSource, "The translation is the same as the source")
		}
	}
	if lost := differences(placeholder.FindAllString(s.Source, -1), placeholder.FindAllString(s.Target, -1)); len(lost) > 0 {
		say(RulePlaceholder, "The placeholders differ: "+strings.Join(lost, ", "), lost...)
	}
	runs, groups := numbersIn(s.Source)
	otherRuns, otherGroups := numbersIn(s.Target)
	if !sameBag(runs, otherRuns) && !sameBag(groups, otherGroups) && strings.Join(runs, "") != strings.Join(otherRuns, "") {
		wrong := differences(runs, otherRuns)
		say(RuleNumber, "The numbers differ: "+strings.Join(wrong, ", "), wrong...)
	}
	out = append(out, checkTerms(s.ID, found, s.Target, tgt)...)
	if doubleSpace.MatchString(strings.Trim(s.Target, " \u00a0")) && !doubleSpace.MatchString(strings.Trim(s.Source, " \u00a0")) {
		say(RuleDoubleSpace, "There are two spaces together")
	}
	a, b := lastMark(s.Source, g.src), lastMark(s.Target, tgt)
	thai := primary(g.src) == "th" || primary(tgt) == "th"
	if a != b && !(thai && (a == "stop" && b == "none" || a == "none" && b == "stop")) {
		say(RuleEndPunctuation, "The last punctuation mark differs", a, b)
	}
	size := lengthOf(s.Target)
	if length := lengthOf(s.Source); length >= 10 {
		before, now := length*weight(g.src), size*weight(tgt)
		word := ""
		if now > 3*before {
			word = "long"
		} else if 3*now < before {
			word = "short"
		}
		if word != "" {
			say(RuleLength, "The translation is very "+word+" for its source", strconv.Itoa(size), word)
		}
	}
	return out
}
