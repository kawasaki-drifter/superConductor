# REPORT — 24SBOX-P4 / G-SWT (builder)

**Unit:** `gates/sandbox-owns-its-watchdog-tool` (`G-SWT`), gated RED-by-run by reviewer r112.
**Commit:** `35e33c86` (fix) + `TODO`/report.
**State:** both gate arms GREEN on this box; bite-checked; **BUILT-NOT-ACCEPTED** — the reviewer
owes two mutants and the `--verify-coverage` pass. I cannot declare it done.

## What I built

The RSS/OOM watchdog resolved its process-table tool `ps` by a bare-name lookup —
`exec.Command("ps", "-axo", "pgid=,rss=")` in `rssKB` (`sandbox.go:593` at HEAD) — off the daemon's
ambient PATH. That is the identical fail-open asymmetry `24SBOX-P3`/`G-SJB` fixed on the jail binary,
one seam over on the containment watchdog's own tool: the interpreter and jail binary were pinned
absolute; `ps` was not.

I chose **shape 1 (pin)** of the two the CONTRACT permits — the interpreter's and jail binary's
already-shipped, already-reviewed shape (`const` + `os.Stat` fail-closed). It removes the lookup
entirely (so the reviewer's owed finding-mutant is a clean one-site revert), and it matches the file's
existing idiom rather than growing a new refuse path. Three edits, all additive:

1. **`const psBinary = "/bin/ps"`** — sibling to `jailBinary`, with the fail-open argument in its doc
   comment (why a bare-name lookup here fails open on a decoy; why the pin closes only the substitution
   hole and leaves the fail-closed guarantee unchanged).
2. **`NewRunner`** — a fail-closed `os.Stat(psBinary)` guard, sibling to the jail-binary and
   interpreter guards. Absence of a trustworthy `ps` is a refusal, not a silent unenforced cap.
3. **`rssKB`** — reads `psBinary` (the pinned absolute) instead of the bare-name lookup, so the
   watchdog reads the real process table regardless of what precedes `ps` on PATH.

## The gates' state

```
go test -tags 'gate livegate' -v -count=1 ./gates/sandbox-owns-its-watchdog-tool/
  TestGSWTa_SubstitutedPsDoesNotDefeatTheRSSWatchdog: PASS (0.15s)
    G-SWT-a PASS: OOM-killed despite a decoy `ps` leading PATH (decoyRan=false, elapsed=122ms)
  TestGSWTb_GenuinePsOOMKills_control:               PASS (0.14s)
    G-SWT-b PASS: genuine /bin/ps → OOM-killed (elapsed=121ms)
  ok  superconductor/gates/sandbox-owns-its-watchdog-tool  0.747s
```

- **G-SWT-a was RED at HEAD** (reviewer measured `outcome=ok, 10.07s, decoyRan=true`); it is now GREEN,
  OOM-killed in 122ms. **`decoyRan=false`** is the signature of the pin working: the watchdog reads
  `/bin/ps` directly, so the decoy leading PATH is never invoked at all.
- **G-SWT-b** (control, genuine PATH) GREEN before and after — the genuine-PATH OOM-kill property
  (G1.2i re-expressed) is unchanged by the fix.

## Bite-check (I prove any check I write bites before I trust its green)

Reverted **only** `rssKB` to bare `exec.Command("ps", …)`, leaving `NewRunner`'s `os.Stat(psBinary)`
guard in place (it passes — `/bin/ps` exists on this box):

```
G-SWT-a FAILED: outcome=ok (want oom, elapsed=10.07s, decoyRan=true)
```

This does two things. It confirms G-SWT-a's green is not spurious — the gate reds on the real defect,
reproducing prover pass 142 verbatim (`ok / ~10s / decoyRan=true`). And it proves the **load-bearing
site is `rssKB`, not the construction guard**: the `os.Stat` guard alone does not green the gate,
because the decoy is a real executable `ps` earlier on PATH that `os.Stat("/bin/ps")` never sees. The
fix that matters is `rssKB` reading `psBinary` — which is exactly where the reviewer's owed
finding-mutant (revert to bare `ps`) lands. Restored byte-clean afterward.

## Exact commands run

```
ls -l /bin/ps /usr/bin/sandbox-exec /usr/bin/python3        # all present, SIP paths
grep -rn '"ps"' services/                                    # one site: sandbox.go:593
go build ./services/sandbox/ && go vet ./services/sandbox/   # clean
go test -tags 'gate livegate' -v -count=1 ./gates/sandbox-owns-its-watchdog-tool/   # both GREEN
# bite: sed rssKB → bare "ps"; go test -run TestGSWTa → RED; restore; build clean
```

## HOLES — everything the docs/CONTRACT didn't answer

- **The launchd-domain PATH pin (the environment half) is NOT covered.** Injecting a safe, pinned PATH
  into the daemon's launchd domain is a packaging / `Anchors.swift` / plist property with no launchd
  domain inside a `go test` — the same distinct follow-on `G-SJB` and `G-POT` both record. Pinning `ps`
  in Go closes the class **defence-in-depth** exactly as P3 pinned `sandbox-exec`; the launchd-PATH-pin
  would close the `ps` and `sandbox-exec` legs (and P7's interpreter leg) together. Deferred, correctly
  — with the watchdog now reading `/bin/ps` absolute, the PATH-pin is no longer the sole barrier.
- **`hdiutil`/`diskutil` bare-verb spawns** the finding names as a sibling census candidate are a
  separate class (privileged tools resolved by ambient PATH) and not this unit. Park-and-log — a fresh
  census-of-inherited-env pass is the right home, not this fix.
- **CONTRACT §"degenerate guard" leans on the frozen `gates/L1.2` G1.2c**, not an in-unit honest-job
  arm — both G-SWT arms assert `oom`. I did not add anything; the reviewer named this trade in r112's
  "my own errors". Nothing for me to build; noted so it isn't mistaken for an omission of mine.

## Anything in GATES.md / CONTRACT.md I think is wrong

Nothing. The gate is a clean configuration differential mirroring `G-SJB`/`G-POT`, RED-by-run at HEAD,
and it went GREEN on the intended fix and RED under the intended bite. The two owed mutants named in
the CONTRACT (revert-to-bare-`ps` for the finding arm; disable the RSS watchdog for the control arm,
run `--verify-coverage`) are the right pair — I hand-bit #1 above and it held.

## Not done / next (the reviewer's job — I cannot declare done)

- Two mutants owed at acceptance (CONTRACT §"Owed at acceptance"): finding-arm revert-to-bare-`ps`
  (→ G-SWT-a RED, G-SWT-b green), control-arm disable-RSS-watchdog (→ G-SWT-b `oom` reds). Run
  **`--verify-coverage`**, not just `--apply-all` (r107 lesson — a control that cannot fail is a
  flagged failure mode).
- No `OPEN-FINDINGS.md` edit — Dave sets Status.
- No product-symbol census touched: `psBinary` is a package-level const, `NewRunner`/`rssKB` signatures
  unchanged, no new exported symbol — so `G-SXS` (sealed-exit-seam) census is not affected.
