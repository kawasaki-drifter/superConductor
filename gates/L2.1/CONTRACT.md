# `gates/L2.1` — the Envelope: the frozen contract

*Written by the reviewer **without reading any implementation**. `docs/01-ARCHITECTURE.md` §7.0 owns the
concept; this owns the signatures. Not repeated: read §7.0 first.*

**This is the core's public API.** In the previous build it was the one decision made right first time, and the
only reason the layering held for a month while everything around it drifted. **Design it before any service.**

---

## `api/envelope`

```go
package envelope

import (
	"encoding/json"
	"time"
)

// Kind — what this entry IS. A closed set in the core.
//
// A pack may add kinds (detection, utterance, …). The core's four are the record of the
// system's own acts: what it was asked, what it answered, what it reported, what it computed.
type Kind string

const (
	Question    Kind = "question"
	Answer      Kind = "answer"
	Report      Kind = "report"
	Computation Kind = "computation"
	// Code — the workspace agent's result (L3.9, added 2026-10-11 on the `surface/code` branch;
	// `docs/02` L3.9/L2.1 change log). A fifth act the core records about itself: what it changed in
	// an operator's folder, through the mirror/change-set discipline `gates/L3.9` owns. Never
	// `Measured` — `services/codeagent.NewEnvelope` is the only constructor that ever stamps this
	// Kind, and it hardcodes `Inferred` (see `gates/L3.9/CONTRACT.md` §C8); nothing in THIS package
	// enforces that pairing, same as `Computation`/`Computed`'s pairing is caller discipline, not a
	// core-level rule — `New`'s own refusal is unchanged: an unknown Kind still refuses.
	Code Kind = "code"
)

// Class — the provenance class. MANDATORY on every envelope.
//
// docs/00-PRODUCT.md §3: "Provenance classes never launder." This is where that is enforced,
// and it is enforced by the class being REQUIRED and IMMUTABLE — an entry with no class could
// be silently cited as anything.
type Class string

const (
	// Measured — drawn from the corpus and citable.
	Measured Class = "measured"
	// Inferred — the model's reasoning over measured material.
	Inferred Class = "inferred"
	// Computed — produced by ad-hoc code in the sandbox (docs/01 §8).
	// "An ad-hoc result can never be silently cited in a report as a grounded observation."
	Computed Class = "computed"
	// Ungrounded — general reasoning with nothing to cite (docs/01 §7).
	// "Explicitly marked 'general reasoning — not grounded in your data'."
	// The policy is NEITHER refuse NOR fabricate: answer, and say so.
	Ungrounded Class = "ungrounded"
)

// Producer — what made this, and therefore what the operator is trusting.
//
// PromptVersion is here because a prompt edit is an AI-behaviour change: prompts are
// versioned artifacts in api/prompts/, never string literals, and the version is logged in
// every answer's provenance (docs/02 S.6).
type Producer struct {
	Model         string `json:"model"`
	Tier          string `json:"tier"`
	PromptVersion string `json:"prompt_version"`
}

// Envelope — the record's entry type.
//
// GENERIC ONLY. No position, no geo, no CoT, no sensor pose, no domain vocabulary of any
// kind. Those are pack concerns (docs/00 §4) and they go in Domain.
type Envelope struct {
	ID       string                     `json:"id"`
	Time     time.Time                  `json:"time"`
	Kind     Kind                       `json:"kind"`
	Class    Class                      `json:"class"`
	Producer Producer                   `json:"producer"`
	Body     []byte                     `json:"body"`
	Links    []string                   `json:"links,omitempty"`
	Domain   map[string]json.RawMessage `json:"domain,omitempty"`
}

// New validates and constructs. It is the only door — same reasoning as core/capability.
//
// Refuses: an unknown Kind, an unknown Class, a ZERO Class, a zero Time, an empty ID.
func New(id string, t time.Time, k Kind, c Class, p Producer, body []byte) (Envelope, error)

// Validate is what the store calls on the way in. Same rules as New.
func (e Envelope) Validate() error
```

## `Domain` is OPAQUE TO THE CORE — this is the whole seam

**No L0–L3 package may read inside `Domain`.** It is carried verbatim for round-trip fidelity and inspected
only by the pack that owns its key.

**The rule that makes this decidable** (`docs/01` §4): ***if a core package needs a domain fact, the fact is
generic and was misclassified. Promote it, and let the pack map onto it.*** *"Does the core need it?"* **is**
the generic/domain classifier — use it rather than arguing.

> **This gate exists because the previous build's equivalent check measured *imports*, while the coupling was
> stringly-typed.** The core knew the domain through JSON tags and a private struct that re-implemented the
> pack's contract verbatim — **so a green check certified a regression**, and the refactor that caused it had
> moved the dependency from *visible* (an import) to *invisible* (a duplicated contract). `docs/04` #10.
> **G2.1a observes the read, not the import.**

## Forbidden in this package

- **No `Position`, `Lat`, `Lon`, `Alt`, `Geo`, `CoT`, `Sensor`, `Track`** — or any other domain vocabulary.
- **No confidence score.** The class carries the epistemic status; a float invites laundering
  (`inferred, 0.91` reads as measured to a tired operator at 0300).
- **No relabelling.** A Class is fixed at construction. `Class` and `Kind` stay **plain exported fields** so
  the Envelope marshals as a plain JSON value (the wire format needs this) — immutability is therefore enforced
  **not** by unexported fields but by **G2.1g: no core package may assign `.Class`/`.Kind` after
  construction**, scanned as an effect exactly as G2.1a scans domain reads. `New` is the only place the fields
  are set, and it lives in `api/envelope`, which the scan excludes.

  *Reopened 2026-07-19 (change log). The prior wording — "no setter and no exported field write path" —
  contradicted this same struct's exported `Class` field, and the gate enforcing it looked only for a `Set…`
  method, so `e.Class = X` laundered straight through. Option C (Dave): keep the plain struct, move the guard
  from the method name to the assignment effect.*

## Change log

*Created 2026-07-23 (empty where nothing has changed). `docs/06-AUDIT.md` §3 makes this table the **only**
legitimate path to reopening a frozen gate: a reopen is valid only when "recorded with its reason" here. The
section did not exist on 19 of 21 contracts, so the rule was unexecutable and three audits' findings had
nowhere to land (`AUDIT-FINDINGS-2026-07-23-META.md` M1). An empty table is the honest state; absence of the
table was not.*

| Date | Change | Reason |
|---|---|---|
| 2026-10-11 | **Added `Code Kind = "code"` to the core's closed set.** The unknown-kind refusal (`New`/`known`) is unchanged; a new G21 case (`g21_code_kind_test.go`) asserts `code` is now accepted and `"detection"` still is not, so the amendment is proven additive rather than a widening. | `docs/02-DELIVERABLES.md` L3.9 row + 2026-10-11 change-log row: *"the kind-set amendment is recorded here so the reviewer may extend `gates/L2.1` with a stated reason instead of routing a new result through an existing kind."* `gates/L3.9/CONTRACT.md` §C8. |
