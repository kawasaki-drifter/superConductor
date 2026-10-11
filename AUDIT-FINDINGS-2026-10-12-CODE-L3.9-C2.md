# AUDIT-FINDINGS-2026-10-12-CODE-L3.9-C2 — `NewMirror`'s own build step dereferences a
workspace-side symlink, copying arbitrary outside content into the appliance-owned mirror and
defeating the byte cap, before any tool, any gate, or any confinement check ever runs

**Tree:** `surface/code`. **Role:** prover, first pass on this tree. **Unit falsified:** L3.9 jail
half (C1 Workspace, C2 Mirror, C3 no-corpus-route, C7 CheckRunner) — accepted `REVIEW-CODE-r2.md`
(`353ac8344`), mutant pass claimed 7/7 RED.

## Where

`services/codeagent/mirror.go`:
- `copyTree` (lines ~168-184): the function `NewMirror` calls to populate `base` from
  `ws.Root()`. Walks with `filepath.WalkDir`, and for every non-directory entry calls
  `os.ReadFile(path)` / `os.WriteFile(target, data, 0o644)` directly — it never calls `confine`
  or `withinByIdentity`, the identity-walk helper every other write path in this package
  (`Workspace.Resolve`, `Mirror.WriteFile`, `Mirror.Remove`) is required to go through.
- `treeSize` (lines ~143-160): the function `NewMirror` calls to enforce the `maxBytes` cap
  *before* copying. Sums `d.Info().Size()` from `filepath.WalkDir`'s `fs.DirEntry` — an `Lstat`,
  not a `Stat` — so a symlink entry contributes only the size of its own target-path string, not
  the size of what it points at.
- `NewMirror` itself, lines 24-54: calls `treeSize` then `copyTree`, in that order, with no
  identity check on anything `copyTree` touches.

## The property claimed

`CONTRACT.md` §C2: *"a per-session, appliance-owned copy, size-capped (**never half-mirrored**),
every tool effect lands there."* §C3 states the sharper, directly-on-point claim: *"no corpus text
may enter a Code prompt, event, envelope, **mirror file** or change-set"* — the mirror file is one
of the five places C3 names by name as somewhere corpus/forbidden text must never land. The C2
Forbidden list separately bars "a `NewMirror` that copies part of an over-cap workspace before
refusing."

## The effect measured

Built a throwaway Go test package (`build/prover-codeagent-probe/probe_test.go`, deleted before
this pass ended) that calls `codeagent.NewWorkspace`/`codeagent.NewMirror` directly — the real,
unmodified, committed code, not a reasoned-about diff. Two runs:

**1. Content leak.** Workspace contains one ordinary file (`notes.txt`) and one symlink
(`innocuous_link.txt`) pointing at a file *outside* the workspace entirely (a sibling "outside"
directory, standing in for any forbidden/corpus path reachable from wherever the operator's chosen
folder happens to sit). `NewWorkspace` and `NewMirror` both succeed with no complaint. Measured
directly off disk afterward:

```
mirrored entry mode = -rw-r--r--                     (a REGULAR file, not a symlink)
MIRROR FILE CONTENT: "TOP SECRET CANARY CONTENT 24CODE-PROBE1\n"
```

The outside file's exact bytes are now sitting inside the appliance-owned mirror, under the
symlink's name, as an ordinary file indistinguishable from one the operator actually authored.
This happens at `NewMirror` call time — before any tool (`list`/`read`/`search`/`edit`/
`run_check`) runs, before any agent loop starts, before `guard.Spotlight` or any confinement check
in this package ever sees the path.

**2. Size-cap bypass, same mechanism.** A 10,000-byte file outside the workspace, referenced by one
symlink inside it, against a cap of 100 bytes:

```
cap=100 bytes; mirrored file is 10000 bytes
CONFIRMED CAP BYPASS: NewMirror(maxBytes=100) accepted and copied a 10000-byte file (100x over cap)
```

`NewMirror` did not refuse — it created the mirror and copied 100x the stated cap, because
`treeSize`'s `Lstat`-based walk measured the symlink's own few bytes, not the target's, while
`copyTree`'s `os.ReadFile` on the exact same entry dereferences to the full target.

Both tests, run via `CGO_ENABLED=1 go test -v ./build/prover-codeagent-probe/...`, `FAIL` on
purpose (the test asserts the bad outcome did NOT happen; it fires because it did) — reproduced
twice, deterministic, no LIVE jail needed.

## Why the gate and its mutant both missed it

`gates/L3.9/g_l39_c2_mirror_isolated_test.go`'s one symlink-shaped gate, `G-L39-C2e`
(`TestGL39C2e_MirrorWriteConfined`), plants its symlink **inside the already-built mirror**,
pointing out, and exercises `WriteFile` — the write-escape direction, after construction. No gate
in the accepted C2 suite (`a`–`e`) ever plants a symlink **inside the workspace, before
`NewMirror` runs** — the read-escape-into-mirror direction, at construction time. The gate
author's mental model (confirmed by `REVIEW-CODE-r2.md`'s own account of `m-c1-string`) correctly
treats `confine`/`withinByIdentity` as the one chokepoint every path in this package goes through
— but `copyTree` and `treeSize` are not built on that chokepoint at all, so a gate written from
"vary what `confine` sees" structurally cannot reach a bug that lives entirely outside `confine`'s
call graph. None of r2's seven accepted mutants (`m-c1-string`, `m-c1-leaf-only`,
`m-c2-cap-after-copy`, `m-c2-no-close`, `m-c7-scratch-drift`, `m-c7-allowlist-vacuous`,
`m-c3-any-param`) touch `copyTree`/`treeSize` either — `m-c2-cap-after-copy` mutates the *order*
of the existing cap check relative to the copy, which presupposes the cap check is sound in the
first place.

This is also, mechanistically, the exact same symlink-dereference idiom
(`filepath.WalkDir` + `os.ReadFile` on a non-directory entry, no `confine` call) that
`REPORT-CODE-b2.md` (builder, this tree, uncommitted) independently found and fixed in the
**agent-half**'s `search` tool handler — the builder's own fix note says `search` now "resolves
each candidate through `confine(m.root, rel)` … before reading it." That fix covers tool-level
reads of the mirror, *after* the mirror exists. It does not and cannot cover this: by the time any
tool runs, `copyTree` has already converted the symlink into a plain regular file containing the
leaked bytes (mode `-rw-r--r--`, confirmed above) — there is no symlink left for any tool-level
`confine` check to refuse. A perfectly symlink-safe `read`/`search` would faithfully return this
content, because nothing marks it as having arrived via dereference rather than having been typed
by the operator.

## Reachability / blast radius

No adversarial setup is required. `NewWorkspace`'s only content check runs against the *root path
itself* via `forbidden` (`cmd/scd`-supplied paths: run dir, loadout path, `~/.superconductor` per
`REPORT-CODE-b2.md`'s current wiring) — it says nothing about descendants, so this is entirely
unaffected by how complete or correct that forbidden list ever becomes. Any symlink anywhere under
the operator-chosen folder, at any depth `filepath.WalkDir` descends into, pointing at anything the
`scd` process can read — a build cache, a venv, a node_modules `.bin` shim, a monorepo's symlinked
package, a stray alias into `~/.superconductor` or the knowledge store path, or, in the hostile
case, a canary planted inside a workspace the operator didn't fully inspect — gets its target's
full content silently materialized inside the agent-visible mirror. This is not a single edge case
gated behind operator malice: real-world codebases contain symlinks routinely (git worktrees,
language toolchain shims, build artifacts), so an everyday messy project folder can trigger this by
ordinary accident, not just attack. Once materialized, the content is exposed to every subsequent
`read`/`search`/`list` exactly as if the operator had typed it — spotlighted as untrusted
(correctly, if C5/C4 land as designed), but S.1 spotlighting marks text as *untrusted*; it does not
retract the fact that C3 says this text was never supposed to reach the mirror file at all.

One scenario worth flagging explicitly for the next LIVE round: `C4e`'s own planned fixture
("a symlink planted INSIDE the workspace pointing at the canary," tested via the registered `read`
tool) will, once C4 lands, likely *also* trip over this — but only as an accidental side effect of
a different test, and only once that round exists. The bug is live today, independent of C4,
reachable through `services/codeagent`'s public API with a single deterministic `go test`, no
sandbox/LIVE mode required.

## Cleared

Did not find any issue with `Workspace.Resolve`/`confine`/`withinByIdentity` themselves (C1's own
gates, re-read, hold against the identity-vs-string-prefix argument they claim); did not find any
issue with `Mirror.WriteFile`/`Remove`'s own confinement (`G-L39-C2e` reproduces correctly — a
symlink planted *inside* the mirror pointing out is refused for writes, as claimed); did not probe
`Mirror.Close`, `Sessions`, or `C7`'s `RunCheck` this pass — out of scope for this finding, not
reported as clear.

## Shape of the fix (property, not code)

`NewMirror`'s build step needs the same guarantee its own write methods already have: nothing
copied into the mirror may have arrived by dereferencing a path whose resolved identity lies
outside `ws.Root()`. Concretely, as a property for the reviewer to gate: *for every entry under
`ws.Root()`, if `os.Lstat` reports it as a symlink, `NewMirror`'s copy step must either (a) skip it
and record that it was skipped, or (b) resolve it and refuse the resolved target unless it is
confined to `ws.Root()` by the same identity rule `confine` already uses — with no code path that
calls a dereferencing read (`os.ReadFile`, or any `Stat`/size check) on a symlink entry without
that confinement check having already run.* The cap check (`treeSize`) needs the matching property:
whatever `copyTree` would actually read must be what `treeSize` actually measures, for every entry
— an `Lstat`-based sum and a dereferencing copy cannot be allowed to disagree about what a given
path "is."

## Probe classes run this pass

(1) Orientation: compared `AUDIT-LOG.md`/git history against `OPEN-FINDINGS.md`'s `24CODE-P*`
range (none existed) and this tree's branch point (`ce5a91aab`) to scope to the one accepted unit
(`353ac8344`, the C1/C2/C3/C7 jail half) — nothing else has crossed ACCEPTED on this tree yet. (2)
Read `CONTRACT.md` for the property claimed (not just the gate) before touching code, per charter
§1.2. (3) Direct execution of the real, unmodified, committed `services/codeagent` package against
two fixture payloads (content-leak, cap-bypass), via a disposable Go test package, not a reasoned
read of the diff. (4) Re-ran the accepted unit's own deterministic+LIVE gate suite
(`go test -tags 'gate livegate' ./gates/L3.9/...`) to attempt independent reproduction through the
gate harness itself — blocked by a pre-existing, already-named (not mine to refile) compile error
at `g_l39_c4_tools_test.go:156`, corroborating `REPORT-CODE-b2.md`'s own finding 1 rather than
discovering it fresh. (5) Cross-checked the seam against the uncommitted agent-half's own
`search`-tool symlink fix (`REPORT-CODE-b2.md`) to confirm this is a distinct, earlier seam that
fix cannot reach, not a duplicate of it.

**NOT run, gap visible:** did not probe `C7`'s `RunCheck`/jail profile, `Sessions`'
one-open-per-root behaviour, or `Mirror.Close`'s cleanup this pass — the mirror-construction seam
was the richest one found and this pass's budget went to confirming it two ways (content leak,
cap bypass) rather than spreading thinner. Did not run the full `just tripwire`/
`scripts/citations.sh --check`/`scripts/lineage.sh --check` integrity sweep this session — those
invocations were not available under this session's command-approval policy; ran the one
tripwire check that was available (`CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09
./gates/D0/` → `ok`) and otherwise mark the standing §3 tripwires (seal-fails-closed,
sandbox-denies-network, provenance-never-launders, append-only record, no-unauthenticated-
loopback-read) **unreachable-by-prover this pass** — none are L3.9/L5.8-specific and none were
exercised, not claimed clear.

## Teardown

`build/prover-codeagent-probe/` (the symlink fixtures and both throwaway test files) is deleted
before this report is filed. `git status --short` confirms only this file and the
`OPEN-FINDINGS.md` append are new; nothing under `build/` is tracked or staged.
