package helper

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/nowindow"
)

const (
	Translate = "translate"
	Convert   = "convert"

	folder = "helper"
	done   = "ready"
)

//go:embed lock.json
var lockFile []byte

//go:embed all:py
var code embed.FS

type asset struct {
	To      string `json:"to,omitempty"`
	URL     string `json:"url"`
	SHA256  string `json:"sha256"`
	Size    int64  `json:"size"`
	Program string `json:"program,omitempty"`
}

type lock struct {
	Python    map[string]asset   `json:"python"`
	Translate map[string][]asset `json:"translate"`
	Convert   map[string][]asset `json:"convert"`
	Fonts     []asset            `json:"fonts"`
}

type bundle struct {
	dir     string
	list    []asset
	program string
}

type Part struct {
	ID        string `json:"id"`
	Supported bool   `json:"supported"`
	Installed bool   `json:"installed"`
	Size      int64  `json:"size"`
}

type Task struct {
	State string `json:"state"`
	Part  string `json:"part"`
	Done  int64  `json:"done"`
	Total int64  `json:"total"`
	Error string `json:"error,omitempty"`
}

type Manager struct {
	dir     string
	log     *slog.Logger
	client  *http.Client
	ctx     context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
	mu      sync.Mutex
	task    *Task
	written string
	python  bundle
	parts   map[string]bundle
	turn    chan struct{}
	Leave   func(part string)
}

var errUnsupported = httpx.Fail(http.StatusConflict, "helper_unsupported", "this kind of computer cannot run the program; use form.md on Windows, macOS or a Linux system with glibc")

func platform() string {
	arch := runtime.GOARCH
	if runtime.GOOS == "windows" {
		arch = "amd64"
	}
	if runtime.GOOS == "linux" {
		loader := map[string]string{"amd64": "/lib64/ld-linux-x86-64.so.2", "arm64": "/lib/ld-linux-aarch64.so.1"}[arch]
		if _, err := os.Stat(loader); err != nil {
			return ""
		}
	}
	return runtime.GOOS + "/" + arch
}

func named(kind string, list []asset) bundle {
	h := sha256.New()
	program := ""
	for _, a := range list {
		h.Write([]byte(a.To + a.SHA256))
		if a.Program != "" {
			program = a.Program
		}
	}
	return bundle{dir: kind + "-" + hex.EncodeToString(h.Sum(nil))[:12], list: list, program: program}
}

func New(dataDir string, log *slog.Logger) *Manager {
	if abs, err := filepath.Abs(dataDir); err == nil {
		dataDir = abs
	}
	ctx, cancel := context.WithCancel(context.Background())
	m := &Manager{dir: filepath.Join(dataDir, folder), log: log, client: &http.Client{}, ctx: ctx, cancel: cancel, parts: map[string]bundle{}, turn: make(chan struct{}, 2)}
	var l lock
	if err := json.Unmarshal(lockFile, &l); err != nil {
		panic(err)
	}
	at := platform()
	py, ok := l.Python[at]
	if !ok {
		return m
	}
	m.python = named("python", []asset{py})
	m.parts[Translate] = named(Translate, l.Translate[at])
	m.parts[Convert] = named(Convert, append(slices.Clone(l.Convert[at]), l.Fonts...))
	m.clean(m.parts[Translate])
	m.tidy()
	return m
}

func (m *Manager) Stop() {
	m.cancel()
	m.wg.Wait()
}

func (m *Manager) at(names ...string) string {
	return filepath.Join(append([]string{m.dir}, names...)...)
}

func (m *Manager) has(b bundle) bool {
	if b.dir == "" {
		return false
	}
	st, err := os.Stat(m.at(b.dir, done))
	return err == nil && !st.IsDir()
}

func (m *Manager) Ready(part string) bool {
	b := m.parts[part]
	return m.has(b) && (b.program != "" || m.has(m.python))
}

func (m *Manager) needs(part string) []bundle {
	var out []bundle
	for _, b := range []bundle{m.python, m.parts[part]} {
		if b.dir == m.python.dir && m.parts[part].program != "" {
			continue
		}
		if !m.has(b) {
			out = append(out, b)
		}
	}
	return out
}

func (m *Manager) Parts() []Part {
	out := []Part{}
	for _, id := range []string{Translate, Convert} {
		x := Part{ID: id}
		if b, ok := m.parts[id]; ok {
			x.Supported, x.Installed = true, m.Ready(id)
			need := m.needs(id)
			if x.Installed {
				need = []bundle{b}
			}
			for _, n := range need {
				for _, a := range n.list {
					x.Size += a.Size
				}
			}
		}
		out = append(out, x)
	}
	return out
}

func (m *Manager) Task() *Task {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.task == nil {
		return nil
	}
	t := *m.task
	return &t
}

func (m *Manager) Install(part string) error {
	b, ok := m.parts[part]
	if !ok {
		if part == Translate || part == Convert {
			return errUnsupported
		}
		return httpx.Fail(http.StatusNotFound, "not_found", "there is no such program")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.task != nil && m.task.State == "running" {
		return httpx.Fail(http.StatusConflict, "busy", "a program is being installed")
	}
	need := m.needs(part)
	t := &Task{State: "running", Part: part}
	for _, n := range need {
		for _, a := range n.list {
			t.Total += a.Size
		}
	}
	m.task = t
	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		var err error
		for _, n := range need {
			if err = m.fetch(m.ctx, n, t); err != nil {
				break
			}
		}
		if err == nil {
			err = m.try(m.ctx, b)
		}
		if err == nil {
			m.clean(b)
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		if err != nil {
			t.State, t.Error = "failed", err.Error()
			m.log.Warn("helper: install", "part", part, "err", err)
			return
		}
		t.State = "done"
	}()
	return nil
}

func (m *Manager) Remove(part string) error {
	b, ok := m.parts[part]
	if !ok {
		return httpx.Fail(http.StatusNotFound, "not_found", "there is no such program")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.task != nil && m.task.State == "running" {
		return httpx.Fail(http.StatusConflict, "busy", "a program is being installed")
	}
	m.task = nil
	if err := os.Remove(m.at(b.dir, done)); err != nil && !os.IsNotExist(err) {
		return err
	}
	if m.Leave != nil {
		m.Leave(part)
	}
	err := os.RemoveAll(m.at(b.dir))
	if e := m.tidy(); err == nil {
		err = e
	}
	return err
}

func (m *Manager) tidy() error {
	for _, x := range m.parts {
		if x.program == "" && m.has(x) {
			return nil
		}
	}
	return os.RemoveAll(m.at(m.python.dir))
}

func (m *Manager) try(ctx context.Context, b bundle) error {
	if b.program == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, tryTime)
	defer cancel()
	cmd := nowindow.CommandContext(ctx, m.at(b.dir, filepath.FromSlash(b.program)), "--check")
	cmd.Dir = m.at(b.dir)
	cmd.WaitDelay = 2 * time.Second
	said, err := cmd.CombinedOutput()
	if err == nil {
		return nil
	}
	m.log.Warn("helper: the program does not start", "err", err, "said", strings.TrimSpace(string(said)))
	if e := os.RemoveAll(m.at(b.dir)); e != nil {
		_ = os.Remove(m.at(b.dir, done))
	}
	return errOld
}

func (m *Manager) clean(b bundle) {
	list, _ := os.ReadDir(m.dir)
	for _, e := range list {
		kind, _, _ := strings.Cut(e.Name(), "-")
		same, _, _ := strings.Cut(b.dir, "-")
		if (kind == "python" && e.Name() != m.python.dir) || (kind == same && e.Name() != b.dir) {
			_ = os.RemoveAll(m.at(e.Name()))
		}
	}
}

func (m *Manager) source() (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.written != "" {
		if _, err := os.Stat(filepath.Join(m.written, "run.py")); err == nil {
			return m.written, nil
		}
	}
	h := sha256.New()
	var names []string
	err := fs.WalkDir(code, "py", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := code.ReadFile(p)
		h.Write([]byte(p))
		h.Write(b)
		names = append(names, p)
		return err
	})
	if err != nil {
		return "", err
	}
	name := "code-" + hex.EncodeToString(h.Sum(nil))[:12]
	to := m.at(name)
	if _, err := os.Stat(filepath.Join(to, done)); err != nil {
		for _, p := range names {
			b, _ := code.ReadFile(p)
			f := filepath.Join(to, filepath.FromSlash(strings.TrimPrefix(p, "py/")))
			if err := os.MkdirAll(filepath.Dir(f), 0o700); err != nil {
				return "", err
			}
			if err := os.WriteFile(f, b, 0o600); err != nil {
				return "", err
			}
		}
		if err := os.WriteFile(filepath.Join(to, done), nil, 0o600); err != nil {
			return "", err
		}
	}
	list, _ := os.ReadDir(m.dir)
	for _, e := range list {
		if strings.HasPrefix(e.Name(), "code-") && e.Name() != name {
			_ = os.RemoveAll(m.at(e.Name()))
		}
	}
	m.written = to
	return to, nil
}

func (m *Manager) interpreter() string {
	if runtime.GOOS == "windows" {
		return m.at(m.python.dir, "python", "python.exe")
	}
	return m.at(m.python.dir, "python", "bin", "python3.13")
}

func (m *Manager) Command(part, module string) (string, []string, bool) {
	if !m.Ready(part) {
		return "", nil, false
	}
	if b := m.parts[part]; b.program != "" {
		return m.at(b.dir, filepath.FromSlash(b.program)), nil, true
	}
	src, err := m.source()
	if err != nil {
		m.log.Warn("helper: write the program", "err", err)
		return "", nil, false
	}
	return m.interpreter(), []string{"-I", "-X", "utf8", filepath.Join(src, "run.py"), m.at(m.parts[part].dir, "site"), module}, true
}

func skip(name string) bool {
	if !strings.HasPrefix(name, "python/") {
		return false
	}
	if strings.HasPrefix(name, "python/share/") || strings.HasPrefix(name, "python/include/") {
		return true
	}
	for _, x := range strings.Split(path.Dir(name), "/") {
		switch x {
		case "idlelib", "ensurepip", "turtledemo", "tkinter", "site-packages", "tcl", "tcl9.0", "tk9.0", "tcl8.6", "tk8.6":
			return true
		}
	}
	return false
}

const (
	wait    = 2 * time.Hour
	tryTime = 2 * time.Minute
)

var errOld = errors.New("the program does not start on this computer; it needs Windows 10, macOS 14 or a Linux system with glibc 2.35, or newer")
