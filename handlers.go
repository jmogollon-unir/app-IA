package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type taskInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Priority    string `json:"priority"`
	Completed   bool   `json:"completed"`
	DueDate     string `json:"due_date"`
}

type apiError struct {
	Error string `json:"error"`
}

type handlers struct {
	db       *sql.DB
	template *template.Template
}

var appTemplate = template.Must(template.New("app").Parse(`<!doctype html>
<html lang="es">
<head>
	<meta charset="utf-8">
	<meta name="viewport" content="width=device-width, initial-scale=1">
	<title>Gestor de tareas</title>
	<style>
		body { font: 16px/1.5 system-ui, sans-serif; margin: 2rem auto; max-width: 56rem; padding: 0 1rem; color: #202124; }
		form { margin: 1rem 0; }
		input, textarea, select, button { font: inherit; margin: .25rem; padding: .45rem; }
		li { margin: .75rem 0; }
		.completed { text-decoration: line-through; color: #666; }
	</style>
</head>
<body>
	<main>
		<h1>Gestor de tareas</h1>
		<form action="/app/tasks" method="post">
			<label>Título <input name="title" required maxlength="200"></label>
			<label>Descripción <input name="description"></label>
			<label>Prioridad
				<select name="priority">
					<option value="low">Baja</option>
					<option value="medium" selected>Media</option>
					<option value="high">Alta</option>
				</select>
			</label>
			<label>Fecha límite <input name="due_date" type="date"></label>
			<button type="submit">Crear tarea</button>
		</form>
		{{if .Error}}<p role="alert">{{.Error}}</p>{{end}}
		{{if .Tasks}}
		<ul>
			{{range .Tasks}}
			<li>
				<span class="{{if .Completed}}completed{{end}}"><strong>{{.Title}}</strong></span>
				{{if .Description}}— {{.Description}}{{end}}
				<span>(prioridad: {{.Priority}}{{if .DueDate}}, vence: {{.DueDate}}{{end}})</span>
				<form action="/app/tasks/{{.ID}}/toggle" method="post">
					<button type="submit">{{if .Completed}}Reabrir{{else}}Completar{{end}}</button>
				</form>
				<form action="/app/tasks/{{.ID}}/delete" method="post">
					<button type="submit">Eliminar</button>
				</form>
			</li>
			{{end}}
		</ul>
		{{else}}
		<p>No hay tareas todavía.</p>
		{{end}}
		<p><a href="/">Inicio</a> · <a href="/api/v1/tasks">Ver API JSON</a></p>
	</main>
</body>
</html>`))

func NewHandler(db *sql.DB) http.Handler {
	h := &handlers{db: db, template: appTemplate}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/tasks", h.getTasks)
	mux.HandleFunc("POST /api/v1/tasks", h.createTask)
	mux.HandleFunc("PUT /api/v1/tasks/{id}", h.updateTask)
	mux.HandleFunc("PATCH /api/v1/tasks/{id}/toggle", h.toggleTask)
	mux.HandleFunc("DELETE /api/v1/tasks/{id}", h.deleteTask)

	mux.HandleFunc("GET /app", h.app)
	mux.HandleFunc("POST /app/tasks", h.createTaskFromForm)
	mux.HandleFunc("POST /app/tasks/{id}/toggle", h.toggleTaskFromForm)
	mux.HandleFunc("POST /app/tasks/{id}/delete", h.deleteTaskFromForm)

	return mux
}

func (h *handlers) getTasks(w http.ResponseWriter, r *http.Request) {
	status := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))
	if status != "" && status != "completed" && status != "pending" && status != "true" && status != "false" {
		writeJSONError(w, http.StatusBadRequest, "status debe ser completed, pending, true o false")
		return
	}
	priority := strings.TrimSpace(r.URL.Query().Get("priority"))

	tasks, err := GetTasks(r.Context(), h.db)
	if err != nil {
		log.Printf("get tasks: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "no se pudieron obtener las tareas")
		return
	}

	filtered := make([]Task, 0, len(tasks))
	for _, task := range tasks {
		if status == "completed" || status == "true" {
			if !task.Completed {
				continue
			}
		} else if status == "pending" || status == "false" {
			if task.Completed {
				continue
			}
		}
		if priority != "" && !strings.EqualFold(task.Priority, priority) {
			continue
		}
		filtered = append(filtered, task)
	}

	writeJSON(w, http.StatusOK, filtered)
}

func (h *handlers) createTask(w http.ResponseWriter, r *http.Request) {
	var input taskInput
	if !decodeJSON(w, r, &input) {
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		writeJSONError(w, http.StatusBadRequest, "title no puede estar vacío")
		return
	}

	task := Task{
		Title:       input.Title,
		Description: input.Description,
		Priority:    input.Priority,
		Completed:   input.Completed,
		DueDate:     input.DueDate,
	}
	if err := CreateTask(r.Context(), h.db, &task); err != nil {
		log.Printf("create task: %v", err)
		writeJSONError(w, http.StatusInternalServerError, "no se pudo crear la tarea")
		return
	}
	writeJSON(w, http.StatusCreated, task)
}

func (h *handlers) updateTask(w http.ResponseWriter, r *http.Request) {
	id, ok := taskID(w, r)
	if !ok {
		return
	}

	var input taskInput
	if !decodeJSON(w, r, &input) {
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		writeJSONError(w, http.StatusBadRequest, "title no puede estar vacío")
		return
	}

	task := Task{
		ID:          id,
		Title:       input.Title,
		Description: input.Description,
		Priority:    input.Priority,
		Completed:   input.Completed,
		DueDate:     input.DueDate,
	}
	if err := UpdateTask(r.Context(), h.db, task); err != nil {
		writeTaskError(w, err, "no se pudo actualizar la tarea")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handlers) toggleTask(w http.ResponseWriter, r *http.Request) {
	id, ok := taskID(w, r)
	if !ok {
		return
	}
	if err := ToggleTask(r.Context(), h.db, id); err != nil {
		writeTaskError(w, err, "no se pudo cambiar el estado de la tarea")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handlers) deleteTask(w http.ResponseWriter, r *http.Request) {
	id, ok := taskID(w, r)
	if !ok {
		return
	}
	if err := DeleteTask(r.Context(), h.db, id); err != nil {
		writeTaskError(w, err, "no se pudo eliminar la tarea")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handlers) app(w http.ResponseWriter, r *http.Request) {
	tasks, err := GetTasks(r.Context(), h.db)
	if err != nil {
		log.Printf("render task panel: %v", err)
		http.Error(w, "No se pudieron cargar las tareas.", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.template.Execute(w, struct {
		Tasks []Task
		Error string
	}{Tasks: tasks}); err != nil {
		log.Printf("render task panel template: %v", err)
		return
	}
}

func (h *handlers) createTaskFromForm(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Formulario no válido.", http.StatusBadRequest)
		return
	}
	title := strings.TrimSpace(r.FormValue("title"))
	if title == "" {
		http.Error(w, "El título no puede estar vacío.", http.StatusBadRequest)
		return
	}

	task := &Task{
		Title:       title,
		Description: r.FormValue("description"),
		Priority:    r.FormValue("priority"),
		DueDate:     r.FormValue("due_date"),
	}
	if task.Priority == "" {
		task.Priority = "medium"
	}
	if err := CreateTask(r.Context(), h.db, task); err != nil {
		log.Printf("create task from form: %v", err)
		http.Error(w, "No se pudo crear la tarea.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/app", http.StatusSeeOther)
}

func (h *handlers) toggleTaskFromForm(w http.ResponseWriter, r *http.Request) {
	id, ok := taskID(w, r)
	if !ok {
		http.Error(w, "Identificador de tarea no válido.", http.StatusBadRequest)
		return
	}
	if err := ToggleTask(r.Context(), h.db, id); err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "No se pudo cambiar el estado de la tarea.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/app", http.StatusSeeOther)
}

func (h *handlers) deleteTaskFromForm(w http.ResponseWriter, r *http.Request) {
	id, ok := taskID(w, r)
	if !ok {
		http.Error(w, "Identificador de tarea no válido.", http.StatusBadRequest)
		return
	}
	if err := DeleteTask(r.Context(), h.db, id); err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "No se pudo eliminar la tarea.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/app", http.StatusSeeOther)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			writeJSONError(w, http.StatusRequestEntityTooLarge, "el cuerpo de la solicitud supera 1 MiB")
			return false
		}
		writeJSONError(w, http.StatusBadRequest, "JSON no válido")
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeJSONError(w, http.StatusBadRequest, "el cuerpo debe contener un único objeto JSON")
		return false
	}
	return true
}

func taskID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeJSONError(w, http.StatusBadRequest, "id de tarea no válido")
		return 0, false
	}
	return id, true
}

func writeTaskError(w http.ResponseWriter, err error, message string) {
	if errors.Is(err, ErrTaskNotFound) {
		writeJSONError(w, http.StatusNotFound, "tarea no encontrada")
		return
	}
	log.Printf("%s: %v", message, err)
	writeJSONError(w, http.StatusInternalServerError, message)
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, apiError{Error: message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	var buffer bytes.Buffer
	if err := json.NewEncoder(&buffer).Encode(value); err != nil {
		http.Error(w, fmt.Sprintf("no se pudo codificar la respuesta: %v", err), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(buffer.Bytes())
}
