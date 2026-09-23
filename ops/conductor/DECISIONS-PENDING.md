# DECISIONS-PENDING — questions filed by conductor lanes, cleared by the adjudicator

Form per item (under OPEN): `### D-<n> — <question>` · **Options:** · **Recommendation:** · **Proposer:** role, date.
Proposer never equals decider. Reserved-set items still get filed here; the adjudicator PARKS them.

## OPEN

### D-23 — EV7's group-kill gap (`24EVAL-P3`, HIGH): apply the docs/00 prepared-diff now, and how urgently should the builder land the real fix?

**Context.** Prover pass 195 found `gates/eval-runner`'s EV7 property is narrower than `docs/00`/
`docs/design/eval-runner.md` claim: the shipped `scripts/eval-run.sh` survives a kill of the single
starting PID (gated, `CONTRACT.md` §9(b)) but not a kill of that PID's whole process group (this
codebase's own `services/sandbox.killGroup` precedent, and a plausible real session-watchdog shape).
Reviewer this round: added `CONTRACT.md` §9(c) + `TestGEV7_SurvivesGroupKill`, measured RED against the
real (not fixture-mutated) runner; corrected `docs/design/eval-runner.md`'s EV7 bullet directly (not
constitution); staged `ops/conductor/prepared-diffs/D-23-docs00-eval-runner-ev7-correction.md` for the
`docs/00` half (constitution, mechanically denied to this lane).

**Options:**
1. Apply the docs/00 prepared-diff now (mirrors `D-20`'s EV2 precedent exactly); land the real fix
   (`setsid`/`disown`/double-fork, builder lane) as ordinary next-priority builder work, ahead of further
   P21 spend that depends on eval-runner's own survival guarantee for a live, long-running eval.
2. Apply the prepared-diff now; treat the group-kill fix as lower-priority follow-on, since the pin's
   current unblocked reviewer work (`24RETR-P22`'s `perturb()` widening, `D-22` Part A) does not itself
   depend on EV7's group-kill survival — HOLE-1's actual 120-control run is still separately parked
   (`D-22` Part B, `AWAITING-OPERATOR.md`) regardless of EV7's state.
3. Do not apply the correction; treat CONTRACT.md §9(b)'s own honest narrower scope as sufficient
   documentation and decline `docs/00`'s wording as immaterial.

**Recommendation:** option 1. The docs/00 correction itself is not really contestable (D-20 already set
the precedent: a frozen doc asserting a measured-false mechanical guarantee is a worse defect than a
CONTRACT prose overclaim) — the live judgment call is priority. Since EV7 was authorised specifically as
"the eval-heavy fix for the autonomous loop" and named by `docs/design/eval-runner.md` as the likely
HOLE-1 cause's fix, shipping the P21 pin's next long eval run (the 120-control instrument, once `D-22`
Part B's sandbox question clears) on a runner that does not actually survive a group-wide kill risks
reproducing HOLE-1's own failure signature under a different name. Landing `setsid` is small, bounded,
named-in-the-CONTRACT-already builder work — not a new design decision — so there is little reason to
sequence it behind anything except the currently-in-flight `24RETR-P22` widening.

**Proposer:** reviewer, 2026-09-23.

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
