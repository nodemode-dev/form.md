package tm

import (
	"bytes"
	"context"
	"io"
	"slices"
	"strconv"
	"strings"
)

var statusOut = map[string]string{
	StatusPreferred: "preferredTerm-admn-sts",
	StatusAllowed:   "admittedTerm-admn-sts",
	StatusForbidden: "deprecatedTerm-admn-sts",
}

type field struct{ kind, value string }

func fields(n *node, inner ...string) []field {
	var out []field
	for _, child := range n.nodes() {
		if slices.Contains(inner, child.name) {
			continue
		}
		kind := child.name
		switch child.name {
		case "descripGrp", "termGrp", "adminGrp", "termNoteGrp":
			out = append(out, fields(child)...)
			continue
		case "transacGrp", "transac", "ref", "xref":
			continue
		case "descrip", "termNote", "admin":
			kind = child.attrs["type"]
		}
		if value := normalise(child.text()); kind != "" && value != "" {
			out = append(out, field{kind, value})
		}
	}
	return out
}

func readName(section *node) name {
	n := name{status: StatusAllowed, forms: []string{}}
	var notes []string
	for _, f := range fields(section) {
		switch f.kind {
		case "term":
			if n.term == "" {
				n.term = f.value
			}
		case "administrativeStatus":
			if n.status = statusIn[strings.ToLower(f.value)]; n.status == "" {
				n.status = StatusAllowed
			}
		case "grammaticalGender":
			n.gender = f.value
		case "partOfSpeech":
			n.pos = f.value
		case "note":
			if f.value == "case: exact" {
				n.exact = true
			} else if forms, ok := strings.CutPrefix(f.value, "forms: "); ok {
				n.forms = splitForms(forms)
			} else {
				notes = append(notes, f.value)
			}
		}
	}
	n.note = strings.Join(notes, "\n")
	return n
}

func readConcept(n *node, result *ImportResult) concept {
	var c concept
	var notes []string
	keep := func(into *string, value string) {
		if *into == "" {
			*into = value
		}
	}
	for _, f := range fields(n, "langSec", "langSet") {
		switch f.kind {
		case "definition":
			keep(&c.definition, f.value)
		case "subjectField":
			keep(&c.subject, f.value)
		case "note":
			notes = append(notes, f.value)
		}
	}
	c.note = strings.Join(notes, "\n")
	for _, part := range n.nodes("langSec", "langSet") {
		lang := part.attrs["xml:lang"]
		if lang == "" {
			lang = part.attrs["lang"]
		}
		lang = tagForm(lang)
		for _, f := range fields(part, "termSec", "tig", "ntig") {
			if f.kind == "definition" {
				keep(&c.definition, f.value)
			}
		}
		for _, section := range part.nodes("termSec", "tig", "ntig") {
			one := readName(section)
			if one.term == "" || lang == "" {
				continue
			}
			one.lang = lang
			var err error
			if one.term, err = termText(one.term); err != nil {
				result.problem(n.line, err.Error())
				continue
			}
			c.names = append(c.names, one)
		}
	}
	return c
}

func (s *Store) ImportTBX(ctx context.Context, workspaceID string, r io.Reader, opt ImportOptions) (ImportResult, error) {
	result := ImportResult{Problems: []string{}}
	if workspaceID == "" {
		return result, ErrWorkspace
	}
	var list []concept
	err := stream(r, MaxDocument, func(n *node) error {
		if n.name != "tbx" && n.name != "martif" {
			return &FileError{Msg: "this is not a TBX file", Line: n.line}
		}
		return nil
	}, []string{"conceptEntry", "termEntry"}, func(n *node) error {
		result.Read++
		c := readConcept(n, &result)
		if opt.Src != "" || opt.Tgt != "" {
			c.names = slices.DeleteFunc(c.names, func(one name) bool {
				return !(opt.Src != "" && fits(one.lang, opt.Src) || opt.Tgt != "" && fits(one.lang, opt.Tgt))
			})
		}
		if len(c.names) == 0 {
			result.Skipped++
		} else {
			list = append(list, c)
		}
		return ctx.Err()
	})
	if err != nil {
		return result, err
	}
	added, merged := 0, 0
	err = s.write(ctx, workspaceID, func(w *writer) error {
		for _, c := range list {
			id, err := w.twin(c)
			if err != nil {
				return err
			}
			if id != 0 {
				merged++
			} else {
				added++
				if id, err = w.concept(c.definition, c.subject, c.note); err != nil {
					return err
				}
			}
			for _, n := range c.names {
				n.concept = id
				if _, err := w.name(n); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err == nil {
		result.Added, result.Merged = added, merged
	}
	return result, err
}

func (w *writer) twin(c concept) (int64, error) {
	first := c.names[0]
	st, err := w.stmt("SELECT concept FROM tm_names WHERE workspace_id = ? AND lang = ? AND term = ? ORDER BY concept")
	if err != nil {
		return 0, err
	}
	rows, err := st.QueryContext(w.ctx, w.workspace, first.lang, first.term)
	if err != nil {
		return 0, err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, err
		}
		ids = append(ids, id)
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}
	for _, id := range ids {
		var definition, subject string
		if err := w.row("SELECT definition, subject FROM tm_concepts WHERE id = ?", id).Scan(&definition, &subject); err != nil {
			return 0, err
		}
		if c.definition != "" && c.definition != definition || c.subject != "" && c.subject != subject {
			continue
		}
		all := true
		for _, n := range c.names {
			var there int
			if err := w.row("SELECT count(*) FROM tm_names WHERE concept = ? AND lang = ? AND term = ?", id, n.lang, n.term).Scan(&there); err != nil {
				return 0, err
			}
			if there == 0 {
				all = false
				break
			}
		}
		if all {
			return id, nil
		}
	}
	return 0, nil
}

func (s *Store) ExportTBX(ctx context.Context, workspaceID string, w io.Writer, opt ExportOptions) (int, error) {
	if workspaceID == "" {
		return 0, ErrWorkspace
	}
	if _, err := io.WriteString(w, `<?xml version="1.0" encoding="UTF-8"?>`+"\n"+
		`<tbx type="TBX-Basic" style="dca" xml:lang="en" xmlns="urn:iso:std:iso:30042:ed-2">`+"\n"+
		"<tbxHeader><fileDesc><sourceDesc><p>Terms written by formtranslate</p></sourceDesc></fileDesc></tbxHeader>\n<text><body>\n"); err != nil {
		return 0, err
	}
	count, last := 0, int64(0)
	for {
		ids, err := s.conceptIDs(ctx, workspaceID, last)
		if err != nil {
			return count, err
		}
		if len(ids) == 0 {
			break
		}
		last = ids[len(ids)-1]
		all, err := s.concepts(ctx, ids)
		if err != nil {
			return count, err
		}
		var b bytes.Buffer
		for _, id := range ids {
			c := all[id]
			if opt.Src != "" || opt.Tgt != "" {
				c.names = slices.DeleteFunc(c.names, func(n name) bool {
					return !(opt.Src != "" && fits(n.lang, opt.Src) || opt.Tgt != "" && fits(n.lang, opt.Tgt))
				})
			}
			if len(c.names) > 0 {
				tbxConcept(&b, c)
				count++
			}
		}
		if _, err := w.Write(b.Bytes()); err != nil {
			return count, err
		}
	}
	_, err := io.WriteString(w, "</body></text>\n</tbx>\n")
	return count, err
}

func (s *Store) conceptIDs(ctx context.Context, workspaceID string, after int64) ([]int64, error) {
	rows, err := s.db.R.QueryContext(ctx, "SELECT id FROM tm_concepts WHERE workspace_id = ? AND id > ? ORDER BY id LIMIT 500", workspaceID, after)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func tbxConcept(b *bytes.Buffer, c concept) {
	put := func(open, value, end string) {
		if value != "" {
			b.WriteString(open + escape(value) + end)
		}
	}
	b.WriteString(`<conceptEntry id="c` + strconv.FormatInt(c.id, 10) + "\">\n")
	put(`<descrip type="subjectField">`, c.subject, "</descrip>\n")
	put(`<descrip type="definition">`, c.definition, "</descrip>\n")
	put("<note>", c.note, "</note>\n")
	for i, n := range c.names {
		if i == 0 || n.lang != c.names[i-1].lang {
			if i > 0 {
				b.WriteString("</langSec>\n")
			}
			b.WriteString("<langSec" + attr("xml:lang", n.lang) + ">\n")
		}
		put("<termSec><term>", n.term, "</term>")
		put(`<termNote type="administrativeStatus">`, statusOut[n.status], "</termNote>")
		put(`<termNote type="partOfSpeech">`, n.pos, "</termNote>")
		put(`<termNote type="grammaticalGender">`, n.gender, "</termNote>")
		put("<note>", n.note, "</note>")
		if n.exact {
			b.WriteString("<note>case: exact</note>")
		}
		if len(n.forms) > 0 {
			put("<note>forms: ", strings.Join(n.forms, " | "), "</note>")
		}
		b.WriteString("</termSec>\n")
	}
	b.WriteString("</langSec>\n</conceptEntry>\n")
}
