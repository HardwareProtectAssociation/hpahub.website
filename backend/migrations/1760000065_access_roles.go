package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/migrations"
)

func init() { migrations.Register(addAccessRoles, nil) }

func addAccessRoles(app core.App) error {
	return app.RunInTransaction(func(app core.App) error {
		users, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}
		role, ok := users.Fields.GetByName("role").(*core.SelectField)
		if !ok {
			return nil
		}
		role.Values = []string{"admin", "elite", "member", "visitor", "user"}
		if err := app.Save(users); err != nil {
			return err
		}
		var exists int
		if err := app.DB().NewQuery("SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'hpahub_invitations'").Row(&exists); err != nil {
			return err
		}
		if exists == 0 {
			_, err = app.DB().NewQuery(`CREATE TABLE hpahub_invitations (
			code TEXT PRIMARY KEY, created INTEGER NOT NULL, expires INTEGER NOT NULL,
			used INTEGER NOT NULL DEFAULT 0, used_by TEXT NOT NULL DEFAULT '', created_by TEXT NOT NULL DEFAULT '',
			max_uses INTEGER NOT NULL DEFAULT 1, use_count INTEGER NOT NULL DEFAULT 0,
			role TEXT NOT NULL DEFAULT 'member')`).Execute()
			return err
		}
		var column int
		if err := app.DB().NewQuery("SELECT COUNT(*) FROM pragma_table_info('hpahub_invitations') WHERE name = 'role'").Row(&column); err != nil {
			return err
		}
		if column == 0 {
			_, err = app.DB().NewQuery("ALTER TABLE hpahub_invitations ADD COLUMN role TEXT NOT NULL DEFAULT 'member'").Execute()
		}
		return err
	})
}
