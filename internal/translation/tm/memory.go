package tm

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/nodemode-ai/form.md/internal/store"
)

const (
	sameKeep  = 2000
	fuzzyKeep = 5000
	lengthCap = 255
	direct    = 400
	probeCost = 10
	batchSize = 1000

	unitColumns = "id, source, target, who, stamp, document, note, creator, created, uses"
)

var bands = []int{1, 2, 3, 4, 5, 6, 8, 10, 13, 16, 20, 25, 31, 39, 49, 61, 76, 95, 119, 149, 186, 233}

func band(length int) int {
	n, found := slices.BinarySearch(bands, length)
	if found {
		n++
	}
	return n
}

func indexWord(pair int64, part int, hashed string) string {
	return "p" + strconv.FormatInt(pair, 10) + "l" + strconv.Itoa(part) + "t" + hashed
}

func New(db *store.Store) *Store {
	return &Store{db: db}
}

type unit struct {
	id                     int64
	source, target         string
	who, when, document    string
	note, creator, created string
	uses                   int
}

type scanner interface{ Scan(dest ...any) error }

func scanUnit(r scanner) (unit, error) {
	var u unit
	err := r.Scan(&u.id, &u.source, &u.target, &u.who, &u.when, &u.document, &u.note, &u.creator, &u.created, &u.uses)
	return u, err
}

func readUnits(ctx context.Context, q store.Querier, query string, args ...any) ([]unit, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return collectUnits(rows)
}

func collectUnits(rows *sql.Rows) ([]unit, error) {
	defer rows.Close()
	var out []unit
	for rows.Next() {
		u, err := scanUnit(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

var stampForm = regexp.MustCompile(`^([0-9]{4})-?([0-9]{2})-?([0-9]{2})(?:[T ]?([0-9]{2}):?([0-9]{2}):?([0-9]{2})?)?`)

func stampOf(value string) string {
	m := stampForm.FindStringSubmatch(strings.TrimSpace(value))
	if m == nil {
		return ""
	}
	for i := 4; i < 7; i++ {
		if m[i] == "" {
			m[i] = "00"
		}
	}
	return fmt.Sprintf("%s-%s-%sT%s:%s:%sZ", m[1], m[2], m[3], m[4], m[5], m[6])
}

func nowStamp() string {
	return time.Now().UTC().Format("2006-01-02T15:04:05Z")
}

func clean(text string) string {
	return strings.ToValidUTF8(text, "")
}

type writer struct {
	ctx       context.Context
	tx        *sql.Tx
	workspace string
	made      map[string]*sql.Stmt
	pairs     map[string]int64
	tally     map[int64]map[string]int
}

func (s *Store) write(ctx context.Context, workspaceID string, fn func(w *writer) error) error {
	if workspaceID == "" {
		return ErrWorkspace
	}
	return s.db.Tx(ctx, func(tx *sql.Tx) error {
		w := &writer{ctx: ctx, tx: tx, workspace: workspaceID, made: map[string]*sql.Stmt{}, pairs: map[string]int64{}, tally: map[int64]map[string]int{}}
		defer func() {
			for _, st := range w.made {
				st.Close()
			}
		}()
		if err := fn(w); err != nil {
			return err
		}
		return w.flush()
	})
}

func (w *writer) stmt(query string) (*sql.Stmt, error) {
	if st := w.made[query]; st != nil {
		return st, nil
	}
	st, err := w.tx.PrepareContext(w.ctx, query)
	if err == nil {
		w.made[query] = st
	}
	return st, err
}

func (w *writer) exec(query string, args ...any) (sql.Result, error) {
	st, err := w.stmt(query)
	if err != nil {
		return nil, err
	}
	return st.ExecContext(w.ctx, args...)
}

func (w *writer) row(query string, args ...any) scanner {
	st, err := w.stmt(query)
	if err != nil {
		return failed{err}
	}
	return st.QueryRowContext(w.ctx, args...)
}

type failed struct{ err error }

func (f failed) Scan(...any) error { return f.err }

func (w *writer) count(pair int64, hashed string, n int) {
	if w.tally[pair] == nil {
		w.tally[pair] = map[string]int{}
	}
	w.tally[pair][hashed] += n
}

func (w *writer) flush() error {
	for pair, counts := range w.tally {
		for hashed, n := range counts {
			if _, err := w.exec(`INSERT INTO tm_counts (pair, token, n) VALUES (?, ?, ?)
				ON CONFLICT (pair, token) DO UPDATE SET n = n + excluded.n`, pair, hashed, n); err != nil {
				return err
			}
		}
	}
	clear(w.tally)
	return nil
}

func (w *writer) pair(src, tgt string) (int64, error) {
	src, tgt = tagForm(src), tagForm(tgt)
	if src == "" || tgt == "" {
		return 0, ErrLanguage
	}
	key := src + " " + tgt
	if id := w.pairs[key]; id != 0 {
		return id, nil
	}
	var id int64
	err := w.row("SELECT id FROM tm_pairs WHERE workspace_id = ? AND src = ? AND tgt = ?", w.workspace, src, tgt).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		var res sql.Result
		if res, err = w.exec("INSERT INTO tm_pairs (workspace_id, src, tgt) VALUES (?, ?, ?)", w.workspace, src, tgt); err == nil {
			id, err = res.LastInsertId()
		}
	}
	if err != nil {
		return 0, err
	}
	w.pairs[key] = id
	return id, nil
}

func tooLong(text string) bool {
	return len(text) > MaxText && utf8.RuneCountInString(text) > MaxText
}

func distinct(in []string) []string {
	out := slices.Clone(in)
	slices.Sort(out)
	return slices.Compact(out)
}

func indexBody(pair int64, length int, hashed []string) string {
	part := band(length)
	list := make([]string, len(hashed))
	for i, h := range hashed {
		list[i] = indexWord(pair, part, h)
	}
	return strings.Join(list, " ")
}

func (w *writer) put(e Entry, keys []string, importing bool) (stored, fresh bool, err error) {
	source, target := clean(e.Source), clean(e.Target)
	if tooLong(source) || tooLong(target) {
		return false, false, ErrTooLong
	}
	pair, err := w.pair(e.Src, e.Tgt)
	if err != nil {
		return false, false, err
	}
	one, two := prepare(normalise(source), byCharacter(e.Src)), normalise(target)
	if one.normal == "" || two == "" {
		return false, false, nil
	}
	next := unit{source: source, target: target, who: clean(e.Meta.Who), document: clean(e.Meta.Document), note: clean(e.Meta.Note)}
	next.when = cmp.Or(stampOf(e.Meta.When), nowStamp())
	next.creator = cmp.Or(clean(e.Meta.Creator), next.who)
	next.created = cmp.Or(stampOf(e.Meta.Created), next.when)
	next.uses = max(1, e.Meta.Uses)

	hashed := hash64(one.normal)
	st, err := w.stmt("SELECT " + unitColumns + " FROM tm_units WHERE pair = ? AND same = ?")
	if err != nil {
		return false, false, err
	}
	rows, err := st.QueryContext(w.ctx, pair, hashed)
	if err != nil {
		return false, false, err
	}
	alike, err := collectUnits(rows)
	if err != nil {
		return false, false, err
	}
	alike = slices.DeleteFunc(alike, func(u unit) bool { return normalise(u.source) != one.normal })
	at := slices.IndexFunc(alike, func(u unit) bool { return normalise(u.target) == two })
	if at >= 0 {
		old := alike[at]
		next.id = old.id
		if importing {
			next.uses = max(old.uses, next.uses)
		} else {
			next.uses = old.uses + 1
		}
		if next.when >= old.when {
			next.who = cmp.Or(next.who, old.who)
			next.document = cmp.Or(next.document, old.document)
			next.note = cmp.Or(next.note, old.note)
		} else {
			next.source, next.target = old.source, old.target
			next.who, next.when, next.document, next.note = old.who, old.when, old.document, old.note
		}
		if old.created <= next.created {
			next.creator, next.created = old.creator, old.created
		}
		_, err = w.exec(`UPDATE tm_units SET source = ?, target = ?, who = ?, stamp = ?, document = ?, note = ?,
			creator = ?, created = ?, uses = ? WHERE id = ?`,
			next.source, next.target, next.who, next.when, next.document, next.note, next.creator, next.created, next.uses, next.id)
		if err != nil {
			return false, false, err
		}
	} else if err = w.insert(pair, hashed, one, &next); err != nil {
		return false, false, err
	}
	for _, key := range keys {
		for _, u := range alike {
			if u.id != next.id {
				if _, err = w.exec("DELETE FROM tm_contexts WHERE unit = ? AND key = ?", u.id, key); err != nil {
					return false, false, err
				}
			}
		}
		if _, err = w.exec("INSERT OR IGNORE INTO tm_contexts (unit, key) VALUES (?, ?)", next.id, key); err != nil {
			return false, false, err
		}
	}
	return true, at < 0, nil
}

func (w *writer) insert(pair, hashed int64, one prepared, u *unit) error {
	var last sql.NullInt64
	if err := w.row("SELECT max(id) FROM tm_units").Scan(&last); err != nil {
		return err
	}
	length := min(len(one.folded), lengthCap)
	u.id = (last.Int64>>8+1)<<8 | int64(length)
	if _, err := w.exec(`INSERT INTO tm_units (id, pair, same, fold, source, target, who, stamp, document, note, creator, created, uses)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		u.id, pair, hashed, foldOf(one), u.source, u.target, u.who, u.when, u.document, u.note, u.creator, u.created, u.uses); err != nil {
		return err
	}
	list := mapped(distinct(one.folded), hashToken)
	if _, err := w.exec("INSERT INTO tm_words (rowid, body) VALUES (?, ?)", u.id, indexBody(pair, length, list)); err != nil {
		return err
	}
	for _, h := range list {
		w.count(pair, h, 1)
	}
	return nil
}

func foldOf(p prepared) int64 {
	return hash64(strings.Join(p.folded, "\x00"))
}

func (s *Store) Add(ctx context.Context, workspaceID string, e Entry) error {
	return s.write(ctx, workspaceID, func(w *writer) error {
		var keys []string
		if key := contextKey(e.Meta.Before, e.Meta.After); key != "" {
			keys = []string{key}
		}
		_, _, err := w.put(e, keys, false)
		return err
	})
}

func (s *Store) Delete(ctx context.Context, workspaceID, id string) error {
	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return store.ErrNotFound
	}
	return s.write(ctx, workspaceID, func(w *writer) error {
		var pair int64
		var source, src string
		err := w.row(`SELECT u.pair, u.source, p.src FROM tm_units u JOIN tm_pairs p ON p.id = u.pair
			WHERE u.id = ? AND p.workspace_id = ?`, n, workspaceID).Scan(&pair, &source, &src)
		if err != nil {
			return store.NoRows(err)
		}
		for _, t := range distinct(prepare(normalise(source), byCharacter(src)).folded) {
			w.count(pair, hashToken(t), -1)
		}
		_, err = w.exec("DELETE FROM tm_units WHERE id = ?", n)
		return err
	})
}

func (s *Store) Count(ctx context.Context, workspaceID string) (int, error) {
	if workspaceID == "" {
		return 0, ErrWorkspace
	}
	var n int
	err := s.db.R.QueryRowContext(ctx, `SELECT count(*) FROM tm_units u JOIN tm_pairs p ON p.id = u.pair
		WHERE p.workspace_id = ?`, workspaceID).Scan(&n)
	return n, err
}

type pairRow struct {
	id       int64
	src, tgt string
}

func (s *Store) pairs(ctx context.Context, workspaceID, src, tgt string) ([]pairRow, error) {
	if workspaceID == "" {
		return nil, ErrWorkspace
	}
	rows, err := s.db.R.QueryContext(ctx, "SELECT id, src, tgt FROM tm_pairs WHERE workspace_id = ? ORDER BY id", workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []pairRow
	for rows.Next() {
		var p pairRow
		if err := rows.Scan(&p.id, &p.src, &p.tgt); err != nil {
			return nil, err
		}
		if (src == "" || fits(p.src, src)) && (tgt == "" || fits(p.tgt, tgt)) {
			out = append(out, p)
		}
	}
	return out, rows.Err()
}

type marked struct {
	mark int
	unit unit
}

type search struct {
	ctx   context.Context
	db    store.Querier
	query prepared
	chars bool
	least int
	limit int
	found map[int64]marked
}

func (s *Store) Lookup(ctx context.Context, workspaceID, text, src, tgt string, prev, next string, limit int) ([]Match, error) {
	if langKey(src) == "" || langKey(tgt) == "" {
		return nil, ErrLanguage
	}
	if tooLong(text) {
		return nil, ErrTooLong
	}
	pairs, err := s.pairs(ctx, workspaceID, src, tgt)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 5
	}
	chars := byCharacter(src)
	q := &search{ctx: ctx, db: s.db.R, query: prepare(normalise(text), chars), chars: chars, least: 7000, limit: limit, found: map[int64]marked{}}
	out := []Match{}
	if q.query.normal == "" {
		return out, nil
	}
	key := contextKey(prev, next)
	for _, p := range pairs {
		if err := q.exact(p.id, key); err != nil {
			return nil, err
		}
	}
	for _, p := range pairs {
		if err := q.near(p.id); err != nil {
			return nil, err
		}
	}
	list := make([]marked, 0, len(q.found))
	for _, m := range q.found {
		if m.mark >= q.least {
			list = append(list, m)
		}
	}
	slices.SortFunc(list, func(a, b marked) int {
		return cmp.Or(cmp.Compare(b.mark, a.mark), cmp.Compare(b.unit.when, a.unit.when),
			cmp.Compare(a.unit.source, b.unit.source), cmp.Compare(a.unit.target, b.unit.target), cmp.Compare(a.unit.id, b.unit.id))
	})
	for _, m := range list[:min(limit, len(list))] {
		u := m.unit
		out = append(out, Match{ID: strconv.FormatInt(u.id, 10), Source: u.source, Target: u.target, Score: float64(m.mark) / full,
			Meta: Meta{Who: u.who, When: u.when, Document: u.document, Note: u.note, Creator: u.creator, Created: u.created, Uses: u.uses}})
	}
	return out, nil
}

func (q *search) weigh(list []unit) {
	for _, u := range list {
		if _, seen := q.found[u.id]; !seen {
			q.found[u.id] = marked{compare(q.query, prepare(normalise(u.source), q.chars)), u}
		}
	}
}

func (q *search) exact(pair int64, key string) error {
	list, err := readUnits(q.ctx, q.db, "SELECT "+unitColumns+" FROM tm_units WHERE pair = ? AND same = ?", pair, hash64(q.query.normal))
	if err != nil {
		return err
	}
	for _, u := range list {
		if normalise(u.source) != q.query.normal {
			continue
		}
		mark := full
		if key != "" {
			var one int
			err := q.db.QueryRowContext(q.ctx, "SELECT 1 FROM tm_contexts WHERE unit = ? AND key = ?", u.id, key).Scan(&one)
			if err == nil {
				mark = inContext
			} else if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
		}
		q.found[u.id] = marked{mark, u}
	}
	if len(q.query.tokens) == 0 {
		return nil
	}
	list, err = readUnits(q.ctx, q.db, "SELECT "+unitColumns+" FROM tm_units WHERE pair = ? AND fold = ? ORDER BY stamp DESC LIMIT ?", pair, foldOf(q.query), sameKeep)
	q.weigh(list)
	return err
}

type weighted struct {
	hashed string
	weight int
	known  int
}

func (q *search) near(pair int64) error {
	size := len(q.query.folded)
	if size == 0 {
		return nil
	}
	low, high := min((q.least*size+full-1)/full, lengthCap), min(full*size/q.least, lengthCap)
	weights := map[string]int{}
	for _, t := range q.query.folded {
		weights[hashToken(t)]++
	}
	order := make([]weighted, 0, len(weights))
	for h, n := range weights {
		w := weighted{hashed: h, weight: n}
		err := q.db.QueryRowContext(q.ctx, "SELECT n FROM tm_counts WHERE pair = ? AND token = ?", pair, h).Scan(&w.known)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		order = append(order, w)
	}
	slices.SortFunc(order, func(a, b weighted) int {
		return cmp.Or(cmp.Compare(a.known, b.known), cmp.Compare(a.hashed, b.hashed))
	})
	hits := map[int64]int{}
	first, last := band(low), band(high)
	seen := make([]int, last+1)
	open := make([]int, last+1)
	for part := first; part <= last; part++ {
		shortest := low
		if part > first {
			shortest = bands[part-1]
		}
		open[part] = size - (q.least*max(size, shortest)+full-1)/full
	}
	reach := func(id int64, shared int) int {
		length := int(id & lengthCap)
		shared += size - seen[band(length)]
		if length < lengthCap {
			shared = min(shared, length)
		}
		return full * shared / max(size, length)
	}
	prune := func() {
		for id, shared := range hits {
			if reach(id, shared) < q.least {
				delete(hits, id)
			}
		}
	}
	looked := make([][]bool, len(order))
	for i, t := range order {
		looked[i] = make([]bool, last+1)
		var parts []int
		for part := first; part <= last; part++ {
			if seen[part] <= open[part] {
				parts = append(parts, part)
				looked[i][part] = true
			}
		}
		if len(parts) == 0 {
			break
		}
		if err := q.postings(pair, t, parts, low, high, true, hits); err != nil {
			return err
		}
		for _, part := range parts {
			seen[part] += t.weight
		}
	}
	prune()
	for i, t := range order {
		if len(hits) <= direct || len(hits) <= fuzzyKeep && t.known > probeCost*len(hits) {
			break
		}
		var parts []int
		for part := first; part <= last; part++ {
			if looked[i] == nil || !looked[i][part] {
				parts = append(parts, part)
			}
		}
		if len(parts) == 0 {
			continue
		}
		if err := q.postings(pair, t, parts, low, high, false, hits); err != nil {
			return err
		}
		for _, part := range parts {
			seen[part] += t.weight
		}
		prune()
	}
	type wait struct {
		reach int
		id    int64
	}
	waiting := make([]wait, 0, len(hits))
	for id, shared := range hits {
		if _, seen := q.found[id]; !seen {
			waiting = append(waiting, wait{reach(id, shared), id})
		}
	}
	slices.SortFunc(waiting, func(a, b wait) int { return cmp.Or(cmp.Compare(b.reach, a.reach), cmp.Compare(b.id, a.id)) })
	waiting = waiting[:min(len(waiting), fuzzyKeep)]
	for part := range slices.Chunk(waiting, direct) {
		if worst := q.worst(); worst > 0 {
			part = slices.DeleteFunc(part, func(w wait) bool { return w.reach < worst })
			if len(part) == 0 {
				return nil
			}
		}
		args := make([]any, len(part))
		for i, w := range part {
			args[i] = w.id
		}
		list, err := readUnits(q.ctx, q.db, "SELECT "+unitColumns+" FROM tm_units WHERE id IN (?"+strings.Repeat(", ?", len(args)-1)+")", args...)
		if err != nil {
			return err
		}
		q.weigh(list)
	}
	return nil
}

func (q *search) worst() int {
	if len(q.found) < q.limit {
		return 0
	}
	marks := make([]int, 0, len(q.found))
	for _, m := range q.found {
		marks = append(marks, m.mark)
	}
	slices.Sort(marks)
	return marks[len(marks)-q.limit]
}

func (q *search) postings(pair int64, t weighted, parts []int, low, high int, opening bool, hits map[int64]int) error {
	if t.known <= 0 {
		return nil
	}
	body := make([]string, len(parts))
	for i, part := range parts {
		body[i] = indexWord(pair, part, t.hashed)
	}
	rows, err := q.db.QueryContext(q.ctx, "SELECT rowid FROM tm_words WHERE tm_words MATCH ? AND (rowid & 255) BETWEEN ? AND ?", strings.Join(body, " OR "), low, high)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return err
		}
		if _, there := hits[id]; there || opening {
			hits[id] += t.weight
		}
	}
	return rows.Err()
}
