# DECISIONS-PENDING — questions filed by conductor lanes, cleared by the adjudicator

Form per item (under OPEN): `### D-<n> — <question>` · **Options:** · **Recommendation:** · **Proposer:** role, date.
Proposer never equals decider. Reserved-set items still get filed here; the adjudicator PARKS them.

## OPEN

### D-9 — the commit-time tripwire hook hard-blocks the reviewer's own gate-precedes-fix protocol.

**Options:** (1) author and verify pending-fix gates locally, land them only alongside their fix and
mutant, never as a standing red commit; (2) a declared pending-gate exemption in the hook/tripwire
selection (real name-keyed-exemption risk, `docs/04` #10); (3) `CONDUCTOR_OVERRIDE=1` per instance
(documented as the operator's own interactive bypass, not a lane's).

**Recommendation:** (1) — it needs no change to `guard-commit.sh`'s zero-tolerance semantics, which are
working exactly as designed.

**Proposer:** reviewer, 2026-09-20 (r161).

**Re-filed by:** builder, 2026-09-20 — the reviewer's two direct writes of this entry to this file were
reverted by something outside that session before either could be committed (see `REVIEW-r161-*.md` §2
and `ops/conductor/logs/20260920-110548-reviewer.log`); this round found the OPEN section empty and the
drafted gate (`gates/lineage-census/g_lin_a4_ring_allowlist_gap_test.go.pending-D-9`, uncommitted,
non-compiling) still sitting in the tree with no corresponding decision record. Re-entered verbatim from
the preserved text in `REVIEW-r161-*.md` so it reaches the adjudicator. **Flag for whoever adjudicates
this: if this entry disappears again before being ruled, something is actively clobbering this file
outside the session that edits it — worth checking for a concurrent conduct.sh session or a stale
process holding an older working-tree snapshot, since guard-paths.sh does not restrict writes to this
path for any role.**

(none open — D-8 ruled 2026-09-19, see DECISIONS-LOG.md)

(D-4 and D-5 parked to AWAITING-OPERATOR.md 2026-09-19, see DECISIONS-LOG.md)

(D-3 ruled 2026-09-19, see DECISIONS-LOG.md)

(D-6 ruled 2026-09-19, see DECISIONS-LOG.md)

(D-7 parked to AWAITING-OPERATOR.md 2026-09-19, see DECISIONS-LOG.md)
