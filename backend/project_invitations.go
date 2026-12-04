package main

import (
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
)

func projectInvitationViewer(app core.App, auth *core.Record) (*core.Record, bool, error) {
	if auth == nil {
		return nil, false, nil
	}
	if auth.Collection().Name == "users" {
		viewer, err := app.FindRecordById("users", auth.Id)
		return viewer, err == nil, err
	}
	viewer, linked, err := personalCenterOwner(app, auth)
	return viewer, linked && viewer != nil && viewer.Collection().Name == "users", err
}

func bindProjectInvitationRoutes(e *core.ServeEvent) {
	managedProject := func(e *core.RequestEvent) (*core.Record, *core.Record, error) {
		if e.Auth == nil {
			return nil, nil, e.UnauthorizedError("Authentication required.", nil)
		}
		viewer, linked, err := personalCenterOwner(e.App, e.Auth)
		if err != nil || !linked {
			return nil, nil, e.ForbiddenError("Insufficient permissions.", nil)
		}
		project, err := findRecordByIdentityCode(e.App, "projects", e.Request.PathValue("id"))
		if err != nil || project.GetString("deleted_at") != "" || !canManageProject(e.App, project, viewer.Id) {
			return nil, nil, e.ForbiddenError("Insufficient permissions.", nil)
		}
		return project, viewer, nil
	}
	e.Router.POST("/api/hpahub/projects/{id}/invitations", func(e *core.RequestEvent) error {
		noCache(e)
		project, inviter, err := managedProject(e)
		if err != nil {
			return err
		}
		var input struct {
			UserID     string `json:"userId"`
			Permission string `json:"permission"`
		}
		if err := e.BindBody(&input); err != nil || input.UserID == "" || (input.Permission != "read" && input.Permission != "write") {
			return e.BadRequestError("Invalid project invitation.", nil)
		}
		err = e.App.RunInTransaction(func(tx core.App) error {
			latest, err := tx.FindRecordById("projects", project.Id)
			if err != nil || !canManageProject(tx, latest, inviter.Id) {
				return e.ForbiddenError("Insufficient permissions.", nil)
			}
			user, err := findRecordByIdentityCode(tx, "users", input.UserID)
			if err != nil || user.Id == inviter.Id || (input.Permission == "write" && !internalRole(user)) {
				return e.BadRequestError("Invalid invitation recipient or permission.", nil)
			}
			if _, err := tx.FindFirstRecordByFilter("project_members", `project_id = {:project} && user_id = {:user} && status = "active"`, dbx.Params{"project": project.Id, "user": user.Id}); err == nil {
				return e.BadRequestError("User is already a project member.", nil)
			} else if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			if _, err := tx.FindFirstRecordByFilter("project_join_requests", `project_id = {:project} && user_id = {:user} && status = "pending"`, dbx.Params{"project": project.Id, "user": user.Id}); err == nil {
				return e.BadRequestError("User has a pending project application.", nil)
			} else if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			if _, err := tx.FindFirstRecordByFilter("project_invitations", `project_id = {:project} && invitee_user_id = {:user} && status = "pending"`, dbx.Params{"project": project.Id, "user": user.Id}); err == nil {
				return e.BadRequestError("A pending invitation already exists.", nil)
			} else if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			collection, err := tx.FindCollectionByNameOrId("project_invitations")
			if err != nil {
				return err
			}
			invitation := core.NewRecord(collection)
			invitation.Set("project_id", project.Id)
			invitation.Set("inviter_user_id", inviter.Id)
			invitation.Set("invitee_user_id", user.Id)
			invitation.Set("permission", input.Permission)
			invitation.Set("status", "pending")
			return tx.Save(invitation)
		})
		if err != nil {
			return err
		}
		return e.JSON(200, map[string]any{"ok": true})
	})
	e.Router.GET("/api/hpahub/projects/{id}/invitations", func(e *core.RequestEvent) error {
		noCache(e)
		project, _, err := managedProject(e)
		if err != nil {
			return err
		}
		offset := 0
		if raw := e.Request.URL.Query().Get("offset"); raw != "" {
			offset, err = strconv.Atoi(raw)
			if err != nil || offset < 0 || offset%20 != 0 {
				return e.BadRequestError("Invalid invitation offset.", nil)
			}
		}
		rows, err := e.App.FindRecordsByFilter("project_invitations", `project_id = {:project} && status = "pending"`, "created,id", 21, offset, dbx.Params{"project": project.Id})
		if err != nil {
			return e.InternalServerError("Unable to load invitations.", err)
		}
		more := len(rows) > 20
		if more {
			rows = rows[:20]
		}
		items := make([]map[string]string, 0, len(rows))
		for _, row := range rows {
			user, err := e.App.FindRecordById("users", row.GetString("invitee_user_id"))
			if err != nil {
				continue
			}
			items = append(items, map[string]string{"id": row.Id, "userId": user.Id, "name": publicPersonName(user), "permission": row.GetString("permission"), "created": row.GetString("created")})
		}
		return e.JSON(200, map[string]any{"items": items, "hasMore": more, "nextOffset": offset + len(rows)})
	})
	e.Router.DELETE("/api/hpahub/projects/{id}/invitations/{invitation}", func(e *core.RequestEvent) error {
		noCache(e)
		project, _, err := managedProject(e)
		if err != nil {
			return err
		}
		invitation, err := e.App.FindRecordById("project_invitations", e.Request.PathValue("invitation"))
		if err != nil || invitation.GetString("project_id") != project.Id || invitation.GetString("status") != "pending" {
			return e.NotFoundError("Not found.", nil)
		}
		invitation.Set("status", "revoked")
		invitation.Set("handled_at", time.Now())
		if err := e.App.Save(invitation); err != nil {
			return e.BadRequestError("Unable to revoke invitation.", err)
		}
		return e.JSON(200, map[string]any{"ok": true})
	})
	e.Router.GET("/api/hpahub/me/project-invitations", func(e *core.RequestEvent) error {
		noCache(e)
		if e.Auth == nil {
			return e.UnauthorizedError("Authentication required.", nil)
		}
		viewer, linked, err := projectInvitationViewer(e.App, e.Auth)
		if err != nil {
			return e.InternalServerError("Unable to load account.", err)
		}
		if !linked {
			return e.ForbiddenError("Insufficient permissions.", nil)
		}
		offset := 0
		if raw := e.Request.URL.Query().Get("offset"); raw != "" {
			offset, err = strconv.Atoi(raw)
			if err != nil || offset < 0 || offset%20 != 0 {
				return e.BadRequestError("Invalid invitation offset.", nil)
			}
		}
		rows, err := e.App.FindRecordsByFilter("project_invitations", `invitee_user_id = {:user} && status = "pending" && project_id.deleted_at = "" && project_id.review_status = "approved"`, "created,id", 21, offset, dbx.Params{"user": viewer.Id})
		if err != nil {
			return e.InternalServerError("Unable to load invitations.", err)
		}
		more := len(rows) > 20
		if more {
			rows = rows[:20]
		}
		items := make([]map[string]string, 0, len(rows))
		for _, row := range rows {
			project, err := e.App.FindRecordById("projects", row.GetString("project_id"))
			if err != nil {
				continue
			}
			inviterName := ""
			if inviter, err := e.App.FindRecordById("users", row.GetString("inviter_user_id")); err == nil {
				inviterName = publicPersonName(inviter)
				if profileSectionHidden(inviter, "projects") || profileSectionHiddenForViewer(e.App, inviter, "project:"+project.Id, e.Auth) {
					inviterName = maskedText(inviterName)
				}
			}
			items = append(items, map[string]string{"id": row.Id, "projectId": project.GetString("identity_code"), "projectTitle": project.GetString("title"), "inviter": inviterName, "permission": row.GetString("permission")})
		}
		return e.JSON(200, map[string]any{"items": items, "hasMore": more, "nextOffset": offset + len(rows)})
	})
	e.Router.PATCH("/api/hpahub/me/project-invitations/{invitation}", func(e *core.RequestEvent) error {
		noCache(e)
		if e.Auth == nil {
			return e.UnauthorizedError("Authentication required.", nil)
		}
		viewer, linked, err := projectInvitationViewer(e.App, e.Auth)
		if err != nil {
			return e.InternalServerError("Unable to load account.", err)
		}
		if !linked {
			return e.ForbiddenError("Insufficient permissions.", nil)
		}
		var input struct {
			Status string `json:"status"`
		}
		if err := e.BindBody(&input); err != nil || (input.Status != "accepted" && input.Status != "declined") {
			return e.BadRequestError("Invalid invitation response.", nil)
		}
		err = e.App.RunInTransaction(func(tx core.App) error {
			invitation, err := tx.FindRecordById("project_invitations", e.Request.PathValue("invitation"))
			if err != nil || invitation.GetString("invitee_user_id") != viewer.Id {
				return e.NotFoundError("Not found.", nil)
			}
			if invitation.GetString("status") != "pending" {
				return e.BadRequestError("Invitation already handled.", nil)
			}
			project, err := tx.FindRecordById("projects", invitation.GetString("project_id"))
			if err != nil || project.GetString("deleted_at") != "" || project.GetString("review_status") != "approved" {
				return e.NotFoundError("Not found.", nil)
			}
			if input.Status == "accepted" {
				if project.GetString("execution_status") == "terminated" {
					return e.BadRequestError("Terminated projects do not accept invitations.", nil)
				}
				if invitation.GetString("permission") == "write" && !internalRole(viewer) {
					return e.BadRequestError("Write permission is not available to this account.", nil)
				}
				member, err := tx.FindFirstRecordByFilter("project_members", `project_id = {:project} && user_id = {:user} && status = "active"`, dbx.Params{"project": project.Id, "user": viewer.Id})
				if err == nil {
					return e.BadRequestError("User is already a project member.", nil)
				} else if errors.Is(err, sql.ErrNoRows) {
					member, err = tx.FindFirstRecordByFilter("project_members", "project_id = {:project} && user_id = {:user}", dbx.Params{"project": project.Id, "user": viewer.Id})
					if err != nil && !errors.Is(err, sql.ErrNoRows) {
						return err
					}
				}
				if errors.Is(err, sql.ErrNoRows) {
					collection, err := tx.FindCollectionByNameOrId("project_members")
					if err != nil {
						return err
					}
					member = core.NewRecord(collection)
					member.Set("project_id", project.Id)
					member.Set("user_id", viewer.Id)
				} else if err != nil {
					return err
				}
				member.Set("status", "active")
				member.Set("joined_at", time.Now())
				member.Set("left_at", "")
				if err := tx.Save(member); err != nil {
					return err
				}
				grant, err := tx.FindFirstRecordByFilter("project_permission_grants", `project_id = {:project} && user_id = {:user} && permission_code = "write"`, dbx.Params{"project": project.Id, "user": viewer.Id})
				if errors.Is(err, sql.ErrNoRows) && invitation.GetString("permission") == "write" {
					collection, err := tx.FindCollectionByNameOrId("project_permission_grants")
					if err != nil {
						return err
					}
					grant = core.NewRecord(collection)
					grant.Set("project_id", project.Id)
					grant.Set("user_id", viewer.Id)
					grant.Set("permission_code", "write")
				} else if err != nil && !errors.Is(err, sql.ErrNoRows) {
					return err
				}
				if grant != nil {
					grant.Set("granted_by", invitation.GetString("inviter_user_id"))
					grant.Set("granted_at", time.Now())
					if invitation.GetString("permission") == "write" {
						grant.Set("revoked_at", "")
					} else {
						grant.Set("revoked_at", time.Now())
					}
					if err := tx.Save(grant); err != nil {
						return err
					}
				}
			}
			invitation.Set("status", input.Status)
			invitation.Set("handled_at", time.Now())
			return tx.Save(invitation)
		})
		if err != nil {
			return err
		}
		return e.JSON(200, map[string]any{"ok": true})
	})
}

func revokePendingProjectInvitation(app core.App, projectID, userID string) error {
	invitation, err := app.FindFirstRecordByFilter("project_invitations", `project_id = {:project} && invitee_user_id = {:user} && status = "pending"`, dbx.Params{"project": projectID, "user": userID})
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	invitation.Set("status", "revoked")
	invitation.Set("handled_at", time.Now())
	return app.Save(invitation)
}
