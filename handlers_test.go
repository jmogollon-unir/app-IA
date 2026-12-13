package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestServerRoutesAndTaskFilters(t *testing.T) {
	db, err := OpenDB(context.Background(), filepath.Join(t.TempDir(), "tasks.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	for _, task := range []Task{
		{Title: "Pending high", Priority: "high"},
		{Title: "Completed high", Priority: "high", Completed: true},
		{Title: "Pending low", Priority: "low"},
	} {
		if err := CreateTask(context.Background(), db, &task); err != nil {
			t.Fatal(err)
		}
	}

	handler := newServerHandler(db)
	response := serveRequest(handler, http.MethodGet, "/api/v1/tasks?status=pending&priority=high", "")
	if response.Code != http.StatusOK {
		t.Fatalf("GET filtered tasks status = %d, want %d", response.Code, http.StatusOK)
	}
	var tasks []Task
	if err := json.Unmarshal(response.Body.Bytes(), &tasks); err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].Title != "Pending high" {
		t.Fatalf("filtered tasks = %+v, want only Pending high", tasks)
	}

	response = serveRequest(handler, http.MethodPost, "/api/v1/tasks", `{"title":"  "}`)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("POST empty title status = %d, want %d", response.Code, http.StatusBadRequest)
	}

	response = serveRequest(handler, http.MethodPost, "/api/v1/tasks", `{"title":"Created from API","priority":"medium"}`)
	if response.Code != http.StatusCreated {
		t.Fatalf("POST task status = %d, want %d: %s", response.Code, http.StatusCreated, response.Body.String())
	}
	var created Task
	if err := json.Unmarshal(response.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}

	response = serveRequest(handler, http.MethodPut, "/api/v1/tasks/"+intString(created.ID), `{"title":" "}`)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("PUT empty title status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	response = serveRequest(handler, http.MethodPut, "/api/v1/tasks/"+intString(created.ID), `{"title":"Updated","priority":"medium"}`)
	if response.Code != http.StatusNoContent {
		t.Fatalf("PUT task status = %d, want %d", response.Code, http.StatusNoContent)
	}
	response = serveRequest(handler, http.MethodPatch, "/api/v1/tasks/"+intString(created.ID)+"/toggle", "")
	if response.Code != http.StatusNoContent {
		t.Fatalf("PATCH toggle status = %d, want %d", response.Code, http.StatusNoContent)
	}
	response = serveRequest(handler, http.MethodDelete, "/api/v1/tasks/"+intString(created.ID), "")
	if response.Code != http.StatusNoContent {
		t.Fatalf("DELETE task status = %d, want %d", response.Code, http.StatusNoContent)
	}
	response = serveRequest(handler, http.MethodDelete, "/api/v1/tasks/"+intString(created.ID), "")
	if response.Code != http.StatusNotFound {
		t.Fatalf("DELETE missing task status = %d, want %d", response.Code, http.StatusNotFound)
	}

	response = serveRequest(handler, http.MethodGet, "/app", "")
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "Gestor de tareas") {
		t.Fatalf("GET /app status = %d, body = %q", response.Code, response.Body.String())
	}
	response = serveRequest(handler, http.MethodGet, "/", "")
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "<title>Mis tareas | Gestor de tareas</title>") {
		t.Fatalf("GET / status = %d, body = %q", response.Code, response.Body.String())
	}
}

func serveRequest(handler http.Handler, method, target, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func intString(value int64) string {
	return strconv.FormatInt(value, 10)
}
