# Go Learning Plan

Two tracks:
- **Track A** — You (senior engineer: PHP, Python, .NET → Go backend/APIs)
- **Track B** — Your wife (zero programming background → fundamentals with Go)

Goal: you become productive enough to teach her well, while she learns programming
fundamentals *by doing* — mostly by hand, minimal copy-paste.

---

## Track A — Your Path (Senior Dev → Go Backend)

Your advantage: you already know HTTP, databases, concurrency concepts, testing,
deployment. Go will feel small but strict. The main mindset shifts:

- No inheritance, no classes → composition + interfaces
- Explicit error handling (`if err != nil` everywhere — no exceptions)
- Simplicity over cleverness (the language deliberately lacks features)
- Concurrency is first-class: goroutines + channels, not threads/locks
- One way to do things — `gofmt` ends all style debates

### Phase A1: Language Core (Week 1–2, ~1–1.5h/day)

1. **A Tour of Go** (https://go.dev/tour) — do it fully, it's interactive.
   Map concepts to what you know:
   - Packages ≈ namespaces/assemblies
   - `struct` + methods ≈ classes (but no inheritance)
   - Interfaces ≈ C# interfaces, but *implicit* (huge difference)
   - Slices ≈ Python lists / PHP arrays
   - `defer` ≈ `finally`, but scoped to function end
   - goroutines ≈ async tasks, but much cheaper
2. **Effective Go** (https://go.dev/doc/effective_go) — read once now, again in week 4.
3. **Go by Example** (https://gobyexample.com) — type every example BY HAND, don't copy.
   This is important — you'll teach the same way later.

**Checkpoint exercises:**
- CLI tool that reads a CSV file and prints stats (uses: files, structs, maps, error handling)
- FizzBuzz + a small parser — trivial for you, but forces Go idioms
- Reimplement `wc` (word count) with flags

### Phase A2: The Go-Specific Hard Parts (Week 3–4)

Focus on what's genuinely different from PHP/Python/.NET:

1. **Pointers** — you know them conceptually, but Go's are everywhere
2. **Interfaces deeply** — implicit satisfaction, the empty interface, small interfaces
   ("accept interfaces, return structs")
3. **Concurrency** — this is Go's crown jewel:
   - goroutines, channels, `select`, `sync.WaitGroup`, `sync.Mutex`
   - Read: https://go.dev/blog/pipelines and https://go.dev/blog/context
4. **Error handling patterns** — sentinel errors, `errors.Is/As`, wrapping with `%w`
5. **Testing** — `go test` is built in, table-driven tests are the idiom

**Checkpoint project:** concurrent web crawler or file processor —
worker pool pattern, channels, context cancellation.

### Phase A3: Web Backend & APIs (Week 5–8) — your main goal

Go web development is different from Laravel/Django/.NET — **no big framework is the norm**.
The standard library `net/http` is genuinely good.

1. Start with pure `net/http` — build a REST API with zero dependencies
   (this teaches you what frameworks actually do)
2. Then pick a router/framework:
   - **chi** (recommended — idiomatic, lightweight, stays close to stdlib)
   - Gin or Echo (more batteries, very popular)
   - `net/http` v1.22+ routing is now good enough for many apps
3. Databases:
   - `database/sql` + `sqlx`, or **sqlc** (generates type-safe code — very Go-ish)
   - Migrations: `golang-migrate` or `goose`
   - Postgres is the common choice in the Go ecosystem
4. Auth: JWT (`golang-jwt`), sessions, middleware pattern
5. Config: env vars + `viper` or simple `env` structs
6. Project layout: read https://go.dev/doc/modules/layout and look at real projects
   (e.g. `benbjohnson/wtf` is a classic example app)

**Capstone project — build a real API:**
Pick something useful to you: expense tracker API, notes app, URL shortener.
Must include:
- REST endpoints with chi or stdlib
- Postgres with sqlc or sqlx
- JWT auth + middleware
- Table-driven tests
- Dockerfile + docker-compose
- Graceful shutdown, structured logging (`log/slog`)

### Phase A4: Production Polish (Week 9+)

- Observability: `slog`, Prometheus metrics, OpenTelemetry basics
- Advanced concurrency: errgroup, rate limiting, worker pools
- Profiling with `pprof`, benchmarking
- Deploy: single binary is Go's superpower — try it (a 15MB static binary vs PHP/Python setups)
- Read real codebases: `caddy`, `minio`, `prometheus`, or smaller ones first

### Resources (prioritized)

| Resource | Why |
|---|---|
| go.dev/tour + go.dev/doc | Official, correct, free |
| "Learning Go" by Jon Bodner (2nd ed) | Best single book for experienced devs |
| "100 Go Mistakes" by Teiva Harsanyi | Read after week 4 — gold for seniors |
| Go by Example | Daily typing practice |
| Let's Go / Let's Go Further (Alex Edwards) | THE book for Go web backends — matches your goal exactly |
| roadmap.sh/golang | Progress checklist |

**Realistic timeline for you: 6–10 weeks to productive backend work, part-time.**

---

## Track B — Teaching Your Wife (Zero Background)

### Teaching principles (important!)

1. **She types everything by hand** — never copy-paste, never let AI write her code.
   Typing builds muscle memory and forces reading every character.
2. **One concept at a time** — beginners drown when you mix topics.
3. **Small wins constantly** — every session must end with something that *runs*.
4. **You are the docs** — she doesn't know how to read documentation yet; you translate.
5. **Errors are normal** — teach her that error messages are the compiler helping,
   not failure. Make her read them out loud.
6. **Sessions: 45–60 min max, 3–4x per week** beats long weekend sessions.
7. **Rubber duck it** — have her explain code back to you in her own words.

### Why Go is actually a good first language

Small vocabulary, strict compiler catches mistakes early, fast feedback, `gofmt`
handles formatting, no build system complexity. Downside: error messages can be
cryptic — that's where you come in.

### Phase B1: Thinking Like a Programmer (Week 1–2) — NO GO YET

Before syntax, teach the *concepts* using real-life analogies and paper exercises:

- **Instructions & sequence** — "write exact steps to make tea; I'll follow them
  literally like a dumb computer" (hilarious and effective)
- **Variables** — labeled boxes that hold one thing
- **Types** — numbers vs text vs true/false, why mixing them is weird
- **Conditions** — "if it's raining, take umbrella"
- **Loops** — "do this 10 times" / "keep stirring until thick"
- **Functions** — named recipes you can reuse

**Exercises (paper/whiteboard, no computer):**
- Write instructions for tying shoes — you execute them literally, find the bugs
- Trace values: `x = 5, x = x + 2` — what's in the box now?
- Spot the pattern: when do you need a loop in daily life?

### Phase B2: First Go Programs (Week 3–5)

Setup for her: Go installed, VS Code with Go extension, one folder, `go run main.go`.
Keep tooling invisible — she shouldn't fight the environment.

Lesson order (each = 1 session, ends with working program):

1. **Hello World** — explain every single word: `package`, `import`, `func`, `fmt.Println`
2. **Variables & basic types** — string, int, bool. Exercises:
   - Print her name and age
   - Simple calculator: two numbers, print sum/difference
3. **fmt input** — `fmt.Scanln` — programs become interactive. Exercise:
   - "What's your name?" → "Hello, NAME!"
   - Age in days calculator (age × 365)
4. **if/else** — Exercises:
   - Even or odd checker
   - Simple quiz: ask question, check answer, print correct/wrong
   - BMI category calculator
5. **Loops** (`for` only — Go has just one loop, great for beginners) — Exercises:
   - Countdown 10→0 then "Go!"
   - Multiplication table for a number
   - Guess-the-number game (computer picks 1–100, she loops until guessed) ← first "real" program, very motivating
6. **Functions** — Exercises:
   - Refactor earlier exercises into functions
   - `add`, `isEven`, `maxOfTwo` — tiny pure functions

**Rule: after each session, she explains to you what her program does, line by line.**

### Phase B3: Data Structures & Real Programs (Week 6–9)

1. **Arrays/slices** — shopping list program: add items, print all
2. **Maps** — phone book: name → number, add/lookup/delete
3. **Structs** — model a `Book` or `Recipe`. Exercise: mini library catalog
4. **Multiple functions working together** — menu-driven CLI app:
   ```
   1. Add contact
   2. List contacts
   3. Search
   4. Quit
   ```
   This is her first multi-file-feeling project (can stay one file).
5. **Basic error awareness** — what happens if user types text instead of number?

**Milestone project (week 9): To-Do list CLI** — add/list/complete/delete tasks,
saved to a file (you help with file I/O part). She should feel genuinely proud here —
celebrate it.

### Phase B4: Consolidation (Week 10–12)

- Debugging: reading errors, using print statements to trace
- Simple challenges — adapt difficulty to her pace:
  - FizzBuzz (the classic)
  - Palindrome checker
  - Word frequency counter in a sentence
  - Rock-paper-scissors vs computer
  - Simple ATM simulator (balance, deposit, withdraw)
- Exercism Go track (https://exercism.org/tracks/go) — mentored exercises,
  great for this stage. Start with easy ones only.
- Optional stretch: build a tiny web page with `net/http` — "Hello" in a browser
  feels like magic and connects to your backend world

### After week 12 — decision point

Ask her what she enjoyed:
- **Liked logic/problem solving** → deeper Go, more algorithms
- **Liked visible results** → maybe introduce HTML/CSS + a Go backend serving pages
- **Struggled but persevered** → slow down, repeat B3 with new projects (this is normal!)

### Teaching session structure (template, 60 min)

```
 5 min — recap: she explains last session's program from memory
10 min — new concept with real-life analogy
30 min — she types and builds the exercise (you only hint, never type for her)
10 min — stretch goal or challenge variation
 5 min — she explains her code back to you; note what to review next time
```

**Your golden rule: never touch her keyboard. Point at the screen, ask questions
("what do you think this line does?"), but she drives. It'll be painfully slow at
first — that's how real learning works.**

---

## Parallel Timeline (both tracks at once)

| Week | You | Wife |
|---|---|---|
| 1–2 | Tour of Go + Go by Example | Paper exercises, programming thinking |
| 3–4 | Interfaces, errors, concurrency | Hello World → loops |
| 5–8 | net/http, chi, databases, capstone API | Functions, slices, maps, structs |
| 9–12 | Production polish, deploy | To-Do CLI project, consolidation |

By week 8–10 you'll know enough Go to be a genuinely good teacher for her —
and teaching is also the best way to solidify your own knowledge.

## Progress Tracking

- Commit her exercises and your projects to this repo as you go — visible progress motivates.
- Suggested layout:

```
go-learning/
├── alaa/            # your exercises and projects
│   ├── phase1/
│   └── capstone-api/
├── wife/            # her programs
│   ├── session-01-hello/
│   ├── session-05-guess-number/
│   └── project-todo-cli/
└── STUDY_PLAN.md
```
