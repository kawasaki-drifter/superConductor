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

## §8 AMENDMENT 2026-09-21 — `24GROUND-P38` (HIGH): `SUP-3`, a same-sentence "and"-joined multi-fact chunk lets a claim graft one clause's entity onto another clause's value

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P38` (HIGH), prover pass 185
(`AUDIT-FINDINGS-2026-09-21-PROVER185.md`), BEFORE any fix exists.** Authored from the prover's own measurement
(RUN, through the real exported `grounding.ChunkBacksClaim`, not a hand-rolled proxy — the prover's transcript
records and discards one proxy-tokenizer false start before reporting) — this reviewer did not re-derive the
finding by reading `support.go`.

**The hole.** `splitSentences` (`support.go:860`) marks a fact boundary on `.`/`!`/`?` and, since `24GROUND-P23`,
on newlines/table rows — but never on a coordinating conjunction joining two independent finite clauses within
one grammatical sentence. Two facts stated as *"the primary loop operates at a pressure of 47.3 bar **and** the
secondary loop operates at a pressure of 12.1 bar"* are therefore ONE `sentenceBacksClaim` call, not two, and
**two independently real bigrams straddling the "and" are enough to admit a claim that recombines them into a
fabrication no clause of the chunk states.** This reaches the tree by TWO independent mechanisms: condition
(3)'s ordinary bigram-SET check (pre-existing, predates `SUP-2` — checks membership, not contiguity) and,
separately, `SUP-2`'s own `admitsBlockRelocation` fallback (finds `block` and `rest` as two literal chunk
substrings without checking they came from the SAME contiguous span) — so `SUP-2` measurably widens this same
hole's reach (catches the genitive-fronted rendering the pre-existing bug alone would miss) even though it did
not create it.

> **`SUP-3` — A COORDINATING CONJUNCTION JOINING TWO INDEPENDENT FINITE CLAUSES IS A FACT BOUNDARY, EVEN
> WITHOUT A PERIOD.** A claim that combines one clause's entity/attribute with a DIFFERENT clause's value (or
> vice versa) across that boundary is NOT backed and MUST be refused — by however many bigrams or literal
> substrings of either clause it borrows. This MUST hold whether the recombination is rendered in the source
> clause's own word order (defeats condition (3) alone) or genitive/PP-fronted (defeats `SUP-2`'s
> `admitsBlockRelocation` too). It MUST NOT be achieved by refusing every claim that shares any token with an
> "and"-joined chunk (`G-SUP-o`/`G-SUP-p` below stay exactly as they are — a period-separated rendering of the
> identical fabrication, and a genuine two-block full swap, are both ALREADY correctly refused today and must
> stay refused) and it MUST NOT be achieved by splitting on the bare token "and" (a compound *subject* joined by
> "and" inside one true single-predicate clause is not two facts — named as a risk for the builder to weigh, not
> gated by a row here: no fixture in this CONTRACT samples that shape, so no mutant may claim it as covered
> until a row does).

---

## §9 What this amendment's gate observes

Five new rows, added to the existing `supportCases` table, alongside the frozen `G-SUP-a..k` arms (unchanged,
still passing exactly as before):

| the input | `ChunkBacksClaim` must return | gate | at HEAD (2026-09-21) |
|---|---|---|---|
| chunk states two facts joined by "and", no period ("...pressure of 47.3 bar and the secondary loop operates at a pressure of 12.1 bar."); claim states clause 2's entity with clause 1's value, same word order as the chunk ("the secondary loop operates at a pressure of 47.3 bar.") — the finding's own primary repro, condition (3)'s ordinary bigram-SET check alone | `false` | `G-SUP-l` | **RED** (returns `true`) |
| the SAME fabrication, genitive/PP-fronted ("the pressure of the secondary loop is 47.3 bar.") — reaches admission ONLY via `SUP-2`'s `admitsBlockRelocation`, condition (3) alone already refuses this rendering | `false` | `G-SUP-m` | **RED** (returns `true`) |
| a THREE-clause "and"-joined chunk (north/south/east sensors), claim grafts the middle clause's entity onto the third clause's value — closes the CLASS (not a two-clause-only artifact, `24GROUND-P15`'s "class not instance" lesson) | `false` | `G-SUP-n` | **RED** (returns `true`) |
| isolating control: the BYTE-IDENTICAL two facts as `G-SUP-l`, written with a period instead of "and", same fabricated claim — proves `splitSentences`' period boundary already works and the fix must target the no-period case specifically, not periods too | `false` | `G-SUP-o` | GREEN already (regression floor — must stay `false` after the fix) |
| isolating control: a genuine two-block FULL swap across an "and"-joined chunk (both entity AND value crossed, e.g. tank readings), no single-fragment graft — proves the hole is single-fragment grafting, not every cross-clause recombination, and the fix must not need to (and must not accidentally start to) admit this | `false` | `G-SUP-p` | GREEN already (regression floor — must stay `false` after the fix) |

**BOTH HALVES, AGAIN.** `G-SUP-l`/`G-SUP-m`/`G-SUP-n` alone would be satisfied by a fix that refuses every claim
sharing any token with an "and"-joined chunk — `docs/01` §7's over-refusal wall, and it would also have to
explain why `G-SUP-i`/`G-SUP-j` (plain genitive alternation, `SUP-2`'s own intended case, single-clause chunks)
must keep admitting. `G-SUP-o`/`G-SUP-p` alone would be satisfied by never touching `splitSentences` or
`admitsBlockRelocation` at all, which is the live defect. Only a fix that draws the fact boundary at the clause,
not at the token, passes all five together.

---

## §10 The owed certifying mutant (at acceptance, not now)

Same posture as §4/§7: the defect IS the shipped code's current behaviour (`splitSentences` and
`admitsBlockRelocation`, unmodified, are what return `true` for `G-SUP-l`/`m`/`n`), so no mutant is owed at
authoring — the RED itself is the evidence. **Owed at acceptance:** revert/delete whatever fact-boundary or
contiguity check the fix adds → `G-SUP-l`, `G-SUP-m`, and `G-SUP-n` must each independently go RED again;
`G-SUP-o` and `G-SUP-p` must independently be shown to still refuse (stay `false`) against the fix AS SHIPPED,
not just at HEAD; and `G-SUP-i`/`G-SUP-j` (the frozen `SUP-2` admits) must independently be shown to still admit
(stay `true`) — a fix broad enough to close `l`/`m`/`n` but that also flips `i`/`j`/`o`/`p` is the exact
over-relaxation or over-refusal this amendment forbids on either side.

---

## §11 AMENDMENT 2026-09-21 — `24GROUND-P40` (HIGH): `SUP-4`, `splitAndClauses`'s all-or-nothing fallback reopens the graft when one and-joined clause carries no quantity

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P40` (HIGH), prover pass 187
(`AUDIT-FINDINGS-2026-09-21-PROVER187.md`), BEFORE any fix exists.** Authored from the prover's own measurement
(RUN, through the real exported `grounding.ChunkBacksClaim`, not a proxy) — this reviewer did not re-derive the
finding by reading `support.go` beyond confirming the seam this amendment already owns (§2, `SUP-3`'s own
mechanism description). The fresh fixture rows below (§12) were independently measured this pass, disposable
in-package test, run, deleted, `git status --short` confirms no trace — not copied from the finding's own
example verbatim except `G-SUP-q`, which the finding's own text already gives as its primary repro (the same
precedent `G-SUP-l` set for `24GROUND-P38`).

**The hole.** `SUP-3` (§8 above) closed the and-joined graft by having `splitAndClauses` cut a line on every
"and" so condition (3) sees each clause separately. But the cut is **all-or-nothing**: if ANY resulting segment
has no quantity of its own (`extractQuantities` empty), `splitAndClauses` returns the WHOLE line unsplit —
exactly `SUP-3`'s own pre-fix vulnerable state, every clause pooled back into one bag for condition (3)'s
bigram-SET check. A quantity-less clause is ordinary technical writing — a hedge, a status note, a procedural
aside ("recently inspected", "the panel was relabelled") — sitting beside two or more quantity-bearing clauses.
`numericGuard` does not save it either: it asks only whether SOME quantity anywhere in the pooled sentence
entails the claim's quantity, with no entity binding — the wrong-entity graft is precisely what condition (3)'s
bigram-adjacency check exists to catch and precisely what pooling defeats.

> **`SUP-4` — A QUANTITY-LESS CLAUSE IN AN "AND"-JOINED LIST MUST NOT POOL THE OTHER CLAUSES' QUANTITIES INTO
> ONE BAG.** When one or more clauses of a coordinating-conjunction list carry no quantity of their own, the
> clauses that DO carry a quantity must still be checked against the claim with the same per-clause entity
> binding `SUP-3` already requires when every clause has a quantity. A claim that grafts one quantity-bearing
> clause's entity onto a DIFFERENT quantity-bearing clause's value, in a list that also contains a
> quantity-less clause, MUST be refused — regardless of the quantity-less clause's position (leading, medial,
> or trailing) in the list. This MUST NOT be achieved by refusing every claim against any chunk containing a
> quantity-less "and"-joined clause (`G-SUP-t` below stays ADMITTED — a genuine fact through the same
> hedge-clause chunk must still ground) and MUST NOT regress `SUP-3`'s own already-accepted arms
> (`G-SUP-l..p`, unchanged).

---

## §12 What this amendment's gate observes

Five new rows, added to the existing `supportCases` table, alongside the frozen `G-SUP-a..p` arms (unchanged,
still passing exactly as before).

| the input | `ChunkBacksClaim` must return | gate | at HEAD (2026-09-21) |
|---|---|---|---|
| three and-joined clauses, quantity-less clause LEADING ("the pump was recently inspected"), then two quantity-bearing clauses (pressure, bar); claim grafts clause 3's entity onto clause 2's value — the finding's own primary repro | `false` | `G-SUP-q` | **RED** (returns `true`) |
| three and-joined clauses, quantity-less clause MEDIAL ("the maintenance log was updated"), quantity-bearing clauses either side (volume, litres); claim grafts across them — a fresh domain, not `G-SUP-q`'s pressure wording, closing the CLASS (`24GROUND-P15`'s lesson) and the position axis | `false` | `G-SUP-r` | **RED** (returns `true`) |
| three and-joined clauses, quantity-less clause TRAILING ("the enclosure was repainted last quarter"), quantity-bearing clauses either side (rated output, kilowatts); claim grafts across them — closes the third position | `false` | `G-SUP-s` | **RED** (returns `true`) |
| isolating control: the SAME chunk as `G-SUP-q` (quantity-less clause pooled with two quantity-bearing clauses); claim is the GENUINE fact stated by one of the quantity-bearing clauses, not a graft — proves the mechanism must keep grounding a real fact through a hedge-clause chunk, not merely refuse the chunk wholesale | `true` | `G-SUP-t` | GREEN already (regression floor — must stay `true` after the fix) |
| isolating control: ONE quantity-bearing clause plus a quantity-less clause (no second quantity to graft — the shape the shipped corpus's own `coolant-spec.txt` line 7 instantiates, per the finding's "Reachability" note); claim substitutes a wrong number nowhere in the chunk — proves `numericGuard`'s own number check still functions in the single-quantity-plus-hedge shape, an axis `G-SUP-q..s` do not exercise | `false` | `G-SUP-u` | GREEN already (regression floor — must stay `false` after the fix) |

**BOTH HALVES, AGAIN.** `G-SUP-q`/`r`/`s` alone would be satisfied by refusing every claim against any chunk
containing a quantity-less "and"-joined clause — `G-SUP-t` forbids that (a hedge clause must not turn off
grounding for the genuine facts sitting beside it, `docs/01` §7's over-refusal wall). `G-SUP-t`/`u` alone would
be satisfied by never touching `splitAndClauses`'s all-or-nothing fallback at all, which is the live defect.
Only a fix that binds each quantity-bearing clause's entity independently, treating the quantity-less clause as
neither a blocker nor a license, passes all five together — and `G-SUP-l..p` (SUP-3's own arms, unchanged)
must independently keep their required verdicts, since a fix broad enough to close `q`/`r`/`s` but that also
disturbs the two-clause-only shapes those arms cover is not this amendment's fix either.

---

## §13 The owed certifying mutant (at acceptance, not now)

Same posture as §4/§7/§10: the defect IS the shipped code's current behaviour (`splitAndClauses`'s
all-or-nothing fallback, unmodified, is what returns `true` for `G-SUP-q`/`r`/`s`), so no mutant is owed at
authoring — the RED itself is the evidence. **Owed at acceptance:** revert/delete whatever per-clause binding
the fix adds → `G-SUP-q`, `G-SUP-r`, and `G-SUP-s` must each independently go RED again; `G-SUP-t` must
independently be shown to still admit (stay `true`) against the fix AS SHIPPED, not just at HEAD; `G-SUP-u`
must independently be shown to still refuse (stay `false`); and `G-SUP-l..p` (the frozen `SUP-3` arms) must
independently be shown to keep their required verdicts unchanged — a fix broad enough to close `q`/`r`/`s` but
that also flips any of `t`/`u`/`l..p` is the exact over-relaxation or over-refusal this amendment forbids on
either side.

---

## §14 AMENDMENT 2026-09-21 — `24GROUND-P39` (HIGH): `SUP-5`, `admitsBlockRelocation` admits a claim that is the chunk sentence plus one dangling repeated token

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P39` (HIGH), filed by conformance audit pass 7
(`AUDIT-CONFORM-2026-09-21B.md`), BEFORE any fix exists.** The finding's own text names two corpus repros
("Bolt B-449… Bolt B-450…", "Step N:" in a four-step procedure) and cites `TestP17Cost_WhatBoundingByTheClaim…`
as already RED at HEAD (65 unexplained REFUSED→ADMITTED spans) — re-run here (`go test ./api/grounding/...
-run TestP17Cost -v`), independently reproducing the same failure and the same two corpus shapes in the
output. This amendment does not stop at re-running the existing probe: **the mechanism was traced to its
source this pass, by execution, and the finding's own "paragraph/sentence boundary" framing is corrected as
part of authoring it** — see the note below the rule.

**The hole, MEASURED not read.** `admitsBlockRelocation` (support.go:3189) accepts a claim as a valid
"relocation" of the chunk whenever the claim can be cut into a `block` (>=2 tokens) and a `rest`, with BOTH
independently found as a literal contiguous run somewhere in the chunk's own tokens. `rest` carries NO minimum
length — `containsRun` accepts a single-token `rest` on the same footing as a genuine multi-token remainder.
A claim built as "the WHOLE chunk sentence, plus one extra token that happens to recur elsewhere in that same
sentence" always satisfies this: `block` = the sentence's own tokens verbatim (trivially a contiguous run of
itself), `rest` = the one dangling extra token (trivially found, since it recurs). Ordinary technical writing
is dense with recurring single tokens — a repeated leading label ("Bolt", "Step", "Valve"), a repeated unit
("Nm", "psi") — so this is not a corner case, it is the common shape of an enumerated or itemised corpus
passage, exactly what `TestP17Cost`'s 65 unexplained spans are.

**CORRECTING THE FINDING'S OWN FRAME, MEASURED THIS PASS.** `24GROUND-P39` frames this as a "paragraph/
sentence boundary" defect — plausible from the corpus repro alone, where the dangling token happens to be the
next SENTENCE's leading word. Measured directly against the exported `ChunkBacksClaim` (not the P17 probe,
which only varies corpus text): the SAME admission fires with **no sentence boundary anywhere in the input** —
`"Bolt A-100 torques to 12 Nm and bolt A-200 torques to 18 Nm."` (one sentence, an "and"-joined chunk already
inside `SUP-3`/`SUP-4`'s own domain) against the claim `"Bolt A-100 torques to 12 Nm and bolt"` also ADMITS
(`G-SUP-x`... see §15; this exact pair was run, not reasoned, before this line was written). The true axis is
`admitsBlockRelocation`'s own asymmetric length bound, not `splitSentences`/paragraph pooling — `SUP-3`/`SUP-4`
narrowed WHERE facts get compared; this narrows WHAT COUNTS AS A RELOCATION once two facts are being compared.
Recorded here rather than silently building a sentence-boundary-shaped fix that would leave the and-clause
variant open.

> **`SUP-5` — A DANGLING SINGLE TOKEN MUST NOT SATISFY `admitsBlockRelocation`'S "REST" HALF.** Both the
> excised block AND the remaining material must independently be a genuine multi-token span the chunk actually
> states contiguously. A claim that differs from some chunk fact by nothing but one extra token — the fact's
> own leading word, a recurring unit or label — repeated from elsewhere in the chunk MUST be refused, not
> treated as a valid two-block relocation. This MUST NOT be achieved by requiring BOTH sides so long that a
> genuine single-attribute relocation (`SUP-2`, `G-SUP-i`/`G-SUP-j`, already-accepted, unchanged by this
> amendment) stops being recognised — those pairs' own `rest` already spans most of the claim, not one token,
> so the same bound that closes this hole must not need to touch them.

---

## §15 What this amendment's gate observes

Five new rows, added to the existing `supportCases` table, alongside the frozen `G-SUP-a..u` arms (unchanged,
still passing exactly as before). All five rows below were run through the real exported
`grounding.ChunkBacksClaim` before this section was written — none are reasoned from the source, all are
MEASURED (`api/grounding` scratch probes, run, deleted, `git status --short` confirmed no trace).

| the input | `ChunkBacksClaim` must return | gate | at HEAD (2026-09-21) |
|---|---|---|---|
| two-sentence chunk, repeated leading label ("Bolt"); claim is sentence 1 verbatim plus the next sentence's dangling leading word — the finding's own primary repro shape | `false` | `G-SUP-v` | **RED** (returns `true`) |
| two-sentence chunk, repeated leading label ("Step"), fresh domain (procedure, not torque) — closes the CLASS (24GROUND-P15), not just `G-SUP-v`'s one instance, and matches the finding's own SECOND named repro | `false` | `G-SUP-w` | **RED** (returns `true`) |
| the SAME chunk as `G-SUP-v`; claim is the trailing unit token borrowed from sentence 1 PREPENDED to sentence 2 verbatim — the mirror-image dangle (leading, not trailing), proving the hole is not locked to one edge | `false` | `G-SUP-x` | **RED** (returns `true`) |
| isolating control: the SAME chunk as `G-SUP-v`/`G-SUP-x`; claim is sentence 1 verbatim, no dangling extra — proves the fix must not refuse a genuine single-fact claim merely because its chunk has a sibling sentence | `true` | `G-SUP-y` | GREEN already (regression floor — must stay `true` after the fix) |
| isolating control: the SAME chunk; claim is sentence 2 verbatim, no dangling extra — the OTHER sentence of the pair, proving the control is not one-sided | `true` | `G-SUP-z` | GREEN already (regression floor — must stay `true` after the fix) |

**BOTH HALVES, AGAIN.** `G-SUP-v`/`w`/`x` alone would be satisfied by refusing every claim against any chunk
with more than one sentence — `G-SUP-y`/`z` forbid that (a real fact stated by either sentence of a two-fact
chunk must still ground, `docs/01` §7's over-refusal wall). `G-SUP-y`/`z` alone would be satisfied by never
touching `admitsBlockRelocation` at all, which is the live defect. Only a fix that requires the REMAINING
material — not just the excised block — to be a genuine multi-token span passes all five together, and
`G-SUP-a..u` (`SUP-1`/`SUP-2`/`SUP-3`/`SUP-4`, unchanged) must independently keep their required verdicts,
since a fix broad enough to close `v`/`w`/`x` but that also disturbs `G-SUP-i`/`G-SUP-j`'s genuine single-
attribute relocation is not this amendment's fix either.

---

## §16 The owed certifying mutant (at acceptance, not now)

Same posture as §4/§7/§10/§13: the defect IS the shipped code's current behaviour (`admitsBlockRelocation`'s
unbounded `rest`, unmodified, is what returns `true` for `G-SUP-v`/`w`/`x`), so no mutant is owed at authoring
— the RED itself is the evidence. **Owed at acceptance:** revert/delete whatever minimum the fix imposes on
`rest` (or however the fix is shaped) → `G-SUP-v`, `G-SUP-w`, and `G-SUP-x` must each independently go RED
again; `G-SUP-y` and `G-SUP-z` must independently be shown to still admit (stay `true`) against the fix AS
SHIPPED, not just at HEAD; and `G-SUP-i`/`G-SUP-j` (the frozen `SUP-2` genuine-relocation admits) must
independently be shown to still admit — a fix broad enough to close `v`/`w`/`x` but that also flips `y`/`z` or
`i`/`j` is the exact over-relaxation or over-refusal this amendment forbids on either side.

---

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 7 | 2026-09-21 | **`SUP-5` amendment authored: `G-SUP-v`/`G-SUP-w`/`G-SUP-x` (`admitsBlockRelocation`'s unbounded single-token `rest` admits a claim that is a chunk sentence plus one dangling repeated token — two-sentence corpus shape, fresh domain, mirror-image dangle) added, RED at HEAD (all three currently ADMIT the fabrication); `G-SUP-y`/`G-SUP-z` (each sentence's own genuine fact, no dangling extra) added as already-GREEN regression floors. Corrects the finding's own "paragraph/sentence boundary" framing: measured to reproduce with no sentence boundary at all (an "and"-joined single-clause variant), so the true axis is `admitsBlockRelocation`'s asymmetric length bound, not sentence pooling. No product code touched; no existing case's expected verdict changed; `G-SUP-a..u` re-verified unmoved.** | `OPEN-FINDINGS` `24GROUND-P39` (HIGH) — conformance audit pass 7, `AUDIT-CONFORM-2026-09-21B.md`, self-disclosed twice (`REPORT-24CONF-P16-builder.md`, `REVIEW-r180`) and routed by neither lane until now. |
| 6 | 2026-09-21 | **`SUP-4` amendment authored: `G-SUP-q`/`G-SUP-r`/`G-SUP-s` (quantity-less and-joined clause pooling the other clauses' quantities, leading/medial/trailing position, three fresh domains) added, RED at HEAD (all three currently ADMIT the fabrication); `G-SUP-t`/`G-SUP-u` (genuine fact through the same hedge-clause chunk; wrong-number claim against a single-quantity-plus-hedge chunk) added as already-GREEN regression floors. No product code touched; no existing case's expected verdict changed; `G-SUP-l..p` (`SUP-3`) re-verified unmoved.** | `OPEN-FINDINGS` `24GROUND-P40` (HIGH) — prover pass 187, `AUDIT-FINDINGS-2026-09-21-PROVER187.md`, falsifying `SUP-3`'s own "a mis-split only ever REFUSES more, never ADMITS" hedge the same round it shipped. |
| 5 | 2026-09-21 | **`SUP-3` amendment authored: `G-SUP-l`/`G-SUP-m`/`G-SUP-n` (and-joined multi-fact chunk, single-fragment graft across the conjunction, two- and three-clause) added, RED at HEAD (all three currently ADMIT the fabrication); `G-SUP-o`/`G-SUP-p` (period-separated isolating control, genuine full-swap isolating control) added as already-GREEN regression floors. No product code touched; no existing case's expected verdict changed.** | `OPEN-FINDINGS` `24GROUND-P38` (HIGH) — prover pass 185, `AUDIT-FINDINGS-2026-09-21-PROVER185.md`, falsifying `SUP-2`'s own named "NAMED CEILING, NOT A PROOF" hedge the same round it shipped. |
| 4 | 2026-09-21 | **`G-SUP-i`/`G-SUP-j` chunk strings trimmed of their trailing "under standard load"/"under full load" scope-adjunct clause; §6's `G-SUP-i` row description corrected to no longer claim byte-identity with the live `24GROUND-P36` pair.** No case's expected verdict (`backs`) changed; no existing frozen case touched. | **D-12** (`ops/conductor/DECISIONS-LOG.md`, delegated, 2026-09-21) — the untrimmed `G-SUP-i` chunk was byte-identical to `gates/grounding-frame-position`'s already-accepted, frozen `b1T_trailing_shipped` row, so the case would go RED for condition (6)'s unrelated property instead of `SUP-2`'s own condition (3). Ruling notes this does NOT by itself close `24GROUND-P36` — see D-12 §"Binds". |
| 3 | 2026-09-21 | **`SUP-2` amendment authored: `G-SUP-i`/`G-SUP-j` (genitive/PP-alternation, must ADMIT) + `G-SUP-k` (disguised two-entity inversion, must keep REFUSING) added to the frozen `supportCases` table. `G-SUP-i`/`G-SUP-j` RED at HEAD (condition (3) over-refuses); `G-SUP-k` green already (regression floor). No product code touched; no existing case's expected verdict changed.** | `OPEN-FINDINGS` `24GROUND-P37` (HIGH) — diagnosis of `24GROUND-P36`'s live 9/9 grounding failure on the shipped champion, `AUDIT-FINDINGS-2026-09-21-PROVER184.md`. |
| 2 | 2026-08-22 | **G-SUP accepted: all four P4 contradiction arms GREEN; P9 cases added and GREEN; admits-everything mutant bites (RED on all 7 contradiction arms). CONTRACT §4 obligation discharged.** `grounding.ChunkBacksClaim` now exported and wired through `defaultVeto`; the 5-condition veto refuses negation, wrong-number, wrong-entity, inverted-relation, cross-fact paragraph slips, and borrowed polarity. | **OPEN-FINDINGS `24GROUND-P4`** + **`24GROUND-P9`** both CLOSED. |
| 1 | 2026-08-13 | Unit created. `SUP-1` frozen; `grounding.ChunkBacksClaim` frozen as a signature with the argument for freezing a HOW recorded (mirrors `24CITE-P1`); `G-SUP-a..d` + `G-SUP-ctl` authored — they do not compile at HEAD, the correct starting state. The owed certifying mutant and the wiring obligation are recorded, not written. | `OPEN-FINDINGS` **`24GROUND-P4`** (HIGH, prover pass 127). The `24GROUND-P2` F1 upgrade promotes an `ungrounded` claim to `measured`, cited, on a 60%-token-overlap veto that passes negation / wrong-number / wrong-entity / inverted-relation (the product's veto caught **0 of 4**, MEASURED end to end through the live bound model). The one line that turns `ungrounded` into `measured` is ungraded and lives where no gate can reach it. |
