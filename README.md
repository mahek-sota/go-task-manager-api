# Go Task Manager API

A simple in-memory task manager REST API built with Go's standard `net/http` library. Supports creating, listing, and deleting tasks.

## Requirements

- Go 1.22 or higher

## Running the Server

```bash
go run main.go
```

The server starts on `http://localhost:8080`.

## Data Model

```json
{
  "id": 1,
  "name": "Write documentation",
  "completed": false
}
```

| Field       | Type    | Description                          |
|-------------|---------|--------------------------------------|
| `id`        | int     | Auto-generated task ID               |
| `name`      | string  | Task name (required on create)       |
| `completed` | bool    | Completion status                    |

## Endpoints

All endpoints live at `/tasks`.

### `GET /tasks`

Returns all tasks as a JSON array.

- **200 OK** — list of tasks (possibly empty)

### `POST /tasks`

Creates a new task. Body must be JSON with a non-empty `name`.

- **201 Created** — returns the created task with assigned `id`
- **400 Bad Request** — invalid body or missing `name`

### `DELETE /tasks?id={id}`

Deletes the task with the given ID.

- **204 No Content** — task deleted
- **400 Bad Request** — missing or non-integer `id`
- **404 Not Found** — no task with that ID

Any other method returns **405 Method Not Allowed**.

## Test Cases

The following `curl` commands exercise the API end-to-end. Run them against a freshly started server.

### 1. List tasks (empty)

```bash
curl -i http://localhost:8080/tasks
```

**Expected:** `200 OK`, body `null` or `[]`.

### 2. Create a task

```bash
curl -i -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{"name":"Write docs","completed":false}'
```

**Expected:** `201 Created`, body includes `"id":1`.

### 3. Create another task

```bash
curl -i -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{"name":"Ship feature"}'
```

**Expected:** `201 Created`, body includes `"id":2`.

### 4. List tasks (populated)

```bash
curl -i http://localhost:8080/tasks
```

**Expected:** `200 OK`, body is a JSON array containing both tasks.

### 5. Create with missing name → 400

```bash
curl -i -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{"completed":true}'
```

**Expected:** `400 Bad Request`, message `Task name is required`.

### 6. Create with invalid JSON → 400

```bash
curl -i -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d 'not-json'
```

**Expected:** `400 Bad Request`, message `Invalid request body`.

### 7. Delete existing task

```bash
curl -i -X DELETE "http://localhost:8080/tasks?id=1"
```

**Expected:** `204 No Content`.

### 8. Delete non-existent task → 404

```bash
curl -i -X DELETE "http://localhost:8080/tasks?id=999"
```

**Expected:** `404 Not Found`, message `Task not found`.

### 9. Delete with invalid ID → 400

```bash
curl -i -X DELETE "http://localhost:8080/tasks?id=abc"
```

**Expected:** `400 Bad Request`, message `Invalid task ID`.

### 10. Unsupported method → 405

```bash
curl -i -X PUT http://localhost:8080/tasks
```

**Expected:** `405 Method Not Allowed`.

## Notes / Limitations

- Storage is in-memory; all tasks are lost when the server restarts.
- Not concurrency-safe — the global `tasks` slice and `nextID` are accessed without a mutex.
- There is no endpoint to update a task or mark it completed after creation.
