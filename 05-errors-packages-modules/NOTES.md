# Unit 5 · Errors, Packages and Modules

> After this unit you can design the errors your code returns (sentinel, typed, wrapped, joined), split a
> program into packages with a deliberate API, manage modules and workspaces, and build versioned
> binaries for any platform.

| | |
|-|-|
| **GO7 topics** | Error handling · Packages and modules · Building programs and project layout |
| **Crash course** | p. 100 (errors intro), Section 8 pp. 130–135 (errors), Section 11 pp. 169–179 (packages, modules, initialization, os.Exit) |
| **Spec** | Errors; Run-time panics; Packages; Source file organization; Import declarations; Exported identifiers; Package initialization; Program initialization and execution |
| **Practice** | [README.md](README.md): 4 drills, Lab 5, Exercise 8 |

## Watch

| | Video | Who | Length |
|-|-------|-----|--------|
| ★ | [Go Class 32: Error Handling](https://www.youtube.com/watch?v=oIxXp0OgK_0) | Matt Holiday | 33:55 |
| ★ | [Go Class 40: Go Modules](https://www.youtube.com/watch?v=_N6BxmbLYBk) | Matt Holiday | 17:51 |
| ★ | [Go Class 41: Building Go Programs](https://www.youtube.com/watch?v=rXgUP_BNyaI) | Matt Holiday | 39:33 |
| ★ | [Don't Just Check Errors, Handle Them Gracefully](https://www.youtube.com/watch?v=lsBF58Q-DnY) | Dave Cheney | 22:13 |
| | [Handling Go Errors](https://www.youtube.com/watch?v=4WIhhzTTd0Y) | Marwan Sulaiman | 31:55 |
| | [How Do You Structure Your Go Apps](https://www.youtube.com/watch?v=oL6JBUk6tj0) | Kat Zień | 46:18 |

## Read

- Crash course p. 100, pp. 130–135 and pp. 169–179. Run `crash-course/examples/08-interfaces/` (errors-basics … must-panic) and `crash-course/examples/11-packages/`.
- [Go blog: Errors are values](https://go.dev/blog/errors-are-values): Rob Pike on programming *with* errors instead of around them.
- [Go blog: Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors): `%w`, `Is`, `As` and when to wrap.
- [Go blog: Error handling and Go](https://go.dev/blog/error-handling-and-go): the original conventions, still true.
- [LGWT: Error types](https://quii.gitbook.io/learn-go-with-tests/questions-and-answers/error-types): testing for typed errors.
- [Dave Cheney: Don't just check errors, handle them gracefully](https://dave.cheney.net/2016/04/27/dont-just-check-errors-handle-them-gracefully): sentinel vs typed vs opaque errors.
- [Go blog: Using Go Modules](https://go.dev/blog/using-go-modules) and the [Go Modules Reference](https://go.dev/ref/mod) for lookups.
- [Go blog: Package names](https://go.dev/blog/package-names): short, clear, no `util`.
- [Organizing a Go module](https://go.dev/doc/modules/layout): the official layouts for commands, libraries and servers.
- [Tutorial: Getting started with multi-module workspaces](https://go.dev/doc/tutorial/workspaces).
- [Go blog: Organizing Go code](https://go.dev/blog/organizing-go-code) and [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments): the review checklist Go teams use.

## 1. Error handling

**Errors are values** (PDF p. 100, 130). `error` is a predeclared interface with one method,
`Error() string`, and `nil` means "no error". The conventions every Go codebase follows:

- A function that can fail returns `error` as its **last** result. The other results mean something only
  when the error is `nil`.
- Check it **straight after** the call: `if err != nil { ... }`. Then handle it, or return it with context.
- Error strings start lower-case and have no final full stop, because they get chained:
  `parse age "abc": strconv.Atoi: parsing "abc": invalid syntax` reads as one message.
- `errors.New("…")` makes a fixed error, and `fmt.Errorf` a formatted one. With `%w` it also **wraps** the cause.

There are no exceptions for ordinary failures. Every place that can fail is visible on the page, which is
the point.

**Three kinds of errors** (Cheney), and how a caller inspects each:

| Kind | Looks like | Caller asks | Use when |
|------|-----------|-------------|----------|
| Sentinel | `var ErrNotFound = errors.New("not found")` | `errors.Is(err, ErrNotFound)` | callers branch on *which* failure (`io.EOF`, `sql.ErrNoRows`) |
| Typed | `type ParseError struct{ Line int; ... }` | `errors.As(err, &pe)` / `errors.AsType[*ParseError](err)` | callers need *details* (line, field, status) |
| Opaque | any error; callers only check `!= nil` | optionally "does it have `Timeout()`?" | the default: least coupling |

```go
package main

import (
	"errors"
	"fmt"
)

// ErrNotFound is a sentinel: callers compare against it with errors.Is.
var ErrNotFound = errors.New("not found")

// ValidationError is a typed error: callers read its fields via errors.As.
type ValidationError struct{ Field string }

func (e *ValidationError) Error() string { return "invalid " + e.Field }

func find(id int) error {
	if id < 0 {
		return &ValidationError{Field: "id"}
	}
	return fmt.Errorf("find user %d: %w", id, ErrNotFound) // %w wraps
}

func main() {
	err := fmt.Errorf("handle request: %w", find(42))
	fmt.Println(err)
	fmt.Println(err == ErrNotFound, errors.Is(err, ErrNotFound))

	err = fmt.Errorf("handle request: %w", find(-1))
	if ve, ok := errors.AsType[*ValidationError](err); ok { // Go 1.26
		fmt.Println("bad field:", ve.Field)
	}
	var ve *ValidationError
	fmt.Println(errors.As(err, &ve), ve.Field) // the older form
}
```

Output:
```
handle request: find user 42: not found
false true
bad field: id
true id
```

- `==` and `err.(*T)` only see the **outer** layer. `errors.Is`, `errors.As` and `errors.AsType` walk
  the whole chain (PDF p. 131–133).
- **`%w` or `%v`?** Wrap with `%w` when callers may need the cause; it becomes part of your API. Use
  `%v` to hide an internal detail you might change. `fmt.Errorf("x: %w", "text")`, with a non-error
  argument, compiles, but vet catches it.
- A typed error that carries a cause should have `Unwrap() error` (`return e.Err`) so the chain keeps
  going through it. A type may also define `Is(target error) bool` to match a sentinel on its own terms.
- A sentinel is still a *value*: two `errors.New("a")` calls give two different errors, and `errors.Is`
  between them is false.

**Opaque errors: assert behaviour, not type.** If callers only need to know "can I retry?", let the error
answer, and keep its type unexported:

```go
package main

import (
	"errors"
	"fmt"
)

// timeoutError is unexported: callers can't name the type, only ask what it does.
type timeoutError struct{ op string }

func (e timeoutError) Error() string { return e.op + ": timed out" }
func (e timeoutError) Timeout() bool { return true }

func fetch() error { return fmt.Errorf("fetch prices: %w", timeoutError{"dial"}) }

// isTimeout asserts behaviour, not type (Cheney's "opaque errors").
func isTimeout(err error) bool {
	var t interface{ Timeout() bool }
	return errors.As(err, &t) && t.Timeout()
}

func main() {
	err := fetch()
	fmt.Println(err, "| retry?", isTimeout(err))
}
```

Output:
```
fetch prices: dial: timed out | retry? true
```

`net.Error` uses this pattern: every network error answers `Timeout()`.

**errors.Join** (PDF p. 133) combines errors into one. Its message has one line per error, and `Is`/`As`
look inside each. It returns `nil` if every input is `nil`, which makes it the tool for validation:

```go
package main

import (
	"errors"
	"fmt"
)

var ErrRequired = errors.New("required")

type User struct {
	Name, Email string
	Age         int
}

func validate(u User) error {
	var errs []error
	if u.Name == "" {
		errs = append(errs, fmt.Errorf("name: %w", ErrRequired))
	}
	if u.Email == "" {
		errs = append(errs, fmt.Errorf("email: %w", ErrRequired))
	}
	if u.Age < 0 {
		errs = append(errs, fmt.Errorf("age %d: must not be negative", u.Age))
	}
	return errors.Join(errs...) // nil when errs is empty
}

func main() {
	err := validate(User{Age: -1})
	fmt.Println(err)
	fmt.Println(errors.Is(err, ErrRequired), validate(User{"Ann", "a@b.c", 30}) == nil)
}
```

Output:
```
name: required
email: required
age -1: must not be negative
true true
```

**Handle each error once.** At every level, do exactly one of these:

1. **Return it** with context: `fmt.Errorf("load config %s: %w", path, err)`. The context names what *this*
   function was doing, not what the callee already said.
2. **Handle it**: retry, use a default, or turn it into a user message or an HTTP status.
3. **Log it**, and only at the top (in `main`, or once per request), never "log and return". Logging and
   returning prints the same failure several times with less context each time.

**When to panic instead** (PDF p. 134). Panic only when the *program* is wrong, not the input. That
covers an impossible `default` in a switch over your own enum, and `MustX` helpers on values written in
the source (`regexp.MustCompile`, `template.Must`). A library should never let a panic cross its API.
Recover at boundaries such as one HTTP request (unit 3's `recover`), and return errors everywhere else.

## 2. Packages and modules

**A package is a directory** (PDF p. 169). All `.go` files in it share one `package` clause and see each
other's top-level names without imports. Three names are in play:

| Name | Example | Comes from |
|------|---------|------------|
| directory | `money/internal/round` | the file system |
| import path | `example.com/shop/money/internal/round` | module path from `go.mod` + directory |
| package name | `round` | the `package` clause: short, lower case, no underscores, usually the last path element |

Name packages for what they *provide* (`money`, `invoice`, `auth`), never `util`, `common` or
`models`. Callers write the package name every time, so `money.Parse` beats `money.ParseMoney`. Put a
doc comment (`// Package money ...`) above the clause in one file.

**Exported identifiers** (PDF p. 171). A name is exported if it starts with an upper-case letter and is
declared at package level, or is a field or method name. That one rule replaces `public` and `private`,
and the unit of privacy is the package. Unexported fields plus a constructor are how a package protects
its invariants. Using them from outside fails clearly:

```
cannot refer to unexported field cents in struct literal of type money.Amount
a.cents undefined (cannot refer to unexported field cents)
```

**Import declarations** (PDF p. 172–174):

| Form | Use for |
|------|---------|
| `import "strings"` | almost everything |
| `import str "strings"` | two packages with the same name, or a long one |
| `import . "math"` | almost never: it hides where names come from |
| `import _ "image/png"` | run a package's `init` for its side effects: image formats, database drivers, `net/http/pprof` |

The local name comes from the imported package's *clause*, not the path, so `math/rand/v2` is used as
`rand`. **Import cycles are illegal**:

```
package scratch/brk/cycle/a
	imports scratch/brk/cycle/b from a.go
	imports scratch/brk/cycle/a from b.go: import cycle not allowed
```

Break a cycle by moving what both need into a third package, or by making one side depend on an
interface it declares itself (unit 4's "the consumer owns the interface").

**internal/** (PDF p. 175–176). A package under `…/internal/…` can be imported only from the tree rooted
at the parent of `internal`. Anything else gets
`use of internal package example.com/shop/money/internal/round not allowed`. Large modules put most
code under `internal/` and export a small, deliberate API.

**Modules** (PDF p. 174–175). A module is a tree of packages versioned together, with `go.mod` at its root:

```
module github.com/you/shop      ← the prefix of every import path inside

go 1.27.1                       ← minimum Go version, and the language version

require github.com/google/uuid v1.6.0
```

| Command | Does |
|---------|------|
| `go mod init github.com/you/shop` | creates `go.mod` (it writes your exact toolchain, e.g. `go 1.27.1`) |
| `go get example.com/pkg@v1.6.0` | adds or changes a requirement; with no `@version` it takes the latest |
| `go mod tidy` | adds what your imports need and removes what they don't |
| `go list -m all` | every module in the build, with versions |
| `go mod why -m example.com/pkg` | why a module is needed |

- `go.sum` holds a hash of every module version used. It is checked on download (and against
  `sum.golang.org`). Commit `go.mod` and `go.sum`, and never edit `go.sum` by hand.
- **Minimal version selection.** Go picks the highest of the *minimum* versions anyone requires, never
  something newer just because it exists, so the same `go.mod` always gives the same build.
- From v2 on, the major version is part of the path: `example.com/pkg/v2`.
- The `go` line sets the **language version**: code in a `go 1.21` module can't use `for i := range 3`.
  A file can lower its own version with `//go:build go1.21`.
- `replace example.com/pkg => ../pkg` points a requirement at a local copy. It's fine while developing,
  but workspaces (below) are the better tool.

**Workspaces** let you change two modules together without `replace` lines:

```
lab/
├── go.work          ← go work init ./rates ./fx
├── rates/go.mod     module example.com/rates
└── fx/go.mod        module example.com/fx (imports example.com/rates)
```

```
$ go work init ./rates ./fx
$ cat go.work
go 1.27.1

use (
	./fx
	./rates
)
$ go run ./fx/cmd/fx        # example.com/rates resolves to ./rates
```

Inside a workspace, name the module folders in patterns (`go test ./rates/... ./fx/...`). A bare `./...`
in the `go.work` folder reports "directory prefix . does not contain modules listed in go.work". Set
`GOWORK=off` to build as if the workspace didn't exist. Teams usually don't commit `go.work`.

**Package initialization** (PDF p. 176–177). Before `main`, every package-level variable is initialized
in **dependency order** (not source order), then every `init()` runs in source order:

```go
package main

import "fmt"

var (
	total = trace("total", price*qty) // needs price and qty: goes last
	price = trace("price", 5)
	qty   = trace("qty", 3)
)

func trace(name string, v int) int {
	fmt.Println("init var", name, "=", v)
	return v
}

func init() { fmt.Println("init()") }

func main() { fmt.Println("main: total =", total) }
```

Output:
```
init var price = 5
init var qty = 3
init var total = 15
init()
main: total = 15
```

`var a = b; var b = a` is rejected with `initialization cycle for a`. A package may have many `init`
functions, and nobody can call them.

**Program initialization** (PDF p. 178–179). Packages are initialized one at a time, each exactly once,
and every package after all the packages it imports. Since Go 1.21 independent packages go in
import-path order. Initialization is eager: every package in the binary is initialized before `main`
starts. So keep `init` small and infallible, and prefer explicit setup functions that return errors.

## 3. Building programs and project layout

**Program execution and os.Exit** (PDF p. 179). When `main` returns, the program exits with status 0,
without waiting for other goroutines. `os.Exit(n)` ends it *at once*: **deferred calls don't run**. So does
`log.Fatal`, which calls `os.Exit(1)`. The fix, used by almost every Go command, is to put the program in
`run`, which returns an error, and keep `main` to a few lines:

```go
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1) // only here: deferred calls inside run have already run
	}
}

// run holds the whole program, so tests can call it with any args and writer.
func run(args []string, out io.Writer) error {
	if len(args) != 1 {
		return errors.New("usage: double N")
	}
	n, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("bad number: %w", err)
	}
	_, err = fmt.Fprintln(out, n*2)
	return err
}
```

```
$ go run . 21
42
$ go run . x
error: bad number: strconv.Atoi: parsing "x": invalid syntax
exit status 1
```

**go build flags you'll use:**

| Flag / variable | Does |
|-----------------|------|
| `-o bin/app` | output path |
| `-ldflags "-X main.version=v1.2.0"` | set a package-level **string** variable at link time |
| `-ldflags "-s -w"` | strip symbol and debug tables (smaller binary) |
| `-trimpath` | remove your file-system paths from the binary (reproducible builds) |
| `-race` | build with the race detector (units 7–8) |
| `-tags debug` | include files whose build constraint needs `debug` |
| `GOOS=windows GOARCH=arm64` | cross-compile; `CGO_ENABLED=0` gives a fully static binary |
| `go install ./cmd/app` | build and put the binary in `~/go/bin` |

**Version stamping.** `-ldflags -X` sets your own version string, and `runtime/debug.ReadBuildInfo`
reports what the toolchain recorded. That includes the VCS revision when you build inside a git checkout:

```go
var version = "dev" // fragment: overwritten by -ldflags "-X main.version=..."

func main() {
	info, _ := debug.ReadBuildInfo() // ok is false only in binaries built without module support
	fmt.Println("version:", version, "| go:", info.GoVersion, "| module:", info.Main.Path)
	for _, s := range info.Settings { // also vcs.revision, vcs.time inside a git checkout
		if s.Key == "GOOS" || s.Key == "-ldflags" {
			fmt.Printf("  %s=%s\n", s.Key, s.Value)
		}
	}
}
```

```
$ go build -o bi -ldflags "-X main.version=v1.2.0" . && ./bi
version: v1.2.0 | go: go1.27.1 | module: scratch
  -ldflags=-X main.version=v1.2.0
  GOOS=linux
```

**Build constraints** choose files per platform or feature. A file ending `_linux.go` or `_test.go` is
selected by its name. A `//go:build` line above `package` selects by expression:

```go
//go:build debug        // fragment: debug_on.go

package main

const debugMode = true
```

With a matching `//go:build !debug` file that sets `false`, `go run .` prints `debug mode: false` and
`go run -tags debug .` prints `debug mode: true`.

**Project layout.** Start flat, and add structure only when it earns its place (see
[go.dev/doc/modules/layout](https://go.dev/doc/modules/layout)):

| Project | Layout |
|---------|--------|
| small command | `go.mod`, `main.go` (+ more files in `package main`) |
| library | `go.mod`, `money.go`, `money_test.go` at the root; sub-packages only for real sub-areas |
| several commands or a service | `cmd/<name>/main.go` per binary (tiny: wire and call `run`), the logic in `internal/<area>/` |

- Group packages **by domain** (`invoice`, `customer`, `payment`), not by layer (`models`, `controllers`,
  `services`). Zień's talk compares the options, and units 13 and 18 build on this.
- `internal/` is the default home for code that isn't a deliberate public API. A `pkg/` directory adds
  nothing the module path doesn't already say.
- One module per repository unless you have a reason. Tests sit next to the code (`x_test.go`), and test
  data lives in `testdata/`, which the go tool ignores.

## Key points

- `error` is a one-method interface. Return it last, check it at once, and add context as you return it.
- Sentinel errors for "which failure", typed errors for "what details", opaque errors by default.
- `%w` wraps, and `errors.Is`, `errors.As` and `errors.AsType` search the chain; `==` and `.(T)` don't.
- `errors.Join` reports several failures at once and is `nil` when there are none.
- Handle each error once: return it, handle it, or log it at the top, never "log and return".
- Panic only for bugs. Never let a panic cross a library's API.
- One directory, one package; capital letters export; `internal/` limits importers; no import cycles.
- `go.mod` + `go.sum` pin the build (minimal version selection). `go.work` joins modules while you develop them.
- Initialization: imports first, then variables by dependency, then `init()`, then `main`. `os.Exit` skips defers, so use `run() error`.
- Stamp versions with `-ldflags -X`, read build info with `debug.ReadBuildInfo`, and keep `cmd/` thin with logic in `internal/`.

## Check yourself

1. `err := fmt.Errorf("save: %v", os.ErrPermission)`. What does `errors.Is(err, os.ErrPermission)` return, and what one-character change flips it?
2. When would you return a typed error instead of a sentinel, and how does the caller get at its fields through two layers of wrapping?
3. Why is "log the error, then return it" a bad habit?
4. Package `report` imports `store`, and now `store` needs a function from `report`. What does the compiler say, and what are two ways out?
5. `main` has `defer db.Close()` and later calls `log.Fatal(err)`. What happens to the deferred close, and how do you restructure `main`?
6. You need `fx` and `rates`, two modules, to change together before `rates` is published. What file do you create, and which command makes it?

<details><summary>Answers</summary>

1. `false`. `%v` only formats the message, so nothing is wrapped. Change `%v` to `%w` and it returns `true`.
2. When callers need details (a line number, a field name, a status code). They use `errors.AsType[*ParseError](err)` or `errors.As(err, &pe)`, and both walk the whole chain.
3. The same failure is reported several times, each with less context, and the decision about what to do with it is spread out. Handle it once: return it with context, or log it at the top.
4. `import cycle not allowed`. Move the shared piece into a third package that both import, or have `store` declare a small interface that `report` implements and passes in.
5. `log.Fatal` calls `os.Exit(1)`, so the deferred `Close` never runs. Move the work into `run() error` with the `defer` inside it, and have `main` print the error and call `os.Exit(1)`.
6. A `go.work` file, made with `go work init ./rates ./fx` in the folder above both. Imports of `example.com/rates` then resolve to the local folder.

</details>
