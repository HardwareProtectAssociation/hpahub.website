package migrations

import (
	"fmt"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/migrations"
)

func init() { migrations.Register(moveUserBiosToCards, nil) }

func moveUserBiosToCards(app core.App) error {
	return app.RunInTransaction(func(tx core.App) error {
		users, err := tx.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}
		if users.Fields.GetByName("bio") == nil {
			return nil
		}
		cards, err := tx.FindCollectionByNameOrId("member_cards")
		if err != nil {
			return err
		}

		cursor := ""
		for {
			rows, err := tx.FindRecordsByFilter("users", "id > {:cursor}", "id", 500, 0, dbx.Params{"cursor": cursor})
			if err != nil {
				return err
			}
			if len(rows) == 0 {
				break
			}

			for _, user := range rows {
				bio := user.GetString("bio")
				hidden := user.GetStringSlice("hidden_profile_sections")
				hideBio := false
				for _, section := range hidden {
					if section == "bio" {
						hideBio = true
						break
					}
				}

				if bio != "" {
					parts := []rune(bio)
					partCount := (len(parts) + 279) / 280
					for start, part := 0, 0; start < len(parts); start, part = start+280, part+1 {
						end := start + 280
						if end > len(parts) {
							end = len(parts)
						}
						title := "个人简介"
						if partCount > 1 {
							title = fmt.Sprintf("个人简介（%d/%d）", part+1, partCount)
						}
						card := core.NewRecord(cards)
						card.Set("owner", user.Id)
						card.Set("title", title)
						card.Set("text", string(parts[start:end]))
						if err := tx.Save(card); err != nil {
							return err
						}
						if hideBio {
							hidden = append(hidden, "card:"+card.Id)
						}
					}
				}

				updatedHidden := make([]string, 0, len(hidden))
				seen := map[string]bool{}
				for _, section := range hidden {
					if section == "bio" || seen[section] {
						continue
					}
					seen[section] = true
					updatedHidden = append(updatedHidden, section)
				}
				if len(updatedHidden) != len(user.GetStringSlice("hidden_profile_sections")) || bio != "" && hideBio {
					user.Set("hidden_profile_sections", updatedHidden)
					if err := tx.Save(user); err != nil {
						return err
					}
				}
			}

			cursor = rows[len(rows)-1].Id
			if len(rows) < 500 {
				break
			}
		}

		users.Fields.RemoveByName("bio")
		return tx.Save(users)
	})
}
