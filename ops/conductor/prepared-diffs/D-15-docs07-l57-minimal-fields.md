# Prepared: `docs/07-APP-API.md` §3 amendment — the minimal field set `gates/L5.7` H-L57-1 named

> **APPLIED 2026-10-11 (operator word), AMENDED: rows 1–3 as prepared; row 4 decided as a new token-requiring `GET /v1/posture`, neither offered `/v1/status` shape. See `docs/07-APP-API.md` §8 rev 2. This file is now history.**

`docs/07-APP-API.md` is not one of the four constitution docs mechanically denied to every conductor role
(00/01/02/03/04), but D-15 (`ops/conductor/DECISIONS-LOG.md`, ruled 2026-09-21) routes this through the
same channel docs/07 itself used to resolve H2, under its own header rule — **"the reviewer and builder
are forbidden from inventing the product API"** — so this stages a diff for the operator to apply rather
than editing the live file. It does not touch `docs/07-APP-API.md`.

## What this is, and is not

**Is:** the exact, minimal field set `gates/L5.7/CONTRACT.md` H-L57-1 measured as missing, named field by
field, against the property that needs each one (P2/P7/P8/P9, `docs/design/L5.7-unified-shell.md`). Every
field is additive and read-only — none touches a VERB's grounding/routing/provisioning decision, per D-15's
binding.

**Is not:** a claim that any particular JSON nesting is the only correct one. Two of the four rows below
are unambiguously additive (new keys beside existing ones, old parsers unaffected). `/v1/status` is not —
seeing that residual shape decision through is exactly why this stays a proposal, not a diff already
applied; it is flagged below rather than picked silently.

## Grounds

- `gates/L5.7/CONTRACT.md` §3 H-L57-1 (2026-09-21) — the exact field measurement, cited file:line against
  `cmd/scd/main.go` / `services/inference/loadout.go` at authoring time.
- D-15 (`ops/conductor/DECISIONS-LOG.md`) — ruled these fields out of `gates/L5.7`'s own scope, and named
  this channel and this exact field list as the reviewer's next step, "no urgency ... beyond ordinary
  queue order."
- `docs/07-APP-API.md` §3 already names the precedent for exactly this kind of growth: `/v1/library`'s
  `source`/`last_refreshed` are documented as **not yet buildable** because they "require a
  document-level read-model that provisioning stamps at ingest (Phase 4)" — `category`/`ingested`/
  `attestation` below are the same kind of stamp, not a new category of change to the document.

---

## Row 1 — `/v1/roster`: `digest`, `lineage` (P8). Unambiguously additive.

Backs P8's loadout table. Both values **already exist** on the signed loadout file
(`services/inference/loadout.go:202-214`) — this is exposing an already-attested value, not computing a
new one. New keys on an existing per-row object; a client reading only `{name, capability, tier, origin,
resident}` is unaffected.

Replace (line 102):
```
| `GET /v1/roster` | L5.4 model roster + origin policy, **read-only** | `router.Manifest` (the signed loadout) | array of `{name, capability, tier, origin, resident}` from the manifest entries. **No field override** — read-only by contract (`docs/02` §D-L5). |
```
With:
```
| `GET /v1/roster` | L5.4 model roster + origin policy, **read-only**; L5.7 System's loadout table (P8) | `router.Manifest` (the signed loadout) | array of `{name, capability, tier, origin, resident, digest, lineage}` from the manifest entries. **`digest`/`lineage` (L5.7 P8, `24CONF-P15`-adjacent)** surface values ALREADY PRESENT on the signed loadout file (`services/inference/loadout.go`) — not a new computation, an exposure of an already-attested value. **No field override** — read-only by contract (`docs/02` §D-L5). |
```

## Row 2 — `/v1/library`: `category`, `ingested`, `attestation` (P7). Additive; needs provisioning to stamp.

Same Phase-4 shape docs/07 §3 already anticipates for `source`/`last_refreshed` — not a new kind of debt,
the same one under three more names. Until provisioning stamps these at ingest, they are absent (`""`/
`null`), exactly as `source`/`last_refreshed` are today; no gate is authored against a value provisioning
does not yet produce.

Replace (line 103):
```
| `GET /v1/library` | L5.3 Library | `services/knowledge` corpus/store (`store.Open`) + the appliance's own pre-built self-knowledge store, both read | array of onboard docs. **`provenance` is sourceable now** (chunk-level, `corpus_chunk`); `source` and **`last_refreshed`** (`docs/02` §D-L5) require a document-level read-model that **provisioning stamps at ingest (Phase 4)** — the store has no `last_refreshed` today. Phase 1 serves the onboard list + `provenance`; the fuller shape completes with provisioning. Read-only. Each row also carries **`store`**: `"mission"` (the operator's provisioned corpus) or `"appliance"` (the appliance's own shipped documentation, `docs/00` §6) — the two are never merged unlabeled. |
```
With:
```
| `GET /v1/library` | L5.3 Library; L5.7 Library table (P7) | `services/knowledge` corpus/store (`store.Open`) + the appliance's own pre-built self-knowledge store, both read | array of onboard docs. **`provenance` is sourceable now** (chunk-level, `corpus_chunk`); `source`, `last_refreshed`, **`category`, `ingested`, and `attestation`** (`docs/02` §D-L5; L5.7 P7, `gates/L5.7` H-L57-1) ALL require the SAME document-level read-model that **provisioning stamps at ingest (Phase 4)** — the store has none of the five today. Phase 1 serves the onboard list + `provenance`; the fuller shape (all five) completes with provisioning, together, not field-by-field. Read-only. Each row also carries **`store`**: `"mission"` (the operator's provisioned corpus) or `"appliance"` (the appliance's own shipped documentation, `docs/00` §6) — the two are never merged unlabeled. |
```

## Row 3 — Provision verbs: per-step `attestation` (P9). Additive to each response object.

`/v1/provision/ingest` (`{ingested, staging}`) and `/v1/provision/refresh` (`{refreshed}`) each gain one
more key, `attestation` — a string naming what was verified for that step (e.g. the ingest pipeline's own
canary/staging integrity check, already run internally per `cmd/scd/provision_ingest.go`'s staging-promote
path — this NAMES that internal check on the wire, it does not add a new one). Existing consumers reading
`ingested`/`staging`/`refreshed` are unaffected.

Replace (§3, "Provision (POST)" paragraph, line 148-153 substance — the endpoint LIST is prose, not a
table; amend the paragraph, not a row):
```
`POST /v1/provision/ingest`, `POST /v1/provision/refresh`, `POST /v1/provision/dark`. These **mutate**,
require the §2 token, and are only meaningful while briefly online. Substance is backed by `ingestion/`
(Python `uv`, provisioning-time, outside the self-heal path, `docs/05` §2). The ingest/refresh pipeline
is a **new build unit with its own reviewer-authored gate** (provenance stamped at ingest, loadout
refresh atomicity, the "go dark" transition) — in scope, tracked alongside the wiring work. `dark` is the
unambiguous return-to-resting-state transition (`docs/02` §D-L5).
```
With (adds one sentence naming the response-shape growth; the rest is unchanged):
```
`POST /v1/provision/ingest`, `POST /v1/provision/refresh`, `POST /v1/provision/dark`. These **mutate**,
require the §2 token, and are only meaningful while briefly online. Substance is backed by `ingestion/`
(Python `uv`, provisioning-time, outside the self-heal path, `docs/05` §2). The ingest/refresh pipeline
is a **new build unit with its own reviewer-authored gate** (provenance stamped at ingest, loadout
refresh atomicity, the "go dark" transition) — in scope, tracked alongside the wiring work. `dark` is the
unambiguous return-to-resting-state transition (`docs/02` §D-L5). **`ingest`'s `{ingested, staging}` and
`refresh`'s `{refreshed}` each gain one additive key, `attestation` (string) — L5.7 P9's per-step
attestation (`gates/L5.7` H-L57-1), naming the pipeline's own already-run staging/canary integrity check
on the wire rather than adding a new one.**
```

## Row 4 — `/v1/status`: custody, network/dark, mission id (P2, and P9's "post-dark Dark everywhere"
readback). NOT unambiguously additive — flagged, not decided, here.

Today `/v1/status` is a **flat** JSON object, `capability-name → state string`. P2 wants three more
signals visible on every surface (custody, network/dark, mission id) and P9 wants a way to read back
"are we dark" AFTER the fact — the same `network` value serves both, so this is one addition, not two.

Two honest shapes, both named so the operator picks rather than either lane guessing:

1. **Flat, reserved-key** — add `"_custody"`, `"_network"`, `"_mission_id"` as extra keys in the SAME
   map `capability.Registry.Status()` already returns. Additive in the narrow sense (old parsers reading
   specific capability keys are unaffected) but relies on no real capability ever being named one of
   those three strings — an assumption, not a guarantee, and the prefix is a hand-rolled collision
   avoidance rather than a structural one.
2. **Wrapped** — `{"capabilities": {<name>: <state>}, "custody": ..., "network": ..., "mission_id": ...}`.
   Structurally clean, no collision risk, but **NOT backward compatible**: `gates/wire`'s G-WIRE floor and
   any client reading the top level as capability→state directly (confirmed present in
   `superConductor/Wire.swift`-family code) would need to change in the SAME commit as the server, and
   `gates/wire`'s own frozen gates would need a reviewer-recorded reason to touch (`gates/README.md`'s
   freeze rule) — a bigger, coordinated change than the other three rows.

**Recommendation: option 1**, on the same "additive, minimal, nothing else moves" grounds D-15 ruled for
the unit as a whole — but this is a real judgment call over a currently-unauthenticated, currently-frozen
route (`gates/wire` G-L5a), so it is named rather than picked silently. Not applied as a diff here; the
operator's word on which shape (or neither, yet) is the missing step before a builder round can touch
`/v1/status` at all.

## Not done here

- No code changes — this is prose for `docs/07-APP-API.md`, staged, not applied.
- No `gates/L5.7` gate is authored against any of these four rows — `docs/07`'s own header forbids gating
  a shape nobody has committed yet; that is next, once this diff (or the operator's own amendment) lands.
- `OPEN-FINDINGS.md` row filed alongside this (see the H-L57-1 row) per D-15's binding, so this need does
  not silently vanish once L5.7's other properties go green.
