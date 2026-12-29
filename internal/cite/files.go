package cite

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/nodemode-ai/form.md/internal/httpx"
)

const (
	maxPassages = 20
	aroundCount = 7
	maxLookup   = 400
)

var errReading = httpx.Fail(http.StatusServiceUnavailable, "cite_reading", "FormCite is still reading this PDF; try again in a moment")

type Passage struct {
	Item       string `json:"item_id"`
	Attachment string `json:"attachment_id"`
	Page       int    `json:"page"`
	Paragraph  int    `json:"paragraph"`
	Snippet    string `json:"snippet"`
	Title      string `json:"title"`
	Creators   string `json:"creators"`
	Year       any    `json:"year"`
}

type Passages struct {
	Total    int       `json:"total"`
	Passages []Passage `json:"passages"`
	Files    struct {
		Total   int `json:"total"`
		Waiting int `json:"waiting"`
	} `json:"files"`
}

func (s *Service) Passages(ctx context.Context, user, q string) (*Passages, error) {
	out := &Passages{Passages: []Passage{}}
	q = strings.Join(strings.Fields(strings.ToValidUTF8(q, "")), " ")
	if q == "" {
		return out, nil
	}
	if utf8.RuneCountInString(q) > maxLookup {
		return nil, httpx.Fail(http.StatusBadRequest, "too_long", "look for a few words, not a whole text")
	}
	if err := s.get(ctx, user, http.MethodGet, "/search"+query("q", q, "in", "files", "limit", strconv.Itoa(maxPassages)), nil, out); err != nil {
		return nil, err
	}
	if out.Passages == nil {
		out.Passages = []Passage{}
	}
	return out, nil
}

type Text struct {
	Pages      int  `json:"pages"`
	Total      int  `json:"total"`
	From       int  `json:"from"`
	Next       *int `json:"next"`
	Paragraphs []struct {
		N    int    `json:"n"`
		Page int    `json:"page"`
		Text string `json:"text"`
	} `json:"paragraphs"`
}

func (s *Service) Text(ctx context.Context, user, item, attachment string, from int) (*Text, error) {
	if !validID(item) || (attachment != "" && !validID(attachment)) {
		return nil, httpx.ErrNotFound
	}
	ask := []string{"from", strconv.Itoa(max(from, 0)), "count", strconv.Itoa(aroundCount)}
	if attachment != "" {
		ask = append(ask, "attachment", attachment)
	}
	a, err := s.ask(ctx, user, http.MethodGet, "/items/"+url.PathEscape(item)+"/text"+query(ask...), nil)
	if err != nil {
		return nil, err
	}
	switch a.status {
	case http.StatusOK:
	case http.StatusServiceUnavailable:
		return nil, errReading
	default:
		return nil, httpx.Fail(http.StatusBadGateway, "cite_failed", a.detail())
	}
	out := &Text{}
	return out, decode(a.body, out)
}

func decode(raw []byte, into any) error {
	if json.Unmarshal(raw, into) != nil {
		return errBadAnswer
	}
	return nil
}
