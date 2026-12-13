package main

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestTaskDatabaseCRUDAndJSONSeed(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "tasks.db")

	db, err := OpenDB(ctx, dbPath)
	if err != nil {
		t.Fatal(err)
	}

	if err := SeedTasksFromJSON(ctx, db, filepath.Join("data", "tasks.json")); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := SeedTasksFromJSON(ctx, db, filepath.Join("data", "tasks.json")); err != nil {
		db.Close()
		t.Fatal(err)
	}

	tasks, err := GetTasks(ctx, db)
	if err != nil {
		db.Close()
		t.Fatal(err)
	}
	if len(tasks) != 3 {
		db.Close()
		t.Fatalf("got %d seeded tasks, want 3", len(tasks))
	}

	task := &Task{
		Title:       "Nueva tarea",
		Description: "Descripción",
		Priority:    "high",
		DueDate:     "2026-12-24",
	}
	if err := CreateTask(ctx, db, task); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if task.ID == 0 || task.CreatedAt == "" {
		db.Close()
		t.Fatalf("created task is missing generated fields: %+v", task)
	}

	task.Title = "Tarea actualizada"
	if err := UpdateTask(ctx, db, *task); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := ToggleTask(ctx, db, task.ID); err != nil {
		db.Close()
		t.Fatal(err)
	}

	tasks, err = GetTasks(ctx, db)
	if err != nil {
		db.Close()
		t.Fatal(err)
	}
	var updated Task
	for _, current := range tasks {
		if current.ID == task.ID {
			updated = current
			break
		}
	}
	if updated.Title != "Tarea actualizada" || !updated.Completed {
		db.Close()
		t.Fatalf("got updated task %+v, want updated title and completed=true", updated)
	}

	if err := DeleteTask(ctx, db, task.ID); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := UpdateTask(ctx, db, *task); !errors.Is(err, ErrTaskNotFound) {
		db.Close()
		t.Fatalf("UpdateTask error = %v, want ErrTaskNotFound", err)
	}
	if err := ToggleTask(ctx, db, task.ID); !errors.Is(err, ErrTaskNotFound) {
		db.Close()
		t.Fatalf("ToggleTask error = %v, want ErrTaskNotFound", err)
	}
	if err := DeleteTask(ctx, db, task.ID); !errors.Is(err, ErrTaskNotFound) {
		db.Close()
		t.Fatalf("DeleteTask error = %v, want ErrTaskNotFound", err)
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db, err = OpenDB(ctx, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	tasks, err = GetTasks(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 3 {
		t.Fatalf("got %d persisted tasks, want 3", len(tasks))
	}
}
