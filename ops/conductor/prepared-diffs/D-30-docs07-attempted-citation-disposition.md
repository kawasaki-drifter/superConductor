# Prepared: `docs/07-APP-API.md` §4 amendment — a served-wire disposition for a frame/projection-downgraded, citation-attempting claim (D-30)

> **APPLIED 2026-10-12** to `docs/07-APP-API.md` (rev 3) on the operator's word in chat, 18:08 ("apply the inventory route and D-30 diffs"), as written. The text below is kept as the record of what was staged.

> Staged, not applied. Operator word lands this, same channel D-15/D-20/D-23/R3-4 already used.

`docs/07-APP-API.md` is not one of the four constitution docs mechanically denied to every conductor role
(00/01/02/03/04), but its own §4 header rule — "the reviewer and builder are forbidden from inventing the
product API" — routes this through the same prepared-diff channel D-15 established, per D-30's bind 3
(`ops/conductor/DECISIONS-LOG.md`, ruled 2026-10-12, delegated). It does not touch `docs/07-APP-API.md`.

## What this is, and is not

**Is:** the minimal, additive wire change D-30 bind 3 names: a claim that carried an attempted citation
(model-supplied or product-upgrade-attached) and was downgraded by a frame/projection/adjunct rule
(`24GROUND-P14`/`P15`/`P16`; `gates/grounding-projection`, `gates/grounding-frame-class`) keeps its TEXT
visible on the served wire — restoring `G-PRJ-w`, `G-PRJ-a` (`24CONF-P35`), and `G-FRC-w`'s frozen
CONTRACT §2 requirement ("downgrade, never delete, never refuse... the witness must still reach the
operator AS TEXT") without reopening B7's `servedOnly` fix (`cmd/scd/verbs.go:267-289`,
`ops/DEPLOY-WINDOW-RECORD-2026-09-10.md`) for the case B7 actually targets — a claim the model never
attempted to cite at all.

**Is not:** a fifth member of the closed `class` set (`measured | inferred | computed | ungrounded`, §4).
`class` stays exactly those four values, unedited — this is a second, additive field alongside it,
narrower in scope than X8's `unverified` span state (`gates/L3.8/CONTRACT.md` §2, `services/agent/
explain.go`'s `SpanUnverified`) because it marks a REASON a claim was downgraded, not a state a span
renders in, and it operates on the base `Claims[]`/`Lines[]` array rather than L3.8's `summary`/`body`
spans. It is also not a claim that the field NAME below is the only correct one — flagged as a judgment
call, same discipline D-15's row 4 used for `/v1/status`.

## Grounds

- D-30 (`ops/conductor/DECISIONS-LOG.md`, ruled 2026-10-12, delegated), bind 3: "a disposition, distinct
  from the closed `measured | inferred | computed | ungrounded` class set, for exactly one narrow case...
  mirroring X8's own `unverified` span state by shape, not by requiring the two to share a literal field."
- `24CONF-P34`/`24CONF-P35` (`OPEN-FINDINGS.md`) — the three live-RED gates this restores:
  `gates/grounding-projection`'s `G-PRJ-w`/`G-PRJ-a`, `gates/grounding-frame-class`'s `G-FRC-w`.
- `gates/grounding-projection/CONTRACT.md` §2 / `gates/grounding-frame-class/CONTRACT.md` §2 (FROZEN,
  unedited by this diff or by D-30's bind 2) — the anti-refusal floor this restores.
- `cmd/scd/verbs.go:267-289` (`servedOnly`) and its doc comment — the B7 fix this diff does NOT reopen
  (D-30 bind 5).
- `gates/L3.8/CONTRACT.md` §1-§2 X8 (`services/agent/explain.go`'s `SpanUnverified`) — the shape precedent
  D-30 names, for a claim that resolves a citation but is declined by the entailer. This diff's case is
  narrower: a frame/projection/adjunct rule, not an entailer decline, and the field lands on `Claims[]`/
  `Lines[]` (§4), not on L3.8's spans (additive alongside it — `gates/L3.8/CONTRACT.md:330` is itself
  still owed its own, separate, not-yet-ready prepared diff).
- `cmd/scd/verbs.go:163-176` (`wireClaim`) — `GroundedChildOnly` is the existing precedent for an
  additive, `omitempty` per-claim provenance field of exactly this shape.

---

## The amendment — `docs/07-APP-API.md` §4

Replace (the `class ∈ ...` bullet):
```
- `class` ∈ `measured` | `inferred` | `computed` | `ungrounded` — the **closed set**; the server rejects
  its own attempt to emit anything else (`envelope.New` refuses an unknown/zero Class). The app renders
  the class; it must not collapse `measured` and `inferred` into "sourced".
```
With (the four-member set is UNCHANGED; one sentence names the new additive field below it):
```
- `class` ∈ `measured` | `inferred` | `computed` | `ungrounded` — the **closed set**; the server rejects
  its own attempt to emit anything else (`envelope.New` refuses an unknown/zero Class). The app renders
  the class; it must not collapse `measured` and `inferred` into "sourced". A `class=ungrounded` claim MAY
  additionally carry `downgrade_reason` (below) — this does not add a fifth class.
```

Insert (new bullet, immediately after the `citation_stores` bullet and before "This is the anti-laundering
guarantee..."):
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

## Not done here

- No code changes — `cmd/scd/verbs.go`'s `wireClaim`/`servedOnly` and `api/grounding/support.go`'s
  frame/projection/adjunct rules are unedited; this is prose for `docs/07-APP-API.md`, staged, not
  applied.
- No `gates/grounding-projection`/`gates/grounding-frame-class` gate is amended against this field yet —
  §4's own header forbids gating a shape nobody has committed. Once this lands, re-authoring `G-PRJ-w`/
  `G-PRJ-a`/`G-FRC-w`'s assertions to read `downgrade_reason` (rather than requiring the witness's text to
  appear in a `class=measured`-only array) is the next reviewer step, followed by the builder wiring
  `servedOnly` and the three rule call sites to set the field, then the mutant pass re-run over all three
  gates.
- `gates/L3.8/CONTRACT.md:330`'s own still-owed `docs/07` wire-shape diff for `summary`/`body`/
  `unverified` is NOT folded into this one, despite D-30's bind 3 naming that as an option — the two are
  independently stageable and L3.8's own diff is not yet ready (its HOLE is still open); folding them
  would make this diff wait on that one's readiness for no benefit to the three gates this closes.
- `OPEN-FINDINGS.md`'s `24CONF-P34`/`24CONF-P35` rows already record this diff as the blocking channel
  (set by D-30's own ruling, prior round) — no further row edit needed here.
