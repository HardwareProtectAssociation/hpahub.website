package main

import (
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/filesystem"
)

func bindTaskCommentRoutes(e *core.ServeEvent) {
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
	base := "/api/hpahub/projects/{id}/tasks/{task}/comments"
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
		rows, err := e.App.FindRecordsByFilter("project_task_comments", "task_id = {:task}", "created,id", 21, offset, dbx.Params{"task": task.Id})
		if err != nil {
			return e.InternalServerError("Unable to load comments.", err)
		}
		more := len(rows) > 20
		if more {
			rows = rows[:20]
		}
		items := make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			name := ""
			if author, err := e.App.FindRecordById("users", row.GetString("author_id")); err == nil {
				name = publicPersonName(author)
			}
			items = append(items, map[string]any{"id": row.Id, "author": name, "body": row.GetString("body"), "images": row.GetStringSlice("images"), "created": row.GetString("created")})
		}
		return e.JSON(200, map[string]any{"items": items, "hasMore": more, "nextOffset": offset + len(rows)})
	})
	e.Router.GET(base+"/{comment}/images/{file}", func(e *core.RequestEvent) error {
		_, task, err := getTask(e, false)
		if err != nil {
			return err
		}
		comment, err := e.App.FindRecordById("project_task_comments", e.Request.PathValue("comment"))
		if err != nil || comment.GetString("task_id") != task.Id {
			return e.NotFoundError("Not found.", nil)
		}
		return serveContentFile(e, comment, "images", e.Request.PathValue("file"))
	})
	e.Router.POST(base, func(e *core.RequestEvent) error {
		noCache(e)
		project, task, err := getTask(e, true)
		if err != nil {
			return err
		}
		e.Request.Body = http.MaxBytesReader(e.Response, e.Request.Body, 21<<20)
		if err := e.Request.ParseMultipartForm(21 << 20); err != nil {
			return e.BadRequestError("Invalid comment.", err)
		}
		defer e.Request.MultipartForm.RemoveAll()
		body := strings.TrimSpace(e.Request.FormValue("body"))
		uploads := e.Request.MultipartForm.File["images"]
		if utf8.RuneCountInString(body) > 20000 || len(uploads) > 4 || body == "" && len(uploads) == 0 {
			return e.BadRequestError("Invalid comment.", nil)
		}
		files := make([]*filesystem.File, 0, len(uploads))
		for _, header := range uploads {
			file, err := filesystem.NewFileFromMultipart(header)
			if err != nil {
				return e.BadRequestError("Invalid image.", err)
			}
			files = append(files, file)
		}
		var comment *core.Record
		err = e.App.RunInTransaction(func(tx core.App) error {
			latest, err := tx.FindRecordById("projects", project.Id)
			if err != nil || !projectCanView(tx, latest, e.Auth) || !projectWriter(tx, latest, e.Auth) {
				return e.ForbiddenError("Insufficient permissions.", nil)
			}
			current, err := tx.FindRecordById("project_tasks", task.Id)
			if err != nil || current.GetString("project_id") != project.Id || current.GetString("deleted_at") != "" {
				return e.NotFoundError("Not found.", nil)
			}
			viewer, linked, err := personalCenterOwner(tx, e.Auth)
			if err != nil || !linked {
				return e.ForbiddenError("Insufficient permissions.", nil)
			}
			collection, err := tx.FindCollectionByNameOrId("project_task_comments")
			if err != nil {
				return err
			}
			comment = core.NewRecord(collection)
			comment.Set("task_id", task.Id)
			comment.Set("author_id", viewer.Id)
			comment.Set("body", body)
			for _, file := range files {
				comment.Set("images+", file)
			}
			if err := tx.Save(comment); err != nil {
				return e.BadRequestError("Unable to save comment.", err)
			}
			return nil
		})
		if err != nil {
			return err
		}
		return e.JSON(200, map[string]any{"id": comment.Id})
	})
}
