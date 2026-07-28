# TODO — A04 fake-control regression in scripts/run.sh

## Context
- HEAD a5f9893, Q1 (superd-deploy) DONE/converged. Q2 + 24REDACT-P2 are reviewer-first (no gate yet).
- Frontier-DRY check surfaced a HARD STOP: `gates/antipattern` A04 (`TestA04_NoFakeControls`) is RED.
- Cause: `scripts/run.sh:71` — `resident="$(ollama ls 2>/dev/null || true)"` contains `|| true`.
- A04 was masked because the antipattern gate is ALWAYS red (A03 governance ledger), so its failure
  hid behind the expected A03 red. DRY invariant is "only A03 RED" → A04 red = real regression.
- Prior `REVIEW-frontier-dry-executed.md` recorded **A04 PASS** — confirms regression, not accepted state.
- Introduced by commit 867a6ea (run.sh one-command launch).

## The fix (named remediation, not routing around the gate)
- run.sh uses `set -uo pipefail` — NO `set -e`. So `|| true` is functionally inert: an assignment
  never aborts on the RHS exit status without `set -e`. Removing it is byte-identical behaviour:
  `resident` empty on ollama-ls failure → the following `grep -q "^${model}" || die` fires legibly.
- Fix: delete ` || true` from line 71. The real control (grep + die) is untouched.

## Gate
- `go test -tags gate -count=1 ./gates/antipattern/` → A04 PASS, A05 PASS, A03 RED (ledger, expected).

## HOLES
- A04/A05 failures are invisible in day-to-day runs because the antipattern PACKAGE is permanently red
  from A03. Any future `|| true` / Python-zoning regression will likewise hide. Worth a reviewer note:
  the tripwire subset does not run A04/A05 as isolated `-run` subtests. (Flag in report, not my gate to change.)
