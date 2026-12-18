# Unit 17 · Distributed Systems: practice

> Notes: [NOTES.md](NOTES.md) · Setup: nothing beyond Go. Everything here runs in one process or over
> localhost, with failures injected by your own test code. Run every test with `-race`, and run the
> Raft tests many times (`go test -race -count=20 ./...`): a bug that shows up once in 20 runs is a bug.

The official 6.5840 labs ([MapReduce](https://pdos.csail.mit.edu/6.824/labs/lab-mr.html),
[KV server](https://pdos.csail.mit.edu/6.824/labs/lab-kvsrv1.html), [Raft](https://pdos.csail.mit.edu/6.824/labs/lab-raft1.html),
[KV on Raft](https://pdos.csail.mit.edu/6.824/labs/lab-kvraft1.html)) are an optional second pass with
MIT's own test harness. The tasks below follow the same ideas in our own framing, and you write the
test harness yourself. Don't copy code from either.

Work through the page in order: Predict and Break it, then d1 and d2, then Project 5 one stage at a
time. d1 is Raft's RPC handling in miniature, and d2's checker is how you'll test the optional KV
service, so neither is a detour. Before you save anything concurrent, run its tests with `-race` many
times: one green run proves little here, because the bugs show up once in dozens of runs. When a run
fails, keep its output and find the rule it breaks before you change code. A score under 7 comes with
a short "Fix next" list: fix those points, run the tests many times again, and save.

## 1. Predict → `answers.md`

Tracing Raft's rules by hand on small cases is the quickest way to find the parts of Figure 2 you've
misread, and a misread rule is far harder to find once it's inside a running cluster. Use the code in
NOTES.md sections 4 and 5.

- **P1.** A peer at term 5 with `votedFor = -1` and last entry (index 4, term 5) receives `RequestVote{Term: 5, LastLogIndex: 9, LastLogTerm: 4}`. Granted?
- **P2.** The same peer then receives `RequestVote{Term: 6, CandidateID: 2, LastLogIndex: 4, LastLogTerm: 5}`. Granted? What is the peer's `currentTerm` afterwards?
- **P3.** A follower's log is `[{0 ""} {1 a} {1 b} {2 c}]`. It receives `appendEntries(log, 1, 1, [{1 b} {3 d}])`. What does it return?
- **P4.** The sequential word count runs on `"Go, go, GO!"` and `"stop. go"`. What does it print?
- **P5.** In `twoPhaseCommit`, the vote line is rewritten as `commit = commit && p.prepare()`. Which participants are asked to prepare when the first one votes no? Why does that matter for a real participant?
- **P6.** How many failed servers can a Raft cluster of 4 survive? Of 6? Why is an even-sized cluster a poor choice?

## 2. Break it → `_break/<name>/main.go`

Each of these turns up in Project 5 sooner or later. Seeing the message now, in a small program where
you know the cause, means you'll recognise it when it's buried in a long test log. Paste each exact
message into `answers.md` under "Break it".

| Name | Make this happen |
|------|------------------|
| `rpc-bad-signature` | Register a type whose only method is `func (kv *KV) Get(key string) string` with `rpc.NewServer().Register`; print the error |
| `gob-unexported` | gob-encode a reply struct whose only field is lowercase |
| `lock-across-call` | Two peers, each holding its own mutex while calling the other's handler (in-memory, no network): paste the fatal error |
| `raft-race` | A ticker goroutine reads `rf.state` without the lock while a handler writes it; paste the first lines of `go run -race` |

## 3. Build (marked)

### d1-kv-at-most-once: a KV server that survives lost replies

Folder: `17-distributed-systems/d1-kv-at-most-once/` (package `kv`, plus a test file)

A key/value server over `net/rpc` with `Get(key)`, `Put(key, value)` and `Append(key, arg)`, and a `Clerk`
(client) that retries each call until it gets a reply.

- The Clerk picks a random `clientID` (`rand.Int64`) and numbers its requests. The server keeps, per
  client, the last seq and its reply, and returns the saved reply for a duplicate.
- Calls have a timeout (`client.Go` plus `select`, as in the notes).
- For tests, wrap the server in a "lossy" layer you write: it runs the request, then drops the reply
  with probability 0.3.

**Done when:**
- [ ] With 30% lost replies, 5 concurrent clerks each doing 100 `Append(k, "x<client>-<i>;")` calls produce a value in which every element appears *exactly once*, and each clerk's elements are in order.
- [ ] Memory doesn't grow per request: the server keeps one entry per client, not one per request.
- [ ] A test with no drops passes in under a second. `go test -race -count=10` passes.
- [ ] Explain in a comment why `Get` doesn't need deduplication but `Append` does.

**Explain:** A clerk sends `Append` with seq 7, times out, and retries. Meanwhile the server ran the first copy. Walk through what the server does with the retry, and what would happen without the dedup table.

**If you get stuck:** the scheme is at-most-once RPC, in section 2 of the notes (What failure does to
RPC), and the timeout is the `callTimeout` fragment there. A retry must carry the same seq as the
first attempt; a clerk that takes a new number for each try defeats the table. If an element appears
twice, look for a handler that checks the table and applies the operation under two separate lock
acquisitions, so two copies of one request both pass the check.

### d2-linearizable: a linearizability checker

Folder: `17-distributed-systems/d2-linearizable/`

A history is a slice of operations on one register:
`type Op struct { Kind string; Value int; Start, End int }` (`Kind` is `"put"` or `"get"`; a get's `Value` is what it returned; times are integers).
`func Linearizable(h []Op) bool` reports whether some order of the operations
(a) respects real time: if `a.End < b.Start`, then a comes before b, and
(b) is a legal register history: each get returns the latest put before it, or 0 if none.

**Done when:**
- [ ] Table tests include: sequential ops; two overlapping puts with a later get that may see either; a stale read after a completed put (false); concurrent get/put where either answer is fine; an empty history.
- [ ] The search backtracks (try each op that can go next, recurse) rather than generating all n! permutations up front, and it handles 10 overlapping operations in well under a second.
- [ ] A test builds a history from your d1 server (record start/end with a shared atomic counter as the clock) and checks it.

**Explain:** Why does "a get returns the latest put" not, by itself, define correctness when operations overlap in time?

**If you get stuck:** the definition and the stale-read example are in section 5 of the notes
(Linearizability). Most wrong answers come from checking only the register rule: rule (a) decides
which operations are allowed to go next at each step of the search. Write the empty and sequential
cases as tests first; they show you the recursion's base case and its simplest step.

### p5-mapreduce-raft: MapReduce and Raft (GO7 Project 5)

Folder: `17-distributed-systems/p5-mapreduce-raft/`, with packages `mr/`, `mrapps/`, `cmd/coordinator/`,
`cmd/worker/`, `simnet/` and `raft/`. Each stage is marked on its own: save, mark, then move on.

#### Stage 1: sequential MapReduce

- [ ] `mr.KeyValue`, `type MapFunc func(filename, contents string) []KeyValue`, `type ReduceFunc func(key string, values []string) string`.
- [ ] `mrapps` registers apps by name in a map: `wc` (word count) and `indexer` (word → sorted, comma-separated list of the files containing it).
- [ ] `mr.Sequential(app, files, out io.Writer)` writes `key value` lines sorted by key. A test runs `wc` and `indexer` on three small files in `testdata/` and compares with golden files.

#### Stage 2: distributed MapReduce

- [ ] A coordinator (`cmd/coordinator inputs...`) and workers (`cmd/worker -app wc`) talk over `net/rpc` on a Unix socket (`/tmp/p5-mr-<uid>`). Workers ask for a task, do it, and report it done.
- [ ] Map task m writes `mr-m-r` files for r in `0..nReduce-1`, partitioned with `fnv.New32a` of the key, as JSON lines. Reduce task r reads every `mr-*-r` and writes `mr-out-r`.
- [ ] Every output file is written to `os.CreateTemp` in the same folder, then renamed into place.
- [ ] Re-execution: a task not reported done within 10 s goes to another worker. `Done()` is true when all reduces are done, and workers exit when the coordinator tells them to (or is gone).
- [ ] Tests (run the coordinator and workers in-process, with a short timeout instead of 10 s):
  - the output of 3 workers equals the sequential output;
  - both workers get tasks (parallelism);
  - a worker that crashes (exits mid-task) or stalls on purpose, switched on by an env var or option, doesn't change the output.
- [ ] `go test -race` passes.

**If you get stuck:** every rule this stage needs is in section 1 of the notes (How the real one
runs). Build the coordinator's task table first and test it without RPC: which task to hand out, when
a task counts as late, when `Done()` turns true. The usual trap is coordinator state read by RPC
handlers on many goroutines without the one mutex; `-race` will name the lines.

#### Stage 3: the simulated network

- [ ] `simnet.Network` connects n in-process servers. `Call(from, to int, method string, args, reply any) bool` delivers by calling the target's handler on a new goroutine.
- [ ] It deep-copies args and replies (gob round trip), so peers never share memory, as on a real network.
- [ ] Switches: `Disconnect(i)` / `Connect(i)`, `SetReliable(false)` (drop 10% of requests and 10% of replies, delay up to 27 ms), and `SetLongDelays(true)`. `Call` returns `false` for a lost message after a timeout, never blocking forever.
- [ ] `RPCCount()` lets tests check that Raft isn't flooding the network. Tests of the simulator itself cover drops, disconnects and the deep copy.

**If you get stuck:** the deep copy is what keeps the simulator honest: without it, a peer that keeps a
pointer to the arguments sees later changes, which no real network allows. For "never blocking
forever", unit 7's section on `select` has the shape: wait on the handler's result and a timer at the
same time. Lowercase fields in the types you copy come back as zero values (section 2 of the notes).

#### Stage 4: Raft leader election

- [ ] `raft.Make(peers, me, persister, applyCh) *Raft`; `GetState() (term int, isLeader bool)`; `Kill()`.
- [ ] Election timeouts randomized in roughly 300–600 ms, heartbeats every 100 ms, one mutex, no lock held across `Call`.
- [ ] Tests:
  - exactly one leader is elected within 5 s on a reliable network, and terms stay stable without failures;
  - after the leader is disconnected, a new leader is elected; when the old leader rejoins, it steps down;
  - with no majority connected, no leader is elected; a leader appears again once a majority reconnects.

**If you get stuck:** section 4 of the notes (Roles and terms, Leader election) and Figure 2's "Rules
for Servers". Most election failures come from the timer: check when you reset it against the list in
the notes. Check the term in every reply before you act on it, because a reply can arrive after you've
moved on to a newer term.

#### Stage 5: log replication

- [ ] `Start(cmd any) (index, term int, isLeader bool)` returns at once. Committed entries arrive on `applyCh` as `ApplyMsg{CommandValid: true, Command: cmd, CommandIndex: i}`, in order, exactly once per server.
- [ ] The vote restriction, the log-matching check and the current-term commit rule are all from Figure 2. Use the fast backup from §5.3 (a conflict term and index in the reply) so a lagging follower catches up in a few RPCs, not hundreds.
- [ ] Tests:
  - basic agreement on 3 and 5 servers;
  - progress with one follower disconnected, and the follower catching up after it rejoins;
  - no commit without a majority;
  - a partitioned old leader's uncommitted entries are discarded after rejoin;
  - 50 commands agreed on an unreliable network;
  - an RPC-count test (a few dozen RPCs per agreement, not thousands).

**If you get stuck:** section 4 of the notes (Log replication, Commitment subtlety) and the
`appendEntries` fragment there. Follow the "Receiver implementation" steps for `AppendEntries` in
Figure 2 word for word, and truncate only on a real conflict. Let one applier goroutine be the only
sender on `applyCh`, and make sure it doesn't hold the lock while it sends.

#### Stage 6: persistence (and snapshots, optional)

- [ ] A `Persister` (in-memory bytes that survive a simulated "crash": `Make` is called again with the same persister) stores `currentTerm`, `votedFor` and the log, encoded with `encoding/gob`, *before* replying to any RPC that changed them.
- [ ] Tests: the whole cluster restarts and keeps its committed entries; a leader crashes after `Start` and before replicating; repeated random crashes with an unreliable network (the "Figure 8 unreliable" scenario) still agree.
- [ ] **Optional:** `Snapshot(index, data)`, `InstallSnapshot` and a linearizable KV service on top of Raft, checked with your d2 checker or [porcupine](https://github.com/anishathalye/porcupine).

**If you get stuck:** section 4 of the notes (Persistence). Find every place `currentTerm`, `votedFor`
or the log changes, and check that each one saves state before the reply goes out; one missed call
site is the usual bug, and the repeated-crash test is the one most likely to find it.

**Done when (whole project):**
- [ ] Every stage's tests pass with `go test -race -count=20 ./17-distributed-systems/p5-mapreduce-raft/...`. Note in `DESIGN.md` how long that takes.
- [ ] `DESIGN.md` (one page) covers: your locking rules, the goroutines Raft runs and what each waits on, and two bugs you hit, with the test that caught each.
- [ ] No `time.Sleep` in non-test code except inside the ticker loops, and no busy-waiting.

**Explain** (top of `raft/raft.go`): Why must `currentTerm` and `votedFor` be persisted before replying to `RequestVote`? Describe the crash-and-restart that would break safety otherwise.

**If you get stuck:** when a stage's tests fail only sometimes, log one line per event with the
server's id, term and role, run the failing test alone (`-run` with its name, `-count=50`), and read
one failing run's log backwards from the failure. The notes' "If you get stuck" table and the Students'
Guide to Raft in the reading list cover most of the bugs you'll meet. Write down `DESIGN.md`'s locking
rules early, and check each new goroutine against them as you add it.
