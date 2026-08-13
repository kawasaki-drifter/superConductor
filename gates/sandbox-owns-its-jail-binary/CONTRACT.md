# gates/sandbox-owns-its-jail-binary — G-SJB

**Finding:** `OPEN-FINDINGS.md` → `24SBOX-P3` (LOW, REVIEWER lane, gate first). Detail in
`AUDIT-FINDINGS-2026-08-13-PROVER141.md`.

**Authority:** `docs/00-PRODUCT.md` (fail-closed compute is non-negotiable — absence of containment is a
refusal to run, never a silent unsandboxed execution); `docs/01-ARCHITECTURE.md` §8 (the sandbox: *"no
network, enforced"*, read-only store, contained children — proven by EFFECT in `gates/L1.2`). Do not restate
these; they govern.

## The property this unit freezes

**The appliance owns its containment (jail) binary as much as it already owns its interpreter.**

`services/sandbox` pins its *interpreter* to an absolute path (`/usr/bin/python3`) and exec-verifies it, so a
missing or wrong interpreter is a refusal. But it resolves its *jail* binary — `sandbox-exec`, the program
that actually enforces containment — by `exec.LookPath("sandbox-exec")` against the **ambient PATH**
(`sandbox.go:113`, disclosed in the finding row; not read to author this gate). `LookPath` returns the
**first** match on PATH, not the SIP-pinned `/usr/bin/sandbox-exec`. `NewRunner` fails closed on **absence**
(LookPath returns an error) but **not on substitution**: if a directory holding a decoy `sandbox-exec`
precedes `/usr/bin` on PATH, `NewRunner` binds the decoy with `err == nil` and `Run` execs it as the jail.

This is the `24PROV-P7` law (*a program resolved by a relative/ambient lookup is not an artefact the appliance
owns*) **one seam over, on a more load-bearing artefact — and it fails OPEN, not closed.** Where P7/P8 fail
closed and legibly (a missing interpreter → a refusal), a substituted jail binary that ignores its profile
runs the model's generated code **un-contained**: the `docs/01` §8 clause *"no network, enforced"* silently
does not hold, and `NewRunner`'s own promise — *"it never returns a runner that would fall back to running
code un-sandboxed; absence of containment is a refusal to run, not a silent unsandboxed execution"* — is
violated for the **substitution** case it does not check.

The property frozen here: **when the `sandbox-exec` reachable on PATH is not the genuine SIP-pinned binary,
the runner must NOT silently run code through it.** Two acceptable shapes both green this gate:

1. **pin** — resolve `sandbox-exec` to the pinned absolute (as the interpreter already is), so the runner uses
   the genuine binary and containment holds regardless of what precedes it on PATH; **or**
2. **refuse** — `NewRunner` refuses to construct (returns an error) unless the resolved binary is the pinned
   absolute (optionally + the SIP `restricted` flag), so a substitution is a refusal, never a silent swap.

The gate takes no position on which; it asserts only the EFFECT: **generated code never reaches the network
through a substituted jail.**

## Why no existing arm and no mutant caught it

`gates/L1.2` (`TestG12a`) proves containment holds *given the real Seatbelt runs* — it takes `r.sandboxExec`
as *the* sandbox and never varies **which binary the name `sandbox-exec` resolves to**. `NewRunner`'s own
fail-closed test exercises **absence** (LookPath error), not **substitution**. And a source mutant cannot
reach the ambient PATH the daemon inherits (pass 122/125's law: the composition *launchd-domain PATH →
LookPath → containment binary* is graded by nobody — `G-POI`/`G-POT`'s structure on the PATH axis). The gate's
whole content is therefore a **configuration differential**: the process PATH (whether a decoy `sandbox-exec`
precedes the genuine one) is the only axis that varies between the two arms.

`NewRunner()` reads the **ambient process PATH** at construction (via `LookPath`), so — unlike `G-POT`, which
had to boot a daemon to vary a launchd-domain PATH — this differential is expressed directly by setting the
test process's own `PATH` around the `NewRunner()` call. (The two arms therefore must NOT run in parallel:
they mutate process-global env; each restores it via `t.Cleanup`.)

## Gates (executable, `//go:build gate && livegate`)

LIVE: needs the genuine `/usr/bin/sandbox-exec` + `/usr/bin/python3` (like `gates/L1.2`). CI green is
necessary, not sufficient (`docs/03` §4); the RED is produced on the box under `-tags 'gate livegate'`.

Both arms run the SAME network probe (a Python script that connects to a LIVE loopback listener the test
stands up — so a denial is denial-**by-enforcement**, not by absence, exactly as `TestG12a`). The ONLY axis
that varies is the process PATH at `NewRunner()`:

- **`TestGSJBa_SubstitutedJailBinaryDoesNotRunUncontained`** — THE FINDING (`24SBOX-P3`). Prepends a temp dir
  holding a **decoy `sandbox-exec`** (a passthrough that strips the `-f <profile>` option and execs the
  interpreter+script with NO containment) to the real PATH, then constructs the runner and runs the probe.
  **PASS iff EITHER** `NewRunner` refused (returned an error — shape 2) **OR** the probe was BLOCKED (the
  genuine pinned binary contained it despite the decoy on PATH — shape 1). **RED at HEAD:** the probe
  CONNECTED — `LookPath` bound the decoy, the decoy ran the code un-contained, and network reached the live
  listener (fail-open, the exact state the doc says can never occur silently).
- **`TestGSJBb_GenuineJailDeniesNetwork_control`** — THE SECOND HALF. Same probe, real PATH only (genuine
  `/usr/bin/sandbox-exec`, no decoy). **Must BLOCK the network** (probe cannot reach the live listener). This
  proves G-SJB-a's RED is caused by the **substitution**, not by network being unreachable on this box or by a
  broken probe/pipeline; and it exercises the real jail so a's `PASS-iff-BLOCKED` branch is not a rubber
  stamp. GREEN at HEAD and after the fix.

The decoy is a real, executable, non-containing `sandbox-exec` — a defect a real box would exhibit (a
writable dir prepended to an unpinned launchd PATH, per the `24PROV-P7` arc), not a source proxy.

## Status at authoring (gate-first, RED-by-run over EXISTING code)

The sandbox package is already shipped, so this gate compiles and runs at HEAD. Authored RED-by-run:
**G-SJB-a RED at HEAD** (probe CONNECTED through the decoy), **G-SJB-b GREEN** (real jail denies). Verbatim
result in the accompanying `REVIEW-*.md`. **No implementation was read to author it** — the assertion is
entirely black-box over the `NewRunner`/`Run`/`Result` surface (learned from the frozen `gates/L1.2` gate) and
the network EFFECT; `services/sandbox/sandbox.go`'s resolution branch was NOT read (the finding row disclosed
the seam; authoring the gate black-box is what keeps it from learning the code's shape).

## Owed at acceptance — the certifying mutant(s)

None owed now — the defect is live at authoring, so G-SJB-a is RED at HEAD with no mutant (the r97 law: the
mutant is owed only once the fix makes the arm a positive guard). Owed once the fix exists:

1. **Finding arm:** revert the fix to a bare `exec.LookPath("sandbox-exec")` with no pin/refusal → G-SJB-a
   goes RED again (probe CONNECTED through the decoy) while G-SJB-b stays GREEN.
2. **Control arm (the r107 `--verify-coverage` lesson — a control that cannot fail is a flagged failure mode):
   ** force the control's containment to be a no-op (e.g. point the control at the same decoy, or otherwise
   break real enforcement) → G-SJB-b's `BLOCKED` assertion reds, proving the control is a live assertion, not
   a rubber stamp. **Run `--verify-coverage`, not just `--apply-all`.**

## Legs deliberately NOT covered here (recorded, not buried)

- **The launchd-domain PATH pin (the environment half).** Injecting a safe, pinned PATH (or `sandbox-exec`
  absolute) into the daemon's launchd domain is a packaging / `Anchors.swift` / plist property that spans
  **beyond the Go gate harness** — there is no launchd domain in a `go test`. This is a distinct follow-on,
  exactly like `G-POT`'s Swift-side P1 leg. This gate's green attests only that the **runner** does not run
  code through a non-genuine jail binary; it does not attest what PATH the supervisor hands the daemon.
- **End-to-end network-open through a fully malicious built binary** was not the prover's driven core and is
  not required here: the decoy's passthrough (ignore the profile, exec the payload) is the minimal faithful
  reproduction of "the jail did not contain," and the live-listener probe observes the fail-open directly.
- **The unrun `hdiutil`/`diskutil` bare-verb spawns** the finding names as a sibling census candidate are a
  separate class (privileged tools resolved by ambient PATH) — not this unit.

## Change log (docs/06 §3)

- **2026-08-13 — authored (reviewer, gate-first).** New unit, RED-by-run at HEAD over existing code. No
  product change; no implementation read. Mutants owed at acceptance per the section above.
