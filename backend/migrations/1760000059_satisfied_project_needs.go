package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/migrations"
)

func init() { migrations.Register(addSatisfiedProjectNeeds, nil) }

func addSatisfiedProjectNeeds(app core.App) error {
	projects, err := app.FindCollectionByNameOrId("projects")
	if err != nil {
		return err
	}
	if projects.Fields.GetByName("satisfied_project_needs") != nil {
		return nil
	}
	projects.Fields.Add(&core.SelectField{
		Name:      "satisfied_project_needs",
		Values:    []string{"funding", "technical", "equipment", "venue", "manpower", "promotion", "emotional"},
		MaxSelect: 7,
	})
	return app.Save(projects)
}
