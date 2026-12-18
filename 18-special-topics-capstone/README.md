# Unit 18 · Special Topics and Capstone: practice

> Notes: [NOTES.md](NOTES.md) · Setup: `gcc` for the cgo items; Node for `js/wasm`
> (`node "$(go env GOROOT)/lib/wasm/wasm_exec_node.js" file.wasm`); wazero for `wasip1`
> (`go run github.com/tetratelabs/wazero/cmd/wazero@latest run file.wasm`). The Capstone needs Docker,
> kind, `buf` and `sqlc` (all installed) and the modules from units 12–16.

This page holds more work than any other, so plan it before you start. Do Predict and Break it first,
then the three drills in any order, then Lab 13 stage by stage. Start the capstone with Stage 0, the
design document, and have it marked before you write service code: moving a boundary on paper is
cheap, while moving it across three services means rewriting protos, migrations and tests. Each
capstone stage is marked on its own, so keep the earlier stages' tests passing as you add the next. A
score under 7 comes with a short "Fix next" list: fix those points, rerun the checks, and save again.

Leave the Final for last. It has its own rules, set out under its heading, and its own marking instead
of the usual 10-point rubric, so read them before you begin. Treat it as a review rather than
something to cram for: reread section 5 of the notes and each unit's Key points first, then answer
Part A without notes, as its rules ask. An answer you're unsure of is useful information. Write your
best attempt, and when you open the notes afterwards, mark what you changed.

## 1. Predict → `answers.md`

Working out a parse by hand is the quickest test of whether the Pratt loop has really clicked, and P4
to P6 check unsafe and runtime facts that are hard to recall exactly. Use the Calc interpreter from
the notes (precedence `+ -` = 1, `* /` = 2, prefix `-` binds tightest).

- **P1.** `2 * 3 + 4 * 5`, `10 - 4 - 3` and `-3 * 2 - 1`.
- **P2.** Draw the tree for `2 * (3 + 4) - 1`, then give its value.
- **P3.** `let a = 7; let b = a / 2; a - b * 2` (integer division).
- **P4.** `b := []byte("hello")`; `copied := string(b)`; `shared := unsafe.String(unsafe.SliceData(b), len(b))`; then `b[0] = 'y'`. What do `copied` and `shared` print?
- **P5.** `type rec struct { a bool; b int32; c bool }`. What are `unsafe.Sizeof(rec{})` and `unsafe.Offsetof(rec{}.c)` on amd64?
- **P6.** The runtime program from the notes runs with `GOGC=off` and no `GOMEMLIMIT`. How many GC cycles?

## 2. Break it → `_break/<name>/main.go`

Each of these is the error you'll meet the first time you step outside a normal native build. Having
caused it on purpose, you'll know from the message which boundary you crossed. Paste each exact
message or output into `answers.md` under "Break it".

| Name | Make this happen |
|------|------------------|
| `uintptr-var` | Store `uintptr(unsafe.Pointer(&x)) + 8` in a variable, then convert it back; paste the `go vet` message |
| `cgo-off` | Build the cgo example with `CGO_ENABLED=0` |
| `js-native` | Import `syscall/js` in a program and `go build` it for your normal OS |
| `wasi-no-mount` | In a `wasip1` program, `os.ReadFile("/etc/hostname")`; run it under wazero without `-mount`, then with `-mount /etc:/etc` |

## 3. Build (marked)

### d1-astcheck: a linter with go/ast

Folder: `18-special-topics-capstone/d1-astcheck/`

`astcheck [-max-params N] [-max-lines N] path...` parses every `.go` file under the paths (skip `_test.go`
with `-tests=false`). It reports functions and methods with more than N parameters (default 3) or more
than N lines (default 40), the two rules from this course's style guide:

```
$ go run ./18-special-topics-capstone/d1-astcheck -max-lines 30 ./16-cloud-native/d1-health-svc
16-cloud-native/d1-health-svc/main.go:52:6: run is 47 lines (max 30)
```

(The finding is an example; yours depends on your code.)

**Done when:**
- [ ] Uses `go/parser.ParseFile` with a shared `token.FileSet`, `ast.Inspect` (or walking `f.Decls`), and `fset.Position` for `file:line:col`.
- [ ] Counts parameters correctly for `func f(a, b int, c string)` (3, not 2) and for methods (the receiver doesn't count).
- [ ] Tests run it on `testdata/` files with known violations and compare with golden output; a file with a syntax error is reported and skipped, not fatal.
- [ ] Exit status 1 when there are findings, 0 when clean, 2 on bad flags.

**Explain:** `ast.Inspect` visits nodes in what order? Why does that make "which function am I inside?" awkward, and how did you handle it?

**If you get stuck:** section 2 of the notes shows `go/parser` and `ast.Inspect` at work, and
`go doc go/ast.FuncDecl` and `go doc go/ast.Field` show where parameters and positions live. The usual
counting bug is to count fields instead of the names in each field, which gives 2 for
`a, b int, c string`. Put a function with unnamed parameters, such as `func f(int, string)`, in
`testdata/` too: it catches the opposite mistake.

### d2-wasm-validate: one validator, three targets

Folder: `18-special-topics-capstone/d2-wasm-validate/` with `validate/` (the package), `cmd/web/` (js/wasm),
`cmd/cli/` (native and wasip1) and `cmd/serve/` (a static file server).

Package `validate` exports `Invoice(raw []byte) []Problem`: it parses JSON
`{"number":"INV-2026-0042","customer":"…","lines":[{"desc":"…","qty":2,"unit_cents":1500}]}` and reports
problems such as a bad number format, an empty customer, no lines, or quantity ≤ 0, each with a field path
(`lines[1].qty`).

**Done when:**
- [ ] `validate` has table tests and a fuzz test (`FuzzInvoice`: never panics on any input).
- [ ] `cmd/web` (`//go:build js && wasm`) exports `validateInvoice(jsonString)` to JavaScript, returning an array of `{field, message}`. A small `index.html` calls it on every keystroke and lists the problems. `cmd/serve` serves the page, `wasm_exec.js` and the `.wasm` file.
- [ ] `cmd/cli` reads a file path from `os.Args` and prints the problems. It runs natively and under wazero (`-mount` the folder holding the file). Paste both runs into a comment.
- [ ] The README of the task (a few lines in `main.go` comments is fine) gives the three build commands and the `.wasm` sizes.

**Explain:** The same `validate` package runs in the browser, the CLI and (later) the server. What stops you from importing `net/http` or `os` in it, and why is that a good boundary anyway?

**If you get stuck:** section 3 of the notes (WebAssembly) has the `js.FuncOf` pattern and the two
targets side by side. Get `validate` and its tests right natively first; the three `cmd/` programs are
then thin wrappers. In `cmd/web`, watch for two traps: a `main` that returns takes your exported
function with it, and `js.ValueOf` accepts only the types its documentation lists (basic values,
`js.Value`, `[]any` and `map[string]any`), so passing it a slice of your own structs panics with
`ValueOf: invalid value`.

### d3-unsafe-or-not: measure before you reach for unsafe

Folder: `18-special-topics-capstone/d3-unsafe-or-not/` (a package with benchmarks only)

Write benchmarks (`for b.Loop()`) for `[]byte` → `string` in three situations, each with a plain `string(b)`
version and an `unsafe.String` version:

1. a map lookup `m[string(key)]`;
2. building a log line with `+` and returning it;
3. storing the string in a long-lived map.

**Done when:**
- [ ] `go test -bench . -benchmem -count 10 | tee old.txt`, then `benchstat` output pasted into `RESULTS.md`.
- [ ] `RESULTS.md` explains each result, including the case where the compiler already avoids the copy, and the case where the unsafe version is *wrong* (the map keeps a string that later changes when the byte slice is reused). Show that bug with a failing test, marked `t.Skip("demonstrates the bug")` once you've pasted its output.
- [ ] No `unsafe` survives outside the benchmark file.

**Explain:** State the rule you would put in a code review for using `unsafe.String`.

**If you get stuck:** section 3 of the notes (unsafe) explains what `unsafe.String` shares, and unit
10's sections on benchmarking and escape analysis cover the method. Read the `allocs/op` column from
`-benchmem` before the timings: it shows where a copy happens at all. For the bug test, reuse one byte
slice for two different keys, the way a loop reading records into a buffer would.

### lab13-interpreter: An Interpreter in Go (GO7 Lab 13)

Folder: `18-special-topics-capstone/lab13-interpreter/` with packages `token/`, `lexer/`, `ast/`, `parser/`,
`eval/`, and `cmd/mini/` (a REPL and file runner).

Build **Mini**, a small expression language of your own design with these features:

```
let max = fn(a, b) { if (a > b) { a } else { b } };
let fib = fn(n) { if (n < 2) { n } else { fib(n - 1) + fib(n - 2) } };
let adder = fn(x) { fn(y) { x + y } };
print(max(3, 9), fib(15), adder(2)(40), len("héllo"));
```

```
9 610 42 5
```

**Stage 1: lexer.**
- [ ] Integers, strings with `\"` and `\n` escapes, booleans, names, keywords (`let fn if else true false return`), `== != < > <= >=`, `+ - * / !`, delimiters. Every token carries line and column.
- [ ] Table tests, plus one test that lexes the whole sample program above and checks the token list.

**Stage 2: parser.**
- [ ] A Pratt parser for expressions (prefix `-` and `!`, the infix operators with precedence `== !=` < `< >` < `+ -` < `* /` < call), plus `let` and `return` statements, `if`/`else` as an *expression*, function literals and calls.
- [ ] Every AST node has a `String()` that prints it fully parenthesised. Tests check `1 + 2 * 3` → `(1 + (2 * 3))`, `-a * b` → `((-a) * b)`, `a + b(c * d)` → `(a + b((c * d)))`.
- [ ] Errors carry positions (`2:14: expected ")", got "{"`), and the parser reports *several* errors per program, not just the first.
- [ ] `FuzzParse` runs for 30 seconds without a panic.

**Stage 3: evaluator.**
- [ ] Values: integers, booleans, strings, functions (closures holding their defining environment), `null`. Built-ins `len` (counts characters, not bytes, so `len("héllo")` is 5) and `print`.
- [ ] Environments are chained (`outer`), so the sample's `adder` closure and recursive `fib` work.
- [ ] Run-time errors are values with positions: `3:7: type mismatch: INTEGER + BOOLEAN`, `undefined: foo`, `division by zero`. A `return` inside nested blocks returns from the function, not just the block.
- [ ] Table tests for every feature, and the sample program as an end-to-end test.

**Stage 4: the REPL.**
- [ ] `go run ./18-special-topics-capstone/lab13-interpreter/cmd/mini` starts a REPL with a `>> ` prompt that keeps the environment between lines. `mini file.mini` runs a file and exits with status 1 on an error.

**Explain** (top of `eval/eval.go`): How does your evaluator make `adder(2)(40)` return 42 after `adder` has already returned? Name the data structure involved.

**If you get stuck:** sections 1 and 2 of the notes build the same lexer, Pratt loop and evaluator for
Calc; Mini adds more token kinds and node types to that shape. In the Pratt loop, a call is an infix
operator: a `(` that follows an expression, binding tighter than anything else. If recursive `fib`
reports `undefined: fib`, compare when the function value captures its surroundings with when `let`
binds the name.

### capstone: Microservice System (GO7 Capstone)

Folder: `18-special-topics-capstone/capstone/` (its own `go.work`/module is fine if you prefer; say so in `docs/design.md`).

An **invoicing platform** grown from Project 4 (unit 13), as three services and a gateway:

| Service | Owns | Talks |
|---------|------|-------|
| `invoices` | invoices and lines (Postgres) | gRPC API; publishes `invoices.issued` via an outbox |
| `payments` | payments (its own Postgres database or schema) | consumes `invoices.issued`; gRPC `Pay`; publishes `payments.completed` / `payments.failed` |
| `notifier` | nothing durable but a dedup table | consumes events and "sends" emails (to a Mailpit container, or a log) |
| `gateway` | nothing | public REST/JSON (grpc-gateway or hand-written), JWT auth, rate limits, RFC 9457 errors |

Each stage is marked on its own.

**Stage 0: design.** `docs/design.md` (2–4 pages), before code:
- [ ] Context and goals; each service and the data it owns; the proto files (in `proto/`, linted with `buf lint`); event subjects and payload schemas; the "pay an invoice" saga with its compensations.
- [ ] A failure table: for each dependency (each DB, NATS, each service), what users see while it is down, and what happens when it comes back.
- [ ] Two SLOs with how you'll measure them. A list of what you deliberately left out.

**Stage 1: invoices.**
- [ ] Ports and adapters: `internal/invoices/{domain,app,adapters}`. The domain has no imports of `pgx`, `grpc` or `nats`.
- [ ] Postgres with goose migrations and sqlc queries; the gRPC server with deadlines checked; the outbox table written in the *same transaction* as the invoice.
- [ ] Unit tests for the domain with fakes; one integration test against a real Postgres container (skipped with a clear message when Docker isn't available).

**Stage 2: payments and notifier.**
- [ ] NATS JetStream consumers with explicit acks, idempotent by event ID (a processed-events table), with a dead-letter subject after N failures.
- [ ] The saga: an issued invoice → payment attempt → `payments.completed` marks the invoice paid, while `payments.failed` after retries marks it `payment_failed` and notifies the customer. Every step is idempotent.
- [ ] A test that delivers the same event twice and checks that one payment and one email result.

**Stage 3: gateway.**
- [ ] `POST /v1/invoices`, `GET /v1/invoices/{id}`, `POST /v1/invoices/{id}/pay`, `GET /v1/invoices?status=&cursor=` (cursor pagination).
- [ ] JWT (HS256 from a secret file) with a scope check; a per-client token bucket; problem-details errors with gRPC codes mapped to HTTP statuses (NotFound → 404, InvalidArgument → 400, Unavailable → 503).

**Stage 4: observability.**
- [ ] One trace from `curl` through gateway → invoices (gRPC) → outbox relay → NATS → payments → notifier: propagate `traceparent` in NATS message headers yourself. Screenshot or export it from Jaeger into `docs/`.
- [ ] RED metrics on every service, plus `outbox_lag_seconds` and consumer lag. `slog` JSON logs include `trace_id`.

**Stage 5: deploy.**
- [ ] `deploy/compose.yaml` brings everything up with one command: Postgres, NATS, Jaeger, Prometheus, Mailpit and the four services. `make demo` (or a script) runs the happy path and prints the final invoice status.
- [ ] `deploy/k8s/` runs it on kind with probes, resources, ConfigMaps, Secrets as files and `GOMEMLIMIT` from the limit. `.github/workflows/ci.yml` and `.golangci.yml` as in Lab 12.

**Stage 6: failure drills.** In `docs/drills.md`, do each of these during a load loop (`hey`, `k6` or a Go program) and record what happened against what the design said would happen:
- [ ] kill `payments` for 60 s;
- [ ] stop NATS for 60 s;
- [ ] restart Postgres for `invoices`;
- [ ] deploy a new `gateway` version with `kubectl rollout restart`.

Fix anything that lost data or double-charged, and explain the fix.

**Done when (whole capstone):**
- [ ] `go test -race ./18-special-topics-capstone/capstone/...` passes; `go vet`, `staticcheck` and golangci-lint are clean.
- [ ] A new reader can run the demo from `docs/design.md` alone.
- [ ] No service reads another service's tables, and no business rule lives in an adapter.

**Explain** (end of `docs/design.md`): Your payment consumer crashes after charging but before acking the event. Walk through exactly what happens next, and point to the code that keeps the customer from being charged twice.

**If you get stuck:** section 4 of the notes is the design toolkit, and each stage reuses an earlier
unit: 12 for migrations and sqlc, 14 for gRPC and the gateway, 13 for JWT, rate limits and problem
details, 15 for the outbox, idempotent consumers and the saga, 16 for traces, metrics, images and
kind. Keep `domain` free of infrastructure imports from the first commit; `go list -deps` on the
domain package shows whether one has crept in. When a drill loses or duplicates data, compare what
happened with your failure table in `docs/design.md` before changing code: the gap between the two
usually points at the bug.

### final: the Final (units 0–18)

Folder: `18-special-topics-capstone/final/`. Untimed, closed-notes for Part A (open the notes only after
you've written your answers, and mark what you changed). Parts B and C are open-book.

**Part A: written** (`final/answers.md`). Answer in a few sentences each, with a short snippet where asked.

1. Slices: what does `append` do when `len == cap`, and how can two slices end up sharing a backing array? (Show a 3-line example.)
2. Why is a nil `*T` stored in an `error` interface not equal to `nil`? How do you avoid returning one?
3. Value or pointer receiver: give the rules you use, and the method-set consequence for interfaces.
4. Wrapping errors: `%w`, `errors.Is`, `errors.AsType`. When should a package export a sentinel error, and when an error type?
5. Name three ways a goroutine leaks, and the tool that finds each (one of them is Go 1.27's).
6. `context.Context`: what must every function that receives one do, and what must it never do with it?
7. When do you choose generics, and when an interface? Give one example of each from your own tasks.
8. You're told an endpoint is slow. List your steps, in order, and the tool for each.
9. In Raft, why does a leader only count replicas to commit entries from its current term?
10. Design question: you have one service that both serves HTTP and consumes a queue. What changes if you split it into two deployments, and how do you decide?

**Part B: code** (`final/jobs/`). A small job runner library:
- [ ] `Runner` with `Submit(ctx, Job) (ID, error)`, a fixed worker count, per-job timeout, retries with exponential backoff and jitter for errors marked retryable (`errors.Is(err, ErrRetryable)`), and `Shutdown(ctx)` that stops accepting, drains, and returns when done or when ctx ends.
- [ ] `Stats()` returns counts by state. Prometheus metrics are optional.
- [ ] Tests with `testing/synctest` for the backoff and timeout timing (no real sleeping), a `-race` stress test with 1,000 jobs, and a test that `Shutdown` doesn't leak goroutines.

**Part C: review** (`final/review.md`). Each snippet has at least one bug. Name it, say how it shows up, and give the fix (one or two lines each):

```go
// A
func firstOf(urls []string, fetch func(string) string) string {
	ch := make(chan string)
	for _, u := range urls {
		go func() { ch <- fetch(u) }()
	}
	return <-ch
}

// B
func lookup(m map[string]int, k string) (int, error) {
	var nf *NotFound
	v, ok := m[k]
	if !ok {
		nf = &NotFound{k}
	}
	return v, nf
}

// C
func countAll(items []string) int {
	var wg sync.WaitGroup
	n := 0
	for range items {
		wg.Go(func() { n++ })
	}
	wg.Wait()
	return n
}

// D
func sizes(paths []string) (int64, error) {
	var total int64
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			return 0, err
		}
		defer f.Close()
		st, err := f.Stat()
		if err != nil {
			return 0, err
		}
		total += st.Size()
	}
	return total, nil
}

// E
func withSuffixes(base []string) ([]string, []string) {
	a := append(base, "-a")
	b := append(base, "-b")
	return a, b
}
```

**Done when:**
- [ ] Part A: all ten answered; Claude marks each as correct, partly or wrong, with the unit to revisit.
- [ ] Part B: the tests pass with `-race -count=5`; tooling clean.
- [ ] Part C: every bug found and fixed, with a test or a `go run -race` output proving at least two of them.

**Explain** (top of `final/answers.md`): Which unit changed how you write Go the most, and what do you now do differently?

**If you get stuck:** go back to the units, not to an answer. Part A: question 1 is unit 2; 2 is units
4 and 5; 3 is unit 4; 4 is unit 5; 5 is units 7, 8 and 10; 6 is unit 7; 7 is unit 9; 8 is units 10
and 16; 9 is unit 17; 10 is units 15, 16 and 18. Part B draws on units 5 to 8. Part C draws on units
2 to 5, 7 and 8.
