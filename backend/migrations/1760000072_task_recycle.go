package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/migrations"
)

func init() { migrations.Register(addTaskRecycle, nil) }

func addTaskRecycle(app core.App) error {
	tasks, err := app.FindCollectionByNameOrId("project_tasks")
	if err != nil {
		return err
	}
	tasks.Fields.Add(coDate("deleted_at", false))
	coIndexes(tasks, "CREATE INDEX idx_project_tasks_deleted ON project_tasks (project_id, deleted_at, id)", "CREATE INDEX idx_tasks_expired ON project_tasks (deleted_at, id)")
	return app.Save(tasks)
}
