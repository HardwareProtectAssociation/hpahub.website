package migrations

import (
	"testing"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
)

func TestUserLastLoginMigration(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()

	user := coTestUser(t, app, "last-login-migration@example.com")
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	users.Fields.RemoveByName("last_login_at")
	indexes := make([]string, 0, len(users.Indexes))
	for _, index := range users.Indexes {
		if !containsIndex([]string{index}, "idx_users_last_login") {
			indexes = append(indexes, index)
		}
	}
	users.Indexes = indexes
	if err := app.Save(users); err != nil {
		t.Fatal(err)
	}

	if err := addUserLastLogin(app); err != nil {
		t.Fatal(err)
	}
	if err := addUserLastLogin(app); err != nil {
		t.Fatal(err)
	}
	users, err = app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	field, ok := users.Fields.GetByName("last_login_at").(*core.DateField)
	if !ok || !field.Hidden || !containsIndex(users.Indexes, "idx_users_last_login") {
		t.Fatalf("last login field or index missing: field=%v indexes=%v", field, users.Indexes)
	}
	if _, err := app.FindRecordById("users", user.Id); err != nil {
		t.Fatalf("migration removed existing user: %v", err)
	}
}
