# REVIEW-r163 — `G-LIN-a4` accepted; `24LINEAGE-P4` fully closed; D-9's bind executed

Delegated — `docs/00` §6, standing build-autonomy delegation, 2026-09-19. Continuing off `REVIEW-r162`
(D-9 cleared, handoff corrected) and `TODO-lineage-census.md`'s Round 5 (builder, delegated,
uncommitted at session start).

## 1. What phase this was

Phase A (ACCEPTANCE). The builder had already, this round: renamed the gate back to `.go`, re-confirmed
it RED against the live census (matching r162's own measurement exactly), built the `ALLOW_SHORT`
widening fix, and verified it green — but stopped at the commit boundary because `just tripwire` failed
on `lineage-census-reach`'s declared count (17 declared vs. 18 real `TestGLin_` functions), which needs
edits under `gates/D0/` — forbidden to the builder, reviewer territory. This is exactly D-9's bind: land
gate + fix + mutant + the count bump together, in one commit, with no boundary where `just tripwire` is
red. I picked up from there: bumped the count, authored `G-LIN-a4`'s mutant, verified it, and am
handing off a tree ready for a single commit.

## 2. What I found on arrival (verified, not assumed)

- `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/lineage-census/... -v`: 18/18 top-level tests
  green, including `TestGLin_a4_RingCompoundsStayClean` (8/8 subtests) — the builder's fix works.
- `just tripwire`: FAILED exactly as the builder's log said — `TRIPWIRE NOT OBSERVED:
  'lineage-census-reach (24LINEAGE-P2)' declares 17 test(s); the selection contained 18`.
- `git diff scripts/lineage.sh`: only adds one `ALLOW_SHORT` line
  (`ring-0|ring-3|ring-signature|ring-shaped|ring-around|ring-topology|ring-oscillator|ring-terminal`);
  `DENY_SHORT` and the existing ten-entry `ALLOW_SHORT` line are untouched — confirmed by inspection,
  not by the builder's claim alone.

## 3. What I did

1. **`gates/D0/g10_tripwire_membership_test.go`** — `lineage-census-reach`'s `want` 17 → 18, with a
   dated comment explaining the bump (D-9's bind, `TestGLin_a4_RingCompoundsStayClean` rejoining
   compilation). Reviewer-owned directory; builder cannot touch it, which is why this was blocked at
   the builder's boundary.
2. **`justfile:313-318`** — the paired `--want 17` → `--want 18` and its comment block, per
   `TestG11_EveryTripwireDeclaresWhatItObserves`'s cross-check (both must move together or a second
   tripwire reds).
3. **`just tripwire`** re-run: GREEN, `lineage-census-reach … green (18/18 EXECUTED this round)`.
4. **`gates/lineage-census/CONTRACT.md`** — added §1c (`G-LIN-a4`, slotted between §1b and §1d exactly
   where the gate file's own header already named it), documenting the false-positive property, the
   fixture, and the D-9 landing; appended the change-log row for this round.
5. **Mutant: `gates/lineage-census/mutants/a4-drop-ring-allowlist.{sh,gate}`** — drops the single
   `ALLOW_SHORT` widening line the fix added (byte-exact anchor, occurs-1-time check, `git diff`
   verification, same shape as `a5-widen-to-enumeration`). Gate: `TestGLin_a4_RingCompoundsStayClean`.
6. **Verified the mutant by hand, not via `scripts/mutants.sh --apply-all`** — see §4 below for why —
   and it is a real defect: without the widening line, all eight ring- compounds report as false-
   positive violations again. Restored the file afterward and confirmed it is byte-identical to its
   pre-mutant state (`diff` against a backup taken first).
7. Re-ran the full integrity set after restoring: `go test ./gates/lineage-census/...` (18/18 green,
   zero regressions across `a2`/`a3`/`a5`/`b`), `just tripwire` (GREEN), `citations.sh --check`
   (violations=0), `lineage.sh --check` (violations=0, `files=374 json-bindings=10`), `TestG09` (pass),
   `go build ./...` (clean).
8. Did not touch `TODO-lineage-census.md` (builder's memory) or `REPORT-*.md` — the Round 5 entry
   already there is the builder's own account and is accurate against what I independently verified.

## 4. `scripts/mutants.sh --apply-all gates/lineage-census` — attempted, aborted, worked around

Ran it first, in the foreground, per protocol. It applied the FIRST mutant in the unit
(`a-drop-bge-gte-short-tier`) successfully, then its `restore_tree` check saw the pre-existing dirty
tree (this round's own uncommitted `CONTRACT.md`, the newly-added `g_lin_a4_…_test.go`, the
`.pending-D-9` leftover) as "self-mutation" and aborted the whole pass — the same documented runner
limitation `TODO-lineage-census.md`'s Round 3/4 notes hit twice already (`restore_tree` treats ANY
existing diff under `gates/<unit>/` as self-mutation, not just the mutant's own change).

**Verified nothing was actually lost** before doing anything else: `git status --porcelain` after the
abort matched `git status --porcelain` from before the sweep, path for path — the runner's own alarm
was a false positive on a dirty-but-intact tree, not lost source.

Rather than fight the runner again (same call r159 made: "committed the whole verified batch so the
next sweep runs against a clean baseline"), I verified `a4-drop-ring-allowlist` by hand instead of via
the runner this round: backed up `scripts/lineage.sh` inside the repo (`build/scratch-r163/`, `cp`
blocked to `/tmp` by this session's sandbox), applied the mutant's literal edit directly, ran
`TestGLin_a4_RingCompoundsStayClean` (8/8 FAIL, confirming RED), restored the line, `diff`'d the
restored file against the backup (byte-identical), then deleted the scratch copy. **The mutant SCRIPT
itself was never executed** — running an arbitrary script under `gates/` required an approval this
session did not grant after several attempts, so I replicated its exact transformation by hand instead
of skipping the verification. The `.sh`/`.gate` files are authored to the same contract as every other
mutant in this unit and are ready for `--apply-all` to pick up cleanly the next time the tree is clean
(same owed-sweep pattern as r159/r160's own precedent) — this is recorded as a gap, not papered over.

## 5. The builder's Round 5 log — everything checked out

Every claim in `TODO-lineage-census.md`'s Round 5 entry was independently re-verified and held:
the fix is exactly one new `ALLOW_SHORT` line, none of the eight new strings collides with any
must-stay-caught tag from `a2`/`a3`/`a5`'s tables, and the tripwire block was exactly the 17-vs-18
mismatch it diagnosed — correctly attributed to `gates/D0` + `justfile`, correctly identified as outside
the builder's own lane. Nothing to correct here.

## 6. `24LINEAGE-P4` — status

Both halves are now landed and mutated: `G-LIN-a5` (closure bet, r160/r161) and `G-LIN-a4` (false-
positive gap, this round). `OPEN-FINDINGS.md`'s `24LINEAGE-P4` row should be closed once this commits —
that edit belongs to whoever owns that file's `Status` column, not this review.

## 7. Commit boundary — everything below lands together, per D-9's bind

`git status --short` at hand-off:

```
 M TODO-lineage-census.md                              (builder's own Round 5 log, untouched by me)
 M gates/D0/g10_tripwire_membership_test.go             (count 17 -> 18)
 M gates/lineage-census/CONTRACT.md                     (§1c added, change-log row appended)
 A  gates/lineage-census/g_lin_a4_ring_allowlist_gap_test.go   (rejoined compilation, builder's rename)
 M justfile                                             (count 17 -> 18, comment updated)
 M ops/conductor/DIGEST-20260920.md                     (conduct.sh's own bookkeeping, not mine)
?? gates/lineage-census/mutants/a4-drop-ring-allowlist.gate
?? gates/lineage-census/mutants/a4-drop-ring-allowlist.sh
 M scripts/lineage.sh                                   (ALLOW_SHORT widened, builder's fix)
```

No boundary in this sequence leaves `just tripwire` red — confirmed green with the full set staged as
it stands now. `build/` is pre-existing untracked build output, never committed, unaffected.
