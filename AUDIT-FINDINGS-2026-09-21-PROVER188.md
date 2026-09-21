# PROVER PASS 188 — 2026-09-21

Range audited: `0efafe275` (prover pass 187, the last prover pass) → `b52df39ea` (HEAD at start of this
pass). Working tree also carried an uncommitted reviewer round (`REVIEW-r187`) closing `24CONF-P1` and
`24GROUND-P39`'s ledger rows and filing `D-16`; read for context, not re-litigated here (routing/ledger
question, not a falsifiable property).

## What was accepted in range

- `577abcd05`/`9e1f55954` REVIEW-r181/r180: ACCEPTANCE, `gates/grounding-support` SUP-3 (`24GROUND-P38`).
- `892f7445d` BUILDER 24GROUND-P38: and-clause fact boundary.
- `8312b0b80` AUDIT-CONFORM-2026-09-21B (7th conformance pass).
- `2c5251576` L5.7 P11: font bundling.
- `14f0089cc` L5.7 P12: Ask/Report/Compute spec.
- `e14d7e703` REVIEW-r183: ACCEPTANCE, SUP-4 (`24GROUND-P40`).
- `26eeeccc1`/`96619dac1` L5.7 Step 2 (SwiftUI shell) + `/v1/report` UNKNOWN-line fix.
- `9ff425a31` REVIEW-r184: gate SUP-5 (`24GROUND-P39`).
- `a50ff526a` REVIEW-r185: no unit work (SUP-5 stalled, routed to builder).
- `b58bdc30a` BUILDER 24GROUND-P39 (SUP-5): finish the candidate.
- `39403dac3` REVIEW-r186: ACCEPTANCE, SUP-5.
- `15dabc506` EXPORT IS A REQUIREMENT (docs/00 §4/§6, docs/02 deliverables — operator word, constitution edit).
- `6317b3839` AUDIT-CONFORM-2026-09-21C (8th conformance pass; filed `24CONF-P18`, ledger-drift mechanism).
- `b52df39ea` BUILDER 24CONF-P17: `admittedBySBLCarveOut` phrase-absence fix + new
  `admittedByBlockRelocationCarveOut`.

Chosen focus: `b52df39ea`, the freshest shipped unit, landed to fix a prover-filed soundness gap
(`24CONF-P17`) in the SAME file this pass had most reason to distrust — a probe whose entire job is
soundness-proving for the accepted `gates/grounding-support` acceptances. §1's instruction to probe where a
`docs/00`-adjacent invariant meets "operator-supplied/already-accepted, therefore trusted" applies directly:
this file is the backstop for the backstop.

## Falsification method

1. Reproduced `24CONF-P17`'s own two adversarial pairs (full-sentence-verbatim span, wrong-number
   fabrication) directly against the fixed `admittedBySBLCarveOut` — both now correctly return `false`
   (the fix holds; MEASURED, disposable probe, deleted). `ChunkBacksClaim` on the fabrication is `false`
   (numericGuard independently catches it) — confirms the finding's own "dormant, not live" characterisation
   still holds post-fix.
2. Read `admittedByBlockRelocationCarveOut`, the SECOND function this same commit added, against the
   production call site it claims to explain (`support.go:2380`,
   `if !orderOK && !admitsBlockRelocation(chunkToks, claimToks) { return false }`). Noticed: production only
   ever consults `admitsBlockRelocation` when `orderOK` is already `false` — the new carve-out function calls
   `admitsBlockRelocation` unconditionally, never recomputing or checking `orderOK` for the winning sentence.
   This is exactly the shape `24CONF-P17`'s own finding named for the SBL function ("the co-occurrence
   version… never asked the one question [production] always asks").
3. Built a disposable in-package probe (`zz_prover188_causation_test.go`, run, then deleted — `git status
   --short` confirms no trace) that reruns the shipped corpus's full contiguous-projection sweep (the same
   method `TestP17Cost...` itself uses), and for every REFUSED→ADMITTED pair the carve-out claims to
   explain, independently recomputes `orderOK` on the winning sentence (the same computation
   `sentenceBacksClaim` condition (3) performs) to determine whether production would ever actually have
   reached `admitsBlockRelocation` for that pair.
4. For every pair where `orderOK` was already `true` (relocation never consulted — a coincidental match,
   not a causal explanation), separately checked whether `admittedBySBLCarveOut` ALSO independently explains
   it, to determine whether the unsoundness is currently masked or currently live.

## Result — MEASURED

- 44 REFUSED→ADMITTED pairs on the shipped corpus (paragraph granularity) that
  `admittedByBlockRelocationCarveOut` claims to explain.
- 37 of those 44 (84%) had `orderOK` already `true` on the winning sentence — production's condition (3)
  never consulted `admitsBlockRelocation` for them. The carve-out's "true" verdict on these is a coincidental
  pattern match, not a causal account of the admission.
- Of those 37, **0** lack an independent `admittedBySBLCarveOut` explanation. Every one is a truncated
  projection of `coolant-spec.txt:3` ("…nominal pressure… under standard load…", the same sentence
  `24CONF-P17` itself centred on), whose scope-adjunct-drop shape happens to ALSO satisfy
  `admitsBlockRelocation`'s block-excision pattern (the excised trailing material and the retained
  "pressure…bar" prefix both read as literal contiguous chunk runs, structurally similar to the genitive
  case `admitsBlockRelocation` was built for). So the probe's `explained := SBL || BLOCK-RELOC` currently
  never depends on the unsound disjunct — filing this as MED, not HIGH, on that basis.

## Why the gate/mutants/the fix commit's own re-run missed it

`TestP17Cost...`'s own `UNEXPLAINED: 0` re-run (quoted in the fix commit's message) only distinguishes
explained-by-either-carve-out from explained-by-neither. It has no way to see that one disjunct is itself
unsound when the other disjunct's coverage happens to be total on today's fixture — the exact structural
blind spot `24CONF-P17`'s own finding named for `admittedBySBLCarveOut` before it was fixed, now sitting one
level up in its sibling, added in the SAME commit that fixed the first instance. Neither lane re-derived
`admittedByBlockRelocationCarveOut` against `sentenceBacksClaim`'s actual short-circuit condition by
execution — it was compared by stated intent ("no partial-information gap to re-derive," the function's own
comment) rather than by a case where calling the real function is still insufficient because the CALL SITE
condition was never checked.

## Reachability / blast radius

Latent, not live, as measured: this shipped corpus's one SBL-eligible sentence happens to double-cover every
coincidental block-relocation match. The corpus has exactly one sentence carrying a `valueFlagWords` word
(`nominal`) with a trailing `baselineConditionMarkers`-headed adjunct, so this is a single-fixture
coincidence, not a proven structural relationship between the two carve-outs' domains — a second SBL-eligible
sentence, or any future admission mechanism whose token shape independently satisfies
`admitsBlockRelocation`'s pattern without an SBL explanation, would surface it as a silent false "explained."

## Fix shape (property, not code)

`admittedByBlockRelocationCarveOut` should recompute `orderOK` for the winning sentence — the same bigram
check `sentenceBacksClaim` condition (3) performs — and only credit `admitsBlockRelocation` with explaining
an admission when `orderOK` was false for that sentence. This mirrors the causation fix `24CONF-P17` already
applied to `admittedBySBLCarveOut`'s own per-occurrence loop (checking the SPECIFIC phrase was actually
absent, not merely that a pattern co-occurred).

## §3 TRIPWIRES — all four executable ones re-proven by execution this pass

- `sandbox-denies-network` (LIVE, `TestG12a_NetworkDeniedByEnforcement`, `-tags "gate livegate"`) — PASS.
- `provenance-never-launders` (LIVE, `TestG13e_MlxLabelledSwapStillRefused`) — PASS.
- `record-append-only` (`TestG22a_RecordIsAppendOnly`) — PASS.
- `no-unauthenticated-file-read` (`TestGStoreI_TraversalTagFailsClosed`) — PASS.
- `seal-fails-closed` — UNREACHABLE-THIS-PASS (non-interactive sandboxed session; standing, not newly
  blocked; last genuinely proven per prior passes' own notes).

`just tripwire` fresh GREEN (deterministic subset). `sh scripts/citations.sh --check` → `violations=0`
(cited=360 resolving=355; +1 row this pass, matches the finding filed). `sh scripts/lineage.sh --check` →
`violations=0`, files=386. `TestG09` (`gates/D0`) → `ok`.

## §4b

Re-read `docs/00` before judging. `15dabc506`'s export-is-a-requirement constitution edit is a direct
operator-word addition to the deliverables (§4/§6), already independently verified operator-pen by the 8th
conformance pass — not re-litigated here. This pass's own finding (`24CONF-P19`) reaches `docs/00-PRODUCT.md
§3`'s non-laundering/fabrication-refusal invariant via the same chain `24CONF-P17` itself used: a probe whose
job is proving the grounding veto's accepted exceptions are sound, not merely convenient — no drift
candidate, the unit under scrutiny is a direct response to that same line.

## PROBE CLASSES this pass

(1) Direct reproduction of a prior finding's own adversarial pairs against the shipped fix, to confirm the
fix holds before looking for anything new. (2) Direct comparison between a non-gate probe's carve-out
function and the EXACT short-circuit condition at its production call site (not just the function it calls),
looking for a causation-vs-co-occurrence gap — the same probe class pass 187 used, applied one level up, on
the sibling function the SAME commit introduced. (3) Full corpus-wide census (44 pairs, then narrowed to the
37 coincidental ones, then narrowed again to check independent coverage) rather than a single hand-picked
example, so "currently masked" is a measured count, not an assumption. (4) Full §3 tripwire re-execution.
(5) §4b re-check.

**NOT RUN, gap visible:** no attempt to construct a SECOND SBL-eligible sentence (real or corpus-added) to
force the 37-pair overlap open and observe a live "unexplained: 0" false pass — the corpus-content dependency
is named as a structural risk, not demonstrated as a live failure, consistent with grading this MED not HIGH.
`gates/L5.7` (SwiftUI/frontend, Step 2 shell landed this range) untouched by this Go-side pass — standing gap,
named in pass 187 too, not yet picked up.

Detail routed: `OPEN-FINDINGS.md` row `24CONF-P19`.
