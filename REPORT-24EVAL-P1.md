# REPORT — 24EVAL-P1, the sanctioned eval runner

**Lane:** builder, under the standing P21 pin (`ops/conductor/ADDENDUM.md` §4), step 1 of "THIS
CYCLE'S ORDER" (2026-09-23). Picks up at `REVIEW-r208-gate-24EVAL-P1-eval-runner.md` /
`gates/eval-runner/CONTRACT.md`.

## What I built

- `scripts/eval-run.sh` — pure POSIX `sh`, no new dependency (no `jq` on this box; checked). Hand-rolls
  a small JSON reader (compact-outside-strings → brace-depth object split → single-key extractor) since
  the registry schema (CONTRACT.md §1) is simple and entirely ours; a second interpreter under
  `scripts/` would itself be an A05 violation (only `eval/`, `ingestion/`, `sandbox/` are exempt
  top-level dirs — confirmed with `go test -tags gate -run TestA05_PythonZoning ./gates/antipattern/`,
  green).
- `eval/registry.json` — committed `[]`. Not populated with P21's production entries (CONTRACT §1: a
  separate, reviewed act) — this is table-stakes so the tool answers something at HEAD against the
  real tree at all, rather than `CANNOT ANSWER` on every unrooted invocation.
- `TODO-24EVAL-P1-builder.md` — the plan and the ordering/implementation calls I made that CONTRACT.md
  left open (check ordering beyond the two pinned constraints, the EV3 lineage-floor padding, the EV7
  detach mechanism).

## Gate state

```
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/eval-runner/...
```
**25/28 green.** `go vet -tags gate ./gates/eval-runner/...` clean. 3 failures — all three are gate/
fixture bugs, not runner bugs; argued below per `gates/README.md` ("say so, with the argument, and
stop. Do not route around it"). I did not touch `gates/`.

### 1. `TestGEV2_UntrackedNewInputSetRefused` — the fixture's own `git add -A` commits the thing it means to leave uncommitted

The test writes `eval/goldset/fresh.json`, deliberately **never commits it**, then calls
`fx.registerAndCommit(...)` to register an entry pointing at it, and expects `REFUSED
uncommitted-input-set`. But `registerAndCommit` → `commitAll` runs `git add -A; git commit`, which is
repo-wide, not scoped to `eval/registry.json` — so it also stages and commits the untracked
`fresh.json` in the SAME commit. I verified this mechanically (temporary debug instrumentation, since
removed):

```
DEBUG input_set_rel=eval/goldset/fresh.json
39bf252 register
5c5f6b3 seed
{"cases": [9]}
EVAL-RUN: STARTED run=...
```

`fresh.json` **is** at HEAD, byte-identical to the working tree, by the time `--eval fresh` runs (a
separate process invocation, after the commit). CONTRACT.md §3's own text: "grading requires that
exact content to already be at HEAD, which requires a commit — a separate act, observable in `git
log`" — that's exactly what happened here. My runner's `git show HEAD:<input_set> | cmp` check is the
literal EV2 mechanism from §3, and by §3's own plain reading this case clears the check. The fixture's
intended shape (grade something that was never committed) never actually occurs — `commitAll`'s
`git add -A` accidentally launders it into the same commit as its own registration. This is a
`helpers_test.go` bug (repo-wide `add -A` in a shared test helper), not a CONTRACT ambiguity or a
runner defect.

### 2 & 3. `TestGEV4_NonOllamaLoopbackHostRefused` / `TestGEV4_OllamaHostReachesControl` — a fixture script literally named `random.py` shadows the stdlib on this box's Python

Both fail with the SAME cause, independent of which host `netcheck.py` targets:

```
File ".../urllib/request.py", line 97, in <module>
    import tempfile
File ".../tempfile.py", line 45, in <module>
    from random import Random as _Random
ImportError: cannot import name 'Random' from 'random' (consider renaming
'.../eval/scripts/random.py' since it has the same name as the standard library module
named 'random' and prevents importing that standard library module)
```

`newFixture` (`helpers_test.go`) seeds `eval/scripts/random.py` (EV8's fixture script) into the SAME
directory as `netcheck.py` (EV4's fixture script) for EVERY test, regardless of which one a given test
actually exercises. CPython inserts a script's own directory at `sys.path[0]`, so any script run from
`eval/scripts/` shadows the real `random` stdlib module with the fixture's `random.py` — and
`netcheck.py` needs the real one transitively (`urllib.request` → `tempfile` → `random.Random`, a
Python ≥3.13 stdlib change). Confirmed independent of any runner behavior: this box runs
`python3 --version` → `3.14.6`, and the collision reproduces for ANY script invoked from that
directory that imports `urllib.request` — it has nothing to do with `no_proxy`/`http_proxy` values,
ordering, or which host is targeted (both the refusal case and the control case hit the identical
`ImportError`, before the script's own network logic ever runs). This is a fixture file-layout bug
(two sibling fixture scripts sharing a directory, one shaped like a stdlib module name), not something
the runner can or should route around — forcing a Python-specific `-I` invocation flag onto an
otherwise-opaque registered script is not in CONTRACT.md and would be inventing behavior, not
implementing it.

**I could not exercise EV4's actual property (the proxy-trap correctness) against this fixture as
written on this box.** I re-derived the `no_proxy`-scoped-to-`$OLLAMA_HOST` logic against CPython's
`urllib.request.proxy_bypass_environment` semantics by hand (exact host:port match required; a
same-family-but-different-port loopback host does NOT bypass the proxy) and believe it is correct, but
this is asserted, not measured — a hole, not a claim of done.

## Integrity checks

```
CGO_ENABLED=1 go build ./...                                          # clean
sh scripts/citations.sh --check                                       # violations=0
sh scripts/lineage.sh --check                                         # violations=0, files=390
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     # ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/antipattern/...      # A03 red as committed-by-design
                                                                        # (27-entry ledger unchanged,
                                                                        # TestA03Ledger confirms); A04
                                                                        # and A05 green.
```

## HOLES

- **EV4 is unverified on this box** (see above) — the two failures are fixture bugs, but that also
  means EV4's actual property never went green here. Worth a from-scratch rerun once the fixture is
  fixed, not just trusted from my hand-derivation.
- CONTRACT.md §4's lineage delegation ("write the tag into a throwaway file... run
  `scripts/lineage.sh --check --root <dir>`") doesn't mention `lineage.sh`'s own anti-vacuity floors
  (`nfiles<25`, `ntaglines<1`), which a genuinely single-file scratch dir always trips (measured:
  `CANNOT ANSWER — only 1 file(s) walked, floor 25`). I padded the scratch dir with 26 harmless `.sh`
  files so the delegation actually terminates in `0`/`1` per model. If the reviewer wants a different
  fix (e.g. an explicit floor exemption in `lineage.sh` for a marked scratch invocation), that's a
  change to a shipped script I didn't think was mine to make unilaterally for one caller's
  convenience — flagged in `TODO-24EVAL-P1-builder.md`, not routed around silently.
- `--out`'s shape check vs EV1–EV3 vs EV5's out-exists check: CONTRACT only pins "bad-out before any
  registry lookup" and "EV2 before EV3 and before the script runs." I ordered EV5 (out-exists) last,
  right before starting. No test exercises the cross-ordering; recording the choice since CONTRACT.md
  says a departure from anything it doesn't pin is still worth a recorded reason.
- `digest=` in the `MODEL:` header line reuses `ollama list`'s second column (fixture's own ID/digest
  proxy) rather than a second `ollama show` call — CONTRACT.md §8 explicitly leaves the real mechanism
  to the builder ("a fixture concern"); flagging the choice in case the reviewer wants a distinct
  `ollama show`-based digest for the real (non-stub) `ollama` binary's actual output shape, which I
  have not tried against a real, resident model on this box.

## Next

Reviewer: mutant pass on `gates/eval-runner/` (§3 of `docs/03-METHOD.md`'s sequence) is blocked on
these 3 fixture holes being resolved or accepted-as-is — mutants are written against a green gate, and
these three are red for reasons outside the implementation. Once resolved, this unblocks the pin's step
2 (re-derive the `D-18` re-grade via the runner) and step 3 (the 120-control instrument on the clean
gpt-oss+gemma4 pair).
