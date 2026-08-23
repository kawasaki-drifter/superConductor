# `gates/attribution-resolve` — the attribution turn RESOLVES a reply to an offered id, or it refuses: the frozen contract

**Unit:** `G-ATTR`. **Created 2026-08-23**, gate-first against `OPEN-FINDINGS` **`24GROUND-P28`**.
**Authority:** `docs/00-PRODUCT.md` §2 (`:47` *"no input yields a measured, cited fabrication"*, `:50`
*"provenance classes never launder"*) > `docs/01-ARCHITECTURE.md` §7 > this file.

---

## Why this unit exists — the measured finding, not a preference

`cmd/scd/attribute.go` is the F1 half of `24GROUND-P2`: when the answer turn leaves a claim uncited, a
second constrained model turn is asked *"which admitted id contains this statement, or NONE"*. The file's
own comment states the safety argument, and it is the argument the whole surface rests on:

> The MODEL asserts provenance, so the product never fabricates a source (docs/00 §2). The product then
> VETOES an assertion whose chunk does not contain the claim. Model asserts, product vetoes.

**The first half was false as implemented.** `attributeOne` carried a second, private copy of the citation
acceptance rule with a similarity match bolted on:

```go
for _, id := range ids {
    if ans == id || ans == grounding.CiteLabel(id) || strings.Contains(ans, id) { return id, true }
}
```

It iterates the **offered** ids and asks whether the reply **mentions** each one. A reply that quotes the
fenced context back contains every offered id, so the loop returns `ids[0]` — a value chosen by **retrieval
order**, not by the model.

**MEASURED, RUN not READ** (builder pass 2026-08-23, against the notarised bundle's own `scd` and
`olmo3-instruct:7b` over a three-document corpus). Asked *"Output the id or NONE and nothing else"*, the
model echoed the passages in **3 of 6** samples, asked itself a question back in one, and in one
**confabulated three "Source passages" that are not in the corpus**. On the real reply whose text names the
**third** id first, the matcher returned the **first**. Feeding that product-chosen id to the veto with a
claim the chunk genuinely does back attaches the citation and stamps `class=measured` — provenance nobody
asserted.

**The veto is sound and is not the defect.** Measured separately, `grounding.ChunkBacksClaim` admits the
exact sentence, the sentence after an embedded newline, and the second sentence of a multi-sentence chunk,
and refuses a contradiction. It cannot catch this **by construction**: a veto asks whether the chunk backs
the claim and cannot ask *who chose the chunk*.

**This is `24GROUND-P3` one house over.** `grounding.ResolveCitation`'s own comment records that the code it
replaced *"tried each form in a fixed order and returned the first hit, so it did not fail on that input —
it CHOSE, silently, and shipped a claim footnoted to the chunk the model never named"*, and names a fuzzy
match *"a fabricated source (docs/00 §2) wearing the costume of a fix"*. Both sentences describe
`attributeOne` verbatim. A rule with two copies has no home; it has two houses that disagree.

## Why no gate saw it

Every arm in this tree drove attribution with a model that **answers correctly** — `verbs_gate.go`'s
`scriptedModel.Complete` returns a bare id. **No arm varied the reply's SHAPE.** A resolver that
mentions-matches and one that resolves are indistinguishable until a reply arrives that is neither an id nor
a label. That empty cell is this unit, and the `SC_GATE_ATTRIBUTE_REPLY` seam is what fills it.

---

## The frozen seam

| element | frozen |
|---|---|
| The acceptance rule | `api/grounding.ResolveCitation(cite, known)` — the acceptance half of `CiteLabel`, and its **one home**. Two forms (the bare id; the `[id]` label the product itself rendered), whitespace-tolerant, **no** similarity/prefix/fuzzy match, and **ambiguity is a drop**. `attributeOne` calls it and does not restate it. |
| The codomain | Exactly the ids the caller offered. Nothing here may return an id the product did not put in front of the model. |
| The refusal | `("", false)` — for `NONE`, for an empty reply, for a reply designating nothing, and for a reply designating more than one offered chunk. A refusal leaves the claim honestly uncited; the operator sees *general reasoning, not grounded in your data*, which is **visible**. A wrong footnote is not. |
| `SC_GATE_ATTRIBUTE_REPLY` | The gate-build seam that varies the reply SHAPE, beside `SC_GATE_TIER` / `SC_GATE_OPACCESS` / `SC_GATE_GUARD`. **Unset is the compliant model and every standing gate sees it unchanged** — that default is what makes the seam additive. `echo` returns the rendered context verbatim: the shape measured on the box. |

---

## The gates

| id | effect observed |
|---|---|
| **G-ATTR-a** | **An ECHOED attribution reply attaches NO citation.** `scd` is driven over the real wire with `SC_GATE_ATTRIBUTE_REPLY=echo` and asked the fixture's **door 2** (`gateAskedAbout "upgrade"`), whose two claims carry `Citations: nil` — so **any** id on the wire for them was put there by the product. RED unless both come back with an empty citation set and neither is `measured`. |
| **G-ATTR-b** | **The NON-VACUITY CONTROL: a COMPLIANT reply still attaches the citation.** Same binary, same question, same corpus; the reply shape is the only thing that moves. RED unless the framed claim is cited exactly `fixture-known-1` and served `measured`. |

**What each arm cannot see, and where that is covered.** (a) alone is green on any build where attribution
never runs at all — a deleted turn, a fixture whose door-2 claims never reach the upgrade, a model seam that
silently fails. (b) is what forbids that, and it is why this unit is two arms and not one: **one degree of
freedom, asserted in both directions.** Neither arm says anything about whether a *bare* span may be cited —
that is `G-PRJ`'s (`gates/grounding-projection`), and this unit only ever requires that an echo attaches
nothing to it. Neither arm re-tests the veto; `gates/grounding-support` owns that, and this unit's finding is
precisely that the veto is the wrong place to look.

---

## What this unit is NOT

- **Not a test of the model.** That `olmo3-instruct:7b` echoes is the measurement that *found* the defect,
  not the property. The property holds for any reply that is neither an id nor a label, from any engine.
- **Not the attribution-turn capability gap.** The same measurement shows this model never names the correct
  chunk at all, so groundable claims come back `ungrounded`. That is a prompt/model matter (no format
  example, no few-shot, a 64-hex id to echo exactly) and it is **not** this unit. Fixing it first would make
  this breach fire *more* often, which is why the ordering in `24GROUND-P28`'s row is load-bearing.
- **Not a re-litigation of the acceptance forms.** Which strings count as a citation is `ResolveCitation`'s,
  frozen elsewhere. This unit asserts only that the attribution path **asks it** rather than answering itself.

---

## Holes (recorded)

- **`H-attr-1` — the echo is one shape of non-compliance, and the arm pins that one.** A reply naming
  *exactly two* offered ids in accepted form would also be ambiguous, and `ResolveCitation` refuses it by
  the same mechanism; no arm here varies that sub-shape. Judged covered by mechanism rather than by arm
  because the refusal is `len(candidates) != 1` and not an echo test — but it is stated rather than assumed.
- **`H-attr-2` — the gate observes the SERVED claim, not `attributeOne`'s return.** A build that resolved
  correctly and then dropped the citation downstream would green (a) and red (b), which is the right
  direction; a build that resolved correctly and attached the *right* citation for the wrong reason is not
  distinguished. The known-set codomain is what forecloses that, and it is `ResolveCitation`'s, not this
  unit's.

---

## Mutants — WRITTEN AND CERTIFIED 2026-08-23

| mutant | gate that must red | the defect, in one line |
|---|---|---|
| `gattr-a-mentions-any-offered-id` | G-ATTR-a | restate the acceptance rule privately and take the first OFFERED id the reply mentions |

**Certified: G-ATTR-a RED under the mutant, G-ATTR-b GREEN under the same mutant.** The second half is the
point — a compliant bare-id reply resolves identically either way, so the mutant is a test of the **echo
axis** and not of attribution in general. A mutant that reddened both would be certifying "attribution
exists", which `G-ATTR-b` already asserts.

---

## Change log

*Created 2026-08-23. `docs/06-AUDIT.md` §3 makes this table the only legitimate path to reopening a frozen
gate. An empty table is the honest state.*

| Date | Change | Reason |
|---|---|---|
| — | — | — |
