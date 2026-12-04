package main

import (
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
)

func bindProjectCollaborationRoutes(e *core.ServeEvent) {
	e.Router.GET("/api/hpahub/me/collaborations", func(e *core.RequestEvent) error {
		noCache(e)
		if e.Auth == nil || e.Auth.Collection().Name != "users" {
			return e.UnauthorizedError("Authentication required.", nil)
		}
		offset := 0
		if raw := e.Request.URL.Query().Get("offset"); raw != "" {
			var err error
			offset, err = strconv.Atoi(raw)
			if err != nil || offset < 0 || offset%20 != 0 {
				return e.BadRequestError("Invalid collaborator offset.", nil)
			}
		}
		rows, err := e.App.FindRecordsByFilter("project_members", `user_id = {:user} && status = "active" && project_id.deleted_at = "" && project_id.review_status = "approved"`, "-joined_at,-id", 21, offset, dbx.Params{"user": e.Auth.Id})
		if err != nil {
			return e.InternalServerError("Unable to load projects.", err)
		}
		more := len(rows) > 20
		if more {
			rows = rows[:20]
		}
		items := make([]map[string]string, 0, len(rows))
		for _, row := range rows {
			project, err := e.App.FindRecordById("projects", row.GetString("project_id"))
			if err != nil || !projectCanView(e.App, project, e.Auth) {
				continue
			}
			items = append(items, map[string]string{"id": project.Id, "title": project.GetString("title"), "summary": project.GetString("summary")})
		}
		return e.JSON(200, map[string]any{"items": items, "hasMore": more, "nextOffset": offset + len(rows)})
	})
	managedProject := func(e *core.RequestEvent) (*core.Record, *core.Record, error) {
		if e.Auth == nil {
			return nil, nil, e.UnauthorizedError("Authentication required.", nil)
		}
		viewer, member, err := personalCenterOwner(e.App, e.Auth)
		if err != nil || !member {
			return nil, nil, e.ForbiddenError("Insufficient permissions.", nil)
		}
		project, err := findRecordByIdentityCode(e.App, "projects", e.Request.PathValue("id"))
		if err != nil || project.GetString("deleted_at") != "" {
			return nil, nil, e.NotFoundError("Not found.", nil)
		}
		if !canManageProject(e.App, project, viewer.Id) {
			return nil, nil, e.ForbiddenError("Insufficient permissions.", nil)
		}
		return project, viewer, nil
	}
	e.Router.PATCH("/api/hpahub/projects/{id}/privacy", func(e *core.RequestEvent) error {
		noCache(e)
		project, viewer, err := managedProject(e)
		if err != nil {
			return err
		}
		var input struct {
			Private *bool `json:"private"`
		}
		if err := e.BindBody(&input); err != nil || input.Private == nil {
			return e.BadRequestError("Invalid project privacy.", nil)
		}
		if err := e.App.RunInTransaction(func(tx core.App) error {
			latest, err := tx.FindRecordById("projects", project.Id)
			if err != nil || !canManageProject(tx, latest, viewer.Id) {
				return e.ForbiddenError("Insufficient permissions.", nil)
			}
			latest.Set("is_private", *input.Private)
			return tx.Save(latest)
		}); err != nil {
			return e.BadRequestError("Unable to update project privacy.", err)
		}
		return e.JSON(200, map[string]any{"private": *input.Private})
	})
	e.Router.GET("/api/hpahub/projects/{id}/collaborators", func(e *core.RequestEvent) error {
		noCache(e)
		project, _, err := managedProject(e)
		if err != nil {
			return err
		}
		offset := 0
		if raw := e.Request.URL.Query().Get("offset"); raw != "" {
			offset, err = strconv.Atoi(raw)
			if err != nil || offset < 0 || offset%20 != 0 {
				return e.BadRequestError("Invalid collaborator offset.", nil)
			}
		}
		rows, err := e.App.FindRecordsByFilter("project_members", `project_id = {:project} && status = "active"`, "joined_at,id", 21, offset, dbx.Params{"project": project.Id})
		if err != nil {
			return e.InternalServerError("Unable to load collaborators.", err)
		}
		more := len(rows) > 20
		if more {
			rows = rows[:20]
		}
		items := make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			user, err := e.App.FindRecordById("users", row.GetString("user_id"))
			if err != nil {
				continue
			}
			permission := "read"
			if projectWriter(e.App, project, user) {
				permission = "write"
			}
			items = append(items, map[string]any{"id": user.Id, "identityCode": user.GetString("identity_code"), "name": publicPersonName(user), "permission": permission})
		}
		return e.JSON(200, map[string]any{"items": items, "private": project.GetBool("is_private"), "hasMore": more, "nextOffset": offset + len(rows)})
	})
	e.Router.PUT("/api/hpahub/projects/{id}/collaborators", func(e *core.RequestEvent) error {
		noCache(e)
		project, viewer, err := managedProject(e)
		if err != nil {
			return err
		}
		var input struct {
			UserID     string `json:"userId"`
			Permission string `json:"permission"`
		}
		if err := e.BindBody(&input); err != nil || input.UserID == "" || (input.Permission != "read" && input.Permission != "write") {
			return e.BadRequestError("Invalid collaborator.", nil)
		}
		err = e.App.RunInTransaction(func(tx core.App) error {
			latest, err := tx.FindRecordById("projects", project.Id)
			if err != nil || !canManageProject(tx, latest, viewer.Id) {
				return e.ForbiddenError("Insufficient permissions.", nil)
			}
			user, err := findRecordByIdentityCode(tx, "users", input.UserID)
			if err != nil || user.Id == viewer.Id {
				return e.BadRequestError("Invalid collaborator.", nil)
			}
			if input.Permission == "write" && !internalRole(user) {
				return e.BadRequestError("Invalid collaborator permission.", nil)
			}
			member, err := tx.FindFirstRecordByFilter("project_members", "project_id = {:project} && user_id = {:user}", dbx.Params{"project": project.Id, "user": user.Id})
			if errors.Is(err, sql.ErrNoRows) {
				collection, err := tx.FindCollectionByNameOrId("project_members")
				if err != nil {
					return err
				}
				member = core.NewRecord(collection)
				member.Set("project_id", project.Id)
				member.Set("user_id", user.Id)
			} else if err != nil {
				return err
			}
			if member.GetString("status") != "active" {
				member.Set("joined_at", time.Now())
				member.Set("left_at", "")
			}
			member.Set("status", "active")
			if err := tx.Save(member); err != nil {
				return err
			}
			if err := revokePendingProjectInvitation(tx, project.Id, user.Id); err != nil {
				return err
			}
			for _, code := range []string{"write", "manage"} {
				grant, err := tx.FindFirstRecordByFilter("project_permission_grants", "project_id = {:project} && user_id = {:user} && permission_code = {:code}", dbx.Params{"project": project.Id, "user": user.Id, "code": code})
				if errors.Is(err, sql.ErrNoRows) {
					if code != "write" || input.Permission != "write" {
						continue
					}
					collection, err := tx.FindCollectionByNameOrId("project_permission_grants")
					if err != nil {
						return err
					}
					grant = core.NewRecord(collection)
					grant.Set("project_id", project.Id)
					grant.Set("user_id", user.Id)
					grant.Set("permission_code", code)
				} else if err != nil {
					return err
				}
				grant.Set("granted_by", viewer.Id)
				grant.Set("granted_at", time.Now())
				if code == "write" && input.Permission == "write" {
					grant.Set("revoked_at", "")
				} else {
					grant.Set("revoked_at", time.Now())
				}
				if err := tx.Save(grant); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
		return e.JSON(200, map[string]any{"ok": true})
	})
	e.Router.DELETE("/api/hpahub/projects/{id}/collaborators/{user}", func(e *core.RequestEvent) error {
		noCache(e)
		project, viewer, err := managedProject(e)
		if err != nil {
			return err
		}
		err = e.App.RunInTransaction(func(tx core.App) error {
			latest, err := tx.FindRecordById("projects", project.Id)
			if err != nil || !canManageProject(tx, latest, viewer.Id) {
				return e.ForbiddenError("Insufficient permissions.", nil)
			}
			user, err := findRecordByIdentityCode(tx, "users", e.Request.PathValue("user"))
			if err != nil || user.Id == project.GetString("owner_user_id") {
				return e.NotFoundError("Not found.", nil)
			}
			member, err := tx.FindFirstRecordByFilter("project_members", `project_id = {:project} && user_id = {:user} && status = "active"`, dbx.Params{"project": project.Id, "user": user.Id})
			if err != nil {
				return e.NotFoundError("Not found.", nil)
			}
			member.Set("status", "removed")
			member.Set("left_at", time.Now())
			if err := tx.Save(member); err != nil {
				return err
			}
			grants, err := tx.FindRecordsByFilter("project_permission_grants", `project_id = {:project} && user_id = {:user} && revoked_at = ""`, "", 0, 0, dbx.Params{"project": project.Id, "user": user.Id})
			if err != nil {
				return err
			}
			for _, grant := range grants {
				grant.Set("revoked_at", time.Now())
				if err := tx.Save(grant); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
		return e.JSON(200, map[string]any{"ok": true})
	})
}
