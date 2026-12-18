# Unit 2 · Composite Data

> After this unit you can choose between arrays, slices, maps and structs, predict when two values share
> memory, move data in and out of JSON, use pointers and nil without surprises, and search text with
> regular expressions.

| | |
|-|-|
| **GO7 topics** | Arrays, slices and maps · Slices in detail · Structs, struct tags and JSON · Value vs reference semantics, pointers and nil · Regular expressions and text search |
| **Spec** | Array types; Slice types; Map types; Struct types; Pointer types; Composite literals; Index and Slice expressions; Appending to and copying slices; Address operators; Allocation |
| **Practice** | [README.md](README.md): 4 drills, Lab 2, HW 1, Exercise 3 |

## Before you start

From unit 1 you need the basic types and conversions, how a string holds bytes and runes
([unit 1's section on strings](../01-basics/NOTES.md#2-strings-bytes-and-runes)), and the rule that
`range` hands you a copy of each element
([unit 1's section on control flow](../01-basics/NOTES.md#3-control-flow-and-declarations)). Almost
every task here also reads its input with `bufio.Scanner`, as in unit 1's section 4.

The hard part of this unit is sharing. Two slices can show the same array, so a change through one
appears in the other. A map passed to a function can be changed by it, while a struct passed the same
way is a copy. Most bugs in this unit, and a good share of the ones in production Go, come from not
knowing which of these you're holding. Sections 2 and 4 give you the rules. Once they click, you can
read any assignment or function call and say what it does to your data, and that pays off in every
later unit, most of all in concurrency (unit 7).

A good way through:

1. Watch the ★ videos. Slices in Detail is the one to rewatch if section 2 doesn't click.
2. Read with `playground/` open and a pen. For every slicing example, draw the array and each slice's
   pointer, length and capacity before you look at the output.
3. Answer Check yourself without looking. A question you miss tells you which section to reread.
4. Then start the [practice](README.md).

## Watch

| | Video | Who | Length |
|-|-------|-----|--------|
| ★ | [Go Class 05: Arrays, Slices, and Maps](https://www.youtube.com/watch?v=T0Xymg0_aSU) | Matt Holiday | 48:13 |
| ★ | [Go Class 10: Slices in Detail](https://www.youtube.com/watch?v=pHl9r3B2DFI) | Matt Holiday | 30:20 |
| ★ | [Go Class 12: Structs, Struct tags & JSON](https://www.youtube.com/watch?v=0m6iFd9N_CY) | Matt Holiday | 42:23 |
| ★ | [Go Class 14: Reference & Value Semantics](https://www.youtube.com/watch?v=904pyovPvXM) | Matt Holiday | 23:37 |
| ★ | [Go Class 13: Regular Expressions & Search](https://www.youtube.com/watch?v=XCE0psygwj8) | Matt Holiday | 45:57 |
| ★ | [Understanding nil](https://www.youtube.com/watch?v=ynoY2xz-F8s) | Francesc Campoy | 30:59 |
| | [Maps in detail](https://www.youtube.com/watch?v=IQ3esT7AgBs) | Dave Cheney | 32:16 |

## Read

- [LGWT: Arrays and slices](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/arrays-and-slices) and [LGWT: Maps](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/maps): the same ideas, test first.
- [Go maps in action](https://go.dev/blog/maps): zero values, comma-ok, maps of slices, concurrency caveats.
- [Go slices: usage and internals](https://go.dev/blog/slices-intro): the slice header, drawn.
- [Arrays, slices (and strings): the mechanics of append](https://go.dev/blog/slices): why `append` returns a slice.
- [100 Go Mistakes: Data types](https://100go.co/#data-types): mistakes #17–#29, mostly slices and maps.
- [Go 101: Arrays, slices and maps](https://go101.org/article/container.html): the precise rules, with edge cases.
- [Go by Example: Structs](https://gobyexample.com/structs), [JSON](https://gobyexample.com/json) and [JSON and Go](https://go.dev/blog/json): encoding, decoding and tags.
- [LGWT: Pointers and errors](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/pointers-and-errors) and [Go by Example: Pointers](https://gobyexample.com/pointers).
- [Go by Example: Regular expressions](https://gobyexample.com/regular-expressions), [Text templates](https://gobyexample.com/text-templates), and the [RE2 syntax](https://pkg.go.dev/regexp/syntax) reference.

## 1. Arrays, slices and maps

Nearly every program keeps a list of things or looks things up by a key. Go builds in three containers
for that: arrays, slices and maps. Choosing between them, and knowing what each does when you copy it,
is the core skill of this unit.

**Arrays are values**. `[3]int` and `[4]int` are different types: the length is part of the
type. An array variable holds its elements, so assignment and parameter passing copy all of them, and
`==` compares contents. `[...]int{1, 2, 3}` lets the compiler count. Fixed arrays are rare in everyday
Go. You'll meet them as map keys (`[32]byte` hashes) and inside slices.

**A slice is a window onto an array**. It is a three-word header holding a pointer to an element,
a length and a capacity. `arr[low:high]` shows elements `low` up to (not including) `high`. `make([]T, len,
cap)` allocates a hidden array. Indexing checks the length, not the capacity: the spare room past the
length is reached through `append` or by reslicing, never by indexing.

```go
// Arrays are values; a slice is a window onto an array.
package main

import "fmt"

func main() {
	a := [3]int{1, 2, 3}
	b := a // copies all three elements
	b[0] = 100
	fmt.Println(a, b, a == [3]int{1, 2, 3})

	arr := [6]int{10, 20, 30, 40, 50, 60}
	s := arr[1:4] // pointer to arr[1], len 3, cap 5
	fmt.Println(s, len(s), cap(s))
	s[0] = 99 // writes into arr: s has no elements of its own
	fmt.Println(arr)

	r := make([]int, 0, 10) // len 0, cap 10: room to append
	r = append(r, 7)
	fmt.Println(r, len(r), cap(r))
}
```

Output:
```
[1 2 3] [100 2 3] true
[20 30 40] 3 5
[10 99 30 40 50 60]
[7] 1 10
```

A slice of slices is a grid. Each row is a separate slice, so rows may differ in length.

**Maps** are built in: `m[k] = v`, `m[k]`, `len(m)`, `delete(m, k)` and `clear(m)`. The key type
must be comparable, which rules out slices, maps and functions as keys. A missing key reads as the zero
value, so `counts[w]++` needs no special case. When "absent" and "zero" differ, use comma-ok. Map order is
random on purpose, so that no program comes to depend on an order the language never promised. Sort the
keys when order matters. `fmt` sorts them for printing, which is why a printed map can look ordered
while a `range` over it isn't.

```go
// Maps: add, update, comma-ok, group with a map of slices, delete.
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	ages := map[string]int{"Tariro": 20, "Kuda": 23}
	ages["Rufaro"] = 19
	ages["Kuda"]++            // missing or present, ++ just works
	age, ok := ages["Nobody"] // comma-ok tells "absent" from "zero"
	fmt.Println(len(ages), ages["Kuda"], age, ok)

	byLetter := map[byte][]string{}
	for _, w := range []string{"apple", "banana", "avocado", "cherry"} {
		byLetter[w[0]] = append(byLetter[w[0]], w) // nil slice + append
	}
	for _, k := range slices.Sorted(maps.Keys(byLetter)) {
		fmt.Printf("%c=%v ", k, byLetter[k])
	}
	fmt.Println()

	delete(ages, "Tariro")
	fmt.Println(ages) // fmt prints maps sorted by key
}
```

Output:
```
3 24 0 false
a=[apple avocado] b=[banana] c=[cherry] 
map[Kuda:24 Rufaro:19]
```

Three map rules to know cold:

- **Grouping is one line**. A missing key gives a nil slice, and `append` accepts nil.
- **Structs and arrays make good composite keys**: `map[Point]int` needs no string
  concatenation. A map element is not addressable, though, because the map moves its elements around as
  it grows and a pointer into it would go stale. `m["home"].X = 10` is a compile error, so
  read the value, change it and store it back. Or store pointers: `map[string]*Point`.
- **A nil map reads like an empty one, but writing to it panics**:
  `panic: assignment to entry in nil map`. Always `make` the map or use a literal first.

**Strings, `[]byte` and `[]rune`**. A string is immutable bytes, by convention UTF-8. `len` counts
bytes, and `s[i:j]` cuts at byte offsets, even in the middle of a character. Converting to `[]byte` or
`[]rune` copies. To build a string piece by piece, use `strings.Builder`, not `+=` in a loop.

```go
// Strings are immutable bytes; []byte and []rune are mutable copies.
package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func main() {
	s := "café"
	fmt.Println(len(s), utf8.RuneCountInString(s))

	b, r := []byte(s), []rune(s) // both copy
	b[0], r[3] = 'C', 'e'
	fmt.Println(string(b), string(r), s)
	fmt.Printf("%q %q\n", s[:3], s[:4]) // slicing cuts bytes, even mid-rune

	var sb strings.Builder // zero value ready to use
	for i := range 3 {
		fmt.Fprintf(&sb, "item%d;", i)
	}
	fmt.Println(sb.String(), strings.Join([]string{"a", "b"}, "-"))
}
```

Output:
```
5 4
Café cafe café
"caf" "caf\xc3"
item0;item1;item2; a-b
```

**Composite literals drop inner types**: `[]Point{{1, 2}, {3, 4}}`, `map[string]Point{"o": {0, 0}}`,
and index keys in arrays (`[128]bool{'a': true}`).

**The `slices` and `maps` packages** replace most hand-written loops: `slices.Sort`, `Index`, `Contains`,
`SortFunc` (with `cmp.Compare` and `cmp.Or` for "by length, then A–Z"), `slices.Sorted(maps.Keys(m))`,
`maps.Clone`. Reach for them before you write a loop. They're tested, and a reader knows at once what
`slices.Contains` does, while a loop has to be read line by line. The built-ins for collections are
`len`, `cap`, `make`, `append`, `copy`, `delete`, `clear`, `min` and `max`.

```go
// fragment
pts := []Point{{1, 2}, {3, 4}}            // Point elided
vowels := [128]bool{'a': true, 'e': true} // index keys
words := []string{"pear", "fig", "banana", "kiwi"}
slices.SortFunc(words, func(a, b string) int {
	return cmp.Or(cmp.Compare(len(a), len(b)), cmp.Compare(a, b))
})
fmt.Println(pts, vowels['e'], words, slices.Index(words, "kiwi"))
// [{1 2} {3 4}] true [fig kiwi pear banana] 1
```

## 2. Slices in detail

Slices are the type you'll use most in Go, and the source of many of its most confusing bugs, because
two slices can quietly share one array. The behaviour is completely regular, though, so a few rules explain all of
it.

Draw the header and the array on paper before you trust your intuition. Four rules cover almost every bug.

1. **Slicing never copies**. Every slice of one array sees the same elements.
2. **`append` writes into spare capacity**. If the slice has room, `append` overwrites whatever
   another slice shows there. If it has none, it moves to a new, larger array. Either way, always assign the
   result: `s = append(s, x)`, because the new length, and maybe a new array, exist only in the header
   `append` returns. A bare `append(s, x)` is a compile error. Growth sizes are an
   implementation detail: on go1.27.1 the capacity goes 0 → 4 → 8 → 16 → 32 for `[]int`.
   Never depend on that.
3. **`a[low:high:max]` caps the capacity**, so the next append must copy and can't trample the original.
4. **`copy(dst, src)` copies `min(len(dst), len(src))` elements** and never grows `dst`. For an
   independent duplicate use `slices.Clone`.

```go
// append writes into spare capacity; a full slice expression stops it.
package main

import (
	"fmt"
	"slices"
)

func main() {
	names := []string{"ann", "ben", "cat", "dan"}
	firstTwo := names[:2] // len 2, cap 4: shares names' array
	firstTwo = append(firstTwo, "XXX")
	fmt.Println(names, firstTwo)

	names = []string{"ann", "ben", "cat", "dan"}
	safe := names[0:2:2] // len 2, cap 2: the next append must copy
	safe = append(safe, "XXX")
	fmt.Println(names, safe)

	dst := make([]string, 2)
	n := copy(dst, names) // copies min(len(dst), len(src))
	clone := slices.Clone(names)
	clone[0] = "zed"
	fmt.Println(n, dst, names[0])

	var none []int // nil: no array at all
	empty := []int{}
	fmt.Println(none == nil, empty == nil, len(none), len(empty))
	none = append(none, 1) // appending to nil is fine
	fmt.Println(none)
}
```

Output:
```
[ann ben XXX dan] [ann ben XXX]
[ann ben cat dan] [ann ben XXX]
2 [ann ben] ann
true false 0 0
[1]
```

**nil vs empty**. Both have length 0, range and append the same, and print as `[]`. They differ only
for `s == nil`, `%#v`, and encoders: `encoding/json` writes `null` for nil and `[]` for empty. Test "no
elements" with `len(s) == 0`, and return nil for "nothing found". The difference matters at an API
boundary, where a client may treat `null` and `[]` differently.

**`range` gives you copies.** The loop variable is a copy of each element, so changing a struct through it
changes nothing. You met this rule in unit 1; with structs it bites harder, because the loop reads as if
it updates each item. Write through the index instead. To remove elements in place, use `slices.DeleteFunc`
(it also clears the freed tail):

```go
// range hands you a copy of each element; write through the index.
package main

import (
	"fmt"
	"slices"
)

type Item struct {
	Name string
	Qty  int
}

func main() {
	items := []Item{{"pen", 3}, {"ink", 0}, {"pad", 5}}
	for _, it := range items {
		it.Qty *= 10 // changes the copy only
	}
	fmt.Println(items)
	for i := range items {
		items[i].Qty *= 10 // changes the element
	}
	fmt.Println(items)

	items = slices.DeleteFunc(items, func(it Item) bool { return it.Qty == 0 })
	fmt.Println(items, len(items))
}
```

Output:
```
[{pen 3} {ink 0} {pad 5}]
[{pen 30} {ink 0} {pad 50}]
[{pen 30} {pad 50}] 2
```

**Two production traps.** Both pass most small tests, which is how they reach production:

- **Pointer to an element, then append.** `p := &s[0]; s = append(s, x)` may move `s` to a new array. `p`
  then points into the old one, and later writes through `p` are invisible in `s`.
- **Small slice, big array.** Keeping `header := data[:64]` of a 10 MB read keeps all 10 MB alive. Copy what
  you keep with `slices.Clone` (100 Go Mistakes #26).

## 3. Structs, struct tags and JSON

A struct groups the fields that describe one thing, such as an order or a log line, and gives the group
a name and a type. Struct tags then let the same type travel in and out of JSON, which is how most
services talk to each other.

**A struct is a sequence of named fields**. Give it a name with `type Point struct{ X, Y int }`.
A struct value contains its fields directly, so assignment copies every field. A slice, map or pointer field
copies only its header, and the copy shares the data. Prefer **keyed literals**: they say what each value
means, and they keep compiling when a field is added. `go vet` flags unkeyed literals of other
packages' structs.

**Comparing structs**. `==` compares field by field when every field is comparable, so a
comparable struct can be a map key. A struct containing a slice, map or function can't use `==`
(the compiler says `struct containing []string cannot be compared`); compare it field by field, with
`slices.Equal` for the slice fields. **Anonymous structs** are the usual shape of test tables:
`[]struct{ in, want string }{...}`.

```go
// Struct literals, copies, comparison, and an anonymous table.
package main

import "fmt"

type Point struct{ X, Y int }

func main() {
	a := Point{X: 3, Y: 4} // keyed: any order, missing fields are zero
	b := Point{Y: 4}
	var z Point // the zero value: {0 0}
	fmt.Printf("%v %+v %#v %v\n", a, b, a, z)

	d := a // copies every field
	d.X = 100
	fmt.Println(a, d, a == Point{3, 4}) // == compares field by field

	visits := map[Point]int{} // comparable structs make good keys
	visits[a]++
	visits[Point{3, 4}]++
	fmt.Println(visits)

	cases := []struct{ in, want string }{{"go", "GO"}, {"Go", "GO"}}
	fmt.Println(len(cases), cases[1].in)
}
```

Output:
```
{3 4} {X:0 Y:4} main.Point{X:3, Y:4} {0 0}
{3 4} {100 4} true
map[{3 4}:2]
2 Go
```

**Field tags** are strings the language ignores and libraries read through reflection.
`encoding/json` uses the `json` key:

| Tag | Effect |
|-----|--------|
| `json:"id"` | the JSON name is `id` |
| `json:"tags,omitempty"` | omit when empty: `""`, 0, false, nil or empty slice/map |
| `json:"at,omitzero"` | omit when the zero value, which also works for structs like `time.Time` (Go 1.24) |
| `json:"-"` | never encoded or decoded |

`encoding/json` sees only **exported** (capitalised) fields, so a tag on `secret` does nothing. The
package is ordinary Go code in another package, and the export rule applies to it like any other
caller. A malformed tag such as `` `json:name` `` compiles silently, and `go vet` reports it, which is
one more reason to run `go vet` before every save.

```go
// Field tags drive encoding/json; only exported fields are seen.
package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Product struct {
	ID       int      `json:"id"`
	Name     string   `json:"name"`
	Tags     []string `json:"tags,omitempty"` // left out when empty
	Internal string   `json:"-"`              // never encoded
	secret   string   // unexported: invisible to json
}

func main() {
	out, err := json.Marshal(Product{ID: 1, Name: "Pen", Internal: "x", secret: "y"})
	fmt.Println(string(out), err)

	var p Product
	err = json.Unmarshal([]byte(`{"id":2,"name":"Ink","colour":"blue"}`), &p)
	fmt.Printf("%+v %v\n", p, err) // unknown "colour" is ignored

	dec := json.NewDecoder(strings.NewReader(`{"id":3,"colour":"red"}`))
	dec.DisallowUnknownFields()
	fmt.Println(dec.Decode(&p))
}
```

Output:
```
{"id":1,"name":"Pen"} <nil>
{ID:2 Name:Ink Tags:[] Internal: secret:} <nil>
json: unknown field "colour"
```

For API input, decode with a `json.Decoder` and `DisallowUnknownFields`, so a typo in a client's field name
fails loudly instead of being dropped. `json.MarshalIndent(v, "", "  ")` gives readable output. Money goes in
integer cents (`int64`), never `float64`.

## 4. Value vs reference semantics, pointers and nil

Every assignment and every function call in Go copies a value. This section answers the question that
follows: what does the copy still share with the original? Get that right and you can tell, by reading
a call, whether it can change your data.

**Pointers**. `&x` gives the address of the variable `x`. `*p` is the variable `p` points to, and
`p.X` is shorthand for `(*p).X` on a struct. There is no pointer arithmetic: `p++` is a compile
error. Returning the address of a local variable is safe, because escape analysis moves it to the
heap. `new(T)` makes a zero `T`, and since Go 1.26 `new(expr)` makes a variable holding a value:
`new(3)` is an `*int`. That is handy for optional fields. Coming from Java or Python, where objects are
always reached through references, note the difference: a Go struct is copied whenever you assign or
pass it, unless you pass a pointer.

```go
// Pointers: & takes an address, * follows it, p.X means (*p).X.
package main

import "fmt"

type Point struct{ X, Y int }

func moveCopy(p Point) { p.X += 10 } // changes its own copy
func movePtr(p *Point) { p.X += 10 } // changes the caller's Point

func newPoint(x, y int) *Point {
	pt := Point{x, y}
	return &pt // fine in Go: pt escapes to the heap
}

func main() {
	pt := Point{1, 2}
	moveCopy(pt)
	movePtr(&pt)
	fmt.Println(pt)

	a, b := newPoint(5, 7), newPoint(5, 7)
	fmt.Println(*a == *b, a == b) // same contents, different variables

	retries := new(3) // Go 1.26: an *int holding 3
	var none *Point
	fmt.Println(*retries, none == nil, new(Point))
}
```

Output:
```
{11 2}
true false
3 true &{0 0}
```

**What a copy shares.** Go always copies, and the question is what the copy shares with the original:

| Type | Assigning or passing copies… | So the receiver can change the caller's… |
|------|-------------------------------|-------------------------------------------|
| `int`, `string`, array, struct of those | the whole value | nothing |
| slice | the header (pointer, len, cap) | elements, but not length (append is invisible) |
| map, channel | a reference to the shared data | entries |
| pointer `*T` | the address | the pointed-to `T` |
| function, interface | a reference/descriptor | whatever it refers to |

Use **value semantics** (pass and store `T`) for small, immutable-feeling data: points, money, timestamps.
Use **pointer semantics** (`*T`) when the value must be changed in place, is large, or must not be copied
(it holds a mutex, a file or a buffer). Pick one per type and stick to it, so that nobody reading a call
has to check the function to learn whether it might change the value. Unit 4 makes this the receiver
choice.

**nil** is the zero value of six kinds of type, and each behaves differently (Campoy's talk):

```go
// nil is the zero value of six kinds of type, and each behaves differently.
package main

import "fmt"

func main() {
	var s []int          // len 0, range and append work
	var m map[string]int // reads work, writes panic
	var p *int           // *p panics
	var f func()         // f() panics
	var e error          // an interface: nil until it holds a value

	s = append(s, 1)
	fmt.Println(s, len(m), m["x"], p == nil, f == nil, e == nil)

	defer func() { fmt.Println("recovered:", recover()) }()
	m["x"] = 1
}
```

Output:
```
[1] 0 0 true true true
recovered: assignment to entry in nil map
```

The sixth kind, a nil channel, blocks forever on send and receive (unit 7).

Dereferencing a nil pointer is Go's `NullPointerException`:
`panic: runtime error: invalid memory address or nil pointer dereference`. Read the trace from the top.
The first frame in your own file is where it happened, and the usual cause is a pointer that was
declared but never set, often one stored in a map or a struct field. Only pointer-ish types can be nil.
A `Point` variable never can, which is a good reason to use values where you can.

## 5. Regular expressions and text search

Logs, user input and config files are all text, and you'll often need to find or pull out parts of
them. Go gives you the `strings` package for fixed patterns, `regexp` for patterns whose shape varies,
and `text/template` to turn data back into text.

Reach for `strings` first: `Contains`, `HasPrefix`, `Index`, `Fields`, `Cut`, `Split`, `ReplaceAll`.
They're faster and clearer. Use `regexp` when the shape varies.

Go's `regexp` is **RE2**. It always runs in time linear in the input, so it has no backreferences and no
lookaround. Compile once, at package level, with `regexp.MustCompile`, which panics on a bad pattern at
start-up rather than mid-request. Write patterns in raw strings (`` `\d+` ``) so backslashes stay literal.
In a double-quoted string, `"\d+"` doesn't even compile: Go reads `\d` as a string escape and reports
`unknown escape`.

| Method | Returns |
|--------|---------|
| `MatchString(s)` | whether there is a match anywhere (anchor with `^…$` for "whole line") |
| `FindString(s)` / `FindAllString(s, -1)` | the first match / all matches |
| `FindStringSubmatch(s)` | the match plus each group; nil if no match |
| `SubexpIndex("name")` | the index of a named group `(?P<name>…)` |
| `ReplaceAllString(s, repl)` / `ReplaceAllStringFunc(s, f)` | a new string with matches replaced |

```go
// regexp: compile once, then match, find and replace.
package main

import (
	"fmt"
	"regexp"
)

var logLine = regexp.MustCompile(`^(?P<level>[A-Z]+) (?P<path>/\S*) (?P<ms>\d+)ms$`)

func main() {
	m := logLine.FindStringSubmatch("WARN /api/orders 812ms")
	if m != nil {
		fmt.Println(m[logLine.SubexpIndex("path")], m[logLine.SubexpIndex("ms")])
	}
	fmt.Println(logLine.MatchString("WARN orders 812ms")) // no leading /

	words := regexp.MustCompile(`[a-z]+`)
	fmt.Println(words.FindAllString("go 1.27, go fast", -1))

	email := regexp.MustCompile(`[\w.+-]+@[\w-]+\.[\w.]+`)
	fmt.Println(email.ReplaceAllString("mail ada@example.com now", "<email>"))
}
```

Output:
```
/api/orders 812
false
[go go fast]
mail <email> now
```

**Text search over a file** combines unit 1's `bufio.Scanner` with a compiled pattern. Scan line by line,
count the line number, and match each line. That is `grep` in fifteen lines, and the shape of HW 1.

**Text templates** turn data into text: reports, emails, config files. `{{.Field}}` prints a field,
`{{range .}}…{{end}}` loops, `{{if …}}` branches, and `printf` formats. Parse once with `template.Must`,
then `Execute` with any value:

```go
// text/template fills a text layout from data.
package main

import (
	"os"
	"text/template"
)

type Line struct {
	Name string
	Qty  int
}

const report = `{{range .}}{{printf "%-5s" .Name}} {{.Qty}}{{if eq .Qty 0}} (out){{end}}
{{end}}`

func main() {
	t := template.Must(template.New("report").Parse(report))
	lines := []Line{{"pen", 3}, {"ink", 0}}
	if err := t.Execute(os.Stdout, lines); err != nil {
		panic(err)
	}
}
```

Output:
```
pen   3
ink   0 (out)
```

Templates read only exported fields, for the same reason `encoding/json` does. Use `html/template`
(unit 11) for anything that ends up in a browser: it escapes for you.

## Key points

- An array is a value whose length is part of its type. A slice is a header (pointer, len, cap) onto an array.
- Slicing shares; `append` may write into shared spare capacity. Always use `s = append(s, …)`, and cap with `a[i:j:j]` or `slices.Clone` when slices must stay independent.
- A missing map key reads as zero. Use comma-ok to tell "absent" from zero. Writing to a nil map panics. Map order is random.
- `range` copies each element, so write through `s[i]` to change it.
- Structs copy field by field and compare with `==` when every field is comparable. Use keyed literals.
- `encoding/json` sees only exported fields. Tags rename, `omitempty`/`omitzero` drop, and `-` hides. Use `DisallowUnknownFields` for strict input.
- Go copies everything. What the copy *shares* depends on the type, and pointers are how you share on purpose.
- nil slices and maps are safe to read. Nil pointers, functions and map writes panic.
- `regexp` is RE2 (linear time, no backreferences): compile once at package level, use named groups, and prefer `strings` when it's enough.

## If you get stuck

| What you see | What it usually means | Where to look |
|--------------|-----------------------|---------------|
| `panic: assignment to entry in nil map` | The map was declared with `var m map[K]V`, or is a struct field, and never made. Create it with `make` or a literal before the first write. | Section 1, the three map rules |
| A change through one slice shows up in another, or an `append` overwrote a value | The slices share one backing array. Cap the capacity with `s[i:j:j]`, or copy with `slices.Clone`. | Section 2, rules 1 to 3 |
| A loop over a slice of structs changed nothing | `for _, v := range s` hands you copies. Write through `s[i]`. | Section 2, `range` gives you copies |
| `cannot assign to struct field m["a"].Count in map` | Map elements aren't addressable. Read the value, change it and store it back, or keep pointers in the map. | Section 1, the three map rules |
| A field is missing from the JSON output, or stays empty after decoding | The field is unexported (lower-case first letter), or its tag is malformed. `go vet` reports bad tags. | Section 3, field tags |
| The output order changes from one run to the next | You ranged over a map. Sort the keys first, for example with `slices.Sorted(maps.Keys(m))`. | Section 1, maps |
| `panic: runtime error: invalid memory address or nil pointer dereference` | A pointer that was never set was followed. The first stack line in your own file shows where. | Section 4, nil |
| `unknown escape` on a line with a regexp | The pattern is in double quotes, so Go reads `\d` as a string escape. Use a raw string in backquotes. | Section 5, Regular expressions and text search |

Still stuck? Reread the section the table points to. For slices, the two Go blog posts in the reading
list draw the header and the array, and are worth a second read. In the VS Code panel, `/hint`
followed by the task name gives you one hint at a time, never the answer.

## Check yourself

1. `a := []int{1, 2, 3, 4}; b := a[1:3]; b = append(b, 9)`. What are `a` and `b`, and what single change keeps `a` intact?
2. Why does `m["home"].X = 10` fail to compile when `m` is a `map[string]Point`, and what are the two fixes?
3. A struct has a field `password string` with the tag `` `json:"password"` ``. Does `json.Marshal` include it? Why?
4. A function receives a `[]int`, sets element 0, then appends a value. Which of the two changes does the caller see?
5. Name two things you can safely do with a nil map, and one that panics.
6. Why should a `regexp` be compiled at package level with `MustCompile` rather than inside the function that uses it?

<details><summary>Answers</summary>

1. `a` is `[1 2 3 9]` and `b` is `[2 3 9]`: `b` had capacity 3, so `append` wrote into `a[3]`. Write `a[1:3:3]` to cap the capacity. (Section 2, Slices in detail.)
2. Map elements aren't addressable. Read, change and store back (`p := m["home"]; p.X = 10; m["home"] = p`), or store pointers (`map[string]*Point`). (Section 1, the three map rules.)
3. No. The field is unexported, and `encoding/json` only sees exported fields, whatever the tag says. (Section 3, field tags.)
4. Only the change to element 0: both headers point at the same array. The caller's header still has the old length, so the appended value is invisible to it; that's why functions that grow a slice return it. (Section 4, What a copy shares.)
5. Read a key (zero value), `len`, `range` and `delete` are all safe. Assigning `m[k] = v` panics. (Section 4, nil, and section 1, the three map rules.)
6. Compiling is expensive, and `MustCompile` panics on a bad pattern. At package level the cost is paid once and a bad pattern fails at start-up, not in the middle of a request. (Section 5, Regular expressions and text search.)

</details>
