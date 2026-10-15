# AUDIT-FINDINGS-2026-10-13-CODE-apply-changeset-id-does-not-bind-bytes — prover pass, `surface/code` tree

**Role:** prover (out-of-loop falsifier). **Scope:** `Q-L3.9`/`gates/code`, the only units this tree's
queue admits (`ops/conductor/ADDENDUM.md` §0). **Pass:** seventh prover pass on this tree (`PASS 6`,
`b42e84562`, filed `24CODE-P18`, precedes this one). Everything accepted since PASS 6 was read before
falsifying it; HEAD at the time of this pass: `8f11e4a82` (b27, "no new builder-lane work, confirm
green").

## What was read before falsifying

Since PASS 6: D-6's `actMu` span (already built at PASS 6) was reviewed again at its CURRENT committed
shape (`7d7215920`, `04067e50e`, `3ed20bfb6`, `bc95fc602`) — `apply`, `revert`, `openWorkspace`,
`closeSession` all hold `actMu` for their full body, confirmed unchanged. New since PASS 6: `G-CODEw`
(apply/revert record row), `G-CODEx` (task text + tool-call record), `G-CODEy` (change-set id binding,
`24CODE-P3` item 2) all builder-greened; reviewer r28 ran a full `gates/code` mutant sweep, repaired two
vacuous mutants, retired two dead ones; the auditor's fourth conformance pass (`bc95fc602`) found no
invariant drift and filed `24CODE-P20` (a rails/pathspec defect, not this tree's lane). `24CODE-P18`/
`24CODE-P19` (the zeroize/mirror race PASS 6 filed) remain OPEN and **unfixed in the code as it stands**
— confirmed again this pass (`cmd/scd/main.go:1009-1010` is still a bare
`cryptoshred.Shred(shredHalves...)` with no reference to `codeEngine`/`actMu`/`closeSession` anywhere on
that path) — not re-filed, since it is already an open row; noted here only to correctly scope what is
NEW ground for this pass.

`G-CODEy` (the newest work, `cmd/scd/code.go:786-808`) is this pass's actual target: per this role's
"where two functions are each correct, probe them together" heuristic, and per §1's explicit instruction
to ask whether a gate's own observation is the effect or a proxy for it.

## What was falsified this pass

**`G-CODEy`'s change-set id check binds "the id the operator approved" to a SNAPSHOT of the mirror taken
at the moment of the check — not to the bytes `codeagent.Apply` actually reads and writes a few lines
later. Nothing excludes a concurrent mirror write landing in between, and the one actor the product
already runs unsynchronized against `actMu` — a second, concurrently in-flight `/v1/code/task` turn's
`edit` tool call — is exactly that write.**

`cmd/scd/code.go`'s `apply` (775-901) is annotated, in its own comment at 786-791, as the mechanism that
makes "G-CODEy (C6, D-3, 24CODE-P3 item 2): the change-set id binds the bytes" — language this finding
takes at face value and then measures against. The sequence, read directly:

1. Line 776: `e.actMu.Lock()` — held for the whole function.
2. Line 798: `currentChangeSetID, err := changes.ID(mirror)` — a snapshot, derived from
   `ChangeSet.Files(m)`'s PRESENT content at THIS instant (`services/codeagent/changeset.go:155-165`,
   itself calling `renderFile` at 119-147, which does a plain `os.ReadFile` of each noted path's CURRENT
   mirror bytes — no cache, by the type's own doc comment at changeset.go:149-154).
3. Line 802: `if changeSetID != currentChangeSetID { refuse everything }` — else proceed.
4. Line 831: `rec, err := codeagent.Apply(ws, changes, mirror, files)` — which internally, PER FILE, calls
   `cs.fileFor(m, path)` (changeset.go:106-115) → `renderFile` AGAIN (119-147) → a FRESH `os.ReadFile` of
   the mirror path's CURRENT bytes, independent of step 2's snapshot, then writes those bytes verbatim
   to the operator's real workspace (`changeset.go:284-295`, `atomicWrite`).

**Nothing between step 2 and step 4 re-validates that the mirror's content is still what step 2's
snapshot measured.** `actMu` (held across all four steps) excludes `openWorkspace`/`closeSession`/
`revert` — the four functions D-6 names — but it does **not** exclude `streamTask`
(`cmd/scd/code.go:1045`), which the CONTRACT's own text (`gates/code/CONTRACT.md` lines 389-395,
`H-code-k`) already records as "explicitly EXCLUDED from D-6 by ruling 1's own text — a task runs for
minutes and supersession must not wait for it." `streamTask`'s `edit` tool
(`services/codeagent/tools.go:209-230`, `editHandler`) calls `Mirror.WriteFile` + `ChangeSet.Note`
directly, taking only `Mirror.mu` (unrelated to `actMu`) — the identical mechanism `24CODE-P18` already
named as unexcluded from zeroize, here unexcluded from `apply`'s own id check instead.

`H-code-k` frames this gap as "a superseded [task] result cannot be appended" — a record-consistency
property, about `streamTask`'s OWN re-check-to-append window. **It does not name, and no CONTRACT row
or gate does, the symmetric failure on the OTHER side of the same missing exclusion: a concurrently
running task's edit can invalidate an apply's id check AFTER the check passes and BEFORE the bytes it
reads are written**, which breaks `G-CODEy`'s stated property ("the change-set id binds the bytes") even
though `G-CODEy` itself is green.

## The effect measured, not argued

A disposable Go test (`services/codeagent/prover_probe_test.go`, written this pass, run via `go test`,
**deleted before filing — confirmed `git status --porcelain` clean, `gates/` and all product code
byte-identical to HEAD afterward**) reproduced the wiring layer's own sequence directly against the
exported `services/codeagent` API `cmd/scd/code.go`'s `apply` drives — the SAME functions, SAME call
order, SAME (missing) synchronization as the real handler, with no HTTP scaffolding and no timing sweep
needed because nothing serializes the two steps at all (this is a deterministic ordering defect, not a
microsecond-window race like `G-CODEq`'s):

1. Real `codeagent.NewWorkspace` + `codeagent.NewMirror` + `codeagent.NewChangeSet` over a workspace
   containing `a.py = "original\n"`.
2. Turn 1 (a finished, reviewed task): `mirror.WriteFile("a.py", "turn1-reviewed-by-operator\n")` +
   `cs.Note(m, OpModify, "a.py")` — exactly `editHandler`'s own two calls.
3. `approvedID, _ := cs.ID(m)` — exactly what `codeEngine.streamTask` stamps into the task's terminal
   `result.change_set.id` (`cmd/scd/code.go:1134`), i.e. what the operator reviews and later submits back
   to `/v1/code/apply`.
4. `currentChangeSetID, _ := cs.ID(m)` — exactly `apply`'s own line 798. Confirmed equal to `approvedID`
   (no race has fired yet).
5. **The race window**: a second, concurrently in-flight task's `edit` call lands here —
   `mirror.WriteFile("a.py", "turn2-UNREVIEWED-concurrent-task-edit\n")` + `cs.Note(m, OpModify, "a.py")`
   — before `codeagent.Apply` is invoked.
6. `rec, _ := Apply(ws, cs, m, []string{"a.py"})` — exactly `apply`'s own line 831, using the id-check
   result from step 4 (never recomputed).

**Measured result (reproduces every run, not probabilistic — the window has no lock on either side, so
any write landing in it is unconditionally observed):**

```
approved id=34011745cab6e219da123c58739bccdd97f2f75f952415171722dab0886b32d3
Applied=[a.py] Refused=[]
workspace a.py now reads: "turn2-UNREVIEWED-concurrent-task-edit\n"
```

`apply` reports ordinary success — `Applied=["a.py"]`, `Refused=[]`, a usable `apply_id` — for the id the
operator approved (bound, by `G-CODEy`'s own stated property, to `"turn1-reviewed-by-operator\n"`). The
bytes actually written to the operator's real workspace file are `"turn2-UNREVIEWED-concurrent-task-
edit\n"` — content from a second task the operator never reviewed, which happened to be edited by an
agent turn running concurrently. No refusal, no "stale" reason, nothing in the wire response names that
anything unusual happened — `wireApplyResult` carries no field that could.

## Why the gate missed it

`G-CODEy` (per `gates/code/CONTRACT.md`'s own framing, "an apply naming a mismatched change-set id is
refused") is gated and tested as a single-actor, sequential property: submit an id, check it against the
CURRENT state, assert refusal-or-acceptance matches. Every existing subtest that exercises it (like every
other gate in this suite per its own "What these five gates CANNOT see" section, CONTRACT.md:297-337)
runs the one-canonical-task harness with no second concurrent actor touching the mirror between the
check and the act — the exact shape `G-CODEq`/`G-CODEt`/`G-CODEv` DO probe (a concurrent `openWorkspace`/
`revert` racing `apply`'s session-identity), but none of them substitutes a concurrent `streamTask` edit
racing `apply`'s CONTENT read, because `streamTask` is, by `H-code-k`'s own explicit ruling, the one
function nobody has given a lever to pause inside (`gates/code/CONTRACT.md:393-395`: "no gate can pause
there"). The CONTRACT's own holes section already admits the gap in general terms (H-code-k); this
finding is the concrete failure mode that gap produces on `apply`'s own newest property, not a
restatement of H-code-k itself — H-code-k is about `streamTask`'s record, this is about `apply`'s id
check, and the two are not the same claim even though they share one root cause.

## Reachability / blast radius

HIGH. No attacker model: the ordinary action is an operator reviewing one task's diff, approving it with
`/v1/code/apply`, while a SECOND `/v1/code/task` call is already running on the same open session — which
the product does not prevent (`streamTask` only requires `session != nil`, checked briefly under `e.mu`;
nothing refuses a second concurrent task call, and nothing in `docs/07` or the CONTRACT says a second
task may not start while an apply from an earlier one is pending). This defeats the one integrity promise
`24CODE-P3` item 2 was filed to close: that an apply writes exactly the bytes the operator reviewed and
approved, identified by id — not some other content that happened to occupy the same noted path at write
time. Graded the same family as `24CODE-P12`/`24CODE-P14`/`24CODE-P16`/`24CODE-P18` (session/content
races around `codeRoot()`/the mirror), but distinct from all of them: those are about WHICH session an
effect lands under; this is about WHICH BYTES an approved id actually corresponds to once it reaches
disk, at the operator's own real workspace.

**Scope note: not fixed by `24CODE-P19`'s planned zeroize fix** (ending the Code session through the
engine before shredding) — that closes a DIFFERENT seam (zeroize vs. a live writer); this finding is
`apply` vs. a live writer, and nothing in `24CODE-P19`'s ruling touches `apply`'s own id-check-then-act
window. Likely NOT closeable by extending `actMu` to `streamTask` either (the fix `H-code-k` seems aimed
at) unless that extension is total — if `streamTask`'s write-side (the `edit` tool call itself) takes
`actMu` only around its re-check-then-append step (the narrow fix `H-code-k`'s own text describes) rather
than around every individual `Mirror.WriteFile`, the content-level race demonstrated here would still be
open, because the unsynchronized write is the `edit` tool call itself, not `streamTask`'s terminal
record step. Left as a property for the reviewer to gate, not a prescribed mechanism: *an apply's
id-check and its subsequent read-and-write of the mirror's noted content must happen as one atomic
step with respect to every writer of that mirror, not just the four functions `actMu` currently
serializes against each other.*

## Cleared this pass (recorded per this role's own discipline)

- `codeagent.Revert`'s own staleness check (`changeset.go:302-336`) is NOT vulnerable to the same shape:
  it re-reads the WORKSPACE's current bytes (not the mirror's) immediately before writing, under `actMu`,
  and the workspace is never written to by `streamTask`/`editHandler` (which only ever touches the
  mirror) — confirmed by reading `tools.go`'s full tool set (`list`/`read`/`search`/`edit`/`run_check`),
  none of which calls `ws`-side writes. Revert's own all-or-nothing design (CONTRACT.md:303-316) is
  therefore not reachable by this exact mechanism; not independently re-probed for a different one this
  pass.
- `24CODE-P18`/`24CODE-P19` (zeroize/mirror race) re-confirmed still OPEN and unfixed in the current code
  — read, not re-measured, since PASS 6 already measured it and nothing has touched that call site since.

## Tripwires (this pass)

`sh scripts/citations.sh --check` → `violations=0` (`cited=417 resolving=412`). `sh scripts/lineage.sh
--check` → `violations=0` (`files=420 json-bindings=9`). `CGO_ENABLED=1 go test -tags gate -count=1 -run
TestG09 ./gates/D0/` → `ok`. `just tripwire` → ran in the background per this harness's own execution
model, polled to completion (not abandoned) — `TRIPWIRE: deterministic subset GREEN — every line above
printed its own OBSERVED count`. Same standing LIVE/unbuilt set (sandbox-denies-network,
provenance-never-launders, the zeroize-RUNTIME-trigger LIVE gate, both provision-* LIVE gates, both
opaccess LIVE gates) named unreachable-by-prover in this sandboxed session, not assumed clear — unchanged
from every prior pass on this tree.

## Probe classes run this pass

(1) Read `gates/code/CONTRACT.md`'s Amendment round 9 (D-6, G-CODEt/v/w/x/y, `H-code-k`/`H-code-l`) and
its own "What these five gates CANNOT see"/holes sections end to end, specifically hunting for whether
`apply`'s id-check-then-act window against a concurrent `streamTask` edit was already named — it was not
(only the record-append side, `H-code-k`, is named; the content-read side is not). (2) Direct execution
of the real, unmodified, already-accepted production functions (`codeagent.NewWorkspace`,
`codeagent.NewMirror`, `codeagent.NewChangeSet`, `Mirror.WriteFile`, `ChangeSet.Note`, `ChangeSet.ID`,
`codeagent.Apply`) wired exactly as `cmd/scd/code.go`'s `apply` wires them, in a disposable scratch
`_test.go` deleted before filing — not reasoned about from the diff. (3) Confirmed the defect is
deterministic (reproduces on every run, not a timing sweep) by tracing that no lock on either side of the
window exists, rather than inferring it from a single passing trial. (4) Checked `Revert`'s symmetric
path for the same shape and confirmed it reads the workspace, not the mirror, so it is not exposed the
same way. (5) Re-confirmed `24CODE-P18`/`P19` (zeroize) are unrelated and still separately open, so this
finding is not filed as a restatement of them. (6) Re-ran all four integrity tripwires to completion.

**Not run, gap named rather than silently dropped:** did not reproduce this against the real `//go:build
gate && livegate` `scd` binary + HTTP round-trip (two concurrent `/v1/code/task` calls + a `/v1/code/apply`
in between) — the package-level measurement already demonstrates the mechanism unambiguously and
deterministically (no lock anywhere in the window, confirmed by reading every call site, not timing-
dependent), and an HTTP-level repro would add confidence at the cost of this pass's budget without
changing what the fix needs to be. Did not check whether a THIRD concurrent actor (two simultaneous
`/v1/code/task` calls both editing the SAME path) has its own separate failure mode on `ChangeSet.Note`/
`Mirror.WriteFile` (both of those take their own `mu` individually, so they would not corrupt each
other's writes, only non-deterministically order which one's content apply later reads) — named as a
question, not filed, since it is a different (and likely lower-severity — "last write wins between two
agent turns" rather than "an approved id silently detaches from its own bytes") property than this
finding.
