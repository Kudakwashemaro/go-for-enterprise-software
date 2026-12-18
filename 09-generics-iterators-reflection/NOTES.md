# Unit 9 · Generics, Iterators and Reflection

> After this unit you can write generic functions, types and (Go 1.27) generic methods with the right
> constraint, write and combine iterators for `for range`, inspect and set values with `reflect`
> when nothing else will do, and use `go:embed`, `iota`, `init`, build tags and doc comments.

| | |
|-|-|
| **GO7 topics** | Generics · Iterators: range over functions · Reflection · Odds and ends: embed, iota, init, build tags |
| **Spec** | Type parameter declarations; Type constraints; Instantiations; Type inference; For statements with range clause; Iota; Built-in functions |
| **Practice** | [README.md](README.md): 6 drills, Exercise 6, Lab 7 |

## Before you start

This is the last unit about the language itself, and the one where your code starts to look like the
Go in production libraries. It leans on three earlier ideas. A constraint *is* an interface, so
[unit 4's section on interfaces](../04-methods-interfaces/NOTES.md#3-interfaces-in-detail) matters
here. An iterator is a function that calls another function, so reread
[unit 3's closures](../03-functions/NOTES.md#2-closures-and-higher-order-functions) if they feel shaky.
And reflection reads the struct tags from
[unit 2](../02-composite-data/NOTES.md#3-structs-struct-tags-and-json). Section 4 picks up build
constraints and `init` where
[unit 5's section on building programs](../05-errors-packages-modules/NOTES.md#3-building-programs-and-project-layout)
left them.

The hardest idea is the iterator. In a `for range` over a function, the loop body becomes a function
that *your* code calls, and most people need to trace one by hand before that feels natural. Generics
are hard in a different way: the rules are few, but the compiler's messages talk about type sets and
constraints, and they read slowly until you've met each one. Both pay off at once, because the
standard library's `slices`, `maps` and `iter` packages are built on them and later units use them
freely. Reflection is the opposite case: worth understanding so you can predict what `encoding/json`
will do, but rarely worth writing yourself.

A good way through:

1. Watch the ★ videos. If iterators don't click, Ian Lance Taylor's talk is the one to watch again.
2. Read section 1 with a file open in `playground/`. Type `Sum`, then remove a `~` or change a
   constraint to `any`, and read what the compiler says.
3. In section 2, add a `fmt.Println` inside `Take` and another inside the loop body that ranges over
   it, and watch the order the lines come out in.
4. Answer Check yourself without looking, then start the [practice](README.md). Do Break it before the
   drills: most of its messages are ones the drills would otherwise show you mid-task.

## Watch

| | Video | Who | Length |
|-|-------|-----|--------|
| ★ | [Go Class 42: Parametric Polymorphism](https://www.youtube.com/watch?v=Si0rAE8yT9g) | Matt Holiday | 27:32 |
| ★ | [Generics!](https://www.youtube.com/watch?v=Pa_e9EeCdy8) | Robert Griesemer and Ian Lance Taylor | 29:24 |
| ★ | [Range Over Function Types](https://www.youtube.com/watch?v=i9zwUT9dlVc) | Ian Lance Taylor | 23:43 |
| ★ | [Go Class 33: Reflection](https://www.youtube.com/watch?v=T2fqLam1iuk) | Matt Holiday | 29:01 |
| ★ | [Go Class 31: Odds & Ends](https://www.youtube.com/watch?v=oTtYtrFv3gw) | Matt Holiday | 32:28 |

## Read

- [An Introduction To Generics](https://go.dev/blog/intro-generics) and [When To Use Generics](https://go.dev/blog/when-generics) (Go blog): the design, then the judgement.
- [Tutorial: Getting started with generics](https://go.dev/doc/tutorial/generics): the shortest hands-on path.
- [LGWT: Generics](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/generics) and [LGWT: Revisiting arrays and slices with generics](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/revisiting-arrays-and-slices-with-generics): `Reduce` and friends, test first.
- [Go 101: Go Generics 101](https://go101.org/generics/101.html): the corner cases of type sets and inference.
- [Range Over Function Types](https://go.dev/blog/range-functions) (Go blog), the [iter package docs](https://pkg.go.dev/iter) and [Go by Example: Range over Iterators](https://gobyexample.com/range-over-iterators).
- [The Laws of Reflection](https://go.dev/blog/laws-of-reflection) and [LGWT: Reflection](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/reflection).
- [Go by Example: Embed Directive](https://gobyexample.com/embed-directive), [Go by Example: Enums](https://gobyexample.com/enums) and [Go Doc Comments](https://go.dev/doc/comment).
- [Go 1.27 release notes](https://go.dev/doc/go1.27): generic methods, and the other changes in your toolchain.

## 1. Generics

Without generics, a function that sums a slice has to be written once per element type, or take
`[]any` and give up the compiler's type checks. Generics let you write it once and keep every call
checked. The price is one new idea, the constraint, and that is where most of this section's errors
come from.

**Type parameters**. A generic function lists type parameters in square brackets. Each
one has a **constraint**, an interface that says which types may stand in for it and what the body may
do with them:

```go
// Type parameters and constraints: one body, many element types, no boxing.
package main

import "fmt"

type Number interface{ ~int | ~int64 | ~float64 } // a type set, used only as a constraint

type Cents int64 // underlying type int64, so ~int64 admits it

func Sum[T Number](xs ...T) T {
	var total T // the zero value of whatever T is
	for _, x := range xs {
		total += x // allowed: every type in Number's set has +
	}
	return total
}

func Filter[T any](s []T, keep func(T) bool) []T {
	var out []T
	for _, v := range s {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}

func main() {
	fmt.Println(Sum(1, 2, 3), Sum(1.5, 2.25), Sum[Cents](199, 250))
	fmt.Println(Filter([]int{1, 2, 3, 4}, func(n int) bool { return n%2 == 0 }))
	fmt.Printf("%q\n", Filter([]string{"go", "", "rust"}, func(s string) bool { return s != "" }))
}
```

Output:
```
6 3.75 449
[2 4]
["go" "rust"]
```

**Constraints are type sets**. An operation is allowed on a `T` only if every type in
the constraint's type set supports it:

| Constraint | Type set | Allows |
|------------|----------|--------|
| `any` | every type | assign, pass, return, take the address |
| `comparable` | strictly comparable types | `==`, `!=`, map keys |
| `cmp.Ordered` | `~int \| ~int8 \| … \| ~float64 \| ~string` | `<`, `>`, plus `cmp.Compare`, `min`, `max` |
| `~int \| ~float64` | anything whose *underlying* type is one of those | arithmetic |
| `interface{ ~string; String() string }` | the intersection: string-based types with that method | both |

- `int` admits only `int`. `~int` admits every type whose underlying type is `int`, so your users'
  `type Score int` works. Without `~` the compiler says `MyInt does not satisfy … (possibly missing ~
  for int …)`. Use `~` unless you have a reason not to: you can't know which named types your callers
  will define, and Go code defines them all the time (`Cents`, `UserID`, `time.Duration`).
- An interface with type terms is a *general interface*. It can only be a constraint, never the type of
  a variable.
- `comparable` admits interface types since Go 1.20, so `==` on a `T` can panic at run time when the
  dynamic type is a slice.

**Instantiation and inference**. Calling `Sum[int]` *instantiates* `Sum`: it
substitutes the type and checks the constraint. Usually the compiler infers the type arguments:
from typed arguments first, then from constraints (`[S ~[]E, E any]` gets `E` from `S`), and then from
untyped constants, which get their default types. A generic function used as a value needs its type
arguments, either written out or taken from the target type: `var f func(int) int = Double` works.
Go 1.27 extends this to every assignment context. When inference fails you get
`in call to Make, cannot infer T`, and you write `Make[int]()`. That happens when `T` appears only in
the result: a call is inferred from its arguments, never from where its result goes, so even
`var n int = Make()` fails.

**Generic types** take type parameters too, and they must be instantiated wherever they
are used (`Stack[string]`, never `Stack`). Methods repeat the parameters in the receiver:
`func (s *Stack[T]) Push(v T)`. There is no `nil` that works for every `T` (an `int` has none), so
return "nothing" as `var zero T` plus `false`, the same comma-ok shape as a map lookup. Here is a
generic type whose method is an iterator (section 2):

```go
// A generic type whose All method is an iterator, so range works on it.
package main

import (
	"cmp"
	"fmt"
	"iter"
	"maps"
	"slices"
)

type SortedMap[K cmp.Ordered, V any] struct{ m map[K]V }

func (s *SortedMap[K, V]) Put(k K, v V) {
	if s.m == nil { // the zero SortedMap is ready to use
		s.m = make(map[K]V)
	}
	s.m[k] = v
}

// All yields the entries in key order.
func (s *SortedMap[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for _, k := range slices.Sorted(maps.Keys(s.m)) {
			if !yield(k, s.m[k]) { // the loop body broke out: stop
				return
			}
		}
	}
}

func main() {
	var ages SortedMap[string, int]
	ages.Put("Tariro", 20)
	ages.Put("Ann", 25)
	ages.Put("Sam", 31)
	for name, age := range ages.All() {
		fmt.Println(name, age)
	}
}
```

Output:
```
Ann 25
Sam 31
Tariro 20
```

**Generic methods (Go 1.27)**. A method may now declare its *own* type parameters,
after the method name. Before Go 1.27, `Then` below had to be a package function, and the chain read
inside out:

```go
// A Go 1.27 generic method: Then declares its own type parameter U.
package main

import (
	"fmt"
	"strconv"
)

type Result[T any] struct {
	val T
	err error
}

func Ok[T any](v T) Result[T] { return Result[T]{val: v} }

// Then runs f only if there is no error yet; the value's type can change.
func (r Result[T]) Then[U any](f func(T) (U, error)) Result[U] {
	if r.err != nil {
		return Result[U]{err: r.err}
	}
	v, err := f(r.val)
	return Result[U]{v, err}
}

func (r Result[T]) Get() (T, error) { return r.val, r.err }

func eighth(n int) (float64, error) { return float64(n) / 8, nil }

func main() {
	fmt.Println(Ok("42").Then(strconv.Atoi).Then(eighth).Get()) // U inferred: int, then float64
	fmt.Println(Ok("x").Then(strconv.Atoi).Then(eighth).Get())
}
```

Output:
```
5.25 <nil>
0 strconv.Atoi: parsing "x": invalid syntax
```

Two limits remain. An interface method can't declare type parameters
(`interface method must have no type parameters`). And a generic method never satisfies an interface
method, because it is a family of methods, not one. So you can't call a generic method through an
interface. If you need dynamic dispatch, give the method fixed types.

**Self-referencing constraints (Go 1.26)**. A generic type may mention itself in its
own type parameter list. That is how you say "a type that can be compared with itself", Go's version
of Java's `<T extends Comparable<T>>`:

```go
// fragment (full program prints {1 9})
type Lesser[T Lesser[T]] interface {
	Less(T) bool
}

func Smallest[T Lesser[T]](first T, rest ...T) T {
	best := first
	for _, x := range rest {
		if x.Less(best) {
			best = x
		}
	}
	return best
}

// Version needs only the method; it never says it "implements" Lesser.
func (v Version) Less(w Version) bool {
	return v.Major < w.Major || v.Major == w.Major && v.Minor < w.Minor
}
// Smallest(Version{1, 22}, Version{1, 9}, Version{2, 0}) == Version{1, 9}
```

**The standard library is generic**. Read the signatures with `go doc`:
`slices.Sort[S ~[]E, E cmp.Ordered](x S)`, `slices.Index`, `slices.Clone` (which keeps your named
slice type thanks to `S ~[]E`), `maps.Keys`, `slices.Sorted`, `sync.OnceValue[T]`,
`atomic.Pointer[T]`. Before you write a helper, check `slices`, `maps` and `cmp`.

**When not to use generics**. If you only call methods, take an interface:
`func Save(w io.Writer)`, not `func Save[W io.Writer](w W)`. If one collection holds different types,
you need an interface. And if the body starts with a type switch on `T`, you need methods. Generics
shine for containers, for algorithms over slices, maps and channels, and for replacing `any` plus type
assertions. Write the concrete version first. Add a type parameter when you are about to copy it for a
second type, with the loosest constraint that compiles.

## 2. Iterators: range over functions

Before iterators, every collection invented its own way to be walked: a callback, a `Next()` method,
a channel, or a slice built only to be looped over. Range over functions gives them all one shape that
works with `for range`, so your own types loop the way slices and maps do.

Since Go 1.23, `for range` accepts a function:

| Shape | Name in `iter` | Loop |
|-------|----------------|------|
| `func(yield func() bool)` | — | `for range f` |
| `func(yield func(V) bool)` | `iter.Seq[V]` | `for v := range seq` |
| `func(yield func(K, V) bool)` | `iter.Seq2[K, V]` | `for k, v := range seq2` |

`range` calls your function once, and **your loop body becomes `yield`**. Each `yield(v)` runs the body.
`yield` returns `false` when the body left the loop (with `break`, `return` or `goto`), and then the
iterator must stop. Calling `yield` again panics with `range function continued iteration after function
for loop body returned false`. This is a *push* iterator. The iterator drives,
and it can run cleanup code after its loop, which is why it suits files, database rows and trees.

If you know Python generators, the shape is similar, but Go has no `yield` keyword. `yield` is an
ordinary function parameter, and the name is only a convention. This inversion, where the loop body
is a function that the iterator calls, is the part that takes longest to settle. When a program
surprises you, put a `fmt.Println` before each `yield` call and one in the loop body, and read the
order they print in.

```go
// Push iterators: a func(yield func(V) bool). Adapters wrap one Seq in another.
package main

import (
	"fmt"
	"iter"
	"slices"
	"strings"
)

func Fib() iter.Seq[int] { // an endless sequence: the consumer decides when to stop
	return func(yield func(int) bool) {
		for a, b := 0, 1; ; a, b = b, a+b {
			if !yield(a) {
				return
			}
		}
	}
}

func Take[V any](seq iter.Seq[V], n int) iter.Seq[V] {
	return func(yield func(V) bool) {
		left := n // a fresh count each time the sequence is ranged over
		if left <= 0 {
			return
		}
		for v := range seq {
			left--
			if !yield(v) || left == 0 { // stop before pulling one more from seq
				return
			}
		}
	}
}

func main() {
	fmt.Println(slices.Collect(Take(Fib(), 10)))
	for line := range strings.Lines("alpha\nbeta\n") { // Go 1.24
		fmt.Printf("%q ", line)
	}
	fmt.Println()
}
```

Output:
```
[0 1 1 2 3 5 8 13 21 34]
"alpha\n" "beta\n" 
```

Four habits prevent most iterator bugs:

- Return an iterator from a function or method (`All()`, `Keys()`, `Lines()`), and name it after what it yields.
- Check every `yield` result and `return` as soon as it is `false`.
- Keep the iterator's state inside the returned function, as `left` is above, so the sequence can be
  ranged over twice. If it can't (it reads a stream), say so in the doc comment.
- Errors: yield `(value, error)` pairs with `iter.Seq2[T, error]`, and stop after the first error.

The standard library speaks iterators. `slices.All`, `Values` and `Backward`; `maps.Keys`, `Values`
and `All`; `strings.Lines`, `SplitSeq` and `FieldsSeq` (and the same in `bytes`) produce them.
`slices.Collect`, `slices.Sorted`, `maps.Collect` and `slices.AppendSeq` consume them.
`slices.Sorted(maps.Keys(m))` is now the idiom for "the keys in order".

**Pull iterators.** Sometimes you need to step through two sequences at once, or take one value at a
time. `iter.Pull` turns a push iterator into a `next` function plus a `stop` function. Always call
`stop`, usually with `defer`. Between calls to `next`, the iterator is paused in the middle of its
loop; `stop` lets it finish, so its deferred cleanup runs. Leave a sequence part-way without calling
`stop`, and that cleanup never happens:

```go
// iter.Pull turns a push iterator into next/stop functions, to walk two at once.
package main

import (
	"fmt"
	"iter"
	"slices"
)

func Zip[A, B any](as iter.Seq[A], bs iter.Seq[B]) iter.Seq2[A, B] {
	return func(yield func(A, B) bool) {
		next, stop := iter.Pull(bs)
		defer stop() // always release a pulled iterator
		for a := range as {
			b, ok := next()
			if !ok || !yield(a, b) {
				return
			}
		}
	}
}

func main() {
	names := slices.Values([]string{"ann", "sam", "tariro"})
	scores := slices.Values([]int{91, 78})
	for name, score := range Zip(names, scores) { // stops at the shorter one
		fmt.Println(name, score)
	}
}
```

Output:
```
ann 91
sam 78
```

## 3. Reflection

Generics work when you know at compile time which operations you need. Some code can't know that,
because it must handle types written after it, by people it will never meet.

Package `reflect` lets a program look at types and values *at run time*. That is how `encoding/json`,
`fmt` and `database/sql` scanning work on types they have never seen. The [three laws](https://go.dev/blog/laws-of-reflection):

1. Reflection goes from an interface value to a reflection object: `reflect.TypeOf(x)`, `reflect.ValueOf(x)`.
2. It goes back again: `v.Interface()` returns an `any`.
3. To modify a reflection object, the value must be **settable**. That means you reached it through
   a pointer (`reflect.ValueOf(&x).Elem()`) and the field is exported.

```go
// Reflection: read a struct's fields and tags at run time; set a field through a pointer.
package main

import (
	"fmt"
	"reflect"
)

type Config struct {
	Name  string `env:"APP_NAME"`
	Port  int    `env:"PORT"`
	debug bool
}

func main() {
	cfg := Config{Name: "api", Port: 8080}
	t := reflect.TypeOf(cfg)
	for f := range t.Fields() { // Go 1.26: an iterator over the fields
		fmt.Printf("%-5s %-6v exported=%-5v env=%q\n", f.Name, f.Type, f.IsExported(), f.Tag.Get("env"))
	}

	v := reflect.ValueOf(&cfg).Elem() // through a pointer: addressable, so settable
	v.FieldByName("Port").SetInt(9090)
	fmt.Println(cfg.Port, reflect.ValueOf(cfg).Field(1).CanSet(), v.Field(2).CanSet())
	fmt.Println(t.Kind(), t.Field(1).Type.Kind(), reflect.ValueOf(&cfg).Kind())
}
```

Output:
```
Name  string exported=true  env="APP_NAME"
Port  int    exported=true  env="PORT"
debug bool   exported=false env=""
9090 false false
struct int ptr
```

- **Type vs Kind.** The type is `main.Config`. The kind is the category: `struct`, `int`, `ptr`,
  `slice`, `map`. Switch on `Kind()` to handle "any struct" or "any integer" (`v.Int()` works for every
  signed integer kind). Check the kind before you call a kind-specific method: `NumField` on a pointer
  panics with `reflect: call of reflect.Value.NumField on ptr Value`, so a function that accepts
  "a struct or a pointer to one" calls `Elem()` first, after checking the pointer isn't nil.
- **Settable.** `reflect.ValueOf(cfg)` holds a *copy*, so nothing in it is settable. Calling `SetString`
  on it panics: `reflect.Value.SetString using unaddressable value`. Unexported fields are readable but
  never settable from another package.
- **Useful newer pieces:** `reflect.TypeFor[T]()` (Go 1.22) gets a type without a value. `Type.Fields()`
  and `Value.Fields()` (Go 1.26) are iterators. `reflect.DeepEqual` compares nested values; tests use
  it, though `slices.Equal` and `maps.Equal` are clearer when they fit.
- **Struct tags** are the bridge. `` `json:"name,omitempty"` `` and `` `db:"user_id"` `` are just strings
  that a library reads with `Tag.Get` (unit 2 introduced them).

**When to use it.** Rarely, and behind a small API. Reflection is many times slower than a direct call,
it moves compile errors to run time (panics), and it's hard to read. Use it for code that must work on
types you don't know yet (encoders, validators, ORMs, test helpers). Prefer generics or an interface
when the set of operations is known. Rob Pike: "Clear is better than clever. Reflection is never clear."

## 4. Odds and ends: embed, iota, init, build tags, doc comments

These features are small, but each solves a problem nearly every production program has: shipping
files inside the binary, naming a fixed set of values, running setup once, building different code for
different platforms, and documenting an API. You'll see all five in most Go codebases you open. One
program shows four of them:

```go
// Command odds shows go:embed, an iota enum, init and a build tag.
package main

import (
	_ "embed" // needed for //go:embed into a string or []byte
	"fmt"
	"strings"
)

//go:embed version.txt
var version string // the file's bytes, compiled into the binary

//go:generate stringer -type=Level
type Level int

const (
	Debug Level = iota // 0; iota counts the specs in this const block
	Info               // 1: the expression repeats, so Info = iota
	Warn               // 2
	Error              // 3
)

var startedAt string

func init() { startedAt = "init ran before main" } // runs after package vars are set

func main() {
	fmt.Println("version", strings.TrimSpace(version), "|", Warn, Level(7), "|", startedAt)
	fmt.Println("debug build:", debugBuild)
}
```

With `version.txt` holding `1.4.2`, plus two small files (`debug_on.go` starts `//go:build debug` and
declares `const debugBuild = true`; `debug_off.go` starts `//go:build !debug` and sets it `false`),
and after `go generate`:

```
$ go run .
version 1.4.2 | Warn Level(7) | init ran before main
debug build: false
$ go run -tags debug .
version 1.4.2 | Warn Level(7) | init ran before main
debug build: true
```

- **`//go:embed`** puts files into the binary at build time: one file into a `string` or `[]byte`, or a
  tree into an `embed.FS` (`//go:embed templates/*.html`), which works with `fs.ReadFile`,
  `template.ParseFS` and `http.FS`. Paths are relative to the source file and can't contain `..`. A
  missing file is a build error (`pattern missing.txt: no matching files found`). Deploying is still one
  file.
- **`iota`** numbers the specs of a `const` block from 0, and an omitted expression repeats the previous
  one. Use it for enums (a named type plus constants), bit flags (`1 << iota`) and sizes
  (`KB = 1 << (10 * (iota + 1))`). Unit 1 covers the constant rules. Give an enum a `String()` method,
  or generate one: `//go:generate stringer -type=Level` plus `go generate` writes `level_string.go`, so
  `fmt` prints `Warn` and `Level(7)`.
- **`init()`** functions run once per package, after all package-level variables are initialized and
  after the packages it imports, in file order. Keep them for checks and
  registration (`database/sql` drivers, `image` formats). Never put I/O or failure-prone setup in
  them, because they can't return an error and they run in every test binary. Prefer explicit setup in
  `main` or `run`.
- **Build constraints**: a `//go:build` line before `package` (with a blank line after it) chooses
  files: `//go:build linux && amd64`, `//go:build !debug`, `//go:build integration`. Choose with
  `go build -tags debug,integration`. File-name suffixes do the same for platforms: `x_windows.go`,
  `x_arm64.go`, `x_test.go`. Use them for platform code and for slow test suites. A misspelt tag is
  not an error, because an unknown tag is false: `go run -tags degub .` quietly builds the `!debug`
  files. Tools see only the files the tags select, so run `go vet` once per tag set.
- **Doc comments** are the comment directly before a declaration, starting with the name:
  `// Parse reads "12.50" into 1250 cents.` A package comment goes before `package` (in `doc.go` for big
  packages). Brackets make doc links: `[Parse]`, `[fmt.Sscanf]`. Indent a block to show code. A
  paragraph starting `Deprecated:` marks an API as deprecated for gopls, staticcheck and pkg.go.dev.
  `go doc ./yourpkg Parse` shows what your users will see, and `gofmt` reformats doc comments.

**The built-in functions**. The universe block declares 18, and none has a function type,
so they can only be called, never passed as values. `append cap clear close complex copy delete imag len
make max min new panic print println real recover`. You have met all but `complex`, `real` and `imag`
(complex numbers) and `print`/`println`, which write to standard error and are for bootstrapping only.
Their names aren't keywords: a variable called `len` or `max` shadows the built-in, so don't.

## Key points

- A constraint is an interface whose type set decides which types are allowed and which operations the body may use. Use `~T` so named types work.
- `any` for "no operations", `comparable` for `==` and map keys, `cmp.Ordered` for `<`. Write your own unions for arithmetic.
- Inference: typed arguments, then constraints, then untyped constants. A generic function used as a value needs its type arguments from somewhere.
- Go 1.27 generic methods allow chained, type-changing calls, but they never implement interface methods, and interface methods can't have type parameters.
- An iterator is a `func(yield func(V) bool)`. The loop body is `yield`; stop when it returns `false`; keep state inside so the sequence can be reused. `iter.Pull` for lock-step or one-at-a-time.
- Reflection: `TypeOf`/`ValueOf`, `Kind` for the category, settable only through a pointer and only for exported fields. Use it behind a small API, when generics and interfaces can't do the job.
- `//go:embed` for files in the binary, `iota` (+ `stringer`) for enums, `init` only for registration and checks, `//go:build` + `-tags` for platform or optional code, and doc comments that start with the name.

## If you get stuck

| What you see | What it usually means | Where to look |
|--------------|-----------------------|---------------|
| `MyInt does not satisfy int \| float64 (possibly missing ~ for int in int \| float64)` | The constraint lists `int`, which admits only `int` itself. Write `~int` so named types built on `int` pass too. | Section 1, Constraints are type sets |
| `invalid operation: a > b (type parameter T cannot use operator >)` | The constraint (here `any`) includes types that have no `>`. Use `cmp.Ordered`, or a union of types that all have it. | Section 1, Constraints are type sets |
| `in call to Make, cannot infer T` | `T` appears only in the result, so no argument tells the compiler what it is. Write it out: `Make[int]()`. | Section 1, Instantiation and inference |
| `cannot use generic type Stack[T any] without instantiation` | A generic type needs its type arguments wherever you name it: `Stack[string]`, never plain `Stack`. A generic function used as a value has the same rule. | Section 1, Generic types |
| `panic: runtime error: range function continued iteration after function for loop body returned false` | Your iterator ignored a `false` from `yield` and called it again. Check every `yield` result and `return` at once, in adapters too. | Section 2, the paragraph under the table |
| `panic: reflect: reflect.Value.SetString using unaddressable value` | You reflected on a copy. Start from a pointer: `reflect.ValueOf(&x).Elem()`. If the message ends `using value obtained using unexported field`, the field can't be set at all. | Section 3, Settable |
| `panic: reflect: call of reflect.Value.NumField on ptr Value` | The argument was a pointer to a struct. Check `Kind()`, and call `Elem()` (after a nil check) before you touch the fields. | Section 3, Type vs Kind |
| `pattern missing.txt: no matching files found` | The file isn't where `//go:embed` looks. Paths are relative to the folder of the `.go` file, and can't use `..`. | Section 4, go:embed |

Still stuck? Reread the section the table points to, then the matching reading above: Go 101 for
constraint corner cases, the iter package docs for iterators, The Laws of Reflection for `reflect`. In
the VS Code panel, `/hint` followed by the task name gives you one hint at a time, never the answer.

## Check yourself

1. What's the difference between `[T int]` and `[T ~int]`, and which should a library usually use?
2. Why can't `func Max[T any](a, b T) T` use `>`? What is the smallest fix?
3. Name the two things Go 1.27 generic methods still can't do.
4. An iterator ignores `yield`'s result and keeps calling it after the loop body breaks. What happens?
5. `reflect.ValueOf(cfg).Field(0).SetString("x")` panics. Why, and how do you fix it?
6. Where does `//go:build integration` go in a file, and how do you include that file in a test run?

<details><summary>Answers</summary>

1. `int` admits only `int`; `~int` admits every type whose underlying type is `int` (`type Score int`). Libraries should usually use `~int`, so callers' named types work. (Section 1, Constraints are type sets.)
2. The type set of `any` includes types without `>` (slices, structs). Use `[T cmp.Ordered]`. (Section 1, Constraints are type sets.)
3. A method in an interface can't declare type parameters, and a generic method never satisfies an interface method, so it can't be called through an interface. (Section 1, Generic methods.)
4. The runtime panics, because calling `yield` after it returned `false` isn't allowed. Check every result and return. (Section 2, the paragraph under the table.)
5. `ValueOf(cfg)` holds a copy, which is not addressable, so not settable. Use `reflect.ValueOf(&cfg).Elem().Field(0).SetString("x")`, and the field must be exported. (Section 3, Settable.)
6. On the first line(s) of the file, before `package`, followed by a blank line. Run `go test -tags integration ./...`. (Section 4, Build constraints.)

</details>
