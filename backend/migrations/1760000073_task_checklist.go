package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/migrations"
)

func init() { migrations.Register(addTaskChecklist, nil) }

func addTaskChecklist(app core.App) error {
	tasks, err := app.FindCollectionByNameOrId("project_tasks")
	if err != nil {
		return err
	}
	task := coRelation("task_id", tasks.Id, true)
	task.CascadeDelete = true
	items := coNew("project_task_checklist", task, coText("title", 500, true), coBool("done"))
	coIndexes(items, "CREATE INDEX idx_task_checklist_task_created ON project_task_checklist (task_id, created, id)")
	return app.Save(items)
}
