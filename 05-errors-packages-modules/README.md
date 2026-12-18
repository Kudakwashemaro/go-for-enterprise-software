# Unit 5 · Errors, Packages and Modules: practice

> Notes: [NOTES.md](NOTES.md)

In this workbook the module is `practice`, so a package in `05-errors-packages-modules/d2-todo/todo/`
is imported as `practice/05-errors-packages-modules/d2-todo/todo`. Run every command from the workbook
root, except in Lab 5, which is its own pair of modules.

Work through the page in order. The drills each take one idea from the notes: d1 the design of errors,
d2 the split into packages, d3 initialization order, d4 the `run` pattern. Lab 5 puts all of them into
one program across two modules, so leave it until the drills pass. It is also the one task you work on
from inside its own folder: `cd 05-errors-packages-modules/lab5-fx` first, and name both module folders
in every check, as the lab says. Ex8 is a library that other code imports, so its exported API matters as
much as its logic. A mark under 7 comes with a short "Fix next" list: work through it, save, and the task
is marked again.

## 1. Predict → `answers.md`

Error chains and initialization order are invisible when you read the code, so guessing first and then
running the snippet is the quickest way to find where your picture of them is wrong. Write each
prediction in `answers.md` before you run it.

- **P1.**
  ```go
  err := fmt.Errorf("a: %w", fmt.Errorf("b: %w", io.EOF))
  fmt.Println(errors.Is(err, io.EOF), err)
  ```
- **P2.** Package `main` imports package `p`, whose `init()` prints `p`. `main` has `var v = say("v")` (where `say` prints its argument), an `init()` that prints `i`, and a `main()` that prints `m`. In what order are the four letters printed?
- **P3.** `fmt.Println(errors.Join(nil, nil) == nil)`, then `fmt.Println(errors.Join(errors.New("x"), nil))`
- **P4.** `var ErrA = errors.New("a")` at package level. What does `errors.Is(errors.New("a"), ErrA)` return?
- **P5.** `defer fmt.Println("bye"); os.Exit(0)`: what is printed?
- **P6.** A function is declared `func open(name string) error` and ends with `var e *OpenError; …; return e`. Callers report failures even when nothing failed. Why, and what is the fix? *Hint:* draw the interface value that is returned.
- **P7.** `err := fmt.Errorf("save: %w", os.ErrPermission)`. What do `err == os.ErrPermission` and `errors.Is(err, os.ErrPermission)` return? What changes if the format uses `%v`? *Hint:* which of the two looks through wrapping?
- **P8.** In what order are these package-level variables initialized, and what are their values? *Hint:* find the variable with no uninitialized dependencies first.
  ```go
  var x = y * 2
  var y = z + 1
  var z = 1
  ```
- **P9.** Which of these package-level names are exported: `Name`, `name`, `_Name`, `Äpfel`, `αβ`, `Ω`? *Hint:* the rule asks about a Unicode upper-case letter.
- **P10.** This program never prints `cleanup`. Why? *Hint:* what does `log.Fatal` call?
  ```go
  func main() {
  	defer fmt.Println("cleanup")
  	if err := work(); err != nil {
  		log.Fatal(err)
  	}
  }
  ```

## 2. Break it → `_break/<name>/...`

Package and module errors talk about paths and import rules rather than your logic, so they're much
quicker to fix once you've seen each one on purpose. Paste each exact message into `answers.md` under
"Break it".

| Name | Make this happen |
|------|------------------|
| `import-cycle` | Two packages, `_break/import-cycle/a` and `b`, that import each other |
| `unexported` | Use a lower-case field or function of another package |
| `internal-import` | Import `practice/05-errors-packages-modules/d2-todo/internal/store` from `05-errors-packages-modules/_break/internal-import` (after d2 exists) |
| `init-cycle` | `var a = b` and `var b = a` at package level |
| `wrap-non-error` | `fmt.Errorf("load: %w", "file missing")`: paste what `go vet` says and what the program prints |
| `exit-skips-defer` | `defer` a print, then `log.Fatal`: paste the output and exit status |

## 3. Build (marked)

### d1-config: errors with line numbers

Folder: `05-errors-packages-modules/d1-config/`

Parse `key = value` lines from an `io.Reader` into a `map[string]string`. Skip blank lines and lines
starting with `#`. A value may contain `=`, so split on the first one only (`strings.Cut`).

```go
type ParseError struct {
	Line int
	Text string
	Err  error // one of ErrMissingEquals, ErrEmptyKey, ErrDuplicateKey
}
```

Return every bad line at once, as `*ParseError` values joined with `errors.Join`.

```
$ printf 'host = db.local\n# comment\nport 5432\n = x\nhost = other\n' \
    | go run ./05-errors-packages-modules/d1-config
line 3: "port 5432": missing '='
line 4: " = x": empty key
line 5: "host = other": duplicate key
```

**Done when:**
- [ ] The output matches the sample, and the exit status is 1 when there are errors.
- [ ] `*ParseError` has `Error()` and `Unwrap()`. `errors.Is(err, ErrEmptyKey)` and `errors.AsType[*ParseError]` both work on the joined error (tested).
- [ ] A valid config prints its keys sorted, one `key=value` per line.
- [ ] Success returns a literal `nil`, never a nil `*ParseError`.

**Explain** (comment at the top of main.go): Why does `errors.Is(err, ErrEmptyKey)` find the sentinel when `err` is a joined error holding `*ParseError` values?

**If you get stuck:** section 1 of the notes has every piece: the typed error, `errors.Join`, and the
bullets on what `errors.Is` can see through. Read line by line, keep the line number yourself (a
`bufio.Scanner` doesn't count lines for you), collect one `*ParseError` per bad line, and join them once
at the end. Keep each line exactly as it was read: the sample quotes `" = x"` with its leading space.

### d2-todo: a multi-package command-line tool

Folder: `05-errors-packages-modules/d2-todo/`

```
05-errors-packages-modules/d2-todo/
├── cmd/todo/main.go          package main: main() only calls run()
├── todo/todo.go              package todo: Task, List, errors (knows nothing about files)
├── todo/todo_test.go
├── internal/store/store.go   package store: Load(path) and Save(path, list) as JSON
└── internal/store/store_test.go
```

```
$ go run ./05-errors-packages-modules/d2-todo/cmd/todo -file /tmp/todo.json add "buy milk"
added 1: buy milk
$ go run ./05-errors-packages-modules/d2-todo/cmd/todo -file /tmp/todo.json add "call bank"
added 2: call bank
$ go run ./05-errors-packages-modules/d2-todo/cmd/todo -file /tmp/todo.json done 1
done 1: buy milk
$ go run ./05-errors-packages-modules/d2-todo/cmd/todo -file /tmp/todo.json list
[x] 1 buy milk
[ ] 2 call bank
```

**Done when:**
- [ ] `todo.List` keeps its tasks in unexported fields. Other packages change them only through methods (`Add`, `Done`, and `Tasks`, which returns a copy).
- [ ] `todo` exports the sentinel errors `ErrNotFound`, `ErrEmptyText` and `ErrAlreadyDone`, and `cmd/todo` reports them with `errors.Is`.
- [ ] IDs never repeat, even after a restart (the next ID is saved too).
- [ ] `main` is a few lines: `if err := run(os.Args[1:], os.Stdout); err != nil { ...; os.Exit(1) }`.
- [ ] Tests for `todo`, and for `store` using `t.TempDir()`. `go vet ./05-errors-packages-modules/d2-todo/...` is clean.
- [ ] Each package has a doc comment, and `go doc ./05-errors-packages-modules/d2-todo/todo` shows it.

**Explain:** Why put `store` under `internal/`, and what error do you get when another unit's folder tries to import it?

**If you get stuck:** section 2 of the notes covers the package split and `internal/`, and section 3 the
`run` pattern for `cmd/todo`. Write `todo` and its tests first, with no file handling in it, then `store`,
then the few lines that wire them together. Watch for one trap: `encoding/json` only sees exported fields
(unit 2, section 3), so `store` can't save a `todo.List` with private fields as it is. Decide which
exported methods let `store` get the tasks and the next ID out, and put them back.

### d3-init-order: watch initialization happen

Folder: `05-errors-packages-modules/d3-init-order/`, with sub-packages `alpha/` and `beta/`.

`beta` imports `alpha`, and `main` imports `beta`. Each package has package-level variables whose
initializers print, and an `init()` that prints. The `main` package has two files, each with an `init()`,
and a dependency chain `var x = y * 2; var y = z + 1; var z = say(1)`.

**Done when:**
- [ ] Before running it, you write the order you expect as a comment in `main.go`, then add the real output and any differences.
- [ ] The output shows `alpha` before `beta` before `main`, variables before `init()`, and the `init()` of both of `main`'s files.

**Explain:** List the rules that decided the order you saw.

**If you get stuck:** the rules are in section 2 of the notes, under Package initialization and Program
initialization. Make every printed line name its package and what is running (`alpha var`, `beta init`),
so the output reads on its own. If the order of `main`'s two `init()` functions surprises you, rename one
of the files and run it again.

### d4-run-pattern: make deferred calls run

Folder: `05-errors-packages-modules/d4-run-pattern/`

Start from this file-copy program. Its deferred `Close` calls never run when `log.Fatal` fires:

```go
func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: copy SRC DST")
	}
	src, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	defer src.Close()
	dst, err := os.Create(os.Args[2])
	if err != nil {
		log.Fatal(err)
	}
	defer dst.Close()
	n, err := io.Copy(dst, src)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("copied %d bytes\n", n)
}
```

Rewrite it as `run(args []string, stdout io.Writer) error` plus a `main` of about five lines.

**Done when:**
- [ ] `run` returns errors with context (`fmt.Errorf("open source: %w", err)`) and never exits.
- [ ] The error from `dst.Close()` is checked, using a named result and a deferred function, because a write can fail at close.
- [ ] Tests call `run` with `t.TempDir()` files and a `bytes.Buffer`: success, a missing source (`errors.Is(err, fs.ErrNotExist)`), and a destination in a folder that doesn't exist.

**Explain:** Why doesn't `defer src.Close()` run after `log.Fatal`?

**If you get stuck:** section 3 of the notes, Program execution and os.Exit, shows the shape: each
`log.Fatal` becomes a `return` with context, and `main` keeps the only `os.Exit`. For the close error, a
deferred function can set a named result (unit 3's section on `defer`); take care that a `nil` from
`Close` doesn't overwrite an error the copy already returned. The missing-source test can only pass
`errors.Is(err, fs.ErrNotExist)` if every layer wrapped with `%w`.

### lab5-fx: Errors and Packages (GO7 Lab 5)

Folder: `05-errors-packages-modules/lab5-fx/`: two modules joined by a workspace.

```
lab5-fx/
├── go.work                    go work init ./rates ./fx
├── rates.txt                  sample data (below)
├── rates/                     module example.com/rates
│   ├── go.mod
│   ├── rates.go               package rates: Parse, Table, Convert, Codes
│   ├── errors.go              ErrNoRates, ErrBadFormat, ErrBadRate, *ParseError, *UnknownCurrencyError
│   └── rates_test.go
└── fx/                        module example.com/fx
    ├── go.mod
    ├── cmd/fx/main.go         var version = "dev"; main maps errors to exit codes
    └── internal/cli/
        ├── cli.go             Run(args []string, out io.Writer, version string) error; ErrUsage
        └── cli_test.go
```

Because these are separate modules, run their checks **inside `lab5-fx/`**:
`go vet ./rates/... ./fx/...`, `go test ./rates/... ./fx/...`, `staticcheck ./rates/... ./fx/...`.
The marker does the same.

**Package `rates`:**
- `Parse(r io.Reader) (*Table, error)` reads lines of the form `CODE RATE` (the rate per 1 unit of the base currency). It skips blank lines and `#` comments.
- A code is exactly three letters A–Z. A line with the wrong shape is `ErrBadFormat` (message `want CODE RATE`), and a rate that isn't a positive number is `ErrBadRate` (`rate must be a positive number`).
- Every bad line becomes a `*ParseError{Line, Text, Err}` with `Unwrap`, and all of them come back together through `errors.Join`. A file with no rates at all gives `ErrNoRates`.
- `(*Table).Convert(cents int64, from, to string) (int64, error)` rounds to the nearest cent. An unknown code gives a `*UnknownCurrencyError{Code}`, whose message is `unknown currency "XYZ"`.
- `Codes()` returns the codes sorted.

**Command `fx`:** `fx [-rates FILE] [-version] AMOUNT FROM TO`. `-rates` defaults to `rates.txt`, `AMOUNT`
has at most two decimals, and codes are case-insensitive. Usage errors wrap `cli.ErrUsage` and exit
with status 2. Every other error exits with status 1. All errors go to stderr, prefixed `fx: `. When
conversion fails with an unknown currency, `cli` uses `errors.AsType[*rates.UnknownCurrencyError]` to
add the known codes.

`rates.txt`:
```
# rates per 1 USD
USD 1
ZAR 18.25
EUR 0.92
ZWG 26.9
```

```
$ cd 05-errors-packages-modules/lab5-fx
$ go run ./fx/cmd/fx 100 USD ZAR
100.00 USD = 1825.00 ZAR
$ go run ./fx/cmd/fx 50 eur ZAR
50.00 EUR = 991.85 ZAR
$ go run ./fx/cmd/fx 1000 ZAR ZWG
1000.00 ZAR = 1473.97 ZWG
$ go run ./fx/cmd/fx 5 USD XYZ
fx: convert: unknown currency "XYZ" (known: EUR USD ZAR ZWG)              (status 1)
$ go run ./fx/cmd/fx 1.234 USD ZAR
fx: bad amount "1.234": at most 2 decimals                               (status 1)
$ go run ./fx/cmd/fx 5 USD
fx: usage: fx [-rates FILE] [-version] AMOUNT FROM TO                    (status 2)
$ printf 'USD 1\nZAR eighteen\nEURO 0.92\nJPY\n' > /tmp/bad.txt
$ go run ./fx/cmd/fx -rates /tmp/bad.txt 1 USD ZAR
fx: rates /tmp/bad.txt:
line 2: "ZAR eighteen": rate must be a positive number
line 3: "EURO 0.92": want CODE RATE
line 4: "JPY": want CODE RATE                                            (status 1)
$ go build -o /tmp/fx -ldflags "-X main.version=v0.1.0" ./fx/cmd/fx && /tmp/fx -version
fx v0.1.0 (go1.27.1)
```

(Without `-ldflags`, `-version` prints `fx dev (go1.27.1)`. Exit statuses show with the built binary and `echo $?`.)

**Done when:**
- [ ] The outputs and exit statuses match the samples.
- [ ] `go.work` lists both modules. `fx/go.mod` has no `replace` line, and `GOWORK=off go build ./cmd/fx` (inside `fx/`) fails with "no required module provides package example.com/rates". Paste that message into `answers.md`.
- [ ] `rates` uses all three error kinds: sentinels (`Is`), a typed error with `Unwrap` (`As`/`AsType`), and `errors.Join` for every bad line.
- [ ] `cli` lives under `fx/internal/`. `cmd/fx/main.go` only wires up and maps `errors.Is(err, cli.ErrUsage)` to status 2.
- [ ] Tests: `rates` (good file, each bad-line kind, `errors.Is` through the joined error, `AsType` for the unknown currency, rounding) and `cli` (`Run` with a temp rates file and a `bytes.Buffer`, including the usage error).
- [ ] The version comes from `-ldflags -X`, and the Go version from `runtime.Version()` or `debug.ReadBuildInfo`.
- [ ] `gofmt -l .`, vet and staticcheck are clean on both modules.

**Explain:** `cli` checks `errors.AsType[*rates.UnknownCurrencyError]` but `errors.Is(err, cli.ErrUsage)`.
Why a typed error in one place and a sentinel in the other?

**If you get stuck:** set up the folders, both `go.mod` files and `go.work` before any logic, and check
that a stub `main` in `fx` can import `example.com/rates`; section 2 of the notes (Modules, Workspaces)
walks through this layout. Then build `rates` with its tests on its own, since it knows nothing about a
command line, then `cli.Run` with its tests, then the few lines of `main`. If a command answers
`main module (practice) does not contain package`, it ran from the workbook root: `cd` into `lab5-fx/`.

### ex8-bank: Bank Package

Folder: `05-errors-packages-modules/ex8-bank/` · Import path: `practice/05-errors-packages-modules/ex8-bank/bank`

Write a real two-package program: a library package `bank` and a demo program that imports it. An
`Account` holds an owner and a balance in cents, in unexported fields, so other packages can change the
money only through its methods.

```
05-errors-packages-modules/ex8-bank/
├── bank/bank.go
├── bank/transfer.go
├── bank/bank_test.go          package bank_test: uses only the exported API
└── cmd/demo/main.go
```

This unit builds the package API and its errors. The concurrency half (a mutex in each account, a
global lock order, 1000 concurrent transfers, `go test -race`) comes back in unit 8.

**Done when:**
- [ ] `Account` has unexported owner and balance (`int64` cents). `New(owner, opening)` returns `(*Account, error)` and rejects a negative opening balance.
- [ ] `Deposit` and `Withdraw` return wrapped `ErrInvalidAmount` and `ErrInsufficientFunds` with details (who, how much, what balance), found by `errors.Is`.
- [ ] `*Account` implements `fmt.Stringer` as `Alice: 125.50`.
- [ ] `Transfer(from, to, amount)` returns `ErrSameAccount` for a transfer to itself, and a failed transfer changes nothing (tested).
- [ ] The demo prints these four lines exactly:
  ```
  Alice: 100.00 | Bob: 50.00
  Alice: 145.50 | Bob: 30.00
  error: Bob cannot withdraw 100000 with balance 3000: insufficient funds
  insufficient funds? true
  ```
- [ ] Table-driven tests in `package bank_test` pass with `go test -v`.

**Explain:** Your tests are in `package bank_test`, not `package bank`. What can't they do, and why is that a good thing for a library?

**If you get stuck:** section 2 of the notes (Exported identifiers) explains how unexported fields and a
constructor protect a value, and section 1 shows a sentinel wrapped with details. Write the exported API
and the tests in `package bank_test` first, then fill in the bodies. `Transfer` is where "a failed
transfer changes nothing" bites: ask what state both accounts are in if the second half fails after the
first half succeeded.
