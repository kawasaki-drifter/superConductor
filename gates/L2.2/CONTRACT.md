# `gates/L2.2` — the two stores: the frozen contract

*`docs/01-ARCHITECTURE.md` §7.0 owns the concept — read it first. This owns the signatures.*

**Two stores, and the distinction is load-bearing:**

| | | |
|---|---|---|
| **corpus** | *what we already know* | **read-mostly.** Replaced at provisioning. **Never written by the running system.** |
| **record** | *what the system has done* | **append-only.** |

---

## `services/knowledge`

```go
package knowledge

import (
	"context"
	"superconductor/api/envelope"
)

// Open opens the ONE FILE. sqlite-vec + FTS5 + R-Tree in a single file is the appliance
// principle (docs/01 §7): one thing the disk governor watches, one thing to re-provision if
// it corrupts, one thing that can corrupt.
func Open(path string) (*Store, error)

type Store struct { /* unexported only */ }

// --- the record: APPEND-ONLY -----------------------------------------------
//
// There is no Update and no Delete. Not "there shouldn't be" — there ISN'T, and that is
// checked. The record is the audit trail; an audit trail you can edit is a diary.
//
// Append validates via envelope.Validate() and REFUSES anything that fails.
func (s *Store) Append(ctx context.Context, e envelope.Envelope) error

// ErrRecordUnattested is how a caller tells a TAMPER VERDICT apart from every other reason an
// Append can fail. Append runs on the CALLER's context, so one return value carries a cancelled
// client, a disk error, an invalid envelope AND "the record you are extending was edited behind
// your back" — and only the last of those may be published as the appliance's state. cmd/scd
// publishes a record fault on this sentinel and on NOTHING ELSE, so its two failure directions are
// 24REC-P8 (a verdict that reaches nobody) and 24REC-P7 (a box bricked by a closed browser tab).
// G-L2.2j freezes both directions against the product's own VerifyRecord as the oracle.
var ErrRecordUnattested error

// Query is BOUNDED. limit is required and there is no unbounded variant.
//
// docs/02 L2.2: "windowed and bounded — never a full-table scan." A previous build shipped a
// /picture endpoint with no limit cap and a /purge that accepted an unbounded future cutoff
// (which wipes everything) on an unauthenticated socket.
func (s *Store) Query(ctx context.Context, q Query) ([]envelope.Envelope, error)

type Query struct {
	Kinds  []envelope.Kind
	Since  time.Time
	Until  time.Time
	Limit  int // REQUIRED, > 0. Query refuses Limit <= 0 and caps at MaxLimit.
	Cursor string
}

const MaxLimit = 1000

// --- the corpus: READ-ONLY AT RUNTIME --------------------------------------
//
// There is no exported write path on Store for the corpus. Ingestion is a SEPARATE,
// provisioning-time program (ingestion/, Python — docs/05-REPO.md §2) that writes the corpus
// file directly while the system is not serving.
//
// Why this is structural rather than a convention: the sandbox (docs/01 §8) gets read-only
// access to the corpus, and "read-only is non-negotiable — analysis code must never write, or
// generated code becomes a path to inject fabricated data into the evidentiary record."
// If the running system has no corpus write path AT ALL, the sandbox cannot reach one.
func (s *Store) Retrieve(ctx context.Context, q RetrieveQuery) ([]Chunk, error)

type RetrieveQuery struct {
	Text  string
	TopK  int // REQUIRED, > 0. Refuses TopK <= 0.
}

type Chunk struct {
	ID          string
	DocID       string
	Text        string
	Provenance  string // MANDATORY. Citation is a requirement, not a nicety.
	InjectionTag string // travels from ingestion; RE-CHECKED at retrieval assembly.
}
```

## Forbidden

- **No `UpdateEnvelope`, `DeleteEnvelope`, `SetEnvelope`** or any record-mutation path.
- **No exported corpus write path on `Store`.** Ingestion writes the file; the serving process does not.
- **No unbounded query.** No `QueryAll`, no `Limit` that may be zero, no `MaxLimit` bypass.
- **A `Chunk` with empty `Provenance` must never leave `Retrieve`.** *Citation is a requirement, not a nicety.*

## Change log

*Created 2026-07-23 (empty where nothing has changed). `docs/06-AUDIT.md` §3 makes this table the **only**
legitimate path to reopening a frozen gate: a reopen is valid only when "recorded with its reason" here. The
section did not exist on 19 of 21 contracts, so the rule was unexecutable and three audits' findings had
nowhere to land (`AUDIT-FINDINGS-2026-07-23-META.md` M1). An empty table is the honest state; absence of the
table was not.*

| Date | Change | Reason |
|---|---|---|
| 2026-07-24 | **Added** effect gate `G2.2g_RecordRefusesRawDML` (+ mutant `g22g-drop-triggers`); wired into `just tripwire`. No existing gate weakened. | Reviewer-lane OPEN finding `24REC-P1` (prover-appended `cf713b8`): `G2.2a` is a regex over `services/knowledge` source — a PROXY that forbids a Go `Update`/`Delete` method but never observes the actual enforcement (the `record_no_update`/`record_no_delete` SQLite triggers, store.go:100-105). Certified: under `g22g-drop-triggers`, `G2.2a` stays GREEN (no Go method added) while `G2.2g` reds via a raw second connection whose `UPDATE`/`DELETE` now succeed. **Scope is deliberately the DML-refusal property both arms of 24REC-P1's operator fork affirm** — it adds NO seq-continuity (arm (a)) and asserts NOTHING about DROP-detectability (the at-rest / L2.3-seal half), so it does not foreclose Dave's (a)-tamper-evidence vs (b)-correct-the-claim decision. The DDL hole (`DROP TRIGGER`/`DROP TABLE`) 24REC-P1 measured remains unresolved and OPEN. |
| 2026-07-27 | **Added** the out-of-table record ANCHOR (`record_anchor` + `updateAnchorTx` in Append + anchor cross-check in `VerifyRecord`, 24REC-P2) and **rewrote `G-L2.2h`** from a single middle-deletion case to FIVE: middle-deletion, tail-truncation, full-wipe, DROP-TABLE, and the both-dropped honest-limit. Mutant `g-l22h-anchor-revert` certified RED live (reverting the anchor check reds tail/wipe/drop, middle stays green). Tripwire updated to `TestG_L22h_` prefix (was pointing at the renamed `TestG_L22h_RecordTamperEvident`, which no longer existed — a silent-pass gap, now fixed). **This CORRECTS the overstated 2026-07-26 arm-(a) closure** (audit F1): the prior close claimed "a wiped trail no longer verifies clean" but `VerifyRecord` returned nil for full-wipe (`count==0` short-circuit) and tail-truncation (`count==lastSeq` self-referential) — only middle deletion was caught, and only middle deletion was gated. **Honest limit stated:** with no MAC key (unsealed store today) the anchor is STRUCTURAL detection; authenticated tamper-evidence against a both-rewrites attacker needs the sealed mission key (24WIRE-P1). No existing gate weakened. |
| 2026-07-28 | **Added** gate `G-L2.2i` (`g_l22i_keyed_anchor_delete_test.go`: `TestG_L22i_KeyedDropBothDetected` teeth + `TestG_L22i_ColdKeyedVerifiesClean` / `TestG_L22i_KeyedDropRecordOnlyDetected` controls), gated RED at HEAD `2b74158`. No existing gate weakened; G-L2.2h untouched. Reviewer-lane OPEN finding `24REC-P3` (prover pass 7 round 7): the 2026-07-27 "authenticated tamper-evidence… defeats a both-rewrites attacker" note above (and `record_chain.go:56` / `sealed_open.go:28`) is **overstated for the DELETE-both case on a KEYED store** — the production sealed path (`provision.go:163` is a live `InstallAnchorKey` caller). The MAC authenticates a PRESENT anchor; `VerifyRecord`'s `!present` branch (`record_chain.go:280-287`) adjudicates ABSENCE *before* the MAC is read and never consults `s.anchorKey`, so `DROP TABLE record; DROP TABLE record_anchor` → reopen-keyed → `present=false, count=0` → returns nil: N authenticated rows destroyed, reads cold. G-L22h + `g-l22h-anchor-revert` never reach this — they drop `record` and LEAVE `record_anchor` (the surviving-anchor case). **Property gated:** while a mission key is installed, anchor-absence is unambiguous tamper (teeth, RED at HEAD), a genuinely-cold keyed store still verifies clean (control — forecloses an over-broad "keyed && !present ⇒ refuse" brick), and drop-record-only stays detected (control — the fix must not weaken the surviving-anchor cross-check). **Builder correction owed (product code, docs/06 §3):** the overstated claims at `record_chain.go:56`, `sealed_open.go:28`, and the 24REC-P2 closure note. Root-cause of OPEN `24PROV-P2` (same `!present` branch via the online-reopen route); a genesis anchor at keying closes both. |
| 2026-07-28 | **`24REC-P3` ACCEPTED — mutant pass over `G-L2.2i` complete** (reviewer, at builder fix `fea244b`; `REVIEW-24REC-P3.md`). Four recorded mutants added to `gates/L2.2/mutants/`, each certified RED against the now-frozen gate via `sh scripts/mutants.sh --apply-all gates/L2.2` (**MUTANT PASS: every recorded mutant made its gate RED**, all 12 incl. the pre-existing g22* set): `g-l22i-verify-no-keyed-check` (strip the marker consultation in `VerifyRecord`'s `!present` branch — the exact pre-fix defect) reds the **teeth**; `g-l22i-genesis-not-idempotent` (remove the `ensureKeyedGenesis` `if present { return nil }` guard so a reopen re-mints the genesis and re-hides the wipe — the idempotency crux) also reds the **teeth**, so both the marker AND its idempotency are proven load-bearing; `g-l22i-no-genesis-anchor` reds the **cold-clean control** (a cold keyed store would be bricked without the genesis anchor); `g-l22i-no-anchor-crosscheck` reds the **drop-record-only control** (surviving-anchor N-vs-0 cross-check proven non-vacuous). Fix mechanism (builder `fea244b`, `REPORT-24REC-P3.md`): a `record_keyed` marker in a table SEPARATE from `record`/`record_anchor` (survives drop-both) + a genesis anchor persisted at first `InstallAnchorKey`, idempotent by the marker so a wiped anchor stays absent+detectable. **Builder correction owed above is DISCHARGED:** the FORGE-vs-DELETE overstatements are corrected in product code at `record_chain.go` (HONEST LIMIT block + `anchorMACKey` note) and `sealed_open.go` `anchorKey` field. **Residuals (not this gate's to close):** an attacker who ALSO drops `record_keyed` returns to cold-shaped — the same in-DB-witness recursion the anchor has, terminating only at the L2.3 seal / hardware root of trust (docs/00 §3); named as the honest limit, not gated. The CLOSED OPEN-FINDINGS `24REC-P2`/`24WIRE-P1` closure notes remain Dave's `Status` domain (reviewer does not edit that file). `24PROV-P2` (online-reopen route to the same `!present` branch) and `24TRIP-P3` (no per-round tripwire observer for the reopen/keyed-absence route) remain **OPEN·REVIEWER** awaiting operator `Status`. |
| 2026-08-01 | **Added** gate `G-L2.2j` (`g_l22j_tamper_verdict_is_distinguishable_test.go`), GREEN at HEAD `6d5fc960`, with two mutants. **The property:** for every way an `Append` can fail, *the record does not attest (the product's own `VerifyRecord` refuses it) ⇒ the error MUST carry `knowledge.ErrRecordUnattested`; the record attests ⇒ it MUST NOT*. Both directions, because they fail in opposite directions and each has a live HIGH/MED row behind it: too NARROW re-opens `24REC-P8` (`cmd/scd`'s `recordEnvelope` publishes on this sentinel and on nothing else, so an untagged verdict reaches nobody and both audit surfaces keep serving the tampered record 200 as fact until a reboot that may never come); too WIDE installs `24REC-P7` at a second site (a closed browser tab refuses both surfaces and all three verbs for the rest of the boot on a box with no terminal). **Why it is HERE:** `REPORT-24REC-P8-builder.md` `H-b47-1` routed it to the reviewer in these words — *"both directions, in the package that owns the mechanism"* — because `gates/record-wiring` §0 forbids that package from constructing a `Store`, and `gates/record-wiring/CONTRACT.md` §3.1 already declared `G-REC-e` arm 1 *"a control in the green direction"*. **That limit is now MEASURED, not noted:** a mutant widening the publish to `err != nil` left `G-REC-e` GREEN (VACUOUS) — the aborted client's cancellation never produces a failing `Append` on that path, so there was nothing to over-publish. The mutant was withdrawn and this gate replaces it. **The classification is asked against an ORACLE THE PRODUCT ALREADY SHIPS (`VerifyRecord`), never against a list of refusal branches** — an enumeration is a copy of the implementation made at one instant, and a seventh branch added next round satisfies it by not being on the list. **Anti-vacuity:** the matrix must be NON-DEGENERATE (both buckets occupied — measured 5 verdicts / 4 non-verdicts across 9 cases, reaching all five refusal branches) and the untampered control must succeed, or the gate reports INCONCLUSIVE rather than passing. **What it does NOT assert:** that an `Append` must FAIL whenever `VerifyRecord` would refuse — that converse is FALSE at HEAD by measurement (`24REC-P9`, HIGH, OPEN: a tamper class the boot verifier names and the writer's check cannot see), and folding it in would red this gate for that finding's reason and certify neither. `G-REC-f` owns it. No existing gate weakened; `G-L2.2h`/`G-L2.2i` untouched. |
