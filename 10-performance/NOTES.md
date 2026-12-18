# Unit 10 · Performance

> After this unit you can measure Go code with benchmarks, find where the time and memory go with
> pprof, traces and escape analysis, tune the garbage collector, and keep a codebase clean with
> vet, staticcheck, golangci-lint and govulncheck.

| | |
|-|-|
| **GO7 topics** | Mechanical sympathy · Benchmarking · Profiling, tracing, escape analysis and the GC · Static analysis, linting and vulnerability scanning |
| **Practice** | [README.md](README.md): 4 drills, HW 4 |

## Before you start

Units 0 to 9 taught the language. From here on, the units are about the work around the code: making
it fast, shipping it, running it and keeping it safe. The question each task asks changes from "does
it compile and pass its tests?" to "how do you know?". In this unit, every claim such as "faster" or
"no allocations" has to come with the measurement that shows it.

You bring three things from earlier units. Benchmarks live in `_test.go` files and run under
`go test`, as in [unit 6's section on testing](../06-testing/NOTES.md#1-testing). False sharing and
the mutex profile only make sense once you know goroutines and locks from
[unit 8](../08-concurrency-2/NOTES.md#2-conventional-synchronization-and-the-memory-model). And escape
analysis is about values versus pointers, from
[unit 2](../02-composite-data/NOTES.md#4-value-vs-reference-semantics-pointers-and-nil).

The tools are few. The hard part is reading their output honestly: benchmark numbers wobble from run
to run, profiles are full of runtime functions you've never heard of, and it's tempting to optimise
what looks slow instead of what the profile shows. The habit this unit builds, measure, change one
thing, measure again, carries into every unit after it.

A good way through:

1. Watch the ★ videos. If you watch only one, make it Dave Cheney's overview.
2. Read the notes with a terminal open, and run one benchmark and one profile yourself in
   `playground/` before you start a task. Your numbers will differ from the ones printed here; compare
   ratios, not absolute times.
3. Answer Check yourself without looking.
4. Then start the [practice](README.md). Do the drills before HW 4, which uses every tool they
   introduce.

## Watch

| | Video | Who | Length |
|-|-------|-----|--------|
| ★ | [Go Class 34: Mechanical Sympathy](https://www.youtube.com/watch?v=7QLoOd9HinY) | Matt Holiday | 24:56 |
| ★ | [Go Class 35: Benchmarking](https://www.youtube.com/watch?v=nk4rALKLQkc) | Matt Holiday | 34:30 |
| ★ | [Go Class 36: Profiling](https://www.youtube.com/watch?v=MDB2x1Di5uM) | Matt Holiday | 37:06 |
| ★ | [Go Class 37: Static Analysis](https://www.youtube.com/watch?v=GyoMEerSd0I) | Matt Holiday | 14:51 |
| ★ | [Seven Ways to Profile Go Applications](https://www.youtube.com/watch?v=2h_NFBFrciI) | Dave Cheney | 30:04 |
| | [Understanding Escape Analysis to Speed Up Your Code](https://www.youtube.com/watch?v=FUm0pfgWehI) | Bill Kennedy | 21:20 |
| | [An Introduction to "go tool trace"](https://www.youtube.com/watch?v=V74JnrGTwKA) | Rhys Hiltner | 37:21 |
| | [Advancing Go Garbage Collection with Green Tea](https://www.youtube.com/watch?v=gPJkM95KpKo) | Michael Knyszek | 24:17 |
| | [Boost performance of Go applications with profile-guided optimization](https://www.youtube.com/watch?v=FwzE5Sdhhdw) | Google Cloud Tech | 35:30 |

## Read

- [100 Go Mistakes: Optimizations](https://100go.co/#optimizations): CPU caches, false sharing, stack vs heap, inlining, the GC, in short items.
- [100 Go Mistakes #92: False sharing](https://100go.co/92-false-sharing/) and [#89: Inaccurate benchmarks](https://100go.co/89-benchmarks/).
- [LGWT: Iteration](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/iteration): your first benchmark, written test-first.
- [Blog: More predictable benchmarking with testing.B.Loop](https://go.dev/blog/testing-b-loop): why `b.Loop` replaced `b.N` loops.
- [Blog: Profiling Go Programs](https://go.dev/blog/pprof): a whole optimisation story driven by pprof.
- [Diagnostics](https://go.dev/doc/diagnostics): profiling, tracing and debugging tools on one page.
- [A Guide to the Go Garbage Collector](https://go.dev/doc/gc-guide): GOGC and GOMEMLIMIT, with interactive graphs.
- [Profile-guided optimization](https://go.dev/doc/pgo): how to collect and commit `default.pgo`.
- [Blog: Flight Recorder in Go](https://go.dev/blog/flight-recorder): keep the last seconds of trace in memory.
- [Tutorial: govulncheck](https://go.dev/doc/tutorial/govulncheck) and [Security best practices](https://go.dev/doc/security/best-practices).
- [golangci-lint](https://golangci-lint.run/) and the [staticcheck checks list](https://staticcheck.dev/docs/checks/).

## 1. Mechanical sympathy

Go hides the hardware less than most garbage-collected languages: you choose between values and
pointers, and the order of a struct's fields decides its layout in memory. That control is why the
same algorithm can run several times faster or slower depending on where its data sits.

Mechanical sympathy means writing code that suits the hardware. Three facts explain most surprises.

**Memory is slow and caches are fast.** The CPU loads memory in 64-byte *cache lines*. Reading the
next element of a slice is almost free, because it arrived with the last one. Jumping around memory
waits on RAM. The same sum, walked two ways over a `[2048][2048]int64` array:

```go
// fragment
for r := range size { for c := range size { total += grid[r][c] } } // next element is next in memory
for c := range size { for r := range size { total += grid[r][c] } } // jumps 16 KiB each step
```

```
BenchmarkSumRows-4   	     333	   3334368 ns/op
BenchmarkSumCols-4   	      61	  19162969 ns/op
```

That is the same work and a 5.7× difference (i7-7600U, your numbers will differ). The lessons for
everyday Go:

- Prefer a slice of values (`[]Order`) to a slice of pointers (`[]*Order`) or a linked list when you
  loop over them. Values are contiguous; pointers send the CPU somewhere else for each element.
- Keep hot fields together, and keep the data you scan small.

**Struct layout has padding.** Each field is aligned to its own size, so field order changes the size:

```go
// Field order changes a struct's size: the compiler pads to keep each field aligned.
package main

import (
	"fmt"
	"unsafe"
)

type Loose struct {
	Ok    bool    // 1 byte, then 7 bytes of padding so Price starts at 8
	Price float64 // 8 bytes
	Sold  bool    // 1 byte, then 7 more so the struct is a multiple of 8
}

type Tight struct {
	Price float64
	Ok    bool
	Sold  bool // 6 bytes of padding at the end
}

func main() {
	fmt.Println("Loose:", unsafe.Sizeof(Loose{}), "bytes, Price at", unsafe.Offsetof(Loose{}.Price))
	fmt.Println("Tight:", unsafe.Sizeof(Tight{}), "bytes, Price at", unsafe.Offsetof(Tight{}.Price))
}
```

Output:
```
Loose: 24 bytes, Price at 8
Tight: 16 bytes, Price at 0
```

A million `Loose` values take 23 MiB; a million `Tight` take 15 MiB. Only reorder fields where
you hold many values. Elsewhere, order fields for the reader.

**False sharing.** Two goroutines writing *different* variables that sit on the *same* cache line slow
each other down, because the line bounces between cores. Padding them apart fixes it:

```go
// fragment
type together struct{ a, b atomic.Int64 }                       // same cache line
type apart struct { a atomic.Int64; _ [56]byte; b atomic.Int64 } // a fills a whole line
```

```
BenchmarkTogether-4   	      44	  27090668 ns/op
BenchmarkApart-4      	     100	  12021078 ns/op
```

**Allocation costs.** Each heap allocation is work for `mallocgc` now and for the garbage collector
later. Fewer allocations usually beat clever arithmetic. To get there: preallocate (`make([]T, 0, n)`),
reuse buffers, use `strings.Builder`, and avoid `fmt` in hot loops (each argument becomes an `any` and
usually escapes).

## 2. Benchmarking

Intuition about speed is wrong often enough that Go builds measurement into `go test`. A benchmark
turns "I think this is faster" into a number, and `benchstat` turns two sets of numbers into a
statement about whether the difference is real.

A benchmark is a function `BenchmarkXxx(b *testing.B)` in a `_test.go` file. Since Go 1.24 the loop is
`for b.Loop()`:

```go
// fragment: join_test.go
func BenchmarkJoin(b *testing.B) {
	parts := make([]string, 100) // setup runs once, outside the timing
	for i := range parts {
		parts[i] = "item" + strconv.Itoa(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		Join(parts, ",")
	}
}
```

`b.Loop` starts the timer on its first call, so setup is not counted. It also keeps the loop body's
arguments and results alive, so the compiler can't delete the work you're measuring. That was the
classic `b.N` bug ([LGWT: Iteration](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/iteration)
still shows `b.N`, and both work). Its symptom is a result that's too good to be true: a fraction of a
nanosecond per op for a call that clearly does work, because the call was inlined and then removed.

```
$ go test -bench Join -benchmem ./join
BenchmarkJoin-4   	    2096	    536602 ns/op	   71403 B/op	     198 allocs/op
```

The columns are iterations, time per op, bytes allocated per op, and allocations per op. Useful flags:
`-bench Regexp` (which benchmarks run; `.` means all), `-run '^$'` (skip the tests), `-count 6`
(repeat), `-benchtime 2s` or `-benchtime 1000x`, and `-cpu 1,4`. Without `-run '^$'`, the tests run
first, and if one fails no benchmark runs at all: you see `--- FAIL` and no benchmark lines.

**One run proves nothing.** Machines are noisy. Run each version several times and compare with
`benchstat` (installed):

```
go test -bench Join -count 6 ./join > old.txt   # with out += p
# change Join to use strings.Builder
go test -bench Join -count 6 ./join > new.txt
benchstat old.txt new.txt
```

```
       │    old.txt     │               new.txt               │
       │     sec/op     │    sec/op     vs base               │
Join-4   279.151µ ± 61%   4.440µ ± 51%  -98.41% (p=0.002 n=6)

       │   old.txt    │              new.txt              │
       │  allocs/op   │ allocs/op   vs base               │
Join-4   198.000 ± 0%   8.000 ± 0%  -95.96% (p=0.002 n=6)
```

`±` is the spread across runs. On that run the laptop was busy, so the spread was wide. `p=0.002`
says the difference is still real. If benchstat prints `~`, the change made no measurable
difference. With fewer than six runs per file it can't give a confidence interval at all, and says so
in a footnote (`need >= 6 samples for confidence interval at level 0.95`), which is why `-count 6` is
the habit. Benchmark rules:

- Benchmark the change you're making and nothing else. Use realistic input sizes.
- Close other heavy programs, and compare runs from the same machine only.
- Test first. A fast wrong answer is worthless, so keep the tests passing between every step.
- To pin a function to zero allocations in a test, use `testing.AllocsPerRun(100, f)`.

## 3. Profiling, tracing, escape analysis and the GC

A benchmark tells you *how* slow something is; a profile tells you *where* the time or memory goes.
Most of a program's time is usually spent in a few places, and they're often not where you'd guess,
so let the profile choose what you change.

**Don't guess, profile.** `go test` writes profiles directly:

```
go test -bench . -cpuprofile cpu.out -memprofile mem.out
go tool pprof -top -cum cpu.out        # text: where time goes, including callees
go tool pprof -http :8080 cpu.out      # browser: flame graph (default view since Go 1.26)
```

Profile one package at a time: given `./...`, `go test` stops with
`cannot use -cpuprofile flag with multiple packages`. It also leaves the test binary (`words.test`
for package `words`) in the current folder. Delete it with the profiles when you're done.

Here is a word counter that compiles its regular expression inside the loop:

```go
// fragment
for _, line := range strings.Split(text, "\n") {
	wordRE := regexp.MustCompile(`[a-zA-Z']+`) // compiled once per line: the bug
	for _, w := range wordRE.FindAllString(line, -1) {
		counts[strings.ToLower(w)]++
	}
}
```

```
$ go tool pprof -peek 'words.Count$' cpu.out
     0.01s  0.93%  0.93%      0.81s 75.70%                | scratch/words.Count
                                             0.40s 49.38% |   regexp.(*Regexp).FindAllString
                                             0.39s 48.15% |   regexp.MustCompile
```

Half the time goes to `MustCompile`. Moving it to a package-level `var wordRE = regexp.MustCompile(...)`
took the benchmark from 37.3 ms/op to 2.2 ms/op, and from 18,023 to 6,006 allocations. `flat` is time in
the function itself, and `cum` includes everything it calls. Start from the top of `-top -cum` and look
for your own code. The first lines are usually `testing` functions whose `cum` covers the whole run, so
read down to the first function you wrote: that's where your choices begin.

| Profile | What it answers | How to get it |
|---------|-----------------|---------------|
| CPU | where is time spent? | `-cpuprofile`, or `/debug/pprof/profile?seconds=30` |
| heap | who allocates, and what is live? | `-memprofile`; `-sample_index=alloc_space` or `inuse_space` |
| block | where do goroutines wait (channels, Sleep, select)? | `-blockprofile`, or `runtime.SetBlockProfileRate(1)` |
| mutex | which locks are contended? | `-mutexprofile`, or `runtime.SetMutexProfileFraction(5)` |
| goroutine | what is every goroutine doing? | `/debug/pprof/goroutine?debug=2` |
| goroutineleak (1.27) | which goroutines are blocked forever? | `/debug/pprof/goroutineleak` |

In a long-running service, import `_ "net/http/pprof"` and serve `http.DefaultServeMux` on a private
port such as `localhost:6060`. Then `go tool pprof http://localhost:6060/debug/pprof/heap`. Never expose
it publicly.

**Execution traces** show *when* things happened, not how often: goroutines starting and blocking, GC
pauses, syscalls, and how busy each P (processor) was. Use a trace for latency problems that a CPU
profile averages away. Get one with `go test -trace trace.out` and open it with `go tool trace trace.out`.
In production, use the flight recorder (Go 1.25), which keeps the last few seconds in memory and writes
them out only when something goes wrong:

```go
// fragment
fr := trace.NewFlightRecorder(trace.FlightRecorderConfig{MinAge: 5 * time.Second})
if err := fr.Start(); err != nil {
	log.Fatal(err)
}
defer fr.Stop()
// ... later, when a request was slow:
f, _ := os.Create("slow.trace")
fr.WriteTo(f) // the last ~5 s; open with: go tool trace slow.trace
```

**Escape analysis.** The compiler decides whether each value can live on the goroutine's stack (free to
clean up) or must *escape* to the heap (the GC's job). Ask it with `-gcflags=-m`:

```go
// fragment: package clause, imports and main (which calls all three) left out
type point struct{ X, Y int }

func byValue() point { // the result is copied out: stays on the stack
	p := point{1, 2}
	return p
}

func byPointer() *point { // the pointer outlives the call: p moves to the heap
	p := point{3, 4}
	return &p
}

func sum(xs []int) (total int) { // xs is only read: it does not escape
	for _, x := range xs {
		total += x
	}
	return total
}
```

```
$ go build -gcflags=-m ./escape
escape/main.go:7:6: can inline byValue
escape/main.go:13:2: moved to heap: p
escape/main.go:17:10: xs does not escape
escape/main.go:27:15: a.X escapes to heap
```

The last line comes from `fmt.Println(a.X, ...)`: passing an `int` as `any` boxes it. Common causes of
escape are returning a pointer to a local, storing a pointer in something long-lived, passing values as
`any` or through an interface, closures captured by goroutines, and slices whose size isn't known at
compile time. Escape isn't wrong. Check it only in code a profile showed is hot. `can inline` means small
functions are copied into their callers, which removes the call cost and often lets the values stay on the
stack.

**The garbage collector.** Go's GC is concurrent: it marks live memory while your goroutines run, with
pauses well under a millisecond. Since Go 1.26 the default is the **Green Tea** collector, which scans
memory page by page and is gentler on CPU caches. You tune it with two knobs:

- `GOGC` (default 100) means "collect when the heap has grown by 100% over the live heap". Higher values
  mean fewer collections and more memory, and `off` disables the collector.
- `GOMEMLIMIT` (for example `512MiB`) is a soft cap on the whole Go heap. The GC works harder as you
  approach it. In containers, set it to about 90% of the container's memory limit.

A program that allocates 200 × 1 MiB but keeps only the last 10 (numbers vary run to run):

```
GOGC=100: GC cycles: 20, heap in use: 15 MiB
GOGC=400: GC cycles: 4, heap in use: 56 MiB
GOGC=off: GC cycles: 0, heap in use: 200 MiB
GOGC=off GOMEMLIMIT=64MiB: GC cycles: 5, heap in use: 18 MiB
```

`GODEBUG=gctrace=1` prints one line per collection: `gc 2 @0.005s 11%: ... 4->4->1 MB, 4 MB goal ...`
(heap before → after marking → live, and the target). The best tuning is still to allocate less. Use
`sync.Pool` for short-lived buffers that hot paths reuse, and only when a profile shows those
allocations matter. Since Go 1.25, `GOMAXPROCS` respects the container's CPU limit on its own.

**Profile-guided optimisation (PGO).** Take a CPU profile from production, save it as `default.pgo` in
the `main` package's folder, and commit it. `go build` uses it automatically (`-pgo=auto`) to inline and
devirtualise the hot paths more aggressively. The Go team measured gains of around 2–14%. Check that it
was used with `go version -m ./binary`, which shows `build -pgo=…/default.pgo`. Refresh the profile now
and then. A stale or unrepresentative profile helps little but rarely hurts.

## 4. Static analysis, linting and vulnerability scanning

The compiler rejects only code that breaks the language's rules. A whole class of bugs compiles
cleanly: an ignored error, a copied mutex, a `Printf` with one argument too many. These tools find
them before a reviewer or a user does, and they're cheap enough to run before every commit.

Static analysis reads code without running it. Use these tools, in order of strictness:

| Tool | Finds | Run |
|------|-------|-----|
| `go vet` | wrong Printf verbs, copied locks, unreachable code, bad struct tags… (`go test` runs a subset) | `go vet ./...` |
| `staticcheck` | bugs (SA), simplifications (S), style (ST), quick fixes (QF) | `staticcheck ./...` |
| `golangci-lint` | runs vet, staticcheck, errcheck, ineffassign, unused and 100+ optional linters with one config | `golangci-lint run` |
| `go fix` | rewrites code to modern idioms ("modernizers", rebuilt in Go 1.26) | `go fix -diff ./...`, then `go fix ./...` |
| `govulncheck` | known vulnerabilities your code actually reaches | `govulncheck ./...` |

One flawed file, three tools, three different catches:

```go
// fragment
func load(path string) string {
	data, _ := os.ReadFile(path)
	text := string(data)
	strings.TrimSpace(text) // result thrown away
	return text
}

func main() {
	os.WriteFile("out.txt", []byte(load("in.txt")), 0o644) // error ignored
	fmt.Printf("%d names\n", len(names), "extra")           // one verb, two args
}
```

```
$ go vet ./lint
lint/main.go:22:2: fmt.Printf call needs 1 arg but has 2 args
$ staticcheck ./lint
lint/main.go:12:2: TrimSpace doesn't have side effects and its return value is ignored (SA4017)
$ golangci-lint run ./lint
lint/main.go:21:14: Error return value of `os.WriteFile` is not checked (errcheck)
```

Note that nothing flagged `data, _ := os.ReadFile(path)`. An explicit `_` counts as a decision, so
review those by hand. `go fix -diff` proposed turning `for i := 0; i < len(names); i++` into
`for i := range names`.

A golangci-lint v2 config at the module root (`.golangci.yml`). Many examples online are still in the
v1 format, which golangci-lint v2 refuses with
`can't load config: unsupported version of the configuration: ""`; the `version: "2"` line is what it
looks for:

```yaml
version: "2"
linters:
  default: standard # errcheck, govet, ineffassign, staticcheck, unused
  enable: [bodyclose, gocritic, misspell, revive]
formatters:
  enable: [gofmt, goimports]
```

**govulncheck** checks your module against the Go vulnerability database. A scanner that reads only
versions flags every vulnerable module your `go.mod` lists; govulncheck reports only the
vulnerabilities your call graph reaches, so the list is short and actionable:

```
$ govulncheck ./...
Vulnerability #1: GO-2022-1059
    Denial of service via crafted Accept-Language header in
    golang.org/x/text/language
  Module: golang.org/x/text
    Found in: golang.org/x/text@v0.3.7
    Fixed in: golang.org/x/text@v0.3.8
    Example traces found:
      #1: main.go:10:46: vulndemo.main calls language.ParseAcceptLanguage

Your code is affected by 1 vulnerability from 1 module.
```

The fix is `go get golang.org/x/text@latest`, then `go mod tidy`. Vulnerabilities in the standard library
are fixed by upgrading Go itself. In CI, run `gofmt -l`, `go vet`, `golangci-lint run`, `go test -race`
and `govulncheck` on every push (unit 16), and fail the build on any finding.

## Key points

- Measure before and after every change. Use `for b.Loop()`, `-benchmem`, `-count 6` and benchstat; trust `p` values, not a single run.
- Contiguous data is fast: prefer slices of values, walk memory in order, and keep structs small where you hold millions.
- Two goroutines writing neighbouring variables share a cache line, so pad them apart.
- pprof: `-top -cum` and `-peek` for the CPU profile, `alloc_space` for allocation churn, block and mutex profiles for waiting.
- Use traces (and the flight recorder) for latency questions that averages hide.
- `-gcflags=-m` explains heap escapes. Returning pointers, `any` and closures are the usual causes.
- GOGC trades memory for CPU, and GOMEMLIMIT caps the heap. Allocating less beats tuning either.
- Commit `default.pgo` for a few percent for free. Run vet, staticcheck, golangci-lint and govulncheck in CI.

## If you get stuck

| What you see | What it usually means | Where to look |
|--------------|-----------------------|---------------|
| `go test -bench …` prints `PASS` and `ok` but no `Benchmark` lines | The `-bench` pattern matched no name, or the function isn't `BenchmarkXxx(b *testing.B)` in a `_test.go` file. `-bench .` runs them all. | Section 2 |
| `--- FAIL` and no benchmark lines | A test failed, so the benchmarks never ran. Fix the test first: a fast wrong answer is worthless. | Section 2, Benchmark rules |
| A fraction of a nanosecond per op, for code that does real work | The compiler removed the work, usually in an old `for range b.N` loop that ignores the result. Use `for b.Loop()`. | Section 2 |
| benchstat shows `~` with a wide `±`, or the footnote `need >= 6 samples for confidence interval at level 0.95` | Too few runs, or a busy machine. Rerun both versions with `-count 6` or more, with heavy programs closed. | Section 2, One run proves nothing |
| `cannot use -cpuprofile flag with multiple packages` | Profiles are written per test binary. Name one package instead of `./...`. | Section 3, Don't guess, profile |
| The top of the CPU profile is `runtime.mallocgc`, `runtime.gcBgMarkWorker` and other runtime functions | Your code allocates heavily, and the time goes to allocating and collecting. Take a heap profile, use `-sample_index=alloc_space`, and `-peek` your function. | Section 3, the profile table |
| `report passes lock by value: … contains sync.Mutex` from `go vet` | A struct holding a mutex is being copied, and each copy gets its own lock. Pass a pointer instead. | Section 4 |
| `can't load config: unsupported version of the configuration: ""` from golangci-lint | The config is in the v1 format. Start it with `version: "2"`, as in the example. | Section 4 |

Still stuck? Reread the section the table points to, then the matching reading above: the Diagnostics
page covers every profiling tool, and the GC guide explains GOGC and GOMEMLIMIT with graphs. In the VS
Code panel, `/hint` followed by the task name gives you one hint at a time, never the answer.

## Check yourself

1. Why is summing a 2-D array column by column slower than row by row, although the arithmetic is identical?
2. What two problems does `for b.Loop()` fix compared with `for range b.N`?
3. A CPU profile shows `runtime.mallocgc` high in `flat`. What do you look at next, and with which profile?
4. `-gcflags=-m` prints `moved to heap: buf` for a local `buf`. Name two code changes that commonly cause that.
5. A service in a 1 GiB container gets killed for running out of memory during traffic spikes. Which GC setting helps, and what value would you start with?
6. govulncheck reports a vulnerability "in modules you require" but not "Symbol Results". Must you fix it today?

<details><summary>Answers</summary>

1. Memory arrives in 64-byte cache lines. Row order uses every byte of each line. Column order jumps 16 KiB each step, so nearly every read misses the cache and waits for RAM. (Section 1, Memory is slow and caches are fast.)
2. Setup before the loop is no longer timed, so you don't need `b.ResetTimer`. The loop body's arguments and results are kept alive, so the compiler can't optimise the work away. The function also runs once per `-count`, not once per round of b.N. (Section 2.)
3. Find who allocates: the heap profile with `-sample_index=alloc_space` (`-top -cum`, or `-peek` your function). Then reduce or reuse those allocations. (Section 3, the profile table.)
4. Returning `&buf` (or storing it in a struct or global that outlives the call), passing it as `any`, capturing it in a goroutine's closure, or sizing it with a non-constant length. (Section 3, Escape analysis.)
5. `GOMEMLIMIT`, at about 90% of the limit (`GOMEMLIMIT=900MiB`), so the GC works harder before the kernel kills the process. Also find what allocates during spikes. (Section 3, The garbage collector.)
6. Not urgently: your code doesn't reach the vulnerable function. Upgrade soon anyway, because a later change could start calling it. Fix the "Symbol Results" ones first. (Section 4, govulncheck.)

</details>
