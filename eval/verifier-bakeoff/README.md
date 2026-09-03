# MiniCheck-class verifier bake-off — pull and characterization

`24RETR-P4` Phase 1, DIRECTIVE "Phase 1 execution: MiniCheck-class verifier swap". This directory
holds the artefact record for the four candidates Dave approved 2026-09-02 (Step 0 checkpoint) plus
the incumbent `cross-encoder/nli-deberta-v3-small` as the control row. **This file covers the PULL
and CHARACTERIZATION phase only** (0b/2a's licence, sequence-length, and latency fields) — the actual
offline accuracy bake-off against `eval/goldset/verifier/cases.json`'s 101 cases (2a proper) has not
run yet.

## Shortlist and drops

Approved: **MiniCheck-Flan-T5-Large, MiniCheck-RoBERTa-Large, Vectara HHEM-2.1-Open,
AlignScore-large**, plus the incumbent as control. Dropped on licence: Bespoke-MiniCheck-7B and
TrueTeacher T5-11B (both CC-BY-NC-4.0, non-commercial, this ships inside a commercial product).
Parked, not pursued: Paladin-mini (Qualifire) — licence field is "other" on a gated repo, would need
a vendor contact Dave declined to spend on while four other candidates are healthy; reopens only if
the bake-off produces no winner.

## Artefact index

| File | Candidate |
|---|---|
| `artefact-minicheck-flant5-large.json`, `LICENSE-minicheck-flant5-large.txt` | MiniCheck-Flan-T5-Large |
| `artefact-minicheck-roberta-large.json`, `LICENSE-minicheck-roberta-large.txt` | MiniCheck-RoBERTa-Large |
| `LICENSE-minicheck-github-library-apache2.0.txt` | The `github.com/Liyan06/MiniCheck` inference library both MiniCheck weights run through — a separate artefact from the weights, separately licensed |
| `artefact-hhem-2.1-open.json`, `LICENSE-hhem-2.1-open.txt` | Vectara HHEM-2.1-Open |
| `artefact-alignscore-large.json`, `LICENSE-alignscore-large.txt` | AlignScore-large |

Weight files themselves live outside the git working tree, at `~/sc-verifier-bakeoff/models/<name>/`
— multi-GB binaries have no business in this repo. Every file above is small (JSON/text) and safe to
commit; every weight file is content-addressed by a recorded sha256, so the download is reproducible
without carrying the bytes in git.

## Condition 1 — licence of record: every candidate's weights fail the strict bar

**Real finding, not a formality.** For all three HF-hosted weight repos (both MiniChecks, HHEM),
**there is no separate `LICENSE` file at the pinned commit** — the only evidence is a `license: mit`
or `license: apache-2.0` tag in the README's YAML frontmatter, a self-reported metadata field, not
licensor-drafted grant text. This is exactly the gap Dave's condition existed to catch: a product
decision that rested on the model-card field alone would be resting on weaker evidence than it
looked like.

| Candidate | Weights licence evidence | Code/library licence evidence |
|---|---|---|
| MiniCheck-Flan-T5-Large | `license: mit` tag only, no LICENSE file, commit `96eafd0…` | `github.com/Liyan06/MiniCheck`: real `LICENSE` file, **Apache-2.0**, confirmed via GitHub's Licenses API |
| MiniCheck-RoBERTa-Large | `license: mit` tag only, no LICENSE file, commit `74c8919…` | Same library, same Apache-2.0 |
| HHEM-2.1-Open | `license: apache-2.0` tag only, no LICENSE file, commit `8e4a2e6…` | `trust_remote_code=True` — the custom `modeling_hhem_v2.py`/`configuration_hhem_v2.py` ARE the "library" here, and carry no licence header of their own either |
| AlignScore-large | `license: mit` tag only on the HF weights repo (`yzha/AlignScore`), no LICENSE file there | GitHub repo (`yuh-zha/AlignScore`) DOES have a real `LICENSE` file, **MIT**, at commit `a0936d5…` |

Net: MiniCheck and AlignScore both split cleanly into a real-LICENSE-file **code** artefact (Apache-2.0
and MIT respectively) plus a metadata-tag-only **weights** artefact. HHEM-2.1-Open has no real-LICENSE
half at all — the custom inference code IS the weights repo, and neither carries licensor text beyond
the tag. This doesn't disqualify anything on its own (a metadata tag from the original author is real
evidence, just weaker than a document), but it means none of the four candidates clears the strict bar
Dave asked for, and a final decision should carry that residual rather than treat "license: mit" as
equivalent to a signed grant. Recommend Dave decide whether to accept the metadata-tag standard or seek
firmer confirmation (e.g. contacting the authors) before Phase 1 ships a winner.

## Condition 2 — sequence-length behaviour, measured against real corpus sizes

Real sizing (live corpus, 9222 backing-text sections): median 1034 chars, p95 5843 chars, **max 18000
chars**. Two real excerpts were used as test fixtures throughout: one at 6860 chars (near the p95/"real
chunks run to ~6,700 characters" reference), one at 18000 chars (the corpus's actual largest case).

| Candidate | Hard architectural cap | Measured behaviour past it | Splitting scheme |
|---|---|---|---|
| MiniCheck-RoBERTa-Large | 512 tokens (`max_position_embeddings=514`, absolute-position, no extrapolation) | The library's own default (`chunk_size=400` tokens) handled both fixtures with **zero content loss**, verified by exact char-sum reconciliation. Deliberately defeating that default (`chunk_size=100000`) reproduced the failure mode directly: 6412 raw tokens → 512 kept, **5902 tokens (92%) silently dropped**, prediction flipped from supported (0.98) to unsupported (0.23). The shipped default already prevents this. | Library default: 400-token sentence-boundary chunks, no overlap, **max-aggregation across chunks** — architecturally the same OR-over-candidates pattern this repo's own `ChunkEntailmentScore`/`factScore` already uses. Tested, not reinvented. |
| MiniCheck-Flan-T5-Large | No absolute-position ceiling (T5 relative attention), but the library's own `max_model_len=2048` for this checkpoint IS a real operating ceiling | The 18000-char/~4500-token fixture **exceeds 2048 tokens**, so the library's chunking is empirically necessary here too, not just for RoBERTa. Library default (`chunk_size=500` words) split both fixtures with zero content loss (exact char-sum reconciliation, modulo whitespace-join artifacts). | Same library, same chunk+max-aggregate mechanism, larger per-chunk budget (500 words vs. 400 tokens) |
| HHEM-2.1-Open | Vendor claims "unlimited context" (T5 relative attention, no absolute cap); tokenizer's leftover `model_max_length=512` metadata produces a cosmetic warning the vendor says to ignore | **Held up empirically at every size tested, including the corpus's actual largest real section (18000 chars / 7360 tokens)** — no crash, no error, no truncation observed at any of three tested sizes (median ~1034 chars, and both fixtures) | **None needed** — no evidence any splitting is required at this corpus's real size distribution |
| AlignScore-large | 512 tokens (RoBERTa-large backbone) | `nli_sp` mode's real internal splitting (confirmed by source inspection, not docs — it's NLTK `sent_tokenize`, not spaCy as the README implies) handled both fixtures with no truncation or error | ~350-word premise chunks, every (chunk, hypothesis-sentence) pair scored, max-pooled over chunks then averaged over hypothesis sentences — a SummaC-style scheme, genuinely different in shape from MiniCheck's flat max-over-chunks |

**A correction to this task's own framing, caught during characterization, not assumed away:** the
original brief for the MiniCheck pull assumed a single library-wide "32K chunk_size default" applying
uniformly regardless of backbone, with RoBERTa's 512-token cap as the risk to check for. That premise
was wrong — the library already ships backbone-appropriate defaults (400 tokens for RoBERTa-large, 500
words for Flan-T5-Large; the 32K figure belongs only to the vLLM-backed 7B/8B `LLMCheck` variants,
which aren't in this shortlist at all). The real risk the characterization surfaced instead was a
misconfiguration one: a caller who assumes "T5 has no hard ceiling so raise chunk_size freely" can
still defeat the library's own protective default and silently truncate 92% of a long document. Worth
carrying into whatever wiring Phase 1 eventually ships: **the chunk_size/window parameters are part of
each candidate's frozen definition, not a free dial** — exactly Dave's condition 2, now with a measured
example of what happens if that's not respected.

## Condition 3 — AlignScore viability: cleared

Not a packaged model — a research codebase. Time-boxed check (~45–60 minutes, within the 1–2 hour
budget) hit three real blockers, all resolved:

1. No PyPI package (`pip install alignscore` doesn't exist) — installed from GitHub source instead.
2. The repo pins `torch>=1.12.1,<2`, but this Mac's default Python (3.14) has no torch wheel below
   2.9.0 — fixed with `brew install python@3.10` and a fresh venv (torch 1.12.1 does ship arm64 wheels
   for cp37–cp310).
3. Two secondary dependency conflicts (`transformers` auto-resolving to a version that silently drops
   the PyTorch backend; `pytorch_lightning` needing `pkg_resources` missing from modern `setuptools`) —
   both fixed with explicit pins (`transformers==4.24.0`, `setuptools<81`).

Real local inference confirmed on both fixtures, air-gap confirmed (`HF_HUB_OFFLINE=1` /
`TRANSFORMERS_OFFLINE=1`, zero network calls after one-time caching of the 4.9GB checkpoint, the
1.3GB `roberta-large` base it overwrites, spaCy's `en_core_web_sm`, and NLTK's `punkt`/`punkt_tab`).

## A real finding beyond the three conditions: HHEM-2.1-Open's default load path is NOT air-gapped

Not something Dave's conditions asked for directly, but exactly the kind of thing this repo's own
air-gap discipline (`24ENTAIL-P3`) exists to catch, so it's recorded here rather than dropped as
out-of-scope. HHEM-2.1-Open's `trust_remote_code=True` custom code hardcodes
`foundation="google/flan-t5-base"` and resolves it via the standard HF Hub client — **empirically
confirmed via socket-level interception: without `HF_HUB_OFFLINE=1` set, it fires real outbound HTTPS
connection attempts to huggingface.co (5x retries with backoff per file) before falling back to
cache.** It only "worked" in an unset-env-var test because the connection was refused fast on this
Mac, not silently black-holed — a different network topology (a dropping firewall, the kind an
air-gapped appliance is actually likely to have) could hang instead of failing fast. **If HHEM-2.1-Open
ships, the appliance must set `HF_HUB_OFFLINE=1`/`TRANSFORMERS_OFFLINE=1` explicitly** — relying on
default fallback behaviour is an unverified assumption about network topology, not a real air-gap
guarantee. With those variables set, load and inference were confirmed deterministic with zero network
attempts.

## Latency — measured, with an honest apples-to-oranges caveat

**The MiniCheck numbers ran on MPS (Apple GPU via PyTorch), not CPU.** HHEM and AlignScore ran on CPU
only. This appliance's actual serving architecture is CPU/ONNX-first by design (`cmd/scd-entail` loads
ONNX Runtime via `purego`/dlopen specifically to avoid a GPU dependency) — so the MiniCheck MPS numbers
below are NOT directly comparable to the others, and neither is representative of whatever the real
serving shape turns out to be if a MiniCheck variant wins (a Python subprocess, an ONNX re-export, or
something else — undecided, and Step 3's problem, not this pass's). Flagged rather than smoothed over.

| Candidate | Device | ~1034 chars (median) | 6860 chars | 18000 chars (largest real case) |
|---|---|---|---|---|
| Incumbent (control) | CPU, ONNX/purego | — (15.8ms measured at an unspecified, presumably short, premise length — `TASKS.md:5762`) | — | — |
| HHEM-2.1-Open | CPU | **51.3ms** | 374.4ms | 6219.4ms |
| MiniCheck-RoBERTa-Large | **MPS (Apple GPU)** | not tested | 168.2ms | 707.6ms |
| MiniCheck-Flan-T5-Large | **MPS (Apple GPU)** | not tested | 335.9ms | 1508.0ms |
| AlignScore-large | CPU | not tested | 1936.3ms | 1610.8ms (faster than the smaller fixture — a real, measured, unexplained oddity tied to sentence-boundary-driven chunk counts, not character length; flagged, not investigated further this pass) |

Gaps worth naming rather than filling in: only HHEM was tested at the corpus's actual median size: the
other three candidates' median-size latency is unmeasured, and CPU-vs-MPS parity for the two MiniCheck
variants is unmeasured. Both are real open items for Step 2a, not silently assumed.

## What's NOT done yet

This is the pull/characterization phase only. **Not yet run:** the actual offline accuracy bake-off —
each candidate (and the incumbent control) scored against all 101 cases in
`eval/goldset/verifier/cases.json`, per-shape accuracy reported, `cross-entity` and `premise-mismatch`
mandatory per Phase 2/2b's own criteria, threshold selection frozen on the verifier set per Dave's 2c.
That's the next piece of work, not this one.

## Standing rule, added 2026-09-03: the call pattern is part of a candidate's frozen definition

Found the hard way, full story in `BAKEOFF-RESULTS.md`'s "Unblock directive" section: Step 2a's own
accuracy bake-off scored every challenger candidate with ONE call per (claim, whole-passage) pair,
matching each candidate's own native chunking/aggregation strategy — a real, deliberate, frozen design
choice, not an oversight. An early Step 3 wiring attempt then plugged those same candidates into the
INCUMBENT's own internal per-sentence decomposition loop (`ChunkEntailmentScore`, which calls the
entailer once per sentence of a chunk because its OWN entailer is a ~1-2ms native ONNX call and can
absorb that cheaply) — multiplying real call volume by roughly the sentence-count-per-chunk factor
(~10-20x) and producing a measured 8.5-9 minutes per claim for AlignScore-large before the mismatch was
found and fixed.

**For every future bake-off in this arc: decision-grade latency is measured in the production call
pattern, and the call pattern is itself part of a candidate's frozen definition — alongside the
splitting scheme (already a standing rule, see the pull/characterization phase above) and the
threshold.** Concretely: before scoring or timing a candidate, decide and record whether the gate it's
being wired behind consumes a per-claim verdict or genuinely needs per-sentence verdicts (check the real
downstream consumer's code, not by assumption — for THIS gate, `AND-gate` in `cmd/scd/attribute.go`, it
is per-claim, confirmed directly from `toClaims`' 1:1 `proposedClaim` → `grounding.Claim` mapping). A
candidate's bake-off score, its bake-off latency, and its production latency must all be measured under
the SAME call pattern, or none of the three numbers can be trusted to predict the others.

## Phase 1 closes, 2026-09-03 — no shippable candidate, incumbent stands

Full detail throughout `BAKEOFF-RESULTS.md`; this is the closing record per Dave's own pre-stated
framework.

### Bake-off table (Step 2a, 101-case verifier set, each candidate's own frozen threshold)

| | incumbent (control) | MiniCheck-Flan-T5-Large | MiniCheck-RoBERTa-Large | HHEM-2.1-Open | AlignScore-large |
|---|---:|---:|---:|---:|---:|
| threshold (frozen) | 0.5000 | 0.3925 | 0.2390 | 0.3274 | 0.4902 |
| overall balanced accuracy | 73.99% | 77.52% | 88.87% | 79.50% | 90.65% |
| clean paraphrase — must beat | 50% | 50% (tie) | 90% | 50% (tie) | 70% |
| verbatim — must beat | 90% | 80% (regress) | 100% | 100% | 100% |
| absence claims — must not regress | 100% | 55% (regress) | 82% (regress) | 45% (regress) | 100% (tie) |
| negation flips — must not regress | 100% | 100% (tie) | 100% (tie) | 50% (regress) | 100% (tie) |
| `comms-3` (the seed case) | reject (0.0000) | reject (0.1121) | **ACCEPT (0.2640)** | reject (0.0548) | reject (0.0371) |

### Two wiring corrections, both found and fixed before any numbers were trusted

1. **Call pattern** (Step A/B1): the AND-gate consumes exactly one verdict per claim (confirmed from
   `toClaims`' 1:1 mapping, not inferred). A challenger must be scored ONE call per (claim, whole
   chunk) — its own frozen bake-off definition — not through `ChunkEntailmentScore`'s per-sentence
   decomposition, which is the incumbent's own strategy for a cheap native ONNX call. Wiring AlignScore
   into the wrong (sentence-decomposed) pattern first measured **8.5–9 minutes per claim**; the
   corrected (whole-chunk) pattern measured **25s and 6s** for two real claims, consistent with the
   bake-off's own numbers within ~2x.
2. **Stage-1/stage-2 divergence** (found reviewing the first full run's own logs, before reporting
   anything): `attributeByArgmax` (stage 1) was correctly rewired to the whole-chunk pattern, but
   `services/agent/backing.go`'s independent citation-survival re-check (stage 2, shared by
   `AssembleAnswer`/`AssembleReport`) was still calling the OLD per-sentence-decomposed boolean path
   against the SAME challenger — silently disagreeing with stage 1 on **207 of 350 (59%)** of its own
   `measured` certifications. Fixed (`WholeChunkBacksClaim*`, same env-var gate), re-verified with zero
   mismatches across 55 real questions, before the full run that actually got reported.

### The full before/after (both metrics, per category, McNemar)

| | FalseRefused (n=613, lower better) | | FalseAnswered (n=74, lower better) | |
|---|---:|---:|---:|---:|
| | before | after | before | after |
| **overall** | 86.6% | **71.3%** | 4.1% | **32.4%** |
| operator-phrased | 85.7% | 70.4% | 6.5% | 23.9% |
| prose | 80.9% | 60.5% | 0.0% | 35.3% |
| table | 92.8% | 81.8% | 0.0% | 63.6% |

McNemar (paired discordant flips): FalseRefused 130/613 (21.2%, 112 fixed / 18 newly broken);
FalseAnswered 25/74 (33.8%, 2 fixed / 23 newly broken) — both far beyond any noise floor measured
anywhere in this arc. `ncsc-annual-review-2024-neg16` and `isc-special-report-extreme-right-wing-te-neg56`
(2 of the arc's 3 tracked real fabrications) fixed; `ncsc-annual-review-2024-neg15` unchanged.

### The stop-rule invocation, verbatim

Dave's own directive, stated in advance of any result: *"FalseAnswered rising beyond the floor stops
the phase — a verifier that answers more by certifying looser is the failure mode this metric exists
to catch."* 32.4% vs. a ~6.8% measured floor, in every category including two that had a perfect 0.0%
floor before, is exactly that failure mode.

### The decision

**All four candidates are disqualified — Phase 1 closes as "incumbent stands."**
- MiniCheck-RoBERTa-Large: `verif-absence-07` not covered by the deterministic `assertsAbsence` matcher
  (Step A), a real reject-shape regression under the amended 2b.
- MiniCheck-Flan-T5-Large, HHEM-2.1-Open: rule 2b applied strictly (severe negation-flip/absence-claims
  regressions, neither clearly beats the mandatory shapes).
- AlignScore-large: passed 2b cleanly on the curated 101-case set, but the STOP RULE fires decisively
  at real 687-question production scale.

**`comms-3` — named residual, not averaged away.** Proven fixable in the real pipeline: AlignScore
certified it correctly (`measured`, cited, content matching the gold fact) in the corrected full run —
the seed case's underlying paraphrase-scoring gap is real and real candidates can close it. Owner:
the claim-decomposition phase (filed as a candidate phase this arc, unstarted). Fallback: a
fine-tune/distill verifier challenger purpose-built for this product's real served-text distribution.

## Standing rule, added 2026-09-03: component-level accuracy did not predict system-level FalseAnswered

**The instrument finding, stated plainly:** AlignScore-large scored 90.65% balanced accuracy on the
101-case curated verifier set — the best of any candidate, including a clean tie-or-beat on
`absence claims` (100%, matching the incumbent) and `negation flips` (100%, matching the incumbent).
At real 687-question production scale, `FalseAnswered` on negative controls came in at 32.4% —
roughly 8x its own curated-set implication and ~4.8x the incumbent's own already-elevated rate. **The
curated bake-off did not predict this.** The verifier set has grown two new shapes as a direct result
(`redaction-certification`, `circular-non-answer` — see `eval/goldset/verifier/cases.json`) mined from
real flip traces this specific run produced, because these failure modes were never observed until a
candidate materially looser than the incumbent was actually run at scale — the instrument only knows
the failure modes it has seen, and this is what it was missing.

**For every future bake-off in this arc: a candidate whose curated-set balanced accuracy is materially
looser than the incumbent's own (i.e. accepts more, on the same set, at its own frozen threshold) gets
a small-sample real gold-set probe — negative controls specifically included — BEFORE a full 687-question
run is launched.** A few dozen real questions, run to completion (unlike the curated 101-case set, which
uses hand-verified passages, not real served generation), is enough to catch a FalseAnswered blowup like
this one at a fraction of the wall-clock cost, and the standing w3-55 comparability check this arc already
uses for corpus fidelity is the natural vehicle — extend it to also flag a FalseAnswered rate on its own
9 negative controls that's already trending toward the floor, before committing to the full run.
