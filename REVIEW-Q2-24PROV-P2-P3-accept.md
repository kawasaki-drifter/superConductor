# REVIEW — Q2 provision-reopen: ACCEPTANCE (mutant pass) + 24TRIP-P3 closed

**Phase §3 (ACCEPTANCE) for `gates/provision-reopen`, plus OPEN-FINDINGS 24TRIP-P3 (REVIEWER lane).**
At `b6ba633` the whole `provision-reopen` unit was green with an **empty `mutants/`** — it had never had a
mutant pass (built in two rounds, `b1e7832` a–d then `f83d223` e–f, each "stopped for the mutant pass").
Gates are frozen and green, so per §3 I read the implementation for the first time and wrote the mutants.

## What I did

### 1. Mutant pass — 7 gates, 7 recorded mutants, every one RED

Wrote `gates/provision-reopen/mutants/` (each `*.sh` applies the mutation from repo root, verifies it
applied **against code**, `*.gate` = the `go test -run` pattern that must red):

| gate | mutant | the thing it deletes | RED via |
|---|---|---|---|
| G-REOPEN-a | `g-reopen-a-no-served-loadout-swap` | drops `s.loadout.Store(&served)` on refresh (the pre-Q2 next-boot lie) | `--apply-all` |
| G-REOPEN-b | `g-reopen-b-clears-served-on-refuse` | clears the served roster on a REFUSED refresh (fail-NOT-closed / half-swap) | `--apply-all` |
| G-REOPEN-c | `g-reopen-c-no-served-store-swap` | drops `s.store.Store(newStore)` on ingest (next-boot lie) | `--apply-live` (livegate) |
| G-REOPEN-d | `g-reopen-d-no-shred-plaintext-staging` | drops `knowledge.ShredCorpusFile` → plaintext corpus at rest (seal breach) | `--apply-live` (livegate) |
| G-REOPEN-e | `g-reopen-e-carryrecord-noop` | `carryRecord` → no-op (the exact pass-16 24PROV-P2 defect) | `--apply-all` |
| G-REOPEN-f | `g-reopen-f-close-before-validate` | closes served store BEFORE write/open (the 24PROV-P3 defect) | `--apply-all` |
| G-REOPEN-g | `g-reopen-g-unsealed-drops-carry` | drops the record carry from `ReopenUnsealed` (unsealed twin) | `--apply-all` |

Each mutant reproduces a defect a real build could ship — not theatre. `--apply-all` (CI) verbatim:

```
g-reopen-a-no-served-loadout-swap.sh: RED  (gate TestGReopenA_LoadoutServedSwap caught it, -tags 'gate')
g-reopen-b-clears-served-on-refuse.sh: RED  (gate TestGReopenB_LoadoutFailClosedServedIntact caught it, -tags 'gate')
g-reopen-c-no-served-store-swap.sh: DEFERRED to the box (livegate — needs Ollama + provisioning/loadout.json).
g-reopen-d-no-shred-plaintext-staging.sh: DEFERRED to the box (livegate ...).
g-reopen-e-carryrecord-noop.sh: RED  (gate TestGReopenE_RecordSurvivesCorpusReopen caught it, -tags 'gate')
g-reopen-f-close-before-validate.sh: RED  (gate TestGReopenF_FailedReopenLeavesStoreServing caught it, -tags 'gate')
MUTANT PASS (CI): every gate-tagged mutant made its gate RED; 2 livegate mutant(s) DEFERRED to the box
```

`--apply-live` on the box (Ollama + nomic-embed + hdiutil all present — certifies c/d and all others) verbatim:

```
g-reopen-a-no-served-loadout-swap.sh: RED  (gate TestGReopenA_LoadoutServedSwap caught it, -tags 'gate')
g-reopen-b-clears-served-on-refuse.sh: RED  (gate TestGReopenB_LoadoutFailClosedServedIntact caught it, -tags 'gate')
g-reopen-c-no-served-store-swap.sh: RED  (gate TestGReopenC_StoreServedSwap caught it, -tags 'gate livegate')
g-reopen-d-no-shred-plaintext-staging.sh: RED  (gate TestGReopenD_SealedMissionReopensSealed caught it, -tags 'gate livegate')
g-reopen-e-carryrecord-noop.sh: RED  (gate TestGReopenE_RecordSurvivesCorpusReopen caught it, -tags 'gate')
g-reopen-f-close-before-validate.sh: RED  (gate TestGReopenF_FailedReopenLeavesStoreServing caught it, -tags 'gate')
g-reopen-g-unsealed-drops-carry.sh: RED  (gate TestGReopenG_UnsealedReopenCarriesRecord caught it, -tags 'gate')
MUTANT PASS: every recorded mutant made its gate RED.
```

RED for c/d is a real observation, not a skip: c `t.Skipf`s on a non-200 ingest (embedder missing) and d
Skips without hdiutil — both would read GREEN/VACUOUS. RED means the gate ran its real assertion and the
mutant broke it. **Gates a–g: DONE.**

### 2. G-REOPEN-g authored at acceptance — honouring the builder's HOLE #1

The builder's `REPORT-Q2-24PROV-P2-P3` **HOLE #1** asked me directly: *"The reviewer's mutant pass should
attack `ReopenUnsealed`'s carry directly — a mutant that drops the `carryRecord` call there would go unseen
by any deterministic gate."* **The builder is right** (see below). I measured it: mutant
`g-reopen-g-unsealed-drops-carry` (neuter the unsealed carry guard) left **G-REOPEN-a/b/e/f all GREEN** —
e/f observe only the SEALED `SealedStore.ReopenCorpus`; c reads `/v1/library` (the corpus, not the record).
So the unsealed twin of the exact defect prover pass 16 caught had **no deterministic observer**.

That is a protocol hole the acceptance itself exposed (§4's sole legitimate ground for adding a gate at
acceptance), so I authored **G-REOPEN-g** (`g_reopen_record_unsealed_test.go`, recorded in the CONTRACT
change-log 2026-07-28 #2): host-independent (plain `knowledge.Open`, no hdiutil/sealed scratch), it observes
the unsealed `carryRecord` seam on every host. Green on the clean tree; RED under its mutant. **The same
mutant now reds only G-REOPEN-g** (a/b/e/f stay green) — the blind spot is closed and the closure is proven.

**Anchor asymmetry checked and found SOUND (not a defect):** `InstallAnchorKey` is called only on the
sealed path (`cmd/scd/provision.go:163`), so an unsealed mission has no anchor to lose; `ReopenUnsealed`
correctly carries rows without an anchor (the record-anchor MAC is a sealed-mission construct —
`services/knowledge/store.go:54` "nil = structural-only"). I did **not** raise a false finding here.

### 3. OPEN-FINDINGS 24TRIP-P3 (REVIEWER lane) — closed

The finding: the online-reopen route to the §3 append-only record has a gate (G-REOPEN-e) but **no per-round
`just tripwire` observer**, so a record-carry regression would again go silent between prover passes (the
23META-M1 "no receptacle" shape applied to a gate, one property over from 24TRIP-P2). Fix property: add the
record-survives-reopen gate to the tripwire `-run` subset.

I added **two** observers to the `just tripwire` deterministic subset (`justfile`):

- **G-REOPEN-g** (unsealed, **host-independent**) — runs and reds on *every* host, so the record-carry has
  teeth even on non-macOS CI. This is the stronger remedy the finding's "consider also" caveat points at,
  and it directly closes the finding's worry that a skip leaves the tripwire toothless off-box.
- **G-REOPEN-e** (sealed, anchor-authenticated) — run `-v`; a SKIP (no hdiutil) is classified
  `UNREACHABLE-PER-ROUND`, never read as green (the `docs/06` never-fired-vs-working distinction the finding
  asked me to fold in). On the actual deployment box (macOS + hdiutil, where `drive.sh` runs) it is observed
  for real.

Teeth, both halves, proven by execution (with the justfile wiring in place):

```
CLEAN:            record-survives-reopen sealed (§3) ... green (observed this round)   → TRIPWIRE ... GREEN
g-mutant (drop unsealed carry): host-independent G-REOPEN-g reds → TRIPWIRE FAILED ... STOP
e-mutant (shared carryRecord no-op): sealed G-REOPEN-e RED       → TRIPWIRE FAILED ... STOP
revert → GREEN again
```

This matches the finding's MEASURED demonstration exactly and is the same remedy applied to 24TRIP-P2.

## The builder's `## HOLES`, each resolved

1. **Unsealed `ReopenUnsealed` carry has no in-package gate — "attack it directly."** **RESOLVED, and the
   builder was RIGHT.** Measured vacuous against a/b/e/f; authored G-REOPEN-g + its mutant to close it, and
   wired G-REOPEN-g into the tripwire (host-independent teeth). Honouring this channel plainly: the builder
   caught a real reviewer blind spot before I did.
2. **In-flight append racing the carry may be missed.** **Deferred (accepted edge).** The CONTRACT already
   defers the strict in-flight property ("checked by mutant, not a flaky timing race"); a single-operator
   online reopen is a controlled provisioning step. `carryRecord`'s best-effort snapshot is documented at its
   definition. No gate compelled.
3. **Basename alternation assumes the initial working file is `work.db`.** **Accepted, noted.** `OpenSealed`
   sets exactly `scratchDir/work.db`, so the `work.db`↔`work.reopen.db` toggle is sound today (single call
   site). This is a self-consistency invariant, not an observable truth/availability property — no non-vacuous
   effect-mutant exists for it, so I did not manufacture one. If the working filename ever changes at open,
   the invariant moves with it — recorded for the next audit.
4. **Unsealed reopen leaks the prior store handle (round-1 HOLE #4).** **Accepted, noted.** `ReopenUnsealed`
   deliberately leaves the old store open (in-flight reads serve against it); a bounded leak, not a
   truth/availability defect, matching the CONTRACT's in-flight deferral.

## My own errors, named

- **I hit the runner-reverts-uncommitted-non-gate-edits GOTCHA.** I ran `sh scripts/mutants.sh --apply-live`
  while the `justfile` (tripwire wiring) was dirty. `apply_one`'s `changed` set is *every* dirty non-gates
  file, so my justfile edit was swept into the temp-commit + restore and **reverted to HEAD** — the very
  behaviour `scripts/mutants.sh` warns about ("commit your work before running a pass"). It silently undid
  my 24TRIP-P3 wiring, and the immediately-following tripwire-teeth check ran against the *reverted* justfile
  and (wrongly) stayed green. I caught it, re-applied the justfile edits, and re-verified the teeth **without**
  re-running the runner. Everything under `gates/` (CONTRACT change-log, the new gate, the mutants) survived
  because the runner excludes `gates/`. **Lesson (recorded to memory): run the mutant pass first, wire the
  tripwire after — or commit the tripwire edit before running.**
- **Scope call I want on the record:** authoring G-REOPEN-g at acceptance is a gate addition, which §4 permits
  only when acceptance exposes a protocol hole. I did not add it on a hunch — I wrote the attacking mutant
  first and *measured* it vacuous against the frozen gates, and the builder had independently flagged the same
  seam. Both are recorded so the addition is auditable rather than asserted.

## Final state

- `gates/provision-reopen`: 7 gates, 7 mutants, `--apply-live` all RED; `--verify-coverage` passes.
- `just tripwire`: GREEN, with `record-survives-reopen unsealed(§3)` (every host) + `sealed(§3)` (on-box)
  observers; both proven to red under a record-carry regression.
- Tracked changes this pass: `justfile` (tripwire wiring), `gates/provision-reopen/CONTRACT.md` (change-log
  #2), and new untracked `gates/provision-reopen/g_reopen_record_unsealed_test.go` + `mutants/`.
- **24PROV-P2, 24PROV-P3, 24TRIP-P3** are worked to completion on the REVIEWER lane; their `Status` in
  `OPEN-FINDINGS.md` is Dave's to flip (I do not edit that file).
