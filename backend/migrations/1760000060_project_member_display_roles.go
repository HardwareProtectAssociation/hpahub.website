package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/migrations"
)

func init() { migrations.Register(addProjectMemberDisplayRoles, nil) }

func addProjectMemberDisplayRoles(app core.App) error {
	return app.RunInTransaction(func(tx core.App) error {
		members, err := tx.FindCollectionByNameOrId("project_members")
		if err != nil {
			return err
		}
		addedCoreMemberField := false
		if members.Fields.GetByName("is_core_member") == nil {
			members.Fields.Add(&core.BoolField{Name: "is_core_member"})
			addedCoreMemberField = true
		}
		if members.Fields.GetByName("is_sponsor") == nil {
			members.Fields.Add(&core.BoolField{Name: "is_sponsor"})
		}
		if err := tx.Save(members); err != nil {
			return err
		}
		if addedCoreMemberField {
			_, err := tx.DB().NewQuery(`UPDATE project_members SET is_core_member = 1
				WHERE status = 'active' AND EXISTS (
					SELECT 1 FROM project_permission_grants ppg
					WHERE ppg.project_id = project_members.project_id
						AND ppg.user_id = project_members.user_id
						AND ppg.permission_code = 'manage'
						AND ppg.revoked_at = ''
				)`).Execute()
			return err
		}
		return nil
	})
}
