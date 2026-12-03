package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
	"github.com/pocketbase/pocketbase/tools/filesystem"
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
	projectFields, err := app.FindCollectionByNameOrId("projects")
	if err != nil {
		t.Fatal(err)
	}
	if projectFields.Fields.GetByName("board_status_order") == nil {
		t.Fatal("board status order migration is missing")
	}
	var imageBytes bytes.Buffer
	if err := png.Encode(&imageBytes, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	cover, err := filesystem.NewFileFromBytes(imageBytes.Bytes(), "cover.png")
	if err != nil {
		t.Fatal(err)
	}
	project.Set("cover", cover)
	if err := app.Save(project); err != nil {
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
	bindTaskChecklistRoutes(&core.ServeEvent{App: app, Router: router})
	bindTaskCommentRoutes(&core.ServeEvent{App: app, Router: router})
	bindProjectCollaborationRoutes(&core.ServeEvent{App: app, Router: router})
	bindPublicProjectRoutes(&core.ServeEvent{App: app, Router: router})
	bindPublicRoutes(&core.ServeEvent{App: app, Router: router})
	bindHomeRoutes(&core.ServeEvent{App: app, Router: router})
	bindAdminConsoleRoutes(&core.ServeEvent{App: app, Router: router})
	mux, err := router.BuildMux()
	if err != nil {
		t.Fatal(err)
	}
	path := "/api/hpahub/projects/" + project.Id + "/tasks"
	participantsPath := "/api/hpahub/projects/" + project.Id + "/participants"
	publicParticipantsPath := "/api/hpahub/projects/" + project.Id + "/public-participants"
	projectHomePath := "/api/hpahub/projects/" + project.Id + "/home"
	boardOrderPath := "/api/hpahub/projects/" + project.Id + "/board-columns/order"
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
	location, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	baseStart := time.Now().In(location).AddDate(0, 0, -2)
	baseEnd := baseStart.AddDate(0, 0, 9)
	body := fmt.Sprintf(`{"title":"Task","description":"Private details","status":"open","start":%q,"end":%q}`, baseStart.Format("2006-01-02"), baseEnd.Format("2006-01-02"))
	if res := call("POST", path, "", body); res.Code != http.StatusForbidden {
		t.Fatalf("anonymous write: %d", res.Code)
	}
	if res := call("POST", boardOrderPath, "", `{"order":["cancelled","completed","submitted","in_progress","open"]}`); res.Code != http.StatusForbidden {
		t.Fatalf("anonymous board order: %d", res.Code)
	}
	boardOrder := `{"order":["cancelled","completed","submitted","in_progress","open"]}`
	if res := call("POST", boardOrderPath, token, boardOrder); res.Code != http.StatusOK {
		t.Fatalf("save board order: %d %s", res.Code, res.Body.String())
	}
	updatedProject, err := app.FindRecordById("projects", project.Id)
	if err != nil || strings.Join(updatedProject.GetStringSlice("board_status_order"), ",") != "cancelled,completed,submitted,in_progress,open" {
		t.Fatalf("board status order was not persisted: %v %#v", err, updatedProject.Get("board_status_order"))
	}
	if res := call("POST", boardOrderPath, token, `{"order":["open","open","submitted","completed","cancelled"]}`); res.Code != http.StatusBadRequest {
		t.Fatalf("duplicate board status accepted: %d %s", res.Code, res.Body.String())
	}
	if res := call("GET", participantsPath, token, ""); res.Code != http.StatusOK || !strings.Contains(res.Body.String(), owner.Id) {
		t.Fatalf("project owner missing from assignees: %d %s", res.Code, res.Body.String())
	}
	if res := call("GET", publicParticipantsPath, "", ""); res.Code != http.StatusOK || !strings.Contains(res.Body.String(), owner.Id) || strings.Contains(res.Body.String(), "duties") {
		t.Fatalf("public participant page should expose only avatar cards: %d %s", res.Code, res.Body.String())
	}
	if res := call("GET", projectHomePath, "", ""); res.Code != http.StatusOK || strings.Contains(res.Body.String(), "description") || strings.Contains(res.Body.String(), "members") {
		t.Fatalf("project home should return its compact view: %d %s", res.Code, res.Body.String())
	}
	project, err = app.FindRecordById("projects", project.Id)
	if err != nil {
		t.Fatal(err)
	}
	project.Set("is_private", true)
	if err := app.Save(project); err != nil {
		t.Fatal(err)
	}
	if res := call("GET", publicParticipantsPath, "", ""); res.Code != http.StatusNotFound {
		t.Fatalf("private project participants visible anonymously: %d %s", res.Code, res.Body.String())
	}
	if res := call("GET", projectHomePath, "", ""); res.Code != http.StatusNotFound {
		t.Fatalf("private project home visible anonymously: %d %s", res.Code, res.Body.String())
	}
	project.Set("is_private", false)
	if err := app.Save(project); err != nil {
		t.Fatal(err)
	}
	if res := call("POST", path, token, `{"title":"Task","status":"open","start":"2026-12-10","end":"2026-12-01"}`); res.Code != http.StatusBadRequest {
		t.Fatalf("invalid dates: %d", res.Code)
	}
	var id, firstID string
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
		if i == 0 {
			firstID = id
		}
	}
	if res := call("POST", path+"/"+id+"/position", token, fmt.Sprintf(`{"view":"board","targetId":%q,"placement":"before","status":"open"}`, firstID)); res.Code != http.StatusOK {
		t.Fatalf("reorder board task: %d %s", res.Code, res.Body.String())
	}
	var firstPage struct {
		BoardStatusOrder []string `json:"boardStatusOrder"`
		Items            []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	boardPage := call("GET", path+"?view=board", token, "")
	if boardPage.Code != http.StatusOK {
		t.Fatalf("load board order: %d %s", boardPage.Code, boardPage.Body.String())
	}
	if err := json.Unmarshal(boardPage.Body.Bytes(), &firstPage); err != nil {
		t.Fatal(err)
	}
	if len(firstPage.Items) < 2 || firstPage.Items[0].ID != id || firstPage.Items[1].ID != firstID || strings.Join(firstPage.BoardStatusOrder, ",") != "cancelled,completed,submitted,in_progress,open" {
		t.Fatalf("board order not updated: first=%+v statuses=%v", firstPage.Items[:min(2, len(firstPage.Items))], firstPage.BoardStatusOrder)
	}
	if res := call("POST", path+"/"+firstID+"/position", token, fmt.Sprintf(`{"view":"gantt","targetId":%q,"placement":"after"}`, id)); res.Code != http.StatusOK {
		t.Fatalf("reorder gantt row: %d %s", res.Code, res.Body.String())
	}
	dependency := path + "/" + id + "/predecessors/" + firstID
	checklist := path + "/" + id + "/checklist"
	taskResponse := call("GET", path+"/"+id, token, "")
	var taskRevision struct {
		Revision int `json:"revision"`
	}
	if err := json.Unmarshal(taskResponse.Body.Bytes(), &taskRevision); err != nil {
		t.Fatal(err)
	}
	assignTask := fmt.Sprintf(`{"title":"Task 20","description":"Private details","status":"open","start":"2026-12-01","end":"2026-12-10","revision":%d,"assignees":[%q],"borderColor":"blue"}`, taskRevision.Revision, owner.Id)
	assignResult := call("PATCH", path+"/"+id, token, assignTask)
	if assignResult.Code != http.StatusOK || !strings.Contains(assignResult.Body.String(), `"borderColor":"blue"`) || !strings.Contains(assignResult.Body.String(), owner.Id) {
		t.Fatalf("assign task: %d %s", assignResult.Code, assignResult.Body.String())
	}
	if res := call("PATCH", path+"/"+id, token, strings.Replace(assignTask, `"borderColor":"blue"`, `"borderColor":"unlisted"`, 1)); res.Code != http.StatusBadRequest {
		t.Fatalf("invalid border color: %d %s", res.Code, res.Body.String())
	}
	commentsPath := path + "/" + id + "/comments"
	var upload bytes.Buffer
	form := multipart.NewWriter(&upload)
	if err := form.WriteField("body", "Progress update"); err != nil {
		t.Fatal(err)
	}
	part, err := form.CreateFormFile("images", "progress.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(imageBytes.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest("POST", commentsPath, &upload)
	request.Header.Set("Content-Type", form.FormDataContentType())
	request.Header.Set("Authorization", "Bearer "+token)
	commentResponse := httptest.NewRecorder()
	mux.ServeHTTP(commentResponse, request)
	if commentResponse.Code != http.StatusOK {
		t.Fatalf("task comment: %d %s", commentResponse.Code, commentResponse.Body.String())
	}
	var comment struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(commentResponse.Body.Bytes(), &comment); err != nil {
		t.Fatal(err)
	}
	stored, err := app.FindRecordById("project_task_comments", comment.ID)
	if err != nil {
		t.Fatal(err)
	}
	images := stored.GetStringSlice("images")
	if len(images) != 1 {
		t.Fatalf("comment images: %v", images)
	}
	imageURL := commentsPath + "/" + comment.ID + "/images/" + images[0]
	if res := call("GET", imageURL, "", ""); res.Code != http.StatusForbidden {
		t.Fatalf("public comment image: %d", res.Code)
	}
	if res := call("GET", imageURL, token, ""); res.Code != http.StatusOK {
		t.Fatalf("participant comment image: %d", res.Code)
	}
	uploadComment := func(auth string, count int, data []byte) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		writer := multipart.NewWriter(&buf)
		if err := writer.WriteField("body", "Progress"); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < count; i++ {
			part, err := writer.CreateFormFile("images", fmt.Sprintf("image%d.png", i))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := part.Write(data); err != nil {
				t.Fatal(err)
			}
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("POST", commentsPath, &buf)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		if auth != "" {
			req.Header.Set("Authorization", "Bearer "+auth)
		}
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, req)
		return res
	}
	if res := uploadComment(token, 5, imageBytes.Bytes()); res.Code != http.StatusBadRequest {
		t.Fatalf("five images: %d", res.Code)
	}
	if res := uploadComment(token, 1, []byte("not an image")); res.Code != http.StatusBadRequest {
		t.Fatalf("invalid image: %d %s", res.Code, res.Body.String())
	}
	if res := uploadComment("", 1, imageBytes.Bytes()); res.Code != http.StatusForbidden {
		t.Fatalf("anonymous comment: %d", res.Code)
	}
	if res := uploadComment(token, 4, imageBytes.Bytes()); res.Code != http.StatusOK {
		t.Fatalf("four images: %d %s", res.Code, res.Body.String())
	}
	for i := 0; i < 19; i++ {
		if res := uploadComment(token, 0, nil); res.Code != http.StatusOK {
			t.Fatalf("text comment: %d %s", res.Code, res.Body.String())
		}
	}
	if res := call("GET", commentsPath+"?offset=20", token, ""); res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"nextOffset":21`) {
		t.Fatalf("comments second page: %d %s", res.Code, res.Body.String())
	}
	commentCountFound := false
	for _, offset := range []int{0, 20} {
		res := call("GET", fmt.Sprintf("%s?offset=%d", path, offset), "", "")
		var page struct {
			Items []struct {
				ID           string `json:"id"`
				CommentCount int    `json:"commentCount"`
			} `json:"items"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &page); err != nil {
			t.Fatal(err)
		}
		for _, item := range page.Items {
			if item.ID == id {
				commentCountFound = item.CommentCount == 21
			}
		}
	}
	if !commentCountFound {
		t.Fatal("comment count not present on the commented task")
	}
	if res := call("GET", checklist, "", ""); res.Code != http.StatusForbidden {
		t.Fatalf("anonymous checklist: %d", res.Code)
	}
	checklistResponse := call("POST", checklist, token, `{"title":"Prototype","done":false}`)
	if res := checklistResponse; res.Code != http.StatusOK {
		t.Fatalf("add checklist item: %d %s", res.Code, res.Body.String())
	}
	var checklistItem struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(checklistResponse.Body.Bytes(), &checklistItem); err != nil {
		t.Fatal(err)
	}
	if res := call("PATCH", checklist+"/"+checklistItem.ID, token, `{"title":"Prototype","done":true}`); res.Code != http.StatusOK {
		t.Fatalf("check item: %d %s", res.Code, res.Body.String())
	}
	checklistCountFound := false
	for _, offset := range []int{0, 20} {
		res := call("GET", fmt.Sprintf("%s?offset=%d", path, offset), "", "")
		var page struct {
			Items []struct {
				ID             string `json:"id"`
				ChecklistTotal int    `json:"checklistTotal"`
			} `json:"items"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &page); err != nil {
			t.Fatal(err)
		}
		for _, item := range page.Items {
			if item.ID == id {
				checklistCountFound = item.ChecklistTotal == 1
			}
		}
	}
	if !checklistCountFound {
		t.Fatal("checklist count not present on task card")
	}
	if res := call("POST", dependency, "", ""); res.Code != http.StatusForbidden {
		t.Fatalf("anonymous dependency: %d", res.Code)
	}
	if res := call("POST", dependency, token, ""); res.Code != http.StatusOK {
		t.Fatalf("add dependency: %d %s", res.Code, res.Body.String())
	}
	type taskSchedule struct {
		Start    string `json:"start"`
		End      string `json:"end"`
		Revision int    `json:"revision"`
	}
	decodeSchedule := func(taskID string) taskSchedule {
		t.Helper()
		response := call("GET", path+"/"+taskID, token, "")
		var schedule taskSchedule
		if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &schedule) != nil {
			t.Fatalf("load schedule: %d %s", response.Code, response.Body.String())
		}
		return schedule
	}
	successorStart := baseEnd.AddDate(0, 0, 12)
	successorEnd := successorStart.AddDate(0, 0, 2)
	var successorID string
	if res := call("POST", path, token, fmt.Sprintf(`{"title":"Schedule successor","status":"open","start":%q,"end":%q}`, successorStart.Format("2006-01-02"), successorEnd.Format("2006-01-02"))); res.Code != http.StatusOK {
		t.Fatalf("create schedule successor: %d %s", res.Code, res.Body.String())
	} else {
		var successor struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &successor); err != nil || successor.ID == "" {
			t.Fatalf("successor id missing: %v %s", err, res.Body.String())
		}
		successorID = successor.ID
		if res := call("POST", path+"/"+successorID+"/predecessors/"+id, token, ""); res.Code != http.StatusOK {
			t.Fatalf("link schedule successor: %d %s", res.Code, res.Body.String())
		}
		targetSchedule := decodeSchedule(id)
		lockedStart, _ := time.Parse("2006-01-02", targetSchedule.Start)
		if res := call("PATCH", path+"/"+id+"/schedule", token, fmt.Sprintf(`{"start":%q,"end":%q,"revision":%d}`, lockedStart.AddDate(0, 0, 1).Format("2006-01-02"), targetSchedule.End, targetSchedule.Revision)); res.Code != http.StatusBadRequest {
			t.Fatalf("schedule changed dependency-controlled start: %d %s", res.Code, res.Body.String())
		}
		oldEnd, _ := time.Parse("2006-01-02", targetSchedule.End)
		resizedEnd := oldEnd.AddDate(0, 0, 6)
		if res := call("PATCH", path+"/"+id+"/schedule", token, fmt.Sprintf(`{"start":%q,"end":%q,"revision":%d}`, targetSchedule.Start, resizedEnd.Format("2006-01-02"), targetSchedule.Revision)); res.Code != http.StatusOK {
			t.Fatalf("resize task end: %d %s", res.Code, res.Body.String())
		}
		if schedule := decodeSchedule(id); schedule.Start != targetSchedule.Start || schedule.End != resizedEnd.Format("2006-01-02") {
			t.Fatalf("unexpected resized task dates: %+v", schedule)
		}
		if schedule := decodeSchedule(successorID); schedule.Start != resizedEnd.Format("2006-01-02") || schedule.End != resizedEnd.AddDate(0, 0, 2).Format("2006-01-02") {
			t.Fatalf("successor did not follow resized task: %+v", schedule)
		}
	}
	if err := rollOverdueProjectSchedules(app, "2090-01-10"); err != nil {
		t.Fatal(err)
	}
	if schedule := decodeSchedule(id); schedule.Start != "2090-01-10" || schedule.End != "2090-01-25" {
		t.Fatalf("overdue rollover: %+v", schedule)
	}
	if schedule := decodeSchedule(successorID); schedule.Start != "2090-01-25" || schedule.End != "2090-01-27" {
		t.Fatalf("overdue successor rollover: %+v", schedule)
	}
	predecessorSchedule := decodeSchedule(firstID)
	if res := call("PATCH", path+"/"+firstID+"/schedule", token, fmt.Sprintf(`{"start":"2090-01-20","end":"2090-01-30","revision":%d}`, predecessorSchedule.Revision)); res.Code != http.StatusOK {
		t.Fatalf("move task without predecessors: %d %s", res.Code, res.Body.String())
	}
	if schedule := decodeSchedule(id); schedule.Start != "2090-01-30" || schedule.End != "2090-02-14" {
		t.Fatalf("dependent task did not follow moved predecessor: %+v", schedule)
	}
	if res := call("POST", path+"/"+id+"/position", token, `{"view":"board","placement":"end","status":"completed"}`); res.Code != http.StatusOK {
		t.Fatalf("complete task from board: %d %s", res.Code, res.Body.String())
	}
	completedTask, err := app.FindRecordById("project_tasks", id)
	if err != nil || completedTask.GetDateTime("completed_at").Time().Format("2006-01-02") != time.Now().In(location).Format("2006-01-02") {
		t.Fatalf("board completion should store today's date: %v %v", err, completedTask)
	}
	if schedule := decodeSchedule(successorID); schedule.Start != time.Now().In(location).Format("2006-01-02") {
		t.Fatalf("successor should follow actual completion: %+v", schedule)
	}
	if res := call("POST", path+"/"+id+"/position", token, `{"view":"board","placement":"end","status":"open"}`); res.Code != http.StatusOK {
		t.Fatalf("reopen task from board: %d %s", res.Code, res.Body.String())
	}
	completedTask, err = app.FindRecordById("project_tasks", id)
	if err != nil || !completedTask.GetDateTime("completed_at").Time().IsZero() {
		t.Fatalf("reopened task retained completion date: %v %v", err, completedTask)
	}
	if schedule := decodeSchedule(successorID); schedule.Start != decodeSchedule(id).End {
		t.Fatalf("reopened task should reschedule successor: %+v", schedule)
	}
	current, err := app.FindRecordById("project_tasks", id)
	if err != nil {
		t.Fatal(err)
	}
	if res := call("PATCH", path+"/"+id, token, fmt.Sprintf(`{"title":"Task","status":"open","start":"2090-01-11","end":"2090-01-20","revision":%d}`, current.GetInt("revision"))); res.Code != http.StatusBadRequest {
		t.Fatalf("dependent start changed: %d %s", res.Code, res.Body.String())
	}
	if res := call("POST", path+"/"+firstID+"/predecessors/"+id, token, ""); res.Code != http.StatusBadRequest {
		t.Fatalf("cyclic dependency: %d %s", res.Code, res.Body.String())
	}
	if res := call("GET", path+"/"+id+"/predecessors", token, ""); res.Code != http.StatusOK || !strings.Contains(res.Body.String(), firstID) {
		t.Fatalf("list dependencies: %d %s", res.Code, res.Body.String())
	}
	if res := call("DELETE", dependency, token, ""); res.Code != http.StatusOK {
		t.Fatalf("delete dependency: %d %s", res.Code, res.Body.String())
	}
	concurrent := make(chan int, 2)
	go func() { concurrent <- call("POST", dependency, token, "").Code }()
	go func() { concurrent <- call("POST", path+"/"+firstID+"/predecessors/"+id, token, "").Code }()
	a, b := <-concurrent, <-concurrent
	if (a == http.StatusOK) == (b == http.StatusOK) {
		t.Fatalf("concurrent cycle: %d %d", a, b)
	}
	call("DELETE", dependency, token, "")
	call("DELETE", path+"/"+firstID+"/predecessors/"+id, token, "")
	if res := call("POST", dependency, token, ""); res.Code != http.StatusOK {
		t.Fatalf("relink: %d %s", res.Code, res.Body.String())
	}
	before := call("GET", path+"/"+id, token, "").Body.String()
	if res := call("DELETE", path+"/"+firstID, "", ""); res.Code != http.StatusForbidden {
		t.Fatalf("anonymous delete: %d", res.Code)
	}
	if res := call("DELETE", path+"/"+firstID, token, ""); res.Code != http.StatusOK {
		t.Fatalf("delete task: %d %s", res.Code, res.Body.String())
	}
	if res := call("GET", path+"/"+firstID, token, ""); res.Code != http.StatusNotFound {
		t.Fatalf("deleted detail: %d", res.Code)
	}
	var beforeTask, afterTask struct {
		Start string `json:"start"`
		End   string `json:"end"`
	}
	if err := json.Unmarshal([]byte(before), &beforeTask); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(call("GET", path+"/"+id, token, "").Body.Bytes(), &afterTask); err != nil {
		t.Fatal(err)
	}
	if beforeTask != afterTask {
		t.Fatalf("successor dates changed: %+v %+v", beforeTask, afterTask)
	}
	if res := call("GET", "/api/hpahub/projects/"+project.Id+"/deleted-tasks", token, ""); res.Code != http.StatusOK || !strings.Contains(res.Body.String(), firstID) {
		t.Fatalf("recycle list: %d %s", res.Code, res.Body.String())
	}
	if res := call("POST", path+"/"+firstID+"/restore", token, ""); res.Code != http.StatusOK {
		t.Fatalf("restore task: %d %s", res.Code, res.Body.String())
	}
	if res := call("GET", path+"/"+id+"/predecessors", token, ""); strings.Contains(res.Body.String(), firstID) {
		t.Fatalf("dependency restored: %s", res.Body.String())
	}
	if res := call("GET", path, "", ""); strings.Contains(res.Body.String(), "Private details") {
		t.Fatalf("public list exposed description: %s", res.Body.String())
	}
	if res := call("GET", path+"/"+id, "", ""); res.Code != http.StatusForbidden {
		t.Fatalf("anonymous detail: %d", res.Code)
	}
	if res := call("GET", path+"/"+id, token, ""); res.Code != http.StatusOK || !strings.Contains(res.Body.String(), "Private details") {
		t.Fatalf("owner detail: %d %s", res.Code, res.Body.String())
	}
	current, err = app.FindRecordById("project_tasks", id)
	if err != nil {
		t.Fatal(err)
	}
	editBody := fmt.Sprintf(`{"title":"Concurrent","description":"Private details","status":"open","start":"2026-12-01","end":"2026-12-10","revision":%d}`, current.GetInt("revision"))
	go func() { concurrent <- call("PATCH", path+"/"+id, token, editBody).Code }()
	go func() { concurrent <- call("PATCH", path+"/"+id, token, editBody).Code }()
	a, b = <-concurrent, <-concurrent
	if (a == http.StatusOK) == (b == http.StatusOK) {
		t.Fatalf("concurrent edits: %d %d", a, b)
	}
	current, err = app.FindRecordById("project_tasks", id)
	if err != nil {
		t.Fatal(err)
	}
	if res := call("PATCH", path+"/"+id, token, `{"title":"Stale","status":"open","revision":-1}`); res.Code != http.StatusConflict {
		t.Fatalf("stale update: %d", res.Code)
	}
	res := call("PATCH", path+"/"+id, token, fmt.Sprintf(`{"title":"Updated","status":"completed","start":"2026-12-01","end":"2026-12-11","revision":%d}`, current.GetInt("revision")))
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"completed"`) {
		t.Fatalf("update: %d %s", res.Code, res.Body.String())
	}
	res = call("GET", path+"?offset=20", "", "")
	var page struct {
		Items   []map[string]any `json:"items"`
		HasMore bool             `json:"hasMore"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &page); err != nil || len(page.Items) != 2 || page.HasMore {
		t.Fatalf("second page: %s %v", res.Body.String(), err)
	}
	expired, err := app.FindRecordById("project_tasks", firstID)
	if err != nil {
		t.Fatal(err)
	}
	baseTime := time.Now().UTC().Truncate(time.Second)
	expired.Set("deleted_at", baseTime.Add(-14*24*time.Hour+time.Second))
	if err := app.Save(expired); err != nil {
		t.Fatal(err)
	}
	if err := purgeExpiredTasks(app, baseTime); err != nil {
		t.Fatal(err)
	}
	if _, err := app.FindRecordById("project_tasks", firstID); err != nil {
		t.Fatalf("purged too early: %v", err)
	}
	expired.Set("deleted_at", baseTime.Add(-14*24*time.Hour))
	if err := app.Save(expired); err != nil {
		t.Fatal(err)
	}
	if res := call("POST", path+"/"+firstID+"/restore", token, ""); res.Code != http.StatusNotFound {
		t.Fatalf("expired restore: %d", res.Code)
	}
	if err := purgeExpiredTasks(app, baseTime); err != nil {
		t.Fatal(err)
	}
	if _, err := app.FindRecordById("project_tasks", firstID); err == nil {
		t.Fatal("expired task retained")
	}
	ballots, err := app.FindCollectionByNameOrId("task_xp_ballots")
	if err != nil {
		t.Fatal(err)
	}
	ballot := core.NewRecord(ballots)
	ballot.Set("task_id", id)
	ballot.Set("round_number", 1)
	ballot.Set("opened_by", owner.Id)
	ballot.Set("status", "open")
	ballot.Set("rules_snapshot", map[string]any{"rule": "test"})
	ballot.Set("opens_at", baseTime)
	ballot.Set("closes_at", baseTime.Add(time.Hour))
	if err := app.Save(ballot); err != nil {
		t.Fatal(err)
	}
	retained, err := app.FindRecordById("project_tasks", id)
	if err != nil {
		t.Fatal(err)
	}
	retained.Set("deleted_at", baseTime.Add(-14*24*time.Hour))
	if err := app.Save(retained); err != nil {
		t.Fatal(err)
	}
	if err := purgeExpiredTasks(app, baseTime); err != nil {
		t.Fatal(err)
	}
	if _, err := app.FindRecordById("project_tasks", id); err != nil {
		t.Fatalf("task with ballot lost: %v", err)
	}
	if _, err := app.FindRecordById("task_xp_ballots", ballot.Id); err != nil {
		t.Fatalf("ballot lost: %v", err)
	}
	retained.Set("deleted_at", "")
	if err := app.Save(retained); err != nil {
		t.Fatal(err)
	}
	if res := call("POST", path, token, `{"title":"Duration","status":"open","start":"2026-12-01","duration":3}`); res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"end":"2026-12-03"`) {
		t.Fatalf("start and duration: %d %s", res.Code, res.Body.String())
	}
	if res := call("POST", path, token, `{"title":"Duration","status":"open","end":"2026-12-03","duration":3}`); res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"start":"2026-12-01"`) {
		t.Fatalf("end and duration: %d %s", res.Code, res.Body.String())
	}
	if res := call("POST", path, token, `{"title":"Duration","status":"open","start":"2026-12-01","end":"2026-12-04","duration":3}`); res.Code != http.StatusBadRequest {
		t.Fatalf("inconsistent duration: %d", res.Code)
	}
	for _, body := range []string{`{"title":"Duration","status":"open","start":"2026-12-01","duration":0}`, `{"title":"Duration","status":"open","duration":2}`, `{"title":"Duration","status":"open","start":"9999-12-31","duration":2}`} {
		if res := call("POST", path, token, body); res.Code != http.StatusBadRequest {
			t.Fatalf("invalid duration %s: %d %s", body, res.Code, res.Body.String())
		}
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
	requestID := page.Items[0]["id"].(string)
	comments := requests + "/" + requestID + "/comments"
	if res := call("POST", comments, "", `{"body":"Anonymous"}`); res.Code != http.StatusForbidden {
		t.Fatalf("anonymous comment: %d", res.Code)
	}
	if res := call("POST", comments, token, `{"body":"Progress"}`); res.Code != http.StatusOK {
		t.Fatalf("post comment: %d %s", res.Code, res.Body.String())
	}
	if res := call("GET", comments, "", ""); res.Code != http.StatusOK || !strings.Contains(res.Body.String(), "Progress") {
		t.Fatalf("read comments: %d %s", res.Code, res.Body.String())
	}
	if res := call("PATCH", requests+"/"+requestID, token, `{"status":"closed"}`); res.Code != http.StatusBadRequest {
		t.Fatalf("close without reason: %d", res.Code)
	}
	if res := call("PATCH", requests+"/"+requestID, token, `{"status":"closed","reason":"resolved"}`); res.Code != http.StatusOK {
		t.Fatalf("close request: %d %s", res.Code, res.Body.String())
	}
	if res := call("GET", requests+"?offset=20", "", ""); !strings.Contains(res.Body.String(), `"closeReason":"resolved"`) || strings.Contains(res.Body.String(), `"closedAt":""`) {
		t.Fatalf("closure details: %s", res.Body.String())
	}
	if res := call("PATCH", requests+"/"+requestID, token, `{"status":"open"}`); res.Code != http.StatusOK {
		t.Fatalf("reopen request: %d %s", res.Code, res.Body.String())
	}
	guest := core.NewRecord(users)
	guest.SetEmail("task-collaborator@example.com")
	guest.SetRandomPassword()
	guest.Set("role", "member")
	if err := saveNewIdentifiedRecord(app, guest); err != nil {
		t.Fatal(err)
	}
	guestToken, err := guest.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}
	if res := call("GET", path+"/"+id, guestToken, ""); res.Code != http.StatusForbidden {
		t.Fatalf("nonparticipant detail: %d", res.Code)
	}
	members, err := app.FindCollectionByNameOrId("project_members")
	if err != nil {
		t.Fatal(err)
	}
	readonly := core.NewRecord(members)
	readonly.Set("project_id", project.Id)
	readonly.Set("user_id", guest.Id)
	readonly.Set("status", "active")
	readonly.Set("joined_at", "2026-12-01 00:00:00.000Z")
	if err := app.Save(readonly); err != nil {
		t.Fatal(err)
	}
	if res := call("GET", path+"/"+id, guestToken, ""); res.Code != http.StatusOK {
		t.Fatalf("readonly participant detail: %d %s", res.Code, res.Body.String())
	}
	if res := call("PATCH", path+"/"+id, guestToken, body); res.Code != http.StatusForbidden {
		t.Fatalf("readonly participant write: %d", res.Code)
	}
	visitor := core.NewRecord(users)
	visitor.SetEmail("task-visitor@example.com")
	visitor.SetRandomPassword()
	visitor.Set("role", "visitor")
	if err := saveNewIdentifiedRecord(app, visitor); err != nil {
		t.Fatal(err)
	}
	visitorToken, err := visitor.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}
	if res := call("POST", comments, visitorToken, `{"body":"Visitor"}`); res.Code != http.StatusForbidden {
		t.Fatalf("visitor comment: %d", res.Code)
	}
	if res := call("POST", comments, guestToken, `{"body":"Participant"}`); res.Code != http.StatusOK {
		t.Fatalf("participant comment: %d %s", res.Code, res.Body.String())
	}
	outsider := core.NewRecord(users)
	outsider.SetEmail("request-outsider@example.com")
	outsider.SetRandomPassword()
	outsider.Set("role", "member")
	if err := saveNewIdentifiedRecord(app, outsider); err != nil {
		t.Fatal(err)
	}
	outsiderToken, err := outsider.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 19; i++ {
		if res := call("POST", comments, outsiderToken, `{"body":"External"}`); res.Code != http.StatusOK {
			t.Fatalf("external comment: %d %s", res.Code, res.Body.String())
		}
	}
	if res := call("GET", comments+"?offset=20", "", ""); res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"nextOffset":21`) {
		t.Fatalf("comment second page: %d %s", res.Code, res.Body.String())
	}
	projectPath := "/api/hpahub/projects/" + project.Id
	if res := call("PATCH", projectPath+"/privacy", guestToken, `{"private":true}`); res.Code != http.StatusForbidden {
		t.Fatalf("nonowner privacy: %d", res.Code)
	}
	if res := call("PATCH", projectPath+"/privacy", token, `{"private":true}`); res.Code != http.StatusOK {
		t.Fatalf("set private: %d %s", res.Code, res.Body.String())
	}
	if res := call("POST", comments, outsiderToken, `{"body":"Private"}`); res.Code != http.StatusNotFound {
		t.Fatalf("private project outsider comment: %d", res.Code)
	}
	if res := call("GET", projectPath+"/cover", token, ""); res.Code != http.StatusOK {
		t.Fatalf("owner private cover: %d", res.Code)
	}
	for _, url := range []string{projectPath, path, requests, projectPath + "/versions", projectPath + "/cover"} {
		if res := call("GET", url, "", ""); res.Code != http.StatusNotFound {
			t.Fatalf("private endpoint %s: %d", url, res.Code)
		}
	}
	if res := call("GET", "/api/hpahub/projects", "", ""); res.Code != http.StatusOK || strings.Contains(res.Body.String(), project.Id) {
		t.Fatalf("private list leak: %d %s", res.Code, res.Body.String())
	}
	if res := call("GET", "/api/hpahub/home", "", ""); res.Code != http.StatusOK || strings.Contains(res.Body.String(), project.Id) {
		t.Fatalf("private home leak: %d %s", res.Code, res.Body.String())
	}
	admin := core.NewRecord(users)
	admin.SetEmail("task-admin@example.com")
	admin.SetRandomPassword()
	admin.Set("role", "admin")
	if err := saveNewIdentifiedRecord(app, admin); err != nil {
		t.Fatal(err)
	}
	adminToken, err := admin.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}
	if res := call("GET", "/api/hpahub/manage/applications", adminToken, ""); res.Code != http.StatusOK || strings.Contains(res.Body.String(), project.Id) {
		t.Fatalf("private admin applications: %d %s", res.Code, res.Body.String())
	}
	if res := call("GET", "/api/hpahub/manage/departure-requests", adminToken, ""); res.Code != http.StatusOK || strings.Contains(res.Body.String(), project.Id) {
		t.Fatalf("private admin departures: %d %s", res.Code, res.Body.String())
	}
	for i := 0; i < 21; i++ {
		member := core.NewRecord(users)
		member.SetEmail(fmt.Sprintf("picker-%02d@example.com", i))
		member.SetRandomPassword()
		member.Set("role", "member")
		if err := saveNewIdentifiedRecord(app, member); err != nil {
			t.Fatal(err)
		}
	}
	res = call("GET", "/api/hpahub/me/profile-visibility/members?offset=20", token, "")
	page = struct {
		Items   []map[string]any `json:"items"`
		HasMore bool             `json:"hasMore"`
	}{}
	if err := json.Unmarshal(res.Body.Bytes(), &page); err != nil || res.Code != http.StatusOK || len(page.Items) == 0 {
		t.Fatalf("visibility member second page: %d %s %v", res.Code, res.Body.String(), err)
	}
	if res := call("GET", "/api/hpahub/me/profile-visibility/members", visitorToken, ""); res.Code != http.StatusForbidden {
		t.Fatalf("visitor member picker: %d", res.Code)
	}
	for i := 0; i < 51; i++ {
		entry := core.NewRecord(projects)
		entry.Set("creator_user_id", owner.Id)
		entry.Set("owner_user_id", owner.Id)
		entry.Set("title", fmt.Sprintf("Public %d", i))
		entry.Set("review_status", "approved")
		entry.Set("execution_status", "ongoing")
		entry.Set("collaboration_mode", "collaborative")
		entry.Set("join_mode", "open")
		entry.Set("version", 1)
		entry.Set("adventure_style", "project")
		if err := saveNewIdentifiedRecord(app, entry); err != nil {
			t.Fatal(err)
		}
	}
	res = call("GET", "/api/hpahub/manage/projects?offset=50", adminToken, "")
	page = struct {
		Items   []map[string]any `json:"items"`
		HasMore bool             `json:"hasMore"`
	}{}
	if err := json.Unmarshal(res.Body.Bytes(), &page); err != nil || res.Code != http.StatusOK || len(page.Items) == 0 {
		t.Fatalf("admin project second page: %d %s %v", res.Code, res.Body.String(), err)
	}
	if res := call("PUT", projectPath+"/collaborators", token, fmt.Sprintf(`{"userId":%q,"permission":"write"}`, visitor.Id)); res.Code != http.StatusBadRequest {
		t.Fatalf("visitor write grant: %d", res.Code)
	}
	if res := call("GET", path, visitorToken, ""); res.Code != http.StatusNotFound {
		t.Fatalf("failed grant gave visitor access: %d", res.Code)
	}
	if res := call("PUT", projectPath+"/collaborators", token, fmt.Sprintf(`{"userId":%q,"permission":"read"}`, visitor.Id)); res.Code != http.StatusOK {
		t.Fatalf("visitor read grant: %d %s", res.Code, res.Body.String())
	}
	if res := call("GET", path, visitorToken, ""); res.Code != http.StatusOK {
		t.Fatalf("visitor read access: %d", res.Code)
	}
	if res := call("GET", path+"/"+id, visitorToken, ""); res.Code != http.StatusOK {
		t.Fatalf("visitor participant detail: %d", res.Code)
	}
	if res := call("POST", comments, visitorToken, `{"body":"Participant comment"}`); res.Code != http.StatusOK {
		t.Fatalf("visitor participant comment: %d %s", res.Code, res.Body.String())
	}
	if res := call("GET", "/api/hpahub/me/collaborations", visitorToken, ""); res.Code != http.StatusOK || !strings.Contains(res.Body.String(), project.Id) {
		t.Fatalf("visitor collaboration list: %d %s", res.Code, res.Body.String())
	}
	if res := call("POST", path, visitorToken, body); res.Code != http.StatusForbidden {
		t.Fatalf("visitor write: %d", res.Code)
	}
	if res := call("PUT", projectPath+"/collaborators", token, fmt.Sprintf(`{"userId":%q,"permission":"read"}`, guest.Id)); res.Code != http.StatusOK {
		t.Fatalf("add reader: %d %s", res.Code, res.Body.String())
	}
	if res := call("GET", path, guestToken, ""); res.Code != http.StatusOK {
		t.Fatalf("reader access: %d", res.Code)
	}
	if res := call("POST", path, guestToken, body); res.Code != http.StatusForbidden {
		t.Fatalf("reader write: %d", res.Code)
	}
	if res := call("GET", checklist, guestToken, ""); res.Code != http.StatusOK {
		t.Fatalf("reader checklist: %d", res.Code)
	}
	if res := call("GET", imageURL, guestToken, ""); res.Code != http.StatusOK {
		t.Fatalf("reader comment image: %d", res.Code)
	}
	if res := uploadComment(guestToken, 1, imageBytes.Bytes()); res.Code != http.StatusForbidden {
		t.Fatalf("reader comment write: %d", res.Code)
	}
	if res := call("PATCH", checklist+"/"+checklistItem.ID, guestToken, `{"title":"Prototype","done":false}`); res.Code != http.StatusForbidden {
		t.Fatalf("reader checklist write: %d", res.Code)
	}
	if res := call("POST", requests, guestToken, requestBody); res.Code != http.StatusForbidden {
		t.Fatalf("reader request: %d", res.Code)
	}
	if res := call("PUT", projectPath+"/collaborators", token, fmt.Sprintf(`{"userId":%q,"permission":"write"}`, guest.Id)); res.Code != http.StatusOK {
		t.Fatalf("grant write: %d %s", res.Code, res.Body.String())
	}
	if res := call("DELETE", path+"/"+id, guestToken, ""); res.Code != http.StatusOK {
		t.Fatalf("writer delete: %d %s", res.Code, res.Body.String())
	}
	if res := call("POST", path+"/"+id+"/restore", guestToken, ""); res.Code != http.StatusForbidden {
		t.Fatalf("writer restore: %d", res.Code)
	}
	if res := call("POST", path+"/"+id+"/restore", token, ""); res.Code != http.StatusOK {
		t.Fatalf("manager restore: %d %s", res.Code, res.Body.String())
	}
	if res := call("GET", imageURL, guestToken, ""); res.Code != http.StatusOK {
		t.Fatalf("restored comment image: %d", res.Code)
	}
	if res := uploadComment(guestToken, 1, imageBytes.Bytes()); res.Code != http.StatusOK {
		t.Fatalf("writer comment image: %d %s", res.Code, res.Body.String())
	}
	if res := call("GET", checklist, guestToken, ""); res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"done":true`) {
		t.Fatalf("restored checklist: %d %s", res.Code, res.Body.String())
	}
	for i := 0; i < 20; i++ {
		if res := call("POST", checklist, token, `{"title":"Another","done":false}`); res.Code != http.StatusOK {
			t.Fatalf("create checklist item: %d %s", res.Code, res.Body.String())
		}
	}
	if res := call("GET", checklist+"?offset=20", guestToken, ""); res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"nextOffset":21`) {
		t.Fatalf("checklist second page: %d %s", res.Code, res.Body.String())
	}
	created := call("POST", path, token, `{"title":"Disposable","status":"open"}`)
	var disposable struct {
		ID string `json:"id"`
	}
	if created.Code != http.StatusOK || json.Unmarshal(created.Body.Bytes(), &disposable) != nil {
		t.Fatalf("create disposable task: %d %s", created.Code, created.Body.String())
	}
	disposableChecklist := path + "/" + disposable.ID + "/checklist"
	createdItem := call("POST", disposableChecklist, token, `{"title":"Disposable item","done":false}`)
	var disposableItem struct {
		ID string `json:"id"`
	}
	if createdItem.Code != http.StatusOK || json.Unmarshal(createdItem.Body.Bytes(), &disposableItem) != nil {
		t.Fatalf("create disposable item: %d %s", createdItem.Code, createdItem.Body.String())
	}
	if res := call("DELETE", path+"/"+disposable.ID, token, ""); res.Code != http.StatusOK {
		t.Fatalf("delete disposable: %d", res.Code)
	}
	deleted, err := app.FindRecordById("project_tasks", disposable.ID)
	if err != nil {
		t.Fatal(err)
	}
	deleted.Set("deleted_at", baseTime.Add(-14*24*time.Hour))
	if err := app.Save(deleted); err != nil {
		t.Fatal(err)
	}
	if err := purgeExpiredTasks(app, baseTime); err != nil {
		t.Fatal(err)
	}
	if _, err := app.FindRecordById("project_task_checklist", disposableItem.ID); err == nil {
		t.Fatal("expired checklist item retained")
	}
	if res := call("POST", path, guestToken, body); res.Code != http.StatusOK {
		t.Fatalf("writer task: %d %s", res.Code, res.Body.String())
	}
	if res := call("DELETE", projectPath+"/collaborators/"+guest.Id, token, ""); res.Code != http.StatusOK {
		t.Fatalf("remove collaborator: %d %s", res.Code, res.Body.String())
	}
	if res := call("GET", path, guestToken, ""); res.Code != http.StatusNotFound {
		t.Fatalf("removed collaborator access: %d", res.Code)
	}
	messageCollection, err := app.FindCollectionByNameOrId("messages")
	if err != nil {
		t.Fatal(err)
	}
	msg := core.NewRecord(messageCollection)
	msg.Set("project_id", project.Id)
	msg.Set("recipient_user_id", guest.Id)
	msg.Set("subject", "Private title")
	msg.Set("content", "Private content")
	masked := messageToItem(app, msg)
	if !masked.Restricted || masked.ProjectID != "" || masked.Subject != "" || masked.Content != "" {
		t.Fatalf("private message leak: %+v", masked)
	}
	if res := call("PUT", projectPath+"/collaborators", token, fmt.Sprintf(`{"userId":%q,"permission":"write"}`, guest.Id)); res.Code != http.StatusOK {
		t.Fatalf("restore collaborator: %d", res.Code)
	}
	var wg sync.WaitGroup
	results := make(chan int, 2)
	wg.Add(2)
	go func() {
		defer wg.Done()
		results <- call("PUT", projectPath+"/collaborators", token, fmt.Sprintf(`{"userId":%q,"permission":"write"}`, guest.Id)).Code
	}()
	go func() {
		defer wg.Done()
		results <- call("DELETE", projectPath+"/collaborators/"+guest.Id, token, "").Code
	}()
	wg.Wait()
	close(results)
	for result := range results {
		if result != http.StatusOK && result != http.StatusNotFound {
			t.Fatalf("concurrent collaborator update: %d", result)
		}
	}
	membership, err := app.FindFirstRecordByFilter("project_members", `project_id = {:project} && user_id = {:user}`, map[string]any{"project": project.Id, "user": guest.Id})
	if err != nil {
		t.Fatal(err)
	}
	grant, err := app.FindFirstRecordByFilter("project_permission_grants", `project_id = {:project} && user_id = {:user} && permission_code = "write"`, map[string]any{"project": project.Id, "user": guest.Id})
	if err != nil {
		t.Fatal(err)
	}
	if (membership.GetString("status") == "active") != (grant.GetString("revoked_at") == "") {
		t.Fatal("collaborator membership and write grant diverged")
	}
}
