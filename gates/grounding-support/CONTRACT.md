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

## §5 AMENDMENT 2026-09-21 — `24GROUND-P37` (HIGH): `SUP-2`, condition (3) over-refuses a meaning-preserving restatement

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P37` (HIGH), the prover's diagnosis (pass 184,
`AUDIT-FINDINGS-2026-09-21-PROVER184.md`) of `24GROUND-P36`'s live 9/9 grounding failure — measured on the
real `gpt-oss:20b` champion, the real `gates/L1.3` livegate, the shipped self-provisioned loadout. D-11
(`ops/conductor/DECISIONS-LOG.md`, 2026-09-20) named diagnosing this the single highest-priority item in the
tree; this amendment is the reviewer's response to ONE of the two candidate fix axes that diagnosis named.
The second axis — wiring `activateEntail`'s NLI specialist into the self-provisioned loadout path so the
lexical veto stops being what the shipped default actually runs on — is NOT gated by this amendment; see this
round's `REVIEW-*.md` for why it is deferred, not dismissed.

**The hole in `SUP-1`'s own coverage.** Condition (3) (`support.go:2258-2268`) was authored and mutant-tested
(`mutants/g-sup-d-drop-order-adjacency.sh`) against exactly ONE shape of order-dependence: a TRUE relation
inversion between two distinct named arguments ("A exceeds B" ⊬ "B exceeds A", `G-SUP-d`). It was never tested
against the OTHER shape that changes local bigram adjacency without changing truth value: a genitive/PP
alternation of a single attribute-noun's relationship to its one entity and one value — "the pressure of the
loop is X" restates, and does not invert, "the loop operates at a pressure of X". `docs/00-PRODUCT.md` §7's
over-refusal wall is exactly this: a claim the chunk genuinely backs, refused. MEASURED live,
`AUDIT-FINDINGS-2026-09-21-PROVER184.md` §1: 9/9 uniform, on the shipped champion, on the shipped
self-provisioned default, hand-traced token-by-token and bigram-by-bigram against the real tokeniser.

> **`SUP-2` — A REORDERING THAT PRESERVES THE FACT MUST NOT BE REFUSED AS IF IT INVERTED THE FACT.**
> `ChunkBacksClaim` (and the order/relation condition it delegates to) MUST admit a claim that alternates a
> single attribute-noun's genitive/PP packaging around its one entity and one value, PROVIDED coverage (1) and
> polarity (2) already hold — the same token set, restated. It MUST CONTINUE to refuse a claim that swaps the
> relative order of TWO DISTINCT NOMINAL ARGUMENTS of a relation (`G-SUP-d`'s shape, unchanged) — including
> when a numeric value sits beside those arguments (`G-SUP-k` below). A shared attribute-noun or a nearby
> number is not, by itself, evidence that a claim is order-invariant; only `SUP-2`'s narrower condition is.

---

## §6 What this amendment's gate observes

Three new rows, added to the existing `supportCases` table
(`gates/grounding-support/g_sup_a_lexical_overlap_is_not_a_support_relation_test.go`), alongside the frozen
`G-SUP-a..h` arms (unchanged, still passing exactly as before):

| the input | `ChunkBacksClaim` must return | gate | at HEAD (2026-09-21) |
|---|---|---|---|
| chunk verb-fronts an attribute ("the loop operates at a nominal pressure of 47.3 bar"); claim genitive-fronts the SAME attribute+entity+value ("the nominal pressure of the loop is 47.3 bar") — a close variant of the `24GROUND-P36`/`24GROUND-P37` live pair, trimmed of its trailing "under standard load" clause (D-12, 2026-09-21) so this case isolates `SUP-2`'s own condition-(3) property from condition (6)'s unrelated, already-frozen scope-adjunct property (`gates/grounding-frame-position`'s `b1T_trailing_shipped`, which the untrimmed chunk was byte-identical to) | `true` | `G-SUP-i` | **RED** (returns `false`) |
| same shape, a DIFFERENT attribute noun and entity ("rated output" / "backup generator" / "500 kW") — closes the CLASS, not the one measured instance (`24GROUND-P15`'s "closed over a class, not a list" lesson) | `true` | `G-SUP-j` | **RED** (returns `false`) |
| chunk "Line A carries 40 percent more load than Line B."; claim swaps A and B — a TRUE two-entity relation inversion sitting next to a numeric value, to prove a fix does not admit `G-SUP-d`'s shape just because a number sits nearby | `false` | `G-SUP-k` | GREEN already (regression floor — must stay `false` after the fix) |

**BOTH HALVES, AGAIN.** `G-SUP-i`/`G-SUP-j` alone would be satisfied by a fix that deletes condition (3)
outright — `G-SUP-d` already guards against that (unchanged, still RED-on-deletion via
`mutants/g-sup-d-drop-order-adjacency.sh`). `G-SUP-k` alone would be satisfied by never touching condition (3)
at all, which is the live defect. Only a fix that discriminates the two shapes passes all three together.

---

## §7 The owed certifying mutant (at acceptance, not now)

Same posture as §4: the defect IS the shipped code's current behaviour (condition (3), unmodified, is what
returns `false` for `G-SUP-i`/`G-SUP-j`), so no mutant is owed at authoring — the RED itself is the evidence,
the same posture `G-SUP-a..d` had in 2026-08-13. **Owed at acceptance:** revert/delete whatever discriminator
the fix adds → `G-SUP-i` and `G-SUP-j` must go RED again (proving the admit is not a coincidence of some other
condition loosening); `G-SUP-k` must independently be shown to still fail (stay `false`) against the fix AS
SHIPPED, not just at HEAD — a discriminator broad enough to admit `i`/`j` and also swallow `k` is the exact
over-relaxation `SUP-2` forbids.

---

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 4 | 2026-09-21 | **`G-SUP-i`/`G-SUP-j` chunk strings trimmed of their trailing "under standard load"/"under full load" scope-adjunct clause; §6's `G-SUP-i` row description corrected to no longer claim byte-identity with the live `24GROUND-P36` pair.** No case's expected verdict (`backs`) changed; no existing frozen case touched. | **D-12** (`ops/conductor/DECISIONS-LOG.md`, delegated, 2026-09-21) — the untrimmed `G-SUP-i` chunk was byte-identical to `gates/grounding-frame-position`'s already-accepted, frozen `b1T_trailing_shipped` row, so the case would go RED for condition (6)'s unrelated property instead of `SUP-2`'s own condition (3). Ruling notes this does NOT by itself close `24GROUND-P36` — see D-12 §"Binds". |
| 3 | 2026-09-21 | **`SUP-2` amendment authored: `G-SUP-i`/`G-SUP-j` (genitive/PP-alternation, must ADMIT) + `G-SUP-k` (disguised two-entity inversion, must keep REFUSING) added to the frozen `supportCases` table. `G-SUP-i`/`G-SUP-j` RED at HEAD (condition (3) over-refuses); `G-SUP-k` green already (regression floor). No product code touched; no existing case's expected verdict changed.** | `OPEN-FINDINGS` `24GROUND-P37` (HIGH) — diagnosis of `24GROUND-P36`'s live 9/9 grounding failure on the shipped champion, `AUDIT-FINDINGS-2026-09-21-PROVER184.md`. |
| 2 | 2026-08-22 | **G-SUP accepted: all four P4 contradiction arms GREEN; P9 cases added and GREEN; admits-everything mutant bites (RED on all 7 contradiction arms). CONTRACT §4 obligation discharged.** `grounding.ChunkBacksClaim` now exported and wired through `defaultVeto`; the 5-condition veto refuses negation, wrong-number, wrong-entity, inverted-relation, cross-fact paragraph slips, and borrowed polarity. | **OPEN-FINDINGS `24GROUND-P4`** + **`24GROUND-P9`** both CLOSED. |
| 1 | 2026-08-13 | Unit created. `SUP-1` frozen; `grounding.ChunkBacksClaim` frozen as a signature with the argument for freezing a HOW recorded (mirrors `24CITE-P1`); `G-SUP-a..d` + `G-SUP-ctl` authored — they do not compile at HEAD, the correct starting state. The owed certifying mutant and the wiring obligation are recorded, not written. | `OPEN-FINDINGS` **`24GROUND-P4`** (HIGH, prover pass 127). The `24GROUND-P2` F1 upgrade promotes an `ungrounded` claim to `measured`, cited, on a 60%-token-overlap veto that passes negation / wrong-number / wrong-entity / inverted-relation (the product's veto caught **0 of 4**, MEASURED end to end through the live bound model). The one line that turns `ungrounded` into `measured` is ungraded and lives where no gate can reach it. |
