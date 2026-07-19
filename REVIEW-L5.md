# REVIEW-L5 — gating the Presentation tier (§4, gate the next unit)

**Phase C.** L0 is done (`2ee6873`, 8/8 mutants red). Per `docs/02` order (SPINE → L3 → L0 → **L5** → L4),
the next unit is L5. `app/` is absent, `gates/L5/` did not exist, no `REPORT-L5` — so this is gating, not
acceptance. **No mutants this round, and no `--apply-all`: there is no implementation to mutate.** That is
correct for §4, not an omission (`gates/README.md`: *"Empty before step 3 is correct."*).

## What I added

- **`gates/L5/CONTRACT.md`** — freezes the **app↔appliance wire-contract floor** (the only part of L5 a Go
  exam can observe), grounded in `docs/05` §4 and `docs/02` §D-L5. It does **not** freeze the product API.
- **`gates/L5/g_l5_appfacing_test.go`** — two gates, booting the **real binary** from a **clean clone** via
  `just run` (the G0.1 idiom):
  - **G-L5a** — the app-facing read answers `200` (explicitly **not** `401`/`403` — the exact v1 "surface
    403'd" class) and decodes to the documented capability→state object; asserts the state **domain**, not a
    fixed key set (the key set grows as deliverables register).
  - **G-L5b** — the app-facing surface is **loopback-only** (`docs/05` §4: never `0.0.0.0`): the advertised
    host must be a loopback literal, **and** a best-effort active off-box probe must not reach the port.

**Run result (this round is gating, so this is the gates passing against the current binary, NOT an acceptance
mutant pass):**

```
$ go test -tags gate ./gates/L5/... -run 'TestGL5' -v
=== RUN   TestGL5a_AppFacingSurfaceAnswersInShape
--- PASS: TestGL5a_AppFacingSurfaceAnswersInShape (1.16s)
=== RUN   TestGL5b_AppFacingSurfaceIsLoopbackOnly
--- PASS: TestGL5b_AppFacingSurfaceIsLoopbackOnly (0.90s)
PASS
ok  	superconductor/gates/L5	2.424s
```

The active off-box probe in G-L5b **ran** (no skip log fired ⇒ a routable IPv4 existed and the port did not
answer off-box) — so its stronger path is exercised, not vacuous.

## The thing that must not be glossed: these gates are the FLOOR, not L5-done

**They pass against today's binary.** That is stated plainly in the contract and I state it again here so a
green `just gates` is never mistaken for "L5 shipped." The floor is already met by `/v1/status`; L5's
**substance** is blocked. Two structural reasons, both recorded as holes:

- **The exam is Go-only; the SwiftUI client cannot be run by `go test`.** The v1 defect L5 exists to catch is
  *client-side* (the Ask client drifted onto a retired protocol). G-L5a/b gate the **server** side of that
  wire — necessary, not sufficient. This is a hole in the **method** for the whole presentation tier, not just
  in L5. I cannot close it from `gates/` and I do not pretend to. (**H1**)
- **The agent's app-facing product HTTP API is unspecified in `docs/` and unbuilt.** `services/agent/` is loop
  + registry only; it serves no HTTP; the sole app-facing endpoint in the tree is D0's `/v1/status`. So L5.2
  Ask, L5.3 Library, L5.4 System, L5.5 Provision have **no surface to gate against the real binary**, and
  freezing their wire shape now would be inventing the product API — the disease `docs/README.md` names. Their
  gates are **deferred with this reason**, exactly as L3 deferred L3.3/L3.4/L3.5. (**H2**)

These are the highest-value output of this round: the sequencing reality that **L5 cannot be brought to `done`
in the current tree**, surfaced rather than papered over with a green-on-arrival gate presented as coverage.

## Builder `## HOLES` — resolved or deferred

**None to resolve.** L5 has no builder report (`app/` is unbuilt). The holes here are the reviewer's own,
recorded in `gates/L5/CONTRACT.md` §Holes (H1–H4) and above. They are **docs/method holes**, per the prompt's
instruction to record and proceed with the most defensible reading rather than stall.

## What the builder / prior rounds were right about

- The **deferral precedent** I followed is the builder-and-reviewer's from L3: `gates/L3/CONTRACT.md` refused
  to freeze two speculative type-surfaces (the loop's transcript types *and* answer-assembly types) against
  each other before either existed, and deferred L3.3/L3.4/L3.5 with a recorded reason. That was right, and
  L5's H2 is the same call for the same reason — the app-facing surfaces cannot be frozen before the API they
  ride exists. I am copying a decision the loop already got right, not inventing one.
- **The clean-clone real-binary harness** (`G0.1`, `.run/address` as contract, never a hardcoded port) is
  exactly the right shape for "runs against the real binary," and I reused its idiom verbatim rather than
  building a second way to boot the appliance.

## My own errors and limits, named

- **G-L5a/b are green on arrival.** A gate that passes before the unit is built breaks the method's usual
  "red until built" property, and I want it on the record that I know this and did it deliberately: the
  alternative (freezing the unbuilt product API) is the worse failure. The mitigation is honesty — the
  contract and this review both say, in as many words, that green here is not L5-done — plus that G-L5a/b are
  a **genuine regression guard** on real loopback/no-4xx properties (they redden if someone binds `0.0.0.0`
  or the surface starts 403'ing), so they are not theatre even while green.
- **G-L5b's strong case trusts the advertised address** (**H4**): a binary that advertises loopback while
  binding wildcard on a box with no routable IP slips the active probe. The gate `t.Log`s when it could not
  probe, so the skip never reads as coverage — but it is a real limit, stated, not hidden.
- **I did not, and could not, gate the client-drift defect itself** (**H1**). Anyone reading this expecting
  "L5's real-binary gate is live" should read it as: the *server half* is live; the *client half* needs a
  Swift integration test that this Go-only exam cannot host. That decision (teach `just gates` a Swift target,
  or accept the client conformance as LIVE) is Dave's/the builder's, not mine to make from `gates/`.

## For the next round

L5 is **not gateable further** until either (a) `docs/` specifies the agent's app-facing product HTTP API and
a unit builds it (then L5.2–L5.5 surfaces can be gated against the real binary), or (b) the method gains a way
to run the real SwiftUI client. Until then, the defensible next unit with buildable, Go-gateable substance is
**L4** (manifest convention + capability-scoped permissions), which depends only on the registry primitives
that already exist.
