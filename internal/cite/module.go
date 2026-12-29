package cite

import (
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/nodemode-ai/form.md/internal/app"
	"github.com/nodemode-ai/form.md/internal/claudecode"
	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/policy"
)

func near(r *http.Request) bool {
	if !claudecode.Direct(r) {
		return false
	}
	for _, name := range []string{"Origin", "Referer"} {
		raw := r.Header.Get(name)
		if raw == "" {
			continue
		}
		u, err := url.Parse(raw)
		if err != nil {
			return false
		}
		if ip := net.ParseIP(u.Hostname()); !strings.EqualFold(u.Hostname(), "localhost") && (ip == nil || !ip.IsLoopback()) {
			return false
		}
	}
	return true
}

func (s *Service) Module() app.Module { return module{s} }

type module struct{ s *Service }

func (module) ID() string { return "cite" }

func (m module) Mount(r *httpx.Router, _ *app.Deps) error {
	s := m.s
	route := func(pattern string, h func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error) {
		r.HandleFunc(pattern, s.auth.RequireSession(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
			if !near(r) {
				return errAway
			}
			return h(w, r, p)
		}))
	}
	r.HandleFunc("GET /api/cite/status", s.auth.RequireSession(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if !near(r) {
			httpx.JSON(w, http.StatusOK, &Status{})
			return nil
		}
		st, err := s.Status(r.Context(), p.UserID)
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, st)
		return nil
	}))
	route("POST /api/cite/pair", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.Pair(r.Context(), p.UserID); err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "pending"})
		return nil
	})
	route("POST /api/cite/pair/collect", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		st, err := s.Poll(r.Context(), p.UserID)
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, map[string]string{"status": st})
		return nil
	})
	route("DELETE /api/cite/pair", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.Forget(r.Context(), p.UserID); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	})
	route("GET /api/cite/search", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		list, total, err := s.Search(r.Context(), p.UserID, r.URL.Query().Get("q"))
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, map[string]any{"items": list, "total": total})
		return nil
	})
	route("GET /api/cite/passages", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		out, err := s.Passages(r.Context(), p.UserID, r.URL.Query().Get("q"))
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, out)
		return nil
	})
	route("GET /api/cite/items/{id}/text", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		q := r.URL.Query()
		from, _ := strconv.Atoi(q.Get("from"))
		out, err := s.Text(r.Context(), p.UserID, r.PathValue("id"), q.Get("attachment"), from)
		if err != nil {
			return err
		}
		httpx.JSONZ(w, r, http.StatusOK, out)
		return nil
	})
	route("GET /api/cite/styles", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		st, err := s.Styles(r.Context(), p.UserID)
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, st)
		return nil
	})
	route("POST /api/cite/document", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in DocumentInput
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		out, err := s.Document(r.Context(), p.UserID, in)
		if err != nil {
			return err
		}
		httpx.JSONZ(w, r, http.StatusOK, out)
		return nil
	})
	route("POST /api/cite/library", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in struct {
			Items []map[string]any `json:"items"`
		}
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		n, err := s.AddToLibrary(r.Context(), p.UserID, in.Items)
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, map[string]int{"added": n})
		return nil
	})
	return nil
}
