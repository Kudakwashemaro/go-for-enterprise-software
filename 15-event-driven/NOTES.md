# Unit 15 · Event-Driven Systems

> After this unit you can connect services through events instead of direct calls, using NATS
> JetStream or Kafka from Go. You can also make that safe when things fail: no lost events, no events
> for writes that never happened, no double charges, and a way to undo work that spans services.

| | |
|-|-|
| **GO7 topics** | Event-driven architecture and NATS JetStream · Kafka with franz-go: partitions, consumer groups, ordering · Reliability: outbox, idempotency, retries, sagas |
| **Practice** | [README.md](README.md): 3 drills, Lab 11 (Event-Driven Services) |

## Before you start

This unit leans on three earlier ones. The outbox and the idempotent consumer are ordinary database
transactions with one extra insert, so have [unit 12's section on transactions](../12-data-layer/NOTES.md#3-transactions-repositories-and-caching-with-redis)
fresh in mind. Unit 14's rules for changing a proto apply to event payloads too. And every consumer
loop is built from the contexts, goroutines and `select` of units 7 and 8.

What makes this unit hard is that the bugs are about timing, not syntax: a message arrives twice, a
crash lands between two writes, a consumer restarts and replays work it had already done. Each fix is
small, but you have to picture the failure before the fix makes sense. That habit is what this unit
builds, and it's what separates a demo from a service you'd trust with payments.

A good way through:

1. Watch the ★ videos: JetStream first, then the outbox, then idempotency keys.
2. Read the notes with a broker to hand. The practice page has `docker run` lines for NATS (with
   `-js`), Kafka and Postgres. For the Go side alone you need no Docker: the embedded NATS server and
   franz-go's `kfake` run inside a test.
3. For each pattern in section 3, stop at every line and ask "what if the process dies right here?".
   Your answers are the start of the lab's `DESIGN.md`.
4. Answer Check yourself without looking, then start the [practice](README.md).

## Watch

| | Video | Who | Length |
|-|-------|-----|--------|
| ★ | [Getting Started with NATS JetStream](https://www.youtube.com/watch?v=s6THUHpvtY4) | Synadia | 15:51 |
| ★ | [What is the Transactional Outbox Pattern?](https://www.youtube.com/watch?v=5YLpjPmsPCA) | Confluent | 5:31 |
| ★ | [Build a robust Payments service using Idempotency Keys](https://www.youtube.com/watch?v=m6DtqSb1BDM) | Arpit Bhayani | 16:36 |
| | [Mastering Kafka with Golang: A Beginner's Guide](https://www.youtube.com/watch?v=4EdrCc29vXY) | codeHeim | 17:07 |
| | [Saga Pattern: Distributed Transactions](https://www.youtube.com/watch?v=d2z78guUR4g) | ByteMonk | 17:18 |

## Read

- [NATS docs: JetStream](https://docs.nats.io/nats-concepts/jetstream), then [Streams](https://docs.nats.io/nats-concepts/jetstream/streams) and [Consumers](https://docs.nats.io/nats-concepts/jetstream/consumers): retention, acks, redelivery.
- [pkg: nats.go/jetstream](https://pkg.go.dev/github.com/nats-io/nats.go/jetstream): the current Go API (the older `nc.JetStream()` API is legacy).
- [Kafka: concepts and terms](https://kafka.apache.org/documentation/#intro_concepts_and_terms) and [design](https://kafka.apache.org/documentation/#design): logs, partitions, consumer groups.
- [franz-go](https://github.com/twmb/franz-go) and [pkg: kgo](https://pkg.go.dev/github.com/twmb/franz-go/pkg/kgo).
- [Transactional outbox](https://microservices.io/patterns/data/transactional-outbox.html), [Idempotent consumer](https://microservices.io/patterns/communication-style/idempotent-consumer.html) and [Saga](https://microservices.io/patterns/data/saga.html) (Chris Richardson).
- [Implementing Stripe-like idempotency keys in Postgres](https://brandur.org/idempotency-keys) (Brandur Leach): the best long read on the subject.
- [Timeouts, retries and backoff with jitter](https://aws.amazon.com/builders-library/timeouts-retries-and-backoff-with-jitter/) (AWS Builders' Library).
- [Error handling patterns in Kafka](https://www.confluent.io/blog/error-handling-patterns-in-kafka/): retry topics and dead-letter queues.

## 1. Event-driven architecture and NATS JetStream

Direct calls tie services together: when one is slow or down, everything that calls it is too. Events
loosen that tie. This section covers when the trade is worth it, and how NATS JetStream stores and
delivers events so that a consumer that was down can catch up.

**Calls versus events.** In unit 14 the order service *calls* billing: if billing is down, ordering
fails, and the caller waits for every downstream step. With events, the order service records a
fact, `orders.created`, and publishes it. Billing, shipping and analytics each react in their own time.
You gain loose coupling (add a consumer without touching the producer), resilience (a consumer that is
down catches up later) and smoother load. The costs:

- *Eventual consistency:* "the invoice exists" becomes true a little later.
- *Harder debugging:* follow one ID through the logs (unit 16's tracing helps).
- *Reliability is now your problem:* section 3.

None of these is a reason to avoid events, but each one needs a plan before you start, not after the
first incident.

Name events in the past tense (`order.created`, `payment.failed`). Commands are imperative
(`billing.charge`) and have exactly one handler. Give every event an envelope: a unique `id`, a `type`,
`occurred_at`, the `source`, and a schema version. CloudEvents is the standard shape. Treat the payload
like an API (unit 14's rules): add fields, never change their meaning.

**Delivery guarantees.** Brokers offer *at-most-once* (fire and forget, may lose) or *at-least-once*
(retry until acked, may duplicate). A broker can't promise exactly-once on its own: if the ack is lost
after your handler has done its work, the broker can't tell that apart from a handler that crashed, so
it delivers again. "Exactly once" end to end is at-least-once delivery plus an **idempotent consumer**
(section 3). Design every consumer to receive the same message twice.

**NATS** is one small server (run `nats:latest` in Docker with `-js`). Core NATS is fire-and-forget
pub/sub on *subjects* with wildcards (`orders.*` matches one token, `orders.>` one or more), plus
request/reply and queue groups. Nothing is stored, so a subscriber that is offline misses the message.
**JetStream** adds persistence:

- A **stream** captures messages on some subjects and stores them (file or memory), retained by
  `Limits` (age, size, count), `Interest` (until every consumer acked) or `WorkQueue` (deleted when acked once).
- A **consumer** is a durable cursor into a stream with its own delivery state: which messages are
  acked, which are pending, and how many times each has been delivered.

```go
// fragment: from a program verified on Go 1.27.1, nats.go v1.56, nats-server v2.15
js, err := jetstream.New(nc)
_, err = js.CreateStream(ctx, jetstream.StreamConfig{
	Name:       "ORDERS",
	Subjects:   []string{"orders.>"},
	Storage:    jetstream.FileStorage,
	Duplicates: 2 * time.Minute, // window for Nats-Msg-Id de-duplication
})
ack, err := js.Publish(ctx, "orders.created", body, jetstream.WithMsgID("o-1"))
```

`js.Publish` waits for the server's `PubAck`, so the message is stored when it returns. Plain
`nc.Publish` doesn't wait and gives no such guarantee. `WithMsgID` sets the `Nats-Msg-Id` header, and
the stream drops a second publish with the same ID inside the duplicates window. A producer can
therefore retry safely:

```
published o-1 seq=1 duplicate=false
published o-2 seq=2 duplicate=false
published o-1 seq=1 duplicate=true
published o-3 seq=3 duplicate=false
```

**Consuming.** Create a durable *pull* consumer and either `Consume` (a callback, with flow control
handled for you) or `Fetch` batches. With `AckExplicitPolicy`, each message must be answered:

| Call | Meaning |
|------|---------|
| `msg.Ack()` | done; never redeliver |
| `msg.Nak()` / `NakWithDelay(d)` | failed; redeliver (later) |
| `msg.InProgress()` | still working; reset the `AckWait` timer |
| `msg.Term()` | never redeliver (poison message) |
| *(no answer)* | after `AckWait`, redeliver: a crashed consumer loses nothing |

That last row cuts both ways. A handler that takes longer than `AckWait` looks dead to the server, so
the message goes out again, to this worker or another, while the first copy is still being handled.
Call `InProgress()` during long work, or raise `AckWait`.

```go
// fragment
cons, err := js.CreateOrUpdateConsumer(ctx, "ORDERS", jetstream.ConsumerConfig{
	Durable:       "billing",
	FilterSubject: "orders.created",
	AckPolicy:     jetstream.AckExplicitPolicy,
	AckWait:       5 * time.Second,
	MaxDeliver:    3,
})
cc, err := cons.Consume(func(msg jetstream.Msg) {
	meta, _ := msg.Metadata()
	err := handle(msg.Data())
	switch {
	case err == nil:
		msg.Ack()
	case meta.NumDelivered < 3:
		msg.NakWithDelay(100 * time.Millisecond)
	default:
		nc.Publish("dlq.orders", msg.Data()) // dead-letter subject
		msg.Term()
	}
})
```

```
processed seq=1 try=1 {"order":1}
failed    seq=2 try=1: cannot parse order (retry)
failed    seq=2 try=2: cannot parse order (retry)
failed    seq=2 try=3: cannot parse order (to DLQ)
consumer: delivered=2 ack_floor=2 pending=0
```

The `3` in the handler and `MaxDeliver: 3` must agree, so keep them in one constant. If `MaxDeliver`
is lower, the server stops delivering before the handler's dead-letter branch ever runs, and the poison
message is left in the stream, never acked and never dead-lettered.

A **dead-letter queue** keeps one poison message from blocking or burning retries forever. JetStream
has no built-in DLQ. Republish to a `dlq.>` subject captured by its own stream (as above), or
subscribe to the advisory `$JS.EVENT.ADVISORY.CONSUMER.MAX_DELIVERIES.ORDERS.billing`. Alert on DLQ
depth, and build a small tool to inspect and replay DLQ messages after a fix.

For tests you can run NATS *inside* the test process: `github.com/nats-io/nats-server/v2/server`
starts an embedded server with JetStream on a temp directory, with no Docker needed. Start it, then wait
for `ReadyForConnections` before the test connects; a test that connects too early fails now and then,
which is worse than failing every time.

## 2. Kafka with franz-go: partitions, consumer groups, ordering

Kafka is the other broker you'll meet at work, often as a company's central event log. Its model differs
from JetStream's (a log you read by position, not messages you ack one by one), and that difference
decides how you get ordering and how far you can scale consumers.

**Kafka** is a distributed, replicated *log*. A topic is split into **partitions**. Each partition is an
append-only sequence of records numbered by **offset**, kept for a retention period whether or not
anyone has read it, or compacted to the latest record per key. Consumers track their own position
(offset), so any number of groups can read the same data independently and replay from any point.

**Keys decide partitions, and partitions decide order.** The producer hashes the record key (murmur2,
compatible with the Java client) to choose a partition. Kafka guarantees order *within a partition
only*. So the key must be the thing whose events need ordering: the order ID or customer ID, never a
random value.

```go
// fragment: verified against apache/kafka 4.3 (KRaft, single node), franz-go v1.22
producer, err := kgo.NewClient(kgo.SeedBrokers("127.0.0.1:9092"))
rec := &kgo.Record{Topic: "invoices", Key: []byte(customer), Value: payload}
res := producer.ProduceSync(ctx, rec) // waits for acks=all (franz-go's default, idempotent)
if err := res.FirstErr(); err != nil {
	return err
}
```

```
produced key=acme    partition=0 offset=0
produced key=globex  partition=1 offset=0
produced key=acme    partition=0 offset=1
produced key=initech partition=0 offset=2
produced key=globex  partition=1 offset=1
produced key=acme    partition=0 offset=3
```

All `acme` records share partition 0, so their order is kept. `initech` landed there too: keys share
partitions, so don't expect one partition per key. For throughput, `producer.Produce(ctx, rec, callback)`
is asynchronous and batches. Call `producer.Flush(ctx)` before shutdown.

**Consumer groups.** Consumers that share a group ID split the partitions between them: each
partition is read by exactly one member. Members join and leave through *rebalancing*. The number of
partitions caps parallelism, so a 3-partition topic keeps at most 3 members of one group busy. Choose
the partition count for the parallelism you'll need later, because adding partitions changes which
partition a key maps to.

```go
// fragment
consumer, err := kgo.NewClient(
	kgo.SeedBrokers("127.0.0.1:9092"),
	kgo.ConsumerGroup("billing"),
	kgo.ConsumeTopics("invoices"),
	kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()), // a new group starts at the beginning
	kgo.DisableAutoCommit(),                           // commit only after processing
)
for {
	fetches := consumer.PollFetches(ctx)
	fetches.EachRecord(func(r *kgo.Record) { process(r) })
	if err := consumer.CommitUncommittedOffsets(ctx); err != nil {
		return err
	}
}
```

```
consumed partition=0 offset=0 key=acme value=invoice-1
consumed partition=0 offset=1 key=acme value=invoice-3
consumed partition=0 offset=2 key=initech value=invoice-4
consumed partition=0 offset=3 key=acme value=invoice-6
consumed partition=1 offset=0 key=globex value=invoice-2
consumed partition=1 offset=1 key=globex value=invoice-5
committed partition=0 next=4
committed partition=1 next=2
```

`invoice-2` arrived after `invoice-6`: across partitions there is no order. The committed offset is
the *next* offset to read. Committing **after** processing gives at-least-once delivery: a crash between
processing and commit replays those records, and the idempotent consumer absorbs them. Committing
before processing gives at-most-once, which loses work on a crash. Kafka has no per-message nak. A
failing record is retried in place (which blocks its partition), or moved to a retry topic, then a
dead-letter topic.

Committed offsets also explain a puzzle you'll meet while testing by hand. The "start at the
beginning" option applies only to a partition the group has never committed. Run the same group again
and it resumes after its last commit, so with nothing new produced it reads nothing. Use a new group
ID when you want to start over.

**NATS JetStream or Kafka?**

| | NATS JetStream | Kafka |
|-|----------------|-------|
| Operate | one small binary; simple clustering | a cluster of brokers (KRaft); more to run |
| Unit of parallelism | consumers, any number | partitions, fixed per topic |
| Per-message ack / nak / redelivery delay | yes | no: offsets per partition |
| Replay, long retention, very high throughput | good | excellent; the core design |
| Ordering | per stream (per subject with one consumer) | per partition, by key |
| Typical use | service messaging, work queues, edge | event backbone, analytics, change data capture |

## 3. Reliability: outbox, idempotency, retries, sagas

Brokers deliver at least once, a process can die between any two lines, and a request can time out
after the other side already acted. This section is the toolkit for staying correct anyway. Each
pattern closes one specific gap, so read each one asking which failure it handles.

**The dual-write problem.** A handler that saves an order and then publishes `orders.created` writes
to two systems. If the publish fails after the commit, the order exists and billing never hears of it.
If you publish first and the commit fails, billing invoices an order that doesn't exist. No ordering of
two separate writes fixes this.

**Transactional outbox.** Write the event into an `outbox` table *in the same database transaction* as
the business change: both happen or neither does. A separate relay reads unpublished outbox rows,
publishes them, and marks them sent:

```go
// fragment: Postgres 17 with pgx v5
func placeOrder(ctx context.Context, db *pgxpool.Pool, customer string, total int64) error {
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		var id int64
		err := tx.QueryRow(ctx, `INSERT INTO orders (customer, total_cents) VALUES ($1, $2) RETURNING id`,
			customer, total).Scan(&id)
		if err != nil {
			return err
		}
		payload, _ := json.Marshal(OrderCreated{OrderID: id, TotalCents: total})
		_, err = tx.Exec(ctx, `INSERT INTO outbox (subject, payload) VALUES ('orders.created', $1)`, payload)
		return err
	})
}
```

The relay selects `… WHERE published_at IS NULL ORDER BY id LIMIT 100 FOR UPDATE SKIP LOCKED`.
`SKIP LOCKED` lets several relay replicas share the work without double-sending. That only works if the
select, the publish and the update run inside one transaction: row locks last as long as the
transaction does, so a select run on its own releases them at once. The relay publishes
each row with `WithMsgID("outbox-<id>")` and sets `published_at`. If it crashes after publishing but
before committing, it publishes the row again later, and the broker's de-duplication (or the consumer's
idempotency) absorbs the repeat. The outbox therefore gives at-least-once delivery, never zero:

```
relay pass 1 published: 2 <nil>
relay pass 2 published: 0 <nil>
```

Run the relay as a loop (poll every few hundred ms, or `LISTEN/NOTIFY` to wake up), and delete old
published rows. At scale, change data capture (Debezium reading the Postgres WAL) replaces polling.

**Idempotent consumers.** Record each message ID you've processed *in the same transaction as the
effect*. A unique key turns a second delivery into a no-op:

```go
// fragment
err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
	tag, err := tx.Exec(ctx, `INSERT INTO processed_messages (consumer, msg_id) VALUES ('billing', $1)
		ON CONFLICT DO NOTHING`, msgID)
	if err != nil || tag.RowsAffected() == 0 {
		return err // seen before: commit nothing new
	}
	_, err = tx.Exec(ctx, `INSERT INTO invoices (order_id, total_cents) VALUES ($1, $2)`, ev.OrderID, ev.TotalCents)
	return err
})
```

```
deliver outbox-1 applied=true err=<nil>
deliver outbox-2 applied=true err=<nil>
redeliver outbox-1 applied=false err=<nil>
invoices: 2
```

The ID must come from the message itself (the event's `id`, or the `Nats-Msg-Id`). A consumer that
makes a fresh UUID on each delivery records a new ID every time, and the check never fires.

Some effects are naturally idempotent (`UPSERT`, "set status to paid"). Others are not ("add 10 to the
balance", "send an email"), and those need the table. **Idempotency keys** do the same for HTTP: the
client sends `Idempotency-Key: <uuid>` on a `POST`. The server stores the key with a hash of the
request and the response it gave, and replays that response for a retry. A different body under the
same key gets 422, and a retry while the first request is still running gets 409.

**Retries with backoff and jitter.** Retry only *transient* errors (timeouts, 503, `Unavailable`),
never permanent ones (validation, "card declined"). Wait longer each time, with a cap, so you don't
hammer a struggling dependency. Randomise the wait (*full jitter*) so a thousand clients don't retry
in lockstep. Stop on context cancellation, and cap the number of attempts. To mark an error permanent,
wrap it with `%w`: with `%v` it becomes plain text, `errors.Is` can't find `ErrPermanent`, and a
declined card is retried like a timeout:

```go
// fragment
for attempt := range b.Attempts {
	if err = op(); err == nil || errors.Is(err, ErrPermanent) {
		return err
	}
	if attempt == b.Attempts-1 {
		break
	}
	ceiling := min(b.Max, b.Base<<attempt)         // 10ms, 20ms, 40ms … capped
	d := time.Duration(rng.Int64N(int64(ceiling))) // full jitter: anywhere in [0, ceiling)
	select {
	case <-time.After(d):
	case <-ctx.Done():
		return ctx.Err()
	}
}
return fmt.Errorf("gave up after %d attempts: %w", b.Attempts, err)
```

```
  attempt 1: 503 from payment gateway; wait 8ms (ceiling 10ms)
  attempt 2: 503 from payment gateway; wait 12ms (ceiling 20ms)
  attempt 3: 503 from payment gateway; wait 31ms (ceiling 40ms)
flaky: <nil>
  attempt 1: connection refused; wait 8ms (ceiling 10ms)
  …
down: gave up after 5 attempts: connection refused
invalid: card declined: permanent
```

Retry at *one* layer. If the client, the service and the broker each retry three times, one failure
becomes 27 calls. With a broker, its redelivery (`NakWithDelay`, `MaxDeliver`, `BackOff` on the
consumer) is usually that layer, and the DLQ catches what's left.

**Sagas.** A business transaction that spans services can't use one database transaction. A saga is a
sequence of local transactions, each with a **compensating action** that semantically undoes it.
Compensation is not a rollback: a refund is a new action, and the customer sees both. If a step fails,
run the compensations of the completed steps in reverse:

```go
// fragment
func Run(ctx context.Context, steps []Step) error {
	var done []Step
	for _, s := range steps {
		if err := s.Do(ctx); err != nil {
			for i := len(done) - 1; i >= 0; i-- {
				if uerr := done[i].Undo(ctx); uerr != nil {
					return errors.Join(err, fmt.Errorf("compensating %s: %w", done[i].Name, uerr))
				}
			}
			return fmt.Errorf("saga failed at %s: %w", s.Name, err)
		}
		done = append(done, s)
	}
	return nil
}
```

```
do   reserve stock
do   charge card
do   book courier -> FAILED
undo refund card
undo release stock
result: saga failed at book courier: no courier available
```

- *Orchestration* (above): one coordinator tells each service what to do, usually by commands over the
  broker. It persists the saga's state, so a crash resumes instead of forgetting. The whole flow sits in
  one place, where you can read it and test it.
- *Choreography:* each service reacts to the previous service's event (`stock.reserved` → billing
  charges → `payment.captured` → shipping books). There is no coordinator, but the flow is spread
  across services and harder to follow. It works for two or three steps.
- Every step and every compensation must be idempotent and retryable, because the saga will repeat
  them after crashes. Put steps that can't be undone (sending the confirmation email) last.

## Key points

- Events are past-tense facts with an ID, a type, a time and a version. Commands have exactly one handler.
- Brokers deliver at-least-once. Make every consumer idempotent, so a duplicate changes nothing.
- JetStream: streams store, durable consumers track acks. `Publish` waits for the PubAck. `WithMsgID` de-duplicates. Ack/Nak/Term/InProgress, `AckWait`, `MaxDeliver`, a DLQ subject.
- Kafka: the key picks the partition, and order holds only within a partition. Partitions cap a group's parallelism. Commit offsets *after* processing.
- Never dual-write. Use the outbox (same transaction), plus a relay with `FOR UPDATE SKIP LOCKED`, plus de-duplication downstream.
- Idempotency: a processed-message table in the same transaction, and `Idempotency-Key` for HTTP `POST`s.
- Retry only transient errors, with capped exponential backoff, full jitter and an attempt limit, at one layer.
- Sagas: local transactions plus compensations in reverse. Orchestrate anything longer than a few steps, and keep irreversible steps last.

## If you get stuck

| What you see | What it usually means | Where to look |
|--------------|-----------------------|---------------|
| `nats: no servers available for connection` | NATS isn't running at that address. Check `docker ps`, or in a test, wait for the embedded server's `ReadyForConnections`. | Section 1, NATS |
| `js.Publish` fails with `nats: no response from stream` | No stream captures that subject (a typo, or the stream isn't created yet), or the server was started without `-js`. | Section 1, NATS |
| The same message comes back again and again, `NumDelivered` climbing | The handler never acks, or works longer than `AckWait`. Ack every path, and call `InProgress()` during long work. | Section 1, Consuming |
| A poison message never reaches the DLQ | The handler's delivery limit and the consumer's `MaxDeliver` disagree (or `MaxDeliver` is unset, which means unlimited). | Section 1, Consuming |
| A Kafka consumer reads nothing on its second run | The group committed last time and resumes after its commits. The start offset only applies to partitions it never committed. | Section 2, Consumer groups |
| Records you already processed come back after a restart or a rebalance | That's at-least-once working: they were processed but not yet committed. The consumer must absorb them. | Section 2, Consumer groups; section 3, Idempotent consumers |
| Two invoices for one order after a redelivery | The processed-message insert ran outside the effect's transaction, or the ID wasn't taken from the message. | Section 3, Idempotent consumers |
| A permanent error is retried until the attempts run out | It was wrapped with `%v`, not `%w`, so `errors.Is` can't see `ErrPermanent`. | Section 3, Retries with backoff and jitter |

Still stuck? Reread the section the table points to, then the matching reading (the NATS consumer docs
for acks and redelivery, Brandur Leach's article for idempotency). In the VS Code panel, `/hint`
followed by the task name gives you one hint at a time, never the answer.

## Check yourself

1. A handler commits the order and then calls `js.Publish`, which times out. What state is the system in, and how does the outbox prevent it?
2. A JetStream consumer handles a message, crashes before `Ack()`, and restarts. What happens to the message, and what makes that safe?
3. You need all events for one order processed in order, and you have 12 partitions and 4 consumers. What do you use as the key, and how many consumers in the group will be busy?
4. Why does the backoff use random jitter instead of exactly 10, 20, 40 ms?
5. In the saga demo, why is "send confirmation" the last step?
6. Where does the idempotent consumer record the message ID, and why there?

<details><summary>Answers</summary>

1. The order exists, but nothing announced it, so billing never invoices. With the outbox, the event row commits with the order, and the relay keeps trying until it publishes. (Section 3, The dual-write problem and Transactional outbox.)
2. After `AckWait` it's redelivered (`NumDelivered` goes up). The consumer's idempotency check (the processed-message ID) makes the second run a no-op if the first had already committed its effect. (Section 1, Consuming; section 3, Idempotent consumers.)
3. Key by order ID, so all of one order's events land in one partition and stay in order. All 4 consumers are busy, with about 3 partitions each. (Section 2, Keys decide partitions and Consumer groups.)
4. Without jitter, every client that failed at the same moment retries at the same moment, which recreates the spike that caused the failure (a thundering herd). (Section 3, Retries with backoff and jitter.)
5. An email can't be taken back (a compensation can only send an apology), so irreversible steps go after every step that might fail. (Section 3, Sagas.)
6. In the same database transaction as the effect, so "the effect happened" and "the message is marked processed" are atomic: neither can be true without the other. (Section 3, Idempotent consumers.)

</details>
