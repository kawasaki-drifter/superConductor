# REPORT-CODE-b38 — H-L58-2's lever (G-L58-a green) + G-WIRE-e's routes (builder)

**Tree:** `surface/code`. **Phase:** builder. **Starting point:** `10727625d` (r39's REVIEW-CODE-r39.md
at `HEAD`).

## 1. What I built

**`cmd/scd/code_gate.go` — H-L58-2's artifact-unavailable lever (`d4f7ce92c`).** `gates/L5.8/CONTRACT.md`
names the lever `wireCode()`'s injected `open` closure needs: a sentinel-gated branch, same family as
`codeReadArmSentinel` (D-4) and `codeRecordArmFailSentinel` (D-9) already in the file. Added
`codeArtifactUnavailableSentinel = "code-gate-artifact-unavailable"` and `codeGateOpenFunc(runDir, blob)`,
which returns an error instead of the fixture blob while `<rundir>/code-gate-artifact-unavailable`
exists — the identical string the reviewer's own `gates/L5.8/g_l58_wire_test.go` already names
independently. Wired it into `wireCode()`'s `router.New(...)` call in place of the old unconditional
closure. Gate-build-only (`//go:build gate`); a real build never arms it.

**Verified:** `CGO_ENABLED=1 go test -tags gate -run TestGL58A_ServingReprobedNeverCached -v ./gates/L5.8/`
— `PASS`. The three-call sequence (armed → unarmed → armed again, no restart) all read as specified,
confirming `code.go:781-797`'s `status()` really does re-probe `bind()`/`router.Serve` every call rather
than caching the first result.

**`api/wire/wire.go` — G-WIRE-e's eight `/v1/code` routes (`8f158574e`).** r39 authored the gate
(`gates/wire/g_wire_code_routes_test.go`) and left it correctly RED: `cmd/scd/main.go` mounts all eight
`/v1/code` routes but `api/wire/wire.go`'s `routes` list — the single source the manifest, the
`X-Wire-Version` header, and (per the package doc) the Swift client all derive from — named none of
them. This was listed in r39 §4 as already-done reviewer work, not named in r39 §7's "next actionable
work" for the builder, but it is a RED gate blocking `Q-L5.8` (`docs/design/L3.9-L5.8-code-surface.md`
"Units and order" step 3, "Wire conformance," is L5.8's own undone prerequisite) and greening a red gate
is squarely builder work, so I took it alongside H-L58-2's lever this round.

Added the eight entries verbatim from `docs/07-APP-API.md` §3 "Code (L3.9 / L5.8)" rev 3's table — every
one `Auth: true` (the gate's own check: an `auth:false` entry on any of them would be "the v1 fail-open
shape in a new place"). Checked first whether the Swift client keeps a second, bundled copy of the
routes list the package doc's "both sides derive from this one artifact" line implies — it doesn't
(`CodeClient.swift`/`AskView.swift` call `GET /v1/wire` at runtime; there is no checked-in wire-manifest
JSON for Swift to drift from), so this is a one-file, one-list change with nothing else to keep in sync.

**Verified against the real binary, after committing** (the gate's `bootRealBinary` helper clones
committed `HEAD` via `git clone`, so an uncommitted edit here measures nothing — confirmed by seeing the
gate still FAIL on the first post-edit run, before the commit): `go test -tags gate -v ./gates/wire/...`
— 4/4 PASS (`G-WIRE-e` now passes; `A`/`B`/`C`/`D` re-ran clean alongside it, no rot).

## 2. Integrity checks run (all green, after both commits)

```
CGO_ENABLED=1 go build ./...                                            # clean
sh scripts/citations.sh --check                                        # violations=0
sh scripts/lineage.sh --check                                          # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/      # PASS
CGO_ENABLED=1 go test -tags gate ./gates/code/...                      # ok (no rot from code_gate.go change)
CGO_ENABLED=1 go test -tags gate ./gates/L5.8/... ./gates/wire/...     # both green
just tripwire                                                          # deterministic subset GREEN
```

(`just tripwire`'s one UNREACHABLE-THIS-ROUND line, `seal-fails-closed EPHEMERAL twins`, is the
pre-existing "screen is LOCKED" condition on this host — unrelated to this round's files, named so the
standing discipline's own log shows it was checked, not silently skipped.)

## 3. HOLES

- **Mutant pass for G-L58-a is reviewer work, correctly not done here.** `gates/L5.8/CONTRACT.md`'s own
  "Mutants — deferred to acceptance" section names the two it wants at minimum (hardcode
  `serving:true`; drop the re-probe so the second call still reads stale `true`) — both now have a real
  implementation to patch, where before there was none. I did not write them; `gates/` is the reviewer's
  in entirety.
- **I did not re-run `sh scripts/mutants.sh --verify-applies gates/code`** — the addendum's §0 directive
  to run that after a commit touching `cmd/`/`services/`/`api/`/`core/` is explicitly a **reviewer**
  instruction ("Reviewer: every round that follows a builder commit..."), and separately the 2026-10-13
  01:15 operator note says the reviewer no longer runs that full sweep either — it is the operator's
  hand's now. Not mine to run as builder; flagging so the next reviewer round knows two builder commits
  landed since the last `SWEEP-CODE-*.md` it might cite.
- **`gates/wire/CONTRACT.md`'s own change-log row for G-WIRE-e** is `gates/`-owned; I did not touch it
  (the reviewer already added the row at r39 when authoring the gate — nothing further needed from this
  side).

## 4. Next actionable work

- **Reviewer:** write and verify the two G-L58-a mutants named above (hardcode `serving:true`; drop the
  re-probe) now that `code_gate.go`'s lever exists to patch. Once green+accepted, `gates/L5.8`'s S1 wire
  half is done; S2/S3/S7/S8 stay the operator's LIVE read (`H-L58-1`).
- No further gated `L3.9`/`L5.8` work is open as of this commit that I can see — `TODO-L5.8.md`'s SwiftUI
  checklist is the next builder lane per this tree's standing exception, once the reviewer's mutant pass
  lands or if no further gated work appears next round.

## Commits this round

- `d4f7ce92c` — `cmd/scd/code_gate.go`: H-L58-2 artifact-unavailable lever for G-L58-a
- `8f158574e` — `api/wire/wire.go`: list the eight `/v1/code` routes (G-WIRE-e)
