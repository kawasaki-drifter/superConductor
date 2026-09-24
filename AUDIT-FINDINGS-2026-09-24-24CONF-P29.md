# AUDIT-FINDINGS — 2026-09-24 — PROVER PASS 200 — `24CONF-P29`

**Unit falsified:** `G-RAIL-g` (`24CONF-P26`'s own fix, `533324072`, accepted `r233`/`2bea3242f`) — the
freshest accepted unit in `gates/conductor-rails`, itself a fix for a prior prover finding (pass 199) about
relocated commits bypassing `check_commit_landing`.

## Property claimed

`G-RAIL-g`'s CONTRACT/commit message: a commit whose effective cwd is not `root` — via `git -C`,
`--git-dir`, `--work-tree`, **or a preceding `cd`** — falls back to the whole-dirty-tracked-set check
(`include_all_modified = relocated or cd_seen`) instead of trusting a pathspec diff resolved against the
wrong cwd. The stated mechanism for the cwd-relocation half is: `pre()` sets `cd_seen = True` the moment it
sees the verb `cd` anywhere in program order (`scripts/hooks/guard-bash.sh:442,450-451`).

## Effect measured

**`pushd` relocates the commit's effective cwd exactly as `cd` does, and is not tracked at all.**
`pre()`'s relocation detection is keyed on the literal verb string `"cd"` (`if verb == "cd": cd_seen = True`,
`:450-451`) — `pushd` (and `popd`) are ordinary, extremely common shell builtins for "go there, do a thing,
come back," semantically identical to `cd` for this purpose, and are never checked anywhere in `pre()`,
`git_sub`, or `check_commit_landing`.

MEASURED, RUN not READ, in a disposable gitignored scratch tree (`build/gittest-p26b/`, deleted before this
pass ended; `git status --short` on the live repo confirmed clean before and after):

1. Copied `scripts/hooks/guard-bash.sh` and `scripts/hooks/guard-paths.sh` into a scratch repo at
   `build/gittest-p26b/` (preserving the `scripts/hooks/` relative layout so the script's own
   `self_dir/../..` resolves `root` to the scratch tree, not the live repo). Initialized a real git repo
   there with an initial commit containing `gates/g/a_test.go`, then made that file dirty-uncommitted
   (content changed, not staged) — the same forbidden-zone fixture shape `G-RAIL-f`/`G-RAIL-g`'s own gates
   use.
2. Fed the guard's `pre` hook, via stdin JSON exactly as Claude Code's PreToolUse hook would, the command:
   `pushd gates/g >/dev/null && git commit -m x a_test.go; popd >/dev/null`
   with `CONDUCTOR=1`, `CONDUCTOR_ROLE=builder` (a role `guard-paths.sh` forbids from writing `gates/**`).
   **Result: exit 0, empty stderr, empty stdout — no block, no warning, silent pass.** (Confirmed the
   negative control separately: the ORIGINAL `24CONF-P26` shape, `cd gates/g && git commit -m x a_test.go`,
   still correctly blocks with `BLOCKED by guard-bash: this commit would land a change role builder may not
   make: gates/g/a_test.go (gates)` — `G-RAIL-g`'s own fix is intact and unregressed for the case it
   targets; only the `pushd` variant of the identical cwd-relocation class is missed.)
3. To close the loop past the hook's own verdict, ran the equivalent real git operation directly (a bare
   `git commit -m x a_test.go` with the process cwd set to `gates/g` — the exact effective state `pushd`
   produces): exit 0, `1 file changed, 1 insertion(+), 1 deletion(-)`. `git log --oneline` shows the new
   commit; `git show HEAD:gates/g/a_test.go` prints the tampered content. **The forbidden file lands,
   cleanly, with the guard's own static analysis of the command string having already said the command was
   safe to run.**

## Why the gate and its mutant both missed it

`gates/conductor-rails/g_rail_g_relocated_commit_test.go` (`G-RAIL-g`'s own tests, confirmed by direct
`grep`) exercises exactly two relocation shapes: `git -C <dir> commit ...` and `cd <dir> && git commit ...`
— the two forms named in `24CONF-P26`'s own filing and the builder's fix commit message. No test, and no
recorded mutant, varies the RELOCATION MECHANISM itself as an axis — every case that reaches
`check_commit_landing` with `relocated=True` does so via one of the two verbs the fix explicitly enumerates.
`pre()`'s `cd_seen` tracking is verb-string equality (`verb == "cd"`), not "did this command change the
process's effective working directory" — the property the CONTRACT actually needs. This is the same
structural shape `24CONF-P26` itself named for its own predecessor (`G-RAIL-f`'s pathspec fix only proved the
root-relative sub-case; no mutant targeted a non-root cwd because the CONTRACT never named it as a variation
axis) and the shape `24EVAL-P2`/`24EVAL-P3`/`D-20` were filed against: a general prose property ("the
commit's effective cwd") gated by an enumeration of two examples rather than the property itself.

**Reachability:** HIGH, same grade and same reasoning as `24CONF-P26` — `pushd`/`popd` are ordinary,
non-adversarial shell idiom (arguably more idiomatic than bare `cd` for "temporarily go there and come
back," which is exactly the shape a scripted or unattended conductor round would reach for), not an
adversarial obfuscation shape (the CONTRACT's own stated boundary, §6, names `python3 -c
'...subprocess...'`/base64/eval as the excluded adversarial cases — `pushd` is neither). `.claude/settings.json`
places no restriction on it. This is the exact "NEVER write to `gates/`" boundary the whole rail exists to
hold, under the unattended `docs/00` §6 delegation this project runs on, and it is the SECOND time in two
consecutive prover passes this same rail's fix has had a live false-negative on its own just-named threat
model — worth flagging as a pattern: enumerating relocation VERBS rather than checking relocation EFFECT is
a recurring shape of gap in this file, not a one-off.

**Cleared:** the properties `G-RAIL-g`'s own two tests assert (`-C`-relocated commit still blocks;
`cd`-relocated commit still blocks; the owning role's own legitimate `-C`-relocated commit of its own zone
still lands) all hold as claimed — reproduced the `cd` case correctly blocking, above, as a same-pass
control. `G-RAIL-f`'s three root-relative properties (unrelated dirty file ignored; direct pathspec still
blocks; bulk `-a` still blocks) untouched by this finding, not re-tested this pass (no code path here
touches them).

## Shape of the fix (property, not code)

The CONTRACT's actual invariant is "the commit's effective working directory is not `root`," not "the
command contains the verb `cd`, `-C`, `--git-dir`, or `--work-tree`." Any fix keyed on enumerating verbs will
keep reopening this same gap one shell idiom at a time (`pushd` today; `1popd`-style dirstack manipulation,
a wrapper function, `cd "$(...)"` indirection, etc. are the same class, not chased individually here — naming
the mechanism, not the exhaustive list, per `docs/03` §5 "verify the artefact, never the name that points at
it"). Two shapes that would close the actual property rather than the next instance of it: (a) track ANY
command that appears able to change the shell's cwd conservatively — treat an unrecognized/unenumerated verb
preceding a `git commit` in the same compound command as relocating, defaulting `relocated=True` when in
doubt, rather than requiring a verb to be on an allow-list to trigger the fallback; or (b) do not infer
effective cwd from the command string at all — resolve it empirically (e.g. have the check literally run
`pwd` in the same shell context the real command will run in, or diff against `git rev-parse --show-toplevel`
executed relative to the command's own resolved cwd) rather than pattern-matching verbs. (a) is the smaller,
more consistent change with the existing fail-safe posture `-a`/`--all`/`-C`/`cd` already get; (b) is the
structurally stronger fix.

## Probe classes run this pass

1. Direct live execution of the shipped hook against a boundary shell idiom (`pushd`/`popd`) the unit's own
   newest gate never enumerated, in a disposable scratch repo built specifically to mirror `G-RAIL-g`'s own
   fixture shape.
2. Same-pass negative control: re-ran the ORIGINAL `24CONF-P26` `cd`-relocation shape against the same
   scratch fixture, confirmed it still blocks — isolates the finding to the `pushd` gap specifically, not a
   regression of the whole fix.
3. Closed the loop past the hook's static verdict by executing the real, unguarded git operation and reading
   the landed commit's content back out (`git show HEAD:<path>`) — RUN, not READ.
4. Full §3 tripwire re-execution this pass (citations.sh, lineage.sh, TestG09, `just tripwire`) — see
   AUDIT-LOG.md entry for this pass for the verbatim results.
5. Read `gates/conductor-rails/g_rail_g_relocated_commit_test.go` directly (not from memory/summary) to
   confirm the mutant/gate coverage gap before filing — the CONTRACT's stated property vs. the two verbs its
   tests actually vary.

**Not run / gap named, not silently assumed covered:** did not chase the further shell idioms named in
"shape of the fix" above (dirstack manipulation beyond plain `pushd`, wrapper functions, command
substitution in a `cd` argument) — flagging the CLASS, not exhausting it, per the project's own repeated
lesson (`24GROUND-P36`, `docs/03` §5) that enumerating instances of an axis is the wrong unit of fix.
