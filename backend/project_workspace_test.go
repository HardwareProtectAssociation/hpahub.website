package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
)

func TestProjectWorkspaceTasks(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	owner := core.NewRecord(users)
	owner.SetEmail("task-owner@example.com")
	owner.SetRandomPassword()
	owner.Set("role", "member")
	if err := saveNewIdentifiedRecord(app, owner); err != nil {
		t.Fatal(err)
	}
	projects, err := app.FindCollectionByNameOrId("projects")
	if err != nil {
		t.Fatal(err)
	}
	project := core.NewRecord(projects)
	project.Set("creator_user_id", owner.Id)
	project.Set("owner_user_id", owner.Id)
	project.Set("title", "Task test")
	project.Set("review_status", "approved")
	project.Set("execution_status", "ongoing")
	project.Set("collaboration_mode", "collaborative")
	project.Set("join_mode", "open")
	project.Set("version", 1)
	project.Set("adventure_style", "project")
	if err := saveNewIdentifiedRecord(app, project); err != nil {
		t.Fatal(err)
	}
	token, err := owner.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}
	router, err := apis.NewRouter(app)
	if err != nil {
		t.Fatal(err)
	}
	bindProjectWorkspaceRoutes(&core.ServeEvent{App: app, Router: router})
	mux, err := router.BuildMux()
	if err != nil {
		t.Fatal(err)
	}
	path := "/api/hpahub/projects/" + project.Id + "/tasks"
	call := func(method, url, auth, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, url, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if auth != "" {
			req.Header.Set("Authorization", "Bearer "+auth)
		}
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, req)
		return res
	}
	body := `{"title":"Task","status":"open","start":"2026-12-01","end":"2026-12-10"}`
	if res := call("POST", path, "", body); res.Code != http.StatusForbidden {
		t.Fatalf("anonymous write: %d", res.Code)
	}
	if res := call("POST", path, token, `{"title":"Task","status":"open","start":"2026-12-10","end":"2026-12-01"}`); res.Code != http.StatusBadRequest {
		t.Fatalf("invalid dates: %d", res.Code)
	}
	var id string
	for i := 0; i < 21; i++ {
		res := call("POST", path, token, strings.Replace(body, "Task", fmt.Sprintf("Task %02d", i), 1))
		if res.Code != http.StatusOK {
			t.Fatalf("create: %d %s", res.Code, res.Body.String())
		}
		var item struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &item); err != nil {
			t.Fatal(err)
		}
		id = item.ID
	}
	res := call("PATCH", path+"/"+id, token, `{"title":"Updated","status":"completed","start":"2026-12-01","end":"2026-12-11"}`)
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"completed"`) {
		t.Fatalf("update: %d %s", res.Code, res.Body.String())
	}
	res = call("GET", path+"?offset=20", "", "")
	var page struct {
		Items   []map[string]any `json:"items"`
		HasMore bool             `json:"hasMore"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &page); err != nil || len(page.Items) != 1 || page.HasMore {
		t.Fatalf("second page: %s %v", res.Body.String(), err)
	}
	requests := "/api/hpahub/projects/" + project.Id + "/requests"
	requestBody := `{"title":"Equipment","description":"Need a test rig"}`
	if res := call("POST", requests, "", requestBody); res.Code != http.StatusForbidden {
		t.Fatalf("anonymous request creation: %d", res.Code)
	}
	for i := 0; i < 21; i++ {
		if res := call("POST", requests, token, requestBody); res.Code != http.StatusOK {
			t.Fatalf("create request: %d %s", res.Code, res.Body.String())
		}
	}
	res = call("GET", requests+"?offset=20", "", "")
	page = struct {
		Items   []map[string]any `json:"items"`
		HasMore bool             `json:"hasMore"`
	}{}
	if err := json.Unmarshal(res.Body.Bytes(), &page); err != nil || len(page.Items) != 1 || page.HasMore {
		t.Fatalf("request second page: %s %v", res.Body.String(), err)
	}
}
