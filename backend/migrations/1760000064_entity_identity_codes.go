package migrations

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/migrations"
)

func init() { migrations.Register(addEntityIdentityCodes, nil) }

func addEntityIdentityCodes(app core.App) error {
	return app.RunInTransaction(func(tx core.App) error {
		if _, err := tx.FindCollectionByNameOrId("entity_identifiers"); err == nil {
			return nil
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		identities := core.NewBaseCollection("entity_identifiers")
		identities.Fields.Add(
			&core.NumberField{Name: "number", Required: true, OnlyInt: true, Min: coFloat(21)},
			&core.TextField{Name: "code", Required: true, Max: 32},
			&core.TextField{Name: "collection_name", Required: true, Max: 80},
			&core.TextField{Name: "record_id", Required: true, Max: 32},
			&core.AutodateField{Name: "created", OnCreate: true},
		)
		identities.Indexes = append(identities.Indexes,
			"CREATE UNIQUE INDEX idx_entity_identifiers_number ON entity_identifiers (number)",
			"CREATE UNIQUE INDEX idx_entity_identifiers_code ON entity_identifiers (code)",
			"CREATE UNIQUE INDEX idx_entity_identifiers_record ON entity_identifiers (collection_name, record_id)",
		)
		if err := tx.Save(identities); err != nil {
			return err
		}

		collections := []string{"users", "projects", "hardware", "project_contents", "hardware_articles", "member_cards", "showcase_projects"}
		for _, name := range collections {
			collection, err := tx.FindCollectionByNameOrId(name)
			if err != nil {
				return err
			}
			collection.Fields.Add(&core.TextField{Name: "identity_code", Max: 32})
			collection.Indexes = append(collection.Indexes, fmt.Sprintf("CREATE UNIQUE INDEX idx_%s_identity_code ON %s (identity_code) WHERE identity_code != ''", name, name))
			if err := tx.Save(collection); err != nil {
				return err
			}
		}

		users, err := tx.FindRecordsByFilter("users", "", "member_number,id", 0, 0)
		if err != nil {
			return err
		}
		used := make(map[int]bool, len(users))
		for _, user := range users {
			if number := user.GetInt("member_number"); number >= 21 {
				used[number] = true
			}
		}
		next := 20
		for _, user := range users {
			number := user.GetInt("member_number")
			if number < 21 {
				for {
					next++
					if !used[next] {
						break
					}
				}
				number = next
				used[number] = true
				user.Set("member_number", number)
			}
			code := fmt.Sprintf("HAM-%06d", number)
			user.Set("identity_code", code)
			if err := tx.Save(user); err != nil {
				return err
			}
			if err := saveEntityIdentity(tx, number, code, "users", user.Id); err != nil {
				return err
			}
			if number > next {
				next = number
			}
		}

		for _, name := range collections[1:] {
			rows, err := tx.FindRecordsByFilter(name, "", "id", 0, 0)
			if err != nil {
				return err
			}
			for _, record := range rows {
				next++
				code := fmt.Sprintf("HAM-%06d", next)
				record.Set("identity_code", code)
				if err := tx.Save(record); err != nil {
					return err
				}
				if err := saveEntityIdentity(tx, next, code, name, record.Id); err != nil {
					return err
				}
			}
		}
		for _, name := range collections {
			collection, err := tx.FindCollectionByNameOrId(name)
			if err != nil {
				return err
			}
			field, ok := collection.Fields.GetByName("identity_code").(*core.TextField)
			if !ok {
				return fmt.Errorf("identity_code field missing from %s", name)
			}
			field.Required = true
			if err := tx.Save(collection); err != nil {
				return err
			}
		}
		return nil
	})
}

func saveEntityIdentity(app core.App, number int, code, collection, recordID string) error {
	identities, err := app.FindCollectionByNameOrId("entity_identifiers")
	if err != nil {
		return err
	}
	record := core.NewRecord(identities)
	record.Set("number", number)
	record.Set("code", code)
	record.Set("collection_name", collection)
	record.Set("record_id", recordID)
	return app.Save(record)
}
