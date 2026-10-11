# REVIEW r246 — gate L3.8 (the Explainer), X1 through X9

**Phase: §4, GATE THE NEXT UNIT.** Per the operator's 2026-10-11 pin (`ops/conductor/ADDENDUM.md` §4):
*"`L3.8` — the Explainer — is worked FIRST, ahead of ALL open findings and ahead of the remaining L5.7
shell work."* No L3.8 implementation exists (`grep -rln "FactualSpan\|ConnectiveSpan\|AssembleExplanation"
--include=*.go .` returns nothing outside `docs/`), so this unit was gated, not accepted, cold against
`docs/design/L3.8-explainer.md` and `docs/02-DELIVERABLES.md`'s L3.8 row — never read any implementation,
because none exists.

## What I did

- **`gates/L3.8/CONTRACT.md`** — the frozen contract: §1 the new wire shape (`summary`/`body` span arrays
  on `/v1/ask` and `/v1/report`'s terminal result, reusing the existing `wireCitation` object shape and
  the existing `refused_claims`/`refusal` partiality fields rather than reinventing either); §2 the nine
  properties X1–X9, each mapped to one gate file and test function; §3 holes (the UI footnote-open
  affordance; `24WALR-P3`; `R3-5`; the classifier's internals, deliberately unspecified); §4 the
  authoring-time RED confirmation, verbatim; §5 the planned ACCEPTANCE mutant shape for each property,
  recorded now at the operator's explicit instruction for this unit without writing any product code or a
  runnable mutant (none exists to patch); §6 a non-binding suggested Go-side shape for the builder; §7
  change log.
- **Nine gate files**, one per property, plus one shared harness file (`harness_l38_test.go`), all
  `//go:build gate`, package `l38`:

  | id | file | function |
  |---|---|---|
  | X1 | `g_l38_x1_factual_cited_or_unknown_test.go` | `TestGL38X1_FactualSpanNeverBare` |
  | X2 | `g_l38_x2_bait_through_prose_test.go` | `TestGL38X2_PlantedWrongFactNeverMeasuredOrConnective` |
  | X3 | `g_l38_x3_connective_asserts_nothing_new_test.go` | `TestGL38X3_ConnectiveSpanNeverSmugglesTheBait` |
  | X4 | `g_l38_x4_footnotes_resolve_test.go` | `TestGL38X4_MeasuredSpanCitationDocIDResolvesInLibrary` |
  | X5 | `g_l38_x5_partiality_honest_test.go` | `TestGL38X5_PartialGroundingRendersVisibleUnknowns` |
  | X6 | `g_l38_x6_determinism_test.go` | `TestGL38X6_SameQuestionTwiceByteStableSpans` |
  | X7 | `g_l38_x7_report_inherits_test.go` | `TestGL38X7_ReportCarriesSpansAndBaitStillCaught` |
  | X8 | `g_l38_x8_refused_but_cited_unverified_test.go` | `TestGL38X8_RefusedButCitedRendersUnverifiedNotDropped` |
  | X9 | `g_l38_x9_summary_leads_test.go` | `TestGL38X9_SummaryRestatesBodyAndNamesItsGaps` |

- **`mutants/` left empty**, correctly (`gates/README.md`: "a mutant patches an implementation, so it
  cannot precede one" — step 3 of 4, not step 1).

## Tier decision — a deliberate departure from this project's general default

The operator's pin states, specifically for L3.8: *"Gates take live-shaped input per `24COND-GATELIVE-1` —
a real `/v1/ask` round-trip against a fixture corpus, never a hand-built envelope."* `gates/README.md`'s
general pattern is the opposite emphasis — CONTRACT freezes a Go signature, the gate imports the real
package, a signature drift is a compile failure. I followed the operator's unit-specific instruction over
the general default: **every gate here is HTTP-only**, driving a real `-tags gate` daemon
(`gates/worthalook-resolve`'s/`gates/L5.7`'s boot idiom, reused verbatim) and decoding the real wire JSON.
No gate imports `services/agent` or hand-builds a span/claim list. This unit's own cited precedent for why
hand-fed input is the wrong tier is `24WALR-P1`/`R3-1-LIVE`: a gate exercised only at hand-picked shapes
was gate-green over the realistic middle — exactly the risk the factual/connective split would reintroduce
if I fed the classifier its own input. The cost, named in CONTRACT.md §0: no Go-level signature for the
classifier/assembly function is gated; §6 gives the builder non-binding guidance instead. I recorded this
choice explicitly rather than silently departing from the documented default, per `docs/03-METHOD.md`'s
"changing one requires a recorded reason" discipline (applied here to a tier choice, not a frozen gate).

## Confirmed RED, mechanically, not assumed

`CGO_ENABLED=1 go vet -tags gate ./gates/L3.8/...` is clean — these gates compile against today's real
code (they are HTTP-only). Running them is where the RED lives: all nine FAIL today, each at its own named
premise check, because `summary`/`body` are simply absent from the wire. Full verbatim record in
`CONTRACT.md` §4. One flake was observed and recorded rather than hidden: in a full-package run, the
first test to boot a daemon (`X1`) failed to boot twice (`scd never wrote .run/address`) while every test
reached its real assertion cleanly when run individually or in smaller groupings — looks like first-cold-
boot resource contention from nine sequential fresh-clone-build-boot cycles, not a defect in the
properties themselves (`gates/worthalook-resolve`'s identical boot idiom was not observed to flake this
session).

## X2 — "if it cannot be made RED the unit does not ship"

The operator's own words, carried into `docs/design/L3.8-explainer.md`'s Acceptance section, set a bar
higher than a normal gate: X2 must be provably mutable, not just provably present. I could not write a
real mutant against code that does not exist (`gates/README.md`'s own rule), so I recorded the mutant's
required SHAPE in CONTRACT.md §5 instead ("relax the factual/connective classifier so a span carrying the
planted wrong fact is classified connective") and named the acceptance-blocking condition explicitly: if
the builder's eventual classifier has no decision point that mutation can relax, X2 cannot be accepted and
the unit does not ship, per the operator's own words. That determination is deferred to acceptance, not
resolved here — it cannot be resolved before code exists.

## A hole I chose not to resolve: X4's dependency on 24WALR-P3

`docs/design/L3.8-explainer.md`'s X4 note ties footnote resolution to `24WALR-P3` (the chunk→document
lookup dead at corpus scale). Measured this session: the ASK-TIME per-citation `doc_id`
(`cmd/scd/verbs.go`'s `citationInfoByChunkID`) is built from the retrieval round's own in-memory admitted
set, NOT from the capped bulk rescan `24WALR-P3` actually broke — that broken path is `/v1/worthalook`'s
SEPARATE `chunkDocIDs` lookup, used for worth-a-look rows. Whether a rendered footnote's `doc_id` reuses
the safe path or the broken one is a real, open implementation choice I did not make for the builder (§0's
standing discipline: freeze the property, not the mechanism) — CONTRACT.md §2's "X4 — a named ambiguity"
subsection names both branches and their consequences explicitly, and X4's own gate asserts only the
Go-observable, scale-independent half. If I am wrong that this is genuinely open rather than something I
should have picked for the builder, that is exactly the kind of thing to flag back to me.

## Nothing to say about the builder yet

No builder round has run against this unit — there is no HOLES section to resolve and no "the builder was
right about X" to record. That channel starts next round.

## Next

Builder builds until all nine gates go green (HTTP assertions pass against the real server, not against a
hand-fed fixture). `24WALR-P3` and `R3-4` (X4's prerequisites) are worked alongside, never ahead, per the
pin. At acceptance, I read the implementation for the first time and write the real mutants — X2's above
all, since its mutability is the unit's own ship/no-ship gate.
