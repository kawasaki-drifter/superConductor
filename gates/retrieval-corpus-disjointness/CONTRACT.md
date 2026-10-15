# G-RCD — the frozen Phase-2 training corpus does not overlap the frozen verifier eval set (`24RETR-P25`)

Authored by the reviewer lane under the standing build-autonomy delegation (`docs/00` §6, 2026-09-19) —
**delegated**, not operator-reviewed. Row: `OPEN-FINDINGS` `24RETR-P25` (HIGH, filed prover pass 201,
`AUDIT-FINDINGS-2026-09-25-24RETR-P25.md`). Gate-first, per the finding's own closing line: *"This is a
question for the reviewer/adjudicator lane to bind, not a fix made here."*

**The property, one sentence:** no training premise in the frozen Phase-2 corpus verbatim-contains, or is
verbatim-contained by, any `passage` in the frozen 134-case verifier acceptance eval set — because `D-25`
names that eval set as what "governs when [the distilled-model swap] lands back here for review," and a
verifier that has already seen (near-)duplicates of its own exam during training inflates the acceptance
number the swap decision is based on.

**Not in scope, and not restated here:** the corpus-GENERATION pipeline's own mechanics (`D-25` binding 5
already declines a `gates/` unit for `eval/phase2_corpus_pairs.py` itself — arithmetic, JSON validity, the
`retrieval_text` safety invariant are reviewer `r240`'s territory, not this unit's). This unit gates one
join property between two already-frozen artefacts, not the script that produced either of them. How a fix
lands — stripping rows from the frozen corpus file, adding exclusion to the generator before any future
regeneration, or both — is the builder's to choose; this unit observes only the resulting artefact.

## §0 How the exam observes the property

Every gate reads the two real committed files directly — `eval/goldset/verifier/cases.json` (`passage`
field of every entry) and `eval/phase2/phase2-corpus-pairs-sample4000-excl-eval.txt` (`premise` field of
every `ROW:` line) — from the real repo root (`t.TempDir()` fixtures for the synthetic controls only, §2).
No gate reads or greps `eval/phase2_corpus_pairs.py`'s source. The containment test is symmetric-substring
(either string contains the other), matching the prover's own measurement in
`AUDIT-FINDINGS-2026-09-25-24RETR-P25.md` exactly, so this gate reproduces that measurement mechanically
rather than approximates it.

## §1 G-RCD-a — the real frozen files are disjoint

Loads the real `eval/goldset/verifier/cases.json` and the real
`eval/phase2/phase2-corpus-pairs-sample4000-excl-eval.txt` from the repo root and asserts zero eval cases
have a `passage` overlapping any training `premise`. **Measured RED at authoring** (against the original,
now-superseded `ops/24RETR-P21-evidence/phase2-corpus-pairs-sample4000.txt`): 8 of 134 eval cases overlap
(`verif-paraphrase-05`, `verif-verbatim-07`, `verif-addedattr-04`, `verif-partial-01`,
`verif-crosssent-09`, `verif-redaction-04`, `verif-circular-06`, `verif-circular-08`) — the exact set the
prover measured. This is the reproduction, not a synthetic stand-in; it goes green only when the real
frozen corpus is actually disjoint from the real eval set, however that is achieved.

**D-27 bind 2 repoint (2026-09-25→26):** this gate now reads the replacement corpus,
`eval/phase2/phase2-corpus-pairs-sample4000-excl-eval.txt` (committed `1f49b843b`), not the original
`ops/24RETR-P21-evidence/phase2-corpus-pairs-sample4000.txt`. Two corpus files exist in the tree
deliberately, per D-27's ruling: the original is kept untouched under `ops/24RETR-P21-evidence/` as an
honest record of the run that leaked (do not edit or delete it); the replacement under `eval/phase2/`
excludes the 59 chunk_ids listed in `eval/goldset/phase2_eval_exclude_chunk_ids.json` — every chunk that
backs any of the 134 frozen eval cases — and is what Phase 2 training actually consumes going forward.

## §2 G-RCD-b/c — both halves, on synthetic fixtures (generality, not coincidence)

The real-file gate (§1) would still go green if the checking logic were subtly wrong in a way that happens
not to trip on today's 8 known cases — e.g. a check hardcoded to the 8 known eval ids, or a containment
test that only catches exact-equality instead of genuine substring containment. Both controls use small
synthetic fixtures, disjoint from the real files, to prove the logic itself, not today's data:

- **G-RCD-b** (`TestGRCD_b_SyntheticDisjointPairPassesClean`): a synthetic eval passage and a synthetic
  training premise sharing no substring in either direction must report zero overlaps — proves the check is
  not vacuously red on everything.
- **G-RCD-c** (`TestGRCD_c_SyntheticOverlappingPremiseCaught`): a synthetic training premise built as
  `"prefix " + syntheticPassage + " suffix"` (premise-contains-passage, the `verif-paraphrase-05` shape) and
  a second synthetic pair built as `syntheticPremise` verbatim as the eval `passage`
  (passage-equals-premise, the `verif-verbatim-07` shape) must both be reported as overlaps — proves the
  containment check is genuinely bidirectional substring, not exact-match-only or one-directional, using
  data the real files never contain.

## §3 Acceptance

Green requires: §1 (the real frozen artefact is disjoint) AND §2 (the logic is demonstrably not vacuous or
coincidental). A fix that strips exactly the 11 contaminated rows from the original `sample4000.txt` (or,
as landed, excludes their source chunk_ids from a regenerated corpus) and nothing else
satisfies §1 without touching §2's synthetic fixtures. Mutant (post-fix, `mutants/grcd-a-reintroduce-
stripped-row.sh`): reintroducing the real, historically contaminating `000e3bcec2f…` row (backs eval case
`verif-circular-08`, verbatim-present in the original, now-superseded `ops/24RETR-P21-evidence/` file, still
absent from the committed replacement at authoring) must re-red G-RCD-a. Measured RED, `--apply-all`
(`REVIEW-r290`).

**The §2 containment-logic mutant (deleting the substring check, replacing it with exact-equality) NAMED
HERE IS NOT REALIZABLE under `scripts/mutants.sh`'s SELF-MUTATION rule, measured at acceptance
(`REVIEW-r290`), not assumed.** `loadEvalPassages`/`loadTrainingPremises`/`overlappingCases` have no home
outside `gates/retrieval-corpus-disjointness/` — CONTRACT.md §0 is explicit that this unit reads the two
real artefacts directly and gates nothing in `eval/phase2_corpus_pairs.py` or any other product/rails file
— so ANY mutation of that logic is necessarily a change to a file under this unit's own directory, and
`--apply-all` correctly refuses it ("a gate made red by editing itself certifies nothing"), the same
refusal D0's mutants avoid by targeting `scripts/check-gates-protected.sh` rather than `gates/D0/` itself.
There is no rails- or product-code seam this logic could be moved behind without ceasing to be this unit's
own measurement. G-RCD-b and G-RCD-c stand as POSITIVE CONTROLS, confirmed by direct execution (not a
mutant) to be non-vacuous and genuinely bidirectional at authoring and again at acceptance — they are not
mechanically re-provable by this runner, and this is a property of the unit's shape, not a gap left to
fill later.
