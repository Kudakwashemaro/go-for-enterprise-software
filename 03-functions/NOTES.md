# Unit 3 · Functions

> After this unit you can write functions with several results and variadic parameters, predict exactly
> what a call copies, use `defer` for cleanup and error context, turn panics into errors at a boundary, build
> closures and higher-order functions, walk trees recursively, and design a small program around function
> values.

| | |
|-|-|
| **GO7 topics** | Functions, parameters and defer · Closures and higher-order functions · Recursion and tree recursion · Program design: Hog in Go |
| **Crash course** | Section 6, pp. 87–99; p. 70 (defer basics) |
| **Spec** | Function declarations; Function types; Function literals; Calls; Passing arguments to `...` parameters; Return statements; Defer statements; Handling panics; Run-time panics |
| **Practice** | [README.md](README.md): 4 drills, Lab 3, Exercise 4, Project 1 (Hog) |

## Watch

| | Video | Who | Length |
|-|-------|-----|--------|
| ★ | [Go Class 08: Functions, Parameters & Defer](https://www.youtube.com/watch?v=wj0hUjRHkPs) | Matt Holiday | 34:09 |
| ★ | [Go Class 09: Closures](https://www.youtube.com/watch?v=US3TGA-Dpqo) | Matt Holiday | 27:51 |
| ★ | [Go Class 11: Homework #2](https://www.youtube.com/watch?v=CR4OYGxaie8) (a recursive HTML tree walk) | Matt Holiday | 22:59 |
| ★ | [Simplicity is Complicated](https://www.youtube.com/watch?v=rFejpH_tAHM) | Rob Pike | 23:12 |
| | [Ways To Do Things](https://www.youtube.com/watch?v=LHe1Cb_Ud_M) | Peter Bourgon | 31:00 |

## Read

- Crash course p. 70 (defer basics) and pp. 87–99 (Section 6); p. 101 has its practice questions.
- [Go by Example: Functions](https://gobyexample.com/functions), [Multiple return values](https://gobyexample.com/multiple-return-values), [Variadic functions](https://gobyexample.com/variadic-functions), [Closures](https://gobyexample.com/closures), [Recursion](https://gobyexample.com/recursion), [Defer](https://gobyexample.com/defer), [Panic](https://gobyexample.com/panic) and [Recover](https://gobyexample.com/recover): one short program each.
- [Defer, Panic, and Recover](https://go.dev/blog/defer-panic-and-recover): the three rules of `defer`, from the Go blog.
- [Codewalk: First-class functions in Go](https://go.dev/doc/codewalk/functions/): a dice game built from function values. Read it before Project 1.
- [Effective Go](https://go.dev/doc/effective_go): the Functions section (multiple returns, named results, `defer`) and, for Hog, the whole document's sense of style.
- [100 Go Mistakes: Functions and methods](https://100go.co/#functions-and-methods): named results (#43–#44) and how `defer` evaluates arguments (#47).
- [package golang.org/x/net/html](https://pkg.go.dev/golang.org/x/net/html): the HTML parser used for the tree walk.

## 1. Functions, parameters and defer

**Declarations** (PDF p. 87). The form is `func name(params) results { body }`. Types come after names,
`a, b int` shares a type, and several results go in parentheses. The caller takes them with `q, r :=` and
drops one with `_`. There is no overloading and there are no default parameter values. A function with
results must end in a *terminating statement*. An `if … else if` without a final `else` doesn't count, so
the compiler reports `missing return` even when you can see every case returns (PDF p. 88).

**Named results** (PDF p. 88) are local variables that start at zero, and a bare `return` returns them. Name
results to document them (`lo, hi int`), but return explicitly in anything longer than a few lines (PDF
p. 89). Named results are *required* when a deferred function must change a result (below).

**Variadic parameters** (PDF p. 89). The last parameter may be `...T`, which is a `[]T` inside the function.
`f()` passes nil. `f(xs...)` passes your slice itself, with the same backing array, so the function can
change your elements (PDF p. 90).

```go
// Multiple results, named results, and variadic parameters.
package main

import (
	"fmt"
	"strings"
)

// splitPair names its results to document them, but returns explicitly.
func splitPair(s string) (key, value string, ok bool) {
	key, value, ok = strings.Cut(s, "=")
	if !ok {
		return "", "", false
	}
	return strings.TrimSpace(key), strings.TrimSpace(value), true
}

func sum(nums ...int) int { // inside, nums is a []int
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func main() {
	fmt.Println(splitPair("port = 8080"))
	xs := []int{4, 5, 6}
	fmt.Println(sum(), sum(1, 2, 3), sum(xs...)) // xs... passes the slice itself
}
```

Output:
```
port 8080 true
0 6 15
```

**Arguments are passed by value** (PDF p. 93–94). Each parameter is a new variable holding a copy. An `int` or
array is copied whole. A slice copies its header, so element writes show in the caller but an `append`
changes only the callee's header. A map shares its entries. To change a caller's variable of any type, pass a
pointer. That is why a function that grows a slice must return it, as `append` does.

```go
// fragment
func setSlice(s []int) { s[0] = 99 }        // header copied, array shared
func grow(s []int)     { s = append(s, 4) } // only the local header grows

s := []int{1, 2, 3}
setSlice(s)
grow(s)
fmt.Println(s, len(s)) // [99 2 3] 3
```

**defer** (PDF p. 70). `defer` schedules a call for when the surrounding function returns: by `return`, by
falling off the end, or by panicking. Deferred calls run last-in, first-out. The function and its arguments
are evaluated *at the `defer` statement*; only the call waits. A deferred closure reads variables when it
finally runs.

```go
// defer: last in, first out; arguments now, the call later.
package main

import "fmt"

func main() {
	for i := range 3 {
		defer fmt.Println("deferred", i)
	}
	x := 1
	defer fmt.Println("argument evaluated at defer time:", x)
	x = 2
	defer func() { fmt.Println("closure reads x when it runs:", x) }()
	x = 3
	fmt.Println("end of main")
}
```

Output:
```
end of main
closure reads x when it runs: 3
argument evaluated at defer time: 1
deferred 2
deferred 1
deferred 0
```

Three uses (PDF p. 94–96):

- **Cleanup on every path.** Check the error first, then defer the release:
  `f, err := os.Open(p); if err != nil { return err }; defer f.Close()`. Every later return closes `f`.
- **Changing named results.** `return x` first assigns the results, then deferred calls run, then the
  function returns. A deferred closure can therefore add context to *any* error the function returns, in one
  place:

```go
// A deferred closure can change named results after return sets them.
package main

import (
	"fmt"
	"os"
)

func readConfig(path string) (text string, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("readConfig %q: %w", path, err)
		}
	}()
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func main() {
	_, err := readConfig("/no/such.toml")
	fmt.Println(err)
}
```

Output:
```
readConfig "/no/such.toml": open /no/such.toml: no such file or directory
```

- **Not in a loop.** A `defer` belongs to the function, not the loop body. A thousand files opened in a loop
  stay open until the function returns. Move the body into its own function, a named one or
  `func() { … }()`, so each iteration's defers run at the end of that iteration (PDF p. 96).

**panic and recover** (PDF p. 96–99). A panic stops the current function, runs its deferred calls, then its
caller's, up the stack. If nothing recovers, the program prints the value and a stack trace and exits with
status 2. The runtime panics on index out of range, nil map writes, nil pointer dereferences, integer
division by zero and failed type assertions. **Read a trace from the top** (PDF p. 97): the first line says
what happened, `goroutine 1 [running]:` follows, then frames innermost-first, each a function and then a
`file:line`. The first frame in your own file is where to look.

`recover()` stops a panic only when a deferred function calls it *directly* (PDF p. 98). Called anywhere
else, including from a helper the deferred function calls, it returns nil and the panic carries on (PDF
p. 99). The one idiomatic use is turning a panic into an error at a boundary you own: a request handler, a
plugin call, a calculator line.

```go
// recover, called directly by a deferred function, stops a panic.
package main

import "fmt"

// safeDivide turns a run-time panic into an ordinary error.
func safeDivide(a, b int) (q int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	return a / b, nil
}

func main() {
	fmt.Println(safeDivide(10, 2))
	fmt.Println(safeDivide(1, 0))

	var marks []int
	i := 3
	defer func() { fmt.Println("main recovered:", recover()) }()
	fmt.Println(marks[i]) // index out of range
}
```

Output:
```
5 <nil>
0 recovered: runtime error: integer divide by zero
main recovered: runtime error: index out of range [3] with length 0
```

Panics are for bugs and impossible states, not for expected failures like a missing file or bad input.
Those are returned as `error` values (unit 5). A panic never crosses goroutines: `recover` works only in
the goroutine that panicked.

## 2. Closures and higher-order functions

**Functions are values** (PDF p. 90). A function type such as `func(int, int) int` describes every function
with that signature. Variables, parameters, results and map values can hold functions. The zero value is
nil, calling a nil function panics, and function values compare only with nil (PDF p. 91). A map from names
to functions is a compact dispatch table, and Exercise 4 is built on one.

```go
// Functions are values: store them, pass them, look them up.
package main

import "fmt"

type binOp func(a, b int) int // a named function type

func apply(op binOp, a, b int) int { return op(a, b) }

func mul(a, b int) int { return a * b }

func main() {
	ops := map[string]binOp{ // a dispatch table
		"+": func(a, b int) int { return a + b }, // a function literal
		"*": mul,                                 // a named function as a value
	}
	for _, sym := range []string{"+", "*", "^"} {
		op, ok := ops[sym]
		if !ok {
			fmt.Println("unknown operator", sym)
			continue
		}
		fmt.Println(5, sym, 3, "=", apply(op, 5, 3))
	}
	var f binOp
	fmt.Printf("%T %v\n", f, f == nil) // the zero value is nil
}
```

Output:
```
5 + 3 = 8
5 * 3 = 15
unknown operator ^
main.binOp true
```

**Closures** (PDF p. 91–92). A function literal may use the variables around it, and it *shares* them, not
copies of their values. It sees later changes, its own changes are seen outside, and the variables live as
long as the closure does. Each call to `counter` makes a new `n`, so two counters are independent. Since Go
1.22 every loop iteration has its own loop variable, so closures made in a loop capture different values.

```go
// A closure shares the variables it uses; each loop iteration has its own.
package main

import "fmt"

func counter() func() int {
	n := 0 // lives on after counter returns, as long as the closure does
	return func() int {
		n++
		return n
	}
}

func main() {
	a, b := counter(), counter()
	fmt.Println(a(), a(), a(), b())

	x := 1
	show := func() { fmt.Println("x is", x) }
	x = 2
	show() // reads x now, not when show was made

	var fs []func()
	for i := range 3 { // Go 1.22+: a new i per iteration
		fs = append(fs, func() { fmt.Print(i, " ") })
	}
	for _, f := range fs {
		f()
	}
	fmt.Println()
}
```

Output:
```
1 2 3 1
x is 2
0 1 2 
```

**Higher-order functions** take or return functions. You've already used them: `slices.SortFunc` takes the
ordering, and `strings.FieldsFunc` takes the separator test. Three shapes recur in real Go code:

1. **A predicate or callback parameter**: `filter(xs, keep func(string) bool)`.
2. **A function that returns a configured function**: `longerThan(3)` returns a predicate that remembers 3.
3. **Middleware**: a function from `Handler` to `Handler` that wraps behaviour around the next one. Every Go
   HTTP server is built this way (unit 11).

```go
// Higher-order functions: take functions, return functions.
package main

import (
	"fmt"
	"strings"
)

func filter(xs []string, keep func(string) bool) []string {
	var out []string
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}

func longerThan(n int) func(string) bool { // returns a configured predicate
	return func(s string) bool { return len(s) > n }
}

type Handler func(string) string

func shout(next Handler) Handler { // middleware: wraps a Handler
	return func(s string) string { return strings.ToUpper(next(s)) + "!" }
}

func main() {
	words := []string{"go", "gopher", "fmt", "closure"}
	fmt.Println(filter(words, longerThan(3)))
	fmt.Println(strings.FieldsFunc("a1b22c", func(r rune) bool { return r >= '0' && r <= '9' }))

	greet := func(name string) string { return "hello, " + name }
	fmt.Println(shout(greet)("ada"))
}
```

Output:
```
[gopher closure]
[a b c]
HELLO, ADA!
```

**Functional options** combine all three for configuration with sensible defaults. You'll see this pattern in
gRPC, the AWS SDK and most Go libraries:

```go
// fragment
type Option func(*Server)

func WithTimeout(d time.Duration) Option { return func(s *Server) { s.timeout = d } }

func NewServer(addr string, opts ...Option) *Server {
	s := &Server{addr: addr, timeout: 5 * time.Second} // defaults first
	for _, opt := range opts {
		opt(s)
	}
	return s
}

srv := NewServer(":8080", WithTimeout(time.Second)) // srv.timeout is 1s
```

## 3. Recursion and tree recursion

**Recursion** (PDF p. 92–93). A function may call itself, and it needs a base case. A function *literal* can't
refer to itself through `:=` in the same statement (`undefined: fib`), because a local name's scope starts
after its declaration. Declare first with `var fib func(int) int`, then assign. Goroutine stacks grow as
needed, so moderate depth is fine, but Go has no tail-call elimination: very deep linear recursion should be
a loop.

**Tree recursion** is where recursion pays. Trees are everywhere: file systems, JSON documents, HTML,
org charts, ASTs (unit 18). The shape is always the same: handle this node, then recurse into each child.
Pass a **visitor function** so one walk serves many jobs, such as printing, counting or searching. The
closure collects results without globals.

```go
// Tree recursion: a walk that calls itself on every child.
package main

import (
	"fmt"
	"strings"
)

type Node struct {
	Name string
	Kids []*Node
}

// walk calls visit on n and then on every node below it, depth first.
func walk(n *Node, depth int, visit func(n *Node, depth int)) {
	visit(n, depth)
	for _, k := range n.Kids {
		walk(k, depth+1, visit)
	}
}

func main() {
	root := &Node{"shop", []*Node{
		{"orders", []*Node{{"create", nil}, {"cancel", nil}}},
		{"billing", []*Node{{"invoice", nil}}},
	}}
	count, deepest := 0, 0
	walk(root, 0, func(n *Node, d int) {
		fmt.Println(strings.Repeat("  ", d) + n.Name)
		count++
		deepest = max(deepest, d)
	})
	fmt.Println(count, "nodes, depth", deepest)
}
```

Output:
```
shop
  orders
    create
    cancel
  billing
    invoice
6 nodes, depth 2
```

**An HTML tree walk.** `golang.org/x/net/html` parses a page into a tree of `*html.Node`, where children are
linked by `FirstChild`/`NextSibling`. Recursing returns the counts from each subtree, and the caller adds
them. This is the shape of MH-11's homework and of Lab 3 Part B. It needs the module, so run
`go get golang.org/x/net/html` from the workbook root first.

```go
// Walk an HTML parse tree recursively, counting words and images.
package main

import (
	"fmt"
	"strings"

	"golang.org/x/net/html"
)

func count(n *html.Node) (words, images int) {
	switch {
	case n.Type == html.TextNode:
		words += len(strings.Fields(n.Data))
	case n.Type == html.ElementNode && n.Data == "img":
		images++
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		w, i := count(c) // recurse into every child
		words, images = words+w, images+i
	}
	return words, images
}

func main() {
	page := `<html><body><h1>Go shop</h1><p>Pens and <b>ink</b> today</p><img src="a.png"><img src="b.png"></body></html>`
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(count(doc))
}
```

Output:
```
6 2
```

For directories, the standard library already has the walk: `filepath.WalkDir(root, fn)` calls your function
for every entry, and returning `filepath.SkipDir` prunes a branch. It's the visitor pattern again.

## 4. Program design: Hog in Go

Project 1 is a small game, Hog: two players race a die to 100 under a few house rules, and strategies decide
when to stop rolling. It is small enough to finish and big enough to need design. These are the habits it
practises, and they carry to every service you'll write.

**Keep the core pure.** Rules go in functions that take inputs and return results: no printing, no reading
stdin, no global state. `main` is a thin shell that parses arguments, calls the core and prints. Pure functions
are trivial to test.

**Make the outside world a parameter.** Randomness, time and input are what make programs hard to test.
Pass them in as function values, and tests pass fakes:

```go
// fragment: the shapes, not the game
type Dice func() int                                    // where rolls come from
type Strategy func(score, opponent, turnTotal int) bool // true: roll again

// fixedDice replays the given rolls in a loop: a deterministic Dice for tests.
func fixedDice(rolls ...int) Dice {
	i := 0
	return func() int {
		d := rolls[i%len(rolls)]
		i++
		return d
	}
}

// holdAt returns a strategy that keeps rolling until the turn total reaches n.
func holdAt(n int) Strategy {
	return func(score, opponent, turnTotal int) bool { return turnTotal < n }
}
```

A real game uses `func() int { return rng.IntN(6) + 1 }` with a seeded `math/rand/v2` generator. A test uses
`fixedDice(4, 4, 3)` and knows exactly what happens. A human player is just another `Strategy`, a closure
over a `bufio.Scanner` that asks "roll or hold?". A logging die is a `Dice` that wraps another and prints each
roll. Behaviour is assembled from small functions, not from a class hierarchy.

**Name the rules, not the mechanics.** Constants such as `goal = 100` and functions such as `takeTurn` and
`play`. A reader should find each rule in one place.

**Measure, don't guess.** Which strategy is better? Play 20,000 seeded games, alternate who starts, and
compare win rates. A fixed seed makes a run reproducible, and then you can reason about it.

**Simplicity is a feature** (Pike's talk). Hog needs no interfaces, no goroutines and no packages beyond one
folder. Reach for those when a problem asks for them, not before.

## Key points

- Results come after parameters. Several results are normal, with `(T, error)` the usual pair. There is no overloading and there are no defaults.
- `xs...` passes your slice itself. A variadic function can change your elements.
- Everything is passed by value. Slices share elements but not length, maps share entries, and pointers share the target.
- `defer` runs at function exit, LIFO. Arguments are evaluated at the `defer`. Deferred closures can rewrite named results.
- Don't `defer` inside a long loop. Wrap the body in a function.
- `recover` works only when called directly by a deferred function. Use it to turn panics into errors at a boundary you own.
- Closures share variables, not values. Since Go 1.22 each loop iteration has its own loop variable.
- Higher-order shapes: callbacks, configured functions, middleware, functional options.
- Tree recursion with a visitor function separates walking from what you do at each node.
- Design: pure core, thin `main`, outside world (dice, time, input) passed in as function values.

## Check yourself

1. What does `func f() (n int) { defer func() { n++ }(); return 10 }` return, and why?
2. A function receives `xs []int` and calls `xs = append(xs, 1)`. Under what condition does the caller's underlying array change, and does the caller's `len(xs)` ever change?
3. `defer fmt.Println(i)` runs with `i` = 1, then `i` becomes 2. What prints at function exit? What if the defer were `defer func() { fmt.Println(i) }()`?
4. Why does `fib := func(n int) int { … fib(n-1) … }` fail to compile, and what's the fix?
5. A deferred function calls a helper, and the helper calls `recover()`. Does the panic stop?
6. Why does Hog take its dice as a `func() int` parameter instead of calling `rand.IntN` inside `takeTurn`?

<details><summary>Answers</summary>

1. 11. `return 10` sets `n` to 10, then the deferred closure increments it, then `f` returns (PDF p. 101).
2. When `xs` has spare capacity, `append` writes into the shared array (past the caller's length). The caller's `len` never changes: it has its own header.
3. `1`, because the argument was evaluated at the `defer` statement. The closure version prints `2`, because it reads `i` when it runs.
4. The scope of `fib` begins after the declaration, so the literal can't see it. Declare first with `var fib func(int) int`, then assign.
5. No. `recover` must be called directly by the deferred function. From the helper it returns nil and the panic continues.
6. So tests can pass a deterministic `fixedDice(...)` and know the exact outcome. Randomness becomes an input, not a hidden dependency.

</details>
