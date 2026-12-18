# Unit 7 · Concurrency I: practice

> Notes: [NOTES.md](NOTES.md)

Run the notes' programs with the race detector as you try them (`go run -race ./playground/<name>`). **Every test in this
unit runs with `-race`**: `go test -race ./07-concurrency-1/...`. Tests are required for every task.

In this unit a passing run proves little. Code with a race or a leak can print the right answer many
times in a row, so a green test counts only when it ran with `-race`, with enough goroutines to make the
bug happen. Before you save a task for marking, run its tests a few times (`-count=5`), and add
`-timeout 30s` so a deadlocked test fails in seconds with a goroutine list instead of hanging. Work
through the page in order: Predict and Break it show you every channel failure on purpose, which makes
them quick to recognise in your own code. A score under 7 comes with a short "Fix next" list: fix those
points, save, and the task is marked again.

## 1. Predict → `answers.md`

Each item turns on one rule from the notes (a closed channel, a nil channel, a full buffer, a cancelled
parent), and guessing first shows you which rules you only half know. Write
`07-concurrency-1/answers.md`: your prediction first, then what happened.

- **P1.** `ch := make(chan int); close(ch); v, ok := <-ch; fmt.Println(v, ok)`
- **P2.**
  ```go
  ch := make(chan int, 3)
  ch <- 1
  ch <- 2
  close(ch)
  for v := range ch {
  	fmt.Print(v)
  }
  fmt.Println(len(ch), cap(ch))
  ```
- **P3.** `var ch chan int; select { case v := <-ch: fmt.Println(v); default: fmt.Println("none") }`
- **P4.** In `main`, with no other goroutine: `ch := make(chan int); ch <- 1; fmt.Println(<-ch)`. What happens, and what does the runtime print about goroutine 1?
- **P5.** `gen(nums ...int) <-chan int` sends its arguments and closes the channel. `square(in <-chan int) <-chan int` sends the square of each value it receives, and closes when `in` is closed. What does `for v := range square(square(gen(1, 2, 3))) { fmt.Print(v, " ") }` print?
- **P6.**
  ```go
  parent, cancel := context.WithCancel(context.Background())
  child, cancelChild := context.WithTimeout(parent, time.Hour)
  defer cancelChild()
  cancel()
  fmt.Println(child.Err())
  ```
- **P7.** In `main`, with no other goroutines: `ch := make(chan int, 2)`, then `ch <- 1`, `ch <- 2`, `ch <- 3` and `fmt.Println(<-ch)`. What happens, and why? *Hint:* count the free places in the buffer.
- **P8.** A `for` loop holds a `select` with two cases, `case v := <-ch: fmt.Println(v)` and `case <-quit: return`. Once `ch` is closed, the loop uses a whole CPU core. Why, and what are two fixes? *Hint:* what does a receive from a closed channel do?
- **P9.** Limit a receive from `results` to 2 seconds using a context instead of `time.After`. *Hint:* `context.WithTimeout` and its `Done` channel.

## 2. Break it → `_break/<name>/main.go`

You'll meet each of these by accident in the Build tasks; causing them on purpose first, when you know
the cause, means you'll recognise them in seconds then. Paste each exact message into `answers.md` under
"Break it".

| Name | Make this happen |
|------|------------------|
| `deadlock` | P4 above. Paste the fatal error and the goroutine state line |
| `send-on-closed` | Send on a closed channel (run time) |
| `close-nil` | Close a `var ch chan int` (run time) |
| `receive-only-send` | Send on a `<-chan int` parameter (compile time) |
| `go-not-call` | `go f` without the parentheses (compile time) |
| `wg-by-value` | Pass a `sync.WaitGroup` by value to a worker. Paste the two `go vet` lines, then what happens when you run it |
| `lost-cancel` | `ctx, _ := context.WithTimeout(...)`. Paste the `go vet` message |

## 3. Build (marked)

### d1-fetch-all: bounded parallel work

Folder: `07-concurrency-1/d1-fetch-all/`

Simulate fetching URLs. `fetch(ctx context.Context, url string) (Result, error)` sleeps
`50 + len(url)*7 % 250` milliseconds, so the times repeat from run to run. It fails for URLs that contain
`bad`, and it returns early if `ctx` is cancelled.

`fetchAll(ctx, urls []string, limit int) []Result` runs them concurrently, with at most `limit` running at once.

```
$ go run ./07-concurrency-1/d1-fetch-all
https://a.example     ok   169ms
https://bad.example   error: fetch https://bad.example: simulated failure
https://c.example     ok   169ms
...
8 urls, limit 3: took 0.52s (sum of all fetches 1.38s)
```

Your totals depend on your URL list. The point is that "took" is far below the sum.

**Done when:**
- [ ] Results come back in input order, written by index into a slice made in advance.
- [ ] A buffered channel used as a semaphore keeps at most `limit` fetches running. A test checks the highest count seen, using `atomic.Int64` or a mutex-guarded counter.
- [ ] Errors stay with their URL, and one failure doesn't stop the others.
- [ ] A test with a context cancelled up front returns quickly, and every result carries `context.Canceled`.
- [ ] `go test -race` is clean.

**Explain** (comment at the top of main.go): Why is it safe for several goroutines to write `results[i]` without a mutex?

**If you get stuck:** the semaphore pattern is in section 5 of the notes, and writing into slots of a
slice made in advance is in section 2 (Waiting). Take a semaphore slot before the fetch starts and give
it back with `defer`, so an early return can't keep it. The counter that tracks how many fetches are
running is itself shared by every goroutine, so a plain `int` there is a race of its own.

### d2-pipeline: cancellable stages

Folder: `07-concurrency-1/d2-pipeline/`

Build `gen(ctx) <-chan int` (1, 2, 3, … forever), `square(ctx, in) <-chan int`,
`filter(ctx, in, keep func(int) bool) <-chan int` and `take(ctx, in, n int) []int`. Print the first 5 even
squares, cancel, and show that no goroutines are left behind.

```
$ go run ./07-concurrency-1/d2-pipeline
[4 16 36 64 100]
goroutines: before 1, after 1
```

**Done when:**
- [ ] Each stage owns its output channel and does `defer close(out)`.
- [ ] Every send is inside a `select` that also waits on `ctx.Done()`.
- [ ] After cancelling, the goroutine count returns to where it started. A test checks this, allowing a short wait (poll `runtime.NumGoroutine` for up to 100 ms, no single fixed sleep).
- [ ] `go test -race` is clean.

**Explain:** What would leak if a stage sent on `out` without a `select` on `ctx.Done()`?

**If you get stuck:** section 5 of the notes (Pipeline) shows `square` in full, and every other stage
has the same shape: make `out`, start a goroutine that does `defer close(out)`, and put each send in a
`select`. `gen` is a generator with no input and no end, so only the context can stop it. In the leak
test, the stages exit a moment after `cancel()` returns, not at that instant, which is why "Done when"
asks you to poll the count instead of reading it once.

### d3-first-response: the fastest of several replicas

Folder: `07-concurrency-1/d3-first-response/`

```go
func firstResponse(ctx context.Context, timeout time.Duration,
	replicas ...func(context.Context) (string, error)) (string, error)
```

Start every replica, return the first success, and cancel the rest. If all fail, return their errors
joined (`errors.Join`). If the timeout passes first, return an error for which
`errors.Is(err, context.DeadlineExceeded)` is true.

**Done when:**
- [ ] Tests cover all three outcomes: the fastest replica wins; all failing gives every error in the joined error; the timeout case gives `context.DeadlineExceeded`.
- [ ] The losing replicas see their context cancelled, and a test counts them.
- [ ] The results channel is buffered to `len(replicas)`, so no goroutine leaks.
- [ ] `go test -race` is clean.

**Explain:** Why does the results channel need a buffer of `len(replicas)`?

**If you get stuck:** section 5 of the notes (First response wins) gives the shape, and section 4 shows
`context.WithTimeout`. Derive one context for all the replicas, so a single `cancel` reaches every loser,
and count the results as they arrive so you know when every replica has failed. In the test that counts
cancelled losers, remember they may still be running when `firstResponse` returns: wait for them before
you check the count.

### d4-watchdog: a for-select loop tested in fake time

Folder: `07-concurrency-1/d4-watchdog/` (package `watchdog`)

`Watch(ctx context.Context, beats <-chan struct{}, timeout time.Duration) <-chan time.Time` starts a
goroutine that sends an alert, the time it fired, when `timeout` passes with no beat. It sends one alert per
silence: the next can come only after another beat and another full timeout. The alerts channel closes
when `beats` is closed or `ctx` ends.

**Done when:**
- [ ] It's one for-select loop with a `time.Timer` that is `Reset` on every beat and stopped on exit.
- [ ] The tests run inside `synctest.Test` (unit 6). With a 3 s timeout, beats at 0 s, 1 s and 2 s followed by silence until `beats` closes at 8 s give exactly one alert, at 5 s. A steady beat every second gives none.
- [ ] Sending an alert also selects on `ctx.Done()`, so a reader that stops reading can't block the watchdog after cancel. A test checks this.
- [ ] `go test -race` is clean, and every test reports `(0.00s)`.

**Explain:** Why does sending an alert need its own `select` with `ctx.Done()`, inside the outer `select`?

**If you get stuck:** the for-select loop is at the end of section 3 of the notes, and `synctest` is in
unit 6, section 3. A `time.Timer` fires once and then stays quiet until you `Reset` it, which is the
behaviour "one alert per silence" needs. Create the channels, contexts and timers a test uses inside the
`synctest.Test` function, because one made outside the bubble doesn't follow its fake clock.

### lab6-search: Goroutines, Channels and Context (GO7 Lab 6)

Folder: `07-concurrency-1/lab6-search/`

A concurrent text search. A substring search over a directory tree, with a pipeline inside.

```
$ go run ./07-concurrency-1/lab6-search -w 4 'wg.Go' "$(go env GOROOT)/src/sync"
example_test.go:30: wg.Go(func() {
waitgroup.go:22: //	wg.Go(task1)
waitgroup.go:23: //	wg.Go(task2)
waitgroup_test.go:109: wg.Go(func() {
waitgroup_test.go:137: wg.Go(func() {
5 matches in 3 files (36 files searched)
```

That run searched Go 1.27.1's own `sync` package; another Go version finds slightly different lines.

Flags: `-w N` workers (default 4), `-max N` stop after N matches (0 = no limit), `-timeout D` (default 0 =
none). Paths print relative to the directory you give. Lines are trimmed of leading and trailing space.
Folders whose names start with `.` or `_` are skipped, as the go tool does.

Structure (the logic lives in a package-level `func search(ctx, root, pattern string, opts Options) (Report, error)`):
1. **Walker:** one goroutine walks the tree (`filepath.WalkDir`) and sends paths on a channel. It stops when `ctx` ends.
2. **Workers:** N goroutines read files line by line (`bufio.Scanner`) and send each `Match{Path, Line, Text}` on a results channel. A file that can't be read is recorded as an error, and the search goes on.
3. **Collector:** `search` itself gathers the results. With `-max`, it cancels the context once it has enough, and the walker and workers stop.
4. **Ctrl-C:** `main` uses `signal.NotifyContext(ctx, os.Interrupt)`, and the results found so far are printed.

**Done when:**
- [ ] Output is sorted by path, then line, whatever order the workers finish in, and the summary line counts are right.
- [ ] Tests build fixture trees in `t.TempDir()`: matches in nested folders, skipped `_` and `.` folders, an empty file, and a file with a very long line (the `bufio.Scanner` buffer limit). A file you can't read gives an error in the report while the other files' matches are still returned.
- [ ] With `-max 1` on a tree of 200 matching files, the report's `FilesSearched` is well below 200, proving that cancel stopped the walker and the workers.
- [ ] With a timeout that expires mid-search, the error satisfies `errors.Is(err, context.DeadlineExceeded)` and the partial matches are returned.
- [ ] After any search, including a cancelled one, `runtime.NumGoroutine()` returns to its starting value. A test checks this.
- [ ] Every channel has exactly one closer: the walker closes paths, and a goroutine waiting on the workers' `WaitGroup` closes results.
- [ ] `go test -race ./07-concurrency-1/lab6-search` is clean, and `gofmt`, `go vet` and `staticcheck` are quiet.

**Explain:** Draw the pipeline: each goroutine, each channel, who closes it, and what makes each goroutine return when `-max` is reached.

**If you get stuck:** this is the worker pool from section 5 of the notes (Fan-out / fan-in) with a
generator, the walker, in front. Build it in the order of the structure list and test each piece before
adding the next. Two traps: `filepath.WalkDir` knows nothing about contexts, so it keeps walking unless
your callback checks `ctx.Err()` and returns an error; and a `bufio.Scanner` stops at a line over 64 KB
with `bufio.Scanner: token too long`, which you only see if you check `scanner.Err()` after the loop.

## 4. Checkpoint

Before unit 8, re-read the channel-state table in NOTES section 5 until you can fill it in from memory.
Unit 8 starts from it: worker pools at scale, mutexes, the memory model, the race detector and leaks.
