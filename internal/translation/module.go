package translation

import (
	"bytes"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/nodemode-ai/form.md/internal/app"
	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/policy"
	"github.com/nodemode-ai/form.md/internal/translation/tm"
)

type module struct{ *Service }

func (s *Service) Module() app.Module { return module{s} }

func (module) ID() string { return "translation" }

type handler = func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error

func ok(w http.ResponseWriter, v map[string]any) error {
	httpx.JSON(w, http.StatusOK, v)
	return nil
}

func done(w http.ResponseWriter) error {
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func withJob(w http.ResponseWriter, status int, j *Job, err error) error {
	if err != nil {
		return err
	}
	httpx.JSON(w, status, map[string]any{"job": j})
	return nil
}

func number0(q url.Values, key string) int {
	n, _ := strconv.Atoi(q.Get(key))
	return n
}

func attach(w http.ResponseWriter, kind, name string) {
	w.Header().Set("Content-Type", kind)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
}

func filePart(w http.ResponseWriter, r *http.Request, limit int64, fields map[string]string) (*multipart.Part, error) {
	r.Body = http.MaxBytesReader(w, r.Body, limit+(1<<20))
	mr, err := r.MultipartReader()
	if err != nil {
		return nil, bad("bad_upload", "send the file as multipart form data")
	}
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			return nil, bad("bad_upload", "choose a file")
		}
		if err != nil {
			return nil, bad("bad_upload", "the upload could not be read")
		}
		if part.FormName() == "file" {
			return part, nil
		}
		if fields != nil && len(fields) < 20 {
			b, _ := io.ReadAll(io.LimitReader(part, 8<<10))
			if prev := fields[part.FormName()]; prev != "" {
				fields[part.FormName()] = prev + "," + string(b)
			} else {
				fields[part.FormName()] = string(b)
			}
		}
		_ = part.Close()
	}
}

func (m module) Mount(r *httpx.Router, _ *app.Deps) error {
	s := m.Service
	route := func(pattern string, h handler) { r.HandleFunc(pattern, s.Auth.Require(h)) }
	const target = "/api/translation/jobs/{id}/targets/{lang}"

	route("GET /api/translation/jobs", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		q := r.URL.Query()
		list, err := s.Jobs(r.Context(), p, ListInput{WorkspaceID: q.Get("workspace_id"), PageID: q.Get("page_id"), Mine: q.Get("mine") == "1", State: q.Get("state"), ProjectID: q.Get("project_id")})
		if err != nil {
			return err
		}
		return ok(w, map[string]any{"jobs": list})
	})
	route("POST /api/translation/jobs", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in CreateInput
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		j, err := s.Create(r.Context(), p, in)
		return withJob(w, http.StatusCreated, j, err)
	})
	route("POST /api/translation/jobs/import", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		fields := map[string]string{}
		for k, v := range r.URL.Query() {
			fields[k] = strings.Join(v, ",")
		}
		part, err := filePart(w, r, maxImport, fields)
		if err != nil {
			return err
		}
		data, err := io.ReadAll(io.LimitReader(part, maxImport+1))
		if err != nil {
			return fileErr(err)
		}
		if len(data) > maxImport {
			return fileErr(tm.ErrTooLarge)
		}
		var langs []string
		for _, x := range strings.Split(fields["targets"], ",") {
			if x = strings.TrimSpace(x); x != "" {
				langs = append(langs, x)
			}
		}
		due, _ := strconv.ParseInt(fields["due_at"], 10, 64)
		j, warnings, err := s.Import(r.Context(), p, ImportInput{WorkspaceID: fields["workspace_id"], ParentID: fields["parent_id"], Name: part.FileName(), Data: data,
			Job: CreateInput{Title: fields["title"], Src: fields["src"], Targets: langs, Assignee: fields["assignee"], Reviewer: fields["reviewer"], DueAt: due, Note: fields["note"], ProjectID: fields["project_id"], ShareMemory: fields["share_memory"] == "1" || fields["share_memory"] == "true"}})
		if err != nil {
			return err
		}
		if warnings == nil {
			warnings = []string{}
		}
		httpx.JSON(w, http.StatusCreated, map[string]any{"job": j, "warnings": warnings})
		return nil
	})
	route("GET /api/translation/jobs/{id}", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		j, err := s.Job(r.Context(), p, r.PathValue("id"))
		return withJob(w, http.StatusOK, j, err)
	})
	route("PATCH /api/translation/jobs/{id}", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in JobInput
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		j, err := s.Update(r.Context(), p, r.PathValue("id"), in)
		return withJob(w, http.StatusOK, j, err)
	})
	route("DELETE /api/translation/jobs/{id}", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.Delete(r.Context(), p, r.PathValue("id")); err != nil {
			return err
		}
		return done(w)
	})
	route("POST /api/translation/jobs/{id}/targets", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in struct {
			Lang string `json:"lang"`
		}
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		j, err := s.AddTarget(r.Context(), p, r.PathValue("id"), in.Lang)
		return withJob(w, http.StatusCreated, j, err)
	})
	route("PATCH "+target, func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in TargetInput
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		j, err := s.UpdateTarget(r.Context(), p, r.PathValue("id"), r.PathValue("lang"), in)
		return withJob(w, http.StatusOK, j, err)
	})
	route("DELETE "+target, func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.RemoveTarget(r.Context(), p, r.PathValue("id"), r.PathValue("lang")); err != nil {
			return err
		}
		return done(w)
	})
	route("GET "+target+"/segments", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		q := r.URL.Query()
		in := SegmentQuery{From: number0(q, "from"), Count: number0(q, "count"), State: q.Get("state"), Text: q.Get("q"), PageID: q.Get("page_id")}
		list, total, err := s.Segments(r.Context(), p, r.PathValue("id"), r.PathValue("lang"), in)
		if err != nil {
			return err
		}
		httpx.JSONZ(w, r, http.StatusOK, map[string]any{"segments": list, "total": total, "from": max(in.From, 0)})
		return nil
	})
	route("PATCH "+target+"/segments/{sid}", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in struct {
			SegmentEdit
			Origin string  `json:"origin"`
			Score  float64 `json:"score"`
		}
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		in.ID = r.PathValue("sid")
		if in.Origin == tm.OriginMachine || in.Origin == tm.OriginMemory {
			in.origin, in.score = in.Origin, min(max(in.Score, 0), 1.01)
		}
		res, err := s.Write(r.Context(), p, r.PathValue("id"), r.PathValue("lang"), []SegmentEdit{in.SegmentEdit}, nil)
		if err != nil {
			return err
		}
		body := map[string]any{"segment": res.Segments[0], "page": res.Page}
		if len(res.Filled) > 0 {
			body["filled"], body["prior"] = res.Filled, res.FilledPrior
		}
		return ok(w, body)
	})
	route("POST "+target+"/restore", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in RestoreInput
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		if err := s.TakeBackFill(r.Context(), p, r.PathValue("id"), r.PathValue("lang"), in); err != nil {
			return err
		}
		return done(w)
	})
	route("GET "+target+"/analysis", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		out, err := s.Analyse(r.Context(), p, r.PathValue("id"), r.PathValue("lang"), r.URL.Query().Get("left") == "1")
		if err != nil {
			return err
		}
		return ok(w, map[string]any{"analysis": out})
	})
	route("GET "+target+"/segments/{sid}/suggest", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		got, err := s.Matches(r.Context(), p, r.PathValue("id"), r.PathValue("lang"), r.PathValue("sid"))
		if err != nil {
			return err
		}
		list := []Suggestion{}
		for _, x := range got.Matches {
			list = append(list, Suggestion{Match: x, Origin: tm.OriginMemory})
		}
		return ok(w, map[string]any{"matches": list, "terms": got.Terms})
	})
	route("POST "+target+"/segments/{sid}/accept", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in struct {
			Rule   string `json:"rule"`
			Reason string `json:"reason"`
		}
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		if err := s.Accept(r.Context(), p, r.PathValue("id"), r.PathValue("lang"), r.PathValue("sid"), in.Rule, in.Reason); err != nil {
			return err
		}
		return done(w)
	})
	route("GET "+target+"/segments/{sid}/history", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		list, err := s.History(r.Context(), p, r.PathValue("id"), r.PathValue("lang"), r.PathValue("sid"))
		if err != nil {
			return err
		}
		return ok(w, map[string]any{"history": list})
	})
	route("POST "+target+"/segments/{sid}/machine", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		list, err := s.Machine(r.Context(), p, r.PathValue("id"), r.PathValue("lang"), r.PathValue("sid"))
		if err != nil {
			return err
		}
		return ok(w, map[string]any{"matches": list})
	})
	route("POST "+target+"/approve", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in struct {
			IDs []string `json:"ids"`
		}
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		n, err := s.Approve(r.Context(), p, r.PathValue("id"), r.PathValue("lang"), in.IDs)
		if err != nil {
			return err
		}
		return ok(w, map[string]any{"approved": n})
	})
	route("POST "+target+"/pretranslate", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var in PretranslateInput
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		t, err := s.Pretranslate(r.Context(), p, r.PathValue("id"), r.PathValue("lang"), in)
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusAccepted, map[string]any{"task": t})
		return nil
	})
	route("DELETE "+target+"/pretranslate", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.StopTask(r.Context(), p, r.PathValue("id"), r.PathValue("lang")); err != nil {
			return err
		}
		return done(w)
	})
	route("POST "+target+"/check", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		list, err := s.Check(r.Context(), p, r.PathValue("id"), r.PathValue("lang"))
		if err != nil {
			return err
		}
		return ok(w, map[string]any{"findings": list})
	})
	route("POST "+target+"/refresh", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		j, err := s.Refresh(r.Context(), p, r.PathValue("id"), r.PathValue("lang"))
		return withJob(w, http.StatusOK, j, err)
	})
	route("GET "+target+"/xliff", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		var b bytes.Buffer
		name, err := s.ExportXLIFF(r.Context(), p, r.PathValue("id"), r.PathValue("lang"), &b)
		if err != nil {
			return err
		}
		attach(w, "application/xliff+xml", name)
		_, _ = w.Write(b.Bytes())
		return nil
	})
	route("POST "+target+"/xliff", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		part, err := filePart(w, r, tm.MaxDocument, nil)
		if err != nil {
			return err
		}
		res, err := s.ImportXLIFF(r.Context(), p, r.PathValue("id"), r.PathValue("lang"), part)
		if err != nil {
			return err
		}
		return ok(w, map[string]any{"result": res})
	})
	m.mountFiles(route)
	m.mountShared(route)
	return nil
}

func (m module) mountShared(route func(string, handler)) {
	s := m.Service
	space := func(write bool, h func(w http.ResponseWriter, r *http.Request, p *policy.Principal, ws string) error) handler {
		return func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
			ws := r.URL.Query().Get("workspace_id")
			if err := s.workspace(r.Context(), p, ws, write); err != nil {
				return err
			}
			return h(w, r, p, ws)
		}
	}
	route("GET /api/translation/memory", space(false, func(w http.ResponseWriter, r *http.Request, p *policy.Principal, ws string) error {
		n, err := s.tm.Count(r.Context(), ws)
		if err != nil {
			return err
		}
		return ok(w, map[string]any{"count": n})
	}))
	route("GET /api/translation/memory/phrase", space(false, func(w http.ResponseWriter, r *http.Request, p *policy.Principal, ws string) error {
		q := r.URL.Query()
		src, tgt, err := pair(q)
		if err != nil {
			return err
		}
		list, err := s.Phrase(r.Context(), p, ws, q.Get("text"), src, tgt, number0(q, "limit"))
		if err != nil {
			return err
		}
		return ok(w, map[string]any{"matches": list})
	}))
	route("GET /api/translation/memory/lookup", space(false, func(w http.ResponseWriter, r *http.Request, p *policy.Principal, ws string) error {
		q := r.URL.Query()
		src, tgt, err := pair(q)
		if err != nil {
			return err
		}
		got, err := s.tm.Lookup(r.Context(), ws, q.Get("text"), src, tgt, q.Get("before"), q.Get("after"), min(max(number0(q, "limit"), 0), 50))
		if err != nil {
			return fileErr(err)
		}
		list := []Suggestion{}
		for _, x := range got {
			list = append(list, Suggestion{Match: x, Origin: tm.OriginMemory})
		}
		return ok(w, map[string]any{"matches": list})
	}))
	route("DELETE /api/translation/memory/{id}", space(true, func(w http.ResponseWriter, r *http.Request, p *policy.Principal, ws string) error {
		if err := s.tm.Delete(r.Context(), ws, r.PathValue("id")); err != nil {
			return err
		}
		if err := s.record(r.Context(), nil, p, "memory_delete", ws, "", r.PathValue("id")); err != nil {
			return err
		}
		return done(w)
	}))
	route("GET /api/translation/terms", space(false, func(w http.ResponseWriter, r *http.Request, p *policy.Principal, ws string) error {
		q := r.URL.Query()
		limit := number0(q, "limit")
		if limit <= 0 || limit > 500 {
			limit = 100
		}
		list, err := s.tm.TermList(r.Context(), ws, tm.TermQuery{Src: q.Get("src"), Tgt: q.Get("tgt"), Search: q.Get("search"), Limit: limit, Offset: max(number0(q, "offset"), 0)})
		if err != nil {
			return err
		}
		if list == nil {
			list = []tm.Term{}
		}
		return ok(w, map[string]any{"terms": list})
	}))
	route("POST /api/translation/terms", space(true, func(w http.ResponseWriter, r *http.Request, p *policy.Principal, ws string) error {
		var in tm.Term
		if err := httpx.Decode(r, &in); err != nil {
			return err
		}
		var err error
		if in.Src, err = cleanLang(in.Src); err != nil {
			return err
		}
		if in.Tgt, err = cleanLang(in.Tgt); err != nil {
			return err
		}
		t, err := s.tm.TermAdd(r.Context(), ws, in)
		if err != nil {
			return fileErr(err)
		}
		if err := s.record(r.Context(), nil, p, "term_set", ws, "", clip(t.Source+" > "+t.Target, 200)); err != nil {
			return err
		}
		return ok(w, map[string]any{"term": t})
	}))
	route("DELETE /api/translation/terms/{id}", space(true, func(w http.ResponseWriter, r *http.Request, p *policy.Principal, ws string) error {
		if err := s.tm.TermDelete(r.Context(), ws, r.PathValue("id")); err != nil {
			return err
		}
		if err := s.record(r.Context(), nil, p, "term_delete", ws, "", r.PathValue("id")); err != nil {
			return err
		}
		return done(w)
	}))
	type kind struct {
		path, mime, name string
		limit            int64
		out              func(r *http.Request, ws string, w io.Writer, o tm.ExportOptions) error
		in               func(r *http.Request, ws string, f io.Reader, o tm.ImportOptions) (tm.ImportResult, error)
	}
	for _, k := range []kind{
		{"tmx", "application/x-tmx+xml", "memory.tmx", tm.MaxTMX, func(r *http.Request, ws string, w io.Writer, o tm.ExportOptions) error {
			_, err := s.tm.ExportTMX(r.Context(), ws, w, o)
			return err
		}, func(r *http.Request, ws string, f io.Reader, o tm.ImportOptions) (tm.ImportResult, error) {
			return s.tm.ImportTMX(r.Context(), ws, f, o)
		}},
		{"tbx", "application/x-tbx", "terms.tbx", tm.MaxDocument, func(r *http.Request, ws string, w io.Writer, o tm.ExportOptions) error {
			_, err := s.tm.ExportTBX(r.Context(), ws, w, o)
			return err
		}, func(r *http.Request, ws string, f io.Reader, o tm.ImportOptions) (tm.ImportResult, error) {
			return s.tm.ImportTBX(r.Context(), ws, f, o)
		}},
		{"terms.csv", "", "", tm.MaxDocument, nil, func(r *http.Request, ws string, f io.Reader, o tm.ImportOptions) (tm.ImportResult, error) {
			return s.tm.ImportTermsCSV(r.Context(), ws, f, o)
		}},
	} {
		if k.out != nil {
			route("GET /api/translation/"+k.path, space(false, func(w http.ResponseWriter, r *http.Request, p *policy.Principal, ws string) error {
				q := r.URL.Query()
				if err := s.record(r.Context(), nil, p, "export", ws, "", k.path); err != nil {
					return err
				}
				out := &late{w: w, start: func() { attach(w, k.mime, k.name) }}
				err := k.out(r, ws, out, tm.ExportOptions{Src: q.Get("src"), Tgt: q.Get("tgt")})
				if err != nil && out.begun {
					s.Log.Warn("translation: export", "kind", k.path, "err", err)
					panic(http.ErrAbortHandler)
				}
				if err == nil && !out.begun {
					out.start()
				}
				return err
			}))
		}
		route("POST /api/translation/"+k.path, space(true, func(w http.ResponseWriter, r *http.Request, p *policy.Principal, ws string) error {
			q := r.URL.Query()
			opt := tm.ImportOptions{Who: p.Name}
			var err error
			if q.Get("src") != "" || q.Get("tgt") != "" {
				if opt.Src, opt.Tgt, err = pair(q); err != nil {
					return err
				}
			}
			part, err := filePart(w, r, k.limit, nil)
			if err != nil {
				return err
			}
			res, err := k.in(r, ws, part, opt)
			if err != nil {
				return fileErr(err)
			}
			if res.Problems == nil {
				res.Problems = []string{}
			}
			if err := s.record(r.Context(), nil, p, "import", ws, "", k.path+": "+strconv.Itoa(res.Added)+" added"); err != nil {
				return err
			}
			return ok(w, map[string]any{"result": res})
		}))
	}
	route("GET /api/translation/worker", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		httpx.JSON(w, http.StatusOK, s.WorkerStatus(r.Context(), p))
		return nil
	})
	admin := func(h handler) handler {
		return func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
			if !p.IsSession() {
				return httpx.ErrSessionOnly
			}
			if !p.IsAdmin() {
				return httpx.ErrForbidden
			}
			return h(w, r, p)
		}
	}
	m.mountPrograms(route, admin)
	m.mountShares(route)
	m.mountProjects(route)
	route("POST /api/translation/worker/models/{id}", admin(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		t, err := s.InstallModel(r.Context(), p, r.PathValue("id"))
		if err != nil {
			return err
		}
		httpx.JSON(w, http.StatusAccepted, map[string]any{"task": t})
		return nil
	}))
	route("DELETE /api/translation/worker/models/{id}", admin(func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		if err := s.RemoveModel(r.Context(), p, r.PathValue("id")); err != nil {
			return err
		}
		return done(w)
	}))
}

type late struct {
	w     io.Writer
	start func()
	begun bool
}

func (l *late) Write(b []byte) (int, error) {
	if !l.begun {
		l.begun = true
		l.start()
	}
	return l.w.Write(b)
}

func pair(q url.Values) (string, string, error) {
	src, err := cleanLang(q.Get("src"))
	if err != nil {
		return "", "", err
	}
	tgt, err := cleanLang(q.Get("tgt"))
	return src, tgt, err
}
