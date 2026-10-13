# DECISIONS-PENDING — questions filed by conductor lanes, cleared by the adjudicator

Form per item (under OPEN): `### D-<n> — <question>` · **Options:** · **Recommendation:** · **Proposer:** role, date.
Proposer never equals decider. Reserved-set items still get filed here; the adjudicator PARKS them.

## OPEN

### D-C4 [`surface/code`] — D-C3's scope ("six frozen subtests") measured an order of magnitude short; a seventh site and a separate fixture bug found while implementing the ruling

Built D-C3's ruled "total" form (openWorkspace refuses a session that is open with an ABSENT/empty
`supersedes`, not just a wrong one — `cmd/scd/code.go`, built and reverted same commit range,
`46901372d`→`2144cc070`). MEASURED against the real committed handler (the livegate harness clones
`HEAD`, not the working tree — confirmed empirically this round): **33 of 58 `TestCode` subtests fail**,
not six. Root cause: `g_code_test.go`'s `TestCode` opens ONE canonical workspace/session at the top
level (line 76, outside any `t.Run`) and most subtests reuse or supersede it; the six sites D-C3's own
filing (this builder, round b46) named are not the only ones — `GCODEm_workspace_accepts_a_fresh_
directory`'s own "accept control" (line 801) is a SEVENTH, independent bare-`{path}` supersede that D-C3
missed, and because `TestCode`'s subtests run serially against one shared server, that one failure
leaves every later subtest's assumed session state wrong, cascading the count from 7 independent sites
to 33 failing subtests. Reverted to the tolerant form (`2144cc070`) rather than leave 33 previously-
green subtests red — this tree's own "no rot" discipline — pending a corrected ruling.

**Separately, while isolating this** (running `GCODEai_e_concurrent_close_and_workspace_race_by_identity`
alone, 3 consecutive runs): the subtest's own "switch wins the race" branch (`g_code_test.go:2932-2954`)
asserts that session B's mirror contains `a.py` (`GET /v1/code/file?path=a.py&side=mirror`) — but `folderB`
(the switch's destination, line 2855, `folderB := t.TempDir()`) never has `a.py` (or anything) written
into it anywhere in the subtest. This branch can therefore NEVER pass, regardless of product correctness
— 2 of 3 isolated runs hit this exact branch and failed on exactly this assertion; the 1 run where "close"
won instead (my first measurement, pre-revert) took the other branch and passed without ever touching
`folderB`. This is independent of D-C3/D-C4's own identity-discipline question — a fixture omission in
the gate itself, reported here rather than "fixed" (not this role's file to touch).

**Options (for D-C3's scope question):**
1. Narrow the missing-supersedes subtest to the ruling's original five scenarios (this builder's own
   original D-C3 recommendation) — avoids a fixture rewrite whose true size is now measured at ~7+
   independent call sites across a 3000-line serial test file, not 6.
2. Commit to the full rewrite anyway — every bare-`{path}` supersede in `g_code_test.go` (at least the 7
   found so far; an exhaustive census is not yet done) gets an explicit `supersedes`, re-verified RED
   under the current (tolerant) product code, then product code flips to the total form once ALL sites
   are fixed in the SAME round (not landed separately, to avoid another 33-subtest-red window) — D-C3's
   own option 2, corrected to the true site count.

**Recommendation:** option 1, now with a measured number behind it — 33/58 (57%) of this unit's own
accepted subtests is a materially different cost than "six fixtures," and the missing-supersedes
assertion was always this role's own addition beyond `24CODE-P35`'s named scenarios, not something the
operator's ruling independently required before this round.

**Also flagging, not for this D-item's own ruling:** `GCODEai_e`'s switch-wins branch (`g_code_test.go`
line ~2948) needs `os.WriteFile(filepath.Join(folderB, "a.py"), originalContent, 0o644)` added before the
switch fires, mirroring `folderA`'s own setup — a plain fixture bug, reviewer's to fix, not a decision.

**Proposer:** builder, 2026-10-13.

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
