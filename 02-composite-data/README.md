# Unit 2 · Composite Data: practice

> Notes: [NOTES.md](NOTES.md)

Run every command from the workbook root. Before running each slicing example, draw the slice and its
backing array on paper.

Work through the page in order. Predict and Break it come first, because nearly every slice and map
bug in the tasks is one of those items inside a bigger program. The four drills each practise one part
of the notes. Lab 2, HW 1 and Exercise 3 are larger: build them a piece at a time, and run each piece
against the sample input before you add the next. Before you save a task, run `gofmt -l`, `go vet` and
`staticcheck` on its folder. A score under 7 comes with a short "Fix next" list: work through it, save
again, and the task is marked again.

## 1. Predict → `answers.md`

Slices and maps follow their rules exactly, but not always the way you'd guess. A wrong prediction here
costs one line and shows you which rule to reread; the same mistake inside a lab is much harder to
find. Write `02-composite-data/answers.md`: your prediction first, then what actually happened.

- **P1.** `s := make([]int, 3, 10); t := append(s, 4); s = append(s, 5); fmt.Println(t[3])`
- **P2.** `var m map[string]int; fmt.Println(m["x"], len(m))`. What happens if the next line is `m["x"] = 1`?
- **P3.** `a := [3]int{1, 2, 3}; b := a; b[0] = 9; fmt.Println(a[0])`
- **P4.** `for i, r := range "aé" { fmt.Print(i, ":", string(r), " ") }`
- **P5.** `ps := []P{{1}, {2}}; for _, p := range ps { p.X = 9 }; fmt.Println(ps)`, where `type P struct{ X int }`
- **P6.** `p := &Point{1, 2}; q := p; q.X = 9; fmt.Println(p.X)`
- **P7.** ``json.Marshal(struct { A int; b int; C []int `json:",omitempty"` }{1, 2, nil})``: what JSON comes out?
- **P8.** ``regexp.MustCompile(`a+b`).FindAllString("ab aab b abab", -1)``
- **P9.** `var n []int; n = n[:0]; fmt.Println(n == nil)`
- **P10.** After `a := []int{1, 2, 3, 4}; b := a[1:3]; b = append(b, 9)`, what are `a` and `b`? *Hint:* what is `cap(b)`?
- **P11.** What are `len` and `cap` of `s := make([]string, 2, 8)`, and what does `s[2] = "x"` do? *Hint:* indexing checks one of the two.
- **P12.** Write `repeated(words []string) []string`, which returns the words that occur more than once, sorted. *Hint:* count in a `map[string]int`, then collect and sort.
- **P13.** What do `len("naïve")` and `len([]rune("naïve"))` return?

## 2. Break it → `_break/<name>/main.go`

Each of these breaks one rule from the notes on purpose. Meeting the message in a five-line program
means you'll know the cause when it turns up in a long one. Paste the exact message for each into `answers.md`. For run-time panics, also paste the first stack line that points into your file.

| Name | Make this happen |
|------|------------------|
| `nil-map-write` | Write to a map declared with `var m map[string]int` (run time) |
| `index-out-of-range` | Read `s[i]` from a 3-element slice, with `i := 5` (run time) |
| `append-unused` | Call `append(s, 1)` as a statement |
| `map-struct-field` | `m["a"].Count++` where the map's values are structs |
| `array-length` | `var a [3]int = [4]int{}` |
| `string-immutable` | `s := "hello"; s[0] = 'H'` |
| `pointer-arithmetic` | `p := &nums[0]; p++` |
| `struct-compare` | `==` on two values of a struct type with a `[]string` field |
| `bad-tag` | A field tagged `` `json:name` `` (no inner quotes). It compiles, so paste what `go vet` says |

## 3. Build (marked)

Put the logic in functions that `main` calls. Tests are optional in this unit, though encouraged, and required from unit 6.

### d1-slice-tools: slice operations by hand

Folder: `02-composite-data/d1-slice-tools/`

Write these yourself, without the `slices` package:

| Function | Behaviour |
|----------|-----------|
| `reverse(s []int)` | Reverses in place |
| `chunk(s []int, size int) [][]int` | `chunk([1..7], 3)` → `[[1 2 3] [4 5 6] [7]]`; size ≤ 0 → `nil` |
| `dedupe(s []string) []string` | Keeps the first of each value, in order |
| `removeAt(s []int, i int) []int` | Removes index i and keeps the order |

`main` demonstrates each one, then does the same with the `slices` package
(`slices.Reverse`, `slices.Chunk`, `slices.Compact`, `slices.Delete`).

**Done when:**
- [ ] The results are as in the table, including the short last chunk.
- [ ] Appending to `chunk`'s first chunk doesn't change the second chunk, and `main` proves it.
- [ ] A comment on `removeAt` says what happens to the caller's slice.
- [ ] Bonus: `slicetools_test.go` with a table-driven test for `chunk`.

**Explain** (comment at the top of main.go): Why does `chunk` need a three-index slice expression, and what goes wrong without it?

**If you get stuck:** section 2's four rules are the whole drill. Print `len` and `cap` of every chunk
while you work: those two numbers tell you whether the Done-when's append test can pass. For
`removeAt`, print the caller's slice after the call to see what your comment should say, and for
`dedupe`, remembering what you've already seen is a job for a map (section 1).

### d2-inventory: a stock keeper

Folder: `02-composite-data/d2-inventory/`

Read commands from standard input: `add NAME QTY`, `remove NAME QTY`, `show` and `history NAME`. Save this as `playground/stock.txt`:

```
add apples 10
add pears 4
remove apples 3
remove pears 9
sell apples 1
add apples x
remove pears 4
show
history apples
```

```
$ go run ./02-composite-data/d2-inventory < playground/stock.txt
line 4: cannot remove 9 pears: only 4 in stock
line 5: unknown command "sell"
line 6: bad quantity "x"
apples      7
history apples: +10 -3
```

**Done when:**
- [ ] The output matches the sample. The spacing in `show` may differ, but names are left-aligned and numbers right-aligned.
- [ ] Stock is a `map[string]int`; history is a `map[string][]int` of signed changes.
- [ ] An item that reaches 0 is removed with `delete`, so pears doesn't appear.
- [ ] `show` lists items sorted by name (`slices.Sorted(maps.Keys(stock))`).
- [ ] Each error names its line number, and processing carries on.

**Explain:** Why does `stock[name] += n` work for a name that isn't in the map yet?

**If you get stuck:** section 1's maps example uses every operation you need, including a map of slices
like the history. Split each line with `strings.Fields` and check the number of words before you index
into the result. `remove` must check the stock before it changes anything, so a refused removal leaves
both maps as they were.

### d3-anagrams: group anagrams

Folder: `02-composite-data/d3-anagrams/`

```
$ echo "listen silent enlist google tinsel banana inlets elgoog stone tones notes onset Listen" \
    | go run ./02-composite-data/d3-anagrams
5: enlist, inlets, listen, silent, tinsel
4: notes, onset, stone, tones
2: elgoog, google
```

**Done when:**
- [ ] The output matches the sample exactly.
- [ ] Words are lowercased, and a repeated word (`Listen`) counts once.
- [ ] The key is the word's runes, sorted; the groups are a `map[string][]string`.
- [ ] Groups print largest first, ties by first word. Words inside a group are sorted, and single words are skipped.
- [ ] Each output line is built with `strings.Builder` or `strings.Join`.

**Explain:** The map already holds every group. Why do you still have to sort before printing?

**If you get stuck:** the key is the word's runes in sorted order: convert to `[]rune`, sort, convert
back (section 1 covers `[]rune` and the `slices` package). Lower-case each word before anything else,
and remember the words you've seen so `Listen` doesn't join a group twice. The group order is the
notes' "by length, then A–Z" sort from section 1, with the group size in place of the length and the
first comparison reversed so the largest comes first.

### d4-json: field tags at work

Folder: `02-composite-data/d4-json/`

```go
type Product struct {
	ID         int      `json:"id"`
	Name       string   `json:"name"`
	PriceCents int64    `json:"price_cents"`
	Tags       []string `json:"tags,omitempty"`
	Internal   string   `json:"-"`
	secret     string
}
```

Encode a few products with `json.MarshalIndent` and print them. Decode this input into `[]Product` and print it with `%+v`:

```json
[{"id": 1, "name": "Pen", "price_cents": 150, "colour": "blue"},
 {"id": 2, "name": "Ink", "price_cents": 900, "tags": ["refill"]}]
```

Then decode the same input with a `json.Decoder` that calls `DisallowUnknownFields`, and print the error.

**Done when:**
- [ ] Keys in the output follow the tags. Empty `Tags` are left out, and `Internal` and `secret` never appear.
- [ ] `colour` is ignored by `json.Unmarshal` and rejected by the strict decoder.
- [ ] A test encodes a product, decodes it back, and checks the round trip.
- [ ] Every `Marshal`/`Unmarshal`/`Decode` error is checked.

**Explain:** Why doesn't `encoding/json` see the field `secret`, even if you gave it a tag?

**If you get stuck:** section 3 has this `Product` type in a complete program; run it first and compare
its output with what the task asks for. In the round-trip test, `Internal` and `secret` don't survive
the trip, so compare only the fields JSON carries, with `slices.Equal` for `Tags`, since `==` won't
compile on a struct with a slice field. [Unit 0's first real program](../00-workflow/NOTES.md#3-a-first-real-program)
shows the shape of a test.

### lab2-orders: Slices, Maps and Structs (GO7 Lab 2)

Folder: `02-composite-data/lab2-orders/`

Read order lines (CSV, with a header line) from standard input and summarise them. Save this as `playground/orders.csv`:

```
order,customer,sku,qty,unit_cents
A100,acme,PEN,10,150
A100,acme,INK,2,900
B200,bolt,PAD,5,320
A101,acme,PEN,4,150
C300,cobalt,INK,1,900
B200,bolt,PEN,3,150
C301,cobalt,PAD,x,320
D400,dune,PEN,0,150
E500,echo,PEN
```

```
$ go run ./02-composite-data/lab2-orders < playground/orders.csv
line 8: bad qty "x"
line 9: qty must be positive
line 10: want 5 fields, got 3
orders: 4
A100  acme     2 lines   $33.00
A101  acme     1 line     $6.00
B200  bolt     2 lines   $20.50
C300  cobalt   1 line     $9.00
customers by spend:
  acme       $39.00
  bolt       $20.50
  cobalt      $9.00
units by sku:
  INK    3
  PAD    5
  PEN   17
```

The three error lines go to standard error. With the argument `json`, print every order instead, as an indented JSON array in ID order. Here is the first element:

```
$ go run ./02-composite-data/lab2-orders json < playground/orders.csv 2>/dev/null
[
  {
    "id": "A100",
    "customer": "acme",
    "lines": [
      {
        "sku": "PEN",
        "qty": 10,
        "unit_cents": 150
      },
      …
    ],
    "total_cents": 3300
  },
  …
```

**Done when:**
- [ ] The output matches the sample. Errors go to stderr with their line numbers (the header is line 1), and a bad line never stops the run.
- [ ] `type Line struct` and `type Order struct` hold the data with JSON tags. Lines are a `[]Line` inside the order.
- [ ] Orders are grouped in a map keyed by order ID, and a second line for an existing order is added to *that* order. Either `map[string]*Order`, or read-modify-write with `map[string]Order`; say which in a comment.
- [ ] Money is `int64` cents throughout, formatted only when printed. No `float64` anywhere.
- [ ] Orders print in ID order; customers by spend, highest first, ties by name (`slices.SortFunc` with `cmp.Compare`); SKUs by name.
- [ ] Bonus: `orders_test.go` checks one order's total and the customer ranking.

**Explain:** If the map held `Order` values and you wrote `o := orders[id]; o.Lines = append(o.Lines, l)` without storing `o` back, what would be lost, and why?

**If you get stuck:** build it in stages and run each one against the sample: parse and validate the
lines first, with their error messages, then group them into orders, then the three summaries, and
the `json` mode last. How you store orders in the map comes down to section 1's three map rules and
section 4's table of what a copy shares; whichever you choose, print one order that has two lines early
on, to prove the second line was kept.

### hw1-logscan: Text Processing (GO7 HW 1)

Folder: `02-composite-data/hw1-logscan/`

A small log analyser with two commands, `report` and `redact`. Save this as `playground/access.log`:

```
2026-12-01T09:00:01Z INFO GET /api/orders 200 12ms
2026-12-01T09:00:02Z INFO GET /api/orders/42 200 8ms
2026-12-01T09:00:03Z WARN POST /api/orders 422 31ms
2026-12-01T09:00:04Z INFO GET /health 200 1ms
garbage line here
2026-12-01T09:00:05Z ERROR POST /api/payments 502 1840ms
2026-12-01T09:00:06Z INFO GET /api/orders 200 15ms
2026-12-01T09:00:07Z INFO GET /api/customers?id=7 200 22ms
2026-12-01T09:00:08Z WARN GET /api/orders/99 404 4ms
2026-12-01T09:00:09Z ERROR GET /api/payments 500 950ms
2026-12-01T09:00:10Z INFO GET /api/orders 200 11ms
```

**Part A: `report`.**

```
$ go run ./02-composite-data/hw1-logscan report < playground/access.log
requests: 10 (1 malformed: line 5)
by level: ERROR 2, INFO 6, WARN 2
by status: 2xx 6, 4xx 2, 5xx 2
top paths:
  /api/orders        4
  /api/orders/:id    2
  /api/payments      2
slowest:
   1840ms POST /api/payments
    950ms GET /api/payments
     31ms POST /api/orders
```

Paths are normalised before counting: the query string is dropped, and every all-digit segment becomes `:id`.

**Part B: `redact`.** Mask emails and 16-digit card numbers (written with spaces, dashes or neither), keeping a card's last four digits. Save the first two lines as `playground/notes.txt`:

```
$ go run ./02-composite-data/hw1-logscan redact < playground/notes.txt
Contact <email>, card **** **** **** 1234 or **** **** **** 0004.
Nothing secret here; ref 2026-12-01.
```

The input was:
```
Contact ada@example.com, card 4111 1111 1111 1234 or 5500-0000-0000-0004.
Nothing secret here; ref 2026-12-01.
```

**Done when:**
- [ ] Both outputs match the samples exactly. A missing or unknown command prints `usage: logscan report|redact` to stderr and exits with status 2.
- [ ] One `regexp.MustCompile` at package level parses a log line, with **named groups**, read through `SubexpIndex`. No `strings.Split` for parsing.
- [ ] Normalising the path uses `strings.Cut` for the query and a regexp replace for the digits.
- [ ] Counts live in maps; the top-3 lists come from sorting slices of small structs. Ties in "top paths" are broken by path, A–Z.
- [ ] The report is rendered by `text/template` from a `Report` struct, not by a chain of `Printf`s.
- [ ] `redact` uses `ReplaceAllStringFunc` for cards, and the date line is left alone.
- [ ] Bonus: tests for path normalisation and redaction.

**Explain:** Go's `regexp` guarantees linear-time matching. What feature common in other regex engines does it give up for that, and why does the guarantee matter for a server that matches user input?

**If you get stuck:** start with the log-line pattern alone. Write it in a raw string, try it on every
sample line, and print the named groups before you count anything; `logLine` in section 5 is the same
idea with fewer fields. Fill the `Report` struct and check it with `%+v` before you write the template.
For `redact`, `ReplaceAllStringFunc` hands your function the whole match, so take the last four digits
from that string, and try your card pattern on the date line too.

### ex3-wordfreq: Word Frequency

Folder: `02-composite-data/ex3-wordfreq/`

Read a text from standard input until the input ends and print its most frequent words: a summary line,
then the top N words, one per line, with rank, word, count and a bar of `*`, one per occurrence. Sort by
count, highest first; words with equal counts appear in alphabetical order. Save this as
`playground/proverb.txt`:

```
Go is fun. Go is fast!
Is Go simple? Simple is not easy; easy is not simple,
"Don't panic" - the Go proverb says: don't panic.
```

```
$ go run ./02-composite-data/ex3-wordfreq < playground/proverb.txt
25 words, 12 different
 1. is         5 *****
 2. go         4 ****
 3. simple     3 ***
 4. don't      2 **
 5. easy       2 **
 6. not        2 **
 7. panic      2 **
 8. fast       1 *
 9. fun        1 *
10. proverb    1 *
$ go run ./02-composite-data/ex3-wordfreq 3 < playground/proverb.txt
25 words, 12 different
 1. is         5 *****
 2. go         4 ****
 3. simple     3 ***
```

**Done when:**
- [ ] A word is a run of letters, digits and apostrophes. Words compare in lower case, and apostrophes at either end are dropped (`"Don't` counts as `don't`).
- [ ] The summary line `25 words, 12 different` and the ranked lines match the sample run above, including the alphabetical order of ties.
- [ ] N comes from the first argument and defaults to 10. A non-positive or non-numeric N prints an error to stderr and exits with status 2. Fewer than N words prints them all.
- [ ] Splitting uses `strings.FieldsFunc`; sorting uses `slices.SortFunc` with `cmp.Compare`. Counting uses a `map[string]int`.
- [ ] Text processing (split, rank) is in its own file, apart from `main.go`.

**Explain:** Why does `ranked[:min(top, len(ranked))]` need the `min`, and what would happen without it when the text has 3 different words and N is 10?

**If you get stuck:** `strings.FieldsFunc` splits wherever your function returns true, so yours returns
true for every rune that is not a letter, a digit or an apostrophe (unit 1's section 2 lists the
`unicode` functions). Lower-case and trim apostrophes after splitting, and skip a word that ends up
empty. The ranking is the "by length, then A–Z" sort from section 1 of the notes, with the count in
place of the length and the highest count first.
