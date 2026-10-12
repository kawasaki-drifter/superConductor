# AUDIT-FINDINGS-2026-10-12-24CONF-P35 — PROVER PASS 204

**Role:** prover (out-of-loop falsifier). **Scope:** units accepted since PROVER PASS 203 (`AUDIT-LOG.md`,
recorded HEAD `7980c9d96`) through current HEAD `06c99ea84` — 13 commits, dominated by the `D-29` NLI-entailer
activation in `gates/L3.8`'s harness, reviewer round r252's rotted-mutant re-authoring (`24CONF-P33`), the
newly-filed `24CONF-P34`/`D-30` `servedOnly` collision, and builder commit `06c99ea84`'s fix for `24L38-P5`.

## What this pass did

1. **Independently re-verified three claims already made by the AUDIT-CONFORM-2026-10-12 pass and the
   builder's own commit, by execution, not by reading:**
   - `06c99ea84` ("bump scripted composer canary's unknown-tag number past any plausible measured count",
     the `24L38-P5` fix): applied `gates/L3.8/mutants/x10h-unknown-tag-admitted.sh` directly —
     **RED** (`TestGL38X10h_UnknownTagNeverServed` caught it, GREEN before the mutation). Confirmed the fix
     is real, not a second accidental vacuity.
   - Reviewer r252's re-authored mutants (`x7`/`x9` in `gates/L3.8`; `gprj-c`/`gprj-w` in
     `gates/grounding-projection`; `gfrc-w` in `gates/grounding-frame-class`): ran
     `sh scripts/mutants.sh --apply-all gates/L3.8` in full — **MUTANT PASS: all 19 recorded mutants RED**,
     genuine (every one GREEN before its own mutation). The re-authoring against the X10(f)-(j) composer's
     current call shape landed correctly.
   - `24CONF-P34`/`D-30`'s claim that `G-PRJ-w`/`G-FRC-w` are RED-unmutated on HEAD: reproduced directly
     (`go test -tags gate -run 'TestGroundingProjection/GPRJw' ./gates/grounding-projection/` and the
     `GFRCw` equivalent) — both FAIL, identical failure text to the filed finding. Confirmed, not merely
     cited.

2. **Found what the full-package sweep shows that the scoped `-run` re-run in `24CONF-P34`/`D-30` does not**
   — see the new finding below.

3. **Ran the standing tripwires** (`just tripwire`). Result: deterministic subset fails on exactly ONE line,
   `seal-fails-closed EPHEMERAL twins` — `UNREACHABLE-THIS-ROUND (1 ran, 3 skipped, 4 declared — a SKIP is NOT
   a pass)`, because `the screen is LOCKED — the SEP will not issue a key`. This is the SAME standing
   condition PROVER PASS 203 recorded ("the EPHEMERAL seal-fails-closed twins blocked on a locked screen this
   run"), not a new regression — this session has no `osascript`/screen-unlock access (standing rule, this
   box). Every other line in the deterministic block is `green (N/N EXECUTED this round)`; every LIVE-hardware
   line is the same standing `UNREACHABLE-PER-ROUND` set named every prior pass
   (`sandbox-denies-network`, `provenance-never-launders(tier)`, `zeroize-RUNTIME-trigger`, the three
   `provision-*` lines, both `opaccess-*` lines). Named, not assumed clear.

4. **Ran the §4b intent check** (skipped three consecutive passes per PASS 203's own note — risk flagged
   there as rising). Re-read `docs/00-PRODUCT.md` §3 fresh (lines 50-63), not from memory, specifically
   against `D-30`'s own framing of a "genuine policy collision between two already-accepted invariants":
   anti-laundering (`:58-60`, "provenance classes never launder... never silently cited as a grounded fact")
   versus the anti-refusal floor `gates/grounding-projection`/`grounding-frame-class`'s own CONTRACT §2 cites
   (traced further to `docs/01-ARCHITECTURE.md` §7's over-refusal wall, not re-read in full this pass).
   **Conclusion: no drift.** Both sides of the collision trace to real, independent `docs/00`/`docs/01`
   sentences predating this week's work — this is a genuine frozen-invariant collision of the kind `D-30`
   itself says it is, not a case where the loop introduced a requirement `docs/00` never asked for. My own
   working summary of these two invariants, going in, matched the file; no correction to record.

## New finding this pass: 24CONF-P35 (filed to OPEN-FINDINGS.md)

**Where:** `gates/grounding-projection/g_prj_a_projection_is_not_a_citation_test.go:197-223`
(`TestGroundingProjection/GPRJa_the_frame_stripped_claim_is_not_served_measured`) and its mutant
`gates/grounding-projection/mutants/gprj-a-readmit-the-projection.sh`, against `cmd/scd/verbs.go:267-289`
(`servedOnly`).

**The property `24CONF-P34`/`D-30` claimed:** exactly TWO previously-accepted gates — `G-PRJ-w` and
`G-FRC-w` — are RED-unmutated because `servedOnly` strips a correctly-downgraded, frame-stripped witness
claim's text from the served `Claims[]` array. The filing's own measurement section ran two SCOPED `-run`
targets, one per named gate.

**The effect measured:** running the FULL package sweep (`sh scripts/mutants.sh --apply-all
gates/grounding-projection`), which `D-30`'s filing did not run, surfaces a THIRD casualty in the same
package: `gprj-a-readmit-the-projection.sh` reports `INCONCLUSIVE — the gate was already failing on the
UNMUTATED tree`, the identical class as `gprj-w`'s own line in the same sweep output. Independently
re-running `GPRJa` alone (`go test -tags gate -run 'TestGroundingProjection/GPRJa'
./gates/grounding-projection/`) reproduces the failure directly: `"G-PRJ-a INCONCLUSIVE (vacuous): no served
claim carries the witness text, so this arm adjudicated nothing"` at line 201. `G-PRJ-a`'s own in-code
comment (line 202) already names the shared premise: "G-PRJ-w owns that premise and states the §4 fixture
requirement in full" — the two arms are not independently broken, they are the same `servedOnly` strip
observed from two different test bodies, and the second one was never named. The sibling unit does not
share this extra exposure: `--apply-all gates/grounding-frame-class` shows exactly the one named casualty
(`gfrc-w`); `gfrc-a/b/c/e/r` are all still genuinely RED-on-mutation.

Tree restored clean after both sweeps — `git status --short` showed only the pre-existing, unrelated
`ops/conductor/DIGEST-20261011.md` dirt present at this pass's own start, both times.

**Why the gate and the existing finding both missed it:** `24CONF-P34`'s own filing targeted the two gates
it names with scoped `-run` patterns — a reasonable way to confirm two known casualties fast, but
structurally incapable of discovering a third casualty under a different sub-test name in the same file.
`24CONF-P33` itself already named this exact shape for `--verify-applies` ("checks the mutation lands, never
whether the gate currently passes") — the same shape recurs one level up, at the level of "which `-run`
pattern a hand-measurement happens to target."

**Reachability/blast radius — why this matters for the pending ruling, not just as a count correction:**
`D-30`'s own Option 2 ("the anti-refusal floor is satisfied by `refused_claims` incrementing, not by the
claim's text appearing") would not simply leave `G-PRJ-a` where it is today — it would make `G-PRJ-a`'s own
assertion permanently unobservable under the CONTRACT's own terms: `claimsWithText(ans.Claims, witnessText)`
(line 199) can only ever find the witness among SERVED claims, and Option 2 ratifies that the witness is
never served. `len(served)==0` would then fire on every future run, forever, not merely until a fix lands —
turning a currently-RED arm into a permanently-vacuous one, which is a different and arguably worse outcome
than what `D-30`'s text currently describes for the two arms it names. Option 1 (extend L3.8's X8
`unverified` disposition down to `Claims[]`) restores `G-PRJ-a` by the same mechanism it restores `G-PRJ-w`,
since both key on the same served-text premise. Option 3 (accept as deferred-RED) should say so for three
arms, not two.

**Fix (a property, not code):** before `D-30` is closed, re-run `--apply-all` (not scoped `-run` targets)
over both affected units as part of the measurement the ruling cites, and have the ruling's bound text name
`G-PRJ-a` explicitly alongside `G-PRJ-w`/`G-FRC-w`, stating what each option implies for its vacuity
specifically — not only for the two gates a first pass happened to name.

**Status:** OPEN, routed to the SAME adjudication item (`D-30`) — this is a correction to `24CONF-P34`'s
measured scope, not an independent defect requiring a separate ruling.

## Cleared this pass (named per §2's "record what you could not break")

- `24L38-P5`'s fix: genuinely sound, re-measured directly, not vacuous under a second reading.
- Reviewer r252's rotted-mutant re-authoring across all three units named in `24CONF-P33`: genuinely sound
  for `gates/L3.8` (19/19 RED) and for the non-collision arms of `gates/grounding-projection` /
  `gates/grounding-frame-class` (`gprj-b/c/h`, `gfrc-a/b/c/e/r` all RED-on-mutation, clean).
- `D-29`'s bound expectation — that `TestGL38X10a_CompositionHappensAtScale`,
  `TestGL38X10f_HonestMergeOfSamePassageClaims`, `TestGL38X10j_ComposePromptCarriesOnlyMeasuredClaimText`
  reach their real assertions with the entailer live rather than re-failing the premise check — confirmed:
  all three report GREEN-before-mutation in the `--apply-all` sweep, i.e. they pass unmutated.

## Probe classes run this pass

(1) orientation — compared `AUDIT-LOG.md`'s last recorded HEAD (`7980c9d96`, pass 203) against `git log` to
scope the 13-commit range. (2) direct re-execution of a specific mutant (`x10h`) the ledger claims was just
fixed, rather than trusting the commit message. (3) full-package `--apply-all` sweeps (not scoped `-run`
targets) over all three units named in `24CONF-P33`/`24CONF-P34`, specifically BECAUSE the filed findings'
own measurements used scoped `-run` patterns — probing the seam between "what a hand-picked `-run` target
confirms" and "what the full package would have shown," the same class of gap `24CONF-P33` named for
`--verify-applies`. (4) independent re-run of the two named-RED gates (`GPRJw`, `GFRCw`) to confirm the filed
finding rather than taking its quoted output on faith. (5) standing-tripwire re-execution (`just tripwire`).
(6) the §4b intent check, re-read from the file rather than from memory, after three consecutive passes
skipped it.

## Not run, gap named

Did not re-run `scripts/lineage.sh --check` this pass (no model-roster-touching commit in the 13-commit
range; deferred as low-value this pass, not forgotten). Did not probe `24GROUND-P41` (the frame/adjunct
guard inertness under the real entailer) independently — it is diagnosed-but-not-yet-fixed, so there is no
accepted work to falsify yet; the right prover moment for it is after a build lands, not before. Did not
extend the full-sweep probe (item 3 above) to EVERY unit in `gates/`, only the three named in this window's
own findings — a repo-wide rot sweep is a reviewer/auditor-owned periodic act (`docs/03` §3), not a
per-pass prover obligation, and the last full sweep is recorded in `AUDIT-CONFORM-2026-10-12.md`.
