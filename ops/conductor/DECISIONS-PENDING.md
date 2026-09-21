# DECISIONS-PENDING — questions filed by conductor lanes, cleared by the adjudicator

Form per item (under OPEN): `### D-<n> — <question>` · **Options:** · **Recommendation:** · **Proposer:** role, date.
Proposer never equals decider. Reserved-set items still get filed here; the adjudicator PARKS them.

## OPEN

### D-14 — `gates/grounding-scope-baseline`'s accepted fix (`SBL-1`) satisfies its own contract but breaks two ALREADY-ACCEPTED units' own live consistency checks for the shipped `coolant-spec.txt` sentence — how should the reviewer discharge `gates/grounding-scope-baseline/CONTRACT.md` §2's "re-record `b1T_trailing_shipped`" instruction, which is not mechanically achievable as written?

`gates/grounding-scope-baseline` (`G-SBL`, D-13) is ACCEPTED this round: 3/3 arms green, 4/4 recorded
mutants RED in a foreground `--apply-all` sweep (`REVIEW-r174-accept-grounding-scope-baseline.md`). CONTRACT
§2 foresaw that a correct fix might flip `gates/grounding-frame-position`'s frozen `b1T_trailing_shipped`
row and named the fix: "re-record that row, reviewer's act, with a reason" (that unit's own §2 mechanism for
an honest narrowing). **Measured, re-running both frozen units live post-fix, that this mechanism does not
actually close the case:**

- `gates/grounding-frame-position`'s `G-FPS-b` arm calls `assertPairsAgree`, which queries the REAL product
  fresh for both `b1F_fronted_shipped` (chunk fronted, comma) and `b1T_trailing_shipped` (chunk trailing) —
  the same claim string — and asserts they reach the SAME verdict, independent of whatever the frozen table
  says. At HEAD post-fix: `b1F` is still REFUSED (caught by whatever mechanism handles the punctuated-fronted
  site — unaffected by `SBL-1`), `b1T` is now ADMITTED. **Re-recording `b1T`'s pinned value alone would still
  leave `assertPairsAgree` red**, because it does not read the pinned table — it compares two LIVE calls.
- The identical shape recurs in `gates/grounding-frame-punctuation`'s `G-FPP-b` arm: `b1C` (fronted, comma)
  stays REFUSED, `b1N` (fronted, NO comma — routed through `dropsScopeAdjunct`/condition (6) since
  `24GROUND-P17` unified the trailing and unpunctuated-fronted scan) is now ADMITTED. Same
  `assertPairsAgree`-vs-pinned-table problem.
- `gates/grounding-frame-punctuation`'s `G-FPP-c` row `c5` (byte-identical chunk+claim to `G-FPS`'s `b1T`,
  cited as a THIRD unit's site control, per the builder's Hole 2) has no internal pairing check standing in
  the way of a mechanical re-record — but it is the identical input to `G-FPS`'s `b1T`, so re-recording `c5`
  alone while `b1T` stays pinned REFUSED (blocked, above) would leave two accepted gates asserting opposite
  verdicts for one byte-identical `(chunk, claim)` pair, which is not a defensible end state either.

So `SBL-1`, exactly as shipped, has reintroduced — for this one flagged value, on this one shipped sentence
only — the SAME kind of site/mark-dependent verdict that `gates/grounding-frame-position` (`FPS-1`,
`24GROUND-P16`) and `gates/grounding-frame-punctuation` (`FPP-1`, `24GROUND-P17`) were each built, gated, and
mutant-proven to eliminate. `G-SBL` itself is not wrong on its own arms; the interaction across three units
is the open question, and CONTRACT §2's own anticipated remedy does not reach it.

**Options:**
1. **Extend the fix.** Teach whichever mechanism refuses the punctuated-fronted site (`b1F`/`b1C`) the same
   `SBL-1` carve-out, so all four surface forms of this one shipped sentence (trailing, fronted-punctuated,
   fronted-unpunctuated) agree and are ADMITTED — restoring `FPS-1`/`FPP-1` by construction rather than by
   exception. Real, unscoped builder+reviewer work beyond what D-13 bound (a new discriminator in a mechanism
   `G-SBL` never touched), and it is not yet measured whether it is safe (whether that mechanism's OWN control
   rows would tolerate the same carve-out the way `G-SBL-b`/`-c` did here).
2. **Narrow the fix instead.** Scope `SBL-1` so it does not fire on the trailing/unpunctuated-fronted site
   either for THIS shipped sentence's shape — i.e. give back part of `G-SBL-a1`'s own admit, undoing the
   live finding (`24GROUND-P36`) D-13 exists to close. In tension with D-13's whole point; likely wrong.
3. **Pin the asymmetry as a named, documented residual.** Re-record all three rows (`b1T`, `c5`, `b1N`)
   together, AND widen `assertPairsAgree` in both frozen units with a recorded, narrow exemption for this one
   pinned `(chunk, claim)` pair (the same "arguable, pinned, doubted" mechanism `G-FPS-r5`/`r6` already use for
   judgment calls this reviewer does not fully trust) — `FPS-1`/`FPP-1` stay the DEFAULT property, with one
   named, flag-word-gated exception. Touches two frozen, already-accepted contracts' own structural
   assertions, which the reviewer prompt §6 treats as needing an unusually well-recorded reason, not merely a
   convenient one — flagged rather than done unilaterally.
4. **Reopen the fix's SHAPE, not just its scope.** Treat this cross-unit collision as evidence that a narrow
   lexical carve-out inside condition (6) (D-13's chosen route) is the wrong layer for this class of question,
   and pursue D-12's option (b) instead — wire the NLI entailment specialist into the self-provisioned loadout
   path so the whole lexical-veto family stops deciding this class, and `24GROUND-P36` closes (if it does) by
   a route that never touches any of the three frozen units' hand-authored mechanisms. Does not un-accept
   `G-SBL` (its own arms are satisfied and real), but would leave the cross-unit asymmetry as a known,
   unresolved residual rather than closing it now.

**Recommendation:** Option 1 if the actual product goal is "this shipped sentence is citable regardless of
how it is phrased" (plausible — nothing in `docs/00` suggests citability should depend on comma placement or
clause order), but it is real unscoped work and should not be started without a ruling, since D-13 bound this
round to a narrow carve-out and nothing wider. Absent a ruling, this reviewer's default for the remainder of
this round is to touch NEITHER `gates/grounding-frame-position` NOR `gates/grounding-frame-punctuation` at
all — their frozen tables and checks stay exactly as accepted — and leave `b1T_trailing_shipped`/`c5`/`b1N`
red and named, per those units' own `assertPairsAgree`/census failures, until this rules.

**Proposer:** reviewer, 2026-09-21.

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
