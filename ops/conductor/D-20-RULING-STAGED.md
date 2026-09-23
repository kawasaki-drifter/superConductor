STAGED CONTENT — for append to ops/conductor/DECISIONS-LOG.md (adjudicator-only per D-19/guard-paths.sh)

This session's CONDUCTOR_ROLE was reported by scripts/hooks/guard-paths.sh as "reviewer" when attempting
to write DECISIONS-LOG.md directly, despite being run per PROMPT-DECIDE.md as the adjudicator lane. Per
D-19 (2026-09-23), decisions-log.md is mechanically adjudicator-write-only; this session declined to use
CONDUCTOR_OVERRIDE (the operator's own bypass, not this role's to invoke) to force the write. The ruling
below is the intended DECISIONS-LOG.md entry, staged here for a correctly-labelled adjudicator session (or
the operator) to append verbatim to the TOP of DECISIONS-LOG.md (newest-first), then this staging file
should be deleted.

=====================================================================================================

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

=====================================================================================================
