package migrations

import (
	"testing"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
)

func TestProjectBoardColumnsMigration(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()
	projects, err := app.FindCollectionByNameOrId("projects")
	if err != nil {
		t.Fatal(err)
	}
	projects.Fields.RemoveByName("board_status_order")
	if err := app.Save(projects); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := addProjectBoardColumns(app); err != nil {
			t.Fatalf("add board column order: %v", err)
		}
	}
	projects, err = app.FindCollectionByNameOrId("projects")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := projects.Fields.GetByName("board_status_order").(*core.JSONField); !ok {
		t.Fatalf("board_status_order field type = %T", projects.Fields.GetByName("board_status_order"))
	}
	if err := removeProjectBoardColumns(app); err != nil {
		t.Fatal(err)
	}
	projects, err = app.FindCollectionByNameOrId("projects")
	if err != nil {
		t.Fatal(err)
	}
	if projects.Fields.GetByName("board_status_order") != nil {
		t.Fatal("down migration left board_status_order behind")
	}
}
