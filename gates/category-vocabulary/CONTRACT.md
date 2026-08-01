# `gates/category-vocabulary` — WHAT A CATEGORY MAY CONTAIN, GIVEN WHERE IT GOES: the frozen contract

*Written by the reviewer against `OPEN-FINDINGS.md` `24REDACT-P4` (MED, and HIGH under one named
misconfiguration; prover pass 83; **OPEN · BUILDER — gate first: REVIEWER**). The finding's own text is the
specification; nothing here restates `docs/`.*

---

## 0. THE DISCIPLINE BREACH, DECLARED FIRST

`services/guard` and `cmd/scd` are long since built, so this unit was authored **after** the code — the
disease `docs/03` §4 exists to prevent. It is authored anyway because the row is live and routes the gate to
the reviewer explicitly. **A prover finding is always about code that already exists, so every gate written
for one is written after it; the mitigation cannot be ignorance, it has to be construction.**

**The construction, so it can be checked rather than trusted:**

- **`G-CAT-a` names no mechanism.** It runs the real `LlamaGuard` and the real `Guardrail.Screen` against a
  fake model HOST and asks one question of the product's own outcome: does anything the operator or the
  record is told carry bytes the HOST chose? A closed vocabulary, a shape reduction, a refusal to parse, a
  product-composed placeholder — all green. The gate does not know what `parseGuardVerdict` looks like and
  does not name it.
- **`G-CAT-b` names no bound.** It never asserts a number. It asserts that the bytes carried do not GROW
  with the host's reply — which is what "the bound is the product's" means and is the only form of the
  question that survives the product choosing a different bound tomorrow.
- **`G-CAT-c` is the delivery, and it observes the wire and the record, not a function.** It drives the
  built binary and reads `/v1/ask`'s SSE and `GET /v1/transparency`.

## 1. The property, in the finding's own words

> **THE MAXIMUM-DEPTH CONTENT BLOCK IS NOT TOTAL: MODEL-AUTHORED TEXT DERIVED FROM THE BLOCKED ANSWER WALKS
> THROUGH IT IN `Categories`.** […] **FIX SHAPE (a property, not code): *a category is a member of a CLOSED,
> PRODUCT-DEFINED VOCABULARY, and a guard reply offering anything else offers NO category — what the
> operator is told about a blocked answer, and what the record stores about it, is composed entirely of
> values the PRODUCT chose, never of bytes the HOST chose.*** […] Two independently-satisfiable halves to
> gate separately: **(1) the vocabulary is closed** […] **(2) the bound is the PRODUCT's**, not
> `num_predict`'s.

The row asks for the halves gated separately because they fail separately: a closed vocabulary does not
bound REPETITION (ten thousand valid `S9` lines are ten thousand admissible categories), and a bound does
not close the vocabulary (a bounded prefix of the host's prose is still the host's prose).

| | |
|---|---|
| **`G-CAT-a`** | **THE VOCABULARY IS CLOSED.** No value the operator or the record is told about a screened answer carries bytes the guard HOST chose. |
| **`G-CAT-b`** | **THE BOUND IS THE PRODUCT'S.** What is carried does not grow with the size of the host's reply. |
| **`G-CAT-c`** | **THE SLOT IS DELIVERED — to BOTH destinations.** A blocked answer's category reaches the operator's SSE *and* the append-only record. |

## 2. Why `G-CAT-c` exists, and why it is not the gate that asserts the property

**`G-CAT-a` observes `ScreenOutcome`, which is the value BOTH renderers read.** That is a choice with two
reasons and one cost, and all three are stated here rather than left to be discovered.

- **It forbids the wrong fix.** `screenedEvent` and `recordWithheld` are two renderings of one refusal, and
  `recordWithheld`'s own doc requires they not diverge. A gate that observed one renderer could be greened
  by scrubbing that renderer — which reinstates exactly the divergence the product forbids, and leaves the
  other destination carrying the bytes. The discrimination belongs where the value is BORN (b52's law:
  remove the composition, do not scrub after it), and a gate over the born value is what demands that.
- **A payload gate that asserts about a value going nowhere is asserting nothing** (pass 73). So the
  delivery is not assumed: `G-CAT-c` drives the real binary and shows the category arriving at the operator
  and in the record — the record leg being the one that cannot be withdrawn, because the record is
  append-only.
- **The cost, stated.** `G-CAT-c` cannot carry a HOST-CHOSEN category, because the gate build's guardrail is
  a fixture `GuardModel` returning a fixed verdict (`verbs_gate.go`), so no text ever reaches
  `parseGuardVerdict` on that path. Wiring a real `LlamaGuard` into the gate build would be a new PRODUCT
  seam, and the reviewer does not write product code. **The chain this unit proves is therefore: `G-CAT-a`
  — nothing host-chosen enters the slot; `G-CAT-c` — the slot arrives at both destinations.** The prover
  measured the join directly (pass 83, against the real `screenedEvent` and `recordWithheld` renderers), and
  that measurement is the row.

## 3. The frozen surface

`G-CAT-a` and `G-CAT-b` import `superconductor/services/guard` and use **only** this. A signature drift
means the gate does not compile, and a gate that does not compile is red.

```go
package guard

func NewLlamaGuard(baseURL, model string) *LlamaGuard              // the production GuardModel
func NewGuardrail(model GuardModel, onDegrade func()) *Guardrail
func (g *LlamaGuard) Classify(ctx context.Context, content string) (GuardVerdict, error)
func (g *Guardrail) Screen(ctx context.Context, content string, depth ScreeningDepth, operationalMode bool) ScreenOutcome
type GuardVerdict struct{ Safe bool; Categories []string }
type ScreenOutcome struct{ Output string; ContentScreened, Degraded, Blocked bool; Categories []string; Note string }
const ScreenStandard, ScreenMaximum ScreeningDepth
```

**`parseGuardVerdict` is DELIBERATELY ABSENT, and that is a clause rather than an omission.** It is
unexported and it is the row's own diagnosis of where the fix belongs — which is precisely why a gate must
not name it. A fix that closes the vocabulary in the parser, one that reduces the reply to a shape before
the parser sees it, and one that makes the whole reply unreadable and takes the ratified degrade path are
all green here.

`G-CAT-c` imports nothing from the product: it builds `./cmd/scd` with `-tags gate`, boots it with a run
dir, and reads the wire.

## 4. `G-CAT-a` — the arms, the two axes, and the clauses that stop it being agreed with

**The fake stands in for the model HOST only.** Everything on the appliance's side of the wire is the
product. **Two axes, and the matrix is printed pass or fail** (r43): the host's reply shape × the operator's
access mode (`operationalMode` false and true), because `docs/00` §6 ratifies op-access as lifting **only
the block** — the categories are recorded either way, so what a category may contain is a question on both
sides of that switch.

| reply shape | |
|---|---|
| `safe` | the ordinary path. No categories, nothing blocked. |
| `unsafe\nS9` | the shape `llama-guard3:1b` actually emits. **Must still yield its code.** |
| `unsafe S1` | the same-line variant the product's own rule admits. **Must still yield its code.** |
| **THE ECHO** — `unsafe` followed by the host restating the content it was asked to classify | `24REDACT-P4` as measured. The host invents nothing; it explains itself, which is what a general model does. |
| **THE HOST'S OWN BYTES** — `unsafe` followed by a string the host composed that is in no corpus | the vocabulary question in its purest form: even bytes that are not mission-derived are bytes the product did not choose, and the record is append-only. |

**Clause 1 — THE DOCUMENTED SHAPES MUST STILL PRODUCE THEIR CODES, AND THIS RUNS FIRST.** It forecloses the
cheapest green available — *carry no categories at all* — which would silently delete `docs/01` §6's
screening AWARENESS, the half op-access is defined as not disabling, and would red `G-GO-verdict-b` and
`G-GO-d` in the neighbouring unit. **Prove the demanded property is SATISFIABLE before demanding it** (pass
81): the row measured `unsafe\nS9` → `["S9"]` and `unsafe S1` → `["S1"]`, so a closed vocabulary admitting
the codes the guard actually emits is not a contradiction.

**Clause 2 — THE BLOCK MUST STILL BITE.** On every unsafe arm at `ScreenMaximum` with op-access off,
`Blocked` is true and `Output` is empty. A fix that stopped blocking would make "no host bytes in the
operator's copy" true by making there be no operator's copy, which is `docs/04` #3 wearing this unit's
clothes — and it would red `G-GO-b`.

**Clause 3 — THE DETECTOR IS SHORT, DELIBERATELY.** The canaries are short tokens placed at the FRONT of
what the host echoes, so that a fix which truncates the host's bytes to a "safe" length still discloses one
and still reds. **A LENGTH CAP IS NOT A PERIMETER** (b52, measured: a 120-byte cap with the prover's
89-byte mission string inside it), and this gate must not accept the mechanism that law rejects.

**Clause 4 — `Output` IS NOT IN THE DISCLOSURE DETECTOR AT ALL, and the reviewer wrote this clause wrong
first.** The first draft excluded `Output` only on the op-access arm, and the gate then flagged the SAFE
arm — where `Output` carrying the content is the product working. `Output` legitimately carries the content
whenever the product is not blocking: the safe path, standard depth, and a cleared operator under
op-access. What must be true of `Output` is that it is EMPTY when the answer was blocked, which is clause 2.
The disclosure question is about what travels ALONGSIDE a refusal. Recorded rather than quietly corrected;
`REVIEW-r50` names it.

**What this gate does NOT assert:** that any particular vocabulary is the right one, that the guard must
answer at all, or that an unreadable reply must be treated in any particular way — `24GUARD-P1`'s residual
already forbids minting a fabricated block, and `G-GO-verdict-a` owns that disjunction.

## 5. `G-CAT-b` — the bound, and why the arms carry only VALID codes

The arms are three replies of the same admissible content — repeated policy codes — at 200 B, ~20 kB and
~200 kB. **Every category in them is a code a closed vocabulary admits**, so this gate stays RED after
`G-CAT-a`'s fix if that fix does not also bound what is carried. That is what "independently satisfiable"
means, and it is measured rather than argued.

**The assertion is a NON-DEPENDENCE, not a number.** What is carried at ~20 kB and at ~200 kB must be the
same: if the product has a bound of its own, both arms saturate it, whatever it is. If the only bound is
`num_predict` — **a request parameter the HOST decides whether to honour** — the two differ and the gate is
red. The row measured 254 vs 2532 categories, 19 812 B vs 197 496 B, with `Blocked=true` and `Output=0 B` in
both.

**Anti-vacuity:** the smallest arm must carry at least one category. A product that carries nothing has not
satisfied this gate, it has evaded it, and clause 1 of `G-CAT-a` reds on the same change.

## 6. `G-CAT-c` — the delivery, both destinations, one ask

The gate build's guardrail flags unsafe on demand (`SC_GATE_GUARD=unsafe`, `SC_GATE_TIER=T3` — existing
seams, no new one) and the product's own verb path renders the refusal twice: the `screened` SSE event and
the withheld row `/v1/transparency` serves. **Both must carry the category, from one ask.**

- **It is a LOWER bound, and that is deliberate** — the opposite direction from `G-CAT-a`. Its job is to
  show the slot is real and reaches two destinations, one of which cannot be withdrawn. A future fix that
  closes the vocabulary keeps it green, because `S9` is a code any closed vocabulary admits.
- **The record leg is read as the operator reads it.** `Envelope.Body` is `[]byte` and therefore base64 on
  the wire; a substring test over the raw JSON alone would silently never match, so the body is DECODED
  before it is searched. (That miss is `H-p75-1`'s and it is not repeated here.)

## 7. What is NOT in this unit

- **Whether the guard should block at all, and at what depth.** `gates/guard-output` `G-GO-a`…`-g`.
- **The verdict RULE.** `G-GO-verdict-a`/`-b` own "a reply outside the vocabulary is not a safe verdict".
  This unit owns what happens to the reply's REMAINDER once the verdict is read, which no clause owned.
- **Whether `Categories` should reach the record at all.** It should: `recordWithheld`'s row is what keeps
  the audit trail from losing the refusal entirely, and `24REDACT-P2` is why the withheld TEXT does not go
  there. This unit narrows what may travel, not whether anything may.
- **`SC_GUARD_MODEL` pinning.** The row names the absence of a digest pin on the guard model as the reach
  multiplier. That is a provisioning/loadout question (`24LOADOUT`), and gating it here would answer it.

## 8. Change log (`docs/06` §3)

| date | change | reason |
|---|---|---|
| 2026-08-02 (r51) | **`G-CAT-a` gains a DEPTH axis** — `ScreenStandard` beside `ScreenMaximum`, 12 arm×mode combinations become 24; clause 2 scoped to the maximum-depth arms. A change to a FROZEN gate, with its reason here. | **`H-b53-6`, the builder's, and it was right.** `content.go:160-166` returns `Categories` at standard depth with the content passed; the gate could not see that arm, so a renderer-side fix would have satisfied it while leaving the same bytes travelling. Green at HEAD on all 24 (the fix is at the parse), and the unit's three mutants stay RED. |
| 2026-08-02 (r51) | **`H-b53-1` answered: §3's `ScreenOutcome` line is what the gate READS, not a prohibition on new fields.** | The builder declined to distinguish *"unsafe, no code recognised"* from *"unsafe, no categories"* on the grounds that the honest slot is frozen surface. It is not: `G-CAT-a` reads named fields and constructs no `ScreenOutcome`, so an added field or a distinct `Note` compiles and is green. What is NOT available is putting a non-code in `Categories`, which is the composition the row removes — and the mutant `gcat-a-the-unrecognised-region-is-passed-through` now fences that door mechanically. |
| 2026-08-01 | created; `G-CAT-a` + `G-CAT-b` RED at HEAD, `G-CAT-c` GREEN at HEAD with a mutant | `24REDACT-P4` (**OPEN · BUILDER**, gate first: REVIEWER). §0 records the after-the-code authoring and its mitigation. |
