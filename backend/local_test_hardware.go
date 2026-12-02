package main

import (
	"database/sql"
	"errors"
	"os"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
)

// Seed only isolated local environments, without replacing existing category data.
func ensureLocalTestHardware(app core.App) error {
	if os.Getenv("HPA_LOCAL_TEST") != "1" {
		return nil
	}
	examples := map[string][3]string{
		"cpu": {"Ryzen 5 5600", "AMD", ""}, "gpu": {"GeForce RTX 3060", "NVIDIA", ""},
		"motherboard": {"TUF Gaming B550-PLUS", "ASUS", ""}, "memory": {"Vengeance LPX DDR4", "Corsair", ""},
		"power_supply": {"RM750x", "Corsair", ""}, "ssd": {"970 EVO Plus", "Samsung", ""},
		"hdd": {"BarraCuda 2TB", "Seagate", ""}, "cooling": {"Hyper 212", "Cooler Master", ""},
		"case": {"H510", "NZXT", ""}, "monitor": {"UltraSharp U2720Q", "Dell", ""},
		"keyboard": {"K380", "Logitech", ""}, "mouse": {"MX Master 3", "Logitech", ""},
		"case_fan": {"NF-A12x25", "Noctua", ""}, "network_card": {"Archer TX3000E", "TP-Link", ""},
		"expansion_card": {"Sound Blaster Audigy Fx", "Creative", ""}, "other": {"HD60 X", "Elgato", "采集卡"},
	}
	return app.RunInTransaction(func(tx core.App) error {
		collection, err := tx.FindCollectionByNameOrId("hardware")
		if err != nil {
			return err
		}
		for _, category := range hardwareCategories {
			_, err := tx.FindFirstRecordByFilter("hardware", "kind = {:kind}", dbx.Params{"kind": category.key})
			if err == nil {
				continue
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			example, ok := examples[category.key]
			if !ok {
				return errors.New("missing local hardware example: " + category.key)
			}
			record := core.NewRecord(collection)
			record.Set("kind", category.key)
			record.Set("name", example[0])
			record.Set("brand", example[1])
			record.Set("custom_kind", example[2])
			record.Set("is_public", true)
			record.Set("submitted_by", localTestUserID)
			if err := saveNewIdentifiedRecord(tx, record); err != nil {
				return err
			}
		}
		return nil
	})
}
