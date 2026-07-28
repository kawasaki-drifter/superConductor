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
| 2026-07-28 | **BUILDER fix of 24REC-P3** (this closes the G-L2.2i teeth; awaits reviewer mutant pass). Corrects the 2026-07-27 closure overstatement above: a MAC'd anchor defeats a FORGED/rewritten anchor, NOT a DELETED one on its own. Added the out-of-record-table `record_keyed` marker (store.go schema, single MAC'd row id=0) + a genesis anchor persisted at the FIRST `InstallAnchorKey` (`record_chain.go` `ensureKeyedGenesis`); `InstallAnchorKey` now returns `error` and is idempotent by the marker (never re-mints the genesis, so a wiped anchor stays absent). `VerifyRecord`'s `!present && count==0` branch now consults the marker: keyed ⇒ tamper, never-keyed ⇒ cold. The marker is in a table the drop-both does NOT touch, so it survives to disambiguate WIPE from cold; a cold keyed store carries the genesis anchor and still verifies clean. Also re-armed on `SealedStore.ReopenCorpus` (carryRecord then overwrites the genesis with the real carried anchor) and error-checked at `provision.go` install. Overstated comments corrected at `record_chain.go` (HONEST LIMIT block + `anchorMACKey` note), `store.go` schema, and `sealed_open.go` `anchorKey` field. **Honest residual:** a DDL attacker who ALSO `DROP TABLE record_keyed` returns to cold-shaped — the same recursion the anchor has; it terminates only at the seal (docs/00 §3). No gate weakened; G-L2.2h + G-L2.2i controls stay GREEN. |
