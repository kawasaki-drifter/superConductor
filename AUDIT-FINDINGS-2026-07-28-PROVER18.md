# PROVER pass 18 — out-of-loop falsifier

**HEAD:** `796d099` (Track A convergence report). **Prior pass:** 17 @ `f83d223`.
**Toolchain:** Go 1.26.4 + just 1.55.1 + hdiutil, macOS M5. **Verdicts: RUN** in `/tmp/prover18` copy;
live appliance (`scd` pid 17989) untouched; live tree carries only this appended finding record.

**Result: NO NEW FINDING.** The delta since pass 17 is entirely the loop's response to my OWN pass-17
finding **24TRIP-P3** — falsified by execution → **SOUND, remediated with teeth**.

---

## Delta since pass 17 (`f83d223..HEAD`, 4 commits)

`git diff --stat` is unambiguous: **ZERO product code changed.** The 22 touched files are
`gates/provision-reopen/*` (new gate `G-REOPEN-g` test + the 7 mutant scripts a–g), `justfile` (tripwire
wiring), `gates/provision-reopen/CONTRACT.md` (2 change-log entries), and `.md` docs. Therefore every
load-bearing product property (seal, sandbox, provenance, record DML/DDL, verbs streaming) is
**byte-identical to what pass 17 proved** — verified by `git log --oneline f83d223..HEAD -- '**/*.go'`
outside `gates/` returning empty.

The 4 commits:
- `f642b62` reviewer round 5 — added `G-REOPEN-g` gate + 7 mutants (a–g), wired `TestGReopenE`/`TestGReopenG`
  into `just tripwire`, mutant-certified a–g RED via `--apply-live`.
- `0a465fd` — committed the tripwire wiring the `--apply-live` sweep had reverted (the known GOTCHA:
  `--apply-live` reverts dirty non-gate files, e.g. `justfile`).
- `b6ba633` — recorded my pass-17 into AUDIT-LOG (bookkeeping).
- `796d099` — REPORT-COMPLETION (Track A CONVERGED).

This is a direct response to pass-17 24TRIP-P3 (*the reopen route to the append-only record has a gate but
no per-round tripwire observer*), so §1 is the falsification of that fix.

---

## §1 — 24TRIP-P3 fix FALSIFIED BY EXECUTION → SOUND, teeth proven

**The claim:** the online-reopen route to the §3 append-only record now reds `just tripwire` per-round,
host-independent, no green-lie.

**Guard against the pass-15 zero-match green-lie first.** Both names the tripwire `-run` selects
(`TestGReopenG_UnsealedReopenCarriesRecord`, `TestGReopenE_RecordSurvivesCorpusReopen`) exist as real funcs
(`grep` for `func Test…`). No typo → no "-run matches nothing → exit 0" lie.

**Baseline** (`just tripwire`, clean HEAD): **EXIT 0**, and G-REOPEN-e printed `green (observed this round)`
— i.e. hdiutil is present so the SEALED gate actually **RAN**, not skipped.

**Teeth, two ways — I resurrected my own pass-16/17 defect and watched the tripwire catch it:**

| Mutant (my defect resurrected) | file | G-REOPEN-e | G-REOPEN-g | `just tripwire` |
|---|---|---|---|---|
| `g-reopen-g-unsealed-drops-carry` (`if old != nil && false`) | `store.go` | green (unaffected) | **FAIL — 3 rows before, 0 after** | **EXIT 1** (via `detg`, host-independent) |
| `g-reopen-e-carryrecord-noop` (`return nil` first stmt) — the **shared** `carryRecord` | `record_chain.go` | **FAIL** | **FAIL** | **EXIT 1**, sealed line printed **`RED`** |

- Mutant g reds `just tripwire` through `detg` (the host-independent `G-REOPEN-g`, plain `knowledge.Open`,
  no hdiutil) — so the tripwire has teeth **even on a non-macOS CI host where G-REOPEN-e skips**.
- Mutant e (the exact pass-16 `carryRecord`→no-op / 24PROV-P2 wipe) reds **both** gates because
  `carryRecord` is shared by the sealed and unsealed reopen — and the SKIP-classifier correctly detected the
  real failure (`reopen_rc != 0`), set `det`, and printed `RED`, **not** green.

**SKIP-classifier is not a green-lie.** On a no-hdiutil host, G-REOPEN-e `t.Skipf`s → `go test` exits 0 →
the `grep -q -- '--- SKIP: TestGReopenE'` branch classifies it `UNREACHABLE-PER-ROUND` (docs/06
never-fired-vs-working), which is neither red nor green. The load-bearing tooth in that case is the
host-independent `detg`/G-REOPEN-g, which I proved reds on both mutants. A mishandled skip therefore cannot
produce a false-green: the teeth are carried by an independent, always-run gate. **SOUND.**

**24TRIP-P3 is REMEDIATED-BY-EXECUTION — Dave flips Status.** Between prover passes, a re-ingest of a running
box that dropped the record now reds `just tripwire`, exactly what pass 17 asked for and what 24TRIP-P1
exists to guarantee.

## Mutant-suite non-vacuity (new committed artifacts a–g)

The 7 mutant `.sh` scripts are all new in this delta, so I independently executed the deterministic ones
rather than trust the acceptance sweep:
- **e** (sealed carryRecord no-op): G-REOPEN-e FAIL by effect (uses real hdiutil RAM-scratch). ✔
- **f** (24PROV-P3 close-before-validate): G-REOPEN-f FAIL by **effect** — served store errors
  `sql: database is closed` after a forced failed reopen on a real `/Volumes/sc-g-reopen-f-*` RAM disk
  (also exercises the seal open/reopen GCM path on-box). ✔
- **g** (unsealed drops carry): G-REOPEN-g FAIL by effect (3→0 rows). ✔
- **a** (`TestGReopenA_LoadoutServedSwap`): RED (exit 1). ✔
- **b** (`TestGReopenB_LoadoutFailClosedServedIntact`): RED (exit 1). ✔ (GOTCHA: mutant b edits
  `cmd/scd/provision_refresh_dark.go`, outside `services/` — `git checkout -- .` to fully revert.)
- **c/d** (`gate && livegate`, sealed store swap / at-rest scan): LIVE — not run this pass; the sealed
  reopen crypto they cover was exercised on-box via e/f.

All reverted; `git status` clean (only the pre-existing untracked `drive-unmanned-*.log`).

---

## §3 TRIPWIRES

- **RECORD APPEND-ONLY — strong pass.** The reopen route (24PROV-P2, my pass-16 falsification) is CLOSED
  *and* now carries a per-round observer with teeth (24TRIP-P3, above). DML/DDL surface GREEN by execution
  (`g22a`/`g22g`/`g-l22h` → `ok gates/L2.2`). Reopen-carry GREEN by execution (baseline) + teeth proven by
  two mutant resurrections.
- **NO UNAUTHENTICATED FILE READ — GREEN by execution.** `TestGStoreI_TraversalTagFailsClosed` → `ok`.
  Reopen reads a server-derived staging path, not request input (proven passes 16/17; no new product route in
  this delta).
- **PROVENANCE NEVER LAUNDERS — deterministic GREEN.** `g12g` green in the baseline tripwire. Tier-LIVE
  `g13e` **unreachable-by-prover** (an `ollama cp/rm` swap would perturb the live appliance pid 17989; last
  genuinely proven passes 8 & 12).
- **SEAL FAILS CLOSED — crypto path EXERCISED on-box, tamper-refuse unreachable this pass.** The seal
  open/seal/reopen GCM path ran on a real hdiutil RAM disk via G-REOPEN-e/f. Fail-closed-**on-tamper**
  (`G-L23c`, needs an SE-codesigned test binary) not built this pass; `services/seal` + `seal_db.go`
  byte-identical since passes 13/14 (`retargetWork` is a workPath repoint only) → **last genuinely proven
  13/14**.
- **SANDBOX DENIES NETWORK — LIVE, unreachable-per-round.** `L1.2` byte-identical (frozen); last proven by
  enforcement pass 14.

No tripwire has been unreachable long enough to itself become a finding: seal-tamper (13/14) and
sandbox-net (14) are recent and their code is frozen.

---

## §4b — intent / self-drift (convergence-adjacent)

**Self-check first.** Re-read `docs/00` from the file. My compressed intent — *the append-only record is a
first-class store sealed beside the corpus, a §3 tripwire property* — MATCHES `docs/00` §3 line 62
("provisioned corpus + append-only record … one zeroize renders the whole workspace") and line 104
("one workspace, one key, one zeroize"). **No prover self-drift.**

**Unit justification.** The only new artifact (G-REOPEN-g + the tripwire wiring) traces DIRECTLY to `docs/00`
§3 as a **correction toward intent** — it closes the per-round observability gap on the append-only-record
tripwire that I flagged at pass 17. Zero capability accretion. **No drift, no OPERATOR-lane question.**

**Completion-report honesty.** `REPORT-COMPLETION` (796d099) is honest: it names 24REDACT-P2 as
"the honest single hole in an otherwise-converged Track A," flags the Q1 firing-is-a-PROXY latent dead-wire
as "flagged, not hidden," and correctly states Status for 24PROV-P2/P3/24TRIP-P2/P3 is "not yet flipped by
the operator" (Status is Dave's). (Nit, not a finding: its header says `HEAD: 0a465fd` — it was written
against 0a465fd then committed as 796d099; trivially explained.)

---

## Carried, unchanged by byte-identity (product frozen since pass 13/17)

- **24REDACT-P2** (MED / latent HIGH, OPEN · REVIEWER) — the content-refusal BLOCK leaks via the provisional
  `token` SSE pre-stream. `verbs.go` streaming order **byte-identical since `417ace0`** (verified:
  `git log 417ace0..HEAD -- '**/verbs.go'` empty). **The one live product defect; top reviewer frontier.**
- **24INJ-P2** (Spotlight base64 readability), **24DONE-P1** — stand, product frozen.

## Standing LOW note (carried from pass 15, NOT routed)

The `just tripwire` `-run` is a hand-maintained allow-list: a future `G-REOPEN-h` added to the reopen unit
would not auto-join the tripwire. **Less exposed than the antipattern case, though** — `gates/provision-reopen`
is not permanently-red (baseline showed `ok gates/provision-reopen`), so a future gate WOULD surface in a
full `go test ./gates/provision-reopen/` sweep, unlike `gates/antipattern` (A03 ledger keeps it FAIL). Not a
new finding.

---

## Probe classes run this pass

1. Tripwire teeth-by-execution (resurrected my own pass-16/17 defect two ways: `carryRecord`→no-op shared;
   unsealed carry dropped).
2. Zero-match green-lie check on the tripwire `-run` names (both real funcs).
3. SKIP-classifier green-lie analysis (host-independent `detg` carries teeth when G-REOPEN-e skips).
4. Mutant non-vacuity (a, b, e, f, g executed by effect; c/d livegate deferred).
5. §3 tripwire re-execution (append-only DML/DDL, no-unauth-read, provenance-deterministic; seal GCM path
   exercised via hdiutil).
6. §4b intent/self-drift (docs/00 §3 re-read from file; completion-report honesty).
7. Carried-finding byte-identity (24REDACT-P2 via `git log -- '**/verbs.go'`).

**Not "the code is sound" — "no OPEN finding from the classes above at `796d099`."** The builder frontier is
DRY and my pass adds no §1 defect, but the loop is NOT yet a three-role fixed point: 24REDACT-P2 remains
OPEN · REVIEWER (real reviewer work, not stale bookkeeping — OPEN-FINDINGS rule). Read-only on the live tree;
probes in `/tmp/prover18` torn down.
