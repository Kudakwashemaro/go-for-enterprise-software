# Unit 11 · Networking and HTTP: practice

> Notes: [NOTES.md](NOTES.md) · Setup: nothing to install. `nc` (netcat) and `curl` are handy for poking
> servers. WebSocket tasks need `go get github.com/coder/websocket@latest`, run from the workbook root.

Servers in tests listen on `127.0.0.1:0` (a free port), never a fixed one. Every test that starts a server
or a goroutine also stops it (`defer srv.Close()`, `t.Cleanup`). Run the tests with `-race`.

Work through the page in order. This unit needs no Docker, so the check to run after every change is
`go test -race ./11-networking-http/<task>/...`. When a test hangs instead of failing, it is usually
waiting for a read that has no deadline: add `-timeout 30s` and the hang becomes a failure with a
stack trace that shows where each goroutine was waiting. A score under 7 comes with a short "Fix next"
list: fix those points, save, and the task is marked again.

## 1. Predict → `answers.md`

Every item here is a default of `net/http`, `html/template` or `flag` that surprises people in real
services. Guess first, then run it: a wrong guess is a default you'd otherwise have met in production.

- **P1.** A test server answers every request with 404. What does `resp, err := http.Get(srv.URL); fmt.Println(err == nil, resp.StatusCode)` print?
- **P2.** A mux has `"GET /items/{id}"` and `"GET /items/new"`. Which handler gets `GET /items/new`? Which gets `GET /items/old`?
- **P3.** A mux has only `"GET /items/{id}"`. What status and `Allow` header does `POST /items/7` get? And `GET /items/7/`?
- **P4.** A mux has only `"/static/"`. What happens to `GET /static` (status and `Location`)?
- **P5.** `html/template` executes `<p>{{.}}</p>` with the string `<img src=x onerror=alert(1)>`. Exact output?
- **P6.** A CLI defines `-n` with `flag`. What does `fs.Args()` hold for `repeat hi -n 2`, and what is `*n`?

## 2. Break it → `_break/<name>/main.go`

These are the messages you'll meet in your first week of network code. Seeing each one once, on
purpose, means you'll read it correctly when a server won't start or a test can't connect.

| Name | Make this happen |
|------|------------------|
| `pattern-conflict` | Register `"GET /items/{id}"` and `"GET /items/{name}"` on one mux (paste the first two lines of the panic) |
| `superfluous-header` | Call `w.WriteHeader` twice in one handler and send it a request (the log line) |
| `template-typo` | Execute a template that uses `{{.Nmae}}` on a struct with a `Name` field |
| `port-in-use` | `net.Listen` twice on the same fixed port |
| `connection-refused` | `net.Dial` a port nothing listens on |
| `unknown-flag` | Run a `flag`-based program with `-x`. Paste the output and the exit status (`echo $?` after a built binary) |

## 3. Build (marked)

### d1-comics: an xkcd index (after MH homework #3)

Folder: `11-networking-http/d1-comics/`

xkcd serves each comic as JSON at `https://xkcd.com/{n}/info.0.json`. Comic 404 really is a 404.

```
$ go run ./11-networking-http/d1-comics fetch -from 570 -to 572 -out /tmp/comics.json
fetched 3 comics (0 missing) -> /tmp/comics.json

$ go run ./11-networking-http/d1-comics search -in /tmp/comics.json sheep
571  Can't Sleep  https://xkcd.com/571/
```

- `fetch` takes `-from`, `-to`, `-out`, and `-base` (default `https://xkcd.com`, so tests can point it at `httptest`). It stores `num`, `safe_title`, `transcript`, `alt` and `year` for each comic, as a JSON array sorted by number.
- `search` prints every comic whose title, transcript or alt text contains **all** the search words, case-insensitive.

**Done when:**
- [ ] One `http.Client` with a 10 s timeout; every request is made with a context and closes its body.
- [ ] A 404 counts as "missing" and fetching goes on. Any other non-200 status stops with an error that names the comic number and the status.
- [ ] Subcommands use `flag.NewFlagSet`. Bad usage exits with status 2 and a usage line. `run(args, stdout, stderr) error` is tested without a network: an `httptest` server serves three comics, one 404 and one 500.
- [ ] Search is a separate function with a table-driven test (several words, no match, mixed case).

**Explain** (comment at the top of main.go): Why is `http.DefaultClient` a poor choice for this tool, and what would happen without the timeout if xkcd stopped answering?

**If you get stuck:** section 1 of the notes, The client, has the request shape to copy, and section 4,
Command-line tools, has the `FlagSet` you'll need once per subcommand. Write one function that fetches
a single comic and reports found, missing or failed, so the 404 decision lives in one place, and let
`fetch` loop over it. The `-base` flag is what lets a test hand in `srv.URL` from `httptest.NewServer`.

### d2-chat: a TCP chat server

Folder: `11-networking-http/d2-chat/`

A line-based chat that `nc` can use:

```
terminal 1: $ nc localhost 9000          terminal 2: $ nc localhost 9000
            name? ada                                name? rob
            * rob joined                             hi ada
            rob: hi ada                              /who
                                                     online: ada, rob
```

- `-addr` flag (default `localhost:9000`). The first line a client sends is its name. Names are unique; a taken name gets `name taken, try another` and another `name?` prompt.
- Messages go to everyone except the sender as `name: text`. Joins and leaves go to everyone else as `* name joined` / `* name left`.
- `/who` replies to the sender only with `online: ` and the sorted names. `/quit` disconnects.
- Each client has its own buffered outgoing channel and writer goroutine. A client whose channel is full is disconnected, so it can't stall the room. A client silent for 5 minutes is dropped (read deadline).

**Done when:**
- [ ] One goroutine owns the client map (a "hub" with register, unregister and broadcast channels) **or** a mutex guards it. A comment above the hub type says which you chose, and why.
- [ ] Tests start the server on `127.0.0.1:0`, connect three clients with `net.Dial`, and check the join notices, a broadcast, `/who`, a duplicate name and a leave.
- [ ] `go test -race` passes, and the tests leave no goroutines behind (the server has a `Close` or `Shutdown` that ends them).

**Explain:** TCP can split one `Write` into several reads. Why doesn't that break this protocol, and which line of your code is responsible?

**If you get stuck:** section 2 of the notes has the accept loop and read deadlines, and unit 8,
section 2, helps you choose between a hub and a mutex. Grow it in steps: echo one client, then names,
then broadcast, then `/who`. The broadcaster never calls `Write` itself; it sends to each client's
channel with a `select` that has a `default` case (unit 7), so a full channel is noticed at once. In
tests, set a read deadline on each client connection, so a message that never arrives fails the test
instead of hanging it.

### d3-live-counter: templates and WebSockets together

Folder: `11-networking-http/d3-live-counter/`

A page with a number and a button. Clicking the button in any browser tab updates the number in every
open tab, immediately.

- `GET /{$}` renders an embedded `html/template` page that shows the current count and the visitor's last-seen time (escaped), with about 15 lines of JavaScript that opens `ws://…/ws`, sets the number from each message, and sends `POST /click` on the button.
- `POST /click` increments the count (204). `GET /ws` upgrades with `github.com/coder/websocket` and sends the count as text whenever it changes.
- A hub fans each new count out to every connection. Slow connections are dropped, not waited for.

**Done when:**
- [ ] A test dials `/ws` with `websocket.Dial` on an `httptest.NewServer`, posts to `/click` twice, and receives `1` then `2`.
- [ ] A test renders the page and checks that a hostile value in the template data comes out escaped.
- [ ] The templates are embedded with `//go:embed` and parsed once at start-up, and `-race` passes.

**Explain:** Why must the hub drop a slow WebSocket client rather than wait for it to catch up?

**If you get stuck:** section 4 of the notes covers templates, the WebSocket handler and the hub. Get
the page and `POST /click` working with ordinary `httptest` tests first, then add `/ws`.
`websocket.Dial` accepts the `http://` URL that `httptest.NewServer` gives you, so the test can dial
`srv.URL + "/ws"` as it is. Give the hub a way to stop, or its goroutine keeps running after each test.

### lab8-http-services: a link shortener (GO7 Lab 8)

Folder: `11-networking-http/lab8-http-services/`

| Request | Response |
|---------|----------|
| `POST /links` with `{"url":"https://go.dev"}` | 201, `Location: /links/{code}`, body `{"code":"…","url":"https://go.dev"}` |
| `GET /{code}` | 302 to the URL, and the link's hit count goes up by 1 |
| `GET /links/{code}` | 200 `{"code":"…","url":"…","hits":N}` |
| `DELETE /links/{code}` | 204 |
| `GET /{$}` | an HTML page (`html/template`) listing every link and its hits |

Unknown codes get 404. An invalid URL (unparsable, or a scheme other than `http`/`https`) or a bad JSON
body gets 400 with `{"error":"…"}`. A body over 4 KiB gets 413. A wrong method gets the mux's 405.

**Done when:**
- [ ] Routing uses only `http.ServeMux` patterns, and `r.PathValue` reads the code.
- [ ] The store is behind a small interface with an in-memory implementation guarded by a mutex. The code generator is injected (`func() string`), so tests are deterministic.
- [ ] Middleware: request logging with `log/slog` (method, path, status, duration), panic recovery to a 500, and an `X-Request-ID` header (kept from the request, or generated).
- [ ] The server is an `http.Server` with all four timeouts set, and `-addr` is a flag.
- [ ] Tests go through `httptest.NewServer` and the real router: a table covering every row above, including 400, 404, 405 and 413; a test that 50 goroutines can create links at once; and a template test with a hostile URL. All pass with `-race`.

**Explain:** Your logging middleware records the status code, but `http.ResponseWriter` has no method to read it. How did you get it, and what breaks if a handler never calls `WriteHeader`?

**If you get stuck:** section 3 of the notes has routing, `writeJSON`, middleware and testing through
the real router. Build the routes in one function that returns an `http.Handler` and takes the store,
the code generator and the logger, so `main` and the tests build the same server. `url.Parse` accepts
almost any string (`go.dev` parses without error), so check the scheme and host yourself. For the 413,
`errors.AsType[*http.MaxBytesError](err)` tells a body that was too large from one that was malformed.

### p3-bitcask: Bitcask key-value store (GO7 Project 3)

Folder: `11-networking-http/p3-bitcask/` with packages `bitcask/` (the store), `cmd/kvd/` (the server)
and `cmd/kv/` (the client). Import path: `practice/11-networking-http/p3-bitcask/bitcask`.

Read the [Bitcask paper](https://riak.com/assets/bitcask-intro.pdf) (6 pages) first. The idea: every write
is appended to a log file, and an in-memory map (the *keydir*) remembers where the latest value of each key
lives. Reads cost one seek, writes cost one append, and old values are cleaned up later by *merging*.

**Record format** (all integers big-endian):

```
| crc32 (4) | timestamp (8) | key size (4) | value size (4) | key | value |
```

The CRC (IEEE, `hash/crc32`) covers everything after itself. A delete writes a *tombstone*: value size
`math.MaxUint32` and no value bytes. Keys are 1–1024 bytes and values at most 16 MiB.

**Stage 1: records.** `bitcask/record.go`: encode a record, and decode one from an `io.Reader`.

- [ ] Round-trip table test (empty value, binary key, tombstone, a 1 MiB value).
- [ ] One flipped byte returns `ErrCorrupt`. A record cut short returns `io.ErrUnexpectedEOF`. Sizes over the limits return an error before allocating.
- [ ] `FuzzDecode` (unit 6): decoding arbitrary bytes never panics.

**Stage 2: the store.** `Open(dir string, opts Options) (*Store, error)`, `Put(key string, value []byte) error`,
`Get(key string) ([]byte, error)` (`ErrNotFound`), `Delete(key string) error`, `Keys() iter.Seq[string]`
(sorted), `Close() error`.

- [ ] The keydir maps each key to file ID, offset, size and timestamp. `Get` reads with `ReadAt`, so concurrent reads don't fight over a file position.
- [ ] `Open` rebuilds the keydir by scanning the data files. A torn last record (from a crash mid-write) is truncated away, not fatal.
- [ ] Tests (each in `t.TempDir()`): values survive `Close` and reopen; overwrites and deletes survive reopen; garbage appended to the active file is recovered from; 8 goroutines doing mixed Put, Get and Delete pass `-race`.
- [ ] `Options.SyncOnPut` calls `File.Sync` after each write. The package comment in `bitcask/doc.go` says what you can lose without it.

**Stage 3: files, merge and hints.**

- [ ] Data files are named `000001.data`, `000002.data`, … When the active file passes `Options.MaxFileSize`, a new one starts. Only the newest file is written.
- [ ] `Merge() error` rewrites the live values of all immutable files into fresh files, writes a `.hint` file next to each (key, timestamp, size and offset, but no values), swaps the keydir entries, and deletes the old files. Reads and writes keep working while a merge runs.
- [ ] `Open` uses a hint file when one exists, and falls back to scanning when it doesn't.
- [ ] Tests: with a 4 KiB `MaxFileSize`, write 1,000 values of 100 bytes spread over 50 keys, merge, and check that the total size of the `.data` files drops by at least 80% and that every key still reads its latest value. A store opened from hints has the same keydir as one opened by scanning.

**Stage 4: the network front end.**

```
$ go run ./11-networking-http/p3-bitcask/cmd/kvd -dir /tmp/kvdata -addr localhost:8090 &
$ go run ./11-networking-http/p3-bitcask/cmd/kv set colour blue
$ go run ./11-networking-http/p3-bitcask/cmd/kv get colour
blue
$ go run ./11-networking-http/p3-bitcask/cmd/kv get size
kv: get size: not found                      (standard error, exit status 1)
$ go run ./11-networking-http/p3-bitcask/cmd/kv keys
colour
```

- `kvd`: `PUT /kv/{key}` (the body is the value; 204), `GET /kv/{key}` (200 and the raw value, or 404), `DELETE /kv/{key}` (204 or 404), `GET /kv` (a JSON array of keys), `POST /admin/merge` (204). Flags: `-dir`, `-addr`, `-max-file-size`. Ctrl-C closes the store before exiting (`signal.NotifyContext`).
- `kv`: subcommands `get`, `set`, `del`, `keys`, with `-addr` (default `http://localhost:8090`).

- [ ] Handler tests use `httptest.NewServer` over a real store in `t.TempDir()`. The `kv` client's `run` is tested against that same server.
- [ ] Every server timeout is set, and request bodies are capped at the value limit.
- [ ] `go test -race ./11-networking-http/p3-bitcask/...` passes. `gofmt`, `go vet` and `staticcheck` are clean.

**Stretch (optional):** a TCP front end speaking a subset of the Redis protocol (`GET`, `SET`, `DEL`), so that `redis-cli -p 6380 set a b` works against your store.

**Explain** (in `bitcask/doc.go`, the package comment): Why are Bitcask writes fast and reads one seek, what does that cost in memory, and what problem does merging solve?

**If you get stuck:** work stage by stage, and get each one marked before you start the next.

- Stage 1: the length-prefixed frame in section 2 of the notes is the same idea with more fields.
  `io.ReadFull` turns a record cut short into `io.ErrUnexpectedEOF` for you. Check both sizes against
  the limits before you call `make`, and treat the tombstone's `math.MaxUint32` as a marker, not as a
  size that's too large.
- Stage 2: open the active file for appending and keep its current size as the next write offset. When
  `Open` scans the files and the last record of the newest one fails to decode, that's the torn write:
  truncate the file to where that record started.
- Stage 3: hold the store's lock only while you swap keydir entries, not while you copy data. A key
  written during the merge already has a newer location, so swap an entry only if it still points at
  the file you merged.
- Stage 4: sections 3 and 4 of the notes cover the handlers, the server timeouts and `flag`
  subcommands. `signal.NotifyContext` is explained in full in unit 13.
