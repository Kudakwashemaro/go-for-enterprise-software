# Unit 8 · Concurrency II: practice

> Notes: [NOTES.md](NOTES.md) · Setup: from the workbook root, `go get golang.org/x/sync golang.org/x/time` once

Every task in this unit is concurrent, so every "Done when" includes `go test -race` on the task folder.
Run the race detector with enough goroutines (at least 50) that a race would actually happen.

A passing run tells you little here. Racy code usually prints the right answer, and a deadlock may need
one particular timing to appear. So run each task's tests with `-race -count=5`, and add `-timeout 30s`
so a hang fails quickly with a goroutine list instead of sitting there for the default ten minutes. Do
the drills in order before Exercise 7 and Project 2, because each drill practises one tool the project
combines. A score under 7 comes with a short "Fix next" list: fix those points, save, and the task is
marked again.

## 1. Predict → `answers.md`

Each item turns on one guarantee from the notes: what a mutex, `Once`, an atomic or `errgroup`
promises. A wrong guess here costs nothing; in a real program the same misunderstanding is a bug that
shows up only under load. Write `08-concurrency-2/answers.md`: your prediction first, then what happened.

- **P1.**
  ```go
  var mu sync.Mutex
  total := 0
  var wg sync.WaitGroup
  for i := range 100 {
  	wg.Go(func() { mu.Lock(); total += i; mu.Unlock() })
  }
  wg.Wait()
  fmt.Println(total)
  ```
- **P2.** `var once sync.Once; for range 3 { once.Do(func() { fmt.Print("x") }) }; fmt.Println()`
- **P3.** `var mu sync.Mutex; mu.Lock(); mu.Lock(); fmt.Println("done")`, alone in `main`.
- **P4.** `var a atomic.Int64; a.Add(5); fmt.Println(a.CompareAndSwap(5, 7), a.CompareAndSwap(5, 9), a.Load())`
- **P5.** `g := new(errgroup.Group); g.Go(func() error { return errors.New("a") }); g.Go(func() error { return nil }); fmt.Println(g.Wait())`
- **P6.** `type Counter struct { mu sync.Mutex; n int }` has `func (c Counter) Get() int { c.mu.Lock(); defer c.mu.Unlock(); return c.n }`. Does it compile? What does `go vet` say, and why does it matter?
- **P7.** A goroutine writes `x = 42` and then closes `done`. `main` does `<-done` and prints `x`. Is it guaranteed to print 42? Name the rule.

## 2. Break it → `_break/<name>/main.go`

Every one of these compiles. The mistakes show up only at run time or under `go vet`, which is why it
pays to have seen each message once, when you know exactly what caused it. Paste the exact message for
each into `answers.md`.

| Name | Make this happen |
|------|------------------|
| `copy-lock` | Pass a struct holding a `sync.Mutex` to a function by value. Paste `go vet`'s message |
| `add-in-goroutine` | Call `wg.Add(1)` inside the goroutine. Paste `go vet`'s message |
| `negative-waitgroup` | Call `wg.Done()` with nothing added (run time) |
| `unlock-unlocked` | Unlock a mutex nobody locked (run time) |
| `map-writes` | 8 goroutines each writing 100,000 keys into one map. Run it plainly and paste the fatal error. Then run it with `-race` on a small version and paste the `WARNING: DATA RACE` header and the two lines in your file |
| `lock-order` | Two goroutines, two mutexes, locked in opposite orders with a short sleep between. Paste the fatal error and the bracketed state of each goroutine |

## 3. Build (marked)

### d1-rate-limit: limit concurrency and rate

Folder: `08-concurrency-2/d1-rate-limit/`

Process 12 jobs with at most 3 running at once and at most 4 starts per second. Each job sleeps
600 ms. Print each start relative to the program start:

```
t=0.00s job 1 start
t=0.25s job 2 start
t=0.50s job 3 start
t=0.75s job 4 start
...
```

**Done when:**
- [ ] One mechanism limits concurrency (workers, a semaphore, or `errgroup.SetLimit`) and another limits the rate (`time.Ticker` or `rate.Limiter`). Any ticker is stopped.
- [ ] The job count, limits and interval are parameters of a function `main` calls.
- [ ] A test runs inside `synctest.Test` (package `testing/synctest`). It checks that starts are exactly one interval apart and that never more than 3 jobs run at once (an `atomic.Int64` gauge with a recorded peak).
- [ ] `go test -race` is clean.

**Explain** (comment at the top of main.go): Which part limits concurrency and which limits the rate? Could one channel do both jobs?

**If you get stuck:** section 1 of the notes covers both limits (the worker pool, and Rate limiting),
and section 4 shows the semaphore. Build each limit on its own first and check it, then combine them in
one loop. For the test, section 1's Testing time-based code shows the shape. Create the ticker inside the
`synctest.Test` function, because a ticker made outside the bubble doesn't follow its fake clock.

### d2-hit-counter: a counter safe for concurrent use

Folder: `08-concurrency-2/d2-hit-counter/`

A `Counter` that many goroutines share, counting hits per page:

```go
func (c *Counter) Inc(page string)
func (c *Counter) Get(page string) int64
func (c *Counter) Top(n int) []Entry      // highest count first; ties by page name
func (c *Counter) Snapshot() map[string]int64
func (c *Counter) Total() int64
```

```
$ go run ./08-concurrency-2/d2-hit-counter
/        5000
/about   3000
/blog    2000
total 10000
```

`main` starts 100 goroutines that make 10,000 `Inc` calls between them, then prints `Top(3)` and the total.

**Done when:**
- [ ] A `sync.RWMutex` guards the map, `Get`/`Top`/`Snapshot` take the read lock, and the struct is used only through a pointer. The zero `Counter` works (the map is made on first `Inc`).
- [ ] `Total` uses an `atomic.Int64` and does not take the lock.
- [ ] `Snapshot` returns a copy. A test changes the copy and shows that the counter is unchanged.
- [ ] A test with 50 goroutines × 1000 `Inc` calls over 5 pages checks every count exactly. `go test -race` is clean, and `go vet` is clean.

**Explain:** Why must `Snapshot` return a copy and not the map itself, even though the caller only reads it?

**If you get stuck:** the read-mostly `Cache` in section 2 of the notes has the shape: an `RWMutex`
above the map it guards, and an atomic beside it. Making the map on first use is a write, so it belongs
under the write lock in `Inc`; two goroutines checking for `nil` without it would race. In `Top`, copy
what you need under the read lock and sort after unlocking, so writers don't wait for the sort.

### d3-race-hunt: fix a racy server (MH-29)

Folder: `08-concurrency-2/d3-race-hunt/`

Start from this server, which is the race-detector homework of Go Class 29 in miniature. It works
when you try it by hand, but it has data races:

```go
package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
)

var stock = map[string]int{"apple": 10, "pear": 5}
var requests int

func getStock(w http.ResponseWriter, r *http.Request) {
	requests++
	item := r.PathValue("item")
	fmt.Fprintln(w, item, stock[item])
}

func addStock(w http.ResponseWriter, r *http.Request) {
	requests++
	n, err := strconv.Atoi(r.FormValue("n"))
	if err != nil {
		http.Error(w, "bad n", http.StatusBadRequest)
		return
	}
	stock[r.PathValue("item")] += n
}

func main() {
	http.HandleFunc("GET /stock/{item}", getStock)
	http.HandleFunc("POST /stock/{item}", addStock)
	log.Fatal(http.ListenAndServe("localhost:8080", nil))
}
```

1. Copy it into `main.go`. Write `main_test.go`, which calls the handlers directly with
   `httptest.NewRequest` and `httptest.NewRecorder` from 100 goroutines (50 GETs, 50 POSTs of `n=1`).
   Run `go test -race` and paste the race report's header and its `file:line`s into a comment at the
   bottom of the test file.
2. Fix it. Replace the globals with an `inventory` struct holding the map and a mutex, plus an
   `atomic.Int64` for `requests`. Turn the handlers into methods, and register them on a
   `http.NewServeMux()` in a `newServer()` function.

**Done when:**
- [ ] No package-level mutable state is left.
- [ ] The test proves the final count. After 50 POSTs of `n=1`, apple is 60. The test is race-free under `go test -race -count=5`.
- [ ] Reads take only what they need under the lock. Nothing writes to the `ResponseWriter` while holding the lock.
- [ ] `gofmt`, `go vet` and `staticcheck` are clean.

**Explain:** Each HTTP request runs in its own goroutine. Why did the original server "work" when you tried it with `curl` by hand?

**If you get stuck:** write the test before you change any code, so you see the race first. Section 3 of
the notes shows how to read the report: find the lines in your own files. One trap in the test:
`r.PathValue` is filled in only when a `ServeMux` routes the request, so a handler you call directly
sees an empty item. Set it with `req.SetPathValue`, or, once step 2 gives you `newServer()`, send the
request through its mux. For the fix, the mutex habits in section 2 apply.

### d4-bank-transfer: lock ordering under load

Folder: `08-concurrency-2/d4-bank-transfer/` (package `bank` in `bank/`, the demo in `main.go`)

In unit 5, ex8-bank asked for a `Transfer` that is safe for concurrent use. Here you prove
it. Copy your `bank` package from `05-errors-packages-modules/ex8-bank/bank` (or write it now). Make
sure `Transfer(from, to *Account, amount int64) error` holds both accounts' locks while it moves the
money, then write the tests that would catch the bugs.

**Done when:**
- [ ] Each `Account` has its own `sync.Mutex`, and `Transfer` locks in a global order (a unique ID per account from an `atomic.Int64`, lower ID first).
- [ ] `Withdraw` and `Transfer` share a `withdrawLocked` helper, because the mutex isn't reentrant.
- [ ] A stress test runs 1000 goroutines transferring 1 cent each way between the same two accounts, plus 3-way transfers among 3 accounts. The total balance never changes, and the test passes under `go test -race -timeout 30s`.
- [ ] A failed transfer (insufficient funds) changes neither balance, and a transfer to the same account returns `ErrSameAccount`. Both are tested with `errors.Is`.
- [ ] A second version of `Transfer` in the test file (`transferNaive`, which locks `from` then `to`) is shown to deadlock. Run it under a `context` with a 1-second timeout in a goroutine and assert that it timed out. Leave that test behind `testing.Short()` so `go test -short` skips it.

**Explain:** Why does locking the lower ID first make a deadlock impossible, while "lock `from`, then `to`" deadlocks?

**If you get stuck:** section 2 of the notes explains the `…Locked` helper, and section 3 shows the
lock-order deadlock this task guards against. Check for the same account before you lock anything:
`from` and `to` would then be one mutex, and locking it twice deadlocks. The naive version deadlocks only
when two opposite transfers overlap, so it needs many goroutines in both directions; with only a few it
may finish by luck.

### d5-errgroup: fetch sizes, fail fast

Folder: `08-concurrency-2/d5-errgroup/`

```go
// Sizes fetches every URL concurrently, at most limit at a time, and returns
// the body sizes in the same order as urls. The first failure cancels the rest.
func Sizes(ctx context.Context, client *http.Client, urls []string, limit int) ([]int64, error)
```

`main` takes URLs as arguments and prints `size url` lines, or the error.

**Done when:**
- [ ] Uses `errgroup.WithContext` and `SetLimit`. Each request is built with `http.NewRequestWithContext(ctx, …)`, so cancellation reaches the network call.
- [ ] Results are written by index into a slice sized before starting, with no mutex. A non-2xx status is an error that names the URL.
- [ ] Tests use one `httptest.Server`. One test: all OK, with sizes in input order. One test: a 500 on one URL gives an error that mentions it, and slow handlers see their request's context cancelled (count them with an `atomic.Int64`). One test: the server tracks in-flight requests and the peak never exceeds `limit`.
- [ ] `go test -race` is clean, and no goroutines are left over (`runtime.NumGoroutine` before and after, allowing for the test server's own goroutines once it's closed).

**Explain:** `g.Wait()` returns only one error even if three tasks failed. Why is that usually what you want, and how would you collect all of them if you needed to?

**If you get stuck:** section 4 of the notes runs the same shape with a fake `fetch`. The usual trap is
the wrong context: the tasks must use the `ctx` that `errgroup.WithContext` returns, not the one `Sizes`
received, or the first failure cancels nothing. Close every response body, and in the test's slow
handler watch `r.Context().Done()` to see the cancel arrive.

### ex7-workers: Worker Pool

Folder: `08-concurrency-2/ex7-workers/`

Count the primes below N with a pool of W workers:
- jobs of a fixed size, sent by one feeder that closes `jobs`
- workers send `{job, worker ID, count}` results
- a goroutine closes `results` after `wg.Wait()`
- one line per job in range order, then the total, checked against a single-goroutine count
- flags `-n`, `-workers`, `-job` and `-v`

**Done when:**
- [ ] The concurrency lives in `runPool` in `pool.go`. `main.go` only parses flags and prints.
- [ ] With `-n 200000 -job 20000` the total is 17984 and `match: true`. Every line except the timing line is identical across runs.
- [ ] `pool_test.go` checks `runPool` against `countPrimes` for several `(n, workers, size)` cases: a size that doesn't divide n, more workers than jobs, and n = 0.
- [ ] `go test -race` and `go run -race . -n 200000 -job 20000` are both clean.

**Explain:** The pool wasn't 4× faster on 4 cores. Give two reasons from your own timings.

**If you get stuck:** the worker pool at the start of section 1 of the notes, with its four rules, is the
whole design: `runPool` is that program with primes instead of hashes. Write `countPrimes` first and test
it on its own, because it's the reference the pool is checked against. Results arrive in any order, so
key them by job before printing.

### p2-crawler-pipeline: Concurrent Crawler and Log Pipeline (GO7 Project 2)

Folder: `08-concurrency-2/p2-crawler-pipeline/`, with packages `crawl/` and `logpipe/`, and commands
`cmd/crawl/` and `cmd/logstats/`. Import paths start with `practice/08-concurrency-2/p2-crawler-pipeline/`.

Two programs that every backend team ends up writing: one walks a site concurrently without visiting
anything twice, and the other turns a big access log into a report using a pipeline of stages. Do the
stages in order. Each one is marked separately: save a file in the stage's package to be offered
marking.

#### Stage 1: the crawler

```go
type Fetcher interface {
	Fetch(ctx context.Context, url string) (status int, links []string, err error)
}

type Config struct {
	MaxDepth    int // 0 = only the start page
	MaxParallel int // fetches in flight at once
}

type Page struct {
	URL    string
	Depth  int
	Status int
	Err    error
}

func Crawl(ctx context.Context, start string, cfg Config, f Fetcher) ([]Page, error)
```

`Crawl` visits pages breadth-first up to `MaxDepth`, follows only links on the start URL's host, and
fetches each URL at most once. It returns the pages sorted by URL. An HTTP-level failure (a 404) is a
`Page` with that status; a fetch error is a `Page` with `Err`. Only a cancelled `ctx` makes `Crawl`
itself return an error.

Test site (serve it from an `httptest.Server` in `cmd/crawl`'s test, or as a fake `Fetcher`):

| Path | Links on the page |
|------|-------------------|
| `/` | `/a`, `/b` |
| `/a` | `/b`, `/c`, `https://elsewhere.example/` |
| `/b` | `/` |
| `/c` | (returns 404) |

```
$ go run ./08-concurrency-2/p2-crawler-pipeline/cmd/crawl -depth 2 -parallel 4 http://127.0.0.1:PORT/
200 /   depth 0
200 /a  depth 1
200 /b  depth 1
404 /c  depth 2
pages: 4, errors: 1
```

**Done when:**
- [ ] A fake `Fetcher` that counts calls per URL shows each URL fetched exactly once, even with a cycle (`/b` → `/`) and `MaxParallel` 8.
- [ ] The concurrency limit holds. The fake tracks in-flight calls with an atomic gauge, and a test asserts `peak <= MaxParallel`.
- [ ] Cancelling `ctx` mid-crawl returns `context.Canceled` promptly and leaves no goroutines behind (`runtime.NumGoroutine` check).
- [ ] An `HTTPFetcher` (with `*http.Client` inside) extracts `href="…"` links with a regexp and resolves them with `url.Parse` and `ResolveReference`. It's tested with `httptest.Server`.
- [ ] `go test -race ./08-concurrency-2/p2-crawler-pipeline/crawl/...` is clean.

**If you get stuck:** a crawler is harder than Exercise 7 because its jobs create more jobs, so there's
no single moment when a feeder knows it can close `jobs`. Breadth-first order offers a way round that:
fetch every URL at one depth with a limit (`errgroup`'s `SetLimit` or a semaphore, section 4 of the
notes), wait for that level, then build the next level from the links found. Keep the visited set where
only one goroutine touches it, and it needs no lock.

#### Stage 2: the log pipeline

Input lines look like `2026-12-01T10:00:00Z GET /api/users 200 120ms`. Build a pipeline of stages
connected by channels:

**read** (one goroutine, `bufio.Scanner`) → **parse** (W workers) → **aggregate** (one goroutine that owns the maps: no lock) → report.

Use `errgroup.WithContext` to run the stages. A malformed line is counted, not fatal.

Sample `access.log`:
```
2026-12-01T10:00:00Z GET /api/users 200 120ms
2026-12-01T10:00:01Z GET /api/users 200 80ms
2026-12-01T10:00:01Z POST /api/orders 201 300ms
2026-12-01T10:00:02Z GET /api/users 500 950ms
2026-12-01T10:00:02Z GET /health 200 2ms
this line is not a log entry
2026-12-01T10:00:03Z POST /api/orders 503 1200ms
2026-12-01T10:00:03Z GET /api/users 200 100ms
2026-12-01T10:00:04Z POST /api/orders 201 250ms
2026-12-01T10:00:04Z GET /health 200 3ms
```

```
$ go run ./08-concurrency-2/p2-crawler-pipeline/cmd/logstats -workers 4 access.log
path         reqs errs    p50    p95
/api/orders     3    1  300ms   1.2s
/api/users      4    1  100ms  950ms
/health         2    0    2ms    3ms
malformed lines: 1
```

`errs` counts statuses of 500 or more. Percentiles use the nearest rank: sort the latencies, take
element `ceil(q × n) − 1`. Durations print with `time.Duration`'s `String`. Header format:
`"%-12s %4s %4s %6s %6s\n"`.

**Done when:**
- [ ] `parseLine` has a table-driven test with good lines, each kind of bad line, and a status of exactly 500.
- [ ] A test generates a 50,000-line log in memory (`strings.Builder`, fixed seed) and checks that the pipeline's report equals a simple single-goroutine version, for 1, 4 and 16 workers.
- [ ] Cancelling the context halfway through a big input stops every stage: `Run` returns `context.Canceled` and no goroutines are left.
- [ ] Only the aggregate stage touches the result maps, and there are no mutexes in the pipeline. `go test -race` is clean.

**If you get stuck:** this is the pipeline from [unit 7's section on channels in detail](../07-concurrency-1/NOTES.md#5-channels-in-detail-and-concurrency-patterns),
run by an `errgroup` (section 4 here). Every channel still has one closer: the parse workers share one
output channel, so it closes after all of them have returned, never from inside a worker. Write the
single-goroutine version first; it's the reference your pipeline test compares against, and it makes
the percentile rule concrete before concurrency gets involved.

#### Stage 3: hardening

**Done when:**
- [ ] The crawler respects a per-host rate (`-rate 5` = 5 requests per second per host), with a `rate.Limiter` per host kept in a map guarded by a mutex. A `synctest` test checks the spacing.
- [ ] Both commands stop cleanly on Ctrl-C: `signal.NotifyContext(ctx, os.Interrupt)`, partial results printed, exit status 130.
- [ ] `logpipe` has `BenchmarkRun` with sub-benchmarks for 1, 2, 4, 8 and 16 workers, using `b.Loop()`. `RESULTS.md` in the project folder shows your numbers and says where adding workers stopped helping, and why.
- [ ] `go vet`, `staticcheck` and `go test -race ./08-concurrency-2/p2-crawler-pipeline/...` are all clean.

**Explain** (in `RESULTS.md`): The parse stage scales with workers, but the read and aggregate stages are single goroutines. Which one limits your pipeline, and how did you tell?

**If you get stuck:** the per-host limiter map is the mutex-guarded map from section 2 of the notes:
find or create the limiter under the lock, then call `Wait` after unlocking, because `Wait` can block for
a long time. Exit status 130 is the shell's convention for a program stopped by Ctrl-C (128 plus
signal 2). Once `signal.NotifyContext` has taken over the signal, Go no longer exits for you, so `main`
has to print what it has and call `os.Exit(130)` itself. For the benchmark, one `b.Run` per worker count
gives the sub-benchmarks, and unit 10 covers reading the numbers.
