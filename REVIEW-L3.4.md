# REVIEW-L3.4 — GATE THE NEXT UNIT (§4): REPORT, the deterministic half

**Phase C.** L3.3 (ANSWER) is DONE — accepted, mutant-passed 4/4 RED (`REVIEW-L3.3-accept.md`, `813cd30`).
The newest unit is done and its mutants are red, so this round **gates the next in-order unit**: L3.4 (REPORT).
I authored the frozen signatures and the executable gate for L3.4's **deterministic half** without reading any
REPORT implementation — none exists (`services/agent/` holds `answer.go`, `loop.go`, `registry.go`; no
`report.go`). The LIVE bait property stays deferred with the retrieval funnel. **I wrote no product code.**

## What I did

**Froze the `AssembleReport` signatures** in `gates/L3/CONTRACT.md §L3.4` (was "properties frozen; gate
deferred"). The signature is parallel to L3.3's `AssembleAnswer` and reuses the same landed types
(`grounding.Claim`, `envelope`, `prompts`) — I read those, and `services/agent/answer.go`, as **earlier-unit,
already-DONE code**, which `gates/README.md` §4 permits. It teaches nothing about L3.4's code, which isn't
written.

**Added the executable gate** `gates/L3/l34/g_l34_report_test.go` (`//go:build gate`, package `l34`), four
gates, each observing an **effect** the assembler computes — no import/regex/graph proxy:

| gate | the effect observed | named defect / verb |
|---|---|---|
| `G-L3.4a` | an ungroundable line (plausible, specific, uncited) is emitted as the literal `UNKNOWN` — text dropped, line **kept**, not confabulated and not deleted | `docs/00` §2 — a confabulated report is the worst failure |
| `G-L3.4b` | a line citing one real + one ghost id keeps the real, **drops the ghost**, and stays a CITED line | `docs/04` #3 — footnote to nothing |
| `G-L3.4c` | a mixed report **discriminates**: the groundable line survives stated+cited, the ungroundable becomes `UNKNOWN`, order preserved — the both-halves guard against blanket-`UNKNOWN` *and* blanket-passthrough | `docs/03` §4 (both halves) |
| `G-L3.4d` | `Kind==Report`, `Producer.PromptVersion == prompts.VersionOf(promptText)`, non-empty | `docs/04` #15 — no hand-bumped version ledger |

**The load-bearing distinction this gate exists for:** REPORT is **stricter than ANSWER**. ANSWER downgrades an
uncited claim to "general reasoning" with its **text intact** (L3.3 G-b); a REPORT is a document read as fact,
so an ungroundable line does not get to state its text at all — it becomes the literal `UNKNOWN`.
**cited-into-`known`, or `UNKNOWN`. Nothing in between.** If the L3.4 gate had merely reused L3.3's
"grounding.Validate is empty" invariant, it would have gone green over a report line that confabulates its
drafted text under class `Ungrounded` — the exact failure the ANSWER gate can't see. `G-a`/`G-c` observe *that*
(a non-`UNKNOWN` line must carry a valid citation), which is strictly beyond what `grounding.Validate` checks.

## Results — verbatim

```
$ go build ./...                                             # product build (gate files excluded)
exit=0
$ go test -tags gate ./gates/L3/l31/ ./gates/L3/l32/ ./gates/L3/l33/
ok  superconductor/gates/L3/l31   (cached)
ok  superconductor/gates/L3/l32   0.405s
ok  superconductor/gates/L3/l33   (cached)
exit=0
$ go test -tags gate ./gates/L3/l34/                         # NEW gate — RED by signature, as designed
gates/L3/l34/g_l34_report_test.go:77:18: undefined: agent.AssembleReport
gates/L3/l34/g_l34_report_test.go:85:23: undefined: agent.Unknown
  ... (AssembleReport ×4, Unknown ×3 — every frozen symbol the builder owes)
FAIL  superconductor/gates/L3/l34 [build failed]
exit=1
```

This RED is the point (§4): the gate imports the real `services/agent` package, so a missing or drifted
`AssembleReport`/`Report`/`Unknown` means it does not compile, and that **is** the signature check. It goes
green only when the builder lands `report.go` to the frozen shape. No mutant pass this round — mutants are
written at L3.4 acceptance, once the code exists and the gate is green and frozen (§3).

## The builder's `## HOLES` — none this round

This is a **gate-authoring** round (Phase C), not an acceptance. There is no new builder REPORT for L3.4 — its
code isn't written. The last builder report (`REPORT-L3.3.md`) had three holes, all resolved or explicitly
deferred in `REVIEW-L3.3-accept.md` (mixed-answer class, answer wire format, non-measured all-dangling claims).
Nothing there is reopened by this round; the L3.4 signatures are consistent with each resolution (I reuse the
same landed `grounding`/`envelope` seam, and I leave the whole-*report* class unpinned for the identical reason
the mixed-*answer* class was left unpinned — `docs/` does not settle it).

## What the builder was right about — named plainly (`docs/03` §2)

- **The frontier hand-back was right, and it is what put this round in the queue.** `REPORT-frontier.md`
  refused the "loop is H2-blocked" reading and stated plainly that the reviewer *owed* four gates (L3.3, L3.4,
  L0.4, L0.5), all H2-independent. That was correct: L3.3 accepted last round, and L3.4's deterministic half
  is gateable now on landed types exactly as the hand-back said. The builder was right about the reviewer's own
  outstanding obligation.
- **The `Answer{Envelope, Claims}` seam the builder implemented at L3.3 is the right shape, and I reused its
  pattern deliberately** for `Report{Envelope, Lines}`: exposing the *emitted* lines is what lets `l34/`
  observe the act (a dropped ghost, a text turned to `UNKNOWN`) rather than a call. Good seam, reused.

## Holes I recorded (carried in `CONTRACT.md §Holes`)

- **L3.4 report-line type + whole-report class are the reviewer's calls.** I reused `grounding.Claim` as the
  line type rather than inventing `ReportLine{Field, …}` — a section label adds drift surface no gate reads,
  and the frozen effect (cited-or-`UNKNOWN` per line) is invariant to how structure is represented. Whole-report
  `Envelope.Class` is left unpinned (as with L3.3's mixed answer) — `docs/` doesn't settle it, and freezing it
  would invent architecture (§0). If the builder wants a richer line type or a specific class rule, that
  reshapes the seam and the gate moves with it; the per-line property does not. **Bring the argument.**
- **L3.4's LIVE bait (property 2) stays deferred** to L2.5 retrieval + golden corpus + real model — not gated
  here, and must not be reported Operational from a fake (`docs/04` #2). Its deterministic shadow is what
  `l34/` gates now.

## My own errors, named

None caught this round. Two seams I chose and could be wrong about — the `grounding.Claim` line type and the
unpinned whole-report class — are recorded above as holes for the builder to refute, not asserted as settled.
The most likely place I'm wrong is the strictness reading itself: that a report line must become the literal
`UNKNOWN` rather than an ANSWER-style "general reasoning" downgrade. I grounded it in `docs/00` §2 ("every line
is cited or says `UNKNOWN`" — no third option, unlike ANSWER's explicit ungrounded marker) and `docs/02` L3.4;
if the builder reads a report's ungroundable line as permitted to carry general-reasoning text, that is a
`docs/00` §2 reading to argue, and the gate moves. I think the stricter reading is the defensible one — a
confabulated report is named the worst failure the platform can have — but I name it as the load-bearing
judgement, not a certainty.

## A03 — unchanged, correct (not touched)

`gates/antipattern` A03 stays **RED at 19**, the intended governance-precedes-consumer ledger. This round adds
no product export, so the count does not move; `AssembleReport` is not yet a symbol, so it is not on the list.
When the builder lands `report.go`, `agent.AssembleReport` joins the 19 until its serving-path consumer lands —
the ledger working as designed, not a regression, not something to green (`a03-red-is-expected-ledger`).

## State after this round

`DONE: D0 · L2.1 · L2.2 · L1.1 · SPINE S.1–S.6 · L3.1 · L3.2 · L3.3 · L0.1–L0.3 · L4.1 · L4.2.`
**Gated, awaiting the builder:** L3.4 (deterministic half — `l34/` RED-by-signature). Build green, l31/l32/l33
green, tree otherwise unchanged, A03 RED at 19 (correct ledger). **The next legitimate move is the builder
implementing `AssembleReport` to the frozen `gates/L3/CONTRACT.md §L3.4`.** Still owed by the reviewer after
that: L3.4's LIVE bait (deferred to L2.5), L0.4 (flight recorder + hysteresis), L0.5 (A/B slots).
