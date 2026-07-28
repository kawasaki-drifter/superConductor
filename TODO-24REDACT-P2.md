# TODO-24REDACT-P2 — builder: block must cover the token channel

**Gate:** `gates/guard-output/g_guard_wire_leak_test.go` (G-GO-wire-f/-g/-h), RED at HEAD by design.
**Finding:** OPEN-FINDINGS 24REDACT-P2 (prover pass 13). `streamAnswer`/`streamReport` stream raw
`proposed` as provisional `token` SSE events BEFORE `screenAndMaybeBlock`. A block withholds the
`result` envelope but the answer content already crossed the wire as tokens. Green-lie.

## Plan (PHASE 2)

- [x] `streamAnswer` (cmd/scd/verbs.go): move `screenAndMaybeBlock` BEFORE the provisional token loop.
      Assemble → screen (return if blocked) → stream tokens → result. Screen-before-stream (the
      finding's first sanctioned fix).
- [x] `streamReport`: identical reorder (the finding: a fix to one verb is not a fix to the other —
      G-GO-wire-h observes /v1/report).
- [x] Update the doc/inline comments so prose matches the new ordering (comments are not evidence).
- [ ] `go test -tags gate -count=1 -run 'TestGGOWire[FGH]_' ./gates/guard-output/` → all GREEN.
- [ ] Existing frozen wire gates (A/B/C) unaffected.
- [ ] Commit at green. Write REPORT-24REDACT-P2.md. Stop for reviewer mutant pass.

## HOLES

- Screen-before-stream defeats TRUE incremental live-typing (you must buffer the full generation to
  screen it). The fixture already returns the full `proposed` synchronously, so no observable
  regression today; but a LIVE token-by-token provider would lose incremental streaming under this
  fix. The finding sanctions this tradeoff ("screen-before-stream, or screen provisional chunks").
  Recorded so the reviewer can weigh it vs. the per-chunk-screen alternative.
- The guard screens the ASSEMBLED answer of record (`answerText(ans)`), while the tokens carry raw
  `proposed`. In the block case no tokens stream, so no leak. In the served case the guard passed, so
  streaming raw proposed is fine. But raw proposed ≠ answer of record; a hypothetical fixture where
  grounding downgrades unsafe raw text to a SAFE assembled answer would still stream the unsafe raw
  token. Out of scope for 24REDACT-P2 (which is the BLOCK leak), but named.
