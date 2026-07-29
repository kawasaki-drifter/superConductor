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
| 2026-07-28 | **D0.3 runner: a mutant may mutate anything EXCEPT the gate directory of the unit it is certifying** (was: anything outside `gates/`), and mutating the unit's own gate dir is refused loudly as SELF-MUTATION. **No gate changed**; G0.3a/b/c are frozen and green. | Builder finding **F-RET-1**. The old `grep -v '^gates/'` assumed the thing a gate observes always lives outside `gates/`. `gates/retraction`'s G-RET-b observes the `RETRACTED` directives, whose entire input surface is `gates/*/CONTRACT.md`, so the anti-vacuity half of that unit had **no runnable mutant at all** — a gates/-only mutation collapsed to "changed nothing" and failed the pass. The new rule is what was always meant. Its own negative control is recorded: with the SELF-MUTATION refusal stripped, a mutant that injects `t.Fatal` into the gate under test is counted **RED** — theatre certifying nothing. `REVIEW-retraction-accept.md` §3. |
| 2026-07-28 | **D0.3 runner: the restore returns the tree to its PRE-MUTATION state (snapshot), not to HEAD.** | Consequence of the row above: with `gates/` in scope, the old "revert every dirty file to HEAD" restore would have destroyed the reviewer's in-flight contract edits. **Measured, not reasoned**: the first draft subtracted the pre-dirty set instead, and `gates/D0`'s own `g03-always-sound.sh` — which mutates `scripts/mutants.sh` — landed on a dirty copy of that script, was neither seen nor undone, and left `calibrate` reporting `SOUND` unconditionally (the runner's own fake control) live in the working tree. **G0.3c caught it.** The second draft then restored nothing on the success path because it read `git diff` after `reset --soft`, when the mutation is STAGED; `git diff HEAD` is the fix. Both errors are the reviewer's and both were caught by D0's gates, not by reading. |
| 2026-07-29 | **G0.6 ADDED — the tripwire index does not park a tripwire this round could have observed.** A new gate, not a change to a frozen one: `just tripwire`'s `unreachable-per-round` block is scanned, and every entry that does not declare `livegate` is RUN; the gate reds if one executes green. Mutants `g06-park-a-deterministic-gate` and `g06-park-on-the-index-line`. | `OPEN-FINDINGS` **24TRIP-P5**. Four deterministic content-guard gates (`TestGGOb_MaxScreeningBlocksUnsafe`, `TestGGOd_OperationalModeLiftsBlock`, `TestGGOf_GuardOfflineDegradesVisibly`, `TestGGOWireB_UnsafeOperatorFacingWithheld`) sat under a heading that says no automated round can see them, while printing `-tags gate` commands. Re-measured before accepting: rc=0 ran=1 skip=0 for all four, 2.75 s total. **Second occurrence in the same list** — `24MUT-P2` fixed it for `worthalook` and the correction sits in the recipe seven lines above the four it left behind. No mutant can catch a mislabelled index (a mutant certifies a gate; nothing owned the label), which is why the durable invariant needed a gate rather than a third correction. Placed in D0 because D0 owns the exam's own machinery, alongside G0.2c and G0.3. **Its own first draft was defeated by prose**: matching the phrase alone opened the block at a comment quoting it, and three EXECUTED tripwires were reported as offenders — the `gate/`-singular shape, in the gate written to stop mislabelling. A negative control for that now ships with it. |
| 2026-07-28 | **D0.3 runner: in a single-gate-file dir, `--verify-coverage` decides coverage per GATE (top-level `Test` function) rather than per gate FILE.** A file declaring zero `Test` functions is MISSING, never covered. | Builder finding **F-RET-2**. The fallback's premise — "with exactly one gate file there is no other gate the mutants could belong to" — is true of the *file* and false of the *gate*: `gates/retraction` is one file and two gates, and the old form would have read COVERED off a single G-RET-a mutant with **G-RET-b certified by nothing**. That is `24MUT-P2`'s own shape (honest gate, unobserved verdict) one layer up, in the function that row corrected. Measured across all 18 single-gate-file dirs before landing; the one unit newly flagged was `gates/worthalook` (**G-WAL-a had no mutant at all**), now closed. The zero-`Test`-functions clause is there because the first draft read such a file as covered off nothing — `docs/04` #3 inside the amendment written to close `docs/04` #3; **G0.3b caught it.** |
