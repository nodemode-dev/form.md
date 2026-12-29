package translation

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/nodemode-ai/form.md/internal/audit"
	"github.com/nodemode-ai/form.md/internal/auth"
	"github.com/nodemode-ai/form.md/internal/doc"
	"github.com/nodemode-ai/form.md/internal/events"
	"github.com/nodemode-ai/form.md/internal/files"
	"github.com/nodemode-ai/form.md/internal/helper"
	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/page"
	"github.com/nodemode-ai/form.md/internal/policy"
	"github.com/nodemode-ai/form.md/internal/store"
	"github.com/nodemode-ai/form.md/internal/translation/tm"
)

const (
	KindPage   = "page"
	KindImport = "import"

	TargetNew         = "new"
	TargetTranslating = "translating"
	TargetReview      = "review"
	TargetApproved    = "approved"

	maxPages    = 100
	maxLangs    = 30
	maxNote     = 2000
	syncDelay   = 400 * time.Millisecond
	remindEvery = time.Minute
)

type Notifier interface {
	FromTranslation(ctx context.Context, p *policy.Principal, kind, pageID, body string, users []string) int
}

type Importer func(ctx context.Context, p *policy.Principal, workspaceID, parentID, name string, data []byte) (ids, warnings []string, err error)

type Deps struct {
	Store  *store.Store
	Auth   *auth.Service
	Gate   *policy.Gate
	Pages  *page.Service
	Docs   *doc.Service
	Audit  *audit.Log
	Hub    *events.Hub
	Notes  Notifier
	Import Importer
	Open   func(ctx context.Context, p *policy.Principal, ref string) (*files.File, io.ReadCloser, error)
	Worker *Worker
	Helper *helper.Manager
	Log    *slog.Logger
}

type Service struct {
	Deps
	tm *tm.Store

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	mu     sync.Mutex
	closed bool
	timers map[string]*time.Timer
	locks  map[string]*docLock
	tasks  map[string]*Task
	setup  *Install
}

type docLock struct {
	mu   sync.Mutex
	refs int
}

func New(d Deps) *Service {
	ctx, cancel := context.WithCancel(context.Background())
	s := &Service{Deps: d, tm: tm.New(d.Store), ctx: ctx, cancel: cancel, timers: map[string]*time.Timer{}, locks: map[string]*docLock{}, tasks: map[string]*Task{}}
	d.Pages.OnChange(func(_ context.Context, ids []string) { s.touch(ids) })
	d.Pages.OnMoveWorkspace(moveJobs)
	s.useHelper()
	return s
}

func moveJobs(ctx context.Context, tx *sql.Tx, ids []string, workspaceID string) error {
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx, `UPDATE translation_jobs SET workspace_id = ?, project_id = NULL WHERE id IN (SELECT job_id FROM translation_docs WHERE source_page = ? OR target_page = ?)
			AND NOT EXISTS (SELECT 1 FROM translation_docs d JOIN pages p ON p.id IN (d.source_page, d.target_page) WHERE d.job_id = translation_jobs.id AND p.workspace_id != ?)`, workspaceID, id, id, workspaceID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) Memory() *tm.Store { return s.tm }

func (s *Service) background(fn func()) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return false
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		fn()
	}()
	return true
}

func (s *Service) Stop() {
	s.mu.Lock()
	s.closed = true
	for id, t := range s.timers {
		t.Stop()
		delete(s.timers, id)
	}
	s.mu.Unlock()
	s.cancel()
	s.Worker.Stop()
	if s.Helper != nil {
		s.Helper.Stop()
	}
}

func (s *Service) Drain(ctx context.Context) {
	done := make(chan struct{})
	go func() {
		s.Worker.Stop()
		s.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
	}
}

func (s *Service) Run(ctx context.Context) {
	t := time.NewTicker(remindEvery)
	defer t.Stop()
	s.countWords(ctx)
	for {
		s.remind(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func (s *Service) hold(id string) func() {
	s.mu.Lock()
	l := s.locks[id]
	if l == nil {
		l = &docLock{}
		s.locks[id] = l
	}
	l.refs++
	s.mu.Unlock()
	l.mu.Lock()
	return func() {
		l.mu.Unlock()
		s.mu.Lock()
		if l.refs--; l.refs == 0 {
			delete(s.locks, id)
		}
		s.mu.Unlock()
	}
}

var langShape = regexp.MustCompile(`^[a-z]{2,3}(-[A-Za-z0-9]{2,8}){0,3}$`)

func base(lang string) string {
	b, _, _ := strings.Cut(strings.ToLower(lang), "-")
	return b
}

func cleanLang(raw string) (string, error) {
	parts := strings.Split(strings.ReplaceAll(strings.TrimSpace(raw), "_", "-"), "-")
	for i, x := range parts {
		switch {
		case i == 0:
			parts[i] = strings.ToLower(x)
		case len(x) == 2:
			parts[i] = strings.ToUpper(x)
		case len(x) == 4:
			parts[i] = strings.ToUpper(x[:1]) + strings.ToLower(x[1:])
		default:
			parts[i] = strings.ToLower(x)
		}
	}
	lang := strings.Join(parts, "-")
	if !langShape.MatchString(lang) {
		return "", bad("bad_language", "a language is a code such as en, fr or pt-BR")
	}
	return lang, nil
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

func bad(code, msg string) error { return httpx.Fail(http.StatusBadRequest, code, msg) }

func hidden(err error) bool {
	return errors.Is(err, policy.ErrHidden) || errors.Is(err, store.ErrNotFound) || errors.Is(err, error(httpx.ErrNotFound))
}

func (s *Service) level(ctx context.Context, p *policy.Principal, pageID string) page.Level {
	l, _, err := s.Pages.Level(ctx, p, pageID)
	if err != nil {
		return page.LevelNone
	}
	if !p.CanWrite() && l > page.LevelView {
		return page.LevelView
	}
	return l
}

func (s *Service) person(ctx context.Context, userID string) *policy.Principal {
	if userID == "" {
		return nil
	}
	p, err := s.Auth.PrincipalFor(ctx, userID)
	if err != nil {
		return nil
	}
	p.Kind, p.Scope, p.AllWorkspaces = policy.KindSession, "write", true
	return p
}

func (s *Service) member(ctx context.Context, p *policy.Principal, workspaceID string) bool {
	a, err := s.Gate.Workspace(ctx, p, workspaceID)
	return err == nil && a.CanRead()
}

func (s *Service) workspace(ctx context.Context, p *policy.Principal, workspaceID string, write bool) error {
	if workspaceID == "" {
		return bad("bad_workspace", "name the workspace")
	}
	a, err := s.Gate.Workspace(ctx, p, workspaceID)
	if err != nil {
		return err
	}
	if write && (!a.CanWrite() || !p.CanWrite()) {
		return httpx.ErrForbidden
	}
	return nil
}

func (s *Service) record(ctx context.Context, q store.Querier, p *policy.Principal, action, workspaceID, pageID, detail string, changes ...audit.Change) error {
	return s.Audit.Record(ctx, q, p, audit.Entry{Action: "translation." + action, WorkspaceID: workspaceID, PageID: pageID, Detail: detail, Changes: changes})
}

func (s *Service) announce(ctx context.Context, pageID string) {
	ws, aud, err := s.Pages.AudienceOf(ctx, pageID)
	if err == nil {
		s.Hub.PageNote(ws, aud, "translation", pageID)
	}
}

func scanAll[T any](rows *sql.Rows, err error, scan func(*sql.Rows) (T, error)) ([]T, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []T{}
	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
