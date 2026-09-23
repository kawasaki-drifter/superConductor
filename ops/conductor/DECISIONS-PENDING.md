# DECISIONS-PENDING — questions filed by conductor lanes, cleared by the adjudicator

Form per item (under OPEN): `### D-<n> — <question>` · **Options:** · **Recommendation:** · **Proposer:** role, date.
Proposer never equals decider. Reserved-set items still get filed here; the adjudicator PARKS them.

## OPEN

### D-21 — `CONDUCTOR_ROLE` does not propagate to Agent-tool-spawned subagents; how should role-scoped conductor writes (e.g. landing an adjudicator ruling into `DECISIONS-LOG.md`) be executed from an interactive, non-`conduct.sh`-spawned session?

**Context:** `ops/CONDUCTOR-RUNBOOK.md`'s "Interactive use without the driver" section states that in any
Claude Code session, delegating a phase to a subagent ("the same lanes exist as subagents") gives it "a
fresh context" for that role — implying this is a valid substitute for `conduct.sh` spawning a separate
labelled process. Measured false, twice now, for anything `scripts/hooks/guard-paths.sh` gates on
`CONDUCTOR_ROLE`: (1) the session that produced `ops/conductor/D-20-RULING-STAGED.md`, invoked per
`PROMPT-DECIDE.md` as adjudicator, had `guard-paths.sh` report its `CONDUCTOR_ROLE` as `reviewer`; (2)
`REVIEW-r214` delegated the same D-20-landing task to a fresh Agent-tool subagent explicitly typed
`adjudicator`, and that subagent's own `CONDUCTOR_ROLE` also reported `reviewer` — identical to the
parent session's. The env var is fixed per top-level process/session, not per persona or `subagent_type`;
Agent-tool subagents inherit the parent's environment rather than getting a role-scoped one. Effect: `D-20`
cannot land in the canonical `DECISIONS-LOG.md` from within this interactive session by any means the
addendum permits (no `CONDUCTOR_OVERRIDE` — that is the operator's own bypass, not this role's to invoke),
and `24EVAL-P2` stays reopened on that account alone.

**Options:**
1. Correct the runbook: interactive subagent delegation is valid for ordinary gate/build/investigation
   work, but NOT a substitute for a true `conduct.sh`-spawned process when the task requires a specific
   `CONDUCTOR_ROLE` that `guard-paths.sh` enforces (adjudicator writes to `decisions-log.md`, and by the
   same shape any future role-scoped path). Such writes wait for the real driver or the operator.
2. Extend `guard-paths.sh` (or the harness) to derive `CONDUCTOR_ROLE` from Agent-tool subagent identity
   (e.g. `subagent_type`) rather than only the process env var, restoring the interactive delegation
   pattern the runbook currently (incorrectly) documents as working.
3. Leave as-is, undocumented; treat each future instance as a fresh surprise.

**Recommendation:** Option 1 — narrowest, ships now as a documentation correction, no mechanism change,
and doesn't risk widening what a persona-labelled-but-not-role-labelled context can write. Option 2 is
legitimate separately-scoped follow-on work if the interactive pattern is valuable enough to fix
mechanically, but is a builder/reviewer unit of its own (gate-first, per the standing discipline), not a
same-turn fix. Not ruling this myself — proposer never equals decider, and this question is itself about
who may decide what from where.

**Proposer:** reviewer, 2026-09-23.

(D-20 ruled 2026-09-23 — option 3 adopted, the proposer's own tentative recommendation, independently
re-weighed rather than defaulted to: `gates/eval-runner/CONTRACT.md` §3 and `docs/design/eval-runner.md`
corrected in place today (reviewer-owned, not constitution, not `gates/**`-write-denied to reviewer) from
"mechanically impossible" to the true, narrower claim — EV2 proves the input set was committed at HEAD
before grading, not that the committing actor/session differs from the grading one; verified independently
against the CONTRACT's own accepted positive control and a live `git log --format='%an <%ae>'` census
showing one shared identity across all conductor roles today. `docs/00-PRODUCT.md` §6's 2026-09-23 row
(constitution, mechanically denied to every conductor role) is staged as a prepared-diff at
`ops/conductor/prepared-diffs/D-20-docs00-eval-runner-ev2-correction.md` for the operator to apply. A
bounded commit-age-gap predicate (option 1's mechanism) is named as optional, separately-scoped follow-on
work, not required to close this D-item. **Procedural note:** this ruling's authoring session's
`CONDUCTOR_ROLE` was mechanically reported as `reviewer` by `guard-paths.sh`, not `adjudicator`, when
writing `DECISIONS-LOG.md` (adjudicator-only per D-19) — per that same rail, the session did not override
and instead staged the full ruling text at `ops/conductor/D-20-RULING-STAGED.md` for a correctly-labelled
adjudicator session or the operator to append verbatim to `DECISIONS-LOG.md`; see that file for the full
ruling text and grounds — see DECISIONS-LOG.md once landed)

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
