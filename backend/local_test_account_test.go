package main

import (
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
)

func TestLocalTestAccountLogin(t *testing.T) {
	app, err := tests.NewTestApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	if err := initInvitations(app); err != nil {
		t.Fatal(err)
	}
	router, err := apis.NewRouter(app)
	if err != nil {
		t.Fatal(err)
	}
	bindInvitationRoutes(&core.ServeEvent{App: app, Router: router})
	mux, err := router.BuildMux()
	if err != nil {
		t.Fatal(err)
	}
	login := func(password string) int {
		body := strings.NewReader(`{"email":"test","password":"` + password + `"}`)
		req := httptest.NewRequest(http.MethodPost, "/api/hpahub/login", body)
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, req)
		return res.Code
	}

	t.Setenv("HPA_LOCAL_TEST", "")
	if err := ensureLocalTestAccount(app); err != nil {
		t.Fatal(err)
	}
	if _, err := app.FindRecordById("users", localTestUserID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected no local test account, got %v", err)
	}
	if status := login("test123"); status != http.StatusBadRequest {
		t.Fatalf("test login outside local test returned %d", status)
	}

	t.Setenv("HPA_LOCAL_TEST", "1")
	if err := ensureLocalTestAccount(app); err != nil {
		t.Fatal(err)
	}
	if status := login("test123"); status != http.StatusOK {
		t.Fatalf("test member login returned %d", status)
	}
	if status := login("wrong-password"); status != http.StatusBadRequest {
		t.Fatalf("test login with wrong password returned %d", status)
	}
}

func TestLocalTestHardware(t *testing.T) {
	app, err := tests.NewTestApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	if err := initInvitations(app); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HPA_LOCAL_TEST", "")
	if err := ensureLocalTestHardware(app); err != nil {
		t.Fatal(err)
	}
	rows, err := app.FindRecordsByFilter("hardware", "", "", 0, 0)
	if err != nil || len(rows) != 0 {
		t.Fatalf("unexpected non-local fixtures: %d, %v", len(rows), err)
	}
	t.Setenv("HPA_LOCAL_TEST", "1")
	if err := ensureLocalTestAccount(app); err != nil {
		t.Fatal(err)
	}
	if err := ensureLocalTestHardware(app); err != nil {
		t.Fatal(err)
	}
	if err := ensureLocalTestHardware(app); err != nil {
		t.Fatal(err)
	}
	rows, err = app.FindRecordsByFilter("hardware", "", "", 0, 0)
	if err != nil || len(rows) != len(hardwareCategories) {
		t.Fatalf("unexpected fixture count: %d, %v", len(rows), err)
	}
}
