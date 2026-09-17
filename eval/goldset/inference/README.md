# Inference eval set

D4's second instrument (ops/PHASE-D-ONE-PAGERS-2026-09-17.md, "PHASE D, session 1" directive):
verifier-set shapes for BAD inference, alongside `eval/goldset/questions.json`'s `inferred`-category
GOOD-inference questions. Not the same instrument as `eval/goldset/verifier/cases.json` — that set
judges whether a SINGLE claim is entailed by a SINGLE passage (paraphrase, absence, added attribution,
...); this one judges a TWO-OR-MORE-PREMISE ARGUMENT, a different kind of question entirely (there is no
one passage a multi-premise inference's conclusion can be checked against).

**Nothing in this file is exercised by a live pipeline yet.** D1 (the inference-authoring pipeline
stage) is unbuilt. This is D4's committed acceptance bar, built first per this campaign's own standing
discipline.

## Schema

`cases.json` is a JSON array of records:

| field | meaning |
|---|---|
| `id` | stable case id |
| `premises` | narrative statements of what each premise says -- never the conclusion's wording |
| `conclusion` | the candidate inferred claim's text |
| `expected_verdict` | `"accept"` (a sound inference) or `"reject"` (a bad one) |
| `defect` | `null` on accept cases; `"conclusion_unsupported"` or `"premise_not_entailed"` on reject cases -- the two shapes named in the directive |
| `rationale` | why the verdict is correct and which mechanism (structural vs. sampled-judgment) would catch it |
| `source` | where the case traces to |
| `shape` | short label for the case's failure/success mode |
| `source_question_id` | present on the two accept cases only -- the `eval/goldset/questions.json` entry each is the worked example for |

## The two defect shapes, and which mechanism catches each

- **`premise_not_entailed`** (`infer-reject-premise-not-entailed-01`) -- a claimed premise the corpus
  never actually states. STRUCTURALLY CATCHABLE: `api/grounding.PremisesCertified` (and its eval-side
  twin `eval.InferencePremisesCertified`) reject this mechanically -- every premise citation must
  resolve to a `class=measured` claim in the served set, no judgment call required. This is D4's
  "premises certified" bar, part (a).
- **`conclusion_unsupported`** (`infer-reject-conclusion-unsupported-01`) -- every premise is genuine and
  certified, but the conclusion asserts something none of them actually say. NOT structurally catchable
  -- there is no span-level entailment call for a multi-premise argument. This is D4's "conclusion
  follows" bar, part (b): adjudicated by a separate context on a sample, reviewer-verified, periodic,
  never at gate time (see `eval/inference.go`'s CONCLUSION-FOLLOWS SAMPLING note).

## The two accept cases

`infer-rifle-accept-01` and `infer-bolton-accept-01` are the pinned worked examples from
`ops/PHASE-D-ONE-PAGERS-2026-09-17.md` D1, in two deliberately different shapes -- a two-row table
combination (rifle) and a multi-paragraph testimony synthesis (Bolton) -- so a future conclusion-follows
adjudicator (or a builder eyeballing this file) isn't calibrated against one shape only. Their premises'
chunk ids are pinned in `eval/goldset/questions.json`'s `rifle-inferred-1` / `bolton-inferred-1` entries,
computed by direct sha256 of the measured chunk text from a real Docling extraction of the corpus PDFs
(2026-09-17) -- see those entries' `verification_method` for how.
