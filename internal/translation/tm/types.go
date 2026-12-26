package tm

import (
	"errors"
	"fmt"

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

	CaseAny   = "any"
	CaseExact = "exact"

	RuleEmpty          = "empty"
	RuleSameAsSource   = "same-as-source"
	RulePlaceholder    = "placeholder"
	RuleNumber         = "number"
	RuleTermMissing    = "term-missing"
	RuleTermForbidden  = "term-forbidden"
	RuleDoubleSpace    = "double-space"
	RuleEndPunctuation = "end-punctuation"
	RuleLength         = "length"

	KindSentence = "sentence"
	KindSpace    = "space"
	KindBreak    = "break"

	CodeOpen  = "open"
	CodeClose = "close"
	CodeEmpty = "empty"

	Floor       = 0.70
	MaxText     = 100_000
	MaxDocument = 64 << 20
	MaxTMX      = 4 << 30
)

var (
	ErrWorkspace = errors.New("a workspace is required")
	ErrLanguage  = errors.New("both languages must be named")
	ErrTooLong   = fmt.Errorf("a text is longer than %d characters", MaxText)
	ErrTooLarge  = errors.New("the file is too large")
	ErrFormat    = errors.New("the file cannot be read")
)

type FileError struct {
	Msg  string
	Line int
	Err  error
}

func (e *FileError) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("%s (line %d)", e.Msg, e.Line)
	}
	return e.Msg
}

func (e *FileError) Unwrap() error {
	if e.Err != nil {
		return e.Err
	}
	return ErrFormat
}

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
	Who      string `json:"who"`
	When     string `json:"when"`
	Document string `json:"document"`
	Note     string `json:"note"`
	Creator  string `json:"creator"`
	Created  string `json:"created"`
	Uses     int    `json:"uses"`
	Before   string `json:"before,omitempty"`
	After    string `json:"after,omitempty"`
}

type Entry struct {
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
	ID          string   `json:"id"`
	Concept     string   `json:"concept"`
	Source      string   `json:"source"`
	Target      string   `json:"target"`
	Src         string   `json:"src"`
	Tgt         string   `json:"tgt"`
	Status      string   `json:"status"`
	Case        string   `json:"case"`
	Forms       []string `json:"forms"`
	SourceForms []string `json:"source_forms"`
	Note        string   `json:"note"`
	Definition  string   `json:"definition"`
	Subject     string   `json:"subject"`
	SourceCase  string   `json:"source_case"`
	Gender      string   `json:"gender,omitempty"`
	Pos         string   `json:"pos,omitempty"`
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
	Who string
}

type ExportOptions struct {
	Src string
	Tgt string
}

type ImportResult struct {
	Read     int      `json:"read"`
	Added    int      `json:"added"`
	Merged   int      `json:"merged"`
	Skipped  int      `json:"skipped"`
	Problems []string `json:"problems"`
}

type Code struct {
	Kind    string `json:"kind"`
	Pair    int    `json:"pair,omitempty"`
	Data    string `json:"data,omitempty"`
	Equiv   string `json:"equiv,omitempty"`
	Type    string `json:"type,omitempty"`
	Subtype string `json:"subtype,omitempty"`
}

type Place struct {
	Unit  string `json:"unit"`
	After string `json:"after"`
}

type Document struct {
	Src      string                  `json:"src"`
	Tgt      string                  `json:"tgt"`
	Document string                  `json:"document"`
	Segments []Segment               `json:"segments"`
	Codes    map[string]map[int]Code `json:"codes,omitempty"`
	Places   map[string]Place        `json:"places,omitempty"`
}

type Finding struct {
	ID      string   `json:"id"`
	Rule    string   `json:"rule"`
	Message string   `json:"message"`
	Values  []string `json:"values"`
}

type Piece struct {
	Kind  string `json:"kind"`
	Text  string `json:"text"`
	After string `json:"after"`
}
