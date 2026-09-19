# DECISIONS-PENDING — questions filed by conductor lanes, cleared by the adjudicator

Form per item (under OPEN): `### D-<n> — <question>` · **Options:** · **Recommendation:** · **Proposer:** role, date.
Proposer never equals decider. Reserved-set items still get filed here; the adjudicator PARKS them.

## OPEN

### D-4 — 24RETR-P21 Phase 1: off-ramp fired on the wall criterion; does the campaign continue on the reframed labelling criterion, and on what throughput?
**Context (measured, `ops/24RETR-P21-evidence/REPORT-24RETR-P21-phase1.md` + `-addendum-spotcheck.md`):**
- Wall criterion (kick-off docket ≥85% cliff recovery / ≤5% false-accept; `OPEN-FINDINGS` row wording "no
  material beat over the zero-shot 14B's 71%/20%"): NO compliant configuration meets either wording. Best
  compliant at low false-accept is `gpt-oss:20b AND olmo3-think:32b` at 33.3% recovery / 0% FA. The docket says
  STOP, and the builder stopped.
- Reframed criterion (`REVIEWER-ADDENDUM-agreement-analysis.md` Finding 2: labelling precision, not serving-time
  wall recall), tested on a fresh 50-pair hygiene-clean sample: AND-ensemble 100% precision-where-labelled
  (94/94), 12% of true positives dropped as unlabelled, 0/170 combined constructed-negative false-accepts.
  Directional only (n=50, one mechanical reorder shape, 17 docs); under-tests real paraphrase difficulty.
- Throughput is the hard leg: gpt-oss 9.9 s/call, olmo3-think 47.0 s/call → 30k pairs ≈ 16.3 days, 80k ≈ 21.7–43.5
  days on this box, against the addendum's "inside a week".
- Still owed before Phase 2 can start: (a) a HUMAN read of `HUMAN-VERIFICATION-SAMPLE-spotcheck.md` (10 items) —
  the builder built and graded the sample in one pass, which the gold-set hygiene ruling forbids counting as
  verification; (b) a throughput decision; (c) a separately scoped Phase 2 kick-off.
**Options:** (1) Hold P21 at Phase 1 until the human spot-check lands, then ratify the reframe and choose a
throughput path (cut target volume / second machine / faster conservative voter / multi-week calendar).
(2) Ratify the reframe now, on the strength of the fresh-sample result. (3) Treat the off-ramp as final:
abandon distillation, run `numericGuard` narrowing alone (P20 measured ~9-pair yield ceiling standalone).
(4) External teacher with a data-egress sign-off (reserved set: leaves the box).
**Recommendation:** (1). The wall off-ramp stands as measured and must not be reopened by argument; the reframe
is a live, evidence-backed alternative but it amends the adjudicated campaign criteria, and its supporting sample
has not had the independent human check the project's own hygiene ruling requires — so ratify after that check,
not before. The human read is a physical operator act (reserved-set item 5) and should be PARKED to
AWAITING-OPERATOR; the throughput choice is adjudicable once it lands. Option (4) is reserved-set and not
recommended (`docs/00` §3 lineage rule binds any external teacher). Builder must not start Phase 2 before any of
this.
**Side note for whoever owns it:** the P21 Phase 1 files and the P20 judge-probe outputs are uncommitted in the
worktree under `ops/*-evidence/`, which `guard-paths` freezes for every conductor lane, so the builder lane
could not commit them; they are one `git clean` from gone.
**Proposer:** builder, 2026-09-19

(D-3 ruled 2026-09-19, see DECISIONS-LOG.md)
