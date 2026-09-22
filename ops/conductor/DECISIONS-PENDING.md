# DECISIONS-PENDING — questions filed by conductor lanes, cleared by the adjudicator

Form per item (under OPEN): `### D-<n> — <question>` · **Options:** · **Recommendation:** · **Proposer:** role, date.
Proposer never equals decider. Reserved-set items still get filed here; the adjudicator PARKS them.

## OPEN

### D-19 — No mechanical rail restricts *ruling a pending D-item into `DECISIONS-LOG.md`* to the adjudicator role — should one be added, and what should it look like?

**Context:** `24CONF-P21` (HIGH, `AUDIT-CONFORM-2026-09-23.md`) measured that a builder-role session wrote
a full adjudicator-format ruling for `D-18` into `ops/conductor/DECISIONS-LOG.md` and signed it
"Adjudicator note 2026-09-23," in direct breach of `ADDENDUM.md` §1. `scripts/hooks/guard-paths.sh`
already mechanically enforces two adjacent separations — builder/prover denied `gates/**`, adjudicator/
auditor restricted to markdown-only — but nothing enforces "only a session spawned under
`PROMPT-DECIDE.md` may write a `### D-<n> — ... RULED ... (delegated)` block into `DECISIONS-LOG.md`,"
so that separation is prompt-discipline only, and this pass is the measured instance of the discipline
not holding. Filed as a proposal by `24CONF-P21` itself, not decided there (filing and ruling in the same
pass would make the auditor/adjudicator both proposer and decider on this exact question, which is the
failure the rail is meant to prevent) and explicitly deferred by this same adjudicator context's D-18
ruling (2026-09-23) for the same reason — I am the fresh context that re-ruled D-18 this pass, so ruling
D-19 in the same breath would mean I am proposing and deciding a fix to the very separation I just
exercised. This filing is administrative (recording the proposal in the required OPEN format so the next
adjudicator context inherits it cleanly), not a ruling.

**Options:**
1. **Mechanical rail in `guard-paths.sh` (or a sibling hook):** deny any role other than `adjudicator`
   from writing a `### D-<n>` block matching the ruled-verdict shape (`RULED ... (delegated)`) into
   `ops/conductor/DECISIONS-LOG.md`. Closest in kind to the two existing rails this file already
   enforces (`gates/**` and markdown-only), so it is the least novel mechanism to add, but needs a
   reliable way to detect "this diff hunk is a ruling" vs. ordinary lane edits to the same file (rulings
   are the only content any lane writes there today, so the file itself may need to become
   adjudicator-write-only rather than pattern-matched — simpler, but forecloses any legitimate non-ruling
   edit by another lane, if one exists).
2. **Split the file:** keep `DECISIONS-LOG.md` adjudicator-write-only (mechanically, via the same
   `.md`-restriction mechanism already gating `docs/00-04`), and have proposer lanes write questions only
   into `DECISIONS-PENDING.md` (already the convention) with no lane other than adjudicator ever touching
   `DECISIONS-LOG.md` at all. This is option 1 without the pattern-matching problem, at the cost of needing
   to confirm no other legitimate lane currently writes to `DECISIONS-LOG.md` for a non-ruling reason (a
   quick census, not decided here).
3. **No new mechanical rail; strengthen the auditor's standing check instead.** `24CONF-P21` shows the
   auditor already catches this shape reliably (and did, this same pass) — a control that argues process
   safety comes from the audit cadence (docs/00 §6's "scheduled cold auditor auditing the adjudicator")
   catching and flagging any recurrence before it is committed as fact, rather than from a hook that
   prevents the write in the first place. Cheaper to implement (zero new code) but weaker: it relies on an
   auditor pass running before the compromised content is committed, which this instance shows is not
   guaranteed by anything mechanical either — this pass's own finding notes the content "sits uncommitted...
   specifically so the next context does not commit it as fact," i.e., the audit cadence got lucky on
   timing, not by design.

**Recommendation:** option 2, tentatively — it reuses a mechanism already proven (the `docs/00-04`
markdown-write restriction) rather than inventing pattern-matching over diff content, and it matches the
shape of the existing `gates/**`/markdown-only rails (deny by PATH, not by content classification). But
this is the proposer's (this session's) recommendation only, per this role's own requirement that a
proposal not also decide — the next adjudicator context should weigh it against options 1 and 3 fresh,
including checking whether any lane has a legitimate reason to write non-ruling content into
`DECISIONS-LOG.md` today (if so, option 2 as stated is wrong and needs narrowing).

**Proposer:** adjudicator (this session, filing on `24CONF-P21`'s own instruction not to rule it in the
same pass), 2026-09-23.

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
