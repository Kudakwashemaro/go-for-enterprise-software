# Unit 18 · Special Topics and Capstone

> After this unit you can build a small interpreter (lexer, Pratt parser, evaluator), know when and
> how to step outside Go's safety (unsafe, cgo) and outside the OS (WebAssembly), read what the runtime
> tells you, and design a microservice system that ties units 11–16 together.

| | |
|-|-|
| **GO7 topics** | Interpreters in Go: lexing · Interpreters in Go: parsing and evaluation · unsafe, cgo, WebAssembly and the runtime · Capstone: designing a microservice system · Final review and parting thoughts |
| **Spec** | Package unsafe; Size and alignment guarantees |
| **Practice** | [README.md](README.md): 3 drills, Lab 13, the Capstone, the Final |

## Before you start

This is the last unit, and it draws on nearly everything before it. The interpreter uses closures and
recursion from [unit 3's section on closures](../03-functions/NOTES.md#2-closures-and-higher-order-functions)
and unit 5's errors as values. `unsafe` picks up where [unit 10's section on mechanical sympathy](../10-performance/NOTES.md#1-mechanical-sympathy)
used `unsafe.Sizeof` to lay out structs. The capstone is units 12 to 16 put together: Project 4's
invoicing API, gRPC, [events through NATS](../15-event-driven/NOTES.md#1-event-driven-architecture-and-nats-jetstream)
and [Kubernetes](../16-cloud-native/NOTES.md#2-kubernetes-for-go-services).

You started this course with `go run .` on a single file. You now write services that keep working
while their dependencies fail, and tests that prove it. This unit adds a few new tools, but mostly it
checks whether the pieces you already have fit together.

The hardest part is the capstone, and what makes it hard is scope rather than any one technique. You've
built every piece of it before: a gRPC server, an outbox, an idempotent consumer, a manifest. What's new
is keeping three services, a gateway and a message broker consistent while you change them. It's worth
it because that is the shape of most Go work in industry, and a system that survives its own failure
drills is something you can show to other people.

A good way through:

1. Watch the ★ videos.
2. Read sections 1 to 3 with a playground open; each is a short topic of its own. If the Pratt loop in
   section 2 doesn't click, the Pratt article in the reading list is the best second explanation.
3. Read section 4 slowly, and more than once. The capstone's first stage is a design document, and
   this section is what it's built from.
4. Answer Check yourself, then start the [practice](README.md). Leave the Final for last.

## Watch

| | Video | Who | Length |
|-|-------|-----|--------|
| ★ | [Lexical Scanning in Go](https://www.youtube.com/watch?v=HxaD_trXwRE) | Rob Pike | 51:18 |
| ★ | [cgo: Safely Taming the Beast](https://www.youtube.com/watch?v=lhMhApWQp2E) | Filippo Valsorda | 48:21 |
| ★ | [Get Going with WebAssembly](https://www.youtube.com/watch?v=Dxs4LGjmEL4) | Johan Brandhorst | 43:49 |
| ★ | [How to Structure Your Microservices](https://www.youtube.com/watch?v=KCyMtx5ev80) | Kat Zień | 28:12 |
| ★ | [Go Class 43: Parting Thoughts](https://www.youtube.com/watch?v=i7wbTq-beQo) | Matt Holiday | 9:51 |
| | [Everything You Need To Know About unsafe.Pointer](https://www.youtube.com/watch?v=3HgqRW09w4s) | Anthony GG | 12:00 |
| | [Rethinking Domain-Driven Design in Go](https://www.youtube.com/watch?v=FBOzPJkedcw) | Robert Laszczak | 28:41 |

## Read

- [Lexical Scanning in Go (slides)](https://go.dev/talks/2011/lex.slide) and today's [text/template lexer](https://go.dev/src/text/template/parse/lex.go): the same state functions, without the goroutine.
- [Pratt Parsers: Expression Parsing Made Easy](https://journal.stuffwithstuff.com/2011/03/19/pratt-parsers-expression-parsing-made-easy/) (Bob Nystrom).
- [Writing An Interpreter In Go](https://interpreterbook.com/) (Thorsten Ball's book, paid) or [Crafting Interpreters](https://craftinginterpreters.com/) (free online): either one takes Lab 13 much further.
- [go/ast](https://pkg.go.dev/go/ast): Go's own syntax tree, in the standard library.
- The spec's [Package unsafe](https://go.dev/ref/spec#Package_unsafe) and [pkg unsafe](https://pkg.go.dev/unsafe).
- [cgo docs](https://pkg.go.dev/cmd/cgo), [C? Go? Cgo!](https://go.dev/blog/cgo), the [cgo wiki](https://go.dev/wiki/cgo).
- [Go wiki: WebAssembly](https://go.dev/wiki/WebAssembly), [WASI support in Go](https://go.dev/blog/wasi), [Extensible Wasm applications with Go](https://go.dev/blog/wasmexport), [wazero](https://wazero.io/).
- [A Guide to the Go Garbage Collector](https://go.dev/doc/gc-guide), [runtime/metrics](https://pkg.go.dev/runtime/metrics), [Diagnostics](https://go.dev/doc/diagnostics).
- [DDD Lite in Go](https://threedots.tech/post/ddd-lite-in-go-introduction/), [Clean architecture in Go](https://threedots.tech/post/introducing-clean-architecture/), [Microservices pattern](https://microservices.io/patterns/microservices.html), [Database per service](https://microservices.io/patterns/data/database-per-service.html), [Addressing cascading failures](https://sre.google/sre-book/addressing-cascading-failures/).
- For the final review: [Effective Go](https://go.dev/doc/effective_go), [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments), [Google's Go style guide](https://google.github.io/styleguide/go/), [100 Go Mistakes](https://100go.co/).

## 1. Interpreters in Go: lexing

A small interpreter is one of the best exercises in program design. It splits cleanly into stages,
each one testable on its own, and the same techniques turn up in config parsers, query languages and
linters. The lexer is the first stage.

An interpreter is a pipeline. Each stage has one job and a type you can test:

```
source text ──lexer──▶ tokens ──parser──▶ AST ──evaluator──▶ value
"let x = 2+3"          LET x = 2 + 3      Let{x, Binary{+,2,3}}   5
```

The **lexer** (scanner) turns characters into tokens: numbers, names, keywords and operators, each with
its position for error messages. It skips whitespace and knows nothing about grammar. Our language,
Calc, has integers, `+ - * /`, parentheses, names and `let`:

```go
// fragment: token kinds are EOF, INT, IDENT, LET, OP, ILLEGAL (an iota block)
func (l *lexer) next() token {
	for l.pos < len(l.src) && unicode.IsSpace(l.src[l.pos]) {
		l.pos++
	}
	if l.pos >= len(l.src) {
		return token{EOF, "", l.pos}
	}
	start, r := l.pos, l.src[l.pos]
	switch {
	case unicode.IsDigit(r):
		for l.pos < len(l.src) && unicode.IsDigit(l.src[l.pos]) {
			l.pos++
		}
		return token{INT, string(l.src[start:l.pos]), start}
	case unicode.IsLetter(r): // the same loop over letters and digits, then
		// "let" becomes a LET token and anything else an IDENT
	case strings.ContainsRune("+-*/=();", r):
		l.pos++
		return token{OP, string(r), start}
	}
	l.pos++
	return token{ILLEGAL, string(r), start}
}
```

Lexing `let x = 2 + 3;` printed `3:"let" 2:"x" 4:"=" 1:"2" 4:"+" 1:"3" 4:";"` (kinds 1 INT, 2 IDENT,
3 LET, 4 OP). The lexer works on `[]rune`, so names may be any Unicode letter, as in Go itself.

**Pike's state functions.** For languages with modes, such as templates with text outside `{{ }}` and code
inside, Rob Pike's talk models the lexer as a state machine whose states are *functions that return the
next state*: `type stateFn func(*lexer) stateFn`, run by `for state := lexText; state != nil; { state = state(l) }`.
The talk's version sent tokens on a channel from a goroutine. Today's `text/template` lexer keeps the
state functions but drops the goroutine: `emit` stores the token and the parser pulls the next one.
That is a good example of "don't use concurrency for what is really just control flow".

## 2. Interpreters in Go: parsing and evaluation

Parsing is where most first interpreters get stuck, because precedence and associativity seem to need
a separate function for every level. Pratt parsing replaces those with one loop and a table of binding
powers. Once the tree is right, the evaluator is little more than one type switch.

The **parser** turns tokens into an **abstract syntax tree**. Each node type is a Go struct, and
an interface with an unexported marker method closes the set:

```go
// fragment
type Node interface{ node() }

type (
	Num   struct{ Value int }
	Ident struct{ Name string }
	Unary struct {
		Op string
		X  Node
	}
	Binary struct {
		Op   string
		L, R Node
	}
	Let struct {
		Name  string
		Value Node
	}
)
```

**Pratt parsing** handles precedence and associativity with one small loop instead of one grammar
function per precedence level. Each binary operator has a binding power. `expr(minPrec)` parses a
prefix (a number, a name, `-x` or `( … )`), then keeps absorbing operators that bind *tighter* than
`minPrec`:

```go
// fragment
var precedence = map[string]int{"+": 1, "-": 1, "*": 2, "/": 2}

func (p *parser) expr(minPrec int) (Node, error) {
	left, err := p.prefix()
	if err != nil {
		return nil, err
	}
	for p.tok.kind == OP && precedence[p.tok.text] > minPrec {
		op := p.advance().text
		right, err := p.expr(precedence[op]) // same precedence stops: left-associative
		if err != nil {
			return nil, err
		}
		left = Binary{op, left, right}
	}
	return left, nil
}

// prefix: INT → Num, IDENT → Ident, "-" → Unary{"-", expr(3)}, "(" → expr(0) then expect ")"
```

`1 - 2 - 3 * 4` parses as `Binary{"-", Binary{"-", 1, 2}, Binary{"*", 3, 4}}`: subtraction groups to the
left, and `*` binds tighter. Make an operator right-associative (like `^` for powers) by recursing with
`precedence[op]-1`.

A common trap: every path through `prefix` must consume at least one token. If one doesn't, `expr` and
`prefix` call each other forever without moving, and the program dies with
`fatal error: stack overflow`. When that happens, look at the token the parser was on, not at the
recursion.

The **evaluator** walks the tree. A type switch over the node types is the whole thing, and the
environment is a map from names to values:

```go
// fragment
func eval(n Node, e env) (int, error) {
	switch n := n.(type) {
	case Num:
		return n.Value, nil
	case Ident:
		v, ok := e[n.Name]
		if !ok {
			return 0, fmt.Errorf("undefined: %s", n.Name)
		}
		return v, nil
	case Let:
		v, err := eval(n.Value, e)
		e[n.Name] = v
		return v, err
	case Binary: // eval L and R, then switch on n.Op; "/" checks for zero
	case Unary: // eval X, negate
	}
	return 0, fmt.Errorf("cannot evaluate %T", n)
}
```

The whole program (about 230 lines) printed:

```
1 + 2 * 3                        => 7
(1 + 2) * 3                      => 9
8 - 3 - 2                        => 3
-2 * -3                          => 6
let x = 2 + 3; x * (x - 1)       => 20
error: division by zero
error: undefined: z
parse error: 3: unexpected ""
parse error: 6: expected ")", got ""
```

Errors are values at every stage, with positions, as unit 5 taught. Functions and closures (Lab 13)
add two node types, `FuncLit` and `Call`, and one idea: an environment that points to its *outer*
environment. A closure is a function value plus the environment it was created in, which is what Go's
own closures are (unit 3).

Go ships its own front end in the standard library: `go/scanner`, `go/parser`, `go/ast`, `go/types`.
Linters, gopls and code generators are built on them:

```go
// fragment
expr, err := parser.ParseExpr("price * (1 + rate) - discount(price)")
if err != nil {
	panic(err)
}
ast.Inspect(expr, func(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.BinaryExpr:
		fmt.Println("binary", n.Op)
	case *ast.CallExpr:
		fmt.Println("call", n.Fun)
	case *ast.Ident:
		fmt.Println("ident", n.Name)
	}
	return true
})
```

The walk printed `binary -`, `binary *`, `ident price`, `binary +`, `ident rate`, `call discount`, `ident discount`, `ident price`: a pre-order walk of the tree.

## 3. unsafe, cgo, WebAssembly and the runtime

These are the places where Go hands you controls it normally keeps: memory layout, calls into C, a
different target platform, and the runtime's own settings. You won't need them often. When you do,
it's usually because a profile, a library or a deployment target forced your hand, and you need to
know what you're giving up.

**unsafe** is a package built into the compiler that steps outside the type system. The
spec warns that a package using it "must be vetted manually for type safety and may not be portable".

- Three functions are harmless and tell you about memory layout: `unsafe.Sizeof`, `unsafe.Alignof` and
  `unsafe.Offsetof`. They are compile-time constants for fixed-size types. Unit 10 used them to shrink
  structs by reordering fields.
- `unsafe.Pointer` converts between any pointer types and to and from `uintptr`.
- Since Go 1.20, `unsafe.String`, `unsafe.StringData`, `unsafe.Slice`, `unsafe.SliceData` and
  `unsafe.Add` cover the legitimate uses without the arithmetic:

```go
// fragment
b := []byte("hello")
s := unsafe.String(unsafe.SliceData(b), len(b)) // no copy: s shares b's memory
b[0] = 'j'                                       // ...so mutating b changes the "immutable" string
fmt.Println(s)                                   // jello

nums := [4]int32{10, 20, 30, 40}
third := (*int32)(unsafe.Add(unsafe.Pointer(&nums[0]), 2*unsafe.Sizeof(nums[0])))
fmt.Println(*third, unsafe.Sizeof(nums), unsafe.Alignof(nums[0])) // 30 16 4
fmt.Println(unsafe.Slice(&nums[1], 2))                            // [20 30]
```

The rule that matters: a `uintptr` is just a number, so the garbage collector doesn't treat it as a
reference. Convert to `uintptr` and back *within one expression*. Storing the address in a variable
first is a bug that `go vet` catches: `possible misuse of unsafe.Pointer`. Reach for unsafe only
after a profile (unit 10) says the copy matters, and wrap it in one small, tested function.

**cgo** lets Go call C (and C call Go) through the special `import "C"`. The comment just above it
is C code:

```go
// fragment: needs a C compiler and CGO_ENABLED=1
/*
#include <stdlib.h>
#include <string.h>
static int count_vowels(const char *s) {
	int n = 0;
	for (; *s; s++) if (strchr("aeiouAEIOU", *s)) n++;
	return n;
}
*/
import "C"

cs := C.CString("Mhoro, Gopher")  // malloc'd copy in C memory
defer C.free(unsafe.Pointer(cs)) // Go's GC never frees C memory
fmt.Println("vowels:", C.count_vowels(cs)) // vowels: 4
```

"Cgo is not Go" (a Go proverb). It costs you:

- builds: you need a C toolchain, cross-compiling gets hard, and the binary becomes dynamically linked
  (`file` says `dynamically linked, interpreter /lib64/ld-linux-x86-64.so.2`);
- with `CGO_ENABLED=0`, the files using `import "C"` are excluded from the build. If neither
  `CGO_ENABLED` nor `CC` is set and no C compiler is on the `PATH`, Go turns cgo off by itself, so a
  slim build image can drop those files without you asking;
- the C side has no memory safety, and C memory is your job: the `C.free` above;
- calls: Go 1.26 cut the per-call overhead by about 30%, but a call is still far dearer than a Go
  call. Batch work per call.

Pointers to Go memory passed to C must not contain Go pointers, and C may not keep them after the call
returns (the cgo pointer rules). Use cgo for a library you can't replace (SQLite, a vendor SDK). For
your own containers, `CGO_ENABLED=0` and distroless (unit 16).

**WebAssembly.** Go compiles to Wasm in two flavours:

| | `GOOS=js GOARCH=wasm` | `GOOS=wasip1 GOARCH=wasm` |
|-|------------------------|---------------------------|
| runs in | browsers, Node (glue: `$(go env GOROOT)/lib/wasm/wasm_exec.js`) | any WASI runtime: wasmtime, wazero, wasmedge |
| talks to | JavaScript via `syscall/js` | the host via WASI system calls (files, clock, args) |
| use for | front-end logic in Go, sharing validation code with the server | plugins, sandboxed extensions, edge functions |

```go
//go:build js && wasm

// fragment: the body of main
js.Global().Set("shout", js.FuncOf(func(this js.Value, args []js.Value) any {
	return strings.ToUpper(args[0].String()) + "!"
}))
js.Global().Get("console").Call("log", js.Global().Call("shout", "hello from go").String())
```

`GOOS=js GOARCH=wasm go build -o shout.wasm`, then `node "$(go env GOROOT)/lib/wasm/wasm_exec_node.js" shout.wasm`,
printed `HELLO FROM GO!`. The `.wasm` file was 2.0 MB: the whole Go runtime comes along.

This example calls `shout` before `main` returns. A program that exports functions for a page to call
later has to keep `main` running, because the exports stop working when it returns: the next call from
JavaScript fails with `Error: Go program has already exited`. Also take `wasm_exec.js` from the same
Go installation that built the `.wasm` file: the glue and the module are a matched pair.

The same kind of plain Go program built for `wasip1` ran under wazero
(`go run github.com/tetratelabs/wazero/cmd/wazero@latest run hello.wasm a b`) and printed:

```
hello from wasip1/wasm
args: [a b]
read /etc/passwd: open /etc/passwd: Bad file number
```

The sandbox is the point: the module sees no filesystem until the host mounts one. Since Go 1.24,
`//go:wasmexport` exports Go functions to the host, so Go code can be a plugin inside another program.

**The runtime.** Every Go binary carries a scheduler, a garbage collector and a memory allocator.
You'll rarely need to tune them, but when a pod is killed for memory or a service behaves differently
in a container than on your machine, these are the first places to look.

- **Scheduler (G-M-P):** goroutines (G) run on OS threads (M), and each thread needs a processor (P)
  to run Go code. There are `GOMAXPROCS` Ps, each with its own run queue, and idle Ps steal work. A
  goroutine blocked in a syscall gives up its P. Network I/O parks the goroutine on the netpoller
  (epoll), so 10,000 idle connections need almost no threads (units 7–8).
- **GOMAXPROCS** defaults to the CPU count, or since Go 1.25 the container's CPU limit. Under
  `docker run --cpus=X` on a 4-CPU machine, a program printed `GOMAXPROCS: 2` for 0.5 and for 1.5
  (rounded up, minimum 2), and `3` for 3.
- **GC:** a concurrent mark-and-sweep collector. Go 1.26 made the "Green Tea" collector the default:
  it scans memory page by page, with 10–40% less GC overhead in GC-heavy programs. You tune it with
  two knobs:
  - `GOGC` (default 100): start a cycle when the heap has grown 100% since the last one.
  - `GOMEMLIMIT`: a soft cap. The GC works harder as the heap nears it.
- **Observing it:** `GODEBUG=gctrace=1` prints one line per collection.
  `runtime/metrics` exposes everything programmatically. Go 1.27's `goroutineleak` profile finds
  goroutines blocked forever.

```go
// fragment: after allocating 125 MB in 64 KB pieces, keeping ~6 MB live
samples := []metrics.Sample{
	{Name: "/sched/gomaxprocs:threads"},
	{Name: "/gc/cycles/total:gc-cycles"},
	{Name: "/gc/gogc:percent"},
	{Name: "/memory/classes/heap/objects:bytes"},
}
metrics.Read(samples)
for _, s := range samples {
	fmt.Printf("%-36s %d\n", s.Name, s.Value.Uint64())
}
```

```
/sched/gomaxprocs:threads            4
/gc/cycles/total:gc-cycles           15
/gc/gogc:percent                     100
/memory/classes/heap/objects:bytes   19668760
```

With `GOGC=off`, the same run did 0 collections. With `GOGC=off GOMEMLIMIT=32MiB`, it did 8: the
memory limit alone drove the GC. The exact counts vary from run to run. One `gctrace` line reads:

```
gc 2 @0.017s 3%: 0.077+0.93+0.027 ms clock, ..., 3->4->1 MB, 4 MB goal, 0 MB stacks, 0 MB globals, 4 P
```

Read it as: cycle 2, at 17 ms after start, 3% of CPU spent in GC so far; heap 3 MB at start, 4 MB at
end, 1 MB live; next goal 4 MB; 4 Ps.

## 4. Capstone: designing a microservice system

The capstone asks you to design before you build, and this section is the toolkit for that: where to
draw service boundaries, how to keep business rules out of the plumbing, how services talk, and how
the system behaves when parts of it fail. You've met most of the techniques in units 12 to 16. What's
new is choosing between them.

Microservices are a tool for scaling *teams and deployments*, not code. Each service can be built,
deployed and scaled by one team without coordinating with the others. You pay for that with
everything from unit 17: network failure, partial failure, and no shared transactions. Start from a
well-structured modular monolith, and split out a service when a boundary is clear and you need it
to deploy or scale on its own.

**Boundaries.**

- Split by business capability (a DDD *bounded context*: orders, payments, catalog), not by technical
  layer.
- **Each service owns its data.** No other service reads its tables: database per service.
- A *distributed monolith* is the failure mode: services that must deploy together, call each other
  synchronously in long chains, or share a database.

**Inside a service: ports and adapters** (Zień's hexagonal layout, Laszczak's DDD-lite). The domain
core defines the interfaces it needs, and infrastructure implements them:

```go
// fragment
type Orders interface { // a port, in the domain's own words
	Get(ctx context.Context, id string) (Order, error)
	Save(ctx context.Context, o Order) error
}

type Events interface {
	Publish(ctx context.Context, subject string, o Order) error
}

type Service struct { // the application core: no SQL, gRPC or NATS in sight
	orders Orders
	events Events
}

func (s *Service) Pay(ctx context.Context, id string) error {
	o, err := s.orders.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("pay %s: %w", id, err)
	}
	if o.Status != "pending" {
		return fmt.Errorf("pay %s: status is %q, want pending", id, o.Status)
	}
	o.Status = "paid"
	if err := s.orders.Save(ctx, o); err != nil {
		return fmt.Errorf("pay %s: %w", id, err)
	}
	return s.events.Publish(ctx, "orders.paid", o) // in production: via the outbox (unit 15)
}
```

With an in-memory `Orders` and a printing `Events`, paying `o-1` twice and then `o-9` printed
`event: orders.paid o-1 4999`, `<nil>`, then `pay o-1: status is "paid", want pending`, then
`pay o-9: order not found true` (the last value is `errors.Is(err, ErrNotFound)`). The Postgres
repository (unit 12), the gRPC handler (unit 14) and the NATS publisher (unit 15) are adapters. They
convert to and from the domain types and hold no business rules.

**Between services.**

| Need | Use | Units |
|------|-----|-------|
| an answer now (query, validation) | gRPC with deadlines, retries with backoff and jitter, idempotent methods | 14 |
| tell others a fact ("order paid") | events on NATS JetStream or Kafka, published through an outbox | 15 |
| a workflow across services | a saga: local transactions plus compensating actions | 15 |
| the public edge | REST/JSON via grpc-gateway or an HTTP gateway, authn with JWT, rate limits | 13–14 |

**Running it.** Every service gets the unit 13 and 16 kit: config from env, `slog` with a request ID,
OTel traces propagated over gRPC *and* in message headers, RED metrics, health and readiness probes,
graceful shutdown, a distroless image and a Kubernetes manifest.

**Failure.**

- Put a timeout on every call.
- Limit retries with a retry budget: retries can turn a slowdown into an overload.
- Shed load early (return 503 fast) rather than queueing without bound.
- Design for a dependency being down. Show cached or partial results where you can.

The SRE book's chapter on cascading failures is required reading before you deploy one.

**Repository layout** for a small system: one Go module (or a `go.work` workspace of several):

```
cmd/orders/  cmd/payments/  cmd/gateway/       one main per service
internal/orders/{domain,app,adapters}/         a service's code; internal/ keeps it private
internal/platform/{config,obs,grpcx,outbox}/   shared plumbing, not shared domain types
proto/  deploy/{compose,k8s}/  docs/design.md
```

**The design document** comes before the code (the Capstone asks for one). It covers:

- context and goals;
- the services and what each owns;
- the APIs (proto files);
- the events (subjects and payloads);
- the data model per service;
- what happens when each dependency fails;
- SLOs, such as "99% of `CreateOrder` under 300 ms";
- what you deliberately left out.

## 5. Final review and parting thoughts

The Final covers the whole course, and this table is the map for revising it. If a row doesn't ring a
bell, start with that unit's Key points and Check yourself before you reread its sections.

The course in one line per unit, the idea to keep:

| Unit | Keep this |
|------|-----------|
| 0–1 | `go run .`, vet, gofmt, test from day one. Types are strict; constants are exact. |
| 2 | Slices are views on arrays; maps are references; zero values are useful. |
| 3 | Functions are values; `defer` for cleanup; closures capture variables, not values. |
| 4 | Small interfaces, defined where they're used; embed for composition, not inheritance. |
| 5 | Errors are values: wrap with `%w`, check with `errors.Is` and `errors.AsType`. Packages are the unit of design. |
| 6 | Table-driven tests, fakes over mocks, fuzz the parsers, `synctest` for time. |
| 7–8 | Share memory by communicating; every goroutine needs an exit; `ctx` everywhere; `-race` always. |
| 9 | Generics for containers and algorithms, interfaces for behaviour; iterators with `range` over func. |
| 10 | Measure first: benchmarks, pprof, escape analysis, then change. |
| 11–13 | `net/http` plus ServeMux patterns go far; validate input, return problem details, time out everything. |
| 12, 14–15 | The database is the source of truth; contracts in proto; events through an outbox; consumers idempotent. |
| 16 | Small images, honest probes, metrics and traces, CI that blocks bad merges. |
| 17 | Assume messages are lost and machines die; majorities, logs and idempotence make it safe. |
| 18 | Know where the runtime and the sandbox boundaries are. |

**Parting thoughts** (Matt Holiday's last lecture, and the Go proverbs). Clear is better than clever.
A little copying is better than a little dependency. Read the standard library's source: it is the
best Go you'll find, and `go doc -src` is one command away. Keep a Go release-notes habit: a new
version ships every February and August, and each one changes what "idiomatic" means a little (this
course used 1.22's loop variables, 1.23's iterators, 1.24's `b.Loop`, 1.25's `testing/synctest` and
container-aware `GOMAXPROCS`, 1.26's Green Tea GC and 1.27's generic methods).

## Key points

- An interpreter is lexer → parser → evaluator, each a testable stage with positioned errors.
- Pratt parsing: parse a prefix, then loop while the next operator binds tighter than `minPrec`.
- Tree-walking evaluation is a type switch plus an environment. Closures need environments that
  point outward.
- `unsafe`: use the Go 1.20 helpers, never keep a `uintptr` across statements, and let `go vet` check you.
- cgo trades portability, static binaries and safety for access to C. Free C memory yourself.
- Wasm: `js/wasm` for browsers, `wasip1` for sandboxed hosts. The Go runtime ships inside the module.
- Runtime knobs: `GOMAXPROCS` (container-aware), `GOGC`, `GOMEMLIMIT`. Observe with `gctrace` and
  `runtime/metrics`.
- Microservices: boundaries by capability, data owned per service, ports and adapters inside, gRPC
  for questions, events for facts, an outbox for reliability, timeouts everywhere.

## If you get stuck

| What you see | What it usually means | Where to look |
|--------------|-----------------------|---------------|
| `fatal error: stack overflow` from your parser | A path through `prefix` returned without consuming a token, so `expr` and `prefix` call each other forever. | Section 2, Pratt parsing |
| `build constraints exclude all Go files in …` when building the cgo example | cgo was off: `CGO_ENABLED=0`, or no C compiler on the `PATH`, so every file with `import "C"` was dropped. | Section 3, cgo |
| `cgo: C compiler "gcc" not found: exec: "gcc": executable file not found in $PATH` | `CGO_ENABLED=1` is set but the machine or build image has no C toolchain. | Section 3, cgo |
| `possible misuse of unsafe.Pointer` from `go vet` | A `uintptr` was kept in a variable and converted back later. The conversion must happen within one expression; `unsafe.Add` avoids the arithmetic. | Section 3, unsafe |
| `imports syscall/js: build constraints exclude all Go files in …` | `syscall/js` exists only for `GOOS=js GOARCH=wasm`. Set both, and keep files that import it behind `//go:build js && wasm`. | Section 3, WebAssembly |
| The page loads, but calling your Go function fails with `Error: Go program has already exited` | `main` returned, and the exported functions stopped working with it. | Section 3, WebAssembly |
| `open /etc/hostname: Bad file number` under wazero | The host mounted no directory, so the module can't see any files. | Section 3, WebAssembly |
| A capstone drill charges a customer or sends an email twice | The consumer isn't idempotent. With at-least-once delivery, a redelivered event after a crash is normal, not an error. | Section 4, Between services; unit 15, section 3 |

Still stuck? Reread the section the table points to, then the matching reading above: the cgo wiki,
the Go wiki's WebAssembly page and the Pratt article each cover more cases than these notes. In the VS
Code panel, `/hint` followed by the task name gives you one hint at a time, never the answer.

## Check yourself

1. Why does the Pratt loop recurse with `precedence[op]` for left-associative operators? What changes for a right-associative one?
2. Why is it a bug to write `addr := uintptr(unsafe.Pointer(&x)) + 8` and convert `addr` back on the next line?
3. Name three costs of turning on cgo in a service you ship as a container.
4. A `wasip1` module calls `os.ReadFile("/etc/passwd")` and gets `Bad file number`. Why, and how would the host grant access?
5. A pod with a 2 GiB memory limit keeps getting OOMKilled under load, while its live heap is about 1.1 GB. Which runtime setting helps, and why?
6. Payments needs to know when an order is created. Should Orders call Payments over gRPC, or publish an event? What decides it?

<details><summary>Answers</summary>

1. With the same precedence as the bound, the inner call stops before another operator of the same level, so `a - b - c` builds `(a - b) - c`. For right associativity, recurse with `precedence[op] - 1`, so the inner call also takes the next operator of the same level: `a ^ (b ^ c)`. (Section 2, Pratt parsing.)
2. Between the two statements, the GC doesn't know `addr` refers to `x`. The object could move (stacks are copied when they grow) or be freed. The conversion must happen in one expression; `go vet` flags it. (Section 3, unsafe.)
3. A C toolchain in the build image; a dynamically linked binary (no `scratch`/static distroless without extra work); harder cross-compiling; memory-unsafe C code inside your process; per-call overhead. Any three. (Section 3, cgo.)
4. WASI modules see only the directories the host pre-opens. Here none were, so the file descriptor lookup fails. Mount a directory with the runtime, for example wazero's `-mount /data:/data`. (Section 3, WebAssembly.)
5. `GOMEMLIMIT` set a little under the limit (say `1800MiB`). With only `GOGC=100`, the heap may grow to about twice the live set (2.2 GB) before the next cycle, which is past the limit. The memory limit makes the GC collect earlier, before the kernel kills the pod. (Section 3, The runtime.)
6. Creating an order is a fact that Payments reacts to, and Orders doesn't need Payments' answer to finish. Publish `orders.created` through an outbox. Use gRPC only when the caller needs an answer to continue. (Section 4, Between services.)

</details>
