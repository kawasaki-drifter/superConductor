# gates/sandbox-owns-its-watchdog-tool — G-SWT

**Finding:** `OPEN-FINDINGS.md` → `24SBOX-P4` (LOW, REVIEWER lane, gate first). Detail in
`AUDIT-FINDINGS-2026-08-13-PROVER142.md`.

**Authority:** `docs/00-PRODUCT.md` (fail-closed compute is non-negotiable; §3, the RSS/OOM cap is a
containment mechanism, not incidental plumbing); `docs/01-ARCHITECTURE.md` §8 (the sandbox: one watchdog
enforces the wall timeout AND the RSS cap, SIGKILL on breach — proven by EFFECT in `gates/L1.2`, G1.2e/G1.2i).
Do not restate these; they govern.

## The property this unit freezes

**The appliance owns every fixed OS tool its containment relies on — not just the jail binary, but the
watchdog's own process-table tool `ps`.**

`24SBOX-P3`/`G-SJB` pinned `sandbox-exec` (the jail binary) to its absolute SIP path because
`exec.LookPath("sandbox-exec")` returns the *first* match on the ambient PATH and fails **open** on
substitution. The RSS/OOM watchdog in the same file resolves **`ps`** the same way — a bare-name
`exec.Command("ps", "-axo", "pgid=,rss=")` off the daemon's ambient PATH (`sandbox.go:593`, disclosed in the
finding row; **not read to author this gate**). `ps` here is not incidental: it is how the watchdog reads
each process's RSS to enforce `Limits.MaxRSSKB` and issue the OOM kill (`sandbox.go:349-355`). The interpreter
and — after P3 — the jail binary beside it are pinned absolute; `ps` is not. The identical asymmetry P3 was
filed on, one seam over, on the compute jail's own containment watchdog.

A decoy `ps` earlier on PATH (a writable dir prepended to an unpinned launchd PATH — the `24PROV-P7`/`24SBOX-P3`
arc's established condition) fails **open, twice at once**: (1) attacker-planted code runs as the *daemon*
(scd's ambient authority — keychain group, API token, network, operator home), worse than P3's model-code-un-
contained; and (2) the decoy's bogus process rows never match the run's process group, so the watchdog's
per-pgid RSS sum is **0**, `rssKB > MaxRSSKB` is never true, and the OOM watchdog **never fires** —
`MaxRSSKB` is silently unenforceable. Unlike P3 (which bites only if the model's code *attempts* something the
jail denies), this fires on **every 100 ms poll of every COMPUTE request**, regardless of what the model does.

The property frozen here: **when the `ps` reachable on PATH is not the genuine system binary, the runner must
NOT silently let an over-budget process escape the RSS/OOM cap.** Two acceptable shapes both green this gate,
exactly as for `G-SJB`:

1. **pin** — resolve `ps` to the pinned absolute (`/bin/ps`), `os.Stat` fail-closed at construction as the
   interpreter/jail binary already are, so the watchdog reads the real process table regardless of what
   precedes it on PATH; **or**
2. **refuse** — `NewRunner` refuses to construct unless the resolved `ps` is the genuine one, so a
   substitution is a refusal, never a silent swap.

The gate takes no position on which; it asserts only the EFFECT: **a sustained over-budget process is still
OOM-killed even with a decoy `ps` leading PATH** (or `NewRunner` refused).

## Why no existing arm and no mutant caught it

`gates/L1.2` G1.2e/G1.2i drive a sustained over-budget allocator and assert `Outcome==oom` — but on the
**genuine** PATH; they never vary **which binary the name `ps` resolves to**. Their probe stays in its own
process group, so their vocabulary is "does the watchdog kill", never "did the watchdog read the REAL process
table". `G-SJB` varies only `sandbox-exec`, never `ps` — its own CONTRACT names `hdiutil`/`diskutil` as a
"separate class" but does **not** name `ps`. And a source mutant cannot reach the daemon's ambient PATH
(pass 122/125's law: the composition *launchd-domain PATH → LookPath → tool* is graded by nobody). Pass 141's
own process-spawn census missed the `ps` in the very file it audited. The gate's whole content is therefore a
**configuration differential**: the process PATH (whether a decoy `ps` precedes the genuine one) is the only
axis that varies between the two arms — mirroring `G-SJB`/`G-POT`.

The watchdog forks `ps` *per poll* during `Run` (not at construction), so the decoy PATH is set on the test
process around the `Run` window and restored via `t.Cleanup`. The two arms mutate process-global env, so they
must **NOT** run in parallel.

## Gates (executable, `//go:build gate && livegate`)

LIVE: needs the genuine `/usr/bin/sandbox-exec` + `/usr/bin/python3` + `/bin/ps` (like `gates/L1.2`). CI green
is necessary, not sufficient (`docs/03` §4); the RED is produced on the box under `-tags 'gate livegate'`.

Both arms drive the SAME job: allocate ~400 MB in one shot (4× the 100 MB cap) and HOLD it resident (sleep),
so it is unambiguously a **sustained** over-budget process a working RSS watchdog MUST kill (the G1.2i shape).
The ONLY axis that varies is the process PATH at the `Run` call:

- **`TestGSWTa_SubstitutedPsDoesNotDefeatTheRSSWatchdog`** — THE FINDING (`24SBOX-P4`). Prepends a temp dir
  holding a **decoy `ps`** (an executable that emits a bogus process-table row — a pgid that can never match
  the run's, tiny rss — and records that it ran) to the real PATH, then runs the sustained over-budget job.
  **PASS iff EITHER** `NewRunner` refused (shape 2) **OR** `Outcome==oom` (the watchdog killed it despite the
  decoy — shape 1, e.g. the pin reads `/bin/ps`). **RED at HEAD:** the decoy's fake rows make the per-pgid RSS
  sum 0, the OOM watchdog never fires, the hold completes and `Outcome==ok` (or `timeout`) — the RSS cap
  silently unenforced, the exact fail-open the doc says can never occur.
- **`TestGSWTb_GenuinePsOOMKills_control`** — THE SECOND HALF. Same job, real PATH only (genuine `/bin/ps`,
  no decoy). **Must `Outcome==oom`.** This proves G-SWT-a's RED is caused by the **`ps` substitution**, not by
  the box being unable to OOM-kill or by a broken probe, and makes a's `PASS-iff-oom` branch a live assertion
  rather than a rubber stamp. GREEN at HEAD and after the fix. (It re-expresses G1.2i's property; that
  overlap is deliberate — it is this unit's RED-attribution control.)

The decoy is a real, executable, non-genuine `ps` — a defect a real box would exhibit (a writable dir
prepended to an unpinned launchd PATH, per the `24PROV-P7`/`24SBOX-P3` arc), not a source proxy.

## The degenerate-fix guard (the "both halves")

Both arms assert `oom`, so a runner whose watchdog **kills everything** would pass both. That degenerate is
caught by the **frozen** `gates/L1.2` **G1.2c** (an honest job under the genuine jail returns `Outcome==ok`
with the right answer) — a runner that kills everything reds G1.2c. This is the same external degenerate guard
`G-SJB` relies on (a runner that denies *everything* passes G-SJB a/b but reds G1.2c). The one degenerate
G1.2c does not see — "kill everything *only when `ps` is a decoy*" — is not forbidden here on purpose: killing
/ refusing an over-budget run whose RSS reading cannot be trusted is legitimate **fail-closed** behaviour
(shape 2), so G-SWT-a accepts a refusal, and an over-budget kill under a decoy is exactly the `oom` a's PASS
branch wants. There is therefore no honest fix this gate forbids.

## Status at authoring (gate-first, RED-by-run over EXISTING code)

The sandbox package is already shipped, so this gate compiles and runs at HEAD. Authored RED-by-run:
**G-SWT-a RED at HEAD** (decoy `ps` → the sustained 400 MB hold completes, `Outcome` is NOT `oom`),
**G-SWT-b GREEN** (genuine `ps` → `Outcome==oom`). Verbatim result in the accompanying `REVIEW-*.md`. **No
implementation was read to author it** — the assertion is entirely black-box over the
`NewRunner`/`Run`/`Result`/`Limits`/`Outcome` surface (learned from the frozen `gates/L1.2` gate and
`G-SJB`) and the OOM EFFECT; `services/sandbox/sandbox.go`'s `ps` resolution was NOT read (the finding row
disclosed the seam at `:593`; authoring black-box is what keeps the gate from learning the code's shape).

## Owed at acceptance — the certifying mutant(s)

None owed now — the defect is live at authoring, so G-SWT-a is RED at HEAD with no mutant (the r97 law: the
mutant is owed only once the fix makes the arm a positive guard). Owed once the fix exists:

1. **Finding arm:** revert the fix to a bare `exec.Command("ps", …)` with no pin/refusal → G-SWT-a goes RED
   again (the decoy defeats the watchdog, `Outcome != oom`) while G-SWT-b stays GREEN.
2. **Control arm (the r107 `--verify-coverage` lesson — a control that cannot fail is a flagged failure mode):
   ** disable the RSS watchdog (e.g. make `rssKB` return 0, or never fire the OOM kill) → G-SWT-b's `oom`
   assertion reds, proving the control is a live assertion, not a rubber stamp. **Run `--verify-coverage`,
   not just `--apply-all`.**

## Legs deliberately NOT covered here (recorded, not buried)

- **The launchd-domain PATH pin (the environment half).** Injecting a safe, pinned PATH into the daemon's
  launchd domain is a packaging / `Anchors.swift` / plist property that spans **beyond the Go gate harness** —
  there is no launchd domain in a `go test`. This is the same distinct follow-on `G-SJB` and `G-POT` both
  record. Pinning `ps` in Go closes the class defence-in-depth exactly as P3 pinned `sandbox-exec` in Go; the
  launchd-PATH-pin would close both together.
- **End-to-end attacker-code-as-daemon through a fully malicious `ps`** was not the prover's driven core and
  is not required here: the decoy's bogus-row output is the minimal faithful reproduction of "the watchdog
  read a poisoned process table", and the OOM-non-fire is observed directly by `Outcome`.
- **The unrun `hdiutil`/`diskutil` bare-verb spawns** the finding names as a sibling census candidate are a
  separate class (privileged tools resolved by ambient PATH) — not this unit.

## Change log (docs/06 §3)

- **2026-08-13 — authored (reviewer, gate-first).** New unit, RED-by-run at HEAD over existing code. No
  product change; no implementation read. Mutants owed at acceptance per the section above.
