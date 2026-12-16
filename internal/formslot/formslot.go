package formslot

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/nodemode-ai/form.md/internal/app"
	"github.com/nodemode-ai/form.md/internal/auth"
	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/nowindow"
	"github.com/nodemode-ai/form.md/internal/policy"
)

const (
	Protocol = "2025-11-25"
	BinVar   = "FORMMD_FORMSLOT_BIN"
	wait     = 60 * time.Second
)

type Tool struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type Status struct {
	Available bool            `json:"available"`
	Said      string          `json:"said,omitempty"`
	Server    json.RawMessage `json:"server,omitempty"`
	Tools     []Tool          `json:"tools"`
}

type Service struct {
	auth    *auth.Service
	version string
	mu      sync.Mutex
	cmd     *exec.Cmd
	in      io.WriteCloser
	answers map[int]chan json.RawMessage
	next    int
	server  json.RawMessage
}

func New(a *auth.Service, version string) *Service {
	return &Service{auth: a, version: version}
}

func Program() string {
	if p := os.Getenv(BinVar); p != "" {
		if st, err := os.Stat(p); err == nil && !st.IsDir() && st.Mode()&0o111 != 0 {
			return p
		}
	}
	if p, err := exec.LookPath("formslot"); err == nil {
		return p
	}
	return ""
}

type envelope struct {
	ID     *int            `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (s *Service) send(msg map[string]any) error {
	raw, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	_, err = s.in.Write(append(raw, '\n'))
	return err
}

func (s *Service) read(out io.Reader, done chan struct{}) {
	sc := bufio.NewScanner(out)
	sc.Buffer(make([]byte, 64<<10), 16<<20)
	for sc.Scan() {
		var e envelope
		if json.Unmarshal(sc.Bytes(), &e) != nil || e.ID == nil {
			continue
		}
		reply := e.Result
		if e.Error != nil {
			reply, _ = json.Marshal(map[string]string{"__error": e.Error.Message})
		}
		s.mu.Lock()
		ch := s.answers[*e.ID]
		delete(s.answers, *e.ID)
		s.mu.Unlock()
		if ch != nil {
			ch <- reply
		}
	}
	close(done)
}

func (s *Service) start() error {
	if s.cmd != nil {
		return nil
	}
	path := Program()
	if path == "" {
		return errors.New("FormSlot is not in this build")
	}
	cmd := nowindow.Command(path, "mcp")
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	s.cmd, s.in, s.answers = cmd, in, map[int]chan json.RawMessage{}
	done := make(chan struct{})
	go s.read(out, done)
	go func() {
		<-done
		gone, _ := json.Marshal(map[string]string{"__error": "FormSlot stopped"})
		s.mu.Lock()
		if s.cmd == cmd {
			for id, ch := range s.answers {
				ch <- gone
				delete(s.answers, id)
			}
			s.cmd, s.in, s.answers, s.server = nil, nil, nil, nil
		}
		s.mu.Unlock()
		_ = in.Close()
		_ = cmd.Wait()
	}()
	return nil
}

func (s *Service) ask(method string, params any) (json.RawMessage, error) {
	s.mu.Lock()
	if err := s.start(); err != nil {
		s.mu.Unlock()
		return nil, err
	}
	fresh := s.server == nil
	s.mu.Unlock()
	if fresh {
		got, err := s.call("initialize", map[string]any{"protocolVersion": Protocol, "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "form.md", "version": s.version}})
		if err != nil {
			return nil, err
		}
		var init struct {
			Server json.RawMessage `json:"serverInfo"`
		}
		_ = json.Unmarshal(got, &init)
		s.mu.Lock()
		if s.in == nil {
			s.mu.Unlock()
			return nil, errors.New("FormSlot stopped")
		}
		s.server = init.Server
		_ = s.send(map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"})
		s.mu.Unlock()
	}
	return s.call(method, params)
}

func (s *Service) call(method string, params any) (json.RawMessage, error) {
	s.mu.Lock()
	if s.in == nil {
		s.mu.Unlock()
		return nil, errors.New("FormSlot stopped")
	}
	id := s.next
	s.next++
	ch := make(chan json.RawMessage, 1)
	s.answers[id] = ch
	err := s.send(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params})
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	select {
	case got := <-ch:
		var fail struct {
			Error string `json:"__error"`
		}
		if json.Unmarshal(got, &fail) == nil && fail.Error != "" {
			return nil, errors.New(fail.Error)
		}
		return got, nil
	case <-time.After(wait):
		s.mu.Lock()
		delete(s.answers, id)
		s.mu.Unlock()
		return nil, errors.New("FormSlot gave no answer")
	}
}

func (s *Service) Status() Status {
	if Program() == "" {
		return Status{Said: "FormSlot is not in this build.", Tools: []Tool{}}
	}
	got, err := s.ask("tools/list", map[string]any{})
	if err != nil {
		s.mu.Lock()
		s.server = nil
		s.mu.Unlock()
		return Status{Said: "FormSlot did not start: " + err.Error(), Tools: []Tool{}}
	}
	var list struct {
		Tools []Tool `json:"tools"`
	}
	_ = json.Unmarshal(got, &list)
	if list.Tools == nil {
		list.Tools = []Tool{}
	}
	s.mu.Lock()
	server := s.server
	s.mu.Unlock()
	return Status{Available: true, Server: server, Tools: list.Tools}
}

func (s *Service) Call(name string, args map[string]any) (json.RawMessage, error) {
	return s.ask("tools/call", map[string]any{"name": name, "arguments": args})
}

func (s *Service) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cmd != nil && s.cmd.Process != nil {
		_ = s.cmd.Process.Kill()
	}
}

func (s *Service) Module() app.Module { return module{s} }

type module struct{ s *Service }

func (module) ID() string { return "formslot" }

func (m module) Stop() { m.s.Stop() }

func (m module) Mount(r *httpx.Router, _ *app.Deps) error {
	r.HandleFunc("GET /api/formslot", m.s.auth.RequireSession(func(w http.ResponseWriter, _ *http.Request, _ *policy.Principal) error {
		httpx.JSON(w, http.StatusOK, m.s.Status())
		return nil
	}))
	r.HandleFunc("POST /api/formslot/call", m.s.auth.RequireOwner(func(w http.ResponseWriter, r *http.Request, _ *policy.Principal) error {
		var in struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		if in.Arguments == nil {
			in.Arguments = map[string]any{}
		}
		got, err := m.s.Call(in.Name, in.Arguments)
		if err != nil {
			return httpx.Fail(http.StatusBadGateway, "formslot_failed", err.Error())
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(got)
		return nil
	}))
	return nil
}
