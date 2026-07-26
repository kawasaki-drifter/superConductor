# mutants: g24i deterministic ingestion stages (verified RED 2026-07-26)

The deterministic L2.4 gate (24L24-P1) drives the pure-Python ingestion stages (no network, no embed) and
observes their effect. Teeth proven by execution:
- g24i-screen-never-tags: neuter screen() to return [] → G24i-1 (InjectionTagged) RED. Revert green.
- g24i-provenance-never-refuses: _provenance returns "unlabelled" instead of raising → G24i-2 RED. Revert green.
Both are shippable one-line regressions of a load-bearing property; the gate catches them WITHOUT the
embedder, which is the whole point — four of L2.4's five invariants are embedder-independent and now gated
deterministically. The fifth (mandatory embed, fail-closed) stays LIVE in g24b/f/g/h.
