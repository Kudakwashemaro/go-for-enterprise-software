# Unit 14 · gRPC: practice

> Notes: [NOTES.md](NOTES.md) · Setup: `buf`, `protoc-gen-go`, `protoc-gen-go-grpc`, `protoc-gen-grpc-gateway`,
> `protoc-gen-openapiv2` and `grpcurl` are installed in `~/go/bin` (protoc is not needed). Add modules from the
> workbook root: `go get google.golang.org/grpc google.golang.org/protobuf github.com/grpc-ecosystem/grpc-gateway/v2`

Each task folder is its own buf module (`buf.yaml`, `buf.gen.yaml`, `proto/`, `gen/`). Run `buf` from
inside the task folder and `go` from the workbook root. Commit the generated `gen/` code, so that
`go build ./...` works without buf. `go_package` paths start with `practice/14-grpc/<task>/gen/`.

Work through the page in order: d1 sets up the buf loop that the lab and the homework reuse. Before you
start, check the tools: `buf --version` should print a version, and `which protoc-gen-go protoc-gen-go-grpc grpcurl`
should find all three in `~/go/bin`. After every change to a `.proto` file, run `buf lint` and
`buf generate` in the task folder, then `go vet` and `go test` on the task from the workbook root. While
a server is running, `grpcurl -plaintext <addr> list` is the quickest way to see that it's up. A score
under 7 comes with a short "Fix next" list: fix those points, save, and the task is marked again.

## 1. Predict → `answers.md`

Each item is a behaviour you'll lean on while debugging a gRPC service, and a wrong guess here shows
you what to reread before it turns up as a puzzling bug in a handler. Write your prediction first, then
what actually happened.

- **P1.** `var inv *invoicev1.Invoice; fmt.Println(inv.GetId() == "", inv.GetTotalCents())`
- **P2.** `fmt.Println(status.Code(nil), status.Code(errors.New("boom")))`
- **P3.** `status.FromContextError(context.DeadlineExceeded).Code()`
- **P4.** `protojson.Marshal(&invoicev1.Invoice{Id: "INV-7", TotalCents: 0})`: which fields appear in the JSON?
- **P5.** The auth check is installed only with `grpc.ChainUnaryInterceptor`. A client with *no token* calls the server-streaming `ListInvoices`. What does it get back?
- **P6.** Through gRPC-Gateway, an `int64 total_cents = 3` field with value 6897 appears in the JSON as what?

## 2. Break it → `_break/<name>/` (Go errors in `main.go`; buf errors pasted from a scratch copy of your proto)

Half of these errors come from buf rather than the Go compiler and read quite differently; seeing each
one on purpose, when you know the cause, means you'll recognise it when your own change triggers it.

| Name | Make this happen |
|------|------------------|
| `no-embed` | Register a server struct that doesn't embed `Unimplemented…Server` and lacks a method: paste the compile error |
| `no-creds` | Call `grpc.NewClient(addr)` with no transport-credentials option: paste the error |
| `plain-error` | Return `errors.New("boom")` from a handler: paste what the client's `err` prints |
| `lint-response` | Make an RPC return a bare message (`returns (Invoice)`) and run `buf lint`: paste the error |
| `breaking-change` | Delete a field and change another's type, then run `buf breaking --against <copy of the old module>`: paste both errors |

## 3. Build (marked)

### d1-protos: design a contract with buf

Folder: `14-grpc/d1-protos/`

Write `proto/payments/v1/payments.proto` for a small payments API: `CreatePayment`, `GetPayment`,
`ListPayments` (paginated with `page_size`/`page_token`, not streaming), a `Payment` with
`amount_cents` (int64), `currency` (string), a `Status` enum and `created_at` (Timestamp).

**Done when:**
- [ ] `buf lint` passes with `STANDARD`: request/response types per RPC, `STATUS_UNSPECIFIED = 0`, `payments.v1` package.
- [ ] `buf generate` (local plugins) produces code that builds. `gen/` is committed.
- [ ] `payments_test.go` round-trips a `Payment` through `proto.Marshal`/`proto.Unmarshal` (checked with `proto.Equal`) and through `protojson`, and asserts that `amount_cents` is a JSON string.
- [ ] `LOG.md` shows one breaking change caught by `buf breaking` against a saved copy of your first version, and the additive alternative you used instead.

**Explain:** Why can you safely rename a field in a `.proto` file but never change its number?

**If you get stuck:** section 1 of the notes has every rule `buf lint` enforces here, and each lint
message names what it wants instead. Save a copy of your first version before you change anything, or
`buf breaking` has nothing to compare against. In the JSON test, don't compare the whole output string:
`protojson` deliberately varies its whitespace, so check the one field you care about.

### lab10-grpc: gRPC (GO7 Lab 10)

Folder: `14-grpc/lab10-grpc/` · `cmd/server`, `cmd/client`, `server/` (the implementation), `proto/invoice/v1/`

Implement `invoice.v1.InvoiceService` with `GetInvoice` (unary), `ListInvoices` (server streaming,
filtered by customer), `ImportLines` (client streaming, returns line count and total) and
`CreateInvoice` (unary, validates input), over an in-memory store.

**Done when:**
- [ ] The server embeds `UnimplementedInvoiceServiceServer` and maps domain errors once: not found → `NotFound`, validation → `InvalidArgument` with an `errdetails.BadRequest` listing the bad fields, anything else → `Internal`.
- [ ] Interceptors, unary *and* stream: slog logging (method, code, duration), auth on `authorization: Bearer <token>` metadata (health exempt), and panic recovery that returns `Internal`.
- [ ] `ListInvoices` stops promptly when the client's context ends. The client uses a deadline on every call.
- [ ] Health service and reflection registered. `SIGTERM` sets health to `NOT_SERVING`, then calls `GracefulStop`.
- [ ] Tests use `bufconn` (no real ports). They cover each RPC, `NotFound`, `InvalidArgument` with details, `Unauthenticated` for a unary *and* a streaming call, and a deadline that expires mid-stream (`DeadlineExceeded`). `go test -race` passes.
- [ ] `LOG.md`: `grpcurl … list`, a health check, and one call per RPC (client streaming with `-d @` and several JSON objects).

**Explain:** When the client's deadline expires in the middle of `ListInvoices`, what does the client see, what does the server's handler see, and why must the handler check `stream.Context()`?

**If you get stuck:** add one RPC at a time, each with its `bufconn` test, before any interceptors;
section 2 of the notes follows the same order. In the tests, the client's target must be
`passthrough:///bufnet` (section 2, Operating it explains why). The usual gap is auth installed only on
the unary chain, so write the streaming `Unauthenticated` test early. For `SIGTERM`, reuse unit 13's
shutdown shape with the health server and `GracefulStop` in place of `http.Server.Shutdown`.

### hw5-grpc-service: A gRPC Service (GO7 HW 5)

Folder: `14-grpc/hw5-grpc-service/`

An inventory service, `inventory.v1.InventoryService`, served over gRPC *and* REST:

| RPC | HTTP (gateway) | Notes |
|-----|----------------|-------|
| `GetItem` | `GET /v1/items/{sku}` | `NotFound` → 404 |
| `AdjustStock` | `POST /v1/items/{sku}:adjust` (body `*`) | `delta` may be negative. Stock can't go below 0 → `FailedPrecondition`. Concurrent calls are safe |
| `WatchStock` | none (streaming) | server-streams every change to the listed SKUs until the client cancels |

**Done when:**
- [ ] `google.api.http` annotations, gateway code and an OpenAPI document generated by buf (googleapis via `deps` and `buf dep update`).
- [ ] One binary serves gRPC on one port and the gateway on another (`RegisterInventoryServiceHandlerFromEndpoint`), with shared interceptors. Bearer auth works through both.
- [ ] `WatchStock` fans changes out to many watchers without blocking `AdjustStock`: a slow watcher is dropped or skips updates, never stalls writers. Tests under `-race` cover 10 watchers and 100 concurrent adjustments, and the final stock is exact.
- [ ] A custom `runtime.WithErrorHandler` turns gateway errors into RFC 9457 problem JSON (unit 13).
- [ ] **Versioning:** add `inventory.v2` with one breaking change (for example, `quantity` becomes a `Quantity` message with `unit`). Serve v1 and v2 from the same binary over the same domain code. `buf breaking` passes for v1 against your first commit.
- [ ] `README.md` in the folder: how to run, three `grpcurl` and three `curl` examples with real output.

**Explain:** Why does v2 get a new package instead of changing v1 in place, and what would tell you it's safe to remove v1?

**If you get stuck:** get the gRPC side working and tested before you add the gateway; section 3 of the
notes has the annotations and the `deps` they need (run `buf dep update` once after adding them). For
`WatchStock`, think of one buffered channel per watcher and a send that gives up instead of waiting
(unit 8's patterns); the trap is sending to watchers while holding the lock that `AdjustStock` needs.
v2 is a second proto package with its own folder, registered on the same `grpc.Server` next to v1.
