package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/migrations"
)

func init() { migrations.Register(addRequestComments, nil) }

func addRequestComments(app core.App) error {
	requests, err := app.FindCollectionByNameOrId("project_resource_requests")
	if err != nil {
		return err
	}
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return err
	}
	comments := coNew("project_request_comments", coRelation("request_id", requests.Id, true), coRelation("author_id", users.Id, true), coLongText("body", true))
	coIndexes(comments, "CREATE INDEX idx_project_request_comments_timeline ON project_request_comments (request_id, created, id)")
	return app.Save(comments)
}
