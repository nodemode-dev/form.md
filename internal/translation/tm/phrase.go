package tm

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

const (
	phraseRead = 5000
	phraseMax  = 60
	insideMax  = 5000
)

type PhraseHit struct {
	Match
	Start int `json:"start"`
	End   int `json:"end"`
}

func spoken(text string, chars bool) []token {
	return slices.DeleteFunc(tokenise(normalise(text), chars), func(t token) bool { return isPlaceholder(t.text) })
}

func (s *Store) Phrase(ctx context.Context, workspaceID, text, src, tgt string, limit int) ([]PhraseHit, error) {
	out := []PhraseHit{}
	if langKey(src) == "" || langKey(tgt) == "" {
		return nil, ErrLanguage
	}
	want := mapped(words(spoken(text, byCharacter(src))), lower)
	if len(want) == 0 {
		return out, nil
	}
	if len(want) > phraseMax {
		return nil, ErrTooLong
	}
	pairs, err := s.pairs(ctx, workspaceID, src, tgt)
	if err != nil {
		return nil, err
	}
	hashed := distinct(mapped(mapped(want, mask), hashToken))
	for _, p := range pairs {
		var byLength []string
		for part := band(min(len(want), lengthCap)); part <= len(bands); part++ {
			all := make([]string, len(hashed))
			for i, h := range hashed {
				all[i] = indexWord(p.id, part, h)
			}
			byLength = append(byLength, "("+strings.Join(all, " AND ")+")")
		}
		list, err := readUnits(ctx, s.db.R, "SELECT "+unitColumns+" FROM tm_units WHERE id IN (SELECT rowid FROM tm_words WHERE tm_words MATCH ? ORDER BY rowid DESC LIMIT ?)", strings.Join(byLength, " OR "), phraseRead)
		if err != nil {
			return nil, err
		}
		for _, u := range list {
			have := spoken(u.source, byCharacter(p.src))
			for at := 0; at+len(want) <= len(have); at++ {
				if !slices.EqualFunc(want, have[at:at+len(want)], func(w string, t token) bool { return w == lower(t.text) }) {
					continue
				}
				out = append(out, PhraseHit{Start: have[at].start, End: have[at+len(want)-1].end,
					Match: Match{ID: strconv.FormatInt(u.id, 10), Source: u.source, Target: u.target,
						Meta: Meta{Who: u.who, When: u.when, Document: u.document, Note: u.note, Creator: u.creator, Created: u.created, Uses: u.uses}}})
				break
			}
		}
	}
	slices.SortStableFunc(out, func(a, b PhraseHit) int { return strings.Compare(b.Meta.When, a.Meta.When) })
	return out[:min(len(out), limit)], nil
}

func Size(text, lang string) (words, characters int) {
	for _, t := range spoken(text, byCharacter(lang)) {
		if strings.IndexFunc(t.text, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }) >= 0 {
			words++
		}
	}
	return words, lengthOf(text)
}

func Inside(texts []string, lang string, floor float64) (best []float64, whole bool) {
	best = make([]float64, len(texts))
	if len(texts) > insideMax {
		return best, false
	}
	chars, least := byCharacter(lang), int(floor*full)
	ready := make([]prepared, len(texts))
	bags := make([]map[string]int, len(texts))
	for i, text := range texts {
		ready[i] = prepare(normalise(text), chars)
		bags[i] = map[string]int{}
		for _, t := range ready[i].folded {
			bags[i][t]++
		}
	}
	for i := range ready {
		top, size := 0, len(ready[i].folded)
		for j := range i {
			other := len(ready[j].folded)
			longest := max(size, other)
			if longest == 0 || full*min(size, other) < least*longest {
				continue
			}
			shared := 0
			for t, n := range bags[i] {
				shared += min(n, bags[j][t])
			}
			if full*shared < max(least, top)*longest {
				continue
			}
			top = max(top, compare(ready[i], ready[j]))
		}
		if top >= least {
			best[i] = float64(top) / full
		}
	}
	return best, true
}
