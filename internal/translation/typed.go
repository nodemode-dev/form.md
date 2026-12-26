package translation

import (
	"context"
	"database/sql"
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/nodemode-ai/form.md/internal/doc"
	"github.com/nodemode-ai/form.md/internal/page"
	"github.com/nodemode-ai/form.md/internal/store"
	"github.com/nodemode-ai/form.md/internal/translation/tm"
)

type sums struct{ page, said string }

func (s *Service) written(ctx context.Context, d *document) (map[string]sums, error) {
	out := map[string]sums{}
	rows, err := s.Store.R.QueryContext(ctx, "SELECT key, page, said FROM translation_written WHERE doc_id = ?", d.id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		var x sums
		if err := rows.Scan(&k, &x.page, &x.said); err != nil {
			return nil, err
		}
		out[k] = x
	}
	return out, rows.Err()
}

func remember(ctx context.Context, tx *sql.Tx, d *document, list map[string]sums) error {
	for k, x := range list {
		if _, err := tx.ExecContext(ctx, "INSERT INTO translation_written (doc_id, key, page, said) VALUES (?, ?, ?, ?) ON CONFLICT (doc_id, key) DO UPDATE SET page = excluded.page, said = excluded.said", d.id, k, x.page, x.said); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) wrote(ctx context.Context, d *document, list map[string]sums) error {
	if len(list) == 0 {
		return nil
	}
	return s.Store.Tx(ctx, func(tx *sql.Tx) error { return remember(ctx, tx, d, list) })
}

type spoken struct {
	runs   map[string][]doc.Run
	order  []string
	groups map[string][]*Segment
}

func speak(list []*Segment, src, tgt string) spoken {
	runs, order, filled := texts(list, src, tgt)
	out := spoken{runs: runs, order: order, groups: map[string][]*Segment{}}
	for _, g := range list {
		out.groups[g.key()] = append(out.groups[g.key()], g)
	}
	for _, k := range order {
		block, pt, _ := strings.Cut(k, "|")
		if block != "" && (pt == "" || pt == doc.TitlePart) {
			continue
		}
		text := plain(runs[k])
		if block == "" {
			if pt == "title" {
				if !filled[k] {
					text = targetTitle(text, tgt)
				}
				text = clip(strings.Join(strings.Fields(text), " "), page.MaxTitle)
			} else {
				text = clip(strings.TrimSpace(text), page.MaxDescription)
			}
		}
		runs[k] = []doc.Run{{Text: text}}
	}
	return out
}

func blockTexts(nodes []*doc.Node) map[string][]doc.Run {
	out := map[string][]doc.Run{}
	var walk func(n *doc.Node, owner string)
	walk = func(n *doc.Node, owner string) {
		id := attr(n, "id")
		switch {
		case n.Name == "toggle_title":
			out[owner+"|"+doc.TitlePart] = n.Runs
			return
		case doc.IsAtom(n.Name):
			for _, part := range attrParts[n.Name] {
				out[id+"|"+part] = []doc.Run{{Text: attr(n, part)}}
			}
			return
		case doc.IsTextblock(n.Name):
			if id != "" {
				out[id+"|"] = n.Runs
			}
			return
		}
		if id != "" {
			owner = id
		}
		for _, k := range n.Kids {
			walk(k, owner)
		}
	}
	for _, n := range nodes {
		walk(n, "")
	}
	return out
}

func (s *Service) targetTexts(ctx context.Context, d *document) (*page.Meta, []*doc.Node, map[string][]doc.Run, error) {
	m, err := s.Pages.Load(ctx, d.target)
	if err != nil {
		return nil, nil, nil, err
	}
	nodes, err := s.Docs.PageNodes(ctx, d.target)
	if err != nil {
		return nil, nil, nil, err
	}
	out := blockTexts(nodes)
	out["|title"], out["|description"] = []doc.Run{{Text: m.Title}}, []doc.Run{{Text: m.Description}}
	return m, nodes, out, nil
}

func (s *Service) mark(ctx context.Context, j *Job, d *document, only map[string]bool) error {
	list, err := s.rows(ctx, d)
	if err != nil {
		return err
	}
	_, nodes, now, err := s.targetTexts(ctx, d)
	if err != nil {
		return err
	}
	if only != nil {
		var some []*doc.Node
		for _, n := range nodes {
			if only[attr(n, "id")] {
				some = append(some, n)
			}
		}
		now = blockTexts(some)
	}
	said := speak(list, j.Src, d.lang)
	put := map[string]sums{}
	for k, runs := range now {
		x := sums{page: doc.TextSum(runs)}
		x.said = x.page
		if told, ok := said.runs[k]; ok {
			x.said = doc.TextSum(told)
		}
		put[k] = x
	}
	return s.wrote(ctx, d, put)
}

type typed struct {
	taken map[string]bool
	kept  map[string]bool
}

func (s *Service) takeBack(ctx context.Context, j *Job, d *document, keys map[string]bool) (typed, error) {
	out := typed{taken: map[string]bool{}, kept: map[string]bool{}}
	list, err := s.rows(ctx, d)
	if err != nil {
		return out, err
	}
	base, err := s.written(ctx, d)
	if err != nil {
		return out, err
	}
	m, _, now, err := s.targetTexts(ctx, d)
	if err != nil {
		return out, err
	}
	said := speak(list, j.Src, d.lang)
	put := map[string]sums{}
	var changed []*Segment
	for _, k := range said.order {
		cur, there := now[k]
		if !there || (keys != nil && !keys[k]) {
			continue
		}
		b, known := base[k]
		sum, says := doc.TextSum(cur), doc.TextSum(said.runs[k])
		switch {
		case known && b.page == sum:
			continue
		case sum == says:
			put[k] = sums{sum, says}
			continue
		case known && b.said != says:
			out.kept[k] = true
			continue
		}
		next, ok := divide(k, said.groups[k], cur, j.Src, d.lang)
		if !ok {
			out.kept[k] = true
			continue
		}
		for i, g := range said.groups[k] {
			if next[i] == nil {
				continue
			}
			g.Target, g.Origin, g.Score = *next[i], tm.OriginPerson, 0
			switch {
			case g.Before != "":
			case g.State == tm.StateNew || g.State == tm.StateDraft:
				g.State = tm.StateDraft
			default:
				g.State = tm.StateTranslated
			}
			g.UpdatedAt, g.UpdatedBy = max(store.NowMS(), g.UpdatedAt+1), m.UpdatedBy
			out.taken[g.ID] = true
			changed = append(changed, g)
		}
		put[k] = sums{sum, doc.TextSum(speak(said.groups[k], j.Src, d.lang).runs[k])}
	}
	if len(put) == 0 {
		return out, nil
	}
	err = s.Store.Tx(ctx, func(tx *sql.Tx) error {
		for _, g := range changed {
			if err := insertSegment(ctx, tx, g); err != nil {
				return err
			}
		}
		if len(changed) > 0 {
			if _, err := tx.ExecContext(ctx, "UPDATE translation_targets SET state = 'translating', updated_at = ? WHERE job_id = ? AND lang = ? AND state IN ('new', 'approved')", store.NowMS(), d.job, d.lang); err != nil {
				return err
			}
		}
		return remember(ctx, tx, d, put)
	})
	if err == nil && len(changed) > 0 {
		s.announce(ctx, d.target)
	}
	return out, err
}

func (s *Service) holding(ctx context.Context, d *document, kept map[string]bool) (map[string]bool, error) {
	out := map[string]bool{}
	if len(kept) == 0 {
		return out, nil
	}
	nodes, err := s.Docs.PageNodes(ctx, d.target)
	if err != nil {
		return nil, err
	}
	for _, n := range nodes {
		for k := range blockTexts([]*doc.Node{n}) {
			if kept[k] {
				out[attr(n, "id")] = true
			}
		}
	}
	return out, nil
}

func (s *Service) takeTyped(ctx context.Context, pageID string) {
	rows, err := s.Store.R.QueryContext(ctx, "SELECT "+docColumns+" FROM translation_docs d WHERE d.target_page = ?", pageID)
	list, err := scanAll(rows, err, scanDoc)
	if err != nil {
		return
	}
	for _, d := range list {
		err := func() error {
			defer s.hold(d.id)()
			j, err := s.loadJob(ctx, d.job)
			if err == nil {
				_, err = s.takeBack(ctx, j, d, nil)
			}
			return err
		}()
		if err != nil && !hidden(err) && ctx.Err() == nil {
			s.Log.Warn("translation: text typed into a translated page", "page", pageID, "err", err)
		}
	}
}

type cell struct {
	r    rune
	key  string
	mark map[string]any
	atom *doc.Node
}

func (c cell) blank() bool { return c.atom == nil && unicode.IsSpace(c.r) }

func cells(runs []doc.Run) []cell {
	var out []cell
	for _, r := range runs {
		if r.Atom != nil {
			out = append(out, cell{key: doc.AtomKey(r.Atom), atom: r.Atom})
			continue
		}
		key := ""
		if len(r.Marks) > 0 {
			b, _ := json.Marshal(r.Marks)
			key = string(b)
		}
		for _, c := range r.Text {
			out = append(out, cell{r: c, key: key, mark: r.Marks})
		}
	}
	return out
}

func trimCells(list []cell) []cell {
	for len(list) > 0 && list[0].blank() {
		list = list[1:]
	}
	for len(list) > 0 && list[len(list)-1].blank() {
		list = list[:len(list)-1]
	}
	return list
}

func alike(a, b []cell) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].r != b[i].r || a[i].key != b[i].key {
			return false
		}
	}
	return true
}

func words(list []cell) []cell {
	var out []cell
	for _, c := range list {
		if !c.blank() {
			out = append(out, c)
		}
	}
	return out
}

func encode(list []cell, tags []Tag) (string, bool) {
	var runs []doc.Run
	for i, c := range list {
		switch {
		case c.atom != nil:
			runs = append(runs, doc.Run{Atom: c.atom})
		case i > 0 && list[i-1].atom == nil && list[i-1].key == c.key:
			runs[len(runs)-1].Text += string(c.r)
		default:
			runs = append(runs, doc.Run{Text: string(c.r), Marks: c.mark})
		}
	}
	used := map[int]bool{}
	pick := func(ok func(t Tag) bool) (Tag, bool) {
		var again *Tag
		for i, t := range tags {
			if !ok(t) {
				continue
			}
			if !used[t.N] {
				used[t.N] = true
				return t, true
			}
			if again == nil {
				again = &tags[i]
			}
		}
		if again == nil {
			return Tag{}, false
		}
		return *again, true
	}
	pairs := map[int]int{}
	var b strings.Builder
	for _, t := range tokens(runs) {
		if t.tag == nil {
			b.WriteString(t.text)
			continue
		}
		if t.tag.Kind == tagText {
			for _, x := range tags {
				if "{"+strconv.Itoa(x.N)+"}" == t.tag.Text && x.Kind != tagText {
					return "", false
				}
			}
			b.WriteString(t.tag.Text)
			continue
		}
		found, ok := pick(func(x Tag) bool {
			if x.Kind != t.tag.Kind {
				return false
			}
			switch x.Kind {
			case tagOpen:
				return reflect.DeepEqual(x.Marks, t.tag.Marks)
			case tagClose:
				return x.Pair == pairs[t.tag.Pair]
			}
			return x.Atom != nil && doc.AtomKey(x.Atom) == doc.AtomKey(t.tag.Atom)
		})
		if !ok {
			return "", false
		}
		if found.Kind == tagOpen {
			pairs[t.tag.Pair] = found.Pair
		}
		b.WriteString("{" + strconv.Itoa(found.N) + "}")
	}
	return b.String(), true
}

func divide(key string, list []*Segment, runs []doc.Run, src, tgt string) ([]*string, bool) {
	var now []part
	to := src
	for _, g := range list {
		text := g.Target
		if text == "" {
			text = g.Source
		} else if !g.fixed {
			to = tgt
		}
		now = append(now, part{text: text, tags: g.Tags, after: g.after})
	}
	was, spans := composeSpans(now, src, to)
	old, cur := cells(was), cells(runs)
	renamed := false
	if key == "|title" && to == src {
		if tail := cells([]doc.Run{{Text: " (" + tgt + ")"}}); len(cur) > len(tail) && alike(cur[len(cur)-len(tail):], tail) {
			cur = cur[:len(cur)-len(tail)]
		} else {
			renamed = true
		}
	}
	cut, ok := cuts(old, cur, spans, list, tgt)
	if !ok {
		return nil, false
	}
	out := make([]*string, len(list))
	next := make([]*Segment, len(list))
	for i, g := range list {
		c := *g
		next[i] = &c
		if !renamed && alike(cut[i], old[spans[i][0]:spans[i][1]]) {
			continue
		}
		text, ok := encode(cut[i], g.Tags)
		if !ok || g.fixed || g.Locked || strings.TrimSpace(text) == "" || utf8.RuneCountInString(text) > maxTarget {
			return nil, false
		}
		c.Target = text
		out[i] = &text
	}
	said, _, _ := texts(next, src, tgt)
	return out, alike(words(cells(said[key])), words(cur))
}

func cuts(old, cur []cell, spans [][2]int, list []*Segment, tgt string) ([][]cell, bool) {
	head, tail := 0, 0
	for head < len(old) && head < len(cur) && alike(old[head:head+1], cur[head:head+1]) {
		head++
	}
	for tail < len(old)-head && tail < len(cur)-head && alike(old[len(old)-1-tail:len(old)-tail], cur[len(cur)-1-tail:len(cur)-tail]) {
		tail++
	}
	end, grown := len(old)-tail, len(cur)-len(old)
	for _, gap := range []bool{false, true} {
		for i, sp := range spans {
			stop := sp[1]
			if gap {
				stop = len(old)
				if i+1 < len(spans) {
					stop = spans[i+1][0]
				}
			}
			if list[i].fixed || head < sp[0] || end > stop {
				continue
			}
			out := make([][]cell, len(spans))
			for k, x := range spans {
				out[k] = old[x[0]:x[1]]
			}
			out[i] = trimCells(cur[sp[0] : stop+grown])
			return out, true
		}
	}
	var b strings.Builder
	for _, c := range cur {
		if c.atom != nil {
			b.WriteRune('\uFFFC')
		} else {
			b.WriteRune(c.r)
		}
	}
	var out [][]cell
	at, size := 0, 0
	for _, x := range tm.Split(b.String(), tgt) {
		n := utf8.RuneCountInString(x.Text)
		size = at + n + utf8.RuneCountInString(x.After)
		if size > len(cur) {
			return nil, false
		}
		if got := trimCells(cur[at : at+n]); len(got) > 0 {
			out = append(out, got)
		}
		at = size
	}
	if size != len(cur) || len(out) != len(spans) {
		return nil, false
	}
	return out, true
}
