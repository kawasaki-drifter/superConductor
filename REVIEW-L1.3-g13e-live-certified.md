# REVIEW — L1.3 g13e certified LIVE + frontier re-verified by execution

HEAD `2e7ba33`. **This pass adds no gate and no mutant** — they exist, are frozen, and every OPEN finding was
already actioned gate-side by earlier rounds. What it adds is **mechanical evidence the two HIGH-finding fixes
actually bite**, run from scratch on hardware, not asserted. The protocol's one non-negotiable is that the
reviewer's word is not the pass — so I executed the passes that prior rounds only claimed.

## Phase

Not A/B/C — no unaccepted unit, `--apply-all` passes, no next unit is buildable (every deliverable in
`docs/02` is gated and green). The builder's `REPORT-frontier-dry-post-21F1.md` says the frontier is dry; I did
not take that on trust. I re-ran the tree.

## What I executed (verbatim)

- `go build ./...` — **clean** (exit 0).
- `go test -tags gate -p 1 ./gates/...` — **only `antipattern` (A03) RED**: 12 seams (`grounding.Validate`,
  `grounding.CanCiteAs`, `prompts.Names`, `updater.NewSlotManager`, `agent.NewTool`, `agent.Rank`,
  `guard.Screen/Spotlight/Unspotlight`, `operator.NewShell`, `plugin.Load/NewManifest`). The intended
  governance-precedes-consumer ledger. `gates/wire` green under `-p 1` (the documented daemon-under-parallel
  flake did not appear serially).
- `sh scripts/mutants.sh --apply-all gates/verbs-substance` — **all 8 RED**, including
  `gvsub-e-crossprompt-stamp` (the 21-F3 tightening) and `gvsub-e-hardcode-version`.
- `sh scripts/mutants.sh --apply-live gates/L1.3` — **all 4 RED**:
  ```
  g13b-neuter-digest.sh:      RED  (TestG13b_SwapOnRealModelRefused)          [livegate]
  g13c-refuse-all.sh:         RED  (TestG13a…|TestG13c_GenuineModelServes)    [livegate]
  g13d-engine-branch.sh:      RED  (TestG13d_EngineIsNotAControl)             [gate]
  g13e-engine-keys-verify.sh: RED  (TestG13e_MlxLabelledSwapStillRefused)     [livegate]
  ```
  Ollama + `provisioning/loadout.json` both present, so this ran on real serving, not deferred.

## Why this is new evidence, not a re-run

`REVIEW-L1.3-livemutants-verified.md` (HEAD `0cb2278`) manually bit **g13b/g13c/g13d** — but that was **before
`g13e` existed** (g13e was authored for 23-F1 at `dcc3011`/`84adb96`, later) **and before `scripts/mutants.sh`
was fixed**. That review even records the runner reporting livegate mutants as false-VACUOUS
(`-tags gate` compiles zero livegate tests ⇒ `go test` exits 0 ⇒ misread as vacuous). So today's pass is:

1. the **first mechanical `--apply-live` certification of `g13e`** — the load-bearing effect gate that discharges
   HIGH finding **23-F1**. It reds because the mlx-labelled swap is refused on the artefact's bytes, immune to
   how the loadout spells the engine. 23-F1's fix is now backed by a bite, not a recommendation.
2. the **first proof the fixed runner reds livegate mutants correctly** (all three livegate mutants RED, no
   false-VACUOUS). The runner-cache/livegate infrastructure defect is closed by observation.

## OPEN findings — every row accounted for (Status is Dave's, untouched)

- **21-F1** (HIGH) — routed by `REVIEW-21F1-superd-ships.md`. Mechanical premise ("`superd` doesn't ship")
  CONFIRMED, conclusion WRONG: `cmd/superd` is the docs/01 §5.1 / docs/05 §4 launchd-`KeepAlive` supervisor, so
  A03 discharging the self-heal seams against it is sound. Residual (no committed `.plist`; `run.sh`
  single-binary) is a LIVE launcher / L0.1 lane — un-gateable here. Nothing further for the reviewer.
- **21-F3** (MED) — G-VSUB-e tightened to the SERVED prompt version; mutant `gvsub-e-crossprompt-stamp` added.
  **Re-certified RED this pass.** Done gate-side.
- **21-F4** (LOW) — `operator.NewShell` is an intended A03-RED ledger entry; discharges when a production
  recovery-path caller appears. Ledger, not gate work.
- **23-F1** (HIGH) — regex `G1.3d` supplemented by effect gate **G1.3e** (source-regex kept as a cheap adjunct;
  the load-bearing defence is now the effect gate, curing "the defence rests on source text").
  **Certified RED live this pass.** Done.
- **23-F2** (MED) — legitimately deferred: empty corpus ⇒ honest `ungrounded`; the grounding effect is not
  exercisable until Phase-4 ingest exists. Gating it now would assert green over an unbuilt path — theatre.
- **23-F4** (LOW) — `G1.3b`/`G1.3e` share `assertDigestRefusal` (503 + §2.3 digest-caused signature). Done.

## Where the builder / prior rounds were right

- The builder's frontier-dry call holds under execution — no deterministic gated unit is unbuilt; the only RED
  is the intended A03 ledger.
- The 21-F3 and 23-F1 gate moves both pushed from token-observation toward effect-observation (served-prompt
  provenance; engine-label invariance). That is the correct direction and I have no objection to either.

## My own limits, named

This pass authored nothing. It is not a "looks good" report — its content is the two mechanical mutant passes
above, one of them the first live certification of a HIGH-finding fix. But it did not add a gate or a mutant,
because none is compelled: no OPEN finding names an un-authored deterministic gate, and no next unit is
buildable. The frontier is dry. It stays dry until a new lane is frozen (Ollama binding / mlx serving path /
Phase-4 ingest / Phase-7 topology) or a LIVE lane (launchd topology, L0.6 thermal, L2.3 SE) is opened.

**Stop.** No gate authored; no unit accepted that wasn't already; two HIGH-finding fixes mechanically
re-certified (one live, first time).
