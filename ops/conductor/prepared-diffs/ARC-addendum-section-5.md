# Prepared: `ops/conductor/ADDENDUM.md` gains §5 — the arc's shape

Staged by the operator's session hand 2026-10-13 21:13. The addendum is the loop's own instructions (§2),
so this is applied by the operator. Append to the end of `ADDENDUM.md`:

## 5. The arc's shape — two reviewer sessions before each builder

**Operator word in chat, 2026-10-13 15:32 ("If the arc's shape is wrong I give you permission to optimise
it.") and 21:08 ("can we fix the arc shape problem?"); `conduct.sh` and `ops/conductor/ARC-SLOT-2.md`
committed by the operator at 21:10 (`0e4b3dee0`), ahead of a rails gate (`24COND-ARC-1`).**

One arc is now: adjudicate → REVIEW → REVIEW (slot 2) → BUILD. Why: the reviewer's phases alternate (accept
one round, gate the next), so with one reviewer session per arc the builder had nothing to build every other
arc; on 2026-10-13 builder rounds 7, 8, 10 and 11 ended "no unblocked work" while every open item waited for
a gate. The slot-2 session is given `ARC-SLOT-2.md` after this addendum; it tells that session to clear
acceptance debt first and otherwise to keep one RED gate waiting for the builder. No role prompt changed.

What this does not change: any rail, any lane boundary, §2's reserved set, or §4's order of work.
`sh conduct.sh --review-slots 1` restores the old shape.
