package mcp

import (
	"context"
	"encoding/json"

	"github.com/nodemode-ai/form.md/internal/agentrun"
	"github.com/nodemode-ai/form.md/internal/contextpack"
	"github.com/nodemode-ai/form.md/internal/policy"
)

var offlineMethods = map[string]bool{
	"server/discover": true, "initialize": true, "ping": true, "tools/list": true,
	"resources/list": true, "resources/templates/list": true, "resources/read": true, "prompts/list": true, "prompts/get": true,
}

type noWindow struct{ Window }

type noFamily struct{ Family }

func Offline(d Deps) func(msg []byte) []byte {
	pol, err := contextpack.LoadPolicy(d.Skill)
	if err != nil {
		return func([]byte) []byte { return nil }
	}
	d.Runs, d.Context, d.Window, d.Family = agentrun.New(nil, nil, nil), contextpack.New(contextpack.Deps{Policy: pol}), noWindow{}, noFamily{}
	s := New(d)
	return func(msg []byte) []byte {
		var req rpcRequest
		if json.Unmarshal(msg, &req) != nil || !offlineMethods[req.Method] || len(req.ID) == 0 || string(req.ID) == "null" {
			return nil
		}
		var params struct {
			Meta map[string]json.RawMessage `json:"_meta"`
		}
		_ = json.Unmarshal(req.Params, &params)
		c := &call{p: &policy.Principal{Scope: "write"}, nonce: newNonce()}
		_, c.modern = params.Meta[metaPrefix+"protocolVersion"]
		resp := rpcResponse{JSONRPC: "2.0", ID: req.ID}
		resp.Result, resp.Error = s.dispatch(context.Background(), c, req)
		if m, ok := resp.Result.(map[string]any); ok && c.modern {
			m["resultType"] = "complete"
			m["_meta"] = map[string]any{metaPrefix + "serverInfo": s.serverInfo()}
		}
		out, err := json.Marshal(resp)
		if err != nil {
			return nil
		}
		return out
	}
}
