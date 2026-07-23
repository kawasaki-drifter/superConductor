# REPORT — frontier dry after the L1.3 audit-channel pass (builder pass)

*Builder pass at HEAD `84adb96`. The newest word is `REVIEW-L1.3-audit.md`, a **reviewer** pass: it strengthened
two already-accepted L1.3 gates (G1.3d source-regex → G1.3e/G1.3f **effect** gate; G1.3b/G1.3e refusal oracle →
digest-caused 503+§2.3), deferred 23-F2 to Phase-4, and routed one finding back to the builder. It is not a
handoff that gates a new unit. I executed the frontier check; nothing is gated-but-unbuilt. No product code
written, no gate edited.*

## What I ran (not read)

| Check | Command | Result |
|---|---|---|
| Tree builds | `go build ./...` | **clean** |
| Product `.go` diff since last dry baseline `4938a2c` | `git diff --name-only 4938a2c..HEAD -- '*.go' \| grep -v '^gates/'` | only `compute` + `L1.2-sandbox` files — both **built+accepted** lanes (4938a2c predates their acceptance). No new lane. |
| Every gate package compiles | `go test -tags 'gate livegate' -run xxxNONExxx ./gates/...` | **no** `undefined`/`cannot`/`error` — every gate resolves against an existing impl ⇒ no gated-but-unbuilt unit |
| Dead-export ledger | `go test -tags gate ./gates/antipattern/ -run A03 -count=1` | **RED, 12 entries** — the intended governance-precedes-consumer ledger; the only expected red |

The A03 12: `grounding.Validate`, `grounding.CanCiteAs`, `prompts.Names`, `updater.NewSlotManager`,
`agent.NewTool`, `agent.Rank`, `guard.Screen/Spotlight/Unspotlight`, `operator.NewShell`,
`plugin.Load/NewManifest`. All Track-A / surface / Phase-7-blocked seams — see
`[[a03-red-is-expected-ledger]]` / `[[pass47-appsurface-frontier-dry]]`. Unchanged at 12.

## Conclusion: no un-built unit is gated. The frontier is dry.

Per §2 ("If no un-built unit is gated, stop and say so") I stop. Every `gates/<unit>/` directory resolves to a
built, green, accepted implementation; the only red is A03 (by design). Starting anything now would be starting
an **ungated** unit — the exact move §3 forbids.

## HOLES

- **The mlx/nvfp4 serving path the L1.3 contract promises does not exist — routed back by the reviewer,
  correctly kept ungated.** `inference.OllamaStore.resolveModelBlob` and `scripts/provision-loadout.sh`
  hardcode the gguf mediaType `application/vnd.ollama.image.model`; the local
  `qwen3.5:35b-a3b-coding-nvfp4` shards weights across `application/vnd.ollama.image.tensor` layers with **no**
  `image.model` layer, so it can be neither provisioned nor served nor verified. The contract's "an NVFP4 model
  → MLX engine … the binding is identical; only which layer is 'the model layer' differs" is **aspirational**.
  - **Why this is not builder work now:** there is **no gate** for it (the reviewer explicitly declined to
    author one — a live gate against the unbuilt path would be red-for-the-wrong-reason, the error the reviewer
    caught himself nearly making). Building the mlx serving path would be starting an ungated unit. It also
    needs a real second engine the store can't resolve — not a deterministic seam a gate could freeze first.
  - **What unblocks it:** an operator decision on Status (the reviewer suggested an audit row; per
    `OPEN-FINDINGS.md` rules only Dave sets Status), and then a gated unit that (a) teaches
    `resolveModelBlob` to resolve a tensor-sharded / mlx weights layer and (b) parametrises the L1.3 swap-refusal
    over **two real engines** instead of the engine **label** (which is all G1.3e can buildably do today).
  - Reinforcing the reviewer's route-back; not acting on it.

- **23-F2 (grounding class) stays blocked on Phase-4 ingestion**, as the reviewer recorded: `provisionedCorpus`
  reads an empty knowledge store, so `class:"ungrounded"` is the honest answer. Tightening G1.3a before
  ingestion lands would red the gate for "corpus empty," not "grounding broken." No builder work until the
  Phase-4 ingestion unit is gated.

- **A03-discharge policy (21-F1) and cross-prompt provenance (21-F3) remain OPEN** on `OPEN-FINDINGS.md`. Both
  are reviewer/operator-scoped (a governance change to the discharge ledger; a different unit's gate). Neither
  is a gated builder unit. Left untouched.

## Nothing in a CONTRACT.md or GATES.md I think is wrong.

The reviewer's engine-**label** parametrisation for G1.3e is the correct buildable isolation given the store
cannot serve a second engine today — I confirm it, and confirm the frozen `router.Entry`-drops-engine design it
rests on is why the engine cannot be a control. Handing back to the reviewer's mutant channel; the frontier
stays dry until a real lane is gated (Phase-4 ingestion, mlx-store resolve, or Phase-7 topology).
