# About this course

This document follows the GO7 course structure, units 0 to 18. Units 0–9 condense *Go Crash Course
[Study Notes]* (a second PDF, released alongside this one) and cite its pages: when a note feels short, the cited page
has the full explanation and a runnable program. Units 10–18 go past the crash course, into
performance, services, data, gRPC, events, cloud-native deployment and distributed systems.

- **Read online:** [kudakwashem.is-a.dev/courses/go](https://kudakwashem.is-a.dev/courses/go)
- **Source, updates and both PDFs:** [github.com/Kudakwashemaro/go-for-enterprise-software](https://github.com/Kudakwashemaro/go-for-enterprise-software)
- **Licence:** notes CC BY 4.0, code MIT

## How to use it

Each unit has two parts:

- **Notes:** what to watch, what to read, the condensed teaching (one section per GO7 lecture topic),
  key points, and questions to check yourself.
- **Practice:** *Predict* (write down what snippets print, then check), *Break it* (cause listed errors
  on purpose and record the messages), and *Build*: drills, the GO7 lab, homework, the crash-course
  exercise and projects. Each task has a "Done when" checklist and an "Explain" question.

There are no time estimates. Work through the units in order, and don't move on while a task scores
under 7/10. Projects can run alongside the next unit. The midterm (after unit 6) covers units 0–6. The
final (in unit 18) covers everything.

The work happens in your clone of the course repository (a Go module named `practice`). Each task gets its own
folder, such as `02-composite-data/d2-inventory/main.go`. Save a task file in VS Code and Claude offers
to mark it.

## Unit map

| # | Unit | Crash course | Graded work |
|---|------|--------------|-------------|
| 0 | Workflow: why Go, the toolchain, a first real program | pp. 1–12, 17, 20 | Lab 0 |
| 1 | Basics: types, constants, operators, strings, control flow, I/O | Sections 1–4 | Lab 1 · Ex 1 Grades · Ex 2 Units |
| 2 | Composite data: arrays, slices, maps, structs and JSON, pointers, nil, regex, templates | Section 5 · pp. 102–108 | Lab 2 · HW 1 Text Processing · Ex 3 Word Frequency |
| 3 | Functions: defer, panic and recover, closures, recursion, program design | Section 6 | Lab 3 · Ex 4 Safe Calculator · Project 1 Hog |
| 4 | Methods and interfaces: composition, interfaces in detail, DI and mocking | pp. 109–129 | Lab 4 · HW 2 Designing with Interfaces · Ex 5 Shapes |
| 5 | Errors, packages and modules: wrapping, modules, workspaces, layout | pp. 100, 130–135 · Section 11 | Lab 5 · Ex 8 Bank Package |
| 6 | Testing: subtests, examples, coverage, fuzzing, fakes, golden files, synctest | — | HW 3 Testing in Depth · Midterm |
| 7 | Concurrency I: goroutines, channels, select, context, patterns | Section 10 | Lab 6 |
| 8 | Concurrency II: worker pools, sync, memory model, race detector, errgroup, scheduler | pp. 155, 167 | Ex 7 Worker Pool · Project 2 Crawler and Log Pipeline |
| 9 | Generics, iterators, reflection, embed, build tags | Section 9 · pp. 60, 180 | Lab 7 · Ex 6 Generic Collections |
| 10 | Performance: benchmarks, pprof, traces, escape analysis, GC, PGO, linting | — | HW 4 Performance |
| 11 | Networking and HTTP: clients, servers, TCP, routing, middleware, templates, WebSockets | — | Lab 8 · Project 3 Bitcask KV Store |
| 12 | Data layer: database/sql, pgx, sqlc, migrations, transactions, Redis | — | Lab 9 |
| 13 | Production APIs: config, slog, shutdown, validation, errors, auth, rate limits, OpenAPI | — | Project 4 Production REST API |
| 14 | gRPC: protobuf and buf, streaming, interceptors, deadlines, gateway | — | Lab 10 · HW 5 A gRPC Service |
| 15 | Event-driven: NATS JetStream, Kafka, outbox, idempotency, sagas | — | Lab 11 |
| 16 | Cloud-native: Docker, Kubernetes, probes, OpenTelemetry, CI/CD, operators | — | Lab 12 · HW 6 Kubernetes Tooling |
| 17 | Distributed systems (MIT 6.5840): MapReduce, Raft, replication, transactions | — | Project 5 MapReduce and Raft |
| 18 | Special topics: interpreters, unsafe, cgo, WebAssembly, microservice design | p. 181 | Lab 13 · Capstone · Final |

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
