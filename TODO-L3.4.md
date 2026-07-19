# TODO-L3.4 — REPORT (deterministic half)

Gated by `REVIEW-L3.4.md` (`2cc6301`): `gates/L3/l34/` RED-by-signature, build `AssembleReport` to
`gates/L3/CONTRACT.md §L3.4`. Signatures parallel to L3.3 `AssembleAnswer`; reuse landed
`grounding.Claim` / `envelope` / `prompts`.

## Plan
- [x] Build `services/agent/report.go`: `const Unknown`, `type Report`, `func AssembleReport`.
      Per line: drop dangling citations; ≥1 survives → cited line, text kept, class kept;
      0 survive → literal `Unknown`, text dropped, no citation, class `Ungrounded`.
      Whole-report class = `grounding.Derive(...)` (meet). Envelope via `envelope.New` (only door),
      `Kind==Report`, `PromptVersion=prompts.VersionOf(promptText)` (derived, never hand-set).
- [x] `go build ./...` green; `go test -tags gate ./gates/L3/l34/` green (4/4).
- [x] siblings `l31/l32/l33` still green.
- [x] Prove gates bite: confabulate→G-c RED; keep-dangling→G-b RED; drift-version→G-d RED. All bit.
- [x] REPORT-L3.4.md written.

## HOLES
- **Whole-report `Envelope.Class` is unpinned** (contract leaves it, as with L3.3 mixed answer).
  Chose the non-laundering `grounding.Derive` meet — an all-`UNKNOWN` report falls to `Ungrounded`,
  a mixed report cannot launder up past its weakest line. Reused L3.3's exact choice. If a specific
  whole-report class rule is wanted, docs/ must settle it; not gated, so not invented.
- **UNKNOWN line class = `Ungrounded`.** The contract fixes text=`UNKNOWN` + no citation but not the
  class. `Ungrounded` is the only class that (a) passes `grounding.Validate` uncited and (b) is
  honest ("nothing to cite"). `Measured`-uncited would fail Validate; `Inferred`/`Computed` would
  over-claim. Recorded in case the reviewer wants a dedicated marker class for UNKNOWN.
- **LIVE bait (property 2) deferred** — real corpus + L2.5 retrieval + real model. Not built, not
  faked. Its deterministic shadow (property 1) is what `l34/` gates now.

## State
- A03 RED at 20: `agent.AssembleReport` joined the dead-export ledger, as `REVIEW-L3.4` predicted —
  governance-precedes-consumer, awaits serving path. Correct; not to be greened. [[a03-red-is-expected-ledger]]
- `/v1/status` "exercised" for AssembleReport: not reachable — no serving path yet (deferred LIVE).
  Reviewer's mutant pass + acceptance completes done. I cannot declare done.
