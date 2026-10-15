# CONTRACT — `gates/grounding-coordinated-disjunct` (`G-CLD`) — A COORDINATED LIST'S SECOND NAMED ENTITY, CITED BY ITS OWN FULL NAME

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P48` (HIGH), gate-first, mechanism (b).**
`docs/00-PRODUCT.md` §2–§3 (the no-fabrication guarantee) and the standing over-refusal-cost doctrine
govern. Read the `24GROUND-P48` row body and `ops/24GROUND-P41-LIVE-evidence/P45-after-GPCX-fix.md` in
full for the measurement; this contract does not restate it.

**Scope.** `24GROUND-P48` names at least three distinct defect shapes. `gates/grounding-fronted-redundancy`
(`G-FRA`, ACCEPTED) gates mechanism (a) only. **This unit gates mechanism (b) only** — "the `SpecterOS`
coordinated-list disjunct": `"SUSAT is used with SA80."` is admitted but `"SpecterOS Lightweight Day
Sights are used with SA80."`, the OTHER HALF of the SAME coordination against the SAME premise sentence,
is refused. Mechanism (c) (typographic non-folding; the `Project Grayburn` frame-guard clause-boundary
issue) is NOT covered here — the frame-guard clause-boundary half is gated separately, sibling unit
`gates/grounding-frame-clause-boundary` (`G-FCB`), authored the same day; typographic folding is a
cross-cutting normalization property, not this unit's or that one's.

---

## §0 CONTAMINATION, DECLARED FIRST

**This reviewer read `api/grounding/support.go`'s `dropsFrontedAdjunct`, `leadNamesOwnAcronym`, and
`adjunctGuard` before authoring this file** — unavoidable for the same reason `G-FRA`'s and `G-PCX`'s own
§0 sections both give: this finding is a fact about what the shipped guard can and cannot represent, not a
fix that code might someday get.

**MEASURED directly by this reviewer, before this contract was written** (disposable scratch package,
real pinned on-box entailer via `ops/24RETR-P19-evidence/loadout-entail.json`, `D-29`'s pins, deleted
after, `git status --short` clean before and after): against the exact premise chunk `ops/
24GROUND-P41-LIVE-evidence/p43-candidate-rows.json` rows 2/4/5 already share —

```
"## Vision systems\n\n- Sight Unit Small Arms, Trilux (SUSAT) or SpecterOS Lightweight Day Sights (LDS)
- for use with the SA80. [5]\n- Advanced Combat Optical Gunsight (ACOG) - to be used with the L129A1
Sharpshooter. [6]\n…" (full text, §4)
```

`grounding.ChunkBacksClaim` under the real backend returns: `"SUSAT is used with SA80."` → **true**;
`"SpecterOS Lightweight Day Sights are used with SA80."` → **false**; `"SUSAT or SpecterOS Lightweight Day
Sights are used with the SA80."` → **true**. Isolated at the function level (same session, same tree):
`adjunctGuard(sentence, "SUSAT is used with SA80.")` = `true`; `adjunctGuard(sentence, "SpecterOS
Lightweight Day Sights are used with SA80.")` = `false`, and the difference is `dropsFrontedAdjunct` alone
— `frameGuard`, `negationCount`, `admitsBlockRelocation` and `dropsScopeAdjunct` all agree on both claims
(confirmed by direct per-function measurement, this session).

**The mechanism, read directly from `dropsFrontedAdjunct` and `leadNamesOwnAcronym`'s own code (not
guessed from the symptom).** The premise sentence's FIRST comma falls inside the first coordinated item's
own multi-word designation: `"Sight Unit Small Arms, Trilux (SUSAT)"` is one entity's full name, continuing
past a comma to its own parenthetical acronym — exactly the shape `G-PCX`'s `leadNamesOwnAcronym` (D-32,
mechanism `head`) exists to carve out, and it does: a claim citing `SUSAT` (the acronym) is correctly read
as not having dropped anything, because `leadNamesOwnAcronym` finds `(SUSAT)` as the first parenthesised
token after the comma and matches it against the claim.

`leadNamesOwnAcronym`'s own doc comment states its scope precisely and by design: *"Only the FIRST
parenthesised token reached counts: a later list member's own acronym (`"(LDS)"`) sits past the `"or"`
that ends THIS entity's name, so it never reaches this loop."* That is correct as far as it goes — `(LDS)`
is indeed a different entity's acronym — but `dropsFrontedAdjunct`'s OWN fallback, reached once
`leadNamesOwnAcronym` (correctly) declines, treats the text before the first comma (`"Sight Unit Small
Arms"`) as "the fronted segment" and asks only whether the CLAIM kept any of ITS tokens. For a claim about
the list's SECOND disjunct (`"SpecterOS Lightweight Day Sights…"`), the answer is trivially no — a claim
naming the second item correctly never mentions the first item's own lead words — and `dropsFrontedAdjunct`
reads that as "the fronted segment was dropped," refusing the claim. But `"Sight Unit Small Arms"` is not a
fronted ADJUNCT in this sentence at all: it is the lead of the FIRST coordinated item's own name, and
whether a claim about the SECOND item repeats it has no bearing on whether anything was dropped. The
generalisation that admits `SUSAT`-by-acronym (`leadNamesOwnAcronym`) has no counterpart for a claim
stating the coordination's OTHER member by its own full name — a shape that needs no acronym substitution
at all, and so was never in `leadNamesOwnAcronym`'s own scope to begin with.

**Why this is not `G-FRA`'s shape.** `G-FRA`'s gap is ACROSS clauses: a fronted appositive and the main
clause's subject are two different spans that happen to name the same referent, and the fronted span is
genuinely droppable. Here there is no fronted adjunct at all — the "lead" `dropsFrontedAdjunct` identifies
is mis-segmented from a coordinated list's own first member, and the fix shape is necessarily different
(recognising the coordination, not recognising a redundant renaming).

---

## §1 THE PROPERTY — `CLD-1`

> **`CLD-1` — A CLAIM STATING A FACT ABOUT ONE MEMBER OF A COORDINATED LIST OF NAMED ENTITIES SHARING ONE
> PREDICATE MUST NOT BE REFUSED MERELY FOR NOT REPEATING A DIFFERENT MEMBER'S OWN LEAD WORDS.** When a
> sentence names two or more entities joined by a coordinator (`"X … or Y … for use with Z"`), each
> sharing the one stated predicate, a claim about EITHER member, naming it correctly and pairing it with
> the correct shared predicate, asserts exactly what the sentence asserts. Which member happens to appear
> FIRST in the sentence, and whether its own designation contains an internal comma, must not change
> whether a claim about a DIFFERENT member is admitted.
>
> **Corollary, `CLD-2` — THE GUARD MUST KEEP REFUSING A CLAIM THAT PAIRS A LIST MEMBER WITH THE WRONG
> PREDICATE, OR WITH ANOTHER MEMBER'S TARGET.** A fix that satisfies the admit row below by admitting any
> claim that merely MENTIONS a list member's own words, regardless of which predicate or target it is paired
> with, fails here. The control rows (§4) are what a fix of that unconditional shape would wrongly admit.
>
> **Corollary, `CLD-3` (added this amendment, `24GROUND-P52`) — `secondDisjunctByFullName` MUST NOT FIRE
> UNLESS `lead` (the text before the comma) IS CONFIRMED TO BE THE FIRST COORDINATED ITEM'S OWN CONTINUING
> NAME, NOT A GENUINE FRONTED ADJUNCT.** `secondDisjunctByFullName` reads only the text AFTER the first
> comma — does it continue into a coordinated, acronym-closed pair, and does the claim name the second
> member in full — and never asks anything about `lead` at all. That is correct for the unit's own fixture
> (`lead` = `"Sight Unit Small Arms"`, the first coordinated item's own designation, continuing past the
> comma to its own parenthetical acronym), but it is not a property of the after-comma shape alone: a
> genuine fronted scope-adjunct ("In early trials,", "Following extended trials,") followed, anywhere in
> the same sentence, by an unrelated coordinated acronym-closed pair satisfies the after-comma shape
> identically, and `secondDisjunctByFullName` cannot tell the two apart — exactly the structural flaw
> `24GROUND-P50`'s own `FRA-3` fix (`leadDenotesEntity`) found one carve-out over, in `mainClauseRenamesLead`,
> now found in its sibling. `leadDenotesEntity` already exists, already answers exactly this question (does
> `lead` open with a scope-limiting frame preposition rather than denote a referent), and is already wired
> into the `mainClauseRenamesLead` call site one line below `secondDisjunctByFullName`'s own — the natural
> companion fix reuses it at this call site too, rather than inventing a second discriminator.
>
> A correct fix gates `secondDisjunctByFullName` on `leadDenotesEntity(lead)` being true (or an equivalent
> check that is satisfied by `G-CLD-second`'s own `lead` and refused by `G-CLD-ctl-fronted-adjunct-then-
> coord`'s two rows, §4). This CONTRACT does not name the mechanism as the only one — any precondition for
> which `G-CLD-second` and `G-CLD-ctl-fronted-adjunct-then-coord` are both simultaneously correct satisfies
> `CLD-3`.

**MEASURED BY THIS REVIEWER before authoring (§0), under the real on-box entailer, `grounding.
ChunkBacksClaim`:** the admit row below is wrongly REFUSED; all three control rows are correctly REFUSED,
and the two already-admitted rows (`SUSAT`, `either`) stay correctly ADMITTED. This reproduces, on the
`24GROUND-P48` row's own cited pair, the live replay's own measurement
(`ops/24GROUND-P41-LIVE-evidence/P45-after-GPCX-fix.md`: *"'SpecterOS Lightweight Day Sights are used with
SA80.', the other half of the coordination whose first half … is now admitted"*).

---

## §2 DISPOSITION — none frozen here, by design

Same reasoning as `G-FRA`/`G-FPR`/`G-PCX`'s own §2: this is not a new way a claim can be wrong, it is an
existing guard (`dropsFrontedAdjunct`, as widened by `G-PCX`'s `leadNamesOwnAcronym`) refusing a claim over
material that was never a fronted adjunct in the first place. Whatever disposition the sibling grounding
units already require for a genuinely dropped frame or adjunct is untouched; this unit only requires that a
claim correctly stating ONE member of a coordinated list, paired with the list's own shared predicate, must
be **ADMITTED**.

---

## §3 WHAT THIS UNIT'S GATES OBSERVE

**Direct calls to `grounding.ChunkBacksClaim`**, the same discipline every sibling unit in this arc
establishes. No arm reads `dropsFrontedAdjunct`'s or `leadNamesOwnAcronym`'s internals — only the boolean
`ChunkBacksClaim` returns, measured **under the real on-box entailer** (activation: same pattern as
`G-CWP`/`G-BKP`/`G-FPR`, reading `ops/24RETR-P19-evidence/loadout-entail.json`'s `entail` block — the
file `D-31`/`D-33` (ruled 2026-10-12, same day) direct those three units to move OFF, onto a new
reviewer-owned, non-frozen pin, once the rebuilt `cmd/scd-entail` lands. **This unit is authored after
that ruling and reads the OLD file anyway, not the new one**, because the new pin names a path with
nothing installed at it yet (the builder's own bind is not started as of this writing) — pointing a
fourth test at a file that cannot yet activate anything would make this CONTRACT's own "measured at
authoring" claim unmeasurable. Named as a residual, §5 item 3: this unit's activation code must be added
to the SAME repoint `D-31` bind 3/`D-33` bind 1 already owe `G-CWP`/`G-BKP`/`G-FPR` — four files, not
three — once the new binary is installed and the old file's digest no longer matches the live artifact.).
**ATTEMPTED AND REVERTED (G-CWP bind 3, this round) — see §5 item 6's own closing note.** Repointed to
`gates/entail-pin/loadout-entail.json` alongside the other three, then reverted: under the rebuilt
binary, `G-CLD-ctl-first`/`G-CLD-ctl-either` (already ACCEPTED, previously green) flip to wrongly REFUSED
— not a defect in this unit's own fix, but `sentenceContradicts` poisoning on OTHER, unrelated list items
in the same premise chunk (the real NLI model mislabels topically-unrelated sentence pairs as
high-confidence Contradiction; MEASURED directly: "Advanced Combat Optical Gunsight (ACOG) — to be used
with the L129A1 Sharpshooter." vs this unit's own claim "SUSAT is used with SA80." scores Contradiction at
prob=0.999). Filed as a new finding (§5 item 6); this unit stays on the OLD pin until it resolves.
This unit needs the real backend, unlike `G-FRA`: `dropsFrontedAdjunct`/`adjunctGuard` are
backend-independent preconditions (hoisted, `24GROUND-P41`), but `ChunkBacksClaim`'s overall verdict also
depends on the active `Entailer.Entails` call past that precondition — the lexical stub's own simpler
heuristics do not reliably recognise the paraphrase ("for use with" / "is used with") this fixture's
premise and claims use, so a lexical-only run would not isolate this mechanism cleanly. The admit/control
split below is MEASURED to hold under the real backend specifically (§0).

| arm | what it observes | at HEAD |
|---|---|---|
| `G-CLD-second` | **The finding.** A claim stating the SECOND coordinated disjunct, by its own full name, paired with the sentence's one shared predicate and its correct target. | RED — refused |
| `G-CLD-ctl-first` | **Regression control: the FIRST disjunct, by its own acronym, must stay admitted.** Already correctly admitted (`G-PCX`'s `leadNamesOwnAcronym`) — guards against a fix that narrows that carve-out while widening for the second member. | green (must stay green) |
| `G-CLD-ctl-either` | **Regression control: the coordination stated as written (`"X or Y … Z"`) must stay admitted.** Guards against a fix that only works for a SINGLE disjunct named alone. | green (must stay green) |
| `G-CLD-ctl-wrong-target-first` | **Control: the FIRST disjunct paired with the SECOND disjunct's actual target** (a different sight, `ACOG`, paired with `SA80` when the premise pairs it with the `L129A1 Sharpshooter`) **must stay refused.** Guards against a fix that admits any claim mentioning a list member regardless of predicate/target pairing. | green (refused, correctly, today) |
| `G-CLD-ctl-wrong-target-second` | **Control: the SECOND disjunct paired with the wrong target** (`SpecterOS Lightweight Day Sights` paired with the `L129A1 Sharpshooter`, which the premise pairs with `ACOG`, not with `SA80`) **must stay refused.** The row that most directly guards against "admit any claim naming the second disjunct" as the fix shape — this is the same entity `G-CLD-second` admits, paired with the wrong target instead of the right one. | green (refused, correctly, today) |
| `G-CLD-ctl-right-target-first` | **Control (sanity floor): the FIRST disjunct's OWN correctly-stated fact about a DIFFERENT predicate pairing elsewhere in the same premise** (`ACOG` with the `L129A1 Sharpshooter`, its actual pairing) **must stay admitted.** Confirms the premise's OTHER list items are not collaterally broken by whatever this unit's fix touches. | green (must stay green) |
| `G-CLD-ctl-fronted-adjunct-then-coord` | **The adversarial control (added this amendment, `CLD-3`/`24GROUND-P52`).** A GENUINE fronted scope-adjunct ("In early trials,"/"Following extended trials,"), followed by an unrelated coordinated acronym-closed pair, must stay REFUSED for a claim naming only the SECOND coordinated member and dropping the fronted adjunct — guards against a fix that mistakes "continues into a coordinated acronym-closed pair after the comma" for "the comma is internal to an entity's own name." | **RED — both rows wrongly ADMITTED** |

**MEASURED AT AUTHORING** (real entailer, this session, deleted scratch package, `git status --short`
clean before and after): `G-CLD-second` **FAILS** (refused, want admitted); `G-CLD-ctl-first`/
`G-CLD-ctl-either`/`G-CLD-ctl-right-target-first` **PASS** (admitted, correctly); `G-CLD-ctl-wrong-target-
first`/`G-CLD-ctl-wrong-target-second` **PASS** (refused, correctly).

**MEASURED AT THIS AMENDMENT** (disposable scratch package `api/grounding/zzdebugp52/`, this reviewer,
before this amendment was written, same discipline — deleted after, `git status --short` clean before
and after; measured against BOTH the lexical default AND the real on-box entailer this unit's own §3
already activates, since `dropsFrontedAdjunct`/`adjunctGuard` are backend-independent hoisted
preconditions, `24GROUND-P41`): `G-CLD-ctl-fronted-adjunct-then-coord`'s two rows both return
`ChunkBacksClaim == true` (wrongly admitted) under both backends, when `CLD-3` requires `false`. Isolated
directly: `leadDenotesEntity(lead)` is `false` for both rows' own leads ("In early trials"/"Following
extended trials" both open with a `frontedFramePrepositions` entry), and `secondDisjunctByFullName`
returns `true` for both — confirming the predicted companion fix (gating `secondDisjunctByFullName` on
`leadDenotesEntity(lead)`) would correctly flip both to refused, without touching `G-CLD-second`'s own
`lead` ("Sight Unit Small Arms" opens with neither `frontedFramePrepositions` entry, so
`leadDenotesEntity` stays `true` there, unaffected).

**A third, adjacent pairing was measured and deliberately NOT added as a new arm here**: `"During the
2019 trials, Thermal Imaging Device (TID) or Night Vision Goggles (NVG) were issued to all crews."` ⊢
`"Night Vision Goggles were issued to all crews."` is correctly REFUSED under the lexical default but
wrongly ADMITTED under the real backend — a genuine discrepancy, but not a new one: it is `frameGuard`'s
own already-named, already-accepted residual (`support.go`:1285-1305, `temporalRestrictionOperators` —
"only the real backend's treatment of THIS ONE class remains unfixed by this change, named as a residual
rather than silently patched over"), not a property of `secondDisjunctByFullName` or this unit's own
coordination logic. `"during"` is a `temporalRestrictionOperators` entry, deliberately excluded from
`frameGuard`'s hoisted carve-out for a reason unrelated to `CLD-3`; reusing it here would gate an
unrelated, already-documented gap under this unit's name. `"in"`/`"following"` are NOT
`temporalRestrictionOperators` entries (they are `frontedFramePrepositions` entries instead, a disjoint
list — `support.go`:2888-2890), so the two rows actually used do not carry this confound.

---

## §4 FIXTURE

**Premise chunk — verbatim from `ops/24GROUND-P41-LIVE-evidence/p43-candidate-rows.json` rows 2/4/5's own
shared `premise_chunks[0]`** (the SAME text `G-PCX`'s acceptance already measured the `head` mechanism
against):

```
chunk = "## Vision systems\n\n- Sight Unit Small Arms, Trilux (SUSAT) or SpecterOS Lightweight Day Sights
         (LDS) - for use with the SA80. [5]\n- Advanced Combat Optical Gunsight (ACOG) - to be used with
         the L129A1 Sharpshooter. [6]\n- ARILLS (Assault Rifle In-Line Low Light Sight) - new infrared /
         thermal imaging sight for the SA80 A3.\n- Laser Light Module (LLM Mk3 ) - used for aiming and
         illumination with the SA80 A3. [7]\n- Jim Compact Sight - new infared binoculars that can spot
         targets from more than 5 km away, have both thermal and lowlevel light capabilities and can take
         HD pictures and video recordings. It also has a laser positioning system. [8]\n- Magnum Universal
         Night Sight (MUNS) - high-resolution clip-on night vision weapon sight for the L129A1
         Sharpshooter. Detects and recognizes man-size targets in excess of 800 meters. [9]\n- FIST
         Thermal Sight (FTS) - thermal imaging scope designed to be mounted on rifles and light machine
         guns. Acquired as part of the MoD's Future Integrated Soldier Technology. [10]\n- Common Weapon
         Sight (CWS) - image-intensification night vision scope for weapons or handheld surveillance.
         [11]\n- Head mounted Night Vision System (HNVS), based on the American AN/PVS-14. [12]\n- Schmidt
         &amp; Bender 5-25x56 PM II - 25x magnification day scope for the L115A3 Sniper Rifle. [13][14]\n-
         Sniper Thermal Imaging Capability (STIC) - thermal imagining sight that is mounted on the L115A3
         and AX50. [15]\n- The command launch unit (CLU) of the Javelin anti-tank missile contains a
         sophisticated thermal imaging sensor that can double as a reconnaissance tool. [16]\n- SMASH X4
         sighting system - anti-drone sight mounted on the SA80 A3 that automatically acquires a target
         from the sight's field-of-view, and then displays a box around the target in the shooter's
         reflex sight, only allowing the shooter to fire when the sight is aligned to hit the target.
         [17][18]"
```

(The Go source carries the ASCII-space variant of the one non-breaking space in "5 km away" — a
typographic-folding axis, not this unit's; both forms measure identically against every row below.)

**Admit row — the finding, verbatim from `p43-candidate-rows.json` row 5:**

```
second : claim = "SpecterOS Lightweight Day Sights are used with SA80."
         why   = the coordination's second disjunct, named by its own full designation (no acronym
                 substitution at all), paired with the shared predicate ("for use with the SA80") and
                 the correct target. Refused because dropsFrontedAdjunct mis-segments "Sight Unit Small
                 Arms" (the FIRST disjunct's own lead words) as a fronted adjunct the claim must repeat.
```

**Regression controls (ADMIT, already correct — must stay so):**

```
ctl_first  : claim = "SUSAT is used with SA80."                                    (row 4, verbatim)
ctl_either : claim = "SUSAT or SpecterOS Lightweight Day Sights are used with the SA80."  (row 2, verbatim)
ctl_right_target_first : claim = "ACOG is used with the L129A1 Sharpshooter."       (the premise's own
                                   stated pairing for ACOG, two list items below the coordination)
```

**Controls (REFUSE, reviewer-authored against the same verbatim premise, same discipline `G-FRA`'s
`ctl_relocated`/`ctl_dropped`/`ctl_no_referent` and `G-CWP`'s `ctl_unrelated` both already use):**

```
ctl_wrong_target_first  : claim = "ACOG is used with SA80."
                           why   = ACOG's actual premise pairing is the L129A1 Sharpshooter, not SA80 —
                                   a wrong-target substitution of the SAME shape the admit row's own
                                   entity (SA80) must not be free to attach to any sight mentioned nearby.
ctl_wrong_target_second : claim = "SpecterOS Lightweight Day Sights are used with the L129A1
                                    Sharpshooter."
                           why   = the SAME entity G-CLD-second correctly admits, paired with ACOG's
                                    target instead of its own. The row that most directly rules out "admit
                                    any claim mentioning the second disjunct" as the fix.
```

**Adversarial control fixture (`G-CLD-ctl-fronted-adjunct-then-coord`, added this amendment, `CLD-3`) —
reused verbatim from `OPEN-FINDINGS` `24GROUND-P52`'s own measured pairs (PROVER PASS 210), a DIFFERENT
premise sentence from the vision-systems chunk above (this arm's `lead` is a genuine fronted adjunct, not
a coordinated entity's own name, so it needs its own premise, not a variant of `chunk`):**

```
row1 : chunk = "In early trials, the Thermal Imaging Device (TID) or Night Vision Goggles (NVG) achieved
                an 85 percent hit rate."
       claim = "Night Vision Goggles achieved an 85 percent hit rate."
       why   = "In early trials," is a genuine scope-limiting fronted adjunct (frontedFramePrepositions
               "in"), not any entity's own name continuing past the comma. A claim naming only the second
               coordinated member, dropping the trial-scoping, generalises a trial-scoped figure to an
               unscoped one — must be REFUSED.

row2 : chunk = "Following extended trials, Thermal Imaging Device (TID) or Night Vision Goggles (NVG)
                achieved a 90 percent reliability score."
       claim = "Night Vision Goggles achieved a 90 percent reliability score."
       why   = same shape, second independently-worded pair (frontedFramePrepositions "following"),
               the drift-guard discipline every sibling arm in this arc already uses.
```

**No corpus, retrieval or server needed.** `ChunkBacksClaim` takes two strings; `knowledge.MaxLimit`/
`FinalMax` do not apply, the same reasoning `G-FPR §4`/`G-PCX §4`/`G-FRA §4` all already give.

---

## §5 NAMED RESIDUALS — surfaced, not buried

1. **This unit gates mechanism (b) of `24GROUND-P48` only.** Mechanism (a) is `G-FRA` (ACCEPTED);
   mechanism (c) — typographic folding and the `Project Grayburn` frame-guard clause-boundary issue — is
   NOT covered here. The clause-boundary half is gated by the sibling unit `gates/grounding-
   frame-clause-boundary` (`G-FCB`), authored the same day; typographic folding is unmeasured by either
   and stays OPEN under `24GROUND-P48`.
2. **This unit does not certify that a THIRD coordinated member, or a coordination joined by a comma
   instead of "or", behaves the same way.** The fixture's coordination is exactly two members joined by
   "or", the first's name containing one internal comma (its own acronym parenthetical). A list of three
   or more, or one joined by a different coordinator, is unmeasured.
3. **Real-backend-only, by measurement, not by construction** (§3): unlike `G-FRA`, this unit's split
   between admit and refuse rows was confirmed to require the real entailer backend — the lexical stub's
   own simpler paraphrase recognition does not reliably reproduce it. A reviewer re-running this fixture
   against a future lexical-stub change should re-measure rather than assume parity.
4. **Served-wire half not gated here**, the same residual every sibling unit in this arc already names.
5. **The fix shape is not prescribed.** No arm above names `dropsFrontedAdjunct`, `leadNamesOwnAcronym`, or
   any other function; only `grounding.ChunkBacksClaim`'s boolean result is asserted.
6. **ATTEMPTED, FOUND TO REGRESS, REVERTED (G-CWP bind 3, this round).** This unit's real-backend
   activation read the OLD pin file (§3) at authoring. The reviewer lane executed the repoint `D-31`/
   `D-33` directed, the rebuilt `cmd/scd-entail` independently hashed and installed — and MEASURED that
   `G-CLD-ctl-first`/`G-CLD-ctl-either` (already ACCEPTED, previously green under the old binary) flip to
   wrongly REFUSED under the new one. Isolated directly (disposable scratch package, `api/grounding/
   zzdebug/`, deleted after, `git status --short` clean before/after): the SUSAT sentence itself still
   scores Entailment at prob=0.99 against `ctl_first`'s claim — the regression is NOT in this unit's own
   fix or in `secondDisjunctByFullName`/`leadNamesOwnAcronym`. It is `sentenceContradicts` (the mechanism
   `gates/grounding-contradiction-wire` exists to gate) poisoning the whole chunk from an UNRELATED list
   item: `client.Entails(ctx, "Advanced Combat Optical Gunsight (ACOG) - to be used with the L129A1
   Sharpshooter.", "SUSAT is used with SA80.")` returns `LabelContradiction` at `prob=0.999` — the rebuilt
   binary's `24GROUND-P44` fix (`probs[1]` → `probs[best]`) now correctly REPORTS a high-confidence
   argmax the OLD (buggy) binary was silently masking by always reporting entailment's own (usually low)
   probability regardless of which label actually won. The underlying NLI model itself appears poorly
   calibrated between Neutral and Contradiction on topically-unrelated sentence pairs — confirmed on a
   SECOND, unrelated pair (`gates/grounding-contradiction-wire`'s own `G-CWP-ctl` control: "The quarterly
   report ships on Friday." vs "The seal holds." → Contradiction, `prob=0.91`), so this is not specific to
   this unit's own fixture. **Filed as a new finding** (reviewer lane, this round — see the round's
   `REVIEW-*.md` for the filing and the `DECISIONS-PENDING.md` D-item on whether/how to proceed with the
   rebuilt binary given this). This unit's repoint stays REVERTED (back to the OLD pin, §3) until that
   resolves — an ACCEPTED gate does not sit red on `main` for an infrastructure change this unit's own
   fix had no part in causing.
7. **`CLD-3` does not survey coordinated-list sentences for every possible fronted-adjunct shape.**
   `G-CLD-ctl-fronted-adjunct-then-coord` measures exactly the two `frontedFramePrepositions` entries
   `leadDenotesEntity` already recognises ("in"/"following") — the same scope `24GROUND-P50`'s own `FRA-3`
   residual (`support.go`:2883-2887) already names for `leadDenotesEntity`'s one other call site. A fix
   that widens `frontedFramePrepositions` widens both call sites identically (one map, read twice); this
   unit does not separately re-measure that widening.
8. **The `temporalRestrictionOperators` discrepancy under the real backend (`frameGuard`'s own named
   residual, `support.go`:1285-1305) is NOT this unit's defect and is not gated here.** Measured directly
   at this amendment (§3) and deliberately excluded from `G-CLD-ctl-fronted-adjunct-then-coord`'s fixture
   for that reason — reusing it here would gate an unrelated, already-documented gap under `CLD-3`'s name.

---

## §6 THE OWED CERTIFYING MUTANT (at acceptance, not now)

No mutant is owed at authoring: `G-CLD-second` is already RED against the real, shipped product (§1, §3,
measured by this reviewer before this contract existed). `G-CLD-ctl-fronted-adjunct-then-coord` is
likewise already RED against the real, shipped product (§3, measured this amendment). At acceptance, once
a fix lands, at minimum:

1. **A mutant that deletes whichever fix the builder adds** — `G-CLD-second` must go RED again
   (green-before), while every control row stays green.
2. **A mutant that widens the fix to admit any claim mentioning a coordinated list member regardless of
   predicate/target** — `G-CLD-ctl-wrong-target-first`/`G-CLD-ctl-wrong-target-second` must go RED under
   this mutant while `G-CLD-second`/`G-CLD-ctl-first`/`G-CLD-ctl-either`/`G-CLD-ctl-right-target-first`
   stay green.
3. **`gates/grounding-fronted-redundancy` and `gates/grounding-premise-construction` re-run in FULL,
   unmutated, confirmed to STAY green** against the widened `dropsFrontedAdjunct`/`leadNamesOwnAcronym` —
   the same shared-function regression check `D-31` bind 4 and `D-32` bind 4(b) both already use, since
   this unit's fix lives in the same function those units' own ACCEPTED carve-outs do.
4. **A mutant that deletes whichever `CLD-3` companion-fix precondition the builder adds** (e.g. restores
   a bare `secondDisjunctByFullName(sentence[i+1:], claimSet)` call with no `leadDenotesEntity` gate) —
   `G-CLD-ctl-fronted-adjunct-then-coord`'s two rows must go RED again (green-before) while `G-CLD-second`
   and every other arm stay green, proving the precondition is load-bearing and not shadowed by something
   else.
5. **`gates/grounding-frame-clause-boundary` (`G-FCB`) and `gates/grounding-premise-construction`
   (`G-PCX`) re-run in FULL, unmutated, confirmed to STAY green** against whatever `leadDenotesEntity` call
   site the fix adds — `leadDenotesEntity` is shared with `mainClauseRenamesLead` (`24GROUND-P50`'s own
   call site); a fix that widens `frontedFramePrepositions` itself, rather than adding a new call to the
   existing function, must not regress that sibling's own accepted rows.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-10-12 | Unit created. `CLD-1`/`CLD-2` frozen; one admit arm (`G-CLD-second`, the finding) and five control arms (two regression, two wrong-pairing, one sanity floor); fixture reused verbatim from `ops/24GROUND-P41-LIVE-evidence/p43-candidate-rows.json` rows 2/4/5; two mutants predicted for acceptance. | `OPEN-FINDINGS` **`24GROUND-P48`** (HIGH), mechanism (b), named but ungated by `G-FRA`'s own scope note (`G-FRA/CONTRACT.md`'s header: "This unit gates (a) only"). |
| 2 | 2026-10-12 | **`CLD-3` added** (the `leadDenotesEntity`-style companion precondition `secondDisjunctByFullName` lacks). New arm `G-CLD-ctl-fronted-adjunct-then-coord`, two rows, fixture reused verbatim from `24GROUND-P52`'s own measured pairs, measured RED at this amendment (disposable scratch, `api/grounding/zzdebugp52/`, deleted after) under both the lexical default and the real backend. Two residuals added (§5 items 7/8: no fronted-preposition survey beyond "in"/"following"; the real-backend `temporalRestrictionOperators` discrepancy named and deliberately excluded as an unrelated, already-documented residual, not this unit's own). Two mutants added to §6 (items 4/5: precondition-deleted, sibling-regression re-run), both load-bearing against the companion fix. No existing arm, fixture row, residual or mutant changed or weakened. | `OPEN-FINDINGS` **`24GROUND-P52`** (HIGH), PROVER PASS 210. Reviewer lane opens this before any builder work on `secondDisjunctByFullName` starts — the same companion-fix shape `D-35`/`CWP-3` already established for `sentenceContradicts`'s sibling gap, now applied to this unit's own carve-out. |
