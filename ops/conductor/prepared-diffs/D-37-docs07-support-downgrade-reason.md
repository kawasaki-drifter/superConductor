> **SUPERSEDED by D-40 (applied to `docs/07` as rev 4, 2026-10-14) — never applied; kept for its root-cause analysis.**

# Prepared: `docs/07-APP-API.md` §4 amendment — `downgrade_reason` grows a fourth member, `"support"` (D-37)

> **HELD, 2026-10-13 (D-39 ruling, delegated) — DO NOT APPLY AS-IS.** A sixth distinct downgrade mechanism
> (`gates/grounding-absence-cap`'s `G-ABSCAP-a/-b/-c`) surfaced before this diff landed, triggering `D-38`
> bind 5's mandatory mechanism-independent reframe. Landing this four-member enum step now would be pure
> churn — the reviewer would re-author `G-VCV-w` against it only to redo that work again once the reframe
> collapses the vocabulary. This file's root-cause analysis (the base support veto refusing a resolved
> citation) is NOT reversed and feeds directly into the reframe as one of the mechanisms it must cover; only
> the "ship it as a fourth literal enum string" application is superseded. See `ops/conductor/
> DECISIONS-LOG.md` D-39.

> Staged, not applied. Operator word lands this, same channel D-15/D-20/D-23/R3-4/D-30 already used.

`docs/07-APP-API.md` §4's own header rule — the reviewer and builder are forbidden from inventing the
product API — routes this through the same prepared-diff channel `D-30` used, per `D-37`'s own ruling
(`ops/conductor/DECISIONS-LOG.md`, ruled 2026-10-13, delegated). It does not touch `docs/07-APP-API.md`.

## What this is, and is not

**Is:** the minimal, additive correction `D-37` names: `downgrade_reason`'s closed set grows from the
three members `D-30` bind 3 landed (`"frame"` | `"projection"` | `"adjunct"`) to four, adding `"support"`
— naming the `gates/grounding-support` rule family, i.e. the BASE veto (`grounding.ChunkBacksClaim` /
`sentenceBacksClaim`'s content-coverage / negation-parity / bigram conditions), for a `class=ungrounded`
claim that carried an attempted citation and was refused by that base veto rather than by a frame,
projection, or adjunct rule.

**Is not:** a claim that `"support"` means *"this chunk contradicts the claim."* It does not, and `D-37`
corrected the proposer's own first-draft wording (`"contradiction"`) on exactly this point before ruling:
the mechanism that actually marks this case — `api/grounding/support.go`'s `zeroReasonNonEntailment`,
set whenever the entailer's label is anything other than `LabelEntailment` — cannot distinguish a flat
contradiction from an ordinary unrelated non-match. Under the SHIPPED default (`NewLexicalVeto`,
`docs/00` 2026-08-13), `lexicalEntailer.Entails` can only ever return `LabelEntailment` or `LabelNeutral`
— it never returns `LabelContradiction` at all — and even under the real NLI backend a genuine
Contradiction verdict is marked with the SAME `zeroReasonNonEntailment` reason as any other non-entailment
(`gates/grounding-contradiction-wire`'s own axis is a separate mechanism, `sentenceContradicts`, not this
one). A wire field named `"contradiction"` would assert a diagnosis this mechanism cannot certify — the
`docs/04` #5 shape (a claim with no mechanical check behind it), now on the wire instead of in a comment.
`"support"` names the RULE FAMILY that refused, exactly as `"frame"`/`"projection"`/`"adjunct"` already do
for theirs — never a diagnosis of *why* it refused.

It is also not an extension of `zeroReasonEntityGuard` or `zeroReasonContentFloor` to a wire value. Those
two `api/grounding/support.go` guards were not raised by `24GROUND-P12`/`G-VCV-w` and are not measured by
this change; `DowngradeReasonFor` maps exactly one new case (`zeroReasonNonEntailment` → `"support"`) and
leaves both of those mapped to `""`, unextended — a future finding that concretely measures one of them
is its own, separately-filed question, not assumed clean or dirty here.

## Grounds

- `D-37` (`ops/conductor/DECISIONS-LOG.md`, ruled 2026-10-13, delegated) — adopts the substance of option
  1 (extend the wire disposition), corrected on the member's name as described above.
- `gates/grounding-veto-coverage/CONTRACT.md` §4 — `G-VCV-w`'s frozen witness (*"Once provisioned, the
  appliance is never air-gapped and serves over the public internet."*, citing `fixture-known-1`, which
  states the opposite) is RED on HEAD, unmutated, for the `servedOnly`-strips-the-witness symptom `D-30`
  already fixed for `gates/grounding-projection`/`gates/grounding-frame-class` — but this witness is
  refused by the base content veto, never by `frameGuard`/`dropsFrontedAdjunct`/`dropsScopeAdjunct`, so
  `D-30` bind 3's three-member set does not and will not cover it once built exactly as specified.
- `services/agent/backing.go`'s `backs()` → `grounding.ChunkBacksClaimWithFallbackDocScopedReason` →
  `ChunkEntailmentScoreWithFallbackDocScopedReason` → `sentenceScore`, and `api/grounding/support.go`'s
  `zeroReason` constants / `DowngradeReasonFor` (lines ~202-235) — the mechanism this diff's wire text is
  grounded in, traced before ruling, not assumed.
- `ops/conductor/prepared-diffs/D-30-docs07-attempted-citation-disposition.md` — the diff this one is
  purely additive on top of; §4's three-member set, the `servedOnly` carve-out, and B7's unchanged target
  (a claim never attempted to cite at all) are UNCHANGED here.

---

## The amendment — `docs/07-APP-API.md` §4

Replace (the `downgrade_reason` bullet, as landed by rev 3 / `D-30` bind 3):
```
- `downgrade_reason` — additive, `omitempty`, on each `Claims[]`/`Lines[]` entry (`cmd/scd/verbs.go`'s
  `wireClaim`, alongside `GroundedChildOnly`). Present ONLY on a `class=ungrounded` claim that carried an
  ATTEMPTED citation — model-supplied or product-upgrade-attached — which a frame, projection, or adjunct
  rule (`docs/00` §3's anti-confabulation guards) downgraded; value names which rule family (one of
  `"frame"` | `"projection"` | `"adjunct"`). **When present, `servedOnly` (`cmd/scd/verbs.go`) does NOT
  strip the claim from the served array** — its `text` and the attempted `citations` stay visible,
  `class` stays `ungrounded` (unchanged: the app must not render it as backed). A claim the model never
  attempted to cite at all — B7's own target, `ops/DEPLOY-WINDOW-RECORD-2026-09-10.md` — carries no
  `downgrade_reason` and is stripped exactly as today; B7's fix is unchanged for that case.
```
With (one member added to the closed set; one sentence added naming what it does NOT assert):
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

## Not done here

- No code changes — `api/grounding/support.go`'s `DowngradeReasonFor` and `cmd/scd/verbs.go`'s
  `servedOnly` are unedited; this is prose for `docs/07-APP-API.md`, staged, not applied.
- `gates/grounding-veto-coverage/CONTRACT.md` is NOT amended by this diff. `D-37`'s own disposition item 3
  routes that CONTRACT-first re-authoring (§2/§3, the same pattern `REVIEW-r284` used for `G-PRJ`/`G-FRC`)
  through the reviewer lane **once this diff lands** — `docs/07` §4's own header forbids gating a shape
  nobody has committed yet, the same discipline `REVIEW-r253` held for `D-30`.
- `24CONF-P45` (`G-PCC-w`, `gates/provenance-class-closure`) is explicitly NOT folded into this diff.
  `D-37`'s own ruling text names it as a FIFTH, differently-caused arm (traced: `services/agent/class.go`'s
  `closeClass` forces the class to `Ungrounded` BEFORE `answer.go`'s `downgradeReason`-assignment branch
  even checks `class == envelope.Measured`, so no `downgrade_reason` is ever set for that witness
  regardless of which veto would have refused its citation — a structurally different gap, not another
  instance of this one) and leaves it as a non-binding observation for the reviewer to weigh as its own,
  separately-filed question — filed as `D-38` this round, not decided or folded in here.
- The new wire member's own certifying mutant (a control proving a claim refused for an entity-guard or
  content-floor reason, mapped to `""`, stays correctly invisible, so `"support"`'s presence discriminates
  rather than firing on everything `frame`/`projection`/`adjunct` don't) is owed at ACCEPTANCE, after the
  builder wires `DowngradeReasonFor`'s new case — not written here.
