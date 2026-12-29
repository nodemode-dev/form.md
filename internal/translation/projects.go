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
	"unicode/utf8"

	"github.com/nodemode-ai/form.md/internal/audit"
	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/ids"
	"github.com/nodemode-ai/form.md/internal/policy"
	"github.com/nodemode-ai/form.md/internal/store"
)

const maxProjectName = 200

type Team struct {
	Lang     string   `json:"lang"`
	People   []string `json:"people"`
	Reviewer string   `json:"reviewer"`
}

type LangWork struct {
	Lang   string         `json:"lang"`
	Jobs   int            `json:"jobs"`
	Words  int            `json:"words"`
	Done   int            `json:"done_words"`
	States map[string]int `json:"states"`
	Late   int            `json:"late"`
}

type PersonWork struct {
	User   string `json:"user_id"`
	Words  int    `json:"words"`
	Left   int    `json:"left_words"`
	Review int    `json:"review_words"`
	Parts  int    `json:"parts"`
	Next   int64  `json:"next_due"`
	Late   int    `json:"late"`
}

type Project struct {
	ID          string        `json:"id"`
	WorkspaceID string        `json:"workspace_id"`
	Name        string        `json:"name"`
	Note        string        `json:"note"`
	Src         string        `json:"src"`
	Teams       []Team        `json:"teams"`
	DueAt       int64         `json:"due_at"`
	ClosedAt    int64         `json:"closed_at"`
	CreatedAt   int64         `json:"created_at"`
	CreatedBy   string        `json:"created_by"`
	CanManage   bool          `json:"can_manage"`
	Jobs        int           `json:"jobs"`
	Words       int           `json:"words"`
	Done        int           `json:"done_words"`
	Late        int           `json:"late"`
	Languages   []*LangWork   `json:"languages"`
	People      []*PersonWork `json:"people"`
}

type ProjectInput struct {
	WorkspaceID string  `json:"workspace_id"`
	Name        *string `json:"name"`
	Note        *string `json:"note"`
	Src         *string `json:"src"`
	Teams       *[]Team `json:"teams"`
	DueAt       *int64  `json:"due_at"`
	Closed      *bool   `json:"closed"`
}

const projectColumns = "id, workspace_id, name, note, src, langs, due_at, closed_at, created_at, created_by"

func scanProject(row interface{ Scan(...any) error }) (*Project, error) {
	x := &Project{Languages: []*LangWork{}, People: []*PersonWork{}, Teams: []Team{}}
	var langs string
	err := row.Scan(&x.ID, &x.WorkspaceID, &x.Name, &x.Note, &x.Src, &langs, &x.DueAt, &x.ClosedAt, &x.CreatedAt, &x.CreatedBy)
	_ = json.Unmarshal([]byte(langs), &x.Teams)
	return x, err
}

func (x *Project) language(lang string) *LangWork {
	for _, l := range x.Languages {
		if l.Lang == lang {
			return l
		}
	}
	l := &LangWork{Lang: lang, States: map[string]int{}}
	x.Languages = append(x.Languages, l)
	return l
}

func (x *Project) person(id string) *PersonWork {
	for _, w := range x.People {
		if w.User == id {
			return w
		}
	}
	w := &PersonWork{User: id}
	x.People = append(x.People, w)
	return w
}

func (w *PersonWork) owes(due, now int64) {
	if due > 0 && (w.Next == 0 || due < w.Next) {
		w.Next = due
	}
	if due > 0 && due < now {
		w.Late++
	}
}

func (x *Project) count(j *Job, now int64) {
	x.Jobs++
	for _, t := range j.Targets {
		l := x.language(t.Lang)
		l.Jobs++
		l.Words += t.Progress.Words
		l.Done += t.Progress.DoneWords
		l.States[t.State]++
		x.Words += t.Progress.Words
		x.Done += t.Progress.DoneWords
		if t.State == TargetApproved {
			continue
		}
		if t.DueAt > 0 && t.DueAt < now {
			l.Late++
			x.Late++
		}
		for _, h := range t.Shares {
			w := x.person(h.User)
			w.Words += h.Words
			w.Parts++
			if h.State != ShareDone {
				w.Left += h.Words - h.Done
				w.owes(cmp.Or(h.DueAt, t.DueAt), now)
			}
		}
		if len(t.Shares) == 0 && t.Assignee != "" {
			w := x.person(t.Assignee)
			w.Words += t.Progress.Words
			w.Parts++
			if t.State != TargetReview {
				w.Left += t.Progress.Words - t.Progress.DoneWords
				w.owes(t.DueAt, now)
			}
		}
		if t.State == TargetReview && t.Reviewer != "" {
			w := x.person(t.Reviewer)
			w.Review += t.Progress.Words
			w.owes(t.DueAt, now)
		}
	}
}

func (s *Service) Projects(ctx context.Context, p *policy.Principal, workspaceID string) ([]*Project, error) {
	a, err := s.Gate.Workspace(ctx, p, workspaceID)
	if err != nil {
		return nil, err
	}
	if !a.CanRead() {
		return nil, policy.ErrHidden
	}
	rows, err := s.Store.R.QueryContext(ctx, "SELECT "+projectColumns+" FROM translation_projects WHERE workspace_id = ? ORDER BY closed_at > 0, CASE WHEN due_at = 0 THEN 1 ELSE 0 END, due_at, created_at DESC", workspaceID)
	list, err := scanAll(rows, err, func(r *sql.Rows) (*Project, error) { return scanProject(r) })
	if err != nil || len(list) == 0 {
		return list, err
	}
	jobs, err := s.Jobs(ctx, p, ListInput{WorkspaceID: workspaceID, Grouped: true})
	if err != nil {
		return nil, err
	}
	now := store.NowMS()
	byID := map[string]*Project{}
	for _, x := range list {
		x.CanManage = a.CanWrite() && p.CanWrite()
		byID[x.ID] = x
	}
	for _, j := range jobs {
		if x := byID[j.ProjectID]; x != nil {
			x.count(j, now)
		}
	}
	for _, x := range list {
		slices.SortFunc(x.Languages, func(a, b *LangWork) int { return strings.Compare(a.Lang, b.Lang) })
		slices.SortFunc(x.People, func(a, b *PersonWork) int {
			return cmp.Or(cmp.Compare(b.Left+b.Review, a.Left+a.Review), strings.Compare(a.User, b.User))
		})
	}
	return list, nil
}

func (s *Service) project(ctx context.Context, p *policy.Principal, id string, write bool) (*Project, error) {
	x, err := scanProject(s.Store.R.QueryRowContext(ctx, "SELECT "+projectColumns+" FROM translation_projects WHERE id = ?", id))
	if err != nil {
		return nil, store.NoRows(err)
	}
	a, err := s.Gate.Workspace(ctx, p, x.WorkspaceID)
	if err != nil {
		return nil, err
	}
	if !a.CanRead() {
		return nil, policy.ErrHidden
	}
	x.CanManage = a.CanWrite() && p.CanWrite()
	if write && !x.CanManage {
		return nil, httpx.ErrForbidden
	}
	return x, nil
}

func (s *Service) Project(ctx context.Context, p *policy.Principal, id string) (*Project, error) {
	x, err := s.project(ctx, p, id, false)
	if err != nil {
		return nil, err
	}
	list, err := s.Projects(ctx, p, x.WorkspaceID)
	if err != nil {
		return nil, err
	}
	for _, y := range list {
		if y.ID == id {
			return y, nil
		}
	}
	return nil, policy.ErrHidden
}

func (s *Service) cleanTeams(src string, list []Team) ([]Team, error) {
	out := []Team{}
	for _, x := range list {
		lang, err := cleanLang(x.Lang)
		if err != nil {
			return nil, err
		}
		if lang == src {
			return nil, bad("same_language", "a target language must differ from the source language")
		}
		if slices.ContainsFunc(out, func(y Team) bool { return y.Lang == lang }) {
			continue
		}
		people := []string{}
		for _, u := range x.People {
			if u != "" && !slices.Contains(people, u) {
				people = append(people, u)
			}
		}
		if len(people) > maxShares {
			return nil, bad("bad_split", fmt.Sprintf("a language is split between 2 and %d parts", maxShares))
		}
		out = append(out, Team{Lang: lang, People: people, Reviewer: x.Reviewer})
	}
	if len(out) > maxLangs {
		return nil, bad("too_many", fmt.Sprintf("a project can have up to %d target languages", maxLangs))
	}
	return out, nil
}

func (s *Service) SaveProject(ctx context.Context, p *policy.Principal, id string, in ProjectInput) (*Project, error) {
	var x *Project
	var err error
	made := id == ""
	if made {
		if err := s.workspace(ctx, p, in.WorkspaceID, true); err != nil {
			return nil, err
		}
		x = &Project{ID: ids.New(), WorkspaceID: in.WorkspaceID, Teams: []Team{}, CreatedAt: store.NowMS(), CreatedBy: p.UserID}
	} else if x, err = s.project(ctx, p, id, true); err != nil {
		return nil, err
	}
	var changes []audit.Change
	if in.Name != nil {
		changes = append(changes, audit.Change{Field: "name", Before: x.Name, After: *in.Name})
		x.Name = strings.Join(strings.Fields(*in.Name), " ")
	}
	if x.Name == "" || utf8.RuneCountInString(x.Name) > maxProjectName {
		return nil, bad("bad_title", fmt.Sprintf("a project needs a name of up to %d characters", maxProjectName))
	}
	if in.Note != nil {
		if x.Note, err = cleanNote(*in.Note); err != nil {
			return nil, err
		}
	}
	if in.Src != nil && *in.Src != "" {
		if x.Src, err = cleanLang(*in.Src); err != nil {
			return nil, err
		}
	}
	if in.Teams != nil {
		if x.Teams, err = s.cleanTeams(x.Src, *in.Teams); err != nil {
			return nil, err
		}
	}
	if in.DueAt != nil {
		if *in.DueAt < 0 {
			return nil, bad("bad_due", "the due date is a time in milliseconds")
		}
		changes = append(changes, audit.Change{Field: "due_at", Before: x.DueAt, After: *in.DueAt})
		x.DueAt = *in.DueAt
	}
	if in.Closed != nil && *in.Closed != (x.ClosedAt > 0) {
		changes = append(changes, audit.Change{Field: "closed", Before: x.ClosedAt > 0, After: *in.Closed})
		x.ClosedAt = 0
		if *in.Closed {
			x.ClosedAt = store.NowMS()
		}
	}
	teams, err := json.Marshal(x.Teams)
	if err != nil {
		return nil, err
	}
	err = s.Store.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO translation_projects (id, workspace_id, name, note, src, langs, due_at, closed_at, created_at, created_by, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (id) DO UPDATE SET name = excluded.name, note = excluded.note, src = excluded.src, langs = excluded.langs, due_at = excluded.due_at, closed_at = excluded.closed_at, updated_at = excluded.updated_at`,
			x.ID, x.WorkspaceID, x.Name, x.Note, x.Src, string(teams), x.DueAt, x.ClosedAt, x.CreatedAt, x.CreatedBy, store.NowMS()); err != nil {
			return err
		}
		action := "project_update"
		if made {
			action, changes = "project_create", nil
		}
		return s.record(ctx, tx, p, action, x.WorkspaceID, "", x.ID+" "+x.Name, changes...)
	})
	if err != nil {
		return nil, err
	}
	return s.Project(ctx, p, x.ID)
}

func (s *Service) DeleteProject(ctx context.Context, p *policy.Principal, id string) error {
	x, err := s.project(ctx, p, id, true)
	if err != nil {
		return err
	}
	return s.Store.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM translation_projects WHERE id = ?", x.ID); err != nil {
			return err
		}
		return s.record(ctx, tx, p, "project_delete", x.WorkspaceID, "", x.ID+" "+x.Name)
	})
}

func (s *Service) joinable(ctx context.Context, p *policy.Principal, projectID, workspaceID string) (*Project, error) {
	x, err := s.project(ctx, p, projectID, true)
	if err != nil {
		return nil, err
	}
	if x.WorkspaceID != workspaceID {
		return nil, bad("two_workspaces", "the project is in another workspace")
	}
	return x, nil
}

func (s *Service) staff(ctx context.Context, p *policy.Principal, j *Job, x *Project, in CreateInput) error {
	for _, t := range j.Targets {
		due := cmp.Or(in.DueAt, x.DueAt)
		var team Team
		for _, y := range x.Teams {
			if y.Lang == t.Lang {
				team = y
			}
		}
		who, reviewer := in.Assignee, cmp.Or(in.Reviewer, team.Reviewer)
		if who == "" && len(team.People) == 1 {
			who = team.People[0]
		}
		if who != "" || reviewer != "" || due > 0 {
			if _, err := s.UpdateTarget(ctx, p, j.ID, t.Lang, TargetInput{Assignee: &who, Reviewer: &reviewer, DueAt: &due}); err != nil {
				return err
			}
		}
		if in.Assignee == "" && len(team.People) > 1 {
			split := SplitInput{}
			for _, u := range team.People {
				split.People = append(split.People, ShareInput{User: u, DueAt: due})
			}
			if _, err := s.Split(ctx, p, j.ID, t.Lang, split); err != nil {
				return err
			}
		}
	}
	return nil
}

func (m module) mountProjects(route func(string, handler)) {
	s := m.Service
	reply := func(w http.ResponseWriter, code int, x *Project, err error) error {
		if err != nil {
			return err
		}
		httpx.JSON(w, code, map[string]any{"project": x})
		return nil
	}
	route("GET /api/translation/projects", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		list, err := s.Projects(r.Context(), p, r.URL.Query().Get("workspace_id"))
		if err != nil {
			return err
		}
		return ok(w, map[string]any{"projects": list})
	})
	route("POST /api/translation/projects", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in ProjectInput
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		x, err := s.SaveProject(r.Context(), p, "", in)
		return reply(w, http.StatusCreated, x, err)
	})
	route("GET /api/translation/projects/{id}", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		x, err := s.Project(r.Context(), p, r.PathValue("id"))
		return reply(w, http.StatusOK, x, err)
	})
	route("PATCH /api/translation/projects/{id}", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in ProjectInput
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		x, err := s.SaveProject(r.Context(), p, r.PathValue("id"), in)
		return reply(w, http.StatusOK, x, err)
	})
	route("DELETE /api/translation/projects/{id}", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.DeleteProject(r.Context(), p, r.PathValue("id")); err != nil {
			return err
		}
		return done(w)
	})
}
