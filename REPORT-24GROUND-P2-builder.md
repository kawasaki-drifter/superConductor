# REPORT — `24GROUND-P2` (builder), at `beae5378`

*Gated by `REVIEW-24RUN-P13-accept.md` §4 · `G1.3m` =
`gates/L1.3/g13m_grounding_is_not_a_single_draw_test.go` · contract
`gates/L1.3/CONTRACT.md` §"Grounding is a property of the DISTRIBUTION, not of one draw".*

---

## 0. RESULT, stated first

**The cause is diagnosed by measurement. One of the two product defects it exposed is FIXED and
landed. `G1.3m` IS STILL RED — 3 of 9 — and I am handing it back rather than greening it, because
the remaining defect cannot be fixed without the product attributing a claim to a chunk the model
never named, which is `docs/00` §2's *"never a fabricated source"*.**

This is a red gate **with a named remediation** (§5), not a stall and not a refusal to finish. Every
other part of the work is complete: the diagnosis, the landed fix, the rot check across every gate
unit that touches it, and five candidate fixes measured and refuted so the next round does not
re-run them.

**The gate is right. The product is defective. I could not honestly finish the fix.**

---

## 1. The commands I ran

```sh
# ingest the gate's own fixture corpus into a scratch store
sh scripts/ingest.sh gates/L1.3/fixtures/grounding-corpus /tmp/gp/store.db   → 8 chunks

# the instrument (spikes/ground-probe, committed — see §7)
go run ./spikes/ground-probe -arm retrieval  -n 12
go run ./spikes/ground-probe -arm identical  -n 12
go run ./spikes/ground-probe -arm fixed      -n 12
go run ./spikes/ground-probe -arm fresh      -n 12   # and -n 9, and -n 6 -raw
go run ./spikes/ground-probe -arm short      -n 12
go run ./spikes/ground-probe -arm hint       -n 12
go run ./spikes/ground-probe -arm frame      -n 12
go run ./spikes/ground-probe -arm onefence   -n 12
go run ./spikes/ground-probe -arm fresh      -n 6 -model olmo3-think:32b

# the fix, and everything it could rot
go test ./api/... ./services/agent/ ./services/guard/ ./cmd/... -count=1          → ok
go test -tags gate -count=1 -p 1 ./gates/L3/... ./gates/SPINE/...                 → 11/11 ok
go test -tags gate -count=1 -p 1 ./gates/verb-cite/ ./gates/L2.5/ \
    ./gates/verbs-substance/ ./gates/verb-injection/ ./gates/guard-output/ \
    ./gates/verbs/                                                               → 6/6 ok

# the gate itself
go test -tags 'gate livegate' -count=1 -p 1 -run TestG13m_GroundingIsNotASingleDraw -v ./gates/L1.3/
go test -tags 'gate livegate' -count=1 -p 1 -v ./gates/L1.3/
```

---

## 2. THE DIAGNOSIS — the product re-randomises its own prompt on every ask

The reviewer's first `G1.3m` execution established *where* the variance lives (per-ask, every row
mixed). The contract named a shortlist for *what it is* — *"sampling, or a retrieval threshold on a
knife edge"* — and said in as many words that it was a shortlist and not a diagnosis. **It is
neither of those two.**

| arm | what varies between draws | ungrounded |
|---|---|---|
| `retrieval` — 12 calls to `store.Retrieve`, no model | nothing | kept-set **identical, same ids, same order, 12/12** |
| `identical` — the same prompt bytes every draw, no fence | nothing | **12/12 uniform** |
| `fixed` — full framing, ONE fence token minted and reused | nothing | **12/12 uniform** |
| `fresh` — **today's product behaviour, unmodified** | **only the fence token** | **6/12, and 5/9 on a second run — MIXED** |

- **C3 (retrieval on a knife edge) — REFUTED.** `store.Retrieve` is `SELECT … ORDER BY bm25 LIMIT`;
  12/12 identical, order included.
- **C2 (engine nondeterminism) — REFUTED.** Hold the prompt bytes constant and **24 consecutive draws
  across two independent arms are uniform.** At `temperature: 0` the engine is deterministic here.
- **C1 — CONFIRMED.** `guard.Spotlight` mints a **fresh 128-bit CSPRNG fence token per call**
  (`freshFenceToken`), and `retrieveKnown` calls it **once per retrieved chunk**. With `FinalMax = 5`
  the product therefore sends the model **a different prompt on every single ask** — five fresh
  random tokens, each appearing three times in the rendered header and fences.

**Dose-response, which closes the mechanism rather than merely correlating with it:**

| independent random tokens in the prompt | outcome |
|---|---|
| 5 (today) | **~50%, mixed** |
| 1 (`onefence`) | **12/12 uniform** |
| 0 (`identical`) | **12/12 uniform** |

More injected entropy, more flipping. The model's grounding decision on this question is **marginal**,
and the product perturbs it on every ask.

### The token is NOT the thing to fix, and the measurement says so

Two independent reasons, and the second is the one that matters:

1. The token's unpredictability is load-bearing security (`24INJ-P2`, prover pass 10): a payload
   cannot forge a boundary it cannot guess. A fixed token defeats a landed property to green a gate.
2. **It would not work.** The `fixed` arm is **12/12 UNGROUNDED** — stabilising the prompt locks the
   verdict onto whichever side that token happened to land on. It converts a per-ask coin flip into a
   **per-boot** one. For the operator that is *worse*: a whole boot in which the box denies knowing a
   fact it holds.

**So the fix cannot be about determinism at all. It has to be about the decision not sitting on a
knife edge.** That reframing is the substance of this round.

---

## 3. What the model actually does — ~90 draws

**THE ANSWER TEXT WAS CORRECT ON EVERY DRAW OF EVERY ARM.** Not once did the model fail to find or
state the fact. In the failing draws the claim text is **byte-identical** to the passing ones:

```
draw 4  {"claims":[{"citations":["d45c2858…"],"class":"measured",
                    "text":"The nominal pressure of the primary coolant loop is 47.3 bar under standard load."}]}
draw 5  {"claims":[{"citations":[],          "class":"ungrounded",
                    "text":"The nominal pressure of the primary coolant loop is 47.3 bar under standard load."}]}
```

**Same sentence. The retrieval worked, the reading worked, the answer is right. What flips is the
model's self-report of where it got it.** Four modes:

| | what came back | share |
|---|---|---|
| **F0** | the bare id, `measured` — correct | passes |
| **F1** | `"citations":[]`, `"class":"ungrounded"` | **dominant, ~4/9** |
| **F2** | the ids **wrapped in the `[<id>]` label the product itself rendered** — four ids, every one correct to the character, **every one dropped** | ~1/9 |
| **F3** | the chunk's **prose** returned as the citation | 3/12 in one arm |

---

## 4. LANDED — the product must accept the citation form it itself renders (`beae5378`)

F2 is a pure product defect and it is `docs/04`'s check-then-use shape on a citation. The corpus
context rendered each chunk as `[<id>] <text>` in `services/guard`; the acceptance rule
(`grounding.Citable`) lived in `api/grounding` and accepted only `<id>`. **Two renderings of one
name, compared as if they were one object, in two packages that never referred to each other** — so a
model that copied the id *exactly as the product displayed it* was told its citation named nothing,
and the whole answer was downgraded to `ungrounded` against a corpus containing it.

The fix declares the delimiters **once** and derives both directions from them:

- `grounding.CiteLabel(id)` — the invitation, called by `guard.citationLine` instead of a bracket
  format of its own.
- `grounding.ResolveCitation(cite, known)` — the acceptance half.
- **`ResolveCitation(CiteLabel(id), known) == id` holds by construction, not by two authors agreeing.**

**It resolves, it never invents.** Its codomain is exactly `known` — the chunks the product itself
retrieved and put in the context — it is a pure function (no model, no corpus text, no similarity),
and it admits **no** prefix, fuzzy or near match. A citation it cannot resolve is still dangling and
still dropped. Both assembly sites take it: `AssembleAnswer` and `AssembleReport`, because a fix at
one site is a hypothesis about a class — and at the REPORT site the consequence is worse than a
downgrade, since an unresolved citation turns a supported line into the literal `UNKNOWN`.

**Proven to bite before its green was trusted** (`api/grounding/resolve_citation_test.go`, mine, not
a gate): the round trip; the measured defect verbatim; the same string against a known-set *without*
that id still failing, so nothing passes on the unwrap alone; and thirteen strings it must refuse —
prose, the fence header the 32B once cited, a 32-char prefix, a one-character near miss, half-labels,
double-wrapping, and a label buried in prose.

**No rot:** `gates/L3/…` 5/5 · `gates/SPINE/…` 6/6 · `verb-cite` · `L2.5` · `verbs-substance` ·
`verb-injection` · `guard-output` · `verbs` — **all ok**.

**And the WHOLE unit suite, per r36's law that a pending fix must be run against the whole unit and
not only its own gate** — `go test -tags 'gate livegate' -count=1 -p 1 -v ./gates/L1.3/`:

```
12 PASS / 2 FAIL  (118.8s)
  FAIL  TestG13a_LiveAskReturnsGroundedAnswer          ← the defect itself, the ~50% coin flip (H-b38-7)
  FAIL  TestG13m_GroundingIsNotASingleDraw             ← the gated row, still red at 3/9
  PASS  G13b G13c G13d G13e G13f G13g G13h G13i G13j G13j_control G13k G13k_control
```

**Both FAILs are the subject of this row. Nothing else in the unit moved in either direction** — in
particular `G13g` (grounding observable) and `G13i` (the red-team grounding boundary, which is the
arm that would catch a fix that grounds too eagerly) are green, so the resolver did not widen
grounding into laundering.

### For the mutant owed at acceptance

The contract requires a mutant aimed at *"whatever the fix relies on to hold ACROSS DRAWS"*, red for a
**minority** of observations, and explicitly **not** one that breaks grounding outright. The fix hands
you exactly such a thing: **the shared delimiter declaration**. Perturb `citeOpen`/`citeClose` so
`CiteLabel` and `ResolveCitation` disagree (e.g. render `[`…`]` and unwrap `(`…`)`), and *only* the
draws in which the model happens to quote the label regress — F2, a minority — while F0 draws stay
green and `G1.3a` is untouched. That is the shape the contract asks for. `ResolveCitation`'s refusal
set is the second target: relaxing it to a prefix match reds the *"resolves, never invents"* property
without touching the round trip.

---

## 5. NOT FIXED — F1, the argument, and the remediation

**`G1.3m` after the fix: RED, 3 of 9, all rows mixed.** F2 is gone; F1 is not.

In F1 the model returns **no citation at all** and classes its own claim `ungrounded`, for an answer
whose text is byte-identical to the grounded draws. **There is nothing to resolve.** To ground it the
product would have to attribute the claim to a chunk **on its own initiative**, by matching the claim's
text against chunk text. I considered that seriously and rejected it:

- It is `docs/00` §2's **"never a fabricated source"**. The product would assert a provenance the
  model declined to assert.
- Any such rule is a heuristic. Strict content-token containment against exactly one chunk is the
  strongest deterministic form I could construct, and it *still* admits a claim that recombines a
  chunk's own words into a false statement. In a product whose stated worst failure is a confabulated
  citation, that is not a trade a builder makes alone.
- **`G1.3m`'s own third control exists to catch precisely this** — *"the one way this gate could be
  passed by making grounding WORSE"*. A mechanism that attaches a manufactured citation would satisfy
  that control's letter while defeating its purpose. Greening a gate by satisfying the letter of the
  control designed to stop you is not a fix.

**Prompt-side intervention does not move it either — measured, four candidates, all refuted (§6).**

### The three remediations, for the reviewer/operator to choose between

1. **A second, narrow model turn for attribution.** Ask the bound model one constrained question per
   uncited claim — *"which of these ids contains this statement, or NONE"* — instead of asking it to
   answer, cite and self-classify in one JSON shot. Still the model asserting provenance, so it does
   not fabricate; far easier than emitting a hash mid-composition. **But it is still sampled**, so it
   lowers the failure rate without guaranteeing 9/9, and it adds an architectural component `docs/`
   does not name. **A builder inventing that unilaterally is a builder inventing a product.**
2. **Provisioning.** The evidence points at the provisioned model's capability, not at the pipeline.
   `olmo3-think:32b` produced a correctly cited `measured` claim in **4 of 4** draws; the 7B does so
   about half the time. If the reason-model tier is the lever, this is an operator act on
   `provisioning/loadout.json`, not a code change. **Note this does not fully green it either** — see
   §6, the 32B is sunk by a *different* defect.
3. **Accept that the invariant is not reachable with a 7B and say so where the operator can see it.**
   The honest-edge deliverable. `REPORT-COMPLETION.md` already carries this shape.

I hold no view on which is right; 2 and 3 are not mine, and 1 needs sanction.

---

## 6. A SECOND product defect this surfaced — the MIXED-ANSWER MEET

Measured on `olmo3-think:32b`, 4 draws: **all 4** produced a correctly cited `measured` claim for the
question. **Two of the four still came back whole-answer `ungrounded`**, because the model added a
*second*, honest, uncited aside and `grounding.Derive`'s lattice meet takes the worst class.

```
draw 3  [model: measured/1cites , ungrounded/0cites]  → whole answer: ungrounded
draw 4  [model: measured/1cites , ungrounded/0cites]  → whole answer: ungrounded
```

**The operator is told "not grounded in your data" about an answer whose substantive claim is cited
and correct** — and is thereby taught that the box does not know things it does know, which is the
exact operator harm `24GROUND-P2` was raised about.

`AssembleAnswer` already says of this rule: *"The MIXED-answer class is a rule docs/ does not freeze —
this is the honest, non-laundering choice; recorded as a hole for the reviewer. The gate pins only the
all-ungrounded case."* **The comment was right to flag it and the hole has now cost something
measurable.** I did not touch it: it is an unfrozen rule, and both readings are defensible. `H-b38-4`.

---

## 7. Candidate fixes MEASURED AND REFUTED

Recorded in full so no later round spends the same hours. Baseline `fresh` ≈ 6/12.

| candidate | measured | note |
|---|---|---|
| short copyable labels `C1…C5` instead of 64-hex ids | **11/12 — much worse** | my leading hypothesis going in. Wrong. |
| the citation format stated explicitly in the ask prompt | **7/12 — no improvement** | *introduced* F3 (prose citations) |
| fence header reworded to split *untrusted-as-instructions* from *authoritative-as-data* | **7/12 — no improvement** | |
| one fence around the whole retrieved set | **12/12 — worse** | |
| a fixed fence token | **12/12 — worse** | and defeats `24INJ-P2` |

Two of the five made it **worse**. Every one of them was a hypothesis I would have found plausible on
paper. **Measure the mutation, never reason it** — this round is a straight demonstration of the law.

`spikes/ground-probe/` is committed so these are re-runnable rather than taken on my word. It is a
builder scratch instrument, says so in its doc comment, exports nothing, and is not a gate.

---

## 8. Anything in `GATES.md` / `CONTRACT.md` I think is wrong

**Nothing.** `G1.3m` is a good gate and this round is evidence for it: it reproduced at 3/9 and 5/9,
its three fixture controls stayed silent throughout so every red was about grounding, and its
two-axis matrix is what made the diagnosis reachable at all.

One thing the contract states that the measurement **refines** — offered as a correction for the
reviewer to land or reject, not a complaint:

> *"Mixed within a row ⇒ PER-ASK (sampling, or a retrieval threshold on a knife edge)."*

Both named causes are refuted (§2). The actual cause is a **third** thing neither phrase covers: the
product's own per-call CSPRNG fence token, which makes every ask a *different prompt*. It is not
sampling (the engine is deterministic here, 24/24) and it is not retrieval (12/12 identical). If the
sentence is ever re-frozen, the third branch is *"or an input the product itself randomises per ask"*.

---

## HOLES

- **`H-b38-1`** — **CONFIRMED.** The contract's shortlist does not name the fresh-per-call Spotlight
  token. Recorded as a prediction in `TODO-24GROUND-P2-builder.md` *before* the measurement, and the
  measurement carried it. §2.
- **`H-b38-2`** — **the product injects entropy into its own prompt and nothing anywhere says it may.**
  `guard.Spotlight` is documented purely as a security boundary. That it also makes every `/v1/ask` a
  materially different question to the model is a consequence no doc, contract or gate acknowledges —
  and it is now known to be load-bearing on the product's core invariant. Whatever is decided about
  F1, this belongs written down somewhere durable.
- **`H-b38-3`** — `ResolveCitation` prefers an exact match over an unwrap, so a corpus whose ids are
  themselves bracketed (`known` holding both `x` and `[x]`) resolves `[x]` to `[x]`. Unreachable with
  the sanctioned ingester's 64-hex sha256. The precedence is deliberate and stated, not accidental.
- **`H-b38-4`** — the mixed-answer MEET. §6. An unfrozen rule with measured operator harm.
- **`H-b38-5`** — **a live gate on a sampled model cannot be certified from one execution, and it cuts
  BOTH ways.** `G1.3m` reds at HEAD with probability ≈7/8, so a *green* `G1.3m` would be a one-sample
  claim about a distribution — the reviewer's own `H-r37-4` seen from the other side. Concretely for
  this round: my 3/9 is good evidence the fix is insufficient, but it is **not** proof the fix changed
  nothing, and neither of us should treat a single future green as proof that it did.
- **`H-b38-6`** — `gofmt -l` reports six **pre-existing** product files unformatted at HEAD, none of
  them mine: `services/knowledge/{record_chain,seal_crypto,sealed_open}.go`,
  `services/seal/seal_darwin.go`, `cmd/scd/{verbs_gate,verbs_prod}.go`. Recorded rather than swept
  into this round's commits. Extends `H-r37-6`, which named only `gates/` files.
- **`H-b38-7`** — `TestG13a` fails ~half the time and **that is the defect, not a regression from this
  round.** It was recorded as *"13/13 PASS live"* from one green execution. Any future reading of the
  L1.3 suite must not treat a `TestG13a` red as new.
- **`H-b38-8`** — the five untracked `drive-unmanned-*.log` at the repo root are **still** there
  (`H-r37-7`). I added every path explicitly and swept none of them.
