package main

import (
	"time"

	"github.com/pocketbase/pocketbase/core"
)

func bindLastLoginTracking(app core.App) {
	app.OnRecordAuthRequest("users").BindFunc(func(e *core.RecordAuthRequestEvent) error {
		if e.AuthMethod != core.MFAMethodPassword && e.AuthMethod != core.MFAMethodOAuth2 {
			return e.Next()
		}
		if err := e.Next(); err != nil {
			return err
		}

		record, err := e.App.FindRecordById("users", e.Record.Id)
		if err != nil {
			e.App.Logger().Error("load user after login", "user", e.Record.Id, "error", err)
			return nil
		}
		record.Set("last_login_at", time.Now().UTC())
		if err := e.App.Save(record); err != nil {
			e.App.Logger().Error("update last login time", "user", record.Id, "error", err)
		}
		return nil
	})
}
