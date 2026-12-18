# About this course

This course takes you from a first Go program to production systems, in 19 units that follow the GO7
course structure. Units 0–9 teach the language and its tools, from a first program to generics and
reflection. Units 10–18 put it to work: performance, services, data, gRPC, events, cloud-native
deployment and distributed systems. It's written for programmers who know another language and want to
use Go at work.

- **Read online:** [kudakwashem.is-a.dev/courses/go](https://kudakwashem.is-a.dev/courses/go)
- **Source, updates and the PDF:** [github.com/Kudakwashemaro/go-for-enterprise-software](https://github.com/Kudakwashemaro/go-for-enterprise-software)
- **Licence:** notes CC BY 4.0, code MIT

## How to use it

Each unit has two parts:

- **Notes:** a short "Before you start" (what you need and a way through the unit), what to watch, what
  to read, the teaching itself (one section per GO7 lecture topic), key points, an "If you get stuck"
  table of the unit's common errors, and questions to check yourself.
- **Practice:** *Predict* (write down what snippets print, then check), *Break it* (cause listed errors
  on purpose and record the messages), and *Build*: drills, the GO7 lab, homework, the exercise and
  projects. Each task has a "Done when" checklist, an "Explain" question and a pointer for when you're
  stuck.

There are no time estimates and no deadlines. Work through the units in order, because each builds on
the ones before it, and don't move on while a task scores under 7/10. Projects can run alongside the
next unit. The midterm (after unit 6) covers units 0–6. The final (in unit 18) covers everything.

The work happens in your clone of the course repository (a Go module named `practice`). Each task gets
its own folder, such as `02-composite-data/d2-inventory/main.go`. Save a task file in VS Code and Claude
offers to mark it.

## When you're stuck

Getting stuck is part of learning Go, not a sign you're in the wrong course. When it happens:

1. Read the first error message only, and find its line. Later errors are often knock-on effects.
2. Look the message up in the unit's "If you get stuck" table, and reread the section it points to.
3. Cut the problem down in `playground/` until only the failing part is left.
4. Ask for one hint at a time with `/hint` in the VS Code panel. Each hint goes one step further, and
   none of them is the answer.

A task that scores under 7 comes back with a short list of what to fix. Fix it, save, and it's marked
again; the best score is kept.

## Unit map

| # | Unit | Graded work |
|---|------|-------------|
| 0 | Workflow: why Go, the toolchain, a first real program | Lab 0 |
| 1 | Basics: types, constants, operators, strings, control flow, I/O | Lab 1 · Ex 1 Grades · Ex 2 Units |
| 2 | Composite data: arrays, slices, maps, structs and JSON, pointers, nil, regex, templates | Lab 2 · HW 1 Text Processing · Ex 3 Word Frequency |
| 3 | Functions: defer, panic and recover, closures, recursion, program design | Lab 3 · Ex 4 Safe Calculator · Project 1 Hog |
| 4 | Methods and interfaces: composition, interfaces in detail, DI and mocking | Lab 4 · HW 2 Designing with Interfaces · Ex 5 Shapes |
| 5 | Errors, packages and modules: wrapping, modules, workspaces, layout | Lab 5 · Ex 8 Bank Package |
| 6 | Testing: subtests, examples, coverage, fuzzing, fakes, golden files, synctest | HW 3 Testing in Depth · Midterm |
| 7 | Concurrency I: goroutines, channels, select, context, patterns | Lab 6 |
| 8 | Concurrency II: worker pools, sync, memory model, race detector, errgroup, scheduler | Ex 7 Worker Pool · Project 2 Crawler and Log Pipeline |
| 9 | Generics, iterators, reflection, embed, build tags | Lab 7 · Ex 6 Generic Collections |
| 10 | Performance: benchmarks, pprof, traces, escape analysis, GC, PGO, linting | HW 4 Performance |
| 11 | Networking and HTTP: clients, servers, TCP, routing, middleware, templates, WebSockets | Lab 8 · Project 3 Bitcask KV Store |
| 12 | Data layer: database/sql, pgx, sqlc, migrations, transactions, Redis | Lab 9 |
| 13 | Production APIs: config, slog, shutdown, validation, errors, auth, rate limits, OpenAPI | Project 4 Production REST API |
| 14 | gRPC: protobuf and buf, streaming, interceptors, deadlines, gateway | Lab 10 · HW 5 A gRPC Service |
| 15 | Event-driven: NATS JetStream, Kafka, outbox, idempotency, sagas | Lab 11 |
| 16 | Cloud-native: Docker, Kubernetes, probes, OpenTelemetry, CI/CD, operators | Lab 12 · HW 6 Kubernetes Tooling |
| 17 | Distributed systems (MIT 6.5840): MapReduce, Raft, replication, transactions | Project 5 MapReduce and Raft |
| 18 | Special topics: interpreters, unsafe, cgo, WebAssembly, microservice design | Lab 13 · Capstone · Final |

## Resources used throughout

| Resource | What it is |
|----------|------------|
| [Learn Go with Tests](https://quii.gitbook.io/learn-go-with-tests) | The main textbook: Go by test-driven development |
| [Go by Example](https://gobyexample.com/) | Short annotated programs for each feature |
| [Go 101](https://go101.org/) | Deep detail and gotchas (`go101` runs it offline) |
| [A Tour of Go](https://go.dev/tour/) | The interactive tour (`tour` runs it offline) |
| [Effective Go](https://go.dev/doc/effective_go) and the [spec](https://go.dev/ref/spec) | The idioms, and the language definition |
| [100 Go Mistakes](https://100go.co/) | Common mistakes by topic |
| [MIT 6.5840](https://pdos.csail.mit.edu/6.824/) | Distributed systems lectures and papers (unit 17) |
| Matt Holiday's *Go Class* | The lecture videos for units 0–11; Appendix A lists every video |

## Marking

Every task is marked out of 10. Correctness is worth 4, idiomatic Go 3, tooling and tests 2 (gofmt,
go vet and staticcheck clean, plus tests from unit 6 and `-race` for concurrent code), and the Explain
answer 1. **7 or more passes.**
