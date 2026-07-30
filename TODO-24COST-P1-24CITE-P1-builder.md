# TODO — `24COST-P1` + `24CITE-P1` (builder)

*Both gated by the reviewer at `b337ddb5`/`5764bf65`. `REVIEW-24STAGE-P7-accept.md` §10 orders them.*

Gate-first state to build against:

| unit | gate | state at HEAD |
|---|---|---|
| `gates/zeroize-staging` §13 | `G-STG-r` | RED, both halves measured (panic escapes + `err=nil` over a readable canary) |
| `gates/zeroize-staging` §13 | `G-STG-s` | GREEN — anti-vacuity control, must STAY green |
| `gates/verb-cite` (new unit) | `G-CITE-a`/`b`/`c` | build-fail: `guard.CorpusChunkForContext` undefined |

---

## 1 — `24COST-P1` (obligations 12/13/14), `services/knowledge`

**12 — the read is BOUNDED BEFORE IT IS ATTEMPTED, and the bound is a question about THIS BOX.**
§13 freezes this as a MECHANISM. `recover()` is explicitly NOT sufficient (it does not catch the OOM throw).

Mechanism chosen: **`availableBytes()` on the RAM scratch the corpus must be WRITTEN ONTO**, decided on the
OPEN DESCRIPTOR's `fstat`. Reasons, in order:

1. It is literally `overwriteInfeasible`'s instrument (`syscall.Statfs`) asked of the read instead of the
   write — §13's own sentence is *"the same question `overwriteInfeasible` already asks of the write, asked
   of the read"*.
2. It is not a constant ceiling, so `G-STG-s`/§9's anti-vacuity holds: the bound moves with the box.
3. **The scratch is a RAM disk this process already made, so "it fits on the scratch" PROVES "it fits in
   this box's memory".** That is what makes one bound cover both the executed regime (> `maxAlloc`) and the
   reasoned OOM-THROW regime (`H-r8-2`), which the reviewer could not construct a fixture for.
4. It is the TRUE precondition regardless of the finding: the corpus is `os.WriteFile`'d onto that scratch
   twenty lines later, so a corpus that does not fit was never servable — refusing early is strictly more
   honest than allocating it first and failing at the write.
5. Decided on the descriptor (`f.Stat()`, not `os.Stat(path)`) — the recorded 24STAGE-P6 law, no TOCTOU
   between the bound and the read.

A non-regular artefact is refused too, and that is part of obligation 12 rather than an extra: a FIFO's
apparent size is 0 and its content unbounded, so no size bound binds it. Precedent: the builder's own
measured `ShredCorpusFile`-over-a-FIFO hang (24STAGE-P6). `descriptorRefusal` already takes this answer.

**13 + 14 — `ReopenCorpus` RETURNS, and the destruction's verdict reaches the operator on non-return exits.**
One mechanism: the existing shred `defer` gains a `recover()` **before** the shred, so every unwinding exit
becomes a return and the `err = survived` assignment lands on a named return that is actually returned.
Obligation 12 is what covers the exit `recover()` cannot see (the throw); this covers the other seven-plus.

- [x] `services/knowledge/staged_read.go` — `readStagedCorpus` + `readInfeasible`
- [x] `sealed_open.go` — recover in the defer; hoist the scratch dir; call `readStagedCorpus`
- [x] the function's doc comment: "seven exits" is now false as written — amend, do not leave the count
- [x] `go test -tags gate -count=1 -run 'TestG_STG_r|TestG_STG_s' ./gates/zeroize-staging/`

## 2 — `24CITE-P1` (CITE-1/2/3)

**Frozen signature:** `guard.CorpusChunkForContext(id, text string, index int) (label, line string, admitted bool)`.

**CITE-1** — `Screen` decides BOTH fields; either Tainted ⇒ `admitted=false`, the chunk dropped ENTIRELY.
Plus `grounding.CitableID(id)`, called rather than copied (`api/grounding` is the one home of that rule;
`services/guard` → `api/grounding` is downhill and acyclic — nothing in `api/` imports `services/`).

**CITE-2** — the mechanism choice, and the contract names two sound fixes. **Chosen: fence the id** —
`line = Spotlight("[" + id + "] " + text)`, `label = id`. Not the surrogate label, for three reasons:

1. **It perturbs no accepted property.** `known` stays keyed by `c.ID`, so `24GROUND-P1`/`G-L3.3e` and every
   L3 mutant keep meaning. A surrogate re-keys the KnownSet and needs a map-back AFTER assembly — the class
   would then be decided over labels and the operator shown ids, which is a content-divergence of its own
   shape and a bug there mis-attributes a footnote to the wrong source.
2. **The operator's footnote still resolves.** A surrogate reaches the wire as `C4`.
3. Composing the WHOLE line before `Spotlight` (rather than framing text and prepending the bracket) is what
   makes `freshFenceToken`'s absence guarantee cover the id too — the id cannot contain the fence token.

**CITE-3** — frozen, NOT gated here, and the reviewer says do not read that as not required (`H-r8-1`).
`answerText`/`reportText` must include what `toWireClaims` emits, so `screenAndMaybeBlock` sees the
`Citations` field. Widening the screened text preserves 24REDACT-P3's `screened ⊇ streamed`.

- [x] `services/guard/citation.go` — `CorpusChunkForContext`
- [x] `cmd/scd/verbs.go` `retrieveKnown` — call it; delete the false "trusted system text" comment
- [x] `answerText` / `reportText` — CITE-3
- [x] `go test -tags gate -count=1 ./gates/verb-cite/` and the whole 24INJ/L3/SPINE/guard-output family

**DONE at `a11bb02d`.** `just gates` 51 ok / 1 FAIL (A03=14 only), `just tripwire` exit 0, `just mutants`
5 rots (all the reviewer's, all stale anchors, every property proven intact) + G-STG-r/s MISSING (owed at
acceptance). Full detail, every measurement and the holes below in expanded form:
`REPORT-24COST-P1-24CITE-P1-builder.md`.

## HOLES

**`H-r9-1` — `index` is a parameter of a frozen signature that my mechanism does not use.** It exists for
the surrogate-label fix; I chose to fence the id (§2 above, with the argument). The signature is the
reviewer's and I am not editing it, but a frozen parameter no mechanism reads is a hole in the freeze, and
if the reviewer wants the surrogate it should say so rather than leaving the choice open and the parameter
mandatory.

**`H-r9-2` — the scratch bound refuses a corpus larger than `scratchSizeMB`, and §13's anti-vacuity text
says "an ordinary multi-gigabyte corpus must still reopen and serve".** With a 64 MB scratch it never could
— `os.WriteFile` onto the scratch was always going to fail. The bound makes a pre-existing limit VISIBLE and
EARLY; it does not introduce one. `G-STG-s` is the arbiter and it is green. Recorded because the contract's
sentence and the product's design disagree and the disagreement is older than this row.

**`H-r9-3` — obligation 14 is satisfied for `recover()`-able exits only.** `runtime.Goexit` and the OOM
throw still discard the verdict. Obligation 12 removes the trigger the row measured; nothing observes the
general property, and no gate can (the reviewer's own `H-r8-2`).
