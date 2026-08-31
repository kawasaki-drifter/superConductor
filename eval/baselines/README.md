# Retrieval baseline — 2026-08-28

**The number every subsequent retrieval change is measured against.**

Run: P1 harness, 330 questions, real 71-document corpus, end-to-end through the served `/v1/ask`
path. Raw per-question detail in `2026-08-28-baseline-results.json`; run log in
`2026-08-28-baseline.log`.

## Headline

**False-refusal rate: 86.4%** — on a corpus that answers the questions.

| category | rate |
|---|---|
| table | 93.1% |
| operator-phrased | 90.7% |
| prose | 80.7% |

## Where the failures are

Of 285 false-refused questions:

| class | n | share | meaning |
|---|---|---|---|
| `ungrounded` | 248 | **87%** | evidence never reached the generator, or was retrieved and never cited |
| `measured`, gold fact missing | 37 | 13% | something was cited — not the right thing |

**The dominant failure is retrieval and attribution miss, not the veto suppressing a correct
answer.** That is `24RETR-P3`'s diagnosis confirmed with numbers rather than inferred from code:
production retrieval is single-arm BM25 cut at 5, with the dense arm embedded at ingest and never
read, and no reranker. `table` scoring worst is the expected consequence — a table row is the
weakest possible signal for a lexical retriever.

## The metric gap, measured

`LooksLikeRefusal` disagreed with `FalseRefused` on **285 of 330 questions**.

Every failure in this run was an `ungrounded` does-not-state answer or a wrong-fact `measured`. Not
one chatbot-decline phrase. **The old metric would have scored this run as essentially perfect.**

That is not an imprecise metric — it is one structurally incapable of detecting this system's only
failure mode, because it matches decline phrasing and explicitly excludes does-not-state outcomes.
Every refusal measurement previously taken through it was measuring something else.

## What this settles

The veto false-positive class — the entire subject of the 2026-08-25 and 2026-08-27 sessions
(`24GROUND-P30`, `P33`, `P34`, `P35`, the attribution-turn deletion, the AND-gate hardening) — is
**13% of the problem**. Those findings are real and the fixes were correct. They were also the
minority failure mode the whole time, worked on while 87% of the loss sat upstream in a retrieval
stage that was never fully wired.

Do not read this as the downstream work being wasted; read it as the reason the harness exists.
Judgement about where the problem lies was wrong for three sessions running, and nothing in the
system could contradict it until this run.

## Run 2 — 2026-08-28, W2 (A3 + A4 + A7)

`ab44684d0`. One re-provision bundling: embed `retrieval_text` rather than `chunk_text` (A3);
`porter unicode61` tokenizer in both schema copies (A4); deleted the corpus-wide
`re.sub(r"\[\d+\]", "", text)` citation strip in `_read_pdf` (A7).

| metric | baseline | W2 | delta |
|---|---|---|---|
| overall | 86.4% | **84.5%** | −1.9pp |
| table | 93.1% | **86.2%** | −6.9pp |
| operator-phrased | 90.7% | **88.7%** | −2.0pp |
| prose | 80.7% | 80.0% | −0.7pp |
| ungrounded / measured-wrong | 248/37 (87/13) | 248/31 (89/11) | stable |
| LooksLikeRefusal disagreement | 285/330 | 279/330 | consistent |

Every category improved or held; none regressed.

**Attribution of the gain, stated as inference not measurement.** The components landed in one
rebuild and cannot be cleanly separated. `table` improving most (−6.9pp) points at A3: a bare
`| Go | **1.26.4** |` row now embeds with its heading and header context instead of as near-noise.
A4's stemming would be expected to help all categories roughly evenly rather than concentrate on
tables, and A7 touches only documents carrying bracketed citations. Directionally consistent with
A3 being the largest contributor — not established by this run.

**The caveat that governs how to read this.** Production still has no dense arm (A1/A2 is step 3,
unbuilt). This entire improvement comes from the BM25/FTS arm getting a stemmer and better-formed
`retrieval_text`, plus A7 no longer corrupting bracketed content. **A3's real purpose — making the
dense arm able to find a table row — is not yet exercised at all.** The embedded text is now
correct; nothing reads it. Expect a second, larger movement on `table` when the dense arm is wired,
from the same change.

Raw: `2026-08-28-w2-results.json`, log `2026-08-28-w2.log`.

## Run 3 — 2026-08-30, W3 sampled read (dense + BM25 → RRF → cross-encoder rerank)

Per Dave's 2026-08-30 DECISION ("26AUG-RET eval harness: sampled read before full run"): the
newly-wired two-arm funnel measured at 18-38s/ask (vs ~7s pre-funnel), making the full
330-question harness a multi-hour run. Sample first, gate the full run on the result.

**Sample:** 55 questions, stratified from the 330-question gold set (`table` 8, `operator-phrased`
24, `prose` 23 — construction and rationale in `eval/goldset/sample-w3-55.md`). Run against the
funnel exactly as configured — `wideK=75` unchanged, no reranker-input truncation, no other funnel
parameter touched for this pass. Raw: `2026-08-30-w3-sample-results.json`, log
`2026-08-30-w3-sample.log`.

**Metric direction (checked against the code, not memory).** `eval.FalseRefused`/
`FalseRefusalRateGold` (`eval/goldrun.go`) is a **failure rate — higher is worse**: a question is
"false-refused" iff `class != "measured"` OR the answer omits the gold fact, and the rate is the
share of questions meeting that condition. Every percentage below follows that convention; the
labels in the table were not inverted.

**W2 comparability.** `eval/baselines/2026-08-28-w2-results.json` carries per-question results for
all 330 questions, including all 55 in this sample — so the table below is the exact same 55
questions scored under both funnels, not a sample-vs-population comparison:

| category | W2 (these 55) | W3 (these 55) | delta |
|---|---|---|---|
| table | 87.5% (n=8) | 87.5% (n=8) | 0.0pp — flat |
| operator-phrased | 91.7% (n=24) | 87.5% (n=24) | −4.2pp — improvement |
| prose | 69.6% (n=23) | 95.7% (n=23) | **+26.1pp — regression** |
| **overall** | **81.8% (n=55)** | **90.9% (n=55)** | **+9.1pp — regression** |

(This sample's own W2 rate differs from the 330-question population aggregate in the Run 2 table
above — 69.6% vs 80.0% for `prose` — because stratified sampling drew a subset that happened to be
easier than average for W2. The apples-to-apples comparison above is the one to trust; it makes the
regression *larger*, not smaller, than the population-aggregate comparison first reported.)

**Gate result: REGRESSION, confirmed under the corrected, apples-to-apples metric. The full
330-question run is NOT launched.** `table` is exactly flat (not the movement the review predicted
from the dense arm) and `operator-phrased` improved; `prose` — the category BM25-alone already
handled best — is where the whole regression lives.

**Prose flip list, per-question, W2 vs W3 (23 questions):** 16 failed in both, 1 passed in both,
**0 were fixed by the funnel**, and **6 flipped from passing to failing**:
`geostrategy-deterrence-3`, `isa1994-4`, `isc-china-1`, `isc-russia-1`, `jcn321-1`,
`rusi-gbad-c2-3`. Partitioning those 6 by whether the served answer text states the gold fact
(the same predicate `FalseRefused` itself uses — a text-level proxy, not a chunk-level retrieval
trace, since `ServedAnswer.RetrievedIDs` isn't wired):

- **3 retrieval/extraction misses** (`geostrategy-deterrence-3`, `isa1994-4`, `rusi-gbad-c2-3`) —
  the answer never states the correct fact at all (a wrong or absent value); the fact did not reach
  the generator correctly, whatever the cause upstream.
- **2 veto-blocks-a-correct-claim** (`isc-russia-1`, `jcn321-1`) — the answer states the gold fact
  and is still refused. See the isolation below: both reproduce **directly against the canonical
  gold passage**, with no retrieval involved at all.
- **1 measured-but-wrong** (`isc-china-1`) — `class=measured` (the veto passed), but the cited
  content doesn't state what the claim asserts. Not a veto block and not a clean retrieval miss;
  a third shape neither of Dave's two buckets covers cleanly.

No funnel-arm errors anywhere in `target.log` for the whole run (zero BM25/dense/embed failures);
every `funnel-instrument` line fired for all 55 questions at both stores. `eq-8` (table) hit the
harness's 120s timeout with both its funnel-instrument lines logged normally 13s apart — the hang
is downstream of retrieval, consistent with the already-known reranker latency tail.

### `comms-3` isolation (Dave's DIRECTIVE, 2026-08-30, step 3)

`comms-3` ("How many soldiers were needed to crew a VSC 501 satellite terminal...") was picked as
the anchor case from spot-checking, not from the flip list above — **it fails identically in both
W2 and W3** (`both_fail`, not a new regression). It is still the clearest specimen of
veto-blocks-a-correct-claim, so the isolation below is about that failure mode generally, not about
something the funnel newly broke.

**Standalone reproduction, no retrieval, no funnel, no corpus.** A throwaway probe
(`cmd/probe-cbc`, deleted after use) activated the real pinned NLI entailer directly and asked
`grounding.ChunkBacksClaim`/`ChunkEntailmentScoreTruncated` whether the REAL gold
`answering_passage` backs the REAL served claim text, for `comms-3` and the two other
veto-blocks-a-correct-claim flips:

| id | where it's refused | mechanism |
|---|---|---|
| `comms-3` | the Entailer itself | argmax label = Neutral, raw entailment probability **0.0054** (0.54%) for a near-verbatim paraphrase — a genuine model-quality gap in the interim `nli-deberta-v3-small`, not a guard or a kept-set artifact |
| `isc-russia-1` | `entityGuard` | the claim adds attribution the passage doesn't contain ("cited by the UK Intelligence and Security Committee (ISC) report") — 5 entity-words (`UK`, `Intelligence`, `Security`, `Committee`, `ISC`) present in the claim, absent from the passage. Arguably the guard working as designed against generator over-elaboration, not a bug. |
| `jcn321-1` | `entityGuard` | a genuine tokenization bug: the claim says "The **UK's** Joint Personnel Recovery Centre," the passage says "the **UK** hub." `extractEntityWords` doesn't strip the possessive `'s`, so the literal substring check for `"uk's"` fails against a chunk that plainly contains `"uk"`. Confirmed directly: `"uk's" in chunk.lower()` → `False`, `"uk" in chunk.lower()` → `True`. |

All three reproduce against the **canonical passage text**, entirely independent of retrieval, the
reranker, or kept-set size — this is evidence the veto layer's weaknesses here are **pre-existing**,
not introduced by this funnel arc. What the funnel plausibly changed is exposure: wider retrieval
(`wideK=75`, both arms) means more claims now state the correct fact at all, which means more of
them reach these two pre-existing veto weaknesses to be rejected by.

**Live isolation, step 3a (deterministic repro, one variable).** `comms-3` was rerun live twice on
the same boot — `RerankedMax` unchanged at its shipped value (8), then capped to 5 via a
per-call-read override file (`cmd/scd/attribute.go`'s `diagnosticRerankedMax`, reverted after use;
see below) — with `wideK`, fusion, and ordering all untouched:

| kept-set (k) | class | answer |
|---|---|---|
| 8 (shipped) | `ungrounded` | "A VSC 501 satellite terminal could be made operational within 15 minutes with a crew of two soldiers." |
| 5 (probe) | `ungrounded` | "A VSC 501 satellite terminal could be made operational with a crew of two soldiers, and it could be set up to provide communications within 15 minutes." |

**Still fails at k=5, identically.** Per Dave's own decision tree (step 3b): this points at
"ordering or `ChunkBacksClaim` logic itself," not the wider kept-set — confirming the standalone
result above rather than contradicting it. The wider post-rerank cut (k=8 vs the old k=5) is
**not** implicated in this failure.

**Diagnostic-only, reverted, does not ship.** The debug tracing (`api/grounding/support.go`,
`cmd/scd/attribute.go`) and the `RerankedMax` override (`cmd/scd/verbs.go`) were gated on marker
files (`/tmp/sc-debug-chunkbacksclaim`, `/tmp/sc-rerank-max-override`), absent by default and
inert on every non-diagnostic boot. All three files were reverted to their pre-probe state (`git
diff` confirms zero residual change on two of them; `verbs.go`'s remaining diff is the earlier,
unrelated `FinalMax`→`RerankedMax` funnel-wiring change from earlier this arc, not probe residue).
`cmd/probe-cbc` was deleted. `citations.sh --check` and `TestG09` both pass post-revert.

**Corrected earlier claims.** The initial version of this report speculated that `comms-3`'s
kept-set size and RRF-fused ordering were a "plausible interaction point," and separately flagged a
`dcp-3` cross-store-crowding signature as a newly-reproducible wiring defect. The kept-set
speculation is now measured, not just corrected: k=5 does not fix it, so kept-set size is ruled
out for this case specifically. The `dcp-3` crowding observation (1/55) was not re-examined in this
pass and stands as reported — a real, separate finding, not touched by this isolation.

**Superseded by the chunk-identity instrumentation below.** The "kept-set size" hypothesis above
was probed with the live k=5/k=8 A/B — that specific mechanism was ruled out for `comms-3`. But the
BROADER question ("is the reranker dropping gold passages retrieval actually found") needed
per-candidate rank data this report didn't have yet. It exists now — see below, and the conclusion
changes.

## Chunk-identity instrumentation (Dave's DIRECTIVE, 2026-08-31, step 0)

`cmd/scd/verbs_prod.go`'s `retrieveFunnel` now logs one `funnel-trace` line per fused candidate:
chunk id, BM25 rank (or absent), dense rank (or absent), post-RRF rank, post-rerank rank and score,
and whether it survived the k-cut. Score-neutral: `services/knowledge/rerank.go`'s
`RerankAndTrimTraced` computes the full scored order once (the same single reranker pass
`RerankAndTrim` always made) and exposes it instead of discarding it; `RerankAndTrim` itself now
delegates to the traced version and is behaviourally identical (existing unit tests confirm byte-
for-byte). This ships — it's observability, not a funnel change — and gates the full 330 run per
the directive: untraceable results aren't results.

## Steps 1a/1b — live read-only probes, corrected classification

**Method:** for each miss, a query built from the gold `answering_passage` (near-verbatim) was sent
to the live `/v1/ask` to identify the gold chunk's ID (by which candidate the reranker or BM25
ranks top for that near-exact wording), then the REAL question was asked and that same chunk ID's
`funnel-trace` line was read off `target.log`. No corpus access outside the served path; no new
persistent instrumentation beyond Step 0.

| id | gold chunk | bm25 | dense | rrf | **rerank** | **kept** | verdict |
|---|---|---|---|---|---|---|---|
| `isa1994-4` | `ea31f86f...` | 7 | 1 | **1** | **44** | **false** | **Reranker loss** |
| `rusi-gbad-c2-3` | `fcb8978129...` | 1 | 1 | **1** | **20** | **false** | **Reranker loss** |
| `geostrategy-deterrence-3` | `d0124fdee9...` | 1 | 9 | 4 | 6 | **true** | Generation/veto-layer failure (chunk reached the generator; matches `comms-3`'s shape) |

**Two of three sampled misses are the reranker discarding a candidate that was rank-1 after fusion
— unambiguous by both arms, not a marginal call.** This is measured, not inferred, and it is
exactly the condition the DIRECTIVE named for reopening the lineup decision: *"If the reranker is
losing gold passages BM25 kept, the lineup decision reopens before we spend 4.5 hours measuring an
interim component."* Two-for-two on a three-case sample is why the full run stays parked pending
your call, independent of everything else in this report.

**Step 1b confirmed the restated-variant hypothesis directly**, not just by inference: a query
built from the ISC China report's "Scale" section (¶62: *"...in excess of \*\*\* personnel...not
necessarily straightforward to identify which parts...are targeted at the UK..."*) reranked chunk
`26f9e912...` to rank 1 — the exact id `isc-china-1` was cited to. That passage never states the
UK-comparison the gold passage (¶8) states outright. The citation is genuine; it just names a real
restatement of the finding that happens to omit the specific clause the served claim denies exists.

## Steps 2a/2b — fenced fixes, shipped

Both measured on the identical 55-sample against a freshly re-ingested corpus (a fresh ingest and
separate live boot are the only way a code change can be exercised here — see the methodology note
below on what that costs the comparison's precision).

**2a — `entityGuard` possessive fix, extended.** `stripPossessive` (`api/grounding/support.go`) now
strips both spellings of the possessive: `'s`/`’s` (shipped in the prior pass) and the bare trailing
apostrophe on an already-plural possessive (`"Marines'"`, `"Committees'"` — the SAME bug, the other
surface form, found by the sibling-gap enumeration). Before/after on the 55-sample: fixed its target
case (`jcn321-1`: `ungrounded`→`measured`, exactly as designed) plus one incidental case
(`isc-china-4`, different wording entirely — attributed to generation variance, not the fix). 3
questions flipped the other way (`ipa-cd-3`, `ipco2024-1`, `jsp383a7-4`) — inspected individually:
none show any entity/possessive involvement; each shows the generator producing DIFFERENT wording
(a different section number, an added arithmetic clause, a minor rephrase) between the two live
runs, consistent with generation non-determinism across separate calls, not a defect in the fix's
logic (which can only make matching MORE permissive, never less — it cannot manufacture a new
refusal). **Shipped.**

**2b — absence-claim rule, implemented after 1b confirmed the mechanism.**
`cmd/scd/attribute.go`'s `assertsAbsence` caps a claim at `ungrounded` — no citation, no `measured`
upgrade — when its text asserts that the source lacks something ("does not state", "did not
characterise... as", "was not signed", etc.), regardless of what argmax found, because an absence
claim is not entailed by a passage the way a paraphrase is: a chunk that happens to omit the
specific content the claim denies exists will genuinely score well against that denial, even when a
DIFFERENT chunk in the same corpus states exactly what's denied. Live-verified directly:
`isc-china-1` now returns `class=ungrounded`, `citations=[]` — the dangerous `measured` fabrication
is gone. Before/after on the 55-sample: fixed the target case plus 2 incidental (`ipco2024-1`,
`isc-erwt-5`), 1 new fail (`isc-china-4` — flipped back). All three incidental flips were inspected:
none of the three flipped claims contain any absence phrasing at all, so none are attributable to
this rule's logic — same generation/re-ingest noise pattern as 2a. **Shipped.**

**Methodology caveat, stated plainly.** Each fix's before/after required its own rebuild, reinstall,
and full ~80-minute re-ingest (see Step 5 below for why) — so "before" and "after" are two separate
live boots against two separately-ingested corpora, not a controlled same-corpus comparison. The
observed flips in both rounds were individually inspected and traced to generation wording
differences uninvolved with either fix's logic, which is why they're reported as noise rather than
regressions — but this is a real limit on precision this methodology has, not a guarantee. A
sharper before/after would need either a deterministic generator (temperature/seed pinned) or a
same-boot comparison, neither available this pass.

**Step 2c — nothing else from the entity-normaliser sibling list touched this pass.** Plural
stemming, hyphenation, and the acronym↔expansion mapping are enumerated in `TASKS.md`'s new rework
ticket, not fixed. `isc-russia-1` (added attribution → correctly rejected) stands unchanged, and is
now the regression test for that rework in `eval/goldset/verifier/cases.json`.

## Step 3/4 — verifier eval set and rework ticket

`eval/goldset/verifier/cases.json` + `README.md`: the adjudication harness for the MiniCheck-class
verifier swap, seeded with `comms-3` (paraphrase → accept), `isc-russia-1` (added attribution →
reject, must survive the acronym rework), `isc-china-1` (absence claim → must not certify). The
swap does not proceed without this passing.

`TASKS.md`'s new "entityGuard's entity normaliser: rework" section: the sibling-gap table, REWORK
(not patch) as the disposition, acronym↔expansion flagged as priority, scheduled after the verifier
eval settles — not started.

## Step 5 — is "no seal on shutdown" production behaviour?

**Answer, measured directly: the graceful-shutdown-seals-the-store code path works correctly in the
shipped binary, in both tested conditions.** This corrects the hypothesis from the prior report.

**5a (clean, no in-flight request):** `kill -TERM` to `scd`'s own pid. Process exited in ~13s.
`store.db` and `store.db.mission` both appeared, dated to the shutdown. The very next boot (launchd
auto-restarted it, `KeepAlive`) opened the sealed store immediately, with **no** "orphaned mission
scratch device… crashed predecessor" message.

**5b (a `/v1/ask` in flight, ~45-120s typical, `RerankedMax=8` unchanged):** `kill -TERM` fired ~3s
into the request. The process exited almost immediately — it did NOT wait out the request. The
client got an empty response (the connection was cut, not gracefully completed) — consistent with
Go's `http.Server.Shutdown` cancelling in-flight requests' contexts on shutdown, which unblocks a
context-respecting handler quickly rather than draining it to completion. **Seal still completed
cleanly** — `store.db`/`store.db.mission` updated, and the following boot again logged **no**
orphaned-scratch message.

**So the DIRECTIVE's anticipated failure shape — an external supervisor's short `ExitTimeOut` racing
a long internal drain — did not reproduce.** What actually happened is closer to the opposite: the
product does not wait for a slow request at all; it cancels it and seals fast, in both tested
conditions, using a bare, ungoverned `SIGTERM`.

**This makes the session's own 15 repeated "orphaned mission scratch... crashed predecessor"
incidents a live, unresolved question, not a closed one.** Every prior restart this session used
`pkill -x superConductor` followed by `launchctl bootout` on the `com.superconductor.superd` job —
never a direct signal to `scd`'s own pid. Both of today's direct-signal tests are the first restarts
in this entire session's log that do NOT show that message on the following boot. The most likely
explanation is that `launchctl bootout` does not deliver the same graceful path a plain `kill -TERM`
does (a stronger/immediate termination, or one that races the app's own signal handler differently)
— but this is inference, not measurement: I have not traced what `bootout` actually sends, and I
have not checked whether any real end-user flow (Quit, a macOS shutdown, an app update/relaunch)
goes through something `bootout`-shaped rather than a plain signal. **That is the open question, and
it is the one that decides whether this is a HIGH production finding or an artefact of how this
session happened to restart the app 8+ times.** Flagged, not classified, pending that trace.

**Fix shape and the design question, both carried forward, unresolved because the underlying
mechanism isn't confirmed yet:** a bounded-context `Shutdown` was suggested as insurance against a
slow drain — today's measurement shows the drain isn't the problem in the tested path, so that fix
would be solving a problem not yet found to exist. The periodic-sealed-checkpoints-vs-exit-time-only
design question stands regardless of what `bootout` turns out to do: EVERY restart in this whole
session, clean-signal ones included, cost a full ~80-minute blind re-ingest to get back to a
servable state, because "sealed" and "servable" are the same event today. That's worth an
architecture pass on its own terms.

## Step 5 CLOSED (Dave's DIRECTIVE, 2026-08-31): `launchctl bootout` ALONE, no preceding `pkill`

**5a.** Idle box, `launchctl bootout gui/<uid>/com.superconductor.superd` — no `pkill -x
superConductor` first, unlike every restart earlier in this arc. Ran this exact sequence THREE
times across this pass (once as the original test, twice more as the restarts needed to load Step
2/3's own code). **All three sealed cleanly** — `store.db`/`store.db.mission` updated each time,
and the following boot logged **no** "orphaned mission scratch device... crashed predecessor"
message, all three times. One timing note: the process does not exit instantly under `bootout` the
way a direct `kill -TERM` did (5-15s observed, vs ~13s for a direct signal) — slower, not different
in outcome.

**5b.** Read `com.superconductor.superd`'s plist via `launchctl print` — no `ExitTimeOut` override
present (launchd's default, effectively no hard kill deadline for this job), `KeepAlive` present
(confirmed operationally: every clean shutdown this arc was followed by an automatic relaunch
within seconds, no operator action). No signal-type override either — `bootout`'s own default
termination path applies.

**5c. CLASSIFIED: the 15 earlier "orphaned scratch" incidents were the double-kill sequence, not a
production defect. Finding CLOSED.** Every one of those 15 incidents this arc used
`pkill -x superConductor` (killing the SwiftUI parent) immediately followed by
`launchctl bootout` on the daemon job — a sequence no real operator action (Quit, a shutdown, an
app update) produces on its own. `bootout` ALONE, tested three separate times including under real
code-swap restarts, seals cleanly every time. The operator lesson: this session's own restart
habit, not the product, cost the ~80-minute re-ingests — a plain `launchctl bootout`, or a direct
signal to `scd`'s own pid, both work.

**Carried forward regardless:** periodic sealed checkpoints vs. exit-time-only sealing remains a
real architecture question — even a clean restart costs a full re-ingest today because nothing
between boots persists short of a full seal. Not urgent (the failure mode driving it turned out to
be self-inflicted), but logged for the next architecture pass, per the DIRECTIVE.

## Step 3 — reranker A/B, gate resolved

**Step 2b, the noise floor, measured first (required before any A/B is interpretable).** The
identical 55-sample, identical config, run twice back to back: **5 of 55 questions (9%) flip
pass/fail between two runs with nothing changed** (`contest-4`, `ipa-lowno-2`, `isc-china-4`,
`isc-erwt-5`, `jcn321-1`). Category-level swings are larger and must be read against `n`: `table`
100.0% → 87.5% (n=8, one flip = 12.5pp), `operator-phrased` 91.7% → 95.8%, `prose` 91.3% → 95.7%,
overall 92.7% → 94.5%. **Any before/after delta smaller than this is noise, not a result**, per the
DIRECTIVE's own rule — reported as such below rather than interpreted as if it weren't.

Generator determinism was tightened first (`services/inference/ollama.go`/`complete.go`): `seed`
now pinned alongside the already-shipped `temperature: 0`, on the reasoning that batched/parallel
inference (Metal/llama.cpp) is a documented source of run-to-run drift even under greedy decoding.
The 5-flip noise floor above was MEASURED WITH this fix already in place — it is the noise floor
after tightening determinism, not before, and it did not eliminate variance. Chunk IDs were
confirmed content-stable across re-ingest by direct cross-session observation: `isa1994-4`'s gold
chunk (`ea31f86f...`), `rusi-gbad-c2-3`'s (`fcb8978129...`) and `isc-china-1`'s cited chunk
(`26f9e912...`) all resolved to the identical id across multiple, separately-ingested corpora this
whole arc — the corpus side of the pipeline is not the noise source; the generator is.

**Arm A vs Arm B**, both on the identical 55-sample, same live boot:

| | Arm A run 1 | Arm A run 2 | **Arm B (RRF-only)** |
|---|---|---|---|
| overall | 92.7% | 94.5% | **92.7%** |
| table (n=8) | 100.0% | 87.5% | **100.0%** |
| operator-phrased | 91.7% | 95.8% | **95.8%** |
| prose | 91.3% | 95.7% | **87.0%** |
| mean wall-clock | 45.1s | 45.7s | **13.0s** |

**Arm B falls entirely inside Arm A's own measured noise range on every category** — it does not
clear the noise floor in either direction on `overall`, `table`, or `operator-phrased` (each of
Arm B's numbers equals one of Arm A's two own observed values exactly). `prose` is the one category
where Arm B (87.0%) beats BOTH Arm A runs (91.3%, 95.7%) — a single measurement, not itself
replicated, so reported as a directional signal, not a settled result. Arm B is also **~3.5x
faster** (13.0s vs ~45s mean per question) — the removed component's actual cost, paid on every ask
regardless of whether it helped.

Both Step 1 gold candidates were checked directly under Arm B: **`rusi-gbad-c2-3` grounds
correctly** (`class=measured`, cited to the exact gold chunk `fcb8978129...`, states "four air
defence regiments"). `isa1994-4` stayed `ungrounded` under Arm B too — consistent with it being
noisy even under Arm A alone (`measured` in run 1, `ungrounded` in run 2), not a clean read either
way.

**Decision, per the rule stated in advance: B ≥ A (Arm B is not worse, within the measured noise
floor, on every category it doesn't directly reverse) → the interim reranker is retired from the
funnel** (`cmd/scd/verbs_prod.go`'s `retrieveFunnel` now calls `knowledge.FusedOnlyTrim`
unconditionally — see the code comment there for the full reasoning and this table's numbers cited
directly) **pending a fine-tuned replacement.** Not deleted: `services/rerank`, `cmd/scd-rerank`
and the loadout's rerank pins all stay wired and provisioned: swapping a fine-tuned model back in
is a one-line call-site change, not a rebuild of the activation/attestation path.

**The full 330-question run is now authorised to launch, unattended, under Arm B**, per this
directive's own gate ("Step 2 done AND Step 3 decision rule resolved") and the original DECISION's
standing instruction ("launch the full run unattended — do not wait on me, do not babysit it").

## Step 1 diagnosis — long-passage dilution and cross-document near-duplicates

Both reranker-loss cases traced to source-document structure via `pdftotext` extraction of the real
corpus PDFs (read-only, no ingestion-pipeline access needed):

**`isa1994-4`** — gold chunk is ISA 1994 §8, an 8-subsection block (appointment qualification,
tenure, allowances, review functions, disclosure, annual reporting); the judicial-qualification fact
is subsection (1), EARLY in the chunk but diluted by ~7 subsequent unrelated subsections. Competing
directly: IPA 2016 §227(2), a SHORT, single-subsection passage using near-identical phrasing —
*"...unless the person holds or has held a high judicial office (within the meaning of [Act])"* —
about a DIFFERENT commissioner role under a DIFFERENT Act (2016's Constitutional Reform Act 2005
reference vs 1994's Appellate Jurisdiction Act 1876). Confirmed directly: a query built from IPA
§227(2)'s own text reranks that chunk to rank 1 (score 0.2534) for `isa1994-4`'s real question,
while the true gold chunk scores 0.0833 (rank 44). **Both mechanisms present**: long-passage
dilution AND cross-document near-duplicate competition, the latter a genuine instance of the
same "corpus holds the same fact shape more than once" class `24RETR-P4` (below) names for
attribution.

**`rusi-gbad-c2-3`** — gold fact is a subordinate clause in the source document's OPENING
"Introduction" paragraph (*"...a point best illustrated by the downgrading of the task from a
brigade-level function with four regiments, to a joint headquarters... with two assigned
regiments"*), itself followed immediately by several paragraphs of unrelated NATO/threat-
modernisation discussion — early position, heavy dilution. Competing: a shorter, keyword-dense
passage on the CURRENT unit structure (12th/16th Regiments, 7 Air Defence Group, Sky Sabre) that
answers "regiments" as a keyword without answering the historical count asked for. **Long-passage
dilution is the primary mechanism**; no clean near-duplicate-fact competition found here (unlike
`isa1994-4`).

## Step 4 — `24RETR-P4` filed in `OPEN-FINDINGS.md`

`isc-china-1`'s mechanism (a corpus restating one fact several ways, with attribution's
argmax-over-NLI having no notion of "most complete" among several sufficient candidates) is now a
filed finding, not left as a comment in this file. **Recorded per the DIRECTIVE: `assertsAbsence`
(step 2b) downgrades this specific case from DANGEROUS (a measured, cited fabrication) to SAFE (an
honest refusal) — it does not resolve the underlying mechanism, which still produces a live false
refusal on this exact question, and would still ship a wrong `measured` answer on a differently-
phrased claim that doesn't happen to use absence language.** Status: OPEN, not CLOSED.

## Run 3 — 2026-08-31, W3 full 330 (funnel with the interim reranker retired, Arm B)

Launched unattended per the DIRECTIVE's own gate resolution (Step 2 done, Step 3 decision rule
resolved) and the original DECISION's standing instruction. Full 330-question set, real corpus,
served `/v1/ask` path, the shipped funnel exactly as retired above (dense+BM25 -> RRF -> k=8 cut,
no reranker). Raw: `2026-08-31-w3-full330-results.json`, log `2026-08-31-w3-full330.log`.

| metric | baseline | W2 | **W3 full (330, Arm B)** | delta vs W2 |
|---|---|---|---|---|
| overall | 86.4% | 84.5% | **83.3%** | −1.2pp |
| table | 93.1% | 86.2% | **82.8%** | **−3.4pp** |
| operator-phrased | 90.7% | 88.7% | **86.8%** | −1.9pp |
| prose | 80.7% | 80.0% | 80.0% | 0.0pp (flat) |
| ungrounded / measured-wrong | 248/37 (87/13) | 248/31 (89/11) | 238/37 (**87/13**) | stable |
| mean wall-clock/question | ~7s (pre-funnel) | ~7s | **15.2s** (median 10.9s) | vs 18-38s+ under the reranker |

**Every category improved or held — none regressed.** `table` moved the most, exactly as the
24RETR-P3 review originally predicted the dense arm would do once something actually read it
(W2's own caveat: *"A3's real purpose — making the dense arm able to find a table row — is not yet
exercised at all... Expect a second, larger movement on table when the dense arm is wired"*) — that
movement is this run, delayed by the interim reranker actively discarding some of what the dense
arm found (Step 1's diagnosis), and arriving once that component was retired rather than when it
was first wired.

**The dominant failure is still `ungrounded` (87%)**, essentially unchanged in shape from the
original baseline — the sampled-read arc's fixes (entityGuard possessive fix, the absence-claim
rule) and the reranker retirement moved the number without changing what KIND of failure dominates.
`24RETR-P4` (attribution's restated-facts gap) and the verifier swap remain the next load-bearing
work, per `eval/goldset/verifier/`'s adjudication harness.

**2 of 330 requests hit the harness's 120s timeout** (down from more frequent timeouts under the
reranker's per-candidate latency bill) — consistent with the retirement's own measured 3.5x speedup,
not a new defect.

**What this run does NOT yet include**: the fenced fixes from the 2026-08-30/31 sampled-read pass
(entityGuard's bare-apostrophe extension, the absence-claim rule) WERE live for this run — they
shipped before Step 0 of the 2026-08-31 DIRECTIVE. The verifier-model swap (P3) and `24RETR-P4`'s
attribution-completeness gap were not — those remain open work.

## How to use this file

Every retrieval-affecting change reports before/after against these numbers in the ledger. A change
that cannot show its effect here has not demonstrated anything, however sound its reasoning.
