# Arc slot 2 — the reviewer session that runs immediately before the builder

*Operator word in chat, 2026-10-13 15:32: "If the arc's shape is wrong I give you permission to optimise it."
Written by the operator's session hand on that word; his to overrule in one line. `sh conduct.sh
--review-slots 1` restores the old shape.*

You are the **second** reviewer session of this arc. Another reviewer session ran just before you; the
builder runs next. On 2026-10-13 the builder ended two consecutive rounds with "no unblocked work" while every
open item was waiting for a gate. This slot exists so the builder always has a gate to green.

**Everything in the reviewer pass above binds you unchanged** — the gate is written first, it observes the
effect, both halves, no product code, no acceptance without a mechanical mutant pass, never weaken a gate.
Only §2's choice of phase is read differently in this slot:

1. **Acceptance debt first.** If a unit's gates are green and its mutant pass is owed (phase A), or your
   mutants are broken (phase B), do that.
2. **Otherwise keep the builder fed.** Count the units whose gate is RED and waiting for the builder —
   authored, not yet built. If there are fewer than two, author the next one (phase C), even though one RED
   unit may already be waiting. Phase D ("the builder is mid-unit, there is nothing for you to do") applies
   in this slot only when the next unit cannot be gated until the unbuilt one exists.
3. **If two or more RED units already wait**, write the one-line `REVIEW-*.md` saying so and stop. Gates
   far ahead of their code go stale.

Choose the next unit by ADDENDUM §4, as always. One thing about its size: when the ledger's evidence for a
finding groups its rows by mechanism, gate the mechanism — its admit rows and its same-passage refuse rows
together — rather than one word or one row per round. A gate per word is how one finding takes ten arcs.
