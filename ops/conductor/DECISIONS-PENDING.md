# DECISIONS-PENDING — questions filed by conductor lanes, cleared by the adjudicator

Form per item (under OPEN): `### D-<n> — <question>` · **Options:** · **Recommendation:** · **Proposer:** role, date.
Proposer never equals decider. Reserved-set items still get filed here; the adjudicator PARKS them.

## OPEN

### D-22 — `HOLE-1` needs the sandbox disabled (or the run performed outside this session) to rebuild `corpus-p19-copy.db`; given `24RETR-P22`, is that still the right next spend?

`24RETR-P21`'s Item 2 (the 120-control wrong-value instrument, `D-18`'s bound next action) has been
blocked for three builder rounds on one mechanical fact: this session's Bash tool is sandboxed to
`/Users/dave/code/ai-root/superConductor` only. Reconfirmed this round — `ls /private/tmp/p19-measure/`
and `ls /Users/dave/code/ai-root/corpus-deploy-flat` both blocked ("may only list files in the allowed
working directories for this session"). The rebuild needs both paths plus a long-lived `scd` process
outside the repo tree for a real ~78-minute live pipeline run (`ops/24RETR-P19-evidence/goldrun-v2/
run-after-only.sh`) against real corpus data and real `ollama` models. No conductor-lane tool config
can grant itself this — it is the same shape as `D-7` (harness refused the write; only the operator
holds the scope). Prior rounds asked for this "go/no-go" only in `TODO-24RETR-P21-builder.md` and
`REPORT-24RETR-P21-phase1-cleanpair-builder.md`, never in this file — the channel the operator actually
watches — so it has sat unanswered without ever reaching `AWAITING-OPERATOR.md`. Filing it properly now
per ADDENDUM §1 rather than leaving it buried.

Separately, the auditor filed `24RETR-P22` (MED) this cycle: the negative-value generator the blocked
instrument would run (`perturb()`, byte-identical across `build_spotcheck_sample.py` and the
`judge_probe*.py` variants) only ever exercises two of its three branches in practice (`year N->N+3`,
`section N->N+1`) — no decrease, no entity/name swap, no non-numeric wrong value. Paying the sandbox/
live-pipeline cost to re-run it unmodified would buy more statistical power on the same narrow shape,
not the broader wrong-value coverage Finding 2's "≤2%% false-accept" criterion implies it's measuring.

**Options:**
1. Operator runs (or delegates) `run-after-only.sh`/`run-pipeline.sh` themselves outside any sandboxed
   conductor session, and hands the rebuilt `corpus-p19-copy.db` (or the instrument's resulting output)
   back to the loop.
2. Operator grants an explicit, scoped sandbox exception for one conductor session to run the live
   pipeline against paths outside the repo root, with a named end condition.
3. Defer the rebuild: widen the shared `perturb()` negative-generator first (add decreases and at least
   one non-numeric substitution class, per `24RETR-P22`'s own "shape of the fix" note — explicitly
   reviewer/operator's call, not this lane's to decide unilaterally), THEN spend the live-run cost on
   the broadened instrument. This half is ordinary, unblocked reviewer-lane work with no sandbox
   dependency and could proceed in parallel with 1/2.
4. Waive Finding 2's leg (a) explicitly (accept the spot-check's own 50-pair negative arm as sufficient)
   — reopens and overrides `D-18`'s independently-re-derived ruling; needs a dated operator waiver line,
   not a lane decision.

**Recommendation:** 3 first (unblocked, cheap, and fixes the instrument's own measured narrowness before
spending live compute on it), then 1 or 2 for the actual rebuild once the generator is widened — running
the live pipeline twice (narrow now, broad later) is the worse ordering. Against: 3 delays Phase 1's
closure further on top of an already-long campaign; if the operator judges the two extra branches
immaterial to the ≤2% bound, 1/2 directly is faster and simpler. Not recommending 4 — `D-18` already
weighed and rejected treating the spot-check's negative arm as sufficient, on the merits, independently
twice.

**Proposer:** builder, 2026-09-23.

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
