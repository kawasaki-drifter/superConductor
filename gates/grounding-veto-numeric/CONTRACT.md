# G-NUM — the numeric guard is deterministic (U2)

Property: a numeric mismatch — wrong value, wrong unit, or a comparison relation the sentence does not
entail — REFUSES independent of the Entailer. The model is never asked to be right about numbers. Design:
`docs/design/meaning-aware-veto.md`.

§1 Observed (always-Entailment stub isolates the guard): value (300/3000), relation (at/above,
exceeds/reaches) and unit (newton-metres/foot-pounds) mismatches refuse; matching or absent numerics admit.

§2 Coverage: `g-num-and-to-or` slips the guard's `&&` to `||` (match on unit alone) → G-NUM reds.

§3 Scope: v1 handles value + unit + the relations at/above/below/exceeds/at-least/at-most via interval-subset
entailment. Unit matching is by surface token; cross-unit conversion (nm↔ft-lb) is out of scope and refuses.
