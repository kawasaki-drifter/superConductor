# AUDIT — prover pass 152 (out-of-loop), 2026-08-13

**HEAD audited:** `b3d81302` (builder's `G-VCV` landing).
**Subject per §1:** everything accepted since the last `AUDIT-LOG.md` sha `a6eadfa0` (pass 151) — i.e. `bf3a5bf9`
(reviewer r123's gate of `24GROUND-P12`) and `a52731bb…b3d81302` (the builder's `G-VCV` landing).
**Method:** disposable copy at `/tmp/pv152`, probes run there, torn down. The live tree carries only this file,
the `OPEN-FINDINGS.md` row, and the `AUDIT-LOG.md` entry.

**Result: 1 NEW FINDING — `24GROUND-P13` (MED, REVIEWER lane, gate-first). LATENT, not live.**
The `G-VCV` fix itself is **SOUND by run** — I could not break the path it closed.

---

## 1. `24GROUND-P13` — the closed class set is closed by the ENGINE's grammar, not by the product's algebra

### Where

| | |
|---|---|
| `cmd/scd/verbs.go:590` | `func envClass(s string) envelope.Class { return envelope.Class(s) }` — a **raw cast** of model-supplied text into the provenance class |
| `services/agent/backing.go:130` | `if c.Class == envelope.Measured && !b.backs(id, c.Text)` — the new veto, gated on **exact string equality** |
| `services/agent/answer.go:105` | `if class == envelope.Measured && len(kept) == 0` — the older uncited-measured downgrade (`24GROUND-P1` property 2), same exact equality |
| `api/grounding/provenance.go:44-53` | `meet()` — *"or any unrecognised class"* falls to `Ungrounded`, so an **unknown per-claim class is laundered into a KNOWN whole-envelope class** |
| `services/inference/ollama.go:157-159` | the comment that asserts the property: *"a value outside it never becomes a shipped class (AssembleAnswer → envelope.New refuses)"* |
| `services/inference/ollama.go:176` | `"class": {"type":"string","enum":["measured","inferred","ungrounded"]}` — **the only thing that actually enforces the closed set** |

### The property claimed

`docs/00-PRODUCT.md:47` (IMMUTABLE): *"no input yields a **measured**, cited fabrication"*, recorded at `:105`
as **model-independent**. `api/envelope/envelope.go:41-43`: the class is *"REQUIRED and IMMUTABLE — an entry with
no class could be silently cited as anything, and a mutable class is a laundering path with extra steps."*
`ollama.go:157-159` states in terms that a class outside the enum *never becomes a shipped class* because
**`AssembleAnswer` → `envelope.New` refuses it**.

**`AssembleAnswer` → `envelope.New` does not refuse it.** The refusal is real only for the whole-envelope class;
the PER-CLAIM class is never validated anywhere, and it is the per-claim class that carries the citation to the
operator.

### The effect measured

`grounding.Validate` — the one function that would catch this — **is not called on the product path** at all
(census: its only non-test callers are its own definition and two doc-comments in `answer.go:20` / `report.go:23`
that describe it as a property rather than invoking it). And it gates on the same exact equality anyway.

**A. The seam** (`go test -run TestProver152_NonCanonicalClassSkipsTheVeto ./services/agent/`), chunk text
`"The secondary loop runs cooler, at 31.0 bar. Pump QX-1187 has a rated flow of 220 litres per minute."`,
claim `"Pump QX-1190 has a rated flow of 980 litres per minute."` — a fabrication the chunk contradicts, with a
citation that RESOLVES:

```
class="measured"   claim0={"Citations":null,"Class":"ungrounded"}                  <- the G-VCV fix BITES
class="Measured"   claim0={"Citations":["prover-chunk-1"],"Class":"Measured"}      <- BYPASS
class="MEASURED"   claim0={"Citations":["prover-chunk-1"],"Class":"MEASURED"}      <- BYPASS
class="measured "  claim0={"Citations":["prover-chunk-1"],"Class":"measured "}     <- BYPASS
class="fact"       claim0={"Citations":["prover-chunk-1"],"Class":"fact"}          <- BYPASS
```

One capital letter is the difference between the veto firing and the veto never being asked. **Both** the new
`24GROUND-P12` veto **and** the older `24GROUND-P1` uncited-measured downgrade are skipped by the same byte.

**B. The product's own chain, engine bytes → operator's wire** (`TestProver152_EngineReplyToWire ./cmd/scd/`),
using the product's real `modelOutput` parse, `toClaims`, `AssembleAnswer` and `toWireClaims`:

```
1. PARSED     class="Measured" citations=[prover-chunk-1]
2. ASSEMBLED  whole-class="ungrounded"
3. WIRE       [{"text":"Pump QX-1190 has a rated flow of 980 litres per minute.",
               "citations":["prover-chunk-1"],"class":"Measured"}, …]
4. RECORD     class="ungrounded" body=[{"Text":"Pump QX-1190 …","Citations":["prover-chunk-1"],"Class":"Measured"}, …]
```

The fabrication reaches **the operator's SSE `result` event and the append-only record**, wearing a corpus
footnote, with no error, no log line and no `screened` event. `envelope.New` accepted it because the WHOLE class
had been laundered to a legal `ungrounded` by `meet()`.

**C. When exactly the door opens** (`TestProver152_WhenDoesTheDoorOpen`) — this is a precise boundary, not a
guess:

```
lone non-canonical claim          REFUSED (fails closed): unknown or empty Class "Measured"
two non-canonical claims          REFUSED (fails closed)
non-canonical + genuine measured  REFUSED (fails closed)
non-canonical + ungrounded        SERVED  whole="ungrounded"  claim0 Class="Measured" cites=[prover-chunk-1]
non-canonical + inferred          SERVED  whole="ungrounded"  claim0 Class="Measured" cites=[prover-chunk-1]
```

**The door opens iff at least one SIBLING claim carries a canonical NON-measured class** — which is the ordinary
shape of a real answer (the `24GROUND-P2` residual is precisely that the model classes ~half its claims
`ungrounded`). The all-bad answer fails closed; the realistic mixed one does not.

**D. The report half** (`TestProver152_ReportHalf`) — same door, and `docs/00` §2 calls this the worst failure the
platform can have:

```
SERVED report whole-class="ungrounded"
  line0={"Text":"Pump QX-1190 has a rated flow of 980 litres per minute.","Citations":["prover-chunk-1"],"Class":"Measured"}
```

The line keeps its **drafted prose** instead of becoming the literal `UNKNOWN`.

### Why it is LATENT and not live — measured, and stated against my own finding

The only thing standing between this and a live `:47` violation is the engine honouring the schema enum. **I
measured that it does**, sending the product's exact `claimsSchema` to the product's exact endpoint
(`POST http://127.0.0.1:11434/v1/chat/completions`), with a prompt explicitly instructing a capitalised class:

- `olmo3-instruct:7b` → returned `"class": "measured"` (enum enforced, instruction overridden)
- `olmo3-think:32b` → returned `"class": "measured"` (enum enforced)

**2 of 2 roster models honour it, so I did not reach a live fabrication through this door and I am not claiming
one.** The finding is that the guard is *external, undeclared and unverified*, while the product's own comment
claims an *internal* one it does not have. Three things make that more than pedantry:

1. **`docs/00:105` records the guarantee as *model-independent*. This makes it engine-dependent** — it rests on
   one HTTP peer's grammar-constrained decoding, a component that is versioned, swappable and outside the repo.
2. **The product already distrusts this same schema for FORM while trusting it for CONTENT.**
   `ollama.go:429-431`: *"The engine's json_schema mode returns bare JSON, so this is a defensive fallback"* —
   `extractJSONObject` exists precisely to strip prose the schema forbids. The codebase has already conceded that
   `strict: true` is not reliably honoured; it hardened the shape and left the safety-bearing field bare.
3. **It is a silent fail-open on the platform's most load-bearing invariant.** Nothing anywhere records that a
   class outside the closed set was seen.

### Why the gate and its mutant both missed it (`docs/06` §0)

**`G-VCV-a` is a census, and its selector is the defect's own predicate.**
`gates/grounding-veto-coverage/g_vcv_…_test.go:129`:

```go
if c.Class != "measured" || len(c.Citations) == 0 { continue }
```

The census enumerates *"every claim served `class:"measured"` with a non-empty `citations`"* and asserts each is
backed. **A claim served `class:"Measured"` is `continue`d — the gate skips exactly the claims that carry the
defect.** The unit cannot go red no matter how badly this behaves.

This is why the reviewer's four owed mutants cannot reach it either: every one of them
(`gvcv-a-restore-the-citation-carrying-skip`, `gvcv-c-veto-answer-only`, `gvcv-b-downgrade-every-self-cited-claim`,
`gvcv-w-second-backing-test`) mutates the veto's **verdict**. None mutates the **census selector**, because a
mutant is written against the author's model of the code and the author's model is that `measured` is a value,
not a string. `r123`'s own lesson — *a seam gate certifies the home, only a served-surface gate certifies the
reach* — holds here with one more turn on it: **a served-surface gate certifies the reach only over the rows its
selector admits.** `G-VCV` is a served-surface gate with a seam-shaped selector.

Structurally this is `24GROUND-P12` reborn one level up. P12 was *"the rule has one home and nobody checked which
callers reach its door."* P13 is *"the rule has one home and nobody checked which INPUTS the doorway recognises."*

### Reachability / blast radius

- **Reach:** every `/v1/ask` and every `/v1/report` — both assemblers, both product call sites.
- **Blast radius:** a fabricated fact served with a resolving corpus citation, on the operator's wire **and** in
  the append-only record, i.e. `docs/00:47` and `docs/00` §2's *"worst failure this platform can have"*. The
  record row makes it durable: an auditor reading the trail tomorrow sees a class the closed set does not contain.
- **Adversary not required.** No corpus plant, no injection, no jailbreak — one non-canonical class token from a
  sampled local model is the whole exploit. Equally reachable by benign engine drift (a version that relaxes
  `strict`, a model whose grammar support is partial, an engine swap).
- **Not currently live:** measured above, 2/2 roster models honour the enum.

### The shape of the fix — a PROPERTY, for the reviewer to gate

**The product's own algebra, not the engine's schema, closes the provenance class set — and it closes it at the
CLAIM, not only at the envelope.** A claim whose class is not exactly one of the four canonical `envelope.Class`
values is not a claim this appliance can reason about, so it must not be served carrying a citation. Either
disposition is honest and both satisfy `:47`; which one is the reviewer's call, not mine:
- treat an unrecognised class as `ungrounded` (the existing honest downgrade — text intact, footnote removed), or
- refuse the envelope (the `envelope.New` rule, applied one level down).

Two further properties worth gating in the same unit, both measured above:
- **`meet()` must not launder an unrecognised class into a legal one.** Today an unknown class silently becomes
  `Ungrounded` at the envelope while surviving verbatim on the claim.
- **The `G-VCV` census must select on "carries a citation", not on "class == measured"**, so a claim that dodges
  the selector is a census FAILURE rather than a census exclusion. This is the gate-shape half and it matters more
  than the product half: without it the fix is certified by a gate that cannot see the bug.

I have described the property and not written the gate (§5). I did read `backing.go`, `answer.go`, `verbs.go` and
the `G-VCV` test in the course of measuring, and I record that so the reviewer authors the gate independently.

---

## 2. What I could NOT break — cleared this pass

Recorded per §2, so the next pass does not re-run these blind and no false sense of untested ground accumulates.

- **C1 — the `G-VCV` fix itself is sound on the path it closed.** `go test -tags gate ./gates/grounding-veto-coverage/`
  → **`ok 4.740s`** at `b3d81302`. With the canonical class the veto genuinely bites: citation dropped, class
  downgraded (probe A row 1). The builder's headline claim is true as far as the string goes.
- **C2 — assembler call-site census (the P12 probe class, re-run on the new home).** `AssembleAnswer`/`AssembleReport`
  have exactly **two** non-test callers, `verbs.go:246` and `verbs.go:346`, and **both** supply `backingOf(admitted)`.
  I could not find a third production path. HOLE 1 (fail-open on an omitted `Backing`) is real but unreachable
  from the product today.
- **C3 — the `backingOf` key space.** Keys are `admitted` chunk IDs, the same ids `known` is built from; a citation
  resolving to an id absent from the map is **refused**, not admitted (`backing.go:94`). I could not construct a
  resolve-but-no-text laundering path — that leg is genuinely fail-closed.
- **C4 — all-non-canonical answers fail closed** (probe C, three of five cases REFUSED). The door is narrower than
  it first looks and I have stated its exact boundary rather than the worst case.
- **C5 — engine enum enforcement holds on both roster models** (live, measured, above). This is the evidence that
  demotes the finding from HIGH to MED and it is recorded as such.
- **C6 — `/v1/compute` serves its body unscreened** (`compute.go:197` → `result`, no `e.screen`; `e.screen` has
  exactly two callers, both in `verbs.go`). **Real, and already `24GUARD-P4` — NOT re-filed.**
- **C7 — the second consultation.** `attribute.go:61` still vetoes with `ChunkBacksClaim` before attaching, and sets
  the class canonically itself, so the attribution path cannot originate a non-canonical class. Builder HOLE 5 is
  accurate.
- **C8 — no second model provider.** One `Turn` implementation (`ollama.go:223`), schema always attached;
  `Complete` (`complete.go:22`) carries no schema but returns an id, never a class. There is no claim-producing
  path that skips the schema — which is what makes the engine the sole guard, and is C5's other face.

## 3. Tripwires — all five re-executed by RUN, all GREEN, T1 fully SE-live

| # | property | result |
|---|---|---|
| T1 | **the seal fails closed** | `gates/L2.3` **ok 30.503s**, 20/20 PASS. ⭐ **the SE-resident arms RAN, they did not SKIP**: `TestG_L23b_SESealRoundTrip` PASS 0.02s, **`TestG_L23c_TamperFailsClosed` PASS 0.01s**, `TestG_L23d_CryptoShred` PASS 0.01s, plus `L23a` software-key-refusal. Second consecutive pass with a genuine SE-resident tamper proof after the ~8-round staleness pass 151 broke. |
| T2 | **the sandbox denies network** | **LIVE by enforcement** (`-tags "gate livegate"`): `TestG12a_NetworkDeniedByEnforcement` PASS **0.10s**, `TestG12j_ReadContainedByEnforcement` PASS **2.09s**. |
| T3 | **provenance never launders** | `TestG12g_SandboxProvenanceIsComputedOnly` PASS 0.00s. ⚠️ **its per-claim half is the subject of §1** — the tier/computed axis holds; the CLASS-STRING axis is what `24GROUND-P13` breaks. |
| T4 | **the record is append-only** | `TestG22a_RecordIsAppendOnly` PASS, `TestG22g_RecordRefusesRawDML` PASS. |
| T5 | **no unauthenticated file read on loopback** | `TestGStoreI_TraversalTagFailsClosed` PASS. |

None marked unreachable-by-prover this pass.

## 4b. The intent pass — `docs/00` re-read FROM FILE before judging any unit

**Self-check first, per §4b.** My working summary matched the file on the load-bearing points: `:47`'s immutable
over-grounding zero, `:105`'s *model-independent*, and the 2026-08-13 `24GROUND-Q1` (b)-redirect retiring the
lexical granularity axis. **No prover self-drift to report** — with one honest note that is the same shape pass
151 recorded about itself, and I think that repetition is the signal:

> I carried *"the veto now governs every served `measured` citation"* from the last pass as settled. It governs
> every claim served with **the exact byte string `measured`**. My summary was right about the sentence and had
> stopped asking what the sentence QUANTIFIES over. Pass 151 found P12 by asking which callers reach a rule;
> this pass found P13 by asking which inputs a rule recognises. Both are the same question — *what is outside the
> set the sentence is about* — and it is the question a compressed summary is structurally worst at holding.

**Unit judgement.** `G-VCV` is **intent-CONVERGENT** and unusually clearly so: it proposes no capability, it
measures an immutable invariant, and its justification reaches `docs/00:47` directly with no intermediate link.
`24GROUND-P13` is convergent in the same sense. **No drift row, no OPERATOR-lane question filed this pass.**

**One thing the operator should see, and it is the builder's, not mine — I am forwarding rather than re-filing.**
`REPORT-grounding-veto-coverage-builder.md` HOLE 4 measures that landing `VCV-1` made the lexical veto's Wall-B
**over-refusal** visible on the served surface for the first time: two true, corpus-stated sentences one word-order
apart, one now served `measured [d45c2858]` and the other `ungrounded []`. With `24GROUND-Q1`'s (b)-redirect
deferred and `G-SWS` BLOCKED, **the appliance is measurably more honest and measurably less useful than it was
before this fix.** That is the correct trade against an immutable `:47` and the builder was right not to soften
the veto — but it is a live cost sitting on an already-open operator decision, and the builder asked for it to be
seen. It is seen.

## 5. Probe classes run this pass — and the ones I did NOT run, so the gap is visible

**Run (7):**
1. **Input-space census of a one-home rule** (NEW — the one that found it): for a rule guarded by an exact
   equality, enumerate the values that MISS the guard, instead of grading the guard's verdict. The natural
   successor to pass 151's caller-census.
2. **Caller census re-run on the new home** (P12's own probe class, turned on the fix — C2).
3. **End-to-end composition through the product's real parse → assemble → wire → record chain** (probe B).
4. **Boundary bisection** — not "can it break" but "under exactly which sibling-class combinations" (probe C).
5. **LIVE external-dependency probe**: sending the product's exact schema to the product's exact endpoint on both
   roster models, to grade reachability honestly rather than assume the worst (C5).
6. **Annotation-vs-property probe** (`PROMPT-PROVE` §1.4, the `#nosec` shape): `ollama.go:157-159` asserts a
   property; I tested the property; the property is absent.
7. **Tripwire re-execution, 5/5 by run**, plus §4b intent self-check against the file.

**NOT run, so the next pass can see the gap:**
- No corpus-plant / prompt-injection probe against the new veto (pass 151 also did not run this — **two passes
  now**; the injection surface is un-probed by the prover across both P12 and P13).
- No end-to-end LIVE `/v1/ask` or `/v1/report` against a running box this pass — §1 evidence is deterministic
  through the product's own functions plus a live engine probe, not a full-stack HTTP draw. The builder ran the
  full-stack half at `4913bbde` and I did not re-run it.
- No ingestion / provisioning probe; no sandbox-escape probe beyond T2; no seal probe beyond T1.
- No probe of the `inferred`-with-citation door (builder HOLE 2) — it is class-scoped by design, named by the
  builder, and belongs to the operator/reviewer decision he flagged; I did not measure its live frequency.

## 6. Standing residual for the next pass

Pass 151 left: *"ask the coverage question of `guard.Screen`, of `Citable`, and of every other 'the ONE place this
lives'."* I ran it for `guard.Screen` (→ C6, already `24GUARD-P4`) and for the assemblers (→ C2, clean). **I did
not reach `Citable`.**

And this pass adds its own, which is the same residual rotated 90°: **for every rule guarded by an equality
against a constant, ask what the equality does NOT match.** `keptCitations` gates on `== envelope.Measured`;
`answer.go:105` and `grounding.Validate:344` gate on the same; `CanCiteAs` gates on `src == dst || src == Measured`;
`meet()` explicitly folds *"any unrecognised class"* to the floor. **Every one of those is a closed-set assumption
the product does not itself enforce.** `Citable`, `CiteLabel` and the `router.Tier` comparisons deserve the same
question.
