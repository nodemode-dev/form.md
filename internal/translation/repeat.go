package translation

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/nodemode-ai/form.md/internal/doc"
	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/page"
	"github.com/nodemode-ai/form.md/internal/policy"
	"github.com/nodemode-ai/form.md/internal/store"
	"github.com/nodemode-ai/form.md/internal/translation/tm"
)

const (
	RepeatsOff     = "off"
	RepeatsForward = "forward"
	RepeatsAll     = "all"

	originRepeat = "repeat"
	maxRestore   = 5000
)

func cleanRepeats(v string) (string, error) {
	switch v {
	case RepeatsOff, RepeatsForward, RepeatsAll:
		return v, nil
	}
	return "", bad("bad_repeats", "repeated segments are filled forward, all or off")
}

func settled(state string) bool {
	return state == tm.StateTranslated || state == tm.StateReviewed || state == tm.StateApproved
}

func (g *Segment) open() bool {
	if g.fixed || g.Locked || g.Solo || g.State == tm.StateReviewed || g.State == tm.StateApproved {
		return false
	}
	return g.Target == "" || g.Origin == originRepeat || (!settled(g.State) && (g.Origin == tm.OriginMachine || g.Origin == tm.OriginMemory))
}

type place struct {
	g        *Segment
	doc, pos int
}

func (s *Service) Write(ctx context.Context, p *policy.Principal, jobID, lang string, edits []SegmentEdit, agent *doc.Agent) (*EditResult, error) {
	if err := s.gateEdits(ctx, p, jobID, lang, edits); err != nil {
		return nil, err
	}
	out, err := s.Edit(ctx, p, jobID, lang, edits, agent)
	if err != nil {
		return nil, err
	}
	var fresh []*Segment
	for i, g := range out.Segments {
		was := out.Prior[i]
		if settled(g.State) && g.Target != "" && !g.Solo && (was.Target != g.Target || !settled(was.State)) {
			fresh = append(fresh, g)
		}
	}
	if len(fresh) == 0 {
		return out, nil
	}
	if err := s.repeat(ctx, p, jobID, lang, fresh, out, agent); err != nil {
		s.Log.Warn("translation: repeats", "job", jobID, "err", err)
	}
	return out, nil
}

func (s *Service) repeat(ctx context.Context, p *policy.Principal, jobID, lang string, fresh []*Segment, out *EditResult, agent *doc.Agent) error {
	j, t, err := s.target(ctx, p, jobID, lang)
	if err != nil || j.Repeats == RepeatsOff {
		return err
	}
	at := map[string]int{}
	for i, d := range t.docs {
		at[d.id] = i
	}
	named := map[string]bool{}
	for _, g := range out.Segments {
		named[g.ID] = true
	}
	from := map[string]place{}
	for _, g := range fresh {
		if _, twice := from[g.Source]; !twice {
			from[g.Source] = place{g, at[g.doc], g.pos}
		}
	}
	for i, d := range t.docs {
		if d.tgt < page.LevelContent {
			continue
		}
		pick := func(g *Segment) *Segment {
			f, ok := from[g.Source]
			if !ok || named[g.ID] || !g.open() || t.shut(g, p.UserID) || (g.Target == f.g.Target && settled(g.State)) {
				return nil
			}
			if j.Repeats == RepeatsForward && (i < f.doc || (i == f.doc && g.pos < f.pos)) {
				return nil
			}
			return f.g
		}
		if err := s.repeatIn(ctx, p, j, d, pick, out, agent); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) repeatIn(ctx context.Context, p *policy.Principal, j *Job, d *document, pick func(*Segment) *Segment, out *EditResult, agent *doc.Agent) error {
	defer s.hold(d.id)()
	list, err := s.rows(ctx, d)
	if err != nil {
		return err
	}
	keys := map[string]bool{}
	for _, g := range list {
		if pick(g) != nil {
			keys[g.key()] = true
		}
	}
	if len(keys) == 0 {
		return nil
	}
	if _, err := s.Pages.CanWrite(ctx, p, d.target); err != nil {
		return err
	}
	back, err := s.takeBack(ctx, j, d, keys)
	if err != nil {
		return err
	}
	if list, err = s.rows(ctx, d); err != nil {
		return err
	}
	clear(keys)
	var prior, filled []*Segment
	err = s.Store.Tx(ctx, func(tx *sql.Tx) error {
		for _, g := range list {
			f := pick(g)
			if f == nil || back.kept[g.key()] {
				continue
			}
			was := *g
			g.Target, g.Origin, g.Score, g.State, g.Before, g.Changed = f.Target, originRepeat, 0, tm.StateTranslated, "", false
			g.UpdatedAt, g.UpdatedBy = max(store.NowMS(), g.UpdatedAt+1), p.UserID
			keys[g.key()] = true
			prior, filled = append(prior, &was), append(filled, g)
			if err := insertSegment(ctx, tx, g); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil || len(filled) == 0 {
		return err
	}
	out.Filled, out.FilledPrior = append(out.Filled, filled...), append(out.FilledPrior, prior...)
	_, err = s.writePage(ctx, p, j, d, keys, how{agent: agent})
	s.announce(ctx, d.target)
	return err
}

type RestoreInput struct {
	Prior []*Segment       `json:"prior"`
	Wrote map[string]int64 `json:"wrote"`
}

func (s *Service) TakeBackFill(ctx context.Context, p *policy.Principal, jobID, lang string, in RestoreInput) error {
	if len(in.Prior) == 0 || len(in.Prior) > maxRestore {
		return bad("bad_edit", "name the segments to put back")
	}
	for _, g := range in.Prior {
		if g == nil || !states[g.State] || g.State == tm.StateReviewed || g.State == tm.StateApproved || len(g.Target) > maxTarget*4 || in.Wrote[g.ID] == 0 {
			return httpx.Fail(http.StatusBadRequest, "bad_edit", "a segment to put back is not as it was before the fill")
		}
	}
	return s.Restore(ctx, p, jobID, lang, in.Prior, in.Wrote)
}
