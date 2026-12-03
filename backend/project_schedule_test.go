package main

import (
	"testing"
	"time"
)

func TestScheduleDependencies(t *testing.T) {
	date := func(day int) time.Time { return time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC) }
	tasks := map[string]*scheduleTask{
		"done": {ID: "done", Status: "completed", End: date(9), Completed: date(8)},
		"late": {ID: "late", Status: "open", End: date(9)},
		"next": {ID: "next", Status: "open", Start: date(9), End: date(11), Predecessors: []string{"done", "late"}},
		"last": {ID: "last", Status: "open", Start: date(12), End: date(12), Predecessors: []string{"next"}},
	}
	if err := scheduleDependencies(tasks, date(10)); err != nil {
		t.Fatal(err)
	}
	if !tasks["next"].Start.Equal(date(10)) || !tasks["next"].End.Equal(date(12)) || !tasks["last"].Start.Equal(date(12)) {
		t.Fatalf("unexpected schedule: %+v %+v", tasks["next"], tasks["last"])
	}
	tasks["late"].End = date(15)
	if err := scheduleDependencies(tasks, date(10)); err != nil {
		t.Fatal(err)
	}
	if !tasks["next"].Start.Equal(date(15)) || !tasks["last"].Start.Equal(date(17)) {
		t.Fatalf("unexpected shifted schedule: %+v %+v", tasks["next"], tasks["last"])
	}
	tasks["late"].Predecessors = []string{"last"}
	if err := scheduleDependencies(tasks, date(10)); err == nil {
		t.Fatal("cycle accepted")
	}
}

func TestLongTaskDurationIsPreserved(t *testing.T) {
	start := time.Date(1700, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC)
	tasks := map[string]*scheduleTask{
		"before": {ID: "before", Status: "completed", End: start},
		"long":   {ID: "long", Status: "open", Start: start, End: end, Predecessors: []string{"before"}},
	}
	if err := scheduleDependencies(tasks, start); err != nil {
		t.Fatal(err)
	}
	if !tasks["long"].End.Equal(end) {
		t.Fatalf("duration changed: %v", tasks["long"].End)
	}
}

func TestUnchangedPredecessorKeepsFrozenDates(t *testing.T) {
	date := func(day int) time.Time { return time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC) }
	tasks := map[string]*scheduleTask{
		"old":     {ID: "old", Status: "open", End: date(1)},
		"frozen":  {ID: "frozen", Status: "open", Start: date(5), End: date(6), Predecessors: []string{"old"}},
		"changed": {ID: "changed", Status: "open", End: date(7)},
		"next":    {ID: "next", Status: "open", Start: date(8), End: date(8), Predecessors: []string{"frozen", "changed"}},
	}
	if err := scheduleAffectedDependencies(tasks, date(10), map[string]bool{"changed": true, "next": true}); err != nil {
		t.Fatal(err)
	}
	if !tasks["frozen"].Start.Equal(date(5)) || !tasks["frozen"].End.Equal(date(6)) {
		t.Fatalf("unaffected task moved: %+v", tasks["frozen"])
	}
	if !tasks["next"].Start.Equal(date(10)) {
		t.Fatalf("successor did not follow overdue predecessor: %+v", tasks["next"])
	}
}
