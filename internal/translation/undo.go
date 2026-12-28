package translation

import (
	"context"
	"encoding/json"

	"github.com/nodemode-ai/form.md/internal/policy"
)

const UndoKind = "translation"

type UndoData struct {
	Job   string           `json:"job"`
	Lang  string           `json:"lang,omitempty"`
	State string           `json:"state,omitempty"`
	Made  bool             `json:"made,omitempty"`
	Prior []*Segment       `json:"prior,omitempty"`
	Wrote map[string]int64 `json:"wrote,omitempty"`
}

func (s *Service) Snapshot(ctx context.Context, p *policy.Principal, jobID, lang string) (*UndoData, error) {
	j, t, err := s.target(ctx, p, jobID, lang)
	if err != nil {
		return nil, err
	}
	out := &UndoData{Job: j.ID, Lang: t.Lang, State: t.State}
	for _, d := range t.docs {
		list, err := s.rows(ctx, d)
		if err != nil {
			return nil, err
		}
		for _, g := range list {
			if !g.fixed {
				g.Tags = nil
				out.Prior = append(out.Prior, g)
			}
		}
	}
	return out, nil
}

func (s *Service) Undo(ctx context.Context, p *policy.Principal, _ string, data json.RawMessage) error {
	var u UndoData
	if err := json.Unmarshal(data, &u); err != nil {
		return err
	}
	if u.Made {
		return s.Delete(ctx, p, u.Job)
	}
	s.CancelTask(u.Job, u.Lang)
	if len(u.Prior) > 0 {
		if err := s.Restore(ctx, p, u.Job, u.Lang, u.Prior, u.Wrote); err != nil {
			return err
		}
	}
	if u.State == "" || u.State == TargetApproved {
		return nil
	}
	_, err := s.UpdateTarget(ctx, p, u.Job, u.Lang, TargetInput{State: &u.State})
	return err
}
