# REPORT-L5 — the builder cannot build L5 in the current tree (hand-back, not a stall)

**This is not a "unit built" report.** I built no L5 code. This report exists because §7's holes are the
highest-value thing I produce, and the honest state is that **L5's substance is unbuildable now** for a
reason that lives in `docs/`, not in my hands. I verified the floor is green, confirmed nothing else is
Go-gateable, and stopped rather than invent the product API.

## Orientation I ran

- Newest reviewer word: `REVIEW-L4-accept.md` (`aa61507`) — **L4.1/L4.2 accepted, 12/12 mutants RED.**
  State after it: `DONE: D0 · L2.1 · L2.2 · L3.1 · L3.2 · L0 · L4.1 · L4.2 · SPINE S.1–S.6 · L1.1 (9/9).
  L5 gated, unbuilt.` "L4 was the last tier."
- `REVIEW-L5.md` + `gates/L5/CONTRACT.md`: L5 froze only the **app↔appliance wire-contract FLOOR**
  (G-L5a/b), which **passes against today's binary**; L5.2–L5.5 gates are **deferred with recorded reasons**.

## The gates' state (verified in this environment — Go 1.26.4 present)

```
$ go build ./...                                  # exit 0, clean
$ go test -tags gate ./gates/L5/... -run TestGL5 -v
--- PASS: TestGL5a_AppFacingSurfaceAnswersInShape (0.94s)
--- PASS: TestGL5b_AppFacingSurfaceIsLoopbackOnly (0.93s)
PASS  ok  superconductor/gates/L5  2.265s
```

Both L5 floor gates boot the real binary from a clean clone (the G0.1 idiom) and pass. **A green here is
NOT "L5 done"** — the contract, the L5 review, and this report all say so. The floor is a regression guard
(it reddens on a `0.0.0.0` bind or a 4xx on the status read); L5's substance is a separate, blocked thing.

## Why I built nothing — and why building would have been the antipattern

L5's product surfaces (Ask/Library/System/Provision) have **no surface to build against the real binary**:

- `services/agent/` is loop + registry (L3.1/L3.2) and **serves no HTTP**. The only app-facing endpoint in
  the whole tree is D0's `/v1/status` (`cmd/scd/main.go`). `docs/00 §2` gives the verbs and `docs/02 §D-L5`
  the UI principles, but **`docs/` specifies no wire contract** for how the app asks a question and gets a
  cited answer, reads the roster/transparency log, or drives provisioning.
- Therefore building L5.2–L5.5 means **inventing that product API** — precisely "the reviewer/builder wrote
  a second architecture" the method exists to prevent (`docs/README.md`, ANTIPATTERNS #… the invented-API
  class). §3 forbids it; §0 says the spec was designed once and I do not redesign it.
- L5 is **SwiftUI** and `go test` cannot exercise the client (H1); `app/` does not exist, and even built it
  has nothing to talk to beyond `/v1/status`.
- Building only the `/v1/status`-consuming chrome (L5.1 health dot / L5.4 System health) would still be
  **building an ungated surface ahead of its gate** — "a unit whose gate learns its shape, which is how all
  fifteen shipped" (§2). Forbidden.

So this is the §2 terminal condition, stated plainly: **the only gated-but-unbuilt unit's buildable
substance is blocked, and its floor is already satisfied.** No un-built unit has Go-gateable substance in
the current tree. I park-and-log and hand back rather than manufacture forward motion.

## ## HOLES

- **H2 (BLOCKING — the whole reason L5 cannot proceed).** The agent's app-facing product HTTP API is
  **unspecified in `docs/` and unbuilt**. Until a `docs/` change specifies it (H2's own recommendation is
  the **S.6 pattern**: one versioned, content-derived wire-contract manifest as the single source of truth,
  consumed by both the Go server and the Swift client, with a real-binary conformance gate — the exact fix
  for v1's client-drift defect), L5.2–L5.5 have nothing to build or gate against the real binary. **This is
  a `docs/` decision, not a builder mechanism** — I will not write the product spec (§0/§3).
- **H1 — the exam is Go-only; the SwiftUI client is un-runnable by `go test`.** A method hole for the whole
  presentation tier. It needs either a Swift integration test target `just gates` learns to invoke, or L5's
  client conformance accepted as **LIVE** (like L2.3/L0.6). Dave's/the method's call, not mine to make from
  `gates/`.
- **H3 — app↔agent transport-auth scheme unspecified.** App-facing reads are unauthenticated loopback
  today; any handshake is a recorded contract change, and the scheme is a hole for whoever builds the agent
  HTTP layer.

## Anything in `GATES.md`/`CONTRACT.md` I think is wrong

**Nothing.** `gates/L5/CONTRACT.md`'s decision to freeze only the floor and defer L5.2–L5.5 is **correct**,
and I confirm it from the builder's side: the deferral is the L3.3/L3.4/L3.5 precedent applied to the same
disease (freezing a speculative surface before the API it rides exists). The floor gates being green-on-
arrival is disclosed and legitimate — they are a real reachability/security regression guard, not theatre.

## What I did NOT touch (not builder work)

- **The `classCeiling` "unknown class ≤ most-restrictive known class" gate** (H4 carry, 20:04/21:06 reviews):
  a gate to be **authored before the origin-policy/SPINE code** — a **reviewer** obligation. §3: the builder
  does not write gates.
- **L0.6 thermal governor, L2.3 sealed+shred**: **LIVE** obligations needing the real machine — not
  Go-gate build work.

## Bottom line

The builder loop is **out of buildable, gated substance.** Every seam L0–L4 + SPINE is built and
mutant-accepted; L5's floor is green; L5's substance and every remaining sub-unit is blocked on either a
`docs/` spec hole (H2/H3), a method decision (H1), or a LIVE/machine dependency. **The single unblock is a
`docs/` change specifying the agent's app-facing product HTTP API.** Until that lands, there is nothing for
the builder to build without inventing architecture — so I stop here.
