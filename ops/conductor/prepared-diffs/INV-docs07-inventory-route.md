# Prepared: `docs/07-APP-API.md` §3 — a row for `GET /v1/inventory` (24INV-P1)

> **APPLIED 2026-10-12** to `docs/07-APP-API.md` (rev 3) on the operator's word in chat, 18:08 ("apply the inventory route and D-30 diffs"), as written. The text below is kept as the record of what was staged.

> Staged, not applied. Operator word lands this, same channel D-15/D-20/D-23/R3-4/D-30 used.
> Written by the operator's session hand, 2026-10-12. It does not touch `docs/07-APP-API.md`.

## What this is

The route was built on the operator's direct request of 2026-10-12 08:06 ("In the system surface, can I get
a list of the loaded models and their provenance and the versions of any open source tools like Ollama?")
and is on main (`da9895e7e` server, `50c39b6dc` shell), ungated (`OPEN-FINDINGS.md` `24INV-P1`). `docs/07`
§3's table has no row for it. This is that row, describing the shape as built — so the document and the
binary agree, and the reviewer has a contract sentence to gate against.

## The edit

In `docs/07-APP-API.md` §3, "Reads (GET)", after the `GET /v1/posture` row, add:

```
| `GET /v1/inventory` | L5.4 System: the models in use and their provenance; component versions | the loadout the verbs route by (`inference.LoadManifest` + the challenger seam as `wireVerbs` applies it), the boot record of the entail/rerank activations, the ONE artefact binding's read-only questions to the engine (`services/inference/engine_identity.go`), and versions compiled into `scd` or readable as names in the pinned Docling tree | JSON object `{loadout, models, tools}`. `loadout` is `"loaded"` \| `"none"` \| `"unreadable"`. `models` is an array of `{role, name, runtime, tier, origin, license, digest, digest_source, pinned_by, state}`; `tools` is an array of `{name, version, kind, source}` with `kind` one of `"runtime"` \| `"go-module"` \| `"python-package"`. **A value nothing on the appliance records is the empty string — never a guess, never general knowledge of what a file probably is.** `digest_source` is `"loadout"` \| `"environment"` \| `"boot"` \| `"engine"` \| `""`; `pinned_by` is `"loadout"` \| `"environment"` \| `"none"` \| `"built in"`; `state` is the closed set `verified` \| `mismatch` \| `not confirmed` \| `held by engine` \| `active` \| `inactive` \| `checked at ingest`. Host-chosen text reaches this response only as a version-shaped token or a 64-hex digest. GET only; token required. Read-only: nothing on this route changes the appliance. |
```

And in §8 (change log), one line:

```
- 2026-10-12 — `GET /v1/inventory` added to §3 (operator request; built by the session hand, gated after the fact — `24INV-P1`).
```

## Judgment calls flagged

- The route NAME (`inventory`) and the field names are as built, not the only correct ones.
- `/v1/roster` is left as it is. The inventory overlaps it (both list loadout entries); whether the roster
  should be retired in its favour, or the roster's `digest`/`lineage` fields (rev 2) should simply be
  filled from the same source, is the operator's call. `24ROSTER-P1` stays open either way.
- `lineage` is NOT on this route: no served source for it exists (`MBOM-ATTESTATION.md` is a ledger in the
  repository, not a file the appliance reads).
