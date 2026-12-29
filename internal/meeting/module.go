package meeting

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/nodemode-ai/form.md/internal/app"
	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/policy"
	"github.com/nodemode-ai/form.md/internal/speech"
)

type module struct{ *Service }

func (s *Service) Module() app.Module { return module{s} }

func (module) ID() string { return "meeting" }

func view(w http.ResponseWriter, status int, v *View, err error) error {
	if err != nil {
		return err
	}
	httpx.JSON(w, status, v)
	return nil
}

func admin(p *policy.Principal) error {
	if !p.IsAdmin() || !p.IsSession() {
		return httpx.Fail(http.StatusForbidden, "forbidden", "only an owner or admin of this server can do that")
	}
	return nil
}

func speechStatus(w http.ResponseWriter, p *policy.Principal, code int, st *speech.Status) error {
	st.CanManage = admin(p) == nil
	httpx.JSON(w, code, struct {
		*speech.Status
		Prompt string `json:"prompt"`
	}{st, SummaryPrompt})
	return nil
}

func (m module) Mount(r *httpx.Router, _ *app.Deps) error {
	s := m.Service
	route := func(pattern string, h func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error) {
		r.HandleFunc(pattern, s.Auth.Require(h))
	}
	s.mountServices(r, route)
	route("GET /api/speech", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		st := s.Speech.Status()
		st.Sound = s.sounds(p)
		return speechStatus(w, p, http.StatusOK, st)
	})
	route("POST /api/speech/sound/{channel}", s.sound)
	route("POST /api/speech/models/{id}", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := admin(p); err != nil {
			return err
		}
		id := r.PathValue("id")
		for _, x := range s.Speech.Status().Models {
			if x.ID == id && x.Installed && s.Speech.Ready() {
				if err := s.Settings.Set(r.Context(), map[string]string{modelKey: id}); err != nil {
					return err
				}
				return speechStatus(w, p, http.StatusOK, s.Speech.Status())
			}
		}
		if err := s.Speech.Install(id); err != nil {
			return err
		}
		return speechStatus(w, p, http.StatusAccepted, s.Speech.Status())
	})
	route("DELETE /api/speech/models/{id}", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := admin(p); err != nil {
			return err
		}
		if err := s.Speech.Remove(r.PathValue("id")); err != nil {
			return err
		}
		return speechStatus(w, p, http.StatusOK, s.Speech.Status())
	})
	route("GET /api/meetings", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		q := r.URL.Query()
		v, err := s.Find(r.Context(), p, q.Get("page_id"), q.Get("block_id"))
		return view(w, http.StatusOK, v, err)
	})
	route("POST /api/meetings", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if !p.IsSession() {
			return httpx.Fail(http.StatusForbidden, "session_only", "only a person records a meeting")
		}
		var in CreateInput
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		v, err := s.Create(r.Context(), p, in)
		return view(w, http.StatusCreated, v, err)
	})
	route("GET /api/meetings/{id}", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		since, _ := strconv.ParseInt(r.URL.Query().Get("since"), 10, 64)
		v, err := s.View(r.Context(), p, r.PathValue("id"), since)
		return view(w, http.StatusOK, v, err)
	})
	route("PATCH /api/meetings/{id}", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in Change
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		v, err := s.Update(r.Context(), p, r.PathValue("id"), in)
		return view(w, http.StatusOK, v, err)
	})
	route("DELETE /api/meetings/{id}", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.Delete(r.Context(), p, r.PathValue("id")); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	})
	route("POST /api/meetings/{id}/audio", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if !p.IsSession() {
			return httpx.Fail(http.StatusForbidden, "session_only", "only a person records a meeting")
		}
		at, err := strconv.ParseInt(r.URL.Query().Get("at"), 10, 64)
		if err != nil {
			return bad("bad_meeting", "say where the sound begins")
		}
		pcm, err := speech.Samples(r.Body, maxPiece)
		if err != nil {
			return bad("bad_meeting", "send up to a minute of sound at a time")
		}
		end, err := s.Audio(r.Context(), p, r.PathValue("id"), r.URL.Query().Get("channel"), at, pcm)
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, map[string]int64{"end": end})
		return nil
	})
	route("POST /api/meetings/{id}/stop", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		v, err := s.End(r.Context(), p, r.PathValue("id"))
		return view(w, http.StatusOK, v, err)
	})
	route("POST /api/meetings/{id}/again", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in struct {
			People int `json:"people"`
		}
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		v, err := s.Again(r.Context(), p, r.PathValue("id"), in.People)
		return view(w, http.StatusOK, v, err)
	})
	route("POST /api/meetings/{id}/summary", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in SummaryInput
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		out, err := s.Summary(r.Context(), p, r.PathValue("id"), in)
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, out)
		return nil
	})
	route("PATCH /api/meetings/{id}/speakers/{speaker}", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in SpeakerChange
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		v, err := s.EditSpeaker(r.Context(), p, r.PathValue("id"), r.PathValue("speaker"), in)
		return view(w, http.StatusOK, v, err)
	})
	route("PATCH /api/meetings/{id}/lines/{line}", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in LineChange
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		v, err := s.EditLine(r.Context(), p, r.PathValue("id"), r.PathValue("line"), in)
		return view(w, http.StatusOK, v, err)
	})
	route("GET /api/meetings/{id}/access", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		list, err := s.Access(r.Context(), p, r.PathValue("id"))
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, map[string]any{"access": list})
		return nil
	})
	route("GET /api/meetings/{id}/transcript.vtt", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		v, err := s.View(r.Context(), p, r.PathValue("id"), 0)
		if err != nil {
			return err
		}
		w.Header().Set("Content-Type", "text/vtt; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Disposition", `attachment; filename="transcript.vtt"`)
		_, err = fmt.Fprint(w, VTT(v))
		return err
	})
	return nil
}

func (v *View) name(id string) string {
	for _, x := range v.Speakers {
		if x.ID == id {
			if x.Name != "" {
				return x.Name
			}
			return "Speaker " + strconv.Itoa(x.N)
		}
	}
	return "Speaker"
}

func clock(ms int64, long bool) string {
	sec := ms / 1000
	if long {
		return fmt.Sprintf("%02d:%02d:%02d.%03d", sec/3600, sec/60%60, sec%60, ms%1000)
	}
	if sec >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", sec/3600, sec/60%60, sec%60)
	}
	return fmt.Sprintf("%02d:%02d", sec/60, sec%60)
}

func VTT(v *View) string {
	var b strings.Builder
	b.WriteString("WEBVTT\n")
	safe := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	for _, l := range v.Lines {
		fmt.Fprintf(&b, "\n%s --> %s\n<v %s>%s</v>\n", clock(l.Start, true), clock(l.End, true), safe.Replace(v.name(l.Speaker)), safe.Replace(l.Text))
	}
	return b.String()
}

func Text(v *View, from int64) string {
	var b strings.Builder
	last := ""
	for _, l := range v.Lines {
		if l.End < from {
			continue
		}
		if who := v.name(l.Speaker); who != last {
			fmt.Fprintf(&b, "\n%s:\n", who)
			last = who
		}
		fmt.Fprintf(&b, "[%s] %s\n", clock(l.Start, false), l.Text)
	}
	return strings.TrimSpace(b.String())
}
