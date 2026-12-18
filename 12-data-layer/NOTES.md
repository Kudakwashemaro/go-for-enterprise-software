# Unit 12 · The Data Layer

> After this unit you can talk to PostgreSQL from Go with `database/sql` and pgx, generate type-safe
> queries with sqlc, version your schema with goose migrations, keep data correct with transactions,
> hide storage behind a repository, and put Redis in front of it as a cache.

| | |
|-|-|
| **GO7 topics** | database/sql fundamentals · Postgres with pgx, sqlc and migrations · Transactions, repositories and caching with Redis |
| **Practice** | [README.md](README.md): 3 drills, Lab 9 |

## Before you start

This unit builds on ideas you already have. The repository is an interface defined where it's used
([unit 4](../04-methods-interfaces/NOTES.md#3-interfaces-in-detail)). `ErrNotFound` and friends are
the sentinel and typed errors of [unit 5](../05-errors-packages-modules/NOTES.md#1-error-handling).
Fakes and `t.Skip` come from unit 6, section 3, and every query takes a
[context from unit 7](../07-concurrency-1/NOTES.md#4-context). The races of
[unit 8](../08-concurrency-2/NOTES.md#3-concurrency-gotchas-and-the-race-detector) come back as lost
updates, which a mutex in Go can't prevent once two processes share one database.

What's hard here is that there are now three moving parts: your Go code, the database, and the
containers that run it. When something fails, first work out which one. `connection refused` means a
container isn't up, a missing table means a migration hasn't run, and a wrong answer with no error is
usually your Go code. It's worth the effort: almost every service you'll work on stores data, and the
habits here (parameters, short transactions, constraints in the schema) prevent the bugs that cost
real money.

A way through:

1. Watch the ★ videos.
2. Start the services from the setup below before you read on, and check they answer:
   `docker compose ps`, run next to your `compose.yaml`, shows Postgres as healthy, and
   `psql "$DATABASE_URL" -c 'select 1'` prints one row.
3. Read the notes with `psql` open beside them, and run the queries yourself.
4. Answer Check yourself, then start the [practice](README.md). Run tests with `-v` the first few
   times, so you can see that they ran rather than skipped.

## Watch

| | Video | Who | Length |
|-|-------|-----|--------|
| ★ | [Building Database Applications with database/sql](https://www.youtube.com/watch?v=m879N2rzn2g) | Baron Schwartz | 37:14 |
| ★ | [PostgreSQL with PGX in Go](https://www.youtube.com/watch?v=LSFCmSQc5R8) | codeHeim | 10:55 |
| ★ | [SQLc is the perfect tool for those who don't like ORMs](https://www.youtube.com/watch?v=VX6KzpjaPp8) | Dreams of Code | 28:11 |
| | [Go Database Migrations with Goose and PostgreSQL](https://www.youtube.com/watch?v=fA8QK69zwlw) | BugBytes | 21:29 |
| | [Beginner's Guide to Redis with Go](https://www.youtube.com/watch?v=1C3Ym_JjkMw) | TutorialEdge | 11:27 |

## Read

- [Tutorial: Accessing a relational database](https://go.dev/doc/tutorial/database-access): `database/sql` end to end, in one sitting.
- [Accessing relational databases](https://go.dev/doc/database/): the official guide. Read [Executing transactions](https://go.dev/doc/database/execute-transactions) and [Avoiding SQL injection risk](https://go.dev/doc/database/sql-injection) in full.
- [pgx v5](https://pkg.go.dev/github.com/jackc/pgx/v5): the package overview explains the pool, `CollectRows` and the type mapping.
- [sqlc documentation](https://docs.sqlc.dev/): the PostgreSQL + pgx tutorial and the configuration reference.
- [goose documentation](https://pressly.github.io/goose/): SQL migrations, the `-s` flag for sequential numbers, embedding migrations.
- [go-redis guide](https://redis.io/docs/latest/develop/clients/go/): connecting, pipelines, the connection pool.
- [Testcontainers for Go](https://golang.testcontainers.org/): an alternative to docker compose for tests that need a database.

**Setup for this unit.** Every example runs against containers. Put this `compose.yaml` in your task
folder, then run `docker compose up -d`:

```yaml
services:
  postgres:
    image: postgres:18-alpine # 18 has uuidv7(); with 17, generate IDs in Go with uuid.NewV7()
    environment: { POSTGRES_USER: dev, POSTGRES_PASSWORD: dev, POSTGRES_DB: shop }
    ports: ["127.0.0.1:55432:5432"]
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U dev -d shop"]
      interval: 2s
      retries: 15
  redis:
    image: redis:8-alpine
    ports: ["127.0.0.1:56379:6379"]
```

`export DATABASE_URL=postgres://dev:dev@127.0.0.1:55432/shop`, then `psql "$DATABASE_URL"` to look around.
`docker compose down -v` deletes everything. An exported variable lives only in the terminal where you
typed it, so a new terminal needs the `export` again. The host ports, 55432 and 56379, stay clear of
a Postgres or Redis you may already run on the usual 5432 and 6379.

## 1. database/sql fundamentals

Every Go program that talks to a SQL database goes through `database/sql` or something built like it,
so its rules about connections and rows apply to the rest of this unit. Most data-layer bugs in Go
come from three things covered here: connections that are never given back, NULLs, and SQL built from
strings.

`database/sql` is the standard interface to SQL databases. A *driver* registers itself under a name. For
PostgreSQL, use pgx's driver (`_ "github.com/jackc/pgx/v5/stdlib"`, name `"pgx"`). The key facts:

- `sql.Open` checks its arguments and **doesn't connect**. `*sql.DB` is a pool of connections, safe for
  concurrent use, so make one at start-up and share it. `PingContext` makes the first real connection.
- Use the `...Context` methods everywhere, so a cancelled request also cancels its query.
- Placeholders are `$1, $2` in PostgreSQL (`?` in MySQL and SQLite). **Never** build SQL with `fmt.Sprintf`
  from input. A parameter is sent separately from the SQL text, so it can't change the query.

```go
// fragment: db, err := sql.Open("pgx", os.Getenv("DATABASE_URL")); ctx has a 5 s timeout
var price int64
var note sql.NullString // the column may be NULL
err = db.QueryRowContext(ctx, `SELECT price_cents, note FROM products WHERE name = $1`, "desk").Scan(&price, &note)
fmt.Println("desk:", price, note.Valid, err)

err = db.QueryRowContext(ctx, `SELECT price_cents FROM products WHERE name = $1`, "sofa").Scan(&price)
fmt.Println("sofa:", errors.Is(err, sql.ErrNoRows))

rows, err := db.QueryContext(ctx, `SELECT name, price_cents FROM products WHERE price_cents < $1 ORDER BY name`, 5000)
if err != nil {
	log.Fatal(err)
}
defer rows.Close() // returns the connection to the pool
for rows.Next() {
	var name string
	if err := rows.Scan(&name, &price); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("  %-5s %6.2f\n", name, float64(price)/100)
}
if err := rows.Err(); err != nil { // an error that ended the loop early
	log.Fatal(err)
}
```

```
desk: 12000 false <nil>
sofa: true
  lamp   25.00
  pen     1.50
bad insert: ERROR: new row for relation "products" violates check constraint "products_price_cents_check" (SQLSTATE 23514)
```

The rules that prevent most bugs:

| Do | Because |
|----|---------|
| `defer rows.Close()` right after the error check | an open `Rows` holds a connection. Leak enough and the next query waits forever, or until its context times out |
| check `rows.Err()` after the loop | `Next` returns false on errors too |
| handle `sql.ErrNoRows` with `errors.Is` | a missing row is normal. Map it to your own `ErrNotFound` |
| scan nullable columns into `sql.NullString`, `sql.Null[T]` or a pointer | scanning NULL into a `string` fails: `converting NULL to string is unsupported` |
| set `SetMaxOpenConns`, `SetMaxIdleConns`, `SetConnMaxIdleTime` | the default pool is unbounded, and the database is not |
| store money as integer cents (`bigint`) | `float64` can't represent 0.10 exactly |

The first row deserves a second look, because a leak doesn't fail where it happens. It fails later, in
some other query that waits for a free connection and gives up with `context deadline exceeded`. When
you see that error on a query that should be instant, look for a `QueryContext` without its
`defer rows.Close()`.

Let the database enforce integrity with `NOT NULL`, `UNIQUE`, `CHECK` and foreign keys. The bad insert
above was stopped by a `CHECK (price_cents >= 0)`, not by Go code.

## 2. Postgres with pgx, sqlc and migrations

`database/sql` works with any database, but at work a team usually picks one and uses it fully. This
section covers three tools that Go teams on PostgreSQL commonly use together: pgx for the connection,
goose so that every copy of the database has the same schema, and sqlc so that a mistake in your SQL
fails when you generate code instead of in production.

**pgx native.** For PostgreSQL-only code, pgx's own API is faster and understands more Postgres types
(arrays, `jsonb`, `uuid`, `COPY`, `LISTEN/NOTIFY`). Its pool is `pgxpool.Pool`, and `CollectRows` maps
rows to structs:

```go
// fragment
type Product struct {
	SKU        string `db:"sku"`
	PriceCents int64  `db:"price_cents"`
	Stock      int32  `db:"stock"`
}

pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL")) // safe for concurrent use
rows, _ := pool.Query(ctx, `SELECT sku, price_cents, stock FROM products WHERE price_cents > $1 ORDER BY sku`, 1000)
products, err := pgx.CollectRows(rows, pgx.RowToStructByName[Product]) // closes rows, returns any error
```

```
[{SKU:DESK-1 PriceCents:12000 Stock:0} {SKU:LAMP-1 PriceCents:2500 Stock:1}] <nil>
```

`pgx.ErrNoRows` also matches `errors.Is(err, sql.ErrNoRows)`, so one check works for both APIs.

**Migrations with goose.** A schema change is a numbered SQL file with an `Up` and a `Down` section,
committed with the code that needs it:

```sql
-- +goose Up
CREATE TABLE products (
    id          uuid PRIMARY KEY DEFAULT uuidv7(),
    sku         text NOT NULL UNIQUE,
    name        text NOT NULL,
    price_cents bigint NOT NULL CHECK (price_cents >= 0),
    stock       integer NOT NULL DEFAULT 0 CHECK (stock >= 0),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE products;
```

UUIDv7 keys sort by creation time, which keeps indexes compact, and they don't reveal how many rows
exist. Go 1.27's new `uuid` package (`uuid.NewV7()`) makes the same IDs in Go. goose records what ran in
a `goose_db_version` table. Two ways to run it:

```
go get -tool github.com/pressly/goose/v3/cmd/goose   # once; the first build takes a few minutes
go tool goose -dir migrations postgres "$DATABASE_URL" status
go tool goose -dir migrations -s create add_tags sql   # -s: 00003_add_tags.sql, not a timestamp
```

Or embed the files and migrate at start-up, which is what services do:

```go
// fragment
//go:embed migrations/*.sql
var migrations embed.FS

dir, _ := fs.Sub(migrations, "migrations")
db := stdlib.OpenDBFromPool(pool) // goose speaks database/sql
p, err := goose.NewProvider(goose.DialectPostgres, db, dir)
results, err := p.Up(ctx)
```

```
migrated: OK    up 00001_create_products.sql (9.53ms)
migrated: OK    up 00002_create_orders.sql (12.89ms)
```

`fs.Sub` matters here. Without it, the embedded files sit under `migrations/`, goose looks for them at
the top of the tree, and `NewProvider` fails with `no migrations found`.

Never edit a migration that has run anywhere else. Add a new one. Test that every `Down` works by running
Up, Down to 0 and Up again in CI.

**sqlc: write SQL, get Go.** Instead of an ORM, you write queries in `.sql` files, and sqlc checks them
against your schema (the goose migrations) and generates typed Go functions:

```sql
-- name: GetProductBySKU :one
SELECT id, sku, name, price_cents, stock
FROM products
WHERE sku = $1;

-- name: TakeStock :one
UPDATE products
SET stock = stock - sqlc.arg(quantity), updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING stock;
```

```yaml
# sqlc.yaml
version: "2"
sql:
  - engine: postgresql
    schema: migrations
    queries: queries
    gen:
      go:
        package: store
        out: store
        sql_package: pgx/v5
        overrides:
          - { db_type: uuid, go_type: { import: uuid, type: UUID } } # Go 1.27's uuid package
          - { db_type: timestamptz, go_type: { import: time, type: Time } }
```

`sqlc generate` writes `store/` (never edit it), including:

```go
// fragment: generated
func (q *Queries) GetProductBySKU(ctx context.Context, sku string) (GetProductBySKURow, error)
func (q *Queries) TakeStock(ctx context.Context, arg TakeStockParams) (int32, error)
func (q *Queries) WithTx(tx pgx.Tx) *Queries
```

A typo in a column name is now a `sqlc generate` error, not a production 500: sqlc prints the file,
line and column, followed by `column "bdy" does not exist`. Work in that order: change a migration,
run `sqlc generate`, then write the Go that calls the new function. `store.New(db)` accepts
anything with `Exec`, `Query` and `QueryRow` (the generated `DBTX` interface), so the same queries run on
a pool or inside a transaction. Run `sqlc diff` in CI to catch generated code that wasn't regenerated.

## 3. Transactions, repositories and caching with Redis

Correct single queries stop being enough once two requests change the same rows at the same moment,
or once a slow query runs on every page view. This section covers the three answers: transactions for
changes that must happen together, repositories so business code doesn't care where data lives, and
a cache for data that's read far more often than it changes.

**Transactions** make several statements all-or-nothing. With pgx, `pgx.BeginFunc` begins, runs your
function, and commits if it returns nil or rolls back if it returns an error (or panics):

```go
// fragment
// PlaceOrder takes stock and records the order in one transaction: all or nothing.
func PlaceOrder(ctx context.Context, pool *pgxpool.Pool, customer string, lines []Line) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := store.New(tx) // the sqlc queries, bound to this transaction
		var total int64
		for _, l := range lines {
			p, err := q.GetProductBySKU(ctx, l.SKU)
			if err != nil {
				return fmt.Errorf("product %s: %w", l.SKU, err)
			}
			if _, err := q.TakeStock(ctx, store.TakeStockParams{Quantity: l.Quantity, ID: p.ID}); err != nil {
				if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23514" {
					return fmt.Errorf("%s: %w", l.SKU, ErrOutOfStock) // the CHECK (stock >= 0) fired
				}
				return err
			}
			total += p.PriceCents * int64(l.Quantity)
		}
		// ... CreateOrder and AddOrderItem with q, as above
		return nil
	})
}
```

With lamp stock 3 and desk stock 1, `ada` orders 2 lamps and a desk. Then `rob` orders a lamp and a desk:

```
order 1: <nil>
order 2: DESK-1: out of stock
  DESK-1 stock 0
  LAMP-1 stock 1
orders: 1 <nil>
```

Rob's lamp was taken and then rolled back with the rest of his order. The patterns that matter:

- **Update atomically in SQL** (`SET stock = stock - $1`), and let a `CHECK` reject the impossible. A Go-side
  read-modify-write (`SELECT stock`, subtract in Go, `UPDATE SET stock = $new`) loses updates under
  concurrency. A test with 10 goroutines buying the last item gets exactly one success with the SQL
  version.
- **Map database errors to domain errors** at the boundary: `23505` (unique violation) to
  `ErrDuplicateSKU`, `23514` (check) to `ErrOutOfStock`, no rows to `ErrNotFound`. `errors.AsType`
  (Go 1.26) extracts the `*pgconn.PgError`.
- **Keep transactions short.** No HTTP calls or user waits inside one, because they hold locks. Default
  isolation (READ COMMITTED) plus atomic updates is enough for most work. Use `SELECT … FOR UPDATE` to lock
  rows you'll change based on what you read. For stricter isolation, pass
  `pgx.TxOptions{IsoLevel: pgx.Serializable}` to `BeginTxFunc` and retry on error `40001`.

**Repositories.** Your business code shouldn't import pgx. Then its rules can be tested without
Docker, and the storage can change without touching them. Define what it needs as an interface in the
domain package, implement it with sqlc in a storage package, and inject it:

```go
// fragment: package inventory (the domain)
type Repository interface {
	ProductBySKU(ctx context.Context, sku string) (Product, error) // ErrNotFound
	PlaceOrder(ctx context.Context, customer string, lines []Line) (OrderID, error)
}

type Service struct{ repo Repository } // tests pass a fake; main passes the Postgres one
```

Test the Postgres implementation against a real database: mocks of SQL prove nothing. Give each test its
own schema, so tests can run in parallel and leave nothing behind. Pass `search_path` in the connection
string, run the migrations, and drop the schema in `t.Cleanup`. Test the services with a fake repository
(a map), with no database at all. One trap: `t.Context()` is already cancelled when cleanup functions
run, so use `context.Background()` for the `DROP SCHEMA`. Otherwise the drop fails with
`context canceled` and the schemas pile up.

Tests that need a database call `t.Skip` when `TEST_DATABASE_URL` is unset, so `go test ./...` still
works on a machine without Docker. The catch is that a package whose tests all skipped prints the same
`ok` line as one whose tests passed. Run with `-v` and look for `--- SKIP` before you trust a green run.

**Caching with Redis.** Redis is an in-memory key-value server. The usual pattern is **cache-aside**: read
the cache, on a miss load from the database and store the result with a TTL, and delete the key whenever
the data changes:

```go
// fragment: rdb := redis.NewClient(&redis.Options{Addr: "127.0.0.1:56379", PoolSize: 10})
func (c *Cache) Get(ctx context.Context, sku string) (Product, bool, error) {
	var p Product
	data, err := c.rdb.Get(ctx, "product:"+sku).Bytes()
	if err == nil {
		return p, true, json.Unmarshal(data, &p)
	}
	if !errors.Is(err, redis.Nil) { // redis.Nil means "no such key"; anything else is an outage
		log.Printf("cache unavailable: %v", err) // degrade: serve from the database
	}
	if p, err = c.load(ctx, sku); err != nil {
		return p, false, err
	}
	if data, err := json.Marshal(p); err == nil {
		c.rdb.Set(ctx, "product:"+sku, data, c.ttl)
	}
	return p, false, nil
}
```

```
{LAMP-1 2500} hit: false <nil>
{LAMP-1 2500} hit: true <nil>
{LAMP-1 2500} hit: true <nil>
database calls: 1 ttl about a minute: true
after invalidate, hit: false database calls: 2
pipelined: 3 commands, <nil>
```

Caching rules:

- Always set a TTL, so stale data heals itself even when an invalidation is missed.
- Invalidate (delete) after the database write commits, not before.
- A cache outage must not become a site outage. Log it, serve from the database, and keep timeouts short.
- Name keys with a prefix and a version (`product:v1:LAMP-1`), so a format change can't read old entries.
- Many requests missing the same key at once is a *stampede*. `golang.org/x/sync/singleflight` merges them into one load.
- `rdb.Pipeline()` sends many commands in one round trip. The client keeps a pool of connections (`PoolSize`), so share one `*redis.Client`.

Cache only what a measurement (unit 10) says is slow or hot. Every cache is a second copy of the truth
that can be wrong.

## Key points

- `sql.Open` doesn't connect. `*sql.DB` and `pgxpool.Pool` are long-lived, shared pools: pass contexts and bound the pool.
- Parameters (`$1`) for every value, always. `defer rows.Close()` and check `rows.Err()`. Treat no rows as a normal case.
- Let the schema enforce truth (NOT NULL, UNIQUE, CHECK, FK), use UUIDv7 keys, and add `created_at`/`updated_at` defaults.
- goose: numbered Up/Down SQL files, embedded and run at start-up. Never edit a migration that has shipped.
- sqlc turns checked SQL into typed Go. `WithTx` runs the same queries inside a transaction.
- `pgx.BeginFunc` gives all-or-nothing. Update atomically in SQL and translate SQLSTATE codes into domain errors.
- Repositories keep pgx out of business code. Test them against a real database with a schema per test.
- Cache-aside with TTL plus invalidation after commit. Degrade when Redis is down, and measure before caching.

## If you get stuck

| What you see | What it usually means | Where to look |
|--------------|-----------------------|---------------|
| `dial tcp 127.0.0.1:55432: connect: connection refused` (`:56379` for Redis) | The container isn't running or isn't ready yet. Start compose with `--wait`, then check `docker compose ps`. | The setup, under Read |
| The connection error names your own login and port 5432 instead of `dev` and 55432 | `DATABASE_URL` is empty in this terminal, so pgx fell back to its defaults. Export it again. | The setup, under Read |
| `docker compose up` fails because port 55432 or 56379 is already allocated | Another container, or an old copy of this one, holds the port. `docker ps` lists what's running; stop it, or change the host port in `compose.yaml` and in your URLs. | The setup, under Read |
| `go test` prints `ok`, yet nothing touched the database | The tests skipped because `TEST_DATABASE_URL` or `TEST_REDIS_ADDR` is unset. `go test -v` shows the `--- SKIP` lines. | Section 3, Repositories |
| A query fails because the table doesn't exist (SQLSTATE `42P01`) | The migrations haven't run on this database, or not in this test's schema. Run goose `up`, and check that your test helper migrates every new schema. | Section 2, Migrations with goose |
| `no migrations found` | The provider got the embedded tree without `fs.Sub`, so it looked in the wrong folder. Pass it `fs.Sub(migrations, "migrations")`. | Section 2, Migrations with goose |
| `context deadline exceeded` on a query that should be instant | The pool is empty because some `Rows` were never closed. Find the `QueryContext` without its `defer rows.Close()`. | Section 1, the rules table |
| `converting NULL to string is unsupported` | A nullable column is scanned into a plain `string`. Scan into `sql.NullString`, `sql.Null[T]` or a pointer. | Section 1, the rules table |

Still stuck? Reread the section the table points to, then try the matching reading above. In the VS
Code panel, `/hint` followed by the task name gives you one hint at a time, never the answer.

## Check yourself

1. Your service starts fine with a wrong database password and only fails on the first request. Why, and how do you make it fail at start-up instead?
2. A handler runs `rows, err := db.QueryContext(...)` in a loop but never closes `rows`. What do you see after a while?
3. Why is `fmt.Sprintf("... WHERE sku = '%s'", sku)` dangerous even when your users are trusted?
4. Two requests each read `stock = 1` and then write `stock = 0` and create an order. How many orders get created, and which SQL change prevents it?
5. Why do sqlc users keep the goose migration folder as sqlc's `schema`?
6. The Redis server restarts. What should your cache-aside code do during the 10 seconds it is down?

<details><summary>Answers</summary>

1. `sql.Open` and `pgxpool.New` don't need a successful connection. Call `PingContext` (or `pool.Ping`) at start-up and exit if it fails. (Section 1, the key facts.)
2. Every open `Rows` holds a connection, so the pool runs dry. With a bounded pool, new queries wait until their context times out (`context deadline exceeded`); with an unbounded one, the database runs out of connections. (Section 1, the rules table.)
3. Any value containing a quote breaks the query, and a crafted one (`x' OR '1'='1`) changes its meaning (SQL injection). Data from files, other services or old rows is input too. Parameters can't be confused with SQL. (Section 1, the key facts.)
4. Two orders: a lost update, and you've oversold. Update atomically (`SET stock = stock - 1` with `CHECK (stock >= 0)`, or `WHERE stock >= 1` and check the rows affected), or lock with `SELECT … FOR UPDATE` inside the transaction. (Section 3, Transactions.)
5. It's the one true schema: sqlc checks queries against exactly what the database will have, and the schema isn't written twice. (Section 2, sqlc.)
6. Treat errors other than `redis.Nil` as a miss: log them, serve from the database, skip the `Set`, use short timeouts so requests don't hang, and recover on its own when Redis returns. (Section 3, Caching with Redis.)

</details>
