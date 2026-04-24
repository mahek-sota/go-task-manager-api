# Go Language Notes & Fundamentals

A quick-reference guide for important Go concepts, tailored to understanding the code in this project.

---

## 1. What is Go?

**Go** (also called **Golang**) is an open-source, statically typed, compiled programming language developed by Google in **2007** and publicly released in **2009**. It was designed by Robert Griesemer, Rob Pike, and Ken Thompson.

### Why Go?

Google created Go to solve real-world problems they were running into with languages like C++, Java, and Python at scale:

- **Fast compilation** — C++ builds at Google were taking far too long.
- **Simplicity** — fewer features, less syntax noise, easier to read.
- **Built-in concurrency** — handling thousands of network requests was painful in traditional languages.
- **Safety** — memory safety via garbage collection, no pointer arithmetic.
- **Performance** — compiled to native machine code, close to C/C++ speeds.

### Where Go shines

- Web servers and REST APIs (like this project!)
- Cloud-native tools (Docker, Kubernetes, Terraform are all written in Go)
- CLI tools
- Microservices
- Networking tools
- DevOps tooling

---

## 2. Key Features of Go

| Feature | Description |
|---|---|
| **Statically typed** | Types are checked at compile time. |
| **Compiled** | Produces a single binary with no runtime dependencies. |
| **Garbage collected** | You don't manually free memory. |
| **Concurrency** | Goroutines and channels built into the language. |
| **Fast compilation** | Seconds, not minutes. |
| **Standard library** | Huge — you often don't need third-party packages. |
| **Cross-platform** | Easy to compile for Linux, macOS, Windows, ARM, etc. |
| **Opinionated** | `gofmt` enforces one standard style; no debates over formatting. |

---

## 3. Program Structure

Every Go file starts like this:

```go
package main   // declares the package

import "fmt"   // imports other packages

func main() {  // entry point for executables
    fmt.Println("Hello, World!")
}
```

- `package main` — special package name; tells Go this compiles to an executable.
- Any other name creates a reusable library.
- `func main()` — the entry point; every executable must have one.

---

## 4. Variables & Types

### Declaration

```go
var name string = "Alice"   // explicit type
var age = 30                // type inferred
count := 10                 // short form, only inside functions
```

### Basic Types

- **Integers**: `int`, `int8`, `int16`, `int32`, `int64`, `uint`, etc.
- **Floats**: `float32`, `float64`
- **Strings**: `string` (immutable, UTF-8)
- **Booleans**: `bool` (`true` / `false`)
- **Bytes/Runes**: `byte` (alias for `uint8`), `rune` (alias for `int32`, for Unicode)

### Zero Values

Uninitialized variables get a "zero value" automatically:
- `0` for numbers
- `""` for strings
- `false` for booleans
- `nil` for pointers, slices, maps, channels, functions, interfaces

---

## 5. Functions

```go
func add(a int, b int) int {
    return a + b
}

// Multiple return values — very common in Go
func divide(a, b int) (int, error) {
    if b == 0 {
        return 0, errors.New("cannot divide by zero")
    }
    return a / b, nil
}
```

**Key points:**
- Return type comes *after* the parameter list.
- Multiple return values are idiomatic — typically `(result, error)`.
- Functions starting with a **capital letter** are exported (public); lowercase means private to the package.

---

## 6. Structs

Go doesn't have classes — it uses **structs** instead.

```go
type Task struct {
    ID        int    `json:"id"`
    Name      string `json:"name"`
    Completed bool   `json:"completed"`
}
```

- The backtick strings are **struct tags** — metadata read by libraries like `encoding/json`.
- `json:"id"` tells the JSON encoder to use `"id"` as the field name in JSON output.

### Creating structs

```go
t := Task{ID: 1, Name: "Learn Go", Completed: false}
t2 := Task{}        // zero-valued struct
t3 := &Task{ID: 2}  // pointer to struct
```

---

## 7. Slices (like dynamic arrays)

```go
var tasks []Task                    // nil slice
tasks = append(tasks, newTask)      // add an element
tasks[0]                            // access by index
len(tasks)                          // length
```

### Deleting from a slice

```go
tasks = append(tasks[:index], tasks[index+1:]...)
```

This is exactly the pattern used in `deleteTask` in `main.go` — concatenate the slice up to the index with the slice after the index.

The `...` is the **spread operator** — it unpacks a slice into individual arguments.

---

## 8. Maps (key-value pairs)

```go
ages := map[string]int{
    "Alice": 30,
    "Bob":   25,
}
ages["Charlie"] = 35
value, exists := ages["Alice"]
delete(ages, "Bob")
```

---

## 9. Pointers

Go has pointers but no pointer arithmetic.

```go
x := 10
p := &x      // pointer to x
*p = 20      // dereference and assign; x is now 20
```

Common use: passing a struct to a function without copying it.

---

## 10. Error Handling

Go does **not** use exceptions. Instead, functions return an `error` value.

```go
result, err := someFunction()
if err != nil {
    // handle the error
    return
}
// use result
```

This `if err != nil` pattern is everywhere in Go. It's verbose but explicit — you always know where errors can come from.

---

## 11. Packages & Imports

```go
import (
    "encoding/json"
    "log"
    "net/http"
    "strconv"
)
```

Standard library packages used in this project:

| Package | Purpose |
|---|---|
| `encoding/json` | Encode/decode JSON |
| `log` | Logging messages to stderr |
| `net/http` | HTTP client & server |
| `strconv` | String ↔ number conversion (e.g., `strconv.Atoi`) |

### go.mod

The `go.mod` file declares the module and its dependencies. It's like `package.json` in Node or `requirements.txt` in Python.

---

## 12. HTTP Server Basics (used in this project)

```go
http.HandleFunc("/tasks", tasksHandler)        // register a route
http.ListenAndServe(":8080", nil)              // start the server
```

A handler function has this signature:

```go
func handler(w http.ResponseWriter, r *http.Request) {
    // w is where you write the response
    // r is the incoming request (body, headers, URL, method, etc.)
}
```

### Common operations

```go
r.Method                          // "GET", "POST", "DELETE", etc.
r.URL.Query().Get("id")           // read a query parameter
json.NewDecoder(r.Body).Decode(&v) // parse JSON from request body
w.Header().Set("Content-Type", "application/json")
w.WriteHeader(http.StatusCreated) // set status code
json.NewEncoder(w).Encode(v)      // write JSON response
```

---

## 13. Goroutines & Channels (concurrency)

Not used in this project, but worth knowing about.

```go
go myFunction()    // run concurrently in a goroutine
```

Goroutines are lightweight — you can run thousands. They communicate via **channels**:

```go
ch := make(chan int)
go func() { ch <- 42 }()   // send
value := <-ch              // receive
```

---

## 14. Control Flow

### if / else

```go
if x > 0 {
    // ...
} else if x < 0 {
    // ...
} else {
    // ...
}
```

### for (Go's only loop)

```go
for i := 0; i < 10; i++ { }      // classic
for condition { }                 // while-style
for { }                           // infinite
for index, value := range slice { } // iterate
```

### switch

```go
switch r.Method {
case http.MethodGet:
    getTasks(w, r)
case http.MethodPost:
    createTask(w, r)
default:
    // ...
}
```

Go's `switch` does **not** fall through by default — no need for `break`.

---

## 15. Useful Commands

| Command | What it does |
|---|---|
| `go run main.go` | Compile and run |
| `go build` | Compile to an executable |
| `go mod init <name>` | Create a new module |
| `go mod tidy` | Clean up dependencies |
| `go fmt ./...` | Format all code |
| `go test ./...` | Run all tests |
| `go vet ./...` | Static analysis |

---

## 16. Concepts Used in This Project

Cross-reference for `main.go`:

1. **Struct with JSON tags** → `Task` struct
2. **Package-level variables** → `tasks`, `nextID`
3. **HTTP handlers** → `getTasks`, `createTask`, `deleteTask`
4. **Method dispatch via switch** → `tasksHandler`
5. **JSON encoding/decoding** → `json.NewEncoder` / `json.NewDecoder`
6. **Slice manipulation** → `append(tasks[:i], tasks[i+1:]...)`
7. **Query parameters** → `r.URL.Query().Get("id")`
8. **String-to-int conversion** → `strconv.Atoi`
9. **Status codes** → `http.StatusCreated`, `http.StatusNoContent`, etc.
10. **Server setup** → `http.HandleFunc` + `http.ListenAndServe`

---

## 17. Things to Remember

- Go is **simple by design** — fewer features is a feature.
- `gofmt` is non-negotiable; always format your code.
- Errors are **values**, not exceptions.
- Capitalized names are exported; lowercase are private.
- Every file needs a `package` declaration.
- Slices, maps, channels are reference types; structs are value types.
- `:=` only works inside functions; use `var` at the package level.
- No semicolons needed — the compiler inserts them.
- No parentheses around `if`/`for` conditions.
- Braces `{` must go on the same line as the statement.

---

## 18. Further Learning

- Official tour: https://go.dev/tour/
- Effective Go: https://go.dev/doc/effective_go
- Go by Example: https://gobyexample.com/
- Standard library docs: https://pkg.go.dev/std
