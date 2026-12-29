package cite

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/nodemode-ai/form.md/internal/httpx"
)

const (
	hostID      = "formmd"
	hostName    = "form.md"
	defaultPort = 8330
	maxAnswer   = 32 << 20
)

var (
	errAway      = httpx.Fail(http.StatusConflict, "cite_elsewhere", "FormCite answers only on the computer it runs on, and this form.md server is on another one")
	errOff       = httpx.Fail(http.StatusServiceUnavailable, "cite_not_running", "FormCite is not running on this computer")
	errUnpaired  = httpx.Fail(http.StatusConflict, "cite_not_paired", "form.md is not connected to FormCite yet")
	errReadOnly  = httpx.Fail(http.StatusForbidden, "cite_read_only", "FormCite lets form.md read your library, not add to it")
	errBadAnswer = httpx.Fail(http.StatusBadGateway, "cite_failed", "FormCite sent an answer form.md could not read")
)

type answer struct {
	status int
	body   []byte
}

func (a answer) detail() string {
	var v struct {
		Detail any `json:"detail"`
	}
	if json.Unmarshal(a.body, &v) == nil {
		if s, ok := v.Detail.(string); ok && s != "" {
			if len(s) > 400 {
				s = s[:400]
			}
			return s
		}
	}
	return "FormCite answered " + strconv.Itoa(a.status)
}

var client = &http.Client{
	Transport: &http.Transport{
		Proxy:               nil,
		DialContext:         (&net.Dialer{Timeout: 2 * time.Second}).DialContext,
		MaxIdleConnsPerHost: 4,
		IdleConnTimeout:     30 * time.Second,
	},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	Timeout:       60 * time.Second,
}

func address() string {
	port := defaultPort
	if n, err := strconv.Atoi(os.Getenv("FORMCITE_ENGINE_PORT")); err == nil && n > 0 && n < 65536 {
		port = n
	}
	dir := os.Getenv("FORMCITE_DATA_DIR")
	if home, err := os.UserHomeDir(); err == nil {
		if rest, ok := strings.CutPrefix(filepath.ToSlash(dir), "~/"); ok {
			dir = filepath.Join(home, rest)
		} else if dir == "~" {
			dir = home
		} else if dir == "" {
			dir = filepath.Join(home, "FormCite")
		}
	}
	if raw, err := os.ReadFile(filepath.Join(dir, "engine.json")); err == nil {
		var v struct {
			Port int `json:"port"`
		}
		if json.Unmarshal(raw, &v) == nil && v.Port > 0 && v.Port < 65536 {
			port = v.Port
		}
	}
	return "http://127.0.0.1:" + strconv.Itoa(port) + "/api/cite/v1"
}

func send(ctx context.Context, method, path string, headers map[string]string, body any) (answer, error) {
	var rd io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return answer{}, err
		}
		rd = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, address()+path, rd)
	if err != nil {
		return answer{}, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := client.Do(req)
	if err != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			return answer{}, ctx.Err()
		}
		return answer{}, errOff
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxAnswer))
	if err != nil {
		return answer{}, errBadAnswer
	}
	return answer{status: res.StatusCode, body: raw}, nil
}

func query(kv ...string) string {
	v := url.Values{}
	for i := 0; i+1 < len(kv); i += 2 {
		v.Set(kv[i], kv[i+1])
	}
	return "?" + v.Encode()
}
