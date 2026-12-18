# Unit 14 · gRPC

> After this unit you can describe an API in Protocol Buffers, generate Go code with buf, write a gRPC
> server and client (unary and streaming, with interceptors and deadlines), expose the same service as
> REST through gRPC-Gateway, and change the API without breaking the clients you already have.

| | |
|-|-|
| **GO7 topics** | Protocol Buffers and buf · gRPC services: unary, streaming, interceptors, deadlines · gRPC-Gateway, REST interop and API versioning |
| **Practice** | [README.md](README.md): 1 drill, Lab 10 (gRPC), HW 5 (A gRPC Service) |

## Before you start

You bring most of what you need from [unit 13](../13-production-apis/NOTES.md): config, slog, graceful
shutdown, and one place that maps domain errors to responses. A gRPC server keeps that shape and changes
only the transport. Deadlines ride on the contexts from [unit 7's section on context](../07-concurrency-1/NOTES.md#4-context),
and streaming code uses the goroutines and channels of units 7 and 8.

The hard part of this unit isn't gRPC's API. It's the moving parts around it: a `.proto` file, a buf
config, generated code and your Go program, which must all agree. When one of them is out of date, the
error shows up somewhere else, often as a compile error in code you didn't write. Once "edit the proto,
`buf generate`, build" is a habit, you get something JSON rarely gives you: a contract the compiler
checks on both sides, and a CI step that refuses changes that would break clients already running.

A good way through:

1. Watch the ★ videos. Johan Brandhorst's long talk covers buf, the generated code and the gateway in
   one sitting.
2. Read the notes with a scratch buf module open. `buf`, the `protoc-gen-*` plugins and `grpcurl` are
   installed in `~/go/bin`; check that `buf --version` prints a version before you start.
3. After every `.proto` edit, run `buf lint` and `buf generate` before you touch Go code. Most of the
   confusing errors in this unit come from skipping that step.
4. Answer Check yourself without looking, then start the [practice](README.md).

## Watch

| | Video | Who | Length |
|-|-------|-----|--------|
| ★ | [Introduction to Protocol Buffers using buf](https://www.youtube.com/watch?v=U69jAJYqdQs) | Mario Carrion | 14:23 |
| ★ | [A Protobuf and gRPC Crash Course with Buf](https://www.youtube.com/watch?v=IjJDZObWYj4) | Johan Brandhorst | 50:16 |
| ★ | [Writing REST Services for the gRPC-curious](https://www.youtube.com/watch?v=AaqZvsrULi4) | Johan Brandhorst | 19:42 |
| | [Building a gRPC Service in Go: Server Streaming RPC](https://www.youtube.com/watch?v=l_74x_qQZB8) | Mario Carrion | 14:28 |

## Read

- [Protocol Buffers: Go tutorial](https://protobuf.dev/getting-started/gotutorial/) and the [proto3 language guide](https://protobuf.dev/programming-guides/proto3/): the syntax and the Go API.
- [Proto best practices: dos and don'ts](https://protobuf.dev/best-practices/dos-donts/): the rules that keep old clients working.
- [buf CLI docs](https://buf.build/docs/cli/) and [breaking change detection](https://buf.build/docs/breaking/).
- [gRPC Go: Basics tutorial](https://grpc.io/docs/languages/go/basics/) (all four kinds of RPC) and the [quick start](https://grpc.io/docs/languages/go/quickstart/).
- gRPC guides: [Deadlines](https://grpc.io/docs/guides/deadlines/), [Status codes](https://grpc.io/docs/guides/status-codes/), [Interceptors](https://grpc.io/docs/guides/interceptors/), [Health checking](https://grpc.io/docs/guides/health-checking/).
- [gRPC-Gateway docs](https://grpc-ecosystem.github.io/grpc-gateway/): annotations, the runtime mux, error mapping.
- [AIP-185: API versioning](https://google.aip.dev/185): major versions in the package name.
- [grpcurl](https://github.com/fullstorydev/grpcurl): curl for gRPC (installed).
- [pkg: google.golang.org/grpc](https://pkg.go.dev/google.golang.org/grpc).

## 1. Protocol Buffers and buf

Every gRPC API starts as a `.proto` file, and the choices you make in it last as long as the API does.
This section covers the file, the buf tool that turns it into Go, and the rules that keep old clients
working when the file changes.

**Why gRPC.** JSON over HTTP/1.1 is readable, but nothing holds it together: field names drift, types
are guessed, and every client hand-writes its own structs. gRPC starts from a *contract*, a `.proto` file,
and generates the client and server code in every language. Messages are binary protobuf (smaller
and faster than JSON), over HTTP/2 (multiplexed, with streaming both ways). Use it between services
you control. Keep JSON/REST at the edge for browsers and third parties (section 3 gives you both from
one definition).

**A proto file** (trimmed; the full one is the Lab 10 starting point):

```proto
// fragment
syntax = "proto3";

package invoice.v1;                       // the major version lives in the package

import "google/protobuf/timestamp.proto"; // well-known types: Timestamp, Duration, FieldMask, Struct

option go_package = "practice/14-grpc/lab10-grpc/gen/invoice/v1;invoicev1";

service InvoiceService {
  rpc GetInvoice(GetInvoiceRequest) returns (GetInvoiceResponse);                  // unary
  rpc ListInvoices(ListInvoicesRequest) returns (stream ListInvoicesResponse);     // server streaming
  rpc ImportLines(stream ImportLinesRequest) returns (ImportLinesResponse);        // client streaming
}

message Invoice {
  string id = 1;
  string customer = 2;
  int64 total_cents = 3;
  google.protobuf.Timestamp issued_at = 4;
  reserved 5;          // was "notes": never reuse a removed number or name
  reserved "notes";
}
```

The rules that matter:

- **Field numbers are the wire format.** Names are for humans, and the bytes on the wire carry only
  the number and type. You may rename a field. You must never change its number or type, or reuse a
  deleted number, so mark deleted fields `reserved`.
- **Every field has a zero value** and proto3 doesn't send zeros. A client can't tell "0" from "not
  set" unless the field is declared `optional`, which makes it a pointer in Go, so `nil` means unset.
  A wrapper type or a `oneof` also works.
- **Enums** start with `X_UNSPECIFIED = 0`, so an unset field doesn't mean something real:
  `enum Status { STATUS_UNSPECIFIED = 0; STATUS_DRAFT = 1; STATUS_ISSUED = 2; }`.
- `repeated` is a list, `map<string, int64>` a map, and `oneof` "exactly one of these".
- One request and one response message per RPC (`GetInvoiceRequest`/`GetInvoiceResponse`), even
  when they wrap a single field. You can then add fields later without changing the RPC.

**buf** replaces raw `protoc` (which isn't installed here). It finds your protos, lints them, checks
for breaking changes and runs the code generators, so one tool and two config files replace a long
`protoc` command line. Two files sit at the module root, and you run buf from there (in the practice,
that's the task folder):

```yaml
# buf.yaml
version: v2
modules:
  - path: proto
deps:
  - buf.build/googleapis/googleapis   # for google/api/annotations.proto (section 3)
lint:
  use: [STANDARD]
breaking:
  use: [FILE]
```

```yaml
# buf.gen.yaml: "local" runs the protoc-gen-* binaries in ~/go/bin
version: v2
plugins:
  - local: protoc-gen-go
    out: gen
    opt: paths=source_relative
  - local: protoc-gen-go-grpc
    out: gen
    opt: paths=source_relative
```

```
$ buf dep update        # once, after adding deps: writes buf.lock
$ buf lint              # style rules: naming, packages, request/response types
$ buf generate          # writes gen/invoice/v1/invoice.pb.go and invoice_grpc.pb.go
$ buf breaking --against '.git#branch=main'   # in CI: compare with what's released
```

Lint catches the shortcut of returning a bare message:

```
proto/invoice/v1/invoice.proto:13:46:RPC response type "Invoice" should be named "GetInvoiceResponse" or "InvoiceServiceGetInvoiceResponse".
```

And `buf breaking` catches the changes that break clients already running:

```
proto/invoice/v1/invoice.proto:22:1:Previously present field "2" with name "customer" on message "Invoice" was deleted.
proto/invoice/v1/invoice.proto:25:3:Field "3" with name "total_cents" on message "Invoice" changed type from "int64" to "string".
```

**The generated Go.** Each message becomes a struct with exported fields (`Id`, `TotalCents`,
`IssuedAt *timestamppb.Timestamp`) and nil-safe getters. `GetX()` on a nil message returns the zero
value, so chains like `resp.GetInvoice().GetIssuedAt().AsTime()` never panic. The structs look plain,
but they carry hidden internal state, which is where the first two rules come from:

- Pass messages by pointer and never copy them by value: they hold internal state, and `go vet`'s copylocks check flags copies.
- Compare with `proto.Equal`, clone with `proto.Clone`, not `==` or assignment.
- JSON goes through `protojson`, not `encoding/json`: it knows `Timestamp` and `oneof`.
- Commit `gen/` (so `go build` needs no buf), or generate it in CI. Pick one, and never edit it by hand:
  the next `buf generate` overwrites your change without a word.

## 2. gRPC services: unary, streaming, interceptors, deadlines

This is where the contract becomes a running service. Most of the section is about what happens when
things go wrong (an error, a client that gives up, a call that takes too long), because that is where
gRPC differs most from the HTTP handlers of units 11 and 13.

**The server** implements the generated interface. Embedding `UnimplementedInvoiceServiceServer` *by
value* is required. Any RPC you haven't written yet then returns `Unimplemented`, and adding an RPC to
the proto doesn't break your build. Embed a pointer instead and the program still compiles, then panics
with a nil pointer dereference inside `RegisterInvoiceServiceServer` at start-up:

```go
// fragment: from a server verified on Go 1.27.1 (grpc v1.86)
type server struct {
	invoicev1.UnimplementedInvoiceServiceServer
	invoices []*invoicev1.Invoice
}

func (s *server) GetInvoice(ctx context.Context, req *invoicev1.GetInvoiceRequest) (*invoicev1.GetInvoiceResponse, error) {
	if req.GetId() == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}
	for _, inv := range s.invoices {
		if inv.GetId() == req.GetId() {
			return &invoicev1.GetInvoiceResponse{Invoice: inv}, nil
		}
	}
	return nil, status.Errorf(codes.NotFound, "invoice %q not found", req.GetId())
}
```

**Errors are status codes.** Return `status.Error(codes.X, msg)`. A plain `errors.New` reaches the
client as `Unknown`. Map domain errors once, in the transport layer (as in unit 13). When you choose a
code, ask what the caller should do next: fix the request, try again later, or report a bug. The codes
you'll use most:

| Code | Use for | HTTP (via the gateway) |
|------|---------|------------------------|
| `InvalidArgument` | the request itself is wrong (validation) | 400 |
| `NotFound` | the resource doesn't exist | 404 |
| `AlreadyExists` / `Aborted` | duplicate / concurrency conflict (version mismatch) | 409 |
| `FailedPrecondition` | the system isn't in a state that allows it (void a paid invoice) | 400 |
| `Unauthenticated` / `PermissionDenied` | 401 / 403 | 401 / 403 |
| `ResourceExhausted` | rate limit, quota | 429 |
| `DeadlineExceeded` / `Canceled` | ran out of time / the caller gave up | 504 / 499 |
| `Unavailable` | try again later (retryable) | 503 |
| `Internal` | a bug; never put internals in the message | 500 |

For field-level validation detail, attach `errdetails.BadRequest` with `status.New(...).WithDetails(...)`.

**Streaming.** A server-streaming handler calls `stream.Send` in a loop and returns `nil` to end the
stream. It must watch `stream.Context()`, because the client may give up:

```go
// fragment
func (s *server) ListInvoices(req *invoicev1.ListInvoicesRequest, stream grpc.ServerStreamingServer[invoicev1.ListInvoicesResponse]) error {
	for _, inv := range s.invoices {
		select { // pretend each row is slow to fetch
		case <-stream.Context().Done():
			return status.FromContextError(stream.Context().Err()).Err()
		case <-time.After(50 * time.Millisecond):
		}
		if err := stream.Send(&invoicev1.ListInvoicesResponse{Invoice: inv}); err != nil {
			return err
		}
	}
	return nil
}
```

A client-streaming handler loops on `stream.Recv()` until `io.EOF`, then calls `SendAndClose(resp)`. A
bidirectional stream (`rpc Chat(stream A) returns (stream B)`) does both, usually with a goroutine for
receiving. Use streams for large result sets, uploads and live feeds. Don't use them to paper over a
missing pagination design.

**Interceptors** are gRPC's middleware: a unary interceptor wraps one call, and a stream interceptor
wraps a whole stream. Chain them with `grpc.ChainUnaryInterceptor(logging, auth)`. Metadata (gRPC's
headers) carries the token:

```go
// fragment
func authUnary(token string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if strings.HasPrefix(info.FullMethod, "/grpc.health.v1.") {
			return handler(ctx, req) // health checks need no token
		}
		md, _ := metadata.FromIncomingContext(ctx)
		if v := md.Get("authorization"); len(v) == 0 || v[0] != "Bearer "+token {
			return nil, status.Error(codes.Unauthenticated, "missing or bad token")
		}
		return handler(ctx, req)
	}
}
```

An auth check in the unary chain only covers unary RPCs, so streams need a stream interceptor too.
That gap is a real bug in many services, and in the demo above.

**The client.** `grpc.NewClient` creates a lazy connection (it dials on first use), and one connection
is shared by all calls and goroutines. Because it is lazy, `NewClient` returns no error even when
nothing is listening; the first call fails instead, with `Unavailable`. Every call gets a context, and
the context carries both the metadata and the **deadline**:

```go
// fragment
conn, err := grpc.NewClient("127.0.0.1:50061", grpc.WithTransportCredentials(insecure.NewCredentials()))
client := invoicev1.NewInvoiceServiceClient(conn)
ctx := metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer dev-token")
short, cancel := context.WithTimeout(ctx, 120*time.Millisecond)
defer cancel()
all, _ := client.ListInvoices(short, &invoicev1.ListInvoicesRequest{})
```

Running the full client against the server:

```
no token: Unauthenticated - missing or bad token
get: INV-1 Acme 6897 2026-12-01
missing: NotFound - invoice "INV-404" not found
listed: INV-1
listed: INV-3
listed before deadline: INV-1
listed before deadline: INV-2
deadline: DeadlineExceeded
imported: 2 lines, 6497 cents
```

The server log for the same run, from the logging interceptors:

```
level=INFO msg=rpc method=/invoice.v1.InvoiceService/GetInvoice code=Unauthenticated took_ms=0
level=INFO msg=rpc method=/invoice.v1.InvoiceService/GetInvoice code=OK took_ms=0
level=INFO msg=rpc method=/invoice.v1.InvoiceService/GetInvoice code=NotFound took_ms=0
level=INFO msg=stream method=/invoice.v1.InvoiceService/ListInvoices code=OK took_ms=101
level=INFO msg=stream method=/invoice.v1.InvoiceService/ListInvoices code=Canceled took_ms=120
level=INFO msg=stream method=/invoice.v1.InvoiceService/ImportLines code=OK took_ms=0
```

**Deadlines propagate.** The client's deadline travels with the request (the `grpc-timeout` header). The
server's `ctx` gets the same deadline, and any outgoing call made with that `ctx` inherits what's
left. Always set one: a gRPC call with no deadline can wait forever. When the client's deadline
passes, the client sees `DeadlineExceeded`, and the server sees its context cancelled (logged as
`Canceled` above).

Make the timeout context per call, right before the call. A context made with `WithTimeout` at the top
of `main` and reused keeps counting down, so later calls fail with `DeadlineExceeded` for no reason you
can see in the code that makes them.

**Operating it.** Register the standard health service (`health.NewServer()`). Set it to
`NOT_SERVING` before `GracefulStop()`, so load balancers drain you first. Register `reflection` so
tools can discover your API. Without it, `grpcurl` can't list or call anything unless you hand it the
`.proto` files:

```
$ grpcurl -plaintext 127.0.0.1:50061 list
grpc.health.v1.Health
grpc.reflection.v1.ServerReflection
grpc.reflection.v1alpha.ServerReflection
invoice.v1.InvoiceService
$ grpcurl -plaintext -H 'authorization: Bearer dev-token' -d '{"id":"INV-2"}' 127.0.0.1:50061 invoice.v1.InvoiceService/GetInvoice
{
  "invoice": {
    "id": "INV-2",
    "customer": "Globex",
    "totalCents": "1035",
    "issuedAt": "2026-12-01T09:00:00Z"
  }
}
```

In production use TLS (`credentials.NewTLS`), not `insecure`. Inside a mesh the sidecar often does
mTLS for you. For tests, `google.golang.org/grpc/test/bufconn` gives an in-memory listener, so tests
need no ports. Point the test client at `passthrough:///bufnet` and dial through the listener with
`grpc.WithContextDialer`: `NewClient` resolves a bare name such as `bufnet` through DNS, and every call
then fails with `Unavailable`.

## 3. gRPC-Gateway, REST interop and API versioning

Browsers, partners and many existing tools speak REST and JSON, not gRPC. This section shows how to
serve both from one `.proto` file, and how to keep changing that file once real clients depend on it.

**gRPC-Gateway** generates a reverse proxy that turns REST/JSON into gRPC calls, so browsers and
partners get REST while your services speak gRPC. Annotate each RPC with its HTTP mapping:

```proto
// fragment
import "google/api/annotations.proto";

rpc GetInvoice(GetInvoiceRequest) returns (GetInvoiceResponse) {
  option (google.api.http) = {get: "/v1/invoices/{id}"};   // {id} fills GetInvoiceRequest.id
}
rpc CreateInvoice(CreateInvoiceRequest) returns (CreateInvoiceResponse) {
  option (google.api.http) = {post: "/v1/invoices" body: "*"};
}
```

`google/api/annotations.proto` comes from googleapis, which is why the `buf.yaml` in section 1 lists it
under `deps`. Run `buf dep update` once after adding it; until then, buf stops at that import line with
`imported file does not exist`.

Add `protoc-gen-grpc-gateway` (and `protoc-gen-openapiv2`, which writes an OpenAPI document for free)
to `buf.gen.yaml`. Then serve the proxy as an ordinary `http.Handler`:

```go
// fragment
gw := runtime.NewServeMux()
opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
if err := invoicev1.RegisterInvoiceServiceHandlerFromEndpoint(ctx, gw, "127.0.0.1:50061", opts); err != nil {
	return err
}
hsrv := &http.Server{Addr: "127.0.0.1:18091", Handler: gw, ReadHeaderTimeout: 5 * time.Second}
```

```
$ curl -s -H 'Authorization: Bearer dev-token' 127.0.0.1:18091/v1/invoices/INV-1
{"invoice":{"id":"INV-1","customer":"Acme","totalCents":"6897","issuedAt":"2026-12-01T09:00:00Z"}}
$ curl -si -H 'Authorization: Bearer dev-token' 127.0.0.1:18091/v1/invoices/INV-9
HTTP/1.1 404 Not Found
{"code":5,"message":"invoice \"INV-9\" not found","details":[]}
```

Things to notice:

- Status codes map automatically (`NotFound` → 404). The error body is gRPC's `Status`, not RFC 9457. Install a custom
  `runtime.WithErrorHandler` if your public API promises problem details (unit 13).
- `protojson` writes field names in lowerCamelCase (`totalCents`) and **int64 as a string** (`"6897"`),
  because JavaScript numbers lose precision above 2^53. Clients must accept both.
- The `Authorization` header is forwarded as gRPC metadata, so the same interceptors protect both doors.
- `RegisterInvoiceServiceHandlerServer` calls your implementation in-process, with no second hop, but it
  skips gRPC interceptors and doesn't support streaming. `FromEndpoint` goes through the real gRPC server.

**Versioning.** A proto API changes in two ways:

- *Additive changes are safe inside a version:* new fields (new numbers), new RPCs, new enum
  values (clients must handle unknown values), and new optional request fields with safe defaults.
- *Breaking changes need a new major version:* removing or renumbering a field, changing a type,
  renaming an RPC or a package, changing what a field means, making an optional field required. Put the
  version in the package (`invoice.v1` → `invoice.v2`), so the URL becomes `/invoice.v2.InvoiceService/…`
  (and `/v2/…` over REST). Serve both versions from one binary, both calling the same domain
  code, until v1 traffic reaches zero (AIP-185).

`buf breaking` in CI makes the first rule mechanical: a pull request that breaks `v1` fails before
review. Deprecate with `option deprecated = true;` on fields and RPCs, which generated code marks.

**Connect, briefly.** `connectrpc.com/connect` (generator `protoc-gen-connect-go`, installed) uses the
same protos and serves gRPC, gRPC-Web *and* a simple JSON-over-HTTP protocol from plain `net/http`
handlers. It's a good alternative when you want gRPC contracts without the gateway hop.

## Key points

- The `.proto` file is the contract. Field numbers are forever: rename freely, never renumber, retype or reuse, and `reserved` the dead ones.
- buf: `buf lint`, `buf generate` (local `protoc-gen-go` + `protoc-gen-go-grpc`), and `buf breaking` in CI.
- Generated messages: pointer-only, nil-safe getters, `proto.Equal`/`Clone`, `protojson` for JSON.
- Servers embed `Unimplemented…Server` by value. Errors are `status.Error(codes.X, …)`, mapped once.
- Four RPC kinds. Streaming handlers must watch `stream.Context()`. Clients end client streams with `CloseAndRecv`.
- Interceptors (unary *and* stream) for logging, auth, metrics, recovery. Metadata carries tokens.
- Every call has a deadline, and deadlines propagate through `ctx`. Health service, reflection and grpcurl for operations.
- gRPC-Gateway gives REST and OpenAPI from the same proto. Watch int64-as-string and the error body shape.
- Version by package (`v1`, `v2`), served side by side. Additive changes only within a version.

## If you get stuck

| What you see | What it usually means | Where to look |
|--------------|-----------------------|---------------|
| `undefined: invoicev1.CreateInvoiceRequest` (or any name you've newly added to the proto) | `gen/` is older than the `.proto`. Run `buf generate` in the task folder, then build again. | Section 1, buf |
| `plugin protoc-gen-go: exec: "protoc-gen-go": executable file not found in $PATH` | `~/go/bin` isn't on this terminal's `PATH`, so buf can't run the local plugins. | Section 1, buf |
| `imported file does not exist` on the `google/api/annotations.proto` line | googleapis is missing from `deps` in `buf.yaml`, or you haven't run `buf dep update` since adding it. | Section 3, gRPC-Gateway |
| A nil pointer panic at start-up inside `Register…Server`, with `testEmbeddedByValue` in the trace | The server embeds `*UnimplementedInvoiceServiceServer`, a pointer. Embed it by value. | Section 2, The server |
| `go vet`: `passes lock by value` or `copies lock value`, naming `protoimpl.MessageState` | A generated message was passed or copied by value. Use `*invoicev1.Invoice` everywhere. | Section 1, The generated Go |
| A call fails with `code = Unavailable` | `connect: connection refused`: nothing listens at that address, and `NewClient` only finds out on the first call. A `dns:` lookup error in a `bufconn` test: the target needs `passthrough:///`. | Section 2, The client and Operating it |
| `DeadlineExceeded` on calls that should be quick | The timeout context was made once and reused, so its clock was already running; or the handler blocks without watching its `ctx`. | Section 2, Deadlines propagate |
| `Failed to list services: server does not support the reflection API` from grpcurl | The server never called `reflection.Register`. | Section 2, Operating it |

Still stuck? Reread the section the table points to, then the matching guide in the reading list (the
gRPC guides on deadlines and status codes answer most run-time puzzles). In the VS Code panel, `/hint`
followed by the task name gives you one hint at a time, never the answer.

## Check yourself

1. You remove the `customer` field and later add `string region = 2;`. What happens to old clients that still send `customer`?
2. Why does every RPC get its own `XxxRequest`/`XxxResponse` message, even when it only wraps one field?
3. A handler returns `fmt.Errorf("db: %w", sql.ErrNoRows)`. What code does the client see, and what should the handler return instead?
4. The client sets a 2-second deadline. The server calls another service with the same `ctx` after 1.5 s. How long does that inner call get?
5. Why does the gateway's JSON show `"totalCents":"6897"` as a string?
6. Which of these is safe within `invoice.v1`: adding a field, renaming a field, changing `int32` to `int64`, adding an enum value?

<details><summary>Answers</summary>

1. The server decodes their field 2 bytes as `region`: silent data corruption. Reserve deleted numbers and names, and `buf breaking` would have failed the change. (Section 1, the rules that matter.)
2. So that fields can be added to the request or response later without changing the RPC's signature, which would be a breaking change. (Section 1, the rules that matter.)
3. `Unknown`, with the message text. Return `status.Error(codes.NotFound, "invoice not found")`, mapping the domain error in one place. (Section 2, Errors are status codes.)
4. At most about 0.5 s: the remaining deadline propagates through the context. (Section 2, Deadlines propagate.)
5. protojson encodes 64-bit integers as strings because JavaScript numbers can't represent every int64 exactly. (Section 3, Things to notice.)
6. Adding a field and renaming a field are wire-safe (renaming does break JSON and generated code, so treat it with care). Adding an enum value is safe if clients handle unknown values. `int32` → `int64` is wire-compatible for small values but is flagged by `buf breaking` (FILE) and changes generated code, so don't. (Section 3, Versioning.)

</details>
