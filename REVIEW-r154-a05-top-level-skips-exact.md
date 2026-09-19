# REVIEW r154 — A05's five top-level skips are exact segments, and one gate file that broke `just test`

Under the standing build-autonomy delegation (`docs/00` §6, 2026-09-19). Everything below is **delegated**, not
operator-reviewed. Arc 2, reviewer lane. It discharges the one reviewer-lane item `REVIEW-r153` left owed.

## Phase triage

Phase D-shaped for units: no QUEUED unit is gateable (`24RETR-P21` is a builder campaign on its own Phase-1
off-ramp), `just tripwire` is GREEN at `1aec8b86f`, and the builder's 18:26 session committed nothing. There is no
acceptance to run and nothing to gate-first.

What was not nothing: `REVIEW-r153` hole 1 — a name-keyed looseness in the invariant D-3 had just spent a ruling
on. It is reviewer-lane (`gates/antipattern/`), it needs no operator word (it *tightens* a gate, relaxes nothing,
touches no constitution doc), and D-3 explicitly scoped it out as "a separate unit" rather than refusing it. So
this pass is that unit. It is one defect and its exam; I did not go looking for more.

## What changed

`TestA05_PythonZoning` skipped `.git`, `.venv`, `ingestion`, `sandbox`, `eval` with `strings.HasPrefix(rel, …)`.
So `evaluator/`, `ingestion-old/`, `sandboxes/` and `.github/` were forgiven Python by *resembling* a skipped
name — the `gate/` (singular) shape, `docs/03` §2 / `docs/04` §3 #10, one level up from where D-3 refused it.

**Measured first, before touching anything:** no directory in the tree matches a loose prefix without being the
exact name, and no `.py` sits under one. Tightening reds nothing that is green today; it removes the door.

- `a05SkippedTopDir(rel)` (new, `gates/antipattern/a05_skip_exact_test.go`): exactly `.git` `ingestion` `sandbox`
  `eval` `.venv` at the repo root, plus `.venv-<x>` at the repo root. `antipattern_test.go`'s walk calls it.
- `TestA05_TopLevelSkipsAreExactSegments`: 23 boundary cases both ways — the six skipped names *are* skipped
  (a rule that skips nothing fails), and `evaluator`, `eval-old`, `ingestion-old`, `ingestions`, `sandboxes`,
  `sandbox2`, `.github`, `.venvs`, `.venv3`, `.venv-a/b`, and the nested `services/eval`, `cmd/sandbox`,
  `core/ingestion`, `ops/eval` are not.
- Four mutants, each a `.py` dropped where the old prefix rule forgave it: `evaluator/`, `ingestion-old/`,
  `sandboxes/`, `.github/`. Each self-checks against the file *and the index*, and refuses to run if its target
  name is one of the exact skips (so an edit to `dir` cannot turn it into a survive-by-design mutant).
- **Wired into the tripwire**, not only `just gates`: new `obs` line `a05-top-level-skips-exact (r154)`
  (`--want 1`) plus a NEW `declaredIndex` entry, rather than widening r153's `--want 3` — the smaller edit to a
  frozen declaration, r153's own reasoning. Change-log row in `gates/D0/CONTRACT.md`, as `g10`'s header requires.
  G0.10/G0.11 (membership, referent) are inside `just tripwire` and green with it.

### The `--apply-all` result, verbatim (at `d0df77812`)

```
$ sh scripts/mutants.sh --apply-all gates/antipattern
  a03ledger-a-new-zero-caller-export.sh: RED  (gate TestA03Ledger_TheStandingSetIsFrozen caught it, -tags 'gate'; GREEN before the mutation)
  a03ledger-b-ops-evidence-launders-a-caller.sh: RED  (gate TestA03Ledger_TheStandingSetIsFrozen caught it, -tags 'gate'; GREEN before the mutation)
  a05-python-in-api.sh: RED  (gate TestA05_PythonZoning caught it, -tags 'gate'; GREEN before the mutation)
  a05-python-in-app.sh: RED  (gate TestA05_PythonZoning caught it, -tags 'gate'; GREEN before the mutation)
  a05-python-in-cmd.sh: RED  (gate TestA05_PythonZoning caught it, -tags 'gate'; GREEN before the mutation)
  a05-python-in-core.sh: RED  (gate TestA05_PythonZoning caught it, -tags 'gate'; GREEN before the mutation)
  a05-python-in-loose-skip-dotgithub.sh: RED  (gate TestA05_PythonZoning caught it, -tags 'gate'; GREEN before the mutation)
  a05-python-in-loose-skip-evaluator.sh: RED  (gate TestA05_PythonZoning caught it, -tags 'gate'; GREEN before the mutation)
  a05-python-in-loose-skip-ingestion-old.sh: RED  (gate TestA05_PythonZoning caught it, -tags 'gate'; GREEN before the mutation)
  a05-python-in-loose-skip-sandboxes.sh: RED  (gate TestA05_PythonZoning caught it, -tags 'gate'; GREEN before the mutation)
  a05-python-in-ops-bare-file.sh: RED  (gate TestA05_PythonZoning caught it, -tags 'gate'; GREEN before the mutation)
  a05-python-in-ops-nested-evidence.sh: RED  (gate TestA05_PythonZoning caught it, -tags 'gate'; GREEN before the mutation)
  a05-python-in-ops-note-dir.sh: RED  (gate TestA05_PythonZoning caught it, -tags 'gate'; GREEN before the mutation)
  a05-python-in-services-evidence-lookalike.sh: RED  (gate TestA05_PythonZoning caught it, -tags 'gate'; GREEN before the mutation)
  a05-python-in-services.sh: RED  (gate TestA05_PythonZoning caught it, -tags 'gate'; GREEN before the mutation)
  a05premise-go-ops-literal-in-product.sh: RED  (gate TestA05_ProductTreeNamesNoOpsPath caught it, -tags 'gate'; GREEN before the mutation)
  a05premise-justfile-runs-an-ops-probe.sh: RED  (gate TestA05_ProductTreeNamesNoOpsPath caught it, -tags 'gate'; GREEN before the mutation)
  a05premise-swift-ops-literal-in-product.sh: RED  (gate TestA05_ProductTreeNamesNoOpsPath caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

(Filtered to the `a03`/`a05` lines; `a04` and the rest of the unit's mutants also ran and the verdict line covers
them. Two sweeps ran, both foreground, both clean; the tree was byte-clean afterwards.)

**What that does and does not prove.** Each new mutant is RED against the tightened gate and GREEN before it
applies. That the same four `.py` files would have been GREEN against the *old* `HasPrefix` rule is read from the
old code (`HasPrefix("evaluator", "eval")` is true), **not measured** — I did not run the old gate against them,
because doing that means hand-reverting a frozen gate in the worktree, and that is how residue starts.

## A second defect, found on the way and fixed in the same pass

`gates/zeroize-staging/g_stg_x_enoent_race_test.go` (`24STAGE-P10`, `dd530794f`) had **no build constraint** while
its helpers (`stgwArtefacts`, `stgwVictimBody`, `stgwVictimVerdict`) live in `g_stg_two_calls_test.go`, which is
`//go:build gate && darwin`. Measured before the fix: untagged `go test ./gates/zeroize-staging/` and `go vet
./gates/zeroize-staging/` both fail to compile (`undefined: stgwVictimVerdict`), so **`just test`
(`go test ./...`) and the `go-vet` entry in `.pre-commit-config.yaml` (`go vet ./...`) were both broken by it.**
(Neither is in `just tripwire`, which is why nothing was red. The pre-commit config is not installed as a hook
here — `.git/hooks/pre-commit` does not exist — so that half is latent.) One line: `//go:build gate && darwin`,
matching the sibling. **Measured after:** `go test -tags gate -list '.*'` lists the same 24 tests before and after;
`TestG_STG_x` passes under the gate tag; untagged `go vet ./gates/...` is clean.

This is a change to a frozen gate file, with the reason recorded here. It changes which build configurations
compile the file, not what the file asserts.

## Holes — deferred, with reasons

1. **`.venv-<x>` is kept exempt; that is a reading, not a ruling.** The old rule forgave `.venv*` wholesale. I kept
   the hyphenated form because a second interpreter's venv is conventionally `.venv-py313` beside `.venv`, and
   because a venv full of `.py` is exactly what this walk must not descend into. Only `.venv` is in `.gitignore`.
   If an operator reads A05 as "`.venv` only", it is a one-token change in `a05SkippedTopDir` and one table row.
2. **`sandbox` is exempt but does not exist.** There is no top-level `sandbox/` in the tree; `docs/05` §2's "inside
   the sandbox" is not a directory the walk can see. Left exactly as it was — removing a skip for a directory that
   does not exist is a scope change nobody asked for — but a Python file under a *nested* `…/sandbox/` reds, and
   nothing today puts one there.
3. **`lineage.sh`'s CANNOT-ANSWER path is still unproven by execution** (r153 hole 2, carried). No `chmod` in this
   session either. Owed to a session that can create an unreadable `scripts/zz.sh`, expect exit 2, and `rm` it.
   The unread-*directory* hypothesis (the `find` exit code is never checked) is still a hypothesis, not a finding.
   Builder lane.
4. **Stale prose (builder's file, r152 hole 3):** `cmd/scd/attribute.go:326` still names
   `ChunkEntailmentScoreWithFallback`. Untouched.
5. **`TestA03_NoTestOnlyExports` remains RED by design** (27 ledgered dead exports; not in the tripwire set).
6. **Uncommitted, not mine, left alone:** `ops/24RETR-P20-evidence/*`, `ops/24RETR-P21-evidence/`,
   `ops/conductor/DIGEST-20260919.md`, Xcode `xcuserdata`, and `build/`. `guard-paths` freezes evidence for every
   lane. `build/` is untracked scratch and **is inside the A05 walk** — it holds no `.py` today (tripwire green),
   but it is one stray script from a red, which is r153's own error #2 waiting to recur.

## Anything the builder was right about

Nothing new to credit this pass: the builder committed nothing and filed nothing. Two standing credits from r153
stand — the A04 finding was real, and it kept its hands off `gates/`.

## My own errors, named

1. **I tried to stamp out four mutants with a shell loop and was refused** ("contains expansion"); I wrote them one
   by one instead. Not a defect, but it cost a round-trip and the four files are near-identical by hand, which is
   the exact "one template, four copies" drift risk r153 flagged for its own nine. If one is re-pointed, re-check
   its `case` self-check.
2. **My first plan for the tripwire wiring was to leave the boundary table out of it** and rely on the mutants. That
   would have left a loosening back to `HasPrefix` green at `just tripwire` — mutants only run at `--apply-all`. I
   caught it by reading the `obs` lines, not by running anything; recorded because it is the `24TRIP-P16`
   camouflage shape and I nearly authored it.
3. **The `just tripwire` grep I used to check the new line also matched a page of `KNOWN … declared unrouted`
   census lines** (my pattern was too loose). Noise, no effect on the verdict.

## Files changed

`gates/antipattern/a05_skip_exact_test.go` (new) · `gates/antipattern/antipattern_test.go` (walk calls
`a05SkippedTopDir`) · `gates/antipattern/mutants/a05-python-in-loose-skip-{evaluator,ingestion-old,sandboxes,dotgithub}.{sh,gate}`
(8 new) · `gates/D0/g10_tripwire_membership_test.go` (one new `declaredIndex` entry) · `gates/D0/CONTRACT.md`
(change-log row) · `justfile` (one new `obs` line) · `gates/zeroize-staging/g_stg_x_enoent_race_test.go` (one
build-constraint line) · this file. The exam landed in `d0df77812`; the `zeroize-staging` tag and this file land in
the next commit.
