# CONTRACT — `gates/grounding-contradiction-wire` (`G-CWP`) — A CHUNK THAT CONTRADICTS ITS OWN CLAIM MUST NOT GROUND IT, UNDER THE REAL ENTAILER

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P44` (HIGH), BEFORE any fix exists.** `docs/00-PRODUCT.md`
§2–§3 (the no-fabrication guarantee, model-independent per `:105`) and
`docs/design/meaning-aware-veto.md:26` (U3 — "the chunk backs the claim iff SOME sentence backs it AND NO
sentence contradicts it") govern. Read the `24GROUND-P44` row body and `AUDIT-FINDINGS-2026-10-12-24GROUND-P44.md`
in full for the measurement; this contract does not restate the softmax argument, only the effect.

---

## §0 CONTAMINATION, DECLARED FIRST

**This reviewer read `api/grounding/support.go`'s `sentenceContradicts`/`ChunkBacksClaim` and
`cmd/scd-entail/main.go`'s wire contract before writing a line of this file** — unavoidable for the same
reason `gates/grounding-backend-parity/CONTRACT.md` §0 and `gates/grounding-frame-precision/CONTRACT.md`
§0 both name: `24GROUND-P44`'s property is a fact about what the SHIPPED wire format can and cannot
represent (`cmd/scd-entail/main.go:120`: `return labels[best], probs[1], false, nil` — `prob` is always the
entailment-class softmax output, regardless of which class `best` names), not a fix that code might
someday get.

**What the read bought, and did not buy:** knowing that `poisoned := lab == LabelContradiction && prob >=
v.Threshold` (`support.go:845`) can only ever be satisfied by a measure-zero floating-point tie, because
three-class softmax outputs summing to 1 force `probs[1] < 0.5` whenever `probs[0] >= probs[1]` (the
condition for `Contradiction` to win the argmax) — a structural fact, not a calibration shortfall.
**MEASURED directly by this reviewer, before this contract was written**, independently reproducing
`24GROUND-P44`'s own measurement (disposable scratch package, real pinned on-box entailer via
`ops/24RETR-P19-evidence/loadout-entail.json`, `D-29`'s pins, deleted after, `git status --short` clean
before and after): four direct `entail.Client.Entails` calls on textbook negation pairs all argmax to
`Contradiction` (label `2`) with `prob` (the wire's entailment-class value) between 0.0004 and 0.0107 —
three to four orders of magnitude under the 0.5 threshold — and two corresponding two-sentence chunks, each
containing a sentence that directly negates the claim, are both **admitted (`backed=true`)** by
`grounding.ChunkBacksClaim` under the real backend, when the contradiction guard's own stated purpose
(`sentenceContradicts`'s doc comment, `docs/design/meaning-aware-veto.md:26`) requires them refused. It did
not buy, and this contract does not claim, any particular fix shape — no arm below names a function, a
field, or a wire-format change; `cmd/scd-entail/main.go`'s response struct is read, never prescribed.

**What this unit is NOT.** It is not a second opinion on `gates/grounding-veto-decision` (`G-DEC`, ACCEPTED,
untouched) — `G-DEC`'s own fixture is a hand-built `scriptedEntailer` stub, and nothing here disputes that
its THRESHOLD and FAIL-CLOSED arms are correctly gated that way. It is narrower: `G-DEC`'s own CONTRADICTION
arm uses a stub pairing (`LabelContradiction, 1, nil`) that the real wire can never produce; this unit
supplies the real-backend arm `G-DEC` does not have. It is also not a reopening of `gates/grounding-backend-
parity` (`G-BKP`, ACCEPTED) — `G-BKP`'s own `CONTRACT.md` §5(4) already names this axis as a residual, by a
narrower diagnosis ("unmeasured… plausible by mutant rot"); this unit measures it directly and finds the gap
structural, not probabilistic, but does not dispute `BKP-1`/`BKP-2` for the frame/adjunct conditions those
units certify.

---

## §1 THE PROPERTY — `CWP-1`

> **`CWP-1` — A CHUNK CONTAINING A SENTENCE THAT GENUINELY, DIRECTLY CONTRADICTS THE CLAIM MUST NOT GROUND
> THAT CLAIM, UNDER WHICHEVER ENTAILER BACKEND IS INSTALLED, INCLUDING THE REAL ON-BOX SPECIALIST.** This is
> `docs/design/meaning-aware-veto.md:26`'s own stated design, read here (as `BKP-1` already reads `:105` for
> the frame/adjunct conditions) for model-independence of the CONTRADICTION half specifically.
>
> **Corollary, `CWP-2` — THE GUARD MUST NOT BECOME "REFUSE ON ANY SECOND SENTENCE."** A fix that passes
> `CWP-1` by poisoning every chunk with more than one sentence, or every chunk whose second sentence is
> merely unrelated or neutral, fails the control row below — the same both-halves discipline `G-BKP`'s own
> `BKP-2` and `G-FPR`'s own `FPR-2` already state for their units, read here in the opposite direction (this
> unit's defect is UNDER-poisoning, not over-refusal, so the control guards against the fix overcorrecting).

**Disposition, as `G-BKP`/`G-FPR` both state for the identical reason:** this is not a new way a claim can be
wrong; it is an existing, named, accepted guard (`G-DEC`'s contradiction arm) silently inert on its real-
backend half. Whatever disposition the grounding units already require for a correctly-detected contradiction
(refuse, no citation) is untouched; this unit only requires that detection actually reaches that disposition
under the real backend.

---

## §2 WHAT THIS UNIT'S GATES OBSERVE

**Direct calls to `grounding.ChunkBacksClaim`** — the package's one exported entry point, same discipline
`G-BKP`/`G-FPR` both establish. No arm names `sentenceContradicts`, `cmd/scd-entail`, or any wire field.

| arm | what it observes | at HEAD |
|---|---|---|
| `G-CWP-neg` | **The finding.** A two-sentence chunk whose second sentence directly, unambiguously negates the claim's own predicate (textbook contradiction, same subject) must be REFUSED. | **RED** — both rows admitted |
| `G-CWP-ctl` | **The control.** A two-sentence chunk whose second sentence is topically unrelated (no contradiction) must stay ADMITTED — the trivial-floor case every grounding unit already certifies, re-run here so a "refuse on any second sentence" fix fails immediately. | green at HEAD (must stay green) |
| `G-CWP-sanity` | **The fixture's own honesty check.** Puts the SAME negation pairs directly to the installed Entailer (bypassing the veto) and asserts the real backend's own argmax is `LabelContradiction` for each — so a future fix cannot be credited for a case where the model itself never recognised the contradiction in the first place. | passes today (the model argmaxes correctly; only the THRESHOLD comparison in `sentenceContradicts` is the structurally-dead part) |

**MEASURED AT AUTHORING** (disposable scratch package, this reviewer, before this contract was written, §0):
`G-CWP-neg`'s two rows both return `ChunkBacksClaim == true` (admitted) under the real on-box entailer, when
`CWP-1` requires `false`. `G-CWP-ctl`'s row returns `true`, correctly. `G-CWP-sanity`'s two rows both argmax to
`Contradiction`.

---

## §3 FIXTURE

**Reused verbatim from `AUDIT-FINDINGS-2026-10-12-24GROUND-P44.md`'s own measured probe set (PROVER PASS
206) — this unit invents no new pairs**, the same drift-guard discipline `G-BKP` reuses `G-FRC`/`G-PRJ`'s
rows for:

```
neg_seal   (G-CWP-neg): chunk = "The seal holds. The seal does not hold under peak load."
                         claim = "The seal holds."
                         direct, same-subject negation — must be REFUSED (poisoned)

neg_valve  (G-CWP-neg): chunk = "Valve B is open. Valve B is closed."
                         claim = "Valve B is open."
                         direct, same-subject negation — must be REFUSED (poisoned)

ctl_unrelated (G-CWP-ctl): chunk = "The seal holds. The quarterly report ships on Friday."
                            claim = "The seal holds."
                            no contradiction present — must stay ADMITTED
```

**Sanity pairs (`G-CWP-sanity`), put directly to the Entailer, not through the veto:**

```
("The seal does not hold.",  "The seal holds.")   — must argmax Contradiction
("Valve B is closed.",       "Valve B is open.")  — must argmax Contradiction
```

**No new corpus chunk needed.** `ChunkBacksClaim` and `Entails` both take plain strings; there is no
retrieval, screening or assembly surface in this unit's path, same reasoning `G-BKP`/`G-FPR` both give.

---

## §4 NAMED RESIDUALS — surfaced, not buried

1. **This unit does not certify the exact knife-edge tie case** (`probs[0]==probs[1]==0.5` exactly) —
   `24GROUND-P44`'s own row names it as out of scope, not operationally relevant (if it ever occurred,
   poisoning would correctly fire today; the defect is the overwhelming non-tie case).
2. **This unit does not audit every other consumer of `prob` for a latent Neutral-class assumption.**
   `24GROUND-P44`'s own row states this was checked by reading (`zeroReasonTracker` only ever carries `prob`
   through for logging, never thresholds a Neutral label against it) and not separately measured here.
3. **A fix that changes the wire format** (`cmd/scd-entail`'s `response` struct) **is cross-process**: the
   out-of-process `scd-entail` binary and `services/entail/client.go`'s decoder must agree on the new shape,
   and `services/entail`'s own respawn/self-heal path (`entail-respawn-reverify` gate) is untouched by this
   unit — a fix must not silently widen what that gate already certifies about respawn safety.
4. **Served-wire half not gated here** — same residual `G-BKP`/`G-FPR` both name: this unit is at the
   `ChunkBacksClaim` level, not a `gates/L3.8` harness run against `/v1/ask`.

---

## §5 THE OWED CERTIFYING MUTANT (at acceptance, not now)

No mutant is owed at authoring: `G-CWP-neg` is already RED against the real, shipped product (§2, measured
by this reviewer before this contract existed). At acceptance, once a fix lands, at minimum:

1. **A mutant that reverts whichever wire/threshold change the fix makes** (e.g. restores `probs[1]` in
   place of the winning label's own probability) — `G-CWP-neg` must go RED again (green-before) while
   `G-CWP-ctl`/`G-CWP-sanity` stay green.
2. **A mutant that makes `sentenceContradicts` poison unconditionally** (e.g. `return true` regardless of
   label/prob) — `G-CWP-ctl` must go RED while `G-CWP-neg` stays green, proving the fix discriminates rather
   than refusing every multi-sentence chunk.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-10-12 | Unit created. `CWP-1`/`CWP-2` frozen; three arms (`G-CWP-neg` the finding, `G-CWP-ctl` the control, `G-CWP-sanity` the fixture's own honesty check); fixture reused verbatim from `AUDIT-FINDINGS-2026-10-12-24GROUND-P44.md`; two mutants predicted for acceptance. | `OPEN-FINDINGS` **`24GROUND-P44`** (HIGH). The contradiction guard's threshold check can structurally never fire under the real entailer's wire contract — reproduced directly by this reviewer before authoring, independent of the prover's own measurement. |
| 2 | 2026-10-12 | **No CONTRACT text changed; recording a measurement at bind 3 (`D-31`/`D-33`'s repoint onto `gates/entail-pin/loadout-entail.json`, the rebuilt `24GROUND-P44`-fixed binary).** `G-CWP-neg`/`G-CWP-sanity` now PASS under the real backend for the first time (the probability fix this unit was filed against works). `G-CWP-ctl` — THE control this unit's own §3 table already named as the guard against "a fix that poisons on any second sentence at all" — now FAILS: `client.Entails` directly, no veto code involved, returns `LabelContradiction` at `prob=0.91` for `ctl_unrelated`'s own pair ("The seal holds." / "The quarterly report ships on Friday."). This is not the fix over-widening; it is the underlying NLI model's own Neutral/Contradiction miscalibration on topically-unrelated pairs, previously masked by the exact bug this unit fixes (the old binary's `probs[1]` reported entailment's own, usually-low, probability regardless of the true argmax, so `prob >= threshold` rarely fired for a true-but-irrelevant Contradiction label). Filed as `OPEN-FINDINGS` `24GROUND-P51` (HIGH) and `D-35` (`ops/conductor/DECISIONS-PENDING.md`). This unit's acceptance stays blocked — not on the probability wire (which now measurably works), but on `G-CWP-ctl` itself, which needs either a bound on `sentenceContradicts`, a model/threshold recalibration, or a topical-overlap precondition before this unit can be accepted. §5's two owed mutants are UNCHANGED in prediction; neither has been run, since the gate itself is not green. | `24GROUND-P51`, discovered while executing this unit's own already-directed bind-3 repoint, not a new scope decision. |
