# DECISIONS-PENDING — questions filed by conductor lanes, cleared by the adjudicator

Form per item (under OPEN): `### D-<n> — <question>` · **Options:** · **Recommendation:** · **Proposer:** role, date.
Proposer never equals decider. Reserved-set items still get filed here; the adjudicator PARKS them.

## OPEN

### D-18 — Does the spot-check's own 50-pair negative arm satisfy Finding-2's "≤2% false-accept on constructed
negatives" leg for the clean `gpt-oss:20b`+`gemma4:26b` pair, or does that leg require the specifically-named
120-control instrument (blocked on `HOLE-1`, `corpus-p19-copy.db` missing) before `24RETR-P21` Phase 1 can be
declared cleared on this pair and Phase 2 (distillation) started?

**Context:** `REPORT-24RETR-P21-phase1-cleanpair-builder.md` (commit `8c8809bcd`) claims Item 1 (the 100-pair
human-spot-check, corrected for a real gemma4:26b thinking-mode bug — mechanically re-verified this round,
see `REVIEW-r206`) "clears both measurable legs of the reframed criteria": 0.0% false-accept on its own
50-pair constructed-negatives arm, 97.0%/100.0% accuracy on the 100-pair sample. Item 2 — the ORIGINAL
120-control wrong-value instrument (`ops/24RETR-P20-evidence/judge-probe/`, the one that produced the
Phase-1-on-Olmo "0% false-accept on 120 controls" number this same `OPEN-FINDINGS.md` row explicitly says
"must be re-earned, not assumed" on the new roster) — stays blocked on `HOLE-1` and has not been re-run on
the clean pair at all.

**Options:**
1. **Accept the spot-check's 50-negative arm as satisfying leg (a) on its own terms.** Finding 2's text
   ("≤2% false-accept on constructed negatives") names no specific instrument or N; 0/50 at 0.0% is a real,
   human-verified measurement, mechanically re-derived this round. Phase 1 clears on the clean pair now;
   Phase 2 (distillation) can start; the 120-control instrument becomes parallel/lower-priority diagnostic
   depth (or folds into Phase 2's own required bake-off against the 134-case eval set + adversarial set,
   which is a harder bar anyway).
2. **Require the 120-control instrument specifically before declaring leg (a) cleared.** The operator's own
   unblock commit (`e35ac3ad0`) named "the two already-frozen Phase-1 instruments" as this cycle's work —
   the 120-control wrong-value test AND the 50-pair spot-check, not either/or — and this row's own text
   frames the 120-control's original number as the thing needing re-earning. The spot-check's negative arm
   was built primarily to support the human-verified-accuracy leg (b), not as the purpose-built false-accept
   instrument; n=50 incidental vs n=120 purpose-built is a real difference in what's been measured. Phase 1
   stays open on leg (a) until `HOLE-1` clears (a live P19 `goldrun-v2` pipeline re-run — heavy, not a quick
   fix) or an explicit operator waiver accepts the smaller sample for this pair.

**Recommendation:** Option 2, on the operator's own naming grounds — this cycle's unblock commit and this
row's own prior text both single out the 120-control result as something to re-earn, not assume, and quietly
accepting a smaller incidental sample as a substitute is the same shape as narrowing a gate to make it pass
sooner (`docs/03` framing, applied to an evidentiary instrument rather than a mutant). If the operator instead
judges n=50 sufficient for this pair, that is a one-line ratification (D-4/D-5 shape) rather than a reviewer
call.

**Proposer:** reviewer, 2026-09-23.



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
