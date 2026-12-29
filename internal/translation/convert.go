package translation

import (
	"context"
	"path"
	"slices"
	"strings"

	"github.com/nodemode-ai/form.md/internal/helper"
	"github.com/nodemode-ai/form.md/internal/policy"
	"github.com/nodemode-ai/form.md/internal/translation/carrier"
)

const pdfMime = "application/pdf"

var (
	delivers   = append(slices.Clone(carrier.Writes), "pdf")
	convertsIn = []string{"ftxt", "docx", "dotx", "docm", "odt", "ott", "rtf", "html", "htm", "xhtml"}
)

func extension(name string) string {
	return strings.TrimPrefix(strings.ToLower(path.Ext(name)), ".")
}

func (s *Service) converts() bool { return s.Helper != nil && s.Helper.Ready(helper.Convert) }

func (s *Service) convert(ctx context.Context, name string, data []byte, format, lang string) ([]byte, []string, error) {
	if s.Helper == nil {
		return nil, nil, helper.ErrMissing
	}
	return s.Helper.Convert(ctx, name, data, format, lang)
}

func wanted(format, kept, origin string, converts bool) string {
	if format != "" {
		return format
	}
	if converts {
		switch origin {
		case "pdf":
			return "pdf"
		case "doc":
			return "docx"
		case "dot":
			return "dotx"
		}
	}
	if kept != "" {
		return kept
	}
	return "ftxt"
}

func (s *Service) reshape(ctx context.Context, d *Delivery, name, lang string) error {
	data, notes, err := s.convert(ctx, name, d.data, d.Format, lang)
	if err != nil {
		return err
	}
	d.data = data
	d.Notes = append(d.Notes, notes...)
	return nil
}

func (s *Service) asPDF(ctx context.Context, p *policy.Principal, t *Target, d *Delivery, name string, data []byte, blocks []string) error {
	d.Format = "ftxt"
	err := s.asNew(ctx, p, t, d, name, data, blocks)
	d.Format = "pdf"
	if err != nil {
		return err
	}
	return s.reshape(ctx, d, "translation.ftxt", t.Lang)
}
