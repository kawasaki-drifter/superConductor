# REPORT `gates/report-template` + `gates/report-section` — builder: green RTL-1/2/3 and RSC-1/2/3/4 (24REPORT-P2/P3)

## What I built

Two reviewer-gated units landed in one commit (`6b62fd72a`) because their properties share the same
call site (`streamReport`, `cmd/scd/verbs.go`) and the design explicitly treats P2/P3 as one mechanism
with two layers — `gates/report-template/CONTRACT.md` §1 names "the unit that does real per-section
retrieval" (i.e. P3) as where P2's own laundering invariant gets re-tested under real retrieval, and
`gates/report-section/CONTRACT.md` §0 reads the identical `template` field P2 freezes. Splitting them
into two commits would have left an intermediate commit where `streamReport` compiled but did not match
either CONTRACT.

- **`handleReport`** (`cmd/scd/verbs.go`) decodes an additive `template *reportTemplate` field
  (`json:"template,omitempty"`, `{name, text}`) and passes it straight through to `streamReport`.
  `/v1/ask`'s own T8 dispatch call site (`handleAsk`, line ~696) now passes `nil` explicitly — `/v1/ask`
  carries no `template` field per docs/07 §3 rev 5, and the comment there says why.
- **`reportTemplate`** (new type) carries `Name`/`Text`. Its own doc comment states the two, and ONLY
  two, things this unit's code does with `Text`: `templateProvenanceOf` hashes it (never reads it
  otherwise), and `parseOutline` extracts headings/descriptions from it (never anything else). Nothing
  else in the diff touches `template.Text` at all — not `request`, not `contextText`, not any
  prompt-bound string.
- **`templateProvenanceOf(t *reportTemplate) *wireTemplateProvenance`** — `nil` in, `nil` out (RTL-3);
  otherwise `{Name: t.Name, SHA256: hex(sha256(t.Text))}` (RTL-2). `wireReport` gains
  `Template *wireTemplateProvenance` (json tag `template,omitempty`), stamped unconditionally from this
  function's return value on every response (present exactly when the request carried one).
- **`parseOutline(text string) []reportOutlineSection`** — CONTRACT's own frozen rule, implemented
  exactly as specified: `^#+\s+(.+)$` starts a new heading; every following non-heading line up to the
  next heading or EOF, trimmed and joined by a single space, is that section's description; text before
  the first heading belongs to no section; no heading line at all yields zero sections.
- **`draftSection`** (new method) runs ONE `retrieveKnown` + ONE `run` + ONE `attribute` +
  ONE `AssembleReport` for a single heading, scoped to
  `sectionQuery := sec.Heading + " " + sec.Description + " " + request` — used as both the retrieval
  query and the drafting turn's `question` argument, exactly CONTRACT §2's frozen construction. No new
  parameter was added to `retrieveKnown`/`run`/`attribute`/`AssembleReport` — `draftSection` just calls
  each once, the same sequence the whole-report path already used.
- **`streamReport`** gained a `template *reportTemplate` parameter and now branches on
  `len(parseOutline(template.Text)) > 0`:
  - **non-empty outline** (RSC-1/2/3): loops `draftSection` once per heading, in template order,
    building `wireSecs []wireSection` and flattening every section's own emitted `grounding.Claim`s (in
    order) into one `lines []grounding.Claim` slice. A SECOND, top-level `AssembleReport` call runs over
    that flattened slice (and the union of every section's own `admitted` chunks) to produce the ONE
    envelope docs/01 §4 requires (one record per served report, not one per section) — this call's own
    grounding is a no-op re-check on claims already individually grounded by `draftSection` (each
    citation is already a member of the section's own `known`, and `known` only grows in the union).
  - **no template, or a template with no ATX heading** (RSC-4): unchanged — the original single
    `retrieveKnown`/`run`/`attribute`/`AssembleReport` call sequence over the bare `request`, byte-for-byte
    the pre-existing code path, just re-indented into the `else` arm.
  - Both arms converge on the same tail: record then progress lane then `toWireClaims` then
    `AssembleExplanation` then the terminal `result` event, which now also carries `Sections: wireSecs`
    (nil on the regression path, populated in template order on the per-section path) and
    `Template: templateProvenanceOf(template)`.
- **`wireSection{Heading string; Lines []wireClaim}`** — the identical `wireClaim`/`wireCitation` shape
  `lines[]` already uses, never a second citation shape. `doc_id` on every section citation goes through
  the SAME `citationInfoByChunkID`/`toWireClaims` resolution `lines[]` already uses (RSC-3) — `draftSection`
  calls `toWireClaims` internally exactly as the whole-report path does.
- No fixture file touched. The reviewer had already landed every fixture this round needed
  (`gates/report-template`'s `gateTemplateTextLeaked`/`templateJackMarker`, `gates/report-section`'s
  `reportSectionAlphaChunk`/`reportSectionBetaChunk`/`"reportsectionempty"` branch) before gating either
  unit — confirmed by reading `cmd/scd/verbs_gate.go` before writing any product code, per the task's own
  instruction to check what already existed.

## Gates' state

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/report-template/...
--- PASS: TestGRTL_TemplateNeverLaundersIntoDraft   (RTL-1)
--- PASS: TestGRTL_ProvenanceStamped                (RTL-2)
--- PASS: TestGRTL_AbsentTemplateNoProvenance        (RTL-3)
ok

CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/report-section/...
--- PASS: TestGRSC_HeadingScopedNoCrossContamination (RSC-1)
--- PASS: TestGRSC_EmptySectionIsSingleUnknownLine   (RSC-2)
--- PASS: TestGRSC_SectionCitationsCarryDocID        (RSC-3)
--- PASS: TestGRSC_NoTemplateNoSections              (RSC-4)
ok
```

Confirmed RED before committing: ran `./gates/report-template/...` against the uncommitted working tree
first -- `RTL-2` FAILED exactly as the reviewer's CONTRACT predicted (`TestGRTL_ProvenanceStamped`:
"a report requested with a template field carries no template provenance"), `RTL-1`/`RTL-3` passed as
the pre-existing controls. The gate's own harness clones HEAD via `git clone` from the local repo path
(not the working tree), so this is expected to fail pre-commit regardless of correctness -- committed the
fix (`6b62fd72a`), then re-ran both gates and both went fully green as shown above. (`gates/report-section`
could not be meaningfully "confirmed RED pre-commit" the same way for the same reason -- its RED state was
already measured and recorded by the reviewer at r355/`7494de853`.)

Sibling regression (REVIEW-r355's own list, plus both units just built):

```
CGO_ENABLED=1 go test -tags gate -p 1 -parallel 1 -count=1 \
  ./gates/report-scoped-retrieval/... ./gates/report-scoped-wire/... ./gates/report-template/... \
  ./gates/ask-dispatch/... ./gates/verb-injection/... ./gates/L3.7/... ./gates/verbs-substance/... \
  ./gates/report-section/...
ok  	superconductor/gates/report-scoped-retrieval
ok  	superconductor/gates/report-scoped-wire
ok  	superconductor/gates/report-template
ok  	superconductor/gates/ask-dispatch
ok  	superconductor/gates/verb-injection
ok  	superconductor/gates/L3.7
ok  	superconductor/gates/verbs-substance
ok  	superconductor/gates/report-section
```

All `ok`. `git status --porcelain --untracked-files=no -- gates cmd services api core scripts superConductor`
was empty both before and after this sweep -- no self-mutation, no stray temp-mutant.

Integrity checks, all clean:
- `CGO_ENABLED=1 go build ./...` -- clean.
- `sh scripts/citations.sh --check` -> `violations=0`.
- `sh scripts/lineage.sh --check` -> `violations=0`.
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` -> `ok`.
- `just tripwire` (foreground, to completion) -> `TRIPWIRE: deterministic subset GREEN`.

Commit: `6b62fd72a` -- `cmd/scd/verbs.go` only (explicit path, not `git add -A`; `git status` confirmed
no gates/ or ops/ files were ever staged by this builder pass).

## Mutant debt

Owed at acceptance, not run by this builder pass (both CONTRACTs name this explicitly as the reviewer's
own acceptance step, section 6 in each file):

- `gates/report-template/CONTRACT.md` section 6, mutants 1-4: splice `template.text` into
  `request`/`question` before `e.run` (RTL-1 red), splice into `contextText` instead (RTL-1 red, the
  harder-to-catch point -- `gateTemplateTextLeaked` is deliberately not scoped to the post-"Question:"
  seam for exactly this), drop the SHA-256 computation (RTL-2 red), stamp `Template` unconditionally even
  with no request field (RTL-3 red).
- `gates/report-section/CONTRACT.md` section 6, mutants 1-5: collapse the per-section loop to one call
  over the bare request (RSC-1 red), swap which section a chunk is attributed to (RSC-1 red), build
  `wireSection.Lines` bypassing `toWireClaims` (RSC-3 red), drop the empty-draft-to-UNKNOWN replacement
  for a section (RSC-2 red), always populate `sections` regardless of template (RSC-4 red).

I did not run `sh scripts/mutants.sh` against either unit -- the task scope was "build to green," and
owning the mutant pass is explicitly the reviewer's acceptance step in both CONTRACTs' own section 6
headers ("THE OWED CERTIFYING MUTANTS (at acceptance, not now)"). Flagging this rather than silently
skipping it: if the builder lane is expected to run `--apply-all` before calling a unit done, that is a
process question for the operator, not something I inferred from either CONTRACT's own wording.

## HOLES

1. The second, top-level `AssembleReport` call on the per-section path is a re-grounding of
   already-grounded claims, not a new drafting step -- but it is still a SECOND call, and neither
   CONTRACT says whether that is acceptable. `gates/report-section/CONTRACT.md` section 2 says: "Sections
   are assembled in template order and concatenated into the response in that order; Lines (top-level)
   stays populated as today -- the flattened concatenation of every section's own lines, in order." I
   read this as license to re-run `AssembleReport` over the concatenation (producing ONE envelope,
   consistent with docs/01 section 4's one-record-per-served-report rule) rather than hand-assembling the
   top-level `Lines` field without ever calling `AssembleReport` a second time. The alternative reading --
   concatenate the WIRE lines directly from each section's own `AssembleReport` call and never call it
   again at the top level -- would need a different way to produce the ONE envelope (`rep.Envelope`) that
   record/screen/the terminal event all key off of, since nothing else in the pipeline builds an
   envelope. I did not find anything in CONTRACT, DESIGN.md, or docs/07 that rules this either way;
   RSC-1/2/3/4 all pass under my reading, so it is at minimum gate-compatible, but a reviewer with a
   different mental model of "one envelope" might object to a second `AssembleReport` call existing at
   all. Flagging rather than guessing silently.

2. `draftOrRefuseEmptyDraft`'s one bounded retry (A4) now runs once PER SECTION, not once per report. A
   three-heading template can now trigger up to 2 model calls per heading on an empty-draft section (6
   calls total for 3 headings) where the whole-report path triggered at most 2 for the entire report.
   Neither CONTRACT discusses this cost, and RSC-2's own fixture ("reportsectionempty") returns a
   genuinely empty claim set unconditionally, so the gate cannot observe whether the retry fired once or
   twice for that section -- it only observes the eventual UNKNOWN. Not a correctness gap against either
   CONTRACT's stated properties, but a real latency/cost multiplier on a template with many headings that
   neither gate measures. Recording it since the design doc's own cost estimate for P3 ("three-five arcs")
   did not account for a per-section retry multiplier either.

3. `streamReport`'s stage events are now coarser on the per-section path. The whole-report path emits
   retrieved then drafted then attributed once, matching three real pipeline stages in sequence. On the
   per-section path, I emit the same three stage events once each, AFTER the entire per-heading loop
   completes (retrieved before the loop, drafted+attributed immediately after) rather than once per
   section -- B6's own progress-lane doc (`cmd/scd/verbs.go`, "Phase B/B6" section) says stage markers
   "carry no claim/corpus content at all, so they emit progressively, at their natural point in the
   pipeline," which a per-section loop could satisfy more granularly (three stage events per heading).
   Neither gate asserts on stage-event count or timing -- `bootFixtureBinary`'s harness reads only the
   terminal result event -- so this is unmeasured by both RTL and RSC gates. I chose the coarser shape
   because CONTRACT names no stage-event requirement at all for P3, and three stage events per heading on
   a many-heading template would be a visible behavior change to any client watching the stream that
   neither CONTRACT discusses. Flagging as a design choice a reviewer may want to revisit, not a defect.

4. `sh scripts/mutants.sh` was not run. See "Mutant debt" above -- recorded there rather than silently
   treated as this pass's job.

## Anything I think is wrong in GATES.md/CONTRACT.md

Nothing. Both CONTRACTs read as internally consistent and buildable exactly as specified; the only
genuine judgment call I had to make (the second `AssembleReport` call, HOLE 1) is a gap neither CONTRACT
rules on, not a contradiction within either one. The outline-extraction regex and the per-section query
construction in `gates/report-section/CONTRACT.md` section 2 are exact enough that
`parseOutline`/`draftSection` needed no interpretation beyond HOLE 1 above.

## Disposition

`gates/report-template` (G-RTL) and `gates/report-section` (G-RSC) both GREEN, built against
`cmd/scd/verbs.go` only. Mutant certification owed at acceptance (both CONTRACTs' own section 6).
Sibling regression clean, integrity checks clean, `just tripwire` deterministic subset GREEN.
