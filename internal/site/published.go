package site

import (
	"context"
	"slices"
	"strconv"
	"strings"
)

type embed struct{ collection, view string }

type embedEntry struct {
	stamp string
	list  []embed
}

// underRow reports whether a page is a row of a published database or lies below one.
func (sc *scope) underRow(n *node) bool {
	for ; n != nil && n.ID != sc.root; n = sc.pages[n.Parent] {
		if n.Row {
			return true
		}
	}
	return false
}

func (s *Service) embeds(ctx context.Context, sc *scope) []embed {
	var docs []string
	var stamp strings.Builder
	for id, n := range sc.pages {
		if n.Kind == "doc" && !sc.underRow(n) {
			docs = append(docs, id)
		}
	}
	slices.Sort(docs)
	for _, id := range docs {
		var seq, at int64
		_ = s.st.R.QueryRowContext(ctx, "SELECT next_seq, updated_at FROM doc_state WHERE page_id = ?", id).Scan(&seq, &at)
		stamp.WriteString(id + ":" + strconv.FormatInt(seq, 10) + ":" + strconv.FormatInt(at, 10) + ";")
	}
	if have, ok := s.embedded.Load(sc.root); ok && have.(embedEntry).stamp == stamp.String() {
		return have.(embedEntry).list
	}
	var list []embed
	pub := s.public(ctx, sc)
	pub.Table = func(collectionID, viewID string) string {
		list = append(list, embed{collectionID, viewID})
		return ""
	}
	complete := true
	for _, id := range docs {
		if _, err := s.docs.RenderPublic(ctx, id, pub); err != nil {
			complete = false
			s.log.Warn("site: embeds", "page", id, "err", err)
		}
	}
	if complete {
		s.embedded.Store(sc.root, embedEntry{stamp: stamp.String(), list: list})
	}
	return list
}

// Row pages, the site map and files all follow sc.pages, so a row no published view returns must leave it.
func (s *Service) narrow(ctx context.Context, sc *scope) {
	views := map[string][]string{}
	for id, n := range sc.pages {
		if n.Kind == "collection" {
			views[id] = []string{""}
		}
	}
	if len(views) == 0 {
		return
	}
	for _, e := range s.embeds(ctx, sc) {
		if have, ok := views[e.collection]; ok && !slices.Contains(have, e.view) {
			views[e.collection] = append(have, e.view)
		}
	}
	sc.columns = map[string]map[string]bool{}
	rows := map[string]bool{}
	for id, list := range views {
		shown, columns, err := s.cols.Published(ctx, id, list)
		if err != nil {
			s.log.Warn("site: published views", "database", id, "err", err)
		}
		sc.columns[id] = columns
		for row := range shown {
			rows[row] = true
		}
	}
	gone := map[string]bool{}
	for id, n := range sc.pages {
		if _, ok := views[n.Parent]; ok && n.Row && id != sc.root && !rows[id] {
			gone[id] = true
		}
	}
	for more := len(gone) > 0; more; {
		more = false
		for id, n := range sc.pages {
			if !gone[id] && gone[n.Parent] && id != sc.root {
				gone[id], more = true, true
			}
		}
	}
	for id := range gone {
		delete(sc.pages, id)
	}
}
