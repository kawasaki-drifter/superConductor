# CONTRACT — `gates/grounding-premise-construction` (`G-PCX`) — THREE NAMED GAPS MEASURED ON THE INGESTER'S OWN OUTPUT, NONE OF THEM THE GLUE

**CORRECTED 2026-10-12 under `D-32` (delegated, `ops/conductor/DECISIONS-LOG.md`) — see the change log at
the foot of this file.** This unit's §0/§1/§3/§5 originally named ONE mechanism for all three admit-rows
below — `splitSentences` gluing a markdown heading, bullet marker, or footnote marker onto a sentence with
no boundary between them, misread by `frameGuard`/`adjunctGuard`. The builder measured that premise FALSE
for every row (`REPORT-24GROUND-P45-builder.md`, `TODO-24GROUND-P45-builder.md`): `splitLines` already
isolates the glued material onto its own `chunkFact`, before `frameGuard`/`adjunctGuard` ever run, and
hand-stripping every trace of the markdown from each premise leaves the refusal unchanged, byte-identical.
`D-32` directed this correction rather than a reopening of any ACCEPTED unit; the true mechanisms, named
below, are each a distinct, pre-existing gap in a function `G-FPR`, `G-SBLF`, or `grounding-support` already
own part of, encountered on premise text shaped the way the real ingester actually produces it.

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P45` (HIGH), gate-first, on top of the already-shipped
`24GROUND-P41` hoist (`5a80379bd`) and the already-ACCEPTED `gates/grounding-frame-precision` (`G-FPR`,
`24GROUND-P43` mechanisms B/C only).** `docs/00-PRODUCT.md` §2–§3 (the no-fabrication guarantee) and the
standing over-refusal-cost doctrine govern. Read the `24GROUND-P45` row body in full for the measurement (92
live spans replayed against the committed `G-FPR` fix; 9 of the original 13 wrongly-refused true claims still
refused, every one mechanism A); this contract does not restate it. **That 92-span population measurement
(`24GROUND-P45-CORRECTION`, folded into `D-32`) independently confirms the corrected mechanisms below**:
`dropsScopeAdjunct` accounts for eight of the nine casualties and `dropsFrontedAdjunct` for the ninth —
matching the `headop`/`head` split named here exactly.

---

## §0 CONTAMINATION, DECLARED FIRST

**This reviewer read `api/grounding/support.go`'s `splitLines`, `frameGuard`, `adjunctGuard`,
`dropsFrontedAdjunct`, `dropsScopeAdjunct`, `sentenceBacksClaim`'s condition (3), and `admitsBlockRelocation`
before correcting this file** — the same unavoidable contamination `G-FPR/CONTRACT.md` §0 and
`gates/grounding-backend-parity/CONTRACT.md` §0 already declared for the shared guards, now extended to the
functions the builder's measurement (`REPORT-24GROUND-P45-builder.md`) actually traced each refusal to.
`24GROUND-P45`'s property, as corrected, is a fact about three SPECIFIC, PRE-EXISTING gaps, not about
`splitSentences`'s segmentation at all — the segmentation theory this §0 originally stated is MEASURED
FALSE (`D-32`) and is not restated here as fact.

**The three mechanisms, each confirmed by isolating the row with every trace of markdown/footnote material
hand-stripped — the refusal is unchanged, byte-identical, so the glue plays no role in any of them:**

- **`head`** — `dropsFrontedAdjunct` reads the entity's full designation, immediately followed by its own
  parenthetical acronym (`"Sight Unit Small Arms, Trilux (SUSAT)..."`), as a dropped fronted adjunct when
  the claim cites the entity by the acronym alone (`"SUSAT"`). The function has no discriminator for a full
  name standing in apposition to its own acronym — a different gap from the baseline-condition carve-out
  `gates/grounding-scope-baseline-fronted` (`G-SBLF`, `D-14`) already added to the same function, which
  covers a different trigger shape entirely.
- **`headop`** — `dropsScopeAdjunct` reads a fronted `"for X"` phrase (`"for the SA80"`) as a dropped,
  unflagged scope-restricting adjunct. The claim never mentions the phrase, but the cited sentence does not
  need it to assert what the claim asserts: `"for the SA80"` states the SOLE stated use of the subject
  (an essential restriction), not a separable elaboration — a reading `24GROUND-P43` mechanism C's
  sense/purpose-elaboration discriminator (`G-FPR`, ACCEPTED) does not yet cover.
- **`foot`** — first, a fixture-authoring bug, now corrected in this same pass: the claim text carried a
  Unicode non-breaking hyphen (`U+2011`) in `"self‑defence"` where the premise (both copied verbatim from
  the same evidence JSON) carries the plain ASCII hyphen — different tokens, so `sentenceBacksClaim`'s
  condition (1) content-coverage refused on that alone. **Re-measured after the fix: still refused.** The
  live cause is condition (3)'s order/relation check: the claim's bigram `(l22a2, variant)` is the REVERSE
  of the premise's own apposition `(variant, l22a2)` (`"...carbine variant, the L22A2,..."` vs the claim's
  `"The L22A2 variant..."`), and `admitsBlockRelocation` — `grounding-support`'s own SUP-2 discriminator,
  `24GROUND-P37`, built to separate a genitive/PP alternation from a true relation inversion — does not
  recognise this appositive clause-order flip as a relocation: the candidate block, sliced from the claim's
  own token order, is not found in that order anywhere in the premise, so neither split the function tries
  satisfies `containsRun` on both halves (see that function's own doc comment, which names a different edge
  case as its "ceiling" — this is a further, previously unmeasured gap in the same function, not the one
  already on record).

**What this unit is NOT.** It does not reopen `24GROUND-P41`'s own narrow property (`BKP-1`), `G-FPR`'s own
accepted mechanisms B/C (homograph sense, non-restrictive adjunct), `G-SBLF`'s `D-14` baseline-condition
carve-out, or `grounding-support`'s own ACCEPTED `SUP-2` coverage (`G-SUP-d/i/j/k/l/m/n`) — all stay
untouched; every admit-row below is a DIFFERENT, specifically-named gap in one of those same functions,
triggered by premise text shaped the way the real ingester actually produces it, not a second opinion on
anything those units already certified. It is not a second opinion on `gates/grounding-frame-class`,
`gates/grounding-projection`, `gates/grounding-scope-baseline`, or `G-FPR` itself, all ACCEPTED and
untouched — the one control row reused below (§4) is copied verbatim from `G-FPR`'s own fixture for the
same drift-guard reason its own §0 gives. Per `D-32`'s own ruling: a fix for `head`/`headop` landing inside
`dropsFrontedAdjunct`/`dropsScopeAdjunct` is ordinary build-phase work gated by THIS unit, not a reopening of
`G-FPR`'s or `G-SBLF`'s CONTRACTs — `G-SBLF`'s own CONTRACT states outright that no arm of a sibling unit
names those functions or a call order, so a sibling gate on the same shared function is the tree's own
established shape.

---

## §1 THE PROPERTY — `PCX-1`

> **PCX-1 — A CLAIM THAT ASSERTS NOTHING THE CITED SENTENCE DOES NOT ALSO ASSERT, ON PREMISE TEXT SHAPED THE
> WAY THE REAL INGESTER PRODUCES IT, MUST NOT BE REFUSED BY A GAP IN AN EXISTING GUARD'S OWN DISCRIMINATOR.**
> Corrected under `D-32`: this is no longer one property about ingester glue — it is three named gaps, each
> in a function a sibling unit already owns part of, each measured to persist with every trace of markdown
> hand-stripped from the premise: `dropsFrontedAdjunct`'s gap on a full-designation-then-acronym entity
> (`head`); `dropsScopeAdjunct`'s gap on a fronted `"for X"` essential-restriction reading (`headop`); and
> `admitsBlockRelocation`'s gap on an appositive clause-order flip, once the fixture's own hyphen-encoding
> bug is corrected (`foot`). `PCX-1` requires each guard to tell its OWN already-drawn distinction correctly
> on these shapes; it does not require, and this contract does not claim, that any of the three shares a
> root cause with either of the other two.
>
> **Corollary, `PCX-2` — EACH GUARD MUST KEEP REFUSING A CLAIM THAT ACTUALLY CHANGES WHAT IS ASSERTED, EVEN
> WHEN IT ARRIVES THROUGH THE SAME SURFACE SHAPE.** A fix that satisfies the admit-rows below by widening a
> guard's discriminator unconditionally — e.g. treating every full-name-then-acronym pair as equivalent
> regardless of the claim, or every fronted `"for X"` as elaborative, or every reordered appositive pair as
> a relocation regardless of whether the reorder changes the relation — fails here. `docs/03-METHOD.md`'s
> "both halves" discipline, read for this axis: the control row (§4) is what a fix of that unconditional
> shape would wrongly admit.

**MEASURED BY THE BUILDER (`REPORT-24GROUND-P45-builder.md`), CONFIRMED BY THIS REVIEWER AT THIS
CORRECTION**, via `grounding.ChunkBacksClaim`, default lexical backend: 3 of 3 admit-rows (§4) wrongly
REFUSED, each for the mechanism now named above rather than the segmentation theory this file originally
stated; the one on-point control row (§4, same premise as the `foot` admit row, a claim that genuinely moves
what is asserted) correctly stays REFUSED. This reproduces, deterministically, the same overall refusal rate
`24GROUND-P45`'s own live replay measured at 9/92 on real corpus text, and the per-mechanism split (`eight of
nine` to `dropsScopeAdjunct`, one to `dropsFrontedAdjunct`) matches `24GROUND-P45-CORRECTION`'s independent
92-span population measurement — this unit's fixture is the ingester's own real output for three minimal
cases, not a re-derivation of the live percentage, and does not claim to reproduce that rate.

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
No arm reads `splitLines`'s returned facts, `frameOperatorsIn`'s set, or any field of
`frameGuard`/`adjunctGuard`/`dropsFrontedAdjunct`/`dropsScopeAdjunct`/`admitsBlockRelocation` — only the
boolean `ChunkBacksClaim` returns. Every premise chunk is copied VERBATIM from
`ops/24GROUND-P41-LIVE-evidence/p43-candidate-rows.json` — the ingester's actual stored output for real
documents, not a hand-built approximation of it (`24COND-GATELIVE-1`'s "never a hand-built row" discipline,
read here for a premise chunk rather than a server response).

| arm | what it observes | at HEAD |
|---|---|---|
| `G-PCX-head` | **`dropsFrontedAdjunct` gap: full designation + own parenthetical acronym.** A claim citing an entity by its acronym alone (`"SUSAT"`) is refused because the function reads the entity's full designation, immediately followed by that same acronym in parentheses, as a dropped fronted adjunct — a gap distinct from `G-SBLF`'s `D-14` carve-out in the same function. | **RED** — refused |
| `G-PCX-foot` | **`admitsBlockRelocation` gap: appositive clause-order flip.** A claim restating a table-row sentence, with its subject's apposition reordered (`"the L22A2 variant"` for the premise's `"...variant, the L22A2,"`), is refused because the order/relation check's fallback does not recognise this reorder as a relocation of the chunk's own material — a further gap in `grounding-support`'s own `SUP-2` discriminator, distinct from the ceiling already on record for it. | **RED** — refused |
| `G-PCX-headop` | **`dropsScopeAdjunct` gap: fronted "for X" essential restriction.** A claim is refused because a fronted `"for the SA80"` phrase is read as a dropped, unflagged scope-restricting adjunct, when it in fact states the sole stated use of the subject (an essential restriction the claim does not need to repeat) rather than a separable elaboration — a reading `24GROUND-P43` mechanism C's discriminator does not yet cover. | **RED** — refused |
| `G-PCX-ctl` | **The control.** The SAME premise as `G-PCX-foot`, but the claim itself moves the assertion (attributes "primarily" to the wrong group) — must stay REFUSED. Proves a fix for `foot` cannot be "treat any reorder of this chunk's tokens as a relocation" — it must still distinguish a meaning-preserving reorder from one that changes what is asserted. | green (refused, correctly, today) |

**BOTH HALVES**: `G-PCX-head`/`G-PCX-foot`/`G-PCX-headop` are where `24GROUND-P45` is live; `G-PCX-ctl` is
what stops a relocation-check widening from admitting anything reordered out of the `foot`-shaped chunk,
the way it would admit nothing else.

**MEASURED AT THIS CORRECTION** (`CGO_ENABLED=1 go test -tags gate -run TestGroundingPremiseConstruction -v
./gates/grounding-premise-construction/`, this box, default lexical backend, fixture's `foot` claim
re-encoded to the plain ASCII hyphen per §0): `G-PCX-head`, `G-PCX-foot`, `G-PCX-headop` **FAIL, all 3
admit-rows still refused — now for the mechanisms named above**. `G-PCX-ctl` **PASSES** (correctly refused).

**Why no real-on-box-entailer arm is owed for `head`/`headop`, unlike `G-FPR`/`G-BKP` — but `foot` is
different, and this contract does NOT claim the same for it.** `frameGuard`/`adjunctGuard` (which call
`dropsFrontedAdjunct`/`dropsScopeAdjunct`) are backend-independent preconditions checked before either
Entailer is ever consulted (`24GROUND-P41`'s own hoist structure, the same fact `G-FPR/CONTRACT.md` §0
measured for mechanisms B/C and this reviewer re-confirms here by reading the same call path:
`sentenceBacks`/`sentenceScore` call `frameGuard`/`adjunctGuard` and return early on a drop, before
`v.backend.Entails` is ever invoked) — so `head`/`headop` cannot vary by backend; a mutant that proved
otherwise would be the finding, not a gap in this unit's coverage. **`foot`'s mechanism is NOT one of
those two functions.** `admitsBlockRelocation` is reached only from `sentenceBacksClaim`'s own condition
(3), and `sentenceBacksClaim` is the LEXICAL backend's own definition (`lexicalEntailer.Entails` is its
only caller per `support.go`'s own comment at the real-specialist boundary) — the real entailer backend
never calls it at all. Whether the real backend admits `foot`'s claim for an entirely different reason, or
refuses it for one, is UNMEASURED by this contract and is NOT assumed either way — named as a residual
(§5) rather than claimed closed, unlike the uniform "no real-backend arm owed" this file originally stated
for all three rows together.

---

## §4 FIXTURE

**Admit rows — the ingester's own real output, verbatim from `ops/24GROUND-P41-LIVE-evidence/
p43-candidate-rows.json` (rows 4, 0, 13 of that file), each chosen so the claim asserts a STRICT SUBSET of
what the cited sentence asserts. Premise text is unedited ingester output, including the markdown/footnote
material that turned out NOT to be the cause (§0); the `foot` claim's hyphen encoding is corrected below,
the one fixture-authoring fix this correction makes:**

```
head   : premise = "## Vision systems\n\n- Sight Unit Small Arms, Trilux (SUSAT) or SpecterOS Lightweight
                     Day Sights (LDS) - for use with the SA80. [5]\n- Advanced Combat Optical Gunsight
                     (ACOG) - to be used with the L129A1 Sharpshooter. [6]\n- ... [the full list, verbatim,
                     14 bulleted lines]"
         claim   = "SUSAT is used with SA80."
         why     = dropsFrontedAdjunct reads "Sight Unit Small Arms, Trilux" — the full designation
                   immediately followed by its own parenthetical acronym "(SUSAT)" — as a dropped fronted
                   adjunct, because the claim cites the entity by the acronym alone. Confirmed unrelated to
                   the heading/bullet markdown: refused identically with every trace of it hand-stripped.

foot   : premise = "| SA80 L85A2, L85A3, L22A2 | United Kingdom | Assault rifle (L85A2/A3) Carbine (L22A2)
                     | 5.56×45mm NATO | Standard issue assault rifle, known as the SA80. Primarily fitted
                     with either SUSAT, ACOG, Elcan SpecterOS 4X or Thermal Viper 2 sights. The Laser Light
                     Module Mk3 and the L123 Underslung Grenade Launcher (UGL) can also be attached.
                     [7][27] A shortened carbine variant, the L22A2, is used primarily by vehicle and
                     helicopter crews for self-defence and by dog handlers. [28] As of February 2025, there
                     was a total inventory of 125,276 SA80 A2 rifles and 40,144 SA80 A3 rifles across the
                     MOD. [29] |"
         claim   = "The L22A2 variant is used primarily by vehicle and helicopter crews for self-defence
                     and by dog handlers."
         why     = admitsBlockRelocation does not recognise the claim's reordered apposition ("The L22A2
                   variant" for the premise's "...carbine variant, the L22A2,") as a relocation of the
                   chunk's own material — the claim's bigram (l22a2, variant) is the reverse of the
                   premise's (variant, l22a2), and no candidate split satisfies containsRun on both the
                   moved block and the remainder. Confirmed unrelated to the footnote markdown: refused
                   identically with "[7][27]" removed. CORRECTED FIXTURE NOTE: the claim's hyphen in
                   "self-defence" was previously U+2011 (non-breaking) against the premise's plain ASCII
                   hyphen — a fixture-authoring bug, fixed here; re-measured, the row is still refused, by
                   the mechanism above.

headop : premise = "## Small-arms equipment\n\n## Future assault rifle, Project Grayburn\n\nProject
                     Grayburn is the replacement project for the SA80, expected to be delivered in 2026.
                     The current Out of Service Date (OSD) for the SA80 rifle is 2030. [275] The new
                     weapon system will consist of a rifle using a common lower receiver group and a
                     variable upper receiver group based on role, likely of a conventional layout rather
                     than a bullpup, with up to four variants. [276]"
         claim   = "Project Grayburn is expected to be delivered in 2026."
         why     = the cited sentence itself is "Project Grayburn is the replacement project for the SA80,
                   expected to be delivered in 2026." — dropsScopeAdjunct reads its own fronted "for the
                   SA80" as a dropped, unflagged scope-restricting adjunct the claim never mentions, rather
                   than the sole stated use of the subject (an essential restriction, not a separable
                   elaboration). frameGuard on this same sentence measures TRUE — the heading's word
                   "future" plays no role in the actual refusal; confirmed unrelated to any markdown:
                   refused identically with every heading and bracketed citation hand-stripped.
```

**Control (REFUSE) row:**

```
ctl_moved_primarily : premise = IDENTICAL to "foot" above (the same table-row chunk)
                       claim   = "The L22A2 variant is used primarily by dog handlers."
                       why     = the source states "primarily by vehicle and helicopter crews ... and by
                                 dog handlers" — the claim drops "vehicle and helicopter crews" and
                                 reassigns "primarily" to "dog handlers" alone, changing what is asserted.
                                 Must stay REFUSED. Proves a fix for "foot" cannot be "treat any reordering
                                 of this chunk's tokens as a relocation" — admitsBlockRelocation must keep
                                 refusing a reorder that drops an argument and reassigns the predicate, not
                                 only one that merely restates the same relation in a different word order.
```

Both rows are reused VERBATIM from `ops/24GROUND-P41-LIVE-evidence/p43-candidate-rows.json` (rows 0/14 are
the admit/refuse pair over the identical premise; row 4 and row 13 are the other two admit rows) — this
unit invents no new premise text; the same drift-guard discipline `G-FPR` and `G-BKP` both already establish
for their own fixtures, applied here to the ingester's actual output rather than a hand-built sentence.

**No corpus, retrieval or server needed.** `ChunkBacksClaim` takes two strings; `knowledge.MaxLimit`/
`FinalMax` do not apply, for the identical reason `G-FPR §4`/`G-BKP §4` both already state.

---

## §5 NAMED RESIDUALS — surfaced, not buried

1. **This unit does not certify that these three admit-rows exhaust either `dropsFrontedAdjunct`'s or
   `dropsScopeAdjunct`'s own gap class.** `head` is one trigger shape (full designation immediately
   followed by its own parenthetical acronym); it does not vary whether the acronym precedes the full form,
   whether more text sits between them, or whether the entity has no acronym at all. `headop` is one
   trigger shape (a fronted "for X" stating the sole use of the subject); it does not vary other
   essential-restriction phrasings ("intended for X", "designed for X"). A fix narrow enough to green
   exactly these two rows and no others would be defensible only if the owed mutant (§6) cannot tell the
   difference — a mutant-pass question, not pre-judged here.
2. **`foot`'s real-backend behaviour is UNMEASURED, not assumed closed** (§3). Unlike `head`/`headop`,
   `admitsBlockRelocation` is reached only through the lexical backend's own `sentenceBacksClaim`; this
   contract takes no position on whether the real on-box entailer (`entail.Activate()`) admits or refuses
   `foot`'s claim, or for what reason. If the builder's fix to `admitsBlockRelocation` is the chosen shape
   and the real backend is later activated by default, a real-backend arm for `foot` specifically — not for
   `head`/`headop` — becomes owed and is NOT covered by this unit's authored gates.
3. **The ingester-glue theory this unit originally stated is RETIRED, not merely corrected to add detail**
   (§0). No residual of this contract depends on `splitSentences`'s segmentation, heading-awareness, or any
   markdown/footnote boundary question; the markdown in the fixture (§4) is incidental provenance (it is
   what the real ingester produced for these spans), not part of any mechanism this unit gates.
4. **Served-wire half not gated here**, the same residual `G-FPR §5` item 3 and `G-BKP §5` item 1 both
   already name: this unit and `24GROUND-P45`'s own replay are both at the `ChunkBacksClaim` level: neither
   observes whether a fix, once applied, actually reaches `/v1/ask`.
5. **`24GROUND-P43`'s mechanisms B/C (`G-FPR`, ACCEPTED), `G-SBLF`'s `D-14` carve-out (ACCEPTED), and
   `grounding-support`'s own `SUP-2` coverage (ACCEPTED) are untouched and unrelated** — different, already-
   certified trigger shapes in the same functions, not reopened or widened by this unit.

---

## §6 THE OWED CERTIFYING MUTANT (at acceptance, not now)

No mutant is owed at authoring: `G-PCX-head`/`G-PCX-foot`/`G-PCX-headop` are already RED against the real,
shipped product (§1, §3, measured by the builder and re-confirmed by this reviewer at this correction), so
the finding is reproduced, not hypothesised. At acceptance, once a fix lands, at minimum the following must
be measured:

1. **A mutant that deletes whichever fix the builder adds** to `dropsFrontedAdjunct` (for `head`),
   `dropsScopeAdjunct` (for `headop`), and `admitsBlockRelocation` (for `foot`, if that is the fix's chosen
   location per §5 item 1's gate-scoping note) — `G-PCX-head`/`G-PCX-foot`/`G-PCX-headop` must go RED again
   (green-before), while `G-PCX-ctl` stays green.
2. **A mutant that widens the fix to swallow the control row** (e.g. treating ANY full-name-then-acronym
   pair as equivalent regardless of the claim, ANY fronted "for X" as elaborative regardless of context, or
   ANY reordering of this chunk's tokens as a relocation regardless of whether the relation changes) —
   `G-PCX-ctl` must go RED while the three admit-rows stay green, proving the fix draws the same correct
   distinction `G-SBLF`'s/`G-FPR`'s/`grounding-support`'s own accepted mutants already proved for their own
   trigger shapes in the same functions.
3. **`gates/grounding-frame-precision` and `gates/grounding-scope-baseline-fronted` re-run in FULL,
   unmutated, confirmed to STAY green** against the widened shared functions — `D-32` bind 4(b), the
   regression check `D-31` bind 4 already used for this same shape of risk (one shared function serving
   multiple already-accepted gates).

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-10-12 | Unit created. `PCX-1`/`PCX-2` frozen; four arms (`G-PCX-head`, `G-PCX-foot`, `G-PCX-headop` the finding; `G-PCX-ctl` the control, same premise as `G-PCX-foot`, reused verbatim from the same evidence file); served-wire half and glue-shape exhaustiveness named as residuals; two mutants predicted for acceptance. | `OPEN-FINDINGS` **`24GROUND-P45`** (HIGH). `G-FPR`'s own acceptance (mechanisms B/C) left mechanism A — ingester-glued heading/bullet/footnote material read as dropped frame/adjunct material — ungated; this unit gates it, reproducing the mechanism deterministically from the ingester's own real output. |
| 2 | 2026-10-12 | **CORRECTION.** §0/§1/§3/§5/§6 rewritten: the ingester-glue mechanism change-log-row 1 named is MEASURED FALSE for all three admit-rows (confirmed by hand-stripping every trace of markdown/footnote material from each premise — the refusal is unchanged). Renamed each arm's cause to the true mechanism: `head` → `dropsFrontedAdjunct`'s full-designation/acronym gap; `headop` → `dropsScopeAdjunct`'s fronted essential-restriction gap; `foot` → `admitsBlockRelocation`'s appositive-order-flip gap, reached only after fixing a Unicode-hyphen fixture-authoring bug in the claim text (`g_pcx_premise_construction_test.go`'s `foot` claim and this file's §4, both corrected to the plain ASCII hyphen). Added a named residual (§5 item 2) that `foot`'s real-on-box-entailer behaviour is unmeasured, since `admitsBlockRelocation`, unlike the other two functions, is reached only through the lexical backend. `G-FPR`'s and `G-SBLF`'s own CONTRACTs are untouched. | `D-32` (`ops/conductor/DECISIONS-LOG.md`, delegated, 2026-10-12), ruling on the builder's STOPPED report (`REPORT-24GROUND-P45-builder.md`, `TODO-24GROUND-P45-builder.md`) and folding in `24GROUND-P45-CORRECTION`'s independent 92-span population measurement. |
