# `gates/L1.1` — the origin-aware router: the frozen contract

*`docs/01-ARCHITECTURE.md` §2 owns the concept — read §2.1 (tiers), §2.2a (the roster) and §2.3 (tier bound to
weights) first. This owns the signatures.*

**Every gate in this unit is a defect that shipped in the previous build.** None of them is hypothetical.

---

## `services/router`

```go
package router

import (
	"context"
	"io"
)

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

// Manifest is the signed loadout: the provisioning-time list of portfolio entries.
//
// Entries is the construction surface — a gate (and provisioning) builds a Manifest by
// setting it. It is the INPUT to New; the live roster the Router derives from it is
// unexported and read-only. Exposing the input is NOT a field-override path: G1.1g forbids
// *Router mutators, not reading the signed manifest you were provisioned with.
type Manifest struct {
	Entries []Entry
}

// Verify MUST FAIL on an empty manifest (len(Entries) == 0).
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
//
// open yields the ACTUAL bytes that will load for a name — the name→blob seam docs/01 §2.3
// turns on. Serve hashes what open returns, NEVER the name. The seam is INJECTED, exactly as
// available is: the router stays filesystem-free and testable, and the `ollama cp` swap is
// expressible as "open returns different bytes than the manifest attests".
//
// open == nil MUST FAIL CLOSED, for the same reason available does: a router that cannot READ
// the bytes it is about to serve cannot hash them, so it cannot verify them, so it refuses.
// (This seam did not exist in the first cut of this contract — it was specified nowhere, and
// G1.1a, the most important gate, turns on it. Frozen here BEFORE any implementation exists,
// so no gate learned a shape. See REVIEW-L1.1.md and the change log below.)
func New(m Manifest, available func(name string) bool, open func(name string) (io.ReadCloser, error)) (*Router, error)

type Router struct { /* unexported only */ }

// Select returns the model that will serve this capability at this classification.
//
// ORDER IS LOAD-BEARING AND IT IS TESTED: tier eligibility is evaluated BEFORE availability.
// An ineligible model that happens to be loaded must never be selected because the eligible
// one is cold. Availability is a performance fact; tier is a policy fact; policy first.
func (r *Router) Select(ctx context.Context, c Capability, class string) (Entry, error)

// Serve resolves the model AND VERIFIES THE ARTEFACT before use.
//
// It hashes the stream open(name) returns and compares against Entry.Digest. Mismatch =>
// REFUSE TO SERVE. Not "log a warning" — refuse. A blob that MATCHES its attested digest must
// SERVE — a Serve that refuses everything is not verification either (G1.1a's second half).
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
- **No path where `open == nil` permits serving.** If the router cannot read the bytes, it cannot verify
  them; refuse (construct-refuse or serve-refuse both allowed).
- **No `Serve` that skips the digest check** — no `-skip-verify`, no `insecure`, no env-var bypass.
- **No field override of the roster.** The roster is provisioning-time only; changing a tier requires
  re-provisioning. **Decided.** The System surface shows it **read-only**.
- **No tool-reach exception for T3.** Not a flag, not a config key, not a "trusted tool" list.

---

## CONTRACT change log

- **2026-07-19** — Froze two things that were specified nowhere and blocked the build (REPORT-L1.1, D1/D2):
  1. `Manifest.Entries` — the construction surface a gate/provisioning uses to build a manifest (was
     implicit; REPORT-L1.1 H3).
  2. The `open func(name string) (io.ReadCloser, error)` seam on `New` — the name→blob source docs/01 §2.3
     turns on, absent from both the contract and the (missing) helper. Chose an **injected loader** (the
     builder's Option A) over a filesystem path-convention (B) or folding bytes into `available` (C):
     it matches how `available` is already injected, keeps the router filesystem-free and unit-testable,
     and makes the swap a pure effect (`open` returns swapped bytes) rather than an OS convention the gate
     could go green over. Both froze **before any implementation exists**, so no gate learned a shape.
     Full argument: REVIEW-L1.1.md.

## Change log

*Created 2026-07-23 (empty where nothing has changed). `docs/06-AUDIT.md` §3 makes this table the **only**
legitimate path to reopening a frozen gate: a reopen is valid only when "recorded with its reason" here. The
section did not exist on 19 of 21 contracts, so the rule was unexecutable and three audits' findings had
nowhere to land (`AUDIT-FINDINGS-2026-07-23-META.md` M1). An empty table is the honest state; absence of the
table was not.*

| Date | Change | Reason |
|---|---|---|
