package translation

import (
	"net/http"

	"github.com/nodemode-ai/form.md/internal/helper"
	"github.com/nodemode-ai/form.md/internal/policy"
)

type Programs struct {
	Parts     []helper.Part `json:"parts"`
	Task      *helper.Task  `json:"task"`
	CanManage bool          `json:"can_manage"`
}

func (s *Service) useHelper() {
	if s.Helper == nil {
		return
	}
	s.Worker.Own = func() (string, []string, bool) { return s.Helper.Command(helper.Translate, workerModule) }
	s.Helper.Leave = func(part string) {
		if part == helper.Translate {
			s.Worker.Release()
		}
	}
}

func (s *Service) Programs(p *policy.Principal) *Programs {
	return &Programs{Parts: s.Helper.Parts(), Task: s.Helper.Task(), CanManage: p.IsAdmin() && p.IsSession()}
}

func (m module) mountPrograms(route func(string, handler), admin func(handler) handler) {
	s := m.Service
	if s.Helper == nil {
		return
	}
	route("GET /api/translation/programs", func(w http.ResponseWriter, _ *http.Request, p *policy.Principal) error {
		return ok(w, map[string]any{"programs": s.Programs(p)})
	})
	route("POST /api/translation/programs/{part}", admin(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		part := r.PathValue("part")
		if err := s.Helper.Install(part); err != nil {
			return err
		}
		if err := s.record(r.Context(), nil, p, "program_install", "", "", part); err != nil {
			return err
		}
		return ok(w, map[string]any{"programs": s.Programs(p)})
	}))
	route("DELETE /api/translation/programs/{part}", admin(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		part := r.PathValue("part")
		if err := s.Helper.Remove(part); err != nil {
			return err
		}
		if err := s.record(r.Context(), nil, p, "program_remove", "", "", part); err != nil {
			return err
		}
		return ok(w, map[string]any{"programs": s.Programs(p)})
	}))
}
