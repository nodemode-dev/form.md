package cloudsync

import (
	"errors"
	"net/http"

	"github.com/nodemode-ai/form.md/internal/app"
	"github.com/nodemode-ai/form.md/internal/audit"
	"github.com/nodemode-ai/form.md/internal/auth"
	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/policy"
)

type Module struct {
	Engine *Engine
	Auth   *auth.Service
	Audit  *audit.Log
}

func (Module) ID() string { return "cloudsync" }

type enableIn struct {
	Folder      string `json:"folder"`
	Passphrase  string `json:"passphrase"`
	DeviceName  string `json:"device_name"`
	IntervalMin int    `json:"interval_min"`
	Choice      string `json:"choice"`
}

type resolveIn struct {
	Keep string `json:"keep"`
}

func (m Module) owner(fn func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error) http.HandlerFunc {
	return m.Auth.RequireOwner(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if !p.IsSession() {
			return httpx.Fail(http.StatusForbidden, "session_only", "cloud sync is set up from a signed-in browser or with form-md sync")
		}
		return fn(w, r, p)
	})
}

func (m Module) record(r *http.Request, p *policy.Principal, action, detail string) {
	if m.Audit != nil {
		_ = m.Audit.Record(r.Context(), nil, p, audit.Entry{Action: action, Detail: detail})
	}
}

func fail(err error) error {
	switch {
	case errors.Is(err, ErrChoose):
		return httpx.Fail(http.StatusConflict, "sync_choose", err.Error())
	case errors.Is(err, ErrPassphrase):
		return httpx.Fail(http.StatusForbidden, "sync_passphrase", err.Error())
	case errors.Is(err, ErrOff):
		return httpx.Fail(http.StatusConflict, "sync_off", err.Error())
	}
	return httpx.Fail(http.StatusBadRequest, "sync_failed", err.Error())
}

func (m Module) Mount(r *httpx.Router, d *app.Deps) error {
	r.HandleFunc("GET /api/admin/sync", m.owner(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		httpx.JSON(w, http.StatusOK, m.Engine.Status(r.Context()))
		return nil
	}))
	r.HandleFunc("POST /api/admin/sync", m.owner(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in enableIn
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		st, err := m.Engine.Enable(r.Context(), in.Folder, in.Passphrase, in.Choice, in.DeviceName, in.IntervalMin)
		if err != nil {
			if errors.Is(err, ErrChoose) {
				heads, _ := readHeads(mustFolder(in.Folder))
				if top := latest(heads); top != nil {
					return httpx.Fail(http.StatusConflict, "sync_choose", err.Error()).With("cloud", markOf(top))
				}
			}
			return fail(err)
		}
		m.record(r, p, "instance.cloud_sync_on", st.Folder)
		httpx.JSON(w, http.StatusOK, st)
		return nil
	}))
	r.HandleFunc("POST /api/admin/sync/now", m.owner(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		st, err := m.Engine.Now(r.Context())
		if err != nil {
			return fail(err)
		}
		httpx.JSON(w, http.StatusOK, st)
		return nil
	}))
	r.HandleFunc("POST /api/admin/sync/resolve", m.owner(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in resolveIn
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		st, err := m.Engine.Resolve(r.Context(), in.Keep)
		if err != nil {
			return fail(err)
		}
		m.record(r, p, "instance.cloud_sync_resolve", in.Keep)
		httpx.JSON(w, http.StatusOK, st)
		return nil
	}))
	r.HandleFunc("DELETE /api/admin/sync", m.owner(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := m.Engine.Disable(); err != nil {
			return err
		}
		m.record(r, p, "instance.cloud_sync_off", "")
		httpx.JSON(w, http.StatusOK, m.Engine.Status(r.Context()))
		return nil
	}))
	return nil
}

func mustFolder(f string) string {
	c, err := clean(f)
	if err != nil {
		return f
	}
	return c
}
