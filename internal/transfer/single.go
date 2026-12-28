package transfer

import (
	"context"
	"net/http"
	"strings"
	"sync"

	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/policy"
)

func (s *Service) ImportFile(ctx context.Context, p *policy.Principal, workspaceID, parentID, name string, data []byte) (ids, warnings []string, err error) {
	ws, err := s.target(ctx, p, workspaceID, parentID)
	if err != nil {
		return nil, nil, err
	}
	b := &Bundle{}
	switch strings.ToLower(extOf(name)) {
	case ".docx":
		importDOCX(name, data, b)
	case ".md", ".markdown":
		importMarkdownFile(name, data, b)
	default:
		return nil, nil, httpx.Fail(http.StatusBadRequest, "bad_format", "this kind of file is not read here")
	}
	if len(b.Roots) == 0 {
		msg := "nothing in the file could be imported"
		if len(b.warnings) > 0 {
			msg = b.warnings[0]
		}
		return nil, b.warnings, httpx.Fail(http.StatusBadRequest, "bad_file", msg)
	}
	job := &Job{mu: &sync.Mutex{}, UserID: p.UserID, WorkspaceID: ws, ParentID: parentID, Name: name, RootIDs: []string{}}
	err = s.materialise(ctx, p, job, b)
	return job.RootIDs, b.warnings, err
}
