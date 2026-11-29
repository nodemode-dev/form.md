package claudecode

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"sync"
	"testing"

	"github.com/nodemode-ai/form.md/internal/policy"
)

type windowHub struct {
	mu        sync.Mutex
	bridge    *Bridge
	workspace string
	sent      []map[string]any
}

func (h *windowHub) Online(string) bool { return true }

func (h *windowHub) Send(_, _ string, data map[string]any) {
	h.mu.Lock()
	h.sent = append(h.sent, data)
	ws := h.workspace
	h.mu.Unlock()
	go h.bridge.Answer(data["call_id"].(string), ws, json.RawMessage(`{"ok":true}`), "")
}

func newWindowService(reach func(context.Context, *policy.Principal) ([]string, error)) (*Service, *windowHub) {
	hub := &windowHub{workspace: "w1"}
	s := &Service{Bridge: NewBridge(hub)}
	hub.bridge = s.Bridge
	s.Bridge.SetCatalogue("u1", []CommandSpec{{ID: "page.new", Mutates: true}, {ID: "account.signOut", Mutates: true}, {ID: "dock.newTerminal", Mutates: true}, {ID: "workspace.new"}})
	if reach != nil {
		s.SetReach(reach)
	}
	return s, hub
}

func reachW1(context.Context, *policy.Principal) ([]string, error) { return []string{"w1"}, nil }

func TestWindowCommandsCarryTheCredentialsWorkspaces(t *testing.T) {
	s, hub := newWindowService(reachW1)
	agent := &policy.Principal{UserID: "u1", Kind: policy.KindOAuth, Scope: "write", Workspaces: map[string]bool{"w1": true}}
	if _, err := s.RunCommand(context.Background(), agent, "page.new", nil); err != nil {
		t.Fatal(err)
	}
	if got := hub.sent[0]["workspaces"]; !reflect.DeepEqual(got, []string{"w1"}) {
		t.Fatalf("workspaces sent to the window: %v", got)
	}
	session := &policy.Principal{UserID: "u1", Kind: policy.KindSession, Scope: "write"}
	if _, err := s.RunCommand(context.Background(), session, "page.new", nil); err != nil {
		t.Fatal(err)
	}
	if _, ok := hub.sent[1]["workspaces"]; ok {
		t.Fatal("a session command was limited to a workspace list")
	}
}

func TestWindowCommandsRefusedWithoutAReachableWorkspace(t *testing.T) {
	agent := &policy.Principal{UserID: "u1", Kind: policy.KindToken, Scope: "write"}
	for name, reach := range map[string]func(context.Context, *policy.Principal) ([]string, error){
		"none reachable":     func(context.Context, *policy.Principal) ([]string, error) { return []string{}, nil },
		"not wired":          nil,
		"outside credential": reachW1,
	} {
		s, hub := newWindowService(reach)
		if _, err := s.RunCommand(context.Background(), agent, "page.new", nil); !errors.Is(err, ErrNoReach) {
			t.Fatalf("%s: err = %v", name, err)
		}
		if len(hub.sent) != 0 {
			t.Fatalf("%s: the command reached the window", name)
		}
	}
}

func TestWindowResultRefusedWhenTheWindowShowsAnotherWorkspace(t *testing.T) {
	s, hub := newWindowService(func(context.Context, *policy.Principal) ([]string, error) { return []string{"w1", "w2"}, nil })
	agent := &policy.Principal{UserID: "u1", Kind: policy.KindToken, Scope: "write", Workspaces: map[string]bool{"w1": true, "w2": true}}
	for _, shown := range []string{"w3", ""} {
		hub.mu.Lock()
		hub.workspace = shown
		hub.mu.Unlock()
		if _, err := s.RunCommand(context.Background(), agent, "page.new", nil); err == nil || err.Error() != ErrOutsideReach.Error() {
			t.Fatalf("window on %q: err = %v", shown, err)
		}
	}
	session := &policy.Principal{UserID: "u1", Kind: policy.KindSession, Scope: "write"}
	if _, err := s.RunCommand(context.Background(), session, "page.new", nil); err != nil {
		t.Fatalf("session command with the window on another workspace: %v", err)
	}
}

func TestAccountAndAdminCommandsStayWithTheSignedInPerson(t *testing.T) {
	s, hub := newWindowService(reachW1)
	agent := &policy.Principal{UserID: "u1", Kind: policy.KindToken, Scope: "write", AllWorkspaces: true}
	for _, id := range []string{"account.signOut", "dock.newTerminal", "workspace.new"} {
		if _, err := s.RunCommand(context.Background(), agent, id, nil); err == nil {
			t.Fatalf("%s ran for an agent credential", id)
		}
		if _, ok := s.DescribeFor(agent, id); ok {
			t.Fatalf("%s described to an agent credential", id)
		}
	}
	if len(hub.sent) != 0 {
		t.Fatal("a window-only command reached the window")
	}
	listed := s.CatalogueFor(agent, "").([]CommandSpec)
	if len(listed) != 1 || listed[0].ID != "page.new" {
		t.Fatalf("agent catalogue: %v", listed)
	}
	session := &policy.Principal{UserID: "u1", Kind: policy.KindSession, Scope: "write"}
	if n := len(s.CatalogueFor(session, "").([]CommandSpec)); n != 4 {
		t.Fatalf("session catalogue has %d commands", n)
	}
	if _, err := s.RunCommand(context.Background(), session, "account.signOut", nil); err != nil {
		t.Fatal(err)
	}
}
