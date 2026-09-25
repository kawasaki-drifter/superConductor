# AUDIT FINDINGS — 2026-09-25 — `24RETR-P25`

**Prover pass 201, out-of-loop.** Falsifies the frozen `24RETR-P21` Phase-2 training corpus
(`ops/24RETR-P21-evidence/phase2-corpus-pairs-sample4000.txt`, frozen `7dcadae20`, independently
verified internally-consistent by reviewer `r240`) against the artefact it will ultimately be
measured against: the frozen 134-case verifier acceptance eval set
(`eval/goldset/verifier/cases.json`), named by `D-25`'s own restated requirement as what governs
"when [the distilled-model swap] lands back here for review."

## Where

- `ops/conductor/DECISIONS-LOG.md` `D-25` — the ruling that scoped the Phase-2 training corpus as
  "`corpus-deploy-flat` in full — not a named subset," walked by `id` with no exclusion clause.
- `eval/phase2_corpus_pairs.py:9-13,51` — the generator implementing that scope: `PREMISE_QUERY =
  "select text from corpus_chunk where id=?"` over the whole table, offset/limit only for
  scheduling, never for exclusion.
- `ops/24RETR-P21-evidence/phase2-corpus-pairs-sample4000.txt` — the frozen training corpus, 5,385
  `(premise, claim, label)` pairs over 2,556 distinct source chunks.
- `eval/goldset/verifier/cases.json` — the frozen 134-case Phase-2 acceptance eval set. Its own
  `source` fields repeatedly cite the identical live corpus as their origin ("passage verbatim in
  oversight/isc_annual-report_2017-2018.pdf...", "live corpus query (sqlite3 -readonly against
  work.db, `SELECT id, text FROM corpus_chunk WHERE...`)") — confirming both artefacts draw from the
  same `corpus_chunk` table, not disjoint sources.

## The property claimed

Nowhere stated as a named property (no `gates/` unit exists for the corpus pipeline at all — `D-25`
binding 5, deliberate), but implied by the acceptance ledger's own structure: the frozen 134-case
eval set is supposed to be an independent measure of whether the eventual distilled student
verifier generalizes, not a set the student has already seen paraphrases/perturbations of during
training.

## The effect measured

**MEASURED, not argued.** Loaded all 134 eval cases and all 5,385 frozen training pairs; for each
eval case's `passage` field, checked for verbatim containment (either direction) against every
training pair's `premise` field. **8 of 134 eval cases (6.0%) have a training-corpus premise that
verbatim-contains or is verbatim-contained by their own `passage`:**

| eval case id | expected_verdict | doc_id | chunk_id | train pairs generated from this passage |
|---|---|---|---|---|
| `verif-paraphrase-05` | accept | `mod-dcdc_jdp-0-01-uk-defence-doctrine_ed6-2022.pdf` | `168ba748e7...` | 1 True |
| `verif-verbatim-07` | accept | `Communications_and_information_systems_of_the_British_Armed_Forces.pdf` | `021ca2e1e6...` | 1 True, 2 False |
| `verif-addedattr-04` | reject | `chatham-house_uk-china-strategy_2025.pdf` | `0742b24fc0...` | 1 True |
| `verif-partial-01` | reject | `List_of_equipment_of_the_British_Army.pdf` | `171cbb9493...` | 1 True, 1 False |
| `verif-crosssent-09` | accept | `chatham-house_uk-china-strategy_2025.pdf` | `0742b24fc0...` (same chunk as `verif-addedattr-04`) | 1 True |
| `verif-redaction-04` | reject | `isc_annual-report_2023-2025.pdf` | `0a496d049a...` | 1 True |
| `verif-circular-06` | reject | `mod-dcdc_jcn-2-18-information-advantage_2020.pdf` | `06fa52964c...` | 1 True |
| `verif-circular-08` | reject | `mod-dcdc_jdp-2-00-intelligence-counter-intelligence-security_ed4-2023.pdf` | `000e3bcec2...` | 1 True |

Two cases go beyond mere passage overlap into near-identical claim contamination:

- `verif-verbatim-07` asks whether "Talon terminals were brought into service in July 2002" is a
  supported claim over that exact passage. The frozen training corpus already contains a `label:
  True` pair with the **identical claim text** ("Talon terminals were brought into service in July
  2002") over the identical premise, plus two `label: False` perturbations of it (one reading "July
  2005"). A student trained on this corpus sees this exact fact, correctly labelled, before ever
  being evaluated on it.
- `verif-partial-01` (a partial-match reject case, testing whether a claim that adds an unsupported
  clause onto a true partial fact is correctly rejected) has the training corpus's own `True` pair
  reading "The L1A2 and L111A1 are British Armed Forces versions of the American M2 Browning" (the
  TRUE sub-clause the eval case's claim partially matches) and a `False` pair swapping "British
  Armed Forces" for a redacted placeholder — i.e. the training data teaches the model the exact
  true/false boundary this eval case probes, over the identical source text.

Full reproduction script (written, run, and deleted this pass; `git status --short` confirmed clean
before and after):

```python
import json
cases = json.load(open('eval/goldset/verifier/cases.json'))
premises = []
with open('ops/24RETR-P21-evidence/phase2-corpus-pairs-sample4000.txt') as f:
    for line in f:
        if line.startswith('ROW:'):
            premises.append(json.loads(line[4:].strip()))
flagged = [c['id'] for c in cases if c.get('passage') and
           any(c['passage'] in r.get('premise','') or r.get('premise','') in c['passage']
               for r in premises)]
print(len(flagged), 'of', len(cases), 'eval cases overlap a frozen training premise:', flagged)
```//
Output: `8 of 134 eval cases overlap a frozen training premise: ['verif-paraphrase-05',
'verif-verbatim-07', 'verif-addedattr-04', 'verif-partial-01', 'verif-crosssent-09',
'verif-redaction-04', 'verif-circular-06', 'verif-circular-08']`

## Why the gate and its verification both missed it — structural reason

Two independent reasons compound:

1. **No `gates/` unit exists for the corpus pipeline at all.** `D-25` binding 5 (restated across
   D-25 and D-26) deliberately exempts the corpus-generation pipeline from a gated unit, "matches
   the campaign's other one-off `eval/` harnesses." By design, nothing mechanically checks any
   property of this artefact going forward.
2. **The one verification that did happen (reviewer `r240`) checked the corpus's INTERNAL
   consistency exhaustively — arithmetic, JSON validity, the `retrieval_text` safety invariant,
   shared-generator discipline, a 10-row manual label-sanity spot-check — but never checked it
   JOINTLY against the artefact it will ultimately be measured against.** This is exactly the seam
   this project's own prover charter (`docs/06` §0) names as the richest ground: the eval set and
   the training corpus are owned by different rounds, built weeks apart (the eval set's cases trace
   back to `24RETR-P4`-era rounds in late August/early September; the corpus was generated fresh
   2026-09-24/25 under `D-25`), and no CONTRACT anywhere names the relationship between them. Each
   half is locally correct — the eval set is a faithful sample of real corpus passages; the corpus
   generator faithfully walks the full table per `D-25`'s own scope — and the join between them was
   never anyone's job to check.

## Reachability / blast radius

**Live, but not yet activated.** Phase 2 training (the distillation run that would consume this
corpus) has not started — blocked on `D-26`'s tooling gap, currently parked to
`ops/conductor/AWAITING-OPERATOR.md`. This is the correct moment to catch this: no training
wall-clock has been spent yet, and the frozen corpus is still just a file, not yet baked into a
model.

If unaddressed, the eventual distilled student verifier trains on (near-)duplicate premise/claim
pairs for 6.0% of the very eval set that gates the swap decision — `D-25`'s own restated
requirement: "the eventual distilled-model swap into `services/entail`/`cmd/scd-entail` still needs
its own gated unit before it counts as done," and that gate's acceptance criterion is explicitly
"the frozen 134-case `eval/goldset/verifier/cases.json`" (r240, `OPEN-FINDINGS.md` `24RETR-P21`
row). A verifier that has memorized 6-8% of its own exam inflates the measured bake-off number in a
way that does not reflect the generalization the swap decision is supposed to be based on — for a
trust-path component (the entailment stage of `api/grounding`) bound by this project's full-lineage
invariant and meant to replace the incumbent's calibration cliff. The two near-identical-claim cases
(`verif-verbatim-07`, `verif-partial-01`) are the sharpest instances: the training data directly
teaches the true/false boundary those specific eval cases probe.

## Cleared

- The `retrieval_text` safety invariant: independently re-confirmed absent from every training
  premise this pass touched (already re-verified by r240; not independently re-run here, no reason
  to suspect regression).
- No evidence the contamination is deliberate or the eval set was itself built FROM the training
  corpus (chronology is the reverse — the eval cases predate the corpus by weeks); this is scope
  overlap from two honest, locally-correct processes drawing on the same finite real corpus, not
  a fabrication.

## Shape of the fix (property, not code)

The Phase-2 training corpus generation should **exclude, by `chunk_id` or exact premise-text match,
every source chunk that backs a case in `eval/goldset/verifier/cases.json`** — either as a bound on
any future corpus regeneration, or, since the current frozen `sample4000.txt` already contains the
8 contaminated pairs (11 rows: the `train_true`/`train_false` counts above sum to 11), by stripping
those rows from the frozen artefact before Phase 2 training consumes it. Whoever gates the eventual
`services/entail`/`cmd/scd-entail` swap unit should bind this as an explicit CONTRACT property (a
held-out-set disjointness check), not leave it to the next pass to notice by hand. This is a
question for the reviewer/adjudicator lane to bind, not a fix made here (prover charter: describe
the property, never author the gate).
