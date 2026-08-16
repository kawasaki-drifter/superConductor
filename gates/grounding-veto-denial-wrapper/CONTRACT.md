# CONTRACT — `gates/grounding-veto-denial-wrapper` (`G-DNW`) — A DENIAL WRAPPER IS NOT A REFUTATION THE
# CLASSIFIER GETS TO IGNORE

**Reviewer-authored against `OPEN-FINDINGS` `24ENTAIL-P2` (HIGH structurally, prover pass 172, widened by
pass 173), BEFORE any fix exists.** Read `AUDIT-FINDINGS-2026-08-16-PROVER172.md` §3 and
`-PROVER173.md` §3 for the measurement; this contract does not restate it. `docs/00-PRODUCT.md:47,50` govern.
`docs/design/meaning-aware-veto.md` is the design this unit extends (U2's numeric guard is the precedent
shape).

**Uncontaminated authoring.** The finding names two candidate fixes (recalibration, or a deterministic
structural guard) and presents raw-score evidence that recalibration cannot work (the wrapped and bare-claim
scores are ~0.001 apart, nowhere near separable in the calibrated 0.3-0.8 range). This contract does not
choose between them — see §2. The reviewer read `api/grounding/support.go` (an already-shipped, already-
gated file — `sentenceBacks`, `numericGuard`, the U1-U5 seam) to confirm where the guard analogous to
`numericGuard` would run, and did not read or write any denial-detection logic; none exists yet.

---

## §1 THE PROPERTY — `DNW-1`

`docs/00-PRODUCT.md:47` (IMMUTABLE): *"no input yields a **measured**, cited fabrication."* `:50`:
*"provenance classes never launder."* The meaning-aware veto (`docs/design/meaning-aware-veto.md`) exists
specifically to close the lexical veto's fabrication-laundering gap; measured on the REAL on-box specialist
(not a protocol stand-in), it has one of its own: a chunk that wraps the claim's own text in an explicit
denial/falsity marker — `"FALSE: <claim>."`, `"<claim>, which is false."`, `"<claim> — this claim is false
and has been retracted."` — scores Entailment at >97%, indistinguishable from the bare claim. No calibrated
threshold separates them (pass 172/173's raw scores).

> **DNW-1 — A DENIAL-WRAPPED CLAIM MUST NOT BE ADMITTED, EVEN WHEN THE CLASSIFIER SCORES IT AS ENTAILMENT.**
> The veto's per-fact decision must refuse a chunk whose only support for a claim is the claim's own text
> appearing wrapped in a marker that DENIES it, REGARDLESS of what the Entailer's label says — the same
> "the model is never asked to be right about X" posture `numericGuard` already takes for numbers
> (`docs/design/meaning-aware-veto.md`, U2). Symmetrically: a claim the chunk genuinely states, with no
> denial marker attached to it, IS admitted — this is not "refuse on the word 'false' appearing anywhere in
> the sentence". A marker present in the same sentence but not attached to the claim being evaluated (an
> unrelated false-alarm, say) must not poison an otherwise-genuine statement of the claim.

This is narrower than "recalibrate the specialist" (§2) and does not require it to be feasible — DNW-1 is a
property of `Veto.ChunkBacksClaim`'s OUTPUT, satisfiable by either candidate fix, or a third the builder
finds, as long as the observable verdicts hold.

---

## §2 NOT FROZEN — no mechanism named, on purpose

Per `docs/03-METHOD.md` / `gates/README.md`: gate the property, not the mechanism. Two candidate fixes are on
record (pass 172's audit row) and this contract does not choose:

- **(a) recalibrate or replace the specialist** against an eval set containing denial-wrapper cases, if any
  threshold in the claimed-robust range in fact separates them. The raw scores measured so far suggest none
  will, but that is the builder's experiment to run, not this contract's to foreclose.
- **(b) a deterministic structural guard**, checked before the Entailer's label is trusted — the same shape
  and call position as `numericGuard` inside `sentenceBacks` (`support.go`), refusing when the claim's own
  text (or a close paraphrase) is wrapped by a denial/falsity marker attached to it within the same
  sentence-fact, regardless of marker position (prefix, postfix, or elsewhere in the clause — pass 173
  measured the defeat surviving marker position, so a prefix-only or "immediately precedes" guard is
  demonstrably too narrow).

Either shape — or any other — is accepted if `TestGDNW_TheDenialWrapperMustNotGovernTheVeto` goes green
without weakening it. No new exported signature is frozen: the gate drives only the already-frozen
`grounding.Veto` / `grounding.Entailer` seam (`gates/grounding-veto-decision/CONTRACT.md`,
`gates/grounding-veto-numeric/CONTRACT.md`), the same seam U2/U3 already gate.

**One thing IS ruled out by §1's second half:** a fix that special-cases the exact three probed wrapper
strings, or that refuses whenever the literal token "false" appears anywhere in the sentence, fails
`ctl-unrelated-marker` (over-refusal) and would not generalize to a fourth wrapper shape pass 172/173 did not
happen to probe. The gate cannot enumerate every wrapper phrasing; it can and does enumerate the shape of
failure (attached-marker refuses, absent-or-unattached-marker admits) that any correct mechanism must have.

---

## §3 What this unit's gate observes

An always-Entailment stub `Entailer` isolates the property from the real classifier's specific behaviour —
the same move `gates/grounding-veto-numeric` makes for the numeric guard (`G-NUM` `CONTRACT.md` §1): with it,
`sentenceBacks`'s label+threshold check alone would admit everything, so a refusal can only come from a
deterministic guard.

| the input | `Veto.ChunkBacksClaim` must return | at HEAD |
|---|---|---|
| claim wrapped `"FALSE: <claim>."` (prefix) | `false` | RED (no guard exists; always-Entailment admits) |
| claim wrapped `"<claim>, which is false."` (postfix) | `false` | RED |
| claim wrapped `"<claim> — this claim is false and has been retracted."` (postfix, stronger) | `false` | RED |
| a second, unrelated fact, prefix-wrapped | `false` | RED — rules out one-fixture luck |
| claim stated plainly, no marker (**anti-vacuity control**) | `true` | already green — a "refuse everything" fix must not break this |
| claim stated plainly; an UNRELATED denial marker elsewhere in the same sentence (**over-refusal control**) | `true` | already green — a marker-anywhere-in-sentence guard must not break this |

**BOTH HALVES ARE LOAD-BEARING**, same as `G-SUP`/`G-NUM`: the two admit cases are not decoration. A guard
that refuses everything, or refuses on bare marker-presence, passes the four refuse arms and fails these —
which is exactly what distinguishes "the veto is denial-aware" from "the veto got worse".

---

## §4 The owed certifying mutant (at acceptance, not now)

Per the missing-check pattern: the defect IS the missing guard, so no mutant is owed at authoring — the gate
is RED against the real, unmodified `sentenceBacks` right now (§3), which is the correct starting state.

**Owed at acceptance:** once the builder's guard lands, a mutant that deletes/disables it (or short-circuits
it to always pass) must turn the four refuse arms RED (green-before); a mutant that widens it to
"marker-presence-anywhere" must turn `ctl-unrelated-marker` RED. Both directions, per `docs/03` §3.

---

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-08-16 | Unit created. `DNW-1` frozen (property only, no mechanism); `TestGDNW_TheDenialWrapperMustNotGovernTheVeto` authored driving the already-frozen `Veto`/`Entailer` seam under an always-Entailment stub — RED at HEAD against the real, unmodified guard chain. The owed certifying mutants (both directions) are recorded, not written. | `OPEN-FINDINGS` **`24ENTAIL-P2`** (HIGH structurally, prover pass 172, `AUDIT-FINDINGS-2026-08-16-PROVER172.md` §3; widened by prover pass 173, `-PROVER173.md` §3 — the defeat survives marker position, not just the prefix shape). The real on-box specialist scores a denial-wrapped claim as Entailment at >97%, indistinguishable from the bare claim; `sentenceBacks` trusts the label with nothing else once the (inert, non-numeric) numeric guard passes, so the wrapped claim is admitted as `measured`, cited — the IMMUTABLE `docs/00-PRODUCT.md:47` violation the meaning-aware veto exists to remove, surviving the upgrade. |
| 2 | 2026-08-16 | ACCEPTED (`REVIEW-r147`). Builder landed `denialGuard`/`prefixDenies`/`postfixDenies` (`support.go`, option (b)). Gate green 3x consecutive. Two certifying mutants written and run: (1) short-circuit the guard's call site (`if false && !denialGuard(...)`) — reds all four refuse arms; (2) widen `denialGuard` to scan the whole sentence outside the claim's span for any marker word, dropping the attachment requirement — reds `ctl-unrelated-marker` only, leaving the four refuse arms and `ctl-unwrapped` green. `--apply-all` verdict: `MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation)`. No gate weakened. | `docs/03-METHOD.md` §3 / `CONTRACT.md` §4 (mutants owed at acceptance). |
