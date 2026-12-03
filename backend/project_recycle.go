package main

import (
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
)

func purgeExpiredTasks(app core.App, now time.Time) error {
	cutoff := now.Add(-14 * 24 * time.Hour)
	cursor := ""
	for {
		rows, err := app.FindRecordsByFilter("project_tasks", `id > {:cursor} && deleted_at != "" && deleted_at <= {:cutoff}`, "id", 100, 0, dbx.Params{"cutoff": cutoff.UTC().Format("2006-01-02 15:04:05.000Z"), "cursor": cursor})
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		for _, row := range rows {
			cursor = row.Id
			if err := app.RunInTransaction(func(tx core.App) error {
				current, err := tx.FindRecordById("project_tasks", row.Id)
				if err != nil {
					return err
				}
				if current.GetString("deleted_at") == "" || current.GetDateTime("deleted_at").Time().After(cutoff) {
					return nil
				}
				for _, collection := range []string{"project_task_contributions", "task_xp_ballots"} {
					refs, err := tx.FindRecordsByFilter(collection, "task_id = {:task}", "", 1, 0, dbx.Params{"task": current.Id})
					if err != nil {
						return err
					}
					if len(refs) != 0 {
						return nil
					}
				}
				return tx.Delete(current)
			}); err != nil {
				return err
			}
		}
	}
}
