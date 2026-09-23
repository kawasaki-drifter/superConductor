# DECISIONS-PENDING — questions filed by conductor lanes, cleared by the adjudicator

Form per item (under OPEN): `### D-<n> — <question>` · **Options:** · **Recommendation:** · **Proposer:** role, date.
Proposer never equals decider. Reserved-set items still get filed here; the adjudicator PARKS them.

## OPEN

### D-20 — `24EVAL-P2`: EV2 proves "committed," not "committed by someone other than the actor now grading it" — what does the sanctioned runner actually owe the P21 pin's evidentiary-independence claim?

Prover pass 194 (`3555b2f17`, `AUDIT-FINDINGS-2026-09-23-24EVAL-P2.md`) measured live that
`gates/eval-runner`'s EV2 (`24CONF-P21`'s fix, ACCEPTED r209) only checks byte-identity between the
working tree and `git show HEAD:<input_set>` — it has no notion of *who* committed that content or
*when* relative to the grading call. Its own accepted positive control
(`TestGEV2_CommittedIdenticalRunsControl`) builds, commits, and grades an input set in one Go test
function with no session boundary, and the CONTRACT calls that "clears the check." `docs/00-PRODUCT.md`
§6 (IMMUTABLE, frozen, 2026-09-23 row), `docs/design/eval-runner.md`, and `CONTRACT.md` §3 all currently
claim this "makes the `24CONF-P21` self-verification breach mechanically impossible" — measured false as
implemented. I independently checked the premise of the finding's own second candidate fix: `git log
--format='%an <%ae>' -10` at HEAD shows every recent commit, across every conductor role, authored as the
same identity (`kawasaki-drifter <kendo.nagasaki.presents@gmail.com>`) — there is no per-role git identity
today, so a "distinct committer" predicate would currently reject nothing and pass everything, i.e. it
would be theatre, not a check.

This is live on the pin: the P21 pin's own next steps (re-deriving/re-grading the `D-18` spot-check "via
the runner, a different context"; the 120-control run; Phase 2) are relying on EV2 for exactly the
guarantee it doesn't have. And `docs/00` §6's row is a frozen IMMUTABLE overclaim today, which is squarely
reserved-set (constitution docs are operator-pen only).

**Options:**
1. **Land a minimum commit-age-gap predicate in EV2** (e.g. refuse grading if `git log -1 --format=%cI
   HEAD -- <input_set>`'s timestamp is within some threshold of "now" — testable in the gate fixtures via
   `GIT_AUTHOR_DATE`/`GIT_COMMITTER_DATE`, no real sleep needed) — a real, if modest, mechanical bar
   (defeats "build, commit, grade" as one atomic script step) but NOT actor-independence: a single
   scripted session that pauses past the threshold still defeats it, and choosing a threshold is itself
   arbitrary. Keep pursuing "mechanically impossible" language only if this closes the gap for real, which
   it does not by itself.
2. **Narrow the claim, don't strengthen the mechanism.** Correct `docs/00` §6 (prepared-diff, operator
   lands it), `docs/design/eval-runner.md`, and `CONTRACT.md` §3 (reviewer-owned, I can land this half
   directly with this D-item as the recorded reason) to the true, weaker statement — "grades only a
   test set that was committed in a prior, separately-observable act; does not itself verify the actor or
   session that committed it differs from the one grading it" — and rely on the P21 pin's own existing
   *procedural* rule (phase 4: "adversarial wrong-value set authored by a separate context") as the actual
   safeguard, undocumented as a mechanical one. Cheapest, ships today, honest.
3. **Both** — land option 1's gate-first predicate (real, bounded improvement, EV2 extension, reviewer
   gates + builder implements) AND do option 2's wording correction everywhere (since even with the gap,
   "mechanically impossible" stays false — a session can wait out any fixed threshold). Closes the
   overclaim immediately; the mechanical improvement lands on its own schedule behind it.

**Recommendation:** Option 3. The overclaim correction (2's second half) is cheap, honest, and shouldn't
wait on the builder cycle for 1 — a frozen IMMUTABLE doc stating a measured-false guarantee is the more
urgent defect of the two named in the finding. The commit-age-gap predicate is worth having (it raises the
actual bar past "one atomic pass," which is the literal `24CONF-P21` shape) but should ship as what it is
— a bounded mitigation, not a restored "mechanically impossible" claim — so its own CONTRACT language
should describe the gap honestly rather than re-claiming actor-independence. If the operator judges a
bounded-but-real mechanism isn't worth the build cycle given the existing procedural safeguard (separate
fresh context per phase, already policy), option 2 alone is a legitimate, smaller ruling — that trade is
the actual open question here, which is why this is filed rather than decided.

**Proposer:** reviewer, 2026-09-23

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
