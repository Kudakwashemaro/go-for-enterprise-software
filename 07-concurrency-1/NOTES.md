# Unit 7 · Concurrency I

> After this unit you can start goroutines and know how each one ends, pass values over channels,
> wait on several things at once with `select`, stop work with a `context.Context`, and build
> pipelines and worker pools that don't leak.

| | |
|-|-|
| **GO7 topics** | What is concurrency? · CSP, goroutines and channels · Select · Context · Channels in detail and concurrency patterns |
| **Crash course** | Section 10, pp. 151–164 (the race detector, the memory model, mutexes and leaks, pp. 155 and 165–168, are unit 8) |
| **Spec** | Go statements; Channel types; Send statements; Receive operator; Select statements; Close; For statements (range over channels) |
| **Practice** | [README.md](README.md): 4 drills, Lab 6 |

## Watch

| | Video | Who | Length |
|-|-------|-----|--------|
| ★ | [Go Class 22: What is Concurrency?](https://www.youtube.com/watch?v=A3R-4ZYBqvE) | Matt Holiday | 15:45 |
| ★ | [Go Class 23: CSP, Goroutines, and Channels](https://www.youtube.com/watch?v=zJd7Dvg3XCk) | Matt Holiday | 40:59 |
| ★ | [Go Class 24: Select](https://www.youtube.com/watch?v=tG7gII0Ax0Q) | Matt Holiday | 24:58 |
| ★ | [Go Class 25: Context](https://www.youtube.com/watch?v=0x_oUlxzw5A) | Matt Holiday | 36:24 |
| ★ | [Go Class 26: Channels in Detail](https://www.youtube.com/watch?v=fCkxKGd6CVQ) | Matt Holiday | 25:30 |
| ★ | [Concurrency is not Parallelism](https://www.youtube.com/watch?v=oV9rvDllKEg) | Rob Pike | 31:23 |
| | [Go Concurrency Patterns (Google I/O 2012)](https://www.youtube.com/watch?v=f6kdp27TYZs) | Rob Pike | 51:27 |
| | [Understanding Channels](https://www.youtube.com/watch?v=KBZlN0izeiY) | Kavya Joshi | 21:45 |

## Read

- Crash course pp. 151–164: goroutines, channels, `select`, patterns and context, each with a program you can run from `crash-course/examples/10-concurrency/`.
- [Blog: Concurrency is not parallelism](https://go.dev/blog/waza-talk): Pike's talk, with the slides.
- [LGWT: Concurrency](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/concurrency), [LGWT: Select](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/select) and [LGWT: Context](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/context): the same ideas, test first.
- Go by Example: [goroutines](https://gobyexample.com/goroutines), [channels](https://gobyexample.com/channels), [closing channels](https://gobyexample.com/closing-channels), [select](https://gobyexample.com/select), [timeouts](https://gobyexample.com/timeouts), [non-blocking operations](https://gobyexample.com/non-blocking-channel-operations), [context](https://gobyexample.com/context).
- [Codewalk: Share Memory by Communicating](https://go.dev/blog/codelab-share): the CSP idea in a real program.
- [Go 101: Channels](https://go101.org/article/channel.html): every channel rule in one place.
- [Blog: Go Concurrency Patterns: Context](https://go.dev/blog/context) and [package context](https://pkg.go.dev/context).
- [Blog: Pipelines and cancellation](https://go.dev/blog/pipelines): stages, fan-out, fan-in, and stopping early.
- [Blog: Advanced Go Concurrency Patterns](https://go.dev/blog/io2013-talk-concurrency): the for-select loop.

## 1. What is concurrency?

*Concurrency* is structuring a program as independently running pieces. *Parallelism* is running them
at the same instant on several cores. A concurrent program can run in parallel, but it doesn't have to:
it is correct on one core and faster on many. That's Pike's point. Concurrency is a way to *design*
(one goroutine per connection, per request, per stage), not a speed trick.

Go's model is CSP, Hoare's *communicating sequential processes*: each goroutine is plain sequential code,
and goroutines coordinate by sending values over channels. The proverb: **don't communicate by sharing
memory; share memory by communicating** (PDF p. 151). Locks still exist (unit 8). Channels are for handing
data and signals from one goroutine to another.

**The go statement** (PDF p. 151). `go f(x)` evaluates `f` and `x` now, starts the call in a new goroutine,
and carries on at once. There is no handle, no ID and no return value, and nothing can stop a goroutine
from outside. Goroutines start with a few KB of stack, and the runtime multiplexes them onto
`GOMAXPROCS` OS threads (one per core by default), so 100 000 of them is normal.

```go
func main() {
	go func() {
		time.Sleep(100 * time.Millisecond)
		fmt.Println("from the goroutine") // never printed
	}()
	fmt.Println("main returns")
}
```

Output:
```
main returns
```

When `main` returns, the program ends and every other goroutine is stopped mid-flight. So the first rule
of this unit: **for every goroutine you start, know how and when it ends, and how someone waits for it.**
(Run this under `-race` and the goroutine often prints after all. The race detector keeps the process
alive for about a second at exit, which proves nothing about correctness.)

## 2. CSP, goroutines and channels

**Waiting: `sync.WaitGroup`** (PDF p. 152). It counts unfinished goroutines. `wg.Go(f)` (Go 1.25) does
`Add(1)`, starts `f` and calls `Done` when `f` returns, and `wg.Wait()` blocks until the count is zero. If
each goroutine writes its *own* slot of a slice made in advance, no lock is needed:

```go
func main() {
	words := []string{"go", "gopher", "goroutine"}
	upper := make([]string, len(words)) // one slot per goroutine
	var wg sync.WaitGroup
	for i, w := range words {
		wg.Go(func() { upper[i] = strings.ToUpper(w) }) // Add(1), go, Done()
	}
	wg.Wait() // every write happens before Wait returns
	fmt.Println(upper)
}
```

Output:
```
[GO GOPHER GOROUTINE]
```

With the older form, call `wg.Add(1)` *before* the `go` statement, and pass `*sync.WaitGroup`, never a
copy (`go vet`: `passes lock by value`) (PDF p. 153). Never "wait" with `time.Sleep`.

**Channels** (PDF p. 153). `make(chan T)` is *unbuffered*: a send waits for a receiver and a receive
waits for a sender, so each transfer is a handover that also synchronises the two goroutines.
`make(chan T, n)` is *buffered*: sends don't wait while there is room, receives don't wait while there
are values. `ch <- v` sends, `v := <-ch` receives, and `len`/`cap` report the buffer.

`close(ch)` says "no more values". Receivers get the values already buffered, then the zero value at
once, forever. `v, ok := <-ch` has `ok == false` only when the channel is closed *and* empty, and
`for v := range ch` stops there (PDF p. 154, 157):

```go
func main() {
	results := make(chan int) // unbuffered: each send waits for a receive
	go func() {
		defer close(results) // the sender closes: "no more values"
		for i := 1; i <= 3; i++ {
			results <- i * i
		}
	}()
	for v := range results { // ends when results is closed and empty
		fmt.Print(v, " ")
	}
	fmt.Println()

	queue := make(chan string, 2) // buffered: sends don't wait while there's room
	queue <- "a"
	queue <- "b"
	close(queue)
	v, ok := <-queue
	fmt.Println(v, ok, len(queue), cap(queue))
	<-queue
	v, ok = <-queue // closed and empty: zero value, ok == false
	fmt.Printf("%q %v\n", v, ok)
}
```

Output:
```
1 4 9 
a true 1 2
"" false
```

Choose the buffer size on purpose. **0** gives a handover with synchronisation. **1** lets a goroutine
that sends one result finish even if nobody is listening any more. **N** gives a known bound, such as a
queue of N jobs or a semaphore of N slots. A big buffer "to be safe" only hides a slow consumer.

## 3. Select

`select` waits on several channel operations and runs one that can proceed (PDF p. 159). The commonest
use is a timeout. With a `default` case it never blocks. When several cases are ready it picks one *at
random*, and source order gives no priority (PDF p. 160).

```go
// lookup answers after d. The buffer of 1 lets it finish even if nobody waits.
func lookup(d time.Duration) <-chan string {
	ch := make(chan string, 1)
	go func() {
		time.Sleep(d)
		ch <- fmt.Sprint("answer after ", d)
	}()
	return ch
}

func main() {
	for _, d := range []time.Duration{20 * time.Millisecond, 300 * time.Millisecond} {
		select {
		case a := <-lookup(d):
			fmt.Println(a)
		case <-time.After(100 * time.Millisecond):
			fmt.Println("timed out")
		}
	}
	ready := make(chan int, 1)
	select {
	case v := <-ready:
		fmt.Println("got", v)
	default: // nothing ready: don't wait
		fmt.Println("nothing yet")
	}
}
```

Output:
```
answer after 20ms
timed out
nothing yet
```

**The nil-channel trick** (PDF p. 160–161). A nil channel is never ready, so setting a channel variable to
`nil` switches its case off. You need this when merging channels that close at different times, because
a closed channel is *always* ready and the loop would spin on zero values:

```go
// merge copies a and b to out until both are closed.
func merge(a, b <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for a != nil || b != nil {
			select {
			case v, ok := <-a:
				if !ok {
					a = nil // a nil channel is never ready: case switched off
					continue
				}
				out <- v
			case v, ok := <-b:
				if !ok {
					b = nil
					continue
				}
				out <- v
			}
		}
	}()
	return out
}
```

Merging `gen(1, 3, 5)` with `gen(2, 4)` and summing the output prints `sum: 15`. The order of values
varies, but the sum doesn't.

The *for-select loop* (`for { select { … } }`) is the heartbeat of most long-running goroutines: one case
for work, one for a ticker or timeout, and one for `ctx.Done()`.

## 4. Context

A goroutine must *notice* that it should stop. The basic signal is a done channel: a `chan struct{}`
that's never sent on, only closed. Every receiver sees a close, so one `close(done)` stops any number of
goroutines (PDF p. 163). `context.Context` packages that idea with a reason and a deadline:

| You write | You get |
|-----------|---------|
| `ctx, cancel := context.WithCancel(parent)` | `ctx.Done()` closes when you call `cancel()`; `ctx.Err()` is `context.Canceled` |
| `context.WithTimeout(parent, d)` / `WithDeadline(parent, t)` | also cancels itself when time runs out; `Err()` is `context.DeadlineExceeded` |
| `signal.NotifyContext(ctx, os.Interrupt)` | cancelled on Ctrl-C: the standard way to stop a CLI or server cleanly |
| `context.WithValue(parent, key, v)` | request-scoped data (a request ID), never optional parameters |

Cancelling a parent cancels every context derived from it, so a server cancels all the work of a request
whose client went away. The conventions (PDF p. 164):
- A function that may block takes `ctx context.Context` as its **first** parameter.
- Always call the `cancel` you get back, usually `defer cancel()`. `go vet` reports a discarded one:
  `the cancel function returned by context.WithTimeout should be called, not discarded`.
- Code that waits selects on `ctx.Done()`. Code that never looks at its context never stops.
- In tests, use `t.Context()` (unit 6).

```go
// work takes d, unless ctx ends first.
func work(ctx context.Context, d time.Duration) error {
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return fmt.Errorf("work: %w", ctx.Err())
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	for i := 1; i <= 3; i++ {
		if err := work(ctx, 60*time.Millisecond); err != nil {
			fmt.Println("step", i, err, errors.Is(err, context.DeadlineExceeded))
			return
		}
		fmt.Println("step", i, "done")
	}
}
```

Output:
```
step 1 done
step 2 done
step 3 work: context deadline exceeded true
```

Wrap `ctx.Err()` with `%w` so callers can still test it with `errors.Is`.

## 5. Channels in detail and concurrency patterns

**The three states of a channel.** Learn this table (PDF p. 155–156):

| Operation | nil channel | open channel | closed channel |
|-----------|-------------|--------------|----------------|
| `ch <- v` | blocks forever | waits for a receiver or room | **panic**: `send on closed channel` |
| `<-ch` | blocks forever | waits for a value | buffered values, then the zero value at once |
| `close(ch)` | **panic**: `close of nil channel` | closes it | **panic**: `close of closed channel` |

**Direction in the type** (PDF p. 157). `chan<- T` may only send and `<-chan T` may only receive. A
`chan T` converts to either, so the compiler checks that each side uses it one way. Sending on a
receive-only channel fails to compile with `invalid operation: cannot send to receive-only channel`.
**The sender closes.** Closing is a signal to receivers, never clean-up: an unclosed channel is
garbage-collected like anything else. With several senders, a separate goroutine closes the channel after
a `WaitGroup` says all of them are done.

**Deadlock** (PDF p. 158). If every goroutine is blocked, the runtime stops the program:

```go
func main() {
	ch := make(chan int)
	ch <- 1 // blocks forever: nobody else can receive
	fmt.Println(<-ch)
}
```

```
fatal error: all goroutines are asleep - deadlock!

goroutine 1 [chan send]:
main.main()
	/…/dead/main.go:7 +0x36
exit status 2
```

The bracket says what the goroutine was waiting for. The detector fires only when *all* goroutines are
stuck. In a server, a stuck goroutine just leaks silently (unit 8).

**Patterns** (PDF p. 161–163). Two rules make them safe: whoever starts a goroutine arranges for it to end,
and whoever sends on a channel closes it.

- **Generator**: a function that returns `<-chan T` and fills it from a goroutine it starts.
- **Pipeline**: stages that each receive, work and send on, and `defer close(out)`. "End of data" flows
  down the chain. With a context, every send also selects on `ctx.Done()`, so the consumer can stop early
  without stranding the stages:

```go
// square is a stage: receive, work, send on; stop when ctx ends.
func square(ctx context.Context, in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			select {
			case out <- n * n:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}
```

Taking four values from `square(ctx, naturals(ctx))` (an endless generator built the same way) and then
calling `cancel()` prints `1 4 9 16` and `goroutines left: 1`. Without the `select`, both stages would
block forever on their next send.

- **Fan-out / fan-in (worker pool)**: N workers `range` over one `jobs` channel (fan-out), all send to one
  `results` channel (fan-in). Closing `jobs` ends the workers. A goroutine runs `wg.Wait(); close(results)`,
  which ends the collector's `range`. Results arrive in any order, so sort them, or carry an index.
- **Semaphore**: `sem := make(chan struct{}, n)`. Send before the work and receive after it, and at
  most `n` run at once.
- **First response wins**: start every replica, take the first answer, and cancel the rest. The results
  channel needs a buffer of `len(replicas)` so the losers can still send and exit.

If nothing needs to run *concurrently*, a range-over-func iterator (unit 9) is simpler than a channel
generator and can't leak (PDF p. 162).

## Key points

- Concurrency is structure, parallelism is execution. Design with goroutines; speed is a side effect.
- `main` returning ends everything. Every goroutine needs a known end and someone who waits for it.
- Use `wg.Go` to start and wait. Results go to per-goroutine slots or over a channel, never through a shared variable with no synchronisation.
- Unbuffered means a handover. Buffered means a bounded queue. A buffer of 1 lets a single result be sent with nobody listening.
- The sender closes. Receiving from closed gives zero values with `ok == false`. Sending on closed, or closing nil or closed, panics.
- `select` picks randomly among ready cases. `default` makes it non-blocking. A nil channel turns a case off.
- Blocking functions take `ctx` first, select on `ctx.Done()`, and wrap `ctx.Err()` with `%w`. Always call `cancel`.
- Every send in a pipeline stage sits in a `select` with `ctx.Done()`.
- Run every concurrent test with `-race`.

## Check yourself

1. A program starts 10 goroutines that print, then returns from `main`. How many lines print, and how do you guarantee all 10?
2. Why does `lookup` above use a buffer of 1? What happens without it when the timeout wins?
3. What does `v, ok := <-ch` give for a closed channel that still has one buffered value? And after that?
4. Two cases in a `select` are both ready. Which one runs?
5. A pipeline consumer reads 3 values and returns. What leaks, and what is the fix?
6. Who should call `close` on a channel with three senders, and when?

<details><summary>Answers</summary>

1. Anything from 0 to 10, because `main` returning stops them. Use a `sync.WaitGroup` (`wg.Go` and `wg.Wait`) or collect 10 values from a channel.
2. So the goroutine can send its answer and exit even when nobody receives. Without the buffer it blocks forever on the send: a goroutine leak.
3. The buffered value with `ok == true`. After that, the zero value with `ok == false`, at once, every time.
4. One chosen at random. Source order gives no priority.
5. Every stage goroutine blocked on its next send. Cancel a context on the way out and make each send a `select` with `ctx.Done()`.
6. A separate goroutine that waits on a `WaitGroup` covering the three senders, then closes. Never a receiver, and never one sender while others still send.

</details>
