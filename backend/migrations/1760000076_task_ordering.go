package migrations

import (
	"strings"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/migrations"
)

func init() { migrations.Register(addTaskOrdering, nil) }

func addTaskOrdering(app core.App) error {
	tasks, err := app.FindCollectionByNameOrId("project_tasks")
	if err != nil {
		return err
	}
	added := false
	for _, name := range []string{"board_position", "gantt_position"} {
		if tasks.Fields.GetByName(name) == nil {
			tasks.Fields.Add(coNumber(name, false, true, nil, nil))
			added = true
		}
	}
	if added {
		coIndexes(tasks,
			"CREATE INDEX idx_project_tasks_board_order ON project_tasks (project_id, status, board_position, id)",
			"CREATE INDEX idx_project_tasks_gantt_order ON project_tasks (project_id, gantt_position, id)",
		)
	} else {
		for _, index := range []string{
			"CREATE INDEX idx_project_tasks_board_order ON project_tasks (project_id, status, board_position, id)",
			"CREATE INDEX idx_project_tasks_gantt_order ON project_tasks (project_id, gantt_position, id)",
		} {
			name := strings.Fields(index)[2]
			found := false
			for _, existing := range tasks.Indexes {
				if strings.Contains(existing, name) {
					found = true
					break
				}
			}
			if !found {
				tasks.Indexes = append(tasks.Indexes, index)
			}
		}
	}
	if err := app.Save(tasks); err != nil {
		return err
	}
	if !added {
		return nil
	}
	if _, err := app.DB().NewQuery(`WITH ordered AS (SELECT id, ROW_NUMBER() OVER (PARTITION BY project_id, status ORDER BY created, id) - 1 AS position FROM project_tasks) UPDATE project_tasks SET board_position = (SELECT position FROM ordered WHERE ordered.id = project_tasks.id)`).Execute(); err != nil {
		return err
	}
	_, err = app.DB().NewQuery(`WITH ordered AS (SELECT id, ROW_NUMBER() OVER (PARTITION BY project_id ORDER BY created, id) - 1 AS position FROM project_tasks) UPDATE project_tasks SET gantt_position = (SELECT position FROM ordered WHERE ordered.id = project_tasks.id)`).Execute()
	return err
}
