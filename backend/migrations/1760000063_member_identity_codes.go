package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/migrations"
)

func init() { migrations.Register(addMemberIdentityCodes, nil) }

func addMemberIdentityCodes(app core.App) error {
	return app.RunInTransaction(func(tx core.App) error {
		users, err := tx.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}

		if users.Fields.GetByName("member_number") == nil {
			users.Fields.Add(&core.NumberField{Name: "member_number", OnlyInt: true, Min: coFloat(0)})
		}
		const index = "CREATE UNIQUE INDEX idx_users_member_number_unique ON users (member_number) WHERE member_number >= 21"
		found := false
		for _, existing := range users.Indexes {
			if existing == index {
				found = true
				break
			}
		}
		if !found {
			users.Indexes = append(users.Indexes, index)
		}

		return tx.Save(users)
	})
}
