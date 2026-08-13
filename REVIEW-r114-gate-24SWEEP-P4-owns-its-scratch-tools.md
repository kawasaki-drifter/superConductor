# REVIEW r114 — GATE `24SWEEP-P4` / `G-KOT` (`gates/knowledge-owns-its-scratch-tools`)

**Phase:** §4 GATE THE NEXT UNIT (gate-first). The frontier is not a `docs/02` unit but an **OPEN
REVIEWER-lane row** in `OPEN-FINDINGS.md`, which the protocol says to treat exactly like a frontier unit.
`REVIEW-r113` accepted `24SBOX-P4`/`G-SWT` and named this as the next reviewer work, left uncontaminated for a
fresh gate-first read. **No product code touched. No implementation read.**

## Which row, and the ID collision I navigated

`OPEN-FINDINGS.md` has **two** OPEN REVIEWER-lane rows both carrying the id `24SWEEP-P4` (the file is Dave's; I
do not edit it, so the collision is recorded, not resolved):

- **line 145** — prover pass 40 (2026-07-30): the held-descriptor / **liveness** observable (a live mission's
  scratch must not be released by the sweep; the fix is a single-instance interlock).
- **line 315** — prover pass 143 (round 4, 2026-08-13): the `hdiutil`/`diskutil` **PATH substitution** (the
  boot sweep resolves its tools off the ambient PATH and fails open).

I gated **line 315** — the current frontier, the pass whose commit (`adc6dd98`) is round 4 of this arc, and
the one `REVIEW-r113` pointed at. The pass-40 row is a **distinct, still-OPEN** unit and is explicitly *not*
absorbed (recorded in the CONTRACT's "Legs deliberately NOT covered" + inside `G-KOT-b`'s doc). It varies
liveness while holding the tool constant; this unit varies the tool while holding liveness constant (a genuine
orphan, no holder). The frozen `gates/L2.3` `G-L23v` backstops the liveness direction.

## What I did

Authored a new unit, **gate-first, RED-by-run over existing code**, mirroring the two siblings one and two
seams back (`G-SJB` pinned `sandbox-exec`; `G-SWT` pinned the watchdog's `ps`). `services/sandbox` now owns
every fixed OS tool it uses; `services/knowledge` owns none of its six privileged `hdiutil`/`diskutil` spawns.

- **`gates/knowledge-owns-its-scratch-tools/CONTRACT.md`** — the frozen property (the appliance owns its
  crypto-shred tools), the two acceptable fix shapes (pin **or** refuse), the two owed mutants, and the legs
  not covered.
- **`gates/knowledge-owns-its-scratch-tools/g_kot_owns_its_scratch_tools_test.go`** (`//go:build gate &&
  livegate`) — a **configuration differential**. Both arms plant a real orphan RAM scratch via the product's
  own `newRAMScratch` (the exported test seam `knowledge.MakeOrphanScratchForTest`, learned from the **frozen**
  `gates/L2.3` `G-L23g` gate — the product source was **not** read). The only axis that varies is the process
  PATH at the `SweepOrphanedScratch` call.

**Discipline (r97 law).** The prover that filed the row read the impl and disqualified itself. I did not: I
learned the entire public surface (`SweepOrphanedScratch() ([]string, []error)`,
`MakeOrphanScratchForTest(t, []byte) (dir, canaryPath string, ok bool)`) from the frozen `G-L23g` gate, and
the assertion is black-box over the **surviving-mounted-orphan EFFECT**. `scratch_sweep_darwin.go` and
`ramscratch_darwin.go` were never opened. This is the same legal path `G-SWT` used (it learned the
`NewRunner`/`Run`/`Result` surface from `gates/L1.2` + `G-SJB`).

### The RED-by-run result, verbatim (`go test -tags 'gate livegate'`, this macOS box)

```
=== RUN   TestGKOTa_SubstitutedHdiutilDoesNotBlindTheOrphanSweep
    g_kot_owns_its_scratch_tools_test.go:213: G-KOT-a FAILED: a decoy hdiutil earlier on PATH blinded the
    boot sweep — SweepOrphanedScratch returned detached=[] errs=[] (EMPTY) while a REAL orphan RAM scratch
    /Volumes/sc-orphan-fixture-788dcef1 stayed MOUNTED (plaintext canary
    /Volumes/sc-orphan-fixture-788dcef1/work.db-wal still readable, decoyRan=true). …
--- FAIL: TestGKOTa_SubstitutedHdiutilDoesNotBlindTheOrphanSweep (2.42s)
=== RUN   TestGKOTb_GenuineHdiutilSweepsTheOrphan_control
    g_kot_owns_its_scratch_tools_test.go:255: G-KOT-b PASS: genuine hdiutil/diskutil → the real orphan
    /Volumes/sc-orphan-fixture-fce6fb38 was force-detached and reported.
--- PASS: TestGKOTb_GenuineHdiutilSweepsTheOrphan_control (2.08s)
FAIL	superconductor/gates/knowledge-owns-its-scratch-tools	4.887s
```

**G-KOT-a RED at HEAD, G-KOT-b GREEN at HEAD** — the finding reproduced black-box through the gate, and the
control proves the RED is attributable to the `hdiutil` substitution (the same real orphan IS released on the
genuine PATH). `decoyRan=true` confirms the decoy was bound and executed; `errs=[]` (not a parse error)
confirms my empty-header decoy faithfully reproduced the prover's "empty device list, no error", so the RED is
the real fail-open, not a broken fixture. No mutant is owed at authoring (r97: the defect is live now; the
mutant is owed only once a fix makes the arm a positive guard).

**Reap verified:** after the run, `/Volumes` has no `sc-*` volumes and `hdiutil info` shows no ram-backed
images — the genuine-PATH `t.Cleanup` sweep reaped both orphans (RED and control) with no leak. Tree clean
apart from the new unit.

## Why I did not gate the RAM-scratch CREATION half

Recorded in the CONTRACT: `ramscratch_darwin.go`'s bare-name `hdiutil attach` / `diskutil erasevolume` are the
same class and closed by the same pin, but their fail-open (a working DB landing on non-RAM storage) is not
cheaply observable through the public surface — a decoy `attach` just makes `MakeOrphanScratchForTest` return
`ok=false` or a bogus path, not a measurable "landed on flash." The sweep half is the prover's measured
end-to-end (probe B); gating it well and naming the creation half is more honest than a weak second arm that
observes a proxy. The pin closes both.

## The builder's HOLES — resolved / deferred

None to resolve — this is a gate-first authoring pass, not an acceptance; no `REPORT-*.md` is in scope. The
build is now the builder's: pin `hdiutil`/`diskutil` (and the four other bare-name spawns) absolute with an
`os.Stat` fail-closed guard, or refuse with a reported error, exactly as `services/sandbox` pins its
interpreter / jail binary / `ps`. `G-KOT-a` must turn GREEN and `G-KOT-b` stay GREEN; then this reviewer (or
the next) writes the two owed mutants and runs `--apply-live` + `--verify-coverage`.

## What the prover/builder were right about (the channel is load-bearing — honoured)

- **The disclosure was accurate.** The finding row's measured probe B (decoy `hdiutil info` → empty device
  list → `detached=[] errs=[]` while a real orphan survives) reproduced verbatim through an independently
  authored black-box gate. The prover's decision to disqualify itself and record a full gate shape for a fresh
  reviewer is exactly what let this gate be authored without learning the code's shape.
- **The `24SBOX-P3`→`P4`→this progression is one law down the same axis.** `services/sandbox` pinning every
  tool while `services/knowledge` pins none is the real asymmetry; the census that named these spawns "unrun,
  not cleared" twice and never ran them is the blind spot an out-of-loop pass exists to catch. The finding's
  framing held under an independent build of the exam.

## My own errors, named

- **The ID collision could have led me to gate the wrong finding.** `REVIEW-r113`'s handoff described the
  pass-40 mechanism ("the release verb read as a liveness observation") but attributed it to "round 4" — the
  two `24SWEEP-P4` rows conflated. I checked both rows' bodies directly rather than trusting the handoff prose,
  gated the round-4 PATH-substitution row, and recorded the pass-40 liveness row as the still-open distinct
  unit it is. Had I trusted r113's one-line description, I might have built a liveness gate under a
  substitution finding's id.
- **No other error this pass.** The decoy's output format was the one place a wrong guess would have wrongly
  greened arm a (a parse error → `errs` non-empty → shape-2 PASS); I de-risked it by capturing the genuine
  `hdiutil info` output first and reproducing it exactly, then confirming `errs=[]` in the run.
