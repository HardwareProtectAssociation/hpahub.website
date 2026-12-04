package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
)

func TestMyProjectsAndFollow(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()

	member := publicProjectTestUser(t, app, "mine@example.com", "我")
	other := publicProjectTestUser(t, app, "other@example.com", "别人")
	initiated := publicProjectTestProject(t, app, member, "我发起的", "approved", "")
	participated := publicProjectTestProject(t, app, other, "我参与的", "approved", "")
	followed := publicProjectTestProject(t, app, other, "我关注的", "approved", "")

	membership := core.NewRecord(publicProjectTestCollection(t, app, "project_members"))
	membership.Set("project_id", participated.Id)
	membership.Set("user_id", member.Id)
	membership.Set("status", "active")
	membership.Set("joined_at", time.Now())
	publicProjectTestSave(t, app, membership)

	follow := core.NewRecord(publicProjectTestCollection(t, app, "project_follows"))
	follow.Set("project_id", followed.Id)
	follow.Set("user_id", member.Id)
	follow.Set("is_active", true)
	follow.Set("receive_updates", true)
	follow.Set("followed_at", time.Now())
	publicProjectTestSave(t, app, follow)

	router, err := apis.NewRouter(app)
	if err != nil {
		t.Fatal(err)
	}
	bindMyProjectRoutes(&core.ServeEvent{App: app, Router: router})
	mux, err := router.BuildMux()
	if err != nil {
		t.Fatal(err)
	}
	token, err := member.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}
	call := func(method, path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(""))
		req.Header.Set("Authorization", "Bearer "+token)
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, req)
		return response
	}
	response := call("GET", "/api/hpahub/me/projects")
	if response.Code != http.StatusOK {
		t.Fatalf("my projects status = %d: %s", response.Code, response.Body.String())
	}
	var mine struct {
		Initiated    []myProject `json:"initiated"`
		Participated []myProject `json:"participated"`
		Followed     []myProject `json:"followed"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &mine); err != nil {
		t.Fatal(err)
	}
	if len(mine.Initiated) != 1 || mine.Initiated[0].ID != initiated.Id || len(mine.Participated) != 1 || mine.Participated[0].ID != participated.Id || len(mine.Followed) != 1 || mine.Followed[0].ID != followed.Id {
		t.Fatalf("unexpected my projects: %+v", mine)
	}
	response = call("POST", "/api/hpahub/projects/"+followed.Id+"/follow")
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"following":false`) {
		t.Fatalf("unfollow = %d: %s", response.Code, response.Body.String())
	}
	response = call("POST", "/api/hpahub/projects/"+followed.Id+"/follow")
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"following":true`) {
		t.Fatalf("follow = %d: %s", response.Code, response.Body.String())
	}
}

func TestCreateProjectDetails(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()
	member := publicProjectTestUser(t, app, "create@example.com", "创建者")
	router, err := apis.NewRouter(app)
	if err != nil {
		t.Fatal(err)
	}
	bindMyProjectRoutes(&core.ServeEvent{App: app, Router: router})
	bindPublicProjectRoutes(&core.ServeEvent{App: app, Router: router})
	mux, err := router.BuildMux()
	if err != nil {
		t.Fatal(err)
	}
	token, err := member.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}
	call := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/api/hpahub/me/projects", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, req)
		return response
	}
	response := call(`{"title":" 新项目 ","executionStatus":"terminated","summary":"简介","description":"项目详情","proposedDifficulty":"A","adventureStyle":"boss","projectNature":"research","projectNeeds":["funding","technical","venue","funding"],"providerOffers":["technical","venue","technical"],"projectNeedDetails":{"funding":"  元器件预算  ","emotional":"忽略"},"providerOfferDetails":{"technical":"电路设计"},"collaborationMode":"independent","joinMode":"approval","acceptsSponsorship":true,"allowOthersManagement":true,"confidentialityRequested":true,"confidentialityTerms":"测试协议","estimatedDurationDays":30,"plannedStartDate":"2027-01-01","scheduleNote":"计划"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("create = %d: %s", response.Code, response.Body.String())
	}
	var result struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	project, err := app.FindRecordById("projects", result.ID)
	if err != nil {
		t.Fatal(err)
	}
	if project.GetString("execution_status") != "ongoing" || project.GetString("confidentiality_terms") != "测试协议" || project.GetString("project_nature") != "research" || project.GetString("title") != "新项目" || projectDescriptionText(project) != "项目详情" || project.GetString("collaboration_mode") != "independent" || project.GetString("join_mode") != "approval" || !project.GetBool("accepts_sponsorship") || !project.GetBool("allow_others_management") || !project.GetBool("confidentiality_requested") || project.GetString("planned_start_date") == "" || project.GetString("schedule_note") != "计划" {
		t.Fatalf("project details not saved: %v", project)
	}
	projects, err := app.FindCollectionByNameOrId("projects")
	if err != nil || projects.Fields.GetByName("is_long_term") != nil || projects.Fields.GetByName("estimated_duration_days") != nil {
		t.Fatal("removed duration fields remain in the project schema", err)
	}
	if needs := project.GetStringSlice("project_needs"); len(needs) != 3 || needs[0] != "funding" || needs[1] != "technical" || needs[2] != "venue" {
		t.Fatalf("project needs not saved/deduplicated: %v", needs)
	}
	if offers := project.GetStringSlice("provider_offers"); len(offers) != 2 || offers[0] != "technical" || offers[1] != "venue" {
		t.Fatalf("provider offers not saved/deduplicated: %v", offers)
	}
	if got := projectSelectionDetails(project, "project_need_details"); got["funding"] != "元器件预算" || len(got) != 1 {
		t.Fatalf("project need details = %v", got)
	}
	if got := projectSelectionDetails(project, "provider_offer_details"); got["technical"] != "电路设计" {
		t.Fatalf("provider offer details = %v", got)
	}
	if response = call(`{"title":"无效需求","projectNature":"research","projectNeeds":["unknown"]}`); response.Code != http.StatusBadRequest {
		t.Fatalf("invalid project needs = %d: %s", response.Code, response.Body.String())
	}
	if response = call(`{"title":"无效提供","projectNature":"research","providerOffers":["unknown"]}`); response.Code != http.StatusBadRequest {
		t.Fatalf("invalid provider offers = %d: %s", response.Code, response.Body.String())
	}
	var coverData bytes.Buffer
	if err := png.Encode(&coverData, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	var coverBody bytes.Buffer
	coverWriter := multipart.NewWriter(&coverBody)
	coverPart, err := coverWriter.CreateFormFile("cover", "cover.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := coverPart.Write(coverData.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err := coverWriter.Close(); err != nil {
		t.Fatal(err)
	}
	coverRequest := httptest.NewRequest("POST", "/api/hpahub/me/projects/"+project.Id+"/cover", &coverBody)
	coverRequest.Header.Set("Authorization", "Bearer "+token)
	coverRequest.Header.Set("Content-Type", coverWriter.FormDataContentType())
	coverResponse := httptest.NewRecorder()
	mux.ServeHTTP(coverResponse, coverRequest)
	if coverResponse.Code != http.StatusOK {
		t.Fatalf("cover upload = %d: %s", coverResponse.Code, coverResponse.Body.String())
	}
	savedCover, err := app.FindRecordById("projects", project.Id)
	if err != nil || savedCover.GetString("cover") == "" {
		t.Fatalf("cover not saved: %v", err)
	}
	coverImage := httptest.NewRequest("GET", "/api/hpahub/projects/"+project.Id+"/cover", nil)
	coverImageResponse := httptest.NewRecorder()
	mux.ServeHTTP(coverImageResponse, coverImage)
	if coverImageResponse.Code != http.StatusOK {
		t.Fatalf("public cover = %d: %s", coverImageResponse.Code, coverImageResponse.Body.String())
	}
	editableRequest := httptest.NewRequest("GET", "/api/hpahub/me/projects/"+project.Id, nil)
	editableRequest.Header.Set("Authorization", "Bearer "+token)
	editableResponse := httptest.NewRecorder()
	mux.ServeHTTP(editableResponse, editableRequest)
	if editableResponse.Code != http.StatusOK || !strings.Contains(editableResponse.Body.String(), `"coverUrl":"/api/hpahub/projects/`+project.Id+`/cover"`) {
		t.Fatalf("editable detail cover = %d: %s", editableResponse.Code, editableResponse.Body.String())
	}
	removeRequest := httptest.NewRequest("DELETE", "/api/hpahub/me/projects/"+project.Id+"/cover", nil)
	removeRequest.Header.Set("Authorization", "Bearer "+token)
	removeResponse := httptest.NewRecorder()
	mux.ServeHTTP(removeResponse, removeRequest)
	if removeResponse.Code != http.StatusOK {
		t.Fatalf("cover remove = %d: %s", removeResponse.Code, removeResponse.Body.String())
	}
	removedCover := httptest.NewRequest("GET", "/api/hpahub/projects/"+project.Id+"/cover", nil)
	removedCoverResponse := httptest.NewRecorder()
	mux.ServeHTTP(removedCoverResponse, removedCover)
	if removedCoverResponse.Code != http.StatusNotFound {
		t.Fatalf("removed public cover = %d", removedCoverResponse.Code)
	}
	editRequest := httptest.NewRequest("PATCH", "/api/hpahub/me/projects/"+project.Id, strings.NewReader(`{"title":"更新后的项目","summary":"新简介","description":"新详情","projectNature":"learning","executionStatus":"ongoing","projectNeeds":["venue"],"providerOffers":["technical"],"projectNeedDetails":{"venue":"工作室"},"providerOfferDetails":{"technical":"设计电路"}}`))
	editRequest.Header.Set("Authorization", "Bearer "+token)
	editRequest.Header.Set("Content-Type", "application/json")
	editResponse := httptest.NewRecorder()
	mux.ServeHTTP(editResponse, editRequest)
	if editResponse.Code != http.StatusOK {
		t.Fatalf("project edit = %d: %s", editResponse.Code, editResponse.Body.String())
	}
	edited, err := app.FindRecordById("projects", project.Id)
	if err != nil {
		t.Fatal(err)
	}
	if edited.GetString("title") != "更新后的项目" || edited.GetInt("version") != 2 || projectDescriptionText(edited) != "新详情" || len(edited.GetStringSlice("project_needs")) != 1 || edited.GetStringSlice("project_needs")[0] != "venue" {
		t.Fatalf("project edit not saved: %v", edited)
	}
	if got := projectSelectionDetails(edited, "project_need_details"); got["venue"] != "工作室" {
		t.Fatalf("edited need details = %v", got)
	}
	if got := projectSelectionDetails(edited, "provider_offer_details"); got["technical"] != "设计电路" {
		t.Fatalf("edited offer details = %v", got)
	}
	versionsRequest := httptest.NewRequest("GET", "/api/hpahub/me/projects/"+project.Id+"/versions", nil)
	versionsRequest.Header.Set("Authorization", "Bearer "+token)
	versionsResponse := httptest.NewRecorder()
	mux.ServeHTTP(versionsResponse, versionsRequest)
	if versionsResponse.Code != http.StatusOK {
		t.Fatalf("versions = %d: %s", versionsResponse.Code, versionsResponse.Body.String())
	}
	var versionList struct {
		Items []struct {
			Version int `json:"version"`
		} `json:"items"`
	}
	if err := json.Unmarshal(versionsResponse.Body.Bytes(), &versionList); err != nil {
		t.Fatal(err)
	}
	if len(versionList.Items) != 2 || versionList.Items[0].Version != 2 || versionList.Items[1].Version != 1 {
		t.Fatalf("unexpected versions: %+v", versionList.Items)
	}
	versionDetailRequest := httptest.NewRequest("GET", "/api/hpahub/me/projects/"+project.Id+"/versions/2", nil)
	versionDetailRequest.Header.Set("Authorization", "Bearer "+token)
	versionDetailResponse := httptest.NewRecorder()
	mux.ServeHTTP(versionDetailResponse, versionDetailRequest)
	if versionDetailResponse.Code != http.StatusOK {
		t.Fatalf("version detail = %d: %s", versionDetailResponse.Code, versionDetailResponse.Body.String())
	}
	var versionDetail struct {
		Version int `json:"version"`
		Changes []struct {
			Field string `json:"field"`
			After any    `json:"after"`
		} `json:"changes"`
	}
	if err := json.Unmarshal(versionDetailResponse.Body.Bytes(), &versionDetail); err != nil {
		t.Fatal(err)
	}
	changedTitle := false
	for _, change := range versionDetail.Changes {
		if change.Field == "title" && change.After == "更新后的项目" {
			changedTitle = true
		}
	}
	if versionDetail.Version != 2 || !changedTitle {
		t.Fatalf("unexpected version detail: %+v", versionDetail)
	}
	other := publicProjectTestUser(t, app, "other-create@example.com", "其他人")
	otherToken, err := other.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/api/hpahub/projects/"+project.Id+"/apply", strings.NewReader(`{}`))
	req.Header.Set("Authorization", "Bearer "+otherToken)
	req.Header.Set("Content-Type", "application/json")
	blocked := httptest.NewRecorder()
	mux.ServeHTTP(blocked, req)
	if blocked.Code != http.StatusBadRequest {
		t.Fatalf("independent project application = %d: %s", blocked.Code, blocked.Body.String())
	}
	response = call(`{"title":"状态不可由客户端设置","executionStatus":"completed","longTerm":true,"estimatedDurationDays":30,"projectNature":"learning","acceptsSponsorship":true,"allowOthersManagement":true,"confidentialityRequested":true,"confidentialityTerms":"测试协议"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("create project = %d: %s", response.Code, response.Body.String())
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	createdProject, err := app.FindRecordById("projects", result.ID)
	if err != nil {
		t.Fatal(err)
	}
	if createdProject.GetString("execution_status") != "ongoing" {
		t.Fatalf("client changed the derived status: %s", createdProject.GetString("execution_status"))
	}
	detailRequest := httptest.NewRequest("GET", "/api/hpahub/projects/"+result.ID, nil)
	detailResponse := httptest.NewRecorder()
	mux.ServeHTTP(detailResponse, detailRequest)
	var detail struct {
		AcceptsSponsorship       bool   `json:"acceptsSponsorship"`
		AllowOthersManagement    bool   `json:"allowOthersManagement"`
		ConfidentialityRequested bool   `json:"confidentialityRequested"`
		ProjectNature            string `json:"projectNature"`
		Status                   string `json:"status"`
	}
	if err := json.Unmarshal(detailResponse.Body.Bytes(), &detail); err != nil {
		t.Fatal(err)
	}
	if detailResponse.Code != http.StatusOK || !detail.AcceptsSponsorship || !detail.AllowOthersManagement || !detail.ConfidentialityRequested || detail.ProjectNature != "learning" || detail.Status != "ongoing" || strings.Contains(detailResponse.Body.String(), "estimatedDurationDays") || strings.Contains(detailResponse.Body.String(), "longTerm") {
		t.Fatalf("unexpected detail: %d %s", detailResponse.Code, detailResponse.Body.String())
	}
	for _, body := range []string{`{"title":"x","confidentialityRequested":true}`, `{"title":"x","projectNature":"invalid"}`, `{"title":"x","plannedStartDate":"2027-02-30"}`, `{"title":"x","joinMode":"unknown"}`} {
		if response := call(body); response.Code != http.StatusBadRequest {
			t.Fatalf("invalid input = %d: %s", response.Code, response.Body.String())
		}
	}
}
