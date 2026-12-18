# How every unit folder is written

This is the build spec for the 19 unit folders (`00-workflow` … `18-special-topics-capstone`).
It is not part of the course document. `00-workflow/` is the worked example: copy its shape.

## Sources (read only what your units need)

| Source | Where | Use it for |
|--------|-------|------------|
| GO7 schedule (the structure we follow) | `.claude/reference/go7-schedule.txt` | each unit's lecture topics, readings, talks, lab/HW/project names |
| Video catalogue | `.claude/reference/videos.tsv` (unit, key, title, who, length, url) | the Watch table; every URL already checked |
| Old drafts of drills | `_build/old-workbook/NN-topic/README.md` | reuse drills, predict questions, break-it tables |
| Go spec chapters | `../_build/spec/NN-Chapter.txt` | spec section names for the header line |
| Reference solutions | `../solutions/exN-*/` | read privately to write "Done when"; never copy into the notes |

## Files per unit

```
NN-name/
  NOTES.md     teaching notes, goes into the course PDF
  README.md    practice: Predict, Break it, Build (tasks with "Done when" + "Explain")
```

Don't create task folders; the learner creates `NN-name/<task>/main.go` when they start a task.

## NOTES.md

```
# Unit N · Title

> One sentence: what you can do after this unit.

| | |
|-|-|
| **GO7 topics** | the lecture topics of this unit, in order |
| **Spec** | chapter names (units 0–9; omit later) |
| **Practice** | [README.md](README.md): N drills, Lab N, HW N, Project N … |

## Watch

| | Video | Who | Length |
|-|-------|-----|--------|
| ★ | [Go Class 03: Basic Types](url) | Matt Holiday | — |
| | [Go Proverbs](url) | Rob Pike | 22:29 |

★ marks the ones to watch first (GO7 lecture videos, then the one best talk). Only URLs from videos.tsv.

## Read

- [LGWT: Integers](url): one clause saying what you get from it.
- …  (GO7's readings for the unit. Every URL checked with curl: 200 only.)

## 1. <GO7 lecture topic>
… one `##` section per GO7 lecture topic, in GO7's order …

## Key points
6–10 bullets.

## Check yourself
4–6 short questions. Answers in a <details> block at the end of the section.
```

Writing rules for the sections:

- Condensed, not thin. Say each rule once, show one short program, name the trap. No time estimates, no days.
- Code: every complete program must compile and run on Go 1.27.1. Put it in the scratchpad
  (`/tmp/claude-1000/s/922957840385/scratchpad/<unit>/`), run it, and paste the real output under it
  in an `Output:` block. Fragments are allowed when marked `// fragment`. Programs needing third-party
  modules: build them in a scratch module with `go get` (proxy works); if that's impossible, mark `// sketch`.
- Keep snippets ≤ 25 lines. Prefer the standard library.
- Go naming is MixedCaps. Formatting is gofmt's.
- Write plainly, for a programmer new to Go who knows another language.
- Use Go 1.27 features where they're the current idiom (range-over-func, `errors.AsType`, `new(expr)`,
  `slices`/`maps`, `for range n`, ServeMux patterns, `testing/synctest`, `t.Context()`, `b.Loop()`); check each one compiles.
- Size target: 250–450 lines of Markdown per NOTES.md. Units with 5+ topics can go to 550.

## README.md (practice)

Same shape as the old drafts in `_build/old-workbook/*/README.md`:

```
# Unit N · Title: practice

> Notes: [NOTES.md](NOTES.md) · Setup: what must be installed/running (units 11+)

## 1. Predict → `answers.md`
P1…Pn, each runnable and with one definite output.

## 2. Break it → `_break/<name>/main.go`
| Name | Make this happen |   (compile or run-time errors to provoke; paste the exact message into answers.md)

## 3. Build (marked)
### d1-name: title
Folder: `NN-name/d1-name/`
What to build, sample input → exact expected output (verified by actually building a solution in the
scratchpad if the output is non-trivial; never leave a solution in the workbook).
**Done when:**
- [ ] checkable points
**Explain** (comment at the top of main.go): one question.

… drills, then the GO7 lab (`labN-name`), homework (`hwN-name`), the exercise (`exN-name`,
same Done-when style), and projects (`pN-name`, in stages, each stage with its own Done when).
```

Rules:

- Every task folder name: `dN-`, `labN-`, `hwN-`, `exN-`, `pN-`, `capstone`, `midterm`, `final`.
- From unit 06 on, every task needs `_test.go` files; say which tests in "Done when".
- Concurrency tasks (units 07, 08 and any concurrent code later): "Done when" includes `go test -race`.
- Services (units 11+): say how to start dependencies (prefer `docker compose` files the learner writes, or
  `docker run` lines; installed: docker, kind, kubectl, psql, redis-server, buf, sqlc, ko, protoc-gen-go*,
  grpcurl, controller-gen, golangci-lint, govulncheck, benchstat. Not installed: protoc, nats-server, kafka:
  use containers). Third-party modules: `go get` from the workbook root.
- Lab/HW/Project titles come from the GO7 schedule. You design their content: practical, small enough to
  finish, testable, close to enterprise work.
- Projects named in GO7 go in the unit that lists them:
  P1 Hog (03), P2 Concurrent Crawler and Log Pipeline (08), P3 Bitcask KV Store (11),
  P4 Production REST API (13: an invoicing API, absorb `_build/old-workbook/13-capstone`),
  P5 MapReduce and Raft (17), Capstone Microservice System (18). Midterm (units 0–6) in 06, Final (0–18) in 18.
  Hog is a two-player dice race in the Pig family: write our own rules, not a copy of any course's spec.

## Also write, per unit, two small TSV files

`_build/units/NN.tasks.tsv` with columns: `task` (e.g. `01/d1-receipt`), `title`, `kind`
(answers|drill|lab|hw|exercise|project|exam). Include the `NN/answers` row first.

`_build/units/NN.coverage.tsv` with columns: `source` (GO7), `item` (the GO7 topic text),
`where` (`NN-name/NOTES.md#section-anchor`).

## Old drills → units

| Unit | Reuse from `_build/old-workbook` |
|------|----------------------------------|
| 00 | 00-setup/d1-env-report; 01-first-programs/d2-greet |
| 01 | 01/d1-receipt, 01/d3-wc, 02/d2-log-levels, 02/d3-permissions, 03/d2-text-stats, 03/d3-money, 04/d2-calendar, 04/d4-shadow-bug (others optional: number-formats, temperature, guess, seats) |
| 02 | 05/d1-slice-tools, 05/d2-inventory, 05/d3-anagrams, 07/d4-json |
| 03 | 06/d1-stats, 06/d2-middleware, 06/d3-memo, 06/d4-safe-run |
| 04 | 07/d1-library, 07/d2-geometry, 07/d3-embedding, 08/d1-notifier, 08/d2-rot13, 08/d4-describe |
| 05 | 08/d3-config, 11/d1-todo, 11/d2-init-order, 11/d3-run-pattern |
| 07 | 10/d1-fetch-all, 10/d2-pipeline, 10/d4-first-response |
| 08 | 10/d3-rate-limit |
| 09 | 09/d1-slicefuncs, 09/d2-ttl-cache, 09/d3-numbers, 09/d4-optional |
| 10 | 11/d4-struct-layout |
| 13 | 13-capstone (becomes P4) |

Renumber drills within each unit (d1, d2, …). Keep their verified sample outputs.
