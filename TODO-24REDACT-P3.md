# TODO-24REDACT-P3 — report token-channel content-divergence

Reviewer gated RED (REVIEW-24REDACT-P2-accept-P3-gate.md §2): `/v1/report` streams raw `proposed[].Text`
as provisional `token`s. An ungroundable line becomes the literal `UNKNOWN` in the `result` of record
(AssembleReport, report.go:71) — the answer of record WITHHOLDS the confab prose — yet the token channel
still carries it. 24REDACT-P2 closed the ORDERING channel (block ⇒ no token) but not this
CONTENT-DIVERGENCE channel on the served path.

Gate: `gates/guard-output/g_guard_report_divergence_test.go`
- G-GO-wire-i (teeth): served report, no block — the UNKNOWN line's confab prose must NOT cross on a token. RED at HEAD.
- G-GO-wire-j (control): a GROUNDED line's prose DOES stream as a token. GREEN, must stay GREEN.

Fix property (reviewer): screened-text ⊇ streamed-text on both verbs — stream from the emitted lines, or
suppress provisional prose for a line the report withholds as UNKNOWN.

## Plan
1. [x] streamReport token loop: guard each token by the emitted line. `rep.Lines` is 1:1 with `proposed`
   (AssembleReport preserves input order + count); skip the token for a line withheld as `agent.Unknown`.
   Keep the `range proposed` iteration so the frozen f/g/h mutants stay mechanically applicable.
2. [x] `go test -tags gate -count=1 -run 'TestGGOWire[IJ]_' ./gates/guard-output/` — i GREEN, j GREEN.
3. [x] Regression: `go test -tags gate -count=1 -run 'TestGGOWire[FGH]_' ./gates/guard-output/` still GREEN.
4. [x] Non-vacuity: stash fix → i RED (reproduces prover token[1] leak) → restored.
5. [x] Commit at green; write REPORT-24REDACT-P3.md.

## Decisions
- Ask path (streamAnswer) LEFT UNTOUCHED: reviewer confirmed content-equivalent (answer.go keeps claim
  text 1:1), no divergence, HOLE #2 non-reachable for ask. Report-only, minimal fix.
- Suppress (skip) the withheld line's token rather than stream the literal "UNKNOWN" — reviewer sanctioned
  either; skipping keeps the live-typing preview clean and never types the sentinel. The `result` still
  carries the UNKNOWN line (record complete, not dropped).
- Use exported `agent.Unknown`, not a "UNKNOWN" literal (no drift).

## HOLES
- (none yet)
