package main

import (
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/router"
)

var projectTaskStatuses = []string{"open", "in_progress", "submitted", "completed", "cancelled"}

func validProjectTaskStatus(status string) bool {
	for _, allowed := range projectTaskStatuses {
		if status == allowed {
			return true
		}
	}
	return false
}

func projectBoardStatusOrder(project *core.Record) []string {
	seen := map[string]bool{}
	order := make([]string, 0, len(projectTaskStatuses))
	for _, status := range project.GetStringSlice("board_status_order") {
		if validProjectTaskStatus(status) && !seen[status] {
			seen[status] = true
			order = append(order, status)
		}
	}
	for _, status := range projectTaskStatuses {
		if !seen[status] {
			order = append(order, status)
		}
	}
	return order
}

func projectCanView(app core.App, project, auth *core.Record) bool {
	if !project.GetBool("is_private") {
		return true
	}
	if auth == nil {
		return false
	}
	viewerID := auth.Id
	if auth.Collection().Name != "users" {
		if auth.Email() == "" {
			return false
		}
		member, err := app.FindAuthRecordByEmail("users", auth.Email())
		if err != nil {
			return false
		}
		viewerID = member.Id
	}
	if project.GetString("owner_user_id") == viewerID {
		return true
	}
	_, err := app.FindFirstRecordByFilter("project_members", `project_id = {:project} && user_id = {:user} && status = "active"`, dbx.Params{"project": project.Id, "user": viewerID})
	return err == nil
}

func projectWriter(app core.App, project *core.Record, auth *core.Record) bool {
	if project.GetString("execution_status") == "terminated" {
		return false
	}
	if auth == nil {
		return false
	}
	if auth.Collection().Name == "users" {
		latest, err := app.FindRecordById("users", auth.Id)
		if err != nil {
			return false
		}
		auth = latest
	}
	if !internalRole(auth) {
		return false
	}
	viewer, linked, err := personalCenterOwner(app, auth)
	if err != nil || !linked {
		return false
	}
	if canManageProject(app, project, viewer.Id) {
		return true
	}
	_, err = app.FindFirstRecordByFilter("project_permission_grants", `project_id = {:project} && user_id = {:user} && permission_code = "write" && revoked_at = ""`, dbx.Params{"project": project.Id, "user": viewer.Id})
	if err != nil {
		return false
	}
	_, err = app.FindFirstRecordByFilter("project_members", `project_id = {:project} && user_id = {:user} && status = "active"`, dbx.Params{"project": project.Id, "user": viewer.Id})
	return err == nil
}

func recalculateProjectStatus(tx core.App, projectID string) error {
	project, err := tx.FindRecordById("projects", projectID)
	if err != nil {
		return err
	}
	if project.GetString("execution_status") == "terminated" {
		return nil
	}
	status := "ongoing"
	if !project.GetBool("is_repeatable") {
		var allDone int
		if err := tx.DB().NewQuery(`SELECT CASE WHEN COUNT(*) > 0 AND SUM(CASE WHEN status NOT IN ('completed', 'cancelled') THEN 1 ELSE 0 END) = 0 THEN 1 ELSE 0 END
			FROM project_tasks WHERE project_id = {:project} AND deleted_at = ""`).Bind(dbx.Params{"project": projectID}).Row(&allDone); err != nil {
			return err
		}
		if allDone == 1 {
			status = "completed"
		}
	}
	if project.GetString("execution_status") == status {
		return nil
	}
	project.Set("execution_status", status)
	return tx.Save(project)
}

func projectParticipant(app core.App, project, auth *core.Record) bool {
	if auth == nil {
		return false
	}
	viewer, _, err := personalCenterOwner(app, auth)
	if err != nil || viewer == nil || viewer.Collection().Name != "users" {
		return false
	}
	if project.GetString("owner_user_id") == viewer.Id {
		return true
	}
	_, err = app.FindFirstRecordByFilter("project_members", `project_id = {:project} && user_id = {:user} && status = "active"`, dbx.Params{"project": project.Id, "user": viewer.Id})
	return err == nil
}

func projectCanComment(app core.App, project, auth *core.Record) bool {
	if auth == nil || project.GetString("execution_status") == "terminated" {
		return false
	}
	if auth.Collection().Name == "users" {
		var err error
		auth, err = app.FindRecordById("users", auth.Id)
		if err != nil {
			return false
		}
	}
	return projectParticipant(app, project, auth) || internalRole(auth)
}

func projectParticipantsPage(app core.App, project, viewer *core.Record, offset int) (map[string]any, error) {
	ownerID := project.GetString("owner_user_id")
	ownerIsMember := false
	if _, err := app.FindFirstRecordByFilter("project_members", `project_id = {:project} && user_id = {:user} && status = "active"`, dbx.Params{"project": project.Id, "user": ownerID}); err == nil {
		ownerIsMember = true
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	memberOffset := offset
	if !ownerIsMember && offset > 0 {
		memberOffset--
	}
	rows, err := app.FindRecordsByFilter("project_members", `project_id = {:project} && status = "active"`, "joined_at,id", 21, memberOffset, dbx.Params{"project": project.Id})
	if err != nil {
		return nil, err
	}
	items := make([]map[string]string, 0, 20)
	limit := 20
	ownerAdded := false
	if !ownerIsMember && offset == 0 {
		owner, err := app.FindRecordById("users", ownerID)
		if err != nil {
			return nil, err
		}
		ownerAdded = true
		items = append(items, projectParticipantCard(app, owner, project, viewer))
		limit--
	}
	more := len(rows) > limit
	if more {
		rows = rows[:limit]
	}
	for _, row := range rows {
		user, err := app.FindRecordById("users", row.GetString("user_id"))
		if err != nil {
			return nil, err
		}
		items = append(items, projectParticipantCard(app, user, project, viewer))
	}
	nextOffset := offset + len(rows)
	if ownerAdded {
		nextOffset++
	}
	return map[string]any{"items": items, "hasMore": more, "nextOffset": nextOffset}, nil
}

func projectParticipantCard(app core.App, user, project, viewer *core.Record) map[string]string {
	name := publicPersonName(user)
	hidden := profileSectionHidden(user, "projects") || profileSectionHiddenForViewer(app, user, "project:"+project.Id, viewer)
	if hidden {
		name = maskedText(name)
	}
	avatar := ""
	if !hidden && user.GetBool("profilePublic") && !profileSectionHidden(user, "avatar") && user.GetString("avatar") != "" {
		avatar = contentURL("members", user.Id, "avatar")
	}
	return map[string]string{"id": user.Id, "name": name, "avatarUrl": avatar}
}

func projectManager(app core.App, project, auth *core.Record) bool {
	if auth == nil {
		return false
	}
	viewer, linked, err := personalCenterOwner(app, auth)
	return err == nil && linked && canManageProject(app, project, viewer.Id)
}

func workspaceTaskData(task *core.Record) map[string]any {
	date := func(field string) string {
		if task.GetString(field) == "" {
			return ""
		}
		return task.GetDateTime(field).Time().Format("2006-01-02")
	}
	return map[string]any{"id": task.Id, "title": task.GetString("title"), "description": task.GetString("description"), "status": task.GetString("status"), "start": date("planned_start"), "end": date("planned_end"), "revision": task.GetInt("revision")}
}

func workspaceTaskAssignees(app core.App, project, task *core.Record, auth *core.Record) ([]map[string]string, error) {
	rows, err := app.FindRecordsByFilter("project_task_assignees", "task_id = {:task}", "created,id", 10, 0, dbx.Params{"task": task.Id})
	if err != nil {
		return nil, err
	}
	items := make([]map[string]string, 0, len(rows))
	for _, row := range rows {
		user, err := app.FindRecordById("users", row.GetString("user_id"))
		if err != nil {
			continue
		}
		name := publicPersonName(user)
		hidden := profileSectionHidden(user, "projects") || profileSectionHiddenForViewer(app, user, "project:"+project.Id, auth)
		if hidden {
			name = maskedText(name)
		}
		avatar := ""
		if !hidden && user.GetBool("profilePublic") && !profileSectionHidden(user, "avatar") && user.GetString("avatar") != "" {
			avatar = contentURL("members", user.Id, "avatar")
		}
		items = append(items, map[string]string{"id": user.Id, "name": name, "avatarUrl": avatar})
	}
	return items, nil
}

func workspaceTaskPayload(app core.App, project, task *core.Record, auth *core.Record) (map[string]any, error) {
	data := workspaceTaskData(task)
	data["borderColor"] = task.GetString("border_color")
	var predecessorCount int
	if err := app.DB().NewQuery(`SELECT COUNT(*) FROM project_task_dependencies WHERE task_id = {:task}`).Bind(dbx.Params{"task": task.Id}).Row(&predecessorCount); err != nil {
		return nil, err
	}
	data["hasPredecessors"] = predecessorCount > 0
	location, err := time.LoadLocation("Asia/Shanghai")
	if err == nil && task.GetString("planned_end") != "" && task.GetString("status") != "completed" && task.GetString("status") != "cancelled" {
		data["overdue"] = data["end"].(string) < time.Now().In(location).Format("2006-01-02")
	}
	if projectParticipant(app, project, auth) {
		assignees, err := workspaceTaskAssignees(app, project, task, auth)
		if err != nil {
			return nil, err
		}
		data["assignees"] = assignees
	} else {
		data["assignees"] = []map[string]string{}
	}
	return data, nil
}

func reorderProjectTask(tx core.App, project, task *core.Record, view, targetID, placement, status string) error {
	field := "board_position"
	if view == "gantt" {
		field = "gantt_position"
	} else if view != "board" {
		return errors.New("invalid task view")
	}
	if view == "board" && !validProjectTaskStatus(status) {
		return errors.New("invalid task status")
	}
	if placement != "before" && placement != "after" && placement != "end" {
		return errors.New("invalid task placement")
	}
	oldPosition := task.GetInt(field)
	oldStatus := task.GetString("status")
	group := `project_id = {:project} AND deleted_at = ""`
	params := dbx.Params{"project": project.Id, "source": oldPosition, "task": task.Id}
	if view == "board" {
		group += ` AND status = {:status}`
		params["status"] = oldStatus
	}
	if _, err := tx.DB().NewQuery(`UPDATE project_tasks SET ` + field + ` = ` + field + ` - 1 WHERE ` + group + ` AND ` + field + ` > {:source}`).Bind(params).Execute(); err != nil {
		return err
	}
	newStatus := oldStatus
	if view == "board" {
		newStatus = status
		if newStatus != oldStatus {
			if newStatus == "completed" {
				location, err := time.LoadLocation("Asia/Shanghai")
				if err != nil {
					return err
				}
				task.Set("completed_at", time.Now().In(location).Format("2006-01-02"))
			} else {
				task.Set("completed_at", "")
			}
		}
	}
	destination := `project_id = {:project} AND deleted_at = "" AND id != {:task}`
	destParams := dbx.Params{"project": project.Id, "task": task.Id}
	if view == "board" {
		destination += ` AND status = {:status}`
		destParams["status"] = newStatus
	}
	position := 0
	if placement == "end" {
		if err := tx.DB().NewQuery(`SELECT COALESCE(MAX(` + field + `), -1) + 1 FROM project_tasks WHERE ` + destination).Bind(destParams).Row(&position); err != nil {
			return err
		}
	} else {
		target, err := tx.FindRecordById("project_tasks", targetID)
		if err != nil || target.GetString("project_id") != project.Id || target.GetString("deleted_at") != "" || (view == "board" && target.GetString("status") != status) {
			return errors.New("invalid task target")
		}
		position = target.GetInt(field)
		if placement == "after" {
			position++
		}
	}
	destParams["position"] = position
	if _, err := tx.DB().NewQuery(`UPDATE project_tasks SET ` + field + ` = ` + field + ` + 1 WHERE ` + destination + ` AND ` + field + ` >= {:position}`).Bind(destParams).Execute(); err != nil {
		return err
	}
	if view == "board" {
		task.Set("status", newStatus)
	}
	task.Set(field, position)
	task.Set("revision", task.GetInt("revision")+1)
	return tx.Save(task)
}

func bindProjectWorkspaceRoutes(e *core.ServeEvent) {
	getProject := func(e *core.RequestEvent) (*core.Record, error) {
		project, err := findRecordByIdentityCode(e.App, "projects", e.Request.PathValue("id"))
		if err != nil || project.GetString("review_status") != "approved" || project.GetString("deleted_at") != "" || !projectCanView(e.App, project, e.Auth) {
			return nil, e.NotFoundError("Not found.", nil)
		}
		return project, nil
	}
	e.Router.GET("/api/hpahub/projects/{id}/tasks", func(e *core.RequestEvent) error {
		noCache(e)
		project, err := getProject(e)
		if err != nil {
			return err
		}
		offset := 0
		if raw := e.Request.URL.Query().Get("offset"); raw != "" {
			offset, err = strconv.Atoi(raw)
			if err != nil || offset < 0 || offset%20 != 0 {
				return e.BadRequestError("Invalid task offset.", nil)
			}
		}
		order := "board_position,id"
		if e.Request.URL.Query().Get("view") == "gantt" {
			order = "gantt_position,id"
		}
		rows, err := e.App.FindRecordsByFilter("project_tasks", "project_id = {:project} && deleted_at = \"\"", order, 21, offset, dbx.Params{"project": project.Id})
		if err != nil {
			return e.InternalServerError("Unable to load tasks.", err)
		}
		more := len(rows) > 20
		if more {
			rows = rows[:20]
		}
		items := make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			item, err := workspaceTaskPayload(e.App, project, row, e.Auth)
			if err != nil {
				return e.InternalServerError("Unable to load task assignees.", err)
			}
			delete(item, "description")
			var counts struct {
				Total int `db:"total"`
				Done  int `db:"done"`
			}
			if err := e.App.DB().NewQuery(`SELECT COUNT(*) AS total, COALESCE(SUM(done), 0) AS done FROM project_task_checklist WHERE task_id = {:task}`).Bind(dbx.Params{"task": row.Id}).One(&counts); err != nil {
				return e.InternalServerError("Unable to load checklist counts.", err)
			}
			item["checklistTotal"] = counts.Total
			item["checklistDone"] = counts.Done
			var commentCount int
			if err := e.App.DB().NewQuery(`SELECT COUNT(*) FROM project_task_comments WHERE task_id = {:task}`).Bind(dbx.Params{"task": row.Id}).Row(&commentCount); err != nil {
				return e.InternalServerError("Unable to load comment count.", err)
			}
			item["commentCount"] = commentCount
			items = append(items, item)
		}
		return e.JSON(200, map[string]any{"items": items, "hasMore": more, "nextOffset": offset + len(items), "boardStatusOrder": projectBoardStatusOrder(project), "canWrite": projectWriter(e.App, project, e.Auth), "canViewDetail": projectParticipant(e.App, project, e.Auth), "canManage": projectManager(e.App, project, e.Auth)})
	})
	e.Router.POST("/api/hpahub/projects/{id}/board-columns/order", func(e *core.RequestEvent) error {
		noCache(e)
		project, err := getProject(e)
		if err != nil {
			return err
		}
		if !projectWriter(e.App, project, e.Auth) {
			return e.ForbiddenError("Insufficient permissions.", nil)
		}
		var input struct {
			Order []string `json:"order"`
		}
		if err := e.BindBody(&input); err != nil || len(input.Order) != len(projectTaskStatuses) {
			return e.BadRequestError("Invalid board column order.", err)
		}
		seen := make(map[string]bool, len(input.Order))
		for _, status := range input.Order {
			if !validProjectTaskStatus(status) || seen[status] {
				return e.BadRequestError("Invalid board column order.", nil)
			}
			seen[status] = true
		}
		accessChanged := false
		if err := e.App.RunInTransaction(func(tx core.App) error {
			latest, err := tx.FindRecordById("projects", project.Id)
			if err != nil {
				return err
			}
			if latest.GetString("review_status") != "approved" || latest.GetString("deleted_at") != "" || !projectWriter(tx, latest, e.Auth) {
				accessChanged = true
				return errors.New("project access changed")
			}
			latest.Set("board_status_order", input.Order)
			return tx.Save(latest)
		}); err != nil {
			if accessChanged {
				return e.ForbiddenError("Insufficient permissions.", err)
			}
			return e.InternalServerError("Unable to save board column order.", err)
		}
		return e.JSON(200, map[string]any{"order": input.Order})
	})
	participantsRoute := func(requireParticipant bool) func(*core.RequestEvent) error {
		return func(e *core.RequestEvent) error {
			noCache(e)
			project, err := getProject(e)
			if err != nil {
				return err
			}
			if requireParticipant && !projectParticipant(e.App, project, e.Auth) {
				return e.ForbiddenError("Insufficient permissions.", nil)
			}
			offset := 0
			if raw := e.Request.URL.Query().Get("offset"); raw != "" {
				offset, err = strconv.Atoi(raw)
				if err != nil || offset < 0 || offset%20 != 0 {
					return e.BadRequestError("Invalid participant offset.", nil)
				}
			}
			page, err := projectParticipantsPage(e.App, project, e.Auth, offset)
			if err != nil {
				return e.InternalServerError("Unable to load participants.", err)
			}
			return e.JSON(200, page)
		}
	}
	e.Router.GET("/api/hpahub/projects/{id}/participants", participantsRoute(true))
	e.Router.GET("/api/hpahub/projects/{id}/public-participants", participantsRoute(false))
	e.Router.POST("/api/hpahub/projects/{id}/tasks/{task}/position", func(e *core.RequestEvent) error {
		noCache(e)
		project, err := getProject(e)
		if err != nil {
			return err
		}
		if !projectWriter(e.App, project, e.Auth) {
			return e.ForbiddenError("Insufficient permissions.", nil)
		}
		var input struct {
			View      string `json:"view"`
			TargetID  string `json:"targetId"`
			Placement string `json:"placement"`
			Status    string `json:"status"`
		}
		if err := e.BindBody(&input); err != nil {
			return e.BadRequestError("Invalid task position.", err)
		}
		err = e.App.RunInTransaction(func(tx core.App) error {
			latest, err := tx.FindRecordById("projects", project.Id)
			if err != nil || !projectCanView(tx, latest, e.Auth) || !projectWriter(tx, latest, e.Auth) {
				return e.ForbiddenError("Insufficient permissions.", nil)
			}
			task, err := tx.FindRecordById("project_tasks", e.Request.PathValue("task"))
			if err != nil || task.GetString("project_id") != project.Id || task.GetString("deleted_at") != "" {
				return e.NotFoundError("Not found.", nil)
			}
			statusChanged := input.View == "board" && task.GetString("status") != input.Status
			if err := reorderProjectTask(tx, latest, task, input.View, input.TargetID, input.Placement, input.Status); err != nil {
				return err
			}
			if statusChanged {
				location, err := time.LoadLocation("Asia/Shanghai")
				if err != nil {
					return err
				}
				today, err := time.Parse("2006-01-02", time.Now().In(location).Format("2006-01-02"))
				if err != nil {
					return err
				}
				if err := updateProjectSchedule(tx, project.Id, task.Id, today); err != nil {
					return err
				}
			}
			return recalculateProjectStatus(tx, project.Id)
		})
		if err != nil {
			return e.BadRequestError("Unable to move task.", err)
		}
		return e.JSON(200, map[string]any{"ok": true})
	})
	e.Router.PATCH("/api/hpahub/projects/{id}/tasks/{task}/schedule", func(e *core.RequestEvent) error {
		noCache(e)
		project, err := getProject(e)
		if err != nil {
			return err
		}
		if !projectWriter(e.App, project, e.Auth) {
			return e.ForbiddenError("Insufficient permissions.", nil)
		}
		var input struct {
			Start    string `json:"start"`
			End      string `json:"end"`
			Revision *int   `json:"revision"`
		}
		if err := e.BindBody(&input); err != nil || input.Revision == nil || input.Start == "" || input.End == "" {
			return e.BadRequestError("Invalid task schedule.", nil)
		}
		start, startErr := time.Parse("2006-01-02", input.Start)
		end, endErr := time.Parse("2006-01-02", input.End)
		if startErr != nil || endErr != nil || end.Before(start) {
			return e.BadRequestError("Invalid task schedule.", nil)
		}
		err = e.App.RunInTransaction(func(tx core.App) error {
			latest, err := tx.FindRecordById("projects", project.Id)
			if err != nil || !projectCanView(tx, latest, e.Auth) || !projectWriter(tx, latest, e.Auth) {
				return e.ForbiddenError("Insufficient permissions.", nil)
			}
			task, err := tx.FindRecordById("project_tasks", e.Request.PathValue("task"))
			if err != nil || task.GetString("project_id") != project.Id || task.GetString("deleted_at") != "" {
				return e.NotFoundError("Not found.", nil)
			}
			if task.GetInt("revision") != *input.Revision {
				return router.NewApiError(409, "Task has changed.", nil)
			}
			if input.Start != task.GetDateTime("planned_start").Time().Format("2006-01-02") {
				predecessors, err := tx.FindRecordsByFilter("project_task_dependencies", "task_id = {:task}", "id", 1, 0, dbx.Params{"task": task.Id})
				if err != nil {
					return err
				}
				if len(predecessors) > 0 {
					return e.BadRequestError("Start date is controlled by predecessors.", nil)
				}
			}
			task.Set("planned_start", input.Start)
			task.Set("planned_end", input.End)
			task.Set("revision", task.GetInt("revision")+1)
			if err := tx.Save(task); err != nil {
				return e.BadRequestError("Unable to update task schedule.", err)
			}
			location, err := time.LoadLocation("Asia/Shanghai")
			if err != nil {
				return err
			}
			today, err := time.Parse("2006-01-02", time.Now().In(location).Format("2006-01-02"))
			if err != nil {
				return err
			}
			if err := updateProjectSchedule(tx, project.Id, task.Id, today); err != nil {
				return err
			}
			return recalculateProjectStatus(tx, project.Id)
		})
		if err != nil {
			return err
		}
		return e.JSON(200, map[string]any{"ok": true})
	})
	e.Router.GET("/api/hpahub/projects/{id}/tasks/{task}", func(e *core.RequestEvent) error {
		noCache(e)
		project, err := getProject(e)
		if err != nil {
			return err
		}
		if !projectParticipant(e.App, project, e.Auth) {
			return e.ForbiddenError("Insufficient permissions.", nil)
		}
		task, err := e.App.FindRecordById("project_tasks", e.Request.PathValue("task"))
		if err != nil || task.GetString("project_id") != project.Id || task.GetString("deleted_at") != "" {
			return e.NotFoundError("Not found.", nil)
		}
		data, err := workspaceTaskPayload(e.App, project, task, e.Auth)
		if err != nil {
			return e.InternalServerError("Unable to load task assignees.", err)
		}
		return e.JSON(200, data)
	})
	save := func(e *core.RequestEvent, create bool) error {
		noCache(e)
		project, err := getProject(e)
		if err != nil {
			return err
		}
		if !projectWriter(e.App, project, e.Auth) {
			return e.ForbiddenError("Insufficient permissions.", nil)
		}
		var input struct {
			Title       string    `json:"title"`
			Description string    `json:"description"`
			Status      string    `json:"status"`
			Start       string    `json:"start"`
			End         string    `json:"end"`
			Duration    *int      `json:"duration"`
			Revision    *int      `json:"revision"`
			Assignees   *[]string `json:"assignees"`
			BorderColor string    `json:"borderColor"`
		}
		if err := e.BindBody(&input); err != nil {
			return e.BadRequestError("Invalid task.", err)
		}
		input.Title = strings.TrimSpace(input.Title)
		input.Description = strings.TrimSpace(input.Description)
		if input.Title == "" || utf8.RuneCountInString(input.Title) > 160 || utf8.RuneCountInString(input.Description) > 20000 {
			return e.BadRequestError("Invalid task.", nil)
		}
		if !validProjectTaskStatus(input.Status) {
			return e.BadRequestError("Invalid task status.", nil)
		}
		if input.BorderColor != "" && input.BorderColor != "red" && input.BorderColor != "orange" && input.BorderColor != "yellow" && input.BorderColor != "green" && input.BorderColor != "blue" && input.BorderColor != "purple" {
			return e.BadRequestError("Invalid task border color.", nil)
		}
		if input.Assignees != nil && len(*input.Assignees) > 10 {
			return e.BadRequestError("Too many task assignees.", nil)
		}
		for _, date := range []string{input.Start, input.End} {
			if date != "" {
				if _, err := time.Parse("2006-01-02", date); err != nil {
					return e.BadRequestError("Invalid task date.", nil)
				}
			}
		}
		if input.Duration != nil {
			if *input.Duration < 1 || *input.Duration > 365000 {
				return e.BadRequestError("Invalid task duration.", nil)
			}
			if input.Start == "" && input.End == "" {
				return e.BadRequestError("A date is required with duration.", nil)
			}
			if input.Start != "" {
				start, _ := time.Parse("2006-01-02", input.Start)
				end := start.AddDate(0, 0, *input.Duration-1).Format("2006-01-02")
				if input.End != "" && input.End != end {
					return e.BadRequestError("Inconsistent task duration.", nil)
				}
				input.End = end
			} else {
				end, _ := time.Parse("2006-01-02", input.End)
				input.Start = end.AddDate(0, 0, 1-*input.Duration).Format("2006-01-02")
			}
		}
		for _, date := range []string{input.Start, input.End} {
			if date != "" {
				if _, err := time.Parse("2006-01-02", date); err != nil {
					return e.BadRequestError("Invalid task date.", nil)
				}
			}
		}
		if input.Start != "" && input.End != "" && input.Start > input.End {
			return e.BadRequestError("Invalid task date.", nil)
		}
		var task *core.Record
		err = e.App.RunInTransaction(func(tx core.App) error {
			latest, err := tx.FindRecordById("projects", project.Id)
			if err != nil || !projectCanView(tx, latest, e.Auth) || !projectWriter(tx, latest, e.Auth) {
				return e.ForbiddenError("Insufficient permissions.", nil)
			}
			if create {
				collection, err := tx.FindCollectionByNameOrId("project_tasks")
				if err != nil {
					return e.InternalServerError("Unable to create task.", err)
				}
				task = core.NewRecord(collection)
				task.Set("project_id", project.Id)
				var boardPosition, ganttPosition int
				if err := tx.DB().NewQuery(`SELECT COALESCE(MAX(board_position), -1) + 1 FROM project_tasks WHERE project_id = {:project} AND status = {:status} AND deleted_at = ""`).Bind(dbx.Params{"project": project.Id, "status": input.Status}).Row(&boardPosition); err != nil {
					return err
				}
				if err := tx.DB().NewQuery(`SELECT COALESCE(MAX(gantt_position), -1) + 1 FROM project_tasks WHERE project_id = {:project} AND deleted_at = ""`).Bind(dbx.Params{"project": project.Id}).Row(&ganttPosition); err != nil {
					return err
				}
				task.Set("board_position", boardPosition)
				task.Set("gantt_position", ganttPosition)
				viewer, _, err := personalCenterOwner(tx, e.Auth)
				if err != nil {
					return e.InternalServerError("Unable to load member.", err)
				}
				task.Set("creator_user_id", viewer.Id)
			} else {
				task, err = tx.FindRecordById("project_tasks", e.Request.PathValue("task"))
				if err != nil || task.GetString("project_id") != project.Id || task.GetString("deleted_at") != "" {
					return e.NotFoundError("Not found.", nil)
				}
				if input.Revision == nil || *input.Revision != task.GetInt("revision") {
					return router.NewApiError(409, "Task has changed.", nil)
				}
				dependencies, err := tx.FindRecordsByFilter("project_task_dependencies", "task_id = {:task}", "", 1, 0, dbx.Params{"task": task.Id})
				if err != nil {
					return err
				}
				if len(dependencies) > 0 && input.Start != task.GetDateTime("planned_start").Time().Format("2006-01-02") {
					return e.BadRequestError("Start date is controlled by predecessors.", nil)
				}
				if task.GetString("status") != input.Status {
					var boardPosition int
					if err := tx.DB().NewQuery(`SELECT COALESCE(MAX(board_position), -1) + 1 FROM project_tasks WHERE project_id = {:project} AND status = {:status} AND deleted_at = ""`).Bind(dbx.Params{"project": project.Id, "status": input.Status}).Row(&boardPosition); err != nil {
						return err
					}
					task.Set("board_position", boardPosition)
				}
			}
			if input.Status == "completed" && task.GetString("status") != "completed" {
				location, err := time.LoadLocation("Asia/Shanghai")
				if err != nil {
					return err
				}
				task.Set("completed_at", time.Now().In(location).Format("2006-01-02"))
			} else if input.Status != "completed" {
				task.Set("completed_at", "")
			}
			task.Set("title", input.Title)
			task.Set("description", input.Description)
			task.Set("status", input.Status)
			task.Set("planned_start", input.Start)
			task.Set("planned_end", input.End)
			task.Set("border_color", input.BorderColor)
			task.Set("revision", task.GetInt("revision")+1)
			if err := tx.Save(task); err != nil {
				return e.BadRequestError("Unable to save task.", err)
			}
			if input.Assignees != nil {
				assignments, err := tx.FindRecordsByFilter("project_task_assignees", "task_id = {:task}", "id", 20, 0, dbx.Params{"task": task.Id})
				if err != nil {
					return err
				}
				for _, assignment := range assignments {
					if err := tx.Delete(assignment); err != nil {
						return err
					}
				}
				seen := map[string]bool{}
				for _, userID := range *input.Assignees {
					if seen[userID] {
						continue
					}
					seen[userID] = true
					_, err := tx.FindFirstRecordByFilter("project_members", `project_id = {:project} && user_id = {:user} && status = "active"`, dbx.Params{"project": project.Id, "user": userID})
					if err != nil && userID != project.GetString("owner_user_id") {
						return e.BadRequestError("Assignees must be active project members.", nil)
					}
					user, err := tx.FindRecordById("users", userID)
					if err != nil {
						return e.BadRequestError("Invalid task assignee.", nil)
					}
					collection, err := tx.FindCollectionByNameOrId("project_task_assignees")
					if err != nil {
						return err
					}
					assignment := core.NewRecord(collection)
					assignment.Set("task_id", task.Id)
					assignment.Set("user_id", user.Id)
					if err := tx.Save(assignment); err != nil {
						return err
					}
				}
			}
			location, err := time.LoadLocation("Asia/Shanghai")
			if err != nil {
				return err
			}
			today, err := time.Parse("2006-01-02", time.Now().In(location).Format("2006-01-02"))
			if err != nil {
				return err
			}
			if err := updateProjectSchedule(tx, project.Id, task.Id, today); err != nil {
				return e.BadRequestError("Unable to schedule tasks.", err)
			}
			task, err = tx.FindRecordById("project_tasks", task.Id)
			if err != nil {
				return err
			}
			return recalculateProjectStatus(tx, project.Id)
		})
		if err != nil {
			return err
		}
		data, err := workspaceTaskPayload(e.App, project, task, e.Auth)
		if err != nil {
			return e.InternalServerError("Unable to load task assignees.", err)
		}
		return e.JSON(200, data)
	}
	e.Router.POST("/api/hpahub/projects/{id}/tasks", func(e *core.RequestEvent) error { return save(e, true) })
	e.Router.PATCH("/api/hpahub/projects/{id}/tasks/{task}", func(e *core.RequestEvent) error { return save(e, false) })
	e.Router.GET("/api/hpahub/projects/{id}/deleted-tasks", func(e *core.RequestEvent) error {
		noCache(e)
		project, err := getProject(e)
		if err != nil {
			return err
		}
		if e.Auth == nil {
			return e.ForbiddenError("Insufficient permissions.", nil)
		}
		viewer, linked, err := personalCenterOwner(e.App, e.Auth)
		if err != nil || !linked || !canManageProject(e.App, project, viewer.Id) {
			return e.ForbiddenError("Insufficient permissions.", nil)
		}
		offset := 0
		if raw := e.Request.URL.Query().Get("offset"); raw != "" {
			offset, err = strconv.Atoi(raw)
			if err != nil || offset < 0 || offset%20 != 0 {
				return e.BadRequestError("Invalid offset.", nil)
			}
		}
		cutoff := time.Now().Add(-14 * 24 * time.Hour).UTC().Format("2006-01-02 15:04:05.000Z")
		rows, err := e.App.FindRecordsByFilter("project_tasks", `project_id = {:project} && deleted_at != "" && deleted_at > {:cutoff}`, "-deleted_at,-id", 21, offset, dbx.Params{"project": project.Id, "cutoff": cutoff})
		if err != nil {
			return e.InternalServerError("Unable to load deleted tasks.", err)
		}
		more := len(rows) > 20
		if more {
			rows = rows[:20]
		}
		items := make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			items = append(items, map[string]any{"id": row.Id, "title": row.GetString("title"), "deletedAt": row.GetString("deleted_at")})
		}
		return e.JSON(200, map[string]any{"items": items, "hasMore": more, "nextOffset": offset + len(rows)})
	})
	e.Router.DELETE("/api/hpahub/projects/{id}/tasks/{task}", func(e *core.RequestEvent) error {
		noCache(e)
		project, err := getProject(e)
		if err != nil {
			return err
		}
		if !projectWriter(e.App, project, e.Auth) {
			return e.ForbiddenError("Insufficient permissions.", nil)
		}
		err = e.App.RunInTransaction(func(tx core.App) error {
			latest, err := tx.FindRecordById("projects", project.Id)
			if err != nil || !projectCanView(tx, latest, e.Auth) || !projectWriter(tx, latest, e.Auth) {
				return e.ForbiddenError("Insufficient permissions.", nil)
			}
			task, err := tx.FindRecordById("project_tasks", e.Request.PathValue("task"))
			if err != nil || task.GetString("project_id") != project.Id || task.GetString("deleted_at") != "" {
				return e.NotFoundError("Not found.", nil)
			}
			for {
				rows, err := tx.FindRecordsByFilter("project_task_dependencies", "task_id = {:id} || predecessor_id = {:id}", "id", 100, 0, dbx.Params{"id": task.Id})
				if err != nil {
					return err
				}
				for _, row := range rows {
					if row.GetString("predecessor_id") == task.Id {
						successor, err := tx.FindRecordById("project_tasks", row.GetString("task_id"))
						if err != nil {
							return err
						}
						successor.Set("revision", successor.GetInt("revision")+1)
						if err := tx.Save(successor); err != nil {
							return err
						}
					}
					if err := tx.Delete(row); err != nil {
						return err
					}
				}
				if len(rows) < 100 {
					break
				}
			}
			task.Set("deleted_at", time.Now())
			task.Set("revision", task.GetInt("revision")+1)
			if err := tx.Save(task); err != nil {
				return err
			}
			return recalculateProjectStatus(tx, project.Id)
		})
		if err != nil {
			return err
		}
		return e.JSON(200, map[string]any{"ok": true})
	})
	e.Router.POST("/api/hpahub/projects/{id}/tasks/{task}/restore", func(e *core.RequestEvent) error {
		noCache(e)
		project, err := getProject(e)
		if err != nil {
			return err
		}
		if e.Auth == nil {
			return e.ForbiddenError("Insufficient permissions.", nil)
		}
		viewer, linked, err := personalCenterOwner(e.App, e.Auth)
		if err != nil || !linked || !canManageProject(e.App, project, viewer.Id) {
			return e.ForbiddenError("Insufficient permissions.", nil)
		}
		err = e.App.RunInTransaction(func(tx core.App) error {
			latest, err := tx.FindRecordById("projects", project.Id)
			if err != nil || !projectCanView(tx, latest, e.Auth) || !canManageProject(tx, latest, viewer.Id) {
				return e.ForbiddenError("Insufficient permissions.", nil)
			}
			task, err := tx.FindRecordById("project_tasks", e.Request.PathValue("task"))
			if err != nil || task.GetString("project_id") != project.Id || task.GetString("deleted_at") == "" || !task.GetDateTime("deleted_at").Time().Add(14*24*time.Hour).After(time.Now()) {
				return e.NotFoundError("Not found.", nil)
			}
			task.Set("deleted_at", "")
			task.Set("revision", task.GetInt("revision")+1)
			if err := tx.Save(task); err != nil {
				return err
			}
			return recalculateProjectStatus(tx, project.Id)
		})
		if err != nil {
			return err
		}
		return e.JSON(200, map[string]any{"ok": true})
	})
	e.Router.GET("/api/hpahub/projects/{id}/tasks/{task}/predecessors", func(e *core.RequestEvent) error {
		noCache(e)
		project, err := getProject(e)
		if err != nil {
			return err
		}
		if !projectParticipant(e.App, project, e.Auth) {
			return e.ForbiddenError("Insufficient permissions.", nil)
		}
		task, err := e.App.FindRecordById("project_tasks", e.Request.PathValue("task"))
		if err != nil || task.GetString("project_id") != project.Id || task.GetString("deleted_at") != "" {
			return e.NotFoundError("Not found.", nil)
		}
		offset := 0
		if raw := e.Request.URL.Query().Get("offset"); raw != "" {
			offset, err = strconv.Atoi(raw)
			if err != nil || offset < 0 || offset%20 != 0 {
				return e.BadRequestError("Invalid offset.", nil)
			}
		}
		rows, err := e.App.FindRecordsByFilter("project_task_dependencies", "task_id = {:task}", "created,id", 21, offset, dbx.Params{"task": task.Id})
		if err != nil {
			return e.InternalServerError("Unable to load predecessors.", err)
		}
		more := len(rows) > 20
		if more {
			rows = rows[:20]
		}
		items := make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			predecessor, err := e.App.FindRecordById("project_tasks", row.GetString("predecessor_id"))
			if err != nil || predecessor.GetString("project_id") != project.Id {
				continue
			}
			items = append(items, map[string]any{"id": predecessor.Id, "title": predecessor.GetString("title")})
		}
		return e.JSON(200, map[string]any{"items": items, "hasMore": more, "nextOffset": offset + len(rows)})
	})
	e.Router.DELETE("/api/hpahub/projects/{id}/tasks/{task}/predecessors/{predecessor}", func(e *core.RequestEvent) error {
		noCache(e)
		project, err := getProject(e)
		if err != nil {
			return err
		}
		if !projectWriter(e.App, project, e.Auth) {
			return e.ForbiddenError("Insufficient permissions.", nil)
		}
		err = e.App.RunInTransaction(func(tx core.App) error {
			latest, err := tx.FindRecordById("projects", project.Id)
			if err != nil || !projectCanView(tx, latest, e.Auth) || !projectWriter(tx, latest, e.Auth) {
				return e.ForbiddenError("Insufficient permissions.", nil)
			}
			task, err := tx.FindRecordById("project_tasks", e.Request.PathValue("task"))
			if err != nil || task.GetString("project_id") != project.Id || task.GetString("deleted_at") != "" {
				return e.NotFoundError("Not found.", nil)
			}
			dependency, err := tx.FindFirstRecordByFilter("project_task_dependencies", "task_id = {:task} && predecessor_id = {:predecessor}", dbx.Params{"task": task.Id, "predecessor": e.Request.PathValue("predecessor")})
			if err != nil {
				return e.NotFoundError("Not found.", nil)
			}
			if err := tx.Delete(dependency); err != nil {
				return err
			}
			task.Set("revision", task.GetInt("revision")+1)
			if err := tx.Save(task); err != nil {
				return err
			}
			location, err := time.LoadLocation("Asia/Shanghai")
			if err != nil {
				return err
			}
			today, err := time.Parse("2006-01-02", time.Now().In(location).Format("2006-01-02"))
			if err != nil {
				return err
			}
			if err := updateProjectSchedule(tx, project.Id, task.Id, today); err != nil {
				return e.BadRequestError("Unable to schedule tasks.", err)
			}
			return nil
		})
		if err != nil {
			return err
		}
		return e.JSON(200, map[string]any{"ok": true})
	})
	e.Router.POST("/api/hpahub/projects/{id}/tasks/{task}/predecessors/{predecessor}", func(e *core.RequestEvent) error {
		noCache(e)
		project, err := getProject(e)
		if err != nil {
			return err
		}
		if !projectWriter(e.App, project, e.Auth) {
			return e.ForbiddenError("Insufficient permissions.", nil)
		}
		err = e.App.RunInTransaction(func(tx core.App) error {
			latest, err := tx.FindRecordById("projects", project.Id)
			if err != nil || !projectCanView(tx, latest, e.Auth) || !projectWriter(tx, latest, e.Auth) {
				return e.ForbiddenError("Insufficient permissions.", nil)
			}
			task, err := tx.FindRecordById("project_tasks", e.Request.PathValue("task"))
			if err != nil || task.GetString("project_id") != project.Id || task.GetString("deleted_at") != "" {
				return e.NotFoundError("Not found.", nil)
			}
			predecessor, err := tx.FindRecordById("project_tasks", e.Request.PathValue("predecessor"))
			if err != nil || predecessor.GetString("project_id") != project.Id || predecessor.GetString("deleted_at") != "" || predecessor.Id == task.Id {
				return e.BadRequestError("Invalid predecessor.", nil)
			}
			if predecessor.GetString("planned_end") == "" && predecessor.GetString("completed_at") == "" {
				return e.BadRequestError("Predecessor requires an end date.", nil)
			}
			collection, err := tx.FindCollectionByNameOrId("project_task_dependencies")
			if err != nil {
				return err
			}
			dependency := core.NewRecord(collection)
			dependency.Set("task_id", task.Id)
			dependency.Set("predecessor_id", predecessor.Id)
			if err := tx.Save(dependency); err != nil {
				return e.BadRequestError("Unable to add predecessor.", err)
			}
			task.Set("revision", task.GetInt("revision")+1)
			if err := tx.Save(task); err != nil {
				return err
			}
			location, err := time.LoadLocation("Asia/Shanghai")
			if err != nil {
				return err
			}
			today, err := time.Parse("2006-01-02", time.Now().In(location).Format("2006-01-02"))
			if err != nil {
				return err
			}
			if err := updateProjectSchedule(tx, project.Id, task.Id, today); err != nil {
				return e.BadRequestError("Unable to schedule tasks.", err)
			}
			return nil
		})
		if err != nil {
			return err
		}
		return e.JSON(200, map[string]any{"ok": true})
	})
	e.Router.GET("/api/hpahub/projects/{id}/requests", func(e *core.RequestEvent) error {
		noCache(e)
		project, err := getProject(e)
		if err != nil {
			return err
		}
		offset := 0
		if raw := e.Request.URL.Query().Get("offset"); raw != "" {
			offset, err = strconv.Atoi(raw)
			if err != nil || offset < 0 || offset%20 != 0 {
				return e.BadRequestError("Invalid request offset.", nil)
			}
		}
		rows, err := e.App.FindRecordsByFilter("project_resource_requests", "project_id = {:project}", "-created,-id", 21, offset, dbx.Params{"project": project.Id})
		if err != nil {
			return e.InternalServerError("Unable to load requests.", err)
		}
		more := len(rows) > 20
		if more {
			rows = rows[:20]
		}
		items := make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			closedBy := ""
			if id := row.GetString("closed_by"); id != "" {
				if user, err := e.App.FindRecordById("users", id); err == nil {
					closedBy = publicPersonName(user)
				}
			}
			items = append(items, map[string]any{"id": row.Id, "title": row.GetString("title"), "description": row.GetString("description"), "status": row.GetString("status"), "created": row.GetString("created"), "closeReason": row.GetString("close_reason"), "closedBy": closedBy, "closedAt": row.GetString("closed_at")})
		}
		return e.JSON(200, map[string]any{"items": items, "hasMore": more, "nextOffset": offset + len(items), "canWrite": projectWriter(e.App, project, e.Auth)})
	})
	requestComments := func(e *core.RequestEvent, create bool) error {
		noCache(e)
		project, err := getProject(e)
		if err != nil {
			return err
		}
		request, err := e.App.FindRecordById("project_resource_requests", e.Request.PathValue("request"))
		if err != nil || request.GetString("project_id") != project.Id {
			return e.NotFoundError("Not found.", nil)
		}
		canComment := projectCanComment(e.App, project, e.Auth)
		if create {
			if !canComment {
				return e.ForbiddenError("Insufficient permissions.", nil)
			}
			var input struct {
				Body string `json:"body"`
			}
			if err := e.BindBody(&input); err != nil {
				return e.BadRequestError("Invalid comment.", err)
			}
			input.Body = strings.TrimSpace(input.Body)
			if input.Body == "" || utf8.RuneCountInString(input.Body) > 20000 {
				return e.BadRequestError("Invalid comment.", nil)
			}
			var created map[string]any
			err = e.App.RunInTransaction(func(tx core.App) error {
				latest, err := tx.FindRecordById("projects", project.Id)
				if err != nil || !projectCanView(tx, latest, e.Auth) || !projectCanComment(tx, latest, e.Auth) {
					return e.ForbiddenError("Insufficient permissions.", nil)
				}
				if _, err := tx.FindRecordById("project_resource_requests", request.Id); err != nil {
					return e.NotFoundError("Not found.", nil)
				}
				viewer, _, err := personalCenterOwner(tx, e.Auth)
				if err != nil || viewer == nil || viewer.Collection().Name != "users" {
					return e.ForbiddenError("Insufficient permissions.", nil)
				}
				collection, err := tx.FindCollectionByNameOrId("project_request_comments")
				if err != nil {
					return err
				}
				comment := core.NewRecord(collection)
				comment.Set("request_id", request.Id)
				comment.Set("author_id", viewer.Id)
				comment.Set("body", input.Body)
				if err := tx.Save(comment); err != nil {
					return err
				}
				created = map[string]any{"id": comment.Id, "author": publicPersonName(viewer), "body": comment.GetString("body"), "created": comment.GetString("created")}
				return nil
			})
			if err != nil {
				return err
			}
			return e.JSON(200, created)
		}
		offset := 0
		if raw := e.Request.URL.Query().Get("offset"); raw != "" {
			offset, err = strconv.Atoi(raw)
			if err != nil || offset < 0 || offset%20 != 0 {
				return e.BadRequestError("Invalid comment offset.", nil)
			}
		}
		rows, err := e.App.FindRecordsByFilter("project_request_comments", "request_id = {:request}", "created,id", 21, offset, dbx.Params{"request": request.Id})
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
			items = append(items, map[string]any{"id": row.Id, "author": name, "body": row.GetString("body"), "created": row.GetString("created")})
		}
		return e.JSON(200, map[string]any{"items": items, "hasMore": more, "nextOffset": offset + len(rows), "canComment": canComment})
	}
	e.Router.GET("/api/hpahub/projects/{id}/requests/{request}/comments", func(e *core.RequestEvent) error { return requestComments(e, false) })
	e.Router.POST("/api/hpahub/projects/{id}/requests/{request}/comments", func(e *core.RequestEvent) error { return requestComments(e, true) })
	e.Router.POST("/api/hpahub/projects/{id}/requests", func(e *core.RequestEvent) error {
		noCache(e)
		project, err := getProject(e)
		if err != nil {
			return err
		}
		if !projectWriter(e.App, project, e.Auth) {
			return e.ForbiddenError("Insufficient permissions.", nil)
		}
		var input struct {
			Title       string `json:"title"`
			Description string `json:"description"`
		}
		if err := e.BindBody(&input); err != nil {
			return e.BadRequestError("Invalid request.", err)
		}
		input.Title = strings.TrimSpace(input.Title)
		input.Description = strings.TrimSpace(input.Description)
		if input.Title == "" || utf8.RuneCountInString(input.Title) > 160 || input.Description == "" || utf8.RuneCountInString(input.Description) > 20000 {
			return e.BadRequestError("Invalid request.", nil)
		}
		var item *core.Record
		err = e.App.RunInTransaction(func(tx core.App) error {
			latest, err := tx.FindRecordById("projects", project.Id)
			if err != nil || !projectCanView(tx, latest, e.Auth) || !projectWriter(tx, latest, e.Auth) {
				return e.ForbiddenError("Insufficient permissions.", nil)
			}
			collection, err := tx.FindCollectionByNameOrId("project_resource_requests")
			if err != nil {
				return e.InternalServerError("Unable to create request.", err)
			}
			viewer, _, err := personalCenterOwner(tx, e.Auth)
			if err != nil {
				return e.InternalServerError("Unable to load member.", err)
			}
			item = core.NewRecord(collection)
			item.Set("project_id", project.Id)
			item.Set("creator_user_id", viewer.Id)
			item.Set("title", input.Title)
			item.Set("description", input.Description)
			item.Set("status", "open")
			if err := tx.Save(item); err != nil {
				return e.BadRequestError("Unable to create request.", err)
			}
			return nil
		})
		if err != nil {
			return err
		}
		return e.JSON(200, map[string]any{"id": item.Id})
	})
	e.Router.PATCH("/api/hpahub/projects/{id}/requests/{request}", func(e *core.RequestEvent) error {
		noCache(e)
		project, err := getProject(e)
		if err != nil {
			return err
		}
		if !projectWriter(e.App, project, e.Auth) {
			return e.ForbiddenError("Insufficient permissions.", nil)
		}
		var input struct {
			Status string `json:"status"`
			Reason string `json:"reason"`
		}
		if err := e.BindBody(&input); err != nil || (input.Status != "open" && input.Status != "closed") || (input.Status == "closed" && input.Reason != "resolved" && input.Reason != "not_needed") || (input.Status == "open" && input.Reason != "") {
			return e.BadRequestError("Invalid request status.", nil)
		}
		var closedBy, closedAt string
		err = e.App.RunInTransaction(func(tx core.App) error {
			latest, err := tx.FindRecordById("projects", project.Id)
			if err != nil || !projectCanView(tx, latest, e.Auth) || !projectWriter(tx, latest, e.Auth) {
				return e.ForbiddenError("Insufficient permissions.", nil)
			}
			item, err := tx.FindRecordById("project_resource_requests", e.Request.PathValue("request"))
			if err != nil || item.GetString("project_id") != project.Id {
				return e.NotFoundError("Not found.", nil)
			}
			item.Set("status", input.Status)
			if input.Status == "closed" {
				viewer, linked, err := personalCenterOwner(tx, e.Auth)
				if err != nil || !linked {
					return e.ForbiddenError("Insufficient permissions.", nil)
				}
				item.Set("close_reason", input.Reason)
				item.Set("closed_by", viewer.Id)
				item.Set("closed_at", time.Now())
				closedBy = publicPersonName(viewer)
			} else {
				item.Set("close_reason", "")
				item.Set("closed_by", "")
				item.Set("closed_at", "")
			}
			if err := tx.Save(item); err != nil {
				return e.BadRequestError("Unable to update request.", err)
			}
			closedAt = item.GetString("closed_at")
			return nil
		})
		if err != nil {
			return err
		}
		return e.JSON(200, map[string]any{"status": input.Status, "closeReason": input.Reason, "closedBy": closedBy, "closedAt": closedAt})
	})
}
