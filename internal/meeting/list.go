package meeting

import (
	"context"
	"strings"

	"github.com/nodemode-ai/form.md/internal/page"
	"github.com/nodemode-ai/form.md/internal/policy"
)

type Listed struct {
	ID        string   `json:"id"`
	PageID    string   `json:"page_id"`
	Title     string   `json:"title"`
	BlockID   string   `json:"block_id"`
	Source    string   `json:"source"`
	State     string   `json:"state"`
	StartedAt int64    `json:"started_at"`
	Seconds   int64    `json:"seconds"`
	Speakers  []string `json:"speakers"`
	Readable  bool     `json:"readable"`
	Why       string   `json:"why,omitempty"`
}

func (s *Service) List(ctx context.Context, p *policy.Principal, workspaceID, pageID string, limit int) ([]Listed, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	rows, err := s.Store.R.QueryContext(ctx, `SELECT m.id, m.page_id, g.title, m.block_id, m.source, m.state, m.started_at, m.agents, coalesce((SELECT max(l.end_ms) FROM meeting_lines l WHERE l.meeting_id = m.id AND l.gone = 0), 0)
		FROM meetings m JOIN pages g ON g.id = m.page_id WHERE (? = '' OR g.workspace_id = ?) AND (? = '' OR m.page_id = ?) ORDER BY m.started_at DESC LIMIT 1000`, workspaceID, workspaceID, pageID, pageID)
	if err != nil {
		return nil, err
	}
	type found struct {
		Listed
		agents string
	}
	var all []found
	for rows.Next() {
		var x found
		if err := rows.Scan(&x.ID, &x.PageID, &x.Title, &x.BlockID, &x.Source, &x.State, &x.StartedAt, &x.agents, &x.Seconds); err != nil {
			rows.Close()
			return nil, err
		}
		x.Seconds /= 1000
		all = append(all, x)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := []Listed{}
	for _, x := range all {
		if len(out) == limit {
			break
		}
		if level, _, err := s.Pages.Level(ctx, p, x.PageID); err != nil || level < page.LevelView {
			continue
		}
		x.Speakers, x.Readable = []string{}, true
		if p.IsAgent() && x.agents == AgentsOff {
			x.Readable, x.Why = false, "agents are not allowed to read this meeting"
		} else if p.IsAgent() && x.agents == AgentsAfter && x.State != StateDone {
			x.Readable, x.Why = false, "agents may read this meeting when it is finished"
		}
		if x.Readable {
			who, err := s.speakers(ctx, s.Store.R, x.ID)
			if err != nil {
				return nil, err
			}
			for _, w := range who {
				if w.Name != "" {
					x.Speakers = append(x.Speakers, w.Name)
				}
			}
		}
		out = append(out, x.Listed)
	}
	return out, nil
}

func (v *View) Between(from, to int64) *View {
	out := &View{Meeting: v.Meeting, Speakers: v.Speakers, Whole: v.Whole}
	for _, l := range v.Lines {
		if !l.Gone && l.End > from && (to <= 0 || l.Start < to) && strings.TrimSpace(l.Text) != "" {
			out.Lines = append(out.Lines, l)
		}
	}
	return out
}
