package claudecode

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/nodemode-ai/form.md/internal/ids"
)

const scrollback = 256 * 1024

type Session struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Kind    string `json:"kind"`
	Cwd     string `json:"cwd"`
	Alive   bool   `json:"alive"`
	Created int64  `json:"created_at"`

	owner string
	argv  []string
	env   []string
	mu    sync.Mutex
	con   console
	buf   []byte
	total int
	subs  map[chan []byte]struct{}
	gen   int
	cols  uint16
	rows  uint16

	closed  bool
	onClose []func()
	onExit  []func()
}

func (s *Session) OnClose(fn func()) {
	s.mu.Lock()
	if !s.closed {
		s.onClose = append(s.onClose, fn)
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()
	fn()
}

type Terminals struct {
	mu       sync.Mutex
	sessions map[string]*Session
}

func newTerminals() *Terminals { return &Terminals{sessions: map[string]*Session{}} }

func loginShell() []string {
	if runtime.GOOS == "windows" {
		if c := strings.Trim(strings.TrimSpace(os.Getenv("COMSPEC")), `"`); c != "" {
			if st, err := os.Stat(c); err == nil && st.Mode().IsRegular() {
				return []string{c}
			}
		}
		for _, name := range []string{"cmd.exe", "powershell.exe"} {
			if p, err := exec.LookPath(name); err == nil {
				return []string{p}
			}
		}
		return []string{"cmd.exe"}
	}
	sh := os.Getenv("SHELL")
	if sh == "" {
		if p, err := exec.LookPath("bash"); err == nil {
			sh = p
		} else {
			sh = "/bin/sh"
		}
	}
	return []string{sh, "-l"}
}

func (t *Terminals) Open(owner, title, kind, cwd string, argv, env []string, cols, rows int, shown ...string) (*Session, error) {
	if cwd == "" {
		cwd, _ = os.UserHomeDir()
	}
	if st, err := os.Stat(cwd); err != nil || !st.IsDir() {
		return nil, fmt.Errorf("no folder %s", cwd)
	}
	if len(argv) == 0 {
		argv = loginShell()
	}
	s := &Session{ID: ids.New(), Title: title, Kind: kind, Cwd: cwd, Created: time.Now().UnixMilli(), owner: owner, argv: argv, env: env,
		subs: map[chan []byte]struct{}{}, cols: clamp(cols, 10, 500, 100), rows: clamp(rows, 4, 300, 30), buf: []byte(strings.Join(shown, ""))}
	if err := s.spawn(); err != nil {
		return nil, err
	}
	t.mu.Lock()
	if s.Title == "" {
		s.Title = fmt.Sprintf("Terminal %d", len(t.sessions)+1)
	}
	t.sessions[s.ID] = s
	t.mu.Unlock()
	return s, nil
}

func clamp(v, lo, hi, def int) uint16 {
	if v <= 0 {
		v = def
	}
	if v < lo {
		v = lo
	}
	if v > hi {
		v = hi
	}
	return uint16(v)
}

func (s *Session) spawn() error {
	con, err := startConsole(s.argv, s.Cwd, s.env, s.cols, s.rows)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.con, s.Alive = con, true
	gen := s.gen
	s.mu.Unlock()
	go s.pump(con, gen)
	return nil
}

func (s *Session) pump(con console, gen int) {
	chunk := make([]byte, 32*1024)
	for {
		n, err := con.Read(chunk)
		if n > 0 {
			data := append([]byte(nil), chunk[:n]...)
			s.mu.Lock()
			if s.gen != gen {
				s.mu.Unlock()
				_ = con.Wait()
				return
			}
			s.buf = append(s.buf, data...)
			s.total += len(data)
			if over := len(s.buf) - scrollback; over > 0 {
				s.buf = append([]byte(nil), s.buf[over:]...)
			}
			for ch := range s.subs {
				select {
				case ch <- data:
				default:
				}
			}
			s.mu.Unlock()
		}
		if err != nil {
			break
		}
	}
	_ = con.Wait()
	s.mu.Lock()
	if s.gen != gen {
		s.mu.Unlock()
		return
	}
	s.Alive = false
	for ch := range s.subs {
		close(ch)
		delete(s.subs, ch)
	}
	hooks := s.onExit
	s.mu.Unlock()
	for _, fn := range hooks {
		fn()
	}
}

func (s *Session) OnExit(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onExit = append(s.onExit, fn)
}

func (s *Session) Attach() (chan []byte, []byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ch := make(chan []byte, 512)
	backlog := append([]byte(nil), s.buf...)
	if s.Alive {
		s.subs[ch] = struct{}{}
	} else {
		close(ch)
	}
	return ch, backlog, s.Alive
}

func (s *Session) Detach(ch chan []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.subs[ch]; ok {
		delete(s.subs, ch)
		close(ch)
	}
}

func (s *Session) Write(p []byte) {
	s.mu.Lock()
	con, alive := s.con, s.Alive
	s.mu.Unlock()
	if alive && con != nil {
		_, _ = con.Write(p)
	}
}

func (s *Session) Resize(cols, rows int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cols, s.rows = clamp(cols, 10, 500, 100), clamp(rows, 4, 300, 30)
	if s.Alive && s.con != nil {
		_ = s.con.Resize(s.cols, s.rows)
	}
}

func (s *Session) stop() {
	s.halt(true)
	s.mu.Lock()
	hooks := s.onClose
	s.closed, s.onClose = true, nil
	s.mu.Unlock()
	for _, fn := range hooks {
		fn()
	}
}

func (s *Session) halt(dropSubs bool) {
	s.mu.Lock()
	s.gen++
	con := s.con
	if dropSubs {
		for ch := range s.subs {
			close(ch)
			delete(s.subs, ch)
		}
	}
	s.Alive = false
	s.mu.Unlock()
	if con != nil {
		_ = con.Kill()
		_ = con.Close()
	}
}

func (s *Session) Snapshot() Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Session{ID: s.ID, Title: s.Title, Kind: s.Kind, Cwd: s.Cwd, Alive: s.Alive, Created: s.Created}
}

func (t *Terminals) Restart(owner, id string) (*Session, error) {
	s := t.Get(owner, id)
	if s == nil {
		return nil, errNoTerminal
	}
	s.halt(false)
	s.mu.Lock()
	s.buf = []byte("\x1bc")
	for ch := range s.subs {
		select {
		case ch <- []byte("\x1bc"):
		default:
		}
	}
	s.mu.Unlock()
	return s, s.spawn()
}

var ansi = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(\x07|\x1b\\)|\x1b[@-_]`)

func plainText(raw []byte) string {
	text := ansi.ReplaceAllString(string(raw), "")
	return strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "")
}

func (s *Session) Scrollback() []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]byte(nil), s.buf...)
}

func (t *Terminals) RunningClaude(owner string) *Session { return t.Running(owner, "claude") }

func (t *Terminals) Running(owner, kind string) *Session {
	t.mu.Lock()
	defer t.mu.Unlock()
	var newest *Session
	for _, s := range t.sessions {
		if s.owner == owner && s.Kind == kind {
			s.mu.Lock()
			alive := s.Alive
			s.mu.Unlock()
			if alive && (newest == nil || s.Created > newest.Created || (s.Created == newest.Created && s.ID > newest.ID)) {
				newest = s
			}
		}
	}
	return newest
}

var errNoTerminal = errors.New("no such terminal")

func (t *Terminals) Get(owner, id string) *Session {
	t.mu.Lock()
	defer t.mu.Unlock()
	s := t.sessions[id]
	if s == nil || s.owner != owner {
		return nil
	}
	return s
}

func (t *Terminals) List(owner string) []Session {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := []Session{}
	for _, s := range t.sessions {
		if s.owner == owner {
			out = append(out, s.Snapshot())
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Created != out[j].Created {
			return out[i].Created < out[j].Created
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func (t *Terminals) Close(owner, id string) bool {
	t.mu.Lock()
	s := t.sessions[id]
	if s == nil || s.owner != owner {
		t.mu.Unlock()
		return false
	}
	delete(t.sessions, id)
	t.mu.Unlock()
	s.stop()
	return true
}

func (t *Terminals) CloseAll() {
	t.mu.Lock()
	all := t.sessions
	t.sessions = map[string]*Session{}
	t.mu.Unlock()
	for _, s := range all {
		s.stop()
	}
}

func runtimeWindows() bool { return runtime.GOOS == "windows" }

func agentDir(dataDir string) string {
	d := filepath.Join(dataDir, "agent")
	if v := strings.TrimSpace(os.Getenv("FORMMD_AGENT_DIR")); v != "" {
		d = v
	}
	if err := os.MkdirAll(d, 0o700); err != nil {
		d = filepath.Join(dataDir, "agent")
		_ = os.MkdirAll(d, 0o700)
	}
	return d
}
