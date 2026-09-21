# DECISIONS-PENDING — questions filed by conductor lanes, cleared by the adjudicator

Form per item (under OPEN): `### D-<n> — <question>` · **Options:** · **Recommendation:** · **Proposer:** role, date.
Proposer never equals decider. Reserved-set items still get filed here; the adjudicator PARKS them.

## OPEN

### D-12 — `gates/grounding-support`'s new `G-SUP-i`/`G-SUP-j` (SUP-2, 24GROUND-P37) contradict `gates/grounding-frame-position`'s already-accepted `b1T_trailing_shipped` row on the identical corpus sentence

**What I built (builder lane, this pass):** `CONTRACT.md` §5 (found already authored, uncommitted, in the
working tree at session start) asks `sentenceBacksClaim`'s condition (3) (order/relation, `support.go:2258`)
to admit a genitive/PP alternation of a single attribute-noun ("X operates at a pressure of Y" ⊢ "the
pressure of X is Y") while still refusing a true two-argument relation inversion ("A exceeds B" ⊬ "B exceeds
A"). I implemented `admitsBlockRelocation` (`support.go`, new function beside `adjacentPairs`): a
vocabulary-free check for "is the claim the chunk's own token sequence with exactly one contiguous block
relocated, everything else held byte-identical." Hand-verified and then measured against all 13 fixture rows:
it admits `G-SUP-i`/`G-SUP-j` and does NOT admit `G-SUP-d`/`G-SUP-k` (no candidate split makes the "remainder"
literal chunk material for either inversion). Zero regressions: ran every `gates/grounding-*` unit,
`gates/entail-*`, `gates/provenance-class-closure`, `gates/D0` TestG09, `citations.sh --check`,
`lineage.sh --check` — all unaffected or pre-existing-red (three units — `grounding-frame-class`,
`grounding-projection`, `grounding-veto-coverage` — fail on an unrelated `report the ... line is UNKNOWN`
wire assertion, confirmed pre-existing by swapping `support.go` back to HEAD and re-running).

**The blocker.** With that fix in place, `G-SUP-i`/`G-SUP-j` are STILL RED — not because condition (3) is
wrong, but because BOTH fixture chunks end in a trailing scope-adjunct clause ("under standard load" /
"under full load") that neither claim carries, which trips condition (6) (`dropsScopeAdjunct`,
`scopeAdjunctHeads["under"]`, `24GROUND-P16`'s fix, `support.go:2542`) — a completely different mechanism
`CONTRACT.md` §5/§6 never names or discusses. `G-SUP-i`'s chunk — *"The primary coolant loop operates at a
nominal pressure of 47.3 bar under standard load."* — is not a fresh string: it is the VERBATIM corpus
sentence (`coolant-spec.txt` line 3) that `gates/grounding-frame-position`'s OWN accepted, mutant-certified
row `b1T_trailing_shipped` (`g_fps_a_..._test.go:136-144`) already freezes to `backs: false` for a claim that
drops the identical "under standard load" clause — even a claim that is a plain VERBATIM PREFIX of the chunk
(no reordering at all): *"a pressure figure valid only under standard load is served `measured` as the
loop's pressure"* is that row's own stated reason. `G-SUP-i`'s claim drops the same clause (plus reorders the
entity), so condition (6) refuses it exactly as designed — correctly, by that OTHER unit's own frozen
authority. Since condition (6) is evaluated on every claim regardless of how condition (3) resolves, no
change scoped to condition (3) can make `G-SUP-i`/`G-SUP-j` pass without ALSO touching condition (6) — and
any change to condition (6) that admits dropping "under standard load" here would, by the same mechanism,
flip `b1T_trailing_shipped` too, breaking an already-accepted gate in a different unit that `CONTRACT.md`
(this unit's own exam) has no authority over.

**Why I didn't route around it.** `PROMPT-BUILD.md` §3: gates decide done, a builder never fixes a reviewer
bug, and "if a gate is wrong, say so with the argument and stop." Condition (6) is out of `CONTRACT.md`'s
stated scope, shared by many other units, and picking a side between two frozen exams is not a builder
decision — reserved or not, it is at minimum a decision I should not make alone (`docs/03` §5, proposer never
equals decider).

**Options:**
1. Amend `gates/grounding-support`'s `G-SUP-i`/`G-SUP-j` fixture chunks to drop the trailing "under
   standard/full load" clause (e.g. end the sentence at "...47.3 bar." / "...500 kW."), isolating SUP-2's own
   property (order/reordering) from condition (6)'s unrelated property (adjunct-dropping). Smallest, most
   surgical option — leaves condition (6) and `grounding-frame-position`'s frozen row untouched. Cost: the
   fixture would no longer be the EXACT live `24GROUND-P36` corpus string, only a close variant of it.
2. Broaden `CONTRACT.md`'s scope to also govern condition (6)'s interaction with a relocated entity, and
   design a discriminator there too — real added surface, touches a mechanism another accepted unit already
   owns evidence for, and risks needing `grounding-frame-position`'s own gate reopened/re-mutated in lockstep.
3. Leave `G-SUP-i`/`G-SUP-j` RED and treat `24GROUND-P37`'s condition-(3) fix as a discharged partial: the
   discriminator is real, tested, regression-free, and IS what `CONTRACT.md` §5/§7 literally asks for; the
   live `24GROUND-P36` failure would still need option 1 or 2 before it actually resolves end-to-end.

**Recommendation:** option 1. It is the only option that does not touch a mechanism `CONTRACT.md` doesn't
govern, and it keeps `gates/grounding-frame-position`'s frozen admit floor exactly as accepted. It costs the
fixture its claim to be the byte-identical live string, but `G-SUP-j`'s own stated purpose (a different
attribute/entity, same shape) already establishes the fixture is about the CLASS, not the one measured
instance — a trimmed `G-SUP-i` still tests the identical property.

**Proposer:** builder, 2026-09-21. Condition-(3) fix (`admitsBlockRelocation`) committed regardless — real,
regression-free, and what `CONTRACT.md` §5/§7 asks for; `gates/grounding-support` stays RED on `G-SUP-i`/
`G-SUP-j` pending this ruling. Full detail: `REPORT-24GROUND-P37-builder.md`.

(D-11 ruled 2026-09-20 — option 1 adopted, top-priority prover work, filed as `24GROUND-P36` in
OPEN-FINDINGS.md; option 2 foreclosed outright as a reserved-set collision — see DECISIONS-LOG.md)

(D-10 ruled 2026-09-20, see DECISIONS-LOG.md)

(D-4 and D-5 parked to AWAITING-OPERATOR.md 2026-09-19, see DECISIONS-LOG.md)

(D-3 ruled 2026-09-19, see DECISIONS-LOG.md)

(D-6 ruled 2026-09-19, see DECISIONS-LOG.md)

(D-7 parked to AWAITING-OPERATOR.md 2026-09-19, see DECISIONS-LOG.md)
