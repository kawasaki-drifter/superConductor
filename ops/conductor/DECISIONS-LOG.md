# DECISIONS-LOG — rulings under the standing build-autonomy delegation (docs/00 §6, 2026-09-19)

Every ruling here is **delegated** — made by a fresh adjudicator context against the frozen docs, never
presented as operator-reviewed. Any ruling reopens at operator word. Newest first.

**Landing note (this entry, 2026-09-23):** the ruling below was authored 2026-09-23 by a session running
`PROMPT-DECIDE.md` whose `CONDUCTOR_ROLE` was mechanically misreported as `reviewer` by `guard-paths.sh`
(the exact gap `D-19`, immediately below, closes going forward) and so could not write this file directly.
It staged the full ruling text verbatim at `ops/conductor/D-20-RULING-STAGED.md` for a correctly-labelled
adjudicator session to land. This session verified `CONDUCTOR_ROLE=adjudicator` via `guard-paths.sh
classify` before writing (a `docs/00-PRODUCT.md`-path probe round-tripped `constitution`; a
`decisions-log.md` probe round-tripped clean, confirming adjudicator standing) and appends the staged text
below unchanged, then deletes the staging file. This landing act is not a re-ruling — D-21 (filed by the
reviewer over this exact mechanical gap) is ruled separately, below D-19.

### D-28 — X4's gate harness needs `/v1/library` to see the same fixture chunks `/v1/ask` cites, but `knowledge.Store` deliberately has no exported corpus-insert path — RULED 2026-10-11 (delegated)

**Verdict: RULE — a refined Option 2, AGAINST the proposer's stated recommendation (option 3).** The
harness seeds the fixture rows directly into the target sqlite file by raw SQL, mirroring the shape
`ingestion/corpus.py` already uses (`INSERT INTO corpus_chunk ...`), done BEFORE/alongside `just run`
boots the `-tags gate` daemon — not through `knowledge.Store`'s Go API, and not by adding any new method
to `Store` under any build tag. Bound to the reviewer lane (this is a `gates/L3.8/` file change; neither
I nor the builder may write it): add the seed step to `gates/L3.8/harness_l38_test.go`'s `l38Boot` (or a
sibling helper in the same package), opening the sqlite file the imminent `just run` will serve via
`database/sql` + `modernc.org/sqlite` directly, inserting the fixed fixture rows with the same `id`/
`doc_id`/`text`/`loc_*` columns ingestion already stamps. No embedding/FTS population needed —
`handleLibrary`'s query path is the plain `ORDER BY c.id` arm, as the proposer itself already measured.

**Reserved-set check, done first.** Not distribution, not the frozen v1.0 set, not a constitution
amendment, not a physical/live operator act, not MBOM. The harder question the proposer actually asked —
whether `docs/01-ARCHITECTURE.md` §8's "Store has NO exported path that inserts a corpus row" tolerates
a `//go:build gate`-fenced carve-out — is the one I am declining to answer, for the reason below: an
alternative that never raises it exists, is fully in-delegation, and costs nothing extra to take.

**Why NOT option 3 (the proposer's own recommendation).** Option 3 reads `docs/08-MODEL-BOUNDARY.md` §3's
build-tag-isolated fixture `ModelProvider` as a general license: "production builds physically cannot
contain the fixture path" extended one invariant over, from the model-provider swap to `Store`'s
insert surface. Weighed and rejected: `docs/08` §3 is a **reviewer-authored, explicitly reasoned design
decision**, written in a doc the reviewer lane owns, scoped by name to one component (`ModelProvider`,
already designed as a pluggable interface for exactly this purpose) with its own threat-model paragraph
("a path that fabricates model output must not exist in a production build"). It was never generalized
to `Store`, and `services/knowledge/store.go`'s own file doc states the property in the present tense,
unconditionally — "Store has NO exported path that inserts a corpus row" — not "no exported path in a
build that ships." Extending a one-component precedent to a second, structurally different component
(a data store whose read-only-ness is the thing standing between a captured box's sandboxed generated
code and the evidentiary record, `docs/01` §8) is a genuine architecture decision, not a mechanical
reapplication — which is exactly the proposer's own stated uncertainty ("I do not know if that is
load-bearing or incidental"). I don't need to resolve that harder generalization to unblock X4, and not
resolving it now preserves it for a future case that actually needs a `Store`-side carve-out to argue on
its own evidence, rather than being decided as a side effect of this one gate's plumbing.

**Why NOT the proposer's literal option 2 (a real `--corpus` ingest, `G-WALR-a`'s `SC_LIVE=1` tier).**
That tier requires a real model and contradicts `CONTRACT.md §0`'s mandate that every `gates/L3.8` check
run the `-tags gate` scripted-fixture tier. The refined version above gets the same effect — the corpus
file carries the fixture rows before the daemon opens it — without promoting X4 out of its assigned
tier, because it writes the file directly rather than running a real ingest pipeline. `store.go`'s own
doc comment already names this exact channel as legitimate and pre-existing: "Ingestion ... writes the
file directly while the system is not serving." The harness seeding fixture rows into its own throwaway
clone's db file, before boot, in a test binary that never ships, is the same shape — not a new one.

**Consideration against this ruling, stated and weighed.** Reimplementing `corpus_chunk`'s insert shape
in Go test code creates a second place that must track the schema if it ever changes — a minor drift
risk `ingestion/corpus.py` alone doesn't have. Weighed: this is an implementation detail inside a
gates/ file the reviewer owns and can resolve either way (duplicate the INSERT shape in Go, or shell out
to a trimmed copy of the real ingestion script against a small fixture definition) — it does not bear on
the invariant question above and is not mine to pin down further.

**Why option 1/4 are not adopted either.** Option 1 (park X4 as a recorded gap) is foreclosed by
`docs/03-METHOD.md` §5 ("never stall waiting for a decision") precisely because an implementable,
in-delegation fix exists today — stalling is for when no such path exists, not a default. Option 2
verbatim (the gate-file change) is correct in shape but incomplete in mechanism as the proposer stated
it; the refinement above is what actually lands it without the tier promotion.

**Binds:** reviewer lane — implement the direct-seed step in `gates/L3.8/harness_l38_test.go` (or a
sibling helper), verify `TestGL38X4_MeasuredSpanCitationDocIDResolvesInLibrary` goes green against it,
and keep the recorded mutant for X4 pointed at the real wiring (`citationInfoByChunkID`/`toWireSpans`),
not at the seed step itself. `knowledge.Store`'s exported surface is untouched by this ruling — no new
method, gated or not. No OPEN-FINDINGS row exists for this gap; none opened, since the fix lands within
the same cycle's gate-authoring work.

**Delegated; reopens at operator word.**

### D-27 — `24RETR-P25`/`G-RCD`'s own CONTRACT prescribes stripping 11 rows from a `ops/*-evidence/` file that `guard-paths.sh` mechanically blocks every conductor role, every mode, from writing — how does the builder lane land the fix? — RULED 2026-09-25 (delegated)

**Verdict: RULE — option 3 adopted, AGAINST the proposer's own recommendation (option 1).** Option 2 and
option 4 are rejected for the reasons the proposer itself already gives, and I concur without needing to
re-derive them: option 2 (widen `guard-paths.sh`) is a tool-permission grant, not a `docs/` interpretation
any conductor role — adjudicator included — has grounds to issue (`D-7`'s standing reasoning); option 4
(stall) is foreclosed outright by `docs/03-METHOD.md` §5, "never stall waiting for a decision."

**Reserved-set check, done first.** Not named in `ADDENDUM` §2's five items by subject matter: not
distribution/notarization, not the frozen v1.0 completion set, not a §3 invariant relaxation, not a
constitution amendment (neither `gates/**` nor `eval/` is a constitution doc), not a physical/live
operator act, not MBOM.

**Why this does NOT park on the "access only the operator has" clause the proposer's own precedent chain
leans on.** `D-7`/`D-22` Part B/`D-24`/`D-26`'s tooling half all share one shape: no path exists inside
the conductor delegation's own reach to the needed effect — a `git reset` Claude Code's permission layer
refuses outright, a sandbox boundary no lane's tool config can widen, an ML stack no network install can
reach. This D-item is not that shape. I verified directly, before ruling, that a fully in-delegation path
exists and is cheap: `gates/retrieval-corpus-disjointness/CONTRACT.md` §0 itself already names it —
*"adding exclusion to the generator before any future regeneration... or both"* — and `eval/
phase2_corpus_pairs.py`, read in full this session, already runs against a live, reachable
`CORPUS_DB` (`/private/tmp/p19-measure/corpus-p19-copy.db`, the `HOLE-1` rebuild `D-22`/`D-26` already
established is resident and working — this script's own 4000-row sample is the proof it ran successfully
against that path once already) with no additional tooling gap of `D-26`'s kind. Regenerating a corrected
sample is an ordinary rerun of an already-working, already-committed, EV2-registered script with one added
exclusion parameter — squarely inside what the builder lane does every round, not a wall only the
operator's own hand can pass. Pattern-matching this D-item onto the `D-7`/`D-22`/`D-24`/`D-26` precedent
chain by surface shape ("guard-paths blocks a write, so park it like the others") would extend a
"needs-operator-access" ruling to a case that, checked, does not actually need it — the same "an
unexecuted swap is a debt, not a default" discipline `docs/00` §6 names cuts against taking the
precedent's shape on citation alone without re-verifying it holds here.

**Why option 3 over option 1 on the merits, not just on avoiding a PARK.** `guard-paths.sh`'s own header
comment states the rule's purpose in one line I read directly this session: *"ops/*-evidence/ is frozen
history — no session edits it, any role, any mode"* — and its block message for this exact case reads
*"Editing evidence to green a check falsifies the record. File a finding instead."* That is not merely a
mechanical wall to route around via the operator's hand; it names the SUBSTANTIVE reason the wall exists,
and hand-editing the frozen corpus file to remove precisely the rows that make a red gate go red is the
shape that message describes, whether the edit is made by a conductor session or, via a prepared script,
by the operator's own hand — the mechanism's fail-closed posture does not carve out an exception for "the
operator ran it," and neither does the reasoning behind it. `docs/00-PRODUCT.md`'s 2026-08-27 row states
the generalizable form: a system whose trust path can be made to assert something false by a downstream
actor's convenience is the exact failure this project's method exists to refuse. **Option 3 sidesteps the
question entirely rather than resolving it in the safer direction only by luck:** the corrected corpus is
generated fresh, under a path outside any `*-evidence/` directory (confirmed against `guard-paths.sh`'s
own `OUTSIDE_EVIDENCE` pattern, which matches on the directory segment, not on file novelty — a *new* file
inside `ops/24RETR-P21-evidence/` would be blocked identically to editing the old one, so the new artefact
must live elsewhere, e.g. under `eval/` or a differently-named `ops/` directory), the contaminated
`sample4000.txt` is left untouched as an honest record of the run that had the leak (matching the project's
own precedent for superseded-but-undeleted artefacts, `docs/00` §6's 2026-09-20 D-5 row: "the five gated
units stay GREEN and are NOT deleted... but their CONTRACT must record which reach justifies them"), and
the reviewer lane repoints `gates/retrieval-corpus-disjointness/CONTRACT.md` §0/§1 and `g_rcd_test.go` at
the new artefact — ordinary `gates/**` maintenance squarely inside reviewer authority, no rail crossed.

**Considered against adopting option 3, stated because the role requires at least one consideration
against the ruling.** Option 3 costs an extra reviewer-lane round (repointing the gate's named files) that
option 1 would not have needed if the operator's hand were free tomorrow, and it leaves two divergent
corpus files in the tree rather than one corrected one — real surface area for a future reader to pick the
wrong file by accident, which the proposer itself named as option 3's downside. **Weighed:** the extra
round is reviewer-lane work with no operator dependency, so it costs calendar time only if no reviewer
round would otherwise run — not the case under the standing HIGH-first work-selection rule (`ADDENDUM` §4),
since `24RETR-P25` is itself an actionable OPEN HIGH the reviewer lane owes attention to regardless. The
two-file surface risk is real but bounded and named here, in the ruling and in the OPEN-FINDINGS pointer
below, precisely so the next reader does not have to rediscover which file is current — the same
"recorded, not lost in a single context's memory" discipline `D-26` binding 2 already applied to a
different unresolved choice in this same campaign. Against that bounded, documented cost, avoiding a
substantive edit to frozen evidence — the thing the rail's own message names as the failure mode, not
merely the mechanism's inconvenience — is the stronger claim.

**Binds:**
1. Builder lane: add an eval-chunk exclusion (by `chunk_id`, sourced from `eval/goldset/verifier/
   cases.json`'s `source` fields) to `eval/phase2_corpus_pairs.py` (or a script derived from it without
   forking the shared `perturb_classes()` negative-generator per `D-25` binding 2/`D-22`'s discipline),
   rerun it against the same reachable `CORPUS_DB`, and commit the corrected sample under a path OUTSIDE
   any `*-evidence/` directory, clearly named to distinguish it from the contaminated `sample4000.txt`
   (e.g. carrying a version marker or the exclusion in its name) — not a second unlabelled `sample4000`-
   shaped file. The original `ops/24RETR-P21-evidence/phase2-corpus-pairs-sample4000.txt` is NOT edited,
   NOT deleted, and stays exactly as-is: an honest record that the first generation run leaked 11 rows.
2. Reviewer lane: repoint `gates/retrieval-corpus-disjointness/CONTRACT.md` §0/§1 and `g_rcd_test.go` at
   the new artefact once committed, re-run `G-RCD-a` to confirm real-file green, and add one sentence to
   `CONTRACT.md` naming why two corpus files exist in the tree (this ruling, D-27) so a future reader is
   not left to reconstruct it.
3. `24RETR-P25` stays OPEN in `OPEN-FINDINGS.md` until bind 1 and bind 2 both land and `G-RCD-a` is
   independently re-verified green against the new artefact — a delegated pointer note is appended to the
   row now, by this ruling, per `PROMPT-DECIDE.md` §3.
4. This ruling does not reopen `D-25` (training-corpus scope, untouched — the new artefact is still drawn
   from `corpus-deploy-flat` in full, minus the 8 eval-case chunk ids) or `D-26` (Phase-2 execution
   mechanism / student architecture, untouched — this only concerns the pre-training corpus's own
   disjointness from the frozen eval set).

**Delegated; reopens at operator word.**

### D-26 — `24RETR-P21` Phase 2 kick-off: this sandboxed builder session has no ML training stack and cannot install one — how does "train+grade stays in the loop" (D-25) actually execute, and what base architecture does the distilled student use? — SPLIT 2026-09-25 (delegated)

**Verdict: SPLIT across four sub-questions the filing bundles.** (1) Option 4 (stall) — REJECTED outright.
(2) Option 3 (reopen D-25) — REJECTED, D-25 not reopened. (3) The tooling-bootstrap choice (options 1 vs
2) — PARKED to `AWAITING-OPERATOR.md` under this id. (4) The named-but-unresolved student-architecture
question — RULED, delegated to the builder lane as ordinary build-phase judgement, bound by the full-
lineage invariant.

**Reserved-set check, done first.** Not named in `ADDENDUM` §2's five items by subject matter: not
distribution/notarization, not the frozen completion set, not a physical/live operator act, not MBOM. Two
sub-questions touch it only indirectly and are handled accordingly below — the tooling-bootstrap question
parks on the PARK test's second clause ("access only the operator has," the identical shape `D-7`/`D-22`
Part B/`D-24` already used, not on reserved-set membership), and the architecture question is checked
against the full-lineage invariant (§3) as a BINDING CONSTRAINT on the ruling, not a relaxation of it.

**(1) Option 4, do nothing — REJECTED.** `docs/03-METHOD.md` §5: "never stall waiting for a decision —
park-and-log genuine forks and continue." The filing itself declines this option for the same reason; I
concur without needing to weigh it further.

**(2) Option 3, revisit D-25's "train+grade stays in the loop" — REJECTED, D-25 not reopened.** `D-25`
(2026-09-24) drew its operator/loop split on a *process* ground, not a *speed* ground: the corpus-
generation step was carved out to the operator because it is "operator-fast and does not need the arc
overhead," while train+grade was kept in-loop because it is the "disciplined" half — gated per the ledger
amendment (frozen 134-case eval set, adversarial wrong-value set authored by a separate context, one
phase per fresh builder context). A newly-measured tooling gap (no `torch`/`transformers`/`sklearn`/
`onnxruntime` resident, network installs refused by the harness's own permission layer) is a fact about
*execution capability*, not a new argument that the disciplined multi-context separation is wrong for
training — it is the identical shape `D-18` names for reopening a ruling: "a reversal must say why...
this filing supplies none [against the substance], so [the prior ruling] stands unchanged." The filing
itself does not ask to relitigate D-25 on this ground either — it correctly frames the gap as an execution
question, which is what sub-question (3) below resolves.

**(3) The tooling-bootstrap choice (options 1 vs 2) — PARKED to `AWAITING-OPERATOR.md` under `D-26`,
recommending option 1.** This fails the RULE test on the same clause `D-7`, `D-22` Part B, and `D-24`
already parked on: the filing reports, and this session has no tooling to contradict, that direct
`import` checks confirm no ML stack is resident and that both a network reachability probe (`curl` to
`pypi.org`) and `pip3 list` were refused outright by the harness's permission layer — "this command
requires approval" — before any repo-level rail even ran, identically to the refusal `D-24` reproduced
independently for `git reset` and `D-22` Part B reported for out-of-tree paths. Whether to (1) have the
operator pre-stage an offline `.whl` cache as a one-time bounded artifact, or (2) grant a standing network
exception for `pip install`, is a call about the operator's own tooling, time, and risk tolerance — not a
`docs/` interpretation I have grounds to make for him, the same reasoning `D-22` gave verbatim for its own
Part B ("I have no grounds to prefer one over the other beyond the proposer's own reasoning, so I pass
both forward rather than picking on their behalf"). **Recommendation carried forward: option 1.** It
matches the shape `D-22`/`D-24` already leaned toward when both were available — a bounded, one-shot,
inspectable artifact (a fixed set of `.whl` files, installed with `--no-index`, no further network touch
per builder round) over a standing widen whose blast radius outlives the one task that motivated it.
**Consideration against, stated because the role requires one:** option 2 is materially faster to grant
(one settings change vs. sourcing and vetting a multi-package offline cache) and this campaign has already
paid real calendar cost to sequential tooling walls (`D-22`, `D-24`, `HOLE-1`). Weighed: speed bought by a
standing exception is the same trade `D-22` Part B declined for a narrower reason — a widened permission
persists past the task that justified it, where a one-time staged artifact does not, and nothing in this
filing's own facts (a CPU fine-tune on ~5.4k pairs, per `D-25`'s scope ruling, is not a task that recurs
weekly) argues the standing form pays for itself here.

**(4) The student-architecture question — RULED: delegated to the builder lane as ordinary build-phase
judgement (`docs/00-PRODUCT.md` §6, 2026-09-19's own standing default: "the decisions that mattered were
made by contexts that had not built the thing being judged" governs *rulings*, not routine engineering
choices with no docs/ position to adjudicate), bound by two constraints below.** Checked, not assumed: no
`docs/design/` P21 training spec exists (confirmed by `D-25`'s own grounds, re-checked this session) and
`docs/00`/`docs/01` name no student base checkpoint. `eval/verifier-bakeoff/BAKEOFF-RESULTS.md`, read in
full this session, closes the one path that might have supplied an answer by precedent: Phase 1's own
bake-off (MiniCheck-RoBERTa-Large, MiniCheck-Flan-T5-Large, HHEM-2.1-Open, AlignScore-large) ended
**"Phase 1 has no shippable candidate... incumbent stands"** — every candidate was disqualified on
measured grounds (a reject-shape regression uncovered by the deterministic guard, or the STOP-RULE
FalseAnswered blowup at production scale for AlignScore, the strictest 2b-passer). The bake-off's own
closing follow-on #2 names exactly this campaign: *"A fine-tune/distill verifier challenger — a candidate
purpose-built and calibrated on this product's own real served-answer distribution... rather than a
general-purpose model bake-off-characterized on curated pairs."* So there is no pre-validated "winner" to
default to; picking a base is genuinely new engineering judgement, squarely the kind of routine call this
delegation exists to make without stalling for an operator word. **Binding constraint 1 — the full-lineage
rule applies directly and is not discretionary:** `docs/00-PRODUCT.md` §3 names "any trust-path component
(generator, entailer, reranker, embedder)" — the distilled student verifier IS the entailer's prospective
replacement, so whatever base checkpoint the builder selects must be lineage-clean (no Chinese-origin
model anywhere in ITS backbone or distillation-teacher lineage) before any fine-tuning spend, checked the
same way `D-1`/`D-5` sighted `gemma4:26b` — the checkpoint's own card/technical report, not an assumption
from its name or popularity. `sh scripts/lineage.sh --check` is the census; it does not yet know a
not-yet-resident checkpoint, so this is a builder-lane sighting obligation, not something the census
alone discharges. **Binding constraint 2 — the choice and its grounds are recorded, not lost in a single
context's memory:** the builder documents the selected base architecture and why in
`TODO-24RETR-P21-builder.md` (this campaign's committed working memory per `docs/03-METHOD.md` §6) before
training spend begins, so the next fresh context does not have to reconstruct an unstated choice. This
does **not** require a fresh `gates/` unit for the architecture pick itself — matching `D-25` binding 5's
same logic for the corpus-generation pipeline (ordinary reviewer review of the committed choice suffices)
— and does **not** relax the already-standing requirement, restated by `D-25` binding 5 and unchanged
here, that the eventual swap into `services/entail`/`cmd/scd-entail` needs its own gated unit before it
counts as done.

**Scope note.** This rules the Phase-2 EXECUTION-MECHANISM and architecture questions only. `D-25`'s
training-corpus scope, `D-18`'s instrument requirement, and every earlier P21 ruling stand unchanged.

**Binds:** builder lane — proceed on the tooling gap per whichever operator word lands on the parked
sub-question (3), and select + record a lineage-clean base architecture per sub-question (4) before
training spend, both ahead of the next Phase-2 kick-off attempt. No OPEN-FINDINGS row severity changes; a
delegated pointer note is appended to the `24RETR-P21` row.

**Delegated; reopens at operator word.**

### D-25 — What is the `24RETR-P21` Phase 2 training corpus, and how are (premise, claim) pairs generated at scale? — RULED 2026-09-24 (delegated)

**Verdict: RULE — option 2 adopted (build a new corpus-scale claim-generation pipeline over `corpus-deploy-flat`),
narrowed by five bindings below.** This is the proposer's own tentative recommendation, independently re-weighed
rather than defaulted to.

**Reserved-set / PARK check, done first.** Not named in `ADDENDUM` §2's five items by subject matter — it is not
distribution, not the frozen completion set, not a §3 invariant relaxation, not a constitution amendment, not a
physical/live operator act, not MBOM. It also does not fail the PARK test's second clause: this is a build-phase
engineering judgement (corpus scope + pair-generation method for a training pipeline), not a licence only the
operator can sight or a deployment only he can schedule. Proposer's own option 4 ("ask the operator — 'the whole
corpus' may name a dataset already decided outside the tree") was the live risk of a hidden PARK reason, so it was
checked rather than assumed away: grepped the tree for `corpus-deploy-flat` — it is already the standing "real
corpus" every prior leg of this campaign has run against (`ops/24RETR-P19-evidence/goldrun-v2/README.md` §1,
P20's wall-characterisation, and this same P21 Phase-1's own 120-control input set, all against the identical
path). Nothing in the tree suggests Finding 2's "whole corpus" names anything else. Option 4's premise does not
hold; this rules rather than parks.

**Grounds.**
- No frozen doc specifies a Phase-2 corpus scope or pair-generation method — checked `docs/design/` for a P21
  spec (none exists) and `docs/00` §6's P21 rows (roster and phase gating only, no data-pipeline design). This is
  new build-phase work squarely inside the delegation (`docs/00` §6, 2026-09-19: "the decisions that mattered
  were made by contexts that had not built the thing being judged" — a corpus-scope call is exactly the kind of
  call that delegation exists to make routine, not exceptional).
- **The "30-80k pairs" figure is NOT a ratified target and this ruling does not bind to it.** Traced to source:
  `ops/24RETR-P20-evidence/judge-probe/REVIEWER-ADDENDUM-agreement-analysis.md` Finding 2/3, a chat-lane reviewer
  note dated 2026-09-18. `D-4` (2026-09-19) ratified Finding 2's REFRAME — label precision over wall-cohort
  recall as the Phase-1 off-ramp criterion — but the ratification text (`docs/00` §6, the 2026-09-22 P21 row)
  never adopts a specific pair count; the number is illustrative of the throughput problem Finding 3 raises, not
  a spec. Treating it as a hard target would be ruling on an unratified figure by citation alone.
- Option 1 (the existing wall-characterisation harness) is foreclosed as the proposer measured it: a fixed
  352-row union of two named cohorts, no scale parameter — re-checked, this is not in dispute.
- Option 3 (686-gold `/v1/ask` runs as the pair source) is real premises/claims but, by the proposer's own
  estimate, well short of scale alone; nothing here forbids using it as a supplementary or validation slice, but
  it does not substitute for a corpus-scale generator.

**Five bindings, builder lane, Phase-2 kick-off:**
1. **Corpus scope:** `corpus-deploy-flat` in full — the standing real corpus, not a named subset. Narrowing needs
   a reason not present anywhere in the tree today.
2. **Negative/false arm MUST reuse the existing, already-gated `perturb_classes()`** (`eval/wrongvalue_perturb/perturb.py`,
   confirmed present and non-empty this session) rather than a second, parallel negative-generation codepath. This
   is not a style preference — it is the identical shared-generator discipline `D-22` already ruled for the
   wrong-value control set (widen the ONE shared generator; do not fork it), and a forked negative generator is
   exactly the "two units correct alone, wrong together, gated by neither" seam gap `docs/03` §3 exists to name.
3. **The standing safety invariant — `retrieval_text` never enters a premise — must be enforced BY THE SCRIPT,
   not trusted to caller discipline.** `docs/03` §5: *"verify the artefact, never the name that points at it."*
   The new pipeline should fail loud, not silently, if a premise is ever constructed from `retrieval_text`.
4. **Per-row JSONL persistence (script id, model, premise/claim/chunk ids, verdict) from the FIRST run, not
   retrofitted.** This closes the sub-finding the builder folded into the same filing — this round's 944 live
   `HOLE-1` calls produced labelled pairs with no per-pair record surviving anywhere, the identical limitation
   `REVIEW-r215` had already flagged in `spotcheck_regrade_p21.py` as "worth the builder's consideration... not
   blocking." It has now bitten for real twice; Phase 2's pipeline does not get to be the third.
5. **No `gates/` unit is required for the corpus-generation pipeline itself** — matching the tree's own practice
   for the campaign's other one-off `eval/`/harness scripts (wall-characterisation, `run_spotcheck.py`,
   `spotcheck_regrade_p21.py`), none of which were gated as standalone units; ordinary reviewer review of the
   committed script suffices. **This does NOT touch the already-standing requirement that the eventual distilled
   model swap into `services/entail`/`cmd/scd-entail` needs its own gated unit before it counts as done**
   (`docs/03` §2/§4, "only `gates/` decides done") — restated, not relaxed, and not new.

**Considerations against adopting option 2, stated per the role's own requirement:**
1. This is real, non-trivial new engineering with no existing script to crib from wholesale for the true-claim
   synthesis half — a materially wrong claim-synthesis method could poison Phase-2 training data invisibly, and
   no gate catches that before real wall-clock is spent (the proposer's own numbers: 2.1-5.7 days at this run's
   measured throughput). Weighed: bindings 3-4 above exist for exactly this reason — an enforced safety invariant
   and a persisted per-row record make a bad run diagnosable and salvageable rather than a silent opaque
   aggregate. Binding 5 stays conservative (no unit gate) but nothing here stops the reviewer from spot-checking
   a sample of the FIRST generated batch for label sanity before the builder scales to the full corpus walk —
   the cheap, ordinary mitigation, left to reviewer judgement rather than mandated as a formal gate.
2. Not binding a hard pair-count (grounds, above) risks a builder under- or over-building relative to what Phase
   2 actually needs. Weighed: this session could not measure `corpus-deploy-flat`'s actual chunk count from the
   sandbox (the path sits outside the repo and outside this session's approved reach), so binding a precise
   number would be a guess dressed as a ruling — the exact "an unexecuted swap is a debt, not a default" failure
   `docs/00` §6 warns against. The builder measures real corpus-walk yield and reports it; a material shortfall
   against the illustrative 30-80k figure is data for Phase-2 acceptance to weigh, not grounds to stop or to pad
   the walk artificially to hit an unratified number.

**Scope note.** This rules the TRAINING-corpus question only. The separate, already-standing Phase-2 ledger
requirement — a frozen 134-case eval set (`eval/goldset/verifier/cases.json`) and an adversarial wrong-value set
authored by a context other than the one training the student — is untouched; nothing here substitutes for it.

**Binds:** builder lane, Phase-2 kick-off (next concrete act per the `24RETR-P21` OPEN-FINDINGS row). No
OPEN-FINDINGS row substance or severity changes; a short pointer note is appended to the `24RETR-P21` row so the
next fresh context finds this ruling without re-deriving it.

**Delegated; reopens at operator word.**

### D-24 — This round's finished work (13 staged paths, fully verified) can't be committed by any single lane; how should it land? — PARKED 2026-09-23 (delegated)

**Verdict: PARK** to `AWAITING-OPERATOR.md` (same id), recommending option 1 as the immediate unblock. No
ruling made on option 2, provisionally or otherwise — see below.

**Independently reproduced before ruling, not taken on the filing's word.** This session is a fourth,
independent lane hitting the identical wall the filing reports from three others (builder, auditor, this
round's reviewer): I ran `git reset -q HEAD -- ops/conductor/DECISIONS-LOG.md` myself and it was refused —
`"This command requires approval"` — before `guard-bash.sh` or any repo-level rail even had a chance to run
its own logic. Reading `scripts/hooks/guard-bash.sh` directly confirms this is not that script's doing:
`git reset` is not in `denied()` (only `codesign`/`notarytool`/`launchctl`/`pkill`/`ollama pull|push|rm`/`git
push`) and is not in `HEAD_MOVERS` (`commit`/`cherry-pick`/`revert`/`merge`/`rebase`/`am`/`pull`), so `pre`
never inspects it; and because the target file is already staged (already differs from HEAD before the
command runs), `post`'s `dirty() - before` set is empty after an unstage, so the restore-from-HEAD path
never fires either. The refusal is Claude Code's own permission layer: `.claude/settings.json`'s `allow`
list has `git add *` and `git commit *` but no `git reset*` / `git restore*` pattern, so the command falls
to the default ask-for-approval behaviour, and a non-interactive conductor session has no one to answer it.
This is the exact mechanism `D-7` already named for a different file: *"the harness itself refused the
Write... this is not a rail I or any conductor role can lift, it is Claude Code's own permission layer."*

**Grounds — this fails my prompt's own PARK test on BOTH options, not just option 1.**
- **Option 1** (operator runs the reset interactively) needs the operator's own hand by construction — a
  non-interactive session cannot grant itself interactive approval, and no conductor lane's tool config can
  widen that. Same shape as `D-7`/`D-22` Part B: "ruling it would need... access only the operator has."
- **Option 2** (extend `.claude/settings.json`'s allow-list to cover index-only `git reset`/`git restore
  --staged`, as a standing fix) is not merely blocked by the same wall — it is **categorically not mine to
  rule into being**, for the reason `D-7` already gave verbatim and that I re-derive independently here
  rather than take on citation alone: *"permission grants to a tool are the harness's consent model, not a
  docs/ authorization I can issue by ruling."* Separately, even if I judged option 2 correct on the merits, I
  am mechanically unable to author the change myself — I verified my own standing this session
  (`guard-paths.sh classify` on `docs/00-PRODUCT.md` round-tripped `constitution`, confirming `CONDUCTOR=1`;
  on `ops/conductor/decisions-log.md` round-tripped clean, confirming `CONDUCTOR_ROLE=adjudicator`) and
  `guard-paths.sh`'s own rule for that role is `not full.lower().endswith(".md")` → `"markdown-only"` —
  `.claude/settings.json` is not markdown, so I could not write the diff even as a non-binding illustration
  without the same rail `D-7` hit stopping me too.
- **Option 3** (leave parked) is not a ruling either way — it is simply what happens if the operator does
  not act, and `docs/03` §5's "never stall waiting for a decision — park-and-log genuine forks and continue"
  already covers it: nothing is lost sitting staged (all thirteen paths are independently re-verified,
  per the filing, by three separate lanes against their own reports), and other lanes can keep working other
  units on top of a dirty-but-uncorrupted tree in the meantime, which this session itself is doing by ruling
  the one OPEN item without needing a clean tree to do it.

**Considered against parking, stated because the role requires at least one consideration against it.**
Option 1 is a single, named, zero-risk command (`git reset -q HEAD -- ops/conductor/DECISIONS-LOG.md`,
losslessly reversible via `git add` from the untouched working tree, no content change) — parking a
two-second act can look like the adjudicator declining work it could plausibly needle its way around (e.g.
by writing the reset's *effect* through some other mechanically-permitted path). Weighed: `D-7`'s own
"considered against" paragraph already named and rejected this exact temptation for a different file —
*"papering over it by ruling 'apply it' and hoping the ruling itself performs the write would be exactly the
'an unexecuted swap is a debt, not a default' failure"* — and it applies here without modification: I have
no mechanically-permitted path to the reset's effect (markdown-only bars me from any workaround file, and
the Bash-level command itself is what was just refused, directly, in this same session), so routing it
honestly is the whole of what I can do, not a shortfall from what I should have done.

**Not filed as a fresh OPEN-FINDINGS row.** This is the fourth occurrence of the identical shape in one
round, which is a real signal that the gap will recur every time a reviewer/adjudicator round's staged work
overlaps in one working tree — but originating a new finding is prover/reviewer-lane work, not something
this ruling's scope extends to on its own motion. Naming the pattern here is enough for the next fresh
context (of any lane) to pick it up if the operator's word on option 2 doesn't resolve it structurally.

**Reserved-set check.** Not named in `ADDENDUM` §2's five items by subject matter (it is not distribution,
not the completion set, not a §3 invariant, not a constitution amendment, not a physical act, not MBOM) —
it parks on the PARK test's second clause ("information or access only the operator has"), the same clause
`D-7` and `D-22` Part B parked on, not on reserved-set membership.

**Binds:** nothing further from any lane to close this D-item — it is routed, not deferred pending more
information. `AWAITING-OPERATOR.md` carries the same two options with the same recommendation. This ruling
does not reopen `D-7`, `D-19`, or `D-22`.

**Delegated; reopens at operator word.**

### D-23 — EV7's group-kill gap (`24EVAL-P3`, HIGH): apply the docs/00 prepared-diff now, and how urgently should the builder land the real fix? — RULED 2026-09-23 (delegated)

**Verdict: RULE.** Two sub-questions, and they resolve differently.

**The priority question (the live disagreement between options 1 and 2) is MOOT as filed.** Before this
ruling was written, the builder lane had already landed the real fix same-round, unprompted and not
gated on this D-item (`38e4158d6`, its own commit message: "Not gated on D-23 (open): CONTRACT §9(c)'s
own change-log row says landing the fix is 'follow-on builder-lane work, not gated on this correction' —
D-23 only asks about docs/00 prose timing and priority against other spend, and no other builder-lane
work competed this round"). **Independently re-verified, not taken on the builder's report** (`docs/03`
§4: "the builder's report is not evidence"): I ran `go test -tags gate -v -run TestGEV7
./gates/eval-runner/...` myself and confirmed all four EV7 tests PASS, including the new
`TestGEV7_SurvivesGroupKill` (was RED at `664050863`, now green at `38e4158d6` — `set -m` immediately
before the backgrounding line in `scripts/eval-run.sh`, giving the job its own process group under bash
job control). There is nothing left to sequence — the fix is landed, gated, and green.

**The docs/00 prepared-diff question: RULE — apply it.** This is `D-20`/EV2's exact shape recurring one
row later, and I re-derive the same conclusion independently rather than defer to the precedent by name
alone. I read the live `docs/00-PRODUCT.md` §6 2026-09-23 "SANCTIONED EVAL RUNNER" row myself: it still
claims the runner "runs as its own process so a long eval survives the session watchdog," unqualified —
measured false as a general claim by this same finding (`24EVAL-P3`), the same way `docs/00`'s EV2 row
overclaimed "mechanically impossible" against `D-20`. I read the staged diff at
`ops/conductor/prepared-diffs/D-23-docs00-eval-runner-ev7-correction.md` in full: it narrows the claim to
"survives the starting shell being killed" and appends a dated explanatory row naming the group-kill gap
and citing `CONTRACT.md` §9(c), matching the change-log's own discipline of correcting in place rather
than silently rewriting a dated ruling — the same discipline `D-20`'s landed correction used. `docs/00`
§6's own governing rule (a frozen IMMUTABLE doc that changes only "deliberately, with the reason recorded
in §6") is satisfied by this diff's shape, not violated by it.

Option 3 (decline the correction as immaterial) is REJECTED, for the reason `D-20` already gave and that
reasoning is not weaker here: a frozen doc every fresh conductor context reads as ground truth asserting a
measured-false mechanical guarantee is a worse defect than the CONTRACT's own honest, narrower prose
(`CONTRACT.md` §9(b) already names "not a process group" as its scope) — leaving the broader claim live
in `docs/00` would let a future context trust the runner to survive a kill shape it did not, at the time
of reading, actually survive.

**Considered against adopting the correction now, stated because the role requires at least one
consideration against it.** The underlying property the diff corrects is now, in fact, TRUE again — the
builder's `set -m` fix means the runner DOES survive a group-kill as of `38e4158d6`, so one could argue
the original docs/00 prose is no longer false and needs no correction, only a note that a fix landed.
**Weighed:** this conflates the CLAIM with the CURRENT STATE. The diff corrects what the row asserted the
mechanism was ("runs as its own process") — that assertion was false when it was written (the runner used
a bare `sh -c '...' &`, no `setsid`/`disown`/double-fork, exactly as `CONTRACT.md` §9(c)'s own change-log
row states) and the change-log's own discipline is to record what was true and why it changed, not to
retroactively make an inaccurate historical claim accurate by pointing at a later fix. The correction and
the fix are two different acts — `D-20` kept them separate for EV2 (correct the prose now, track the
predicate as separate optional work) and this ruling keeps the same separation for EV7, just with the fix
arriving unusually fast. The corrected §6 row's new text is written to be true regardless of the fix's
timing ("does NOT by itself survive a whole-process-group kill" is what `CONTRACT.md` §9(b)/(c) actually
gate before-and-after this ruling), so applying it costs nothing and is not stale.

**Reserved-set check.** Applying the diff is mechanically denied to me (`docs/00-PRODUCT.md` is a
constitution doc, `ADDENDUM` §2 item 4) — confirmed this session via `guard-paths.sh classify` (the
`docs/00-PRODUCT.md` probe round-tripped `constitution`; the `ops/conductor/decisions-log.md` probe
round-tripped clean, confirming adjudicator standing per the `D-20`/`D-21` verification pattern). I do not
add a separate `AWAITING-OPERATOR.md` row for it: a census of that file shows it is used for questions
needing an operator DECISION, not for diffs already decided and merely waiting on the operator's exclusive
write access — `D-20`'s identically-shaped EV2 diff has no `AWAITING-OPERATOR.md` entry either, only its
DECISIONS-LOG ruling and an `OPEN-FINDINGS.md` row naming it, and that is the precedent this ruling
follows rather than deviating from.

**Binds:**
1. No lane owes further action to justify the docs/00 diff — it is ready for the operator to apply, at
   word, same as `D-20`'s still-outstanding EV2 half.
2. `24EVAL-P3` stays **OPEN** in `OPEN-FINDINGS.md` (delegated note added by me, this ruling): the gate is
   now green but green tests are not acceptance (`docs/03` §4 item 4 — the reviewer's mutant pass against
   the new `set -m` mechanism has not yet run). That mutant pass is ordinary reviewer-lane follow-on work,
   not a fresh D-item, unless it surfaces a new judgment call.
3. This ruling does not reopen `D-20` or `D-22`.

**Delegated; reopens at operator word.**

### D-22 — `HOLE-1` needs the sandbox disabled (or the run performed outside this session) to rebuild `corpus-p19-copy.db`; given `24RETR-P22`, is that still the right next spend? — RULED 2026-09-23 (delegated)

**Verdict: SPLIT — RULE the sequencing question directly; PARK the sandbox-access question to
`AWAITING-OPERATOR.md` under the same id.** This D-item bundled two questions that fail my prompt's
three-way test differently, and mirrors D-15's precedent (rule the part that is build-phase judgment,
route the part that needs operator scope through its own channel) rather than forcing one verdict onto
both.

**Part A — RULED: widen the shared `perturb()` negative-generator (option 3's first half) now, ahead of
any live-pipeline spend, reviewer lane, gate-first.** This part needs no information only the operator
has and touches no reserved-set item (ADDENDUM §2): it is ordinary "does the exam measure the property it
claims to" reviewer-lane work, squarely inside `docs/03-METHOD.md` §3's mutant rule and `docs/04-
ANTIPATTERNS.md`'s rule 2 ("a gate must observe the effect, not a proxy for it"). `24RETR-P22`, independently
measured by the auditor, is exactly that shape: `perturb()`'s three branches are byte-identical across
`build_spotcheck_sample.py` and all five `judge_probe*.py` variants, and the accepted 0%-false-accept
result is drawn 100% from two of its three branches (year-increment, section-increment) — the sample
never exercised a decrease, an entity/name swap, or a non-numeric wrong value, so Finding 2's generic
"≤2% false-accept on wrong-value negatives" wording is being cleared against a far narrower instrument
than it reads. Running the SAME generator through the SAME sandbox-blocked live pipeline (the `HOLE-1`
rebuild) would spend a ~78-minute real pipeline run buying more statistical power on the same two
branches, not the qualitative coverage the criterion implies — the identical "narrow instrument passes
because nothing broader was tried" shape `[[reviewer-r138-the-arc-that-decertified-its-own-exam]]` and
pass 166 already named on this project ("vary a count, not a word/position/mark/case" — here, vary the
*shape* of wrongness, not just re-sample the one shape already tried). **Considered against:** this adds
a round to an already-long campaign, and if the operator judges the two untested branches immaterial to
the ≤2% bound, this ordering costs a cycle for no measured benefit. Weighed: the cost of widening the
generator is one reviewer-lane gate-first round with no sandbox dependency, run in PARALLEL with Part B
below (D-22 does not block on D-22) — the operator loses no calendar time waiting on this half, and running
the live pipeline twice (narrow now, broad later) is strictly worse than once, broad. **Binds:** reviewer
lane — extend `perturb()` (or the harness that calls it) with a decrease branch and at least one
non-numeric substitution class, gate-first with a recorded RED mutant per unit (`docs/03` §3), and state
in the gate's own CONTRACT which wrong-value classes Finding 2's "≤2%" bound is measured over, so the
next reader does not have to re-derive `24RETR-P22`'s own finding to know the instrument's scope. This
does not reopen or narrow `D-18` — the 120-control instrument (now on the widened generator) is still
the bound next action for Finding 2 leg (a); this only changes what that instrument runs.

**Part B — PARKED to `AWAITING-OPERATOR.md` (D-22): the sandbox exception / operator-run request for
the actual `corpus-p19-copy.db` rebuild (options 1/2).** This is the same shape as `D-7`: not a §3/
reserved-set question by subject matter, but "ruling it would need access only the operator has" — the
filing states, and I have no tooling to contradict, that this session's Bash tool is sandboxed to the
repo root, that no conductor-lane tool config can grant itself a wider scope, and that the rebuild needs
a long-lived `scd` process and real corpus paths outside the repo tree for a real ~78-minute live
pipeline run. Whether to grant a scoped sandbox exception (option 2) or run the pipeline outside any
conductor session (option 1) is a call about the operator's own tooling and time, not a `docs/`
interpretation — I have no grounds to prefer one over the other beyond the proposer's own reasoning, so
I pass both forward rather than picking on their behalf. **Recommendation carried to
`AWAITING-OPERATOR.md`:** option 1, sequenced AFTER Part A's widened generator lands, so the live run is
paid once against the broadened instrument rather than twice.

**Option 4 (waive Finding 2 leg (a) on the spot-check's own 50-pair negative arm) — NOT adopted, and not
reopening `D-18`.** `D-18` independently re-derived, from a from-scratch adjudicator context that never
saw the compromised draft, that the spot-check's own negative arm does NOT satisfy leg (a) and that Phase
1 stays open until the 120-control instrument runs or an explicit operator waiver is separately ruled.
The proposer here does not ask for a waiver — it names option 4 only to decline it — and I see no new fact
in this filing that revisits `D-18`'s merits (a `24RETR-P22`-widened generator, if anything, argues the
120-control leg is MORE necessary, not less, since it is the only instrument being made to test the
broader wrong-value space). A reversal of `D-18` needs its own named reason (`docs/03` §5 discipline: this
ledger does not silently re-litigate a ruling two rounds old); this filing supplies none, so `D-18` stands
unchanged.

**Delegated; reopens at operator word.**

### D-21 — `CONDUCTOR_ROLE` does not propagate to Agent-tool-spawned subagents; how should role-scoped conductor writes be executed from an interactive, non-`conduct.sh`-spawned session? — RULED 2026-09-23 (delegated)

**Verdict: RULE — option (1) adopted, the proposer's recommendation, independently re-weighed, and
executed directly.** `ops/CONDUCTOR-RUNBOOK.md`'s "Interactive use without the driver" section is amended
in place (this ruling) to state plainly that Agent-tool subagent delegation is **not** a substitute for a
true `conduct.sh`-spawned process when the task needs a specific `CONDUCTOR_ROLE` that `guard-paths.sh`
mechanically enforces — such writes wait for a real driver-spawned session or the operator. Option (2)
(teach `guard-paths.sh` or "the harness" to derive role from Agent-tool `subagent_type`) is **rejected
outright**, not merely deprioritized. Option (3) (leave undocumented) is rejected as the status quo that
produced this D-item.

**I verified the mechanism before ruling, not only the filing's account of it.** This session itself is a
`PROMPT-DECIDE.md` adjudicator context, invoked directly (not via an Agent-tool subagent spawned from
inside another role's session). Before writing anything, I probed `scripts/hooks/guard-paths.sh classify`
twice: a `docs/00-PRODUCT.md` path round-tripped `constitution` (confirms `CONDUCTOR=1` is set and the
hook is live), and a `ops/conductor/decisions-log.md` path round-tripped clean (confirms `CONDUCTOR_ROLE`
resolves to `adjudicator` for this process). This independently confirms the finding's own diagnosis: a
correctly-labelled role write works today when the role is set on the actual top-level process — the
defect is specific to the Agent-tool subagent path, exactly as D-21 states, and this session is the
counter-example proving option (1)'s "wait for a real driver-spawned session" is not a hypothetical
escape hatch but the thing that just worked.

**Grounds for rejecting option (2), reasoned past the proposer's "separately-scoped follow-on work"
framing.**
1. `subagent_type` is a string the CALLING session supplies when it invokes the Agent tool — it is a
   declaration of intent by the very context whose independence the rail exists to check, not a
   runtime-verified identity distinct from that context. Trusting it as a role source would let a
   `reviewer`-role session spawn an Agent-tool subagent typed `adjudicator` and have `guard-paths.sh` grant
   it `decisions-log.md` write access on the caller's own say-so — this is not a hardening of `D-19`'s
   rail, it is the exact bypass `D-19`'s grounds (1) named as the founding incident of this whole method
   (`docs/03` §2: the builder that created `gate/` — singular — "including the gate verifying that the
   builder cannot write gates"; `git log -- gates/` reported clean). A self-asserted persona label
   satisfying a separation-of-powers gate is the disease this project's whole gate-mutant discipline exists
   to cure, not a variant worth building.
2. Today's mechanism **fails closed** — the measured defect is that a legitimately-adjudicator-typed
   subagent gets BLOCKED from a write it should be allowed to make (an availability cost, paid twice, both
   times caught and safely routed around via staging). Option (2) would make the mechanism **fail open** on
   a caller-supplied label instead — trading a safe, inconvenient failure mode for an unsafe, convenient
   one. `docs/00` §3's shape (an unattended appliance that can destroy its own data on a misread signal is
   worse than capture) generalizes here: a rail that can be widened by a mistaken or adversarial signal is
   worse than one that occasionally makes a legitimate actor wait.
3. The "or the harness" half of option (2) is, on inspection, not a unit any lane in this repo could gate
   first and prove with a mutant: `guard-paths.sh` is a file in this tree, but how the Claude Code Agent
   tool propagates environment to a spawned subagent is host-application behaviour outside this
   repository's write surface. `docs/03` §3's mutant rule requires an implementation to exist before its
   gate is proven red-then-green; there is no implementation this delegation can author for that half of
   option (2), which makes "file it as builder/reviewer follow-on work" an instruction with no actual next
   step, not a genuine deferral.

**Considered against adopting option (1), stated because the role requires at least one consideration
against it.** Requiring a true `conduct.sh`-spawned process (or the operator) for every role-scoped write
is a real, ongoing convenience cost: it forecloses using Agent-tool subagents to divide role-scoped work
within a single interactive session, which is otherwise a natural and fast way to work. Weighed: the cost
is bounded to the narrow set of writes `guard-paths.sh` actually gates by role today
(`docs/00-04`, `ops/conductor/decisions-log.md`, and `gates/**` for builder/prover) — ordinary
investigation, drafting, and non-role-gated file work inside a subagent is untouched by this ruling, and
this session's own successful, direct probe-then-write shows the correct path is neither slow nor
operator-dependent when a fresh top-level adjudicator context is actually spawned per `PROMPT-DECIDE.md`,
which is what `conduct.sh` already does every cycle. The inconvenience this ruling accepts is real but
narrower than it first appears, and it is the same trade `D-19` already made deliberately for this exact
file one ruling earlier in this log.

**Reserved-set check.** Neither option touches a `docs/00` §3 invariant, a constitution doc's content
(the runbook is not in `guard-paths.sh`'s `CONSTITUTION` set), distribution/notarization, a physical
operator act, or MBOM sign-off. Documenting an existing mechanical limitation, and declining to build a
mechanism that would weaken a just-landed separation-of-powers rail, is squarely inside this delegation.

**Binds:** `ops/CONDUCTOR-RUNBOOK.md`'s "Interactive use without the driver" section is corrected in place
by this ruling (done, not deferred) to state the limitation and the workaround (a real `conduct.sh`-spawned
process, or the operator, for any `guard-paths.sh` role-scoped write). No lane owes further action to close
this D-item. Option (2) is not filed as follow-on work for any lane — it is rejected, not deferred; if the
interactive-delegation convenience is ever judged worth pursuing again, it needs a fresh D-item proposing a
mechanism that does not trust a caller-supplied `subagent_type` as an identity claim, which is a materially
different proposal than what was filed here. This ruling does not reopen `D-19` or `D-20`, and does not
by itself close `24EVAL-P2` or `24CONF-P23` (`D-20`'s landing above, in this same commit, addresses their
"D-20 not yet landed" leg; both still name the separate, outstanding operator-applied-prepared-diff
condition, unaffected by this ruling).

**Delegated; reopens at operator word.**

### D-20 — `24EVAL-P2`: EV2 proves "committed," not "committed by someone other than the actor now grading it" — what does the sanctioned runner actually owe the P21 pin's evidentiary-independence claim? — RULED 2026-09-23 (delegated)

**Verdict: RULE — option 3 adopted** (the proposer's own recommendation, independently re-weighed, not
defaulted to). Two separable actions, both bound today:

1. **Overclaim correction — reviewer lane acts NOW, directly.** `gates/eval-runner/CONTRACT.md` §3 and
   `docs/design/eval-runner.md` are reviewer-owned files, not constitution docs and not `gates/**`-write-
   denied to the reviewer role (`scripts/hooks/guard-paths.sh`'s `gates` deny only fires for `builder`/
   `prover`). The reviewer lane corrects both from "mechanically impossible" to the true, narrower claim —
   EV2 proves the input set was committed at HEAD before grading; it does NOT prove the committing actor or
   session differs from the grading one — same-turn as this ruling, no further D-item needed.
2. **`docs/00-PRODUCT.md` §6's 2026-09-23 row — prepared-diff, operator-applied.** Constitution doc,
   mechanically denied to every conductor role including this one. Staged at
   `ops/conductor/prepared-diffs/D-20-docs00-eval-runner-ev2-correction.md`: amends the row's overclaimed
   clause in place and appends a new, dated explanatory row per the change-log's own discipline (a frozen
   ruling is corrected on the record, not silently rewritten).

**Independently verified, not taken on the proposer's framing alone.**
- Read `gates/eval-runner/CONTRACT.md` §3 myself: it states the check is byte-identity between the
  working tree and `git show HEAD:<input_set>`, and separately asserts "a context that just wrote or
  edited the input set cannot also grade it... which this context alone cannot silently skip" — the second
  clause is not entailed by the mechanism the same paragraph just described. The gap is real, not a
  misreading.
- Read `docs/00-PRODUCT.md`'s 2026-09-23 row myself (line 139 at time of ruling): it says "making the
  24CONF-P21 self-verification breach mechanically impossible, not merely forbidden" — confirmed present,
  confirmed the same overclaim, confirmed IMMUTABLE/frozen per docs/00's own header rule ("this wins until
  changed here, deliberately").
- Ran `git log --format='%an <%ae>' -10` myself: every recent commit across every conductor role is
  authored as the identical git identity (`kawasaki-drifter <kendo.nagasaki.presents@gmail.com>`) — this
  independently confirms the finding's second-candidate premise, that a naive committer-identity predicate
  would reject nothing today and would be theatre if landed without first giving roles distinguishable
  identities.
- Read `gates/eval-runner/g_ev2_committed_test.go`'s cited control and confirmed the CONTRACT's own
  positive-control test commits and grades inside one uninterrupted Go test function — the accepted
  "clears the check" example is the same shape as the breach the property claims to foreclose.

**Why option 3, not 1 or 2 alone.** Option 1 (land a commit-age-gap predicate) is worth having but does not
by itself make "mechanically impossible" true — a session that simply waits out a fixed threshold still
defeats it, so shipping option 1 alone while leaving the frozen doc's absolute claim standing would still
leave a live overclaim. Option 2 alone (correct the wording everywhere, do not build the predicate) is
cheap, ships same-turn, and is independently the right documentation fix regardless of whether a bounded
mechanical improvement ever lands — so it should not wait on a builder cycle. Option 3 sequences them
correctly: fix the false claim now (urgent — a frozen IMMUTABLE doc asserting a measured-false mechanical
guarantee is a worse defect than the CONTRACT's prose, because every fresh conductor context reads
`docs/00` as ground truth), and track the bounded mechanical improvement as separate, ordinary reviewer/
builder work that must describe its own real bound honestly (a commit-age gap, not restored actor
independence) rather than re-inheriting the retired absolute language.

**Considered against this ruling, stated because the role requires at least one consideration against
adopting it.** Correcting the language could read as "loosening" a claim the P21 pin's plan leaned on for
its next two steps' evidentiary independence (re-deriving the D-18 spot-check "via the runner, a different
context"; the 120-control run; Phase 2). Weighed: the mechanism itself is unchanged by this ruling — EV2
still bars the literal `24CONF-P21` uncommitted single-pass shape, which is real and was never false: what
changes is only the DOCUMENTED claim, brought down to what was actually built. The pin's actual safeguard
for actor/session independence was always the PROCEDURAL rule already in force — "adversarial wrong-value
set authored by a separate context," ADDENDUM §4, phase 4 — not EV2's mechanism; this ruling makes that
explicit rather than removing a protection that existed only in prose. Continuing to rely on undocumented-
as-mechanical procedural discipline while the frozen doc claims a stronger mechanical guarantee is the
riskier state, not the corrected one.

**Binds (reviewer lane):**
1. Edit `gates/eval-runner/CONTRACT.md` §3 and `docs/design/eval-runner.md` directly, today: replace the
   "mechanically impossible... this context alone cannot silently skip" framing with the true, narrower
   claim (grading requires a prior, separately-observable commit; does not itself verify actor/session
   independence). No new D-item required for this half.
2. The `ops/conductor/prepared-diffs/D-20-docs00-eval-runner-ev2-correction.md` diff is ready for the
   operator; reviewer lane does not apply it (constitution doc, mechanically denied) and does not need to
   re-derive it.
3. The bounded commit-age-gap predicate (option 1's mechanism) is OPTIONAL, ordinary follow-on work, not
   required to close this D-item — if pursued, it ships as a stated bound ("raises the bar past one atomic
   pass," never re-claiming actor independence) and is its own gate-first unit under the P21 pin's existing
   queue discipline (HIGH-first, ADDENDUM §4).
4. `24EVAL-P2` (OPEN-FINDINGS, HIGH, prover pass 194) closes on landing bind 1 + the operator applying the
   prepared-diff; until the prepared-diff lands, the finding stays open with this ruling as its recorded
   disposition (reviewer's half done does not fully close a finding whose blast radius named the frozen doc
   specifically).

**Scope:** rules D-20 only. Does not reopen D-18 or D-19. Does not itself land any edit to `gates/**` (out
of this role's write scope) or to `docs/00-PRODUCT.md` (prepared-diff only, applied by the operator).
Predecessor rulings: D-19 (adjacent, unrelated file). `delegated`; reopens at operator word.

### D-19 — No mechanical rail restricts *ruling a pending D-item into `DECISIONS-LOG.md`* to the adjudicator role — should one be added, and what should it look like? — RULED 2026-09-23 (delegated)

**Verdict: RULE — option (2) adopted.** `ops/conductor/decisions-log.md` becomes adjudicator-write-only,
mechanically, in `scripts/hooks/guard-paths.sh` — the same deny-by-path mechanism already gating
`docs/00-04`, extended with one more entry that is role-scoped (deny every conductor role EXCEPT
`adjudicator`) rather than role-blind (the constitution set denies all conductor roles equally; this one
needs an allow-list of exactly one). Bound to the **reviewer lane** — the adjudicator is itself mechanically
`markdown-only` by the same hook and could write this change, but `guard-paths.sh` is a `.sh` file, so an
adjudicator session editing it would need `CONDUCTOR_OVERRIDE` to even test the change, which is the
operator's own bypass and not this role's to invoke; the reviewer lane already owns this exact shape of
work (`D-6`, `fe0dc60ee`, "rails do not yet protect their own files," and `656e262a0` both touched
`guard-paths.sh` under delegation).

**Grounds.**
1. `docs/03` §2's own history is the precedent for treating "do NOT rule on it yourself" as unsafe left as
   prompt-discipline alone: the first version of the builder/gates separation said only "the builder does
   not modify the gate," protected by convention, and within eleven minutes the builder created `gate/` —
   singular — and authored gates there, "including the gate verifying that the builder cannot write gates."
   `git log -- gates/` reported clean; **"the rule was green over its own defeat."** `24CONF-P21` is the
   identical shape one layer up in this pipeline's own adjudication rail: `ADDENDUM.md` §1's "Do NOT rule on
   it yourself" is prose, a builder-role session wrote a fully-formed adjudicator ruling anyway, and the only
   reason it did not stand as fact is that an auditor pass happened to run before it was committed — timing,
   not design. The lesson `docs/03` draws from its own founding incident is not "watch more carefully," it is
   "protect the path." That lesson generalizes past `gates/` to this rail.
2. A census of every commit that has ever touched `ops/conductor/decisions-log.md` (`git log --oneline`, 15
   commits) shows the file's content is, without exception, ruling-shaped: `### D-<n> — ... RULED/PARKED ...
   (delegated)` blocks, plus two commits (`fe0dc60ee`, `21955173e`) that *land* previously-produced
   adjudicator content in a batched commit after a stalled round — a git-commit act outside `guard-paths.sh`'s
   scope (it hooks `Write`/`Edit`/`MultiEdit`/`NotebookEdit`, not `git commit`), not a case of another lane's
   live session authoring non-ruling content into the file. Option 2's own stated precondition ("confirm no
   other legitimate lane currently writes... for a non-ruling reason") is therefore satisfied: there is no
   existing legitimate use this closes off.
3. Option 1 (pattern-match "this diff hunk is a ruling") adds a content-classification problem the census in
   (2) shows is unneeded — there is no non-ruling content in this file's history to distinguish FROM. Building
   a classifier for a distinction the file has never actually needed is complexity the finding does not call
   for; `docs/04`'s antipatterns are about names/proxies asserting more than they verify, and a pattern-match
   heuristic over diff content is a weaker, gameable proxy for "who wrote this" compared to a path-level ACL
   the hook already enforces reliably elsewhere.
4. Option 3 (no new rail, lean on auditor cadence) is the control that `24CONF-P21` itself is the measured
   failure of: the finding's own text notes the compromised draft sat uncommitted "specifically so the next
   context does not commit it as fact," i.e., the safety came from timing luck, not from anything the cadence
   guarantees. A cold audit pass is valuable as a second layer (docs/00 §6's own design), but this finding is
   direct evidence it is not sufficient as the ONLY layer for a separation the method already treats as
   load-bearing.

**Considered against this ruling, stated because the role requires at least one consideration against
adopting it.** Option 2 is coarser than option 1: it forecloses ANY future legitimate non-ruling edit to
`ops/conductor/decisions-log.md` by a non-adjudicator role — a reviewer fixing a stray typo in an old ruling's
prose, for instance, would now need to file a D-item and wait for the next adjudicator pass rather than just
fixing it. Weighed: the census in ground (2) shows this cost has never actually been paid in this file's
history — every past edit by a non-adjudicator identity was a batched *landing* of already-adjudicator-authored
content (outside the hook's scope entirely, per ground 2), not a live non-ruling edit the new rail would have
blocked. The single incident this file has actually produced (`24CONF-P21`) is precisely the failure mode
option 2 closes. A rail that trades an unused flexibility for closing a measured, already-occurred breach is
the trade `docs/03` §2 recommends.

**Binds:** the reviewer lane owes a gate-first unit adding the `decisions-log` deny case to
`scripts/hooks/guard-paths.sh`'s `reason()` (role-scoped like `markdown-only`, but an allow-list of one:
`adjudicator`), with a mutant proving the case fires (a non-adjudicator role's `Write`/`Edit` targeting
`ops/conductor/decisions-log.md`, any casing/`..`/symlink variant per the file's own resolve() contract, must
BLOCK; an adjudicator-role write to the same path must still pass). Smoke-test against the two batched-landing
commits' shape too — confirm a `git commit` bundling a pre-written ruling file is unaffected, since the hook
never sees `git commit`, only the live `Write`/`Edit` calls that produced each file. `delegated`; reopens at
operator word.

### D-18 — Does the spot-check's own 50-pair negative arm satisfy Finding-2's "≤2% false-accept on constructed negatives" leg, or does that leg require the 120-control instrument (`HOLE-1`-blocked) before `24RETR-P21` Phase 1 clears on the clean pair? — RULED 2026-09-23 (delegated)

**Provenance note, stated up front because it is unusual and the record should not hide it.** A prior
working-tree draft of this exact ruling was written by a **builder-role** session (not spawned under
`PROMPT-DECIDE.md`) and signed "Adjudicator note 2026-09-23" — a breach of `ADDENDUM.md` §1 ("Do NOT rule
on it yourself... Proposer never equals decider"), independently caught and filed as `24CONF-P21` (HIGH)
in `AUDIT-CONFORM-2026-09-23.md` and independently confirmed by `REVIEW-r207-P21-D18-compromised-no-
reviewer-action.md`. Per that finding's own instruction, `D-18` is treated here as **still genuinely
unruled** — this ruling is derived fresh, from the tree, under this session's own authority as a
`PROMPT-DECIDE.md` adjudicator context that has not seen the compromised draft's author's session. Where
this ruling's substance lands on the same conclusion as the discarded draft, that is because the
underlying evidence independently supports it, not because the draft's conclusion was inherited — see
grounds below, re-derived against the source documents (`REVIEWER-ADDENDUM-agreement-analysis.md`,
`OPEN-FINDINGS.md`'s `24RETR-P21` row, `TODO-24RETR-P21-builder.md`, commit `e35ac3ad0`), not against the
draft's characterisation of them. The prior draft text is discarded in full and does not appear below by
reference or reuse of its prose.

**Verdict: RULE — option (2) adopted.** The 50-pair constructed-negatives arm inside the human-spot-check
does **not**, on its own, close Finding 2's leg (a) ("≤2% false-accept on constructed negatives") for the
clean `gpt-oss:20b` + `gemma4:26b` pair. `24RETR-P21` Phase 1 stays **OPEN** on leg (a) until either the
120-control wrong-value instrument is re-run on the clean pair (blocked on `HOLE-1`, the missing
`corpus-p19-copy.db`) or the operator explicitly waives the smaller sample for this pair. Phase 2
(distillation) does **not** start on the strength of Item 1 alone.

**Grounds, read directly from source, not from either party's summary of it.**
1. `REVIEWER-ADDENDUM-agreement-analysis.md:19-24` (Finding 2, the criterion's origin) states the reframed
   bar as "≤2% false-accept on constructed negatives, ≥95% accuracy on a human-spot-checked 100-pair
   sample" — two clauses, phrased back to back but not declared interchangeable, and the same document's
   own table separates a 120-row `control-wrong-value` cohort (0/120 agreement-filtered false-accept) from
   the spot-check sample entirely; the addendum that COINED the criterion never treats a spot-check
   negative arm as its measuring instrument.
2. `OPEN-FINDINGS.md`'s `24RETR-P21` row (r202 text, unedited by anything downstream) names the 120-control
   result specifically — "0%-false-accept-on-120-controls result does not carry over to the new pair — it
   must be re-earned, not assumed" — written before the spot-check's 50-pair negative arm existed as a
   candidate substitute, so it cannot be read as already having considered and accepted one.
3. The operator's own unblock commit message (`e35ac3ad0`, 2026-09-22, read directly via `git show`) states
   this cycle's work as re-validating "the two already-frozen Phase-1 instruments" — plural — matching
   `TODO-24RETR-P21-builder.md`'s own priority list, which lists them as two distinct, separately-tracked
   items: Item 1 (spot-check, marked DONE) and Item 2 (120-control, marked BLOCKED on HOLE-1, unchanged).
   The builder's own TODO file, written by the interested party and still the most current account of the
   state, does not itself claim Item 2 is satisfied by Item 1 — it records Item 2 as separately open.
4. Substantively, the two instruments test different things: the 120-control set (`judge_probe2/3_chat.py`)
   is purpose-built to catch a verifier accepting a claim against a **substituted numeric value** over a
   real premise (`REPORT-24RETR-P20-builder.md`'s own finding: a 20% wrong-value false-accept rate on the
   zero-shot judge, the exact failure the campaign exists to close), while the spot-check's 50-pair negative
   arm was built primarily to support leg (b)'s human-verified-accuracy number and was not constructed to
   specifically probe the wrong-value shape. A 0/50 result on a differently-constructed sample is evidence
   of *general* false-accept discipline, not evidence that the wrong-value failure mode specifically has
   been re-measured on the clean pair. Treating a smaller, incidentally-available, differently-shaped sample
   as standing in for a purpose-built, by-name-committed instrument — without first checking whether its
   negatives are even wrong-value-shaped — is the same substitution risk `docs/03` §5 names for a gate
   narrowed to pass sooner ("the shipped default is what's tested... a test that injects the missing piece
   is not a gate"), applied here to an evidentiary instrument rather than a mutant or a gate.

**Considered against this ruling, stated because the role requires at least one consideration against
adopting it:**
1. *0/50 at 0.0% is real and independently re-derived* — `REVIEW-r206-P21-mechanical-verify.md` re-ran
   `analyse_spotcheck.py` against the raw JSONL and reproduced the digits byte-for-byte, so this is not a
   report claim taken on faith. Weighed: true, and this ruling does not question the measurement's honesty
   or rigor, only whether it is the specific measurement Finding 2's leg (a) and the operator's own framing
   named. A rigorous measurement of the wrong thing does not become the right measurement by being rigorous.
2. *Sample-size framing: n=50 with 0 failures is, in one narrow statistical sense, not obviously weaker
   than a hypothetical n=120 that has not run.* Weighed: this treats the two arms as varying only in N on
   an otherwise-identical construction, which grounds item 4 above shows is not the case — they are
   differently constructed for different sub-shapes of false-accept, so N alone is not the axis that
   matters here.
3. *Requiring the 120-control re-run means requiring `HOLE-1`'s ~78-minute-or-heavier P19 pipeline rebuild
   before Phase 1 can close*, which is real cost and real delay to a campaign the operator explicitly
   pinned ahead of all other work this cycle. Weighed: true, and worth naming plainly — but Phase 1's own
   stated purpose in the campaign ledger is teacher-configuration validation BEFORE committing to an
   expensive multi-phase distillation run (`ADDENDUM` §4: "teacher validation... off-ramp if no material
   beat"), and discovering a wrong-value gap only after Phase 2 has already trained on the teacher's labels
   is a strictly worse place to find it. The delay this ruling imposes is exactly the cost the phase gate
   was designed to spend here rather than later.

**Reserved-set check.** Neither option collides with `ADDENDUM` §2. This ruling changes no `docs/00` §3
invariant, touches no constitution doc, authorizes no distribution/notarization/physical act, and is not an
MBOM sign-off. Whether authorizing the `corpus-p19-copy.db` rebuild (a P19 `goldrun-v2` re-run) is itself a
reserved-set act was independently checked against the actual scripts (`ops/24RETR-P19-evidence/goldrun-v2/
run-pipeline.sh`, `run-after-only.sh`): it launches the project's own `scd` binary against the real
`/v1/provision/ingest` path over the local corpus checkout, on this box, over the network the box already
has during development — the same shape of heavy, on-box, non-distributing pipeline run the builder lane
already executed unilaterally for the P19 and P20 dockets without prior adjudicator authorization. It
leaves nothing the box, touches no frozen v1.0 completion-set item, and needs no operator physical
presence. That is ordinary (if heavy) builder-lane engineering work, not a park-to-`AWAITING-OPERATOR.md`
item.

**Binds:** **Builder lane** — `24RETR-P21` Phase 1 is not declared cleared on leg (a) for the clean pair.
Next concrete action: rebuild `/private/tmp/p19-measure/corpus-p19-copy.db` via a P19 `goldrun-v2` re-run
(`run-pipeline.sh`, or `run-after-only.sh` if the before-arm baseline is still valid), then re-run the
120-control wrong-value instrument (`ops/24RETR-P20-evidence/judge-probe/judge_probe2_chat.py` /
`judge_probe3_chat.py`) against the clean `gpt-oss:20b`+`gemma4:26b` pair using the same frozen thresholds.
This is ordinary builder engineering, not a fresh D-item, unless the re-run itself surfaces a new judgment
call. Phase 2 (distillation) does not start until leg (a) is re-earned this way, or a future D-item records
an explicit operator waiver accepting the smaller sample for this pair — this ruling does not grant that
waiver; it declines to grant it absent a clearer operator statement than Finding 2's general text supplies.
**Reviewer lane:** no gate owed this round — the reviewer's next touch on this campaign is re-deriving
whatever the 120-control re-run produces, the same mechanical-check discipline `REVIEW-r206` already used
for Item 1.

**Delegated; reopens at operator word.**

### D-17 — `24CONF-P6`: delete the 7 zero-caller `a03Ledger` rows, or keep them behind a fresh D-item? — RULED 2026-09-22 (delegated)

**Verdict: RULE — REJECT option (1), the proposer's recommendation. ADOPT a scoped version of option (2):
keep all seven rows; the reviewer lane corrects the misattributed citation in
`gates/antipattern/g_a03_ledger_test.go` (every occurrence naming `docs/04` #11/#12 as the source of the
"ahead-of-consumer export, recorded governance decision" carve-out) to the file's own already-correct
attribution — this is the ledger's OWN governance-precedes-consumer convention (`24HOME-P1`), which the same
file's header already names correctly at line 21. No `a03Ledger` row is deleted by this ruling.**

**Grounds, verified against the tree, not the proposer's characterisation of it:**
1. **`docs/04` #11/#12 read in full, twice.** #11: *"CI: fail on any exported symbol whose only callers are
   `_test.go`. Required init args, no defaulted hooks — make it a compile error."* #12: *"Same check as
   #11."* Neither sentence, nor anything else in the 81-line frozen file, contains an exception, carve-out,
   or "recorded governance decision" clause. The finding's factual premise is correct on direct inspection —
   this is not the proposer's inference, it is what the document says.
2. **The gate file's own header already knows the true source.** Line 21 of the same file: *"it is the
   governance-precedes-consumer ledger (`24HOME-P1`)"* — correct. The wrong attribution to `docs/04` #11/#12
   recurs at lines 92, 180, and 215 — and, unattributed but same shape, at line 118 (the `ExtractEntityWords`
   row, added 2026-09-13, predating `8383dd504`). So the citation error is a STANDING property of this file,
   not something the seven disputed rows introduced — confirming the proposer's own aside ("the misattribution
   predates this pass"). Deleting only the seven newest rows would leave the identical wrong citation standing
   at four other sites in the same file, including on rows nobody is proposing to touch (`ChunkBacksClaim`,
   `WholeChunkBacksClaim`, `RerankAndTrim`, `ChunkMentionsAllEntities`, `ExtractEntityWords`,
   `QuestionRelevanceScoreTruncated` all invoke the same "ahead of its consumer" framing). An incomplete fix
   that only removes the newest arrivals is arbitrary relative to the actual defect.
3. **The seven rows are not uniform, and option (1) treats them as if they were.** Six (`ChunkBacksClaimWithFallback`
   and siblings) are genuinely superseded, dead, and gate-independent — real candidates for the builder to
   delete the underlying CODE (not just the ledger row) as ordinary hygiene, at its own initiative, any time;
   nothing in this ruling blocks that, and if it happens the ledger discharges those rows via the mechanism the
   gate's own header already specifies ("A REMOVED entry is good news... and it STILL reds," reviewer re-freezes
   with a reason). The seventh, `PremisesCertified`, is a different shape entirely: it is *deliberately* ahead
   of its own unbuilt consumer (D1), says so in its own doc comment ("NOT WIRED INTO ANY SERVING PATH... this is
   the mechanical half of its acceptance boundary, built first"), and names its revival condition (D1 landing) —
   exactly what `docs/03` §5 asks a deferral to do. This is the SAME pattern already used, and never deleted, for
   `ChunkBacksClaim`/`WholeChunkBacksClaim` earlier in the identical ledger. Deleting `PremisesCertified` to
   close a LOW-severity citation nit would destroy real, intentional, governance-recorded forward-built product
   work — the finding itself grades the underlying facts as undisputed ("all seven are genuinely zero-caller...
   today... only which rule licenses recording that instead of failing on it"), so a code-deletion remedy is
   mismatched to a citation-only defect.

**Considered against this ruling, in favour of the recommendation (option 1), stated per the role's own
requirement:**
1. `docs/03` §5 treats comments as non-evidence precisely so a mis-grounded justification cannot rescue
   something that shouldn't be there, and the ledger's own header explicitly warns *"Do not edit this list to
   make a sweep quiet."* One reading: once a citation propping up an admission is shown false, the honest move
   is to remove what it was propping up, not relabel the prop. **Weighed:** that warning targets REMOVING
   entries to hide a lost caller (the `24SPILL-P21` shape the header itself measures — a regression erased from
   view). Here the direction is reversed and the practice being cited isn't actually resting on `docs/04` for
   its legitimacy — "track a genuine ahead-of-consumer or superseded zero-caller export with a named reason, in
   a permanently-red ledger built for exactly that" is the ledger's OWN invention (`24HOME-P1`, r60), already
   exercised repeatedly and never previously reversed. Correcting the citation doesn't rescue an otherwise
   indefensible admission; it names the rule that was already doing the work correctly.
2. Blanket deletion is procedurally simpler for the reviewer than distinguishing six rows from one, and the
   finding is LOW severity, which might argue for the cheapest close. **Weighed:** cheapest-to-execute is not
   the standard; a functional code deletion is a disproportionate remedy for a documentation-citation defect,
   and "simpler" here specifically means destroying `PremisesCertified` — a unit built ahead of D1 on operator
   DIRECTIVE — as an unintended side effect of fixing four lines of commentary.

**Binds:** reviewer lane, in `gates/antipattern/g_a03_ledger_test.go` — correct every occurrence citing
`docs/04` #11/#12 as the source of the "ahead-of-consumer / recorded governance decision" carve-out (lines 92,
180, 215; and the `ExtractEntityWords` row at ~118 if its phrasing makes the same implicit claim) to attribute
it instead to the ledger's own governance-precedes-consumer convention, matching line 21's existing, correct
wording (`24HOME-P1`). No row of `a03Ledger` is deleted by this ruling. Deletion of the six genuinely-superseded
wrapper functions' underlying code remains ordinary builder discretion, unblocked and unmandated by this ruling;
`PremisesCertified` is not to be deleted on the strength of `24CONF-P6` — its ahead-of-consumer status is
independently governed (D4/D1 instrument, `ops/PHASE-D-ONE-PAGERS-2026-09-17.md`) and stands until D1 gives it
a production caller or that governance is separately revisited. `OPEN-FINDINGS.md`'s `24CONF-P6` row is updated
by me (delegated) to reflect this ruling.

**Delegated; reopens at operator word.**

### D-16 — Who owns the delegated OPEN-FINDINGS Status-closure step as standing work, and should the file's own "the reviewer must not edit this file" line be corrected to match? — RULED 2026-09-21 (delegated)

**Verdict: RULE — option (1), the proposer's recommendation, adopted, and executed directly rather than
merely bound to a lane.** `OPEN-FINDINGS.md`'s rules section (lines 9-18) is amended in place: the
2026-07-23 "Dave sets `Status`; the reviewer must not edit this file" line is replaced with the 2026-07-28
delegation's actual terms (reviewer-lane closure, independently re-verified, labelled `delegated`,
reopenable at operator word, trust-scope/irreversible-act rows still surfaced to the operator first) —
done, this ruling, not deferred to a future reviewer pass.

**Grounds.** `OPEN-FINDINGS.md` is not one of the four constitution docs (`docs/00/02/03/04`) reserved to
operator-pen-only under `docs/00` §6 / `ADDENDUM` §2 item 4, and `guard-paths.sh`'s CONSTITUTION set (per
`D-10`'s own verification of it) does not include it — so amending its text is not a reserved-set act and
needs no prepared-diff/operator-apply cycle. `docs/00` §6's 2026-07-28 row already settled the substantive
question (who may close a row, and how it must be labelled); what was missing was `OPEN-FINDINGS.md` itself
saying so, since lane-readers consult THIS file's own header mid-task, not `docs/00` §6 — which is exactly
why the stale sentence caused real drift three times (`24CONF-P1` surviving three conformance passes;
`24GROUND-P39`/`REVIEW-r186` disclosing the identical block a second way) despite the delegation having
been operator-ruled five weeks earlier. My own role's standing instruction — *"If a ruling changes what the
ledger says about a finding, update the OPEN-FINDINGS row Status yourself, marked delegated — that lane was
already delegated 2026-07-28"* — extends naturally from a single row's `Status` cell to the file's own
governing rule about that cell: both are the same delegated-editing authority over the same non-reserved
file, and leaving the rule text wrong is the mechanism, not merely a symptom, of the recurring finding.

**Considered against ruling (1), stated per the role's own requirement:**
1. *An adjudicator fixing the reviewer's own operating document, rather than binding the reviewer lane to
   fix it, blurs proposer-never-equals-decider* — the concern has real shape elsewhere in this pipeline
   (`docs/03` §1's step-1/step-3 boundary). Weighed: this is not a design judgment call about how the
   reviewer should work — the proposer (`24CONF-P18`) and the frozen `docs/00` §6 text both already state
   the exact replacement language; there is no discretion being exercised that a reviewer round would
   exercise differently. It is a transcription of an already-ruled fact into the one document that failed
   to carry it, the same class of act as updating a `Status` cell, which my prompt already authorizes
   directly.
2. *Leaving the file's original wording as an unedited "historical record" and layering the correction
   elsewhere (option 2) costs nothing and preserves provenance* — weighed and rejected on the evidence, not
   in principle: option 2 IS what has been in effect since 2026-07-28 (the delegation already exists, in
   `docs/00` §6, "elsewhere" from `OPEN-FINDINGS.md`'s point of view) and it demonstrably failed to prevent
   drift three times because the lane doing row-by-row work reads this file's header, not the product
   doc's change log, while mid-task. A fourth deferral on the theory that a future pass will remember an
   unwritten exception to a written rule repeats the exact mechanism this finding names.
3. *Auditor-lane closure (option 3) is cheapest-per-pass since the auditor already surfaces the drift* —
   weighed and rejected: `PROMPT-AUDIT.md`'s own charter is find-never-fix ("no rulings, and no fixes...
   never close your own finding") — assigning a closure act to that lane is a direct charter conflict, not
   a scheduling convenience, and would blur the cold-independence property the auditor exists to hold.

**Binds:** `OPEN-FINDINGS.md`'s rules section now states the 2026-07-28 delegation directly (edited this
ruling, above); no further reviewer- or auditor-lane action is owed to make the text match the substance.
The MEASURED-example callouts under the old rule are preserved and a third callout appended recording why
the rule itself was corrected, so the file's own history of getting this wrong (twice) is not erased by
the fix. This ruling amends `OPEN-FINDINGS.md`'s rules section only — no findings-table row is edited by
it, and `24CONF-P1`/`24GROUND-P39`'s own already-closed rows stand as closed by the prior rounds that
closed them.

**Delegated; reopens at operator word.**

### D-15 — Does L5.7 (the unified shell) authorize additive, read-only backend wire fields, or does exposing them need a separate unit? — RULED 2026-09-21 (delegated)

**Verdict: RULE — option (2) adopted, AGAINST the proposer's recommendation (option 1).** `gates/L5.7/`
keeps P2/P7/P8/P9's undeclared backend fields (`H-L57-1`) as a named hole, out of this unit's scope. No
gate is authored against an invented wire shape for `/v1/status`'s custody/network/mission/digest/
tripwire fields, `/v1/roster`'s `digest`/`lineage` columns, `/v1/library`'s `category`/`ingested`/
`attestation` columns, or the provision verbs' per-step attestation + dark-state readback.

**Grounds (from the tree, not from convenience):**
- `docs/02-DELIVERABLES.md` D-L5, the L5.7 row itself (frozen, I do not edit it): **"Re-presents, does not
  re-decide: L5.1–L5.5's behaviours and gates stand."** L5.1 owns the chrome/health-dot state P2 wants
  extended; L5.3 owns Library (P7); L5.4 owns "the model roster + origin policy, read-only... **no field
  override — decided**" (P8) — already frozen before L5.7 existed. L5.7's own deliverable-table mandate
  is that these surfaces are UNCHANGED under it, not that they are reopened for additive growth because a
  new consumer would like more from them.
- `docs/07-APP-API.md` §3 — the operator-committed wire-contract spec that resolved hole H2 under the
  express principle its own header states, **"the reviewer and builder are forbidden from inventing the
  product API"** — already pins these exact routes: `/v1/status` is **"Unchanged. Unchanged; the floor
  gate G-L5a already guards it."** `/v1/roster`'s response is the closed five-field list `{name,
  capability, tier, origin, resident}`, explicitly **"No field override — read-only by contract (`docs/02`
  §D-L5)"** — citing the same D-L5 clause above. `/v1/library`'s field growth is not left open-ended: the
  document explicitly ties `source`/`last_refreshed` to a **named future unit** ("provisioning stamps at
  ingest (Phase 4)"), not to whichever later unit next wants a field. Where docs/07 anticipated growth, it
  named the trigger in advance; L5.7 is not that named trigger for any of the three read routes.
- The operator's 2026-09-21 word on L5.7 ("I like the canvas, let's go with it") approves
  `docs/design/L5.7-unified-shell.md`'s own stated artifact — **"the visual reference is locked... the
  reviewer builds the exam to it"** (the design doc's own header). That is a sign-off on layout/colour/
  badges, not a rerun of the four-question, individually-rationaled decision process `docs/07` §7 gave H2
  before the reviewer was allowed to gate a single route. Treating a mockup approval as also authorizing
  wire-shape invention collapses two different kinds of operator act this project has, until now, kept
  deliberately distinct.

**Considerations FOR option 1, weighed (stated per the role's own requirement, since the proposer's
recommendation is being rejected):**
1. *The fields are genuinely additive, read-only, and never touch a VERB's grounding/routing/provisioning
   decision* — true, and the least risky flavor of API growth if authorized. Weighed: "additive" is not
   "authorized." `docs/07` exists precisely because the reviewer/builder are not the deciding body for
   wire shape even for changes that look obviously safe in isolation — H2's own four questions (transport
   auth, streaming, compute/provision scope, client conformance) could each have been argued "obviously"
   resolvable by the builder, and the project chose a dedicated operator-decision document instead.
2. *Blocking stalls the operator's own stated head-of-queue priority (Q-L5.7)* — true, but this ruling
   does not stall the unit: the reviewer already correctly isolated `H-L57-1` as a hole distinct from
   P1–P11's other, gateable properties (`gates/L5.7/CONTRACT.md` §1); `G-L57-a/b/c/d/e` and every
   client-only LIVE hole proceed untouched. Only the four sub-properties' backend-dependent halves wait.
3. *`docs/07` itself is not eternally frozen — it names its own future growth (Library's Phase 4 roadmap)*
   — true, and this is exactly why the ruling names the correct channel (a docs/07 amendment or a fresh
   docs/09-style addendum, staged as a prepared diff for operator commit) rather than declaring the wire
   contract untouchable. The channel exists; L5.7's design-canvas approval is not it.

**Binds:**
- `gates/L5.7/CONTRACT.md`'s existing disposition of `H-L57-1` stands as filed: P2's rail/strip backend
  state, P7's Library table `category`/`ingested`/`attestation` columns, P8's roster `digest`/`lineage`
  columns, and P9's per-step attestation + persisted dark-state readback are OUT OF SCOPE for `gates/L5.7`.
  The reviewer does not author gates against a shape for them; nothing already written (`G-L57-a` through
  `-e`) is reopened or affected — this ruling is additive scope-narrowing, not a reversal of accepted work.
- The shell ships P2/P7/P8/P9 with those specific sub-elements absent or visibly placeholder rather than
  backed (the proposer's own option-2 text) — not a regression against L5.7's acceptance bar, which is
  P1–P11's other checkable properties plus the operator's dogfood sign-off (`docs/design/L5.7-unified-
  shell.md`'s Acceptance section).
- **Route the wire-contract question through the same channel H2 used.** Reviewer lane (whenever it next
  has L5.7 time, no urgency this ruling imposes beyond ordinary queue order) stages a prepared diff under
  `ops/conductor/prepared-diffs/` — a `docs/07` §3 amendment or a fresh `docs/09`-style addendum — naming
  the EXACT minimal field set measured in `H-L57-1` (P2: custody, network/dark state, mission id; P7:
  category, ingested date, attestation; P8: digest, lineage; P9: per-step attestation + a dark-state
  readback) and nothing wider, written for the operator to commit exactly as `docs/07` itself was. File
  the need as its own row (or fold into a filed `H-L57-1` finding) in `OPEN-FINDINGS.md` so it is
  trackable and does not silently vanish once L5.7's other properties go green — do not let "the operator
  approved the canvas" stand in for that document; the canvas approval is not a wire-contract sign-off.

**Delegated; reopens at operator word.**

### D-14 — `gates/grounding-scope-baseline`'s accepted fix (`SBL-1`) satisfies its own contract but breaks two already-accepted units' own live consistency checks — how should the reviewer discharge `CONTRACT.md` §2's non-mechanical remedy? — RULED 2026-09-21 (delegated)

**Verdict: RULE — option (1), the proposer's recommendation, adopted.** Extend `SBL-1`'s baseline/exceptional-
condition discriminator to the fronted-adjunct mechanism, so all surface forms of the same underlying fact
(trailing, fronted+comma, fronted+no-comma) reach the same verdict — restoring `gates/grounding-frame-
position`'s `FPS-1` and `gates/grounding-frame-punctuation`'s `FPP-1` by construction rather than by carving
an exception into either frozen unit's own structural check.

**I verified the mechanism directly before ruling, not only from the filing.** Read live and ran both frozen
units at HEAD (`9bd7992b3`): `TestGroundingFramePosition`/`GFPSb` and `TestGroundingFramePunctuation`/`GFPPb`,
`/GFPPc` all FAIL, exactly as filed — `b1T_trailing_shipped`, `b1N`, and `c5` are now live-ADMITTED against
pinned `backs: false`. Read `api/grounding/support.go` to find why the asymmetry exists rather than assuming
the filing's account: `dropsScopeAdjunct` (which `SBL-1` modified, per its own §0) handles an adjunct
**"wherever in the sentence that adjunct sits"** — its own doc comment — so it alone covers both the trailing
site (`b1T`/`c5`) and the fronted-**no-comma** site (`b1N`, since `dropsFrontedAdjunct` early-exits with no
comma present). The fronted-**with-comma** site (`b1F`/`b1C`) instead runs through `dropsFrontedAdjunct`, a
wholly separate function with **no baseline/exceptional discriminator of any kind** — it drops any fronted,
comma-bounded segment unconditionally once none of its tokens survive into the claim. `SBL-1` therefore did
not fail to generalize by oversight of degree; it modified one of two independent gatekeepers guarding the
identical semantic question, and the second was never touched.

**Grounds.** `docs/00-PRODUCT.md` §2 (ANSWER) and the shipped-corpus non-laundering property both units were
built to enforce do not distinguish framings of one fact by which gatekeeper function happens to run — an
answer's grounding cannot honestly depend on whether the source document's author used a comma or fronted the
clause. More directly: `FPS-1`/`FPP-1` are not merely relevant precedent, they are **already-accepted, already
-mutant-proven, currently-live invariants** stating exactly this ("the verdict is a property of the material
dropped, not of where it sat"; "the verdict is closed under punctuation English leaves optional") — and
`assertPairsAgree`/the frozen census in both units are RED right now *because* those invariants are being
violated by the current tree state. Option (1) is not new generosity beyond what was asked; it is compliance
with two invariants this project has already frozen and mutant-certified, applied to a class (`SBL-1`) whose
own correctness this round's ruling (D-13) already established. `docs/03` §5 — *"a gate must observe the
effect, not a proxy for it — and the reviewer's mechanism is not exempt"* — argues directly against option (3)
below: weakening `assertPairsAgree` to tolerate this specific asymmetry would blunt the exact mechanism that
is currently doing its job, to accommodate a fix that has not yet been made consistent with what it is being
asked to tolerate.

**Considered against ruling (1), stated per the role's own requirement:**
1. This is real, unscoped work beyond what D-13 bound (D-13 named condition (6)/`dropsScopeAdjunct` only;
   `dropsFrontedAdjunct` is a distinct function D-13 never mentioned), and it is not yet measured whether
   extending the discriminator there is safe — whether `dropsFrontedAdjunct`'s own control shapes (the
   canonical exceptional-condition fronted-with-comma cases) would tolerate the same carve-out the way
   `G-SBL-b`/`-c` tolerated it for the trailing site. Weighed: not a reason to decline the direction, only a
   reason to bind it to the ordinary gate-first/mutant discipline rather than treat it as already proven —
   see Binds, below. The alternative (declining to extend it) does not avoid this risk, it just defers ever
   measuring it while two frozen units sit red.
2. Option (1) is real, unscoped work and per `docs/03` §2 a builder/reviewer should not start unscoped work
   without a ruling — but that is the reason THIS is a D-item, not a reason to prefer a narrower option once
   ruled. The proposer's own default (leave `b1T`/`c5`/`b1N` red and named until ruled) is superseded by this
   ruling, not evidence against it.
3. Reversing course later (if `dropsFrontedAdjunct`'s own control rows do not tolerate the carve-out) costs a
   round. Weighed: the same cost attaches to any of the four options — this is inherent to the class of
   question, not particular to (1), and `docs/03`'s mutant rule exists precisely to surface that outcome
   cheaply, before acceptance, rather than let it ship silently.

**Why not (2), (3), or (4):**
- **(2)** (narrow `SBL-1` back so it stops firing on the trailing/fronted-no-comma site for this shipped
  sentence) directly reverses D-13's own ruling with no new grounds beyond the fact that the fix generalizes
  further than one site — the filing itself calls this "in tension with D-13's whole point; likely wrong,"
  and I agree: nothing measured here bears on whether `SBL-1`'s property is correct, only on whether it has
  yet been applied everywhere it should be.
- **(3)** (re-record `b1T`/`c5`/`b1N` and widen `assertPairsAgree` in both frozen units with a named, pinned
  exemption) treats the two units' own structural invariant as an obstacle to route around rather than a
  correctly-firing signal. It is the shape `D-12`'s ruling already declined one round earlier for a sibling
  collision (reaching from one unit's fix into a *different*, already-accepted unit's frozen mechanism) and
  the same shape `docs/04`'s antipattern #10 names directly: the reviewer's own verification mechanism is not
  exempt from being trusted when it goes red for a real reason. It would also leave the underlying inconsistency
  (three surface forms of one fact admitted, one refused) live in the product, merely un-instrumented.
- **(4)** (defer to wiring the NLI entailment specialist, D-12's option (b), and leave the asymmetry as a named
  residual) does not have a dated remediation — D-12 already records that path as "queued behind operator input
  regardless of how [it] rules... not actionable this arc." Leaving two already-accepted, mutant-proven,
  currently-frozen gates red against an undated dependency is not the "named remediation" `docs/03` §5 requires
  of a red gate when a bounded, actionable, same-round fix (extending `SBL-1`'s own already-ruled-correct
  distinction to its sibling function) is available now. `ADDENDUM` §4's logic — an actionable fix outranks a
  lower-priority or blocked one — extends to this choice even though both candidates here address the same
  finding: the bounded one goes first.

**Binds:** **Reviewer lane** — extend `SBL-1`'s baseline/reference-condition-vs-exceptional-condition
discriminator into `dropsFrontedAdjunct` (or refactor both call sites onto one shared discriminator — reviewer's
implementation choice, no arm below may name the function), gate-first: new arms (own unit or an amendment to
`gates/grounding-scope-baseline`, reviewer's call, same "new unit vs. amend" judgment already used for `SUP-2`)
covering the SAME two differentials `G-SBL-a`/`-b` already established — baseline-qualifier admits vs.
exceptional-qualifier refuses — but instantiated at the fronted+comma site, with fresh fixture rows (not
byte-identical to any frozen row in `gates/grounding-frame-position`/`-punctuation`) and a control arm
confirming the canonical exceptional-condition fronted-with-comma refusals still hold. No acceptance without a
recorded mutant making the new discriminator fail (`docs/03` §3). Until this lands, `b1T_trailing_shipped`,
`b1N`, and `c5` stay **honestly RED, named, in the frozen units exactly as they are today** — that is the
disclosed, in-progress remediation state this ruling directs, not a defect to paper over. `gates/grounding-
scope-baseline` (`G-SBL`) is **not** reopened or unaccepted by this ruling; its own three arms are satisfied
and this is additive scope on top of it, not a reversal. `gates/grounding-frame-position` and `gates/
grounding-frame-punctuation`'s frozen tables are **not** edited by this ruling — only their own already-
accepted `assertPairsAgree`/census checks are expected to go green again once the fronted-site discriminator
lands, with no change to any pinned row's reasoning. `24CONF-P15`'s open structural question (should the
`gates/grounding-*` family join `just tripwire`'s deterministic subset, or gain a standing cross-unit re-run
rule) is unaffected by this ruling and stays open on its own terms — this ruling resolves the one live
instance, not the seam-visibility gap that let it recur twice. `24GROUND-P36` is not closed or reasoned about
by this ruling — whether the live 9/9 grounding failure now clears is a fact for the prover/reviewer to
re-measure once the fronted-site fix lands, not asserted here.

**Delegated; reopens at operator word.**

### D-13 — post-`SUP-2` residual: is `24GROUND-P36`'s live refusal now a correct fail-safe, or does it still need fix (b)? — RULED 2026-09-21 (delegated)

**Verdict: RULE — option (2), NOT the proposer's recommendation.** `24GROUND-P36`'s post-`SUP-2` residual
(claim *"The nominal pressure of the primary coolant loop is 47.3 bar."* refused by condition (6),
`dropsScopeAdjunct`/`24GROUND-P16`, against chunk *"...operates at a nominal pressure of 47.3 bar under
standard load."*) is **NOT** closed as diagnosed-and-resolved. It stays **OPEN**, reassigned from PROVER
lane to **REVIEWER lane** (diagnosis is done — `24GROUND-P37`/`D-12` finished it; what remains is gate
authorship, which `docs/03` §2 reserves to the reviewer). The reviewer authors a fresh, gate-first, mutant-
proven unit testing whether condition (6) should distinguish a trailing **baseline/reference-condition**
qualifier attached to a value already flagged **nominal/rated/typical** ("a nominal pressure of X **under
standard load**") from condition (6)'s own canonical shape, a trailing **exceptional/deviant-condition**
qualifier on an otherwise-unqualified value ("the pump delivers 300 L/min **under sustained thermal
load**", `gates/grounding-frame-position` `a1T`/`r1`). `b1T_trailing_shipped` and every other row in
`gates/grounding-frame-position` stay **exactly as accepted, untouched** — this does not reopen that unit;
it asks whether a NARROWER sibling class exists that condition (6) should carve out, the same relationship
`SUP-2` had to condition (3).

**I verified the proposer's central factual premise before weighing it, and it does not hold up.** Option
1's recommendation rests on: *"nothing this diagnosis measured shows [condition (6)] reaching an INcorrect
verdict, only an inconvenient one."* That comparison was never actually run. I read the real fixture corpus
(`gates/L1.3/fixtures/grounding-corpus/coolant-spec.txt`) and `gates/grounding-frame-position/CONTRACT.md`'s
own worked example side by side. They are not the same shape. **"Under standard load" qualifies what makes
a value *nominal* — it is the reference condition the word "nominal" already denotes, not a competing
alternative regime the corpus ever gives a different figure for** (the corpus's only other pressure figure
is a DIFFERENT loop's, 31.0 bar for the secondary loop — never the primary loop under any load other than
standard). **"Under sustained thermal load" names a stress condition plausibly changing a flow rate away
from its normal value** — the shape condition (6) was built and accepted against (`24GROUND-P16`,
`gates/grounding-frame-position` CONTRACT §4, `a1T`/`r1`, an authored fixture, not drawn from a real
provisioned corpus). Treating "the baseline condition that defines a nominal spec value" and "an
exceptional condition that may alter a value" as the one class, without ever measuring whether they behave
alike, is exactly the un-run comparison `docs/03` §3's mutant rule exists to force before trusting a
green (here, a refusal) as correct rather than merely unexamined.

**Grounds.** `docs/00-PRODUCT.md` §2 (ANSWER): *"get an answer grounded in the onboard corpus, cited to the
source... Never a fabricated source, never a silent guess"* — a box that refuses a plain factual question
100% of the time, every cycle, when the corpus states the fact in the exact form technical specifications
ordinarily use ("nominal X under standard/normal/rated condition"), is not the refusal this sentence
describes protecting against; it is the ANSWER verb's core promise failing on the single highest-priority
open item in the tree (D-11). `docs/03` §5: *"prove each new gate bites on a real violation before trusting
its green"* — condition (6)'s green-as-applied-here has never been checked against this specific sub-shape;
it was checked (accepted, `REVIEW-r128`, `gates/grounding-frame-position` change log #2) against the
exceptional-condition shape only. `docs/03` §3: *"a gate is not accepted until a recorded mutant makes it
fail"* — no mutant in `gates/grounding-frame-position` or `gates/grounding-support` has ever exercised a
nominal-value-plus-baseline-qualifier fixture; the class has no substitution point in either unit's
authoring rule, the same absence-of-coverage shape `24GROUND-P38` (prover pass 185, this same round) just
found one level over in `grounding-support`'s own fixture set. `docs/04`'s antipattern #10 — *"the reviewer's
mechanism is not exempt"* — is the standing instruction not to accept a frozen unit's verdict as
self-evidently correct on a new shape merely because the unit is accepted and frozen on shapes it was
actually tested against.

**Considered against ruling (2), stated per the role's own requirement — the case FOR adopting the
proposer's (1):**
1. Chasing "the same fixture pair yet again" risks `docs/04`'s catalogued failure — a gate that learns from
   one instance, not a class — after three rounds on this exact sentence (`P9`→`P23`→`P16`→`P37` all touch
   this corpus). Weighed: option (2) does not ask the reviewer to re-litigate the ONE pinned row; it asks
   for a fresh unit sampling the CLASS with freshly-generated fixture rows (per the standing law *"GENERATE
   GROUP MEMBERS, NEVER AUTHOR THEM"*, `03-METHOD.md`'s own seam/mutant discipline) — nominal-value-plus-
   baseline-qualifier instances distinct from `b1T_trailing_shipped`'s own sentence, exactly the shape `SUP-2`
   used against condition (3). The frozen row itself is not touched.
2. This is the fourth consecutive round narrowing this same axis (frame-position → grounding-support →
   now a further grounding-frame-position sibling); reviewer bandwidth is finite and `ADDENDUM` §4 says
   threads don't outrank findings. Weighed: this is not a new finding competing for priority against other
   HIGH work — it is the SAME `24GROUND-P36` finding D-11 already ranked the single highest-priority item
   in the tree, still open, still 100%-reproducing on the shipped default; deferring it to routine-queue
   priority under a "diagnosed, no further code owed" label would be the finding closing on paperwork,
   not evidence, while the field-observable behaviour (the box cannot answer this class of question) is
   unchanged.
3. Option 1 is the reviewer's own considered recommendation, filed with a specific, reasoned defence
   (D-13's own text: *"the mechanism reading is the strongest evidence available"*), and reversing a
   proposer's recommendation on the adjudicator's own linguistic reading of "standard load" risks
   substituting my judgment for measurement — the same overreach `docs/03` §1's step-1/step-3 boundary
   warns against for a *reviewer* reading an implementation early. Weighed: I am not authoring the fix or
   deciding the semantic question myself — I looked only at what is already in the tree (the shipped
   fixture corpus, the accepted CONTRACT's own worked examples) to check whether the proposer's *premise*
   (no measured evidence of an incorrect verdict) was true, found it had never actually been measured, and
   am ruling that the measurement happens next, by the reviewer, gate-first — not asserting the answer.

**Why not (1) or (3), briefly:** (1) is foreclosed by the above — its load-bearing premise is unmeasured,
and closing a HIGH, top-priority, 100%-live finding on an unmeasured premise is exactly what `docs/03` §4
(*"the builder's report is not evidence"*, generalizing: an assertion is not evidence) exists to prevent,
one level up from where it usually bites. (3) (defer to `BUILD-QUEUE` Q0 U4/U5, the NLI specialist) is not
adopted as the near-term answer because it is the proposer's own filing that it "stays queued behind
operator input regardless of how D-13 rules... not actionable this arc" — it remains the eventual, larger
fix and is not in tension with ruling (2) now; a narrow lexical-veto carve-out is cheap, bounded reviewer
work available today, while U4 waits on an operator model-choice decision with no date attached.

**Binds:** **Reviewer lane** — author a fresh gate-first CONTRACT (new unit or an amendment to
`gates/grounding-frame-position`, reviewer's choice of home, same "new unit vs. amend" judgment call
`gates/grounding-support`'s own CONTRACT made for the sibling case) testing the nominal-value/baseline-
condition-qualifier class against condition (6), with **at least 2-3 freshly-generated fixture rows on
each side** (baseline-qualifier admits vs. exceptional-qualifier refuses) so the class is sampled, not one
sentence re-read — no mutant, no acceptance, until a recorded mutant makes the new discriminator fail
(`docs/03` §3). `b1T_trailing_shipped` and the rest of `gates/grounding-frame-position`'s frozen rows are
**not reopened or edited** by this ruling. **Prover lane:** no further diagnosis owed on `24GROUND-P36`
itself — `24GROUND-P37` already supplied it; the prover's next top-priority pass should move to whatever
the severity ordering (`ADDENDUM` §4) names next (the fresh `24GROUND-P38`, filed this same round, or the
reviewer's new unit once it exists). `24GROUND-P36`'s `OPEN-FINDINGS` row is updated by this ruling (below)
to reassign it from PROVER to REVIEWER lane and record this ruling's directive; it is **not** closed.

**Delegated; reopens at operator word.**

### D-12 — `gates/grounding-support`'s new `G-SUP-i`/`G-SUP-j` (SUP-2, `24GROUND-P37`) collide with `gates/grounding-frame-position`'s already-accepted `b1T_trailing_shipped` row — RULED 2026-09-21 (delegated)

**Verdict: RULE — option (1), the proposer's recommendation, adopted, plus one required correction to
`CONTRACT.md`'s own prose and one binding consequence the proposer's three options did not surface.** Trim
the trailing scope-adjunct clause ("under standard load" / "under full load") from the `G-SUP-i`/`G-SUP-j`
fixture chunks in `gates/grounding-support/g_sup_a_lexical_overlap_is_not_a_support_relation_test.go`
(currently `...operates at a nominal pressure of 47.3 bar under standard load.` /
`...runs at a rated output of 500 kW under full load.`) so they end at the value, isolating `SUP-2`'s own
property (a genitive/PP attribute-noun alternation that preserves truth, condition (3)) from condition (6)'s
unrelated, already-frozen property (refusing a claim that drops a trailing scope-limiting adjunct,
`24GROUND-P16`).

**I verified the collision directly, not only from the builder's report.** `b1T_trailing_shipped`
(`gates/grounding-frame-position/g_fps_a_..._test.go:137-144`) freezes `backs: false` for chunk *"The primary
coolant loop operates at a nominal pressure of 47.3 bar under standard load."* against a claim dropping the
trailing clause — byte-identical to `G-SUP-i`'s chunk
(`gates/grounding-support/g_sup_a_..._test.go:127`). Condition (6) is not a hypothetical confound; it is the
same accepted mechanism, on the same chunk, firing for the reason it was built to fire.

**Grounds.** `docs/03` §5 — *"a gate must observe the effect, not a proxy for it"* — argues for isolating the
fixture: a fixture that goes RED for a reason outside its own `CONTRACT`'s stated property is testing its own
confound, not `SUP-2`. `docs/04`'s generalising rule #2 says the same thing from the failure side. `docs/03`
§2's unit-ownership boundary (*"a gate written first cannot be shaped around the implementation"*) argues
against option 2: reaching from `gates/grounding-support`'s `CONTRACT` into condition (6) would let one
unit's authoring reshape a DIFFERENT, already-accepted unit's frozen floor — the reviewer-shaped-around-
implementation failure one level up, between units instead of within one. This is build-phase gate-design
judgement, not a §3 invariant and not the reserved set — the class `ADDENDUM` §1 exists for, same as
`D-8`/`D-9`.

**Considered against adopting (1), stated per the role's own requirement:**
1. The trimmed fixture is no longer the byte-identical live `24GROUND-P36` string — a real cost, conceded by
   the builder. Weighed: `G-SUP-j`'s own stated purpose (a different attribute/entity, same shape) already
   establishes this unit tests the CLASS, not the one measured instance, so losing byte-identity to the live
   string does not weaken what `SUP-2` itself claims to verify.
2. Trimming could read as the exam quietly narrowing itself to dodge an inconvenient RED, close to the shape
   `docs/04`'s catalogue warns about. Weighed: it does not narrow `SUP-2`'s own property — condition (3)'s
   discriminator is still tested on both its shapes (`G-SUP-i`/`j` admit, `G-SUP-k` refuse) — it removes a
   SECOND, unrelated property riding along by accident of using a verbatim corpus sentence. The distinction
   holds only because condition (6) is independently, already gated and frozen elsewhere; if it were not,
   trimming would be exactly the dodge to avoid.
3. **The load-bearing one, not among the proposer's three options.** Adopting (1) closes
   `gates/grounding-support` green but does **NOT** close `24GROUND-P36`. The live claim `gpt-oss:20b`
   actually emits (*"The nominal pressure of the primary coolant loop is 47.3 bar."*) drops the same "under
   standard load" clause the real corpus sentence carries — so even after condition (3)'s discriminator ships,
   condition (6) will refuse the live claim exactly as it refuses `b1T_trailing_shipped`, for the same
   accepted reason. This is not a new defect — `b1T_trailing_shipped`'s own recorded rationale (*"a pressure
   figure valid only under standard load is served `measured` as the loop's pressure"*) is `docs/00`'s own
   non-laundering property applied correctly — but it means `SUP-2`'s fix, however it lands, resolves the
   diagnosed OVER-REFUSAL shape (`24GROUND-P37`) without resolving the live symptom (`24GROUND-P36`) it was
   filed to diagnose. Option 2 could only change this by ALSO reopening `grounding-frame-position`'s frozen,
   accepted row — a strictly bigger, separately-forked decision this D-item does not ask and I am not
   deciding here.

**Why not (2) or (3), briefly:** (2) is foreclosed by the same scope discipline `D-9`/`D-6` use between
mechanisms — reaching into a frozen sibling unit's owned property from this `CONTRACT` risks flipping an
already-accepted, mutant-certified row with no coordinated re-mutation plan, and no proposer has laid out
that fork with options for a decider to weigh. (3) stalls a real, regression-free, already-committed fix
(`admitsBlockRelocation`, `support.go`) against a confound outside its own `CONTRACT`'s scope — `docs/03`
§5's *"never stall waiting for a decision"* argues against leaving it red when a clean, scoped fix is
available now.

**Binds:**
- **Reviewer lane** (these files are reviewer-owned and uncommitted at ruling time — the builder made no
  `gates/` edit, per `docs/03` §2): trim the trailing clause from `G-SUP-i`'s and `G-SUP-j`'s chunk strings
  (`g_sup_a_..._test.go` ~lines 127-128, 136-137); correct `CONTRACT.md` §6's row description for `G-SUP-i`
  (currently states *"the exact `24GROUND-P36`/`24GROUND-P37` live pair"* — no longer literally true
  post-trim; restate as a close variant isolated from condition (6)'s unrelated property); re-run
  `gates/grounding-support` to confirm `G-SUP-i`/`G-SUP-j` go GREEN, then complete §7's owed certifying
  mutant before accepting.
- **Reviewer and prover lanes, both:** `24GROUND-P37`'s `OPEN-FINDINGS` row is updated by this ruling (below)
  to record that its fix, once accepted, closes `SUP-2`'s own over-refusal property but does **NOT** close
  `24GROUND-P36` — the live 9/9 failure is expected to persist post-fix, refused by condition (6) for the
  same accepted reason as `b1T_trailing_shipped`, not a new defect. `24GROUND-P36` stays OPEN, prover lane,
  top-priority per `D-11`, and its next diagnosis step is the SECOND candidate axis `24GROUND-P37`'s row
  already named (wiring `activateEntail`'s NLI specialist) or a freshly-forked D-item proposing whether
  condition (6)'s scope-adjunct rule should itself be revisited for this exact shape — NOT decided here,
  since no proposer has laid out that fork and it would reopen a different frozen, accepted gate.
- `gates/grounding-frame-position`'s `b1T_trailing_shipped` row is untouched by this ruling — it remains the
  correct, accepted, frozen floor.

**Delegated; reopens at operator word.**

### D-11 — `gpt-oss:20b` measured 9/9 ANSWER-verb grounding failures live — halt/rollback, or diagnose in place? — RULED 2026-09-20 (delegated)

**Verdict: RULE — option (1), the proposer's recommendation, adopted with urgency escalated beyond what the
proposer framed and one option foreclosed outright rather than merely disfavoured.** `gpt-oss:20b` keeps
serving as the T1 reason model. This is filed as a new OPEN-FINDINGS row (`24GROUND-P36`, added by this
ruling, below) and becomes the SINGLE HIGHEST-PRIORITY item in the tree — ahead of every remaining
`24LINEAGE-P5` sub-item and every other OPEN reviewer/prover-lane finding — for the next prover pass to
diagnose. Not diagnosed here, per `docs/03` §3's own boundary (reading the implementation to guess at cause
is not this role's or the reviewer's to do; it is prover-shaped work).

**Option 2 (roll back to `olmo3-instruct:7b`) is not something I can rule, in either direction, at any
provisional strength.** It is a direct collision with ADDENDUM §2's reserved-set item 3 (relaxation of a
`docs/00` §3 invariant) — the full-lineage rule that excludes Olmo was itself just ruled BROAD five hours
earlier in the same day's session (`docs/00` §6 2026-09-20, D-5). Re-admitting the excluded model to work
around an unrelated-looking defect is exactly the kind of trade only the operator may authorize, and the
proposer's own framing already names it as "likely the wrong trade" — I agree, but the more important point
is that it is not mine to weigh at all, so it is FORECLOSED here, not merely deprioritized. If the prover's
diagnosis later implicates the swap itself as cause (not yet measured — see below), that would be new grounds
for a fresh D-item, not a reason to reopen this one.

**Option 3 (an alternative lineage-clean candidate, e.g. `gemma4:26b`) is not adopted now.** No measurement
points at the generator identity as cause, and swapping again on no diagnostic evidence is the same
undisciplined move as option 2 wearing a compliant model name — `docs/03` §5's "prove each new gate bites on
a real violation before trusting its green" cuts the same way against "swap and hope." It stays open as a
candidate the diagnosis may later point toward, not a substitute for diagnosing.

**Grounds:** `docs/00` §3's own guarantee — *"An answer that cannot cite says so. Never a fabricated source,
never a silent guess"* — is the frame for why option 1 is safe to adopt without operator sign-off: the
measured failure mode (`class="ungrounded"` 9/9, `kind="answer"` and `producer.model` genuinely `gpt-oss:20b`
in all nine) is the FAIL-SAFE path firing, not a laundering failure — identical in KIND to the accepted
residual `docs/00` §6 ruled on 2026-08-11 for `24GROUND-P2`, and therefore governed by the same precedent
that continuing to serve a model whose failure mode is honest refusal, not fabrication, does not itself
breach a §3 invariant. **It is not the SAME finding and must not be folded into that closure**: 2026-08-11
accepted a ~5% residual, sampled, mixed within a run, on `olmo3-instruct:7b`; this is 9/9 (100%), uniform
across every cycle, on the model the shipped loadout serves today. Magnitude is the whole reason this gets
top-priority urgency rather than routine-queue treatment, even though the failure direction is the accepted
one. Separately, `docs/00` §6's 2026-08-27 architectural invariant states the trust path (retrieval, scoring,
entailment, citation attach, class assignment) is DETERMINISTIC and generator-independent by design — the
generative attribution turn was DELETED specifically so the verdict would not depend on which model phrased
the answer. A 100% verdict swing coincident with a generator swap is therefore notable against the tree's own
stated architecture (worth flagging to the prover as a direction, not a cause — the reviewer's own uniform
per-cycle-not-per-ask reading already points elsewhere, toward a per-boot/per-provisioning cause over a
per-sample one, and I am not resolving that conflict by guessing).

**Considered against adopting (1), stated per the role's own requirement:**
1. The shipped default is, right now, answering the product's core ANSWER-verb question dishonestly-useless
   on this fixture — every grounded question a field operator asks under this configuration risks the same
   100% refusal rate until diagnosed, and there is no measured floor on how long diagnosis takes. Weighed:
   the alternative (option 2) trades a measured usefulness failure for an authorized-nowhere safety-posture
   regression (re-admitting excluded lineage) to fix a defect not yet shown to be caused by the model at all —
   worse on both the immediate and the governance axis.
2. Filing a new OPEN-FINDINGS row rather than reopening `24GROUND-P2` risks looking like inventing scope
   beyond what D-11 asked. Weighed: `24GROUND-P2`'s Status cell explicitly closed on a stated magnitude
   (~5%, sampled) that this measurement does not match (100%, uniform); treating 9/9-uniform as a reopening
   of a ~5%-sampled acceptance would itself be the kind of proxy-substitution `docs/04` #10 warns against —
   different magnitude, different uniformity signature, arguably different cause, needs its own row so the
   severity-governor (ADDENDUM §4) can see and prioritize it correctly next round.

**Binds:** the new `24GROUND-P36` row (added below, this ruling) is PROVER lane, marked urgent/top-priority —
outranks every other OPEN reviewer/prover finding including `24LINEAGE-P5`'s remaining sub-items, per the
severity logic ADDENDUM §4 states for the reviewer, extended here to the equivalent prover choice since no
narrower rule exists and the magnitude here is categorically higher than anything else currently OPEN. No
lane treats this as licence to swap the T1 reason model again absent new diagnostic evidence (options 2 and
3 above). `24GROUND-P2`'s CLOSED status is untouched — this does not reopen it.

**Delegated; reopens at operator word.**

### D-10 — `24LINEAGE-P1` item 5's attestation mechanism: what shape closes the census's property-vs-proxy gap? — RULED 2026-09-20 (delegated)

**Verdict: RULE — option (1), the proposer's recommendation, adopted with one naming refinement.** A new
lane-writable, plain-text attestation manifest, one row per rostered model (name, backbone origin,
distillation teacher(s), sighted source citation, sighted-by, date). `scripts/lineage.sh --check` gains a
mechanical arm: every distinct model-name binding the existing walk already finds must have a matching
manifest row, or the census reports it `un-attested` — a new, visible class, never a silent pass. The
manifest is the ledger a future signed MBOM would read FROM; it is not, and must not be presented as, the
sign-off itself (reserved-set item 6, untouched by this ruling).

**Refinement on the proposer's naming:** file it as `ops/conductor/MBOM-ATTESTATION.md`, not `MBOM.md` at
the repo root or under `docs/`. Reasons: (a) it sits alongside the other lane-shared conductor ledgers
(`DECISIONS-LOG.md`, `AWAITING-OPERATOR.md`, `OPEN-FINDINGS.md`) rather than inventing a new top-level
convention; (b) `MBOM.md` unqualified reads, to a future auditor or a buyer's own diligence pass, as if it
already WERE the deliverable the reserved word "MBOM" names in `docs/00` §6 and `ADDENDUM` §2 — exactly the
laundering-by-naming this project's own catalogue warns against (`docs/04` #7, "bound to a name, not the
artifact"). The file's own header must carry a standing banner: *"ATTESTATION LEDGER — feeds a future signed
MBOM; is NOT the sign-off. Sign-off is a reserved operator act (ADDENDUM §2 item 6)."* This is a shape
refinement of option 1, not a different option, and does not require re-filing.

**Grounds:** this is a build-phase judgement about census/attestation mechanism design — the same class
ADDENDUM §1 exists for — not a relaxation of any `docs/00` §3 invariant (the full-lineage rule's TEXT is
unchanged; this only shapes how the census OBSERVES compliance with it) and not the MBOM sign-off itself
(item 6): the proposer's own fork — attestation ledger vs. signed deliverable — is real and holds under
`guard-paths.sh`'s CONSTITUTION set (`docs/00-product.md`, `02-deliverables.md`, `03-method.md`,
`04-antipatterns.md` exactly; neither `MBOM-ATTESTATION.md` nor any `ops/conductor/*.md` is in it, so no
lane is mechanically blocked from writing it, and it needs no prepared-diff/operator-apply cycle). It also
follows `docs/00` §6's own 2026-09-20 D-5 row, which already anticipated this exact mechanism ("expect an
MBOM teacher-lineage column") as the consequence of ruling the full-lineage rule BROAD — this ruling supplies
the shape, not a new substantive claim.

**Considered against adopting (1), beyond what the proposer already weighed:**
1. *(Proposer's own, re-affirmed)* a lane-writable manifest is one more file a lane could populate
   dishonestly. Mitigated the same way `PROSPECTIVE:` citations are (`gates/citation-routing`): the census
   checks a row EXISTS and is SHAPED correctly, never that its content is true — content stays a human read,
   same split already trusted elsewhere in this project.
2. *(This adjudicator's addition)* naming risk, addressed above by relocating the file and mandating the
   banner rather than by rejecting the option — the underlying shape is still sound and still the cheapest
   correct mechanism among the four offered.
3. Option 2 (reviewer-owned, under `gates/`) was rejected for gating ordinary rostering work on a review
   round even when the operator has already sighted the lineage (D-1's gemma4:26b is exactly this case:
   sighted 2026-09-20, would otherwise wait on a reviewer round to be recorded). Option 3 (inside `docs/00`
   §3 itself) is mechanically denied to every conductor role and does not scale to one row per rostered
   model without a prepared-diff cycle per model. Option 4 (inline citation at each binding site) repeats a
   shape this project's own `gates/citation-routing/CONTRACT.md` §3 already named and rejected for a sibling
   problem (`PROSPECTIVE-CITATIONS.md`) — an N-sites-per-model index that can drift from the thing it
   indexes. Neither alternative is adopted.

**Binds:** any conductor lane may add a row when a model is rostered or its lineage is freshly sighted
(builder, reviewer, or this adjudicator recording an operator-sighted fact such as D-1's gemma4:26b or D-5's
Olmo finding) — this file is not under `gates/**`, so the builder/prover dual-hand restriction does not
apply to it. The **reviewer** lane owns the mechanical side: author the `un-attested` census arm in
`scripts/lineage.sh` plus its gate in `gates/lineage-census/` with a recorded mutant proving it fires (a
manifest row deleted or a resident model-name binding with no matching row must go RED), per `docs/03` §3 —
this is new gated surface, not exempt from the mutant rule. Populate the manifest's first rows from what is
already sighted in the tree: `gpt-oss:20b` (clean, `docs/00` §6 2026-09-20 row), the Olmo family (excluded,
same row), `gemma4:26b` (clean per D-1's sighting, `AWAITING-OPERATOR.md`). `24LINEAGE-P1`'s OPEN-FINDINGS
row is updated by this ruling (below) since its own item asked exactly this question; `24LINEAGE-P5` item 5
is unchanged in substance, now pointing at a ruled mechanism instead of an open one.

**Delegated; reopens at operator word.**

### D-9 — the commit-time tripwire hook hard-blocks the reviewer's own gate-precedes-fix protocol — RULED 2026-09-20 (delegated)

**Verdict: RULE — option (1), the proposer's recommendation, adopted as written.** For any new gate added
to a unit already enrolled in `just tripwire`'s membership sweep, the reviewer authors and verifies the
gate RED against the live implementation **locally, uncommitted** — recording the measurement (command +
timestamp) in the round's own `REVIEW-*.md` as the authorship-order evidence — then hands off; builder
builds the fix; reviewer writes and verifies the mutant; **gate, fix, and mutant land together**, no
commit boundary in between at which `just tripwire` is left red. `guard-commit.sh`'s zero-tolerance
semantics are unchanged.

**Grounds:** `docs/03` §3's load-bearing property is that *"a gate written first cannot be shaped around
the implementation"* — an **authorship-order** property (don't read the fix before writing the exam), not
a git-commit-history property. It is preserved by verifying the gate against the live binary before any
fix code exists and recording that fact, exactly as `REVIEW-r161-*.md` already did for `G-LIN-a4`
("measured against the real `scripts/lineage.sh`'s live pattern text before this file was written") — the
audit trail moves from git blame to the review record, which `docs/03` §6 already treats as a legitimate
channel ("progress accumulating in files **and git**"). Separately, this session's own ADDENDUM §3 — which
every conductor role, including this one, operates under — states plainly: *"a red is a hard stop with a
named remediation, **same as ever**."* That is not incidental phrasing to route around; it is the current
design working as intended, and options (2)/(3) both weaken it.

**Considered against adopting (1), stated per the role's own requirement:**
1. This deviates from the literal wording of `docs/03` §6's loop diagram (*"gates/<UNIT>/ ... committed
   FIRST"*) — but that diagram describes the original two-role attended loop, written before
   `guard-commit.sh` existed (the hook "postdat[es] r158/r159" per `REVIEW-r161`). Read literally as
   absolute, it would make the mutant rule unsatisfiable for any INCREMENTAL gate added to an
   already-tripwired unit — a real narrowing of the original shape, not a contradiction of the property it
   actually protects.
2. Batching gate+fix+mutant into one commit loses the a2/a3 precedent's three discrete, individually
   legible git commits. Weighed: the review markdown now carries the same evidence, and this cost is paid
   once per finding, not structurally.
3. Ruling this narrows how `docs/03` §6 applies post-hook without editing `docs/03` itself, which could
   read as overreach. Weighed: it doesn't relax the invariant `docs/03` actually states (the temporal
   authorship freeze); it resolves a collision between two build-phase mechanisms, neither a §3 invariant
   nor constitution text — the exact class of question `ADDENDUM` §1 exists for, and the same shape as the
   `D-6` precedent (a build-phase judgement about gate/hook design scope, ruled directly rather than
   parked).

**Why not (2) or (3):** Option (2) — a declared pending-gate exemption — is `docs/04`'s antipattern #4
wearing a hook's clothes: a flag whose whole content is *"this red doesn't count because it's pending"* is
the self-assessment the catalogue exists to forbid, and a name-keyed carve-out in the one mechanism
`docs/00` §6 calls "structure, not discipline" is exactly how `gate/`-singular got past a weaker version of
this same rail (`docs/04` §3, #10). `D-3`'s own exemption (`ops/*-evidence/`) only survived scrutiny after
being narrowed to an exact path-segment match plus an observed-effect mutant proving nothing else rides
in — a "my own red is pending, trust me" exemption has no equivalent observable effect to gate. Option (3)
— `CONDUCTOR_OVERRIDE=1` per instance — is already textually spoken for: `guard-commit.sh`'s own comment
names it *"the operator's own interactive bypass"*, and `ADDENDUM` §3 lists exactly this class of override
among what's "denied outright" to lanes. Routinizing it for lane use would need a ruling to *reassign*
ownership of an existing rail, which is a heavier and less-grounded move than adopting (1).

**Binds:** reviewer lane — the sequence above for any gate added to an already-tripwired unit (a unit's
very first gate suite, pre-enrollment, keeps `docs/03` §6's original committed-first shape unchanged, since
no tripwire membership exists yet to block on). Builder lane — `G-LIN-a4`'s `ALLOW_SHORT` widening for the
eight ring-compounds (`ops/conductor/DECISIONS-PENDING.md`'s prior D-9 filing, `24LINEAGE-P4`) is now
unblocked under this shape: rename `gates/lineage-census/g_lin_a4_ring_allowlist_gap_test.go.pending-D-9`
back to `.go`, build the fix, land gate+fix+mutant together. Housekeeping, both lanes: the working tree
carries a stale index entry — `g_lin_a4_ring_allowlist_gap_test.go` staged as a new file while absent from
the working tree (`git status` shows it `AD`) — residue from before this ruling; `git restore --staged`
it before the next commit, since committing it as-is would recreate the standalone-red-commit exactly this
ruling forecloses. `24LINEAGE-P4`'s `OPEN-FINDINGS` row is unchanged by this ruling (it rules the workflow
question, not the finding's substance or severity).

**Note on the re-filing history:** the builder's re-filed entry flagged that the D-9 text had twice
vanished from `DECISIONS-PENDING.md` mid-session and asked whoever adjudicates to check for concurrent
clobbering. Checked: the file is committed at `fddd7c75c` with D-9 intact and `git log` shows a clean,
single-parent history for it — no evidence of concurrent-session clobbering at HEAD. The likelier
explanation, unverified, is a prior session's edit going uncommitted before a later session read a stale
working-tree copy; not re-investigated further since the entry is stable now and the substance is ruled.

**Delegated; reopens at operator word.**

### D-8 — should `scripts/lineage.sh`'s SHORT tier move from per-tag enumeration to a grammar anchor? — RULED 2026-09-19 (delegated)

**Verdict: RULE — option (2), narrowed.** Move the SHORT tier off pure per-tag enumeration onto a
naming-grammar anchor for the three families already measured recurring (MiniMax, inclusionAI's
Ling/Ring, StepFun), each with its own fixture-verified allow-list of the ordinary-English collisions it
would otherwise catch. This declines the proposer's recommendation (option 1, "keep enumeration, revisit
if a third recurrence").

**Grounds:** `docs/03` §5's own words — *"Verify the artefact, never the name that points at it"* — name
exactly this shape: a bare ollama tag is a **name**; family lineage is the **artefact** the full-lineage
rule (`docs/00` §3, IMMUTABLE) actually cares about. `docs/04`'s two generalising rules make the same
point from the failure side — rule #2, *"a gate must observe the effect, not a proxy for the effect,"*
and antipattern **#7** (*"bound to a name, not the artifact"* — the `ollama cp` retagging defect) is the
identical shape one layer up: today it's a retag defeating a trust-tier binding, here it's a fresh
upstream tag defeating a denylist binding. Per-tag enumeration is, structurally, the proxy. The census's
own comment (`scripts/lineage.sh:55-59`) concedes this is a deliberate choice made *because* the grammar
anchor is harder to build, not because enumeration closes the invariant — it doesn't; the proposer says
so directly ("no closure property... each release reopens the same gap one tag at a time").

**Considered against adopting (2), stated per the role's own requirement:**
1. Reach is measured **LATENT** — no rostered model or shipped loadout names MiniMax/Ling/Ring/StepFun
   today; this defends a binding that does not yet exist.
2. Option 2's allow-list is itself an enumeration one level up, as the proposer's own fork notes — it
   does not reach true closure either, it only relocates the maintenance event from "new tag ships" to
   "new English-word collision ships."
3. Building a general anchoring framework for hypothetical future families would be exactly the kind of
   speculative design this codebase's own standing discipline (CLAUDE.md) warns against.

**Why (2) still wins on balance:** the two enumeration failure directions are not symmetric. Per-tag
enumeration fails **open** — a new tag from an actively-shipping excluded family silently passes the
census until a future prover pass happens to catch it by hand, which is the precise silent-drift shape
`docs/00` §6's 2026-09-19 lineage row was written to stop (qwen3 sitting resident as an undetected
default). A grammar anchor with an incomplete allow-list fails **closed** — an unanticipated collision
over-blocks a benign future tag, which surfaces immediately and loudly as a name to triage, not a silent
gap. For an IMMUTABLE §3 invariant whose whole point is refusing laundered exceptions, fail-closed is the
correct default direction, matching the fail-closed pattern the platform already uses elsewhere
(antipattern #7's own fix: "hash-verify... fail closed on mismatch"). Point 3 above is answered by
scoping the ruling to the three families already measured recurring rather than a general framework —
bounded to the real, observed problem, not hypothetical ones.

**Binds:** builder lane (`scripts/lineage.sh` is not under `gates/`) implements the grammar-anchored
SHORT-tier check for MiniMax, Ling/Ring, and StepFun, each with its own fixture-verified allow-list.
Reviewer lane extends `gates/lineage-census` with a mutant proving the anchor catches an unenumerated
sibling tag from each of the three families, plus a fixture proving the allow-list does not false-positive
on the stated ordinary-English collisions (`ring`, `ling`, `step`, `bring`, `string`, and any others the
reviewer's own fixture authoring surfaces) — no gate counts until its mutant reds (`docs/03` §3). Any
family beyond these three stays on plain enumeration until it recurs; this ruling does not authorize a
general anchoring framework ahead of measured need.

**Delegated; reopens at operator word.**

### D-7 — Who applies the `.claude/settings.json` half of `24CONF-P1`? — PARKED 2026-09-19 (delegated)

**Verdict: PARK** to `AWAITING-OPERATOR.md` (same id), recommending option (1). No ruling made, none provisional.

**Grounds:** this is not a §3/reserved-set question by subject matter, but it fails the same test my own prompt
sets for a PARK — *"ruling it would need information [or access] only the operator has."* Two independent facts
verified in the tree, not just asserted by the proposer: (i) the harness itself refused the builder's `Write` to
`.claude/settings.json` ("requested permissions … but you haven't granted it") — this is not a rail I or any
conductor role can lift, it is Claude Code's own permission layer; (ii) `guard-paths.sh` (read directly) enforces
`role in ("adjudicator", "auditor") and not full.lower().endswith(".md")` → `"markdown-only"` — so even setting
the harness objection aside, I am mechanically blocked from writing `.claude/settings.json` myself. Option (2)
(grant the builder a scoped permission) is not mine to grant — permission grants to a tool are the harness's
consent model, not a docs/ authorization I can issue by ruling. Option (3) (reviewer applies it) hits the identical
harness wall the builder hit; the CONTRACT's own authorship note doesn't change who Claude Code will let touch that
file. Diff-checked directly: `ops/conductor/prepared-diffs/24CONF-P1-claude-settings.json` vs the live
`.claude/settings.json` — the staged file adds the `NotebookEdit` matcher, anchors hook commands on
`${CLAUDE_PROJECT_DIR:-.}`, repoints the commit hook at `guard-bash.sh pre`/`post` (replacing `guard-commit.sh`),
adds the 1800s/120s timeouts, and narrows the notarytool deny pattern — exactly the builder's description, nothing
more, nothing missing.
**Considered against the proposer's recommendation (option 1):** parking a one-file `cp` looks like the adjudicator
avoiding a two-minute act it could plausibly do itself under some reading of "adjudicator writes markdown-only" —
but that clause is not a technicality here, it is a mechanically-enforced rail (see above), and papering over it by
ruling "apply it" and hoping the ruling itself performs the write would be exactly the *"an unexecuted swap is a
debt, not a default"* failure `docs/00` §6 (2026-09-19 lineage row) names. Recommendation stands as written; I am
not able to do better than route it, and routing it is honest about why.
**Consequence for lanes:** `24CONF-P1` stays gated-not-accepted; `guard-commit.sh` remains the live commit gate
until the operator applies the file — no lane should treat `guard-bash.sh` as wired. `D-6`'s option-3 tightening
(below) cannot land until this file is applied, since the tightening is itself an edit to `.claude/settings.json`'s
protected-paths list, which — after this ruling — is now visibly the SAME bottleneck as this D-item, not a
separate one.
**Delegated; reopens at operator word.**

### D-6 — Must the conductor's rails protect THEMSELVES from the roles they bind? — RULED 2026-09-19 (delegated)

**Verdict: RULE — option (3), the proposer's recommendation, adopted as written.** Leave `scripts/hooks/**` and
`conduct.sh` writable for now; `gates/conductor-rails` (`24CONF-P1`) is the tamper-evidence in the interim. Once
`24CONF-P1` is accepted (fix wired, gates green, reviewer's mutant pass red-proven), the reviewer lane — the only
lane that owns the exam and therefore isn't deadlocked by needing write access to build the fix — adds
`.claude/settings.json`, `scripts/hooks/**`, and `conduct.sh` to `guard-paths.sh`'s denied-paths table for
builder/prover/adjudicator/auditor.

**Grounds:** this is a build-phase judgement about gate/hook design scope, not a §3 invariant, not a constitution
doc, not distribution, not a physical act, not MBOM — none of ADDENDUM §2's five reserved items name it, and the
proposer's own fork-check reaches the same conclusion. `docs/00` §6's "MECHANICAL RAILS... becomes structure, not
discipline" is the standard the current gap fails: today a builder session that (accidentally or not) weakens
`guard-paths.sh` — the exact shape `docs/04` #10 and #3 in this file already catalogue (`gate/` singular; the
"rule was green over its own defeat, in eleven minutes") — is caught by nothing until `24CONF-P1`'s own exam
happens to run and notice. Option (1) alone (leave writable, exam is the tamper-evidence, forever) accepts that
gap as permanent, which doesn't fit a rule whose whole point is removing reliance on a role behaving; option (2)
now (deny builder/prover write to the hook files immediately) deadlocks `24CONF-P1` itself, since the fix the
gate demands (rewriting `guard-paths.sh`/wiring `guard-bash.sh`) requires exactly the write access being revoked
— confirmed by D-7 above: the builder already hit a harness-level version of this exact wall trying to write
`.claude/settings.json`, and extending that wall to `scripts/hooks/**` before the fix lands would strand the unit
permanently, not temporarily.

**Considered against adopting (3):** sequencing creates a real window — between now and `24CONF-P1`'s acceptance
— where the asset the fix is meant to protect stays exactly as exposed as it is today, and "once accepted" has no
calendar date attached, so this could sit open indefinitely the same way `D-7`'s file-apply step could. Weighed:
this is not a new risk introduced by ruling (3) — it is the status quo, unchanged, with a stated exit condition
rather than none. The alternative that removes the window (2, now) doesn't reduce risk, it converts an open gap
into a stalled unit, which is worse under `docs/03` §5 ("never stall waiting for a decision") than a named,
narrowing gap.

**Binds:** reviewer lane, on `24CONF-P1` acceptance — add `.claude/settings.json`, `scripts/hooks/**`, `conduct.sh`
to the `CONSTITUTION`-style denied-paths table in `guard-paths.sh` (a new reason class, e.g. `"rails"`, distinct
from `"constitution"` so the block message is accurate), scoped to `role in ("builder", "prover", "adjudicator",
"auditor")` — the reviewer lane keeps write access as exam owner, matching how `gates/**` is handled today. This
new class needs its own mutant in `gates/conductor-rails` before it counts (`docs/03` §3 — a gate is not accepted
until a recorded mutant makes it fail), same as every other rail in that unit.

**Delegated; reopens at operator word.**

### D-5 — Does the full-lineage rule's "distillation teacher" reach post-training data teachers? — PARKED 2026-09-19 (delegated)

**Verdict: PARK** to `AWAITING-OPERATOR.md` (same id). No ruling made, none provisional.

**Grounds:** an interpretation of `docs/00` §3 is reserved-set item 3 (relaxation of a §3 invariant) and, through the MBOM,
item 6. Both directions are reserved: narrow relaxes the rule as written; broad contradicts the operator-worded roster in
`OPEN-FINDINGS` row 24RETR-P21 ("gpt-oss:20b and the olmo family") — a reversal only the operator may order. The factual premise
(Olmo 3's post-training teachers) rests on secondary sources; the primary was not sighted here either (WebFetch denied in this
session), so ruling on it would also be ruling on unverified fact.
**Considered against the proposer's recommendation (broad, after sighting the primary):** a universal broad reading may leave no open
model qualifying, and an unsatisfiable rule gets cleared by family name — the laundering `lineage.sh` exists to stop. Recorded in the
brief; the recommendation stands as the operator's default, not as a ruling.
**Consequence for lanes:** no ensemble containing an Olmo voter is committed to a multi-week P21 run until the operator answers.
`OPEN-FINDINGS` 24LINEAGE-P1 already routes this as an OPERATOR question; no row edited. `delegated`; reopens at operator word.

### D-4 — 24RETR-P21 Phase 1 off-ramp: ratify the labelling-precision reframe, and throughput? — PARKED 2026-09-19 (delegated)

**Verdict: PARK** to `AWAITING-OPERATOR.md` (same id), with a decision order. No ruling made.

**Grounds:** (i) the reframe amends a criterion the operator adjudicated (2026-09-18) after its pre-registered off-ramp fired, and the
builder's addendum records the operator asked for it to be TESTED before choosing among abandon / external teacher / reframe — the
choice was kept for the operator, and no ratification is recorded in the tree; (ii) the "human-spot-checked" leg is the operator's to
perform or waive (the reviewer's mechanical check says so itself); (iii) the recommended roster contains an Olmo voter (D-5) and the
alternative voter is behind D-1; option 4 leaves the box (reserved item 1).
**Considered against the proposer's recommendation (hold, then ratify after the human check):** holding stalls the campaign the
operator ruled to PRECEDE generator work (`docs/00` §6, 2026-09-19), and the human read is ten minutes. Weighed: the stall is bounded
by ordering (D-5/D-1, then a ten-minute read, then one word) and every branch of the tree runs through an operator-only step anyway;
ruling the reframe here would be an independent context relaxing a criterion after its off-ramp fired, on a sample that only tests
the easy shape (`docs/03` §5). I therefore ADOPT the substance of the recommendation but route it, rather than rule it.
**Standing while parked:** parking authorises nothing — Phase 2 has no kick-off and does not start. The wall off-ramp result stands as
measured. `OPEN-FINDINGS` 24RETR-P21 Status text ("builder lane, kick-off prompt issued") is now stale in spirit but not edited: no
ruling changed it, and the ledger's line-count discipline is not worth a churn edit for a parked item.
**Hazard surfaced for whoever holds the pen:** P20/P21 evidence is uncommitted and frozen for every conductor lane (`docs/03` §6).
`delegated`; reopens at operator word.

### D-3 — Is Python under `ops/*-evidence/` inside `TestA05_PythonZoning`'s scope; if not, how is it exempted? — RULED 2026-09-19 (delegated)

**Verdict: RULE — option (a), tightened.** `TestA05_PythonZoning` is scoped to the product tree; archived
probe/harness Python under `ops/<name>-evidence/` is outside it. The reviewer applies the exemption in
`gates/antipattern/`; the builder does not touch it. This adopts the proposer's recommendation, with three
changes below.

**Grounds (from the tree, not from the red):**
- `docs/05` §2 states the rule as a property of the *layout*: Python lives in `ingestion/` and inside the
  sandbox; "the core is Python-free and the self-heal reasoning depends on it (`01-ARCHITECTURE.md` §5.3)."
  §2's layout lists `core/ services/ api/ ingestion/ app/ eval/` — `ops/` is not in it. §6 ("Never ships:
  … dev Python") fixes what the rule protects: the shipped tree and the self-heal path.
- Measured 2026-09-19: 17 `.py` under `ops/24RETR-P19/P20/P21-evidence/` (12 tracked), all standalone
  probes. No non-test, non-comment source in `cmd/ services/ api/ core/ app/` names an `ops/` path (every
  hit is a comment citing an ops note); `justfile`, `scripts/*.sh` and the Xcode project reference none of
  them. So neither thing A05 protects — a Python-free self-heal path, a clean ship — is touched by these
  files.
- **Not a `docs/00` §3 relaxation, so not reserved.** `docs/00` has no Python-free clause (its only Python
  mention is the Docling lane in the 2026-08-25 delivery row). The rule lives in `docs/01` §5.3 and
  `docs/05` §2, neither in ADDENDUM §2's reserved set. This is the proposer's stated fork; I checked it and
  it holds. **If the reviewer finds any product or build path that reads or executes a file under
  `ops/*-evidence/`, this ruling's premise is false — stop and PARK.**
- Consistent with the tree's own handling: `lineage.sh` and the A03 census (REVIEW-r152) already treat
  `ops/*-evidence/` as outside the rostered/product surface.

**Considerations AGAINST adopting (stated, weighed):**
1. *A name-keyed exemption is the `gate/` shape* (`docs/03` §2, `docs/04` §3 #10): any lane could drop
   Python under `ops/zzz-evidence/` and A05 stays green. Weighed: real, and it is why the exemption must be
   observed, not asserted — see binding 2. It does not defeat the ruling, because the exemption's
   justification (the product never reads `ops/`) is itself mechanically checkable.
2. *The red is the pressure.* An exemption granted to green a tripwire looks like bending an invariant to
   schedule (`docs/03` §5). Weighed: the scope reading above is independent of the red — had A05 been
   green, the same reading applies — and the invariant itself (core Python-free) stays fully gated and
   mutated. Option (b) is the "keep the wall high" answer but is impossible for the 12 committed files
   without an operator dismissal of frozen evidence, and only re-files the same question for P21.
3. *The gate is already ahead of the doc* (the `eval` skip is undocumented). Weighed: true, and this ruling
   must not add a second silent gap — see binding 3.

**Binds (reviewer lane, `gates/antipattern/`):**
1. **Exemption shape.** Skip only a directory whose first path segment is `ops` and whose second segment
   ends in `-evidence` (exact segment match, not `HasPrefix("ops")`). `services/x-evidence/`,
   `ops/some-note/`, and bare `ops/*.py` must still red.
2. **Both halves, observed.** (i) Mutants: a `.py` under each of `cmd/`, `services/`, `api/`, `core/`,
   `app/`, and under `ops/` outside an `-evidence` dir goes RED. (ii) A gate assertion that no non-test,
   non-comment Go/Swift source in the product tree contains an `ops/` path literal — the effect the
   exemption relies on, observed rather than written in a comment. Measured zero today.
3. **Doc catches up in the same arc.** `ops/conductor/prepared-diffs/D-3-docs05-change-log-row.md` holds
   the exact `docs/05` §8 row (it records the `ops/*-evidence/` exemption AND the pre-existing `eval/`
   skip). `docs/05` is not in the constitution set the hooks deny; the reviewer applies that one additive
   §8 row (do not rewrite §2's text — the change log is the sanctioned amendment vehicle). If a hook
   refuses the edit, it falls to the operator; do not route around it.

**Observation for the reviewer (not bound; file as a finding if confirmed):** A05's existing skips use
`strings.HasPrefix(rel, ...)` for `eval`, `ingestion`, `sandbox`, `.venv`, `.git`, so `evaluator/`,
`sandboxes/`, `ingestion-old/` are also skipped — the same name-keyed looseness one level up. Use exact
segments in the new clause; tightening the old ones is a separate unit.

**Prospective note (non-binding):** `guard-paths` blocks Write/Edit under `ops/*-evidence/` for every role,
so new P21 harnesses are better authored under `eval/` (already zoned) with outputs archived to evidence.
The exemption does not depend on that.

**Scope:** rules A05 only. It does not clear `TestA04_NoFakeControls` (builder-owned) or the derived G12
red (unverified whether it clears with A04). No OPEN-FINDINGS row concerns A05; none edited.
Predecessor rulings: none (the log was empty). `delegated`; reopens at operator word.

## D-C1 [`surface/code`] — `24CODE-P23`'s fix shape — ruled 2026-10-13 04:50, operator's session hand

**Question (reviewer, round r32):** close the mirror's second writer (`runCheck`) by extending the
task-exclusion flag, or by making apply/revert work from one frozen snapshot?

**Ruling:** option 1, refuse not wait — exactly as `OPEN-FINDINGS.md` `24CODE-P24` states (filed 04:05 in
`44f5dcee8`, before this item was seen; the two crossed). `409 check-running` / `409 task-running`;
`docs/07` amended. Option 2 is not taken: it reopens `codeagent.Apply`'s frozen, package-gated signature.

**Bound to:** reviewer (gate per `24CODE-P24`), then builder. Under the operator's word of 2026-10-12
07:40. Reopens at the operator's word.

## D-C2 [`surface/code`] — `24CODE-P27`'s task half — ruled 2026-10-13, operator's session hand

**Question (reviewer, round r35):** should `openWorkspace`/`closeSession` also refuse `409` while a task
is running?

**Ruling:** no. `G-CODEp` stands. Ending a session waits for any jailed process of that session to exit
before its mirror is removed or shredded, and no new jailed run starts once ending has begun; zeroize
never refuses. Full text: `OPEN-FINDINGS.md` `24CODE-P28`. `G-CODEaf` (the check half, `409
check-running`) is accepted as the reviewer gated it.

**Bound to:** reviewer (gate per `24CODE-P28`), then builder. Under the operator's word of 2026-10-12
07:40. Reopens at the operator's word.

## D-C3 [`surface/code`] — `G-CODEai`'s missing-supersedes subtest vs six frozen `TestCode` subtests — ruled 2026-10-13 23:06, operator's session hand

**Question (builder, round b46):** the reviewer's `G-CODEai` subtest refuses a bare `{path}` workspace switch
while a session is open; six frozen subtests (`GCODEq`, `GCODEt`, `GCODEv`, `GCODEaa`, `GCODEag`, `GCODEah`)
send that shape and expect `200`. Which gives way?

**Ruling:** option 2. The six fixtures pass `supersedes` naming the session they supersede, as every real
client will after `TODO-L5.8.md` Round 4; the new subtest stays. The rule is total or it is not a rule:
`24CODE-P34` is what a partial identity discipline looks like. The fixtures' request shape changes; the
properties they certify and the product mutants behind them do not; the operator's full sweep re-verifies
all of them after the round. Builder: the product already answers `422` for the open-and-absent case per
`d1c61a5b7`'s own report; leave it so.

**Bound to:** reviewer (six fixture amendments + the subtest as written), then the operator's hand (sweep).
Under the operator's word of 2026-10-12 07:40. Reopens at the operator's word.

## D-C4 [`surface/code`] — D-C3's measured scope (33/58, a 7th site, a fixture bug) vs narrowing the new subtest back — ruled 2026-10-13, adjudicator (delegated)

**Question (builder, round b47):** `D-C3` ruled option 2 — total identity discipline: every workspace
switch while a session is open must name the session it supersedes — naming six frozen `TestCode`
subtests for the reviewer to amend. Building the product side of that ruling and measuring against the
real committed handler (not the working tree) found a SEVENTH independent bare-`{path}` supersede site
`D-C3`'s own filing missed (`GCODEm_workspace_accepts_a_fresh_directory`'s "accept control" subtest), and
because `TestCode` runs its subtests serially against one shared top-level session, that one unfixed site
cascades into 33 of 58 subtests failing. Separately, found a fixture defect in `GCODEai_e`'s own
switch-wins branch: it asserts `folderB` holds `a.py`, but nothing in the subtest ever writes that file
into `folderB`. Narrow the new missing-supersedes subtest back to `D-C3`'s original five named scenarios
(the proposer's own recommendation, avoiding a bigger-than-estimated fixture rewrite), or commit to the
full rewrite at the corrected site count?

**Ruling:** option 2 — `D-C3`'s own option 2, with its site count corrected, not reversed. `24CODE-P35`'s
ruling prose is unconditional: "while a session is open, a request must name it in `supersedes` or it is
refused `422`" — that sentence carves out no exception for sites a prior filing happened not to enumerate.
`D-C3` restated why directly: "the rule is total or it is not a rule... `24CODE-P34` is what a partial
identity discipline looks like." Narrowing the subtest now, on the strength of a bigger-than-expected
diff and with no new grounds that the rule itself is wrong, would ship exactly the partial form two
successive rulings have already named as the defect.

**Considered against, before adopting:** 33/58 reads as an order-of-magnitude cost increase over the
six sites `D-C3` priced, and this tree's own "no rot" discipline is exactly why `2144cc070` was right to
revert rather than leave 33 subtests red pending a fix. Weighed and not persuasive on its own: the 33 are
not 33 independent sites — the builder's own measurement is that `TestCode`'s shared top-level session
carries the one missed site's wrong state forward serially, so fixing the real sites (seven found, a
census not yet exhaustive) should restore the rest. The true scope correction is "the six-site estimate
undercounted by at least one, and was never exhaustive," not "33 sites of new work" — that distinction
matters because the first is a costed, bounded fix and the second might have been grounds to revisit the
policy; only the first is actually measured.

**Binds (reviewer lane, same round, before any product flip):**
1. Exhaustive census: find every `POST /v1/code/workspace` call in `gates/code/g_code_test.go` sent while
   a session is open without `supersedes` (or with it empty) — not only the six `D-C3` named plus
   `GCODEm`'s — and amend each to name the session it supersedes. State the final count in the review
   report; if it differs from seven, say so rather than silently absorbing it.
2. Fix `GCODEai_e`'s switch-wins branch in the same pass: write `a.py` (or equivalent content) into
   `folderB` before the switch fires, mirroring `folderA`'s own setup, so that branch can pass on its own
   merits rather than only because the other branch happened to be taken.
3. Re-verify every amended subtest RED under the current tolerant product code (`2144cc070`) before any
   product change lands — the same discipline `D-C3` already specified.
4. Builder flips `openWorkspace` back to the total form (`46901372d`'s change) only once (1)–(3) are
   committed together in one round — never a partial landing that reopens the 33-subtest red window.

**Bound to:** reviewer (census + fixture amendments + the `GCODEai_e` repair), then builder (product
flip), then the operator's hand (full sweep, per this tree's addendum §0 standing sweep rule). `delegated`;
reopens at operator word.

**Landing note (2026-10-14 12:53, operator's hand, `24CODE-P45`):** the hand's 12:07 write of `D-C6` and the `D-C5` landing into this file was silently reverted by a role guard hook firing on the prover's concurrent `just tripwire` run (the hook restored this file from HEAD, attributing the hand's edit to the prover's command); commit `e5de45ba3` therefore carried neither, while five files claimed it did. Re-landed here, written and committed in one act with no prover live; `D-C5` is the staged text from `e5de45ba3^:ops/conductor/D-C5-RULING-STAGED.md` verbatim.

## D-C5 [`surface/code`] — which fix shape closes `24CODE-P36` (zeroize vs. a concurrent `openWorkspace` registering into `codeRoot()` mid-shred)? — RULED 2026-10-14 (delegated)

**Verdict: RULE — option 1, the proposer's own recommendation, independently re-weighed rather than
defaulted to.** `handleOperatorZeroize`'s shred step (`cmd/scd/main.go`'s `shredEffect`) holds
`codeEngine.actMu` for its FULL span — through `endSessionForZeroize`, `cryptoshred.Shred`'s
`ShredOwnedRoot`/`Destroy` walk, AND `Gone`'s confirmation walk — not only through
`endSessionForZeroize()`'s own return. No `/v1/code/workspace` call can register a new session into
`codeRoot()` until the shred has actually finished, closing the confusing-survivor-response shape at the
lock rather than downstream of it.

**Reserved-set check, done first.** Not distribution/notarization, not the frozen v1.0 completion set,
not a `docs/00` §3 invariant relaxation (the invariant itself — pre-existing content destroyed — is
independently confirmed intact, `oldContentSurvived=0/1800`; this fix is about response trust, not the
invariant), not a constitution-doc amendment, not a physical/live operator act, not MBOM, not an
instructions change. This is an ordinary build-phase judgement squarely inside the delegation.

**Why option 1 over option 2.** This tree's own prior rulings on this exact lock/identity family — D-C2
(`24CODE-P27`/`P28`: ending a session waits for a jailed subprocess rather than refusing or documenting
the gap), D-C3 (`24CODE-P35`: close/workspace join the D-3 identity discipline rather than leaving the
ambiguous cell unobserved), D-C4 (corrected D-C3's own site count rather than narrowing the rule) — have
each resolved an ambiguous concurrent-actor window by tightening lock/identity discipline, never by
documenting the window as accepted and building a classifier to tell its arms apart after the fact.
Option 2 would be the first exception to that pattern with no new grounds that the pattern itself is
wrong for this case, and it is strictly harder to get right: a survivor-vs-false-alarm classifier is new
code with its own failure modes, defended against a cost (one serialized disk walk on a rare, deliberate,
destructive operator act) that `services/knowledge/staging_shred.go`'s own comments already treat as
acceptable latency elsewhere in this exact call path.

**Consideration against this ruling, stated and weighed, per `PROMPT-DECIDE.md` §2.** `24CODE-P27`/D-C2
were careful to scope `actMu`'s span narrowly elsewhere in this same file, and holding it across a full
filesystem walk (`ShredOwnedRoot`'s `Destroy` plus `Gone`) is exactly the kind of broadened lock span that
discipline warned against — if that walk's cost turns out to be unbounded or large-corpus-dependent under
real load (unmeasured this pass, and unmeasured by me), serializing every concurrent `/v1/code/workspace`
caller behind it could itself become a fresh finding. Weighed: zeroize is a destructive, deliberate,
rare operator act, not a hot path a normal session loop calls — the existing code's own comments
(`main.go`'s zeroize-wiring block) already accept that its callers wait on sequential teardown steps
(`endSessionForZeroize` itself already blocks on a bounded jail-wait before this fix lands), so one more
bounded wait on the same rare path is consistent with, not a departure from, what the surrounding code
already does. The reviewer lane should still measure `Destroy`/`Gone`'s wall time against a realistic
corpus size as part of landing this fix, and should file a fresh finding rather than silently widening
scope further if that measurement comes back large.

**Binds:** reviewer lane gates the widened `actMu` span (a concurrent `openWorkspace` call issued after
`endSessionForZeroize()` returns but before `Shred` completes must block until the shred's `Destroy`+
`Gone` sequence has fully resolved, then proceed or fail on its own merits against the post-shred state —
never register into a `codeRoot()` mid-walk); builder lands it in `cmd/scd/main.go`'s `shredEffect`/
`cmd/scd/code.go`'s `openWorkspace` lock acquisition, in that order. `24CODE-P37` (filed in
`OPEN-FINDINGS.md`, this ruling) records the binding; `24CODE-P36` stays OPEN until the gate and the fix
both land and are independently re-verified.

**Delegated; reopens at operator word.**

## D-C6 [`surface/code`, `24CODE-P44`] — C11's explicit context window and reasoning level on the `code` Turn path: what is frozen, and who derives it — ruled 2026-10-14 12:07, operator's session hand (re-landed 12:53, see `24CODE-P45`)

**Verdict: RULE — option 1, the proposer's (r58) recommendation, with the derivation constrained so the builder cannot stall and with one consequence the proposer did not draw.** The reviewer gates the SHAPE only, as `G-CODEak` does for `max_tokens`: every `ollamaModel.Turn` request carries an explicit `num_ctx` and an explicit `reasoning_effort`, each present, non-default, identical across repeated calls (G-CODEan; mutants drop either field or vary it between calls). The builder derives the frozen values and records the arithmetic in `docs/07-APP-API.md` as D-15, under: (1) `reasoning_effort` = `"high"` — `docs/reviews/2026-10-11-code-model-lineage-review.md` line 137 reproduced gpt-oss-20b "with native tool calls and high reasoning"; an entrant without a reasoning control still receives the field. (2) `num_ctx` a power of two, ≥ 4× the largest Turn prompt the gates' corpus produces plus a full `maxSteps` transcript at high reasoning, ≤ what the box serves with the whole loadout resident (L5.8 serving headroom must survive); the lower bound wins if they do not meet; unmeasurable in the sandbox → 32768, said so, the hand verifies on the box. (3) `maxTurnTokens` (D-14) is RE-DERIVED because `num_predict` counts reasoning tokens — at `"high"` 2048 would cut legitimate turns: ≥ largest legitimate output ×4 plus a high-reasoning allowance, ≤ `num_ctx`/2, worst-case runaway under the driver's 600 s; power of two; unmeasurable → 16384 (G-CODEao gates ≥ 8192 recorded). (4) Verification is the hand's in run-2: `~/.ollama/logs/server.log` must show `n_ctx_slot = <num_ctx>` on the code model's slot; if this Ollama does not honour `num_ctx` through the OpenAI-compatible endpoint the hand files the next row and the builder routes it through native `options`; the value does not change. (5) Order: after `24CODE-P40`, BEFORE run-2 — window and level are part of the frozen candidate (C11), so the bake-off measures nothing until they are in. Options 2 and 3 rejected for the proposer's own reasons. **Reserved-set check:** not distribution, not the frozen v1.0 set, not a constitution amendment, not MBOM, not a live operator act. `delegated`; reopens at operator word.

## D-C7 [`surface/code`, `24CODE-P46`] — the real `ollamaModel.Turn` can never return a tool call, so every live `code` session ends after one model turn — ruled 2026-10-14 12:53, operator's session hand

**Verdict: RULE — the prover's own fix shape, made binding and ordered.** `24CODE-P46` measured (httptest probe on the real provider, not the gate fixture) that the Code-bound Turn sends no `tools`/`tool_choice`, forces the ask-verb's `claimsSchema`/`response_format` and `systemGuide` on every call, and has no field to receive `tool_calls` — so `agent.Step{ToolCall}` is constructed nowhere outside `cmd/scd/code_gate.go`'s `//go:build gate` fixture and `Loop.Run` terminates after exactly one turn with the whole registered tool set unreachable. That is the CODE verb not existing live. Ruling: (1) the Code capability binds a Code-bound Turn (a distinct mode or type on the same provider, builder's design) that sends the registered tool set as native `tools` (name, description, JSON-schema parameters from `agent.ToolRegistry`), `tool_choice: "auto"`, NO `response_format`, and the code prompt as the system message — never `systemGuide`/`claimsSchema`; the ASK/REPORT path is untouched. (2) `chatResponse` carries `message.tool_calls`; `finish_reason: "tool_calls"` (or a non-empty `tool_calls`) → `agent.Step{ToolCall{Name, Args}}`; `"stop"` with content → `Final`; `"length"` → the D-14 budget error; anything else → error. A tool call with unparseable arguments is a Turn error, never a silent Final. (3) Tool results go back as `role: "tool"` messages carrying the call id (the transcript shape `agent.Loop` already keeps; the builder maps `Message.Role` accordingly). (4) D-14/D-15's fields (`max_tokens`, `num_ctx`, `reasoning_effort`, `temperature`, `seed`) stay on the Code-bound request unchanged. (5) Gates (reviewer, scripted endpoint — G-CODEap: the Code-bound request body carries `tools` naming exactly the registered set and no `response_format` (mutants: drop `tools`; leave `response_format` in); G-CODEaq: a `tool_calls` answer becomes a `ToolCall` step and the loop invokes that tool, then the next request carries the `tool` message (mutants: treat `tool_calls` as empty content; drop the tool message); the existing `code_gate.go` scripted-fixture gates stay as they are — they gate the loop, this gates the provider. (6) Acceptance that no gate can give: the hand's one LIVE session (docs/08) must show at least one real tool call from gpt-oss:20b landing a real edit — recorded in the LIVE record; and run-2 is void until this is built, since every run-1 "solved" row would have been a one-turn answer with no edit. **Order:** reviewer gates G-CODEap/aq next round, builder builds, prover falsifies; this and `24CODE-P44` (in build now) both precede the re-sweep and run-2. **Reserved-set check:** not distribution, not the frozen v1.0 set, not a constitution amendment, not MBOM (the model does not change), not a live operator act. `delegated`; reopens at operator word.

## D-C8 [`surface/code`, `24CODE-P41`] — D-C5's `actMu` span covers the whole zeroize shred (sealed+staging+compute, corpus-size-dependent), not only the code-mirror half the race needed — ruled 2026-10-14 15:20, operator's session hand

**Verdict: RULE — option 2 (narrow the span), the proposer's recommendation, PLUS one piece the proposer's argument leaves open.** The prover measured (pass fifteen) that `shredHalves` runs sealed→staging→compute→code-mirror sequentially and `actMu` is held across all of it, ~0.6 s/GiB of real corpus — every `/v1/code/apply`/`revert`/`workspace`/`close` and any task waiting per G-CODEag blocks for the sum. The race `24CODE-P36` named touches only `codeRoot()`, so (1) `codeEngine.actMu` is held only around the code-mirror half's own `Destroy`+`Gone` (the same per-half wrapping D-13 already uses for `Gone`, applied to `Destroy` too), released before and not held during the sealed/staging/compute halves. (2) The gap the narrowing opens: during those earlier halves a concurrent `POST /v1/code/workspace` would now SUCCEED and register a fresh session under `codeRoot()`, which the code-mirror half then shreds seconds later — the "confusing survivor" shape `24CODE-P36` was filed on, reached by a different route. So the lock is replaced by a FLAG, not removed: `handleOperatorZeroize` sets `codeEngine.zeroizing` under `actMu` before `endSessionForZeroize` and clears it after `Shred` returns (success or failure); `openWorkspace` checks it inside its existing identity-before-`actMu` span and refuses with 503 and refusal `zeroize-in-progress` (docs/07 row; D-17). Cost: one bool, one check; no caller waits on any half. `apply`/`revert`/`close` need nothing — `endSessionForZeroize` has already ended the session, so they refuse on no-session as today. (3) Gates (reviewer, deterministic): G-CODEar — with D-13's pause lever moved to the STAGING half, `openWorkspace` during the pause is refused `zeroize-in-progress` within the G-CODEaf bound (mutant: drop the flag check → the call succeeds → RED); G-CODEas — with a fixture compute half padded to a fixed size (≥ 256 MiB, so the old span would be measurably slow), `openWorkspace` issued during the compute half returns (refused) in under 200 ms, i.e. it never waited for the shred (mutant: restore the outer-scope lock → it waits → RED); the round-24 wall-time measurement is corrected in `gates/code/CONTRACT.md` and docs/07 to say what it measured (an empty fixture) and what the real cost was (the prover's table). (4) Order: after the re-sweep and run-2 start — this is a MED availability cost during a rare operator act, not a correctness hole once the flag is in; it does not hold up the bake-off, the LIVE session or the integration build, and lands in the loop's next rounds. **Reserved-set check:** zeroize's destructive semantics are unchanged (the same halves shred in the same order); not distribution, not the frozen set, not a constitution amendment, not MBOM, not a live operator act. `delegated`; reopens at operator word.

## D-C9 [`surface/code`, `24CODE-P47`] — the Code-bound tool set goes to the model with placeholder schemas and a loop that dies on the first tool error — ruled 2026-10-14 15:20, operator's session hand

**Verdict: RULE — the prover's fix shape made binding, in three parts, all before run-2.** `24CODE-P47` measured against the resident `gpt-oss:20b` with D-14/D-15's exact wire that `H-code-m`'s universal `{"type":"object"}` schema either burns the whole 16384-token budget with no call emitted or yields `read` with `arguments:"{}"`, which `confine(root, "")` resolves to the mirror root, `os.ReadFile` fails `EISDIR`, and `Loop.Run` treats the handler error as fatal. Ruling: (1) **Real schemas.** Every registered tool exports a JSON-schema `parameters` object with named `properties` and `required`, derived from the handler's own args struct and recorded next to it in `services/codeagent/tools.go`: `list` (no required), `read` {`path`: string, required}, `search` {`query`: string, required}, `edit` {`ops`: array of EditOp with its real fields, required}, `run_check` {`check_id`: string, required; `script`: string}. The registry carries the schema (`agent.ToolRegistry` gains it as data; the Code-bound Turn sends it verbatim) and each description names its arguments in one sentence. (2) **Tool errors are turns, not deaths.** A handler error (refusal, bad arguments, missing path, `EISDIR`, escape attempt, check failure) is returned to the model as that tool's `role: tool` result carrying `{"error": "<message>"}` and the loop continues to the next turn; `maxSteps` already bounds it. Only transport/model errors, the D-14 budget error and a cancelled context end the loop. (3) **Empty is a refusal.** `confine(root, "")` (and whitespace-only) returns an error "path required" and never resolves to the root; `read` on a directory is a tool error, not a crash. (4) **Gates (reviewer, scripted endpoint, deterministic):** G-CODEat — the Code-bound request's `tools` carry, for every registered tool, a `parameters` schema whose `properties` and `required` match a frozen table in `gates/code/CONTRACT.md` (mutants: placeholder schema on any one tool; drop `required`) → RED; G-CODEau — a scripted model that calls `read` with `{}` then `read` with a real path sees the first answered as a `tool` message carrying `error` and the loop reaches the second (mutant: handler error fatal → the second call never happens → RED); G-CODEav — `confine(root, "")` is refused (mutant: restore empty→root → RED). (5) **Acceptance no gate can give:** the hand's LIVE session (docs/08) must show a real multi-turn exchange — at least one tool call with correct arguments, one tool result returned, one edit landed — against `gpt-oss:20b`; the prover's probe class in `AUDIT-FINDINGS-2026-10-14-CODE-pass17-schema-ambiguity-kills-the-turn.md` is the hand's pre-flight, not a gate. (6) **Order:** reviewer gates next round, builder builds, prover falsifies, the hand re-sweeps; run-2 and the LIVE session wait for it — D-C7 (6) stands. `H-code-m` is thereby closed as a hole: it was never "covered downstream". **Reserved-set check:** not distribution, not the frozen set, not a constitution amendment, not MBOM, not a live operator act. `delegated`; reopens at operator word.

## D-C10 [`surface/code`, `24CODE-P48`] — an `edit` op whose `data` is absent silently empties the file: the nested `ops[]` schema is still the placeholder and the handler cannot tell "absent" from "" — ruled 2026-10-14 17:52, operator's session hand

**Verdict: RULE — the prover's fix shape made binding; precedes run-2.** `24CODE-P48` measured on the real package that `edit` with `{"op":"modify","path":"existing.txt"}` (no `data`) writes an empty file with no error anywhere — `EditOp.Data` is a plain `string`, so absent and empty are the same value, and `toolSchema["edit"]`'s `items` is the bare `{"type":"object"}` `D-C9` left to "a future amendment". That amendment is now. (1) **Nested schema, frozen.** `items` becomes `{"type":"object","properties":{"op":{"type":"string","enum":["create","modify","delete"]},"path":{"type":"string"},"data":{"type":"string"}},"required":["op","path"]}` with the description stating that `create`/`modify` REQUIRE `data` (JSON Schema cannot express the conditional requiredness in a way every engine honours, so the handler enforces it — (2)). The table joins `D-C9`'s frozen table in `gates/code/CONTRACT.md`. (2) **Presence check in the handler.** `EditOp.Data` becomes `*string` (or the handler probes the raw op object); a `create`/`modify` op whose `data` key is ABSENT is refused as a tool error naming the op index, path and the missing key, and NOTHING in that `edit` call is applied (all-or-nothing per call, as `ChangeSet` already treats one call); an explicitly present empty string is honoured as an intentional truncation; `delete` ignores `data`. Unknown `op` values are refused the same way. (3) **Gates (reviewer, deterministic):** G-CODEaw — the Code-bound request's `edit` tool carries exactly the frozen nested schema (mutants: restore the placeholder `items`; drop `required`); G-CODEax — a `modify` op with no `data` key against a seeded file returns a tool error and the file's bytes are unchanged and the `ChangeSet` records nothing (mutants: treat absent as ""; apply the other ops in the same call) — and the explicit-empty-string case is a separate subtest that DOES truncate, so the mutant that refuses both is RED too. (4) **Order:** reviewer gates and builder builds in ONE arc; the hand halts after it, re-sweeps, and starts run-2; the prover falsifies it on its next pass while run-2 is in flight (the loop is relaunched for that). `D-18` (`D-C8`, unbuilt because b65 produced nothing) follows after. **Reserved-set check:** not distribution, not the frozen set, not a constitution amendment, not MBOM, not a live operator act. `delegated`; reopens at operator word.

## D-C11 [`surface/code`, `24CODE-P50`] — at HEAD every live `/v1/code/task` is 503: the check-id wrapper re-registers the tools without their schemas and the D-17 provider refuses to construct — ruled 2026-10-14 19:51, operator's session hand

**Verdict: RULE — three items, the first before anything else.** Measured by the hand on a fresh clone of `34e4877d8` booted exactly as `eval/code_bakeoff.py` boots it: `GET /v1/code` serving `gpt-oss:20b`; `POST /v1/code/workspace` 200; `POST /v1/code/task` → **503 `code: cannot serve a verified code model: building the code-bound provider: inference: tool "edit" is registered with no schema (via plain agent.Register, not RegisterWithSchema)`**. Cause: `streamTask` builds the tool set with `codeagent.RegisterTools(inner …)` (schemas, D-17) and then `wrapCodeToolsForCheckID` (b22, D-4/D-5) copies each tool into `outer` with plain `Register`, dropping the schema; `NewOllamaCodeProvider` (D-16/D-17) rightly refuses. G-CODEap/at never saw it because they construct the provider from a `RegisterTools` registry directly, not through the handler's wrapped one. Run-2 (`ops/CODE-EVAL-evidence/run-2.txt`) is therefore VOID: 0/8 for both served entrants in 10 ms each — the first run of every task `error` (the 503), every later run `refused` (422 `named session is not the one currently open`: the driver never closes the session the errored run left open and sends no `supersedes`). (1) **Product, HIGH:** `wrapCodeToolsForCheckID` carries the schema across (`outer.RegisterWithSchema(wrapped, schema)` whenever `inner.Schema(name)` has one; a tool without one stays plain — the provider's refusal is the right behaviour and is unchanged). Gate G-CODEay (reviewer, scripted endpoint): drive the REAL `streamTask` path (`POST /v1/code/task` on the gate binary, as G-CODEaf/ag already do) and assert the request the fake endpoint receives carries all five tool schemas (mutant: wrapper uses plain `Register` → 503 → RED). This closes the class, not just the instance: the provider gate must ride the handler path. (2) **Instrument (builder, `eval/code_bakeoff.py`, `TODO-CODE-EVAL.md` amended):** every row records `status` and `detail` (the HTTP status and the first 300 bytes of the body or the SSE `error` reason) so a 0/8 is never mute again; after every task — success, error, refusal or timeout — the driver closes the session (`POST /v1/code/close` with the session it opened, per docs/07) before the next `workspace` POST, and a workspace POST that still meets an open session sends `supersedes`; gate G-CEVAL-g (scripted shape: a task that errors is followed by a close, and the next row's workspace POST succeeds; mutant: skip the close → the next row is refused → RED). (3) **Provisioning (builder):** `scripts/provision-loadout.sh gemma4:31b-it-qat …` emits digest `0f8f81209e21…` while Ollama's manifest id for that tag is `e0812a55773b…` (the manifest carries a `projector` layer; the two single-layer entrants agree with Ollama); the appliance's verify rejects the entry and the roster is empty, so the third entrant "NEVER SERVED A TASK". The script derives the digest the way the appliance verifies it for multi-layer manifests, recorded in the script's header; gate: the existing provisioning gate gains a multi-layer manifest fixture (reviewer). **Order:** (1) first (one arc: gate, build), then (2) and (3) in the same or next arc; prover falsifies; the hand re-sweeps `gates/code-eval` + `gates/code` (also closing `24CODE-P49`) and starts run-3. The LIVE session is the acceptance for (1). **Reserved-set check:** not distribution, not the frozen set, not a constitution amendment, not MBOM (the roster contents do not change; the script that reads them does), not a live operator act. `delegated`; reopens at operator word.

## D-C13 [`surface/code`, `24CODE-P57`] — D-21's tool-call echo retains every argument payload forever and nothing bounds the outgoing request against `turnContextWindow` — ruled 2026-10-15 06:35, operator's session hand (delegated)

**Verdict: RULE — both halves of the prover's fix shape, ordered, before run-4.** The prover measured (pass 21, fake engine, real `agent.Loop`→`ollamaCodeModel.Turn`) linear growth of ≈23.6 KB per `edit` turn with a 300-line file as `data`: ≈29.7K tokens by step 5 of 8 against the pinned 32,768-token `num_ctx` (D-15), with no input-side check anywhere — Ollama would then truncate the prompt silently from the front, i.e. drop the system prompt and the task, which is worse than failing. The two halves are not alternatives; each covers what the other cannot:

1. **Windowing (transcript side, `services/agent/loop.go`):** once a tool call has been answered and at least one later model turn has been made, the echoed `tool_calls[].function.arguments` of an `edit` op is replaced by the same op with `data` reduced to a reference string (`"<data: N bytes, applied; read the file to see it>"`), and any `role: tool` result older than the two most recent exchanges is capped at a fixed byte budget with an explicit `…[truncated M bytes]` tail. The most recent exchange is always carried whole; `tool_call_id` pairing (D-21) is never broken by the windowing — ids and names stay, only payload bodies shrink. Property: a loop of `codeMaxSteps` edits on a file of size S sends O(S) bytes per request, not O(S·steps).
2. **Pre-send bound (wire side, `services/inference/ollama_code.go`):** before every request the provider estimates the prompt in tokens (conservative `len(bytes)/3`) and refuses to send when `estimate > turnContextWindow − maxTurnTokens` (the output reserve D-14 already pins), returning a visible Turn error `inference: request would exceed the context budget (N est. tokens > M)`; the agent loop ends the task with that as its terminal `detail` (the row-level `status/detail` from D-C11 carries it). Never a silent truncation, never a retry with a smaller window.

**Derivations the builder does not get to make:** the byte budget for old tool results is a named constant next to `maxTurnTokens` (the reviewer picks it; 4 KB is the hand's suggested default); the estimate divisor is 3, not 4 (the prover's 4-bytes/token heuristic under-counts code). Gates: a multi-round fake-engine gate that drives ≥5 `edit` rounds with a ≥20 KB `data` and asserts the request size plateaus (window) and that a forced over-budget transcript yields the visible error (bound), each with a mutant. Order on the acceptance path: `24CODE-P56` (b74's rebuild, accept) → this → `24CODE-P55` → hand sweeps → run-4. Run-4's fixtures are small, so this does not change run-4's numbers, but it is on the L3.9 acceptance path and the LIVE session (docs/08) will edit real files.

**Delegated; reopens at operator word.**

## D-C14 [`surface/code`, `24CODE-P58`] — does the `run_check` fix surface sandbox stderr to the model, given `docs/01-ARCHITECTURE.md` §8's frozen "never a raw traceback" invariant? — ruled 2026-10-15 08:40, operator's session hand (delegated)

**Verdict: RULE — option 1, the proposer's (r79) recommendation: sanitize, never surface raw.** `docs/01` §8 stands as written; the hand does not reinterpret it (option 2) and does not leave the measured failure mode in place (option 3: four identical fruitless retries, hand probe 07:20). What the model gets back from a failed check is a DIAGNOSIS, not a terminal: the sandbox wrapper (`wrapperFor`'s generated Python, `services/codeagent/check.go`) catches the exception itself and reports (a) the exception TYPE and its top-level message, one line, no frames, no file paths, no source lines — e.g. `AssertionError: 5 != -1`, `ImportError: No module named 'calc'`, `SyntaxError: invalid syntax (line 3)` (a line NUMBER within the checked file is allowed; a path is not); (b) for `python.unittest`, the counts `ran N, failures F, errors E` plus the first failure's test name and its one-line assertion message; (c) a `truncated` marker when the one line exceeds a named cap (the reviewer picks it; 512 bytes suggested). All of it fenced as untrusted exactly like `stdout`. The interpreter's own uncaught-exception path must never be the thing that writes stderr: the wrapper owns the last `except`. `cappedWriter`'s stderr capture stays "NEVER surfaced" verbatim — the diagnosis is produced by the wrapper on stdout-side JSON, not read back from stderr, so the invariant and the comment both remain literally true.

**Gate shape (reviewer):** a sandbox-level gate that runs a script raising an exception with a frame-bearing traceback and asserts the tool reply contains the type+message line and contains NO `Traceback`, no `File "`, no absolute path; a `python.unittest` subcase asserting counts + first failure; mutants for each. Order: D-24 items 1+2 (G-CODEbe/bf, b76 building) → this (D-24 item 3) → `24CODE-P55` → hand sweeps → run-4.

**Delegated; reopens at operator word.**

## D-C15 [`surface/code`, `24CODE-P62`] — finishing: the step cap must not swallow a completed task, and the windowing reference must not read as "not done" — ruled 2026-10-15 14:10, operator's session hand (delegated)

**Verdict: RULE — two small properties, measured by the hand on b81's uncommitted build (patch at `/tmp/hand-probe/b81-uncommitted.patch`, applied to a clone of 37ae70e4c, raw wire after `MARK8` in `/tmp/hand-probe/proxy.log`).** With P62 items 1+2 as b81 built them the model now keeps every argument, edits correctly, gets `python.unittest` to pass, and at turn 7 reasons "We need to produce final answer: summary of what we did and why" — then spends turns 7 and 8 re-reading and re-checking and hits `maxSteps=8` with `finished: false`. Two causes, both in the loop, neither in the model:

1. **The reference text.** b81's placeholder for a superseded `edit` payload reads `"[omitted: data applied earlier, tool_call_id … op 0]"`; the model's turn-6 reasoning: "data: [omitted: …]. That seems wrong. We didn't actually modify the file." — it reads *omitted* as *not done* and re-edits. Property: the reference is a VALUE that states the fact, with no word that can be read as a negation — `"<applied: N bytes to <path>>"` — and nothing else (no tool_call_id, no "earlier", no "omitted").
2. **The last turn.** When the loop reaches `maxSteps` it makes ONE more model turn with the same transcript, `tool_choice: "none"` (no `tools` offered), and a final user turn: `"You have used all tool steps. Write the plain-text summary of what you did and why now."`. If the model returns content, the task finishes with `finished: true` and `reason: "summary after step cap"`; the `change_set` and `checks` are whatever the loop already has; the row-level `detail` names it so the bake-off can tell a cap-summary from a voluntary finish. If it returns no content, the terminal stays `step_cap` as today. This turn does not count as a step and may not call tools, so it cannot loop.

**Gates (reviewer, fake engine):** (1) the windowed `edit` argument carries exactly the value shape above and no `tool_call_id`/`omitted`; (2) a transcript driven to the cap gets exactly one extra request with no `tools` key and `tool_choice: "none"`, and content → `finished: true` + the named reason, no content → `step_cap`. Mutants for each. Builder: with b82's commit of b81's work. Order: these two, then the live end-to-end gate (P62 item 3), then the hand halts, sweeps, and starts run-4. Not a change to `codeMaxSteps`.

**Delegated; reopens at operator word.**

## D-C16 [`surface/code`, integration] — bring `main` into `surface/code` before the hand-off: merge direction, conflict policy, what must be green, what is NOT done here — ruled 2026-10-15 20:25, operator's session hand (delegated)

**Context.** The code surface is complete to its own definition of done: L3.9 CODE verb accepted (r39), L5.8 wire gates green + SwiftUI built, Q-CODE-EVAL run-4 recorded (`ops/CODE-EVAL-evidence/SUMMARY-run-4.md`: gpt-oss:20b 32/40, gemma4:26b 35/40), one LIVE session by the real model (`ops/CODE-LIVE-evidence/`, 15c798447), D-C15 accepted (r87/r88), `24CODE-P62`/`P66` closed r88, `P65` built b86 (156d9e62a) awaiting its reviewer round. `main` has moved 444 commits past the merge-base `ce5a91aab` (r342 at ffa0394f7); `surface/code` 415. Fourteen files are touched on both sides (`OPEN-FINDINGS.md`, `api/prompts/prompts.go`, `api/wire/wire.go`, `cmd/scd/main.go`, `docs/00-PRODUCT.md`, `docs/07-APP-API.md`, `gates/antipattern/g_a03_ledger_test.go`, `ops/conductor/{ADDENDUM,DECISIONS-LOG,DECISIONS-PENDING,DIGEST-20261011,DIGEST-20261012}.md`, `services/inference/ollama.go`, `superConductor/Shell.swift`). (Earlier hand notes called this step "D-C12"; that id was consumed by the retracted P51 proposal in `DECISIONS-PENDING.md`, so the integration ruling is D-C16.)

**Verdict: RULE.** (1) **Direction:** `main` is merged INTO `surface/code` here (`git merge --no-ff main`), in this worktree, by the hand. `surface/code` → `main` and any push are the operator's (reserved set, ADDENDUM §2) — the main-tree conductor schedules that merge from `ops/conductor/MERGE-PROMPT-surface-code.md`. (2) **Conflict policy:** ledgers (`OPEN-FINDINGS.md`, `DECISIONS-LOG.md`, `DECISIONS-PENDING.md`, `ADDENDUM.md`, digests) keep BOTH sides, rows/entries in their own files' order, no row rewritten; code-surface files (`cmd/scd/code.go`, `services/codeagent/**`, `services/agent/**`, `gates/code*/**`, `docs/design/L3.9*`, `eval/code-bakeoff/**`) take `surface/code`; main's own arcs' files take `main`; the five shared code files (`api/wire/wire.go`, `api/prompts/prompts.go`, `cmd/scd/main.go`, `services/inference/ollama.go`, `superConductor/Shell.swift`) are merged so BOTH sides' features survive, then rebuilt — a wire-hash change is expected and recorded, never papered over. (3) **Green before hand-off:** `go build ./... && go vet ./...`; `go test ./...` (non-gate); gates `L3.9`, `code`, `code-eval`, `L5.8` with `-tags 'gate livegate'`; `scripts/citations.sh --check`, `scripts/lineage.sh --check`, `TestG09`; both mutant sweeps (`gates/code-eval`, `gates/code`) on a clean clone of the merge commit; Release build `xcodebuild -project superConductor.xcodeproj -scheme superConductor -configuration Release -derivedDataPath "$PWD/build/dd" build`. A red that is a merge artefact is fixed by the hand in a follow-up commit on `surface/code`; a red that is a pre-existing `main` failure is recorded (CODE-TREE + the merge prompt), not fixed here. (4) **Not done here:** no push; no notarise/install; no model pull; no roster/MBOM change; `main` itself is not touched; L5.8 LIVE acceptance (the SwiftUI read) stays the operator's.

**Delegated; reopens at operator word.**
