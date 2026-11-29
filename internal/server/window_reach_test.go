package server_test

import (
	"context"
	"testing"

	"github.com/nodemode-ai/form.md/internal/policy"
	"github.com/nodemode-ai/form.md/internal/store"
)

func TestEmergencyAccessFollowsTheCredentialLimits(t *testing.T) {
	e := newEnv(t, "")
	owner := e.setupOwner()
	home := owner.workspaceID()
	ctx := context.Background()
	db := e.srv.Deps.Store.W
	var uid string
	if err := e.srv.Deps.Store.R.QueryRowContext(ctx, "SELECT id FROM users WHERE role = 'owner'").Scan(&uid); err != nil {
		t.Fatal(err)
	}
	later := store.NowMS() + 3600_000
	if _, err := db.ExecContext(ctx, `INSERT INTO workspaces (id, name, created_at, updated_at, agent_access) VALUES ('wopen', 'Open', 1, 1, 'open'), ('wshut', 'Shut', 1, 1, 'closed')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO break_glass (id, user_id, workspace_id, reason, created_at, expires_at) VALUES ('bg1', ?, 'wopen', 'check', 1, ?), ('bg2', ?, 'wshut', 'check', 1, ?)`, uid, later, uid, later); err != nil {
		t.Fatal(err)
	}
	listed := func(p *policy.Principal) map[string]bool {
		list, _, err := e.srv.Work.List(ctx, p)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]bool{}
		for _, w := range list {
			out[w.ID] = true
		}
		return out
	}
	reach := func(p *policy.Principal) map[string]bool {
		ids, err := e.srv.Work.Reachable(ctx, p)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]bool{}
		for _, id := range ids {
			out[id] = true
		}
		return out
	}
	session := &policy.Principal{UserID: uid, Role: "owner", Kind: policy.KindSession, Scope: "write"}
	every := &policy.Principal{UserID: uid, Role: "owner", Kind: policy.KindToken, Scope: "write", AllWorkspaces: true}
	one := &policy.Principal{UserID: uid, Role: "owner", Kind: policy.KindToken, Scope: "write", Workspaces: map[string]bool{home: true}}

	if got := listed(session); !got["wopen"] || !got["wshut"] {
		t.Fatalf("session list: %v", got)
	}
	if got := listed(every); !got["wopen"] || got["wshut"] {
		t.Fatalf("token list ignores the agent setting: %v", got)
	}
	if got := listed(one); got["wopen"] || got["wshut"] || !got[home] {
		t.Fatalf("token list ignores the token's workspaces: %v", got)
	}
	if got := reach(every); got["wopen"] || got["wshut"] || !got[home] {
		t.Fatalf("window reach for a token: %v", got)
	}
	if got := reach(one); len(got) != 1 || !got[home] {
		t.Fatalf("window reach for a one-workspace token: %v", got)
	}
	if got := reach(session); !got["wopen"] || !got[home] {
		t.Fatalf("window reach for the session: %v", got)
	}
}
