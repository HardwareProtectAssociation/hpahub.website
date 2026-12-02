package main

import (
	"database/sql"
	"errors"
	"os"

	"github.com/pocketbase/pocketbase/core"
)

const localTestUserID = "localtestmember"

func ensureLocalTestAccount(app core.App) error {
	if os.Getenv("HPA_LOCAL_TEST") != "1" {
		return nil
	}
	const email = "test@hpahub.local"
	const password = "test123"

	return app.RunInTransaction(func(tx core.App) error {
		user, err := tx.FindRecordById("users", localTestUserID)
		isNew := errors.Is(err, sql.ErrNoRows)
		if isNew {
			users, err := tx.FindCollectionByNameOrId("users")
			if err != nil {
				return err
			}
			user = core.NewRecord(users)
			user.Id = localTestUserID
			user.SetEmail(email)
			user.Set("role", "member")
			user.Set("account_status", "active")
			user.Set("registration_source", "seed")
		} else if err != nil {
			return err
		} else if user.Email() != email || siteRole(user) != "member" {
			return errors.New("local test member ID is already in use")
		} else if user.ValidatePassword(password) {
			return nil
		}

		// Keep the normal password policy while provisioning this local fixture.
		user.SetPassword(password)
		user.GetRaw(core.FieldNamePassword).(*core.PasswordFieldValue).Plain = ""
		user.RefreshTokenKey()
		if isNew {
			return saveNewIdentifiedRecord(tx, user)
		}
		return tx.Save(user)
	})
}
