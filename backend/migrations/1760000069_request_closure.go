package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/migrations"
)

func init() { migrations.Register(addRequestClosure, nil) }

func addRequestClosure(app core.App) error {
	requests, err := app.FindCollectionByNameOrId("project_resource_requests")
	if err != nil {
		return err
	}
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return err
	}
	requests.Fields.Add(coSelect("close_reason", false, "resolved", "not_needed"), coRelation("closed_by", users.Id, false), coDate("closed_at", false))
	return app.Save(requests)
}
