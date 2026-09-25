# REPORT — `24CONF-P29` (HIGH), gate `G-RAIL-h`, `gates/conductor-rails`

**Lane:** builder. Gate authored `REVIEW-r242-24CONF-P29-gate-first-gRAILh.md` (reviewer, gate-first,
verified RED against `ceee9f875`).

## What I built

One change to `scripts/hooks/guard-bash.sh`'s `pre()`: `cd_seen` flips from an enumerated-verb check
(`verb == "cd"`) to fail-safe-by-default — `git` is the only verb the hook affirmatively knows cannot
relocate the invoking shell's own cwd, so any OTHER verb seen earlier in program order (`cd`, `pushd`,
`popd`, a wrapper function, anything not yet imagined) now sets `cd_seen = True`. This matches
`CONTRACT.md` §5d's stated invariant directly ("the commit's effective working directory is not `root`,"
not "the command contains one of a fixed list of verbs") rather than adding `pushd`/`popd` as two more
named cases to the same enumeration `24CONF-P26`→`24CONF-P29` already showed reopens per idiom.

Diff (33 lines, `scripts/hooks/guard-bash.sh` only):

```diff
-    cd_seen = False  # a `cd` earlier in program order relocates every git invocation after it (24CONF-P26)
+    cd_seen = False  # (comment expanded, see file)
     for verb, args in invs:
         why = denied(verb, args)
         if why: ...
         if verb == "ollama" and args and args[0] == "run":
             check_ollama_run(args)
-        if verb == "cd":
-            cd_seen = True
         if verb == "git":
             sub, rest, relocated = git_sub(args)
             if sub in HEAD_MOVERS and not (set(rest) & NON_MOVING):
                 movers.append((sub, rest, relocated or cd_seen))
+        else:
+            cd_seen = True
```

## Gate state

`CGO_ENABLED=1 go test -tags gate -v ./gates/conductor-rails/` — **24/24 PASS**, ~230s, including all
three `G-RAIL-h` tests (were RED at `ceee9f875` per the gating review):

- `TestGRail_h_PushdRelocatedPathspecCommitStillBlocksForbiddenFile` — PASS (part 1, the literal defect)
- `TestGRail_h_UnenumeratedRelocatingVerbStillBlocksForbiddenFile` — PASS (part 2, the generality property —
  a synthetic never-enumerated verb name is also treated as relocating, proving this isn't `pushd`/`popd`
  added as two more named cases)
- `TestGRail_h_PushdRelocatedCommitByOwningRoleStillWorks` — PASS (part 3, the owning-role control)

No regression: every pre-existing `G-RAIL-a` through `G-RAIL-g` test in the same run is still PASS
(`TestGRail_a_*` through `TestGRail_g_*`, full list in the run transcript). The `else: cd_seen = True`
branch only fires for a verb that is not `git`, so `ollama`, `denied()` handling, and `movers` construction
are unaffected in shape, only in which verbs now count toward `cd_seen`.

## Commands run

```
CGO_ENABLED=1 go test -tags gate -v ./gates/conductor-rails/        # 24/24 PASS, 230.2s
sh scripts/citations.sh --check                                     # violations=0
sh scripts/lineage.sh --check                                       # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # ok
CGO_ENABLED=1 go build ./...                                        # clean
```

## HOLES

- **None new against `G-RAIL-h` itself.** The fix is the narrowest change that satisfies all three
  CONTRACT parts; I did not find a shape it misses in the time available.
- **Carried forward, not mine to resolve:** `24CONF-P28` (HIGH, `G0.3v`, gated `r245`, reviewer-owned
  `scripts/mutants.sh`) is a distinct, still-RED gate on the shared mutant-sweep apparatus — unrelated
  code path to this fix, no overlap, not evaluated or touched here.

## Anything I think is wrong in the gate/contract

Nothing. `CONTRACT.md` §5d's three-part property is exactly what needed proving and the tests measure it
directly (a real command string parsed by the real `pre()`, not a mock of the relocation logic).

## Next

Reviewer lane: mutant pass owed before acceptance (`docs/03` §3) — run `sh scripts/mutants.sh --apply-all
gates/conductor-rails` to completion (foreground) once this commit lands, per `r242`'s own "Next" note.
