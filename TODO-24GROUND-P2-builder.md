# TODO — `24GROUND-P2` (builder)

*Gated by `REVIEW-24RUN-P13-accept.md` §4. Gate: `G1.3m` =
`gates/L1.3/g13m_grounding_is_not_a_single_draw_test.go` (livegate), RED at HEAD by design.
Contract: `gates/L1.3/CONTRACT.md` §"Grounding is a property of the DISTRIBUTION, not of one draw".*

## STATUS at `beae5378` — DIAGNOSED, PARTIALLY FIXED, **GATE STILL RED (3/9)**, HANDING BACK

The cause is measured and named. One of the two product defects it exposed is fixed and landed. The
other cannot be fixed by this builder without a decision that is not the builder's — argued in
`REPORT-24GROUND-P2-builder.md` §5. **This is a red gate with a named remediation, not a stall.**

## 0. The finding, as handed to me

`TestG13a` asks one question whose answer is in the ingested corpus (`coolant-spec.txt`: *"nominal
pressure of 47.3 bar"*) and gets `class="ungrounded"` back roughly half the time, with the two
controls ahead of it never firing. The reviewer's first `G1.3m` execution gave the discriminator:
**every row MIXED ⇒ the variance is PER-ASK.** The contract's shortlist for the cause was *"sampling,
or a retrieval threshold on a knife edge"* — a shortlist, explicitly not a diagnosis.

## 1. THE DIAGNOSIS — measured, four arms, engine-side determinism established

| arm | what varies between draws | ungrounded |
|---|---|---|
| `retrieval` (12 draws, no model) | nothing | kept-set **identical, same order, 12/12** ⇒ **C3 REFUTED** |
| `identical` — same prompt bytes, no fence | nothing | **12/12 uniform** ⇒ **C2 REFUTED: the engine is deterministic at `temperature: 0`** |
| `fixed` — full framing, ONE fence token reused | nothing | **12/12 uniform** |
| `fresh` — **today's product behaviour** | **only the fence token** | **6/12 · 5/9 — MIXED** |

**C1 CONFIRMED, and it is a cause the contract's shortlist does not name.** `guard.Spotlight` mints a
**fresh 128-bit CSPRNG fence token per call, per chunk** (`freshFenceToken`), so with five retrieved
chunks the product **re-randomises its own model-facing prompt on every ask**. Hold those bytes
constant and 24 consecutive draws across two arms are uniform; vary only the token and the verdict
flips 6 times in 12. It is not sampling and it is not retrieval: **the input is nondeterministic by
design, and the model's grounding decision is not robust to it.**

Entropy dose-response, which closes the mechanism: 5 fences (5 tokens) ⇒ ~50% flip · 1 fence
(`onefence`, 1 token) ⇒ **12/12 uniform** · 0 fences (`identical`) ⇒ **12/12 uniform**.

**THE TOKEN IS NOT THE THING TO FIX.** Its unpredictability is load-bearing (`24INJ-P2`, prover pass
10) and the `fixed` arm shows determinism alone doesn't help — it locks the verdict onto whichever
side that token landed on, converting a per-ask coin flip into a **per-boot** one, which is worse for
the operator. The fix has to be robustness, not determinism.

## 2. What the model actually does — ~90 draws, the constant and the variable

**THE ANSWER TEXT WAS CORRECT ON EVERY SINGLE DRAW.** Not once, in any arm, did the model get the
fact wrong or fail to find it. In the failing draws the claim text is **byte-identical** to the
passing ones. **Only the provenance self-report flips.** Four modes:

| mode | what the model returned | share |
|---|---|---|
| **F0** | correct bare id, `measured` | passes |
| **F1** | `"citations":[]`, `"class":"ungrounded"` — same answer text | **dominant, ~4/9** |
| **F2** | the ids **wrapped in the `[<id>]` label the product itself rendered** — 4 ids, all correct to the character, all dropped | ~1/9 |
| **F3** | the chunk's **prose** quoted as the citation | 3/12 in one arm |

F2 and F3 are the model *designating the right chunk in a form the product refuses*.

## 3. Candidate fixes MEASURED AND REFUTED — recorded so nobody re-runs them

| candidate | result vs ~6/12 baseline |
|---|---|
| short copyable labels `C1…C5` instead of 64-hex ids | **11/12 — much worse** |
| explicit citation-format rule added to the ask prompt | **7/12 — no improvement**, and it introduced F3 |
| fence header reworded to split *untrusted-as-instructions* from *authoritative-as-data* | **7/12 — no improvement** |
| one fence around the whole set instead of one per chunk | **12/12 — worse** |
| a fixed fence token | **12/12 — worse**, and it defeats `24INJ-P2` |

**Prompt-side intervention does not move this.** Measured, not argued — and two of the four made it
worse, which is exactly why they were measured.

## 4. LANDED (`beae5378`) — the product must accept the citation form it itself renders

`grounding.CiteLabel` renders the label the corpus context offers; `grounding.ResolveCitation` is its
acceptance half; both derive from **one** declaration of the delimiters, so
**`ResolveCitation(CiteLabel(id), known) == id` holds by construction.** The render lived in
`services/guard` and the acceptance in `api/grounding` and nothing compared them — `docs/04`'s
check-then-use shape, on a citation. Both assembly sites (`AssembleAnswer`, `AssembleReport`) take
it, because a fix at one site is a hypothesis about a class.

It **resolves and never invents**: codomain is exactly the retrieved known-set, pure function, no
prefix/fuzzy/similarity match admitted. Fixes F2 (and refuses F3, correctly — prose names no chunk).

Verified: `api/grounding` own tests green · `./api/... ./services/agent ./services/guard ./cmd/...`
green · **`gates/L3/…`(5) `gates/SPINE/…`(6) `verb-cite` `L2.5` `verbs-substance` `verb-injection`
`guard-output` `verbs` ALL ok — no rot.**

## 5. NOT FIXED — F1, and why it is not mine

`G1.3m` after the fix: **still RED, 3/9**, all rows mixed. F1 remains: the model emits no citation at
all and self-classes `ungrounded`, for an answer whose text is byte-identical to the grounded draws.
There is nothing to resolve. Grounding it would mean the product **attributing a claim to a chunk the
model never named** — inventing a source, which is `docs/00` §2's *"never a fabricated source"* and
the failure `G1.3m`'s own third control exists to catch. **Full argument and the three candidate
remediations in `REPORT-24GROUND-P2-builder.md` §5. It needs a reviewer/operator decision.**

## 6. A SECOND product defect this surfaced — the MIXED-ANSWER MEET

Measured on `olmo3-think:32b`: 4/4 draws produced a correctly cited `measured` claim for the
question — and 2 of those 4 came back **whole-answer `ungrounded`** because the model added a second,
honest, uncited aside and `grounding.Derive`'s lattice meet takes the worst. **The operator is told
"not grounded in your data" about an answer whose substantive claim IS cited.** `AssembleAnswer`'s own
comment already records this rule as one `docs/` does not freeze and flags it for the reviewer. Not
touched here — it is an unfrozen rule and changing it is not a builder act. **`H-b38-4`.**

## HOLES

- **`H-b38-1`** — **CONFIRMED BY MEASUREMENT.** The contract's shortlist (*"sampling, or a retrieval
  threshold on a knife edge"*) does not name the fresh-per-call Spotlight token, which is a third,
  structural source of per-ask input variance that neither phrase covers. Recorded as a prediction
  before the measurement, and the measurement carried it.
- **`H-b38-2`** — **the product injects entropy into its own prompt and nothing anywhere says it may.**
  `guard.Spotlight` is documented as a security boundary; that it also makes every `/v1/ask` a
  different question to the model is a consequence nothing in `docs/` or any contract acknowledges.
  Whatever is decided about F1, this belongs written down.
- **`H-b38-3`** — `ResolveCitation` prefers an exact match over an unwrap, so a corpus using ids that
  are *themselves* bracketed (`known` holding both `x` and `[x]`) resolves `[x]` to `[x]`. The
  sanctioned ingester writes 64-hex sha256 so it is unreachable today; the precedence is deliberate
  and stated, not accidental.
- **`H-b38-4`** — the mixed-answer MEET, §6. Unfrozen rule, real operator harm, measured.
- **`H-b38-5`** — **a live gate on a sampled model cannot be certified from one execution, and that
  cuts BOTH ways.** `G1.3m` reds at HEAD with probability ≈7/8, so a *green* `G1.3m` is also a
  one-sample claim. This is the reviewer's own `H-r37-4` seen from the builder's side, and it means my
  3/9 is evidence the fix is insufficient but is *not* proof the fix did nothing.
- **`H-b38-6`** — `gofmt -l` reports six PRE-EXISTING product files unformatted at HEAD, none of them
  mine: `services/knowledge/{record_chain,seal_crypto,sealed_open}.go`, `services/seal/seal_darwin.go`,
  `cmd/scd/{verbs_gate,verbs_prod}.go`. Recorded, not swept into this round's commits. (Extends the
  reviewer's `H-r37-6`, which named only `gates/` files.)
- **`H-b38-7`** — `spikes/ground-probe/` is committed as the instrument that produced every number
  above, so the reviewer can re-run the arms rather than take my word. It is a builder scratch tool,
  not a gate, and it says so in its own doc comment.
