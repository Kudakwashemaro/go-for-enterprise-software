# Unit 13 · Production APIs: practice

> Notes: [NOTES.md](NOTES.md) · Setup: Docker (Postgres for Project 4). Add modules from the workbook
> root: `go get github.com/golang-jwt/jwt/v5 golang.org/x/crypto golang.org/x/time github.com/jackc/pgx/v5`

Run every command from the workbook root. Each task is a package with tests: `go test -race ./13-production-apis/<task>/...`.

Do the drills in order before Project 4. Each is one layer of the project, small enough to get right
on its own, and you'll reuse the code. None of the drills needs Docker. Project 4 needs Postgres only
for its `PostgresStore` tests, which skip when `INVOICED_TEST_DSN` is unset, so run them with `-v`
and check for `--- SKIP` before you count them as passing. Try each server by hand with `curl -i` as
well: status lines and headers show mistakes that a check on the body alone misses. A score under 7
comes with a short "Fix next" list: fix those points, save, and the task is marked again.

## 1. Predict → `answers.md`

Each item is a default of slog, `net/http`, the rate limiter or base64 that decides what you'll see
when a service misbehaves. Guess first, then run it: the wrong guesses are the defaults to remember.

- **P1.** `slog.New(slog.NewTextHandler(os.Stdout, nil)).Debug("x")`: what is printed?
- **P2.** A JSON handler (time dropped) logs `logger.Info("t", "d", 2*time.Second)`. What is the value of `"d"` in the output?
- **P3.** `json.NewDecoder(http.MaxBytesReader(rec, body, 5)).Decode(&s)` where the body is `"hello world"`. What is the error?
- **P4.** `l := rate.NewLimiter(1, 2)`, then `for range 4 { fmt.Print(l.Allow(), " ") }` with no pause between calls.
- **P5.** `base64.RawURLEncoding.EncodeToString([]byte("21"))`, the cursor for "after ID 21".
- **P6.** A handler calls `w.WriteHeader(201)` and then `w.WriteHeader(500)`. What status does the client get, and what does the server log?

## 2. Break it → `_break/<name>/main.go`

Most of these mistakes compile cleanly and fail only at run time, some only under load or during a
deploy. Making each one happen on purpose teaches you its message, so you'll recognise it in a log.

| Name | Make this happen |
|------|------------------|
| `slog-odd-args` | `slog.Info("charged", "invoice")`: run `go vet`, then run it, and paste both |
| `burst-zero` | `rate.NewLimiter(10, 0).Wait(ctx)`: paste the error |
| `jwt-alg-none` | Sign a token with `jwt.SigningMethodNone` and parse it with `jwt.WithValidMethods([]string{"HS256"})`: paste the error |
| `shutdown-cancelled-ctx` | Call `srv.Shutdown` with the *signal* context after it fired, while a slow request is running: paste what `Shutdown` returns and what the client sees |
| `body-too-large` | Post 2 MiB to a handler that uses `http.MaxBytesReader(w, r.Body, 1<<20)`: paste the decode error |

## 3. Build (marked)

### d1-service-skeleton: config, slog, graceful shutdown

Folder: `13-production-apis/d1-service-skeleton/`

A service with `GET /health` (returns `{"status":"ok"}`) and `GET /slow?ms=N` (sleeps N ms, honouring `r.Context()`).

```
$ LOG_LEVEL=debug go run ./13-production-apis/d1-service-skeleton -addr :8080
{"time":"…","level":"INFO","msg":"listening","addr":":8080","version":"dev"}
^C
{"time":"…","level":"INFO","msg":"shutting down","grace":"10s"}
{"time":"…","level":"INFO","msg":"stopped"}
```

**Done when:**
- [ ] `main` only calls `run(ctx, args, getenv, stdout) error` and exits with status 1 on error (the shape from `05-errors-packages-modules/d4-run-pattern`).
- [ ] Config is read from flags with environment defaults (`ADDR`, `LOG_LEVEL`, `SHUTDOWN_TIMEOUT`). A bad value fails before listening, with a clear message.
- [ ] A JSON slog logger with `service` and `version` on every line. A request-logging middleware logs method, path, status and duration in milliseconds.
- [ ] All four `http.Server` timeouts are set. `ErrorLog` goes through slog.
- [ ] SIGINT or SIGTERM triggers `Shutdown` with a fresh timeout context, and a `/slow` request in flight completes.
- [ ] `run_test.go` starts `run` on `127.0.0.1:0` (or a free port), calls `/health`, cancels the context, and checks `run` returns `nil`. Passes with `-race`.

**Explain:** Why does `Shutdown` get a new `context.WithTimeout(context.Background(), …)` instead of the context that the signal cancelled?

**If you get stuck:** section 1 of the notes has `run`, `loadConfig`, the logging middleware and the
shutdown code, and `05-errors-packages-modules/d4-run-pattern` has the outer shape. The hard part of
the test is knowing the port and when the server is ready. Either find a free port first and pass it
with `-addr`, or have `run` log the address it actually bound and read it from `stdout`; then poll
`/health` until it answers. If `run` returns `http: Server closed` after a clean stop, it is reporting
the normal exit as a failure.

### d2-problems: strict JSON, validation, RFC 9457

Folder: `13-production-apis/d2-problems/`

A `POST /v1/customers` and `GET /v1/customers/{id}` API over an in-memory map. Every error is `application/problem+json`.

**Done when:**
- [ ] `decodeJSON` caps the body at 1 MiB and rejects unknown fields and trailing data.
- [ ] `CreateCustomer.Validate()` returns *all* field errors. The problem body lists them in an `errors` extension member.
- [ ] Handlers have the type `func(w, r) error`. One adapter maps errors to problems: `ErrNotFound` → 404, `*ValidationError` (found with `errors.AsType`) → 422, a decode error → 400, anything else → 500 with a generic detail, and the real error is logged with slog.
- [ ] Table-driven `httptest` tests check status, `Content-Type` and the `type`/`status` members for 201, 400 (bad JSON), 400 (unknown field), 413 or 400 (too large), 404, 422 and 500 (a fake store that fails).

**Explain:** Why is the mapping from domain errors to status codes in the HTTP package, not in the domain package?

**If you get stuck:** section 2 of the notes has `decodeJSON`, the `Problem` type and the error table.
Write the adapter first: a function that takes a `func(w, r) error` handler and returns an
`http.HandlerFunc`, and sends any returned error through your one mapping function. Every handler then
stays short. Among the decode errors, `errors.AsType[*http.MaxBytesError]` picks out the body that
was too large. If your tests see `text/plain` where they expect `application/problem+json`, check the
order of `Header().Set` and `WriteHeader`.

### d3-auth: argon2id and JWT

Folder: `13-production-apis/d3-auth/`

`POST /v1/register {"email","password"}`, `POST /v1/login` → `{"access_token","expires_in"}`, and `GET /v1/me` (needs a token).
`DELETE /v1/users/{id}` needs the `admin` role.

**Done when:**
- [ ] Passwords are stored as PHC-format argon2id strings (19 MiB, t=2, p=1, 16-byte salt). Verifying parses the stored parameters and uses `subtle.ConstantTimeCompare`.
- [ ] Tokens are HS256, expire after 15 minutes, carry `sub`, `role` and `iss`, and are parsed with `WithValidMethods` and `WithIssuer`. The key comes from `JWT_SECRET` (startup fails if it's shorter than 32 bytes).
- [ ] Login answers the same 401 body for an unknown email and for a wrong password.
- [ ] Tests: hash then verify (right and wrong password); the same password hashes differently twice; a token with no header, a bad signature, an expired token, the wrong role, and the right role → 401/401/401/403/200. Expiry is tested by passing `now` in, not by sleeping.

**Explain:** Why must password hashing be slow, while the JWT signature check can be fast?

**If you get stuck:** section 3 of the notes has `hashPassword`, `parseToken` and the middleware. To
verify, read the parameters and the salt back out of the stored string rather than using your
constants, so old hashes still verify after you raise the cost. Let the
token code take `now` as a parameter, and parse with `jwt.WithTimeFunc`, so the expiry test needs no
sleeping. `key is of invalid type` means the key is a `string` rather than a `[]byte`.

### d4-ratelimit: per-client token buckets

Folder: `13-production-apis/d4-ratelimit/`

A middleware `Limit(next http.Handler, perSecond float64, burst int) http.Handler` keyed by client IP.

**Done when:**
- [ ] Uses `golang.org/x/time/rate`, with one limiter per IP behind a mutex. Answers 429 with `Retry-After` in whole seconds (rounded up).
- [ ] Idle clients are evicted: a client not seen for 3 minutes loses its limiter (a sweep goroutine that stops when a context is cancelled, or a check on each request).
- [ ] Tests are deterministic. Inject the clock (`ReserveN(now, 1)` takes a time) so that "burst 3, then 429, then allowed again after 1 s" is tested without `time.Sleep`. Two IPs don't share a bucket.
- [ ] `go test -race` passes with 50 concurrent requests from 5 IPs.

**Explain:** Four replicas of this service sit behind a load balancer. What limit does one client really get, and what would you change?

**If you get stuck:** section 4 of the notes, Rate limits, has the `Reserve` and `Retry-After` shape.
Keep a small struct per IP (the limiter and when it was last seen) in a map behind a mutex, keyed by
the host part of `r.RemoteAddr`. For deterministic tests, have `Limit` call an unexported constructor
that also takes a clock function. The trap is that a reservation's `Delay` and `Cancel` read the real
clock; their `DelayFrom` and `CancelAt` forms take your `now`, and "one second later" is then
`now.Add(time.Second)`.

### p4-rest-api: Production REST API (GO7 Project 4)

Folder: `13-production-apis/p4-rest-api/` · module path prefix `practice/13-production-apis/p4-rest-api/`

An invoicing API, built in stages and marked per stage. It brings together units 5 (errors and
packages), 6 (testing), 8 (concurrency), 11 (HTTP), 12 (Postgres) and this unit.

```
p4-rest-api/
├── invoice/          stage 1: domain (money, lines, totals, validation)
├── store/            stage 2: Store interface, MemoryStore, PostgresStore, migrations
├── httpapi/          stage 3: handlers, problem details, pagination, middleware
├── auth/             stage 4: users, argon2id, JWT, roles
├── openapi.yaml      stage 5: the API description, served at /openapi.yaml
├── cmd/invoiced/     stage 6: config, slog, timeouts, graceful shutdown
└── compose.yaml      Postgres for local runs and tests
```

Start Postgres with your `compose.yaml` (image `postgres:17-alpine`, host port 5433), or:
`docker run -d --name invoiced-pg -e POSTGRES_PASSWORD=dev -e POSTGRES_DB=invoiced -p 5433:5432 postgres:17-alpine`.
Postgres tests read `INVOICED_TEST_DSN` and call `t.Skip` when it's unset, so `go test ./...` passes without a database. The marker runs them with one.

#### Stage 1 · `invoice/`: the domain

- `type Money int64` (cents) with `String()` (`"1234.50"`) and `ParseMoney(s string) (Money, error)`. Reuse what you wrote in `01-basics/d4-money`.
- `Line{Description string; Quantity int; UnitPrice Money}` and `Invoice{ID, Customer string; Lines []Line; Status Status; IssuedAt time.Time; Version int}`. `Status` is `Draft`, `Issued` or `Void` (iota plus `String()`).
- `Subtotal()`, `VAT()` (15% of the subtotal, rounded half up) and `Total()`.
- `Validate() error` returns every problem joined, as a `*ValidationError` holding field errors such as `lines[2].quantity: must be > 0`.

**Done when:**
- [ ] Table-driven tests for `ParseMoney` (including `"1.5"`, `"-0.01"`, `"abc"`), totals with rounding at .5, and `Validate`.
- [ ] No `float64` in money code. The package imports only the standard library and knows nothing about HTTP or SQL.

**If you get stuck:** this stage is units 1 and 5 again. Rounding half up in integer cents comes down
to what you add before the integer division, as in `d4-money`; put the exact .5 cases in your table.
Collect the field errors with `errors.Join` (unit 5, section 1) before you wrap them in
`*ValidationError`.

#### Stage 2 · `store/`: storage behind an interface

```go
type Store interface {
	Create(ctx context.Context, inv invoice.Invoice) (invoice.Invoice, error)
	Get(ctx context.Context, id string) (invoice.Invoice, error)
	List(ctx context.Context, after string, limit int) (page []invoice.Invoice, next string, err error)
	UpdateStatus(ctx context.Context, id string, status invoice.Status, version int) (invoice.Invoice, error)
}
```

`MemoryStore` uses a map and a `sync.RWMutex`. `PostgresStore` uses `pgx/v5` (a `pgxpool.Pool`), with
tables `invoices` and `invoice_lines` created by migrations (goose, as in unit 12). Create runs in one
transaction. IDs are `INV-000001`, … (a sequence). `List` is keyset-paginated by ID. `UpdateStatus`
uses optimistic locking: `UPDATE … WHERE id = $1 AND version = $2`, and zero rows means `ErrConflict`.

**Done when:**
- [ ] One shared test suite, `func testStore(t *testing.T, s Store)`, runs against both stores.
- [ ] The memory store returns copies (changing a returned `Lines` doesn't change the store), and 100 concurrent creates under `-race` give 100 unique IDs.
- [ ] Paging through everything with limit 7 visits each invoice exactly once, in order.
- [ ] `Get` of an unknown ID wraps `ErrNotFound`. A stale version gives `ErrConflict`. A cancelled context returns `ctx.Err()`.

**If you get stuck:** write `testStore` first and make `MemoryStore` pass it, then make
`PostgresStore` pass the same suite. Contract tests are in unit 6, section 3, and the transaction and
error mapping in unit 12, section 3. Returning a copy means copying the `Lines` slice too
(`slices.Clone`), because copying a struct copies only the slice header, not the lines.

#### Stage 3 · `httpapi/`: the HTTP layer

| Method and path | Role | Success | Errors |
|-----------------|------|---------|--------|
| `POST /v1/invoices` | clerk, admin | 201 + `Location` | 400, 401, 422 |
| `GET /v1/invoices/{id}` | clerk, admin | 200 | 401, 404 |
| `GET /v1/invoices?limit=&cursor=` | clerk, admin | 200, `meta.next_cursor` | 400 bad limit or cursor |
| `POST /v1/invoices/{id}/void` (body `{"version":N}`) | admin | 200 | 403, 404, 409 |
| `GET /health` | none | 200 `{"status":"ok"}` | |

Success bodies are `{"data": …, "meta": {…}}`. Errors are RFC 9457 `application/problem+json` with a
`request_id` extension member. Middleware: request ID (from `X-Request-ID` or generated, echoed back),
slog request logging, and panic recovery (500 with no stack in the body; the stack is logged).

**Done when:**
- [ ] Handlers depend on `store.Store`. One adapter maps errors to problems.
- [ ] Strict decoding (1 MiB cap, unknown fields rejected). `limit` defaults to 20 and must be 1–100. The cursor is opaque.
- [ ] `httptest` tests cover every status in the table, the success and problem shapes, the request ID echo and panic recovery.

**If you get stuck:** this is d2-problems plus pagination, and section 2 of the notes covers both.
Build the router in one function that takes the store and the logger, so tests and `main` share it.
Put the request ID into the request's context early in the middleware chain, before logging, so the
logger and the problem writer can both read it.

#### Stage 4 · `auth/`: users and roles

`POST /v1/login` issues a 15-minute HS256 JWT. Users live in a `users` table (email, argon2id hash,
role), seeded by a migration with one admin whose password comes from `ADMIN_PASSWORD` at seed time.

**Done when:**
- [ ] Authentication middleware (401) and authorization by role (403) are separate, and tested separately.
- [ ] The rules from d3-auth hold (PHC strings, constant-time compare, pinned algorithm, the same 401 for unknown user and wrong password).
- [ ] `/v1/login` is rate-limited per IP more strictly (5 a minute) than the rest of the API.

**If you get stuck:** d3-auth did most of this, and section 3 of the notes has the middleware. Split it
in two so each test checks one thing: one middleware turns a token into claims in the context (or
401), the other reads the claims and checks the role (or 403). For the stricter login limit, wrap only
that route in its own limiter.

#### Stage 5 · Hardening and `openapi.yaml`

**Done when:**
- [ ] Per-IP rate limiting (your d4 middleware) with 429 and `Retry-After`. `http.TimeoutHandler` on the API routes, with handlers passing `r.Context()` to the store.
- [ ] CORS allows only the origins in `CORS_ORIGINS` (comma-separated), answers preflights with 204, and sends `Vary: Origin`.
- [ ] `openapi.yaml` (OpenAPI 3.1) documents every route, parameter, request/response schema and the Problem schema. It's embedded and served at `GET /openapi.yaml`.
- [ ] A test parses `openapi.yaml` (any YAML library, or a JSON copy) and checks that every documented path and method is routed by your mux (no 404 or 405).

**If you get stuck:** section 4 of the notes covers all four parts, and its "Order matters" paragraph
shows where each middleware goes. Put CORS outside the mux, or preflights get the mux's 405. For the
spec test, walk `paths` and their methods, fill each path parameter with a sample value, and send the
request through your handler with `httptest`.

#### Stage 6 · `cmd/invoiced/`: the server

**Done when:**
- [ ] `main` → `run(ctx, args, getenv, stdout)`. Config is `-addr`, `DATABASE_URL`, `JWT_SECRET`, `CORS_ORIGINS` and `LOG_LEVEL`, validated at startup. `-store=memory` runs without Postgres.
- [ ] JSON slog, all four server timeouts, `signal.NotifyContext`, `Shutdown` with a 10-second grace period, then the pool is closed.
- [ ] An end-to-end test runs the whole service (memory store) through `run` and does login → create → list → void → void again (409).
- [ ] `gofmt -l`, `go vet ./13-production-apis/p4-rest-api/...`, `staticcheck` and `go test -race ./13-production-apis/p4-rest-api/...` are clean.
- [ ] `p4-rest-api/DESIGN.md`, one paragraph each: why the store is an interface; how errors map to statuses; how pagination stays stable; what you'd add before real traffic.

**If you get stuck:** this is d1-service-skeleton with real dependencies. Choose the store from
`-store` inside `run`, and close the pool only after `Shutdown` returns. In the end-to-end test, pass
the environment through the `getenv` parameter, so the test sets `JWT_SECRET` and the other values
without touching the real environment.

Try it by hand:

```
go run ./13-production-apis/p4-rest-api/cmd/invoiced -store=memory -addr :8080
TOKEN=$(curl -s localhost:8080/v1/login -d '{"email":"admin@example.com","password":"…"}' | jq -r .data.access_token)
curl -i localhost:8080/v1/invoices -H "Authorization: Bearer $TOKEN" \
  -d '{"customer":"Acme","lines":[{"description":"Widget","quantity":3,"unit_price":"19.99"}]}'
curl -s "localhost:8080/v1/invoices?limit=1" -H "Authorization: Bearer $TOKEN" | jq
```

**Explain** (in `cmd/invoiced/main.go`): Walk one `POST /v1/invoices` with an invalid body through every middleware and layer. Which component produces the final response, and what does the log line contain?

**If you get stuck:** get each stage marked before you start the next; a stage that passes is a
foundation you won't have to dig up later. For the Explain, send one invalid request in a test whose
logger writes to a `bytes.Buffer`, then read the response and the buffer side by side with your
middleware order in front of you.

**Stretch (optional):** an idempotency key on `POST /v1/invoices` (`Idempotency-Key` header; replaying it returns the first response; see unit 15); generate the server interface from `openapi.yaml` with `oapi-codegen` and compare.
