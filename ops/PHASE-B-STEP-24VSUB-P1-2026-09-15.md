# 24VSUB-P1 — root-caused, fixed, corrected once, verified

Per DIRECTIVE 2026-09-15 (blocking B2 ratification per `ops/DEPLOY-WINDOW-RECORD-2026-09-10.md`'s
`*** B2 NOT RATIFIED — BLOCKED ON A PRE-EXISTING RED ***` entry). Full detail lives in
`OPEN-FINDINGS.md`'s `24VSUB-P1` row (citations.sh requires it there to resolve); this is the session
work-record summary.

## Determination: predates Phase B, the gate was dark

`gates/verbs-substance`'s `GVSUBb_grounded_survives` (a fixture claim self-citing a corpus-known chunk,
which MUST ground and survive) failed at HEAD with all 10 prepared gate diffs reverted. Two independent
checks, both before writing any fix:

1. `git diff` from this session's true starting HEAD (`75cb185b4`) to immediately before the fix, scoped
   to `cmd/scd/attribute.go` and `api/grounding/`: **empty**. No Phase B commit (B1/B2/B3/B6) touched
   either file.
2. `git stash` re-run of the pinned test at `75cb185b4`, before any Phase B commit existed: fails
   identically.

**Not a Phase B regression.** Predates it; `just gates` is slow and skipped by default, so the gate was
simply dark when the underlying defect shipped (during Phase A's own A2 work).

## Root cause, reproduced directly

Built a fixture-tagged binary, hit it with the gate's own literal fixed question ("gate substance probe")
vs a topically-related one — same binary, same code, divergent grounding result. Trace logs
(`question-entity-guard-trace`) pinned it: `attributeByArgmax`'s content-fallback path (A2 constraint (b))
is a Tier-1 filter that eliminates the ENTIRE candidate pool when the question shares no literal
vocabulary with any admitted chunk — discarding the model's already-valid self-citation
(`attribute.go:94`, `24GROUND-P34`) before the real verifier ever gets a chance to check it. Same failure
class as `A2-fix-2`'s already-measured-and-rejected "zero-candidate guard collapse," on a different
mechanism.

## Two attempts — the first caught by an existing test, recorded not hidden

**First fix (`637f2cec2`)**: fall through to the whole unfiltered pool on collapse. Broke a pre-existing
pinned test (`TestAttributeByArgmax_QuestionEntityGuard_UnrelatedContentIsRefused`) the moment the full
`cmd/scd` suite was run — the blanket restore can't distinguish "one candidate, genuinely irrelevant"
from "several candidates, one correct, wrongly collapsed."

**Corrected fix (`ab2dd6067`)**: narrower. `attribute()` threads the model's own first-pass self-citation
into `attributeByArgmax`; when content-fallback would exclude only that specific, already-named chunk, it
alone gets added back — still required to independently clear the real Tier-3 threshold. A claim with no
self-citation gets no rescue, so the pinned refusal test is structurally unreachable by this branch.

## Verified three ways

1. Full `cmd/scd` test suite green, including the previously-broken pinned refusal test.
2. Fixture-tagged binary rebuilt with the fix: "gate substance probe" now grounds `fixture-known-1`
   correctly (`class=measured`, cited) — same binary/question that reproduced the defect.
3. `gates/verbs-substance`'s own `TestVerbsSubstance`, run against a scratch copy of its test file
   (outside `gates/`, dual-hand protocol — `git status --short gates/` empty throughout) with the
   already-prepared, already-reviewer-verified B2 citation-object diff applied: **all 5 subtests PASS.**

## Current, honest state of `gates/` itself

Ran `TestVerbsSubstance` against the real, committed `gates/` tree (diffs still unapplied, as required —
"Prepared diffs for gates/ remain reviewer-applied"): `GVSUBb_grounded_survives` still fails there, along
with `GVSUBa`/`GVSUBe` — **expected and correct**: the real gate's own `wireClaim.Citations` is still
`[]string`, so now that grounding correctly produces a real citation OBJECT, the gate's own JSON decode
chokes on it (the same shape as `goldrun`'s bug from the B4 measurement). This is exactly what diff #08
(`ops/phase-b2-prepared-diffs/08-verbs-substance-citation-object.diff`) fixes, and scratch-copy step 3
above already confirms it does. Spot-checked `gates/guard-output`/`gates/compute` post-fix: identical,
already-tracked B1 REDs, nothing new.

## Next

Grounding regression fixed and verified. B2's own citation-object wire code is otherwise unadjudicated
pending this fix landing — per the window record, that adjudication is the reviewer's next step, along
with applying the 10 prepared diffs (2 from `ops/phase-b1-prepared-diffs/`, 8 from
`ops/phase-b2-prepared-diffs/`) and running the full gate sweep. `gates/` untouched by this session
throughout.
