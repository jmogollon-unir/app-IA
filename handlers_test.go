package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetTasksListAndFilters(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()

	fixtures := []Task{
		{Title: "Pendiente alta", Priority: "high"},
		{Title: "Completada alta", Priority: "high", Completed: true},
		{Title: "Pendiente baja", Priority: "low"},
		{Title: "Completada media", Priority: "medium", Completed: true},
	}
	for i := range fixtures {
		if err := CreateTask(ctx, db, &fixtures[i]); err != nil {
			t.Fatalf("CreateTask(%q) error = %v", fixtures[i].Title, err)
		}
	}

	handler := newServerHandler(db)
	tests := []struct {
		name       string
		query      string
		wantTitles []string
		wantStatus int
	}{
		{
			name:       "all tasks",
			wantTitles: []string{"Completada media", "Pendiente baja", "Completada alta", "Pendiente alta"},
			wantStatus: http.StatusOK,
		},
		{
			name:       "pending tasks",
			query:      "?status=pending",
			wantTitles: []string{"Pendiente baja", "Pendiente alta"},
			wantStatus: http.StatusOK,
		},
		{
			name:       "completed tasks",
			query:      "?status=completed",
			wantTitles: []string{"Completada media", "Completada alta"},
			wantStatus: http.StatusOK,
		},
		{
			name:       "priority high",
			query:      "?priority=high",
			wantTitles: []string{"Completada alta", "Pendiente alta"},
			wantStatus: http.StatusOK,
		},
		{
			name:       "pending and high priority",
			query:      "?status=pending&priority=high",
			wantTitles: []string{"Pendiente alta"},
			wantStatus: http.StatusOK,
		},
		{
			name:       "completed and low priority with no matches",
			query:      "?status=completed&priority=low",
			wantTitles: []string{},
			wantStatus: http.StatusOK,
		},
		{
			name:       "invalid status",
			query:      "?status=archived",
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := performRequest(handler, http.MethodGet, "/api/v1/tasks"+test.query, "")
			if response.Code != test.wantStatus {
				t.Fatalf("GET status = %d, want %d; body = %s", response.Code, test.wantStatus, response.Body.String())
			}
			if test.wantStatus != http.StatusOK {
				assertJSONError(t, response)
				return
			}

			tasks := decodeTasks(t, response)
			gotTitles := make([]string, len(tasks))
			for i, task := range tasks {
				gotTitles[i] = task.Title
			}
			if strings.Join(gotTitles, "|") != strings.Join(test.wantTitles, "|") {
				t.Fatalf("task titles = %v, want %v", gotTitles, test.wantTitles)
			}
		})
	}
}

func TestPostTaskValidationAndPersistence(t *testing.T) {
	db := newTestDB(t)
	handler := newServerHandler(db)

	response := performRequest(handler, http.MethodPost, "/api/v1/tasks", `{
		"title": "Nueva tarea",
		"description": "Detalle",
		"priority": "high",
		"completed": false,
		"due_date": "2026-12-24"
	}`)
	if response.Code != http.StatusCreated {
		t.Fatalf("POST valid task status = %d, want %d; body = %s", response.Code, http.StatusCreated, response.Body.String())
	}
	assertJSONContentType(t, response)

	var created Task
	if err := json.Unmarshal(response.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created task: %v", err)
	}
	if created.ID <= 0 || created.CreatedAt == "" {
		t.Fatalf("created task missing generated fields: %+v", created)
	}
	if created.Title != "Nueva tarea" ||
		created.Description != "Detalle" ||
		created.Priority != "high" ||
		created.Completed ||
		created.DueDate != "2026-12-24" {
		t.Fatalf("created task = %+v, want submitted fields", created)
	}

	tasks := getTasksFromDB(t, db)
	if len(tasks) != 1 || tasks[0] != created {
		t.Fatalf("persisted tasks = %+v, want created task %+v", tasks, created)
	}

	for _, test := range []struct {
		name string
		body string
	}{
		{name: "empty title", body: `{"title":"  "}`},
		{name: "invalid JSON", body: `{"title":`},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := performRequest(handler, http.MethodPost, "/api/v1/tasks", test.body)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("POST invalid task status = %d, want %d; body = %s", response.Code, http.StatusBadRequest, response.Body.String())
			}
			assertJSONError(t, response)
			if got := getTasksFromDB(t, db); len(got) != 1 {
				t.Fatalf("invalid POST persisted tasks: got %d, want 1", len(got))
			}
		})
	}
}

func TestPutTaskSuccessAndErrors(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	task := Task{Title: "Antes", Description: "Antigua", Priority: "low", DueDate: "2026-12-20"}
	if err := CreateTask(ctx, db, &task); err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}
	handler := newServerHandler(db)

	body := `{"title":"Después","description":"Actualizada","priority":"high","completed":true,"due_date":"2026-12-31"}`
	response := performRequest(handler, http.MethodPut, fmt.Sprintf("/api/v1/tasks/%d", task.ID), body)
	if response.Code != http.StatusNoContent {
		t.Fatalf("PUT task status = %d, want %d; body = %s", response.Code, http.StatusNoContent, response.Body.String())
	}
	updated := getTaskByID(t, db, task.ID)
	if updated.Title != "Después" ||
		updated.Description != "Actualizada" ||
		updated.Priority != "high" ||
		!updated.Completed ||
		updated.DueDate != "2026-12-31" {
		t.Fatalf("persisted task after PUT = %+v, want updated fields", updated)
	}

	assertTaskEndpointError(t, handler, http.MethodPut, "/api/v1/tasks/999", body, http.StatusNotFound)
	assertTaskEndpointError(t, handler, http.MethodPut, "/api/v1/tasks/no-es-un-id", body, http.StatusBadRequest)
}

func TestPatchToggleTaskSuccessAndErrors(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	task := Task{Title: "Alternar", Priority: "medium"}
	if err := CreateTask(ctx, db, &task); err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}
	handler := newServerHandler(db)

	response := performRequest(handler, http.MethodPatch, fmt.Sprintf("/api/v1/tasks/%d/toggle", task.ID), "")
	if response.Code != http.StatusNoContent {
		t.Fatalf("PATCH toggle status = %d, want %d; body = %s", response.Code, http.StatusNoContent, response.Body.String())
	}
	if updated := getTaskByID(t, db, task.ID); !updated.Completed {
		t.Fatalf("task after successful toggle = %+v, want completed", updated)
	}

	assertTaskEndpointError(t, handler, http.MethodPatch, "/api/v1/tasks/999/toggle", "", http.StatusNotFound)
	assertTaskEndpointError(t, handler, http.MethodPatch, "/api/v1/tasks/no-es-un-id/toggle", "", http.StatusBadRequest)
}

func TestDeleteTaskSuccessAndErrors(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	task := Task{Title: "Eliminar", Priority: "low"}
	if err := CreateTask(ctx, db, &task); err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}
	handler := newServerHandler(db)

	response := performRequest(handler, http.MethodDelete, fmt.Sprintf("/api/v1/tasks/%d", task.ID), "")
	if response.Code != http.StatusNoContent {
		t.Fatalf("DELETE task status = %d, want %d; body = %s", response.Code, http.StatusNoContent, response.Body.String())
	}
	if tasks := getTasksFromDB(t, db); len(tasks) != 0 {
		t.Fatalf("tasks after DELETE = %+v, want empty list", tasks)
	}

	assertTaskEndpointError(t, handler, http.MethodDelete, "/api/v1/tasks/999", "", http.StatusNotFound)
	assertTaskEndpointError(t, handler, http.MethodDelete, "/api/v1/tasks/no-es-un-id", "", http.StatusBadRequest)
}

func TestRootAndAppPages(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	task := Task{Title: "Tarea visible en el panel", Description: "Detalle del panel", Priority: "medium"}
	if err := CreateTask(ctx, db, &task); err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}
	handler := newServerHandler(db)

	rootResponse := performRequest(handler, http.MethodGet, "/", "")
	if rootResponse.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want %d", rootResponse.Code, http.StatusOK)
	}
	if contentType := rootResponse.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "text/html") {
		t.Fatalf("GET / Content-Type = %q, want text/html", contentType)
	}
	if body := rootResponse.Body.String(); !strings.Contains(body, "<title>Mis tareas | Gestor de tareas</title>") ||
		!strings.Contains(body, `id="create-form"`) {
		t.Fatalf("GET / did not serve static/index.html; body = %s", body)
	}

	appResponse := performRequest(handler, http.MethodGet, "/app", "")
	if appResponse.Code != http.StatusOK {
		t.Fatalf("GET /app status = %d, want %d", appResponse.Code, http.StatusOK)
	}
	if contentType := appResponse.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "text/html") {
		t.Fatalf("GET /app Content-Type = %q, want text/html", contentType)
	}
	if body := appResponse.Body.String(); !strings.Contains(body, "Gestor de tareas") ||
		!strings.Contains(body, task.Title) ||
		!strings.Contains(body, task.Description) {
		t.Fatalf("GET /app did not render task data; body = %s", body)
	}
}

func assertTaskEndpointError(t *testing.T, handler http.Handler, method, target, body string, wantStatus int) {
	t.Helper()

	response := performRequest(handler, method, target, body)
	if response.Code != wantStatus {
		t.Fatalf("%s %s status = %d, want %d; body = %s", method, target, response.Code, wantStatus, response.Body.String())
	}
	assertJSONError(t, response)
}

func assertJSONError(t *testing.T, response *httptest.ResponseRecorder) {
	t.Helper()

	assertJSONContentType(t, response)
	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode JSON error response: %v; body = %s", err, response.Body.String())
	}
	if body.Error == "" {
		t.Fatalf("JSON error response has empty error field: %s", response.Body.String())
	}
}

func assertJSONContentType(t *testing.T, response *httptest.ResponseRecorder) {
	t.Helper()

	if contentType := response.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "application/json") {
		t.Fatalf("Content-Type = %q, want application/json", contentType)
	}
}

func decodeTasks(t *testing.T, response *httptest.ResponseRecorder) []Task {
	t.Helper()

	assertJSONContentType(t, response)
	var tasks []Task
	if err := json.Unmarshal(response.Body.Bytes(), &tasks); err != nil {
		t.Fatalf("decode task list: %v; body = %s", err, response.Body.String())
	}
	return tasks
}

func getTasksFromDB(t *testing.T, db *sql.DB) []Task {
	t.Helper()

	tasks, err := GetTasks(context.Background(), db)
	if err != nil {
		t.Fatalf("GetTasks() error = %v", err)
	}
	return tasks
}

func getTaskByID(t *testing.T, db *sql.DB, id int64) Task {
	t.Helper()

	tasks, err := GetTasks(context.Background(), db)
	if err != nil {
		t.Fatalf("GetTasks() error = %v", err)
	}
	for _, task := range tasks {
		if task.ID == id {
			return task
		}
	}
	t.Fatalf("task ID %d not found", id)
	return Task{}
}

func performRequest(handler http.Handler, method, target, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
