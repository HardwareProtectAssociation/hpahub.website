package main

import (
	"errors"
	"fmt"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
)

func saveNewIdentifiedRecord(app core.App, record *core.Record) error {
	var number int
	if err := app.DB().NewQuery("SELECT COALESCE(MAX(number), 20) + 1 FROM entity_identifiers").Row(&number); err != nil {
		return err
	}
	var code string
	for {
		code = fmt.Sprintf("HAM-%06d", number)
		var nameConflicts int
		if err := app.DB().NewQuery("SELECT COUNT(*) FROM users WHERE display_name = {:code}").
			Bind(dbx.Params{"code": code}).Row(&nameConflicts); err != nil {
			return err
		}
		if nameConflicts == 0 {
			break
		}
		number++
	}
	record.Set("identity_code", code)
	if record.Collection().Name == "users" {
		record.Set("member_number", number)
		record.Set("display_name", code)
	}
	if err := app.Save(record); err != nil {
		return err
	}

	collection, err := app.FindCollectionByNameOrId("entity_identifiers")
	if err != nil {
		return err
	}
	identity := core.NewRecord(collection)
	identity.Set("number", number)
	identity.Set("code", code)
	identity.Set("collection_name", record.Collection().Name)
	identity.Set("record_id", record.Id)
	return app.Save(identity)
}

func findRecordByIdentityCode(app core.App, collection, code string) (*core.Record, error) {
	record, err := app.FindRecordById(collection, code)
	if err == nil {
		return record, nil
	}
	return app.FindFirstRecordByFilter(collection, "identity_code = {:code}", dbx.Params{"code": code})
}

func bindIdentityCodeImmutability(app core.App) {
	for _, name := range []string{"users", "projects", "hardware", "project_contents", "hardware_articles", "member_cards", "showcase_projects"} {
		collectionName := name
		app.OnRecordUpdate(collectionName).BindFunc(func(e *core.RecordEvent) error {
			stored, err := e.App.FindRecordById(collectionName, e.Record.Id)
			if err != nil {
				return err
			}
			if stored.GetString("identity_code") != e.Record.GetString("identity_code") {
				return errors.New("identity codes cannot be changed")
			}
			return e.Next()
		})
	}
}
