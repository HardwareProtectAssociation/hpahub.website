package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/migrations"
)

func init() { migrations.Register(addProjectInvitations, nil) }

func addProjectInvitations(app core.App) error {
	if _, err := app.FindCollectionByNameOrId("project_invitations"); err == nil {
		return nil
	}
	projects, err := app.FindCollectionByNameOrId("projects")
	if err != nil {
		return err
	}
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return err
	}
	project := coRelation("project_id", projects.Id, true)
	project.CascadeDelete = true
	inviter := coRelation("inviter_user_id", users.Id, true)
	inviter.CascadeDelete = true
	invitee := coRelation("invitee_user_id", users.Id, true)
	invitee.CascadeDelete = true
	invitations := coNew("project_invitations", project, inviter, invitee,
		coSelect("permission", true, "read", "write"),
		coSelect("status", true, "pending", "accepted", "declined", "revoked"),
		coDate("handled_at", false),
	)
	coIndexes(invitations,
		"CREATE UNIQUE INDEX idx_project_invitations_pending ON project_invitations (project_id, invitee_user_id) WHERE status = 'pending'",
		"CREATE INDEX idx_project_invitations_inbox ON project_invitations (invitee_user_id, status, created, id)",
		"CREATE INDEX idx_project_invitations_project ON project_invitations (project_id, status, created, id)",
	)
	return app.Save(invitations)
}
