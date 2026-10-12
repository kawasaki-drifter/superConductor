# AUDIT FINDING — `24GROUND-P49` (HIGH) — `copulaPrecedesThroughDeterminer`'s unbounded backward scan over-admits a genuine condition-drop whenever an unrelated predicate-noun phrase sits between the copula and the participle

**Prover pass 208, 2026-10-12, at HEAD `87e273e6f`.** Falsifies `gates/grounding-premise-construction`
(`G-PCX`), ACCEPTED at `3b245f239` (r263), the one unit accepted since the last prover pass (207, at
`2191c1492`).

## Where

`api/grounding/support.go:3039-3053`, `copulaPrecedesThroughDeterminer` — the carve-out
`dropsScopeAdjunct` (`support.go:2981-2983`) calls to exempt a fronted `"for X"` reached from a copula
through nothing but a determiner, landed this pass as the `G-PCX-headop` fix (`REPORT-24GROUND-P45-
builder-post-r262.md` item 2, CONTRACT.md §0/§3).

## The property claimed

`G-PCX`'s own `PCX-2` corollary, frozen in this same CONTRACT at this same acceptance: **"EACH GUARD MUST
KEEP REFUSING A CLAIM THAT ACTUALLY CHANGES WHAT IS ASSERTED, EVEN WHEN IT ARRIVES THROUGH THE SAME
SURFACE SHAPE."** The function's own doc comment states the shape that must NOT be exempted, by name:
*`"Pump A IS RATED for a continuous duty cycle"`* — no determiner between the copula and the participle
— *"must stay refused"*, naming this as the control the carve-out is bounded against.

## The effect measured

MEASURED live (`CGO_ENABLED=1 go test -run TestProver208 -v ./api/grounding/`, this box, default lexical
backend, probe test deleted after, `git status --short` clean before/after). The function's own named
control row, reproduced verbatim, behaves as documented:

```
premise: "Pump A is rated for a continuous duty cycle, per the factory spec."
claim:   "Pump A is rated, per the factory spec."
ChunkBacksClaim = false (REFUSED, correctly) — dropsScopeAdjunct = true
```

Inserting ONE harmless, determiner-bearing predicate-noun phrase between the copula and the participle —
changing nothing about what "for X" modifies, nothing about what the claim drops — flips the same
over-generalization to wrongly ADMITTED:

```
premise: "Pump A is a component rated for a continuous duty cycle, per the factory spec."
claim:   "Pump A is a component that is rated, per the factory spec."
ChunkBacksClaim = true (WRONGLY ADMITTED) — dropsScopeAdjunct = false
```

The claim restates "rated" without "for a continuous duty cycle" — the exact unconditional-rating
over-statement the control row exists to catch, word-for-word the same predicate — differing only in
that "a component" now sits between "is" and "rated". Confirmed directly at the mechanism, not inferred
from the boolean: `copulaPrecedesThroughDeterminer(fields, clean, forIdx)` returns `true` for this
sentence (`forIdx` at the token `"for"`), because its backward scan from `"for"` only asks "is there ANY
copula and ANY determiner somewhere earlier in the clause" — it hits `"a"` (the inserted phrase's own
determiner) before it hits `"is"`, and `sawDeterminer` is never reset or scoped to the noun phrase that
actually governs `"for"`. A second, independently-worded minimal pair reproduces it
(`"The sensor is a thermocouple calibrated for sustained use below freezing..."` → `"...is a thermocouple
that is calibrated..."`, same flip) — not a fluke of the first sentence's specific words.

Three sanity controls rule out a harness/probe artefact: (1) the function's own named control row, run
through the identical harness, refuses exactly as its doc comment predicts; (2) `G-PCX-headop`'s own
ACCEPTED fixture row, run through the same harness, still admits; (3) the direct function call
(`copulaPrecedesThroughDeterminer`) reproduces the flip independent of `dropsScopeAdjunct`'s own
surrounding logic.

## Why the gate and its mutant both missed it

`docs/06-AUDIT.md` §0's shape: **the gate's author and the mutant's author are the same reviewer, working
from the same mental model of the fix, so neither mutant varies the one input class the fix's own
boundary logic is sensitive to.** `G-PCX`'s two owed mutants (CONTRACT §6) are **deletion** (revert the
whole carve-out — `gates/grounding-premise-construction/mutants/gpcx-revert-headop.sh`, which removes the
`if` block entirely, re-reds `headop`, proves nothing about the carve-out's own internal boundary) and
**unconditional widening** (`gpcx-widen-ctl.sh`, which touches `admitsBlockRelocation`, an entirely
different function, for the `foot`/`ctl-isolated` arms only). Both predict the carve-out is either
present-and-correct or absent — neither mutant's predicted effect depends on the carve-out's own backward
scan ever running on a sentence shaped with an intervening noun phrase, because no fixture row in `G-PCX`
or any sibling unit (`G-FPR`, `G-SBLF`, `grounding-support`) contains one. The CONTRACT's own residual
scan (§5) asks whether the admit-rows "exhaust the gap class" (item 1) but frames that as an
UNDER-coverage question ("does the fix generalize to MORE true claims"); it does not ask the opposite
question PCX-2 itself states as the corollary — whether the fix's own mechanism can be defeated into
admitting something false by an unrelated structural variation. The reviewer's own acceptance-phase
calibration (CONTRACT change-log row 4) re-examined `G-PCX-ctl` for exactly this class of gap one row
over (whether the control isolates the mechanism it claims to) but did not re-run that same adversarial
posture against the fix's OWN new function, `copulaPrecedesThroughDeterminer`, the newest code in the
unit and the one most recently un-exercised by any prior gate.

## Reachability / blast radius

**Backend-independent — this is worse than a lexical-only gap.** `frameGuard`/`adjunctGuard` (which call
`dropsScopeAdjunct`) run before either Entailer backend is consulted (`G-PCX/CONTRACT.md` §3, `G-FPR`'s
own established fact, re-confirmed by this unit's own reviewer). Unlike `foot`'s mechanism
(`admitsBlockRelocation`, lexical-only, CONTRACT §5 item 2), `headop`'s carve-out sits upstream of the
backend split entirely — activating the real on-box entailer (`entail.Activate()`) does **not** route
around this bug; a claim that over-generalizes a conditional/rated/restricted value by dropping its
qualifier is admitted by `adjunctGuard` before any entailer, real or lexical, is ever asked. The trigger
shape — `"is a/the <NOUN> <PARTICIPLE> for <CONDITION>"` — is a common technical-writing construction
(ratings, certifications, calibrations, clearances: "is a component rated for X", "is a material
certified for Y", "is a device cleared for Z"), not a contrived edge case; it is exactly the register
`docs/00`'s field-document corpus is drawn from. This is a live over-admission path in code that shipped
in this same acceptance commit, not a hypothetical.

## Shape of the fix (for the reviewer to gate — not code)

`copulaPrecedesThroughDeterminer`'s backward scan needs to be bounded to the SAME noun phrase that
governs the "for" it is evaluating — e.g., stop (and return false) on reaching ANY noun-headed phrase
boundary (or simply the first content word after the determiner that is not itself part of an unbroken
determiner→noun→"for" run) rather than continuing past an entire intervening predicate-noun phrase in
search of a copula arbitrarily far back in the clause. The property to gate: the carve-out must fire only
when "for" is the immediate complement of the noun phrase the determiner introduces, not whenever a
copula and a determiner both occur somewhere earlier in the same clause, however many words apart.

## Cleared

The two owed mutants' own predicted effects (`G-PCX-headop`/`G-PCX-foot` red-on-revert,
`G-PCX-ctl-isolated` red-on-widen) were not re-measured in this pass — this finding is about a THIRD
input class neither mutant varies, not about whether those two predictions hold; `G-PCX-ctl`'s own
documented non-isolation (CONTRACT §3/§5 item 7) was taken as already correctly characterised and was not
re-probed.

## Probe classes run this pass

(1) Orientation against the last recorded pass (207) and HEAD, identifying `G-PCX` as the one unit
accepted since. (2) CONTRACT-residual-directed falsification: `G-PCX/CONTRACT.md` §5 item 1 names, and
explicitly declines to pre-judge, whether the fix generalizes beyond its own fixture shape — the initial
probe class run was under-coverage (does `headop`'s copula+determiner+noun+for carve-out extend to
verb-governed "used for X"/"designed for X" essential restrictions?), which surfaced a confirmed but
separate, lower-severity gap (`dropsScopeAdjunct=true`, wrongly refusing a bare-verb-governed "used for
X" essential restriction — not written up as a separate row; same under-coverage family §5 item 1 already
names, now measured rather than merely named — a reviewer picking this up should treat it as confirming
evidence for that residual, not a fresh finding). (3) Reading the fix's own mechanism
(`copulaPrecedesThroughDeterminer`'s doc comment) for the boundary condition it claims to enforce, then
constructing the adversarial case the comment's own counter-example implies but does not test: an
unrelated noun phrase inserted on the scan's path back to the copula. (4) Direct function-level
confirmation (bypassing `dropsScopeAdjunct`/`ChunkBacksClaim`'s own layering) to rule out an artefact of
the surrounding call chain. (5) A second, independently-worded minimal pair to rule out a one-off wording
fluke. (6) Sanity controls: the function's own named control row (correctly refused) and `G-PCX-headop`'s
own accepted fixture row (still correctly admitted) through the identical harness. (7) Standing-tripwire
re-execution (`citations.sh --check`, `lineage.sh --check`, `TestG09`, `just tripwire`) before and after
this pass's `OPEN-FINDINGS.md` append.

## Not run, gap named

No corpus-scale replay of how often this exact trigger shape (`is a/the NOUN PARTICIPLE for CONDITION`)
occurs in the real ingested corpus — this pass reproduces the mechanism on hand-built minimal pairs, the
same discipline `G-PCX`'s own fixture uses, not a population rate. Whether the same unbounded-backward-
scan shape also affects any OTHER copula-led carve-out in this file was not surveyed;
`copulaPrecedesThroughDeterminer` is the only such carve-out at HEAD. Whether this bug is reachable
through `/v1/ask` end-to-end was not measured — this pass, like `G-PCX`'s own gates, stays at the
`ChunkBacksClaim` level (CONTRACT §5 item 4's own named residual).
