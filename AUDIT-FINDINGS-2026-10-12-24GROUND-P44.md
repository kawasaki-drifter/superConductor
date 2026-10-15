# `24GROUND-P44` (HIGH) — the contradiction guard's own calibration proof used an input the real entailer can never produce

**PROVER PASS 206**, at HEAD `3d2a9a295` (previous pass: 205 at `8210ffc86`). Falsification target:
the two units accepted since pass 205 — `24GROUND-P41`/`G-BKP` (r258) and `24LIB-P1`/`G-LSR` (r257) —
plus the residuals `G-BKP`'s own `CONTRACT.md` §5 names but does not measure.

---

## Where

- `api/grounding/support.go:837-852` — `(Veto) sentenceContradicts`, the ONLY production call site that
  thresholds `grounding.LabelContradiction` (confirmed: `grep -rn LabelContradiction --include=*.go .`
  outside `_test.go` returns exactly three lines — the type's own definition, this one use, and
  `services/entail/client.go`'s label decoder).
- `api/grounding/support.go:845` — `poisoned := lab == LabelContradiction && prob >= v.Threshold`.
- `cmd/scd-entail/main.go:4,120` — the wire contract: `"prob" is the entailment probability` (file's own
  top doc comment), and `return labels[best], probs[1], false, nil` — `prob` returned is **always**
  `probs[1]` (the entailment-class softmax output), regardless of which class `best` (the label) is.
- `gates/grounding-veto-decision/g_dec_the_decision_test.go:44-54` — the ACCEPTED, mutant-certified gate
  (`G-DEC`, arm 3, "CONTRADICTION GUARD") that is cited as proof this guard works, and its mutant
  `gates/grounding-veto-decision/mutants/g-dec-contradiction-disabled.sh`.
- `gates/grounding-backend-parity/CONTRACT.md` §5(4) — the just-accepted `G-BKP`'s own named residual
  ("this unit does not certify `gates/grounding-support`'s contradiction axis under the real backend"),
  which names the gap as unmeasured for a *different*, narrower reason (mutant rot, `24CONF-P33`) than
  the one this finding measures.

## The property claimed

`docs/design/meaning-aware-veto.md:26` (U3, "the decision"): *"the chunk backs the claim iff SOME
sentence backs it AND NO sentence contradicts it (stricter contradiction guard)"* — a chunk that both
states a claim and contains a genuinely contradicting sentence must NOT be cited to ground that claim,
**regardless of which Entailer backend is installed** (the same `docs/00:105` model-independence `G-BKP`
itself was just built to restore for the frame/adjunct conditions).

`sentenceContradicts`'s own doc comment claims this guard IS live under the real backend and only "Inert
under the lexical stub, which never returns Contradiction" — i.e., it explicitly asserts the real-backend
half works.

## The effect measured

**It is mathematically impossible for `poisoned` to become true under the real entailer, except an
exact-tie floating-point edge case that never occurs in practice — confirmed by reading the wire contract,
then confirmed empirically.**

`cmd/scd-entail/main.go:109-120` computes `probs := softmax(logits)` over exactly three classes
(`contradiction, entailment, neutral`), picks `best := argmax(probs)` for the **label**, but always
returns `probs[1]` (the entailment class) as **prob**, independent of `best`. Since softmax outputs over
3 classes sum to 1 and are non-negative: if `label == contradiction` (i.e. `probs[0] >= probs[1]` and
`probs[0] >= probs[2]`, non-strict ties aside) and simultaneously `prob (== probs[1]) >= 0.5`, then
`probs[0] >= probs[1] >= 0.5` forces `probs[0] + probs[1] >= 1.0`, leaving `probs[2] <= 0` — only
satisfiable at the exact knife-edge `probs[0] == probs[1] == 0.5, probs[2] == 0`, and even then the
argmax loop's strict `>` comparison (`cmd/scd-entail/main.go:114`) keeps index 0 only if nothing scores
strictly higher, so this is a measure-zero event for continuous model outputs, not a real operating point.

**MEASURED directly, this box, real pinned artifacts (`ops/24RETR-P19-evidence/loadout-entail.json`,
the same `D-29` pins `gates/L3.8`/`G-BKP` use), disposable in-repo scratch package
(`zzprover206scratch/`, `CGO_ENABLED=1 go test`, deleted after, `git status --short` clean before and
after):**

1. **Raw sanity pairs put directly to `entail.Client.Entails`** (bypassing the veto, testing the helper's
   own wire output on textbook contradictions):

   | premise | hypothesis | label | prob |
   |---|---|---|---|
   | "The seal does not hold." | "The seal holds." | Contradiction | **0.0007** |
   | "The seal failed." | "The seal holds." | Contradiction | **0.0001** |
   | "The reactor is offline." | "The reactor is online." | Contradiction | **0.0004** |
   | "Valve B is closed." | "Valve B is open." | Contradiction | **0.0005** |

   Every one of these is argmax-correct (the model DOES recognise the contradiction) and every one would
   fail `prob >= 0.5` by three to four orders of magnitude. The label is right; the field the guard reads
   to decide whether to trust it is defined to mean something else.

2. **Through `grounding.ChunkBacksClaim` itself** — a two-sentence chunk, sentence 1 the claim verbatim
   (the trivial backing floor every accepted grounding unit already certifies), sentence 2 a probe
   designed to invite a real Contradiction verdict:

   | case | sentence 2 | real label | real prob | poisoned? |
   |---|---|---|---|---|
   | unrelated_topic | "The quarterly report ships on Friday." | Contradiction | 0.0107 | no |
   | same_subject_past_failure | "The seal failed during the 2019 pressure test." | Contradiction | 0.0001 | no |
   | direct_negation_same_subject | "The seal does not hold under peak load." | Contradiction | 0.0020 | no |
   | (4 more, Neutral/Entailment) | — | — | — | no |

   `ChunkBacksClaim` returned `true` (admitted, unpoisoned) in all 7 cases, lexical and real backend
   alike — not because the model failed to notice the contradictions (it labelled three of seven
   Contradiction correctly) but because `prob` for those rows never approached 0.5.

## Why the gate and its mutant both missed it

**This is `docs/06-AUDIT.md` §0's named failure mode exactly: a gate that observes a proxy, written by
the reviewer who shares the blind spot the proxy hides.** `gates/grounding-veto-decision` (`G-DEC`,
ACCEPTED, mutant-certified) is the gate that is supposed to certify this property. Its arm 3
("CONTRADICTION GUARD") and its one mutant (`g-dec-contradiction-disabled.sh`, which patches
`sentenceContradicts` to `return false` unconditionally and asserts the gate goes RED) both exercise the
guard through a **hand-built `scriptedEntailer` stub** that returns `grounding.LabelContradiction, 1, nil`
— `prob=1.0` paired with the Contradiction label. That pairing is exactly the one `cmd/scd-entail`'s own
wire contract can never produce (§-above: `probs[0]+probs[1] <= 1` forces `prob` toward 0 whenever label
is Contradiction). The gate is green and the mutant is a correct, named mutation of the *formula*
(`lab == LabelContradiction && prob >= threshold`) — but neither the gate's fixture nor its mutant ever
asks whether the real backend can supply the INPUT the formula needs to fire. The reviewer who wrote
`G-DEC`'s stub, and the reviewer who later wrote `G-BKP`'s CONTRACT §5(4) naming this axis as merely
"unmeasured… mutant rot" rather than structurally dead, both inherited the same assumption this probe
breaks: that a double's (label, prob) pair is a faithful stand-in for what the real helper returns. It
is faithful for the Entailment arm (`prob` IS the entailment probability there, so a stub pairing
`LabelEntailment, 0.9` is realistic) and silently unfaithful for the Contradiction arm (`prob` is *still*
the entailment probability, so pairing it with `LabelContradiction` manufactures a response that cannot
occur). Nothing in the gate suite puts a real `entail.Client` to `sentenceContradicts` — `G-BKP`'s own
census (the first unit to run the real backend against `ChunkBacksClaim` at all) never constructs a
chunk with a second, contradicting sentence, because its fixture is reused byte-for-byte from `G-FRC`/
`G-PRJ`, neither of which is a multi-sentence contradiction case.

## Reachability / blast radius

**Live on the appliance's own documented NORMAL boot path** (`cmd/scd/main.go`'s `activateEntail()`,
whenever a loadout's `entail` block or `SC_ENTAIL_*` is configured — not a rare or test-only state, the
same configuration `24GROUND-P41`'s own row already established is live wherever an operator has wired
the real entailer in, and `24L38-P3`'s row records an actual `/v1/ask` round trip on a dev instance with
it active). Any corpus chunk that states a claim in one sentence and is contradicted by a DIFFERENT
sentence of the SAME chunk (a superseded figure, a later correction, a retracted statement co-located in
one document section) will still ground and cite the stale/contradicted claim — the "stricter
contradiction guard" `docs/design/meaning-aware-veto.md` describes as part of U3's decision is not a
rare-case miss, it is **permanently unreachable**, under the real backend, for every chunk, for the life
of the process, by construction of the wire format — not a probabilistic near-miss that calibration could
tighten. The lexical backend's OWN inertness (never emits Contradiction at all) was already named and
accepted as a known limitation in `sentenceContradicts`'s doc comment; this finding is that the "real
backend" half of that same sentence — the half presented as the working case — is equally inert, for an
unrelated, independently-diagnosable reason, and nobody has said so.

Not a `24GROUND-P41`/`P42`-style frame/adjunct recombination — this is orthogonal to the fix `G-BKP` just
certified; `G-BKP`'s mutant pass says nothing about it one way or the other (§5(4) excludes it), and
nothing in this finding touches `G-BKP`'s own `BKP-1`/`BKP-2` properties.

## Cleared, not disputed

- `ChunkBacksClaim`'s ADMIT-side behaviour (sentence 1, the trivial verbatim floor) was unaffected in all
  7 probe cases and all 4 raw sanity pairs — the finding is specific to the poisoning path, not a general
  real-backend regression.
- The Entailment arm of the same mechanism (`ChunkEntailmentScore`/`sentenceScore`/`factScore`, every
  `lab == LabelEntailment && prob >= threshold` check) is NOT affected — `prob` genuinely IS the
  entailment probability there, so that comparison is well-formed. This is specific to the one place the
  code thresholds a DIFFERENT label against the entailment probability.
- Did not find a case where the real backend's Contradiction label carried a HIGH `prob` value — tested
  across 11 varied pairs (unrelated topic, same-subject negation, numeric correction, same-subject past
  tense, heading-fragment noise, direct textbook negation); the §-above math already explains why none
  ever will, short of the knife-edge tie.

## Shape of the fix (a property, not code)

`sentenceContradicts` needs the CONTRADICTION class's own probability, not the entailment class's. That
value is not currently on the wire at all (`cmd/scd-entail`'s `response{Label, Prob}` has exactly one
float field, documented as the entailment probability) — the fix is a wire-contract change (e.g. a second
field, `ContradictionProb`, or renaming the single field's meaning to "the winning label's own
probability" and auditing every existing consumer of `prob` against THAT new meaning instead of the
current implicit "it's always the entailment one"), gated with a fixture built from REAL
`entail.Client.Entails` output on a genuine contradiction pair (as above) asserting poisoning actually
fires — never a hand-built stub asserting the formula alone. Any gate asserting this property must run
the real backend at least once, the same discipline `G-BKP-real` just established for the frame/adjunct
axis.

## Probe classes run this pass

1. Orientation: commits since pass 205, identifying the two newly-accepted units and re-reading `G-BKP`'s
   CONTRACT.md in full, including its named residuals.
2. Direct-execution falsification of `G-BKP`'s own CONTRACT §5(4) residual (the contradiction axis) via a
   disposable scratch package hitting the REAL entailer, not a stub — the exact instrument `G-BKP` itself
   used for the frame/adjunct axis, applied one level further.
3. Root-cause read of `cmd/scd-entail/main.go` once the empirical near-zero probabilities looked too
   uniform to be calibration noise — confirmed structural, not probabilistic, via the softmax-sums-to-1
   argument.
4. Cross-check against the ACCEPTED gate (`G-DEC`) that is supposed to certify this property, to find WHY
   it reads green — confirmed its stub fixture encodes the impossible pairing.
5. Standing-tripwire re-execution (citations/lineage/G0.9) before and after; `just tripwire` run in the
   background this pass, see `AUDIT-LOG.md` entry for the result.

## Tripwires

Citations: `violations=0` (`cited=409 resolving=404`). Lineage: `violations=0` (`files=411`). `TestG09`:
pass. `just tripwire`: see this pass's `AUDIT-LOG.md` entry. Standing LIVE-hardware tripwires:
UNREACHABLE-PER-ROUND, unchanged from every prior pass since 187.

## Not run / gap named

- Whether the SAME prob-is-always-entailment contract affects any OTHER consumer that might read a
  Neutral-labelled response expecting a neutral-class confidence — checked by reading (`zeroReasonTracker`
  only ever carries `prob` through for logging, never thresholds a Neutral label against it), not
  separately measured on the box.
- The exact knife-edge tie case (`probs[0]==probs[1]==0.5` exactly) was not attempted — forcing it would
  require crafting an adversarial input against the live model's logits, out of scope for this pass and
  not operationally relevant (if it ever occurred, poisoning WOULD correctly fire — the defect is the
  overwhelming non-tie case, not the tie).
