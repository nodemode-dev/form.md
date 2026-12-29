package tm

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	RuleInconsistent = "inconsistent"
	RuleSameTarget   = "same-target"
)

func Across(segs []Segment) []Finding {
	bySource, byTarget := map[string][]string{}, map[string][]string{}
	fold := func(s string) string { return strings.ToLower(normalise(s)) }
	use := func(s Segment) bool {
		return !s.Locked && normalise(s.Source) != "" && normalise(s.Target) != "" && strings.IndexFunc(withoutPlaceholders(s.Source), unicode.IsLetter) >= 0
	}
	put := func(m map[string][]string, key, value string) {
		if !slices.Contains(m[key], value) {
			m[key] = append(m[key], value)
		}
	}
	for _, s := range segs {
		if use(s) {
			put(bySource, normalise(s.Source), normalise(s.Target))
			put(byTarget, fold(s.Target), normalise(s.Source))
		}
	}
	out := []Finding{}
	for _, s := range segs {
		if !use(s) {
			continue
		}
		one, two := normalise(s.Source), normalise(s.Target)
		if all := bySource[one]; len(all) > 1 {
			others := slices.DeleteFunc(slices.Clone(all), func(v string) bool { return v == two })
			out = append(out, Finding{s.ID, RuleInconsistent, "The same text is also translated as: " + strings.Join(others, "; "), others})
		}
		if utf8.RuneCountInString(one) < 12 {
			continue
		}
		var others []string
		for _, v := range byTarget[fold(s.Target)] {
			if strings.ToLower(v) != strings.ToLower(one) {
				others = append(others, v)
			}
		}
		if len(others) > 0 {
			out = append(out, Finding{s.ID, RuleSameTarget, "Different text has the same translation: " + strings.Join(others, "; "), others})
		}
	}
	return out
}
