package main

import (
	"encoding/json"
	"fmt"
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

func TestProjectStatusFollowsActiveTasks(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()

	owner := publicProjectTestUser(t, app, "lifecycle-owner@example.com", "项目负责人")
	project := publicProjectTestProject(t, app, owner, "任务状态项目", "approved", "")
	router, err := apis.NewRouter(app)
	if err != nil {
		t.Fatal(err)
	}
	bindProjectWorkspaceRoutes(&core.ServeEvent{App: app, Router: router})
	bindMyProjectRoutes(&core.ServeEvent{App: app, Router: router})
	mux, err := router.BuildMux()
	if err != nil {
		t.Fatal(err)
	}
	token, err := owner.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}
	call := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, req)
		return res
	}
	status := func(want string) {
		t.Helper()
		current, err := app.FindRecordById("projects", project.Id)
		if err != nil {
			t.Fatal(err)
		}
		if current.GetString("execution_status") != want {
			t.Fatalf("project status = %q, want %q", current.GetString("execution_status"), want)
		}
	}
	path := "/api/hpahub/projects/" + project.Id + "/tasks"
	created := call(http.MethodPost, path, `{"title":"First","description":"","status":"completed"}`)
	if created.Code != http.StatusOK {
		t.Fatalf("create completed task: %d %s", created.Code, created.Body.String())
	}
	var task struct {
		ID       string `json:"id"`
		Revision int    `json:"revision"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &task); err != nil {
		t.Fatal(err)
	}
	status("completed")

	second := call(http.MethodPost, path, `{"title":"Second","description":"","status":"open"}`)
	if second.Code != http.StatusOK {
		t.Fatalf("create open task: %d %s", second.Code, second.Body.String())
	}
	var openTask struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(second.Body.Bytes(), &openTask); err != nil {
		t.Fatal(err)
	}
	status("ongoing")

	openRecord, err := app.FindRecordById("project_tasks", openTask.ID)
	if err != nil {
		t.Fatal(err)
	}
	updated := call(http.MethodPatch, path+"/"+openTask.ID, fmt.Sprintf(`{"title":"Second","description":"","status":"cancelled","revision":%d}`, openRecord.GetInt("revision")))
	if updated.Code != http.StatusOK {
		t.Fatalf("cancel task: %d %s", updated.Code, updated.Body.String())
	}
	status("completed")

	deleted := call(http.MethodDelete, path+"/"+task.ID, "")
	if deleted.Code != http.StatusOK {
		t.Fatalf("delete completed task: %d %s", deleted.Code, deleted.Body.String())
	}
	status("completed")
	deleted = call(http.MethodDelete, path+"/"+openTask.ID, "")
	if deleted.Code != http.StatusOK {
		t.Fatalf("delete final task: %d %s", deleted.Code, deleted.Body.String())
	}
	status("ongoing")

	restored := call(http.MethodPost, path+"/"+task.ID+"/restore", "{}")
	if restored.Code != http.StatusOK {
		t.Fatalf("restore completed task: %d %s", restored.Code, restored.Body.String())
	}
	status("completed")

	edit := call(http.MethodPatch, "/api/hpahub/me/projects/"+project.Id, `{"title":"任务状态项目","summary":"项目摘要","description":"项目详细介绍","repeatable":true,"repeatLimit":2}`)
	if edit.Code != http.StatusOK {
		t.Fatalf("enable repeatable: %d %s", edit.Code, edit.Body.String())
	}
	status("ongoing")
}

func TestProjectParticipantPreviewAndPages(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()

	owner := publicProjectTestUser(t, app, "participants-owner@example.com", "负责人")
	project := publicProjectTestProject(t, app, owner, "参与者项目", "approved", "")
	for i := 0; i < 25; i++ {
		member := publicProjectTestUser(t, app, fmt.Sprintf("participants-%02d@example.com", i), fmt.Sprintf("成员%d", i))
		relation := core.NewRecord(publicProjectTestCollection(t, app, "project_members"))
		relation.Set("project_id", project.Id)
		relation.Set("user_id", member.Id)
		relation.Set("status", "active")
		relation.Set("joined_at", time.Now().Add(time.Duration(i)*time.Second))
		publicProjectTestSave(t, app, relation)
	}
	router, err := apis.NewRouter(app)
	if err != nil {
		t.Fatal(err)
	}
	serve := &core.ServeEvent{App: app, Router: router}
	bindPublicProjectRoutes(serve)
	bindProjectWorkspaceRoutes(serve)
	mux, err := router.BuildMux()
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) *httptest.ResponseRecorder {
		t.Helper()
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		return response
	}
	list := get("/api/hpahub/projects")
	if list.Code != http.StatusOK {
		t.Fatalf("project hall status = %d: %s", list.Code, list.Body.String())
	}
	var hall struct {
		Items []publicProject `json:"items"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &hall); err != nil {
		t.Fatal(err)
	}
	if len(hall.Items) != 1 || hall.Items[0].ParticipantCount != 26 || len(hall.Items[0].ParticipantPreview) != 5 || !hall.Items[0].ParticipantsHasMore {
		t.Fatalf("participant preview = %+v", hall.Items)
	}
	if strings.Contains(list.Body.String(), `"coreMembers"`) || strings.Contains(list.Body.String(), `"sponsorMembers"`) || strings.Contains(list.Body.String(), `"managers"`) {
		t.Fatalf("hall still exposes old member rows: %s", list.Body.String())
	}
	var page struct {
		Items      []map[string]string `json:"items"`
		HasMore    bool                `json:"hasMore"`
		NextOffset int                 `json:"nextOffset"`
	}
	first := get("/api/hpahub/projects/" + project.Id + "/public-participants")
	if first.Code != http.StatusOK || json.Unmarshal(first.Body.Bytes(), &page) != nil || len(page.Items) != 20 || !page.HasMore || page.NextOffset != 20 {
		t.Fatalf("first participant page = %d %s", first.Code, first.Body.String())
	}
	firstIDs := map[string]bool{}
	for _, item := range page.Items {
		firstIDs[item["id"]] = true
	}
	second := get("/api/hpahub/projects/" + project.Id + "/public-participants?offset=20")
	if second.Code != http.StatusOK || json.Unmarshal(second.Body.Bytes(), &page) != nil || len(page.Items) != 6 || page.HasMore || page.NextOffset != 26 {
		t.Fatalf("second participant page = %d %s", second.Code, second.Body.String())
	}
	for _, item := range page.Items {
		if firstIDs[item["id"]] {
			t.Fatalf("duplicate participant across pages: %s", item["id"])
		}
	}
}

func TestTerminatedProjectIsReadableAndReadOnly(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()

	owner := publicProjectTestUser(t, app, "terminate-owner@example.com", "负责人")
	manager := publicProjectTestUser(t, app, "terminate-manager@example.com", "管理者")
	applicant := publicProjectTestUser(t, app, "terminate-applicant@example.com", "申请者")
	project := publicProjectTestProject(t, app, owner, "终止项目", "approved", "")
	project.Set("allow_others_management", true)
	project.Set("planned_start_date", "2026-12-10")
	project.Set("schedule_note", "保留项目日期")
	project.Set("join_mode", "approval")
	publicProjectTestSave(t, app, project)
	membership := core.NewRecord(publicProjectTestCollection(t, app, "project_members"))
	membership.Set("project_id", project.Id)
	membership.Set("user_id", manager.Id)
	membership.Set("status", "active")
	membership.Set("joined_at", time.Now())
	publicProjectTestSave(t, app, membership)
	grant := core.NewRecord(publicProjectTestCollection(t, app, "project_permission_grants"))
	grant.Set("project_id", project.Id)
	grant.Set("user_id", manager.Id)
	grant.Set("permission_code", "manage")
	grant.Set("granted_by", owner.Id)
	grant.Set("granted_at", time.Now())
	publicProjectTestSave(t, app, grant)
	invitation := core.NewRecord(publicProjectTestCollection(t, app, "project_invitations"))
	invitation.Set("project_id", project.Id)
	invitation.Set("inviter_user_id", owner.Id)
	invitation.Set("invitee_user_id", applicant.Id)
	invitation.Set("permission", "read")
	invitation.Set("status", "pending")
	publicProjectTestSave(t, app, invitation)

	tasks := publicProjectTestCollection(t, app, "project_tasks")
	makeTask := func(projectID, title string, deleted bool) *core.Record {
		t.Helper()
		task := core.NewRecord(tasks)
		task.Set("project_id", projectID)
		task.Set("creator_user_id", owner.Id)
		task.Set("title", title)
		task.Set("description", "保留任务内容")
		task.Set("status", "open")
		task.Set("planned_start", "2026-12-01")
		task.Set("planned_end", "2026-12-08")
		if deleted {
			task.Set("deleted_at", time.Now())
		}
		publicProjectTestSave(t, app, task)
		return task
	}
	activeTask := makeTask(project.Id, "活动任务", false)
	deletedTask := makeTask(project.Id, "回收站任务", true)
	externalProject := publicProjectTestProject(t, app, owner, "其他项目", "approved", "")
	externalTask := makeTask(externalProject.Id, "外部任务", false)
	dependencies := publicProjectTestCollection(t, app, "project_task_dependencies")
	for _, edge := range [][2]string{{activeTask.Id, deletedTask.Id}, {externalTask.Id, activeTask.Id}, {activeTask.Id, externalTask.Id}} {
		dependency := core.NewRecord(dependencies)
		dependency.Set("task_id", edge[0])
		dependency.Set("predecessor_id", edge[1])
		publicProjectTestSave(t, app, dependency)
	}
	resourceRequest := core.NewRecord(publicProjectTestCollection(t, app, "project_resource_requests"))
	resourceRequest.Set("project_id", project.Id)
	resourceRequest.Set("creator_user_id", owner.Id)
	resourceRequest.Set("title", "材料请求")
	resourceRequest.Set("description", "需要材料")
	resourceRequest.Set("status", "open")
	publicProjectTestSave(t, app, resourceRequest)

	router, err := apis.NewRouter(app)
	if err != nil {
		t.Fatal(err)
	}
	serve := &core.ServeEvent{App: app, Router: router}
	bindProjectWorkspaceRoutes(serve)
	bindMyProjectRoutes(serve)
	bindPublicProjectRoutes(serve)
	bindProjectInvitationRoutes(serve)
	bindDifficultyVotingRoutes(serve)
	bindTaskCommentRoutes(serve)
	mux, err := router.BuildMux()
	if err != nil {
		t.Fatal(err)
	}
	managerToken, err := manager.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}
	ownerToken, err := owner.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}
	applicantToken, err := applicant.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}
	call := func(method, path, token, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, req)
		return res
	}
	base := "/api/hpahub/projects/" + project.Id
	if response := call(http.MethodPost, base+"/terminate", managerToken, "{}"); response.Code != http.StatusOK {
		t.Fatalf("manager termination: %d %s", response.Code, response.Body.String())
	}
	updatedProject, err := app.FindRecordById("projects", project.Id)
	if err != nil {
		t.Fatal(err)
	}
	if updatedProject.GetString("execution_status") != "terminated" || updatedProject.GetDateTime("planned_start_date").Time().Format("2006-01-02") != "2026-12-10" || updatedProject.GetString("schedule_note") != "保留项目日期" {
		t.Fatalf("project status or schedule changed: %v", updatedProject)
	}
	for _, task := range []*core.Record{activeTask, deletedTask} {
		updated, err := app.FindRecordById("project_tasks", task.Id)
		if err != nil {
			t.Fatal(err)
		}
		if updated.GetDateTime("planned_start").Time().Format("2006-01-02") != "2026-12-01" || updated.GetDateTime("planned_end").Time().Format("2006-01-02") != "2026-12-08" {
			t.Fatalf("task dates changed: %v", updated)
		}
	}
	var dependencyCount int
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM project_task_dependencies WHERE task_id IN (SELECT id FROM project_tasks WHERE project_id = {:project}) OR predecessor_id IN (SELECT id FROM project_tasks WHERE project_id = {:project})`).Bind(dbx.Params{"project": project.Id}).Row(&dependencyCount); err != nil || dependencyCount != 0 {
		t.Fatalf("terminated project dependencies remain: count=%d err=%v", dependencyCount, err)
	}
	if response := call(http.MethodGet, base, "", ""); response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"status":"terminated"`) || !strings.Contains(response.Body.String(), `"canApply":false`) {
		t.Fatalf("terminated project detail is unreadable or actionable: %d %s", response.Code, response.Body.String())
	}
	if response := call(http.MethodGet, base+"/tasks", managerToken, ""); response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"canWrite":false`) {
		t.Fatalf("terminated tasks are unreadable or writable: %d %s", response.Code, response.Body.String())
	}
	if response := call(http.MethodPost, base+"/apply", applicantToken, `{"message":"加入"}`); response.Code != http.StatusForbidden {
		t.Fatalf("terminated project accepted application: %d %s", response.Code, response.Body.String())
	}
	if response := call(http.MethodPatch, "/api/hpahub/me/project-invitations/"+invitation.Id, applicantToken, `{"status":"accepted"}`); response.Code != http.StatusBadRequest {
		t.Fatalf("terminated project accepted pending invitation: %d %s", response.Code, response.Body.String())
	}
	if response := call(http.MethodPost, base+"/invitations", managerToken, `{"userId":"`+applicant.Id+`","permission":"read"}`); response.Code != http.StatusForbidden {
		t.Fatalf("terminated project accepted invitation: %d %s", response.Code, response.Body.String())
	}
	if response := call(http.MethodPost, base+"/tasks", managerToken, `{"title":"不可写","description":"","status":"open"}`); response.Code != http.StatusForbidden {
		t.Fatalf("terminated project accepted task: %d %s", response.Code, response.Body.String())
	}
	if response := call(http.MethodPatch, base+"/tasks/"+activeTask.Id, managerToken, `{"title":"不可写","description":"","status":"completed","revision":1}`); response.Code != http.StatusForbidden {
		t.Fatalf("terminated project accepted task edit: %d %s", response.Code, response.Body.String())
	}
	if response := call(http.MethodPost, base+"/tasks/"+deletedTask.Id+"/restore", managerToken, "{}"); response.Code != http.StatusForbidden {
		t.Fatalf("terminated project restored task: %d %s", response.Code, response.Body.String())
	}
	if response := call(http.MethodPost, base+"/tasks/"+activeTask.Id+"/comments", managerToken, ""); response.Code != http.StatusForbidden {
		t.Fatalf("terminated project accepted task comment: %d %s", response.Code, response.Body.String())
	}
	if response := call(http.MethodPost, base+"/requests/"+resourceRequest.Id+"/comments", managerToken, `{"body":"不可写"}`); response.Code != http.StatusForbidden {
		t.Fatalf("terminated project accepted resource comment: %d %s", response.Code, response.Body.String())
	}
	if response := call(http.MethodPatch, base+"/managers/"+applicant.Id, managerToken, `{"manager":true}`); response.Code != http.StatusForbidden {
		t.Fatalf("terminated project changed manager: %d %s", response.Code, response.Body.String())
	}
	if response := call(http.MethodPatch, "/api/hpahub/me/projects/"+project.Id, ownerToken, `{"title":"不可写"}`); response.Code != http.StatusForbidden {
		t.Fatalf("terminated project metadata write: %d %s", response.Code, response.Body.String())
	}
}
