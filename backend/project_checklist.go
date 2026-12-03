package main

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
)

func bindTaskChecklistRoutes(e *core.ServeEvent) {
	getTask := func(e *core.RequestEvent, write bool) (*core.Record, *core.Record, error) {
		project, err := findRecordByIdentityCode(e.App, "projects", e.Request.PathValue("id"))
		if err != nil || project.GetString("review_status") != "approved" || project.GetString("deleted_at") != "" || !projectCanView(e.App, project, e.Auth) {
			return nil, nil, e.NotFoundError("Not found.", nil)
		}
		if write && !projectWriter(e.App, project, e.Auth) || !write && !projectParticipant(e.App, project, e.Auth) {
			return nil, nil, e.ForbiddenError("Insufficient permissions.", nil)
		}
		task, err := e.App.FindRecordById("project_tasks", e.Request.PathValue("task"))
		if err != nil || task.GetString("project_id") != project.Id || task.GetString("deleted_at") != "" {
			return nil, nil, e.NotFoundError("Not found.", nil)
		}
		return project, task, nil
	}
	base := "/api/hpahub/projects/{id}/tasks/{task}/checklist"
	e.Router.GET(base, func(e *core.RequestEvent) error {
		noCache(e)
		_, task, err := getTask(e, false)
		if err != nil {
			return err
		}
		offset := 0
		if raw := e.Request.URL.Query().Get("offset"); raw != "" {
			offset, err = strconv.Atoi(raw)
			if err != nil || offset < 0 || offset%20 != 0 {
				return e.BadRequestError("Invalid offset.", nil)
			}
		}
		rows, err := e.App.FindRecordsByFilter("project_task_checklist", "task_id = {:task}", "created,id", 21, offset, dbx.Params{"task": task.Id})
		if err != nil {
			return e.InternalServerError("Unable to load checklist.", err)
		}
		more := len(rows) > 20
		if more {
			rows = rows[:20]
		}
		items := make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			items = append(items, map[string]any{"id": row.Id, "title": row.GetString("title"), "done": row.GetBool("done")})
		}
		return e.JSON(200, map[string]any{"items": items, "hasMore": more, "nextOffset": offset + len(rows)})
	})
	change := func(e *core.RequestEvent, method string) error {
		noCache(e)
		project, task, err := getTask(e, true)
		if err != nil {
			return err
		}
		var input struct {
			Title string `json:"title"`
			Done  *bool  `json:"done"`
		}
		if method != "delete" {
			if err := e.BindBody(&input); err != nil {
				return e.BadRequestError("Invalid item.", err)
			}
			input.Title = strings.TrimSpace(input.Title)
			if input.Title == "" || utf8.RuneCountInString(input.Title) > 500 || input.Done == nil {
				return e.BadRequestError("Invalid item.", nil)
			}
		}
		var item *core.Record
		err = e.App.RunInTransaction(func(tx core.App) error {
			latest, err := tx.FindRecordById("projects", project.Id)
			if err != nil || !projectCanView(tx, latest, e.Auth) || !projectWriter(tx, latest, e.Auth) {
				return e.ForbiddenError("Insufficient permissions.", nil)
			}
			current, err := tx.FindRecordById("project_tasks", task.Id)
			if err != nil || current.GetString("project_id") != project.Id || current.GetString("deleted_at") != "" {
				return e.NotFoundError("Not found.", nil)
			}
			if method == "create" {
				collection, err := tx.FindCollectionByNameOrId("project_task_checklist")
				if err != nil {
					return err
				}
				item = core.NewRecord(collection)
				item.Set("task_id", task.Id)
			} else {
				item, err = tx.FindRecordById("project_task_checklist", e.Request.PathValue("item"))
				if err != nil || item.GetString("task_id") != task.Id {
					return e.NotFoundError("Not found.", nil)
				}
			}
			if method == "delete" {
				return tx.Delete(item)
			}
			item.Set("title", input.Title)
			item.Set("done", *input.Done)
			return tx.Save(item)
		})
		if err != nil {
			return err
		}
		if method == "delete" {
			return e.JSON(200, map[string]any{"ok": true})
		}
		return e.JSON(200, map[string]any{"id": item.Id, "title": item.GetString("title"), "done": item.GetBool("done")})
	}
	e.Router.POST(base, func(e *core.RequestEvent) error { return change(e, "create") })
	e.Router.PATCH(base+"/{item}", func(e *core.RequestEvent) error { return change(e, "update") })
	e.Router.DELETE(base+"/{item}", func(e *core.RequestEvent) error { return change(e, "delete") })
}
