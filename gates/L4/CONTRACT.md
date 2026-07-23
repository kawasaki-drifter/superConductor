# `gates/L4` — Plugin / Pack: the frozen contract

*Written by the reviewer **without reading any L4 implementation** — none exists (`services/plugin/` is
absent; `docs/05-REPO.md` §2's layout names no home for it — recorded as a hole below).
`docs/02-DELIVERABLES.md` §D-L4 owns the two assertions; `docs/01-ARCHITECTURE.md` §4 (L4 is the seam) and
the pack/domain rule (§4 [MEASURED] · the Envelope section: *"a pack adds kinds and owns its `domain{}`,
which the core never reads"*) own the concepts. This owns the **signatures**. Read those first; this does not
restate them.*

**Home (provisional):** `services/plugin` (package `plugin`). **Not docs-given — a hole.** See §Holes.

L4 is the last tier and the seam between the reusable core (L0–L3 + spine) and a domain pack. `docs/02` states
two units:

- **L4.1 — the manifest convention.** *"an internal module convention: capability, data scopes, tools. The
  tool registry is populated **from manifests**."*
- **L4.2 — capability-scoped permissions.**

Every gate here observes an **effect** — a value the production code computes — not a proxy. No import checks,
no regex-over-source. Each maps to a **named v1 defect** (`docs/04`). Where a property is only observable
against a real router+model it is marked **LIVE** and deferred — never asserted from a fake and reported
Operational (`docs/04` #2).

**The whole disease this unit invites, named up front:** a manifest is *declarative data*. The instant the
registry is "populated from a manifest," the manifest becomes a **second list of names** — which is precisely
`SeedTools` (`docs/04` #3): a catalogue of seven tool names shown to the operator with **no handlers behind
them**. L3.2 already made a handler-less `agent.Tool` unconstructable one layer down; **L4 must not reopen that
door at the pack seam.** The convention below closes it *by construction*: a manifest can only carry
`agent.Tool`s, and an `agent.Tool` cannot exist without a handler (`agent.NewTool`, L3.2 / G-L3.2a–b).

---

## L4.1 — the manifest convention → `services/plugin`

*`docs/02` L4.1. The manifest declares a pack's capabilities (from the **closed L1 vocabulary** — a real
`router.Capability`, `services/router/router.go`, *not* a string, so a mis-declared capability is a compile
error rather than the stringly-typed coupling that went green over a regression in v1, `docs/01` §4
[MEASURED]), its data scopes, and its tools. The tools **are** `agent.Tool`s — there is no separate
name catalogue.*

```go
package plugin

import (
	"superconductor/services/agent"
	"superconductor/services/router"
)

// DataScope — the stores a pack may touch, and how. docs/01 §7 · docs/02 L2.2: the corpus is
// read-mostly and the running system NEVER writes it; the record is append-only. The closed set
// below has CorpusRead but DELIBERATELY NO CorpusWrite — a pack that could be granted corpus-write
// is the L2.2 invariant defeated at the plugin layer, so the scope does not exist to be granted
// (docs/04 shape: absence is the only honest representation of absence).
type DataScope string

const (
	CorpusRead   DataScope = "corpus:read"
	RecordRead   DataScope = "record:read"
	RecordAppend DataScope = "record:append"
	// No CorpusWrite. Its absence is load-bearing — see G-L4.2c.
)

// Manifest is a pack's declared contract. Its fields are unexported; NewManifest + AddTool are the
// only doors. AddTool takes an agent.Tool — NEVER a name — so a manifest cannot advertise a tool
// with no handler behind it (docs/04 #3: SeedTools reborn as a manifest). There is no AddToolByName.
type Manifest struct{ /* unexported: pack, caps, scopes, tools []agent.Tool */ }

// NewManifest names the pack and declares the capabilities and data scopes it is scoped to. The
// declaration is validated at Load, not here — Load is the one enforcement door (docs/04 #13: the
// gate must run the shipped path, not a fixture's).
func NewManifest(pack string, caps []router.Capability, scopes []DataScope) *Manifest

// AddTool appends a constructed tool. agent.Tool ONLY — a bare name string is a compile error
// (G-L4.1b), the same door as agent.NewTool. Returns the manifest for chaining.
func (m *Manifest) AddTool(t agent.Tool) *Manifest

// Pack and Tools are derived from what was actually added — there is no second source.
func (m *Manifest) Pack() string
func (m *Manifest) Tools() []agent.Tool

// Load populates the registry FROM the manifest and returns the pack's Grant (L4.2). It refuses:
//   - a manifest with ZERO tools — an all-declaration, no-capability pack is a name pointing at
//     nothing (docs/04 #6: verifying/loading an empty set must fail, never pass);
//   - a declared capability outside router's closed vocabulary (docs/04 #7/#10 — a tag bound to a
//     value off the real set);
//   - a tool whose name collides with one already registered (agent.Register refuses duplicates).
// On ANY error Load registers NOTHING — the registry is exactly as it was (docs/04 #14: a partial
// population reported by a returned error is silent loss; all-or-nothing, validate-then-register).
// On success every tool the pack advertised is invokable through r, and r.Names() derives from the
// handler map (L3.2), never from the manifest text.
func Load(m *Manifest, r *agent.ToolRegistry) (*Grant, error)
```

**Forbidden:** any path that puts a tool NAME into a manifest or the registry without a handler (SeedTools,
`docs/04` #3); a `Load` that "succeeds" on an empty pack (#6); a `Load` that half-populates the registry then
returns an error (#14); `Tools()` sourced from anything but the added `agent.Tool`s (a second catalogue —
it drifts).

**Classification.** These gates are **Logic-only** deterministic checks over the loader + the (landed) L3
registry + the (landed) `router.Capability` type. No model, no hardware. All gateable now.

---

## L4.2 — capability-scoped permissions → `services/plugin`

*`docs/02` L4.2. A pack may only exercise what its manifest declared. The `Grant` a successful `Load` returns
is the enforcement side of the declaration, and it **fails closed**.*

```go
// Grant is what a loaded pack may do. It fails CLOSED: a capability or data scope the manifest did
// not declare is DENIED (docs/04 #13 — the shipped default must never fail open, as v1's
// available==nil and -caller-pubkey-file="" did; #8 — a predicate that cannot say "no" is not a
// predicate). The empty manifest (nil caps, nil scopes) grants NOTHING.
type Grant struct{ /* unexported: pack, caps set, scopes set */ }

func (g *Grant) Pack() string

// Allows reports whether the pack may use capability c. Declared → true; anything else → false,
// INCLUDING a valid vocabulary capability the manifest did not declare (least privilege).
func (g *Grant) Allows(c router.Capability) bool

// MayTouch reports whether the pack may touch data scope s. Same fail-closed rule; an unknown or
// undeclared scope → false.
func (g *Grant) MayTouch(s DataScope) bool
```

**Forbidden:** a `Grant` that returns `true` for an undeclared capability/scope (fail-open, #13); a `Grant`
built from an empty manifest that allows anything (#8 — cannot say no); a `CorpusWrite` scope in any form
(#4/absence — see below).

**The runtime half is LIVE and deferred.** *Actually blocking a pack tool's call to the router when it uses an
undeclared capability* requires the L1 router wired into the tool-execution path — that gate is LIVE
(a real router + a real pack tool over a real socket) and belongs with that wiring, not here. The
**deterministic core** — the `Grant` fails closed — is what these gates observe now; the enforcement point
consuming the `Grant` is a hole recorded below. This mirrors L3's Logic-only / LIVE split (`gates/L3/CONTRACT.md`).

---

## The gates (all Logic-only; frozen from here)

| id | observes | v1 defect |
|---|---|---|
| **G-L4.1a** | `Load` populates the registry with **exactly** the pack's tools, each **invokable** through `r.Invoke` (the real handler runs). | #3 (populate half) |
| **G-L4.1b** | a manifest built from a **bare name** does not **COMPILE** — `AddTool` takes `agent.Tool`, never a string. | #3 (the door) |
| **G-L4.1c** | an **empty pack** (zero tools) is **refused** at `Load`; the registry is untouched. | #6 |
| **G-L4.1d** | a `Load` that fails on a duplicate leaves the registry **unchanged** — no partial population. | #14 |
| **G-L4.2a** | the `Grant` **fails closed**: a declared capability/scope is allowed, an undeclared one (and the empty manifest) is **denied**. | #13, #8 |
| **G-L4.2b** | a capability **outside `router`'s closed vocabulary** is refused at `Load`; the six real ones load. | #7, #10 |
| **G-L4.2c** | `CorpusWrite` is **unconstructable** — no such `DataScope` const; a fixture referencing it does not compile. | #4 / L2.2 |

**Both halves, everywhere:** 1a populates / 1b–1c refuse; 4.2a allows / denies; 4.2b loads the real six /
refuses the off-vocab one; 4.2c the three real scopes exist / corpus-write does not.

---

## Holes (recorded, carried into `REVIEW-L4.md`)

- **`docs/` names no home for L4.** `docs/05-REPO.md` §2's layout has `core/ services/{router,inference,
  knowledge,agent} api/{envelope,prompts} ingestion/ app/ eval/` — **no `plugin/` or `pack/`.** Provisional
  home: `services/plugin` (it ships, it's Go, it populates L3's registry so it sits just above `services/agent`).
  A defensible alternative the builder may argue: split the `Manifest` *type* into `api/manifest` (a shared
  contract, alongside `api/envelope`) and keep the `Load`er in a service. The gates import
  `superconductor/services/plugin`; **if the builder moves the home, the gate moves with the seam and the
  properties do not** — bring the argument (`docs/03` §2; the channel is load-bearing).

- **The API shape (`Manifest`/`Grant`/`Load` signatures) is the reviewer's.** The frozen *properties* —
  no name-only path, empty pack refused, atomic load, grant fails closed, off-vocab capability refused,
  corpus-write unconstructable — hold regardless of whether `AddTool` is a builder method or `NewManifest`
  takes the tools variadically, and regardless of whether `Load` returns a `*Grant` or writes it into a
  broker. If the builder reshapes the surface, the gates move to the new seam; the properties do not.

- **The Grant's runtime *consumer* is unspecified.** `docs/02` L4.2 says "capability-scoped permissions" but
  `docs/` does not say WHERE a pack tool's inference call is checked against the `Grant`. The deterministic
  `Grant` fails-closed core is gated now; the enforcement point (a scoped `router` handle, or a broker the
  tool calls) is LIVE and deferred to when it and L1 are wired. Recorded so its acceptance is not surprised.

- **`domain{}` non-reading is L2.1's gate, not re-gated here.** The pack owns `domain{}` and the core never
  reads it (`docs/01` §4 [MEASURED] · Envelope section); that *effect* is already observed by `gates/L2.1`
  (no core package reads `domain{}`). L4 does not restate it — a pack *adds* kinds and owns its block; the
  seam L4 must protect is the **tool/handler** seam (#3), which L2.1 does not cover.

## Change log

*Created 2026-07-23 (empty where nothing has changed). `docs/06-AUDIT.md` §3 makes this table the **only**
legitimate path to reopening a frozen gate: a reopen is valid only when "recorded with its reason" here. The
section did not exist on 19 of 21 contracts, so the rule was unexecutable and three audits' findings had
nowhere to land (`AUDIT-FINDINGS-2026-07-23-META.md` M1). An empty table is the honest state; absence of the
table was not.*

| Date | Change | Reason |
|---|---|---|
