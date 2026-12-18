# Unit 4 · Methods and Interfaces

> After this unit you can give your types methods, choose value or pointer receivers on purpose, build
> types by composition, and design small interfaces that make code easy to test.

| | |
|-|-|
| **GO7 topics** | Go does OOP: methods and interfaces · Composition and embedding · Interfaces in detail · Designing with interfaces: DI, mocking and SOLID |
| **Spec** | Method declarations; Method sets; Selectors; Method values; Method expressions; Struct types (embedded fields); Interface types; Type assertions; Type switches |
| **Practice** | [README.md](README.md): 6 drills, Lab 4, Exercise 5, HW 2 |

## Before you start

This unit builds on two earlier ones. Methods hang off the structs and pointers of
[unit 2's section on structs](../02-composite-data/NOTES.md#3-structs-struct-tags-and-json) and
[unit 2's section on pointers](../02-composite-data/NOTES.md#4-value-vs-reference-semantics-pointers-and-nil).
Adapters such as `ClockFunc` in section 4 are function types with a method, so keep
[unit 3's section on closures and higher-order functions](../03-functions/NOTES.md#2-closures-and-higher-order-functions)
in mind.

The hardest part is receivers and method sets: when `T` has a method and when only `*T` does, and why the
compiler then says a type "does not implement" an interface. If you come from Java, Python or C#, the
other hard part is unlearning: embedding looks like inheritance and isn't. Both are worth the effort.
Interfaces are how Go code is put together and tested, and every later unit uses them: `error` in unit 5,
fakes in unit 6, `http.Handler` in unit 11.

A good way through:

1. Watch the ★ videos, with the SOLID talk last.
2. Read the notes with `playground/` open. Type each program, then switch a receiver from value to pointer,
   or back, and read what the compiler says.
3. Answer Check yourself without looking.
4. Then the [practice](README.md): Predict and Break it, the drills in order, Lab 4 and Exercise 5, and
   HW 2 last.

## Watch

| | Video | Who | Length |
|-|-------|-----|--------|
| ★ | [Go Class 17: Go does OOP](https://www.youtube.com/watch?v=jexEpE7Yv2A) | Matt Holiday | 10:11 |
| ★ | [Go Class 18: Methods and Interfaces](https://www.youtube.com/watch?v=W3ZWbhQF6wg) | Matt Holiday | 44:30 |
| ★ | [Go Class 19: Composition](https://www.youtube.com/watch?v=0X6AcnwocbM) | Matt Holiday | 31:52 |
| ★ | [Go Class 20: Interfaces & Methods in Detail](https://www.youtube.com/watch?v=AXCIEiebVfI) | Matt Holiday | 34:01 |
| ★ | [SOLID Go Design](https://www.youtube.com/watch?v=zzAdEt3xZ1M) | Dave Cheney | 27:30 |
| | [Go Class 21: Homework #4](https://www.youtube.com/watch?v=YUaruvHkXio) (a web server built with methods) | Matt Holiday | 27:52 |

## Read

- [LGWT: Structs, methods & interfaces](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/structs-methods-and-interfaces): test-first `Shape` with `Area`, the same ground as section 1.
- [Go by Example: Methods](https://gobyexample.com/methods), [Interfaces](https://gobyexample.com/interfaces) and [Struct embedding](https://gobyexample.com/struct-embedding): one screen each.
- [Effective Go: Embedding](https://go.dev/doc/effective_go#embedding): how the standard library composes `io.ReadWriter` and `bufio.ReadWriter`.
- [Effective Go: Interfaces and other types](https://go.dev/doc/effective_go#interfaces_and_types): conversions, assertions and "generality".
- [Go 101: Interfaces](https://go101.org/article/interface.html): boxing, dynamic types and comparisons, in full detail.
- [LGWT: Dependency injection](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/dependency-injection) and [LGWT: Mocking](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/mocking): `io.Writer` as a dependency, spies and fakes.
- [Dave Cheney: SOLID Go Design](https://dave.cheney.net/2016/08/20/solid-go-design): the talk above as an essay.

## 1. Go does OOP: methods and interfaces

Methods let a type carry its own behaviour, and interfaces let code ask for a behaviour without caring
which type provides it. Together they do the work classes and inheritance do elsewhere, so everything else
in this unit rests on this section.

Go has objects without classes. You declare a type, then attach **methods** to it anywhere in the same
package. A method is a function with a *receiver* written before its name:

```go
package main

import "fmt"

// Celsius is a defined type, so it can have methods.
type Celsius float64

func (c Celsius) Fahrenheit() float64 { return float64(c)*9/5 + 32 }

type Counter struct{ n int }

func (c Counter) IncWrong() { c.n++ } // value receiver: changes a copy
func (c *Counter) Inc()     { c.n++ } // pointer receiver: changes the caller's

func main() {
	fmt.Println(Celsius(37).Fahrenheit())
	var c Counter
	c.IncWrong()
	c.Inc() // c is addressable, so this means (&c).Inc()
	fmt.Println(c.n)
}
```

Output:
```
98.6
1
```

- Any **defined type of your package** can have methods: structs, `float64`-based types, slice
  types, func types. You can't add methods to `int` or to another package's type: `cannot define new
  methods on non-local type int`. Define your own type from it, or embed it.
- The receiver is an ordinary named parameter (one or two letters by convention). There is no `this`,
  no static methods (use a package function) and no overloading. Resist naming the receiver `this` or
  `self`: staticcheck flags it (ST1006), and the marker runs staticcheck.
- **Value receiver** = the method gets a copy. **Pointer receiver** = it gets the original. `IncWrong`
  compiles and silently does nothing, and neither the compiler nor vet warns you. staticcheck catches this
  simple case (`ineffective assignment to field Counter.n`), but not a method that also reads the field
  afterwards. When a method seems to do nothing, check its receiver first.

**Choosing a receiver**. Ask in this order:

| Question | If yes |
|----------|--------|
| Does the method change the receiver? | pointer |
| Does the struct hold a `sync.Mutex` or anything that must not be copied? | pointer (vet's `copylocks` catches copies) |
| Is the struct large? | pointer |
| Is it a small value that acts like a number (`Point`, `Celsius`, `time.Time`)? | value |
| Does any other method of the type need a pointer? | pointer for **all** of them, for one consistent method set |

Most of the time the first and last rows decide it. If you're still unsure, Go's Code Review Comments ends
its advice on receivers with "when in doubt, use a pointer receiver".

**Addressability**. `c.Inc()` on a `Counter` variable works because the compiler
rewrites it to `(&c).Inc()`, but only when `c` is *addressable*: a variable, a slice element, or a field of
an addressable struct. A map element (`m["a"].Inc()`) or a function result (`newCounter().Inc()`) isn't
addressable, so you get `cannot call pointer method Inc on Counter`. A map moves its entries as it grows,
so Go never lets you hold the address of one, and a function result is a temporary with no variable behind
it. Fix it by storing pointers (`map[string]*Counter`) or by copying out, calling, and storing back.

**Method sets** decide which interfaces a type implements:

| Type | Method set |
|------|-----------|
| `T` | methods with receiver `T` |
| `*T` | methods with receiver `T` **and** `*T` |
| struct embedding `T` | `S` gets `T`'s value methods; `*S` gets `T`'s value and pointer methods |
| struct embedding `*T` | `S` and `*S` both get all of `T`'s methods |

So `Counter`'s method set is `{IncWrong}`, while `*Counter`'s is `{IncWrong, Inc}`. The call `c.Inc()`
compiled only because `c` is addressable, not because `Counter` "has" `Inc`. This table is behind most of
the compile errors in this unit, so come back to it whenever a message mentions a pointer receiver.

**Method values and method expressions**. `p.String` without parentheses is a
function value with the receiver already bound. A value receiver is copied *at that moment*, and a
pointer receiver saves the pointer. `Point.String` is a method expression, a function whose first
parameter is the receiver:

```go
package main

import "fmt"

type Point struct{ X, Y int }

func (p Point) String() string   { return fmt.Sprintf("(%d,%d)", p.X, p.Y) }
func (p *Point) Move(dx, dy int) { p.X += dx; p.Y += dy }

func main() {
	p := Point{1, 2}
	show := p.String // method value: a copy of p is saved now
	move := p.Move   // method value: &p is saved
	p.X = 100
	move(1, 1)
	fmt.Println(show(), p)

	str := Point.String // method expression: func(Point) string
	mv := (*Point).Move // method expression: func(*Point, int, int)
	mv(&p, -100, 0)
	fmt.Println(str(p))
}
```

Output:
```
(1,2) (101,3)
(1,3)
```

Method values are how you pass "this object's method" as a callback, anywhere unit 3 passed a function:
`http.HandleFunc("/", srv.handleHome)`.

**Constructors**. Go has none. A zero value that works needs no setup, and an ordinary function can
return an error alongside the value it builds, so Go programmers use two habits instead. First, make the
zero value useful: `var b strings.Builder` and `var mu sync.Mutex` work at once. Second, when a value needs
checking, write `NewX(...) (*X, error)` and keep the fields unexported so other packages must go
through it. Use a config struct instead of a long parameter list: `NewServer(Config{Port: 8080})`.

**Interfaces, first look**. An interface lists methods. Any type whose method set
contains them *implements* it, with no `implements` keyword. Because the type never names the interface,
a type written years ago can satisfy an interface you declare today, and section 4 builds on that. Here is
one interface and a type that implements it:

```go
type Shape interface { // fragment
	Area() float64
	Perimeter() float64
}

type Rect struct{ W, H float64 }

func (r Rect) Area() float64      { return r.W * r.H }
func (r Rect) Perimeter() float64 { return 2 * (r.W + r.H) }

// Compile-time check: the build fails here if Rect stops implementing Shape.
var _ Shape = Rect{}
```

With a `Circle` written the same way, `for _, s := range []Shape{Rect{3, 4}, Circle{1}}` prints
`main.Rect area 12.00 perimeter 14.00` and `main.Circle area 3.14 perimeter 6.28` through `%T`.

For a pointer-receiver type, write the check as `var _ Shape = (*Tri)(nil)`. A missing method is then
reported at the type, `*Tri does not implement Shape (missing method Perimeter)`, and not in some
distant caller.

## 2. Composition and embedding

Real codebases have types that share pieces: timestamps on every record, a logger in every service. Go
shares them by putting one struct inside another rather than by inheritance, and this section shows what
that gives you and what it doesn't.

A struct field with a type but no name is **embedded**. Its fields and methods are *promoted*: if
`d.Animal.Name` is legal, so is `d.Name`. The field's own name is the type's name
(`Animal`, or `Mutex` for an embedded `*sync.Mutex`).

```go
package main

import "fmt"

type Animal struct {
	Name string
	Legs int
}

func (a Animal) Describe() string    { return fmt.Sprintf("%s, %d legs", a.Name, a.Legs) }
func (a *Animal) Rename(name string) { a.Name = name }

// Dog embeds Animal: the field is called Animal, after its type.
type Dog struct {
	Animal
	Breed string
}

// Bird declares its own Describe, which shadows Animal's.
type Bird struct{ Animal }

func (b Bird) Describe() string { return b.Animal.Describe() + ", flies" }

func main() {
	d := Dog{Name: "Rex", Legs: 4, Breed: "collie"} // Go 1.27: promoted-field keys
	d.Rename("Max")                                 // (&d.Animal).Rename("Max")
	fmt.Println(d.Name, d.Animal.Name, d.Describe())
	b := Bird{Animal{"Polly", 2}}
	fmt.Println(b.Describe(), "|", b.Animal.Describe())
}
```

Output:
```
Max Max Max, 4 legs
Polly, 2 legs, flies | Polly, 2 legs
```

- **Depth decides.** `x.f` picks the `f` at the shallowest depth. `Bird.Describe` (depth 0) shadows
  `Animal.Describe` (depth 1), which stays reachable by its full path. Two names at the same shallowest
  depth make the selector *ambiguous*: `ambiguous selector p.ID`. Write `p.Person.ID` instead.
- **Embedding is not inheritance**. A promoted method still runs with the embedded
  value as its receiver and never calls back into the outer type. Here `Derived.Hello()` prints
  `Hello from Base`, even though `Derived` declares its own `Name`. There are no virtual methods and no
  `super`, and a `Derived` is not a `Base`: you pass `d.Base`, not `d`. When you need "different types,
  same behaviour", use an interface. Readers from Java or Python trip on this rule more than any other,
  because the code looks like a subclass. Read embedding as "has a", never "is a".
- **Go 1.27: literal keys may name promoted fields**. `Dog{Name: "Rex"}` above used to
  need `Dog{Animal: Animal{Name: "Rex"}}`. There are two limits, both compile errors:

  ```
  Named{Point: Point{1, 2}, X: 5}  → cannot specify promoted field X and enclosing embedded field Point
  PtrNamed{X: 1}  (embeds *Point)  → invalid implicit pointer indirection to reach X
  ```

**Embedding an interface in a struct** is the standard *decorator* pattern. The struct gets every method
of the interface for free, and it overrides the one it cares about:

```go
package main

import (
	"fmt"
	"io"
	"os"
)

// countingWriter embeds an io.Writer: every method of the interface is
// promoted, and the one we declare (Write) replaces the promoted one.
type countingWriter struct {
	io.Writer
	n int
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.Writer.Write(p) // call the embedded writer explicitly
	c.n += n
	return n, err
}

func main() {
	cw := &countingWriter{Writer: os.Stdout}
	fmt.Fprintln(cw, "hello, embedding")
	fmt.Fprintf(cw, "%d + %d = %d\n", 2, 2, 4)
	fmt.Println("bytes written:", cw.n)
}
```

Output:
```
hello, embedding
2 + 2 = 4
bytes written: 27
```

Set the embedded field when you build the value. Left out, it stays a nil interface, and the first call
through it panics with `invalid memory address or nil pointer dereference`.

**Embedding interfaces in interfaces** combines method lists: `type ReadWriter interface { Reader;
Writer }`. A value of the bigger interface can be assigned to the smaller one with no conversion.

## 3. Interfaces in detail

Section 1 showed what an interface is for. This section shows what an interface value holds, and once you
can picture that, nearly every surprising interface bug makes sense, including an error that isn't nil
when it looks nil.

**An interface value is a pair**: a *dynamic type* and a *dynamic value*. It is `nil` only when both are
unset.

```go
package main

import "fmt"

type Shape interface{ Area() float64 }

type Rect struct{ W, H float64 }

func (r Rect) Area() float64 { return r.W * r.H }

type Square struct{ Side float64 }

func (s *Square) Area() float64 { return s.Side * s.Side } // pointer receiver

func show(s Shape) { fmt.Printf("%-13T %-6s nil=%v\n", s, fmt.Sprint(s), s == nil) }

func main() {
	var s Shape // no dynamic type, no dynamic value
	show(s)
	r := Rect{3, 4}
	s = r // the interface holds a copy of r
	r.W = 100
	show(s)
	s = &Square{2} // only *Square has Area
	show(s)
}
```

Output:
```
<nil>         <nil>  nil=true
main.Rect     {3 4}  nil=false
*main.Square  &{2}   nil=false
```

- Assigning a value **copies** it into the interface (the later `r.W = 100` doesn't show). Assigning a
  pointer shares.
- `any` is `interface{}`, which every type satisfies. It switches off type checking, so use it only at real
  boundaries such as `fmt` or JSON.
- **Pointer receivers and interfaces**. `var b Shape = Square{2}` fails: `Square does
  not implement Shape (method Area has pointer receiver)`. The interface would hold an unaddressable
  copy, so the method could never change your `Square`. The rule: if any method of `T` has a pointer
  receiver, store `*T` in interfaces.

**Type assertions** get the concrete value back. `x.(T)` panics if it's wrong, and
`v, ok := x.(T)` never panics. Use the single-value form only where a wrong type would be a bug in your own
program; for anything that came from input, use comma-ok. Asserting to an *interface* type asks "does the
dynamic type have these methods?":

```go
package main

import "fmt"

type Celsius float64

func (c Celsius) String() string { return fmt.Sprintf("%.1f°C", float64(c)) }

func main() {
	var x any = Celsius(21.5)
	if s, ok := x.(fmt.Stringer); ok { // assert to an interface: "has String?"
		fmt.Println("Stringer:", s.String())
	}
	f, ok := x.(float64) // assert to a concrete type: exactly float64?
	fmt.Println(f, ok)
	n := x.(int) // single-value form: panics on failure
	fmt.Println(n)
}
```

Output:
```
Stringer: 21.5°C
0 false
panic: interface conversion: interface {} is main.Celsius, not int
```

`x.(float64)` fails although `Celsius` is a `float64` underneath, because the dynamic type must match
exactly. Assertions to an interface power the **optional interface** pattern: the standard library checks
`w.(http.Flusher)` or `r.(io.WriterTo)` and uses the extra method when it exists.

**Type switches** branch on the dynamic type:

```go
package main

import (
	"fmt"
	"strings"
)

func describe(x any) string {
	switch v := x.(type) {
	case nil:
		return "nil"
	case int:
		return fmt.Sprint("int doubled: ", v*2) // v is an int here
	case string:
		return "string: " + strings.ToUpper(v) // v is a string here
	case error:
		return "error: " + v.Error() // an interface case matches implementers
	case fmt.Stringer, []int:
		return fmt.Sprintf("two types, v is any: %v", v)
	default:
		return fmt.Sprintf("other: %T", v)
	}
}

func main() {
	for _, x := range []any{nil, 21, "go", fmt.Errorf("oops"), []int{1}, 2.5} {
		fmt.Println(describe(x))
	}
}
```

Output:
```
nil
int doubled: 42
string: GO
error: oops
two types, v is any: [1]
other: float64
```

In a one-type case `v` has that type. In a multi-type case or `default` it keeps the guard's type
(`any`). Cases are tried in order, and `fallthrough` isn't allowed.

**The interfaces you'll meet everywhere**. You'll implement most of these yourself before the course ends,
and knowing their exact method signatures saves a trip to the docs:

| Interface | Method | Used by |
|-----------|--------|---------|
| `fmt.Stringer` | `String() string` | `fmt` printing |
| `error` | `Error() string` | every function that can fail (unit 5) |
| `io.Reader` | `Read(p []byte) (n int, err error)` | files, sockets, `strings.NewReader`, decompressors |
| `io.Writer` | `Write(p []byte) (n int, err error)` | `os.Stdout`, files, `bytes.Buffer`, hashes, HTTP responses |
| `sort.Interface` | `Len`, `Less`, `Swap` | `sort.Sort`; new code uses `slices.SortFunc` |

Trap: a `String` method on a *pointer* receiver is ignored when you print a *value*.
`fmt.Println(acc)` prints `{Tariro 150}`, while `fmt.Println(&acc)` prints `Tariro: $150`.
`Read` fills as much of `p` as it can, may return `n > 0` *and* an error together, and signals the end with
`io.EOF`.

**The nil-pointer-in-an-interface trap**. Almost every Go programmer meets this one once, usually as an
`if err != nil` that fires when nothing failed. An interface holding a nil pointer has a dynamic
type, so it is *not* nil:

```go
func check(ok bool) error { // fragment: MyErr has func (e *MyErr) Error() string
	var e *MyErr // nil pointer
	if !ok {
		e = &MyErr{"failed"}
	}
	return e // BUG: the error holds (type *MyErr, value nil)
}
```

`check(true) == nil` is `false`, and `%T` prints `*main.MyErr`. The fixed version ends with `return nil`
and gives `true` and `<nil>`.

Rule: never return a typed nil pointer through an interface result. Write `return nil`, and declare
locals as `var err error`.

## 4. Designing with interfaces: DI, mocking and SOLID

Sections 1 to 3 cover how interfaces work. This one is about where to put them, so that each part of a
program can be tested on its own, with no real database, clock or network behind it.

**Accept interfaces, return structs.** In Go the *consumer* declares the small interface it needs, next
to the code that uses it. Producers return concrete types, so they don't need to know who will use them.
Interfaces are satisfied implicitly, which makes this free. One or two methods is normal, and the
bigger the interface, the weaker the abstraction (a Go proverb). Coming from Java, where the interface is
written first and each class declares `implements`, this feels backwards at first. It works because Go
never asks the producer to name the interface.

**Dependency injection** means passing dependencies in, usually to a constructor, instead of reaching
for globals such as `time.Now`, `os.Stdout` or a package-level DB handle:

```go
package main

import (
	"fmt"
	"io"
	"os"
	"time"
)

// Clock is declared here, by the code that needs it: one method.
type Clock interface{ Now() time.Time }

// ClockFunc lets an ordinary function satisfy Clock (like http.HandlerFunc).
type ClockFunc func() time.Time

func (f ClockFunc) Now() time.Time { return f() }

type Greeter struct {
	clock Clock
	out   io.Writer
}

// NewGreeter receives its dependencies instead of reaching for globals.
func NewGreeter(c Clock, w io.Writer) *Greeter { return &Greeter{clock: c, out: w} }

func (g *Greeter) Greet(name string) {
	part := "morning"
	if g.clock.Now().Hour() >= 12 {
		part = "afternoon"
	}
	fmt.Fprintf(g.out, "Good %s, %s!\n", part, name)
}

func main() {
	NewGreeter(ClockFunc(time.Now), os.Stdout).Greet("Ada")
}
```

The test injects a fixed clock and a buffer. There is no mocking library, and the result is exact. Whenever
a test of yours passes only at certain times of day, or needs `time.Sleep`, look for a dependency to inject
like this:

```go
func TestGreetAfternoon(t *testing.T) { // fragment: main_test.go
	fixed := ClockFunc(func() time.Time {
		return time.Date(2026, 12, 18, 15, 0, 0, 0, time.UTC)
	})
	var buf bytes.Buffer
	NewGreeter(fixed, &buf).Greet("Ada")
	if got, want := buf.String(), "Good afternoon, Ada!\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
```

```
--- PASS: TestGreetAfternoon (0.00s)
```

**Test doubles, by name.** A *stub* returns canned answers. A *fake* is a small working implementation,
such as an in-memory store backed by a map. A *spy* records calls so a test can check them (LGWT's
`SpySleeper`). A *mock* comes from a framework and checks expectations. In Go, prefer hand-written
fakes and spies: interfaces are small, so they take a few lines. Test **behaviour**, meaning outputs and
state, rather than call counts, wherever you can.

**SOLID, the Go way** (Cheney). You don't need to memorise the table. HW 2 asks you to find each letter in
your own code, and that is where the principles start to mean something:

| Principle | In Go |
|-----------|-------|
| Single responsibility | a package does one thing and is named for it (`money`, not `utils`) |
| Open/closed | extend by embedding and wrapping (the decorator above), not by editing |
| Liskov substitution | any type with the methods works; keep interfaces small so substitutes are easy |
| Interface segregation | ask for the least you need: `io.Reader`, not `*os.File` |
| Dependency inversion | high-level code owns the interface; low-level code implements it without importing it |

Warnings: don't define an interface before you have two implementations or a test that needs one.
Don't return interfaces from constructors "for flexibility". And don't put an interface next to its only
implementation "for mocking": put it with the consumer. Each of these adds a layer a reader has to see
through, and an interface the consumer declares when a test needs it does the same job.

## Key points

- Methods attach to any defined type of your package. The receiver is a named parameter, not `this`.
- Pointer receiver when the method changes state, holds a lock, or the type is large; then pointer for all methods.
- `x.M()` with a pointer method needs `x` addressable: map elements and function results are not.
- Method sets: `T` has value methods, `*T` has both. That decides which interfaces each implements.
- Embedding promotes fields and methods by depth. It is composition, never inheritance.
- Go 1.27 lets literal keys name promoted fields, but not through an embedded pointer and not twice.
- An interface value is (dynamic type, value), and a nil pointer inside it makes it non-nil.
- `v, ok := x.(T)` for anything that depends on input; a type switch when there are several types.
- Consumers own small interfaces; constructors take dependencies; tests use fakes, not frameworks.

## If you get stuck

| What you see | What it usually means | Where to look |
|--------------|-----------------------|---------------|
| `Square does not implement Shape (method Area has pointer receiver)` | Only `*Square` has `Area`, so the value can't go into the interface. Store a pointer. | Section 3, Pointer receivers and interfaces; section 1, Method sets |
| `*Tri does not implement Shape (missing method Perimeter)` | The method is absent or spelled differently; case counts. The `have` and `want` lines under the message show the difference. | Section 1, Interfaces, first look |
| `cannot call pointer method Grow on Rect` | You called a pointer method on something Go can't take the address of, such as a map element or a function result. | Section 1, Addressability |
| A method runs but its change is gone afterwards | It has a value receiver, so it changed a copy. | Section 1, Choosing a receiver |
| `fmt` prints `{Tariro 150}` and ignores your `String` method | `String` has a pointer receiver and you printed a value. | Section 3, the trap under the interfaces table |
| `if err != nil` fires although nothing failed, and the error prints as `<nil>` | A nil pointer was returned through an `error` result, so the interface isn't nil. Return a literal `nil`. | Section 3, The nil-pointer-in-an-interface trap |
| `panic: interface conversion: interface {} is string, not int` | A single-value type assertion met a different type. Use `v, ok := x.(int)` when the value comes from input. | Section 3, Type assertions |
| `panic: runtime error: invalid memory address or nil pointer dereference` inside a wrapper type | An embedded interface field was never set, so the promoted call goes through nil. | Section 2, Embedding an interface in a struct |

Still stuck? Reread the section the table points to, then the matching reading above; Go 101's article on
interfaces goes deeper on dynamic types. In the VS Code panel, `/hint` followed by the task name gives you
one hint at a time, never the answer.

## Check yourself

1. `type Rect struct{ W, H float64 }` has `Area()` with a value receiver and `Grow(f)` with a pointer receiver. Which of `Rect` and `*Rect` implements `interface{ Area() float64; Grow(float64) }`?
2. Why does `m["a"].Grow(2)` fail on a `map[string]Rect`, and what are two fixes?
3. `Derived` embeds `Base`; `Base.Hello()` calls `b.Name()`, and both types declare `Name`. What does `Derived{}.Hello()` call, and why?
4. A function returns `error`, and on success it returns a `*MyErr` variable that is nil. What does the caller's `if err != nil` do?
5. Your service calls `time.Now()` directly and its tests are flaky around midnight. What do you change, and where does the new interface live?

<details><summary>Answers</summary>

1. Only `*Rect`. `Grow` is in `*Rect`'s method set, not `Rect`'s. (Section 1, Method sets.)
2. Map elements aren't addressable, so the compiler can't take `&m["a"]`. Store `*Rect` in the map, or copy out, call `Grow`, and store back. (Section 1, Addressability.)
3. `Base.Name`. A promoted method runs with the embedded `Base` as its receiver, which knows nothing about `Derived`. There are no virtual methods. (Section 2, Embedding is not inheritance.)
4. It reports a failure. The interface holds `(*MyErr, nil)`, which isn't a nil interface. Return a literal `nil`. (Section 3, The nil-pointer-in-an-interface trap.)
5. Inject a `Clock` (a one-method interface, or a `func() time.Time`) through the constructor. Declare the interface in the service's own package, next to the code that uses it. (Section 4, Dependency injection, and Accept interfaces, return structs.)

</details>
