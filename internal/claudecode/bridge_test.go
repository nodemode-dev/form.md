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
	mu     sync.Mutex
	bridge *Bridge
	sent   []map[string]any
}

func (h *windowHub) Online(string) bool { return true }

func (h *windowHub) Send(_, _ string, data map[string]any) {
	h.mu.Lock()
	h.sent = append(h.sent, data)
	h.mu.Unlock()
	go h.bridge.Answer(data["call_id"].(string), json.RawMessage(`{"ok":true}`), "")
}

func newWindowService(reach func(context.Context, *policy.Principal) ([]string, error)) (*Service, *windowHub) {
	hub := &windowHub{}
	s := &Service{Bridge: NewBridge(hub)}
	hub.bridge = s.Bridge
	s.Bridge.SetCatalogue("u1", []CommandSpec{{ID: "page.new", Mutates: true}})
	if reach != nil {
		s.SetReach(reach)
	}
	return s, hub
}

func TestWindowCommandsCarryTheCredentialsWorkspaces(t *testing.T) {
	s, hub := newWindowService(func(context.Context, *policy.Principal) ([]string, error) { return []string{"w1"}, nil })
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
		"none reachable": func(context.Context, *policy.Principal) ([]string, error) { return []string{}, nil },
		"not wired":      nil,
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
