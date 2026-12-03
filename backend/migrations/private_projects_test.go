package migrations

import (
	"testing"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
)

func TestPrivateProjectMigration(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()
	owner := coTestRecord(t, app, "users")
	owner.SetEmail("private-upgrade@example.com")
	owner.SetRandomPassword()
	owner.Set("role", "member")
	owner.Set("identity_code", "HAM-999998")
	owner.Set("member_number", 999998)
	coTestSave(t, app, owner)
	project := coTestRecord(t, app, "projects")
	project.Set("identity_code", "HAM-999997")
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
	projects, err := app.FindCollectionByNameOrId("projects")
	if err != nil {
		t.Fatal(err)
	}
	projects.Fields.RemoveByName("is_private")
	cover := projects.Fields.GetByName("cover").(*core.FileField)
	cover.Protected = false
	if err := app.Save(projects); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := addPrivateProjects(app); err != nil {
			t.Fatal(err)
		}
	}
	projects, err = app.FindCollectionByNameOrId("projects")
	if err != nil {
		t.Fatal(err)
	}
	if projects.Fields.GetByName("is_private") == nil || !projects.Fields.GetByName("cover").(*core.FileField).Protected {
		t.Fatal("missing privacy protections")
	}
	project, err = app.FindRecordById("projects", project.Id)
	if err != nil || project.GetBool("is_private") || project.GetString("title") != "Existing project" {
		t.Fatalf("existing project changed: %v", err)
	}
}
