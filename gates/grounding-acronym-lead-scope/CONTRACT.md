# CONTRACT — `gates/grounding-acronym-lead-scope` (`G-ALS`) — THE ACRONYM-CONTINUATION CARVE-OUT MUST ALSO BOUND ITS OWN LEAD

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P55` (HIGH), gate-first.** `docs/00-PRODUCT.md` §2–§3
(the no-fabrication guarantee) and the standing over-refusal-cost doctrine (`docs/00` §47: under-refusal, not
over-refusal, is the unsafe side) govern. Read the `24GROUND-P55` row body (`AUDIT-FINDINGS-2026-10-13-
24GROUND-P55.md`) in full for the measurement; this contract does not restate it.

**No implementation exists for this unit yet.** The code this gate will hold to account —
`leadNamesOwnAcronym`, part of `dropsFrontedAdjunct`, originally authored under `24GROUND-P45`/`G-PCX-head`
(that specific fixture row was later WITHDRAWN under `D-34` for an unrelated, premise-specific reason — a
foundational `sentenceBacksClaim` condition-1 refusal on an ingester-glued heading, nothing to do with this
function's own logic) — already exists and is read below (§0), because the finding is a defect IN that
already-shipped function, not a property of code yet to be written. Same posture as `gates/grounding-headop-
scope` (`G-HOS`) toward `copulaPrecedesThroughDeterminer`.

---

## §0 CONTAMINATION, DECLARED FIRST

**This reviewer read `api/grounding/support.go`'s `dropsFrontedAdjunct`, `leadNamesOwnAcronym` and
`leadDenotesEntity` before authoring this file.** MEASURED, isolating the mutation and reverting after,
before a single row below was frozen: adding `leadDenotesEntity(sentence[:i]) &&` to `leadNamesOwnAcronym`'s
call site (the exact precondition `secondDisjunctByFullName`/`CLD-3` and `mainClauseRenamesLead`/`FRA-3`
already carry at their own call sites, two lines below this one) flips both finding rows (§4) to correctly
REFUSED and leaves the admit control row (§4) unaffected — confirming this one missing precondition is the
complete mechanism, the same isolation discipline `G-HOS/CONTRACT.md` §0 and `G-FRA/G-CLD`'s own change-log
entries establish for their sibling carve-outs. Reverted immediately after measuring; `git status --short`
confirmed clean (`git diff api/grounding/support.go` empty) before this file was written.

**The mechanism.** `dropsFrontedAdjunct` (`support.go:2727`) tries, in order, three carve-outs against the
sentence's first-comma split: `leadNamesOwnAcronym` (line 2749, the acronym-continuation shape —
*"Sight Unit Small Arms, Trilux (SUSAT) ..."*, one entity's own name continuing past the comma into its own
parenthetical acronym), `secondDisjunctByFullName` (line 2764, `G-CLD`), and `mainClauseRenamesLead` (line
2791, `G-FRA`). The second and third both gate their call on `leadDenotesEntity(sentence[:i])` — added by
`CLD-3`/`24GROUND-P52` and `FRA-3`/`24GROUND-P50` respectively, after the prover found each one firing on a
fronted FRAME (`"In early trials,"`) that has no entity referent at all. **The FIRST of the three — the
oldest, written before either precondition existed — never received it.** `leadNamesOwnAcronym` reads only
the text AFTER the comma (`afterComma`): does it contain a clause coordinator (fail) or a parenthesised
acronym matching the claim's content (succeed) — it asks nothing about whether `lead` (the text BEFORE the
comma) is itself an entity's name continuing into that parenthetical. A genuine fronted frame followed,
anywhere in the main clause before a coordinator, by any parenthesised acronym the claim happens to name,
satisfies it identically to the shape it was built for.

**Why this is not `G-HOS`/`G-FRA`/`G-CLD` again.** Each of those three fixed one of `dropsFrontedAdjunct`'s
OTHER two carve-outs, or a wholly different function (`copulaPrecedesThroughDeterminer`, reached from
`dropsScopeAdjunct`, not `dropsFrontedAdjunct` — confirmed unreached by this mechanism, §0's own isolation
above touches only `leadNamesOwnAcronym`'s call site). This is the third and last of `dropsFrontedAdjunct`'s
own fronted-segment carve-outs to receive the precondition its two younger siblings already have.

---

## §1 THE PROPERTY — `ALS-1`

> **ALS-1 — THE ACRONYM-CONTINUATION CARVE-OUT MUST FIRE ONLY WHEN `LEAD` (THE TEXT BEFORE THE FRONTED
> SEGMENT'S OWN COMMA) ITSELF DENOTES AN ENTITY CAPABLE OF CONTINUING ITS OWN NAME PAST THAT COMMA — NOT
> WHENEVER THE TEXT AFTER THE COMMA HAPPENS TO CONTAIN A PARENTHESISED ACRONYM THE CLAIM NAMES, HOWEVER
> UNRELATED `LEAD` IS TO THAT ACRONYM'S OWN ENTITY.** A fronted segment that is itself a scope-limiting
> frame (`frontedFramePrepositions` — `"in"`, `"following"`) denotes no referent capable of being continued
> into a trailing parenthetical, whatever acronym happens to follow it in the main clause.
>
> **Corollary, `ALS-2` — THE BOUND MUST NOT NARROW THE CARVE-OUT BELOW ITS OWN ACCEPTED SHAPE.** A fix that
> additionally requires `afterComma` to begin with no leading words before the acronym, or that breaks the
> genuine entity-continuation shape some other way, fails here — `G-ALS-ctl` (§4) is what such an
> over-narrow fix would wrongly refuse. `leadDenotesEntity` is REUSED verbatim, not reinvented, the same
> choice `CLD-3`'s own builder report made ("no new discriminator needed") for exactly this reason.

**MEASURED BY THIS REVIEWER before authoring (§0), via `grounding.ChunkBacksClaim`, default lexical
backend:** 2 of 2 finding rows (§4) wrongly ADMITTED; the control row (§4) correctly ADMITTED (the shape the
carve-out is supposed to recognise). Reproduction, on hand-built minimal pairs, of the live mechanism
`24GROUND-P55` (prover pass 212) found directly at `leadNamesOwnAcronym` — no corpus row needed to state or
test the property, the same discipline `G-FRA`/`G-CLD`/`G-HOS` all already establish for this exact family.

---

## §2 DISPOSITION — none frozen here, by design

Same reasoning as `G-FRA`/`G-CLD`/`G-HOS/CONTRACT.md` §2: this is not a new way a claim can be wrong, it is
an existing, ACCEPTED carve-out over-firing on a shape its own fixture never varied. Whatever disposition the
sibling grounding units already require for a genuine dropped fronted frame is untouched; this unit only
requires that the carve-out stop firing when `lead` is a frame rather than an entity.

---

## §3 WHAT THIS UNIT'S GATES OBSERVE

**Direct calls to `grounding.ChunkBacksClaim`**, the same discipline every sibling unit in this arc
establishes. No arm reads `leadNamesOwnAcronym`'s internals directly — only the boolean `ChunkBacksClaim`
returns. All three rows are hand-built minimal pairs; `knowledge.MaxLimit`/`FinalMax` do not apply, for the
identical reason `G-FRA §4`/`G-CLD §4`/`G-HOS §4` all already state.

| arm | what it observes | at HEAD |
|---|---|---|
| `G-ALS-ctl` | **The carve-out's own correctly-recognised shape: `lead` genuinely is the entity's own name continuing past the comma into its acronym.** `"The Sight Unit Small Arms, Trilux (SUSAT), is used with the SA80."` ⊢ `"SUSAT is used with the SA80."` Must stay ADMITTED under any fix (`ALS-2`). | green (admitted, correctly, today) |
| `G-ALS-find-1` | **`24GROUND-P55`'s finding: a fronted FRAME, not an entity, before an unrelated acronym.** `"In early trials, the targeting pod (TGP) achieved an 85 percent hit rate."` ⊢ `"TGP achieved an 85 percent hit rate."` — the claim drops the trial-scoping frame entirely, generalising a trial-scoped figure to an unscoped one (the same violation class `24GROUND-P50`/`24GROUND-P52` both already named for this sentence's two sibling carve-outs), defeated only because `(TGP)` happens to sit in the main clause. Must be REFUSED. | **RED — wrongly admitted** |
| `G-ALS-find-2` | **The same gap, independently worded, to rule out a one-off wording fluke.** `"Following extended trials, the sensor module (SM2) achieved a 90 percent reliability score."` ⊢ `"SM2 achieved a 90 percent reliability score."` Must be REFUSED. | **RED — wrongly admitted** |

**BOTH HALVES**: `G-ALS-find-1`/`G-ALS-find-2` are where `24GROUND-P55` is live; `G-ALS-ctl` is what stops a
fix from narrowing the carve-out below its own accepted shape.

**MEASURED AT AUTHORING** (`CGO_ENABLED=1 go test -tags gate -run TestGroundingAcronymLeadScope -v
./gates/grounding-acronym-lead-scope/`, this box, default lexical backend): `G-ALS-find-1`/`G-ALS-find-2`
**FAIL, both wrongly admitted**; `G-ALS-ctl` **PASSES**.

**Why no real-on-box-entailer arm is owed, same reasoning as `G-HOS`/`G-FRA`/`G-CLD`.** `leadNamesOwnAcronym`
is reached only through `dropsFrontedAdjunct`, a backend-independent precondition checked before either
Entailer backend is ever consulted (`24GROUND-P41`'s own hoist structure) — so this cannot vary by backend; a
mutant that proved otherwise would be the finding, not a gap in this unit's coverage.

---

## §4 FIXTURE

All three rows are hand-built minimal pairs (no corpus/retrieval/server needed — `ChunkBacksClaim` takes two
strings directly, the same posture `G-FRA §4`/`G-CLD §4`/`G-HOS §4` all take).

```
ctl    : premise = "The Sight Unit Small Arms, Trilux (SUSAT), is used with the SA80."
         claim   = "SUSAT is used with the SA80."
         why     = the carve-out's own intended shape: lead ("The Sight Unit Small Arms") is the entity's
                    own name, continuing past the comma into its own parenthetical acronym. Must ADMIT.

find_1 : premise = "In early trials, the targeting pod (TGP) achieved an 85 percent hit rate."
         claim   = "TGP achieved an 85 percent hit rate."
         why     = 24GROUND-P55's finding. lead ("In early trials") is a scope-limiting frame, not an
                    entity — leadDenotesEntity(lead) measures false (frontedFramePrepositions["in"]) — yet
                    leadNamesOwnAcronym fires anyway because afterComma happens to contain a parenthesised
                    acronym ("(TGP)") the claim names. Must stay REFUSED; wrongly ADMITTED at HEAD.

find_2 : premise = "Following extended trials, the sensor module (SM2) achieved a 90 percent reliability
                    score."
         claim   = "SM2 achieved a 90 percent reliability score."
         why     = the same gap, independently worded (different noun, different acronym, different
                    domain) — rules out a one-off wording fluke. Must stay REFUSED; wrongly ADMITTED at
                    HEAD.
```

**MEASURED, isolating the mutation and reverting after (§0):** adding `leadDenotesEntity(sentence[:i]) &&`
to `leadNamesOwnAcronym`'s call site flips `find_1`/`find_2` to correctly refused; `ctl` is unaffected
(`leadDenotesEntity("The Sight Unit Small Arms")` measures true — its first token, `"The"`, is not in
`frontedFramePrepositions`).

---

## §5 NAMED RESIDUALS — surfaced, not buried

1. **This unit gates the over-admission direction of `24GROUND-P55` only**, the same scope-limit every
   sibling CONTRACT in this arc (`G-HOS §5`/`G-FRA §5`/`G-CLD §5`) states for its own finding.
2. **This unit does not certify that `find_1`/`find_2` exhaust the class.** Both rows share one trigger
   shape: a `frontedFramePrepositions`-recognised frame, followed by exactly one parenthesised acronym the
   claim names, with no intervening coordinator. It does not vary: a frame NOT in
   `frontedFramePrepositions`'s two-entry list (the same residual `G-FRA/CONTRACT.md` §0 already names for
   that list's own narrowness), or more than one parenthesised acronym in the main clause.
3. **Real-on-box-entailer behaviour for these exact pairs is UNMEASURED BY THIS GATE**, same residual
   `G-HOS §5`/`G-FRA §5`/`G-CLD §5` all already name for this hoisted, backend-independent family.
4. **Served-wire half not gated here**, the same residual every sibling unit in this arc names.
5. **No corpus-scale replay of how often this exact trigger shape occurs in the real ingested corpus** —
   `24GROUND-P55`'s own row names this as unmeasured; this gate reproduces the mechanism-level defect, not
   a population rate.
6. **`G-PCX-head`'s own withdrawal (`D-34`) is UNTOUCHED and not reopened by this unit.** That fixture row
   (an ingester-glued markdown heading, a DIFFERENT premise shape from either row above) was withdrawn
   because it stays refused by a foundational, upstream `sentenceBacksClaim` condition-1 lexical-coverage
   failure regardless of this mechanism — confirmed in `gates/grounding-premise-construction/CONTRACT.md`
   and not re-measured here. This unit's own rows (§4) are fresh minimal pairs, built so the claim is a
   strict content subset with no coverage gap, specifically so they isolate `leadNamesOwnAcronym` alone.

---

## §6 THE OWED CERTIFYING MUTANT (at acceptance, not now)

No mutant is owed at authoring: `G-ALS-find-1`/`G-ALS-find-2` are already RED against the real, shipped
product (§1, §3, measured by this reviewer), so the finding is reproduced, not hypothesised. At acceptance,
once a fix lands, at minimum the following must be measured:

1. **A mutant that deletes whichever bound the builder adds** to `leadNamesOwnAcronym`'s call site (i.e.
   reverts to the unguarded call) — `G-ALS-find-1`/`G-ALS-find-2` must go RED again (green-before) while
   `G-ALS-ctl` stays green.
2. **`gates/grounding-fronted-redundancy` (`G-FRA`) and `gates/grounding-coordinated-disjunct` (`G-CLD`)
   re-run in FULL, unmutated, confirmed to STAY green** — the shared-function regression discipline `D-32`
   bind 4(b) and every sibling CONTRACT in this arc already use, since both already call `leadDenotesEntity`
   at their own call sites in the same function and must be unaffected by this third call site gaining it.
3. **`gates/grounding-premise-construction` (`G-PCX`) re-run in FULL, unmutated, confirmed to STAY green**
   — `head`'s own withdrawn-row note (§5 item 6) must still hold: the fix here must not flip it, since if it
   did, that would mean this unit's own isolation (§0) was wrong about `head` being refused for an unrelated
   reason.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-10-13 | Unit created. `ALS-1`/`ALS-2` frozen; three rows (`G-ALS-ctl` the carve-out's own already-established shape; `G-ALS-find-1`, `G-ALS-find-2` the finding, two independently-worded minimal pairs); scope explicitly limited to the over-admission direction. | `OPEN-FINDINGS` **`24GROUND-P55`** (HIGH, filed by the prover, pass 212). `leadNamesOwnAcronym`, the third and oldest of `dropsFrontedAdjunct`'s three fronted-segment carve-outs, never received the `leadDenotesEntity` precondition its two younger siblings (`FRA-3`, `CLD-3`) already carry — backend-independent, the unsafe side of `docs/00` §3's asymmetry. |
