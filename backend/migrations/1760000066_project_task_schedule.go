package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/migrations"
)

func init() { migrations.Register(addProjectTaskSchedule, nil) }

func addProjectTaskSchedule(app core.App) error {
	tasks, err := app.FindCollectionByNameOrId("project_tasks")
	if err != nil {
		return err
	}
	if tasks.Fields.GetByName("planned_start") == nil {
		tasks.Fields.Add(&core.DateField{Name: "planned_start"})
	}
	if tasks.Fields.GetByName("planned_end") == nil {
		tasks.Fields.Add(&core.DateField{Name: "planned_end"})
	}
	if description, ok := tasks.Fields.GetByName("description").(*core.TextField); ok {
		description.Required = false
	}
	return app.Save(tasks)
}
