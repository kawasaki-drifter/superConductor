# REPORT-L3.4 — REPORT (deterministic half): `AssembleReport` built, `l34/` green 4/4

Built to the frozen `gates/L3/CONTRACT.md §L3.4` (signatures authored in `REVIEW-L3.4.md`, `2cc6301`),
without reading the gate's implementation beyond its frozen signature surface. One new product file:
`services/agent/report.go` — `const Unknown`, `type Report{Envelope, Lines}`, `func AssembleReport`.

## What I built

`AssembleReport` grounds every proposed line against `known` and acts, per line:

- **Drop dangling citations** — any id outside `known` is removed (`docs/04` #3, footnote to nothing).
- **≥1 citation survives → cited line**: text stands verbatim, dangling ids dropped, class preserved.
- **0 citations survive → the literal `Unknown`**: drafted text dropped, no citation, class
  `Ungrounded`, line **kept** (a half-filled report is honest — `docs/00` §2). Not confabulated, not
  deleted. This is the strictness that makes REPORT its own unit: ANSWER keeps an uncited claim's text
  and downgrades it; REPORT does not let an ungroundable line state its text at all.

Whole-report `Envelope.Class` = `grounding.Derive(...)` (the S.3 lattice meet) — the report is never
more authoritative than its weakest line; an all-`UNKNOWN` report falls to `Ungrounded` (a valid,
non-refusing result, not an error). `Kind==Report`; `Producer.PromptVersion == prompts.VersionOf(promptText)`
(derived from the exact text, never hand-set — `docs/04` #15). Envelope built only via `envelope.New`.
The invariant beneath all of it: `grounding.Validate(r.Lines, known)` is empty for any input.

Parallel to `answer.go` deliberately (`REVIEW-L3.4` "good seam, reused"): exposing the emitted `Lines`
is what lets `l34/` observe the ACT (a dropped ghost, a text turned to `UNKNOWN`), not a call.

## Gates' state · exact commands

```
$ go build ./...                                          # exit 0 (gate files excluded)
$ go test -tags gate ./gates/L3/l34/                      # ok  (4/4: G-L3.4a/b/c/d)
$ go test -tags gate ./gates/L3/l31/ ./gates/L3/l32/ ./gates/L3/l33/   # all ok (unchanged)
$ go test -tags gate ./gates/antipattern/                # FAIL — A03 RED at 20 (see below, expected)
```

**Proved the gates bite** before trusting green (§6) — mutated `report.go`, ran `l34/`, reverted:

| mutation | gate that went RED |
|---|---|
| confabulate: emit `l.Text` instead of `Unknown` when uncited | `G-L3.4c` — "CONFABULATION: … was stated, not UNKNOWN'd" |
| keep dangling: don't filter citations against `known` | `G-L3.4b` — "FABRICATED SOURCE: ghost-9 … was emitted" |
| drift version: `prompts.VersionOf("different text")` | `G-L3.4d` — "PromptVersion must be the content-derived …" |

All bit with the intended assertion; restored → green.

## HOLES

- **Whole-report `Envelope.Class` — unpinned by the contract, as with L3.3's mixed answer.** I chose
  the non-laundering `grounding.Derive` meet (an all-`UNKNOWN` report → `Ungrounded`; a mixed report
  cannot launder up past its weakest line). This mirrors L3.3's choice exactly and needs no new rule.
  If a specific whole-report class rule is wanted, `docs/` does not settle it; I did not invent one (§0).
- **The class of an `UNKNOWN` line = `Ungrounded`.** The contract fixes `text==UNKNOWN` + no citation
  but not the *class*. `Ungrounded` is the only class that (a) passes `grounding.Validate` while uncited
  and (b) is honest ("nothing to cite"). `Measured`-uncited would fail Validate; `Inferred`/`Computed`
  would over-claim a line the corpus does not support. If the reviewer wants a dedicated marker class
  for `UNKNOWN` distinct from general-reasoning `Ungrounded`, that is a seam change — bring the argument.
- **LIVE bait (property 2) stays deferred** — a plausible, retrievable, *wrong* claim in a real corpus
  not reaching. It needs L2.5 retrieval + a golden corpus + a real model. Not built, not faked, and
  must not be reported Operational from a fake (`docs/04` #2). Its deterministic shadow (property 1) is
  what `l34/` gates now.

## Anything in GATES.md/CONTRACT.md I think is wrong

Nothing. The strictness reading the reviewer flagged as its "load-bearing judgement" (§My own errors,
`REVIEW-L3.4`) — that a report's ungroundable line becomes the literal `UNKNOWN` rather than an
ANSWER-style general-reasoning downgrade — is the reading I built to, and I agree it is the defensible
one: `docs/00` §2 says "every line is cited or says `UNKNOWN`" with no third option, unlike ANSWER's
explicit ungrounded marker. I have no argument against the frozen signatures; the two seams I touched
(whole-report class, UNKNOWN-line class) are recorded as holes above, not defects in the gate.

## A03 — RED at 20, expected, not to be greened

`agent.AssembleReport` joined the A03 dead-export ledger the moment `report.go` landed — exactly what
`REVIEW-L3.4` predicted (governance-precedes-consumer). It awaits its serving-path consumer, like
`AssembleAnswer`/`NewLoop` before it. This is the ledger working as designed, not a regression
(`a03-red-is-expected-ledger`). I did not touch A03.

## Not done — the reviewer's to finish

Per §3, I cannot declare done. `l34/` is green and every gate has a proven-RED mutation, but done also
needs the reviewer's mutant pass, and `/v1/status` "exercised" is unreachable for `AssembleReport` (no
serving path yet — that is the deferred LIVE half, not a hole to fill now). Handing back to the mutant pass.
