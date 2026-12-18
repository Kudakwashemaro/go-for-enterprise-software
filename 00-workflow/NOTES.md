# Unit 0 · Workflow

> After this unit you can write, run, build, format, vet and test a small Go program, read what the
> compiler tells you, and work through this course's save → mark loop.

| | |
|-|-|
| **GO7 topics** | Why Go? Course overview and the toolchain · A first real program |
| **Spec** | Introduction; Notation; Source code representation; Package clause; Program execution |
| **Practice** | [README.md](README.md): 2 drills, Lab 0 |

## Before you start

You don't need any Go yet. You need Go 1.27 or later, VS Code with the Go extension, and a terminal
open in your copy of the course (the folder that holds `go.mod`). If you've programmed in another
language, you already know enough to follow every line here.

Nothing in this unit is deep, but it sets habits you'll use in every later unit, so do it carefully
rather than quickly. What surprises most newcomers is how strict Go is: a variable you never use, or an
import you no longer need, stops the build. Section 2 shows those messages so you know them when they
appear.

A good way through:

1. Watch the ★ videos.
2. Read the notes with a terminal open. Type the programs into `playground/` instead of copying them:
   typing is how you meet your first compiler errors while nothing is at stake.
3. Answer Check yourself without looking. A question you miss tells you which section to reread.
4. Then start the [practice](README.md).

## Watch

| | Video | Who | Length |
|-|-------|-----|--------|
| ★ | [Go Class 00: Intro and Why Use Go?](https://www.youtube.com/watch?v=iDQAZEJK8lI) | Matt Holiday | 6:29 |
| ★ | [Go Class 01: Hello world!](https://www.youtube.com/watch?v=A9HfEhvpOEY) | Matt Holiday | 6:20 |
| ★ | [Go Class 02: Simple Example](https://www.youtube.com/watch?v=-EYNVEv-snE) | Matt Holiday | 23:47 |
| ★ | [Go Proverbs](https://www.youtube.com/watch?v=PAAkCSZUG1c) | Rob Pike | 22:29 |
| | [Learn Go Programming: Golang Tutorial for Beginners](https://www.youtube.com/watch?v=YS4e4q9oBaU) (optional, a long second pass) | freeCodeCamp.org | 6:39:58 |

## Read

- [LGWT: Install Go](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/install-go): the editor and tool setup this course assumes.
- [LGWT: Hello, World](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/hello-world): the first test-driven program; the "first real program" below follows it.
- [How to Write Go Code](https://go.dev/doc/code): modules, packages, `go install`, and where tests go.
- [A Tour of Go: Basics](https://go.dev/tour/basics/1), or run `tour` in a terminal for the offline copy.
- [Go Proverbs](https://go-proverbs.github.io/): the one-line rules the talk above explains.

## 1. Why Go? The course and the toolchain

Knowing what Go was built for explains most of its rules, so that comes first. Then you'll meet the
course's shape and the tools you'll use every day.

**Why Go.** Go was designed at Google for large codebases maintained by many people. You get:

- compiled, statically typed, garbage-collected code;
- one static binary per program, with no runtime to install, and cross-compilation by setting two
  environment variables (`GOOS=windows GOARCH=amd64 go build`);
- fast builds, so the edit → run loop feels like a scripting language;
- concurrency in the language (goroutines and channels, units 7–8);
- one standard layout (`gofmt`) and a strong standard library (HTTP, JSON, crypto, testing).

The price is a deliberately small language. There are no classes, no inheritance, no exceptions and
few shortcuts. Rob Pike's "clear is better than clever" is the house style. Coming from Java or Python,
you may miss some of those features for a while. What you get in return is that Go code written by
anyone reads much like your own.

**How this course runs.** The course has 19 units (0–18). Each unit folder holds `NOTES.md` (what you're
reading) and `README.md` (the practice: Predict, Break it, Build). Units 0–9 cover the language and its
tools. Units 10–18 go into production work. When you save a task file, Claude offers to mark it out of
10 and tells you what to fix next. The course guide explains the marking in full.

**The toolchain.** Almost everything goes through one command, `go`, plus a few helpers. You don't need
to memorise this table. Come back to it when a task asks for a command you haven't used yet.

| Command | What it does |
|---------|--------------|
| `go run .` | compile the package in this folder to a temp file and run it |
| `go build` / `go build -o name .` | compile to an executable named after the folder, or the name you choose |
| `go test ./...` | build and run every `_test.go` in this module (and a subset of vet checks) |
| `go vet ./...` | find code that compiles but is almost certainly wrong |
| `gofmt -l .` / `gofmt -w file.go` | list badly formatted files / rewrite them |
| `go doc strings.Fields` | documentation offline, for any package or symbol |
| `go mod init`, `go get`, `go mod tidy` | create a module, add or remove dependencies (unit 5) |
| `go env GOOS GOARCH GOPATH` | show the build environment |
| `staticcheck ./...` | a stricter linter; the marker runs it on every task |
| `dlv debug .` | the Delve debugger; in VS Code press F5 instead |

VS Code uses **gopls**, the Go language server. It gives the red squiggles (compile errors before you
build), go-to-definition and rename, and formats on save. If the squiggles never appear, look at the
status bar for a gopls error and run **Go: Install/Update Tools** from the command palette.

**Modules and folders.** This is the rule that catches most people in their first week. A *module* is a
tree of Go code with a `go.mod` at its root. This workbook is the module `practice` (`go 1.27`). A
*package* is all the `.go` files in one folder, so two files in one folder that each declare `func main`
don't compile: `main redeclared in this block`. That is why every task gets its own folder: when you
see that message, the fix is a new folder, not a new function name. Folders whose names start with `_`
or `.` are skipped by `go build ./...`, so `_break/` holds the programs that are meant to fail.

**Reading the spec.** The [Go spec](https://go.dev/ref/spec) is short (about 100 pages) and written for
programmers. It mixes prose with EBNF grammar: `|` means "or", `[]` means optional, `{}` means
repeated. It reads slowly at first, and that's normal. Read the prose, and use the grammar to settle
questions such as "can this go here?". From unit 1 on, read the spec chapter named in each unit's
header after the notes.

## 2. Hello, World, taken apart

Every program in this course starts with the same three pieces. Here they are in the smallest program
that does something, followed by what each line means.

```go
// The smallest complete Go program: a package clause, an import and func main.
package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
	fmt.Println("Welcome to Go.")
}
```

Output:
```
Hello, World!
Welcome to Go.
```

- `package main` must be the first thing in every file. The name `main` means "a program", not a
  library.
- `import "fmt"` makes a package usable in *this file*. The path is a string. An import you don't use
  is a compile error.
- `func main()` takes no arguments and returns nothing. The spec requires that, so arguments come from
  `os.Args` and a failure status from `os.Exit(1)`.
- There are no semicolons at line ends: the lexer inserts them (unit 1). That is also why `{` must stay on
  the same line as `func main()`.
- Source files are UTF-8, so `π := 3.14159` and `área` are legal names.

**Running it**:

```
go run .                 # build to a temp dir and run
go build && ./hello      # build an executable named after the folder
go build -o hi .         # choose the name
```

Get into the habit of `go run .` rather than `go run main.go`. The dot means "the package in this
folder", so Go builds every file in it. Naming one file builds only that file, and once a program is
split across two files it fails with `undefined: …`, which is confusing when the function is sitting
right there in the other file.

**The compiler is strict**. Unused local variables and unused imports are errors, not warnings. The Go
FAQ gives the reasons: an unused variable often points to a bug, and unused imports slow every build.
Here is what it looks like:

```go
// fragment: does not compile
import (
	"fmt"
	"strings"
)

func main() {
	count := 3
	total := 10
	fmt.Println(count)
}
```

```
unused/main.go:5:2: "strings" imported and not used
unused/main.go:10:2: declared and not used: total
```

Each message starts with `file:line:column`, so `unused/main.go:10:2` points straight at `total`. While
you're still writing, you can keep a variable you're not using yet by assigning it to the blank
identifier: `_ = total`. Delete that line before you hand the task in.

**go vet** catches what compiles but is wrong. `Printf` takes any arguments, so the compiler
can't check the verbs. The marker runs `go vet` on every task, so run it yourself first:

```go
age := 20
fmt.Printf("Age: %s\n", age) // fragment
```

```
$ go run .
Age: %!s(int=20)
$ go vet .
vet/main.go:7:19: fmt.Printf format %s has arg age of wrong type int
```

**gofmt**. There is one layout for Go: tabs for indentation, aligned comments, and no
debates. You never format Go by hand, because VS Code runs gofmt every time you save. `gofmt -l .`
prints the files that aren't formatted, and the marker deducts for any.

## 3. A first real program

Hello, World proves your tools work. Every task from here on asks for a little more, and this section
shows the shape the marker looks for, so you can copy it from day one.

A "real" program in this course has three properties. Its logic sits in a function `main` calls. It has
a test. And it handles bad input by printing to standard error and exiting non-zero.

```go
// Command greet says hello to everyone named on the command line.
package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println(greeting(os.Args[1:]))
}

// greeting builds the message; it is separate from main so a test can call it.
func greeting(names []string) string {
	if len(names) == 0 {
		return "Hello, world!"
	}
	return "Hello, " + strings.Join(names, ", ") + "!"
}
```

```
$ go run .
Hello, world!
$ go run . Ada Rob
Hello, Ada, Rob!
```

The test lives next to it in `main_test.go`, in the same package. `go test` finds every function named
`TestXxx(t *testing.T)`:

```go
package main

import "testing"

func TestGreeting(t *testing.T) {
	cases := []struct {
		names []string
		want  string
	}{
		{nil, "Hello, world!"},
		{[]string{"Ada"}, "Hello, Ada!"},
		{[]string{"Ada", "Rob"}, "Hello, Ada, Rob!"},
	}
	for _, c := range cases {
		if got := greeting(c.names); got != c.want {
			t.Errorf("greeting(%q) = %q, want %q", c.names, got, c.want)
		}
	}
}
```

```
$ go test -v .
=== RUN   TestGreeting
--- PASS: TestGreeting (0.00s)
PASS
```

This is a *table-driven test*: a slice of cases and one loop. Adding a case costs one line, which is why
Go programmers write so many of them. Unit 6 covers testing in depth. Until then, copy this shape
whenever a task asks for a test.

**The loop you'll use for every task:**

1. Write a little, then save. gopls shows compile errors as you type.
2. `go run ./00-workflow/d1-env-report` from the workbook root (or `go run .` inside the folder).
3. `go vet`, `gofmt -l`, `go test` on the task folder.
4. Save the last file. Claude asks "Mark it now?". The marker runs the same checks, then scores
   correctness, idiom, tooling and your Explain answer.
5. Under 7 out of 10, the mark comes with a short "Fix next" list. Work through it, save again, and the
   task is marked again. Redoing a task is the normal way through this course, not a setback.

**When it breaks.** When a build fails, read the first compiler error and leave the rest for now: later
errors are often knock-on effects of the first. The format is `file:line:column: message`. A *panic* at run time prints the message and a stack
trace: the first line under `goroutine 1 [running]:` that names your file is where it happened. Use
F5 in VS Code (Delve) to stop on a breakpoint and inspect variables.

**Go Proverbs worth knowing now.** "Clear is better than clever." "Errors are values." "Don't just check
errors, handle them gracefully." "A little copying is better than a little dependency." "gofmt's style is
no one's favorite, yet gofmt is everyone's favorite." Each one returns in a later unit.

## Key points

- One package per folder; one `func main` per program; one program per task folder.
- `go run .` builds the whole package. `go build` makes a static, self-contained binary.
- Unused variables and imports are compile errors; `go vet` catches wrong `Printf` verbs and more.
- `gofmt` decides layout, so don't argue with it. The marker deducts for unformatted files.
- `main` has no parameters and no result: use `os.Args` for input and `os.Exit(n)` for status.
- Put logic in functions `main` calls, so tests can reach it. Tests are `TestXxx(t *testing.T)` in `_test.go` files.
- Read the first compiler error first. For panics, find the first stack line in your own file.

## If you get stuck

| What you see | What it usually means | Where to look |
|--------------|-----------------------|---------------|
| `main redeclared in this block` | Two files in one folder both declare `func main`. Give each program its own folder. | Section 1, Modules and folders |
| `undefined: helper`, though `helper` is in another file | You ran `go run main.go`, which builds one file. Run `go run .` instead. | Section 2, Running it |
| `go: go.mod file not found in current directory or any parent directory` | The terminal is outside the course folder. `cd` into the folder that holds `go.mod`. | Section 1, Modules and folders |
| `"strings" imported and not used` or `declared and not used: total` | Go treats unused code as an error. Use it, delete it, or write `_ = total` while you work. | Section 2, The compiler is strict |
| `syntax error: unexpected semicolon or newline before {` | A `{` sits on its own line. Move it up to the end of the line before. | Section 2, the notes under Hello, World |
| `%!s(int=20)` in your output | A `Printf` verb doesn't match its argument. `go vet` names the line. | Section 2, go vet |
| `panic: runtime error: index out of range [1] with length 1` | The program read `os.Args[1]` when no argument was given. Check `len(os.Args)` first. | Section 3, and When it breaks |
| The marker says a file isn't formatted | Format on save is off. Save the file in VS Code, or run `gofmt -w file.go`. | Section 2, gofmt |

Still stuck? Reread the section the table points to, then try the matching reading above. In the VS
Code panel, `/hint` followed by the task name gives you one hint at a time, never the answer.

## Check yourself

1. What does the `.` in `go run .` mean, and why is `go run main.go` a bad habit?
2. Two files in one folder both declare `func main`. What does the compiler say, and why?
3. A program prints `Age: %!s(int=20)`. What went wrong, and which tool would have caught it before running?
4. Why does Go make an unused import an error rather than a warning?
5. Where does `go test` look for tests, and what must a test function's name and signature be?

<details><summary>Answers</summary>

1. "The package in the current folder". Naming one file compiles only that file, so a package split across files fails with `undefined`. (Section 2, Running it.)
2. `main redeclared in this block`. A folder is one package, and a package can't declare the same name twice. (Section 1, Modules and folders.)
3. The `%s` verb got an `int`. `go vet` reports `format %s has arg age of wrong type int`. (Section 2, go vet.)
4. Dead imports slow builds and hide mistakes in large codebases. Go's designers chose to make it a hard rule (see the FAQ). (Section 2, The compiler is strict.)
5. In `_test.go` files in the package's folder. The signature is `func TestXxx(t *testing.T)`, where `Xxx` starts with a capital letter. (Section 3.)

</details>
