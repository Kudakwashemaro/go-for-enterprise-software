# Unit 1 · Basics: practice

> Notes: [NOTES.md](NOTES.md)

Run every command from the workbook root (the folder with `go.mod`). Sample input files go in `playground/`.

Take this page in order. Predict and Break it come first, because most drills turn on a
rule you'll have tested there in one line. The drills d1 to d9 each practise one or two ideas from the
notes; Lab 1 and the two exercises combine them, so leave those until the drills feel routine. Before
you save a task, run `gofmt -l`, `go vet` and `staticcheck` on its folder, and where the task gives a
sample output, save yours to a file and `diff` the two. A score under 7 comes with a short "Fix next"
list: work through it, save again, and the task is marked again.

## 1. Predict → `answers.md`

Writing your guess down before you run each item is what makes this work: a wrong guess points at the
exact rule to reread while the program is still one line long. Write `01-basics/answers.md`. For each
item, give your prediction first, then what actually happened.

- **P1.** `fmt.Printf("%5.1f|%-5d|%05d\n", 3.14159, 42, 42)`. Show the spaces.
- **P2.** `fmt.Printf("%q %v %T\n", "hi", 'A', 'A')`. Why is the second value a number?
- **P3.** `const c = 1 << 62`, then `fmt.Println(c / (1 << 60))`
- **P4.** In `const ( A = iota * 10; B; _; D )` (one name per line), what are A, B and D?
- **P5.** `fmt.Println(len("héllo"), '\x41', "\x41")`
- **P6.** `var i8 int8 = 127; i8++; fmt.Println(i8)`
- **P7.** `fmt.Println(-7/2, -7%2, 7%-2)`
- **P8.** `fmt.Println(0.1+0.2 == 0.3)`, then `a, b := 0.1, 0.2; fmt.Println(a+b == 0.3)`. Why do they differ?
- **P9.**
  ```go
  switch x := 5; {
  case x > 3:
      fmt.Print("a")
  case x > 4:
      fmt.Print("b")
  }
  ```
- **P10.**
  ```go
  outer:
  for i := range 3 {
      for j := range 3 {
          if j == 2 {
              continue outer
          }
          if i == 2 {
              break outer
          }
          fmt.Printf("%d%d ", i, j)
      }
  }
  ```
- **P11.** `s := "go"; for i := range len(s) { fmt.Print(s[i], " ") }; fmt.Println(string(s[0]) + "!")`
- **P12.** What exactly does `fmt.Print("x", 1, 2, "y", 3)` print? *Hint:* `Print` adds a space only between two operands that are both non-strings.
- **P13.** A file imports `"os"` and declares `n := 5` inside `main`, but uses neither. What happens when you build it? *Hint:* the compiler reports every problem it finds, not only the first.
- **P14.** Write one `Printf` that prints `3.14159` as `  3.14` (width 6, two decimals) and `255` as `0xff`, on one line. *Hint:* the `#` flag adds the `0x` prefix to `%x`.
- **P15.** Write a program that reads lines until the input ends and prints the longest one, quoted. *Hint:* loop on `in.Scan()` and keep the longest text so far.
- **P16.** Which of these are valid integer literals, and what are their values: `1_000`, `0x_1F`, `1__0`, `0b102`, `0o17`, `017`?
- **P17.** What are the values and types of `x` in `const x = 7 / 2` and of `y` in `y := 7 / 2.0`? *Hint:* mixed kinds take the later kind.
- **P18.** Someone splits a statement as `x := 1` on one line and `+ 2` on the next. What does the compiler say, and why? *Hint:* what is the last token of the first line?
- **P19.** Declare a type `Style` with flags `Bold`, `Italic` and `Underline` using `iota`, then set `Bold` and `Underline` and test for `Italic`. *Hint:* `1 << iota`.
- **P20.** `var x uint8 = 200; x += 100; fmt.Println(x)`. *Hint:* unsigned arithmetic is modulo 2⁸.
- **P21.** Given `n := 7` and `d := 2`, print `3.5`. *Hint:* both operands must be floats before you divide.
- **P22.** Why does `var a int32 = 5; var b int = a + 1` fail to compile, and how do you fix it?
- **P23.** For `x := 5`, what does `switch { case x > 3: fmt.Print("a"); fallthrough; case x > 10: fmt.Print("b"); default: fmt.Print("c") }` print? *Hint:* does `fallthrough` test the next case?
- **P24.** What does `x := 1; { x := x + 1; fmt.Print(x) }; fmt.Print(x)` print? *Hint:* where does the scope of the inner `x` begin?

## 2. Break it → `_break/<name>/main.go`

You'll meet each of these errors by accident sooner or later. Once you've caused it on purpose, you'll
know the cause the moment you see the message. Make each error happen, then paste the exact message from `go build` (or `go vet`, or the run, where the table says so) into `answers.md` under "Break it".

| Name | Make this happen |
|------|------------------|
| `string-plus-int` | `fmt.Println("age: " + age)` with `age := 36` |
| `keyword-as-name` | `var type = 1` |
| `missing-comma` | A multi-line slice literal without a comma after the last element |
| `typed-constant` | `const n int32 = 5`, then `var x int64 = n` |
| `not-representable` | `var b byte = 300` |
| `string-immutable` | `s := "hello"; s[0] = 'H'` |
| `string-from-int` | `n := 65; s := string(n)`. It builds: paste what `go vet` says |
| `divide-by-zero` | Divide an `int` by a variable holding 0. Paste the panic line and the stack line that names your file |
| `if-scope` | Use a variable from an `if` statement's init after the `if` ends |
| `shadowed-return` | In `func f() (err error)`, write `err := errors.New("x")` inside an `if` block, then a bare `return` in that block |
| `unused-label` | Declare a label and never use it |

## 3. Build (marked)

Put the logic in functions that `main` calls. Tests are optional in this unit and required from unit 6.

### d1-log-levels: filter a log by level

Folder: `01-basics/d1-log-levels/`

Define `type Level int` with `Debug`, `Info`, `Warn`, `Error` and `Fatal` from one `iota` block. Read a log
from standard input, and print only the lines at or above the level named in the first argument.

Save this as `playground/app.log`:

```
INFO server starting
DEBUG config loaded from /etc/app.yaml
WARN disk 85% full
ERROR payment gateway timeout
TRACE entering handler
INFO request served in 12ms
FATAL out of memory
```

```
$ go run ./01-basics/d1-log-levels WARN < playground/app.log
WARN disk 85% full
ERROR payment gateway timeout
FATAL out of memory
skipped 1 line with an unknown level
```

**Done when:**
- [ ] The levels come from one `iota` block, and filtering compares `Level` values, not strings.
- [ ] `parseLevel(s string) (Level, bool)` turns text into a level. `levelName(l Level) string` goes the other way and gives `Level(9)` for unknown values.
- [ ] An unknown level in the argument prints an error to standard error and exits with status 2.
- [ ] Lines with an unknown level are counted and reported at the end, as above.

**Explain** (comment at the top of main.go): Why does `Warn > Info` work, and what happens to saved numeric levels if someone adds a new level between `Debug` and `Info`?

**If you get stuck:** the `iota` block is in section 1 of the notes, Constants and iota, and both helper
functions are a `switch` (section 3). The common trap is comparing level names as strings:
alphabetically `ERROR` sorts before `WARN`, so a string filter would drop the errors. Turn text into a
`Level` as soon as you read it, and compare only `Level` values from then on.

### d2-permissions: Unix permission bits

Folder: `01-basics/d2-permissions/`

Define `type Perm uint8` with `Exec`, `Write` and `Read` as `1 << iota`, in that order, so the values match Unix
(x=1, w=2, r=4). Turn a three-digit mode into the `ls -l` string. Then show it after granting write to
everyone, and again after taking away exec.

```
$ go run ./01-basics/d2-permissions 754
754 = rwxr-xr--
+w  = rwxrwxrw-
-x  = rw-rw-rw-
```

**Done when:**
- [ ] `777` → `rwxrwxrwx`, `000` → `---------`, `640` → `rw-r-----`.
- [ ] Each digit becomes a `Perm` through rune arithmetic (`Perm(c - '0')`).
- [ ] Granting uses `|`, revoking uses `&^`, and testing uses `p&Read != 0`.
- [ ] `758`, `12` and `abc` are rejected with a message on standard error and exit status 2.

**Explain:** What does `&^` do, and why is `p&Write != 0` the test for one flag?

**If you get stuck:** section 1 builds a `Perm` type the same way, and Operators covers `|`, `&` and
`&^`. This task numbers the flags in the opposite order to the notes, so here `Exec` gets 1. Each digit
of the mode is one `Perm`, so a small function that turns one `Perm` into three characters does most of
the work; check that a digit is between `'0'` and `'7'` before you convert it.

### d3-temperature: types that don't mix

Folder: `01-basics/d3-temperature/`

```
$ go run ./01-basics/d3-temperature 100 C
100.00°C = 212.00°F = 373.15K
$ go run ./01-basics/d3-temperature -40 f
-40.00°F = -40.00°C = 233.15K
$ go run ./01-basics/d3-temperature -500 C
temperature: -500.00°C is below absolute zero          (standard error, status 2)
```

**Done when:**
- [ ] `Celsius`, `Fahrenheit` and `Kelvin` are three defined types. Values convert only through functions such as `cToF(c Celsius) Fahrenheit`.
- [ ] The unit is case-insensitive (`C`, `c`, `F`, `K`), and anything else is an error.
- [ ] Parsing uses `strconv.ParseFloat`, and its error is reported.
- [ ] Temperatures below absolute zero (0 K) are rejected.
- [ ] Bad input prints to standard error and exits with status 2.

**Explain:** `Celsius` and `Fahrenheit` both have underlying type `float64`. Why does `c + f` not compile, and why is that a good thing?

**If you get stuck:** section 1's Defined types, assignability and conversions shows `Celsius` and
`CToF`. Convert the input to one unit first and derive the other two from it, so you write a few small
conversion functions rather than one for every pair. Normalise the unit's case once, before the
`switch` that picks it.

### d4-money: money in cents

Folder: `01-basics/d4-money/`

Add up prices given as arguments, add 15% VAT, and print the result, without ever storing money in a `float64`.

```
$ go run ./01-basics/d4-money 19.99 19.99 19.99 4.50 4.50
subtotal:  68.97
VAT 15%:   10.35
total:     79.32
(float64 would say 0.1 + 0.2 = 0.30000000000000004)
```

**Done when:**
- [ ] `parseCents(s string) (int64, error)` accepts `12`, `12.3` and `12.34`, and rejects `12.345`, `abc`, `""` and `-1`.
- [ ] `formatCents(c int64) string` always shows two decimals (`0.30`, `12.00`).
- [ ] VAT rounds half up with integer arithmetic: `(subtotal*15 + 50) / 100`.
- [ ] Prices `0.1` and `0.2` give a subtotal of `0.30`.
- [ ] The only float in the program is the one-line demonstration at the end.

**Explain:** Why is `float64` a poor type for money, and what happens to the VAT if you leave out the `+ 50`?

**If you get stuck:** parse a price as text, never through `ParseFloat`: split it at the `.` with
`strings.Cut` (section 2) and turn the two parts into integers separately. Watch `12.3`, where one digit
after the point means 30 cents, not 3. Section 1's Operators says why the money stays in `int64`.

### d5-text-stats: bytes, runes and letters

Folder: `01-basics/d5-text-stats/`

Take text from the arguments (joined with spaces) and describe it:

```
$ go run ./01-basics/d5-text-stats "Héllo, 世界 42"
bytes: 17  runes: 12
letters: 7  digits: 2  spaces: 2  other: 1
upper: HÉLLO, 世界 42
reversed: 24 界世 ,olléH
```

**Done when:**
- [ ] The output matches the sample above exactly.
- [ ] The rune count uses `utf8.RuneCountInString`, and the categories use the `unicode` package.
- [ ] Reversing goes through `[]rune` and is a function of its own.
- [ ] With no arguments it prints a usage line and exits with status 2.

**Explain:** Why does reversing the string byte by byte break `é` and `世`?

**If you get stuck:** section 2 has every function you need, from `utf8.RuneCountInString` to the
`unicode.Is…` family and the `[]rune` round trip. Walk the text with `range` so you get runes, not
bytes; each rune falls into exactly one category, so a `switch` with no expression fits. `len` gives
the first number in the sample, not the second.

### d6-calendar: print a month

Folder: `01-basics/d6-calendar/`

```
$ go run ./01-basics/d6-calendar 2026 12
   December 2026
Su Mo Tu We Th Fr Sa
       1  2  3  4  5
 6  7  8  9 10 11 12
13 14 15 16 17 18 19
20 21 22 23 24 25 26
27 28 29 30 31
```

**Done when:**
- [ ] The December 2026 output matches the sample exactly. Save it to a file and `diff` it. No line ends with spaces.
- [ ] The title is centred over the 20-character week line.
- [ ] February 2028 shows 29 days, and February 2027 shows 28.
- [ ] With no arguments it shows the current month. A month outside 1–12, or a bad number, prints an error and exits with status 2.
- [ ] The weekday comes from `time.Date(...).Weekday()`, and the number of days isn't hard-coded per month.

**Explain:** How did you put day 1 under the right weekday, and how did you find the number of days in the month?

**If you get stuck:** let the `time` package do the calendar work (`go doc time.Date` is worth reading
in full), and keep your own code to the layout, with the Printf widths from section 4. Every day takes
the same width. The trap is trailing spaces: the last day of each week, and of the month, must end its
line, so decide where the separator between days goes before you write the loop.

### d7-shadow-bug: fix a real bug

Folder: `01-basics/d7-shadow-bug/`

Copy this program in as it is. Predict its output in the Explain comment, run it, then fix it.

```go
package main

import (
	"fmt"
	"strconv"
)

func parseAll(inputs []string) (total int, err error) {
	for _, s := range inputs {
		n, err := strconv.Atoi(s)
		if err != nil {
			break
		}
		total += n
	}
	return total, err
}

func main() {
	total, err := parseAll([]string{"1", "2", "x", "4"})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("total:", total)
}
```

**Done when:**
- [ ] The fixed program prints `error: strconv.Atoi: parsing "x": invalid syntax`.
- [ ] The fix is small: no renamed variables such as `err2`. Make the existing code use the right `err`.
- [ ] `main` also calls it with `[]string{"1", "2", "4"}`, which prints `total: 7`.

**Explain:** Why did the original print `total: 3` and no error?

**If you get stuck:** this is the bug from section 3's Blocks, scope and the shadowing bug, inside a
loop this time. Put the cursor on each `err` in VS Code: gopls highlights every use of the same
variable, which shows you which `err` the `return` reads. The Done-when rules out a new name, so the
fix is in how the loop declares its variables.

### d8-receipt: a shop receipt

Folder: `01-basics/d8-receipt/`

Print a receipt for three items whose name, quantity and unit price are held in variables. Compute each
line total and the grand total. Don't type them in.

```
ITEM                 QTY     PRICE     TOTAL
Bread                  2      1.50      3.00
Milk 2L                1      2.25      2.25
Coffee beans 500g      1     12.99     12.99
--------------------------------------------
TOTAL                                  18.24
```

**Done when:**
- [ ] The output matches the receipt above character for character.
- [ ] The columns come from Printf widths (`%-20s`, `%3d`, `%9.2f`), not from spaces typed into strings.
- [ ] The rule line is built with `strings.Repeat`, and its width is a named constant.
- [ ] Line totals and the grand total are computed.

**Explain:** What do `%-20s` and `%9.2f` each do, and what does `Printf` print if an argument doesn't match its verb?

(The prices are `float64` here so you can practise the float verbs. `d4-money` shows why real money code uses integer cents.)

**If you get stuck:** section 4's verb table and the paragraph under it explain widths, `-` and
precision. Count each column's width in the sample, from the start of one column to the start of the
next, and give the header and the item lines the same widths. If one column is off by one, put the two
format strings one above the other and compare them.

### d9-wc: count lines and words in files

Folder: `01-basics/d9-wc/`

With no arguments, count standard input. With file names, count each file, report a file that can't be
opened and carry on, and print a total when more than one file was named.

Save this as `playground/poem.txt` (four lines, the third one empty):

```
Clear is better than clever.
Errors are values.

Don't just check errors, handle them gracefully.
```

```
$ go run ./01-basics/d9-wc < playground/poem.txt
     4     15

$ go run ./01-basics/d9-wc playground/poem.txt nope.txt playground/app.log
     4     15 playground/poem.txt
wc: open nope.txt: no such file or directory          (standard error)
     7     28 playground/app.log
    11     43 total
```

**Done when:**
- [ ] One function counts any `io.Reader` (`func count(r io.Reader) (lines, words int, err error)`), and both standard input and files go through it.
- [ ] The counts match `wc -lw` for the same files. Words are split with `strings.Fields`.
- [ ] Each file is opened with `os.Open` and closed by a `defer` in a small per-file function, not left open until `main` ends.
- [ ] A missing file prints the `os.Open` error to standard error, the other files are still counted, and the exit status is 1 (check `echo $?` on the built binary).
- [ ] `in.Err()` is checked, and empty input (`< /dev/null`) prints zeros.

**Explain:** What does `Scan()` return when the input ends, and what does checking `in.Err()` catch that the loop can't?

**If you get stuck:** section 4's Files fragment has the shape: open, check, defer the close, scan,
check `Err`. Write `count` first and try it on standard input; after that, a small per-file function
opens the file, defers the close and calls `count`. When an open fails, report it, remember that it
happened and carry on; choose the exit status at the end, after the total.

### lab1-checkdigits: Types, Strings and Control (GO7 Lab 1)

Folder: `01-basics/lab1-checkdigits/`

Card numbers and ISBNs end in a **check digit** that catches typing mistakes. Read lines of the form
`kind code` from standard input and say whether each code is valid. If it isn't, give the check digit it
should end with, or say what's wrong with it.

The three kinds:

- **luhn** (card numbers). Leave out the last digit (the check digit). Starting from the rightmost
  remaining digit and moving left, double every second digit, beginning with that rightmost one. If a
  doubled digit is more than 9, subtract 9. Add up all the remaining digits. The check digit is
  `(10 - sum%10) % 10`. At least 2 digits are needed.
- **isbn10**: 10 characters. The first 9 are digits d1…d9, and the check character is
  `(11 - (10·d1 + 9·d2 + … + 2·d9) % 11) % 11`, written `X` when it's 10.
- **isbn13**: 13 digits. Weight the first 12 by 1, 3, 1, 3, …. The check digit is `(10 - sum%10) % 10`.

Spaces and hyphens inside a code are ignored. Positions count from 1 in the code without them.

Save this as `playground/codes.txt` (line 7 is empty):

```
luhn 4539 3195 0343 6467
luhn 4539 3195 0343 6468
isbn10 0-306-40615-2
isbn10 0-8044-2957-X
isbn13 978-0-306-40615-7
isbn13 978-0-306-40615-8

luhn 7
upc 0360 0029 1452
isbn10 0-306-4O615-2
isbn13 978-0-306-40615
```

```
$ go run ./01-basics/lab1-checkdigits < playground/codes.txt
LINE  KIND    CODE                     RESULT
   1  luhn    4539 3195 0343 6467      valid
   2  luhn    4539 3195 0343 6468      invalid: check digit should be 7
   3  isbn10  0-306-40615-2            valid
   4  isbn10  0-8044-2957-X            valid
   5  isbn13  978-0-306-40615-7        valid
   6  isbn13  978-0-306-40615-8        invalid: check digit should be 7
   8  luhn    7                        error: too short
   9  upc     0360 0029 1452           error: unknown kind "upc"
  10  isbn10  0-306-4O615-2            error: bad character 'O' at position 6
  11  isbn13  978-0-306-40615          error: want 13 characters, got 12
10 codes: 4 valid, 2 invalid, 4 errors
```

(Line 10 has a capital letter O where a zero belongs.)

**Done when:**
- [ ] The output matches the sample character for character (`diff` it). Blank lines are skipped, but line numbers still match the file.
- [ ] `type Kind int` has `Luhn`, `ISBN10` and `ISBN13` from one `iota` block, and `parseKind(s string) (Kind, bool)` reads the first word.
- [ ] Each algorithm is its own function returning the expected check character, and one `switch` on the `Kind` picks it.
- [ ] Digits become numbers through rune arithmetic (`int(r - '0')`), not `strconv`, and the code is walked with `range` (runes, not bytes).
- [ ] The columns come from Printf widths. Input is read with `bufio.Scanner`, and `Err()` is checked.
- [ ] `printf 'luhn 7992 7398 713\n' | go run ./01-basics/lab1-checkdigits` reports `valid` (the Luhn example from Wikipedia).
- [ ] `gofmt -l`, `go vet` and `staticcheck` are clean.

**Explain:** What does `int(r - '0')` compute for the rune `'7'`, and why would using byte positions (`code[i]`) give the wrong position in the error message if a code contained `é`?

**If you get stuck:** build one algorithm at a time and test it on its valid sample lines before you
add the next; the Wikipedia Luhn example in the Done-when is a good first case. Clean each code before
you compute (drop spaces and hyphens, check every character, allow `X` only at the end of an ISBN-10),
so the check-digit functions only ever see digits. Rune arithmetic and `range` over a string are in
section 2 of the notes, and the `Kind` type is the `iota` enum from section 1.

### ex1-grades: Grades

Folder: `01-basics/ex1-grades/`

Read a class list from standard input, one student per line, until the input ends. Each line holds a
name and a mark separated by spaces. The mark is the last word and the name is everything before it, so
`Tariro Moyo 78` is a valid line. Report and skip bad lines, then print a table of names, marks and
letter grades, with a summary below it.

Save this as `playground/class.txt`:

```
Tariro Moyo 78
Ada Lovelace 91

Grace 64
Linus
Ken Thompson abc
Rob Pike 104
Barbara Liskov 49
Alan Turing 91
```

**Done when:**
- [ ] Blank lines are skipped silently. Lines 5, 6 and 7 are each reported with their line number and the reason: one word only, the `strconv.Atoi` error, and a mark outside 0–100.
- [ ] The table shows name, mark and grade (A ≥ 80, B 70–79, C 60–69, D 50–59, F < 50), lined up with Printf widths.
- [ ] The summary shows the count, the average to two decimals, and the highest and lowest marks with names. On a tie, the earlier student is reported (Ada, not Alan).
- [ ] With no valid lines, it prints a message instead of the report.
- [ ] The program is split into two files in the folder (reading and reporting), both `package main`.

**Explain:** Why must the total be converted to `float64` *before* dividing, and what would `float64(total / count)` print for the class list above?

**If you get stuck:** a name can contain spaces, so the mark is the last word and the name is
everything before it; the `strings` functions in section 2 get you there. Both files are
`package main` in one folder, so run it with `go run ./01-basics/ex1-grades`: naming one file fails
with `undefined` (unit 0). For the tie rule, ask whether the comparisons that update the highest and
lowest marks should be strict (`>`, `<`) or not.

### ex2-units: Units

Folder: `01-basics/ex2-units/`

Show byte sizes and durations in units a person can read, and show where Go's exact constants end and
fixed-size variables begin. The `String()` method is a preview of unit 4: write it as
`func (b ByteSize) String() string { … }`, and `fmt` calls it whenever it prints a `ByteSize`.

**Done when:**
- [ ] `ByteSize` (underlying `float64`) has `KB` … `YB` from one `iota` expression, `1 << (10 * (iota + 1))`.
- [ ] `String()` uses the largest unit not bigger than the value, with two decimals (`1.50 MB`). Below 1 KB it prints whole bytes (`512 B`).
- [ ] There's a table of sizes from 512 B to 3 YB, and a table of `time.Duration` values in seconds, minutes and hours.
- [ ] It shows an untyped constant larger than `int64` giving an exact result, next to the same powers of 1024 in an `int64` variable wrapping around.

**Explain:** Why does `ZB` compile as a constant but print `0` when you compute it step by step in an `int64` variable, and why must `String()` not format its receiver with `%v`?

**If you get stuck:** section 1's Constants and iota has a `KB`, `MB`, `GB` block built the same way;
this one starts from `iota + 1`, so it needs no `_` line. The demonstration draws on two parts of
section 1, Constants and iota and Operators, so reread both before you write it. In `String()`, a
`switch` that tests the largest unit first picks the unit, and `go doc time.Duration` lists the methods
the duration table needs.
