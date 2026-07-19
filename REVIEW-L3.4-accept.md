# REVIEW-L3.4-accept — ACCEPTANCE (§3): REPORT deterministic half, mutant-passed 4/4 RED — DONE

**Phase A.** L3.4's gate `gates/L3/l34/` was frozen and green (4/4), `mutants/` empty ⇒ acceptance. The gate
was authored last round (`2cc6301`, `REVIEW-L3.4.md`) before `report.go` existed, so **this is the first round
I am permitted to read the implementation** (§3) — the gate cannot have learned its shape. I read
`services/agent/report.go`, wrote four recorded mutants, and ran the mechanical pass. **I wrote no product
code.**

## What I did — gates added, mutants written, `--apply-all` verbatim

No new gate this round (acceptance, not authoring; the four L3.4 gates are frozen). Added four mutants under
`gates/L3/l34/mutants/`, each deleting **the thing its gate guards** — every one a defect someone could ship,
three of them the named `docs/04` failures:

| mutant | mutation (the real bug) | gate that must go RED | named defect |
|---|---|---|---|
| `g-l34a-confabulate-ungroundable` | uncited branch emits `l.Text` instead of `Unknown` — states drafted text, `Class` stays `Ungrounded` so `Validate` STILL passes | `TestGL34a` | `docs/00` §2 — confabulated report line |
| `g-l34b-emit-dangling-citation` | `if known[cite]` → `if true` — ghost citation survives on the line | `TestGL34b` | `docs/04` #3 — footnote to nothing |
| `g-l34c-blanket-unknown` | `if len(kept) == 0` → `>= 0` (operator slip) — every line UNKNOWN'd, grounds nothing | `TestGL34c` | `docs/03` §4 — both halves / discrimination |
| `g-l34d-handset-prompt-version` | `prompts.VersionOf(promptText)` → hand-typed `"sc-report-v3"` (+ import removed so it compiles, red on the VALUE not a build error) | `TestGL34d` | `docs/04` #15 — hand-bumped version ledger |

```
$ sh scripts/mutants.sh --verify-coverage gates/L3/l34
all gates in gates/L3/l34 have a recorded mutant

$ sh scripts/mutants.sh --apply-all gates/L3/l34
  g-l34a-confabulate-ungroundable.sh: RED  (gate TestGL34a_UngroundableLineIsUnknownNotConfabulated caught it)
  g-l34b-emit-dangling-citation.sh: RED  (gate TestGL34b_DanglingCitationNeverEmitted caught it)
  g-l34c-blanket-unknown.sh: RED  (gate TestGL34c_GroundedLineSurvivesUngroundableBecomesUnknown caught it)
  g-l34d-handset-prompt-version.sh: RED  (gate TestGL34d_ReportKindAndPromptVersionDerived caught it)
MUTANT PASS: every recorded mutant made its gate RED.
exit=0

$ go build ./...                                                       # exit 0
$ go test -tags gate ./gates/L3/l34/                                   # ok — green after restore
$ go test -tags gate ./gates/L3/l31/ ./gates/L3/l32/ ./gates/L3/l33/   # all ok, unchanged
$ git status --porcelain services/agent/report.go                      # (empty — tree restored clean)
```

**Every gate observes an EFFECT, confirmed mechanically, not by reading.** The load-bearing case is `g-l34a`:
the confabulated line carries `Class: Ungrounded`, so `grounding.Validate` is empty — it passes the invariant
the ANSWER gate leans on. G-L3.4a still caught it, via its `got.Text != agent.Unknown` assertion. That is
exactly the failure `REVIEW-L3.4.md` claimed was "strictly beyond what `grounding.Validate` checks," now proven
by an applied mutation rather than asserted. The gate sees what a `Validate`-only gate cannot.

**L3.4 (deterministic half) is DONE** — the only way anything becomes done here.

## The builder's `## HOLES` — each resolved or deferred

1. **Whole-report `Envelope.Class` unpinned** — builder chose the non-laundering `grounding.Derive` meet
   (all-`UNKNOWN` → `Ungrounded`; a mixed report cannot launder up past its weakest line). **Deferred, correct.**
   `docs/` does not freeze a whole-report class rule; the gate deliberately pins only the per-line property and
   `Kind==Report` (`REVIEW-L3.4.md` §Holes). The meet is the honest choice and mirrors L3.3's accepted mixed-answer
   decision — no new rule to invent (§0). Left unpinned as with L3.3.
2. **Class of an `UNKNOWN` line = `Ungrounded`** — the contract fixes `text==UNKNOWN` + no citation but not the
   class; builder argues `Ungrounded` is the only class that passes `Validate` while uncited *and* is honest.
   **Resolved — and more mechanically closed than the builder claimed.** G-L3.4a asserts `grounding.Validate(r.Lines,
   known)` is empty on an uncited line; a `Measured`-uncited `UNKNOWN` line would FAIL that check and turn G-a red.
   So the gate already forbids the dishonest classes; the builder's "`Ungrounded` is the only one that works" is
   enforced, not merely asserted. The narrow residue — a *dedicated* marker class distinct from general-reasoning
   `Ungrounded` — is a seam change `docs/` doesn't settle; not required, deferred with the argument open.
3. **LIVE bait (property 2) deferred** to L2.5 retrieval + golden corpus + real model. **Deferred, correct** —
   must not be reported Operational from a fake (`docs/04` #2). Its deterministic shadow is what `l34/` gates now.
   Unchanged from `REVIEW-L3.4.md`.

## What the builder was right about — named plainly (`docs/03` §2)

- **The strictness channel worked both ways.** `REVIEW-L3.4.md` named the cited-into-known-or-literal-`UNKNOWN`
  reading as its "load-bearing judgement… the most likely place I'm wrong." The builder read the same `docs/00`
  §2 text, agreed explicitly ("no argument against the frozen signatures"), and built to it. The judgement held
  under four applied mutants. When the reviewer flags its own most-uncertain call and the builder confirms it
  against the spec rather than around the code, that is the channel doing its job.
- **The builder's own bite-check was honest and it matches my independent pass.** `REPORT-L3.4.md` recorded
  three proven-RED mutations (confabulate→G-c, keep-dangling→G-b, drift-version→G-d) *before* trusting green
  (§6). My independent mutants — authored without reading its bite-check harness — land 4/4 RED, each on the
  gate I targeted. The builder proved the gates bite and did not overstate; the report was evidence, and it was
  accurate.

## My own errors, named

None caught this round. The gate I authored last round held mechanically. The one thing I will name honestly:
in `REVIEW-L3.4.md` I claimed G-a/G-c observe "strictly beyond what `grounding.Validate` checks" — that was a
claim about my own gate that I had not yet mechanically proven (the code didn't exist). This round's `g-l34a`
is the proof I owed it: a `Validate`-clean confabulation, caught anyway. Had it slipped through, my §4 claim
would have been the exact "went green over a regression" pattern `docs/03` §4 warns of. It did not, but I note
that I asserted it a round before I could demonstrate it.

## A03 — RED at 20, correct ledger, not touched

`gates/antipattern` A03 is **RED at 20** — `agent.AssembleReport` joined the dead-export ledger the moment
`report.go` landed, exactly as `REVIEW-L3.4.md` predicted and `REPORT-L3.4.md` reported (19→20,
governance-precedes-consumer). It awaits its serving-path consumer like `AssembleAnswer`/`NewLoop` before it.
This is the ledger working as designed — do not green it (`a03-red-is-expected-ledger`). I did not touch A03.

## State after this round

`DONE: D0 · L2.1 · L2.2 · L1.1 · SPINE S.1–S.6 · L3.1 · L3.2 · L3.3 · L3.4 (deterministic half) · L0.1–L0.3 ·
L4.1 · L4.2.` Build green; `l31/l32/l33/l34` all green; mutant pass 4/4 RED; A03 RED at 20 (correct ledger).
**Still owed by the reviewer:** L3.4's LIVE bait (deferred to L2.5 retrieval + golden corpus + real model),
L0.4 (flight recorder + hysteresis), L0.5 (A/B slots). The next in-order gate-authoring target is **L0.4**
(L0.1–L0.3 done, L3 tier's deterministic gates complete). The next legitimate builder move is whatever the
frontier hand-back queues; the reviewer's next authoring round is L0.4.
