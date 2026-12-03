package migrations

import (
	"testing"

	"github.com/pocketbase/pocketbase/tests"
)

func TestAccessRolesMigrationPreservesData(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()
	user := coTestRecord(t, app, "users")
	user.SetEmail("roles-upgrade@example.com")
	user.SetRandomPassword()
	user.Set("identity_code", "HAM-999999")
	user.Set("member_number", 999999)
	user.Set("role", "member")
	coTestSave(t, app, user)
	if _, err := app.DB().NewQuery(`ALTER TABLE hpahub_invitations DROP COLUMN role`).Execute(); err != nil {
		t.Fatal(err)
	}
	_, err = app.DB().NewQuery(`INSERT INTO hpahub_invitations (code, created, expires) VALUES ('OLD', 1, 2)`).Execute()
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := addAccessRoles(app); err != nil {
			t.Fatal(err)
		}
	}
	user, err = app.FindRecordById("users", user.Id)
	if err != nil || user.GetString("role") != "member" {
		t.Fatalf("existing role lost: %v", err)
	}
	var role string
	if err := app.DB().NewQuery(`SELECT role FROM hpahub_invitations WHERE code = 'OLD'`).Row(&role); err != nil || role != "member" {
		t.Fatalf("existing invitation role = %q: %v", role, err)
	}
}
