package translation

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/nodemode-ai/form.md/internal/doc"
	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/ids"
	"github.com/nodemode-ai/form.md/internal/page"
	"github.com/nodemode-ai/form.md/internal/policy"
	"github.com/nodemode-ai/form.md/internal/store"
	"github.com/nodemode-ai/form.md/internal/translation/tm"
)

const (
	maxTarget = 100000
	maxBatch  = 200

	PageWritten = "written"
	PageBusy    = "busy"
	PageMissing = "missing"
	PageKept    = "kept"
)

type Segment struct {
	tm.Segment
	Page      string `json:"page"`
	Block     string `json:"block"`
	Part      string `json:"part"`
	Changed   bool   `json:"changed"`
	Before    string `json:"before,omitempty"`
	Tags      []Tag  `json:"tags"`
	Solo      bool   `json:"solo,omitempty"`
	Share     string `json:"share,omitempty"`
	UpdatedAt int64  `json:"updated_at"`
	UpdatedBy string `json:"updated_by"`

	doc   string
	pos   int
	after string
	fixed bool
	ref   string
	words int
}

func (g *Segment) key() string { return g.Block + "|" + g.Part }

const segmentColumns = "s.id, s.doc_id, s.pos, s.block, s.part, s.source, s.after, s.tags, s.target, s.state, s.origin, s.score, s.note, s.locked, s.fixed, s.before, s.ref, s.solo, s.share, s.words, s.updated_at, s.updated_by"

func scanSegment(rows *sql.Rows) (*Segment, error) {
	var g Segment
	var tags string
	var locked, fixed, solo int
	if err := rows.Scan(&g.ID, &g.doc, &g.pos, &g.Block, &g.Part, &g.Source, &g.after, &tags, &g.Target, &g.State, &g.Origin, &g.Score, &g.Note, &locked, &fixed, &g.Before, &g.ref, &solo, &g.Share, &g.words, &g.UpdatedAt, &g.UpdatedBy); err != nil {
		return nil, err
	}
	g.Locked, g.fixed, g.Solo, g.Changed = locked == 1, fixed == 1, solo == 1, g.Before != ""
	_ = json.Unmarshal([]byte(tags), &g.Tags)
	if g.Tags == nil {
		g.Tags = []Tag{}
	}
	return &g, nil
}

func (s *Service) rows(ctx context.Context, d *document) ([]*Segment, error) {
	rows, err := s.Store.R.QueryContext(ctx, "SELECT "+segmentColumns+" FROM translation_segments s WHERE s.doc_id = ? ORDER BY s.pos", d.id)
	list, err := scanAll(rows, err, scanSegment)
	for _, g := range list {
		g.Page = d.target
	}
	return list, err
}

func insertSegment(ctx context.Context, tx *sql.Tx, g *Segment) error {
	tags, err := json.Marshal(g.Tags)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO translation_segments (id, doc_id, pos, block, part, source, after, tags, target, state, origin, score, note, locked, fixed, before, ref, solo, share, words, updated_at, updated_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET pos = excluded.pos, block = excluded.block, part = excluded.part, source = excluded.source, after = excluded.after, tags = excluded.tags, target = excluded.target,
			state = excluded.state, origin = excluded.origin, score = excluded.score, note = excluded.note, locked = excluded.locked, fixed = excluded.fixed, before = excluded.before, ref = excluded.ref, solo = excluded.solo, words = excluded.words, updated_at = excluded.updated_at, updated_by = excluded.updated_by`,
		g.ID, g.doc, g.pos, g.Block, g.Part, g.Source, g.after, string(tags), g.Target, g.State, g.Origin, g.Score, g.Note, store.Bool(g.Locked), store.Bool(g.fixed), g.Before, g.ref, store.Bool(g.Solo), g.Share, g.words, g.UpdatedAt, g.UpdatedBy)
	return err
}

func sameTags(a, b []Tag) bool {
	x, err1 := json.Marshal(a)
	y, err2 := json.Marshal(b)
	return (len(a) == 0 && len(b) == 0) || (err1 == nil && err2 == nil && string(x) == string(y))
}

type delta struct {
	keys    map[string]bool
	fresh   map[string]bool
	changed int
}

func pageUnits(m *page.Meta, nodes []*doc.Node, lang string, whole bool) []unit {
	var out []unit
	if !whole {
		if p := plainPieces(m.Title, lang, true); p != nil {
			out = append(out, unit{part: "title", pieces: p})
		}
		if p := plainPieces(m.Description, lang, false); p != nil {
			out = append(out, unit{part: "description", pieces: p})
		}
	}
	return append(out, units(nodes, lang, whole)...)
}

func (s *Service) reconcile(ctx context.Context, j *Job, d *document, m *page.Meta, nodes []*doc.Node, seeds map[string]seed) (delta, error) {
	out := delta{keys: map[string]bool{}, fresh: map[string]bool{}}
	old, err := s.rows(ctx, d)
	if err != nil {
		return out, err
	}
	byKey := map[string][]*Segment{}
	for _, g := range old {
		byKey[g.key()] = append(byKey[g.key()], g)
	}
	used := map[string]bool{}
	type slot struct {
		g    *Segment
		from *Segment
		same bool
	}
	var slots []*slot
	now := store.NowMS()
	for _, u := range pageUnits(m, nodes, j.Src, d.whole) {
		for _, x := range u.pieces {
			g := &Segment{Block: u.block, Part: u.part, Tags: x.tags, doc: d.id, pos: len(slots), after: x.after, UpdatedAt: now}
			g.Source, g.State = x.source, tm.StateNew
			if strings.TrimSpace(placeholder.ReplaceAllString(x.source, "")) == "" {
				g.fixed, g.Target, g.State = true, x.source, tm.StateApproved
			}
			sl := &slot{g: g}
			for _, o := range byKey[g.key()] {
				if !used[o.ID] && o.Source == g.Source && o.fixed == g.fixed {
					used[o.ID], sl.from, sl.same = true, o, true
					break
				}
			}
			slots = append(slots, sl)
		}
	}
	loose := map[string][]*Segment{}
	for _, o := range old {
		if !used[o.ID] && !o.fixed && o.Target != "" && o.Before == "" {
			loose[o.Source] = append(loose[o.Source], o)
		}
	}
	for _, sl := range slots {
		if sl.from == nil && !sl.g.fixed && len(loose[sl.g.Source]) > 0 {
			o := loose[sl.g.Source][0]
			loose[sl.g.Source] = loose[sl.g.Source][1:]
			used[o.ID], sl.from, sl.same = true, o, true
		}
	}
	for _, sl := range slots {
		if sl.from != nil || sl.g.fixed {
			continue
		}
		for _, o := range byKey[sl.g.key()] {
			if !used[o.ID] && !o.fixed {
				used[o.ID], sl.from = true, o
				break
			}
		}
	}
	var put []*Segment
	var gone []string
	near := ""
	for _, sl := range slots {
		if sl.from != nil && sl.from.Share != "" {
			near = sl.from.Share
			break
		}
	}
	for _, sl := range slots {
		g, o := sl.g, sl.from
		if o != nil && o.Share != "" {
			near = o.Share
		}
		g.words, _ = tm.Size(g.Source, j.Src)
		if o == nil {
			g.ID, g.Share = ids.New(), near
			if seed, ok := seeds[g.Block]; ok {
				g.ref = seed.ID
				g.Note, g.Locked = clip(seed.Note, maxNote), seed.Locked
				withCodes(g.Tags, seed.codes)
				if seed.Target != "" {
					g.Target, g.State, g.Origin, g.Score = seed.Target, seed.State, tm.OriginImport, seed.Score
				}
			}
			put = append(put, g)
			out.keys[g.key()] = true
			if !g.fixed {
				out.changed++
			}
			continue
		}
		if sl.same {
			carry(o.Tags, g.Tags)
		}
		moved := o.key() != g.key()
		if moved {
			out.keys[o.key()], out.keys[g.key()] = true, true
		}
		if sl.same && !moved && o.pos == g.pos && o.after == g.after && sameTags(o.Tags, g.Tags) {
			continue
		}
		n := *o
		n.Block, n.Part, n.pos, n.after, n.Tags, n.words = g.Block, g.Part, g.pos, g.after, g.Tags, g.words
		if !sl.same || o.after != g.after || !sameTags(o.Tags, g.Tags) {
			out.keys[g.key()] = true
			out.fresh[g.key()] = out.fresh[g.key()] || !sameTags(o.Tags, g.Tags)
		}
		if !sl.same {
			out.changed++
			n.UpdatedAt = now
			n.Source = g.Source
			switch {
			case o.Target == "":
				n.Before = ""
			case o.Before == g.Source:
				n.Before, n.State = "", tm.StateTranslated
			default:
				if o.Before == "" {
					n.Before = o.Source
				}
				n.State = tm.StateNew
			}
		}
		put = append(put, &n)
	}
	for _, o := range old {
		if !used[o.ID] {
			gone = append(gone, o.ID)
			out.keys[o.key()] = true
		}
	}
	if len(put) == 0 && len(gone) == 0 {
		return out, nil
	}
	return out, s.Store.Tx(ctx, func(tx *sql.Tx) error {
		for _, id := range gone {
			if _, err := tx.ExecContext(ctx, "DELETE FROM translation_segments WHERE id = ?", id); err != nil {
				return err
			}
		}
		for _, g := range put {
			if err := insertSegment(ctx, tx, g); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) first(ctx context.Context, p *policy.Principal, j *Job, d *document, m *page.Meta, nodes []*doc.Node, seeds map[string]seed) error {
	defer s.hold(d.id)()
	if s.level(ctx, p, d.target) < page.LevelEdit {
		for k, x := range seeds {
			if x.State == tm.StateReviewed || x.State == tm.StateApproved {
				x.State = tm.StateTranslated
				seeds[k] = x
			}
		}
	}
	if _, err := s.reconcile(ctx, j, d, m, nodes, seeds); err != nil {
		return err
	}
	if err := s.mark(ctx, j, d, nil); err != nil {
		return err
	}
	if len(seeds) == 0 {
		return nil
	}
	_, err := s.writePage(ctx, p, j, d, nil, how{})
	return err
}

func texts(list []*Segment, src, tgt string) (map[string][]doc.Run, []string, map[string]bool) {
	groups := map[string][]part{}
	var order []string
	filled := map[string]bool{}
	for _, g := range list {
		k := g.key()
		if _, ok := groups[k]; !ok {
			order = append(order, k)
		}
		text := g.Target
		if text == "" {
			text = g.Source
		} else if !g.fixed {
			filled[k] = true
		}
		groups[k] = append(groups[k], part{text: text, tags: g.Tags, after: g.after})
	}
	out := map[string][]doc.Run{}
	for k, x := range groups {
		to := tgt
		if !filled[k] {
			to = src
		}
		out[k] = compose(x, src, to)
	}
	return out, order, filled
}

type how struct {
	agent *doc.Agent
	fresh map[string]bool
	over  map[string]bool
	bare  map[string][]doc.Run
}

func (s *Service) writePage(ctx context.Context, p *policy.Principal, j *Job, d *document, keys map[string]bool, by how) (string, error) {
	list, err := s.rows(ctx, d)
	if err != nil {
		return "", err
	}
	base, err := s.written(ctx, d)
	if err != nil {
		return "", err
	}
	said := speak(list, j.Src, d.lang)
	for k := range keys {
		if runs, ok := by.bare[k]; ok && said.runs[k] == nil {
			said.runs[k], said.order = runs, append(said.order, k)
		}
	}
	put := map[string]sums{}
	var edits []doc.TextEdit
	var at []string
	var meta page.UpdateInput
	for _, k := range said.order {
		if keys != nil && !keys[k] {
			continue
		}
		block, pt, _ := strings.Cut(k, "|")
		if block != "" {
			ed := doc.TextEdit{Block: block, Part: pt, Runs: said.runs[k], Keep: !by.fresh[k]}
			if pt != "" && pt != doc.TitlePart {
				ed.Runs, ed.Text = nil, plain(said.runs[k])
			}
			if !by.over[k] {
				last := base[k].page
				ed.Expect = &last
			}
			edits, at = append(edits, ed), append(at, k)
			continue
		}
		text := plain(said.runs[k])
		if pt == "title" {
			meta.Title = &text
		} else {
			meta.Description = &text
		}
	}
	status := PageWritten
	if len(edits) > 0 {
		res, err := s.Docs.SetTexts(ctx, p, d.target, edits, by.agent)
		if err != nil {
			return "", err
		}
		if len(res.Missing) > 0 {
			status = PageMissing
		}
		if len(res.Busy) > 0 {
			status = PageBusy
		}
		if len(res.Kept) > 0 {
			status = PageKept
		}
		for i, sum := range res.Sums {
			if sum != "" {
				put[at[i]] = sums{sum, doc.TextSum(said.runs[at[i]])}
			}
		}
	}
	if meta.Title != nil || meta.Description != nil {
		now, err := s.Pages.Load(ctx, d.target)
		if err != nil {
			return "", err
		}
		same := func(k, have string, want **string) {
			if *want == nil {
				return
			}
			old, sum := doc.TextSum([]doc.Run{{Text: have}}), doc.TextSum([]doc.Run{{Text: **want}})
			if old != sum && !by.over[k] && base[k].page != old {
				status, *want = PageKept, nil
				return
			}
			put[k] = sums{sum, sum}
			if old == sum {
				*want = nil
			}
		}
		same("|title", now.Title, &meta.Title)
		same("|description", now.Description, &meta.Description)
		if meta.Title != nil || meta.Description != nil {
			if _, err := s.Pages.Update(ctx, p, d.target, meta); err != nil {
				return "", err
			}
		}
	}
	return status, s.wrote(ctx, d, put)
}

func (s *Service) restructure(ctx context.Context, p *policy.Principal, j *Job, d *document, nodes []*doc.Node, kept map[string]bool) error {
	next := outline(nodes)
	if reflect.DeepEqual(next, d.outline) || (len(next) == 0 && len(d.outline) == 0) {
		return nil
	}
	held, err := s.holding(ctx, d, kept)
	if err != nil {
		return err
	}
	made := map[string]bool{}
	if _, err := s.Pages.CanWrite(ctx, p, d.target); err != nil {
		return err
	}
	list, err := s.rows(ctx, d)
	if err != nil {
		return err
	}
	runs, _, _ := texts(list, j.Src, d.lang)
	was := map[string]string{}
	var cur, gone []string
	fresh := map[string]bool{}
	for _, m := range next {
		fresh[m.ID] = true
	}
	try := func(ed doc.Edit) bool {
		_, err := s.Docs.Apply(ctx, p, d.target, []doc.Edit{ed}, nil)
		var api *httpx.APIError
		if err != nil && !(errors.As(err, &api) && api.Status == http.StatusNotFound) {
			s.Log.Info("translation: a block did not follow its source", "page", d.target, "op", ed.Op, "err", err)
		}
		return err == nil
	}
	for _, m := range d.outline {
		if !fresh[m.ID] {
			gone = append(gone, m.ID)
			continue
		}
		was[m.ID] = m.Sum
		cur = append(cur, m.ID)
	}
	byID := map[string]*doc.Node{}
	for _, n := range nodes {
		byID[attr(n, "id")] = n
	}
	for i, m := range next {
		place := func(op string) bool {
			ed := doc.Edit{Op: op, Where: "start"}
			if op == "insert" {
				ed.Nodes = []*doc.Node{render(byID[m.ID], "", runs)}
			} else {
				ed.Block = m.ID
			}
			for k := i - 1; k >= 0; k-- {
				ed.Where, ed.Anchor = "after", next[k].ID
				if try(ed) {
					return true
				}
			}
			ed.Where, ed.Anchor = "start", ""
			return try(ed)
		}
		sum, had := was[m.ID]
		if !had {
			made[m.ID] = place("insert")
			cur = slices.Insert(cur, min(i, len(cur)), m.ID)
			continue
		}
		switch {
		case sum == m.Sum:
		case held[m.ID]:
			next[i].Sum = sum
		default:
			made[m.ID] = try(doc.Edit{Op: "replace", Block: m.ID, Nodes: []*doc.Node{render(byID[m.ID], "", runs)}}) || place("insert")
		}
		if at := slices.Index(cur, m.ID); at != i {
			cur = slices.Insert(slices.Delete(cur, at, at+1), min(i, len(cur)-1), m.ID)
			place("move")
		}
	}
	for _, id := range gone {
		if !held[id] {
			try(doc.Edit{Op: "delete", Block: id})
		}
	}
	if err := s.mark(ctx, j, d, made); err != nil {
		return err
	}
	raw, err := json.Marshal(next)
	if err != nil {
		return err
	}
	if _, err := s.Store.W.ExecContext(ctx, "UPDATE translation_docs SET outline = ? WHERE id = ?", string(raw), d.id); err != nil {
		return err
	}
	d.outline = next
	return nil
}

func (s *Service) follow(ctx context.Context, p *policy.Principal, j *Job, d *document) (int, error) {
	m, err := s.Pages.Load(ctx, d.source)
	if err != nil {
		return 0, err
	}
	nodes, err := s.Docs.PageNodes(ctx, d.source)
	if err != nil {
		return 0, err
	}
	back, err := s.takeBack(ctx, j, d, nil)
	if err != nil {
		return 0, err
	}
	got, err := s.reconcile(ctx, j, d, m, nodes, nil)
	if err != nil {
		return 0, err
	}
	if p == nil {
		return got.changed, nil
	}
	if err := s.restructure(ctx, p, j, d, nodes, back.kept); err != nil {
		return got.changed, err
	}
	if len(got.keys) > 0 {
		bare := blockTexts(nodes)
		bare["|description"] = []doc.Run{{Text: m.Description}}
		_, err = s.writePage(ctx, p, j, d, got.keys, how{fresh: got.fresh, bare: bare})
	}
	return got.changed, err
}

func (s *Service) touch(ids []string) {
	for _, id := range ids {
		var n int
		if err := s.Store.R.QueryRowContext(s.ctx, "SELECT COUNT(*) FROM translation_docs WHERE source_page = ? OR target_page = ?", id, id).Scan(&n); err != nil || n == 0 {
			continue
		}
		s.mu.Lock()
		if s.closed {
			s.mu.Unlock()
			return
		}
		if t := s.timers[id]; t != nil {
			t.Stop()
		}
		s.timers[id] = time.AfterFunc(syncDelay, func() {
			s.mu.Lock()
			delete(s.timers, id)
			s.mu.Unlock()
			s.background(func() {
				s.takeTyped(s.ctx, id)
				s.syncSource(s.ctx, id)
			})
		})
		s.mu.Unlock()
	}
}

func (s *Service) syncSource(ctx context.Context, pageID string) {
	rows, err := s.Store.R.QueryContext(ctx, "SELECT "+docColumns+" FROM translation_docs d WHERE d.source_page = ?", pageID)
	list, err := scanAll(rows, err, scanDoc)
	if err != nil {
		return
	}
	for _, d := range list {
		if err := s.syncDoc(ctx, d.id); err != nil && !hidden(err) && ctx.Err() == nil {
			s.Log.Warn("translation: following a source page", "page", pageID, "lang", d.lang, "err", err)
		}
	}
}

func (s *Service) reload(ctx context.Context, id string) (*document, error) {
	rows, err := s.Store.R.QueryContext(ctx, "SELECT "+docColumns+" FROM translation_docs d WHERE d.id = ?", id)
	list, err := scanAll(rows, err, scanDoc)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, store.ErrNotFound
	}
	return list[0], nil
}

func (s *Service) syncDoc(ctx context.Context, id string) error {
	defer s.hold(id)()
	d, err := s.reload(ctx, id)
	if err != nil {
		return err
	}
	j, err := s.loadJob(ctx, d.job)
	if err != nil {
		return err
	}
	targets, err := s.targets(ctx, d.job)
	if err != nil {
		return err
	}
	var t *Target
	for _, x := range targets {
		if x.Lang == d.lang {
			t = x
		}
	}
	if t == nil {
		return store.ErrNotFound
	}
	var hand *policy.Principal
	for _, u := range []string{j.CreatedBy, t.Assignee, t.Reviewer} {
		if q := s.person(ctx, u); q != nil && s.level(ctx, q, d.source) >= page.LevelView && s.level(ctx, q, d.target) >= page.LevelContent {
			hand = q
			break
		}
	}
	changed, err := s.follow(ctx, hand, j, d)
	if err != nil {
		return err
	}
	if changed == 0 {
		return nil
	}
	if err := s.reopenShares(ctx, d.id); err != nil {
		return err
	}
	s.announce(ctx, d.target)
	if t.State != TargetReview && t.State != TargetApproved {
		return nil
	}
	if err := s.setState(ctx, d.job, d.lang, TargetTranslating); err != nil {
		return err
	}
	m, err := s.Pages.Load(ctx, d.source)
	if err != nil {
		return err
	}
	actor := s.person(ctx, m.UpdatedBy)
	if err := s.record(ctx, nil, actor, "reopened", j.WorkspaceID, d.target, fmt.Sprintf("%s %s: %d source segments changed", d.job, d.lang, changed)); err != nil {
		return err
	}
	if s.Notes != nil {
		s.Notes.FromTranslation(ctx, actor, "translation", d.target, fmt.Sprintf("%s: the source changed, %d segments to translate again", d.lang, changed), []string{t.Assignee, j.CreatedBy})
	}
	return nil
}

func (s *Service) setState(ctx context.Context, jobID, lang, state string) error {
	_, err := s.Store.W.ExecContext(ctx, "UPDATE translation_targets SET state = ?, updated_at = ? WHERE job_id = ? AND lang = ? AND state != ?", state, store.NowMS(), jobID, lang, state)
	return err
}

func (s *Service) Refresh(ctx context.Context, p *policy.Principal, jobID, lang string) (*Job, error) {
	j, t, err := s.target(ctx, p, jobID, lang)
	if err != nil {
		return nil, err
	}
	if !t.CanEdit || !p.CanWrite() {
		return nil, httpx.ErrForbidden
	}
	for _, d := range t.docs {
		if err := s.settle(ctx, p, j, d); err != nil {
			return nil, err
		}
	}
	return s.Job(ctx, p, jobID)
}

func (s *Service) settle(ctx context.Context, p *policy.Principal, j *Job, d *document) error {
	defer s.hold(d.id)()
	now, err := s.reload(ctx, d.id)
	if err != nil {
		return err
	}
	if _, err := s.follow(ctx, p, j, now); err != nil {
		return err
	}
	_, err = s.writePage(ctx, p, j, now, nil, how{})
	return err
}

type SegmentQuery struct {
	From   int
	Count  int
	State  string
	Text   string
	PageID string
}

func (s *Service) Segments(ctx context.Context, p *policy.Principal, jobID, lang string, in SegmentQuery) ([]*Segment, int, error) {
	_, t, err := s.target(ctx, p, jobID, lang)
	if err != nil {
		return nil, 0, err
	}
	in.From = max(in.From, 0)
	if in.Count <= 0 || in.Count > 500 {
		in.Count = 100
	}
	out, total := []*Segment{}, 0
	needle := strings.ToLower(strings.TrimSpace(in.Text))
	for _, d := range t.docs {
		if in.PageID != "" && in.PageID != d.source && in.PageID != d.target {
			continue
		}
		list, err := s.rows(ctx, d)
		if err != nil {
			return nil, 0, err
		}
		for _, g := range list {
			if g.fixed || (in.State == "changed" && !g.Changed) || (in.State != "" && in.State != "changed" && g.State != in.State) {
				continue
			}
			if needle != "" && !strings.Contains(strings.ToLower(g.Source), needle) && !strings.Contains(strings.ToLower(g.Target), needle) {
				continue
			}
			if total >= in.From && len(out) < in.Count {
				out = append(out, g)
			}
			total++
		}
	}
	return out, total, nil
}

type SegmentEdit struct {
	ID        string  `json:"id"`
	Target    *string `json:"target"`
	State     *string `json:"state"`
	Note      *string `json:"note"`
	Locked    *bool   `json:"locked"`
	Solo      *bool   `json:"solo"`
	UpdatedAt int64   `json:"updated_at"`
	Replace   bool    `json:"replace"`

	origin string
	score  float64
}

type EditResult struct {
	Segments []*Segment `json:"segments"`
	Page     string     `json:"page"`
	Prior    []*Segment `json:"-"`

	Filled      []*Segment `json:"filled"`
	FilledPrior []*Segment `json:"-"`
}

var states = map[string]bool{tm.StateNew: true, tm.StateDraft: true, tm.StateTranslated: true, tm.StateReviewed: true, tm.StateApproved: true}

func changedNow(id string) error {
	return httpx.Fail(http.StatusConflict, "segment_changed", "someone changed this segment; read it again").With("id", id)
}

func changeSegment(g *Segment, ed SegmentEdit, approver bool, p *policy.Principal) error {
	if g.fixed {
		return policy.ErrHidden
	}
	if ed.UpdatedAt > 0 && ed.UpdatedAt != g.UpdatedAt {
		return changedNow(g.ID)
	}
	if ed.Locked != nil {
		g.Locked = *ed.Locked
	}
	if ed.Solo != nil {
		g.Solo = *ed.Solo
	}
	if ed.Note != nil {
		n, err := cleanNote(*ed.Note)
		if err != nil {
			return err
		}
		g.Note = n
	}
	if ed.Target != nil || ed.State != nil {
		if g.Locked {
			return httpx.Fail(http.StatusConflict, "segment_locked", "this segment is locked").With("id", g.ID)
		}
		if g.State == tm.StateApproved && !approver {
			return httpx.Fail(http.StatusForbidden, "segment_approved", "this segment is approved; a reviewer can change it").With("id", g.ID)
		}
	}
	if ed.Target != nil {
		text := strings.ReplaceAll(strings.ToValidUTF8(*ed.Target, ""), "\x00", "")
		if utf8.RuneCountInString(text) > maxTarget {
			return bad("too_long", "a translation can be up to 100000 characters")
		}
		if strings.TrimSpace(text) == "" {
			text = ""
		}
		if text != g.Target || ed.State == nil {
			g.Target, g.Origin, g.Score, g.Before, g.State = text, tm.OriginPerson, 0, "", tm.StateTranslated
			if ed.origin != "" {
				g.Origin, g.Score = ed.origin, ed.score
			}
			if text == "" {
				g.State, g.Origin = tm.StateNew, ""
			}
		}
	}
	if ed.State != nil {
		if !states[*ed.State] {
			return bad("bad_state", "a segment is new, draft, translated, reviewed or approved")
		}
		if (*ed.State == tm.StateReviewed || *ed.State == tm.StateApproved) && !approver {
			return httpx.Fail(http.StatusForbidden, "not_reviewer", "only the reviewer or a person who can edit the page can review and approve")
		}
		if *ed.State != tm.StateNew && g.Target == "" {
			return httpx.Fail(http.StatusConflict, "empty_segment", "this segment has no translation yet").With("id", g.ID)
		}
		g.State = *ed.State
		if g.State != tm.StateNew && g.State != tm.StateDraft {
			g.Before = ""
		}
	}
	g.Changed = g.Before != ""
	g.UpdatedAt = max(store.NowMS(), g.UpdatedAt+1)
	g.UpdatedBy = p.UserID
	return nil
}

func (s *Service) Edit(ctx context.Context, p *policy.Principal, jobID, lang string, edits []SegmentEdit, agent *doc.Agent) (*EditResult, error) {
	if len(edits) == 0 {
		return nil, bad("bad_edit", "name at least one segment")
	}
	if len(edits) > maxBatch {
		return nil, bad("too_many", fmt.Sprintf("up to %d segments per call", maxBatch))
	}
	j, t, err := s.target(ctx, p, jobID, lang)
	if err != nil {
		return nil, err
	}
	out := &EditResult{Segments: []*Segment{}, Page: PageWritten}
	left := map[string]SegmentEdit{}
	for _, ed := range edits {
		if _, twice := left[ed.ID]; twice {
			return nil, bad("bad_edit", "a segment can be named once per call")
		}
		left[ed.ID] = ed
	}
	type plan struct {
		d       *document
		release func()
		next    []*Segment
		keys    map[string]bool
		over    map[string]bool
	}
	var plans []*plan
	defer func() {
		for _, x := range plans {
			x.release()
		}
	}()
	for _, d := range t.docs {
		if len(left) == 0 {
			break
		}
		x := &plan{d: d, release: s.hold(d.id), keys: map[string]bool{}, over: map[string]bool{}}
		plans = append(plans, x)
		list, err := s.rows(ctx, d)
		if err != nil {
			return nil, err
		}
		named := map[string]bool{}
		for _, g := range list {
			if ed, ok := left[g.ID]; ok && (ed.Target != nil || ed.State != nil) {
				named[g.key()] = true
				x.over[g.key()] = x.over[g.key()] || ed.Replace
			}
		}
		if len(named) > 0 && d.tgt >= page.LevelContent {
			back, err := s.takeBack(ctx, j, d, named)
			if err != nil {
				return nil, err
			}
			if len(back.taken) > 0 {
				if list, err = s.rows(ctx, d); err != nil {
					return nil, err
				}
				for _, g := range list {
					if ed, ok := left[g.ID]; ok && back.taken[g.ID] && (ed.Target != nil || ed.State != nil) {
						return nil, changedNow(g.ID)
					}
				}
			}
		}
		for _, g := range list {
			ed, ok := left[g.ID]
			if !ok {
				continue
			}
			delete(left, g.ID)
			if d.tgt < page.LevelContent {
				return nil, httpx.ErrForbidden
			}
			if t.shut(g, p.UserID) && (ed.Target != nil || ed.State != nil || ed.Locked != nil || ed.Solo != nil) {
				return nil, s.notYours(ctx, t, g)
			}
			before := *g
			if err := changeSegment(g, ed, s.approver(p, t, d), p); err != nil {
				return nil, err
			}
			out.Prior = append(out.Prior, &before)
			out.Segments = append(out.Segments, g)
			x.next = append(x.next, g)
			if before.Target != g.Target || ed.Replace {
				x.keys[g.key()] = true
			}
		}
	}
	if len(left) > 0 {
		return nil, policy.ErrHidden
	}
	for _, x := range plans {
		if len(x.next) > 0 {
			if _, err := s.Pages.CanWrite(ctx, p, x.d.target); err != nil {
				return nil, err
			}
		}
	}
	err = s.Store.Tx(ctx, func(tx *sql.Tx) error {
		for _, x := range plans {
			for _, g := range x.next {
				if err := insertSegment(ctx, tx, g); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	was := map[string]string{}
	for _, g := range out.Prior {
		was[g.ID] = g.State
	}
	touched := false
	for _, x := range plans {
		var fed []*Segment
		for _, g := range x.next {
			if g.State == tm.StateApproved && was[g.ID] != tm.StateApproved {
				fed = append(fed, g)
			}
		}
		if len(x.keys) > 0 {
			touched = true
			status, err := s.writePage(ctx, p, j, x.d, x.keys, how{agent: agent, over: x.over})
			if err != nil {
				return nil, err
			}
			if status != PageWritten {
				out.Page = status
			}
		}
		if len(fed) > 0 {
			if err := s.approved(ctx, p, j, x.d, fed); err != nil {
				return nil, err
			}
		}
		if len(x.next) > 0 {
			s.announce(ctx, x.d.target)
		}
	}
	if touched && (t.State == TargetNew || t.State == TargetApproved) {
		err = s.setState(ctx, j.ID, t.Lang, TargetTranslating)
	}
	return out, err
}

func (s *Service) Restore(ctx context.Context, p *policy.Principal, jobID, lang string, prior []*Segment, wrote map[string]int64) error {
	j, t, err := s.target(ctx, p, jobID, lang)
	if err != nil {
		return err
	}
	if !t.CanEdit || !p.CanWrite() {
		return httpx.ErrForbidden
	}
	byID := map[string]*Segment{}
	for _, g := range prior {
		byID[g.ID] = g
	}
	for _, d := range t.docs {
		err := func() error {
			defer s.hold(d.id)()
			if _, err := s.takeBack(ctx, j, d, nil); err != nil {
				return err
			}
			list, err := s.rows(ctx, d)
			if err != nil {
				return err
			}
			keys := map[string]bool{}
			err = s.Store.Tx(ctx, func(tx *sql.Tx) error {
				for _, g := range list {
					o := byID[g.ID]
					if o == nil || o.Source != g.Source || t.shut(g, p.UserID) || (g.UpdatedBy != "" && g.UpdatedBy != p.UserID) {
						continue
					}
					if at, known := wrote[g.ID]; (known && at != g.UpdatedAt) || (wrote == nil && g.Target != o.Target && g.Origin == tm.OriginPerson) {
						continue
					}
					if o.Target == g.Target && o.State == g.State && o.Note == g.Note && o.Locked == g.Locked {
						continue
					}
					if (o.State == tm.StateApproved || g.State == tm.StateApproved) && !s.approver(p, t, d) {
						return httpx.ErrForbidden
					}
					g.Target, g.State, g.Origin, g.Score, g.Note, g.Locked, g.Before = o.Target, o.State, o.Origin, o.Score, o.Note, o.Locked, o.Before
					g.UpdatedAt, g.UpdatedBy = max(store.NowMS(), g.UpdatedAt+1), p.UserID
					keys[g.key()] = true
					if err := insertSegment(ctx, tx, g); err != nil {
						return err
					}
				}
				return nil
			})
			if err != nil || len(keys) == 0 {
				return err
			}
			_, err = s.writePage(ctx, p, j, d, keys, how{})
			s.announce(ctx, d.target)
			return err
		}()
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) Approve(ctx context.Context, p *policy.Principal, jobID, lang string, list []string) (int, error) {
	j, t, err := s.target(ctx, p, jobID, lang)
	if err != nil {
		return 0, err
	}
	want := map[string]bool{}
	for _, id := range list {
		want[id] = true
	}
	if len(list) == 0 {
		want = nil
	}
	n := 0
	for _, d := range t.docs {
		if !s.approver(p, t, d) {
			return n, httpx.Fail(http.StatusForbidden, "not_reviewer", "only the reviewer or a person who can edit the page can review and approve")
		}
	}
	if err := s.gate(ctx, p, j, t, want, nil); err != nil {
		return 0, err
	}
	for _, d := range t.docs {
		k, err := s.approve(ctx, p, j, d, want)
		if err != nil {
			return n, err
		}
		n += k
	}
	return n, nil
}

func (s *Service) approve(ctx context.Context, p *policy.Principal, j *Job, d *document, want map[string]bool) (int, error) {
	defer s.hold(d.id)()
	back, err := s.takeBack(ctx, j, d, nil)
	if err != nil {
		return 0, err
	}
	list, err := s.rows(ctx, d)
	if err != nil {
		return 0, err
	}
	var next []*Segment
	for _, g := range list {
		if back.taken[g.ID] || g.fixed || g.Locked || g.Target == "" || g.State == tm.StateApproved || (want != nil && !want[g.ID]) {
			continue
		}
		if want == nil && g.State != tm.StateTranslated && g.State != tm.StateReviewed {
			continue
		}
		g.State, g.Before, g.Changed = tm.StateApproved, "", false
		g.UpdatedAt, g.UpdatedBy = max(store.NowMS(), g.UpdatedAt+1), p.UserID
		next = append(next, g)
	}
	if len(next) == 0 {
		return 0, nil
	}
	err = s.Store.Tx(ctx, func(tx *sql.Tx) error {
		for _, g := range next {
			if err := insertSegment(ctx, tx, g); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	s.announce(ctx, d.target)
	return len(next), s.approved(ctx, p, j, d, next)
}

func (s *Service) shared(ctx context.Context, j *Job, d *document) bool {
	for _, id := range []string{d.source, d.target} {
		m, err := s.Pages.Load(ctx, id)
		if err != nil || m.WorkspaceID != j.WorkspaceID {
			return false
		}
		if j.ShareMemory {
			continue
		}
		if scope, _, err := s.Pages.Readers(ctx, m); err != nil || scope != "workspace" {
			return false
		}
	}
	return true
}

func neighbours(list []*Segment) map[string][2]string {
	out := map[string][2]string{}
	var prev *Segment
	for _, g := range list {
		if g.fixed {
			continue
		}
		var me [2]string
		if prev != nil {
			me[0] = prev.Source
			before := out[prev.ID]
			before[1] = g.Source
			out[prev.ID] = before
		}
		out[g.ID] = me
		prev = g
	}
	return out
}

func (s *Service) approved(ctx context.Context, p *policy.Principal, j *Job, d *document, list []*Segment) error {
	fed := 0
	name := j.named
	if m, err := s.Pages.Load(ctx, d.source); err == nil {
		name = m.Title
	}
	if s.shared(ctx, j, d) && s.member(ctx, p, j.WorkspaceID) {
		all, err := s.rows(ctx, d)
		if err != nil {
			return err
		}
		near := neighbours(all)
		for _, g := range list {
			n := near[g.ID]
			err := s.tm.Add(ctx, j.WorkspaceID, tm.Entry{Source: g.Source, Target: g.Target, Src: j.Src, Tgt: d.lang, Meta: tm.Meta{Who: p.Name, When: time.Now().UTC().Format("2006-01-02T15:04:05Z"), Document: name, Note: g.Note, Before: n[0], After: n[1]}})
			if err != nil {
				s.Log.Warn("translation: memory", "job", j.ID, "segment", g.ID, "err", err)
				continue
			}
			fed++
		}
	}
	return s.record(ctx, nil, p, "approve", j.WorkspaceID, d.target, fmt.Sprintf("%s %s: %d segments, %d to memory", j.ID, d.lang, len(list), fed))
}

type Matches struct {
	Matches []tm.Match   `json:"matches"`
	Terms   []tm.TermHit `json:"terms"`
}

func (s *Service) Matches(ctx context.Context, p *policy.Principal, jobID, lang, segmentID string) (*Matches, error) {
	j, t, err := s.target(ctx, p, jobID, lang)
	if err != nil {
		return nil, err
	}
	out := &Matches{Matches: []tm.Match{}, Terms: []tm.TermHit{}}
	for _, d := range t.docs {
		list, err := s.rows(ctx, d)
		if err != nil {
			return nil, err
		}
		for _, g := range list {
			if g.ID != segmentID || g.fixed {
				continue
			}
			if !s.member(ctx, p, j.WorkspaceID) {
				return out, nil
			}
			n := neighbours(list)[g.ID]
			got, err := s.tm.Lookup(ctx, j.WorkspaceID, g.Source, j.Src, t.Lang, n[0], n[1], 10)
			if err != nil {
				return nil, err
			}
			terms, err := s.tm.TermFind(ctx, j.WorkspaceID, g.Source, j.Src, t.Lang)
			if err != nil {
				return nil, err
			}
			out.Matches, out.Terms = append(out.Matches, got...), append(out.Terms, terms...)
			return out, nil
		}
	}
	return nil, policy.ErrHidden
}

func (s *Service) terms(ctx context.Context, p *policy.Principal, j *Job, lang string) ([]tm.Term, error) {
	if !s.member(ctx, p, j.WorkspaceID) {
		return nil, nil
	}
	var out []tm.Term
	for {
		list, err := s.tm.TermList(ctx, j.WorkspaceID, tm.TermQuery{Src: j.Src, Tgt: lang, Limit: 500, Offset: len(out)})
		if err != nil {
			return nil, err
		}
		out = append(out, list...)
		if len(list) < 500 || len(out) >= 20000 {
			return out, nil
		}
	}
}
