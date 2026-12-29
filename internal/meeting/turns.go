package meeting

import (
	"sort"
	"strings"
	"unicode"

	"github.com/nodemode-ai/form.md/internal/speech"
)

type said struct {
	start, end float64
	speaker    string
}

func overlap(a, b, c, d float64) float64 { return max(0, min(b, d)-max(a, c)) }

func stitch(turns []speech.Turn, offset float64, known []said, fresh func() (string, error)) ([]said, error) {
	votes := map[int]map[string]float64{}
	length := map[int]float64{}
	for _, t := range turns {
		length[t.Speaker] += t.End - t.Start
		for _, k := range known {
			if o := overlap(t.Start+offset, t.End+offset, k.start, k.end); o > 0 {
				if votes[t.Speaker] == nil {
					votes[t.Speaker] = map[string]float64{}
				}
				votes[t.Speaker][k.speaker] += o
			}
		}
	}
	type pair struct {
		n     int
		id    string
		score float64
	}
	var pairs []pair
	for n, m := range votes {
		for id, v := range m {
			pairs = append(pairs, pair{n, id, v})
		}
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].score != pairs[j].score {
			return pairs[i].score > pairs[j].score
		}
		return pairs[i].n < pairs[j].n || (pairs[i].n == pairs[j].n && pairs[i].id < pairs[j].id)
	})
	is, used := map[int]string{}, map[string]bool{}
	for _, p := range pairs {
		if is[p.n] == "" && !used[p.id] && p.score >= 0.5 {
			is[p.n], used[p.id] = p.id, true
		}
	}
	out := make([]said, 0, len(turns))
	for _, t := range turns {
		if is[t.Speaker] == "" {
			if length[t.Speaker] < 1 && len(length) > 1 {
				continue
			}
			id, err := fresh()
			if err != nil {
				return nil, err
			}
			is[t.Speaker] = id
		}
		out = append(out, said{t.Start + offset, t.End + offset, is[t.Speaker]})
	}
	return out, nil
}

func join(list []said) []said {
	sort.SliceStable(list, func(i, j int) bool { return list[i].start < list[j].start })
	var out []said
	for _, t := range list {
		if n := len(out) - 1; n >= 0 && out[n].speaker == t.speaker && t.start-out[n].end < 0.8 && t.end-out[n].start < 26 {
			out[n].end = max(out[n].end, t.end)
			continue
		}
		out = append(out, t)
	}
	kept := out[:0]
	for _, t := range out {
		if t.end-t.start >= 0.35 {
			kept = append(kept, t)
		}
	}
	return kept
}

func speakerAt(list []said, a, b float64) string {
	sum := map[string]float64{}
	best, id := 0.0, ""
	for _, t := range list {
		if o := overlap(a, b, t.start, t.end); o > 0 {
			sum[t.speaker] += o
			if sum[t.speaker] > best {
				best, id = sum[t.speaker], t.speaker
			}
		}
	}
	return id
}

func wordsOf(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

func within(a, b string) float64 {
	x, y := wordsOf(a), wordsOf(b)
	if len(x) == 0 {
		return 0
	}
	have := map[string]int{}
	for _, w := range y {
		have[w]++
	}
	n := 0
	for _, w := range x {
		if have[w] > 0 {
			have[w]--
			n++
		}
	}
	return float64(n) / float64(len(x))
}
