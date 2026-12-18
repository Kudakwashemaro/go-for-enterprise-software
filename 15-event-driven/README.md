# Unit 15 · Event-Driven Systems: practice

> Notes: [NOTES.md](NOTES.md) · Setup: Docker for the brokers and Postgres. Add modules from the workbook root:
> `go get github.com/nats-io/nats.go github.com/nats-io/nats-server/v2 github.com/twmb/franz-go/pkg/kgo github.com/twmb/franz-go/pkg/kadm github.com/twmb/franz-go/pkg/kfake github.com/jackc/pgx/v5`

Brokers for running things by hand (stop them with `docker stop <name>` when you're done):

```
docker run -d --rm --name nats  -p 4222:4222 nats:latest -js
docker run -d --rm --name kafka -p 9092:9092 apache/kafka:latest
docker run -d --rm --name pg    -p 5433:5432 -e POSTGRES_PASSWORD=dev -e POSTGRES_DB=shop postgres:17-alpine
```

**Tests don't need Docker.** Start an embedded NATS server in the test
(`server.NewServer(&server.Options{Port: -1, JetStream: true, StoreDir: t.TempDir()})`), and use
franz-go's in-memory fake cluster (`kfake.NewCluster(kfake.SeedTopics(3, "invoices"))`). Postgres tests
read `SHOP_TEST_DSN` and call `t.Skip` when it's unset. The marker runs them with a database.

Work through the page in order: d1 to d3 each practise one pattern, and the lab puts them together.
Start only the container a task needs, and check it's up before you suspect your code: `docker ps`
should list it. For the Postgres tests, export
`SHOP_TEST_DSN=postgres://postgres:dev@localhost:5433/shop?sslmode=disable` (the `pg` container above);
without it they skip, and a skipped test reads like a pass unless you run with `-v`. Rerun
`go test -race` on the task after every change: the tests are how you replay a crash or a duplicate on
purpose. A score under 7 comes with a short "Fix next" list: fix those points, save, and the task is
marked again.

## 1. Predict → `answers.md`

These items are the counts and orderings the patterns depend on. If you can predict them, you can
picture what a broker will do, and that's what debugging this unit's code needs. Write your prediction
first, then what actually happened.

- **P1.** A stream has `Duplicates: 2*time.Minute`. You `js.Publish` with `WithMsgID("o-1")` (ack sequence 1), then publish another message, then publish `o-1` again. What do the third ack's `Sequence` and `Duplicate` show?
- **P2.** A consumer has `MaxDeliver: 3`, and its handler calls `msg.Nak()` every time. How many times is the message delivered, and what happens after that?
- **P3.** Six records with keys `acme, globex, acme, initech, globex, acme` (values `invoice-1` … `invoice-6`) go to a 3-partition topic. Which pairs are guaranteed to be consumed in order? Can `invoice-2` be consumed after `invoice-6`?
- **P4.** `Backoff{Base: 10ms, Max: 50ms, Attempts: 5}` with `ceiling := min(b.Max, b.Base<<attempt)`. What ceilings come before retries 1, 2, 3 and 4?
- **P5.** The operation returns `fmt.Errorf("card declined: %w", ErrPermanent)`. How many times does `Retry` call it?
- **P6.** A saga has steps A, B, C, D, and C fails. List every line printed, in order (`do X`, `undo X`).
- **P7.** A consumer group processed offsets 0–3 of partition 0 and committed. What offset does `FetchOffsets` report for partition 0?

## 2. Break it → `_break/<name>/main.go`

Each of these is a failure you'd otherwise meet in the lab with a lot of code around it; causing it
alone, on purpose, shows you the symptom and its cause side by side.

| Name | Make this happen |
|------|------------------|
| `no-stream` | `js.Publish` to a subject that no stream captures: paste the error |
| `unknown-topic` | franz-go `ProduceSync` to a topic that doesn't exist: paste the error |
| `duplicate-key` | Insert the same `(consumer, msg_id)` into `processed_messages` twice without `ON CONFLICT`: paste the error |
| `ack-timeout` | A consumer with `AckWait: time.Second` that never acks: print `NumDelivered` for each delivery and paste the first three |
| `dual-write` | Publish to JetStream inside the order handler, then make the DB transaction fail. Paste the count of orders in Postgres and of messages in the stream |

## 3. Build (marked)

### d1-jetstream: a work queue with a dead-letter stream

Folder: `15-event-driven/d1-jetstream/` · `cmd/enqueue`, `cmd/worker`, `queue/` (the logic, tested)

A `JOBS` stream (`WorkQueuePolicy`, subjects `jobs.>`) and a `DLQ` stream (`dlq.>`). `enqueue` publishes
`{"id","kind","payload"}` jobs with `WithMsgID(id)`. Workers share one durable pull consumer.

**Done when:**
- [ ] A job that fails is `NakWithDelay`'d with a growing delay (consumer `BackOff`). After `MaxDeliver` (4) it is copied to `dlq.jobs` with headers for the error and delivery count, then `Term()`'d.
- [ ] Long jobs call `InProgress()` so they aren't redelivered while they run. A worker stops cleanly on SIGTERM (`cc.Stop()`, then drain).
- [ ] Tests run on an embedded NATS server: success acks; a duplicate `id` is stored once; a poison job lands in `DLQ` after exactly 4 deliveries; two workers process 100 jobs with each processed once. `go test -race` passes.

**Explain:** Why does a `WorkQueuePolicy` stream suit jobs, while `orders.created` (read by billing *and* shipping) needs `Limits` or `Interest` retention?

**If you get stuck:** section 1 of the notes has the consumer settings and the ack table. Keep the
delivery limit in one constant used by both `MaxDeliver` and the worker's dead-letter check, or the
poison job stops arriving before your code copies it to `dlq.jobs`. In the tests, wait for the embedded
server's `ReadyForConnections` before connecting, and give each test its own `t.TempDir()` store.

### d2-kafka-partitions: keys, groups and commits

Folder: `15-event-driven/d2-kafka-partitions/`

A producer that writes `AccountEvent{account, seq, delta}` keyed by account, and a consumer-group member
that applies the events to in-memory balances.

**Done when:**
- [ ] The consumer checks that each account's `seq` arrives in increasing order and reports any gap. Commits are made only after events are applied (`DisableAutoCommit`, `CommitRecords` or `CommitUncommittedOffsets`).
- [ ] Tests on `kfake`: 3 partitions, 1,000 events over 20 accounts. Final balances are exact, and per-account order holds. A second group member joining mid-stream (a rebalance) loses nothing, and duplicates after a rebalance are absorbed by checking `seq`.
- [ ] `LOG.md` (real Kafka in Docker): two consumer processes in the group, the partitions each got (log them in `kgo.OnPartitionsAssigned`), and what happened when you stopped one.

**Explain:** Why can't a consumer group with 3 partitions use a 4th consumer, and why is the account the right key?

**If you get stuck:** section 2 of the notes covers keys, groups and when to commit. `PollFetches`
waits until records arrive or its context ends, so a test should stop once it has counted the events it
expects, with a context timeout as a backstop. With real Kafka, a group that committed on one run
resumes after those commits on the next; use a fresh group ID when you want to start over.

### d3-resilience: retries and sagas, tested

Folder: `15-event-driven/d3-resilience/` · a library package `resilience`, no `main`

**Done when:**
- [ ] `Retry(ctx, Backoff, op)` has capped exponential backoff with full jitter. Permanent errors (wrapping `ErrPermanent`) stop at once, and a cancelled context stops the wait. The random source and the sleep are injectable (fields or options), so tests run instantly and deterministically.
- [ ] `Saga` runs steps and, on failure, compensations in reverse. A failed compensation is returned joined with the original error. Each step's name is in the error.
- [ ] Table-driven tests: success after N transient failures; give-up after `Attempts`; a permanent error makes one call; cancellation mid-wait; every ceiling stays ≤ `Max`; a saga failing at each step in turn compensates exactly the completed steps.

**Explain:** Why is it full jitter (`[0, ceiling)`) and not `ceiling ± 10%`, and why retry at only one layer?

**If you get stuck:** section 3 of the notes has the retry loop and the saga runner; the work here is
making them testable. Inject the wait as a function with the same shape as `time.After`, so the
`select` on `ctx.Done()` stays in your code and a test can record each wait instead of sleeping through
it. Check that your permanent errors wrap `ErrPermanent` with `%w`.

### lab11-event-driven: Event-Driven Services (GO7 Lab 11)

Folder: `15-event-driven/lab11-event-driven/`

```
lab11-event-driven/
├── orders/        HTTP: POST /v1/orders (Idempotency-Key) → orders + outbox in one transaction
├── relay/         outbox → JetStream (FOR UPDATE SKIP LOCKED, WithMsgID)
├── billing/       consumer: orders.created → invoice (idempotent), payment.failed → DLQ after retries
├── checkout/      an orchestrated saga: reserve stock → charge → book shipping, with compensations
├── cmd/           one binary per service, or one binary with subcommands
├── migrations/    Postgres schema (goose)
└── compose.yaml   postgres:17-alpine + nats:latest -js
```

**Done when:**
- [ ] **Orders:** `POST /v1/orders` stores the order and an `orders.created` outbox row in one transaction. `Idempotency-Key` is required: a repeat with the same body returns the first response (same status and body); the same key with a different body gets 422.
- [ ] **Relay:** polls the outbox, publishes with `WithMsgID("outbox-<id>")`, marks rows published, and runs safely as two replicas (a test runs two relays at once; every event is published, and the stream holds no duplicates).
- [ ] **Billing:** a durable consumer creates one invoice per order. `processed_messages` in the same transaction makes redelivery harmless (a test delivers the same message twice). A message that fails to parse goes to the DLQ after `MaxDeliver`.
- [ ] **Checkout saga:** the orchestrator persists saga state (`checkouts` table: step, status) after each step, so a crash resumes. Steps talk to inventory, payments and shipping through interfaces; tests use fakes that fail at each step in turn and assert which compensations ran. Steps and compensations are idempotent.
- [ ] Every service logs with slog including the event or order ID, and shuts down gracefully (unit 13).
- [ ] Tests: embedded NATS plus Postgres (`SHOP_TEST_DSN`, skipped when unset). `go test -race ./15-event-driven/lab11-event-driven/...` passes.
- [ ] `DESIGN.md`: a sequence diagram (text or Mermaid) of one order from POST to invoice, and the failure cases you handled: broker down, relay crash, duplicate delivery, poison message, saga step failure.

**Explain** (top of `cmd/…/main.go`): Walk through what happens if the relay crashes after `js.Publish` succeeds but before its transaction commits. Which mechanisms make the final state correct?

**If you get stuck:** build and test one service at a time, in the order of the tree (orders, relay,
billing, checkout); each one's tests can pass before the next exists. Section 3 of the notes covers
every pattern here. In the relay, the usual trap is selecting rows outside the transaction that marks
them published, which lets two replicas pick the same rows. Write `DESIGN.md`'s failure cases as you
build each piece, while you still remember where the process could stop.
