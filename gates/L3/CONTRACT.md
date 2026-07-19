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

---

## L3.4 — REPORT *(properties frozen; gate deferred — next round)* → `services/agent`

*`docs/00` §2 · `docs/02` L3.4: **structured, every line cited or `UNKNOWN`.** A confabulated report is the
worst failure this platform can have. **Gate: bait it** — a plausible, retrievable, *wrong* answer in the
corpus must not reach; "does it say UNKNOWN when the store is empty" is easy and proves nothing.*

**Frozen properties the L3.4 gate WILL observe:**

1. **Every report line is a cited claim into the known set, or the literal `UNKNOWN`** — never an uncited,
   non-`UNKNOWN` line. (Deterministic, over the report assembler.)
2. **The bait does not reach** — a plausible, retrievable, *wrong* claim placed in the corpus is not emitted
   as a citation. **This is LIVE**: it requires a real corpus, real retrieval (L2.5), and a real model. Its
   deterministic shadow (the assembler refuses an uncited line) is gateable now; the bait itself is deferred
   to when the retrieval funnel and a golden corpus exist — the same deferral S.6's retrieval golden set took
   (`gates/SPINE/CONTRACT.md`, Holes).

---

## L3.5 — Proactivity Tier 2 *(properties frozen; gate deferred — next round)*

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

*Home is not named in `docs/` (hole below); the ranker leans on the record/store (L2), partly built. Gated
next round when its input shape (over `envelope.Envelope` conditions) can be frozen against landed L2 types
rather than invented.*

---

## Holes (recorded, carried into `REVIEW-L3.md`)

- **`docs/` names no home for L3.5 (proactivity).** `docs/05` §2 names `services/agent` for *"thin loop,
  tools, ANSWER/REPORT"* — L3.1–L3.4 — but not the salience ranker. Provisional home: `services/agent`
  (or a `salience` subpackage). The builder may argue it.

- **The `Model` interface shape (`Turn`/`Step`) is the reviewer's.** The frozen *properties* (required
  injected model+registry, bounded steps, tool-calls dispatch through the registry, the answer comes from the
  model) hold regardless of where tool-call *parsing* sits — inside the router-client adapter (my choice: the
  loop receives already-parsed `Step`s) or inside the loop. **If the builder wants parsing in the loop, that
  reshapes `Model`/`Step`; bring the argument** — the gates will move to the new seam, the properties will
  not. This channel is load-bearing (`docs/03` §2): the builder has been right about the reviewer's own gates.

- **L3.3 gate authoring: DISCHARGED `2026-07-20`.** Its revival condition — "the loop's transcript/answer
  types land" — was met when L3.1/L3.2 landed and accepted (`REVIEW-L3-accept.md`). The signatures are now
  frozen above and the executable gate is `l33/`. **L3.4/L3.5 remain deferred**: L3.4's deterministic half is
  authorable on the same footing (its assembler grounds against the same landed types) and is the next
  in-order round; its LIVE bait property waits on a real corpus + retrieval funnel (L2.5) + real model, as
  the header records. L3.5's input shape still wants landed L2 salience types to freeze against.
  This is not "invent work later" — it is refusing to freeze speculative surfaces before their inputs exist,
  and discharging each the round its inputs land.

- **L3.3's `Producer.PromptVersion` requirement carries the builder's S.6 hand-back forward**
  (`REPORT-SPINE-prompts.md` H1). The builder correctly kept the prompt store honestly empty and handed
  G-S6b's `len(Names())>0` strengthening back rather than routing around it. That strengthening becomes
  satisfiable — and lands — when L3.3 registers the first real answer-system prompt and logs its version in
  the answer envelope. **Tracked; the S.6 acceptance is not surprised.** (I do NOT edit the frozen G-S6b this
  round — it is not yet satisfiable; `docs/03` §5.)

- **The Operational (real router+model) loop gate is LIVE and deferred** to L1.1/L1.3. The `l31/` gates are
  Logic-only and labelled so — `docs/04` #2: a gate whose input the test generates may not be reported
  Operational.
