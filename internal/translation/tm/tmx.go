package tm

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	maxProblems = 100
	maxHeld     = 64 << 20
)

var contextForm = regexp.MustCompile(`^[0-9a-f]{16} [0-9a-f]{16}$`)

func (r *ImportResult) skip(line int, message string) {
	r.Skipped++
	r.problem(line, message)
}

func (r *ImportResult) problem(line int, message string) {
	if len(r.Problems) < maxProblems {
		r.Problems = append(r.Problems, (&FileError{Msg: message, Line: line}).Error())
	}
}

type tmxEntry struct {
	entry Entry
	keys  []string
}

func tmxRoot(n *node) error {
	if n.name != "tmx" {
		return &FileError{Msg: "this is not a TMX file", Line: n.line}
	}
	return nil
}

func seekable(r io.Reader) (io.ReadSeeker, error) {
	if s, ok := r.(io.ReadSeeker); ok {
		return s, nil
	}
	held, err := io.ReadAll(io.LimitReader(r, maxHeld+1))
	if err != nil {
		return nil, err
	}
	if len(held) > maxHeld {
		return nil, ErrTooLarge
	}
	return bytes.NewReader(held), nil
}

func (s *Store) ImportTMX(ctx context.Context, workspaceID string, r io.Reader, opt ImportOptions) (ImportResult, error) {
	result := ImportResult{Problems: []string{}}
	if workspaceID == "" {
		return result, ErrWorkspace
	}
	in, err := seekable(r)
	if err != nil {
		return result, err
	}
	start, err := in.Seek(0, io.SeekCurrent)
	if err != nil {
		return result, err
	}
	if err := stream(in, MaxTMX, tmxRoot, []string{"header", "tu"}, func(*node) error { return ctx.Err() }); err != nil {
		return result, err
	}
	if _, err := in.Seek(start, io.SeekStart); err != nil {
		return result, err
	}
	var batch []tmxEntry
	store := func() error {
		added, merged := 0, 0
		err := s.write(ctx, workspaceID, func(w *writer) error {
			for _, e := range batch {
				_, fresh, err := w.put(e.entry, e.keys, true)
				if err != nil {
					return err
				}
				if fresh {
					added++
				} else {
					merged++
				}
			}
			return nil
		})
		if err == nil {
			result.Added += added
			result.Merged += merged
			batch = batch[:0]
		}
		return err
	}
	header := ""
	err = stream(in, MaxTMX, tmxRoot, []string{"header", "tu"}, func(n *node) error {
		if n.name == "header" {
			header = n.attrs["srclang"]
			return nil
		}
		result.Read++
		batch = append(batch, tmxEntries(n, header, opt, &result)...)
		if len(batch) < batchSize {
			return nil
		}
		return store()
	})
	if err == nil && len(batch) > 0 {
		err = store()
	}
	return result, err
}

type tuv struct {
	lang string
	node *node
	seg  *node
}

func tmxEntries(n *node, header string, opt ImportOptions, result *ImportResult) []tmxEntry {
	var texts []tuv
	for _, t := range n.nodes("tuv") {
		lang := strings.TrimSpace(t.attrs["xml:lang"])
		if lang == "" {
			lang = strings.TrimSpace(t.attrs["lang"])
		}
		if seg := t.first("seg"); seg != nil && lang != "" {
			texts = append(texts, tuv{lang, t, seg})
		}
	}
	wish := opt.Src
	if wish == "" {
		wish = n.attrs["srclang"]
	}
	if wish == "" {
		wish = header
	}
	one := -1
	if wish != "" && wish != "*all*" {
		one = slices.IndexFunc(texts, func(t tuv) bool { return fits(t.lang, wish) })
	}
	if one < 0 && opt.Src == "" && len(texts) > 0 {
		one = 0
	}
	if one < 0 {
		result.skip(n.line, "the source language is missing")
		return nil
	}
	source := texts[one]
	var targets []tuv
	for i, t := range texts {
		if i == one {
			continue
		}
		if opt.Tgt != "" {
			if fits(t.lang, opt.Tgt) {
				targets = append(targets, t)
				break
			}
		} else if !fits(t.lang, source.lang) {
			targets = append(targets, t)
		}
	}
	if len(targets) == 0 {
		result.skip(n.line, "the target language is missing")
		return nil
	}
	head := tmxItems(source.seg)
	var out []tmxEntry
	for _, t := range targets {
		first, second, err := tmxNumber(head, tmxItems(t.seg))
		switch {
		case err != nil:
			result.skip(n.line, err.Error())
		case tooLong(first) || tooLong(second):
			result.skip(n.line, ErrTooLong.Error())
		case normalise(first) == "" || normalise(second) == "":
			result.skip(n.line, "a text is empty")
		default:
			meta, keys := tmxMeta(n, t.node)
			if meta.Who == "" {
				meta.Who = opt.Who
			}
			out = append(out, tmxEntry{Entry{Source: first, Target: second, Src: source.lang, Tgt: t.lang, Meta: meta}, keys})
		}
	}
	return out
}

func tmxMeta(n, t *node) (Meta, []string) {
	get := func(names ...string) string {
		for _, name := range names {
			for _, holder := range []*node{t, n} {
				if v := holder.attrs[name]; v != "" {
					return v
				}
			}
		}
		return ""
	}
	meta := Meta{
		Who:     get("changeid", "creationid"),
		When:    get("changedate", "creationdate"),
		Creator: get("creationid", "changeid"),
		Created: get("creationdate", "changedate"),
		Uses:    1,
	}
	if uses, err := strconv.Atoi(get("usagecount")); err == nil && uses > 0 && uses < 1_000_000_000 {
		meta.Uses = uses
	}
	var keys, notes []string
	for _, holder := range []*node{n, t} {
		for _, note := range holder.nodes("note") {
			if v := strings.TrimSpace(note.text()); v != "" {
				notes = append(notes, v)
			}
		}
		for _, prop := range holder.nodes("prop") {
			v := strings.TrimSpace(prop.text())
			switch prop.attrs["type"] {
			case "x-context":
				if contextForm.MatchString(v) {
					keys = append(keys, v)
				}
			case "x-document":
				if v != "" {
					meta.Document = v
				}
			}
		}
	}
	meta.Note = strings.Join(notes, "\n")
	return meta, keys
}

type tmxCode struct {
	name, x, i, text string
}

func tmxItems(seg *node) []any {
	var out []any
	for _, c := range seg.children {
		child, ok := c.(*node)
		if !ok {
			out = append(out, c)
			continue
		}
		switch child.name {
		case "bpt", "ept", "it", "ph", "ut":
			out = append(out, tmxCode{child.name, child.attrs["x"], child.attrs["i"], strings.TrimSpace(child.text())})
		case "hi":
			out = append(out, tmxItems(child)...)
		}
	}
	return out
}

func ownNumbers(items []any) map[int]bool {
	out := map[int]bool{}
	for _, item := range items {
		if text, ok := item.(string); ok {
			for _, m := range placeholder.FindAllStringSubmatch(text, -1) {
				if n, err := strconv.Atoi(m[1]); err == nil {
					out[n] = true
				}
			}
		}
	}
	return out
}

func shownNumber(text string) int {
	if m := ownNumber.FindStringSubmatch(text); m != nil {
		n, _ := strconv.Atoi(m[1])
		return n
	}
	return 0
}

func codesOf[T any](items []any) []T {
	var out []T
	for _, item := range items {
		if c, ok := item.(T); ok {
			out = append(out, c)
		}
	}
	return out
}

func spell(items []any, numbers []int) string {
	var b strings.Builder
	at := 0
	for _, item := range items {
		if text, ok := item.(string); ok {
			b.WriteString(text)
			continue
		}
		b.WriteString("{" + strconv.Itoa(numbers[at]) + "}")
		at++
	}
	return b.String()
}

func tmxNumber(source, target []any) (string, string, error) {
	codes, others := codesOf[tmxCode](source), codesOf[tmxCode](target)
	if len(codes) > maxCodes || len(others) > maxCodes {
		return "", "", fmt.Errorf("a text has more than %d inline codes", maxCodes)
	}
	literal := ownNumbers(append(slices.Clone(source), target...))
	keep := true
	used := map[int]bool{}
	first, second := make([]int, len(codes)), make([]int, len(others))
	for i, c := range codes {
		n := shownNumber(c.text)
		keep = keep && n > 0 && !literal[n] && !used[n]
		used[n], first[i] = true, n
	}
	for i, c := range others {
		n := shownNumber(c.text)
		keep = keep && n > 0 && !literal[n]
		second[i] = n
	}
	if !keep {
		value := 0
		following := func() int {
			for value++; literal[value]; value++ {
			}
			return value
		}
		taken := make([]bool, len(codes))
		for i := range codes {
			first[i] = following()
		}
		for i, c := range others {
			place := -1
			for _, test := range []func(tmxCode) bool{
				func(o tmxCode) bool { return c.x != "" && o.x == c.x },
				func(o tmxCode) bool { return c.i != "" && o.i == c.i },
				func(tmxCode) bool { return true },
			} {
				for p, o := range codes {
					if !taken[p] && o.name == c.name && test(o) {
						place = p
						break
					}
				}
				if place >= 0 {
					break
				}
			}
			if place < 0 {
				second[i] = following()
				continue
			}
			taken[place], second[i] = true, first[place]
		}
	}
	return spell(source, first), spell(target, second), nil
}

func (s *Store) ExportTMX(ctx context.Context, workspaceID string, w io.Writer, opt ExportOptions) (int, error) {
	pairs, err := s.pairs(ctx, workspaceID, opt.Src, opt.Tgt)
	if err != nil {
		return 0, err
	}
	srclang := "*all*"
	sources := map[string]bool{}
	for _, p := range pairs {
		sources[p.src] = true
	}
	if len(sources) == 1 {
		srclang = pairs[0].src
	}
	if _, err := io.WriteString(w, `<?xml version="1.0" encoding="UTF-8"?>`+"\n"+`<!DOCTYPE tmx SYSTEM "tmx14.dtd">`+"\n"+
		`<tmx version="1.4">`+"\n"+`<header creationtool="formtranslate" creationtoolversion="1" segtype="sentence" o-tmf="formtranslate" adminlang="en"`+
		attr("srclang", srclang)+` datatype="plaintext"/>`+"\n<body>\n"); err != nil {
		return 0, err
	}
	count := 0
	for _, p := range pairs {
		last := int64(0)
		for {
			list, err := readUnits(ctx, s.db.R, "SELECT "+unitColumns+" FROM tm_units WHERE pair = ? AND id > ? ORDER BY id LIMIT ?", p.id, last, batchSize)
			if err != nil {
				return count, err
			}
			if len(list) == 0 {
				break
			}
			end := list[len(list)-1].id
			keys, err := s.contexts(ctx, p.id, last, end)
			if err != nil {
				return count, err
			}
			last = end
			var b bytes.Buffer
			for _, u := range list {
				tmxUnit(&b, p, u, keys[u.id])
			}
			if _, err := w.Write(b.Bytes()); err != nil {
				return count, err
			}
			count += len(list)
		}
	}
	_, err = io.WriteString(w, "</body>\n</tmx>\n")
	return count, err
}

func (s *Store) contexts(ctx context.Context, pair, after, last int64) (map[int64][]string, error) {
	rows, err := s.db.R.QueryContext(ctx, `SELECT c.unit, c.key FROM tm_contexts c JOIN tm_units u ON u.id = c.unit
		WHERE c.unit > ? AND c.unit <= ? AND u.pair = ? ORDER BY c.unit, c.key`, after, last, pair)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64][]string{}
	for rows.Next() {
		var id int64
		var key string
		if err := rows.Scan(&id, &key); err != nil {
			return nil, err
		}
		out[id] = append(out[id], key)
	}
	return out, rows.Err()
}

var stampMarks = strings.NewReplacer("-", "", ":", "")

func tmxUnit(b *bytes.Buffer, p pairRow, u unit, keys []string) {
	b.WriteString("<tu" + attr("creationdate", stampMarks.Replace(u.created)) + attr("creationid", u.creator) +
		attr("changedate", stampMarks.Replace(u.when)) + attr("changeid", u.who) +
		attr("usagecount", strconv.Itoa(u.uses)) + attr("srclang", p.src) + ">\n")
	if u.note != "" {
		b.WriteString("<note>" + escape(u.note) + "</note>\n")
	}
	if u.document != "" {
		b.WriteString(`<prop type="x-document">` + escape(u.document) + "</prop>\n")
	}
	for _, key := range keys {
		b.WriteString(`<prop type="x-context">` + key + "</prop>\n")
	}
	for _, t := range [2][2]string{{p.src, u.source}, {p.tgt, u.target}} {
		b.WriteString("<tuv" + attr("xml:lang", t[0]) + "><seg>" +
			placeholder.ReplaceAllString(escape(t[1]), `<ph x="$1">{$1}</ph>`) + "</seg></tuv>\n")
	}
	b.WriteString("</tu>\n")
}
