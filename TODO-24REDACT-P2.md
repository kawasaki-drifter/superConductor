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
- [x] `go test -tags gate -count=1 -run 'TestGGOWire[FGH]_' ./gates/guard-output/` → all GREEN.
      (Proven non-vacuous: stash the fix → -f/-h RED with token[0] leaking the sentinel; -g stays GREEN.)
- [x] Existing frozen wire gates (A/B/C) unaffected; full guard-output package GREEN.
- [x] Commit at green (410a3f8). REPORT-24REDACT-P2.md written. Stop for reviewer mutant pass.

## SIDE-FINDING (fixed): verbs-substance was silently RED at HEAD (run.sh regression)

While confirming my change broke nothing, found `gates/verbs-substance` RED at HEAD 5d05bbe — NOT my
change (it clones committed HEAD; failed identically before my edit). Root cause: 867a6ea rewrote
run.sh from scratch and dropped the `${SCD_BUILD_TAGS}` threading 43cc749 had added. `just run`
SCD_BUILD_TAGS=gate built the PRODUCTION binary; on this Ollama-live box it provisioned a real
olmo3-instruct:7b loadout and served LIVE over an empty corpus → `claims:[]` → G-VSUB-a/-b RED.
Restored the conditional `-tags` threading (commit 0a…; run.sh). Verified: /v1/ask now serves
producer.model=fixture-reason, 1 measured + 3 ungrounded; gate GREEN; A01/A02/A04/A05 + tripwire GREEN.
This means REPORT-COMPLETION's "Track A CONVERGED" rested on a silently-red accepted gate.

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
