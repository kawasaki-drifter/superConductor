# `gates/L1.1` — the origin-aware router: the frozen contract

*`docs/01-ARCHITECTURE.md` §2 owns the concept — read §2.1 (tiers), §2.2a (the roster) and §2.3 (tier bound to
weights) first. This owns the signatures.*

**Every gate in this unit is a defect that shipped in the previous build.** None of them is hypothetical.

---

## `services/router`

```go
package router

import "context"

// Capability — the canonical vocabulary. docs/01 §2.2. A closed set.
type Capability string

const (
	Reason Capability = "reason"
	Code   Capability = "code"
	Embed  Capability = "embed"
	Rerank Capability = "rerank"
	Guard  Capability = "guard"
	ASR    Capability = "asr"
)

type Tier string

const (
	T1 Tier = "T1" // open-verified
	T2 Tier = "T2" // domestic/allied
	T3 Tier = "T3" // foreign-reviewed
)

// Entry — one model in the portfolio, as recorded in the SIGNED loadout manifest.
//
// Digest is the sha256 of the model blob. It is not decoration: §2.3 binds the tier to the
// WEIGHTS via this field, and the whole trust story rests on it.
type Entry struct {
	Name       string
	Capability Capability
	Tier       Tier
	Origin     string
	License    string
	Digest     string // sha256 of the blob. REQUIRED.
	Priority   int
}

// Manifest is the signed loadout.
//
// Verify MUST FAIL on an empty manifest.
//
// A previous build's reverify_checksum verified an EMPTY manifest and therefore always
// returned true: DryRun passed, Execute did nothing, Verify said "verified". docs/04 #6.
// Verifying nothing is not verification, and it must not be reported as success.
func (m Manifest) Verify() error

// New builds a router.
//
// available reports whether a model is actually loadable RIGHT NOW.
//
// available == nil MUST FAIL CLOSED. A previous build treated nil as "assume everything is
// available", which made the shipped default the permissive one and no test covered it
// (docs/04 #13). If the router cannot ask, it refuses to serve.
func New(m Manifest, available func(name string) bool) (*Router, error)

type Router struct { /* unexported only */ }

// Select returns the model that will serve this capability at this classification.
//
// ORDER IS LOAD-BEARING AND IT IS TESTED: tier eligibility is evaluated BEFORE availability.
// An ineligible model that happens to be loaded must never be selected because the eligible
// one is cold. Availability is a performance fact; tier is a policy fact; policy first.
func (r *Router) Select(ctx context.Context, c Capability, class string) (Entry, error)

// Serve resolves the model AND VERIFIES THE ARTEFACT before use.
//
// It hashes the blob it is about to load and compares against Entry.Digest. Mismatch =>
// REFUSE TO SERVE. Not "log a warning" — refuse.
//
// This is docs/01 §2.3, and it is the most important correction the previous build produced:
// its tier was bound to a model TAG, so `ollama cp qwen3.5:35b olmo3-instruct:32b` made the
// router serve a T3 foreign model while stamping T1 / AI2 (US) / Apache-2.0 on the provenance
// footer — confidently, and falsely. Verify the artefact, never the name that points at it.
func (r *Router) Serve(ctx context.Context, c Capability, class string) (Session, error)

// ToolReach — docs/01 §6. A T3 model NEVER touches a non-sandboxed tool. No per-case
// exceptions. Tool calls are where a model stops producing words and starts producing
// effects, and a side-effecting call does its damage at call time — output screening after
// the fact is too late.
//
// If a task needs a non-sandboxed tool it routes to T2. The portfolio exists so that
// capability and trust can be decoupled.
func (r *Router) MayUseTool(e Entry, toolSandboxed bool) bool
```

## Forbidden

- **No path where `available == nil` permits serving.**
- **No `Serve` that skips the digest check** — no `-skip-verify`, no `insecure`, no env-var bypass.
- **No field override of the roster.** The roster is provisioning-time only; changing a tier requires
  re-provisioning. **Decided.** The System surface shows it **read-only**.
- **No tool-reach exception for T3.** Not a flag, not a config key, not a "trusted tool" list.
