# 24GROUND-P45 — which hoisted guard refuses the true claims (operator's session hand, 2026-10-12 11:10)

Input for `D-32`. Development clone at main `df520c2d3`; the same 92 live spans as the rest of this
directory, replayed through `grounding.ChunkBacksClaim` with the REAL entailer. Expected verdicts are the
session hand's readings in `p43-candidate-rows.json` (13 admit, 3 refuse).

## A correction first

`24GROUND-P45`'s row says the nine still-refused true claims are refused because a heading, bullet or
footnote marker is glued into the premise sentence. **That mechanism is wrong, and the builder's report
(`REPORT-24GROUND-P45-builder.md`) is right.** The error is the session hand's: `why.txt` was produced by a
scratch probe that split premises with `splitSentences`, while the production path splits with
`splitLines`/`splitClauseUnits` before any guard runs, so the glue the probe showed never reaches the
guards. What was measured correctly — and still stands — is the OUTCOME: nine true claims refused under
the real backend. What refuses them is the adjunct guard reading ordinary noun-phrase structure as a
dropped adjunct, as the builder's table shows row by row.

## The measurement

Four variants of the hoisted call position in `Veto.sentenceBacks` / `sentenceScore`. "norm" folds the
typographic hyphens, quotes and spaces the generator emits (U+2011 etc.) to ASCII in the claim first.

| variant | true claims admitted (of 13) | correct refusals kept (of 3) | any other span changed vs before the hoist |
|---|---|---|---|
| both guards (main today) | 4 | 3 | 0 |
| both guards + norm | 5 | 3 | 0 |
| frame guard only (adjunct guard not applied here) | 12 | 2 | 0 |
| frame guard only + norm | 12 | 2 | 0 |

- **The adjunct guard accounts for eight of the nine false refusals.** The ninth ("Project Grayburn is the
  replacement project for SA80.") is the frame guard: `expected` sits in the sentence's OTHER clause
  ("…, expected to be delivered in 2026") and the claim does not assert that clause.
- **The frame guard alone keeps the two clear catches** — both are a dropped `could` ("could constitute
  collective countermeasures" → "States may employ…"; "could also amount to… freezing of assets" → "A
  state can freeze assets…").
- **The one refusal the adjunct guard adds** in this sample is "The L22A2 variant is used primarily by dog
  handlers." against "…used primarily by vehicle and helicopter crews for self-defence and by dog
  handlers." — a real misreading, and the weakest of the three.
- **Typography is a small, separate, real thing:** the generator writes `self‑defence` with U+2011; one row
  is recovered by folding it. Worth doing wherever claims are compared to source text; not the main effect.

## Why "frame guard only" is not simply the answer

Run against the gates in the same clone (`variant-gates.log` in `/private/tmp/sc-dev`, summarised):

| gate | main | frame guard only |
|---|---|---|
| `grounding-backend-parity` (G-BKP) | green | green — its eleven refuse-rows do not need the adjunct hoist |
| `grounding-frame-precision` (G-FPR, accepted r260) | green | **RED** — its scope-restriction control must stay refused under the real backend, and only the adjunct guard refuses it |
| `grounding-premise-construction` (G-PCX) | red | red in its lexical arm (the lexical backend applies the same conditions itself) |
| `grounding-support` | green | green |

So the adjunct guard is doing one job that is wanted (a claim that drops a RESTRICTING scope — "for factory
acceptance builds" — must not certify) and one that is not (treating a name with a comma in it, an
appositive subject, or a modifier inside a clause the claim does not assert, as a dropped adjunct).

## What would separate the two, as properties for the gate

1. A leading comma-delimited segment counts as a fronted adjunct only when it is adverbial — it opens with
   a preposition, a subordinator or a participle ("In exercises, …", "As of February 2025, …", "When …,").
   A leading NOUN PHRASE is the subject or part of a name, not an adjunct: "Sight Unit Small Arms, Trilux
   (SUSAT) or …", "A shortened carbine variant, the L22A2, is used …".
2. A scope adjunct counts as dropped only when the claim asserts the predicate it restricts. "for the SA80"
   restricts "is the replacement project"; a claim about the delivery date drops that whole clause and
   restricts nothing.
3. A frame operator binds the clause it is in. `expected` in "…, expected to be delivered in 2026" does not
   frame "is the replacement project for the SA80".
4. Controls that must stay refused: the three in `p43-candidate-rows.json`, `G-FPR`'s own controls, and the
   existing fronted-adjunct and scope-baseline fixtures.

These are offered as raw material, not a contract.

## Also found while measuring: `gates/L3.8` is red on main

`TestGL38X10d` and `TestGL38X10i` fail at main with `refused_claims=5, want 3` (and five measured spans for
seven known-measured claims). Bisected in the same clone: green at `8b9148787`, red at `5a80379bd` (the
`24GROUND-P41` hoist), still red at `807491982` (the G-FPR fix). The hoist refuses two of that accepted
gate's own seven known-measured fixture claims under the real entailer. Filed as `24GROUND-P47`.
