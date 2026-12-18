# Unit 17 · Distributed Systems

> After this unit you can explain how real systems stay correct when machines crash and networks
> lose messages (MapReduce, GFS, primary-backup, Raft, ZooKeeper, two-phase commit, Spanner), and you
> can build MapReduce and Raft in Go with tests that inject the failures.

| | |
|-|-|
| **GO7 topics** | Distributed systems and MapReduce · RPC and threads in Go · GFS and primary-backup replication · Raft · Linearizability, ZooKeeper, transactions and Spanner |
| **Practice** | [README.md](README.md): 2 drills, Project 5 (MapReduce and Raft) |

This unit follows MIT's 6.5840 (formerly 6.824) Distributed Systems. Its lectures are the videos, and
its papers are the readings. Read each paper *before* its lecture: the lectures assume you have.

## Before you start

This unit leans on most of what you've built so far. Goroutines, channels and `select` come from unit
7. Mutexes and the race detector come from [unit 8's section on synchronization](../08-concurrency-2/NOTES.md#2-conventional-synchronization-and-the-memory-model)
and [its section on the race detector](../08-concurrency-2/NOTES.md#3-concurrency-gotchas-and-the-race-detector).
Unit 11's TCP servers sit underneath `net/rpc`, and unit 15's idempotency keys return here as
at-most-once RPC. If any of those feel shaky, reread them first: Raft is where a half-understood mutex
becomes a bug you can't find.

The hard part isn't the amount to learn. Raft's rules fit on one page, Figure 2 of the paper. The hard
part is that the bugs are rare and depend on timing: a test passes ten times and fails on the
eleventh, and the log of what went wrong runs to thousands of lines. It's worth the effort because
the same problems (lost replies, duplicate requests, two servers that both think they're in charge)
turn up in every system that runs on more than one machine. After Raft you'll recognise them.

Research papers are written for other researchers, so read them in passes rather than front to back:

1. Read the abstract, the introduction and the conclusion, then look at the figures. That tells you
   what problem the paper solves and what the design looks like.
2. Read the body once for the idea. Skip proofs, evaluation numbers and references to hardware or
   systems you don't know.
3. Open the lecture's FAQ and notes from the 6.5840 schedule. They answer the questions most readers
   have after a first pass.
4. Watch the lecture, then reread only the parts you'll implement. For Raft that's Figure 2 and
   section 5, read slowly with the notes beside you.

You don't need every detail of GFS, VMware FT or Spanner. For each one, be able to say what problem it
solves, what it gives up, and which failure it can't handle. That is what Check yourself asks.

A good way through: the ★ lectures in order, each with its paper read first; then these notes; then
Check yourself; then the [practice](README.md). Start d1 early, because its retry-and-dedup logic is
the warm-up for Raft's RPC handling.

## Watch

| | Video | Who | Length |
|-|-------|-----|--------|
| ★ | [Lecture 1: Introduction](https://www.youtube.com/watch?v=cQP8WApzIQQ) | MIT 6.824 | 1:19:35 |
| ★ | [Lecture 2: RPC and Threads](https://www.youtube.com/watch?v=gA4YXUJX7t8) | MIT 6.824 | 1:20:22 |
| ★ | [Lecture 3: GFS](https://www.youtube.com/watch?v=EpIgvowZr00) | MIT 6.824 | 1:22:22 |
| ★ | [Lecture 4: Primary-Backup Replication](https://www.youtube.com/watch?v=M_teob23ZzY) | MIT 6.824 | 1:19:20 |
| ★ | [Lecture 5: Go, Threads, and Raft](https://www.youtube.com/watch?v=UzzcUS2OHqo) | MIT 6.824 | 1:22:28 |
| ★ | [Lecture 6: Fault Tolerance: Raft (1)](https://www.youtube.com/watch?v=64Zp3tzNbpE) | MIT 6.824 | 1:20:01 |
| ★ | [Lecture 7: Fault Tolerance: Raft (2)](https://www.youtube.com/watch?v=4r8Mz3MMivY) | MIT 6.824 | 1:17:37 |
| ★ | [Lecture 8: Zookeeper](https://www.youtube.com/watch?v=pbmyrNjzdDk) | MIT 6.824 | 1:20:32 |
| ★ | [Lecture 12: Distributed Transactions](https://www.youtube.com/watch?v=aDp99WDIM_4) | MIT 6.824 | 1:17:24 |
| ★ | [Lecture 13: Spanner](https://www.youtube.com/watch?v=4eW5SWBi7vs) | MIT 6.824 | 1:19:07 |
| | [Designing for Understandability: The Raft Consensus Algorithm](https://www.youtube.com/watch?v=vYp4LYbnnW8) | Diego Ongaro | 1:00:28 |
| | [MapReduce](https://www.youtube.com/watch?v=cvhKoniK5Uo) (a short intuition first) | Computerphile | 6:41 |

## Read

- [6.5840 schedule](https://pdos.csail.mit.edu/6.824/schedule.html): every lecture's notes, paper and FAQ in one place.
- [MapReduce (Dean and Ghemawat, 2004)](https://pdos.csail.mit.edu/6.824/papers/mapreduce.pdf): sections 1–3.
- [net/rpc](https://pkg.go.dev/net/rpc) and the lecture notes [l-rpc.txt](https://pdos.csail.mit.edu/6.824/notes/l-rpc.txt).
- [The Google File System](https://pdos.csail.mit.edu/6.824/papers/gfs.pdf) and [l-gfs.txt](https://pdos.csail.mit.edu/6.824/notes/l-gfs.txt).
- [Fault-Tolerant Virtual Machines (VMware FT)](https://pdos.csail.mit.edu/6.824/papers/vm-ft.pdf): primary-backup.
- [Raft, extended version](https://pdos.csail.mit.edu/6.824/papers/raft-extended.pdf): Figure 2 is the specification you implement. Plus the [Raft FAQ](https://pdos.csail.mit.edu/6.824/papers/raft-faq.txt).
- [The Secret Lives of Data: Raft](https://thesecretlivesofdata.com/raft/) (the visualisation) and [raft.github.io](https://raft.github.io/).
- [Students' Guide to Raft](https://thesquareplanet.com/blog/students-guide-to-raft/): the bugs everyone writes, before you write them.
- [Linearizability notes](https://pdos.csail.mit.edu/6.824/notes/l-linearizability.txt) and [Jepsen: linearizable](https://jepsen.io/consistency/models/linearizable).
- [ZooKeeper](https://pdos.csail.mit.edu/6.824/papers/zookeeper.pdf), [two-phase commit notes](https://pdos.csail.mit.edu/6.824/notes/l-2pc.txt), [Spanner](https://pdos.csail.mit.edu/6.824/papers/spanner.pdf).
- Production Go Raft libraries to read, not to use in Project 5: [etcd-io/raft](https://github.com/etcd-io/raft) (etcd, CockroachDB) and [hashicorp/raft](https://github.com/hashicorp/raft) (Consul, Nomad).

## 1. Distributed systems and MapReduce

Every design in this unit answers the problems listed below, so it helps to know them by name.
MapReduce then shows the simplest answer: make the work repeatable, and a failure becomes a matter of
running it again.

You distribute a system for one of four reasons: more capacity (parallelism), fault tolerance,
physical spread (users on several continents), or security and isolation. You pay for it with the
hard parts:

- **partial failure:** one machine dies while the rest keep going;
- **unreliable networks:** messages are lost, delayed, duplicated or reordered, and a slow machine looks exactly like a dead one;
- **concurrency:** everything happens at once, with no global clock.

The goals are *availability* (keep working through some failures), *recoverability* (come back
correctly after a crash), and *consistency* (what clients can say about the results).

**MapReduce** (Google, 2004) hides all of this for one kind of job: batch computation over terabytes.
You write two pure functions, and the framework runs them on thousands of machines:

```
map(filename, contents)  → list of (key, value)
reduce(key, list of values) → value
```

Between them the framework *shuffles*: it groups every map output by key, so each reduce call sees
all the values for one key. Here is word count, sequentially:

```go
// fragment: the full program builds inputs and prints the sorted result
func mapF(_ string, contents string) []KeyValue {
	words := strings.FieldsFunc(contents, func(r rune) bool { return !unicode.IsLetter(r) })
	kvs := make([]KeyValue, 0, len(words))
	for _, w := range words {
		kvs = append(kvs, KeyValue{strings.ToLower(w), "1"})
	}
	return kvs
}

func reduceF(_ string, values []string) string { return strconv.Itoa(len(values)) }

// the shuffle: groups[kv.Key] = append(groups[kv.Key], kv.Value) for every map output,
// then reduceF(k, groups[k]) for each key in sorted order
```

For the inputs `"the cat sat"` and `"The dog sat on the cat"`, the output was:

```
cat 2
dog 1
on 1
sat 2
the 3
```

**How the real one runs:**

- A *coordinator* (the paper calls it the master) splits the input into M map tasks and R reduce tasks.
- Each map worker writes its output into R local files, partitioned by `hash(key) % R`. Reduce task r
  then reads partition r from every map task.
- **Fault tolerance is re-execution.** If a worker stops responding, the coordinator gives its task
  to someone else. That only works because map and reduce are deterministic and pure.
- **Atomic output:** write to a temp file, then rename. A half-finished or duplicate task never
  leaves a half-written result.
- **Stragglers:** near the end, the coordinator runs backup copies of the last tasks, and the first
  one to finish wins.
- Network bandwidth was the scarce resource, so map tasks were scheduled on the machine (GFS
  chunkserver) that already held their input.

## 2. RPC and threads in Go

Every server in this unit talks to the others through RPC, and an RPC can fail in ways a local call
never does. This section covers the two things people get wrong first: what a timeout tells you, and
how to hold a lock in a server that is also talking to other servers.

The 6.5840 labs are written in Go for the reasons this course has taught: goroutines and channels for
concurrency, a garbage collector (so no "who frees this?" across threads), and good RPC and race
tooling.

**RPC** makes a call on another machine look like a local call: the client stub marshals the
arguments, the server unmarshals them, runs the method and sends the result back. Go's `net/rpc`
turns every exported method of the form `func (t *T) Name(args A, reply *R) error` into a remote
procedure:

```go
// fragment: the server side of a key/value service
type KV struct {
	mu   sync.Mutex // RPCs arrive concurrently, one goroutine each
	data map[string]string
}

func (kv *KV) Get(key string, reply *GetReply) error {
	kv.mu.Lock()
	defer kv.mu.Unlock()
	reply.Value = kv.data[key]
	return nil
}

// srv := rpc.NewServer(); srv.Register(&KV{data: map[string]string{}}); go srv.Accept(ln)
// client, _ := rpc.Dial("tcp", addr); client.Call("KV.Get", "lang", &reply)
```

The full program prints `lang = Go` after a `Put` and `Get`. Calling a method that doesn't exist
returns `rpc: can't find method KV.Delete`.

`net/rpc` encodes arguments and replies with `encoding/gob`, which sends exported fields only. A struct
with no exported fields fails with `gob: type main.reply has no exported fields`. The quieter trap is a
struct with some lowercase fields: they arrive as zero values, with no error. Capitalise every field of
every RPC argument and reply type.

**What failure does to RPC.** A call that times out has three possible outcomes: the request was
lost, the server crashed before running it, or it *ran*, and then the reply was lost. The client can't
tell them apart.

- **At-least-once:** retry until you get a reply. That's safe only for idempotent operations (`Put`
  yes, `Append` no).
- **At-most-once:** the client tags each request with `(clientID, seq)`. The server remembers the last
  `seq` and reply per client, and replays the reply for a duplicate instead of running it again.
  (Unit 15's idempotency keys are the same idea.)
- **Exactly-once** is at-most-once plus retries plus a server that survives crashes, which is what
  Raft provides.

`net/rpc` has no deadlines. Use `client.Go` and `select`:

```go
// fragment
func callTimeout(c *rpc.Client, method string, args, reply any, timeout time.Duration) error {
	call := c.Go(method, args, reply, make(chan *rpc.Call, 1))
	select {
	case <-call.Done:
		return call.Error
	case <-time.After(timeout):
		return errors.New("rpc timeout") // the server may still run it: retries must be safe
	}
}
```

Against a method that sleeps: a 10 ms call returned `<nil> done after 10ms`, and a 300 ms call with a
100 ms timeout returned `rpc timeout`.

**Threads, Go style, for this unit.** These rules look strict, but each one prevents a bug that is
hard to find once it's in.

- One `sync.Mutex` per server protects all of its shared state. Hold it while you read or write that
  state, and *never while you wait*: never during an RPC, a channel send, or a `time.Sleep`. A lock
  held across a call to a dead peer stalls the whole server until the timeout, and two peers that each
  hold their own lock while calling the other wait forever.
- Send RPCs to peers from separate goroutines, one per peer, so one dead peer doesn't stall the rest.
- Background work runs in long-lived goroutines (an election ticker, a heartbeat loop, an applier).
  Each checks a `killed()` flag so tests can shut it down.
- Run every test with `-race`. A data race in Raft is a correctness bug that shows up once in 200 runs.

## 3. GFS and primary-backup replication

GFS and VMware FT are two real systems that made opposite trade-offs. GFS gave up consistency for
throughput; VMware FT kept a backup in exact step but needed an outside tie-breaker to do it. Seeing
what each one gave up explains why Raft is built the way it is.

**GFS** (Google File System, 2003) stored the inputs and outputs of MapReduce.

- One **master** holds all the metadata in memory: the namespace and the file → chunk → chunkserver
  mapping.
- Files are split into 64 MB **chunks**, each stored on 3 **chunkservers**. Clients get the locations
  from the master, then move data directly to and from the chunkservers.
- For each chunk, the master grants one replica a **lease**, which makes it the *primary*. The primary
  picks the order of writes and the secondaries follow it.
- The master's operation log is replicated before any change is acknowledged. Recovery is
  "replay the log since the last checkpoint".

GFS gives up strong consistency for speed. After a failed write, replicas can differ. Record
appends are *at least once*, so readers must skip duplicates and padding. The lesson: weak
consistency pushes the work onto every application.

**Primary-backup replication** (VMware FT) keeps a backup exactly in step with a primary, so the
backup can take over.

- **State transfer** copies the primary's state (memory) to the backup. It is simple but heavy.
- **Replicated state machine** sends only the *inputs* (operations) and applies them in the same
  order on a deterministic machine. VMware FT replicates a whole VM this way: interrupts and
  non-deterministic instructions are logged and replayed.
- **Output rule:** the primary may not reply to a client until the backup has acknowledged the log
  entries that led to that reply. Otherwise a failover could "un-happen" something the client already saw.
- **Split brain:** if the primary and backup each think the other is dead, they both act as primary.
  VMware FT breaks the tie with an atomic test-and-set on shared storage, which is itself a single
  point of failure.

Raft removes that external tie-breaker. A **majority** decides, and two majorities of the same
cluster always overlap in at least one server.

## 4. Raft

Raft is the centre of this unit and of Project 5. It solves the problem section 3 left open: how a
group of servers agrees on one order of operations with no single machine in charge of deciding, so
the group keeps working while a minority is down.

Raft keeps a **replicated log** consistent on 2f+1 servers while up to f of them are down or cut off.
Every server applies the same commands in the same order to its own state machine (a key/value
store, say), so they all end in the same state. Figure 2 of the paper is the complete rulebook.
Implement it literally. Each rule in it is there because some failure breaks the algorithm without
it, and the Students' Guide in the reading list shows what happens when people treat the rules as
suggestions.

**Roles and terms.** Every server is a follower, a candidate or the leader. Time is divided into
numbered **terms**, with at most one leader per term. Every RPC carries the sender's term.

- If you see a higher term, adopt it and become a follower.
- If you get a request with a lower term, reject it.

**Leader election.**

- A follower that hears nothing for an *election timeout* becomes a candidate. It increments its
  term, votes for itself, and sends `RequestVote` to everyone.
- With votes from a majority, it becomes leader and sends heartbeats (empty `AppendEntries`)
  immediately and then regularly.
- Timeouts are **randomized** (the paper uses 150–300 ms; with Go's timers and a test network, use
  something like 300–600 ms with heartbeats every 100 ms). That way one candidate usually wins before
  another times out.
- Reset the election timer only when you grant a vote, start an election, or get an `AppendEntries`
  from the current leader. Resetting it on every RPC you receive is a common reason elections never
  settle.

A peer grants its vote only if it hasn't voted for someone else this term *and* the candidate's log
is at least as up to date as its own (§5.4.1). This rule is what keeps committed entries from being
lost:

```go
// fragment: the full program checks four cases
func (p *peer) grantVote(a voteArgs) bool {
	if a.Term < p.currentTerm {
		return false // stale candidate
	}
	if a.Term > p.currentTerm {
		p.currentTerm, p.votedFor = a.Term, -1 // newer term: step down, forget old vote
	}
	upToDate := a.LastLogTerm > p.lastLogTerm ||
		(a.LastLogTerm == p.lastLogTerm && a.LastLogIndex >= p.lastLogIndex)
	if (p.votedFor == -1 || p.votedFor == a.CandidateID) && upToDate {
		p.votedFor = a.CandidateID // persist currentTerm and votedFor before replying
		return true
	}
	return false
}
```

For a peer at term 3 whose last entry is (index 7, term 3), the four checks returned:

- an older term → `false`;
- a newer term but a shorter log in the same last term → `false`;
- a newer last-log term (4), even with a shorter log → `true`;
- a second candidate in the same term → `false`.

**Log replication.**

- A client sends a command to the leader. The leader appends it to its log and sends
  `AppendEntries` to every follower. An entry is **committed** once it is stored on a majority. Then
  the leader applies it and replies to the client.
- Followers learn the commit index from the next `AppendEntries`.
- Each `AppendEntries` names the entry just before the new ones (`prevLogIndex`, `prevLogTerm`). A
  follower whose log doesn't contain that entry refuses, and the leader retries further back.
  Followers delete conflicting entries, and *only* conflicting ones:

```go
// fragment: on the follower; log[0] is a dummy entry with term 0
func appendEntries(log []entry, prevIndex, prevTerm int, entries []entry) ([]entry, bool) {
	if prevIndex >= len(log) || log[prevIndex].Term != prevTerm {
		return log, false // leader will retry with an earlier prevIndex
	}
	for i, e := range entries {
		idx := prevIndex + 1 + i
		if idx < len(log) && log[idx].Term == e.Term {
			continue // already have it: a duplicate or reordered RPC must not truncate
		}
		return append(log[:idx:idx], entries[i:]...), true // conflict or end: cut and append
	}
	return log, true
}
```

Starting from a follower log `x y z`, where `z` (term 2) came from a leader that died:

- `appendEntries(log, 2, 1, [{3 w}])` → `true [{0 } {1 x} {1 y} {3 w}]`, so `z` is replaced;
- a request with `prevIndex` 5 → `false`;
- a late duplicate of an old RPC → `true`, and the log is unchanged. Truncating there is the classic bug.

**Commitment subtlety (Figure 8).** A leader counts replicas only for entries *from its own term*.
Entries from earlier terms become committed indirectly, once an entry from the current term is
committed after them.

**Persistence.** `currentTerm`, `votedFor` and `log[]` must be on stable storage before a server
answers any RPC. Otherwise a crash-and-restart could vote twice in one term or forget an entry it
acknowledged. Volatile state (`commitIndex`, `lastApplied`, the leader's `nextIndex[]` and
`matchIndex[]`) is rebuilt after a restart.

**Snapshots.** The log can't grow forever. The service snapshots its state at index i, and Raft
discards entries up to i. A follower that is too far behind receives `InstallSnapshot` instead of the
entries it is missing.

**Go shape of an implementation.**

- A `Raft` struct with one mutex.
- `Start(cmd) (index, term int, isLeader bool)` returns at once.
- A ticker goroutine checks whether the election timeout has passed.
- For each peer, the leader runs a goroutine that sends `AppendEntries`, with the lock released
  around the call.
- An applier goroutine sends committed entries, in order, on an `applyCh chan ApplyMsg`. A
  `sync.Cond` or a signal channel wakes it.
- Every reply is checked against the *current* term: replies from an older term are discarded.

Most Raft bugs are one of these rules broken under a rare timing. When a test fails, read the log of
that run and find the rule it breaks. A `time.Sleep` that makes the failure go away only makes it
rarer.

## 5. Linearizability, ZooKeeper, transactions and Spanner

So far the question has been how to keep replicas in step. This section asks what a client can rely
on when it reads and writes, and what it costs to keep that promise when one change spans several
servers.

**Linearizability** is the strongest single-object consistency model. Every operation appears to take
effect at one instant between its call and its return, and every client sees those instants in one
order consistent with real time. In particular, a read returns the most recent completed write.

Example history: client A's `Put(x, 1)` returns, then client B's `Get(x)` starts and returns 0.
That history is not linearizable. Serving reads from a follower that hasn't caught up gives exactly
that.

- A Raft-based service is linearizable if reads also go through the log (or the leader confirms it is
  still leader, with a heartbeat round or a lease) and duplicate requests are filtered.
- Test it the way 6.5840 does: record every call's start and end time and the values, then check the
  history with a checker such as [porcupine](https://github.com/anishathalye/porcupine).

**ZooKeeper** is a coordination service: a small, replicated tree of *znodes*, used for configuration,
group membership, leader election and locks.

- **Writes are linearizable**: they go through the leader via ZAB, Raft's cousin.
- **Reads are served locally by any server**, so they can be stale. The guarantees are per client: its
  own operations happen in FIFO order, and a server never shows a client older state than it already
  saw. Call `sync` before a read that must be fresh.
- **Ephemeral** znodes vanish when their session dies, so they track live members. **Sequential**
  znodes get an increasing suffix, which makes fair locks and elections possible. A **watch** is a
  one-shot notification of the next change.
- In the Go world, **etcd** plays this role. It is built on Raft (`etcd-io/raft`), and its
  [`concurrency`](https://pkg.go.dev/go.etcd.io/etcd/client/v3/concurrency) package gives leases,
  elections and mutexes. Kubernetes stores all of its state in it.

**Distributed transactions** apply a change to records held by different servers all-or-nothing.

- **Concurrency control:** two-phase locking (take the locks as you go, release them all at commit)
  makes transactions *serializable*.
- **Atomic commit:** two-phase commit (2PC).

```go
// fragment: participants vote, the coordinator decides once
func twoPhaseCommit(ps []*participant) bool {
	commit := true
	for _, p := range ps { // phase 1: prepare
		commit = p.prepare() && commit
	}
	// the coordinator writes its decision to durable storage here
	for _, p := range ps { // phase 2: commit or abort everywhere
		if commit {
			p.state = "committed"
		} else {
			p.state = "aborted"
		}
	}
	return commit
}
```

With two willing participants this printed `true committed committed`. When B can't commit, it
printed `false aborted aborted`.

A participant that voted yes is stuck holding its locks until it hears the decision. If the
coordinator crashes at that moment, 2PC *blocks*. The fix in practice: make the coordinator and every
participant a Raft group, so "crashed" means "a new leader takes over with the log".

**Spanner** (Google) is a globally distributed SQL database. Data is sharded into Paxos groups;
transactions that span groups use 2PC between group leaders. Its trick is **TrueTime**: `TT.now()`
returns an *interval* `[earliest, latest]` guaranteed to contain real time (GPS and atomic clocks keep
it a few milliseconds wide).

- **Commit wait:** a transaction picks timestamp `s = TT.now().latest`, then waits until
  `TT.now().earliest > s` before it makes the commit visible. Timestamp order then matches real-time
  order: *external consistency*, which is linearizability for transactions.
- **Read-only transactions** read a consistent snapshot at a timestamp, with no locks, from any
  sufficiently up-to-date replica. That is why Spanner's reads are fast.

The pattern behind all of this unit: replicate a deterministic log with a majority, and build
everything else (KV stores, locks, transactions) on top of it.

## Key points

- Failures are partial, and a slow machine is indistinguishable from a dead one. Design for loss,
  delay, duplication and reordering.
- MapReduce gets fault tolerance from re-executing pure tasks and from atomic rename of their output.
- A timed-out RPC may have run. Retries need idempotence or at-most-once dedup with `(clientID, seq)`.
- One mutex per server, never held while waiting. A goroutine per peer RPC. `-race` on every test.
- Primary-backup needs an output rule and a split-brain arbiter. Raft replaces the arbiter with
  overlapping majorities.
- Raft: randomized election timeouts, vote only for up-to-date logs, the log-matching check,
  commit only current-term entries by counting, persist `currentTerm`, `votedFor` and `log` before
  replying.
- Linearizable means every op takes effect at one instant inside its call, in real-time order. Stale
  reads break it.
- 2PC is atomic but blocks on coordinator failure. Replicate the coordinator with Raft.
- Spanner uses TrueTime plus commit wait for externally consistent transactions and lock-free snapshot reads.

## If you get stuck

| What you see | What it usually means | Where to look |
|--------------|-----------------------|---------------|
| A test passes, then fails once in 20 runs of `-count=20` | A real bug that depends on timing: a race, state changed between unlocking and relocking, or a reply from an old term acted on. Save the log of a failing run and read it. | Section 2, Threads Go style; section 4, Go shape |
| `WARNING: DATA RACE` | Shared state touched without the mutex, often a ticker or per-peer goroutine reading `rf.state` or `rf.currentTerm`. The report's two stacks name both lines. | Section 2, Threads Go style |
| Tests hang until `panic: test timed out after 10m0s`, or `fatal error: all goroutines are asleep - deadlock!` | A lock held while waiting: across a `Call`, a send on `applyCh` or a `time.Sleep`. | Section 2, Threads Go style |
| The term keeps climbing and no leader lasts | Split votes: timeouts not randomized, the election timer reset on every RPC, or heartbeats slower than the election timeout. | Section 4, Leader election |
| Two leaders in one term, or a server votes twice after a restart | `votedFor` not checked, not cleared on a newer term, or not persisted before the reply. | Section 4, Leader election and Persistence |
| Logs diverge after a partition heals, or a committed entry disappears | A late or duplicate `AppendEntries` truncated the log, or a leader committed an older-term entry by counting replicas. | Section 4, Log replication and Commitment subtlety |
| `gob: type main.reply has no exported fields`, or a reply field that is always zero | gob sends exported fields only. Capitalise every field of RPC arguments and replies. | Section 2, RPC |
| `bind: address already in use` when the coordinator starts | A socket file from an earlier run is still in `/tmp`. Remove it before you listen. | Project 5, Stage 2 in the practice page |

Still stuck? Reread the section the table points to, then the Students' Guide to Raft in the reading
list, which walks through most of these bugs with their symptoms. In the VS Code panel, `/hint`
followed by the task name gives you one hint at a time, never the answer.

## Check yourself

1. Why must MapReduce's map and reduce functions be deterministic for re-execution to be correct?
2. A client's `Append(k, "x")` RPC times out. What can it safely do, and what must the server keep to make that safe?
3. In a 5-server Raft cluster, how many servers can fail with the cluster still committing entries? Why does it need a majority rather than half?
4. Why does a follower that receives an `AppendEntries` whose entries it already has *not* truncate its log?
5. Why may a new leader not count replicas to commit an entry from an earlier term (Figure 8)?
6. What does Spanner's commit wait buy, and what would break without it?

<details><summary>Answers</summary>

1. A re-executed or backup task must produce the same output as the first attempt. Otherwise reducers that read output from two different runs would combine inconsistent data. (Section 1, How the real one runs.)
2. Retry with the same `(clientID, seq)`. The server keeps the last seq and reply for each client and returns the saved reply to a duplicate instead of appending twice. (Section 2, What failure does to RPC.)
3. Two. Any two majorities (3 of 5) share at least one server, so a new leader always overlaps the servers holding every committed entry. Two "halves" could each elect a leader. (Section 4, Raft, and the end of section 3.)
4. The RPC may be an old one that arrived late. Truncating would delete newer entries, possibly committed ones, that came after it. (Section 4, Log replication.)
5. An entry from an old term stored on a majority can still be overwritten by a leader elected with a log whose last term is newer. It is only safe once an entry from the current term, which follows it, is committed. (Section 4, Commitment subtlety.)
6. Timestamp order matches real-time order across the whole database (external consistency). Without it, a transaction that started after another committed could get a smaller timestamp, so a snapshot read could miss it. (Section 5, Spanner.)

</details>
