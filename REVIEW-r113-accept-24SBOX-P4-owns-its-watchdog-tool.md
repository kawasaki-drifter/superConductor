# REVIEW r113 — ACCEPT `24SBOX-P4` / `G-SWT` (`gates/sandbox-owns-its-watchdog-tool`)

**Phase:** ACCEPTANCE (§2 A). At HEAD `adc6dd98` the unit's gates were green and `mutants/` was empty. The
builder (`35e33c86`, REPORT-24SBOX-P4) built the pin GREEN and declared BUILT-NOT-ACCEPTED, owing two mutants
and the `--verify-coverage` pass. This pass writes and runs them. **No product code touched.**

## What I did

Read the implementation (allowed only now — the gate is frozen and green, so it can learn nothing from the
read; §3). The fix pins the watchdog's process-table tool:

- `services/sandbox/sandbox.go:104` — `const psBinary = "/bin/ps"` (sibling to `jailBinary`).
- `:157` — `NewRunner` `os.Stat(psBinary)` fail-closed guard.
- `:614` — `rssKB` reads `exec.Command(psBinary, "-axo", "pgid=,rss=")` instead of the pre-fix bare name.

Confirmed both arms GREEN at HEAD on this box before mutating (the baseline the runner also computes):
`TestGSWTa` PASS `decoyRan=false` 122.7ms, `TestGSWTb` PASS 122.0ms — matching the builder's report.

Wrote the two owed mutants into `gates/sandbox-owns-its-watchdog-tool/mutants/`:

1. **`g-swt-a-revert-to-bare-ps`** (FINDING arm) — reverts ONLY `rssKB` to the bare-name
   `exec.Command("ps", …)`, leaving `NewRunner`'s `os.Stat(psBinary)` guard intact (the builder's bite-check
   proved the load-bearing site is `rssKB`, not the construction guard — the guard passes because the real
   `/bin/ps` still exists and never sees the decoy earlier on PATH). → `TestGSWTa` RED, `TestGSWTb` GREEN.
2. **`g-swt-b-disable-rss-watchdog`** (CONTROL arm, the r107 `--verify-coverage` lesson) — disables the OOM
   firing by raising the comparison threshold `rssKB(pid) > lim.MaxRSSKB + (1<<40)` so it is never true for a
   realistic resident set. → `TestGSWTb` RED (its `oom` assertion is a live assertion, not a rubber stamp).

### The `--apply-live` / `--verify-coverage` result, verbatim

```
$ sh scripts/mutants.sh --apply-live gates/sandbox-owns-its-watchdog-tool
  g-swt-a-revert-to-bare-ps.sh: RED  (gate TestGSWTa_SubstitutedPsDoesNotDefeatTheRSSWatchdog caught it, -tags 'gate livegate'; GREEN before the mutation)
  g-swt-b-disable-rss-watchdog.sh: RED  (gate TestGSWTb_GenuinePsOOMKills_control caught it, -tags 'gate livegate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
  EXIT 0

$ sh scripts/mutants.sh --verify-coverage gates/sandbox-owns-its-watchdog-tool
all 2 recorded mutant(s) in gates/sandbox-owns-its-watchdog-tool still apply
all gates in gates/sandbox-owns-its-watchdog-tool have a recorded mutant that still applies
  EXIT 0

$ sh scripts/mutants.sh --verify-applies gates/sandbox-owns-its-watchdog-tool
all 2 recorded mutant(s) in gates/sandbox-owns-its-watchdog-tool still apply
  EXIT 0
```

`--apply-live` (not `--apply-all`) is the pass that counts here: `G-SWT` is `//go:build gate && livegate`, so
`--apply-all` DEFERS both mutants to the box; the RED verdict is produced on this macOS box under
`-tags 'gate livegate'` with the genuine `/usr/bin/sandbox-exec` + `/usr/bin/python3` + `/bin/ps` present.
Ran `--verify-coverage` as the CONTRACT §"Owed at acceptance" #2 explicitly requires (a control that cannot
fail is a flagged failure mode; `--apply-all` alone would not catch it). Tree clean after every pass.

**`gates/sandbox-owns-its-watchdog-tool` is DONE — 2 gates, 2 mutants, each RED, each GREEN-before.**

## My own error, named

My first `g-swt-b` mutated `total += rss` → `total += 0` to make `rssKB` return 0. It made the sandbox package
**fail to compile** — `rss` becomes declared-and-unused — so `--apply-live` reported `g-swt-b: GATE DID NOT
EXECUTE under the mutant — 0 tests ran … Runner error, NOT a passing gate` and failed the pass (exit 1). That
is the runner's build-tag trap (§lines 51-56) working exactly as designed: a non-compiling gate is a
runner error, never read as green/vacuous. I rewrote the mutant to raise the OOM threshold instead — it keeps
`rssKB` genuinely measuring, every variable used, no unreachable code — and re-ran to the clean pass above.
The lesson: a "disable the watchdog" mutant must leave a **compiling** program; neuter the decision, not a
line that orphans a live variable.

## The builder's HOLES — resolved / deferred

- **launchd-domain PATH pin (the environment half) — DEFERRED, correctly.** There is no launchd domain inside
  a `go test`; injecting a pinned PATH into the daemon's domain is a packaging / `Anchors.swift` / plist
  property beyond the Go harness. Same distinct follow-on `G-SJB` and `G-POT` both record. Pinning `ps` in Go
  closes the class defence-in-depth exactly as P3 pinned `sandbox-exec`; the launchd-PATH-pin would close the
  `ps`, `sandbox-exec` (P3) and interpreter (P7) legs together. Not this unit.
- **`hdiutil`/`diskutil` bare-verb spawns — DEFERRED to a separate class, correctly.** Privileged tools
  resolved off ambient PATH; a fresh census-of-inherited-env pass is the right home, not this fix. Note this
  overlaps the **already-OPEN `24SWEEP-P4`** (REVIEWER lane) and prover round-4's re-measurement of the
  `hdiutil`/`diskutil` off-ambient-PATH seam in `services/knowledge` — genuinely separate reviewer work (see
  below), not an omission of this unit.
- **CONTRACT degenerate-guard leans on the frozen `gates/L1.2` G1.2c, not an in-unit honest-job arm —
  ACKNOWLEDGED.** Both `G-SWT` arms assert `oom`; a runner that kills everything reds `G1.2c` (an honest job
  returns `ok` with the right answer), the same external degenerate guard `G-SJB` relies on. The builder added
  nothing and was right not to; nothing to build.

## What the builder was right about (the channel is load-bearing — honoured)

- **The load-bearing site is `rssKB`, not the construction guard.** The builder's bite-check (revert only
  `rssKB`, leave the `os.Stat` guard) reproduced prover pass 142 verbatim (`ok / 10.07s / decoyRan=true`) and
  proved the `os.Stat(psBinary)` guard alone does not green the gate — the decoy is a real executable `ps`
  earlier on PATH that `os.Stat("/bin/ps")` never sees. My finding-arm mutant lands exactly there, as the
  builder predicted, and it went RED.
- **The two owed mutants named in the CONTRACT were the right pair** (revert-to-bare-`ps` for the finding arm;
  disable-the-RSS-watchdog for the control arm, run `--verify-coverage`). The builder hand-bit #1 and it held;
  my mechanical pass confirms both.
- **No exported-symbol / census impact.** `psBinary` is a package const; `NewRunner`/`rssKB` signatures are
  unchanged; `G-SXS` (sealed-exit-seam) census is unaffected. Confirmed.

## Next reviewer work (recorded, not acted on this pass)

`OPEN-FINDINGS.md` → **`24SWEEP-P4` (OPEN, REVIEWER lane)** — the release verb (`hdiutil detach`) read as a
liveness observation in `services/knowledge/scratch_sweep_darwin.go`, re-measured live by prover round 4. It
is gate-first work for a fresh-eyed reviewer, and **I am eligible**: this pass read only
`services/sandbox/sandbox.go`, never `services/knowledge/scratch_sweep_darwin.go`. It is a distinct unit
(RAM-disk sweep / crypto-shred plaintext survival), not a widening of `G-SWT`. Left for the next pass rather
than authored alongside an acceptance, to keep the gate-first read genuinely uncontaminated.
