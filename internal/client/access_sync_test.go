package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

type recordedCall struct {
	Path string
	Body map[string]any
}

// newRecordingClient returns a client whose server answers every path through
// respond and records the requests it saw.
func newRecordingClient(t *testing.T, respond func(path string) string) (*Client, *[]recordedCall) {
	t.Helper()
	var (
		mu    sync.Mutex
		calls []recordedCall
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		mu.Lock()
		calls = append(calls, recordedCall{Path: r.URL.Path, Body: body})
		mu.Unlock()
		_, _ = w.Write([]byte(respond(r.URL.Path)))
	}))
	t.Cleanup(server.Close)
	c, err := NewClient(server.URL, "test-token", false)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c, &calls
}

func wantGroupRead(id string) map[string]any {
	return map[string]any{
		"read":  map[string]any{"group_ids": []string{id}, "user_ids": []string{}},
		"write": map[string]any{"group_ids": []string{}, "user_ids": []string{}},
	}
}

const (
	oldGrant = `"access_grants":[{"principal_type":"group","principal_id":"old","permission":"read"}]`
	newGrant = `"access_grants":[{"principal_type":"group","principal_id":"new","permission":"read"}]`
)

// Open WebUI >= 0.14 ignores access_grants on update: the update response still
// carries the old grants, so the client must follow up with access/update.
func TestUpdateToolSyncsGrantsWhenServerIgnoresThem(t *testing.T) {
	c, calls := newRecordingClient(t, func(path string) string {
		if path == "/api/v1/tools/id/t1/access/update" {
			return `{"id":"t1","user_id":"u","name":"T","content":"x","meta":{},` + newGrant + `}`
		}
		return `{"id":"t1","user_id":"u","name":"T","content":"x","meta":{},` + oldGrant + `}`
	})
	out, err := c.UpdateTool(context.Background(), "t1", ToolForm{ID: "t1", Name: "T", Content: "x", AccessControl: wantGroupRead("new")})
	if err != nil {
		t.Fatalf("UpdateTool: %v", err)
	}
	if len(*calls) != 2 || (*calls)[1].Path != "/api/v1/tools/id/t1/access/update" {
		t.Fatalf("expected update then access/update, got %+v", *calls)
	}
	grants, _ := (*calls)[1].Body["access_grants"].([]any)
	if len(grants) != 1 {
		t.Fatalf("expected one grant sent, got %+v", (*calls)[1].Body)
	}
	if !accessControlEqual(out.AccessControl, wantGroupRead("new")) {
		t.Fatalf("returned access control not refreshed: %+v", out.AccessControl)
	}
}

// Older servers apply grants on update: no extra request.
func TestUpdateToolSkipsAccessUpdateWhenAlreadyApplied(t *testing.T) {
	c, calls := newRecordingClient(t, func(string) string {
		return `{"id":"t1","user_id":"u","name":"T","content":"x","meta":{},` + newGrant + `}`
	})
	if _, err := c.UpdateTool(context.Background(), "t1", ToolForm{ID: "t1", Name: "T", Content: "x", AccessControl: wantGroupRead("new")}); err != nil {
		t.Fatalf("UpdateTool: %v", err)
	}
	if len(*calls) != 1 {
		t.Fatalf("expected a single request, got %+v", *calls)
	}
}

// A server holding only wildcard grants looks like "no concrete grants"; with
// nothing requested there is nothing to sync, so wildcards are left alone.
func TestUpdateToolLeavesWildcardGrantsWhenNoneRequested(t *testing.T) {
	c, calls := newRecordingClient(t, func(string) string {
		return `{"id":"t1","user_id":"u","name":"T","content":"x","meta":{},"access_grants":[{"principal_type":"user","principal_id":"*","permission":"read"}]}`
	})
	if _, err := c.UpdateTool(context.Background(), "t1", ToolForm{ID: "t1", Name: "T", Content: "x"}); err != nil {
		t.Fatalf("UpdateTool: %v", err)
	}
	if len(*calls) != 1 {
		t.Fatalf("expected a single request, got %+v", *calls)
	}
}

func TestUpdateModelSyncsGrantsWithIDInBody(t *testing.T) {
	c, calls := newRecordingClient(t, func(path string) string {
		if path == "/api/v1/models/model/access/update" {
			return `{"id":"m1","user_id":"u","name":"M","params":{},"meta":{},` + newGrant + `}`
		}
		return `{"id":"m1","user_id":"u","name":"M","params":{},"meta":{},` + oldGrant + `}`
	})
	out, err := c.UpdateModel(context.Background(), "m1", ModelForm{ID: "m1", Name: "M", AccessControl: wantGroupRead("new")})
	if err != nil {
		t.Fatalf("UpdateModel: %v", err)
	}
	if len(*calls) != 2 || (*calls)[1].Body["id"] != "m1" {
		t.Fatalf("expected access/update with id in body, got %+v", *calls)
	}
	if !accessControlEqual(out.AccessControl, wantGroupRead("new")) {
		t.Fatalf("returned access control not refreshed: %+v", out.AccessControl)
	}
}

func TestUpdateSkillSyncsGrantsWhenServerIgnoresThem(t *testing.T) {
	c, calls := newRecordingClient(t, func(path string) string {
		if path == "/api/v1/skills/id/s1/access/update" {
			return `{"id":"s1","user_id":"u","name":"S","content":"x","meta":{},` + newGrant + `}`
		}
		return `{"id":"s1","user_id":"u","name":"S","content":"x","meta":{},` + oldGrant + `}`
	})
	if _, err := c.UpdateSkill(context.Background(), "s1", SkillForm{ID: "s1", Name: "S", Content: "x", AccessControl: wantGroupRead("new")}); err != nil {
		t.Fatalf("UpdateSkill: %v", err)
	}
	if len(*calls) != 2 || (*calls)[1].Path != "/api/v1/skills/id/s1/access/update" {
		t.Fatalf("expected update then access/update, got %+v", *calls)
	}
}

func TestUpdateKnowledgeAndPromptSyncGrants(t *testing.T) {
	c, calls := newRecordingClient(t, func(path string) string {
		grant := oldGrant
		if len(path) > len("/access/update") && path[len(path)-len("/access/update"):] == "/access/update" {
			grant = newGrant
		}
		return `{"id":"x1","user_id":"u","name":"N","command":"/p","content":"c",` + grant + `}`
	})
	ctx := context.Background()
	if _, err := c.UpdateKnowledge(ctx, "k1", KnowledgeForm{Name: "N", AccessControl: wantGroupRead("new")}); err != nil {
		t.Fatalf("UpdateKnowledge: %v", err)
	}
	if _, err := c.UpdatePrompt(ctx, "p1", PromptForm{Command: "/p", Name: "N", Content: "c", AccessControl: wantGroupRead("new")}); err != nil {
		t.Fatalf("UpdatePrompt: %v", err)
	}
	var paths []string
	for _, call := range *calls {
		paths = append(paths, call.Path)
	}
	want := []string{
		"/api/v1/knowledge/k1/update", "/api/v1/knowledge/k1/access/update",
		"/api/v1/prompts/id/p1/update", "/api/v1/prompts/id/p1/access/update",
	}
	if len(paths) != len(want) {
		t.Fatalf("got %v, want %v", paths, want)
	}
	for i := range want {
		if paths[i] != want[i] {
			t.Fatalf("got %v, want %v", paths, want)
		}
	}
}
