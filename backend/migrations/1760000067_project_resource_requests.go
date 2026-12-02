package migrations

import (
	"database/sql"
	"errors"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/migrations"
)

func init() { migrations.Register(addProjectResourceRequests, nil) }

func addProjectResourceRequests(app core.App) error {
	if _, err := app.FindCollectionByNameOrId("project_resource_requests"); err == nil {
		return nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	projects, err := app.FindCollectionByNameOrId("projects")
	if err != nil {
		return err
	}
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return err
	}
	requests := coNew("project_resource_requests", coRelation("project_id", projects.Id, true), coRelation("creator_user_id", users.Id, true), coText("title", 160, true), coLongText("description", true), coSelect("status", true, "open", "closed"))
	coIndexes(requests, "CREATE INDEX idx_project_resource_requests_project_created ON project_resource_requests (project_id, created DESC, id DESC)")
	return app.Save(requests)
}
