# Unit 8 · Concurrency II

> After this unit you can run work in bounded parallel, protect shared state with the right `sync`
> tool, explain why a program is or isn't race-free, find races and leaks with the tools, and use
> `errgroup` and semaphores to write concurrent code that stops cleanly on the first error.

| | |
|-|-|
| **GO7 topics** | Concurrent file processing · Conventional synchronization and the memory model · Concurrency gotchas and the race detector · Advanced patterns: errgroup, semaphores, the scheduler |
| **Crash course** | Section 10 pp. 152, 155–156, 165–168; Exercises 7 and 8, pp. 209–216 |
| **Spec** | Go statements; Channel types; Send statements; plus [The Go Memory Model](https://go.dev/ref/mem), a separate document |
| **Practice** | [README.md](README.md): 5 drills, Exercise 7, Project 2 |

## Watch

| | Video | Who | Length |
|-|-------|-----|--------|
| ★ | [Go Class 27: Concurrent File Processing](https://www.youtube.com/watch?v=SPD7TykYy5w) | Matt Holiday | 39:18 |
| ★ | [Go Class 28: Conventional Synchronization](https://www.youtube.com/watch?v=DtXNSE3Yejg) | Matt Holiday | 23:12 |
| ★ | [Go Class 30: Concurrency Gotchas](https://www.youtube.com/watch?v=K1hwpNnCJgY) | Matt Holiday | 24:48 |
| | [Go Class 29: Homework #5 (race detector on the HW #4 server)](https://www.youtube.com/watch?v=juBGb6rvoec) | Matt Holiday | 14:48 |
| ★ | [Rethinking Classical Concurrency Patterns](https://www.youtube.com/watch?v=5zXAHh5tJqQ) | Bryan C. Mills | 35:44 |
| | [Advanced Go Concurrency Patterns (Google I/O 2013)](https://www.youtube.com/watch?v=QDDwwePbDtw) | Sameer Ajmani | 34:11 |
| | [The Scheduler Saga](https://www.youtube.com/watch?v=YHRO5WQGh0k) | Kavya Joshi | 30:48 |

## Read

- Crash course pp. 155–156 (happens before), 165–168 (races, `Mutex`, atomics, `Once`, leaks) and 209–216 (Exercises 7 and 8).
- Go by Example: [Worker Pools](https://gobyexample.com/worker-pools), [WaitGroups](https://gobyexample.com/waitgroups), [Rate Limiting](https://gobyexample.com/rate-limiting), [Mutexes](https://gobyexample.com/mutexes), [Atomic Counters](https://gobyexample.com/atomic-counters): one short program each.
- [LGWT: Sync](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/sync): a test-first `Counter` with a mutex, and why `go vet` objects to copying it.
- [The Go Memory Model](https://go.dev/ref/mem): the official rules. Read "Advice" and "Synchronization" first.
- [Go 101: Memory Order Guarantees](https://go101.org/article/memory-model.html): the same rules with more examples.
- [Introducing the Go Race Detector](https://go.dev/blog/race-detector) and the [race detector manual](https://go.dev/doc/articles/race_detector): how it works and how to read its reports.
- [Fixing For Loops in Go 1.22](https://go.dev/blog/loopvar-preview): the closure-capture bug that per-iteration loop variables removed.
- [100 Go Mistakes](https://100go.co/): the two concurrency chapters, especially [#56: thinking concurrency is always faster](https://100go.co/56-concurrency-faster/).
- Package docs: [errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup), [semaphore](https://pkg.go.dev/golang.org/x/sync/semaphore), [x/time/rate](https://pkg.go.dev/golang.org/x/time/rate), [sync](https://pkg.go.dev/sync), [sync/atomic](https://pkg.go.dev/sync/atomic).

`errgroup`, `semaphore` and `rate` live outside the standard library. Add them from the workbook root once:
`go get golang.org/x/sync golang.org/x/time`.

## 1. Concurrent file processing: worker pools, WaitGroup, rate limits

Unit 7 gave you goroutines, channels, `select` and `context`. This unit is about using them on real
work, with many things running at once and a limit on how many.

**The worker pool.** The pool has a fixed number of goroutines that take jobs from one channel and send
results on another. Matt Holiday's example finds duplicate files by hashing them in parallel. Here is
the same idea in miniature:

```go
// A worker pool: three workers hash files in parallel; equal hashes mean equal content.
package main

import (
	"crypto/sha256"
	"fmt"
	"sync"
)

type result struct {
	name string
	hash [32]byte
}

func main() {
	files := map[string]string{"a.txt": "hello", "b.txt": "world", "c.txt": "hello"}
	jobs, results := make(chan string), make(chan result)

	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() { // Go 1.25: Add(1), go, defer Done() in one call
			for name := range jobs { // ends when jobs is closed
				results <- result{name, sha256.Sum256([]byte(files[name]))}
			}
		})
	}
	go func() { // the only sender on jobs is the one that closes it
		defer close(jobs)
		for name := range files {
			jobs <- name
		}
	}()
	go func() { wg.Wait(); close(results) }() // no worker can send after Wait

	seen := map[[32]byte]string{}
	for r := range results {
		if other, ok := seen[r.hash]; ok {
			fmt.Println("same content:", min(other, r.name), max(other, r.name))
		}
		seen[r.hash] = r.name
	}
}
```

Output (the same under `go run -race`, every run):
```
same content: a.txt c.txt
```

Four rules make this shape correct. Learn them as a set:

1. **Every channel has exactly one closer**: the goroutine that knows no more sends will come. The
   feeder closes `jobs`. A separate goroutine closes `results`, but only after `wg.Wait()`.
2. **Count before you start.** `wg.Add(1)` goes before the `go` statement, never inside the goroutine,
   or `Wait` may see zero and return early (PDF p. 152). `wg.Go(f)` (Go 1.25) does it right for you, and
   `go vet` reports `WaitGroup.Add called from inside new goroutine`.
3. **Results arrive in any order.** Make the output deterministic yourself, by sorting or keying.
   Exercise 7 sorts by job (PDF p. 211).
4. **A `WaitGroup` must not be copied.** Pass `*sync.WaitGroup`, or let closures capture it.

**When not to use a pool.** A pool is right when the work is CPU-bound and you want exactly N busy
cores, or when each worker holds something expensive (a connection, a buffer). For I/O-bound work,
Bryan Mills argues for a goroutine per task plus a limit on how many run (a semaphore, section 4).
No goroutines sit idle, and there's no pool to shut down. More goroutines than cores don't make
CPU-bound work faster: Exercise 7 ran 2.5× faster on 4 cores, not 4× (PDF p. 212), because the jobs
were uneven and the last one ran alone. Concurrency also has a cost. For small jobs, the channel
operations can cost more than the work (100 Go Mistakes #56).

**Rate limiting** controls how often something starts, not how many run at once. A `time.Ticker`
gives a steady rate. `golang.org/x/time/rate` is a token bucket that also allows bursts:

```go
// Two rate limiters: a time.Ticker (steady) and x/time/rate (token bucket with bursts).
package main

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/time/rate"
)

func main() {
	start := time.Now()
	at := func() string { return fmt.Sprintf("%.1fs", time.Since(start).Seconds()) }

	tick := time.NewTicker(100 * time.Millisecond)
	for i := range 3 {
		<-tick.C // one start per tick
		fmt.Println("ticker  request", i+1, "at", at())
	}
	tick.Stop()

	start = time.Now()
	lim := rate.NewLimiter(rate.Every(100*time.Millisecond), 2) // 10 per second, bursts of 2
	for i := range 4 {
		if err := lim.Wait(context.Background()); err != nil { // waits for a token
			fmt.Println(err)
			return
		}
		fmt.Println("limiter request", i+1, "at", at())
	}
}
```

Output:
```
ticker  request 1 at 0.1s
ticker  request 2 at 0.2s
ticker  request 3 at 0.3s
limiter request 1 at 0.0s
limiter request 2 at 0.0s
limiter request 3 at 0.1s
limiter request 4 at 0.2s
```

The bucket starts full, with 2 tokens, so the first two requests go at once. After that, one token
arrives every 100 ms. `lim.Wait(ctx)` returns an error if the context ends first. `lim.Allow()` never
waits; it says yes or no, which is what an HTTP server's per-client limiter wants (unit 13). Always
`Stop` a ticker you're finished with.

**Testing time-based code.** Never test a rate limiter with real sleeps. `testing/synctest` (Go 1.25)
runs a test in a "bubble" with a fake clock that jumps forward whenever every goroutine in the bubble
is blocked. A test of "three ticks one second apart" finishes in microseconds, and the times are
exact. Unit 6 covers it, and drill d1 uses it:

```go
// fragment: inside a _test.go file
synctest.Test(t, func(t *testing.T) {
	start := time.Now() // the bubble's fake clock
	Every(3, time.Second, func() { at = append(at, time.Since(start)) })
	// at is exactly [1s 2s 3s]
})
```

## 2. Conventional synchronization and the memory model

Channels pass data between goroutines. Sometimes, though, several goroutines need the same data
structure: a cache, a counter or a connection pool. Then you protect it. The Go proverb "Don't
communicate by sharing memory; share memory by communicating" is advice, not a ban: `sync` is in the
standard library for good reasons.

**`sync.Mutex`** admits one goroutine at a time to the code between `Lock` and `Unlock` (PDF p. 166).
Its zero value is unlocked and ready. The habits that keep you safe:

- Put the mutex in the struct, directly above the fields it guards, with a `// guards x` comment.
- Write `defer mu.Unlock()` on the line after `Lock()`, so every return path unlocks.
- Use pointer receivers and never copy the struct. `go vet` reports
  `passes lock by value: … contains sync.Mutex`.
- A Go mutex is **not reentrant**. Locking it again in the same goroutine blocks forever, so split the
  work into a `fooLocked` helper that expects the caller to hold the lock (PDF p. 214).
- Don't hold a lock across slow work (I/O, channel sends, calls into unknown code).

**`sync.RWMutex`** allows many readers (`RLock`) or one writer (`Lock`). It pays off only when reads
far outnumber writes and the critical section isn't tiny. Otherwise a plain `Mutex` is as fast and
simpler.

**`sync/atomic`** types (`atomic.Int64`, `atomic.Bool`, `atomic.Pointer[T]`) do a single
read-modify-write as one indivisible step, with no lock (PDF p. 166). Use them for a lone counter or
flag, not for invariants that span two fields.

```go
// fragment: a read-mostly cache (the full program, 100 goroutines under -race,
// prints "entries 10 hits 100 misses 100")
type Cache struct {
	mu           sync.RWMutex // guards m
	m            map[string]string
	hits, misses atomic.Int64 // safe without the lock
}

func (c *Cache) Get(k string) (string, bool) {
	c.mu.RLock() // many readers may hold the read lock at once
	defer c.mu.RUnlock()
	v, ok := c.m[k]
	if ok {
		c.hits.Add(1)
	} else {
		c.misses.Add(1)
	}
	return v, ok
}

func (c *Cache) Set(k, v string) {
	c.mu.Lock() // a writer excludes readers and other writers
	defer c.mu.Unlock()
	c.m[k] = v
}
```

**`sync.Once`, `OnceValue`, `OnceValues`** run a function exactly once. Every other caller waits until
it has finished, so all of them see what it set up (PDF p. 167). `OnceValue` (Go 1.21) is the idiom for
a lazily computed package-level value:

```go
// fragment: five goroutines call config(); "loading config" prints once
var config = sync.OnceValue(func() map[string]string {
	fmt.Println("loading config")
	return map[string]string{"env": "prod"}
})
```

The rest of `sync`, briefly: `sync.Map` suits two cases, append-only caches and goroutines that use
disjoint keys. Otherwise a map with a mutex is clearer. `sync.Pool` recycles temporary buffers (unit
10). `sync.Cond` exists, but a channel almost always expresses the same wait better (Mills).

**Choosing.** To hand data from one goroutine to another, or to signal "done", use a channel. To guard
state that several goroutines read and write, use a mutex. For one number or flag, use an atomic. When
in doubt, write the simplest version and run it under `-race`.

### The memory model: happens before

When one goroutine writes a variable and another reads it, is the reader guaranteed to see the write?
Only if something orders them. *The Go Memory Model* calls that order **happens before** (PDF p. 155).
Inside one goroutine, statements happen in program order. Between goroutines, only synchronization
creates an order:

| This… | happens before… |
|-------|-----------------|
| a `go` statement | the new goroutine starts |
| a send on a channel | the matching receive completes |
| `close(ch)` | a receive that returns because `ch` is closed |
| the k-th receive on a channel with capacity C | the (k+C)-th send completes (this is why a buffered channel works as a semaphore) |
| `mu.Unlock()` | the next `mu.Lock()` returns |
| `wg.Done()` | the `wg.Wait()` it releases returns |
| `f` in `once.Do(f)` | any `once.Do` returns |
| an atomic write | an atomic read that observes it |

A **data race** is two goroutines accessing the same variable, at least one of them writing, with no
happens-before order between them. Go guarantees nothing about a racy program. The reader may see the
old value or the new one. For values bigger than a machine word (strings, slices, interfaces) it may
see a torn mix of both, which can crash the program (PDF p. 155). There are no "benign" races. A
race-free program, though, behaves as if its goroutines took turns on one processor: the model is
"DRF-SC", sequentially consistent for data-race-free programs.

Atomics order memory too, so a flag can *publish* data that was written with no lock:

```go
// Publishing data with an atomic flag: the Store happens before the Load that sees true.
package main

import (
	"fmt"
	"runtime"
	"sync/atomic"
)

func main() {
	var data []string // plain variable, no lock
	var ready atomic.Bool

	go func() {
		data = []string{"alpha", "beta"} // (1) write
		ready.Store(true)                // (2) publish
	}()

	for !ready.Load() { // (3) observes (2), so (1) is visible below
		runtime.Gosched() // let other goroutines run while we wait
	}
	fmt.Println(data)
}
```

Output (clean under `-race`):
```
[alpha beta]
```

With a plain `bool` instead of `atomic.Bool` this is a race, and the compiler may move the load out of
the loop, so the loop never ends. Spinning is shown here only to make the ordering visible. In real code,
wait on a channel or a `WaitGroup`.

## 3. Concurrency gotchas and the race detector

**The race detector.** `go test -race` and `go run -race` instrument every memory access and report
any pair that nothing orders (PDF p. 165). The race below, on a map, is real output with the runtime
frames trimmed:

```go
// A data race on a map: run with -race to see the report.
package main

import (
	"fmt"
	"sync"
)

func main() {
	hits := map[string]int{}
	var wg sync.WaitGroup
	for _, page := range []string{"/", "/about"} {
		wg.Go(func() { hits[page]++ }) // two goroutines write the map unsynchronised
	}
	wg.Wait()
	fmt.Println(len(hits))
}
```

```
$ go run -race .
==================
WARNING: DATA RACE
Read at 0x00c0001140f0 by goroutine 8:
  runtime.mapaccess2_faststr()
  …
Previous write at 0x00c0001140f0 by goroutine 9:
  runtime.mapassign_faststr()
  …
  main.main.func1()
      …/racy/main.go:13 +0x84
…
==================
2
Found 1 data race(s)
exit status 66
```

Read it in pairs: an access by one goroutine and a previous conflicting access by another, each with
the line in *your* file, then where each goroutine was created. The program still printed `2`. Racy code
usually "works", which is exactly the danger. The detector exits with status 66, finds only races that
actually happen during that run, and costs about 2–20× CPU and 5–10× memory. So run it in tests, with
enough concurrency to make the race happen, and not in production. Run the whole suite with `-race`
from now on, as the marker does.

**The gotchas**, each one in Matt Holiday's lecture and each one a drill or break-it item:

| Gotcha | What happens | Fix |
|--------|--------------|-----|
| Maps written from two goroutines | `fatal error: concurrent map writes`, which can't be recovered | a mutex, or one goroutine owns the map |
| `wg.Add` inside the goroutine | `Wait` may return before work starts | `wg.Add` before `go`, or `wg.Go` |
| `wg.Done` more times than `Add` | `panic: sync: negative WaitGroup counter` | pair them, or use `wg.Go` |
| Copying a struct that holds a lock | two independent locks: no protection | pointer receivers; `go vet` catches it |
| Unlocking an unlocked mutex | `fatal error: sync: unlock of unlocked mutex` | `defer mu.Unlock()` right after `Lock` |
| Locking twice in one goroutine | deadlock (not reentrant) | a `…Locked` helper |
| Two locks taken in opposite orders | deadlock under load | one global lock order (PDF p. 214) |
| A send nobody will receive | goroutine leak (PDF p. 167) | buffer of 1 for a single result; `select` on `ctx.Done()` |
| `select` with `default` in a loop | a core spinning at 100% | block instead; or a ticker |
| Closure capturing a loop variable | every goroutine sees the last value (only before Go 1.22) | already fixed: `go 1.22`+ in go.mod |

When all goroutines are blocked, the runtime can tell. This is the lock-order deadlock:

```go
// Lock-order deadlock: each goroutine holds one lock and waits for the other.
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var a, b sync.Mutex
	var wg sync.WaitGroup
	wg.Go(func() {
		a.Lock()
		time.Sleep(10 * time.Millisecond)
		b.Lock() // waits for the other goroutine, which waits for a
		fmt.Println("never printed")
	})
	wg.Go(func() {
		b.Lock()
		time.Sleep(10 * time.Millisecond)
		a.Lock()
	})
	wg.Wait()
}
```

```
fatal error: all goroutines are asleep - deadlock!

goroutine 1 [sync.WaitGroup.Wait]:
…
goroutine 19 [sync.Mutex.Lock]:
…
```

The bracket after each goroutine says what it is blocked on. In a server, other goroutines (the
listener, timers) are still alive, so you get no fatal error, just requests that never finish. That is
why the cure is a rule you follow, not a check you hope for. Exercise 8's `Transfer` locks the account
with the lower ID first (PDF pp. 213–214).

**Leaks** (PDF p. 167). The garbage collector never frees a blocked goroutine, or anything it refers
to. For every goroutine you start, know how it ends. In tests, compare `runtime.NumGoroutine()`
before and after: a number that only grows is a leak.

## 4. Advanced patterns: errgroup, semaphores, the scheduler

**`errgroup`** (`golang.org/x/sync/errgroup`) is a `WaitGroup` that also collects errors and cancels.
It's the default for "do these N things in parallel and fail fast":

```go
// errgroup: run tasks in parallel, return the first error, cancel the others.
package main

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"golang.org/x/sync/errgroup"
)

var cancelled atomic.Int64

func fetch(ctx context.Context, id int) error {
	if id == 2 {
		return fmt.Errorf("fetch %d: %w", id, errors.New("connection refused"))
	}
	select {
	case <-time.After(time.Duration(id+1) * 50 * time.Millisecond): // the "work"
		return nil
	case <-ctx.Done(): // closed as soon as any task fails
		cancelled.Add(1)
		return ctx.Err()
	}
}

func main() {
	g, ctx := errgroup.WithContext(context.Background())
	g.SetLimit(4) // at most 4 tasks run at once; g.Go blocks for a free slot
	for id := range 6 {
		g.Go(func() error { return fetch(ctx, id) })
	}
	err := g.Wait() // waits for all, returns the first non-nil error
	fmt.Println("error:", err)
	fmt.Println("cancelled:", cancelled.Load())
}
```

Output:
```
error: fetch 2: connection refused
cancelled: 5
```

- `g.Wait()` waits for *every* task and returns the first error. The `ctx` from `WithContext` is
  cancelled when a task fails, or when `Wait` returns. Tasks must watch `ctx.Done()` (or pass `ctx`
  to `http.NewRequestWithContext`, `db.QueryContext` …) for the cancel to mean anything.
- `SetLimit(n)` bounds concurrency, and `TryGo` starts a task only if a slot is free. With them you
  rarely need a hand-made pool.
- To collect results without a mutex, give each task its own slot: `results[i] = v` into a slice you
  sized before starting. Writes to different elements don't race, and `Wait` orders them before your
  reads.

**Semaphores** limit how many run at once. A buffered channel is the simplest one, because the
capacity is the limit (see the happens-before table). `semaphore.Weighted` adds weights and
cancellation:

```go
// fragment
sem := make(chan struct{}, 3) // at most 3 at once
for _, u := range urls {
	sem <- struct{}{} // acquire: blocks while 3 are running
	wg.Go(func() {
		defer func() { <-sem }() // release
		fetch(u)
	})
}

w := semaphore.NewWeighted(4)              // capacity 4
if err := w.Acquire(ctx, 3); err != nil {  // a big job takes 3 units; fails if ctx ends
	return err
}
defer w.Release(3)
```

**Patterns from the talks.**
- *Ajmani: the for-select loop.* One goroutine owns the state and loops over a `select` on its input
  channels, a timer and a quit channel. No other goroutine touches that state, so it needs no lock. Set
  a channel variable to `nil` to switch its case off (a nil channel is never ready). Shut down by
  closing a quit channel, or with `ctx.Done()`.
- *Mills: rethinking the classics.*
  - Start goroutines when you have work, not up front.
  - Make APIs synchronous and let the *caller* add concurrency.
  - Use a channel as a resource (a semaphore, or a 1-buffered channel holding a value) instead of
    condition variables.
  - Treat idle worker pools with suspicion.

**The scheduler**, which the Joshi talk explains:
- Go multiplexes goroutines (**G**) onto OS threads (**M**). To run Go code, a thread must hold a
  **P**, a logical processor. There are `GOMAXPROCS` Ps, and the default is the number of CPUs. Since
  Go 1.25 the default also respects a container's CPU limit.
- Each P has a local run queue. An idle P steals work from the others.
- A goroutine blocked on a channel, a mutex or network I/O is parked, and costs no thread (the network
  poller wakes it).
- A goroutine in a blocking system call keeps its M, but its P is handed to another thread, so other
  goroutines keep running.
- Since Go 1.14, long-running loops are preempted asynchronously, so one hot loop can't starve the rest.

Try `fmt.Println(runtime.NumCPU(), runtime.GOMAXPROCS(0), runtime.NumGoroutine())` after starting
1000 goroutines that each sleep for a second. On a 4-core machine it prints `4 4 1001`: a thousand
parked goroutines, a few KB of stack each, and still four threads running Go code.

## Key points

- Worker pool rules: one closer per channel; `wg.Add` before `go` (or `wg.Go`); close `results` after `Wait`; make the output order yourself.
- Rate (`time.Ticker`, `rate.Limiter`) and concurrency (pool size, semaphore, `SetLimit`) are different limits. Many systems need both.
- Put the mutex next to the data it guards, `defer Unlock()`, never copy it, and never lock it twice in one goroutine.
- `RWMutex` only for read-heavy state; atomics for a single counter or flag; `OnceValue` for lazy setup.
- Happens before: only channel operations, locks, `WaitGroup`, `Once` and atomics order memory between goroutines. A race has no defined meaning.
- Test concurrent code with `go test -race`, and test time-based code with `testing/synctest`, not sleeps.
- Deadlocks from lock order: pick a global order. Leaks: know how every goroutine ends.
- `errgroup.WithContext` + `SetLimit` is the default for "N tasks in parallel, fail fast", provided the tasks watch `ctx`.
- More goroutines than cores won't speed up CPU-bound work. Measure (unit 10).

## Check yourself

1. In a worker pool, who closes `jobs`, who closes `results`, and why can't a worker close `results`?
2. A struct has `mu sync.Mutex` and value-receiver methods that lock it. What goes wrong, and which tool tells you?
3. Goroutine A sets `x = 1`, then `done = true` (a plain bool). Goroutine B spins until `done`, then reads `x`. Is B guaranteed to see 1? What is the smallest fix?
4. Two transfers run at once, A→B and B→A, and each locks `from` and then `to`. What happens under load, and what is the standard fix?
5. Why does `errgroup.WithContext` return a context, and what must each task do with it?
6. You set `GOMAXPROCS` to 64 on a 4-core machine for a CPU-bound job. Faster, slower or the same? Why?

<details><summary>Answers</summary>

1. The feeder closes `jobs`, because it is the only sender. A goroutine closes `results` after `wg.Wait()`. A worker can't know whether other workers are still sending, and a send on a closed channel panics.
2. Each call copies the struct, lock included, so each call locks its own copy and nothing is protected. `go vet` reports "passes lock by value". Use pointer receivers.
3. No. With a plain bool this is a data race, and the loop may never even see `done` change. Make `done` an `atomic.Bool` (or use a channel or a mutex): the atomic store happens before the load that observes it.
4. Sometimes each transfer holds one lock and waits for the other: a deadlock. Lock in a global order, for example the account with the lower ID first.
5. The context is cancelled when any task returns an error, so the others can stop early. Each task must pass it to blocking calls or select on `ctx.Done()`.
6. About the same, or slightly slower. Only 4 cores can run at once, and the extra Ps add scheduling overhead.

</details>
