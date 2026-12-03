package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/migrations"
)

func init() { migrations.Register(addPrivateProjects, nil) }

func addPrivateProjects(app core.App) error {
	projects, err := app.FindCollectionByNameOrId("projects")
	if err != nil {
		return err
	}
	if projects.Fields.GetByName("is_private") == nil {
		projects.Fields.Add(&core.BoolField{Name: "is_private"})
	}
	if cover, ok := projects.Fields.GetByName("cover").(*core.FileField); ok {
		cover.Protected = true
	}
	return app.Save(projects)
}
