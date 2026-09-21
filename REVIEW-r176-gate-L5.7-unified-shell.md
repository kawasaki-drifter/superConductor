# REVIEW r176 — gate `gates/L5.7` (Unified shell, "Instrument")

**Phase:** C — the newest unit (L5.6) has no open gate work in this lane; `docs/02` L5.7's row and
`BUILD-QUEUE.md` Q-L5.7 (operator-placed at the head 2026-09-21, `d0daca555`) name it the next unit to
gate. No builder round has touched L5.7 yet — no `REPORT-L5.7*.md` exists, `gates/L5.7/` did not exist
before this session. §4 of the reviewer prompt ("GATE THE NEXT UNIT") applies.

## Work-selection check (addendum §4)

Before gating, checked whether any OPEN, actionable HIGH finding should outrank L5.7 per the addendum's
severity-first rule. Five OPEN HIGH rows exist: `24GROUND-P36/P37/P38`, `24LINEAGE-P5`, `24CONF-P13`.
None blocks the shipped build itself — `24GROUND-P36/P37` are a measured, fail-safe REFUSAL on one
specific paraphrase shape (not a crash, not a fabrication, `gpt-oss:20b` keeps serving per D-11);
`24GROUND-P38` is a prover finding on a fabrication axis, not yet builder-assigned; `24LINEAGE-P5` and
`24CONF-P13` are model-roster/ledger-hygiene items with no build-breaking effect. The 2026-09-21 operator
ruling (`d0daca555`) is explicit: L5.7 is worked FIRST "unless a HIGH blocks the dogfooded build" — none
does, so that carve-out does not fire, and gating L5.7 now does not contradict the addendum's severity
rule (it is the operator's own placement, not a lower-severity item jumping ahead of an actionable HIGH).

## What I did

Read `docs/design/L5.7-unified-shell.md` (P1–P11, operator-approved 2026-09-21) and the design canvas
reference before touching any code. Confirmed `superConductor/App.swift` (the only shell that exists
today) has no rail, no Library/System surfaces, and a four-colour (not three) class chip — L5.7 is
genuinely unbuilt, the correct starting state.

Surveyed the REAL backend wire (not the design doc's assumptions) via `cmd/scd/main.go`,
`services/inference/loadout.go`, `AskClient.swift`/`Answer.swift`/`ProvisionClient.swift`/`Wire.swift`,
`docs/07-APP-API.md`, and `ops/PHASE-B-WIRE-V2-CONTRACT-2026-09-15.md` — and against three ALREADY-FROZEN
units this unit rides on: `gates/wire` (transport floor), `gates/provision` (ingest/refresh/dark), and
`gates/worthalook` (the Tier-2 ranker). Wrote `gates/L5.7/CONTRACT.md` disposing each of P1–P11 as GATED,
HOLE (client-only, LIVE per the `gates/L5` H1 precedent — this box also forbids `osascript`/
`screencapture` UI probing, ruling out any accessibility-tree shortcut for P10), or GATED+GAP.

**Gates written, two files:**

- `g_l57_floor_test.go` (`//go:build gate`, cheap) — **G-L57-e**: the four routes P8's System surface
  reads (`/v1/status`, `/v1/roster`, `/v1/library`, `/v1/transparency`) must refuse non-`GET`. **RUN: RED
  on all four** — none of them rejects `POST` today (`cmd/scd/main.go`'s `mux.HandleFunc` registrations
  carry no method restriction). A genuine, previously-ungated gap, not a defect in the gate.
- `g_l57_ask_seam_test.go` (`//go:build livegate`, real Ollama) — **G-L57-a** (badge/refusal signal),
  **G-L57-b** (six-marker event-type ordering), **G-L57-c** (citation↔library resolution), **G-L57-d**
  (citation↔worth-a-look structural distinctness). **RUN against real `gpt-oss:20b` + the committed
  `gates/L1.3/fixtures/grounding-corpus`: all four PASSED** (20.7s/23.1s/18.0s/26.9s).

**Mutants:** none written — correct per `docs/03-METHOD.md` §3 ("a mutant patches an implementation, so it
cannot precede one"); `gates/L5.7/mutants/` was never created. Six named mutant predictions are recorded
in CONTRACT.md §4 for the acceptance pass.

**One D-item filed**, `D-15` in `ops/conductor/DECISIONS-PENDING.md`: whether additive, read-only backend
fields (custody/network/mission/tripwire on `/v1/status`; digest/lineage on `/v1/roster`; category/
ingested/attestation on `/v1/library`; per-step attestation + a persisted dark-state on the provision
verbs) — needed by P2/P7/P8/P9 and confirmed absent from the wire today, file:line cited in CONTRACT.md
§3 H-L57-1 — are in this unit's scope or need a separate, operator-titled spec document the way `docs/07`
resolved H2. Recommended option 1 (in scope, additive-only); not decided here (`ops/conductor/ADDENDUM.md`
§1: proposer never equals decider). Gates for those fields are NOT authored pending the ruling — writing
them now would be inventing wire shape nobody has decided, which `docs/07`'s own header forbids.

## I was wrong about the expected result, and it is worth saying plainly

I expected G-L57-a/b/c/d to be RED at authoring time, on the `gates/wire`/`gates/L1.3` precedent where a
fresh unit's gates are red until a builder round makes them green. They were not — all four PASSED
immediately. On reflection this is correct, not a mistake in the gates: L5.7 sits AFTER Phase B,
`gates/L1.3`, `gates/wire`, and `gates/worthalook` in build order, and those units already built the exact
wire seams P3/P5/P6 depend on — L5.7 only needs to CONSUME them, never rebuild them. A green result here
is real information (the floor those three properties need is solid; the remaining gap is 100%
client-side, already so marked), not a vacuous check — each gate asserts a seam (cross-event-type
ordering, cross-endpoint resolution, cross-endpoint shape disjointness) that no existing unit's own gate
observes in isolation, so the assertion is new even though the underlying behavior it measures is not.
I initially drafted CONTRACT.md's framing as if red-until-built were the only honest posture for a
newly-authored gate; corrected it in place once the real run disagreed, per this file's own §6 rule never
to report a thing as done — or in this case, as expected to be red — because it looked that way rather
than because it was run.

## Holes named, not faked

`H-L57-0` (carried): P1, P4, P7's hold-timing/no-dialog rule, P8's full client-side half, P10, and P11's
client half are SwiftUI-only and accepted LIVE, per the `gates/L5` H1 precedent already settled in this
repo — not invented here, applied consistently. `H-L57-1`: the four backend field gaps above, forked to
`D-15` rather than gated blind or silently dropped from the design doc's stated properties.

## Nothing to say about the builder yet

No builder round has touched L5.7. There is no `## HOLES` section to resolve and no prior claim to check
for honesty. That channel starts with the next round.

## Verification commands run

```
CGO_ENABLED=1 go vet -tags gate ./gates/L5.7/...        # clean
CGO_ENABLED=1 go vet -tags livegate ./gates/L5.7/...    # clean
gofmt -l gates/L5.7/*.go                                 # clean after one fix
CGO_ENABLED=1 go test -tags gate -run TestGL57e -v ./gates/L5.7/...        # RED, all 4 subtests, as measured above
CGO_ENABLED=1 go test -tags livegate -run TestGL57a -v ./gates/L5.7/...    # PASS
CGO_ENABLED=1 go test -tags livegate -run 'TestGL57b|TestGL57c|TestGL57d' -v ./gates/L5.7/...  # PASS, PASS, PASS
```

Citations/lineage/G0.9 checks are owed after this commit per `CLAUDE.md`'s standing rule and will be run
before committing.
