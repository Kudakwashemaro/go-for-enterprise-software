# Unit 1 · Basics

> After this unit you can declare and convert values of every basic type, use constants and `iota`,
> work with strings as bytes and runes, write every Go control structure without scope bugs, and
> read and write text from standard input, files and the command line.

| | |
|-|-|
| **GO7 topics** | Basic types, constants and operators · Strings, bytes and runes · Control flow and declarations · Formatted and file I/O |
| **Spec** | Lexical elements; Constants; Variables; Types; Properties of types and values; Expressions (operators, conversions); Statements; Blocks; Declarations and scope |
| **Practice** | [README.md](README.md): 9 drills, Lab 1, Exercises 1 and 2 |

## Before you start

From unit 0 you bring the working loop: `go run .` in a task folder, reading the first compiler error
first, and the shape of [a first real program](../00-workflow/NOTES.md#3-a-first-real-program), with the
logic in a function that `main` calls. Every task in this unit uses that shape.

This unit covers a lot of ground, and much of it will look familiar if you've used C, Java or
JavaScript. That familiarity is the risk. The hard parts are the places where Go refuses to guess for
you: it converts no numbers on its own, a string is bytes rather than characters, and `:=` inside a
block makes a new variable instead of changing the one outside. Learning these rules costs you some
compile errors and a few surprises now, and saves you from programs that run and print the wrong
answer later.

A good way through:

1. Watch the ★ videos.
2. Read one section at a time with `playground/` open. Run the complete programs, then change one thing
   and predict the new output before you run it again.
3. Answer Check yourself without looking. A question you miss tells you which section to reread.
4. Then start the [practice](README.md), with Predict and Break it before the drills.

## Watch

| | Video | Who | Length |
|-|-------|-----|--------|
| ★ | [Go Class 03: Basic Types](https://www.youtube.com/watch?v=NNLpEPb2ddE) | Matt Holiday | 29:15 |
| ★ | [Go Class 04: Strings](https://www.youtube.com/watch?v=nxWqANttAdA) | Matt Holiday | 22:07 |
| ★ | [Go Class 06: Control Statements; Declarations & Types](https://www.youtube.com/watch?v=qpHLhmoV3BY) | Matt Holiday | 40:42 |
| ★ | [Go Class 07: Formatted & File I/O](https://www.youtube.com/watch?v=dqEtGT-dxoY) | Matt Holiday | 40:10 |

## Read

- [LGWT: Integers](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/integers) and [Iteration](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/iteration): two short test-first chapters, the second with your first benchmark.
- Go by Example, one screen each: [Values](https://gobyexample.com/values), [Variables](https://gobyexample.com/variables), [Constants](https://gobyexample.com/constants), [Strings and Runes](https://gobyexample.com/strings-and-runes), [For](https://gobyexample.com/for), [If/Else](https://gobyexample.com/if-else), [Switch](https://gobyexample.com/switch), [String Formatting](https://gobyexample.com/string-formatting), [Reading Files](https://gobyexample.com/reading-files), [Writing Files](https://gobyexample.com/writing-files), [Line Filters](https://gobyexample.com/line-filters).
- [Go blog: Constants](https://go.dev/blog/constants): why untyped constants behave like exact numbers.
- [Go 101: Basic types and their value literals](https://go101.org/article/basic-types-and-value-literals.html): every literal form and its limits.
- [Go blog: Strings, bytes, runes and characters](https://go.dev/blog/strings): the article to reread when UTF-8 surprises you.
- [Go blog: Declaration syntax](https://go.dev/blog/declaration-syntax): why Go writes `x int`, not `int x`.

## 1. Basic types, constants and operators

Every program is built from these values, and most of Go's surprises for newcomers live here: where a
statement ends, which numbers can be mixed, and what happens when a number gets too big for its type.
Take this section slowly, because the rest of the course leans on it.

### The words of the language

You rarely think about how the compiler reads your text, except when it reads it differently from how
you meant it. That's what this part is for.

The compiler first cuts source into **tokens**: identifiers, keywords, operators and punctuation, and
literals. The longest valid token wins, so `x<-1` is `x`, `<-`, `1`. Comments are `//` to
the end of the line or `/* … */`, which doesn't nest. A comment directly above a declaration is its
doc comment, which `go doc` shows.

Go's grammar ends statements with semicolons, as C's does, but you never type them. **Semicolons are
inserted for you** at the end of a line whose last token is an identifier, a literal,
`break continue fallthrough return`, `++ --` or `) ] }`. That keeps the code clean, at the price of two
rules about where a line may break:

- `{` must stay on the line of `func`, `if`, `for` or `switch`. On the next line, a semicolon is inserted before it.
- A multi-line list needs a trailing comma, and a continued expression must break *after* an operator:
  `total := 1 +` then `2` on the next line.

The brace and comma mistakes show up as a `syntax error` that mentions a newline or a semicolon you never
typed. When you see one, look at how the line ends.

**Identifiers** are a letter (Unicode letters and `_` count) followed by letters and digits. Go style is
mixedCaps (`userCount`), never `user_count`, and the case of the first letter matters: an upper-case
first letter exports the name from its package (unit 5).
`int`, `len`, `true` and `nil` are *predeclared* identifiers, not keywords, so you *can* declare a
variable called `len`. Don't: it hides the built-in for the rest of the block, and the next `len(s)`
fails with a confusing message. Go has 25 **keywords**, about half as many as Java: no `class`, `while`, `try` or `this`.
New **operators** for a Java programmer: `:=`, `&^` (AND NOT), `<-` (channels), `~` (generics). Gone: `?:`, `>>>`, `instanceof`.

**Literals**:

| Kind | Examples | Watch out |
|------|----------|-----------|
| integer | `42`, `1_000_000`, `0b1010`, `0o600`, `0xFF` | `0600` is octal 384. Write `0o600` when you mean octal |
| float, imaginary | `72.4`, `.25`, `1e6`, `0x1p-2`, `3+4i` | `1e6` prints as `1e+06` |
| rune | `'a'`, `'é'`, `'\n'`, `'\x41'`, `'\u00e9'` | a rune is an integer (`int32`), the code point |
| string | `"tab\t"`, `` `C:\raw\path` `` | `\xNN` is one byte; `\u00FF` is a character (2 bytes) |

### Variables, zero values and assignment

Go gives you two ways to declare a variable, `var` and `:=`, and you'll use both in almost every
function. Here they are side by side, with the rules after the code:

```go
// fragment
var appName = "grades" // package level: only var works, never :=

func main() {
	var count int       // no value: the zero value, 0
	var city = "Harare" // the type comes from the value
	ratio := 0.75       // short form: inside functions only
	a, b := 1, 2
	a, b = b, a                  // the right side is evaluated first: a swap
	n, err := strconv.Atoi("12") // 12 <nil>
	m, err := strconv.Atoi("x")  // legal: m is new, err is only reassigned
	_, err2 := strconv.Atoi("7") // _ throws a value away
	fmt.Println(appName, count, city, ratio, a, b, n, m, err, err2)
	// grades 0 Harare 0.75 2 1 12 0 strconv.Atoi: parsing "x": invalid syntax <nil>
}
```

- `x := v` must declare at least one *new* variable on its left. Otherwise you get `no new variables on left side of :=`.
  It works only inside functions, because at package level every declaration starts with a keyword
  (`var`, `const`, `func`, `type`).
- Every variable starts at its type's **zero value**: `false`, `0`, `""`, or `nil` for pointers, slices,
  maps, channels, functions and interfaces. Arrays and structs are zeroed field by field.
  Go never hands you uninitialized memory, so it has no "uninitialized variable" errors, and good types
  make the zero value useful: an empty `strings.Builder` is ready to write to.
- Tuple assignment evaluates every right-hand value first, so `a, b = b, a` swaps without a temporary
  variable. `_` takes a value and discards it.

### The basic types

| Type | Notes |
|------|-------|
| `bool` | `true`, `false`. No truthiness: `if n` with an `int` doesn't compile |
| `int8 int16 int32 int64`, `uint8 … uint64` | fixed sizes. `byte` = `uint8`, `rune` = `int32` (aliases) |
| `int`, `uint`, `uintptr` | 64 bits on 64-bit machines. Use `int` for counts and indexes: `len` returns it |
| `float32`, `float64` | IEEE 754, about 7 and 15–16 digits. Use `float64` |
| `complex64`, `complex128` | `real(c)`, `imag(c)` |
| `string` | immutable bytes, normally UTF-8 (section 2 below) |

`int` and `int64` are *different types*, even where both are 64 bits, so a value of one never goes into
the other without a conversion. Coming from C, that feels fussy. It's deliberate: the Go FAQ says the
convenience of automatic numeric conversion is outweighed by the confusion it causes, such as not
knowing whether an expression is signed or how big its result can get.

### Constants and iota

A constant is a compile-time value: a literal, a `const` name or a constant expression.
Constants are **untyped** until used. An untyped constant takes whatever type the context needs, as long as
the value fits, so `const n = 10` can initialize an `int`, a `float64` and a `byte`. Where no type is asked
for, it gets its default type: `bool`, `rune`, `int`, `float64`, `complex128` or `string`. Untyped
numeric constants are **exact**, with no size limit. Only a *typed* result must fit. That's what lets
you write `2 * time.Second` without a conversion: the untyped `2` becomes a `time.Duration`.

`iota` is the line index inside one `const ( … )` block, starting at 0. A line with no expression repeats
the previous line's type and expression with the new `iota`:

```go
// Untyped constants, iota, bit flags and exact constant arithmetic.
package main

import "fmt"

type Perm uint8

const (
	Read  Perm = 1 << iota // 1: the type and expression repeat on each line
	Write                  // 2
	Exec                   // 4
)

const (
	_  = iota // skip 0
	KB = 1 << (10 * iota)
	MB
	GB
)

const Huge = 1 << 100 // exact: no integer type could hold it

func main() {
	p := Read | Write
	fmt.Printf("%03b write=%t exec=%t\n", p, p&Write != 0, p&Exec != 0)
	p &^= Write // AND NOT clears a bit
	fmt.Printf("%03b\n", p)
	fmt.Println(KB, MB, GB, Huge>>98)
	fmt.Println(0.1+0.2 == 0.3) // constant arithmetic is exact
	const half float64 = 3 / 2  // integer division happens first
	fmt.Println(half)
}
```

Output:
```
011 write=true exec=false
001
1024 1048576 1073741824 4
true
1
```

The enum idiom is a defined type plus an `iota` block. Nothing stops `Weekday(42)`, so validate values
that come from outside. A `String()` method makes `fmt` print names (a preview of unit 4).
A typed constant is never converted for you: `const limit int32 = 100; var t int64 = limit` fails.

### Defined types, assignability and conversions

`type Celsius float64` **defines** a new type with the same underlying type. `type C = float64` is an
**alias**, another name for the same type. Defined types are how you let the compiler catch mix-ups:
a `Celsius` can't be passed where a `Fahrenheit` is wanted, even though both are `float64` underneath.

A value is assignable only between identical types, with a few exceptions: an untyped constant that
fits, `nil` for reference types, and an interface it implements. Operators other than shifts and
comparisons need identical operand types. So `price * count` with a `float64` and an `int` is an error,
and you write the conversion `T(x)` yourself:

```go
// fragment: results in the comments
type Celsius float64
type Fahrenheit float64

func CToF(c Celsius) Fahrenheit { return Fahrenheit(c*9/5 + 32) }

CToF(100)                          // 212: the untyped 100 becomes a Celsius
x := 2.99
int(x), int(-x)                    // 2 -2: truncates toward zero
uint8(big)                         // 44 when big is 300: only the low 8 bits survive
n / d                              // 3 for n, d := 7, 2
float64(n) / float64(d)            // 3.5
float64(n / d)                     // 3: the integer division happened first
string(rune(65)), strconv.Itoa(65) // "A" "65"
strconv.ParseFloat(" 3.5", 64)     // 0 and an error: parsers don't trim spaces
```

Conversions of *variables* never fail at run time, and they never report overflow. A
*constant* must fit, so `uint8(300)` and `int(2.5)` are compile errors. Where you convert matters as
much as whether you do: `float64(n / d)` converts a result the integer division has already cut short,
so convert the operands, not the result.

`string(n)` on an `int` gives the character with that code point, not digits. `go vet` flags it, and
`strconv.Itoa`, `strconv.Atoi` and `strconv.ParseFloat` are what you want. Every parse returns
`(value, error)`, because text from outside can always be wrong: check the error.

### Operators

Most operators behave as they do in C or Java. The fragment collects the places where they don't, or
where the result surprises people the first time:

```go
// fragment: results in the comments
-7/2, -7%2, 7%-2           // -3 -1 1: truncation toward zero; % takes the dividend's sign
var small int8 = 127
small++                    // -128: wraps around at run time, no panic
-16>>2, uint8(0xF0)>>4     // -4 15: arithmetic vs logical shift
0b1100 &^ 0b1010           // 4 (0b0100): AND NOT clears bits
a, b := 0.1, 0.2
a+b, a+b == 0.3            // 0.30000000000000004 false
math.Abs(a+b-0.3) < 1e-9   // true: compare floats with a tolerance
1/zero, zero/zero          // +Inf NaN for zero := 0.0
"Zebra" < "apple"          // true: byte order, upper case first
```

- **Arithmetic**: integer `/` truncates toward zero. Dividing by a zero *variable* panics
  (`integer divide by zero`), and dividing by a zero constant doesn't compile. Precedence, tightest first:
  `* / % << >> & &^`, then `+ - | ^`, then comparisons, then `&&`, then `||`.
- **Bits**: `^x` is Java's `~x`. `>>` keeps the sign for signed types, so Go has no `>>>`.
- **Overflow** wraps silently at run time, in a defined way (unlike C). In constants it's a compile error.
  Nothing warns you at run time, so pick a type wide enough for the values you expect.
- **Comparison and floats**: strings compare byte by byte. Compare floats with a tolerance.
  Float division by zero gives `±Inf` or `NaN`, and `NaN != NaN`. **Never store money in a float**: use `int64` cents.
  Most decimal fractions, `0.1` among them, have no exact binary form, so float sums drift by tiny
  amounts, and in money those amounts show up as a cent out.

## 2. Strings, bytes and runes

Text is where programs meet people, and people write `é`, `世` and emoji. Go stores text as UTF-8,
which is compact and the encoding the web uses, but it means one character is not always one byte.
Nearly every string bug in Go comes from forgetting that.

A `string` is an immutable sequence of **bytes**, usually UTF-8, where one character takes one to four
bytes. `len(s)` counts bytes, `s[i]` is a `byte` (`uint8`), and `for i, r := range s` decodes UTF-8 and
gives the byte offset and the **rune** (`int32` code point). A rune literal like `'é'` is a number,
233, written in a form you can read. Because strings can't change, Go can share one string between
many variables and substrings without copying, and use strings safely as map keys.

```go
// A string is read-only bytes, usually UTF-8; range decodes runes.
package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := "héllo, 世界"
	fmt.Println(len(s), "bytes,", utf8.RuneCountInString(s), "runes")
	fmt.Println(s[1], s[2], s[1:3]) // indexing gives bytes; é is two of them
	for i, r := range s {           // i is a byte offset, r a rune (int32)
		fmt.Printf("%d:%c ", i, r)
	}
	fmt.Println()
	r := []rune(s) // copy out to change characters
	r[0] = 'H'
	fmt.Println(string(r), []byte("hé"), 'é', string('é'))
	raw := `C:\new\table` // raw: backslashes are plain characters
	fmt.Println(raw, len("\xff"), len("\u00ff"))
}
```

Output:
```
14 bytes, 9 runes
195 169 é
0:h 1:é 3:l 4:l 5:o 6:, 7:  8:世 11:界 
Héllo, 世界 [104 195 169] 233 é
C:\new\table 1 2
```

- The offsets jump (1 → 3, 8 → 11) because `é` is 2 bytes and `世` is 3. Invalid UTF-8 decodes as
  U+FFFD and `range` moves on one byte.
- `s[0] = 'H'` doesn't compile, because strings are immutable. Build a new string, or convert to
  `[]byte`/`[]rune`, change the copy and convert back.
- **Interpreted** `"…"` literals process escapes. **Raw** `` `…` `` literals don't, can span lines and
  suit regexps, Windows paths, JSON and SQL.
- Count characters with `utf8.RuneCountInString`. Index characters through `[]rune(s)`. Classify them
  with `unicode.IsLetter`, `IsDigit`, `IsSpace`, `IsUpper` and `ToUpper`.

The **strings** package does the everyday work, so look there before you write a loop over characters.
Concatenating with `+` in a loop copies everything built so far each time, because every `+` makes a
new string, so use a `strings.Builder` instead:

```go
// fragment: the result of each call is in the comment
strings.Fields("  the quick   brown fox ")      // [the quick brown fox]
strings.Join([]string{"a", "b"}, "-")            // "a-b"
strings.Split("a,b,,c", ",")                     // [a b  c]: four pieces
strings.ToUpper("héllo")                         // "HÉLLO"
strings.Contains("golang", "lang")               // true
strings.TrimSpace("  x \n")                      // "x"
strings.EqualFold("Go", "GO")                    // true
strings.Repeat("=", 5)                           // "====="
before, after, found := strings.Cut("k=v", "=") // "k" "v" true

var sb strings.Builder
for _, r := range "a1 B2" {
	if unicode.IsLetter(r) {
		sb.WriteRune(unicode.ToUpper(r))
	}
}
sb.String() // "AB"
```

`strings.Fields` splits on runs of white space. `strings.Split` keeps empty pieces (`"a,b,,c"` gives
four), which is what you want for CSV-like fields and a trap for words separated by more than one space.
Moving between forms: `[]byte(s)`, `[]rune(s)` and `string(b)` copy. `string(rune(65))` is `"A"`, while
`strconv.Itoa(65)` is `"65"`.

## 3. Control flow and declarations

Go has fewer control structures than most languages: one loop, an `if`, and a `switch` that does more
than C's. Fewer forms means less to learn, but each has a rule or two that catches people, and the
scope rules at the end of the section cause real bugs in production code.

**Declarations read left to right**: `var x int`, `func f(a, b int) (int, error)`. The name comes first,
then the type, so a complicated type reads in order. That's the point of the *Declaration syntax* blog.

**if** needs no parentheses and always needs braces, so there's no dangling-`else` ambiguity and no
one-line `if` that grows a second line outside its braces. It may start with one simple statement, whose
variables live only in the `if` and its `else` branches. `if v, err := f(); err != nil { … }` is
the most common line in Go. Using `v` after the `if` ends gives `undefined: v`; declare it before the
`if` when you need it later.

**for** is the only loop. Go has no `while` or `do`, because `for` already covers them:
`for init; cond; post {}`, `for cond {}` (the while loop), `for {}`
(forever, until `break` or `return`) and `for i := range n {}` (0 to n−1, Go 1.22). **range** also walks
arrays, slices, strings, maps and channels:

| Range over | 1st value | 2nd value |
|------------|-----------|-----------|
| array, slice | index | a *copy* of the element |
| string | byte offset | rune |
| map | key | value. Order is random: sort the keys if it matters |
| channel | element | none |
| integer `n` | 0 … n−1 | none |

The value variable is a copy, so to change elements write `for i := range s { s[i] *= 10 }`. The range
expression is evaluated once, so appending inside the loop doesn't lengthen it.

**switch** runs the first matching case and stops. There is no `break` to write and no automatic fall-
through, which removes C's classic bug of a forgotten `break` running into the next case. A case may
list several values, and cases may be any expressions. With no switch
expression it switches on `true`, which is the idiomatic `if-else` chain:

```go
// fragment
func grade(mark int) string {
	switch { // no expression: the first true case runs, no break needed
	case mark >= 80:
		return "A"
	case mark >= 50:
		return "pass"
	default:
		return "F"
	}
}

if n, err := strconv.Atoi(input); err != nil { // n and err live only in the if/else
	fmt.Println("bad input:", err)
} else {
	fmt.Println(n, grade(n)) // "85" → 85 A
}
```

**Labels, break, continue, fallthrough, goto**. `break` ends the innermost `for`, `switch`
or `select`. `continue` starts the next iteration of the innermost `for`. Put a label on an outer loop
(`Search: for …`) and `break Search` or `continue Search` acts on it.

Watch out: **`break` inside a `switch` leaves only the switch**, so the loop around it runs on, and you
need a labelled break to stop the loop. This catches most people at least once, typically in a loop
that reads commands and switches on them. An unused label is a compile error. `fallthrough` runs the next clause's body *without testing
its case*, and it's rare. `goto` can't jump over a variable declaration or into a block, and you'll only
meet it in generated code.

**Each iteration has its own loop variable** (Go 1.22). Closures created in a loop capture
different variables. Before 1.22 the whole loop shared one variable, and closures or goroutines started
in the loop all saw its last value, a bug that caught Go programmers for years. Old code that writes
`i := i` inside a loop was working around that behaviour:

```go
// fragment
var prints []func()
for i := 0; i < 3; i++ {
	prints = append(prints, func() { fmt.Print(i, " ") })
}
for _, p := range prints {
	p() // prints 0 1 2 (before Go 1.22: 3 3 3)
}
```

### Blocks, scope and the shadowing bug

Scope decides which variable a name refers to at each point in the program. Most of the time you never
think about it. The case that bites is a `:=` inside an inner block, so this part builds up to that.

A name's **scope** is set by the block it is declared in: universe (`int`, `len`), package, file (imports),
function, the implicit blocks of `if`, `for`, `switch` and each `case`, and explicit `{ }`. A local
name's scope starts at the *end* of its declaration, so inside a block `x := x + 1` builds a new `x` from
the outer one. An inner declaration **shadows** the outer name until the block ends:

```go
// fragment
x := "main's x"
{
	x := x + "!"   // a new x, built from the outer one
	fmt.Println(x) // main's x!
}
if x := 10; x > 5 { // the if's own block
	fmt.Println(x) // 10
}
fmt.Println(x) // main's x
```

**The classic bug**: `:=` in an inner block always declares *new* variables, so the outer
ones never change. The program compiles, runs without complaint and returns the wrong answer, which is
why it's worth learning to spot:

```go
// fragment
port := 8080
var err error
if s != "" {
	port, err := strconv.Atoi(s) // BUG: a new port and err, local to the if
	_, _ = port, err
}
return port, err // still 8080 and nil, even for "80x"
```

The fix is `=` instead of `:=` inside the block. `go vet` does **not** catch this. The compiler only
catches the case where a bare `return` meets a shadowed named result: `result parameter err not in scope
at return`. When a value seems to vanish after a block, put the cursor on the variable in VS Code:
gopls highlights every use of that same variable, so a shadowed copy stands out.

## 4. Formatted and file I/O

Almost every task in this course reads text and prints a result, so these are the functions you'll use
most. Alongside printing, reading input and files, this section names the two mistakes that silently
lose data: an unchecked scanner error and an unflushed writer.

**Printing**. `Println` puts spaces between operands and ends the line. `Print` adds a space
only between two operands that are *both* non-strings, and never ends the line. `Printf` fills `%` verbs in
order. Each has an `S` form that returns a string and an `F` form that writes to any `io.Writer`, such as
`os.Stderr` or a file. `+` never turns a number into text: `"age: " + 36` is a compile error.

```go
// Print, Println and Printf; widths, flags and the S and F variants.
package main

import (
	"fmt"
	"os"
)

type point struct{ X, Y int }

func main() {
	p := point{3, 4}
	fmt.Print("a", "b", 1, 2, "\n") // a space only between two non-strings
	fmt.Println("x", 1, true)       // spaces everywhere, newline at the end
	fmt.Printf("%v %+v %#v %T\n", p, p, p, p)
	fmt.Printf("%q %c %U %x %08b\n", "hi", 'é', 'é', 255, 5)
	fmt.Printf("|%5d|%-5d|%05d|%8.2f|%-6s|\n", 42, 42, 42, 3.14159, "Go")
	fmt.Printf("%[1]d is %[1]x in hex\n", 10)
	label := fmt.Sprintf("%s scored %d%%", "Kuda", 87) // returns a string
	fmt.Fprintln(os.Stderr, "to standard error:", label)
}
```

Output:
```
ab1 2
x 1 true
{3 4} {X:3 Y:4} main.point{X:3, Y:4} main.point
"hi" é U+00E9 ff 00000101
|   42|42   |00042|    3.14|Go    |
10 is a in hex
to standard error: Kuda scored 87%
```

The verbs you'll use every day:

| Verb | Shows | Verb | Shows |
|------|-------|------|-------|
| `%v` `%+v` `%#v` | value, with field names, as Go syntax | `%d %b %o %x` | integer in base 10, 2, 8, 16 |
| `%T` | the type | `%f %.2f %e %g` | floats |
| `%s` `%q` | string, quoted | `%c` `%U` | character, `U+00E9` |
| `%t` | bool | `%p` | pointer |

A number after `%` is a minimum width, `-` pads on the right, `0` pads with zeros, and `.n` is the
precision. Widths count runes, not bytes. A mismatched verb prints `%!d(string=ten)` instead
of crashing. `go vet` catches it first (unit 0). To line up a table, print the header and the rows with
the same widths, so that widening one column moves both together.

**Reading input**. `bufio.NewScanner(os.Stdin)` reads a line per `Scan()`. `Scan` returns
`false` at the end of input *or* on an error, so check `Err()` after the loop. Lines over 64 KiB stop the
scanner with `token too long` unless you call `in.Buffer`. `in.Split(bufio.ScanWords)` scans words instead.

**Arguments** are in `os.Args` (all strings; `os.Args[0]` is the program). Use the `flag` package for real
options. Exit codes: write problems to `os.Stderr` and call `os.Exit(2)` for bad usage or
`os.Exit(1)` for failure. (`go run` reports a non-zero status as `exit status N`.) Shell scripts and CI
read that status to decide whether a step worked, so a program that failed must not exit with 0.

**Files.** `os.ReadFile` and `os.WriteFile` handle a whole file at once. `os.Open` gives an `*os.File` to
stream through a scanner, and `os.Create` gives one to write through `bufio.NewWriter`. Close what you
open with `defer f.Close()` right after the error check, so the file is closed however the function
returns. Deferred calls run when the function returns, not at the end of a loop iteration, so a loop
that opens many files should open each one in a small function of its own. Unit 3 explains `defer`.

```go
// fragment: open, check, defer the close, scan, check Err
f, err := os.Open(name)
if err != nil {
	fmt.Fprintln(os.Stderr, "open:", err) // open nope.txt: no such file or directory
	os.Exit(1)
}
defer f.Close()

in := bufio.NewScanner(f)
for n := 1; in.Scan(); n++ {
	fmt.Printf("%d: %q\n", n, in.Text())
}
if err := in.Err(); err != nil {
	fmt.Fprintln(os.Stderr, "read:", err)
}
```

A **line filter** reads standard input, changes each line and writes standard output, which is the Unix
building block. Each write to `os.Stdout` goes straight to the operating system, so when you write many
small lines, wrap it in a `bufio.Writer` that batches them. Then **flush** it, or the tail of the output
is lost:

```go
// A line filter: read stdin, write each line upper-cased to stdout.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	in := bufio.NewScanner(os.Stdin)
	out := bufio.NewWriter(os.Stdout) // batches small writes
	for in.Scan() {
		fmt.Fprintln(out, strings.ToUpper(in.Text()))
	}
	out.Flush() // without this, the last lines are lost
	if err := in.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "filter:", err)
		os.Exit(1)
	}
}
```

Output:
```
$ printf 'hello\nwörld\n' | go run .
HELLO
WÖRLD
```

The flush comes before the error check on purpose: `os.Exit` skips deferred calls, so a deferred
`Flush` would never run on the error path.

## Key points

- `var x T` gives the zero value, and `x := v` works only in functions and must declare something new.
  Every type has a usable zero value.
- Go converts nothing for you: `float64(n)`, `int64(x)`, `strconv.Itoa(n)`. A variable conversion
  truncates or wraps silently. A constant must fit.
- Untyped constants are exact and take their type from context. `iota` numbers the lines of one `const` block.
- Use a defined type (`type Celsius float64`) for units, IDs and enums, and put money in `int64` cents.
- `len(s)` is bytes, `s[i]` is a byte, and `range s` gives runes. Strings are immutable: build new ones,
  with a `strings.Builder` in loops.
- `for` is the only loop. `range` copies values, and each iteration has its own variable (Go 1.22).
- `switch` stops after the first match. `break` inside a `switch` leaves the switch, not the loop, so use a label.
- `:=` in an inner block declares new variables. `go vet` won't warn you about shadowing.
- `bufio.Scanner` plus `Err()` reads input. `Fprintln(os.Stderr, …)` and `os.Exit(n)` report problems,
  and a buffered writer needs `Flush`.

## If you get stuck

| What you see | What it usually means | Where to look |
|--------------|-----------------------|---------------|
| `invalid operation: price * count (mismatched types float64 and int)` | Go converts no numbers for you. Convert one side, as in `price * float64(count)`, and decide which type the result should have. | Section 1, Defined types, assignability and conversions |
| An average or ratio comes out whole: `3` where you expected `3.5` | Both operands were integers, so `/` dropped the fraction before any conversion happened. Convert the operands, not the result. | Section 1, Defined types, assignability and conversions |
| `no new variables on left side of :=` | Every name on the left already exists in this scope. Use `=` to assign to them. | Section 1, Variables, zero values and assignment |
| A letter prints as a number such as `195`, or `é` comes out garbled | You indexed or sliced bytes, not characters. Walk the string with `range` or convert it to `[]rune`, and print a rune with `%c` or `string(r)`. | Section 2, Strings, bytes and runes |
| A variable you set inside an `if` or a loop has its old value afterwards | A `:=` in the inner block declared a new variable that shadows the outer one. Use `=`. | Section 3, Blocks, scope and the shadowing bug |
| The loop keeps going after a `break` | The `break` sits inside a `switch` and leaves only the switch. Label the loop and break the label. | Section 3, Labels, break, continue, fallthrough, goto |
| `%!d(string=ten)` or `%!(EXTRA int=2)` in your output | A `Printf` verb doesn't match its argument, or there are more arguments than verbs. `go vet` names the line. | Section 4, the verb table |
| The last lines of output never appear | A `bufio.Writer` was never flushed, often because `os.Exit` ran first. Call `Flush` before you exit. | Section 4, the line filter |

Still stuck? Reread the section the table points to, then try the matching reading above; for anything
to do with characters, the Go blog's strings article is the one to reread. In the VS Code panel, `/hint`
followed by the task name gives you one hint at a time, never the answer.

## Check yourself

1. What do `fmt.Print("x", 1, 2, "y", 3)` and `fmt.Println(-7/2, -7%2)` print?
2. Why does `const h float64 = 3 / 2` hold 1, and how do you get 1.5?
3. `s := "héllo"`. What are `len(s)`, `s[1]` and the second value that `range` yields?
4. A `switch` inside a `for` has a `case "quit": break`. Does the loop stop? How do you make it stop?
5. In `if s != "" { port, err := strconv.Atoi(s) }`, why doesn't the outer `err` change?
6. Your filter writes through a `bufio.Writer` and calls `os.Exit(1)` on a read error. What can go missing?

<details><summary>Answers</summary>

1. `x1 2y3`, with no newline (a space only between `1` and `2`), and `-3 -1`. (Section 4, Printing, and section 1, Operators.)
2. `3 / 2` is integer division of two untyped integer constants, so it's done before the type applies. Write `3.0 / 2`. (Section 1, Constants and iota.)
3. 6 bytes; `s[1]` is the byte 195 (the first byte of `é`); the rune `'é'` (233), at offset 1. (Section 2, Strings, bytes and runes.)
4. No: `break` leaves the switch. Label the loop (`Loop: for …`) and write `break Loop`. (Section 3, Labels, break, continue, fallthrough, goto.)
5. `:=` declares new `port` and `err` in the `if` block, which shadow the outer ones. Use `=`. (Section 3, Blocks, scope and the shadowing bug.)
6. Whatever is still in the buffer: `os.Exit` doesn't run deferred calls, so `Flush` never happens. Flush first. (Section 4, the line filter.)

</details>
