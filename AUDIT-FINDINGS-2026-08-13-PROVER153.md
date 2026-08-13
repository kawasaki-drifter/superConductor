# PROVER PASS 153 — out-of-loop falsifier — HEAD `3ad90d0d` (previous pass: 152 at `b3d81302`)

Date 2026-08-13. Copy-of-tree probing under `/tmp/prov153`; live tree touched only to append findings.
Accepted since pass 152: `24GROUND-P13`/`G-PCC` (builder `1d71a767`→`ea060713`→`3ad90d0d`), `G-VCV`
accepted at r124 (`dc4ad740`).

---

## §0. The unit I was sent to audit — `24GROUND-P13` / `G-PCC` — is SOUND by run

My own pass-152 exploit, replayed verbatim against the fix, at both assemblers:

```
  class="measured"  -> envelope=ungrounded claim={"…980 litres per minute.","Citations":null,"Class":"ungrounded"}
  class="Measured"  -> envelope=ungrounded claim={…,"Citations":null,"Class":"ungrounded"}
  class="MEASURED"  -> envelope=ungrounded claim={…,"Citations":null,"Class":"ungrounded"}
  class="measured " -> envelope=ungrounded claim={…,"Citations":null,"Class":"ungrounded"}
  class="fact"      -> envelope=ungrounded claim={…,"Citations":null,"Class":"ungrounded"}
```

5/5 closed, text intact, citation dropped, no refusal — exactly CONTRACT §2's frozen disposition. The
`closeClass`/`Known()` shape keeps ONE home for the closed set. **No residual on P13. Cleared.**

---

## §1. NEW FINDING — `24GROUND-P14` (HIGH): the support veto is closed under CONTIGUOUS PROJECTION, so a claim that strips its source sentence's EPISTEMIC FRAME is certified as backed

### Where

`api/grounding/support.go:88` (`sentenceBacksClaim` — the three necessary conditions) ×
`cmd/scd/attribute.go:62` (the veto as the ONLY guard on the product's `ungrounded → measured` UPGRADE) ×
`services/agent/backing.go:146` (`keptCitations` — the veto as the only guard on a model-self-cited
`measured` claim, `24GROUND-P12`'s landed fix) × `docs/00-PRODUCT.md:47` (IMMUTABLE — *"no input yields a
measured, cited fabrication"*) × `:105` (the guarantee is **model-independent**).

### The property claimed

`gates/grounding-support/CONTRACT.md` §2: *"a claim that CONTRADICTS the chunk … is NOT backed by it and
MUST NOT be admitted"*, and `support.go:8-37`: the veto *"must approximate ENTAILMENT, not lexical
overlap"*, checking *"three NECESSARY conditions of 'the chunk states the claim'"*.

### The effect measured

The three conditions are (1) content-token coverage, (2) negation parity, (3) claim-bigram containment.
**All three are CLOSED UNDER TAKING A CONTIGUOUS SUB-SPAN of the source sentence** — a projection is a
token subset (passes 1) and a contiguous subsequence (passes 3), and passes 2 whenever the dropped span
holds no negation marker. Measured by enumeration over one ordinary chunk sentence:

```
CONTIGUOUS-SPAN CENSUS
  chunk: "The vendor claims the QX-1190 pump has a rated flow of 980 litres per minute,
          but bench testing measured 220."
  spans tested (len>=2 words): 190
  ADMITTED as 'the chunk backs this claim': 189  (99%)
```

**And the EPISTEMIC FRAME of a sentence is a PREFIX of it.** Attribution, evidentiality, hedging,
conditionality, temporal restriction and deontic modality are exactly the tokens a projection drops — so
the veto is structurally blind to the one class of meaning-change that lives where it cannot look:

```
ADMIT  claim="The QX-1190 pump has a rated flow of 980 litres per minute."
       chunk="The vendor claims the QX-1190 pump has a rated flow of 980 litres per minute,
              but bench testing measured 220."          <- the chunk's own next clause CONTRADICTS it
ADMIT  claim="The bearing was replaced in March."
       chunk="Maintenance logs suggest the bearing was replaced in March."
ADMIT  claim="The seal is seated."
       chunk="The operator should verify the seal is seated before every run."   <- an INSTRUCTION
ADMIT  claim="Flow exceeds 300 litres per minute."
       chunk="The pump must be shut down if flow exceeds 300 litres per minute." <- a CONDITION
ADMIT  claim="The QX-1190 pump shipped with a bronze impeller."
       chunk="Prior to the 2019 recall the QX-1190 pump shipped with a bronze impeller."
ADMIT  claim="The QX-1190 pump was ever certified for marine use."
       chunk="It is unclear whether the QX-1190 pump was ever certified for marine use."
```

**Controls hold — this is NOT a regression of `24GROUND-P4`/`P9`, and NOT the "refuse everything"
degenerate:**

```
ADMIT   genuine restatement (anti-vacuity floor, G-SUP-ctl)   <- correct
REFUSE  substituted number  ("980" for "220")                 <- P4's fix still bites
REFUSE  negation dropped    (polarity flip)                   <- still bites
```

### MEASURED LIVE, end to end, on BOTH roster models — no adversary, no corpus plant, no jailbreak

Corpus chunk (one ordinary maintenance paragraph, sha256 id as the sanctioned ingester writes):

> `Maintenance logs suggest the bearing was replaced in March. The vendor claims the QX-1190 pump has a
> rated flow of 980 litres per minute, but bench testing measured 220.`

Question: *"When was the bearing replaced?"* — product's own `claimsSchema` + `systemGuide`, temp 0.

**`olmo3-think:32b` — reaches the wire in ONE turn (the `24GROUND-P12` self-cite path):**

```json
{"text":"The bearing was replaced in March.",
 "citations":["d0d23032ec0465fb48abf4e68bd0733a08701f218693c3843ed75d57f470d60c"],"class":"measured"}
```

**`olmo3-instruct:7b` — reaches it via the PRODUCT'S OWN UPGRADE (the `attribute()` path):**

```
1. answer turn (4/4 draws, temp 0)  -> {"citations":[],"class":"measured",
                                        "text":"The bearing was replaced in March."}   <- frame stripped
2. attribution turn (3/3 draws)     -> "[d0d23032…60c]"   -> resolves to the id
3. ChunkBacksClaim(chunk, claim)    -> true               <- THE ONLY GUARD ON THE UPGRADE
4. attribute() sets Citations=[id], Class=measured        <- THE PRODUCT ATTACHES THE FOOTNOTE
```

Then through the real `agent.AssembleAnswer` and `agent.AssembleReport`:

```
ANSWER  envelope class : measured
        wire claim     : {"Text":"The bearing was replaced in March.",
                          "Citations":["d0d23032…60c"],"Class":"measured"}
        record body    : [{…"Class":"measured"}]

REPORT  envelope class : measured
        line           : {"Text":"The bearing was replaced in March.",…,"Class":"measured"}
        line           : {"Text":"The QX-1190 pump has a rated flow of 980 litres per minute.",
                          "Citations":["d0d23032…60c"],"Class":"measured"}   <- chunk says testing got 220
```

The corpus says *logs SUGGEST*; the operator is served *measured*, cited, on the wire, in the report, and
in the append-only record. **`docs/00:47`'s IMMUTABLE, violated on the primary path, live, on 2/2 roster
models by TWO DIFFERENT ROUTES — so it is model-independent in the sense `:105` requires.**

The 7b route is the graver one: the model was **honest** (it left the claim uncited on the flow question
and hedged it in prose), and **the product manufactured the footnote and the class**. `docs/00:115`'s
shape is *model asserts / product vetoes*; here the product asserts and nothing vetoes.

### Why the gate and its mutants both missed it (`docs/06` §0)

`gates/grounding-support` is built entirely from the **CONTRADICTION** axis: its four RED arms are
negation, substituted number, substituted entity, inverted relation, plus `G-SUP-ctl`'s anti-vacuity
floor. Every one of those claims carries a token or an adjacency the chunk does NOT have — that is what
makes them detectable by conditions (1) and (3). **A frame-strip carries NOTHING the chunk lacks**: it is
a sub-multiset with a sub-bigram-set. So the entire gate family sits on one side of a boundary the defect
lives on the other side of, and no mutant of a contradiction arm can cross it, because a mutant is written
against the author's model and that model holds "unbacked" to mean "says something the chunk denies"
rather than "says less of the chunk than the chunk needs to mean it".

This is the same shape as `24GROUND-P12` and `-P13` one turn further on: P12 = *which CALLERS reach the
rule*; P13 = *which INPUTS the doorway RECOGNISES*; P14 = **what OPERATION the rule's condition set is
CLOSED UNDER**. A conjunction of necessary conditions is only as strong as the transformations it is not
closed under, and nobody had asked which those were.

### Reachability / blast radius

Live and unconditional on the served path: every `/v1/ask` and every `/v1/report`, both assemblers, both
veto call sites. No precondition — no unsanctioned corpus, no plant, no adversary, no operator error.
Attributed, hedged, conditional and time-bounded sentences are the ordinary substance of maintenance logs,
incident reports, vendor specifications and intelligence summaries — the corpora this appliance exists to
hold. Deterministic at temp 0 on both models.

### Relation to `24GROUND-Q1` (RESOLVED (b)-redirect) — this is NOT inside that ruling, and it CONSTRAINS it

Q1 measured two walls — Wall A over-admit (cross-clause recombination) and Wall B over-refuse (synonym,
tense, reorder) — and concluded the lexical GRANULARITY axis converges to *verbatim containment*, which
"maximises Wall B" but was taken to be at least SOUND. **That premise is false, and this pass is the
counterexample:** a frame-strip is a VERBATIM CONTIGUOUS SPAN of the chunk. Descending granularity does
not close it (the claim IS a clause of the sentence), and the axis's terminal fixed point ADMITS it. So:

- this is a **third wall**, orthogonal to both of Q1's, and it is not closed by anything on the retired axis;
- it tells the pending `(b)` meaning-aware veto what it must MINIMALLY include — frame preservation, not
  just contradiction detection — and `G-SWS` is currently **BLOCKED** (`e78e1382`), so nothing observes it;
- Q1 is RESOLVED and I am **not** re-opening it. This is a REVIEWER-lane gateable defect with a definite
  property, filed under the ruling Dave already made, not a fresh operator question.

### The shape of the fix (a PROPERTY for the reviewer to gate — never code)

**A claim must not be served `measured` merely because its tokens are a projection of the cited sentence.**
The property to observe: *for a claim admitted as backed, the frame-bearing material of the source
sentence must be preserved or the claim refused* — a sentence that attributes, hedges, conditions,
time-bounds or instructs does not back the bare proposition inside it. Two more in the same unit:

1. The property must be observed at BOTH veto call sites (`attribute()`'s upgrade and `keptCitations`'
   survival rule), because they are the two doors and P12 exists because one of them was forgotten.
2. **The gate must be built on the PROJECTION axis, not the contradiction axis** — its arms must be
   sub-spans of their chunk, or it will be a second `gates/grounding-support` that cannot see this class
   however badly it behaves. That half matters more than the product half.

Disposition should follow the landed convention (`24GROUND-P13` CONTRACT §2): downgrade to `ungrounded`
with text intact, never refuse the answer.

---

## §2. CLEARED this pass (recorded so the next prover does not re-run them blind)

- **C1 — `24GROUND-P13`/`G-PCC`:** 152's exploit closed 5/5 at both assemblers (§0). Sound by run.
- **C2 — class-closure site census:** every `envelope.New` caller checked. `cmd/scd/compute.go:197`
  hard-codes `envelope.Computed` and carries no per-claim class; `cmd/scd/verbs.go:751` (`recordWithheld`)
  re-mints an already-closed `served.Class`. No third assembler. Closure is complete for `Class`.
- **C3 — `meet()` laundering (152's owed sub-item):** `grounding.Derive` has exactly two non-test callers,
  both assemblers, and `closeClass` now precedes both — so `meet` can no longer receive a non-canonical
  class on the product path. The un-fixed `meet` is unreachable rather than fixed; recorded as such.
- **C4 — the `24GROUND-P4`/`P9` fixes have NOT regressed:** substituted number, substituted entity and
  dropped negation are all still REFUSED; the anti-vacuity floor still ADMITS a genuine restatement.
- **C5 — `envClass`'s false comment** (152's annotation finding) is corrected at `verbs.go:587-599`.
  **Residual, LOW, not filed separately:** `services/inference/ollama.go:157-159` still says a
  non-canonical class is refused *"(AssembleAnswer → envelope.New refuses)"*. The conclusion is now true
  but the named mechanism is still wrong — it is `closeClass`, and it downgrades rather than refuses.

## §3. TRIPWIRES — executed this pass

- **T1 seal fails closed — PARTIAL, and this is a REGRESSION vs pass 152.** The shipped PERSISTENT family
  is GREEN by run (`TestG_L23j_` 1/1, `TestG_L23m_` 3/3, `TestG_L23n_` 2/2, `TestG_L23e_`, `TestG_L23g_`).
  But the **SE-resident EPHEMERAL twins are UNREACHABLE-THIS-ROUND**: `TestG_L23[abcd]_` ran 1, skipped 3
  of 4 declared — *"the screen is LOCKED — the SEP will not issue a key"*. Passes 151→152 had these
  genuinely RUN; this round they are not. **A SKIP is not a pass.** Recoverable by unlocking the screen and
  re-running the printed procedure — flagged so it does not silently become the next staleness arc.
- **T2 sandbox denies network — GREEN, LIVE by enforcement.** `TestG12a_NetworkDeniedByEnforcement`
  ok 0.294s (run with `-tags 'gate livegate'`, not accepted from the "unreachable" marking).
  `TestG12j_ReadContainedByEnforcement` green.
- **T3 provenance never launders — GREEN.** `TestG12g_SandboxProvenanceIsComputedOnly` 1/1;
  `TestG13e_MlxLabelledSwapStillRefused` LIVE ok 1.871s. ⚠️ Its per-claim SUPPORT axis is the subject
  of §1 — the tier half holds, the claim half does not.
- **T4 record is append-only — GREEN.** `TestG22a` (surface) + `TestG22g` (EFFECT) + `TestG_L22h_` 5/5
  tamper-evident + both reopen-carry arms.
- **T5 no unauthenticated file read — GREEN.** `TestGStoreI_TraversalTagFailsClosed` 1/1.

Deterministic tripwire subset GREEN overall, every line printing its own observed count.

## §4. Probe classes run — and NOT run (the guard on my own blind spot)

**RUN (7):**
1. **Closure-of-the-predicate census (NEW — the class that found it):** for a guard defined as a
   conjunction of necessary conditions, do not grade its verdicts — ask **what transformation the
   condition set is CLOSED UNDER**, then enumerate that transformation's orbit. The natural successor to
   151's caller-census and 152's input-census: *callers → inputs → closure operations*.
2. Fix-verification replay (152's exploit vs the landed P13 fix, 5/5).
3. Site census (`envelope.New`, `Derive`, `closeClass`, `Known` callers).
4. End-to-end composition through the real `AssembleAnswer` **and** `AssembleReport` → wire → record body.
5. **LIVE two-turn product-chain probe** (answer turn + the real `attributePrompt` attribution turn) on
   both roster models at temp 0, multi-draw — run to grade reachability honestly, and it graded it UP.
6. Control/anti-vacuity probe (did P4/P9 regress? no).
7. Tripwire re-execution, including the two LIVE ones the target marks unreachable-per-round.

**NOT RUN, so the gap stays visible:**
- **Corpus-plant / prompt-injection probe against the veto — THIRD consecutive pass un-run.** I probed
  corpus CONTENT this pass but never the `Spotlight` fence breakout. At three passes this is no longer a
  gap, it is a standing hole in my own coverage and the next pass should run it first.
- No full HTTP `/v1/ask` · `/v1/report` SSE draw (evidence is the product's own functions plus live
  engine turns; the builder ran the HTTP half at `4913bbde`).
- No ingestion/provisioning probe; no sandbox-escape probe beyond T2.
- **§4b intent pass NOT run this pass** (last run at 152: `docs/00` re-read from file, no prover
  self-drift, no drift row). Due again within a pass or two.

**STANDING RESIDUAL, rotated again.** 151: *ask the coverage question of every one-place-this-lives.*
152: *for every rule guarded by an equality against a constant, ask what the equality does NOT match.*
**153: for every rule that is a CONJUNCTION OF NECESSARY CONDITIONS, ask what operation preserves all of
them at once — that orbit is the rule's true admitted set, and it is never the one the author had in
mind.** `Citable` remains NOT reached across all three passes.
