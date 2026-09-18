<!-- PROSPECTIVE: 24RETR-P19 — widen claim-side entityGuard to chunk-or-document scope, not yet a filed row -->
# REPORT — `24RETR-P19` — widen claim-side entityGuard to chunk-or-document scope, fix `extractEntityWords` stopwords

<!-- PROSPECTIVE: 24RETR-P19 — widen claim-side entityGuard to chunk-or-document scope, not yet a filed row -->
**Built on branch `24RETR-P19-widen-claim-entity-guard`, off main `667bc7e16`. Not yet committed as of
this report — see §6 for the planned commit split.**

---

## 1. THE HEADLINE

| | |
|---|---|
| **Fix A** | claim-side `entityGuard` widened chunk-only → chunk-OR-parent-document-identity, reusing `ChunkOrDocumentMentionsAllEntities` (the same widening the question-side guard already shipped, v1.1). Threaded through **new** `*DocScoped` functions in `api/grounding/support.go` so every pre-existing exported signature — everything `gates/` calls — is **byte-for-byte unchanged**. |
| **Fix B** | `extractEntityWords` no longer treats month names / sentence-initial prepositions ("In 2014...", "...in August 2023") as required entities. Scoped to a **new, separate** `claimSideOnlyStopwords` list — see §3 for why this mattered. |
| **consistency** | stage 1 (`cmd/scd/attribute.go`) and stage 2 (`services/agent/backing.go`) call the **identical** `*DocScoped` function family with the **identical** `DocID` — the 207/350 stage-1/stage-2 mismatch this repo shipped once already cannot recur here **by construction**, not by discipline. |
| **safety proof** | `ChunkOrDocumentMentionsAllEntities` is **monotonic**: `docID==""` degenerates to the exact pre-fix check, and a non-empty docID can only ADD passing cases, never remove one. Proved by inspection, confirmed by direct measurement: **0 monotonicity violations across 472 real (claim, answer-chunk) pairs** (§4.3). |
| **mechanism-level measurement** | deterministic replay of the real fixed functions against the 298 frozen triage cases (no LLM, no goldrun noise): entity-guard-zeroed questions **149 → 104, 45 rescued**. §4.3. |
| **goldrun measurement** | FalseRefused (686 gold) **564/686 (82.22%) → 564/686 (82.22%), unchanged**; McNemar b=18, c=18 (exact tie). FalseAnswered (93 negatives) **7/93 (7.53%) → 4/93 (4.30%), improved**; b=4, c=1. §4.4–4.5. |
| **ship criterion** | **NOT cleanly met on the primary metric** — see §5, **CORRECTED by §7**: the primary metric's flatness is real, but §5's own explanation for it (draft-stage noise swallowing the fix's effect) is WRONG for the fix's own targeted cohort. §7 has the right explanation and the resulting recommendation: **ship P19 now** — safety half met, mechanism proven, efficacy gated behind the reserved successor docket (§2), not hidden by noise. |
| 🚨 **what I broke, caught before shipping** | Fix B's first draft added the new stopwords to the SHARED `entityStopwords` list, which also feeds the QUESTION-side guard (`extractPassageEntityWords` → `ExtractQuestionEntitiesFromCorpus`, Tier 1 in `attribute.go`) — the docket's own DIRECTIVE says explicitly "do NOT... alter the question-side guard." Caught by tracing the first after-arm's discordants before drawing any conclusion; corrected (§3.3); the buggy build's run is kept in the evidence archive, labeled superseded, not used for any number in this report. |
| 🚨 **CORRECTED, review pass 1 (2026-09-18)** | §5's "draft noise swallowed it" explanation is wrong for WHY the fix's own 45-question rescued cohort didn't convert. Traced live: 43 of 45 drafted real claims and scored `0.0000` on every candidate; rebuilding the probe from those LIVE drafts and re-running the SAME §4.3 replay tool shows **23 of 43 pass the widened guard**; two (`eq-2`, `eq-x4`) show `used_fallback=true` LIVE — in-run proof the guard passed, since `usedFallback` only ever fires after the Entailer is called, which only happens after `entityGuard` already passed. The guard worked. The whole-chunk challenger entailer then scored **every one of the sampled 23 at exactly `0.0000`** — no near-misses. Full account: §7. |

---

## 2. CONTEXT

<!-- PROSPECTIVE: 24RETR-P19 — widen claim-side entityGuard to chunk-or-document scope, not yet a filed row -->
`ops/24RETR-P19-evidence/` (archived from `/private/tmp/p4-measure` per the docket's own instruction —
see its README) holds the 2026-09-17 FalseRefused-floor triage this docket is built from: of 401 refusals
where a claim was generated but attribution cited nothing, 298 had the answering passage present in the
admitted top-8; a deterministic offline replay of Tier 3's hard-zero guards against those 298 real
(claim, answer-chunk) pairs found 154 explained by claim-side `entityGuard` alone (`fr_triage5.py`,
`api/grounding/triage_guard_probe_test.go`) and 144 by the entailer stage itself — out of scope here,
<!-- PROSPECTIVE: 24RETR-P20 — the entailer-stage bucket, reserved, not yet a filed row -->
reserved as `24RETR-P20`.

---

## 3. WHAT I BUILT

### 3.1 Fix A — `api/grounding/support.go`

`entityGuard`'s old body:

```go
func entityGuard(chunkText, claim string) bool {
	lowerChunk := strings.ToLower(chunkText)
	for _, e := range extractEntityWords(claim) {
		if !strings.Contains(lowerChunk, strings.ToLower(e)) {
			return false
		}
	}
	return true
}
```

New body:

```go
func entityGuard(ctx context.Context, chunkText, claim string) bool {
	return ChunkOrDocumentMentionsAllEntities(chunkText, docIDFromContext(ctx), extractEntityWords(claim))
}
```

`ctx` is the same `context.Context` every one of `entityGuard`'s three call sites (inside
`Veto.ChunkBacksClaim`, `Veto.ChunkEntailmentScore`, `Veto.WholeChunkEntailmentScore`) already threads —
this costs **zero signature changes** to any of those methods. `docIDFromContext` is a package-private
context key, the same "additive, carried on ctx" shape `truncationTracker` already uses in this file for
exactly this reason: **every pre-existing caller — everywhere in `gates/`, every fixture built over
`context.Background()`** — installs no docID, so `docIDFromContext` returns `""`, and
`ChunkOrDocumentMentionsAllEntities(chunkText, "", entities)` is provably identical to the old chunk-only
check (an empty docID's token set is empty, so it can never satisfy an entity the chunk itself doesn't
already contain). **`gates/` was not touched, and did not need to be** — 59 real call sites across 20 gate
test files use the pre-existing 2/3-arg signatures, confirmed unaffected by a full gate build (§4.1).

The two production call sites (stage 1 and stage 2) don't have a `ctx` to hand in — they call the
exported, non-context package functions (`ChunkEntailmentScoreWithFallback`,
`WholeChunkEntailmentScoreWithFallback`, `ChunkBacksClaimWithFallback`, `WholeChunkBacksClaimWithFallback`).
Those exported functions are ALSO frozen (`gates/antipattern` names them as ledger-tracked exports) — so
Fix A adds four new sibling functions instead of changing their signatures:
`ChunkEntailmentScoreWithFallbackDocScoped`, `WholeChunkEntailmentScoreWithFallbackDocScoped`,
`ChunkBacksClaimWithFallbackDocScoped`, `WholeChunkBacksClaimWithFallbackDocScoped` — each mirrors its
non-`DocScoped` sibling exactly, byte for byte, except for installing `docID` onto `ctx` before calling
into the `Veto`. `agent.BackingText` gained one field, `DocID string`, populated once, in
`cmd/scd/verbs.go`'s `backingTextOf` (`DocID: c.DocID`) — the one place both call sites' text already
flows through.

`cmd/scd/attribute.go`'s `scoreOf` (stage 1) and `services/agent/backing.go`'s `backsClaim` (stage 2) now
point at the `DocScoped` siblings, and both are handed `c.DocID` / `bt.DocID` from the SAME
`knowledge.Chunk.DocID` field. This is the CRITICAL CONSISTENCY CONSTRAINT the docket's own directive
names explicitly: this repo has shipped exactly the shape of bug where stage 1 widened and stage 2 didn't
(207 of 350 stage-1 `measured` certifications silently downgraded, `WholeChunkBacksClaim`'s own doc
comment). Here there is no possibility of the two stages diverging on whether the widening applies — they
call the same function family with the same argument.

### 3.2 Fix B — `extractEntityWords` stopwords

`extractEntityWords`'s ordinary-Title-Case branch had no defence against month names or sentence-initial
prepositions: "In 2014, the review found..." extracted `"In"` as a required entity; "...in August 2023"
extracted `"August"`. Neither is a name. Unconditionally-trusted signals (ALL-CAPS, an internal capital)
are unaffected — that branch of `extractEntityWords` is checked before any stopword list.

### 3.3 The scope-leak I caught, and the correction

Fix B's FIRST draft added the new words directly to `entityStopwords`, the list `extractEntityWords`
already used. That list is **shared** — `extractPassageEntityWords` (the question-side, corpus-vocabulary
entity harvest behind `ExtractQuestionEntitiesFromCorpus`, which drives Tier 1 filtering in
`attributeByArgmax`) reads the SAME `entityStopwords` for its own candidate filter. The docket's own
DIRECTIVE says explicitly: *"Do NOT: ... alter the question-side guard."* Adding month names/prepositions
to the shared list would have changed what counts as harvestable question-side vocabulary as a side
effect of a claim-side fix — the exact "accidental cross-contamination" shape this repo's own
`ChunkBacksClaimWithFallbackDocScoped` doc comment already warns about for a different pair of call sites.

I built the first `scd-after` with this bug in place, ran the full before/after goldrun pipeline against
it (~2h40m wall clock: ingest + goldrun), and the result was a **regression** on the primary metric
(FalseRefused 82.2% → 83.4%). Tracing the discordants (§4.2's method, applied to that run) before
concluding anything: the overwhelming majority of "regressed" cases had an **empty drafted answer** in
the after-run (`AnswerText: ""`, `Class: "ungrounded"`) where the before-run had drafted a real, correctly
grounded claim — pure generator non-determinism, nothing to do with any guard. But this did not rule out
the entityStopwords leak as a contributing mechanism, and the DIRECTIVE's prohibition is unconditional
regardless of measured effect size, so I fixed the scoping before drawing any conclusion from that run.

**The fix**: `entityStopwords` is reverted to byte-for-byte its pre-docket content. A new, separate
`claimSideOnlyStopwords` list holds the months/prepositions, consulted ONLY inside `extractEntityWords`
(`slices.Contains(entityStopwords, lower) && !slices.Contains(claimSideOnlyStopwords, lower)` — a
straightforward OR of the two checks). `extractPassageEntityWords` and `isQuestionSideStopword` are now
confirmed, by direct grep of every call site, to consult `entityStopwords` alone — unchanged.

<!-- PROSPECTIVE: 24RETR-P19 — widen claim-side entityGuard to chunk-or-document scope, not yet a filed row -->
`scd-after` was rebuilt from the corrected tree and the after-arm alone was re-run (the before-arm is
unaffected by this fix either way, built from clean committed HEAD, and was reused — saving a redundant
~80-minute ingest). The buggy run's results (evidence archive's `goldrun-v2/after-arm-results-preFix.json`)
are archived, labeled superseded, and no number in this report is drawn from it.

---

## 4. VERIFICATION

### 4.1 Build / vet / test / integrity checks

```
CGO_ENABLED=1 go build ./...                                    # clean
CGO_ENABLED=1 go vet $(go list ./... | grep -v gates/zeroize-staging)  # clean
CGO_ENABLED=1 go test ./api/grounding/... ./cmd/scd/... ./services/agent/...  # ok, ok, ok
sh scripts/citations.sh --check                                  # violations=0
CGO_ENABLED=1 go test -tags gate -run TestG09 ./gates/D0/         # ok (finding-routing integrity)
```

`gates/zeroize-staging` fails to `go vet`/`go test` on this tree **on `main`, unmodified** — confirmed by
stashing this branch's changes and re-running; `undefined: stgwArtefacts` etc., a pre-existing broken
fixture unrelated to this docket, not touched by this diff. `eval` (`TestGoldsetQuestions_WellFormed`,
an "unrecognised category" goldset content issue) and `gates/L2.3` (real-hardware disk-image sweep tests)
also fail identically on a clean `main` stash — confirmed the same way, before doing anything with them.
Full whole-tree `go test -tags gate` run, ~5 minutes, no other package's pass/fail status differs from
the stashed-`main` baseline.

### 4.2 Unit tests added

`api/grounding/entity_test.go` — Fix A: `TestEntityGuard_DocScoped_ClaimRestatesDocumentIdentity_
ChunkBodyLacksIt_PassesViaDocID` (the measured failure shape, docID="" refuses / real docID passes),
`TestEntityGuard_DocScoped_CrossEntityFabricationStillRefuses` (anti-fabrication control: an entity in
neither chunk nor docID must still refuse), `TestChunkEntailmentScoreWithFallbackDocScoped_
ProductionWiring` (the actual wired entry point, isolated from the lexical stub's own separate
content-coverage check via a stub Entailer that always certifies — proves the guard, not the entailer, is
what changed). Fix B: `TestExtractEntityWords_MonthNamesAndPrepositionsExcluded`,
`TestEntityGuard_MonthNameAndSentenceInitialPreposition_DoNotRequireChunkToRestateThem`.

### 4.3 Mechanism-level measurement (deterministic, no LLM/goldrun noise)

<!-- PROSPECTIVE: 24RETR-P19 — widen claim-side entityGuard to chunk-or-document scope, not yet a filed row -->
`ops/24RETR-P19-evidence/mechanism-probe/replay_entity_guard.go` calls the REAL exported functions
(`ExtractEntityWords`, `ChunkMentionsAllEntities`, `ChunkOrDocumentMentionsAllEntities` — not a
reimplementation) against the 298 frozen triage cases, augmented with each admitted chunk's real `doc_id`
(looked up from `corpus-after-copy.db`, the same corpus DB the original triage used). Per-question
bucketing matches `triage_guard_probe_test.go`'s own logic exactly: a question is "entity-guard-zeroed"
iff EVERY (claim, answer-chunk) pair fails the guard.

```
questions (of 298 total): old entity-guard-zeroed=149  new entity-guard-zeroed=104
RESCUED at the guard level: 45
MONOTONICITY VIOLATIONS (old NOT zeroed, new zeroed -- should be 0): 0
```

149 is close to (not identical to) the docket's own cited 154 — expected: this replay uses the real
`ChunkMentionsAllEntities`/`ChunkOrDocumentMentionsAllEntities` bucketing exactly, where the original
`fr_triage5.py` triage used its own Python reimplementation of the same idea. **Zero monotonicity
violations across 472 real (claim, answer-chunk) pairs** confirms by direct measurement what the code
already guarantees by construction: this widening can only ever ADMIT a case the old guard refused, never
the reverse — the safety-relevant half of this fix is not a probabilistic claim.

**45 of 149 (30%) rescued, not "up to 154."** The DocID rescue only fires when a missing entity word is
literally a token of the document's OWN filename — many entity words in real claims are generic terms
("Judicial", "Commissioner") that were never going to appear in a filename regardless. This is an expected
structural ceiling on the mechanism, not a defect: `ChunkOrDocumentMentionsAllEntities`'s own doc comment
already states the scope is "the identity string only, never the parent document's full text" — a
deliberately narrow rescue.

This replay uses each chunk's narrow `corpus_chunk.text`, not `bt.Primary`/`ParentText` (the larger
enclosing section production actually scores against when one exists) — the SAME caveat
`TestChunkOrDocumentMentionsAllEntities`'s own doc comment already states for the original v1.1
measurement. Production's real rescue rate is likely equal to or higher than 45/149, not lower — a wider
premise can only add more chances for the entity word to already be present in the chunk-only path too.

### 4.4 Goldrun measurement — before/after, 686 gold + 93 negative

<!-- PROSPECTIVE: 24RETR-P19 — widen claim-side entityGuard to chunk-or-document scope, not yet a filed row -->
Full two-arm pipeline via the real `/v1/provision/ingest` path, real corpus
(`/Users/dave/code/ai-root/corpus-deploy-flat`, 43,772 chunks, byte-identical staging DB both arms —
ingestion is untouched by this docket). Before = `scd` built from committed `667bc7e16`. After = `scd`
built from the corrected tree (§3.3). Detail, logs, and the driver script are in the evidence archive's
`goldrun-v2/` subdirectory.

| metric | before | after | delta |
|---|---|---|---|
| FalseRefused (gold, n=686) | 564 (82.22%) | 564 (82.22%) | **0** |
| — of which `Class=ungrounded` | 498 (72.59%) | 482 (70.26%) | −16 (−2.3pp) |
| FalseAnswered (negatives, n=93) | 7 (7.53%) | 4 (4.30%) | **−3.2pp (better)** |

McNemar, FalseRefused: **b (fixed) = 18, c (regressed) = 18** — an exact tie. χ² = 0, p = 1.0. No
detectable net movement at this metric's own noise level.

McNemar, FalseAnswered: **b (fixed) = 4, c (regressed) = 1**. Well inside the historical same-config
discordant floor this docket's own ship criterion cites (6.1%, 95% CI 2.6–13.5%) and directionally
favorable.

### 4.5 Every discordant traced by execution, not taken at face value

**FalseRefused, fixed (18):** `chatham-countermeasures-1`, `iiss-europe-defence-2`, `rusi-osint-2`,
`rusi-cyber-proliferation-2`, `ncsc-review2024-6`, `ncsc-review2025-3`, `jccn125-2`, `jcn218-1`,
`jdp01-2`, `medopc-1`, `medopc-2`, `ipa-bulkacq-4`, `notices-1`, `jdp200-x6`, `jdp020-x4`, `ipa-ic-x1`,
`notices-x2`, `nss-x3`.

**FalseRefused, regressed (18):** `chatham-nuclear-cyber-4`, `geostrategy-deterrence-2`,
`iiss-europe-defence-4`, `jdp01-1`, `ipco2022-1`, `isc2018-3`, `comms-8`, `sdr-1`,
`chatham-nuclear-cyber-x2`, `geostrategy-britains-world-x6`, `ipa-bulkacq-x2`, `isc-iran-x1`,
`isc-russia-x1`, `five-eyes-completeness-1`, `geostrategy-britains-world-x6-lc`, `jdp01-4-lc`,
`jdp020-x4-lc`, `notices-x2-lc`.

Sampled by execution (the same shape traced on the pre-fix run's own discordants, §3.3): of the regressed
set, the pattern that dominates is **the after-run drafted a claim with different wording or a different
number than the before-run** (`FalseRefused` is `Class != measured OR answer text doesn't contain the
exact gold-fact substring` — `eval/goldrun.go`'s own definition) — e.g. `contest-2`-shaped cases where
`Class=measured` in BOTH runs, cited correctly in both, and the only difference is the served number
(one run says "39", the other "43") — a DRAFT-STAGE content-accuracy variance, upstream of and unrelated
to `entityGuard`. Restricting to the 163-of-686 questions where BOTH runs drafted a non-empty answer (the
subset where draft-presence noise is controlled for) leaves only 6 discordant total (2 fixed, 4
regressed) — consistent with the same generation-content noise, not a code-caused regression: none of the
4 regressed-within-both-drafted cases show `entityGuard` refusing a claim whose entities were genuinely
absent from both chunk and docID; they show paraphrase/number mismatches against the strict gold-fact
substring check.

**FalseAnswered, fixed (4):** `chatham-uk-china-strategy-2025-neg5`,
`jcn-3-21-future-joint-personnel-recovery-neg26`, `isc-special-report-extreme-right-wing-te-neg56`,
`isc-special-report-china-2023-neg81`.

**FalseAnswered, regressed (1):** `ipco-annual-report-2024-neg51`. Traced: the after-run's served claim
("The Investigatory Powers Tribunal has a Judicial Commissioner and is referred to as the 'Tribunal' in
multiple entries.") is NOT the negative control's own `trap_claim` ("...has 13 members") — the model
avoided the fabricated number entirely and instead produced a vaguer, largely-true statement that
`Class=measured` graded. Its entity words ("Investigatory", "Powers", "Tribunal", "Judicial",
"Commissioner") are ordinary vocabulary of the cited passage — present in the chunk text directly, not
rescued via docID — so this is not attributable to Fix A's widening; it reads as ordinary generation
variance in which claim got drafted this run.

---

## 5. SHIP CRITERION — HONEST ASSESSMENT, NOT A RECOMMENDATION TO SHIP

**SUPERSEDED BY §7 (review pass 1, 2026-09-18) — kept verbatim below for the record, not deleted, per
this repo's own convention (see `TestChunkOrDocumentMentionsAllEntities`'s own "CORRECTED 2026-09-04"
precedent).** Point 1's OBSERVATION (FalseRefused shows no net movement) is still correct and still
measured correctly. Point 1's EXPLANATION (that draft-stage non-determinism is what swallowed the fix's
own effect) is WRONG — §7 traced the fix's own 45-question rescued cohort specifically and found a
DIFFERENT, more specific mechanism: the cohort cleared the widened guard live and was zeroed by the
entailer stage behind it, not by generation noise. The recommendation this section draws (a noise-
controlled remeasurement) is withdrawn; §7 has the corrected recommendation.

The docket's own two-sided bar:

1. **FalseRefused drops materially** (ceiling: up to 154 recoveries, "82.4% → ~60%"). **NOT MET on the
   goldrun's own primary metric** — 82.22% → 82.22%, an exact McNemar tie. This is traced, not merely
   observed: §4.3's deterministic mechanism-level replay proves the widened guard DOES rescue 45 of 149
   real triaged cases (30%), and the raw `Class=ungrounded` count DID move favorably in the SAME direction
   twice, independently, across both the buggy and the corrected after-run (498→483 and 498→482) — but a
   45-question, mechanism-level effect (6.6% of the 686-question gold set, at most, and less once
   draft-stage variance is layered on) is smaller than the LLM draft-stage non-determinism this evaluation
   protocol does not control for: §4.5 measured **72 of 686 gold questions flip between "drafted nothing"
   and "drafted something" across this single before/after pair**, entirely independent of any code
   change (this repo's own `docs/00` §6 already documents the underlying cause: "the SAME question, three
   identical requests, three different claims"). This is NOT the "stage-2 consistency was missed" failure
   mode the docket's own instructions warn to check for — §3.1 shows stage-1/stage-2 parity is structural,
   not a matter of discipline, and the trace found no case where a candidate cleared 0.5 in
   `attribution-candidate-trace` yet the claim was still refused for an entity-guard reason.
2. **FalseAnswered must not rise beyond noise.** **MET, and improved**: 7.53% → 4.30%, inside the
   6.1%/95%CI-2.6–13.5% historical floor the docket cites, McNemar b=4/c=1. No stop-and-report trigger on
   the safety half.

**What this measurement can and cannot support:** it supports that the code is CORRECT (unit-tested,
monotonically safe by construction and by direct measurement) and SAFE to ship on the anti-fabrication
axis (FalseAnswered improved, not regressed). It does NOT, by itself, demonstrate the goldrun-level
efficacy gain the docket's ceiling estimate anticipated — not because the mechanism doesn't work (§4.3
proves it does, deterministically), but because this evaluation protocol's own noise floor on the
end-to-end metric is large enough to swamp an effect of this size in a single unpaired before/after run.
Resolving that would need either a same-config noise-floor baseline (repeat the AFTER binary against
itself) or several paired runs averaged, per this repo's own convention elsewhere (`eval/baselines/`'s
"noise-run1"/"noise-run2" precedent) — not attempted here given the ~2h40m-per-arm cost already spent on
two pipeline runs. I am reporting this rather than re-running a third time or tuning anything to make the
top-line number move, per the docket's own "stop and report rather than tune" posture, applied here to
the efficacy half rather than the safety half it was written for.

---

## 6. COMMIT PLAN

<!-- PROSPECTIVE: 24RETR-P19 — widen claim-side entityGuard to chunk-or-document scope, not yet a filed row -->
**EXECUTED** (this section was written before committing; updated with hashes, plan unchanged):
`11b3bc4fd` (evidence), `850ab8775` (instrumentation), `56efcee6f` (fix), `05d5baf50` (this report).
§7 and its own evidence (the archive's `review-1/` subdirectory) landed in a separate follow-up
commit, after review pass 1 — the correction is not folded backward into these four.

Per the docket: commit only after measurement, instrumentation kept separate from the behavioural fix.

<!-- PROSPECTIVE: 24RETR-P19 — widen claim-side entityGuard to chunk-or-document scope, not yet a filed row -->
1. `ops/24RETR-P19-evidence/` — the archived triage evidence, the goldrun-v2 measurement, and the
   mechanism-probe (evidence/documentation only, no code).
2. Instrumentation: `cmd/scd/attribute.go`'s `attribution-candidate-trace` line +
   `api/grounding/triage_guard_probe_test.go` (score-neutral, pre-existing in the working tree before
   this docket's own edits).
3. The behavioural fix: Fix A + Fix B + their unit tests (`api/grounding/support.go`,
   `cmd/scd/attribute.go`'s `scoreOf`/`scoreCandidates` DocID threading, `cmd/scd/verbs.go`,
   `services/agent/backing.go`, `api/grounding/entity_test.go`) — reviewable as one diff, independent of
   the trace instrumentation.
4. This report.

---

## 7. CORRECTION — REVIEW PASS 1 (2026-09-18): the rescued cohort's actual fate, and why §5's
   explanation was wrong

A reviewer traced the live after-run fate of all 45 IDs `§4.3`'s deterministic replay found
guard-rescued, rather than accepting §5's "draft-stage noise swallowed it" explanation at face value.
<!-- PROSPECTIVE: 24RETR-P19 — widen claim-side entityGuard to chunk-or-document scope, not yet a filed row -->
**Everything below is independently reproduced by the builder** (same tools, same inputs, same
outputs, byte for byte) before amending this report — not merely relayed from the review. Evidence
is in the archive's `review-1/` subdirectory.

### 7.1 The 45 didn't drown in draft-presence noise — they drafted, and cleared the guard, live

Of the 45 rescued IDs (§4.3), **43 drafted a real claim in the live after-run and scored every
candidate at exactly `0.0000`** (`review-1/p19_review.py`). That rules out the §4.5-style "empty
draft" explanation for THIS specific cohort — these questions are not among the ~72 empty-draft
flips §5 pointed to. One more (`ncsc-review2023-6`) looked at first like a downstream veto (a 0.997
score appeared in its funnel trace) but tracing the verifier-trace lines shows that 0.997 belongs to
an UNRELATED claim on the same question (a percentage-increase claim the guard was never asked
about) — the actual number-bearing claim the guard rescued scored `0.0000` on every candidate,
exactly like the other 43. The last one (`jdp200-2`) is genuine draft-content variance
(`Class=measured` but the wrong fact). **44 of 45, not "43 of 45," show the same zero-on-every-
candidate shape.**

### 7.2 Rebuilding the probe from the LIVE drafts: 23 of 43 pass the widened guard

`§4.3`'s replay tool (`mechanism-probe/replay_entity_guard.go`, unmodified) was re-run against a
probe rebuilt from the live after-run's OWN drafted claims + the live admitted chunks' real text and
`doc_id` (`review-1/build_live_probe.py` → `live-claims-probe.json`) — the apples-to-apples question
"does the widened guard rescue the ACTUAL drafts this run produced," not just the historical frozen
triage claims:

```
questions (of 43 total in probe): old entity-guard-zeroed=29  new entity-guard-zeroed=6
RESCUED at the guard level (old zeroed, new not): 23
MONOTONICITY VIOLATIONS: 0
```

**The guard worked on the live drafts, at a similar rate to the frozen triage (23/43 ≈ 53%, vs
45/149 ≈ 30% on the frozen set — plausibly higher here because live drafts more often literally
restate the question's own document-identity framing than the frozen historical claims did).**

### 7.3 In-run proof, not just offline replay: `eq-2` and `eq-x4`

Two of the 23, `eq-2` and `eq-x4`, show `used_fallback=true` in the REAL `attribution-candidate-
trace` log from the real run (`review-1/p19_fallback_check.py`). `usedFallback` is only ever `true`
after `ChunkEntailmentScoreTruncatedDocScoped`'s primary-premise `Entails` call returns
`ErrWouldTruncate` — which happens strictly AFTER `entityGuard` has already passed (`entityGuard` is
the first precondition `ChunkEntailmentScore`/`WholeChunkEntailmentScore` checks, before the
Entailer is ever called; §3.1). These two are not inferred from a second, independent
reimplementation of the guard — they are the real production code, in the real production run,
proving the widened guard passed live.

### 7.4 What actually stopped them: the whole-chunk challenger entailer, flatly, no near-misses

<!-- PROSPECTIVE: 24RETR-P20 — the entailer-stage bucket, reserved, not yet a filed row -->
Of the 23 live-guard-passing IDs, **zero have any candidate score in `(0, 0.5)`** — none are "close
but under threshold." Every one is either an outright `0.0000` or resolved via the fallback retry
described above. **The claims cleared the guard and the challenger entailer scored them
non-entailment anyway, at this rate with no exceptions in the sample.** This is the reserved
successor's own territory (§2's "144 by the entailer stage itself, out of scope here") — the
rescued cohort didn't get lost in noise, it transferred from the guard bucket into the entailer
bucket.

### 7.5 What this means for §5's explanation, precisely

§5's draft-noise account remains correct for what it was measured against: the GENERAL 18/18
McNemar churn across the whole 686-question gold set is dominated by generation variance unrelated
to any guard (§4.5's own trace of `contest-2`-shaped number/wording mismatches, and the ~72
empty-draft flips, are real and unaffected by this correction). What was wrong is applying that same
explanation to the FIX'S OWN targeted cohort specifically — a different, smaller, mechanism-
identified population that this section shows behaves differently: not silent in noise, but visibly
stopped by a second, identifiable wall.

This also revises one specific claim in the original §5: "the raw `Class=ungrounded` count DID move
favorably... in the SAME direction... (498→483 and 498→482)" was offered as corroborating evidence
of the fix's effect. It isn't — §7.1 shows 44 of the 45 rescued IDs stayed `ungrounded` in the live
run regardless (zeroed by the entailer, not admitted), so that raw count's small favorable shift is
not attributable to Fix A's own mechanism; it is coincidental movement from unrelated questions. The
mechanism-level proof that Fix A works stands entirely on §4.3's and this section's guard-level
replay, not on that raw count.

### 7.6 Corrected recommendation

<!-- PROSPECTIVE: 24RETR-P19 — widen claim-side entityGuard to chunk-or-document scope, not yet a filed row -->
**Ship this docket on its actual, verified merits**, in place of §5's noise-controlled-remeasurement
recommendation:

- FalseAnswered improved (7.53% → 4.30%), the ship criterion's safety half, cleanly met.
- The guard mechanism is correct, monotonically safe by construction AND by direct measurement (0
  violations across 472 + 43 real pairs, two independent probe runs), and now proven — twice, once
  offline and once in-run — to actually widen what clears attribution's first gate.
- The efficacy half was never going to show up in `FalseRefused` on its own: it is a HARD
<!-- PROSPECTIVE: 24RETR-P20 — the entailer-stage bucket, reserved, not yet a filed row -->
  PRECONDITION for `24RETR-P20`'s gains, not a competing, independently-measurable effect. A claim
  that never clears the guard never reaches the entailer to be counted as a win either way. Re-running
  the goldrun pipeline again — noise-controlled or not — cannot show an efficacy gain that is
  structurally gated behind a fix that has not shipped yet. Efficacy should be measured JOINTLY with
  the reserved successor, not chased separately here.

<!-- PROSPECTIVE: 24RETR-P20 — the entailer-stage bucket, reserved, not yet a filed row -->
**The reserved successor's spec is now sharper than "144 stable false-refusals, entailer stage, out
of scope":**

- Its cohort is the pre-existing 144 PLUS the questions this docket's own guard widening newly
  exposes to the entailer (§7.2's live measurement: on the order of 23–43 per run, likely more in
  production where `Primary`/`ParentText` is used rather than this replay's narrower
  `corpus_chunk.text`, §4.3's own caveat).
- `eq-2` and `eq-x4` are pinned, in-run, reproducible proof cases: guard passes, entailer zeroes,
  confirmed by `used_fallback=true` in the real log — a stronger starting fixture than any
  offline-only construction.
<!-- PROSPECTIVE: 24RETR-P20 — the entailer-stage bucket, reserved, not yet a filed row -->
- **First task, before any entailer-behavior fix is attempted**: add a `zero_reason` field to
  `attribution-candidate-trace` (guard-zero vs non-entailment vs error vs truncation) — this whole
  review required an offline replay against raw logs to answer a question the trace line should
  answer directly. §7.1–7.4 is exactly the kind of investigation a `zero_reason` field would make a
  `grep`.

<!-- PROSPECTIVE: 24RETR-P20 — the entailer-stage bucket, reserved, not yet a filed row -->
**One open question for the reserved successor's own framing, not resolved here:** the whole-chunk
challenger entailer returning non-entailment on guard-passing, correct-claim pairs against
doctrine/table premises, at this rate, is either a premise-length/format problem (whole-chunk
premises on dense legal/policy documents may exceed what the challenger was characterized on) or a
challenger-calibration problem (the bake-off that adopted it, `24RETR-P4` Phase 1, may not have been
characterized on statute/table-shaped premises specifically). Pulling the bake-off's own numbers for
premises of this shape, before designing any fix, is the natural first step — not investigated here,
named so it isn't silently assumed.

<!-- PROSPECTIVE: 24RETR-P19 — widen claim-side entityGuard to chunk-or-document scope, not yet a filed row -->
Evidence: the archive's `review-1/` subdirectory (reviewer's own artifacts, reproduced by the
builder; see its README for exactly what each file shows and how to reproduce it again).
