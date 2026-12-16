package ai

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
)

type Preset struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	BaseURL string `json:"base_url"`
	Kind    string `json:"kind"`
	Local   bool   `json:"local"`
}

var Presets = []Preset{
	{ID: "opencode-zen", Name: "OpenCode", BaseURL: "https://opencode.ai/inference/openai/v1", Kind: "opencode-zen"},
	{ID: "opencode-go", Name: "OpenCode Go", BaseURL: "https://opencode.ai/zen/go/v1", Kind: "opencode-go"},
	{ID: "anthropic", Name: "Anthropic", BaseURL: "https://api.anthropic.com/v1", Kind: "anthropic"},
	{ID: "openai", Name: "OpenAI", BaseURL: "https://api.openai.com/v1", Kind: "openai"},
	{ID: "xai", Name: "xAI", BaseURL: "https://api.x.ai/v1", Kind: "xai"},
	{ID: "google", Name: "Google", BaseURL: "https://generativelanguage.googleapis.com/v1beta/openai", Kind: "gemini"},
	{ID: "openrouter", Name: "OpenRouter", BaseURL: "https://openrouter.ai/api/v1", Kind: "openrouter"},
	{ID: "ollama", Name: "Ollama", BaseURL: "http://127.0.0.1:11434/v1", Kind: "ollama", Local: true},
	{ID: "lmstudio", Name: "LM Studio", BaseURL: "http://127.0.0.1:1234/v1", Kind: "lmstudio", Local: true},
}

const (
	opencodeInference = "https://opencode.ai/inference/"
	opencodeModels    = "https://opencode.ai/inference/v1/models"
	opencodeAnthropic = "https://opencode.ai/inference/anthropic"
)

func localKind(kind string) bool {
	return kind == "ollama" || kind == "lmstudio" || kind == "compatible"
}

type DocEntry struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Name    string `json:"name"`
	BaseURL string `json:"base_url"`
	Model   string `json:"model"`
	KeyRef  string `json:"key_ref"`
}

type Doc struct {
	Active string     `json:"active"`
	List   []DocEntry `json:"list"`
}

func KeyRef(id string) string { return "provider:" + id }

func (s *Service) Doc(ctx context.Context) (Doc, error) {
	list, err := s.Providers(ctx)
	if err != nil {
		return Doc{}, err
	}
	defPID, defModel, _ := strings.Cut(s.set.Get("ai.default_model"), ":")
	model := func(p ProviderInfo) string {
		if p.ID == defPID {
			return defModel
		}
		for _, m := range p.Models {
			if m.Enabled {
				return m.Model
			}
		}
		return ""
	}
	base := func(p ProviderInfo, fallback string) string {
		if p.BaseURL != "" {
			return p.BaseURL
		}
		return fallback
	}
	doc := Doc{List: []DocEntry{}}
	taken := map[string]string{}
	for _, pre := range Presets {
		e := DocEntry{ID: pre.ID, Kind: "preset", Name: pre.Name, BaseURL: pre.BaseURL, KeyRef: KeyRef(pre.ID)}
		for _, p := range list {
			if p.Kind == pre.Kind && taken[p.ID] == "" {
				taken[p.ID] = pre.ID
				e.BaseURL, e.Model = base(p, pre.BaseURL), model(p)
				break
			}
		}
		doc.List = append(doc.List, e)
	}
	for _, p := range list {
		if taken[p.ID] != "" {
			continue
		}
		id := "custom-" + p.ID
		taken[p.ID] = id
		doc.List = append(doc.List, DocEntry{ID: id, Kind: "custom", Name: p.Name, BaseURL: base(p, Kinds[p.Kind]), Model: model(p), KeyRef: KeyRef(id)})
	}
	doc.Active = taken[defPID]
	if doc.Active == "" {
		for _, p := range list {
			if p.Enabled && (p.HasKey || localKind(p.Kind)) {
				doc.Active = taken[p.ID]
				break
			}
		}
	}
	return doc, nil
}

func (s *Service) Sync(ctx context.Context) {
	doc, err := s.Doc(ctx)
	if err != nil {
		return
	}
	raw, err := json.Marshal(doc)
	if err != nil || string(raw) == s.set.Get("providers") {
		return
	}
	if err := s.set.Set(ctx, map[string]string{"providers": string(raw)}); err != nil && s.log != nil {
		s.log.Warn("ai: the providers setting was not written", "err", err)
	}
}

type zen struct {
	base   string
	key    string
	client *http.Client
}

var zenListed sync.Map

func (z *zen) inference() bool { return strings.HasPrefix(z.base, opencodeInference) }

func (z *zen) chat() *openai {
	return &openai{base: z.base, key: z.key, client: z.client, maxField: "max_tokens"}
}

func (z *zen) messages() *anthropic {
	base := strings.TrimSuffix(strings.TrimRight(z.base, "/"), "/v1")
	if z.inference() {
		base = opencodeAnthropic
	}
	return &anthropic{base: base, key: z.key, client: z.client, bearer: true}
}

func saysMessages(row map[string]any) bool {
	if row["recommended_api"] == "messages" || row["api"] == "messages" {
		return true
	}
	if api, ok := row["api"].(map[string]any); ok {
		if _, has := api["messages"]; has {
			return true
		}
	}
	for _, k := range []string{"owned_by", "provider", "type", "format", "npm"} {
		if v, ok := row[k].(string); ok && strings.Contains(strings.ToLower(v), "anthropic") {
			return true
		}
	}
	return false
}

func (z *zen) Models(ctx context.Context) ([]ModelInfo, error) {
	url := strings.TrimRight(z.base, "/") + "/models"
	if z.inference() {
		url = opencodeModels
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if z.key != "" {
		req.Header.Set("Authorization", "Bearer "+z.key)
	}
	resp, err := z.client.Do(req)
	if err != nil {
		return nil, &ProviderError{Message: "could not reach the provider"}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, providerFail(resp)
	}
	var page struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&page); err != nil {
		return nil, err
	}
	viaMessages := map[string]bool{}
	out := make([]ModelInfo, 0, len(page.Data))
	for _, row := range page.Data {
		id, _ := row["id"].(string)
		if id == "" {
			continue
		}
		viaMessages[id] = saysMessages(row)
		out = append(out, ModelInfo{ID: id, Label: id})
	}
	zenListed.Store(z.base, viaMessages)
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (z *zen) wire(ctx context.Context, model string) string {
	if strings.HasPrefix(model, "gpt-") {
		return "responses"
	}
	listed, ok := zenListed.Load(z.base)
	if !ok {
		if _, err := z.Models(ctx); err == nil {
			listed, ok = zenListed.Load(z.base)
		}
	}
	if ok && listed.(map[string]bool)[model] {
		return "messages"
	}
	return "chat"
}

func (z *zen) Stream(ctx context.Context, req Request, onText func(string) error) (*Result, error) {
	switch z.wire(ctx, req.Model) {
	case "responses":
		return z.responses(ctx, req, onText)
	case "messages":
		return z.messages().Stream(ctx, req, onText)
	}
	return z.chat().Stream(ctx, req, onText)
}
