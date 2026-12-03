package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/migrations"
)

func init() { migrations.Register(addProjectBoardColumns, removeProjectBoardColumns) }

func addProjectBoardColumns(app core.App) error {
	projects, err := app.FindCollectionByNameOrId("projects")
	if err != nil {
		return err
	}
	if projects.Fields.GetByName("board_status_order") != nil {
		return nil
	}
	projects.Fields.Add(&core.JSONField{Name: "board_status_order", MaxSize: 256})
	return app.Save(projects)
}

func removeProjectBoardColumns(app core.App) error {
	projects, err := app.FindCollectionByNameOrId("projects")
	if err != nil {
		return err
	}
	if projects.Fields.GetByName("board_status_order") == nil {
		return nil
	}
	projects.Fields.RemoveByName("board_status_order")
	return app.Save(projects)
}
