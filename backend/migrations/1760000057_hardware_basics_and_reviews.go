package migrations

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/migrations"
)

func init() { migrations.Register(splitHardwareBasicsAndReviews, nil) }

func splitHardwareBasicsAndReviews(app core.App) error {
	return app.RunInTransaction(func(tx core.App) error {
		hardware, err := tx.FindCollectionByNameOrId("hardware")
		if err != nil {
			return err
		}
		for _, field := range []core.Field{
			&core.TextField{Name: "custom_kind", Max: 80},
			&core.TextField{Name: "remark", Max: 2000},
		} {
			if hardware.Fields.GetByName(field.GetName()) == nil {
				hardware.Fields.Add(field)
			}
		}
		if err := tx.Save(hardware); err != nil {
			return err
		}

		types, err := tx.FindCollectionByNameOrId("hw_types")
		if err != nil {
			return err
		}
		existingTypes, err := tx.FindRecordsByFilter("hw_types", "", "id", 0, 0)
		if err != nil {
			return err
		}
		for i, item := range []struct{ key, label string }{
			{"cpu", "CPU"}, {"gpu", "GPU"}, {"motherboard", "主板"}, {"memory", "内存"},
			{"power_supply", "电源"}, {"ssd", "SSD"}, {"hdd", "HDD"}, {"cooling", "散热器"},
			{"case", "机箱"}, {"monitor", "显示器"}, {"keyboard", "键盘"}, {"mouse", "鼠标"},
			{"case_fan", "机箱风扇"}, {"network_card", "网卡"}, {"expansion_card", "扩展卡"}, {"other", "其他"},
		} {
			row, findErr := tx.FindFirstRecordByFilter("hw_types", "key = {:key}", dbx.Params{"key": item.key})
			if errors.Is(findErr, sql.ErrNoRows) {
				row = core.NewRecord(types)
				row.Set("key", item.key)
			} else if findErr != nil {
				return findErr
			}
			row.Set("label", item.label)
			row.Set("name_field", "name")
			row.Set("sort_order", (i+1)*10)
			if err := tx.Save(row); err != nil {
				return fmt.Errorf("save hardware category %s: %w", item.key, err)
			}
		}

		// Keep the existing report JSON intact while mapping removed categories
		// to Other and copying their old note into the basic-info remark field.
		labels := map[string]string{}
		for _, row := range existingTypes {
			labels[row.GetString("key")] = row.GetString("label")
		}
		legacy, err := tx.FindRecordsByFilter("hardware", "", "id", 0, 0)
		if err != nil {
			return err
		}
		valid := map[string]bool{
			"cpu": true, "gpu": true, "motherboard": true, "memory": true,
			"power_supply": true, "ssd": true, "hdd": true, "cooling": true, "case": true,
			"monitor": true, "keyboard": true, "mouse": true, "case_fan": true,
			"network_card": true, "expansion_card": true, "other": true,
		}
		for _, row := range legacy {
			if valid[row.GetString("kind")] {
				continue
			}
			var old map[string]any
			_ = row.UnmarshalJSONField("data", &old)
			category, _ := old["category"].(string)
			if category == "" {
				category = labels[row.GetString("kind")]
			}
			if category == "" {
				category = row.GetString("kind")
			}
			row.Set("kind", "other")
			row.Set("custom_kind", category)
			if row.GetString("remark") == "" {
				if note, ok := old["note"].(string); ok {
					row.Set("remark", note)
				}
			}
			if err := tx.Save(row); err != nil {
				return err
			}
		}

		articles, err := tx.FindCollectionByNameOrId("hardware_articles")
		if err != nil {
			return err
		}
		if field, ok := articles.Fields.GetByName("hardware_id").(*core.RelationField); ok {
			field.Required = false
		}
		if articles.Fields.GetByName("hardware_ids") == nil {
			hardwareCollection, err := tx.FindCollectionByNameOrId("hardware")
			if err != nil {
				return err
			}
			articles.Fields.Add(&core.RelationField{Name: "hardware_ids", CollectionId: hardwareCollection.Id, MaxSelect: 20, CascadeDelete: true})
		}
		if articles.Fields.GetByName("visibility") == nil {
			articles.Fields.Add(&core.SelectField{Name: "visibility", Values: []string{"public", "internal"}, MaxSelect: 1})
		}
		if !containsIndex(articles.Indexes, "idx_hardware_articles_visibility_created") {
			articles.Indexes = append(articles.Indexes, "CREATE INDEX idx_hardware_articles_visibility_created ON hardware_articles (visibility, published, created DESC, id DESC)")
		}
		return tx.Save(articles)
	})
}
