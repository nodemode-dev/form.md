package doc

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/reearth/ygo/crdt"
	"github.com/reearth/ygo/encoding"

	"github.com/nodemode-ai/form.md/internal/store"
)

const (
	compactMinBytes = 256 << 10
	compactRatio    = 3
	syncedMeta      = "synced"
)

var errNotEquivalent = errors.New("doc: the rebuilt document does not match the original")

func rebuild(old *crdt.Doc, self string) (*crdt.Doc, []string, error) {
	keys := syncedKeys(old, self)
	body := readKids(old.GetXmlFragment(Root))
	frags := make(map[string][]*pmNode, len(keys))
	for _, k := range keys {
		frags[k] = readKids(old.GetXmlFragment(SyncRoot(k)))
	}
	meta := old.GetMap(syncedMeta).Entries()
	nd := crdt.New()
	root := nd.GetXmlFragment(Root)
	targets := make(map[string]*crdt.YXmlFragment, len(keys))
	for _, k := range keys {
		targets[k] = nd.GetXmlFragment(SyncRoot(k))
	}
	m := nd.GetMap(syncedMeta)
	var werr error
	nd.Transact(func(txn *crdt.Transaction) {
		defer func() {
			if p := recover(); p != nil {
				werr = errors.New("doc: rebuild failed")
			}
		}()
		writeNodes(txn, root, 0, body)
		for _, k := range keys {
			writeNodes(txn, targets[k], 0, frags[k])
		}
		for k, v := range meta {
			m.Set(txn, k, v)
		}
	})
	if werr != nil {
		nd.Destroy()
		return nil, nil, werr
	}
	if err := sameContent(old, nd, keys); err != nil {
		nd.Destroy()
		return nil, nil, err
	}
	return nd, keys, nil
}

func readKids(parent any) []*pmNode {
	var out []*pmNode
	for _, k := range children(parent) {
		if el, ok := k.(*crdt.YXmlElement); ok {
			out = append(out, readNode(el))
		}
	}
	return out
}

func syncedKeys(d *crdt.Doc, self string) []string {
	seen := map[string]bool{}
	var order []string
	add := func(k string) {
		if SyncKey(k) && !seen[k] {
			seen[k] = true
			order = append(order, k)
		}
	}
	for _, k := range d.GetMap(syncedMeta).Keys() {
		add(k)
	}
	queue := []any{d.GetXmlFragment(Root)}
	for i := 0; i < len(queue); i++ {
		refs := map[syncedRef]bool{}
		syncedRefs(children(queue[i]), refs)
		for ref := range refs {
			if (ref.page == "" || ref.page == self) && !seen[ref.key] {
				add(ref.key)
				queue = append(queue, d.GetXmlFragment(SyncRoot(ref.key)))
			}
		}
	}
	return order
}

func sameContent(a, b *crdt.Doc, keys []string) error {
	tree := func(d *crdt.Doc) ([]byte, error) {
		parts := map[string][]*Node{}
		conv := func(ns []*pmNode) []*Node {
			out := make([]*Node, 0, len(ns))
			for _, n := range ns {
				out = append(out, toNode(n))
			}
			return out
		}
		parts[Root] = conv(readKids(d.GetXmlFragment(Root)))
		for _, k := range keys {
			parts[SyncRoot(k)] = conv(readKids(d.GetXmlFragment(SyncRoot(k))))
		}
		meta, err := d.GetMap(syncedMeta).ToJSON()
		if err != nil {
			return nil, err
		}
		return json.Marshal(struct {
			Parts map[string][]*Node
			Meta  json.RawMessage
		}{parts, meta})
	}
	x, err := tree(a)
	if err != nil {
		return err
	}
	y, err := tree(b)
	if err != nil {
		return err
	}
	if string(x) != string(y) {
		return errNotEquivalent
	}
	return nil
}

type slot struct {
	parent string
	index  int
}

type positions struct {
	byID   map[crdt.ID]slot
	byPath map[string]any
}

func index(d *crdt.Doc, roots []string) *positions {
	p := &positions{byID: map[crdt.ID]slot{}, byPath: map[string]any{}}
	var walk func(node any, path string)
	walk = func(node any, path string) {
		p.byPath[path] = node
		switch x := node.(type) {
		case *crdt.YXmlText:
			for i, n := 0, x.Len(); i < n; i++ {
				if rp := crdt.CreateRelativePositionFromIndex(x, i, 0); rp.Item != nil {
					p.byID[*rp.Item] = slot{path, i}
				}
			}
		case *crdt.YXmlFragment, *crdt.YXmlElement:
			for i, k := range children(x) {
				var rp crdt.RelativePosition
				if f, ok := x.(*crdt.YXmlFragment); ok {
					rp = crdt.CreateRelativePositionFromIndex(f, i, 0)
				} else {
					rp = crdt.CreateRelativePositionFromIndex(x.(*crdt.YXmlElement), i, 0)
				}
				if rp.Item != nil {
					p.byID[*rp.Item] = slot{path, i}
				}
				walk(k, path+"/"+strconv.Itoa(i))
			}
		}
	}
	for _, r := range roots {
		walk(d.GetXmlFragment(r), r)
	}
	return p
}

func (p *positions) itemAt(s slot) (crdt.ID, bool) {
	var rp crdt.RelativePosition
	switch x := p.byPath[s.parent].(type) {
	case *crdt.YXmlText:
		rp = crdt.CreateRelativePositionFromIndex(x, s.index, 0)
	case *crdt.YXmlFragment:
		rp = crdt.CreateRelativePositionFromIndex(x, s.index, 0)
	case *crdt.YXmlElement:
		rp = crdt.CreateRelativePositionFromIndex(x, s.index, 0)
	default:
		return crdt.ID{}, false
	}
	if rp.Item == nil {
		return crdt.ID{}, false
	}
	return *rp.Item, true
}

func moveAnchor(enc string, from, to *positions) (string, bool) {
	if enc == "" {
		return enc, true
	}
	raw, err := base64.StdEncoding.DecodeString(enc)
	if err != nil {
		return enc, false
	}
	dec := encoding.NewDecoder(raw)
	tag, err := dec.ReadVarUint()
	if err != nil {
		return enc, false
	}
	if tag == 1 {
		return enc, true
	}
	if tag != 0 && tag != 2 {
		return enc, false
	}
	client, err1 := dec.ReadVarUint()
	clock, err2 := dec.ReadVarUint()
	assoc, err3 := dec.ReadVarInt()
	if err1 != nil || err2 != nil || err3 != nil {
		return enc, false
	}
	s, ok := from.byID[crdt.ID{Client: crdt.ClientID(client), Clock: clock}]
	if !ok {
		return enc, false
	}
	id, ok := to.itemAt(s)
	if !ok {
		return enc, false
	}
	out := encoding.NewEncoder()
	out.WriteVarUint(tag)
	out.WriteVarUint(uint64(id.Client))
	out.WriteVarUint(id.Clock)
	out.WriteVarInt(assoc)
	return base64.StdEncoding.EncodeToString(out.Bytes()), true
}

type anchorRow struct {
	table      string
	id         string
	start, end string
}

func pageAnchors(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, pageID string) ([]anchorRow, error) {
	var out []anchorRow
	for _, t := range []string{"comment_threads", "suggestions"} {
		rows, err := q.QueryContext(ctx, "SELECT id, anchor_start, anchor_end FROM "+t+" WHERE page_id = ? AND (anchor_start != '' OR anchor_end != '')", pageID)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			a := anchorRow{table: t}
			if err := rows.Scan(&a.id, &a.start, &a.end); err != nil {
				rows.Close()
				return nil, err
			}
			out = append(out, a)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (r *room) maybeCompact(ctx context.Context) {
	if err := r.flush(ctx); err != nil {
		return
	}
	r.persistMu.Lock()
	defer r.persistMu.Unlock()
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.pending) > 0 {
		return
	}
	state := crdt.EncodeStateAsUpdateV1(r.doc, nil)
	if len(state) < compactMinBytes || len(state) < r.compactChecked*3/2 {
		return
	}
	nd, keys, err := rebuild(r.doc, r.id)
	if err != nil {
		r.compactChecked = len(state)
		r.s.log.Warn("doc: compaction skipped", "page", r.id, "err", err)
		return
	}
	fresh := crdt.EncodeStateAsUpdateV1(nd, nil)
	if len(state) < len(fresh)*compactRatio {
		r.compactChecked = len(state)
		nd.Destroy()
		return
	}
	anchors, err := pageAnchors(ctx, r.s.st.R, r.id)
	if err != nil {
		nd.Destroy()
		return
	}
	roots := append([]string{Root}, make([]string, 0, len(keys))...)
	for _, k := range keys {
		roots = append(roots, SyncRoot(k))
	}
	lost := 0
	if len(anchors) > 0 {
		from, to := index(r.doc, roots), index(nd, roots)
		for i := range anchors {
			var ok1, ok2 bool
			anchors[i].start, ok1 = moveAnchor(anchors[i].start, from, to)
			anchors[i].end, ok2 = moveAnchor(anchors[i].end, from, to)
			if !ok1 || !ok2 {
				lost++
			}
		}
	}
	gen := r.gen + 1
	now := store.NowMS()
	err = r.s.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "UPDATE doc_state SET generation = ?, snapshot = ?, snapshot_seq = next_seq - 1, updated_at = ? WHERE page_id = ?", gen, fresh, now, r.id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return sql.ErrNoRows
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM doc_updates WHERE page_id = ?", r.id); err != nil {
			return err
		}
		for _, a := range anchors {
			if _, err := tx.ExecContext(ctx, "UPDATE "+a.table+" SET anchor_start = ?, anchor_end = ? WHERE id = ?", a.start, a.end, a.id); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		nd.Destroy()
		r.s.log.Warn("doc: compaction not saved", "page", r.id, "err", err)
		return
	}
	old := r.doc
	r.doc = nd
	r.doc.OnUpdate(r.onUpdate)
	r.gen = gen
	r.size, r.sinceSnap, r.bytesSince = len(fresh), 0, 0
	r.compactChecked = 0
	r.expectDS = nil
	for c, sb := range r.subs {
		sb.stale = true
		c.send(controlFrame(map[string]any{"t": "reset", "id": r.id, "gen": gen}))
	}
	old.Destroy()
	r.s.log.Info("doc: compacted", "page", r.id, "before", len(state), "after", len(fresh), "generation", gen, "anchors", len(anchors), "anchors_lost", lost)
}
