package translation

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/nodemode-ai/form.md/internal/audit"
	"github.com/nodemode-ai/form.md/internal/doc"
	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/ids"
	"github.com/nodemode-ai/form.md/internal/page"
	"github.com/nodemode-ai/form.md/internal/policy"
	"github.com/nodemode-ai/form.md/internal/store"
	"github.com/nodemode-ai/form.md/internal/translation/tm"
)

type PageRef struct {
	Source      string   `json:"source_page"`
	Target      string   `json:"target_page"`
	Title       string   `json:"title"`
	TargetTitle string   `json:"target_title"`
	Access      string   `json:"access"`
	Progress    Progress `json:"progress"`
}

type Progress struct {
	Total      int `json:"total"`
	New        int `json:"new"`
	Draft      int `json:"draft"`
	Translated int `json:"translated"`
	Reviewed   int `json:"reviewed"`
	Approved   int `json:"approved"`
	Changed    int `json:"changed"`
	Words      int `json:"words"`
	DoneWords  int `json:"done_words"`
}

func (a *Progress) add(b Progress) {
	a.Total += b.Total
	a.New += b.New
	a.Draft += b.Draft
	a.Translated += b.Translated
	a.Reviewed += b.Reviewed
	a.Approved += b.Approved
	a.Changed += b.Changed
	a.Words += b.Words
	a.DoneWords += b.DoneWords
}

type Target struct {
	Lang       string    `json:"lang"`
	State      string    `json:"state"`
	Assignee   string    `json:"assignee"`
	Reviewer   string    `json:"reviewer"`
	DueAt      int64     `json:"due_at"`
	UpdatedAt  int64     `json:"updated_at"`
	Pages      []PageRef `json:"pages"`
	Progress   Progress  `json:"progress"`
	Task       *Task     `json:"task,omitempty"`
	CanEdit    bool      `json:"can_edit"`
	CanApprove bool      `json:"can_approve"`
	Shares     []*Share  `json:"parts"`

	Leads bool `json:"leads"`

	docs []*document
}

type Job struct {
	ID          string    `json:"id"`
	WorkspaceID string    `json:"workspace_id"`
	Title       string    `json:"title"`
	SourceKind  string    `json:"source_kind"`
	Format      string    `json:"format"`
	Src         string    `json:"src"`
	State       string    `json:"state"`
	Note        string    `json:"note"`
	ShareMemory bool      `json:"share_memory"`
	Repeats     string    `json:"repeats"`
	Strict      bool      `json:"strict"`
	File        string    `json:"file,omitempty"`
	Kept        string    `json:"kept,omitempty"`
	ProjectID   string    `json:"project_id,omitempty"`
	CreatedAt   int64     `json:"created_at"`
	CreatedBy   string    `json:"created_by"`
	UpdatedAt   int64     `json:"updated_at"`
	CanManage   bool      `json:"can_manage"`
	Targets     []*Target `json:"targets"`

	named string
}

type document struct {
	id      string
	job     string
	lang    string
	pos     int
	source  string
	target  string
	whole   bool
	outline []mark

	src page.Level
	tgt page.Level
}

const docColumns = "d.id, d.job_id, d.lang, d.pos, d.source_page, d.target_page, d.whole, d.outline"

func scanDoc(rows *sql.Rows) (*document, error) {
	var d document
	var whole int
	var raw string
	if err := rows.Scan(&d.id, &d.job, &d.lang, &d.pos, &d.source, &d.target, &whole, &raw); err != nil {
		return nil, err
	}
	d.whole = whole == 1
	_ = json.Unmarshal([]byte(raw), &d.outline)
	return &d, nil
}

const jobColumns = "j.id, j.workspace_id, j.title, j.source_kind, j.format, j.src, j.note, j.share_memory, j.repeats, j.strict, COALESCE(j.project_id, ''), j.created_at, j.created_by, j.updated_at"

func scanJob(row interface{ Scan(...any) error }) (*Job, error) {
	var j Job
	var share int
	err := row.Scan(&j.ID, &j.WorkspaceID, &j.Title, &j.SourceKind, &j.Format, &j.Src, &j.Note, &share, &j.Repeats, &j.Strict, &j.ProjectID, &j.CreatedAt, &j.CreatedBy, &j.UpdatedAt)
	j.ShareMemory, j.named = share == 1, j.Title
	return &j, err
}

func (s *Service) loadJob(ctx context.Context, id string) (*Job, error) {
	j, err := scanJob(s.Store.R.QueryRowContext(ctx, "SELECT "+jobColumns+" FROM translation_jobs j WHERE j.id = ?", id))
	if err != nil {
		return nil, store.NoRows(err)
	}
	return j, nil
}

func (s *Service) progress(ctx context.Context, docID string) (Progress, error) {
	var out Progress
	rows, err := s.Store.R.QueryContext(ctx, "SELECT state, COUNT(*), SUM(before != ''), SUM(MAX(words, 0)), SUM(CASE WHEN locked = 1 THEN MAX(words, 0) ELSE 0 END) FROM translation_segments WHERE doc_id = ? AND fixed = 0 GROUP BY state", docID)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var state string
		var n, changed, words, locked int
		if err := rows.Scan(&state, &n, &changed, &words, &locked); err != nil {
			return out, err
		}
		out.Total += n
		out.Changed += changed
		out.Words += words
		if settled(state) {
			out.DoneWords += words
		} else {
			out.DoneWords += locked
		}
		switch state {
		case tm.StateNew:
			out.New = n
		case tm.StateDraft:
			out.Draft = n
		case tm.StateTranslated:
			out.Translated = n
		case tm.StateReviewed:
			out.Reviewed = n
		case tm.StateApproved:
			out.Approved = n
		}
	}
	return out, rows.Err()
}

func (s *Service) fill(ctx context.Context, p *policy.Principal, j *Job) error {
	targets, err := s.targets(ctx, j.ID)
	if err != nil {
		return err
	}
	rows, err := s.Store.R.QueryContext(ctx, "SELECT "+docColumns+" FROM translation_docs d WHERE d.job_id = ? ORDER BY d.lang, d.pos", j.ID)
	docs, err := scanAll(rows, err, scanDoc)
	if err != nil {
		return err
	}
	manage, seen := len(docs) > 0, 0
	for _, t := range targets {
		t.Pages = []PageRef{}
		t.CanEdit, t.CanApprove = true, true
		for _, d := range docs {
			if d.lang != t.Lang {
				continue
			}
			d.src, d.tgt = s.level(ctx, p, d.source), s.level(ctx, p, d.target)
			if d.src < page.LevelEdit && !(d.src >= page.LevelContent && j.CreatedBy == p.UserID) {
				manage = false
			}
			t.CanEdit = t.CanEdit && d.tgt >= page.LevelContent && d.src >= page.LevelView
			t.CanApprove = t.CanApprove && s.approver(p, t, d)
			if d.src < page.LevelView || d.tgt < page.LevelView {
				continue
			}
			seen++
			ref := PageRef{Source: d.source, Target: d.target, Access: d.tgt.String()}
			if m, err := s.Pages.Load(ctx, d.source); err == nil {
				ref.Title = m.Title
			}
			if m, err := s.Pages.Load(ctx, d.target); err == nil {
				ref.TargetTitle = m.Title
			}
			if ref.Progress, err = s.progress(ctx, d.id); err != nil {
				return err
			}
			t.Progress.add(ref.Progress)
			t.Pages = append(t.Pages, ref)
			t.docs = append(t.docs, d)
		}
		if len(t.docs) > 0 {
			if err := s.shares(ctx, t, j.ID); err != nil {
				return err
			}
			t.Leads = len(t.Shares) == 0 || s.leads(ctx, p, j, t)
			t.Task = s.task(j.ID, t.Lang)
			j.Targets = append(j.Targets, t)
		}
	}
	if seen == 0 {
		return policy.ErrHidden
	}
	if j.named == "" {
		j.Title = j.Targets[0].Pages[0].Title
	}
	j.File, j.Kept = s.keptName(ctx, j.ID)
	j.CanManage = manage && p.CanWrite()
	j.State = jobState(j.Targets)
	return nil
}

func jobState(list []*Target) string {
	order := []string{TargetNew, TargetTranslating, TargetReview, TargetApproved}
	low, high := len(order)-1, 0
	for _, t := range list {
		i := slices.Index(order, t.State)
		low, high = min(low, i), max(high, i)
	}
	if low == 0 && high > 0 {
		return TargetTranslating
	}
	return order[low]
}

func (s *Service) approver(p *policy.Principal, t *Target, d *document) bool {
	return p.CanWrite() && d.src >= page.LevelView && (d.tgt >= page.LevelEdit || (d.tgt >= page.LevelContent && t.Reviewer != "" && t.Reviewer == p.UserID))
}

func (s *Service) targets(ctx context.Context, jobID string) ([]*Target, error) {
	rows, err := s.Store.R.QueryContext(ctx, "SELECT lang, state, assignee, reviewer, due_at, updated_at FROM translation_targets WHERE job_id = ? ORDER BY lang", jobID)
	return scanAll(rows, err, func(r *sql.Rows) (*Target, error) {
		var t Target
		err := r.Scan(&t.Lang, &t.State, &t.Assignee, &t.Reviewer, &t.DueAt, &t.UpdatedAt)
		return &t, err
	})
}

func (s *Service) Job(ctx context.Context, p *policy.Principal, id string) (*Job, error) {
	j, err := s.loadJob(ctx, id)
	if err != nil {
		return nil, err
	}
	return j, s.fill(ctx, p, j)
}

func (s *Service) target(ctx context.Context, p *policy.Principal, jobID, lang string) (*Job, *Target, error) {
	j, err := s.Job(ctx, p, jobID)
	if err != nil {
		return nil, nil, err
	}
	for _, t := range j.Targets {
		if strings.EqualFold(t.Lang, lang) {
			return j, t, nil
		}
	}
	return nil, nil, policy.ErrHidden
}

type ListInput struct {
	WorkspaceID string
	PageID      string
	Mine        bool
	State       string
	ProjectID   string
	Grouped     bool
}

func (s *Service) Jobs(ctx context.Context, p *policy.Principal, in ListInput) ([]*Job, error) {
	q, args := "SELECT "+jobColumns+" FROM translation_jobs j WHERE 1 = 1", []any{}
	if in.WorkspaceID != "" {
		q += " AND j.workspace_id = ?"
		args = append(args, in.WorkspaceID)
	}
	if in.ProjectID != "" {
		q += " AND j.project_id = ?"
		args = append(args, in.ProjectID)
	}
	if in.Grouped {
		q += " AND j.project_id IS NOT NULL"
	}
	if in.PageID != "" {
		q += " AND EXISTS (SELECT 1 FROM translation_docs d WHERE d.job_id = j.id AND (d.source_page = ? OR d.target_page = ?))"
		args = append(args, in.PageID, in.PageID)
	}
	if in.Mine {
		q += " AND EXISTS (SELECT 1 FROM translation_targets t WHERE t.job_id = j.id AND (t.assignee = ? OR t.reviewer = ? OR EXISTS (SELECT 1 FROM translation_shares h WHERE h.job_id = t.job_id AND h.lang = t.lang AND h.user_id = ?)))"
		args = append(args, p.UserID, p.UserID, p.UserID)
	}
	rows, err := s.Store.R.QueryContext(ctx, q+" ORDER BY j.created_at DESC, j.id LIMIT 1000", args...)
	list, err := scanAll(rows, err, func(r *sql.Rows) (*Job, error) { return scanJob(r) })
	if err != nil {
		return nil, err
	}
	out := []*Job{}
	reach := map[string]bool{}
	for _, j := range list {
		ok, known := reach[j.WorkspaceID]
		if !known {
			ok = s.Pages.Reach(ctx, p, j.WorkspaceID) == nil
			reach[j.WorkspaceID] = ok
		}
		if !ok {
			continue
		}
		if err := s.fill(ctx, p, j); err != nil {
			if hidden(err) {
				continue
			}
			return nil, err
		}
		if in.State == "" || in.State == j.State {
			out = append(out, j)
		}
	}
	return out, nil
}

type CreateInput struct {
	Page        string   `json:"page"`
	Pages       []string `json:"pages"`
	Title       string   `json:"title"`
	Src         string   `json:"src"`
	Targets     []string `json:"targets"`
	Assignee    string   `json:"assignee"`
	Reviewer    string   `json:"reviewer"`
	DueAt       int64    `json:"due_at"`
	Note        string   `json:"note"`
	ShareMemory bool     `json:"share_memory"`
	Repeats     string   `json:"repeats"`
	ProjectID   string   `json:"project_id"`

	kind   string
	format string
	seeds  map[string]map[string]seed

	seedLang string
}

func languages(src string, targets []string) (string, []string, error) {
	from, err := cleanLang(src)
	if err != nil {
		return "", nil, err
	}
	var out []string
	for _, raw := range targets {
		lang, err := cleanLang(raw)
		if err != nil {
			return "", nil, err
		}
		if lang == from {
			return "", nil, bad("same_language", "a target language must differ from the source language")
		}
		if !slices.Contains(out, lang) {
			out = append(out, lang)
		}
	}
	if len(out) == 0 {
		return "", nil, bad("bad_language", "name at least one target language")
	}
	if len(out) > maxLangs {
		return "", nil, bad("too_many", fmt.Sprintf("a job can have up to %d target languages", maxLangs))
	}
	return from, out, nil
}

func cleanNote(n string) (string, error) {
	n = strings.TrimSpace(n)
	if utf8.RuneCountInString(n) > maxNote {
		return "", bad("note_too_long", fmt.Sprintf("a note can be up to %d characters", maxNote))
	}
	return n, nil
}

func (s *Service) Create(ctx context.Context, p *policy.Principal, in CreateInput) (*Job, error) {
	if !p.CanWrite() {
		return nil, httpx.ErrReadOnly
	}
	src, langs, err := languages(in.Src, in.Targets)
	if err != nil {
		return nil, err
	}
	note, err := cleanNote(in.Note)
	if err != nil {
		return nil, err
	}
	if in.DueAt < 0 {
		return nil, bad("bad_due", "the due date is a time in milliseconds")
	}
	repeats, err := cleanRepeats(cmp.Or(in.Repeats, RepeatsForward))
	if err != nil {
		return nil, err
	}
	list := in.Pages
	if in.Page != "" {
		list = append([]string{in.Page}, list...)
	}
	var sources []*page.Meta
	seen := map[string]bool{}
	for _, id := range list {
		if seen[id] {
			continue
		}
		seen[id] = true
		m, err := s.Pages.Writable(ctx, p, id)
		if err != nil {
			return nil, err
		}
		if m.Kind != "doc" {
			return nil, bad("bad_page", "a database cannot be translated as a page; choose its pages")
		}
		if len(sources) > 0 && sources[0].WorkspaceID != m.WorkspaceID {
			return nil, bad("two_workspaces", "the pages of one job must be in the same workspace")
		}
		sources = append(sources, m)
	}
	if len(sources) == 0 {
		return nil, bad("bad_page", "name the page or pages to translate")
	}
	if len(sources) > maxPages {
		return nil, bad("too_many", fmt.Sprintf("a job can have up to %d pages", maxPages))
	}
	var group *Project
	var under any
	if in.ProjectID != "" {
		if group, err = s.joinable(ctx, p, in.ProjectID, sources[0].WorkspaceID); err != nil {
			return nil, err
		}
		under = group.ID
	}
	title := strings.Join(strings.Fields(in.Title), " ")
	if r := []rune(title); len(r) > page.MaxTitle {
		title = string(r[:page.MaxTitle])
	}
	if in.kind == "" {
		in.kind = KindPage
	}
	now := store.NowMS()
	j := &Job{ID: ids.New(), WorkspaceID: sources[0].WorkspaceID, Title: title, SourceKind: in.kind, Format: in.format, Src: src, Note: note, ShareMemory: in.ShareMemory, Repeats: repeats, CreatedAt: now, CreatedBy: p.UserID, UpdatedAt: now}
	err = s.Store.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO translation_jobs (id, workspace_id, title, source_kind, format, src, note, share_memory, repeats, project_id, created_at, created_by, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			j.ID, j.WorkspaceID, j.Title, j.SourceKind, j.Format, j.Src, j.Note, store.Bool(j.ShareMemory), j.Repeats, under, now, p.UserID, now); err != nil {
			return err
		}
		return s.record(ctx, tx, p, "job_create", j.WorkspaceID, sources[0].ID, j.ID+" "+src+" > "+strings.Join(langs, ", "))
	})
	if err != nil {
		return nil, err
	}
	var made []string
	for _, lang := range langs {
		var got []string
		seeds := in.seeds
		if !sameLang(lang, in.seedLang) {
			seeds = bare(seeds)
		}
		if got, err = s.addTarget(ctx, p, j, lang, sources, seeds); err != nil {
			made = append(made, got...)
			break
		}
		made = append(made, got...)
	}
	if err == nil && group != nil {
		var whole *Job
		if whole, err = s.Job(ctx, p, j.ID); err == nil {
			err = s.staff(ctx, p, whole, group, in)
		}
	} else if err == nil && (in.Assignee != "" || in.Reviewer != "" || in.DueAt > 0) {
		for _, lang := range langs {
			if _, err = s.UpdateTarget(ctx, p, j.ID, lang, TargetInput{Assignee: &in.Assignee, Reviewer: &in.Reviewer, DueAt: &in.DueAt}); err != nil {
				break
			}
		}
	}
	if err != nil {
		_, _ = s.Store.W.ExecContext(context.WithoutCancel(ctx), "DELETE FROM translation_jobs WHERE id = ?", j.ID)
		s.discard(context.WithoutCancel(ctx), p, made)
		return nil, err
	}
	return s.Job(ctx, p, j.ID)
}

func (s *Service) discard(ctx context.Context, p *policy.Principal, pages []string) {
	for _, id := range pages {
		if _, err := s.Pages.TrashPage(ctx, p, id); err != nil {
			s.Log.Warn("translation: clearing up a page", "page", id, "err", err)
		}
	}
}

func (s *Service) begin(ctx context.Context, p *policy.Principal, pageID string, nodes []*doc.Node) error {
	old, err := s.Docs.PageNodes(ctx, pageID)
	if err != nil {
		return err
	}
	edits := []doc.Edit{{Op: "insert", Nodes: nodes, Where: "start"}}
	for _, n := range old {
		if id := attr(n, "id"); id != "" {
			edits = append(edits, doc.Edit{Op: "delete", Block: id})
		}
	}
	_, err = s.Docs.Apply(ctx, p, pageID, edits, nil)
	return err
}

func targetTitle(title, lang string) string {
	suffix := " (" + lang + ")"
	r := []rune(title)
	if n := page.MaxTitle - utf8.RuneCountInString(suffix); len(r) > n {
		r = r[:n]
	}
	return string(r) + suffix
}

func (s *Service) addTarget(ctx context.Context, p *policy.Principal, j *Job, lang string, sources []*page.Meta, seeds map[string]map[string]seed) ([]string, error) {
	var made []string
	if _, err := s.Store.W.ExecContext(ctx, "INSERT INTO translation_targets (job_id, lang, updated_at) VALUES (?, ?, ?)", j.ID, lang, store.NowMS()); err != nil {
		return made, err
	}
	for i, m := range sources {
		nodes, err := s.Docs.PageNodes(ctx, m.ID)
		if err != nil {
			return made, err
		}
		t, err := s.Pages.Create(ctx, p, page.CreateInput{WorkspaceID: m.WorkspaceID, ParentID: m.ID, Title: targetTitle(m.Title, lang)})
		if err != nil {
			return made, err
		}
		made = append(made, t.ID)
		up := page.UpdateInput{Icon: &m.Icon, Cover: &m.Cover, Description: &m.Description}
		if len(m.Style) > 0 {
			up.Style = &m.Style
		}
		if _, err := s.Pages.Update(ctx, p, t.ID, up); err != nil {
			s.Log.Info("translation: page dress not copied", "page", t.ID, "err", err)
		}
		if len(nodes) > 0 {
			if err := s.begin(ctx, p, t.ID, nodes); err != nil {
				return made, err
			}
		}
		shape, _ := json.Marshal(outline(nodes))
		d := &document{id: ids.New(), job: j.ID, lang: lang, pos: i, source: m.ID, target: t.ID, whole: j.Format == "xliff", outline: outline(nodes)}
		if _, err := s.Store.W.ExecContext(ctx, "INSERT INTO translation_docs (id, job_id, lang, pos, source_page, target_page, whole, outline) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
			d.id, d.job, d.lang, d.pos, d.source, d.target, store.Bool(d.whole), string(shape)); err != nil {
			return made, err
		}
		if err := s.first(ctx, p, j, d, m, nodes, seeds[m.ID]); err != nil {
			return made, err
		}
	}
	return made, nil
}

func (s *Service) AddTarget(ctx context.Context, p *policy.Principal, jobID, raw string) (*Job, error) {
	j, err := s.Job(ctx, p, jobID)
	if err != nil {
		return nil, err
	}
	if !j.CanManage {
		return nil, httpx.ErrForbidden
	}
	lang, err := cleanLang(raw)
	if err != nil {
		return nil, err
	}
	if lang == j.Src {
		return nil, bad("same_language", "a target language must differ from the source language")
	}
	for _, t := range j.Targets {
		if t.Lang == lang {
			return nil, httpx.Fail(http.StatusConflict, "target_exists", "the job already has that language")
		}
	}
	if len(j.Targets) >= maxLangs {
		return nil, bad("too_many", fmt.Sprintf("a job can have up to %d target languages", maxLangs))
	}
	var sources []*page.Meta
	for _, d := range j.Targets[0].docs {
		m, err := s.Pages.Writable(ctx, p, d.source)
		if err != nil {
			return nil, err
		}
		sources = append(sources, m)
	}
	made, err := s.addTarget(ctx, p, j, lang, sources, nil)
	if err != nil {
		_, _ = s.Store.W.ExecContext(context.WithoutCancel(ctx), "DELETE FROM translation_targets WHERE job_id = ? AND lang = ?", j.ID, lang)
		s.discard(context.WithoutCancel(ctx), p, made)
		return nil, err
	}
	if err := s.record(ctx, nil, p, "target_add", j.WorkspaceID, sources[0].ID, j.ID+" "+lang); err != nil {
		return nil, err
	}
	return s.Job(ctx, p, j.ID)
}

func (s *Service) RemoveTarget(ctx context.Context, p *policy.Principal, jobID, lang string) error {
	j, t, err := s.target(ctx, p, jobID, lang)
	if err != nil {
		return err
	}
	if !j.CanManage {
		return httpx.ErrForbidden
	}
	if len(j.Targets) == 1 {
		return httpx.Fail(http.StatusConflict, "last_target", "a job keeps at least one language; delete the job instead")
	}
	s.CancelTask(j.ID, t.Lang)
	return s.Store.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM translation_targets WHERE job_id = ? AND lang = ?", j.ID, t.Lang); err != nil {
			return err
		}
		return s.record(ctx, tx, p, "target_remove", j.WorkspaceID, t.docs[0].source, j.ID+" "+t.Lang)
	})
}

func (s *Service) Delete(ctx context.Context, p *policy.Principal, jobID string) error {
	j, err := s.Job(ctx, p, jobID)
	if err != nil {
		return err
	}
	if !j.CanManage {
		return httpx.ErrForbidden
	}
	for _, t := range j.Targets {
		s.CancelTask(j.ID, t.Lang)
	}
	return s.Store.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM translation_jobs WHERE id = ?", j.ID); err != nil {
			return err
		}
		return s.record(ctx, tx, p, "job_delete", j.WorkspaceID, j.Targets[0].docs[0].source, j.ID+" "+j.Title)
	})
}

type JobInput struct {
	Title       *string `json:"title"`
	Note        *string `json:"note"`
	ShareMemory *bool   `json:"share_memory"`
	Repeats     *string `json:"repeats"`
	Strict      *bool   `json:"strict"`
	ProjectID   *string `json:"project_id"`
}

func (s *Service) Update(ctx context.Context, p *policy.Principal, jobID string, in JobInput) (*Job, error) {
	j, err := s.Job(ctx, p, jobID)
	if err != nil {
		return nil, err
	}
	if !j.CanManage {
		return nil, httpx.ErrForbidden
	}
	var changes []audit.Change
	title, note, share, repeats := j.named, j.Note, j.ShareMemory, j.Repeats
	if in.Title != nil {
		title = strings.Join(strings.Fields(*in.Title), " ")
		if title == "" || utf8.RuneCountInString(title) > page.MaxTitle {
			return nil, bad("bad_title", "a job needs a title of up to 500 characters")
		}
		changes = append(changes, audit.Change{Field: "title", Before: j.Title, After: title})
	}
	if in.Note != nil {
		if note, err = cleanNote(*in.Note); err != nil {
			return nil, err
		}
		changes = append(changes, audit.Change{Field: "note", Before: j.Note, After: note})
	}
	if in.ShareMemory != nil {
		share = *in.ShareMemory
		changes = append(changes, audit.Change{Field: "share_memory", Before: j.ShareMemory, After: share})
	}
	if in.Repeats != nil {
		if repeats, err = cleanRepeats(*in.Repeats); err != nil {
			return nil, err
		}
		changes = append(changes, audit.Change{Field: "repeats", Before: j.Repeats, After: repeats})
	}
	if in.Strict != nil && *in.Strict != j.Strict {
		changes = append(changes, audit.Change{Field: "strict", Before: j.Strict, After: *in.Strict})
	}
	if in.ProjectID != nil && *in.ProjectID != j.ProjectID {
		if *in.ProjectID != "" {
			if _, err := s.joinable(ctx, p, *in.ProjectID, j.WorkspaceID); err != nil {
				return nil, err
			}
		}
		changes = append(changes, audit.Change{Field: "project_id", Before: j.ProjectID, After: *in.ProjectID})
	}
	if len(changes) == 0 {
		return j, nil
	}
	err = s.Store.Tx(ctx, func(tx *sql.Tx) error {
		if in.ProjectID != nil {
			if _, err := tx.ExecContext(ctx, "UPDATE translation_jobs SET project_id = NULLIF(?, '') WHERE id = ?", *in.ProjectID, j.ID); err != nil {
				return err
			}
		}
		if in.Strict != nil {
			if err := strictSet(ctx, tx, j.ID, *in.Strict); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, "UPDATE translation_jobs SET title = ?, note = ?, share_memory = ?, repeats = ?, updated_at = ? WHERE id = ?", title, note, store.Bool(share), repeats, store.NowMS(), j.ID); err != nil {
			return err
		}
		return s.record(ctx, tx, p, "job_update", j.WorkspaceID, j.Targets[0].docs[0].source, j.ID, changes...)
	})
	if err != nil {
		return nil, err
	}
	return s.Job(ctx, p, jobID)
}

type TargetInput struct {
	Assignee *string `json:"assignee"`
	Reviewer *string `json:"reviewer"`
	DueAt    *int64  `json:"due_at"`
	State    *string `json:"state"`
	Note     string  `json:"note"`
}

func (s *Service) able(ctx context.Context, t *Target, userID string) error {
	if userID == "" {
		return nil
	}
	q := s.person(ctx, userID)
	for _, d := range t.docs {
		if q == nil || s.level(ctx, q, d.source) < page.LevelView || s.level(ctx, q, d.target) < page.LevelContent {
			return httpx.Fail(http.StatusBadRequest, "cannot_edit", "that person cannot edit the translated page; share it with them first")
		}
	}
	return nil
}

func (s *Service) UpdateTarget(ctx context.Context, p *policy.Principal, jobID, lang string, in TargetInput) (*Job, error) {
	j, t, err := s.target(ctx, p, jobID, lang)
	if err != nil {
		return nil, err
	}
	note, err := cleanNote(in.Note)
	if err != nil {
		return nil, err
	}
	was := *t
	var changes []audit.Change
	if in.Assignee != nil && *in.Assignee != t.Assignee {
		if err := s.able(ctx, t, *in.Assignee); err != nil {
			return nil, err
		}
		changes = append(changes, audit.Change{Field: "assignee", Before: t.Assignee, After: *in.Assignee})
		t.Assignee = *in.Assignee
	}
	if in.Reviewer != nil && *in.Reviewer != t.Reviewer {
		if err := s.able(ctx, t, *in.Reviewer); err != nil {
			return nil, err
		}
		changes = append(changes, audit.Change{Field: "reviewer", Before: t.Reviewer, After: *in.Reviewer})
		t.Reviewer = *in.Reviewer
	}
	if in.DueAt != nil && *in.DueAt != t.DueAt {
		if *in.DueAt < 0 {
			return nil, bad("bad_due", "the due date is a time in milliseconds")
		}
		changes = append(changes, audit.Change{Field: "due_at", Before: t.DueAt, After: *in.DueAt})
		t.DueAt = *in.DueAt
	}
	if len(changes) > 0 && !j.CanManage {
		return nil, httpx.ErrForbidden
	}
	if in.State != nil && *in.State != t.State {
		if err := s.advance(ctx, p, j, &was, *in.State); err != nil {
			return nil, err
		}
		changes = append(changes, audit.Change{Field: "state", Before: t.State, After: *in.State})
		t.State = *in.State
	}
	if len(changes) == 0 {
		return j, nil
	}
	err = s.Store.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `UPDATE translation_targets SET assignee = ?, reviewer = ?, reminded_at = CASE WHEN due_at = ? THEN reminded_at ELSE 0 END, due_at = ?, state = ?, updated_at = ? WHERE job_id = ? AND lang = ?`,
			t.Assignee, t.Reviewer, t.DueAt, t.DueAt, t.State, store.NowMS(), j.ID, t.Lang); err != nil {
			return err
		}
		return s.record(ctx, tx, p, "target_update", j.WorkspaceID, t.docs[0].target, j.ID+" "+t.Lang, changes...)
	})
	if err != nil {
		return nil, err
	}
	s.notify(ctx, p, j, &was, t, note)
	for _, d := range t.docs {
		s.announce(ctx, d.target)
	}
	return s.Job(ctx, p, jobID)
}

func (s *Service) advance(ctx context.Context, p *policy.Principal, j *Job, t *Target, next string) error {
	switch next {
	case TargetNew, TargetTranslating, TargetReview:
		if t.State == TargetApproved && !t.CanApprove {
			return httpx.ErrForbidden
		}
		if !t.CanEdit || !p.CanWrite() {
			return httpx.ErrForbidden
		}
		if next == TargetReview && !t.Leads && slices.ContainsFunc(t.Shares, func(x *Share) bool { return x.State != ShareDone }) {
			return httpx.Fail(http.StatusConflict, "parts_open", "other people have not handed in their parts yet; hand in yours")
		}
		return nil
	case TargetApproved:
		if !t.CanApprove {
			return httpx.ErrForbidden
		}
		left := 0
		for _, d := range t.docs {
			var n int
			if err := s.Store.R.QueryRowContext(ctx, "SELECT COUNT(*) FROM translation_segments WHERE doc_id = ? AND fixed = 0 AND locked = 0 AND (target = '' OR state IN ('new', 'draft'))", d.id).Scan(&n); err != nil {
				return err
			}
			left += n
		}
		if left > 0 {
			return httpx.Fail(http.StatusConflict, "not_ready", fmt.Sprintf("%d segments are not translated yet", left)).With("left", left)
		}
		if err := s.gate(ctx, p, j, t, nil, nil); err != nil {
			return err
		}
		for _, d := range t.docs {
			if _, err := s.approve(ctx, p, j, d, nil); err != nil {
				return err
			}
		}
		return nil
	}
	return bad("bad_state", "a target is new, translating, review or approved")
}

func (s *Service) notify(ctx context.Context, p *policy.Principal, j *Job, was, now *Target, note string) {
	if s.Notes == nil {
		return
	}
	where := now.docs[0].target
	line := func(what string) string {
		out := now.Lang + ": " + what
		if now.DueAt > 0 {
			out += ", due " + time.UnixMilli(now.DueAt).UTC().Format("2006-01-02")
		}
		if note != "" {
			out += ". " + note
		}
		return out
	}
	if now.Assignee != "" && now.Assignee != was.Assignee {
		s.Notes.FromTranslation(ctx, p, "assign", where, line("translate"), []string{now.Assignee})
	}
	if now.State == TargetReview && now.Reviewer != "" && (was.State != TargetReview || was.Reviewer != now.Reviewer) {
		s.Notes.FromTranslation(ctx, p, "assign", where, line("review"), []string{now.Reviewer})
	} else if now.Reviewer != "" && now.Reviewer != was.Reviewer {
		s.Notes.FromTranslation(ctx, p, "assign", where, line("review when it is translated"), []string{now.Reviewer})
	}
	if was.State == now.State {
		return
	}
	switch {
	case now.State == TargetReview && now.Reviewer == "":
		s.Notes.FromTranslation(ctx, p, "translation", where, line("ready for review"), []string{j.CreatedBy})
	case now.State == TargetApproved:
		s.Notes.FromTranslation(ctx, p, "translation", where, line("approved"), []string{now.Assignee, j.CreatedBy})
	case was.State == TargetReview || was.State == TargetApproved:
		s.Notes.FromTranslation(ctx, p, "translation", where, line("changes requested"), []string{now.Assignee})
	}
}

func (s *Service) remind(ctx context.Context) {
	now := store.NowMS()
	s.remindShares(ctx, now)
	rows, err := s.Store.R.QueryContext(ctx, `SELECT t.job_id, t.lang, t.assignee, j.created_by, COALESCE((SELECT d.target_page FROM translation_docs d WHERE d.job_id = t.job_id AND d.lang = t.lang ORDER BY d.pos LIMIT 1), '')
		FROM translation_targets t JOIN translation_jobs j ON j.id = t.job_id WHERE t.reminded_at = 0 AND t.due_at > 0 AND t.due_at <= ? AND t.state != 'approved' LIMIT 200`, now)
	list, err := scanAll(rows, err, func(r *sql.Rows) ([5]string, error) {
		var x [5]string
		err := r.Scan(&x[0], &x[1], &x[2], &x[3], &x[4])
		return x, err
	})
	if err != nil {
		return
	}
	for _, x := range list {
		if _, err := s.Store.W.ExecContext(ctx, "UPDATE translation_targets SET reminded_at = ? WHERE job_id = ? AND lang = ?", now, x[0], x[1]); err != nil || s.Notes == nil || x[4] == "" {
			continue
		}
		who := x[2]
		if who == "" {
			who = x[3]
		}
		s.Notes.FromTranslation(ctx, nil, "reminder", x[4], x[1]+": the translation is due", []string{who})
	}
}
