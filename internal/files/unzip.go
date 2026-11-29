package files

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/policy"
)

const (
	maxZipImages  = 500
	zipTotalTimes = 4
	maxSkipListed = 200
	maxSkipName   = 200
)

const (
	reasonNotImage   = "not a PNG, JPEG, GIF or WebP image"
	reasonHiddenDir  = "inside a folder the archive marks as hidden"
	reasonHiddenFile = "a hidden file"
	reasonNestedZip  = "a zip inside the zip"
	reasonUnreadable = "could not be read from the zip"
)

type skippedEntry struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

type skipList struct {
	items []skippedEntry
	extra int
}

func (l *skipList) add(name, reason string) {
	if len(l.items) >= maxSkipListed {
		l.extra++
		return
	}
	if utf8.RuneCountInString(name) > maxSkipName {
		name = string([]rune(name)[:maxSkipName])
	}
	l.items = append(l.items, skippedEntry{Name: name, Reason: reason})
}

func (l *skipList) list() []skippedEntry {
	out := append([]skippedEntry{}, l.items...)
	if l.extra > 0 {
		out = append(out, skippedEntry{Name: fmt.Sprintf("%d more entries", l.extra), Reason: "skipped for the reasons above"})
	}
	return out
}

func (s *Service) Unzip(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	limit := int64(s.settings.Int("files.max_upload_mb")) << 20
	r.Body = http.MaxBytesReader(w, r.Body, limit+(1<<20))
	mr, err := r.MultipartReader()
	if err != nil {
		return httpx.Fail(http.StatusBadRequest, "bad_upload", "send the file as multipart form data")
	}
	fields := map[string]string{}
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			return httpx.Fail(http.StatusBadRequest, "bad_upload", "the file part is missing")
		}
		if err != nil {
			return uploadError(err, limit)
		}
		if part.FormName() != "file" {
			b, _ := io.ReadAll(io.LimitReader(part, 200))
			fields[part.FormName()] = strings.TrimSpace(string(b))
			continue
		}
		files, skipped, err := s.unzip(r.Context(), p, part, fields, limit)
		part.Close()
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusCreated, map[string]any{"files": files, "skipped": skipped})
		return nil
	}
}

func (s *Service) unzip(ctx context.Context, p *policy.Principal, part io.Reader, fields map[string]string, limit int64) ([]*File, []skippedEntry, error) {
	if purpose := fields["purpose"]; purpose != "" && purpose != "attachment" {
		return nil, nil, httpx.Fail(http.StatusBadRequest, "bad_purpose", "images from a zip are stored as attachments")
	}
	if _, err := s.authorize(ctx, p, "attachment", fields["workspace_id"], fields["page_id"]); err != nil {
		return nil, nil, err
	}
	tmp, err := os.CreateTemp(s.dir, ".unzip-*")
	if err != nil {
		return nil, nil, err
	}
	name := tmp.Name()
	defer func() {
		tmp.Close()
		os.Remove(name)
	}()
	enc := s.st.Key.Writer(tmp)
	n, err := io.Copy(enc, io.LimitReader(part, limit+1))
	if cerr := enc.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return nil, nil, uploadError(err, limit)
	}
	if n > limit {
		return nil, nil, uploadError(&http.MaxBytesError{Limit: limit}, limit)
	}
	if err := tmp.Close(); err != nil {
		return nil, nil, err
	}
	fh, err := s.st.Key.Open(name)
	if err != nil {
		return nil, nil, err
	}
	defer fh.Close()
	zr, err := zip.NewReader(fh, fh.Size())
	if err != nil {
		return nil, nil, httpx.Fail(http.StatusBadRequest, "not_a_zip", "the file is not a zip archive")
	}
	files := []*File{}
	skipped := &skipList{}
	total := int64(0)
	totalCap := limit * zipTotalTimes
	for _, e := range zr.File {
		entry := strings.ReplaceAll(e.Name, "\\", "/")
		if e.FileInfo().IsDir() || strings.HasSuffix(entry, "/") {
			continue
		}
		base := path.Base(entry)
		declared := int64(e.UncompressedSize64)
		if e.UncompressedSize64 > uint64(totalCap) {
			declared = totalCap + 1
		}
		switch {
		case hasSegment(entry, "__MACOSX"):
			skipped.add(entry, reasonHiddenDir)
		case strings.HasPrefix(base, "."):
			skipped.add(entry, reasonHiddenFile)
		case strings.EqualFold(path.Ext(base), ".zip"):
			skipped.add(entry, reasonNestedZip)
		case len(files) >= maxZipImages:
			skipped.add(entry, fmt.Sprintf("past the %d images stored from one zip", maxZipImages))
		case declared > limit:
			skipped.add(entry, fmt.Sprintf("larger than %d MB", limit>>20))
		case totalCap-total <= 0 || declared > totalCap-total:
			skipped.add(entry, totalReason(totalCap))
		default:
			f, reason, err := s.unzipEntry(ctx, p, e, fields, cleanName(base), limit, totalCap-total)
			if err != nil {
				return nil, nil, err
			}
			if f == nil {
				skipped.add(entry, reason)
				continue
			}
			total += f.Size
			files = append(files, f)
		}
	}
	if len(files) == 0 {
		return nil, nil, httpx.Fail(http.StatusBadRequest, "no_images", "the zip holds no PNG, JPEG, GIF or WebP image").With("skipped", skipped.list())
	}
	return files, skipped.list(), nil
}

func (s *Service) unzipEntry(ctx context.Context, p *policy.Principal, e *zip.File, fields map[string]string, name string, limit, room int64) (*File, string, error) {
	rc, err := e.Open()
	if err != nil {
		return nil, reasonUnreadable, nil
	}
	defer rc.Close()
	head := make([]byte, 512)
	n, err := io.ReadFull(rc, head)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, reasonUnreadable, nil
	}
	head = head[:n]
	if _, ok := imageTypes[sniff(head, "")]; !ok {
		return nil, reasonNotImage, nil
	}
	eff := min(limit, room)
	f, err := s.store(ctx, p, io.MultiReader(bytes.NewReader(head), rc), map[string]string{
		"purpose":      "attachment",
		"workspace_id": fields["workspace_id"],
		"page_id":      fields["page_id"],
		"name":         name,
	}, eff)
	if err != nil {
		var ae *httpx.APIError
		if errors.As(err, &ae) {
			switch ae.Code {
			case "too_large":
				if eff < limit {
					return nil, totalReason(limit * zipTotalTimes), nil
				}
				return nil, fmt.Sprintf("larger than %d MB", limit>>20), nil
			case "bad_upload":
				return nil, reasonUnreadable, nil
			}
		}
		return nil, "", err
	}
	return f, "", nil
}

func totalReason(totalCap int64) string {
	return fmt.Sprintf("past the %d MB stored from one zip", totalCap>>20)
}

func hasSegment(p, seg string) bool {
	for _, s := range strings.Split(p, "/") {
		if s == seg {
			return true
		}
	}
	return false
}
