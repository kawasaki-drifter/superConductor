> **SUPERSEDED by D-40 (applied to `docs/07` as rev 4, 2026-10-14) — never applied; kept for its root-cause analysis.**

# Prepared: `docs/07-APP-API.md` §4 amendment — `downgrade_reason` grows a fifth member, `"class"` (D-38)

> **HELD, 2026-10-13 (D-39 ruling, delegated) — DO NOT APPLY AS-IS.** This diff's own bind 5 named the
> trigger condition this ruling found already met: a sixth distinct downgrade mechanism
> (`gates/grounding-absence-cap`'s `G-ABSCAP-a/-b/-c`) surfaced — before this diff was itself applied, which
> `D-39` reads as immaterial to the bound's substance. The mandatory mechanism-independent reframe is
> triggered now rather than landing this as a literal fifth enum string only to collapse it again shortly
> after. This file's root-cause analysis (`closeClass` forcing the class token closed before any content
> veto runs) is NOT reversed and feeds directly into the reframe as one of the mechanisms it must cover;
> only the "ship it as a fifth literal enum string" application is superseded. See `ops/conductor/
> DECISIONS-LOG.md` D-39.

> Staged, not applied. Operator word lands this, same channel D-15/D-20/D-23/R3-4/D-30/D-37 already used.

`docs/07-APP-API.md` §4's own header rule — the reviewer and builder are forbidden from inventing the
product API — routes this through the same prepared-diff channel `D-30`/`D-37` used, per `D-38`'s own
ruling (`ops/conductor/DECISIONS-LOG.md`, ruled 2026-10-13, delegated). It does not touch
`docs/07-APP-API.md`.

## What this is, and is not

**Is:** the minimal, additive correction `D-38` names: `downgrade_reason`'s closed set grows from the
four members `D-30` bind 3 + `D-37` landed (`"frame"` | `"projection"` | `"adjunct"` | `"support"`) to
five, adding `"class"` — naming `gates/provenance-class-closure`'s own rule family (`services/agent/
class.go`'s `closeClass`, `PCC-1`), for a `class=ungrounded` claim that carried an attempted citation and
was downgraded because the class token the model proposed was not one of the four canonical values, never
because a frame/projection/adjunct/support rule refused the citation's content.

**Is not:** a claim that `"class"` says anything about whether the cited chunk backs the claim's content.
It does not — the citation here is never evaluated against `frameGuard`/`adjunctGuard`/the base support
veto at all, because `closeClass` forces the served class to `Ungrounded` BEFORE any of those checks run
(`services/agent/answer.go:95-120`: `class := closeClass(c.Class)` executes first; the `downgradeReason`
assignment below is gated on `class == envelope.Measured`, already false by the time it is reached). This
is structurally different from `"support"`'s shape, not a sixth instance of it, and the name is chosen to
match: it names the rule that fired (class-token closure), not a diagnosis of the citation's content.

**Is also:** the LAST single-member extension of this closed set (`D-38` bind 5, binding on the reviewer
and prover lanes). A sixth distinct downgrade mechanism found after this diff lands is filed as the
mechanism-independent reframe `D-38`'s own ruling named but declined to decide this round, not as a sixth
wire-vocabulary member.

## Grounds

- `D-38` (`ops/conductor/DECISIONS-LOG.md`, ruled 2026-10-13, delegated) — adopts the substance of option
  1 (extend the wire disposition), named `"class"`, with the growth-pattern doubt `D-37` flagged answered
  by a bound rather than by reframing now.
- `gates/provenance-class-closure/CONTRACT.md` §3/§4 — `G-PCC-w`'s frozen witness (`Class:"Measured"`,
  capital M, citing `fixture-known-1` — byte-for-byte `G-VCV-w`'s own witness and chunk with one capital
  letter changed) is RED on HEAD, unmutated, for the `servedOnly`-strips-the-witness symptom `D-30`
  already fixed for three other families — but this witness is downgraded by `closeClass`, never by
  `frameGuard`/`dropsFrontedAdjunct`/`dropsScopeAdjunct`/the base support veto, so neither `D-30` bind 3
  nor `D-37`'s `"support"` fix covers it once built exactly as specified.
- `services/agent/answer.go:95-120` (`closeClass` call site, the `downgradeReason`-assignment branch) and
  `services/agent/class.go` (`closeClass` itself) — the mechanism this diff's wire text is grounded in,
  traced before ruling, not assumed.
- `ops/conductor/prepared-diffs/D-30-docs07-attempted-citation-disposition.md` and
  `ops/conductor/prepared-diffs/D-37-docs07-support-downgrade-reason.md` — the diffs this one is purely
  additive on top of; §4's four-member set, the `servedOnly` carve-out, and B7's unchanged target (a claim
  never attempted to cite at all) are UNCHANGED here.

---

## The amendment — `docs/07-APP-API.md` §4

Replace (the `downgrade_reason` bullet, as landed by rev 3 / `D-30` bind 3, amended by `D-37`):
```
- `downgrade_reason` — additive, `omitempty`, on each `Claims[]`/`Lines[]` entry (`cmd/scd/verbs.go`'s
  `wireClaim`, alongside `GroundedChildOnly`). Present ONLY on a `class=ungrounded` claim that carried an
  ATTEMPTED citation — model-supplied or product-upgrade-attached — which a frame, projection, or adjunct
  rule, OR the base support veto (`grounding.ChunkBacksClaim`, `gates/grounding-support`'s own axis),
  downgraded; value names which rule family (one of `"frame"` | `"projection"` | `"adjunct"` |
  `"support"`), **never a diagnosis of WHY it refused** — in particular, `"support"` does NOT assert the
  cited chunk contradicts the claim, only that the base veto did not admit it; the shipped lexical
  mechanism cannot distinguish a contradiction from an ordinary non-match, and asserting one on the wire
  would be a claim this mechanism cannot certify (`docs/04` #5). **When present, `servedOnly`
  (`cmd/scd/verbs.go`) does NOT strip the claim from the served array** — its `text` and the attempted
  `citations` stay visible, `class` stays `ungrounded` (unchanged: the app must not render it as backed).
  A claim the model never attempted to cite at all — B7's own target,
  `ops/DEPLOY-WINDOW-RECORD-2026-09-10.md` — carries no `downgrade_reason` and is stripped exactly as
  today; B7's fix is unchanged for that case.
```
With (one member added to the closed set; one clause added naming what it does NOT assert, and marking
the set as held at five pending the mechanism-independent reframe named in `D-38`):
```
- `downgrade_reason` — additive, `omitempty`, on each `Claims[]`/`Lines[]` entry (`cmd/scd/verbs.go`'s
  `wireClaim`, alongside `GroundedChildOnly`). Present ONLY on a `class=ungrounded` claim that carried an
  ATTEMPTED citation — model-supplied or product-upgrade-attached — which a frame, projection, or adjunct
  rule, the base support veto (`grounding.ChunkBacksClaim`, `gates/grounding-support`'s own axis), OR the
  product's own class-token closure (`PCC-1`, `gates/provenance-class-closure`'s own axis — the model
  proposed a class token outside the closed set and the product resolved it to `ungrounded` before any
  content veto ran) downgraded; value names which rule family (one of `"frame"` | `"projection"` |
  `"adjunct"` | `"support"` | `"class"`), **never a diagnosis of WHY it refused** — in particular,
  `"support"` does NOT assert the cited chunk contradicts the claim, and `"class"` does NOT assert
  anything about whether the cited chunk's content backs the claim at all (the citation was never
  evaluated against that question for this disposition). **When present, `servedOnly`
  (`cmd/scd/verbs.go`) does NOT strip the claim from the served array** — its `text` and the attempted
  `citations` stay visible, `class` stays `ungrounded` (unchanged: the app must not render it as backed).
  A claim the model never attempted to cite at all — B7's own target,
  `ops/DEPLOY-WINDOW-RECORD-2026-09-10.md` — carries no `downgrade_reason` and is stripped exactly as
  today; B7's fix is unchanged for that case. **This five-member set is held closed by standing ruling
  (`D-38` bind 5): a sixth distinct downgrade mechanism is not added as a sixth member here — it triggers
  the mechanism-independent reframe `D-38` named but declined to decide, re-weighing whether these five
  names survive as a value vocabulary or collapse into a single presence-keyed signal.**
```

## Not done here

- No code changes — `services/agent/answer.go`'s `downgradeReason`-assignment branch and
  `cmd/scd/verbs.go`'s `servedOnly` are unedited; this is prose for `docs/07-APP-API.md`, staged, not
  applied.
- `gates/provenance-class-closure/CONTRACT.md` is NOT amended by this diff. `D-38`'s own bind 2 routes
  that CONTRACT-first re-authoring (§2/§3) through the reviewer lane **once this diff lands**.
- The builder's wiring (`D-38` bind 3: fire `"class"` only when the claim also carried an attempted
  citation, mirroring the existing "never attempted to cite at all stays stripped" floor) is not built
  here — this is the API text alone.
- The new wire member's own certifying mutant (`D-38` bind 4: a control proving a non-canonical-class
  claim with NO attempted citation stays correctly stripped) is owed at acceptance, not written here.
- The mechanism-independent reframe (`D-38`'s option 2) is NOT performed here and is held as a standing
  future trigger (bind 5), not a live choice this round.
