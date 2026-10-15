# Prepared: `docs/07-APP-API.md` §3 amendment — `GET /v1/posture` gains an additive `model_server` field

`docs/07-APP-API.md` is not one of the four constitution docs mechanically denied to every conductor
role (00/01/02/03/04), but its own header rule — *"the reviewer and builder are forbidden from inventing
the product API"* — routes a shape change through this channel rather than a direct edit, the same
precedent `D-15`/`R3-4`/`L3.7`/`R3-5` already used. This stages the diff; it does not touch
`docs/07-APP-API.md`.

## What this is

The wire half of `24SERVE-P1`'s verdict (`OPEN-FINDINGS.md`, HIGH for dogfood): measured 2026-10-14
07:11–09:07, a foreign job on the host's shared Ollama left generation wedged for ~2h with no word why
on the glass — `/v1/posture` could not say "the model server itself is unresponsive" because nothing on
the appliance probes it directly. This adds ONE new field to the existing `GET /v1/posture` response,
additive and backward-compatible: a client that does not read `model_server` is unaffected.

## Grounds

- `gates/posture/CONTRACT.md`'s 2026-10-14 amendment (authored this session) freezes the observable wire
  surface this diff describes — this diff is that amendment's own wire row, not a new invention.
- `gates/L0/CONTRACT.md`'s L0.2a amendment (same session) freezes the companion classification half
  (`core/supervisor.Signal.ModelServerDown` / `Class.ModelServerUnresponsive`) that a future unit wires
  into the heal loop; this field is the human/operator-visible half of the same verdict.

## Row — `GET /v1/posture`: the response gains one additive field, `model_server`

Amend `docs/07-APP-API.md` §3's `GET /v1/posture` row (currently line 104) from:

```
JSON object `{custody, network, mission_id}` — three strings.
```

to:

```
JSON object `{custody, network, mission_id, model_server}` — four strings.
```

And append, immediately after the existing sentence ending *"Read-only; re-presents, decides nothing
(D-15)."*:

```
  **Model server (24SERVE-P1, additive):** `model_server` is `"ok"` \| `"unresponsive"` — the result of a
  budgeted direct probe of the appliance's configured model server (`GET {root}/api/ps` AND
  `POST {root}/api/generate`, both within `SC_MODEL_SERVER_PROBE_BUDGET`, default 5s; `root` is
  `applianceEndpoint()` with its trailing `/v1` stripped — the one endpoint resolution `24SPILL-P14`
  established, never a second knob). Reflects the MOST RECENT probe, not a boot-time-only value. This is
  the verdict half of `24SERVE-P1`; the remediation half (a Recovery lifeboat lever restarting the
  appliance's OWN model-server agent) is separate, SwiftUI, Track B work and depends on `24SERVE-P2`.
```

## What this does not decide

- **Does not change `custody`, `network`, or `mission_id`'s existing shape or vocabulary** — strictly
  additive, matching the convention `R3-5`'s `liveness` event and `L3.7`'s `thread` field already set for
  this appliance's wire.
- **Does not specify which model the `/api/generate` half of the probe names** — no fixed roster model
  exists anywhere in `docs/` to pin against (`gates/posture/CONTRACT.md`'s amendment names this as a
  recorded hole).
- **Does not wire this probe's result into `probe.json` / the heal loop** — `gates/L0/CONTRACT.md`'s
  L0.2a amendment gates the classification logic in isolation and names the `probe.json` wiring as a
  separate, un-gated hole (no production writer of `probe.json` exists yet for any field).
- **Does not build or gate the Recovery lifeboat lever** — SwiftUI, Track B, depends on `24SERVE-P2`.

## Apply

Operator applies directly to `docs/07-APP-API.md` (mechanically denied to every conductor role; staged
here per the ADDENDUM's reserved-set rule for instructions/constitution-adjacent docs). Until applied,
`gates/posture/CONTRACT.md`'s amendment section states the field shape itself, which is sufficient for
the gate to exist and run (same precedent as every prior staged-but-unapplied `docs/07` row).
