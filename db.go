package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

var ErrTaskNotFound = errors.New("task not found")

type Task struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Priority    string `json:"priority"`
	Completed   bool   `json:"completed"`
	DueDate     string `json:"due_date"`
	CreatedAt   string `json:"created_at"`
}

func OpenDB(ctx context.Context, path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(1)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	if err := InitDB(ctx, db); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func InitDB(ctx context.Context, db *sql.DB) error {
	const schema = `
		CREATE TABLE IF NOT EXISTS tasks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			priority TEXT NOT NULL DEFAULT 'medium',
			completed INTEGER NOT NULL DEFAULT 0 CHECK (completed IN (0, 1)),
			due_date TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("create tasks table: %w", err)
	}
	return nil
}

func SeedTasksFromJSON(ctx context.Context, db *sql.DB, path string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin task seed transaction: %w", err)
	}
	defer tx.Rollback()

	var taskCount int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM tasks`).Scan(&taskCount); err != nil {
		return fmt.Errorf("check existing tasks: %w", err)
	}
	if taskCount > 0 {
		return nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read task seed file: %w", err)
	}

	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return fmt.Errorf("decode task seed file: %w", err)
	}
	for _, task := range tasks {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO tasks (id, title, description, priority, completed, due_date, created_at)
			VALUES (NULLIF(?, 0), ?, ?, ?, ?, ?, COALESCE(NULLIF(?, ''), CURRENT_TIMESTAMP))
		`,
			task.ID,
			task.Title,
			task.Description,
			task.Priority,
			task.Completed,
			task.DueDate,
			task.CreatedAt,
		); err != nil {
			return fmt.Errorf("insert seeded task: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit task seed transaction: %w", err)
	}
	return nil
}

func GetTasks(ctx context.Context, db *sql.DB) ([]Task, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, title, description, priority, completed, due_date, created_at
		FROM tasks
		ORDER BY id DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("get tasks: %w", err)
	}
	defer rows.Close()

	tasks := make([]Task, 0)
	for rows.Next() {
		var task Task
		if err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Description,
			&task.Priority,
			&task.Completed,
			&task.DueDate,
			&task.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tasks: %w", err)
	}

	return tasks, nil
}

func CreateTask(ctx context.Context, db *sql.DB, task *Task) error {
	err := db.QueryRowContext(ctx, `
		INSERT INTO tasks (title, description, priority, completed, due_date)
		VALUES (?, ?, ?, ?, ?)
		RETURNING id, created_at
	`,
		task.Title,
		task.Description,
		task.Priority,
		task.Completed,
		task.DueDate,
	).Scan(&task.ID, &task.CreatedAt)
	if err != nil {
		return fmt.Errorf("create task: %w", err)
	}
	return nil
}

func UpdateTask(ctx context.Context, db *sql.DB, task Task) error {
	result, err := db.ExecContext(ctx, `
		UPDATE tasks
		SET title = ?, description = ?, priority = ?, completed = ?, due_date = ?
		WHERE id = ?
	`,
		task.Title,
		task.Description,
		task.Priority,
		task.Completed,
		task.DueDate,
		task.ID,
	)
	if err != nil {
		return fmt.Errorf("update task: %w", err)
	}
	return requireTaskExists(result)
}

func ToggleTask(ctx context.Context, db *sql.DB, id int64) error {
	result, err := db.ExecContext(ctx, `
		UPDATE tasks
		SET completed = CASE completed WHEN 0 THEN 1 ELSE 0 END
		WHERE id = ?
	`, id)
	if err != nil {
		return fmt.Errorf("toggle task: %w", err)
	}
	return requireTaskExists(result)
}

func DeleteTask(ctx context.Context, db *sql.DB, id int64) error {
	result, err := db.ExecContext(ctx, `DELETE FROM tasks WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}
	return requireTaskExists(result)
}

func requireTaskExists(result sql.Result) error {
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check affected tasks: %w", err)
	}
	if rowsAffected == 0 {
		return ErrTaskNotFound
	}
	return nil
}
