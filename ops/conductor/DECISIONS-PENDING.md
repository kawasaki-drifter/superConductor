# DECISIONS-PENDING — questions filed by conductor lanes, cleared by the adjudicator

Form per item (under OPEN): `### D-<n> — <question>` · **Options:** · **Recommendation:** · **Proposer:** role, date.
Proposer never equals decider. Reserved-set items still get filed here; the adjudicator PARKS them.

## OPEN

### D-C14 [`surface/code`, `24CODE-P58`] — does the `run_check` fix surface sandbox stderr to the model, given `docs/01-ARCHITECTURE.md` §8's frozen "never a raw traceback" invariant?

`24CODE-P58`'s own "fix shape" (operator's hand, 2026-10-15 07:20) names, as item 2, that `run_check`'s
error reply should carry "the sandbox's stderr (fenced as untrusted like stdout)" so a model that wrote
code the jail cannot run learns WHY, instead of the one generic `Notice` every failure gets today
("the generated code raised an error and produced no result", `services/sandbox/sandbox.go`). That same
file's own comment on the capture itself reads: `stderr := &cappedWriter{max: 8 * 1024} // captured for
outcome classification; NEVER surfaced`. `docs/01-ARCHITECTURE.md` §8 independently freezes this as a
named invariant: *"never a raw traceback (a stack trace is a terminal leaking through 'no terminal,
ever')."* Python's own stderr on an uncaught exception IS a traceback under any ordinary reading, so
surfacing it as written would directly contradict a frozen, operator-pen-only architecture doc — this
role may not relax that on its own reading of one finding's prose (`ops/conductor/ADDENDUM.md` §2: the
constitution docs are reserved). This round (`r79`) gated `24CODE-P58`'s other two items (G-CODEbe:
wire-rendered check-id/script-path contract; G-CODEbf: named pre-jail refusal + mirror file listing for
a missing script) without touching this one.

**Options:**
1. **Sanitize, don't surface raw.** `RunCheck`/the sandbox classify the exception's TYPE and top-level
   message (e.g. `"AssertionError: expected 7, got 5"`, no frames, no file paths, no surrounding
   context lines) and carry THAT in the tool's error reply/Notice — richer than today's one-size
   message, short of anything `docs/01` §8 would call a traceback. Requires the sandbox wrapper
   (`wrapperFor`'s generated Python, `services/codeagent/check.go`) to catch and classify rather than
   let the interpreter's own uncaught-exception path print a full traceback to stderr at all.
2. **Surface stderr verbatim, fenced as untrusted, as `24CODE-P58` originally names it.** Treat
   `docs/01` §8's invariant as about citations/evidentiary leakage (the sandbox's OWN surrounding
   section is about generated-code RESULTS never being laundered into facts), not about a tool's
   own diagnostic channel back to the model that is driving it — i.e. read "terminal" narrowly as
   "a human-facing transcript," not "any text a model ever sees." Risks: this reading is not
   obviously the one `docs/01` §8 intends, and once stderr is surfaced anywhere it is very easy for
   a later caller to also show it to a human, at which point the invariant has been relaxed in fact
   even if not in the letter of this one call site.
3. **Leave `run_check`'s error at today's one generic message permanently** (close this half of
   `24CODE-P58` as "won't fix, by design") — the model learns the check FAILED but never why beyond
   that, relying on the model re-reading its own edit and reasoning about it rather than reading a
   diagnosis. Cheapest, but leaves the finding's own measured failure mode (four fruitless identical
   retries) only partly addressed even after G-CODEbe/bf land.

**Recommendation:** option 1 — it is the only one of the three that both gives the model something to
act on beyond "it failed" and does not require relaxing or reinterpreting a named `docs/01` invariant;
option 2's reinterpretation is plausible but is exactly the kind of reading this role should not adopt
unilaterally, and option 3 leaves real step-budget waste on the table once G-CODEbe/bf are built.

**Proposer:** reviewer, round r79, 2026-10-15.

(D-C12 [`surface/code`, `24CODE-P51`] proposed by the reviewer, round r70, 2026-10-14, then found
ALREADY RULED by a concurrent operator's-hand session that landed mid-round (`6cbc58323`, 22:30:08 —
before this round's own first commit, `e76116e36`, 22:43:13; missed at orientation because this round's
`git log` read happened before that commit existed on the branch). The operator's hand ruled it directly
in `ops/conductor/ADDENDUM.md` rather than through this file: `24CODE-P51` folds into `D-C10` as written
— a JSON `null` value is treated as ABSENT for the presence check's purposes, same unit, no new gate id
— matching this proposal's own option 1. Reviewer: `G-CODEax` gains the `null` subtest + mutant; builder:
the raw-JSON probe treats `null` (and any non-string value) as missing. Order: `D-C11` items (2)+(3),
then `P51`, then the hand halts/re-sweeps/starts run-3. Proposal retracted here, not left open, since the
substance is already decided and leaving it OPEN would misstate the state to the next pass — see
`ops/conductor/ADDENDUM.md` §0.)

(D-C13 [`surface/code`, `24CODE-P57`] ruled 2026-10-15 06:35 by the operator's hand (delegated) — both halves: transcript windowing (superseded `edit` `data` → reference; old tool results capped) AND a pre-send token-estimate bound against `turnContextWindow − maxTurnTokens` with a visible Turn error; after P56's rebuild, before P55 and run-4 — see DECISIONS-LOG.md)
(D-C11 [`surface/code`, `24CODE-P50`] ruled 2026-10-14 19:51 by the operator's hand (delegated) — (1) `wrapCodeToolsForCheckID` carries schemas across (gate G-CODEay rides the real handler path); (2) driver records status/detail per row and closes the session after every task (G-CEVAL-g); (3) `provision-loadout.sh` digest for multi-layer manifests (gemma4:31b-it-qat); run-2 VOID, run-3 after re-sweep — see DECISIONS-LOG.md)

(D-C10 [`surface/code`, `24CODE-P48`] ruled 2026-10-14 17:52 by the operator's hand (delegated) — frozen nested `ops[]` schema (`op` enum, `path`, `data`; `required` op+path), handler presence check (`create`/`modify` without a `data` KEY is refused, all-or-nothing per call; explicit "" truncates), gates G-CODEaw/ax; one arc, precedes run-2; D-18 after — see DECISIONS-LOG.md)

(D-C9 [`surface/code`, `24CODE-P47`] ruled 2026-10-14 15:20 by the operator's hand (delegated) — real per-tool JSON schemas with `required`, tool-handler errors returned to the model as `role: tool` results instead of ending the loop, `confine(root, "")` refused; gates G-CODEat/au/av; precedes run-2 and the LIVE session — see DECISIONS-LOG.md)

(D-C8 [`surface/code`, `24CODE-P41`] ruled 2026-10-14 15:20 by the operator's hand (delegated) — option 2, narrow `actMu` to the code-mirror half, PLUS a `zeroizing` flag that makes `openWorkspace` refuse `zeroize-in-progress` (503, D-17) for the whole shred so the survivor shape cannot return by the earlier halves; gates G-CODEar/as; lands after run-2 starts, does not hold up the bake-off/LIVE/integration — see DECISIONS-LOG.md)

(D-C7 [`surface/code`, `24CODE-P46`] ruled 2026-10-14 12:53 by the operator's hand (delegated) — the prover's fix shape made binding: a Code-bound Turn sends the registered tools natively (`tools`/`tool_choice`), no `response_format`, parses `tool_calls` into `agent.Step{ToolCall}`, returns tool results as `role: tool`; gates G-CODEap/aq; precedes run-2 and the LIVE session — see DECISIONS-LOG.md)

(D-C6 [`surface/code`, `24CODE-P44`] ruled 2026-10-14 by the operator's hand (delegated, operator's word 12 Oct 07:40) — option 1, the proposer's recommendation: reviewer gates the shape (`num_ctx` + `reasoning_effort` present, non-default, identical across calls), builder derives and records the frozen values in docs/07 as D-15 under constraints (reasoning `"high"` per the model review line 137; `num_ctx` power of two, measured, default 32768; `maxTurnTokens` RE-DERIVED to cover high-reasoning tokens, default 16384); the hand verifies `n_ctx_slot` on the box in run-2; this precedes run-2 — see DECISIONS-LOG.md)

(D-C5 [`surface/code`, `24CODE-P36`/`24CODE-P37`] ruled 2026-10-14 by the adjudicator (delegated) —
option 1, the proposer's own recommendation, independently re-weighed: `handleOperatorZeroize`'s shred
step holds `codeEngine.actMu` for its FULL span, through `Destroy` AND `Gone`, not only through
`endSessionForZeroize`'s return, closing the confusing-survivor-response shape at the lock the same way
D-C2/D-C3/D-C4 each chose to tighten a race rather than document it as intended. Consideration against,
stated and weighed: holding `actMu` across the full shred walk is the kind of broadened lock span
`24CODE-P27`/D-C2 were careful to scope narrowly elsewhere in this file; the reviewer lane measures
`Destroy`/`Gone`'s wall time against a realistic corpus as part of landing the fix and files fresh if it
is large. Staged verbatim at `ops/conductor/D-C5-RULING-STAGED.md` pending a `conduct.sh`-spawned
adjudicator session landing it into `DECISIONS-LOG.md` (this session's `CONDUCTOR_ROLE` was not
`adjudicator`, the `D-20`/`D-21` interactive-use gap `ops/CONDUCTOR-RUNBOOK.md` already names). See
DECISIONS-LOG.md once landed; `OPEN-FINDINGS.md` `24CODE-P37` records the binding now.)

(D-C4 [`surface/code`] ruled 2026-10-13 by the adjudicator (delegated) — option 2, `D-C3`'s own option 2
with its site count corrected rather than reversed: `24CODE-P35`'s ruling prose ("while a session is open,
a request must name it in `supersedes` or it is refused `422`") carves out no exception for sites a prior
filing didn't enumerate, and narrowing now on the strength of a bigger-than-estimated diff, with no new
grounds the rule itself is wrong, would ship exactly the partial identity discipline `D-C3` already named
as the defect. The 33/58 figure is not 33 independent sites — `TestCode`'s shared top-level session
carries one missed site's wrong state forward serially — so the real correction is "at least seven sites,
census not yet exhaustive," not an order-of-magnitude scope increase. Reviewer lane: exhaustive census of
every bare-`{path}` workspace switch sent while a session is open (not only the six `D-C3` named plus
`GCODEm`'s), fix `GCODEai_e`'s own fixture bug (`folderB` never gets `a.py` written into it) in the same
pass, re-verify all amended subtests RED under the current tolerant product code; builder flips
`openWorkspace` to the total form only once all of that lands together in one round. See DECISIONS-LOG.md)

(D-C3 [`surface/code`, `24CODE-P35`] ruled 2026-10-13 23:06 by the operator's session hand — OPTION 2, not
the proposer's recommendation. The rule is the ruling's own wire text, not only its five scenarios: while a
session is open, a workspace switch must name it in `supersedes` or it is refused. A rule that leaves the
open-and-absent cell unobserved is the partial identity discipline that produced `24CODE-P34` in the first
place (`24CODE-P12` covered five routes and left two). The reviewer amends the six frozen subtests to pass
`supersedes` naming the session they in fact supersede — a change to the fixtures' request shape, not to the
properties they certify or the product mutants that certify them; the operator's full sweep after this
round re-verifies every mutant at once. The missing-supersedes subtest stays. See DECISIONS-LOG.md)

(D-C2 [`surface/code`, `24CODE-P27`] ruled 2026-10-13 by the operator's session hand — NO: a running
task does not make `POST /v1/code/workspace` or `POST /v1/code/close` answer `409`. `G-CODEp` stands;
ending a session is the operator's only way to stop a task and must always work. What `24CODE-P27`
measured for a task is narrower than the task itself: the jailed subprocess of the task's own
`run_check` tool call. The rule for that, and for zeroize, is in `OPEN-FINDINGS.md` `24CODE-P28`:
ending a session WAITS for any jailed process of that session to exit (bounded by the jail's own wall
limit) before the mirror is removed or shredded, and lets no new one start. The proposer's `G-CODEaf`
(`409 check-running` on workspace and close while an operator-started check is in flight) is accepted as
gated. See DECISIONS-LOG.md)

(D-C1 [`surface/code`, `24CODE-P23`] ruled 2026-10-13 04:50 by the operator's session hand — option 1, the
proposer's own recommendation, and the wire-shape answer it asked for: REFUSE, never wait. The ruling had
already been filed as `OPEN-FINDINGS.md` `24CODE-P24` (`44f5dcee8`, 04:05) while the proposer's round was
running, so the two crossed. A session does one of task · check · apply · revert at a time: a check in
flight makes task, apply, revert and a second check answer `409` `refusal: "check-running"`; a task in
flight makes `POST /v1/code/check` answer `409` `task-running`; a check cannot start while an apply or
revert holds `actMu`. `docs/07` is amended to match. Option 2 (apply from a frozen snapshot) is not
taken: it reopens a frozen `gates/L3.9` signature. The gate and its lever are in the `24CODE-P24` row.
This item is numbered D-C1 by its proposer and is unrelated to `AWAITING-OPERATOR.md`'s D-C1 — see
DECISIONS-LOG.md)

(D-28 ruled 2026-10-11 — a refined option 2 adopted, AGAINST the proposer's own recommendation (option
3): the harness seeds the fixture rows directly into the sqlite file by raw SQL before/alongside boot —
mirroring `ingestion/corpus.py`'s own insert, done while "the system is not serving" exactly as
`store.go`'s own doc already describes — rather than adding any new insert method to `knowledge.Store`
under any build tag. This avoids extending `docs/08 §3`'s reviewer-authored, component-scoped
`ModelProvider` carve-out to a second, structurally different component (the store `docs/01 §8`'s
read-only invariant protects against sandboxed generated code) without a dedicated decision — unneeded,
since a fully in-delegation alternative exists that never raises the question. Also avoids literal
option 2's problem (a real `--corpus`/`SC_LIVE=1` ingest, which would wrongly promote X4 out of
CONTRACT §0's scripted-fixture tier). Bound to the reviewer lane: implement in
`gates/L3.8/harness_l38_test.go`. `knowledge.Store`'s exported surface is untouched — see
DECISIONS-LOG.md)

(D-27 ruled 2026-09-25 — option 3 adopted, AGAINST the proposer's own recommendation (option 1): a
fully in-delegation path exists and does not need to park on "access only the operator has" — the
gate's own CONTRACT §0 already names generator-side exclusion as an acceptable fix, and `eval/
phase2_corpus_pairs.py` already runs successfully against the reachable `HOLE-1`-rebuilt `CORPUS_DB`
with no `D-26`-shaped tooling gap. Builder regenerates a corrected sample (excluding the 8 eval-case
chunk ids) under a path OUTSIDE any `*-evidence/` directory; the contaminated `ops/24RETR-P21-evidence/
phase2-corpus-pairs-sample4000.txt` is NOT edited or deleted, staying an honest record of the leaked
run; reviewer lane repoints `gates/retrieval-corpus-disjointness`'s CONTRACT/test at the new artefact
and re-verifies `G-RCD-a` green. Option 1 rejected: hand-editing frozen evidence to green a red gate is
the exact failure `guard-paths.sh`'s own message names ("falsifies the record"), not merely a wall to
route around via the operator's hand, and no operator access was actually needed once checked. Option 2
foreclosed (tool-permission grant, not a docs/ call). Option 4 rejected (never stall). `24RETR-P25`
stays OPEN pending both binds landing — see DECISIONS-LOG.md)

(D-26 ruled/split 2026-09-25 — option 4 REJECTED (never stall); option 3 REJECTED, D-25 not reopened (the
tooling gap is an execution fact, not new grounds against D-25's process reasoning); the tooling-bootstrap
choice (options 1/2) PARKED to `AWAITING-OPERATOR.md` under this id, recommending option 1 — same "access
only the operator has" shape as `D-7`/`D-22` Part B/`D-24`; the named-but-unresolved student-architecture
question RULED, delegated to the builder lane as ordinary build-phase judgement, bound by the full-lineage
invariant (the distilled student is a trust-path component, so its base checkpoint's own backbone/teacher
lineage must be sighted clean before fine-tuning spend) and a recording obligation in
`TODO-24RETR-P21-builder.md` — the bake-off's own closing note (`eval/verifier-bakeoff/BAKEOFF-RESULTS.md`,
"Phase 1 has no shippable candidate") confirms no bake-off candidate is a pre-validated base to default to
— see DECISIONS-LOG.md)

(D-25 ruled 2026-09-24 — option 2 adopted (a new corpus-scale claim-generation pipeline over
`corpus-deploy-flat` in full), the proposer's own tentative recommendation, independently re-weighed rather
than defaulted to; option 4's concern checked and found not to hold — `corpus-deploy-flat` is already the
standing real corpus every prior leg of this campaign used, so "the whole corpus" names nothing hidden.
Five bindings: (1) full-corpus scope, no subset without a reason; (2) the false/negative arm MUST reuse the
existing, already-gated `perturb_classes()` rather than a forked generator, same shared-generator discipline
as `D-22`; (3) the `retrieval_text`-never-a-premise invariant enforced BY the script, not trusted to caller
discipline; (4) per-row JSONL persistence from the first run, closing the folded-in sub-finding; (5) no new
`gates/` unit for the generation pipeline itself (matching this campaign's other one-off `eval/` harnesses),
but the already-standing requirement that the eventual model swap into `services/entail`/`cmd/scd-entail`
needs its own gated unit is restated, not relaxed. The illustrative "30-80k pairs" figure is NOT bound as a
target — traced to a chat-lane reviewer note never adopted as a spec by `D-4`'s ratification — the builder
measures real corpus-walk yield and reports it. A short pointer note appended to the `24RETR-P21`
OPEN-FINDINGS row — see DECISIONS-LOG.md)

(D-24 parked 2026-09-23 to `AWAITING-OPERATOR.md`, recommending option 1 (operator runs the one `git reset`
command interactively) as the immediate unblock. Option 2 (widen `.claude/settings.json`'s allow-list as a
standing fix) NOT ruled either way — independently reproduced the same permission-layer refusal a fourth
time, then re-derived `D-7`'s own precedent that a tool's permission grants are "the harness's consent
model, not a docs/ authorization I can issue by ruling," so option 2 is left for the operator's own word,
not decided or deferred as a bound task — see DECISIONS-LOG.md)

(D-23 ruled 2026-09-23 — the priority question ruled MOOT: the builder lane independently landed the real
fix same-round, before this ruling was written (`38e4158d6`, `set -m` before the backgrounding line),
independently re-verified green (`TestGEV7_SurvivesGroupKill` now PASSES). The docs/00 prepared-diff
question ruled to APPLY (same shape as `D-20`/EV2, re-derived independently, option 3 rejected); staged at
`ops/conductor/prepared-diffs/D-23-docs00-eval-runner-ev7-correction.md`, awaiting the operator's apply,
no separate `AWAITING-OPERATOR.md` row added (matches `D-20`'s own precedent). `24EVAL-P3` stays OPEN in
OPEN-FINDINGS.md — green tests are not acceptance; the reviewer's mutant pass against the new mechanism is
still owed — see DECISIONS-LOG.md)

(D-22 ruled 2026-09-23 — SPLIT verdict. Part A (RULED): the proposer's option 3 adopted for its unblocked
half — reviewer lane widens the shared `perturb()` negative-generator (decrease branch + a non-numeric
substitution class) now, gate-first with a recorded mutant, in parallel with Part B, before the `HOLE-1`
live pipeline re-runs it. Part B (PARKED to `AWAITING-OPERATOR.md`, same id): the sandbox-exception /
operator-run request (options 1/2) for the actual `corpus-p19-copy.db` rebuild — same shape as `D-7`, no
`docs/` grounds to prefer 1 over 2, recommending option 1 sequenced after Part A lands. Option 4 NOT
adopted — `D-18` stands, not reopened, no new grounds supplied — see DECISIONS-LOG.md)

(D-21 ruled 2026-09-23 — option 1 adopted, the proposer's recommendation, independently re-weighed and
executed directly: `ops/CONDUCTOR-RUNBOOK.md`'s "Interactive use without the driver" section corrected in
place to state that Agent-tool subagent delegation is not a substitute for a true `conduct.sh`-spawned
process for any `guard-paths.sh` role-scoped write. Option 2 (derive role from `subagent_type`) REJECTED
outright, not deferred — a caller-supplied persona label is not a verified identity and trusting it would
turn the rail's fail-closed defect into a fail-open bypass of the exact shape `D-19` exists to prevent —
see DECISIONS-LOG.md)

(D-20 ruled 2026-09-23, landed in DECISIONS-LOG.md 2026-09-23 by a correctly-labelled adjudicator session
(this one) — option 3 adopted, the proposer's own tentative recommendation, independently re-weighed
rather than defaulted to: `gates/eval-runner/CONTRACT.md` §3 and `docs/design/eval-runner.md` corrected in
place (reviewer-owned, not constitution, not `gates/**`-write-denied to reviewer) from "mechanically
impossible" to the true, narrower claim — EV2 proves the input set was committed at HEAD before grading,
not that the committing actor/session differs from the grading one. `docs/00-PRODUCT.md` §6's 2026-09-23
row (constitution, mechanically denied to every conductor role) is staged as a prepared-diff at
`ops/conductor/prepared-diffs/D-20-docs00-eval-runner-ev2-correction.md`, still awaiting the operator's
apply. A bounded commit-age-gap predicate (option 1's mechanism) is named as optional, separately-scoped
follow-on work, not required to close this D-item — see DECISIONS-LOG.md)

(D-19 ruled 2026-09-23 — option 2 adopted, the proposer's own tentative recommendation, independently
re-weighed rather than defaulted to: `ops/conductor/decisions-log.md` becomes adjudicator-write-only in
`guard-paths.sh` (role-scoped allow-list of one, alongside the existing constitution/gates/markdown-only
rails), bound to the reviewer lane to implement gate-first with a mutant; a census of the file's own
15-commit history confirmed option 2's precondition (no lane has ever written legitimate non-ruling
content there) — see DECISIONS-LOG.md)

(D-18 ruled 2026-09-23 — option 2 adopted, independently re-derived by a fresh adjudicator context after
the original working-tree draft was found compromised (written by a builder-role session, filed as
`24CONF-P21` HIGH) and discarded in full: the spot-check's 50-pair negative arm does NOT satisfy
Finding-2's leg (a) on its own; `24RETR-P21` Phase 1 stays open on that leg until the 120-control
wrong-value instrument is re-run on the clean pair (`HOLE-1`'s `corpus-p19-copy.db` rebuild via a P19
`goldrun-v2` re-run — ordinary, if heavy, builder-lane work, not a reserved-set act) or an explicit
operator waiver is separately ruled; Phase 2 does not start on Item 1 alone — see DECISIONS-LOG.md)

(D-17 ruled 2026-09-22 — option 1 REJECTED; a scoped option 2 adopted: all seven `a03Ledger` rows stay,
reviewer lane corrects the citation from `docs/04` #11/#12 to the ledger's own `24HOME-P1` convention
(already correct at the file's own line 21, wrong at lines 92/118/180/215); `PremisesCertified` specifically
is not to be deleted on this finding — see DECISIONS-LOG.md)

(D-16 ruled 2026-09-21 — option 1 adopted, the proposer's recommendation, executed directly rather than
merely bound to a lane: `OPEN-FINDINGS.md`'s rules section amended in place to state the 2026-07-28
Status-closure delegation's actual terms, superseding the stale 2026-07-23 "Dave sets `Status`" line that
caused the drift — see DECISIONS-LOG.md)

(D-15 ruled 2026-09-21 — option 2 adopted, AGAINST the proposer's recommendation (option 1): `H-L57-1`
(P2/P7/P8/P9's undeclared backend fields on `/v1/status`, `/v1/roster`, `/v1/library`, the provision
verbs) stays out of `gates/L5.7`'s scope, named holes, ships absent/placeholder; the wire-contract
question routes to a `docs/07`-style amendment, prepared-diff staged for operator commit, the same
channel that resolved H2 — see DECISIONS-LOG.md)

(D-14 ruled 2026-09-21 — option 1 adopted, the proposer's recommendation: reviewer lane extends `SBL-1`'s
baseline/exceptional discriminator into `dropsFrontedAdjunct` (the fronted+comma site's separate, untouched
gatekeeper), gate-first, mutant-proven, restoring `FPS-1`/`FPP-1` by construction; `b1T_trailing_shipped`,
`b1N`, `c5` stay honestly red and named until it lands; `G-SBL` not reopened — see DECISIONS-LOG.md)

(D-13 ruled 2026-09-21 — option 2 adopted, AGAINST the proposer's recommendation (option 1): the residual
stays OPEN, reassigned from prover to reviewer lane, which owes a fresh gate-first unit testing whether
condition (6) should carve out a nominal-value/baseline-condition-qualifier class distinct from its own
canonical exceptional-condition shape; `b1T_trailing_shipped` untouched — see DECISIONS-LOG.md)

(D-12 ruled 2026-09-21 — option 1 adopted (trim the trailing scope-adjunct clause from `G-SUP-i`/`G-SUP-j`),
bound to the reviewer lane; binding note that this does NOT by itself close `24GROUND-P36` — see
DECISIONS-LOG.md)

(D-11 ruled 2026-09-20 — option 1 adopted, top-priority prover work, filed as `24GROUND-P36` in
OPEN-FINDINGS.md; option 2 foreclosed outright as a reserved-set collision — see DECISIONS-LOG.md)

(D-10 ruled 2026-09-20, see DECISIONS-LOG.md)

(D-4 and D-5 parked to AWAITING-OPERATOR.md 2026-09-19, see DECISIONS-LOG.md)

(D-3 ruled 2026-09-19, see DECISIONS-LOG.md)

(D-6 ruled 2026-09-19, see DECISIONS-LOG.md)

(D-7 parked to AWAITING-OPERATOR.md 2026-09-19, see DECISIONS-LOG.md)
