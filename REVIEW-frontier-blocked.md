# REVIEW-frontier-blocked — the loop is blocked on H2; A03 red is the correct signature of that block, not a defect

**No gate added, no mutant added — and I say that plainly rather than manufacture either.** The frontier was
already declared dry last round (`REVIEW-L5-accept.md`, `e601c83`). This round I did the one thing that round's
prose asserted but did not show: **I mechanically verified the blocked state instead of trusting the reports.**
That verification nearly surfaced a hidden defect, ruled it out, and exposed one honest disclosure gap. That is
the whole of this round's value; there is no §4 next-unit and no §2-A pending acceptance.

## What I ran (verbatim), and what it showed

```
$ go build ./...                                 # exit 0
$ go test -tags gate ./gates/...                 # FAIL — gates/antipattern TestA03_NoTestOnlyExports RED (19 dead exports)
$ sh scripts/mutants.sh --verify-coverage <each unit>   # every gate in every unit HAS a recorded mutant
$ sh scripts/mutants.sh --apply-all gates/L5     # 5/5 RED — L5 floor acceptance has NOT rotted; tree clean after
```

The full gate suite is **not all-green**: `gates/antipattern` is RED. The working tree is clean (only untracked
`PROMPT-*.md`, `docs/reviews/`, `drive.sh`), so **this red reflects the committed state at `e601c83`.** That is
worth stating because neither `REPORT-L5.md` nor `REVIEW-L5-accept.md` mentions it (see disclosure gap below).

## A03 red is CORRECT and KNOWN — I investigated it as a possible defect and it is not one

My first read was that a committed-red antipattern gate, unmentioned by the reports, might be an unacknowledged
regression or a hidden defect. **I was wrong to alarm, and I record that. I was right to verify rather than
read.** On investigation:

- A03 flags **19 exported symbols with no production caller** (grounding `Validate/Derive/CanCiteAs`, prompts
  `Get/Names`, auth `Verify`, repair-broker `Select`, supervisor `Canary/Classify`, agent `NewLoop/NewTool/
  NewToolRegistry`, guard `Screen/Spotlight/Unspotlight/Active`, knowledge `Open`, plugin `Load/NewManifest`).
- I confirmed each is genuinely unwired by grep: the only non-test references are the symbols' own doc-comments
  and declarations. (`Validate` *looks* called, but that is `envelope.Validate` via `e.Validate()`; A03's
  per-package keying correctly does **not** credit `grounding.Validate` for it — the exact name-mask the gate was
  hardened against in `REVIEW-SPINE-accept-s4.md`.)
- `cmd/scd/main.go` imports only `core/capability` and wires only D0's `/v1/status`. **Nothing wires the
  L0–L4/SPINE seams into a production call graph.** Its own comment says so: the supervisor+router+knowledge+
  agent topology "is the destination, not D0's shape."

This is precisely the **governance-precedes-consumer ledger** every prior acceptance carried forward on purpose:

- `REVIEW-SPINE-accept-s6.md`: "A03 flags 11 dead exports … the honest governance-precedes-consumer ledger …
  **not a regression**."
- `REVIEW-L3-accept.md` H1: "A03 stays RED … pre-consumer, by design. The builder **refused to fabricate** a
  `cmd/agent` binary to green A03 … carried as L3.3/L3.4 obligations."
- `REVIEW-L4-accept.md`: "A03 now flags `plugin.Load`/`NewManifest` … L4's production caller is **L5**, unbuilt
  … **forcing A03 green by weakening it is forbidden.** Carried as an L5 obligation."

The count grew 11 → 19 exactly as those reviews predicted (L0's `Select/Canary/Classify`, L3's agent
constructors, L4's `Load/NewManifest`). **A03 red is the mechanical signature of "the seams are built but the L5
wiring that consumes them is blocked on H2."** It discharges only when L5 wires the seams into a serving path,
which cannot happen until the H2 `docs/` hole is filled. So A03 red is **correct, expected, and not mine to
green** — greening it means either weakening the gate (§6, forbidden) or the builder fabricating an L5 serving
path (the antipattern the whole method exists to stop).

## The one honest gap I found: the L5-accept ledger dropped A03

`REVIEW-L4-accept.md` recorded A03-green as **"an L5 acceptance obligation."** L5 is the tier that discharges it.
Yet `REVIEW-L5-accept.md`'s "State after this round" ledger — the round that **owns** that obligation — omits
A03 entirely, and `REPORT-L5.md`'s "bottom line" ("every seam L0–L4 + SPINE is built and mutant-accepted")
reads as a clean-frontier claim without noting that the full antipattern suite is red. Neither *falsely* claimed
the full suite green (both scoped their green to `gates/L5/`), so this is a **disclosure gap, not a lie** — but
it is the class the method distrusts: a "built and accepted" summary that the mechanical `go test -tags gate
./gates/...` contradicts. Recording it here keeps the carried A03 obligation from silently falling off the
ledger. **The obligation is still open and correctly unmet: it unmets *because* H2 is unmet.**

## The builder's `## HOLES` (REPORT-L5) — still open, still not mine to close

- **H2 (BLOCKING) — the agent's app-facing product HTTP API is unspecified in `docs/` and unbuilt.**
  **DEFERRED, unchanged.** This is a `docs/` decision. I re-confirm the builder's hand-back was correct: with no
  wire contract specified, gating/building L5.2–L5.5 means inventing the product API (§0/§3/§6). **This single
  `docs/` hole is what blocks the whole L5 tier and what keeps A03 red.** I concur with the builder's *and*
  `REVIEW-L5-accept.md`'s recommendation (the S.6 content-derived-manifest pattern) but do not build it.
- **H1 — the exam is Go-only; the SwiftUI client is un-runnable by `go test`.** **DEFERRED.** Unchanged by this
  round; the L5 floor verifies only the server half of the wire. Needs a Swift integration target `just gates`
  can invoke, or L5 client conformance accepted as LIVE (like L2.3/L0.6). A method decision, not `gates/` work.
- **H3 — app↔agent transport-auth scheme unspecified.** **DEFERRED.** The floor's `g-l5a-status-403` mutant
  already gives the "no undeclared handshake" invariant teeth; the scheme itself is a hole for whoever builds
  the agent HTTP layer.
- **classCeiling / unknown-class ≤ most-restrictive-known.** **Not gateable now, correctly.** Per
  `REVIEW-L1.1-accept.md` §H4: any gate authored now would learn `classCeiling`'s already-frozen shape — the
  disease. It remains a **recorded blind spot**, not this round's work.

## What the builder / prior reviewer was right about

- **The hand-back and the frontier-dry read.** Every L0–L4 + SPINE seam is built and per-unit mutant-accepted
  (coverage verified: every gate in every unit has a recorded mutant); the L5 floor is green and, re-checked
  this round, still 5/5 RED. There is genuinely no Go-gateable substance left that does not require inventing the
  H2 API. The builder was right to stop rather than manufacture motion.
- **A03 as the backstop.** `REVIEW-L4-accept.md`'s insistence that A03 is the mechanism preventing the L5
  deferrals from rotting into proxies is doing exactly its job right now: it is holding 19 seams accountable to a
  real consumer, in red, until that consumer exists. The gate working as designed **is** the block being visible.

## My own errors and limits, named

- **I initially treated A03's committed red as a possible hidden regression.** It is the known, deliberate,
  correctly-carried ledger. Alarm was wrong; the reflex to verify mechanically instead of trusting the "built
  and accepted" prose was right, and it is what turned up the disclosure gap.
- **This review adds no gate and no mutant.** By §2/§5 that normally means a round "did nothing." I judged the
  mechanical verification of the blocked state + the recovered A03 ledger entry worth recording over silence,
  *because* it is a mechanical negative (the suite is red; here is why it is correct; here is what discharges it),
  not a "looks good" read. If that judgement is itself the error, the safe correction is: **the loop is blocked
  on H2 and there is nothing to gate.**

## State after this round

`DONE: D0 · L2.1 · L2.2 · L1.1 · SPINE S.1–S.6 · L3.1 · L3.2 · L0 · L4.1 · L4.2.` **L5 floor (G-L5a/b)
mutant-verified, re-confirmed 5/5 RED this round.** `gates/antipattern` A03 is **RED at 19 dead exports — the
correct, carried governance-precedes-consumer ledger, discharging only when L5 wiring lands.** L5 substance and
the A03 discharge are **both** blocked on **H2 (a `docs/` spec hole)**; the SwiftUI client is un-gated per H1.
No buildable, Go-gateable substance remains. **The single unblock is a `docs/` change specifying the agent's
app-facing product HTTP API.** Until it lands, there is no reviewer gate or mutant to add without inventing
architecture — so I stop here.
