# `gates/roster` — the served roster reflects the installed loadout at COLD BOOT (the frozen contract)

*Reviewer-authored FIRST, frozen against `OPEN-FINDINGS.md` `24ROSTER-P1` and `docs/07-APP-API.md`'s own
`GET /v1/roster` row, before any boot-time fix exists. The endpoint and its handler (`handleRoster`,
`cmd/scd/main.go:1221`) are already built and already gated structurally (it serves `s.loadout`, non-nil,
never `null`); what is missing is the ONE wire that fills `s.loadout` from the operator's installed loadout
before the first request ever arrives.*

## The defect, read from the running code (not assumed from the finding row)

`cmd/scd/main.go:847` — `s.loadout.Store(&router.Manifest{})` — runs unconditionally on every boot, with
the comment *"empty cold roster until a provision/refresh reopens it (Q2)"*. The ONLY writer of
`s.loadout` after that is `provision_refresh_dark.go`'s `handleProvisionRefresh` → `rosterManifestFromLoadout`,
reached exclusively by a `POST /v1/provision/refresh` call.

Separately, `SC_LOADOUT` (read by `compute_prod.go:32` and `verbs_prod.go:36` to build the verb engine
that actually ROUTES asks) is never consulted to populate `s.loadout`. **Both are true at once on the
shipped appliance today:** a box booted with `SC_LOADOUT` pointing at a real, validated, signed loadout
file serves every `/v1/ask` through the model(s) that file names (measured: `verbs_prod.go` calls
`inference.LoadManifest(loadoutPath)` and wires the router from it) — while `GET /v1/roster` serves `[]`
for that exact same box, because nothing at boot ever calls `rosterManifestFromLoadout` (or equivalent) to
fill the DISPLAY copy. This is `docs/04`'s "the system does not know what it is running" shape, applied to
a read surface rather than to routing: the appliance IS running a provisioned roster and SAYS it is running
none.

Q2 ("online store/loadout reopen") is a different property — it lets a `/v1/provision/refresh` call swap
the SERVED roster atomically, without restart, after boot. It is LANDED and does not touch this: Q2 never
claimed to populate `s.loadout` from `SC_LOADOUT` at the FIRST boot, and reading its own text confirms it —
the gap this CONTRACT gates is prior to anything Q2 governs.

## The contract (docs/07-APP-API.md `GET /v1/roster` row, quoted)

> `GET /v1/roster` | L5.4 model roster + origin policy, read-only; L5.7 System's loadout table (P8) |
> `router.Manifest` (the signed loadout) | array of `{name, capability, tier, origin, resident, digest,
> lineage}` from the manifest entries.

"**the signed loadout**" — not "the signed loadout, once a refresh has happened to reopen it." A manifest
that was valid and resident at boot is the signed loadout from the first request onward.

## The frozen assertions

| id | assertion |
|---|---|
| **G-ROST-a** | `scd` started directly (no `run.sh`, no refresh call) with a valid, non-empty `SC_LOADOUT` file serves `GET /v1/roster` as a NON-EMPTY array whose entries' `name`/`capability`/`tier`/`origin`/`resident` match the loadout file's own entries — observed on the FIRST request after the boot address/token files appear, with no provision/refresh call made. |
| **G-ROST-b** (control) | `scd` started with `SC_LOADOUT` UNSET serves `GET /v1/roster` as `[]` (never `null`, never an error) — the honest cold state for a box that was never provisioned. Without this control, a `G-ROST-a` fix that merely hardcodes a non-empty roster regardless of input would pass `-a` vacuously. |
| **G-ROST-c** | the roster populated at boot and the roster populated by a SUBSEQUENT `/v1/provision/refresh` call are both reachable in the same process lifetime: a refresh after a `SC_LOADOUT` boot still atomically swaps to the refreshed file's entries (the boot-time fix does not shadow or disable Q2's existing reopen path). |

## Why `-c` and not just `-a`

`-a` alone is satisfiable by a fix that reads `SC_LOADOUT` ONLY at `main()`'s boot path, storing it once and
never again — which would silently break Q2 if the fix routed the initial population through anything other
than the existing `rosterManifestFromLoadout`/atomic-store seam `provision_refresh_dark.go` already owns.
`-c` is the non-regression half: both halves, always (`PROMPT-REVIEW.md` §4).

## Holes (recorded)

- **This CONTRACT does not gate `digest`/`lineage` on the served row.** `rosterRow` (`main.go`) currently
  carries only `name/capability/tier/origin/resident` — `digest`/`lineage` are a separate, already-named
  finding (`H-L57-1`, `24CONF-P15`-adjacent, `docs/07` §"L5.7 P8"). Gating them here would conflate two
  findings; `G-ROST-a`'s field list is deliberately the subset `handleRoster` already emits today, so a fix
  for THIS finding cannot be credited with closing that one too.
- **Not gated: what happens when `SC_LOADOUT` is set but the file fails `LoadManifest`'s own validation**
  (empty entries, blank tag). `verbs_prod.go`'s existing boot path already `log.Fatalf`s on that — a second,
  independent read for the roster taking a different failure action would be a NEW defect, not this one.
  Left to the builder to reuse the SAME validated manifest/read rather than re-deriving it; not a frozen
  assertion here because it is a construction constraint on the fix, not a new externally observable property
  (same shape as `gates/guard-adapter` `G-GO-adapter-d`).

## Change log

| Date | Change | Reason |
|---|---|---|
| 2026-10-14 | Created. `G-ROST-a/-b/-c`, RED at authoring (no code reads `SC_LOADOUT` into `s.loadout` yet — `G-ROST-a` fails by observation: boots, calls the endpoint, gets `[]`). | `OPEN-FINDINGS` `24ROSTER-P1` (MED), next unblocked item in `ops/conductor/ADDENDUM.md`'s pinned order after `24GUARD-P2`'s ship-blocking properties gated/confirmed (r293). |
