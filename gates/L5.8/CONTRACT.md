# `gates/L5.8` — the Code surface's wire half: the frozen contract

*Written by the reviewer against `docs/design/L3.9-L5.8-code-surface.md` (S1–S8), `docs/07-APP-API.md`
"Code (L3.9 / L5.8)", `gates/code/CONTRACT.md` (C1–C13's wiring, frozen and ACCEPTED — the full sweep
`ops/conductor/SWEEP-CODE-20261013-1401.md` names 51/51 RED), and `gates/wire/CONTRACT.md` (G-WIRE-e,
this round's own manifest-conformance amendment). `24CODE-P3` is CLOSED (`OPEN-FINDINGS.md`,
round r39): this unit's own prerequisite ("`Q-L5.8`'s wire-half exam... does not start until (1)–(5)
are green and mutant-accepted") is satisfied.*

L5.8's acceptance is the operator's LIVE read of the SwiftUI surface (S1–S8), per its own spec — a Go
exam cannot run SwiftUI (`gates/L5` H1). **This unit gates only the WIRE DATA the surface renders from**:
every S-property that is actually a claim about what `GET /v1/code` (or a route it depends on) reports,
checked against the real binary, so a SwiftUI control is never built atop a lie.

---

## Scope — what this unit does NOT re-prove

`gates/code`'s C1–C13 amendments already discharge most of S1–S8's wire-observable half, by direct
citation rather than re-measurement here (re-gating an already-accepted property would be exactly the
"second floor" `gates/wire/CONTRACT.md`'s own header warns against):

| S-property | Wire fact it needs | Already gated by |
|---|---|---|
| S1 (rail drawn only when serving) | `workspace`/`session` are `null` before registration, non-null after | `G-CODEh` |
| S4 (class badge, refs chips) | `refs[]` carries real `path`/`line_start`/`line_end`/`digest`, never canned | `G-CODEu` |
| S5 (change-set panel, apply/discard/revert) | stale refusal, partial-selection apply, byte equality, id-binding | `G-CODEk`, `G-CODEy`, `G-CODEj` |
| S6 (checks panel) | `checks[].check_id` carries the id actually run | `G-CODEu` |
| (apply as its own capability) | `/v1/status` registers and reports `apply` truthfully | `G-CODEn` |
| (file pane, mirror vs workspace) | `side=mirror` shows the edit, `side=workspace` does not, traversal refused | `G-CODEj` |

**Wire conformance** (the manifest naming all eight `/v1/code` routes) is `gates/wire`'s own amendment
this round (`G-WIRE-e`) — not re-gated here, per `gates/code/CONTRACT.md`'s own scope note making this
the explicitly separate unit (`docs/design` "Units and order," step 3).

**Not gated here, named rather than silently assumed:** S2's workspace-bar text, S3's event-wording,
S7's "no terminal," and S8's token/contrast/one-window rules are rendering, not wire — `gates/L5` H1
applies to each; they are the operator's LIVE read, same as every other L5 surface.

## What IS new here: `serving` has never been observed, in either state

`GET /v1/code`'s `serving` field is S1's entire gating condition ("the rail entry is drawn only when
`GET /v1/code` reports the verb serving... otherwise the entry is ABSENT, not disabled") — the one
wire fact the whole rail decision rests on. **No gate anywhere reads it.** `grep -n "\.Serving\b"
gates/code/*_test.go` has no hit; every `gates/code` subtest runs under a fixture composition
(`cmd/scd/code_gate.go`'s `wireCode()`) where the router's `open`/`available` functions are
unconditional closures over a fixed in-memory blob — `serving` can only ever come back `true` there,
by construction, so it has never been RED and never been exercised false.

`cmd/scd/code.go:781-797` (`codeEngine.status`) is explicit about why this matters: `serving`/`model`
are **re-probed through the same `bind()` every task call makes, by design** — "the GET route must not
report `serving:true` from a stale memory of a past bind that may since have failed" (24LOADOUT-P6/
AA-1, `services/router.Router.Serve`'s own doc: "EVERY Serve, NEVER CACHED... a fact about somebody
else's process"). A claim with this much prose behind it and no gate observing either of its two
values is exactly `docs/04`'s "a property asserted, not measured" shape, one level up from where every
`gates/code` amendment this tree has filed already drew that same line for a sibling property.

- **G-L58-a (new).** `GET /v1/code` reports `serving:true` with a non-empty `model` when the bound
  artefact verifies; **while a new gate-build-only lever is armed, it reports `serving:false` and
  `model:""`, on the VERY NEXT call, no restart** — then reverts to `serving:true` the call after the
  lever is disarmed. The three states in one process lifetime are what proves re-probe rather than a
  cached flag: a `serving` that only ever flips at boot would still pass a single before/after check.
  **GATE:** armed → unarmed → armed again, three consecutive `GET /v1/code` calls, asserted in order.

### The lever this gate needs — `cmd/scd/code_gate.go`'s to add (builder work; gate-build-only)

`wireCode()`'s injected `open` closure (`code_gate.go:338-341`) is unconditional today: `func(string)
(io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(blob)), nil }`. The reviewer specifies, and
does not build, the lever: while `<rundir>/code-gate-artifact-unavailable` exists, that closure (or the
`available` closure alongside it) must return an error instead of the blob, so `router.Serve` fails
exactly the way an `ollama pull`-swapped or unmounted artefact fails in production (`services/router.go`
"refusing to serve unverified"); absent the sentinel, unchanged. Same family as `codeReadArmSentinel`
(D-4) and `codeRecordArmFailSentinel` (D-9) already in that file — one more sentinel-gated branch in a
gate-only composition a real build never reaches (`H-code-f`'s own restriction applies identically).

---

## The gate

| Gate | Observes | Named defect it reproduces |
|---|---|---|
| **G-L58-a** | `GET /v1/code`'s `serving`/`model` fields track the artefact's REAL, current bind state across three consecutive calls with no restart — never a cached `true` | S1's entire rail-entry decision made against a status read that lies about the one field it is gated on; `docs/04`'s "asserted, not measured," one level up from where `G-CODEh`/`G-CODEn`/`G-CODEo` already drew this line for `workspace`/`apply`/`session` |

---

## Mutants

`mutants/g-l58-a-hardcode-serving-true.sh/.gate` — hardcodes `serving: true`/non-empty `model` on the
failure path of `status()`, regardless of the lever. `mutants/g-l58-a-drop-the-reprobe.sh/.gate` — adds
a package-level cache to `status()` so the first `e.bind(ctx)` result is reused on every later call
instead of re-probed, the specific "cached, not re-probed" shape this gate exists for. Both verified
RED via `sh scripts/mutants.sh --apply gates/L5.8/mutants/<name>.sh` at acceptance (round r40) —
results recorded in `REVIEW-CODE-r40.md`.

---

## Holes (recorded)

- **H-L58-1 — S2/S3/S7/S8 are rendering, not wire; LIVE-accepted, same as every other L5 surface's
  non-wire half (`gates/L5` H1).** Not closable from `gates/`.
- **H-L58-2 — the lever this contract specifies does not exist yet.** G-L58-a is correctly RED for
  that reason alone today; it is not yet known whether `open` or `available` is the right closure to
  gate (either produces the same observable failure through `router.Serve`), left to the builder's
  implementation choice since the gate observes the HTTP effect, not which closure fired.

## Change log

*Created 2026-10-13 (reviewer round r39, `surface/code`). `24CODE-P3` CLOSED same round; this is the
first `gates/L5.8` unit, authored per `BUILD-QUEUE.md` Q-L5.8's own order ("the reviewer gates the wire
half in Go... after `24CODE-P3` (1) to (5)").*

| Date | Change | Reason |
|---|---|---|
| 2026-10-13 | **Created. Added G-L58-a** (`serving` re-probed, never cached) and its required lever, named as `H-L58-2`. Verified RED against the real `gate`-tagged binary (no lever exists, so the armed call still reports `serving:true`). | `docs/design/L3.9-L5.8-code-surface.md` S1; `cmd/scd/code.go:781-797`'s own "must not report stale" comment, never until now gated. |
| 2026-10-13 | **Builder landed `H-L58-2`'s lever (`d4f7ce92c`), G-L58-a green. Added its two named mutants** (hardcode `serving:true`; drop the re-probe via a package-level cache). | `gates/README.md`: mutants cannot precede an implementation; one now exists. |
