# AUDIT-CONFORM-2026-10-14B — nineteenth conformance pass

**Range:** `9b0777936..3aad4c21a` (26 commits, since the eighteenth pass `AUDIT-CONFORM-2026-10-14.md`,
whose own landing commit was `d763b2a24` — inside this range, since it was uncommitted at that pass's own
orientation). **Method:** docs first (`docs/00-PRODUCT.md` read in full, `docs/03-METHOD.md`,
`docs/04-ANTIPATTERNS.md`, `CLAUDE.md`), work second, per `PROMPT-AUDIT.md` §1. No `gates/`, no rulings, no
fixes written here.

## Pre-registered checklist (written before reading the range)

1. **Invariant drift** — any accepted change that narrows a `docs/00` §3 property, however green its gate.
2. **The adjudicator** — every `delegated` ruling since the last pass: inside the delegation? should it have
   been parked? does its stated ground actually appear in the docs it cites?
3. **Label honesty** — anything delegated presented as operator-reviewed; commit-prefix vs. actual authorship.
4. **Gate laundering** — a gate reshaped to admit the code it was written to refuse; `gates/**` touched by a
   role other than reviewer.
5. **Parked-item rot** — `AWAITING-OPERATOR`/`DECISIONS-PENDING` items silently worked around instead of
   waited on.

## Verdicts

**1. Invariant drift — CLEAN, one change read in full for exactly the risk this check exists to catch.**
`git log --name-only 9b0777936..HEAD` touches zero `docs/0[0-4]` or `docs/07-APP-API.md` paths — the staged
`24SERVE` row (`ops/conductor/prepared-diffs/SERVE-docs00-owned-model-server.md`) is confirmed on disk as a
prepared diff, not applied: `docs/00-PRODUCT.md`'s own change log, read to its last row, still ends at the
2026-10-11 L3.8/X10 entry. The one change in this range that touches a trust-path invariant by design —
`24PERF-P1` (`51e3244de`, stage-1 attribution verdicts seeded into stage-2's citation-veto memo) — was
independently re-derived, not taken on the builder's word: read `services/agent/backing.go`'s `splitInputs`
(seeds `backing.memo` from `AttributionVerdict.Backed`/`.UsedFallback`/`.Reason`, keyed on premise+claim
TEXT, never chunk id alone) and `attribute.go`'s `scoreCandidates`, confirmed the two score paths
(`ChunkEntailmentScoreWithFallbackDocScopedReason` thresholded at `CalibratedThreshold`, vs. the boolean
`ChunkBacksClaimWithFallbackDocScoped` `backs()`'s own cache-miss path calls) are asserted equivalent by a
*comment* (`support.go:376-379`), not a shared call — a genuine, correctly-scoped latent gap, which the
prover (pass 219, §2 below) already found and the builder's own `gates/perf-entail-sharing` CONTRACT
correctly bars from being closed vacuously: `G-PERF-instrumented` exists specifically so a fix that deletes
`backs()` entirely (trusting stage 1 blindly) cannot pass unnoticed, and `G-PERF-verdict` exists so a fix
that changes WHAT gets decided, not just how often it is asked, cannot pass either. Independently re-ran
all three: `CGO_ENABLED=1 go test -tags gate ./gates/perf-entail-sharing/...` → `ok`. `gates/L3.7`'s T10
query fusion (`24THREAD-P2`) was checked against the one invariant it could plausibly breach — `docs/00`
2026-09-22's "a follow-up is grounded in the corpus, never in the prior answer" — by reading
`threadFusedRetrievalQuery` (`verbs.go:520-526`) and `threadChunks` (`verbs.go:540-567`) directly: fusion
joins only `priorQuestionsOldestFirst` (the operator's own prior QUESTION text, trusted per the
2026-07-27 ruling) to the current question; `threadChunks` re-fetches cited chunks BY ID from the live
store, never from cached prior-turn text. No prior ANSWER prose enters either path. `sh scripts/citations.sh
--check` → `violations=0`; `sh scripts/lineage.sh --check` → `violations=0`; `TestG09` → `ok`, all
independently re-run at HEAD (`3aad4c21a`), not taken from any commit message.

**2. The adjudicator — CLEAN, no material this pass.** `git log 9b0777936..HEAD -- ops/conductor/
DECISIONS-LOG.md ops/conductor/DECISIONS-PENDING.md ops/conductor/AWAITING-OPERATOR.md` is empty — no D-item
was ruled, filed, or parked in this range. `DECISIONS-PENDING.md`'s `## OPEN` section reads "(no items
open)". Nothing to independence-check this pass; said so rather than silently passing over the check.

**3. Label honesty — CLEAN.** All four `OPERATOR:`-prefixed commits in range (`13d267e31`, `e139866e3`,
`4dcf9c0fe`, `eefa49b32`) carry both `Co-Authored-By: Claude Fable 5.1` and a `Claude-Session:` trailer —
no repeat of the one bare exception the eighteenth pass traced and cleared (`0e4b3dee0`, outside this
range). `4dcf9c0fe`'s subject reads "OPERATOR: file 24SERVE-P1/P2 … pin, evidence, staged docs/00 row" and
its body is honest about what is staged vs. applied — independently confirmed above (check 1) that the
`docs/00` row is in fact still only staged. `d763b2a24`'s claim that `AUDIT-CONFORM-2026-10-14.md` "was
found sitting complete and uncommitted at session start" and "landed verbatim... not authored or altered
here" is read against its own diff: the commit adds exactly that one file plus deletes an already-deleted
`.wip-parked/` draft and forwards the auto-generated digest log — no edit to the audit file's own content
is hidden inside a routine-sounding commit. Reviewer rounds authored under concurrent "arc slot 2"/"(slot
2)" labels (`e852fe2bd` through `3aad4c21a`) are consistently self-described as a second concurrent reviewer
session, never presented as a single continuous author — consistent with `ops/conductor/DIGEST-20261013.md`'s
own per-slot rows.

**4. Gate laundering — CLEAN.** Walked the full 26-commit range's `--name-only` output: every path under
`gates/` is touched exclusively by a `REVIEWER`-prefixed commit (`gates/model-server-isolation`,
`gates/grounding-frame-clause-boundary`, `gates/worthalook-resolve`, `gates/L3.7`, `gates/perf-entail-sharing`,
`gates/ingest-nested-corpus`, `gates/posture`, `gates/roster`) — zero builder, prover, adjudicator or
operator commit touches `gates/**`; the two BUILDER commits that touch `gates/L3.7`-adjacent behaviour
(`cac52377a`, `ce1f91862`) touch only `cmd/scd/verbs.go`/`verbs_gate.go`, never a `gates/` path.
**Independently re-ran, not taken from any report:** `gates/perf-entail-sharing` (`ok`), `gates/posture`
(`ok`), `gates/roster` (`ok`), `gates/ingest-nested-corpus` (`ok`), `gates/worthalook-resolve` (`ok`),
`gates/L3.7` full suite (`ok`, 33.6s — not the accepted mutants, the suite itself), `gates/
model-server-isolation` (`FAIL` on both `G-MSI-endpoint` and `G-MSI-plist`, matching r302's "RED by
construction against the real daemon" — the owned-instance LaunchAgent does not exist yet, builder-owed).
`gates/grounding-frame-clause-boundary`'s new `TestGroundingFrameClauseBoundaryRestSubclause`
**unexpectedly PASSED** against the live working tree; traced, not left as a discrepancy: `api/grounding/
support.go` carries an UNCOMMITTED, in-progress diff (`git diff`, `frameRestSubclauses` + the per-sub-clause
loop in `frameOperatorsScoped`) that is exactly the fix this test exists to require — confirmed by reading
the diff's old/new halves that at `HEAD` (`42966b0d7`, the gate-authoring commit) no such splitting exists,
so the test is RED at the committed state exactly as r301 claims; the PASS I observed is live, uncommitted
builder work-in-progress picked up by `go test` running against the dirty working tree, not a false claim
in any landed commit. (This also explains both of today's two uncommitted files per `git status`:
`api/grounding/support.go` — the in-flight `24GROUND-P53` fix — and `ops/conductor/DIGEST-20261013.md`'s
auto-appended `10:03 | builder | [dirty:1]` row, which names the identical single dirty file. Noted for
completeness; out of this audit's scope since it is not yet accepted work.) No gate claimed green was found
red, and no gate disclosed red was found quietly green: `gates/grounding-absence-cap` re-run independently
— `a`/`b`/`c` FAIL, `d` PASS, byte-identical to the standing `D-39`/`D-40`-blocked record.

**5. Parked-item rot — CLEAN, with one standing item this pass surfaced rather than caused.**
`DECISIONS-PENDING.md` OPEN is empty; `AWAITING-OPERATOR.md`'s only live item (`D-2`, the physical glass
drill) is untouched in range. Separately, not a parked-item in the `D-`/`AWAITING-OPERATOR` sense but the
same underlying failure mode (a reproducible problem sitting un-routed): `24META-P3`→`24META-P4`
(`TestG13e_MlxLabelledSwapStillRefused`, the provenance-never-launders LIVE tripwire) is now its SEVENTH
consecutive genuinely-failing prover pass (213–219), and both rows are correctly filed as `OPEN`,
`QUESTION`, in `OPEN-FINDINGS.md` rather than silently worked around — the prover's own pass 219 report
explicitly argues why seven consecutive CONFIRMED failures differs from the `24META-P2` precedent (ten
passes of a prover *declining to run* a reachable, passing gate) and recommends this become its own
reviewer-lane repair ticket rather than an eighth restatement. This is disclosed, not laundered, but it is
the kind of drift this audit's own charter (§2: "parked-item rot") exists to price: a safety tripwire has
been red for seven rounds with no routed decision on whether that is expected or a defect. **Flagging as
this pass's one finding**, below.

## New finding this pass

**`24META-OBS-1` (LOW, process/ledger — not a product defect).** `24META-P3`/`24META-P4` are QUESTION rows
correctly filed in `OPEN-FINDINGS.md`, but neither has ever been routed through `ops/conductor/
DECISIONS-PENDING.md` — the mechanism the ADDENDUM names for exactly this shape ("an operator question that
blocks real progress… append it to DECISIONS-PENDING.md… do NOT rule on it yourself"). Seven consecutive
passes of a genuinely-failing safety tripwire is real progress being blocked (on a *decision*, not on
tooling), and the prover's own pass 219 text says as much ("has no precedent… no longer a measurement
footnote"). Routing it as a `D-item` would get it in front of the adjudicator — who rules it against the
frozen docs or parks it, per the ADDENDUM's own design — rather than leaving it to accumulate as a
same-shaped row restated once more at the next pass. This is not label dishonesty (both rows say plainly
what they are) and not a defect in the tripwire's own product property; it is the ADDENDUM's own decision
channel not being used for a question that has now outgrown "note it and move on." Recommend: the next
reviewer or adjudicator session files `24META-P3`'s substance as a `D-item` rather than waiting for an
`24META-P5`.

## Independently re-run this pass (not taken from any report)

- `sh scripts/citations.sh --check` → `violations=0`
- `sh scripts/lineage.sh --check` → `violations=0`
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`
- `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/perf-entail-sharing/...` → `ok`
- `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/posture/...` → `ok`
- `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/roster/...` → `ok`
- `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/ingest-nested-corpus/...` → `ok`
- `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/worthalook-resolve/...` → `ok`
- `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.7/...` → `ok` (33.6s)
- `CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/model-server-isolation/...` → `FAIL` both
  (`G-MSI-endpoint`, `G-MSI-plist`), matching r302's RED-by-construction claim
- `CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGroundingFrameClauseBoundary ./gates/
  grounding-frame-clause-boundary/...` → PASS against the dirty working tree; traced to an uncommitted
  in-progress fix in `api/grounding/support.go`, confirmed RED at the committed HEAD by reading the diff
- `CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGABSCAP ./gates/grounding-absence-cap/...` →
  `a`/`b`/`c` FAIL, `d` PASS — unchanged from the standing `D-39`/`D-40`-blocked record
- `CGO_ENABLED=1 go test -tags gate -run TestG_L23a_SoftwareKeyRefused ./gates/L2.3/...`,
  `-run TestG22a_RecordIsAppendOnly ./gates/L2.2/...`,
  `-run TestGStoreI_TraversalTagFailsClosed ./gates/STORE/...` → all `ok`
- `cmd/scd/posture.go` and `cmd/scd/main.go:1203-1227` read directly: `/v1/posture` is wrapped in
  `s.product` (token-gated via `tokenOK`, constant-time compare), confirming the 2026-10-11 `docs/00` ruling
  that custody/network/mission-id must not sit on the tokenless `/v1/status` route
- `git log --name-only 9b0777936..HEAD` grepped for `gates/` role-prefix attribution and `docs/0[0-4]` /
  `docs/07-APP-API.md` touches, full 26-commit range
- `git log 9b0777936..HEAD -- ops/conductor/DECISIONS-LOG.md ops/conductor/DECISIONS-PENDING.md
  ops/conductor/AWAITING-OPERATOR.md` → empty (no adjudicator material this range)
- `git show -s --format='%B'` on all four `OPERATOR:`-prefixed commits in range → all four carry the
  Fable-5.1 co-author and session trailers
