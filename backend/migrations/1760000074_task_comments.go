package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/migrations"
)

func init() { migrations.Register(addTaskComments, nil) }

func addTaskComments(app core.App) error {
	tasks, err := app.FindCollectionByNameOrId("project_tasks")
	if err != nil {
		return err
	}
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return err
	}
	task := coRelation("task_id", tasks.Id, true)
	task.CascadeDelete = true
	comments := coNew("project_task_comments", task, coRelation("author_id", users.Id, true), coLongText("body", false), &core.FileField{Name: "images", MaxSelect: 4, MaxSize: 5 << 20, MimeTypes: []string{"image/jpeg", "image/png", "image/webp", "image/gif"}, Protected: true})
	coIndexes(comments, "CREATE INDEX idx_task_comments_timeline ON project_task_comments (task_id, created, id)")
	return app.Save(comments)
}
