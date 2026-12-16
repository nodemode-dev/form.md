package claudecode

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/nodemode-ai/form.md/internal/agentlookup"
	"github.com/nodemode-ai/form.md/internal/app"
	"github.com/nodemode-ai/form.md/internal/auth"
	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/policy"
)

type Service struct {
	Auth    *auth.Service
	Bridge  *Bridge
	Terms   *Terminals
	Chats   *Chats
	addr    string
	dataDir string
	reach   func(ctx context.Context, p *policy.Principal) ([]string, error)

	mu       sync.Mutex
	attached map[*attachment]bool
}

type attachment struct {
	user, cred string
	cancel     context.CancelFunc
}

func New(a *auth.Service, hub Sender, addr, dataDir string) *Service {
	_, _ = a.SweepTabTokens(context.Background())
	SweepTabConfigs(dataDir)
	return &Service{Auth: a, Bridge: NewBridge(hub), Terms: newTerminals(), Chats: newChats(), addr: addr, dataDir: dataDir, attached: map[*attachment]bool{}}
}

func (s *Service) detachWhere(match func(*attachment) bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for at := range s.attached {
		if match(at) {
			at.cancel()
		}
	}
}

func (s *Service) CloseUser(userID string) {
	s.detachWhere(func(at *attachment) bool { return at.user == userID })
}

func (s *Service) CloseCredential(id string) {
	s.detachWhere(func(at *attachment) bool { return at.cred == id })
}

func (s *Service) Module() app.Module { return module{s} }

func (s *Service) Stop() { s.Terms.CloseAll() }

type module struct{ s *Service }

func (module) ID() string { return "claudecode" }

func (m module) Stop() { m.s.Stop() }

func (s *Service) enabled() bool {
	switch strings.ToLower(os.Getenv("FORMMD_TERMINAL")) {
	case "off", "0", "false":
		return false
	case "on", "1", "true":
		return true
	}
	return Local(s.addr)
}

func (s *Service) forced() bool {
	switch strings.ToLower(os.Getenv("FORMMD_TERMINAL")) {
	case "on", "1", "true":
		return true
	}
	return false
}

func (s *Service) gate(r *http.Request, p *policy.Principal) error {
	if !p.IsSession() {
		return httpx.ErrSessionOnly
	}
	if !s.enabled() {
		return httpx.Fail(http.StatusForbidden, "terminal_off", "the terminal and Claude Code run only on a form.md listening on this computer; set FORMMD_TERMINAL=on to allow them on a server")
	}
	if !s.forced() && !Direct(r) {
		return httpx.Fail(http.StatusForbidden, "terminal_off", "the terminal and Claude Code answer only requests made on this computer, not through a proxy or tunnel; set FORMMD_TERMINAL=on to allow them")
	}
	if !p.IsOwner() {
		return httpx.Fail(http.StatusForbidden, "owner_only", "only the instance owner can open a terminal or Claude Code")
	}
	return nil
}

func (s *Service) env() []string { return s.envFor("") }

func (s *Service) envFor(path string) []string { return childEnv(EngineURL(s.addr), path) }

func (s *Service) tabToken(ctx context.Context, p *policy.Principal, title string) (string, string, func(), error) {
	token, id, err := s.Auth.TabToken(ctx, p.UserID, title+" tab in form.md")
	if err != nil {
		return "", "", nil, err
	}
	return token, id, func() { _ = s.Auth.RevokeTabToken(context.Background(), id) }, nil
}

func (s *Service) openClaude(ctx context.Context, p *policy.Principal, prompt, resume, cwd string, cols, rows int) (*Session, error) {
	words := claudeWords{note: Note}
	title := "Claude Code"
	if resume != "" {
		words.tail = []string{"--resume", resume}
		title = "Claude Code (from Chat)"
	} else {
		words.prompt = prompt
	}
	info := findProgram(EngineURL(s.addr), "claude")
	if info.State != "runs" {
		return nil, httpx.Fail(http.StatusBadRequest, "claude_missing", said(info))
	}
	token, id, revoke, err := s.tabToken(ctx, p, "Claude Code")
	if err != nil {
		return nil, err
	}
	cfg, err := TabConfigFile(s.dataDir, id, EngineURL(s.addr), token)
	if err != nil {
		revoke()
		return nil, err
	}
	if cwd == "" {
		cwd = agentDir(s.dataDir)
	}
	words.path, words.cfg = info.Path, cfg
	argv, typed, files, err := startClaude(s.dataDir, cwd, words)
	end := func() {
		revoke()
		_ = os.Remove(cfg)
		forgetFiles(files)
	}
	if err != nil {
		end()
		return nil, httpx.Fail(http.StatusBadRequest, "terminal_failed", err.Error())
	}
	sess, err := s.Terms.Open(p.UserID, title, "claude", cwd, argv, s.envFor(info.Path), cols, rows)
	if err != nil {
		end()
		return nil, httpx.Fail(http.StatusBadRequest, "terminal_failed", err.Error())
	}
	sess.OnClose(end)
	if typed != "" {
		sess.typeWhenReady(typed, 30*time.Second)
	}
	return sess, nil
}

func (s *Service) openAgent(ctx context.Context, p *policy.Principal, prog Program, cwd string, cols, rows int) (*Session, error) {
	found := findProgram(EngineURL(s.addr), prog.Kind)
	if found.State != "runs" {
		return nil, httpx.Fail(http.StatusBadRequest, "agent_missing", said(found)).With("install", prog.Install)
	}
	if cwd == "" {
		cwd = agentDir(s.dataDir)
	}
	argv := []string{found.Path}
	if prog.Kind == "codex" {
		argv = append(argv, codexArgs(EngineURL(s.addr))...)
	}
	if prog.Kind == "cursor" {
		_, _ = CursorConfig(cwd)
		if name := agentlookup.PlainName(found.Path); strings.TrimSuffix(name, filepath.Ext(name)) == "cursor" {
			argv = append(argv, "agent")
		}
	}
	if prog.Kind == "ollama" {
		if model := ollamaModel(); model != "" {
			argv = append(argv, "run", model)
		} else {
			argv = append(argv, "list")
		}
	}
	token, id, revoke, err := s.tabToken(ctx, p, prog.Title)
	if err != nil {
		return nil, err
	}
	end := revoke
	if prog.Kind == "antigravity" {
		own, err := AntigravityFolder(s.dataDir, id)
		if err == nil {
			_, err = AntigravityConfig(own, EngineURL(s.addr), token)
		}
		if err != nil {
			revoke()
			_ = os.Remove(own)
			return nil, httpx.Fail(http.StatusBadRequest, "terminal_failed", err.Error())
		}
		cwd = own
		end = func() {
			revoke()
			AntigravityForget(own, token)
		}
	}
	if prog.Kind == "grok" {
		own, err := GrokFolder(s.dataDir, id)
		if err == nil {
			_, err = GrokConfig(own, EngineURL(s.addr), token)
		}
		if err != nil {
			revoke()
			_ = os.Remove(own)
			return nil, httpx.Fail(http.StatusBadRequest, "terminal_failed", err.Error())
		}
		cwd = own
		end = func() {
			revoke()
			GrokForget(own, token)
		}
	}
	if prog.Kind == "opencode" {
		own, err := OpencodeFolder(s.dataDir, id)
		if err == nil {
			_, err = OpencodeConfig(own, EngineURL(s.addr), token)
		}
		if err != nil {
			revoke()
			_ = os.Remove(own)
			return nil, httpx.Fail(http.StatusBadRequest, "terminal_failed", err.Error())
		}
		cwd = own
		end = func() {
			revoke()
			OpencodeForget(own)
		}
	}
	launch, err := Launch(argv)
	if err != nil && refused(err) && prog.Kind == "codex" {
		launch, err = Launch(append([]string{found.Path}, codexBare(EngineURL(s.addr))...))
	}
	if err != nil {
		end()
		return nil, httpx.Fail(http.StatusBadRequest, "terminal_failed", err.Error())
	}
	sess, err := s.Terms.Open(p.UserID, prog.Title, prog.Kind, cwd, launch, append(s.envFor(found.Path), TabTokenVar+"="+token), cols, rows)
	if err != nil {
		end()
		return nil, httpx.Fail(http.StatusBadRequest, "terminal_failed", err.Error())
	}
	sess.OnClose(end)
	return sess, nil
}

func (s *Service) installTab(p *policy.Principal, kind string, cols, rows int) (*Session, error) {
	if !installable(kind) {
		return nil, httpx.Fail(http.StatusNotFound, "unknown_program", "form.md does not know a program called "+kind)
	}
	title := "Install " + agentlookup.Programs[kind].Title
	if running := s.Terms.Running(p.UserID, "install"); running != nil {
		return running, nil
	}
	argv := agentlookup.InstallArgv(kind, nil, "")
	if len(argv) == 0 {
		return nil, httpx.Fail(http.StatusBadRequest, "no_install", "form.md has no install command for "+agentlookup.Programs[kind].Title+" on this system")
	}
	home, _ := os.UserHomeDir()
	shown := "$ " + agentlookup.Install(kind, "") + "\r\n"
	sess, err := s.Terms.Open(p.UserID, title, "install", home, argv, s.env(), cols, rows, shown)
	if err != nil {
		return nil, httpx.Fail(http.StatusBadRequest, "terminal_failed", err.Error())
	}
	sess.OnExit(ForgetPrograms)
	return sess, nil
}

func (s *Service) Available(r *http.Request, p *policy.Principal) bool {
	kinds, _, _ := s.kinds(r, p)
	return len(kinds) > 0
}

func (s *Service) kinds(r *http.Request, p *policy.Principal) ([]string, string, string) {
	if err := s.gate(r, p); err != nil {
		var fail *httpx.APIError
		if errors.As(err, &fail) {
			return []string{}, fail.Code, fail.Message
		}
		return []string{}, "refused", err.Error()
	}
	return []string{"shell", "claude", "codex", "opencode", "grok", "cursor", "antigravity", "ollama", "chat"}, "", ""
}

func (s *Service) terminalOf(p *policy.Principal, id string) (*Session, error) {
	sess := s.Terms.Get(p.UserID, id)
	if sess == nil {
		return nil, httpx.Fail(http.StatusNotFound, "not_found", "no such terminal")
	}
	return sess, nil
}

func (m module) Mount(r *httpx.Router, d *app.Deps) error {
	s := m.s
	a := s.Auth
	r.HandleFunc("GET /api/claude", a.RequireSession(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		on := s.enabled() && p.IsOwner() && (s.forced() || Direct(r))
		out := map[string]any{"enabled": on, "windows": runtimeWindows(), "folder": agentDir(s.dataDir), "engine_url": EngineURL(s.addr), "contract": DockContract}
		if on {
			out["claude"] = Detect(EngineURL(s.addr), r.URL.Query().Get("fresh") == "1")
			out["terminal"] = nil
			if running := s.Terms.RunningClaude(p.UserID); running != nil {
				out["terminal"] = running.Snapshot()
			}
		}
		httpx.JSON(w, http.StatusOK, out)
		return nil
	}))
	r.HandleFunc("GET /api/dock", a.RequireSession(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		kinds, code, reason := s.kinds(r, p)
		httpx.JSON(w, http.StatusOK, map[string]any{"contract": DockContract, "kinds": kinds, "code": code, "reason": reason, "consent": "credential"})
		return nil
	}))
	r.HandleFunc("GET /api/dock/agents", a.RequireSession(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.gate(r, p); err != nil {
			return err
		}
		out := map[string]any{"contract": DockContract}
		for kind, info := range AgentStatus(EngineURL(s.addr), r.URL.Query().Get("fresh") == "1") {
			out[kind] = info
		}
		httpx.JSON(w, http.StatusOK, out)
		return nil
	}))
	r.HandleFunc("POST /api/agents/install", a.RequireSession(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.gate(r, p); err != nil {
			return err
		}
		var in struct {
			Kind string `json:"kind"`
			Cols int    `json:"cols"`
			Rows int    `json:"rows"`
		}
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		sess, err := s.installTab(p, in.Kind, in.Cols, in.Rows)
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusCreated, sess.Snapshot())
		return nil
	}))
	r.HandleFunc("GET /api/terminal", a.RequireSession(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.gate(r, p); err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, map[string]any{"terminals": s.Terms.List(p.UserID)})
		return nil
	}))
	r.HandleFunc("POST /api/terminal", a.RequireSession(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.gate(r, p); err != nil {
			return err
		}
		var in struct {
			Kind    string `json:"kind"`
			Cwd     string `json:"cwd"`
			Cols    int    `json:"cols"`
			Rows    int    `json:"rows"`
			Resume  string `json:"resume"`
			Context string `json:"context"`
		}
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		if in.Kind == "claude" {
			sess, err := s.openClaude(r.Context(), p, strings.TrimSpace(in.Context), in.Resume, in.Cwd, in.Cols, in.Rows)
			if err != nil {
				return err
			}
			httpx.JSON(w, http.StatusCreated, sess.Snapshot())
			return nil
		}
		if prog, ok := programOf(in.Kind); ok {
			sess, err := s.openAgent(r.Context(), p, prog, in.Cwd, in.Cols, in.Rows)
			if err != nil {
				return err
			}
			httpx.JSON(w, http.StatusCreated, sess.Snapshot())
			return nil
		}
		sess, err := s.Terms.Open(p.UserID, "", "shell", in.Cwd, nil, s.env(), in.Cols, in.Rows)
		if err != nil {
			return httpx.Fail(http.StatusBadRequest, "terminal_failed", err.Error())
		}
		httpx.JSON(w, http.StatusCreated, sess.Snapshot())
		return nil
	}))
	r.HandleFunc("POST /api/claude/open", a.RequireSession(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.gate(r, p); err != nil {
			return err
		}
		var in struct {
			Prompt string `json:"prompt"`
			Fresh  bool   `json:"fresh"`
			Resume string `json:"resume"`
			Tab    string `json:"tab"`
			Cols   int    `json:"cols"`
			Rows   int    `json:"rows"`
		}
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		prompt := strings.TrimSpace(in.Prompt)
		running := s.Terms.RunningClaude(p.UserID)
		if named := s.Terms.Get(p.UserID, in.Tab); named != nil && named.Kind == "claude" && named.Snapshot().Alive {
			running = named
		}
		if running != nil && !in.Fresh && in.Resume == "" {
			if prompt != "" {
				running.Write([]byte(pasteOn + prompt + pasteOff + "\r"))
			}
			httpx.JSON(w, http.StatusOK, running.Snapshot())
			return nil
		}
		sess, err := s.openClaude(r.Context(), p, prompt, in.Resume, "", in.Cols, in.Rows)
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusCreated, sess.Snapshot())
		return nil
	}))
	r.HandleFunc("POST /api/terminal/{id}/input", a.RequireSession(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.gate(r, p); err != nil {
			return err
		}
		sess, err := s.terminalOf(p, r.PathValue("id"))
		if err != nil {
			return err
		}
		var in struct {
			Data string `json:"data"`
		}
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		if !sess.Snapshot().Alive {
			return httpx.Fail(http.StatusConflict, "exited", "the terminal has exited; restart it or open a new one")
		}
		sess.Write([]byte(in.Data))
		httpx.JSON(w, http.StatusOK, map[string]any{"written": len(in.Data)})
		return nil
	}))
	r.HandleFunc("GET /api/terminal/{id}/read", a.RequireSession(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.gate(r, p); err != nil {
			return err
		}
		sess, err := s.terminalOf(p, r.PathValue("id"))
		if err != nil {
			return err
		}
		n, _ := strconv.Atoi(r.URL.Query().Get("chars"))
		if n <= 0 {
			n = 4000
		}
		if n > 200000 {
			n = 200000
		}
		text := []rune(plainText(sess.Scrollback()))
		if len(text) > n {
			text = text[len(text)-n:]
		}
		httpx.JSON(w, http.StatusOK, map[string]any{"id": sess.ID, "alive": sess.Snapshot().Alive, "text": string(text)})
		return nil
	}))
	r.HandleFunc("POST /api/terminal/{id}/resize", a.RequireSession(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.gate(r, p); err != nil {
			return err
		}
		sess, err := s.terminalOf(p, r.PathValue("id"))
		if err != nil {
			return err
		}
		var in struct {
			Cols int `json:"cols"`
			Rows int `json:"rows"`
		}
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		sess.Resize(in.Cols, in.Rows)
		httpx.JSON(w, http.StatusOK, map[string]any{"id": sess.ID, "cols": in.Cols, "rows": in.Rows})
		return nil
	}))
	r.HandleFunc("POST /api/terminal/{id}/restart", a.RequireSession(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.gate(r, p); err != nil {
			return err
		}
		sess, err := s.Terms.Restart(p.UserID, r.PathValue("id"))
		if err != nil {
			return httpx.Fail(http.StatusNotFound, "not_found", err.Error())
		}
		httpx.JSON(w, http.StatusOK, sess.Snapshot())
		return nil
	}))
	r.HandleFunc("DELETE /api/terminal/{id}", a.RequireSession(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.gate(r, p); err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, map[string]any{"closed": s.Terms.Close(p.UserID, r.PathValue("id"))})
		return nil
	}))
	r.HandleFunc("GET /api/terminal/{id}/attach", a.RequireSession(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.gate(r, p); err != nil {
			return err
		}
		sess := s.Terms.Get(p.UserID, r.PathValue("id"))
		if sess == nil {
			return httpx.Fail(http.StatusNotFound, "not_found", "no such terminal")
		}
		c, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{"tauri.localhost"}})
		if err != nil {
			return nil
		}
		s.attach(r.Context(), c, sess, p)
		return nil
	}))

	r.HandleFunc("GET /api/claude/chat", a.RequireSession(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.gate(r, p); err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, s.Chats.of(p.UserID).snapshot())
		return nil
	}))
	r.HandleFunc("POST /api/claude/chat", a.RequireSession(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.gate(r, p); err != nil {
			return err
		}
		var in struct {
			Text    string `json:"text"`
			Context string `json:"context"`
			Note    string `json:"note"`
		}
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		shown := strings.TrimSpace(in.Text)
		if shown == "" {
			return httpx.Fail(http.StatusBadRequest, "empty", "type a message first")
		}
		prompt := shown
		if c := strings.TrimSpace(in.Context); c != "" {
			prompt = shown + " (" + c + ")"
		}
		ch := s.Chats.of(p.UserID)
		ch.mu.Lock()
		busy := ch.state.Busy
		ch.mu.Unlock()
		if busy {
			return httpx.Fail(http.StatusConflict, "busy", "Claude is still answering; wait or press Stop")
		}
		info := Detect(EngineURL(s.addr), true)
		if !info.Installed {
			return httpx.Fail(http.StatusBadRequest, "claude_missing", info.Said)
		}
		token, err := s.Auth.AppToken(r.Context(), p.UserID)
		if err != nil {
			return err
		}
		mcpFile, err := MCPConfigFile(s.dataDir, p.UserID, EngineURL(s.addr), token)
		if err != nil {
			return err
		}
		ch.mu.Lock()
		if ch.state.Busy {
			ch.mu.Unlock()
			return httpx.Fail(http.StatusConflict, "busy", "Claude is still answering; wait or press Stop")
		}
		session := ch.state.Session
		argv, files, err := chatArgv(s.dataDir, agentDir(s.dataDir), info.Path, session, mcpFile)
		if err != nil {
			forgetFiles(files)
			ch.mu.Unlock()
			return httpx.Fail(http.StatusBadRequest, "chat_failed", err.Error())
		}
		ch.state.Busy = true
		ch.state.Turn++
		ch.state.Messages = append(ch.state.Messages, Message{Role: "user", Text: shown, Note: strings.TrimSpace(in.Note)})
		ch.mu.Unlock()
		h := w.Header()
		h.Set("Content-Type", "text/event-stream")
		h.Set("Cache-Control", "no-cache")
		h.Set("X-Accel-Buffering", "no")
		w.WriteHeader(http.StatusOK)
		rc := http.NewResponseController(w)
		var wmu sync.Mutex
		gone := false
		write := func(kind string, data map[string]any) {
			wmu.Lock()
			defer wmu.Unlock()
			if gone {
				return
			}
			raw, _ := json.Marshal(data)
			if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, raw); err != nil {
				gone = true
				return
			}
			_ = rc.Flush()
		}
		send := func(kind string, data map[string]any) {
			ch.fan(kind, data)
			write(kind, data)
		}
		send("start", map[string]any{"text": shown, "note": strings.TrimSpace(in.Note)})
		done := make(chan struct{})
		go func() {
			ch.run(argv, agentDir(s.dataDir), s.envFor(info.Path), prompt, send)
			forgetFiles(files)
			close(done)
		}()
		select {
		case <-done:
		case <-r.Context().Done():
			wmu.Lock()
			gone = true
			wmu.Unlock()
		}
		return nil
	}))
	r.HandleFunc("POST /api/claude/chat/cancel", a.RequireSession(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.gate(r, p); err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, map[string]any{"stopped": s.Chats.of(p.UserID).cancel()})
		return nil
	}))
	r.HandleFunc("POST /api/claude/chat/reset", a.RequireSession(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.gate(r, p); err != nil {
			return err
		}
		ch := s.Chats.of(p.UserID)
		ch.cancel()
		ch.mu.Lock()
		ch.state = ChatState{Messages: []Message{}, Turn: ch.state.Turn + 1}
		ch.mu.Unlock()
		ch.fan("reset", map[string]any{})
		httpx.JSON(w, http.StatusOK, map[string]any{"reset": true})
		return nil
	}))
	r.HandleFunc("GET /api/claude/chat/events", a.RequireSession(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.gate(r, p); err != nil {
			return err
		}
		ch := s.Chats.of(p.UserID)
		sub, state := ch.subscribe()
		defer ch.unsubscribe(sub)
		h := w.Header()
		h.Set("Content-Type", "text/event-stream")
		h.Set("Cache-Control", "no-cache")
		h.Set("X-Accel-Buffering", "no")
		w.WriteHeader(http.StatusOK)
		rc := http.NewResponseController(w)
		emit := func(kind string, data any) bool {
			raw, _ := json.Marshal(data)
			if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, raw); err != nil {
				return false
			}
			return rc.Flush() == nil
		}
		if !emit("snapshot", state) {
			return nil
		}
		beat := time.NewTicker(25 * time.Second)
		defer beat.Stop()
		for {
			select {
			case <-r.Context().Done():
				return nil
			case ev := <-sub:
				if !emit(ev.Kind, ev.Data) {
					return nil
				}
			case <-beat.C:
				if _, err := fmt.Fprint(w, ": keep-alive\n\n"); err != nil || rc.Flush() != nil {
					return nil
				}
			}
		}
	}))
	r.HandleFunc("GET /api/claude/sessions", a.RequireSession(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.gate(r, p); err != nil {
			return err
		}
		cur := s.Chats.of(p.UserID).snapshot().Session
		httpx.JSON(w, http.StatusOK, map[string]any{"sessions": conversations(agentDir(s.dataDir), cur), "folder": agentDir(s.dataDir)})
		return nil
	}))
	r.HandleFunc("POST /api/claude/adopt", a.RequireSession(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.gate(r, p); err != nil {
			return err
		}
		var in struct {
			Session string `json:"session"`
		}
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		ch := s.Chats.of(p.UserID)
		list := conversations(agentDir(s.dataDir), "")
		pick := ""
		for _, c := range list {
			if c.ID == in.Session || (in.Session == "" && pick == "") {
				pick = c.ID
			}
		}
		if pick == "" {
			return httpx.Fail(http.StatusNotFound, "not_found", "no Claude Code conversation was found in form.md's agent folder yet")
		}
		msgs := transcript(projectDir(agentDir(s.dataDir)) + "/" + pick + ".jsonl")
		ch.mu.Lock()
		if ch.state.Busy {
			ch.mu.Unlock()
			return httpx.Fail(http.StatusConflict, "busy", "Claude is still answering; wait or press Stop")
		}
		ch.state = ChatState{Session: pick, Messages: msgs, Turn: ch.state.Turn + 1}
		ch.mu.Unlock()
		ch.fan("adopted", map[string]any{"session": pick, "count": len(msgs)})
		httpx.JSON(w, http.StatusOK, ch.snapshot())
		return nil
	}))

	r.HandleFunc("PUT /api/commands/catalogue", a.RequireSession(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in struct {
			Commands []CommandSpec `json:"commands"`
		}
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		s.Bridge.SetCatalogue(p.UserID, in.Commands)
		httpx.JSON(w, http.StatusOK, map[string]any{"count": len(in.Commands)})
		return nil
	}))
	r.HandleFunc("GET /api/commands", a.Require(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		httpx.JSON(w, http.StatusOK, map[string]any{"commands": s.CatalogueFor(p, r.URL.Query().Get("q"))})
		return nil
	}))
	r.HandleFunc("GET /api/commands/{id}", a.Require(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		c, ok := s.DescribeFor(p, r.PathValue("id"))
		if !ok {
			return httpx.Fail(http.StatusNotFound, "not_found", "no such command in the open window")
		}
		httpx.JSON(w, http.StatusOK, c)
		return nil
	}))
	r.HandleFunc("POST /api/commands/run", a.Require(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in struct {
			ID     string         `json:"id"`
			Params map[string]any `json:"params"`
		}
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		out, err := s.RunCommand(r.Context(), p, in.ID, in.Params)
		if err != nil {
			return httpx.Fail(http.StatusBadRequest, "command_failed", err.Error())
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(out)
		return nil
	}))
	r.HandleFunc("POST /api/commands/result", a.RequireSession(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in struct {
			CallID      string          `json:"call_id"`
			WorkspaceID string          `json:"workspace_id"`
			Result      json.RawMessage `json:"result"`
			Error       string          `json:"error"`
		}
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, map[string]any{"delivered": s.Bridge.Answer(in.CallID, in.WorkspaceID, in.Result, in.Error)})
		return nil
	}))
	return nil
}

func (s *Service) SetReach(fn func(ctx context.Context, p *policy.Principal) ([]string, error)) {
	s.reach = fn
}

var ErrNoReach = errors.New("this credential cannot reach a workspace the window can show")

var sessionOnlyPrefixes = []string{"account.", "admin.", "prefs.", "dock.", "agent.", "extensions.", "ext.", "transfer.", "trash."}

var sessionOnlyCommands = map[string]bool{"workspace.new": true}

var agentTrashCommands = map[string]bool{"trash.open": true, "trash.restore": true}

func sessionOnly(id string) bool {
	if sessionOnlyCommands[id] {
		return true
	}
	if agentTrashCommands[id] {
		return false
	}
	for _, pre := range sessionOnlyPrefixes {
		if strings.HasPrefix(id, pre) {
			return true
		}
	}
	return false
}

func (s *Service) RunCommand(ctx context.Context, p *policy.Principal, id string, params map[string]any) (json.RawMessage, error) {
	if !p.IsSession() && sessionOnly(id) {
		return nil, fmt.Errorf("%s works only for the person signed in to the window; an agent or script cannot run it", id)
	}
	spec, ok := s.Bridge.Describe(p.UserID, id)
	if ok && spec.Mutates && !p.CanWrite() {
		return nil, fmt.Errorf("%s changes the workspace and this credential is read-only", id)
	}
	var scope []string
	if !p.IsSession() {
		if s.reach == nil {
			return nil, ErrNoReach
		}
		ws, err := s.reach(ctx, p)
		if err != nil {
			return nil, err
		}
		scope = make([]string, 0, len(ws))
		for _, w := range ws {
			if p.Reaches(w) {
				scope = append(scope, w)
			}
		}
		if len(scope) == 0 {
			return nil, ErrNoReach
		}
	}
	return s.Bridge.Run(ctx, p, id, params, scope)
}

func (s *Service) CatalogueFor(p *policy.Principal, filter string) any {
	list := s.Bridge.Catalogue(p.UserID, filter)
	if p.IsSession() {
		return list
	}
	out := make([]CommandSpec, 0, len(list))
	for _, c := range list {
		if !sessionOnly(c.ID) {
			out = append(out, c)
		}
	}
	return out
}

func (s *Service) DescribeFor(p *policy.Principal, id string) (any, bool) {
	if !p.IsSession() && sessionOnly(id) {
		return nil, false
	}
	return s.Bridge.Describe(p.UserID, id)
}

func (s *Service) attach(ctx context.Context, c *websocket.Conn, sess *Session, p *policy.Principal) {
	defer c.CloseNow()
	ch, backlog, alive := sess.Attach()
	defer sess.Detach(ch)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	at := &attachment{user: p.UserID, cred: p.CredentialID, cancel: cancel}
	s.mu.Lock()
	s.attached[at] = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.attached, at)
		s.mu.Unlock()
	}()
	if !s.Auth.CredentialLive(ctx, p) {
		return
	}
	if len(backlog) > 0 {
		if c.Write(ctx, websocket.MessageBinary, backlog) != nil {
			return
		}
	}
	exit := []byte(`{"type":"exit"}`)
	if !alive {
		_ = c.Write(ctx, websocket.MessageText, exit)
	}
	go func() {
		defer cancel()
		for data := range ch {
			if c.Write(ctx, websocket.MessageBinary, data) != nil {
				return
			}
		}
		_ = c.Write(ctx, websocket.MessageText, exit)
	}()
	for {
		_, raw, err := c.Read(ctx)
		if err != nil {
			return
		}
		var msg struct {
			Type string `json:"type"`
			Data string `json:"data"`
			Cols int    `json:"cols"`
			Rows int    `json:"rows"`
		}
		if json.Unmarshal(raw, &msg) != nil {
			continue
		}
		switch msg.Type {
		case "input":
			sess.Write([]byte(msg.Data))
		case "resize":
			sess.Resize(msg.Cols, msg.Rows)
		}
	}
}
