# PROVER pass 20 (out-of-loop) — 2026-07-28, HEAD 6d8a59f

Toolchain: Go 1.26.4 + hdiutil (macOS M5). Verdicts **RUN** in `/tmp/prover20` copy; live tree touched
only by this appended finding + the AUDIT-LOG row. Live appliance untouched.

**Delta since my last pass** (round 7 / `2b74158`, which audited `191377d` and raised 24REC-P3) = 5 commits,
all the loop's response to my OWN round-7 finding 24REC-P3 (authenticated anchor defeats a FORGED anchor but
NOT a DELETED one; keyed store with `record` + `record_anchor` both dropped reads COLD):

- `d1167d3` reviewer — 24REDACT-P3 ACCEPTED + **24REC-P3 gated RED** (G-L2.2i teeth + 2 controls)
- `fea244b` builder — **the fix**: genesis anchor + `record_keyed` marker
- `56e4ece` builder — REPORT-24REC-P3
- `ac245ae` Dave — revert the builder-authored CONTRACT row + close the PROMPT-BUILD §3 loophole
- `ecf31f6` reviewer — **24REC-P3 ACCEPTED** (mutant pass over G-L2.2i, 4 new mutants)
- `6d8a59f` REPORT-COMPLETION (HEAD)

Only one accepted unit to falsify: the **24REC-P3 fix**.

---

## §1 — The 24REC-P3 fix FALSIFIED BY EXECUTION → SOUND, remediated with teeth. NO NEW OPEN FINDING.

### What shipped
`services/knowledge/record_chain.go` + `store.go` + `sealed_open.go` + `cmd/scd/provision.go`:

- A separate `record_keyed` table (single MAC'd row, id=0) written ONCE at the first `InstallAnchorKey` —
  a persisted witness that "this store was committed to keyed (authenticated) mode".
- A **genesis anchor** (`record_anchor` count=0, tail=`""`, MAC'd) written alongside it, so a genuinely-cold
  keyed store reads `present=true` and verifies clean.
- `ensureKeyedGenesis` is **idempotent by the marker**: once the marker exists it returns without touching the
  anchor, so a wiped anchor stays absent (a reopen-after-wipe does NOT re-mint the genesis and re-hide the wipe).
- `VerifyRecord`'s `!present && count==0` branch now consults the marker: **keyed ⇒ tamper**, never-keyed ⇒ cold.
- `InstallAnchorKey` now returns `error`, error-checked at `provision.go` and re-armed on `ReopenCorpus` (the
  reopen re-persists the marker+genesis on the fresh corpus file, then `carryRecord` overwrites the genesis
  with the real carried anchor — verified consistent).

### Re-proved the reviewer's acceptance by execution (teeth are real)
In-package probe (`/tmp/prover20`, torn down), reusing the gate's `keyedTamper` helper:

| Probe | VerifyRecord result | Verdict |
|---|---|---|
| drop `record` + `record_anchor` (the 24REC-P3 attack), reopen keyed | **`record verify: the store is keyed but the record anchor is absent … the authenticated trail was destroyed`** | **DETECTED** — my round-7 hole is closed |
| genuinely-cold keyed store (zero appends) | `nil` (clean) | control GREEN (genesis anchor gives present=true) |
| drop `record` only (anchor survives) | `record verify: WIPE/TRUNCATION — anchor attests 3 … only 0 present` | control GREEN |

Full `gates/L2.2` suite GREEN (0.467s); full `gates/provision-reopen` GREEN (18.7s, incl. hdiutil sealed
reopen). Fix is internally sound — genesis MAC verifies, Append's upsert replaces genesis with the real anchor
on first append, marker/genesis coexistence is consistent, reopen re-persists correctly. **24REC-P3
REMEDIATED-BY-EXECUTION — Dave can flip Status.**

### The residual I measured — and why it is NOT a routed finding
The fix moves the silent-wipe bar from "drop 2 tables" to "drop 3 tables". Measured on box:

- drop `record` + `record_anchor` + **`record_keyed`**, reopen keyed → **`VerifyRecord` = `<nil>` (reads COLD)**.
  On reopen, `migrate()` recreates all three tables empty → `ensureKeyedGenesis` sees the marker absent →
  re-mints marker+genesis → `present=true, count=0` → clean. Three authenticated rows destroyed, byte-cold.
- `record_keyed` has **no append-only trigger** (unlike `record`): a raw 2nd connection `DELETE FROM
  record_keyed WHERE id=0` succeeds (1 row affected) where `DELETE FROM record` is refused (error 1811).

**This is the acknowledged, inherent recursion, not a defect.** The `store.go` schema comment states it
verbatim: *"A DDL attacker who ALSO drops THIS table returns to cold-shaped — the same recursion the anchor
has; it terminates only at the seal, docs/00 §3."* It is **not gateable**: no in-file structure survives
`DROP TABLE` of itself, so gating drop-all-three just relocates the regress to a fourth table. The reviewer's
mutant suite correctly does NOT attempt it.

**Anchored to `docs/00` (re-read from file this pass).** §3 (lines 56-64) scopes the record's adversary:
a **captured box is sealed, not readable** — at rest the whole sqlite file is GCM ciphertext, so `DROP TABLE`
is impossible and the seal genuinely terminates the recursion for the scoped adversary. The *only* way to reach
drop-all-three is a hostile process with raw write access to the **decrypted, live** working DB — and §4/§5
place that out of scope (no second developer — "don't build a trust boundary with nobody on the other side";
single trusted operator; no terminal ever). The L2.2 trigger/anchor/marker machinery is defense-in-depth, not
the `docs/00`-scoped guarantee. So for the adversary `docs/00` actually names, "terminates at the seal" holds.
**Routing drop-all-three would cost a builder cycle chasing an unachievable in-file property with no `docs/00`
justification (§4: do not manufacture).**

### Cleared-with-notes (LOW, NOT routed — recorded so the next prover doesn't re-run blind, and so the honest
limit is stated precisely; same family as pass-13's "MAC defeats REWRITE not DELETE" note, which itself later
grew into this whole 24REC lineage):

- **N1 — the "terminates only at the seal" claim is imprecise about *which* adversary.** For the at-rest /
  capture adversary (the one `docs/00` §3 names) it is correct: ciphertext at rest, no DDL possible. For a
  *while-open* raw-2nd-connection DDL adversary it is **false** — the seal would faithfully re-seal the wiped
  plaintext on Close, producing valid ciphertext of a cold-shaped DB; the seal does not catch it. That
  adversary is simply **out of `docs/00` scope**, not seal-defended. If the deployment model ever admits a
  hostile local process (multi-tenant box, a second executable with DB access), this residual reopens and the
  only real terminus is an **out-of-file** keyed-witness — the seal envelope / mission-key custody
  (24WIRE-P1), which a raw-sqlite attacker cannot reach — rather than an in-file marker that shares the file's
  fate. Not actionable today; flagged for the revisit trigger.
- **N2 — `record_keyed` is not append-only-protected** (DML-deletable via raw conn) while `record` is. Not
  bar-lowering: a silent wipe still requires DDL (`DROP TABLE record`) because `record`'s delete trigger
  refuses DML, so the marker's DML-deletability adds no reachability. A minor consistency wrinkle only.

---

## §3 — Tripwires

- **RECORD APPEND-ONLY** — GREEN by execution. Raw-DML refused (triggers, error 1811); DDL drop-both/
  drop-record detected via anchor + genesis + marker (L2.2 full suite GREEN). The reopen route to the record
  (pass-16/17 falsification) stays closed + per-round-observed (provision-reopen GREEN incl. G-REOPEN-e/g).
- **NO-UNAUTH-READ** — GREEN (STORE traversal gstorei, 0.295s). Reopen reads server-derived staging path,
  not request input.
- **PROVENANCE (deterministic half)** — GREEN (g12g computed-not-laundered, 0.282s). Tier-LIVE g13e
  unreachable-by-prover (would perturb the live appliance; last proven passes 8 & 12).
- **SEAL crypto open/seal/reopen** — EXERCISED GREEN on-box via provision-reopen (hdiutil RAM disk, GCM path).
  **Fail-closed-on-TAMPER** (G-L23c, SE-codesign) unreachable this pass (no codesign build); `services/seal`
  + `seal_db.go` **byte-identical** since `191377d` (the 24REC-P3 fix touches only knowledge + provision), so
  unchanged-since-last-genuinely-proven (real SE, passes 13/14).
- **SANDBOX-DENIES-NET** — unreachable-per-round (L1.2 frozen; last proven LIVE pass 14).

## §4b — intent / self-drift (REPORT-COMPLETION landed → due)
Self-check FIRST — re-read `docs/00` §3-§6 from file: my compressed intent (append-only record = a first-class
store sealed under the one SE-wrapped DEK; the box "reports its own truth"; `never-fired` is a visible runtime
state) **MATCHES** §3 lines 61-64/67-68. **No prover self-drift.** 24REC-P3 traces DIRECTLY to §3 "the system
reports its own truth" — a keyed store that wipes-reads-cold would falsely report never-fired, the exact
violation the fix closes = correction toward intent, zero capability accretion. **No OPERATOR-lane intent
question this pass.** REPORT-COMPLETION's "no open product defect / frontier dry" is honest with respect to the
falsification classes I ran, provided N1's scope caveat is understood.

## Probe classes run this pass
recursion-escalation (drop N+1 tables), tamper-witness-fragility (in-file marker vs whole-file fate),
DML/trigger-protection asymmetry, reopen-seam re-verification (marker carried across swap), fix-teeth
re-execution (self-defect resurrection = the 24REC-P3 attack), §3 tripwire re-execution, §4b intent/self-drift,
claim-vs-mechanism precision.

## Verdict
**NO NEW OPEN FINDING** from the classes run at `6d8a59f`. 24REC-P3 remediated-by-execution (Dave flips
Status). The residual drop-all-three is the documented, inherent, un-gateable recursion; for the `docs/00`-scoped
adversary the seal is a genuine terminus. Two LOW cleared-with-notes recorded above, neither routed. The loop
is a 3-role fixed point at HEAD modulo Dave's pending Status flips on the reviewer-accepted rows.
