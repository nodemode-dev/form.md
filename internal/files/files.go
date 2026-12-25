package files

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/nodemode-ai/form.md/internal/app"
	"github.com/nodemode-ai/form.md/internal/audit"
	"github.com/nodemode-ai/form.md/internal/auth"
	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/ids"
	"github.com/nodemode-ai/form.md/internal/page"
	"github.com/nodemode-ai/form.md/internal/policy"
	"github.com/nodemode-ai/form.md/internal/settings"
	"github.com/nodemode-ai/form.md/internal/store"
)

var imageTypes = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

var fontTypes = map[string]string{
	"font/woff2": ".woff2",
	"font/woff":  ".woff",
	"font/ttf":   ".ttf",
	"font/otf":   ".otf",
}

var inlineTypes = map[string]bool{
	"image/png": true, "image/jpeg": true, "image/gif": true, "image/webp": true, "image/svg+xml": true,
	"application/pdf": true, "audio/mpeg": true, "audio/ogg": true, "audio/wav": true, "video/mp4": true, "video/webm": true,
	"text/plain; charset=utf-8": true,
}

type File struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	PageID      string `json:"page_id"`
	OwnerID     string `json:"owner_id"`
	Purpose     string `json:"purpose"`
	Name        string `json:"name"`
	Mime        string `json:"mime"`
	Size        int64  `json:"size"`
	CreatedAt   int64  `json:"created_at"`
	URL         string `json:"url"`
	Ref         string `json:"ref"`
	W           int    `json:"w,omitempty"`
	H           int    `json:"h,omitempty"`
	Ext         string `json:"-"`
	ext         string
}

type Service struct {
	st       *store.Store
	gate     *policy.Gate
	pages    *page.Service
	settings *settings.Service
	audit    *audit.Log
	log      *slog.Logger
	dir      string
	fetch    *http.Client
}

func (s *Service) UseFetcher(c *http.Client) {
	s.fetch = c
}

func New(st *store.Store, gate *policy.Gate, pages *page.Service, set *settings.Service, al *audit.Log, log *slog.Logger, dataDir string) (*Service, error) {
	dir := filepath.Join(dataDir, "files")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &Service{st: st, gate: gate, pages: pages, settings: set, audit: al, log: log, dir: dir}, nil
}

func (s *Service) path(id, ext string) string {
	return filepath.Join(s.dir, id+ext)
}

func cleanName(raw string) string {
	name := filepath.Base(strings.ReplaceAll(raw, "\\", "/"))
	name = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f || r == '"' {
			return -1
		}
		return r
	}, name)
	if name == "." || name == "/" || name == "" {
		name = "file"
	}
	if utf8.RuneCountInString(name) > 200 {
		name = string([]rune(name)[:200])
	}
	return name
}

func cleanExt(name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	var b strings.Builder
	for _, r := range ext {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '.' {
			b.WriteRune(r)
		}
	}
	e := b.String()
	if len(e) < 2 || len(e) > 12 {
		return ""
	}
	return e
}

func sniff(head []byte, ext string) string {
	t := http.DetectContentType(head)
	if ext == ".svg" && (bytes.Contains(head, []byte("<svg")) || strings.HasPrefix(t, "text/xml")) {
		return "image/svg+xml"
	}
	if t == "application/octet-stream" {
		if guess := mime.TypeByExtension(ext); guess != "" {
			return guess
		}
	}
	return t
}

type target struct {
	workspaceID string
	pageID      string
}

func (s *Service) authorize(ctx context.Context, p *policy.Principal, purpose, workspaceID, pageID string) (target, error) {
	switch purpose {
	case "avatar":
		if !p.IsSession() {
			return target{}, httpx.ErrSessionOnly
		}
		return target{}, nil
	case "workspace", "font":
		a, err := s.gate.Workspace(ctx, p, workspaceID)
		if err != nil {
			return target{}, err
		}
		if !a.IsAdmin() {
			return target{}, httpx.ErrForbidden
		}
		return target{workspaceID: workspaceID}, nil
	case "attachment", "cover", "icon":
		if pageID != "" {
			ws, err := s.pages.CanWrite(ctx, p, pageID)
			if err != nil {
				return target{}, err
			}
			return target{workspaceID: ws, pageID: pageID}, nil
		}
		a, err := s.gate.Workspace(ctx, p, workspaceID)
		if err != nil {
			return target{}, err
		}
		if !a.CanWrite() {
			return target{}, httpx.ErrForbidden
		}
		return target{workspaceID: workspaceID}, nil
	}
	return target{}, httpx.Fail(http.StatusBadRequest, "bad_purpose", "purpose is attachment, cover, icon, avatar, workspace or font")
}

func (s *Service) Upload(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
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
		if fields["name"] == "" {
			fields["name"] = part.FileName()
		}
		f, err := s.store(r.Context(), p, part, fields, limit)
		part.Close()
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusCreated, map[string]any{"file": f})
		return nil
	}
}

func uploadError(err error, limit int64) error {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return httpx.Fail(http.StatusRequestEntityTooLarge, "too_large", fmt.Sprintf("files can be up to %d MB", limit>>20)).With("limit_mb", limit>>20)
	}
	return httpx.Fail(http.StatusBadRequest, "bad_upload", "the upload could not be read")
}

func (s *Service) store(ctx context.Context, p *policy.Principal, part io.Reader, fields map[string]string, limit int64) (*File, error) {
	purpose := fields["purpose"]
	if purpose == "" {
		purpose = "attachment"
	}
	t, err := s.authorize(ctx, p, purpose, fields["workspace_id"], fields["page_id"])
	if err != nil {
		return nil, err
	}
	name := cleanName(fields["name"])
	ext := cleanExt(name)
	tmp, err := os.CreateTemp(s.dir, ".upload-*")
	if err != nil {
		return nil, err
	}
	keep := false
	defer func() {
		tmp.Close()
		if !keep {
			os.Remove(tmp.Name())
		}
	}()
	h := sha256.New()
	head := &headBuf{}
	enc := s.st.Key.Writer(tmp)
	n, err := io.Copy(io.MultiWriter(enc, h, head), io.LimitReader(part, limit+1))
	if err != nil {
		return nil, uploadError(err, limit)
	}
	if n > limit {
		return nil, uploadError(&http.MaxBytesError{Limit: limit}, limit)
	}
	if n == 0 {
		return nil, httpx.Fail(http.StatusBadRequest, "empty_file", "the file is empty")
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	ctype := sniff(head.b, ext)
	if purpose == "font" {
		e, ok := fontTypes[ctype]
		if !ok {
			return nil, httpx.Fail(http.StatusBadRequest, "not_a_font", "use a WOFF2, WOFF, TTF or OTF font file")
		}
		ext = e
		purpose = "workspace"
	} else if purpose != "attachment" {
		if e, ok := imageTypes[ctype]; ok {
			ext = e
		} else if ctype == "image/svg+xml" && (purpose == "icon" || purpose == "workspace") {
			ext = ".svg"
		} else {
			return nil, httpx.Fail(http.StatusBadRequest, "not_an_image", "use a PNG, JPEG, GIF or WebP image")
		}
	}
	id := ids.New()
	if err := tmp.Sync(); err != nil {
		return nil, err
	}
	if err := tmp.Close(); err != nil {
		return nil, err
	}
	if err := os.Rename(tmp.Name(), s.path(id, ext)); err != nil {
		return nil, err
	}
	keep = true
	now := store.NowMS()
	sum := hex.EncodeToString(h.Sum(nil))
	err = s.st.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO files (id, workspace_id, page_id, owner_id, purpose, name, ext, mime, size, sha256, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, id, nullable(t.workspaceID), nullable(t.pageID), p.UserID, purpose, name, ext, ctype, n, sum, now); err != nil {
			return err
		}
		return s.audit.Record(ctx, tx, p, audit.Entry{Action: "file.upload", WorkspaceID: t.workspaceID, PageID: t.pageID, Detail: name})
	})
	if err != nil {
		os.Remove(s.path(id, ext))
		return nil, err
	}
	return &File{ID: id, WorkspaceID: t.workspaceID, PageID: t.pageID, OwnerID: p.UserID, Purpose: purpose, Name: name, Mime: ctype, Size: n, CreatedAt: now, URL: "/files/" + id, Ref: "f:" + id, ext: ext}, nil
}

func (s *Service) StoreBytes(ctx context.Context, p *policy.Principal, workspaceID, pageID, name string, r io.Reader) (*File, error) {
	limit := int64(s.settings.Int("files.max_upload_mb")) << 20
	return s.store(ctx, p, r, map[string]string{"purpose": "attachment", "workspace_id": workspaceID, "page_id": pageID, "name": name}, limit)
}

func (s *Service) Open(ctx context.Context, p *policy.Principal, id string) (*File, io.ReadCloser, error) {
	f, err := s.lookup(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	if err := s.canRead(ctx, p, f); err != nil {
		return nil, nil, err
	}
	fh, err := s.st.Key.Open(s.path(f.ID, f.ext))
	if err != nil {
		return nil, nil, err
	}
	f.Ext = f.ext
	return f, fh, nil
}

func (s *Service) PDFBytes(ctx context.Context, id string, max int64) ([]byte, bool) {
	f, err := s.lookup(ctx, id)
	if err != nil || f.Mime != "application/pdf" || f.Size > max {
		return nil, false
	}
	fh, err := s.st.Key.Open(s.path(f.ID, f.ext))
	if err != nil {
		return nil, false
	}
	defer fh.Close()
	data, err := io.ReadAll(io.LimitReader(fh, max+1))
	if err != nil || int64(len(data)) > max {
		return nil, false
	}
	return data, true
}

type headBuf struct {
	b []byte
}

func (h *headBuf) Write(p []byte) (int, error) {
	if room := 512 - len(h.b); room > 0 {
		h.b = append(h.b, p[:min(room, len(p))]...)
	}
	return len(p), nil
}

func nullable(v string) any {
	if v == "" {
		return nil
	}
	return v
}

func (s *Service) lookup(ctx context.Context, id string) (*File, error) {
	var f File
	var ws, pg, owner sql.NullString
	err := s.st.R.QueryRowContext(ctx, `SELECT id, workspace_id, page_id, owner_id, purpose, name, ext, mime, size, created_at FROM files WHERE id = ?`, id).
		Scan(&f.ID, &ws, &pg, &owner, &f.Purpose, &f.Name, &f.ext, &f.Mime, &f.Size, &f.CreatedAt)
	if err != nil {
		return nil, store.NoRows(err)
	}
	f.WorkspaceID, f.PageID, f.OwnerID = ws.String, pg.String, owner.String
	f.URL, f.Ref = "/files/"+f.ID, "f:"+f.ID
	return &f, nil
}

func (s *Service) canRead(ctx context.Context, p *policy.Principal, f *File) error {
	if f.Purpose == "avatar" {
		return nil
	}
	if f.PageID != "" {
		return s.pages.CanRead(ctx, p, f.PageID)
	}
	if f.WorkspaceID == "" {
		return policy.ErrHidden
	}
	if f.Purpose == "workspace" {
		return s.pages.Reach(ctx, p, f.WorkspaceID)
	}
	if _, err := s.gate.Workspace(ctx, p, f.WorkspaceID); err != nil {
		return err
	}
	return s.shownTo(ctx, p, f)
}

// MayOpen reports whether p can open the file a cover, icon or preview image names.
func (s *Service) MayOpen(ctx context.Context, p *policy.Principal, ref string) bool {
	id, ok := strings.CutPrefix(ref, "f:")
	if !ok {
		return false
	}
	f, err := s.lookup(ctx, id)
	return err == nil && s.canRead(ctx, p, f) == nil
}

// shownTo guards a file that belongs to no page, also because its page was deleted for good:
// the person who uploaded it may read it, and so may anyone who can open a page that shows it.
func (s *Service) shownTo(ctx context.Context, p *policy.Principal, f *File) error {
	if f.OwnerID != "" && f.OwnerID == p.UserID {
		return nil
	}
	rows, err := s.st.R.QueryContext(ctx, `SELECT page_id FROM doc_refs WHERE kind = 'file' AND target = ?
		UNION SELECT id FROM pages WHERE workspace_id = ? AND (cover = ? OR icon = ?)`, f.ID, f.WorkspaceID, f.Ref, f.Ref)
	if err != nil {
		return err
	}
	var shown []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		shown = append(shown, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, id := range shown {
		if s.pages.CanRead(ctx, p, id) == nil {
			return nil
		}
	}
	return policy.ErrHidden
}

func (s *Service) Serve(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
	f, err := s.lookup(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	if err := s.canRead(r.Context(), p, f); err != nil {
		return err
	}
	return s.send(w, r, f, "private, max-age=31536000, immutable")
}

func (s *Service) ServePublic(w http.ResponseWriter, r *http.Request, id string, allow func(f *File) bool) error {
	f, err := s.lookup(r.Context(), id)
	if err != nil {
		return err
	}
	if f.Purpose == "avatar" || !allow(f) {
		return httpx.ErrNotFound
	}
	return s.send(w, r, f, "public, max-age=300")
}

func (s *Service) send(w http.ResponseWriter, r *http.Request, f *File, cache string) error {
	fh, err := s.st.Key.Open(s.path(f.ID, f.ext))
	if errors.Is(err, os.ErrNotExist) {
		return httpx.ErrNotFound
	}
	if err != nil {
		return err
	}
	defer fh.Close()
	hdr := w.Header()
	hdr.Set("Content-Type", f.Mime)
	hdr.Set("Content-Security-Policy", "default-src 'none'; img-src 'self' data:; style-src 'unsafe-inline'; sandbox")
	hdr.Set("Cache-Control", cache)
	hdr.Set("ETag", `"`+f.ID+`"`)
	disposition := "attachment"
	if inlineTypes[f.Mime] {
		disposition = "inline"
	}
	hdr.Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": f.Name}))
	http.ServeContent(w, r, "", time.UnixMilli(f.CreatedAt), fh)
	return nil
}

func (s *Service) List(ctx context.Context, p *policy.Principal, workspaceID string) ([]File, error) {
	if _, err := s.gate.Workspace(ctx, p, workspaceID); err != nil {
		return nil, err
	}
	rows, err := s.st.R.QueryContext(ctx, `SELECT id, COALESCE(page_id, ''), COALESCE(owner_id, ''), purpose, name, mime, size, created_at
		FROM files WHERE workspace_id = ? ORDER BY created_at DESC LIMIT 1000`, workspaceID)
	if err != nil {
		return nil, err
	}
	var all []File
	for rows.Next() {
		f := File{WorkspaceID: workspaceID}
		if err := rows.Scan(&f.ID, &f.PageID, &f.OwnerID, &f.Purpose, &f.Name, &f.Mime, &f.Size, &f.CreatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		f.URL, f.Ref = "/files/"+f.ID, "f:"+f.ID
		all = append(all, f)
	}
	rows.Close()
	out := []File{}
	for _, f := range all {
		if s.canRead(ctx, p, &f) == nil {
			out = append(out, f)
		}
	}
	return out, nil
}

func (s *Service) Owned(ctx context.Context, ref, ownerID, purpose string) bool {
	id, ok := strings.CutPrefix(ref, "f:")
	if !ok {
		return false
	}
	var n int
	if err := s.st.R.QueryRowContext(ctx, "SELECT COUNT(*) FROM files WHERE id = ? AND owner_id = ? AND purpose = ?", id, ownerID, purpose).Scan(&n); err != nil {
		return false
	}
	return n > 0
}

func (s *Service) FontInWorkspace(ctx context.Context, ref, workspaceID string) bool {
	id, ok := strings.CutPrefix(ref, "f:")
	if !ok {
		return false
	}
	var n int
	if err := s.st.R.QueryRowContext(ctx, "SELECT COUNT(*) FROM files WHERE id = ? AND workspace_id = ? AND purpose = 'workspace' AND mime LIKE 'font/%'", id, workspaceID).Scan(&n); err != nil {
		return false
	}
	return n > 0
}

func (s *Service) InWorkspace(ctx context.Context, ref, workspaceID, purpose string) bool {
	id, ok := strings.CutPrefix(ref, "f:")
	if !ok {
		return false
	}
	var n int
	if err := s.st.R.QueryRowContext(ctx, "SELECT COUNT(*) FROM files WHERE id = ? AND workspace_id = ? AND purpose = ?", id, workspaceID, purpose).Scan(&n); err != nil {
		return false
	}
	return n > 0
}

var idInside = regexp.MustCompile(`[a-z2-7]{26}`)

var fileColumns = []struct {
	table, key string
	cols       []string
}{
	{"pages", "id", []string{"icon", "cover", "thumb", "style"}},
	{"doc_state", "page_id", []string{"snapshot", "markdown"}},
	{"collection_rows", "page_id", []string{"vals", "response"}},
}

// CopyFor gives copied pages their own copies of the files that belong to the pages they were made from.
// A file of any other page keeps its id, so that a copy never opens a file to more people.
func (s *Service) CopyFor(ctx context.Context, tx *sql.Tx, mapping map[string]string) error {
	type source struct{ ext, page string }
	own := map[string]source{}
	for from, to := range mapping {
		rows, err := tx.QueryContext(ctx, "SELECT id, ext FROM files WHERE page_id = ? AND purpose IN ('attachment', 'cover', 'icon')", from)
		if err != nil {
			return err
		}
		for rows.Next() {
			var id, ext string
			if err := rows.Scan(&id, &ext); err != nil {
				rows.Close()
				return err
			}
			own[id] = source{ext, to}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
	}
	if len(own) == 0 {
		return nil
	}
	made := map[string]string{}
	var failed error
	for _, to := range mapping {
		used := map[string]string{}
		// Ids all have one length, so the stored document stays valid.
		swap := func(m []byte) []byte {
			id := string(m)
			f, ok := own[id]
			if !ok || failed != nil {
				return m
			}
			if _, done := made[id]; !done {
				nid, err := s.copyStored(id, f.ext)
				if err != nil {
					s.log.Warn("files: copy for a duplicated page", "file", id, "err", err)
				} else if _, failed = tx.ExecContext(ctx, `INSERT INTO files (id, workspace_id, page_id, owner_id, purpose, name, ext, mime, size, sha256, created_at)
					SELECT ?, f.workspace_id, p.id, p.owner_id, f.purpose, f.name, f.ext, f.mime, f.size, f.sha256, ? FROM files f, pages p WHERE f.id = ? AND p.id = ?`, nid, store.NowMS(), id, f.page); failed != nil {
					return m
				}
				made[id] = nid
			}
			if made[id] == "" {
				return m
			}
			used[id] = made[id]
			return []byte(made[id])
		}
		for _, c := range fileColumns {
			for _, col := range c.cols {
				var old []byte
				err := tx.QueryRowContext(ctx, "SELECT "+col+" FROM "+c.table+" WHERE "+c.key+" = ?", to).Scan(&old)
				if errors.Is(err, sql.ErrNoRows) {
					break
				}
				if err != nil {
					return err
				}
				next := idInside.ReplaceAllFunc(old, swap)
				if failed != nil {
					return failed
				}
				if bytes.Equal(old, next) {
					continue
				}
				var v any = string(next)
				if col == "snapshot" {
					v = next
				}
				if _, err := tx.ExecContext(ctx, "UPDATE "+c.table+" SET "+col+" = ? WHERE "+c.key+" = ?", v, to); err != nil {
					return err
				}
			}
		}
		for old, nid := range used {
			if _, err := tx.ExecContext(ctx, "UPDATE OR IGNORE doc_refs SET target = ? WHERE page_id = ? AND kind = 'file' AND target = ?", nid, to, old); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) copyStored(id, ext string) (string, error) {
	nid := ids.New()
	from, to := s.path(id, ext), s.path(nid, ext)
	// The sweep removes files that have no record yet if they look old.
	now := time.Now()
	if err := os.Chtimes(from, now, now); err != nil {
		return "", err
	}
	if os.Link(from, to) == nil {
		return nid, nil
	}
	in, err := os.Open(from)
	if err != nil {
		return "", err
	}
	defer in.Close()
	tmp, err := os.CreateTemp(s.dir, ".upload-*")
	if err != nil {
		return "", err
	}
	_, err = io.Copy(tmp, in)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), to)
	}
	if err != nil {
		os.Remove(tmp.Name())
		return "", err
	}
	return nid, nil
}

func (s *Service) Sweep(ctx context.Context) {
	day := store.NowMS() - int64(24*time.Hour/time.Millisecond)
	_, err := s.st.W.ExecContext(ctx, `DELETE FROM files WHERE created_at < ? AND (
			(purpose IN ('attachment', 'cover', 'icon') AND page_id IS NULL AND workspace_id IS NOT NULL
				AND NOT EXISTS (SELECT 1 FROM pages WHERE cover = 'f:' || files.id OR icon = 'f:' || files.id)
				AND NOT EXISTS (SELECT 1 FROM doc_refs WHERE kind = 'file' AND target = files.id))
			OR (purpose = 'avatar' AND NOT EXISTS (SELECT 1 FROM users WHERE avatar = 'f:' || files.id))
			OR (purpose = 'workspace' AND NOT EXISTS (SELECT 1 FROM workspaces WHERE image = 'f:' || files.id OR icon = 'f:' || files.id)
				AND NOT EXISTS (SELECT 1 FROM workspaces, json_each(CASE WHEN json_valid(workspaces.fonts) THEN workspaces.fonts ELSE '[]' END) AS f
					WHERE json_extract(f.value, '$.file') = 'f:' || files.id)))`, day)
	if err != nil {
		s.log.Warn("files: sweep rows", "err", err)
		return
	}
	known := map[string]bool{}
	rows, err := s.st.R.QueryContext(ctx, "SELECT id || ext FROM files")
	if err != nil {
		s.log.Warn("files: sweep list", "err", err)
		return
	}
	for rows.Next() {
		var name string
		if rows.Scan(&name) == nil {
			known[name] = true
		}
	}
	rows.Close()
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return
	}
	cutoff := time.Now().Add(-time.Hour)
	for _, e := range entries {
		info, err := e.Info()
		if err != nil || e.IsDir() || known[e.Name()] || info.ModTime().After(cutoff) {
			continue
		}
		if err := os.Remove(filepath.Join(s.dir, e.Name())); err != nil {
			s.log.Warn("files: sweep remove", "err", err)
		}
	}
}

type module struct {
	s    *Service
	auth *auth.Service
}

func (s *Service) Module(a *auth.Service) app.Module { return module{s, a} }

func (module) ID() string { return "files" }

func (m module) Mount(r *httpx.Router, _ *app.Deps) error {
	s, a := m.s, m.auth
	r.HandleFunc("POST /api/files", a.Require(s.Upload))
	r.HandleFunc("POST /api/files/unzip", a.Require(s.Unzip))
	r.HandleFunc("POST /api/files/import", a.Require(s.importHandler))
	r.HandleFunc("GET /files/{id}", a.Require(s.Serve))
	r.HandleFunc("GET /api/workspaces/{id}/files", a.Require(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		list, err := s.List(r.Context(), p, r.PathValue("id"))
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusOK, map[string]any{"files": list})
		return nil
	}))
	return nil
}
