package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
)

func TestProjectInvitationsRequireAcceptanceAndGrantSelectedAccess(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()
	owner := publicProjectTestUser(t, app, "invite-owner@example.com", "负责人")
	manager := publicProjectTestUser(t, app, "invite-manager@example.com", "管理者")
	writer := publicProjectTestUser(t, app, "invite-writer@example.com", "读写成员")
	reader := publicProjectTestUser(t, app, "invite-reader@example.com", "只读成员")
	reader.Set("role", "visitor")
	if err := app.Save(reader); err != nil {
		t.Fatal(err)
	}
	project := publicProjectTestProject(t, app, owner, "私有测试项目", "approved", "")
	project.Set("is_private", true)
	project.Set("allow_others_management", true)
	if err := app.Save(project); err != nil {
		t.Fatal(err)
	}
	member := core.NewRecord(publicProjectTestCollection(t, app, "project_members"))
	member.Set("project_id", project.Id)
	member.Set("user_id", manager.Id)
	member.Set("status", "active")
	member.Set("joined_at", time.Now())
	if err := app.Save(member); err != nil {
		t.Fatal(err)
	}
	grant := core.NewRecord(publicProjectTestCollection(t, app, "project_permission_grants"))
	grant.Set("project_id", project.Id)
	grant.Set("user_id", manager.Id)
	grant.Set("permission_code", "manage")
	grant.Set("granted_by", owner.Id)
	grant.Set("granted_at", time.Now())
	if err := app.Save(grant); err != nil {
		t.Fatal(err)
	}
	router, err := apis.NewRouter(app)
	if err != nil {
		t.Fatal(err)
	}
	bindProjectInvitationRoutes(&core.ServeEvent{App: app, Router: router})
	bindProjectCollaborationRoutes(&core.ServeEvent{App: app, Router: router})
	mux, err := router.BuildMux()
	if err != nil {
		t.Fatal(err)
	}
	call := func(user *core.Record, method, path, body string) *httptest.ResponseRecorder {
		token, err := user.NewAuthToken()
		if err != nil {
			t.Fatal(err)
		}
		request := httptest.NewRequest(method, path, strings.NewReader(body))
		request.Header.Set("Authorization", "Bearer "+token)
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		return response
	}
	base := "/api/hpahub/projects/" + project.Id
	if response := call(manager, "GET", base+"/collaborators", ""); response.Code != http.StatusOK {
		t.Fatalf("project manager cannot load collaborators: %d %s", response.Code, response.Body.String())
	}
	if response := call(manager, "POST", base+"/invitations", `{"userId":"`+writer.GetString("identity_code")+`","permission":"write"}`); response.Code != http.StatusOK {
		t.Fatalf("project manager cannot invite: %d %s", response.Code, response.Body.String())
	}
	if response := call(manager, "POST", base+"/invitations", `{"userId":"`+writer.GetString("identity_code")+`","permission":"read"}`); response.Code != http.StatusBadRequest {
		t.Fatalf("duplicate pending invitation status = %d: %s", response.Code, response.Body.String())
	}
	inbox := call(writer, "GET", "/api/hpahub/me/project-invitations", "")
	if inbox.Code != http.StatusOK || !strings.Contains(inbox.Body.String(), project.GetString("title")) || strings.Contains(inbox.Body.String(), "项目摘要") || strings.Contains(inbox.Body.String(), "项目详细介绍") {
		t.Fatalf("invitation inbox exposed unexpected project data or failed: %d %s", inbox.Code, inbox.Body.String())
	}
	var invitationPage struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(inbox.Body.Bytes(), &invitationPage); err != nil || len(invitationPage.Items) != 1 || invitationPage.Items[0].ID == "" {
		t.Fatalf("invitation id missing: %v, %s", err, inbox.Body.String())
	}
	respondPath := "/api/hpahub/me/project-invitations/" + invitationPage.Items[0].ID
	if response := call(writer, "PATCH", respondPath, `{"status":"accepted"}`); response.Code != http.StatusOK {
		t.Fatalf("accept invitation: %d %s", response.Code, response.Body.String())
	}
	if response := call(writer, "PATCH", respondPath, `{"status":"accepted"}`); response.Code != http.StatusBadRequest {
		t.Fatalf("duplicate acceptance status = %d: %s", response.Code, response.Body.String())
	}
	if _, err := app.FindFirstRecordByFilter("project_members", `project_id = {:project} && user_id = {:user} && status = "active"`, dbx.Params{"project": project.Id, "user": writer.Id}); err != nil {
		t.Fatalf("accepted invitation did not create active membership: %v", err)
	}
	if _, err := app.FindFirstRecordByFilter("project_permission_grants", `project_id = {:project} && user_id = {:user} && permission_code = "write" && revoked_at = ""`, dbx.Params{"project": project.Id, "user": writer.Id}); err != nil {
		t.Fatalf("accepted write invitation did not grant write access: %v", err)
	}
	if response := call(owner, "POST", base+"/invitations", `{"userId":"`+reader.GetString("identity_code")+`","permission":"read"}`); response.Code != http.StatusOK {
		t.Fatalf("read invitation to an external account failed: %d %s", response.Code, response.Body.String())
	}
	readerInbox := call(reader, "GET", "/api/hpahub/me/project-invitations", "")
	var readPage struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(readerInbox.Body.Bytes(), &readPage); err != nil || len(readPage.Items) != 1 || readPage.Items[0].ID == "" {
		t.Fatalf("read invitation id missing: %v, %s", err, readerInbox.Body.String())
	}
	if response := call(reader, "PATCH", "/api/hpahub/me/project-invitations/"+readPage.Items[0].ID, `{"status":"accepted"}`); response.Code != http.StatusOK {
		t.Fatalf("external account could not accept read invitation: %d %s", response.Code, response.Body.String())
	}
	if _, err := app.FindFirstRecordByFilter("project_permission_grants", `project_id = {:project} && user_id = {:user} && permission_code = "write" && revoked_at = ""`, dbx.Params{"project": project.Id, "user": reader.Id}); err == nil {
		t.Fatal("read invitation granted write access")
	}
}
