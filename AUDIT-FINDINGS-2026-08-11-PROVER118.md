# PROVER pass 118 — out-of-loop falsification at HEAD `56fb7429`

**Delta audited:** reviewer `r85` (`0bee665b`, `gates/record-fault-truth`) + builder `b87` (`1abf1787`, the
`24REC-P10` fix) + its REPORT/TODO (`56fb7429`). Last `AUDIT-LOG.md` sha was `9742797f` (pass 117).

**Orientation:** `./scripts/mutants.sh --exam-residue` rc=0, empty. The flag was verified present in
`scripts/mutants.sh` first (lines 19/140/2334), so the empty output is an ANSWER and not a missing flag.

**Working copy:** `/tmp/p118` (`git archive HEAD`), plus `/tmp/p118pre` (`git archive 0bee665b`) for the
differential. Nothing in the live tree was touched but this file, the `OPEN-FINDINGS.md` row and the
`AUDIT-LOG.md` entry. Probes torn down.

---

## ONE NEW FINDING — `24REC-P11` (HIGH · REVIEWER)

> ⭐⭐ **`24REC-P10` FIXED "A FAILED READ MUST NOT BE PUBLISHED AS A TAMPER". ITS DUAL — "A TAMPER MUST NOT BE
> PUBLISHED AS A FAILED READ" — IS NOT THE SAME PROPERTY, AND IT IS THE ONE THE ADVERSARY CHOOSES.**

### Where

- `cmd/scd/main.go:187` `attestRecord` — `default:` branch, publishes nothing and clears nothing.
- `cmd/scd/main.go:134` `recordEnvelope` — the WRITER, same guard since `24REC-P8`.
- `services/knowledge/record_chain.go:748` `verifyRecord` — the three **plumbing** branches that do NOT
  carry `ErrRecordUnattested`: `walkChainFrom`'s non-verdict error (`:757`, `record read: %w`), `readAnchor`'s
  `aerr` (`:774`, returned RAW), `keyedMarkerPresent`'s `kerr` (`:789`, returned RAW).
- `services/knowledge/record_chain.go:704` `walkChainFrom` — `fmt.Errorf("scan: %w", serr)`.
- `services/knowledge/record_chain.go:494` `readAnchorFrom` — `default: fmt.Errorf("record anchor read: %w", serr)`.
- Consumed by `cmd/scd/main.go:278` `recordBacked`, which gates **solely** on `recordFault`.

### The property claimed

`gates/record-fault-truth/CONTRACT.md` §1:

> **THE APPLIANCE PUBLISHES A RECORD FAULT ONLY ON A STATEMENT ABOUT THE RECORD, AT EVERY DETECTOR THAT CAN
> PUBLISH ONE — NEVER ON A FAILURE TO READ IT. AND IT STILL PUBLISHES ON EVERY TAMPER IT ACTUALLY DETECTS.**

quantified over a table with two domains:

| axis | domain as the contract enumerates it |
|---|---|
| READ | cancelled context · expired deadline · closed store |
| RECORD | tail truncation · middle deletion · in-place row edit · anchor removed · anchor rewritten |

**Every READ member is chosen by the WORLD. Every RECORD member is chosen by the TAMPERER. The table has no
cell for a READ FAILURE THAT THE TAMPERER CHOSE, and that cell is not empty.**

### The effect measured

One fixture (60 envelopes, keyed anchor, `InstallAnchorKey` on every reopen — the production seam), one
actor: **raw SQL against a quiescent store while the box is stopped**, which is `attestRecord`'s own
documented actor (*"a row fabricated by raw SQL while the box was stopped was served to the operator as fact
on the next boot"*). The only variable between rows is **which cell is written**.

```
=========== IS THE SILENT BIN ATTACKER-SELECTABLE? ===========
  tamper                                                    | isVerdict | HEAD~1  | HEAD          | /v1/transparency's reader
  ----------------------------------------------------------+-----------+---------+---------------+--------------------------
  A. control — nothing is touched                           | -         | clear   | clear         | 60 row(s), err=<nil>
  B. a competently-chained forged row (no DDL at all)       | true      | PUBLISH | PUBLISH       | REFUSED (unmarshalling seq 61)
  C. the classic in-place edit (DROP TRIGGER + UPDATE data) | true      | PUBLISH | PUBLISH       | REFUSED (unmarshalling seq 1)
  D. SAME capability, one different cell:                   |           |         |               |
     time_unix_ns := text, at seq 1                         | false     | PUBLISH | *** SILENT ***| 60 row(s), err=<nil>
  E. the edit of (C) HIDDEN behind the unreadable cell of D | false     | PUBLISH | *** SILENT ***| REFUSED (unmarshalling seq 30)
  F. the anchor made UNREADABLE rather than wrong           |           |         |               |
     (count := text) — NO DDL, no trigger to drop           | false     | PUBLISH | *** SILENT ***| 60 row(s), err=<nil>
==============================================================
```

The `HEAD~1` column is **MEASURED, not reconstructed**: the same fixture was run against a second working
copy at `0bee665b`, where `VerifyRecord` returns non-nil for every one of B–F and `attestRecord` published on
`err != nil`. At HEAD the same fixture yields non-nil, **non-sentinel** errors for D, E and F.

For the two fully-silent tampers, the whole appliance state:

```
---- D. record row made unreadable (time_unix_ns := text at seq 1) ----
  VerifyRecord          : record read: scan: sql: Scan error on column index 2, name "time_unix_ns":
                          this stored cell is not an integer ([mission-derived value withheld …])
  errors.Is(unattested) : false   -> attestRecord: publishes NOTHING
  Append (the WRITER)   : knowledge: refusing to append "after" … record chain: scan: … not an integer
  errors.Is(unattested) : false   -> recordEnvelope: publishes NOTHING
  Query(MaxLimit)       : 60 row(s), err=<nil>
  recordFault published : false

---- F. anchor made unreadable (count := text) — NO DDL, no trigger to drop ----
  VerifyRecord          : record anchor read: sql: Scan error on column index 0, name "count":
                          this stored cell is not an integer ([mission-derived value withheld …])
  errors.Is(unattested) : false   -> attestRecord: publishes NOTHING
  Append (the WRITER)   : knowledge: refusing to append "after" … record anchor read: … not an integer
  errors.Is(unattested) : false   -> recordEnvelope: publishes NOTHING
  Query(MaxLimit)       : 60 row(s), err=<nil>
  recordFault published : false
```

**NEITHER DETECTOR PUBLISHES.** `recordBacked` (`main.go:278`) gates on `recordFault` and nothing else, so
`/v1/transparency` and `/v1/worthalook` serve the record **200, complete, all 60 rows, no error** — as fact —
while the appliance has permanently lost the ability to attest any of it.

**The cheapest reach is F: one `UPDATE record_anchor SET count = 'x' WHERE id = 0`.** No DDL, no
`DROP TRIGGER`, no key. The append-only triggers exist only on `record`; `record_anchor` has none. The
anchor's MAC — the forge-resistance `24WIRE-P1` installed — is **never consulted**, because the `Scan` fails
before the MAC is read.

**The same silent bin is reachable with no SQL at all.** `24SPILL-P38`'s two-byte payload (leaf page 5 of a
416-page image, cell count inflated to `0xFFF0`) produces
`knowledge: THIS APPLIANCE CANNOT READ THE RECORD … (24SPILL-P38)`, `errors.Is(unattested) == false`, no
publish, `Query` returning all 60 rows clean. That member with no adversary is the builder's own `H-b87-1`;
this finding is that **the same mechanism is adversary-selectable**, which is a different question with a
different answer.

### What the operator is told

Not nothing — but worse than nothing. The verbs DO fail (Append refuses), so the box is visibly degraded. The
sentence they get is a **data-damage** story. For the two-byte member it is, verbatim from
`engine_words.go:102`:

> *"…what cannot be read is the stored data itself, and it was damaged BEFORE it was written, on the RAM
> scratch, while the mission was live … only write access to the scratch, **or a scratch that failed a write,
> which needs nobody at all**."*

**The appliance actively attributes an adversary's deliberate act to nobody.** `docs/00` §3 — *the system
reports its own truth*. `24REC-P10` was filed because the appliance said TAMPER when it meant *I could not
read*; this is the appliance saying *I could not read* when it means TAMPER, and the second direction is the
one somebody picks on purpose.

### Why the gate and its mutants both miss it (`docs/06` §0)

1. **The domain, not the code.** `G-RFT-a` grades a matrix `{detector} × {record} × {read}` whose two content
   axes are §1's two hand-listed tables. The defect is an **absent domain member**. No assertion is wrong; the
   quantifier is too small. `24SPILL-P43`'s law was applied to the DETECTOR axis only — `G-RFT-b` enumerates
   publishers from the package by `go/ast` — and `r82`'s law says a property over a PRODUCT of two sets needs
   **both** to be classes. Here two of three are samples.
2. ⭐ **THE ORACLE-BY-CONSTRUCTION MOVE THAT ESCAPED THE EXEMPTION IS WHAT MAKES THE CELL UNREACHABLE.**
   `r85`'s answer to the oracle problem (§3) was to make **the gate's own construction** the ground truth —
   the gate declares which fixtures are tampers and which are read failures. A fixture that is **both** cannot
   be built in that scheme: the gate must label it, and either label makes the arm assert something false.
   The escape from `G-L2.2j`'s exemption bought a blind spot exactly one cell wide.
3. **A mutant cannot find it.** There is nothing to delete: the missing domain member is an absence, and
   `--verify-applies` sees only application. `24MUT`'s negative-property law, fourth appearance.
4. §6 *does* name bit rot as in-scope-for-the-property and out-of-matrix, honestly. It says nothing about an
   adversary, in either the READ domain or the RECORD domain.

### Reachability / blast radius

- **Actor:** raw SQL or raw bytes against a quiescent store, box stopped. This is the `24REC` arc's own
  established actor (`attestRecord`'s doc, `T4`'s DDL-bypass case), not `24INTENT-Q6`'s out-of-scope live RAM
  scratch writer. The no-adversary member (bit rot) is `RULING-H1-SCOPE` (b) by name.
- **Capability floor:** F needs **one UPDATE on one cell of an untriggered table**. No key, no DEK, no DDL.
- **Radius:** `recordFault` never set ⇒ `recordBacked` refuses nothing ⇒ both audit surfaces serve the
  unattestable record 200 as fact. Persists across reboots — the damage is on disk, so **every** subsequent
  boot re-runs `attestRecord`, re-fails the read, and re-publishes nothing. `H-b87-3` (a seam whose read
  failed is never re-attested) compounds it within a boot.
- **Regression:** at `0bee665b` all six shapes refused all five surfaces. This is a **tamper-evidence bypass
  introduced by the fix**, which is why it is graded HIGH rather than carried as `H-b87-1`'s radius question.

### Shape of the fix — a property, for the reviewer to gate

> **NO ACT AVAILABLE TO A TAMPERER MAY MOVE A RECORD FROM THE PUBLISHED BIN TO THE SILENT ONE. A READ THAT
> FAILED IS NOT A STATEMENT THAT NOTHING IS WRONG.**

Quantified over **{the callers of `publishRecordFault`}** (already enumerated from the package by `G-RFT-b`)
× **{the ways a read can fail}** × **{who chose that failure — the world, or an actor with write access to
the store}**, with the third axis obtained by CONSTRUCTION rather than hand-listed.

The builder already argued the shape and did not build it: a **third published state** — *attested /
tampered / **cannot be attested*** — recorded as `H-b87-1`, deferred because `CONTRACT.md` §2 forbids a second
discriminator and the radius is `24REC-Q1`'s. **This finding is the evidence that the third state is not
optional and not merely an operator-notification question:** without it the tamper-evidence control is
bypassable at the cost of one UPDATE.

⚠️ **CHEAPEST GREENS, NAMED SO THEY CANNOT BE TAKEN QUIETLY:**
- **"Make `intCell`'s error a verdict."** Greens D and F, leaves the class: the two-byte page payload produces
  an engine-words error on a different branch and stays silent.
- **"Publish on scan errors too."** Reinstates `24REC-P10` — a cancelled context also surfaces at a scan.
- **"Match on `not an integer`."** Prose matching, rejected by `ErrRecordUnattested`'s own doc, by name.
- **Any second discriminator** — refused by `record-fault-truth` §2 and by `G-L2.2j`.

⚠️ **The arm must include a fixture that is BOTH a tamper AND a failed read, and §3's construct-the-oracle
answer cannot label it.** That is the gate-design problem this finding hands the reviewer, and it is the
interesting half.

---

## CLEARED — probes that did not break anything, recorded so the next pass does not re-run them blind

- **C1. Does `withheldEngineWords` drop the new sentinel?** NO. `engineWordsWithheld.Unwrap() error` returns
  the cause (`engine_words.go:68`), so `errors.Is(…, ErrRecordUnattested)` traverses the replacement intact.
  The builder's composition claim HOLDS. Read + exercised in every matrix row above.
- **C2. Does a verdict sentence carrying the engine's words lose its classification?** NO, same reason —
  `speaksForTheEngine` asks the composed text and replaces the *sentence*, never the *chain*.
- **C3. Does the record GROW over an image the verifier cannot read?** NO. `Append` refuses on all six
  shapes, so there is no compounding "audit trail extended on top of an unreadable prefix". I hypothesised
  this and it is absent — the writer's walk starts at genesis in a fresh process, so the amortised prefix does
  not hide an early rot.
- **C4. Does the operator's surface silently return a SUBSET over the damage?** NO. `Query{Limit: MaxLimit}`
  returned **60 of 60** IDs, identical set to the honest control, `err=nil`. The audit surfaces do not truncate
  — which is *worse* for this finding, not better: the trail looks perfect.
- **C5. Do dropped tables land in the silent bin?** NO. `Open` runs `CREATE TABLE IF NOT EXISTS`, so
  `DROP TABLE record` / `record_anchor` are recreated empty and land on the `keyed`-marker VERDICT branch
  exactly as `store.go:291`'s comment claims. `24REC-P3` is not regressed.
- **C6. Checked against `OPEN-FINDINGS.md` before writing.** No existing row covers the adversarial direction
  (`grep -c 'attacker-select'` = 0; the `24REC` family runs P1–P10; `H-b87-1` is the availability framing of
  the same mechanism and is cross-referenced, not duplicated).

---

## TRIPWIRES — all five EXECUTED this pass, all GREEN

| # | property | how | result |
|---|---|---|---|
| T1 | the seal fails closed | `go test ./gates/seal-absence/ -tags gate` | ✅ `ok 52.999s` |
| T2 | the sandbox denies network **by enforcement** | `go test ./gates/L1.2/ -tags 'gate livegate'` | ✅ `TestG12a_NetworkDeniedByEnforcement PASS` |
| T3 | provenance never launders | structure re-read at HEAD (`retrieveKnown`, `verbs.go:411`, builds `kept` from `[]knowledge.Chunk` → `guard.CorpusChunk{ID,Text}` only — no envelope, no class, no tier reaches the known-set) **plus** an executed 4-class round trip | ✅ 4/4 `promoted=false`; zero non-test writers of `.Class` outside construction |
| T4 | the record is append-only | 4 raw DML shapes on a second connection | ✅ 4/4 `constraint failed: record is append-only (docs/02 L2.2) (1811)`, record still attests |
| T5 | no unauthenticated read on the loopback API | 8 denial shapes + control through the real `s.product` | ✅ 8/8 `401` with **the handler never reached**; control `200` |

**T3's two-pass staleness is paid.** Nothing is now on a multi-pass carry.

---

## PROBE CLASSES RUN THIS PASS

1. **Grade the fix's own claim** — take the property the commit message asserts ("one symbol, both
   detectors") and test the composition it depends on (C1, C2).
2. **The DUAL of a just-fixed property** — when a fix partitions a set into {act} and {do not act}, ask who
   chooses the bin. This produced the finding.
3. **The domain-completeness probe** — read the CONTRACT's quantifier table as a claim about coverage and
   look for the missing cell, rather than reading the arms.
4. **Differential across the fix commit** — the same fixture run against `HEAD` and `0bee665b`, so the
   regression is measured and not argued.
5. **Availability shapes against the record path** (the two-byte page payload; the surface matrix).
6. **Capability-floor minimisation** — having found a reach, strip it: DDL → no DDL → no SQL at all.
7. **Anti-vacuity in both directions** — a healthy control and two genuine tampers (B, C) in the same matrix,
   so a table where everything is silent would be visibly broken.
8. **Check the finding against `OPEN-FINDINGS` before writing it** (C6).

## MY BLIND SPOTS, NAMED

- ⚠️ **NOT DRIVEN END TO END THROUGH THE SHIPPED BINARY THIS PASS.** The classification and `recordBacked`'s
  wiring were measured at the package boundary and read at `main.go:278`; pass 117 drove the e2e path for the
  sibling case and `r85`'s `G-RFT-c` drives the real binary. The inference from "no fault published" to
  "`/v1/transparency` 200" is one read hop, not a measurement, **on this pass**.
- ⚠️ **`H-r85-1` / `H-b87-2` STILL UNPAID: no real `ENOSPC` or `SQLITE_IOERR` on a full volume at
  `attestRecord`.** I again reached the class by its cheapest member. The builder's by-construction argument
  (all failure-to-read shapes reach the same three non-sentinel branches) is now *supported* by six measured
  shapes, but a real full volume is still un-driven. Third pass carrying it.
- ⚠️ **§4b (the intent pass) NOT RUN** — no tier landed since `RULING-H1-SCOPE-2026-08-10`. The ruling itself
  was **re-read from the file** and its clause-(b)/24REC-arc scope boundary is what put this finding in scope
  rather than in `24INTENT-Q6`'s out-of-scope bin. Anchor used, not recalled. No drift in my own summary to
  report.

## ENVIRONMENT

- `go test ./services/knowledge/` is RED at HEAD — **`H-b86-1`, unchanged**, the two deliberate committed
  `TestP43*` guards. My probes were run with `-run` selectors so the baseline red is not confused with a
  result. Third consecutive pass this has cost a disambiguation step.
- `H-b87-4` (multi-package `-tags gate` reds `record-custody` `G-REC-b` on RAM volume) not re-triggered: gate
  packages were run one at a time.
