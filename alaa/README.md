# Track A — Alaa: Senior Dev → Go Backend Engineer

Detailed week-by-week plan with exercises, example solutions, and references.

**Golden rules for yourself:**
- Type every example by hand — same discipline you'll demand from your wife
- When something feels weird/verbose compared to Python/C#, don't fight it — that's usually the Go idiom teaching you something
- Read compiler errors carefully; Go's errors are unusually helpful

---

## Phase A1 — Language Core (Weeks 1–2)

### Week 1: Basics

**Do (in order):**
1. https://go.dev/tour — complete ALL of it (basics, methods, concurrency sections)
2. Install locally: `brew install go`, verify with `go version`
3. Set up VS Code Go extension (or GoLand if you prefer — your .NET background will make it feel familiar)
4. https://gobyexample.com — type these sections by hand: Hello World → Values → Variables → Constants → For → If/Else → Switch → Arrays → Slices → Maps → Functions → Multiple Return Values → Variadic Functions

**Concept mapping cheatsheet (from what you know):**

| You know | Go equivalent | Key difference |
|---|---|---|
| PHP/Python/C# class | `struct` + methods | No inheritance, no constructors |
| C# interface | `interface` | **Implicit** — no `implements` keyword |
| Python list / PHP array | slice `[]T` | Typed, backed by array |
| PHP assoc array / Python dict | `map[K]V` | Typed keys AND values |
| C# `finally` / Python `finally` | `defer` | Runs at function end, LIFO order |
| exceptions | `(T, error)` returns | Errors are values, not control flow |
| `null`/`None` | `nil`, zero values | Every type has a zero value |
| C# async/await, Python asyncio | goroutines + channels | Not colored — any function can be concurrent |

**Week 1 exercises** (put them in `alaa/phase1/`):

**Exercise 1.1 — FizzBuzz** (warmup, 15 min)
```go
// Expected output for n=15: 1, 2, Fizz, 4, Buzz, Fizz, 7, ..., 14, FizzBuzz
package main

import "fmt"

func main() {
	for i := 1; i <= 100; i++ {
		switch {
		case i%15 == 0:
			fmt.Println("FizzBuzz")
		case i%3 == 0:
			fmt.Println("Fizz")
		case i%5 == 0:
			fmt.Println("Buzz")
		default:
			fmt.Println(i)
		}
	}
}
```
Note: Go's `switch` needs no `break`, and `switch {}` with no value is a clean if/else chain.

**Exercise 1.2 — Temperature converter CLI** (30 min)
- Takes input: `100 C` or `32 F`, converts and prints
- Practices: variables, `fmt.Scan`, if/else, string formatting
- Stretch: support Kelvin, use a function per conversion

**Exercise 1.3 — Word frequency counter** (1 hour)
- Read a text file, count word occurrences, print top 10
- Practices: `os.ReadFile`, `strings` package, maps, sorting a slice of structs
```go
// Hint: counting is the easy part in Go:
counts := map[string]int{}
for _, word := range strings.Fields(text) {
	counts[strings.ToLower(word)]++
}
// Sorting requires converting the map to a slice of structs — figure it out,
// it's a very common Go pattern you'll use constantly.
```

### Week 2: Structs, methods, interfaces, errors

**Go by Example, continued** — type by hand: Closures → Recursion → Pointers → Strings and Runes → Structs → Methods → Interfaces → Struct Embedding → Errors → Goroutines (just read this one for now)

**Key deep-dives:**
- https://go.dev/doc/effective_go — read fully
- https://go.dev/blog/error-handling-and-go

**Week 2 exercises:**

**Exercise 2.1 — Geometry package** (1 hour)
```go
// Implement this — the classic interface exercise:
package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct{ Width, Height float64 }
type Circle struct{ Radius float64 }

func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }
func (c Circle) Area() float64         { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64    { return 2 * math.Pi * c.Radius }

// This function doesn't care what shape it gets — THAT's the interface power:
func PrintMeasurements(s Shape) {
	fmt.Printf("Area: %.2f, Perimeter: %.2f\n", s.Area(), s.Perimeter())
}
```
Notice: **no `implements` keyword anywhere**. Rectangle satisfies Shape just by having the methods. This is radically different from C#.

**Exercise 2.2 — CSV stats tool** (2–3 hours) ← Week 1–2 checkpoint
- Read a CSV of expenses: `date,category,amount`
- Print: total per category, highest expense, monthly average
- Must: use structs, parse errors gracefully (skip bad rows, count them), use `encoding/csv`
- Stretch: accept file path as a CLI flag (`flag` package)

**Exercise 2.3 — Custom error types** (1 hour)
```go
// Implement error wrapping and inspection:
type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("validation failed on %s: %s", e.Field, e.Message)
}

// Then use errors.As to detect it:
var verr ValidationError
if errors.As(err, &verr) {
	fmt.Println("field problem:", verr.Field)
}
```

### References for Phase A1
- https://go.dev/tour — official interactive tour
- https://gobyexample.com — every example, typed by hand
- https://go.dev/doc/effective_go — the idioms document
- *Learning Go* (Jon Bodner, 2nd ed, 2024) — chapters 1–7
- https://go.dev/blog/error-handling-and-go

---

## Phase A2 — Interfaces, Errors, Concurrency (Weeks 3–4)

This is where Go stops looking like "Python with types" and becomes its own thing.

### Week 3: Interfaces & composition deep dive

**Read:**
- https://go.dev/blog/laws-of-reflection (at least the interface part)
- https://research.swtch.com/interfaces — how interfaces work internally
- Composition over inheritance: struct embedding in practice

**Exercises:**

**Exercise 3.1 — io interfaces** (the most important exercise in this phase)
Go's power is small interfaces. Implement:
- A type that satisfies `io.Writer` writing to a file AND stdout simultaneously (hint: `io.MultiWriter` does this — implement your own first, then compare)
- A type satisfying `fmt.Stringer` and use it with `fmt.Println`
```go
type Temperature float64

func (t Temperature) String() string {
	return fmt.Sprintf("%.1f°C", t)
}
// fmt.Println(Temperature(21.5)) now prints "21.5°C" — fmt found your method.
```

**Exercise 3.2 — Middleware-style decorator** (2 hours, previews web work)
Build a logging wrapper around any `func(a, b int) int` using closures and first-class functions. Then understand: this exact pattern becomes HTTP middleware in Phase A3.

### Week 4: Concurrency — the crown jewel

**Read (all of these, they're short and excellent):**
- https://go.dev/blog/pipelines
- https://go.dev/blog/context
- https://go.dev/blog/race-detector
- Go by Example: Goroutines → Channels → Channel Buffering → Channel Synchronization → Channel Directions → Select → Timeouts → Non-Blocking Channel Operations → Closing Channels → Range over Channels → WaitGroups → Mutexes (yes, all of them, typed by hand)

**Key mental models:**
```
goroutine = a function running concurrently (NOT a thread — thousands cost nothing)
channel   = typed pipe between goroutines ("share memory by communicating")
select    = wait on multiple channels at once
context   = cancellation/deadline propagation — the standard pattern for APIs
```

**Exercises:**

**Exercise 4.1 — Parallel downloader** (2 hours)
```go
// Skeleton — fill it in:
package main

func download(url string) string {
	// simulate with time.Sleep + return fake content
	return ""
}

func main() {
	urls := []string{"a", "b", "c", "d", "e"}
	// Requirement 1: download all concurrently, print in COMPLETION order
	// Requirement 2: use a WaitGroup first
	// Requirement 3: then rewrite using channels instead — compare
	// Requirement 4: add a per-download timeout with context
}
```

**Exercise 4.2 — Worker pool** (half day) ← the canonical Go pattern
```
jobs channel → N worker goroutines → results channel
```
- 100 fake jobs, 5 workers, each job sleeps randomly 50–200ms
- Print which worker processed which job
- Add graceful shutdown: stop accepting jobs, wait for workers to finish
- Stretch: add context cancellation — Ctrl+C should cleanly stop everything

**Exercise 4.3 — Concurrent web crawler** (checkpoint project, 1–2 days)
- Crawl a site breadth-first, max depth 2, same-domain only
- Workers fetch pages concurrently, dedupe visited URLs with a mutex-protected map
- Respect a global timeout via context
- Run with `go run -race` — fix every race it finds (this is the real lesson)

### References for Phase A2
- *100 Go Mistakes and How to Avoid Them* (Harsanyi) — start reading now, ~10 mistakes/day
- https://go.dev/blog/pipelines + context blog (linked above)
- *Concurrency in Go* (Katherine Cox-Buday) — optional deep dive

---

## Phase A3 — Web Backend & APIs (Weeks 5–8) ← YOUR MAIN GOAL

### Week 5: net/http fundamentals — no framework

**Why no framework first:** Go's stdlib is genuinely good, and frameworks (unlike Laravel/Django) are thin. You must know what they're wrapping.

**Read:**
- https://go.dev/doc/articles/wiki/ — official tutorial building a wiki webapp
- *Let's Go* (Alex Edwards) — chapters 1–8. **Buy this book, it's exactly your use case.**

**Exercise 5.1 — JSON API from scratch** (2 days)
Build a notes API with ONLY `net/http`:
```
GET    /notes       → list all
POST   /notes       → create (JSON body)
GET    /notes/{id}  → single note
DELETE /notes/{id}  → delete
```
Requirements:
- In-memory store (slice + mutex — apply Phase A2!)
- Proper status codes, JSON error responses
- Use Go 1.22+ routing: `mux.HandleFunc("GET /notes/{id}", ...)` — yes, stdlib does path params now
- Write middleware by hand: logging middleware, then a recovery middleware
```go
// This is what middleware looks like in Go — just functions wrapping functions:
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %v", r.Method, r.URL.Path, time.Since(start))
	})
}
```
- Test with curl or Bruno/Postman

### Week 6: Real project structure + database

**Read:**
- https://go.dev/doc/modules/layout — project structure
- Study this real-world example repo structure: https://github.com/benbjohnson/wtf
- *Let's Go Further* (Alex Edwards) — chapters 1–7 (project structure, DB setup)

**Exercise 6.1 — Postgres integration** (2 days)
- `brew install postgresql` or use Docker: `docker run -p 5432:5432 -e POSTGRES_PASSWORD=dev postgres:16`
- Migrate your notes API: replace memory store with Postgres
- Use `pgx` driver directly with `database/sql` first — feel the pain of manual scanning
- Then try **sqlc** (https://sqlc.dev): write SQL, get type-safe Go generated. This is the Go way — codegen over ORM magic
- Migrations with `goose` or `golang-migrate`

```sql
-- migrations/001_create_notes.sql
CREATE TABLE notes (
    id         SERIAL PRIMARY KEY,
    title      TEXT NOT NULL,
    body       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### Week 7: Auth, validation, middleware stack

**Exercise 7.1 — Add users + JWT auth** (2–3 days)
- `POST /register` — hash passwords with `golang.org/x/crypto/bcrypt` (never roll your own)
- `POST /login` — issue JWT using `github.com/golang-jwt/jwt/v5`
- Auth middleware: extract Bearer token, validate, put user in request context
- Notes become user-scoped: users only see their own notes
- Validation: write a small validator helper, return `422` with field-level errors

**Reference pattern for context + middleware:**
```go
type contextKey string
const userKey contextKey = "user"

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// parse + validate token...
		ctx := context.WithValue(r.Context(), userKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
```

### Week 8: Capstone — production-shaped API

**Capstone: Expense Tracker API** (or pick your own domain)

Requirements — treat this as a real production service:
- [ ] chi router (or stdlib if you prefer by now — your call, both fine)
- [ ] Postgres + sqlc + migrations
- [ ] JWT auth, per-user data isolation
- [ ] CRUD: expenses with categories, amounts, dates
- [ ] One aggregate endpoint: `GET /reports/monthly?month=2025-01` — totals per category (SQL `GROUP BY`, let the DB do the work)
- [ ] Table-driven tests with `go test` — at least handlers + one integration test against a test DB or use `httptest`
- [ ] Structured logging with `log/slog` (stdlib since 1.21)
- [ ] Config via env vars, fail fast on missing config
- [ ] Graceful shutdown:
```go
srv := &http.Server{Addr: ":8080", Handler: mux}
go func() {
	sig, _ := signal.NotifyContext(context.Background(), os.Interrupt)
	<-sig.Done()
	srv.Shutdown(context.Background())
}()
srv.ListenAndServe()
```
- [ ] Dockerfile (multi-stage, final image FROM scratch or alpine — you'll get a ~15MB image)
- [ ] docker-compose with Postgres for local dev

**Testing idiom to learn — table-driven:**
```go
func TestValidateExpense(t *testing.T) {
	tests := []struct {
		name    string
		input   Expense
		wantErr bool
	}{
		{"valid", Expense{Amount: 10, Category: "food"}, false},
		{"negative amount", Expense{Amount: -5, Category: "food"}, true},
		{"missing category", Expense{Amount: 10}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateExpense(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("got err=%v, wantErr=%v", err, tt.wantErr)
			}
		})
	}
}
```

### References for Phase A3
- **Let's Go** + **Let's Go Further** (Alex Edwards, https://lets-go.alexedwards.net) — your #1 resource, buy both
- https://github.com/go-chi/chi — chi docs + examples
- https://sqlc.dev — sqlc docs
- https://pkg.go.dev — learn to read Go stdlib docs, they're excellent
- https://github.com/benbjohnson/wtf — real production Go app to study

---

## Phase A4 — Production Polish (Weeks 9+)

Pick based on interest, no fixed order:

- **Observability**: Prometheus metrics endpoint (`/metrics`), OpenTelemetry tracing
- **Profiling**: `pprof` — find a memory leak you plant deliberately, then find it with the profiler
- **Advanced concurrency**: `golang.org/x/sync/errgroup`, rate limiting with `golang.org/x/time/rate`
- **Real-time**: WebSockets with `nhooyr.io/websocket` or gorilla — build a chat server
- **Read real code**: caddy, traefik, or smaller: `github.com/gohugoio/hugo` internals
- **Finish** *100 Go Mistakes* if you haven't

### Optional stretch goals
- gRPC service with protobuf (very common in Go shops)
- A small CLI tool distributed as a single binary — experience Go's killer deployment story
- Contribute a small PR to an open-source Go project

---

## Habit contract with yourself

- 1–1.5h/day beats 8h on Sunday
- `gofmt` everything (configure your editor to format on save)
- `go vet` and `go run -race` are your friends
- Every exercise goes in this repo — visible progress, and your wife will see you model the discipline you ask of her
