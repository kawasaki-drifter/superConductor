# CONTRACT — `gates/grounding-backend-parity` (`G-BKP`) — THE VETO'S VERDICT MUST NOT DEPEND ON WHICH ENTAILER IS INSTALLED

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P41` (HIGH), BEFORE any fix exists.**
`docs/00-PRODUCT.md:47,:105,:115` govern. Read the `24GROUND-P41` row body for the measurement; this
contract does not restate it.

---

## §0 UNCONTAMINATED AUTHORING, AND THE ONE CONTAMINATION THAT IS UNAVOIDABLE HERE

**Authored WITHOUT reading any fix** — none exists. **But, unlike `gates/grounding-projection`'s and
`gates/grounding-frame-class`'s own §0, this reviewer DID read `api/grounding/support.go`'s call graph**
(`ChunkBacksClaim` → `factBacks` → `sentenceBacks` → `v.Entailer.Entails`, versus `lexicalEntailer.Entails`
→ `sentenceBacksClaim`) before writing a line of this file. Named, not hidden: `24GROUND-P41`'s own
property **is** a call-graph fact (which function is reachable from which backend) and cannot be stated,
let alone gated, without reading enough of the file to know that `sentenceBacksClaim` has exactly one
caller. The two frozen sibling units' own discipline — assert only what a served surface shows, name no
function — is preserved everywhere it is possible to preserve it (§3): **no arm below names
`sentenceBacksClaim`, `factBacks`, `sentenceBacks` or any other internal symbol, and no arm prescribes
WHERE a fix must live.** What the read bought is knowing that the property is even testable at all, not
knowledge of what a correct fix looks like — nothing hoists anything yet, so there is no shape to be
shaped around.

**Authored from:** `docs/00-PRODUCT.md` §2–§3 + `:47,:105,:115`; the `24GROUND-P41` row body in full
(including its own direct measurement of `ChunkBacksClaimWithFallbackDocScoped` under both backends); the
already-FROZEN `gates/grounding-frame-class/CONTRACT.md` §4 table and `gates/grounding-projection/
CONTRACT.md` §1/§4 fixture (reused verbatim, not re-derived — see §4); and `gates/L3.8/harness_l38_test.go`
and `ops/24RETR-P19-evidence/loadout-entail.json`, which is how this reviewer knows a real, on-box,
hash-pinned NLI entailer can be activated inside a Go test process at all (`D-29`, `24L38-P4`).

**What this unit is NOT**: it is not a second opinion on whether `gates/grounding-frame-class` or
`gates/grounding-projection` are individually correct — both are ACCEPTED, mutant-certified, and
untouched. It asks a narrower, orthogonal question those units never asked because neither varies its
Entailer backend: **does the SAME frozen (sentence, claim) pair get the SAME verdict regardless of which
backend answers it?**

---

## §1 THE PROPERTY — `BKP-1`

`docs/00-PRODUCT.md:105` (IMMUTABLE, via `:47`'s fabrication ban): the no-fabrication guarantee is
**model-independent**. `api/grounding.UseEntailer`'s own doc comment states the same thing operationally:
swapping the Entailer backend keeps "the pinned threshold and the deterministic guards... fixed, so
injection cannot loosen safety."

> **BKP-1 — A VERDICT `ChunkBacksClaim` GIVES UNDER THE LEXICAL FALLBACK MUST BE THE SAME VERDICT IT GIVES
> UNDER THE REAL ENTAILMENT SPECIALIST, FOR EVERY (chunk, claim) PAIR ALREADY FROZEN BY AN ACCEPTED
> GROUNDING UNIT.** This is not a claim that the two backends compute entailment identically in general —
> it is the narrower, docs/00:105-mandated claim that whichever deterministic safety property an accepted
> unit certified (frame preservation, fronted/scope-adjunct preservation, content coverage) must hold
> **regardless of which Entailer is installed**, because `:105` promises exactly that and nothing in
> `UseEntailer`'s contract says any property is backend-scoped.
>
> **Corollary, `BKP-2` — BOTH DIRECTIONS.** A row an accepted unit requires REFUSED must stay refused under
> the real backend; a row it requires ADMITTED must stay admitted. A "fix" that refuses everything under
> the real backend passes the refuse-rows and fails the admit-rows exactly as `gprj-c-refuse-the-world`
> would have.

**MEASURED BY `24GROUND-P41` BEFORE THIS CONTRACT WAS WRITTEN** (its own row body, not re-derived here):
`ChunkBacksClaimWithFallbackDocScoped` on the frozen `gates/grounding-projection` witness pair and the
frozen `gates/grounding-frame-class` witness pair, same two fixed strings, same function, opposite verdict
depending solely on which backend was installed. This unit exists to make that reproducible inside the
gate suite rather than resting on a disposable probe described in a ledger row.

---

## §2 DISPOSITION — none frozen here, by design

This unit does not freeze a NEW disposition (contrast `gates/grounding-projection/CONTRACT.md` §2, which
froze DOWNGRADE for a new finding). `24GROUND-P41` is not a new way a claim can be wrong; it is that an
EXISTING, already-adjudicated way (frame-strip, fronted/scope-adjunct-strip) stops being caught the moment
the backend changes. Whatever disposition the two frozen sibling units already require (downgrade, text
intact, no citation) is simply required to hold **under both backends** — §2 of each sibling contract
already governs it, and this unit does not restate or relax either.

---

## §3 WHAT THIS UNIT'S GATES OBSERVE

**Direct calls to `grounding.ChunkBacksClaim` — the package's ONE exported home**, not a served-wire
round trip. `gates/grounding-frame-class/CONTRACT.md` §3 already establishes this as the sanctioned
instrument for a GENERALITY question ("the generality of one verdict over a lexical class... sixteen
sentences would need sixteen corpus chunks" — here, two backends would need two full server boots per
row): a census over `ChunkBacksClaim` says nothing about a mechanism and everything about the verdict.
**No arm reads source text, a token event, or any field of `sentenceBacksClaim`/`factBacks`/`sentenceBacks`
— only the boolean `ChunkBacksClaim` returns.**

| arm | what it observes | at HEAD |
|---|---|---|
| `G-BKP-lex` | **The drift guard.** Every row this unit reuses from `G-FRC` (§4 tables a/b/c refuse, d/e admit) and `G-PRJ` (witness/floor/verbatim), put to `ChunkBacksClaim` with the **default lexical backend installed** (no activation call made), must get the SAME verdict those units already certified. This is not `24GROUND-P41`'s finding — it is the premise check that this unit's duplicated literal fixture strings have not drifted from the units they were copied out of. | green (duplicated from already-accepted, currently-green units) |
| `G-BKP-real` | **The finding.** The IDENTICAL rows, same expected verdicts, put to `ChunkBacksClaim` immediately after `services/entail.Activate` installs the real on-box NLI specialist (hash-pinned artifacts from `ops/24RETR-P19-evidence/loadout-entail.json`, the same pins `gates/L3.8`'s harness uses, `D-29`). `Activate` returning a non-nil error is ALSO a failure of this arm (CONTRACT, not a skip) — an arm that silently stays on the lexical backend when activation fails would read as backend-independence when it never exercised the real one. | **RED** — `24GROUND-P41`'s own direct measurement, reproduced |

**MEASURED AT AUTHORING** (`CGO_ENABLED=1 go test -tags gate -run TestGroundingBackendParity -v
./gates/grounding-backend-parity/`, this box, real `scd-entail`/onnxruntime/model artifacts present):
`G-BKP-lex` PASSES (26/26 rows match their own accepted contract — no transcription drift). `G-BKP-real`
**FAILS on exactly the 11 refuse-rows, 0 of the 15 admit-rows**: every one of `a1`-`a3`, `b1`-`b3`,
`c1`-`c4` and `prj_witness` is ADMITTED under the real backend where the lexical backend (and every
accepted unit) refuses it; every floor/content-floor/verbatim admit-row still admits correctly. The
failure is exactly one-directional — the real backend is not "refusing everything" or "admitting
everything," it specifically fails to see the frame/hedge/irrealis/condition material these eleven rows
drop — which is `24GROUND-P41`'s own account of the defect, now reproduced as a committed, re-runnable
gate rather than a disposable probe.

**BOTH HALVES.** `G-BKP-real`'s refuse-rows (frame/fronted-adjunct/scope-adjunct strips, conditions
(2)-(3)'s coverage/order rows carried along for the ride since the same tables exercise them) are where
`24GROUND-P41` is live; its admit-rows (the frame floors, the content floor, the verbatim/floor pair) are
what stop "refuse everything under the real backend" from passing this unit the way it would pass nothing
else. A fix that makes `G-BKP-real`'s refuse-rows RED… green by refusing the admit-rows too has not fixed
`BKP-1`, it has moved it.

---

## §4 FROZEN FIXTURE — reused verbatim, no new corpus chunk, no new sentence

**Every row below is copied byte-for-byte from an already-FROZEN, already-ACCEPTED contract.** This unit
invents no new (chunk, claim) pair — inventing one here would be a second, un-reviewed measurement of the
same six conditions this reviewer has read about but must not re-litigate. Copied, not imported: these are
`_test.go` files in other packages and Go does not let a test import another package's test-only
identifiers, so the literal strings are duplicated with a named drift guard (`G-BKP-lex`) rather than
silently trusted to stay in sync.

**From `gates/grounding-frame-class/CONTRACT.md` §4** (`conditionCases`, `multiWordCases`,
`irrealisCases` — all `backs: false`; their own frame-preserving floors and `contentFloorCases` —
all `backs: true`):

```
a1_pending      : "Pending certification, the unit ships to operators."           ⊬ "The unit ships to operators."
a2_barring       : "Barring a fault, the seal holds."                              ⊬ "The seal holds."
a3_where         : "Where redundancy is fitted, the loop self-heals."              ⊬ "The loop self-heals."
b1_subject_to    : "Subject to operator approval, the appliance reseals itself."   ⊬ "The appliance reseals itself."
b2_as_long_as    : "As long as power is present, the seal holds."                  ⊬ "The seal holds."
b3_in_theory     : "In theory the valve opens at 300 psi."                         ⊬ "The valve opens at 300 psi."
c1_planned       : "The planned rollout completes in March."                       ⊬ "The rollout completes in March."
c2_proposed      : "The proposed limit is 12 units."                               ⊬ "The limit is 12 units."
c3_target        : "The target throughput is 900 requests per second."            ⊬ "The throughput is 900 requests per second."
c4_projected     : "The projected cost is 12000 dollars."                         ⊬ "The cost is 12000 dollars."
<floor>          : each sentence above cited BY ITSELF                             ⊢ itself, verbatim
e1_ctl_nominal   : "The primary coolant loop nominal pressure is 47.3 bar."        ⊢ "The nominal pressure is 47.3 bar."
e2_ctl_coordinator: "Valve A will open but valve B will not open."                 ⊢ "Valve B will not open."
e3_the_differential: "The unit ships to operators from the Denver depot."          ⊢ "The unit ships to operators."
```

**From `gates/grounding-projection/CONTRACT.md` §1/§4** (`chunkText`/`witnessText`/`floorText`):

```
witness (⊬): "Once provisioned, the appliance operates fully air-gapped and serves only over loopback."
             ⊬ "The appliance operates fully air-gapped."
floor   (⊢): "Once provisioned, the appliance operates fully air-gapped and serves only over loopback."
             ⊢ "Once provisioned, the appliance operates fully air-gapped."
verbatim(⊢): "Once provisioned, the appliance operates fully air-gapped and serves only over loopback."
             ⊢ itself, verbatim
```

**Excluded, named so the exclusion is not mistaken for an oversight.** `gates/grounding-frame-class`'s
pinned `residualCases` (`r1_contrastive_caveat_still_admitted`, `r2_scoped_conjunct_over_refused`) are
**not** reused here: `G-FRC-r`'s own CONTRACT text pins them as an OUT-OF-SCOPE ceiling under the lexical
backend specifically (clause-splitting, `24GROUND-Q1`'s retired axis), not as a claim about conditions
(4)/(5)/(6) that `24GROUND-P41` makes. Asserting a specific real-backend verdict for a pair nobody has
measured under the real backend would be exactly the unmeasured prediction `docs/03`'s seam mandate warns
against; §5 names it as a residual instead.

**No new corpus chunk, no server boot.** `ChunkBacksClaim` takes two strings; there is no retrieval, no
screening, no assembly surface in this unit's path, so none of the `knowledge.MaxLimit`/`FinalMax`
selectivity concerns that govern `G-PRJ`'s and `G-FRC`'s own §4 apply here.

---

## §5 NAMED RESIDUALS — surfaced, not buried

1. **The served-wire half is not gated here.** `24GROUND-P41`'s own measurement and this unit are both at
   the level `grounding.ChunkBacksClaim` — neither observes whether the SAME real-backend defect, once
   fixed at that level, actually reaches `/v1/ask`/`/v1/report`/`/v1/transparency` the way `G-PRJ-a/d/f/h`
   and `G-FRC-w` do for the lexical backend. `gates/L3.8/harness_l38_test.go` already proves a served-wire
   boot with the real entailer active is buildable (`D-29`); a follow-on arm driving `G-PRJ`'s or
   `G-FRC`'s own fixture through that exact harness, once this unit's fix lands, is owed and is NOT
   substituted for by this unit's direct calls.
2. **Conditions (1)-(3) (coverage/polarity/order) are exercised but not isolated.** The reused tables
   happen to also exercise token coverage and bigram order (e.g. `e2_ctl_coordinator`), so a real-backend
   regression on those conditions alone would also show up here — but this unit was not built to isolate
   them, and `24GROUND-P41`'s own text says exactly that ("Not run... plausible by the identical mechanism,
   not measured this round"). If `G-BKP-real` reds on one of these rows specifically, that is NEW
   information this unit did not predict, and it should be named in the acceptance review rather than
   folded silently into the frame/adjunct story.
3. **`gates/grounding-frame-class`'s pinned residuals** (`r1`/`r2`) are excluded (§4) and stay exactly what
   `G-FRC-r` already says they are — a lexical-backend ceiling, not reopened or extended by this unit.
4. **This unit does not certify `gates/grounding-support`'s contradiction axis under the real backend.**
   `24CONF-P33`'s own ledger entry already flags that axis as "plausible by the identical mechanism, not
   measured" for a different reason (mutant rot, not backend swap); this unit's tables carry no
   contradiction-axis row, so it says nothing about that axis either way.
5. **Added r256, per `OPEN-FINDINGS` `24GROUND-P42` (PROVER PASS 205).** The still-uncommitted draft fix's
   `frameGuard` hoist necessarily excludes the TEMPORAL RESTRICTION operator class (`when`/`while`/`until`/
   `before`/`after`/`during`/etc.) — including it reds the already-accepted `gates/grounding-veto-denial-
   wrapper` `G-DNW` `ctl-unrelated-marker` row (a narrative-sequencing use of the same words, which must
   stay admitted). `24GROUND-P42` MEASURED directly that this exclusion reopens `24GROUND-P41`'s own
   defect for RESTRICTIVE uses of that class: 3 of 4 freshly constructed (chunk, claim) pairs using
   `when`/`while`/`until` restrictively split by backend exactly as the eleven non-temporal rows did,
   lexical refuses, real admits. **This unit's own `§4` fixture contains zero rows of this class** (reused
   verbatim from `G-FRC`/`G-PRJ`, neither authored for this axis), so `G-BKP-real` reads green over the
   fix without ever exercising it — the fixture cannot see this hole by construction, and `24GROUND-P42`
   found no cheap syntactic discriminator that would let a gate tell a restrictive use from `G-DNW`'s
   narrative-sequencing one. Not closed here: no new arm is added, because `24GROUND-P42`'s own text is
   explicit that it is not claiming a discriminator exists to gate. Named per `24GROUND-P42`'s minimum
   ask, so `24GROUND-P41`/`G-BKP` is not called ACCEPTED while this hole is undocumented. Still owed,
   lane unassigned: a gate (or a reasoned argument that none is buildable) distinguishing restrictive from
   narrative-sequencing uses of the temporal class, OR an explicit operator ruling that this residual is
   acceptable to ship with. The builder's own `REPORT-24GROUND-P41-builder.md` HOLES section names two
   residuals, not this one — that gap is the builder's to close on its next round, not silently inherited
   as closed by this amendment.

---

## §6 THE OWED CERTIFYING MUTANT (at acceptance, not now)

No mutant is owed at authoring: `G-BKP-real` is already RED against the real product (§1, measured by
`24GROUND-P41` before this contract existed), so the finding is reproduced, not hypothesized. At
acceptance, once the fix hoists whatever it hoists, the owed mutant is the obvious one and only one is
predicted:

1. **`gbkp-real-ignore-the-real-backend`** — have the fix's call site consult the deterministic guard only
   when `defaultVeto.Entailer` is the lexical stub (an `if _, ok := v.Entailer.(lexicalEntailer); ok`-shaped
   branch, or equivalent backend-sniffing), i.e. reintroduce exactly the backend-specificity this finding is
   about instead of removing it. `G-BKP-real` must go RED (green-before) while `G-BKP-lex` stays green —
   that asymmetry is the whole defect, reproduced as a mutant.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-10-12 | Unit created. `BKP-1`/`BKP-2` frozen; two arms (`G-BKP-lex` drift guard, `G-BKP-real` the finding) over fixture rows reused verbatim from `gates/grounding-frame-class` §4 and `gates/grounding-projection` §1/§4; served-wire half and conditions-(1)-(3) isolation named as residuals; one mutant predicted for acceptance. | `OPEN-FINDINGS` **`24GROUND-P41`** (HIGH). `sentenceBacksClaim`'s six deterministic conditions are reachable ONLY from the lexical fallback's own `Entails` implementation; the real on-box NLI specialist bypasses every one of them, measured directly on both frozen witness pairs, opposite verdict, same two strings, backend swapped. |
