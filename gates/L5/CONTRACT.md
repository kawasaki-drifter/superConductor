# `gates/L5` — Presentation: the frozen contract

*Written by the reviewer **without reading any L5 implementation** — none exists (`app/` is absent).
`docs/02-DELIVERABLES.md` §D-L5 owns the six surfaces and the one gate; `docs/00-PRODUCT.md` §2 owns the
verbs; `docs/05-REPO.md` §4 owns the run topology. This owns the **app↔appliance wire contract** — the only
part of L5 a Go exam can observe. Read those first; this does not restate them.*

---

## The thing this unit is different about, stated up front

Every prior unit is Go. Its gate **imports the real package**, so a signature drift does not compile and that
is red (`gates/README.md`). **L5 is SwiftUI** (`docs/02` §D-L5, `docs/05` §2). There is no Go package to
import, and `just gates` (`go test -tags gate ./gates/...`) cannot compile or run a SwiftUI view, a
`URLSession`, or an `XCUITest`. **So the "gate imports the real package → drift is red" mechanism does not
exist for this unit.** What a Go gate *can* observe is the **wire** between the app and the appliance: the app
is an HTTP client of the agent's loopback endpoint (`docs/05` §4), and that wire is language-independent.

`docs/02` §D-L5 states exactly one gate: **"L5 runs against the real binary."** Its named v1 defect is precise
— *"v1's Ask client drifted onto a retired auth protocol and shipped a surface that 403'd, because the test
never ran the real thing."* That defect is **client-side**. A Go gate runs the **server** side of the same
wire. **The two are not the same gate**, and pretending they are is the disease this whole method exists to
prevent. See §Holes H1 — it is a hole in the *method*, not just in L5.

**This contract therefore freezes the app-facing wire-contract FLOOR** — the invariants that hold for the one
app-facing surface that exists today and must hold for every app-facing surface L5 later depends on — and gates
them against the real running binary. It **does not** freeze the product API (Ask/Report/roster/transparency
log): that API is unspecified in `docs/` and unbuilt (§Holes H2), and inventing it here is "the reviewer wrote
a second architecture" (`docs/README.md`).

---

## The app-facing wire contract (the floor)

*Grounded in `docs/05` §4 (the run topology) and `docs/02` §D-L5 (the surfaces and the gate). The agent is the
only process that binds a TCP port; the app reaches the appliance through it and nothing else.*

1. **One base URL, discovered, never hardcoded.** The app learns where the appliance is from `.run/address`
   (`docs/05` §4: *"A hardcoded port would collide … the gate reads `.run/address` rather than guessing."*).
   The app carries **no compiled-in port**. *(Not Go-checkable from here — see H1 — but it is the contract.)*

2. **Loopback only, never `0.0.0.0`.** The app-facing surface is served on `127.0.0.1`/`::1` and is **not
   reachable off the box** (`docs/05` §4: *"loopback only, never `0.0.0.0`"*). This is both the app's
   reachability precondition and a security property: the surface the app talks to must not become an external
   listener. **Gated: G-L5b.**

3. **The app's reads are answered, not rejected.** An app-facing read the chrome depends on returns **`200`,
   never a `401`/`403`** — the exact class of the v1 "surface 403'd" drift. If a transport-auth scheme is ever
   added, it is a **recorded change to this contract** (there is none today; §Holes H3), never a silent
   protocol the app cannot perform. **Gated: G-L5a.**

4. **The body is the documented shape the chrome renders.** `/v1/status` (the health/status surface behind
   L5.1's health dot and L5.4's System panel) decodes to a **JSON object** mapping capability name → a **known
   state string** (`never-fired` | `exercised`, `gates/D0/CONTRACT.md`). An unknown state string would break
   the chrome's green/amber/red rendering, so the gate asserts the *domain*, not a fixed key set (the key set
   grows as deliverables register capabilities — L5 must not couple to it). **Gated: G-L5a.**

**These four are the floor. They are necessary and — H1 — not sufficient.** They are a genuine regression guard
on load-bearing reachability/security properties; they are **not** L5's acceptance. See §"What 'done' means".

---

## The gates

Both boot the **real binary** from a **clean clone** via `just run` — the same harness as `G0.1`, for the same
reason (`gates/D0/g01_clean_clone_test.go`: *"works on the machine that built it" is how it hid*). They read
`.run/address`; they never guess a port.

| Gate | Observes | Named defect |
|---|---|---|
| **G-L5a** | the real binary answers the app's read `200` (**not** `401`/`403`) and the body decodes to the documented capability→state shape | `docs/02` §D-L5 — "shipped a surface that 403'd" |
| **G-L5b** | the app-facing surface is bound **loopback-only**; a definite off-box reach is red | `docs/05` §4 — "loopback only, never `0.0.0.0`" |

**Distinct from D0.** `G0.1` gates *liveness* (it came up and returned 200 within a budget); `G0.4` gates the
*registry logic* (in-process, no HTTP). Neither observes the **app-consumer** view: the body **shape** the
chrome parses, and the **loopback-only** binding the app relies on. That is G-L5a/b's territory.

---

## What "done" means for L5 — and why these gates alone are NOT it

**A green `just gates` does NOT mean L5 is done.** G-L5a/b are the floor and they **pass against the current
binary today** (the floor is already met by `/v1/status`), because L5's substance — the app-facing product
surfaces (L5.2 Ask, L5.3 Library, L5.4 System, L5.5 Provision) — **cannot be built or gated until the agent
exposes them** (§Holes H2), and the SwiftUI client itself cannot be exercised by this exam (H1). **Do not read
their green as "L5 shipped."** L5's per-surface gates are **deferred with recorded reasons**, exactly as L3
deferred L3.3/L3.4/L3.5 (`gates/L3/CONTRACT.md`) rather than freeze speculative surfaces against each other.

---

## Holes (recorded, and carried into `REVIEW-L5.md`)

- **H1 — the exam is Go-only; the SwiftUI client is un-runnable by `go test`.** The v1 defect this unit exists
  to catch is *client-side* (the Ask client drifted). G-L5a/b gate the **server** side of the wire — necessary,
  not sufficient. The client side needs a **Swift integration test in `app/` that `just run`-drives the real
  binary** and asserts the real client completes the real handshake and renders a real answer. Under this
  harness that test lives in the **builder's own tests and does not decide `done`** (`just gates` reads
  `gates/` and nothing else, `gates/README.md`). **This is a hole in the method for the whole presentation
  tier, not just L5** — surfaced so Dave/the builder can decide whether `just gates` should learn to invoke a
  Swift test target, or whether L5's client conformance is accepted as **LIVE** (like L2.3/L0.6). The reviewer
  cannot close it from `gates/` and does not pretend to.

- **H2 — the agent's app-facing product HTTP API is unspecified in `docs/` and unbuilt.** `services/agent/` is
  loop + registry only (L3.1/L3.2); it serves no HTTP. The only app-facing endpoint in the tree is D0's
  `/v1/status` (`cmd/scd`). `docs/00` §2 gives the verbs and `docs/02` §D-L5 gives UI principles, but **no wire
  contract** for how the app asks a question and gets a cited answer, fetches the model roster/origin
  (L5.4, read-only), reads the transparency log, or drives provisioning (L5.5). Therefore those surfaces
  **do not exist to gate against the real binary**, and freezing their wire shape now would be inventing the
  product API. **L5.2–L5.5 gates are deferred** until that API is specified (a `docs/` change) and built.
  **Recommendation (not a unilateral mechanism):** the fix for the v1 client-drift is a **single source of
  truth for the wire contract** consumed by both the Go server and the Swift client, plus a real-binary
  conformance gate — the S.6 pattern (`docs/02` S.6: versioned artifact, content-derived, *no second list*)
  applied to the app↔agent API. The reviewer will not build that manifest unilaterally; it belongs in `docs/`.

- **H3 — the "retired auth protocol" implies an app↔agent transport-auth scheme that neither `docs/` specifies
  nor the build implements.** App-facing reads are currently **unauthenticated loopback** (filesystem-
  permissioned socket reasoning, `docs/05` §4). The contract states the invariant (no undeclared handshake the
  app cannot perform; any scheme is a recorded contract change), but the scheme itself is a hole for whoever
  builds the agent HTTP layer. Note this is distinct from `core/auth` (S.4), which is **operator** auth for
  zeroize/op-access, not app transport.

- **H4 — the loopback-only assertion trusts the advertised address for the strong case.** G-L5b parses
  `.run/address` and rejects a non-loopback host; it additionally makes a **best-effort active off-box probe**
  and reddens only on a *definite* off-box reach (never false-fails on a filtered/absent interface). A binary
  that advertises `127.0.0.1` while secretly binding `0.0.0.0` on a box with no reachable non-loopback IP would
  slip the active probe — the honest limit of the claim (like `capability.New`'s "the door is narrow, not
  absent"). The gate `t.Log`s when it could not actively probe, so a silent skip never reads as coverage.

## Change log

*Created 2026-07-23 (empty where nothing has changed). `docs/06-AUDIT.md` §3 makes this table the **only**
legitimate path to reopening a frozen gate: a reopen is valid only when "recorded with its reason" here. The
section did not exist on 19 of 21 contracts, so the rule was unexecutable and three audits' findings had
nowhere to land (`AUDIT-FINDINGS-2026-07-23-META.md` M1). An empty table is the honest state; absence of the
table was not.*

| Date | Change | Reason |
|---|---|---|
