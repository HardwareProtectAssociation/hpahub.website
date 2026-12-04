package migrations

import (
	"errors"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/migrations"
)

func init() { migrations.Register(addMemberGenderOptions, nil) }

func addMemberGenderOptions(app core.App) error {
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return err
	}
	gender, ok := users.Fields.GetByName("gender").(*core.SelectField)
	if !ok {
		return errors.New("users.gender select field missing")
	}
	for _, option := range []string{"ftm", "mtf"} {
		found := false
		for _, value := range gender.Values {
			if value == option {
				found = true
				break
			}
		}
		if !found {
			gender.Values = append(gender.Values, option)
		}
	}
	return app.Save(users)
}
