package server_test

import (
	"net/http"
	"testing"
)

func TestDeletingFromTheTrashForGoodStaysWithTheSignedInPerson(t *testing.T) {
	e := newEnv(t, "")
	owner := e.setupOwner()
	ws := owner.workspaceID()
	kept := owner.createPage(ws, "Kept")
	gone := owner.createPage(ws, "Gone")
	for _, id := range []string{kept, gone} {
		if r := owner.do("DELETE", "/api/pages/"+id, nil); r.Status >= 300 {
			t.Fatalf("move to the trash: %d %s", r.Status, r.Body)
		}
	}
	tok := owner.apiToken("write")
	anon := e.client()
	for _, path := range []string{"/api/pages/" + kept + "/forever", "/api/workspaces/" + ws + "/trash"} {
		r := anon.do("DELETE", path, nil, withBearer(tok))
		if r.Status != http.StatusForbidden || r.Code(t) != "session_only" {
			t.Fatalf("DELETE %s with a token: %d %s, want 403 session_only", path, r.Status, r.Body)
		}
	}
	if r := anon.do("POST", "/api/pages/"+kept+"/restore", nil, withBearer(tok)); r.Status != http.StatusOK {
		t.Fatalf("restore with a token: %d %s", r.Status, r.Body)
	}
	if r := owner.do("DELETE", "/api/pages/"+gone+"/forever", nil); r.Status != http.StatusNoContent {
		t.Fatalf("delete for good in the window: %d %s", r.Status, r.Body)
	}
	if r := owner.do("DELETE", "/api/workspaces/"+ws+"/trash", nil); r.Status != http.StatusOK {
		t.Fatalf("empty the trash in the window: %d %s", r.Status, r.Body)
	}
}
