package helper

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/nowindow"
)

const convertTime = 4 * time.Minute

var passedOn = []string{"PATH", "LANG", "LC_ALL", "TMPDIR", "TMP", "TEMP", "SYSTEMROOT", "WINDIR", "NUMBER_OF_PROCESSORS"}

var ErrMissing = httpx.Fail(http.StatusConflict, "convert_missing", "file conversion is not installed on this server; an owner or admin installs it in Settings, Translation")

func (m *Manager) Convert(ctx context.Context, name string, data []byte, format, lang string) ([]byte, []string, error) {
	path, args, ok := m.Command(Convert, "formmd_convert")
	if !ok {
		return nil, nil, ErrMissing
	}
	select {
	case m.turn <- struct{}{}:
		defer func() { <-m.turn }()
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	}
	ctx, cancel := context.WithTimeout(ctx, convertTime)
	defer cancel()
	dir, err := os.MkdirTemp(m.dir, "work-")
	if err != nil {
		return nil, nil, err
	}
	defer os.RemoveAll(dir)
	in, out := filepath.Join(dir, "in"), filepath.Join(dir, "out")
	if err := os.WriteFile(in, data, 0o600); err != nil {
		return nil, nil, err
	}
	cmd := nowindow.CommandContext(ctx, path, append(args, in, name, out, format, lang)...)
	cmd.Dir = dir
	cmd.WaitDelay = 2 * time.Second
	cmd.Env = []string{"HOME=" + dir, "USERPROFILE=" + dir, "FORMTXT_DATA_DIR=" + dir, "FORMTXT_FONTS_DIR=" + m.at(m.parts[Convert].dir, "fonts")}
	for _, k := range passedOn {
		if v, ok := os.LookupEnv(k); ok {
			cmd.Env = append(cmd.Env, k+"="+v)
		}
	}
	var said, wrong bytes.Buffer
	cmd.Stdout, cmd.Stderr = &said, &wrong
	err = cmd.Run()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return nil, nil, httpx.Fail(http.StatusGatewayTimeout, "convert_time", "converting this file took too long and was stopped")
	}
	if ctx.Err() != nil {
		return nil, nil, ctx.Err()
	}
	var res struct {
		OK    bool     `json:"ok"`
		Error string   `json:"error"`
		Notes []string `json:"notes"`
	}
	if err != nil || json.Unmarshal(said.Bytes(), &res) != nil {
		last := strings.TrimSpace(wrong.String())
		if i := strings.LastIndexByte(last, '\n'); i >= 0 {
			last = last[i+1:]
		}
		m.log.Warn("helper: convert", "to", format, "err", err, "last", last)
		return nil, nil, httpx.Fail(http.StatusUnprocessableEntity, "convert_failed", "this file could not be converted")
	}
	if !res.OK {
		return nil, nil, httpx.Fail(http.StatusUnprocessableEntity, "convert_failed", res.Error)
	}
	made, err := os.ReadFile(out)
	return made, res.Notes, err
}
