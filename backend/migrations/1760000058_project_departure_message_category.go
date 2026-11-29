package migrations

import (
	"fmt"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/migrations"
)

func init() { migrations.Register(addProjectDepartureMessageCategory, nil) }

func addProjectDepartureMessageCategory(app core.App) error {
	messages, err := app.FindCollectionByNameOrId("messages")
	if err != nil {
		return err
	}
	category, ok := messages.Fields.GetByName("category").(*core.SelectField)
	if !ok {
		return fmt.Errorf("messages.category is not a select field")
	}
	for _, value := range category.Values {
		if value == "project_departure" {
			return nil
		}
	}
	category.Values = append(category.Values, "project_departure")
	return app.Save(messages)
}
