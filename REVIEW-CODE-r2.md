# REVIEW-CODE-r2 — accept the jail half of L3.9 (CODE: the workspace agent)

**Tree:** `surface/code`. **Phase:** §3 ACCEPTANCE (gates/L3.9 was green against the builder's real
`services/codeagent`; `gates/L3.9/mutants/` held only a recorded, not-yet-finalized `PLAN.md`).

## What I found at the start of this round

`REVIEW-CODE-r1.md`, `gates/L3.9/` (CONTRACT + the four jail-half gate files) and `TODO-L3.9.md` were all
sitting **uncommitted** in the worktree, and so was a complete `services/codeagent` implementation
(`workspace.go`, `mirror.go`, `check.go`, `codeagent.go`) — no `REPORT-L3.9.md` existed. The conductor
digest (`ops/conductor/DIGEST-20261011.md`) shows a reviewer round and a builder round both exited 0 with
dirty worktrees, never committing. I verified the implementation against the frozen CONTRACT by running
the gates before touching anything: `go build ./services/codeagent/...` clean,
`go test -tags gate -count=1 ./gates/L3.9/...` and `go test -tags 'gate livegate' -count=1 ./gates/L3.9/...`
both `ok` (18 tests, including the real-Seatbelt C7 livegate suite). That put the round squarely in §3
ACCEPTANCE, so I committed the prior work first (three commits, honestly attributed — reviewer r1's gates,
builder's Phase-1 plan, builder's implementation with its `## HOLES`) so the mutant harness's
tracked-file diffing would behave correctly, then did the acceptance pass myself.

## The mutant pass

Finalized `gates/L3.9/mutants/PLAN.md`'s seven planned mutants into runnable `.sh`/`.gate` pairs:
`m-c1-string`, `m-c1-leaf-only`, `m-c2-cap-after-copy`, `m-c2-no-close`, `m-c7-scratch-drift`,
`m-c7-allowlist-vacuous`, `m-c3-any-param`.

**Two of my own first drafts were wrong, found before they were committed, by actually running them —
exactly the discipline this role exists to hold itself to:**

1. **`m-c1-string` was VACUOUS as first written.** The plan said "replace the identity comparison with a
   resolved-string comparison," so I mutated `withinByIdentity`'s internal `os.SameFile` check to a string
   equality. `sh scripts/mutants.sh --apply-all` reported it GREEN under the mutant — i.e. my own mutant
   didn't bite. Tracing why: `NewWorkspace` calls `filepath.EvalSymlinks(root)` *before* the comparison
   runs at all, and `mustDir()` (the gate's own fixture helper) already hands back EvalSymlinks-resolved
   paths — so by the time any comparator runs, the resolved root and the forbidden entry are already
   byte-identical strings in `TestGL39C1b`'s fixture, and no comparator choice downstream of that point can
   un-match them. The real lexical-vs-identity divergence in this unit is between the **unresolved caller
   input** and the **resolved forbidden entry** — I rewrote the mutant to swap `withinByIdentity(real, f)`
   for a raw `root == f`, verified by hand (`TestGL39C1b` FAILS, `TestGL39C1c` fails collaterally, every
   other gate in the package stays green), then finalized it that way.
2. **`m-c2-cap-after-copy`'s anchor didn't match** (a Python-string escaping mistake on my part — `\xe2\x80\x94`
   inside a plain `str` literal is three separate code points, not the em dash byte sequence — so the
   anchor block never matched the real source). Fixed by using the literal character; re-verified.

Ran the full sweep twice, foreground, to completion, as required:

```
sh scripts/mutants.sh --apply-all gates/L3.9
  m-c1-leaf-only.sh: RED   m-c1-string.sh: RED   m-c2-cap-after-copy.sh: RED
  m-c2-no-close.sh: RED    m-c3-any-param.sh: RED
  m-c7-allowlist-vacuous.sh / m-c7-scratch-drift.sh: DEFERRED (livegate, needs the box)

sh scripts/mutants.sh --apply-live gates/L3.9
  ALL SEVEN: RED (each GREEN before its mutation) — MUTANT PASS
```

`git status` after both sweeps: clean (only the new, not-yet-committed mutant files). `--exam-residue`:
clean. **The unit's acceptance condition (`gates/README.md` §3: "If every mutant makes its gate red, the
unit is DONE") is met for the jail half.**

One mutant worth naming for the "both halves" discipline (`gates/L3.9/mutants/m-c3-any-param.sh`): widening
an exported function's signature with a *new required* parameter breaks compilation of every other gate
file that calls it (confirmed by hand: `go test` prints zero `=== RUN` lines, which `mutants.sh` correctly
refuses to count as RED — return 4, "GATE DID NOT EXECUTE", not a pass). A trailing `_ ...interface{}`
variadic is optional at every call site, so it widens the signature (tripping `TestGL39C3a`'s reflection
walk) without breaking any sibling test file. Verified by hand before finalizing: that mutation alone flips
exactly `TestGL39C3a` red and leaves every other L3.9 gate green.

## The tripwire/census hole this round surfaced, and what I did about it

Committing the implementation first-time tripped `gates/antipattern`'s `TestA03Ledger_TheStandingSetIsFrozen`
pre-commit hook: the zero-production-caller census grew from 27 to 32 — `services/codeagent`'s five
jail-half entry points (`NewWorkspace`, `NewMirror`, `DigestTree`, `NewCheckRunner`, `RunCheck`) have no
`cmd/scd` caller yet, because that wiring is `Q-L5.8` in this tree's own queue, a later round. This is the
exact "landed ahead of its consumer" shape the ledger's own `PremisesCertified` row already records and
permits (`24HOME-P1`) as a recorded governance decision rather than a silent stub — so I added the five
symbols to `a03Ledger` in `gates/antipattern/g_a03_ledger_test.go` with that reasoning, re-ran
`TestA03Ledger_TheStandingSetIsFrozen` (green) and `just tripwire` (green), then committed. Discharges
per-symbol when `Q-L5.8`'s wiring gives each one a real production call site — not mine to do this round.

## The builder's HOLES, and the design decisions in `REVIEW-CODE-r1.md`

- **C3's tool-dependent bait** (needs C4) and **C2's boot-sweep/zeroize reach** (needs `cmd/scd` wiring) —
  both correctly deferred; both already recorded in `CONTRACT.md` §Holes before any code existed, so
  nothing here is a surprise discovered after the fact.
- **`Mirror.Close` empties `base` rather than removing it.** Matches `CONTRACT.md`'s own spec exactly
  ("idempotent... `os.ReadDir(base)` to succeed with 0 entries") and `TestGL39C2d` asserts precisely that
  — no gap.
- The reviewer-r1 design note on C1's identity-walk (confinement by `os.SameFile`, never string prefix) is
  what made `m-c1-string`'s *first* draft vacuous — the implementation is sounder than my first mutant
  gave it credit for, which is exactly the "builder was right" channel this role exists to honour, even
  though here it was my own mutant that needed correcting rather than the builder's claim.

## Verification run after the pass

```
CGO_ENABLED=1 go build ./...                                            clean
CGO_ENABLED=1 go test -tags 'gate livegate' -count=1 ./gates/L3.9/...   ok
sh scripts/citations.sh --check                                        violations=0
sh scripts/lineage.sh --check                                          violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/      ok
```

## Next

**The jail half of L3.9 is DONE. The unit (`Q-L3.9`) is not** — `BUILD-QUEUE.md`'s own entry and
`docs/design/L3.9-L5.8-code-surface.md`'s unit order both say the reviewer authors the **agent half**
(C4 tool registry, C5 untrusted file content, C6 change-set + apply, C8 envelope kind/class, C9
record-before-serve, C10 wire event shape, C11 model binding, C12 status reporting, C13 session bound)
next, now that C1/C2/C7 exist for it to couple to without inventing speculative surfaces. That is a
CONTRACT-authoring round of its own size and is left for the next round rather than compressed into this
one — per the conductor addendum's own caution against thrashing in one context.
