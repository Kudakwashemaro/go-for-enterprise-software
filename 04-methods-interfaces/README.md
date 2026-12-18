# Unit 4 · Methods and Interfaces: practice

> Notes: [NOTES.md](NOTES.md)

Run every command from the workbook root. Tests aren't required until unit 6, but most tasks here ask
for one or two. Copy the table-driven shape from unit 0.

Work through the page in order. The drills each practise one idea: d1 and d2 receivers, d3 embedding, d4
to d6 interfaces. Lab 4 and Exercise 5 put them together, and HW 2 is about design, so leave it until the
rest feel routine. Before you save, run `go vet` and `staticcheck` on the task folder as well as the build:
staticcheck catches some receiver mistakes that compile cleanly. A mark under 7 comes with a short "Fix
next" list: fix those points, save, and the task is marked again.

## 1. Predict → `answers.md`

Most of these items turn on two ideas, receivers and what an interface value holds, and predicting first
tells you whether you really have them before a compile error does. Write
`04-methods-interfaces/answers.md`: your prediction first, then what actually happened.

- **P1.**
  ```go
  type C struct{ n int }
  func (c C) IncV()  { c.n++ }
  func (c *C) IncP() { c.n++ }
  // in main:
  c := C{}
  c.IncV()
  c.IncP()
  fmt.Println(c.n)
  ```
- **P2.** `var p *bytes.Buffer; var w io.Writer = p; fmt.Println(w == nil, p == nil)`
- **P3.** `var x any = 3; s, ok := x.(string); fmt.Printf("%q %v\n", s, ok)`
- **P4.** `type Inner struct{}` has `func (Inner) String() string { return "inner" }`, and `type Outer struct{ Inner; N int }`. What does `fmt.Println(Outer{N: 5})` print, and why?
- **P5.** With `Inc` on a `*C` receiver: `d := C{}; inc := d.IncP; inc(); inc(); fmt.Println(d.n)`
- **P6.** `Rect` has methods `Area() float64` and `Grow(f float64)`, which multiplies both sides by `f`. Which receiver kinds should they have? Then: why does `m := map[string]Rect{"a": {1, 2}}; m["a"].Grow(2)` not compile, and what are two fixes? *Hint:* what does `Grow`'s receiver need from `m["a"]`?
- **P7.** `p := Point{1, 2}; f := p.String; p.X = 9; fmt.Println(f())`, where `String` has a value receiver and prints `(X,Y)`. *Hint:* when is the receiver of a method value evaluated?
- **P8.** With `type Logger struct{ Prefix string }` and `type Service struct { Logger; Name string }`, write a Go 1.27 literal that sets the prefix to `"svc: "` and the name to `"users"`. If `Logger` had a method `Log` with a `*Logger` receiver, would `Service`'s method set contain it? *Hint:* the method-set rules for an embedded field in the notes.
- **P9.** A `Logger` interface has one method, `Log(msg string)`. Type `FileLog` declares `func (f *FileLog) Log(msg string)`. Which of `var l Logger = FileLog{}` and `var l Logger = &FileLog{}` compiles, and why? *Hint:* method sets.
- **P10.** Write `kind(x any) string`, which returns `"number"` for `int` and `float64`, `"text"` for `string`, and `"other"` otherwise. *Hint:* a type switch can list two types in one case.

## 2. Break it → `_break/<name>/main.go`

This unit's compiler messages are long, and the useful part is often at the end, in brackets, such as
`(method Area has pointer receiver)`; causing each one on purpose teaches you where to look. Paste the
exact compiler message (or the panic's first line, or the output) into `answers.md`.

| Name | Make this happen |
|------|------------------|
| `missing-method` | `var _ Shape = Tri{}` where `Tri` has `Area` but not `Perimeter` |
| `pointer-receiver` | Assign `Square{2}` to an interface whose method has a `*Square` receiver |
| `not-addressable` | Call a pointer-receiver method on a map element: `m["a"].Grow(2)` |
| `non-local-method` | Declare `func (n int) Double() int` |
| `ambiguous-selector` | Embed two structs that both have `ID`, then read `p.ID` |
| `promoted-key-twice` | `Named{Point: Point{1, 2}, X: 5}` |
| `promoted-key-pointer` | A promoted key through an embedded pointer: `type B struct{ *A }`, then `B{X: 1}` |
| `assertion-panic` | `x.(int)` without `ok` on an `any` holding a string (run time) |
| `nil-interface-trap` | A `func check() error` that returns a nil `*MyErr`; the caller's `if err != nil` fires. Paste the output |

## 3. Build (marked)

### d1-library: a lending library

Folder: `04-methods-interfaces/d1-library/`

```go
type Book struct {
	ISBN, Title, Author string
	Year                int
	OnLoan              bool
}
```

`Library` keeps books in an unexported `map[string]*Book`. Write `NewLibrary()` and the methods
`Add(b Book) error`, `Lend(isbn string) error`, `Return(isbn string) error` and `Available() []Book`
(sorted by title).

**Done when:**
- [ ] `Add` rejects an empty ISBN or title and a duplicate ISBN. `Lend` and `Return` reject unknown ISBNs and the wrong state (lending a book that's already out).
- [ ] `Available` returns copies, so changing a returned `Book` doesn't change the library (tested).
- [ ] Every `Library` method uses a pointer receiver, and a comment says why.
- [ ] The zero `Library` is either usable or unexported, and you can say which you chose.
- [ ] Table-driven tests for the `Lend` and `Return` errors.

**Explain** (comment at the top of main.go): Why do all of `Library`'s methods take `*Library`, even the ones that only read?

**If you get stuck:** Constructors, in section 1 of the notes, covers `NewLibrary` and the zero-value
choice; remember that a nil map can be read but not written. The trap in `Available` is handing out the
`*Book` pointers the library stores, which lets a caller change a book behind the library's back. Sorting by
title is `slices.SortFunc` with `cmp.Compare`, from unit 2's section 1.

### d2-geometry: value types with methods

Folder: `04-methods-interfaces/d2-geometry/`

- `Point{X, Y float64}` with value methods `Dist(q Point) float64`, `Add(q Point) Point` and `String() string` (shows `(1, 2)`).
- `type Path []Point` with `Length() float64` and `Translate(dx, dy float64)`, both on value receivers, and `Append(p Point)` on a pointer receiver.
- In `main`, show a method value keeping the old receiver: `f := p.String; p.X = 9; fmt.Println(f())`.

**Done when:**
- [ ] Tests: the path (0,0)→(3,4) has length 5, and (0,0)→(3,0)→(3,4) has length 7.
- [ ] `Translate` changes the caller's points even with a value receiver (tested).
- [ ] `Append` needs the pointer receiver, and a test fails if you change it to a value receiver. Try it.
- [ ] `fmt.Println(p)` uses your `String` method.

**Explain:** `Translate` has a value receiver, yet it changes the caller's points. Why? And why doesn't the same work for `Append`?

**If you get stuck:** a receiver is copied the same way a parameter is, so before you write `Translate` and
`Append`, reread what a copy of a slice shares (unit 2's section 2, Slices in detail). The length is the
sum of `Dist` between neighbouring points; write the two length tests first. For the method value in
`main`, section 1 of the notes, Method values and method expressions, has the same example with a struct.

### d3-embedding: shared fields without inheritance

Folder: `04-methods-interfaces/d3-embedding/`

```go
type Timestamps struct {
	CreatedAt, UpdatedAt time.Time
}
```

Give `Timestamps` the methods `Touch(now time.Time)` (sets `CreatedAt` the first time and `UpdatedAt`
every time) and `Age(now time.Time) time.Duration`. Embed it in `User{Name, Email string}` and
`Order{ID int; TotalCents int64}`. `Order` gets its own `Touch`, which prints a line and then calls the
embedded one.

**Done when:**
- [ ] `Timestamps`' fields and methods are written once and promoted, never copied into `User` or `Order`.
- [ ] One literal uses a Go 1.27 promoted key: `User{Name: "Ada", CreatedAt: t0}`.
- [ ] `Order.Touch` calls `o.Timestamps.Touch(now)` explicitly.
- [ ] A function `stamp(ts *Timestamps, now time.Time)` is called with `&u.Timestamps`, and a comment shows the compile error you get with `&u`.
- [ ] Time is passed in (`now`), never read inside, so the tests are exact.

**Explain:** `Order` embeds `Timestamps`. Why can't you pass an `*Order` to a function that takes `*Timestamps`?

**If you get stuck:** `Touch` changes the struct, so settle its receiver first (section 1 of the notes,
Choosing a receiver). Promotion and shadowing are in section 2: once `Order` declares its own `Touch`, the
embedded one is still reachable by its full path, as `Bird.Describe` does with `Animal`. For the `&u`
comment, write the call, run `go build`, and copy the message.

### d4-notifier: one interface, several senders

Folder: `04-methods-interfaces/d4-notifier/`

```go
type Notifier interface {
	Notify(to, msg string) error
}
```

- `EmailNotifier`: `to` must contain exactly one `@`, otherwise `ErrInvalidRecipient`.
- `SMSNotifier`: `to` must be `+` followed by 9 to 15 digits, otherwise `ErrInvalidRecipient`. A message over 160 characters gives `ErrMessageTooLong`.
- Both "send" by writing a line to an `io.Writer` field (`Out`), so tests can use a `bytes.Buffer`.
- `MultiNotifier []Notifier` sends through all of them and joins every error with `errors.Join`.

**Done when:**
- [ ] Sentinel errors are wrapped with detail: `fmt.Errorf("email %q: %w", to, ErrInvalidRecipient)`.
- [ ] `MultiNotifier` returns `nil` when everything succeeds, and `errors.Is` finds each sentinel in the joined error (tested).
- [ ] Only `main` writes to `os.Stdout` directly.
- [ ] Compile-time checks: `var _ Notifier = ...` for all three types.
- [ ] Table-driven tests for each notifier.

**Explain:** `MultiNotifier` is a slice type, not a struct. How does it satisfy `Notifier`, and why is that allowed?

**If you get stuck:** sentinel errors, `%w` and `errors.Join` belong to unit 5; its section 1, Error
handling, has the shapes, and you can read it now. Validate the recipient before anything is written to
`Out`, so a rejected message leaves no trace. In `MultiNotifier`, collect the errors as you go and join them
once at the end; `errors.Join` returns nil when every error it gets is nil.

### d5-rot13: implement io.Reader and io.Writer

Folder: `04-methods-interfaces/d5-rot13/`

`rot13Reader{r io.Reader}` reads from `r` and rotates letters by 13.
`countingWriter{w io.Writer; n int64}` passes writes through and counts the bytes.

```
$ echo 'Hello, World!' | go run ./04-methods-interfaces/d5-rot13
Uryyb, Jbeyq!
14 bytes                                           (on standard error)
```

**Done when:**
- [ ] `main` is just `io.Copy(counter, rot13Reader{os.Stdin})` plus error handling and the count.
- [ ] The input is never read whole into memory.
- [ ] Tests: the sample above; rot13 applied twice gives the original; reading through `iotest.OneByteReader` (package `testing/iotest`) still works.
- [ ] Only ASCII letters change. Digits, punctuation and `é` pass through.

**Explain:** `Read` may return `n > 0` and an error at the same time. How does your `Read` handle that?

**If you get stuck:** the `io.Reader` contract is under the table of common interfaces in section 3 of the
notes; read it twice before you write `Read`, because your `Read` must keep it for whatever the inner reader
returns. After a `Read`, only the first `n` bytes of `p` hold new data. The counting writer is the
`countingWriter` decorator from section 2 with a named field instead of an embedded one.

### d6-describe: walk decoded JSON with a type switch

Folder: `04-methods-interfaces/d6-describe/`

Write `describe(v any) string` with a type switch that handles what `json.Unmarshal` produces when it
decodes into `any`: `nil`, `bool`, `float64`, `string`, `[]any` and `map[string]any` (keys sorted),
recursing into nested values. Add a case for `fmt.Stringer`, and a default that prints `unknown(%T)`.

```
$ echo '{"name":"Ada","age":36,"langs":["go","python"],"admin":false,"manager":null}' \
    | go run ./04-methods-interfaces/d6-describe
{admin: false, age: 36, langs: ["go", "python"], manager: null, name: "Ada"}
```

**Done when:**
- [ ] The output matches the sample exactly (numbers via `strconv.FormatFloat(f, 'g', -1, 64)`).
- [ ] Nested arrays and objects work to any depth (tested).
- [ ] Map keys are sorted.

**Explain:** In `case []any:` the variable has type `[]any`, but in `case int, float64:` it has type `any`. Why?

**If you get stuck:** start from `describe` in section 3 of the notes, Type switches, and add one case at a
time, each with a test. Decoding into `any` turns every JSON number into a `float64`, so a `case int:` never
matches decoded input. For arrays and objects, call `describe` on each element; sorted keys are
`slices.Sorted(maps.Keys(m))`, from unit 2's section 1.

### lab4-payments: Methods and Interfaces (GO7 Lab 4)

Folder: `04-methods-interfaces/lab4-payments/` (`pay.go`, `main.go`, `pay_test.go`)

A checkout that takes three kinds of payment through one interface, plus an *optional* interface for
refunds.

```go
type Money int64 // cents; String() gives "120.00", "-3.05"

type Receipt struct {
	ID     int
	Amount Money
	Method Method
}

type Method interface {
	Name() string
	Charge(amount Money) (Receipt, error)
}

type Refunder interface { // optional: only some methods can refund
	Refund(r Receipt) error
}
```

| Type | Name() | Charge fails when | Refund |
|------|--------|-------------------|--------|
| `Card{Last4 string; Limit Money}` + unexported `spent` | `card ****4242` | spent + amount > Limit → `ErrDeclined` | yes: reduces `spent` |
| `Wallet{Phone string; Balance Money}` | `wallet +263771234567` | amount > Balance → `ErrInsufficientFunds` | yes: adds back |
| `Voucher{Code string; Value Money}` + unexported `used` | `voucher GIFT50` | already used → `ErrVoucherUsed`; amount > Value → `ErrDeclined` | no |

- Each type embeds a `History` struct holding `[]string`. Its methods `record(format string, args ...any)` and `Entries() []string` (which returns a copy) are written once and promoted.
- `Checkout` assigns receipt IDs 1, 2, 3, … and keeps the receipts. `Pay(m Method, a Money)` rejects `a <= 0` with `ErrInvalidAmount` and wraps every error as `"<name>: <cause>"`. `Refund(id int)` finds the receipt and asserts `Refunder`: no receipt → `ErrUnknownReceipt`, not a `Refunder` → `ErrRefundUnsupported`.
- `details(m Method) string` uses a type switch: a card's limit left, a wallet's balance, a voucher's `used`/`unused`.

`main` sets up `Card{Last4: "4242", Limit: 200_00}`, `Wallet{Phone: "+263771234567", Balance: 50_00}` and
`Voucher{Code: "GIFT50", Value: 50_00}`. It then pays card 120.00, wallet 35.50, voucher 50.00, voucher
10.00, card 200.00 and wallet 0.00, refunds receipts 2, 3 and 9, prints `details` for each method, and
prints the wallet's history:

```
$ go run ./04-methods-interfaces/lab4-payments
paid 120.00 with card ****4242 (receipt 1)
paid 35.50 with wallet +263771234567 (receipt 2)
paid 50.00 with voucher GIFT50 (receipt 3)
error: voucher GIFT50: voucher already used
error: card ****4242: charge 200.00: declined
error: wallet +263771234567: amount 0.00: invalid amount
refunded receipt 2
error: voucher GIFT50: refunds not supported
error: receipt 9: unknown receipt
card ****4242          limit left 80.00
wallet +263771234567   balance 50.00
voucher GIFT50         used
[charged 35.50 refunded 35.50]
```

**Done when:**
- [ ] The output matches the sample exactly.
- [ ] Compile-time checks: `*Card` and `*Wallet` implement `Method` and `Refunder`; `*Voucher` implements only `Method`.
- [ ] Receivers are chosen on purpose: every method that changes state is a pointer method, and so is every other method of those types. `Money` keeps value receivers.
- [ ] `Refund` uses a comma-ok assertion to `Refunder`, never a type switch on concrete types.
- [ ] Tests: each `Charge` failure is found with `errors.Is` through `Checkout`'s wrapping; a failed charge changes no balance; `Money.String` for 0, 5, 1234 and -305.
- [ ] `gofmt`, `go vet` and `staticcheck` are clean.

**Explain:** `Refund` asks `m.(Refunder)` at run time instead of putting `Refund` in `Method`. What does
that buy you, and which standard-library interfaces work the same way?

**If you get stuck:** build it in layers, with tests at each: `Money.String` first (try a negative amount
early, because `%` and `/` keep the sign), then one payment type, then `Checkout.Pay`, then `Refund`. A
failed charge must change nothing, so check every condition before you touch a balance. The refund check is
an assertion to an interface type (section 3 of the notes, Type assertions), and `History` is promoted
through embedding (section 2).

### ex5-shapes: Shapes

Folder: `04-methods-interfaces/ex5-shapes/`

Work with geometric shapes through an interface. Put four shapes in a `[]Shape`, scale the polygon after
adding it, sort the slice by area (smallest first), and print one line per shape with its area, perimeter
and one detail that only the concrete type knows. End with the number of shapes and the total area. A run
might look like this:

```
<coin> circle r=0.5    area        0.79   perimeter       3.14   diameter 1
<door> rect 1x2        area        2.00   perimeter       6.00   aspect ratio 0.50
<tile> rect 1.5x1.5    area        2.25   perimeter       6.00   a square
<sail> polygon         area       24.00   perimeter      24.00   3 vertices
4 shapes, total area 29.04
```

**Done when:**
- [ ] `Shape` has `Area()` and `Perimeter()`; `Rect`, `Circle` and `Polygon` implement it (polygon area by the shoelace formula).
- [ ] Every shape embeds `Named` (a `Name` field and a `Label()` method), and none repeats them; literals use Go 1.27 promoted keys.
- [ ] Every shape implements `fmt.Stringer` (`<door> rect 1x2`).
- [ ] `Polygon.Scale` changes the polygon in place, scaling after adding it to the slice still shows, and comments say why each type has the receivers it has.
- [ ] A type switch reports one detail per kind (aspect ratio or "a square", diameter, vertex count); the shapes are sorted by area with `slices.SortFunc`; the last line gives the count and total area.
- [ ] Compile-time interface checks for every type.

**Explain:** Why does only `*Polygon`, and not `Polygon`, implement `Shape`, while both `Rect` and `*Rect` do?

**If you get stuck:** the receivers you choose decide which shapes go into the `[]Shape` as values and which
as pointers; the compile-time checks will tell you at once if you mix them up (section 1 of the notes,
Method sets). Test the shoelace area on a shape you can check by hand, such as a 3-4-5 right triangle with
area 6, before you build the rest. Sorting by area is `slices.SortFunc` with `cmp.Compare`.

### hw2-reminders: Designing with Interfaces (GO7 HW 2)

Folder: `04-methods-interfaces/hw2-reminders/`

```
hw2-reminders/
├── reminder.go        Reminder, Service and the interfaces it needs
├── filestore.go       FileStore: the real Store, a JSON file
├── main.go            wiring: real clock, FileStore, a Sender that prints
├── reminder_test.go   fakes: an in-memory store, a fixed clock, a spy sender
└── DESIGN.md
```

```go
type Reminder struct {
	ID       int
	To, Text string
	Due      time.Time
	Sent     bool
}

// Declared in the service's file, because the service is the consumer:
type Store interface {
	Due(now time.Time) ([]Reminder, error) // unsent, Due <= now, ordered by Due
	MarkSent(id int) error
}
type Sender interface{ Send(to, text string) error }
type Clock interface{ Now() time.Time }

func NewService(st Store, snd Sender, c Clock) *Service
func (s *Service) SendDue() (sent int, err error)
```

`SendDue` asks the store for due reminders, sends each one, and marks it sent only after a successful
send. If a send fails, it records the error (wrapped with the reminder's ID), goes on with the rest, and
returns all errors joined. If `Due` fails, it returns at once with the error wrapped.

```
$ go run ./04-methods-interfaces/hw2-reminders -file 04-methods-interfaces/hw2-reminders/reminders.json
→ ada@example.com: Renew the domain
→ rob@example.com: Submit the timesheet
sent 2 of 2 due reminders
$ go run ./04-methods-interfaces/hw2-reminders -file 04-methods-interfaces/hw2-reminders/reminders.json
sent 0 of 0 due reminders
```

(Write `reminders.json` with two past due dates and one in 2099.)

**Done when:**
- [ ] `Service` never calls `time.Now`, opens files or prints: everything comes in through the three interfaces.
- [ ] Each interface has one or two methods and is declared next to `Service`, not next to `FileStore`.
- [ ] A `ClockFunc` (or similar) adapter lets a plain function be a `Clock`.
- [ ] Tests with hand-written fakes, no mocking library: nothing due; two due and one not; a send failure for one reminder (the others are still sent and marked, the error names the failed ID, `sent` counts only successes); a `Due` error comes back wrapped and found by `errors.Is`.
- [ ] `FileStore` has its own test using `t.TempDir()`.
- [ ] `DESIGN.md` has five lines, one per SOLID letter, each naming a type or function in *your* code that shows it (or saying honestly where you broke it).

**Explain:** Where did you declare `Store`, and why there rather than in `filestore.go`? What would break
if `Service` took a `*FileStore` instead?

**If you get stuck:** the `Greeter` example in section 4 of the notes is this homework at small size: a
`ClockFunc` adapter, dependencies passed to the constructor, and a test that injects fakes. Write the fakes
and the `Service` tests before `FileStore`, which is a separate and smaller job. In `SendDue`, the two
usual bugs are marking a reminder sent before the send has succeeded and stopping at the first failure.
