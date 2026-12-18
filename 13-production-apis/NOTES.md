# Unit 13 · Production APIs

> After this unit you can turn a working HTTP handler into a service you'd run in production. That
> means config, structured logs, clean shutdown, validated input, standard error bodies, stable
> pagination, real authentication, and limits on what any one client can cost you.

| | |
|-|-|
| **GO7 topics** | Anatomy of a production service: config, slog, graceful shutdown · JSON APIs done right: validation, errors, pagination · Authentication and authorization · Hardening: rate limits, timeouts, CORS, OpenAPI |
| **Practice** | [README.md](README.md): 4 drills, Project 4 (Production REST API) |

## Before you start

Almost everything here builds on the last two units. Handlers, `ServeMux` patterns, middleware and
server timeouts come from unit 11, section 3. The `run` function is the pattern from
[unit 5](../05-errors-packages-modules/NOTES.md#3-building-programs-and-project-layout), and the
domain errors you'll turn into HTTP statuses are the sentinels and typed errors of
[unit 5's section on errors](../05-errors-packages-modules/NOTES.md#1-error-handling). Pagination
reuses the queries of [unit 12](../12-data-layer/NOTES.md#3-transactions-repositories-and-caching-with-redis),
and shutdown relies on [context from unit 7](../07-concurrency-1/NOTES.md#4-context).

No single topic here is long. What's hard is that they all have to be right at once, and that most of
them matter only on a bad day: when the platform restarts your service, a client sends garbage, or
someone guesses passwords or floods you with requests. None of that shows in a demo, which is exactly
why it's worth learning now. This unit is the difference between code that works and a service that
other people can run.

A way through:

1. Watch the ★ videos, and rewatch Mat Ryer's talk with the `run` function in mind.
2. Read the notes in order: each section adds a layer around the same service. Try the fragments in a
   small server in `playground/`, and call it with `curl -i` so you see status lines and headers, not
   only bodies.
3. Answer Check yourself without looking.
4. Do the drills before Project 4. Each one is a stage of the project in miniature, and none of them
   needs Docker.

## Watch

| | Video | Who | Length |
|-|-------|-----|--------|
| ★ | [Structured Logging for the Standard Library](https://www.youtube.com/watch?v=rJfvv_c9mYU) | Jonathan Amsterdam | 20:06 |
| ★ | [How I Write HTTP Web Services after Eight Years](https://www.youtube.com/watch?v=rWBSMsLG8po) (from unit 11; rewatch with production eyes) | Mat Ryer | 44:11 |
| | [How to Gracefully Shutdown a Go Server](https://www.youtube.com/watch?v=lak8Xw1GNl0) | cdruc | 8:53 |
| | [RFC 9457 Problem Details for HTTP APIs](https://www.youtube.com/watch?v=5vC-IZFkwkg) | Bruce Hartpence | 8:52 |
| | [Mastering JWT Authentication in Go](https://www.youtube.com/watch?v=XFxm6NEWakQ) | codeHeim | 22:31 |
| | [Rate Limiter System Design: Token Bucket, Leaky Bucket](https://www.youtube.com/watch?v=YXkOdWBwqaA) | ByteByteGo | 7:46 |

## Read

- [Go blog: Structured logging with slog](https://go.dev/blog/slog): why slog exists and how handlers, attributes and levels fit together.
- [Go by Example: Signals](https://gobyexample.com/signals): catching SIGINT and SIGTERM.
- [How I write HTTP services in Go after 13 years](https://grafana.com/blog/2024/02/09/how-i-write-http-services-in-go-after-13-years/) (Mat Ryer): `run(ctx, args, getenv, stdout)`, `NewServer`, and testing a whole service.
- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457): the standard error body; sections 3 and 4 are enough.
- [OWASP Authentication Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html) and [Password Storage Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html): what to hash with, and with which parameters.
- [RFC 8725: JWT Best Current Practices](https://www.rfc-editor.org/rfc/rfc8725): the mistakes that make JWTs insecure.
- [pkg: golang.org/x/crypto/argon2](https://pkg.go.dev/golang.org/x/crypto/argon2), [pkg: github.com/golang-jwt/jwt/v5](https://pkg.go.dev/github.com/golang-jwt/jwt/v5), [pkg: golang.org/x/time/rate](https://pkg.go.dev/golang.org/x/time/rate).
- [The complete guide to Go net/http timeouts](https://blog.cloudflare.com/the-complete-guide-to-golang-net-http-timeouts/) (Cloudflare): which timeout covers which part of a request.
- [MDN: CORS](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/CORS): preflights and which headers do what.
- [Learn OpenAPI](https://learn.openapis.org/) and the [OpenAPI 3.1 spec](https://spec.openapis.org/oas/v3.1.0.html).

## 1. Anatomy of a production service: config, slog, graceful shutdown

A service that only works while you watch it is a demo. A production service:

- reads its config from flags and environment variables, and refuses to start on bad config;
- logs structured lines a machine can query;
- sets timeouts on every connection;
- finishes requests in flight when the platform asks it to stop.

None of these adds a feature. They decide whether the people who run your service can configure it,
see what it's doing, and restart it without losing requests.

**`main` stays tiny.** Following Mat Ryer, `main` calls `run`, and `run` takes everything that
touches the outside world as a parameter. A test can then start the whole service with fake args and
env, and cancel it through `ctx`:

```go
// fragment: from a program verified on Go 1.27.1
func main() {
	if err := run(context.Background(), os.Args[1:], os.Getenv, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "anatomy:", err)
		os.Exit(1)
	}
}
```

**Config.** Use a `flag.FlagSet` whose defaults come from the environment, so `-addr` beats `ADDR`
and `ADDR` beats the built-in default (the twelve-factor style, which suits containers in unit 16).
Validate everything before you open a port, so that a bad value fails at startup and not on the
first request:

```go
// fragment
func loadConfig(args []string, getenv func(string) string) (config, error) {
	var cfg config
	fs := flag.NewFlagSet("anatomy", flag.ContinueOnError)
	fs.StringVar(&cfg.addr, "addr", envOr(getenv, "ADDR", ":8080"), "listen address")
	fs.DurationVar(&cfg.shutdownTimeout, "shutdown-timeout", 10*time.Second, "grace period")
	level := fs.String("log-level", envOr(getenv, "LOG_LEVEL", "info"), "debug|info|warn|error")
	if err := fs.Parse(args); err != nil {
		return cfg, err
	}
	if err := cfg.logLevel.UnmarshalText([]byte(*level)); err != nil {
		return cfg, fmt.Errorf("bad log level: %w", err)
	}
	return cfg, nil
}
```

```
$ ./anatomy -log-level loud; echo $?
anatomy: bad log level: slog: level string "loud": unknown name
1
```

Secrets (database passwords, signing keys) come from the environment or a mounted file, never from
a flag (flags show up in `ps`) and never from source code.

**`log/slog`.** slog has been in the standard library since Go 1.21. A `Logger` sends `Record`s to a
`Handler`. `slog.NewJSONHandler` writes one JSON object per line, which suits log collectors, and
`slog.NewTextHandler` writes `key=value` pairs for reading in a terminal. The parts you'll use:

| Need | Use |
|------|-----|
| key/value pairs | `logger.Info("msg", "invoice", id, "total", t)` |
| typed attrs, no allocation | `logger.LogAttrs(ctx, slog.LevelInfo, "msg", slog.Int("n", n))` |
| fields on every line | `logger.With("service", "invoiced")`: a child logger |
| nested keys | `logger.WithGroup("db").Info(...)` → `"db":{...}` |
| change level at run time | `lv := new(slog.LevelVar)`; `HandlerOptions{Level: lv}`; `lv.Set(slog.LevelDebug)` |
| rename or drop keys, redact | `HandlerOptions.ReplaceAttr` |
| route `log.Printf` users | `slog.SetDefault(logger)`, or `slog.NewLogLogger(h, level)` for `http.Server.ErrorLog` |

A request-logging middleware wraps the `ResponseWriter` to remember the status:

```go
// fragment
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func logRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		logger.LogAttrs(r.Context(), slog.LevelInfo, "request",
			slog.String("method", r.Method), slog.String("path", r.URL.Path),
			slog.Int("status", rec.status), slog.Int64("took_ms", time.Since(start).Milliseconds()))
	})
}
```

Output of the full demo (time dropped with `ReplaceAttr` so it repeats):

```
{"level":"DEBUG","msg":"now shown","service":"invoiced","version":"1.4.2","cache_size":128}
{"level":"INFO","msg":"connected","service":"invoiced","version":"1.4.2","db":{"host":"db.internal","pool":10}}
{"level":"ERROR","msg":"charge failed","service":"invoiced","version":"1.4.2","invoice":"INV-000042","err":"i/o timeout"}
{"level":"INFO","msg":"request","service":"invoiced","version":"1.4.2","method":"GET","path":"/v1/nothing","status":404,"took_ms":0}
```

Log at the place where an error is *handled*, not at every level it passes through. Never log
passwords, tokens or full request bodies. A JSON handler writes a `time.Duration` as an integer number
of nanoseconds, so log `d.String()` or milliseconds when a person will read the line.

**Graceful shutdown.** Kubernetes and systemd stop a service with SIGTERM, then SIGKILL after a grace
period. `signal.NotifyContext` turns the signal into a cancelled context, and `srv.Shutdown` stops
accepting connections, waits for requests in flight, then returns:

```go
// fragment
ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
defer stop()
serveErr := make(chan error, 1)
go func() { serveErr <- srv.ListenAndServe() }()
select {
case err := <-serveErr:
	return err // could not listen, e.g. port in use
case <-ctx.Done():
}
logger.Info("shutting down", "grace", cfg.shutdownTimeout.String())
shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.shutdownTimeout)
defer cancel()
return srv.Shutdown(shutdownCtx)
```

Here a 2-second request is in flight when SIGTERM arrives. It still completes, and only then does the process stop:

```
{"time":"…","level":"INFO","msg":"listening","addr":"127.0.0.1:18081"}
{"time":"…","level":"INFO","msg":"shutting down","grace":"10s"}
done
curl exit 0
{"time":"…","level":"INFO","msg":"stopped"}
```

The shutdown context is a fresh `context.Background()`, because the signal context is already
cancelled. After `Shutdown` returns, close what the server used (the DB pool, the message-broker
connection), in reverse order of opening.

One more trap: as soon as `Shutdown` starts, `ListenAndServe` returns `http.ErrServerClosed`, whose
message is `http: Server closed`. That is the normal way out, not a failure. Code that passes it on as
an error makes every clean stop look like a crash, and a test that expects `run` to return `nil`
fails.

## 2. JSON APIs done right: validation, errors, pagination

Your API's clients will send every malformed, oversized and misspelt body there is, and they'll write
code against whatever your errors look like. Get decoding, error bodies and pagination right early:
changing them later breaks the people who depend on them.

**Decode strictly.** Cap the body, reject unknown fields (they're usually typos), and reject trailing
data:

```go
// fragment
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if dec.More() {
		return errors.New("body must hold a single JSON value")
	}
	return nil
}
```

**Validate after decoding, and report every problem at once.** Put the rules in a method on the input
type (`func (c CreateCustomer) Validate() []FieldError`), not in the handler, so that both the HTTP
and the gRPC front end (unit 14) use them. Syntax errors are **400 Bad Request**. Well-formed JSON
that breaks a rule is **422 Unprocessable Content**.

**Errors: RFC 9457 problem details.** One shape for every error, with media type
`application/problem+json`. The standard members are `type` (a URI that names the kind of problem),
`title`, `status`, `detail` and `instance`. You may add extension members such as `errors`:

```go
// fragment
type Problem struct {
	Type     string       `json:"type"`
	Title    string       `json:"title"`
	Status   int          `json:"status"`
	Detail   string       `json:"detail,omitempty"`
	Instance string       `json:"instance,omitempty"`
	Errors   []FieldError `json:"errors,omitempty"` // an extension member
}

func writeProblem(w http.ResponseWriter, r *http.Request, p Problem) {
	p.Instance = r.URL.Path
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(p.Status)
	json.NewEncoder(w).Encode(p)
}
```

```
POST /v1/customers -> 422 application/problem+json
{"type":"https://example.com/probs/validation","title":"Validation failed","status":422,"instance":"/v1/customers","errors":[{"field":"name","message":"must not be empty"},{"field":"email","message":"must be an email address"}]}
POST /v1/customers -> 400 application/problem+json
{"type":"https://example.com/probs/bad-json","title":"Malformed JSON","status":400,"detail":"json: unknown field \"emial\"","instance":"/v1/customers"}
```

**Centralise the mapping from domain errors to HTTP.** Handlers return an `error`, and one function
turns it into a problem. The domain package defines sentinels and types (unit 5). The HTTP layer
alone knows status codes:

| Domain error | Status |
|--------------|--------|
| `ErrNotFound` | 404 |
| `*ValidationError` (`errors.AsType[*ValidationError](err)`) | 422 |
| `ErrConflict`, a version mismatch | 409 |
| `ErrUnauthenticated` / `ErrForbidden` | 401 / 403 |
| anything else | 500, with a generic `detail`. Log the real error with the request ID; never send it |

A handler type such as `type apiFunc func(w, r) error` plus an adapter that calls `writeProblem`
keeps every handler to "do the work, return an error".

Mind the order inside `writeProblem`. A header set after `WriteHeader` is dropped without a word, and
the client then sees Go's guess at the type, `text/plain; charset=utf-8`, instead of
`application/problem+json`.

**Pagination: cursors, not offsets.** `?page=40&per_page=25` makes the database skip 975 rows, and
pages shift when rows are inserted. *Keyset* pagination remembers where the last page ended:
`WHERE id > $1 ORDER BY id LIMIT $2`. Fetch `limit+1` rows. If you get the extra one there is a next
page, and the cursor is the last ID you return. Make the cursor opaque (base64) so clients don't
build their own:

```
GET /v1/customers -> 200 application/json
{"data":[3,7,8],"meta":{"next_cursor":"OA"}}
GET /v1/customers?cursor=OA -> 200 application/json
{"data":[12,15,21],"meta":{"next_cursor":"MjE"}}
GET /v1/customers?cursor=MjE -> 200 application/json
{"data":[30],"meta":{"next_cursor":null}}
```

Default `limit` to 20, cap it at 100, and give 400 for anything outside 1–100. To sort by something
that isn't unique (`created_at`), put the ID in the cursor too: `WHERE (created_at, id) > ($1, $2)`.

## 3. Authentication and authorization

Authentication is where a small slip becomes a security incident, so this section sticks to
well-reviewed libraries and published advice (OWASP, the JWT RFCs) rather than anything clever.

*Authentication* asks who you are (401 when unknown). *Authorization* asks whether you may do this
(403 when not). Keep them in separate middleware and test them separately.

**Passwords: argon2id.** Never store passwords, and never hash them with a fast hash (SHA-256 can be
tried billions of times a second). Use a slow, memory-hard function with a random salt per user. The
OWASP minimum for argon2id is 19 MiB of memory, 2 iterations and 1 thread. Store the parameters with
the hash in the PHC string format, so you can raise them later:

```go
// fragment
func hashPassword(pw string) string {
	salt := make([]byte, 16)
	rand.Read(salt) // crypto/rand; never returns an error since Go 1.24
	key := argon2.IDKey([]byte(pw), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	b64 := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonTime, argonThreads, b64(salt), b64(key))
}
```

To verify, parse the parameters and salt out of the stored string, recompute, and compare with
`subtle.ConstantTimeCompare`. `==` returns early, and the time it takes leaks how many bytes matched.

**Tokens: JWT.** After login, issue a short-lived signed token (15 minutes) that carries the user ID
(`sub`) and role. Each request sends `Authorization: Bearer <token>`. The server checks the signature
and the expiry, with no database lookup. With `github.com/golang-jwt/jwt/v5`:

```go
// fragment
func parseToken(s string) (*Claims, error) {
	var c Claims
	_, err := jwt.ParseWithClaims(s, &c, func(*jwt.Token) (any, error) { return signingKey, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer("invoiced"))
	return &c, err
}
```

`WithValidMethods` matters. Without it, a token that claims `"alg":"none"`, or claims an algorithm
you didn't intend, can get through (RFC 8725). The HMAC key must be a `[]byte`. A `string` compiles,
because the key parameter has type `any`, and fails at run time. Signing reports
`key is of invalid type: HMAC sign expects []byte`. The middleware does both checks and stores the claims
in the context:

```go
// fragment
raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
if !ok {
	http.Error(w, "missing bearer token", http.StatusUnauthorized)
	return
}
c, err := parseToken(raw)
if err != nil {
	http.Error(w, "invalid token", http.StatusUnauthorized)
	return
}
if c.Role != role {
	http.Error(w, "forbidden", http.StatusForbidden)
	return
}
next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claimsKey{}, c)))
```

```
stored prefix: $argon2id$v=19$m=19456,t=2,p=1
right password: true
wrong password: false
expired token: true
401 missing bearer token
403 forbidden
401 invalid token
200 hello ada
```

The four requests carry no token, a clerk's token, an expired admin token, and a valid admin token.

Practical rules:

- Use HS256 with one secret for a single service. Use RS256/EdDSA once several services must verify
  tokens without being able to mint them.
- Short access tokens plus a refresh token you can revoke (stored server-side) give both stateless
  checks and logout.
- Rate-limit `/login`, and answer the same way for "no such user" and "wrong password".
- The context key is an unexported type (`claimsKey struct{}`), so no other package can collide with it.

## 4. Hardening: rate limits, timeouts, CORS, OpenAPI

Everything so far assumes clients that behave. Hardening is about the others: the script that sends a
thousand requests a second, the connection that sends one byte a minute, and the page on another site
that calls your API from a user's browser.

**Rate limits.** `golang.org/x/time/rate` implements a token bucket. A bucket holds `burst` tokens and
refills at `r` per second, and each request takes one. Keep one limiter per client (IP, or the user ID
once authenticated). Answer **429** with `Retry-After`:

```go
// fragment
res := l.get(ip).Reserve()
if d := res.Delay(); d > 0 {
	res.Cancel() // we won't wait, so give the token back
	w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(d.Seconds()))))
	http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
	return
}
```

With a burst of 3 and a refill of 1 per second, five fast requests from one IP give
`200 200 200 429 429`. To key by IP, split the port off `r.RemoteAddr` with `net.SplitHostPort`: the
full value looks like `127.0.0.1:55994`, and the port changes with every new connection, so keying by
it gives a client that reconnects a fresh bucket each time. A map of limiters grows forever, so evict idle clients (store a last-seen
time and sweep). With several replicas, a per-process limiter allows N× the rate, so use a shared
store (Redis, unit 12) or limit at the gateway.

**Timeouts.** A server with no timeouts can be held open by slow clients until it runs out of file
descriptors (Slowloris). Set all four on `http.Server`:

| Field | Bounds |
|-------|--------|
| `ReadHeaderTimeout` | reading the request line and headers (the Slowloris defence) |
| `ReadTimeout` | reading the whole request, body included |
| `WriteTimeout` | from the end of reading the headers to the end of writing the response |
| `IdleTimeout` | how long a keep-alive connection waits for the next request |

Per handler, `http.TimeoutHandler(h, d, msg)` answers 503 after `d` and cancels `r.Context()`, so
handlers must pass `r.Context()` to every database and HTTP call and stop when it's done. Clients need
timeouts too: `http.Client{Timeout: 5 * time.Second}`, or a context deadline per call. The default
client has none.

**CORS.** Browsers block JavaScript on `https://app.example.com` from reading responses from
`https://api.example.com` unless the API says so. For "non-simple" requests (JSON bodies,
`Authorization` headers) the browser first sends an `OPTIONS` *preflight*. Allow an explicit list of
origins and never use `*` together with credentials. Send `Vary: Origin` so caches don't mix answers
up:

```
OPTIONS /v1/ping 204 allow-origin="https://app.example.com"
OPTIONS /v1/ping 405 allow-origin=""          (from https://evil.example: no CORS headers)
GET /v1/report 503 body="request timed out"   (TimeoutHandler after 100 ms)
```

CORS protects users' browsers. It is not access control: curl ignores it, so authentication still
does the real work. That also means a CORS mistake shows up only in the browser's console, never in
curl or a Go test, so test the headers directly with `httptest`. A preflight is an `OPTIONS` request,
and a mux that knows only `POST /v1/invoices` answers it with 405; the CORS middleware has to sit
outside the mux and answer preflights itself.

**Order matters.** In the demo the chain is `cors(limit(timeout(mux)))`. A preflight answers before
it can use up a rate-limit token, and the timeout covers only handler work. A typical production
order, outermost first: recover → request ID → logging → CORS → rate limit → auth → timeout → mux.

**OpenAPI.** An OpenAPI 3.1 document describes every path, parameter, request and response body, and
error. Clients generate SDKs from it, and reviewers read it. Two workflows:

- *Spec-first:* write `openapi.yaml`, then generate types and a server interface
  (`oapi-codegen`). The spec can't drift from the code.
- *Code-first:* write handlers, then keep a hand-written spec next to them and check it in CI with a
  test that calls each documented route.

Either way, serve the spec with the binary:

```go
// fragment
//go:embed openapi.yaml
var openAPISpec []byte

mux.HandleFunc("GET /openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/yaml")
	w.Write(openAPISpec)
})
```

A minimal path entry, with errors pointing at one shared Problem schema:

```yaml
# fragment
paths:
  /v1/invoices/{id}:
    get:
      operationId: getInvoice
      parameters:
        - {name: id, in: path, required: true, schema: {type: string}}
      responses:
        "200": {description: The invoice, content: {application/json: {schema: {$ref: "#/components/schemas/Invoice"}}}}
        "404": {description: Not found, content: {application/problem+json: {schema: {$ref: "#/components/schemas/Problem"}}}}
```

## Key points

- `main` → `run(ctx, args, getenv, stdout)`: config, logger and lifetime are all injectable, so the
  whole service is testable.
- Read config from flags with env defaults, validate it at startup, and keep secrets out of flags and code.
- slog: JSON in production, `With` for common fields, `LogAttrs` on hot paths. Log errors where you handle them.
- Graceful shutdown: `signal.NotifyContext` → `srv.Shutdown(ctx with timeout)` → close dependencies.
- Decode strictly (size cap, unknown fields), validate every field, 400 for syntax, 422 for rules.
- One error shape: RFC 9457 `application/problem+json`, mapped from domain errors in one place, with no internals leaked.
- Keyset (cursor) pagination: `WHERE id > $cursor ORDER BY id LIMIT n+1`, with an opaque cursor.
- argon2id with per-user salt and stored parameters; constant-time compare; short-lived JWTs with a pinned algorithm.
- Per-client token buckets with 429 + `Retry-After`; all four server timeouts; client timeouts; an explicit CORS allow-list.

## If you get stuck

| What you see | What it usually means | Where to look |
|--------------|-----------------------|---------------|
| `listen tcp :8080: bind: address already in use` | An earlier run still holds the port, perhaps one suspended with Ctrl-Z instead of stopped with Ctrl-C. Bring it back with `fg` and press Ctrl-C, or use another `-addr`. | Section 1, Graceful shutdown |
| `run` returns `http: Server closed` and the test fails | `ListenAndServe` returned `http.ErrServerClosed` after `Shutdown`, and the code passed it on as a failure. It's the normal way out. | Section 1, Graceful shutdown |
| Error responses arrive as `text/plain; charset=utf-8` | `Content-Type` was set after `WriteHeader` or after the first `Write`, so it was dropped and Go guessed. | Section 2, Errors |
| `key is of invalid type: HMAC sign expects []byte` | The signing key is a `string`. Convert it once, when you load `JWT_SECRET`. | Section 3, Tokens |
| `token has invalid claims: token is expired` in a test that should pass | The token was made with one clock and checked with another. Give both the same `now`; `jwt.WithTimeFunc` sets the parser's clock. | Section 3, Tokens |
| `curl` in a loop never gets a 429 | The limiter is keyed by the whole `r.RemoteAddr`, port included. Each `curl` connects from a new port, so each gets a fresh bucket. Key by the host part from `net.SplitHostPort`. | Section 4, Rate limits |
| The browser console reports a CORS error, but `curl` works | curl ignores CORS. Send the preflight yourself (`curl -i -X OPTIONS` with an `Origin` header); a 405 means the mux answered it instead of the CORS middleware. | Section 4, CORS |
| `go test` prints `ok` for the Postgres store with Docker stopped | The tests skipped because `INVOICED_TEST_DSN` is unset. `go test -v` shows the `--- SKIP` lines. | The practice page, Project 4; unit 12, section 3 |

Still stuck? Reread the section the table points to, then try the matching reading above. In the VS
Code panel, `/hint` followed by the task name gives you one hint at a time, never the answer.

## Check yourself

1. Why does the shutdown code use `context.Background()` for the `Shutdown` timeout rather than the signal context?
2. A client posts `{"nmae": "Ada"}`. With `DisallowUnknownFields`, what status and body does the API from this unit return? Without it?
3. Why is `OFFSET`-based pagination wrong for a table that receives inserts while a client pages through it?
4. What does storing `m=19456,t=2,p=1` in the password hash let you do later?
5. What attack does `jwt.WithValidMethods([]string{"HS256"})` prevent?
6. Your service runs as 4 replicas, each with a per-IP limit of 10 requests per second. What limit does a client actually see?

<details><summary>Answers</summary>

1. The signal context is already cancelled when we get there, so `Shutdown` would return at once without waiting for requests in flight. (Section 1, Graceful shutdown.)
2. 400 with a problem body whose `detail` is `json: unknown field "nmae"`. Without it the field is silently ignored, and validation then fails with 422 "name must not be empty": a confusing message for a typo. (Section 2, Decode strictly.)
3. Rows inserted before the current position shift everything along, so the client sees some rows twice or skips some. The database must also read and discard every skipped row. (Section 2, Pagination.)
4. Raise the cost for new hashes while still verifying old ones (and rehash them at the next successful login). (Section 3, Passwords.)
5. Algorithm confusion: a token signed with `none`, or with a different algorithm than the server intended, being accepted. (Section 3, Tokens.)
6. Up to 40 per second, because each replica keeps its own buckets. Use a shared store or limit at the load balancer. (Section 4, Rate limits.)

</details>
