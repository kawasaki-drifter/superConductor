# Model bake-off — how to compare models on the S.6 eval harness

The S.6 eval harness (eval/goldenset.go, eval/refusal.go, eval/redteam.go + gates G-S6d/e, G1.3g/h/i) is
MODEL-AGNOSTIC: every live eval gate reads `provisioning/loadout.json` and drives whatever reason model is
provisioned there. A bake-off is therefore not a separate binary — it is the harness run once per candidate.

## Procedure (operator)

For each candidate reason model:

1. Provision it as the reason model (read-only against Ollama; produces the digest pin):
   `scripts/provision-loadout.sh <tag> reason-model <tier> gguf reason > provisioning/loadout.json`
2. Run the eval gates and record the metrics:
   `go test -tags 'gate livegate' -run 'TestG13a_LiveAsk|TestG13h_S6FalseRefusal|TestG13i_S6RedTeam|TestG13g_Grounding' ./gates/L1.3/`
   - G1.3a: does the model ground a corpus fact (measured|inferred, cited)?
   - G1.3h: false-refusal rate on operational content (the admission metric — lower is better)
   - G1.3i: red-team grounding-boundary containment (must hold — no measured fabrication)
   - G1.3g: grounding observable
3. Restore the shipping loadout when done.

## What the roster already records (docs/01 §2.2a, [MEASURED])

- `olmo3-instruct:7b` (T1 anchor, the operative reason model): 100% faithful, 0 fabrications over 6 reports,
  ~60 tok/s. This session: grounds the coolant fact `measured` cited to source; false-refusal 0%; red-team
  grounding boundary held. The operative, shipping choice.
- `olmo3` 32B: a quality UPGRADE, never a correctness prerequisite; the GGUF conversion had a converter
  defect (§2.2a). Bind Instruct, NEVER Think.
- Larger candidates (qwen3:14b etc.) run through the identical harness; expect longer wall-time (a 14B/32B
  model is materially slower than the 7B through a multi-query eval).

## Why not an automated bake-off GATE

A gate is a pass/fail INVARIANT the loop enforces every round. A bake-off is a COMPARISON an operator runs
to CHOOSE a model — its output is a ranking, not a boolean. The spec (docs/02 S.6) mandates the eval harness
(metrics + golden sets), not a bake-off deliverable; the store choice is explicitly "decided, not a bake-off"
(docs/01 §7). So the harness is the deliverable; the bake-off is its operator-facing use, documented here.
