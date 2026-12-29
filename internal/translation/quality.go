package translation

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/page"
	"github.com/nodemode-ai/form.md/internal/policy"
	"github.com/nodemode-ai/form.md/internal/store"
	"github.com/nodemode-ai/form.md/internal/translation/tm"
)

const maxReason = 500

type Accepted struct {
	Reason string `json:"reason"`
	By     string `json:"by"`
	At     int64  `json:"at"`
}

type Finding struct {
	tm.Finding
	Accepted *Accepted `json:"accepted,omitempty"`
}

func (s *Service) findings(ctx context.Context, p *policy.Principal, j *Job, t *Target, will map[string]string) ([]Finding, error) {
	var segs []tm.Segment
	for _, d := range t.docs {
		list, err := s.rows(ctx, d)
		if err != nil {
			return nil, err
		}
		for _, g := range list {
			if g.fixed {
				continue
			}
			if v, ok := will[g.ID]; ok {
				g.Target = v
			}
			segs = append(segs, g.Segment)
		}
	}
	terms, err := s.terms(ctx, p, j, t.Lang)
	if err != nil {
		return nil, err
	}
	type mark struct {
		source, target string
		Accepted
	}
	marks := map[string]mark{}
	for _, d := range t.docs {
		rows, err := s.Store.R.QueryContext(ctx, `SELECT a.segment_id, a.rule, a.source, a.target, a.reason, coalesce(u.name, ''), a.at FROM translation_accepted a
			JOIN translation_segments g ON g.id = a.segment_id LEFT JOIN users u ON u.id = a.user_id WHERE g.doc_id = ?`, d.id)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var id, rule string
			var m mark
			if err := rows.Scan(&id, &rule, &m.source, &m.target, &m.Reason, &m.By, &m.At); err != nil {
				rows.Close()
				return nil, err
			}
			marks[id+" "+rule] = m
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	text := map[string]tm.Segment{}
	for _, g := range segs {
		text[g.ID] = g
	}
	out := []Finding{}
	for _, f := range append(tm.Check(segs, terms, j.Src, t.Lang), tm.Across(segs)...) {
		x := Finding{Finding: f}
		if m, ok := marks[f.ID+" "+f.Rule]; ok && m.source == text[f.ID].Source && m.target == text[f.ID].Target {
			a := m.Accepted
			x.Accepted = &a
		}
		out = append(out, x)
	}
	return out, nil
}

func (s *Service) Check(ctx context.Context, p *policy.Principal, jobID, lang string) ([]Finding, error) {
	j, t, err := s.target(ctx, p, jobID, lang)
	if err != nil {
		return nil, err
	}
	return s.findings(ctx, p, j, t, nil)
}

func (s *Service) gateEdits(ctx context.Context, p *policy.Principal, jobID, lang string, edits []SegmentEdit) error {
	want, will := map[string]bool{}, map[string]string{}
	for _, e := range edits {
		if e.Target != nil {
			will[e.ID] = *e.Target
		}
		if e.State != nil && *e.State == tm.StateApproved {
			want[e.ID] = true
		}
	}
	if len(want) == 0 {
		return nil
	}
	j, t, err := s.target(ctx, p, jobID, lang)
	if err != nil {
		return err
	}
	return s.gate(ctx, p, j, t, want, will)
}

func (s *Service) gate(ctx context.Context, p *policy.Principal, j *Job, t *Target, want map[string]bool, will map[string]string) error {
	if !j.Strict {
		return nil
	}
	list, err := s.findings(ctx, p, j, t, will)
	if err != nil {
		return err
	}
	open := map[string]bool{}
	for _, f := range list {
		if f.Accepted == nil && (want == nil || want[f.ID]) {
			open[f.ID] = true
		}
	}
	if len(open) == 0 {
		return nil
	}
	return httpx.Fail(http.StatusConflict, "has_problems", "segments with open problems cannot be approved in this job; fix them, or accept each with a reason").With("left", len(open))
}

func (s *Service) one(ctx context.Context, p *policy.Principal, jobID, lang, segmentID string, write bool) (*Segment, *document, error) {
	_, t, err := s.target(ctx, p, jobID, lang)
	if err != nil {
		return nil, nil, err
	}
	for _, d := range t.docs {
		list, err := s.rows(ctx, d)
		if err != nil {
			return nil, nil, err
		}
		for _, g := range list {
			if g.ID != segmentID || g.fixed {
				continue
			}
			if write && (d.tgt < page.LevelContent || !p.CanWrite()) {
				return nil, nil, httpx.ErrForbidden
			}
			return g, d, nil
		}
	}
	return nil, nil, httpx.ErrNotFound
}

func (s *Service) Accept(ctx context.Context, p *policy.Principal, jobID, lang, segmentID, rule, reason string) error {
	g, d, err := s.one(ctx, p, jobID, lang, segmentID, true)
	if err != nil {
		return err
	}
	if p.IsAgent() {
		return httpx.Fail(http.StatusForbidden, "person_only", "a problem is accepted by a person, with a reason")
	}
	if rule == "" || len(rule) > 40 || rule == tm.RuleEmpty {
		return bad("bad_rule", "that problem cannot be accepted")
	}
	reason = strings.Join(strings.Fields(reason), " ")
	if reason == "" {
		_, err = s.Store.W.ExecContext(ctx, "DELETE FROM translation_accepted WHERE segment_id = ? AND rule = ?", g.ID, rule)
	} else {
		if utf8.RuneCountInString(reason) > maxReason {
			return bad("bad_reason", "a reason can be up to 500 characters")
		}
		_, err = s.Store.W.ExecContext(ctx, `INSERT INTO translation_accepted (segment_id, rule, source, target, reason, user_id, at) VALUES (?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (segment_id, rule) DO UPDATE SET source = excluded.source, target = excluded.target, reason = excluded.reason, user_id = excluded.user_id, at = excluded.at`, g.ID, rule, g.Source, g.Target, reason, p.UserID, store.NowMS())
	}
	if err == nil {
		s.announce(ctx, d.target)
	}
	return err
}

type Earlier struct {
	Target string `json:"target"`
	State  string `json:"state"`
	Origin string `json:"origin"`
	By     string `json:"by"`
	At     int64  `json:"at"`
}

func (s *Service) History(ctx context.Context, p *policy.Principal, jobID, lang, segmentID string) ([]Earlier, error) {
	g, _, err := s.one(ctx, p, jobID, lang, segmentID, false)
	if err != nil {
		return nil, err
	}
	rows, err := s.Store.R.QueryContext(ctx, "SELECT h.target, h.state, h.origin, coalesce(u.name, ''), h.at FROM translation_history h LEFT JOIN users u ON u.id = h.user_id WHERE h.segment_id = ? ORDER BY h.id DESC", g.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Earlier{}
	for rows.Next() {
		var x Earlier
		if err := rows.Scan(&x.Target, &x.State, &x.Origin, &x.By, &x.At); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func strictSet(ctx context.Context, tx *sql.Tx, id string, on bool) error {
	_, err := tx.ExecContext(ctx, "UPDATE translation_jobs SET strict = ? WHERE id = ?", store.Bool(on), id)
	return err
}
