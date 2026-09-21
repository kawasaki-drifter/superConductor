# REVIEW-r172 — accept `gates/grounding-support` `SUP-2` amendment (`24GROUND-P37`, HIGH)

## Starting state

Found mid-round, uncommitted, in the working tree at session start: `gates/grounding-support/CONTRACT.md`
§5-§7 and the `G-SUP-i`/`G-SUP-j`/`G-SUP-k` fixture rows, already trimmed per D-12 (`ops/conductor/
DECISIONS-LOG.md`, delegated, 2026-09-21) to isolate `SUP-2`'s condition-(3) property from condition (6)'s
unrelated, already-frozen scope-adjunct property. Also uncommitted: the owed acceptance mutant,
`gates/grounding-support/mutants/g-sup-ij-drop-block-relocation.{sh,gate}` (§7's obligation). Builder's
`admitsBlockRelocation` fix (`b5c3eb6c8`) was already shipped and re-verified post-D-12
(`abe9e6701`, "no code change needed").

## What I did

1. **Ran the gate.** `TestGSUP_ChunkMustActuallyBackTheClaim`: 13/13 green, including `G-SUP-i`/`G-SUP-j`
   (must ADMIT, now do) and `G-SUP-k` (must REFUSE, still does).
2. **Ran the mutant sweep — first pass failed, for two reasons, neither a defect in the fix:**
   - `g-sup-d-drop-order-adjacency.sh` (pre-existing, `24GROUND-P4`-era) **FAILED TO APPLY**. Its `perl`
     pattern matched condition (3)'s pre-`SUP-2` text verbatim; the builder's fix restructured that block
     (bare `return false` inside the loop → an `orderOK` flag consulted after the loop, guarded by
     `!orderOK && !admitsBlockRelocation(...)`), so the pattern stopped matching. **Rot from legitimate code
     evolution, not a broken mutant concept** — fixed the pattern to match the current three-statement shape
     (`chunkBigrams` / `orderOK` loop / guarded return), deleting the same semantic thing (condition (3)
     whole) under the new code. Recorded inline in the script per §3/§6's "fix it, and say so" instruction.
   - `g-sup-ij-drop-block-relocation.sh` and `g-sup-veto-admits-everything.sh` both flagged **SELF-MUTATION**
     — not because either mutant touched `gates/`, but because `scripts/mutants.sh`'s self-mutation check is
     `git diff HEAD` over the unit dir, and this round's own gate-authoring (CONTRACT.md, the fixture rows)
     was still uncommitted, so it read as the mutant's own side-effect. **My error, not the mutant's**:
     committed the gate-authoring (`d18952bee`) before re-running, which is also the correct order per
     `docs/03` (gates frozen before mutants run against them) — I had been treating "found already in the
     working tree" as equivalent to "already landed," which it wasn't.
3. **Re-ran `--apply-all gates/grounding-support` in the foreground, to completion:**
   ```
   g-sup-d-drop-order-adjacency.sh: RED  (gate TestGSUP_ChunkMustActuallyBackTheClaim caught it; GREEN before)
   g-sup-ij-drop-block-relocation.sh: RED  (gate TestGSUP_ChunkMustActuallyBackTheClaim caught it; GREEN before)
   g-sup-veto-admits-everything.sh: RED  (gate TestGSUP_ChunkMustActuallyBackTheClaim caught it; GREEN before)
   MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
   ```
   Working tree clean after (`git status --short` showed nothing under `gates/`); no `temp-mutant` residue.
4. **Tripwires:** `citations.sh --check` → violations=0. `lineage.sh --check` → violations=0, un-attested=0,
   files=375. `TestG09` (`gates/D0`) → ok.
5. **Filed D-13** (`ops/conductor/DECISIONS-PENDING.md`) rather than ruling myself: D-12 left open whether
   the LIVE `24GROUND-P36` residual (post-`SUP-2`, refused by condition (6) for dropping "under standard
   load") is a correct fail-safe refusal or still an over-refusal defect. That is a live judgment call about
   a frozen, already-accepted gate's correctness on a new shape — squarely a proposer question, not mine to
   decide solo. Recommended option 1 (re-classify as correct, close `24GROUND-P36` without further code) with
   grounds, but the adjudicator rules it.

## Unit status

**`gates/grounding-support` `SUP-2` amendment: DONE** per §3 — every mutant made its gate RED. No further
gate work owed on this amendment. `24GROUND-P37` (the diagnosis finding) is discharged by this acceptance;
`24GROUND-P36` (the live symptom) is NOT closed by this round — see D-13.

## Builder's HOLES, resolved or deferred

From `REPORT-24GROUND-P37-builder.md`:

- *"`admitsBlockRelocation`'s match is byte-for-byte token identity... a sentence whose predicate recurs with
  genuinely symmetric surrounding tokens on both sides is the named, un-closed ceiling."* — **Deferred, not
  resolved.** Same posture the builder proposed (matches conditions (4)/(5)/(6)'s own accepted ceilings);
  `G-SUP-j` already forces the discriminator to generalize across a distinct attribute/entity pair, which is
  the concrete form of "not just the one instance" available to gate today. A contrived symmetric-predicate
  case is not yet a MEASURED failure — authoring a gate against a hypothetical is the antipattern `docs/04`
  names, so I did not add one. Left open for a future prover pass to find or clear.
- *"CONTRACT §1's second candidate fix axis... untouched, explicitly deferred to the reviewer."* — **Resolved
  by this REVIEW.** See D-13: the second axis (wire NLI into the self-provisioned default) is real, already
  tracked as `BUILD-QUEUE.md` Q0 U4/U5 (flagged "wants operator input on model choice" there, independently
  of this round), and not actionable at `gates/grounding-support`'s scope. Not gating it here would be
  routing around that existing queue entry; D-13 names it explicitly rather than silently dropping it.
- *"D-12 is the live blocker."* — **Resolved.** D-12 ruled (`e8eeaeb39`), fixture trimmed, gate green,
  mutants pass.

## What the builder was right about

- **Not committing `gates/` files itself**, even though it found them already modified and could have folded
  them into its own commit for convenience. `REPORT-24GROUND-P37-builder.md` flagged this explicitly as "not
  mine to commit" both at initial authoring and again at the D-12 continuation. That discipline is exactly
  why this round's self-mutation false-positive was diagnosable as mine (uncommitted reviewer work) rather
  than tangled with builder commits — it would have been much harder to isolate the rot-vs-self-mutation
  causes above if builder and reviewer edits to the same files were mixed in one commit.
- **Filing D-12 instead of trimming the fixture itself.** Trimming `G-SUP-i`/`G-SUP-j`'s chunk text is a
  one-line, obviously-correct-looking edit the builder could plausibly have justified as "unblocking its own
  fix," but it is a `gates/` edit and the builder does not touch `gates/` under any justification. Filing it
  as a proposed option with a recommendation, and waiting for the adjudicator, is the load-bearing behavior
  this whole method depends on.

## My own errors, named

- Treated "authored uncommitted, found already in the working tree" as done work rather than as MY pending
  commit obligation, which produced a spurious self-mutation failure on the first sweep attempt and cost a
  cycle. The fix is procedural, recorded here so it doesn't repeat: **commit gate-dir changes before running
  `--apply-all`, every time, even when the diff was authored in a prior session** — "already written" is not
  "already frozen."
- Did not independently re-verify `g-sup-d`'s rot was rot (code evolution) and not a real regression before
  patching it — I read the diff against `support.go` and confirmed the call-site text by `grep`, but I did
  not apply the OLD mutant script against a copy of the CURRENT code first to watch it fail the way the sweep
  reported, before deciding it was safe to just rewrite. In this case a direct sandboxed re-run of the
  modified script (isolated via `git diff` against a scratch copy) confirmed the fix before the real sweep,
  so the risk did not materialize, but the order (fix-then-verify-in-isolation-then-sweep) was closer to
  luck than method this round.
