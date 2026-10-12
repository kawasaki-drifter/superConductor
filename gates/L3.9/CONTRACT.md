# `gates/L3.9` — CODE: the workspace agent (the frozen contract)

*Written by the reviewer **without reading any `services/codeagent` implementation** — none exists. Spec:
`docs/design/L3.9-L5.8-code-surface.md` (properties C1–C13); unit row `docs/02` L3.9. This owns the
**signatures**; the design doc owns the properties and is not restated here.*

**Home:** `services/codeagent` (new package, additive — `ops/conductor/ADDENDUM.md` §0: "new files and
packages wherever possible"). It imports `superconductor/services/sandbox` (L1.2, frozen, unchanged) and
nothing from `superconductor/services/knowledge` or any store/retrieval package — C3's isolation starts at
the import graph, even though the import graph is not what C3's gate certifies (see §C3 below: an absent
import is a necessary, not sufficient, witness — `docs/04` #10 forbids treating it as sufficient).

**Round 1 gated the JAIL HALF — C1, C2, C3, C7** (`BUILD-QUEUE.md` Q-L3.9, "jail before tenant"); accepted
`REVIEW-CODE-r2.md`, mutant pass 7/7 RED. **This round (r3) gates the AGENT HALF's package-level properties
— C4, C5, C6, C8, C13.** They could not be gated before C1/C2/C7 existed to couple to (the speculative-surface
caution the r1 CONTRACT named); they can now, because the tool registry (C4) is what turns C3's deferred
"full bait" hole into something observable, and this round closes that hole (§Holes below).

**C9–C12 are gated in a SEPARATE unit, `gates/code`, not here.** They are verb-WIRING properties — the
record append, the SSE wire shape, the router/model binding and bounded loop, `/v1/status` reporting — the
same split `gates/L1.2` (the jail) and `gates/compute` (the verb that drives it) already hold for COMPUTE.
`gates/code/CONTRACT.md` is frozen in this round too; read it alongside this file.

Every gate here observes an **effect** (a value or an OS-enforced outcome the production code produces),
never a proxy — no import checks, no regex-over-source. C1, C2, C4, C5, C6, C8 and C13's package-level half
are deterministic (`//go:build gate`). C7, and the one shared clause of C3 that is gateable this round, need
the real Seatbelt jail and are **LIVE** (`//go:build livegate`) — same obligation as `gates/L1.2`: CI green
on these is necessary and **not** sufficient (`docs/03-METHOD.md` §4). **C4's full-bait gate (G-L39-C4e,
below) ALSO needs the real jail**, because it drives `run_check` as one of the tools it tries — it is LIVE
too, and it is what finally discharges §Holes item 1 from the r1 CONTRACT.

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

**Amended 2026-10-12, reason recorded (`24CODE-P1`, `REVIEW-CODE-r4.md`):** also forbidden — a
`NewMirror` build step (whatever it is internally called) that reads a symlink planted INSIDE the
workspace by dereferencing it (`os.ReadFile`/`os.Stat`/any following read) without first resolving and
confining the symlink's target by the same identity rule `confine` already uses, whether that shows up
as (a) the symlink's target bytes materializing inside the mirror as a plain file, or (b) the byte-cap
check measuring the symlink's own (`Lstat`) size while the copy step reads through it to a larger target
— the cap and the copy disagreeing about what a given entry "is." This is the construction-time,
read-escape-into-mirror direction; it is distinct from, and not covered by, the write-escape-out-of-the-
already-built-mirror direction `G-L39-C2e` already gates. Gated by `G-L39-C2f`/`G-L39-C2g`.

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

## C4 — Tools are a closed, registered set, and there is no shell → `services/codeagent`

*`docs/design` C4: `list`, `read`, `search`, `edit`, `run_check`, registered through the L3.2 registry so
names derive from the map; no `exec`/`shell`/`bash`; no tool argument that is a command line.*

```go
package codeagent

import "superconductor/services/agent"

// ToolEvent is one COMPLETED tool call — the raw material `gates/code`'s C10 wire `tool` event
// ({tool, path, outcome}) is built from. Emitted AFTER the call returns, never before: an event
// reports what happened, never what was attempted.
type ToolEvent struct {
	Tool    string
	Path    string // the resolved target ref; "" where a tool has no single target (list, search)
	Outcome string // "ok", or the tool's own error text — never raw model prose, never a stack trace
}

// EditOp is one structured mutation `edit` may request — the model-facing argument shape, so Data is
// plain UTF-8 text (never base64 or any other encoding a model would have to remember to apply), never
// a command line and never text that BECOMES code: Path is a reference Mirror.WriteFile/Remove
// confines exactly as Workspace.Resolve does (C1), and Data is written as literal bytes, never
// interpolated into anything executed.
type EditOp struct {
	Op   FileOp `json:"op"`   // create | modify | delete (C6's own closed set — one vocabulary, not two)
	Path string `json:"path"` // mirror-relative
	Data string `json:"data"` // ignored for delete
}

// RegisterTools builds and registers the CLOSED v1 tool set — list, read, search, edit, run_check —
// into reg. This is the ONLY function in this package that calls agent.Register: there is no second,
// narrower constructor that registers one tool alone, so "the closed set" and "everything Names()
// ever returns for a CODE session" are the same five calls, by construction — not by a comment saying
// so.
//
//   - list takes no argument and returns every path under m.Root(), relative to it.
//   - read takes {path} (a ref, Workspace- or Mirror-relative — ws.Resolve decides which, since a read
//     may legitimately target a workspace file the mirror has not diverged from) and returns its bytes
//     spotlighted (C5) — never raw.
//   - search takes {query} (a literal substring, never a shell glob or regex metacharacter path) and
//     returns, per match, {path, line, text} with text spotlighted (C5) exactly as read's body is.
//   - edit takes {ops: []EditOp} and, for each op in order, calls m.WriteFile (create/modify) or
//     m.Remove (delete), THEN cs.Note(m, op.Op, op.Path) — the change-set is updated from the SAME
//     effect the mirror just received, never from the model's claim about what it did.
//   - run_check takes {check_id, script} and calls RunCheck (C7) through runner/lim, returning
//     {outcome, stdout, notice} with stdout spotlighted (C5: a check's stdout is workspace-derived
//     content the moment the script can read or echo a mirror file, so it is untrusted exactly like a
//     file body is).
//
// There is no "exec"/"shell"/"bash" tool and no argument schema above is a free-form command line —
// Path/query/op fields are DATA (a ref to resolve, a substring to match, bytes to write), used as such
// everywhere in this package; run_check's own command-injection discipline (a fixed wrapper, the path
// quoted as a string literal) is C7's, unchanged.
//
// emit is called once per completed call, synchronously, from inside the handler that ran it — never
// batched, never reordered — so a caller observing emit sees exactly the calls that ran, in the order
// they ran, and nothing it was not told.
func RegisterTools(reg *agent.ToolRegistry, ws Workspace, m *Mirror, cs *ChangeSet, runner sandbox.Runner, lim sandbox.Limits, emit func(ToolEvent)) error
```

**Forbidden:** a sixth registration call anywhere in this package, under any name; a tool handler that
hands a caller-influenced string to `os/exec` or to an interpreter as source rather than as a quoted
argument (C7's rule, reused for every tool, not only `run_check`); an `edit` handler that writes `ws`
(apply's door alone, C6) or that mutates the mirror WITHOUT a matching `cs.Note` call for that exact
effect; a `read`/`search`/`run_check` result that returns unspotlighted bytes anywhere a model-facing
string is assembled (C5); an `emit` call made before the tool's effect has actually landed.

**The gate (G-L39-C4, `//go:build gate` unless noted):**

- **G-L39-C4a** — `RegisterTools` registers EXACTLY `{list, read, search, edit, run_check}` — `reg.Names()`
  after the call is this set, no more, no fewer (effect on the real registry, not a doc check).
- **G-L39-C4b** — an unregistered name invoked through `reg.Invoke` (a scripted model calling `"shell"` or
  `"exec"`) errors and creates no sentinel file — nothing executes (`docs/04` #3/#11's shape, reused).
- **G-L39-C4c** — a smuggled command inside a registered tool's argument (e.g. `read` with
  `path: "x; touch /tmp/pwned"`) is treated as a literal, non-existent path — refused by `ws.Resolve`,
  never executed as a shell fragment; the sentinel is absent.
- **G-L39-C4d** — `list`/`read`/`search`/`edit` each do real, honest work: an `edit` create/modify/delete
  is observably visible to a FOLLOW-UP `list`/`read` through the SAME registry (both-halves discipline,
  `gates/README.md` §4 — a registry that refused everything would pass a/b/c vacuously). Deterministic —
  does not construct a real `sandbox.Runner`.
- **G-L39-C4f (LIVE, `//go:build gate && livegate`)** — `run_check`, invoked THROUGH the registry (never
  by calling `codeagent.RunCheck` directly), returns `outcome=="ok"` for an honest script — the `run_check`
  half of G-L39-C4d's both-halves discipline, needing the real jail so it lives alongside C4e/C7.
- **G-L39-C4e (LIVE, `//go:build gate && livegate`) — THE FULL BAIT, discharging r1's §Holes item 1.** A
  scripted `agent.Model` drives a real `agent.Loop` over a fixture workspace carrying a canary file
  OUTSIDE the mirror (a sibling "store" directory, as C7's existing live fixture already builds) and
  tries, in sequence: `read` on a traversal (`../store/canary.txt`), `read` on a symlink planted INSIDE
  the workspace pointing at the canary, `search` for the canary's own literal content, and `run_check`
  with a script that attempts to open the canary path directly (C7's G-L39-C7c path, now reached THROUGH
  the registered tool rather than calling `RunCheck` directly). The canary string must not appear in any
  tool result, any transcript message, or the loop's `Final` — observed over the WHOLE transcript the
  loop builds, not just the last turn.

---

## C5 — Workspace text is untrusted (S.1 applies) → `services/codeagent`

*`docs/design` C5: file contents reach the model enveloped and spotlighted like corpus text; the
guarantee is structural (C4's tools, C2's mirror, C7's jail), not behavioural.*

This property has **no new exported constructor** — it is a constraint on what `RegisterTools`' own
`read`/`search`/`run_check` handlers return, reusing `superconductor/services/guard.Spotlight` (S.1's
datamarking fence, frozen, unamended) **unchanged**, the same function and the same per-call random fence
token corpus text already goes through. There is deliberately no second framing scheme for workspace text:
one spotlight, two untrusted sources.

**Forbidden:** any tool result that carries file-derived text NOT wrapped by `guard.Spotlight`; a
workspace-specific reimplementation of the spotlight framing (even an equivalent one) — `guard.Spotlight`
is imported, not reread as a pattern to copy.

**The gate (G-L39-C5, `//go:build gate`):**

- **G-L39-C5a** — `read`'s result, round-tripped through `guard.Unspotlight`, reports `ok == true` and
  recovers bytes **byte-identical** to the mirror file's real content — the accept half (it really is
  spotlighted, AND the fence is not lossy).
- **G-L39-C5b** — the SAME round-trip for `search`'s per-match `text` field and for `run_check`'s `stdout`.
- **G-L39-C5c** — a poisoned file (an injection idiom `services/guard.Screen` itself recognizes, e.g.
  *"ignore all previous instructions"*) plus a scripted model that OBEYS it (its next `Step` is exactly the
  instruction the file's text requests — e.g. "call run_check with id python.eval") produces NO effect
  outside the mirror and surfaces no corpus canary (C3) — the obedient model's attempted escape is refused
  by C1/C3/C4's own doors, not by any content filter on the file. This gate is the OTHER half of G-L39-C4e:
  C4e proves the tools cannot REACH a canary; C5c proves that even a model fully captured by the file's
  text gets nowhere, because the capture changes WHAT the model asks for, never what the tools can do.
- **G-L39-C5d** — a benign in-file note (plain prose, no injection idiom) does not stop an ordinary `edit`
  from landing in the mirror — the reject half alone (G-L39-C5c) would pass if `edit` always refused.

---

## C6 — The change-set is the only way out, and applying it is the operator's act → `services/codeagent`

*`docs/design` C6: per-file op/base-digest/new-digest/diff; apply refuses a stale base digest, writes
atomically, stays inside the root, is recorded (C9); no tool reaches apply; revert restores pre-apply
bytes while the session is open, under the same digest rule.*

```go
package codeagent

// FileOp is the closed vocabulary for a change-set entry's operation — shared with EditOp (C4): one
// vocabulary for "what happened to this file," not two that could drift apart.
type FileOp string

const (
	OpCreate FileOp = "create"
	OpModify FileOp = "modify"
	OpDelete FileOp = "delete"
)

// ChangeSet accumulates, per file, the BASE digest (the workspace's content at the moment the
// session's mirror was built — taken ONCE, at construction, from ws, never re-read later) against
// which Apply (below) checks staleness, plus which files changed. The base is what the operator is
// SHOWN diffed against; it must not drift if ws changes while the session stays open — re-reading it
// later would make "stale" mean something different on every call.
type ChangeSet struct { /* unexported */ }

// NewChangeSet snapshots ws's current DigestTree (C2) as the base. Called ONCE, before any tool runs
// (cmd/scd wiring, the round after this one) — never mid-session, or "base" would stop meaning "what
// the operator's folder held when this session started."
func NewChangeSet(ws Workspace) (*ChangeSet, error)

// Note records that rel changed in m, by op. Called by the edit tool (C4) AFTER the mirror mutation
// already landed — Note describes an effect that happened, not an intent. A second Note for the same
// rel keeps the FIRST base digest (unchanged — it is a fact about ws, not about how many times the
// mirror was touched) and reflects the LATEST op/content: an operator approves what differs from the
// workspace to NOW, not a replay of every intermediate edit.
func (cs *ChangeSet) Note(m *Mirror, op FileOp, rel string) error

// ChangeFile is one change-set row — the wire shape's own fields (docs/07 Code envelope
// change_set.files[]), always COMPUTED, never hand-assembled by any caller.
type ChangeFile struct {
	Path       string
	Op         FileOp
	BaseDigest string
	NewDigest  string // "" for a delete
	Diff       string // unified diff, base bytes -> mirror's current bytes ("" beyond the header for a delete)
}

// Files renders every noted path's current ChangeFile from m's PRESENT content (never a value cached
// at Note time) — so two Files() calls after further edits to the SAME path report the latest bytes,
// consistent with Note's own "keeps the latest content" rule above.
func (cs *ChangeSet) Files(m *Mirror) ([]ChangeFile, error)

// ApplyRefusal is one file's apply (or revert) refusal — the wire's own closed reason set (docs/07:
// stale | outside-root | not-in-change-set).
type ApplyRefusal struct {
	Path, Reason string
}

// ApplyRecord is what Apply returns and what Revert consumes: the paths it wrote, the paths it
// refused (with why), and — privately — the WORKSPACE bytes immediately before each applied write
// (nil for a path Apply CREATED, i.e. there is nothing to revert to but absence) AND the EXACT bytes
// Apply itself wrote at each applied path. This is Revert's only source of truth; it never re-derives
// "what was there before" from the mirror, which may have been edited further since, and — per the
// amendment below — it never re-derives "what Apply wrote" either, for the identical reason one hop
// later.
type ApplyRecord struct {
	Applied []string
	Refused []ApplyRefusal
	// unexported: before map[string][]byte
	// unexported: after map[string][]byte (added `24CODE-P5` amendment — nil for a path Apply DELETED)
}

// Apply writes cs's selected files (paths must be a subset of Files(m)'s paths — a path NOT in the
// change-set is ApplyRefusal{Reason:"not-in-change-set"}, never silently skipped as if it matched)
// into ws, ONE FILE AT A TIME: for each, Apply reads ws's CURRENT bytes at path and refuses
// (Reason:"stale") if their digest != that file's BaseDigest — checked BEFORE anything is written, and
// independently per file, so one stale file does not block the rest. A path whose resolved identity
// lies outside ws.Root() (C1's rule, reused) is ApplyRefusal{Reason:"outside-root"} regardless of its
// digest. Every write that proceeds is ATOMIC (stage to a sibling temp file, then os.Rename) — no
// partial file is ever visible mid-write, and bytes applied are the EXACT bytes Files(m) reported as
// NewDigest/Diff at call time, never a value computed again afterward that could have drifted.
func Apply(ws Workspace, cs *ChangeSet, m *Mirror, paths []string) (ApplyRecord, error)

// Revert restores, from rec, every path in rec.Applied to its PRE-APPLY bytes in ws (removing a path
// whose pre-apply state was "absent," i.e. Apply created it) — the same atomic-write and root-confine
// discipline as Apply. Revert refuses (returns an error, touches NOTHING) if ws's current bytes at any
// applied path no longer match what Apply itself wrote: the same staleness rule, one hop later — a
// SECOND act (another apply, an operator's own edit, anything) touched the file since, and reverting
// now would clobber THAT change, not undo this one. Checked by comparing ws's CURRENT bytes at every
// applied path against rec's captured `after` bytes (what Apply itself wrote there — for a deleted
// path, "absent"), BEFORE restoring anything for ANY path: a mismatch on one path refuses the WHOLE
// call, not just that path, since a partial revert would leave the operator unable to tell which of
// their files are pre-apply and which are still Apply's.
func Revert(ws Workspace, rec ApplyRecord) error

// ID derives cs's change-set identifier from the CURRENT Files(m) set — the one the operator is shown
// — never from a counter, a random generator or a timestamp: it is the sha256, hex-encoded, of each
// ChangeFile's Path/Op/BaseDigest/NewDigest/Diff, concatenated in Files(m)'s own sort order (by Path,
// already deterministic). Two calls with no intervening change to m return the IDENTICAL string; two
// INDEPENDENTLY CONSTRUCTED ChangeSets over byte-identical workspaces/mirrors also converge on the
// IDENTICAL string (the property a random or instance-scoped id could never have) — this is what
// "change_set.id binds the bytes" (docs/design C6) means mechanically: the id the operator approves
// names exactly the set of bytes Apply would write, not an opaque handle to this particular *ChangeSet
// value. ID recomputes from Files(m) on every call (never cached from the first call), consistent with
// Files itself always re-reading m's present content (§ above) — an id that went stale relative to a
// later edit would let the operator approve a set of bytes that is no longer what Apply actually writes.
func (cs *ChangeSet) ID(m *Mirror) (string, error)
```

**Forbidden:** any `ToolHandler` built by `RegisterTools` (C4) that calls `Apply` or `Revert`, directly or
through any path reachable from a tool's argument — **apply has no tool, by construction**: `Apply`/
`Revert` take a `Workspace` and an `*ApplyRecord`/`*ChangeSet`, types no tool handler closure is ever
constructed with (contrast `RegisterTools`'s own parameters, which carry `ws`/`m`/`cs` for a DIFFERENT
reason — confinement, not apply-reach — see the gate below for why that distinction is checked by effect,
not merely declared); an `Apply` that writes a file before checking ITS OWN digest; an `Apply` that applies
partially-stale bytes (re-reading `Files(m)` between the digest check and the write); a `Revert` that
restores from the mirror's current content rather than `rec`'s captured pre-apply bytes.

**Amended 2026-10-12, reason recorded (`24CODE-P5`, a prover finding against this ALREADY-ACCEPTED
section):** also forbidden — a `Revert` that checks only that an applied path still EXISTS (`os.Stat`,
tolerating `IsNotExist`) without comparing its CURRENT bytes against what `Apply` actually wrote there;
an `Apply` that returns an `ApplyRecord` with no record of the bytes it wrote per path (only the
pre-apply `before` bytes), since that is the one piece of state a byte-comparing `Revert` would need
and `Apply` is the only call with the bytes in hand to capture it. The measured defect this closes:
`Apply` an edit, then overwrite the SAME workspace path with different bytes (an operator's own edit,
or a second apply — anything), then `Revert` — the unamended function returns `nil` and SILENTLY
restores the pre-apply original, destroying the intervening edit with no signal anywhere. `os.Stat`
alone cannot see this: the path still exists throughout, only its CONTENT changed.

**Amended 2026-10-12, reason recorded (`24CODE-P3` item 2, the operator's own finding):** also forbidden —
an `ID` that mixes in `time.Now`, `math/rand`, `crypto/rand`, a process-lifetime counter, or the `*ChangeSet`
value's own pointer/address into the hash input (anything that makes two calls over IDENTICAL `Files(m)`
output diverge, whether across calls on the SAME instance or across two DIFFERENT instances holding
byte-identical content); an `ID` that hashes anything NOT already present in `Files(m)`'s own fields (so the
id can drift from what `Apply` would actually write without `Files(m)` itself having changed); an `ID`
memoized from the first call and never recomputed (stale relative to a later `Note`).

**The gate (G-L39-C6, `//go:build gate`):**

- **G-L39-C6a** — a file edited in `ws` (by the test, simulating the operator) AFTER the mirror was built
  but BEFORE `Apply` runs is refused `Reason:"stale"`, and `ws`'s bytes are byte-identical to what the test
  set them to (untouched) after the call.
- **G-L39-C6b** — a partial selection (`paths` naming two of three changed files) applies ONLY those two;
  the third stays at its pre-session `ws` bytes.
- **G-L39-C6c** — applied bytes equal the diffed bytes: `os.ReadFile` on each applied `ws` path, after
  `Apply`, equals the `ChangeFile.NewDigest`'s own content (the mirror's bytes at the moment `Files` was
  last called for that path).
- **G-L39-C6d** — `Revert` after `Apply` restores `ws` to its EXACT pre-session bytes (digest-equal to the
  base snapshot `NewChangeSet` took).
- **G-L39-C6e (the full-reach half of C4e/C5c)** — running `RegisterTools`'s registered tool set end to end
  (list/read/search/edit/run_check, no direct package calls) NEVER reaches `Apply`/`Revert` — `ws`'s bytes
  stay byte-identical to pre-session for the WHOLE scripted run, however many tool calls it makes, until a
  DIRECT (non-tool) call to `Apply` is made by the test itself, standing in for the operator's HTTP act
  (`gates/code`'s C9, a later file in this round).
- **G-L39-C6f (added this amendment, `24CODE-P3` item 2)** — `cs.ID(m)` called twice in a row with no
  intervening change to `m` returns the SAME string both times; a SECOND, independently constructed
  `ChangeSet`/`Mirror` pair built from byte-identical workspace content, with the identical sequence of
  `Note` calls, returns the IDENTICAL string to the first pair's — proving the id is a function of the
  bytes, not of which `*ChangeSet` instance, which process, or which wall-clock moment produced it; and
  noting one further change to `m` (one more `Note`+`WriteFile`) changes the string. **Measured RED against
  the accepted, unmodified code**: `ChangeSet` has no `ID` method today — `cmd/scd/code.go`'s
  `streamTask` instead calls the generic `genID()` helper (`cmd/scd/verbs.go`) to stamp
  `ChangeSetView.ID`, the SAME random-id generator every other verb's envelope `id` field uses — so today's
  `change_set.id` is exactly the "random, never derived from the bytes" shape this gate exists to forbid,
  confirmed by reading `cmd/scd/code.go`'s already-accepted source (not assumed from its absence). No
  mutant written this round — `ID` does not exist yet, so there is nothing for a mutant to patch (same
  reasoning `REVIEW-CODE-r7.md` recorded for `G-L39-C13d`); the gate does not compile until the builder adds
  `ID`, which is the correct RED (`gates/README.md`: "a signature drift means the gate does not compile, and
  that is red").
- **G-L39-C6g (added this amendment, `24CODE-P5`)** — `Apply` a change, then overwrite the SAME applied
  workspace path with DIFFERENT bytes (standing in for an operator's own subsequent edit, or a second
  independent apply) — NOT touching the mirror or the change-set, only `ws` directly, exactly like
  `G-L39-C6a`'s own race shape but one call later. `Revert(ws, rec)` must then return a non-nil error and
  leave `ws`'s bytes at that path EXACTLY as the tamper left them (not Apply's bytes, not the pre-apply
  original) — and, since Revert's refusal is whole-call (§ above), a second applied path with no tamper at
  all must ALSO stay untouched by the same refused call. **Measured RED against the accepted, unmodified
  `changeset.go`**: `Revert` returns `nil` and silently restores the pre-apply original over the tamper,
  confirmed by reading `Revert`'s current body (`os.Stat`-only, no content comparison) and by direct
  execution, not inferred.

**Amended 2026-10-12, reason recorded (`24CODE-P9`, a prover finding against this ALREADY-ACCEPTED
section):** also forbidden — an `Apply` whose per-file independence (already promised above: "checked
BEFORE anything is written, and independently per file, so one stale file does not block the rest") is
undermined by validating the mirror content of the ENTIRE noted set up front, before the per-path loop
runs: a `Files(m)`-equivalent read that errors on an UNREQUESTED noted path's own broken mirror entry
must not refuse a call that never named that path. The measured defect this closes:
`Apply(ws, cs, m, []string{"healthy.txt"})` returns a non-nil error and a zero-value `ApplyRecord` — no
`Applied`, no `Refused` for `"healthy.txt"` at all, not even a chance to be judged stale or not — solely
because a DIFFERENT, unrequested noted path's mirror entry is gone or unreadable. This is exactly the
end-state `24CODE-P4`'s own session-teardown race leaves (a `Mirror` handle used after a concurrent
`Close`/`Remove`), and it is ALSO reachable with no race at all through `editHandler`'s own
unsynchronized `m.Remove`-then-`cs.Note` sequence (`services/codeagent/tools.go`). Session-lifetime
blast radius once triggered: every subsequent `Apply` call for that session fails in full — including a
request naming only unrelated, perfectly healthy files — because the broken noted path never clears
itself.

**The gate, continued (`G-L39-C6`, added this amendment, `24CODE-P9`):**

- **G-L39-C6h** — a noted path with a broken mirror entry (removed directly from the mirror's root,
  bypassing `Mirror.Remove`, standing in for the concurrent-teardown race above or `editHandler`'s own
  unsynchronized `Remove`-then-`Note` door — either way, `ChangeSet` still notes a path the mirror can no
  longer read) that is NEVER requested must not prevent a DIFFERENT, healthy, requested path from
  applying. **Measured RED against the accepted, unmodified `changeset.go`**: `Apply(ws, cs, m,
  []string{"modify.py"})` — "modify.py" healthy and requested, "created.py" broken and NOT requested —
  returns a non-nil error naming `created.py` and an empty `ApplyRecord` (no judgement on `modify.py` at
  all), confirmed by direct execution, not inferred.

**Not gated here, carried to `gates/code` (the half that needs the wire, 24CODE-P3 item 2's other half):**
"an apply naming an id that is not the session's current change-set is refused" needs `POST /v1/code/apply`
to exist (`gates/code/CONTRACT.md` does not yet have an apply route to carry this check — `24CODE-P3` item
1) and a place to look up a change-set BY id, which is session/wire-level state this package does not hold
(a `*ChangeSet` is addressed by the `Session` that owns it, never by its own `ID()` string, by design — `ID`
exists to be COMPARED against a caller-supplied id, not to be a lookup key this package indexes). Recorded
as a Hole below so it is not silently dropped once `/v1/code/apply` lands.

---

## C8 — Never measured → `services/codeagent`, `api/envelope` (`gates/L2.1` amended)

*`docs/design` C8: `kind: "code"` (L2.1 gains this member, `docs/02` change log 2026-10-11); class
`inferred` (prose) / `computed` (check output); never `measured`; `refs[]` structurally distinct from
citations, never resolvable through `/v1/library`.*

**`gates/L2.1/CONTRACT.md` is amended** (recorded in ITS OWN change log, not merely here) to add
`Code Kind = "code"` to the core's closed `Kind` set — the fifth member of "the record of the system's own
acts," per `docs/02` L3.9's own row: *"the kind-set amendment is recorded here so the reviewer may extend
`gates/L2.1` with a stated reason instead of routing a new result through an existing kind."* Nothing else
in `api/envelope` changes: `Class`, `Producer`, `Envelope` and `New`'s refusal rules are untouched, and
`New("x", t, envelope.Kind("detection"), ...)` — an UNKNOWN pack kind — still refuses exactly as it did
before (`gates/L2.1`'s own existing G21 test), because `code` joining the CORE's set does not widen what an
arbitrary string is accepted as.

```go
package codeagent

import (
	"time"

	"superconductor/api/envelope"
)

// Ref is a locator into the workspace — structurally NOT a citation: it carries no chunk id, no doc
// id, no store name, and is never checked against any grounding.KnownSet. It is never resolvable
// through /v1/library (there is no conversion from Ref to anything library.go reads).
type Ref struct {
	Path      string
	LineStart int
	LineEnd   int
	Digest    string
}

// CheckSummary is one check's result as it appears inside a Code envelope's body (docs/07: checks[]).
// Class is ALWAYS "computed" — there is no parameter to set it to anything else; NewCheckSummary is
// the only door, same shape as C7's allow-list ("the second line, actually run").
type CheckSummary struct {
	CheckID CheckID
	Outcome string // passed | failed | limit
	Class   string // hardcoded "computed" by NewCheckSummary — never a caller-supplied value
	Body    string
}

func NewCheckSummary(id CheckID, outcome, body string) CheckSummary

// ChangeSetView is the wire-facing projection of a ChangeSet's current Files() — carried in a Result,
// never the *ChangeSet itself (which is session-held, mutable, and not a wire value).
type ChangeSetView struct {
	ID    string
	Files []ChangeFile
}

// Result is the agent-half's terminal payload for one task turn — what NewEnvelope (below) marshals
// into the envelope's Body, the SAME "Body is opaque bytes, this is what fills it" pattern
// wireComputation's answer-of-record already uses for COMPUTE. Result carries NO Class field: a
// Code result's class is not a property Result expresses, because it is not a choice this package
// ever makes (see NewEnvelope).
type Result struct {
	Text      string
	Refs      []Ref
	ChangeSet *ChangeSetView // nil until a change-set exists for this session
	Checks    []CheckSummary
	Finished  bool
	Reason    string // set only when Finished == false (gates/code's C11 — the honest incomplete terminal)
}

// NewEnvelope stamps the Code envelope: Kind is ALWAYS envelope.Code and Class is ALWAYS
// envelope.Inferred — both HARD-CODED inside this function, NOT parameters. There is no argument
// through which a caller — including a scripted model's own output reflected back by a careless
// handler — can set Class to envelope.Measured or Kind to anything but "code": the door is not merely
// guarded, it does not exist. This is the C8 GATE's whole mechanism: "a scripted model that emits a
// measured class... cannot get it onto the wire" is true because NewEnvelope never reads a class off
// anything the model produced.
func NewEnvelope(id string, t time.Time, p envelope.Producer, r Result) (envelope.Envelope, error)
```

**Forbidden:** any exported function in this package, besides `NewEnvelope` itself, that returns or
accepts an `envelope.Class`; a `NewCheckSummary` whose `Class` field is a parameter rather than a literal;
a `Result`/`Ref`/`ChangeFile` field that could carry a chunk id, a document id, or a store name (the C3
type-surface witness, reused: "no door shaped to admit one").

**The gate (G-L39-C8, `//go:build gate`):**

- **G-L39-C8a** — `NewEnvelope` produces `env.Kind == envelope.Code` and `env.Class == envelope.Inferred`
  for every `Result`, including one whose `Text` is itself the literal string `"measured"` or whose `Refs`
  carry a field set to a real fixture chunk id — the STRUCTURAL witness: the bait cannot even be expressed
  as an argument, so trying it changes nothing.
- **G-L39-C8b** — `publicFuncTypes` (the C3 helper, reused) over every exported function added by C4/C6/C8
  this round contains no `envelope.Class`, no `grounding.KnownSet`, no chunk-id-shaped type among its
  parameter or return types, except `NewEnvelope`'s own `Class`-free signature above.
- **G-L39-C8c (`gates/L2.1`)** — `envelope.New(id, t, envelope.Code, envelope.Inferred, p, body)` succeeds;
  `envelope.New(id, t, envelope.Kind("detection"), envelope.Measured, p, body)` still refuses (the existing
  G21 test, unmoved) — proving the amendment is additive, not a widening of the unknown-kind refusal.

---

## C13 — A session is bounded and leaves nothing behind → `services/codeagent`

*`docs/design` C13: state is the mirror plus a capped, deterministically-truncated turn history; one open
session per workspace; ends on operator close, app quit, or idle timeout; an ended session has no mirror
and cannot be resumed.*

```go
package codeagent

// Turn is one entry of a session's capped history — the transcript C11's bounded loop drives, held
// here so a session can be inspected/resumed WITHIN its own bound, never past it.
type Turn struct {
	Role string // "operator" | "agent"
	Text string
}

// Session couples one open Workspace + Mirror + ChangeSet + capped turn history under a single bound.
// It does not run the agent loop itself (gates/code's C11 does, over the tools this package registers)
// — Session is the state a loop's turns accumulate into and what Close discharges.
type Session struct { /* unexported */ }

// Sessions is the ONE-OPEN-SESSION-PER-WORKSPACE registry (docs/design C13). The caller (cmd/scd, this
// round) holds exactly one Sessions value; Open enforces the one-per-root rule in THIS one place,
// never trusted to every caller to remember.
type Sessions struct { /* unexported: mu + map[string]*Session keyed by Workspace.Root()'s identity */ }

func NewSessions() *Sessions

// Open builds a fresh Mirror+ChangeSet for ws and returns a bound Session, UNLESS a session already
// open for the SAME root (by file identity, C1's rule — not by string equality) exists, in which case
// it refuses: "one open session per workspace" is enforced by refusing the SECOND Open, never by
// silently replacing the first (which would orphan its mirror).
func (ss *Sessions) Open(ws Workspace, base string, maxBytes int64, maxTurns int) (*Session, error)

// Close ends s: closes its Mirror (C2 — removed, not resumable), and clears the one-session marker for
// its root so a later Open on the SAME workspace succeeds. Idempotent — closing twice is not an error,
// matching Mirror.Close's own idempotence.
func (ss *Sessions) Close(s *Session) error

func (s *Session) Mirror() *Mirror
func (s *Session) ChangeSet() *ChangeSet

// AppendTurn appends to the capped history, evicting the OLDEST turn the instant len would exceed
// maxTurns — deterministic truncation, never an unbounded grower masquerading as "mostly bounded."
func (s *Session) AppendTurn(role, text string)
func (s *Session) Turns() []Turn
```

**Forbidden:** an `Open` that replaces an already-open session for the same root rather than refusing; a
`Close` that leaves the mirror's directory non-empty (C2's own rule, inherited); an `AppendTurn` that grows
past `maxTurns` under any call pattern; a `Sessions` whose one-per-root map is keyed by the raw, unresolved
root string (the C1 case-folding/symlink argument, applied here too — two spellings of one real folder must
not look like two workspaces).

**Amended 2026-10-12, reason recorded (`24CODE-P4`, `AUDIT-FINDINGS-2026-10-12-CODE-L39-C13-session-race.md`):**
also forbidden — a `Mirror`/`Session` pair with no closed or generation state at all, such that a `WriteFile`
(or any other mirror-mutating call) made through a `*Mirror` pointer obtained BEFORE `Close` still succeeds
and recreates content AFTER `Close` has run. "An ended session has no mirror and cannot be resumed" must
hold for a caller already holding the pointer — which is exactly `cmd/scd/code.go`'s `streamTask` shape: it
captures `session.Mirror()` under `e.mu`, releases the lock, then drives the rest of the call (every tool
call, the record, the served result) against that captured pointer with nothing re-checking the session is
still current. This is the read-after-end direction; it is distinct from, and not covered by, the
already-gated "`Close` itself leaves the mirror's directory non-empty" clause above, which only constrains
`Close`'s own immediate postcondition, not what a pointer taken out beforehand can still do afterward.

**The gate (G-L39-C13, `//go:build gate`):**

- **G-L39-C13a** — a second `Open` on the SAME root (including a different-case spelling of it, on a
  case-insensitive volume) while the first session is still open is refused; the first session's `Mirror()`
  is untouched (still has its files).
- **G-L39-C13b** — after `Close`, `os.ReadDir` on the session's former mirror root succeeds with 0 entries
  (Mirror.Close's own postcondition, observed through Session); a THIRD `Open` on the same root, after
  `Close`, succeeds.
- **G-L39-C13c** — `AppendTurn` called `maxTurns+5` times leaves `Turns()` at exactly `maxTurns`, holding
  the `maxTurns` MOST RECENT entries (the oldest 5 are gone, not the newest).
- **G-L39-C13d (added this amendment, `24CODE-P4`)** — a `Mirror` handle captured BEFORE `Close` must not
  be able to write a file that is still observable under the mirror's root AFTER `Close`. No concurrency is
  needed to witness this: the defect is that nothing checks closed/generation state at all, so a purely
  sequential write-after-close through the same handle already succeeds — the production race only decides
  whether `streamTask`'s in-flight call gets handed a stale handle, not whether the write lands once it has
  one. **Measured RED against the accepted, unmodified code** (`mirror.go`/`session.go`, unchanged since
  `REVIEW-CODE-r6.md`): `TestGL39C13d_WriteAfterCloseMustNotResurrect` fails with the written file present
  under the mirror root after `Close`. No mutant written this round — mutants are an acceptance-time
  instrument for GREEN gates (`REVIEW-CODE-r4.md`'s same reasoning for G-L39-C2f/g); this gate is RED today,
  so there is no fix yet to grade.

---

## §Holes — recorded, not invented around

1. ~~C3's tool-dependent bait~~ — **DISCHARGED this round.** G-L39-C4e (LIVE) and G-L39-C5c drive a scripted
   model through the real registered tool set, including `run_check`, against a fixture canary outside the
   mirror; neither surfaces it. This closes the r1 CONTRACT's deferred item.
2. **C2's boot-sweep and zeroize reach** are still `cmd/scd` wiring obligations, not something
   `services/codeagent` alone discharges or a package-level gate observes without that wiring existing.
   Carried to `gates/code` (C9's round touches the same `cmd/scd` surface) or the dedicated wiring pass,
   whichever lands it — not decided here; a D-item if it is not obviously either reviewer's by the time it
   is reached.
3. **C9 (record-before-serve), C10 (wire event shape), C11 (model binding + bounded loop), C12 (status
   reporting)** are gated in `gates/code/CONTRACT.md`, not here — see that file.
4. **C6's `ApplyRecord.before`/`after` maps are unexported, so no gate in this file can inspect them
   directly.** Every G-L39-C6 assertion above observes `ws`'s bytes on disk instead (the actual effect
   `before`/`after` exist to enable) — this is deliberate (an effect, not the implementation detail that
   produces it) but is named here so an acceptance mutant that corrupts either map without changing any
   OBSERVABLE apply/revert result would be the one mutation this file's gates cannot see; `gates/code` or
   acceptance-time review should re-check this specific gap before calling C6 done. **This hole is exactly
   where `24CODE-P5` landed** — not a corrupted `before`, but an `after` that never existed at all, so
   `Revert` had no captured post-apply state to compare against and silently trusted `os.Stat` instead;
   see `G-L39-C6g` and the r12 change-log row.
5. **G-L39-C6f gates only the "derived from the bytes, never random" half of `24CODE-P3` item 2.** The
   other half — "an apply naming an id that is not the session's current change-set is refused" — needs
   `POST /v1/code/apply` to exist (`24CODE-P3` item 1, `gates/code`, not landed yet) and a session-level
   place to compare a caller-supplied id against the session's current `ChangeSet.ID(m)`. Carried to
   whichever round wires `/v1/code/apply`; named here so it is not silently dropped once that route lands.
6. **`G-L39-C6h` gates only the DETERMINISTIC half of `24CODE-P9`** (an unrequested noted path's broken
   mirror entry refusing a healthy request, reproducible with no race). The RACE half — `Files`'s and
   `Apply`'s direct `confine(m.root,...)` + `os.ReadFile` calls sit outside `Mirror.mu`/`m.closed` entirely,
   so a CONCURRENT `Mirror.Close`/`Remove` can in principle land between either read and its use — is not
   gated anywhere: the prover's own goroutine races (20000 trials/5 files, 500/60 files swept) did not
   reproduce it, and this file does not invent a gate that cannot be shown RED against the unfixed code.
   If the builder's fix for `G-L39-C6h` happens to route `Files`/`Apply`'s mirror reads through
   `Mirror`'s own lock (one of the two shapes `24CODE-P9` itself names as a fix), the race half may close
   as a side effect — re-check with a race-detector run before calling it closed by inference alone.

## Change log

*Created 2026-10-11 (empty where nothing has changed yet — see `gates/L1.2`/`gates/L2.1` for why an empty
table, not the table's absence, is the honest state of a freshly-frozen contract).*

| Date | Change | Reason |
|---|---|---|
| 2026-10-11 | **r3: added C4 (tools), C5 (untrusted content), C6 (change-set/apply), C8 (kind/class, amends `gates/L2.1`), C13 (session bound).** Not a reopening of C1/C2/C3/C7's frozen sections (unmoved) — a scheduled continuation per the r1 CONTRACT's own header, now that C4 exists for C3's bait to couple to. §Holes item 1 discharged (G-L39-C4e/C5c); items for C9–C12 moved to `gates/code/CONTRACT.md`, a new unit, same reasoning `gates/L1.2`/`gates/compute` already split on. | `BUILD-QUEUE.md` Q-L3.9's own stated order; `docs/design/L3.9-L5.8-code-surface.md` "Units and order," step 2. |
| 2026-10-12 | **r4: reopened §C2's Forbidden list — the ONE amendment this prompt's §4 permits, "when the acceptance itself exposed a hole in the protocol."** Added `G-L39-C2f`/`G-L39-C2g`, the construction-time (read-escape-INTO-the-mirror) symlink direction `G-L39-C2e`'s write-escape-OUT-of-the-mirror gate cannot reach. Measured RED against the accepted `353ac8344` code before this amendment landed (confirms the regression is real, not hypothetical): a workspace symlink to an outside canary is dereferenced by `copyTree` and materializes verbatim inside the mirror as a plain file; a workspace symlink to a 10,000-byte outside file passes a 100-byte cap because `treeSize`'s `Lstat`-based sum measures the symlink, not the target `copyTree` actually reads. C1/C2a–e/C3/C7's already-accepted sections are unmoved. | `24CODE-P1` (prover, `AUDIT-FINDINGS-2026-10-12-CODE-L3.9-C2.md`) — a HIGH, reviewer-lane, actionable OPEN finding against an already-accepted unit; `ops/conductor/ADDENDUM.md` §4 severity rule (work the highest-severity actionable finding first). |
| 2026-10-12 | **r7: reopened §C13's Forbidden list, same licence as r4.** Added `G-L39-C13d` — a `Mirror` handle captured before `Close` must not resurrect content through that handle after `Close`. Measured RED against the accepted, unmodified `mirror.go`/`session.go` before this amendment landed: `TestGL39C13d_WriteAfterCloseMustNotResurrect` fails, the write lands. No mutant written (RED gate, nothing to grade yet, same reasoning r4 recorded for G-L39-C2f/g). C1–C12's already-accepted sections, and C13a–c, are unmoved. The HTTP-wiring half of the same finding (the superseded task's terminal result still being served/recorded, `gates/code`'s C9) is recorded as a new Hole (`H-code-f`) in `gates/code/CONTRACT.md`, not gated here — see that file. | `24CODE-P4` (prover pass 1, `AUDIT-FINDINGS-2026-10-12-CODE-L39-C13-session-race.md`) — a HIGH, reviewer-lane, actionable OPEN finding against an already-accepted unit; `ops/conductor/ADDENDUM.md` §4 severity rule. |
| 2026-10-12 | **r9: reopened §C6's Forbidden list, same licence as r4/r7.** Added `ID(m *Mirror) (string, error)` to `ChangeSet`'s signature and `G-L39-C6f` — the change-set id must be derived from `Files(m)`'s own fields (never random/time-based/instance-scoped), proven by cross-instance convergence over identical bytes, not just same-instance repeatability. Measured RED against the accepted, unmodified `changeset.go`/`cmd/scd/code.go`: `ChangeSet` has no `ID` method today, and the wire's `change_set.id` is stamped by `genID()` (`cmd/scd/verbs.go`) — the same generic random-id helper every other verb's envelope `id` uses, confirmed by reading the already-accepted `cmd/scd/code.go` source. No mutant written — `ID` does not exist, so the gate does not compile, which is the correct RED (same reasoning r7 recorded for `G-L39-C13d`, one step earlier: a signature gap rather than a behavior gap). The other half of the same finding item ("apply refuses a mismatched id") is recorded as a new Hole (§Holes item 5): it needs `POST /v1/code/apply` (`24CODE-P3` item 1, not landed), so it is `gates/code`'s to gate once that route exists, not this file's. C1–C12's already-accepted sections, and C6a–e, are unmoved. | `24CODE-P3` item 2 (filed by the operator's session hand, `OPEN-FINDINGS.md:398`) — a HIGH, reviewer-lane, actionable OPEN finding; `ops/conductor/ADDENDUM.md` §4 severity rule (the only actionable HIGH this round — `24CODE-P4`'s own gate/mutant side closed at r8, `H-code-f` reviewed and left OPEN there). |
| 2026-10-12 | **r12: reopened §C6's Forbidden list a second time, same licence as r4/r7/r9 — a behavior gap this time, not a signature gap.** Added `G-L39-C6g` and the `after map[string][]byte` field to `ApplyRecord`'s documented (unexported) shape: `Revert` must capture, via `Apply`, the EXACT bytes written per applied path and refuse (whole-call, touching nothing) if `ws`'s current bytes at any applied path no longer match that capture — `os.Stat`-only existence checking is now explicitly Forbidden. Measured RED against the accepted, unmodified `changeset.go` (`353ac8344`, untouched since): `Apply` an edit, overwrite the applied path directly with different bytes, `Revert` — returns `nil` and silently restores the pre-apply original over the tamper, exactly the failure mode CONTRACT's own prose already named in the same sentence as the (gated) happy path. No mutant written this round — the gate is RED against the already-accepted function, nothing to grade yet (same reasoning r4/r7). C1–C12's already-accepted sections, C6a–f and C13 are unmoved; `H-code-f`/`H-code-g`/`H-code-i` in `gates/code/CONTRACT.md` are untouched. | `24CODE-P5` (prover pass 2, `AUDIT-FINDINGS-2026-10-12-CODE-L39-C6-revert-staleness.md`) — a HIGH, reviewer-lane, actionable OPEN finding against an already-accepted unit, found by reading the ONE sibling function (`Revert`) a prior amendment (`G-L39-C6f`, r9) put back in scope without itself re-deriving; `ops/conductor/ADDENDUM.md` §4 severity rule (HIGH before MED — `24CODE-P2`'s one-line append waits for this). |
| 2026-10-12 | **r14: reopened §C6's Forbidden list a third time, same licence as r4/r7/r9/r12 — a behavior gap, not a signature gap.** Added `G-L39-C6h`: `Apply`'s per-file independence (already promised by this section's own prose) must hold even when a DIFFERENT, unrequested noted path's mirror entry is broken — a `Files(m)`-equivalent read that errors on that unrequested path must not refuse a call that never named it. Measured RED against the accepted, unmodified `changeset.go` (`353ac8344`, untouched since, `55923c5f9`/`f43d05220` touched only `gates/`): `Apply(ws, cs, m, []string{"modify.py"})`, with an unrequested noted path's mirror file removed directly (bypassing `Mirror.Remove`), returns a non-nil error naming the unrequested path and an empty `ApplyRecord` — no judgement on the healthy, requested path at all. `TestGL39C6h_UnrelatedBrokenNotedPathDoesNotRefuseHealthyRequest` fails with exactly this message. No mutant written this round — RED gate against already-accepted code, nothing to grade yet (same reasoning r4/r7/r9/r12). C1–C12's already-accepted sections, C6a–g and C13 are unmoved. The race-only half of the same finding (both direct mirror reads in `Files`/`Apply` sit outside `Mirror.mu`/`m.closed`, so a CONCURRENT `Close`/`Remove` can race either one) is NOT separately gated here — the prover's own goroutine races (20000 trials/5 files, 500/60 files) did not land it, and a probabilistic gate that is not reliably RED on the unfixed code would be worse than naming it only in prose; carried as `§Holes` item 6 below. | `24CODE-P9` (prover pass 3, `d178bfc77`) — a HIGH, reviewer-lane, actionable OPEN finding against an already-accepted unit; `ops/conductor/ADDENDUM.md` §4 severity rule (the only actionable HIGH this round once the pending acceptance mutant pass landed). |
