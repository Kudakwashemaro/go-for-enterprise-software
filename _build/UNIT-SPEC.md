# How every unit folder is written

This is the build spec for the 19 unit folders (`00-workflow` … `18-special-topics-capstone`).
It is not part of the course document. `00-workflow/` is the worked example: copy its shape.

## Sources (read only what your units need)

| Source | Where | Use it for |
|--------|-------|------------|
| GO7 schedule (the structure we follow) | `.claude/reference/go7-schedule.txt` | each unit's lecture topics, readings, talks, lab/HW/project names |
| Crash-course PDF as text | `.claude/reference/study-notes.txt` (pages split by `\f`) | content and page refs for units 0–9 |
| PDF subsection → unit map | the table at the bottom of this file | which PDF pages each unit must cite |
| Video catalogue | `.claude/reference/videos.tsv` (unit, key, title, who, length, url) | the Watch table; every URL already checked |
| Old drafts of drills | `_build/old-workbook/NN-topic/README.md` | reuse drills, predict questions, break-it tables |
| Course example programs | `crash-course/examples/NN-topic/NAME/main.go` | name them in Notes ("run `crash-course/examples/05-collections/slice-sharing`") |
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
| **Crash course** | Section X, pp. a–b (units 0–9 only; "not in the crash course" after) |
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
- …  (GO7's readings for the unit, plus PDF pages for units 0–9. Every URL checked with curl: 200 only.)

## 1. <GO7 lecture topic>
… one `##` section per GO7 lecture topic, in GO7's order …

## Key points
6–10 bullets.

## Check yourself
4–6 short questions. Answers in a <details> block at the end of the section.
```

Writing rules for the sections:

- Condensed, not thin. Say each rule once, show one short program, name the trap. No time estimates, no days.
- Cite the crash course as `(PDF p. 74)` next to the claim. Every PDF page listed for your unit in the map
  below must be cited at least once.
- Code: every complete program must compile and run on Go 1.27.1. Put it in the scratchpad
  (`/tmp/claude-1000/s/922957840385/scratchpad/<unit>/`), run it, and paste the real output under it
  in an `Output:` block. Fragments are allowed when marked `// fragment`. Programs needing third-party
  modules: build them in a scratch module with `go get` (proxy works); if that's impossible, mark `// sketch`.
- Keep snippets ≤ 25 lines. Prefer the standard library.
- Go naming is MixedCaps. Formatting is gofmt's.
- Write plainly, for a programmer new to Go who knows another language (the PDF's "Coming from Java" voice is fine).
- Use Go 1.27 features where they're the current idiom (range-over-func, `errors.AsType`, `new(expr)`,
  `slices`/`maps`, `for range n`, ServeMux patterns, `testing/synctest`, `t.Context()`, `b.Loop()`); check each one compiles.
- Size target: 250–450 lines of Markdown per NOTES.md. Units with 5+ topics can go to 550.

## README.md (practice)

Same shape as the old drafts in `_build/old-workbook/*/README.md`:

```
# Unit N · Title: practice

> Notes: [NOTES.md](NOTES.md) · Examples: `crash-course/examples/…` (if any) · Setup: what must be installed/running (units 11+)

## 1. Predict → `answers.md`
PDF practice-page items (units 0–9: "PDF 1–4: p. 86") plus P1…Pn, each runnable and with one definite output.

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

… drills, then the GO7 lab (`labN-name`), homework (`hwN-name`), the crash-course exercise (`exN-name`,
"PDF pp. a–b", same Done-when style), and projects (`pN-name`, in stages, each stage with its own Done when).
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

`_build/units/NN.coverage.tsv` with columns: `source` (GO7|PDF), `item` (GO7 topic text, or `p74 Sharing the backing array`),
`where` (`NN-name/NOTES.md#section-anchor`).

## PDF subsection → unit map

Every row must be cited in that unit's NOTES.md.

| Unit | PDF pages and subsections |
|------|---------------------------|
| 00 | p5 How to read the spec; p9 Hello, World; p9 go run and go build; p10 Source is UTF-8; p11 package clause and imports; p11 func main and program execution; p12 The compiler is strict; p17 go vet; p20 gofmt |
| 01 | p13 Print/Println/Printf; p14 Format verbs; p16 Sprintf; p18 bufio.Scanner; p19 os.Args; all of Section 2 (pp. 23–38: comments, tokens, semicolons, identifiers, keywords, operators, literals, constants, iota); all of Section 3 (pp. 39–54); Section 4 pp. 55–59, 61–69 (if, for, range, loop var, switch, fallthrough, break/continue/labels, goto, blocks and scope, shadowing) |
| 02 | Section 5 (pp. 72–86); p102 Struct types; p103 Comparing structs; p104 Anonymous structs; p104 Field tags; p105 Pointers; p107 Pointers to structs; p108 new(T) and new(expr) |
| 03 | Section 6 pp. 87–99 (declarations, named results, variadic, function values, closures, recursion, pass by value, defer, panic, recover); p70 defer basics |
| 04 | p109–117 (methods, receivers, addressability, method sets, embedding, Go 1.27 promoted-field keys, method values, constructors); p119–129 (interfaces, values, pointer receivers, assertions, type switches, embedding interfaces, std interfaces, nil-in-interface) |
| 05 | p100 Errors are values; p130 Errors; p134 When to panic; Section 11 pp. 169–179 (packages, exported identifiers, imports, package/program initialization, os.Exit) |
| 06 | none (testing is not in the crash course; cite the PDF's testing mentions if any) |
| 07 | p151 go statement; p152 WaitGroup; p153 channel types; p153 send/receive; p156 closed and nil channels; p157 directional channels and range; p158 deadlock; p159 select; p161 generator/pipeline/fan-out/fan-in; p163 done channels and context |
| 08 | p155 Happens before; p167 Goroutine leaks |
| 09 | Section 9 (pp. 136–150); p60 range over functions; p180 Built-in functions list |
| 18 | p181 package unsafe |
| appendix | p221 Cheat sheet (linked from the course README) |

Crash-course exercises: ex1-grades p187 and ex2-units p191 → 01; ex3-wordfreq p194 → 02; ex4-calculator p197 → 03;
ex5-shapes p201 → 04; ex8-bank p213 → 05 (package API) with its mutex part revisited in 08; ex6-collections p205 → 09;
ex7-workers p209 → 08.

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
