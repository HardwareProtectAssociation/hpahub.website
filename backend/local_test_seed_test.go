package main

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
)

func TestLocalTestSeedIsDisabledOutsideLocalTest(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()
	t.Setenv("HPA_LOCAL_TEST", "")
	if err := ensureLocalTestSeed(app); err != nil {
		t.Fatal(err)
	}
	if _, err := app.FindRecordById("projects", localTestProjectID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("local sample project exists with HPA_LOCAL_TEST disabled: %v", err)
	}
}

func TestLocalTestSeedIsRepeatableAndKeepsUserTasks(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()
	t.Setenv("HPA_LOCAL_TEST", "1")
	for range 2 {
		if err := ensureLocalTestSeed(app); err != nil {
			t.Fatal(err)
		}
	}
	avatars := map[string]bool{}
	for _, expected := range []struct{ id, gender string }{
		{localTestUserID, "male"},
		{"localtestpcb001", "ftm"},
		{"localtestfw0001", "nonbinary"},
		{"localtestmfg001", "mtf"},
	} {
		user, err := app.FindRecordById("users", expected.id)
		if err != nil {
			t.Fatalf("seed user %s: %v", expected.id, err)
		}
		if user.GetString("gender") != expected.gender {
			t.Fatalf("seed user %s gender=%q want=%q", expected.id, user.GetString("gender"), expected.gender)
		}
		avatar := user.GetString("avatar")
		if avatar == "" || avatars[avatar] {
			t.Fatalf("seed user %s avatar=%q is missing or duplicated", expected.id, avatar)
		}
		avatars[avatar] = true
	}
	project, err := app.FindRecordById("projects", localTestProjectID)
	if err != nil {
		t.Fatal(err)
	}
	seedTask, err := app.FindRecordById("project_tasks", "localtask000005")
	if err != nil || seedTask.GetString("project_id") != project.Id || seedTask.GetString("title") != "USB-C 与保护电路 PCB layout" {
		t.Fatalf("seed task was not overwritten idempotently: %v %v", err, seedTask)
	}
	today := localSeedDate(0)
	date := func(task *core.Record, field string) string {
		if task.GetString(field) == "" {
			return ""
		}
		return task.GetDateTime(field).Time().Format("2006-01-02")
	}
	if date(seedTask, "planned_end") >= today {
		t.Fatalf("late layout task should remain overdue: %s >= %s", date(seedTask, "planned_end"), today)
	}
	prototype, err := app.FindRecordById("project_tasks", "localtask000006")
	if err != nil || date(prototype, "planned_start") != today {
		t.Fatalf("prototype should start today after its overdue predecessor: %v %v", err, prototype)
	}
	firmware, err := app.FindRecordById("project_tasks", "localtask000007")
	if err != nil {
		t.Fatal(err)
	}
	desktop, err := app.FindRecordById("project_tasks", "localtask000008")
	if err != nil {
		t.Fatal(err)
	}
	integration, err := app.FindRecordById("project_tasks", "localtask000009")
	if err != nil || date(integration, "planned_start") != max(date(firmware, "planned_end"), date(desktop, "planned_end")) {
		t.Fatalf("integration should wait for both predecessors: %v %v", err, integration)
	}
	if err := app.RunInTransaction(func(tx core.App) error {
		task, err := tx.FindRecordById("project_tasks", "localtask000005")
		if err != nil {
			return err
		}
		task.Set("title", "user edited seed task")
		if err := tx.Save(task); err != nil {
			return err
		}
		collection, err := tx.FindCollectionByNameOrId("project_tasks")
		if err != nil {
			return err
		}
		userTask := core.NewRecord(collection)
		userTask.Set("project_id", project.Id)
		userTask.Set("creator_user_id", localTestUserID)
		userTask.Set("title", "user-owned task")
		userTask.Set("description", "This record is not part of the local seed.")
		userTask.Set("status", "open")
		userTask.Set("board_position", 100)
		userTask.Set("gantt_position", 100)
		return tx.Save(userTask)
	}); err != nil {
		t.Fatal(err)
	}
	if err := ensureLocalTestSeed(app); err != nil {
		t.Fatal(err)
	}
	seedTask, err = app.FindRecordById("project_tasks", "localtask000005")
	if err != nil || seedTask.GetString("title") != "USB-C 与保护电路 PCB layout" {
		t.Fatalf("seed fields were not refreshed: %v %v", err, seedTask)
	}
	userTasks, err := app.FindRecordsByFilter("project_tasks", `project_id = {:project} && title = {:title} && deleted_at = ""`, "id", 10, 0, map[string]any{"project": project.Id, "title": "user-owned task"})
	if err != nil || len(userTasks) != 1 {
		t.Fatalf("user task was lost or duplicated: count=%d err=%v", len(userTasks), err)
	}
	seedTasks, err := app.FindRecordsByFilter("project_tasks", `project_id = {:project} && id >= "localtask000001" && id <= "localtask000012"`, "id", 30, 0, map[string]any{"project": project.Id})
	if err != nil || len(seedTasks) != len(localTestTasks) {
		t.Fatalf("seed tasks duplicated: count=%d want=%d err=%v", len(seedTasks), len(localTestTasks), err)
	}
	for _, item := range []struct {
		collection, filter string
		count              int
	}{
		{"project_members", "project_id = {:project} && status = 'active'", 3},
		{"project_resource_requests", "project_id = {:project}", len(localTestRequests)},
		{"project_task_dependencies", "task_id >= 'localtask000001' && task_id <= 'localtask000012'", 13},
	} {
		rows, err := app.FindRecordsByFilter(item.collection, item.filter, "id", 30, 0, map[string]any{"project": project.Id})
		if err != nil || len(rows) != item.count {
			t.Fatalf("%s seed count=%d want=%d err=%v", item.collection, len(rows), item.count, err)
		}
	}
}
