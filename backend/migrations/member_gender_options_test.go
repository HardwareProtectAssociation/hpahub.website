package migrations

import (
	"testing"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
)

func TestMemberGenderOptionsMigration(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()

	user := coTestUser(t, app, "gender-options@example.com")
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	gender, ok := users.Fields.GetByName("gender").(*core.SelectField)
	if !ok {
		t.Fatalf("users.gender field type = %T", users.Fields.GetByName("gender"))
	}
	gender.Values = []string{"male", "female", "nonbinary", "private"}
	if err := app.Save(users); err != nil {
		t.Fatal(err)
	}

	for range 2 {
		if err := addMemberGenderOptions(app); err != nil {
			t.Fatalf("add gender options: %v", err)
		}
	}
	users, err = app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	gender, ok = users.Fields.GetByName("gender").(*core.SelectField)
	if !ok {
		t.Fatalf("users.gender field type = %T", users.Fields.GetByName("gender"))
	}
	for _, want := range []string{"male", "female", "nonbinary", "private", "ftm", "mtf"} {
		found := false
		for _, value := range gender.Values {
			if value == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("gender option %q missing from %v", want, gender.Values)
		}
	}

	for _, value := range []string{"ftm", "mtf"} {
		user.Set("gender", value)
		if err := app.Save(user); err != nil {
			t.Fatalf("save gender %q: %v", value, err)
		}
	}
}
