# REVIEW-24TRIP-P2 — a standing per-round observer for the fake-control gate

**Lane:** REVIEWER. **Finding:** `OPEN-FINDINGS.md` 24TRIP-P2 (prover pass 14, HEAD `0b31ce6`).
**Phase:** an `OPEN · REVIEWER`-lane row — worked as a frontier item (`docs/03` §, `OPEN-FINDINGS` rules).

## The defect

The antipattern package is the project's own green-lie detector. But `go test -tags gate ./gates/antipattern/`
is **permanently FAIL** from the A03 governance-precedes-consumer ledger (dead-wire seal symbols
`NewSealedStore`/`UnsealDEK`/…), so the *package verdict cannot distinguish A04-green from A04-red*. And the
`just tripwire` `-run` subset omitted `TestA04`/`TestA05` entirely. Net: the fake-control check had **no
per-round observer**, and a `|| true` fake control regressed **silently for 9 commits** (`867a6ea..a324a30`)
until an out-of-loop DRY pass caught it. This is the 23META-M1 "finding with no receptacle" shape applied to a
gate: no mutant can catch "the verdict is never looked at."

Both halves of the defect re-measured by execution this pass:

```
$ go test -tags gate -count=1 ./gates/antipattern/            # whole package
  .../services/seal/sealedstore.go:24:1 NewSealedStore
  docs/04 #11/#12. Wire it or delete it. A stub is a lie with a timestamp.
FAIL	superconductor/gates/antipattern	0.462s        # <- A03-red masks everything

$ go test -tags gate -count=1 -run 'TestA04_NoFakeControls|TestA05_PythonZoning' ./gates/antipattern/
ok  	superconductor/gates/antipattern	0.206s        # <- A04/A05 verdict, isolable
```

## What I did

**Fix — `justfile` `tripwire` target (assembly, `-run` over frozen gates; touches no gate file).** Added a
standing per-round observer that runs exactly the **LIVE antipatterns** — `TestA01|TestA02|TestA04|TestA05`,
**excluding only A03** (the by-design-RED ledger) — against `./gates/antipattern/`, aggregated into the
target's fail code (`det3`). A fake control / constant predicate / declared-but-not-real flag / core-Python
regression now reds the per-round tripwire **independent of the A03-red package verdict**.

- **Chose option (a) generalized, not (b).** The finding offered (a) "add TestA04/TestA05 to the `-run` subset"
  or (b) "split the A03 ledger into its own package." I took (a)'s *mechanism* but widened the `-run` to the
  whole live-antipattern set (A01/A02/A04/A05), which achieves (b)'s stated strength — "un-mask **every**
  future antipattern regression" — **without relocating a frozen gate**. A package split would move `TestA03`
  (itself a live docs/04 #11/#12 check that happens to be RED as the ledger) and disturb the A03-count
  mechanics for no additional observability the `-run` doesn't already give.

**Teeth — `gates/antipattern/mutants/a04-fake-control-in-script.{sh,gate}`.** The antipattern package had
**zero recorded mutants** despite being the green-lie detector. Added the exact demonstrated regression
(a `|| true` appended to the resident-model check at `scripts/run.sh:71`). Certified RED via the runner:

```
$ sh scripts/mutants.sh --apply gates/antipattern/mutants/a04-fake-control-in-script.sh
  a04-fake-control-in-script.sh: RED  (gate TestA04_NoFakeControls caught it, -tags 'gate')
```

**Both halves of the tripwire TARGET itself (the load-bearing proof — the defect was "the verdict is never
looked at", so the fix is only real if the target reds on regression):**

```
HALF 2 — clean tree:            just tripwire -> EXIT 0
  ok  superconductor/gates/antipattern   0.253s
  TRIPWIRE: deterministic subset GREEN.

HALF 1 — fake control present:  just tripwire -> EXIT 1
  antipattern_test.go:216: A04 FAILED — fake control(s) at [scripts/run.sh:71].
  FAIL  superconductor/gates/antipattern
  TRIPWIRE FAILED: a load-bearing property regressed ... STOP.
```

**The other three observer members proven non-vacuous by hand** (the gate reads the working tree, so a
throwaway injection under `services/zzmutant/` reds the isolated test; each cleaned up, tree confirmed clean):

```
A05  core .py file        -> A05 FAILED — Python outside ingestion/ and the sandbox  (RED)
A01  `Built bool` field   -> A01 FAILED — a 'declared but not real' flag exists       (RED)
A02  func()bool{return true} -> A02 FAILED — exported predicate(s) whose body is a constant (RED)
```

## The builder's HOLES (from REPORT-A04-runsh.md)

1. **"A04/A05 are structurally invisible … add `TestA04`/`TestA05` as isolated `-run` entries to the tripwire."**
   **RESOLVED — and the builder was RIGHT.** This is exactly 24TRIP-P2 and exactly the fix I landed (widened to
   the full live set). The builder diagnosed the masking correctly, refused to edit the tripwire because that
   is reviewer-owned, and routed it as a HOLE; the prover made it durable as 24TRIP-P2; I gated it. That
   hand-off channel worked as designed — recording it plainly.
2. **`run.sh` not run end-to-end (LIVE dev-launch, needs Ollama + M5 box); confirm the preflight `die` on a
   missing model still fires.** **DEFERRED — LIVE/hardware, not reachable by the reviewer.** Already covered by
   `BUILD-QUEUE.md` STANDING OBLIGATION 2 (hardware day runs `run.sh`). The tripwire now makes a *future*
   fake control on that path visible per-round, which is the observability half; the end-to-end `die` check
   stays a box obligation.

## My own errors, named

- **My first A04 mutant was buggy.** The perl replacement re-typed `resident="$(ollama ls …)"` on the
  substitution side, where perl reads `$(` as its real-GID variable — it corrupted the line to
  `resident="20 20 12 …ollama ls…"` instead of appending a clean `|| true`. It still redded A04 (the literal
  `|| true` was present), so the runner reported RED and I nearly accepted it — a mutant that reds for the
  wrong reason and mutates something *adjacent* to what the gate guards, the exact theatre `docs/03` §3 warns
  against. Caught it by inspecting the applied line, not the exit code. Fixed to `s{…}{$& || true}` (append the
  whole match), re-verified the applied line is `resident="$(ollama ls 2>/dev/null)" || true`, and re-certified.

## Scope / honest limits

- **A05 has no runner-recorded mutant.** `scripts/mutants.sh` requires the mutation to appear in
  `git diff --name-only` (a tracked-file content edit); an A05 violation is a **new** `.py` file, which is
  untracked and invisible to that diff, so the runner would report "changed nothing." A05's teeth are proven
  by hand above instead. Not a gap in the observer (A05 runs in the tripwire `-run`), only in the persisted
  mutant convention. A03 needs no mutant — it *is* the RED ledger.
- **GOTCHA re-confirmed:** the mutants runner's `restore_nongates` (`git reset`) **wipes uncommitted non-gate
  edits** — it ate my `justfile` change the first time. Committed the tripwire edit before re-running the
  runner. (Matches the standing "commit reviewer non-gate edit before `--apply`" note.)

## Result

`just tripwire` deterministic subset GREEN on the clean committed tree; a fake control (or any live-antipattern
regression) now reds it independent of the A03 ledger. The 9-commit blind spot is closed with a standing
observer, not a report. `OPEN-FINDINGS` 24TRIP-P2 stays `OPEN` until Dave sets `Status` — I do not edit that
file — but the reviewer-lane work it names is done and proven.
