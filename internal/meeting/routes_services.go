package meeting

import (
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/policy"
)

type mounter func(pattern string, h func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error)

const callback = "/api/meeting-services/callback"

func (s *Service) mountServices(r *httpx.Router, route mounter) {
	person := func(h func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error) func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		return func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
			if !p.IsSession() {
				return httpx.Fail(http.StatusForbidden, "session_only", "this needs a signed-in browser session")
			}
			return h(w, r, p)
		}
	}
	all := func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		list, err := s.Services(r.Context(), p)
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, map[string]any{"services": list, "can_manage": admin(p) == nil, "return_address": s.Auth.BaseURL(r) + callback})
		return nil
	}
	route("GET /api/meeting-services", person(all))
	route("PUT /api/meeting-services/{service}", person(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := admin(p); err != nil {
			return err
		}
		id := r.PathValue("service")
		if services[id] == nil {
			return errGone
		}
		var in struct {
			ID     string `json:"client_id"`
			Secret string `json:"client_secret"`
		}
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		set := map[string]string{"meeting." + id + ".client_id": strings.TrimSpace(in.ID)}
		if in.Secret != "" || in.ID == "" {
			set["meeting."+id+".client_secret"] = strings.TrimSpace(in.Secret)
		}
		if err := s.Settings.Set(r.Context(), set); err != nil {
			return err
		}
		return all(w, r, p)
	}))
	route("POST /api/meeting-services/{service}/connect", person(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		to, err := s.Begin(p, r.PathValue("service"), s.Auth.BaseURL(r)+callback)
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, map[string]string{"url": to})
		return nil
	}))
	r.HandleFunc("GET "+callback, s.Auth.Public(func(w http.ResponseWriter, r *http.Request) error {
		p := policy.From(r.Context())
		if !p.IsSession() && !s.Desktop {
			closePage(w, http.StatusUnauthorized, "Sign in to form.md in this browser, then connect again.")
			return nil
		}
		q := r.URL.Query()
		if q.Get("code") == "" {
			closePage(w, http.StatusBadRequest, "The connection was not allowed. You can close this window.")
			return nil
		}
		name, err := s.Finish(r.Context(), p, q.Get("state"), q.Get("code"))
		if err != nil {
			text := "The connection did not work. Start again in form.md."
			if e := (*httpx.APIError)(nil); errors.As(err, &e) {
				text = e.Message
			}
			closePage(w, http.StatusBadRequest, text)
			return nil
		}
		closePage(w, http.StatusOK, name+" is connected. You can close this window.")
		return nil
	}))
	route("DELETE /api/meeting-services/{service}/link", person(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.Unlink(r.Context(), p, r.PathValue("service")); err != nil {
			return err
		}
		return all(w, r, p)
	}))
	route("GET /api/meeting-services/{service}/recent", person(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		list, err := s.Recent(r.Context(), p, r.PathValue("service"))
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, map[string]any{"meetings": list})
		return nil
	}))
	route("POST /api/meetings/official", person(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in struct {
			ID      string `json:"id"`
			PageID  string `json:"page_id"`
			BlockID string `json:"block_id"`
			Service string `json:"service"`
			Ref     string `json:"ref"`
			Name    string `json:"name"`
			File    string `json:"file"`
			Started int64  `json:"started"`
		}
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		if in.ID != "" {
			if _, err := s.open(r.Context(), p, in.ID, true); err != nil {
				return err
			}
		} else if _, err := s.Pages.CanWrite(r.Context(), p, in.PageID); err != nil {
			return err
		}
		var list []Official
		from := clip(in.Name, 120)
		if in.Service != "" {
			var err error
			if list, err = s.Official(r.Context(), p, in.Service, in.Ref); err != nil {
				return err
			}
			from = services[in.Service].Name
		} else {
			raw, err := io.ReadAll(io.LimitReader(base64.NewDecoder(base64.StdEncoding, strings.NewReader(in.File)), 32<<20))
			if err != nil {
				return bad("bad_file", "the file could not be read")
			}
			if list = ParseTranscript(raw); len(list) == 0 {
				return bad("no_transcript", "that file does not hold a transcript form.md can read")
			}
		}
		if in.ID == "" {
			source := in.Service
			if source == "" {
				source = "file"
			}
			id, err := s.Empty(r.Context(), p, in.PageID, in.BlockID, source, in.Started)
			if err != nil {
				return err
			}
			in.ID = id
		}
		v, err := s.Apply(r.Context(), p, in.ID, list, from)
		return view(w, http.StatusOK, v, err)
	}))
}
