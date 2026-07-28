# PROVER pass 17 — out-of-loop falsifier

- **HEAD:** `f83d223` (delta since pass 16 `b1e7832` = 5 commits — the loop's response to my OWN pass-16
  findings 24PROV-P2/P3: `69a5b9f` reviewer gate-first RED G-REOPEN-e/f, `d489cbe` builder decouple
  record + fail-closed reopen, `78e8fbc`/`f83d223` round 2 both GREEN; `109166c` prover bookkeeping).
- **Toolchain:** Go 1.26.4 + just 1.55.1, macOS M5. `OpenSealed` RUNS here (hdiutil RAM disk available) —
  the sealed reopen gates and my sealed probes **executed**, not skipped. Verdicts RUN.
- **Work in `/tmp/prover17`;** live tree touched only by appended findings. Probes torn down; tree clean.

---

## §1 — the newly-accepted unit: the fix to 24PROV-P2/P3. FALSIFIED BY EXECUTION → SOUND.

The builder's fix: `carryRecord(ctx, dst, src)` copies the append-only record — every row (seq, id,
time, kind, class, data, prev_hash, row_hash) VERBATIM plus the out-of-table anchor (count, tail_hash,
mac) — across a corpus swap; `ReopenCorpus` now builds the new served store on a FRESH working file and
opens+carries the record BEFORE closing the old store (fail-closed); `ReopenUnsealed` is the unsealed twin
wired into `cmd/scd/main.go`; `SealedDB.retargetWork` repoints the seal to the new working file.

Executed probes (all in `gates/provision-reopen` under `-tags gate`, RUN + torn down):

1. **PROBE1 — sealed record GROWS after reopen (the seam the gate skips).** G-REOPEN-e proves the record
   *survives*; it never appends after the reopen. Append 3 → reopen → carried 3 rows verify → **append 2
   more → 5 rows, `VerifyRecord` still attests.** `Append` computes `nextSeq = COALESCE(MAX(seq),0)+1`
   (not the AUTOINCREMENT counter) and `lastHashTx` reads the carried tail, so the chain resumes from the
   carried tail hash and the anchor re-arms consistently. **CLEARED.**
2. **PROBE2 — the UNGATED unsealed path.** `ReopenUnsealed` (production default's fallback, no
   deterministic gate — CONTRACT change-log admits it) carried 3 rows, verified, grew to 4. **CLEARED.**
3. **PROBE3 — wiped==cold defeated via the product route** (my pass-16 24PROV-P2). Post-reopen record is
   3 rows, `VerifyRecord`=nil-as-in-clean (not the cold branch); a reopen no longer reads as a cold box.
   **CLEARED.**
4. **PROBE4 — at-rest round trip (the load-bearing seam G-REOPEN-e does NOT cover).** The gate proves
   survival in the RAM working DB only. Append 3 → reopen → **`Close` (seal to ciphertext) →
   re-`OpenSealed` (restart) → 3 rows, verifies.** `retargetWork` repoints the seal at the new working
   file correctly; the carried record persists at rest and survives a reboot. This also EXERCISES the seal
   open/seal/reopen crypto deterministically on-box (see §3). **CLEARED.**

24PROV-P3 fail-closed re-verified by G-REOPEN-f (RUN GREEN): a corrupt-corpus reopen fails at the
`Open`/`carry` step with the old store still serving the prior snapshot — no closed-handle error.

**Conclusion:** the fix is genuine, not a green-lie shaped to the gate. 24PROV-P2 and 24PROV-P3 are
**remediated by execution** across every seam I could reach (in-RAM survival, continued growth, unsealed
twin, at-rest reboot round trip, fail-closed on write/open failure). Dave can flip their Status.

---

## NEW FINDING — 24TRIP-P3 (MED, REVIEWER lane): the reopen route to the append-only record has a gate but NO per-round tripwire observer.

**Where:** `justfile` `tripwire` `-run` subset (line 62) vs. `gates/provision-reopen/G-REOPEN-e`.

**Property claimed:** the append-only record is a §3 tripwire — "the record is append-only; no deletion
reaches it" — whose silent regression is unrecoverable and is re-proven every round by `just tripwire`
(`24TRIP-P1`, CLOSED). Pass 16 (`24PROV-P2`) showed the online corpus reopen was a live *deletion route*
to that record that the tripwire did not observe. The loop fixed the defect and added `G-REOPEN-e` to
observe the route.

**Effect measured (RUN, teeth proven):** `G-REOPEN-e` is a `gate`-tagged test in
`./gates/provision-reopen/` — it is **NOT** in the `just tripwire` deterministic `-run` subset, which for
append-only runs only `TestG22a_RecordIsAppendOnly | TestG22g_RecordRefusesRawDML | TestG_L22h_` over
`./gates/L2.2/`. Those exercise raw-conn UPDATE/DELETE and DDL detection — **never the whole-DB reopen
route**. I regressed `carryRecord` to a no-op (`if true { return nil }` — my exact pass-16 defect
resurrected: the reopen drops the record) and measured:

```
just tripwire                                   → EXIT 0  (deterministic subset GREEN — BLIND)
go test -tags gate -run TestGReopenE ...        → FAIL: "3 authenticated rows before, 0 after" (CATCHES IT)
```

Reverted → both green again.

So the standing per-round guard is blind to a regression of the record-carry fix. The append-only §3
tripwire's coverage of the product reopen route lives only in a `gate` run at provision-reopen acceptance,
not in the every-round `just tripwire` that `drive.sh` invokes (`24AUTO-P1`).

**Why gate+mutant miss it (docs/06 §0):** identical to `24TRIP-P2` — the gate itself is SOUND (teeth
proven above), but its verdict is not *observed* per-round. No mutant inside `gates/provision-reopen` can
catch "this gate is absent from the tripwire subset"; the defect is a coverage/receptacle gap in the
standing observer, not a logic error a mutant orbits. It is the 23META-M1 "no receptacle" shape applied to
a gate, one property over from where I found it in pass 14.

**Reachability / blast radius:** any future edit that regresses the record carry — a "simplification" of
`ReopenCorpus` back to whole-file replacement, a drop of the `carryRecord` call, or a broken
`ReopenUnsealed` — would sail past `just tripwire` every round and be caught only when someone next
re-accepts `gates/provision-reopen` with a full `-tags gate` sweep. Between those, a re-ingest of a
running box would once again silently destroy the tamper-evident audit trail (`docs/00` §3), with the
per-round tripwire GREEN. This is the *same* wiped==cold loss whose per-round invisibility `24TRIP-P1`
exists to prevent — the tripwire was built precisely so this class of regression cannot go unobserved
between prover passes.

**Fix property (for the reviewer to gate — NOT code):** give the reopen route to the record a standing
per-round observer. Add `TestGReopenE_RecordSurvivesCorpusReopen` (and consider
`TestGReopenF_FailedReopenLeavesStoreServing`) to the `just tripwire` `-run` subset so a regression of the
record carry reds the per-round tripwire, independent of provision-reopen acceptance — the same remedy the
loop applied to `24TRIP-P2`. **Caveat to flag:** `G-REOPEN-e` `t.Skipf`s when `OpenSealed` is unavailable
(no macOS hdiutil RAM disk); on the M5 appliance it runs, but a tripwire whose observer can silently skip
should be recorded `unreachable-per-round` on non-hdiutil hosts (the `docs/06` staleness pattern) so a skip
does not read as a pass. The unsealed carry (`ReopenUnsealed`) has NO deterministic gate at all
(CONTRACT change-log: "verified at acceptance") — a per-round observer for it would need a small
deterministic unsealed test (my PROBE2 is the shape; it needs no hdiutil).

---

## §3 — TRIPWIRES (re-proven every pass)

- **RECORD APPEND-ONLY — re-proven GREEN, my pass-16 falsification CLOSED.** The reopen route no longer
  wipes the record (PROBE1–4). Raw-DML + DDL-detection halves GREEN in `just tripwire` (exit 0). **BUT the
  reopen route's per-round observer is missing — see 24TRIP-P3.** DML/DDL surface: `TestG22a`/`TestG22g`/
  `TestG_L22h` GREEN.
- **SEAL — open/seal/reopen crypto EXERCISED GREEN deterministically on-box** for the first time via
  PROBE4 (OpenSealed→ReopenCorpus→Close/Seal→re-OpenSealed round-trips a real GCM-sealed store on the RAM
  disk). The **fail-closed-on-tamper** half (`G-L23c` tampered blob REFUSED) needs the SE-codesigned
  binary — NOT built this pass → **unreachable-by-prover this pass; last proven passes 13/14 on real SE.**
  `ReopenCorpus`'s only seal-adjacent change is `retargetWork` (a `workPath` string repoint) +
  `shredDBFiles(oldWork)`; the GCM seal/unseal path in `services/seal`/`seal_db.go` `OpenSealedDB` is
  unchanged, and PROBE4 shows the reopened store re-seals and re-opens intact.
- **NO-UNAUTH-READ — GREEN.** `TestGStoreI_TraversalTagFailsClosed` in the tripwire subset (exit 0).
  `ReopenCorpus`/`ReopenUnsealed` read a server-derived staging path (`<staging>/corpus.db`), never
  request input — no new traversal surface.
- **PROVENANCE-NO-LAUNDER — deterministic half GREEN** (`TestG12g` in subset). Tier-LIVE `g13e`
  **unreachable-by-prover** (ollama cp/rm would perturb the operator's live appliance — pass-13/14
  precedent; last proven passes 8 & 12). Product byte-identical on the provenance path.
- **SANDBOX-DENIES-NETWORK — LIVE, unchanged-since-last-proven** (pass 14; L1.2 frozen, product
  byte-identical). Not re-run deterministically this pass.

---

## §4b — intent / drift (convergence-adjacent; re-read docs/00 from file)

Self-check FIRST: re-read `docs/00-PRODUCT.md` in full. My compressed intent — the append-only record is
a first-class store sealed BESIDE the corpus, "one workspace, one key, one zeroize" — **matches §3 lines
61-64 and the 2026-07-23 change-log exactly. No prover self-drift.**

The record-carry fix traces DIRECTLY to `docs/00` §3 (the append-only record must not be destroyed by a
corpus swap; it is sealed beside the corpus under one key). It is a **correction toward intent** — closing
my own 24PROV-P2 — not capability accretion. `carryRecord`/`ReopenUnsealed`/`retargetWork` are the
mechanism of that correction, each justified by the §3 invariant, not by another unit's CONTRACT. **No
drift; no OPERATOR-lane intent question this pass.** 24TRIP-P3 is a §1-class coverage defect in a
legitimate unit, routed to the reviewer — not an intent question.

---

## Probe classes run this pass

seam (record×corpus lifetime; record continued-growth post-reopen); at-rest round-trip (reopen→seal→
restart); ungated-twin execution (unsealed carry); tamper-evidence evasion re-measure (wiped==cold);
fail-closed inversion (corrupt-corpus reopen, re-confirmed via G-REOPEN-f); **tripwire-coverage teeth**
(regress carryRecord → tripwire blind vs gate red); §4b intent/drift self-check.

## Cleared this pass

- 24PROV-P2 record-wipe — CLOSED by execution (PROBE1–4); carry is verbatim, chain+anchor intact, grows
  and re-seals correctly.
- 24PROV-P3 fail-NOT-closed — CLOSED by execution (G-REOPEN-f RUN GREEN; old store serves prior snapshot
  on a forced write/open failure).
- Post-reopen record growth (Append after carry) — chain resumes from carried tail, verifies.
- At-rest reboot survival — carried record persists through Close/Seal/re-OpenSealed.
- Doubled peak scratch during reopen (old work.db + new staged file coexist on the 256 MB RAM scratch):
  bounded (corpus AOI-bounded per `docs/01` §7); an oversized re-ingest fails-closed via the P3 fix, not a
  safety break — **noted, not routed.**
- Unsealed old-store not closed by the caller (`provision_ingest.go` swaps `s.store` but never `Close()`s
  the store passed to `ReopenUnsealed`, which leaves it open) — a bounded resource/handle leak on the
  non-default PBKDF2 interim path, rare (operator-driven re-provision) — **LOW, noted, not routed.**

## Not proven this pass (unreachable-by-prover)

- seal-fails-closed-on-tamper (SE-codesigned binary) — last proven 13/14.
- tier-launder LIVE `g13e` — would perturb the live appliance — last proven 8 & 12.
- sandbox-denies-network LIVE — last proven 14.
