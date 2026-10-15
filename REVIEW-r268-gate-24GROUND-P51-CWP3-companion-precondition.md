# REVIEW r268 — gate `24GROUND-P51`'s companion fix (`CWP-3`, topical/entity-overlap precondition)

## Phase

Orientation: `ops/conductor/STOP` is absent (the operator's `surface/export` merge landed since r267;
the sentinel is gone from the tree). `bdbc3a8cc` (builder, last round) found no unblocked work: "G-CWP
companion-fix (D-35) and L3.7 both reviewer-CONTRACT-gated." `D-35` (`ops/conductor/DECISIONS-LOG.md`)
rules the companion-fix SHAPE in-delegation and explicitly directs: "Reviewer lane: open the new
CONTRACT (or amend `G-CWP`'s own, not-yet-accepted one) before any builder work on `sentenceContradicts`
starts." That is this round's work — Phase C/§4 (gate the next unit), not an acceptance pass: `G-CWP` has
never been green, so there is no mutant pass owed yet.

Priority: `24GROUND-P51` and `24GROUND-P52` are both HIGH and both reviewer-CONTRACT-gated per r267's
own "Next" section; `D-35`'s ruling names `24GROUND-P51` specifically and directs the reviewer to open
it first ("before any builder work on `sentenceContradicts` starts"). Took that one. `24GROUND-P52`
(`G-CLD`'s sibling carve-out) and `24GROUND-P47-READING` (a re-measurement, not a CONTRACT) are next in
queue, named in §Next below — not started this round, per the "breadth never replaces acceptance-first,
but keep the builder fed" posture: one unit's CONTRACT, done properly, is this round's unit.

## What I did

**Amended `gates/grounding-contradiction-wire/CONTRACT.md`** (not a new unit — `G-CWP` has never been
accepted, and `D-35` explicitly permits amending it rather than opening a sibling). Added:

- **`CWP-3`** (§1 corollary): the companion fix must discriminate on topicality, not bare token identity.
  States the two naive mechanisms a correct fix must NOT reduce to, with a control proving each:
  - "require a shared capitalized/proper-noun entity" (the literal shape `entityGuard` uses) — defeated
    by `G-CWP-neg`'s own existing rows, which share zero entities and must still poison.
  - "require any shared content token" — defeated by the NEW `G-CWP-ctl-genericword` arm, which shares
    only the generic verb `"used"` and must NOT poison, despite the real entailer arguing Contradiction
    at `prob≈0.999`.
- **New arm `G-CWP-ctl-genericword`** (§2/§3): fixture reused verbatim from `24GROUND-P51`'s own measured
  ACOG/SUSAT pair (no new pair invented, same discipline every other unit in this file follows).
- **Two residuals** (§4 items 5/6): this fixture measures one incidental word, not a closed generic-verb
  survey; and this unit does not fix `24GROUND-P52` (same root-cause family, different function/code path
  — `secondDisjunctByFullName`, not `sentenceContradicts`).
- **Two mutants** added to the owed list (§5 items 3/4): precondition-deleted (both new/old controls must
  go RED), and precondition-narrowed-to-entity-only (the naive mechanism `CWP-3` names — `G-CWP-neg` must
  go RED while the new control stays green). Existing two mutants (§5 items 1/2) unchanged.
- Change log entry #3, inserted in correct chronological order after #2 (caught and fixed an ordering
  slip while editing — the first draft landed #3 textually before #2 in the table; re-read before
  running anything and reordered).

**Measured RED before writing a line of CONTRACT text** (same §0 discipline the unit already follows):
disposable scratch package `api/grounding/zzdebugcwp3/` (external test package, avoids the import-cycle
that a same-package scratch file hits against `api/grounding` — recorded here since it cost one failed
attempt), pinned real entailer via `gates/entail-pin/loadout-entail.json`, deleted after, `git status
--short` clean before and after except the two files this review commits. Direct `client.Entails` on the
ACOG/SUSAT pair: `LabelContradiction`, `prob=0.9991553055183914`. `grounding.ChunkBacksClaim` on the
two-sentence chunk: `false` (refused), want `true`. RED, as predicted.

**Added the row to the gate's own test file** (`g_cwp_contradiction_wire_test.go`): `genericWordRows` +
subtest `GCWPctlgeneric_a_shared_generic_word_alone_must_not_poison`. Ran the full unit:

```
=== RUN   TestGroundingContradictionWire
--- PASS: GCWPsanity_the_real_backend_argmaxes_contradiction_on_these_pairs
--- PASS: GCWPneg_a_direct_same_subject_negation_must_poison_the_chunk   (still poisons correctly)
--- FAIL: GCWPctl_an_unrelated_second_sentence_must_stay_admitted        (pre-existing red, unchanged)
--- FAIL: GCWPctlgeneric_a_shared_generic_word_alone_must_not_poison     (NEW, red as predicted)
FAIL
```

Exactly the state the amendment predicts: nothing that was green went red, nothing that was red for a
reason this amendment doesn't touch moved, and the new arm is red by construction.

## Integrity checks (this round)

```
sh scripts/citations.sh --check                                       -> cited=429 resolving=424 violations=0
sh scripts/lineage.sh --check                                          -> files=423 json-bindings=12 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     -> ok
just tripwire                                                          -> TRIPWIRE: deterministic subset GREEN
```

## Where the builder's/prior reviewer's work was right

`D-35`'s ruling correctly identified that neither (a) nor (b) of the three candidate fix shapes (stricter
threshold, recalibration) was obviously right, and that (c) — a topical/entity-overlap precondition — was
the one with an existing precedent in this file (`entityGuard`/`claimContentFloor`'s own posture). That
reading held up under direct measurement: the real motivating case (`24GROUND-P51`'s own ACOG/SUSAT pair)
is precisely a false-topical-overlap case, not a calibration-boundary case — the model's own confidence is
0.999, nowhere near a threshold edge, so no amount of threshold recalibration (candidate (b)) would have
fixed it without also losing real contradictions at similar confidence. The ruling's own binding — require
a with-overlap control, not just the unrelated-pair case — caught something real: the two obvious
implementations of "topical/entity-overlap precondition" (entity-only, any-token) each fail one of the
two controls, which is exactly why `D-35` insisted on both being in the fixture before builder work
starts, rather than letting the builder discover it mid-implementation.

## My own error, named

First attempt at the scratch measurement put the throwaway test file directly in `api/grounding/` as a
same-package test (`package grounding`) importing `superconductor/services/entail`, mirroring an earlier
scratch pattern I'd seen referenced in this file's own history (`api/grounding/zzdebug/`). That failed
immediately with "import cycle not allowed in test" — `services/entail` imports `api/grounding` for the
`Label`/`Entailer` types, so a same-package test importing `services/entail` is a cycle that an
external-package test (`package zzdebugcwp3`, importing `api/grounding` as a client) is not. Cost one
failed `go test` round-trip; recorded here rather than silently redone.

## Next

Whoever picks up the next round: `24GROUND-P52` (G-CLD's `secondDisjunctByFullName` carve-out, same
root-cause family, different function) still needs its own CONTRACT amendment — a `leadDenotesEntity`-
style fix mirroring FRA-3's own shape, per that row's own text. `24GROUND-P47-READING` is a
re-measurement of `gates/L3.8`'s `wantRefused` constants against `docs/07` rev 3's `downgrade_reason`,
not a CONTRACT — do that one whenever a reviewer round has slack, it does not block builder work. `L3.7`
(thread memory) is pinned as the next PRODUCT unit once the grounding stream's gated units are fed to the
builder — per `ops/conductor/ADDENDUM.md`'s "KEEP THE BUILDER FED," the builder now has `G-CWP`'s amended
CONTRACT to build against (`sentenceContradicts`'s topical-overlap precondition) without the reviewer
needing to idle until `24GROUND-P52` is also gated.

No acceptance is owed this round: `G-CWP` has never been green (§5's mutants stay unrun, as they have
since the unit was created — correctly, since a mutant pass against a still-red gate certifies nothing).
