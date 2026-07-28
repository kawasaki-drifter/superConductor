# AUDIT-FINDINGS 2026-07-28 — PROVER (out-of-loop, round 7)

HEAD `191377d`. Copy-tree at `/tmp/scd-prove`, Go 1.26.4 — verdicts **RUN, not READ**. Probes torn down;
the live tree carries only this file + the OPEN-FINDINGS row + the AUDIT-LOG line.

Units accepted since round 6 (`98958f4`): **24REDACT-P2** (mutant pass, `a8127e7`). **24REDACT-P3** is
BUILT + gate-RED (`191377d`) but not yet reviewer-accepted.

---

## 24REC-P3 (finding) — the AUTHENTICATED record anchor defeats a FORGED anchor but NOT a DELETED one; the CLOSED "authenticated tamper-evidence defeats an attacker who rewrites both" claim is overstated for the delete-anchor variant

**Where.** `services/knowledge/record_chain.go:276-285` (`VerifyRecord`, the `!present` branch);
`record_chain.go:56` + `sealed_open.go:28` + `gates/L2.2/CONTRACT.md`/`24REC-P2` closure note (the claim).
Production caller of the keyed path: `cmd/scd/provision.go:163` (`sealed.InstallAnchorKey`) — this is the
**shipping sealed-store path**, not a test-only seam.

**Property claimed.** 24REC-P2 (CLOSED) + 24WIRE-P1 Part 1 (CLOSED) state that installing the sealed
mission key via `InstallAnchorKey` upgrades record tamper-evidence "from structural to **AUTHENTICATED**",
"**defeating an attacker who rewrites both** [record AND anchor]" (record_chain.go:56; the 24REC-P2 closure
row). The append-only record is a §3 tripwire: a WIPE must be tamper-evident, never read as a cold
appliance.

**Effect measured (RUN, keyed store, `InstallAnchorKey` installed):**

| attack (raw 2nd conn, then `Open`+`InstallAnchorKey`+`VerifyRecord`) | result |
|---|---|
| `DROP TABLE record` **only** (anchor survives) | **DETECTED** — `record verify: WIPE/TRUNCATION — anchor attests 3 row(s) but only 0 present` ✓ |
| `DROP TABLE record` **AND** `DROP TABLE record_anchor` | **`VerifyRecord` = nil — reads CLEAN COLD; 3 rows destroyed silently, 0 rows after reopen** ✗ |

The authenticated anchor catches the attacker who *keeps* the anchor (forge/recompute a wrong-count MAC — the
`hmac:` tag he cannot forge without the key). It does **not** catch the attacker who *deletes* the anchor
table: `Open→migrate` recreates both tables empty, `readAnchor` returns `present=false`, and
`VerifyRecord`'s `if !present { if count > 0 {tamper}; return nil }` path (record_chain.go:280-285) returns
`nil` **without ever consulting whether an anchor key is installed**. A keyed store that finds no anchor is
indistinguishable, to `verify`, from a genuinely-cold keyed store that never appended.

**Root cause / why the gate + its mutant miss it (docs/06 §0).** `G-L22h` and its certified-RED mutant
`g-l22h-anchor-revert` exercise `DROP TABLE record` while **leaving `record_anchor` intact** (the table above,
row 1) — the case the surviving anchor was built to catch. Neither the gate nor its mutant drops the anchor
table, so the `!present && count==0` short-circuit is never reached under a keyed store. The blind spot is the
same shape 24REC-P2 itself was reopened for: the reviewer gated the tamper he modelled (a surviving anchor
that disagrees with the record) and did not model the anchor's own **deletion**. The `struct:`→`hmac:` MAC
upgrade changes what a *present* anchor proves; it changes nothing about an *absent* one, because absence is
adjudicated before the MAC is ever read.

**Relationship to open/closed rows (stated so this is not read as a fresh alarm).**
- **24PROV-P2 (OPEN · REVIEWER)** already MEASURED this exact cold-read on an *authenticated* record, reached
  through the online-ingest **reopen** product route ("re-arming the anchor KEY writes NO anchor row (only
  Append does)… hits the genuinely-cold branch"). This finding is the **route-independent root cause** of
  that: the same `!present` branch, reachable by *any* drop-both — a local write to the RAM-scratch working
  DB, not only the reopen path. 24PROV-P2's proposed fix ("carry the record across the reopen, or refuse")
  fixes the *reopen route*; it does not harden the *verify primitive* against a direct drop-both, and does not
  correct the claim.
- **24REC-P2 / 24WIRE-P1 (CLOSED)** are where the overstated claim lives. The honest limit those rows recorded
  ("with no MAC key… an attacker who rewrites both returns to cold; **authenticated** tamper-evidence defeats
  that attacker") is only half true: authentication defeats *forge-both*, not *delete-both*.

**Reachability / blast radius.** The keyed anchor is the **production** sealed path (`provision.go:163`). The
seal makes the file ciphertext **at rest**, so a powered-off captured box is protected (no key ⇒ no DDL). The
reachable attacker is on a **running** box: (a) local/root write to the RAM-scratch working plaintext DB, or
(b) any product route that recreates the record tables empty — 24PROV-P2's online reopen is a demonstrated
one. Same reach class as 24REC-P1 (file/DB write), graded MED there. The damage is total and silent: the
entire tamper-evident audit trail (docs/00 §3 "the system reports its own truth"; line 62 "append-only
record" sealed beside the corpus) is destroyed and reads as a box that never ran — no signal.

**Shape of the fix (a property for the reviewer to gate — not code).** Make **anchor-absence unambiguous
tamper for a keyed store.** A keyed store must carry an anchor from the moment it is keyed, so that "no anchor"
can only mean "the anchor was removed":
- Write a **genesis anchor row** (`count=0`, MAC'd) at `InstallAnchorKey` (or at `migrate` when a key is
  present), persisted; then in `VerifyRecord`, `present==false` **while a key is installed** is tamper, not
  cold. (A genuinely-cold keyed store then still has its genesis anchor, so the cold and wiped states diverge.)
- Equivalently: bind the "this store is keyed" fact somewhere the drop-both cannot erase together with the
  tables (the sealed metadata / mission-key custody the seal already holds), and require an anchor whenever
  that fact is present.
- **Gate** (author gate-first, from the docs/00 §3 append-only tripwire, without reading this probe): seed a
  **keyed** store with N rows; `DROP TABLE record; DROP TABLE record_anchor`; reopen keyed; assert
  `VerifyRecord` **refuses** (reads tamper, not cold). Today it returns nil. The existing `G-L22h`
  drop-record-only case must stay green (the surviving-anchor detection is real and must not regress).
- **Correct the claim** (docs/06 §3): `record_chain.go:56`, `sealed_open.go:28`, and the 24REC-P2 closure
  note say the key "defeats an attacker who rewrites both". Narrow it to "defeats an attacker who **forges**
  the anchor; an attacker who **deletes** the anchor still reads cold until the keyed-store-requires-anchor
  check lands."

**Note for Dave (scope).** This is a REVIEWER-lane hardening of the record primitive, tightly coupled to the
already-OPEN 24PROV-P2 (same `!present` branch, different reach). If 24PROV-P2 is fixed by a record-carry that
*always writes an anchor on reopen*, that closes the reopen route but leaves the direct drop-both and the
overstated claim; the genesis-anchor property above closes both. Whether to fold this into 24PROV-P2 or track
it separately is an operator call.

---

## Cleared this pass (recorded so the next prover does not re-run them blind)

- **C1 — 24REDACT-P2/P3 token↔result content divergence, both verbs.** `screened-text ⊇ streamed-text` holds.
  ANSWER (streamAnswer): `AssembleAnswer` keeps each claim's `Text` verbatim (answer.go:72), so
  `answerText(ans)` (what the screen sees) carries every word later streamed as a `token` — no divergence.
  REPORT (streamReport): `AssembleReport` replaces an ungroundable line's prose with the literal `"UNKNOWN"`
  (report.go:71); the P3 loop (verbs.go:274-279) skips `token` for any line whose `rep.Lines[i].Text ==
  agent.Unknown`, and every ungroundable line is *exactly* that sentinel, while every grounded line keeps
  `l.Text` (report.go:78) == the screened text. Gate `guard-output` green by execution (14.3s). The P3 gate
  drives at **T1, served (no block)** — the majority production path — so P3 is production-reachable, not a
  block-only fix.
- **C2 — content-block reachability on the verbs.** The `Blocked` path fires only at `ScreenMaximum`, and
  `ScreeningDepthFor` returns Maximum only for `T3 && PathOperatorFacing` (content.go:77-82). This is **by
  design** — docs/01 §6 heading is literally "**T3 output screening**, graduated by destination"; T1/T2 are
  trusted origins that flag-but-pass, and op-access would lift the block anyway. Not a dead control: a **T3**
  reasoning model **is** eligible at "unclassified" (`classCeiling("unclassified")==T3`, router.go:254 +
  `eligible`), so `router.Serve(Reason,"unclassified")` can return a T3 entry → the P2 block path is
  production-reachable when a foreign reasoning model is provisioned.
- **C3 — leak via the `screened`/`error` channels.** On block, `screenAndMaybeBlock` emits only `note`
  (a fixed operator string), `categories` (policy codes e.g. "S9"), and the depth — never the content
  (`ScreenOutcome.Output` is empty when `Blocked`, content.go:86). No content leaks through the block event or
  the marshal-error fallback.
- **C4 — the P3 index guard's 1:1 invariant.** `AssembleReport` builds `emitted := make([]Claim, len(lines))`
  and indexes `for i, l := range lines` (report.go:54-56), so `rep.Lines` is exactly `len(proposed)` — the
  `rep.Lines[i]` in the `range proposed` loop cannot panic or misalign.

## Tripwires (§3) — checked by execution this pass

- **Record append-only — DML:** PROVEN green (`just tripwire`: L2.2 `TestG22g_RecordRefusesRawDML`).
- **Record append-only — DDL, drop-record-only (anchor survives):** PROVEN green (L2.2 `G_L22h`; and re-measured
  directly — detected "anchor attests 3 but only 0 present").
- **Record append-only — DDL, drop-BOTH under a key:** **FALSIFIED** → 24REC-P3 above.
- **No unauthenticated file read (loopback):** PROVEN green (STORE `TestGStoreI_TraversalTagFailsClosed`).
- **Provenance never launders (computed):** PROVEN green (L1.2 `TestG12g`).
- **Provenance never launders (tier, LIVE):** unreachable-by-prover (needs livegate/real weights); last
  genuinely proven L1.3 `G13e` livegate.
- **Seal fails closed:** unreachable-by-prover (SE signing); last proven on M5 2026-07-26 (per tripwire target).
- **Sandbox denies network:** unreachable-by-prover (LIVE Seatbelt hardware); last proven 2026-07-23 spike.

## §4b intent — re-read docs/00 from file

Re-read `docs/00` §2/§3 + change log. My working summary of intent had **not** drifted. 24REDACT-P2/P3 trace
directly to docs/00 line 28 (REPORT: "every line is cited or says `UNKNOWN`… a confabulated report is the
worst failure this platform can have") + line 106 (content-refusal mechanism operator-ratified 2026-07-27) —
intent-aligned, no drift candidate. The append-only record traces to line 62 (zeroize covers "provisioned
corpus + append-only record"); 24REC-P3 is a hardening of that invariant, not a scope question.

## Probe classes run this pass

1. Seam/divergence (token vs result vs screened vs error, both verbs).
2. Reachability (is the block/screen path taken at the tier production serves).
3. Claim-vs-code (comment asserts "authenticated defeats rewrites-both" → measured false for delete-anchor).
4. Tripwire re-execution (append-only DML + DDL both variants, traversal, provenance-computed).
5. Index-invariant (AssembleReport 1:1 count the P3 guard relies on).
