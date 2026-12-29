package carrier

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"path"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrFormat = errors.New("this kind of file is not read here")
	ErrFile   = errors.New("the file is damaged or is not what its name says")
	ErrLocked = errors.New("the file is protected with a password; open it in its own program and save a copy without one")
)

const (
	maxPart  = 128 << 20
	maxUnits = 20000
	Break    = "break"
)

type Slot struct {
	Text  string
	Marks map[string]string
	Atom  string
	Look  string

	pre, post string
	lo, hi    int
	node      any
}

type Unit struct {
	Level int
	Slots []Slot

	part         int
	lo, hi       int
	front, back  string
	plain        func(string)
	content      func([]any)
	languageOnly bool
}

type Piece struct {
	Text string
	Slot int
}

type File struct {
	Format string
	Units  []*Unit

	save func(out map[*Unit][]Piece, lang string) ([]byte, error)
}

var kinds = map[string]string{
	".ftxt": "ftxt", ".docx": "docx", ".dotx": "docx", ".docm": "docx", ".odt": "odt", ".ott": "odt",
	".html": "html", ".htm": "html", ".xhtml": "html", ".epub": "epub", ".rtf": "rtf", ".txt": "txt",
}

func Reads(name string) bool { return kinds[strings.ToLower(path.Ext(name))] != "" }

func Open(name string, data []byte) (*File, error) {
	var f *File
	var err error
	switch kinds[strings.ToLower(path.Ext(name))] {
	case "ftxt":
		f, err = openFTXT(data)
	case "docx":
		f, err = openDOCX(data)
	case "odt":
		f, err = openODT(data)
	case "html":
		f, err = openHTML(data)
	case "epub":
		f, err = openEPUB(data)
	case "rtf":
		f, err = openRTF(data)
	case "txt":
		f, err = openTXT(data)
	default:
		return nil, ErrFormat
	}
	if err != nil {
		return nil, err
	}
	kept := f.Units[:0]
	for _, u := range f.Units {
		if u.spoken() {
			kept = append(kept, u)
		}
	}
	f.Units = kept
	if len(f.Units) > maxUnits {
		return nil, errors.New("the file is too long to translate as one job")
	}
	return f, nil
}

func (u *Unit) spoken() bool {
	for _, s := range u.Slots {
		if s.Atom == "" && strings.IndexFunc(s.Text, unicode.IsLetter) >= 0 {
			return true
		}
	}
	return false
}

func (f *File) Save(out map[int][]Piece, lang string) ([]byte, error) {
	set := map[*Unit][]Piece{}
	for i, p := range out {
		if i >= 0 && i < len(f.Units) {
			set[f.Units[i]] = p
		}
	}
	return f.save(set, lang)
}

func (u *Unit) add(s Slot) {
	if s.Atom == "" && s.Text == "" {
		return
	}
	if n := len(u.Slots) - 1; n >= 0 && s.Atom == "" && u.Slots[n].Atom == "" && u.Slots[n].pre == s.pre && u.Slots[n].post == s.post && u.Slots[n].node == nil {
		u.Slots[n].Text += s.Text
		return
	}
	u.Slots = append(u.Slots, s)
}

func plainText(p []Piece) string {
	var b strings.Builder
	for _, x := range p {
		b.WriteString(x.Text)
	}
	return b.String()
}

type region struct {
	lo, hi int
	make   func(raw func(lo, hi int) string) string
}

func splice(data []byte, list []region) string {
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].lo != list[j].lo {
			return list[i].lo < list[j].lo
		}
		return list[i].hi > list[j].hi
	})
	var raw func(lo, hi int, except int) string
	raw = func(lo, hi, except int) string {
		var b strings.Builder
		at := lo
		for i := sort.Search(len(list), func(i int) bool { return list[i].lo >= lo }); i < len(list) && list[i].lo < hi; i++ {
			r := list[i]
			if i == except || r.lo < at || r.hi > hi || (except >= 0 && r.lo == list[except].lo && r.hi == list[except].hi) {
				continue
			}
			b.Write(data[at:r.lo])
			b.WriteString(r.make(func(a, z int) string { return raw(a, z, i) }))
			at = r.hi
		}
		b.Write(data[at:hi])
		return b.String()
	}
	return raw(0, len(data), -1)
}

func (u *Unit) region(p []Piece, escape func(string) string) region {
	return region{u.lo, u.hi, func(raw func(lo, hi int) string) string {
		var b strings.Builder
		b.WriteString(u.front)
		for _, x := range p {
			if x.Slot < 0 || x.Slot >= len(u.Slots) {
				continue
			}
			s := u.Slots[x.Slot]
			b.WriteString(s.pre)
			if s.Atom != "" {
				b.WriteString(raw(s.lo, s.hi))
			} else {
				b.WriteString(escape(x.Text))
			}
			b.WriteString(s.post)
		}
		b.WriteString(u.back)
		return b.String()
	}}
}

type entry struct {
	name string
	data []byte
}

type archive struct {
	files []*zip.File
	parts map[string]int
	open  []entry
}

func openZip(data []byte) (*archive, error) {
	if bytes.HasPrefix(data, []byte{0xd0, 0xcf, 0x11, 0xe0}) || bytes.HasPrefix(data, []byte("FTXTENC1")) {
		return nil, ErrLocked
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, ErrFile
	}
	return &archive{files: z.File, parts: map[string]int{}}, nil
}

func (a *archive) read(name string) (int, []byte, error) {
	if i, ok := a.parts[name]; ok {
		return i, a.open[i].data, nil
	}
	for _, f := range a.files {
		if f.Name != name {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return 0, nil, ErrFile
		}
		defer r.Close()
		b, err := io.ReadAll(io.LimitReader(r, maxPart+1))
		if err != nil || len(b) > maxPart {
			return 0, nil, ErrFile
		}
		a.parts[name] = len(a.open)
		a.open = append(a.open, entry{name, b})
		return len(a.open) - 1, b, nil
	}
	return -1, nil, nil
}

func (a *archive) write(changed map[string][]byte) ([]byte, error) {
	var out bytes.Buffer
	w := zip.NewWriter(&out)
	for _, f := range a.files {
		b, ok := changed[f.Name]
		if !ok {
			if err := w.Copy(f); err != nil {
				return nil, err
			}
			continue
		}
		if err := place(w, zip.FileHeader{Name: f.Name, Method: f.Method, Modified: f.Modified}, b); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func (a *archive) save(units map[*Unit][]Piece, escape func(string) string, extra map[string][]byte) ([]byte, error) {
	by := map[int][]region{}
	for u, p := range units {
		by[u.part] = append(by[u.part], u.region(p, escape))
	}
	changed := map[string][]byte{}
	for i, list := range by {
		changed[a.open[i].name] = []byte(splice(a.open[i].data, list))
	}
	for name, b := range extra {
		changed[name] = b
	}
	return a.write(changed)
}

func openTXT(data []byte) (*File, error) {
	if !utf8.Valid(data) {
		return nil, errors.New("save the text file as UTF-8 first")
	}
	f := &File{Format: "txt"}
	at := 0
	if bytes.HasPrefix(data, []byte("\xef\xbb\xbf")) {
		at = 3
	}
	for at < len(data) {
		end := bytes.IndexByte(data[at:], '\n')
		if end < 0 {
			end = len(data)
		} else {
			end += at
		}
		lo, hi := at, end
		for hi > lo && strings.IndexByte(" \t\r", data[hi-1]) >= 0 {
			hi--
		}
		for lo < hi && strings.IndexByte(" \t", data[lo]) >= 0 {
			lo++
		}
		if hi > lo {
			f.Units = append(f.Units, &Unit{lo: lo, hi: hi, Slots: []Slot{{Text: string(data[lo:hi])}}})
		}
		at = end + 1
	}
	f.save = func(out map[*Unit][]Piece, _ string) ([]byte, error) {
		var list []region
		for u, p := range out {
			list = append(list, u.region(p, func(s string) string { return s }))
		}
		return []byte(splice(data, list)), nil
	}
	return f, nil
}

func number(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}
