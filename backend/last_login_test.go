package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
)

func TestLastLoginTracking(t *testing.T) {
	app := invitationTestApp(t)
	bindLastLoginTracking(app)
	usersCollection, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	usersCollection.MFA.Enabled = false
	if err := app.Save(usersCollection); err != nil {
		t.Fatal(err)
	}
	user := core.NewRecord(usersCollection)
	user.SetEmail("last-login@example.com")
	user.SetPassword("valid-password-123")
	user.Set("role", "member")
	user.Set("display_name", "Last Login")
	if err := saveNewIdentifiedRecord(app, user); err != nil {
		t.Fatal(err)
	}
	router, err := apis.NewRouter(app)
	if err != nil {
		t.Fatal(err)
	}
	bindInvitationRoutes(&core.ServeEvent{App: app, Router: router})
	router.POST("/test/oauth-auth", func(e *core.RequestEvent) error {
		return apis.RecordAuthResponse(e, user, core.MFAMethodOAuth2, nil)
	})
	mux, err := router.BuildMux()
	if err != nil {
		t.Fatal(err)
	}
	request := func(path, token, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, req)
		return res
	}

	wrong := request("/api/hpahub/login", "", `{"email":"last-login@example.com","password":"wrong-password"}`)
	if wrong.Code != http.StatusBadRequest {
		t.Fatalf("wrong password status = %d", wrong.Code)
	}
	stored, err := app.FindRecordById("users", user.Id)
	if err != nil || !stored.GetDateTime("last_login_at").Time().IsZero() {
		t.Fatalf("failed login changed last login: %v", err)
	}

	started := time.Now().UTC()
	login := request("/api/hpahub/login", "", `{"email":"last-login@example.com","password":"valid-password-123"}`)
	if login.Code != http.StatusOK {
		t.Fatalf("login status = %d: %s", login.Code, login.Body.String())
	}
	if strings.Contains(login.Body.String(), "last_login_at") {
		t.Fatalf("login response exposed last login: %s", login.Body.String())
	}
	var response struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &response); err != nil || response.Token == "" {
		t.Fatalf("missing auth token: %v", err)
	}
	stored, err = app.FindRecordById("users", user.Id)
	if err != nil || stored.GetDateTime("last_login_at").Time().Before(started) {
		t.Fatalf("successful login did not update last login: %v", err)
	}

	previous := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	stored.Set("last_login_at", previous)
	if err := app.Save(stored); err != nil {
		t.Fatal(err)
	}
	refresh := request("/api/collections/users/auth-refresh", response.Token, "{}")
	if refresh.Code != http.StatusOK {
		t.Fatalf("refresh status = %d: %s", refresh.Code, refresh.Body.String())
	}
	stored, err = app.FindRecordById("users", user.Id)
	if err != nil || !stored.GetDateTime("last_login_at").Time().Equal(previous) {
		t.Fatalf("token refresh changed last login: %v", err)
	}

	oauth := request("/test/oauth-auth", "", "{}")
	if oauth.Code != http.StatusOK {
		t.Fatalf("OAuth auth response status = %d: %s", oauth.Code, oauth.Body.String())
	}
	stored, err = app.FindRecordById("users", user.Id)
	if err != nil || stored.GetDateTime("last_login_at").Time().Before(started) {
		t.Fatalf("successful OAuth auth response did not update last login: %v", err)
	}
}
