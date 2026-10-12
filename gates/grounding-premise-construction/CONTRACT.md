# CONTRACT — `gates/grounding-premise-construction` (`G-PCX`) — TWO NAMED GAPS MEASURED ON THE INGESTER'S OWN OUTPUT, NONE OF THEM THE GLUE (`head` WITHDRAWN under `D-34`)

**CORRECTED AGAIN 2026-10-12 under `D-34` (delegated, `ops/conductor/DECISIONS-LOG.md`) — `head` is
WITHDRAWN from this unit's admit-set; see the change log at the foot of this file.** After the `D-32`
correction immediately below fixed `dropsFrontedAdjunct`'s acronym gap and `dropsScopeAdjunct`'s
essential-restriction gap, the builder measured (`REPORT-24GROUND-P45-builder-post-r262.md`) that `head`
still refuses, for a FOURTH reason outside either named mechanism: `sentenceBacksClaim`'s condition (1),
exact-token content coverage (the claim's verb `"used"` against the premise's noun `"use"`). Condition (1)
is reached only through `lexicalEntailer.Entails` — `support.go`'s own text states *"the real specialist
backend never calls sentenceBacksClaim at all"* — the SAME lexical-granularity axis `docs/00-PRODUCT.md`
§6 (2026-08-13) already redirected away from, and `OPEN-FINDINGS.md`'s `24GROUND-P25`/`P26`/`P27` already
got "do NOT route" for. `D-34` ruled: no closed noun/verb pair list patched into condition (1), inside this
unit or any other, on the strength of this finding alone; `head` is WITHDRAWN, named and red, not silently
dropped, folded into `24GROUND-P27` as confirming evidence of the standing axis rather than a fifth
free-standing sibling. **`PCX-1`'s admit-set is now `foot` and `headop` only.** `head`'s fixture and its
still-refused measurement stay documented below (§4) for the record; neither this unit's gate nor its owed
mutant pass (§6) asserts anything about `head` going green — that is `24GROUND-P27`'s open question, not
this unit's.

**CORRECTED 2026-10-12 under `D-32` (delegated, `ops/conductor/DECISIONS-LOG.md`).** This unit's §0/§1/§3/§5
originally named ONE mechanism for all three admit-rows below — `splitSentences` gluing a markdown heading,
bullet marker, or footnote marker onto a sentence with no boundary between them, misread by
`frameGuard`/`adjunctGuard`. The builder measured that premise FALSE for every row
(`REPORT-24GROUND-P45-builder.md`, `TODO-24GROUND-P45-builder.md`): `splitLines` already isolates the glued
material onto its own `chunkFact`, before `frameGuard`/`adjunctGuard` ever run, and hand-stripping every
trace of the markdown from each premise leaves the refusal unchanged, byte-identical. `D-32` directed this
correction rather than a reopening of any ACCEPTED unit; the true mechanisms, named below, are each a
distinct, pre-existing gap in a function `G-FPR`, `G-SBLF`, or `grounding-support` already own part of,
encountered on premise text shaped the way the real ingester actually produces it.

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
`24GROUND-P45`'s property, as corrected, is a fact about SPECIFIC, PRE-EXISTING gaps, not about
`splitSentences`'s segmentation at all — the segmentation theory this §0 originally stated is MEASURED
FALSE (`D-32`) and is not restated here as fact.

**The two mechanisms this unit's admit-set now rests on, each confirmed by isolating the row with every
trace of markdown/footnote material hand-stripped — the refusal is unchanged, byte-identical, so the glue
plays no role in either of them:**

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

**`head` — WITHDRAWN under `D-34`, named here for the record, not an admit-row of this unit.**
`dropsFrontedAdjunct`'s full-designation/acronym gap (the `D-32` correction's own fix for it, landed and
verified: see `REPORT-24GROUND-P45-builder-post-r262.md`) is NOT what keeps `head` refused once that fix is
in place — it is `sentenceBacksClaim`'s own condition (1), a foundational, shared check this unit does not
own and `D-34` forbids patching on this finding's strength alone. See the title-block note above and §4/§5/
§6 for where `head` is still documented and where it is not.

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
> Corrected under `D-32`, then rescoped under `D-34`: this is no longer one property about ingester glue —
> it is two named gaps, each in a function a sibling unit already owns part of, each measured to persist
> with every trace of markdown hand-stripped from the premise: `dropsScopeAdjunct`'s gap on a fronted
> `"for X"` essential-restriction reading (`headop`); and `admitsBlockRelocation`'s gap on an appositive
> clause-order flip, once the fixture's own hyphen-encoding bug is corrected (`foot`). `PCX-1` requires each
> guard to tell its OWN already-drawn distinction correctly on these shapes; it does not require, and this
> contract does not claim, that either shares a root cause with the other. **`head` (`dropsFrontedAdjunct`'s
> full-designation/acronym gap) is WITHDRAWN from `PCX-1` under `D-34`** — its own named mechanism is fixed,
> but a FOURTH, foundational blocker (`sentenceBacksClaim` condition (1)) stays refused and is out of this
> unit's scope; see the title-block note and §4/§5/§6.
>
> **Corollary, `PCX-2` — EACH GUARD MUST KEEP REFUSING A CLAIM THAT ACTUALLY CHANGES WHAT IS ASSERTED, EVEN
> WHEN IT ARRIVES THROUGH THE SAME SURFACE SHAPE.** A fix that satisfies the admit-rows below by widening a
> guard's discriminator unconditionally — e.g. treating every fronted `"for X"` as elaborative regardless of
> context, or every reordered appositive pair as a relocation regardless of whether the reorder changes the
> relation — fails here. `docs/03-METHOD.md`'s "both halves" discipline, read for this axis: the control row
> (§4) is what a fix of that unconditional shape would wrongly admit.

**MEASURED BY THE BUILDER (`REPORT-24GROUND-P45-builder.md`, `REPORT-24GROUND-P45-builder-post-r262.md`),
CONFIRMED BY THIS REVIEWER AT THIS CORRECTION**, via `grounding.ChunkBacksClaim`, default lexical backend:
`foot`/`headop` (§4) now ADMITTED, each for the mechanism named above; `head` (§4) stays wrongly REFUSED,
for the fourth, out-of-scope mechanism `D-34` withdraws it over; the one on-point control row (§4, same
premise as the `foot` admit row, a claim that genuinely moves what is asserted) correctly stays REFUSED.
This reproduces, deterministically, the same overall refusal rate `24GROUND-P45`'s own live replay measured
at 9/92 on real corpus text, and the per-mechanism split (`eight of nine` to `dropsScopeAdjunct`, one to
`dropsFrontedAdjunct`) matches `24GROUND-P45-CORRECTION`'s independent 92-span population measurement —
this unit's fixture is the ingester's own real output for three minimal cases, not a re-derivation of the
live percentage, and does not claim to reproduce that rate.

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
| `G-PCX-foot` | **`admitsBlockRelocation` gap: appositive clause-order flip.** A claim restating a table-row sentence, with its subject's apposition reordered (`"the L22A2 variant"` for the premise's `"...variant, the L22A2,"`), is refused because the order/relation check's fallback does not recognise this reorder as a relocation of the chunk's own material — a further gap in `grounding-support`'s own `SUP-2` discriminator, distinct from the ceiling already on record for it. | **GREEN** — admitted |
| `G-PCX-headop` | **`dropsScopeAdjunct` gap: fronted "for X" essential restriction.** A claim is refused because a fronted `"for the SA80"` phrase is read as a dropped, unflagged scope-restricting adjunct, when it in fact states the sole stated use of the subject (an essential restriction the claim does not need to repeat) rather than a separable elaboration — a reading `24GROUND-P43` mechanism C's discriminator does not yet cover. | **GREEN** — admitted |
| `G-PCX-ctl` | **The control.** The SAME premise as `G-PCX-foot`, but the claim drops "for self-defence" and moves "primarily" to the wrong group — must stay REFUSED. **MEASURED, this correction: this row does NOT isolate `admitsBlockRelocation` — it is refused by `adjunctGuard`'s own `dropsScopeAdjunct` call, UPSTREAM, over the dropped "for self-defence" phrase, regardless of `admitsBlockRelocation`'s own behaviour** (see the note below the table). Kept for the record; `G-PCX-ctl-isolated` below is what actually stands in for PCX-2 against this mechanism. | green (refused, correctly, today — for a different reason than named) |
| `G-PCX-ctl-isolated` | **The isolating control, added this correction.** Same chunk, but the claim keeps EVERY content token the chunk sentence asserts (including "self-defence") and only relocates "primarily" from the vehicle/helicopter clause to the dog-handlers clause — nothing dropped, so `frameGuard`/`adjunctGuard` both pass it through and `admitsBlockRelocation`'s own fallback is what refuses it. MEASURED directly: forcing `admitsBlockRelocation` to unconditionally return `true` flips ONLY this row to ADMITTED, leaving `G-PCX-foot`/`G-PCX-headop`/`G-PCX-ctl` unaffected — confirming it is sensitive to exactly the mechanism `PCX-2` names. | green (refused, correctly, today) |

**`G-PCX-head` is WITHDRAWN under `D-34`, kept in the fixture (§4) for the record, NOT asserted by this
unit's test as a pass/fail arm.** `dropsFrontedAdjunct`'s own named gap (full designation + own
parenthetical acronym) is fixed; `head` still refuses on `sentenceBacksClaim` condition (1), a foundational
check out of this unit's scope — see the title-block note, §1, and §5/§6. The current test file documents
`head`'s measurement in a comment rather than in the asserted row set, so the test cannot silently regress
to requiring it.

**`G-PCX-ctl` IS NOT A CLEAN CONTROL FOR `admitsBlockRelocation`, FOUND AT THIS CORRECTION'S OWN MUTANT
PASS, NOT PRE-JUDGED AT AUTHORING.** `docs/03-METHOD.md`'s own question — "ask of every gate: what would a
defect look like that this cannot see?" — applies to a reviewer's own prior work exactly as it does to
anyone else's. `admitsBlockRelocation` forced to unconditionally `return true` (MEASURED, isolating the
mutation, reverted after) does NOT flip `G-PCX-ctl` to admitted: the claim drops the chunk's own "for
self-defence" phrase entirely, so `adjunctGuard`'s `dropsScopeAdjunct` call refuses it BEFORE
`sentenceBacksClaim`/`admitsBlockRelocation` is ever reached — confirmed further by disabling that upstream
call too, at which point (and only at which point, combined with the `admitsBlockRelocation` widening)
`G-PCX-ctl` DOES flip. So a mutant that widens `admitsBlockRelocation` to swallow ANY reorder would leave
`G-PCX-ctl` green regardless — the control's own green state is over-determined by an unrelated mechanism,
not evidence that `admitsBlockRelocation` draws the right line. `G-PCX-ctl-isolated` (added this correction,
same premise, a claim that drops nothing and only relocates "primarily") is what the owed mutant (§6 item
2) actually keys on. `G-PCX-ctl` is kept, not deleted, because it IS a correct refusal and losing it loses
evidence; it is relabelled here rather than silently left to look like the isolating control it was
originally written to be.

**BOTH HALVES**: `G-PCX-foot`/`G-PCX-headop` are where `24GROUND-P45` is live; `G-PCX-ctl-isolated` is what
stops a relocation-check widening from admitting anything reordered out of the `foot`-shaped chunk, the way
it would admit nothing else; `G-PCX-ctl` stays as an (over-determined, but still correct) second refusal.

**MEASURED AT THIS CORRECTION** (`CGO_ENABLED=1 go test -tags gate -run TestGroundingPremiseConstruction -v
./gates/grounding-premise-construction/`, this box, default lexical backend): `G-PCX-foot`, `G-PCX-headop`,
`G-PCX-ctl`, `G-PCX-ctl-isolated` **ALL PASS** — the unit's own two admit-rows are admitted and both control
rows stay refused. (`head`, withdrawn, is independently re-confirmed still refused — see §4 — but is not
part of this assertion.)

**Why no real-on-box-entailer arm is owed for `headop`, unlike `G-FPR`/`G-BKP` — but `foot` is different,
and this contract does NOT claim the same for it.** `frameGuard`/`adjunctGuard` (which call
`dropsFrontedAdjunct`/`dropsScopeAdjunct`) are backend-independent preconditions checked before either
Entailer is ever consulted (`24GROUND-P41`'s own hoist structure, the same fact `G-FPR/CONTRACT.md` §0
measured for mechanisms B/C and this reviewer re-confirms here by reading the same call path:
`sentenceBacks`/`sentenceScore` call `frameGuard`/`adjunctGuard` and return early on a drop, before
`v.backend.Entails` is ever invoked) — so `headop` cannot vary by backend; a mutant that proved otherwise
would be the finding, not a gap in this unit's coverage. **`foot`'s mechanism is NOT that function.**
`admitsBlockRelocation` is reached only from `sentenceBacksClaim`'s own condition (3), and
`sentenceBacksClaim` is the LEXICAL backend's own definition (`lexicalEntailer.Entails` is its only caller
per `support.go`'s own comment at the real-specialist boundary) — the real entailer backend never calls it
at all. Whether the real backend admits `foot`'s claim for an entirely different reason, or refuses it for
one, is UNMEASURED by this contract and is NOT assumed either way — named as a residual (§5) rather than
claimed closed.

---

## §4 FIXTURE

**Admit rows — `foot` and `headop` only (`head` WITHDRAWN under `D-34`, documented separately below) — the
ingester's own real output, verbatim from `ops/24GROUND-P41-LIVE-evidence/p43-candidate-rows.json` (rows 0,
13 of that file), each chosen so the claim asserts a STRICT SUBSET of what the cited sentence asserts.
Premise text is unedited ingester output, including the markdown/footnote material that turned out NOT to
be the cause (§0); the `foot` claim's hyphen encoding is corrected below, the one fixture-authoring fix this
correction makes:**

```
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

**WITHDRAWN row (`head`, `D-34`) — kept for the record, NOT part of this unit's admit-set and NOT asserted
by the test file (`ops/24GROUND-P41-LIVE-evidence/p43-candidate-rows.json` row 4):**

```
head   : premise = "## Vision systems\n\n- Sight Unit Small Arms, Trilux (SUSAT) or SpecterOS Lightweight
                     Day Sights (LDS) - for use with the SA80. [5]\n- Advanced Combat Optical Gunsight
                     (ACOG) - to be used with the L129A1 Sharpshooter. [6]\n- ... [the full list, verbatim,
                     14 bulleted lines]"
         claim   = "SUSAT is used with SA80."
         why     = dropsFrontedAdjunct's own full-designation/acronym gap is FIXED (D-32; verified by this
                   reviewer: in isolation, dropsFrontedAdjunct no longer reads this premise as a dropped
                   fronted adjunct for this claim). The row still refuses, by a FOURTH, different mechanism:
                   sentenceBacksClaim condition (1), exact-token content coverage — the claim's verb "used"
                   is a different literal token from the premise's noun "use", and condition (1) has no
                   stemming. Reached only via lexicalEntailer/defaultVeto (CONTRACT §3's own "no
                   real-backend arm... backend-independent preconditions" wording for the OTHER two
                   mechanisms does not extend to this one). D-34: WITHDRAWN rather than patched with a
                   closed noun/verb pair list — the same lexical-granularity axis docs/00-PRODUCT.md §6
                   (2026-08-13) already redirected away from. Folded into 24GROUND-P27 as confirming
                   evidence, OPEN-FINDINGS.md:243.
```

**Control (REFUSE) rows:**

```
ctl_moved_primarily : premise = IDENTICAL to "foot" above (the same table-row chunk)
                       claim   = "The L22A2 variant is used primarily by dog handlers."
                       why     = the source states "primarily by vehicle and helicopter crews ... and by
                                 dog handlers" — the claim drops "vehicle and helicopter crews" AND "for
                                 self-defence" and reassigns "primarily" to "dog handlers" alone, changing
                                 what is asserted. Must stay REFUSED — and does, but NOT via
                                 admitsBlockRelocation: MEASURED at this correction, this row drops "for
                                 self-defence" entirely, so adjunctGuard's own dropsScopeAdjunct call
                                 refuses it UPSTREAM, before sentenceBacksClaim/admitsBlockRelocation is
                                 ever reached. It does not isolate the mechanism it was written to guard;
                                 see ctl_relocated_primarily below for the row that does, and CONTRACT §3's
                                 note for the full measurement.

ctl_relocated_primarily : premise = IDENTICAL to "foot" above (the same table-row chunk)
                       claim   = "The L22A2 variant is used by vehicle and helicopter crews for
                                 self-defence and primarily by dog handlers."
                       why     = keeps EVERY content token the chunk sentence asserts (including
                                 "self-defence") and only relocates "primarily" from the vehicle/helicopter
                                 clause to the dog-handlers clause — nothing dropped, so frameGuard/
                                 adjunctGuard both pass it through and admitsBlockRelocation's own fallback
                                 is what refuses it. Must stay REFUSED. MEASURED: forcing
                                 admitsBlockRelocation to unconditionally return true flips ONLY this row
                                 to ADMITTED (foot/headop/ctl_moved_primarily unaffected) — proving it is
                                 sensitive to exactly the mechanism PCX-2 names. This is the row the owed
                                 mutant (§6 item 2) keys on.
```

All rows (including the withdrawn `head`) are reused VERBATIM from `ops/24GROUND-P41-LIVE-evidence/
p43-candidate-rows.json` (rows 0/14 are the admit/refuse pair over the identical premise; row 13 is the
other admit row; row 4 is the withdrawn row) — this unit invents no new premise text; the same drift-guard
discipline `G-FPR` and `G-BKP` both already establish for their own fixtures, applied here to the
ingester's actual output rather than a hand-built sentence.

**No corpus, retrieval or server needed.** `ChunkBacksClaim` takes two strings; `knowledge.MaxLimit`/
`FinalMax` do not apply, for the identical reason `G-FPR §4`/`G-BKP §4` both already state.

---

## §5 NAMED RESIDUALS — surfaced, not buried

1. **This unit does not certify that `foot`/`headop` exhaust `admitsBlockRelocation`'s or
   `dropsScopeAdjunct`'s own gap class.** `headop` is one trigger shape (a fronted "for X" stating the sole
   use of the subject); it does not vary other essential-restriction phrasings ("intended for X", "designed
   for X"). A fix narrow enough to green exactly these two rows and no other would be defensible only if the
   owed mutant (§6) cannot tell the difference — a mutant-pass question, not pre-judged here.
2. **`foot`'s real-backend behaviour is UNMEASURED, not assumed closed** (§3). Unlike `headop`,
   `admitsBlockRelocation` is reached only through the lexical backend's own `sentenceBacksClaim`; this
   contract takes no position on whether the real on-box entailer (`entail.Activate()`) admits or refuses
   `foot`'s claim, or for what reason. If the builder's fix to `admitsBlockRelocation` is the chosen shape
   and the real backend is later activated by default, a real-backend arm for `foot` specifically — not for
   `headop` — becomes owed and is NOT covered by this unit's authored gates.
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
6. **`head` is WITHDRAWN (`D-34`), not resolved.** `dropsFrontedAdjunct`'s own full-designation/acronym gap
   is fixed and verified, but the row stays refused on `sentenceBacksClaim` condition (1) — a foundational,
   shared, lexical-backend-only check this unit does not own and `D-34` forbids patching on the strength of
   this finding alone. This is now tracked as confirming evidence under `OPEN-FINDINGS.md`'s `24GROUND-P27`
   (the standing lexical-granularity axis `docs/00-PRODUCT.md` §6 already redirected away from), not as a
   residual of this unit. Reopening `head` here on any theory requires a fresh ruling, not a builder retry.
7. **`G-PCX-ctl` does not isolate `admitsBlockRelocation`, found at this correction's own mutant-pass
   calibration (§3).** It is refused by `adjunctGuard`'s `dropsScopeAdjunct` call over the dropped "for
   self-defence" phrase, a mechanism unrelated to the appositive-order-flip gap this unit gates. It is kept
   (a correct refusal, evidence not to be discarded) but the owed widening mutant (§6 item 2) is keyed on
   the added `G-PCX-ctl-isolated` row instead. Nothing else in this unit's history is known to share this
   shape, but it was not checked beyond this one row.

---

## §6 THE OWED CERTIFYING MUTANT (at acceptance, not now)

`G-PCX-foot`/`G-PCX-headop` are now GREEN against the real, shipped product (§1, §3, measured by the
builder and re-confirmed by this reviewer at this correction); `head` is WITHDRAWN (`D-34`) and owes no
mutant — there is nothing in this unit's own scope for a mutant to delete. At acceptance, at minimum the
following must be measured:

1. **A mutant that deletes the builder's fix** to `dropsScopeAdjunct` (for `headop`) and, independently, to
   `admitsBlockRelocation` (for `foot`) — `G-PCX-headop`/`G-PCX-foot` must each go RED again (green-before),
   while `G-PCX-ctl`/`G-PCX-ctl-isolated` stay green.
2. **A mutant that widens the fix to swallow the control** (e.g. treating ANY fronted "for X" as elaborative
   regardless of context, or ANY reordering of this chunk's tokens as a relocation regardless of whether
   the relation changes) — `G-PCX-ctl-isolated` must go RED while `G-PCX-foot`/`G-PCX-headop` stay green,
   proving the fix draws the same correct distinction `G-SBLF`'s/`G-FPR`'s/`grounding-support`'s own
   accepted mutants already proved for their own trigger shapes in the same functions. `G-PCX-ctl` is NOT a
   valid signal for this mutant (§3/§5 item 7: it is refused by an unrelated upstream guard regardless of
   `admitsBlockRelocation`'s own state) and must not be treated as one.
3. **`gates/grounding-frame-precision` and `gates/grounding-scope-baseline-fronted` re-run in FULL,
   unmutated, confirmed to STAY green** against the widened shared functions — `D-32` bind 4(b), the
   regression check `D-31` bind 4 already used for this same shape of risk (one shared function serving
   multiple already-accepted gates).

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-10-12 | Unit created. `PCX-1`/`PCX-2` frozen; four arms (`G-PCX-head`, `G-PCX-foot`, `G-PCX-headop` the finding; `G-PCX-ctl` the control, same premise as `G-PCX-foot`, reused verbatim from the same evidence file); served-wire half and glue-shape exhaustiveness named as residuals; two mutants predicted for acceptance. | `OPEN-FINDINGS` **`24GROUND-P45`** (HIGH). `G-FPR`'s own acceptance (mechanisms B/C) left mechanism A — ingester-glued heading/bullet/footnote material read as dropped frame/adjunct material — ungated; this unit gates it, reproducing the mechanism deterministically from the ingester's own real output. |
| 2 | 2026-10-12 | **CORRECTION.** §0/§1/§3/§5/§6 rewritten: the ingester-glue mechanism change-log-row 1 named is MEASURED FALSE for all three admit-rows (confirmed by hand-stripping every trace of markdown/footnote material from each premise — the refusal is unchanged). Renamed each arm's cause to the true mechanism: `head` → `dropsFrontedAdjunct`'s full-designation/acronym gap; `headop` → `dropsScopeAdjunct`'s fronted essential-restriction gap; `foot` → `admitsBlockRelocation`'s appositive-order-flip gap, reached only after fixing a Unicode-hyphen fixture-authoring bug in the claim text (`g_pcx_premise_construction_test.go`'s `foot` claim and this file's §4, both corrected to the plain ASCII hyphen). Added a named residual (§5 item 2) that `foot`'s real-on-box-entailer behaviour is unmeasured, since `admitsBlockRelocation`, unlike the other two functions, is reached only through the lexical backend. `G-FPR`'s and `G-SBLF`'s own CONTRACTs are untouched. | `D-32` (`ops/conductor/DECISIONS-LOG.md`, delegated, 2026-10-12), ruling on the builder's STOPPED report (`REPORT-24GROUND-P45-builder.md`, `TODO-24GROUND-P45-builder.md`) and folding in `24GROUND-P45-CORRECTION`'s independent 92-span population measurement. |
| 3 | 2026-10-12 | **CORRECTION.** Title/§0/§1/§3/§4/§5/§6 rewritten again: `head` is WITHDRAWN from `PCX-1`'s admit-set. The builder landed and verified `dropsFrontedAdjunct`'s fix for `head`'s own named mechanism, but the row stays refused on a FOURTH, foundational blocker — `sentenceBacksClaim` condition (1), exact-token content coverage, reached only via the lexical fallback. `D-34` forbids a closed noun/verb pair list patch on this finding's strength alone (the same lexical-granularity axis `docs/00-PRODUCT.md` §6 already redirected away from). `head`'s fixture and measurement stay documented (§4, moved out of the asserted admit-rows) for the record; the unit's own admit-set, gate table, residuals and owed mutant are all narrowed to `foot`/`headop` (plus the `ctl` control). `g_pcx_premise_construction_test.go`'s `admitRows` narrowed to match — `head` moved to a comment-only, non-asserted note. `G-FPR`'s and `G-SBLF`'s own CONTRACTs are untouched. | `D-34` (`ops/conductor/DECISIONS-LOG.md`, delegated, 2026-10-12), ruling on the builder's second STOPPED report (`REPORT-24GROUND-P45-builder-post-r262.md`). Bind 3's "if not" branch applied: `head`'s measurement folded into `OPEN-FINDINGS.md`'s `24GROUND-P27` row (confirming evidence, not a fifth free-standing finding) — `G-PCX`'s own test harness never calls `UseEntailer` with a real backend (verified: `g_pcx_premise_construction_test.go` contains no such call), so this is the "likely case" bind 3 names. |
| 4 | 2026-10-12 | **CALIBRATION, at this unit's own acceptance mutant pass.** `§3`/`§4`/`§5`/`§6` corrected: `G-PCX-ctl` does not isolate `admitsBlockRelocation` — MEASURED, forcing it to unconditionally `return true` does not flip `G-PCX-ctl`, because `adjunctGuard`'s `dropsScopeAdjunct` call refuses the row UPSTREAM over its dropped "for self-defence" phrase, independent of `admitsBlockRelocation`'s own state. Added `G-PCX-ctl-isolated` (same chunk, a claim that drops nothing and only relocates "primarily"), MEASURED sensitive to exactly that mechanism. `G-PCX-ctl` kept, relabelled rather than deleted — it is still a correct refusal. The owed widening mutant (§6 item 2) is re-keyed on `G-PCX-ctl-isolated`. | This reviewer's own acceptance-phase calibration (`docs/03-METHOD.md` §3's "ask of every gate: what would a defect look like that this cannot see?", applied to this unit's own prior-round control before authoring its mutants) — not a builder or adjudicator finding. |
