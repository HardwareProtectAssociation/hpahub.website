package main

import (
	"errors"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
)

// scheduleTask describes the dates needed to calculate a dependency chain.
type scheduleTask struct {
	ID           string
	Status       string
	Start        time.Time
	End          time.Time
	Completed    time.Time
	Predecessors []string
}

// scheduleDependencies computes a project's schedule in dependency order.
func scheduleDependencies(tasks map[string]*scheduleTask, today time.Time) error {
	return scheduleAffectedDependencies(tasks, today, nil)
}

func scheduleAffectedDependencies(tasks map[string]*scheduleTask, today time.Time, affected map[string]bool) error {
	states := make(map[string]uint8, len(tasks))
	var visit func(string) error
	visit = func(id string) error {
		task, ok := tasks[id]
		if !ok {
			return errors.New("predecessor not found")
		}
		if states[id] == 1 {
			return errors.New("cyclic task dependency")
		}
		if states[id] == 2 {
			return nil
		}
		states[id] = 1
		var latest time.Time
		for _, predecessorID := range task.Predecessors {
			if err := visit(predecessorID); err != nil {
				return err
			}
			predecessor := tasks[predecessorID]
			date := predecessor.End
			if predecessor.Status == "completed" && !predecessor.Completed.IsZero() {
				date = predecessor.Completed
			} else if predecessor.Status != "completed" && !date.IsZero() && date.Before(today) {
				date = today
			}
			if date.IsZero() {
				return errors.New("predecessor has no end date")
			}
			if date.After(latest) {
				latest = date
			}
		}
		if len(task.Predecessors) > 0 && task.Status != "completed" && (affected == nil || affected[id]) {
			duration := 1
			if !task.Start.IsZero() && !task.End.IsZero() {
				duration = int((task.End.Unix()-task.Start.Unix())/86400) + 1
				if duration < 1 {
					return errors.New("invalid task duration")
				}
			}
			task.Start = latest
			task.End = latest.AddDate(0, 0, duration-1)
		}
		states[id] = 2
		return nil
	}
	for id := range tasks {
		if err := visit(id); err != nil {
			return err
		}
	}
	return nil
}

func updateProjectSchedule(app core.App, projectID, changedID string, today time.Time) error {
	parse := func(value string) time.Time {
		if len(value) < 10 {
			return time.Time{}
		}
		date, _ := time.Parse("2006-01-02", value[:10])
		return date
	}
	// Follow successors first so only tasks affected by this change are written.
	affected := map[string]bool{changedID: true}
	queue := []string{changedID}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		for offset := 0; ; offset += 100 {
			rows, err := app.FindRecordsByFilter("project_task_dependencies", "predecessor_id = {:id}", "id", 100, offset, dbx.Params{"id": id})
			if err != nil {
				return err
			}
			for _, row := range rows {
				next := row.GetString("task_id")
				if !affected[next] {
					affected[next] = true
					queue = append(queue, next)
				}
			}
			if len(rows) < 100 {
				break
			}
		}
	}
	tasks := make(map[string]*scheduleTask)
	records := make(map[string]*core.Record)
	var load func(string) error
	load = func(id string) error {
		if _, ok := tasks[id]; ok {
			return nil
		}
		row, err := app.FindRecordById("project_tasks", id)
		if err != nil || row.GetString("project_id") != projectID {
			return errors.New("task not found in project")
		}
		records[id] = row
		task := &scheduleTask{ID: id, Status: row.GetString("status"), Start: parse(row.GetString("planned_start")), End: parse(row.GetString("planned_end")), Completed: parse(row.GetString("completed_at"))}
		tasks[id] = task
		for offset := 0; ; offset += 100 {
			rows, err := app.FindRecordsByFilter("project_task_dependencies", "task_id = {:id}", "id", 100, offset, dbx.Params{"id": id})
			if err != nil {
				return err
			}
			for _, dependency := range rows {
				predecessor := dependency.GetString("predecessor_id")
				task.Predecessors = append(task.Predecessors, predecessor)
				if err := load(predecessor); err != nil {
					return err
				}
			}
			if len(rows) < 100 {
				break
			}
		}
		return nil
	}
	for id := range affected {
		if err := load(id); err != nil {
			return err
		}
	}
	if err := scheduleAffectedDependencies(tasks, today, affected); err != nil {
		return err
	}
	for id := range affected {
		row, task := records[id], tasks[id]
		if len(task.Predecessors) == 0 || task.Status == "completed" {
			continue
		}
		if parse(row.GetString("planned_start")).Equal(task.Start) && parse(row.GetString("planned_end")).Equal(task.End) {
			continue
		}
		row.Set("planned_start", task.Start.Format("2006-01-02"))
		row.Set("planned_end", task.End.Format("2006-01-02"))
		row.Set("revision", row.GetInt("revision")+1)
		if err := app.Save(row); err != nil {
			return err
		}
	}
	return nil
}

func rollOverdueProjectSchedules(app core.App, day string) error {
	today, err := time.Parse("2006-01-02", day)
	if err != nil {
		return err
	}
	cursor := ""
	for {
		rows, err := app.FindRecordsByFilter("project_task_dependencies", `id > {:cursor} && predecessor_id.status != "completed" && predecessor_id.planned_end != "" && predecessor_id.planned_end < {:day}`, "id", 100, 0, dbx.Params{"day": day, "cursor": cursor})
		if err != nil {
			return err
		}
		for _, dependency := range rows {
			cursor = dependency.Id
			id := dependency.GetString("predecessor_id")
			if err := app.RunInTransaction(func(tx core.App) error {
				task, err := tx.FindRecordById("project_tasks", id)
				if err != nil {
					return err
				}
				return updateProjectSchedule(tx, task.GetString("project_id"), id, today)
			}); err != nil {
				return err
			}
		}
		if len(rows) < 100 {
			return nil
		}
	}
}
