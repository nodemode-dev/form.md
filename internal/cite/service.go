package cite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nodemode-ai/form.md/internal/auth"
	"github.com/nodemode-ai/form.md/internal/doc"
	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/secrets"
	"github.com/nodemode-ai/form.md/internal/store"
)

const (
	maxCitations = 5000
	maxSources   = 1000
	maxSource    = 64 << 10
)

type pending struct {
	id, secret string
	at         time.Time
}

type Service struct {
	st   *store.Store
	auth *auth.Service
	box  *secrets.Box

	mu   sync.Mutex
	asks map[string]pending
}

func New(st *store.Store, a *auth.Service, box *secrets.Box) *Service {
	return &Service{st: st, auth: a, box: box, asks: map[string]pending{}}
}

type Status struct {
	Available bool   `json:"available"`
	Running   bool   `json:"running"`
	Paired    bool   `json:"paired"`
	Refused   bool   `json:"refused,omitempty"`
	Pending   bool   `json:"pending"`
	Scope     string `json:"scope,omitempty"`
	Library   string `json:"library,omitempty"`
	Formats   bool   `json:"formats"`
	Files     bool   `json:"files"`
}

func (s *Service) link(ctx context.Context, user string) (token, scope string, err error) {
	var sealed string
	err = s.st.R.QueryRowContext(ctx, "SELECT token, scope FROM cite_links WHERE user_id = ?", user).Scan(&sealed, &scope)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	token, err = s.box.Unseal(sealed)
	if err != nil {
		return "", "", nil
	}
	return token, scope, nil
}

func (s *Service) Status(ctx context.Context, user string) (*Status, error) {
	token, scope, err := s.link(ctx, user)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	_, asked := s.asks[user]
	s.mu.Unlock()
	out := &Status{Available: true, Paired: token != "", Pending: asked, Scope: scope}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	h := map[string]string{}
	if token != "" {
		h["Authorization"] = "Bearer " + token
	}
	a, err := send(ctx, http.MethodGet, "/status", h, nil)
	if err != nil {
		return out, nil
	}
	var v struct {
		App     string `json:"app"`
		Library struct {
			Name string `json:"name"`
		} `json:"library"`
		Style struct {
			Available bool `json:"available"`
		} `json:"style_engine"`
		Features []string `json:"features"`
	}
	switch {
	case a.status == http.StatusOK && json.Unmarshal(a.body, &v) == nil && v.App == "FormCite":
		out.Running, out.Library, out.Formats = true, v.Library.Name, v.Style.Available
		out.Files = slices.Contains(v.Features, "file-search") && slices.Contains(v.Features, "file-text")
	case a.status == http.StatusForbidden:
		out.Running = true
		out.Refused = token != ""
	}
	return out, nil
}

func (s *Service) Pair(ctx context.Context, user string) error {
	a, err := send(ctx, http.MethodPost, "/pair", nil, map[string]string{"host": hostID, "name": hostName, "scope": "write"})
	if err != nil {
		return err
	}
	var v struct {
		ID     string `json:"request_id"`
		Secret string `json:"secret"`
	}
	if a.status != http.StatusOK {
		return httpx.Fail(http.StatusBadGateway, "cite_failed", a.detail())
	}
	if json.Unmarshal(a.body, &v) != nil || v.ID == "" || v.Secret == "" {
		return errBadAnswer
	}
	s.mu.Lock()
	s.asks[user] = pending{id: v.ID, secret: v.Secret, at: time.Now()}
	s.mu.Unlock()
	return nil
}

func (s *Service) Poll(ctx context.Context, user string) (string, error) {
	s.mu.Lock()
	ask, ok := s.asks[user]
	s.mu.Unlock()
	if !ok {
		if token, _, err := s.link(ctx, user); err != nil || token != "" {
			return "paired", err
		}
		return "none", nil
	}
	a, err := send(ctx, http.MethodGet, "/pair/"+url.PathEscape(ask.id), map[string]string{"X-FormCite-Pair-Secret": ask.secret}, nil)
	if err != nil {
		return "", err
	}
	forget := func() {
		s.mu.Lock()
		if s.asks[user] == ask {
			delete(s.asks, user)
		}
		s.mu.Unlock()
	}
	if a.status == http.StatusForbidden || a.status == http.StatusNotFound {
		forget()
		return "expired", nil
	}
	var v struct {
		Status string `json:"status"`
		Token  string `json:"token"`
		Scope  string `json:"scope"`
	}
	if a.status != http.StatusOK || json.Unmarshal(a.body, &v) != nil {
		return "", errBadAnswer
	}
	switch {
	case v.Status == "approved" && v.Token != "":
		if v.Scope != "write" {
			v.Scope = "read"
		}
		if _, err := s.st.W.ExecContext(context.WithoutCancel(ctx), `INSERT INTO cite_links (user_id, token, scope, created_at) VALUES (?, ?, ?, ?)
			ON CONFLICT (user_id) DO UPDATE SET token = excluded.token, scope = excluded.scope, created_at = excluded.created_at`, user, s.box.Seal(v.Token), v.Scope, store.NowMS()); err != nil {
			return "", err
		}
		forget()
		return "paired", nil
	case v.Status == "pending":
		return "pending", nil
	case v.Status == "denied":
		forget()
		return "denied", nil
	}
	forget()
	return "expired", nil
}

func (s *Service) Forget(ctx context.Context, user string) error {
	s.mu.Lock()
	delete(s.asks, user)
	s.mu.Unlock()
	return s.st.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM cite_links WHERE user_id = ?", user); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "DELETE FROM cite_items WHERE user_id = ?", user)
		return err
	})
}

func (s *Service) ask(ctx context.Context, user, method, path string, body any) (answer, error) {
	token, _, err := s.link(ctx, user)
	if err != nil {
		return answer{}, err
	}
	if token == "" {
		return answer{}, errUnpaired
	}
	a, err := send(ctx, method, path, map[string]string{"Authorization": "Bearer " + token}, body)
	if err != nil {
		return a, err
	}
	if a.status == http.StatusForbidden {
		return a, httpx.Fail(http.StatusConflict, "cite_refused", a.detail())
	}
	return a, nil
}

func (s *Service) get(ctx context.Context, user, method, path string, body, into any) error {
	a, err := s.ask(ctx, user, method, path, body)
	if err != nil {
		return err
	}
	if a.status < 200 || a.status > 299 {
		return httpx.Fail(http.StatusBadGateway, "cite_failed", a.detail())
	}
	if json.Unmarshal(a.body, into) != nil {
		return errBadAnswer
	}
	return nil
}

type Hit struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Title     string `json:"title"`
	Creators  string `json:"creators"`
	Year      any    `json:"year"`
	Container string `json:"container_title"`
}

func (s *Service) Search(ctx context.Context, user, q string) ([]Hit, int, error) {
	var v struct {
		Total int   `json:"total"`
		Items []Hit `json:"items"`
	}
	path := "/items" + query("limit", "25", "sort", "updated")
	if q = strings.TrimSpace(q); q != "" {
		path = "/search" + query("q", q, "limit", "25")
	}
	if err := s.get(ctx, user, http.MethodGet, path, nil, &v); err != nil {
		return nil, 0, err
	}
	if v.Items == nil {
		v.Items = []Hit{}
	}
	return v.Items, v.Total, nil
}

type Styles struct {
	Common  []string `json:"common"`
	Styles  []string `json:"styles"`
	Locales []string `json:"locales"`
	Default string   `json:"default"`
}

func (s *Service) Styles(ctx context.Context, user string) (*Styles, error) {
	out := &Styles{}
	if err := s.get(ctx, user, http.MethodGet, "/styles", nil, out); err != nil {
		return nil, err
	}
	var loc struct {
		Default string   `json:"default"`
		Locales []string `json:"locales"`
	}
	if err := s.get(ctx, user, http.MethodGet, "/locales", nil, &loc); err != nil {
		return nil, err
	}
	out.Locales, out.Default = loc.Locales, loc.Default
	return out, nil
}

var private = map[string]bool{"abstract": true, "note": true, "annote": true, "keyword": true, "keywords": true, "custom": true, "file": true, "files": true, "attachments": true, "notes": true, "tags": true, "collections": true}

func trim(csl map[string]any, id string) map[string]any {
	out := map[string]any{}
	for k, v := range csl {
		if k == "id" || private[strings.ToLower(k)] || strings.HasPrefix(k, "_") {
			continue
		}
		if t, ok := v.(string); ok && len(t) > 4000 {
			continue
		}
		out[k] = v
	}
	if id != "" {
		out["id"] = id
	}
	return out
}

func (s *Service) source(ctx context.Context, user, item string) (map[string]any, bool, error) {
	a, err := s.ask(ctx, user, http.MethodGet, "/items/"+url.PathEscape(item)+"/csl", nil)
	if err != nil {
		return nil, false, err
	}
	if a.status == http.StatusNotFound {
		return nil, false, nil
	}
	var csl map[string]any
	if a.status != http.StatusOK || json.Unmarshal(a.body, &csl) != nil || csl == nil {
		return nil, false, httpx.Fail(http.StatusBadGateway, "cite_failed", a.detail())
	}
	return trim(csl, ""), true, nil
}

type Cited struct {
	ID      string         `json:"id"`
	CSL     map[string]any `json:"csl,omitempty"`
	Locator string         `json:"locator,omitempty"`
	Label   string         `json:"label,omitempty"`
}

type DocumentInput struct {
	Citations [][]Cited `json:"citations"`
	Style     string    `json:"style"`
	Locale    string    `json:"locale"`
}

type Formatted struct {
	Text string        `json:"text"`
	Rich []doc.RichRun `json:"rich,omitempty"`
}

type Missing struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type Document struct {
	Style     string                    `json:"style"`
	Locale    string                    `json:"locale"`
	Citations []Formatted               `json:"citations"`
	Entries   []doc.BibliographyEntry   `json:"entries"`
	Sources   map[string]map[string]any `json:"sources"`
	Missing   []Missing                 `json:"missing"`
}

func validID(id string) bool {
	if id == "" || len(id) > 120 {
		return false
	}
	for _, r := range id {
		if r < 0x21 || r == '/' || r == '\\' || r > 0x7e {
			return false
		}
	}
	return true
}

func (s *Service) known(ctx context.Context, user string) (map[string]string, error) {
	rows, err := s.st.R.QueryContext(ctx, "SELECT source, item FROM cite_items WHERE user_id = ?", user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var a, b string
		if err := rows.Scan(&a, &b); err != nil {
			return nil, err
		}
		out[a] = b
	}
	return out, rows.Err()
}

func (s *Service) Document(ctx context.Context, user string, in DocumentInput) (*Document, error) {
	if len(in.Citations) == 0 {
		return nil, httpx.Fail(http.StatusBadRequest, "no_citations", "there is no citation to format")
	}
	if len(in.Citations) > maxCitations {
		return nil, httpx.Fail(http.StatusRequestEntityTooLarge, "too_many", "a page can hold up to "+strconv.Itoa(maxCitations)+" citations")
	}
	if len(in.Style) > 160 || len(in.Locale) > 40 {
		return nil, httpx.Fail(http.StatusBadRequest, "bad_style", "unknown citation style")
	}
	links, err := s.known(ctx, user)
	if err != nil {
		return nil, err
	}
	var about struct {
		Features []string `json:"features"`
	}
	if err := s.get(ctx, user, http.MethodGet, "/status", nil, &about); err != nil {
		return nil, err
	}
	takesItems := slices.Contains(about.Features, "sent-items")
	sent := []map[string]any{}
	out := &Document{Citations: []Formatted{}, Entries: []doc.BibliographyEntry{}, Sources: map[string]map[string]any{}, Missing: []Missing{}}
	item := map[string]string{}
	first := map[string]string{}
	seen := map[string]bool{}
	for _, c := range in.Citations {
		for _, src := range c {
			if seen[src.ID] {
				continue
			}
			seen[src.ID] = true
			if len(seen) > maxSources {
				return nil, httpx.Fail(http.StatusRequestEntityTooLarge, "too_many", "a page can cite up to "+strconv.Itoa(maxSources)+" sources")
			}
			found := false
			for _, id := range []string{links[src.ID], src.ID} {
				if !validID(id) {
					continue
				}
				csl, ok, err := s.source(ctx, user, id)
				if err != nil {
					return nil, err
				}
				if ok {
					item[src.ID], found = id, true
					if _, dup := first[id]; !dup {
						first[id] = src.ID
					}
					csl["id"] = src.ID
					out.Sources[src.ID] = csl
					break
				}
			}
			if !found && takesItems && len(src.CSL) > 0 && validID(src.ID) {
				csl := trim(src.CSL, src.ID)
				sent = append(sent, csl)
				item[src.ID], first[src.ID], out.Sources[src.ID] = src.ID, src.ID, csl
				found = true
			}
			if !found {
				title, _ := src.CSL["title"].(string)
				if r := []rune(title); len(r) > 200 {
					title = string(r[:200])
				}
				out.Missing = append(out.Missing, Missing{ID: src.ID, Title: title})
			}
		}
	}
	if len(out.Missing) > 0 {
		return out, nil
	}
	type group struct {
		IDs      []string       `json:"ids"`
		Locators map[string]any `json:"locators,omitempty"`
	}
	groups := make([]group, 0, len(in.Citations))
	for _, c := range in.Citations {
		g := group{IDs: []string{}, Locators: map[string]any{}}
		for _, src := range c {
			id := item[src.ID]
			g.IDs = append(g.IDs, id)
			if src.Locator != "" {
				loc := map[string]string{"locator": src.Locator}
				if src.Label != "" {
					loc["label"] = src.Label
				}
				g.Locators[id] = loc
			}
		}
		groups = append(groups, g)
	}
	body := map[string]any{"citations": groups, "style": in.Style}
	if len(sent) > 0 {
		body["items"] = sent
	}
	if in.Locale != "" {
		body["locale"] = in.Locale
	}
	type piece struct {
		ID   string `json:"id"`
		Text string `json:"text"`
		HTML string `json:"html"`
	}
	var v struct {
		Style        string  `json:"style"`
		Locale       string  `json:"locale"`
		Citations    []piece `json:"citations"`
		Bibliography struct {
			Entries []piece `json:"entries"`
		} `json:"bibliography"`
	}
	if err := s.get(ctx, user, http.MethodPost, "/document", body, &v); err != nil {
		return nil, err
	}
	if len(v.Citations) != len(in.Citations) {
		return nil, errBadAnswer
	}
	out.Style, out.Locale = v.Style, v.Locale
	for _, c := range v.Citations {
		out.Citations = append(out.Citations, Formatted{Text: c.Text, Rich: rich(c.HTML, c.Text)})
	}
	for _, e := range v.Bibliography.Entries {
		id := first[e.ID]
		if id == "" {
			id = e.ID
		}
		out.Entries = append(out.Entries, doc.BibliographyEntry{ID: id, Text: e.Text, Rich: rich(e.HTML, e.Text)})
	}
	return out, nil
}

func (s *Service) AddToLibrary(ctx context.Context, user string, items []map[string]any) (int, error) {
	_, scope, err := s.link(ctx, user)
	if err != nil {
		return 0, err
	}
	if scope == "read" {
		return 0, errReadOnly
	}
	if len(items) == 0 || len(items) > maxSources {
		return 0, httpx.Fail(http.StatusBadRequest, "bad_sources", "name the sources to add")
	}
	added := 0
	for _, raw := range items {
		id, _ := raw["id"].(string)
		csl := trim(raw, "")
		text, err := json.Marshal([]any{csl})
		if err != nil || !validID(id) || len(text) > maxSource {
			return added, httpx.Fail(http.StatusBadRequest, "bad_sources", "a source could not be read")
		}
		var v struct {
			Added   []string `json:"added"`
			Skipped []struct {
				Of any `json:"duplicate_of"`
			} `json:"skipped"`
		}
		if err := s.get(ctx, user, http.MethodPost, "/import", map[string]any{"text": string(text), "format": "csljson"}, &v); err != nil {
			return added, err
		}
		item := ""
		switch {
		case len(v.Added) > 0:
			item = v.Added[0]
			added++
		case len(v.Skipped) > 0:
			switch of := v.Skipped[0].Of.(type) {
			case string:
				item = of
			case map[string]any:
				item, _ = of["id"].(string)
			}
		}
		if !validID(item) {
			return added, httpx.Fail(http.StatusBadGateway, "cite_failed", "FormCite did not add a source")
		}
		if _, err := s.st.W.ExecContext(ctx, "INSERT INTO cite_items (user_id, source, item) VALUES (?, ?, ?) ON CONFLICT (user_id, source) DO UPDATE SET item = excluded.item", user, id, item); err != nil {
			return added, err
		}
	}
	return added, nil
}
