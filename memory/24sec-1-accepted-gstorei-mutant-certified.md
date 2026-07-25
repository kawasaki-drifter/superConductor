---
name: 24sec-1-accepted-gstorei-mutant-certified
description: 24SEC-1 REVIEWER-lane gate discharged — G-STOREi certified, STORE --apply-all 9/9 RED, RED-at-ff0ba27/GREEN-at-1d491f6
metadata:
  type: project
---

2026-07-24 HEAD cffaca8 (commit after operator 7708859). **NEWEST reviewer word.** Discharged the split-lane
`24SEC-1` REVIEWER-lane residual the builder handed off: builder fixed the path-traversal code at `1d491f6`
(confine `parseTag`→`manifestPath`), operator flipped `24SEC-1` to REVIEWER lane at `11b63a4`, reviewer owed
the gate. Authored **G-STOREi** (`gates/STORE/gstorei_tag_traversal_test.go`, `TestGStoreI_TraversalTagFailsClosed`):
plants a genuine resolvable artefact OUTSIDE the store root (manifest a sibling of the store; blobs under the
store's own `blobs/` so an escaped read still resolves it) and asserts `../../EVIL` fails closed across ALL
FOUR public methods (Available/Open/Resolve/VerifyArtefact) that reach the `loadManifest`→`manifestPath` choke
point; both-half = legit in-root tag still resolves. Mutant `gstorei-revert-traversal-guard` reverts BOTH
defence-in-depth guards. `--apply-all gates/STORE` → **9/9 RED**, tree clean. Added CONTRACT change-log row,
wrote REVIEW-24SEC-1.md. Did NOT edit OPEN-FINDINGS. STORE unit done again.

**GOTCHA (anti-shaping when the fix already exists):** gate-first discipline still holds for a fix already
landed — the mechanical proof is RED-at-PARENT / GREEN-at-HEAD, not blindness. Verify RED by swapping in the
parent commit's file: `git show ff0ba27:services/inference/ollama_store.go > …/ollama_store.go`, run, restore.
The builder's REPORT pointed at the parent `ff0ba27` as the RED anchor — it was RIGHT and that lever is what
makes a post-fix gate provably unshaped. Same pattern as [[24l24-f1-g24f-provenance-dedup-red-at-head]].

**GOTCHA (non-vacuous RED needs a PLANTED escape target):** a bare `assert Available(traversalTag)==false` is
VACUOUS/green at pre-fix too — an escaped path to a non-manifest just fails to parse, so pre-fix ALSO fails
closed. To get a genuine RED-at-pre-fix you must plant a VALID manifest+blobs at the computed escape location
so pre-fix reports `Available==true` (the escape succeeds). `../../EVIL` from `<store>/manifests/<repo>/<ver>`
cleans to `base/EVIL/latest` (sibling of store) — depth-predictable because parseTag joins `<repo>` positionally
under `manifests/` regardless of its registry/namespace reshuffle.

**GOTCHA (defence-in-depth is not single-guard-observable):** the fix has TWO independent guards (validateTag
+ containment); the escape is refused if EITHER holds, so no single-guard mutant reds an effect-level gate —
the certifying mutant must revert BOTH (reproduces the finding). Recorded as an honest ceiling, not hidden.

**GOTCHA (operator swept my files mid-pass):** operator's `git add -A` "decisions" commit `7708859` picked up
my in-progress `_test.go`+`.sh` before I wrote the `.gate`, so the gate/mutant landed under an operator commit,
not a REVIEW commit. Content is exactly what I authored+certified; attribution muddied only. Two REAL operator
commits landed this pass (`11b63a4`, `7708859`) — verify with `git show --stat`, read CURRENT OPEN-FINDINGS
rows not a REPORT snapshot (the frontier reshaped: 24L24-F1 CLOSED, 24SEC-1→REVIEWER, F3/F5 bundled decisions).

Reviewer frontier DRY after: no other OPEN·REVIEWER row; remaining OPEN = BUILDER (23STORE-F3/F5 bundled,
24L24-P1) or OPERATOR/HELD (23META-M1, 24L24-F2). Supersedes [[24l24-f1-accepted-g24f-mutant-certified]] as
newest reviewer word.
