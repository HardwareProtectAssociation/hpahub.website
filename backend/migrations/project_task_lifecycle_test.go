package migrations

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
)

func TestProjectTaskLifecycleMigration(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()

	projects, err := app.FindCollectionByNameOrId("projects")
	if err != nil {
		t.Fatal(err)
	}
	status := projects.Fields.GetByName("execution_status").(*core.SelectField)
	status.Values = append(status.Values, "not_started", "paused", "long_term")
	projects.Fields.Add(&core.BoolField{Name: "is_long_term"})
	projects.Fields.Add(&core.NumberField{Name: "estimated_duration_days", OnlyInt: true, Min: coFloat(1), Max: coFloat(36500)})
	if err := app.Save(projects); err != nil {
		t.Fatal(err)
	}

	owner := coTestUser(t, app, "project-lifecycle@example.com")
	legacy := map[string]*core.Record{}
	for _, value := range []string{"not_started", "paused", "long_term", "ongoing", "completed", "terminated", "emptyCompleted", "repeatable"} {
		project := coTestProject(t, app, owner)
		status := value
		if value == "emptyCompleted" || value == "repeatable" {
			status = "completed"
		}
		project.Set("execution_status", status)
		project.Set("is_long_term", value == "long_term")
		project.Set("estimated_duration_days", 40)
		project.Set("planned_start_date", "2026-12-01")
		project.Set("is_repeatable", value == "repeatable")
		coTestSave(t, app, project)
		legacy[value] = project
	}

	tasks, err := app.FindCollectionByNameOrId("project_tasks")
	if err != nil {
		t.Fatal(err)
	}
	makeTask := func(project *core.Record, title string) *core.Record {
		t.Helper()
		task := core.NewRecord(tasks)
		task.Set("project_id", project.Id)
		task.Set("creator_user_id", owner.Id)
		task.Set("title", title)
		task.Set("description", "Migration fixture")
		task.Set("status", "open")
		coTestSave(t, app, task)
		return task
	}
	dependencyCollection, err := app.FindCollectionByNameOrId("project_task_dependencies")
	if err != nil {
		t.Fatal(err)
	}
	addDependency := func(project *core.Record, title string) {
		t.Helper()
		first, second := makeTask(project, title+" 1"), makeTask(project, title+" 2")
		dependency := core.NewRecord(dependencyCollection)
		dependency.Set("task_id", second.Id)
		dependency.Set("predecessor_id", first.Id)
		coTestSave(t, app, dependency)
	}
	addDependency(legacy["terminated"], "Terminated")
	addDependency(legacy["ongoing"], "Ongoing")
	for _, project := range []*core.Record{legacy["completed"], legacy["repeatable"]} {
		for _, taskStatus := range []string{"completed", "cancelled"} {
			task := makeTask(project, "Completed "+taskStatus)
			task.Set("status", taskStatus)
			coTestSave(t, app, task)
		}
	}

	versions, err := app.FindCollectionByNameOrId("project_versions")
	if err != nil {
		t.Fatal(err)
	}
	version := core.NewRecord(versions)
	version.Set("project_id", legacy["paused"].Id)
	version.Set("version", 2)
	version.Set("editor_id", owner.Id)
	version.Set("snapshot", map[string]any{"executionStatus": "paused", "estimatedDurationDays": 40, "longTerm": false, "title": "Snapshot"})
	coTestSave(t, app, version)

	if err := updateProjectTaskLifecycle(app); err != nil {
		t.Fatal(err)
	}
	if err := updateProjectTaskLifecycle(app); err != nil {
		t.Fatal(err)
	}

	projects, err = app.FindCollectionByNameOrId("projects")
	if err != nil {
		t.Fatal(err)
	}
	if projects.Fields.GetByName("is_long_term") != nil || projects.Fields.GetByName("estimated_duration_days") != nil {
		t.Fatal("legacy project fields remain")
	}
	if got := projects.Fields.GetByName("execution_status").(*core.SelectField).Values; strings.Join(got, ",") != "ongoing,completed,terminated" {
		t.Fatalf("unexpected status options: %v", got)
	}
	for old, project := range legacy {
		upgraded, err := app.FindRecordById("projects", project.Id)
		if err != nil {
			t.Fatal(err)
		}
		want := old
		if old == "not_started" || old == "paused" || old == "long_term" || old == "emptyCompleted" || old == "repeatable" {
			want = "ongoing"
		}
		if upgraded.GetString("execution_status") != want || upgraded.GetString("title") != project.GetString("title") || upgraded.GetString("planned_start_date") == "" {
			t.Fatalf("project %s changed unexpectedly: status=%q", old, upgraded.GetString("execution_status"))
		}
	}
	var terminatedDependencies, ongoingDependencies int
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM project_task_dependencies WHERE task_id IN (SELECT id FROM project_tasks WHERE project_id = {:project})`).Bind(map[string]any{"project": legacy["terminated"].Id}).Row(&terminatedDependencies); err != nil {
		t.Fatal(err)
	}
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM project_task_dependencies WHERE task_id IN (SELECT id FROM project_tasks WHERE project_id = {:project})`).Bind(map[string]any{"project": legacy["ongoing"].Id}).Row(&ongoingDependencies); err != nil {
		t.Fatal(err)
	}
	if terminatedDependencies != 0 || ongoingDependencies != 1 {
		t.Fatalf("dependency cleanup counts = terminated:%d ongoing:%d", terminatedDependencies, ongoingDependencies)
	}
	version, err = app.FindRecordById("project_versions", version.Id)
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := json.Marshal(version.Get("snapshot"))
	if err != nil || strings.Contains(string(snapshot), "estimatedDurationDays") || strings.Contains(string(snapshot), "longTerm") || strings.Contains(string(snapshot), `"paused"`) {
		t.Fatalf("legacy snapshot values remain: %s (%v)", snapshot, err)
	}
}
