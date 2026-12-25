package tm

import (
	"encoding/json"
	"errors"

	"github.com/nodemode-ai/form.md/internal/store"
)

const (
	StateNew        = "new"
	StateDraft      = "draft"
	StateTranslated = "translated"
	StateReviewed   = "reviewed"
	StateApproved   = "approved"

	OriginMachine = "machine"
	OriginMemory  = "memory"
	OriginPerson  = "person"
	OriginImport  = "import"

	StatusPreferred = "preferred"
	StatusAllowed   = "allowed"
	StatusForbidden = "forbidden"

	RuleEmpty          = "empty"
	RuleSameAsSource   = "same-as-source"
	RulePlaceholder    = "placeholder"
	RuleNumber         = "number"
	RuleTermMissing    = "term-missing"
	RuleTermForbidden  = "term-forbidden"
	RuleDoubleSpace    = "double-space"
	RuleEndPunctuation = "end-punctuation"
	RuleLength         = "length"

	KindText  = "text"
	KindSpace = "space"

	Floor = 0.70
)

var (
	ErrWorkspace = errors.New("a workspace is required")
	ErrLanguage  = errors.New("a source and a target language are required")
	ErrEmpty     = errors.New("both the source and the target text are required")
	ErrTooLong   = errors.New("the text is too long for one entry")
	ErrTooLarge  = errors.New("the file is too large")
	ErrFormat    = errors.New("the file is not in the expected format")
)

type Store struct {
	db *store.Store
}

type Segment struct {
	ID     string  `json:"id"`
	Source string  `json:"source"`
	Target string  `json:"target"`
	State  string  `json:"state"`
	Origin string  `json:"origin"`
	Score  float64 `json:"score"`
	Note   string  `json:"note"`
	Locked bool    `json:"locked"`
}

type Meta struct {
	Prev    string `json:"prev,omitempty"`
	Next    string `json:"next,omitempty"`
	Origin  string `json:"origin,omitempty"`
	Note    string `json:"note,omitempty"`
	By      string `json:"by,omitempty"`
	Created int64  `json:"created,omitempty"`
	Updated int64  `json:"updated,omitempty"`
}

type Entry struct {
	ID     string `json:"id"`
	Source string `json:"source"`
	Target string `json:"target"`
	Src    string `json:"src"`
	Tgt    string `json:"tgt"`
	Meta   Meta   `json:"meta"`
}

type Match struct {
	ID     string  `json:"id"`
	Source string  `json:"source"`
	Target string  `json:"target"`
	Score  float64 `json:"score"`
	Meta   Meta    `json:"meta"`
}

type Term struct {
	ID            string `json:"id"`
	Source        string `json:"source"`
	Target        string `json:"target"`
	Src           string `json:"src"`
	Tgt           string `json:"tgt"`
	Status        string `json:"status"`
	Domain        string `json:"domain"`
	Definition    string `json:"definition"`
	Note          string `json:"note"`
	CaseSensitive bool   `json:"case_sensitive"`
	By            string `json:"by,omitempty"`
	Created       int64  `json:"created,omitempty"`
	Updated       int64  `json:"updated,omitempty"`
}

type TermHit struct {
	Term
	Start int `json:"start"`
	End   int `json:"end"`
}

type TermQuery struct {
	Src    string
	Tgt    string
	Search string
	Limit  int
	Offset int
}

type ImportOptions struct {
	Src string
	Tgt string
	By  string
}

type ExportOptions struct {
	Src string
	Tgt string
}

type ImportResult struct {
	Read    int `json:"read"`
	Added   int `json:"added"`
	Updated int `json:"updated"`
	Skipped int `json:"skipped"`
}

type File struct {
	ID       string    `json:"id"`
	Original string    `json:"original"`
	Segments []Segment `json:"segments"`
}

type Document struct {
	Version string `json:"version"`
	Src     string `json:"src"`
	Tgt     string `json:"tgt"`
	Files   []File `json:"files"`
}

func (d *Document) Segments() []Segment {
	var out []Segment
	for _, f := range d.Files {
		out = append(out, f.Segments...)
	}
	return out
}

type Finding struct {
	ID      string `json:"id"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
	Args    []any  `json:"args,omitempty"`
}

type Piece struct {
	Kind  string `json:"kind"`
	Text  string `json:"text"`
	After string `json:"after"`
}

func (f Finding) String() string {
	b, _ := json.Marshal(f)
	return string(b)
}
