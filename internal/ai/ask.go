package ai

import (
	"context"
	"strings"

	"github.com/nodemode-ai/form.md/internal/policy"
)

func (s *Service) Ask(ctx context.Context, p *policy.Principal, workspaceID, ref, system, prompt string) (string, string, error) {
	if err := s.allowed(ctx, p, workspaceID); err != nil {
		return "", "", err
	}
	_, pid, model, err := s.resolve(ctx, ref, false)
	if err != nil {
		return "", "", err
	}
	name := model
	if list, err := s.Choices(ctx); err == nil {
		for _, c := range list {
			if c.Ref == pid+":"+model {
				name = c.Provider + ", " + model
			}
		}
	}
	var b strings.Builder
	res, err := s.Exec(ctx, p, workspaceID, "meeting", pid+":"+model, Request{System: system, Messages: []Message{Text("user", prompt)}, MaxTokens: 8192}, func(part string) error {
		b.WriteString(part)
		return nil
	})
	if err != nil {
		return "", name, err
	}
	if b.Len() == 0 && res != nil {
		return res.Text, name, nil
	}
	return b.String(), name, nil
}
