package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/migrations"
)

func init() { migrations.Register(addTaskDependencies, nil) }

func addTaskDependencies(app core.App) error {
	tasks, err := app.FindCollectionByNameOrId("project_tasks")
	if err != nil {
		return err
	}
	tasks.Fields.Add(coDate("completed_at", false))
	tasks.Fields.Add(coNumber("revision", false, true, nil, nil))
	if err := app.Save(tasks); err != nil {
		return err
	}
	dependencies := coNew("project_task_dependencies", coRelation("task_id", tasks.Id, true), coRelation("predecessor_id", tasks.Id, true))
	coIndexes(dependencies,
		"CREATE UNIQUE INDEX idx_task_dependencies_pair ON project_task_dependencies (task_id, predecessor_id)",
		"CREATE INDEX idx_task_dependencies_predecessor ON project_task_dependencies (predecessor_id, task_id)",
	)
	return app.Save(dependencies)
}
