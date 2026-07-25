---
name: 24trip-p1-tripwire-target-built
description: 24TRIP-P1 reviewer portion DONE — just tripwire standing-subset target, both halves proven at a5e08f7
metadata:
  type: project
---

2026-07-24, HEAD `a5e08f7`, **NEWEST reviewer word on 24TRIP-P1**. Added `just tripwire` to `justfile` (exam
infra, edits no gate file) — a `-run` selection over frozen gates, NOT a build tag (a build tag would drop the
gates from `just gates`). Deterministic per-round subset (all GREEN, each has a certified-RED mutant = teeth):
`STORE/TestGStoreI_TraversalTagFailsClosed` [gstorei-revert-traversal-guard], `L2.2/TestG22a_RecordIsAppendOnly`
[g22a-add-delete-method], `L1.2/TestG12g_SandboxProvenanceIsComputedOnly` [g12g-launder-measured].
`unreachable-per-round` (printed honestly, NOT claimed): `L1.2/TestG12a_NetworkDeniedByEnforcement` (LIVE
sandbox), `L1.3/TestG13e` (LIVE tier-swap), L2.3 seal (UNBUILT — no gate).

Both halves executed: HALF A clean tree exit 0 + honest LIVE block; HALF B applied gstorei mutant → `just
tripwire` exit 1 with STOP message, reverted → green. `REVIEW-24TRIP-P1-24L24-F3.md`.

GOTCHA: the `drive.sh` edit that CALLS `just tripwire` every round is `24AUTO-P1` (OPERATOR lane), deferred
until the loop drains — NOT this lane. This delivered the subset the operator wiring invokes. Subset is
NOT self-maintaining (explicit `-run` list); a future tripwire must be added by hand. See
[[24l24-f3-not-authorable-docs02-unamended]].
