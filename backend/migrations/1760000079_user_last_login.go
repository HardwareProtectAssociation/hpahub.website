package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/migrations"
)

func init() { migrations.Register(addUserLastLogin, nil) }

func addUserLastLogin(app core.App) error {
	return app.RunInTransaction(func(tx core.App) error {
		users, err := tx.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}
		if users.Fields.GetByName("last_login_at") == nil {
			users.Fields.Add(&core.DateField{Name: "last_login_at", Hidden: true})
		}
		if !containsIndex(users.Indexes, "idx_users_last_login") {
			users.Indexes = append(users.Indexes, "CREATE INDEX idx_users_last_login ON users (last_login_at DESC, created DESC, id DESC)")
		}
		return tx.Save(users)
	})
}
