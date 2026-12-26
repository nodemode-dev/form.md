package tm

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	core2    = "urn:oasis:names:tc:xliff:document:2.0"
	metadata = "urn:oasis:names:tc:xliff:metadata:2.0"
)

var (
	segmentID = regexp.MustCompile(`^[A-Za-z0-9._:-]+$`)
	subtypeOK = regexp.MustCompile(`^[^\s:]+:[^\s:]+$`)
	scoreForm = regexp.MustCompile(`^[0-9]{1,3}(\.[0-9]{1,6})?$`)

	codeTypes  = []string{"fmt", "ui", "quote", "link", "image", "other"}
	origins    = []string{OriginMachine, OriginMemory, OriginPerson, OriginImport}
	rtlLangs   = []string{"ar", "arc", "ckb", "dv", "fa", "he", "iw", "ks", "ps", "sd", "ug", "ur", "yi"}
	rtlScripts = []string{"arab", "hebr", "nkoo", "syrc", "thaa", "adlm", "rohg"}

	state2Out = map[string]string{StateTranslated: "translated", StateReviewed: "reviewed", StateApproved: "final"}
	state2In  = map[string]string{"translated": StateTranslated, "reviewed": StateReviewed, "final": StateApproved}
	state1In  = map[string]string{
		"final":                    StateApproved,
		"signed-off":               StateApproved,
		"translated":               StateTranslated,
		"needs-review-translation": StateTranslated,
		"needs-review-adaptation":  StateTranslated,
		"needs-review-l10n":        StateTranslated,
	}
	qualifierIn = map[string]string{
		"leveraged-mt":         OriginMachine,
		"mt-suggestion":        OriginMachine,
		"exact-match":          OriginMemory,
		"fuzzy-match":          OriginMemory,
		"id-match":             OriginMemory,
		"leveraged-tm":         OriginMemory,
		"tm-suggestion":        OriginMemory,
		"leveraged-inherited":  OriginMemory,
		"leveraged-repository": OriginMemory,
	}
	ctypeIn = map[string][2]string{
		"bold":       {"fmt", "xlf:b"},
		"italic":     {"fmt", "xlf:i"},
		"underlined": {"fmt", "xlf:u"},
		"lb":         {"fmt", "xlf:lb"},
		"pb":         {"fmt", "xlf:pb"},
		"link":       {"link", ""},
		"image":      {"image", ""},
	}
)

type codeKey struct{ kind, id string }

type inline struct {
	key  codeKey
	disp string
	code Code
}

func newInline(kind, id, data, equiv, disp, codeType, subtype string) inline {
	c := Code{Kind: kind, Data: data, Equiv: equiv}
	if slices.Contains(codeTypes, codeType) {
		c.Type, c.Subtype = codeType, subtype
	}
	return inline{codeKey{kind, id}, disp, c}
}

func numberCodes(source, target []any) (string, string, map[int]Code, error) {
	one, two := codesOf[inline](source), codesOf[inline](target)
	if len(one) > maxCodes || len(two) > maxCodes {
		return "", "", nil, fmt.Errorf("one segment has more than %d inline codes", maxCodes)
	}
	literal := ownNumbers(append(slices.Clone(source), target...))
	all := append(slices.Clone(one), two...)
	numbers := map[codeKey]int{}
	used := map[int]bool{}
	keep := true
	for i, c := range all {
		n := shownNumber(c.disp)
		if n == 0 || literal[n] || i < len(one) && used[n] {
			keep = false
			break
		}
		used[n] = true
		if _, there := numbers[c.key]; !there {
			numbers[c.key] = n
		}
	}
	if !keep {
		clear(numbers)
		value := 0
		for _, c := range all {
			if _, there := numbers[c.key]; there {
				continue
			}
			for value++; literal[value]; value++ {
			}
			numbers[c.key] = value
		}
	}
	codes := map[int]Code{}
	for _, side := range [][]inline{one, two} {
		here := map[codeKey]bool{}
		for _, c := range side {
			here[c.key] = true
		}
		for _, c := range side {
			n := numbers[c.key]
			if _, there := codes[n]; there {
				continue
			}
			code := c.code
			if code.Kind != CodeEmpty {
				other := codeKey{CodeOpen, c.key.id}
				if code.Kind == CodeOpen {
					other.kind = CodeClose
				}
				if here[other] {
					code.Pair = numbers[other]
				}
			}
			codes[n] = code
		}
	}
	list := func(cs []inline) []int {
		out := make([]int, len(cs))
		for i, c := range cs {
			out[i] = numbers[c.key]
		}
		return out
	}
	return spell(source, list(one)), spell(target, list(two)), codes, nil
}

func characterOf(n *node) string {
	v, err := strconv.ParseUint(n.attrs["hex"], 16, 32)
	if err != nil || v > 0x10FFFF || v >= 0xD800 && v <= 0xDFFF {
		return ""
	}
	return string(rune(v))
}

func dataText(n *node) string {
	var b strings.Builder
	for _, c := range n.children {
		switch c := c.(type) {
		case string:
			b.WriteString(c)
		case *node:
			if c.name == "cp" {
				b.WriteString(characterOf(c))
			}
		}
	}
	return b.String()
}

func either(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func inline2(n *node, data map[string]string, notes *[]string) []any {
	var out []any
	if n == nil {
		return nil
	}
	for _, c := range n.children {
		child, ok := c.(*node)
		if !ok {
			out = append(out, c)
			continue
		}
		if child.ns != n.ns {
			continue
		}
		a := child.attrs
		one := func(kind, id, side string) inline {
			return newInline(kind, id, data[a["dataRef"+side]], a["equiv"+side], a["disp"+side], a["type"], a["subType"])
		}
		switch child.name {
		case "cp":
			out = append(out, characterOf(child))
		case "ph":
			out = append(out, one(CodeEmpty, a["id"], ""))
		case "pc":
			out = append(out, one(CodeOpen, a["id"], "Start"))
			out = append(out, inline2(child, data, notes)...)
			out = append(out, one(CodeClose, a["id"], "End"))
		case "sc":
			out = append(out, one(CodeOpen, a["id"], ""))
		case "ec":
			out = append(out, one(CodeClose, either(a["startRef"], a["id"]), ""))
		case "mrk", "sm":
			if a["type"] == "comment" && a["value"] != "" && notes != nil {
				*notes = append(*notes, a["value"])
			}
			if child.name == "mrk" {
				out = append(out, inline2(child, data, notes)...)
			}
		}
	}
	return out
}

func inline1(n *node) []any {
	var out []any
	if n == nil {
		return nil
	}
	for _, c := range n.children {
		child, ok := c.(*node)
		if !ok {
			out = append(out, c)
			continue
		}
		if child.ns != n.ns {
			continue
		}
		a := child.attrs
		look := ctypeIn[a["ctype"]]
		one := func(kind, id, data string) inline {
			return newInline(kind, id, data, a["equiv-text"], "", look[0], look[1])
		}
		switch child.name {
		case "g":
			out = append(out, one(CodeOpen, a["id"], ""))
			out = append(out, inline1(child)...)
			out = append(out, one(CodeClose, a["id"], ""))
		case "x", "ph":
			out = append(out, one(CodeEmpty, a["id"], child.text()))
		case "bx", "bpt":
			out = append(out, one(CodeOpen, either(a["rid"], a["id"]), child.text()))
		case "ex", "ept":
			out = append(out, one(CodeClose, either(a["rid"], a["id"]), child.text()))
		case "it":
			kind := CodeOpen
			if a["pos"] == "close" || a["pos"] == "end" {
				kind = CodeClose
			}
			out = append(out, one(kind, "it:"+a["id"], child.text()))
		case "mrk":
			out = append(out, inline1(child)...)
		}
	}
	return out
}

func inherited(n *node, name string) string {
	if v, ok := n.attrs[name]; ok {
		return v
	}
	for i := len(n.up) - 1; i >= 0; i-- {
		if v, ok := n.up[i].attrs[name]; ok {
			return v
		}
	}
	return ""
}

type row struct {
	file  int
	seg   Segment
	codes map[int]Code
	place Place
}

func makeRow(n *node, seg Segment, source, target []any, notes []string, after string) (row, error) {
	var err error
	r := row{place: Place{n.attrs["id"], after}}
	if seg.Source, seg.Target, r.codes, err = numberCodes(source, target); err != nil {
		return r, &FileError{Msg: err.Error(), Line: n.line}
	}
	if tooLong(seg.Source) || tooLong(seg.Target) {
		return r, &FileError{Msg: fmt.Sprintf("segment %.60s is longer than %d characters", seg.ID, MaxText), Line: n.line, Err: ErrTooLong}
	}
	if seg.Target == "" {
		seg.State, seg.Origin, seg.Score = StateNew, "", 0
	}
	seg.Note = strings.Join(slices.DeleteFunc(slices.Clone(notes), func(s string) bool { return s == "" }), "\n")
	seg.Locked = inherited(n, "translate") == "no"
	r.seg = seg
	return r, nil
}

func ownMetadata(unit *node) (origin string, score float64) {
	for _, m := range unit.nodes("metadata") {
		if !strings.HasPrefix(m.ns, "urn:oasis:names:tc:xliff:metadata:") {
			continue
		}
		for _, group := range m.nodes("metaGroup") {
			if group.attrs["category"] != "formtranslate" {
				continue
			}
			for _, meta := range group.nodes("meta") {
				value := strings.TrimSpace(meta.text())
				switch meta.attrs["type"] {
				case "origin":
					if slices.Contains(origins, value) {
						origin = value
					}
				case "score":
					if scoreForm.MatchString(value) {
						score, _ = strconv.ParseFloat(value, 64)
					}
				}
			}
		}
	}
	return origin, score
}

func plainText(items []any) string {
	var b strings.Builder
	for _, item := range items {
		if text, ok := item.(string); ok {
			b.WriteString(text)
		}
	}
	return b.String()
}

func unit2(unit *node) ([]row, error) {
	id := unit.attrs["id"]
	data := map[string]string{}
	var notes []string
	var parts []*node
	several := 0
	for _, child := range unit.nodes() {
		if child.ns != unit.ns {
			continue
		}
		switch child.name {
		case "originalData":
			for _, d := range child.nodes("data") {
				data[d.attrs["id"]] = dataText(d)
			}
		case "notes":
			for _, n := range child.nodes("note") {
				notes = append(notes, n.text())
			}
		case "segment":
			several++
			parts = append(parts, child)
		case "ignorable":
			parts = append(parts, child)
		}
	}
	origin, score := ownMetadata(unit)
	var out []row
	at := 0
	for _, part := range parts {
		said := slices.Clone(notes)
		source := inline2(part.first("source"), data, &said)
		if part.name == "ignorable" {
			if len(out) > 0 {
				out[len(out)-1].place.After += plainText(source)
			}
			continue
		}
		at++
		seg := Segment{ID: id, State: either(state2In[part.attrs["state"]], StateDraft), Origin: either(origin, OriginImport), Score: score}
		if several > 1 {
			seg.ID = id + ":" + either(part.attrs["id"], strconv.Itoa(at))
		}
		r, err := makeRow(unit, seg, source, inline2(part.first("target"), data, nil), said, "")
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

type segMark struct {
	mid   string
	node  *node
	after string
}

func segMarks(n *node) []segMark {
	var out []segMark
	if n == nil {
		return nil
	}
	for _, c := range n.children {
		child, ok := c.(*node)
		if !ok {
			if len(out) > 0 {
				out[len(out)-1].after += c.(string)
			}
			continue
		}
		if child.name != "mrk" || child.attrs["mtype"] != "seg" {
			return nil
		}
		out = append(out, segMark{mid: child.attrs["mid"], node: child})
	}
	return out
}

func unit1(unit *node) ([]row, error) {
	id := unit.attrs["id"]
	source, target := unit.first("source"), unit.first("target")
	var notes []string
	for _, n := range unit.nodes("note") {
		notes = append(notes, n.text())
	}
	seg := Segment{ID: id, State: StateDraft, Origin: OriginImport}
	if target != nil {
		seg.State = either(state1In[target.attrs["state"]], StateDraft)
		seg.Origin = either(qualifierIn[target.attrs["state-qualifier"]], OriginImport)
	}
	if unit.attrs["approved"] == "yes" {
		seg.State = StateApproved
	}
	pieces, answers := segMarks(unit.first("seg-source")), segMarks(target)
	if len(pieces) == 0 || len(answers) == 0 && target != nil && strings.TrimSpace(target.text()) != "" {
		r, err := makeRow(unit, seg, inline1(source), inline1(target), notes, "")
		return []row{r}, err
	}
	given := map[string]*node{}
	for _, a := range answers {
		given[a.mid] = a.node
	}
	var out []row
	for i, p := range pieces {
		one := seg
		if len(pieces) > 1 {
			one.ID = id + ":" + either(p.mid, strconv.Itoa(i+1))
		}
		r, err := makeRow(unit, one, inline1(p.node), inline1(given[p.mid]), notes, p.after)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

func ReadXLIFF(r io.Reader) (*Document, error) {
	two := false
	doc := &Document{Segments: []Segment{}, Codes: map[string]map[int]Code{}, Places: map[string]Place{}}
	var files []*node
	var rows []row
	err := stream(r, MaxDocument, func(n *node) error {
		version := n.attrs["version"]
		switch {
		case n.name != "xliff":
			return &FileError{Msg: "this is not an XLIFF file", Line: n.line}
		case strings.HasPrefix(n.ns, "urn:oasis:names:tc:xliff:document:2.") && strings.HasPrefix(version, "2."):
			two = true
		case version == "1.2" && (n.ns == "" || n.ns == "urn:oasis:names:tc:xliff:document:1.2"):
		default:
			return &FileError{Msg: fmt.Sprintf("XLIFF version %.20s is not supported", either(version, "unknown")), Line: n.line}
		}
		return nil
	}, []string{"unit", "trans-unit"}, func(unit *node) error {
		file := &node{}
		for _, n := range unit.up {
			if n.name == "file" {
				file = n
			}
		}
		at := slices.Index(files, file)
		if at < 0 {
			at = len(files)
			files = append(files, file)
			src, tgt := file.attrs["source-language"], file.attrs["target-language"]
			if two {
				src, tgt = unit.up[0].attrs["srcLang"], unit.up[0].attrs["trgLang"]
			}
			src, tgt = tagForm(src), tagForm(tgt)
			if src == "" {
				return &FileError{Msg: "the file does not name its source language", Line: unit.line}
			}
			if at == 0 {
				doc.Src, doc.Tgt, doc.Document = src, tgt, file.attrs["original"]
			} else if src != doc.Src || tgt != doc.Tgt {
				return &FileError{Msg: "the file holds more than one pair of languages", Line: unit.line}
			}
		}
		read := unit1
		if two {
			read = unit2
		}
		list, err := read(unit)
		for i := range list {
			list[i].file = at
		}
		rows = append(rows, list...)
		return err
	})
	if err != nil {
		return nil, err
	}
	used := map[string]bool{}
	for _, r := range rows {
		id := r.seg.ID
		if len(files) > 1 {
			id = either(files[r.file].attrs["id"], strconv.Itoa(r.file+1)) + ":" + id
		}
		id = either(id, "segment")
		r.seg.ID = id
		for n := 2; used[r.seg.ID]; n++ {
			r.seg.ID = id + "-" + strconv.Itoa(n)
		}
		used[r.seg.ID] = true
		doc.Segments = append(doc.Segments, r.seg)
		if len(r.codes) > 0 {
			doc.Codes[r.seg.ID] = r.codes
		}
		doc.Places[r.seg.ID] = r.place
	}
	return doc, nil
}

func nested(order []int, codes map[int]Code) map[int]bool {
	var open []int
	good, seen := map[int]bool{}, map[int]bool{}
	for _, n := range order {
		if seen[n] {
			continue
		}
		seen[n] = true
		switch c := codes[n]; c.Kind {
		case CodeOpen:
			open = append(open, n)
		case CodeClose:
			at := slices.Index(open, c.Pair)
			if at < 0 || codes[c.Pair].Pair != n {
				continue
			}
			if at == len(open)-1 {
				good[n], good[c.Pair] = true, true
			}
			open = slices.Delete(open, at, at+1)
		}
	}
	return good
}

func writeInline(text string, codes map[int]Code, used map[int]bool) string {
	type part struct {
		n     int
		after string
	}
	var parts []part
	head := text
	at := 0
	for _, m := range placeholder.FindAllStringSubmatchIndex(text, -1) {
		n, err := strconv.Atoi(text[m[2]:m[3]])
		if _, there := codes[n]; err != nil || !there {
			continue
		}
		if len(parts) == 0 {
			head = text[:m[0]]
		} else {
			parts[len(parts)-1].after = text[at:m[0]]
		}
		parts = append(parts, part{n: n})
		at = m[1]
	}
	if len(parts) > 0 {
		parts[len(parts)-1].after = text[at:]
	}
	first := map[int]int{}
	order := make([]int, len(parts))
	for i, p := range parts {
		order[i] = p.n
		if _, there := first[p.n]; !there {
			first[p.n] = i
		}
	}
	whole := nested(order, codes)
	together := func(n int) bool {
		c := codes[n]
		other, there := codes[c.Pair]
		_, shown := first[c.Pair]
		if !there || !shown || other.Pair != n {
			return false
		}
		opening, closing := n, c.Pair
		if c.Kind != CodeOpen {
			opening, closing = closing, opening
		}
		return codes[closing].Kind == CodeClose && first[opening] < first[closing]
	}
	var b strings.Builder
	b.WriteString(content(head))
	copies := map[int]int{}
	for _, p := range parts {
		c := codes[p.n]
		copies[p.n]++
		id := strconv.Itoa(p.n)
		shown := "{" + id + "}"
		ref := func(n int) string {
			if codes[n].Data == "" {
				return ""
			}
			used[n] = true
			return "d" + strconv.Itoa(n)
		}
		if copies[p.n] > 1 {
			id += "-" + strconv.Itoa(copies[p.n])
		}
		look := ""
		if slices.Contains(codeTypes, c.Type) {
			look = attr("type", c.Type)
			if subtypeOK.MatchString(c.Subtype) {
				look += attr("subType", c.Subtype)
			}
		}
		near := func() string {
			return attr("dataRef", ref(p.n)) + attr("disp", shown) + attr("equiv", c.Equiv) + look
		}
		alone := copies[p.n] > 1 || !together(p.n)
		switch {
		case c.Kind == CodeEmpty:
			b.WriteString("<ph" + attr("id", id) + near() + "/>")
		case whole[p.n] && copies[p.n] == 1 && c.Kind == CodeClose:
			b.WriteString("</pc>")
		case whole[p.n] && copies[p.n] == 1:
			b.WriteString("<pc" + attr("id", id) + attr("dataRefStart", ref(p.n)) + attr("dataRefEnd", ref(c.Pair)) +
				attr("dispStart", shown) + attr("dispEnd", "{"+strconv.Itoa(c.Pair)+"}") +
				attr("equivStart", c.Equiv) + attr("equivEnd", codes[c.Pair].Equiv) + look + ">")
		case c.Kind == CodeOpen && alone:
			b.WriteString("<sc" + attr("id", id) + near() + ` isolated="yes"/>`)
		case c.Kind == CodeOpen:
			b.WriteString("<sc" + attr("id", id) + near() + "/>")
		case alone:
			b.WriteString("<ec" + attr("id", id) + near() + ` isolated="yes"/>`)
		default:
			b.WriteString("<ec" + attr("startRef", strconv.Itoa(c.Pair)) + near() + "/>")
		}
		b.WriteString(content(p.after))
	}
	return b.String()
}

func direction(tag string) string {
	parts := strings.Split(langKey(tag), "-")
	for _, part := range parts[1:] {
		if len(part) == 4 && isAlpha(part) {
			if slices.Contains(rtlScripts, part) {
				return "rtl"
			}
			return ""
		}
	}
	if slices.Contains(rtlLangs, parts[0]) {
		return "rtl"
	}
	return ""
}

func WriteXLIFF(w io.Writer, d *Document) error {
	src, tgt := tagForm(d.Src), tagForm(d.Tgt)
	if src == "" || tgt == "" {
		return ErrLanguage
	}
	if len(d.Segments) == 0 {
		return fmt.Errorf("there is no segment to write")
	}
	seen := map[string]bool{}
	for _, s := range d.Segments {
		if !segmentID.MatchString(s.ID) {
			return fmt.Errorf("the segment id %.60q cannot be written", s.ID)
		}
		if seen[s.ID] {
			return fmt.Errorf("the segment id %.60q is used twice", s.ID)
		}
		seen[s.ID] = true
		for n, c := range d.Codes[s.ID] {
			if n < 1 || c.Kind != CodeOpen && c.Kind != CodeClose && c.Kind != CodeEmpty {
				return fmt.Errorf("segment %.60s has an inline code that cannot be written", s.ID)
			}
		}
	}
	b := bufio.NewWriter(w)
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<xliff xmlns="` + core2 + `" xmlns:mda="` + metadata + `" version="2.1"` +
		attr("srcLang", src) + attr("trgLang", tgt) + ` xml:space="preserve">` + "\n" +
		`<file id="f1"` + attr("original", d.Document) + attr("srcDir", direction(src)) + attr("trgDir", direction(tgt)) + ">\n")
	for _, s := range d.Segments {
		writeUnit(b, s, d.Codes[s.ID])
	}
	b.WriteString("</file>\n</xliff>\n")
	return b.Flush()
}

func writeUnit(b *bufio.Writer, s Segment, codes map[int]Code) {
	used := map[int]bool{}
	source, target := writeInline(s.Source, codes, used), writeInline(s.Target, codes, used)
	b.WriteString("<unit" + attr("id", s.ID))
	if s.Locked {
		b.WriteString(` translate="no"`)
	}
	b.WriteString(">\n")
	meta := ""
	if slices.Contains(origins, s.Origin) {
		meta = `<mda:meta type="origin">` + s.Origin + "</mda:meta>"
	}
	if s.Score > 0 {
		score := strings.TrimRight(strconv.FormatFloat(s.Score, 'f', 4, 64), "0")
		meta += `<mda:meta type="score">` + strings.TrimSuffix(score, ".") + "</mda:meta>"
	}
	if meta != "" && target != "" {
		b.WriteString(`<mda:metadata><mda:metaGroup category="formtranslate">` + meta + "</mda:metaGroup></mda:metadata>\n")
	}
	if s.Note != "" {
		b.WriteString("<notes><note>" + escape(s.Note) + "</note></notes>\n")
	}
	if len(used) > 0 {
		b.WriteString("<originalData>")
		var numbers []int
		for n := range used {
			numbers = append(numbers, n)
		}
		slices.Sort(numbers)
		for _, n := range numbers {
			b.WriteString(`<data id="d` + strconv.Itoa(n) + `">` + content(codes[n].Data) + "</data>")
		}
		b.WriteString("</originalData>\n")
	}
	state := "initial"
	if target != "" {
		state = either(state2Out[s.State], state)
	}
	b.WriteString(`<segment state="` + state + "\">\n<source>" + source + "</source>\n")
	if target != "" {
		b.WriteString("<target>" + target + "</target>\n")
	}
	b.WriteString("</segment>\n</unit>\n")
}
