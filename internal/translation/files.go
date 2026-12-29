package translation

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"regexp"
	"strings"

	"github.com/nodemode-ai/form.md/internal/doc"
	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/page"
	"github.com/nodemode-ai/form.md/internal/policy"
	"github.com/nodemode-ai/form.md/internal/store"
	"github.com/nodemode-ai/form.md/internal/translation/carrier"
	"github.com/nodemode-ai/form.md/internal/translation/tm"
)

const maxImport = 64 << 20

func fileErr(err error) error {
	var f *tm.FileError
	var big *http.MaxBytesError
	switch {
	case errors.As(err, &big), errors.Is(err, tm.ErrTooLarge):
		return httpx.Fail(http.StatusRequestEntityTooLarge, "too_large", tm.ErrTooLarge.Error())
	case errors.As(err, &f):
		return bad("bad_file", f.Error())
	case errors.Is(err, tm.ErrFormat), errors.Is(err, tm.ErrLanguage), errors.Is(err, tm.ErrTooLong):
		return bad("bad_file", err.Error())
	}
	return err
}

type ImportInput struct {
	WorkspaceID string
	ParentID    string
	Name        string
	Data        []byte
	Job         CreateInput
}

func (s *Service) Import(ctx context.Context, p *policy.Principal, in ImportInput) (*Job, []string, error) {
	if !p.CanWrite() {
		return nil, nil, httpx.ErrReadOnly
	}
	if in.ParentID != "" {
		m, err := s.Pages.Writable(ctx, p, in.ParentID)
		if err != nil {
			return nil, nil, err
		}
		if m.Kind != "doc" {
			return nil, nil, bad("bad_parent", "import into a page, not a database")
		}
		in.WorkspaceID = m.WorkspaceID
	} else if err := s.workspace(ctx, p, in.WorkspaceID, true); err != nil {
		return nil, nil, err
	}
	in.Name = path.Base(strings.ReplaceAll(in.Name, "\\", "/"))
	job := in.Job
	job.kind = KindImport
	var made, warnings []string
	var keep func(jobID string) error
	switch ext := strings.ToLower(path.Ext(in.Name)); ext {
	case ".md", ".markdown":
		if _, _, err := languages(job.Src, job.Targets); err != nil {
			return nil, nil, err
		}
		job.format = "markdown"
		var err error
		if made, warnings, err = s.Deps.Import(ctx, p, in.WorkspaceID, in.ParentID, in.Name, in.Data); err != nil {
			s.discard(context.WithoutCancel(ctx), p, made)
			return nil, warnings, err
		}
	case ".xlf", ".xliff":
		job.format = "xliff"
		x, err := tm.ReadXLIFF(bytes.NewReader(in.Data))
		if err != nil {
			return nil, nil, fileErr(err)
		}
		if job.Src == "" {
			job.Src = x.Src
		}
		if x.Tgt != "" && len(job.Targets) == 0 {
			job.Targets = []string{x.Tgt}
		}
		if _, _, err := languages(job.Src, job.Targets); err != nil {
			return nil, nil, err
		}
		if len(x.Segments) == 0 {
			return nil, nil, bad("bad_file", "the file has no text to translate")
		}
		id, seeds, err := s.pageOf(ctx, p, in, x)
		if id != "" {
			made = []string{id}
		}
		if err != nil {
			s.discard(context.WithoutCancel(ctx), p, made)
			return nil, nil, err
		}
		job.seeds, job.seedLang = map[string]map[string]seed{id: seeds}, x.Tgt
	default:
		old := ext == ".doc" || ext == ".dot" || ext == ".pdf"
		if !old && !carrier.Reads(in.Name) {
			return nil, nil, bad("bad_format", "a translation starts from a FormTxt, Word, PDF, OpenDocument, RTF, HTML, EPUB, Markdown, text or XLIFF file")
		}
		if _, _, err := languages(job.Src, job.Targets); err != nil {
			return nil, nil, err
		}
		kept, origin := in.Name, ""
		if old {
			data, notes, err := s.convert(ctx, in.Name, in.Data, "ftxt", job.Src)
			if err != nil {
				return nil, nil, err
			}
			in.Data, warnings, origin = data, notes, in.Name
			kept = strings.TrimSuffix(in.Name, path.Ext(in.Name)) + ".ftxt"
		}
		f, err := carrier.Open(kept, in.Data)
		if err != nil {
			return nil, nil, carrierErr(err)
		}
		if len(f.Units) == 0 {
			return nil, nil, bad("bad_file", "the file has no text to translate")
		}
		job.format = f.Format
		id, blocks, err := s.pageOfFile(ctx, p, in, f)
		if id != "" {
			made = []string{id}
		}
		if err != nil {
			s.discard(context.WithoutCancel(ctx), p, made)
			return nil, nil, err
		}
		keep = func(jobID string) error { return s.keepFile(ctx, jobID, kept, origin, f.Format, blocks, in.Data) }
	}
	job.Pages = made
	if job.Title == "" {
		job.Title = strings.TrimSuffix(in.Name, path.Ext(in.Name))
	}
	j, err := s.Create(ctx, p, job)
	if err != nil {
		s.discard(context.WithoutCancel(ctx), p, made)
		return nil, warnings, err
	}
	if keep != nil {
		if err := keep(j.ID); err != nil {
			return nil, warnings, err
		}
		j.File, j.Kept = s.keptName(ctx, j.ID)
	}
	return j, warnings, nil
}

type seed struct {
	tm.Segment
	codes map[int]tm.Code
}

func bare(in map[string]map[string]seed) map[string]map[string]seed {
	out := map[string]map[string]seed{}
	for id, list := range in {
		out[id] = map[string]seed{}
		for k, x := range list {
			x.Target, x.State, x.Score = "", tm.StateNew, 0
			out[id][k] = x
		}
	}
	return out
}

func withCodes(tags []Tag, codes map[int]tm.Code) {
	for i := range tags {
		if c, ok := codes[tags[i].N]; ok && tags[i].Kind == tagText {
			tags[i].Code = &c
		}
	}
}

func carry(from, to []Tag) {
	codes := map[int]tm.Code{}
	for _, t := range from {
		if t.Code != nil {
			codes[t.N] = *t.Code
		}
	}
	withCodes(to, codes)
}

func (s *Service) pageOf(ctx context.Context, p *policy.Principal, in ImportInput, x *tm.Document) (string, map[string]seed, error) {
	title := x.Document
	if title = path.Base(strings.ReplaceAll(title, "\\", "/")); title == "." || title == "/" {
		title = strings.TrimSuffix(in.Name, path.Ext(in.Name))
	}
	m, err := s.Pages.Create(ctx, p, page.CreateInput{WorkspaceID: in.WorkspaceID, ParentID: in.ParentID, Title: clip(title, page.MaxTitle)})
	if err != nil {
		return "", nil, err
	}
	seeds := map[string]seed{}
	var nodes []*doc.Node
	for _, g := range x.Segments {
		if strings.TrimSpace(g.Source) == "" {
			continue
		}
		id := doc.NewBlockID()
		nodes = append(nodes, &doc.Node{Name: "paragraph", Attrs: map[string]any{"id": id}, Runs: []doc.Run{{Text: g.Source}}})
		seeds[id] = seed{Segment: g, codes: x.Codes[g.ID]}
	}
	if len(nodes) == 0 {
		return m.ID, nil, bad("bad_file", "the file has no text to translate")
	}
	return m.ID, seeds, s.begin(ctx, p, m.ID, nodes)
}

var (
	unitID   = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,200}$`)
	subtypes = map[string]string{"strong": "xlf:b", "em": "xlf:i", "underline": "xlf:u"}
)

func codesOf(tags []Tag) map[int]tm.Code {
	pair := map[string]int{}
	for _, t := range tags {
		if t.Pair > 0 {
			pair[fmt.Sprintf("%s %d", t.Kind, t.Pair)] = t.N
		}
	}
	names := map[int]string{}
	for _, t := range tags {
		if t.Kind == tagOpen {
			names[t.Pair] = t.Name
		}
	}
	out := map[int]tm.Code{}
	for _, t := range tags {
		switch t.Kind {
		case tagOpen:
			c := tm.Code{Kind: tm.CodeOpen, Pair: pair[fmt.Sprintf("%s %d", tagClose, t.Pair)], Data: "<" + t.Name + ">"}
			if strings.Contains(t.Name, "link") {
				c.Type = "link"
			} else {
				c.Type, c.Subtype = "fmt", subtypes[t.Name]
			}
			out[t.N] = c
		case tagClose:
			out[t.N] = tm.Code{Kind: tm.CodeClose, Pair: pair[fmt.Sprintf("%s %d", tagOpen, t.Pair)], Data: "</" + names[t.Pair] + ">"}
		case tagAtom:
			c := tm.Code{Kind: tm.CodeEmpty, Data: "<" + t.Name + "/>", Type: "other"}
			if t.Name == "hard_break" {
				c.Type, c.Subtype, c.Equiv = "fmt", "xlf:lb", "\n"
			} else if t.Atom != nil {
				for _, k := range []string{"text", "label", "tex"} {
					if v := attr(t.Atom, k); v != "" {
						c.Equiv = v
						break
					}
				}
			}
			out[t.N] = c
		case tagText:
			if t.Code != nil {
				out[t.N] = *t.Code
			}
		}
	}
	return out
}

func fileID(g *Segment, used map[string]bool) string {
	if g.ref != "" && unitID.MatchString(g.ref) && !used[g.ref] {
		return g.ref
	}
	return g.ID
}

func (s *Service) ExportXLIFF(ctx context.Context, p *policy.Principal, jobID, lang string, w io.Writer) (string, error) {
	j, t, err := s.target(ctx, p, jobID, lang)
	if err != nil {
		return "", err
	}
	out := &tm.Document{Src: j.Src, Tgt: t.Lang, Document: j.Title, Codes: map[string]map[int]tm.Code{}}
	used := map[string]bool{}
	for _, d := range t.docs {
		list, err := s.rows(ctx, d)
		if err != nil {
			return "", err
		}
		for _, g := range list {
			if g.fixed {
				continue
			}
			x := g.Segment
			x.ID = fileID(g, used)
			used[x.ID] = true
			if codes := codesOf(g.Tags); len(codes) > 0 {
				out.Codes[x.ID] = codes
			}
			out.Segments = append(out.Segments, x)
		}
	}
	if err := s.record(ctx, nil, p, "export", j.WorkspaceID, t.docs[0].target, j.ID+" "+t.Lang+" xliff"); err != nil {
		return "", err
	}
	return clip(j.Title, 100) + " (" + t.Lang + ").xlf", tm.WriteXLIFF(w, out)
}

func sameLang(a, b string) bool {
	a, b = strings.ToLower(strings.ReplaceAll(a, "_", "-")), strings.ToLower(strings.ReplaceAll(b, "_", "-"))
	return a == b || strings.HasPrefix(a, b+"-") || strings.HasPrefix(b, a+"-")
}

func (s *Service) ImportXLIFF(ctx context.Context, p *policy.Principal, jobID, lang string, r io.Reader) (*tm.ImportResult, error) {
	j, t, err := s.target(ctx, p, jobID, lang)
	if err != nil {
		return nil, err
	}
	if !t.CanEdit || !p.CanWrite() {
		return nil, httpx.ErrForbidden
	}
	x, err := tm.ReadXLIFF(r)
	if err != nil {
		return nil, fileErr(err)
	}
	if !sameLang(x.Src, j.Src) || (x.Tgt != "" && !sameLang(x.Tgt, t.Lang)) {
		return nil, bad("other_language", fmt.Sprintf("the file is %s to %s, not %s to %s", x.Src, x.Tgt, j.Src, t.Lang))
	}
	res := &tm.ImportResult{Read: len(x.Segments), Problems: []string{}}
	byID := map[string]tm.Segment{}
	for _, g := range x.Segments {
		byID[g.ID] = g
	}
	problem := func(text string) {
		if len(res.Problems) < 20 {
			res.Problems = append(res.Problems, text)
		}
	}
	found := map[string]bool{}
	reopened := false
	for _, d := range t.docs {
		err := func() error {
			defer s.hold(d.id)()
			if _, err := s.Pages.CanWrite(ctx, p, d.target); err != nil {
				return err
			}
			back, err := s.takeBack(ctx, j, d, nil)
			if err != nil {
				return err
			}
			list, err := s.rows(ctx, d)
			if err != nil {
				return err
			}
			approver := s.approver(p, t, d)
			keys := map[string]bool{}
			var fed []*Segment
			used := map[string]bool{}
			err = s.Store.Tx(ctx, func(tx *sql.Tx) error {
				for _, g := range list {
					if g.fixed {
						continue
					}
					id := fileID(g, used)
					used[id] = true
					in, ok := byID[id]
					if !ok {
						continue
					}
					found[id] = true
					switch {
					case strings.TrimSpace(in.Source) != strings.TrimSpace(g.Source):
						res.Skipped++
						problem(id + ": the source text is not the one the page has now")
						continue
					case back.taken[g.ID] && in.Target != g.Target:
						res.Skipped++
						problem(id + ": the translated page was changed just now")
						continue
					case t.shut(g, p.UserID):
						res.Skipped++
						problem(id + ": the segment is in someone else's part")
						continue
					case g.Locked:
						res.Skipped++
						problem(id + ": the segment is locked")
						continue
					case g.State == tm.StateApproved && !approver:
						res.Skipped++
						problem(id + ": the segment is approved")
						continue
					case strings.TrimSpace(in.Target) == "" || (in.Target == g.Target && in.State == g.State && (in.Note == "" || in.Note == g.Note)):
						res.Merged++
						continue
					}
					state := in.State
					if !approver && (state == tm.StateReviewed || state == tm.StateApproved) {
						state = tm.StateTranslated
					}
					if !states[state] || state == tm.StateNew {
						state = tm.StateDraft
					}
					if len([]rune(in.Target)) > maxTarget {
						res.Skipped++
						problem(id + ": the translation is too long")
						continue
					}
					if g.Target != in.Target {
						g.Origin, g.Score = tm.OriginImport, 0
						keys[g.key()] = true
						reopened = true
					}
					if state == tm.StateApproved && g.State != tm.StateApproved {
						fed = append(fed, g)
					}
					g.Target, g.State, g.Before, g.Changed = in.Target, state, "", false
					if in.Note != "" {
						g.Note = clip(in.Note, maxNote)
					}
					g.UpdatedAt, g.UpdatedBy = max(store.NowMS(), g.UpdatedAt+1), p.UserID
					res.Added++
					if err := insertSegment(ctx, tx, g); err != nil {
						return err
					}
				}
				return nil
			})
			if err != nil {
				return err
			}
			if len(keys) > 0 {
				status, err := s.writePage(ctx, p, j, d, keys, how{})
				if err != nil {
					return err
				}
				if status == PageKept {
					problem("text typed into the translated page was kept there; the segments have the file's text")
				}
			}
			s.announce(ctx, d.target)
			if len(fed) > 0 {
				return s.approved(ctx, p, j, d, fed)
			}
			return nil
		}()
		if err != nil {
			return nil, err
		}
	}
	for _, g := range x.Segments {
		if !found[g.ID] {
			res.Skipped++
			problem(g.ID + ": this job has no such segment")
		}
	}
	if reopened && (t.State == TargetNew || t.State == TargetApproved) {
		if err := s.setState(ctx, j.ID, t.Lang, TargetTranslating); err != nil {
			return nil, err
		}
	}
	return res, s.record(ctx, nil, p, "import", j.WorkspaceID, t.docs[0].target, fmt.Sprintf("%s %s xliff: %d changed, %d skipped", j.ID, t.Lang, res.Added, res.Skipped))
}
