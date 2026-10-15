# `gates/model-server-isolation` — the appliance answers from its OWN Ollama instance: the frozen contract

*Reviewer-authored FIRST, frozen before any implementation exists. `24SERVE-P2` (OPEN-FINDINGS.md, HIGH
for dogfood, OPERATOR-DECIDED 2026-10-14 09:16 "Can I have options 2 and 3?"; evidence
`ops/24SERVE-P1-model-server-starvation-evidence/README.md`). Confirmed RED by construction: no
`packaging/launchagents/com.superconductor.ollama.plist` exists (`ls packaging/launchagents/` returns only
`com.superconductor.superd.plist` and `com.superconductor.recovery.plist`), and
`cmd/scd/endpoint.go:11`'s `defaultOllamaEndpoint` is still `http://127.0.0.1:11434/v1` — the shared host
default the finding is about.*

## 0. The finding, in its own words

> Measured 2026-10-14 07:11–09:07: a foreign `gemma4:26b` 262k-context job on the host's shared
> `ollama serve` left generation wedged for ~2 h; the installed appliance shares that server, so every
> answer in the window would spin forever with no word why.
>
> **What the row asks for (do before `24SERVE-P1`):** `scd` and `superd` reach the model server at an
> appliance-owned endpoint — a third LaunchAgent `com.superconductor.ollama` running the bundled/pinned
> `ollama serve` with `OLLAMA_HOST=127.0.0.1:<appliance port>`, `OLLAMA_MODELS=<appliance model store>`,
> `OLLAMA_KEEP_ALIVE=-1`, `OLLAMA_MAX_LOADED_MODELS` sized to the roster; `defaultOllamaEndpoint` moves to
> that port; dev/gates keep `SC_OLLAMA_ENDPOINT`.
>
> **Gate by mechanism (the row's own words):** agent registered and kept alive; scd boots against it and
> refuses the host port; a wedge on 11434 does not touch an appliance answer.

## 1. The frozen number this unit pins

**The appliance's own loopback port is `41434`** (chosen here, by the reviewer, exactly as `docs/06` §3
requires a frozen signature before the builder exists to disagree with it — no prior pin exists anywhere
in `docs/` or the tree: `docs/05-REPO.md:109` pins only the agent's dynamically-chosen app port, and a
repo-wide grep for `41434` and for any other fixed-port constant for Ollama found nothing). It is NOT
`11434` (the Ollama/host-shared default the finding is about) and it collides with nothing found in this
repository. **`G-MSI-plist` and `G-MSI-endpoint` are both pinned to this one number — they must never be
allowed to drift to two different frozen values**, which is exactly the two-unlinked-knobs shape
`cmd/scd/endpoint.go`'s own header comment (`24SPILL-P14`) already names as the failure mode this appliance
keeps paying for.

## 2. The frozen assertions

| id | assertion |
|---|---|
| **G-MSI-endpoint** | With `SC_OLLAMA_ENDPOINT` and `OLLAMA_HOST` **both absent** from the daemon's environment — the ordinary field boot, no override of any kind — the shipped (non-`gate`-tag) `scd` binary's engine-endpoint resolution, driven through the real, token-gated `POST /v1/provision/ingest` route exactly as `gates/remote-host`'s `G-RH-f`/`G-RH-h` already drive it, reaches a listener bound at `127.0.0.1:41434` and reaches it there specifically — never a listener bound at `127.0.0.1:11434`, the old default. **Control (clause 0/a, `G-RH-f`'s own discipline):** with `SC_OLLAMA_ENDPOINT` explicitly pinned at a fresh fake host, the pipeline runs end to end exactly as `G-RH-f`'s control already proves — this is the harness-sanity check, not the finding; without it, a run that reaches neither listener would read as a pass. |
| **G-MSI-plist** | The committed `packaging/launchagents/com.superconductor.ollama.plist` exists, parses as a valid property list, and: `Label` == `com.superconductor.ollama`; `KeepAlive` == `true`; `RunAtLoad` == `true`; `ProcessType` == `Interactive` — the same four keys `com.superconductor.superd.plist` and `com.superconductor.recovery.plist` already carry, same values, same family. `EnvironmentVariables` is present and contains: `OLLAMA_HOST` == `127.0.0.1:41434` (the exact value `G-MSI-endpoint` measures — not a second spelling of it); `OLLAMA_KEEP_ALIVE` == `-1`; `OLLAMA_MAX_LOADED_MODELS` present and parses as a positive integer (no fixed roster count exists anywhere in `docs/` to pin a specific one against — presence and well-formedness is what this gate can honestly demand). |

## 3. Why `G-MSI-endpoint` does not need to touch port `11434` at all, and why that is not a weaker gate

The obvious-looking design binds a decoy listener at `127.0.0.1:11434` and asserts it is never reached.
**That design is refused here, deliberately.** This repository's own evidence file for this finding records
`/Applications/Ollama.app` as a real, currently-running process on the box these gates run on, holding real
port `11434` — binding it from a gate would either fail to bind (a developer running Ollama.app, which is
exactly this box) or, worse, succeed on a clean CI box and give a false sense that the decoy's silence was
informative. **The decoy is unnecessary**: `G-MSI-endpoint`'s finding arm strips `OLLAMA_HOST` and
`SC_OLLAMA_ENDPOINT` from the daemon's environment (so the shipped binary's OWN default resolution runs,
unassisted), and asserts the listener at the FROZEN NEW address — and only that one — receives the ingest
call. A regression that still resolves to `11434`, or to anything else, makes this assertion fail on its
own: the one listener this gate controls and is allowed to touch never receives the call, because the
daemon sent it somewhere this gate did not bind. Observing the fixture that is supposed to be reached is
strictly more informative than observing the absence of a thing this gate does not own — the absence of a
hit here already IS the finding, whichever host actually received it or whether anything did.

## 4. Holes (recorded, not gated here)

- **Live `launchctl`/`SMAppService` registration and keep-alive of `com.superconductor.ollama`** is not
  gated by this unit — no Go test can drive `SMAppService` (the same bound `gates/posture`'s own
  `custody=="se"` hole already states for Secure-Enclave custody). A LIVE confirmation that the agent
  registers, survives a kill, and is actually reachable at `127.0.0.1:41434` on a real signed bundle is an
  operator-run acceptance step, same shape as every other SE/launchd-dependent property in this codebase.
- **`OLLAMA_MODELS`, the appliance model store path, is install-location-specific** — like `superd`'s own
  `SUPERD_RUN_DIR` (`superConductor/Anchors.swift:65`, `setLaunchdEnv`, NOT the static plist), it is
  injected into the launchd user-domain environment at registration time, not hardcoded in the committed
  plist. This unit does not require an `OLLAMA_MODELS` key in the committed `.plist` file and does not gate
  the Swift-side injection; a future unit gating `Anchors.swift`'s registration path, if one is written,
  owns that half.
- **Coexistence with `/Applications/Ollama.app` on the operator's own dev Mac** (port/model-dir conflict) —
  named as an open adjudicator question in the evidence file itself, not resolved here. `G-MSI-endpoint`'s
  own method (§3) is unaffected by whatever that ruling turns out to be, because it never touches `11434`.
- **`OLLAMA_MAX_LOADED_MODELS`'s correct SIZE relative to the real roster** is not gated — no fixed roster
  count exists in `docs/` to check it against (confirmed by search); only presence/well-formedness is
  gated. A future unit may tighten this once a roster-size invariant is itself specified somewhere.
- **`cmd/superd` reaching the model server** (the row's "scd and superd reach the model server") — this
  unit gates `scd`'s own resolution only. `superd`'s own health probe of the model server is `24SERVE-P1`'s
  territory (the verdict + the lever), explicitly ordered AFTER this unit by the finding's own text ("do
  before P1").

## 5. Change log

| Date | Change | Reason |
|---|---|---|
| 2026-10-14 | Created. `G-MSI-endpoint`/`G-MSI-plist`, RED at authoring (no plist file; `defaultOllamaEndpoint` still `11434`). Port `41434` pinned. | `24SERVE-P2`, operator-decided 2026-10-14, "do before P1"; next unblocked item per `ops/conductor/ADDENDUM.md`'s ranking (ranks after `24THREAD-P1`/`L3.7`, now fully accepted, and does not displace `24GROUND-P53`) — arc slot 2, "keep the builder fed" (only one RED/builder-actionable unit existed: `gates/grounding-frame-clause-boundary` FCB-5/FCB-6). |
