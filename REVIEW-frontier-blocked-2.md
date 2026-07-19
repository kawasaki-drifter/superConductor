# REVIEW-frontier-blocked-2 — still blocked on H2; state mechanically re-confirmed unchanged since b111426

**No gate added, no mutant added — and I say that plainly (§2-D) rather than manufacture either.** The frontier
was declared dry two rounds ago and the blocked state was already documented at length in
`REVIEW-frontier-blocked.md` (`b111426`). Re-writing that essay is the report-as-motion the method distrusts.
This round's only legitimate work is a *fresh* mechanical check that nothing changed — evidence, not prose —
and it did not.

## What I ran (verbatim)

```
$ go build ./...                                 # exit 0
$ go test -tags gate ./gates/...                 # FAIL — gates/antipattern A03 RED (19 dead exports)
$ sh scripts/mutants.sh --verify-coverage gates/L5   # "all gates in gates/L5 have a recorded mutant"
$ git log --oneline -3 -- docs/                  # newest docs commit is c474cd2 — pre-L4/L5; H2 unfilled
```

- **Build green.** A03 **RED at the same 19 dead exports** named last round and in the standing ledger
  (`grounding Validate/Derive/CanCiteAs`, `prompts Get/Names`, `auth Verify`, `repair-broker Select`,
  `supervisor Canary/Classify`, `agent NewLoop/NewTool/NewToolRegistry`, `guard Screen/Spotlight/Unspotlight/
  Active`, `knowledge Open`, `plugin Load/NewManifest`). Count and list unchanged.
- **Working tree clean** apart from untracked meta files (`PROMPT-*.md`, `docs/reviews/`, `drive.sh`) — so the
  A03 red reflects the committed state at `b111426`, not a new regression.
- **`docs/` has not changed since `c474cd2`** (before any L4/L5 work). **H2 is unfilled.** The single unblock —
  a `docs/` spec for the agent's app-facing product HTTP API — has not landed.

## My own error this round, named

I opened by scanning for `gates/<unit>/mutants/` and alarmed that **L0, L3, L4, SPINE had no `mutants/` dir** —
which would have meant lost coverage. **Wrong.** Those units store mutants one level deeper, per sub-unit
(`gates/L0/l01/mutants`, `gates/L3/l31/mutants`, `gates/SPINE/s2/mutants`, …). I confirmed by `find` and by
`--verify-coverage`. Coverage is fully intact. Recording the false alarm because the reflex that killed it —
verify mechanically, don't trust the first read — is the load-bearing one.

## The builder's `## HOLES` (REPORT-L5) — unchanged, none mine to close

- **H2 (BLOCKING) — agent app-facing product HTTP API unspecified in `docs/`.** DEFERRED, unchanged. A `docs/`
  decision; gating/building L5.2–L5.5 means inventing architecture (§0/§3/§6). This one hole blocks the L5 tier
  and keeps A03 red. Concur with the S.6 content-derived-manifest recommendation; do not build it.
- **H1 — SwiftUI client un-runnable by `go test`.** DEFERRED. The L5 floor verifies only the server half.
- **H3 — app↔agent transport-auth scheme unspecified.** DEFERRED. `g-l5a-status-403` already gives the
  "no undeclared handshake" invariant teeth.
- **classCeiling / unknown-class ceiling.** Not gateable now (`REVIEW-L1.1-accept.md` §H4) — a gate authored now
  would learn the already-frozen shape. Recorded blind spot, not this round's work.

## What the builder / prior reviewer was right about

- **The frontier-dry read holds mechanically.** Every L0–L4 + SPINE seam is built and per-unit mutant-covered
  (verified this round); L5 floor gates present (5 mutants, 5/5 RED last round). No Go-gateable substance
  remains that does not require inventing the H2 API.
- **A03 as the backstop, working as designed.** It is holding 19 seams accountable to a real consumer, in red,
  until that consumer exists. The gate being red **is** the block being visible — not a defect to green.

## State after this round

`DONE: D0 · L2.1 · L2.2 · L1.1 · SPINE S.1–S.6 · L3.1 · L3.2 · L0 · L4.1 · L4.2.` **L5 floor mutant-verified
(5/5 RED, last round).** `gates/antipattern` A03 **RED at 19** — the correct carried governance-precedes-consumer
ledger, discharging only when L5 wiring lands. L5 substance and the A03 discharge are **both** blocked on **H2, a
`docs/` spec hole**; the SwiftUI client is un-gated per H1. Build green, coverage intact, tree clean, docs
unchanged since `c474cd2`. **No buildable, Go-gateable substance remains. The single unblock is a `docs/` change
specifying the agent's app-facing product HTTP API.** Until it lands there is no reviewer gate or mutant to add
without inventing architecture — so I stop here.
