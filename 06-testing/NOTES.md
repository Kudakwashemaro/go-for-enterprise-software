# Unit 6 · Testing

> After this unit you can test Go code the way teams do at work: tables of named cases, examples that
> double as docs, coverage you read rather than chase, fuzzing that finds the inputs you never thought
> of, fakes instead of mocks, golden files, tests of time that run in microseconds, and acceptance
> tests of the real binary.

| | |
|-|-|
| **GO7 topics** | Testing · Coverage, fuzzing and property tests · Advanced testing: fakes, golden files, helpers · Midterm review |
| **Spec** | none (testing is the `go` tool and package `testing`) |
| **Practice** | [README.md](README.md): 5 drills, HW 3, Midterm (units 0–6) |

## Before you start

You've written tests since [unit 0's first real program](../00-workflow/NOTES.md#3-a-first-real-program):
a table of cases and one loop. This unit explains that shape properly and adds the tools around it. Two
earlier ideas carry a lot of weight here. Fakes work because unit 4 had you declare small interfaces
where they're used (its section on designing with interfaces). And the `run` pattern from
[unit 5's section on building programs and project layout](../05-errors-packages-modules/NOTES.md#3-building-programs-and-project-layout)
is what lets a test drive a whole command with a `bytes.Buffer`.

The `testing` package is small, so the hard part isn't the API. It's deciding what to test and shaping
code so it can be tested: taking an `io.Writer` instead of printing, depending on an interface instead of
a database, letting a test control time. Fuzzing also asks for a new habit, since you state a property
that holds for every input instead of listing cases. It's worth it: from this unit on every task needs
tests, and at work a good suite is what lets you change code without being afraid of it.

A good way through:

1. Watch the ★ videos.
2. Read the notes with `playground/` open and run each `go test` command yourself, including the ones
   that fail. Seeing a failure message once makes it familiar when it's yours.
3. Run the fuzzer from section 2 on a deliberately buggy function and watch it find an input.
4. Answer Check yourself, then start the [practice](README.md). Section 4 is the checklist for the
   midterm at the end of the practice page.

## Watch

| | Video | Who | Length |
|-|-------|-----|--------|
| ★ | [Go Class 38: Testing](https://www.youtube.com/watch?v=PIPfNIWVbc8) | Matt Holiday | 36:04 |
| ★ | [Go Class 39: Code Coverage](https://www.youtube.com/watch?v=HfCsfuVqpcM) | Matt Holiday | 8:21 |
| ★ | [Advanced Testing with Go](https://www.youtube.com/watch?v=8hQG7QlcLBk) | Mitchell Hashimoto | 44:59 |
| | [Fuzz Testing Made Easy](https://www.youtube.com/watch?v=7KWPiRq3ZYI) | Katie Hockman | 24:06 |
| | [Testing Go: From the Basics to synctest](https://www.youtube.com/watch?v=feuhAcBlesY) | Jon Bodner | 37:12 |

## Read

- [Blog: Using Subtests and Sub-benchmarks](https://go.dev/blog/subtests): `t.Run`, naming, and shared setup.
- [Blog: Testable Examples in Go](https://go.dev/blog/examples): `ExampleXxx` functions that are both tests and documentation.
- [Blog: The cover story](https://go.dev/blog/cover): how `go test -cover` instruments code, and what the number means.
- [Tutorial: Getting started with fuzzing](https://go.dev/doc/tutorial/fuzz) and the [Go Fuzzing reference](https://go.dev/doc/security/fuzz/): seeds, the corpus, and `-fuzztime`.
- [LGWT: Intro to property based tests](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/roman-numerals): properties with `testing/quick`.
- [LGWT: Working without mocks](https://quii.gitbook.io/learn-go-with-tests/testing-fundamentals/working-without-mocks): fakes and contract tests.
- [LGWT: Anti-patterns](https://quii.gitbook.io/learn-go-with-tests/meta/anti-patterns): what makes tests brittle.
- [LGWT: Revisiting time, with testing/synctest](https://quii.gitbook.io/learn-go-with-tests/build-an-application/revisiting-time-with-synctest) and [Blog: Testing Time](https://go.dev/blog/testing-time).
- [LGWT: Introduction to acceptance tests](https://quii.gitbook.io/learn-go-with-tests/testing-fundamentals/intro-to-acceptance-tests): testing the built program from outside.
- [100 Go Mistakes](https://100go.co/): skim #1–50 for the midterm, and read #82–90 (testing) now.
- [package testing](https://pkg.go.dev/testing): the reference for everything below.

## 1. Testing

Tests are how you change code safely: you refactor, run `go test`, and know within seconds whether the
behaviour moved. Go builds testing into the toolchain instead of leaving it to a framework, so there are
few rules and every Go project follows the same ones.

**The rules of `go test`.** A file ending in `_test.go` is compiled only by `go test`, never into your
program. In it:

| Function | Is |
|----------|----|
| `func TestXxx(t *testing.T)` | a test (`Xxx` must not start with a lower-case letter) |
| `func ExampleXxx()` | an example: run, with its output checked against an `// Output:` comment |
| `func FuzzXxx(f *testing.F)` | a fuzz test (section 2) |
| `func BenchmarkXxx(b *testing.B)` | a benchmark (section 3, and unit 10) |
| `func TestMain(m *testing.M)` | optional setup and teardown around the whole package's tests |

`t.Errorf` records a failure and carries on; `t.Fatalf` records it and stops *this* test. Use
`Fatal` when the next lines would be meaningless: a nil result, a failed setup. Otherwise prefer
`Errorf`, so one run reports every broken check instead of stopping at the first.

**Table-driven tests with subtests.** This is the Go house style. You write a slice of cases and one
loop, and `t.Run` makes each case a named subtest. The package under test here is a slug maker:
`Make("Hello, World!")` returns `"hello-world"`.

```go
func TestMake(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"simple", "Hello, World!", "hello-world"},
		{"edges trimmed", "  Go 1.27  ", "go-1-27"},
		{"only symbols", "!!!", ""},
		{"empty", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Make(tt.in); got != tt.want {
				t.Errorf("Make(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
```

```
$ go test -v -run 'TestMake/edges' ./slug
=== RUN   TestMake
=== RUN   TestMake/edges_trimmed
--- PASS: TestMake (0.00s)
    --- PASS: TestMake/edges_trimmed (0.00s)
PASS
ok  	scratch/slug	0.004s
```

- Spaces in subtest names become `_`. `-run` takes a regular expression per `/`-separated level,
  unanchored, so `-run TestMake/empty` also runs a case named `empty title`.
- The failure message names the call, the input, what you got and what you wanted:
  `Make("x") = "y", want "z"`. You should be able to fix the bug from the message alone.
- Compare slices with `slices.Equal`, maps with `maps.Equal`, and structs with `==` when they are
  comparable. `reflect.DeepEqual` is the last resort.
- Since Go 1.22 each iteration has its own `tt`, so `t.Parallel()` inside the subtest is safe.

**Internal or external test package.** `package slug` in `slug_test.go` sees unexported names (a white-box
test). `package slug_test` in the same folder sees only the exported API, like any importer, and is the
better default for public packages. A test that uses only the API breaks when the API changes, not every
time you rename an internal helper.

**Examples are tests and documentation.** An example in `package slug_test` shows up in `go doc` and on
pkg.go.dev, and `go test` fails it if the printed output changes:

```go
func ExampleMake() {
	fmt.Println(slug.Make("Hello, World!"))
	fmt.Println(slug.Make("  Go 1.27 is out  "))
	// Output:
	// hello-world
	// go-1-27-is-out
}
```

An example without an `// Output:` comment is compiled but not run. Use `// Unordered output:` when the
order varies (map iteration). When an example fails, `go test` prints a `got:` block and a `want:` block.
Compare them line by line. A space at the end of a line inside the output is enough to fail it, and you
can't see it in the terminal.

**Useful flags.** You'll use `-v` and `-run` daily; the rest earn their place when a test misbehaves.

| Flag | Does |
|------|------|
| `-v` | show every test and its `t.Log` lines |
| `-run 'Re/sub'` | only tests (and subtests) matching |
| `-count=1` | bypass the test cache: a second unchanged run prints `(cached)` |
| `-short` | your tests can check `testing.Short()` and skip slow work |
| `-shuffle=on` | random test order: finds tests that depend on each other |
| `-race` | the race detector (unit 8); use it on every concurrent package |
| `-failfast` | stop at the first failure |

`go test` also runs a subset of `go vet` first, so `Testadd` (a lower-case letter after `Test`) or
`TestAdd(t testing.T)` (a missing `*`) fails the build. That is deliberate: a test with a typo in its name
would otherwise be skipped without a word, and you'd believe it passed.

## 2. Coverage, fuzzing and property tests

A table of cases only checks the inputs you thought of. This section is about finding the ones you
didn't: coverage shows code no test reached, and fuzzing and property tests throw inputs at your code
that you'd never write by hand.

**Coverage** counts which *statements* your tests executed:

```
$ go test -cover ./slug
ok  	scratch/slug	0.005s	coverage: 100.0% of statements
$ go test -coverprofile=c.out ./slug && go tool cover -func=c.out
scratch/slug/slug.go:8:	Make		100.0%
total:			(statements)	100.0%
$ go tool cover -html=c.out          # opens the source, coloured green/red
```

Read coverage, don't chase it. Red lines show behaviour no test pins down: an error path, an edge
case. 100% means every statement ran, not that every case is right. Most teams aim at about 80% and
then look hard at what's red. `go build -cover` also instruments a whole binary for integration runs.

**Fuzzing** (built in since Go 1.18) generates inputs for you. A fuzz test states a *property* that must
hold for every input. That's the part that feels odd at first: instead of "this input gives that output",
you write down something that must be true whatever the input is. Here a first version of `Make` replaces
each bad byte with `-`, then squeezes `--` into `-` once:

```go
func FuzzMake(f *testing.F) {
	for _, seed := range []string{"Hello, World!", "Go 1.27", ""} {
		f.Add(seed) // the seed corpus: also run by plain go test
	}
	f.Fuzz(func(t *testing.T, title string) {
		s := Make(title)
		if strings.Contains(s, "--") {
			t.Errorf("Make(%q) = %q, has a double hyphen", title, s)
		}
		if Make(s) != s {
			t.Errorf("Make is not idempotent on %q", title)
		}
	})
}
```

```
$ go test -fuzz=FuzzMake -fuzztime=60s ./buggy
fuzz: elapsed: 0s, gathering baseline coverage: 3/3 completed, now fuzzing with 4 workers
--- FAIL: FuzzMake (0.03s)
    --- FAIL: FuzzMake (0.00s)
        slug_test.go:15: Make("00\x8f00000") = "00--00000", has a double hyphen
        slug_test.go:18: Make is not idempotent on "00\x8f00000"

    Failing input written to testdata/fuzz/FuzzMake/6d76ef370eba2b12
    To re-run:
    go test -run=FuzzMake/6d76ef370eba2b12
```

The seeds passed, but in 30 ms the fuzzer found a byte (`\x8f`, invalid UTF-8) that `strings.ToLower`
turns into a three-byte replacement character. That gives three hyphens, and one `ReplaceAll` pass
leaves two. The failing input is saved under `testdata/fuzz/`. Commit it, because from then on plain
`go test` replays it as a regression test.

- Fuzz arguments must be basic types: `string`, `[]byte`, integers, floats, `bool`, `rune`. `f.Add`
  values must match the target's types, or the build fails: `mismatched type in call to (*testing.F).Add`.
- Good properties: a round trip (`Decode(Encode(x)) == x`), idempotence (`f(f(x)) == f(x)`), an invariant
  (output sorted, length kept), never panicking, or agreement with a slow but obvious version.
- Without `-fuzz`, a fuzz test runs only its seeds and the saved corpus, so it's cheap to keep in CI.
- `-fuzz` fuzzes one target in one package per run. A pattern that matches two fuzz tests stops with
  `-fuzz matches more than one fuzz test`, and `./...` gives `cannot use -fuzz flag with multiple packages`.
  Name the target and the package.

**Property tests with `testing/quick`.** Before fuzzing, Go had `testing/quick`. It is frozen but still
handy for a property over random values when you don't want a corpus:

```go
func TestMakeIdempotent(t *testing.T) {
	property := func(title string) bool {
		s := slug.Make(title)
		return slug.Make(s) == s && !strings.Contains(s, "--")
	}
	if err := quick.Check(property, &quick.Config{MaxCount: 1000}); err != nil {
		t.Error(err)
	}
}
```

The fixed `Make` (lower-case, keep `a–z0–9`, one hyphen per gap, none at the ends) passes both.

## 3. Advanced testing: fakes, golden files, helpers

Real code touches files, databases, mail servers and the clock, and those make tests slow, flaky or
impossible to write. The tools here let you test that code anyway: helpers keep tests short, fakes stand
in for services, golden files hold long output, synctest replaces the clock, and acceptance tests check
the finished binary.

**Helpers.** `t.Helper()` makes a failure report the *caller's* line, so a helper reads like a built-in
assertion. Without it, every failure points at the same line inside the helper, and you can't tell which
check failed. Pair it with the test's own resources:

```go
func assertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFiles(t *testing.T) {
	dir := t.TempDir() // removed automatically when the test ends
	t.Cleanup(func() { t.Log("cleanup 1 (registered first, runs last)") })
	t.Cleanup(func() { t.Log("cleanup 2 (registered last, runs first)") })
	path := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(path, []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	assertEqual(t, string(data), "hi")
	assertEqual(t, len(data), 3) // fails on purpose: reported at this line
}
```

```
=== RUN   TestFiles
    helpers_test.go:29: got 2, want 3
    helpers_test.go:19: cleanup 2 (registered last, runs first)
    helpers_test.go:18: cleanup 1 (registered first, runs last)
--- FAIL: TestFiles (0.00s)
```

| Method | Gives you |
|--------|-----------|
| `t.TempDir()` | a fresh directory, deleted after the test |
| `t.Cleanup(f)` | `f` runs after the test and its subtests, last registered first |
| `t.Setenv(k, v)` / `t.Chdir(dir)` | an env var / working directory, restored afterwards (not with `t.Parallel`) |
| `t.Context()` | a context cancelled just before cleanups run: pass it to code under test |
| `t.Skip("why")` | marks the test skipped (for `-short`, missing services) |

Never call `t.Fatal` from a goroutine you started. It only stops that goroutine, so the test can hang.
`go vet` reports `call to (*testing.T).Fatal from a non-test goroutine`. Send the error back on a channel
instead. `go test` doesn't run this vet check, so a hang ends only at the default ten-minute timeout with
`panic: test timed out after 10m0s` and a list of goroutines. Run `go vet` yourself when a test hangs.

**Fakes, not mocks.** Code that talks to a database, a mail server or the clock should depend on a
*small interface defined where it's used*. The test then passes a **fake**: a simple, working, in-memory
implementation. A **mock** is a script of expected calls ("Save must be called once with X"), and it
breaks every time the implementation changes even when the behaviour didn't. Assert outcomes, not
calls (100 Go Mistakes #88–90, LGWT "Working without mocks").

```go
// Service depends on: Store{Exists(email) bool; Save(email) error}, Mailer{Send(to, body) error}
type fakeStore map[string]bool

func (f fakeStore) Exists(email string) bool { return f[email] }
func (f fakeStore) Save(email string) error  { f[email] = true; return nil }

type fakeMailer struct{ sent []string }

func (f *fakeMailer) Send(to, body string) error {
	f.sent = append(f.sent, to+": "+body)
	return nil
}

func TestRegister(t *testing.T) {
	mail := &fakeMailer{}
	svc := Service{Store: fakeStore{}, Mailer: mail}
	if err := svc.Register("ada@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Register("ada@example.com"); !errors.Is(err, ErrTaken) {
		t.Errorf("second Register: err = %v, want ErrTaken", err)
	}
	if len(mail.sent) != 1 {
		t.Errorf("sent %d mails, want 1: %q", len(mail.sent), mail.sent)
	}
}
```

This is why unit 4 had you declare small interfaces where they're used: a two-method interface takes a
ten-line fake, while a twenty-method one pushes you towards a mocking library. To keep a fake honest, write
one *contract test*, `func testStore(t *testing.T, newStore func() Store)`, and run it against both the
fake and the real store (unit 12 adds the real one).

**Golden files.** For long output (a report, rendered HTML, JSON), compare against a file in `testdata/`.
The go tool ignores that folder when building. Add a flag that rewrites the file when the change is
intended:

```go
var update = flag.Bool("update", false, "rewrite the golden files")

func TestRenderGolden(t *testing.T) {
	got := Render([]Item{{"bolts", 120}, {"nuts", 8}})
	golden := filepath.Join("testdata", t.Name()+".golden")
	if *update {
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err) // first run: go test -update
	}
	if got != string(want) {
		t.Errorf("Render mismatch\n--- got ---\n%s--- want ---\n%s", got, want)
	}
}
```

Run `go test ./report -update` once, read the golden file to check it's right, and commit it. A
reviewer then sees every output change as a diff of the golden file. The reading step matters: `-update`
writes whatever the code produces, bugs included, so a golden file nobody checked proves nothing.

Two traps with golden files. A subtest's `t.Name()` contains a `/` (`TestRenderGolden/basic`), so a path
built from it points into a folder that doesn't exist and the write fails with
`no such file or directory`. And `-update` is a flag your test declares, so pass it only to that package:
`go test ./... -update` makes every other package fail with `flag provided but not defined: -update`.

**Testing time with `testing/synctest`** (stable since Go 1.25). Code that sleeps, ticks or times out is
slow and flaky to test against the real clock. Inside `synctest.Test`, goroutines run in a *bubble* with a
fake clock. When every goroutine in the bubble is blocked, time jumps straight to the next timer. This
`Until` polls `check` once a minute until it reports true or the context ends:

```go
func TestUntil(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now() // fake time inside the bubble
		calls := 0
		err := Until(t.Context(), time.Minute, func() bool {
			calls++
			return calls == 3
		})
		if err != nil || time.Since(start) != 2*time.Minute {
			t.Errorf("err = %v after %v, want nil after 2m", err, time.Since(start))
		}
	})
}
```

```
=== RUN   TestUntil
--- PASS: TestUntil (0.00s)
```

Two fake minutes passed in no real time, and a sibling test with a one-hour timeout also passes in
0.00 s. `synctest.Wait()` blocks until every other goroutine in the bubble is blocked. Use it before
asserting on something a goroutine should have done "by now". This replaces `time.Sleep` in tests
(100 Go Mistakes #86).

If every goroutine in the bubble is blocked and there is no timer to jump to, nothing can ever happen,
so the test fails at once with `panic: deadlock: all goroutines in bubble are blocked`. That's better than
a hang: look for a channel nobody sends on or closes.

**Acceptance tests** check the *built program* from outside, the way a user or another service sees it.
They catch what unit tests can't: flags wired wrongly in `main`, output sent to the wrong stream, a wrong
exit status. Build the binary once in `TestMain`, then run it with `os/exec`:

```go
var binary string // the real program, built once for every test

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "slugify")
	if err != nil {
		panic(err)
	}
	binary = filepath.Join(dir, "slugify")
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		panic(string(out))
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func TestCLI(t *testing.T) {
	out, err := exec.Command(binary, "Hello, World!", "Go 1.27").Output()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(out), "hello-world\ngo-1-27\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
}
```

A second test checks the exit status. `exitErr, ok := errors.AsType[*exec.ExitError](err)`, then
`exitErr.ExitCode() == 2`. Acceptance tests are slow (1.5 s here, mostly the build), so keep them few:
one per user-visible behaviour. The many fast unit tests underneath do the rest. That shape is the
*test pyramid*.

**Benchmarks, briefly** (unit 10 goes deep). A benchmark loops with `b.Loop()` (Go 1.24), which also keeps
the compiler from optimising the call away:

```go
func BenchmarkMake(b *testing.B) {
	for b.Loop() {
		Make("Go 1.27: Generic Methods, and More!")
	}
}
```

```
$ go test -run '^$' -bench . -benchmem ./slug
BenchmarkMake-4   	  521631	      2012 ns/op	     104 B/op	       4 allocs/op
```

`-run '^$'` skips the tests. Your numbers will differ: compare runs with `benchstat`, never single numbers.

**Keeping a suite healthy.** Tests must not depend on each other or on order (`-shuffle=on`), on the
real clock (synctest), on the network (`httptest`, unit 11) or on shared global state. A flaky test is a
bug: run it `-count=50 -race` to reproduce it, then fix or delete it. Left alone, it teaches the whole
team to re-run failures instead of reading them, and then real failures get ignored too.

## 4. Midterm review (units 0–6)

This is the first time you'll put seven units together without hints, so find your weak spots before you
start rather than halfway through.

The midterm (see README) asks for a small, tested program and a written part. Check yourself against
this list. Each line names the unit and the matching 100 Go Mistakes entries.

| Unit | You should be able to | Mistakes to reread |
|------|-----------------------|--------------------|
| 0 | build, vet, format and test a program; read the first compiler error | #16 not using linters |
| 1 | pick integer types, use `iota`, format with `Printf`, loop over runes; spot `:=` shadowing | #1, #17–19, #36–39 |
| 2 | predict `append` and sharing; nil vs empty slices and maps; struct tags and JSON | #20–28, #30–33 |
| 3 | closures over loop variables, `defer` order and argument evaluation, `recover` | #35, #43–44, #47–48 |
| 4 | method sets, value vs pointer receivers, small interfaces at the consumer, embedding | #5–7, #10, #42, #45 |
| 5 | wrap with `%w`, check with `errors.Is`/`errors.AsType`, package layout, `internal/` | #12–15, #49–54 |
| 6 | table tests, fuzz properties, fakes, golden files, synctest | #82–90 |

Any row you can't do with confidence is where to start: reread that unit's notes, redo its Predict items
without looking at your old answers, and read the mistakes listed beside it.

## Key points

- Tests live in `_test.go` files: `TestXxx`, `ExampleXxx`, `FuzzXxx`, `BenchmarkXxx`. `go test` also runs key vet checks.
- Write tables of named cases with `t.Run`, and messages of the form `F(in) = got, want want`.
- `Errorf` carries on; `Fatalf` stops this test. Never call `Fatal` from a goroutine you started.
- Coverage shows what isn't tested; it doesn't prove what is.
- A fuzz test states a property. Commit what it finds in `testdata/fuzz/` and it becomes a regression test.
- Depend on small interfaces, test with working fakes, and assert outcomes instead of calls.
- Golden files hold long expected output; `-update` rewrites them when the change is intended.
- `testing/synctest` gives time-based code a fake clock: no sleeps, no flakes.
- Acceptance tests build and run the real binary. Keep them few; keep unit tests many.

## If you get stuck

| What you see | What it usually means | Where to look |
|--------------|-----------------------|---------------|
| `[no test files]` or `[no tests to run]` | The file name doesn't end in `_test.go`, or the `-run` pattern matches no test. `go test -list . ./pkg` shows the names Go found. | Section 1, The rules of `go test` |
| `wrong signature for TestAdd, must be: func TestAdd(t *testing.T)` or `Testadd has malformed name` | A test function Go can't call. Add the `*`, or capitalise the letter after `Test`. | Section 1, the note under Useful flags |
| `--- FAIL: ExampleWrap` followed by `got:` and `want:` | The printed output differs from the `// Output:` comment, often by spacing you can't see. | Section 1, Examples are tests and documentation |
| `-fuzz matches more than one fuzz test` or `cannot use -fuzz flag with multiple packages` | `-fuzz` works on one target in one package. Name both. | Section 2, the bullets under Fuzzing |
| `panic: test timed out after 10m0s` | Something blocks forever: often `t.Fatal` in a goroutine you started, or a channel nobody sends on. Run `go vet`, and read the goroutine list the panic prints. | Section 3, Helpers |
| `panic: deadlock: all goroutines in bubble are blocked` | Inside `synctest.Test`, everything waits and no timer is pending, so time can't move. | Section 3, Testing time with `testing/synctest` |
| `open testdata/…golden: no such file or directory` | The golden file hasn't been written yet (run with `-update` once), or the path came from a subtest's `t.Name()`, which contains a `/`. | Section 3, Golden files |
| `flag provided but not defined: -update` | `-update` reached packages that don't declare it. Pass it to the one package with the golden test. | Section 3, Golden files |

Still stuck? Reread the section the table points to, then the matching reading above; `go doc testing`
and the package's page answer most questions about a method. In the VS Code panel, `/hint` followed by
the task name gives you one hint at a time, never the answer.

## Check yourself

1. A test calls `t.Errorf` twice, then `t.Fatalf`, then `t.Errorf`. How many failure lines are printed?
2. What is the difference between `package slug` and `package slug_test` in `slug_test.go`?
3. A fuzz run fails and writes a file under `testdata/fuzz/`. What do you do with that file, and why?
4. Why prefer a fake store over a mock that expects `Save("ada@example.com")` to be called once?
5. A function waits 30 seconds between retries. How do you test three retries without the test taking 90 seconds?
6. What does `go test -run TestMake/empty` run when the cases are `empty`, `empty title` and `long`?

<details><summary>Answers</summary>

1. Three. `Fatalf` stops the test, so the last `Errorf` never runs. (Section 1, The rules of `go test`.)
2. The first is the same package and sees unexported names. The second is an external test package that sees only the exported API, like a real importer. (Section 1, Internal or external test package.)
3. Fix the bug, then commit the file. Plain `go test` replays it from then on, so the bug can't come back unnoticed. (Section 2, Fuzzing.)
4. The fake checks behaviour (the user exists, one mail was sent), so it survives refactoring. The mock fails as soon as the implementation calls things differently. (Section 3, Fakes, not mocks.)
5. Run the test inside `synctest.Test`. The fake clock jumps whenever every goroutine is blocked, so it takes milliseconds. (Section 3, Testing time with `testing/synctest`.)
6. `empty` and `empty_title`. The pattern is an unanchored regular expression per level. (Section 1, Table-driven tests with subtests.)

</details>
