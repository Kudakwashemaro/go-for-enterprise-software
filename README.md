# Go for Enterprise Software

A 19-unit Go course (units 0–18) that takes you from a first program to production systems, following
the GO7 structure. Units 0–9 teach the language and its tools. Units 10–18 put it to work: performance,
HTTP, databases, production APIs, gRPC, events, cloud-native deployment, distributed systems and a
capstone.

It's written for programmers who know another language and want to use Go at work. Every unit has
notes (what to watch, what to read, and the teaching itself) and practice tasks, each with a "Done
when" checklist so you know when you've finished. Work in VS Code with Claude and every task you save
can be marked out of 10, with hints on what to fix rather than the answer.

- **Read it online:** [kudakwashem.is-a.dev/courses/go](https://kudakwashem.is-a.dev/courses/go)
- **Course notes (PDF):** [go-for-enterprise-software.pdf](https://github.com/Kudakwashemaro/go-for-enterprise-software/releases/latest/download/go-for-enterprise-software.pdf). Every
  unit's notes and practice in one file, plus a video index and a coverage map.
- **Licence:** the notes are CC BY 4.0 and the code is MIT. See [Licence](#licence).

## Get started

Setting up takes four steps. If one of them fails, [If something goes wrong](#if-something-goes-wrong)
at the end of this page covers the usual causes.

1. Install Go 1.27 or later and staticcheck (`go install honnef.co/go/tools/cmd/staticcheck@latest`).
2. Clone this repository and open its folder (the one with `go.mod`) in VS Code, with the Claude Code
   extension.
3. Create your progress table: `python3 _build/make_progress.py`.
4. Start with [`00-workflow/NOTES.md`](00-workflow/NOTES.md).

Each unit folder has `NOTES.md` (watch, read, learn) and `README.md` (practice), and each task gets its
own folder inside the unit. Your own work (task folders, `answers.md`, `PROGRESS.md`, `playground/`) is
kept out of git by `.gitignore`, so pulling course updates never touches it. To keep your work on
GitHub, fork the repository and remove the unit-folder rules from `.gitignore` in your fork.

## How a session works

1. Open this folder (the one with `go.mod`) in VS Code and open the Claude panel.
2. Say anything ("hi", "let's start"). Claude starts the save watcher (or type `/watch`).
3. Open the unit's `NOTES.md`. Start with **Before you start**, watch the ★ videos, then read with a
   terminal open and try the programs in `playground/`.
4. Open the unit's `README.md` and pick the next task. Create its folder and `main.go`, then write the program.
5. Save. Claude asks: **"You saved … Mark it now?"**
   - **Mark it**: Claude runs gofmt, go vet, staticcheck, the program and its tests, then scores it
     out of 10 with hints on what to fix.
   - **Not yet**: keep working. Claude stays quiet about that task for 10 minutes.
   - **Stop asking for this task**: no more offers for it this session. Type `/mark` when you're ready.
6. Fix, save and mark again. A task passes at 7/10, and `PROGRESS.md` keeps the score.

| Command | What it does |
|---------|--------------|
| `/watch` | Start or restart the save watcher |
| `/mark [path]` | Mark a task now (default: the file open in the editor) |
| `/hint [task]` | One hint, never the solution. Ask again for the next hint |
| `/next` | Your progress, and what to do next |

The watcher reports saved `.go` files and `answers.md` files. It ignores folders whose names start
with `_` (your break-it programs) and the `playground/` folder, so experiments there are never marked.

## Units

| # | Folder | Topics | Graded work |
|---|--------|--------|-------------|
| 0 | `00-workflow/` | Why Go, the toolchain, a first real program | Lab 0 |
| 1 | `01-basics/` | Types, constants, operators, strings and runes, control flow, formatted and file I/O | Lab 1, Ex 1 Grades, Ex 2 Units |
| 2 | `02-composite-data/` | Arrays, slices, maps, structs and JSON, pointers, nil, regex, text templates | Lab 2, HW 1 Text Processing, Ex 3 Word Frequency |
| 3 | `03-functions/` | Functions, defer/panic/recover, closures, recursion, program design | Lab 3, Ex 4 Safe Calculator, **Project 1 Hog** |
| 4 | `04-methods-interfaces/` | Methods, composition, interfaces in detail, DI, mocking, SOLID | Lab 4, HW 2 Designing with Interfaces, Ex 5 Shapes |
| 5 | `05-errors-packages-modules/` | Errors, packages, modules, workspaces, building, project layout | Lab 5, Ex 8 Bank Package |
| 6 | `06-testing/` | Subtests, examples, coverage, fuzzing, property tests, fakes, golden files, synctest, acceptance tests | HW 3 Testing in Depth, **Midterm** |
| 7 | `07-concurrency-1/` | Goroutines, channels, select, context, channel patterns | Lab 6 |
| 8 | `08-concurrency-2/` | Worker pools, WaitGroup, rate limits, mutex/atomic, memory model, race detector, errgroup, scheduler | Ex 7 Worker Pool, **Project 2 Crawler and Log Pipeline** |
| 9 | `09-generics-iterators-reflection/` | Generics, iterators, reflection, embed, iota, init, build tags | Lab 7, Ex 6 Generic Collections |
| 10 | `10-performance/` | Mechanical sympathy, benchmarks, pprof, traces, escape analysis, GC, PGO, linting, govulncheck | HW 4 Performance |
| 11 | `11-networking-http/` | HTTP client and server, TCP/UDP, routing, middleware, templates, WebSockets, CLIs | Lab 8, **Project 3 Bitcask KV Store** |
| 12 | `12-data-layer/` | database/sql, pgx, sqlc, goose migrations, transactions, repositories, Redis | Lab 9 |
| 13 | `13-production-apis/` | Config, slog, graceful shutdown, validation, RFC 9457, pagination, JWT, argon2, rate limits, OpenAPI | **Project 4 Production REST API** |
| 14 | `14-grpc/` | Protobuf and buf, unary and streaming RPCs, interceptors, deadlines, gRPC-Gateway | Lab 10, HW 5 A gRPC Service |
| 15 | `15-event-driven/` | NATS JetStream, Kafka, outbox, idempotency, retries, sagas | Lab 11 |
| 16 | `16-cloud-native/` | Docker, Kubernetes, probes, OpenTelemetry, Prometheus, CI/CD, Cobra, operators | Lab 12, HW 6 Kubernetes Tooling |
| 17 | `17-distributed-systems/` | MIT 6.5840: MapReduce, RPC, GFS, replication, Raft, linearizability, transactions, Spanner | **Project 5 MapReduce and Raft** |
| 18 | `18-special-topics-capstone/` | Interpreters, unsafe, cgo, WebAssembly, runtime, microservice design | Lab 13, **Capstone**, **Final** |
| | `playground/` | Scratch space, never marked | |

Every video the units link to is also listed in the [video index](https://kudakwashem.is-a.dev/courses/go/videos) and in Appendix A of the
course document.

## Order of work

There are no time estimates and no deadlines: go at the pace that lets you finish each task properly.
Work through the units in order, because each one builds on the ones before it, and don't move on while
a task scores under 7. Projects are bigger: start them when their unit says, then keep them going
alongside the next unit. The Midterm (in unit 6) covers units 0–6. The Final (in unit 18) covers everything. After each of
units 0–9, read the matching chapter of [the Go spec](https://go.dev/ref/spec). By then you can follow it.

## What's in a unit

**`NOTES.md`** has a header table (GO7 topics, spec chapters, practice), then **Before you start**
(what you need from earlier units and a way through this one), **Watch** (★ means watch first),
**Read**, one section per GO7 lecture topic, **Key points**, **If you get stuck** (the errors people
hit most in the unit, what they mean and where to look), and **Check yourself**, with the answers
folded at the end.

**`README.md`** is the practice:

1. **Predict → `answers.md`.** Before you run anything, write down what each snippet prints. Then run
   it in `playground/` and correct yourself.
2. **Break it → `_break/` and `answers.md`.** Cause each listed error on purpose, one program per
   folder (`NN-unit/_break/<name>/main.go`), and paste the exact message into `answers.md`.
3. **Build (marked).** Drills (`dN-`), the GO7 lab (`labN-`), homework (`hwN-`), the exercise
   (`exN-`) and projects (`pN-`). Each has a "Done when" checklist, an Explain question, and an
   **If you get stuck** pointer to the idea and the section that explains it.

### Conventions for every Build task

Start `main.go` (or the package's main file) with a comment that answers the task's **Explain**
question. It's worth one point:

```go
// Task: 01-basics/d4-money
// Explain: float64 can't hold 0.10 exactly, so sums of prices drift...
package main
```

- Run from this folder: `go run ./01-basics/d4-money 19.99 4.50`.
- Keep logic in functions and keep `main` short. From unit 6, every task needs tests (see the
  [testing primer](#testing-primer)). Concurrent code always gets `go test -race`.
- Units 0–10 use only the standard library (plus `golang.org/x/...` where a unit says so). From unit 11,
  add modules with `go get` from this folder. The unit says which ones.
- Services from unit 12 on (Postgres, Redis, NATS, Kafka, Kubernetes) run in Docker or kind. Each
  unit's README says how to start them.
- Before asking for marking, check that `gofmt -l ./01-basics/d4-money` prints nothing and that
  `go vet ./01-basics/d4-money` is clean (use your task's folder).

### answers.md layout

```markdown
# 02 answers

## Predict
P1: a is [1 2 3 9], b is [2 3 9] because cap(b) is 3...
P2: ...

## Break it
nil-map-write: panic: assignment to entry in nil map
```

## Marking rubric

| Part | Points | Full marks when |
|------|--------|-----------------|
| Correctness | 4 | Builds, runs, meets every "Done when" point, handles the edge cases |
| Idiomatic Go | 3 | Errors returned and checked, zero values used, MixedCaps names, small functions, the right receivers, no needless pointers or globals |
| Tooling & tests | 2 | gofmt, go vet and staticcheck are clean; tests where the task asks (all tasks from unit 6); `-race` clean for concurrent code |
| Explain | 1 | The comment at the top answers the task's question correctly |

**7 or more passes (✅). Under 7 is a redo (🔁).**

## Commands you'll use

Run all of these from this folder.

| Command | Use |
|---------|-----|
| `go run ./NN-unit/task [args]` | Run a task |
| `go run ./NN-unit/task < input.txt` | Run it with a file as standard input |
| `gofmt -l .` / `gofmt -w FILE` | List unformatted files / format one (VS Code formats on save) |
| `go vet ./...` | Find likely bugs that still compile |
| `staticcheck ./...` | A stricter linter (installed) |
| `go test ./NN-unit/task` | Run a task's tests (`-v` lists each case, `-race` adds the race detector) |
| `go test -bench . -benchmem ./NN-unit/task` | Run benchmarks (unit 10) |
| `go doc strings.Fields` | Standard library docs, offline |
| `dlv debug ./NN-unit/task` | Debugger (or press F5 in VS Code) |
| `python3 _build/build_pdf.py` | Rebuild the course PDF |

## Testing primer

Tests are how Go code is written at work, and from unit 6 every task needs them. Unit 0 already uses
one. A test file sits next to the code, ends in `_test.go`, and uses the same package
(`package main` is fine for a drill):

```go
// 03-functions/d1-stats/stats_test.go
package main

import "testing"

func TestMean(t *testing.T) {
	tests := []struct {
		name    string
		input   []float64
		want    float64
		wantErr bool
	}{
		{name: "one number", input: []float64{4}, want: 4},
		{name: "several", input: []float64{1, 2, 3, 4}, want: 2.5},
		{name: "empty is an error", input: nil, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := mean(tt.input...)
			if (err != nil) != tt.wantErr {
				t.Fatalf("mean(%v) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("mean(%v) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
```

Run it with `go test -v ./03-functions/d1-stats`. Test what the function does, not how it does it:
one table, one case per behaviour, and a name that says which behaviour. Unit 6 covers the rest.

## When a task doesn't pass, or you're stuck

Redos are part of the course, most of all in the early units and the projects. A score under 7 isn't a
verdict on you. It means some "Done when" points aren't met yet, and the mark tells you which.

- **Start with the "Fix next" list.** Each item names a file and line and gives a hint. Work through
  them in order, save, and mark again. Your best score is the one that's kept.
- **Find the idea behind the miss.** The mark's **Read** line points to the notes section that covers
  it. Reread that section with your task open, then try the idea on its own in `playground/`.
- **Take hints one at a time.** Each `/hint` goes one step further: first the concept and where the
  notes explain it, then the shape of the approach, then the standard library piece to use, then
  pseudo-code for the hard part. Stop as soon as you can carry on alone.
- **Check the unit's "If you get stuck" table.** It lists the errors people hit most in that unit, what
  each one usually means, and where to read about it.
- **Make the problem smaller.** Copy the failing part into `playground/` and cut it down until only the
  problem is left. Most bugs show themselves once they fit in ten lines.
- **Step away from a project, not from the course.** If a project stage has you stuck, read the next
  unit's notes and come back to it.
- **Lost track of where you are?** `/next` reads your progress and tells you what to do next.

## If something goes wrong

These are setup problems. For trouble with a task itself, see the section above.

- **No marking offer after a save:** the watcher may have stopped. Type `/watch`.
- **`go: command not found` in the VS Code terminal:** Go's `bin` folder isn't on your `PATH` yet. Add it,
  then restart VS Code so its terminal picks the change up.
- **Red squiggles everywhere:** make sure VS Code has this folder open (the one with `go.mod`), not a
  parent folder.
- **`staticcheck: command not found`:** `go install` put it in `$(go env GOPATH)/bin`. Add that folder to
  your `PATH` and restart the terminal.
- **Two `main` functions in one folder:** each program needs its own folder.
- **The marker says database tests were skipped (unit 12 on):** they skip when `TEST_DATABASE_URL` and
  `TEST_REDIS_ADDR` aren't set. Start the unit's compose file and set both as the unit 12 README shows.
- **A container or kind cluster is still running after a lab:** `docker ps`, then `docker stop <id>`,
  or `kind delete cluster --name <name>`.

## Licence

- **Notes and documents** (every `.md` file and the course PDF): [CC BY 4.0](LICENSE-NOTES.md). Share and
  adapt them, with credit to Kudakwashe Marongedza and a link to this repository.
- **Code** (every `.go` file, the build scripts and the workflow files): [MIT](LICENSE).
- The videos and readings the units link to belong to their authors.

## Releasing (maintainer)

`_build/release.sh v1.2.0` rebuilds the course PDF and `course.json`, then creates a GitHub release with
the PDF attached. The download links above always point at the latest release. A push to `main` that
changes the notes rebuilds the course pages on [kudakwashem.is-a.dev](https://kudakwashem.is-a.dev/courses/go) through the workflow in
`.github/workflows/rebuild-site.yml`.
