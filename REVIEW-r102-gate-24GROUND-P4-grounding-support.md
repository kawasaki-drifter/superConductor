# REVIEW r102 — GATE `24GROUND-P4`: a lexical overlap is not a support relation

**HEAD at pass:** `63ce57d1` (prover round 5). **Phase:** §4 GATE — the OPEN, REVIEWER-lane frontier row
`24GROUND-P4` (HIGH, prover pass 127). No builder work was pending acceptance (the commits since r101 are the
r101 accept and two out-of-loop prover passes, both NO-NEW-FINDING). So this pass gates the live reviewer-lane
finding, gate-first, exactly as an unbuilt frontier unit.

## What I did

- **New unit `gates/grounding-support` (`G-SUP`).**
  - `CONTRACT.md` — freezes `SUP-1` (the veto delivers *"the chunk backs the claim"*, not *"some tokens
    overlap"*) and an exported seam `grounding.ChunkBacksClaim(chunkText, claim string) bool` as the ONE home
    of the veto. Records the argument for freezing a HOW, the wiring obligation, the operator boundary, and
    the owed acceptance mutant.
  - `g_sup_a_lexical_overlap_is_not_a_support_relation_test.go` (`//go:build gate`) — drives the seam over the
    finding's own six measured `(chunk, claim)` pairs: four contradictions (negation, wrong-number,
    wrong-entity, inverted-relation) must return `false`; the supported control must return `true`; one
    unrelated control returns `false`.
- **No mutant written.** Per the missing/wrong-check pattern (`REVIEW-r97`/`REVIEW-r98`): the defect *is* that
  the veto admits contradictions, so none is owed at authoring. The owed certifying mutant (weaken
  `ChunkBacksClaim` to `return true` → the four arms red) is recorded in CONTRACT §4 for acceptance.

## The RED verification (verbatim)

```
$ go test -tags gate -run TestGSUP -count=1 ./gates/grounding-support/
# superconductor/gates/grounding-support [superconductor/gates/grounding-support.test]
gates/grounding-support/g_sup_a_lexical_overlap_is_not_a_support_relation_test.go:92:20: undefined: grounding.ChunkBacksClaim
FAIL	superconductor/gates/grounding-support [build failed]
```

The gate reds with **exactly one** error — the frozen seam is undefined — which is the correct gate-first
starting state (`gates/README.md`): the veto lives in `package main`'s unexported `verbEngine` where no gate
can reach it, so the gate cannot compile until the builder relocates it. `go build ./...` (no gate tag) is
clean; `go build ./api/grounding/` is clean; **zero product change**, so no D0 owed and `--exam-residue` rc 0
before and after.

## Why this shape (the seam, not a livegate)

The finding's effect was MEASURED two ways: end-to-end through the live model (nondeterministic — the model
had to also misattribute) and, deterministically, "the product veto in isolation — `go test` against the real
`supportsClaim`". Only the second can certify a per-line mutant on the upgrade. But `supportsClaim` is
`package main`, unreachable from any gate — the **verb-cite situation exactly** (`24CITE-P1`: "the rule lived
inline in `cmd/scd`'s unexported `verbEngine` … which is how a HIGH survived with eleven gates around it").
So I mirrored verb-cite's resolution: freeze an exported home (`grounding.ChunkBacksClaim`, beside `CanCiteAs`
which governs the very `measured` transition it authorizes) and gate the seam's real decision. `attribute.go`
already imports `api/grounding`, so no cycle and no new dependency.

**The seam's bool IS the effect, given the frozen wiring.** The `measured` upgrade fires only when the veto
returns true (`attribute.go` — the sole product-side backstop). I did not, and could not from an external
package, gate the wiring itself; that is a frozen obligation checked at acceptance (read + the owed wiring
mutant), the same seam/wiring split `gates/verb-cite` carries.

## Uncontaminated authoring — recorded so my eligibility is auditable

I read the veto's **signature** and its **call site** (`attribute.go:43-76`, the orchestration needed to name
the seam) and stopped at the doc comment above `supportsClaim`. I did **not** read `supportsClaim`'s body
(`:102-117`, the token-overlap algorithm, the `>= 0.6` threshold, the stopword set). The gate is shaped by the
PROPERTY (`docs/00` §2) and the finding's measured pairs, not by the overlap math — so a fix cannot be a fix
that merely dodges my specific inputs. Everything I know about the algorithm is what the OPEN-FINDINGS row body
and AUDIT-127 §1 already state.

## The operator boundary (honoured, not decided)

The finding's operator note is explicit: whether the `ungrounded → measured` upgrade should exist at all is
Dave's (`docs/00:115`), and I do not reopen it. This gate constrains the veto **only if the upgrade exists**;
if a sound air-gapped veto proves unreachable and Dave removes the upgrade, `attribute.go` stops calling the
seam and the unit is retired with a recorded reason — it is not weakened. The row is `OPEN` (not `HELD`), and
what I gate — *the code delivers the property the decision named* — is the gateable half the finding routed to
the REVIEWER lane. I did not edit `OPEN-FINDINGS.md`; Dave sets Status.

## The prover was right about

- **The gate axis.** `G1.3m` measures UNDER-grounding (false negatives); this is OVER-grounding (false
  positives) — the opposite error axis, structurally invisible to the existing gate, and its own anti-laundering
  guard checks citation PRESENCE, never citation TRUTH. A fresh unit is correct; amending L1.3 would not have
  reached it.
- **The unreachability being the root cause.** "The one line that turns `ungrounded` into `measured` … lives
  where no gate can reach it." That is the verb-cite lesson recurring, and freezing a home is the only
  structural fix.

## My own risk, named

The four contradiction arms include **inverted-relation**, which the finding lists in its measured table but
NOT in the "at minimum (i)/(ii)/(iii)" set (negation, number, entity). It is the hardest to satisfy with an
air-gapped heuristic. I gated it anyway because it is a genuine non-entailment the finding measured being
laundered, and under-gating a measured HIGH is the larger error. If the builder finds it infeasible
air-gapped, CONTRACT §2 already routes that to Dave (the "can the upgrade be sound at all" question) rather
than to a weakening of this gate — the honest escalation, not a quiet trim. Flagging it so a future round reads
a decision that was made deliberately.

## State handed to the builder

`gates/grounding-support` is RED (non-compiling) and IS the specification: implement
`grounding.ChunkBacksClaim` with an entailment-approximating veto, wire `attribute.go`'s `measured` upgrade to
it as the sole backstop, and leave no lexical veto beside it. Green when the four contradictions return
`false` and the supported control returns `true`. The owed certifying mutant and the wiring mutant are named
in CONTRACT §4 for the acceptance pass.
