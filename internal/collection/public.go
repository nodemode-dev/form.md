package collection

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/nodemode-ai/form.md/internal/policy"
	"github.com/nodemode-ai/form.md/internal/store"
)

type PublicTable struct {
	ID       string
	Title    string
	View     string
	Type     string
	Size     string
	Columns  []string
	GroupCol int
	Rows     []PublicRow
	Groups   []PublicGroup
	Total    int
}

type PublicRow struct {
	ID    string
	Title string
	Icon  string
	Cover string
	Cells []string
}

type PublicGroup struct {
	Label string
	Color string
	Count int
	Rows  []int
}

func publicCover(sn *snap, r *Row, source string) string {
	switch source {
	case "none":
		return ""
	case "cover":
		if strings.HasPrefix(r.Cover, "f:") || strings.HasPrefix(r.Cover, "g:") {
			return r.Cover
		}
		return ""
	case "", "content":
		if strings.HasPrefix(r.Thumb, "f:") {
			return r.Thumb
		}
		if strings.HasPrefix(r.Cover, "f:") || strings.HasPrefix(r.Cover, "g:") {
			return r.Cover
		}
		return ""
	}
	p := sn.schema.ByID(source)
	if p == nil || p.Type != TFiles {
		return ""
	}
	var files []FileVal
	if json.Unmarshal(r.Vals[p.ID], &files) != nil {
		return ""
	}
	for _, f := range files {
		name := strings.ToLower(f.Name)
		image := strings.HasPrefix(f.Mime, "image/") || (f.Mime == "" && (strings.HasSuffix(name, ".png") || strings.HasSuffix(name, ".jpg") || strings.HasSuffix(name, ".jpeg") || strings.HasSuffix(name, ".gif") || strings.HasSuffix(name, ".webp")))
		if f.ID != "" && image {
			return "f:" + f.ID
		}
	}
	return ""
}

type PublicProp struct {
	Name  string
	Value string
}

func (s *Service) publicEvaluator(ctx context.Context, collectionID string) *evaluator {
	ev := s.evaluator(ctx, nil)
	ev.p = &policy.Principal{}
	ev.readable[collectionID] = true
	return ev
}

func publicView(views []View, viewID string) *View {
	var v *View
	for i := range views {
		if views[i].ID == viewID || (v == nil && views[i].Type != "form") {
			v = &views[i]
			if views[i].ID == viewID {
				break
			}
		}
	}
	if v != nil && v.Type == "form" {
		return nil
	}
	return v
}

var groupedViews = map[string]bool{"table": true, "list": true, "gallery": true, "board": true}

// publicRows returns the rows a view shows, without those that are only in groups it hides.
func (s *Service) publicRows(ev *evaluator, sn *snap, v *View) []*Row {
	rows := s.results.ordered(ev, sn, v.Config, QueryInput{})
	g, lanes := v.Config.Group, v.Config.SubGroup
	if !groupedViews[v.Type] || g == nil || sn.schema.ByID(g.Prop) == nil {
		return rows
	}
	if lanes != nil && sn.schema.ByID(lanes.Prop) == nil {
		lanes = nil
	}
	inShownGroup := func(r *Row, g *Grouping) bool {
		if g == nil || (len(g.Hidden) == 0 && !g.HideNone) {
			return true
		}
		hidden := hiddenSet(g.Hidden)
		keys := ev.groupKeys(sn, r, g)
		// The related database may not be public, and then groupKeys cannot name the row's groups.
		if p := sn.schema.ByID(g.Prop); p.Type == TRelation {
			if ids := ev.rawOption(r, p); len(ids) > 0 {
				keys = nil
				for _, id := range ids {
					keys = append(keys, groupKey{key: id})
				}
			}
		}
		for _, k := range keys {
			if !hidden[k.key] && !g.skip(k.key, 1) {
				return true
			}
		}
		return false
	}
	out := make([]*Row, 0, len(rows))
	for _, r := range rows {
		if inShownGroup(r, g) && inShownGroup(r, lanes) {
			out = append(out, r)
		}
	}
	return out
}

// Published returns the rows and columns that the given views of a database show to the public.
func (s *Service) Published(ctx context.Context, collectionID string, viewIDs []string) (rows, columns map[string]bool, err error) {
	rows, columns = map[string]bool{}, map[string]bool{}
	views, err := s.views(ctx, collectionID)
	if err != nil {
		return rows, columns, err
	}
	ev := s.publicEvaluator(ctx, collectionID)
	defer ev.close()
	sn := ev.snap(collectionID)
	if sn == nil {
		return rows, columns, store.ErrNotFound
	}
	for _, id := range viewIDs {
		v := publicView(views, id)
		if v == nil {
			continue
		}
		for _, r := range s.publicRows(ev, sn, v) {
			rows[r.ID] = true
		}
		hidden := map[string]bool{}
		for _, vp := range v.Config.Props {
			if vp.IsHidden() {
				hidden[vp.ID] = true
			}
		}
		for _, p := range sn.schema {
			if !hidden[p.ID] {
				columns[p.ID] = true
			}
		}
	}
	return rows, columns, nil
}

func (s *Service) PublicTable(ctx context.Context, collectionID, viewID string, limit int) (*PublicTable, error) {
	views, err := s.views(ctx, collectionID)
	if err != nil {
		return nil, err
	}
	v := publicView(views, viewID)
	if v == nil {
		return nil, store.ErrNotFound
	}
	var title string
	_ = s.st.R.QueryRowContext(ctx, "SELECT title FROM pages WHERE id = ?", collectionID).Scan(&title)
	ev := s.publicEvaluator(ctx, collectionID)
	defer ev.close()
	sn := ev.snap(collectionID)
	if sn == nil {
		return nil, store.ErrNotFound
	}
	rows := s.publicRows(ev, sn, v)
	hidden := map[string]bool{}
	order := []*Property{}
	placed := map[string]bool{}
	for _, vp := range v.Config.Props {
		if vp.IsHidden() {
			hidden[vp.ID] = true
		}
		if p := sn.schema.ByID(vp.ID); p != nil && !placed[p.ID] {
			order = append(order, p)
			placed[p.ID] = true
		}
	}
	for _, p := range sn.schema {
		if !placed[p.ID] {
			order = append(order, p)
		}
	}
	var props []*Property
	for _, p := range order {
		if p.Type == TTitle {
			props = append([]*Property{p}, props...)
			continue
		}
		if !hidden[p.ID] && p.Type != TButton {
			props = append(props, p)
		}
	}
	out := &PublicTable{ID: collectionID, Title: title, View: v.Name, Type: v.Type, Total: len(rows)}
	for _, p := range props {
		out.Columns = append(out.Columns, p.Name)
	}
	coverSource := "content"
	if c, ok := v.Config.Layout["cover"].(string); ok {
		coverSource = c
	}
	if sz, ok := v.Config.Layout["size"].(string); ok && (sz == "small" || sz == "large") {
		out.Size = sz
	}
	for i, r := range rows {
		if limit > 0 && i >= limit {
			break
		}
		pr := PublicRow{ID: r.ID, Title: r.Title, Icon: r.Icon, Cells: make([]string, len(props))}
		if v.Type == "gallery" || v.Type == "board" {
			pr.Cover = publicCover(sn, r, coverSource)
		}
		for j, p := range props {
			if p.Type == TTitle {
				pr.Cells[j] = r.Title
				continue
			}
			pr.Cells[j] = ev.displayCell(sn, r, p)
		}
		out.Rows = append(out.Rows, pr)
	}
	if g := v.Config.Group; v.Type == "board" && g != nil && sn.schema.ByID(g.Prop) != nil {
		index := make(map[string]int, len(out.Rows))
		for i, r := range out.Rows {
			index[r.ID] = i
		}
		for j, p := range props {
			if p.ID == g.Prop {
				out.GroupCol = j
			}
		}
		hiddenGroups := hiddenSet(g.Hidden)
		for _, b := range ev.bucketise(sn, rows[:len(out.Rows)], g) {
			if hiddenGroups[b.key] || g.skip(b.key, len(b.rows)) || (len(b.rows) == 0 && b.key == "") {
				continue
			}
			pg := PublicGroup{Label: b.label, Color: b.color, Count: len(b.rows), Rows: make([]int, 0, len(b.rows))}
			for _, r := range b.rows {
				pg.Rows = append(pg.Rows, index[r.ID])
			}
			out.Groups = append(out.Groups, pg)
		}
	}
	return out, nil
}

// PublicProps lists a row's values; a nil columns map means every column.
func (s *Service) PublicProps(ctx context.Context, rowID string, columns map[string]bool) ([]PublicProp, error) {
	col, err := s.RowCollection(ctx, rowID)
	if err != nil {
		return nil, err
	}
	ev := s.publicEvaluator(ctx, col)
	defer ev.close()
	sn := ev.snap(col)
	if sn == nil {
		return nil, store.ErrNotFound
	}
	r := sn.rows[rowID]
	if r == nil {
		return nil, store.ErrNotFound
	}
	var out []PublicProp
	for _, p := range sn.schema {
		if p.Type == TTitle || p.Type == TButton || (columns != nil && !columns[p.ID]) {
			continue
		}
		if v := ev.displayCell(sn, r, p); v != "" {
			out = append(out, PublicProp{Name: p.Name, Value: v})
		}
	}
	return out, nil
}
