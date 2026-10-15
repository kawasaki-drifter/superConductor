# 24SERVE-P1 / 24SERVE-P2 — model-server starvation: invisible to the appliance, unrecoverable from the lifeboat

Observed on the operator's Mac, 2026-10-14 (BST), by the operator's session hand. The installed appliance is
`/Applications/superConductor.app` at `7da49d359`; the development instance was `40f8e4fc1`.

## What happened

- ~07:11 a `conductor-code` codeeval run (pids 7545 / 20703, `/tmp/codeeval-clone-xsq2qhhw/scd`) loaded
  `gemma4:26b` into the shared `ollama serve` (pid 875, `/Applications/Ollama.app`, up 2d 17h) with a 262,144-token
  context. `ollama ps` reported it `Stopping...` from then on; its `expires_at` was 07:11:17 and it was still
  resident at 09:07.
- 08:20 the dev instance was asked the 24THREAD-P2 pair ("Tell me about the SA80 rifle." → "Is there a plan to
  replace it?"). Retrieval completed at 08:19:55 (`funnel-instrument … fused=128`); the generation request to
  `gpt-oss:20b` was still outstanding at 09:07 — 47 minutes, no answer, no error.
- 09:07 a direct probe: `curl --max-time 40 localhost:11434/api/generate -d '{"model":"gpt-oss:20b","prompt":"Say OK",
  "options":{"num_predict":3}}'` timed out at 40 s with no bytes.
- The installed appliance (`scd` pid 31473) shares that Ollama. Any question asked of it in this window would have
  spun indefinitely. Nothing in `target.log`, `superd`'s health loop, or the shell says why.

## Why Recovery cannot fix it

`superConductorRecovery/Recovery.swift`: the lifeboat's one wired action is Restart =
`launchctl kickstart -k gui/<uid>/com.superconductor.superd`. That restarts OUR supervisor and its `scd`; Ollama is
not ours — it is `/Applications/Ollama.app`'s own `ollama serve`, outside the appliance's launchd agents
(`packaging/launchagents/` has only `superd` and `recovery`). A kicked `scd` reconnects to the same wedged server.
Repair is a stub ("needs a working router to diagnose"); Zeroize is the irreversible act.

`superd`'s loop (`cmd/superd/main.go`, `core/heal`, `supervisor.Classify`) classifies what `probe.json` / the
target report; neither `scd` nor `superd` probes the model server, so "the model server is not responding" is not
a Class the heal loop can hold, and the shell shows a spinner.

## Operator's decision (chat, 2026-10-14 09:16)

Offered three options at 09:11: (1) detect and say so; (2) Recovery gains a "Restart model server" action, which
means the lifeboat owning Ollama's lifecycle; (3) the appliance serves its models from its OWN Ollama instance /
port so a foreign job cannot starve it. Operator: **"Can I have options 2 and 3?"** — read as: build both; (1) is
subsumed (a lever needs a verdict to act on). The reading is the session hand's and his to overrule in one line.

## What the rows ask for

- `24SERVE-P2` (do first — removes the cause): `scd` and `superd` reach the model server at an appliance-owned
  endpoint. Design the gate around: a third LaunchAgent `com.superconductor.ollama` (committed, path-agnostic like
  superd's) running the bundled/pinned `ollama serve` with `OLLAMA_HOST=127.0.0.1:<appliance port>`,
  `OLLAMA_MODELS=<appliance model store>` (the store `scd` already hash-verifies — `model store root` boot line),
  `OLLAMA_KEEP_ALIVE=-1` (docs/05 §4 already asks for this), `OLLAMA_MAX_LOADED_MODELS` sized to the roster;
  `defaultOllamaEndpoint` (`cmd/scd/endpoint.go`) moves to that port; dev/gates keep `SC_OLLAMA_ENDPOINT`.
  Open question for the adjudicator: the air-gapped box bundles Ollama (docs/02 L1.3 "GGUF via Ollama") — on the
  operator's dev Mac the second instance must coexist with `/Applications/Ollama.app` on 11434 (different port,
  separate model dir, or shared read-only store).
- `24SERVE-P1` (the verdict + the lever): `scd` probes the model server on a budget (`/api/ps` + a 1-token
  generate under a timeout) and surfaces `model_server: unresponsive` on `/v1/posture` and in `probe.json`, so
  `supervisor.Classify` can hold the Class and the shell shows words, not a spinner. Recovery gains a fourth
  hold-to-confirm action "Restart model server" = `launchctl kickstart -k gui/<uid>/com.superconductor.ollama`
  (only meaningful once P2 exists — the lifeboat must never kill a process it does not own, which is exactly what
  it would have done to the operator's codeeval run today). Honest limits: a restart drops any in-flight answer;
  the UI says so; it is NOT a health event for hysteresis (same rule as Restart, docs/02 L5.6).

## docs/00 touch

Both widen the lifeboat's authority and the appliance's process inventory; the decision row for docs/00 §6 is
staged at `ops/conductor/prepared-diffs/SERVE-docs00-owned-model-server.md` for the operator to apply.
