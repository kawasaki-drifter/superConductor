# TODO — `24REC-P9` (HIGH): the write path's published set must not be a proper subset of the boot verifier's

*Builder pass. Gate: `gates/record-wiring` `G-REC-f`, authored RED at `2224ab8b` (r46). Parent `99fdbfa5`.*

---

## 1. What the gate asks, in its own words

> the set of tampers the appliance's **WRITE PATH publishes** must not be a **proper subset** of the set its
> **BOOT-TIME VERIFIER detects**

and the instruction that comes with it, twice, from the row and from `CONTRACT.md` §3.1:

> **The fix must not narrow to "also check row hashes on append": that is the same mistake one class further
> along.** The property is the RELATION between the two detectors.

So the fix is not "add a check". The fix is **make the writer's chain assertion and the verifier's chain
assertion THE SAME CODE**, so a future class added to one is added to both by construction.

## 2. The gap, measured off the source

| check | `anchorAgreementTx` (writer) | `VerifyRecord` (boot) |
|---|---|---|
| anchor absent + rows present | ✅ | ✅ |
| anchor absent + keyed (wipe) | ✅ | ✅ |
| anchor MAC not authentic | ✅ | ✅ |
| `count != anchorCount` | ✅ | ✅ |
| stored tail != anchor tail | ✅ | ✅ |
| seq discontinuity | ✅ | ✅ |
| **chain break (`prev_hash` link)** | ❌ | ✅ |
| **row hash mismatch (contents edited)** | ❌ | ✅ |

Exactly the two classes that need the rows' `data` READ. Everything the writer has is an aggregate over
columns an attacker does not have to touch.

## 3. THE FORK, AND IT IS A COST FORK — SO IT IS MEASURED, NOT ARGUED

`24REC-P9`'s row is explicit that *"unlike `24REC-P8`, the cost argument is NOT falsified here"*, and `b45`
rejected a per-append chain walk on cost. Measured here before choosing (scratch test, deleted; N rows of a
~2 KB envelope, warm page cache, this box):

```
N=100     1 append (today)=244µs   VerifyRecord walk=474µs     ratio=2x
N=1000    1 append (today)=191µs   VerifyRecord walk=2.898ms   ratio=15x
N=10000   1 append (today)=687µs   VerifyRecord walk=28.914ms  ratio=42x
N=50000   1 append (today)=2.776ms VerifyRecord walk=143.72ms  ratio=52x
```

**The walk is linear at ~2.9 µs/row and the record has no retention policy.** A naive walk on every append is
`O(n)` per served answer growing without bound — at 50 k answers every subsequent answer pays 144 ms, and the
total work to write n rows is `O(n²)` (≈1 CPU-hour by row 50 000). **b45's rejection stands and this
measurement is what makes that a fact rather than a repeated opinion.** So: unify the detectors, and bound the
cost — without weakening what the writer detects.

### 3.1 The bound: a VERIFIED PREFIX, invalidated by evidence, never by a timer

The record is append-only through the product. If the writer walked the chain at append *k* and **nothing but
this process has written the file since**, rows `1..k` cannot have changed: the only rows that can differ are
ones this process itself wrote, and it computed their hashes. So the walk is only owed when *someone else
wrote*.

`PRAGMA data_version` is exactly that signal — but its values are **a local property of each connection**, so
comparing across pooled connections is meaningless. Measured, both directions, on `modernc.org/sqlite`
(scratch probe, deleted):

```
v0 (pinned conn, after two product appends on the POOL)      = 2
v1 (after a POOL append)                                     = 3  changed=true   <- why appends must be PINNED
v2 (after a write ON the pinned conn)                        = 3  changed=false
v3 (after ANOTHER connection's DROP TRIGGER + UPDATE)        = 4  changed=true   <- the 24REC-P9 attack
v4 (read INSIDE a tx on the pinned conn)                     = 4  equals v3
v5 (after a SECOND foreign write)                            = 5  changed=true   <- not a one-shot
v6 (FIRST statement of a fresh tx, after a foreign write)    = 6  changed=true   <- the shape the product uses
```

Every direction the design depends on is measured, including the exact DDL route the attack takes
(`DROP TRIGGER` + in-place `UPDATE` on a second connection) and the exact read shape the product will use
(first statement of a fresh transaction on the pinned connection).

**Every failure of the signal falls the safe way.** Unreadable pragma → walk. Value moved → walk. Watermark
absent (fresh store, reopen, prior append failed) → walk. The single unsafe direction — *"unchanged" while a
foreign connection committed* — is the one measured above, and it is also the one `G-REC-f` executes
end-to-end on the real binary: the gate's tamper is applied from a second connection while the box runs, so
if this signal ever stops firing **the gate goes red**. The optimisation cannot silently defeat the property
it is an optimisation of.

## 4. The build

1. **`recordVerdict`** — a distinct error type meaning *a statement about the RECORD*, as opposed to a failure
   to READ the record. The existing `ErrRecordUnattested` discipline (`24REC-P8`, `G-L2.2j`) says only the
   former may be published; a cancelled client context arrives as the latter. Same discrimination, one level
   down, carried by the compiler.
2. **`walkChainFrom(ctx, q, afterSeq, prevHash)`** — the ONE place a row link is checked and a row hash is
   recomputed. `VerifyRecord` and the writer both call it. This is the "relation" half of the fix.
3. **`VerifyRecord`** refactored onto it, **messages byte-identical** (`gates/L2.2`'s
   `g-l22i-verify-no-keyed-check` greps one of them and counts it; a message move reads as a rotted mutant).
4. **`Append`**: pinned connection + mutex + the verified-prefix watermark; `anchorAgreementTx` runs FIRST and
   is **not touched** (`grec-d-…-softened-to-a-warning` and `g-l22j-a-refusal-carries-only-its-sentence`
   rewrite its exact literals — the INSERT class must keep refusing with the same sentence), then the chain
   half.
5. **`Store.Close`** releases the pinned connection.
6. **`cmd/scd` needs NO change.** `recordEnvelope` already publishes on `errors.Is(err, ErrRecordUnattested)`
   (`24REC-P8`). The new refusal carries the sentinel, so it reaches `recordFault`, `recordBacked` and the
   operator's log through the wiring that already exists. *That is the point of gating a relation rather than
   a mechanism: the consequence was already wired to the sentinel, and the defect was that one detector never
   raised it.*

## 5. Order of work

1. `recordVerdict` + `walkChainFrom` + `VerifyRecord` refactor. Green: `go test ./services/knowledge/`.
2. Builder tests that PROVE the new refusal bites, both directions (edit a non-tail row ⇒ sentinel; untampered
   ⇒ append succeeds; cancelled context ⇒ NO sentinel).
3. Pinned conn + watermark + `Close`.
4. Cost re-measurement AFTER the fix — the amortisation is a claim and claims get numbers.
5. `go test -tags gate ./gates/record-wiring/` and `./gates/L2.2/`.
6. `REPORT-24REC-P9-builder.md`.

## HOLES

- **H-b48-1 — the STRUCTURAL half of the two detectors is still two copies of the same adjudication in two
  different sets of words**, and only the CHAIN half is now shared code. Unifying it would rot two mutants the
  reviewer re-authored in r46 (`g-l22i-verify-no-keyed-check` counts one literal; `g-l22j-a-refusal-carries-
  only-its-sentence` rewrites another) and change the sentence the operator reads for the INSERT class, which
  `G-REC-d`/`-e` and `CONTRACT.md`'s change log both name. So the RELATION is closed for the two classes that
  were in the gap and *maintained by construction* only for the chain half. A ninth check added to
  `VerifyRecord`'s structural half alone would re-open exactly this finding. **The reviewer's call, not
  mine — it is gate-adjacent (it moves text three mutants read) and it is a contract question.**
- **H-b48-2 — the verified-prefix watermark is per-`*Store`, and `carryRecord` writes rows into a NEW store
  with raw INSERTs.** That is safe today only because a fresh `*Store` starts with no watermark and therefore
  full-walks its first append. Nothing states that invariant where `carryRecord` lives.
- **H-b48-3 — `PRAGMA data_version` is a `modernc.org/sqlite` behaviour this fix now depends on, and nothing
  in `gates/` names it.** `G-REC-f` executes it end-to-end (a foreign connection's edit must be seen), so the
  dependency is *observed*; but a driver swap would be a silent cost regression in the safe direction and a
  silent correctness regression only if `G-REC-f` were also removed. Recorded so the dependency is visible.
- **H-b48-4 — appends are now SERIALISED by a mutex** (they were already serialised by SQLite's single
  writer; this makes it explicit and is what the pinned connection requires). The prover measured concurrent
  appends at n=2/4/16 in pass 78; that measurement now describes queueing rather than concurrency.
- **H-b48-5 — the detection latency for this class is "the next append", same as the INSERT class.** An idle
  appliance still serves an edited answer until a verb runs or it reboots. That is `H-b47-2`, deferred to
  `24REC-Q1` (operator), and this fix does not change it — it changes what happens when the write DOES come.
