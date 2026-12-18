# Unit 7 · Concurrency I

> After this unit you can start goroutines and know how each one ends, pass values over channels,
> wait on several things at once with `select`, stop work with a `context.Context`, and build
> pipelines and worker pools that don't leak.

| | |
|-|-|
| **GO7 topics** | What is concurrency? · CSP, goroutines and channels · Select · Context · Channels in detail and concurrency patterns |
| **Spec** | Go statements; Channel types; Send statements; Receive operator; Select statements; Close; For statements (range over channels) |
| **Practice** | [README.md](README.md): 4 drills, Lab 6 |

## Before you start

You need three things from earlier units. Closures, because almost every goroutine here is a
`func() { … }()` that captures variables from the code around it ([unit 3's section on
closures](../03-functions/NOTES.md#2-closures-and-higher-order-functions)). Error wrapping with `%w` and
`errors.Is`, because a cancelled context reports itself through an error ([unit 5's section on error
handling](../05-errors-packages-modules/NOTES.md#1-error-handling)). And tests, because every task in this
unit has them, and one runs inside `testing/synctest` from unit 6.

For most people this is the hardest unit so far, for one reason: concurrency bugs are intermittent. A
program with a race or a leak can pass ten runs and fail on the eleventh, or only on a busier machine.
That feels unsettling at first, but you have a tool made for it. The race detector (`-race`) watches
memory accesses while the program runs and reports two goroutines touching the same variable without
coordination, even on a run whose output looked right. Run everything with `-race`. When it reports
something, don't start changing code at random: the report names the two lines involved, and that's
where the fix goes.

It's worth the effort. Servers, crawlers, pipelines and anything that waits on a network are built from
the handful of ideas in this unit, and unit 8 and most later units build on them.

A good way through:

1. Watch the ★ videos. Pike's talk gives the idea; Matt Holiday's classes cover the mechanics.
2. Read the notes with `playground/` open and run each program with `go run -race`. Then change one thing
   (remove a `close`, drop a buffer), predict what happens, and run it again.
3. Learn the channel-state table in section 5 until you can write it from memory.
4. Answer Check yourself without looking, then start the [practice](README.md).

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

- [Blog: Concurrency is not parallelism](https://go.dev/blog/waza-talk): Pike's talk, with the slides.
- [LGWT: Concurrency](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/concurrency), [LGWT: Select](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/select) and [LGWT: Context](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/context): the same ideas, test first.
- Go by Example: [goroutines](https://gobyexample.com/goroutines), [channels](https://gobyexample.com/channels), [closing channels](https://gobyexample.com/closing-channels), [select](https://gobyexample.com/select), [timeouts](https://gobyexample.com/timeouts), [non-blocking operations](https://gobyexample.com/non-blocking-channel-operations), [context](https://gobyexample.com/context).
- [Codewalk: Share Memory by Communicating](https://go.dev/blog/codelab-share): the CSP idea in a real program.
- [Go 101: Channels](https://go101.org/article/channel.html): every channel rule in one place.
- [Blog: Go Concurrency Patterns: Context](https://go.dev/blog/context) and [package context](https://pkg.go.dev/context).
- [Blog: Pipelines and cancellation](https://go.dev/blog/pipelines): stages, fan-out, fan-in, and stopping early.
- [Blog: Advanced Go Concurrency Patterns](https://go.dev/blog/io2013-talk-concurrency): the for-select loop.

## 1. What is concurrency?

Most programs you'll write at work spend their time waiting: on a network, a disk or another service.
Concurrency lets a program get on with other work while it waits, and Go builds it into the language
(the `go` statement, channel types, `select`) instead of leaving it to a library. This section sets up
the words and the one rule the rest of the unit depends on.

*Concurrency* is structuring a program as independently running pieces. *Parallelism* is running them
at the same instant on several cores. A concurrent program can run in parallel, but it doesn't have to:
it is correct on one core and faster on many. That's Pike's point. Concurrency is a way to *design*
(one goroutine per connection, per request, per stage), not a speed trick.

Go's model is CSP, Hoare's *communicating sequential processes*: each goroutine is plain sequential code,
and goroutines coordinate by sending values over channels. The proverb: **don't communicate by sharing
memory; share memory by communicating**. Locks still exist (unit 8). Channels are for handing
data and signals from one goroutine to another.

**The go statement**. `go f(x)` evaluates `f` and `x` now, starts the call in a new goroutine,
and carries on at once. There is no handle, no ID and no return value, and nothing can stop a goroutine
from outside. That is deliberate: stopping a goroutine part-way could leave a lock held or a data
structure half-updated, so in Go a goroutine stops itself when asked (section 4 shows how). Goroutines
start with a few KB of stack, and the runtime multiplexes them onto `GOMAXPROCS` OS threads (one per
core by default), so 100 000 of them is normal.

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

Starting a goroutine takes one keyword. The work is in what comes after: waiting until it has finished,
and getting its result back without two goroutines treading on the same variable. `sync.WaitGroup`
handles the waiting, and channels handle both.

**Waiting: `sync.WaitGroup`**. It counts unfinished goroutines. `wg.Go(f)` (Go 1.25) does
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
copy (`go vet`: `passes lock by value`). Both mistakes have the same root. An `Add` inside the goroutine
may run after `Wait` has already seen a count of zero and returned. A copied `WaitGroup` is a separate
counter, so `Done` on the copy never reaches the one `main` waits on, and the program dies with a
deadlock in `[sync.WaitGroup.Wait]`. `wg.Go` makes both mistakes impossible, which is why it's the form
to use. And never "wait" with `time.Sleep`: it guesses how long the work takes, guesses too short on a
busy machine, and wastes time on a quiet one.

**Channels**. `make(chan T)` is *unbuffered*: a send waits for a receiver and a receive
waits for a sender, so each transfer is a handover that also synchronises the two goroutines.
`make(chan T, n)` is *buffered*: sends don't wait while there is room, receives don't wait while there
are values. `ch <- v` sends, `v := <-ch` receives, and `len`/`cap` report the buffer.

`close(ch)` says "no more values". Receivers get the values already buffered, then the zero value at
once, forever. `v, ok := <-ch` has `ok == false` only when the channel is closed *and* empty, and
`for v := range ch` stops there:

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

A goroutine often has to wait for more than one thing: a result *or* a timeout, a job *or* a stop
signal. A plain receive waits on one channel, and while it waits it can't notice anything else.
`select` is how you wait on several at once.

`select` waits on several channel operations and runs one that can proceed. The commonest
use is a timeout. With a `default` case it never blocks. When several cases are ready it picks one *at
random*, and source order gives no priority. The random choice is deliberate: it keeps one busy channel
from starving the others.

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

**The nil-channel trick**. A nil channel is never ready, so setting a channel variable to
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
for work, one for a ticker or timeout, and one for `ctx.Done()`. Be careful with `default` there. A
`select` with a `default` case never waits, so a loop around it runs flat out and keeps a CPU core at
100% while doing nothing useful. A for-select loop should block until one of its cases is ready.

## 4. Context

Sooner or later, concurrent work has to stop early: the user pressed Ctrl-C, the client hung up, a
deadline passed, or another goroutine already found the answer. Since nothing can stop a goroutine from
outside (section 1), Go gives you one standard way to *ask* it to stop, and the packages you'll use for
HTTP and databases understand it.

A goroutine must *notice* that it should stop. The basic signal is a done channel: a `chan struct{}`
that's never sent on, only closed. Every receiver sees a close, so one `close(done)` stops any number of
goroutines. `context.Context` packages that idea with a reason and a deadline:

| You write | You get |
|-----------|---------|
| `ctx, cancel := context.WithCancel(parent)` | `ctx.Done()` closes when you call `cancel()`; `ctx.Err()` is `context.Canceled` |
| `context.WithTimeout(parent, d)` / `WithDeadline(parent, t)` | also cancels itself when time runs out; `Err()` is `context.DeadlineExceeded` |
| `signal.NotifyContext(ctx, os.Interrupt)` | cancelled on Ctrl-C: the standard way to stop a CLI or server cleanly |
| `context.WithValue(parent, key, v)` | request-scoped data (a request ID), never optional parameters |

Cancelling a parent cancels every context derived from it, so a server cancels all the work of a request
whose client went away. The conventions, which the standard library and most Go code follow:
- A function that may block takes `ctx context.Context` as its **first** parameter. Anyone reading the
  signature can then see that the call may wait and can be cancelled.
- Always call the `cancel` you get back, usually `defer cancel()`. Until it runs (or the deadline
  passes), the context holds on to resources such as its timer and its place among the parent's
  children. That is the leak `go vet` warns about when you discard one:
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

Wrap `ctx.Err()` with `%w` so callers can still test it with `errors.Is`, as in unit 5.

## 5. Channels in detail and concurrency patterns

Most channel panics come from not knowing what an operation does on a nil or closed channel, and most
leaks come from a goroutine that nobody arranged to stop. This section gives you the table that settles
the first and the patterns that avoid the second.

**The three states of a channel.** Learn this table. Every channel panic and most hangs in this unit
come from one of its cells:

| Operation | nil channel | open channel | closed channel |
|-----------|-------------|--------------|----------------|
| `ch <- v` | blocks forever | waits for a receiver or room | **panic**: `send on closed channel` |
| `<-ch` | blocks forever | waits for a value | buffered values, then the zero value at once |
| `close(ch)` | **panic**: `close of nil channel` | closes it | **panic**: `close of closed channel` |

**Direction in the type**. `chan<- T` may only send and `<-chan T` may only receive. A
`chan T` converts to either, so the compiler checks that each side uses it one way. Sending on a
receive-only channel fails to compile with `invalid operation: cannot send to receive-only channel`.
**The sender closes.** Only the sender knows when there are no more values, and if a receiver closed
the channel while a sender was still running, that sender's next send would panic. Closing is a signal
to receivers, never clean-up: an unclosed channel is garbage-collected like anything else. With several
senders, a separate goroutine closes the channel after a `WaitGroup` says all of them are done.

**Deadlock**. If every goroutine is blocked, the runtime stops the program:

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

This is one of the kinder failures, because the trace names the exact line that blocked. The bracket
says what the goroutine was waiting for. The detector fires only when *all* goroutines are stuck. In a
server, a stuck goroutine leaks silently instead (unit 8). Under `go test` it rarely fires: the
test's own timeout timer is still pending, so the runtime can't call it a deadlock, and the test hangs
until the timeout (10 minutes by default) ends it with `panic: test timed out after …` and a list of
every goroutine and what it's blocked on. While you work on concurrent code, pass a short `-timeout`,
such as `-timeout 30s`.

**Patterns**. Two rules make them safe: whoever starts a goroutine arranges for it to end,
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
generator and can't leak.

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

## If you get stuck

| What you see | What it usually means | Where to look |
|--------------|-----------------------|---------------|
| `fatal error: all goroutines are asleep - deadlock!` with `[chan send]` or `[chan receive]` | Every goroutine is waiting on a channel. `[chan send]`: nobody is left to receive. `[chan receive]` after a `for v := range ch` printed every value: nobody closed `ch`, so the loop waits for more. | Section 2, Channels; section 5, Deadlock and The sender closes |
| The same fatal error with `[sync.WaitGroup.Wait]` | `Wait` is waiting for a `Done` that never comes, often because the `WaitGroup` was passed by value. `go vet` reports that as `passes lock by value`. Use `wg.Go`. | Section 2, Waiting |
| `panic: send on closed channel` or `panic: close of closed channel` | A goroutine other than the only sender closed the channel, or two goroutines closed it. With several senders, one goroutine closes it after `wg.Wait()`. | Section 5, the three states and The sender closes |
| The program prints less than you expected, or nothing, and exits with no error | `main` returned before the goroutines finished, which stops them all. Wait for them, or receive every result. | Section 1, The go statement |
| `WARNING: DATA RACE`, or a test fails with `race detected during execution of test` | Two goroutines used one variable, at least one writing, with nothing ordering them: a shared counter, or `append` to one slice. Give each goroutine its own slot, or send results on a channel. | Section 2, Waiting; unit 8, section 2 |
| `runtime.NumGoroutine()` is higher after the work than before | A goroutine is still blocked, usually on a send that nobody will receive now that the consumer has stopped. | Section 5, Pipeline and First response wins |
| A test hangs, then `panic: test timed out after …` | A deadlock inside a test, which the runtime doesn't report there. In the goroutine list under the panic, find the goroutine whose stack names your file: the bracket says what it waits for. | Section 5, Deadlock |
| `panic: deadlock: main bubble goroutine has exited but blocked goroutines remain` | A `synctest` test returned while a goroutine it started was still blocked. Stop it (cancel its context or close its input) and let it finish before the test function returns. | Section 4; unit 6's notes on `testing/synctest` |

Still stuck? Reread the section the table points to, then the matching reading above: Go 101's channel
article collects every channel rule in one place. In the VS Code panel, `/hint` followed by the task
name gives you one hint at a time, never the answer.

## Check yourself

1. A program starts 10 goroutines that print, then returns from `main`. How many lines print, and how do you guarantee all 10?
2. Why does `lookup` above use a buffer of 1? What happens without it when the timeout wins?
3. What does `v, ok := <-ch` give for a closed channel that still has one buffered value? And after that?
4. Two cases in a `select` are both ready. Which one runs?
5. A pipeline consumer reads 3 values and returns. What leaks, and what is the fix?
6. Who should call `close` on a channel with three senders, and when?

<details><summary>Answers</summary>

1. Anything from 0 to 10, because `main` returning stops them. Use a `sync.WaitGroup` (`wg.Go` and `wg.Wait`) or collect 10 values from a channel. (Section 1, The go statement, and section 2, Waiting.)
2. So the goroutine can send its answer and exit even when nobody receives. Without the buffer it blocks forever on the send: a goroutine leak. (Section 3, Select.)
3. The buffered value with `ok == true`. After that, the zero value with `ok == false`, at once, every time. (Section 2, Channels.)
4. One chosen at random. Source order gives no priority. (Section 3, Select.)
5. Every stage goroutine blocked on its next send. Cancel a context on the way out and make each send a `select` with `ctx.Done()`. (Section 5, Pipeline.)
6. A separate goroutine that waits on a `WaitGroup` covering the three senders, then closes. Never a receiver, and never one sender while others still send. (Section 5, The sender closes.)

</details>
