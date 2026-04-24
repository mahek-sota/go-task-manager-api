package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

// Task represents a single to-do item.
type Task struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Completed bool   `json:"completed"`
}

// Initialize as empty slice (so JSON returns [] instead of null)
var tasks = []Task{}
var nextID = 1

// Utility: send JSON response
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// Utility: send error as JSON
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}

// GET /tasks
func getTasks(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, tasks)
}

// POST /tasks
func createTask(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var newTask Task

	err := json.NewDecoder(r.Body).Decode(&newTask)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if newTask.Name == "" {
		writeError(w, http.StatusBadRequest, "Task name is required")
		return
	}

	newTask.ID = nextID
	nextID++
	tasks = append(tasks, newTask)

	writeJSON(w, http.StatusCreated, newTask)
}

// DELETE /tasks?id=1
func deleteTask(w http.ResponseWriter, r *http.Request) {
	idValue := r.URL.Query().Get("id")

	if idValue == "" {
		writeError(w, http.StatusBadRequest, "Task ID is required")
		return
	}

	id, err := strconv.Atoi(idValue)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid task ID")
		return
	}

	for index, task := range tasks {
		if task.ID == id {
			tasks = append(tasks[:index], tasks[index+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	writeError(w, http.StatusNotFound, "Task not found")
}

// Route handler
func tasksHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getTasks(w, r)
	case http.MethodPost:
		createTask(w, r)
	case http.MethodDelete:
		deleteTask(w, r)
	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func main() {
	http.HandleFunc("/tasks", tasksHandler)

	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}