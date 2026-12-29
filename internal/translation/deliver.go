package translation

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/nodemode-ai/form.md/internal/doc"
	"github.com/nodemode-ai/form.md/internal/page"
	"github.com/nodemode-ai/form.md/internal/policy"
	"github.com/nodemode-ai/form.md/internal/translation/carrier"
)

const maxPictures = 96 << 20

type Delivery struct {
	Name     string   `json:"name"`
	Format   string   `json:"format"`
	Original bool     `json:"original"`
	Layout   bool     `json:"layout"`
	Open     int      `json:"open"`
	Changed  int      `json:"changed"`
	Extra    int      `json:"extra"`
	LeftOut  []string `json:"left_out"`
	Notes    []string `json:"notes"`

	data []byte
}

func carrierErr(err error) error {
	if errors.Is(err, carrier.ErrLocked) {
		return bad("locked_file", err.Error())
	}
	return bad("bad_file", err.Error())
}

func marksOut(m map[string]string) map[string]any {
	out := map[string]any{}
	for k, v := range m {
		if k == "link" {
			out[k] = map[string]any{"href": v}
		} else {
			out[k] = map[string]any{}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func marksIn(m map[string]any) map[string]string {
	out := map[string]string{}
	for k, v := range m {
		k, _, _ = strings.Cut(k, "--")
		switch k {
		case "strong", "em", "underline", "strike", "code":
			out[k] = "1"
		case "link":
			if x, ok := v.(map[string]any); ok {
				if h, _ := x["href"].(string); h != "" {
					out[k] = h
				}
			}
		}
	}
	return out
}

func runsIn(runs []doc.Run) []carrier.Run {
	var out []carrier.Run
	for _, r := range runs {
		switch {
		case r.Atom == nil:
			if r.Text != "" {
				out = append(out, carrier.Run{Text: r.Text, Marks: marksIn(r.Marks)})
			}
		case r.Atom.Name == "hard_break":
			out = append(out, carrier.Run{Break: true})
		case r.Atom.Name == "math_inline":
			out = append(out, carrier.Run{Math: true, Text: attr(r.Atom, "tex")})
		default:
			for _, k := range []string{"text", "label", "ref"} {
				if v := attr(r.Atom, k); v != "" {
					out = append(out, carrier.Run{Text: v})
					break
				}
			}
		}
	}
	return out
}

func (s *Service) pageOfFile(ctx context.Context, p *policy.Principal, in ImportInput, f *carrier.File) (string, []string, error) {
	m, err := s.Pages.Create(ctx, p, page.CreateInput{WorkspaceID: in.WorkspaceID, ParentID: in.ParentID, Title: clip(strings.TrimSuffix(in.Name, path.Ext(in.Name)), page.MaxTitle)})
	if err != nil {
		return "", nil, err
	}
	nodes := make([]*doc.Node, 0, len(f.Units))
	blocks := make([]string, 0, len(f.Units))
	for _, u := range f.Units {
		n := &doc.Node{Name: "paragraph", Attrs: map[string]any{"id": doc.NewBlockID()}}
		if u.Level > 0 {
			n.Name, n.Attrs["level"] = "heading", u.Level
		}
		runs, _ := u.Runs()
		for _, r := range runs {
			if r.Break {
				n.Runs = append(n.Runs, doc.Run{Atom: &doc.Node{Name: "hard_break"}})
			} else {
				n.Runs = append(n.Runs, doc.Run{Text: r.Text, Marks: marksOut(r.Marks)})
			}
		}
		nodes = append(nodes, n)
		blocks = append(blocks, attr(n, "id"))
	}
	return m.ID, blocks, s.begin(ctx, p, m.ID, nodes)
}

func (s *Service) keepFile(ctx context.Context, jobID, name, origin, format string, blocks []string, data []byte) error {
	b, err := json.Marshal(blocks)
	if err != nil {
		return err
	}
	_, err = s.Store.W.ExecContext(ctx, "INSERT INTO translation_files (job_id, name, format, blocks, data, origin) VALUES (?, ?, ?, ?, ?, ?)", jobID, name, format, string(b), data, origin)
	return err
}

func (s *Service) keptName(ctx context.Context, jobID string) (string, string) {
	var name, origin string
	_ = s.Store.R.QueryRowContext(ctx, "SELECT name, origin FROM translation_files WHERE job_id = ?", jobID).Scan(&name, &origin)
	return cmp.Or(origin, name), extension(name)
}

func (s *Service) Deliver(ctx context.Context, p *policy.Principal, jobID, lang, format string) (*Delivery, error) {
	j, t, err := s.target(ctx, p, jobID, lang)
	if err != nil {
		return nil, err
	}
	var name, origin, kind, list string
	var data []byte
	err = s.Store.R.QueryRowContext(ctx, "SELECT name, origin, format, blocks, data FROM translation_files WHERE job_id = ?", j.ID).Scan(&name, &origin, &kind, &list, &data)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	ext := extension(name)
	if format == kind {
		format = ext
	}
	format = wanted(format, ext, extension(origin), s.converts())
	d := &Delivery{Format: format, LeftOut: []string{}, Notes: []string{}}
	stem := j.Title
	d.Name = clip(fileSafe(stem), 100) + " (" + t.Lang + ")." + format
	var blocks []string
	if data != nil && json.Unmarshal([]byte(list), &blocks) != nil {
		return nil, carrierErr(carrier.ErrFile)
	}
	same := data != nil && format == ext
	if !same && !slices.Contains(delivers, format) {
		return nil, bad("bad_format", "a translation is delivered as "+strings.Join(delivers, ", "))
	}
	switch {
	case same:
		d.Original = origin == ""
		err = s.intoOriginal(ctx, j, t, d, name, data, blocks)
	case data != nil && slices.Contains(convertsIn, ext) && (format == "pdf" || s.converts()):
		if err = s.intoOriginal(ctx, j, t, d, name, data, blocks); err == nil {
			d.Layout = true
			err = s.reshape(ctx, d, name, t.Lang)
		}
	case format == "pdf":
		err = s.asPDF(ctx, p, t, d, name, data, blocks)
	default:
		err = s.asNew(ctx, p, t, d, name, data, blocks)
	}
	if err != nil {
		return nil, err
	}
	return d, nil
}

func fileSafe(name string) string {
	name = strings.Map(func(r rune) rune {
		if r < 0x20 || strings.ContainsRune(`/\:*?"<>|`, r) {
			return ' '
		}
		return r
	}, name)
	if name = strings.Trim(strings.Join(strings.Fields(name), " "), ". "); name == "" {
		return "translation"
	}
	return name
}

func (s *Service) intoOriginal(ctx context.Context, j *Job, t *Target, d *Delivery, name string, data []byte, blocks []string) error {
	f, err := carrier.Open(name, data)
	if err != nil {
		return carrierErr(err)
	}
	at := map[string]int{}
	for i, id := range blocks {
		at[id] = i
	}
	out := map[int][]carrier.Piece{}
	for _, x := range t.docs {
		list, err := s.rows(ctx, x)
		if err != nil {
			return err
		}
		runs, order, filled := texts(list, j.Src, t.Lang)
		extra := map[string]bool{}
		for _, g := range list {
			if _, ok := at[g.Block]; !g.fixed && g.Block != "" && !ok {
				extra[g.Block] = true
			}
			if !g.fixed && g.Target == "" && g.Block != "" {
				d.Open++
			}
		}
		d.Extra += len(extra)
		for _, k := range order {
			block, part, _ := strings.Cut(k, "|")
			i, ok := at[block]
			if !ok || part != "" || !filled[k] || i >= len(f.Units) {
				continue
			}
			pieces, lost := f.Units[i].Pieces(runsIn(runs[k]))
			if len(pieces) == 0 {
				continue
			}
			if lost > 0 {
				d.Changed++
			}
			out[i] = pieces
		}
	}
	if d.data, err = f.Save(out, t.Lang); err != nil {
		return carrierErr(err)
	}
	return nil
}

type builder struct {
	s     *Service
	ctx   context.Context
	p     *policy.Principal
	out   []carrier.Block
	left  map[string]bool
	units map[string]*carrier.Unit
	bytes int64
}

func (b *builder) runs(n *doc.Node) []carrier.Run {
	runs := runsIn(n.Runs)
	u := b.units[attr(n, "id")]
	if u == nil {
		return runs
	}
	pieces, _ := u.Pieces(runs)
	runs, left := u.Shown(pieces)
	for _, x := range left {
		b.left[x] = true
	}
	return runs
}

func whole(n *doc.Node, key string) int {
	switch v := n.Attrs[key].(type) {
	case float64:
		return int(v)
	case int64:
		return int(v)
	case int:
		return v
	case string:
		i, _ := strconv.Atoi(v)
		return i
	}
	return 0
}

func (b *builder) picture(n *doc.Node) *carrier.Picture {
	id, kept := strings.CutPrefix(attr(n, "src"), "f:")
	if !kept || b.s.Open == nil || b.bytes > maxPictures {
		return nil
	}
	f, r, err := b.s.Open(b.ctx, b.p, id)
	if err != nil {
		return nil
	}
	defer r.Close()
	switch f.Mime {
	case "image/png", "image/jpeg", "image/gif", "image/webp", "image/svg+xml":
	default:
		return nil
	}
	data, err := io.ReadAll(io.LimitReader(r, maxPictures))
	if err != nil {
		return nil
	}
	b.bytes += int64(len(data))
	w, h := f.W, f.H
	if w == 0 || h == 0 {
		w, h = whole(n, "w"), whole(n, "h")
	}
	return &carrier.Picture{Data: data, Type: f.Mime, Alt: attr(n, "alt"), W: w, H: h}
}

func (b *builder) cell(n *doc.Node) []carrier.Run {
	var out []carrier.Run
	var walk func(n *doc.Node)
	walk = func(n *doc.Node) {
		if runs := runsIn(n.Runs); len(runs) > 0 {
			if len(out) > 0 {
				out = append(out, carrier.Run{Break: true})
			}
			out = append(out, runs...)
		}
		for _, k := range n.Kids {
			walk(k)
		}
	}
	walk(n)
	return out
}

func (b *builder) add(kind string, runs []carrier.Run) {
	b.out = append(b.out, carrier.Block{Kind: kind, Runs: runs})
}

func (b *builder) walk(list []*doc.Node, level int, quote bool) {
	text := carrier.Para
	if quote {
		text = carrier.Quote
	}
	for _, n := range list {
		switch n.Name {
		case "paragraph", "toggle_title":
			b.add(text, b.runs(n))
		case "heading":
			b.out = append(b.out, carrier.Block{Kind: carrier.Head, Level: min(6, max(1, whole(n, "level"))), Runs: b.runs(n)})
		case "code_block":
			b.add(carrier.Code, runsIn(n.Runs))
		case "math_block":
			b.add(carrier.Para, []carrier.Run{{Math: true, Text: attr(n, "tex")}})
		case "horizontal_rule":
			b.add(carrier.Rule, nil)
		case "bullet_list", "ordered_list", "task_list":
			kind := map[string]string{"ordered_list": "number", "task_list": "check"}[n.Name]
			if kind == "" {
				kind = "bullet"
			}
			for i, it := range n.Kids {
				x := carrier.Block{Kind: carrier.Item, List: kind, Level: level}
				if kind == "check" {
					x.Checked, _ = it.Attrs["checked"].(bool)
				}
				if kind == "number" && i == 0 {
					x.Start = max(1, whole(n, "start"))
				}
				kids := it.Kids
				if len(kids) > 0 && len(kids[0].Kids) == 0 {
					x.Runs, kids = runsIn(kids[0].Runs), kids[1:]
				}
				b.out = append(b.out, x)
				b.walk(kids, level+1, quote)
			}
		case "table":
			var rows [][]carrier.Cell
			for _, r := range n.Kids {
				var row []carrier.Cell
				for _, c := range r.Kids {
					row = append(row, carrier.Cell{Runs: b.cell(c), Header: c.Name == "table_header", Span: whole(c, "colspan")})
				}
				rows = append(rows, row)
			}
			b.out = append(b.out, carrier.Block{Kind: carrier.Table, Rows: rows})
		case "image":
			if x := b.picture(n); x != nil {
				b.out = append(b.out, carrier.Block{Kind: carrier.Figure, Picture: x})
			} else {
				b.left["picture"] = true
			}
			if c := attr(n, "caption"); c != "" {
				b.add(text, []carrier.Run{{Text: c, Marks: map[string]string{"em": "1"}}})
			}
		case "bookmark", "embed":
			if u := attr(n, "url"); u != "" {
				name := attr(n, "title")
				if name == "" {
					name = u
				}
				b.add(text, []carrier.Run{{Text: name, Marks: map[string]string{"link": u}}})
			}
		case "toc", "breadcrumb":
		case "blockquote", "callout":
			b.walk(n.Kids, level, true)
		case "toggle", "columns", "column", "synced":
			b.walk(n.Kids, level, quote)
		default:
			if doc.IsTextblock(n.Name) {
				b.add(text, runsIn(n.Runs))
			} else {
				b.left[strings.ReplaceAll(n.Name, "_", " ")] = true
			}
		}
	}
}

func (s *Service) asNew(ctx context.Context, p *policy.Principal, t *Target, d *Delivery, name string, data []byte, blocks []string) error {
	b := &builder{s: s, ctx: ctx, p: p, left: map[string]bool{}, units: map[string]*carrier.Unit{}}
	if data != nil {
		if f, err := carrier.Open(name, data); err == nil {
			for i, id := range blocks {
				if i < len(f.Units) {
					b.units[id] = f.Units[i]
				}
			}
		}
	}
	paper := carrier.Paper{Lang: t.Lang, At: time.Now(), Author: s.nameOf(ctx, p.UserID)}
	for _, x := range t.docs {
		m, nodes, _, err := s.targetTexts(ctx, x)
		if err != nil {
			return err
		}
		list, err := s.rows(ctx, x)
		if err != nil {
			return err
		}
		for _, g := range list {
			if !g.fixed && g.Target == "" {
				d.Open++
			}
		}
		if paper.Title == "" {
			paper.Title = m.Title
		}
		if len(t.docs) > 1 {
			b.add(carrier.NewDoc, []carrier.Run{{Text: m.Title}})
		}
		if m.Title != "" && len(b.units) == 0 {
			b.out = append(b.out, carrier.Block{Kind: carrier.Head, Level: 1, Runs: []carrier.Run{{Text: m.Title}}})
		}
		b.walk(nodes, 0, false)
	}
	paper.Blocks = b.out
	var err error
	if d.data, err = carrier.Write(d.Format, paper); err != nil {
		return carrierErr(err)
	}
	for k := range b.left {
		d.LeftOut = append(d.LeftOut, k)
	}
	slices.Sort(d.LeftOut)
	return nil
}

func (s *Service) nameOf(ctx context.Context, userID string) string {
	var name string
	_ = s.Store.R.QueryRowContext(ctx, "SELECT name FROM users WHERE id = ?", userID).Scan(&name)
	return name
}

func (m module) mountFiles(route func(string, handler)) {
	s := m.Service
	route("GET /api/translation/jobs/{id}/targets/{lang}/file", func(w http.ResponseWriter, r *http.Request, p *policy.Principal) error {
		q := r.URL.Query()
		d, err := s.Deliver(r.Context(), p, r.PathValue("id"), r.PathValue("lang"), strings.ToLower(q.Get("format")))
		if err != nil {
			return err
		}
		if q.Get("check") == "1" {
			return ok(w, map[string]any{"delivery": d})
		}
		j, t, err := s.target(r.Context(), p, r.PathValue("id"), r.PathValue("lang"))
		if err != nil {
			return err
		}
		if err := s.record(r.Context(), nil, p, "export", j.WorkspaceID, t.docs[0].target, j.ID+" "+t.Lang+" "+d.Format); err != nil {
			return err
		}
		kind := cmp.Or(carrier.Mime(d.Format), "application/octet-stream")
		if d.Format == "pdf" {
			kind = pdfMime
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		attach(w, kind, d.Name)
		_, err = w.Write(d.data)
		return err
	})
}
