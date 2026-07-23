# REPORT — frontier DRY (builder pass), post-21F1 routing

HEAD `55b9631`. **No unit built — none was buildable.** Every gated deterministic unit is built, green, and
accepted; the only RED is the intended A03 ledger. This is a builder confirmation, not a handoff acted on: the
newest `REVIEW-21F1-superd-ships.md` is a reviewer routing pass that adds no gate and names no next unit.

## What I executed (not remembered — re-run from scratch)

- `go build ./...` — **clean.**
- `go test -tags gate -p 1 ./gates/...` — **only A03 RED** (12 seams, the intended governance-precedes-consumer
  ledger). All other gate packages green, incl. L1.3 (G1.3e effect gate), verbs-substance (G-VSUB-e tightened),
  L1.2 (G1.2i), compute.
- `go test -tags gate ./gates/wire/` — green in isolation. **Under the default parallel `-p`, `gates/wire`
  (`TestGWireD_ReadShapesDecode`) flakes RED** — the documented daemon-under-parallel flake. Serial (`-p 1`) is
  clean. Not a real red; not gate work.
- `scripts/mutants.sh --verify-coverage` — every gate dir has a recorded mutant.

## Why the frontier is dry

- **Product `*.go` diffs since `4938a2c`** = `api/prompts`, `cmd/scd/compute*`, `cmd/scd/main.go`,
  `services/sandbox` — all the **already-accepted** compute / L1.2-sandbox / verbs-prompt work. No new
  unbuilt gated unit.
- **Reviewer passes since my last report** (`137b0d1`) introduced no build work:
  - round 2 (`e648835`): 21-F3 — reviewer tightened `G-VSUB-e` to the *served* prompt version + added mutant
    `gvsub-e-crossprompt-stamp`. Gate-side only.
  - round 3 (`55b9631`): only `REVIEW-21F1-superd-ships.md` — pure routing, no gate/code change.
- **Every `OPEN` finding is reviewer-owned or A03-ledger — none compels a builder build:**
  - 21-F1 (HIGH): reviewer **routed** it — premise ("`superd` doesn't ship") is contradicted by docs/01 §5.1 /
    docs/05 §4; `cmd/superd` is the launchd-`KeepAlive` supervisor. A03 discharging the self-heal seams against
    it is **sound**; changing A03 to assert deployment-reachability = static-proxy-for-LIVE-fact failure mode.
    Residual (no committed launchd `.plist`; `run.sh` single-binary) is a **LIVE launcher / L0.1** lane —
    un-gateable here, same class as L0.6 thermal / L2.3 SE. Operator/LIVE, not builder.
  - 21-F3 (MED): reviewer tightened the gate (round 2). Done gate-side.
  - 21-F4 (LOW): `operator.NewShell` is an intended A03-RED entry; discharges when a production recovery-path
    caller appears. Ledger, not build.
  - 23-F1 (HIGH): reviewer replaced source-regex `G1.3d` with **effect gate G1.3e** (engine-label invariance);
    green at HEAD. Done gate-side.
  - 23-F2 (MED): legitimately **deferred** — empty corpus ⇒ honest `ungrounded`; grounding effect not
    exercisable until Phase-4 ingest is built.
  - 23-F4 (LOW): reviewer gave `G1.3b` a 503 + §2.3 digest-caused oracle. Done gate-side.

## A03 = 12 (unchanged, the only RED)

`grounding.Validate`, `grounding.CanCiteAs`, `prompts.Names`, `updater.NewSlotManager`, `agent.NewTool`,
`agent.Rank`, `guard.Screen`, `guard.Spotlight`, `guard.Unspotlight`, `operator.NewShell`, `plugin.Load`,
`plugin.NewManifest`. Each is a Track-A / app-surface / recovery-shell seam whose production caller does not
yet exist; the ledger is intended to stay RED until it does.

## HOLES

No new ones. The standing gaps are all **LIVE / un-gateable in this harness**, already logged, and belong to the
operator or a hardware lane — not a deterministic gate a builder can author:

- **launchd `.plist` + four-process topology** (21-F1 residual): nothing today actually launches `cmd/superd`;
  `run.sh` models a single `cmd/scd`. LIVE launcher / L0.1.
- **mlx serving path** (from the L1.3 audit): the store carries a `gguf`-only mediaType; the mlx engine label
  is dropped at `LoadManifest`. Ungated / aspirational — routed back previously.
- **Phase-4 ingest** unbuilt ⇒ 23-F2's grounding effect not yet exercisable.
- L0.6 thermal, L2.3 SE key-attestation / real zero-scan — hardware LIVE lanes.

## Nothing in `GATES.md`/`CONTRACT.md` I think is wrong

The 21-F3 tightening and the 23-F1 regex→effect swap both moved gates from token-observation toward
effect-observation — the right direction. No objection.

**Stop.** No deterministic gated unit is unbuilt. The frontier stays dry until a new gate is frozen (a real lane:
Ollama binding / mlx serving / Phase-4 ingest / Phase-7 topology) or a LIVE lane is opened.
