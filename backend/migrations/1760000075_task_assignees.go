package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/migrations"
)

func init() { migrations.Register(addTaskAssignees, nil) }

func addTaskAssignees(app core.App) error {
	tasks, err := app.FindCollectionByNameOrId("project_tasks")
	if err != nil {
		return err
	}
	if tasks.Fields.GetByName("border_color") == nil {
		tasks.Fields.Add(coText("border_color", 20, false))
		if err := app.Save(tasks); err != nil {
			return err
		}
	}
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return err
	}
	if _, err := app.FindCollectionByNameOrId("project_task_assignees"); err == nil {
		return nil
	}
	task := coRelation("task_id", tasks.Id, true)
	task.CascadeDelete = true
	user := coRelation("user_id", users.Id, true)
	user.CascadeDelete = true
	assignments := coNew("project_task_assignees", task, user)
	coIndexes(assignments,
		"CREATE UNIQUE INDEX idx_task_assignees_unique ON project_task_assignees (task_id, user_id)",
		"CREATE INDEX idx_task_assignees_user ON project_task_assignees (user_id, task_id)",
	)
	return app.Save(assignments)
}
