# Unit 12 · The Data Layer: practice

> Notes: [NOTES.md](NOTES.md) · Setup: Docker (installed). Write `12-data-layer/compose.yaml` from the
> notes once, and every task in this unit uses it. Installed tools: `sqlc`, `psql`, `redis-cli`.

```
docker compose -f 12-data-layer/compose.yaml up -d --wait     # Postgres 18 on 55432, Redis 8 on 56379
export DATABASE_URL=postgres://dev:dev@127.0.0.1:55432/shop
export TEST_DATABASE_URL=$DATABASE_URL TEST_REDIS_ADDR=127.0.0.1:56379
go get github.com/jackc/pgx/v5 github.com/pressly/goose/v3 github.com/redis/go-redis/v9   # from the workbook root
docker compose -f 12-data-layer/compose.yaml down -v           # when you're done: removes the data too
```

**How tests reach the databases.** Tests read `TEST_DATABASE_URL` and `TEST_REDIS_ADDR`, and call
`t.Skip` when they're unset, so `go test ./...` still works without Docker. The marker starts the compose
file and sets both variables, so skipped tests count as missing. Each Postgres test runs in its own schema
(the `newTestPool` helper from the notes). Each Redis test uses its own key prefix and deletes its keys in
`t.Cleanup`.

## 1. Predict → `answers.md`

- **P1.** `db, err := sql.Open("pgx", "postgres://nobody@127.0.0.1:1/x")`. Is `err` nil? What does `db.PingContext(ctx)` return?
- **P2.** A `QueryRow(...).Scan(&s)` matches no row. What is the error text with `database/sql`, and with pgx native? Is `errors.Is(err, sql.ErrNoRows)` true for the pgx one?
- **P3.** `SELECT NULL::text` scanned into a `var s string`. Exact error?
- **P4.** `INSERT` of an existing value into a `UNIQUE` column. Which SQLSTATE code does `*pgconn.PgError` carry?
- **P5.** Inside `pgx.BeginFunc`, two `UPDATE`s succeed, then the function returns `errors.New("stop")`. Are the updates visible afterwards?
- **P6.** go-redis `rdb.Get(ctx, "missing").Result()`. What is `err.Error()`, and which sentinel does it match?

## 2. Break it → `_break/<name>/main.go`

| Name | Make this happen |
|------|------------------|
| `sql-injection` | Build `SELECT count(*) FROM products WHERE sku = '%s'` with `fmt.Sprintf` and the input `x' OR '1'='1`. Paste the count, then the safe version's count |
| `rows-leak` | `SetMaxOpenConns(1)`, run a `QueryContext` and never close its rows, then run a `QueryRowContext` with a 500 ms timeout |
| `scan-null` | Scan a NULL column into a `string` |
| `wrong-placeholder` | Use `?` instead of `$1` in a Postgres query |
| `broken-migration` | A goose migration with `CREAT TABLE`. Run it in a throwaway schema (`?search_path=scratch` in the URL) and paste goose's error |
| `redis-down` | `Ping` a go-redis client pointed at `127.0.0.1:1` |

## 3. Build (marked)

### d1-notes-sql: database/sql by hand

Folder: `12-data-layer/d1-notes-sql/`

A note-taking CLI on `database/sql` with the pgx driver (`_ "github.com/jackc/pgx/v5/stdlib"`). There's no
sqlc yet: write every query yourself.

```
$ go run ./12-data-layer/d1-notes-sql add "buy milk"
added note 1
$ go run ./12-data-layer/d1-notes-sql add "call Rob"
added note 2
$ go run ./12-data-layer/d1-notes-sql done 1
$ go run ./12-data-layer/d1-notes-sql list
[x] 1  buy milk
[ ] 2  call Rob
$ go run ./12-data-layer/d1-notes-sql done 9
notes: no note 9                          (standard error, exit status 1)
```

The table is `notes (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, body text NOT NULL CHECK (body <> ''), done_at timestamptz, created_at timestamptz NOT NULL DEFAULT now())`, created by the program if it's missing.

**Done when:**
- [ ] One `*sql.DB` for the whole run, bounded with `SetMaxOpenConns`, checked with `PingContext`. Every call uses a context with a timeout.
- [ ] Every value is passed as a parameter. `done_at` is scanned into `sql.NullTime` (or `*time.Time`). `rows.Close` and `rows.Err` are handled.
- [ ] `done` on a missing ID maps "0 rows affected" to an `ErrNotFound` that the CLI prints as `no note N`.
- [ ] Tests against Postgres (a schema per test) cover add, list order, done, done on a missing note, and an empty body rejected by the `CHECK`.

**Explain** (comment at the top of main.go): `sql.Open` succeeded but `list` failed with "connection refused". Why didn't `Open` fail, and where in your code does the first real connection happen?

### d2-migrate-sqlc: goose and sqlc

Folder: `12-data-layer/d2-migrate-sqlc/`

Rebuild d1 on proper foundations:

1. `migrations/00001_create_notes.sql` (the same table, but with `id uuid PRIMARY KEY DEFAULT uuidv7()` and an `updated_at`) and `00002_add_tags.sql` (a `tags` table and a `note_tags` join table with foreign keys, a composite primary key, and an index on the foreign key that isn't first in it). Both have working `Down` sections.
2. `queries/notes.sql` and `sqlc.yaml` (pgx/v5, with the `uuid` and `time` overrides). Commit the generated `store/` package.
3. Migrations are embedded and applied at start-up with `goose.NewProvider`. The CLI gains `tag ID NAME` and `list -tag NAME`.

**Done when:**
- [ ] No hand-written SQL in Go files: every query comes from sqlc. `sqlc diff` prints nothing.
- [ ] A test migrates up, down to 0 (`p.DownTo(ctx, 0)`) and up again on a fresh schema without errors.
- [ ] Tests cover tagging, listing by tag, tagging a missing note (a foreign-key violation, `23503`, mapped to `ErrNotFound`) and adding the same tag twice (no duplicate rows).
- [ ] `go test -race` passes with the compose services running.

**Explain:** What would go wrong if you edited `00001_create_notes.sql` after it had already run on a teammate's database, instead of adding `00003_…`?

### d3-cache-aside: Redis in front of something slow

Folder: `12-data-layer/d3-cache-aside/`

A `RateSource` interface with `Rate(ctx, from, to string) (float64, error)`. The slow implementation sleeps
200 ms and returns fixed rates (`USD→ZAR 18.2`, `USD→EUR 0.92`, the inverses, and `ErrUnknownPair`
otherwise). Wrap it in `CachedRates`, which implements the same interface:

- Cache-aside in Redis under `rates:v1:FROM:TO`, with a TTL from the constructor.
- `Invalidate(ctx, from, to)` deletes the key.
- Unknown pairs are cached too, for a short time (*negative caching*), so a flood of bad requests doesn't hit the source.
- Concurrent misses for the same pair make **one** source call (`golang.org/x/sync/singleflight`).
- If Redis is unreachable, calls go straight to the source and still succeed.

**Done when:**
- [ ] Tests use a counting fake source: a miss then a hit makes 1 call; invalidate makes the next call a miss; 50 goroutines asking for an uncached pair make 1 call; an unknown pair twice makes 1 call.
- [ ] A test with the client pointed at `127.0.0.1:1` still gets correct rates, with Redis timeouts short enough that it finishes in under a second.
- [ ] The TTL is checked with `rdb.TTL` in a test, and every key the tests create is deleted afterwards.
- [ ] `go test -race` passes.

**Explain:** Why does negative caching need a shorter TTL than normal caching?

### lab9-databases: an inventory data layer (GO7 Lab 9)

Folder: `12-data-layer/lab9-databases/` with `migrations/`, `queries/`, `sqlc.yaml`, `store/` (generated),
`inventory/` (domain types, the `Repository` interface, `Service`), `postgres/` (the repository on sqlc),
`cache/` (a Redis decorator), and `cmd/inventory/` (the CLI).

```
$ go run ./12-data-layer/lab9-databases/cmd/inventory migrate
$ go run ./12-data-layer/lab9-databases/cmd/inventory add -sku LAMP-1 -name Lamp -price 25.00 -stock 3
$ go run ./12-data-layer/lab9-databases/cmd/inventory order -customer ada LAMP-1:2
$ go run ./12-data-layer/lab9-databases/cmd/inventory get LAMP-1
LAMP-1  Lamp  25.00  stock 1
$ go run ./12-data-layer/lab9-databases/cmd/inventory order -customer rob LAMP-1:5
inventory: order: LAMP-1: out of stock     (standard error, exit status 1)
```

Requirements:

- **Schema** (goose): `products`, `orders` and `order_items` as in the notes, with UUIDv7 keys, `created_at`/`updated_at` defaults, `CHECK`s on money and stock, foreign keys, and an index on every foreign key.
- **Repository** (`inventory.Repository`): `CreateProduct`, `ProductBySKU`, `ListProducts(ctx, afterSKU string, limit int)` (cursor pagination by SKU, default 20, maximum 100), and `PlaceOrder(ctx, customer, lines) (OrderID, error)`. Errors are domain errors: `ErrNotFound`, `ErrDuplicateSKU`, `ErrOutOfStock`, `ErrInvalid`.
- **Postgres implementation** on sqlc and `pgxpool`. `PlaceOrder` is one transaction, stock changes atomically in SQL, and SQLSTATE codes are mapped to the domain errors.
- **Cache decorator** (`cache.Repository`) wraps any `inventory.Repository`: `ProductBySKU` is cache-aside with a 5-minute TTL, `PlaceOrder` invalidates every SKU it touched after it succeeds, and other methods pass straight through.
- **CLI**: `migrate`, `add`, `get`, `list [-after SKU] [-limit N]`, `order -customer NAME SKU:QTY...`. Prices are typed as decimals and stored as cents, and `-price 0.1` stores 10.

**Done when:**
- [ ] Postgres tests (a schema per test) cover: a duplicate SKU, `ErrNotFound`, paging through 250 products in 100-item pages with no gaps or repeats, an order rolled back when one line is out of stock, and 10 goroutines racing for the last item with exactly one winner.
- [ ] Cache tests use the decorator over a counting fake repository plus real Redis: hit, miss, invalidation after `PlaceOrder`, and pass-through when Redis is down.
- [ ] `Service` tests use a fake repository only (no Docker): input validation (empty SKU, negative price, quantity ≤ 0) returns `ErrInvalid` before the repository is called.
- [ ] No pgx or Redis import outside `postgres/` and `cache/`. `sqlc diff` is clean. `go test -race ./12-data-layer/lab9-databases/...` passes with the compose services running. `gofmt`, `go vet` and `staticcheck` are clean.

**Explain:** Your cache decorator and your Postgres repository implement the same interface. What does that buy you in `main`, and in the tests?
