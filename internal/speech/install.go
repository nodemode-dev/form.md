package speech

import (
	"archive/tar"
	"compress/bzip2"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/nodemode-ai/form.md/internal/httpx"
)

type Task struct {
	State string `json:"state"`
	Model string `json:"model"`
	Done  int64  `json:"done"`
	Total int64  `json:"total"`
	Error string `json:"error,omitempty"`
}

type Status struct {
	Supported bool    `json:"supported"`
	Ready     bool    `json:"ready"`
	CanManage bool    `json:"can_manage"`
	Models    []Model `json:"models"`
	Task      *Task   `json:"task,omitempty"`

	Sound map[string]bool `json:"sound,omitempty"`
}

func (e *Engine) has(names ...string) bool {
	for _, n := range names {
		if st, err := os.Stat(filepath.Join(e.dir, n)); err != nil || st.IsDir() || st.Size() == 0 {
			return false
		}
	}
	return true
}

func (e *Engine) base() bool {
	return e.has("vad.onnx", "turns.onnx", "voices.onnx", e.exe("sherpa-onnx-offline"), e.exe("sherpa-onnx-vad-with-offline-asr"), e.exe("sherpa-onnx-offline-speaker-diarization"), e.exe("sherpa-onnx-offline-language-identification"))
}

func (e *Engine) installed(id string) bool {
	return e.has(id+"-encoder.onnx", id+"-decoder.onnx", id+"-tokens.txt")
}

func (e *Engine) model() string {
	if want := e.chosen(); want != "" && e.installed(want) {
		return want
	}
	for _, m := range models {
		if e.installed(m.ID) {
			return m.ID
		}
	}
	return ""
}

func (e *Engine) Ready() bool { return e.base() && e.model() != "" }

func (e *Engine) Status() *Status {
	_, ok := here()
	out := &Status{Supported: ok, Ready: e.Ready()}
	now := e.model()
	for _, m := range models {
		m.Installed = e.installed(m.ID)
		m.Chosen = m.ID == now
		out.Models = append(out.Models, m)
	}
	e.mu.Lock()
	if e.task != nil {
		t := *e.task
		out.Task = &t
	}
	e.mu.Unlock()
	return out
}

func find(id string) *Model {
	for i := range models {
		if models[i].ID == id {
			return &models[i]
		}
	}
	return nil
}

func (e *Engine) Install(id string) error {
	prog, ok := here()
	if !ok {
		return httpx.Fail(http.StatusConflict, "speech_unsupported", "there is no speech program for this kind of computer")
	}
	m := find(id)
	if m == nil {
		return httpx.Fail(http.StatusNotFound, "not_found", "there is no such speech model")
	}
	var list []asset
	if !e.base() {
		list = append(append(list, prog), shared...)
	}
	if !e.installed(id) {
		list = append(list, m.asset)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.task != nil && e.task.State == "running" {
		return httpx.Fail(http.StatusConflict, "busy", "a speech model is being installed")
	}
	t := &Task{State: "running", Model: id}
	for _, a := range list {
		t.Total += a.Size
	}
	e.task = t
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		err := e.fetchAll(e.ctx, list, t)
		if err == nil && e.OnInstalled != nil {
			e.OnInstalled(id)
		}
		e.mu.Lock()
		defer e.mu.Unlock()
		if err != nil {
			t.State, t.Error = "failed", err.Error()
			e.log.Warn("speech: install", "model", id, "err", err)
			return
		}
		t.State = "done"
	}()
	return nil
}

func (e *Engine) Remove(id string) error {
	if find(id) == nil {
		return httpx.Fail(http.StatusNotFound, "not_found", "there is no such speech model")
	}
	e.turn <- struct{}{}
	defer func() { <-e.turn }()
	for _, n := range []string{"-encoder.onnx", "-decoder.onnx", "-tokens.txt"} {
		if err := os.Remove(filepath.Join(e.dir, id+n)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

type counted struct {
	r io.Reader
	e *Engine
	t *Task
}

func (c counted) Read(b []byte) (int, error) {
	n, err := c.r.Read(b)
	c.e.mu.Lock()
	c.t.Done += int64(n)
	c.e.mu.Unlock()
	return n, err
}

func (e *Engine) fetchAll(ctx context.Context, list []asset, t *Task) error {
	if err := os.MkdirAll(filepath.Join(e.dir, "tmp"), 0o700); err != nil {
		return err
	}
	for _, a := range list {
		if err := e.fetch(ctx, a, t); err != nil {
			return err
		}
	}
	return nil
}

func (e *Engine) fetch(ctx context.Context, a asset, t *Task) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Hour)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, e.source+a.Path, nil)
	if err != nil {
		return err
	}
	resp, err := e.client.Do(req)
	if err != nil {
		return errors.New("the download did not work; check that this computer can reach github.com")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("the download answered %d", resp.StatusCode)
	}
	tmp, err := os.CreateTemp(filepath.Join(e.dir, "tmp"), "get-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	sum := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, sum), io.LimitReader(counted{resp.Body, e, t}, a.Size+1))
	if err != nil {
		return errors.New("the download stopped before it was complete")
	}
	if n != a.Size || hex.EncodeToString(sum.Sum(nil)) != a.SHA256 {
		return errors.New("the download is not the file form.md knows, so it was thrown away")
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		return err
	}
	if !strings.HasSuffix(a.Path, ".tar.bz2") {
		return e.put(tmp, a.Keep[""], 0o600)
	}
	got := 0
	tr := tar.NewReader(bzip2.NewReader(tmp))
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return errors.New("the download could not be unpacked")
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		name, mode := e.wanted(a, h.Name)
		if name == "" {
			continue
		}
		if err := e.put(tr, name, mode); err != nil {
			return err
		}
		got++
	}
	if got == 0 {
		return errors.New("the download did not hold what was expected")
	}
	return nil
}

var tools = map[string]bool{"sherpa-onnx-offline": true, "sherpa-onnx-vad-with-offline-asr": true, "sherpa-onnx-offline-speaker-diarization": true, "sherpa-onnx-offline-language-identification": true}

func (e *Engine) wanted(a asset, full string) (string, os.FileMode) {
	name := path.Base(full)
	if a.Keep != nil {
		return a.Keep[name], 0o600
	}
	switch path.Base(path.Dir(full)) {
	case "bin":
		if tools[strings.TrimSuffix(name, ".exe")] || strings.HasSuffix(name, ".dll") {
			return "bin/" + name, 0o700
		}
	case "lib":
		if strings.HasPrefix(name, "libonnxruntime") || strings.HasPrefix(name, "libsherpa-onnx-c-api") {
			return "lib/" + name, 0o700
		}
	}
	return "", 0
}

func (e *Engine) put(r io.Reader, name string, mode os.FileMode) error {
	to := filepath.Join(e.dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(to+".part", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, io.LimitReader(r, 2<<30))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(to + ".part")
		return errors.New("there is not enough room for the speech files")
	}
	return os.Rename(to+".part", to)
}
