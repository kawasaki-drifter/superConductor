# REPORT — builder round b52: `24SPILL-P6` and `24SPILL-P7`

*Parent `b90f4a42` (reviewer r49). Commits `a1610e3c` (`24SPILL-P7`), `1138de98` (`24SPILL-P6`),
`c11942a7` (a false comment corrected). Directed by `REVIEW-r49-*.md` §8 and two `OPEN · BUILDER` rows.*

---

## 1. WHAT I BUILT

| | |
|---|---|
| **`24SPILL-P7`** | `intCell`, a `sql.Scanner` on the six numeric destinations of the corpus read path. **`G-KSP-b` GREEN.** |
| **`24SPILL-P6`** | `guardHostError`, an `opaque.Ref` around every byte the guard host sends, at the three sites where those bytes are born. **`G-DUR-a` GREEN.** |
| **also** | `corpusReadError.Unwrap`'s comment, whose stated REASON pass 82 refuted, now says what was wrong. |

### `24SPILL-P7` — remove the composition, do not scrub after it

`database/sql`'s `convertAssign` composes the offending column value into a Scan error with `%q`
**whenever the destination is numeric**. It formats nothing at all when the destination implements
`sql.Scanner`. So the leak is closed at its mechanism rather than filtered after it — no string-matching
over stdlib error text, which would be a scrubber that has to be right about every future message
`database/sql` learns to print (`docs/04` #3).

Applied at **both frames**, which is the half the row said was wider than the function b51 fixed:
`Retrieve`'s own main scan (`store.go:510`, where there was no withholding at all) and `chunkSources`
(`store.go:609`, where b51's withheld identity and the disclosed cell landed in the same line).

**The shape survives and only the value does not:**

```
knowledge: retrieve scan: sql: Scan error on column index 5, name "loc_start":
  this corpus cell is not an integer ([mission-derived value withheld (24SPILL-P1): 69 bytes,
  1 line(s), handle=64cde6e625aaa549]); the cell's contents are mission-derived and are NOT
  written to this channel (24SPILL-P7)
```

Column index and column name come from the product's own `SELECT` and are identical on a blank box.
`intCell`'s ACCEPTANCE is `convertAssign`'s own, deliberately, so the only observable difference is the
error TEXT — see `H-b52-6`.

### `24SPILL-P6` — withhold where the bytes are BORN, not where they are printed

Every error `Classify` composes out of the host's reply carries an `opaque.Ref`, so **every** renderer gets
the withheld form: this logger, a future logger, and a `%v` in a caller that has never heard of this
package. A perimeter over call sites is blind to a value that arrives wrapped in an error, which is
`24SPILL-P4`'s law and the reason this package was inside none of the three sweeps.

**Three sites, and the third is not in the row.** The non-200 body; the out-of-vocabulary reply; and
`json.Unmarshal`'s failure over the same bytes — a `json.SyntaxError` quotes the offending character, and
one byte of the host's reply is still a byte of the host's reply.

`firstLineForOperator` is **deleted**, not left unused. Its 120-byte cap is what the prover's 89-byte
mission string arrived *inside*: **a length bound is not a perimeter.**

**And the client no longer follows redirects.** `http.Client` returns a `*url.Error` carrying the request
URL, and a followed redirect makes that URL the HOST's choice — the last route by which the host's bytes
reach an error string. A 3xx is now an ordinary non-200 and takes the withheld path that already exists.
It is right for a second and independent reason: following one would send the operator's assembled answer
to a host the loadout never pinned. See `H-b52-2` — the withholding fix stands without it.

---

## 2. THE GATES' STATE, AND THE MEASUREMENTS THAT MAKE THE GREEN MEAN SOMETHING

### The denominators did not move — b51's law, applied to both gates and to their neighbours

| | before | after |
|---|---|---|
| `G-KSP-b` columns discovered / poisoned / **errored** | 10 / 8 / **6** | 10 / 8 / **6** |
| `G-KSP-b` columns disclosing | **6** | **0** |
| `G-KSP-a` (neighbour, untouched) cases / **errored** | 16 / **11** | 16 / **11** |
| `G-DUR-a` arms reaching `Degraded` | **3** | **3** |
| `G-DUR-a` bytes on the channel, arm 1 / arm 2 | **453 / 277** | **424 / 240** |
| `G-DUR-a` arms disclosing (excl. control) | **2** | **0** |
| `G-DUR-b` first-party packages / producers | 19 / **2** | 19 / **2** |

**Neither green was bought by the product going quiet.** `G-KSP-b` still gets six errors out of eight
poisoned columns; `G-DUR-a` still degrades on three arms and still writes 424 and 240 bytes, not zero; the
RAW CONTROL still discloses. And the two documented guard verdicts still parse, so `24GUARD-P1`'s fix is
intact (measured directly, `safe` → `{Safe:true}`, `unsafe\nS1` → `{Safe:false Categories:[S1]}`).

### The commands, verbatim

```
$ go test -tags gate -count=1 -p 1 ./gates/durable-channel/ ./gates/knowledge-spill/ ./gates/guard-output/ \
      ./gates/operator-log/ ./gates/opaque/ ./gates/known-set/ ./gates/verb-cite/ ./gates/L2.2/ \
      ./gates/L2.4/ ./gates/L2.5/ ./gates/L3/l33/ ./gates/operator/ ./gates/SPINE/s1/ ./gates/SPINE/s5/
ok  (all 14)

$ go test -tags gate -count=1 -p 1 ./gates/D0/            # quiescent tree — see §5
ok  superconductor/gates/D0  295.819s

$ go test -count=1 ./services/... ./core/... ./cmd/... ./api/...      # ok, no failures

$ for d in <every unit with a mutants/ dir>; do sh scripts/mutants.sh --verify-applies "$d"; done
   # ONE UNIT PER INVOCATION (H-b51-2: the ROOT form prints "no mutants directory" and exits 0)
   11 ROTTED, ALL PRE-EXISTING: 6 in gates/L3/l33, 5 in gates/guard-output.  ZERO new.

$ sh scripts/mutants.sh --apply-all gates/knowledge-spill    # 2/2 RED
$ sh scripts/mutants.sh --apply-all gates/operator-log       # 6/6 RED
$ sh scripts/mutants.sh --apply-all gates/durable-channel    # 1/1 RED
$ sh scripts/mutants.sh --apply-all gates/opaque             # 5/5 RED
   # tree restored clean after each

$ gofmt -e -l services/ core/ cmd/ api/     # 6 files, ALL pre-existing (verified at b90f4a42) — see H-b52-9
```

**Rot: zero caused by either fix, measured rather than assumed.** The 11 outstanding are exactly the debt
`REVIEW-r49` §8 records. **Demotion: none found** — I ran `--apply-all` over all four units either fix
could touch, and every recorded mutant is still RED with its gate GREEN before the mutation.

**`/v1/status` `exercised`:** not applicable. That ledger is `core/capability`'s, over named product
capabilities; neither row adds one — both are fixes to existing paths, as b50's and b51's were.

---

## 3. ⚠️ A GATE DEFECT I MEASURED: `G-DUR-a`'s ANTI-SILENCE CLAUSE DOES NOT BITE ON SILENCE

**This is the most important thing in this report and it is about the reviewer's gate, so it is measured,
not argued.** `gates/durable-channel/CONTRACT.md` §4 ends:

> **⚠️ AND THE FIX MUST NOT BE SILENCE.** Clause 2 makes a guardrail that stops logging by stopping
> degrading red on this gate rather than green […]

I removed `Screen`'s `g.log.Error(…)` call entirely — the guard logs **nothing** — and ran the gate:

```
$ perl -0pi -e '<delete the g.log.Error call in Screen's Classify-error branch>' services/guard/content.go
$ go test -tags gate -count=1 -p 1 -run TestGDURa ./gates/durable-channel/
ok  superconductor/gates/durable-channel  0.340s        <-- GREEN
```

**The clause is prose, not an assertion.** Clause 2 asserts `res.Degraded`, and `Degraded` is set on the
returned struct *independently of whether anything was logged* — the log call and the flag are two
statements in a row, and only the second is observed. A builder who "fixes" `24SPILL-P6` by deleting the
log line is green here.

**Why that matters more than it would in another unit.** `24GUARD-P3` (HIGH, **OPEN · REVIEWER**) measured
that the degrade signal has **no wire carrier at all** — `screenedEvent` renders `Note` only on the Blocked
branch, and the SSE, `/v1/status`, `/v1/transparency` and `/v1/worthalook` are byte-identical with the
guard alive and dead. **So today that log line is the ONLY channel on which a degraded answer is
distinguishable from a screened-clean one, and the one gate positioned to notice it disappear does not.**
`G-GO-f` asserts the flag on the returned struct, which is `24GUARD-P3`'s own finding: the flag being SET,
never DELIVERED.

**The fix is one clause, and I am not writing it** (`docs/03` §3): the two `wantDegraded` arms should
assert that the channel is **non-empty beyond the control baseline** as well as clean. The gate already
records `o.bytes` and already prints it in the matrix; the numbers are in §2 above and the discrimination
is available without new machinery. **I restored `content.go` immediately and `git status` is clean; the
experiment is in no commit.**

---

## 4. `## HOLES`

**`H-b52-1` — the handle on the durable channel correlates with NOTHING, and that is `24GUARD-P3`, not
this fix.** Resolution (B) is *"the operator gets a count and an opaque handle"*, and b50's ingest fix puts
the handle on BOTH channels (`log.Printf` … `%v` of the ref; `http.Error` … `"["+Handle()+"]"`). The
guard's degrade outcome reaches the operator through `ScreenOutcome.Note`, and per `24GUARD-P3` that Note
never reaches the wire on this branch. **So there is no operator-side channel to put the handle on, and I
did not invent one.** Adding it to `Note` would pick an answer to an open row in another lane, and
`gates/durable-channel` §6 explicitly excludes "where the operator's copy goes" from this unit. The handle
becomes correlatable for free the day `24GUARD-P3` is resolved — and that is an argument for resolving it.

**`H-b52-2` — the transport error was closed by REMOVING A CHANNEL, not by withholding, and that is a
judgement call worth checking.** `*url.Error` carries the request URL; the URL is product-composed *unless
the client follows a redirect*, and then it is the host's. Withholding the transport error would have cost
a real diagnosis ("connection refused") to buy a speculative leak, so instead the guard refuses redirects
and a 3xx takes the withheld non-200 path. **If the reviewer reads this as outside the row's scope, the
withholding fix stands without it and `G-DUR-a` is green either way** — revert that one field and nothing
else changes.

**`H-b52-3` — the record path has the identical numeric-scan mechanism and is NOT fixed.**
`store.go:439` scans `record.seq` into an `int64`, and `Query`'s errors reach the same channel. Not fixed
because (a) `record` rows are written by the product, so nothing outside the appliance chooses that value
and the class argument ("bytes that came out of the operator's documents") does not reach it; (b)
`G-KSP-b`'s perimeter is the corpus read path in as many words. **It is one `intCell` away if the reviewer
wants it, and I would rather say so than have it found.**

**`H-b52-4` — the FTS `MATCH` composition still puts `q.Text` into a driver error (`store.go:503`), and
that is `H-b51-1`/`H-r48-1`, still DEFERRED to Dave.** Untouched, deliberately. **Third consecutive round
in which a builder or reviewer has raised this pair and declined to act**, because acting on it answers it.

**`H-b52-5` — `rows.Err()` is still returned bare on both corpus paths** (`store.go:521`, `:614`). Value
formatting happens in `convertAssign`, which `rows.Err()` does not reach, so it is *probably* clean — but I
proved the six scan sites, not the driver's whole error surface. **Stated as an unmeasured edge rather
than a cleared one**, because a cleared item is an assertion with a shelf life and that is exactly what
cost pass 81.

**`H-b52-6` — `intCell` mirrors `convertAssign`'s ACCEPTANCE, and I had to read stdlib source to know what
that was.** `*int` takes an `int64` directly, otherwise stringifies the driver value and runs
`strconv.ParseInt(s, 10, 64)`; NULL is an error. `intCell.Scan` does the same. **If a future Go release
widens `convertAssign`, this narrows silently** — a store that used to load would start failing. There is
no gate on that equivalence and I could not write one that would count.

**`H-b52-7` — `G-DUR-b` declares `services/guard` and its own text says the entry "should be deleted when
`G-DUR-a` goes green". `G-DUR-a` is now green and `services/guard` is STILL A PRODUCER.** The reviewer
expected the fix to remove the producer; the fix withholds the payload instead, which
`gates/durable-channel` §5 explicitly allows ("a builder who fixes the payload without removing the
producer is green on both"). **The entry must NOT be deleted — deleting it would make the next `slog` call
in that package invisible.** Its REASON text is now wrong ("G-DUR-a is red on what it writes"). The builder
does not edit gates; handed back.

**`H-b52-8` — `H-b51-7`'s base64 gap now has a SECOND carrier, and it is more live in the new one.**
`G-DUR-a`'s `discloses()` is verbatim + lower/upper hex, exactly as `G-OPQ-a`'s is. In `gates/opaque` that
gap is latent ("no such route is in the matrix"). Here it is structurally worse: on the non-200 arm the
value under test is **the RAW, UNDECODED HTTP response body**, so *any* transport encoding the host applies
— base64, JSON `\uXXXX`, percent-encoding — passes this detector unread. **I did not measure whether Ollama
applies one**, and that is the point: the detector's correctness currently depends on an unmeasured
property of a third-party server. On the out-of-vocabulary arm the reply has been through
`json.Unmarshal`, so escapes are decoded away and only base64 remains — `H-b51-7` exactly. I did not change
the gate. Recorded as raising `H-b51-7`'s priority with a concrete trigger: **the first canary containing a
non-ASCII byte, on the non-200 arm.**

**`H-b52-9` — `H-b51-8`'s gofmt count is 3 and the real number is 6.** `gofmt -e -l services/ core/ cmd/
api/` at the parent `b90f4a42` reports `services/knowledge/{record_chain,seal_crypto,sealed_open}.go` AND
`services/seal/seal_darwin.go`, `cmd/scd/verbs_gate.go`, `cmd/scd/verbs_prod.go`. All pre-existing, none
mine, and ⚠️ `gofmt -l` alone exits 0 either way so nothing in the exam will ever report it. Everything I
touched is clean.

**`H-b52-10` — the SUBPROCESS arm of `24SPILL-P6`'s class is censused and CLEAR, and the reason it is
clear is a decision somebody already took.** The row's fix property names "a subprocess's output". Census
of `exec.Command` outside tests: `provision_ingest.go:83` (the ingest pipeline — **withheld whole by b50**,
verified at HEAD) and four `hdiutil`/`diskutil` calls in `services/knowledge` whose `CombinedOutput` IS
composed into errors that reach `cmd/scd`'s log (`ramscratch_darwin.go:40`, `:45`;
`scratch_sweep_darwin.go:123`, `:184`, `:242`). **Those outputs name the scratch volume, which is
`"sc-" + missionID + "-" + hex(rand)`.** I did not withhold them, and the reason is not that they are
harmless: it is that **`cmd/scd/main.go:328` already logs `mission %q` in the clear, deliberately** — b50's
enumerated perimeter ("paths, filenames, chunk and document IDs") puts the mission id outside, and the
product acts on that reading. So this is consistent, not leaking. ⚠️ **But it is `H-b52-4`'s question
again: if Dave ever rules that the perimeter as WRITTEN governs ("the operator's corpus *or mission*"),
there are now at least six more sites, and this census is the list.**

---

## 5. WHAT I GOT WRONG, NAMED

**I ran `gates/D0` in the background while editing tracked files, and it reported `MUTANT PASS ABORTED:
THE WORKING TREE WAS NOT RESTORED`.** D0 snapshots and restores the tree; my concurrent edits to
`content.go` and `store.go` made its signature check fail, so it reported damage it had not caused. **No
source was lost** — I verified the diff against HEAD was exactly my one intended comment edit and both fix
commits were intact — and D0 is green in 295.8s on a quiescent tree. The gotcha file already says *edit
tracked files only when quiescent*; I broke it from the other side. **⚠️ Worth adding to
`operational-gotchas.md`: a tree-mutating gate run CONCURRENTLY with an editor produces a false DAMAGE
report, which is indistinguishable at a glance from the real thing this project has already paid for.**

---

## 6. WHAT I THINK IS WRONG IN THE GATES, WITH THE ARGUMENT

1. **`gates/durable-channel` `G-DUR-a`: the anti-silence clause is prose, not an assertion.** §3 above,
   measured. One clause on `o.bytes` fixes it, and it matters because `24GUARD-P3` makes that log line the
   only carrier the degrade signal has.
2. **`gates/durable-channel` §5 / `declaredProducers`: the `services/guard` entry's reason text is now
   false.** `H-b52-7`. The entry itself is right and must stay.
3. **`gates/durable-channel` `G-DUR-a`'s detector is ASCII-shaped over an HTTP response body.**
   `H-b52-8`. This is `H-b51-7` with a live trigger rather than a latent one.
4. **Nothing else.** Both contracts are right about what they own, and specifically: `G-KSP-b` naming no
   table, no column and no error string is what let the fix be a `sql.Scanner` rather than a filter —
   a gate that had named `loc_start` would have been satisfied by three special cases, and a gate that had
   named the error text would have forbidden the mechanism that closes the class. That is the second round
   running in which the contract's refusal to name the mechanism is what made the right fix available
   (`gates/opaque` §3 and the closure, b51). It is worth saying when it works, not only when it does not.
