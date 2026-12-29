package translation

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/ids"
	"github.com/nodemode-ai/form.md/internal/policy"
	"github.com/nodemode-ai/form.md/internal/store"
	"github.com/nodemode-ai/form.md/internal/translation/tm"
)

const (
	taskRunning   = "running"
	taskDone      = "done"
	taskFailed    = "failed"
	taskCancelled = "cancelled"

	batchSize  = 16
	defaultMin = 0.75
	keepTask   = time.Hour
)

type Task struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	State   string `json:"state"`
	Done    int    `json:"done"`
	Total   int    `json:"total"`
	Memory  int    `json:"memory"`
	Machine int    `json:"machine"`
	Error   string `json:"error,omitempty"`

	ended  time.Time
	cancel context.CancelFunc
}

func (t *Task) copy() *Task {
	c := *t
	c.cancel = nil
	return &c
}

func (s *Service) task(jobID, lang string) *Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := s.tasks[jobID+"|"+lang]
	if t == nil || (!t.ended.IsZero() && time.Since(t.ended) > keepTask) {
		return nil
	}
	return t.copy()
}

func (s *Service) CancelTask(jobID, lang string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t := s.tasks[jobID+"|"+lang]; t != nil && t.cancel != nil {
		t.cancel()
	}
}

func (s *Service) StopTask(ctx context.Context, p *policy.Principal, jobID, lang string) error {
	j, t, err := s.target(ctx, p, jobID, lang)
	if err != nil {
		return err
	}
	if !t.CanEdit || !p.CanWrite() {
		return httpx.ErrForbidden
	}
	s.CancelTask(j.ID, t.Lang)
	return nil
}

type PretranslateInput struct {
	Memory    *bool   `json:"memory"`
	Machine   *bool   `json:"machine"`
	MinScore  float64 `json:"min_score"`
	Overwrite bool    `json:"overwrite"`
}

func (s *Service) Pretranslate(ctx context.Context, p *policy.Principal, jobID, lang string, in PretranslateInput) (*Task, error) {
	j, t, err := s.target(ctx, p, jobID, lang)
	if err != nil {
		return nil, err
	}
	if !t.CanEdit || !p.CanWrite() {
		return nil, httpx.ErrForbidden
	}
	if in.MinScore == 0 {
		in.MinScore = defaultMin
	}
	if in.MinScore < tm.Floor || in.MinScore > 1 {
		return nil, bad("bad_score", "the lowest score is between 0.7 and 1")
	}
	useMemory, useMachine := in.Memory == nil || *in.Memory, in.Machine == nil || *in.Machine
	if !useMemory && !useMachine {
		return nil, bad("bad_source", "use the memory, the machine or both")
	}
	run, cancel := context.WithCancel(s.ctx)
	task := &Task{ID: ids.New(), Kind: "pretranslate", State: taskRunning, cancel: cancel}
	key := j.ID + "|" + t.Lang
	s.mu.Lock()
	if old := s.tasks[key]; old != nil && old.State == taskRunning {
		s.mu.Unlock()
		cancel()
		return nil, httpx.Fail(http.StatusConflict, "task_running", "this language is being translated already")
	}
	for k, x := range s.tasks {
		if !x.ended.IsZero() && time.Since(x.ended) > keepTask {
			delete(s.tasks, k)
		}
	}
	s.tasks[key] = task
	s.mu.Unlock()
	if err := s.record(ctx, nil, p, "pretranslate", j.WorkspaceID, t.docs[0].target, j.ID+" "+t.Lang); err != nil {
		s.finish(task, err)
		cancel()
		return nil, err
	}
	who := *p
	ok := s.background(func() {
		defer cancel()
		s.finish(task, s.pretranslate(run, &who, j, t, task, useMemory, useMachine, in))
		for _, d := range t.docs {
			s.announce(context.WithoutCancel(run), d.target)
		}
	})
	if !ok {
		cancel()
		return nil, errStopped
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return task.copy(), nil
}

func (s *Service) finish(t *Task, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t.ended = time.Now()
	switch {
	case err == nil:
		t.State = taskDone
	case errors.Is(err, context.Canceled):
		t.State = taskCancelled
	case errors.Is(err, error(errNoWorker)):
		t.State, t.Error = taskDone, errNoWorker.Message
	default:
		t.State, t.Error = taskFailed, "the translation stopped"
		var api *httpx.APIError
		if errors.As(err, &api) {
			t.Error = api.Message
		} else {
			s.Log.Warn("translation: task", "kind", t.Kind, "err", err)
		}
	}
}

func (s *Service) step(t *Task, fn func(t *Task)) {
	s.mu.Lock()
	fn(t)
	s.mu.Unlock()
}

func (s *Service) candidate(g *Segment, overwrite bool) bool {
	if g.fixed || g.Locked || (g.State != tm.StateNew && !(overwrite && g.State == tm.StateDraft)) {
		return false
	}
	return g.Target == "" || overwrite || g.Origin != tm.OriginPerson
}

func (s *Service) pretranslate(ctx context.Context, p *policy.Principal, j *Job, t *Target, task *Task, useMemory, useMachine bool, in PretranslateInput) error {
	member := s.member(ctx, p, j.WorkspaceID)
	useMemory = useMemory && member
	lists := map[string][]*Segment{}
	for _, d := range t.docs {
		if err := s.settle(ctx, p, j, d); err != nil {
			return err
		}
		list, err := s.rows(ctx, d)
		if err != nil {
			return err
		}
		for _, g := range list {
			if s.candidate(g, in.Overwrite) && !t.shut(g, p.UserID) {
				lists[d.id] = append(lists[d.id], g)
			}
		}
		s.step(task, func(x *Task) { x.Total += len(lists[d.id]) })
	}
	var missing error
	for _, d := range t.docs {
		all, err := s.rows(ctx, d)
		if err != nil {
			return err
		}
		near := neighbours(all)
		var rest, found []*Segment
		for _, g := range lists[d.id] {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if useMemory {
				n := near[g.ID]
				list, err := s.tm.Lookup(ctx, j.WorkspaceID, g.Source, j.Src, t.Lang, n[0], n[1], 1)
				if err != nil {
					return err
				}
				if len(list) > 0 && list[0].Score >= in.MinScore {
					c := *g
					c.Target, c.Origin, c.Score, c.State = unknown(list[0].Target, g.Tags), tm.OriginMemory, list[0].Score, tm.StateDraft
					if list[0].Score >= 1 {
						c.State = tm.StateTranslated
					}
					found = append(found, &c)
					continue
				}
			}
			rest = append(rest, g)
		}
		n, err := s.fillIn(ctx, p, j, t, d, found, in.Overwrite)
		if err != nil {
			return err
		}
		s.step(task, func(x *Task) { x.Memory += n; x.Done += len(found) })
		if !useMachine || missing != nil {
			s.step(task, func(x *Task) { x.Done += len(rest) })
			continue
		}
		for start := 0; start < len(rest); start += batchSize {
			batch := rest[start:min(start+batchSize, len(rest))]
			got, err := s.machine(ctx, p, j, t.Lang, batch, 1)
			if errors.Is(err, error(errNoWorker)) {
				missing = err
				s.step(task, func(x *Task) { x.Done += len(rest) - start })
				break
			}
			if err != nil {
				return err
			}
			var put []*Segment
			for i, g := range batch {
				if got[i].Target == "" {
					continue
				}
				c := *g
				c.Target, c.Origin, c.Score, c.State = got[i].Target, tm.OriginMachine, 0, tm.StateDraft
				put = append(put, &c)
			}
			n, err := s.fillIn(ctx, p, j, t, d, put, in.Overwrite)
			if err != nil {
				return err
			}
			s.step(task, func(x *Task) { x.Machine += n; x.Done += len(batch) })
			s.announce(ctx, d.target)
		}
	}
	return missing
}

func (s *Service) fillIn(ctx context.Context, p *policy.Principal, j *Job, t *Target, d *document, put []*Segment, overwrite bool) (int, error) {
	if len(put) == 0 {
		return 0, nil
	}
	defer s.hold(d.id)()
	if _, err := s.Pages.CanWrite(ctx, p, d.target); err != nil {
		return 0, err
	}
	named := map[string]bool{}
	for _, g := range put {
		named[g.key()] = true
	}
	back, err := s.takeBack(ctx, j, d, named)
	if err != nil {
		return 0, err
	}
	list, err := s.rows(ctx, d)
	if err != nil {
		return 0, err
	}
	now := map[string]*Segment{}
	for _, g := range list {
		now[g.ID] = g
	}
	keys := map[string]bool{}
	n := 0
	err = s.Store.Tx(ctx, func(tx *sql.Tx) error {
		for _, c := range put {
			g := now[c.ID]
			if g == nil || g.Source != c.Source || g.UpdatedAt != c.UpdatedAt || back.kept[g.key()] || !s.candidate(g, overwrite) {
				continue
			}
			g.Target, g.Origin, g.Score, g.State, g.Before, g.Changed = c.Target, c.Origin, c.Score, c.State, "", false
			g.UpdatedAt, g.UpdatedBy = max(store.NowMS(), g.UpdatedAt+1), p.UserID
			keys[g.key()] = true
			n++
			if err := insertSegment(ctx, tx, g); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil || n == 0 {
		return 0, err
	}
	if _, err := s.writePage(ctx, p, j, d, keys, how{}); err != nil {
		return n, err
	}
	if t.State == TargetNew {
		t.State = TargetTranslating
		return n, s.setState(ctx, j.ID, t.Lang, TargetTranslating)
	}
	return n, nil
}

type machineAnswer struct {
	Target       string   `json:"target"`
	Alternatives []string `json:"alternatives"`
	Model        string   `json:"model"`
}

func (s *Service) machine(ctx context.Context, p *policy.Principal, j *Job, lang string, list []*Segment, alternatives int) ([]machineAnswer, error) {
	if s.installing() {
		return nil, httpx.Fail(http.StatusConflict, "installing", "a translation model is being installed; try again when it is done")
	}
	texts := make([]string, len(list))
	terms := []tm.Term{}
	member := s.member(ctx, p, j.WorkspaceID)
	seen := map[string]bool{}
	for i, g := range list {
		texts[i] = g.Source
		if !member {
			continue
		}
		hits, err := s.tm.TermFind(ctx, j.WorkspaceID, g.Source, j.Src, lang)
		if err != nil {
			return nil, err
		}
		for _, h := range hits {
			if !seen[h.ID] {
				seen[h.ID] = true
				terms = append(terms, h.Term)
			}
		}
	}
	params := map[string]any{"segments": texts, "source": j.Src, "target": lang, "alternatives": alternatives}
	if len(terms) > 0 {
		params["terms"] = terms
	}
	var out []machineAnswer
	if err := s.Worker.Call(ctx, "translate", params, &out, translateTime, nil); err != nil {
		return nil, err
	}
	if len(out) != len(list) {
		return nil, errWorkerOutput
	}
	for i := range out {
		if len(out[i].Target) > maxTarget {
			return nil, errWorkerOutput
		}
		out[i].Target = unknown(strings.TrimSpace(strings.ReplaceAll(out[i].Target, "\x00", "")), list[i].Tags)
	}
	return out, nil
}

type Suggestion struct {
	tm.Match
	Origin string `json:"origin"`
	Model  string `json:"model,omitempty"`
}

func (s *Service) Machine(ctx context.Context, p *policy.Principal, jobID, lang, segmentID string) ([]Suggestion, error) {
	j, t, err := s.target(ctx, p, jobID, lang)
	if err != nil {
		return nil, err
	}
	if !t.CanEdit || !p.CanWrite() {
		return nil, httpx.ErrForbidden
	}
	for _, d := range t.docs {
		list, err := s.rows(ctx, d)
		if err != nil {
			return nil, err
		}
		for _, g := range list {
			if g.ID != segmentID || g.fixed {
				continue
			}
			got, err := s.machine(ctx, p, j, t.Lang, []*Segment{g}, 3)
			if err != nil {
				return nil, err
			}
			out := []Suggestion{}
			for _, text := range append([]string{got[0].Target}, got[0].Alternatives...) {
				if text = unknown(text, g.Tags); text != "" && len(out) < 5 {
					out = append(out, Suggestion{Match: tm.Match{Source: g.Source, Target: text}, Origin: tm.OriginMachine, Model: got[0].Model})
				}
			}
			return out, nil
		}
	}
	return nil, policy.ErrHidden
}

type Install struct {
	*Task
	Model string
}

func (s *Service) installing() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.setup != nil && s.setup.State == taskRunning
}

type Model struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	Licence   string `json:"licence"`
	Pairs     string `json:"pairs"`
	Installed bool   `json:"installed"`
}

type workerModel struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Name      string     `json:"name"`
	Size      int64      `json:"size"`
	Licence   string     `json:"licence"`
	Pairs     [][]string `json:"pairs"`
	Languages []string   `json:"languages"`
	Installed bool       `json:"installed"`
}

type WorkerStatus struct {
	Installed bool            `json:"installed"`
	Ready     bool            `json:"ready"`
	Reason    string          `json:"reason"`
	CanManage bool            `json:"can_manage"`
	Models    []Model         `json:"models"`
	Languages json.RawMessage `json:"languages"`
	Task      *Task           `json:"task"`
}

func (s *Service) WorkerStatus(ctx context.Context, p *policy.Principal) *WorkerStatus {
	out := &WorkerStatus{CanManage: p.IsAdmin() && p.IsSession(), Models: []Model{}, Languages: json.RawMessage("[]")}
	s.mu.Lock()
	if s.setup != nil && (s.setup.ended.IsZero() || time.Since(s.setup.ended) < keepTask) {
		out.Task = s.setup.copy()
	}
	s.mu.Unlock()
	if s.Worker.find() == "" {
		out.Reason = errNoWorker.Message
		return out
	}
	out.Installed = true
	if out.Task != nil && out.Task.State == taskRunning {
		out.Reason = "a translation model is being installed"
		return out
	}
	var list []workerModel
	err := s.Worker.Call(ctx, "models", nil, &list, quickLimit, nil)
	if err == nil {
		err = s.Worker.Call(ctx, "languages", nil, &out.Languages, quickLimit, nil)
	}
	if err != nil {
		out.Reason = errWorkerFailed.Message
		var api *httpx.APIError
		if errors.As(err, &api) {
			out.Reason = api.Message
		}
		if last := s.Worker.Last(); last != "" && out.CanManage {
			out.Reason += " (" + clip(last, 500) + ")"
		}
		out.Languages = json.RawMessage("[]")
		return out
	}
	for _, m := range list {
		x := Model{ID: m.ID, Name: m.Title, Size: m.Size, Licence: m.Licence, Installed: m.Installed}
		if x.Name == "" {
			x.Name = m.Name
		}
		var pairs []string
		for _, y := range m.Pairs {
			pairs = append(pairs, strings.Join(y, " > "))
		}
		x.Pairs = strings.Join(pairs, ", ")
		if x.Pairs == "" {
			x.Pairs = strings.Join(m.Languages, ", ")
		}
		out.Models = append(out.Models, x)
		out.Ready = out.Ready || m.Installed
	}
	if !out.Ready {
		out.Reason = "no translation model is installed yet"
	}
	return out
}

var modelID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,99}$`)

func (s *Service) InstallModel(ctx context.Context, p *policy.Principal, id string) (*Task, error) {
	if !modelID.MatchString(id) {
		return nil, bad("bad_model", "that is not a model's name")
	}
	if s.Worker.find() == "" {
		return nil, errNoWorker
	}
	run, cancel := context.WithCancel(s.ctx)
	task := &Task{ID: ids.New(), Kind: "install", State: taskRunning, cancel: cancel}
	s.mu.Lock()
	if s.setup != nil && s.setup.State == taskRunning {
		s.mu.Unlock()
		cancel()
		return nil, httpx.Fail(http.StatusConflict, "installing", "a translation model is being installed; try again when it is done")
	}
	s.setup = &Install{Task: task, Model: id}
	s.mu.Unlock()
	if err := s.record(ctx, nil, p, "model_install", "", "", id); err != nil {
		s.finish(task, err)
		cancel()
		return nil, err
	}
	if !s.background(func() {
		defer cancel()
		s.finish(task, s.Worker.Call(run, "install", map[string]any{"model": id}, nil, installTime, func(raw json.RawMessage) {
			var m struct {
				Done  int64 `json:"done"`
				Total int64 `json:"total"`
			}
			if json.Unmarshal(raw, &m) == nil {
				s.step(task, func(x *Task) { x.Done, x.Total = int(m.Done), int(m.Total) })
			}
		}))
	}) {
		cancel()
		return nil, errStopped
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return task.copy(), nil
}

func (s *Service) RemoveModel(ctx context.Context, p *policy.Principal, id string) error {
	if !modelID.MatchString(id) {
		return bad("bad_model", "that is not a model's name")
	}
	s.mu.Lock()
	if s.setup != nil && s.setup.State == taskRunning {
		if s.setup.Model == id {
			s.setup.cancel()
			s.mu.Unlock()
			return nil
		}
		s.mu.Unlock()
		return httpx.Fail(http.StatusConflict, "installing", "a translation model is being installed; try again when it is done")
	}
	s.mu.Unlock()
	if err := s.Worker.Call(ctx, "remove", map[string]any{"model": id}, nil, quickLimit, nil); err != nil {
		return err
	}
	return s.record(ctx, nil, p, "model_remove", "", "", id)
}
