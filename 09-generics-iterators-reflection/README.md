# Unit 9 · Generics, Iterators and Reflection: practice

> Notes: [NOTES.md](NOTES.md)

Tests are required for every task. Run `go test` on the task folder before you save the last file.

This page has more tasks than most, and they build on each other. Do Predict and Break it first, then
the drills in order: d1 to d3 practise generics, d4 iterators, d5 reflection and d6 the odds and ends.
Ex 6 and Lab 7 then use all of it, so leave them until the drills have passed. Run `go vet` and
`go test` on the task folder every time, adding `-race` for d2, whose cache is shared between
goroutines. A score under 7 comes with a short "Fix next" list: work through it, save, and the task is
marked again.

## 1. Predict → `answers.md`

Generics and iterators both hide work from view: the compiler picks type arguments, and the runtime
calls your loop body from inside another function. Predicting first, then running, shows you exactly
where your picture of that hidden work is wrong. Write `09-generics-iterators-reflection/answers.md`:
your prediction first, then what happened.

- **P1.** With `func Zero[T any]() T { var z T; return z }`, what does
  `fmt.Printf("%q %v %v\n", Zero[string](), Zero[*int](), Zero[[]int]() == nil)` print?
- **P2.** `func Sum[T int | float64](xs ...T) T` exists, and `type MyInt int`. Does `Sum(MyInt(1), MyInt(2))` compile? If not, what's the smallest fix?
- **P3.** What does `slices.Max([]string{"pear", "apple", "Zoo"})` return, and why?
- **P4.** With
  ```go
  func count(n int) iter.Seq[int] {
  	return func(yield func(int) bool) {
  		for i := range n {
  			fmt.Print("y", i, " ")
  			if !yield(i) {
  				return
  			}
  		}
  	}
  }
  ```
  what does `for v := range count(5) { if v == 2 { break }; fmt.Print("b", v, " ") }` print? And `fmt.Println(slices.Collect(count(3)))`?
- **P5.** `var x any = 3.5; v := reflect.ValueOf(x); fmt.Println(v.Kind(), v.Type(), v.CanSet())`
- **P6.** `const ( KB = 1 << (10 * (iota + 1)); MB; GB )`, then `fmt.Println(KB, MB, GB)`
- **P7.** Write `Filter[T any](s []T, keep func(T) bool) []T`, which returns the elements for which `keep` is true. *Hint:* the body needs no operation on `T`, so `any` is enough.
- **P8.** Why does `func Max[T any](a, b T) T { if a > b { return a }; return b }` not compile, and what is the smallest fix? *Hint:* is `>` defined for every type in `any`'s type set?
- **P9.** With `type Number interface{ ~int | ~float64 }`, `func Scale[S ~[]E, E Number](s S, k E) S` and `func Sum[T Number](xs ...T) T`, what are the type arguments in `Scale([]int{1, 2}, 3)` and in `Sum(1, 2.5)`? *Hint:* typed arguments first, then constraints, then untyped constants.
- **P10.** Since Go 1.27, which of these compile? (a) a method `func (s *Set[T]) Map[U comparable](f func(T) U) *Set[U]`; (b) an interface `type Mappable interface { Map[U any](f func(int) U) }`; (c) `var n interface{ ~int }`. *Hint:* one generic-method rule, one interface rule, one general-interface rule.

## 2. Break it → `_break/<name>/main.go`

Generics errors are long and talk about type sets, and two of these failures only show up at run time,
so meeting each one on purpose, when you know the cause, makes it readable when it turns up in a task.
Paste the exact message for each into `answers.md`.

| Name | Make this happen |
|------|------------------|
| `operator-on-any` | `func Max[T any](a, b T) T { if a > b { … } }` |
| `constraint-as-type` | `var n interface{ ~int }` |
| `cannot-infer` | `func Make[T any]() T` called as `Make()` |
| `missing-tilde` | The P2 call with `MyInt` |
| `generic-interface-method` | An interface with a method `Map[U any](f func(int) U) []U` |
| `unaddressable-set` | `reflect.ValueOf(cfg).Field(0).SetString("x")` (run time) |
| `embed-missing` | `//go:embed missing.txt` with no such file |
| `yield-after-false` | An iterator that ignores `yield`'s result, ranged over with a `break` (run time) |

## 3. Build (marked)

### d1-numbers: constraints with ~

Folder: `09-generics-iterators-reflection/d1-numbers/`

```go
type Number interface{ ~int | ~int64 | ~float64 }

func Sum[T Number](xs ...T) T
func Average[T Number](xs ...T) (float64, error)
func Clamp[T cmp.Ordered](v, lo, hi T) T
func MaxBy[T any](s []T, compare func(a, b T) int) (T, bool)
```

Use them with `type Cents int64` and with `float64`.

**Done when:**
- [ ] `Sum` works on `[]Cents`, and a comment says which line breaks without `~`.
- [ ] `Average` of nothing is an error. `MaxBy` of an empty slice returns the zero value and `false`.
- [ ] `Clamp` works on numbers and strings, with tests for both.
- [ ] Tests are table-driven, with at least one table instantiated for two different types.

**Explain** (comment at the top of main.go): What does `~int64` mean in a constraint, and what would `Sum(Cents(1), Cents(2))` do without it?

**If you get stuck:** the constraint table in section 1 of the notes tells you what each constraint
allows inside the body, so check it before you pick one. In `Average`, dividing one `T` by another
truncates when `T` is an integer type, so think about where the conversion to `float64` goes, and
handle the empty case before any division. To run one table for two types, the case struct and the
test loop can take a type parameter too (section 1, Generic types).

### d2-ttl-cache: a generic cache with expiry

Folder: `09-generics-iterators-reflection/d2-ttl-cache/`

```go
func New[K comparable, V any](ttl time.Duration, now func() time.Time) *Cache[K, V]
func (c *Cache[K, V]) Set(k K, v V)
func (c *Cache[K, V]) Get(k K) (V, bool)
func (c *Cache[K, V]) Delete(k K)
func (c *Cache[K, V]) Len() int
func (c *Cache[K, V]) All() iter.Seq2[K, V] // live entries only, in any order
```

`Get` on a missing or expired key returns the zero value and `false`, and deletes the expired entry.
`Len` and `All` count only live entries.

**Done when:**
- [ ] The clock is injected. Tests use a fake `now` that they move forward, with no `time.Sleep`.
- [ ] A test proves an entry is live at ttl−1ns and gone at ttl.
- [ ] The cache is safe for concurrent use (a `sync.Mutex`; see unit 8), and `go test -race` passes with 50 goroutines doing `Set` and `Get`.
- [ ] It's used with at least two type pairs (`string`→`int`, `int`→a struct).
- [ ] `All` stops when the loop body breaks (tested), and doesn't hold the lock while calling `yield`.

**Explain:** Why pass `now func() time.Time` in, instead of calling `time.Now()` inside the cache? And why must `All` not hold the mutex while it yields?

**If you get stuck:** get it right on one goroutine first. The fake clock is a `time.Time` variable in
the test, plus a `now` func that returns it, so the test moves time by changing the variable. Store
each entry's expiry time and decide whether an entry is gone *at* that instant or just after; the
ttl−1ns and ttl test settles it, so write that test before the code. `SortedMap` in section 1 shows a
generic type with an `All` iterator. Yours also skips expired entries, and it has to reach `yield`
without holding the lock (unit 8 covers `sync.Mutex`).

### d3-optional: a Go 1.27 generic method

Folder: `09-generics-iterators-reflection/d3-optional/`

Write `Option[T any]` with `Some(v T) Option[T]`, `None[T any]() Option[T]`, `Get() (T, bool)` and
`OrElse(def T) T`, plus the method `func (o Option[T]) Map[U any](f func(T) U) Option[U]`.

```go
port := Some(" 8080 ").Map(strings.TrimSpace).Map(func(s string) int { return len(s) })
fmt.Println(port.OrElse(0)) // 4
```

**Done when:**
- [ ] `Map` is a method (Go 1.27), not a package function.
- [ ] `None[string]().Map(f)` stays empty and never calls `f` (tested with a counter).
- [ ] A chain changes the type twice (`string` → `string` → `int`).
- [ ] A comment shows the interface you *can't* write for it, and the compiler message you got trying.

**Explain:** Before Go 1.27, why did `Map` have to be a package-level function? Why can't an `Option[T]` be passed as an interface that has `Map`?

**If you get stuck:** the `Result[T]` program in section 1 (Generic methods) has the same shape: a
type with one parameter, and a method that declares its own. `None` needs its type argument written
out, `None[string]()`, because no argument tells the compiler what `T` is (section 1, Instantiation
and inference). Try the interface for the comment in a `_break/` folder, not in the task folder, so
the task still builds.

### d4-iterators: iterator adapters

Folder: `09-generics-iterators-reflection/d4-iterators/`, with package `seq` in `seq/`

| Function | Signature |
|----------|-----------|
| `Filter` | `Filter[V any](s iter.Seq[V], keep func(V) bool) iter.Seq[V]` |
| `Map` | `Map[V, W any](s iter.Seq[V], f func(V) W) iter.Seq[W]` |
| `Take` | `Take[V any](s iter.Seq[V], n int) iter.Seq[V]` |
| `Count` | `Count(start int) iter.Seq[int]`: start, start+1, … with no end |
| `Zip` | `Zip[A, B any](a iter.Seq[A], b iter.Seq[B]) iter.Seq2[A, B]`, using `iter.Pull` |
| `Lines` | `Lines(r io.Reader) (iter.Seq[string], func() error)`: the second result reports the read error after the loop |

`main` prints the first three lines of standard input that contain "error" in any case, upper-cased and
numbered. It is one expression built from the adapters:

```
$ printf 'ok\nERROR disk full\nok\nerror net down\nERROR cpu hot\nERROR mem low\n' | go run ./09-generics-iterators-reflection/d4-iterators
1: ERROR DISK FULL
2: ERROR NET DOWN
3: ERROR CPU HOT
```

**Done when:**
- [ ] Every adapter stops as soon as its consumer does. A test wraps a counting source and checks that `Take(src, 3)` pulls exactly 3 values, and that a `break` inside a `Filter` loop stops the source.
- [ ] Ranging the same `Take` or `Filter` sequence twice gives the same values (tested).
- [ ] `Zip` always calls `stop`. A test uses a source whose iterator sets a flag in a `defer`, breaks early, and checks the flag.
- [ ] `Lines` reports a reader error (`iotest.ErrReader`) through its error function.
- [ ] No adapter calls `yield` after it returned `false`.

**Explain:** Why is `Count(1)`, an endless sequence, safe to pass to `Zip`?

**If you get stuck:** write and test `Count` and `Take` first. `Fib` and `Take` in section 2 of the
notes are the pattern, and the other adapters share their skeleton. For the test that counts pulls,
the source is an iterator that adds one to a counter each time it yields. The trap in every adapter
is the `yield` result: check it and return at once, and keep counters inside the returned function so
a second range starts fresh (section 2, the four habits).

### d5-validate: struct tags with reflection

Folder: `09-generics-iterators-reflection/d5-validate/`

`func Validate(v any) error` checks the exported fields of a struct (or a pointer to one) against
`validate` tags: `required` (not the zero value), `min=N` and `max=N` (signed integer kinds).
It returns every problem at once, with `errors.Join`.

```go
type Server struct {
	Name    string `validate:"required"`
	Port    int    `validate:"min=1,max=65535"`
	Workers int    `validate:"min=1"`
	Note    string
}
```

`main` prints `Validate(Server{Port: 70000})`, then `Validate(&Server{Name: "api", Port: 8080, Workers: 4})`, then `Validate(42)`:

```
$ go run ./09-generics-iterators-reflection/d5-validate
Name: required
Port: 70000 is above max 65535
Workers: 0 is below min 1
<nil>
validate: int is not a struct
```

**Done when:**
- [ ] It accepts a struct or a non-nil pointer to one. A nil pointer or a non-struct is an error, not a panic.
- [ ] Each field error wraps an exported sentinel `ErrInvalid`, so `errors.Is(err, ErrInvalid)` is true for the joined error (tested).
- [ ] An unknown rule (`validate:"foo"`) or a bad number (`min=x`) is an error that names the field and the rule. `min`/`max` on a non-integer field is an error too.
- [ ] Unexported fields are skipped, even if tagged.
- [ ] Table-driven tests cover each rule, both bounds exactly at the limit, and a pointer argument.

**Explain:** `Validate` works for any struct without generics. What do you lose compared with writing a `Validate() error` method by hand on each type?

**If you get stuck:** sort out the argument before the fields: a struct, a pointer to one, a nil
pointer, or anything else. Skip that and `NumField` panics (section 3, Type vs Kind). Then walk the
fields the way section 3's `Config` program does. The expected output shows none of `ErrInvalid`'s own
text, so check what your error prints as well as what `errors.Is` matches (unit 5, section 1).

### d6-buildinfo: embed, iota, build tags, doc comments

Folder: `09-generics-iterators-reflection/d6-buildinfo/`, with package `level` in `level/`, a `VERSION` file containing `1.0.0`, and `templates/hello.txt` and `templates/bye.txt`

```
$ go run ./09-generics-iterators-reflection/d6-buildinfo
buildinfo 1.0.0 (release build)
levels: Debug Info Warn Error
$ go run -tags debug ./09-generics-iterators-reflection/d6-buildinfo
buildinfo 1.0.0 (debug build)
levels: Debug Info Warn Error
templates: bye.txt hello.txt
```

**Done when:**
- [ ] `VERSION` is embedded into a `string`, and `templates/*.txt` into an `embed.FS` listed with `fs.ReadDir`.
- [ ] `level.Level` is an `iota` enum whose `String` method comes from `//go:generate stringer -type=Level`. The generated file is in the folder, and a test checks each name plus `Level(9).String() == "Level(9)"`.
- [ ] `debug_on.go` and `debug_off.go` use `//go:build debug` / `//go:build !debug`. `go vet` and `go vet -tags debug` are both clean.
- [ ] An `init` in `main` panics with a clear message if the trimmed `VERSION` is empty.
- [ ] Package `level` has a package comment and a doc comment on every exported name, starting with the name, with at least one `[doc link]`. Paste the output of `go doc ./09-generics-iterators-reflection/d6-buildinfo/level` at the bottom of `main.go` as a comment.

**Explain:** What's in the binary that wasn't there before `//go:embed`, and when would you read files at run time instead?

**If you get stuck:** the `odds` program in section 4 of the notes has every piece. The usual blockers
are the `embed` import (a blank import is enough for a `string`, but `embed.FS` names the package),
embed paths written relative to the wrong folder, and a stale `level_string.go`: rerun
`go generate ./09-generics-iterators-reflection/d6-buildinfo/...` whenever `Level` changes. The
`templates:` line appears only in the debug build, so the code that prints it belongs with the other
debug-only code.

### ex6-collections: Generic Collections

Folder: `09-generics-iterators-reflection/ex6-collections/`

Build a small generic toolkit and a `main` that exercises every part of it, one file per concept (`stack.go`, `set.go`, `funcs.go`, `main.go`):
- `Stack[T any]` with `Push`, `Pop` and `Len`, and the Go 1.27 generic method `MapTo[U any](f func(T) U) *Stack[U]`
- `Set[T comparable]` with `NewSet`, `Add`, `Has`, `Len` and `All() iter.Seq[T]`
- `Map`, `Filter` and `Reduce` over slices
- your own `Ordered` constraint with `Max[T Ordered](s []T) (T, bool)`

**Done when:**
- [ ] The zero `Stack` and the zero `Set` are ready to use (tested). `Pop` and `Max` on empty input return the zero value and `false`.
- [ ] `MapTo` keeps the order, and `Reduce` changes type in a test (`[]string` → `int`).
- [ ] `Max` accepts `type Score float64`. `main` prints the set's elements in a stable order (`slices.Sorted(s.All())`).
- [ ] Table-driven tests for `Stack`, `Set` and the three functions are in `*_test.go`.

**Explain:** `Set` stores `map[T]struct{}`. Why `struct{}` and not `bool`, and why must `T` be `comparable` while `Stack`'s `T` can be `any`?

**If you get stuck:** for the zero `Set` to be ready to use, look at how `SortedMap.Put` in section 1
of the notes deals with a nil map. `MapTo` has the same shape as `Result.Then` (section 1, Generic
methods). If `Max` rejects `type Score float64`, look at how your `Ordered` lists its types (section 1,
Constraints are type sets).

### lab7-csvtable: Generics, Iterators and Reflection (GO7 Lab 7)

Folder: `09-generics-iterators-reflection/lab7-csvtable/`, with package `table` in `table/`, plus `main.go` and `sales.csv`

A small, typed CSV reader: reflection maps columns to struct fields by tag, an iterator streams the
rows, and generic helpers summarise them.

```go
// Decode streams r as CSV with a header row, filling a T per row from `csv:"column"` tags.
// It yields (row, nil) for each row, or (zero, err) once and stops.
func Decode[T any](r io.Reader) iter.Seq2[T, error]

func SumBy[T any, K comparable, N Number](rows []T, key func(T) K, val func(T) N) map[K]N
func TopN[T any](rows []T, n int, compare func(a, b T) int) []T // does not reorder rows
```

`sales.csv`:
```
id,region,rep,amount_cents,refunded
1,north,Ann,12500,false
2,south,Sam,8000,false
3,north,Tariro,22000,false
4,east,Ann,5000,true
5,south,Kuda,15000,false
6,east,Rufaro,9900,false
7,north,Sam,3000,false
```

`main` decodes it into

```go
type Sale struct {
	ID       int    `csv:"id"`
	Region   string `csv:"region"`
	Rep      string `csv:"rep"`
	Cents    int64  `csv:"amount_cents"`
	Refunded bool   `csv:"refunded"`
}
```

then drops the refunded sales, and prints the totals by region (sorted) and the top 3 sales. Format money
from cents with integer arithmetic (`%d.%02d`). Row formats: `"  %-6s %7s\n"` and `"  #%d %-6s %-7s %7s\n"`.

```
$ cd 09-generics-iterators-reflection/lab7-csvtable && go run .
totals by region:
  east     99.00
  north   375.00
  south   230.00
top 3 sales:
  #3 north  Tariro   220.00
  #5 south  Kuda     150.00
  #1 north  Ann      125.00
```

**Done when:**
- [ ] `Decode` supports `string`, `int`, `int64`, `float64` and `bool` fields. Untagged fields and `csv:"-"` are ignored, and extra columns are ignored.
- [ ] A tagged column missing from the header is an error before any row: `column "amount_cents" not found`. A bad value names the line and column: `line 4: amount_cents: strconv.ParseInt: parsing "x": invalid syntax`. Both are tested with `strings.NewReader` input.
- [ ] `Decode` stops when the loop breaks and never yields after `false`. A test breaks after the first row of `io.MultiReader(strings.NewReader(header+row), iotest.ErrReader(errBoom))` and sees no error.
- [ ] `SumBy` and `TopN` are generic, with tests on two different row types. `TopN` doesn't modify its input (tested).
- [ ] The reflection setup (which field goes with which column) happens once per `Decode` call, not once per row.
- [ ] `go vet`, `staticcheck` and `gofmt -l` are clean.

**Explain** (comment at the top of main.go): Which parts of this lab needed reflection, which needed generics, and which needed iterators? Could `Decode` have been written without reflection?

**If you get stuck:** build it in layers and test each before the next: `SumBy` and `TopN` first
(they need no CSV), then the step that reads the header and works out which field goes with which
column, then `Decode` as an `iter.Seq2` over the rows `encoding/csv` gives you. Fill each row through
a pointer to a new `T`, or reflection refuses to set its fields (section 3, Settable). And
`slices.SortFunc` sorts in place, which is why `TopN` has a test that its input is unchanged.
