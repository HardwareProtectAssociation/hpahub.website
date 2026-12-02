package migrations

import (
	"fmt"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/migrations"
)

func init() { migrations.Register(addCustomProjectOffer, nil) }

func addCustomProjectOffer(app core.App) error {
	projects, err := app.FindCollectionByNameOrId("projects")
	if err != nil {
		return err
	}
	offers, ok := projects.Fields.GetByName("provider_offers").(*core.SelectField)
	if !ok {
		return fmt.Errorf("provider offers field missing")
	}
	changed := false
	customPresent := false
	for _, value := range offers.Values {
		if value == "custom" {
			customPresent = true
			break
		}
	}
	if !customPresent {
		offers.Values = append(offers.Values, "custom")
		changed = true
	}
	if offers.MaxSelect < len(offers.Values) {
		offers.MaxSelect = len(offers.Values)
		changed = true
	}
	if changed {
		return app.Save(projects)
	}
	return nil
}
