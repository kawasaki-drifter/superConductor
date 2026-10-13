# Prepared: `docs/07-APP-API.md` §3 amendment — `/v1/ask`/`/v1/report` gain an additive `liveness` SSE event

`docs/07-APP-API.md` is not one of the four constitution docs mechanically denied to every conductor
role (00/01/02/03/04), but its own header rule — *"the reviewer and builder are forbidden from inventing
the product API"* — routes a shape change through this channel rather than a direct edit, the same
precedent `D-15`/`R3-4`/`L3.7` already used. This stages the diff; it does not touch
`docs/07-APP-API.md`.

## What this is

The wire half of `R3-5` part (a) (`OPEN-FINDINGS.md`): the SSE stream carries no signal while a stage is
in flight, so an operator watching a slow ask sees nothing move for as long as drafting or attribution
takes — measured on the glass at 37–97 seconds of silence (`ops/DEPLOY-WINDOW-RECORD-2026-10-11.md`).
This adds ONE new SSE event, additive and backward-compatible: a client that does not recognise
`event: liveness` ignores it exactly as it already ignores any unknown event name.

## Grounds

- `gates/ask-liveness/CONTRACT.md` §1 (authored this session) freezes the observable wire surface this
  diff describes — this diff is that CONTRACT's own wire row, not a new invention.
- `cmd/scd/verbs.go`'s existing `wireStage` doc-comment states the invariant this event extends rather
  than weakens: *"never draft/think content — safe to emit as soon as that stage completes."* The
  `liveness` event's payload is the empty object by construction — there is no field to leak into.

## Row — `POST /v1/ask` / `POST /v1/report`: the SSE stream gains one additive event, `liveness`

Append to `docs/07-APP-API.md` §3, immediately after the existing `/v1/ask` response bullet (the one
ending *"…only the terminal `result` envelope is the answer of record."*, currently lines 117–128):

```
  **Liveness (R3-5(a), additive):** while any stage (drafting, attribution, or a future composition step)
  is in flight longer than a bounded interval, the stream additionally carries `event: liveness` with the
  literal payload `{}` — no field, ever, so the marker is structurally incapable of carrying draft
  content, a claim, or a citation. A client that does not recognise this event name is unaffected
  byte-for-byte; one that does may use its arrival to show "still working" rather than render nothing.
  `/v1/report` carries the identical event under the identical rule — both verbs share one SSE encoder
  (`cmd/scd/verbs.go`'s `sseWriter`).
```

## What this does not decide

- **Not the heartbeat interval or the "in flight" threshold.** `gates/ask-liveness/CONTRACT.md` §3
  freezes a 5-second max-gap bound for ITS OWN gate (chosen to make the gate's scripted-fixture delay
  exercise genuine periodicity, not production tuning); the production interval is the builder's
  implementation choice, bounded only by the gate's observable assertion.
- **Not `/v1/compute`'s own event sequence.** `R3-5` was measured on `/v1/ask`; `/v1/compute`'s sandbox-
  execution path is untouched by this diff and `gates/ask-liveness` does not exercise it.
- **No code changes** — this is prose for `docs/07-APP-API.md`, staged, not applied.
- `gates/ask-liveness/CONTRACT.md` is authored and gates G-LIVE-a against the CURRENT (pre-diff) wire;
  `docs/07`'s own practice (`D-15`, `R3-4`, `L3.7`) is that a gate may exist before its own wire-spec row
  is formally applied, provided the CONTRACT states the field shape itself (§1 of this unit's CONTRACT
  does) — same as `gates/ask-dispatch` existed before any dispatcher did.
