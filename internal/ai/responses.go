package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
)

func responsesInput(msgs []Message) []map[string]any {
	out := []map[string]any{}
	for _, m := range msgs {
		role, kind := "user", "input_text"
		if m.Role == "assistant" {
			role, kind = "assistant", "output_text"
		}
		var text strings.Builder
		var items []map[string]any
		for _, p := range m.Parts {
			switch p.Type {
			case "text":
				text.WriteString(p.Text)
			case "tool_use":
				args := string(p.Input)
				if args == "" {
					args = "{}"
				}
				items = append(items, map[string]any{"type": "function_call", "call_id": p.ID, "name": p.Name, "arguments": args})
			case "tool_result":
				items = append(items, map[string]any{"type": "function_call_output", "call_id": p.ID, "output": p.Result})
			}
		}
		if text.Len() > 0 {
			out = append(out, map[string]any{"role": role, "content": []map[string]any{{"type": kind, "text": text.String()}}})
		}
		out = append(out, items...)
	}
	return out
}

func (z *zen) responses(ctx context.Context, req Request, onText func(string) error) (*Result, error) {
	body := map[string]any{"model": req.Model, "stream": true, "input": responsesInput(req.Messages)}
	if req.System != "" {
		body["instructions"] = req.System
	}
	if req.MaxTokens > 0 {
		body["max_output_tokens"] = req.MaxTokens
	}
	if len(req.Tools) > 0 {
		tools := make([]map[string]any, 0, len(req.Tools))
		for _, t := range req.Tools {
			tools = append(tools, map[string]any{"type": "function", "name": t.Name, "description": t.Description, "parameters": t.Schema})
		}
		body["tools"] = tools
	}
	b, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	resp, err := z.chat().req(ctx, http.MethodPost, "/responses", bytes.NewReader(b), "application/json")
	if err != nil {
		return nil, &ProviderError{Message: "could not reach the provider"}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, providerFail(resp)
	}
	res := &Result{Stop: "end_turn"}
	var text strings.Builder
	err = sse(resp.Body, func(_ string, data string) error {
		var ev struct {
			Type  string `json:"type"`
			Delta string `json:"delta"`
			Item  struct {
				Type      string `json:"type"`
				CallID    string `json:"call_id"`
				Name      string `json:"name"`
				Arguments string `json:"arguments"`
			} `json:"item"`
			Response struct {
				Usage *struct {
					Input  int `json:"input_tokens"`
					Output int `json:"output_tokens"`
				} `json:"usage"`
				Error *struct {
					Message string `json:"message"`
				} `json:"error"`
			} `json:"response"`
			Message string `json:"message"`
		}
		if json.Unmarshal([]byte(data), &ev) != nil {
			return nil
		}
		if ev.Response.Usage != nil {
			res.Usage = Usage{Input: ev.Response.Usage.Input, Output: ev.Response.Usage.Output}
		}
		switch ev.Type {
		case "response.output_text.delta":
			text.WriteString(ev.Delta)
			if onText != nil && ev.Delta != "" {
				return onText(ev.Delta)
			}
		case "response.output_item.done":
			if ev.Item.Type == "function_call" {
				input := json.RawMessage(ev.Item.Arguments)
				if !json.Valid(input) {
					input = json.RawMessage("{}")
				}
				res.Calls = append(res.Calls, ToolCall{ID: ev.Item.CallID, Name: ev.Item.Name, Input: input})
			}
		case "response.incomplete":
			res.Stop = "max_tokens"
		case "response.completed":
			return errStop
		case "response.failed", "error":
			msg := ev.Message
			if ev.Response.Error != nil {
				msg = ev.Response.Error.Message
			}
			return &ProviderError{Message: msg}
		}
		return nil
	})
	res.Text = text.String()
	if err != nil && err != errStop {
		return res, err
	}
	if len(res.Calls) > 0 {
		res.Stop = "tool_use"
	}
	return res, nil
}
