package main

// Imports required for JSON encoding/decoding, logging, HTTP server,
// and converting string query parameters to integers.
import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

// Task represents a single to-do item.
// The struct tags control how fields are serialized to/from JSON.
type Task struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Completed bool   `json:"completed"`
}

// In-memory storage for tasks. Data is not persisted and will reset
// whenever the server restarts.
var tasks []Task

// nextID is a simple auto-incrementing counter used to assign unique IDs
// to newly created tasks.
var nextID = 1

// getTasks handles GET /tasks and responds with the full list of tasks
// encoded as JSON.
func getTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}

// createTask handles POST /tasks. It decodes a Task from the request body,
// validates it, assigns a new ID, appends it to the list, and returns the
// newly created task with a 201 Created status.
func createTask(w http.ResponseWriter, r *http.Request) {
	var newTask Task

	// Decode the JSON body into newTask. Malformed JSON yields a 400.
	err := json.NewDecoder(r.Body).Decode(&newTask)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Name is the only required field; reject empty submissions.
	if newTask.Name == "" {
		http.Error(w, "Task name is required", http.StatusBadRequest)
		return
	}

	// Assign the next available ID and advance the counter.
	newTask.ID = nextID
	nextID++
	tasks = append(tasks, newTask)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newTask)
}

// deleteTask handles DELETE /tasks?id=<n>. It looks up the task by ID
// and removes it from the slice, returning 204 No Content on success or
// 404 if no matching task is found.
func deleteTask(w http.ResponseWriter, r *http.Request) {
	// Read the "id" query parameter from the URL.
	idValue := r.URL.Query().Get("id")

	// Convert the id string to an integer; non-numeric values yield a 400.
	id, err := strconv.Atoi(idValue)
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	// Linear search through the slice to find the matching task.
	for index, task := range tasks {
		if task.ID == id {
			// Remove the element at `index` by concatenating the slices
			// before and after it.
			tasks = append(tasks[:index], tasks[index+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.Error(w, "Task not found", http.StatusNotFound)
}

// tasksHandler is the single entry point registered for the /tasks route.
// It dispatches the request to the appropriate handler based on the HTTP
// method, and returns 405 Method Not Allowed for anything unsupported.
func tasksHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getTasks(w, r)
	case http.MethodPost:
		createTask(w, r)
	case http.MethodDelete:
		deleteTask(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// main wires up the /tasks route and starts the HTTP server on port 8080.
// log.Fatal ensures the process exits with an error if ListenAndServe fails.
func main() {
	http.HandleFunc("/tasks", tasksHandler)

	log.Println("Server is running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
