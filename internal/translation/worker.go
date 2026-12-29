package translation

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/nowindow"
)

const (
	WorkerEnv     = "FORMMD_TRANSLATE_WORKER"
	workerModule  = "formtranslate.worker"
	workerFolder  = "translate"
	maxLine       = 32 << 20
	maxStderr     = 4 << 10
	stopGrace     = 2 * time.Second
	idleStop      = 10 * time.Minute
	quickLimit    = 30 * time.Second
	translateTime = 5 * time.Minute
	installTime   = 2 * time.Hour
)

var (
	errNoWorker     = httpx.Fail(http.StatusConflict, "no_worker", "machine translation is not installed on this server; memory, terms, checks and files work without it")
	errWorkerFailed = httpx.Fail(http.StatusBadGateway, "worker_failed", "the translation program stopped before it answered")
	errWorkerTime   = httpx.Fail(http.StatusGatewayTimeout, "worker_timeout", "the translation program took too long and was stopped")
	errWorkerOutput = httpx.Fail(http.StatusBadGateway, "worker_output", "the translation program sent an answer that could not be read")
	errStopped      = httpx.Fail(http.StatusServiceUnavailable, "stopping", "the server is stopping")
	pythonName      = regexp.MustCompile(`^(?i)python[0-9.]*(\.exe)?$`)
	passedOn        = map[string]bool{
		"PATH": true, "HOME": true, "USER": true, "LANG": true, "LC_ALL": true, "TMPDIR": true, "TMP": true, "TEMP": true, "SYSTEMROOT": true, "WINDIR": true,
		"USERPROFILE": true, "LOCALAPPDATA": true, "APPDATA": true, "NUMBER_OF_PROCESSORS": true, "OMP_NUM_THREADS": true,
		"HTTP_PROXY": true, "HTTPS_PROXY": true, "ALL_PROXY": true, "NO_PROXY": true, "SSL_CERT_FILE": true, "SSL_CERT_DIR": true, "REQUESTS_CA_BUNDLE": true,
		"LD_LIBRARY_PATH": true, "DYLD_LIBRARY_PATH": true,
	}
)

type tail struct {
	mu  sync.Mutex
	buf []byte
}

func (t *tail) Write(b []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.buf = append(t.buf, b...)
	if n := len(t.buf) - maxStderr; n > 0 {
		t.buf = append([]byte(nil), t.buf[n:]...)
	}
	return len(b), nil
}

func (t *tail) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return strings.TrimSpace(strings.ToValidUTF8(string(t.buf), ""))
}

type reply struct {
	ID     int64           `json:"id"`
	Event  string          `json:"event"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Message string `json:"message"`
	} `json:"error"`
	raw json.RawMessage
}

type process struct {
	cmd   *exec.Cmd
	in    io.WriteCloser
	out   io.Closer
	lines chan reply
	bad   chan error
	quit  chan struct{}
	done  chan struct{}
	err   *tail
	once  sync.Once
}

type Worker struct {
	Own func() (path string, args []string, ok bool)

	given string
	data  string
	log   *slog.Logger

	turn chan struct{}
	mu   sync.Mutex
	proc *process
	next int64
	off  bool
	last string
	idle *time.Timer

	ending sync.Mutex
}

func NewWorker(given, dataDir string, log *slog.Logger) *Worker {
	return &Worker{given: strings.TrimSpace(given), data: filepath.Join(dataDir, workerFolder), log: log, turn: make(chan struct{}, 1)}
}

func program(path string) bool {
	st, err := os.Stat(path)
	if err != nil || st.IsDir() {
		return false
	}
	return runtime.GOOS == "windows" || st.Mode()&0o111 != 0
}

func inside(dir string) string {
	names := []string{"formtranslate-worker", filepath.Join("formtranslate-worker", "formtranslate-worker"), filepath.Join("bin", "formtranslate-worker"), filepath.Join("venv", "bin", "python3"), filepath.Join("venv", "bin", "python")}
	if runtime.GOOS == "windows" {
		names = []string{"formtranslate-worker.exe", filepath.Join("formtranslate-worker", "formtranslate-worker.exe"), filepath.Join("bin", "formtranslate-worker.exe"), filepath.Join("venv", "Scripts", "python.exe")}
	}
	for _, n := range names {
		if p := filepath.Join(dir, n); program(p) {
			return p
		}
	}
	return ""
}

func (w *Worker) find() string {
	if w.given != "" {
		if st, err := os.Stat(w.given); err == nil && st.IsDir() {
			return inside(w.given)
		}
		switch strings.ToLower(filepath.Ext(w.given)) {
		case ".bat", ".cmd":
			return ""
		}
		if abs, err := filepath.Abs(w.given); err == nil && program(abs) {
			return abs
		}
		return ""
	}
	if p := inside(w.data); p != "" || w.Own == nil {
		return p
	}
	p, _, _ := w.Own()
	return p
}

func (w *Worker) argv(path string) []string {
	args := []string{"--data", w.data}
	if w.Own != nil {
		if p, own, ok := w.Own(); ok && p == path {
			return append(own, args...)
		}
	}
	if pythonName.MatchString(filepath.Base(path)) {
		args = append([]string{"-m", workerModule}, args...)
	}
	return args
}

func childEnv() []string {
	out := []string{"PYTHONUTF8=1", "PYTHONUNBUFFERED=1"}
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		if passedOn[strings.ToUpper(k)] {
			out = append(out, kv)
		}
	}
	return out
}

func (w *Worker) start(path string) (*process, error) {
	if err := os.MkdirAll(w.data, 0o700); err != nil {
		return nil, err
	}
	cmd := nowindow.Command(path, w.argv(path)...)
	cmd.Dir = w.data
	cmd.Env = childEnv()
	cmd.WaitDelay = stopGrace
	p := &process{cmd: cmd, lines: make(chan reply, 64), bad: make(chan error, 1), quit: make(chan struct{}), done: make(chan struct{}), err: &tail{}}
	cmd.Stderr = p.err
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	p.in, p.out = in, out
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	go func() {
		defer close(p.done)
		p.read(out)
		_ = cmd.Wait()
	}()
	return p, nil
}

func (p *process) read(out io.Reader) {
	defer close(p.lines)
	r := bufio.NewReaderSize(out, 64<<10)
	var line []byte
	for {
		part, err := r.ReadSlice('\n')
		line = append(line, part...)
		if len(line) > maxLine {
			p.bad <- errWorkerOutput
			p.kill()
			_, _ = io.Copy(io.Discard, out)
			return
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		if text := strings.TrimSpace(string(line)); text != "" {
			var m reply
			if json.Unmarshal([]byte(text), &m) == nil {
				m.raw = json.RawMessage(text)
				select {
				case p.lines <- m:
				case <-p.quit:
				}
			}
		}
		line = line[:0]
		if err != nil {
			return
		}
	}
}

func (p *process) kill() {
	p.once.Do(func() { close(p.quit) })
	_ = p.in.Close()
	if p.cmd.Process != nil {
		_ = p.cmd.Process.Kill()
	}
	_ = p.out.Close()
}

func (p *process) leave() {
	p.once.Do(func() { close(p.quit) })
	_ = p.in.Close()
	select {
	case <-p.done:
	case <-time.After(stopGrace):
		p.kill()
		<-p.done
	}
}

func (p *process) alive() bool {
	select {
	case <-p.done:
		return false
	default:
		return true
	}
}

func (w *Worker) current(path string) (*process, int64, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.off {
		return nil, 0, errStopped
	}
	if w.idle != nil {
		w.idle.Stop()
	}
	if w.proc == nil || !w.proc.alive() {
		p, err := w.start(path)
		if err != nil {
			w.last = err.Error()
			w.log.Warn("translation: worker start", "err", err)
			return nil, 0, errWorkerFailed
		}
		w.proc = p
	}
	w.next++
	return w.proc, w.next, nil
}

func (w *Worker) drop(p *process, why string) {
	p.kill()
	<-p.done
	w.mu.Lock()
	if w.proc == p {
		w.proc = nil
	}
	if msg := p.err.String(); msg != "" {
		why += ": " + msg
	}
	w.last = why
	w.mu.Unlock()
	w.log.Warn("translation: worker ended", "why", why)
}

func (w *Worker) rest() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.off || w.proc == nil {
		return
	}
	if w.idle != nil {
		w.idle.Stop()
	}
	w.idle = time.AfterFunc(idleStop, func() {
		select {
		case w.turn <- struct{}{}:
			defer func() { <-w.turn }()
		default:
			return
		}
		w.mu.Lock()
		p := w.proc
		w.proc = nil
		w.mu.Unlock()
		if p != nil {
			p.leave()
		}
	})
}

func (w *Worker) Call(ctx context.Context, method string, params, out any, limit time.Duration, progress func(json.RawMessage)) error {
	path := w.find()
	if path == "" {
		return errNoWorker
	}
	select {
	case w.turn <- struct{}{}:
		defer func() { <-w.turn }()
	case <-ctx.Done():
		return ctx.Err()
	}
	defer w.rest()
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	var err error
	for range 2 {
		var again bool
		if again, err = w.ask(ctx, path, method, params, out, progress); !again {
			return err
		}
	}
	return err
}

func (w *Worker) ask(ctx context.Context, path, method string, params, out any, progress func(json.RawMessage)) (again bool, err error) {
	p, id, err := w.current(path)
	if err != nil {
		return errors.Is(err, error(errWorkerFailed)), err
	}
	if params == nil {
		params = map[string]any{}
	}
	msg, err := json.Marshal(map[string]any{"id": id, "method": method, "params": params})
	if err != nil {
		return false, err
	}
	go func() { _, _ = p.in.Write(append(msg, '\n')) }()
	for {
		select {
		case <-ctx.Done():
			w.drop(p, method+" was stopped: "+ctx.Err().Error())
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return false, errWorkerTime
			}
			return false, ctx.Err()
		case m, open := <-p.lines:
			if !open {
				select {
				case err := <-p.bad:
					w.drop(p, "too much output")
					return false, err
				default:
				}
				w.drop(p, "it ended during "+method)
				w.mu.Lock()
				off := w.off
				w.mu.Unlock()
				if off {
					return false, errStopped
				}
				return true, errWorkerFailed
			}
			if m.Event != "" {
				if progress != nil {
					progress(m.raw)
				}
				continue
			}
			if m.ID != id {
				continue
			}
			if m.Error != nil {
				text := strings.TrimSpace(m.Error.Message)
				if utf8.RuneCountInString(text) > 500 {
					text = string([]rune(text)[:500])
				}
				return false, httpx.Fail(http.StatusUnprocessableEntity, "worker_error", text)
			}
			if out != nil {
				if json.Unmarshal(m.Result, out) != nil {
					return false, errWorkerOutput
				}
			}
			w.mu.Lock()
			w.last = ""
			w.mu.Unlock()
			return false, nil
		}
	}
}

func (w *Worker) Last() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.last
}

func (w *Worker) Release() {
	w.mu.Lock()
	p := w.proc
	w.proc = nil
	w.mu.Unlock()
	if p != nil {
		p.leave()
	}
}

func (w *Worker) Stop() {
	w.ending.Lock()
	defer w.ending.Unlock()
	w.mu.Lock()
	w.off = true
	p := w.proc
	w.proc = nil
	if w.idle != nil {
		w.idle.Stop()
	}
	w.mu.Unlock()
	if p != nil {
		p.leave()
	}
}
