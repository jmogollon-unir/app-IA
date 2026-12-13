package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

func TestCreateTask(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)

	task := Task{
		Title:       "Preparar informe",
		Description: "Reunir los datos del trimestre.",
		Priority:    "high",
		DueDate:     "2026-12-24",
	}
	if err := CreateTask(ctx, db, &task); err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}
	if task.ID <= 0 {
		t.Fatalf("CreateTask() ID = %d, want positive ID", task.ID)
	}
	if task.CreatedAt == "" {
		t.Fatal("CreateTask() left CreatedAt empty")
	}

	got, err := GetTasks(ctx, db)
	if err != nil {
		t.Fatalf("GetTasks() error = %v", err)
	}
	want := []Task{task}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GetTasks() = %#v, want %#v", got, want)
	}
}

func TestGetTasks(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)

	tasks, err := GetTasks(ctx, db)
	if err != nil {
		t.Fatalf("GetTasks() on empty database error = %v", err)
	}
	if tasks == nil {
		t.Fatal("GetTasks() on empty database returned nil; want an empty slice")
	}
	if len(tasks) != 0 {
		t.Fatalf("GetTasks() on empty database returned %d tasks, want 0", len(tasks))
	}

	first := Task{Title: "Primera", Priority: "low"}
	second := Task{Title: "Segunda", Priority: "medium"}
	for _, task := range []*Task{&first, &second} {
		if err := CreateTask(ctx, db, task); err != nil {
			t.Fatalf("CreateTask(%q) error = %v", task.Title, err)
		}
	}

	tasks, err = GetTasks(ctx, db)
	if err != nil {
		t.Fatalf("GetTasks() error = %v", err)
	}
	want := []Task{second, first}
	if !reflect.DeepEqual(tasks, want) {
		t.Fatalf("GetTasks() = %#v, want descending ID order %#v", tasks, want)
	}
}

func TestUpdateTask(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)

	task := Task{
		Title:       "Título inicial",
		Description: "Descripción inicial",
		Priority:    "low",
		DueDate:     "2026-12-20",
	}
	if err := CreateTask(ctx, db, &task); err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}
	createdAt := task.CreatedAt

	task.Title = "Título actualizado"
	task.Description = "Descripción actualizada"
	task.Priority = "high"
	task.Completed = true
	task.DueDate = "2026-12-31"
	if err := UpdateTask(ctx, db, task); err != nil {
		t.Fatalf("UpdateTask() error = %v", err)
	}

	tasks, err := GetTasks(ctx, db)
	if err != nil {
		t.Fatalf("GetTasks() error = %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("GetTasks() returned %d tasks, want 1", len(tasks))
	}
	if !reflect.DeepEqual(tasks[0], task) {
		t.Fatalf("updated task = %#v, want %#v", tasks[0], task)
	}
	if tasks[0].CreatedAt != createdAt {
		t.Fatalf("updated CreatedAt = %q, want unchanged value %q", tasks[0].CreatedAt, createdAt)
	}
}

func TestToggleTask(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)

	task := Task{Title: "Alternar estado", Priority: "medium"}
	if err := CreateTask(ctx, db, &task); err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}

	for _, wantCompleted := range []bool{true, false} {
		if err := ToggleTask(ctx, db, task.ID); err != nil {
			t.Fatalf("ToggleTask() error = %v", err)
		}
		tasks, err := GetTasks(ctx, db)
		if err != nil {
			t.Fatalf("GetTasks() error = %v", err)
		}
		if len(tasks) != 1 {
			t.Fatalf("GetTasks() returned %d tasks, want 1", len(tasks))
		}
		if tasks[0].Completed != wantCompleted {
			t.Fatalf("Completed after toggle = %t, want %t", tasks[0].Completed, wantCompleted)
		}
	}
}

func TestDeleteTask(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)

	task := Task{Title: "Eliminar", Priority: "low"}
	if err := CreateTask(ctx, db, &task); err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}
	if err := DeleteTask(ctx, db, task.ID); err != nil {
		t.Fatalf("DeleteTask() error = %v", err)
	}

	tasks, err := GetTasks(ctx, db)
	if err != nil {
		t.Fatalf("GetTasks() error = %v", err)
	}
	if len(tasks) != 0 {
		t.Fatalf("GetTasks() returned %d tasks after deletion, want 0", len(tasks))
	}
}

func TestTaskOperationsReturnErrTaskNotFound(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)
	missingID := int64(999)

	tests := []struct {
		name string
		run  func() error
	}{
		{
			name: "update",
			run: func() error {
				return UpdateTask(ctx, db, Task{
					ID:       missingID,
					Title:    "No existe",
					Priority: "medium",
				})
			},
		},
		{
			name: "toggle",
			run:  func() error { return ToggleTask(ctx, db, missingID) },
		},
		{
			name: "delete",
			run:  func() error { return DeleteTask(ctx, db, missingID) },
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.run(); !errors.Is(err, ErrTaskNotFound) {
				t.Fatalf("operation error = %v, want ErrTaskNotFound", err)
			}
		})
	}
}

func TestSeedTasksFromJSONIntoEmptyDatabase(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)

	seededTasks := readFixtureTasks(t)
	if err := SeedTasksFromJSON(ctx, db, filepath.Join("data", "tasks.json")); err != nil {
		t.Fatalf("SeedTasksFromJSON() error = %v", err)
	}

	got, err := GetTasks(ctx, db)
	if err != nil {
		t.Fatalf("GetTasks() error = %v", err)
	}
	sortTasksByIDDescending(seededTasks)
	if !reflect.DeepEqual(got, seededTasks) {
		t.Fatalf("seeded tasks = %#v, want %#v", got, seededTasks)
	}
}

func TestSeedTasksFromJSONDoesNotDuplicateExistingRecords(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)

	seedPath := filepath.Join("data", "tasks.json")
	if err := SeedTasksFromJSON(ctx, db, seedPath); err != nil {
		t.Fatalf("initial SeedTasksFromJSON() error = %v", err)
	}
	before, err := GetTasks(ctx, db)
	if err != nil {
		t.Fatalf("GetTasks() before retry error = %v", err)
	}

	if err := SeedTasksFromJSON(ctx, db, seedPath); err != nil {
		t.Fatalf("repeated SeedTasksFromJSON() error = %v", err)
	}
	after, err := GetTasks(ctx, db)
	if err != nil {
		t.Fatalf("GetTasks() after retry error = %v", err)
	}
	if !reflect.DeepEqual(after, before) {
		t.Fatalf("tasks after repeated seed = %#v, want unchanged tasks %#v", after, before)
	}
}

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "tasks.db")
	db, err := OpenDB(context.Background(), dbPath)
	if err != nil {
		t.Fatalf("OpenDB(%q) error = %v", dbPath, err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})
	return db
}

func readFixtureTasks(t *testing.T) []Task {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("data", "tasks.json"))
	if err != nil {
		t.Fatalf("read task fixture: %v", err)
	}
	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		t.Fatalf("decode task fixture: %v", err)
	}
	return tasks
}

func sortTasksByIDDescending(tasks []Task) {
	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].ID > tasks[j].ID
	})
}
