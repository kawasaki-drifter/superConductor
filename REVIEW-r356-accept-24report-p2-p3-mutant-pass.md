# REVIEW r356 — accept `gates/report-template` (G-RTL) and `gates/report-section` (G-RSC): the mutant pass

## Phase

Both units' gates were GREEN at HEAD (`REPORT-24REPORT-P2-P3.md`, builder commits `6b62fd72a`/`9a738e0d4`)
and both `mutants/` directories were empty — phase A, ACCEPTANCE. Both CONTRACTs had already named
their owed mutants in advance, at authoring (§6), so this round only had to implement exactly what was
already specified and run the pass.

## What I did

Read `cmd/scd/verbs.go` as built (`templateProvenanceOf`, `parseOutline`, `draftSection`, `streamReport`'s
outline branch) — permitted now that both gates are frozen and green. Wrote 9 mutant scripts against the
CONTRACTs' own §6 lists, one script+`.gate` pair per numbered item, committed them (`0d6116989`) before
running `mutants.sh`, per the standing rule that an uncommitted gate edit left mid-sweep strands the
`exam-worktree-active` marker.

**`gates/report-template` (4 mutants, CONTRACT §6):**

| id | mutation | gate | result |
|---|---|---|---|
| `g-rtl-1-splice-request-question` | splice `template.Text` into `request` at the top of `streamReport`, reaching `e.run`'s `question` arg on the whole-report path | `TestGRTL_TemplateNeverLaundersIntoDraft` | RED |
| `g-rtl-2-splice-contexttext` | splice `template.Text` into `contextText` instead — the harder splice point CONTRACT §2 names explicitly (sits before the `"\nQuestion: "` seam) | `TestGRTL_TemplateNeverLaundersIntoDraft` | RED |
| `g-rtl-3-drop-sha256` | drop the SHA-256 computation, always return a nil `Template` | `TestGRTL_ProvenanceStamped` | RED |
| `g-rtl-4-stamp-unconditional` | substitute a zero-value `*reportTemplate` for the nil check, stamping provenance even when the request carried none | `TestGRTL_AbsentTemplateNoProvenance` | RED |

```
sh scripts/mutants.sh --apply-all gates/report-template
  g-rtl-1-splice-request-question.sh: RED  (gate TestGRTL_TemplateNeverLaundersIntoDraft caught it, -tags 'gate'; GREEN before the mutation)
  g-rtl-2-splice-contexttext.sh: RED  (gate TestGRTL_TemplateNeverLaundersIntoDraft caught it, -tags 'gate'; GREEN before the mutation)
  g-rtl-3-drop-sha256.sh: RED  (gate TestGRTL_ProvenanceStamped caught it, -tags 'gate'; GREEN before the mutation)
  g-rtl-4-stamp-unconditional.sh: RED  (gate TestGRTL_AbsentTemplateNoProvenance caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**`gates/report-section` (5 mutants, CONTRACT §6):**

| id | mutation | gate | result |
|---|---|---|---|
| `g-rsc-1-collapse-bare-request` | `draftSection`'s `sectionQuery` collapses to the bare `request`, dropping heading/description — every heading retrieves/drafts identically | `TestGRSC_HeadingScopedNoCrossContamination` | RED |
| `g-rsc-2-swap-section-attribution` | after the per-heading loop, swap the first two sections' own `Lines` | `TestGRSC_HeadingScopedNoCrossContamination` | RED |
| `g-rsc-3-bypass-towireclaims` | build `wireSection.Lines` directly from `grounding.Claim`, bypassing `toWireClaims`' doc_id resolution | `TestGRSC_SectionCitationsCarryDocID` | RED |
| `g-rsc-4-skip-unknown-replacement` | an empty-draft section returns its refusal claim's text verbatim (`Class: "unverified"`), skipping `AssembleReport`'s literal-UNKNOWN replacement | `TestGRSC_EmptySectionIsSingleUnknownLine` | RED |
| `g-rsc-5-always-populate-sections` | always append a `"default"` heading when the outline is empty, regardless of whether a template was given | `TestGRSC_NoTemplateNoSections` | RED |

```
sh scripts/mutants.sh --apply-all gates/report-section
  g-rsc-1-collapse-bare-request.sh: RED  (gate TestGRSC_HeadingScopedNoCrossContamination caught it, -tags 'gate'; GREEN before the mutation)
  g-rsc-2-swap-section-attribution.sh: RED  (gate TestGRSC_HeadingScopedNoCrossContamination caught it, -tags 'gate'; GREEN before the mutation)
  g-rsc-3-bypass-towireclaims.sh: RED  (gate TestGRSC_SectionCitationsCarryDocID caught it, -tags 'gate'; GREEN before the mutation)
  g-rsc-4-skip-unknown-replacement.sh: RED  (gate TestGRSC_EmptySectionIsSingleUnknownLine caught it, -tags 'gate'; GREEN before the mutation)
  g-rsc-5-always-populate-sections.sh: RED  (gate TestGRSC_NoTemplateNoSections caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Every mutant was GREEN on the unmutated tree before its own mutation (the runner's baseline check) and
RED after, restored clean afterward: `git status --porcelain -- gates cmd services api core scripts
superConductor` was empty both before and after both sweeps.

## Sibling regression + integrity

```
CGO_ENABLED=1 go test -tags gate -p 1 -parallel 1 -count=1 \
  ./gates/report-scoped-retrieval/... ./gates/report-scoped-wire/... ./gates/report-template/... \
  ./gates/ask-dispatch/... ./gates/verb-injection/... ./gates/L3.7/... ./gates/verbs-substance/... \
  ./gates/report-section/...
ok (all 8 packages)
```

- `CGO_ENABLED=1 go build ./...` — clean.
- `sh scripts/citations.sh --check` → `violations=0` (run twice: once after the mutant commit, once after
  the `OPEN-FINDINGS.md` note below).
- `sh scripts/lineage.sh --check` → `violations=0`.
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`.
- `just tripwire` (foreground, to completion) → `TRIPWIRE: deterministic subset GREEN`.

## The builder's HOLES (`REPORT-24REPORT-P2-P3.md`)

1. **The second, top-level `AssembleReport` call on the per-section path.** The builder's reading —
   CONTRACT §2's own "`Lines` (top-level) stays populated as today — the flattened concatenation of every
   section's own lines" licenses re-running `AssembleReport` over that concatenation to produce the ONE
   envelope docs/01 §4 requires, rather than hand-assembling `Lines` without ever calling it again — is
   correct, and I'm not just taking the builder's word for it: `g-rsc-1`'s own mutant collapses
   `draftSection`'s query but leaves this second call untouched, and it still reddens `RSC-1` correctly
   (the second call's own grounding is idempotent over already-grounded claims; it does not paper over a
   defect introduced one layer down). The second call is exercised by every mutant in this pass and never
   the thing standing between a mutation and its gate. **Resolved — no gate change, no objection.**
2. **The per-heading A4 empty-draft retry now costs once PER SECTION.** True, measured correctly by the
   builder, and neither CONTRACT rules on cost. Not gated here — recording it is the right move, inventing
   a latency gate CONTRACT never asked for would not be. **Deferred, not a correctness gap.**
3. **Coarser stage events on the per-section path** (three events total instead of three-per-heading).
   Neither CONTRACT names a stage-event requirement for P3, and neither gate's harness (`bootFixtureBinary`,
   reads only the terminal `result`) could observe this either way. **Deferred — a legitimate design choice
   for a reviewer to revisit if a future unit needs finer-grained progress, not a defect against this
   unit's five frozen properties.**
4. **Mutant pass not run by the builder.** Correct per both CONTRACTs' own §6 headers ("at acceptance, not
   now") — that is exactly this round. **Resolved, this document.**

## Where the builder was right

The builder's call on HOLE 1 — re-running `AssembleReport` rather than hand-building the top-level
envelope — is the one judgment call either CONTRACT left open, and it chose the reading that keeps the
docs/01 §4 one-record-per-report invariant intact without inventing a second envelope-construction path.
Flagging it instead of silently picking one, and reasoning explicitly from CONTRACT's own wording rather
than guessing, is exactly the right thing to hand back to the reviewer.

## My own errors this round

None found in this pass's mutants on `--apply-all`'s first run — all nine went RED on the first attempt,
with no re-authoring needed. Worth recording precisely because it's the exception, not something to read
as this reviewer's gates being beyond doubt: the CONTRACTs had already specified every mutant's intent at
authoring (§6), before either unit was built, so this round's work was closer to "measure the pre-specified
mutation" than "invent one blind" — the discipline earned the easy pass, not luck.

## `OPEN-FINDINGS.md`

Appended reviewer notes to the `24REPORT-P2` and `24REPORT-P3` rows recording this acceptance (Status left
`OPEN` — Dave's field, and both rows still carry un-closed residuals: P2's retrieval-path-laundering
residual (§5 item 1, revisited once a future unit needs it) and P3's admitted/UNKNOWN-ratio measurement
(§5 residual 3, a live number for a prover pass, not run this round)). Diff line count unchanged (2 lines
modified in place, `git diff --stat`); `citations.sh --check` re-run clean after.

## Disposition

`gates/report-template` (G-RTL) and `gates/report-section` (G-RSC) both **ACCEPTED**: gates green, all
owed mutants authored and certified RED, sibling regression clean, integrity checks clean, no
self-mutation, builder's HOLES resolved or explicitly deferred with reasons above.
