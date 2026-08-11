# PROVER 119 — out-of-loop falsification pass

**HEAD audited:** `4b2fdf0d` · **Delta since pass 118 (`56fb7429`):** reviewer r87 (`e5de0322`, `08c9ed29`),
builder b88 (`41e024a0`, `66a6f90f` — the `24REC-P11` fix), reviewer r88 (`88d3f6b1`, `1fd230ec` —
`gates/record-fault-truth` accepted 11/11), builder b89 (`cfe47287`, `4b2fdf0d` — `H-b88-1`'s reword).
Product delta = `cmd/scd/main.go` (28), `services/knowledge/record_chain.go` (175),
`services/knowledge/store.go` (32).

**Orientation.** `./scripts/mutants.sh --exam-residue` → rc=0, empty. The flag was verified present in
`scripts/mutants.sh` (11 occurrences, dispatch at `:2334`) **before** the empty output was read as an answer.

This pass audited the fix to the prover's own pass-118 finding, and it was led by the blind spot pass 118
named in its own §2 log: *"H-r85-1 / H-b87-2 STILL UNPAID — no real ENOSPC or SQLITE_IOERR on a full volume
at attestRecord … third pass carrying it"* and *"NOT driven end-to-end through the shipped binary this
pass."* **Both are paid here, by execution.** Everything below was run in a disposable `/tmp/pv119` copy;
the live tree carries only this file, the `OPEN-FINDINGS.md` row and the `AUDIT-LOG.md` entry.

---

## 1. ONE NEW FINDING — `24REC-P12` (MED · REVIEWER)

### ⭐⭐ THE CENSUS THAT GRADED THE PUBLISHED SENTENCE ENUMERATED THE **PUBLISHERS** OF THE STATE. THE SENTENCE THE OPERATOR ACTUALLY READS IS COMPOSED BY A **READER** OF IT, AND NO ENUMERATION IN THE ARC REACHES THAT SITE.

**Where.** `cmd/scd/main.go:296`–`:307` (`recordBacked`), specifically the two constants it composes around
`*fault`:

- opening: `"the appliance's append-only record does not verify, so this surface is refused: "` (`:299`)
- closing: `" — what the system has done cannot be served as fact while the trail is unattested (docs/01: …). Restore the record or re-provision the mission."` (`:300`–`:302`)

**The property claimed.** `H-b88-1`, ruled at `REVIEW-r88` §3 and discharged by b89 at `cfe47287`:
⭐ *a constant in a published record-fault sentence says what the DETECTOR DID, never what it FOUND, because
it is a constant and the published set is not* — `24REC-P11` added a third member (a record that CANNOT BE
ATTESTED because it could not be READ). b89 applied it to both `detected` arguments and recorded the one
constant it knowingly left (`H-b89-2`: `publishRecordFault`'s shared *"restored or re-provisioned"* remedy,
deferred to `24REC-Q1` because *"its subject is what a record fault should COST"* — the operator's question).

**The effect measured.** Driven **END TO END THROUGH THE SHIPPED BINARY** (`go build ./cmd/scd`, real
`scd --run-dir`, real HTTP, real token), three cases, ONE variable — which member of the published set the
record is in. Damage applied to a **quiescent** file with the box stopped: raw `sqlite3`, second connection,
no key, no DEK — `attestRecord`'s own documented actor. Record verified **HEALTHY immediately before** every
damage.

| case | damage | `/v1/transparency` |
|---|---|---|
| control | none | **200**, 5 rows served, **no `RECORD` line in the log** |
| real tamper | `DELETE FROM record WHERE seq=(SELECT MAX(seq)…)` | **503** |
| third state | `UPDATE record_anchor SET count='not-a-number'` (**no DDL, no key**) | **503** |
| third state, **no adversary** | **ONE byte** on a b-tree page type field (no SQL at all) | **503** |

The 503 the operator receives **in their own client** on the no-adversary case, verbatim and complete
(MEASURED, one response body):

> **the appliance's append-only record does not verify**, so this surface is refused: THE RECORD COULD NOT
> BE READ, SO IT CANNOT BE ATTESTED (24REC-P11). **This is NOT a finding that the trail was edited — the
> appliance did not get far enough to have one** — and it is NOT a statement that the trail is sound. […]
> THIS APPLIANCE CANNOT READ THE RECORD OF WHAT IT HAS DONE […] it was damaged BEFORE it was written, on
> the RAM scratch, while the mission was live. ⚠️ TWO BYTES AT ONE OFFSET IS ENOUGH […] **or a scratch that
> failed a write, which needs nobody at all.** ⚠️ WHAT IS STILL IN THESE BYTES IS STILL IN THEM. […]
> **anything that answers is still being answered truthfully.** […] — what the system has done cannot be
> served as fact **while the trail is unattested** […]. **Restore the record or re-provision the mission.**

**Three mutually contradicting attributions inside one HTTP response body**, and the frame asserts the one
thing its own middle explicitly denies. The wrapper for the real tamper is **byte-identical**; only the
interpolated middle differs.

**Why the opening clause is false, on the product's own ruling and not on mine.** `verifyRecord`'s comment
(`record_chain.go:911`) condemns this exact sentence in this exact situation:

> *"`record verify: …` claims a verification happened and its finding was bad — the appliance published
> exactly that sentence over an intact record and told the operator to restore or re-provision an undamaged
> mission. The prefix is now the truth: the record could not be READ."*

`24REC-P10` renamed the package's own internal prefix from `record verify:` to `record read:` for precisely
this reason. **The fix corrected the sentence at the producer and left it uncorrected at the publisher, one
composition layer up.** `does not verify` is verbatim in `H-b89-3`'s own proposed forbidden-vocabulary list
(*"`walked`, `moved`, `edited`, `do not verify`"*).

**Why this is NOT `H-b89-2`, and NOT deferrable to `24REC-Q1`.** `H-b89-2` is `publishRecordFault`'s **log**
remedy, deferred because its subject is a **COST**. This is a different function, a different surface (the
operator's own client, not `.run/scd.log`), and its opening clause is not a cost claim at all — it is a
**FINDING claim**. The radius is not at issue and nothing here answers `24REC-Q1`; only the truth of the
sentence is at issue, which is exactly what `H-b88-1` ruled on. The closing *"Restore the record or
re-provision the mission"* is `H-b89-2`'s clause arriving at a **second, unenumerated site** — and it is also
false about the mechanism: `recordFault` clears when `attestRecord` next sees `err == nil` at a store-install
seam (`main.go:222`), so a reboot on a re-readable store clears it with nothing restored and nothing
re-provisioned. The appliance names two acts, **neither of which is the act that actually clears the state**.

### Why the gate and its mutants both miss it — the structural reason (`docs/06` §0)

1. ⭐ **THE CENSUS AXIS IS THE PUBLISHER, AND THIS IS A READER.** `gates/record-fault-truth/g_rft_b_…_test.go:46`
   is literally `const thePublishSite = "publishRecordFault"`. `recordBacked` **reads** `s.recordFault`; it
   never calls `publishRecordFault`. Every enumeration in the arc — `G-RFT-b`'s publisher count, `H-b88-1`'s
   ruling, b89's two-site reword, `H-b89-2`'s deferral, `H-b89-3`'s proposed vocabulary arm, and the
   reviewer's still-owed `H-b88-2` census over `attestationOutcome`'s callers — is quantified over
   *publishers or detectors*. **The sentence the operator actually reads is composed by neither.**
2. **MEASURED UNGRADED.** The only occurrence of `Restore the record or re-provision the mission` anywhere in
   `gates/` is `g_rft_c…_test.go:224`, inside a **failure message** describing the pass-117 harm — prose, not
   an assertion. `grep -rn 'does not verify, so this surface\|while the trail is unattested'` over `gates/`
   returns **nothing**. `G-RFT-d` (the new `24REC-P11` unit, 6 arms / 11 mutants) asserts only the **sentinel
   bin** — published vs silent — and never the operator's text.
3. **MEASURED UNFROZEN — and the asymmetry is the useful half for the builder.** The *log* headline is pinned
   by **four accepted mutants across two gate units**: `grec-e-the-operator-is-never-told.sh:74`
   (`if ! grep -q 'scd: RECORD DOES NOT ATTEST'`), `g-rft-c1-…sh:38,:62`
   (`grep -c 'log.Printf("scd: RECORD DOES NOT ATTEST' -ne 1`), plus
   `grec-c-the-verifiers-error-is-swallowed.sh:64` and `grec-e-the-verdict-is-logged-but-never-published.sh:50`,
   which embed it in their replacement text. ⭐ **The exam does not merely fail to grade that constant, it
   FREEZES it** — correcting it rots four mutants, leaving it keeps every arm green. `recordBacked`'s body is
   anchored by **nothing**, so the repair on the surface that matters most costs **zero re-anchors**. That
   asymmetry is a plausible mechanical reason the reword stopped where it did.

### Reachability / blast radius

- **Adversary-selectable at the documented capability floor:** ONE `UPDATE record_anchor SET count='…'`. No
  DDL (`record_anchor` carries no append-only trigger), no key, no DEK, no live box. MEASURED.
- **Reachable with NO ADVERSARY AT ALL:** one byte on a b-tree page — `RULING-H1-SCOPE-2026-08-10` (b)'s
  bit-rot / failed-scratch-write members, which `attestationOutcome`'s own doc puts **in domain by name**.
  MEASURED end to end.
- **Blast radius:** `recordBacked`'s five surfaces (both audit surfaces + all three verbs), on the operator's
  own client, on a box `cmd/scd`'s comments call *"not expected to restart"*, persisting **until reboot**.
- **Harm:** the only act the appliance names is destructive, over a mission whose content the same paragraph
  says is *"still being answered truthfully"*, and `docs/02` L5.6's recovery shell (Repair/Restart/Zeroize)
  is Track B and **not built**, so there is no non-destructive in-product act to reach for.
- **Graded MED, not HIGH:** the 503 itself is CORRECT and fail-closed — nothing is destroyed, laundered, or
  served as fact, and `24REC-P11`'s discrimination works (see §2). The defect is confined to the truthfulness
  of the operator surface (`docs/00` §3). Graded above LOW because the delivery is the operator's own client
  on a box with no terminal, the named remedy is destructive, and the appliance contradicts itself three
  ways inside one response.

### The shape of the fix — a property, not code

> **Every constant composed around a published record fault must be true of every member of the published
> set — at every function that COMPOSES one, not only at the functions that PUBLISH one.**

Quantified over **{functions that compose a sentence around `recordFault`} × {members of the published set}**,
with the first axis derived **from the readers of the state**, not from the callers of the publisher. The
published set is already enumerable exactly as `H-b89-3` describes (`unattestedf`'s call sites plus
`attestationOutcome`'s third state).

⚠️ **Cheapest greens, named so they are refused rather than discovered:**
- Rewording `recordBacked` alone. **The property is the QUANTIFIER, not the site** — a future surface that
  reads `recordFault` reinstates the whole class. This is `24SPILL-P43`'s law (a gate that hand-lists a seam
  commits the defect it grades) on the reader axis.
- Deferring to `24REC-Q1`. The radius is untouched; `does not verify` is a **finding** claim, not a cost
  claim. (The *remedy* half genuinely is `H-b89-2`/`24REC-Q1`'s — those two clauses must be separated, and
  the finding-claim half decided here.)
- Authoring `H-b89-3`'s forbidden-vocabulary arm over `publishRecordFault`'s call sites. **That is precisely
  the census that missed this.** The arm is correct only if its census set is the READERS.
- A grep-based "does the constant contradict the member" arm: `24SPILL-P43`'s law again — **a grep cannot
  tell code from prose**, and `g_rft_c:224` is the standing proof (the phrase already appears in `gates/`, in
  a failure message).

---

## 2. WHAT I COULD NOT BREAK — CLEARED, seven, all by execution

**C1 — `24REC-P11`'s fix HOLDS on every shape pass 118 measured SILENT.** Matrix over a keyed 12-row
quiescent fixture, both detectors, `errors.Is(err, ErrRecordUnattested)` as the bin:

| damage | chosen by | VerifyRecord | Append |
|---|---|---|---|
| control | nobody | clear | clear |
| `UPDATE record_anchor SET count='not-a-number'` | tamperer, no DDL | **PUBLISH** | **PUBLISH** |
| `DROP TRIGGER` + `UPDATE record SET time_unix_ns='not-a-number'` | tamperer | **PUBLISH** | **PUBLISH** |
| one byte on a b-tree page (no SQL) | tamperer **or bit rot** | **PUBLISH** | **PUBLISH** |
| forged/edited row (anti-vacuity) | tamperer | **PUBLISH** (verdict) | **PUBLISH** (verdict) |

All three cells pass 118 measured `PUBLISH / SILENT` are now `PUBLISH / PUBLISH`, **including
`H-b87-1`'s two-byte no-SQL member**, and the genuine tamper still lands in the VERDICT branch rather than
the third state. The builder's composition claim (the sentinel survives `withheldEngineWords`) holds at both
detectors.

**C2 — ⭐ H-r85-1 / H-b87-2 PAID, THIRD PASS OWED, AND THE RESULT IS A CLEAR.** A **REAL FULL VOLUME** —
`hdiutil` 6 MB HFS+ image attached at `/tmp/pv119mnt`, filled to genuine `ENOSPC` (5 767 168 bytes of
ballast, `no space left on device`), the store living **on that volume**:

- control, room available ⇒ VerifyRecord clear, Append clear
- volume FULL, same open store ⇒ VerifyRecord **clear** (reads need no space);
  Append ⇒ **SILENT** — `knowledge: append commit "…": database or disk is full (13)`
- reopen at a store-install seam on the full volume ⇒ `Open` succeeds, `InstallAnchorKey` nil,
  VerifyRecord **clear**, Append **SILENT**
- ballast removed ⇒ VerifyRecord clear, Append clear — **fully self-healing, no sticky fault**

ENOSPC lands at **`commit`**, which is a write and not a read of the record's own tables, so it is never
marked by `readFailed` and never published. **The builder's by-construction argument is now MEASURED, not
argued**, on the member three passes reached only by proxy. The disk members of the class do **not** land in
the third state.

**C3 — a partially-written / truncated image fails CLOSED at boot.** File truncated to 60% ⇒
`knowledge.Open` refuses ⇒ `cmd/scd/main.go:505` `log.Fatalf`. No detector is reached, but nothing is served
either; `attestRecord`'s `if st == nil { return }` silent bin is not reachable with a serving box (both
`reopenStore` paths return a nil store only when the old store keeps serving).

**C4 — the anti-vacuity control holds in BOTH directions, end to end.** A healthy record ⇒ `/v1/transparency`
**200 with 5 rows** and **no `RECORD DOES NOT ATTEST` line in `.run/scd.log`** at all. The 503s above are not
an appliance that refuses everything.

**C5 — the `readFailed` mark's coverage on the attestation path is COMPLETE.** Census of every SQL read of
`record` / `record_anchor` / `record_keyed` against the ten `readFailed` call sites: all nine readers reached
by `VerifyRecord` or `Append` are marked (`keyedMarkerPresentFrom`, `anchorAgreementTx` extent,
`readAnchorFrom`, `recordExtent`, `lastHash`, `lastHashTx`, `walkChainFrom` × 3). The two unmarked readers —
`carryRecord` (`:216`, `:242`) and `ensureKeyedGenesis` (`:172`) — are on neither exit, so nothing they
return reaches `attestationOutcome`; `carryRecord`'s failure is fail-closed on both reopen paths (re-confirmed
from pass 117's C1). `dataVersionOf` is deliberately non-fatal (`dvErr == nil` is merely permission to skip).

**C6 — the engine-words leak I measured is ALREADY FILED; NOT re-filed.** Two sentences reached the caller
unwithheld: `database or disk is full (13)` through `Append` (a **no-adversary** full disk), and
`knowledge: schema "<ABSOLUTE HOST PATH>": database disk image is malformed (11)` through `knowledge.Open` →
`log.Fatalf` at cold boot. Both are `24SPILL-P46` — ⭐ *the seam is a sample in the SENTENCE axis* — whose row
already names the shipped binary's cold boot with `(14)` plus an absolute host path, and whose §3.1 forbids
just growing `engineImageSentences`. Pass 117's C6 killed the same candidate. **Checked against the row
before writing; do not re-file.**

**C7 — checked against `OPEN-FINDINGS.md` and against b89's own HOLES before writing.** This killed the
first two drafts of §1: the log headline is `H-b89-3`'s territory and the log remedy is `H-b89-2`'s. What
survived is the site **neither** names.

---

## 3. TRIPWIRES — all five, nothing on a carry

- **T1 the seal fails closed — ✅ EXECUTED.** `go test -tags gate ./gates/seal-absence/ -p 1` → `ok 54.510s`.
- **T2 the sandbox denies network by enforcement — ✅ EXECUTED.**
  `go test -tags 'gate livegate' ./gates/L1.2/ -run TestG12a_NetworkDeniedByEnforcement` → PASS.
  (⚠️ without `livegate` this arm silently reports "no tests to run".)
- **T3 provenance never launders — ⚠️ structurally re-verified, execution half 1 pass stale.**
  `retrieveKnown` (`cmd/scd/verbs.go:411`) re-read at HEAD still builds the known-set from
  `[]knowledge.Chunk` only — no envelope, no class, no tier reaches it — and a repo-wide census finds **zero
  non-test writers of `.Class` outside construction**. The 4-class round-trip was EXECUTED green at pass 118
  and the product delta since touches only the record path. **Stale, not unreachable.**
- **T4 the record is append-only — ✅ EXECUTED.** Raw `DELETE`, `UPDATE data`, `UPDATE row_hash` and a
  `DELETE` of a forged row all refused: `record is append-only (docs/02 L2.2) (19)`; seq-1 `row_hash`
  byte-identical to pristine. The raw `INSERT` succeeds **by design** (triggers refuse UPDATE/DELETE, not
  INSERT) and the ANCHOR is the custodian — MEASURED end to end: the forged row makes
  `/v1/transparency` answer **503**, so it is never served as fact.
- **T5 no unauthenticated read on the loopback API — ✅ EXECUTED.** 6/6 denial shapes → **401** (absent
  header, empty bearer, wrong token, token-as-prefix, missing scheme, Basic scheme); control token passes
  auth; `24SEC-1`'s traversal template → 404.

---

## 4. PROBE CLASSES RUN THIS PASS

Named so a drop in coverage is visible rather than silent (§2 of the prover brief):

1. **Grade the fix against its own stated domain** — the damage matrix over both detectors (C1).
2. **The availability half, by its EXPENSIVE member rather than its cheapest** — a real attached volume
   driven to real `ENOSPC`, which is the class three passes reached only by cancellation (C2).
3. **Census the MARK, not the decision** — every SQL read of the record's tables vs every `readFailed` site
   (C5).
4. **Follow the state to its READER, not its writer** — which produced §1. The arc graded who *sets*
   `recordFault`; nothing asked who *renders* it.
5. **End to end through the SHIPPED BINARY** — real build, real daemon, real HTTP, real token; pass 118's
   named blind spot #1, now closed.
6. **Differential on ONE variable with an anti-vacuity control in both directions** — healthy 200 / third
   state 503 / real tamper 503, wrapper byte-identical.
7. **Capability-floor minimisation** — DDL → no DDL → no SQL → no adversary.
8. **Ask whether the exam FREEZES what it fails to grade** — the four mutant anchors on the log headline,
   which turned a prose observation into a structural reason.
9. **Check against `OPEN-FINDINGS` and the builder's own HOLES before writing** — which killed two drafts (C7).

---

## 5. BLIND SPOTS — named

1. **I did not induce `SQLITE_BUSY` on a READ.** It is the one no-adversary shape that would land in the
   *marked* set and become a sticky five-surface refusal until reboot. `Open` uses
   `busy_timeout(5000)` and WAL, where readers do not block on writers, so it needs an exclusive-lock holder
   for >5 s; I judged it contrived and did not build it. **If §1's fix lands as a reword only, this is the
   shape that would still turn a transient lock into a permanent verdict — the next pass should drive it.**
2. **The third state's own composed paragraph contradicts itself on attribution and I did not file it
   separately.** `attestationOutcome` says nothing about who; the `24SPILL-P38` engine-words paragraph glued
   after it asserts *"damaged BEFORE it was written … which needs nobody at all"* over damage a tamperer may
   have chosen. That is `REVIEW-r88` §4(g)'s territory (`gates/destroyed-warning`) and pass 118 already
   recorded the sentence; folded into §1's evidence rather than filed twice.
3. **§4b (the intent pass) NOT RUN** — no tier landed since `RULING-H1-SCOPE-2026-08-10`. The ruling **was
   re-read from the file**, and its clause (b) is what put the no-adversary bit-rot member in scope rather
   than in `24INTENT-Q6`'s out-of-scope bin. Anchor used, not recalled. **No drift in my own summary of the
   intent to report.**
4. **`H-b88-2` (the reviewer's owed `go/ast` census over `attestationOutcome`'s callers) is untouched** —
   that is the detector axis and it is the reviewer's. §1 is the *reader* axis and is disjoint from it.

**ENVIRONMENT.** `go test ./services/knowledge/` remains RED at HEAD = **`H-b86-1`** unchanged (the two
deliberate committed `TestP43*` guards). All probes were run with `-run` selectors so the baseline red is
never confused with a result — **fourth consecutive pass this has cost a disambiguation step.** Gate packages
were run one at a time (`-p 1`, `H-b87-4`). The `/tmp/pv119` copy, the `/tmp/pv119e2e*` run dirs and the
attached `hdiutil` volume were torn down.
