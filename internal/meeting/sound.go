package meeting

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/policy"
	"github.com/nodemode-ai/form.md/internal/soundin"
)

const longestSound = 4 * time.Hour

func (s *Service) sounds(p *policy.Principal) map[string]bool {
	if !s.Desktop || !p.IsSession() {
		return map[string]bool{}
	}
	return soundin.Available()
}

func (s *Service) sound(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	kind := r.PathValue("channel")
	if !p.IsSession() {
		return httpx.ErrSessionOnly
	}
	if !p.CanWrite() {
		return httpx.ErrReadOnly
	}
	if !s.sounds(p)[kind] {
		return httpx.Fail(http.StatusConflict, "no_sound", "the sound of this computer cannot be recorded here")
	}
	ctx, cancel := context.WithTimeout(r.Context(), longestSound)
	defer cancel()
	stop := context.AfterFunc(s.ctx, cancel)
	defer stop()
	out := http.NewResponseController(w)
	begun := false
	err := soundin.Listen(ctx, kind, func(b []byte) error {
		if !begun {
			begun = true
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(http.StatusOK)
		}
		if _, err := w.Write(b); err != nil {
			return err
		}
		return out.Flush()
	})
	if ctx.Err() == nil && err != nil {
		s.Log.Warn("meeting: sound of this computer", "channel", kind, "err", err)
	}
	if begun || errors.Is(err, context.Canceled) {
		return nil
	}
	return httpx.Fail(http.StatusConflict, "no_sound", err.Error())
}
