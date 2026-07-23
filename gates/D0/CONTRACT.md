# `gates/D0` — the frozen contract

*Written by the reviewer **without reading any implementation**, on purpose: a gate written against what exists
learns the implementation's shape, which is how all fifteen of `docs/04` shipped.*

**Implement to these signatures.** The gates import the real package — **a drift means the gate does not
compile, and that is red.**

---

## `core/capability`

```go
package capability

import "context"

// Handler does the work. There is no capability without one.
type Handler func(ctx context.Context, in []byte) (out []byte, err error)

// Capability has ONLY unexported fields.
//
// Load-bearing, and the whole gate: a struct literal from another package cannot set a
// handler, so New is the ONLY door. Not "a check at startup" — a previous build had exactly
// that check, and seven phantom tools shipped and were advertised to the operator before it
// ever ran (docs/04 #3).
type Capability struct { /* unexported only */ }

// New is the only constructor.
//
//   - h is POSITIONAL and REQUIRED. New("x") is a COMPILE ERROR (not enough arguments).
//   - h == nil is refused HERE, at construction. Go cannot make nil a compile error, so this
//     is the honest limit of the claim: THE DOOR IS NARROW, NOT ABSENT.
func New(name string, h Handler) (Capability, error)

func (c Capability) Name() string

// NewRegistry takes the ledger path because `exercised` MUST survive a restart (G0.4d).
// A status that resets on restart is a liveness probe, not a ledger — and someone would be
// hand-writing a status document again by Thursday.
//
// THE LEDGER IS KEYED BY (build identity, capability name) — NOT BY NAME ALONE.
// build identity = sha256 of the RUNNING EXECUTABLE (os.Executable, hashed once here).
// The signature does not change; this is internal.
//
// Why: keyed by name alone, a later build that changes a handler but keeps the name INHERITS
// the old `exercised`. That is "bound to a name, not the artefact" (docs/04 #7) reproduced
// inside the mechanism built to prevent exactly that drift — the same defect as a trust tier
// bound to a model tag, where `ollama cp` swaps the weights under the label.
// The answer is docs/01 §2.3's answer: HASH THE ARTEFACT.
//
// Consequence, and it is correct: every rebuild resets every capability to never-fired until
// it re-proves. "This build has never actually run its report path" is precisely the fact the
// ledger exists to tell you. Restart != rebuild, so G0.4d still holds.
func NewRegistry(ledgerPath string) (*Registry, error)

type Registry struct { /* unexported only */ }

// Register takes a Capability. It never takes a name.
func (r *Registry) Register(c Capability) error

// Names is DERIVED from the registration map. There is no second list to drift from it —
// a previous build's second list carried seven names with no handlers.
func (r *Registry) Names() []string

// Invoke runs the handler and records first SUCCESS.
func (r *Registry) Invoke(ctx context.Context, name string, in []byte) ([]byte, error)

type State string

const (
	NeverFired State = "never-fired"
	Exercised  State = "exercised"
)

// Status: absent from the map == never registered. Two states, not three — "registered" is
// the precondition for appearing at all, not a state.
func (r *Registry) Status() map[string]State
```

## The ledger file — format is contract, not an implementation detail

```json
{"build": "<sha256 hex of the executable>", "exercised": ["alpha", "bravo"]}
```

Written atomically (temp + rename). **Absent or unparseable ⇒ everything is `never-fired`** — never an error
that stops the process. *A status ledger that can refuse to boot the box is worse than no status ledger.*

**Why the format is contract:** G0.4f must observe that a **foreign build's ledger is not honoured**. To observe
that, the gate has to be able to **write one**. Asking the implementation *"did you ignore it?"* would be
trusting the thing under test — the proxy problem (`docs/04` #10) that has bitten three times.

## The run contract

**`docs/05-REPO.md` §4** — `.run/address`, `.run/pids`, the topology. **Not repeated here.**

## Forbidden, tree-wide

Enforced by `gates/antipattern/`, not restated here.

---

## The three subtleties the gates check, and an implementation will likely miss

1. **`exercised` means SUCCEEDED.** A handler that ran and returned an error has **not** been exercised — it
   has never been shown to work. *"It executed" is not "it worked"* (`docs/04` #14).
2. **`exercised` survives a restart** — a durable fact about the build, not about the process.
3. **The zero value must be unregisterable.** If `Register(Capability{})` succeeds, the unexported-fields door
   has a second entrance and G0.5a is decorative.

## Change log

*Created 2026-07-23 (empty where nothing has changed). `docs/06-AUDIT.md` §3 makes this table the **only**
legitimate path to reopening a frozen gate: a reopen is valid only when "recorded with its reason" here. The
section did not exist on 19 of 21 contracts, so the rule was unexecutable and three audits' findings had
nowhere to land (`AUDIT-FINDINGS-2026-07-23-META.md` M1). An empty table is the honest state; absence of the
table was not.*

| Date | Change | Reason |
|---|---|---|
