# Unit 6 · Testing: practice

> Notes: [NOTES.md](NOTES.md) · Reference: `go doc testing`

From this unit on, **every task has `_test.go` files**, and the marker runs `go test` on each one.
Run commands from the workbook root.

Work through the page in order. Each drill practises one part of the notes: d1 section 1, d2 fuzzing
from section 2, d3 to d5 the tools in section 3. Write the tests as you write the code, not afterwards,
and run `go test` on the task folder every time you save. HW 3 is a whole test suite for one program,
so it's the best rehearsal for the midterm. A mark under 7 on any of these comes with a short "Fix next"
list: work through it, save, and the task is marked again.

The midterm comes last and works differently. It covers units 0–6, you do it alone without hints, and
it has its own marking split, written under its heading. Before you open it, go through the review table
in section 4 of the notes and revisit any unit you're unsure of.

## 1. Predict → `answers.md`

Testing has conventions you can't see in the code, such as what stops a test, what gets cached and what
counts as covered, so predicting first shows you which ones you've really taken in. Write
`06-testing/answers.md`: your prediction first, then what actually happened. Put each snippet in
`playground/` to check it.

- **P1.** What does `go test` print for this test, and how many failure lines?
  ```go
  func TestSteps(t *testing.T) {
  	t.Errorf("one")
  	t.Errorf("two")
  	t.Fatalf("three")
  	t.Errorf("four")
  }
  ```
- **P2.** You run `go test ./06-testing/d1-wrap` twice without changing anything. What's different about the second run's output, and which flag makes it run the tests again?
- **P3.** `Sign(n int) string` returns `"negative"` if `n < 0`, else `"non-negative"` (an `if` with a `return` inside, then a `return`). The only test calls `Sign(5)`. What percentage does `go test -cover` print?
- **P4.** A test loops over the names `empty`, `empty title` and `long`, running `t.Run(name, ...)` for each. The subtest calls `t.Fatal` when the name is `empty`. Which subtests run with `go test -v -run 'TestCases/empty'`, and which pass?
- **P5.** The package has `func Say()`, and an `ExampleSay` that prints `hello` but has no `// Output:` comment. Does `go test -v` run it? Does it fail? (And what happens if you delete `Say`?)
- **P6.** A test calls `dir := t.TempDir()` first, then registers two `t.Cleanup` functions, A and then B. In what order do A and B run, and does `dir` still exist when they do?

## 2. Break it → `_break/<name>/x_test.go`

Each of these either stops `go test` with a message you'll want to recognise, or, in the goroutine case,
hangs without telling you why, so it pays to have met them on purpose. Make each one happen, and paste the
exact message (from `go test` or `go vet`) into `answers.md`.

| Name | Make this happen |
|------|------------------|
| `wrong-signature` | `func TestAdd(t testing.T) {}` (no `*`) |
| `malformed-name` | `func Testadd(t *testing.T) {}` |
| `fatal-in-goroutine` | `t.Fatal` inside a `go func()` in a test. Paste the **`go vet`** message only. Don't run `go test` on it: it hangs until the 10-minute timeout. That is the lesson |
| `example-mismatch` | an `ExampleSay` whose `// Output:` doesn't match what it prints (paste the got/want block) |
| `fuzz-add-type` | `f.Add(42)` for a fuzz target that takes a `string` |

## 3. Build (marked)

### d1-wrap: table tests, subtests, an example

Folder: `06-testing/d1-wrap/` (a package `wrap`, not a `main`)

`func Wrap(text string, width int) ([]string, error)` breaks text into lines of at most `width` bytes,
greedily, at spaces. A word longer than `width` goes on a line of its own, unbroken. A width below 1 is
an error. Text that is empty or only spaces gives a nil slice and no error.

```
Wrap("The quick brown fox jumps over the lazy dog", 10)
→ ["The quick" "brown fox" "jumps over" "the lazy" "dog"]
Wrap("The quick brown fox jumps over the lazy dog", 4)
→ ["The" "quick" "brown" "fox" "jumps" "over" "the" "lazy" "dog"]
```

**Done when:**
- [ ] `TestWrap` is table-driven with named subtests: normal text, exact fit, a word longer than the width, many spaces between words, empty, only spaces, and width 0.
- [ ] Failure messages have the form `Wrap(%q, %d) = %q, want %q`, and slices are compared with `slices.Equal`.
- [ ] `ExampleWrap` in `package wrap_test` prints the first sample with `// Output:`, and `go doc` shows it.
- [ ] `go test -cover` reports 100%. If it doesn't, the uncovered line names a missing case: add it.

**Explain** (comment at the top of wrap.go): Why is `package wrap_test` a better home for the example than `package wrap`?

**If you get stuck:** section 1 of the notes has the table-test shape and examples, and section 2 shows
how to read a coverage report. Write the table first, working out each expected slice by hand from the
Done-when list, then write `Wrap` until it passes. Two traps: the exact-fit case, where the space between
words counts towards the width, and `slices.Equal`, which treats a nil slice and an empty one as equal,
so it can't tell you whether the empty cases really return nil.

### d2-rle-fuzz: let the fuzzer find your bug

Folder: `06-testing/d2-rle-fuzz/` (package `rle`)

Write run-length encoding: `Encode(s string) string` and `Decode(enc string) (string, error)`. Start with
the obvious format, a count then the character (`"aaab"` → `"3a1b"`). Then write a fuzz test of the round trip.

**Done when:**
- [ ] `FuzzRoundTrip` has at least 3 seeds and checks `Decode(Encode(s)) == s` with no error.
- [ ] You ran `go test -fuzz=FuzzRoundTrip` on the first version, and the input it found is committed under `testdata/fuzz/FuzzRoundTrip/`. Plain `go test` now replays it.
- [ ] Your format is fixed so the round trip holds for *any* string (digits, multi-byte runes, invalid UTF-8). The package doc comment describes the format exactly.
- [ ] `FuzzDecode` feeds arbitrary strings to `Decode` and checks only that it never panics. Malformed input returns an error.
- [ ] `go test -fuzz=FuzzRoundTrip -fuzztime=30s` and the same for `FuzzDecode` find nothing, and `len(Encode(strings.Repeat("a", 100))) < 10`.

**Explain:** Which input did the fuzzer find first, and why could no table you'd have written by hand be relied on to contain it?

**If you get stuck:** section 2 of the notes, Fuzzing, covers properties, seeds and the saved corpus.
Write the obvious format first on purpose, as the task says, and let the fuzzer break it; read the
failing input it saves before you change anything. Run one target at a time,
`go test -fuzz=FuzzRoundTrip ./06-testing/d2-rle-fuzz`, because a pattern that matches both fuzz tests
won't run.

### d3-fakes: checkout with fakes, not mocks

Folder: `06-testing/d3-fakes/` (package `checkout`)

`Checkout(ctx, cart Cart, stock Inventory, pay Gateway) (Receipt, error)`:
1. Reserves every line of the cart from `stock`. If any item is short, it releases what it reserved and returns an error wrapping `ErrOutOfStock`.
2. Charges the total (int64 cents) through `pay`. If the charge fails, it releases all reservations and returns an error wrapping `ErrDeclined`.
3. Returns a `Receipt` with the lines, the total and the gateway's payment ID.

`Inventory` (`Reserve`, `Release`, `Available`) and `Gateway` (`Charge`) are small interfaces declared in `checkout`.

**Done when:**
- [ ] `fakeInventory` (a map with a mutex) and `fakeGateway` (configurable to decline; records charges) are working in-memory implementations in `_test.go` files. No mocking library.
- [ ] The tests assert outcomes: stock levels after success, after out-of-stock and after a decline; the charged amount; the receipt. They check errors with `errors.Is`, never by string.
- [ ] `testInventory(t, newInventory func() Inventory)` is a contract test (reserve more than available fails; release restores), run against the fake.
- [ ] A shared helper such as `assertStock(t, inv, sku, want)` calls `t.Helper()`.

**Explain:** A mock that expects `Release` to be called exactly twice would also catch the decline bug. Why is the fake still the better test?

**If you get stuck:** section 3 of the notes covers fakes, the contract test and `t.Helper()`. Write the
fakes and the contract test first, so you trust the fake before you use it to test `Checkout`. Then
write one test per outcome and check what the fakes hold afterwards (stock levels, charges), not which
methods were called. Test an out-of-stock line that isn't the first one, so there's something to release.

### d4-golden: a report checked by golden files

Folder: `06-testing/d4-golden/` (package `main`, with the logic in `func render(r io.Reader, w io.Writer) error`)

Read a stocktake CSV and print a table sorted by name, marking items at or below their reorder level:

```
$ cat 06-testing/d4-golden/testdata/basic.csv
sku,name,on_hand,reorder_at
N-08,nuts,8,40
B-12,bolts,120,50
W-03,washers,40,40
$ go run ./06-testing/d4-golden 06-testing/d4-golden/testdata/basic.csv
SKU    NAME        ON HAND  STATUS
B-12   bolts           120  ok
N-08   nuts              8  REORDER
W-03   washers          40  REORDER
3 items, 2 to reorder
```

**Done when:**
- [ ] `TestRenderGolden` loops over `filepath.Glob("testdata/*.csv")`, runs one subtest per file, and compares with `testdata/<name>.golden`.
- [ ] `go test ./06-testing/d4-golden -update` rewrites the golden files, and without the flag the test only compares.
- [ ] There are at least 3 fixtures: `basic`, `empty` (header only), and `unsorted-ties` (two items with the same name, sorted by SKU).
- [ ] Bad input (a non-numeric `on_hand`) is a table test that checks the error message names the line.
- [ ] One test writes the output to a file in `t.TempDir()` and reads it back.

**Explain:** What does a reviewer see in a pull request that changes the report format, and why is that better than a failing `strings.Contains` assertion?

**If you get stuck:** section 3 of the notes, Golden files, has the pattern and its two traps. Get
`render` right for `basic.csv` by eye first, then run with `-update` once, read every golden file it
wrote, and only then trust the comparison. Name each golden file after its CSV file rather than
`t.Name()`, and pass `-update` to this package alone.

### d5-synctest: retries in fake time

Folder: `06-testing/d5-synctest/` (package `retry`)

`Do(ctx, attempts int, base time.Duration, op func(context.Context) error) error` calls `op` until it
succeeds, up to `attempts` times. It waits `base`, then `2*base`, `4*base`, … between attempts. It stops
at once if `op`'s error wraps `ErrPermanent`, or if `ctx` ends during a wait. After the last failure it
returns `after N attempts: <last error>`, wrapping the last error.

**Done when:**
- [ ] Every test runs inside `synctest.Test` and checks the *virtual* time with `time.Since`. With `base = time.Second`: success on the 3rd attempt takes exactly 3 s; 4 failures take exactly 7 s; a permanent error takes 0 s.
- [ ] A test cancels the context during the second wait, and `Do` returns `context.Canceled` without calling `op` again.
- [ ] `go test -v ./06-testing/d5-synctest` reports every test at `(0.00s)`. No `time.Sleep` in any test.
- [ ] `go test -race` is clean.

**Explain:** Inside the bubble, what makes the fake clock move forward, and why would a goroutine blocked on a network read stop it from moving?

**If you get stuck:** section 3 of the notes, Testing time with `testing/synctest`, has a worked example.
The wait between attempts must end early when `ctx` is cancelled, which `time.Sleep` can't do; a
`select` on `ctx.Done()` and a timer is the usual shape, and unit 7 covers both in depth. Wrap the last
error with `%w`, so a caller can still find it with `errors.Is` (unit 5).

### hw3-csvstats: Testing in Depth (GO7 HW 3)

Folder: `06-testing/hw3-csvstats/`: a `csvstats` package plus `cmd/csvstats/main.go`.

A CLI that reads a CSV with a header row, from a file argument or from stdin when there is no argument,
and prints count, min, max and mean for each *numeric* column (every non-empty value parses as a number),
in header order. Text columns are skipped.

```
$ cat sales.csv
region,product,qty,amount
north,bolts,10,120.00
south,nuts,2,3.50
north,nuts,1,4.00
east,washers,5,30.00
west,bolts,3,49.00
$ go run ./06-testing/hw3-csvstats/cmd/csvstats sales.csv
column   count      min      max     mean
qty          5     1.00    10.00     4.20
amount       5     3.50   120.00    41.30
```

Errors: an unreadable file or bad CSV prints `csvstats: <file>:<line>: <reason>` and exits 1. More than
one argument prints usage and exits 2.

The homework is the test suite. **Done when:**
- [ ] **Unit tests:** table-driven with subtests for the stats (including a column with one value, negative numbers, and an empty value inside a numeric column).
- [ ] **Example:** `ExampleSummarize` in `package csvstats_test`.
- [ ] **Fuzz:** `FuzzSummarize` never panics on arbitrary input, and its findings, if any, are committed.
- [ ] **Golden:** the printed table for 3 fixture files in `testdata/`, with `-update`.
- [ ] **Acceptance:** `cmd/csvstats` has a `TestMain` that builds the binary, and tests for a file argument, stdin (`cmd.Stdin`), exit status 1 with the line number in stderr, and exit status 2.
- [ ] **Coverage:** `go test -cover ./06-testing/hw3-csvstats/...` is at least 85% for the package; the cmd is exercised by the acceptance tests.
- [ ] **Hygiene:** `go test -race -shuffle=on -count=3 ./06-testing/hw3-csvstats/...` passes, and there are no sleeps and no writes outside `t.TempDir()`.

**Explain:** Draw the test pyramid of your suite: how many tests at each level, and what is each level for?

**If you get stuck:** this uses every section of the notes; acceptance tests and `TestMain` are at the
end of section 3. Keep the logic in the `csvstats` package behind a function that takes an `io.Reader`
and an `io.Writer`, so the unit, example, fuzz and golden tests all call it directly and only the
acceptance tests need the binary. If `-shuffle=on -count=3` fails where a single run passes, two tests
share something: a package-level variable, or a file outside `t.TempDir()`.

### midterm: units 0–6 take-home

Folder: `06-testing/midterm/`. No time limit, but work alone: no hints, and Claude only marks. The
marking is different from the usual rubric. **Part A is worth 7 points, Part B 3 points, and 7/10 passes.**

**Part A: `ledger` (7 points).** Layout: `midterm/ledger/` (package `ledger`) and `midterm/main.go`
(package `main`, written as `func run(args []string, stdout, stderr io.Writer) int`).

The input is a CSV of transactions with a header. Amounts are decimal strings with exactly two decimals,
which you store as `int64` cents (never `float64`):

```
date,account,amount,memo
2026-11-02,cash,-12.50,coffee beans
2026-11-03,bank,2500.00,salary
2026-11-15,cash,-40.00,fuel
2026-12-01,bank,-800.00,rent
2026-12-03,cash,200.00,atm withdrawal
```

```
$ go run ./06-testing/midterm balance transactions.csv
bank        1700.00
cash         147.50
total       1847.50
$ go run ./06-testing/midterm month transactions.csv 2026-11
bank        2500.00
cash         -52.50
total       2447.50
$ go run ./06-testing/midterm balance bad.csv
ledger: bad.csv:4: bad amount "12,5"                (stderr, exit status 1)
$ go run ./06-testing/midterm
usage: ledger balance FILE | ledger month FILE YYYY-MM   (stderr, exit status 2)
```

| Part A marks | Points | Full marks when |
|--------------|--------|-----------------|
| Correctness | 3 | both commands and all three error cases behave exactly as shown; accounts sorted; a bad date or account is an error with its line |
| Idiomatic Go | 2 | money in `int64` cents; errors wrapped with `%w` and a sentinel `ErrBadLine` checkable with `errors.Is`; `ledger` exports only what `main` needs; no globals |
| Tooling & tests | 2 | gofmt, vet and staticcheck clean; table tests for parsing and both reports; `FuzzParseAmount` (round trip with your formatter); `run` tested with `bytes.Buffer`s; `ledger` coverage ≥ 80% |

**Part B: written (3 points, 0.5 each).** In `midterm/WRITTEN.md`, answer in 2–5 sentences each, with a
code line where it helps:
1. `s := make([]int, 3, 10); t := append(s, 4); s = append(s, 5)`. What is `t[3]` and why? (unit 2)
2. Why does a type with a pointer-receiver `Close` method not satisfy `io.Closer` when you pass it by value? (unit 4)
3. A function returns `(*MyErr)(nil)` as an `error`, and the caller's `err != nil` is true. Explain, and give the fix. (unit 4–5)
4. When do you wrap with `%w` and when with `%v`? Give one example of each. (unit 5)
5. What are the arguments of a deferred call evaluated against, the moment `defer` runs or the moment the function returns? Show a 3-line example. (unit 3)
6. Fake or mock for a payment gateway in a unit test? Defend your choice. (unit 6)

**Explain** (Part A, top of main.go): Why is `run` written to take `args`, `stdout` and `stderr` instead of using `os.Args` and `os.Stdout` directly?

**If you get stuck:** this is a test, so there are no hints. Go back to the units instead: Part A draws
mostly on units 5 and 6, and each Part B question names its unit. The review table in section 4 of this
unit's notes lists what each unit expects you to be able to do.
