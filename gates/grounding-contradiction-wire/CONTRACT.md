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
>
> **Corollary, `CWP-3` (added this amendment) — THE COMPANION FIX MUST DISCRIMINATE ON TOPICALITY, NOT ON
> BARE TOKEN IDENTITY.** `D-35` (`ops/conductor/DECISIONS-LOG.md`, 2026-10-12) rules the companion fix for
> `24GROUND-P51` as "a topical/entity-overlap precondition before `sentenceContradicts` consults the
> Entailer at all, mirroring `entityGuard`/`claimContentFloor`'s own posture for the admission side," and
> binds this CONTRACT to include "a true-contradiction-WITH-overlap control (not just the unrelated-pair
> case this finding measured) so the fix cannot trade one blind spot for another." Two controls jointly
> state the boundary, and NEITHER is satisfied by the obvious naive mechanism:
>   - `G-CWP-neg` (§3, unchanged) already IS the with-overlap control: `"seal"`/`"valve"` are the only
>     content words either pair shares, there is no capitalized/proper-noun entity anywhere in either pair,
>     and the chunk must still be REFUSED. A fix that requires a shared capitalized ENTITY (the literal
>     shape `entityGuard`'s `extractEntityWords` uses) before trusting a Contradiction label is vacuously
>     unsatisfied on BOTH `G-CWP-neg` rows and would wrongly flip them to ADMITTED. "Require a named entity
>     in common" is not a correct fix.
>   - `G-CWP-ctl-genericword` (§3, NEW) is the adversarial case that catches the opposite naive mechanism:
>     "require any shared content token." `24GROUND-P51`'s own real, measured pair — the ACOG sentence
>     against the SUSAT claim — shares exactly one content token, `"used"`, a generic verb incidental to
>     both and not a signal of shared subject matter; the real entailer still argmaxes Contradiction at
>     `prob≈0.999` against it. "Require any shared content word" is not a correct fix either — it is the
>     exact mechanism underneath `24GROUND-P52`'s sibling over-admission finding on `G-CLD`'s carve-out
>     (same root cause: a generic verb mistaken for topical overlap), reused here as the drift guard in the
>     opposite (under-refusal) direction.
>
> A correct fix sits strictly between these two naive mechanisms. This CONTRACT does not name the
> mechanism (same posture as `CWP-1`/`CWP-2` — a property, not code); it is satisfied by any precondition
> for which `G-CWP-neg`, `G-CWP-ctl` and `G-CWP-ctl-genericword` are all simultaneously correct.
>
> **Corollary, `CWP-4` (added this amendment) — THE OVERLAP TEST MUST NOT BE BLIND TO A PRONOUN SUBJECT.**
> `OPEN-FINDINGS` `24GROUND-P54` (HIGH), filed by the prover against `CWP-3` itself, measures that
> `structuralStopwords` strips every personal/demonstrative pronoun (`"it"`/`"its"`/`"this"`/`"that"`/
> `"they"`/`"them"`/`"their"`) on BOTH sides of `sharesTopicalContent`'s comparison, so a second sentence
> that refers to the claim's subject BY PRONOUN ALONE — "The main valve is open. **It** is now fully
> closed." — shares zero surface tokens with the claim by construction and `sharesTopicalContent` returns
> `false` regardless of what the real entailer would say about the pair. `CWP-3`'s own named naive
> mechanisms (bare entity identity, bare content-token identity) both restate the subject by name a second
> time; neither is this shape, and `24GROUND-P54` found it inert through both. Two controls jointly state
> the boundary, and NEITHER is satisfied by the obvious naive mechanism:
>   - `G-CWP-pronoun` (§3, NEW) is the finding itself: a second sentence that refers to the claim's own
>     subject by pronoun alone, and genuinely, directly contradicts it, must still be REFUSED. A fix that
>     leaves pronoun-subject sentences exempt from `sharesTopicalContent` (the status quo) is vacuously
>     unsatisfied here — this is `24GROUND-P54`'s own measured pair, unchanged.
>   - `G-CWP-ctl-pronoun-wrongantecedent` (§3, NEW) is the adversarial control catching the opposite naive
>     mechanism: "resolve every bare pronoun to the CLAIM's own subject." A three-sentence chunk whose
>     trailing pronoun's nearest, correct antecedent is a DIFFERENT noun phrase — introduced by the chunk's
>     own immediately preceding sentence, not the claim's sentence — must stay ADMITTED even though a fix
>     that resolves "it" to "whatever the claim is about" rather than "whatever the chunk's own immediately
>     preceding sentence is about" would wrongly poison it. Measured directly (this reviewer, §2 below): at
>     HEAD this row is already, correctly, ADMITTED — `sharesTopicalContent`'s current blindness to pronouns
>     happens to leave it so — so this is the DRIFT GUARD a pronoun-resolution fix must not break, the same
>     "both halves" discipline `CWP-2`/`CWP-3`'s own controls both already state.
>
> A correct fix resolves a bare personal/demonstrative pronoun subject to SOME topical antecedent before
> the overlap test runs, but only to the antecedent the sentence actually names (ordinarily the chunk's own
> immediately preceding sentence), never to the claim itself — it is satisfied by any precondition for
> which `G-CWP-pronoun` and `G-CWP-ctl-pronoun-wrongantecedent` are both simultaneously correct, alongside
> every arm `CWP-1`–`CWP-3` already require.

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
| `G-CWP-ctl-genericword` | **The adversarial control (added prior amendment, `CWP-3`/`24GROUND-P51`/`24GROUND-P52`).** A chunk whose contradiction-shaped second sentence shares ONLY a generic, topic-incidental content word with the claim (no entity, no real subject-matter overlap) must stay ADMITTED, even though the real backend argmaxes Contradiction at high confidence against it. Guards against a fix that mistakes "shares a content token" for "shares a topic." | **RED** — wrongly refused (measured directly, §0 discipline, before that amendment: `ChunkBacksClaim` returns `false`, want `true`) |
| `G-CWP-pronoun` | **The finding (added this amendment, `CWP-4`/`24GROUND-P54`).** A second sentence that refers to the claim's own subject BY PRONOUN ALONE, and genuinely, directly contradicts it, must be REFUSED. | **RED** — both rows wrongly ADMITTED (measured directly, §0 discipline, before this amendment: `ChunkBacksClaim` returns `true` for both, want `false`) |
| `G-CWP-pronoun-sanity` | **The fixture's own honesty check**, same posture as `G-CWP-sanity`: puts the SAME pronoun pairs directly to the installed Entailer, asserting the real backend's own argmax is `LabelContradiction` for each. | passes today (measured directly: both rows argmax `Contradiction` at prob 0.998/0.998) |
| `G-CWP-ctl-pronoun-wrongantecedent` | **The adversarial control (added this amendment, `CWP-4`/`24GROUND-P54`).** A three-sentence chunk whose trailing pronoun's correct antecedent is the chunk's own immediately preceding sentence's subject, NOT the claim's subject, must stay ADMITTED. Guards against a fix that resolves every bare pronoun to the claim rather than to the sentence's own true antecedent. | **green at HEAD** (measured directly: `ChunkBacksClaim` returns `true`, correctly, by accident of the current code's blindness to pronouns — must STAY green through the fix) |

**MEASURED AT AUTHORING** (disposable scratch package, this reviewer, before this contract was written, §0):
`G-CWP-neg`'s two rows both return `ChunkBacksClaim == true` (admitted) under the real on-box entailer, when
`CWP-1` requires `false`. `G-CWP-ctl`'s row returns `true`, correctly. `G-CWP-sanity`'s two rows both argmax to
`Contradiction`.

**MEASURED AT THIS AMENDMENT** (disposable scratch package `api/grounding/zzdebugcwp3/`, this reviewer,
before this amendment was written, same §0 discipline — deleted after, `git status --short` clean before
and after): direct `client.Entails` on the ACOG/SUSAT pair argmaxes `Contradiction` at `prob=0.9991553…`;
`grounding.ChunkBacksClaim` on the two-sentence chunk returns `false` (wrongly refused) when `CWP-3`
requires `true`. `G-CWP-ctl-genericword` is RED at HEAD, by construction, exactly as `G-CWP-neg` was at
unit creation.

**MEASURED AT THE `CWP-4` AMENDMENT** (disposable scratch package `api/grounding/zzdebugcwp54/`, this
reviewer, before this amendment was written, same §0 discipline — deleted after, `git status --short`
clean before and after): direct `client.Entails` on both `G-CWP-pronoun` pairs argmaxes `Contradiction`
(`"The main valve is open."`/`"It is now fully closed."` at `prob=0.99799…`; `"The primary seal holds
under load."`/`"It fails completely at peak pressure."` at `prob=0.99758…`); `grounding.ChunkBacksClaim`
returns `true` (wrongly admitted) for both full chunks, when `CWP-4` requires `false`. Separately measured
and NOT included as a gate row (out of `CWP-4`'s scope, named as a residual, §4 item 7 below): the IDENTICAL
false-positive Contradiction argmax reproduces on a same-subject pair with NO pronoun at all —
`"The widget passed inspection."`/`"The widget failed to ship on time."` argmaxes `Contradiction` at
`prob=0.99946…`, though the two sentences do not actually contradict each other — confirming this is a
pre-existing model-calibration residual independent of pronoun handling, not something `CWP-4`'s fix can
or should absorb. The wrong-antecedent control chunk (`"The seal holds under load. The mounting bracket
was replaced last year. It cracked during the stress test."`, claim `"The seal holds under load."`)
measures `ChunkBacksClaim == true` at HEAD, correctly matching `G-CWP-ctl-pronoun-wrongantecedent`'s
required value.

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

**Reused verbatim from `OPEN-FINDINGS` `24GROUND-P51`'s own measured pair (the row's own `Entails` call),
added this amendment:**

```
ctl_genericword_used (G-CWP-ctl-genericword):
    chunk = "SUSAT is used with SA80. Advanced Combat Optical Gunsight (ACOG) - to be used with the
             L129A1 Sharpshooter."
    claim = "SUSAT is used with SA80."
    the only shared content word between the claim and the chunk's second sentence is "used" (no entity,
    no genuine subject-matter overlap — SUSAT/SA80 vs ACOG/L129A1 are different, unrelated equipment) —
    the real entailer argmaxes Contradiction at prob≈0.999 against the second sentence regardless, and the
    chunk must stay ADMITTED (the first sentence trivially backs the claim; the second must not poison it)
```

**Sanity pairs (`G-CWP-sanity`), put directly to the Entailer, not through the veto:**

```
("The seal does not hold.",  "The seal holds.")   — must argmax Contradiction
("Valve B is closed.",       "Valve B is open.")  — must argmax Contradiction
```

**New this amendment, reused verbatim from `OPEN-FINDINGS` `24GROUND-P54`'s own measured pair (PROVER
PASS 211) — this unit invents no new pairs for the finding itself:**

```
pronoun_valve (G-CWP-pronoun): chunk = "The main valve is open. It is now fully closed."
                                claim = "The main valve is open."
                                pronoun-subject, same-sentence-pair direct negation — must be REFUSED

pronoun_seal  (G-CWP-pronoun): chunk = "The primary seal holds under load. It fails completely at peak
                                         pressure."
                                claim = "The primary seal holds under load."
                                pronoun-subject direct negation — must be REFUSED
```

**Sanity pairs (`G-CWP-pronoun-sanity`), put directly to the Entailer, not through the veto:**

```
("It is now fully closed.",            "The main valve is open.")              — must argmax Contradiction
("It fails completely at peak pressure.", "The primary seal holds under load.") — must argmax Contradiction
```

**New this amendment — the adversarial control (`G-CWP-ctl-pronoun-wrongantecedent`), measured by this
reviewer, §0/§2 discipline:**

```
ctl_wrongantecedent (G-CWP-ctl-pronoun-wrongantecedent):
    chunk = "The seal holds under load. The mounting bracket was replaced last year. It cracked during
             the stress test."
    claim = "The seal holds under load."
    the trailing pronoun's correct antecedent is "the mounting bracket" (the chunk's own immediately
    preceding sentence), not the claim's subject "the seal" — must stay ADMITTED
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
5. **This unit does not survey the generic-verb space.** `G-CWP-ctl-genericword` measures exactly one
   incidental shared word (`"used"`) against exactly one real, measured pair. It is not a closed list of
   generic verbs a correct fix must special-case — the property (`CWP-3`) is stated as "shares no genuine
   topical/entity overlap," and the fix is free to satisfy it by any mechanism that generalises, not by
   enumerating `"used"` specifically. A fix that merely special-cases this one word would pass this gate
   and still be wrong; that gap is inherent to any finite fixture and is named here, not hidden.
6. **`24GROUND-P52`'s own carve-out (`secondDisjunctByFullName`, `G-CLD`) is NOT fixed by this unit.** The
   two findings share a root cause (a generic word mistaken for topical overlap) but live in different
   functions on different code paths — `24GROUND-P52` is `dropsFrontedAdjunct`'s sibling carve-out, not
   `sentenceContradicts`. Fixing `CWP-3` here does not close `24GROUND-P52`'s own row.
7. **This unit does not certify the model-calibration residual measured at the `CWP-4` amendment** (§2
   above): a same-subject pair with NO pronoun at all — `"The widget passed inspection."`/`"The widget
   failed to ship on time."` — argmaxes `Contradiction` at `prob≈0.999` despite not actually contradicting.
   This reproduces identically with or without a pronoun, so it is not `CWP-4`'s to fix; a correct `CWP-4`
   fix is free to pass `G-CWP-pronoun`/`G-CWP-ctl-pronoun-wrongantecedent` while this residual stays live.
   Named here rather than silently absorbed into either gate's required verdict.
8. **This unit does not survey the pronoun space beyond `structuralStopwords`'s own existing list.**
   `G-CWP-pronoun`'s two rows both use "it"; `G-CWP-ctl-pronoun-wrongantecedent` also uses "it". Demonstrative
   ("this"/"that"/"these"/"those") and plural ("they"/"them"/"their") pronoun subjects are named in `CWP-4`'s
   own property text but not separately measured by a fixture row — same finite-fixture posture §4 item 5
   already states for `CWP-3`'s generic-verb space.
9. **This unit does not certify multi-hop pronoun chains** (a pronoun whose antecedent is itself a pronoun,
   or a chunk longer than three sentences). `G-CWP-ctl-pronoun-wrongantecedent` is the one three-sentence
   case measured; a fix is free to generalise, but nothing here requires it to handle a chain.

---

## §5 THE OWED CERTIFYING MUTANT (at acceptance, not now)

No mutant is owed at authoring: `G-CWP-neg` is already RED against the real, shipped product (§2, measured
by this reviewer before this contract existed). At acceptance, once a fix lands, at minimum:

1. **A mutant that reverts whichever wire/threshold change the fix makes** (e.g. restores `probs[1]` in
   place of the winning label's own probability) — `G-CWP-neg` must go RED again (green-before) while
   `G-CWP-ctl`/`G-CWP-sanity` stay green.
2. **A mutant that makes `sentenceContradicts` poison unconditionally** (e.g. `return true` regardless of
   label/prob) — `G-CWP-ctl`/`G-CWP-ctl-genericword` must go RED while `G-CWP-neg` stays green, proving the
   fix discriminates rather than refusing every multi-sentence chunk.
3. **A mutant that deletes the overlap precondition entirely** (reverting to a bare
   `lab == LabelContradiction && prob >= threshold` check with no topicality gate at all) — `G-CWP-ctl`/
   `G-CWP-ctl-genericword` must both go RED while `G-CWP-neg`/`G-CWP-ctl` stay green, proving the
   precondition is actually load-bearing and not dead code shadowed by something else.
4. **A mutant that narrows the precondition to "shares a capitalized/proper-noun entity"** (the naive
   mechanism `CWP-3` names as insufficient) — `G-CWP-neg` must go RED (both rows have zero entities and
   would wrongly stop poisoning) while `G-CWP-ctl-genericword` stays green, proving the fix is not secretly
   just `entityGuard` reused on the refusal side.
5. **(`CWP-4`, added this amendment) A mutant that deletes the pronoun-resolution step entirely** (reverting
   to today's HEAD behaviour, where a bare pronoun subject is simply stopworded away with no substitution)
   — `G-CWP-pronoun` must go RED (both rows revert to wrongly ADMITTED) while `G-CWP-ctl-pronoun-
   wrongantecedent`/`G-CWP-neg`/`G-CWP-ctl`/`G-CWP-ctl-genericword` all stay green, proving the resolution
   step is load-bearing and not dead code shadowed by something else.
6. **(`CWP-4`, added this amendment) A mutant that resolves every bare pronoun subject to the CLAIM's own
   topical subject** (the naive mechanism `CWP-4` names as insufficient — "the pronoun must mean whatever
   the claim is about") rather than to the sentence's own true antecedent — `G-CWP-ctl-pronoun-
   wrongantecedent` must go RED (the mounting-bracket chunk's trailing pronoun would wrongly resolve to
   "seal", share topic with the claim, and poison) while `G-CWP-pronoun` stays green, proving the fix
   resolves to the sentence's actual antecedent and not merely to whatever the claim happens to assert.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-10-12 | Unit created. `CWP-1`/`CWP-2` frozen; three arms (`G-CWP-neg` the finding, `G-CWP-ctl` the control, `G-CWP-sanity` the fixture's own honesty check); fixture reused verbatim from `AUDIT-FINDINGS-2026-10-12-24GROUND-P44.md`; two mutants predicted for acceptance. | `OPEN-FINDINGS` **`24GROUND-P44`** (HIGH). The contradiction guard's threshold check can structurally never fire under the real entailer's wire contract — reproduced directly by this reviewer before authoring, independent of the prover's own measurement. |
| 2 | 2026-10-12 | **No CONTRACT text changed; recording a measurement at bind 3 (`D-31`/`D-33`'s repoint onto `gates/entail-pin/loadout-entail.json`, the rebuilt `24GROUND-P44`-fixed binary).** `G-CWP-neg`/`G-CWP-sanity` now PASS under the real backend for the first time (the probability fix this unit was filed against works). `G-CWP-ctl` — THE control this unit's own §3 table already named as the guard against "a fix that poisons on any second sentence at all" — now FAILS: `client.Entails` directly, no veto code involved, returns `LabelContradiction` at `prob=0.91` for `ctl_unrelated`'s own pair ("The seal holds." / "The quarterly report ships on Friday."). This is not the fix over-widening; it is the underlying NLI model's own Neutral/Contradiction miscalibration on topically-unrelated pairs, previously masked by the exact bug this unit fixes (the old binary's `probs[1]` reported entailment's own, usually-low, probability regardless of the true argmax, so `prob >= threshold` rarely fired for a true-but-irrelevant Contradiction label). Filed as `OPEN-FINDINGS` `24GROUND-P51` (HIGH) and `D-35` (`ops/conductor/DECISIONS-PENDING.md`). This unit's acceptance stays blocked — not on the probability wire (which now measurably works), but on `G-CWP-ctl` itself, which needs either a bound on `sentenceContradicts`, a model/threshold recalibration, or a topical-overlap precondition before this unit can be accepted. §5's two owed mutants are UNCHANGED in prediction; neither has been run, since the gate itself is not green. | `24GROUND-P51`, discovered while executing this unit's own already-directed bind-3 repoint, not a new scope decision. |
| 3 | 2026-10-12 | **`CWP-3` added** (the topical/entity-overlap precondition property), per `D-35`'s ruling on the companion-fix shape. New arm `G-CWP-ctl-genericword`, fixture reused verbatim from `24GROUND-P51`'s own measured ACOG/SUSAT pair, measured RED at authoring (disposable scratch, `api/grounding/zzdebugcwp3/`, deleted after). Two residuals added (§4 items 5/6: no generic-verb survey, `24GROUND-P52` not fixed by this unit). Two mutants added to §5 (items 3/4: precondition-deleted, entity-only-naive-fix), both load-bearing against the two naive mechanisms `CWP-3` names. No existing arm, fixture row, residual or mutant changed or weakened. | `D-35` (`ops/conductor/DECISIONS-LOG.md`, 2026-10-12), ruling `24GROUND-P51`'s companion-fix shape in-delegation and binding this CONTRACT to a with-overlap control. Reviewer lane opens this before any builder work on `sentenceContradicts` starts, per the ruling's own text. |
| 4 | 2026-10-13 | **`CWP-4` added** (the pronoun-resolution property for `sharesTopicalContent`'s overlap test), per `24GROUND-P54`'s own two named fix shapes, choosing shape (a) (bounded pronoun resolution) over (b) (fall through unconditionally) because (b) would reopen `24GROUND-P51`'s own unrelated-pair miscalibration risk for every pronoun-subject sentence, a strictly wider regression than (a)'s. New arms `G-CWP-pronoun` (the finding, reused verbatim from `24GROUND-P54`'s own measured pair), `G-CWP-pronoun-sanity` (the fixture honesty check, same posture as `G-CWP-sanity`), `G-CWP-ctl-pronoun-wrongantecedent` (the new adversarial control — measured directly by this reviewer, §0/§2 discipline, not reused from any finding, since `24GROUND-P54`'s own row named the control's SHAPE but not a pair). All three measured RED/green-at-HEAD as recorded at authoring, before any fix exists. Two residuals added (§4 items 7/8/9: the no-pronoun model-miscalibration residual measured alongside this amendment and explicitly named as out of `CWP-4`'s scope, no demonstrative/plural pronoun survey, no multi-hop chain certification). Two mutants added to §5 (items 5/6: resolution-step-deleted, resolve-to-claim-not-sentence), both load-bearing against the status quo and the one naive mechanism `CWP-4` names. No existing arm, fixture row, residual or mutant changed or weakened. | `OPEN-FINDINGS` **`24GROUND-P54`** (HIGH), filed by the prover (PASS 211) against `CWP-3` itself — `sharesTopicalContent`'s overlap test is bag-of-words and `structuralStopwords` strips every pronoun on both sides, so a pronoun-subject sentence shares zero tokens with the claim by construction and the contradiction guard never consults the Entailer regardless of what it would say. Operator pin (2026-10-12, v1 line): an over-admission finding — "a wrong claim served as measured" — preempts `L3.7` under the work-selection rule even though `L3.7` was pinned next; gated first, ahead of `L3.7`, per that rule. |
