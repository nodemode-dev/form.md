package translation

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/nodemode-ai/form.md/internal/audit"
	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/ids"
	"github.com/nodemode-ai/form.md/internal/policy"
	"github.com/nodemode-ai/form.md/internal/store"
	"github.com/nodemode-ai/form.md/internal/translation/tm"
)

const (
	ShareOpen = "open"
	ShareDone = "done"

	maxShares  = 50
	countBatch = 2000
)

type Share struct {
	ID       string `json:"id"`
	User     string `json:"user_id"`
	DueAt    int64  `json:"due_at"`
	State    string `json:"state"`
	Segments int    `json:"segments"`
	Words    int    `json:"words"`
	Left     int    `json:"left"`
	Done     int    `json:"done_words"`

	pos int
}

type ShareInput struct {
	User   string  `json:"user_id"`
	DueAt  int64   `json:"due_at"`
	Weight float64 `json:"weight"`
}

type SplitInput struct {
	People []ShareInput `json:"people"`
	Pages  bool         `json:"whole_pages"`
	Note   string       `json:"note"`
}

type ShareChange struct {
	User  *string `json:"user_id"`
	DueAt *int64  `json:"due_at"`
	State *string `json:"state"`
	From  string  `json:"from"`
	To    string  `json:"to"`
}

func (s *Service) shares(ctx context.Context, t *Target, jobID string) error {
	rows, err := s.Store.R.QueryContext(ctx, `SELECT h.id, h.user_id, h.due_at, h.state, h.pos, COUNT(g.id), COALESCE(SUM(MAX(g.words, 0)), 0),
		COALESCE(SUM(g.locked = 0 AND (g.target = '' OR g.state IN ('new', 'draft'))), 0),
		COALESCE(SUM(CASE WHEN g.locked = 1 OR (g.target != '' AND g.state NOT IN ('new', 'draft')) THEN MAX(g.words, 0) ELSE 0 END), 0)
		FROM translation_shares h LEFT JOIN translation_docs d ON d.job_id = h.job_id AND d.lang = h.lang
		LEFT JOIN translation_segments g ON g.doc_id = d.id AND g.share = h.id AND g.fixed = 0
		WHERE h.job_id = ? AND h.lang = ? GROUP BY h.id ORDER BY h.pos`, jobID, t.Lang)
	t.Shares, err = scanAll(rows, err, func(r *sql.Rows) (*Share, error) {
		var x Share
		err := r.Scan(&x.ID, &x.User, &x.DueAt, &x.State, &x.pos, &x.Segments, &x.Words, &x.Left, &x.Done)
		return &x, err
	})
	return err
}

func (s *Service) leads(ctx context.Context, p *policy.Principal, j *Job, t *Target) bool {
	if p.UserID == j.CreatedBy || p.UserID == t.Reviewer || p.UserID == t.Assignee {
		return true
	}
	a, err := s.Gate.Workspace(ctx, p, j.WorkspaceID)
	return err == nil && a.IsAdmin()
}

func (t *Target) shut(g *Segment, userID string) bool {
	if t.Leads || g.Share == "" {
		return false
	}
	return slices.ContainsFunc(t.Shares, func(x *Share) bool { return x.ID == g.Share && x.User != userID })
}

func (t *Target) share(id string) *Share {
	for _, x := range t.Shares {
		if x.ID == id {
			return x
		}
	}
	return nil
}

func (s *Service) notYours(ctx context.Context, t *Target, g *Segment) error {
	name := ""
	if x := t.share(g.Share); x != nil {
		name = s.nameOf(ctx, x.User)
	}
	return httpx.Fail(http.StatusForbidden, "not_your_part", "this segment is in the part of "+name).With("id", g.ID)
}

func portions(sizes, weights []float64) []int {
	total, sum := 0.0, 0.0
	for _, x := range sizes {
		total += x
	}
	for _, w := range weights {
		sum += w
	}
	out := make([]int, len(sizes))
	at, before, goal := 0, 0.0, total*weights[0]/sum
	for i, x := range sizes {
		rest := len(weights) - 1 - at
		if i > 0 && rest > 0 && (before+x/2 > goal || rest >= len(sizes)-i) {
			at++
			goal += total * weights[at] / sum
		}
		out[i] = at
		before += x
	}
	return out
}

func (s *Service) Split(ctx context.Context, p *policy.Principal, jobID, lang string, in SplitInput) (*Job, error) {
	j, t, err := s.target(ctx, p, jobID, lang)
	if err != nil {
		return nil, err
	}
	if !j.CanManage || !t.Leads {
		return nil, httpx.ErrForbidden
	}
	note, err := cleanNote(in.Note)
	if err != nil {
		return nil, err
	}
	if len(in.People) == 1 || len(in.People) > maxShares {
		return nil, bad("bad_split", fmt.Sprintf("a language is split between 2 and %d parts", maxShares))
	}
	weights := make([]float64, len(in.People))
	for i, x := range in.People {
		if x.User == "" {
			return nil, bad("bad_split", "name the person of each part")
		}
		if x.DueAt < 0 {
			return nil, bad("bad_due", "the due date is a time in milliseconds")
		}
		if err := s.able(ctx, t, x.User); err != nil {
			return nil, err
		}
		if weights[i] = x.Weight; weights[i] <= 0 {
			weights[i] = 1
		}
	}
	var releases []func()
	defer func() {
		for _, x := range releases {
			x()
		}
	}()
	type lump struct {
		ids  []string
		doc  string
		size float64
	}
	var lumps []*lump
	for _, d := range t.docs {
		releases = append(releases, s.hold(d.id))
		list, err := s.rows(ctx, d)
		if err != nil {
			return nil, err
		}
		last := ""
		for _, g := range list {
			key := g.Block + "|" + g.Part
			if len(lumps) == 0 || lumps[len(lumps)-1].doc != d.id || (!in.Pages && key != last) {
				lumps = append(lumps, &lump{doc: d.id})
			}
			last = key
			x := lumps[len(lumps)-1]
			x.ids = append(x.ids, g.ID)
			x.size += float64(max(g.words, 0))
		}
	}
	if len(in.People) > len(lumps) {
		return nil, bad("bad_split", "there are more parts than paragraphs to split")
	}
	sizes := make([]float64, len(lumps))
	for i, x := range lumps {
		sizes[i] = x.size + 0.001
	}
	now := store.NowMS()
	fresh := make([]string, len(in.People))
	err = s.Store.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM translation_shares WHERE job_id = ? AND lang = ?", j.ID, t.Lang); err != nil {
			return err
		}
		for i, x := range in.People {
			fresh[i] = ids.New()
			if _, err := tx.ExecContext(ctx, "INSERT INTO translation_shares (id, job_id, lang, pos, user_id, due_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)", fresh[i], j.ID, t.Lang, i, x.User, x.DueAt, now); err != nil {
				return err
			}
		}
		var at []int
		if len(fresh) > 0 {
			at = portions(sizes, weights)
		}
		for i, x := range lumps {
			id := ""
			if at != nil {
				id = fresh[at[i]]
			}
			for _, g := range x.ids {
				if _, err := tx.ExecContext(ctx, "UPDATE translation_segments SET share = ? WHERE id = ?", id, g); err != nil {
					return err
				}
			}
		}
		if len(fresh) > 0 && t.Assignee != "" {
			if _, err := tx.ExecContext(ctx, "UPDATE translation_targets SET assignee = '', updated_at = ? WHERE job_id = ? AND lang = ?", now, j.ID, t.Lang); err != nil {
				return err
			}
		}
		return s.record(ctx, tx, p, "split", j.WorkspaceID, t.docs[0].target, j.ID+" "+t.Lang+": "+strconv.Itoa(len(fresh))+" parts")
	})
	if err != nil {
		return nil, err
	}
	j, t, err = s.target(ctx, p, jobID, lang)
	if err != nil {
		return nil, err
	}
	for _, x := range t.Shares {
		s.tellShare(ctx, p, t, x, "assign", "translate your part, "+strconv.Itoa(x.Words)+" words", note, x.User)
	}
	s.announce(ctx, t.docs[0].target)
	return j, nil
}

func (s *Service) tellShare(ctx context.Context, p *policy.Principal, t *Target, x *Share, kind, what, note string, to ...string) {
	if s.Notes == nil {
		return
	}
	line := t.Lang + ": " + what
	if x != nil && x.DueAt > 0 {
		line += ", due " + time.UnixMilli(x.DueAt).UTC().Format("2006-01-02")
	}
	if note != "" {
		line += ". " + note
	}
	s.Notes.FromTranslation(ctx, p, kind, t.docs[0].target, line, to)
}

func (s *Service) UpdateShare(ctx context.Context, p *policy.Principal, jobID, lang, shareID string, in ShareChange) (*Job, error) {
	j, t, err := s.target(ctx, p, jobID, lang)
	if err != nil {
		return nil, err
	}
	x := t.share(shareID)
	if x == nil {
		return nil, policy.ErrHidden
	}
	mine := x.User == p.UserID && p.CanWrite()
	was := *x
	var changes []audit.Change
	if in.User != nil && *in.User != x.User {
		if *in.User == "" {
			return nil, bad("bad_split", "name the person of each part")
		}
		if err := s.able(ctx, t, *in.User); err != nil {
			return nil, err
		}
		changes = append(changes, audit.Change{Field: "user", Before: x.User, After: *in.User})
		x.User, x.State = *in.User, ShareOpen
	}
	if in.DueAt != nil && *in.DueAt != x.DueAt {
		if *in.DueAt < 0 {
			return nil, bad("bad_due", "the due date is a time in milliseconds")
		}
		changes = append(changes, audit.Change{Field: "due_at", Before: x.DueAt, After: *in.DueAt})
		x.DueAt = *in.DueAt
	}
	var moved []string
	if in.From != "" {
		if moved, err = s.stretch(ctx, t, in.From, in.To); err != nil {
			return nil, err
		}
		changes = append(changes, audit.Change{Field: "segments", After: len(moved)})
		x.State = ShareOpen
	}
	if len(changes) > 0 && (!j.CanManage || !t.Leads) {
		return nil, httpx.ErrForbidden
	}
	if in.State != nil && *in.State != x.State {
		if !mine && !(j.CanManage && t.Leads) {
			return nil, httpx.ErrForbidden
		}
		switch *in.State {
		case ShareDone:
			if x.Left > 0 || len(moved) > 0 {
				return nil, httpx.Fail(http.StatusConflict, "not_ready", fmt.Sprintf("%d segments are not translated yet", x.Left)).With("left", x.Left)
			}
		case ShareOpen:
		default:
			return nil, bad("bad_state", "a part is open or done")
		}
		changes = append(changes, audit.Change{Field: "state", Before: x.State, After: *in.State})
		x.State = *in.State
	}
	if len(changes) == 0 {
		return j, nil
	}
	err = s.Store.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "UPDATE translation_shares SET user_id = ?, reminded_at = CASE WHEN due_at = ? THEN reminded_at ELSE 0 END, due_at = ?, state = ?, updated_at = ? WHERE id = ?", x.User, x.DueAt, x.DueAt, x.State, store.NowMS(), x.ID); err != nil {
			return err
		}
		for _, id := range moved {
			if _, err := tx.ExecContext(ctx, "UPDATE translation_segments SET share = ? WHERE id = ?", x.ID, id); err != nil {
				return err
			}
		}
		return s.record(ctx, tx, p, "part_update", j.WorkspaceID, t.docs[0].target, j.ID+" "+t.Lang, changes...)
	})
	if err != nil {
		return nil, err
	}
	if x.User != was.User {
		s.tellShare(ctx, p, t, x, "assign", "translate your part, "+strconv.Itoa(x.Words)+" words", "", x.User)
	}
	if x.State == ShareDone && was.State != ShareDone {
		if err := s.handedIn(ctx, p, j, t, x); err != nil {
			return nil, err
		}
	}
	s.announce(ctx, t.docs[0].target)
	return s.Job(ctx, p, jobID)
}

func (s *Service) stretch(ctx context.Context, t *Target, from, to string) ([]string, error) {
	var out []string
	on := false
	for _, d := range t.docs {
		list, err := s.rows(ctx, d)
		if err != nil {
			return nil, err
		}
		for _, g := range list {
			if g.ID == from {
				on = true
			}
			if on {
				out = append(out, g.ID)
			}
			if on && g.ID == to {
				return out, nil
			}
		}
	}
	if on && to == "" {
		return out, nil
	}
	return nil, bad("bad_split", "the first segment must come before the last one")
}

func (s *Service) handedIn(ctx context.Context, p *policy.Principal, j *Job, t *Target, x *Share) error {
	open := 0
	for _, y := range t.Shares {
		if y.State != ShareDone {
			open++
		}
	}
	lead := j.CreatedBy
	if t.Assignee != "" {
		lead = t.Assignee
	}
	if open > 0 || (t.State != TargetNew && t.State != TargetTranslating) {
		s.tellShare(ctx, p, t, nil, "translation", s.nameOf(ctx, x.User)+" handed in a part, "+strconv.Itoa(open)+" still open", "", lead)
		return nil
	}
	if err := s.setState(ctx, j.ID, t.Lang, TargetReview); err != nil {
		return err
	}
	was := *t
	t.State = TargetReview
	s.notify(ctx, p, j, &was, t, "all parts are handed in")
	return nil
}

func (s *Service) reopenShares(ctx context.Context, docID string) error {
	_, err := s.Store.W.ExecContext(ctx, "UPDATE translation_shares SET state = 'open', updated_at = ? WHERE state = 'done' AND id IN (SELECT share FROM translation_segments WHERE doc_id = ? AND state = 'new' AND fixed = 0)", store.NowMS(), docID)
	return err
}

func (s *Service) remindShares(ctx context.Context, now int64) {
	rows, err := s.Store.R.QueryContext(ctx, `SELECT h.id, h.lang, h.user_id, COALESCE((SELECT d.target_page FROM translation_docs d WHERE d.job_id = h.job_id AND d.lang = h.lang ORDER BY d.pos LIMIT 1), '')
		FROM translation_shares h WHERE h.reminded_at = 0 AND h.due_at > 0 AND h.due_at <= ? AND h.state = 'open' LIMIT 200`, now)
	list, err := scanAll(rows, err, func(r *sql.Rows) ([4]string, error) {
		var x [4]string
		err := r.Scan(&x[0], &x[1], &x[2], &x[3])
		return x, err
	})
	if err != nil {
		return
	}
	for _, x := range list {
		if _, err := s.Store.W.ExecContext(ctx, "UPDATE translation_shares SET reminded_at = ? WHERE id = ?", now, x[0]); err != nil || s.Notes == nil || x[3] == "" {
			continue
		}
		s.Notes.FromTranslation(ctx, nil, "reminder", x[3], x[1]+": your part of the translation is due", []string{x[2]})
	}
}

func (s *Service) countWords(ctx context.Context) {
	for ctx.Err() == nil {
		rows, err := s.Store.R.QueryContext(ctx, "SELECT s.id, s.source, j.src FROM translation_segments s JOIN translation_docs d ON d.id = s.doc_id JOIN translation_jobs j ON j.id = d.job_id WHERE s.words < 0 LIMIT ?", countBatch)
		list, err := scanAll(rows, err, func(r *sql.Rows) ([3]string, error) {
			var x [3]string
			err := r.Scan(&x[0], &x[1], &x[2])
			return x, err
		})
		if err != nil || len(list) == 0 {
			return
		}
		if err := s.Store.Tx(ctx, func(tx *sql.Tx) error {
			for _, x := range list {
				n, _ := tm.Size(x[1], x[2])
				if _, err := tx.ExecContext(ctx, "UPDATE translation_segments SET words = ? WHERE id = ? AND source = ?", n, x[0], x[1]); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			s.Log.Warn("translation: counting words", "err", err)
			return
		}
	}
}

func (m module) mountShares(route func(string, handler)) {
	s := m.Service
	const at = "/api/translation/jobs/{id}/targets/{lang}/parts"
	route("PUT "+at, func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in SplitInput
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		j, err := s.Split(r.Context(), p, r.PathValue("id"), r.PathValue("lang"), in)
		return withJob(w, http.StatusOK, j, err)
	})
	route("PATCH "+at+"/{part}", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in ShareChange
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		j, err := s.UpdateShare(r.Context(), p, r.PathValue("id"), r.PathValue("lang"), strings.TrimSpace(r.PathValue("part")), in)
		return withJob(w, http.StatusOK, j, err)
	})
}
