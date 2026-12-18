# Unit 10 · Performance: practice

> Notes: [NOTES.md](NOTES.md) · Tools (installed): `benchstat`, `staticcheck`, `golangci-lint`, `govulncheck`

Benchmark numbers depend on the machine and on what else is running. Close heavy programs before you
measure, and compare only runs from the same machine. Never commit `*.out`, `*.prof`, `*.test` or trace
files. Delete them when a task is done (`default.pgo` in HW 4 is the one exception).

The tasks here are marked on evidence, not on speed. Every claim you write in a `.md` file ("faster",
"no allocations", "fixed") needs the command and its real output next to it. Write the tests first
and keep them passing through every change, because a benchmark of wrong code measures nothing. Do the
drills in order before HW 4, which uses all of them, and run `go vet` and `staticcheck` on the folder
each time. A score under 7 comes with a short "Fix next" list: work through it, save, and the task is
marked again.

## 1. Predict → `answers.md`

Performance intuitions are wrong surprisingly often, and these six are common ones; checking each
guess against a real run is the habit this whole unit is built on. Write `10-performance/answers.md`:
your prediction first, then what happened.

- **P1.** On linux/amd64, what do these print? `unsafe.Sizeof(struct{ a bool; b int32; c bool }{})` and `unsafe.Sizeof(struct{ a, c bool; b int32 }{})`
- **P2.** `testing.AllocsPerRun(100, func() { _ = strconv.Itoa(42) })` and the same with `4200`. (Hint: look at how `strconv` handles small numbers.)
- **P3.** `func f() *int { x := 1; return &x }`. What does `go build -gcflags=-m` say about `x`?
- **P4.** The same allocating program runs with `GOGC=50` and with `GOGC=100`. Which one runs more GC cycles, and which one uses more memory?
- **P5.** `strings.ToUpper(name)` written as a statement on its own line. Does it compile? What does `staticcheck` report, and with which check code?
- **P6.** Two goroutines each run `total++` once on a shared `int`, and `main` waits for both. Without `-race` the program prints 2. What does `go run -race` print?

## 2. Break it → `_break/<name>/main.go`

Each of these mistakes compiles, and each is caught by a different tool, so provoking them on purpose
teaches you which tool to reach for when you suspect one. Paste each tool's exact message into
`answers.md`.

| Name | Make this happen |
|------|------------------|
| `copied-lock` | Pass a struct that contains a `sync.Mutex` to a function by value (`go vet`) |
| `data-race` | Two goroutines write the same variable (`go run -race`: paste the first 6 lines) |
| `unchecked-error` | Call `os.WriteFile` and ignore its error (`golangci-lint run`) |
| `ignored-result` | Call `strings.TrimSpace(s)` as a statement (`staticcheck`) |
| `vulnerable-dep` | In a throwaway module **outside** the workbook (`cd "$(mktemp -d)"`), require `golang.org/x/text@v0.3.7` and call `language.ParseAcceptLanguage`. Paste the `govulncheck ./...` summary |

## 3. Build (marked)

From this unit on, every task has `_test.go` files, and the marker runs them.

### d1-struct-layout: padding

Folder: `10-performance/d1-struct-layout/`

```go
type Event struct {
	Active bool
	ID     int64
	Kind   uint8
	Count  int32
	Flag   bool
}
```

Print `unsafe.Sizeof` and an `unsafe.Offsetof` table for every field. Then define `PackedEvent` with the
same fields reordered to be as small as possible, and print the same table.

**Done when:**
- [ ] `Event` is 32 bytes and `PackedEvent` is 16 bytes on linux/amd64.
- [ ] The offset tables are aligned, and a comment marks where the padding is.
- [ ] A test asserts both sizes, so a later field change that breaks the layout fails the build.

**Explain** (comment at the top of main.go): Where does the padding in `Event` come from, and what rule did you use to reorder the fields?

**If you get stuck:** work out each field's offset on paper first, with the comments on `Loose` and
`Tight` in section 1 of the notes as your model, then check your numbers against the program's.
`unsafe.Offsetof` takes a field selector such as `unsafe.Offsetof(e.Count)`, not a string, and
`unsafe.Alignof` shows a field's alignment when an offset surprises you.

### d2-cache-lines: measure the hardware

Folder: `10-performance/d2-cache-lines/` (a package with only `_test.go` files is fine, or put the code in `cache.go`)

1. A `[2048][2048]int64` grid with `SumRows` and `SumCols`, a test that they return the same total, and a benchmark for each.
2. Two counter structs, `together` (two `atomic.Int64` side by side) and `apart` (padded onto separate cache lines). A benchmark for each runs two goroutines (`sync.WaitGroup.Go`) that each add 1 a million times to their own counter.
3. `RESULTS.md` holds the output of `go test -bench . -count 6 ./10-performance/d2-cache-lines > bench.txt` passed through `benchstat bench.txt`, plus your CPU model and cache sizes (`lscpu`).

**Done when:**
- [ ] All benchmarks use `for b.Loop()`, and the correctness test passes.
- [ ] `RESULTS.md` says which traversal was faster and by what factor, and the same for `together` against `apart`. If a result surprises you, say why you think it happened.
- [ ] The padding size is derived from a named constant (`const cacheLine = 64`), not a magic 56.
- [ ] `go test -race ./10-performance/d2-cache-lines` passes.

**Explain:** Neither goroutine in `together` reads the other's counter, so why do they slow each other down?

**If you get stuck:** section 1 of the notes has both experiments as fragments; the work is wrapping
them in benchmarks. Watch what each iteration really measures: arrays are values in Go (unit 2), so a
large one passed by value is copied on every call, and the benchmark can end up timing the copy instead
of the access pattern. Unit 8 covers starting goroutines and waiting for them.

### d3-escape: allocations you can see

Folder: `10-performance/d3-escape/`

Three ways to format a key and an integer as `"retries=1234"`:

| Function | Uses |
|----------|------|
| `SprintfPair(k string, v int) string` | `fmt.Sprintf` |
| `ConcatPair(k string, v int) string` | `+` and `strconv.Itoa` |
| `AppendPair(dst []byte, k string, v int) []byte` | `append` and `strconv.AppendInt`, writing into the caller's buffer |

**Done when:**
- [ ] A table-driven test checks the output of all three (include a negative number and 0).
- [ ] A test uses `testing.AllocsPerRun` to assert that `AppendPair` into a buffer with enough capacity allocates **0** times.
- [ ] A benchmark for each, with `b.ReportAllocs()`. `ESCAPE.md` has the `-benchmem` output and the `go build -gcflags=-m ./10-performance/d3-escape` lines for each function, with one sentence per function explaining why its values do or don't escape.

**Explain:** `AppendPair` is the fastest, but it's the least pleasant to call. When is the `append` style worth it, and when is `Sprintf` the right choice?

**If you get stuck:** for the zero-allocation test, make the buffer once, outside the function you
pass to `testing.AllocsPerRun`, and reuse it with `buf[:0]`; a buffer made inside can end up in the
count. For `ESCAPE.md`, read section 3, Escape analysis, then look for the `-gcflags=-m` lines that
name your functions' parameters and the arguments you pass to `fmt.Sprintf`.

### d4-lint-sweep: five tools, one file

Folder: `10-performance/d4-lint-sweep/`

Copy this program in, as it is, into `main.go`:

```go
package main

import (
	"fmt"
	"os"
	"strings"
	"sync"
)

type stats struct {
	mu    sync.Mutex
	count int
}

func report(s stats) { fmt.Printf("%d lines\n", s.count, "done") }

func main() {
	data, _ := os.ReadFile("in.txt")
	var s stats
	lines := strings.Split(string(data), "\n")
	for i := 0; i < len(lines); i++ {
		strings.TrimSpace(lines[i])
		s.count++
	}
	os.WriteFile("out.txt", data, 0o644)
	report(s)
}
```

Then run `go vet`, `staticcheck`, `golangci-lint run --config 10-performance/d4-lint-sweep/.golangci.yml`
(write that config: the v2 example in the notes), `go fix -diff` and `govulncheck` on the folder. Record
every finding in `LOG.md`, then fix them all.

**Done when:**
- [ ] `LOG.md` lists each tool's raw output before the fixes, one line per finding saying what you changed.
- [ ] After the fixes, `gofmt`, `go vet`, `staticcheck` and `golangci-lint` report nothing, and `govulncheck` finds no vulnerability that your code calls. Every error is handled, and a missing `in.txt` prints a message to stderr and exits 1.
- [ ] Your `.golangci.yml` is valid (`golangci-lint config verify --config …`).

**Explain:** Why didn't any tool complain about `data, _ := os.ReadFile(...)`, and what did you decide to do about it?

**If you get stuck:** run the tools one at a time, in the order of the table in section 4 of the notes,
and paste each output into `LOG.md` before you change anything, because fixing one finding changes
what the others report. `report passes lock by value` is about how `report` receives its `stats`
(unit 8 explains why a mutex must not be copied). If golangci-lint rejects your config, compare its
first line with the example in section 4.

### hw4-performance: make it fast, prove it (GO7 HW 4)

Folder: `10-performance/hw4-performance/`

An access-log analyser. Each input line has this format (malformed lines are counted, not fatal):

```
203.0.113.9 - - [18/Dec/2026:10:00:00 +0000] "GET /api/items HTTP/1.1" 200 512
```

Save this as `testdata/access.log`:

```
203.0.113.9 - - [18/Dec/2026:10:00:00 +0000] "GET /api/items HTTP/1.1" 200 512
198.51.100.4 - - [18/Dec/2026:10:00:01 +0000] "GET /api/items/7 HTTP/1.1" 404 64
203.0.113.9 - - [18/Dec/2026:10:00:02 +0000] "POST /api/items HTTP/1.1" 201 128
192.0.2.33 - - [18/Dec/2026:10:00:02 +0000] "GET /static/app.js HTTP/1.1" 200 20480
203.0.113.9 - - [18/Dec/2026:10:00:03 +0000] "GET /api/items HTTP/1.1" 500 32
198.51.100.4 - - [18/Dec/2026:10:00:04 +0000] "GET /static/app.js HTTP/1.1" 304 0
this line is broken
192.0.2.33 - - [18/Dec/2026:10:00:05 +0000] "GET /api/items HTTP/1.1" 200 512
```

```
$ go run ./10-performance/hw4-performance 10-performance/hw4-performance/testdata/access.log
lines: 8 (1 malformed)
status: 2xx=4 3xx=1 4xx=1 5xx=1
top IPs by requests:
  203.0.113.9     3
  192.0.2.33      2
  198.51.100.4    2
top paths by bytes:
  /static/app.js  20480
  /api/items      1184
  /api/items/7    64
```

Ties sort by name, ascending. The work goes in stages, so commit to the method, not to a final speed:

1. **v1, straightforward.** Write the obvious version (`strings.Split`, `fmt.Sscanf` or `regexp`, whatever you'd write first), with `Analyze(r io.Reader) (Report, error)` doing the work and `main` only printing. A test checks the sample above exactly. A second test generates 200,000 lines with `math/rand/v2` and a fixed seed (`rand.New(rand.NewPCG(1, 2))`) and checks totals you can compute while generating.
2. **Measure.** `BenchmarkAnalyze` on the 200,000-line input, then CPU and heap profiles. Save `go test -bench Analyze -count 6` as `v1.txt`.
3. **Optimise in at least three separate steps.** Each step is one idea (for example: no regexp, no per-line `Split`, `bufio.Scanner` with `Bytes()`, parse integers without allocating, presize maps). After each step the tests pass and you save `vN.txt`.
4. **PGO.** Copy a CPU profile of the final version to `default.pgo` in the folder, benchmark again, and report the difference, even if there is none.

`REPORT.md`: for each step, what you changed, the top 5 lines of `pprof -top -cum` *before* the step, and
`benchstat vN-1.txt vN.txt`. Finish with `benchstat v1.txt vFinal.txt`.

**Done when:**
- [ ] The sample output matches exactly, and both tests pass at every step (`go test -race` too).
- [ ] At least three optimisation steps, each with its own benchstat comparison, and each one statistically significant or honestly reported as `~`.
- [ ] The final version is at least 5× faster than v1 in sec/op **or** allocates at least 10× less (B/op), on your machine.
- [ ] `REPORT.md` names the hot function from the first profile and shows it gone or shrunk in the last.
- [ ] `go version -m` on a built binary shows the `-pgo` setting, and the report says what PGO changed.
- [ ] `gofmt`, `go vet`, `staticcheck` and `golangci-lint run` are clean, `govulncheck` finds no vulnerability that your code calls, and no profile files are left except `default.pgo`.

**Explain:** Which single change gave the biggest win, and how did the profile point you to it before you made it?

**If you get stuck:** get v1 correct and tested before you think about speed, and generate the
200,000-line input in one helper that returns both the text and the expected totals, so the test and
the benchmark share it. Then let the profile choose each step: read `-top -cum` down to your first
function and change only what is hot (section 3 of the notes). If `go version -m` shows no `-pgo`
line, `default.pgo` isn't in the folder with `package main`, or the binary was built before you added
it.
