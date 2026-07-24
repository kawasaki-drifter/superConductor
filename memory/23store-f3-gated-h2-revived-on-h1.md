---
name: 23store-f3-gated-h2-revived-on-h1
description: 23STORE-F3 gated gate-first (gates/loadverify) once operator H1 decided the two-tier posture — the reviewer-declined oracle revived
metadata:
  type: project
---

2026-07-24 HEAD 1ebf46d, **NEWEST reviewer word**, supersedes [[23store-f3-review-h2-oracle-blocked-on-operator]].

Two operator commits landed AFTER the last review (`83cb53d`): `986c378` (docs/01 §2.3 **H1** decided
verification is two-tier) and `326f344` (ledger reconciled). That last review had DECLINED H2's oracle
"blocked on operator H1" and recorded the revival condition verbatim: *"H2 revives when H1 is decided."*
**H1 decided → I authored the oracle.** This is the move: a *declined* reviewer oracle is not dead — it
carries a revival condition, and an operator commit can fire it between passes. Re-read git log for operator
commits after the newest REVIEW before concluding "frontier dry."

**What I built:** `gates/loadverify/` (isolated dir, NOT a STORE reopen, so frozen-green STORE stays green).
- G-LVa: load path (`router.NewVerifying` + real on-disk store) SERVES genuine, and a FRESH router
  (fresh-process cache) REFUSES a blob corrupted **in place** (manifest untouched ⇒ step-1 invariant ⇒ refusal
  is step-2's). GGUF+MLX.
- G-LVb: step-1-alone (frozen 3-arg `router.New`) is BLIND to the same corruption — anti-vacuous half; also
  guards the operator's ~9s/request cost rejection (folding blob-hash into per-request path reds it).
- RED at HEAD right reason: `undefined: router.NewVerifying` (no compile). Mutant owed at acceptance.

**The reachability crux (why the gate shape changed):** F3's gap is NOT VerifyArtefact's logic —
`gates/STORE` G-STOREc already certifies that in isolation. F3 is that VerifyArtefact is **built but UNWIRED
(zero callers)**. A gate over the method repeats the blind spot ([[store-reopened-f2-open-reachability]]:
gate the CONSUMER seam). By execution: the composition lives in `cmd/scd/bind()` = **package main, unreachable
from gates/**, and `computeEngine` holds provider+rtr but NEVER the store. So a frozen non-negotiable:
step-2 must be exposed at an **importable** chokepoint — the only one every consumer traverses is
`router.Serve`. That forced the default seam `router.NewVerifying(m, available, open, verify)`, verify =
`store.VerifyArtefact` (signature matches exactly, feed `Entry.Digest` bare-hex, NOT `Resolve().ManifestDigest`
— watch [[23store-f4-bare-hex-fix-landed]]/F5).

**Over-reach mitigation (this IS the reviewer's documented failure mode):** froze the EFFECT + REACHABILITY as
non-negotiable but marked the exact SIGNATURE builder-revisable with an explicit re-point path (STORE
re-pointed 6×); isolated the dir so a wrong seam guess reds only loadverify. Cost/caching stays LIVE, NOT
gated (no LIVE-only gate whose report is its only evidence).

**GOTCHA:** when a builder handback routes a HOLE to OPERATOR and the reviewer declines an oracle "pending that
decision," the work isn't gone — it's a revival owed on the next operator commit. Diff the ledger + git log
against the last REVIEW's HEAD every pass; an operator decision reshapes the frontier silently. And gate F3's
class of finding (built-but-unwired) at the CONSUMER seam, never the isolated method.
