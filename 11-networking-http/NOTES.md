# Unit 11 · Networking and HTTP

> After this unit you can call HTTP APIs safely, write TCP and UDP programs with a protocol you
> designed, build HTTP services with the standard router and middleware, and serve HTML templates,
> WebSockets and command-line tools.

| | |
|-|-|
| **GO7 topics** | Networking with HTTP · TCP, UDP and protocol design · Writing HTTP services: routing, middleware, handlers · Web apps: templates, WebSockets, CLIs |
| **Practice** | [README.md](README.md): 3 drills, Lab 8, Project 3 (Bitcask KV store) |

## Before you start

You bring three things from earlier units. Interfaces from
[unit 4](../04-methods-interfaces/NOTES.md#3-interfaces-in-detail): a handler is any type with a
`ServeHTTP` method, and a network connection is an `io.Reader` and an `io.Writer`. Locks from
[unit 8](../08-concurrency-2/NOTES.md#2-conventional-synchronization-and-the-memory-model), because
every request runs in its own goroutine. And [context from unit 7](../07-concurrency-1/NOTES.md#4-context),
which is how a cancelled request stops the work it started.

The hard part of this unit is that network mistakes rarely fail loudly. A client without a timeout
works until the day the other side stops answering. A response body you forget to close costs nothing
in a short test and runs a long-lived program out of connections. A handler that updates a shared map
passes every test until `-race` or real traffic finds it. This is the Go you'll write most at work, so
the habits here pay off on the first service you run.

A way through:

1. Watch the ★ videos. Mat Ryer's talk shapes section 3 and comes back in unit 13.
2. Read the notes with a terminal open. Run the smallest server from section 1, try it with `curl`, and
   stop it with Ctrl-C before you start the next one: a server left running keeps its port.
3. Answer Check yourself without looking.
4. Then start the [practice](README.md). No services need to be running: every test starts its own
   server with `httptest` or on `127.0.0.1:0`.

## Watch

| | Video | Who | Length |
|-|-------|-----|--------|
| ★ | [Go Class 15: Networking with HTTP](https://www.youtube.com/watch?v=Q-uy0FS6RwU) | Matt Holiday | 32:43 |
| ★ | [Go Class 16: Homework #3](https://www.youtube.com/watch?v=mFB6_sOiggI) (the xkcd fetcher) | Matt Holiday | 35:42 |
| ★ | [How I Write HTTP Web Services after Eight Years](https://www.youtube.com/watch?v=rWBSMsLG8po) | Mat Ryer | 44:11 |
| | [The standard library now has all you need for advanced routing](https://www.youtube.com/watch?v=H7tbjKFSg58) | Dreams of Code | 13:52 |
| | [How To Build A Custom TCP Server In Golang](https://www.youtube.com/watch?v=qJQrrscB1-4) | Anthony GG | 19:32 |
| | [A Crash Course on Go Templates](https://www.youtube.com/watch?v=k5wJv4XO7a0) | Google Developers Space | 26:09 |
| | [Go WebSocket Tutorial](https://www.youtube.com/watch?v=dniVs0xKYKk) (uses gorilla/websocket; the ideas carry over) | TutorialEdge | 13:46 |
| ★ | [Bitcask Explained: a log-structured KV store](https://www.youtube.com/watch?v=0WI_tJRUMqM) (for Project 3) | Arpit Bhayani | 15:42 |

## Read

- [LGWT: HTTP server](https://quii.gitbook.io/learn-go-with-tests/build-an-application/http-server) and [LGWT: JSON, routing and embedding](https://quii.gitbook.io/learn-go-with-tests/build-an-application/json): a server grown test-first.
- [Go by Example: HTTP server](https://gobyexample.com/http-server) and [HTTP client](https://gobyexample.com/http-client): the smallest working versions.
- [Package net](https://pkg.go.dev/net): `Listen`, `Dial`, `Conn`, deadlines. Read the overview.
- [LGWT: IO and sorting](https://quii.gitbook.io/learn-go-with-tests/build-an-application/io): `io.Reader`/`io.Writer` thinking, which every network program uses.
- [Blog: Routing enhancements for Go 1.22](https://go.dev/blog/routing-enhancements): methods and wildcards in `ServeMux` patterns.
- [LGWT: HTTP handlers revisited](https://quii.gitbook.io/learn-go-with-tests/questions-and-answers/http-handlers-revisited): keep handlers thin and testable.
- [LGWT: HTML templates](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/html-templates), [LGWT: WebSockets](https://quii.gitbook.io/learn-go-with-tests/build-an-application/websockets), [LGWT: Command line](https://quii.gitbook.io/learn-go-with-tests/build-an-application/command-line).
- [Package html/template](https://pkg.go.dev/html/template) (the security model section) and [github.com/coder/websocket](https://pkg.go.dev/github.com/coder/websocket).
- [Bitcask: A Log-Structured Hash Table](https://riak.com/assets/bitcask-intro.pdf): the 6-page paper behind Project 3.

## 1. Networking with HTTP

Most Go services spend their day answering HTTP requests and calling other HTTP APIs, so `net/http` is
the package you'll use most at work. The standard library is enough for production, but its most
convenient defaults are meant for scripts. This section shows where they stop being safe.

`net/http` is both a production-grade client and a production-grade server. The smallest server:

```go
// The smallest web server: one handler, the default mux.
package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello from %s\n", r.URL.Path)
	})
	log.Fatal(http.ListenAndServe("localhost:8080", nil))
}
```

```
$ curl localhost:8080/gophers
Hello from /gophers
```

A handler is anything with `ServeHTTP(http.ResponseWriter, *http.Request)`. `http.HandlerFunc` turns a
plain function into one. Each request runs in its own goroutine, so handlers that share state need
locks (unit 8). If you come from Node.js, this is the surprise: two requests can be inside the same
handler at the same moment, and `go test -race` is how you find out you forgot.

**The client.** `http.Get` is fine for scripts. In real code, use a `Client` with a timeout (the default
client has none and can hang forever), build the request with a context, close the body, and check the
status yourself. A 404 or 500 is *not* an error to `Do`:

```go
// fragment
func fetch(ctx context.Context, c *http.Client, url string) (Comic, error) {
	var comic Comic
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return comic, err
	}
	resp, err := c.Do(req) // c := &http.Client{Timeout: 5 * time.Second}
	if err != nil {
		return comic, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return comic, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	err = json.NewDecoder(resp.Body).Decode(&comic)
	return comic, err
}
```

Run against a test server that knows only comic 571 (the port changes each run):

```
{Num:571 Title:Can't Sleep} <nil>
true GET http://127.0.0.1:41541/9999/info.0.json: 404 Not Found
```

`Comic` used a struct tag (`json:"safe_title"`) to map a JSON name to a Go field. Fields the struct
doesn't declare (`year`) are ignored.

The `defer resp.Body.Close()` sits right after the error check so that it runs on every path,
including the early return for a bad status. Each open body keeps its connection busy. Forget the
`Close` in a loop of requests and the program eventually fails with `socket: too many open files`.
Since Go 1.27 a closed `Response.Body` drains a little unread
data, so the connection can be reused. Always `Close`, and read to the end when you can.
`encoding/json` now runs on the new v2 engine, and decoding is noticeably faster. The v1 API you use is
unchanged.

**Testing HTTP code without a network:** `httptest.NewServer(handler)` starts a real server on a free
local port, and `httptest.NewRecorder()` captures one handler call in memory. Use them in every task.
They keep tests fast and repeatable, and they let a tool with a base-URL setting talk to a fake of the
real service instead of the internet.

## 2. TCP, UDP and protocol design

HTTP is one protocol on top of TCP. When HTTP doesn't fit, as with a chat server, a database's wire
protocol or a key-value store's own front end, you work one level down with the `net` package. What you
learn here also explains much of how HTTP behaves.

Below HTTP sits `net`. A TCP server is a loop of `Accept` calls with one goroutine per connection.
A `net.Conn` is an `io.Reader` and an `io.Writer`, so `bufio`, `fmt` and `io.Copy` all work on it:

```go
// fragment: serve runs in its own goroutine; the client side is net.Dial("tcp", addr)
func serve(ln net.Listener) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			return // listener closed
		}
		go handle(conn)
	}
}

func handle(conn net.Conn) {
	defer conn.Close()
	sc := bufio.NewScanner(conn)
	for {
		conn.SetReadDeadline(time.Now().Add(30 * time.Second)) // drop idle clients
		if !sc.Scan() {
			return
		}
		fmt.Fprintf(conn, "%s\n", strings.ToUpper(sc.Text()))
	}
}
```

```
hello -> HELLO
go net -> GO NET
```

`net.Listen("tcp", "127.0.0.1:0")` picks a free port, and `ln.Addr()` tells you which. Use it in tests.
Deadlines (`SetDeadline`, `SetReadDeadline`) are how network code avoids hanging forever. A read past
the deadline returns an error that satisfies `os.IsTimeout`, and its message ends in `i/o timeout`.

**TCP is a byte stream, not messages.** One `Write` of 100 bytes can arrive as two reads of 50 bytes.
This bug hides for a long time: on your own machine small writes usually arrive whole, so code that
treats one `Read` as one message works until it meets a real network or a bigger message. So every
protocol needs *framing*, a way to find where a message ends:

- Delimiters, such as one message per line (`\n`). Simple, human-readable and `nc`-friendly, but a
  payload can't contain the delimiter.
- A length prefix: a fixed-size length, then that many bytes. Binary-safe. Always cap the length you
  accept.

```go
// fragment
const maxFrame = 1 << 20 // refuse absurd lengths from a broken or hostile peer

func writeFrame(w io.Writer, payload []byte) error {
	if err := binary.Write(w, binary.BigEndian, uint32(len(payload))); err != nil {
		return err
	}
	_, err := w.Write(payload)
	return err
}

func readFrame(r io.Reader) ([]byte, error) {
	var n uint32
	if err := binary.Read(r, binary.BigEndian, &n); err != nil {
		return nil, err
	}
	if n > maxFrame {
		return nil, fmt.Errorf("frame of %d bytes exceeds limit", n)
	}
	buf := make([]byte, n)
	_, err := io.ReadFull(r, buf) // ReadFull: a plain Read may return fewer bytes
	return buf, err
}
```

Two frames written to a buffer begin `00 00 00 0f 53 45 54 20`, which is the length 15 followed by
`"SET "`. Protocol design checklist: framing, a version or magic byte, a way to report errors, limits on
every size, timeouts on both sides, and what happens when the peer disappears halfway through.

**UDP** (`net.ListenPacket("udp", addr)`, `ReadFrom`, `WriteTo`) sends independent datagrams. There is
no connection, no ordering, no retransmission, and each datagram should fit one packet (about 1,400
bytes is safe). Use it where late data is useless, as in metrics, DNS and games, and add sequence numbers
if order matters.

## 3. Writing HTTP services: routing, middleware, handlers

A real service is more than one handler. It routes many paths, applies the same checks to every
request, and has to stay testable as it grows. Since Go 1.22 the standard `ServeMux` does the routing
most services need, and a few habits keep the rest manageable.

**Routing (Go 1.22+).** `http.ServeMux` patterns take an optional method, a host, and wildcards:

```go
// fragment
mux := http.NewServeMux()
mux.HandleFunc("GET /items/{id}", s.get)            // r.PathValue("id")
mux.HandleFunc("PUT /items/{id}", s.put)
mux.HandleFunc("GET /items/new", s.newForm)          // more specific: beats {id}
mux.HandleFunc("GET /files/{path...}", s.file)       // the rest of the path
mux.HandleFunc("GET /{$}", s.home)                   // exactly "/", not every path
```

| Request | Result |
|---------|--------|
| `GET /items/7` (missing) | 404 from the handler |
| `PUT /items/7` then `GET /items/7` | 204, then 200 `{"id":"7","value":"blue"}` |
| `POST /items/7` | 405 Method Not Allowed, with `Allow: GET, HEAD, PUT` |
| `GET /items/new` | the `new` handler, because the most specific pattern wins |
| `GET /files/css/app.css` | `PathValue("path")` is `css/app.css` |
| `GET /nope` | 404 page not found |

`GET` patterns also answer `HEAD`. A pattern ending in `/` matches every path below it, and
`GET /static` then redirects to `/static/`. Two patterns that match the same requests panic at start-up
(`... conflicts with pattern ...`), so routing mistakes surface immediately. You rarely need a
third-party router now. The pattern people most often get wrong is the home page: `"/"` or `"GET /"`
ends in a slash, so it matches every path and quietly answers requests that should be 404s. Use
`"GET /{$}"` for the root alone.

**Handlers that are easy to test** (Mat Ryer's shape). Dependencies go in a struct or a constructor,
never in globals. Handlers decode, call the domain code, and encode. One helper writes all JSON:

```go
// fragment
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json") // headers before WriteHeader
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
```

Limit request bodies with `http.MaxBytesReader(w, r.Body, n)`. `WriteHeader` can be called once; a second
call logs `http: superfluous response.WriteHeader call`. Order matters inside `writeJSON` for the same
reason: a header set after `WriteHeader`, or after the first `Write` (which calls it for you), is
dropped without any error.

**Middleware** is a function from handler to handler. It's how you apply one rule to every route
without repeating it in each handler. It wraps the mux to add logging, panic recovery, request IDs,
auth (unit 13) and so on:

```go
// fragment
func recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				http.Error(w, "internal error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

handler := recoverPanics(logRequests(logger, mux)) // outermost runs first
```

To log the status code, wrap the `ResponseWriter` in a struct that embeds it and overrides
`WriteHeader`. The logging middleware printed `level=INFO msg=request method=POST path=/items/7 status=405`.

**Test through the real router** with `httptest.NewServer(newServer(...))`, so patterns and middleware
are tested too. A test that calls a handler function directly would miss a wrong pattern or a missing
middleware. `t.Context()` gives each request a context that is cancelled when the test ends:

```go
// fragment
srv := httptest.NewServer(newServer(slog.New(slog.DiscardHandler), &store{items: map[string]string{}}))
defer srv.Close()
req, _ := http.NewRequestWithContext(t.Context(), http.MethodPut, srv.URL+"/items/7", strings.NewReader("blue"))
resp, err := srv.Client().Do(req)
```

**Production servers** set timeouts. `http.ListenAndServe` has none, so a slow client can hold a
connection open forever:

```go
// fragment
srv := &http.Server{
	Addr:              ":8080",
	Handler:           handler,
	ReadHeaderTimeout: 5 * time.Second,
	ReadTimeout:       10 * time.Second,
	WriteTimeout:      10 * time.Second,
	IdleTimeout:       60 * time.Second,
}
log.Fatal(srv.ListenAndServe())
```

Unit 13's section on hardening explains which timeout covers which part of a request. Graceful
shutdown, configuration, validation and auth come in unit 13 too. For browser-facing forms, Go 1.25's
`http.CrossOriginProtection` rejects cross-site POSTs (CSRF) without tokens.

## 4. Web apps: templates, WebSockets, CLIs

Not every service speaks only JSON. Admin pages and internal tools render HTML, live pages need the
server to push messages, and most services ship with a command-line tool beside them. Go covers all
three with small pieces that are safe by default once you know which piece to pick.

**html/template** renders HTML and escapes every value for the place it lands: HTML text, an attribute,
a URL or JavaScript. Use `text/template` only for non-HTML output. The two packages have the same API,
so an editor's auto-import can add either one: check the import line of every web template, because
the wrong one is a security bug that compiles. Templates live in files and are embedded into the
binary with `//go:embed` (unit 9):

```
{{define "layout"}}<h1>{{.Title}}</h1>
{{block "content" .}}nothing here{{end}}{{end}}

{{define "content"}}<ul>
{{- range .Items}}
  <li><a href="/items/{{.ID}}">{{.Name}}</a>{{if .Sold}} (sold){{end}}</li>
{{- else}}
  <li>no items</li>
{{- end}}
</ul>{{end}}
```

```go
// fragment
//go:embed templates/*.html
var files embed.FS

page := template.Must(template.ParseFS(files, "templates/*.html")) // parse once, at start-up
page.ExecuteTemplate(w, "layout", data)
```

With the title `Stock & <prices>` and an item named `<script>alert("x")</script>` whose ID is `a b`:

```
<h1>Stock &amp; &lt;prices&gt;</h1>
<ul>
  <li><a href="/items/7">Lamp</a></li>
  <li><a href="/items/a%20b">&lt;script&gt;alert(&#34;x&#34;)&lt;/script&gt;</a> (sold)</li>
</ul>
```

The ID was URL-escaped (`%20`) and the name HTML-escaped. That is context-aware escaping, and it's why you
never build HTML with `fmt.Sprintf`. `{{- ` and ` -}}` trim whitespace. A misspelt field fails at run
time (`can't evaluate field Nmae in type main.Page`), so test every template. Execute into a
`bytes.Buffer` first if you want to return a clean 500 rather than half a page.

**WebSockets** give a browser and a server a two-way message channel over one HTTP connection. The
standard library has no WebSocket package. Use `github.com/coder/websocket` (context-aware, maintained):

```go
// fragment
func echo(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil) // upgrades the HTTP connection
	if err != nil {
		return
	}
	defer conn.CloseNow()
	for {
		typ, msg, err := conn.Read(r.Context())
		if err != nil {
			return // client went away
		}
		conn.Write(r.Context(), typ, []byte(strings.ToUpper(string(msg))))
	}
}
```

A Go client calls `websocket.Dial(ctx, "ws://host/path", nil)`. The test printed `hello -> HELLO`. For
broadcasting to many clients, keep one goroutine per connection writing from its own channel (a *hub*),
so a slow client can't block the others. Drop clients whose channel is full. A hub is a long-lived
goroutine, so give it a way to stop (a context or a `Close` method), or it outlives every test that
starts one.

**Command-line tools** use the `flag` package. Put the work in `run(args, stdout) error` so tests can
call it, and keep `main` to parsing the result and exiting. It's the `run` shape from unit 5 with a
`FlagSet` of its own: `flag.ContinueOnError` makes `Parse` return the error instead of exiting, so a
test can check it:

```go
// fragment
func run(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("repeat", flag.ContinueOnError)
	n := fs.Int("n", 1, "how many times")
	upper := fs.Bool("upper", false, "shout")
	if err := fs.Parse(args); err != nil {
		return err // flag has already printed the error and the usage
	}
	text := strings.Join(fs.Args(), " ") // what is left after the flags
	...
}
```

```
$ repeat -n 2 -upper hi there
HI THERE
HI THERE
$ repeat hi -n 2          # flags stop at the first non-flag argument
hi -n 2
$ repeat -x
flag provided but not defined: -x
Usage of repeat:
  -n int
    	how many times (default 1)
```

Subcommands (`kv get`, `kv set`) are one `FlagSet` per subcommand, chosen by `args[0]`. Exit with status 0
for success, 1 for a failure, and 2 for bad usage. Cobra (unit 16) adds nested commands and shell
completion when a tool outgrows `flag`.

## Key points

- Give every `http.Client` a timeout, pass a context, `defer resp.Body.Close()`, and check `StatusCode` yourself.
- Handlers run concurrently. Shared state needs a lock, and dependencies are injected, not global.
- ServeMux patterns: `"METHOD /path/{name}"`, `{rest...}`, `{$}`. The most specific pattern wins. Conflicts panic at start-up. Wrong methods get 405 with `Allow`.
- Middleware is `func(http.Handler) http.Handler`, and the outermost one runs first.
- Test HTTP code with `httptest.NewServer` (through the real router) and `httptest.NewRecorder`.
- TCP is a stream: design framing (lines or length prefixes), cap sizes, set deadlines. UDP is fire-and-forget datagrams.
- `html/template` escapes by context. Parse once, embed the files, and test that every template executes.
- CLIs: `run(args, stdout) error` plus `flag.NewFlagSet`, with exit codes 0, 1 and 2.

## If you get stuck

| What you see | What it usually means | Where to look |
|--------------|-----------------------|---------------|
| `dial tcp 127.0.0.1:9000: connect: connection refused` | Nothing listens on that port: the server isn't running yet, crashed at start-up, or listens on another address. Start it first and check the address it logs. | Section 2 |
| `listen tcp :8080: bind: address already in use` | An earlier run still holds the port, often one started with `&` or left in another terminal. Stop it or pick another port. In tests, listen on `127.0.0.1:0`. | Section 2 |
| `context deadline exceeded (Client.Timeout exceeded while awaiting headers)` | The client's timeout fired before the server answered: the server is slow or stuck, or the handler never writes a response. | Section 1, The client |
| `socket: too many open files` after many requests | Response bodies aren't closed, so every request keeps its connection. Put `defer resp.Body.Close()` right after the error check. | Section 1, The client |
| `WARNING: DATA RACE` under `-race`, or `fatal error: concurrent map writes` | Two handler goroutines touched the same map or counter. Guard it with a mutex, or let one goroutine own it. | Section 1; unit 8 |
| `panic: pattern "GET /items/{name}" … conflicts with pattern "GET /items/{id}"` | Two routes match the same requests. The panic names the file and line of both registrations. | Section 3, Routing |
| Unknown paths get your home page instead of a 404 | The home page is registered as `"/"` or `"GET /"`, which matches every path. Use `"GET /{$}"`. | Section 3, Routing |
| `httptest.Server blocked in Close after 5 seconds, waiting for connections` | A handler is still running when the test ends: blocked on a channel or a lock, or waiting without watching `r.Context()`. | Section 3, Test through the real router |

Still stuck? Reread the section the table points to, then try the matching reading above. In the VS
Code panel, `/hint` followed by the task name gives you one hint at a time, never the answer.

## Check yourself

1. `resp, err := client.Do(req)` returns `err == nil` and `resp.StatusCode == 503`. What must your code still do?
2. A server reads requests with `conn.Read(buf)` and assumes each call returns exactly one client message. When does that break, and how do you fix it?
3. You register `"GET /users/{id}"` and `"GET /users/me"`. Which handles `GET /users/me`, and what happens with `DELETE /users/me`?
4. Why is `http.ListenAndServe(":8080", h)` not enough for a public server?
5. A user's display name is `<img src=x onerror=alert(1)>`. What does `html/template` output for `{{.Name}}` in a `<p>`, and what would `text/template` output?
6. Why does a CLI put its logic in `run(args []string, stdout io.Writer) error` rather than in `main`?

<details><summary>Answers</summary>

1. Close the body and treat the status as a failure: return an error that includes `resp.Status`, maybe retry later. `Do` errors only on transport failures (DNS, refused connection, timeout). (Section 1, The client.)
2. TCP may split or merge writes, so one `Read` can return half a message or two messages. Frame the protocol (newline-delimited with `bufio.Scanner`, or a length prefix read with `io.ReadFull`). (Section 2, TCP is a byte stream.)
3. `/users/me` is more specific, so it wins. `DELETE /users/me` gets 405 Method Not Allowed with `Allow: GET, HEAD`. (Section 3, Routing.)
4. It sets no timeouts, so slow or idle clients can hold connections and goroutines forever. Use an `http.Server` with `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout` and `IdleTimeout`, plus graceful shutdown (unit 13). (Section 3, Production servers.)
5. `&lt;img src=x onerror=alert(1)&gt;`, which displays as text. `text/template` would emit the tag unchanged, so the script would run (XSS). (Section 4, html/template.)
6. Tests can call `run` with any arguments and a `bytes.Buffer`, and check the output and error without starting a process or calling `os.Exit`. (Section 4, Command-line tools.)

</details>
