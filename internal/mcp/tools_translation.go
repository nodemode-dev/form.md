package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/nodemode-ai/form.md/internal/translation"
)

func (s *Server) registerTranslation() {
	job, lang := str("Translation job id, from translation_jobs"), str("The job's target language, such as fr or pt-BR")
	s.add(&Tool{Name: "translation_jobs", Title: "List translation jobs",
		Description: "Translation jobs this credential can see, newest first: the source language, each target language with its state, assignee, reviewer, due date and progress, and the source and target page of each document. parts is there when a language is split between several translators: each part has its person, due date, words and whether it is handed in. Pass job_id for one job.",
		Props:       map[string]any{"job_id": str("Only this job"), "workspace_id": str("Only this workspace"), "page_id": str("Only jobs that translate this page or made it"), "mine": boolp("Only jobs assigned to this person to translate or review")},
		Run:         s.translationJobs})
	s.add(&Tool{Name: "translation_projects", Title: "List translation projects",
		Description: "The translation projects of a workspace: the due date, the languages with their translators and reviewer, words done and in all for the project and for each language, and for each person the words left, the words to review, the next due date and how many parts are late. Use it to say who has what and what is late.",
		Props:       map[string]any{"workspace_id": str("Workspace id")},
		Required:    []string{"workspace_id"}, Run: s.translationProjects})
	s.add(&Tool{Name: "translation_segments", Title: "Read a translation's segments",
		Description: "The segments of one target language in page order: id, source, target, state (new, draft, translated, reviewed, approved), origin and note. {1}, {2} and so on stand for formatting, links, mentions and other parts that are not text; a translation must keep every one of them. changed is true when the source was edited after it was translated, and before is the text it was translated from. part names the part of a split language the segment is in; only that part's translator, the reviewer and whoever runs the job can write it.",
		Props:       map[string]any{"job_id": job, "language": lang, "state": enum("Only segments in this state", "new", "draft", "translated", "reviewed", "approved", "changed"), "query": str("Only segments holding this text"), "from": intp("Skip this many"), "count": intp("Up to 500, default 100")},
		Required:    []string{"job_id", "language"}, Run: s.translationSegments})
	s.add(&Tool{Name: "translation_matches", Title: "Find earlier translations of a segment",
		Description: "What the workspace's translation memory and term base hold for one segment: earlier translations with a score up to 1.01, and the terms in it with the translations to use or avoid. Look here before translating a segment.",
		Props:       map[string]any{"job_id": job, "language": lang, "segment_id": str("Segment id")},
		Required:    []string{"job_id", "language", "segment_id"}, Run: s.translationMatches})
	s.add(&Tool{Name: "translation_check", Title: "Check a translation",
		Description: "Problems found in one target language: empty segments, lost placeholders, numbers that differ, missing or forbidden terms, end punctuation, double spaces, unusual length, the same source translated in different ways (inconsistent) and different sources with the same translation (same-target). accepted holds the reason a person gave for keeping a finding as it is; only a person can accept one. When the job is strict, segments with open findings cannot be approved. Run it before asking for a review.",
		Props:       map[string]any{"job_id": job, "language": lang},
		Required:    []string{"job_id", "language"}, Run: s.translationCheck})
	s.add(&Tool{Name: "translation_analyse", Title: "Count the words of a translation",
		Description: "How much work one target language is: segments, words and characters by how well the memory covers them. The bands are repeat (the same source came earlier in the job), context and 100 (translated before), 95, 85 and 75 (the lowest score of a near match, in the memory or earlier in the job) and new. Totals are for the job and for each page.",
		Props:       map[string]any{"job_id": job, "language": lang, "left": boolp("Count only the segments that are not translated yet; default false")},
		Required:    []string{"job_id", "language"}, Run: s.translationAnalyse})
	s.add(&Tool{Name: "translation_concordance", Title: "Find words in the translation memory",
		Description: "Earlier translations whose source holds these words next to each other, newest first, to see how a phrase was translated before. Whole words, in any case. translation_matches compares whole segments; this looks inside them.",
		Props:       map[string]any{"workspace_id": str("Workspace whose memory to look in"), "text": str("The words to look for, in the source language"), "source": str("Source language, such as en"), "target": str("Target language, such as de"), "limit": intp("Up to 100, default 20")},
		Required:    []string{"workspace_id", "text", "source", "target"}, Run: s.translationConcordance})
	s.add(&Tool{Name: "translation_worker", Title: "Machine translation status",
		Description: "Whether machine translation is installed on this server, which models it has and what is missing. Everything else about translation works without it.",
		Props:       map[string]any{}, Run: s.translationWorker})
	s.add(&Tool{Name: "translation_create", Title: "Start a translation", Write: true,
		Description: "Start a translation job for one or more pages into one or more languages. Each language gets a page of its own inside its source page, holding the source text until its segments are translated.",
		Props:       map[string]any{"page_ids": strs("Pages to translate, up to 100, all in one workspace"), "source": str("Language the pages are in, such as en"), "targets": strs("Languages to translate into"), "title": str("Name of the job; the first page's title when omitted"), "note": str("Instructions for whoever translates"), "project_id": str("Project to put the job in, from translation_projects; it brings its translators, reviewer and due date")},
		Required:    []string{"page_ids", "source", "targets"}, Run: s.translationCreate})
	s.add(&Tool{Name: "translation_write", Title: "Write translations", Write: true, Idempotent: true,
		Description: "Write the translation, state or note of up to 200 segments of one target language. The target page changes with it, live in open editors. Keep every placeholder of the source. State is translated unless given; use draft when unsure. Reviewed and approved are for the reviewer: set them only when the person asked for it, because approved translations go into the shared memory. A translated segment also fills the job's other segments with the same source, unless the job's repeats is off; repeated says how many.",
		Props: map[string]any{"job_id": job, "language": lang, "segments": map[string]any{"type": "array", "items": obj(map[string]any{"id": str("Segment id"), "target": str("The translation"),
			"state": enum("State to set", "new", "draft", "translated", "reviewed", "approved"), "note": str("A note for people working on it")}, "id")}},
		Required: []string{"job_id", "language", "segments"}, Run: s.translationWrite})
	s.add(&Tool{Name: "translation_pretranslate", Title: "Fill a translation in", Write: true,
		Description: "Fill the segments that are not translated yet from the translation memory and then by machine, in the background; read translation_jobs for the progress. Exact matches become translated, everything else a draft for a person to check.",
		Props:       map[string]any{"job_id": job, "language": lang, "memory": boolp("Use the translation memory; default true"), "machine": boolp("Use machine translation; default true")},
		Required:    []string{"job_id", "language"}, Run: s.translationPretranslate})
	s.add(&Tool{Name: "translation_set_state", Title: "Move a translation on", Write: true, Idempotent: true,
		Description: "Set the state of one target language: translating, review (tells the reviewer) or approved, which approves every translated segment and adds it to the shared memory. Approve only when the person asked for it.",
		Props:       map[string]any{"job_id": job, "language": lang, "state": enum("New state", "translating", "review", "approved"), "note": str("A message for the person it goes to")},
		Required:    []string{"job_id", "language", "state"}, Run: s.translationState})
}

type translationArgs struct {
	JobID    string `json:"job_id"`
	Language string `json:"language"`
}

func (s *Server) translationJobs(ctx context.Context, x *exec, raw json.RawMessage) (any, string, error) {
	var in struct {
		JobID       string `json:"job_id"`
		WorkspaceID string `json:"workspace_id"`
		PageID      string `json:"page_id"`
		Mine        bool   `json:"mine"`
	}
	if err := decode(raw, &in); err != nil {
		return nil, "", err
	}
	if in.JobID != "" {
		j, err := s.Translation.Job(ctx, x.p, in.JobID)
		if err != nil {
			return nil, "", err
		}
		return map[string]any{"jobs": []*translation.Job{j}}, "1 translation job", nil
	}
	list, err := s.Translation.Jobs(ctx, x.p, translation.ListInput{WorkspaceID: in.WorkspaceID, PageID: in.PageID, Mine: in.Mine})
	if err != nil {
		return nil, "", err
	}
	return map[string]any{"jobs": list}, fmt.Sprintf("%d translation jobs", len(list)), nil
}

func (s *Server) translationProjects(ctx context.Context, x *exec, raw json.RawMessage) (any, string, error) {
	var in struct {
		WorkspaceID string `json:"workspace_id"`
	}
	if err := decode(raw, &in); err != nil {
		return nil, "", err
	}
	list, err := s.Translation.Projects(ctx, x.p, in.WorkspaceID)
	if err != nil {
		return nil, "", err
	}
	return map[string]any{"projects": list}, fmt.Sprintf("%d translation projects", len(list)), nil
}

func (s *Server) translationSegments(ctx context.Context, x *exec, raw json.RawMessage) (any, string, error) {
	var in struct {
		translationArgs
		State string `json:"state"`
		Query string `json:"query"`
		From  int    `json:"from"`
		Count int    `json:"count"`
	}
	if err := decode(raw, &in); err != nil {
		return nil, "", err
	}
	list, total, err := s.Translation.Segments(ctx, x.p, in.JobID, in.Language, translation.SegmentQuery{From: in.From, Count: in.Count, State: in.State, Text: in.Query})
	if err != nil {
		return nil, "", err
	}
	out := make([]map[string]any, 0, len(list))
	for _, g := range list {
		m := map[string]any{"id": g.ID, "source": g.Source, "target": g.Target, "state": g.State, "page_id": g.Page}
		if g.Origin != "" {
			m["origin"] = g.Origin
		}
		if g.Note != "" {
			m["note"] = g.Note
		}
		if g.Locked {
			m["locked"] = true
		}
		if g.Share != "" {
			m["part"] = g.Share
		}
		if g.Changed {
			m["changed"], m["before"] = true, g.Before
		}
		if len(g.Tags) > 0 {
			names := map[string]string{}
			for _, t := range g.Tags {
				names[fmt.Sprintf("{%d}", t.N)] = t.Kind + " " + t.Name
			}
			m["placeholders"] = names
		}
		out = append(out, m)
	}
	return map[string]any{"segments": out, "total": total}, fmt.Sprintf("%d of %d segments", len(out), total), nil
}

func (s *Server) translationMatches(ctx context.Context, x *exec, raw json.RawMessage) (any, string, error) {
	var in struct {
		translationArgs
		SegmentID string `json:"segment_id"`
	}
	if err := decode(raw, &in); err != nil {
		return nil, "", err
	}
	got, err := s.Translation.Matches(ctx, x.p, in.JobID, in.Language, in.SegmentID)
	if err != nil {
		return nil, "", err
	}
	return map[string]any{"matches": got.Matches, "terms": got.Terms}, fmt.Sprintf("%d matches, %d terms", len(got.Matches), len(got.Terms)), nil
}

func (s *Server) translationCheck(ctx context.Context, x *exec, raw json.RawMessage) (any, string, error) {
	var in translationArgs
	if err := decode(raw, &in); err != nil {
		return nil, "", err
	}
	list, err := s.Translation.Check(ctx, x.p, in.JobID, in.Language)
	if err != nil {
		return nil, "", err
	}
	return map[string]any{"findings": list}, fmt.Sprintf("%d findings", len(list)), nil
}

func (s *Server) translationAnalyse(ctx context.Context, x *exec, raw json.RawMessage) (any, string, error) {
	var in struct {
		translationArgs
		Left bool `json:"left"`
	}
	if err := decode(raw, &in); err != nil {
		return nil, "", err
	}
	out, err := s.Translation.Analyse(ctx, x.p, in.JobID, in.Language, in.Left)
	if err != nil {
		return nil, "", err
	}
	return map[string]any{"analysis": out}, fmt.Sprintf("%d words in %d segments, %d of them new", out.Total.Words, out.Total.Segments, out.Bands["new"].Words), nil
}

func (s *Server) translationConcordance(ctx context.Context, x *exec, raw json.RawMessage) (any, string, error) {
	var in struct {
		WorkspaceID string `json:"workspace_id"`
		Text        string `json:"text"`
		Source      string `json:"source"`
		Target      string `json:"target"`
		Limit       int    `json:"limit"`
	}
	if err := decode(raw, &in); err != nil {
		return nil, "", err
	}
	list, err := s.Translation.Phrase(ctx, x.p, in.WorkspaceID, in.Text, in.Source, in.Target, in.Limit)
	if err != nil {
		return nil, "", err
	}
	return map[string]any{"matches": list}, fmt.Sprintf("%d earlier translations hold these words", len(list)), nil
}

func (s *Server) translationWorker(ctx context.Context, x *exec, _ json.RawMessage) (any, string, error) {
	st := s.Translation.WorkerStatus(ctx, x.p)
	text := "Machine translation is ready"
	if !st.Ready {
		text = "Machine translation is not ready: " + st.Reason
	}
	return st, text, nil
}

func (s *Server) translationCreate(ctx context.Context, x *exec, raw json.RawMessage) (any, string, error) {
	var in struct {
		PageIDs []string `json:"page_ids"`
		Source  string   `json:"source"`
		Targets []string `json:"targets"`
		Title   string   `json:"title"`
		Note    string   `json:"note"`
		Project string   `json:"project_id"`
	}
	if err := decode(raw, &in); err != nil {
		return nil, "", err
	}
	if _, err := x.openRun(ctx); err != nil {
		return nil, "", err
	}
	j, err := s.Translation.Create(ctx, x.p, translation.CreateInput{Pages: in.PageIDs, Src: in.Source, Targets: in.Targets, Title: in.Title, Note: in.Note, ProjectID: in.Project})
	if err != nil {
		return nil, "", err
	}
	for _, t := range j.Targets {
		for _, pg := range t.Pages {
			if err := x.record(ctx, "page.create", pg.Target, "created a page to translate into "+t.Lang, map[string]any{}); err != nil {
				return nil, "", err
			}
		}
	}
	if err := x.record(ctx, translation.UndoKind, j.Targets[0].Pages[0].Source, "started a translation", translation.UndoData{Job: j.ID, Made: true}); err != nil {
		return nil, "", err
	}
	return map[string]any{"job": j}, fmt.Sprintf("Started a translation into %d languages", len(j.Targets)), nil
}

func (s *Server) translationWrite(ctx context.Context, x *exec, raw json.RawMessage) (any, string, error) {
	var in struct {
		translationArgs
		Segments []struct {
			ID     string  `json:"id"`
			Target *string `json:"target"`
			State  *string `json:"state"`
			Note   *string `json:"note"`
		} `json:"segments"`
	}
	if err := decode(raw, &in); err != nil {
		return nil, "", err
	}
	edits := make([]translation.SegmentEdit, 0, len(in.Segments))
	for _, g := range in.Segments {
		edits = append(edits, translation.SegmentEdit{ID: g.ID, Target: g.Target, State: g.State, Note: g.Note})
	}
	if _, err := x.openRun(ctx); err != nil {
		return nil, "", err
	}
	res, err := s.Translation.Write(ctx, x.p, in.JobID, in.Language, edits, x.agent)
	if err != nil {
		return nil, "", err
	}
	prior := append(res.Prior, res.FilledPrior...)
	for _, g := range prior {
		g.Tags = nil
	}
	wrote := map[string]int64{}
	for _, g := range append(res.Segments, res.Filled...) {
		wrote[g.ID] = g.UpdatedAt
	}
	if err := x.record(ctx, translation.UndoKind, res.Segments[0].Page, fmt.Sprintf("wrote %d segments", len(res.Segments)), translation.UndoData{Job: in.JobID, Lang: in.Language, Prior: prior, Wrote: wrote}); err != nil {
		return nil, "", err
	}
	text := fmt.Sprintf("Wrote %d segments", len(res.Segments))
	if n := len(res.Filled); n > 0 {
		text += fmt.Sprintf(" and filled %d repeated ones", n)
	}
	switch res.Page {
	case translation.PageBusy:
		text += "; a person is typing in one of the blocks, so the page shows it after the next change there"
	case translation.PageKept:
		text += "; the page holds text a person typed into one of the blocks, which was not overwritten, so the page and its segments differ there"
	case translation.PageMissing:
		text += "; a block of the target page is gone, so the page does not show it"
	}
	return map[string]any{"written": len(res.Segments), "repeated": len(res.Filled), "page": res.Page}, text, nil
}

func (s *Server) translationPretranslate(ctx context.Context, x *exec, raw json.RawMessage) (any, string, error) {
	var in struct {
		translationArgs
		Memory  *bool `json:"memory"`
		Machine *bool `json:"machine"`
	}
	if err := decode(raw, &in); err != nil {
		return nil, "", err
	}
	was, err := s.Translation.Snapshot(ctx, x.p, in.JobID, in.Language)
	if err != nil {
		return nil, "", err
	}
	if _, err := x.openRun(ctx); err != nil {
		return nil, "", err
	}
	t, err := s.Translation.Pretranslate(ctx, x.p, in.JobID, in.Language, translation.PretranslateInput{Memory: in.Memory, Machine: in.Machine})
	if err != nil {
		return nil, "", err
	}
	if err := x.record(ctx, translation.UndoKind, "", "filled a translation in", was); err != nil {
		return nil, "", err
	}
	return map[string]any{"task": t}, "Filling the translation in; read translation_jobs for the progress", nil
}

func (s *Server) translationState(ctx context.Context, x *exec, raw json.RawMessage) (any, string, error) {
	var in struct {
		translationArgs
		State string `json:"state"`
		Note  string `json:"note"`
	}
	if err := decode(raw, &in); err != nil {
		return nil, "", err
	}
	was, err := s.Translation.Snapshot(ctx, x.p, in.JobID, in.Language)
	if err != nil {
		return nil, "", err
	}
	if _, err := x.openRun(ctx); err != nil {
		return nil, "", err
	}
	j, err := s.Translation.UpdateTarget(ctx, x.p, in.JobID, in.Language, translation.TargetInput{State: &in.State, Note: in.Note})
	if err != nil {
		return nil, "", err
	}
	if err := x.record(ctx, translation.UndoKind, "", "moved a translation to "+in.State, was); err != nil {
		return nil, "", err
	}
	return map[string]any{"job": j}, "The translation is now " + in.State, nil
}
