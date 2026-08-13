# REPORT — 24PROV-P7 / G-POT (the appliance owns its interpreter)

**Unit:** `gates/provision-owns-its-interpreter` (G-POT), gated RED-by-run at HEAD by REVIEW r108.
**Built:** the finding's **P2** half — provision preflights the ingestion interpreter and refuses with a
message that NAMES the remedy (`SCD_PYTHON`) before spawning, instead of a bare `exit 127`.

## What I built

One product change, `cmd/scd/provision_ingest.go`, inserted between `cmd.Env = …` and
`out, err := cmd.CombinedOutput()` (i.e. **before the ingestor spawn**):

- Resolve the interpreter **exactly as `ingest.sh:27` does** — `python := os.Getenv("SCD_PYTHON")`, defaulting
  to `python3` — against the same PATH the child inherits (`cmd.Env`).
- **RUN it** (`exec.Command(python, "-c", "pass")` with `probe.Env = cmd.Env`), not merely `LookPath`. Running
  catches both the absent interpreter (Homebrew-only box: python off the launchd default PATH) **and** the
  no-CLT stub that resolves but exits non-zero non-interactively — the two REACH cases the finding names. A
  bare `LookPath` would miss the stub.
- On failure, refuse **500** with a body that names the remedy:
  `ingest refused: no usable python3 interpreter on this box (tried python3: …) — set SCD_PYTHON to the path of
  your box's python3 and re-provision`.

500 matches the nearest sibling precondition failures in this handler (extract-failure, shred-failure are both
500 — "the appliance cannot run its own pipeline" is that class, not a bad request). The gate is status-agnostic
(`code != 200 && body contains SCD_PYTHON`); it observes the EFFECT the operator reads, not a status proxy.

## Why in Go, not in ingest.sh

The finding's P2 says "**provision** preflights the interpreter … **before spawning**." Provision is the Go
handler; "before spawning" is before `exec.Command("/bin/bash", ingestSh, …)`. Putting it in Go gives full,
legible control of the refusal message and status (no reliance on the `opaque.Wrap`/`lastLine` plumbing that
today surfaces the raw `python3: not found`), and it fits this handler's existing preflight pattern (staging-dir
check, corpus-dir check, shred). It does duplicate `ingest.sh:27`'s `${SCD_PYTHON:-python3}` default — that
coupling is documented at the seam (HOLE below).

## Gates' state — commands run (livegate: Ollama up, `python3` at /opt/homebrew/bin)

- **RED at HEAD (before fix):** `go test -tags "gate livegate" ./gates/provision-owns-its-interpreter/`
  → `TestGPOTa` FAIL: 422, staging chunks=0, body `…exec: python3: not found` (no remedy). `TestGPOTb` PASS.
- **GREEN after fix:** same command → `ok … 3.327s`. Verbose:
  - `TestGPOTa_NoPythonBoxResolvesOrNamesTheRemedy` PASS (legible refusal): 500, body names `SCD_PYTHON`.
  - `TestGPOTb_PythonPresentBoxIngests_control` PASS (ingests, chunks > 0).
- **No regression:** `go vet ./cmd/scd` clean; `./gates/provision-owns-its-ingestor` ok; `./gates/provision`
  ok 15.6s; `./gates/provision-reopen` ok 23.2s.

The gate went RED→GREEN under exactly this change (finding arm was RED at HEAD, is GREEN now) — the arm bites on
the real violation, so its green is trustworthy.

## Owed at acceptance (reviewer's mutant pass — recorded in CONTRACT.md, not mine to write)

1. **Finding arm:** delete the preflight block → G-POT-a reds (bare 127 / no remedy), G-POT-b stays green.
2. **Control arm** (r107 `--verify-coverage` lesson — a control that cannot fail is a flagged failure mode):
   break the ingest for the control too (e.g. break `extractBundledIngestor`, as G-POI's `g-poi-b` does) → the
   `200 + chunks > 0` assertion reds. **Run `--verify-coverage`, not just `--apply-all`.**

## HOLES

1. **P1 (the launchd interpreter-pin) is NOT built here — packaging/Swift, beyond the Go gate.** The finding's
   P1 is `Anchors.swift` injecting `SCD_PYTHON` (the box's provisioned interpreter) into the launchd user domain
   so the daemon knows where python is. There is no launchd domain or `Anchors.swift` execution in a `go test`,
   so it is out of this harness — exactly like G-POI's UNARMED leg. This gate's green does NOT attest it, and the
   CONTRACT says so (§"Legs deliberately NOT covered"). A Homebrew-only field box is only made whole when P1
   lands too: today, without P1, provision REFUSES LEGIBLY (the operator is told to set `SCD_PYTHON`) but still
   cannot ingest until someone sets it — which, for a terminal-less operator, means the pin must eventually be
   injected by packaging. **The honest edge: P2 turns a silent-ish brick into a named, actionable refusal; it
   does not by itself let the no-python box provision.** Routed to the Track-B packaging session.

2. **The Go preflight duplicates `ingest.sh:27`'s `${SCD_PYTHON:-python3}` default.** If ingest.sh ever changes
   its default interpreter, the Go preflight would go stale (it would preflight `python3` while the script tried
   something else). Documented at the seam. A single-source alternative — preflight inside ingest.sh and let the
   message flow through `lastLine(pipeline.Reveal())` — was considered and rejected because the finding says
   "provision preflights … before spawning" and because Go control of the message/status is more legible. If the
   reviewer prefers single-source, that is a legitimate CONTRACT discussion; I judged the Go seam correct.

3. **`SCD_PYTHON` as an absolute path is handled** (`exec.Command` runs it directly; a bad absolute path fails
   the probe → same legible refusal). Not separately gated, but covered by the run-based probe.
