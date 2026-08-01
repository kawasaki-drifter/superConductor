# `gates/L3` — the Agent: the frozen contract

*Written by the reviewer **without reading any L3 implementation** — none exists (`services/agent/` is
absent). `docs/02-DELIVERABLES.md` §D-L3 owns the five assertions; `docs/00-PRODUCT.md` §2 (the three verbs)
and `docs/01-ARCHITECTURE.md` §2.4 (proactivity) · §4 (the layer) own the concepts. This owns the
**signatures**. Read those first; this does not restate them.*

**Home:** `services/agent` (`docs/05-REPO.md` §2 names it: *"thin loop, tools, ANSWER/REPORT"*). That home is
**docs-given, not invented**, for L3.1–L3.4. L3.5's home is not named — recorded as a hole below.

**This round gates the agent skeleton — L3.1 (thin loop) + L3.2 (tool registry) — only.** The three
LLM-behavioural units (L3.3 ANSWER, L3.4 REPORT, L3.5 proactivity) have their **frozen properties stated
here** so the intent is on record and cannot drift, but their executable gates are **deferred to the next
round(s)**, with the reason recorded in §Holes. Gating them now would mean inventing two coupled type-surfaces
(the loop's transcript/message types *and* the answer-assembly types) in one shot before either exists —
`docs/03` §3 wants the gate frozen before the code, not two speculative surfaces frozen against each other.
The loop's types land this round; ANSWER/REPORT gate against them as *earlier-unit* code next round, which the
protocol permits (`gates/README.md` §4: "You may read code from earlier units").

Every gate here observes an **effect** (a value the production code computes), not a proxy — no import checks,
no regex-over-source, no dependency graphs. Each maps to a **named v1 defect** (`docs/04`) or a **§2 product
verb**. Where a property is only observable against a real router+model, it is marked **LIVE** and deferred —
never asserted from a fake and reported Operational (`docs/04` #2).

---

## L3.1 — The thin agent loop → `services/agent`

*`docs/02` L3.1: own it, **no framework**; typed tool schemas; Go; **talks only to the L1 capability API**.
`docs/01` §4: swapping a model touches nothing above L1 — that is the point of the capability API.*

```go
package agent

import "context"

// Role tags a transcript turn. The loop drives a conversation; these are its speakers.
type Role string

const (
	System    Role = "system"
	User      Role = "user"
	Assistant Role = "assistant"
	ToolReply Role = "tool" // a tool result fed BACK into the transcript
)

// Message is one turn of the running transcript.
type Message struct {
	Role    Role
	Content string
}

// ToolCall is the model's request to invoke a named tool with typed args (docs/02 L3.1).
type ToolCall struct {
	Name string
	Args []byte
}

// Step is the model's next move: EXACTLY ONE of a final answer or a tool call.
//   - Final != ""  ⇒ the loop stops and returns Final.
//   - ToolCall != nil ⇒ the loop dispatches it THROUGH the registry and feeds the result back.
type Step struct {
	Final    string
	ToolCall *ToolCall
}

// Model is the ONLY thing the loop talks to (docs/02 L3.1: "talks only to the L1 capability
// API"). The L1 origin-aware router implements it; a gate fakes it. The loop holds this
// INTERFACE — not a concrete router, not an *http.Client — so swapping a model touches nothing
// here (docs/01 §4). It is a REQUIRED constructor argument: the loop's production path does not
// construct its own model, so a gate that supplies one is not injecting a piece production owns
// (docs/04 #1 — the opposite of the v1 test that supplied its own provision: hook).
type Model interface {
	// Turn returns the model's next Step given the running transcript.
	Turn(ctx context.Context, transcript []Message) (Step, error)
}

// Loop is the thin agent. Both dependencies are required and checked; maxSteps must be > 0.
type Loop struct{ /* unexported */ }

// NewLoop requires a Model, a *ToolRegistry, and a positive step bound. A nil Model or nil
// registry is refused at construction (Go cannot make a nil interface a compile error — the
// constructor is the only door, same limit as capability.New). maxSteps <= 0 is refused: an
// UNBOUNDED agent loop is v1's double-Wait defect wearing a while(true) — the loop must
// terminate.
func NewLoop(m Model, r *ToolRegistry, maxSteps int) (*Loop, error)

// Run drives the loop over a task: it asks the Model for a Step; on a ToolCall it invokes the
// tool through the registry and appends the result to the transcript; on a Final it returns
// that text. It returns an error if the model errors, a tool is unknown/fails, or maxSteps is
// exhausted without a Final. The returned answer is the MODEL's — the loop never fabricates one.
func (l *Loop) Run(ctx context.Context, task string) (string, error)
```

**Forbidden:** a `Loop` that constructs its own model client internally (then `NewLoop` cannot require it, and
the v1 #1 defect is back); an unbounded `Run` (no `maxSteps`, or one it ignores); a `Run` that returns a
final string the `Model` never produced; dispatching a tool anywhere but through the registry.

**Classification.** The loop-mechanics gates (`l31/`) are **Logic-only** (`docs/04` #2): the `Model` is the
test's fake, standing in for the real router+model producer. They prove the loop's *control logic* — dispatch,
feed-back, bound, model-driven answer — and **may not be reported Operational**. The Operational gate — a real
`router` serving a real model, producing a real tool call and a real answer over a real socket — is **LIVE**
and deferred to when L1.1 (router) and L1.3 (serving) land; it belongs with them, not here.

**Deliberately NOT gated: "no framework."** Observing the *absence* of a dependency is an import/graph check
over source — the exact proxy `docs/04` #10 forbids ("measured imports while the coupling was stringly-typed,
went green over a regression"). The effect that matters — *the loop is thin and model-driven* — is what
`l31/` observes. "No framework" is a design constraint stated in `docs/02`, enforced at review of the diff,
not by a gate that would measure the wrong thing.

---

## L3.2 — The tool registry → `services/agent`

*`docs/02` L3.2: **populated from registrations; `Names()` derives from the map — there is no second list.**
v1's `SeedTools` was the second list and carried **seven names with no handlers** (`docs/04` #3): `query_corpus`,
`list_tracks`, `bearing_range`, `get_correlations`, `run_analysis`, `snapshot_to_library`,
`run_repair_playbook`. This is that exact defect's gate, one layer up from D0.5's capability registry — a tool
carries a typed schema a `capability.Handler` ([]byte→[]byte) does not, so it is its own type; the *primitive*
(registration binds the handler, names derive from the map) is D0.5's, reproduced here for tools.*

```go
package agent

import "context"

// ToolHandler does the work. There is no tool without one.
type ToolHandler func(ctx context.Context, args []byte) (result []byte, err error)

// Tool has ONLY unexported fields, so a struct literal from another package cannot set a handler
// — NewTool is the only door (same shape as capability.Capability).
type Tool struct{ /* unexported: name, description, handler */ }

// NewTool is the only constructor. h is positional and required — NewTool("x","desc") is a
// compile error — and a nil handler is refused HERE, at construction: a tool with no handler is
// a name pointing at nothing (docs/04 #3).
func NewTool(name, description string, h ToolHandler) (Tool, error)

// Name and Description are the typed metadata a schema is built from.
func (t Tool) Name() string
func (t Tool) Description() string

// ToolRegistry holds the registered tools. There is no name-only path in.
type ToolRegistry struct{ /* unexported */ }

func NewToolRegistry() *ToolRegistry

// Register takes a Tool — never a name. The zero value (nil handler) is refused: a registerable
// zero value would be a second entrance around NewTool. A duplicate name is refused.
func (r *ToolRegistry) Register(t Tool) error

// Names is DERIVED from the registration map — there is no second list to drift from it. Every
// name it returns must resolve to an invokable handler, or it is a phantom (docs/04 #3, #11, #12).
func (r *ToolRegistry) Names() []string

// Lookup reports whether a name is registered and returns its Tool.
func (r *ToolRegistry) Lookup(name string) (Tool, bool)

// Invoke runs a registered tool. An unregistered name is an error — never a silent no-op that
// lets a phantom "succeed."
func (r *ToolRegistry) Invoke(ctx context.Context, name string, args []byte) ([]byte, error)
```

**Forbidden:** any name-only path into the registry; a `Names()` sourced from anything but the map (a second
catalogue — it drifts, and v1's carried seven phantoms); a name in `Names()` that cannot be invoked; `Invoke`
of an unregistered name returning success.

---

## L3.3 — ANSWER *(properties frozen round 1; signatures + executable gate AUTHORED this round — `2026-07-20`)* → `services/agent`

*`docs/00` §2 · `docs/02` L3.3: **cited, or explicitly "general reasoning — not grounded in your data." Never
a fabricated source, never a silent guess.** Grounding is structural (`docs/00` §3), so ANSWER assembly must
run `api/grounding.Validate` (S.2, built) and ACT on it — this gate observes the act, not the call.*

**Frozen properties the L3.3 gate observes:**

1. **Never a fabricated source.** An answer that cites an id absent from the known set is refused or the
   citation is dropped — never emitted. (S.2 dangling violation, made a product refusal.)
2. **An uncited *measured* claim is never presented as grounded.** It is downgraded to the explicit
   *"general reasoning — not grounded in your data"* marker (`envelope.Ungrounded`), never given a fabricated
   citation and never silently dropped.
3. **The honest fallback is a real path, not a refusal.** An `Ungrounded`-class answer with no citations is a
   valid, returnable answer carrying the marker — `docs/01` §7's policy is *neither refuse nor fabricate*.
4. **The answer envelope carries `Producer.PromptVersion`** — the version of the versioned prompt (S.6) that
   produced it, `== prompts.VersionOf(text)`, non-empty. **This resolves the builder's S.6 hand-back**
   (`REPORT-SPINE-prompts.md` H1): the "prompt version logged in every answer" effect lands here, at the
   first real prompt consumer, not at S.6.

### The frozen signatures *(the reviewer owns these — §4; bring the argument if a seam is wrong)*

The four properties are all **deterministic over the assembler**: they are observed by supplying claims
directly — no live model is required, so this whole gate is gateable now (the LIVE bait property is L3.4's,
not L3.3's). The assembly stage — the one `docs/02`/the properties above pin — has this shape:

```go
package agent

import (
	"time"

	"superconductor/api/envelope"
	"superconductor/api/grounding"
)

// Answer is what ANSWER produces: the record envelope that goes onto the store, plus the claims
// AS EMITTED — after grounding. Claims is 1:1 with the model's proposed claims in input order;
// what changed is the CONTENT of each (a dangling citation dropped; an uncited-measured claim
// downgraded). Exposing the emitted claims is what lets the gate observe the ACT, not the call
// (docs/04 #2, #10): the invariant is that grounding.Validate(a.Claims, known) is EMPTY for any
// input — the assembler's output always passes its own grounding check.
type Answer struct {
	Envelope envelope.Envelope // Kind==envelope.Answer; Producer.PromptVersion stamped (property 4)
	Claims   []grounding.Claim // emitted claims, post-grounding (properties 1 & 2)
}

// AssembleAnswer is L3.3. It grounds every proposed claim against `known` (api/grounding, S.2)
// and ACTS on the result, producing the ANSWER envelope. It NEVER emits a citation to an id
// outside `known`, NEVER presents an uncited measured claim as grounded, and returns a valid
// Ungrounded answer rather than a refusal when there is nothing to cite.
//
//   - model/tier identify the producer.
//   - promptText is the versioned system prompt (S.6) used; its version is DERIVED HERE
//     (prompts.VersionOf), so the logged Producer.PromptVersion cannot drift from the text the
//     answer was actually produced with — the same content-derived discipline as api/prompts
//     (docs/04 #15). Passing the text (not a pre-fetched version) is what makes that structural.
//   - id/t stamp the envelope identity.
//   - claims are the model's proposed assertions, already parsed out of its output. The PARSE
//     (model final-string → claims) is NOT frozen here — docs/ does not pin the answer wire
//     format, so it stays the builder's to shape; this signature begins where grounding does.
//
// It returns an error ONLY for a genuinely un-constructable envelope (empty id, zero time, an
// unknown Kind/Class from a malformed claim) — NEVER for an ungrounded answer (property 3).
func AssembleAnswer(
	id string, t time.Time,
	model, tier, promptText string,
	claims []grounding.Claim, known grounding.KnownSet,
) (Answer, error)
```

**Forbidden** (each is a mutant next round): an emitted claim carrying a citation to an id outside `known`
(the footnote-to-nothing, `docs/04` #3, laundered into an answer); an uncited **measured** claim emitted
still classed `Measured` (presented as grounded — laundering, `docs/00` §3) **or** dropped entirely (a silent
guess by omission); an `AssembleAnswer` that returns an **error** on an all-ungrounded input (over-refusal,
`docs/01` §7 — the most common ANSWER case turned into a failure); a `Producer.PromptVersion` that is empty,
a hand-set literal, or anything other than `prompts.VersionOf(promptText)` (the hand-bumped version ledger,
`docs/04` #15, at the answer boundary).

**Deliberately NOT frozen:** the `Envelope.Class` of a *mixed* answer (some claims measured-and-cited, some
ungrounded). `docs/` does not settle whether a mixed answer's overall class is its least-authoritative claim
or something else, and freezing a rule `docs/` does not pin would be inventing architecture (§0). The gate
asserts `Envelope.Class == envelope.Ungrounded` only for the **all-ungrounded** case (property 3, which
`docs/01` §7 *does* pin); the per-claim downgrade (property 2) is asserted on `Claims`, which needs no
whole-answer class rule. Recorded as a hole for the builder to argue.

### AMENDMENT — A CITATION MUST BE AN IDENTIFIER (`24GROUND-P1`, MED, prover pass 42, `2026-07-30`)

**The Forbidden list above already names this defect — *"a citation to an id outside `known`"*, the
footnote-to-nothing, `docs/04` #3 — and it is reachable without ever leaving `known`.** `known[""]` is `true`
when an empty id is in the set, so at `answer.go:68` the downgrade guard
`class == envelope.Measured && len(kept) == 0` never fires and the claim ships **corpus-grounded with a footnote
pointing at nothing**.

```
cmd/scd/verbs.go:328    known[c.ID] = true          <- no non-empty guard
corpus_chunk.id TEXT PRIMARY KEY                    <- sqlite permits '' in a TEXT PRIMARY KEY
answer.go:68            if known[cite] { kept = append(kept, cite) }
```

**MEASURED at each layer boundary** (prover pass 42): the schema accepts an empty chunk id (1 row); **the
product's own reader returns it** — `Retrieve(text) -> 1 chunks`, `chunk id="" provenance="planted.txt"`, via
the non-FTS branch at `store.go:392`; and `AssembleAnswer` with `known{"":true}` and a Measured claim citing
`""` yields whole-answer class **`measured`** where `ungrounded` is required. **The prover's own honest limit is
carried rather than laundered: `verbs.go:328` was READ, not RUN** — the three steps were each executed but not
driven through one live `verbEngine` end to end. That does not weaken the obligation, because the property is
not *"the empty id is reachable today"*.

**What §L3.3 got wrong, and it is the reviewer's.** `G-L3.3a` asks whether an emitted citation is IN `known`;
`G-L3.3b` asks what happens when there are NONE. **Neither asks whether a citation is a well-formed identifier
— the id space is assumed to contain only ids** — so the one input that is simultaneously *present* and
*nothing* passes both. And `api/grounding/provenance.go:65 CanCiteAs`, the function whose entire job is this
decision, **has no production caller** (a standing A03 row, re-observed by the prover rather than re-rowed), so
the rule ships as two informal copies at `answer.go:68` and `grounding.go:74`.

### FROZEN — the additional obligation

**L3.3-5. A citation is an IDENTIFIER, and a claim with no VALID citation is not grounded.** Membership in
`known` is necessary and not sufficient: an entry that is empty, or whitespace-only, is not an identifier the
operator can follow to a source, and a `Measured` claim whose surviving citations are all ill-formed
**downgrades to `Ungrounded`** — text intact, no citation invented, and the ill-formed entry not emitted.

**WHERE THE OBLIGATION IS PUT, and it is a recorded choice.** The row offers three fixes — reject `''` when
building the `KnownSet`, refuse an empty `corpus_chunk.id` at the store's read boundary, or both. **It is frozen
on the CLASS DECISION**, because that is the one site that closes the hole wherever the malformed id came from:
an ingester bug, a hand-edited corpus, or a staged `corpus.db` the sanctioned ingester did not write. Defence in
depth at the store or the `KnownSet` builder is welcome and is not required; **the class decision is what must
hold alone.** No frozen signature changes.

**ANTI-VACUITY, and it is not a formality:** an ordinary sha256 chunk id — what `ingestion/ingest.py:144` writes,
64 hex characters — must still ground a `Measured` claim, keep its citation, and report the whole answer
`measured`. A grounding check that rejects citations is trivially safe and destroys the product: every measured
answer becomes "general reasoning", which is `docs/01` §7's over-refusal wearing the other hat.

### What the amendment's gate observes

| the input | result | gate |
|---|---|---|
| `known{"":true}`, one `Measured` claim citing `""` | the claim downgrades to `Ungrounded`, text intact, and the `""` is **not emitted** | `G-L3.3e` |
| the same, read as the operator reads it | `Envelope.Class` is **not** `measured` (the all-ungrounded case, which `docs/01` §7 pins) | `G-L3.3e` |
| citations of `" "`, `"\t"`, `"\n"`, `"  \t "` | none of them grounds a `Measured` claim | `G-L3.3e` |
| a real 64-hex sha256 id in `known` | still `Measured`, citation kept, whole answer `measured` | `G-L3.3e` control |

**Row 3 is what stops `if cite != ""` being the whole answer.** It is not wrong; it is short, and the difference
is one space in a hand-edited corpus or a trailing newline from a text pipeline. **Row 4 is what stops the fix
being "reject citations".**

**Not observed, said out loud:** the ID SPACE itself. Whether `Retrieve` may hand out a chunk whose id is empty
is a property of `services/knowledge`, not of this unit, and the prover measured that it does. It is not gated
here because the obligation above is deliberately sited where it holds alone — but the residual is real and it
is named: a store that admits a non-identifier will keep producing one, and every consumer other than
`AssembleAnswer` decides for itself what to do about it.

> **[MEASURED 2026-08-01, at the `24GROUND-P2` review] That residual has now bitten, and it was measured by a
> mutant rather than predicted.** `--apply-all gates/L3/l33` reported `g-l33e-blank-is-only-the-empty-string.sh`
> **GREEN** — a one-line weakening of `CitableID` that changes no outcome `G-L3.3e` observes, because
> `beae5378`'s `ResolveCitation` normalises whitespace *before* it asks `Citable`. The property is now doubly
> defended at the class decision, which is good for the product and fatal for a single-site mutant. **But the
> weakening IS still a real defect one layer out** — `guard.CorpusChunkForContext` admits a whitespace-only
> chunk id, so `known[" "]` is set and a whitespace label is offered to the model as an invitation to cite —
> **and no gate in the tree observes it.** The mutant was re-authored to the property's real perimeter (both
> normalisation sites) and is RED on arm 3 alone. The id-space residual stands, now with a measurement
> attached rather than a prediction.

### AMENDMENT 2 — RESOLUTION MUST BE INJECTIVE, OR IT MUST REFUSE (`24GROUND-P3`, MED-HIGH, prover pass 69, `2026-08-01`)

**The fix that discharged half of `24GROUND-P2` states a law in its own comment that is FALSE as written, and
this amendment is what the reviewer froze instead of that law.** `beae5378` landed `grounding.CiteLabel` and
`grounding.ResolveCitation` from one delimiter declaration and asserts both of:

> *"`ResolveCitation(CiteLabel(id), known) == id` holds by construction"*
> *"NO similarity, prefix or fuzzy match: those would let a citation designate a chunk the model never named"*

The second names exactly the failure the first permits. **`CiteLabel`'s domain and codomain OVERLAP**, because
this contract's own first amendment decided — deliberately, and it is still the right call — that the product
polices no id FORM. So `[X]` is at once the label of chunk `X` and a legal bare id of some other chunk; both
branches of `ResolveCitation` fire and branch 1 wins. **The citation is silently redirected to a known chunk
the model never named**, the record ships `Class:"measured"`, and `grounding.Validate` returns **0 violations**
because the hijacked citation is well-formed, known and non-dangling.

**MEASURED, and both halves executed** (prover pass 69, re-measured by the reviewer at `4f17eed4`):

| the input | HEAD | required |
|---|---|---|
| `known{victim, CiteLabel(victim)}`, claim cites `CiteLabel(victim)` | emits the PLANT — the 47.3-bar claim footnoted to the 3.0-bar chunk | the cited id, or nothing |
| the same through `AssembleReport` | identical, and the line keeps its drafted text | the cited id, or nothing |
| `known{" 4f1a ", "4f1a"}`, claim cites `" 4f1a "` | emits `"4f1a"` | `" 4f1a "`, or nothing |
| `guard.CorpusChunkForContext(CiteLabel(victim), text)` | **`admitted=true`** — the collision is reachable | *(observation, not an obligation)* |

**The whitespace half is a REGRESSION NEW AT `beae5378`, measured differentially in a throwaway copy of the
tree at the parent `5fd631a3`: the parent emits `" 4f1a "` and HEAD emits `"4f1a"`.** The bracket half fails at
the parent too and is pre-existing — what is new is that the code now swears it cannot happen. The builder saw
that half independently and recorded it as `H-b38-3`, judging it unreachable under the sanctioned ingester; it
is reachable by the standing `24GROUND-P1`/`24CITE-P1` precondition, which the `24STAGE` family has established
four times.

### FROZEN — the additional obligations

**L3.3-6. Resolution is injective over the admitted id space, or it refuses.** A citation that has more than
one candidate resolution in `known` resolves to **nothing** and is dropped — which is a sanctioned outcome
(dangling), unlike a wrong footnote. No emitted citation may name a chunk other than the one whose rendered
label the model quoted.

**L3.3-7. The product accepts the citation form it itself renders — *where no admitted id is the normalisation
of another*.** The precondition is part of the statement. A gate written to the unconditional law passes on
every well-formed known-set and certifies something that does not hold; that is how a gate learns an
implementation's shape instead of pinning a property, and it is the trap this amendment exists to avoid.

**WHERE THE OBLIGATION IS PUT, and it is the same recorded choice amendment 1 made.** The row offers two routes
— ambiguity ⇒ dangling at the resolver, or constrain the id space where `known` is BUILT. **It is frozen on the
RESOLUTION**, because that is the site that holds alone whatever corpus the known-set was assembled from.
Defence in depth at the known-set builder or the store is welcome and is **not sufficient by itself**. No frozen
signature changes.

**ANTI-VACUITY, and it is load-bearing in both directions:** an ordinary 64-hex sha256 id must still ground a
`Measured` claim **quoted bare AND quoted as `CiteLabel(id)`** — `24GROUND-P2`'s landed half must survive, or
the fix for this finding has simply re-broken what the last one fixed. And nothing outside `known` may resolve:
not a prefix, not a near miss, not a label whose inner id is unknown, and not anything at all against an empty
known-set.

### What the amendment's gates observe

| gate | state at `4f85390f` | what it is for |
|---|---|---|
| `G-L3.3f` | **RED**, 3 arms of 4 | the finding: ANSWER site, whitespace half, REPORT site. The 4th arm re-measures that `guard` admits the plant, so the collision is reachable rather than constructed |
| `G-L3.3g` | **GREEN** | certifies what `beae5378` landed, **with the precondition in the statement**. Carries the mutants, because a RED gate can carry none |

**A CORRECTION THE PRODUCT OWES, recorded here because the reviewer may not make it:** the comment at
`api/grounding/grounding.go` states the round trip unconditionally and states that no match may designate a
chunk the model never named. Both need the precondition. `docs/04` #14 is testing the property a comment
asserts — the comment is currently the strongest claim in the file and the only false one.

---

## L3.4 — REPORT *(properties frozen round 1; deterministic-half signatures + executable gate AUTHORED this round — `2026-07-20`)* → `services/agent`

*`docs/00` §2 · `docs/02` L3.4: **structured, every line cited or `UNKNOWN`.** A confabulated report is the
worst failure this platform can have. **Gate: bait it** — a plausible, retrievable, *wrong* answer in the
corpus must not reach; "does it say UNKNOWN when the store is empty" is easy and proves nothing.*

**REPORT is STRICTER than ANSWER, and that is why it is its own gate.** ANSWER downgrades an uncited claim to
*"general reasoning — not grounded in your data"* with its **text intact** (L3.3 property 2). A report is a
document read as fact, so an ungroundable line does **not** get to state its drafted text: it becomes the
literal `UNKNOWN`. **cited-into-`known`, or `UNKNOWN`. Nothing in between.** That difference is the effect
`l34/` observes, and the reason the ANSWER gate does not already cover REPORT.

**Frozen properties the L3.4 gate observes:**

1. **Every emitted report line is a cited claim into the known set, or the literal `UNKNOWN`** — never an
   uncited, non-`UNKNOWN` line, and never a dangling citation on an emitted line. An ungroundable line is
   turned to `UNKNOWN` (its drafted text dropped), **not confabulated and not silently deleted** — a
   half-filled report is honest (`docs/00` §2). **Deterministic over the assembler — GATED this round (`l34/`).**
2. **The bait does not reach** — a plausible, retrievable, *wrong* claim placed in a real corpus is not
   emitted as a citation. **LIVE**: it requires a real corpus, the L2.5 retrieval funnel, and a real model. Its
   deterministic shadow — property 1, the assembler refuses an uncited, non-`UNKNOWN` line — is gated now; the
   bait itself is **deferred** to when the retrieval funnel and a golden corpus exist, the same deferral S.6's
   retrieval golden set took (`gates/SPINE/CONTRACT.md`, Holes). **Not gated here, and must not be reported
   Operational from a fake (`docs/04` #2).**

### The frozen signatures *(the reviewer owns these — §4; bring the argument if a seam is wrong)*

Property 1 is **deterministic over the assembler**: observed by supplying proposed lines and the `known` set
directly — no live model, no retrieval. The signature is parallel to L3.3's `AssembleAnswer` and reuses the
same landed types (`grounding.Claim`, `envelope`, `prompts`):

```go
package agent

// Unknown is the literal an ungroundable report line carries (docs/00 §2). A report line the corpus
// does not support does NOT state its drafted text — it says this, and the line is KEPT (a half-filled
// report is honest). It is the one string an emitted, non-cited line is allowed to be.
const Unknown = "UNKNOWN"

// Report is what REPORT produces: the record envelope destined for the store, plus the emitted lines.
// Lines is 1:1 with the proposed lines in input order; an ungroundable line has been REPLACED by the
// Unknown sentinel (text dropped, no citation), and a partly-cited line has its dangling citations
// dropped. Exposing the emitted lines is what lets the gate observe the ACT (docs/04 #2, #10): the
// invariant is that EVERY emitted line is either cited-into-`known` or the literal Unknown, and
// grounding.Validate over Lines is empty.
type Report struct {
	Envelope envelope.Envelope // Kind==envelope.Report; Producer.PromptVersion stamped
	Lines    []grounding.Claim // emitted report lines, post-grounding
}

// AssembleReport is L3.4's deterministic core. It grounds every proposed line against `known`
// (api/grounding, S.2) and produces the REPORT envelope. A line with at least one citation resolving
// in `known` is emitted as a cited claim (dangling citations dropped); a line with no surviving
// citation is emitted as the literal Unknown — NEVER stating its drafted text, NEVER dropped. The
// prompt version is DERIVED here (prompts.VersionOf), never hand-set (docs/04 #15).
//
//   - model/tier identify the producer; promptText is the versioned system prompt (S.6) used.
//   - lines are the model's proposed report lines, already parsed out of its output. The PARSE and the
//     document STRUCTURE (section labels, templating) are NOT frozen here — docs/ does not pin the
//     report wire format, so it stays the builder's; this signature begins where grounding does.
//   - known is the set of valid citable ids. The DETERMINISTIC gate supplies it directly; the LIVE bait
//     is where `known` is instead built by real retrieval over a real corpus (property 2).
//
// It errors ONLY for a genuinely un-constructable envelope (empty id, zero time) — NEVER because a
// report is all-`UNKNOWN` (an empty-but-honest report is a valid result, not a refusal).
func AssembleReport(
	id string, t time.Time,
	model, tier, promptText string,
	lines []grounding.Claim, known grounding.KnownSet,
) (Report, error)
```

**Forbidden** (each a mutant at acceptance): an emitted line stating drafted text with no surviving citation
(a confabulated report line — `docs/00` §2, the worst failure); an emitted line carrying a citation to an id
outside `known` (the footnote to nothing, `docs/04` #3); an ungroundable line **dropped** rather than turned to
`UNKNOWN` (a silent hole passed off as a complete report); an assembler that turns **every** line to `UNKNOWN`
(over-refusal — the report is useless, and the both-halves check fails); a `Producer.PromptVersion` that is
empty or hand-set (`docs/04` #15); an envelope of the wrong `Kind`.

**Deliberately NOT frozen** — as in L3.3, the `Envelope.Class` of a *mixed* report (some lines cited, some
`UNKNOWN`) is not pinned: `docs/` does not settle a whole-report class rule, and freezing one would invent
architecture (§0). The gate asserts the per-LINE property and that the envelope *validates* and is
`Kind==Report`; it does not pin the whole-report class. The **document STRUCTURE** (whether a line carries a
Field/section label, how sections nest) is likewise the builder's — the frozen effect (cited-or-`UNKNOWN` per
emitted line) is invariant to it; if the builder needs a richer line type than `grounding.Claim`, the gate
moves to the new seam and the property does not. Both recorded as holes.

---

## L3.5 — Proactivity Tier 2 *(properties frozen round 1; signatures + executable gate AUTHORED this round — `2026-07-20`)* → `services/agent`

*`docs/01` §2.4 · `docs/02` L3.5: a **pulled, never-pushed** "worth a look" list; **deterministic salience**;
each entry carries **why** it surfaced. **Tier 3 is not built.** The governing rule (`docs/01` §2.4): the
model never decides that something is important — determinism decides *whether* to surface; the model only
decides *what to say* once surfacing is justified.*

**Frozen properties the L3.5 gate WILL observe:**

1. **Salience is deterministic** — the same inputs produce the identical order, every time (a total,
   stable order). No `Model` argument reaches the ranker: the machine that decides *importance* takes no model
   (`docs/01` §2.4 — "the model never decides that something is important").
2. **Every surfaced entry carries a non-empty *why*.** An entry with no reason is a Tier-3 alarm wearing a
   Tier-2 badge.
3. **Pull-only.** The API is a function that RETURNS the list; there is no push/interrupt/callback
   registration — Tier 3 is *unconstructable*, not merely unbuilt (`docs/00` §4 shape: absence is the honest
   representation of absence).

*Revival condition (round 1): "gated next round when its input shape can be frozen against landed L2 types
rather than invented." **MET** — L2.1 (`envelope.Envelope`) and L2.2 (the record store) landed and were
accepted, so the ranker's input is a real, frozen type, not a speculative one. This is that round.*

### The frozen signatures *(the reviewer owns these — §4; bring the argument if a seam is wrong)*

All three properties are **deterministic over the ranker**: observed by handing `Rank` candidate envelopes
directly — no model, no store, no retrieval. The input is `[]envelope.Envelope` (landed, L2.1); there is no
LIVE half, because salience by design touches no model (§2.4), so CI green is *sufficient* for this unit.

```go
package agent

import (
	"time"

	"superconductor/api/envelope"
)

// Surfaced is one entry of the Tier-2 "worth a look" list: the record it points at, and WHY it
// surfaced. Why is non-empty for every emitted entry — an entry with no reason is a Tier-3 alarm
// wearing a Tier-2 badge (docs/01 §2.4, property 2). Exposing Why (not just an ordered id list) is
// what lets the gate observe the ACT — that a reason was computed — not merely a proxy for it.
type Surfaced struct {
	Entry envelope.Envelope // one of the input candidates (never a phantom — docs/04 #3)
	Why   string            // non-empty; why this record is worth a look
}

// Rank is L3.5 — the WHOLE proactivity machine. It orders the candidate records by deterministic
// salience and returns the "worth a look" list. It is the "whether/how to surface" half of §2.4:
// determinism decides the order and the reason; the model decides nothing here.
//
//   - It takes NO model. "The model never decides that something is important" (§2.4) — a model
//     argument is forbidden by the signature, and its absence is enforced by this file compiling
//     against exactly this shape.
//   - It is PULL-ONLY: a function that RETURNS the list. There is no push, callback, channel, or
//     subscription parameter — Tier 3 is unconstructable, not merely unbuilt (docs/00 §4). A push
//     surface would not return []Surfaced, so it cannot be added without the gate ceasing to compile.
//   - now anchors any recency component DETERMINISTICALLY. Passing the clock (never time.Now() inside)
//     is what makes salience reproducible; a hidden wall-clock read is the defect gate (a) exposes.
//   - candidates are the records to rank, pulled by the caller from the L2 record store.
//
// It returns ONE Surfaced per candidate, ranked — it invents none (no phantom) and drops none. The
// order is TOTAL and STABLE: a function of the candidates' CONTENT, not their input position, so
// permuting the input yields the same output order (property 1). The presentation THRESHOLD — the
// top-K cut the operator actually sees — is L5.2's, NOT the ranker's (see "Deliberately NOT frozen").
func Rank(now time.Time, candidates []envelope.Envelope) []Surfaced
```

**The four gates (`l35/`), each observing an effect, each a mutant at acceptance:**

- **G-L3.5a — reproducible.** The same `(now, candidates)` ranked repeatedly yields the identical order.
  Catches a ranker that ranges a Go map or reads a hidden clock — the nondeterminism-by-iteration class that
  killed v1's broker (§4.1), in the proactivity surface.
- **G-L3.5b — total order.** Permuting the input does not change the output order. Tied candidates must break
  by a content-derived key, never by input position. Catches an unstable `sort.Slice` (which *passes* a — the
  two gates are not redundant).
- **G-L3.5c — every surfaced entry carries a non-empty why** (property 2).
- **G-L3.5d — bijection onto the candidates** (properties 1 & 3): every emitted entry is a real input record
  (no phantom, `docs/04` #3) and every candidate appears exactly once (no drop, no duplicate).

**Forbidden** (each a mutant at acceptance): an order that differs across calls on identical input
(nondeterministic salience); an order that depends on input position (an unstable tie-break); a surfaced entry
with an empty/whitespace `Why` (a Tier-3 alarm in Tier-2 clothing); a surfaced `Entry` whose id is not among
the candidates (a phantom in the list, `docs/04` #3); a candidate dropped or duplicated by `Rank` (the drop
belongs at L5.2's cut). A `Model`/callback/channel parameter on `Rank` is forbidden by the signature itself
(the gate stops compiling — that IS the check, as with L3.3/L3.4).

**Deliberately NOT frozen:**

- **The salience FORMULA.** `docs/` names the *concept* (deterministic ordering, each entry reasoned) but no
  scoring function. Freezing one would invent architecture (§0) and teach the gate a shape `docs/` does not
  pin. The gates observe determinism, reason, and grounding — never *which* record ranks first — so a builder
  is free to choose (and defend) the formula; the properties hold for any deterministic total order.
- **The surface THRESHOLD ("whether" to show).** `Rank` is frozen to rank ALL candidates (one Surfaced each);
  the top-K / floor that decides what the operator actually sees is L5.2's presentation cut. `docs/01` §2.4
  emphasises *ordering* for Tier 2, and `docs/00` §4 puts "worth a look" as the top of a list you chose to
  open. Freezing the ranker to also FILTER would (a) pin a threshold `docs/` does not, and (b) make every gate
  vacuous whenever the filter emptied the test input. **If the builder intends the ranker to filter, bring the
  argument** — the gate moves to `Rank` returning a subset and the properties follow; this channel is
  load-bearing (`docs/03` §2). Recorded as a hole below.
- **`now` in the signature.** Injected so recency is reproducible; if salience is intended to be purely
  time-agnostic the builder may argue `now` away — the gate drops the parameter, the properties do not move.

---

## Holes (recorded, carried into `REVIEW-L3.md`)

- **`docs/` names no home for L3.5 (proactivity).** `docs/05` §2 names `services/agent` for *"thin loop,
  tools, ANSWER/REPORT"* — L3.1–L3.4 — but not the salience ranker. **FROZEN this round to `services/agent`
  (package `agent`), alongside L3.1–L3.4** — the ranker is part of the agent, talks to no new layer, and a
  same-package home adds no import surface. The builder may still split it into a `services/agent/salience`
  subpackage; that reshapes the import path, the gate moves with it, and the properties do not. A standing
  `docs/05` §2 hole (it should name the salience home), same class as L0.2/L0.4/L0.5's home holes — a `docs/`
  edit, not a gate.

- **The `Model` interface shape (`Turn`/`Step`) is the reviewer's.** The frozen *properties* (required
  injected model+registry, bounded steps, tool-calls dispatch through the registry, the answer comes from the
  model) hold regardless of where tool-call *parsing* sits — inside the router-client adapter (my choice: the
  loop receives already-parsed `Step`s) or inside the loop. **If the builder wants parsing in the loop, that
  reshapes `Model`/`Step`; bring the argument** — the gates will move to the new seam, the properties will
  not. This channel is load-bearing (`docs/03` §2): the builder has been right about the reviewer's own gates.

- **L3.3 gate authoring: DISCHARGED `2026-07-20`** (signatures frozen above, executable gate `l33/`,
  mutant-passed 4/4 — `REVIEW-L3.3-accept.md`).

- **L3.4 DETERMINISTIC-half gate authoring: DISCHARGED `2026-07-20`.** Its revival condition — "the loop's
  answer/grounding types land" — was met when L3.1/L3.2/L3.3 landed and accepted; the `AssembleReport`
  signatures are frozen above and the executable gate is `l34/`, RED-by-signature until the builder builds
  `report.go` (`docs/03` §4: it will not compile until then, and that is correct). What remains deferred is
  **L3.4's LIVE bait (property 2)** — a plausible, retrievable, *wrong* claim in a real corpus not reaching —
  which waits on the L2.5 retrieval funnel + a golden corpus + a real model, the same deferral S.6's retrieval
  golden set took. **L3.5 gate authoring: DISCHARGED `2026-07-20`** — its revival condition ("input shape
  frozen against landed L2 types") was met when L2.1/L2.2 landed; the `Rank`/`Surfaced` signatures are frozen
  above and the executable gate is `l35/`, RED-by-signature until the builder builds the ranker. Unlike L3.4,
  L3.5 has **no LIVE half**: salience touches no model, so its CI green is sufficient. This is not "invent work
  later" — it is refusing to freeze a speculative surface before its inputs exist, and discharging each the
  round its inputs land.

- **The L3.4 report line type (`grounding.Claim`) and whole-report `Envelope.Class` are the reviewer's
  choices, recorded for the builder to argue.** I reused `grounding.Claim` as the line type (parallel to L3.3)
  rather than inventing a `ReportLine{Field, …}` struct, because the frozen effect — cited-into-`known` or the
  literal `UNKNOWN` per emitted line — is invariant to how the document's *structure* is represented, and a
  Field/section label adds drift surface no gate reads. If the builder needs a richer structured-line type, or
  wants a specific whole-report class rule (which `docs/` does not pin — hence not gated, as with L3.3's
  mixed-answer class), that reshapes the seam and the gate moves with it; the per-line property does not. Bring
  the argument — this channel is load-bearing (`docs/03` §2).

- **L3.3's `Producer.PromptVersion` requirement carries the builder's S.6 hand-back forward**
  (`REPORT-SPINE-prompts.md` H1). The builder correctly kept the prompt store honestly empty and handed
  G-S6b's `len(Names())>0` strengthening back rather than routing around it. That strengthening becomes
  satisfiable — and lands — when L3.3 registers the first real answer-system prompt and logs its version in
  the answer envelope. **Tracked; the S.6 acceptance is not surprised.** (I do NOT edit the frozen G-S6b this
  round — it is not yet satisfiable; `docs/03` §5.)

- **The Operational (real router+model) loop gate is LIVE and deferred** to L1.1/L1.3. The `l31/` gates are
  Logic-only and labelled so — `docs/04` #2: a gate whose input the test generates may not be reported
  Operational.

## Change log

*Created 2026-07-23 (empty where nothing has changed). `docs/06-AUDIT.md` §3 makes this table the **only**
legitimate path to reopening a frozen gate: a reopen is valid only when "recorded with its reason" here. The
section did not exist on 19 of 21 contracts, so the rule was unexecutable and three audits' findings had
nowhere to land (`AUDIT-FINDINGS-2026-07-23-META.md` M1). An empty table is the honest state; absence of the
table was not.*

| Date | Change | Reason |
|---|---|---|
| 2026-08-01 | **`G-L3.3g` gains ARM 5 — the whitespace tolerance — at the `24GROUND-P3` ACCEPTANCE, which is a change to a frozen gate and is recorded here because that is the only legitimate path (`docs/06` §3).** Three citation forms (`" X "`, `" [X] "`, `"[ X ]"`) must still resolve against a collision-free known-set, plus a padded UNKNOWN id that must not. Two mutants added with it (`g-l33g-drop-the-outer-trim`, `g-l33g-drop-the-inner-trim`) and two for `G-L3.3f`, which had none. | **The builder owed the hole (`H-b39-4`) and was right, and I MEASURED it before gating it:** with `consider(trimmed)` deleted in an `rsync -a` copy (destroyed after), `gates/L3/...` 5/5 ok, `verb-cite` ok, `SPINE` 6/6 ok, `guard-output` ok, `L2.3` ok — **nothing in that set went red.** The tolerance is the stated reason `TrimSpace` is in the resolver at all, and it rests on the same justification amendment 1 gives `CitableID`'s own `TrimSpace` (one space in a hand-edited corpus, one newline out of a text pipeline). A tolerance no gate holds is one the next round deletes as redundant trimming — greening every gate in the tree while re-breaking the in-prose case `24GROUND-P2` was raised for, which is `docs/01` §7's over-refusal reached quietly because it looks like caution. **The arm changes no obligation:** every one of its fixtures is collision-free, so L3.3-6 is untouched and an ambiguous citation must still REFUSE. |
| 2026-08-01 | **L3.3-7's PRECONDITION now has an owner, and it is not this unit: `gates/known-set/` (obligation KS-1).** No text of L3.3-6 or L3.3-7 changes; this entry records where the missing half went and why it is not here. | **OPEN-FINDINGS `24GROUND-P4`** (MEDIUM, prover pass 70). Amendment 2 put the precondition *inside* L3.3-7's statement — correct — but **nothing enforces or observes it, and the untrusted corpus decides it**: one planted chunk with id `CiteLabel(victim)` makes the victim uncitable under the exact label the product renders for it. It cannot be gated here, for a reason worth recording: **`G-L3.3f` asserts that an ambiguous citation REFUSES, so it is GREEN on precisely the input that constitutes the attack, and no mutant of the resolver can red it.** A gate that freezes a refusal as the safe outcome cannot see an attacker who wants the refusal. The property is a RELATION BETWEEN TWO ADMITTED IDS — expressible neither here (which hand-builds its known-sets) nor in `gates/verb-cite` (which decides one chunk at a time), which is why it got a unit. |
| 2026-08-01 | **Amendment 2 to §L3.3: obligations L3.3-6 (resolution is injective or it refuses) and L3.3-7 (the product accepts the form it renders, *with its precondition*).** Added `G-L3.3f` (RED at HEAD, 3 arms of 4) and `G-L3.3g` (GREEN at HEAD, 2 mutants RED) in `l33/g_l33f_citation_resolution_test.go`. **No existing gate changed.** Re-authored FIVE mutants the landed fix rotted — `g-l33a`, `g-l33e-blank`, `g-l33e-membership` (this unit), `g-l34b` (§L3.4), `gvsub-b` (`gates/verbs-substance`) — and re-anchored `g-l33e-membership`'s anti-vacuity guard, which had come to grep for a line the re-authored mutation writes itself. | **OPEN-FINDINGS `24GROUND-P3`** (MED-HIGH, prover pass 69, `d3ac0315`). `CiteLabel`'s domain and codomain overlap, so `ResolveCitation` is not injective and a citation is silently redirected to a known chunk the model never named — `Class:"measured"`, `Validate` 0 violations, both assembly sites. **The whitespace half is a REGRESSION new at `beae5378`, measured differentially against the parent.** Adding gates to a frozen unit is legitimate for the reason the `24LOADOUT` and `G1.3m` rows give: the hole was exposed by an out-of-loop pass and is recorded per `docs/06` §3. **Why no existing gate could see it: every citation assertion in `l33` is membership-or-presence — not one asks WHICH known chunk, and not one builds a known-set whose ids collide under normalisation. The redirect never leaves `known`**, which is `24GROUND-P1`'s shape verbatim, second occurrence. `G-L3.3f` RED at HEAD is the correct state (`docs/03` §3, gate precedes fix) and it carries no mutant until the fix lands. |
