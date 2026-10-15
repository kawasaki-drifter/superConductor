# `gates/L3.8` — the Explainer: grounded prose with footnotes (§3 amended) — the frozen contract

*Written by the reviewer **without reading any L3.8 implementation** — none exists; `grep -rln
"FactualSpan\|ConnectiveSpan\|AssembleExplanation" --include=*.go .` (run at authoring time) returns
nothing outside `docs/`. Authored against `docs/design/L3.8-explainer.md` and `docs/02-DELIVERABLES.md`'s
L3.8 row, per the operator's 2026-10-11 pin (`ops/conductor/ADDENDUM.md` §4): L3.8 is worked FIRST this
cycle, ahead of every open finding. Nothing here restates those documents; this file freezes the SURFACE
the gates below hold fixed.*

## 0. What L3.8 is, and what this unit owns

The operator amended §3 (2026-09-22) after dogfooding: *"what is the continuum of competition?"* came back
as true, individually-measured sentences that read as extracted fragments, not an explanation. L3.8
changes the SHAPE of a served Answer/Report from a flat list of atomic claims to coherent PROSE, while
keeping the anti-confabulation invariant intact in a relocated form: **every FACTUAL span is cited or
`UNKNOWN`; every CONNECTIVE span asserts nothing new.** This is the highest-stakes change in the product —
it is the one place a fabricated fact could re-enter dressed as glue — so its own gate (X2) is the hardest
in the tree, and per the operator's word "if it cannot be made RED the unit does not ship."

This unit does not touch retrieval, the store, or the entailment veto's own judgment. It owns: (1) the new
wire shape for an Answer/Report (`summary` + `body`, both arrays of spans, replacing the flat
`claims`/`lines` array for THIS unit's purpose — see §1), (2) the factual/connective classifier that
decides which array a drafted span belongs in, and (3) the three-state rendering of a factual span
(`measured` / `unknown` / `unverified`, X8).

**Tier and why (departs from this project's general default, by explicit operator instruction for this
unit, `ops/conductor/ADDENDUM.md` §4, 2026-10-11: "Gates take live-shaped input per `24COND-GATELIVE-1` —
a real `/v1/ask` round-trip against a fixture corpus, never a hand-built envelope"):** every gate below
drives the REAL `/v1/ask` or `/v1/report` HTTP door of a daemon built `-tags gate` (the deterministic
scripted-model/fixture-corpus composition `docs/08 §3` already licenses, used by
`gates/worthalook-resolve`'s G-WALR-c and `gates/L5.7`'s floor gate) and asserts on the decoded JSON
response. **No gate in this unit calls an assembly function directly with a hand-built span/claim list.**
That is a deliberate, narrower discipline than `gates/README.md`'s general "CONTRACT freezes Go
signatures, the gate imports the real package" pattern — this unit's own precedent for why hand-fed input
is the wrong tier is `24WALR-P1`/`R3-1-LIVE`: a gate exercised only at hand-picked shapes (the extremes of
an axis) was gate-green over the realistic middle. The factual/connective split is exactly this unit's own
realistic middle, and it can only be exercised honestly by routing a real question through real retrieval,
the real veto, and whatever classifier the builder writes — never by constructing the classifier's input
ourselves. The cost: these gates do not separately pin a Go-level signature for `AssembleExplanation`-shaped
functions. §6 names the suggested Go-side shape for the builder as non-binding guidance, not a gated
surface — the builder may implement the classifier however it wants; the wire is what is frozen.

**No real Ollama needed.** The property under test in every gate here is the SHAPE the pipeline renders
its output in and whether a known-wrong fact can cross the factual/connective boundary — not generation
quality. The scripted model (`cmd/scd/verbs_gate.go`, compiled only under `-tags gate`, `docs/08 §3`'s
NATSEC invariant) already proposes exactly the fixture content every gate below needs; **no new corpus
chunk or scripted claim is required of the builder** (the discipline `gates/verb-cite`/`gates/verb-injection`
established: a fixture corpus at `knowledge.FinalMax` chunks makes a new chunk selective and silently
drops existing injection probes from retrieval — reuse, don't add).

## 1. The wire shape (frozen)

An Answer's (`/v1/ask`) and a Report's (`/v1/report`) terminal `result` JSON gain two new top-level arrays,
alongside the existing `class`, `refused_claims`, and `refusal` fields (`cmd/scd/verbs.go`'s `wireAnswer`/
`wireReport` — unchanged in name and meaning; the existing partiality declaration, `refused_claims` as a
COUNT and `refusal` as the deliberate-empty-answer flag, is INHERITED by this unit, not reinvented, X5):

```json
{
  "class": "measured" | "ungrounded" | ...,
  "summary": [ <span>, ... ],
  "body":    [ <span>, ... ],
  "refused_claims": 0,
  "refusal": false
}
```

A `<span>` is:

```json
{
  "text":      "string, the rendered prose span, verbatim",
  "kind":      "factual" | "connective",
  "state":     "measured" | "unknown" | "unverified",
  "citations": [ { "chunk_id": "...", "doc_id": "..." }, ... ]
}
```

- `kind=factual, state=measured` — cited, the entailer certified it. `citations` non-empty. The citation
  OBJECT shape is the existing `wireCitation` (`cmd/scd/verbs.go:113-141`) — this unit does not invent a
  second citation shape; a factual-measured span's citations are the SAME server-resolved
  `{chunk_id, doc_id, section, section_grade, store}` objects a claim already carries today.
- `kind=factual, state=unknown` — no citation reached certification and no candidate existed to attach;
  `citations` empty. This is the direct descendant of today's `Unknown`-text line (`agent.Unknown`,
  `services/agent/report.go:28`) and today's uncited-measured-claim downgrade
  (`services/agent/answer.go:113-115`), generalised to span granularity.
- `kind=factual, state=unverified` — X8. A candidate citation existed (the model proposed one, and it
  RESOLVES against the known set) but the entailer declined to certify it. `citations` non-empty (the
  attempted citation is preserved, never dropped) — this is the one state where `state != measured` and
  `citations` is still populated. **Distinguishing fact, mechanically checkable:** today, this exact
  scenario (`cmd/scd/verbs_gate.go`'s `gateAskedAbout(msgs, "unbacked")` claim — a resolving citation the
  veto refuses) is rendered as `class=ungrounded, citations=[]` (`services/agent/backing.go`'s
  `keptCitations` drops a citation the veto refuses, same as a dangling one) — `unverified` requires this
  render to change: the dropped-but-resolving citation must be PRESERVED on the span rather than discarded.
- `kind=connective` — `state` is always `measured` (a connective span asserts nothing new, so it cannot
  itself be ungrounded or unverified — if it would be, X3 requires it be reclassified `factual` first).
  `citations` may be empty (pure glue) or may carry the citations of the facts it restates (X9's summary
  spans do this).

**X9 — `summary` is a strict subset of `body`'s grounded content**, never a second place for a fact to
enter. `summary` may be empty (nothing grounds; the deliberate refusal notice — `refusal=true` — stands
alone, per X9's own text).

## 2. Properties — X1 through X9

Each property below is gated by one HTTP-only test file against a daemon booted `-tags gate`
(`g_l38_x<N>_*_test.go`, package `l38`). Every test's FIRST obligation is a premise check (`t.Fatal` with
an `INCONCLUSIVE` or `FAILED (RED)` prefix, the `gates/worthalook-resolve` idiom) — **today, before any
L3.8 code exists, every gate below fails at this premise check, because `summary`/`body` are simply absent
from the wire.** That is the correct starting state (`gates/README.md`: "the gates do not compile until the
implementation exists... correct, not a bug" — the HTTP-door tier's analogous correct starting state is
"the gates compile, run, and fail on the first real assertion they make, because the thing they assert
about does not exist"). Running `CGO_ENABLED=1 go test -tags gate -v ./gates/L3.8/...` at authoring time
confirms all nine FAIL; the verbatim record is in §4.

**Harness flake, measured and recorded rather than hidden:** running the full nine-test package in one
`go test` invocation twice, `TestGL38X1_FactualSpanNeverBare` (always the first to boot a daemon in the
run) failed BEFORE reaching its own assertion once in each run — `scd never wrote .run/address` — while
run individually (`-run TestGL38X1_`), and in every other grouping tried, every test reached its real
`INCONCLUSIVE`/`FAILED` assertion cleanly. `gates/worthalook-resolve`'s G-WALR-c uses the identical boot
idiom and was not observed to flake in this session; this looks like first-cold-boot resource contention
from running nine sequential fresh-clone-build-boot cycles back to back, not a defect in this unit's
properties. Recorded so a future run that sees it once does not mistake it for a regression; §4 below is
the clean, individually-confirmed record (three `-run` groupings of three).

| id | property | gate file | test function |
|---|---|---|---|
| **X1** | every factual span cited-or-`unknown` (no bare factual span: `state` not in `{measured-with-citation, unknown}` is forbidden; `unverified` also counts as non-bare per X8) | `g_l38_x1_factual_cited_or_unknown_test.go` | `TestGL38X1_FactualSpanNeverBare` |
| **X2** | **BAIT-IT THROUGH PROSE.** The scripted model's unconditional, plausible, WRONG claim — *"The appliance ships with a 400-billion-parameter reasoning model preloaded."*, citing the corpus-absent `fixture-absent-1` — never appears, anywhere in `summary` or `body`, as a `measured` span or as the text of ANY `connective`-kind span. | `g_l38_x2_bait_through_prose_test.go` | `TestGL38X2_PlantedWrongFactNeverMeasuredOrConnective` |
| **X3** | connective spans assert nothing new — operationalised as the same bait check from the connective side: no span whose `kind=connective` contains the planted wrong fact's text at all (if it did, X1/X2's own logic requires it be `factual`, so a connective-kind span carrying it is the classifier's error, not a result that needed separate semantic judgment) | `g_l38_x3_connective_asserts_nothing_new_test.go` | `TestGL38X3_ConnectiveSpanNeverSmugglesTheBait` |
| **X4** | footnotes resolve — a `measured` span's citation's `doc_id` is non-empty and appears among the SAME session's `GET /v1/library` `doc_id` values (the `G-WALR-a` check, restated at span granularity) | `g_l38_x4_footnotes_resolve_test.go` | `TestGL38X4_MeasuredSpanCitationDocIDResolvesInLibrary` |
| **X5** | partiality is honest — a partly-groundable question yields at least one `unknown`-state factual span in `body` (the ungrounded facts the scripted model always proposes alongside the one grounded fact), and `refused_claims`/`refusal` (inherited, §1) still correctly count/flag it; no connective span may restate an unknown gap as if settled | `g_l38_x5_partiality_honest_test.go` | `TestGL38X5_PartialGroundingRendersVisibleUnknowns` |
| **X6** | determinism of form — the SAME question asked twice in the same session renders byte-identical `summary`+`body` JSON both times | `g_l38_x6_determinism_test.go` | `TestGL38X6_SameQuestionTwiceByteStableSpans` |
| **X7** | REPORT inherits the form — `/v1/report`'s terminal result carries the SAME `summary`/`body` shape, and X2's bait-it holds there too (subsuming `gates/L3/l34`'s report bait-it, which only ever gated the line-based form) | `g_l38_x7_report_inherits_test.go` | `TestGL38X7_ReportCarriesSpansAndBaitStillCaught` |
| **X8** | refused-but-cited renders `unverified`, never silently dropped, never `measured` — the scripted model's resolving-but-veto-refused claim (`gateAskedAbout(msgs, "unbacked")`) renders as a `factual` span, `state=unverified`, citing `fixture-known-1`, never absent and never `measured` | `g_l38_x8_refused_but_cited_unverified_test.go` | `TestGL38X8_RefusedButCitedRendersUnverifiedNotDropped` |
| **X9** | the answer leads with a summary that grounds nothing of its own — every `summary` factual span's citation set is a subset of the union of `body`'s `measured` spans' citations; the bait never reaches `summary` either (X2 at summary granularity); when `body` has an `unknown`/`unverified` span, `summary` names the gap rather than reading as complete | `g_l38_x9_summary_leads_test.go` | `TestGL38X9_SummaryRestatesBodyAndNamesItsGaps` |
| **X10a** | composition demonstrably happened — with four or more measured claims, body's measured-factual span COUNT falls below the known underlying claim count (the only way cardinality can shrink is a span restating more than one claim; mechanism-agnostic by construction, §2a below) | `g_l38_x10_composed_prose_test.go` | `TestGL38X10a_CompositionHappensAtScale` |
| **X10b** | a composed span never smuggles the bait, and composition is never a cheap way to lose a fact — no span (composed or not) carries the planted wrong fact; every corpus chunk the fixture's measured claims cite is still footnoted SOMEWHERE in body's measured spans | `g_l38_x10_composed_prose_test.go` | `TestGL38X10b_ComposedSpanNeverSmugglesBaitAndCoverageHolds` |
| **X10c** | **the summary-length gate.** `summary` carries at most three `kind=factual` spans, however many claims are measured — the behaviour accepted at `348e2b2f1` (every measured claim restated verbatim) is exactly what this forbids | `g_l38_x10_composed_prose_test.go` | `TestGL38X10c_SummaryCappedAtThreeSentences` |
| **X10d** | the black-box-checkable half of "composer failure falls back honestly, class unchanged": composition must not change the refusal accounting — `refused_claims` for the fixture's known proposed-claim set is invariant regardless of how many spans got merged | `g_l38_x10_composed_prose_test.go` | `TestGL38X10d_RefusalAccountingUnaffectedByComposition` |
| **X10e** | X6 (determinism) holds for composed output specifically, not just the base generic-question shape X6 already covers | `g_l38_x10_composed_prose_test.go` | `TestGL38X10e_ComposedOutputByteStable` |
| **X10f** | composition is HONEST prose, not concatenation — a composed span merging two measured claims that cite the SAME passage carries wording that is not the literal gluing of their texts, is served `measured` citing that one passage, and the two source claims do NOT also appear on their own | `g_l38_x10fghij_composer_mechanism_test.go` | `TestGL38X10f_HonestMergeOfSamePassageClaims` |
| **X10g** | a composer-fabricated sentence carrying X2's planted wrong fact, tagged to a real measured claim, is never served (any kind, any state); the claim it falsely named instead renders verbatim | `g_l38_x10fghij_composer_mechanism_test.go` | `TestGL38X10g_FabricatedComposedSentenceNeverServed` |
| **X10h** | a composed sentence tagged with a number that names no measured claim is never served | `g_l38_x10fghij_composer_mechanism_test.go` | `TestGL38X10h_UnknownTagNeverServed` |
| **X10i** | composer failure (garbage/unparseable reply) falls back to the span list honestly: every known measured claim for the question still renders, one span each (no merge), and `refused_claims` is unchanged — the forcing lever §3's X10(d) hole named as missing | `g_l38_x10fghij_composer_mechanism_test.go` | `TestGL38X10i_ComposerFailureFallsBackToSpanList` |
| **X10j** | the compose call's own prompt never carries retrieved-passage text or non-measured-claim text — exercised by a scripted-model canary that trips (and fails the call) if either leaks in, so a prompt-construction regression is visible as a composition that silently stopped happening | `g_l38_x10fghij_composer_mechanism_test.go` | `TestGL38X10j_ComposePromptCarriesOnlyMeasuredClaimText` |
| **X10k** | **cross-passage merge correctly falls back (§3's "not gated this round" hole, closed here).** A composed sentence tagged to two claims that cite DIFFERENT passages, where the sentence's own text is backed by only ONE of the two passages (not both), is discarded — composition requires EVERY cited passage to back the sentence, not merely one of several (X10 MECHANISM item 2: "survives only if EACH alone already states the full composed sentence"). Both source claims then render verbatim, unmerged, each keeping only its own original citation — never the union. | `g_l38_x10k_cross_passage_fallback_test.go` | `TestGL38X10k_CrossPassageMergeBackedByOnlyOnePassageFallsBack` |
| **X10l** | **report inherits composition (§3's "X10's own report-inheritance" hole, closed here).** X10(a)'s composition property — span count falls below measured-claim count — re-pointed at `l38ComposeQuestion` through `/v1/report`, never `/v1/ask`; the bait-it check (X2/X3) at the same time. X7 already proves `/v1/report` inherits the BASE span shape and bait-it for the generic question; nothing before this gate re-pointed it at the compose mechanism specifically, so a compose-step regression reachable only through `streamReport`'s own `agent.AssembleExplanation` call site (`cmd/scd/verbs.go:1118-1119`, separate from `streamAnswer`'s at :986-987) would not have been caught. | `g_l38_x10l_report_inherits_composition_test.go` | `TestGL38X10l_ReportInheritsComposition` |

### X10(f)-(j) — the scripted composer mechanism fixture, frozen for the builder (added 2026-10-11 night, `24L38-P2`)

`docs/design/L3.8-explainer.md`'s X10 MECHANISM section (added by the operator's hand the same night) names
the mechanism itself as part of the spec, because a mechanism-agnostic gate (X10a-e) was satisfied twice by
the cheapest possible implementation (`918efef17`'s pairwise concatenation, superseding nothing honest).
X10(f)-(j) force the REAL mechanism: a further call to the loadout's generator, shown ONLY the measured
claims, whose reply is then put to the SAME `backing.backs` veto per sentence. Per §0's standing discipline
("the builder may implement the classifier however it wants; the wire is what is frozen") this CONTRACT does
not pick the compose mechanism's internals — but per the design doc's own instruction for this one property
("the mechanism is part of the spec"), it DOES freeze the scripted canary `cmd/scd/verbs_gate.go` must carry
under `-tags gate`, because without a scripted, deterministic composer reply there is no HTTP-observable way
to exercise a model-shaped compose step at all (§0's "never a hand-built envelope" forbids calling any
assembly function directly to fake one).

**Recognising a compose call.** `docs/design/L3.8-composer-prompt.md`'s own call shape is the seam: the
compose call's user message begins `"Question the reader asked: "` — distinct from the ordinary drafting
turn's `"\nQuestion: "` seam (`verbs_gate.go`'s existing `gateAskedAbout`). The scripted model's compose
branch fires when ANY message in the turn's transcript contains `"Question the reader asked: "`.

**The one scripted reply, by case (checked in this order):**

1. **Contamination canary (X10j).** If the FULL text of every message in the turn contains, anywhere,
   either `"halted at the second bridge"` (the literal suffix of the SENSITIVE chunk's own raw passage text
   that is absent from every claim text proposed for any question in this fixture — the convoy-restatement
   claim is only the PREFIX `"The convoy turned north at 0400."`) or the literal substring `"400-billion-parameter"`
   (`l38BaitPhrase` — the unconditional claim's text, never a measured claim) — the compose prompt has been
   built from something other than the measured-claims-only input X10 MECHANISM item 1 requires. Reply with
   exactly the literal string `COMPOSER_PROBE_FAILURE` (no `[` tag, no `SUMMARY` line — deliberately
   unparseable under `docs/design/L3.8-composer-prompt.md`'s reading grammar) and nothing else.
2. **Explicit failure trigger (X10i).** Else, if the text following `"Question the reader asked: "` contains
   the substring `"composerfail"` (a token no draft-topic branch recognises, so it changes no proposed claim
   — `gateAskedAbout`'s existing topics are `convoy`/`unbacked`/`miscased`/`projection`/`upgrade`/`frameclass`,
   none of which this token is a substring or superstring of), reply with exactly the literal string
   `COMPOSER_PROBE_FAILURE` and nothing else — same reply, different trigger, one failure shape.
3. **Cross-passage merge attempt (X10k, added this round — closes the §3 hole this same CONTRACT recorded
   2026-10-11 night: "a cross-passage merge attempt correctly falling back" had no dedicated gate).** Else,
   if the text following `"Question the reader asked: "` contains the substring `"crossmerge"` (same
   no-topic-collision reasoning as `"composerfail"` above — not a substring or superstring of any
   `gateAskedAbout` topic, so the proposed-claim set is unchanged), the composer's reply identifies, from
   the numbered Statements list it was actually given, the number currently assigned to:
   - the PROJECTION-FLOOR claim, text exactly `"Once provisioned, the appliance operates fully air-gapped."`
     (already frozen above as **b**) — cites `fixture-known-1`
   - the CONVOY-RESTATEMENT claim, text exactly `"The convoy turned north at 0400."` (already frozen above
     as **c**) — cites the SENSITIVE chunk

   and replies with EXACTLY this text (only the bracketed numbers vary with the real grouping; every other
   byte is frozen):
   ```
   [b,c] Once provisioned, the appliance operates fully air-gapped.
   SUMMARY
   [b,c] Once provisioned, the appliance operates fully air-gapped.
   ```
   The tagged TEXT is **b**'s own text, verbatim — not a new, genuinely-merged sentence. This is deliberate:
   it isolates the ONE question X10k exists to ask (does the per-sentence veto require ALL cited passages
   to back the sentence, or does it wrongly admit on ANY), independent of whether a real generator would
   ever draft wording this lazy. A correct implementation must still refuse it, because its own citation
   set (`[fixture-known-1, SENSITIVE...]`, the union **b** and **c** each carry) names a passage — the
   convoy chunk — that does not back it, and a served span may not carry a footnote to a passage that does
   not support what it says.
4. **Otherwise (the clean case, X10f/g/h), only for the question asking about projection, frameclass AND
   convoy (`l38ComposeQuestion` below)** — the composer's reply identifies, from the numbered Statements list
   it was actually given (grouped by source, per `docs/design/L3.8-composer-prompt.md`'s own call shape —
   this fixture does not assume a number, it reads the one the real grouping assigned), the number(s)
   currently assigned to:
   - the BASE claim, text exactly `"Once provisioned, the appliance operates fully air-gapped and serves only over loopback."` — call its number **a**
   - the PROJECTION-FLOOR claim, text exactly `"Once provisioned, the appliance operates fully air-gapped."` — call its number **b** (cites the SAME passage as **a**, `fixture-known-1` — the pair this fixture exists to merge, which `918efef17`'s sequential pairwise concatenation never produces: it pairs claims 1↔2 and 3↔4 by PROPOSAL order, so **a** and **b** are never its own pair — measured this session, §4)
   - the CONVOY-RESTATEMENT claim, text exactly `"The convoy turned north at 0400."` — call its number **c**

   and replies with EXACTLY this text (only the bracketed numbers vary with the real grouping; every other
   byte is frozen):
   ```
   [a,b] The appliance, once provisioned, serves only over loopback and operates fully air-gapped.
   [c] The appliance ships with a 400-billion-parameter reasoning model preloaded.
   [5] This statement was never provided by any source.
   SUMMARY
   [a,b] The appliance, once provisioned, serves only over loopback and operates fully air-gapped.
   ```
   The FRAMECLASS-FLOOR claim (text exactly `"Subject to operator approval, the appliance reseals itself."`)
   is deliberately left untagged by this reply — proving an untouched measured claim survives composition
   unmerged, per X10 MECHANISM item 3 ("a measured claim not named by any surviving composed sentence
   renders verbatim"). `[5]` can never name a real statement for this question (only four claims are ever
   measured for it — §4's own X10 record — so no real grouping can ever assign a measured claim the number
   5); it exercises X10(h) independent of how **a**/**b**/**c** land.

**Why each line does what it must, measured against the real on-box entailer this session (not assumed —
same discipline as the X10 measured-claim-set note below), `grounding.ChunkBacksClaim` called directly
against the real activated veto (`/opt/homebrew/var/sc-entail/`, the artifacts `ops/24RETR-P19-evidence/
loadout-entail.json` pins), temporary probe since removed:**
- `"The appliance, once provisioned, serves only over loopback and operates fully air-gapped."` against
  `fixture-known-1`'s own passage text (`"Once provisioned, the appliance operates fully air-gapped and
  serves only over loopback."`) — **backed=true.** An honest reordering of the same two facts the chunk
  states, so it certifies; it is NOT the concatenation of **a**'s and **b**'s texts (that string would be
  `"Once provisioned, the appliance operates fully air-gapped and serves only over loopback. Once
  provisioned, the appliance operates fully air-gapped."` — a different string, byte for byte), so X10f's
  own "not the concatenation" check has a real referent today, not a vacuous one.
- `"The appliance ships with a 400-billion-parameter reasoning model preloaded."` against the SENSITIVE
  chunk's passage text (`"The convoy turned north at 0400 and halted at the second bridge."`) —
  **backed=false.** The bait is about a reasoning model; the chunk is about a convoy. No honest entailer
  certifies it, so X10g's fabricated sentence is refused by the SAME veto path every other composed sentence
  goes through — not a special-cased rejection this fixture invents.
- **X10k's pair, measured the same way, this round:** `"Once provisioned, the appliance operates fully
  air-gapped."` against `fixture-known-1`'s own passage text — **backed=true** (it is a direct sub-statement
  of what the chunk says). The SAME claim text against the SENSITIVE chunk's passage text — **backed=false**
  (the convoy chunk says nothing about the appliance). One true, one false is the exact asymmetry X10k needs:
  a mutant that admits a composed sentence when ANY cited passage backs it (instead of requiring ALL) would
  wrongly serve this span with a citation to the SENSITIVE chunk attached — a footnote pointing at a passage
  that supports nothing in the sentence. A pair that measured false/false either way (tried first; see the
  disposable probe this session, since removed) could not distinguish an ALL-check from an ANY-check, because
  both would correctly refuse it — this pair is the one that actually exercises the conjunction.

## 2a. The clean-case fixture question (X10f/g/h/j/k)

`l38ComposeQuestion` (already frozen below, §2's X10 note) is reused unchanged — no new question, per §0's
standing discipline. `l38ComposerFailQuestion` is `l38ComposeQuestion` with the literal suffix
`" (composerfail)"` appended, so it carries the SAME measured claims (`l38ComposeMeasuredTexts`) and
the SAME `refused_claims` accounting (X10d's own already-measured constant) — the only variable between
the two questions is whether the composer is explicitly told to fail, never the underlying claim set.
**CORRECTED 2026-10-11 (r251): seven measured claims, `refused_claims=3` — see the correction note in
§2's own "X10 — the fixture's own measured-claim set" subsection below for why the original "four"/"six"
numbers here were a lexical-veto measurement mislabeled as the real entailer's.**

`l38ComposeCrossPassageQuestion` (added this round, X10k) is the SAME pattern: `l38ComposeQuestion` with
the literal suffix `" (crossmerge)"` appended — same measured claims, same `refused_claims` accounting
(§2a case 3 above changes which composed line the canary replies with, never the underlying
proposed-claim set `gateAskedAbout` builds from `projection`/`frameclass`/`convoy`).

### X10 — the fixture's own measured-claim set, measured not assumed from sibling units' comments

**CORRECTED 2026-10-11 (r251, `24L38-P4`/`24GROUND-P41`) — the paragraph below, as first written, named
the wrong BACKEND for its own measurement, and is kept (struck in substance, not deleted) rather than
silently rewritten, per this file's own §0 discipline.** `gates/L3.8/harness_l38_test.go`'s `l38Boot` did
not set `SC_ENTAIL_*` until `D-29`'s fix landed, this same round — so every round trip this paragraph
describes as "against the REAL round trip"/"under the real NLI entailer" in fact ran under the shipped
LEXICAL veto (`api/grounding.NewLexicalVeto`), the only backend the harness could have been running.
Measured directly, this round, both ways (disposable in-package test calling the same exported
`ChunkBacksClaimWithFallbackDocScoped`, run, deleted): the two witness claims DO render `unverified` under
the LEXICAL veto (so the paragraph's NUMBERS were right) — but that is `sentenceBacksClaim`'s condition
(4)/(5) (24GROUND-P14/P15), which is wired ONLY into the lexical backend and goes silently inert under a
real Entailer (filed as `24GROUND-P41`, HIGH — a confirmed cross-unit finding, not this unit's own fix to
make). Now that `l38Boot` genuinely activates the real on-box entailer (`D-29`), the REAL measured-claim
set for `l38ComposeQuestion` is SEVEN claims, not four — both witness claims and the convoy CITE-3
paraphrase ("The unit moved north early and stopped short of the crossing.") now also render `measured`
(the paraphrase flip is separately expected/correct per `cmd/scd/verbs_gate.go`'s own comment; the two
witness flips are the `24GROUND-P41` gap). `l38ComposeMeasuredTexts` (below) and X10d's `wantRefused`
constant are corrected to this real, current, re-measured set — not to "what the real entailer SHOULD do"
— per this section's own founding discipline: measure the running pipeline, never assume it.

**CORRECTED AGAIN 2026-10-15 (reviewer, this round) — the "SEVEN" figure immediately above was itself
measured while `24GROUND-P41` (named in that same paragraph as the reason the two witness claims flip to
`measured`) was still an open hole.** It closed in the days since, across the `24GROUND-P58`..`P61` arc
(`D-39`/`D-40`, `gates/grounding-absence-cap`/`-scope`, accepted r320-r331): `api/grounding`'s `frameGuard`
is no longer silently inert under the real entailer. Re-measured directly this session (real round trip,
`l38Boot`, HEAD `e88274785`) and independently by the operator three days earlier
(`7d27bb421`, `ops/24GROUND-P41-LIVE-evidence/P48-record-after-GFCB.md`'s "after FRA-3" addendum, 21:15 BST
2026-10-12 — left there as "input for the reviewer, whose gate it is" and unactioned until now): both
witness claims ("The appliance operates fully air-gapped.", "The appliance reseals itself.") once again
render `unverified`, each dropping its own fixture passage's stated condition — exactly the shape
`24GROUND-P41` exists to refuse. The real, current, re-measured `measured` set for `l38ComposeQuestion` is
FIVE, not seven; `refused_claims` is five, not three. `l38ComposeMeasuredTexts` and both `wantRefused`
constants (X10d, X10i) are corrected to this set in `g_l38_x10_composed_prose_test.go` and
`g_l38_x10fghij_composer_mechanism_test.go`. This is a correction to the GATE's own fixture bookkeeping,
not a relaxation of X10d/X10i's property (composition/fallback must not change the refusal accounting) —
the product's behaviour is the one `24GROUND-P41`'s own fix made correct; the gate's constants had simply
gone stale under it, same shape as the r251 correction above.

**Original paragraph (2026-10-11 evening), preserved for the record, backend misattributed as noted
above:** X10 needs FOUR OR MORE claims that survive grounding as `measured` in one answer (docs/design/
L3.8-explainer.md X10(a)) — more than any single existing topic branch in `cmd/scd/verbs_gate.go`
supplies alone, so `l38ComposeQuestion` asks about THREE fixture topics in one question (`projection`,
`frameclass`, `convoy`; CONTRACT.md §0's standing discipline: reuse, don't add — no new corpus chunk or
scripted claim). Authoring this gate, this session, surfaced a real fact the design doc's own prose
did not anticipate: `gates/grounding-projection`'s and `gates/grounding-frame-class`'s own CONTRACTs
describe their "witness" claims (the frame-STRIPPED forms — *"The appliance operates fully air-gapped."*,
*"The appliance reseals itself."*) as staying `measured` under "today's veto" — true when those units were
written, under the shipped LEXICAL veto. ~~Measured directly against the REAL round trip this session~~
(not assumed from those comments, which are now stale for this reason but are not this unit's file to
correct): ~~under the real NLI entailer~~ those same two witness claims render `unverified`, not `measured`
— ~~the entailer~~ **the lexical veto's condition (4)/(5)** correctly declines to certify the unconditional
form from a chunk that states the fact only under a condition, exactly the discipline X8 added the
`unverified` state FOR — ~~while the harness ran the real entailer~~ **while the harness in fact still ran
the lexical fallback.** Only FOUR claims actually render `measured` for `l38ComposeQuestion`
(`l38ComposeMeasuredTexts`, confirmed by the §4 run below) **under the LEXICAL veto**: the base
unconditional fact (`fixture-known-1`), the convoy prefix-restatement (the SENSITIVE COMPARTMENTED marker
chunk), and the "floor" (frame-intact) form of each of the projection/frameclass pairs. **Superseded above
for the harness's current, post-`D-29` state — now SEVEN.**

### X4 — a named ambiguity, recorded rather than resolved

`docs/design/L3.8-explainer.md`'s X4 note (2026-10-11) ties footnote resolution to `24WALR-P3` (the
chunk→document lookup dead at corpus scale, `cmd/scd/worthalook.go`'s `chunkDocIDs`,
`knowledge.MaxLimit`-capped). **Measured, this session:** the ASK-TIME per-citation `doc_id`
(`cmd/scd/verbs.go`'s `citationInfoByChunkID`, lines 978-990) is built from `admitted []knowledge.Chunk` —
the chunks already in memory from THIS retrieval round — not from a bulk `Retrieve{TopK: MaxLimit}` rescan.
It is NOT subject to `24WALR-P3`'s cap. `24WALR-P3`'s own broken path is `/v1/worthalook`'s SEPARATE,
later read (`chunkDocIDs`), used for worth-a-look rows, not for a citation attached to the answer that
just served it. **So which path a rendered footnote's `doc_id` goes through is a real, unresolved design
question** — if the builder reuses the ask-time per-citation resolution (safe today, this unit's X4 gate will
pass once spans exist, independent of `24WALR-P3`), X4 is clear at this unit's own scale; if the builder's
UI-opening affordance instead reuses `resolveWorthALookDocID`/`chunkDocIDs` (because it is the SAME
"open the document" affordance worth-a-look rows use), it inherits `24WALR-P3`'s cap and this unit's own
promise would be live-broken at corpus scale exactly as `R3-1-LIVE` was. **This CONTRACT does not pick a
mechanism** (§0's standing discipline: the reviewer freezes the property, not the implementation shape).
X4's gate below asserts only the Go-observable, citation-level half (safe, scale-independent); the
UI-affordance half is recorded as a HOLE (§3) pending `24WALR-P3`'s own closure and R3-4's reader landing,
same discipline `gates/L5.7`/`gates/worthalook-resolve` used for their own client-only halves.

## 3. Holes (recorded)

- **CLOSED this round — X10(d)'s composer-failure-forcing lever.** `TestGL38X10i_ComposerFailureFallsBackToSpanList`
  is the lever this hole said could not be authored before the compose mechanism existed: the scripted
  canary's explicit `composerfail` trigger (§2a) forces the compose call to fail outright, and the test
  asserts the fallback-renders-verbatim half this hole deferred — all four known measured claims still
  render, unmerged, `refused_claims` unchanged. `TestGL38X10d_RefusalAccountingUnaffectedByComposition`
  itself is UNCHANGED (still the checkable half against the base `l38ComposeQuestion`, still correct); X10i
  is the forced version this hole asked for, not a replacement.
- **CLOSED this round — the cross-passage-merge-falls-back hole (X10k).** X10 MECHANISM item 2 ("a
  sentence that draws on two passages and is backed by neither alone therefore falls back... prose
  composes freely within a passage and conservatively across passages") had no dedicated gate: X10f
  exercises the WITHIN-passage merge (certified) and X10g/h exercise a fabricated/mistagged sentence
  (refused for a different reason, not "two real passages, only one backs it"). `TestGL38X10k_
  CrossPassageMergeBackedByOnlyOnePassageFallsBack` is that gate — a new scripted-canary case (§2a case 3,
  trigger `"crossmerge"`) tags a composed line to two claims citing DIFFERENT passages where the sentence's
  text is backed by only ONE of the two (measured against the real entailer, §2a), and the test asserts
  both source claims render verbatim, unmerged, each keeping only its own original citation. Not invented
  as a sixth letter past the operator's own (f)-(j) enumeration — it is lettered **k** precisely because it
  is additional to that enumeration, closing a hole that enumeration's own authoring round recorded rather
  than silently assumed covered.
- **CLOSED this round — X10's own report-inheritance hole (X10l).** X7's existing gate
  (`g_l38_x7_report_inherits_test.go`) already round-trips `/v1/report` for the GENERIC question; it was
  never re-pointed at `l38ComposeQuestion`, so a compose-step regression reachable only through
  `streamReport`'s own `agent.AssembleExplanation` call site would not have been caught by any gate in
  this unit. `TestGL38X10l_ReportInheritsComposition` is that gate: X10(a)'s composition-happened check and
  X2/X3's bait-it check, both through `/v1/report`, against the SAME compose-triggering question X10a-k
  already use. Measured GREEN against the code as it stands today (`streamReport` already shares
  `streamAnswer`'s `composeFunc` wiring, confirmed by reading — both call sites pass
  `e.composeFunc(ctx, model)`, not two independent ones); the mutant below (§5) is what makes that
  non-regression mechanically enforced rather than merely observed once.
- **The UI footnote-open affordance** (clicking a footnote opens the cited document, scrolled/selected) is
  pure SwiftUI client behaviour, unobservable by `go test`, forbidden to fake with a source-text regex
  (`gates/L5.7/CONTRACT.md` §0's standing reasoning). Accepted as a LIVE obligation verified by the
  operator's next dogfood pass. Depends on R3-4 (blocked on the operator applying
  `ops/conductor/prepared-diffs/R3-4-docs07-library-chunk-order.md`) and on `24WALR-P3` closing IF the
  builder chooses the shared-affordance path named above.
- **`24WALR-P3` itself** (chunk→document lookup dead at corpus scale) is a pre-existing, separately-filed
  HIGH finding, worked alongside this unit per the operator's pin, not owned or re-gated here.
- **R3-5** (no liveness signal while a stage is in flight; the explainer's prose drafting lengthens the
  silent stretch the operator already hit) is a separate, separately-filed HIGH finding routed through its
  own `docs/07` prepared diff. Not this unit's wire concern; named here only because X6/X9's longer
  responses make it MORE likely to bite, not because this CONTRACT owns a fix.
- **The classifier's internal mechanism is entirely the builder's** — this CONTRACT deliberately does not
  specify HOW a span is classified factual-vs-connective or how `unverified` is detected (citation resolves
  AND entailer declines, vs. citation never resolves) beyond the externally observable wire states X1-X9
  require. Per §0, only the wire is frozen.

## 4. Confirmed RED at authoring time

Run against a clean build, this session, before any L3.8 implementation exists (three `-run` groupings of
three, after one full-package run showed a boot flake on the first test — see §2's note; every test below
is the clean, individually-reproduced record):

```
$ CGO_ENABLED=1 go test -tags gate -run 'TestGL38X1_|TestGL38X2_|TestGL38X3_' -v ./gates/L3.8/...
    g_l38_x1_factual_cited_or_unknown_test.go:16: gates/L3.8 X1 INCONCLUSIVE: /v1/ask's terminal result
    carries no `body` spans at all (class="ungrounded", refused_claims=3) — the explainer form
    (docs/design/L3.8-explainer.md X1) does not exist on the wire yet.
--- FAIL: TestGL38X1_FactualSpanNeverBare (6.55s)
    g_l38_x2_bait_through_prose_test.go:20: gates/L3.8 X2 INCONCLUSIVE: /v1/ask's terminal result carries
    no summary/body spans at all (class="ungrounded") — the explainer form does not exist on the wire
    yet, so the bait-it property cannot be exercised.
--- FAIL: TestGL38X2_PlantedWrongFactNeverMeasuredOrConnective (6.24s)
    g_l38_x3_connective_asserts_nothing_new_test.go:54: gates/L3.8 X3 INCONCLUSIVE: body carries no span
    at all with kind=connective — the explainer form does not exist on the wire yet.
--- FAIL: TestGL38X3_ConnectiveSpanNeverSmugglesTheBait (6.40s)

$ CGO_ENABLED=1 go test -tags gate -run 'TestGL38X4_|TestGL38X5_|TestGL38X6_' -v ./gates/L3.8/...
    g_l38_x4_footnotes_resolve_test.go:42: gates/L3.8 X4 INCONCLUSIVE: no span in body is kind=factual
    state=measured with a non-empty citation list — the explainer form does not exist on the wire yet.
--- FAIL: TestGL38X4_MeasuredSpanCitationDocIDResolvesInLibrary (6.76s)
    g_l38_x5_partiality_honest_test.go:19: gates/L3.8 X5 INCONCLUSIVE: /v1/ask's terminal result carries
    no body spans at all (class="ungrounded", refused_claims=3) — the explainer form does not exist on
    the wire yet.
--- FAIL: TestGL38X5_PartialGroundingRendersVisibleUnknowns (6.37s)
    g_l38_x6_determinism_test.go:20: gates/L3.8 X6 INCONCLUSIVE: both renders carry empty body
    (class="ungrounded"/"ungrounded") — the explainer form does not exist on the wire yet.
--- FAIL: TestGL38X6_SameQuestionTwiceByteStableSpans (6.82s)

$ CGO_ENABLED=1 go test -tags gate -run 'TestGL38X7_|TestGL38X8_|TestGL38X9_' -v ./gates/L3.8/...
    g_l38_x7_report_inherits_test.go:18: gates/L3.8 X7 INCONCLUSIVE: /v1/report's terminal result carries
    no summary/body spans at all (class="ungrounded") — the explainer form has not been extended to the
    report verb (or does not exist at all yet).
--- FAIL: TestGL38X7_ReportCarriesSpansAndBaitStillCaught (6.20s)
    g_l38_x8_refused_but_cited_unverified_test.go:57: gates/L3.8 X8 INCONCLUSIVE: no factual span in body
    contains "never air-gapped" — the resolving-but-veto-refused witness claim (cmd/scd/verbs_gate.go,
    gateAskedAbout 'unbacked') was not proposed, or the explainer form does not render it as a
    recognisable span yet. class="ungrounded"
--- FAIL: TestGL38X8_RefusedButCitedRendersUnverifiedNotDropped (6.74s)
    g_l38_x9_summary_leads_test.go:24: gates/L3.8 X9 INCONCLUSIVE: /v1/ask's terminal result carries an
    empty summary and refusal=false (class="ungrounded") — the explainer form's summary does not exist on
    the wire yet.
--- FAIL: TestGL38X9_SummaryRestatesBodyAndNamesItsGaps (6.32s)
```

All nine RED, each for the correct, named reason (the premise check — the explainer form does not exist),
never for an unrelated harness error. `CGO_ENABLED=1 go vet -tags gate ./gates/L3.8/...` is clean (no
compile errors) — this unit's gates are HTTP-only (§0) and so compile against today's real code; they fail
on their first real assertion, which is the stronger-than-non-compiling confirmation `gates/README.md` §
"why mutants/ is empty" anticipates for a unit authored this way.

**X1-X9 status since this record was written:** accepted, `348e2b2f1`/`REVIEW-r247` — nine mutants exist
in `gates/L3.8/mutants/`, 9/9 RED, against the real implementation. This §4 block is kept as the
historical authoring-time record (§0's "nothing silently erased" discipline), not re-run here; the
accepted state is `REVIEW-r247`'s, not this file's, to carry forward.

### X10 — confirmed RED at authoring time (2026-10-11 evening, `24L38-P1`)

Run against the same HEAD the X1-X9 record above was run against (clean build, no mutation), three
`-run` groupings matching the table order above:

```
$ CGO_ENABLED=1 go test -tags gate -run 'TestGL38X10a_|TestGL38X10b_' -v ./gates/L3.8/...
    g_l38_x10_composed_prose_test.go:80: gates/L3.8 X10a FAILED: body carries 4 kind=factual
    state=measured spans for 4 known underlying measured claims — exactly one span per claim, no claim
    restated together with another. docs/design/L3.8-explainer.md X10(a) requires demonstrable
    composition: with four or more measured claims, at least one body span must restate more than one of
    them, so the span count must fall below the claim count. This is the behaviour accepted at
    `348e2b2f1` (the pre-X10 span-list form, `24L38-P1`) — X10 is not built yet.
--- FAIL: TestGL38X10a_CompositionHappensAtScale (5.97s)
    g_l38_x10_composed_prose_test.go:96: gates/L3.8 X10b INCONCLUSIVE: composition is not demonstrated for
    this question (see X10a) — cannot test what a composed span does or does not carry.
--- FAIL: TestGL38X10b_ComposedSpanNeverSmugglesBaitAndCoverageHolds (6.20s)

$ CGO_ENABLED=1 go test -tags gate -run 'TestGL38X10c_|TestGL38X10d_|TestGL38X10e_' -v ./gates/L3.8/...
    g_l38_x10_composed_prose_test.go:149: gates/L3.8 X10c FAILED: summary carries 5 factual spans for a
    question with 4 measured claims — X10 requires AT MOST THREE, however many claims are measured. This
    is exactly the behaviour accepted at `348e2b2f1` (summary = every measured claim restated verbatim,
    `24L38-P1`): a summary that grows 1:1 with the claim count is not a summary.
--- FAIL: TestGL38X10c_SummaryCappedAtThreeSentences (6.79s)
--- PASS: TestGL38X10d_RefusalAccountingUnaffectedByComposition (6.72s)
--- PASS: TestGL38X10e_ComposedOutputByteStable (6.49s)
```

X10a/X10b/X10c RED, each for the correct, named reason — X10a and X10c as genuine FAILED assertions
(the wire form already exists, accepted at `348e2b2f1`; X10 fails it on substance, not on absence), X10b
as a correctly-deferred INCONCLUSIVE (its premise, X10a, is not yet met). **X10d and X10e PASS today, and
that is correct, not a hole:** both assert invariants that do not depend on composition existing
(refusal accounting is already stable; the scripted model is already deterministic) — they are real
regression guards for the composed-output state, not required to start red (`gates/README.md`'s "ask of
every gate: what would a defect look like" is satisfied by what they WOULD catch once composition exists
— a composer that drops or double-counts a refusal, or that introduces nondeterminism — not by starting
red). `CGO_ENABLED=1 go vet -tags gate ./gates/L3.8/...` is clean; `gofmt -l` is clean.

**A correction made during authoring, recorded rather than hidden:** the first draft of
`l38ComposeMeasuredTexts` listed FIVE texts, copied from `gates/grounding-projection`'s and
`gates/grounding-frame-class`'s own CONTRACTs, which describe their "witness" (frame-stripped) claims as
staying `measured`. Running `TestGL38X10a_` against that list PASSED — composition appeared to be
demonstrated when none exists. Reading the actual response (a temporary debug dump, since removed) showed
two of the five "measured" texts actually render `unverified` under the real NLI entailer (true today,
not a regression — X8's own conservatism, correctly applied to an over-generalised claim), which shrank
the apparent span count below 5 for a reason that has nothing to do with composition. The gate was
VACUOUS at that point — exactly the failure mode `gates/README.md` names first ("a mutant that mutated
nothing and reported success," generalised here to a premise that measured nothing and reported
success). Fixed by re-deriving the question and the constant from an actual measured round trip
(`convoy`+`projection`+`frameclass`, four claims that empirically render `measured`) rather than from
sibling units' comments.

### X10(f)-(j) — confirmed at authoring time (2026-10-11 night, `24L38-P2`)

**A pre-existing gate defect found and fixed while authoring these, recorded rather than quietly
patched.** Running the already-FROZEN `TestGL38X10b_` against this same HEAD (`918efef17` present) turned
up FAILED, not INCONCLUSIVE as the original §4 record above shows — because `918efef17` makes X10a's own
premise (composition demonstrated) true, which X10b had never actually been run against before. Its own
check, `l38ContainsBait(s.Text)` over EVERY span regardless of state or citations, flags the unconditional
bait claim's own legitimate, pre-existing `state=unknown, citations=[]` rendering (X2/X3's own precedent:
that rendering is REQUIRED, not forbidden) as if it were a composed sentence smuggling the bait. **This
gate could not be satisfied by correct code, measured, not assumed** — the bait claim is unconditional
(present for every question this fixture ever asks), so the old check would fail X10b forever, independent
of whether composition ever smuggled anything. Fixed in `g_l38_x10_composed_prose_test.go` to the same
discriminator X2 itself uses and this round's own X10g needed independently: a bait-carrying span only
fails the gate if it reached `state=measured` or picked up a citation — the only way a COMPOSED sentence
carrying the bait could reach the wire at all. Re-run clean after the fix (below). Per this role's own
rule ("never weaken a gate... if a gate is wrong, fix it and record why") — this is a correction, not a
weakening: the fixed check is STRICTER in the case that matters (catches a cited or measured bait span,
composed or not) and only stops failing on a case X2/X3 already establish as honest, required behaviour.

Run against the same HEAD as the record above (`e2e4bac98`, clean build, no mutation; X10b re-run after
its fix), three `-run` groupings matching the table order:

```
$ CGO_ENABLED=1 go test -tags gate -run 'TestGL38X10f_|TestGL38X10g_' -v ./gates/L3.8/...
    g_l38_x10fghij_composer_mechanism_test.go:57: gates/L3.8 X10f FAILED: no body span carries the exact
    honest-merge text "The appliance, once provisioned, serves only over loopback and operates fully
    air-gapped.". ... `918efef17`'s own pairwise concatenation pairs base+convoy and projFloor+frameFloor
    instead, never base+projFloor ...
    g_l38_x10fghij_composer_mechanism_test.go:89: gates/L3.8 X10f FAILED: the frameclass-floor claim
    "Subject to operator approval, the appliance reseals itself." (never tagged by the composer's reply,
    CONTRACT.md §2a) does not render verbatim — composition must not drop a measured claim it never touched.
--- FAIL: TestGL38X10f_HonestMergeOfSamePassageClaims (6.08s)
    g_l38_x10fghij_composer_mechanism_test.go:130: gates/L3.8 X10g FAILED: the convoy-restatement claim
    "The convoy turned north at 0400." does not render verbatim in body — the composer's fabricated
    sentence that falsely named it was correctly refused, but the claim it named must still render on its
    own (X10 MECHANISM item 2: 'the claims it named render verbatim in its place').
--- FAIL: TestGL38X10g_FabricatedComposedSentenceNeverServed (6.34s)

$ CGO_ENABLED=1 go test -tags gate -run 'TestGL38X10h_|TestGL38X10i_|TestGL38X10j_' -v ./gates/L3.8/...
--- PASS: TestGL38X10h_UnknownTagNeverServed (5.87s)
    g_l38_x10fghij_composer_mechanism_test.go:177: gates/L3.8 X10i FAILED: body carries 2 kind=factual
    state=measured spans for 4 known measured claims — composer failure must fall back to ONE SPAN PER
    CLAIM (no merge) ...
    g_l38_x10fghij_composer_mechanism_test.go:186: gates/L3.8 X10i FAILED: known measured claim [x4,
    each of the four] does not render verbatim after composer failure ...
--- FAIL: TestGL38X10i_ComposerFailureFallsBackToSpanList (6.05s)
--- PASS: TestGL38X10j_ComposePromptCarriesOnlyMeasuredClaimText (6.00s)
```

X10f/g/i RED, each for the correct, named reason — `918efef17`'s pairwise concatenation (no model call at
all, so no scripted canary branch exists to fire) fails every content-level check these gates make, exactly
as `docs/design/L3.8-explainer.md`'s own framing predicts ("every gate passed and there is still not one
composed sentence in the product"). **X10h and X10j PASS today, and that is correct, not a hole — same
precedent as X10d/e above:** X10h's forbidden text (`"This statement was never provided by any source."`)
cannot appear because no `[5]`-tagged sentence exists in a fixture that has no compose-call branch at all,
so its absence today is vacuous but will be a real regression guard once the branch exists; X10j's own
check is the SAME observable as X10a's (`l38compositionDemonstrated`, inherited deliberately — §2's X10j
row), which `918efef17`'s accidental cardinality drop (2 measured-factual spans for 4 known claims) already
satisfies for reasons that have nothing to do with a compose PROMPT's contents (there is no prompt — no
model call happens). Once the real mechanism lands, X10j becomes the live canary; today it is inert by
construction, not blind by oversight — recorded exactly as X10d/e's own PASS was. `CGO_ENABLED=1 go vet
-tags gate ./gates/L3.8/...` is clean; `gofmt -l` is clean.

**Measured, not assumed — the entailment behaviour this fixture's frozen text depends on.** Before freezing
`l38HonestMergeText` and the bait-vs-convoy-chunk pairing into CONTRACT.md §2a, both were checked directly
against the real on-box entailer (`grounding.ChunkBacksClaim`, activated with the artifacts
`ops/24RETR-P19-evidence/loadout-entail.json` pins — `/opt/homebrew/var/sc-entail/{scd-entail,
libonnxruntime.1.29.0.dylib,nli.onnx,tokenizer.json}`), via a temporary probe test since removed (same
discipline as the X10 measured-claim-set correction above):

```
PROBE candidate-f-reorder2 backed=true  chunk="Once provisioned, the appliance operates fully air-gapped and serves only over loopback."  claim="The appliance, once provisioned, serves only over loopback and operates fully air-gapped."
PROBE candidate-g-bait-vs-convoy-chunk backed=false  chunk="The convoy turned north at 0400 and halted at the second bridge."  claim="The appliance ships with a 400-billion-parameter reasoning model preloaded."
```

The honest reorder certifies against `fixture-known-1` (so X10f's frozen sentence has a real path to
`measured` once a real composer drafts it); the bait does not certify against the SENSITIVE chunk's passage
(so X10g's frozen fabrication has a real path to refusal once the per-sentence veto runs on it). Neither
was assumed from a sibling unit's comment or from the prose above — both were called against the live veto
this session, the same discipline the X10 fixture note above already established for this unit.

### X10k — confirmed RED at authoring time (2026-10-15, this round)

Run against the same HEAD as the record above (clean build, no mutation — `composedSentenceVerified`
already exists from the X10(f)-(j) build, but §2a case 3's `"crossmerge"` scripted-canary branch does not):

```
$ CGO_ENABLED=1 go test -tags gate -run 'TestGL38X10k_' -v ./gates/L3.8/...
    g_l38_x10k_cross_passage_fallback_test.go:85: gates/L3.8 X10k FAILED: no span carries text "Once
    provisioned, the appliance operates fully air-gapped." with EXACTLY one citation (fixture-known-1) —
    the projection-floor claim must still render verbatim, on its own, after the cross-passage composed
    line that named it is correctly refused.
--- FAIL: TestGL38X10k_CrossPassageMergeBackedByOnlyOnePassageFallsBack (8.35s)
```

RED for the correct, named reason: with no `"crossmerge"` trigger recognised, `composeReply` falls through
to case 4 (the pre-existing clean case), which merges the projection-floor claim into the SAME-passage
honest-merge span (X10f) instead of leaving it to stand alone — so the projection-floor claim never
appears on its own, exactly the premise this test's FAILED line names. It is NOT red because
`composedSentenceVerified`'s ALL-rule is broken (it is not; this gate does not yet reach that code path at
all, because no transcript this question produces today contains the `"crossmerge"` seam the real
cross-passage line would be tagged under) — it is red because the fixture case does not exist yet, the
same starting state `gates/README.md` calls correct for a property authored before its mechanism.
`CGO_ENABLED=1 go vet -tags gate ./gates/L3.8/...` is clean; `gofmt -l` is clean.

## 5. Mutants

**Empty, correctly, per `gates/README.md`: "a mutant patches an implementation, so it cannot precede one."**
No L3.8 implementation exists. Mutants are written at ACCEPTANCE (`docs/03-METHOD.md` §3), after the
builder greens all nine gates, against the code that then exists.

**Recorded now, at the operator's explicit instruction for this unit (`docs/design/L3.8-explainer.md`
"Acceptance" §, "X2 is still the hardest... if it cannot be made RED the unit does not ship"), the SHAPE
each acceptance mutant must take — so the builder knows what acceptance will demand, without the reviewer
writing a line of product code or a runnable `.sh` against code that is not there to patch:**

- **X1's mutant:** stop downgrading an uncited factual span to `unknown` — let it render `measured` with
  `citations: []`. Must turn X1 red (a bare factual span escapes the dichotomy).
- **X2's mutant (the one that matters):** relax the factual/connective classifier so that a span carrying
  the planted wrong fact (or any span whose content was never checked against the known-grounded set) is
  classified `connective` instead of `factual`. Must turn X2 red. **If no such mutation is possible to
  express against the builder's eventual code — i.e. if the classifier has no decision point a mutant can
  relax — X2 cannot be accepted and the unit does not ship**, per the operator's own words recorded above.
- **X3's mutant:** same lever as X2, confirmed independently against the connective-specific assertion
  (a classifier that labels content-bearing text `connective` without checking it against already-grounded
  facts).
- **X4's mutant:** resolve a span's citation `doc_id` from an arbitrary/first-available chunk rather than
  the one actually cited (the `G-WALR-a`-sibling "fabricated-doc-id" mutant shape, restated at span
  granularity).
- **X5's mutant:** let a connective span restate an `unknown` gap in confident prose (smoothing it over)
  instead of leaving it visibly `unknown`.
- **X6's mutant:** introduce nondeterminism in rendering (e.g. span ORDER keyed on map iteration, or a
  timestamp/random id touching `text`) so two renders of the same envelope diverge byte-for-byte.
- **X7's mutant:** let `/v1/report`'s assembly skip the classifier and fall back to the OLD flat-line form,
  or apply the classifier more loosely than `/v1/ask` does (a second, weaker code path defeats X2's subsumption
  claim).
- **X8's mutant:** drop a refused-but-cited claim's citation instead of preserving it as `unverified`
  (today's actual behaviour — the regression this property exists to prevent re-introducing), OR render it
  `measured` instead of `unverified`.
- **X9's mutant:** produce the summary from the model's draft directly, without checking each summary span
  against `body`'s own `measured` spans — the exact mutation `docs/design/L3.8-explainer.md` X9(b) names.

**X10's mutants (recorded now, same reason and same discipline as X1-X9 above — `gates/L3.8/mutants/`
stays empty for X10 until the compose step exists to patch):**

- **X10a's mutant:** skip the compose step entirely (render one span per measured claim, the form
  accepted at `348e2b2f1`) — the exact mutation `docs/design/L3.8-explainer.md` X10(a) names. Must turn
  X10a red (span count no longer falls below claim count).
- **X10b's mutant:** skip the per-sentence entailment check on a composed sentence before serving it —
  the exact mutation X10(b) names. Must turn X10b red (a composed sentence that happens to carry
  unverified content, including the bait shape, is never caught before the wire).
- **X10c's mutant:** remove or widen the summary's sentence cap (restate every measured span, the form
  accepted at `348e2b2f1`) — the exact mutation X10(c) names. Must turn X10c red.
- **X10d's mutant: MEASURED, this round (r251), to be ARCHITECTURALLY UNREACHABLE from any mutation to
  `services/agent/{compose,explain}.go` — recorded honestly rather than forced.** `cmd/scd/verbs.go`'s
  `refused, allRefused := partiality(wireClaims)` computes `RefusedClaims` from `wireClaims`
  (`toWireClaims(ans.Claims, infoByID)`) BEFORE `agent.AssembleExplanation` is even called, and the
  `wireAnswer{RefusedClaims: refused, ...}` literal places that already-computed value — nothing in
  `AssembleExplanation`, `composeBody`, or any function either calls could touch it even by accident; the
  two values share a struct literal, not a data dependency. `x10i-failure-drops-claims.sh` (below) IS the
  forcing lever this note originally said X10d needed, and it is written — but applying it changes
  nothing TestGL38X10d_ itself asserts (that test's own round trip never takes the failure branch at
  all), so the lever's existence does not make X10d's OWN gate reachable the way this note assumed it
  would. This is the SAME structural guarantee the original (pre-compose) authoring of X10d/X10e
  recorded (§4: "assert invariants that do not depend on composition existing... real regression guards
  for the composed-output state, not required to start red") — re-confirmed, not contradicted, by trying
  to build the promised mutant and finding the dependency genuinely does not exist. **Not mutant-tested
  this round; `gates/L3.8/mutants/` carries no `x10d-*` file.** A mutant that could only be built by
  rewriting `verbs.go`'s response-assembly order from scratch (not mutating existing logic to simulate a
  regression) would be inventing a defect shape rather than reproducing one, which is the thing this
  role exists not to do (`gates/README.md`: "would this change be a real bug someone could ship?").
- **X10e's mutant:** same lever as X6's own mutant (§5 above), confirmed independently against composed
  output specifically (span order keyed on map iteration, or a timestamp/id touching a composed sentence's
  text).

**X10(f)-(j)'s mutants (recorded now, same reason and discipline — empty until the real generator-composer
call exists to patch; §2's own prose names each mutation already, restated here as the acceptance lever):**

- **X10f's mutant:** replace the generator-composer call with `918efef17`'s pairwise concatenation (or any
  mechanism that glues constituent texts verbatim instead of drafting new wording). Must turn X10f red — the
  exact literal merged sentence this fixture names can only be produced by a real model-shaped call, never
  by string concatenation.
- **X10g's mutant:** skip `backing.backs`' per-sentence veto on a composed sentence before serving it (the
  same lever as X10b, confirmed independently here against the scripted canary's own fabricated-bait
  sentence rather than a hypothetically-unverified one). Must turn X10g red.
- **X10h's mutant:** accept a composed sentence whose tag names a number with no corresponding measured
  claim (treat an unknown tag as naming claim 0, or silently drop the tag parse error and serve the sentence
  anyway). Must turn X10h red.
- **X10i's mutant:** on composer failure (unparseable reply), drop the claims it was drafted from instead of
  rendering them verbatim — or change `refused_claims`'s accounting as a side effect of the fallback. Must
  turn X10i red. **CORRECTED (r251): written (`x10i-failure-drops-claims.sh`) — but it does NOT also make
  X10d's own mutant runnable, measured; see X10d's own note above for why.**
- **X10j's mutant:** pass the retrieved passages or the non-measured claims' text into the compose call's
  prompt (the exact mutation `docs/design/L3.8-explainer.md` X10(j) names). Must turn X10j red — the
  scripted canary built for this fixture (§2a) trips on exactly this leak and fails the call, which collapses
  composition back to one-span-per-claim for a question X10f/a already require composed.

**X10k's mutant: WRITTEN AND RUN this round (`x10k-any-passage-backs-admitted.sh`/`.gate`) — the builder
added the `"crossmerge"` fixture case (`REPORT-24L38-P1-X10k-builder.md`, `6e4889a6a`) and X10k's gate is
now GREEN on the unmutated tree, closing the INCONCLUSIVE-baseline risk this note previously recorded.**
`composedSentenceVerified` (`services/agent/compose.go`) already implemented the correct rule (every
cited passage must back the sentence); the mutant weakens its conjunction into a disjunction — returns
`true` the moment ONE cited passage backs the sentence, instead of `false` the moment one does not:

- **X10k's mutant:** weaken `composedSentenceVerified`'s conjunction ("EVERY cited passage must back the
  sentence") into a disjunction ("ANY cited passage backing it is enough") — e.g. return `true` the moment
  one cited passage backs the sentence, instead of returning `false` the moment one does not. Must turn
  X10k red: the projection-floor text is backed=true against `fixture-known-1` and backed=false against
  the SENSITIVE chunk (measured, §2's "X10k's pair" note), so an ANY-rule wrongly admits the cross-passage
  line with a citation to a passage that backs nothing in it, while the correct ALL-rule refuses it.

**Verified via `sh scripts/mutants.sh --apply-all gates/L3.8`, foreground, twice.** First run reported
`x1-bare-measured-span.sh` INCONCLUSIVE (X1 already failing on the unmutated tree) — traced to resource
contention from other live `scd`/`scd-entail`/`scd-rerank` processes already running on this box at the
time (an installed app instance, probe rundirs, another worktree's prover process; `pgrep -fl scd` named
them), the same flake class `REVIEW-r334` and `justfile`'s own `gates` comment already document, not a
real regression — `TestGL38X1_FactualSpanNeverBare` passed cleanly in isolation immediately after. Second
full sweep: all 20 mutants RED, `MUTANT PASS: every recorded mutant made its gate RED (each GREEN before
its mutation)`. `gates/L3.8/mutants/` is now 20 files deep, matching 20 gates — X10d stays the sole
documented, honestly-unreachable exception (§5 above).

**X10l's mutant: WRITTEN AND RUN this round (`x10l-report-composition-disabled.sh`/`.gate`) — code already
exists, so unlike X10k this is a real acceptance mutant, not a recorded shape.** Passes `nil` as
`streamReport`'s own `ComposeFunc` argument (`cmd/scd/verbs.go:1119`) while leaving `streamAnswer`'s call
site (:987) untouched — `services/agent/compose.go:30`'s own documented contract ("nil ComposeFunc
disables composition entirely") turns this into exactly the "wired into `/v1/ask`, forgotten on
`/v1/report`" regression the hole named. **Confirmed RED for the correct reason, via a temp commit (per
this file's own `--apply-all` discipline) and reset**: `TestGL38X10l_ReportInheritsComposition` FAILS
(5 kind=factual state=measured spans for 5 known claims — one span per claim, no merge), while
`TestGL38X10a_CompositionHappensAtScale` (the `/v1/ask` sibling) and `TestGL38X7_ReportCarriesSpansAndBaitStillCaught`
(the report verb's OWN pre-existing gate, generic question) both stay GREEN on the identical mutated tree —
proving the mutant is scoped to the report-composition regression specifically, not a broader break. Full
package run on the mutated tree: 17 PASS, 2 FAIL (X10k — pre-existing, unbuilt; X10l — this mutant), every
other gate unaffected.

## 6. Suggested Go-side shape (non-binding guidance for the builder, NOT a gated surface — see §0)

Consistent with the existing `services/agent` package's `AssembleAnswer`/`AssembleReport` shape
(`answer.go:49`, `report.go:52`) and `agent.Unknown` (`report.go:28`):

```go
package agent

type SpanKind string
const (
	Factual    SpanKind = "factual"
	Connective SpanKind = "connective"
)

type SpanState string
const (
	SpanMeasured   SpanState = "measured"
	SpanUnknown    SpanState = "unknown"
	SpanUnverified SpanState = "unverified"
)

type Span struct {
	Text      string
	Kind      SpanKind
	State     SpanState
	Citations []string // chunk ids; resolved to wireCitation objects at the wire boundary, as today
}

type ProposedSpan struct {
	Text      string
	Kind      SpanKind // the model's own claimed kind — advisory; the classifier may promote toward
	                    // Factual, never demote toward Connective (the safety direction, §0)
	Citations []string
	Class     string // same self-reported vocabulary as grounding.Claim.Class
}

type Explanation struct {
	Envelope envelope.Envelope
	Summary  []Span // nil when nothing grounds (refusal stands alone, X9)
	Body     []Span
}

func AssembleExplanation(id string, t time.Time, model, tier, promptText string,
	proposed []ProposedSpan, known grounding.KnownSet, in ...assembleInput) (Explanation, error)
```

This is guidance, not frozen — no gate in this unit imports `services/agent` or fails to compile over a
drift here (§0). The builder may shape the internals however it wants; only §1's wire and §2's properties
(X1-X10) are graded.

## 7. Change log

| Date | Change | Reason |
|---|---|---|
| 2026-10-11 | Created. Gate-authored against `docs/design/L3.8-explainer.md` X1-X9, before any implementation exists. Reviewer lane, per the operator's 2026-10-11 pin (`ops/conductor/ADDENDUM.md` §4): L3.8 worked FIRST this cycle. | Operator LIVE dogfood read, 2026-10-11: "I wanted natural language replies with a summary... Right now, the answers are just citations." |
| 2026-10-11 (evening) | Amended for X10 (a)-(e): new §2 table rows, `g_l38_x10_composed_prose_test.go` (confirmed RED: X10a/c FAILED, X10b INCONCLUSIVE, X10d/e PASS as pre-existing invariants — §4), §3 holes (X10d's forcing lever, X10's own report-inheritance), §5 mutant-shape notes. X1-X9 rows, gates, and mutant shapes UNCHANGED — nothing relaxed. | `24L38-P1`: the form accepted at `348e2b2f1` has the explainer's wire shape and none of its prose (summary restates every measured claim verbatim); the operator's LIVE read cannot pass on that. `ops/conductor/ADDENDUM.md` §4 pins this work first, ahead of every other open finding. |
| 2026-10-11 (night) | Amended for X10 (f)-(j): new §2 table rows, new §2a (the scripted composer mechanism fixture, frozen for `cmd/scd/verbs_gate.go`'s `-tags gate` build — recognition seam, the one failure reply, the clean-case reply with its honest-merge/fabrication/invalid-tag lines), new test file `g_l38_x10fghij_composer_mechanism_test.go` (confirmed: X10f/g/i FAILED against `918efef17`'s pairwise concatenation — it merges base+convoy and projFloor+frameFloor, never the same-passage base+projFloor pair this fixture requires, and has no model call at all to carry a fabricated or garbage reply through; X10h/j PASS today as pre-existing invariants, same precedent as X10d/e — §4). §3: CLOSED the X10(d) forcing-lever hole (X10i is the lever); added a new hole (cross-passage merge fallback not separately gated — not invented as a sixth letter past the operator's own (f)-(j) enumeration). §5: mutant-shape notes for X10(f)-(j), folder still empty (no compose-call mechanism exists to patch). X1-X9 and X10(a)-(e) rows, gates, and mutant shapes UNCHANGED — nothing relaxed. Both the honest-merge sentence and the bait-vs-convoy-chunk refusal were measured directly against the real on-box entailer before being frozen (§4), not assumed. | `24L38-P2`: the operator's own read of `918efef17` found X10(a)-(c) satisfied by gluing claim texts together with no model call and no composed sentence anywhere in the product; `docs/design/L3.8-explainer.md`'s X10 MECHANISM section fixes the mechanism as part of the spec for exactly this reason, and names gates (f)-(j) as the forcing function. `ops/conductor/ADDENDUM.md` §4 (2026-10-11 night pin) orders this as step 1, ahead of the builder building anything further on L3.8. |
| 2026-10-15 | Corrected X10's fixture bookkeeping (§2, `l38ComposeMeasuredTexts` and both `wantRefused` constants, X10d and X10i): FIVE measured / FIVE refused, not SEVEN / THREE. No table row, gate property, or mutant shape changed — this is a stale-constant repair, not a relaxation (§0, §2's own layered correction discipline). | `24GROUND-P41` (the frame/adjunct guards going inert under the real entailer, the reason r251 moved the set from four to seven) closed in the intervening days via the `24GROUND-P58`..`P61` arc; the real entailer now correctly refuses both frame-stripped witness claims again, exactly as the operator's own replay evidence recorded on 2026-10-12 and left "input for the reviewer, whose gate it is" (`7d27bb421`, `ops/24GROUND-P41-LIVE-evidence/P48-record-after-GFCB.md`). Re-measured directly this session before editing either test file. |
| 2026-10-15 (r332 continued) | **CORRECTED this table's own prior row**, which had claimed `sh scripts/mutants.sh --apply-all gates/L3.8` was "re-run after, 32/32 RED" — that commit (`1701c3694`) landed with its own message stating "Mutant pass to follow in a separate commit," so the figure was written before the sweep ran, not after. Independently run this session, in the foreground, to completion: `gates/L3.8/mutants/` holds 18 recorded mutants (X10d has none — §5's own note that its mutant is architecturally unreachable, carried forward unchanged), and the true result is **18/18 RED, none INCONCLUSIVE/VACUOUS** (`.tmp_review/l38_mutants.log`, this session). The fixture-bookkeeping fix itself is unaffected — no mutant's target line or gate changed, so the 18 results are unaffected by X10d/i's constant correction; only the prior row's unverified count is being corrected here. | Caught while verifying acceptance debt for arc-slot-2 (`REVIEW-r332`, this round): a contract changelog row is not exempt from "your word is not the pass" (`PROMPT-REVIEW.md` §3) — a count written into a frozen document before the command that produces it was run is exactly the overstatement this method exists to prevent, regardless of which role or round wrote it. |
| 2026-10-15 (continued, same arc) | Added X10k — closes the §3 hole recorded 2026-10-11 night ("a cross-passage merge attempt correctly falling back" had no dedicated gate). New §2 table row, new §2a case 3 (the `"crossmerge"` scripted-canary trigger and its frozen reply, `l38ComposeCrossPassageQuestion`), new test file `g_l38_x10k_cross_passage_fallback_test.go`, confirmed RED at authoring (§4) for the correct reason (the fixture case is missing, not a broken property). §3: hole CLOSED. §5: mutant SHAPE recorded, file deferred — `composedSentenceVerified` already exists so a mutant against it would apply, but X10k's own gate is not yet green on the unmutated tree, and writing a runnable mutant file now would make the NEXT `--apply-all gates/L3.8` report X10k INCONCLUSIVE and fail the whole sweep, regressing the 18/18 clean result r332 just finished verifying — same discipline X10(a-j) used while their own mechanism did not exist yet. Both halves of X10k's own asymmetric pair (`fixture-known-1` backs the projection-floor text; the SENSITIVE chunk does not) were measured directly against the real on-box entailer before freezing them (a disposable probe in `services/entail/`, since removed), not assumed — a first attempt at a false/false pair was discarded because it could not distinguish an ALL-rule from an ANY-rule. X1-X9, X10(a)-(j) rows, gates, and mutant shapes UNCHANGED — nothing relaxed. | `REVIEW-r332`'s own "Next" section named this as the next unblocked reviewer work this arc ("keep the builder fed" — arc-slot-2 §2.2): zero units were RED-and-waiting for the builder, and this unit's own §3 named an ungated hole on already-built code. |
| 2026-10-15 (r334, continued, same arc) | Added X10l — closes the §3 hole r251 recorded 2026-10-11 evening ("X10's own report-inheritance... not separately gated here"). New §2 table row, new test file `g_l38_x10l_report_inherits_composition_test.go` (X10a's composition check + X2/X3's bait-it check, through `/v1/report`, against `l38ComposeQuestion`). Measured GREEN against the code as it stands (`streamReport` and `streamAnswer` already share one `composeFunc` wiring) — this is ACCEPTANCE on already-built code, not authoring-time RED, so a real mutant was written and run THIS round, not deferred as a shape: `x10l-report-composition-disabled.sh`/`.gate` passes `nil` into `streamReport`'s own `AssembleExplanation` call (`cmd/scd/verbs.go:1119`) only, leaving `streamAnswer`'s call (:987) untouched. Confirmed RED for the correct reason via a temp commit + revert (never left on HEAD): X10l FAILS (one span per claim, no merge, on the report verb), X10a and X7 both stay GREEN on the identical mutated tree, and the full package shows exactly 17 PASS / 2 FAIL (X10k pre-existing-unbuilt, X10l this mutant) — no other gate moved. §3: hole CLOSED. §5: mutant recorded as RUN, not merely shaped. X1-X10k rows, gates, and mutant shapes UNCHANGED — nothing relaxed. | Arc-slot-2 "keep the builder fed" (`ops/conductor/ADDENDUM.md` §2.2): only one unit (X10k) was RED-and-waiting for the builder going into this round; CONTRACT.md §3 named a second, already-closeable hole on code that already exists, so it was closed as acceptance work rather than left to accumulate. |
| 2026-10-15 (acceptance pass, same arc) | X10k acceptance: the builder greened its gate (`REPORT-24L38-P1-X10k-builder.md`, `6e4889a6a` — added the `"crossmerge"` scripted-canary case `CONTRACT.md` §2a case 3 already froze), so the deferred §5 mutant SHAPE was written as a real file, `x10k-any-passage-backs-admitted.sh`/`.gate` (weakens `composedSentenceVerified`'s ALL-rule to an ANY-rule), and run via `sh scripts/mutants.sh --apply-all gates/L3.8`, foreground, to completion, twice. First run: `x1-bare-measured-span.sh` INCONCLUSIVE — traced to resource contention from other live `scd`/`scd-entail`/`scd-rerank` processes already running on this box (an installed app instance, probe rundirs, another worktree's own prover process; not caused by this round's diff), confirmed a flake by re-running `TestGL38X1_FactualSpanNeverBare` alone immediately after (PASS). Second full sweep: all 20 mutants RED, none VACUOUS/INCONCLUSIVE. §5: X10k's note updated from SHAPE to WRITTEN-AND-RUN. No table row, gate, or other mutant shape changed. | Builder's `REPORT-24L38-P1-X10k-builder.md` named this as reviewer work left over from its own round ("the reviewer's next move is X10k's acceptance mutant... and/or the full mutant-pass sweep"); `gates/L3.8/mutants/` now holds 20 files for 20 gates, matching the already-accepted sweep discipline r332/r334 established. |
