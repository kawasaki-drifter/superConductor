# AWAITING-OPERATOR — parked items only the operator may rule (the reserved set)

These never block the loop; the Conductor works around them and accumulates them here. Rule by adding
your word beneath an item (or in session); the next adjudicator pass routes it. Reserved set: see
ops/conductor/ADDENDUM.md section 2 and the docs/00 §6 delegation row of 2026-09-19.

### D-27 — ✓ RESOLVED 2026-09-25 (operator word; no operator action needed) — Apply the staged `24RETR-P25`/`G-RCD` contamination fix
**SUPERSEDED before any operator action was taken.** The action below (apply the staged row-stripping
script to the frozen `sample4000.txt`) was this D-item's own filed recommendation (option 1), but the
adjudicator's ruling on this same id (`DECISIONS-LOG.md` D-27, 2026-09-25) went the OTHER way: option 3
adopted instead — the builder lane regenerates a corrected corpus fresh, under a path OUTSIDE any
`*-evidence/` directory, excluding the 8 contaminating eval-case chunk ids; the frozen, contaminated
`sample4000.txt` stays untouched as an honest record; the reviewer lane repoints
`gates/retrieval-corpus-disjointness` at the new artefact. This is entirely in-delegation builder/reviewer
work — **no operator action item remains on this id.** Left below verbatim as the record of the
superseded proposal, per the ledger's own "don't silently rewrite a dated entry" discipline.
Filed 2026-09-25 by the builder lane (not ruled — proposer never equals decider, per the addendum): gate
`gates/retrieval-corpus-disjointness`'s own `CONTRACT.md §0` prescribes stripping the 10 contaminated rows
(8 eval cases, 7 distinct source chunks — one chunk backs two eval cases, so the audit's own table-sum of
11 double-counts it) from `ops/24RETR-P21-evidence/phase2-corpus-pairs-sample4000.txt`, but that path is
frozen evidence `guard-paths.sh` mechanically blocks every conductor role, every mode, from writing — same
"access only the operator has" shape as `D-7`/`D-22` Part B/`D-24`/`D-26`.
**Action:** `sh ops/conductor/prepared-diffs/D-27-strip-contaminated-rows.sh --apply` from the repo
root, interactively. The script refuses to write unless it finds exactly the 10 expected rows and confirms
zero overlaps remain afterward (the identical symmetric-substring check `CONTRACT.md §0` specifies); it
also corrects the file's own `SUMMARY:` row-count fields to match. Tested against a disposable in-repo
scratch copy this round (5385→5375 rows, 0 overlaps) — not run against the real file, which only the
operator can write. After applying: `CGO_ENABLED=1 go test -tags gate -v -run TestGRCD_a
./gates/retrieval-corpus-disjointness/` should go green; hand back to the loop for the reviewer's mutant
pass. **Also blocks `24RETR-P21` Phase 2 training start**, independent of `D-26`'s tooling gap — training
on the known-contaminated corpus before this lands would poison the swap decision's own acceptance number.
Full reasoning: `ops/conductor/DECISIONS-PENDING.md` D-27.

### D-26 — ✓ RESOLVED 2026-09-25 (operator word) — Bootstrap a CPU ML training stack for the `24RETR-P21` Phase 2 student fine-tune
**RESOLVED: neither parked option (pre-staged wheel cache, nor a network exception).** Operator ruling
(`docs/00-PRODUCT.md` §6, 2026-09-25): the student fine-tune is an OPERATOR-RUN step, in a normal Python
env OUTSIDE the conductor sandbox — the same operator/loop split `D-25` already drew for corpus
generation. The loop's own job is the disciplined GRADE (running the trained model against the frozen
eval needs no training stack at all), so the tooling-bootstrap question below is moot; no wheel cache is
staged, no network exception is granted. **The student base architecture is separately resolved in the
same ruling: DeBERTa-v3-small class**, further specifying (not reopening) sub-question (4) below, which
already delegated the architecture pick to the builder lane. **No operator action item remains on this
id.** Left below verbatim as the record of the original filing, per the ledger's own discipline.
Parked 2026-09-25 by the adjudicator (delegated): not §3/reserved-set by subject, but this session's Python
has no `torch`/`transformers`/`sklearn`/`onnxruntime` resident (only `numpy`), and both `curl` to
`pypi.org` and `pip3 list` were refused outright by the harness's own permission layer — "this command
requires approval" — before any repo-level check ran, the identical refusal shape `D-7`/`D-22` Part
B/`D-24` already named for other tools. `D-25` (2026-09-24) ruled that Phase 2's disciplined train+grade
step stays in-loop (only corpus generation was carved out to the operator); this doesn't reopen that — it
surfaces that the in-loop half cannot execute without a one-time tooling unblock only you can grant.
**Action, option 1 (recommended):** pre-stage a minimal CPU-training `.whl` cache (`torch`, `transformers`,
`datasets` — no CUDA needed for a small cross-encoder on ~5.4k pairs, per `D-25`'s sampled scope) into a
vendored/box-local directory, unsandboxed (e.g. Desktop Commander); a builder round then runs
`pip install --no-index --find-links=<dir> …` with no further network touch, and does the actual fine-tune
+ ONNX export itself, keeping train+grade genuinely in the loop. **Option 2 (not ruled out, your call):**
grant a scoped, named-end-condition network exception for one conductor session to `pip install` directly
instead — faster to set up, but a standing exception rather than a one-shot artifact; no `docs/` grounds
prefer one over the other, this is your tooling/risk-tolerance call, not an interpretation this lane can
make for you. Full reasoning: `ops/conductor/DECISIONS-LOG.md` D-26.
**Separately RULED, not parked (FYI, no action needed from you unless you disagree):** the student
base-architecture choice (no bake-off candidate was a shippable winner — see
`eval/verifier-bakeoff/BAKEOFF-RESULTS.md`) is delegated to the builder lane as ordinary engineering
judgement, bound by the full-lineage invariant (§3) and a recording obligation in
`TODO-24RETR-P21-builder.md`.

### D-24 — ✓ OVERTAKEN 2026-10-11 (operator word; no action needed) — Land this round's 13 staged paths (split across reviewer/adjudicator ownership) — one command unblocks it
**2026-10-11:** the index is clean and the round's paths landed in later commits (e.g. `gates/wrongvalue-perturb` at r225/r226), so the requested `git reset` is moot. The OPTIONAL standing allow-pattern below was NOT granted and stays un-ruled.

Parked 2026-09-23 by the adjudicator (delegated): `guard-bash.sh` correctly refuses to let any one role
commit both `ops/conductor/DECISIONS-LOG.md` (adjudicator-only, `D-19`) and the round's other staged paths
(gates/wrongvalue-perturb, gates/eval-runner mutants, reports — none of them adjudicator-writable) in one
commit. The designed recovery, `git reset -q HEAD -- ops/conductor/DECISIONS-LOG.md`, is not blocked by any
repo rail (`guard-bash.sh` doesn't gate `git reset` at all) but by Claude Code's own permission layer — no
`git reset*`/`git restore*` pattern is in `.claude/settings.json`'s allow-list, so it falls to an approval
prompt no non-interactive session can answer. Reproduced independently this session (a fourth lane, after
builder, auditor, and this round's reviewer): the command was refused with "This command requires
approval" before any repo-level check ran.
**Action:** run `git reset -q HEAD -- ops/conductor/DECISIONS-LOG.md` yourself, interactively — index-only,
no working-tree change, losslessly reversible via `git add` if reverted. That splits the index so the
reviewer/auditor-owned remainder lands in one commit and the adjudicator lands `DECISIONS-LOG.md`'s rows
(this D-24 ruling included) in a second, small commit.
**Optional standing fix (not ruled — not mine to grant, `D-7`'s exact precedent: "permission grants to a
tool are the harness's consent model, not a docs/ authorization I can issue by ruling"):** add an
index-only, non-destructive allow pattern for `git reset -q HEAD -- *` / `git restore --staged *` to
`.claude/settings.json`, so this doesn't cost a fifth lane the same round next time staged work splits
across role boundaries. Full reasoning: `ops/conductor/DECISIONS-LOG.md` D-24.

### D-22 — ✓ OPERATOR PART DONE 2026-09-24 (store rebuilt) — Grant sandbox access (or run it yourself) for the `HOLE-1` `corpus-p19-copy.db` rebuild
Parked 2026-09-23 by the adjudicator (delegated): not §3/reserved-set by subject, but this session's Bash
tool is sandboxed to the repo root, and no conductor-lane tool config can grant itself a wider scope — the
harness itself refuses the reach, same shape as `D-7`. `24RETR-P21`'s Item 2 (the 120-control wrong-value
instrument, `D-18`'s bound next action) needs a real ~78-minute live pipeline run
(`ops/24RETR-P19-evidence/goldrun-v2/run-after-only.sh`) against real corpus paths outside this tree and a
long-lived `scd` process — reconfirmed this round: `ls /private/tmp/p19-measure/` and
`ls /Users/dave/code/ai-root/corpus-deploy-flat` both sandbox-refused.
**Action:** either (1) you run or delegate `run-after-only.sh`/`run-pipeline.sh` yourself outside any
sandboxed conductor session and hand the rebuilt `corpus-p19-copy.db` (or the instrument's output) back to
the loop, or (2) grant an explicit, scoped sandbox exception for one conductor session, with a named end
condition. **Recommendation: option 1, and sequence it AFTER the reviewer lane's parallel, unblocked fix
for `24RETR-P22`** (widening the shared `perturb()` negative-generator so the live run buys broader
wrong-value coverage, not more samples of the same two arithmetic-increment branches it already covers) —
running the live pipeline twice, narrow then broad, is the worse ordering. No `docs/` grounds prefer 2
over 1; both are equally available to you, this is your tooling/time call, not an interpretation this
lane can make for you. Full reasoning: `ops/conductor/DECISIONS-LOG.md` D-22.
**✓ OPERATOR RAN IT 2026-09-24 (Claude via Desktop Commander, unsandboxed operator hands — not a conductor
lane).** `run-after-only.sh` had been pointing at reboot-wiped `/private/tmp` artifacts (`scd-after`,
`goldrun`, `loadout-full.json`); these were rebuilt from the tree (scd + goldrun compiled from HEAD, which
carries the entityStopwords fix; loadout restored from `ops/24RETR-P19-evidence/loadout-full.json`),
`scd-after` boot-verified, then the full pipeline ran 19:06→22:15 (~3h): 686 gold questions answered end
to end, `after-arm-results.json` produced, and a **278 MB populated store** written, now placed at
`/private/tmp/p19-measure/corpus-p19-copy.db`. **REMAINING (lane work, NOT operator):** the HOLE-1 120-control
instrument HARNESS itself must still be BUILT (only its widened perturb generator `eval/wrongvalue_perturb/
perturb.py` / `24RETR-P22` is done) and then RUN against that store on the clean gpt-oss+gemma4 roster to
produce the 120-control false-accept number that clears Phase-1 leg (a). The store is out-of-sandbox (278 MB,
not committable to git), so when the loop finishes building the harness and reaches the RUN, if a sandboxed
`eval-run` cannot open `/private/tmp/p19-measure/corpus-p19-copy.db`, it parks that step and the operator
(unsandboxed) runs the harness against the store and commits the small verdict output — the ingest was the
expensive part and it is done. **FINDING (filed): an eval whose setup lives in reboot-volatile `/private/tmp`
must rebuild its own artifacts (build scd/goldrun, restore the loadout) rather than assume a hand-staged dir
from a session weeks gone — `run-after-only.sh` sent the operator chasing a wiped binary.**

### D-7 — ✓ APPLIED 2026-09-20 — Apply the `24CONF-P1` `.claude/settings.json` fix (one file, staged and tested)
Parked 2026-09-19 by the adjudicator (delegated): not §3/reserved-set by subject, but the harness itself refused
the builder's `Write` to `.claude/settings.json`, and the adjudicator is mechanically `markdown-only`
(`guard-paths.sh`) — so this is a "scope only the operator has" park, same shape as this file's other items.
**Action:** `cp ops/conductor/prepared-diffs/24CONF-P1-claude-settings.json .claude/settings.json`, then
`git rm scripts/hooks/guard-commit.sh` (superseded by `guard-bash.sh`; delete it only AFTER the settings file
points elsewhere, or the live commit gate exits 127 = fail-open in the gap), then
`go test -tags gate ./gates/conductor-rails/` to confirm green. Diff-verified by the adjudicator against the live
file: adds the `NotebookEdit` matcher, anchors hooks on `${CLAUDE_PROJECT_DIR:-.}`, repoints the commit hook at
`guard-bash.sh pre`/`post`, adds 1800s/120s timeouts, narrows the notarytool deny pattern. Full grounds in
`DECISIONS-LOG.md` D-7.

### D-1 — ✓ RESOLVED 2026-09-22 (gemma4 admitted to OFFLINE P21 labeller; shipped-MBOM sign still reserved) — Sight and sign the gemma4:26b licence before it enters the P21 voter roster / MBOM
Parked at delegation (2026-09-19): MBOM sign-off is reserved-set item 6. Third parties report the
Gemma 4 26B-A4B checkpoint as Apache-2.0; Gemma has historically shipped under Google's own licence.
**Recommendation:** sight the licence file on the actual checkpoint; if Apache-2.0, one word admits it.
**SIGHTED 2026-09-20 (operator session):** (1) LICENCE — Gemma 4 (all sizes incl. 26B-A4B) ships under **Apache-2.0**, confirmed across Google/Wikipedia/HF/llm-stats; a deliberate change from Gemma 3's custom "Gemma Terms of Use", so the "historically Google's own licence" caveat is RESOLVED for v4. (2) TEACHER-LINEAGE (the D-5-broad question) — Gemma 4 is "built from Gemini 3 research" and the Gemma line is distilled from **Gemini (Google's own frontier model)** per the documented Gemma 2/3 precedent; **no Chinese-origin teacher indicated anywhere**. So `gemma4:26b` is CLEAN under the D-5 broad line and is a viable replacement voter for the derostered Olmo (24LINEAGE-P5). CAVEAT before MBOM sign: I sighted strong indicators ("built from Gemini 3 research" + the Gemma-distils-from-Gemini precedent), NOT the official Gemma 4 technical-report post-training-teacher line verbatim — confirm that before the MBOM claims it. Beware third-party distills on HF (e.g. `…Claude-Opus-Distill`, NVIDIA NVFP4) — roster only Google's official checkpoint. The final admit-to-MBOM remains your reserved word.

### D-2 — Schedule the B5 glass drill on operator zero
Parked at delegation (2026-09-19): physical operator act, reserved-set item 5. Phases C/D of the
refused/draft-text arc queue behind it. **Recommendation:** any attended window; it is the last
human-shaped block in that arc.

### D-5 — ✓ RESOLVED (ruled broad 2026-09-20; P21 roster rebuilt on gpt-oss+gemma4 2026-09-22) — Does "distillation teacher" in the full-lineage rule reach POST-TRAINING data teachers (SFT traces, DPO pairs)? Decide this FIRST — D-4 and D-1 sit behind it.
Parked 2026-09-19 by the adjudicator (delegated): it is an interpretation of `docs/00` §3 (reserved-set item 3) and decides whether
the Olmo family may sit on the MBOM (item 6). Either answer is reserved: the narrow reading relaxes the rule as written; the broad
reading contradicts the roster you worded on 2026-09-18 ("gpt-oss:20b and the olmo family", `OPEN-FINDINGS` row 24RETR-P21) and
your 2026-09-19 ledger row praising olmo as the decorrelated voter. Only you can say which reading you meant.
**Facts, as measured and NOT yet sighted at the source:** `lineage.sh` is a name denylist and returns violations=0 (also `--live`) with
`olmo3-instruct:7b` and `olmo3-think:32b` resident. Secondary sources say Olmo 3 post-training used QwQ-32B and DeepSeek-R1 for
Think-SFT traces and Qwen3-32B/0.6B for Delta-Learning DPO pairs. The primary (arXiv 2512.13961 / Ai2 model cards) was not sighted
by the prover (WebFetch denied) or by this adjudicator (WebFetch denied) — sight it before ruling; if the claims do not hold, the
question dissolves. `gpt-oss:20b`'s own teacher lineage is also unverified (the shipped champion loadout binds only it).
**Live surface if broad:** the P21 voter roster (`olmo3-think:32b`), two resident weights, `olmo3-instruct:7b` as the reason model in
the L1.3 LIVE gates + `cmd/scd/generator_challenger_test.go`, and `docs/01` §2.2's T1 anchor (frozen; a prepared diff would follow).
The project already read the rule broadly for rerankers (`ingestion/export_reranker_onnx.py` drops mxbai/BGE/Ettin for Qwen-teacher
distillation), so the two depths currently disagree.
**Recommendation (adjudicator, agreeing with the proposer, with the consideration against):** broad for anything whose labels train
or whose weights ship (this collapses option 3 into option 1 for P21, whose verifier ingests voter labels), after sighting the
primary. AGAINST: read literally and universally, "any post-training teacher" may leave no open model qualifying, and a rule nothing
can satisfy gets waved through by name — the exact laundering the census exists to stop. If you go broad, say where the line sits
(e.g. teachers whose OUTPUT is the training label vs generic synthetic data) so it is checkable, and expect an MBOM teacher-lineage
column. If narrow, record it in `docs/00` §6 so the census header stops claiming "anywhere in the ancestry".
**SIGHTED AT SOURCE (2026-09-20, operator session — the primary the lanes' WebFetch could not reach): the secondary claim is CONFIRMED.** arXiv 2604.16027 §3.1 (a study of 13 Olmo 3 checkpoints): Olmo 3-Think SFT trains on ~2.3M synthetic CoT traces from two teachers, **QwQ-32B and DeepSeek-R1**; DPO uses ~200K Delta-Learning pairs with **Qwen3-32B as chosen, Qwen3-0.6B as rejected** (Ai2 / interconnects.ai, an Ai2-adjacent author). The teachers' OUTPUT is the training label — the strong form of distillation, identical in kind to the reranker teachers already excluded (`export_reranker_onnx.py`). Under any line that catches the rerankers, Olmo is caught. **COUNTERWEIGHT ALSO SIGHTED:** the shipped champion `gpt-oss:20b` is CLEAN under the same line — OpenAI's announcement says it was trained with techniques "informed by OpenAI's most advanced internal models, including o3 and other frontier systems" (Apache-2.0; no Chinese teacher). So the broad reading excludes Olmo but NOT the shipped generator — the adjudicator's "rule nothing can satisfy" fear does not bite: gpt-oss satisfies it. `gemma4:26b` teacher-lineage NOT yet sighted (see D-1). The RULING remains the operator's word; only the evidence is now on the table.
**RULED 2026-09-20 (operator — Dave, "I'll go with your recommendation"; recorded in docs/00 §6): BROAD, line = the teacher's OUTPUT is the training label.** Olmo family EXCLUDED (sighted); gpt-oss:20b clean (sighted); deroster cascade tracked as OPEN-FINDINGS `24LINEAGE-P5` (dual-hand). D-4 and D-1 are now unblocked in the broad direction — see their notes.

### D-4 — ✓ RESOLVED 2026-09-22 (labelling-precision reframe RATIFIED, re-measured on clean roster) — 24RETR-P21 Phase 1: wall off-ramp fired; ratify the labelling-precision reframe, and on what throughput?
Parked 2026-09-19 by the adjudicator (delegated). Not ruled because: (i) the reframe amends a criterion you adjudicated
(2026-09-18) after its pre-registered off-ramp fired, and the builder's own addendum records that you directed it be TESTED "before
deciding between abandon/external-teacher/reframe" — the choice was kept for you, and no ratification is recorded anywhere in the
tree (the addendum title's "ratify reframe, test it" contradicts its body; treat as unratified); (ii) the "human-spot-checked"
leg is yours to perform or waive — the reviewer's mechanical check says so itself, and a waiver must be one dated line; (iii) the
recommended roster contains `olmo3-think:32b`, which D-5 puts in question, and the alternative voter `gemma4:26b` sits behind D-1.
Option 4 (external teacher) leaves the box — reserved-set item 1.
**Measured, from `ops/24RETR-P21-evidence/`:** the wall off-ramp stands (best compliant at low false-accept: 33.3% recovery / 0% FA,
against ≥85%/≤5% and against "no material beat over 71%/20%"). On a fresh hygiene-clean 50-pair sample the `gpt-oss:20b AND
olmo3-think:32b` AND-ensemble was 94/94 precision-where-labelled, 12% of true positives dropped as unlabelled, 0/170 combined
constructed-negative false-accepts. Directional only: n=50, one mechanical clause-reorder shape, 17 documents; it under-tests real
paraphrase. Throughput: 9.9 s/call + 47.0 s/call → 30k pairs ≈ 16.3 days, 80k ≈ 21.7–43.5 days, against "inside a week".
**Order I recommend:** D-5 (and D-1) first — if the broad reading holds, the ensemble is dead and D-4's throughput question is moot.
Then the human read of `HUMAN-VERIFICATION-SAMPLE-spotcheck.md` (10 items, minutes; or waive on the strength of
`REVIEWER-MECHANICAL-CHECK-spotcheck.md`, 20/20 sound, on record as a waiver — the manifest/MBOM must never say "human-verified" on
the reviewer's check). Then ratify the reframe (option 1, agreeing with the proposer): it is a live, evidence-backed alternative and
the final verifier still faces the frozen exam (`eval/goldset/verifier/`, wall, controls), so the reframe relaxes the TEACHER check,
not the shipped gate. AGAINST ratifying: the sample's positives are reorder templates, so 100% precision is measured on the easy
shape only; and an off-ramp rewritten after it fires is how schedule pressure passes as method (`docs/03` §5) — ratify with the
sample's limits written into the criterion, and require Phase 2 its own held-out paraphrase-difficulty validation.
**Throughput is adjudicable after the above** (cut volume — learning-curve on a small student may need far fewer than 30k; cascade;
second machine; faster conservative voter; calendar). Untested: a faster conservative voter, which is lineage-gated by D-5/D-1.
**Standing while parked:** parking authorises nothing — Phase 2 has no kick-off and does not start; no ensemble containing an Olmo
voter is committed to a multi-week run before D-5 lands. **Hazard, independent of the choice:** the P21/P20 evidence files are
uncommitted and `guard-paths` freezes `ops/*-evidence/` for every conductor lane, so no lane can commit them; `docs/03` §6 — an
uncommitted memory is one `git clean` from gone. Someone with the pen should `git add ops/24RETR-P21-evidence ops/24RETR-P20-evidence`
(the census treats that zone as exempt, so this also leaves the harnesses invisible to `lineage.sh` — `24LINEAGE-P2` item 4).

## `surface/code` tree — parked for the operator (filed 2026-10-11; `D-C` series, this tree only)

### D-C1 — ✓ RULED 2026-10-12 (delegated): NOT admitted, not pulled — Admit IBM Granite 4.2 30B as a `Q-CODE-EVAL` bake-off entrant?
**Needs:** your pull (`granite4.2:30b`, 18 GB), your licence sighting (Apache 2.0 as published), and a view on
its three undisclosed items: IBM names GPT-OSS and Gemma 4 as its generators and judges but does NOT name
(1) the generators of its internal synthetic reasoning / tool-calling data, (2) the models that drove its
agentic traces, (3) its generative reward model. **Recommendation:** ask IBM the three questions in writing
first; pull for a diagnostic bake-off only if you are content to measure it before they answer (your
standing rule is that an unshippable configuration is not measured at scale). Evidence:
`docs/reviews/2026-10-11-code-model-lineage-review.md`. **Standing while parked:** not pulled, not run.

### D-C2 — ✓ RULED 2026-10-12 (delegated): YES when the output is an optimisation target — Do RL reward models and selecting judges count as "distillation teachers" (`docs/00` §3)?
The 2026-09-20 definition covers a model whose OUTPUT becomes a training label and exempts pure filters; `D-5`
ruled the rule broad. It does not yet place a generative reward model (a score that RL optimises against)
or a judge that picks the "chosen" half of a preference pair. It decides D-C1: with reward models in scope,
Granite is blocked until IBM names its own. **Recommendation:** in scope whenever the model's output is an
optimisation target; pure accept/reject filters stay out. Rule before IBM replies, so the answer cannot
shape the rule. A `docs/00` §3 definition is yours alone.

### D-C3 — ✓ DONE 2026-10-12 (paper read; no change to the roster) — The incumbent's own teacher is unnamed; one paper to read before the next MBOM touch
The gpt-oss paper says the models were trained "using large-scale distillation" and names no teacher. A
mid-2026 paper (arXiv 2607.09692, "Reference-Based Distillation Detection in LLMs") reports "potential
distillation relationships involving QwQ, DeepSeek-R1, and GPT-OSS"; its §7 could not be retrieved, so the
direction of the claimed relationship is UNKNOWN (GPT-OSS as teacher of those models would be harmless to
you; the reverse would not). This touches the champion generator, not only the code slot. **Needs:** your
read of §7, or your word for a lane to fetch and summarise it. Nothing is changed meanwhile.

### D-C4 — ✓ RULED 2026-10-12 (delegated): the operator's hand integrates when the build is complete — Integration: merging `surface/code` to `main`, and any deploy of a build carrying Code
Both reserved. The branch's edits to `docs/00`, `docs/02`, `docs/07`, `BUILD-QUEUE.md` and the conductor
addendum are ratified for this tree only; at merge `main`'s `BUILD-QUEUE.md` and addendum win and the
constitution rows are re-applied at your word. Nothing in this tree deploys, notarizes or pushes.

### Rulings on D-C1 to D-C4 — operator word 2026-10-12 07:40: "I don't want 'Decision for you' steps, make the best call and action the result"

Made by the operator's session hand under that word; each is labelled `delegated` and is his to reopen.

- **D-C2 first, because it decides D-C1.** A model whose OUTPUT is an optimisation target counts as a
  distillation teacher under the full-lineage rule: a generative reward model that RL optimises against, and
  a judge whose pick becomes the "chosen" half of a preference pair. A model used only to accept or reject
  data stays out, as the 2026-09-20 definition already says. This is the stricter reading and the one the
  Olmo precedent points to. It changes the status of NO model currently rostered or resident. To be carried
  into `docs/00` §3 as a row when this tree is integrated.
- **D-C1.** Granite 4.2 30B is not admitted to `Q-CODE-EVAL` and is not pulled. Under D-C2 its unnamed
  generative reward model is in scope, so it cannot be cleared until IBM names it, and an unshippable
  configuration is not measured at scale. The bake-off runs on gpt-oss:20b, gemma4:26b and
  gemma4:31b-it-qat. Revisit if IBM publishes its training-data disclosures.
- **D-C3.** Read. The paper tested GPT-OSS as a STUDENT against a nine-model teacher pool. DeepSeek-R1 and
  QwQ-32B-Preview rank highest for GPT-OSS-120B, but the reference model was GPT-2 XL, which the authors
  themselves call "unlikely to be a reliable reference"; they describe the result as "difficult to
  interpret" and the conclusion as "highly uncertain", and they publish no attribution result for the 20B.
  That is an inconclusive fingerprint, not a documented teacher and not a named allegation. gpt-oss:20b
  stays where it is, in this tree and as the champion generator. The residual is real and is recorded in
  `docs/reviews/2026-10-11-code-model-lineage-review.md`; it belongs in the MBOM's residual-risk notes at
  the next MBOM touch.
- **D-C4.** No merge and no deploy while either loop is building. When L3.9, L5.8 and `Q-CODE-EVAL` are
  accepted here, the operator's hand brings `main` into `surface/code`, resolves the ledgers and re-runs the
  gates on the branch, so that the step onto `main` is conflict-free; that step is taken when the main
  tree's driver is idle. A Release build is left ready under this tree's own derived-data path. The
  install and notarize step stays with the operator, as it always has.
