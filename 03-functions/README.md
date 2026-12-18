# Unit 3 · Functions: practice

> Notes: [NOTES.md](NOTES.md)

Run every command from the workbook root. Make each built-in panic once (index, nil map, nil pointer,
divide by zero) and read its stack trace.

Work through the page in order. Each drill practises one idea: d1 variadic parameters and what they share,
d2 closures, d3 recursion, d4 `recover`. Lab 3 and Exercise 4 combine them, and Hog comes last because it
needs all of them. Every Build task from here on needs a test, so run `go test` on the task folder before
you save, not only `go run`. A mark under 7 comes with a short "Fix next" list: fix those points, save, and
the task is marked again.

## 1. Predict → `answers.md`

Many of these items turn on *when* something happens: when a deferred call runs, when its arguments are
read, when a closure reads a variable. A wrong guess here is cheap to fix; the same mistake buried in Hog is
much harder to find. Write `03-functions/answers.md`: your prediction first, then what actually happened.

- **P1.** `func f() (x int) { defer func() { x *= 2 }(); x = 1; return x + 1 }`. What does `f()` return?
- **P2.** `i := 1; defer fmt.Println(i); i = 2`. What is printed when the function returns?
- **P3.**
  ```go
  var fs []func()
  for i := range 3 {
      fs = append(fs, func() { fmt.Print(i) })
  }
  for _, f := range fs {
      f()
  }
  ```
- **P4.** `func grow(s []int) { s = append(s, 4) }`. After `s := make([]int, 3, 10); grow(s)`, what do `len(s)` and `s[:4]` show?
- **P5.** `a, b := counter(), counter(); a(); a(); fmt.Println(a(), b())`, with `counter` from the notes.
- **P6.** `main` starts with `if r := recover(); r != nil { fmt.Println("recovered") }`, then calls `panic("boom")`. What happens?
- **P7.** What does `for i := range 3 { defer fmt.Print(i) }; fmt.Print("go ")` print at the end of `main`? *Hint:* when do deferred calls run, in what order, and when is `i` evaluated?
- **P8.** What does `func f() (n int) { defer func() { n++ }(); return 10 }` return? *Hint:* when does the deferred closure run relative to the assignment made by `return`?
- **P9.** Write `average(nums ...float64) (float64, error)`, which returns an error for no arguments, and call it with a slice `xs`. *Hint:* `len(nums)`, and `xs...` at the call.
- **P10.** After `func reset(s []int) { s = nil }` and `reset(data)`, is `data` nil? *Hint:* what does the parameter hold, a copy or the caller's variable?
- **P11.** Write `makeAdder(n int) func(int) int` so that `makeAdder(5)(10)` is 15.

## 2. Break it → `_break/<name>/main.go`

Half of these fail at run time, not at compile time, so reading a stack trace is the skill they practise:
find the first frame in your own file, and you've found the line. Paste the exact message for each into
`answers.md`. For panics, name the `file:line` the trace points to.

| Name | Make this happen |
|------|------------------|
| `missing-return` | A function with a result whose `if … else if` has no final `else` and no final `return` |
| `nil-func-call` | `var f func(); f()` (run time) |
| `divide-by-zero` | Integer division by a variable that holds 0 (run time) |
| `recover-not-deferred` | Call `recover()` directly, then `panic`. The program still crashes; paste what it prints |
| `recursive-literal` | `fib := func(n int) int { … return fib(n-1) + fib(n-2) }` |
| `func-compare` | `f, g := strings.ToUpper, strings.ToLower; fmt.Println(f == g)` |

## 3. Build (marked)

**From this unit on, every drill needs a `_test.go` file with a table-driven test.** Use the shape in unit 0's notes.

### d1-stats: summary statistics

Folder: `03-functions/d1-stats/`

```
$ go run ./03-functions/d1-stats 3 1 4 1 5 9 2 6
n=8 min=1 max=9 mean=3.875 median=3.5
$ go run ./03-functions/d1-stats
stats: no numbers                                  (standard error, status 2)
```

Write `minMax(nums ...float64) (lo, hi float64, err error)`, `mean(nums ...float64) (float64, error)` and `median(nums ...float64) (float64, error)`.

**Done when:**
- [ ] The output matches the sample above.
- [ ] Every function returns an error for no input, and none of them prints.
- [ ] `median(xs...)` doesn't reorder the caller's slice, and a test proves it.
- [ ] A bad argument names itself in the error: `stats: bad number "x"`.
- [ ] `stats_test.go` covers odd and even counts and the empty case.

**Explain** (comment at the top of main.go): When you call `median(xs...)`, does `median` get a copy of the numbers? What did you do about it?

**If you get stuck:** Variadic parameters, in section 1 of the notes, says what `nums` is inside the
function. A median needs its numbers in order, so check what that does to the caller's slice before you
write the test the Done-when asks for. Parse every argument before you compute anything, so a bad number is
reported before any output. Standard error and exit codes are in unit 1's section 4, Formatted and file I/O.

### d2-middleware: wrapping functions

Folder: `03-functions/d2-middleware/`

This is the pattern every Go HTTP server uses, on plain strings:

```go
type Handler func(string) string
type Middleware func(Handler) Handler
```

Write:
- `trim`, which trims the input before calling the next handler
- `withPrefix(p string) Middleware`, which adds `p` to the result
- `counter() (Middleware, func() int)`: middleware that counts calls, plus a function that reads the count
- `chain(h Handler, ms ...Middleware) Handler`, where the first middleware listed runs first (outermost)

```go
count, calls := counter()
h := chain(strings.ToUpper, count, trim, withPrefix(">> "))
fmt.Println(h("  hello "))  // >> HELLO
fmt.Println(calls())        // 1
```

**Done when:**
- [ ] The example above prints what's shown.
- [ ] A test proves the order: two middlewares that append markers show that the first listed runs first.
- [ ] The counter uses a closure, with no package-level variables.
- [ ] Tests pass with `go test ./03-functions/d2-middleware`.

**Explain:** Which variable does the counter's closure capture, and where does it live after `counter()` returns?

**If you get stuck:** a `Middleware` takes the next `Handler` and returns a new one that does its work
before or after calling `next`; `shout` in section 2 of the notes, Higher-order functions, is a complete
example. The usual trap in `chain` is order: wrapping in the order you range over `ms` leaves the *last*
one outermost, so work out on paper which way your loop should go. For `counter`, look again at the
`counter` example under Closures.

### d3-memo: recursion and memoising

Folder: `03-functions/d3-memo/`

Write three Fibonacci functions: `fibNaive(n int) int` (plain recursion), `newFibMemo() func(int) int` (recursion through a map held in a closure) and `fibIter(n int) (int, error)`.

```
$ go run ./03-functions/d3-memo 40
naive: 102334155 in 412ms
memo:  102334155 in 9µs
iter:  102334155
```

Your timings will differ. The gap between naive and memo is what matters.

**Done when:**
- [ ] A test checks that all three agree for n = 0 to 30.
- [ ] The memoised version calls itself through the memo, so `fib(40)` is fast.
- [ ] `fibIter` returns an error for n < 0 and for n > 92 (the largest `int` result) instead of wrapping silently.
- [ ] Timings use `time.Now` and `time.Since`.

**Explain:** Why do you need `var fib func(int) int` on its own line before assigning the function literal?

**If you get stuck:** section 3 of the notes, Recursion, covers a function literal that calls itself. The
memo only helps if the recursive calls go back through it; if `fib(40)` is still slow, check what your
literal calls. For `fibIter`, reject out-of-range `n` before the loop rather than trying to detect overflow
inside it.

### d4-safe-run: turn panics into errors

Folder: `03-functions/d4-safe-run/`

Write `safeRun(name string, task func()) (err error)`, which runs `task` and turns any panic into an error. In `main`, run five tasks: one that works, an integer divide by zero, a write to a nil map, an index out of range, and `panic(errBoom)`, where `errBoom` is a sentinel error.

```
ok:      done
divide:  task "divide": runtime error: integer divide by zero
nil-map: task "nil-map": assignment to entry in nil map
index:   task "index": runtime error: index out of range [5] with length 3
boom:    task "boom": boom
4 of 5 tasks failed
```

**Done when:**
- [ ] The program never crashes, and each failure is reported once.
- [ ] When the panic value is an `error`, it's wrapped with `%w`, so `errors.Is(err, errBoom)` is true, and a test checks it.
- [ ] A table-driven test covers every task.

**Explain:** Why does `recover` only work inside a deferred function?

**If you get stuck:** `safeDivide` in section 1 of the notes, panic and recover, has the shape: a deferred
closure that sets the named result `err`. The trap is `%w`: it needs an `error`, but the recovered value has
type `any`. A comma-ok type assertion tells you which you have; it's in unit 4's section 3, Type
assertions, and you can read that part now.

### lab3-outline: Functions, Closures and Recursion (GO7 Lab 3)

Folder: `03-functions/lab3-outline/`

**Part A: an outline tree.** Read an indented outline (2 spaces per level) from standard input, build a tree, and print it numbered. Save this as `playground/outline.txt`:

```
Shop
  Orders
    Create order
    Cancel order
  Billing
    Invoices
      Send reminder
    Refunds
Support
  Tickets
```

```
$ go run ./03-functions/lab3-outline < playground/outline.txt
1 Shop
  1.1 Orders
    1.1.1 Create order
    1.1.2 Cancel order
  1.2 Billing
    1.2.1 Invoices
      1.2.1.1 Send reminder
    1.2.2 Refunds
2 Support
  2.1 Tickets
nodes: 10, leaves: 5, depth: 4

$ printf 'A\n      B\n' | go run ./03-functions/lab3-outline
line 2: indented too far
$ printf 'A\n   B\n' | go run ./03-functions/lab3-outline
line 2: indentation must be a multiple of 2
```

(Errors go to stderr and exit with status 1.)

**Part B: an HTML walk.** With the argument `html`, read an HTML page from stdin and report its words, images and link targets. First run `go get golang.org/x/net/html` from the workbook root. Save this as `playground/page.html`:

```html
<html><head><title>Go shop</title></head>
<body>
<h1>Go shop</h1>
<p>Pens and <b>ink</b> today. See <a href="/pens">pens</a> or <a href="/ink">ink</a> now</p>
<img src="pen.png" alt="a pen"><img src="ink.png">
</body></html>
```

```
$ go run ./03-functions/lab3-outline html < playground/page.html
words: 13, images: 2, links: /pens /ink
```

**Done when:**
- [ ] Both outputs and both error messages match the samples.
- [ ] `type Node struct { Name string; Kids []*Node }`. Printing uses **one** recursive `walk(nodes []*Node, path []int, visit func(n *Node, path []int))`, and the counts come from closures passed to that same `walk`. No package-level variables.
- [ ] The numbering path is built safely. Appending to `path` in one branch must not overwrite a sibling's path (think back to unit 2, `a[i:j:j]`), and a test with two siblings that both have children proves it.
- [ ] Part B is a recursive function over `*html.Node` (`FirstChild`/`NextSibling`); links are collected from `<a href>` attributes in document order.
- [ ] `outline_test.go` tests the parser (the good outline, both errors) and the counts.

**Explain:** In `walk`, why is it dangerous to write `append(path, i+1)` and pass the result to two different children? What does a full slice expression change?

**If you get stuck:** build and test the parser before you print anything. A line's indentation gives its
depth, and its parent is the most recent node one level up. Printing is the visitor walk from section 3 of
the notes, Tree recursion; if two siblings' children show the same number, reread unit 2's section 2,
Slices in detail. For Part B, start from the HTML walk in section 3 and read the `href` from the node's
`Attr` slice.

### ex4-calculator: Safe Calculator

Folder: `03-functions/ex4-calculator/`

Read calculations from standard input, one per line, and print each line with its result or an error.
Bad input must never crash the program. A line has three parts separated by spaces: an integer, an
operator and an integer. The operators are `+ - * / %` on `int`, `^` for a power with a non-negative
exponent, and `dig`, where `a dig b` is digit number `b` of `a`, counting from 0 on the left. Save this
as `playground/calc.txt`:

```
12 / 4
7 % 0
2 ^ 10
3 x 4
12 / four
1234 dig 2
1234 dig 9
2 ^ -1
6 * 7
1 +
```

```
$ go run ./03-functions/ex4-calculator < playground/calc.txt
12 / 4       = 3
7 % 0        error: division by zero
2 ^ 10       = 1024
3 x 4        error: unknown operator "x"
12 / four    error: bad number: strconv.Atoi: parsing "four": invalid syntax
1234 dig 2   = 3
1234 dig 9   error: dig panicked: runtime error: index out of range [9] with length 4
2 ^ -1       error: negative exponent -1
6 * 7        = 42
1 +          error: want: number operator number, got 2 fields
```

**Done when:**
- [ ] Each input line is `int operator int`. Blank lines are skipped, and every other line prints its result or `error: …`, never crashing. The ten-line sample run above matches exactly.
- [ ] Operators `+ - * / % ^ dig` are function values of one type, `func(a, b int) (int, error)`, in a `map[string]…`. Short ones are literals; `power` and `digit` are named functions used as values.
- [ ] Division or remainder by zero, a negative exponent, an unknown operator, a bad number and the wrong number of fields each return an error.
- [ ] `dig` doesn't check its index. A deferred closure in `evaluate` recovers the panic into the named result `err`, so the line prints `error: dig panicked: …`.
- [ ] `evaluate_test.go` covers every operator and every error case, including the recovered panic.

**Explain:** `evaluate` recovers panics, but the operations return errors for division by zero instead of letting it panic. Why is that the right split?

**If you get stuck:** the dispatch table in section 2 of the notes, Functions are values, is the shape: look
the operator up with comma-ok and report an unknown one as an error. Split the line into fields and check
how many there are before you parse any number. If the `dig` line still crashes the program, `recover` is
usually not being called directly by a deferred closure in `evaluate` (section 1, panic and recover).

### p1-hog: Hog in Go (GO7 Project 1)

Folder: `03-functions/p1-hog/`

Hog is a two-player dice race of the Pig family, with this course's house rules:

1. Players 0 and 1 alternate turns, and player 0 starts. A player who has **100 or more** at the end of their turn wins at once.
2. A turn is a series of rolls of one six-sided die. The **first roll of a turn is compulsory**. After each later roll, the player's strategy decides whether to roll again or hold.
3. **Hogwash:** rolling a 1 ends the turn and scores 0 for the turn.
4. Rolling 2–6 adds the face to the turn total. **Tusk:** if the face equals the previous roll *in the same turn*, it counts double (a 4 after a 4 adds 8).
5. **Full trough:** when the turn total reaches 25 or more, the turn ends at once and banks exactly 25.
6. Holding banks the turn total.

The types are fixed:

```go
type Dice func() int                                    // one roll, 1–6
type Strategy func(score, opponent, turnTotal int) bool // true: roll again
```

Build it in four stages, and get each one's tests passing before the next. Keep the rules in `hog.go` and the command line in `main.go`.

**Stage 1: a turn.** `takeTurn(roll Dice, s Strategy, score, opponent int) int` returns the points banked. Write `fixedDice(rolls ...int) Dice`, which replays its rolls in a loop.

**Done when:**
- [ ] `hog_test.go` has a table test with at least these cases (`always` rolls whenever asked):

  | Dice | Strategy | Banked |
  |------|----------|--------|
  | `fixedDice(5, 1)` | `always` | 0 |
  | `fixedDice(4, 4, 3)` | `holdAt(15)` | 15 |
  | `fixedDice(6, 6, 6)` | `holdAt(100)` | 25 |
  | `fixedDice(2)` | `holdAt(0)` | 2 |
  | `fixedDice(3, 1)` | `holdAt(3)` | 3 |

- [ ] The strategy is never asked before the first roll, and never after the turn has ended.

**If you get stuck:** `fixedDice` and `holdAt` are written out in section 4 of the notes. Most failing rows
come from the order of the checks inside the turn: roll, apply the rules for that face, and only ask the
strategy if the turn is still going. Run the tests with `-v` and work the first failing row by hand.

**Stage 2: a game.** `play(s0, s1 Strategy, roll Dice) (winner int, scores [2]int)`. Both players share one `Dice`.

**Done when:**
- [ ] `play(holdAt(20), holdAt(20), fixedDice(6))` returns `0 [100 75]`.
- [ ] `play(holdAt(1), holdAt(1), fixedDice(2, 1))` returns `0 [100 0]`.
- [ ] `goal` (100) and the trough cap (25) are named constants. No magic numbers in the rules.

**If you get stuck:** both players draw from one `Dice`, so the second expected result only comes out if
every turn takes its rolls from the same sequence. Work the first few turns on paper and compare them with
the scores your `play` reaches; the first turn that differs shows the bug.

**Stage 3: strategies and a simulator.**
- `holdAt(n int) Strategy`
- `catchUp(base int) Strategy`: hold at `base` normally, but at `base+10` while behind by 20 or more
- `finishLine`: hold as soon as the turn would win, otherwise behave like `holdAt(20)`
- `best`: your own design
- `winRate(s0, s1 Strategy, games int, seed uint64) float64`: plays `games` games with dice from `rand.New(rand.NewPCG(seed, seed))` (`math/rand/v2`), alternates which strategy starts, and returns `s0`'s share of wins

**Done when:**
- [ ] With 20,000 games, `winRate(holdAt(20), holdAt(20), …)` is between 0.48 and 0.52 for seeds 1, 7 and 42. If it's outside that range, the starts aren't alternating.
- [ ] `winRate(holdAt(10), holdAt(20), …)` is below 0.40 for the same seeds.
- [ ] `best` beats `holdAt(20)` with a win rate of at least 0.53 on all three seeds. A comment says why it works.
- [ ] Every strategy is a closure or a plain function of type `Strategy`; none reads global state.

**If you get stuck:** each strategy with a setting is a function that returns a `Strategy` closure, like
`holdAt` in section 4 of the notes; it's the configured-function shape from section 2, Higher-order
functions. In `winRate`, the usual bug is counting wins
after a swap: when `s0` plays as player 1, its win is `winner == 1`. For `best`, try one idea at a time and
let `winRate` decide (section 4, Measure, don't guess).

**Stage 4: the command line.**

```
$ go run ./03-functions/p1-hog sim 20000
strategy       vs holdAt(20)
holdAt(10)     0.33
…
best           0.54
$ go run ./03-functions/p1-hog play
```

`sim [games]` prints the table for every strategy (default 20,000 games, seed 7). `play` pits you against `best`: before each optional roll it prints both scores and the turn total and reads `r` or `h`. End of input means hold.

**Done when:**
- [ ] The human player is a `Strategy` closure over a `bufio.Scanner`, and `play` is called exactly as in the tests.
- [ ] In `play` mode every roll is printed by a `Dice` that wraps the real one (decoration with a closure), not by code inside `takeTurn`.
- [ ] Bad arguments print a usage line to stderr and exit with status 2.
- [ ] `gofmt`, `go vet`, `staticcheck` and `go test ./03-functions/p1-hog` are clean.

**Explain:** Your tests never use real randomness, yet the game does. Which design decision made that possible, and what would the tests look like without it?

**If you get stuck:** the human player and the printing die are both described in section 4 of the notes,
Make the outside world a parameter. For the human, `Scan` returning false is end of input, which the rules
treat as hold. For bad arguments, unit 1's section 4, Formatted and file I/O, says which exit status means
bad usage.

**Stretch (optional):** add a third rule of your own design. Re-run `sim` and report which strategy wins now, and why.
