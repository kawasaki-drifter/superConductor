# REPORT — 24SWEEP-P4 / G-KOT (`gates/knowledge-owns-its-scratch-tools`)

**Unit:** `24SWEEP-P4` (LOW, REVIEWER lane, the prover-pass-143 PATH-substitution row — NOT the pass-40
liveness row of the same id). Gated gate-first by `REVIEW-r114` (`e5f81acb`), RED-by-run at HEAD.

## What I built

`services/knowledge` now **owns** every fixed OS tool its crypto-shred boot sweep and RAM-scratch creation
rely on — the same property `services/sandbox` holds for its interpreter, jail binary and `ps`
(24SBOX-P1/P3/P4). I chose **shape 1 (pin)**; the gate accepts pin OR refuse and asserts only the effect.

### `services/knowledge/scratch_sweep_darwin.go`
- New pinned constants `hdiutilBinary = "/usr/bin/hdiutil"`, `diskutilBinary = "/usr/sbin/diskutil"` with the
  substitution argument, styled on `sandbox.go`'s `jailBinary`/`psBinary`.
- `ramBackedDevices` — `os.Stat(hdiutilBinary)` fail-closed guard, then `exec.Command(hdiutilBinary, "info")`.
- `deviceVolumeName` — `os.Stat(diskutilBinary)` fail-closed guard, then `exec.Command(diskutilBinary, "info", dev)`.
- `SweepOrphanedScratch` detach — `exec.Command(hdiutilBinary, "detach", img.dev)`.

`exec.Command` given a path containing a slash does no PATH search, so the genuine SIP-pinned tool binds
regardless of the daemon's ambient PATH; the `os.Stat` guards add the fail-closed direction (a reported
error, never a silent clean report) if the genuine tool is absent — preserving the file's own "I could not
look is never there are none" discipline.

### `services/knowledge/ramscratch_darwin.go` (creation half — named in the finding's fix property, not gated)
- `os.Stat` fail-closed guard over both tools at the top of `newRAMScratch`.
- All four spawns pinned: `hdiutil attach -nomount`, `diskutil erasevolume`, the error-path
  `hdiutil detach -force`, and the `cleanup` `hdiutil detach -force`.

The CONTRACT records the creation half as same-class/same-fix but not cheaply gate-observable through the
public surface; I pinned it anyway because the fix property is "pin all six", and left it named as an
un-gated leg (see HOLES).

## Gate state

```
go test -tags 'gate livegate' -count=1 ./gates/knowledge-owns-its-scratch-tools/
ok  superconductor/gates/knowledge-owns-its-scratch-tools  15.038s
  TestGKOTa_SubstitutedHdiutilDoesNotBlindTheOrphanSweep — PASS (shape 1: orphan force-detached, decoyRan=false)
  TestGKOTb_GenuineHdiutilSweepsTheOrphan_control          — PASS (genuine PATH: orphan force-detached + reported)
```

- **Green signature = `decoyRan=false`**: the pin means the decoy on PATH is never bound/executed. This is
  the pin-not-refuse outcome (shape 1), the same signature the G-SWT builder recorded.
- No leaked `sc-*` volumes; `hdiutil info | grep -c ram://` → 0 after each run.

## Commands I ran

```
go build ./services/knowledge/ ; go vet ./services/knowledge/       # clean
go build ./...                                                       # clean
go test -tags 'gate livegate' -count=1 ./gates/knowledge-owns-its-scratch-tools/   # ok
```

**Bite-check (my discipline — prove the green is load-bearing before trusting it):** reverted ONLY the
`ramBackedDevices` `info` spawn to bare-name `exec.Command("hdiutil","info")` while KEEPING the os.Stat
guard → **G-KOT-a RED**, `detached=[] errs=[]`, `decoyRan=true`, orphan survives mounted. This proves the
load-bearing site is the `exec.Command(hdiutilBinary,…)` *use*, not the os.Stat guard (which passes when the
genuine binary is present yet does nothing to stop a bare-name lookup binding the decoy). Restored + rebuilt;
gate green again. This is exactly the reviewer's owed mutant #1 (revert a pinned const to bare-name).

## HOLES

1. **launchd-domain PATH pin (the environment half).** The daemon's ambient launchd PATH being unpinned is
   the load-bearing precondition, but pinning it is a packaging property (plist / `Anchors.swift`) with no
   launchd domain inside `go test`. Not built — the same distinct follow-on `G-SJB`/`G-SWT`/`G-POT` all
   record. The Go-side pin closes the class defence-in-depth exactly as P3/P4 did.
2. **CREATION half pinned but un-gated.** `ramscratch_darwin.go`'s spawns now use the pinned consts, but no
   gate arm observes their fail-open (a decoy `attach` yields `ok=false`/a bogus path, not a measurable
   "landed on flash"). Its correctness rests on the shared const, not a dedicated arm — a reviewer wanting to
   certify it needs a new observable (probably at the "is the working DB actually on ram://" layer).
3. **No `/v1/status` `exercised` entry added.** This hardens the tool resolution of the already-boot-wired
   `SweepOrphanedScratch` (`cmd/scd/main.go:600`); it is not a new named capability, so — as with the sibling
   sandbox pins — there is no status row to flip. Flagged in case the protocol's `exercised` requirement is
   read as demanding one; I believe it does not apply to a resolution-hardening of an existing verb.

## Anything in GATES.md / CONTRACT.md I think is wrong

Nothing. The gate is well-formed: RED-at-HEAD reproduced the finding black-box, the control attributes the
RED to the substitution and doubles as the degenerate-refuse guard, and the two owed mutants are the right
pair. The `24SWEEP-P4` id collision is recorded (not resolved) in both the row and the CONTRACT; I built the
pass-143 substitution row as gated, and did not touch the distinct pass-40 liveness row.

## Owed at acceptance (reviewer, not me)

Two certifying mutants per the CONTRACT, run with **`--apply-live`** (`livegate`) + **`--verify-coverage`**:
1. finding arm — revert a pinned const to bare-name → G-KOT-a RED (green-before), G-KOT-b stays GREEN
   (my bite-check already demonstrated this shape by hand);
2. control arm — break the genuine release so the orphan is not detached on the real PATH → G-KOT-b RED.
