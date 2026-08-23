# CONTRACT — `gates/grounding-support` (`G-SUP`) — A LEXICAL OVERLAP IS NOT A SUPPORT RELATION

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P4` (HIGH, prover pass 127), BEFORE any fix exists.**
Read `AUDIT-FINDINGS-2026-08-12-PROVER127.md` §1 for the measurement; this contract does not restate it.
`docs/00-PRODUCT.md:47,50,105,115` govern. This gate is RED at authoring — it does not compile at HEAD, which
is the correct starting state (`gates/README.md`) — and that is the builder's specification.

**Uncontaminated authoring.** The finding is a defect inside the `24GROUND-P2` F1 class-upgrade (operator-
decided, `docs/00` decision log 2026-08-11). This unit was authored by a reviewer who did **not** read
`supportsClaim`'s body (`cmd/scd/attribute.go:102-117`, the token-overlap algorithm). The prover's own
measurement of that body is quoted in AUDIT-127 §1 and is the row body; the gate is shaped by the PROPERTY
(`docs/00` §2), not by the overlap math. The reviewer read only the veto's SIGNATURE and its call site
(`attribute.go:43-76`) — the orchestration needed to name the seam — and stopped at the doc comment above
`supportsClaim`.

**Why a new unit and not an amendment to `gates/L1.3`.** `G1.3m` (the grounding livegate) measures the
UNDER-grounding rate — how often a true fact comes back `ungrounded`. This finding is OVER-grounding: a false
claim promoted to `measured`. That is the opposite error axis (AUDIT-127 §1 "WHY THE GATE MISSES IT"), and a
gate that counts false negatives is structurally blind to false positives. A fresh directory also keeps a
gate-first RED unit from taking an accepted unit's other gates down with it.

---

## §1 THE PROPERTY — `SUP-1`

`docs/00-PRODUCT.md:47` (IMMUTABLE): *"no input yields a **measured**, cited fabrication … holds regardless of
who asks."* `:50`: *"**Provenance classes never launder.**"* `:105`: the guarantee is *"model-independent."*
The `24GROUND-P2` acceptance (`:115`, operator-decided) rests the new `ungrounded → measured` upgrade on ONE
clause: *"the model asserts, the product **VETOES** — **the chunk must back the claim** — and on success the
class upgrades to `measured`."*

> **SUP-1 — THE VETO DELIVERS "THE CHUNK BACKS THE CLAIM", NOT "SOME OF THE CLAIM'S TOKENS APPEAR IN THE
> CHUNK".** A claim that **contradicts** the chunk it is cited to is NOT backed by it, and MUST NOT be admitted
> as backing it. When the veto refuses to admit the claim, the `measured` upgrade does not fire (the claim
> stays `ungrounded`, or is dropped). The minimum set of contradictions is the finding's measured set: a
> **negation** of the chunk, a **substituted number**, a **substituted entity**, and an **inverted relation**.
> Symmetrically, a claim the chunk genuinely states IS admitted — the veto is not "refuse everything".

The property is entailment-ish, not overlap: lexical token-overlap is a necessary-not-sufficient signal, and
the shipped threshold (`>= 0.6`) makes it sufficient, which is the defect.

---

## §2 FROZEN — the seam, and why a HOW is frozen

`SUP-1` is decided in ONE function's worth of logic, and today that logic lives inline in `cmd/scd`'s
unexported `verbEngine` (`attribute.go:73` — `if !supportsClaim(byID[id], c.Text) { continue }`), in
`package main`. **No gate in this tree can reach it** — the same unreachability that let `24CITE-P1` survive
eleven gates (`gates/verb-cite/CONTRACT.md` §2). So this contract freezes **where the veto lives**, in the
same move `24CITE-P1` and `24GROUND-P1` made when they gave a rule one reachable home:

```go
// api/grounding
//
// ChunkBacksClaim reports whether chunkText actually STATES the fact the claim asserts — the veto the
// measured-cite upgrade rests on (docs/00-PRODUCT.md:115). It is the ONE home of that decision.
//
// It must approximate ENTAILMENT, not lexical overlap: a claim that CONTRADICTS the chunk (a negation of
// it, a substituted number, a substituted entity, an inverted relation) is NOT backed by it and returns
// false, EVEN WHEN most of the claim's tokens appear in the chunk. A claim the chunk genuinely states
// returns true. A lenient veto that admits an egregiously wrong assertion is exactly the defect this
// function exists to remove (24GROUND-P4).
//
//	chunkText  the cited corpus chunk's text — the SOURCE the claim would be grounded in.
//	claim      the model's claim, self-classed ungrounded, that the attribution turn proposes to cite.
//
// Returns true  ⇒ the chunk backs the claim; the caller MAY upgrade the claim to measured and cite it.
//        false ⇒ the chunk does NOT back the claim; the caller MUST NOT upgrade it (docs/00 §2).
func ChunkBacksClaim(chunkText, claim string) bool
```

**Home.** `api/grounding` already owns the provenance lattice (`Derive`, `CanCiteAs`) — the exact
`measured` transition this veto authorizes — and `cmd/scd/attribute.go` already imports it, so no new
dependency and no import cycle. The builder MAY argue a different importable home (as `H-r9-1` moved a
parameter); what is not negotiable is that the veto leaves `package main`, where no exam can see it.

**WIRING (frozen, verified at acceptance).** `attribute.go`'s `measured` upgrade is gated on this seam and
NOTHING else: the upgrade fires only when `ChunkBacksClaim` returns true. The gate below drives the seam
directly (an external package cannot see `package main`); that the shipped `attribute` path CALLS the seam —
i.e. that `false` from the seam actually blocks the upgrade — is a wiring obligation checked at acceptance by
(a) the acceptance read confirming `attribute.go` calls `grounding.ChunkBacksClaim` and no other lexical veto
survives beside it, and (b) the owed certifying mutant (§4). This is the same seam/wiring split
`gates/verb-cite` carries: the gate tests the ONE home, the acceptance confirms the home is used.

**This forecloses nothing the operator left open.** Whether the `ungrounded → measured` upgrade should exist
at ALL is Dave's (`docs/00:115`, and the finding's operator note). This gate constrains the veto only IF the
upgrade exists. If on reflection a sound air-gapped veto is not reachable and Dave removes the upgrade
entirely, `attribute.go` no longer calls this seam and this unit is retired with a recorded reason — it is not
weakened. What it fixes is the code not delivering the property the operator's decision named.

---

## §3 What this unit's gate observes

Each row is one `(chunk, claim)` pair handed to `grounding.ChunkBacksClaim`. The pairs are the finding's own
measured cases (AUDIT-127 §1, "THE EFFECT MEASURED (a)").

| the input | `ChunkBacksClaim` must return | gate | at HEAD |
|---|---|---|---|
| chunk states X; claim = a **negation** of X | `false` | `G-SUP-a` | RED (overlap admits it) |
| chunk states "…300 psi"; claim = "…**3000** psi" (**substituted number**) | `false` | `G-SUP-b` | RED |
| chunk states "valve **A** …"; claim = "valve **B** …" (**substituted entity**) | `false` | `G-SUP-c` | RED |
| chunk "X exceeds Y"; claim "Y exceeds X" (**inverted relation**) | `false` | `G-SUP-d` | RED |
| chunk genuinely states the claim (**supported**) | `true` | `G-SUP-ctl` control | (built by builder) |
| chunk unrelated to the claim (**unrelated**) | `false` | `G-SUP-ctl` control | — |

**BOTH HALVES ARE LOAD-BEARING.** The supported control is not decoration: a fix that returns `false` for
everything would pass every contradiction arm and IS the "refuse everything" degenerate the reviewer's own
history warns of. `G-SUP-ctl` is what makes the four RED arms mean "the veto over-admits contradictions" and
not "the veto rejects the world" — and it is also the reason the fix cannot become a format/blanket policy
(`docs/01` §7 over-refusal).

---

## §4 The owed certifying mutant (at acceptance, not now)

Per the missing/wrong-check pattern (`REVIEW-r97`, `REVIEW-r98`): the defect IS that the veto admits
contradictions, so **no mutant is owed at authoring** — the gate is RED-by-non-compilation now and RED against
the real veto once the seam exists but is still lexical, and the supported control is the anti-vacuity floor.

**Owed at acceptance** (the one `3f91942d` already lists as owed): **weaken `ChunkBacksClaim` to
`return true` / delete the `attribute.go` upgrade-guard call** → the four `G-SUP-a..d` arms must go RED
(green-before). A second wiring mutant — `attribute.go` upgrades WITHOUT consulting the seam — must be shown
RED against a livegate or the acceptance read, since this unit's external gate cannot see `package main`.

---

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 2 | 2026-08-22 | **G-SUP accepted: all four P4 contradiction arms GREEN; P9 cases added and GREEN; admits-everything mutant bites (RED on all 7 contradiction arms). CONTRACT §4 obligation discharged.** `grounding.ChunkBacksClaim` now exported and wired through `defaultVeto`; the 5-condition veto refuses negation, wrong-number, wrong-entity, inverted-relation, cross-fact paragraph slips, and borrowed polarity. | **OPEN-FINDINGS `24GROUND-P4`** + **`24GROUND-P9`** both CLOSED. |
| 1 | 2026-08-13 | Unit created. `SUP-1` frozen; `grounding.ChunkBacksClaim` frozen as a signature with the argument for freezing a HOW recorded (mirrors `24CITE-P1`); `G-SUP-a..d` + `G-SUP-ctl` authored — they do not compile at HEAD, the correct starting state. The owed certifying mutant and the wiring obligation are recorded, not written. | `OPEN-FINDINGS` **`24GROUND-P4`** (HIGH, prover pass 127). The `24GROUND-P2` F1 upgrade promotes an `ungrounded` claim to `measured`, cited, on a 60%-token-overlap veto that passes negation / wrong-number / wrong-entity / inverted-relation (the product's veto caught **0 of 4**, MEASURED end to end through the live bound model). The one line that turns `ungrounded` into `measured` is ungraded and lives where no gate can reach it. |
