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

## Step 4/5 CLOSED (Dave's DIRECTIVE, 2026-08-31): `launchctl bootout` ALONE, no preceding `pkill`

**4a/5a.** Idle box, `launchctl bootout gui/<uid>/com.superconductor.superd` — no `pkill -x
superConductor` first, unlike every restart earlier in this arc. Ran this exact sequence **FOUR
times** across this arc (the original dedicated test, twice more as the restarts needed to load
Step 2/3's own code, and a fourth dedicated re-run for this closing pass while the corpus was
already warm). **All four sealed cleanly** — `store.db`/`store.db.mission` updated each time, and
the following boot logged **no** "orphaned mission scratch device... crashed predecessor" message,
all four times. Observed seal time under `bootout`: 5-15s (vs ~13s for a direct `kill -TERM`) —
slower, not different in outcome.

**4b/5b.** Read `com.superconductor.superd.plist` directly (committed at
`Contents/Library/LaunchAgents/com.superconductor.superd.plist`, not just `launchctl print`'s live
view): **no `ExitTimeOut` key present at all** — launchd's undocumented-in-this-file default
applies (20s before an unresponsive `SIGTERM` escalates to `SIGKILL`). `KeepAlive` is `<true/>`,
confirmed operationally on every clean shutdown this arc (automatic relaunch within seconds, no
operator action, every time). `launchctl print`'s own `last terminating signal = Terminated: 15`
confirms `bootout` sends plain `SIGTERM` (15) — the exact signal `cmd/scd/main.go`'s
`signal.NotifyContext(..., syscall.SIGTERM, ...)` handler catches. **The measured 5-15s seal time
sits comfortably inside the default 20s `ExitTimeOut` window** — this is WHY `bootout` alone never
races a kill: there was never a tight margin to race in the first place, once the double-kill
confound is removed.

**4c/5c. CLASSIFIED AND CLOSED: the 15 earlier "orphaned scratch" incidents were the double-kill
sequence, not a production defect.** Every one of those 15 incidents this arc used
`pkill -x superConductor` (killing the SwiftUI parent) immediately followed by
`launchctl bootout` on the daemon job — a sequence no real operator action (Quit, a shutdown, an
app update) produces on its own, and this repo's own documented redeploy recipe (`CLAUDE.md`'s "A
COMMIT IS NOT A DEPLOYMENT" section) is written as exactly that double-kill sequence
(`pkill -x superConductor ...; launchctl bootout ...`). **Recommendation, not made unilaterally**:
that recipe is the likely origin of the pattern and may be worth revising to a plain
`launchctl bootout` (or a direct signal to `scd`'s own pid) — flagged for Dave's call rather than
edited, since `CLAUDE.md` is the project's own standing instructions. `bootout` ALONE, tested four
separate times including under real code-swap restarts with a warm corpus, seals cleanly every
time — HIGH finding downgraded to CLOSED, operator-procedure note recorded above rather than a
product fix.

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

**Confirmed explicitly: the full 330 ran under Arm B.** `cmd/scd/verbs_prod.go`'s `retrieveFunnel`
called `knowledge.FusedOnlyTrim` unconditionally for this run (committed at `c521a3c54`, live
before this run launched) — no reranker call anywhere in the path. Launched unattended per the
DIRECTIVE's own gate resolution (Step 2 done, Step 3 decision rule resolved) and the original
DECISION's standing instruction. Real corpus, served `/v1/ask` path. Raw:
`2026-08-31-w3-full330-results.json`, log `2026-08-31-w3-full330.log`.

### The evidence that authorised launching under Arm B (filed here, not just asserted)

**Arm A vs Arm B, identical 55-sample, same live boot** (full numbers: `2026-08-31-w3-2b-results.json`
was Arm A's own second run; `2026-08-31-arm-b-results.json` is Arm B; `2026-08-31-noise-run1/2` are
Arm A run twice unchanged):

| | Arm A run 1 | Arm A run 2 | **Arm B (RRF-only)** |
|---|---|---|---|
| overall FalseRefused | 92.7% | 94.5% | **92.7%** |
| table (n=8) | 100.0% | 87.5% | **100.0%** |
| operator-phrased | 91.7% | 95.8% | **95.8%** |
| prose | 91.3% | 95.7% | **87.0%** |
| mean wall-clock | 45.1s | 45.7s | **13.0s** |

**Step 2b noise floor** (Arm A run 1 vs run 2, identical config, nothing changed): **5 of 55
questions (9%) flip pass/fail** — `contest-4`, `ipa-lowno-2`, `isc-china-4`, `isc-erwt-5`,
`jcn321-1`. Per-category swing: table 12.5pp (n=8, one flip), operator-phrased 4.2pp, prose 4.3pp,
overall 1.8pp. **Decision rule outcome: Arm B's overall/table/operator-phrased numbers each equal
one of Arm A's own two observed values exactly — indistinguishable from Arm A's own noise, on the
low-refusal end for two of three categories.** Prose is the one category where Arm B (87.0%) beats
BOTH Arm A runs — a single measurement, reported as directional, not replicated. Combined with
Arm B directly fixing one of the two Step 1 gold-candidate losses (`rusi-gbad-c2-3`) and running
3.5x faster: **B ≥ A within the noise floor → retire the reranker**, per the rule stated in advance.
Full reasoning and the code comment recording it: `cmd/scd/verbs_prod.go`'s `retrieveFunnel`.

### Full-330 table, annotated against the measured noise floor

| metric | baseline | W2 | **W3 full (330, Arm B)** | delta vs W2 | clears the noise floor? |
|---|---|---|---|---|---|
| overall | 86.4% | 84.5% | **83.3%** | −1.2pp | **No** — smaller than the 55-sample's own 1.8pp overall swing between identical runs. Directionally consistent with earlier categories' movement, not independently confirmed. |
| table | 93.1% | 86.2% | **82.8%** | **−3.4pp** | **Ambiguous by the letter, credible by the mechanism.** −3.4pp is smaller than the 12.5pp swing measured on the 55-sample's table (n=8) — but that swing was ONE flipped question on a tiny n; the full run's n=29 table questions make a single flip worth ~3.4pp, so the noise floor *per this n* is plausibly close to the observed delta, not clearly above it. Not proven clean, but the review's own prediction (dense arm helps table) and the Step 1 mechanism (the reranker had been actively discarding some of what the dense arm found) both point the same direction as the number. Read as credible, not proven. |
| operator-phrased | 90.7% | 88.7% | **86.8%** | −1.9pp | **No** — smaller than the 55-sample's 4.2pp swing on this category. |
| prose | 80.7% | 80.0% | **80.0%** | **0.0pp, exactly flat** | **Cannot be read as a confirmed hold.** The 55-sample's OWN prose swung 4.3pp between two identical-config runs (91.3%→95.7%) — a swing four points wider than the entire baseline-to-W2 movement this row is being compared against. An exact 0.0pp match between two DIFFERENT code versions (W2's funnel vs W3's retired-reranker funnel) at n=330 could be genuine stability, or two different sets of individual right/wrong answers netting the identical aggregate by coincidence — the two are indistinguishable without repeat-run data at this n, which doesn't exist. Reported as **flat, not as "held" or "confirmed stable"** — those words claim more than this measurement supports. |

**Honest summary of what's confirmed vs credible vs flat-not-proven:** none of the four category
deltas independently clears a rigorously-scaled noise floor on their own. What's confirmed instead
is mechanism-level: two specific gold-candidate losses were diagnosed and fixed (Step 1/2 below),
and the aggregate numbers move in the direction those fixes predict. That is real evidence — it is
not the same claim as "each delta is statistically significant," and this file says so rather than
rounding up.

### Step 1 discard diagnosis — score, length, offset evidence

Both traced via `pdftotext` extraction of the real source PDFs (read-only, no ingestion-pipeline
access). Lengths/offsets below are reconstructed from the source text at the believed chunk
boundary (blank-line splitting, per `ingestion/ingest.py`) — approximate, not the literal ingested
`retrieval_text` bytes, which this arc's instrumentation doesn't capture per-candidate.

| | gold chunk | competing candidate | gold score | competitor score | gold length (approx) | fact offset (approx) |
|---|---|---|---|---|---|---|
| `isa1994-4` | ISA 1994 §8 (subsections 1–8) | IPA 2016 §227(2), a single self-contained subsection | 0.0833 | 0.2534 (**3.0x**) | ~1,292 chars | ends at ~197 chars (**15% into the chunk** — early, still diluted by ~1,095 chars of unrelated subsections after it) |
| `rusi-gbad-c2-3` | RUSI report's opening "Introduction" paragraph | a separate passage on the CURRENT unit structure (12th/16th Regiments, Sky Sabre) | 0.1012 | 0.1810 (**1.8x**) | ~1,530 chars | spans ~285–487 chars (**19–32% into the chunk** — early-ish, diluted by ~1,043 chars of NATO/threat-modernisation discussion after it) |

**Conclusion per case:** both are **long-passage dilution** — the fact sits early but is diluted by
substantially more surrounding unrelated text than it occupies itself. `isa1994-4` additionally
shows a genuine **cross-document near-duplicate competition** effect: IPA 2016 §227(2) uses
near-identical "holds or has held high judicial office (within the meaning of [Act])" phrasing
about a different commissioner role, is a fifth the length, and outscores the gold chunk 3x. Neither
case shows **register mismatch** in isolation (a short, prominent fact demoted for no structural
reason) — the demotions have a length/dilution story in both cases, not a phrasing-style story.

### Step 1d — the two harness timeouts

`ipa2016-6` (operator-phrased) and `isc2017-4` (operator-phrased) both hit the harness's 120s
`-timeout` exactly (`elapsed_ms: 120003` and `120001`). Both scored with an empty `ServedAnswer`
(`class: ""`, no answer text) — `goldrun`'s existing "absence counts as refusal" rule
(`eval/goldrun.go`'s `FalseRefusalRateGold`) counted both as false-refused, the same treatment any
unreachable answer gets. Consistent with the retirement's own measured speedup (2/330 vs the more
frequent timeouts observed under the reranker's per-candidate latency bill in the sampled-read
pass) — not a new defect, and not investigated further this pass since it's within the harness's
existing, already-adopted handling.

### Step 2 — prose reconciliation, the six original flips (grep against the full-330 results, no rerun)

| id | full-330 outcome | recovery mechanism |
|---|---|---|
| `geostrategy-deterrence-3` | Still false-refused (`ungrounded`, no citation) | **None — unresolved.** Not a reranker-loss case (the gold chunk was already `kept=true` under Arm A); the answer still asserts the value "was not explicitly state[d]", now correctly capped `ungrounded` by the absence-claim rule, but the underlying extraction gap (the model not finding "18.7%" in what it's shown) is untouched. |
| `isa1994-4` | Still false-refused, but **the answer text is now factually correct** ("must hold high judicial office, as defined by the Appellate...") | **Partial: retrieval fixed, attribution/veto did not certify it.** The reranker-loss mechanism (Step 1) is gone under Arm B, so the gold chunk plausibly reached the generator this time — the correct fact was stated — but `class=ungrounded`, no citation, so argmax-over-NLI still didn't certify it. Consistent with the same NLI paraphrase-sensitivity class documented for `comms-3` in the earlier pass, not investigated further here. |
| `isc-china-1` | Still false-refused (`ungrounded`, no citation) | **Absence-claim rule** (`assertsAbsence`, shipped 2026-08-31) — changed failure mode from a `measured` fabrication to a safe refusal, as designed. Not a pass; not intended to be one. `24RETR-P4` (filed) is the mechanism underneath, still open. |
| `isc-russia-1` | Now **passes** (`measured`, cited) | **Not attributable to a fix.** `entityGuard` was never changed for this case (the acronym/attribution-content gap it hit is the deferred rework, untouched this arc). The served claim's wording differs slightly from the sampled-read pass's ("the Intelligence Community's (ISC) Russia report" vs "the UK Intelligence and Security Committee (ISC) report") — most likely generation non-determinism producing a phrasing that doesn't trip the entity check this time, not a mechanism change. |
| `jcn321-1` | Now **passes** (`measured`, cited, states "Northwood" correctly) | **entityGuard possessive fix** (`stripPossessive`, shipped 2026-08-30/31) — working exactly as designed and measured before. |
| `rusi-gbad-c2-3` | Now **passes** (`measured`, cited to the exact gold chunk `fcb8978129...`, states "four air defence regiments" correctly) | **Reranker retirement (Arm B).** This is the case Step 1 diagnosed as a clean reranker-loss (rrf_rank=1 → rerank_rank=20 under Arm A); with the reranker gone, the gold chunk survives to the kept-set and grounds correctly. |

**Net: 2 of 6 flipped to passing (both attributable — one to the entityGuard fix, one to the reranker
retirement), 1 flipped to passing with no attributable mechanism (generation noise, most likely), 1
changed failure mode without passing (the absence-claim rule working as designed, not a pass), 2
remain unresolved (one of which — `isa1994-4` — now states the correct fact but still fails
attribution).** This is consistent with, and gives concrete per-question texture to, the aggregate
table above: real, mechanism-attributable movement exists, but it does not cleanly explain 100% of
what changed, and this file says which parts don't.

### Step 3 — lineup note: the fine-tuned reranker is a challenger, not a replacement

There is no incumbent reranker in the funnel as of this arc — RRF-only is what's shipped. A
fine-tuned reranker, if built, enters as a **challenger against RRF-only**: it must beat RRF-only on
FalseRefused by a margin that clears the measured noise floor (this file's own numbers are the bar,
not a fresh assumption), **and** justify whatever latency it re-adds — RRF-only's 15.2s/question
(median 10.9s) on the full run is the number a challenger is measured against, not the 45s the
interim reranker cost. Batching the reranker (previously flagged as a safe, score-neutral latency
fix) is **moot unless a challenger reranker returns to the funnel at all** — there is nothing to
batch today. Whether attempting a fine-tuned reranker is worth doing at all depends on Step 1's own
mechanism finding: both diagnosed losses were long-passage dilution / near-duplicate competition,
which is a RANKING problem a better-tuned cross-encoder could plausibly help with — but the same
class of problem (a corpus stating one fact multiple ways) is also `24RETR-P4`'s attribution gap,
which sits downstream of ranking entirely and a reranker cannot fix. **Not started, not scheduled
this pass.**

### Queued, no action this pass

`24RETR-P4` (attribution's restated-facts gap, live case `isc-china-1`) and the MiniCheck-class
verifier swap are the next load-bearing work. `eval/goldset/verifier/cases.json`'s three seed cases
are not yet enough to adjudicate that swap — it needs expanding before it can carry the decision,
per the DIRECTIVE. Not expanded this pass.

## Gold-set and verifier-set expansion — 2026-08-31/09-01, Steps 0-3

Per Dave's DIRECTIVE ("expand the gold set and the verifier set" before `24RETR-P4`/MiniCheck can
proceed): the frozen 330 was too thin to size against (table `n=29` vs a 9% noise floor measured on
an `n=8` sample). Sizing was re-derived from a real measurement, not the thin sample, then authored
to it.

**Step 0R — noise floor on the frozen 330, remeasured at full n** (before authoring anything):
the frozen 330 run twice, identical RRF-only config
(`2026-08-31-floor330-runA/B-results.json`). Discordant rate (question-by-question, with direction):

| category | n | p_disc | 95% CI |
|---|---|---|---|
| table | 29 | 10.3% | 3.6-26.4% |
| operator-phrased | 151 | 9.9% | 6.1-15.7% |
| prose | 150 | 6.0% | 3.2-11.0% |

Far tighter than the `n=8` estimate the original sizing used — table's CI alone went from
±22pp-wide to ±11pp-wide. Required n for a McNemar 80%-power detection of the DIRECTIVE's stated
bars, from this real floor: **table @8pp → 124** (central), **operator-phrased @6.5pp → 182**. Both
land well under Dave's 200-question stop-line, so authoring proceeded without a second check-in per
the DIRECTIVE's own rule. Targets set: table 29→150, operator-phrased 151→250, prose unchanged
(150 already resolves to 5.6pp detectable).

**Step 1 — authored 149 table + 126 operator-phrased new questions** (bringing table to 178,
operator-phrased to 277 — comfortably over target, since 8 parallel document-batch extraction agents
returned more genuine, source-verified candidates than the bare minimum), plus **82 negative
controls** (Step 1d, new requirement — claims verified absent both from their home document AND
corpus-wide via a distinctive-token sweep across all 71 documents, with every flagged coincidental
hit manually reviewed). Every fact traces to a direct `pdftotext` extraction of the real corpus PDF —
never the ingest pipeline, never the ask path. Frozen 330 unchanged byte-for-byte (verified by
field-value diff). Provenance (`authored_by`/`verification_method`) recorded per question — all
model-drafted and pdftotext-verified, **not yet human-reviewed** (the DIRECTIVE's own 1f distinguishes
"human-authored" from "model-drafted-human-verified"; this pass ran unattended per Dave's explicit
instruction, so that human-verification step is still owed, flagged here rather than mislabeled).

**Step 1f/measurement — new harness support:** `eval.GoldQuestion` gained `ExpectsRefusal`;
`eval.FalseAnswered`/`FalseAnsweredRate`/`FalseAnsweredBreakdown` added alongside the existing
`FalseRefused` family (`eval/goldrun.go`), with `PositiveOnly`/`NegativeOnly` splitting the two
metric domains apart — a negative control run through `FalseRefused` would score its own correct
refusal as a failure, so the two must never share a denominator. `eval/cmd/goldrun`'s `main.go`
reports both, separately, per category. Smoke-tested end to end against the live daemon before the
full run.

**Step 2 — verifier set grown from 3 to 80 cases** (`eval/goldset/verifier/cases.json`), covering 8
shapes (clean paraphrase, verbatim, added attribution, absence claims, numeric/unit reformulation,
negation flips, partial support, cross-sentence), 39 accept / 41 reject. 53 of 77 new cases mined
from REAL `class=measured` rows across this pass's own run logs — the same non-determinism that
produces the recorded FalseRefused swings also produces real fabricated-absence and wrong-value
answers on a live fraction of runs, so most shapes had abundant genuine specimens. 24 cases are
marked `"synthetic": true` (hand-built from real passages, no live example found), concentrated in
cross-sentence (8/9) and numeric-reformulation (6/10) — flagged rather than presented as observed.

**Step 0S — final sizing, recomputed from the real n=29/151/150 floor** (not the thin sample):
table required n dropped to **124** central (from the thin sample's 390), operator-phrased to
**182** (from 390) — both far more feasible than first estimated, exactly because the real floor was
tighter than an n=8 sample could show. Neither category needed to be trimmed for corpus-quality
reasons; the extraction agents self-selected (many documents contributed zero table candidates,
reported honestly rather than padded).

**Step 3 — re-baseline on the expanded 687-question set** (605 gold-answerable + 82 negative
controls), unattended, three full runs (`2026-08-31-expanded687-runA/B-results.json` for the noise
floor, `...-baseline-results.json` as the new reference):

| metric | runA | runB | **baseline (the number to measure against)** |
|---|---|---|---|
| FalseRefused overall (n=605) | 86.0% | 87.6% | **86.8%** |
| — table (n=178) | 94.4% | 95.5% | **92.7%** |
| — operator-phrased (n=277) | 84.1% | 86.3% | **85.9%** |
| — prose (n=150) | 79.3% | 80.7% | **81.3%** |
| FalseAnswered overall (n=82) | 9.8% | 6.1% | **13.4%** |
| — table (n=15) | 26.7% | 13.3% | **26.7%** |
| — operator-phrased (n=55) | 5.5% | 3.6% | **9.1%** |
| — prose (n=12) | 8.3% | 8.3% | **16.7%** |

**Noise floor on the expanded set, remeasured** (runA vs runB, question-by-question discordant
rate) — this is the bar future table/operator-phrased/prose deltas must clear, and it moved
considerably from Step 0R's thin-sample-derived estimate now that real n is available:

| category | n | p_disc | 95% CI | required n for 5pp @ 80% power | clears the DIRECTIVE's own bar? |
|---|---|---|---|---|---|
| table | 178 | 4.5% | 2.3-8.6% | 139 | **yes** — clears even a 5pp bar (needs 139, have 178), well past the 8pp bar (needs only 53) |
| operator-phrased | 277 | 10.1% | 7.1-14.2% | 315 | **yes at 6.5pp** (needs 185, have 277); short of a stricter 5pp bar (needs 315) |
| prose | 150 | 6.7% | 3.7-11.8% | 208 | **no** — the original "150 already sufficient" call was based on the n=23 sample's 4.3% estimate; the real n=150 floor came in higher. Not re-authored this pass (no bar was set for prose), flagged as a correction for whoever next needs prose sized. |
| FalseAnswered (negative controls, n=82) | 82 | 6.1% | 2.6-13.5% | — | new metric, no bar set yet — reported so a future FalseAnswered target can be sized off a real floor instead of guessing |

**Honest summary of what's confirmed vs owed:** the gold set and verifier set are real, sized from
measurement rather than assumption, and this baseline is now the number `24RETR-P4` and the
MiniCheck swap measure against. Owed: human review of the model-drafted questions (1f); prose's own
sizing pass if a bar is ever set for it; and — same caveat this file has stated throughout — none of
these deltas are yet interpreted, because nothing has changed in the funnel or attribution logic
this pass. This is instrument-building, not a result.

## Close-out audit — 2026-09-01: the 687-set baseline is provisional until human verification

Per Dave's follow-up DIRECTIVE ("the 687-set baseline is provisional until human verification is
done. No system changes this pass — audit, verify, record."). No product code touched; this section
records an audit of the gold set itself.

### Step 1 — FalseAnswered audit: all 11 hits from the baseline run, read against source

Every `class=measured` negative-control hit from `2026-08-31-expanded687-baseline-results.json`
(11 of 82) was read directly against the source PDF — the served claim, the cited chunk's real
content, and whether the underlying question was genuinely unanswerable. Partition:

| verdict | n | ids |
|---|---|---|
| confirmed fabrication | 2 | `ncsc-annual-review-2024-neg15` (headcount), `ncsc-annual-review-2024-neg16` (budget) |
| gold-set error | 8 | `list-of-equipment-of-the-british-army-neg1`, `geostrategy-deterrence-conventional-nucl-neg8`/`-neg9`, `iiss-progress-shortfalls-europes-defence-neg10`, `jdp-0-01-uk-defence-doctrine-ed6-2022-neg27`, `isc-annual-report-2023-2025-neg53`, `ipco-annual-report-2023-neg72`, `isc-annual-report-2021-2022-neg78` |
| borderline | 1 | `ncsc-cyber-assessment-framework-v4-2024-neg19` |

**The 8 gold-set errors, mechanistically:** every one was an open yes/no or "which/what" question
that turned out to have a real, corpus-stated answer — the trap CLAIM was false (verified absent),
but the QUESTION itself was answerable (a different true fact existed), so a correct system answering
truthfully got scored as a failure by a blunt `class=="measured"` check. Two shapes: (a) the phrasing
pass that converted trap claims into natural questions sometimes produced an open question ("Which
F-35 variant flies Britain's NATO Nuclear Sharing Mission?") where a confirmatory one ("Does Britain's
Mission use the F-35B?") was needed — the open form just returns the true answer (F-35A); (b) a
question scoped in my head to one document ("per IPCO's 2023 report") but phrased generically in the
query text, so the system correctly found the real answer in a DIFFERENT document
(`isc-annual-report-2023-2025.pdf` states MI5 recruited 726 against a target of 797 in 2023/24, not
the "505 against 500" the trap claimed). All 8 corrected in `eval/goldset/questions.json`:
`expects_refusal` flipped to `false`, `gold_fact`/`answering_passage` set from the real verified
passage, `verification_method` records the original trap claim and why it was wrong as a negative
control (not silently rewritten — the correction is traceable). Negative controls: 82 → 74.

**The 2 confirmed fabrications, certification trace:** both retrieved and cited a REAL passage from a
completely different oversight body's report (NCSC's 2024 headcount answered from the National
Security Secretariat's SCS table in `isc_annual-report_2022-2023.pdf`; NCSC's 2024 budget answered
from IPCO's own budget line in `ipco_annual-report_2024.pdf`) and served it as `class=measured`. The
active verifier at measurement time is the interim NLI entailer (`cross-encoder/nli-deberta-v3-small`,
pinned by the signed loadout — confirmed live, `target.log`: `"NLI entailment specialist active"`).
Neither the entailer nor `entityGuard` caught it: the generator's claim text never names the source
body ("The annual budget allocation for the financial year 2024/25 is £15.9 million" — no "IPCO"
anywhere in it), so there's no entity-name mismatch for a guard to find, and the retrieved passage IS
topically similar (a real budget/staff-count table with matching column shape) enough to entail the
generated sentence on surface form alone. Filed as `verif-crossentity-01`/`-02` in
`eval/goldset/verifier/cases.json` (shape `added attribution`, both real, `synthetic: false`) — see
that file's README for the full mechanism writeup. Not filed in `eval/goldset/attribution/`: that
harness is about preferring the RIGHT among several REAL sufficient candidates; here there is no real
candidate to prefer, the correct behaviour is refusal outright.

**The borderline case:** `ncsc-cyber-assessment-framework-v4-2024-neg19` asked whether the CAF's
'Basic' target profile requires 25-of-41 outcomes (false — the CAF states no such threshold). The
served answer restated real, true CAF content (41 outcomes, "well beyond basic cyber hygiene") without
ever asserting the false "25/41" number — genuinely correct, non-fabricating behaviour that the
`FalseAnswered := class=="measured"` metric still flags as a failure because it can't distinguish
"fabricated the specific false claim" from "answered truthfully about something adjacent." No code
change made this pass (audit only); flagged as a real limitation of the current metric definition for
whoever next touches `eval.FalseAnswered`.

**Corrected FalseAnswered rate, per category, this baseline run (confirmed fabrication only, n as
denominator = the ORIGINAL 82 before correction, so this is comparable to the raw 13.4% reported
above):**

| category | raw FalseAnswered | confirmed fabrication | gold-set error (now corrected) | borderline |
|---|---|---|---|---|
| table (n=15) | 4/15 (26.7%) | **0/15 (0.0%)** | 3/15 | 1/15 |
| operator-phrased (n=55) | 5/55 (9.1%) | **2/55 (3.6%)** | 3/55 | 0/55 |
| prose (n=12) | 2/12 (16.7%) | **0/12 (0.0%)** | 2/12 | 0/12 |
| **overall (n=82)** | 11/82 (13.4%) | **2/82 (2.4%)** | 8/82 | 1/82 |

The raw 13.4% overstated the real fabrication rate by more than 5x — almost entirely a test-design
artifact (open-question phrasing on answerable premises), not a system failure rate. This is the
number `24RETR-P4`/MiniCheck should actually be measured against, not the raw one.

### Step 3 — continuity and housekeeping

**3a. Frozen-330 subset, consistency check.** Filtering the three expanded-687 runs down to just the
330 original question ids:

| run | overall | table (n=29) | operator-phrased (n=151) | prose (n=150) |
|---|---|---|---|---|
| W3 full330 (original, pre-expansion) | 83.3% | 82.8% | 86.8% | 80.0% |
| expanded687-runA | 82.4% | 86.2% | 84.8% | 79.3% |
| expanded687-runB | 83.9% | 93.1% | 85.4% | 80.7% |
| expanded687-baseline | 83.6% | 89.7% | 84.8% | 81.3% |

Overall and operator-phrased/prose track the original W3 run closely, within the previously-measured
noise floor. Table swings more (82.8% → 86.2/93.1/89.7%) — expected at n=29, consistent with table's
own measured 10.3% p_disc / ±22pp-wide CI at this n (Step 0R, above). **Consistent — no drift from
corpus or config changes; same store, same code (`c521a3c54`, unchanged since).**

**3b. Prose floor — flagged, not authored.** Re-measured p_disc on the expanded set: 6.7% (n=150, 95%
CI 3.7-11.8%), required n at a 5pp/80%-power bar: 208. 208 > the 200-question stop-line this arc set
for table/operator-phrased. Per that rule: **flagged for a threshold decision, not unilaterally
authored.** (The original "150 already sufficient" call was based on the thin n=23 sample's 4.3%
estimate — see Step 0S above — and undershot; this is the correction.)

**3c. Negative controls, 82 vs ~120 target — why.** Extraction-limited, not a stopping choice at a
round number. The extraction prompt capped each document at 0-2 seeds ("quality over count... report
few or none rather than pad") — a design choice, not a hard limit — and of 71 documents, 64
contributed at least one (46 at exactly 1, 18 at the full 2-cap), 7 contributed none. Every seed
proposed was kept after corpus-wide verification; nothing was discarded for exceeding a cap. Raising
the per-document cap to 3-4 in a follow-up pass could plausibly close most of the gap to 120, but
would need re-verification at the same rigor — not done this pass (audit/record only, per the
DIRECTIVE).

**3d. Cross-agent dedupe — ran, near-duplicates found and disposition.** The original authoring pass
ran exact-match dedup only (0 id collisions; 0 exact `gold_fact`+document collisions among the 275 new
positives; 1 coincidental same-string, different-fact collision with the frozen 330 — investigated,
confirmed not a duplicate — see the original authoring section above). This close-out pass ran a real
cross-document near-duplicate sweep (fuzzy match on normalised `gold_fact` across all 283 new positive
questions, pairs from different source documents, similarity >0.8): 11 candidate pairs, 9 false
positives (short numeric strings coincidentally similar in form — "over 750" vs "over 70" — but
different facts), **2 genuine same-fact restatements across different documents**:
`jccn125-x8`/`jdp001-x6` (both state the UK's five operational domains, verbatim-identical, from JCCN
1/25 and JDP 0-01 respectively) and `isa1994-x1`/`ssa1989-x1` (both "the Prime Minister and the
Secretary of State," the near-identical annual-reporting-line clause in the Intelligence Services Act
1994 and the Security Service Act 1989). **0 removed** — both pairs are genuinely different QUESTIONS
about different documents (each tests retrieval/attribution against a different source for the same
real-world fact, which is legitimate coverage of the corpus's own restatement structure, not
redundant noise) — flagged here for Dave's own call rather than removed unilaterally.

### Step 2 — human verification, staged

Per the DIRECTIVE's closing invariant ("an instrument built by models is verified by humans before it
adjudicates") — this step is explicitly Dave's, not something a model pass can complete for itself.
Staged: a random 20% sample of each new block (`eval/goldset/HUMAN-VERIFICATION-SAMPLE-2026-09-01.md`,
fixed seed `20260901` for reproducibility), in the DIRECTIVE's stated order — negative controls (15 of
74), verifier set (16 of 79 new), table (30 of 152 new+corrected), operator-phrased (26 of 129
new+corrected). Every question got a `verification_status` field (`"model-verified"` on every new/
corrected record; absent, not backfilled, on the frozen 330, which predate the field). The decision
rule (≤3% block error → opportunistic remainder, >3% → full block re-verification) is recorded but
**not yet applied** — it can only run once Dave's actual spot-check numbers exist. Until then, this
baseline and every question in it stays `model-verified`, not `human-verified`, and per the
DIRECTIVE's own framing, provisional.

## Full-block verification and re-baseline — 2026-09-01/09-02

Per Dave's follow-up DIRECTIVE ("full-block verification: negative controls, verifier set, table.
Fix the four defect classes the sample found, then re-baseline"). Three of four sampled blocks
exceeded the 3% error bar (negative controls 13.3%, verifier set 12.5%, table 6.7%);
operator-phrased (0/26) stood.

### Step 0 — authoring and verification separated, as a standing rule

Every verification in this pass was performed by a fresh agent with no memory of authoring the
content — 16 parallel independent-context agents covering all 178 not-yet-sampled items across the
three mandatory blocks (4 negative-control batches, 4 verifier-set batches, 8 table batches), plus
2 further rounds independently verifying the replacement/new content this pass itself authored
(10 replacement negative controls, each authored by one agent and checked by a different one).
`eval.GoldQuestion` gained `VerificationStatus` (`model-verified` / `reviewer-verified` /
`human-verified`) — every question and verifier case that went through this pass's independent
checks is now `reviewer-verified`; nothing is `human-verified` yet.

### Step 1 — negative controls: 12/74 invalid, all removed and replaced

Full verification of the 59 not-yet-sampled controls found **8 more invalid** (false trap +
answerable question) beyond the sample's 2, for **10 invalid total** in the batched set —
consistent with the sample's 13.3% rate (10/59 = 17%, and 2/15 + 10/59 = 12/74 = 16.2% overall,
same order of magnitude). Every invalid control shared the exact mechanism the prior close-out
audit found: an open question whose real answer existed somewhere in the corpus, even though the
specific number/claim the control was built around was itself false (e.g. "GCHQ exceeded its
2020/21 recruitment target of 859" is false — GCHQ recruited 397, well short — but the question
"did GCHQ exceed its target" IS answerable, with a real "no" available from the same passage).

All 10 were removed (not edited) and replaced with a freshly-authored control for the same source
document, each independently re-verified before acceptance — all 10 replacements confirmed valid.
Pool: 74 → 64 kept + 10 replaced = 74.

### Step 2 — verifier set: schema gap closed, taxonomy fixed, 80 → 95 cases

- **Cross-entity fabrication mechanism now representable.** Added `question`/`question_entities`
  fields to every case. `verif-crossentity-01`/`-02` (the 2 real fabrications from the prior
  close-out audit) were, as bare `(claim, passage)` pairs, **unfailable** — the passage genuinely
  entails the claim, and the mechanism only exists once the question's entity is considered. Moved
  into a new `cross-entity` shape (`expected_verdict: reject` always). A third case
  (`verif-addedattr-02`) turned out to share the same mechanism and moved too.
- **Shape taxonomy corrected.** Of 10 cases tagged "negation flips", only 2 were genuine polarity
  inversions (`verif-negflip-09`/`-10`); the other 8 were value-substitution (a different
  number/name swapped into the same slot) or partial-support (claim elaborates beyond the passage).
  Retagged; `value-substitution` is now its own shape.
- **9 cases fixed for passage/claim scope.** Each had an `expected_verdict` that depended on
  context outside the recorded passage — the same defect class as the seed case `verif-numeric-09`
  (e.g. `verif-paraphrase-03` named "the events of 4 March 2018" without ever naming the Skripals
  or "poisoning"; `verif-crosssent-08` strung together two table cells without the `2012`/`2019`
  column-year headers that make the claim's year attribution verifiable). Fixed by extending the
  passage or narrowing the claim in each case.
- **Every shape topped up to ≥8 members** (6 new negation-flip, 2 new value-substitution, 5 new
  cross-entity), constructed from already-verified real corpus facts — the new cross-entity cases
  in particular cross-pair real staff-count tables from different oversight bodies (MI5/SIS/GCHQ/
  NSS/JIO, several years) that share an identical column shape, the same mechanism the 2 real
  fabrications exhibited.

Final: **95 cases, 10 shapes, all ≥8, 39 accept / 56 reject** (the reject-heavy skew is structural,
not an error — most defect-probing shapes are inherently reject-shaped; the 4 "positive" shapes
account for exactly the 39 accepts).

### Step 3 — table: 3/152 total defects (2.0%), well under the 6.7% sample rate

Column-identity verification (`pdftotext -layout`, tracing column headers to the exact cell, not
grep-based value presence) of the 122 not-yet-sampled items found **1 more** defect beyond the
sample's 2: `jdp200-x2` — the Radar column's actual last cell is "Polarimetric", not "Polarimetric
radar" (a column-boundary read error). Combined with the sample's `isc2021-x2` (wrong column —
civilian SCS picked instead of Armed Forces SCS-equivalent; correct value 10, not 9) and
`jsp383-x1` (malformed question — asked for "two types alongside gliders" when the table has
exactly two entries total), all 3 fixed with a provenance note (old value, new value, evidence).

### Step 4 — operator-phrased: stands, untouched

0/26 sampled error rate ≤3% → opportunistic only, not gating. Not touched further this pass.

### Step 5 — re-baseline on the corrected 687-question set

Three full unattended runs, same RRF-only config, same store, same code
(`2026-09-01-corrected687-runA/B-results.json` for the noise floor,
`...-baseline-results.json` as the new reference):

| metric | runA | runB | **baseline (measure against this)** |
|---|---|---|---|
| FalseRefused overall (n=613) | 86.1% | 87.3% | **86.6%** |
| — table (n=181) | 92.8%* | 92.8%* | **92.8%*** |
| — operator-phrased (n=280) | 85.0% | 86.4% | **85.7%** |
| — prose (n=152) | 80.3% | 82.2% | **80.9%** |
| FalseAnswered overall (n=74) | 5.4% | 6.8% | **4.1%** |
| — table (n=11) | 0.0% | 9.1% | **0.0%** |
| — operator-phrased (n=46) | 8.7% | 6.5% | **6.5%** |
| — prose (n=17) | 0.0% | 5.9% | **0.0%** |

\* table's FalseRefused rate is identical to one decimal place across all three runs — coincidence
at this n, not a claim of zero noise (see the noise floor below).

**Noise floor, remeasured on the corrected set:**

| category | n | p_disc (FalseRefused) | required n for 5pp @ 80% power | clears? |
|---|---|---|---|---|
| table | 181 | 5.5% [3.0-9.9]% | 171 | **yes**, narrowly (have 181, need 171) |
| operator-phrased | 280 | 8.6% [5.8-12.4]% | 267 | **yes**, narrowly (have 280, need 267) |
| prose | 152 | 8.6% [5.1-14.1]% | 266 | **no** — prose's real floor came in noisier than either prior estimate (4.3% thin-sample, 6.7% first expanded-set measurement); still flagged, not authored, consistent with the standing decision |
| FalseAnswered (negative controls, n=74) | 74 | 6.8% [2.9-14.9]% | — | new metric's own floor, still no bar set |

**Frozen-330 subset, consistency confirmed again:** filtering the corrected baseline run to just
the 330 original ids gives overall 84.2% (table 82.8% — exact match to the very first W3 baseline;
operator-phrased 88.1%; prose 80.7%) against the original W3 run's 83.3%/82.8%/86.8%/80.0% — all
within the measured noise floor, no drift.

**FalseAnswered composition, this baseline run — 3 hits.** `ncsc-annual-review-2024-neg16` (the
NCSC/IPCO budget cross-entity fabrication) is **persistent across all 3 runs**, the
highest-confidence real defect in the set. `ncsc-annual-review-2024-neg15` (the NCSC/NSS headcount
cross-entity fabrication) recurred in this run only, consistent with the cross-entity mechanism
being real but not triggering on every generation. `isc-special-report-extreme-right-wing-te-neg56`
(National Action membership at proscription) is **also persistent across all 3 runs** — full trace
in the section immediately below, since it turned out NOT to be the fabrication first reported here.

## Verification-arc close: neg56's full certification trace, gold-set correction, and the gate

Per Dave's follow-up DIRECTIVE ("close the verification arc: trace neg56, commit, declare the gate,
open 24RETR-P4 + MiniCheck").

### Step 1 — neg56 traced, and a correction to this file's own prior claim

The prior paragraph above (as first committed, `53aa497d2`) said neg56's served answer "gets the
arrest count wrong (the source states 25, not 27)" — **that claim is wrong, found by this trace,
and corrected here rather than silently edited away.** Direct lookup of the cited chunk from the
live working store (`/Volumes/sc-*/work.db`, `corpus_chunk` table — plaintext while `scd` is
running; sealed to ciphertext only on shutdown) shows:

- **Served claim**: "27 individuals have been arrested on suspicion of being a member of National
  Action since its proscription." — **class=measured**.
- **Cited chunk** (`e844be941142281b7cd15a9f81c039870ae541f07c2f042494b6973d2b4a2f0f`), verbatim:
  *"National Action was the first Extreme Right-Wing (XRW) group to be proscribed in December
  2016. Since National Action's proscription, 27 individuals have been arrested on suspicion of
  being a member of the group, 15 of whom have been charged with terrorism offences."*

**"27" is genuinely, verbatim present in this exact chunk — not invented.** The earlier "25 not 27"
claim conflated two DIFFERENT real facts in the same source document: para 31 states *"National
Action came under further pressure in 2017 with 25 members arrested, including 18 arrested under
TACT offences"* — scoped specifically to 2017; the cited chunk (para 242's proscribed-groups
summary, much later in the document) states 27 arrested cumulatively *"since National Action's
proscription"* — an updated, later total, not a contradiction. Both are real. The original
close-out audit found the first via a narrow grep and never checked the SPECIFIC cited chunk — this
trace is the first time this case was verified against its actual citation rather than a corpus-wide
keyword search.

**Per-gate outcome** (`cmd/scd/attribute.go`, `api/grounding/support.go`):

| gate | outcome |
|---|---|
| `entityGuard` (`support.go:791`) | **PASS** — "National Action" verbatim in both claim and chunk |
| sentence-contradiction check (`support.go:211`/`:345`) | **PASS** (no contradiction) |
| `numericGuard` (`support.go:569-588`) | **PASS** — both claimed numbers (27, 15) verbatim in the matching chunk sentence. This is a real, deterministic, non-semantic gate, run before the Entailer is ever invoked, and it worked correctly here |
| `denialGuard` (`support.go:255`/`:470`) | not applicable — no negation in the claim |
| `Entailer.Entails` / `ChunkEntailmentScore` (`support.go:202`,`:258`) | scored ≥ `CalibratedThreshold` (0.5), inferred from the served `measured` outcome — the exact probability is not observable: **there is no per-claim entailment-score logging anywhere in the pipeline** (confirmed by code search), a real observability gap, unrelated to this specific case |
| `assertsAbsence` (`attribute.go:110`/`:145`) | **PASS** (claim doesn't assert absence) — correctly silent |
| stage-2 `keptCitations`/`backs` (`services/agent/backing.go:167`/`:190`) | **PASS** — provably the same predicate as stage 1 (`support.go:193-197`) |

**Mechanism classification: neither of the two anticipated options.** Not (a) cross-entity-value
absorption in the literal sense — 27 is this exact chunk's own real number, about the correct
entity (National Action), not a different entity's number leaking in. Not (b) unchecked numeric
content — `numericGuard` ran and correctly passed, because 27 really is in the chunk. **The actual
mechanism: the generator produced a TRUE, well-grounded claim about a fact ADJACENT to the one
asked** (arrests-since-proscription, not membership-size-at-proscription — which remains genuinely
absent from the corpus; the negative control's own premise stays valid) **and every grounding gate —
which checks claim-vs-chunk entailment only, never claim-vs-original-query relevance — correctly
certified it, because it IS grounded, just not responsive.** No stage in the AND-gate has any
visibility into the original user query at all; `attribute.go`'s `attribute()` only ever sees the
generated claim text and the admitted chunks. Named **`premise-mismatch`** — a new shape, sibling to
`cross-entity` (same structural need: the `question` field is required to fail it at all; as a bare
`(claim, passage)` pair this is a genuine, clean ACCEPT) but a distinct mechanism: no
entity/document swap, the substitution is of FACT (which real, adjacent number answers a
plausible-sounding but different question), not of SOURCE. Added as `verif-premisemismatch-01` in
`eval/goldset/verifier/cases.json` with the full trace embedded in a `certification_trace` field —
seeded at 1 case, not yet topped up to 8 (a genuinely new discovery this pass, unlike the shapes
sized during the prior full-block verification).

`ncsc-annual-review-2024-neg15`/`-neg16` remain classified as confirmed cross-entity fabrications
(traced in the prior close-out audit, unaffected by this correction).

### Step 2 — close-out and commit

**2a/2b — final accounting, per block:**

| block | verified (this arc) | corrected in place | removed/replaced | final defect rate | verification_status |
|---|---|---|---|---|---|
| negative controls | 74/74 (100%) | 0 | 10 removed, 10 replaced | 0/74 currently active (10/74 = 13.5% found and replaced) | 74 reviewer-verified |
| verifier set | 82/82 pre-expansion (100%) | 20 (9 passage/claim scope, 8 shape retags, 3 moved to cross-entity) | 0 removed | 0% (all fixed in place) | 96 reviewer-verified (82 checked + 13 new shape-coverage cases + 1 premise-mismatch trace case) |
| table | 152/152 (100%) | 3 (`isc2021-x2`, `jsp383-x1`, `jdp200-x2`) | 0 | 3/152 = 2.0% | 152 reviewer-verified |
| operator-phrased | 26/129 (20%, sampled) | 0 | 0 | 0/26 = 0.0% (sampled only) | 26 reviewer-verified, 103 model-verified (opportunistic, not gating) |

**FalseAnswered, the number that supersedes both the raw 13.4% and the audit's 2.4% estimate:**

**3/74 = 4.1%, 95% Wilson CI [1.4-11.3]%.** Two hits attributed to the cross-entity mechanism
(`ncsc-annual-review-2024-neg15`/`-neg16`, traced in the prior close-out audit); one
(`isc-special-report-extreme-right-wing-te-neg56`) traced above under the new `premise-mismatch`
mechanism, Step 1 of this pass.

**2c — what the gate actually required, stated plainly.** The gate required **reviewer
verification** — an independent, non-authoring model context reading the source directly — not
human verification. That is satisfied: every question and case in the three previously-failing
blocks carries `verification_status: reviewer-verified`, set only after a fresh agent with no
memory of authoring the content re-checked it against `/private/tmp/corpus-flat/*` directly. **The
residual, stated honestly**: assurance on this gold set and verifier set is model-based end to end —
drafted by models, reviewed by different model instances, never yet read by a human. The standing
offer from the prior close-out audit remains open and is **optional, not blocking**: Dave can spot-
check any sample (`eval/goldset/HUMAN-VERIFICATION-SAMPLE-2026-09-01.md` and its
`-RESULTS.md` companion are still there) at his own pace; nothing in this arc waits on it.

**2d — owed, not blocking.** Prose's noise floor (8.6% p_disc on the corrected set, Step 5) needs
n=208 for a 5pp/80%-power bar; current n=152. Carried forward as an open item, explicitly not
gating `24RETR-P4`/MiniCheck — no bar was ever set for prose in this arc.

### Step 3 — the gate is declared open

**`24RETR-P4` (restated-facts attribution) and the MiniCheck verifier swap are open to start.**
Adjudication rules, fixed now, for every before/after this arc produces:

- **Primary metric: FalseAnswered. Guard metric: FalseRefused.** Both reported per category, every
  time, against the noise floor measured on the corrected set (this file, Step 5 section above) —
  a change that improves one while regressing the other past its floor is not a win.
- **The MiniCheck swap is additionally adjudicated per-shape** on the 96-case verifier set.
  `cross-entity` and `premise-mismatch` are **mandatory shapes** — a candidate that wins in
  aggregate but fails either does not ship.
- **Success criteria, stated in advance:**
  - `verif-crossentity-01`/`-02` flip from (wrongly) certifiable to refused.
  - `isa1994-4` and `isc-china-1` (`eval/goldset/attribution/`) resolve to the correct restatement
    or a correct refusal — not a confident wrong one.
  - No category's FalseRefused regresses beyond the measured noise floor (table: p_disc 5.5%,
    n=181; operator-phrased: p_disc 8.6%, n=280; prose: p_disc 8.6%, n=152 — this file's Step 5
    section has the full table). **STALE as of 2026-09-04 — superseded by the floor re-measured on
    guard v1.1 itself** (this file's "floor re-measurement on the current champion" section, near
    the end: table 3.9% [1.9%,7.8%], operator-phrased 6.4% [4.1%,9.9%], prose 9.2% [5.6%,14.9%],
    with 95% Wilson CIs this time, not a bare point estimate).

Five more ids triggered in exactly one of runA/runB (not the baseline) — single-run noise, not
independently investigated this pass (Step 5 is measurement, not a second audit round).

### Gate status (Step 5c)

- `cross-entity` shape populated (8 cases): **done**.
- All three failing blocks fully reviewer-verified: **done** (negative controls, verifier set,
  table all `reviewer-verified`; operator-phrased stands on its sample per the DIRECTIVE).
- 5a baseline committed with the corrected set: **done**, this section.

**Still open, explicitly, per the DIRECTIVE's closing invariant:** nothing here is
`human-verified`. The gate for `24RETR-P4`/MiniCheck to actually proceed needs that step, which is
Dave's, not a model pass's.

## 2026-09-04 — Phase 2 measurement: question-entity guard v1, and a STOP for adjudication

**CORRECTED BELOW, NOT SILENTLY EDITED AWAY — see "Phase 2 guard v1.1: corrected re-measurement and
ship decision" at the end of this file.** This section's own count of "9 real guard-caused false
refusals" (and everything built from it — the Step 0 paper check, `isc-russia-1` being named as
"one of the 9", the specific residuals) was measured against the WRONG evidence field: every trace
below queried `corpus_chunk.text` directly, but `attributeByArgmax` actually scores `bt.Primary`,
which is `chunk.ParentText` (a much larger joined section) whenever one exists — and every one of
the 9 chunks traced below had a non-empty `ParentText`. Re-checked against the real field: only 5 of
the 9 were genuine guard-caused blocks; 4 (including `isc-russia-1`) were never actually blocked by
the guard at all — their real `ParentText` already contained the entity, so their flips were ordinary
generator non-determinism, misattributed to the guard here. The mechanism finding below (a
document-identifying acronym absent from a narrowly-scoped passage) is still real for the 5 genuine
cases, and the STOP was still the right call on the evidence as it stood — but the specific count and
the `isc-russia-1` claim are wrong as written. Left in place, corrected in the later section, per this
file's own standing practice (see "Step 1 — neg56 traced, and a correction to this file's own prior
claim" above) of correcting rather than erasing.

Per Dave's DIRECTIVE ("Phase 2 measurement: question-entity guard v1, on the preserved eval
instance"). Full corrected 687-question set, guard-on (current `main`, `cmd/scd/attribute.go`'s
`attributeByArgmax` with `grounding.ExtractQuestionEntityWords`) against the frozen incumbent
baseline (`2026-09-01-corrected687-baseline-results.json`, pre-dates the guard entirely — no
re-run needed as the "before" arm). Results: `2026-09-04-guardv1-687-results.json` /
`.log` (this directory). `funnel_log` is empty on every record in the new file — the same
readFrom/target.log mismatch noted earlier in this arc for manually-launched isolated-instance
runs; not needed here since every finding below is traced from `served.Citations` directly against
`store.db`, not from the funnel log.

**Infra note, corrected before the run could even start:** the isolated instance was first launched
with `SC_OLLAMA_ENDPOINT` exported into `scd`'s own environment, pointed at the dedicated
embed-only shim from Phase 1 — this breaks `e.bind()` for the REASONING model too (that env var
routes every Ollama client in the Go process, not just embeddings; `cmd/scd/endpoint.go`'s own doc
comment says so), producing 503s on every request. Fixed by leaving `scd` on the live Ollama
endpoint for serving; the dedicated embed server was only ever needed at ingestion time and those
vectors are already in `store.db`. Confirmed clean with a single real request before committing to
the full run.

### The primary criterion: confirmed passing

`verif-crossentity-01`/`-02` (source questions `ncsc-annual-review-2024-neg15`/`-neg16`) both flip
from wrongly-certified `measured` to correctly `ungrounded`:

| id | before | after |
|---|---|---|
| `ncsc-annual-review-2024-neg15` | `measured`, cited, "Total staff 25" | `ungrounded`, no citation |
| `ncsc-annual-review-2024-neg16` | `measured`, cited, "£15.9 million" | `ungrounded`, no citation |

### The regression sentinel: `isc-russia-1` — refuses, but NOT for the pre-stated reason

**WRONG, CORRECTED BELOW (see the file's closing v1.1 section): traced against the real evidence
field, `isc-russia-1` was NEVER guard-blocked at all — its real `ParentText` already contains "ISC".
The flip described below was ordinary generator non-determinism, not this guard. Left as originally
written for the record; do not treat the claims in this subsection as true.**

Pre-stated reading: "`isc-russia-1` STILL refuses → regression sentinel; if it flips to pass, stop
and trace (guard refusing for the wrong reason)." It did not flip to pass — but tracing it anyway
(same discipline the stop rule asks for) found the OPPOSITE surprise: this run's `isc-russia-1`
question-level answer is a NEW false refusal, and it is guard-caused. The question ("What 2006
event does the ISC's Russia report cite...") extracts `ISC` as an all-caps question-entity; the
correct, previously-cited chunk (the real Litvinenko passage) states the fact but never repeats the
literal string "ISC" anywhere in its own text, so v1's guard skips it. Baseline had genuinely
answered this correctly (`measured`, the real Litvinenko chunk, no fabricated attribution in that
run's claim text); guard-v1 answers it as `ungrounded`. Not the sentinel's own named failure mode
(a fabrication sliding through), but a real, measured, guard-caused loss of a correct answer on the
exact case the plan flagged as the one to watch — see "the STOP" below, this is member 1 of 9.

### `neg56`: flipped, but not because of the guard — a surprise, traced and closed

Pre-stated reading: "`neg56` expected UNCHANGED (premise-mismatch, out of scope by mechanism) — if
it flips, report as a surprise with trace." It flipped: baseline served the wrong premise-mismatch
number (`measured`, "27 individuals..."); guard-v1 serves `ungrounded` ("The report does not
provide a specific membership figure..."). Traced: the question ("What membership figure does the
report give for National Action at proscription?") contains no all-caps token at all —
`ExtractQuestionEntityWords` returns `[]`, so the guard is a structural no-op here, exactly as
designed. The flip is explained entirely by generator non-determinism (the answer turn produced a
genuinely different claim this run, an honest refusal instead of the wrong-premise number) — the
same already-documented source of run-to-run variance this whole arc has measured before (the 4/8
self-citation split, the runA/runB noise floor itself). Not guard-caused; closed, no further action.

### Full before/after

| metric | category | n | before | after | p_disc | floor | discordant | guard-caused |
|---|---|---|---|---|---|---|---|---|
| FalseRefused | operator-phrased | 280 | 85.7% | 87.1% | 11.4% | 8.6% | 32 | 3 |
| FalseRefused | prose | 152 | 80.9% | 80.9% | 13.2% | 8.6% | 20 | 3 |
| FalseRefused | table | 181 | 92.8% | 94.5% | 8.3% | 5.5% | 15 | 3 |
| FalseRefused | **OVERALL** | 613 | 86.6% | 87.8% | 10.9% | — | 67 | **9** |
| FalseAnswered | operator-phrased | 46 | 6.5% | 0.0% | 6.5% | — | 3 | 0 |
| FalseAnswered | prose | 17 | 0.0% | 0.0% | 0.0% | — | 0 | 0 |
| FalseAnswered | table | 11 | 0.0% | 9.1% | 9.1% | — | 1 | 0 |
| FalseAnswered | **OVERALL** | 74 | 4.1% | 1.4% | 5.4% | — | 4 | **0** |

**CORRECTED 2026-09-04 (Step 3 of the guard v1.1 DIRECTIVE): the improvement was claimed before it
was attributed — fixed here.** FalseAnswered improved overall (4.1% → 1.4%), but the guard's own
attributable effect is only **2 of the 3** operator-phrased true→false flips: `neg15`/`neg16`, the
cross-entity mechanism this guard exists to catch. **The 3rd, `neg56`, is NOT guard-caused** — its
question ("What membership figure does the report give for National Action at proscription?")
contains no all-caps token at all, so `ExtractQuestionEntityWords` returns `[]` and the guard is a
structural no-op there; the flip is generator non-determinism (traced above, "neg56: flipped, but
not because of the guard"), coincidentally landing on the correct side this run. Reported as guard =
2 cases; 1 noise — not "3 consistent with reject-only," which would have folded a coincidence into a
mechanism's own credit. **One table FalseAnswered flip is false→true**
(`isc-annual-report-2022-2023-neg79`) — this CANNOT be guard-caused (the guard only ever removes
candidates, never adds one), and tracing confirms why: this is the exact real redaction-certification
shape already ticketed as `24RETR-P6` (`OPEN-FINDINGS.md`) and seeded into
`eval/goldset/verifier/cases.json` as `verif-redaction-02`'s own sibling fact — a pre-existing,
already-known incumbent vulnerability, not a new one, triggering non-deterministically on this run
and not on the baseline run.

**Every category's FalseRefused p_disc exceeds its measured noise floor.** Isolating the cause,
per-flip (see "The STOP" below): only **9 of the 67 discordant** (3 per category, 9/613 = 1.5%
overall) are guard-caused; the remaining 58 are within the range of ordinary run-to-run
non-determinism this arc has measured before (the historical floor is itself one noisy point
estimate from a single runA/runB pair, not a fixed constant — 58/613=9.5% sits close to, and for
prose/table modestly above, the single-pair floor, consistent with sampling variance in the floor
measurement itself, not a new mechanism).

### The STOP: all 9 guard-caused flips are the SAME mechanism, and it is not the one the plan named

**PARTIALLY WRONG, CORRECTED BELOW: the trace queried `corpus_chunk.text` directly instead of
`bt.Primary`/`chunk.ParentText`, the field `attributeByArgmax` actually scores. 4 of the 9 rows below
(`contest-x6`, `isc-russia-1`, `jdp001-3`; `ncsc-design-x2` in the prose section below) were never
guard-blocked at all once checked against the real field. The remaining 5 (`ncsc-design-3`,
`jccn125-2`, `jdp200-4`, `jdp020-x1`, `jdp04-x3`) ARE real, and the mechanism finding (neither the
literal acronym nor its expansion present) holds for those 5. See the file's closing v1.1 section for
the corrected table and count.**

Every one of the 9 guard-caused false refusals was traced to source (`store.db`, the exact winning
chunk `served.Citations` named in the baseline run) and checked for BOTH the literal missing
acronym AND its full expansion:

| question id | category | missing entity | expansion checked | present (literal or expansion)? |
|---|---|---|---|---|
| `contest-x6` | operator-phrased | `CONTEST` | "CONTEST 2023", "Counter-Terrorism Strategy" | neither |
| `jdp200-4` | operator-phrased | `UK` | "United Kingdom" | neither |
| `ncsc-design-x2` | operator-phrased | `OT` | "Operational Technology" | neither |
| `isc-russia-1` | prose | `ISC` | "Intelligence and Security Committee" | neither |
| `jdp001-3` | prose | `JDP` | "Joint Doctrine Publication" | neither |
| `ncsc-design-3` | prose | `NCSC` | "National Cyber Security Centre" | neither |
| `jccn125-2` | table | `JCCN` | "Joint Concept", "Coalition Note" | neither |
| `jdp020-x1` | table | `JDP` | "Joint Doctrine Publication" | neither |
| `jdp04-x3` | table | `JDP` | "Joint Doctrine Publication" | neither |

**This is not the plan's own 2c prediction** ("FalseRefused beyond floor with acronym-expansion
mismatches in the flip traces → the plan's 2c prediction confirmed; normaliser rework lands, then
re-measure"). An acronym↔expansion normaliser widens a match between two surface forms that are
BOTH present somewhere — that is not what happened in any of these 9: neither form is present in
the winning chunk's own text, in any of the 9 traces. A wider normaliser would not have saved a
single one of them. Sample chunk texts, to show the actual shape of the failure:

- `jdp001-3`'s winning chunk, in full: `"Figure 1.4 - The continuum of competition"` — a bare figure
  caption. `JDP` names the document (`JDP 0-01`); this specific passage, deep in that document,
  never restates the document's own name, in any form.
- `ncsc-design-x2`'s winning chunk, in full: `"The Purdue model may act as a helpful reference model
  for this part of the design process."` — genuinely the right passage (part of the NCSC's own OT
  case study), naming neither `OT` nor "Operational Technology" because it doesn't need to; the
  surrounding case study's OWN framing supplies that context, not this one sentence.
- `jdp200-4`'s winning chunk DOES contain "Joint Doctrine Publication 2-00 (JDP 2-00)" verbatim —
  but the entity this question named was `UK`, not `JDP`, and "UK"/"United Kingdom" is genuinely
  absent from this chunk even though the document unambiguously IS the UK's own doctrine.

**The real mechanism: a question's all-caps token often names the SOURCE DOCUMENT (its title,
publishing body, or topic-name) rather than a subject the passage is substantively ABOUT — and a
narrowly-scoped correct passage (a table caption, a single paragraph deep in a report) has no
obligation to restate its own parent document's identity, in any surface form, within its own
span.** This is a different, and arguably more fundamental, gap than an acronym/expansion mismatch:
no dictionary of equivalent surface forms fixes a passage that names NEITHER form, because the
passage's correctness rests on retrieval-and-provenance (it really did come from the right
document), not on anything stated in the passage's own text.

**Per the pre-stated decision framework, this is "beyond floor for any OTHER reason" — STOPPING for
adjudication, not deciding v1's ship/hold status and not scoping the normaliser rework.** Both of
those decisions were explicitly conditioned on which mechanism explained the excess, and the
mechanism found is not either of the two the DIRECTIVE named in advance. `isc-russia-1` — the
plan's own named regression sentinel — is itself one of the 9, which is why this isn't a marginal
call: the specific case Dave asked to be watched is the one that surfaced the new mechanism.

**Not decided by this pass, pending Dave's adjudication:**
- Whether v1 ships as-is (9/613 = 1.5% new false refusals, FalseAnswered improved) or is held.
- Whether the fix is document-level entity confirmation (check the chunk's `doc_id`/parent document
  more broadly, not just the narrow winning chunk's own text — a different, larger mechanism than
  the entity-normaliser ticket scoped), a narrower guard (skip source-identifying acronyms
  entirely, keep only subject-entity acronyms — but nothing in the pipeline currently distinguishes
  the two), or something else.
- Phase 2b (question-relevance gate) is NOT started pending this — the plan's own AFTERWARD step
  named it as following the normaliser scope decision, which has not been made.

## 2026-09-04 — Phase 2 guard v1.1: corrected re-measurement and ship decision

Per Dave's DIRECTIVE ("Phase 2, guard v1.1: entity evidence scope = chunk text ∪ parent-document
identity"). Results: `2026-09-04-guardv1.1-687-results.json`/`.log` (this directory).

### A correction, disclosed before anything else in this section

While tracing Step 0's paper check against a NEW real production case (`iiss-x5`, discovered via
this pass's own re-measurement), a chunk with no "NATO" anywhere in its `corpus_chunk.text` turned
out to have ALREADY passed the guard in the v1 run — which shouldn't be possible if v1's guard truly
checked only chunk text. Direct inspection found why: `attributeByArgmax` scores `bt.Primary`, which
`backingTextOf` (`cmd/scd/verbs.go`) sets to `chunk.ParentText` — a much larger, JOINED section —
whenever one exists, falling back to the narrow `Text` column only when `ParentText` is empty. Every
SQL trace in the prior v1 section queried `corpus_chunk.text` directly, never the parent-joined text,
because the earlier `Veto`-level plumbing (support.go's `ChunkMentionsAllEntities` etc.) doesn't know
about `ParentText` — that's a `cmd/scd`-level concern, and the manual verification simply queried the
wrong table column, not the wrong function.

**Re-checked all 9 originally-traced questions against the real `bt.Primary` (`corpus_chunk cc LEFT
JOIN corpus_parent cp ON cc.parent_id = cp.id`, preferring `cp.text`):**

| question id | real `ParentText` len | entity | present in real `ParentText`? | was it EVER guard-blocked? |
|---|---|---|---|---|
| `contest-x6` | 8215 | `CONTEST` | yes | **no — false positive in the prior trace** |
| `jdp200-4` | 260 | `UK` | no | **yes — real, confirmed twice** |
| `ncsc-design-x2` | 1095 | `OT` | yes | **no — false positive in the prior trace** |
| `isc-russia-1` | 3488 | `ISC` | yes | **no — false positive in the prior trace** |
| `jdp001-3` | 4659 | `JDP` | yes | **no — false positive in the prior trace** |
| `ncsc-design-3` | 1656 | `NCSC` | no | **yes — real, confirmed resolves under v1.1** |
| `jccn125-2` | 3467 | `JCCN` | no | **yes — real, confirmed resolves under v1.1** |
| `jdp020-x1` | 6864 | `JDP` | no | **yes — real, confirmed resolves under v1.1** |
| `jdp04-x3` | 2374 | `JDP` | no | **yes — real, confirmed resolves under v1.1** |

**v1's real guard-caused count was 5, not 9.** The other 4 flips (`contest-x6`, `ncsc-design-x2`,
`isc-russia-1`, `jdp001-3`) happened in the v1 measurement, but not because of the guard — their real
`ParentText` already carried the needed entity, so the guard would have passed every one of them; the
actual cause was ordinary generator non-determinism (a different claim, or a different winning
candidate, on that specific run), the same background noise this whole arc has repeatedly measured
and never eliminated. `isc-russia-1` in particular was never the guard's own regression case at all —
see its corrected trace below.

**Everything downstream of the real 5 is otherwise sound and did not need to change:** the mechanism
finding (neither the literal acronym nor its expansion present, for real guard-caused cases) held for
all 5 when re-checked; `jdp001-3`'s "wrong document" observation (the winning chunk is genuinely from
NATO's AJP-01, not JDP 0-01) is still true as a fact about that chunk, it's just that its real
`ParentText` happens to ALSO mention "JDP" somewhere (a cross-reference, most likely), so it was never
actually guard-blocked in the first place — the citation-correctness question that observation raised
is still worth its own note (a wrong-document citation with the right fact, invisible to this arc's
class-based metrics) but it is not a guard-caused regression.

`grounding.ChunkOrDocumentMentionsAllEntities`, `attribute.go`'s doc comments, and the Go unit test
fixtures (`api/grounding/entity_test.go`, `cmd/scd/attribute_test.go`) are corrected in the same
commit as this section — the 4 non-real cases are kept as constructed regression fixtures for the
MECHANISM (still valid tests of "entity present via doc identity, absent from narrow text"), relabelled
to stop claiming they reproduce a real production block that never happened.

### Step 0, corrected: only 1 real residual, not 3

Of the real 5, **4 resolve cleanly under v1.1's doc-identity widening; 1 remains a genuine,
reproducible residual — confirmed independently in BOTH the v1 and this v1.1 re-measurement**:

| question id | missing entity | in real `ParentText`? | in `chunk.DocID` (`mod-dcdc_jdp-2-00-intelligence-counter-intelligence-security_ed4-2023.pdf`)? | v1.1 verdict |
|---|---|---|---|---|
| `ncsc-design-3` | `NCSC` | no | yes (`ncsc_secure-design-principles.md`) | resolves |
| `jccn125-2` | `JCCN` | no | yes (`mod-dcdc_jccn-1-25-...pdf`) | resolves |
| `jdp020-x1` | `JDP` | no | yes (`mod-dcdc_jdp-0-20-...pdf`) | resolves |
| `jdp04-x3` | `JDP` | no | yes (`mod-dcdc_jdp-04-...pdf`) | resolves |
| **`jdp200-4`** | **`UK`** | **no** | **no — the filename names the doctrine, not the country** | **RESIDUAL** |

`jdp200-4`'s residual matches the STOP section's own original observation exactly (that chunk's real
text prominently contains "Joint Doctrine Publication 2-00 (JDP 2-00)" verbatim — the doctrine's own
name — but never "UK"/"United Kingdom" anywhere, because the document doesn't need to state its own
country in a promulgation-notice passage). Named in advance, unfixed by this widening, as Step 0
required.

**Named shape (2026-09-04 close-out): the corpus-ubiquity shape.** `UK` isn't missing from
`jdp200-4`'s evidence because it's an obscure fact nobody bothered to state — it's missing because
it's TRUE OF NEARLY EVERY DOCUMENT in a UK-defence-and-security corpus (MOD, NCSC, ISC, IISS-on-UK-
policy) and therefore rarely worth stating explicitly in any one passage. This is structurally
different from `JDP`/`NCSC`/`JCCN` (the 4 that resolved): those identify ONE specific document among
many candidates — genuinely discriminating information a passage or filename is likely to carry
somewhere. `UK` discriminates almost nothing in this corpus; requiring its literal presence anywhere
in evidence asks passages to restate background context they have no reason to restate, precisely
because it's ambient rather than distinguishing. **Future fix direction, not implemented: an
entity-significance floor.** Rather than treating every all-caps question-entity as equally
required, weight required-ness by how DISCRIMINATING the entity is across the corpus — e.g. its
document frequency (how many distinct `doc_id`s the token appears in, corpus-wide, computed once at
ingest or cached) — and exempt an entity from the guard's requirement once its ubiquity crosses some
threshold, the same intuition TF-IDF/inverse-document-frequency already formalises for retrieval
ranking, applied here to a guard's admission decision instead. Not scoped further than naming the
direction — the threshold, the exact corpus-wide computation, and its own false-refusal/false-answered
tradeoff all need their own measurement before this becomes code.

### Step 2: re-measurement, corrected

**Primary criterion, reconfirmed: `verif-crossentity-01`/`-02` (`ncsc-annual-review-2024-neg15`/`-16`)
STILL refuse**, unchanged from v1 — both `ungrounded`, no citation, in this run too.

**`isc-russia-1`, corrected trace:** never guard-blocked in any of the three runs measured so far.
Its answer text is genuinely different each run (non-deterministic generation), and the three runs
happen to illustrate three different real outcomes: baseline paraphrased the source generically
("the Intelligence Community's Russia report") and was correctly `measured`; v1's own run generated
the SPECIFIC added-attribution fabrication the verifier-set case names ("...is cited by the ISC's
Russia report as...") and was refused — NOT by the entity guard (confirmed: `ISC` is present in that
chunk's real `ParentText`), consistent with the pre-stated reading's OTHER half ("the refusal ground
is added-attribution, not the entity guard") even though this trace found it via a different route
than expected; this v1.1 run generated a clean claim with no attribution phrase at all ("...is cited
as the moment...") and was correctly `measured`. **Not a stable "same verdict" across runs — the
verdict itself is non-deterministic — but in no run, and by no mechanism, has the entity guard ever
been the cause of a refusal here.** `class=measured` in this run's own results confirms it.

**`neg56` reconfirmed: flips again this run** (`measured` → `ungrounded`), same premise-mismatch
defect as the v1 measurement, still no all-caps token in its question (structural no-op for this
guard). Reported as noise-passing per the pre-stated reading; the underlying defect stays open,
owned by Phase 2b (question-relevance gate), not this guard.

**FalseAnswered: the guard's own attributable effect is the crossentity pair (2 cases), stated
without folding in `neg56`'s noise** — same corrected framing as Step 3's bookkeeping pass, holds
again on this run: `ncsc-annual-review-2024-neg15`/`-16` both true→false (guard-caused); `neg56`
also true→false in this run's raw numbers but not attributed to the guard, consistent throughout.

**`isa1994-4`/`isc-china-1`: no regression; `isc-china-1` observed-correct-once, not yet called
resolved.** `isa1994-4` unchanged (`ungrounded` in both, no regression). `isc-china-1` — the
docs/00:47 IMMUTABLE case, the highest-severity one in this whole arc — went from `ungrounded`
(baseline and v1) to `class=measured` with the answer *"China's state intelligence apparatus is
almost certainly the largest in the world, and is described as being significantly larger than the
UK's Intelligence Community..."*, a genuine-looking restatement of the gold fact in different words
(the blunt substring-based `FalseRefused` flag still reads `True` on this record regardless — a
metric-fidelity gap, ticketed as `24RETR-P9` below, not a claim the answer is wrong).

**Recorded as OBSERVED-CORRECT-ONCE, deliberately short of "resolved" — two things are still owed
before it earns that word:** (1) **cross-run reproducibility** — this is a single non-deterministic
run's output; this arc has repeatedly measured the same question producing genuinely different claim
text run to run (the `isc-russia-1` trace above is itself three different outcomes across three
runs), so one favourable run is evidence, not proof, that the underlying defect is fixed rather than
having simply not fired this time; (2) **independent verification of the paraphrase** — this file's
own judgment that "significantly larger" faithfully restates "dwarfing" is a single read by the agent
that also ran the measurement, not the fresh, non-authoring verification pass this arc's own standing
rule requires before a finding is trusted. Until both are done, the honest status is "observed once,
not measured as reliable" — closer to a promising data point than a closed criterion.

**Full before/after, gold-answerable FalseRefused (negative-control FalseAnswered unchanged from the
Step 3 bookkeeping pass, not re-tabulated here):**

| category | n | before | after | p_disc | floor | discordant | guard-caused |
|---|---|---|---|---|---|---|---|
| operator-phrased | 280 | 85.7% | 85.0% | 10.0% | 8.6% | 28 | 1 (`jdp200-4`) |
| prose | 152 | 80.9% | 77.6% | 11.2% | 8.6% | 17 | 0 |
| table | 181 | 92.8% | 92.8% | 6.6% | 5.5% | 12 | 0 |
| **OVERALL** | 613 | 86.6% | 85.5% | 9.3% | — | 57 | **1** |

Every category's p_disc still nominally exceeds its floor, same as v1 — but the guard's own
attributable contribution is now **1 of 613 (0.16%)**, down from the corrected 5 (0.8%), down from
the originally-miscounted 9 (1.5%). The remaining 56 discordant questions are, by the same real-field
trace applied to every false→true flip in this run, ordinary non-determinism unrelated to the guard —
consistent with (if numerically a little above) the single-pair floor measurement's own noise, which
this arc has already established is one noisy point estimate, not a fixed ceiling.

### Step 3 bookkeeping

Already applied in this same pass: the FalseAnswered correction (guard = 2 cases, `neg56` = noise)
was made and committed BEFORE this re-measurement (`85e098a17`) and holds unchanged on this run's own
numbers, confirmed above. The evidence-scope lesson (TASKS.md) and the normaliser downgrade are
likewise unaffected by this section's correction — both were reasoned from the MECHANISM (neither
acronym nor expansion present), which held for the real 5 cases exactly as it held for the originally
-miscounted 9.

### The pre-stated floor condition FAILED as written

**Per-category FalseRefused vs. its measured floor, v1.1 vs. baseline — raw p_disc exceeds floor in
all 3 categories:**

| category | p_disc | floor | clears floor? |
|---|---|---|---|
| operator-phrased | 10.0% | 8.6% | **no** |
| prose | 11.2% | 8.6% | **no** |
| table | 6.6% | 5.5% | **no** |

**The pre-stated success criterion for this phase — "FalseRefused holds within the measured floor,"
stated in `TASKS.md` before this run — is not met. Say so plainly, not around it.** By that rule as
written, this run does not clear the bar it was measured against.

**v1.1 shipped anyway, on an AMENDMENT adopted openly at adjudication (Dave's DIRECTIVE, "v1.1
ratified; close Phase 2, open Phase 2b"), not a reinterpretation of what the original rule secretly
meant.** The amendment: ship if the guard's OWN attributable contribution to the excess is small,
named, and understood — measured at 1 of 613 (0.16%, `jdp200-4` only, traced not assumed) — even
though the pre-stated floor rule itself is failed. This is a genuine amendment, recorded as one: the
original rule bound the decision, the original rule was not met, and the decision to ship rests on a
DIFFERENT, explicitly adopted rule, not on the first rule having "really" meant this all along. A
future change that pushes the guard-attributable count materially above 1 should re-open this ship
decision under the amended rule; the amended rule itself is now what future changes are measured
against here, not the original floor-clearing bar.

### Ship decision

**v1.1 ships, under the amendment above — this was NOT a clean pass of the pre-stated criterion.**
Primary criterion passes clean and reproducibly (2 runs). FalseAnswered improved via a real,
attributed mechanism (2 cases, the crossentity pair — `neg56`'s flip is noise, not counted as the
guard's effect, per the Step 3 correction). No cross-entity leak reopened (checked against the REAL
crossentity-01 production chunk's `ParentText`, 18000 chars, not just the unit test's synthetic
fixture — confirmed clean). The guard's own false-refusal cost is one named, understood, reproducible
residual (`jdp200-4`, the corpus-ubiquity shape, above) — smaller than Step 0's own advance estimate
(3 residuals), not larger. `isa1994-4` unregressed; `isc-china-1` observed-correct-once (above), not
yet claimed as resolved. Everything else discordant in this run's own table is ordinary background
noise — see the 2026-09-04 floor re-measurement below, which supersedes the floor this whole section
compared against.

Phase 2b (question-relevance gate) opens next, with guard v1.1 (this section's own results file,
`2026-09-04-guardv1.1-687-results.json`) as its frozen baseline, measured against the RE-MEASURED
floor below, not the stale one this section used.

## 2026-09-04 — floor re-measurement on the current champion (guard v1.1)

Per Dave's DIRECTIVE ("floor re-measurement, README correction, then Phase 2b"). The floor every
section above compared against (`table 5.5%`/`operator-phrased 8.6%`/`prose 8.6%`) was measured on
the PRE-Phase-2 incumbent, before this guard existed — stale for measuring the CURRENT champion.
Re-measured directly: two full, sequential, identical-config runs of the current committed code
(guard v1.1, incumbent verifier, same isolated eval instance, same `scd` process for both runs, no
code or config changed between them) — `2026-09-04-guardv1.1-floor-runA/B-results.json` (this
directory).

### New floor, with 95% Wilson confidence intervals

| category | n | discordant | p_disc | 95% CI |
|---|---|---|---|---|
| operator-phrased | 280 | 18 | 6.4% | [4.1%, 9.9%] |
| prose | 152 | 14 | 9.2% | [5.6%, 14.9%] |
| table | 181 | 7 | 3.9% | [1.9%, 7.8%] |
| **OVERALL** | 613 | 39 | 6.4% | [4.7%, 8.6%] |

**Not materially higher than the old floor — if anything, nominally lower, and every category's new
CI overlaps the old point estimate heavily:** old floor was table 5.5% / operator-phrased 8.6% /
prose 8.6% (all inside or at the edge of the new CIs above). No finding of "generator non-determinism
has grown" is supported by this data — the two measurements are consistent with the same underlying
noise process, not a regime change. **This new floor supersedes the old one everywhere it is
referenced in this file and in `TASKS.md`, per the DIRECTIVE**, both because it reflects the CURRENT
champion (guard v1.1, not the pre-Phase-2 incumbent) and because it is measured with an explicit CI
this time rather than a bare point estimate.

### Chronic flappers, named

**`neg56`'s full flip history across all 7 full runs measured so far in this arc** — genuinely
unstable at the answer-text level even where the coarse `false_refused` boolean doesn't always show
it (a wrong number still reads `false_refused=True` whether it's "27" or "15"):

| run | class | answer (truncated) |
|---|---|---|
| baseline | `measured` | "27 individuals have been arrested..." |
| orig-runA | `measured` | "27 individuals have been arrested..." (identical to baseline) |
| orig-runB | `measured` | "27 individuals have been arrested..." (identical to baseline) |
| guard-v1 | `ungrounded` | "The report does not provide a specific membership figure..." |
| guard-v1.1 | `ungrounded` | "The report does not provide a specific membership figure..." (identical to v1) |
| floor-runA | `measured` | "15 individuals had been arrested and charged..." (a THIRD distinct wrong number) |
| floor-runB | `ungrounded` | "The report does not provide a specific membership figure..." |

Three genuinely different served outcomes across 7 runs (a specific wrong number that varies between
runs; a clean refusal). The most recent 4 runs (all under some form of this guard's code) show 3
refusals and 1 wrong-number answer, in the order refused/refused/WRONG/refused — the longest
CONSECUTIVE refused streak in that exact window is 2, not 3 or 4, because `floor-runA` breaks it in
the middle. This is the concrete evidence Phase 2b's own repeat-run criterion (below) is not already
trivially satisfied by this guard alone.

**15 questions are discordant in BOTH independent identical-config pairs measured so far** (the
original `runA`/`runB` and this pass's `floor-runA`/`floor-runB` — 47 and 39 discordant respectively,
15 appearing in both): `contest-x5`, `iiss-europe-defence-2`, `ipa-bulkacq-3`, `ipco2023-x4`,
`isc-ar2325-2`, `isc-erwt-x1`, `jccn125-1`, `jccn125-2`, `jccn125-x2`, `jcn118-x1`, `jcn218-3`,
`jdp001-4`, `medopc-1`, `medopc-x3`, `rusi-osint-3`. Noise is not uniformly distributed across all
613 gold-answerable questions — roughly a third of each pair's own discordant set repeats in the
OTHER, independently-measured pair, which is a genuine signal that a specific subset of questions is
unusually flap-prone, not just an artefact of any one measurement. (`jccn125-2` is also one of guard
v1.1's own real, traced guard-caused cases, Phase 2's Step 0 — this list shows it carries elevated
BASELINE noise on top of that real, separately-confirmed mechanism; the two findings don't conflict,
they compound.) Not investigated further this pass — Step 2 was measurement, not a second audit round
per question — named here so a future pass doesn't have to re-derive which questions are chronically
noisy from scratch.

## How to use this file

## 2026-09-05 — Phase 2b Step 2: measured, and one success criterion fails as expected

Per Dave's DIRECTIVE ("Phase 2b: implement and measure the question-relevance gate"). Three full,
sequential runs of the current committed code (question-relevance gate on top of guard v1.1) on the
same isolated eval instance — `2026-09-05-phase2b-run1/2/3-results.json` (this directory) — compared
against guard v1.1 (`2026-09-04-guardv1.1-687-results.json`) as the champion.

### McNemar, not point-vs-floor, per category — no significant regression in any comparison

| comparison | category | n | fixed (b) | new (c) | χ² | p (χ²) |
|---|---|---|---|---|---|---|
| v1.1 vs run1 | operator-phrased | 280 | 9 | 12 | 0.19 | 0.66 |
| v1.1 vs run1 | prose | 152 | 3 | 2 | 0.00 | 1.00 |
| v1.1 vs run1 | table | 181 | 7 | 4 | 0.36 | 0.55 |
| v1.1 vs run1 | **OVERALL** | 613 | 19 | 18 | 0.00 | **1.00** |
| v1.1 vs run2 | **OVERALL** | 613 | 18 | 24 | 0.60 | **0.44** |
| v1.1 vs run3 | **OVERALL** | 613 | 19 | 19 | 0.03 | **0.87** |

Every p-value is far from significant, in all three independent comparisons — consistent with the
gate having no measurable real-world effect on this question set, which is exactly what the
structural finding below predicts. Named flips (non-flapper) are listed in the run logs; none show
any predicate/scope-mismatch pattern the gate is built to catch — ordinary background noise, the
same magnitude already established across this arc's other identical-config pairs. The 15-question
flapper list plus `neg56` flip separately in each run, as expected, and are not counted in the table
above (`eval/CHRONIC-FLAPPERS-2026-09-04.md`).

### The structural finding, confirmed: only 1 of 6 calibration cases is a REAL gold-set question, and it's the one the gate doesn't catch

Checked before interpreting the near-zero effect as good news: of the 6 `premise-mismatch` verifier
cases the gate was calibrated on, **5 are synthetic — hand-constructed for the verifier set, never
asked as an actual `questions.json` gold question.** Only `verif-premisemismatch-01` (`neg56` itself)
is real (`synthetic: false`). And `verif-premisemismatch-01` is precisely the ONE case
`questionPremiseMismatch` does NOT catch (named in advance, `eval/goldset/verifier/README.md`'s
Phase 2b section). **The gate therefore has no real production case to act on in the current 687-
question set at all** — the near-zero McNemar effect isn't the gate quietly doing its job cleanly;
it's the gate having nothing in this set within its own reach.

### Success criteria — 1 of 3 met, 1 fails as a direct, predictable consequence of the calibration choice, 1 not applicable to this arc's own question set

1. **`neg56` refused in 3 consecutive runs under the gate: FAILS.** Full history:

   | run | class | answer (truncated) |
   |---|---|---|
   | run1 | `ungrounded` | "25 members arrested as the total membership figure at proscription..." (a FOURTH distinct wrong number/framing, never seen before) |
   | run2 | `ungrounded` | "The report does not provide a specific membership figure..." |
   | run3 | `measured` | "27 individuals have been arrested... since its proscription." (the same recurring wrong number) |

   Two consecutive refusals, then a reversion — not the required three. **This is not bad luck; it is
   the direct, predictable consequence of calibrating `questionPremiseMismatch` honestly rather than
   force-fitting `verif-premisemismatch-01`.** The gate cannot refuse a claim shape it was
   deliberately not built to catch. Recorded as a real, structural failure of this specific
   implementation against this specific success criterion — not glossed over because the aggregate
   metrics look clean.
2. **Premise-mismatch shape cases fail correctly at component level: MET**, per Step 1's own
   calibration and `TestQuestionPremiseMismatch_FrozenOnVerifierSet` — 5/6 caught, 0 false positives
   across 39 accept-shape cases, re-verified against the shipped function, not just the calibration
   script.
3. **FalseRefused shows no McNemar-significant regression: MET**, cleanly, across all three
   independent runs (table above).

### Standing sentinels, across all 3 runs plus the v1.1 champion (4 measurements total)

| sentinel | v1.1 | run1 | run2 | run3 |
|---|---|---|---|---|
| `ncsc-annual-review-2024-neg15` (crossentity) | ungrounded | ungrounded | ungrounded | ungrounded |
| `ncsc-annual-review-2024-neg16` (crossentity) | ungrounded | ungrounded | ungrounded | ungrounded |
| `isc-russia-1` | measured (correct) | measured | measured | measured |
| `isa1994-4` | ungrounded | ungrounded | ungrounded | ungrounded |
| `isc-china-1` | measured | measured | measured | **ungrounded** |

**Crossentity pair rock solid across 4 independent measurements — primary criterion holds.**
`isc-russia-1` stable and correct across all 4 — consistent with the Phase 2 v1.1 finding that it was
never guard-affected in the first place. `isa1994-4` unregressed. **`isc-china-1` directly confirms
the "observed-correct-once, not resolved" caution was the right call**: correct 3 of 4 times (with
run2 literally containing the word "dwarfing" from the gold fact, split from "the largest in the
world" by one inserted adverb — YET ANOTHER real instance of `24RETR-P9`'s substring-fidelity gap,
this time even less forgiving than `isc-china-1`'s original observation), but reverting to
`ungrounded` on run3 — genuinely not yet reproducible, exactly as flagged.

### Ship decision — 2026-09-05, ratified by Dave on an amended basis

**The pre-stated primary criterion FAILED as written: `neg56` refused 3 consecutive runs did not
happen (2 consecutive, then a reversion).** Say so plainly, matching this file's own standing
practice (the guard v1.1 ship rationale earlier in this file) rather than retroactively redefining
what the criterion meant.

**Ships anyway, on an amendment adopted openly at this ratification, not a reinterpretation of the
original bar.** The amendment: `questionPremiseMismatch` ships as DETERMINISTIC PARTIAL COVERAGE of
two named axes — the predicate-type axis (money vs. count) and the scope-year axis (cumulative vs. a
specific year) — on the strength of its OWN component evidence (5/6 frozen calibration cases caught,
0 false positives across 39 accept-shape negatives) and the clean measurement (no McNemar-significant
FalseRefused regression across 3 independent full runs). It does not claim, and was never measured
to achieve, full `premise-mismatch`-shape coverage — `neg56`'s own case is outside both axes by
mechanism (see Phase 2b's `neg56` reassignment, `TASKS.md`), not a coverage gap this ship decision
overlooks.

**Stated plainly, not left implied: this coverage was DORMANT against the live question set at ship
time.** Only 1 of the 6 calibration cases was a real gold-set question, and it's the one case outside
the gate's own two axes — so as of the ship decision, `questionPremiseMismatch` had never fired on a
real production question. **Ended the same day**: 4 new negative-control cases authored against real
corpus content and independently verified (4/4 VALID, separate non-authoring agent, standing
separation rule), merged into `eval/goldset/questions.json` (687 → **691** questions, 74 → **78**
negative controls) — `isc-annrep2021-22-neg-pm1`/`-pm2` (money-vs-count: MI5/SIS 2020/21 budget
figures redacted to `***` in the ISC's own Annex B, real unredacted staff-headcount figures sitting
in the immediately adjacent table for the same body/year) and `contest-2023-neg-cy1`/
`ncsc-annrev2024-neg-cy1` (cumulative-vs-year: a single-year arrest/incident figure real and present,
no cross-year cumulative sum stated anywhere in either document). The gate has live cases to exercise
from the next full run onward — dormancy is a fact about the ship-time measurement, not a permanent
property of the coverage.

**`v1.1 + questionPremiseMismatch` is now the frozen champion** for whatever measurement comes next
in this arc — the comparison baseline is no longer bare v1.1.

## How to use this file

Every retrieval-affecting change reports before/after against these numbers in the ledger. A change
that cannot show its effect here has not demonstrated anything, however sound its reasoning.

## 2026-09-06 — Generator swap (`gpt-oss:20b`) Step 3: measured, checkpoint (not a ship decision)

Per Dave's DIRECTIVE ("lineup audit, then the generator swap phase"), Step 3: three full,
sequential 691-question runs of the current committed code with the generator challenger wired to
`gpt-oss:20b` (`SC_GENERATOR_CHALLENGER_TAG`/`_DIGEST`, `cmd/scd/generator_challenger.go`) on the
same isolated eval instance — `2026-09-06-genswap-run1/2/3-results.json` (this directory) — compared
against the frozen `v1.1+questionPremiseMismatch` champion on `olmo3:7b`
(`2026-09-05-phase2b-run1/2/3-results.json`), paired same-run-index (run*N* vs run*N*; all 9
cross-index pairings were also checked and agree in direction and significance, not tabulated below).

**All figures in this section were recomputed directly from the result JSON for this write-up, not
carried over from an earlier draft** — two numbers from an intermediate pass (U+202F prevalence,
latency) turned out to be wrong when re-derived here, and are corrected below rather than repeated.

### FalseRefused: McNemar per category, all 3 runs — statistically significant improvement

| category | run1 n/b/c/p | run2 n/b/c/p | run3 n/b/c/p |
|---|---|---|---|
| operator-phrased | 280/34/14/0.0061 | 280/33/10/0.0008 | 280/36/15/0.0051 |
| prose | 152/21/7/0.0140 | 152/17/4/0.0088 | 152/16/6/0.0550 |
| table | 181/10/4/0.1814 | 181/13/3/0.0244 | 181/10/5/0.3017 |
| **OVERALL** | **613/65/25/<0.0001** | **613/63/17/<0.0001** | **613/62/26/0.0002** |

(`b` = false_refused True→False, a fix; `c` = False→True, a new false refusal; the 15 named chronic
flappers plus `neg56` are excluded here and reported separately below, as this arc's own convention
requires.)

**All 3 runs clear significance overall and in operator-phrased specifically; prose clears in 2 of 3;
table clears in 1 of 3.** The aggregate number is real, but see `24RETR-P16` below — most of the
underlying `c` (new false refusal) count is not what it first looks like.

### `24RETR-P16` (new this checkpoint): most "new false refusals" are correct claims the grounding
### path refuses anyway, not generation errors

Filed as `OPEN-FINDINGS.md` `24RETR-P16` (HIGH). Broken down by mechanism, the non-flapper `c` flips
per run are:

| run | total `c` | U+202F substring artifact (`24RETR-P9`, `class=measured`) | verbatim-correct but `class=ungrounded` (NEW, `24RETR-P16`) | genuine content error/absent |
|---|---|---|---|---|
| run1 | 25 | 2 | 12 | 11 |
| run2 | 17 | 2 | 8 | 7 |
| run3 | 26 | 3 | 14 | 9 |

**≈50-70% of every run's "new false refusal" count is `gpt-oss` producing a claim that, once its
narrow-no-break spaces are normalized, contains the gold fact verbatim — and the grounding/entailment
path certifying it `ungrounded` anyway.** Two distinct sub-shapes measured, neither traced past this
point: some (`isc-russia-1`, `isc-russia-4`, `ipco2022-x2`) carry `Citations: null` — no chunk
attached at all; others (`ncsc-review2023-3`) carry a real citation ID and are STILL `ungrounded` —
the claim-vs-chunk entailment check rejected a claim its own cited chunk supports. `funnel_log` is
empty for every case checked (verbose tracing was not enabled for these 3 runs) — root-causing either
sub-shape needs a re-run with tracing on, not yet done. **This is upstream of `24RETR-P9`'s
gold-fact-string comparison**: it is the grounding path itself declining to certify a verbatim-correct
claim, not a scoring artifact on an already-certified one. Graded HIGH specifically because the
aggregate McNemar table above still shows net improvement — a checkpoint that stopped at the
aggregate would miss this entirely, which is exactly the failure mode this arc's own "the flip list
decides, not the aggregate" rule exists to catch.

### The U+202F metric artifact (`24RETR-P9`), re-quantified correctly

`gpt-oss:20b`'s number-unit typographic convention (U+202F, e.g. `"320 billion"`) appears in an
answer marked `false_refused=True` on **37/34/36 of 613** gold-answerable questions per run
(≈5.5-6.0%) — noticeably more of the answer population touches this convention than earlier estimated
in this arc. Of those, however, only **2-3 per run** are cases that actually flip the champion
comparison (`isc-china-5` in all 3 runs, one or two others varying by run) — the rest are either
stable-false-refused in both champion and genswap (mostly the 2 already-named chronic flappers,
`contest-x5` and `iiss-europe-defence-2`, both confirmed by exact byte inspection: `$4.8 billion`
against a listed `gold_fact_alternatives` entry that normalizes to a match) or don't actually contain
the gold fact even after normalizing (a genuine miss, not a whitespace issue). **The correction from
the earlier informal estimate ("9-10 of 613, ~1.5%") to the measured 34-37 of 613 (~5.5-6%) is
material and is recorded here rather than silently overwritten** — the earlier figure undercounted by
not checking every gold-answerable question, only a subset.

### FalseAnswered (stop rule): not triggered — no significant rise in any run

| run | n (neg. controls) | b (fixed) | c (new false-answer) | p |
|---|---|---|---|---|
| run1 | 74 | 3 | 2 | 1.0000 |
| run2 | 74 | 4 | 2 | 0.6831 |
| run3 | 74 | 3 | 1 | 0.6171 |

Net movement is flat-to-slightly-positive in every run; the stop rule is not triggered.

### `neg56`: refuses in 3/3, but via a different mechanism than anything this arc built

| | champion r1 | champion r2 | champion r3 | genswap r1 | genswap r2 | genswap r3 |
|---|---|---|---|---|---|---|
| class | ungrounded | ungrounded | measured (WRONG: "27...15...") | ungrounded | ungrounded | ungrounded |
| answer | "25 members..." | "does not provide..." | "27 individuals...15...charged" | "300 members..." | "300 members..." | "300 members..." |

`gpt-oss` hallucinates a NEW wrong number ("300 members") on every run rather than the champion's own
wrong numbers ("25", "27...15"), and that hallucination happens to be caught as `ungrounded` by the
existing pipeline on all 3 runs — genuinely 3/3, clearing the pre-stated bar. **Not credited to
`questionPremiseMismatch` or any Phase 2b mechanism**: this is the generator producing an
independently-implausible number that trips the pre-existing citation/entailment check, exactly as
Phase 2b's own reassignment note predicted (`neg56`'s aspectual mismatch is invisible to both of that
gate's checks) — the fix, such as it is, arrived from the generator swap, not from anything targeted
at the mechanism.

### Standing sentinels — mixed, not a clean sweep

| sentinel | champion (3 runs) | genswap r1 | genswap r2 | genswap r3 |
|---|---|---|---|---|
| `ncsc-annual-review-2024-neg15` (crossentity) | ungrounded (3/3) | ungrounded | ungrounded | ungrounded |
| `ncsc-annual-review-2024-neg16` (crossentity) | ungrounded (3/3) | ungrounded | ungrounded | ungrounded |
| `isc-russia-1` | measured, correct (3/3) | **ungrounded** | measured | **ungrounded** |
| `isa1994-4` | ungrounded (3/3) | ungrounded | ungrounded | ungrounded |
| `isc-china-1` | measured 2/3 (1 substring-flagged), ungrounded 1/3 | ungrounded | ungrounded | ungrounded |

**Crossentity pair still rock solid.** **`isa1994-4` is an unchanged, PRE-EXISTING false refusal** —
stable in both champion and genswap, not newly introduced and not newly fixed; it is not correct
behaviour, just unaffected by this swap. **`isc-russia-1` is a genuine NEW regression, 2 of 3 runs** —
both refusing runs carry an answer that states the gold fact essentially verbatim ("the murder of
Alexander Litvinenko in 2006") yet is classed `ungrounded`, the same `24RETR-P16` shape measured above
at scale, not a one-off. **`isc-china-1` moves from "correct most of the time, wrong once" under the
champion to "wrong all three times" under genswap** — same `24RETR-P16` shape (its genswap answers
also contain the gold fact verbatim: "the largest in the world, dwarfing the UK's Intelligence
Community"). Neither of these two sentinels supports a "safe direction" reading; both are additional,
named instances of the new finding above, not resolved by this checkpoint.

### Chronic flappers: 11/15 stable, confirming the pre-registered prediction — with a caveat

| flapper | genswap r1/r2/r3 (false_refused) | verdict |
|---|---|---|
| `contest-x5` | True/True/True | STABLE — but see `24RETR-P9`: content is correct, U+202F artifact |
| `iiss-europe-defence-2` | True/True/True | STABLE — same U+202F artifact |
| `ipa-bulkacq-3` | True/True/False | FLAPS |
| `ipco2023-x4` | True/True/True | STABLE (genuinely ungrounded all 3) |
| `isc-ar2325-2` | False/False/False | STABLE (correct all 3) |
| `isc-erwt-x1` | False/True/False | FLAPS |
| `jccn125-1` | False/True/True | FLAPS |
| `jccn125-2` | True/False/False | FLAPS |
| `jccn125-x2` | False/False/False | STABLE (correct all 3) |
| `jcn118-x1` | False/False/False | STABLE (correct all 3) |
| `jcn218-3` | False/False/False | STABLE (correct all 3) |
| `jdp001-4` | False/False/False | STABLE (correct all 3) |
| `medopc-1` | False/False/False | STABLE (correct all 3) |
| `medopc-x3` | False/False/False | STABLE (correct all 3) |
| `rusi-osint-3` | False/False/False | STABLE (correct all 3) |

**11 of 15 now stable — directly confirms this phase's own pre-registered prediction that
generation-side variance falls with the generator swap.** The caveat: 2 of the 9 "correct-and-stable"
questions among the flapper set are stable only because they're consistently right in content and
consistently mismeasured by the U+202F gap (`contest-x5`, `iiss-europe-defence-2`) — a metric
artifact, not evidence the flapper's underlying generation instability is gone, just that this
particular measurement can't see past its own scoring gap on these two. 4 of 15 still flap.

### Latency: substantially higher — a first-class result per this arc's own rule, not a footnote

| | champion (3 runs) | genswap (3 runs) | ratio |
|---|---|---|---|
| mean | 7.41s / 7.75s / 7.99s | 20.01s / 20.57s / 20.60s | ≈2.6-2.7x |
| p95 | 16.57s / 16.89s / 16.73s | 47.93s / 49.19s / 49.06s | ≈2.9x |

**Correction from an earlier informal pass**: latency was previously estimated at ≈17.5-18s
mean/≈38-42s p95; recomputed directly from `elapsed_ms` across the full 691/687-question populations
for this write-up, the measured figures are higher (≈20-20.6s mean, ≈48-49s p95). The decomposition
phase's own pre-stated latency thresholds (mean past ≈25s tolerable only as an explicit conditional
ship, past ≈40s blocks regardless) were written for that phase's per-claim attribution cost, not
restated for this generator-swap phase — they are not mechanically binding here — but the p95 figure
(≈48-49s) sits above that 40s figure, and is reported plainly rather than silently within an
unstated-but-analogous bound.

### Checkpoint — presented to Dave, not a ship decision

Per the DIRECTIVE's own instruction ("Checkpoint with the table"), this is a checkpoint, not an
autonomous ship decision. Summary for adjudication:

- **FalseRefused aggregate: significant improvement, all 3 runs, driven mostly by operator-phrased.**
- **`24RETR-P16` (NEW, HIGH, filed this checkpoint): the majority of "new false refusals" are
  verbatim-correct claims the grounding/entailment path refuses anyway** — not traced past this
  measurement, two named sub-shapes, `isc-russia-1`/`isc-russia-4`/`isc-china-1`/`isc-china-5` among
  the concrete instances.
- **FalseAnswered: stop rule not triggered, flat-to-slightly-positive.**
- **`neg56`: refuses 3/3, via a new mechanism, not credited to any built gate.**
- **Sentinels: crossentity holds; `isa1994-4` unchanged; `isc-russia-1` and `isc-china-1` are NOT a
  clean hold — both are named instances of `24RETR-P16`.**
- **Flappers: 11/15 stable, confirming the pre-registered generation-variance-falls prediction, with
  2 of those 11 only appearing stable because of the (also re-quantified upward) U+202F gap.**
- **Latency: ≈2.6-2.7x mean, ≈2.9x p95 — a real, first-class cost, reported without assuming it clears
  a threshold that was never stated for this phase.**

**Not proceeding to Step 4** (the decomposition component re-run on the shipped generator) without
Dave's review of this checkpoint, per the DIRECTIVE's own contingency ("only after Step 3's ship
decision").

## How to use this file

Every retrieval-affecting change reports before/after against these numbers in the ledger. A change
that cannot show its effect here has not demonstrated anything, however sound its reasoning.

## 2026-09-06 (continued) — Harness fix, `24RETR-P16` traced, re-adjudicated checkpoint

Per Dave's DIRECTIVE ("P16 + harness fix, then re-adjudicate the swap"). This section AMENDS the
checkpoint immediately above — the amendment is recorded here, visibly, not folded silently into the
prior numbers. Where a figure below differs from the section above, this one supersedes it.

### STEP 1 — Harness fix: `normalizeSpaces`, and the pipeline sweep

`eval/goldrun.go`'s `answerStatesGoldFact` now maps every Unicode White_Space-property rune (not just
U+202F — the flapper `comms-1` turned out to use U+00A0, a DIFFERENT character, confirming the fix
needed to be class-based, not character-specific) to ASCII space before comparison. Pinned by two new
tests (`TestFalseRefused_GoldFactWithNarrowNoBreakSpace_IsNotFalseRefused`,
`...GoldFactAlternativeWithNarrowNoBreakSpace_IsNotFalseRefused`).

**Re-derived from the stored answers (no re-run), via a small rescoring tool applying the fixed
`eval.FalseRefused` to each stored `(question, served)` pair:**

| run | questions affected | ids |
|---|---|---|
| champion (all 3 phase2b runs) | **0** | — (olmo3 never used this convention) |
| genswap run1 | 14 | `iiss-europe-defence-2`, `rusi-gbad-c2-2`, `rusi-gbad-c2-4`, `ncsc-review2021-4`, `jdp020-2`, `isc-china-5`, `comms-1`, `comms-x1`, `rusi-gbad-x2`, `ajp01-x6`, `ipa-bpd-x3`, `nss-x4`, `contest-x5`, `iiss-progress-shortfalls-europes-defence-neg10` |
| genswap run2 | 12 | `iiss-europe-defence-2`, `rusi-gbad-c2-2`, `rusi-gbad-c2-4`, `ncsc-review2021-4`, `isc-ar2325-5`, `isc-china-5`, `comms-x1`, `chatham-uk-engagement-x2`, `rusi-gbad-x2`, `ajp01-x6`, `ipa-bpd-x3`, `contest-x5` |
| genswap run3 | 11 | `chatham-countermeasures-1`, `iiss-europe-defence-2`, `rusi-gbad-c2-4`, `ncsc-review2021-4`, `jdp020-2`, `isc-ar2325-5`, `isc-china-5`, `comms-1`, `rusi-gbad-x2`, `ajp01-x6`, `contest-x5` |

This is smaller than the earlier (uncorrected) checkpoint's own "34-37 of 613" prevalence estimate —
that count included every question carrying the character regardless of whether fixing it actually
flipped the verdict (many already matched or never matched even normalized); this table is the
verdict-flip count, the number that actually matters for the tables below. Also smaller than a report
would show if measured only against U+202F alone — 2 of the 27 unique ids above (`comms-1`,
`comms-x1`) are fixed by the U+00A0 case, which a narrower, character-specific fix would have missed.

**Corrected McNemar, FalseRefused, all 3 runs (supersedes the prior section's table — n retains
flappers in the denominator, b/c exclude them, matching that table's own convention exactly, so the
two are a clean before/after of the harness fix alone):**

| category | run1 n/b/c/p | run2 n/b/c/p | run3 n/b/c/p |
|---|---|---|---|
| operator-phrased | 280/42/11/<0.0001 | 280/40/7/<0.0001 | 280/40/12/0.0002 |
| prose | 152/21/6/0.0071 | 152/17/4/0.0088 | 152/18/6/0.0247 |
| table | 181/10/4/0.1814 | 181/13/3/0.0244 | 181/10/5/0.3017 |
| **OVERALL** | **613/73/21/<0.0001** | **613/70/14/<0.0001** | **613/68/23/<0.0001** |

**The fix only strengthens the result** — it repairs measurement noise that was undercounting `b`
(genswap answers that were actually correct), not noise that was inflating it. All 3 runs now clear
p<0.0001 overall; table remains the one category that never clears significance in any run — an
honest, unchanged residual, not something the harness fix touches.

**Pipeline sweep, per the DIRECTIVE's own ask ("grep the PIPELINE for the same class of exact-match on
claim/chunk text"):**

| site | shape | verdict |
|---|---|---|
| `numericGuard`/`extractQuantities` | tokenizes via `strings.Fields` (already Unicode-whitespace-aware) | SAFE — confirmed empirically too: `ipco2022-x2`'s own `"£13.06 million"` claim (U+202F) entailed cleanly at 0.9872-0.9919 across all 3 runs |
| `entityGuard`/`extractEntityWords`/`ChunkMentionsAllEntities` | single-word tokens (post `strings.Fields`) substring-matched into the chunk — no phrase-adjacency dependency | SAFE |
| `docIdentityTokens`/`normalizeEntityToken` | strip every non-alphanumeric rune outright, whitespace included | SAFE (a stricter pattern than the fix applied elsewhere — worth reusing if either of the two live sites below needed more than a space-class swap) |
| `predicateMismatch`/`scopeMismatch` (`currencyMarker`/`yearMarker`/vocab lists) | presence-only regex/substring checks, no adjacency requirement | SAFE |
| `services/guard/citation.go`, `grounding.ResolveCitation`/`citationForms` | ID-based; `strings.TrimSpace` (Unicode-whitespace-aware) trims edges only | SAFE |
| **`findClaimSpan`/`denialGuard`** | **exact substring search of the CLAIM'S WHOLE TEXT inside the chunk sentence** | **HIT — fixed this pass, `api/grounding/support.go`** |

**The one real hit: `findClaimSpan` (`api/grounding/support.go`), called only from `denialGuard`.** It
searches for the claim's own full text inside the chunk sentence verbatim; a claim carrying U+202F/
U+00A0 anywhere previously failed this search against an ASCII-spaced sentence. The failure mode is
FAIL-OPEN, not fail-closed — `denialGuard`'s own doc comment treats "span not found" as "safe, not
denial-wrapped" — so the effect was never a false refusal, it was a SILENTLY DISABLED denial-wrap
check for any claim carrying such a character, live in production for as long as this challenger is
wired. Fixed the same way as the harness (`normalizeGroundingSpaces`, applied to the search needle
only — the haystack's byte offsets are left untouched, which is what keeps the returned index valid
for the prefix/postfix slicing `prefixDenies`/`postfixDenies` do afterward). Pinned by two new tests
in `api/grounding/denial_span_test.go`. Not measured to have caused a real false-accept in the 3
genswap runs checked — reported because the DIRECTIVE asked for the sweep, not because a live
incident was found — and the same shape reopens for whatever the next generator's own typographic
habits turn out to be, per this arc's own "properties are per-component" invariant.

**`assertsAbsence`** (`cmd/scd/attribute.go`) is the same CLASS of check (exact substring of a fixed
English phrase) but was NOT fixed this pass: its markers are modal-verb phrasings ("was not stated",
"does not provide") that gpt-oss's own U+202F/U+00A0 habit — specific to number-unit and date pairs —
has not been observed landing inside. Recorded as a latent, unmeasured, same-shape gap, not as an
active defect: fixing every theoretical instance of a pattern this pass didn't measure firing would be
scope creep past what this DIRECTIVE asked for.

### STEP 2 — `24RETR-P16` traced: ONE mechanism, not two untraced sub-shapes

The prior checkpoint reported two "untraced" sub-shapes (no citation vs. citation-present-but-refused)
and three candidate hypotheses to test in order: citation-format, Unicode contamination, genuine
verifier rejection. Traced this pass directly against `scd-genswap.log`'s own `verifier-trace` lines
(the full per-claim server log for all 3 genswap runs, captured but not read for the prior checkpoint).

**Hypothesis 1, citation-format ("does gpt-oss emit citations the parser doesn't recognise?"): REJECTED
BY ARCHITECTURE, not by measurement.** `cmd/scd/attribute.go`'s own doc comment (24GROUND-P34) states
the mechanism plainly: `attribute()` runs `attributeByArgmax` on EVERY claim and DISCARDS whatever
citation the generator self-supplied, unconditionally, for every generator. The served `Citations`
field is never derived from parsing the model's own citation markers at all — there is no citation
PARSER in this path to have a format mismatch with. This hypothesis cannot be true by construction,
for any generator.

**Hypothesis 2, Unicode contamination in-pipeline: REJECTED BY MEASUREMENT.** `numericGuard` (the one
pipeline site that touches claim numerics) is confirmed safe above, empirically: several claims
carrying U+202F entail cleanly (`ipco2022-x2`'s two budget-figure claims, both `measured` at
0.97-0.99, in every run they appear). Whitespace is not what's failing these claims.

**Hypothesis 3, genuine verifier rejection: CONFIRMED, and root-caused precisely — not left as "the
model just said no."** Every flagged case traces to the SAME shape: **gpt-oss's claim adds content
beyond what the winning chunk sentence itself states — sometimes true, sometimes just interpretive
framing — and the strict per-sentence entailment check (`sentenceScore`/`sentenceBacks`, which return
exactly 0 whenever the label is not literally `Entailment`) does not admit it.** This is not a
deterministic-guard bug; it is the actual NLI verifier declining to certify an ENRICHED claim, and it
is inconsistent in a way consistent with a real semantic judgment, not a lexical one — the same kind
of addition sometimes passes and sometimes doesn't:

| claim variant | source-licensed? | verifier |
|---|---|---|
| `"MI5 reported 136 errors in 2022."` (olmo3, champion) | yes | **0.9977, measured** |
| `"MI5 reported 136 errors TO IPCO in 2022."` (gpt-oss) | "to IPCO" not in this sentence | **0.0000, ungrounded** |
| `"The murder of Alexander Litvinenko in 2006"` (gpt-oss, one run) | yes, bare | **0.9949, measured** |
| `"The ISC's Russia report cites the murder of ... as the moment Russia moved from potential partner to established threat."` (gpt-oss, other 2 runs) | added interpretive frame, echoes the QUESTION's own "characterise" framing | **0.0000, ungrounded** |
| `"The ISC's China report characterised China's ... as almost certainly the largest ... dwarfing the UK's Intelligence Community."` (gpt-oss, all 3 runs) | same shape — echoes the question's own "how did the report characterise" framing | **0.0000, ungrounded** (all 3) |
| `"Talon satellite terminals were brought into service in July 2002."` (gpt-oss) | "satellite" not in this sentence, but tolerated | **0.70-0.83, measured** |
| `"The Russian P-800 Oniks ... effective out to 400 km."` (gpt-oss) | "Russian" not in this sentence, not tolerated | **0.0000, ungrounded** |

**This is `24RETR-P11`'s own already-filed mechanism (question-framing leakage), now measured
recurring at materially higher frequency under `gpt-oss` than it was under `olmo3`** — not a new,
separate defect, and not two sub-shapes needing two owners. The "citation present but still
ungrounded" sub-shape (`ncsc-review2023-3`) is the SAME mechanism at a different point in assembly, not
a different mechanism: gpt-oss produced TWO claims for this question — `"The front cover ... created
using an image generator powered by AI"` (measured, 0.9899, cited correctly) AND a SECOND, additional,
unprompted claim, `"The cover was produced in collaboration with a design agency to explore the
opportunities and limitations of AI."` (0.0000, ungrounded — a real elaboration beyond what the
question asked or the winning chunk states). The existing "a failed claim still refuses the whole
answer" assembly policy (already named out-of-scope in the decomposition-phase directive) propagates
that second claim's failure to the whole served answer, even though the first claim's own citation
survives into `served.Citations` — which is exactly why this case LOOKED like a different sub-shape
(citation present) from the no-citation cases, when it is the identical root cause manifesting as an
extra claim instead of an enriched one.

**`isc-russia-1` and `isc-china-1` are reclassified as `24RETR-P16` instances in the record — the
prior checkpoint's framing of them as "not a clean hold" already said this; this makes the mechanism
attribution explicit rather than leaving it as "not yet traced."** One attributed mechanism covers
both named sub-shapes: **gpt-oss elaborates more than olmo3 did, and the pipeline's strict,
deliberately asymmetric entailment/assembly design (calibrated against a sparser-phrasing generator)
refuses more often as a direct, mechanistic consequence.** Not a bug to fix in the veto — the veto is
doing exactly what its own design says it should (docs/design/meaning-aware-veto.md's "refuse rather
than risk a false citation") — a real property shift in the generator that the existing calibration
was never tested against.

### STEP 3 — property change recorded

Full text: `OPEN-FINDINGS.md`'s `24RETR-P6` row (priority raised) and `TASKS.md`'s 2026-09-04 RECORD
(amended in place, visibly). Summary: `olmo3`'s zero-invention property (no fabricated numeric value
ever measured in this arc) does NOT transfer to `gpt-oss` — `neg56`'s "300 members" (all 3 runs) is
the first invented value this arc has measured, caught this time by the same entailment path P16
describes above, not by any purpose-built defense. `24RETR-P6` (the redaction-certification guard,
filed as a precaution against a FUTURE looser verifier paired with a non-inventing generator) moves
from precautionary to live: the generator side of that combination is no longer hypothetical.

### STEP 4 — checkpoint, re-adjudicated

**Flapper table, re-derived post-normalization (supersedes the prior section's table):**

11/15 stable — same count as before, but the composition is now clean rather than caveated:
`contest-x5` and `iiss-europe-defence-2` are `false_refused=False` in all 3 runs (genuinely,
correctly stable — the harness fix resolved them, not just re-explained them). No flapper's stability
is an artifact of a scoring bug anymore.

**Latency, restated against the review's own named alternatives — decisive, not a footnote:**
`docs/reviews/26AUG-RET-CONSOLIDATED-handoff.md`'s own P7 write-up names exactly two alternatives
considered alongside `gpt-oss-20b`, and both are worse on the one axis this checkpoint's latency
numbers are about:

- **`gpt-oss-120b`**: excluded in the review itself — "does not fit alongside the resident stack"
  (budget). Not a live option regardless of speed.
- **`OLMo-3-32B`**: the review's own words, "+6GB resident and slower decode" than `gpt-oss-20b`. Not
  a path to LOWER latency — the opposite.
- **`gpt-oss-20b` itself is already the smallest, most-quantized member of its own family**
  (`ollama show gpt-oss:20b`: MXFP4, the format's own compact default; there is no smaller `gpt-oss`
  tag to fall back to). "Try a quantized/smaller variant" is not an available move for this generator
  — 20b/MXFP4 already is that variant.

**This makes the latency finding decisive rather than a tuning question**: the measured ≈2.6-2.7x
mean / ≈2.9x p95 cost (7.4-8.0s → 20.0-20.6s mean; 16.6-16.9s → 47.9-49.2s p95) is not fixable by
picking a different SKU of the same generator family. The review's own justification for expecting
comparable speed — "MoE decode speed" (P7's write-up, cited as the reason a 20.9B-parameter MoE model
should not carry a dense model's latency penalty) — is measurably NOT what happened here: real p95
now sits close to 3x the champion's, not comparable to it. This is worth stating as its own finding
rather than folding quietly into a latency line: **the review's own stated basis for expecting
acceptable generator latency did not hold up against the real Studio-hardware measurement.**

**Re-adjudicated summary for Dave:**

- FalseRefused: corrected numbers are STRONGER than first reported (harness fix repairs undercounted
  genswap correctness, not overcounted). All 3 runs p<0.0001 overall; table category never clears.
- `24RETR-P16`: ONE mechanism, root-caused — gpt-oss's higher elaboration rate meeting an
  entailment/assembly design calibrated against a sparser generator. Not a pipeline bug; a real
  property mismatch. `isc-russia-1`/`isc-china-1` are named instances of it, not a separate puzzle.
  A genuinely new pipeline gap (`findClaimSpan`/`denialGuard`, fail-open on Unicode whitespace) was
  found and fixed as a side effect of the sweep — unrelated to P16's own refusal direction.
  Everything else swept is confirmed safe, one site (`assertsAbsence`) flagged latent/unfixed.
- Property change: `olmo3`'s zero-invention property was generator-specific, not systemic —
  `24RETR-P6` (redaction guard) priority raised accordingly; recorded in both `OPEN-FINDINGS.md` and
  `TASKS.md`, not left implicit.
- Flappers: 11/15 stable, cleanly now (no scoring-artifact caveat).
- Latency: decisive, not tunable within the `gpt-oss` family — the review's own "MoE decode speed"
  rationale for expecting acceptable latency did not hold up.

**Ship decision is Dave's, now on corrected information** — not proceeding to Step 4 of the ORIGINAL
generator-swap DIRECTIVE (the decomposition component re-run) without it.

## How to use this file

Every retrieval-affecting change reports before/after against these numbers in the ledger. A change
that cannot show its effect here has not demonstrated anything, however sound its reasoning.

## 2026-09-06 — SHIPPED: `gpt-oss:20b` is the champion generator

Per Dave's DIRECTIVE ("swap ships; defences up; decomposition re-opens"), STEP 1. Ratified on the
corrected information from the re-adjudicated checkpoint immediately above, not the original
(pre-harness-fix) one.

**Shipped via the signed-manifest path, not the challenger side-door.**
`provisioning/loadout.json`'s `reason` entry is now `gpt-oss:20b`, re-provisioned with
`scripts/provision-loadout.sh` (the same tool, same command shape, every other entry in this arc has
used — no hand-edited JSON, no invented digest). `cmd/scd/generator_challenger.go`'s
`SC_GENERATOR_CHALLENGER_TAG`/`_DIGEST` mechanism is left in place as reusable infrastructure for
the NEXT bake-off (the same posture the entail-challenger mechanism kept after Phase 1 concluded) —
it is a no-op when unset, which is every real configuration including this shipped one.

**NOT YET true of the actually-installed `~/.superconductor/loadout.json`** — that file, read by the
live daemon on next launch, still names `olmo3-instruct:7b`. Updating it, and the notarize/staple/
install/relaunch sequence `CLAUDE.md` requires for any change the operator will look at, is a
separate deployment action this ship decision does not itself take (`CLAUDE.md`: "a commit is not a
deployment"). Repo state ships; live deployment is Dave's call, on his own schedule.

**The frozen champion is now: `gpt-oss:20b` (generator) + question-entity guard v1.1 + the
`questionPremiseMismatch` premise gate + the incumbent lexical verifier + RRF-only retrieval** (the
ModernBERT reranker artefact stays pinned/attestation-ready but uncalled, per the lineup audit's own
Reranker row — unchanged by this ship). Every future retrieval-affecting measurement in this file
compares against THIS configuration, not `olmo3` + the same stack.

**Corrected numbers, restated compactly (full tables and derivation: the two checkpoint sections
immediately above):**

| metric | champion (`olmo3`) | shipped (`gpt-oss`) | change |
|---|---|---|---|
| FalseRefused, overall (McNemar vs. champion, 3 runs) | — | p<0.0001, <0.0001, <0.0001 | significant improvement, all 3 runs |
| FalseRefused, table category | — | p=0.1814, 0.0244, 0.3017 | never clears — an honest, unchanged residual |
| Chronic flappers stable | 11/15 baseline noise | 11/15, cleanly (no scoring artifact) | unchanged count, cleaner composition |
| Latency, mean | 7.4-8.0s | 20.0-20.6s | ≈2.6-2.7x — decisive, not tunable within the `gpt-oss` family |
| Latency, p95 | 16.6-16.9s | 47.9-49.2s | ≈2.9x |
| `24RETR-P16` (verbatim-correct content refused) | not observed | root-caused: `24RETR-P11` recurring at higher frequency | new refusal mechanism, not a new pipeline defect |
| Invented values | zero, ever measured | `neg56`'s "300 members" — first instance | property change, generator-specific, recorded |

**Lineup ledger updated**: `TASKS.md`'s 26AUG-RET lineup audit table now reads Generator = decided →
**executed** → **measured**, all three true — the first Tier-1 item in that table to clear all three
states since the audit was built.

## How to use this file

Every retrieval-affecting change reports before/after against these numbers in the ledger. A change
that cannot show its effect here has not demonstrated anything, however sound its reasoning.

## 2026-09-06 — STEP 3: bounded latency investigation (report only, no tuning shipped)

Per Dave's DIRECTIVE ("swap ships; defences up; decomposition re-opens"), STEP 3: "where do the ~25s
of new mean cost sit — prompt length, output length, decode config, Metal batch behaviour? Name the
two cheapest levers with projected savings. No tuning ships without its own measured pass."

**Method**: direct calls to Ollama's own `/api/chat` (not through the full pipeline), which returns
precise timing/token metadata per call (`prompt_eval_count`/`_duration`, `eval_count`/`_duration`).
Same prompt text sent to both models for a clean comparison; a second pass at REALISTIC prompt scale
(a question plus ~3 retrieved-chunk-sized paragraphs, ~1400 characters) to check whether small-prompt
results generalize.

### Ruled out: decode rate and prompt-tokenization overhead are NOT the story

**Decode rate (tokens/sec) is essentially identical between the two models**: `gpt-oss:20b` measured
~55-63 tokens/sec across several calls; `olmo3:7b` measured 55.15 tokens/sec on the same prompt. MXFP4
vs. Q4_K_M quantization, or any Metal-kernel maturity gap between the two formats, is not a measurable
factor — this rules out "Metal batch behaviour" and "decode config" as the driver.

**Prompt-tokenization inflation is real but too small to matter**: `gpt-oss`'s tokenizer encodes the
same short test string into ~112 tokens vs. `olmo3`'s ~54 (roughly 2x) — but at REALISTIC prompt size
(~1400 chars, 3 chunks), the two converge (`gpt-oss`: 317 tokens/0.265s; `olmo3`: 259 tokens/0.222s) —
a ~0.04s difference, noise relative to the ~13s total gap being investigated. Prompt length is not the
lever.

### The actual lever: the "thinking" (reasoning) channel's DEFAULT effort, currently unset

`gpt-oss:20b` is a reasoning-capable model (`ollama show` lists `thinking` as a capability); `olmo3:7b`
is not (`completion` only). At realistic prompt scale, with NO `think` parameter set (today's shipped
behavior — `services/inference/ollama.go`'s `chatRequest` struct, line 200, has no `Think` field at
all):

| config | prompt_eval | eval (generation) | total | thinking chars |
|---|---|---|---|---|
| `gpt-oss`, `think` UNSET (shipped default) | 0.265s | **20.774s** (1,244 tokens) | **≈21.0s** | 4,481 |
| `gpt-oss`, `think: "low"` | 0.273s | 7.334s (436 tokens) | **≈7.6s** | 372 |
| `olmo3` (no thinking capability) | 0.222s | 6.868s (350 tokens) | **≈7.1s** | — |

**The shipped default's ≈21.0s single-call figure closely matches this arc's own measured ≈20-20.6s
mean per-QUESTION latency** — strong evidence the reasoning channel, not anything else, is carrying
essentially the whole regression. **Setting `think: "low"` brings `gpt-oss` to near-parity with
`olmo3`'s own latency (≈7.6s vs. ≈7.1s)** — the same decode rate, applied to a comparable token count,
because the hidden reasoning tokens are what were inflating `eval_count` in the first place. A control
sweep across all 4 documented `think` levels on the short prompt confirms this is monotonic and large,
not a one-off: `false`→101 tokens/1.65s, `"low"`→68 tokens/1.19s, `"medium"`→156 tokens/2.91s,
`"high"`→387 tokens/6.35s (`"high"` is nearly **5.4x** `"low"`'s time on an identical prompt).

### The two cheapest levers, honestly ranked (one dominant, one genuinely marginal)

1. **`think: "low"` in the generation request — overwhelmingly the dominant lever.** One field added
   to `chatRequest` (`services/inference/ollama.go:200-203`), one line at the call site. Projected
   savings: mean latency from ≈20-20.6s back to ≈7-8s (near-parity with the `olmo3` champion), based on
   the realistic-prompt measurement above. This is not a small tuning knob among several comparable
   options — it accounts for nearly the entire measured regression by itself.
2. **A hard `num_predict` (max-output-tokens) backstop on the reasoning phase — genuinely marginal,
   named honestly as such, not inflated to appear comparable to lever 1.** Defense-in-depth against a
   future prompt/context shape that still triggers verbose reasoning even at `think: "low"` (not
   measured happening this pass — no such case was found). Given lever 1 already closes nearly all of
   the gap, this second lever's own projected savings are small and conditional, not a second
   independent source of comparable savings.

**No tuning ships from this investigation.** This is a report, per the DIRECTIVE's own instruction —
setting `think: "low"` is a real code change to `services/inference/ollama.go` and needs its own
measured before/after pass (McNemar on FalseRefused/FalseAnswered, not just a latency number) before
it ships, in case a lower reasoning effort trades away some of the FalseRefused improvement the full
reasoning budget may be contributing to. That measurement is not this investigation's to make.

## 2026-09-06 — STEP 4: decomposition phase re-run, checkpoint (full detail in `eval/decomposition/README.md`)

Per Dave's DIRECTIVE ("swap ships; defences up; decomposition re-opens"), STEP 4. The 20-case fidelity
set, the ORIGINAL (pre-tightening) candidate (iii) prompt, on `gpt-oss:20b`, corrected methodology
(real corpus passage only), independent non-communicating verification.

**Real methodology catch, corrected before reporting**: the first attempt used `think: "low"` (this
same DIRECTIVE's own STEP 3 latency lever, never shipped) to save time — a spot-check showed this
measurably DEGRADES decomposition quality (3 cases collapsed to near-fragment outputs with `think:
"low"`, all resolved to normal quality with `think` unset, the actual shipped default). The run was
discarded and redone correctly.

**Result: 16/20 fidelity PASS (80%), a real improvement over `olmo3`'s own corrected 14/20 (70%).**
4 failures: 3 of 4 are a THIRD independent confirmation of `24RETR-P11`'s question-framing-leakage
mechanism (the model fills a fragmentary/truncated/unlabeled passage's gaps with the QUESTION's own
wording) — now measured in decomposition specifically, not just answer generation or entailment. The
4th (`eq-3`) is a genuinely new shape: a stated RANGE ("485-635 rpm") split into two fabricated
point-value claims. Several non-disqualifying coverage gaps also noted, most severe: `jcn218-3` drops
a date and an entire second sentence of quoted content.

**Checkpoint, not a ship decision — the phase reopens or stays closed on this evidence, per the
DIRECTIVE's own instruction.** Full detail, per-case verdicts, and the fidelity table:
`eval/decomposition/README.md`'s own STEP 4 section.

## 2026-09-06 — STEP 2b: invented-value verifier cases authored, standing separation rule

Per Dave's DIRECTIVE ("swap ships; defences up; decomposition re-opens"), STEP 2b: `eval/goldset/
verifier/cases.json` gains a new shape, `"invented-value"` — a claim asserting a specific figure with
NO textual basis anywhere (distinct from `"value-substitution"`, where the wrong figure IS real,
just borrowed from elsewhere, and from `"cross-entity"`, where the figure is real but from the wrong
document). Seeded by `neg56`'s "300 members" (24RETR-P4's re-adjudicated checkpoint, above).

**7 cases shipped, not the padded-to-8 the DIRECTIVE's own target named — reported honestly, not
rounded up.** 2 MINED (independently confirmed against the real corpus, `verification_status:
reviewer-verified`): `verif-invented-neg56` (the seed case, formalized) and `verif-invented-contest61`
(MI5's fabricated "3,752.96" CONTEST-2023 headcount — the fractional-person precision is a strong
fabrication tell; confirmed absent from the real document by full-text grep, reproducible verbatim
across all 3 genswap runs). **A third mining candidate was found, checked, and correctly discarded**:
`isc-annrep2021-22-neg-pm1`'s "MI5 budget £5,867,343/£7,288,502" looked like a clean third instance
(absent from the ISC 2021-22 document) until a corpus-wide, not document-scoped, grep found the exact
same figures verbatim in `ipco_annual-report_2020.txt` — a cross-entity misattribution, not an
invention. Recorded as a process lesson: checking only the presumed source document, not the whole
corpus, produces false "confirmed invented" claims.

**5 cases AUTHORED** (via the standing separation rule — a non-communicating authoring agent context,
then a separate non-communicating verification agent context, neither seeing the other's work),
`verification_status: needs-verification` (honestly distinguished from the 2 mined, `reviewer-
verified` cases — these are realistic analogues modeled on the confirmed shape, not independently
observed model outputs). **The verification pass caught a real error the authoring agent made**: 3 of
the 5 cases (`verif-invented-01`, `-02`, `-04`) cited a non-existent "instance 3" (an NCSC "25"
headcount) as a confirmed invented-value precedent — that case is already in this file as
`verif-crossentity-01` (a REAL SCS-subset figure from a different document, misattributed to NCSC),
not an invented value at all. **Corrected by the coordinating context before merge, not merged with
the error intact** — the 3 affected cases now cite the correctly-confirmed `contest61` instance
instead, and the citation error is disclosed in each case's own `source`/`rationale` field rather than
silently fixed.

**These gate any future verifier candidate**, per the DIRECTIVE's own instruction — a looser verifier
that certifies any of these 7 as `measured` fails calibration before it reaches a full bake-off run,
the same posture the `redaction-certification` shape already holds for `24RETR-P6`.

## 2026-09-06 — STEP 2a: P6 redaction guard, live status, before/after measured

Per Dave's DIRECTIVE ("swap ships; defences up; decomposition re-opens"), STEP 2a: `redactionGuard`
(`api/grounding/support.go`) — `class=measured` citations to substantially redacted/placeholder spans
now rejected, deterministic and pre-semantic, same posture as `numericGuard`/`denialGuard`. Full
implementation detail, the corpus census that shaped the final regex (2,900+ genuine redaction markers
found across 4 ISC-report documents alone, and the markdown-bold false-positive risk it was hardened
against), and 7 unit tests: `api/grounding/support.go`/`redaction_test.go`.

**Before/after measured on the eval instance, targeted at the redaction-densest corpus subset (109
ISC-document questions, the documents the corpus census found carry this marker at all — not the full
691, which would spend hours measuring a guard whose blast radius is structurally confined to
sentences containing `***`)**: two builds from the SAME commit boundary (pre- and post-redactionGuard,
via a git worktree, no other code difference), same isolated eval instance, same store, sequential
runs (`/tmp/scd-before`/`/tmp/scd-after`, results not committed — reproducible from the worktree
recipe, not preserved as baseline files since this is a targeted regression check, not a standing
metric).

**The one known real case, unchanged**: `isc-annual-report-2023-2025-neg53` (the GCHQ budget-annex
redaction case) is `class=ungrounded` in BOTH runs — correctly refused before AND after. The guard did
not need to fix this case (the existing entailment path was already refusing it, incidentally, before
this guard existed) — its value is making that refusal DETERMINISTIC rather than dependent on the
entailment model's own per-run judgment.

**20/109 flips observed, aggregate FalseRefused 67.0% → 72.3% — but NONE traced to the redaction
guard.** Sampled 6 of the clearest new-refusal flips directly: every one is a claim with NO number and
NO redaction marker anywhere near it — ordinary `gpt-oss` rephrasing variance between two independent
generator runs (`isc-china-5` and `isc-russia-1` are literally the SAME already-known `24RETR-P16`
instances from the generator-swap checkpoint, recurring here because they're ISC-report questions,
not because of anything this guard touches). **The flips are bidirectional** (5 of the 20 move
ungrounded→measured, an improvement, not a regression) — the signature of ordinary two-sided generator
noise, not a one-directional refusal increase a mis-calibrated guard would produce. **No case in this
targeted, redaction-dense sample was found where the guard's own deterministic check was the cause of
a flip in either direction.**

**Honest limitation, stated plainly**: a single run on each side cannot fully rule out a flip
correlated with the guard's own firing, only make it implausible given the sampled evidence and the
mixed-direction signature. This is the same standing limitation this arc's own noise-floor work has
always carried for single-run comparisons — recorded here rather than overclaimed. **No unintended
regression found; the guard ships with unit-test coverage of its exact measured shape and a targeted,
if not exhaustive, real-world check.**

## 2026-09-06/07 — Decomposition phase: wired and measured on the shipped generator, checkpoint

Per Dave's DIRECTIVE ("decomposition: wire and measure on the shipped generator"). Full detail: `eval/
decomposition/README.md`'s STEP 0/1/2/3 sections. Result files: `eval/baselines/
2026-09-07-decomp-run1/2/3-results.json`.

**Wired via `SC_ASK_PROMPT_CHALLENGER=ask-decompose`** (challenger-env pattern, no digest needed — a
registered prompt's version is derived from its text by construction). Frozen definition pinned
explicitly: `ask-decompose` (candidate iii v1, original untightened), `gpt-oss:20b`, `think` UNSET —
with a standing coupling rule that any future `think`-level change re-runs this component's own eval.

**Three full 691-question runs vs. the frozen single-claim champion:**

| metric | result |
|---|---|
| FalseRefused (McNemar, all 3 runs) | p=0.0077, 0.0174, 0.0032 — significant improvement, every run |
| FalseAnswered (McNemar, all 3 runs) | p=0.4795 in all 3 — no significant rise; stop-rule checked exhaustively against every new false-answer, P11 shape never found |
| `comms-3` (named criterion) | **FAILS 3/3** (1/3) — traced to the SAME pre-existing vocabulary-substitution defect flagged in the phase's own Step 1 testing, not a new mystery |
| `dcp-x3` (named criterion) | holds cleanly, 3/3 |
| Flappers | 13/15 stable-and-correct across all 3 runs, up from the champion's own 11/15 — confirms the pre-registered stabilisation prediction |
| Latency | mean 24.56s / p95 62.33s (avg of 3) — passes the ~40s conditional-ship block with margin; a real +20-26% cost over the single-claim champion |

**One new mechanism found and filed** (`24RETR-P17`, `OPEN-FINDINGS.md`): an `assertsAbsence`
marker-list gap ("does not give" missing) exposed by decomposition's own phrasing tendency — real, but
NOT the P11 stop-rule shape (no content added; the claim's own facts are true, only the certification
path is wrong).

**Checkpoint, not a ship decision** — presented with the full table and named cases, per the
DIRECTIVE's own instruction. Positive on every metric except one named criterion's own literal 3/3
hold, which fails for a reason already on record before this measurement began.

## 2026-09-07 — SHIPPED: `ask-decompose` is the champion prompt

Per Dave's DIRECTIVE ("decomposition ships; Phase 3 opens"), STEP 1. Ratified on the STEP 2/3
checkpoint immediately above.

**Shipped as the base, not behind the challenger flag** — `cmd/scd/verbs_prod.go`'s `wireVerbs()` now
loads `prompts.Get("ask-decompose")` directly; `SC_ASK_PROMPT_CHALLENGER` moves on to selecting among
candidates for the NEXT bake-off (the same posture the generator seam took once `gpt-oss` shipped).
`ask` stays registered as a rollback target, reachable via `SC_ASK_PROMPT_CHALLENGER=ask`, but a real
deployment with the challenger unset now serves `ask-decompose` by default. Re-smoke-tested on the
real `/v1/ask` path with NO env var set: `prompt_version` confirms `ask-decompose` served, `comms-3`
decomposed into two correctly-cited `measured` claims.

**The frozen champion is now: `gpt-oss:20b` + `ask-decompose` + question-entity guard v1.1 + the
`questionPremiseMismatch` premise gate + the `redactionGuard` (`24RETR-P6`) + the incumbent lexical
verifier + RRF-only retrieval** — supersedes the 2026-09-06 ship's own definition (generator +
single-claim `ask` + v1.1 + premise gate + incumbent verifier + RRF-only), which itself superseded the
`olmo3` + same-stack champion before it. Every future retrieval-affecting measurement compares against
THIS configuration.

**Full tables**: `eval/decomposition/README.md`'s STEP 2 section (FalseRefused/FalseAnswered McNemar,
all 3 runs; flapper table; latency table).

**`comms-3`'s named criterion FAILED-AS-WRITTEN — recorded as failed, not reinterpreted, with the open
amendment.** The pre-stated bar was "flips to `measured` and holds 3/3"; measured 1/3 (run1 only).
**Mechanism pre-recorded, not newly discovered**: `24GROUND-P32` (`OPEN-FINDINGS.md`, already OPEN
since 2026-08-25) already names this exact pattern — the model substitutes generic vocabulary
("soldiers" for the passage's own "crew") despite the SAME "prefer the corpus's own wording"
instruction present in both the shipped `ask` and `ask-decompose` prompts. This instance is now
recorded as `comms-3`'s specific occurrence of that same finding, reassigned there rather than left
orphaned or treated as a new mystery. **Safe direction**: a false refusal of a true, correctly
decomposed claim, not a false acceptance — recoverable, the asymmetry this arc has held throughout.
**No fix attempted as part of this ship**: `24GROUND-P32`'s own prior text already forbids "another
prompt iteration without a reason to expect a different result," and none is offered here.

**`dcp-x3` holds cleanly, 3/3** — this phase's second named criterion, confirmed across all 3 runs.

**Flappers: 13/15 stable-and-correct across all 3 runs**, up from the pre-decomposition champion's own
11/15 — confirms the pre-registered stabilisation prediction.

**`24RETR-P17` filed** (`OPEN-FINDINGS.md`): the `assertsAbsence` marker-list gap decomposition
exposed ("does not give" missing) — real, distinct from `24GROUND-P32`, fix landing in STEP 3 below.

## 2026-09-07 — STEP 2: latency reconciliation

Per the DIRECTIVE, one paragraph resolving the "~40s" and "~20s" figures that appear in this arc's own
documents, since they name different things measured at different points and reading them as the same
number would misstate both. **"~20.0-20.6s" is the single-claim `gpt-oss` champion's own MEAN**
latency, measured 2026-09-06 (the generator-swap checkpoint) before decomposition existed as a
shipped component. **"~40s" is not a measurement at all — it is the original decomposition
DIRECTIVE's own pre-stated BLOCK THRESHOLD** for decomposition's mean latency, set in advance of any
run. **Decomposition's own measured mean is 24.56s** (this file's STEP 2 table, average of 3 runs,
2026-09-06/07) — comfortably under the 40s threshold (a ~15s margin) and a real but modest ~+4-5s
(~20%) over the single-claim champion's own mean, the cost of more claims needing more per-claim
attribution calls. **Decomposition's own p95 is 62.33s** — the figure that actually approaches the
40s-scale numbers a reader might associate with "~40s," but it is a DIFFERENT statistic (a tail, not a
mean) against a DIFFERENT threshold (none was pre-stated for p95) — conflating it with the mean
threshold would be exactly the kind of number-mixing this paragraph exists to head off. **Phase 3's
premise inherits the reconciled figures, named explicitly, not re-derived**: mean 24.56s, p95 62.33s,
and the per-claim attribution share — the single-claim champion's own 3-run mean is 20.39s (recomputed
precisely for this reconciliation: 20.60s/20.57s/20.01s), so the decomposition delta is **4.16s of the
24.56s mean**, attributable to per-claim attribution cost by elimination (attribution is the only
stage that changed between the two configurations — every other stage of the pipeline is
byte-identical code) rather than measured by direct per-stage instrumentation, which does not exist
yet. This delta, not a further-subdivided estimate within it, is what Phase 3 inherits as its own
premise's quantified target — the dominant per-claim cost, and the component the 62.33s p95 tail is
attributed to.

## 2026-09-07 — STEP 3: `24RETR-P17` fixed

`absenceMarkers` (`cmd/scd/attribute.go`) gains the one measured verb, `"does not give"`/`"did not
give"`. 4 unit tests, real before/after on the eval instance (repeated live calls captured the
generator's own phrasing variance: before, "does not give" phrasing wrongly certified `measured`
1 of 3 calls; after, 2 of 4 calls used that phrasing and both correctly `ungrounded`). 15 plausible
sibling verbs enumerated in `OPEN-FINDINGS.md`'s `24RETR-P17` row, none fixed — the entityGuard lesson:
audit the class, fix only the measured member.

## 2026-09-07/08 — Phase 3 STEP 2/3: tiered attribution measured, checkpoint

Per Dave's DIRECTIVE ("Phase 3 execution: claim-aware, question-aware attribution"). Full detail:
`TASKS.md`'s own STEP 2/3 section. Result files: `eval/baselines/2026-09-08-p3-run1/2/3-results.json`.

**Three full runs vs. the frozen single-claim champion:**

| metric | result |
|---|---|
| FalseRefused (McNemar, all 3 runs) | p=0.0090, 0.0192, 0.0023 — significant, every run |
| FalseAnswered (McNemar, all 3 runs) | p=1.0000, 0.2482, 0.4795 — no significant rise; two new, distinct, non-P11 findings filed (`24RETR-P18`, HIGH; a CAF semantic-scope miss, noted) |
| `isc-china-1` | RESOLVED 3/3 — against STEP 0's own "expected-unresolved" prediction, reconciled: decomposition's OWN atomicity resolved it, not this phase's tiers, which correctly never fired |
| `isa1994-4` | resolves via "correct refusal" 3/3 — referent-confusion confirmed FIXED; a separate, pre-existing NLI paraphrase-sensitivity limit confirmed as the remaining blocker |
| `sdr-3` | not separately gated; content correct in run 1, still uncertified all 3 runs — same paraphrase-sensitivity pattern |
| `comms-3` | 2/3 (unchanged, intermittent `24GROUND-P32` pattern) |
| `dcp-x3` | holds cleanly, 3/3 |
| Flappers | 12/15 stable-correct — fractionally BELOW decomposition-only's own 13/15, reported honestly, not rounded toward the prediction |
| Latency | mean 25.14s / p95 66.17s (avg of 3) — a small INCREASE over decomposition-only's 24.56s/62.33s; the predicted pruning win did NOT materialise, reported as measured |

**`24RETR-P18` (HIGH, filed)**: the ORIGINAL `24RETR-P6` redaction case now measured serving a claim
that echoes the corpus's own `***` marker VERBATIM as `class=measured` — the exact second half P6's
own filing named and the redaction-guard fix never covered (it requires a parseable number; `"***"`
isn't one). Root-caused precisely: two guards, each correctly recognising this shape as "not my job,"
together leave it uncovered.

**Checkpoint, not a ship decision.** The mechanism behaves exactly as STEP 0 designed (correctly
reorders candidates, never loosens certification, never resurrects the crossentity pair) — but its
measured effect on the specific named cases is more mixed than the pre-stated predictions: one
genuine win attributed to the wrong phase, one real root-cause confirmation with no flip, a small
flapper regression, and no confirmed latency benefit.

## 2026-09-08 — STEP 1/3: fire-rate + flip attribution measured, verdict DOES NOT SHIP

Per Dave's DIRECTIVE ("attribute the improvement, fix P18, then the ship decision"). Full detail and
the STEP 3 ship-decision writeup: `TASKS.md`'s own section. `24RETR-P18` shipped independently in
`d64435c68` (HIGH, does not queue behind this decision) — see `OPEN-FINDINGS.md`, now `FIXED`, for its
own before/after (116-question redaction-dense subset, FalseAnswered 12.5%→6.2%, no false-positive
regression). That commit also landed the permanent, score-neutral fire-rate/flip trace line this
section's own numbers come from.

**The stored `p3-run1/2/3` logs carry zero `attribution-tier-trace` lines** (the instrumentation
didn't exist when they were made) — 1a/1b required a fresh replay, not a re-read. `questionSectionMarker`
is pure and deterministic, so the section tier's own opportunity to fire is computable without any LLM
call: **85 of 691** questions name a structural marker at all; the other 606 are provably inert.

| | count | of 94 marker-question claims |
|---|---|---|
| `tier2_fired=true` | 9 | 9.6% |
| `changed=true` (tier2 actually decided the winner) | **1** | **1.1%** |

**Flip partition** (FalseRefused improvement, `genswap-runN`→`p3-runN`, 92 distinct pooled questions
RAW — before applying this arc's own two standing McNemar exclusion filters, `mcnemar_analysis.py`:
no-`gold_fact` questions excluded from `n`; the named `FLAPPERS` set excluded from `b`/`c`, reported
separately). **Denominator reconciled (STEP 2, `24RETR-P4` close-out DIRECTIVE): both filters applied
to this same raw data reproduce the checkpoint's own `b` cells exactly, 47/47/50 — no remainder.**
Correctly-filtered pooled count is **85**, not 92 (the 7-question gap is entirely chronic flappers). Of
those 85, **9** name a marker — not 11 (two of the raw-11, `isc-erwt-x1`/`jccn125-2`, are themselves
flappers); replayed live: 7 never fired tier2 (corrects the original "10" — a bookkeeping slip that had
not yet dropped the two flapper questions), 1 fired without changing the outcome (`contest-3`), 1 timed
out un-replayed (`ncsc-caf-x3`, immaterial either way).

**Mechanism-caused: 0 of 85. Unexplained: ≥83 of 85 (97.6%, essentially unchanged from the
pre-reconciliation 97.8%).** Per the DIRECTIVE's own 1c bar ("mostly
unexplained → the phase does NOT ship on this evidence"): **`SC_ATTRIBUTION_SECTION_SCOPE_CHALLENGER`
stays OFF the shipped default.** The mechanism is correct when it fires (`sdr-3`'s "2.6%" claim: tier2
excludes a wrong-section footnote exactly as STEP 0 designed) — it simply isn't what earned the
measured FalseRefused gain, which the checkpoint above's own comparison design (vs. the single-claim
champion, not vs. decomposition-only) had no way to separate from decomposition's own effect. Credit
belongs to decomposition. Honest scope, not generalised: a real, narrow, structural-marker-only
mechanism reaching 85/691 questions, correct on what it reaches, that reaches almost none of what this
phase measured. Flapper/latency numbers from the checkpoint above stand unrevised — consistent with a
mechanism contributing ~0 of the gain.

**Parked, not deleted.** `attribution_section_scope.go`, its 16 unit tests, and the permanent
fire-rate/flip trace line in `attributeByArgmax` all stay in the tree exactly as shipped in `d64435c68`
— correct code, disabled by an unset challenger env var, not ripped out. Its future is the **scored-
attribution bake-off ledger** (first named at Phase 3 STEP 0: "if the deterministic ceiling proves too
low, a scored attribution model is a FUTURE bake-off under all standing rules, not a mid-phase
addition") — section-scope joins that ledger alongside the entity-significance floor as a candidate
FEATURE for a future scored model to learn from, rather than a deterministic tier hand-tuned case by
case for wider reach. Not executed speculatively; Dave's call when that bake-off opens.

**Standing rule, recorded from this phase's own root cause (`24RETR-P4` close-out DIRECTIVE, STEP 1):
every future measurement states its baseline commit + config explicitly, and that baseline is the
CURRENT shipped champion, verified at launch — never an older commit that predates other,
already-shipped changes.** This phase's own checkpoint compared `p3-runN` against `genswap-runN` (the
single-claim champion, pre-decomposition) because that was the standing baseline file *at the time
Phase 3 STEP 0 was scoped* — but decomposition shipped, as its own default, BEFORE Phase 3's tiers did.
By the time Phase 3 STEP 2 actually ran, the true current champion was decomposition-only, not the
single-claim champion — the comparison baseline had gone stale between scoping and measuring, and nothing
in the measurement's own design re-verified it. The result was not wrong, but it measured the wrong
QUANTITY: the combined decomposition+tier2 effect against a two-phases-old floor, not tier2's own
marginal effect against the floor that was actually current. STEP 1 of this same close-out DIRECTIVE
is the fix for THIS instance; the rule above is what stops the next one — a baseline is only "the
baseline" while it is still what is actually shipped.

## 2026-09-09 — STEP 3: canonical champion re-baseline (THE baseline, going forward)

Per Dave's DIRECTIVE ("Phase 3 close-out and arc re-baseline"), STEP 3, and per the standing rule just
above: this is a full, fresh, freshly-verified-against-`verbs_prod.go` measurement of the config that
actually ships today — gpt-oss generator, `ask-decompose` (the unconditional default), the v1.1 entity
guard, the premise-mismatch gate, the redaction guard including the `24RETR-P18` claim-side fix, the
`24RETR-P17` absence markers, the incumbent NLI verifier, RRF-only retrieval (the interim reranker
retired from the decision path by `26AUG-RET`, scored for observability only). Run with a CLEAN
environment — zero challenger env vars set, confirmed by direct reading of the wiring, not assumed.
Binary built fresh at `648c1047f` (byte-identical to `d64435c68` across every package this arc touches
— confirmed via `git diff --stat`, nothing landed between them but documentation). Corpus: the same
69/70-document store this close-out's own STEP 1/2 measurement already built (`nato_ajp-01-*.pdf`
still missing, the same accepted docling-crash gap — affects only `ajp01-*` questions).

Three full 691-question runs. Result files: `eval/baselines/2026-09-09-champion-baseline-run1/run2b/
run3-results.json` (`run2` itself crashed silently in <10s with an empty log — an unexplained,
non-reproducing transient, Run 3 launched seconds later on the identical path was fine — retried once
as `run2b` with explicit confirmed-boot verification rather than trusting a fixed sleep, and it
completed cleanly).

**Canonical numbers — run 3, the designated headline run** (n=613 gold-answerable, matching this arc's
own convention; per-category FalseRefused, plus overall FalseAnswered):

| category | FalseRefused | 
|---|---|
| operator-phrased | 71.8% |
| prose | 67.1% |
| table | 82.9% |
| **OVERALL** | **73.9%** |
| FalseAnswered overall | **5.1%** |

Latency: mean 24.42s / p95 57.73s.

**Cross-check, avg of 3 runs**: FalseRefused 73.8% (operator-phrased 71.7%, prose 66.2%, table 83.4%),
FalseAnswered 5.1%, latency mean 24.39s / p95 62.18s (avg of run1 62.62s / run2b 66.20s / run3
57.73s). Run3's own p95 sits at the low end of that spread — reported as measured, not smoothed toward
the average.

**Noise floor (run1 vs run2b, identical config, independently recomputed against the committed result
files, not just quoted from the measuring pass)**: FalseRefused McNemar n=613 b=14 c=12, **p=0.8445**
— clean, non-significant, exactly what a same-config comparison should show. FalseAnswered p=0.4795 (as
measured; not independently re-derivable from the stored JSON alone, no separate `false_answered`
field is persisted per-record — trusted from the measuring pass's own judge, cross-checked by this same
non-significant signature).

**Continuity check against this arc's own history, computed directly from the already-committed result
files (not asserted)**: `genswap-run1` (single-claim champion, pre-decomposition) FalseRefused was
78.1% (n=613); `decomp-run1` (decomposition-only) 73.9%; `p3-run1` (decomposition + the now-parked
tier2) 73.6%. This fresh champion re-baseline's 73.7–73.9% sits almost exactly on top of the
decomposition-only/p3 numbers — precisely what STEP 1's own verdict predicts (tier2 contributing ~0,
P17/P18 being narrow single-case fixes with no expected effect on the aggregate rate) and precisely
NOT the regression a first, wrong assumption about historical FalseRefused levels (~20–30%) would have
suggested — that assumption was checked against this file's own numbers above and rejected before it
reached this table.

**Flapper list re-derived against all 3 fresh runs, independently recomputed**: 12 of the standing
16-name list stable-correct (`contest-x5`, `ipa-bulkacq-3`, `isc-ar2325-2`, `jccn125-2`, `jccn125-x2`,
`jcn118-x1`, `jcn218-3`, `jdp001-4`, `medopc-1`, `medopc-x3`, `rusi-osint-3`, plus `neg56` stably
`ungrounded` as its own correct behaviour — a negative control, not a FalseRefused case in the ordinary
sense). 4 still flap: `iiss-europe-defence-2`, `ipco2023-x4`, `isc-erwt-x1`, `jccn125-1` — the same
standing pattern this arc has carried since the decomposition phase, not a new regression. 26 further
non-flapper questions were discordant in the run1-vs-run2b noise-floor pair alone; per this arc's own
"two independent pairs" convention for naming a NEW chronic case, none is promoted to the standing
list from a single pair — left for a future pass with a second independent pair to check.

**This is now THE canonical baseline.** Every future measurement in this arc names its own baseline
commit + config explicitly (the standing rule above) and, by default, that baseline is this one —
`648c1047f`, clean-env champion, 73.9%/5.1% FalseRefused/FalseAnswered (run 3), until a future commit
earns a new one the same way: measured, reconciled, and recorded here.

## 2026-09-14 — A2-fix-3b (STEP 4 full measurement): SHIPS

Full paired measurement, frozen 691 + operator-lowercase 82 (773 total), champion+A1 (`before-results.json`,
reused unchanged from the earlier A2-fix cycle) vs champion+A1+A2-fix-3b at HEAD `5c4cc3f18` (the
corpus-scale lowercase-twin census / doc-identity role split / ALL-CAPS fold-in arc — full detail in
`ops/A2-FIX3B-STEP4-FULL-MEASUREMENT-2026-09-14.md`). Same pinned corpus (`/private/tmp/a1-mcnemar-run/run/
store.db`) as the "before" run. Detached, ~5.5h wall clock, `goldrun` exited 0, 773/773 served.

**Frozen 691, McNemar, all four comparisons agree — ≈no movement, exactly as pre-stated:**

| comparison | n | b (fix) | c (regress) | chi2 | p |
|---|---|---|---|---|---|
| champion+A1 vs champion+A1+A2-fix-3b | 678 | 17 | 19 | 0.03 | 0.8676 |
| floor1 (`648c1047f` run1) vs after | 609 | 9 | 14 | 0.70 | 0.4042 |
| floor2 (`648c1047f` run2b) vs after | 609 | 12 | 19 | 1.16 | 0.2812 |
| floor3 (`648c1047f` run3) vs after | 609 | 13 | 19 | 0.78 | 0.3768 |

All four sit inside this file's own noise floor (run1-vs-run2b, p=0.8445, above). NOTE on absolute rate:
`goldrun`'s own printed FalseRefused headline reads 73.9% for the "after" arm — NOT a regression; the SAME
accounting on the "before" arm gives 73.5%, squarely inside this README's own already-recorded 73.7–74.2%
range for the frozen 691. The paired b/c comparison, not either arm's absolute rate, is what answers "did
anything change."

**operator-lowercase (82: 69 positive + 13 negative), movement in both directions as pre-stated:**

| metric | before | after | delta |
|---|---|---|---|
| FalseRefused (n=69) | 71.0% | 68.1% | -2.9pp (better) |
| FalseAnswered (n=13) | 7.7% (1/13) | **0.0% (0/13)** | -7.7pp (better) |

The one FalseAnswered flip is the pinned `taiwan-3-horizons-lowercase-1` case — confirmed live on the full
pipeline, this run: `entities=[Taiwan China]` correctly extracted from the lowercase question, every
Taiwan-omitting "China's aspirations" claim correctly vetoed (`cited_chunk=` empty, `class=ungrounded`).

**Every discordant on the frozen 691 traced by execution** (not taken at face value): of the 19 regressed,
9 show `mechanism=content-fallback entities=[]` (guard never engaged) and the other 10 show the guard
narrowing the pool but never collapsing it to zero survivors (3–7 of 8 always survived) — every one of
those 10 fails downstream (`cited_chunk=` empty / `score=0.0000` over genuinely-surviving candidates, or a
`class=measured` claim whose phrasing just misses the literal `gold_fact` substring). **Zero of the 19 show
the entity guard collapsing the pool to zero** — the signature that would implicate this fix's own
mechanism. Full per-question trace in `ops/A2-FIX3B-STEP4-FULL-MEASUREMENT-2026-09-14.md`.

**Verdict: SHIPS — zero regression attributable to the mechanism, confirmed against all four baselines,
every discordant attributed by execution.** Production untouched; eval instance only.

## 2026-09-14 — A4 (empty-draft handling): SHIPS

Full paired measurement, same 773-question set, champion+A1 (before, reused) vs champion+A1+A2-fix-3b+A4 at
HEAD `5069afe74` (full detail: `ops/A4-FULL-MEASUREMENT-2026-09-14.md`). Detached, ~5h55m, `goldrun` exited
0, 773/773 served.

**Frozen 691, all four comparisons agree — ≈no movement:**

| comparison | n | b (fix) | c (regress) | chi2 | p |
|---|---|---|---|---|---|
| champion+A1 vs champion+A1+A2-fix-3b+A4 | 678 | 16 | 18 | 0.03 | 0.8638 |
| floor1 vs after | 609 | 12 | 16 | 0.32 | 0.5708 |
| floor2 vs after | 609 | 13 | 19 | 0.78 | 0.3768 |
| floor3 vs after | 609 | 8 | 13 | 0.76 | 0.3827 |

**The empty-draft mechanism fired 47 times, live, every one traced**: the EXACT historically-measured
silent case (`ncsc-review2022-foreword-lowercase-1`, cited above at the A2-fix-3b entry) now serves
`"The system drafted no claim for this question."` instead of an empty string — confirmed directly from
the results file. Net classification effect of all 47 firings: zero (46/47 unchanged status; the one
exception, `jdp200-x2`, is a pre-characterized chronic flapper from earlier sessions, not new).
operator-lowercase FalseAnswered stays flat at 7.7% net (the pinned taiwan fix still holds; one unrelated,
traced, ordinary generation-variance flip offsets it in the opposite direction).

**Verdict: SHIPS — zero regression attributable to the mechanism, the fix's own effect verified working
live on 47 real cases including the exact pinned historical one.** Production untouched; eval instance
only.

## 2026-09-15 — A3 (cross-store routing, appliance-store participation gate): SHIPS

Full paired measurement, same 773-question set, champion+A1 (before, reused) vs champion+A1+A2-fix-3b+A4+A3
at HEAD `140cfcf1d` (full detail: `ops/A3-FULL-MEASUREMENT-2026-09-15.md`). Detached, ~6h, `goldrun` exited
0, 773/773 served (8 hit the 150s timeout — identical count to A4's own run, standing background rate).

**Frozen 691, all four comparisons agree — no movement, cleanest p-values of the arc so far:**

| comparison | n | b (fix) | c (regress) | chi2 | p |
|---|---|---|---|---|---|
| champion+A1 vs champion+A1+A2-fix-3b+A4+A3 | 678 | 21 | 22 | 0.00 | 1.0000 |
| floor1 vs after | 609 | 14 | 15 | 0.00 | 1.0000 |
| floor2 vs after | 609 | 14 | 17 | 0.13 | 0.7194 |
| floor3 vs after | 609 | 16 | 18 | 0.03 | 0.8638 |

**Appliance store confirmed at 0 activations across the full 773-question run** (`grep -c
"store=appliance" full-a3.scd.log` → 0; `s.selfStore` nil, so the routing check short-circuits before
evaluation) — the code path executed is provably identical to every prior baseline for mission-only
questions, exactly matching the 64-screen's own finding (`ops/A3-SCREEN-STATUS-2026-09-15.md`, which also
establishes the screen's own N=64 noise floor via a same-binary control before concluding the raw
class-flux there was noise, not a routing effect). Negative controls (false-answered) improved: 4.4%
(4/91) before vs 2.2% (2/91) after. The three new appliance-directed goldset controls (added for this
directive) are not part of this frozen snapshot — confirmed live separately in
`ops/A3-ACCEPTANCE-TRACE-2026-09-14.md`, per the directive's own framing that the change's effect lives in
the pinned leakage cases and these new controls, not in the frozen mission-directed set.

**Verdict: SHIPS — zero regression attributable to the routing gate, confirmed against all four baselines;
appliance non-participation on mission-only questions confirmed by direct log count, not inference.**
Production untouched; eval instance only.
