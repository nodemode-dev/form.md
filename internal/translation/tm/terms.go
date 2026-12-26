package tm

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/nodemode-ai/form.md/internal/store"
)

const (
	maxTerm = 500
	maxNote = 10_000

	nameColumns = "id, concept, lang, term, status, exact, forms, note, gender, pos"
)

var (
	errTermEmpty = errors.New("a term is empty")
	errTermLong  = fmt.Errorf("a term is longer than %d characters", maxTerm)

	statuses = []string{StatusPreferred, StatusAllowed, StatusForbidden}
	statusIn = map[string]string{
		"preferredterm-admn-sts":  StatusPreferred,
		"admittedterm-admn-sts":   StatusAllowed,
		"deprecatedterm-admn-sts": StatusForbidden,
		"supersededterm-admn-sts": StatusForbidden,
		"preferred":               StatusPreferred,
		"allowed":                 StatusAllowed,
		"admitted":                StatusAllowed,
		"approved":                StatusPreferred,
		"forbidden":               StatusForbidden,
		"deprecated":              StatusForbidden,
		"superseded":              StatusForbidden,
	}
)

type name struct {
	id      int64
	concept int64
	lang    string
	term    string
	status  string
	exact   bool
	forms   []string
	note    string
	gender  string
	pos     string
}

type concept struct {
	id                        int64
	definition, subject, note string
	names                     []name
}

func formsOf(in []string) []string {
	out := []string{}
	for _, part := range in {
		part = strings.ReplaceAll(normalise(part), "|", " ")
		if strings.Trim(part, "* ") != "" && !slices.Contains(out, part) {
			out = append(out, part)
		}
	}
	return out
}

func splitForms(value string) []string {
	if value == "" {
		return []string{}
	}
	return formsOf(strings.Split(value, "|"))
}

func caseName(exact bool) string {
	if exact {
		return CaseExact
	}
	return CaseAny
}

type spans struct {
	text    []token
	lowered []string
}

func spansOf(normal, lang string) spans {
	s := spans{text: tokenise(normal, byCharacter(lang))}
	s.lowered = mapped(words(s.text), lower)
	return s
}

type place struct{ start, end int }

type pattern struct {
	tokens  []string
	opening bool
}

func patterns(term string, forms []string, lang string) []pattern {
	out := []pattern{{tokens: words(tokenise(term, byCharacter(lang)))}}
	for _, form := range forms {
		body, opening := strings.CutSuffix(form, "*")
		out = append(out, pattern{words(tokenise(normalise(body), byCharacter(lang))), opening})
	}
	return out
}

func places(in spans, term string, forms []string, exact bool, lang string) []place {
	var out []place
	for _, p := range patterns(term, forms, lang) {
		size := len(p.tokens)
		if size == 0 {
			continue
		}
		wanted := p.tokens
		if !exact {
			wanted = mapped(wanted, lower)
		}
		for at := 0; at+size <= len(in.text); at++ {
			good := true
			for i, w := range wanted {
				have := in.lowered[at+i]
				if exact {
					have = in.text[at+i].text
				}
				if have != w && !(p.opening && i == size-1 && strings.HasPrefix(have, w)) {
					good = false
					break
				}
			}
			if good {
				out = append(out, place{in.text[at].start, in.text[at+size-1].end})
			}
		}
	}
	slices.SortFunc(out, func(a, b place) int { return cmp.Or(cmp.Compare(a.start, b.start), cmp.Compare(a.end, b.end)) })
	return slices.Compact(out)
}

type spot[T any] struct {
	place
	what T
}

func outermost[T any](in []spot[T]) []spot[T] {
	slices.SortStableFunc(in, func(a, b spot[T]) int {
		return cmp.Or(cmp.Compare(a.start, b.start), cmp.Compare(b.end, a.end))
	})
	var out []spot[T]
	reach, from := -1, -1
	for _, s := range in {
		if s.end < reach || s.end == reach && s.start > from {
			continue
		}
		if s.end > reach {
			reach, from = s.end, s.start
		}
		out = append(out, s)
	}
	return out
}

func starts(term string, forms []string, lang string) []string {
	var out []string
	for _, p := range patterns(term, forms, lang) {
		switch {
		case len(p.tokens) == 0:
		case p.opening && len(p.tokens) == 1:
			out = append(out, "*")
		default:
			out = append(out, lower(p.tokens[0]))
		}
	}
	return distinct(out)
}

func termText(term string) (string, error) {
	term = normalise(term)
	if term == "" {
		return "", errTermEmpty
	}
	if utf8.RuneCountInString(term) > maxTerm {
		return "", errTermLong
	}
	return term, nil
}

func shorten(text string) string {
	text = clean(text)
	if len(text) <= maxNote {
		return text
	}
	return string([]rune(text)[:min(maxNote, utf8.RuneCountInString(text))])
}

func (w *writer) concept(definition, subject, note string) (int64, error) {
	res, err := w.exec("INSERT INTO tm_concepts (workspace_id, definition, subject, note) VALUES (?, ?, ?, ?)",
		w.workspace, shorten(definition), shorten(subject), shorten(note))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (w *writer) name(n name) (int64, error) {
	_, err := w.exec(`INSERT INTO tm_names (workspace_id, concept, lang, term, status, exact, forms, note, gender, pos)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT (concept, lang, term) DO UPDATE SET status = excluded.status,
		exact = excluded.exact, forms = excluded.forms, note = excluded.note, gender = excluded.gender, pos = excluded.pos`,
		w.workspace, n.concept, n.lang, n.term, n.status, store.Bool(n.exact), strings.Join(n.forms, "|"), shorten(n.note), shorten(n.gender), shorten(n.pos))
	if err != nil {
		return 0, err
	}
	if err := w.row("SELECT id FROM tm_names WHERE concept = ? AND lang = ? AND term = ?", n.concept, n.lang, n.term).Scan(&n.id); err != nil {
		return 0, err
	}
	return n.id, w.starts(n)
}

func (w *writer) starts(n name) error {
	if _, err := w.exec("DELETE FROM tm_starts WHERE name = ?", n.id); err != nil {
		return err
	}
	for _, t := range starts(n.term, n.forms, n.lang) {
		if _, err := w.exec("INSERT INTO tm_starts (workspace_id, lang, token, name) VALUES (?, ?, ?, ?)", w.workspace, n.lang, t, n.id); err != nil {
			return err
		}
	}
	return nil
}

func checkedTerm(t Term) (Term, error) {
	var err error
	if t.Source, err = termText(t.Source); err != nil {
		return t, err
	}
	if t.Target, err = termText(t.Target); err != nil {
		return t, err
	}
	t.Src, t.Tgt = tagForm(t.Src), tagForm(t.Tgt)
	if t.Src == "" || t.Tgt == "" {
		return t, ErrLanguage
	}
	t.Status = cmp.Or(t.Status, StatusPreferred)
	if !slices.Contains(statuses, t.Status) {
		return t, fmt.Errorf("the status %.40q is not known", t.Status)
	}
	t.Case, t.SourceCase = cmp.Or(t.Case, CaseAny), cmp.Or(t.SourceCase, CaseAny)
	for _, rule := range []string{t.Case, t.SourceCase} {
		if rule != CaseAny && rule != CaseExact {
			return t, fmt.Errorf("the case rule %.40q is not known", rule)
		}
	}
	t.Forms, t.SourceForms = formsOf(t.Forms), formsOf(t.SourceForms)
	return t, nil
}

func (w *writer) term(t Term) (Term, error) {
	t, err := checkedTerm(t)
	if err != nil {
		return t, err
	}
	one := name{lang: t.Src, term: t.Source, status: StatusAllowed}
	var forms string
	err = w.row(`SELECT id, concept, exact, forms, status, note, gender, pos FROM tm_names
		WHERE workspace_id = ? AND lang = ? AND term = ? ORDER BY concept LIMIT 1`, w.workspace, t.Src, t.Source).
		Scan(&one.id, &one.concept, &one.exact, &forms, &one.status, &one.note, &one.gender, &one.pos)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return t, err
	}
	if err != nil {
		if one.concept, err = w.concept(t.Definition, t.Subject, ""); err != nil {
			return t, err
		}
	} else if _, err = w.exec(`UPDATE tm_concepts SET definition = coalesce(nullif(?, ''), definition),
		subject = coalesce(nullif(?, ''), subject) WHERE id = ?`, shorten(t.Definition), shorten(t.Subject), one.concept); err != nil {
		return t, err
	}
	one.exact = one.exact || t.SourceCase == CaseExact
	one.forms = formsOf(append(splitForms(forms), t.SourceForms...))
	if one.id, err = w.name(one); err != nil {
		return t, err
	}
	two := name{concept: one.concept, lang: t.Tgt, term: t.Target, status: t.Status, exact: t.Case == CaseExact, forms: t.Forms, note: t.Note, gender: t.Gender, pos: t.Pos}
	if two.id, err = w.name(two); err != nil {
		return t, err
	}
	c := concept{id: one.concept}
	if err := w.row("SELECT definition, subject FROM tm_concepts WHERE id = ?", c.id).Scan(&c.definition, &c.subject); err != nil {
		return t, err
	}
	return termOf(c, one, two), nil
}

func termOf(c concept, one, two name) Term {
	return Term{
		ID:      strconv.FormatInt(one.id, 10) + "-" + strconv.FormatInt(two.id, 10),
		Concept: strconv.FormatInt(c.id, 10),
		Source:  one.term, Target: two.term, Src: one.lang, Tgt: two.lang,
		Status: two.status, Case: caseName(two.exact), SourceCase: caseName(one.exact),
		Forms: two.forms, SourceForms: one.forms,
		Note: two.note, Definition: c.definition, Subject: c.subject, Gender: two.gender, Pos: two.pos,
	}
}

func (s *Store) TermAdd(ctx context.Context, workspaceID string, t Term) (Term, error) {
	err := s.write(ctx, workspaceID, func(w *writer) error {
		var err error
		t, err = w.term(t)
		return err
	})
	return t, err
}

func (s *Store) TermDelete(ctx context.Context, workspaceID, id string) error {
	a, b, _ := strings.Cut(id, "-")
	one, err1 := strconv.ParseInt(a, 10, 64)
	two, err2 := strconv.ParseInt(b, 10, 64)
	if err1 != nil || err2 != nil {
		return store.ErrNotFound
	}
	return s.write(ctx, workspaceID, func(w *writer) error {
		var id int64
		var src, tgt string
		if err := w.row(`SELECT s.concept, s.lang, t.lang FROM tm_names s JOIN tm_names t ON t.concept = s.concept
			WHERE s.id = ? AND t.id = ? AND s.id <> t.id AND s.workspace_id = ?`, one, two, workspaceID).Scan(&id, &src, &tgt); err != nil {
			return store.NoRows(err)
		}
		count := func(lang string) (n int, err error) {
			err = w.row("SELECT count(*) FROM tm_names WHERE concept = ? AND lang = ?", id, lang).Scan(&n)
			return n, err
		}
		sources, err := count(src)
		if err != nil {
			return err
		}
		targets, err := count(tgt)
		if err != nil {
			return err
		}
		gone := two
		if targets == 1 && sources > 1 {
			gone = one
		}
		if _, err := w.exec("DELETE FROM tm_names WHERE id = ?", gone); err != nil {
			return err
		}
		_, err = w.exec("DELETE FROM tm_concepts WHERE id = ? AND (SELECT count(DISTINCT lang) FROM tm_names WHERE concept = ?) < 2", id, id)
		return err
	})
}

func scanName(r scanner) (name, error) {
	var n name
	var forms string
	err := r.Scan(&n.id, &n.concept, &n.lang, &n.term, &n.status, &n.exact, &forms, &n.note, &n.gender, &n.pos)
	n.forms = splitForms(forms)
	return n, err
}

func readNames(ctx context.Context, q store.Querier, query string, args ...any) ([]name, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []name
	for rows.Next() {
		n, err := scanName(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func marks(n int) string {
	return "(?" + strings.Repeat(", ?", n-1) + ")"
}

func (s *Store) languages(ctx context.Context, workspaceID, fit string) ([]any, error) {
	rows, err := s.db.R.QueryContext(ctx, "SELECT DISTINCT lang FROM tm_names WHERE workspace_id = ?", workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []any
	for rows.Next() {
		var lang string
		if err := rows.Scan(&lang); err != nil {
			return nil, err
		}
		if fits(lang, fit) {
			out = append(out, lang)
		}
	}
	return out, rows.Err()
}

func (s *Store) concepts(ctx context.Context, ids []int64) (map[int64]concept, error) {
	out := map[int64]concept{}
	for part := range slices.Chunk(ids, direct) {
		args := make([]any, len(part))
		for i, id := range part {
			args[i] = id
		}
		rows, err := s.db.R.QueryContext(ctx, "SELECT id, definition, subject, note FROM tm_concepts WHERE id IN "+marks(len(args)), args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var c concept
			if err := rows.Scan(&c.id, &c.definition, &c.subject, &c.note); err != nil {
				rows.Close()
				return nil, err
			}
			out[c.id] = c
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			return nil, err
		}
		names, err := readNames(ctx, s.db.R, "SELECT "+nameColumns+" FROM tm_names WHERE concept IN "+marks(len(args))+" ORDER BY lang, id", args...)
		if err != nil {
			return nil, err
		}
		for _, n := range names {
			c := out[n.concept]
			c.names = append(c.names, n)
			out[n.concept] = c
		}
	}
	return out, nil
}

func (s *Store) TermFind(ctx context.Context, workspaceID, text, src, tgt string) ([]TermHit, error) {
	if workspaceID == "" {
		return nil, ErrWorkspace
	}
	if langKey(src) == "" || langKey(tgt) == "" {
		return nil, ErrLanguage
	}
	if tooLong(text) {
		return nil, ErrTooLong
	}
	out := []TermHit{}
	in := spansOf(normalise(text), src)
	langs, err := s.languages(ctx, workspaceID, src)
	if err != nil || len(langs) == 0 || len(in.text) == 0 {
		return out, err
	}
	names := map[int64]name{}
	for _, lang := range langs {
		for part := range slices.Chunk(append(distinct(in.lowered), "*"), direct) {
			args := []any{workspaceID, lang}
			for _, t := range part {
				args = append(args, t)
			}
			list, err := readNames(ctx, s.db.R, "SELECT "+nameColumns+" FROM tm_names WHERE id IN (SELECT name FROM tm_starts WHERE workspace_id = ? AND lang = ? AND token IN "+marks(len(part))+")", args...)
			if err != nil {
				return nil, err
			}
			for _, n := range list {
				names[n.id] = n
			}
		}
	}
	var found []spot[name]
	for _, n := range names {
		for _, p := range places(in, n.term, n.forms, n.exact, src) {
			found = append(found, spot[name]{p, n})
		}
	}
	found = outermost(found)
	var ids []int64
	for _, f := range found {
		ids = append(ids, f.what.concept)
	}
	slices.Sort(ids)
	about, err := s.concepts(ctx, slices.Compact(ids))
	if err != nil {
		return nil, err
	}
	for _, f := range found {
		c := about[f.what.concept]
		for _, other := range c.names {
			if fits(other.lang, tgt) && other.id != f.what.id {
				out = append(out, TermHit{termOf(c, f.what, other), f.start, f.end})
			}
		}
	}
	slices.SortFunc(out, func(a, b TermHit) int {
		return cmp.Or(cmp.Compare(a.Start, b.Start), cmp.Compare(b.End, a.End),
			cmp.Compare(slices.Index(statuses, a.Status), slices.Index(statuses, b.Status)),
			cmp.Compare(a.Target, b.Target), cmp.Compare(a.ID, b.ID))
	})
	return out, nil
}

func (s *Store) TermList(ctx context.Context, workspaceID string, q TermQuery) ([]Term, error) {
	if workspaceID == "" {
		return nil, ErrWorkspace
	}
	out := []Term{}
	where, args := "s.workspace_id = ?", []any{workspaceID}
	side := func(column, fit string, not bool) (bool, error) {
		langs, err := s.languages(ctx, workspaceID, fit)
		if err != nil || len(langs) == 0 {
			return not, err
		}
		in := " IN "
		if not {
			in = " NOT IN "
		}
		where += " AND " + column + in + marks(len(langs))
		args = append(args, langs...)
		return true, nil
	}
	first := "SELECT f.lang FROM tm_names f WHERE f.concept = s.concept ORDER BY f.id LIMIT 1"
	type want struct {
		column, fit string
		not         bool
	}
	var wants []want
	switch {
	case q.Src != "" && q.Tgt != "":
		wants = []want{{"s.lang", q.Src, false}, {"t.lang", q.Tgt, false}}
	case q.Src != "":
		wants = []want{{"s.lang", q.Src, false}, {"t.lang", q.Src, true}}
	case q.Tgt != "":
		wants = []want{{"t.lang", q.Tgt, false}, {"s.lang", q.Tgt, true}}
	default:
		where += " AND s.lang = (" + first + ") AND t.lang <> s.lang"
	}
	for _, w := range wants {
		if ok, err := side(w.column, w.fit, w.not); err != nil || !ok {
			return out, err
		}
	}
	if search := normalise(q.Search); search != "" {
		like := "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(search) + "%"
		where += ` AND (s.term LIKE ? ESCAPE '\' OR t.term LIKE ? ESCAPE '\')`
		args = append(args, like, like)
	}
	limit := q.Limit
	if limit <= 0 {
		limit = -1
	}
	rows, err := s.db.R.QueryContext(ctx, `SELECT s.id, s.lang, s.term, s.exact, s.forms, t.id, t.lang, t.term, t.status, t.exact, t.forms, t.note, t.gender, t.pos,
		c.id, c.definition, c.subject FROM tm_names s JOIN tm_names t ON t.concept = s.concept AND t.id <> s.id JOIN tm_concepts c ON c.id = s.concept
		WHERE `+where+` ORDER BY s.term COLLATE NOCASE, s.term, s.id, t.lang, t.id LIMIT ? OFFSET ?`, append(args, limit, max(0, q.Offset))...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var a, b name
		var c concept
		var forms, others string
		if err := rows.Scan(&a.id, &a.lang, &a.term, &a.exact, &forms, &b.id, &b.lang, &b.term, &b.status, &b.exact, &others, &b.note, &b.gender, &b.pos,
			&c.id, &c.definition, &c.subject); err != nil {
			return nil, err
		}
		a.forms, b.forms = splitForms(forms), splitForms(others)
		out = append(out, termOf(c, a, b))
	}
	return out, rows.Err()
}

func readAll(r io.Reader) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(r, MaxDocument+1))
	if err == nil && len(raw) > MaxDocument {
		err = ErrTooLarge
	}
	return raw, err
}

func (s *Store) ImportTermsCSV(ctx context.Context, workspaceID string, r io.Reader, opt ImportOptions) (ImportResult, error) {
	result := ImportResult{Problems: []string{}}
	if workspaceID == "" {
		return result, ErrWorkspace
	}
	if langKey(opt.Src) == "" || langKey(opt.Tgt) == "" {
		return result, ErrLanguage
	}
	raw, err := readAll(r)
	if err != nil {
		return result, err
	}
	if !utf8.Valid(raw) {
		return result, &FileError{Msg: "the file is not UTF-8 text"}
	}
	text := strings.TrimPrefix(string(raw), "\uFEFF")
	first, _, _ := strings.Cut(text, "\n")
	in := csv.NewReader(strings.NewReader(text))
	in.LazyQuotes, in.FieldsPerRecord, in.Comma = true, -1, ','
	for _, mark := range ";\t" {
		if strings.Count(first, string(mark)) > strings.Count(first, string(in.Comma)) {
			in.Comma = mark
		}
	}
	type row struct {
		line int
		term Term
	}
	var list []row
	var columns []string
	for {
		cells, err := in.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return result, &FileError{Msg: "the file cannot be read: " + err.Error()}
		}
		if columns == nil {
			for _, c := range cells {
				columns = append(columns, strings.ToLower(strings.TrimSpace(c)))
			}
			if slices.Contains(columns, "source") && slices.Contains(columns, "target") {
				continue
			}
			columns = []string{"source", "target", "status", "note"}
		}
		line, _ := in.FieldPos(0)
		if strings.TrimSpace(strings.Join(cells, "")) == "" {
			continue
		}
		result.Read++
		t := Term{Src: opt.Src, Tgt: opt.Tgt}
		var bad error
		for i, cell := range cells[:min(len(cells), len(columns))] {
			if cell = strings.TrimSpace(cell); cell == "" {
				continue
			}
			switch columns[i] {
			case "source":
				t.Source = cell
			case "target":
				t.Target = cell
			case "status":
				if t.Status = statusIn[strings.ToLower(cell)]; t.Status == "" {
					bad = fmt.Errorf("the status %.40q is not known", cell)
				}
			case "case":
				t.Case = strings.ToLower(cell)
			case "forms":
				t.Forms = splitForms(cell)
			case "note":
				t.Note = cell
			case "definition":
				t.Definition = cell
			case "subject":
				t.Subject = cell
			}
		}
		if bad == nil {
			t, bad = checkedTerm(t)
		}
		if bad != nil {
			result.skip(line, bad.Error())
			continue
		}
		list = append(list, row{line, t})
	}
	err = s.write(ctx, workspaceID, func(w *writer) error {
		for _, r := range list {
			if _, err := w.term(r.term); err != nil {
				return err
			}
		}
		return nil
	})
	if err == nil {
		result.Added = len(list)
	}
	return result, err
}
