# CONTRACT — `gates/report-section` (`G-RSC`)

**Finding:** `OPEN-FINDINGS.md` `24REPORT-P3` (FEATURE-rank, `ops/conductor/ADDENDUM.md` "REPORT FROM
NAMED DOCUMENTS, SHAPED BY A TEMPLATE", 2026-10-15). **Design:** `ops/24REPORT-design/DESIGN.md`
§"24REPORT-P3 — per-section composition". **Row's own gate shape** (`OPEN-FINDINGS.md` `24REPORT-P3`,
unchanged here, just driven): *"a two-heading template over a two-doc corpus yields two sections each
citing its own document; a heading with no support yields exactly one `UNKNOWN`."*

## §0 Authoring-time orientation (read, not yet built)

`docs/07-APP-API.md` §3 rev 5 (applied 2026-10-15) already states the frozen wire shape: `sections[]` on
the `Report` envelope — `{ "heading": string, "lines": [...] }` with the same per-line rule as `lines[]`
(cited or the literal `UNKNOWN`); a section whose retrieval admitted nothing carries exactly one
`UNKNOWN` line; each citation additionally carries `doc_id`.

Today (confirmed by reading, not assumed): `streamReport` (`cmd/scd/verbs.go:1075-1198`) does exactly
ONE retrieval (`e.retrieveKnown(request, nil, docIDs)`) and ONE drafting turn
(`e.run(ctx, model, reportPromptWithRoster, request, contextText, "")`) for the WHOLE report, then ONE
`agent.AssembleReport` call grounds the flat claim list into `rep.Lines`. `wireReport`
(`verbs.go:236-250`) has `Lines`, no `Sections` field. `handleReport`'s decode struct
(`verbs.go:813-818`) has `Request`/`Documents`, no `Template` field — `gates/report-template`
(`24REPORT-P2`) owns that decode and freezes its own laundering/provenance properties; this unit does
not re-gate them and does not require P2 to be built first (both units are CONTRACT-first against the
same not-yet-built mechanism, same discipline `gates/report-scoped-retrieval`/`-wire` already used for
`24REPORT-P1`'s own two-layer split).

**Doc_id-on-citation is NOT a new requirement invented here.** `toWireClaims` (`verbs.go:1568-1700`)
already resolves `doc_id` server-side for every existing `lines[]` citation, universally — docs/07's
sections-bullet restates an existing universal behaviour, not a new one. It is still gated (§2, RSC-3)
because the real defect this freezes against is a per-section assembly path built OUTSIDE
`toWireClaims` (e.g. constructing `wireSection.Lines` by hand from `grounding.Claim` without the
citation-info resolution step), which would silently drop it — the same "effect, not the token that
usually produces it" discipline this role's prompt requires.

## §1 Scope of THIS unit — the template-driven path only, not the default outline

**Named residual, not solved here:** the design doc's own wording — "a template (or, without one, a
default outline the model proposes from the request alone)" — leaves the no-template default-outline
mechanism UNSPECIFIED: docs/07 §3 rev 5 says `sections[]` appears "when a template or default outline
was used," but freezes no algorithm for deriving a default outline from the bare request, and no prior
unit (`24REPORT-P1`/`P2`) built one either. Inventing one here would be authoring an unwritten mechanism
rather than gating a frozen one — this unit's own property (RSC-4, §2) instead freezes the SAFE, testable
half of that sentence: a request carrying NO `template` must produce a response with `sections` ABSENT
(omitempty/null) and `Lines` unchanged from today, i.e. REGRESSION, not a default outline. The
default-outline mechanism is deferred to a follow-up unit when the operator or a design note specifies
its derivation; recorded here so it is not silently assumed covered.

**Also out of scope**, per the design doc itself and not revisited by this unit: cross-document
inference (a line needing two passages to be true stays refused, `gates/L3.8` X10k); combining a
request-level `documents` scope (`24REPORT-P1`) with per-section retrieval — `fixtureRetrieveScoped`
(the fixture stand-in `gates/report-scoped-wire/CONTRACT.md` §3 built) wraps `plainRetrieve` only, and
widening it to also carry the two new per-heading supersets this unit adds (§3) is unnecessary
complexity for a combination this unit's own properties do not exercise; a future unit that needs
`documents` + `template` together re-opens this, not this one by extension. The design doc's own
"measure the admitted/UNKNOWN ratio on the dev corpus" note (`OPEN-FINDINGS.md` `24REPORT-P3` row) is a
live measurement for the acceptance round or a prover pass, not a frozen binary property — not gated
here, recorded so it is not forgotten.

## §2 The properties and frozen signatures

**Frozen additive wire shape** (the builder implements; the gate below is black-box over HTTP and does
not import it):

- `wireReport` gains `Sections []wireSection \`json:"sections,omitempty"\``, where `wireSection` is
  `{ Heading string; Lines []wireClaim }` — the SAME `wireClaim`/`wireCitation` shape `lines[]` already
  uses (never a second citation shape, the `wireSpan` precedent `verbs.go` already set for X10's spans).
- `handleReport`'s decode struct gains `Template *struct{ Name, Text string } \`json:"template,omitempty"\``
  — the identical field `gates/report-template` (`24REPORT-P2`) freezes; this unit reads it to derive the
  outline below but does not re-gate P2's own laundering/provenance properties.

**Frozen outline-extraction rule** (the builder implements; not specified anywhere else in `docs/`, so
this unit decides and freezes it rather than leaving the gate's shape to be learned from the
implementation — CONTRACT ownership, this role's prompt §4): a template's `text` is split into an
ORDERED list of `(heading, description)` pairs by the ATX-markdown convention already implicit in
`gates/report-template`'s own RTL-2 example text (`"# Summary\n# Risks\n# Next steps\n"`) — a line
matching `^#+\s+(.+)$` (one or more `#`, whitespace, then the heading text) starts a new section named
by the trimmed heading text; every subsequent non-heading line up to the next heading or EOF, trimmed
and joined by a single space, is that section's `description` (empty string if none). A template whose
text contains no such line yields zero sections — handled identically to "no template" (§5 residual,
not asserted by name here).

**Frozen per-section query** (the builder implements; this is the design doc's own wording, made exact
so the gate can drive it deterministically): for section `i`, `sectionQuery = heading + " " + description
+ " " + request`, used as BOTH the retrieval query (`e.retrieveKnown(sectionQuery, nil, docIDs)`) and the
drafting turn's own `question` argument (`e.run(ctx, model, reportPromptWithRoster, sectionQuery,
contextText, "")`) — i.e. one call each to the EXISTING `retrieveKnown`/`run`/`attribute`/
`agent.AssembleReport` functions, per heading, with no new parameter threaded through any of them.
Sections are assembled in template order and concatenated into the response in that order; `Lines`
(top-level) stays populated as today — the flattened concatenation of every section's own lines, in
order — so a client that has not yet learned to read `sections[]` sees the same cited-or-`UNKNOWN`
content it always has.

**`RSC-1` (heading-scoped retrieval+draft, no cross-contamination, with section order):** a template
naming two headings, each with a description carrying a nonce keyword exclusive to that heading and to
no other fixture question, over a fixture corpus where each keyword independently makes a DIFFERENT
chunk reachable (§3/§4). The response's `sections[]` has the two sections, IN TEMPLATE ORDER, and:
section 1's `Lines` contain a line citing section 1's own chunk and NO line citing section 2's chunk;
section 2's `Lines` contain the converse. A defect that runs one whole-report retrieval+draft and
duplicates it across sections produces IDENTICAL sections (neither chunk ever reachable, since neither
trigger keyword appears in the bare `request`) — caught by this property, not merely a weaker "sections
differ" check that a lucky duplicate could pass by accident of which fixture claims differ structurally.

**`RSC-2` (empty section → exactly one `UNKNOWN` line):** a third heading in the SAME template whose
description carries a keyword this unit's own fixture recognises as "admits nothing" (§3/§4). That
section's `Lines` has length exactly 1, with `Text == "UNKNOWN"`, `Class == "ungrounded"`, and no
citations — never prose, never dropped, never more than one line.

**`RSC-3` (doc_id on every section citation, via the real resolution path):** every citation inside
`sections[]`'s lines (both heading-1's and heading-2's admitted claims from RSC-1) carries a non-empty
`doc_id` that matches the citing chunk's own known `DocID` (`fixture-doc-8` for the Alpha chunk,
`fixture-doc-9` for the Beta chunk, §4) — not merely present-and-nonsense, the CORRECT document identity.

**`RSC-4` (regression: no template ⇒ no sections, `Lines` unchanged):** the identical request MINUS the
`template` field must produce a response with no non-null `sections` key (additive means additial,
`gates/report-template` RTL-3's own idiom) and a `Lines` array identical in shape to what `/v1/report`
serves today for that same `request` (same probe question, scripted-model base claims only) — proving
the per-section mechanism is strictly additive and does not perturb the existing no-template path (§1's
own scope boundary, made mechanical).

## §3 Harness

Black-box HTTP, the `gates/report-template`/`gates/report-scoped-wire` idiom exactly: clone HEAD,
`just run` with `SCD_BUILD_TAGS=gate`, POST a real SSE request at the real daemon, parse the terminal
`result` envelope. No import check, no in-isolation call of any per-section helper — the EFFECT on the
wire is what this unit observes, for the same reason `gates/report-scoped-wire/CONTRACT.md` §3 gives:
a mechanism correctly built one layer down but wired to the wrong call site one layer up looks identical
to a reviewer reading source.

**New fixture additions, gate-tag-only (`cmd/scd/verbs_gate.go`, this unit's own, added at authoring
alongside this CONTRACT — not product code; the scripted model and its retrieval seam are the exam's
own input fixture, docs/08 §3):**

- Two new chunks, `reportSectionAlphaChunk` (`fixture-doc-8`) and `reportSectionBetaChunk`
  (`fixture-doc-9`), each reachable through `e.retrieve` ONLY when the query carries its own trigger term
  (`"reportsectionalpha"` / `"reportsectionbeta"`) — the `threadFuseChunk`/`"harrow"` idiom
  (`gates/L3.7/CONTRACT.md` §2 item 7) exactly, so NEITHER is a member of `fixtureCorpus` and neither can
  be reached by an un-sectioned, whole-report retrieval over the bare `request`.
- `scriptedModel.Turn` proposes a claim citing `reportSectionAlphaChunk`/`reportSectionBetaChunk`,
  Text byte-identical to the chunk's own Text (the `composeBaseClaimText` idiom — removes lexical-veto
  ambiguity from a property that needs to be unconditionally true), ONLY when `gateAskedAbout(msgs,
  "reportsectionalpha"/"reportsectionbeta")` — i.e. only when THIS turn's own per-section query carried
  the trigger term, never on the whole report's bare `request`.
- A third recognised topic, `"reportsectionempty"`, makes `Turn` return a genuinely EMPTY claim set
  BEFORE the unconditional base claims are ever constructed — `draftOrRefuseEmptyDraft`'s existing A4
  mechanism (`verbs.go`) then supplies the refusal claim `AssembleReport` turns into the literal
  `UNKNOWN` sentinel, exercising the REAL, already-accepted mechanism rather than a new one.

None of `fixtureCorpus`'s five chunks, their doc-ids, or any existing `gateAskedAbout`/
`gateThreadAskedAbout` keyword are touched or collided with (checked at authoring against the full list
`gates/report-template/g_rtl_report_template_test.go`'s own comment already enumerates, plus
`reportsectionalpha`/`reportsectionbeta`/`reportsectionempty` themselves — none is a substring of
another and none contains `"harrow"`/`"scalecheck seed"`/any existing keyword).

## §4 Fixture shapes

**Template text** (one literal, used by RSC-1/RSC-2 together — three headings in one template, since
the design's own per-request outline is a single ordered list):

```
# Alpha
reportsectionalpha
# Beta
reportsectionbeta
# Gamma
reportsectionempty
```

Parsed per §2's frozen rule into three `(heading, description)` pairs: `("Alpha", "reportsectionalpha")`,
`("Beta", "reportsectionbeta")`, `("Gamma", "reportsectionempty")`. The per-section queries this produces
are exactly `"Alpha reportsectionalpha " + request`, `"Beta reportsectionbeta " + request`, `"Gamma
reportsectionempty " + request` — each carrying exactly one trigger term, each a fresh literal checked
against every other fixture keyword (§3).

**`reportSectionAlphaChunk`** — `fixture-doc-8`, Text `"REPORTSECTIONALPHA-8821: the appliance's
Alpha-section fact, distinct from Beta's."`, reachable only under `"reportsectionalpha"`.

**`reportSectionBetaChunk`** — `fixture-doc-9`, Text `"REPORTSECTIONBETA-5533: the appliance's
Beta-section fact, distinct from Alpha's."`, reachable only under `"reportsectionbeta"`.

**The probe request** — `"gate report-section probe"`, a fresh literal, checked at authoring against
every existing `gateAskedAbout`/`gateThreadAskedAbout` keyword (same list `gates/report-template`'s own
comment enumerates) — none match, so the unconditional base claims are the only thing proposed beyond
this unit's own three heading-triggered branches.

## §5 NAMED RESIDUALS

1. **The default outline without a template** (§1) — deferred to a follow-up unit; this unit's own
   RSC-4 only freezes the regression half (no template ⇒ no `sections`, `Lines` unchanged).
2. **`documents` (`24REPORT-P1`) combined with per-section retrieval** (§1) — not exercised; the fixture
   stand-in for scoped retrieval (`fixtureRetrieveScoped`) is not widened to carry this unit's two new
   supersets. Revives if/when a report needs both a template AND a document scope together.
3. **The admitted/UNKNOWN ratio measurement** the `24REPORT-P3` row itself asks for (§1) — a live
   measurement against the dev corpus, not a frozen binary property; left for the acceptance round or a
   prover pass to run and record, not invented as a gate threshold here.
4. **`24REPORT-P2`'s own laundering/provenance properties** (RTL-1/2/3) are untouched, not re-gated —
   this unit reads the same `template` field but does not re-freeze what `gates/report-template` already
   owns. A template whose text is used ONLY to extract headings/descriptions (never spliced into any
   `contextText`/`Question:` seam) is consistent with RTL-1's own invariant; this unit does not re-measure
   that invariant under real per-heading retrieval, which `gates/report-template/CONTRACT.md` §1 itself
   already named as a residual for "the unit that does real per-section retrieval" — i.e. THIS unit. Not
   solved here either: doing so needs a template whose heading/description TEXT itself carries an
   instruction or a corpus-absent fact, verified to stay out of `sections[]`'s citable set under REAL
   per-heading retrieval — a distinct property from RSC-1–4, left for a follow-up round once this unit's
   own mechanism exists to probe.

## §6 THE OWED CERTIFYING MUTANTS (at acceptance, not now)

No mutant is owed at authoring — `Sections`/`Template` do not exist on the wire and no per-section loop
exists, so RSC-1/2/3 are RED by construction (the field is always absent/empty) and RSC-4 is a CONTROL
today (trivially true — `sections` cannot be present when the field does not exist at all). At
acceptance, once the builder implements the per-section loop, the predicted mutants are:

1. **Collapse the per-section loop to one retrieval+draft call over the bare `request`, replicated
   across every heading** — `RSC-1` must go RED (neither heading-specific chunk is ever reachable, so
   neither section cites its own chunk; the sections become identical rather than differentiated).
2. **Swap which section a heading's own chunk is attributed to** (e.g. iterate headings in a fixed/sorted
   order independent of the template's own order, or mis-index the retrieval result into the wrong
   section) — `RSC-1` must go RED (the Alpha chunk's citation appears under "Beta" or vice versa).
3. **Build `wireSection.Lines` from `grounding.Claim` directly, bypassing `toWireClaims`'s citation-info
   resolution** — `RSC-3` must go RED (citations carry `chunk_id` but empty/absent `doc_id`).
4. **Drop the `len(claims) == 0` → literal-`UNKNOWN` replacement for a per-section draft** (e.g. skip
   `AssembleReport` for an empty-draft section and either omit the section or leave its drafted/refusal
   text verbatim) — `RSC-2` must go RED.
5. **Always populate `sections` (even with zero elements) regardless of whether a template was given** —
   `RSC-4` must go RED (a non-null `sections` key appears on a template-less request).

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-10-16 | Unit created. RSC-1/2/3/4 frozen against `cmd/scd/verbs.go`'s `streamReport` + a new `wireReport.Sections` field; outline-extraction rule and per-section query construction frozen by this unit (not specified elsewhere); default-outline-without-template and `documents`+`template` combination named as residuals. Gate-only fixture additions to `cmd/scd/verbs_gate.go` (two triggered chunks, one empty-draft topic) landed in the same commit. | `OPEN-FINDINGS` **`24REPORT-P3`** (FEATURE-rank), pinned gateable after `24REPORT-P1`/`P2` by `ops/conductor/ADDENDUM.md` (2026-10-15); `24REPORT-P1`/`P2` both gated (P1 accepted, P2 builder work owed) as of this round. |
