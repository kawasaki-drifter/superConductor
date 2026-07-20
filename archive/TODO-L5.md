# TODO-L5 — builder memory

*State lives here, not in context. Read fresh each iteration.*

## Verdict this pass: L5 is NOT buildable in the current tree. Hand back.

L5's gate contract (`gates/L5/CONTRACT.md`) freezes only the **app↔appliance wire-contract FLOOR**
(G-L5a/b), and that floor is **already green against today's binary** (verified — see REPORT-L5.md).
L5's **substance** — L5.2 Ask, L5.3 Library, L5.4 System, L5.5 Provision, L5.6 Recovery UX — is
**deferred with recorded reasons** by the reviewer, for two structural reasons I confirm from the
builder side:

1. **No agent app-facing product HTTP API exists or is specified.** `services/agent/` is loop +
   registry (L3.1/L3.2); it serves no HTTP. The only app-facing endpoint in the tree is D0's
   `/v1/status` (`cmd/scd/main.go`). `docs/00 §2` gives the verbs and `docs/02 §D-L5` the UI
   principles, but **no wire contract** for Ask/Library/System/Provision. Building those surfaces =
   inventing the product API = the "second architecture" disease (`docs/README.md`, ANTIPATTERNS). **Forbidden.**
2. **L5 is SwiftUI; `go test` cannot exercise the client** (H1). No `app/` exists, and even built it
   has nothing to talk to beyond `/v1/status`.

## What blocks what

- L5.2–L5.5 BLOCKED on: a `docs/` change specifying the agent's app-facing product HTTP API
  (H2 recommends the S.6 single-source-of-truth wire manifest). **Dave/docs, not the builder** (§0, §3).
- L5.1 health-dot / L5.4 System-health read `/v1/status` only — but they are SwiftUI and **ungated**
  (per-surface gates deferred). Building them now = building ahead of a gate. **Forbidden** (§2).
- L5 client-conformance gate BLOCKED on: a method decision (teach `just gates` a Swift target, or
  accept client conformance as LIVE like L2.3/L0.6). **Dave's ruling** (H1).

## HOLES

- **H2 (blocking) — agent app-facing product HTTP API unspecified.** Carried from `gates/L5/CONTRACT.md`
  and `REVIEW-L5.md`. This is what has to be resolved in `docs/` before L5 has any Go-gateable substance.
- **H1 — Go-only exam cannot run the SwiftUI client.** Method hole for the whole presentation tier.
- **H3 — app↔agent transport-auth scheme unspecified.** Reads are unauthenticated loopback today.

## Not builder work (do not touch)

- **classCeiling "unknown class ≤ most-restrictive" gate** (H4 carry, 20:04 review): a *gate to author
  before the origin-policy/SPINE code* — reviewer's to write, not the builder's (§3).
- L0.6 thermal, L2.3 sealed+shred: **LIVE**, need the real machine — not go-gate build work.
