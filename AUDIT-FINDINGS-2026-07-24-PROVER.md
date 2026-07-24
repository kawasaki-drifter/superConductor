# PROVER pass — 2026-07-24, HEAD `cf713b8`

First prover pass under the unmanned loop (`drive.sh` round 1; reviewer + builder already reported DRY this
round). Falsified by execution on the box (Go 1.26.4), from the *property*, not the code. Units accepted since
the last audited sha (`75dd91b`): **24SEC-1** (traversal), **23STORE-F3/F4/F5** (two-tier verify), **24TRIP-P1**
(tripwire target). Tripwires re-checked regardless of acceptance (§3). Intent pass (§4b) run — a whole tier
(STORE two-tier verify) plus L2.4 ingestion landed.

Copy worked in `/tmp/prover-sc`; all probes torn down; the live tree carries only this file + the OPEN-FINDINGS
rows + the AUDIT-LOG line.

---

## §4b intent — prover self-check FIRST

Re-read `docs/00-PRODUCT.md` from the file before judging any unit. My working summary of the intent (answer
from a classified corpus with citations; refuse to fabricate; compute in a sandbox; **tier bound to the weights
not the name, fail-closed**; provenance never launders; sealed store; append-only record; no terminal; single
air-gapped MacBook that can be captured) **matches the file — no prover drift this pass.** Recording the check
per §4b (the prover noticing its own compression is the most valuable thing this section produces; this pass it
found the summary aligned).

Unit→invariant traces, all newly-landed units reach a `docs/00` sentence directly:
- STORE two-tier verify (23STORE-F3/F4/F5) → §3 *"The tier is bound to the weights, not the name. A
  hash-verified loadout, fail-closed on mismatch."* Manifest-identity (step 1) + blob-content (step 2) is
  exactly *bound to the weights*. **Not drift.**
- 24SEC-1 traversal confinement → §1 *"It can be captured; that is a design input"* + no arbitrary file read on
  the loopback API. **Not drift.**
- L2.4 ingestion / dedup-preserves-provenance (24L24-F1) → §2 ANSWER *"cited to the source"*; a source that
  vanishes in dedup breaks citation. **Not drift.**

One **integrity** finding surfaced by the intent pass (P-2 below): a scope decision recorded as landed in the
IMMUTABLE `docs/02` that the doc does not carry.

---

## FINDING P-1 (record-append-only tripwire) — the "even raw SQL cannot edit it" claim is false; the at-rest half rests on the UNBUILT L2.3 seal

**Where.** `services/knowledge/store.go:14` (doctrine comment), `:97-105` (the two triggers), gate
`gates/L2.2/g22_stores_test.go:22 TestG22a_RecordIsAppendOnly` (tripwire).

**Property claimed.** `docs/00` §3 / `docs/02` L2.2: *the record is append-only — no deletion, no in-place edit
reaches it.* The code states it absolutely: *"the record is append-only because there IS no Update/Delete/Set
method AND a SQLite trigger aborts any UPDATE/DELETE against the record table — **even raw SQL against the file
cannot edit it**."*

**Effect measured (raw second connection to the store file — the "attacker with file write" the comment
addresses):**
```
rows before: 1
REFUSED  UPDATE record              -> constraint failed: record is append-only (1811)   [BEFORE UPDATE trigger]
REFUSED  DELETE FROM record         -> constraint failed: record is append-only (1811)   [BEFORE DELETE trigger]
rows after UPDATE/DELETE attempts: 1
ALLOWED  DROP TRIGGER no_delete     -> no error
ALLOWED  DELETE after drop-trigger  -> no error       rows: 1 -> 0
ALLOWED  DROP TABLE record          -> no error       table destroyed
```
DML (UPDATE/DELETE rows) is genuinely blocked. **DDL is not:** `DROP TRIGGER record_no_delete; DELETE` empties
the record, and `DROP TABLE record` destroys the whole audit trail. No trigger fires — SQLite triggers are DML,
not DDL. The absolute claim is false.

**Silent, which is the sharp edge.** `Open`'s `migrate()` is `CREATE TABLE IF NOT EXISTS` — so after a `DROP
TABLE`, the next start recreates an **empty** record with the triggers reinstalled. A wiped audit trail and a
fresh cold appliance are byte-for-byte indistinguishable. That is the `docs/00` §2/§3 *never-fired-vs-working*
distinction failing at the record level: the platform that is built to "report its own truth" cannot tell that
its history was erased.

**Why the gate and its mutant both miss it.** G22a is a **source-text regex** over method names
(`func (x *Store) (Update|Delete|Set|Remove|Overwrite|Truncate)…`), and its tripwire mutant
(`g22a-add-delete-method`) *adds a matching method* — so the mutant is shaped to the regex and both observe a
proxy (method presence), never the effect (can the storage be destroyed?). The deeper trigger line is real but
DML-scoped; nobody wrote a probe that issues DDL, because the property was assumed closed by the two named
mechanisms. `docs/06` §0 exactly: gate and mutant share the author's mental model.

**Reachability / blast radius.** Requires **file-write to the store DB** — the same trust boundary as altering
the loadout or the binary (like 24SEC-1's traversal: *latent, not an open door*). No in-process path reaches it:
`Store` exposes no DDL/Drop method and generated sandbox code holds no DB handle. **But** the true at-rest
defence against a file-write adversary is the **L2.3 crypto-shred seal — which is UNBUILT.** So today the
record's append-only guarantee against anyone with the file is delivered by *nothing*; the comment asserts a
protection the system does not yet have. This is a §3-flavoured tripwire-staleness fact: a load-bearing property
(record integrity at rest) that no automated pass can prove because the unit that would deliver it (L2.3) does
not exist.

**Shape of the fix (property for the reviewer / question for the operator — not code):** SQLite cannot prevent
DDL from a writer connection, so triggers are the wrong tool for the residual. Two honest directions, operator
picks:
  1. **Tamper-EVIDENCE, not tamper-resistance:** give the record seq-continuity + a per-row/chained hash
     checked on read, so truncation or `DROP`+recreate is *detectable* (an empty record that claims to be cold
     can be told from one that was wiped) even though it is not preventable. This is what append-only logs
     normally pair with.
  2. **Correct the claim to match the guarantee:** append-only is enforced against the `Store` API and against
     DML SQL; integrity against an actor with raw file-write is the **seal's** job (L2.3), and until L2.3 lands
     that half is unmet — say so in the comment and the contract instead of asserting "even raw SQL cannot edit
     it." A gate should observe the *effect a deterministic layer can own* (e.g. seq-continuity on read),
     leaving the at-rest half explicitly to the LIVE L2.3 gate.

---

## FINDING P-2 (OPERATOR-lane question) — the ledger says `docs/02` L2.4 was amended with three provenance fields; the immutable doc does not carry them

**Where.** `OPEN-FINDINGS.md` row **24L24-F2** (marked `CLOSED 2026-07-24`) vs `docs/02-DELIVERABLES.md:56`
(frozen L2.4).

**The contradiction, settled by the file.** The 24L24-F2 CLOSED row states: *"Three fields fixed in `docs/02`
L2.4: source (many-to-many), locator (offset/page), ingest identity (run-id + timestamp)"* and routes a gate as
*"owed under 24L24-F3."* Measured against the frozen doc at HEAD:
- `docs/02` L2.4 reads, in full: *"…chunking, **mandatory provenance**, ingestion-time injection screening,
  dedup, embed, index."* — no locator, no ingest identity, no field decomposition.
- `docs/02` change log ends **2026-07-17** ("Created"); `git log --since=2026-07-23 -- docs/02` is **empty**.
- `grep -rniE "locator|ingest identity|run-id" docs/` → **no hits** (only unrelated L1.2 memory-cap text). The
  three fields live only in the scratch `PROPOSAL` file (explicitly *not* a source of truth).

The newest reviewer word (`cf713b8`, which DECLINED 24L24-F3 as unauthorable) is correct that `docs/02` is
unamended; the 24L24-F2 CLOSED row is wrong that the fields "are fixed in `docs/02`." **The two live rows about
the same file disagree, and the file says the amendment never happened.**

**Why this is an intent finding, not bookkeeping.** This is the exact shape 23META-M1 was closed to end (SEVERE:
*a load-bearing mechanism that lived only in chat memory violates `docs/00`'s immutable-doc ordering; it now
lives in a dated doc*) — recurring one unit later. A decision that **expands L2.4's scope** (from "mandatory
provenance" to a specific three-field citation schema) is being treated as governing — a gate is "owed" against
it — while it exists only in the routing ledger and a scratch file, never in the immutable deliverable. `docs/00`
§3 says the immutable docs outrank the ledger; `docs/02`'s own change log says *"Changing it silently is not
[allowed]."* Right now the builder has no immutable spec for what a citation must point to, and locator/ingest-id
— the sub-document granularity `docs/00` §2's *"cited to the source"* and S.6 citation accuracy need — has no
authority behind it.

**Surfaced as a question for Dave (not routed, not gated):** *Did the 24L24-F2 decision intend to amend the
immutable `docs/02` L2.4 with the three provenance fields (source / locator / ingest-identity)? If yes, the
amendment + a change-log entry are owed before 24L24-F3's gate is authorable (the reviewer already declined it
for exactly this reason). If the three-field schema is not in fact wanted in the frozen doc, the 24L24-F2 CLOSED
row overstates what landed and should be corrected. Either way the ledger and the frozen doc must be reconciled —
a scope decision recorded as living in an IMMUTABLE doc that the doc does not carry is the 23META-M1 violation
returning.*

---

## Cleared this pass (recorded so the next prover does not re-run blind, and so "found nothing" ≠ "stopped looking")

- **C1 — traversal / arbitrary-file-read (24SEC-1 tripwire), EXECUTED.** Planted a real secret outside the store
  root and drove 9 hostile tag shapes through the exported API (`../`×N, traversal in the version component
  after `:`, absolute path, `reg/ns/../..`, backslash, sibling-prefix `<root>-evil/…`). Every one refused across
  `Open`/`Resolve`/`Available`; none read the planted file. Both guards (`validateTag` + post-Join containment)
  hold. Tripwire **PROVEN by independent execution**, broader than the gate's single `..`-shape.
- **C2 — two-tier verify seam (23STORE-F3/F5), EXECUTED end-to-end with the real `VerifyArtefact`.** Built a
  realistic store (config + 2 tensor blobs, real sha256 manifest), wired `router.NewVerifying` with the
  production adapter `func(name,pin string){ store.VerifyArtefact(name, LoadoutPin(pin)) }`. Valid artefact
  serves; **weights blob altered in place → refused at step 2**; **config blob altered in place → refused**
  (config IS covered); cache-serves-stale-within-process **confirmed as documented H1** (re-verify only on
  restart). Digest formats consistent (bare-hex pin vs prefixed manifest digest, distinct types) — the F4/F5
  fail-closed-on-everything trap is dead. No finding.
- **C3 — symlink-in-store escape, EXECUTED.** A symlink planted under `manifests/` IS followed by `os.ReadFile`
  (the lexical guards do not `EvalSymlinks`), but the target must be a valid JSON manifest to be usable, and
  planting a symlink requires store-write — the same file-write boundary as P-1, at which point the operator
  could write a manifest directly. No escalation; noted, not a finding.
- **C4 — tripwire target teeth (24TRIP-P1), EXECUTED.** Applied `gstorei-revert-traversal-guard` → `just
  tripwire` exits **1** with the STOP banner; reverted → exits 0. The standing subset genuinely reds on
  regression.

## Probe classes run this pass (guard on the prover's own blind spot, §2)
1. Path-traversal / arbitrary-file-read matrix (property-derived, not the gate's shape).
2. Cross-unit seam end-to-end (router ↔ inference two-tier verify with the real verifier and a real store).
3. Storage-layer effect vs source-proxy (append-only: DML blocked, DDL probed → P-1).
4. Standing-tripwire mutant-teeth verification.
5. Intent / ledger-vs-frozen-doc integrity (§4b) → P-2.

## Tripwire status (§3), stated honestly
| Tripwire | This pass |
|---|---|
| No unauthenticated file read (tag→path) | **PROVEN by execution** (C1, 9-shape matrix). |
| Record append-only | **PARTIAL** — DML blocked (proven); **DDL not blocked → P-1**; the at-rest half depends on the unbuilt L2.3 seal. |
| Provenance never launders (computed) | Deterministic gate **G12g is a source-text purity proxy** (asserts the strings `measured`/`inferred` are absent from the sandbox package), not a runtime-stamping effect; the effect half (a computed result acquiring a `measured` footer at stamp time) not independently reached this pass. Runtime laundering is separately fenced by `envelope.Validate`'s closed class set. Noted, no exploit manufactured (§4). |
| Provenance never launders (tier swap) | **unreachable-by-prover** — LIVE `G13e` (signed loadout, real weights). Last genuinely proven at the L1.3 audit (2026-07-23). |
| Sandbox denies network | **unreachable-by-prover** — LIVE hardware. Last genuinely proven: L1.2 `sandbox-exec` spike, 2026-07-23 (`docs/00` change log). |
| Seal fails closed | **unreachable-by-prover — NEVER proven; L2.3 is UNBUILT.** A load-bearing property (and P-1's true at-rest remedy) that no automated pass can see. Belongs in front of Dave. |
