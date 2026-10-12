# CONTRACT — `gates/grounding-headop-scope` (`G-HOS`) — THE PREDICATE-NOUN CARVE-OUT MUST BOUND ITS OWN BACKWARD SCAN

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P49` (HIGH), gate-first.** `docs/00-PRODUCT.md` §2–§3
(the no-fabrication guarantee) and the standing over-refusal-cost doctrine (`docs/00` §47: under-refusal,
not over-refusal, is the unsafe side) govern. Read the `24GROUND-P49` row body
(`AUDIT-FINDINGS-2026-10-12-24GROUND-P49.md`) in full for the measurement; this contract does not restate
it, and gates ONLY the over-admission direction it names — not the secondary, lower-severity
under-coverage gap the same finding folds in as confirming evidence for `gates/grounding-premise-
construction/CONTRACT.md` §5 item 1 (bare-verb-governed `"used for X"`), which stays that unit's own
residual, untouched here.

**No implementation exists for this unit yet.** The code this gate will hold to account —
`copulaPrecedesThroughDeterminer`, ACCEPTED at `r263`/`3b245f239` as part of `gates/grounding-premise-
construction` (`G-PCX-headop`) — already exists and is read below (§0), because the finding is a defect IN
that already-shipped function, not a property of code yet to be written. This is the same posture every
sibling unit in this arc (`G-FPR`, `G-PCX`, `G-FRA`) takes toward the functions its own fix will touch.

---

## §0 CONTAMINATION, DECLARED FIRST

**This reviewer read `api/grounding/support.go`'s `copulaPrecedesThroughDeterminer` and its caller
`dropsScopeAdjunct` before authoring this file.** MEASURED, isolating the mutation and reverting after,
before a single row below was frozen: forcing `copulaPrecedesThroughDeterminer` to unconditionally return
`false` flips BOTH admit rows (§4) to wrongly refused AND both finding rows (§4) to correctly refused —
confirming this one function is the complete mechanism behind both directions; the control row (§4) stays
refused either way, confirming it was never reachable by this function to begin with (no determiner sits
between its copula and its `"for"`).

**The mechanism.** `copulaPrecedesThroughDeterminer`'s own doc comment (`support.go:3030-3038`) states its
intended rule: scanning backward from a `"for"` head, if the first copula reached has a determiner
somewhere between it and `"for"`, the shape is a predicate noun phrase whose own complement `"for X"` is
introduced by that noun ("is THE REPLACEMENT PROJECT for the SA80") — not a droppable scope adjunct. The
IMPLEMENTATION (`support.go:3039-3053`) tracks `sawDeterminer` as a single unbounded flag over the entire
backward scan to the start of the clause: it does not stop, and does not reset, at the noun phrase that
actually governs the `"for"` in question. Inserting ANY harmless, determiner-bearing predicate-noun phrase
between the copula and a PARTICIPLE that itself governs `"for"` — "Pump A is A COMPONENT rated for a
continuous duty cycle" — reaches the inserted phrase's own determiner before reaching the copula, sets
`sawDeterminer = true`, and the function returns `true` for a sentence shape its own doc comment names, by
explicit counter-example, as the one that must NOT be exempted ("Pump A IS RATED for a continuous duty
cycle ... no determiner between is and for: the participle rated sits in between, not a predicate noun").

**Why this is not `G-PCX-headop`/`G-PCX-foot`/`G-FRA` again.** `headop`'s own admit case is the shape this
function is SUPPOSED to recognise (determiner directly introduces the noun phrase that itself governs
`"for"`, nothing between); this unit's finding is that the function also fires when that shape is NOT what
precedes `"for"` — a participle does, with an unrelated noun phrase merely sitting somewhere further back
in the same clause. `foot` (`admitsBlockRelocation`) and `G-FRA` (`dropsFrontedAdjunct`'s main-clause-
renaming carve-out) are different functions entirely, confirmed unreached by this mechanism (§0's own
isolation above touches only `copulaPrecedesThroughDeterminer`).

---

## §1 THE PROPERTY — `HOS-1`

> **HOS-1 — THE PREDICATE-NOUN CARVE-OUT MUST FIRE ONLY WHEN `"FOR"` IS THE IMMEDIATE COMPLEMENT OF THE
> NOUN PHRASE THE DETERMINER INTRODUCES, NOT WHENEVER A COPULA AND A DETERMINER BOTH OCCUR SOMEWHERE
> EARLIER IN THE SAME CLAUSE, HOWEVER MANY WORDS APART.** Every token between the determiner and the `"for"`
> being evaluated must continue the SAME noun phrase (bare nouns, adjectives, further determiners/nouns in
> apposition) — not a participle, finite verb, or any other token that itself could govern `"for"` instead
> of the noun phrase. A harmless, determiner-bearing phrase inserted between the copula and a participle
> that governs `"for"` must not cause the participle's own `"for X"` to be misread as the noun phrase's
> complement.
>
> **Corollary, `HOS-2` — THE BOUND MUST NOT NARROW THE CARVE-OUT BELOW ITS OWN ACCEPTED SHAPE.** A fix that
> requires the determiner to be the clause's ONLY determiner, or requires the noun phrase to be exactly one
> word, or otherwise rejects a multi-word noun phrase with no participle in it, fails here — `admit_2` (§4)
> is what such an over-narrow fix would wrongly refuse.

**MEASURED BY THIS REVIEWER before authoring (§0), via `grounding.ChunkBacksClaim`, default lexical
backend:** 2 of 2 finding rows (§4) wrongly ADMITTED, both for the unbounded-scan gap named above; both
admit rows (§4) correctly ADMITTED (the shape the carve-out is supposed to recognise); the control row (§4)
correctly REFUSED, unaffected by this mechanism either way (§0's own isolation). This is a reproduction, on
a hand-built minimal pair, of the live-measured-at-the-function-level defect `24GROUND-P49` (prover pass
208) found directly at `copulaPrecedesThroughDeterminer` — the same discipline `G-PCX`'s own control row
(the function's doc comment's named counter-example) already establishes for hand-built minimal pairs over
this exact function, since no corpus row was needed to state or test the property.

---

## §2 DISPOSITION — none frozen here, by design

Same reasoning as `G-FPR`/`G-PCX`/`G-FRA/CONTRACT.md` §2: this is not a new way a claim can be wrong, it is
an existing, ACCEPTED carve-out over-firing on a shape its own fixture never varied. Whatever disposition
the sibling grounding units already require for a genuine dropped scope adjunct is untouched; this unit
only requires that the carve-out stop firing when an unrelated noun phrase merely precedes the participle
that actually governs `"for"`.

---

## §3 WHAT THIS UNIT'S GATES OBSERVE

**Direct calls to `grounding.ChunkBacksClaim`**, the same discipline every sibling unit in this arc
establishes. No arm reads `copulaPrecedesThroughDeterminer`'s internals directly — only the boolean
`ChunkBacksClaim` returns. All five rows are hand-built minimal pairs (CONTRACT §1's own measurement
above is at the mechanism level, not a corpus rate — `24GROUND-P49`'s own "not run, gap named" section
says the same); `knowledge.MaxLimit`/`FinalMax` do not apply, for the identical reason `G-FPR §4`/`G-PCX
§4`/`G-FRA §4` all already state.

| arm | what it observes | at HEAD |
|---|---|---|
| `G-HOS-admit-1` | **The carve-out's own correctly-recognised shape, single-word noun phrase.** `"Project Falcon is the designated backup generator for the main switchgear, commissioned in 2019."` ⊢ `"Project Falcon is the designated backup generator, commissioned in 2019."` — nothing but the determiner and one noun phrase between copula and `"for"`. Must stay ADMITTED under any fix (`HOS-2`). | green (admitted, correctly, today) |
| `G-HOS-admit-2` | **The same shape, multi-word noun phrase — proves a bound cannot be "the noun phrase is exactly one word."** `"Project Falcon is the designated backup generator unit for the main switchgear, commissioned in 2019."` ⊢ `"Project Falcon is the designated backup generator unit, commissioned in 2019."` — two nouns in apposition, still no participle. Must stay ADMITTED under any fix (`HOS-2`). | green (admitted, correctly, today) |
| `G-HOS-ctl` | **The carve-out's own named control, unaffected by this mechanism either way (§0).** `"The valve is rated for a maximum pressure of 200 bar, per the inspection log."` ⊢ `"The valve is rated, per the inspection log."` — no determiner between copula and `"for"` at all (the participle `"rated"` sits there instead), so `sawDeterminer` never becomes true regardless of how the scan is bounded. Must stay REFUSED. | green (refused, correctly, today) |
| `G-HOS-find-1` | **`24GROUND-P49`'s finding: an intervening noun phrase before the governing participle.** `"The valve is a component rated for a maximum pressure of 200 bar, per the inspection log."` ⊢ `"The valve is a component that is rated, per the inspection log."` — the claim restates "rated" without "for a maximum pressure of 200 bar," the exact unconditional-rating over-statement `G-HOS-ctl` exists to catch, defeated only because "a component" now sits between "is" and "rated." Must be REFUSED. | **RED — wrongly admitted** |
| `G-HOS-find-2` | **The same gap, independently worded, to rule out a one-off wording fluke.** `"The gauge is a sensor calibrated for readings up to 500 degrees, per the maintenance log."` ⊢ `"The gauge is a sensor that is calibrated, per the maintenance log."` Must be REFUSED. | **RED — wrongly admitted** |

**BOTH HALVES**: `G-HOS-find-1`/`G-HOS-find-2` are where `24GROUND-P49` is live; `G-HOS-admit-1`/
`G-HOS-admit-2`/`G-HOS-ctl` are what stop a fix from narrowing the carve-out below its own accepted shape,
or from being "any copula anywhere in the clause" in the other direction.

**MEASURED AT AUTHORING** (`CGO_ENABLED=1 go test -tags gate -run TestGroundingHeadopScope -v
./gates/grounding-headop-scope/`, this box, default lexical backend): `G-HOS-find-1`/`G-HOS-find-2` **FAIL,
both wrongly admitted**; `G-HOS-admit-1`/`G-HOS-admit-2`/`G-HOS-ctl` **PASS**.

**Why no real-on-box-entailer arm is owed, same reasoning as `G-PCX`'s `headop`/`G-FRA`.**
`copulaPrecedesThroughDeterminer` is reached only through `dropsScopeAdjunct`, a backend-independent
precondition checked before either Entailer backend is ever consulted (`24GROUND-P41`'s own hoist
structure, `G-PCX/CONTRACT.md` §3's own established fact for this same function) — so this cannot vary by
backend; a mutant that proved otherwise would be the finding, not a gap in this unit's coverage.

---

## §4 FIXTURE

All five rows are hand-built minimal pairs (no corpus/retrieval/server needed — `ChunkBacksClaim` takes
two strings directly, the same posture `G-FPR §4`/`G-PCX §4`/`G-FRA §4` all take).

```
admit_1 : premise = "Project Falcon is the designated backup generator for the main switchgear,
                     commissioned in 2019."
          claim   = "Project Falcon is the designated backup generator, commissioned in 2019."
          why     = the carve-out's own intended shape: determiner directly introduces the noun phrase
                     that itself governs "for", nothing else between copula and "for". Must ADMIT.

admit_2 : premise = "Project Falcon is the designated backup generator unit for the main switchgear,
                     commissioned in 2019."
          claim   = "Project Falcon is the designated backup generator unit, commissioned in 2019."
          why     = the same shape, a two-word noun phrase in apposition ("generator unit") — proves a
                     bound cannot simply require exactly one noun between determiner and "for". Must ADMIT.

ctl     : premise = "The valve is rated for a maximum pressure of 200 bar, per the inspection log."
          claim   = "The valve is rated, per the inspection log."
          why     = the function's own named control (support.go:3036-3037's doc comment, "Pump A IS
                     RATED for..." restated in a different domain): no determiner between copula and
                     "for" at all. Must stay REFUSED regardless of how the scan is bounded.

find_1  : premise = "The valve is a component rated for a maximum pressure of 200 bar, per the
                     inspection log."
          claim   = "The valve is a component that is rated, per the inspection log."
          why     = 24GROUND-P49's finding. Identical over-generalization to `ctl`, defeated only because
                     "a component" (a harmless, determiner-bearing noun phrase) now sits between "is" and
                     "rated" — the backward scan reaches "a"'s determiner before it reaches "is"'s copula
                     and never notices "rated", a participle, intervenes. Must stay REFUSED; wrongly
                     ADMITTED at HEAD.

find_2  : premise = "The gauge is a sensor calibrated for readings up to 500 degrees, per the
                     maintenance log."
          claim   = "The gauge is a sensor that is calibrated, per the maintenance log."
          why     = the same gap, independently worded (different noun, different participle, different
                     domain) — rules out a one-off wording fluke. Must stay REFUSED; wrongly ADMITTED at
                     HEAD.
```

**MEASURED, isolating the mutation and reverting after (§0):** forcing `copulaPrecedesThroughDeterminer`
to unconditionally return `false` flips `admit_1`/`admit_2` to wrongly refused and `find_1`/`find_2` to
correctly refused; `ctl` is unaffected either way.

---

## §5 NAMED RESIDUALS — surfaced, not buried

1. **This unit gates the over-admission direction of `24GROUND-P49` only.** The secondary, lower-severity
   under-coverage gap the same finding names (bare-verb-governed `"used for X"` essential restrictions,
   e.g. `"The bayonet is used for close combat..."`) is `gates/grounding-premise-construction/CONTRACT.md`
   §5 item 1's own already-named residual, confirmed rather than freshly gated — a fix for THIS unit's two
   rows does not close that residual, and this unit does not attempt to.
2. **This unit does not certify that `find_1`/`find_2` exhaust the "intervening noun phrase before the
   true governor of for" gap class.** Both rows share one trigger shape: exactly one inserted noun phrase,
   one participle, one `"for"`. It does not vary: two or more inserted noun phrases in series, a
   participle that is itself the sentence's finite verb rather than a reduced relative (`"The valve, a
   component, is rated for..."`), or the governing word being a finite verb rather than a participle
   (`"The valve is a component we rated for..."`). A fix narrow enough to green exactly these two rows and
   no others would be defensible only if the owed mutant (§6) cannot tell the difference.
3. **Real-on-box-entailer behaviour for these exact pairs is UNMEASURED BY THIS GATE**, same residual
   `G-PCX §5`/`G-FRA §5` both already name for `headop`-adjacent mechanisms — the hoist structure is why
   they are expected to agree, not a substitute for measuring the real backend directly.
4. **Served-wire half not gated here**, the same residual every sibling unit in this arc names: this unit
   is at the `ChunkBacksClaim` level and does not observe whether a fix, once applied, actually reaches
   `/v1/ask`.
5. **No corpus-scale replay of how often this exact trigger shape occurs in the real ingested corpus** —
   `24GROUND-P49`'s own "not run, gap named" section already states this; this gate reproduces the
   mechanism-level defect, not a population rate.

---

## §6 THE OWED CERTIFYING MUTANT (at acceptance, not now)

No mutant is owed at authoring: `G-HOS-find-1`/`G-HOS-find-2` are already RED against the real, shipped
product (§1, §3, measured by this reviewer), so the finding is reproduced, not hypothesised. At
acceptance, once a fix lands, at minimum the following must be measured:

1. **A mutant that deletes whichever bound the builder adds** to `copulaPrecedesThroughDeterminer` (i.e.
   reverts to the unbounded scan) — `G-HOS-find-1`/`G-HOS-find-2` must go RED again (green-before), while
   `G-HOS-admit-1`/`G-HOS-admit-2`/`G-HOS-ctl` stay green.
2. **A mutant that over-narrows the bound** (e.g. requiring the determiner to be the clause's only
   determiner, or requiring the noun phrase between determiner and `"for"` to be exactly one token) —
   `G-HOS-admit-2` must go RED (wrongly refused) while `G-HOS-find-1`/`G-HOS-find-2` stay green (still
   correctly refused) and `G-HOS-admit-1`/`G-HOS-ctl` stay green.
3. **`gates/grounding-premise-construction` re-run in FULL, unmutated, confirmed to STAY green** against
   the bounded `copulaPrecedesThroughDeterminer`, the same shared-function regression discipline `D-32`
   bind 4(b) and every sibling CONTRACT in this arc already use, since `G-PCX-headop`'s own fixture calls
   this exact function and must still be admitted after the bound lands.
4. **`gates/grounding-fronted-redundancy` re-run in FULL, unmutated, confirmed to STAY green** — not
   because it calls this function (it does not, §0's isolation confirms `G-FRA`'s mechanism is entirely
   `dropsFrontedAdjunct`), but because both units touch `api/grounding/support.go` in the same acceptance
   window and a regression check costs nothing to run.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-10-12 | Unit created. `HOS-1`/`HOS-2` frozen; five rows (`G-HOS-admit-1`, `G-HOS-admit-2` the accepted shape; `G-HOS-ctl` the carve-out's own already-established control; `G-HOS-find-1`, `G-HOS-find-2` the finding, two independently-worded minimal pairs); scope explicitly limited to the over-admission direction. | `OPEN-FINDINGS` **`24GROUND-P49`** (HIGH, filed by the prover, pass 208). `G-PCX`'s own ACCEPTED `headop` fix (`copulaPrecedesThroughDeterminer`) over-admits whenever a harmless, determiner-bearing noun phrase sits between the copula and the participle that actually governs the `"for"` being evaluated — backend-independent, the unsafe side of `docs/00` §47's asymmetry. |
