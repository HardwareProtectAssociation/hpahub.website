package migrations

import (
	"errors"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/migrations"
)

func init() { migrations.Register(updateProjectTaskLifecycle, nil) }

func updateProjectTaskLifecycle(app core.App) error {
	return app.RunInTransaction(func(tx core.App) error {
		if _, err := tx.DB().NewQuery(`UPDATE projects SET execution_status = CASE
			WHEN execution_status IN ('not_started', 'paused', 'long_term') THEN 'ongoing'
			WHEN execution_status = 'terminated' THEN 'terminated'
			WHEN is_repeatable = 1 THEN 'ongoing'
			WHEN EXISTS (SELECT 1 FROM project_tasks WHERE project_id = projects.id AND deleted_at = '')
				AND NOT EXISTS (SELECT 1 FROM project_tasks WHERE project_id = projects.id AND deleted_at = '' AND COALESCE(status, '') NOT IN ('completed', 'cancelled')) THEN 'completed'
			ELSE 'ongoing' END`).Execute(); err != nil {
			return err
		}
		if _, err := tx.DB().NewQuery(`DELETE FROM project_task_dependencies
			WHERE task_id IN (SELECT id FROM project_tasks WHERE project_id IN (SELECT id FROM projects WHERE execution_status = 'terminated'))
			OR predecessor_id IN (SELECT id FROM project_tasks WHERE project_id IN (SELECT id FROM projects WHERE execution_status = 'terminated'))`).Execute(); err != nil {
			return err
		}
		if _, err := tx.DB().NewQuery(`UPDATE project_versions
			SET snapshot = json_set(snapshot, '$.executionStatus', 'ongoing')
			WHERE json_valid(snapshot) AND json_extract(snapshot, '$.executionStatus') IN ('not_started', 'paused', 'long_term')`).Execute(); err != nil {
			return err
		}
		if _, err := tx.DB().NewQuery(`UPDATE project_versions
			SET snapshot = json_remove(snapshot, '$.estimatedDurationDays', '$.longTerm')
			WHERE json_valid(snapshot) AND (json_type(snapshot, '$.estimatedDurationDays') IS NOT NULL OR json_type(snapshot, '$.longTerm') IS NOT NULL)`).Execute(); err != nil {
			return err
		}
		projects, err := tx.FindCollectionByNameOrId("projects")
		if err != nil {
			return err
		}
		status, ok := projects.Fields.GetByName("execution_status").(*core.SelectField)
		if !ok {
			return errors.New("project execution status field missing")
		}
		status.Values = []string{"ongoing", "completed", "terminated"}
		projects.Fields.RemoveByName("is_long_term")
		projects.Fields.RemoveByName("estimated_duration_days")
		return tx.Save(projects)
	})
}
