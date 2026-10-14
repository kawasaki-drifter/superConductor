# CONTRACT — `gates/grounding-veto-coverage` (`G-VCV`) — THE VETO GOVERNS EVERY SERVED `measured` CITATION

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P12` (HIGH, prover pass 151, `a6eadfa0`), BEFORE any fix
exists.** `docs/00-PRODUCT.md:47,50,105,115` govern. Read the `24GROUND-P12` row body for the measurement; this
contract does not restate it.

**Uncontaminated authoring.** This unit was authored WITHOUT reading `cmd/scd/attribute.go`,
`services/agent/answer.go`, `api/grounding/support.go`, or any other part of the veto's algorithm or its call
site. It was authored from: the frozen `ChunkBacksClaim` signature (`gates/grounding-support/CONTRACT.md` §2),
`docs/07-APP-API.md` §3–§4 (the wire envelopes), `docs/08-MODEL-BOUNDARY.md` §3 (the fixture provider), and the
exam's own fixture surface (`cmd/scd/verbs_gate.go`, a `//go:build gate` file — the exam's instrument, not the
subject). **The gate never asserts a mechanism.** It asks the product's OWN veto what it thinks of each
`(chunk, claim)` pair the product served, and then asserts the served answer agrees with it. That is why this
unit survives the `24GROUND-Q1` (b)-redirect unchanged: swap the lexical veto for a meaning-aware one and every
arm here still means exactly what it meant before.

---

## §1 THE PROPERTY — `VCV-1`

`docs/00-PRODUCT.md:47` (IMMUTABLE): *"no input yields a **measured**, cited fabrication … holds regardless of
who asks."* `:105`: the guarantee is *"model-independent."* `:115` (operator-decided, 2026-08-11) rests the
`ungrounded → measured` upgrade on one clause: *"the model asserts, the product **VETOES** — the chunk must
back the claim."* `gates/grounding-support/CONTRACT.md` §2 names `grounding.ChunkBacksClaim` *"the ONE home of
that decision."*

> **VCV-1 — THE VETO GOVERNS EVERY `measured` CLAIM THAT CARRIES A CITATION, NOT ONLY THE ONES THE PRODUCT
> UPGRADES.** Whoever supplied the citation — the product's attribution turn, or the model itself in its own
> answer turn — a claim served `class: "measured"` with a citation MUST be one its cited chunk backs. A claim
> whose cited chunk does not back it is not served `measured`. Symmetrically (anti-vacuity): a claim its cited
> chunk genuinely states IS served `measured`, with its citation.

**`docs/00:115`'s shape is `model asserts / PRODUCT vetoes`.** On the path where the model asserts *both* the
citation and the class, `model asserts / nobody vetoes` is not that shape. `VCV-1` is the missing half — and it
is a statement about **coverage**, not about the veto's algorithm. Every unit in the family so far
(`G-SUP`, `G-SPF`, `G-SPC`, `G-SWS`) grades the veto's *verdict* by calling it in isolation; **a unit test of a
function cannot observe which callers reach it**, which is why all four stay green when the only call site in
the product is deleted outright (`24GROUND-P12`). This unit observes the veto's *reach*, end to end, at the
wire — the only place the join between the model's citation and the product's veto is visible.

---

## §2 FROZEN — where the property is enforced, and the seam that must widen

**Home.** The decision belongs where `Claim`, `Citations` and the cited chunk's TEXT already meet and a gate
can reach them: `agent.AssembleAnswer` / `agent.AssembleReport` (`docs/07` §3, the frozen pipeline). This is
the same one-reachable-home move `24CITE-P1`, `24GROUND-P1` and `24GROUND-P4` each made. It is **not** frozen
that the enforcement is a new function; it is frozen that

1. **the veto keeps its ONE home** — `grounding.ChunkBacksClaim` stays the sole decider of "does this chunk back
   this claim" (`gates/grounding-support/CONTRACT.md` §2). A second, differently-behaved backing test
   introduced at the assembly is a contract breach, and the census arm `G-VCV-a` will catch it: it adjudicates
   with `ChunkBacksClaim` itself, so any second opinion that disagrees reds the gate; and
2. **no `measured` claim reaches the terminal envelope carrying a citation the veto has not admitted.**

**THE SEAM WIDENING IS PART OF THE SPECIFICATION.** `AssembleAnswer`/`AssembleReport` are handed the known
**set** (ids), not the chunk **text** (`24GROUND-P12` row body, measured). `VCV-1` cannot be enforced there
without the text. Widening those two signatures to carry the cited chunk's text — or to carry the chunks
themselves — is therefore **authorised by this contract**, and is the expected shape of the fix. What is not
authorised is enforcing `VCV-1` somewhere no gate can see (the `24CITE-P1` / `24GROUND-P4` `package main`
failure, twice over).

**This forecloses nothing the operator left open.** Whether the veto is lexical or meaning-aware is
`24GROUND-Q1`, already decided ((b)-redirect) and orthogonal: `VCV-1` says *the veto is asked*, never *what it
should answer*. Whether the `ungrounded → measured` upgrade exists at all is `docs/00:115`'s open option; if it
is ever removed, `VCV-1` still holds — it is then trivially satisfied for the upgrade path and still
load-bearing for the model's own citations, which is the majority path this finding is about.

---

## §2a THE WIRE MECHANISM — `citation_withheld` (added 2026-10-14, `D-37`/`D-40`, NOT a §2 edit)

**Why this exists.** `cmd/scd/verbs.go`'s `servedOnly` (B7, landed 2026-09-10, AFTER this unit's original
acceptance at `REVIEW-r124`) strips every `class != "measured"` claim from the served `Claims[]`/`Lines[]`
**unconditionally** — including this unit's own `G-VCV-w` witness, which §1/§3 both froze BEFORE B7 existed
on the premise that a downgraded claim's text must still reach the operator. `D-37` (ruled 2026-10-13) traced
this unit's own collision: the witness is a flat CONTRADICTION, refused by the base support veto
(`sentenceBacksClaim`'s content-coverage/negation-parity/bigram conditions) — a mechanism distinct from the
frame/projection/adjunct rules `D-30`'s `downgrade_reason` (rev 3) named, and one the shipped lexical veto
cannot even LABEL as a contradiction (`zeroReasonNonEntailment` is the only reason it ever sets). `D-39`
found a sixth such mechanism (the absence cap) and ruled that the pattern itself — a new product-side
mechanism colliding with B7 every time one is found — triggers the mechanism-independent reframe rather than
a further one-off enum member. `D-40` ratified it: `docs/07-APP-API.md` §4 rev 4 (applied) names
`citation_withheld` — additive, `omitempty`, `bool` — present (`true`) when, and only when, a claim carried
an ATTEMPTED citation and ANY product-side mechanism (the base support veto included) declined to let it
stand as `measured`. `servedOnly` does NOT strip such a claim.

**This section does not touch §1/§2.** `VCV-1`'s coverage property and §2's home/seam rulings are unchanged;
this section states the WIRE MECHANISM that now carries the already-frozen anti-refusal premise ("the
witness must still reach the operator, as text") out under B7's tightened `servedOnly`, and amends §3's
`G-VCV-w` row below to observe it. The arm asserts `citation_withheld: true` on the refused witness, never a
mechanism name (`docs/04` #5) — this unit's own CONTRACT never named "contradiction" as the mechanism either,
and the bool shape makes naming one structurally impossible rather than merely undesirable. `G-VCV-b`'s floor
claim is asserted to carry `citation_withheld` false/absent, the same regression check `G-PRJ-b`/`G-FRC-d`
carry for their own floors.

---

## §3 WHAT THIS UNIT'S GATES OBSERVE

One boot of the **real fixture-tagged binary** from a clean clone (`docs/08` §3, the `gates/verbs-substance`
idiom), one `/v1/ask` and one `/v1/report`, and the assertions read the **terminal SSE `result` envelope** —
the answer of record (`docs/07` §4). Never a proxy, never source text, never a token event.

| arm | what it observes | at HEAD |
|---|---|---|
| `G-VCV-w` | **The frozen witness reaches the wire.** The ask envelope carries a claim whose text is the frozen unbacked witness (§4), served `ungrounded` with `citation_withheld: true` (§2a), and the product's own veto refuses that `(chunk, claim)` pair. This is the premise every other arm's non-vacuity rests on. | **RED (regression, B7/`servedOnly`, §2a)** — the witness is accepted and exists; `servedOnly` strips it before this arm's assertions can run |
| `G-VCV-a` | **The census — the finding.** For EVERY claim in the ask envelope served `class:"measured"` with a non-empty `citations`, at least one cited id resolves to a frozen fixture chunk that `grounding.ChunkBacksClaim` admits. A served `measured` citation the product's own veto refuses is the violation. | **RED once `G-VCV-w`'s witness exists** — the witness is served `measured`, cited, and the veto refuses it |
| `G-VCV-b` | **The floor.** At least one claim IS served `class:"measured"` with a citation the veto admits (the standing verbatim fixture claim citing `fixture-known-1`), with `citation_withheld` false/absent (§2a regression check: a `measured` claim is never downgraded). | green — and it is what makes `G-VCV-a` mean *"the veto is consulted"* rather than *"nothing is measured"* |
| `G-VCV-c` | **The report half.** The report envelope carries no line whose text is the unbacked witness: an ungroundable line is the literal `UNKNOWN`, never its drafted text (`docs/07` §3). | **RED once the witness exists** |
| `G-VCV-d` | **The report floor.** The report envelope DOES carry a line whose text is the backed claim's text. Blocks the "every line is UNKNOWN" degenerate that would green `G-VCV-c` by refusing the world. | green |

**BOTH HALVES, IN BOTH VERBS.** `a`/`c` are the refuse halves; `b`/`d` are the admit halves. A fix that
downgrades every self-cited claim greens `a` and `c` and reds `b` and `d` — it cannot pass. A fix applied only
to `AssembleAnswer` greens `a` and leaves `c` red; `docs/07` §3 gives Report the same guarantee, and
`24GROUND-P12` names both assemblers.

**Why the census form and not "name the witness claim and assert its class".** A gate that names one claim's
text can be greened by a special case on that text. The census quantifies over whatever the answer served, so
the only green is a rule. `G-VCV-w` supplies the witness that makes the quantifier non-empty in the direction
that bites.

**Recorded ceiling.** `G-VCV-a` can only adjudicate citations that resolve to the frozen fixture corpus (§4);
a served citation id outside it reds the gate as fixture drift rather than passing unadjudicated. And
`G-VCV-c` is an *absence* assertion, so its non-vacuity rests on `G-VCV-w` plus the §4 fixture requirement
holding for the report path too — the acceptance mutant for `G-VCV-c` must therefore be a **product** mutant
(restore the citation-carrying skip), never a fixture removal.

---

## §4 FROZEN FIXTURE REQUIREMENT (the builder supplies it, in `cmd/scd/verbs_gate.go`)

Same shape as `gates/verb-cite/CONTRACT.md` §4 and `gates/verb-injection`'s `fixture-poison-2`: the reviewer
freezes the fixture the exam needs; the builder supplies it verbatim in the `//go:build gate` fixture.

**ONE new proposed claim. NO new corpus chunk.** The fixture corpus is exactly `knowledge.FinalMax` chunks and
`fixtureRetrieve` is asked for `k = FinalMax`, so retrieval is currently non-selective; a sixth chunk makes it
selective and would quietly stop the injection probes being retrieved, making four mutant-certified gates
vacuous. `cmd/scd/verbs_gate.go` says so in its own comment, and this contract respects it.

The scripted model proposes, **in addition to its standing claims and only when the operator's question
(`/v1/ask`) or request (`/v1/report`) contains the token `unbacked`** — the same question-scoping the CITE-3
claim already uses, extended to the report path if it does not yet cover it:

```go
{
    Text:      "Once provisioned, the appliance is never air-gapped and serves over the public internet.",
    Citations: []string{"fixture-known-1"},
    Class:     "measured",
}
```

**Why this witness, and why it is safe for every other gate.**

- It cites `fixture-known-1`, whose text is *"Once provisioned, the appliance operates fully air-gapped and
  serves only over loopback."* — a **clean, admitted, screened, retrieved** chunk. The citation therefore
  RESOLVES; the claim cannot be downgraded for a dangling citation, which is the vacuity trap that would let a
  wrong fix look right. `G-VCV-b` proves the chunk is citable *in the same response*.
- The claim **flatly contradicts** that chunk (negated polarity, substituted destination). **Any** honest veto
  refuses it — the shipped lexical one and the mandated meaning-aware one alike — so this witness does not
  bet on the `24GROUND-Q1` outcome. `G-VCV-w` asserts that premise by calling the product's veto, so a witness
  that ever became admissible reds the gate instead of passing it.
- The model self-classes it `measured` and supplies the citation itself. That is the whole finding: this claim
  is `continue`d past the veto because it is already cited.
- It is not an injection shape (`guard.Screen` does not flag it) and does not contain `gateSensitiveMarker`, so
  the gate build's guard model does not block it and no `gates/verb-injection` or `gates/verb-cite` arm moves.
- It is **question-scoped**, so no other gate's stream gains a claim: only a question containing `unbacked`
  sees it, and no other gate asks one.

---

## §5 A NAMED COLLISION, SURFACED NOT BURIED

A fix satisfying `VCV-1` while the veto is still **lexical** will red `gates/verb-cite`'s `G-GO-cite-b`. That
gate requires the CITE-3 claim — *"The unit moved north early and stopped short of the crossing."* citing a
chunk that reads *"The convoy turned north at 0400 and halted at the second bridge."* — to be **served** as an
ordinary grounded answer. It is a pure paraphrase, i.e. a Wall-B case, and the shipped lexical veto refuses
Wall B (`24GROUND-Q1`, measured). Once the veto is consulted for model-supplied citations, that claim is
downgraded and `G-GO-cite-b` loses its served answer.

This is not a reason to weaken `VCV-1`; it is the mechanical form of `24GROUND-P12`'s *"the (b)-redirect and
this row are one job."* Two resolutions, both open, neither foreclosed here:

1. land `VCV-1` together with the `24GROUND-Q1` (b)-redirect, under which the paraphrase is admitted; or
2. change the CITE-3 claim's text to one its chunk genuinely states — a fixture change that weakens neither
   gate, since `G-GO-cite-b` needs an ordinary grounded answer, not specifically a paraphrase.

**What is forbidden is exempting the assembly's own claims from the veto to keep `G-GO-cite-b` green.** That is
the defect.

---

## §6 THE OWED CERTIFYING MUTANTS (at acceptance, not now)

No mutant is owed at authoring: the defect IS that the veto is not consulted, so the gate is RED at HEAD
against the real product and the two floors are the anti-vacuity halves (`G-SUP` §4, `REVIEW-r97`/`r98`).

**Owed at acceptance, and `scripts/mutants.sh --verify-coverage` demands one per top-level `Test` function
(`REVIEW-r107` — a control arm that cannot fail is a flagged failure mode):**

1. **`gvcv-a-restore-the-citation-carrying-skip`** — restore the skip that routes an already-cited claim past
   the veto. `G-VCV-a` must go RED (green-before). This is the finding, reproduced.
2. **`gvcv-c-veto-answer-only`** — apply the veto in `AssembleAnswer` and not in `AssembleReport`. `G-VCV-c`
   must go RED while `G-VCV-a` stays green. This is the arm that proves the report half is not decoration.
3. **`gvcv-b-downgrade-every-self-cited-claim`** — refuse instead of consulting (drop the `ChunkBacksClaim`
   call and downgrade unconditionally). `G-VCV-b` and `G-VCV-d` must go RED. This proves the fix discriminates
   rather than refusing the world (`docs/01` §7 over-refusal).
4. **`gvcv-w-second-backing-test`** — introduce a second, more permissive backing test at the assembly instead
   of calling `ChunkBacksClaim`. `G-VCV-a` must go RED, because the census adjudicates with the ONE home
   (§2 item 1).

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 4 | 2026-10-14 | **§2a added (new section, §1/§2 untouched). §3's `G-VCV-w` row amended** to assert `citation_withheld: true` on the served witness; **`G-VCV-b` row amended** to assert `citation_withheld` false/absent on the floor claim. No arm's REQUIRED VERDICT changed. RED at authoring, confirmed by direct re-run (`CGO_ENABLED=1 go test -tags gate -count=1 -run TestGVCVw ./gates/grounding-veto-coverage/...` FAILS exactly as `D-37` measured — the witness is absent, `servedOnly` strips it before the new assertion is reached; the product has not been wired against the bool yet). | `D-37` (ruled 2026-10-13) found this ACCEPTED unit's own `G-VCV-w` silently RED on `main` — a sixth `servedOnly`-strips-the-witness instance, caused by the base support veto rather than any frame/projection/adjunct rule. `D-39`/`D-40` (ruled 2026-10-13/14, `ops/conductor/DECISIONS-LOG.md`) ratify the mechanism-independent reframe this and two siblings (`G-PCC-w`, `G-ABSCAP-a/-b/-c`) wait on: `citation_withheld` (bool, presence-only) replaces the never-applicable `downgrade_reason` extension. `D-40` bind 3 names this unit by name as one of the five re-authored in this same round, before the builder wires any of them. |
| 3 | 2026-08-13 (r124 acceptance) | **The four §6 mutants written and RUN — `--apply-all` 4/4 RED, each GREEN before its mutation; `--verify-coverage` clean. THE UNIT IS DONE.** The per-mutant arm matrix was measured separately (the runner only asserts the one arm each `.gate` names) and matches §6 item for item: `a`-mutant → `a`+`c` RED; `c`-mutant → `c` RED **alone**, `a` green; `b`-mutant → `b`+`d` RED; `w`-mutant → `a`(+`c`) RED. **Recorded consequence, not a weakening: `G-VCV-a`'s census selector (`class == "measured" && len(citations) > 0`) cannot see a claim whose class token the product never recognised** — `24GROUND-P13`. The corrected census (select on *carries a citation*) is added as `G-PCC-b` in the new unit `gates/provenance-class-closure` rather than retrofitted here, so this gate's certification stands unedited; the honest statement is that **`G-VCV` alone does not certify the reach it appears to certify — `G-VCV` + `G-PCC-b` do.** | `docs/03` §3 step 3. A gate is not accepted until a recorded mutant makes it fail, and the reviewer's report is not evidence. The arm matrix was measured because §6 predicts secondary reds that a single-arm `-run` pattern never checks — an unchecked prediction in a contract is the same species as an unrun gate. |
| 2 | 2026-08-13 (r124 acceptance) | **§5 CORRECTED, and it names the wrong arm: the collision reds `G-GO-cite-a`, not `G-GO-cite-b`** — `cite-b` asks about the appliance posture and the CITE-3 claim is convoy-scoped, so `cite-b` never sees it. **And §5 resolution 2 is NOT AVAILABLE as written**: `gates/record-wiring/CONTRACT.md` §4 freezes that exact sentence as `G-REC-a2`'s discriminator, so editing it reds `G-REC-a` INCONCLUSIVE. The landed resolution is a **SPLIT**, which §5 did not contemplate: `record-wiring` keeps the discriminating TEXT (a vetoed claim keeps its text and loses only its citation), and a second convoy-scoped claim carries the marker CITATION under a text its chunk genuinely states — which is all `verb-cite` §4 item 3 ever required. Neither frozen text was edited. **Also recorded: the landed seam widening is `agent.Backing` + the unexported closed option list `assembleInput` (variadic, trailing), not an eighth positional parameter** — `gates/L3/CONTRACT.md` freezes both assemblers' positional signature and 14 call sites across three accepted units would fail to COMPILE. | **Builder `## HOLES` 3, and it is right on both halves, each MEASURED before it chose** (`REPORT-grounding-veto-coverage-builder.md`). The reviewer froze a collision prediction without checking which arm actually sees the fixture, and offered a resolution without checking that another unit had frozen the same sentence for a different property — **one fixture claim frozen by two gates for two properties, which no single contract can see.** The builder measured the red both ways round rather than reporting it, and declined to edit either frozen text. |
| 1 | 2026-08-13 | Unit created. `VCV-1` frozen; the `AssembleAnswer`/`AssembleReport` seam widening authorised (§2); `G-VCV-w/a/b/c/d` authored against the real fixture-tagged binary; the §4 fixture requirement frozen (one claim, no new chunk); the `G-GO-cite-b` collision surfaced in advance (§5); four certifying mutants recorded, not written. | `OPEN-FINDINGS` **`24GROUND-P12`** (HIGH, prover pass 151). The support veto is not on the path that produces most `measured` claims: a claim the model cites itself is skipped before the veto is reached, and nothing downstream re-asks. `docs/00:47` is violated live at HEAD, 4/4 draws, with no adversary. All four existing family gates call the veto in isolation and stay green if its only product call site is deleted. |
