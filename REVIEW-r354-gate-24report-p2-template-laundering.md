# REVIEW r354 — gate `24REPORT-P2`: the template-input laundering guard (arc 4)

## Phase

§2 case **C/"keep the builder fed"**: no unit was gated-red-and-unbuilt (`24GROUND-P66` and
`gates/report-scoped-wire` were both already BUILT and ACCEPTED as of `b1c25ba4b`/r353 — zero
acceptance debt) and no unit was mid-build. Per the "KEEP THE BUILDER FED" addendum, authored the next
gate rather than reporting "nothing to do."

## Which finding, and why

`OPEN-FINDINGS` severity rule: HIGH before MED before LOW among ACTIONABLE work; FEATURE rows rank below
any HIGH finding. Checked the standing HIGH candidates first and found each either not actionable this
round or already fully handled:

- `24GROUND-P53` (HIGH, the umbrella over-refusal finding) — no mechanically-specified next step; its own
  row and `ops/24GROUND-P41-LIVE-evidence/P48-record-after-GFCB.md` record the remaining record-set
  refusals as "no syntactic discriminator found yet," a research question, not a gate waiting to be
  written (the same reasoning r353 used to pass over it).
- `24CODE-P67` (HIGH) — the `services/inference` identity half is CLOSED (r349). The row's own remaining
  residual (`GET /v1/code` diagnosability — the status endpoint swallows the bind-refusal text) is real
  but is visibility/UX polish on an already-fixed defect, not a live correctness gap, and its own
  sequencing note names three prerequisite findings from the surface/code tree's queue, one of which
  (`24CODE-P63`) is still OPEN — read the ordering note as still in force rather than overriding it on my
  own judgment.
- `24SERVE-P4` (MED, not HIGH; circumstantial, needs a LIVE Ollama probe this reviewer-only round had no
  clear path to run safely against the shared appliance model server) — lower severity than the FEATURE
  work below once both HIGH candidates were ruled not actionable, so it did not preempt.

With no actionable HIGH residual, the next item is the operator-ratified `24REPORT-P1/P2/P3` work
(`ops/conductor/ADDENDUM.md` "REPORT FROM NAMED DOCUMENTS, SHAPED BY A TEMPLATE"), pinned order
P1 → P2 → P3. `24REPORT-P1` is now **fully** built and accepted — both the retrieval-layer sub-scope
(`gates/report-scoped-retrieval`, r345) and the wire integration (`gates/report-scoped-wire`, r350/r352)
are green with accepted mutant passes. `docs/07-APP-API.md` §3 rev 5 (applied 2026-10-15, 12:17 — "Sort
the REPORT prepared-diffs for me please") already freezes `24REPORT-P2`'s wire shape, so the addendum's
own precondition for gating it ("the builder wires P2/P3's wire fields only once docs/07 rev 5 is
applied") is satisfied. Gated `24REPORT-P2` — the template input, which the design doc's own session-hand
estimate names as "the laundering gate," i.e. the part worth gating first and on its own.

## Read first, not guessed at

`docs/07-APP-API.md` §3/§8 (rev 5's own change-log entry), `ops/24REPORT-design/DESIGN.md` (the whole
file, especially the operator's own 11:51 quote: *"You are correct about the way I want an
example/template doc to be treated. Make it so."*), `cmd/scd/verbs.go:807-845` (`handleReport`, confirmed
no `template` field is decoded today — unknown JSON keys are silently dropped), `verbs.go:236-250`
(`wireReport`, confirmed no `Template` field), `verbs.go:1075-1198` (`streamReport`, confirmed no template
parameter), `verbs.go:1367-1372` (`run`, confirmed `contextText` is concatenated BEFORE the final
`"\nQuestion: "` seam — the exact reason `gateAskedAbout`'s existing blind spot is not safe to reuse for
this unit's own detector), and `gates/report-scoped-wire/{CONTRACT.md,g_rsw_report_scoped_wire_test.go}`
(the proven black-box-over-real-wire idiom this unit's harness copies).

## Scope decided: P2 alone, not P2+P3 together

The design doc frames P2's laundering rule ("nothing else from [the template] reaches the generator's
context") as something P3's per-section composition will eventually consume. Read, and decided, that the
INVARIANT is testable and worth freezing now, independent of whether section-by-section retrieval exists
yet: a P2 that cannot leak before P3 exists is strictly safer to extend than one gated only once P3 also
lands. `24REPORT-P3` stays untouched — named as CONTRACT §5 residual 2, not implied or required by
anything built here.

## What was added

- `gates/report-template/CONTRACT.md` — CONTRACT-first, §0 orientation confirmed by reading (no template
  field/parameter/wire field exists anywhere in the three touch points), §1 scoping this unit to the
  laundering guarantee + provenance stamp only, §2 the three properties (RTL-1/2/3) and frozen additive
  wire shapes, §3 harness + the new fixture detector's design, §5 named residuals (retrieval-path
  laundering is NOT covered — the scripted fixture model has no real retrieval to smuggle a template
  into; that becomes gateable only once `24REPORT-P3` exists), §6 the four mutants owed at acceptance.
- `gates/report-template/g_rtl_report_template_test.go` — black-box HTTP over a real daemon (clean clone,
  `just run SCD_BUILD_TAGS=gate`), the `gates/report-scoped-wire` idiom copied verbatim (self-contained,
  no shared harness package, matching that unit's own stated convention). Three tests: `RTL-1`
  (laundering immunity), `RTL-2` (provenance correctness), `RTL-3` (provenance absence).
- `cmd/scd/verbs_gate.go` (gate-tag-only fixture scaffolding): `gateTemplateTextLeaked(msgs, marker)` — a
  NEW detector, deliberately NOT reusing `gateAskedAbout`'s narrower "only after the Question seam" scope,
  because `contextText` sits BEFORE that seam in `run`'s task-string assembly (`verbs.go:1372`) and a
  template spliced into `contextText` is a real, plausible implementation mistake `gateAskedAbout` could
  not have caught. Two new constants (`templateJackMarker`, `templateJackLeakClaimText`) and one new
  unconditional-on-the-marker branch appended after the scripted model's base claim literal.

## Measured, not assumed, at authoring

Ran `CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/report-template/...` against this unit's own
commit (`4f1bbf0eb`, before the correction below):

```
--- PASS: TestGRTL_TemplateNeverLaundersIntoDraft (6.85s)
--- FAIL: TestGRTL_ProvenanceStamped (7.29s)
    ... a report requested with a `template` field carries no `template` provenance ...
--- PASS: TestGRTL_AbsentTemplateNoProvenance (6.84s)
```

My own first-draft CONTRACT and test-file header had claimed "RTL-2/RTL-3 are RED by construction." The
actual run showed `RTL-3` passing — a control (absent stays absent, trivially true before any fix), not a
red. Corrected both files to say so honestly (`9f5631d3f`) rather than leaving the prose wrong because the
unit was already green on the property it mis-described. `RTL-1` was always correctly understood as a
control (template wholly unread today, so it trivially cannot leak) — only `RTL-2` is genuinely RED by
construction. This is the exact discipline `docs/03`/this prompt names: *measure, don't assume, and say
when you were wrong before anyone else catches it.*

## Sibling regression

```
CGO_ENABLED=1 go test -tags gate -p 1 -parallel 1 -count=1 \
  ./gates/report-scoped-retrieval/... ./gates/report-scoped-wire/... ./gates/report-template/... \
  ./gates/ask-dispatch/... ./gates/verb-injection/... ./gates/L3.7/... ./gates/verbs-substance/...
```
All `ok` except `gates/report-template` itself, which fails exactly `RTL-2` (expected, correctly RED) and
nothing else. `git status --porcelain -- gates cmd services api core scripts superConductor` clean
throughout both runs — no self-mutation, no stray `temp-mutant`.

Integrity: `CGO_ENABLED=1 go build ./...` clean; `sh scripts/citations.sh --check` → `violations=0`;
`sh scripts/lineage.sh --check` → `violations=0`; `TestG09` → `ok`; `just tripwire` → deterministic
subset GREEN (foreground, to completion).

Commits: `4f1bbf0eb` (CONTRACT + gate + fixture), `9f5631d3f` (the RTL-3 correction above).

## My own error, named

Claimed RTL-3 was RED by construction before actually running the gate — caught only because I ran it
anyway instead of trusting my own prose, exactly the failure mode this role exists to prevent in the
builder and must not commit itself. Corrected in a separate, clearly-labelled commit rather than quietly
folding the fix into the original one.

## The builder's HOLES

None this round — no builder round preceded this one in arc 4 (the two most recently built units,
`24GROUND-P66` and `gates/report-scoped-wire`, were both already accepted before this round started).

## Anything the builder was right about

Not applicable — no builder report to assess this round.

## Disposition

`gates/report-template` (`G-RTL`) GATED, RED (`RTL-2`) by construction, builder work owed. `OPEN-FINDINGS`
row `24REPORT-P2` updated with this note; `24REPORT-P1` stays fully closed/accepted (unchanged by this
round), `24REPORT-P3` stays untouched. Diff line count on `OPEN-FINDINGS.md` unchanged (567 → 567,
appended within the existing row, no new line) per the file's own editing discipline.
