# TODO — builder round b52: `24SPILL-P6` (`G-DUR-a`) and `24SPILL-P7` (`G-KSP-b`)

*Parent `b90f4a42` (reviewer r49). Two rows, both **OPEN · BUILDER**, both gated RED by the reviewer.
`REVIEW-r49-*.md` §8 is the directive.*

---

## 0. THE MEASURED RED BASELINE (run before a line was changed)

```
$ go test -tags gate -count=1 -p 1 -run TestGDURa ./gates/durable-channel/
G-DUR-a FAILED (24SPILL-P6) — 2 of 5 arms
  guard answers a verdict this layer can read           degraded=false  152 bytes  clean
  guard replies outside its declared vocabulary         degraded=true   453 bytes  ***DISCLOSES*** (verbatim)
  guard host returns 500 with the content in its body   degraded=true   277 bytes  ***DISCLOSES*** (verbatim)
  no guard host at all                                  degraded=true   152 bytes  clean
  RAW CONTROL                                           degraded=false  152 bytes  ***DISCLOSES*** (verbatim)

$ go test -tags gate -count=1 -p 1 -run TestGKSPb ./gates/knowledge-spill/
G-KSP-b FAILED (24SPILL-P7) — 6 of 8 poisoned columns
  10 columns discovered, 8 poisoned, 6 produced an error
  corpus_chunk.{loc_start,loc_end,loc_page}         -> Retrieve  ***DISCLOSES THE CELL***
  corpus_chunk_source.{loc_start,loc_end,loc_page}  -> Retrieve  ***DISCLOSES THE CELL***
  corpus_chunk_source.seq / corpus_embedding.dim    -> clean
  corpus_fts_data.id / corpus_fts_docsize.id        -> not injectable
```

**The control bites in both, the denominators are recorded, and both matrices are what the reviewer
measured.** Re-measure the SAME numbers after the fix (b51's law: prove the green is not bought by the
denominator moving).

---

## 1. THE CLASS CENSUS, RUN FIRST — because a fix at one site is a hypothesis about a CLASS

### 1a. Producers of the durable channel (re-run, not inherited — pass 82's law)

`grep -rn --include='*.go' 'log/slog|os.Stderr|os.Stdout|"log"'` over `services api core cmd`, non-test:

| package | producer | in `cmd/scd`'s build? |
|---|---|---|
| `services/guard` | `log/slog` (`content.go:17`) | **yes** — `24SPILL-P6` |
| `cmd/scd` | `log` (9 files) | yes — the child itself |
| `cmd/superd` | `log`, `os.Stderr` | **no** — the supervisor, a different channel with a different owner (`gates/durable-channel` §6) |

Two producers in the child. Matches `G-DUR-b`'s census exactly. **Nothing else in `services/`, `api/`,
`core/` reaches process stdio.**

### 1b. Foreign bytes → the durable channel (`24SPILL-P6`'s class)

| site | foreign bytes | destination | verdict |
|---|---|---|---|
| `services/guard/content_ollama.go:69` | the guard host's WHOLE non-200 body (`%s`) | `content.go:129` `g.log.Error("err", err)` | **LEAKS — fix** |
| `services/guard/content_ollama.go:87` | the guard model's reply (`%q`, 120-char cap) | same | **LEAKS — fix** |
| `services/guard/content_ollama.go:~80` | `json.Unmarshal` failure over the host's reply | same | **member — `SyntaxError` quotes one offending character. Fix by the same route.** |
| `services/guard/content_ollama.go:63` | `url.Error` from `http.Client.Do` | same | product-composed URL **unless the host redirects** — see §4 |
| `services/inference/ollama.go:153` | the reasoning engine's whole non-200 body | **`http.Error` / `sw.event("error")` ONLY** | **RE-VERIFIED AT HEAD, still clear.** `verbs.go:207`/`:294`/`:220`/`:307`. The operator's HTTP + SSE channel IS resolution (B)'s destination — **withholding it here would MOVE IN THE WRONG DIRECTION** and is deliberately not done. |
| `cmd/scd/provision_ingest.go:115` | the ingest subprocess's `CombinedOutput` | log | **already withheld by b50** (`opaque.Wrap`) — verified at HEAD |
| `services/guard` `verdict.Categories` | the guard model's reply lines | `ScreenOutcome` only — never logged | not a member |

### 1c. Corpus cells → an error (`24SPILL-P7`'s class)

Mechanism: `database/sql`'s `convertAssign` composes the offending value with `%q` **whenever the
destination is numeric**. So the class is *every numeric scan destination on the corpus read path*, which
is NOT the same set as "every INTEGER-declared column" (a TEXT column scanned into an `int` is a member;
an INTEGER column scanned into a `string` is not).

Enumerated over `services/knowledge`, non-test:

| scan | numeric destinations | member? |
|---|---|---|
| `store.go:510` `Retrieve` main scan | `Locator.Start/End/Page` (3) | **YES — arm B, no withholding at all on this path** |
| `store.go:609` `chunkSources` | `Locator.Start/End/Page` (3) | **YES — arm A, b51's withheld identity sits in the same line** |
| `store.go:439` `Query` (record) | `seq int64` | record path, not corpus; `data` is `[]byte` and never fails. **Not this row — logged as a hole.** |
| `record_chain.go` × 9 | counts, seqs, hashes | record path, product-written values. Not corpus. |

`Chunk.IngestTime` is a **`string`** (column `ingest_time TEXT`) — not a numeric destination, not a member.
`corpus_embedding.dim` and `corpus_chunk_source.seq` are never scanned on this path, which is why the gate
measured them clean. **Exactly six sites, and the gate found exactly six columns.**

---

## 2. THE WORK, PRIORITISED

| # | item | blocks | state |
|---|---|---|---|
| 1 | `24SPILL-P7`: `intCell` — a corpus INTEGER cell is scanned through `sql.Scanner`, so the DRIVER never formats it | `G-KSP-b` | **DONE** |
| 2 | `24SPILL-P7`: apply it at all 6 numeric destinations (both frames) | `G-KSP-b` | **DONE** |
| 3 | `24SPILL-P6`: `guardHostError` — the guard host's bytes become an `opaque.Ref` where they are BORN | `G-DUR-a` | **DONE** |
| 4 | `24SPILL-P6`: apply it at all 3 host-content sites in `Classify` | `G-DUR-a` | **DONE** |
| 5 | `24SPILL-P6`: `CheckRedirect` → `ErrUseLastResponse`, so host bytes cannot enter a `url.Error` | the class | **DONE** |
| 6 | re-run `G-KSP-a`, `G-OPLOG-*`, `G-DUR-b`, `gates/guard-output`, `gates/L2.2`, `gates/known-set` for rot | acceptance | **DONE** |
| 7 | `REPORT-24SPILL-P6-P7-builder.md` with `## HOLES` | the reviewer | **DONE** |

**Ordering rationale.** P7 first: it is one package, one mechanism, and its gate is the cheaper of the two
to re-run. P6 second because its gate drives a subprocess per arm.

---

## 3. THE TWO MECHANISMS, AND WHY EACH IS THE ONE

### `24SPILL-P7` — REMOVE THE COMPOSITION, DO NOT SCRUB AFTER IT

The row's fix shape is *"a `rows.Scan` error over corpus columns must be reduced to its SHAPE … before it
reaches a logger, or withheld whole"*. Three candidate mechanisms, and the difference matters:

- **(i) withhold the whole cause behind `opaque`** — loses "no such table", which is the one thing an
  operator diagnosing this genuinely needs and which `G-KSP-a`'s own design leans on. Rejected.
- **(ii) detect a Scan error and rewrite it** — string-matching stdlib error text, because
  `database/sql` does not export the type. A scrubber that has to be right about every future stdlib
  message, which is `docs/04` #3. Rejected.
- **(iii) never let the driver format the cell.** `convertAssign` composes the value **only** on the
  numeric-destination path; a destination implementing `sql.Scanner` is handed the raw `driver.Value` and
  `database/sql` formats nothing. **The leak is removed at its mechanism rather than filtered after it.**
  CHOSEN.

`database/sql` still wraps a Scanner's error as ``sql: Scan error on column index %d, name %q: %w`` — index
and column NAME, both taken from the product's own SELECT, both product-fixed. The shape survives; the value
does not.

### `24SPILL-P6` — WITHHOLD WHERE THE BYTES ARE BORN, NOT WHERE THEY ARE PRINTED

`H-b50-7`'s law, applied one package over: the perimeter is a property of the VALUE, enforced at its source
type. The bytes are born in `Classify`, from `resp.Body`. Every error `Classify` composes out of them
carries an `opaque.Ref` instead, so **every** renderer — this logger, a future logger, a `%v` in a caller
that has never heard of this package — gets the withheld form.

**NOT the alternatives:**

- **not "hand the guardrail a writer"** — that is silence, and `G-DUR-a`'s clause 2 + `docs/01` §6 make a
  guardrail that stops logging by stopping degrading RED rather than green.
- **not "truncate harder"** — `firstLineForOperator`'s 120-byte cap is already there and the canary
  survived it intact. A length bound is not a perimeter.
- **not "scrub the reply"** — b50's own recorded reason for withholding the ingest output WHOLE: a filter
  has to be right about every future message, and a filter that misses reports success.

---

## 4. HOLES

**`H-b52-1` — the handle on the durable channel correlates with NOTHING, and that is `24GUARD-P3`, not
this fix.** Resolution (B) is *"the operator gets a count and an opaque handle"*, and b50's ingest fix
puts the handle on BOTH channels (`log.Printf` … `%v` of the ref; `http.Error` … `"["+Handle()+"]"`). Here
the guard's degrade outcome reaches the operator through `ScreenOutcome.Note` — and `24GUARD-P3` (HIGH,
**OPEN · REVIEWER**, status = Dave's) measured that the degrade path has **no wire carrier at all**:
`screenedEvent` renders `Note` only on the Blocked branch. So there is no operator-side channel to put the
handle on. **I did not add one.** Putting the handle into `Note` would be picking an answer to `24GUARD-P3`
— an open row in another lane — and `gates/durable-channel` §6 explicitly excludes "where the operator's
copy goes" from this unit. The handle becomes correlatable for free the day `24GUARD-P3` is resolved.

**`H-b52-2` — the transport error was closed by REMOVING A CHANNEL, not by withholding, and that is a
judgement call worth checking.** `http.Client.Do` returns a `*url.Error` carrying the request URL. That URL
is product-composed — *unless the host redirects*, because the client follows redirects and the final URL
is then chosen by the host. Host-chosen bytes in a `url.Error` are a member of this class by my own stated
hypothesis. Withholding the transport error would have cost a real diagnosis ("connection refused") to buy a
speculative leak, so instead the guard's client now refuses to follow redirects
(`CheckRedirect` → `http.ErrUseLastResponse`): a 3xx becomes an ordinary non-200 and takes the withheld
path that already exists. **A second, independent reason it is right:** following a redirect would send the
operator's assembled answer to a host the loadout never pinned. Ollama does not redirect, so nothing in
the field changes. **If the reviewer thinks this is out of the row's scope, the withholding fix stands
without it and `G-DUR-a` is green either way.**

**`H-b52-3` — the record path has the identical numeric-scan mechanism and is NOT fixed.** `store.go:439`
scans `record.seq` into an `int64`; a poisoned `seq` would compose the cell into a Scan error the same way,
and `Query`'s errors reach the same channel. It is not fixed because (a) `record` rows are written by the
product, not by ingestion — nothing outside the appliance chooses that value, so the *class* argument
("bytes that came out of the operator's documents") does not reach it; (b) `G-KSP-b`'s perimeter is the
corpus read path in as many words. **It is one `intCell` away if the reviewer wants it, and I would rather
say so than have it found.**

**`H-b52-4` — `Retrieve`'s FTS `MATCH` composition still puts `q.Text` into a driver error
(`store.go:503`), and that is `H-b51-1`/`H-r48-1`, still DEFERRED to Dave.** Untouched, deliberately. The
perimeter as WRITTEN (*"the operator's corpus or mission"*) and as ENUMERATED (*"paths, filenames, chunk
and document IDs"*) disagree, and fixing it picks the answer. **Third consecutive round in which a builder
or reviewer has raised this and declined to act.**

**`H-b52-5` — `rows.Err()` is still returned bare on both corpus paths.** `store.go:521` and
`store.go:614`. An iteration error from the driver is not known to embed a cell (the value-formatting
happens in `convertAssign`, which `rows.Err()` does not reach), but I did not PROVE that over the driver's
whole error surface — I proved the six scan sites. Stated as an unmeasured edge rather than a cleared one.

**`H-b52-6` — `intCell` mirrors `convertAssign`'s ACCEPTANCE exactly, and I had to read stdlib source to
know what that was.** `*int` accepts `int64`, and otherwise stringifies the driver value and runs
`strconv.ParseInt(s, 10, 64)`; `NULL` is an error. `intCell.Scan` does the same, so the only observable
difference is the error TEXT. **If a future Go release widens `convertAssign`, this narrows silently.**
There is no gate on that equivalence and I could not write one that would count.

**`H-b52-7` — `G-DUR-b` declares `services/guard` and its own text says "this entry should be deleted when
`G-DUR-a` goes green". `G-DUR-a` is now green and `services/guard` is STILL A PRODUCER.** The declaration
is not stale in the way its text anticipates: the reviewer expected the fix to remove the producer, and the
fix withholds the payload instead — which `gates/durable-channel` §5 explicitly allows ("a builder who
fixes the payload without removing the producer is green on both"). **The entry must NOT be deleted.** Its
REASON text is now wrong, though, and the builder does not edit gates. Handed back.

**`H-b52-8` — nothing in the compiler carries either fix, and both contracts say so about themselves.**
A contributor who writes `&c.Locator.Start` in a new corpus scan, or `fmt.Errorf("%s", raw)` in a new guard
path, reintroduces the finding with no compile error. Both fixes make the leaking form the ODD one out
rather than impossible — the same residual `corpusReadError` has, and the same one `H-b51-4` named. The
answer to it was a MUTANT last round, and that is the reviewer's to write.
