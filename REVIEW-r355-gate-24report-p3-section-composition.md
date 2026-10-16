# REVIEW r355 — gate `24REPORT-P3`: per-section composition (arc slot 2)

## Phase

Arc slot 2 rule ("keep the builder fed"): acceptance debt was checked first and there was none —
`24GROUND-P66` and `gates/report-scoped-wire` were already accepted before this arc (r353/r352), and
r354 (the first reviewer session of this arc) gated `24REPORT-P2` (`gates/report-template`, RTL-2 red)
immediately before this round. That left exactly ONE unit red-and-unbuilt waiting for the builder.
Since fewer than two RED units were waiting, authored the next one per the addendum's "KEEP THE BUILDER
FED" rule rather than stopping.

## Which finding, and why

Re-checked the standing HIGH candidates r354 had already ruled not-actionable this arc
(`24GROUND-P53`, `24CODE-P67`, `24SERVE-P4`) — nothing changed since (no new commits, no new
`DECISIONS-PENDING.md` entries actionable by this lane). With no actionable HIGH residual, the next
item in the operator-ratified REPORT pin (`ops/conductor/ADDENDUM.md`, order P1 → P2 → P3) is
`24REPORT-P3`, now unblocked: `24REPORT-P1` is fully accepted and `24REPORT-P2` is gated (builder work
owed but not a precondition — both P2 and P3 are CONTRACT-first against the same not-yet-built
mechanism, the same split `gates/report-scoped-retrieval`/`-wire` already used for P1). `docs/07` §3
rev 5 already freezes the `sections[]` wire shape this unit gates against.

## Read first, not guessed at

`ops/24REPORT-design/DESIGN.md` (§"24REPORT-P3"), `docs/07-APP-API.md` §3 rev 5 lines 133-151 (the
frozen `sections[]`/`template` shapes), `OPEN-FINDINGS.md`'s own `24REPORT-P3` row (its own recommended
gate shape — "a two-heading template over a two-doc corpus yields two sections each citing its own
document; a heading with no support yields exactly one `UNKNOWN`" — confirmed and driven, not
reinvented), `cmd/scd/verbs.go:1075-1198` (`streamReport`, confirmed ONE retrieval + ONE draft + ONE
`AssembleReport` call for the whole report today, no `Sections` field on `wireReport`),
`cmd/scd/verbs.go:1367-1437` (`run`, `draftOrRefuseEmptyDraft`, the A4 empty-draft mechanism),
`services/agent/report.go` (`AssembleReport`, the `Unknown` sentinel and its per-line cited-or-UNKNOWN
rule), `cmd/scd/verbs.go:1568-1700` (`toWireClaims`, confirmed `doc_id` is ALREADY resolved server-side
for every existing citation — not a new requirement, a universal one this unit's own defect-prone path
could still drop), `cmd/scd/verbs_gate.go` in full (the fixture corpus, the `gateAskedAbout`
keyword-trigger idiom, `threadFuseChunk`'s "harrow"-gated reachability — the exact mechanism this
unit's own two new fixture chunks reuse), `gates/report-template/CONTRACT.md` + its test file (the
proven black-box-over-real-wire harness this unit's own harness copies, and its own §1 residual naming
"the unit that does real per-section retrieval" as where template-laundering-under-real-retrieval
becomes gateable — read, named as this unit's own §5 residual 4, not solved here either),
`gates/report-scoped-wire/CONTRACT.md` (the `fixtureRetrieveScoped` seam this unit deliberately does
NOT widen, §1/§5 residual 2).

## What was decided, and why (CONTRACT ownership)

Two mechanisms are referenced by the design doc and docs/07 but frozen nowhere: how a template's text
becomes an ordered `(heading, description)` list, and what exact query a per-heading
retrieval/draft call uses. Per this role's own charter ("you own the contract, not just the
assertion"), both are decided and frozen here rather than left for the builder to improvise and the
gate to learn from afterward:

- **Outline extraction:** ATX markdown (`^#+\s+(.+)$` starts a heading; following non-heading lines up
  to the next heading or EOF, trimmed and joined, are the description). Chosen because
  `gates/report-template`'s own RTL-2 test already uses this exact shape (`"# Summary\n# Risks\n#
  Next steps\n"`) as its template-text example — continuity with existing precedent, not an arbitrary
  choice.
- **Per-section query:** `heading + " " + description + " " + request`, used as BOTH the retrieval
  query and the drafting turn's `question` argument — i.e. `retrieveKnown`/`run`/`attribute`/
  `AssembleReport` called once per heading with no new parameters, matching the design doc's own
  wording ("heading + its description + the request as the query") exactly.

Scoped this unit to the TEMPLATE-DRIVEN path only (RSC-1/2/3) plus an explicit REGRESSION property
(RSC-4: no template ⇒ no `sections`, `Lines` unchanged) rather than also gating "a default outline the
model proposes" when no template is given — that half of the design doc's own sentence names no
algorithm anywhere in `docs/`, and freezing one here would be authoring an unwritten mechanism, not
gating a frozen one (recorded as CONTRACT §5 residual 1, the same discipline `gates/report-scoped-wire`
used for self-knowledge-store scoping and `gates/report-template` used for retrieval-path laundering).

## What was added

- `gates/report-section/CONTRACT.md` — CONTRACT-first: §0 orientation (confirmed by reading, no
  `Sections` field/per-section loop exists anywhere today), §1 scope (template-driven path only,
  default-outline deferred, `documents`+`template` combination deferred), §2 the frozen wire shape +
  outline rule + query construction + four properties (RSC-1 heading-scoped no-cross-contamination +
  order, RSC-2 empty-section-single-UNKNOWN, RSC-3 doc_id-via-real-resolution-path, RSC-4 regression),
  §3 harness (black-box HTTP, `gates/report-template`'s idiom, the new gate-only fixture mechanics),
  §4 fixture shapes (the three-heading template literal, two new chunks), §5 four named residuals,
  §6 five predicted mutants owed at acceptance.
- `gates/report-section/g_rsc_report_section_test.go` — four tests
  (`TestGRSC_HeadingScopedNoCrossContamination`, `TestGRSC_EmptySectionIsSingleUnknownLine`,
  `TestGRSC_SectionCitationsCarryDocID`, `TestGRSC_NoTemplateNoSections`), self-contained, the
  `gates/report-template` boot/SSE harness copied verbatim.
- `cmd/scd/verbs_gate.go` (gate-tag-only fixture scaffolding, same convention r354's
  `gateTemplateTextLeaked` addition used): two new fixture chunks
  (`reportSectionAlphaChunk`/`fixture-doc-8`, `reportSectionBetaChunk`/`fixture-doc-9`), each reachable
  through `e.retrieve` only under its own trigger term — the existing `threadFuseChunk`/`"harrow"`
  pattern reused exactly, so NEITHER chunk nor `fixtureCorpus`'s own five rows were touched; two new
  `gateAskedAbout`-keyed claim branches in `scriptedModel.Turn`; one new early-return branch
  (`"reportsectionempty"`) that returns a genuinely empty claim set BEFORE the unconditional base claims
  are constructed, so a per-section draft can actually reach zero claims and exercise the existing A4
  refusal mechanism.

## Measured, not assumed, at authoring

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/report-section/...
```
```
--- FAIL: TestGRSC_HeadingScopedNoCrossContamination   (RSC-1, response carried 0 sections)
--- FAIL: TestGRSC_EmptySectionIsSingleUnknownLine      (RSC-2, expected 3 sections, got 0)
--- FAIL: TestGRSC_SectionCitationsCarryDocID           (RSC-3, expected 3 sections, got 0)
--- PASS: TestGRSC_NoTemplateNoSections                 (RSC-4, control — no sections field exists yet)
```
Exactly as CONTRACT §0/§6 predicted — three real RED properties, one honest control, no property
mis-measured as something it is not (the exact mistake r354 caught in itself last round for RTL-3; not
repeated here because the run happened before any claim about it was written down).

## Sibling regression

```
CGO_ENABLED=1 go test -tags gate -p 1 -parallel 1 -count=1 \
  ./gates/report-scoped-retrieval/... ./gates/report-scoped-wire/... ./gates/report-template/... \
  ./gates/ask-dispatch/... ./gates/verb-injection/... ./gates/L3.7/... ./gates/verbs-substance/...
```
All `ok` except `gates/report-template`, which fails exactly its own pre-existing `RTL-2` (unrelated —
builder work already owed there, unchanged by this round) and nothing else. `fixtureCorpus`'s five
chunks, their doc-ids, and every existing `gateAskedAbout` keyword are unperturbed — verified by this
sweep passing, not merely by reading the diff.

Integrity: `CGO_ENABLED=1 go build ./...` clean; `sh scripts/citations.sh --check` → `violations=0`
(both before and after the `OPEN-FINDINGS.md` edit below, line count 567→567); `sh scripts/lineage.sh
--check` → `violations=0`; `TestG09` → `ok`; `just tripwire` → deterministic subset GREEN (foreground,
to completion). `git status --porcelain -- gates cmd services api core scripts superConductor` clean
before the commit — no self-mutation, no stray `temp-mutant`.

Commit: `7494de853`.

## The builder's HOLES

None this round — no builder round preceded this one in this arc (the most recently built units,
`24GROUND-P66` and `gates/report-scoped-wire`, were both already accepted before arc slot 1 started).

## Anything the builder was right about

Not applicable — no builder report to assess this round.

## Disposition

`gates/report-section` (`G-RSC`) GATED, RED by construction (RSC-1/2/3), builder work owed; RSC-4 is a
control, green today. `OPEN-FINDINGS` row `24REPORT-P3` updated with this note (diff line count
unchanged, 567 → 567, appended within the existing row). `24REPORT-P1` stays fully closed/accepted,
`24REPORT-P2` stays gated/builder-owed, both unchanged by this round. Two RED units now wait for the
builder (`gates/report-template`, `gates/report-section`) — per arc slot 2's own rule, that is the cap;
the next reviewer session in this arc should check acceptance debt before authoring a third.
