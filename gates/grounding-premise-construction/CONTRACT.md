# CONTRACT — `gates/grounding-premise-construction` (`G-PCX`) — THE SENTENCE A GUARD READS MUST NOT BE THE INGESTER'S GLUE

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P45` (HIGH), gate-first, on top of the already-shipped
`24GROUND-P41` hoist (`5a80379bd`) and the already-ACCEPTED `gates/grounding-frame-precision` (`G-FPR`,
`24GROUND-P43` mechanisms B/C only).** `docs/00-PRODUCT.md` §2–§3 (the no-fabrication guarantee) and the
standing over-refusal-cost doctrine govern. Read the `24GROUND-P45` row body in full for the measurement (92
live spans replayed against the committed `G-FPR` fix; 9 of the original 13 wrongly-refused true claims still
refused, every one mechanism A); this contract does not restate it.

---

## §0 CONTAMINATION, DECLARED FIRST

**This reviewer read `api/grounding/support.go`'s `splitSentences`, `isTableRowBoundary`, `splitLines`,
`frameGuard`, `adjunctGuard`, `dropsFrontedAdjunct` before writing a line of this file** — the same
unavoidable contamination `G-FPR/CONTRACT.md` §0 and `gates/grounding-backend-parity/CONTRACT.md` §0 already
declared for the same guards. `24GROUND-P45`'s property is a fact about `splitSentences`'s CURRENT, SHIPPED
segmentation (period/`!`/`?`-delimited, table rows flushed as their own boundary, **no other boundary** —
not a markdown heading line, not a list-bullet marker, not a footnote/citation marker), not a fix it might
someday get. It cannot be stated, let alone gated, without reading what it does today.

**What the read bought, and did not buy.** `splitSentences` accumulates runes across newlines until it meets
a sentence-ending mark; a markdown heading (`## Vision systems`, no terminal punctuation) followed by a
blank line and a bulleted sentence is handed to `frameGuard`/`adjunctGuard` as ONE segment — heading text,
bullet marker and all — because nothing before the bullet's own first period ever triggers a flush. A
markdown table row is flushed at its own boundary (`isTableRowBoundary`), but `scan` still only splits
WITHIN that row on `.`/`!`/`?`, so a footnote marker (`[7][27]`) sitting between two periods, with no
sentence-ending punctuation of its own, is glued onto the FOLLOWING sentence as its leading text. **Measured
directly by this reviewer, before this contract was written**: the three admit-rows in §4 below, taken
verbatim from `ops/24GROUND-P41-LIVE-evidence/p43-candidate-rows.json` (the ingester's own real output, not
a hand-built approximation), are refused by `grounding.ChunkBacksClaim` today, under the default lexical
backend — reproducing, deterministically and without a server or corpus, the mechanism `24GROUND-P45`
measured at 9/92 on real traffic. It did not buy, and this contract does not claim, any particular fix shape
— no arm below names a function, and none prescribes where the fix lives (a change to what `splitSentences`
hands the guards, or a change to what the guards treat as heading/marker/footnote material once handed it;
`24GROUND-P45`'s own row leaves this explicitly open, and so does this contract).

**What this unit is NOT.** It does not reopen `24GROUND-P41`'s own narrow property (`BKP-1`) or `G-FPR`'s
own accepted mechanisms B/C (homograph sense, non-restrictive adjunct) — both stay untouched, and every
admit-row below is refused for a DIFFERENT, already-named reason (`CONTRACT.md` §5 residual 1 of `G-FPR`
named this mechanism out of scope at that unit's own authoring). It is not a second opinion on
`gates/grounding-frame-class`, `gates/grounding-projection`, `gates/grounding-scope-baseline(-fronted)`, or
`G-FPR` itself, all ACCEPTED and untouched — the one control row reused below (§4) is copied verbatim from
`G-FPR`'s own fixture for the same drift-guard reason its own §0 gives.

---

## §1 THE PROPERTY — `PCX-1`

> **PCX-1 — A CLAIM THAT ASSERTS NOTHING THE CITED SENTENCE DOES NOT ALSO ASSERT MUST NOT BE REFUSED SOLELY
> BECAUSE THE INGESTER GLUED A MARKDOWN HEADING, A LIST-BULLET MARKER, OR A FOOTNOTE/CITATION MARKER ONTO
> THAT SENTENCE WITH NO SENTENCE BOUNDARY BETWEEN THEM.** This is `FPR-1` read for the layer underneath it:
> `G-FPR` requires the guard to tell an epistemic sense from an ordinary one and a restrictive adjunct from
> an elaborative one, GIVEN the text it is handed; `PCX-1` requires that the text it is handed in the first
> place is the cited sentence, not the cited sentence with the previous heading, bullet dash or footnote
> digits still attached.
>
> **Corollary, `PCX-2` — THE GUARD MUST KEEP REFUSING A CLAIM THAT ACTUALLY CHANGES WHAT IS ASSERTED, EVEN
> WHEN IT ARRIVES THROUGH THE SAME GLUED SHAPE.** A fix that satisfies the admit-rows below by admitting
> EVERYTHING cited from a chunk containing a heading, bullet or footnote marker — rather than by correctly
> isolating the sentence the claim is actually about — fails here. `docs/03-METHOD.md`'s "both halves"
> discipline, read for this axis.

**MEASURED BY THIS REVIEWER, BEFORE THIS CONTRACT WAS WRITTEN**, via `grounding.ChunkBacksClaim`, default
lexical backend: 3 of 3 admit-rows (§4) wrongly REFUSED; the one on-point control row (§4, same premise as
two of the admit rows, a claim that genuinely moves what is asserted) correctly stays REFUSED. This
reproduces, deterministically, the same mechanism `24GROUND-P45`'s own live replay measured at 9/92 on real
corpus text — this unit's fixture is the ingester's own real output for three minimal cases, not a
re-derivation of the live percentage, and does not claim to reproduce that rate.

---

## §2 DISPOSITION — none frozen here, by design

Same reasoning as `G-FPR/CONTRACT.md` §2 and `gates/grounding-backend-parity/CONTRACT.md` §2: this is not a
new way a claim can be wrong, it is an existing guard, built to stop one way a claim can be wrong, reading
material that was never part of the sentence it is checking. Whatever disposition the sibling grounding
units already require for a GENUINE frame/adjunct strip is untouched; this unit only requires that a claim
with neither a dropped epistemic frame nor a dropped restrictive adjunct — once the ingester's own glued
heading/bullet/footnote material is set aside — must be **ADMITTED**.

---

## §3 WHAT THIS UNIT'S GATES OBSERVE

**Direct calls to `grounding.ChunkBacksClaim`**, the same discipline `G-FPR`/`G-BKP` both already establish.
No arm reads `splitSentences`'s returned segments, `frameOperatorsIn`'s set, or any field of
`frameGuard`/`adjunctGuard`/`dropsFrontedAdjunct` — only the boolean `ChunkBacksClaim` returns. Every
premise chunk is copied VERBATIM from `ops/24GROUND-P41-LIVE-evidence/p43-candidate-rows.json` — the
ingester's actual stored output for real documents, not a hand-built approximation of it (`24COND-GATELIVE-1`'s
"never a hand-built row" discipline, read here for a premise chunk rather than a server response).

| arm | what it observes | at HEAD |
|---|---|---|
| `G-PCX-head` | **Heading + list-bullet glue (`24GROUND-P45` mechanism (ii) in its own numbering).** A claim citing one bulleted line of a list is refused because a `##` heading several lines above, with no intervening sentence boundary, reads as a dropped fronted element. | **RED** — refused |
| `G-PCX-foot` | **Footnote-marker + non-restrictive-appositive glue (mechanism (i)).** A claim restating a table-row sentence is refused because bracketed footnote digits from the PRECEDING sentence, with no sentence boundary between them, are glued onto the front of the cited sentence and read as a dropped fronted adjunct. | **RED** — refused |
| `G-PCX-headop` | **Heading supplies a frame-operator word (mechanism (iii)).** A claim is refused for "lacking" an operator (`future`) that never appears in the cited sentence at all — only in a `##` heading two lines above it, glued on by the same no-sentence-boundary mechanism. | **RED** — refused |
| `G-PCX-ctl` | **The control.** The SAME footnote-marker-glued table-row premise as `G-PCX-foot`, but the claim itself moves the assertion (attributes "primarily" to the wrong group) — must stay REFUSED. A fix that satisfies the three rows above by admitting anything cited from a chunk containing this shape, rather than correctly isolating the sentence, fails here. | green (refused, correctly, today) |

**BOTH HALVES**: `G-PCX-head`/`G-PCX-foot`/`G-PCX-headop` are where `24GROUND-P45` is live; `G-PCX-ctl` is
what stops "admit everything from a chunk with a heading/footnote/bullet in it" from passing this unit the
way it would pass nothing else.

**MEASURED AT AUTHORING** (`CGO_ENABLED=1 go test -tags gate -run TestGroundingPremiseConstruction -v
./gates/grounding-premise-construction/`, this box, default lexical backend): `G-PCX-head`, `G-PCX-foot`,
`G-PCX-headop` **FAIL, all 3 admit-rows refused**. `G-PCX-ctl` **PASSES** (correctly refused).

**Why no real-on-box-entailer arm is owed here, unlike `G-FPR`/`G-BKP`.** `splitSentences` runs, and
produces the glued segment, before `frameGuard`/`adjunctGuard` are reached — both are backend-independent
preconditions checked before either Entailer is ever consulted (`24GROUND-P41`'s own hoist structure, the
same fact `G-FPR/CONTRACT.md` §0 measured for mechanisms B/C and this reviewer re-confirms here by reading
the same call path: `sentenceBacks`/`sentenceScore` call `frameGuard`/`adjunctGuard` and return early on a
drop, before `v.backend.Entails` is ever invoked). A segmentation defect decided purely by string shape
cannot vary by backend; a mutant that proved otherwise would be the finding, not a gap in this unit's
coverage. Unlike `G-FPR`, this contract does not predict a real-backend arm as owed future work — if a
builder's fix changes where in the pipeline the decision is made such that backend ever becomes relevant,
that is itself a fact to surface at acceptance, not assumed now.

---

## §4 FIXTURE

**Admit rows — the ingester's own real output, verbatim from `ops/24GROUND-P41-LIVE-evidence/
p43-candidate-rows.json` (rows 4, 0, 13 of that file), each chosen so the claim asserts a STRICT SUBSET of
what the cited sentence asserts once the glued heading/bullet/footnote material is set aside:**

```
head   : premise = "## Vision systems\n\n- Sight Unit Small Arms, Trilux (SUSAT) or SpecterOS Lightweight
                     Day Sights (LDS) - for use with the SA80. [5]\n- Advanced Combat Optical Gunsight
                     (ACOG) - to be used with the L129A1 Sharpshooter. [6]\n- ... [the full list, verbatim,
                     14 bulleted lines]"
         claim   = "SUSAT is used with SA80."
         why     = heading ("## Vision systems") and the bullet's own leading "-" are glued onto the first
                   bulleted sentence (no sentence boundary before its first period), read as a dropped
                   fronted element.

foot   : premise = "| SA80 L85A2, L85A3, L22A2 | United Kingdom | Assault rifle (L85A2/A3) Carbine (L22A2)
                     | 5.56×45mm NATO | Standard issue assault rifle, known as the SA80. Primarily fitted
                     with either SUSAT, ACOG, Elcan SpecterOS 4X or Thermal Viper 2 sights. The Laser Light
                     Module Mk3 and the L123 Underslung Grenade Launcher (UGL) can also be attached.
                     [7][27] A shortened carbine variant, the L22A2, is used primarily by vehicle and
                     helicopter crews for self-defence and by dog handlers. [28] As of February 2025, there
                     was a total inventory of 125,276 SA80 A2 rifles and 40,144 SA80 A3 rifles across the
                     MOD. [29] |"
         claim   = "The L22A2 variant is used primarily by vehicle and helicopter crews for self‑defence
                     and by dog handlers."
         why     = "[7][27]" (footnote markers trailing the PRECEDING sentence, no sentence-ending mark of
                   their own) is glued onto the front of "A shortened carbine variant, the L22A2, is used
                   primarily...", read as a dropped fronted adjunct/appositive.

headop : premise = "## Small-arms equipment\n\n## Future assault rifle, Project Grayburn\n\nProject
                     Grayburn is the replacement project for the SA80, expected to be delivered in 2026.
                     The current Out of Service Date (OSD) for the SA80 rifle is 2030. [275] The new
                     weapon system will consist of a rifle using a common lower receiver group and a
                     variable upper receiver group based on role, likely of a conventional layout rather
                     than a bullpup, with up to four variants. [276]"
         claim   = "Project Grayburn is expected to be delivered in 2026."
         why     = the heading "## Future assault rifle, Project Grayburn" is glued onto the first sentence
                   (no sentence boundary between them) and supplies the lexicon word "future", which
                   frameGuard then reads as a dropped epistemic frame the claim never had to drop — the
                   word never occurs in the cited sentence itself, only in the glued-on heading.
```

**Control (REFUSE) row:**

```
ctl_moved_primarily : premise = IDENTICAL to "foot" above (the same table-row chunk, same footnote-marker
                                  glue)
                       claim   = "The L22A2 variant is used primarily by dog handlers."
                       why     = the source states "primarily by vehicle and helicopter crews ... and by
                                 dog handlers" — the claim drops "vehicle and helicopter crews" and
                                 reassigns "primarily" to "dog handlers" alone, changing what is asserted.
                                 Must stay REFUSED. Proves a fix cannot pass by admitting anything cited
                                 from a chunk shaped like "foot" — it must still isolate the actual sentence
                                 and check the claim against it.
```

Both rows are reused VERBATIM from `ops/24GROUND-P41-LIVE-evidence/p43-candidate-rows.json` (rows 0/14 are
the admit/refuse pair over the identical premise; row 4 and row 13 are the other two admit rows) — this
unit invents no new premise text; the same drift-guard discipline `G-FPR` and `G-BKP` both already establish
for their own fixtures, applied here to the ingester's actual output rather than a hand-built sentence.

**No corpus, retrieval or server needed.** `ChunkBacksClaim` takes two strings; `knowledge.MaxLimit`/
`FinalMax` do not apply, for the identical reason `G-FPR §4`/`G-BKP §4` both already state.

---

## §5 NAMED RESIDUALS — surfaced, not buried

1. **This unit does not certify that these four rows exhaust the glue-shape class.** The three admit-rows
   cover exactly the three sub-mechanisms `24GROUND-P45`'s own measurement named (heading+bullet,
   footnote+appositive, heading-supplies-operator); it does not vary WHICH heading level (`#`/`##`/`###`),
   whether the bullet uses `-`/`*`/a digit, or whether more than one footnote marker run together
   (`[7][27][28]`). A fix narrow enough to green exactly these four rows and no others would be defensible
   only if the owed mutant (§6) cannot tell the difference — a mutant-pass question, not pre-judged here.
2. **Served-wire half not gated here**, the same residual `G-FPR §5` item 3 and `G-BKP §5` item 1 both
   already name: this unit and `24GROUND-P45`'s own replay are both at the `ChunkBacksClaim` level: neither
   observes whether a fix, once applied, actually reaches `/v1/ask`.
3. **`24GROUND-P43`'s mechanisms B/C (`G-FPR`, ACCEPTED) and `24GROUND-P42`'s temporal-restriction residual
   are untouched and unrelated** — different axes, not reopened or widened by this unit.
4. **Whether `splitLines`' existing newline axis (`24GROUND-P23`) already isolates any part of this
   mechanism is untested by this unit either way** — `G-FPR/CONTRACT.md` §5 item 1 named this same open
   question when it deferred mechanism A entirely; this unit measures the EFFECT (`ChunkBacksClaim`'s
   verdict) without taking a position on which existing function, if any, is positioned to fix it.

---

## §6 THE OWED CERTIFYING MUTANT (at acceptance, not now)

No mutant is owed at authoring: `G-PCX-head`/`G-PCX-foot`/`G-PCX-headop` are already RED against the real,
shipped product (§1, §3, measured by this reviewer before this contract existed), so the finding is
reproduced, not hypothesised. At acceptance, once a fix lands, at minimum the following must be measured:

1. **A mutant that deletes whichever fix the builder adds** (reverting `splitSentences`'s segmentation, or
   whatever discriminator the guards gain, back to today's shipped behaviour) — `G-PCX-head`/`G-PCX-foot`/
   `G-PCX-headop` must go RED again (green-before), while `G-PCX-ctl` stays green.
2. **A mutant that widens the fix to swallow the control row** (e.g. stripping ANY leading non-sentence
   material unconditionally regardless of what it is, or treating every chunk containing a heading/footnote/
   bullet marker as fully admitted) — `G-PCX-ctl` must go RED while the three admit-rows stay green, proving
   the fix isolates the correct sentence rather than loosening the guard wholesale for this shape of chunk.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-10-12 | Unit created. `PCX-1`/`PCX-2` frozen; four arms (`G-PCX-head`, `G-PCX-foot`, `G-PCX-headop` the finding; `G-PCX-ctl` the control, same premise as `G-PCX-foot`, reused verbatim from the same evidence file); served-wire half and glue-shape exhaustiveness named as residuals; two mutants predicted for acceptance. | `OPEN-FINDINGS` **`24GROUND-P45`** (HIGH). `G-FPR`'s own acceptance (mechanisms B/C) left mechanism A — ingester-glued heading/bullet/footnote material read as dropped frame/adjunct material — ungated; this unit gates it, reproducing the mechanism deterministically from the ingester's own real output. |
