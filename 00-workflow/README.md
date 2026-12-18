# Unit 0 · Workflow: practice

> Notes: [NOTES.md](NOTES.md)

Run every command from the workbook root (the folder with `go.mod`) unless a task says otherwise.
First check your tools once: `go version` should say `go1.27` or later, and `staticcheck -version` should
print a version. If either command isn't found, fix that before anything else; the notes' "If you get
stuck" table covers the usual causes.

Work through the page in order. Predict and Break it go into `answers.md`, which can be marked too, but
their real value is that you'll have seen the errors before you meet them in your own code. When you
save a Build task, Claude offers to mark it. A score under 7 comes with a short "Fix next" list: fix
those points, save, and it's marked again.

## 1. Predict → `answers.md`

Guessing before you run is the quickest way to find gaps in your understanding: a wrong guess shows you
exactly what to reread. Write `00-workflow/answers.md`: for each item, your prediction first, then what
actually happened.

- **P1.** A folder holds `main.go`, which calls `helper()`, and `helper.go`, which defines it. What does `go run main.go` print? And `go run .`?
- **P2.** `fmt.Println("a", 1, true)`
- **P3.** `fmt.Print("a", "b", 1, 2, "\n")` (watch the spaces)
- **P4.** `fmt.Printf("%d items\n")`, with no argument. Does it compile? What does it print? What does `go vet` say?
- **P5.** You run `go build` inside `00-workflow/d2-greet/`. What is the new file called, and does it need Go installed to run?

## 2. Break it → `_break/<name>/main.go`

Causing these errors on purpose, when you know the cause, means you'll recognise them at once when they
turn up by accident. Make each error happen, then paste the exact message into `answers.md` under
"Break it".

| Name | Make this happen |
|------|------------------|
| `two-mains` | Two files in one folder, each with `func main` |
| `unused-var` | Declare a local variable and never use it |
| `unused-import` | Import `strings` and never use it |
| `main-args` | Declare `func main(args []string)` |
| `brace-newline` | Put the `{` of `func main()` on the next line |

## 3. Build (marked)

### d1-env-report: a machine report

Folder: `00-workflow/d1-env-report/`

Print a short report about the machine and the Go install:

```
$ go run ./00-workflow/d1-env-report
Go version : go1.27.1
OS/arch    : linux/amd64
CPUs       : 4
Working dir: /home/you/go-for-enterprise-software
Home dir   : /home/you
```

**Done when:**
- [ ] Uses `runtime.Version`, `runtime.GOOS`, `runtime.GOARCH` and `runtime.NumCPU`.
- [ ] Gets the directories with `os.Getwd` and `os.UserHomeDir` and checks both errors. On error it prints to standard error and exits with status 1.
- [ ] The labels line up through a `Printf` width such as `%-11s`, not hand-typed spaces.
- [ ] `gofmt -l` and `go vet` print nothing.

**Explain** (comment at the top of main.go): What does the `.` in `go run .` mean, and why can't two programs with a `main` function share one folder?

**If you get stuck:** every function you need is named in "Done when", and `go doc os.Getwd` shows what
it returns, error included. If the labels won't line up, the width belongs in the format verb, not in
spaces typed into the label.

### d2-greet: arguments and errors

Folder: `00-workflow/d2-greet/`

```
$ go run ./00-workflow/d2-greet Ada 36
Hello, Ada! Next year you will be 37.

$ go run ./00-workflow/d2-greet Ada
usage: greet NAME AGE                      (on standard error, exit status 2)

$ go run ./00-workflow/d2-greet Ada abc
greet: bad age "abc": strconv.Atoi: parsing "abc": invalid syntax   (standard error, status 1)
```

**Done when:**
- [ ] Reads `os.Args`. Any count other than two arguments prints the usage line and exits with status 2.
- [ ] Checks the `strconv.Atoi` error and includes it in the message.
- [ ] Error output goes to `os.Stderr` (`fmt.Fprintln(os.Stderr, ...)`), and the exit statuses are as shown. Check with `echo $?` after running the built binary (`go run` reports a non-zero status as `exit status N`).
- [ ] The message is built by a function `main` calls, not inline in `main`.

**Explain:** Why is the name in `os.Args[1]` and not `os.Args[0]`?

**If you get stuck:** check how many elements `os.Args` holds before you index into it; printing
`os.Args` once shows you what's in it. The first real program in section 3 of the notes has the shape
to follow: the message built in its own function, with `main` doing the input and output.

### lab0-workflow: Workflow and Go Basics (GO7 Lab 0)

Folder: `00-workflow/lab0-workflow/`

Two parts: a small program with a test, and a log showing that you used every tool once.

**Part A: `fizzbuzz` with a test.**
- `func fizzbuzz(n int) string` returns `"Fizz"` for multiples of 3, `"Buzz"` for multiples of 5, `"FizzBuzz"` for both, and otherwise the number as text (`strconv.Itoa`).
- `main` prints lines 1 to N, where N is the first argument and defaults to 15. A bad or negative N prints a usage line to stderr and exits with status 2.
- `main_test.go` has a table-driven `TestFizzbuzz` covering 1, 3, 5, 15, 30 and 98.

```
$ go run ./00-workflow/lab0-workflow 5
1
2
Fizz
4
Buzz
```

**Part B: `LOG.md` in the same folder.** Paste each command and its real output:
1. `go version` and `go env GOOS GOARCH GOPATH`
2. `go build -o fb ./00-workflow/lab0-workflow`, then `ls -l fb` (the size) and `file fb`. Delete `fb` afterwards.
3. A Windows build: `GOOS=windows GOARCH=amd64 go build -o fb.exe ./00-workflow/lab0-workflow`, then `file fb.exe`. Delete `fb.exe` afterwards.
4. `go doc strconv.Itoa` (the first two lines)
5. A `go vet` warning you caused on purpose in `fizzbuzz`, the message, and the fix.
6. `go test -v ./00-workflow/lab0-workflow`

**Done when:**
- [ ] `go test ./00-workflow/lab0-workflow` passes, and the table covers all four kinds of output.
- [ ] The default N is 15, and bad input exits with status 2 and a usage line on stderr.
- [ ] `LOG.md` has all six entries, with real output, and no binaries are left in the folder.
- [ ] `gofmt -l`, `go vet` and `staticcheck` are clean.

**Explain:** `go build` made a file of a few megabytes for a program of 30 lines. What's inside it that a Java `.class` file doesn't carry, and why does that make deploying Go simple?

**If you get stuck:** Part A is the first real program from section 3 of the notes with different
logic. Write `fizzbuzz` and its table test first, then `main`. The order of the checks inside
`fizzbuzz` matters, so put 15 in your table early. For Part B, run each command from the workbook root
and paste exactly what it prints, errors included.
