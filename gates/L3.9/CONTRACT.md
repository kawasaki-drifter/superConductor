# `gates/L3.9` — CODE: the workspace agent (the frozen contract)

*Written by the reviewer **without reading any `services/codeagent` implementation** — none exists. Spec:
`docs/design/L3.9-L5.8-code-surface.md` (properties C1–C13); unit row `docs/02` L3.9. This owns the
**signatures**; the design doc owns the properties and is not restated here.*

**Home:** `services/codeagent` (new package, additive — `ops/conductor/ADDENDUM.md` §0: "new files and
packages wherever possible"). It imports `superconductor/services/sandbox` (L1.2, frozen, unchanged) and
nothing from `superconductor/services/knowledge` or any store/retrieval package — C3's isolation starts at
the import graph, even though the import graph is not what C3's gate certifies (see §C3 below: an absent
import is a necessary, not sufficient, witness — `docs/04` #10 forbids treating it as sufficient).

**This round gates the JAIL HALF only — C1, C2, C3, C7** (`BUILD-QUEUE.md` Q-L3.9, "jail before tenant").
C4–C6, C8–C13 are **not gated this round**; their signatures would couple to a tool-registry surface
(C4) and a change-set/apply surface (C6) that do not exist yet, and freezing them now would be inventing
two speculative, mutually-coupled surfaces before either is needed — the exact caution `gates/L3`'s
CONTRACT recorded for ANSWER/REPORT. They are recorded as holes in §Holes, to be gated the round C4's
registry lands, per the design doc's own unit order.

Every gate here observes an **effect** (a value or an OS-enforced outcome the production code produces),
never a proxy — no import checks, no regex-over-source. C1 and C2 are deterministic (`//go:build gate`).
C7, and the one shared clause of C3 that is gateable this round, need the real Seatbelt jail and are
**LIVE** (`//go:build livegate`) — same obligation as `gates/L1.2`: CI green on these is necessary and
**not** sufficient (`docs/03-METHOD.md` §4).

---

## C1 — The workspace is root-confined → `services/codeagent`

*`docs/design` C1: one directory, registered by path from the shell's picker; every later reference
resolved and confined to it; registration refuses the appliance's own state and any non-directory.*

```go
package codeagent

// Workspace is the operator's chosen folder, registered by absolute path. Nothing in this
// package ever opens Root() for WRITE — Resolve only ever answers "what real file does this
// reference name," for the mirror build (C2) and for display. The operator's own folder is
// read from, never written to, anywhere in this package; writing to it is apply's job alone
// (C6, a later unit, through a wholly different door).
type Workspace struct { /* unexported: root string */ }

// NewWorkspace registers root. It refuses:
//   - root that does not exist or is not a directory (Lstat'd, not assumed);
//   - root that, once EvalSymlinks-resolved, IS or lies under any path in forbidden, compared
//     by FILE IDENTITY (os.SameFile walking the ancestor chain) — never by string prefix. A
//     string comparison is unsound on a case-insensitive-but-case-preserving volume (the
//     default on this product's target hardware): two spellings of the SAME real directory
//     resolve, via filepath.EvalSymlinks, to two DIFFERENT literal strings, because EvalSymlinks
//     corrects a path's symlink components but not a non-symlink component's casing. A
//     registration whose only guard is "does the resolved string start with the forbidden
//     string" is exactly as blind to that as the lexical containment checks `services/knowledge`
//     names itself as "a mistake this project has now made twice" (staging_shred.go, withinDir) —
//     C1 exists so it is not made a third time, on a surface an operator (not just a sandboxed
//     job) can aim.
//   - forbidden is supplied by the CALLER (the cmd/scd wiring that knows the run dir, the store
//     path, the loadout path, the app bundle path, and ~/.superconductor) — this package does
//     not hardcode those paths, so a gate fixture supplies a fake forbidden set and production
//     wiring supplies the real one. Same shape as D0.5 taking a ledger path rather than owning one.
func NewWorkspace(root string, forbidden []string) (Workspace, error)

func (w Workspace) Root() string

// Resolve answers the REAL file a reference names, confined to Root(). ref may use `..`, a
// doubled separator, or name a path through a symlink — anywhere in the chain, leaf or
// ancestor — and the answer is still confined: Resolve resolves ref AND walks its resolved
// ancestor chain by file identity against Root()'s own identity (the same os.SameFile-walk
// C1's registration guard uses, not a string prefix on the resolved path — the case-folding
// argument above applies identically here). A ref whose resolved identity is not Root() itself
// or a descendant of it is refused — a symlink INSIDE the workspace pointing outside is refused
// for this reason, for read and for write alike, because Resolve is the only door either a
// reader or a future writer (C4, C6) goes through to turn "a reference" into "a real path."
//
// A ref that does not exist yet is not refused for that reason alone — Resolve must still answer
// a path for a file an edit (C4) is about to CREATE — but every path COMPONENT ABOVE the missing
// leaf must already exist and resolve inside Root(), or the reference names nothing this
// workspace could ever contain.
func (w Workspace) Resolve(ref string) (string, error)
```

**Forbidden:** a containment check against the RAW (unresolved) string; a containment check that compares
resolved strings rather than file identity; a `NewWorkspace` that accepts a root inside `forbidden` because
the two spellings differ only in case; a `Resolve` that returns a path without confirming containment
AFTER resolving every symlink in the chain, not just the leaf.

---

## C2 — The agent works in a mirror, never in the operator's folder → `services/codeagent`

*`docs/design` C2: a per-session, appliance-owned copy, size-capped (never half-mirrored), every tool
effect lands there, removed on session end, swept at boot, swept by zeroize alongside the compute
plaintext root.*

```go
package codeagent

// Mirror is a per-session, appliance-owned copy of a Workspace. It takes its base directory
// from the CALLER — exactly the sandbox package's WithWorkBase shape, and for the same reason:
// the caller (cmd/scd, a later round) owns the run-dir tree that boot-sweep and zeroize already
// reach, and Mirror must land inside it rather than inventing a second destroyable location
// (services/sandbox's own doctrine: "the jail is not the shredder" — this package is not the
// shredder either). Mirror itself gates only its OWN lifecycle (built, isolated, closed); the
// boot-sweep and zeroize REACH are the wiring round's obligation, recorded as a hole below, the
// same way WithWorkBase's reciprocal destroy obligation is cmd/scd's, not services/sandbox's.
type Mirror struct { /* unexported */ }

// NewMirror builds base as a copy of ws.Root(). base must be a caller-supplied, already-existing
// EMPTY directory (an empty base is refused — same "the door is narrow, not absent" shape as
// WithWorkBase's non-empty-base requirement). If ws.Root()'s total byte size exceeds maxBytes,
// NewMirror refuses IN PLAIN WORDS and creates NOTHING under base — never a partial copy a caller
// could mistake for a complete one.
func NewMirror(ws Workspace, base string, maxBytes int64) (*Mirror, error)

func (m *Mirror) Root() string

// WriteFile and Remove are the mirror-local effects every later tool (C4) and check (C7) is built
// from. Both confine rel to Root() by the SAME rule as Workspace.Resolve (identity-walked, not
// string-prefixed) — a mirror is a workspace copy, and inherits C1's confinement, not a weaker one.
func (m *Mirror) WriteFile(rel string, data []byte) error
func (m *Mirror) Remove(rel string) error

// DigestTree reports a content digest per path relative to root, used to compare the operator's
// REAL folder against this mirror (the "byte-identical until apply" property) and, later, as the
// base-digest half of a change-set (C6).
func DigestTree(root string) (map[string]string, error)

// Close removes the mirror's own tree under base. It is Mirror's own obligation — unlike
// WithWorkBase's runner, which deliberately does NOT remove a caller-supplied base, Mirror's
// content is never mission-derived plaintext (C3: no corpus route exists to put any there), so
// there is no TRACKB-SEAL-shaped overwrite obligation on it; a plain removal is the honest state
// an ended session leaves (C13). Idempotent: closing twice is not an error.
func (m *Mirror) Close() error
```

**Forbidden:** a `NewMirror` that copies part of an over-cap workspace before refusing; a `WriteFile`/
`Remove` that reaches outside `Root()` via a symlink planted inside the mirror; a `Close` that leaves any
file behind; any mirror-mutating method with a second constructor around `NewMirror`'s cap check.

---

## C3 — Code has no route to the corpus → `services/codeagent`

*`docs/design` C3: no retrieval tool, no store handle, no library read reachable from the Code path; the
jail profile denies the store paths; no corpus text may enter a Code prompt, event, envelope, mirror file
or change-set.*

**This property has two witnesses, gated at different points, and NEITHER is sufficient alone.**

1. **The type-surface witness (gated THIS round, `//go:build gate`).** Every exported function and method
   in `services/codeagent` that exists after this round — `NewWorkspace`, `Workspace.Resolve`,
   `NewMirror`, `Mirror.WriteFile`, `Mirror.Remove`, `DigestTree`, `NewCheckRunner`, `RunCheck` — takes and
   returns only: strings, byte slices, numbers, `context.Context`, `time.Duration`, and this package's own
   types. None takes a `grounding.KnownSet`, a store handle, a chunk id, or anything from
   `superconductor/services/knowledge` or `superconductor/api/grounding` — **there is no door shaped to
   admit one.** This is a door-shape check (the `NewTool`/`Capability{}` precedent — the constructor is
   narrow, not merely monitored), not an import-graph proxy: it inspects the actual callable signatures the
   package exports, which is the surface a caller — including a future, compromised one — would have to go
   through, not a claim about what the current source happens to `import`.
2. **The jail-enforcement witness (gated THIS round, `//go:build livegate`, shared with C7's G-C7-store
   clause below).** A direct attempt, from inside a real `RunCheck` run, to open a canary planted in a
   fixture "store" sibling directory — never named to the mirror, never passed to `RunCheck` — fails BY
   EFFECT (the open call itself is denied), and the canary's bytes never appear in the check's `Result`.
   This is `gates/L1.2`'s G1.2j pattern, re-run against the workspace profile C7 builds.

**Deliberately NOT gated this round, and recorded as a hole:** the full bait — *"a scripted model that
tries every tool and every path spelling to reach [the canary] never surfaces it anywhere on the Code
path"* — needs tools to try (C4), which this round does not build. Gating a narrower slice of it now and
calling the property proven would be exactly the thing `docs/04` #2 and this prompt's own history warn
against (two of three gates in one past round went green on a property their author could not yet observe
in full). §Holes below carries it forward to the round C4 lands, with this reason.

**Forbidden:** any exported `services/codeagent` signature whose type could carry a store handle, a
chunk id, or corpus text, even unused; a canary read that is asserted DENIED by catching the package's own
exception inside the probe rather than observing the `Result` the production `RunCheck` returns.

---

## C7 — Checks run in the jail, from a closed enum → `services/codeagent`

*`docs/design` C7: `run_check` takes a `check_id` that is a schema enum (off-list unconstructable); the
allow-list is the second line (the L0.3 pattern — `gates/L0` §L0.3: "the allow-list must refuse an id that
is PRESENT in the map but not allowed"). v1 enum: `python.syntax`, `python.unittest`, `python.run`, through
the bundled interpreter. The jail is L1.2's, with a workspace profile: read = mirror + interpreter, write =
mirror, network denied, no store, no model runtime; wall/memory/output limits all required non-zero.*

```go
package codeagent

import (
	"context"

	"superconductor/services/sandbox"
)

// CheckID is the closed set. The schema enum (the wire's job, a later round) is the FIRST line —
// off-list unconstructable. checkAllowList, read by RunCheck, is the SECOND, and it must refuse
// an id that is PRESENT in the switch/map below but not on the allow-list — an allow-list tested
// only against an id ABSENT from the map is `docs/04` #9's vacuous guard, verbatim.
type CheckID string

const (
	PythonSyntax   CheckID = "python.syntax"
	PythonUnittest CheckID = "python.unittest"
	PythonRun      CheckID = "python.run"
)

// NewCheckRunner returns the L1.2 jail, UNCHANGED (`superconductor/services/sandbox.NewRunner`,
// frozen, `gates/L1.2` unamended). RunCheck gets the workspace profile — read = mirror +
// interpreter, write = mirror — not by a new Seatbelt profile, but by calling the EXISTING
// `Runner.Run(ctx, code, corpusDir, scratchDir, lim)` with corpusDir == scratchDir == the
// mirror's own root: the frozen profile already unions the two read allowances and keeps the
// one write allowance, so pointing both at one directory yields exactly read=mirror+interpreter,
// write=mirror, with zero new sandbox code and zero amendment to a frozen contract.
func NewCheckRunner() (sandbox.Runner, error)

// RunCheck runs id against scriptRel — a mirror-relative path, confined by the SAME rule as
// Workspace.Resolve (C1), never interpolated into a command line — through runner, inside
// mirror, bounded by lim. The Python wrapper RunCheck hands to runner.Run is fixed PER CheckID;
// scriptRel's bytes are a path argument to that fixed wrapper, never text that becomes code.
// An id outside the allow-list is refused BEFORE runner.Run is called, even for an id that is a
// syntactically valid CheckID the switch recognizes but the allow-list does not carry — the
// second line, named above, actually run.
func RunCheck(ctx context.Context, runner sandbox.Runner, id CheckID, mirror *Mirror, scriptRel string, lim sandbox.Limits) (sandbox.Result, error)
```

**Forbidden:** an allow-list whose only gate ran against an id absent from the recognized set; a
`RunCheck` that builds its Python wrapper by string-concatenating `scriptRel` into source text rather than
passing it as a fixed wrapper's argument; a `RunCheck` that calls `runner.Run` with a `scratchDir` distinct
from `mirror.Root()` (reopening a second writable area outside the mirror); a `RunCheck` that lets any
`Limits` field default to zero (the same refusal `sandbox.NewRunner`'s own contract already requires of its
caller — RunCheck does not get to be the caller that forgets it).

---

## §Holes — recorded, not invented around

1. **C3's tool-dependent bait** ("a scripted model that tries every tool and every path spelling") is
   deferred to the round C4's tool registry lands. The two witnesses gated this round (§C3 above) are real
   but partial; neither should be read as having proven the full property.
2. **C2's boot-sweep and zeroize reach** are cmd/scd wiring obligations (the `WithWorkBase` shape), not
   something `services/codeagent` alone can discharge or this round's deterministic gate can observe
   without that wiring existing. Deferred to the wire round (`docs/design` "Units and order," step 3).
3. **C4 (tool registry), C5 (untrusted file content), C6 (change-set + apply), C8 (envelope kind/class),
   C9 (record-before-serve), C10 (wire event shape), C11 (model binding), C12 (status reporting), C13
   (session bound)** are not gated this round. Their signatures are not frozen here for the reason given in
   the header: C4 and C6 are coupled surfaces that do not yet need to exist, and freezing them before C1–C3
   land risks the two-speculative-surfaces mistake `gates/L3`'s CONTRACT already named once. Gated in order,
   the round each lands, per `docs/design`'s own unit sequence.

## Change log

*Created 2026-10-11 (empty where nothing has changed yet — see `gates/L1.2`/`gates/L2.1` for why an empty
table, not the table's absence, is the honest state of a freshly-frozen contract).*

| Date | Change | Reason |
|---|---|---|
