> **APPLIED to `docs/07-APP-API.md` as rev 4, 2026-10-14 20:4x BST — operator word in chat 20:41: "Sort the docs/07 diff please"; landed by the operator's session hand.**

# Prepared: `docs/07-APP-API.md` §4 amendment — `downgrade_reason` collapses to a PRESENCE-keyed signal
# (D-40, authoring the reframe `D-39` bind 3 ordered)

> **RATIFIED 2026-10-14 (D-40 ruling, delegated) — option A adopted as drafted.** See
> `ops/conductor/DECISIONS-LOG.md` D-40. `downgrade_reason` is retired; `citation_withheld` (bool,
> `omitempty`, presence-keyed) replaces it, exactly as written below. Options B and C are declined — a
> bool with no enum to extend is the structural fix; a string, sentinel or otherwise, is the discipline
> that already failed twice (`D-37`/`D-38`). Staged, not applied: the operator's own word still lands this
> on `docs/07-APP-API.md` §4, same channel as `D-15`/`D-30`/`D-37`/`D-38`. Once applied, the reviewer
> lane re-authors `gates/grounding-frame-class/CONTRACT.md` and `gates/grounding-projection/CONTRACT.md`
> against `citation_withheld` in the SAME round, then `gates/grounding-veto-coverage/CONTRACT.md`,
> `gates/provenance-class-closure/CONTRACT.md`, and `gates/grounding-absence-cap/CONTRACT.md` — each
> CONTRACT-first, before the builder wires any of the three (D-40 binds 2–3).

`docs/07-APP-API.md` §4's own header rule routes this through the same prepared-diff channel `D-30`/
`D-37`/`D-38` already used. It does not touch `docs/07-APP-API.md` directly.

## What this is

`D-39` bind 3 ordered the reviewer to author, as a fresh CONTRACT-first prepared diff, the
mechanism-independent reframe `D-38` bind 5 named but declined to build, superseding the HELD `D-37`
(`"support"`) and `D-38` (`"class"`) drafts. Direction set by `D-39`: *"the replacement signal is
PRESENCE-keyed ('this measured claim's citation was withheld by a product-side mechanism'), never
diagnosis-keyed"*; whether the five-to-six existing mechanism names survive as a sub-vocabulary or
collapse entirely is left to this draft.

**This draft collapses them entirely.** `downgrade_reason` — a `string`, `omitempty`, growing by one
enum member every time a new product-side mechanism was found to strip a real, resolved citation
(`frame`/`projection`/`adjunct` landed at `D-30`; `support`/`class` HELD at `D-37`/`D-38`; a sixth,
absence-cap, is what triggered this reframe) — is retired. In its place: **`citation_withheld`, a
`bool`, `omitempty`.** `true` means exactly the one fact `D-39` named and nothing else: *this entry
carried an attempted citation, a product-side mechanism declined to let it stand as `measured`, and
`servedOnly` does not strip the entry for that reason alone* — never which mechanism, never why.

## Why collapse rather than keep a (growing) named sub-vocabulary

**The growth is structurally unbounded, and every prior ruling already said so without closing it.**
`D-37` flagged "one-case-at-a-time enum growth... open-ended" and let it continue once. `D-38` called
itself "the last single-member extension" and bound a sixth to the reframe instead. The sixth arrived
within the same arc, before the fifth diff had even landed. A sub-vocabulary of *named mechanisms* is,
by construction, exactly as large as the number of distinct ways the product can currently decline a
citation — a number this campaign has now measured growing twice in one sitting, with `api/grounding/
support.go`'s own `zeroReason` enum already carrying FIVE further internal values (`numeric-guard`,
`denial-guard`, `redaction-guard`, plus `entity-guard`/`content-floor`) that have never yet, but could at
any time, surface a seventh "real citation, no wire signal" instance. A presence-only signal is immune
to this by construction: there is no seventh enum member to invent, because there is no enum.

**Why a name doesn't just cost more enum members — it costs a diagnosis each gate pass through this
campaign has concluded the mechanism cannot honestly support.** `D-37` rejected `"contradiction"`
because the shipped lexical veto cannot distinguish a contradiction from an ordinary non-match.
`D-38`'s `"class"` had to carry an explicit disclaimer ("does NOT assert anything about whether the
cited chunk's content backs the claim"). `D-39` generalizes this: *any* name "implies WHY a given
mechanism fired," and `docs/04` #5 (a claim with no mechanical check behind it) applies to a wire
field's value exactly as it applies to a code comment. Every named member landed or held so far has
needed a correcting disclaimer at the point it was named. A signal that never names the mechanism never
needs one.

**What is lost, named rather than silently dropped.** An operator or a future app surface cannot
distinguish, from the wire alone, "the base support veto refused this" from "the class token was
non-canonical" from "this was capped as a self-referential absence claim." That distinction is real and
useful for *debugging the product*, which is why §"Not done here" below keeps it alive as an
INTERNAL-only diagnostic, off the wire `docs/07` governs. For the app's own purposes — render text,
render attempted citations, do not render it as backed — presence is the entire decision the app ever
makes on this field today; no shipped or designed app surface branches on which named member is present
(confirmed: `grep -rn "downgrade_reason\|DowngradeReason\|downgradeReason"` across the repo turns up zero
Swift call sites — nothing on the app side reads this field yet, so this collapse breaks no shipped
consumer).

## The cost this diff is not free of — named, not buried

**Two gates this unit is NOT the blocked set — `gates/grounding-frame-class` (`G-FRC`) and
`gates/grounding-projection` (`G-PRJ`) — are ALREADY ACCEPTED, GREEN, and directly assert the CURRENT
three-member string closed set on the wire.** Both carry their own `validDowngradeReasons = map[string]
bool{"frame": true, "projection": true, "adjunct": true}` and assertions of the shape `c.DowngradeReason
!= ""` / membership-in-the-map (`g_frc_the_frame_is_a_class_not_a_word_list_test.go:384-417`,
`g_prj_a_projection_is_not_a_citation_test.go:222-352`). A presence-only reframe cannot avoid touching
these: `D-39`'s own mandate ("never diagnosis-keyed... applies with full force to rejecting any name")
has no reading under which `"frame"`/`"adjunct"` survive as NAMED wire values while `"support"`/
`"class"`/absence-cap's own name do not — the discipline is the same discipline or it is arbitrary.

This is unlike `D-37`/`D-38`, which were purely ADDITIVE and touched no already-accepted gate. **This
diff, once ratified, requires the reviewer to re-open two frozen, green CONTRACTs** — per this prompt's
own rule ("Changing one requires a recorded reason in your `REVIEW-*.md`"), which this document IS that
recorded reason, in advance, for the adjudicator to weigh before ratifying rather than after. Both
gates' own §2a language already reads *"the arms assert membership in the set, never a specific
member"* — i.e., neither gate's PROPERTY depends on which of the three strings appears, only on
presence-vs-absence-vs-empty in the three class/collision configurations each already tests. Concretely:
every assertion of the shape `c.DowngradeReason != ""` becomes `c.CitationWithheld` (the bool itself,
no comparison needed), and every assertion of the shape `!validDowngradeReasons[c.DowngradeReason]`
drops out entirely — a bool has no invalid-member case to guard. **No test's PASS/FAIL outcome changes
for any fixture either gate already exercises; only the field's type and the membership-check lines
change.** This is a mechanical CONTRACT amendment, not a re-derivation of either property — flagged here
so the adjudicator rules on the cost knowingly, not so it reads as larger than it is.

## Options for the adjudicator (this draft recommends option A)

**A — rename AND retype: `downgrade_reason` (string, 3-member closed set) → `citation_withheld` (bool).**
Clean break: the new name cannot be misread as carrying a reason, because "withheld" names the
observable effect (the citation did not reach `measured`) rather than any mechanism. Cost: touches
`cmd/scd/verbs.go`'s `wireClaim` JSON tag, `G-FRC`/`G-PRJ`'s frozen assertions (above), and every
not-yet-landed gate downstream (`G-VCV-w`, `G-PCC-w`, `G-ABSCAP-a/-b/-c`) — but the last three are
already blocked on this reframe regardless of which option is chosen, so this is not an incremental
cost specific to option A.

**B — retype only: keep the field named `downgrade_reason`, change its JSON type to `bool`.** Same
mechanical cost to `G-FRC`/`G-PRJ` as option A (the type change alone forces both edits). Rejected by
this draft as the *inferior* choice, not merely an equal alternative: a boolean field still named
"reason" asserts there is a reason to be read when there is, by this diff's own design, nothing to
read — the same shape `docs/04` #5 names (a name implying behaviour the field does not carry), now
self-inflicted by the rename this diff itself is trying to avoid elsewhere.

**C — keep the string type, collapse the value space to one sentinel (e.g. always `"withheld"` when
present, `omitempty` otherwise).** Avoids a JSON type change for any future consumer that assumed
`string`. Rejected by this draft as strictly worse than A with no offsetting benefit measured: no
consumer exists yet (confirmed above), so there is no compatibility this preserves, and a sentinel
STRING invites exactly the temptation `D-37`/`D-38` each had to resist once already — a future author
"just adding one more sentinel value" the day a seventh mechanism surfaces, which is the entire failure
mode this reframe exists to foreclose. A `bool` has no such slot to extend into.

This draft's recommendation is **A**. The adjudicator may rule B or C instead; either still satisfies
`D-39`'s core mandate (presence, not diagnosis) and this draft's CONTRACT-amendment guidance (§"Not done
here" below) applies unchanged except for the field's name.

## Grounds

- `D-39` (`ops/conductor/DECISIONS-LOG.md`, ruled 2026-10-13, delegated), binds 3–4 — the reframe is
  ordered now, PRESENCE-keyed, covering at minimum frame/projection/adjunct (`D-30`), support (`D-37`),
  class (`D-38`), and absence-cap (`D-39`/`24GROUND-P58`/`G-ABSCAP`); detail left to this draft.
- `D-38` bind 5 and `D-37`'s own "weakly" hedge — the growth-pattern doubt both rulings flagged and
  deferred, now answered structurally (no enum, no slot to extend) rather than by another bound.
- `docs/04-ANTIPATTERNS.md` #5 — a name/shape asserting behaviour (here: a diagnosis) the mechanism does
  not carry. Applied by `D-37` to reject `"contradiction"`, by `D-38` to constrain `"class"`'s own
  disclaimer, generalized by `D-39`, and applied here to the field's STRING-ENUM SHAPE ITSELF, not only
  to individual member names.
- `gates/grounding-frame-class/g_frc_the_frame_is_a_class_not_a_word_list_test.go` §2a /
  `gates/grounding-projection/g_prj_a_projection_is_not_a_citation_test.go` §2a — read directly (not
  assumed) to confirm both gates assert set-membership, never a specific member, which is what makes the
  mechanical re-authoring in "What this costs" above a type/membership-line edit rather than a
  re-derivation of either property.
- `ops/conductor/prepared-diffs/D-30-...md`, `D-37-...md`, `D-38-...md` — superseded by this draft per
  `D-39` bind 3's own instruction; their root-cause analyses (frame/projection/adjunct's own anti-
  confabulation rules; the base support veto; class-token closure) are NOT reversed and remain the
  product-side mechanisms this signal's presence reports on — only the "give each one a wire name"
  application is retired.
- `grep -rn "downgrade_reason\|DowngradeReason\|downgradeReason"` across `*.go`/`*.swift` — run before
  drafting, not assumed: zero Swift/app-side call sites exist today, so no shipped consumer's behaviour
  changes.

---

## The amendment — `docs/07-APP-API.md` §4

Replace (the `downgrade_reason` bullet, as landed by rev 3 / `D-30` bind 3; `D-37`/`D-38`'s HELD
four-and five-member drafts never landed and are superseded, not amended further):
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
With (the field renamed and retyped; the closed set retired in favour of a presence signal):
```
- `citation_withheld` — additive, `omitempty`, `bool`, on each `Claims[]`/`Lines[]` entry (`cmd/scd/
  verbs.go`'s `wireClaim`, alongside `GroundedChildOnly`; REPLACES the rev-3/`D-30` `downgrade_reason`
  string field — no code or gate ever shipped reading a value other than "present with one of
  frame/projection/adjunct" or "absent", and no app-side consumer exists, confirmed by repo-wide grep at
  authoring time). `true` ONLY on a `class=ungrounded` claim that carried an ATTEMPTED citation — model-
  supplied or product-upgrade-attached — which ANY product-side mechanism (`docs/00` §3's anti-
  confabulation guards; the base support veto; class-token closure; the absence cap; or any mechanism
  found after this revision) declined to let stand as `measured`. **The field asserts PRESENCE ONLY —
  that a product-side mechanism acted — and NEVER which mechanism, and never why.** A field, name, or
  value implying a diagnosis (e.g. a per-mechanism name, a reason string, a cause code) is OUT OF SCOPE
  for this signal by design (`docs/04` #5) — a future mechanism found to strip a real, resolved citation
  sets this same bool; it is never filed as a new wire-vocabulary member. **When `true`, `servedOnly`
  (`cmd/scd/verbs.go`) does NOT strip the claim from the served array** — its `text` and the attempted
  `citations` stay visible, `class` stays `ungrounded` (unchanged: the app must not render it as backed).
  A claim the model never attempted to cite at all — B7's own target, `ops/DEPLOY-
  WINDOW-RECORD-2026-09-10.md` — carries `citation_withheld: false` (omitted) and is stripped exactly as
  today; B7's fix is unchanged for that case. `false`/absent on a `class=measured` claim is required,
  exactly as the retired field's "never non-empty when measured" rule required.
```

## Not done here

- No code changes — `api/grounding/support.go`'s `DowngradeReasonFor`, `services/agent/answer.go`'s
  assignment branch, `services/agent/class.go`'s `closeClass`, `cmd/scd/attribute.go`'s absence-cap
  branch, and `cmd/scd/verbs.go`'s `servedOnly`/`wireClaim` are unedited; this is prose for `docs/07-
  APP-API.md`, staged, not applied.
- **`gates/grounding-frame-class/CONTRACT.md` and `gates/grounding-projection/CONTRACT.md` are NOT
  amended by this diff.** Once ratified and applied, the reviewer re-authors both CONTRACTs' §2a and the
  two tests' field/membership-check lines (mechanical, per "The cost this diff is not free of" above) —
  a FROZEN-gate change with this document as the recorded reason, done in the SAME round as the three
  currently-blocked CONTRACTs so the wire is never left in a state where two gates assert the old shape
  and three assert the new one.
- **`gates/grounding-veto-coverage/CONTRACT.md` (`G-VCV-w`), `gates/provenance-class-closure/CONTRACT.md`
  (`G-PCC-w`), and `gates/grounding-absence-cap/CONTRACT.md` (`G-ABSCAP-a/-b/-c`) are NOT amended by this
  diff.** Once ratified and applied, the reviewer re-authors each against `citation_withheld`
  (CONTRACT-first, same pattern `REVIEW-r284` used for `G-PRJ`/`G-FRC` and `D-37`'s own bind for
  `G-VCV`), before the builder wires any of the three.
- **An INTERNAL-only (non-wire) diagnostic retaining the per-mechanism distinction is NOT built or
  specified here.** `api/grounding/support.go`'s `zeroReason` enum already exists, server-internal, and
  this diff does not touch it — nothing here forecloses logging or a future ops-only surface that
  distinguishes "support" from "class" from "absence-cap" for debugging; it forecloses only putting that
  distinction on the `/v1` wire `docs/07` governs. Whether such a surface is worth building is a
  separate, not-yet-filed question.
- The builder's wiring of `citation_withheld` for the three currently-blocked mechanisms, and the
  mechanical edit to `G-FRC`/`G-PRJ`, are not performed here — this is the API text and its rationale
  alone.
- Certifying mutants for any of the five gates this reframe eventually touches are owed at each gate's
  own acceptance, not written here.
