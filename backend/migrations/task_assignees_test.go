package migrations

import (
	"testing"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
)

func TestTaskAssigneesMigration(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()
	if err := addTaskAssignees(app); err != nil {
		t.Fatal(err)
	}
	tasks, err := app.FindCollectionByNameOrId("project_tasks")
	if err != nil {
		t.Fatal(err)
	}
	if tasks.Fields.GetByName("border_color") == nil {
		t.Fatal("task border color field was not added")
	}
	assignments, err := app.FindCollectionByNameOrId("project_task_assignees")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"task_id", "user_id"} {
		if assignments.Fields.GetByName(name) == nil {
			t.Fatalf("missing assignee field %q", name)
		}
	}
	if err := addTaskAssignees(app); err != nil {
		t.Fatalf("migration was not repeatable: %v", err)
	}
	if err := addTaskOrdering(app); err != nil {
		t.Fatal(err)
	}
	if err := addTaskOrdering(app); err != nil {
		t.Fatalf("ordering migration was not repeatable: %v", err)
	}
	tasks, err = app.FindCollectionByNameOrId("project_tasks")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"board_position", "gantt_position"} {
		if tasks.Fields.GetByName(name) == nil {
			t.Fatalf("missing task order field %q", name)
		}
	}
	var unique int
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = 'idx_task_assignees_unique'`).Row(&unique); err != nil || unique != 1 {
		t.Fatalf("assignee unique index count %d: %v", unique, err)
	}
	if field, ok := tasks.Fields.GetByName("border_color").(*core.TextField); !ok || field.Max != 20 {
		t.Fatalf("unexpected task border color field: %#v", tasks.Fields.GetByName("border_color"))
	}
	for _, name := range []string{"idx_project_tasks_board_order", "idx_project_tasks_gantt_order"} {
		var count int
		if err := app.DB().NewQuery(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = {:name}`).Bind(map[string]any{"name": name}).Row(&count); err != nil || count != 1 {
			t.Fatalf("task order index %q count %d: %v", name, count, err)
		}
	}
}
