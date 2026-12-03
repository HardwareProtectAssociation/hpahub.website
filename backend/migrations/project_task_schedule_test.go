package migrations

import (
	"testing"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
)

func TestProjectTaskScheduleMigration(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()
	owner := coTestRecord(t, app, "users")
	owner.SetEmail("task-upgrade@example.com")
	owner.SetRandomPassword()
	owner.Set("role", "member")
	owner.Set("identity_code", "HAM-999996")
	owner.Set("member_number", 999996)
	coTestSave(t, app, owner)
	project := coTestRecord(t, app, "projects")
	project.Set("identity_code", "HAM-999995")
	project.Set("creator_user_id", owner.Id)
	project.Set("owner_user_id", owner.Id)
	project.Set("title", "Existing project")
	project.Set("review_status", "approved")
	project.Set("execution_status", "ongoing")
	project.Set("collaboration_mode", "collaborative")
	project.Set("join_mode", "open")
	project.Set("version", 1)
	project.Set("adventure_style", "project")
	coTestSave(t, app, project)
	task := coTestRecord(t, app, "project_tasks")
	task.Set("project_id", project.Id)
	task.Set("creator_user_id", owner.Id)
	task.Set("title", "Existing task")
	task.Set("description", "Existing description")
	task.Set("status", "submitted")
	coTestSave(t, app, task)
	tasks, err := app.FindCollectionByNameOrId("project_tasks")
	if err != nil {
		t.Fatal(err)
	}
	tasks.Fields.RemoveByName("planned_start")
	tasks.Fields.RemoveByName("planned_end")
	tasks.Fields.GetByName("description").(*core.TextField).Required = true
	if err := app.Save(tasks); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := addProjectTaskSchedule(app); err != nil {
			t.Fatal(err)
		}
	}
	task, err = app.FindRecordById("project_tasks", task.Id)
	if err != nil || task.GetString("title") != "Existing task" || task.GetString("description") != "Existing description" || task.GetString("status") != "submitted" {
		t.Fatalf("task changed during upgrade: %v", err)
	}
}
