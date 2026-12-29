package translation

import (
	"context"

	"github.com/nodemode-ai/form.md/internal/policy"
	"github.com/nodemode-ai/form.md/internal/translation/tm"
)

type Amount struct {
	Segments   int `json:"segments"`
	Words      int `json:"words"`
	Characters int `json:"characters"`
}

func (a *Amount) add(b Amount) {
	a.Segments += b.Segments
	a.Words += b.Words
	a.Characters += b.Characters
}

type Analysis struct {
	Bands  map[string]Amount `json:"bands"`
	Total  Amount            `json:"total"`
	Pages  []PageAnalysis    `json:"pages"`
	Memory bool              `json:"memory"`
	Inside bool              `json:"inside"`
}

type PageAnalysis struct {
	Source string            `json:"source_page"`
	Title  string            `json:"title"`
	Bands  map[string]Amount `json:"bands"`
	Total  Amount            `json:"total"`
}

const (
	bandRepeat  = "repeat"
	bandContext = "context"
	bandExact   = "100"
	bandNew     = "new"
	bandFloor   = 0.75
)

func bandOf(score float64) string {
	switch {
	case score > 1:
		return bandContext
	case score == 1:
		return bandExact
	case score >= 0.95:
		return "95"
	case score >= 0.85:
		return "85"
	case score >= bandFloor:
		return "75"
	}
	return bandNew
}

func (s *Service) Analyse(ctx context.Context, p *policy.Principal, jobID, lang string, left bool) (*Analysis, error) {
	j, t, err := s.target(ctx, p, jobID, lang)
	if err != nil {
		return nil, err
	}
	out := &Analysis{Bands: map[string]Amount{}, Pages: []PageAnalysis{}, Memory: s.member(ctx, p, j.WorkspaceID)}
	type row struct {
		page   int
		size   Amount
		band   string
		unique int
		score  float64
	}
	var rows []*row
	var texts []string
	seen := map[string]bool{}
	for i, d := range t.docs {
		one := PageAnalysis{Source: d.source, Bands: map[string]Amount{}}
		if m, err := s.Pages.Load(ctx, d.source); err == nil {
			one.Title = m.Title
		}
		out.Pages = append(out.Pages, one)
		list, err := s.rows(ctx, d)
		if err != nil {
			return nil, err
		}
		near := neighbours(list)
		for _, g := range list {
			if g.fixed || (left && settled(g.State)) {
				continue
			}
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			r := &row{page: i, unique: -1, size: Amount{Segments: 1}}
			r.size.Words, r.size.Characters = tm.Size(g.Source, j.Src)
			rows = append(rows, r)
			if seen[g.Source] {
				r.band = bandRepeat
				continue
			}
			seen[g.Source] = true
			r.unique = len(texts)
			texts = append(texts, g.Source)
			if out.Memory {
				n := near[g.ID]
				got, err := s.tm.Lookup(ctx, j.WorkspaceID, g.Source, j.Src, t.Lang, n[0], n[1], 1)
				if err != nil {
					return nil, err
				}
				if len(got) > 0 {
					r.score = got[0].Score
				}
			}
		}
	}
	inside, whole := tm.Inside(texts, j.Src, bandFloor)
	out.Inside = whole
	for _, r := range rows {
		if r.unique >= 0 {
			r.band = bandOf(max(r.score, min(inside[r.unique], 0.99)))
		}
		for _, into := range []struct {
			bands map[string]Amount
			total *Amount
		}{{out.Bands, &out.Total}, {out.Pages[r.page].Bands, &out.Pages[r.page].Total}} {
			a := into.bands[r.band]
			a.add(r.size)
			into.bands[r.band] = a
			into.total.add(r.size)
		}
	}
	return out, nil
}

func (s *Service) Phrase(ctx context.Context, p *policy.Principal, workspaceID, text, src, tgt string, limit int) ([]tm.PhraseHit, error) {
	if err := s.workspace(ctx, p, workspaceID, false); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	list, err := s.tm.Phrase(ctx, workspaceID, text, src, tgt, limit)
	return list, fileErr(err)
}
