# PROVER PASS 142 (out-of-loop falsifier) — 2026-08-13

**Delta audited:** `dcafb00f..9a7ab781` — the prover-round-2 pass, reviewer `r111` (gate `G-SJB`), and
builder `e0747e0b` (**`24SBOX-P3` / `G-SJB`**: pin the compute jail binary `sandbox-exec` to its absolute
SIP path, the fix to prover pass 141's own finding). Throwaway clone `/tmp/sbox-audit` at HEAD (`9a7ab781`).
`go1.26.4`, real `/usr/bin/sandbox-exec` (SIP `restricted`) + `/usr/bin/python3` + `/bin/ps`. **All verdicts
RUN.**

**1 FINDING: `24SBOX-P4` (LOW, REVIEWER lane, gate first) — the same PATH-substitution class the fix just
closed, surviving one seam over IN THE SAME FILE, on the compute jail's own RSS watchdog, and it too fails
OPEN.**

---

## §0 — self-check (docs/00 re-read from file first)

Re-read `docs/00-PRODUCT.md` from the file before judging. My working summary matched: COMPUTE runs generated
code in a sandbox and returns *the answer, contained* (§2); containment is **by enforcement, never by
absence** — *"absence of containment is a refusal to run, not a silent unsandboxed execution"* (§3, docs/04
#1/#11). No intent drift to record this pass. The delta is intent-CONVERGENT (pinning the jail binary
under-applies the design's own fail-closed rule; the fix corrects toward intent). This finding is the same
correction, still un-applied to a sibling.

## §1 — the finding

**Where.** `services/sandbox/sandbox.go:593` — `rssKB`:

```go
out, err := exec.Command("ps", "-axo", "pgid=,rss=").Output()
```

A **bare-name** `ps`, resolved by Go's `exec.LookPath("ps")` against the **ambient process PATH** of the scd
daemon. It sits in the SAME FILE the `24SBOX-P3` fix just touched, in the compute jail's **RSS watchdog** —
the mechanism that enforces `Limits.MaxRSSKB` and issues the OOM kill (`sandbox.go:349-355`). No `cmd.Env` is
set, so the child inherits `os.Environ()`'s PATH verbatim.

**The property claimed (by the fix that just landed).** `G-SJB`/`24SBOX-P3` froze: *"the appliance owns its
containment (jail) binary as much as it already owns its interpreter … by NAMING it, not by looking it up."*
The fix pinned `sandbox-exec` (`jailBinary = "/usr/bin/sandbox-exec"`, `os.Stat` fail-closed) precisely
because `exec.LookPath` returns the FIRST match on PATH and fails OPEN on substitution. `rssKB`'s `ps` is the
identical construct — a bare-name lookup of a fixed OS tool off the ambient PATH — left un-pinned, and `ps`
here is not incidental plumbing: it IS a containment mechanism (the RSS/OOM watchdog).

**The effect MEASURED (RUN, standalone Go probe replicating `sandbox.go:593` exactly).**

- **Arm A — control, genuine system PATH** (`/usr/bin:/bin`): `err=<nil>`, output is the true process table
  (hundreds of `pgid rss` lines). `rssKB` works as designed.
- **Arm B — poisoned PATH, decoy dir prepended** (`/tmp/psprobe:/usr/bin:/bin` — a writable dir ahead of the
  system dirs, the exact unpinned-launchd-PATH condition the `24PROV-P7`/`24SBOX-P3` arc established):
  `err=<nil>`, `output="99999 4\n"`. The decoy ran. `/tmp/psprobe/DECOY_FIRED` = `ATTACKER-CODE-RAN-AS-dave`.

So a decoy `ps` earlier on PATH yields **two** silent failures at once:

1. **Arbitrary code executes as the DAEMON** (`dave` here; `scd` in production) — un-contained, with the
   daemon's full ambient authority (keychain access group, the scd API token, network, the operator's home).
   This is *worse* than `24SBOX-P3`'s effect (which runs the MODEL's code un-contained): here it is
   attacker-planted code as scd.
2. **The RSS containment is silently defeated.** The decoy's bogus `pgid 99999` never matches the run's real
   pgid, so `rssKB`'s filter (`sandbox.go:605` `g != pgid`) sums to **0** → `rssKB(pid) > lim.MaxRSSKB` is
   never true → the OOM watchdog (`sandbox.go:350`) **never fires**. `MaxRSSKB` becomes unenforceable. (A
   decoy that emits nothing does the same — `total` stays 0.) This compounds `23L12-F1` ("the RSS cap is
   advisory"): there the cap was soft between polls; here it is *nullified*.

And unlike `24SBOX-P3` — which only bites if the model's generated code *attempts* something the jail would
deny — this fires **unconditionally on every 100 ms poll of every COMPUTE request** (`sandbox.go:329`
`pollInterval = 100ms`), the moment the operator asks a compute question, regardless of what the model does.
Strictly easier to trigger.

**Why the gate and its mutant both miss it.** `G-SJB` asserts a network EFFECT and varies exactly one axis:
which binary the name `sandbox-exec` resolves to at `NewRunner`. It never touches `rssKB` or the name `ps` —
its own CONTRACT ("Legs deliberately NOT covered") names `hdiutil`/`diskutil` as a "separate class … not this
unit" but **does not name `ps`**. `gates/L1.2` proves containment *given the real Seatbelt runs* and drives a
job that stays in its process group, so its vocabulary is "does the watchdog kill", never "did the watchdog
read the real process table". And a source mutant cannot reach the daemon's ambient PATH (pass-122/125 law:
the composition *launchd-domain PATH → LookPath → tool* is graded by nobody). The prior prover pass (141) ran
an explicit **inherited-environment / process-spawn census** and still MISSED this: its cleared/unrun list
(§ pass-141 lines 127-137) names the interpreter, `superd`'s target, and `hdiutil`/`diskutil` — the `ps` in
the very file it was auditing is in neither the findings nor the cleared list. The census had a blind spot in
its own subject file; recording that is the point of §2's probe-class log.

**Reachability / blast radius.** LOW, and for the SAME reason `24SBOX-P3` is LOW: the default LaunchAgent PATH
is `/usr/bin:/bin:/usr/sbin:/sbin` (no attacker-writable dir; the plist
`packaging/launchagents/com.superconductor.superd.plist` pins **no** PATH — CONFIRMED, its
`EnvironmentVariables` sets only `SUPERD_TICK`/`SUPERD_HYST_*`), so the genuine `/bin/ps` wins today. The
defect is **latent**: it needs an attacker-influenced PATH (a writable dir injected ahead of the system dirs)
— env-supplied, not request-supplied, no current adversary. Within that precondition the blast is HIGHER than
P3's (arbitrary code as the daemon + RSS containment nullified + unconditional per-poll trigger), which is the
one axis that could argue it toward MED — **left to Dave, exactly as P3 left its own fail-OPEN axis.**

**Why file it at all, given the precondition.** The `24SBOX-P3` fix chose to pin `sandbox-exec` IN GO rather
than wait for the launchd-PATH-pin (the "Swift half", an acknowledged open leg) — i.e. the project already
decided the Go-side pin is worth doing as defence-in-depth against a misconfigured/future PATH. Leaving `ps`
un-pinned makes the fix's own logic inconsistent: the class it defined ("a fixed OS tool the appliance relies
on must be NAMED absolute, not looked up") is not actually closed while a bare `ps` — governing a containment
mechanism — sits in the same file. When the launchd-PATH-pin lands it closes BOTH; until then, the Go-side pin
should be applied consistently or the class is only half-closed.

**Fix shape (a property, not code).** *The appliance owns every fixed OS tool its containment relies on, as it
already owns its jail binary and interpreter* — resolve `ps` to its pinned absolute (`/bin/ps`), `os.Stat`
fail-closed at construction exactly as `jailBinary`/`interpreter` are, so a substitution is a refusal (or a
use of the genuine binary), never a silent swap that both runs foreign code as the daemon and blinds the OOM
watchdog. (`/bin/ps` is `-rwsr-xr-x root wheel`, SIP-covered — the same pin-to-absolute discipline applies.)

**Gate shape for the reviewer (config-differential, mirror `G-SJB`/`G-POT`, RED at HEAD).** With a decoy
executable `ps` on a temp dir prepended to PATH, drive a run whose RSS *exceeds* `MaxRSSKB` and assert the
watchdog still OOM-kills it (Outcome==OOM) — RED at HEAD because the decoy's fake/blank pgid rows sum to 0 and
the kill never fires; control PATH (genuine `/bin/ps`) → the same over-budget job IS killed (Outcome==OOM),
GREEN. The axis that varies is the process PATH at the watchdog's `ps` call, expressed directly like `G-SJB`.
Certifying mutant once fixed: revert to bare `exec.Command("ps", …)` ⇒ the decoy arm reds green-before. Author
black-box from the property; I read the impl, so I am disqualified from authoring the gate (r97 law).

## §2 — probe classes run this pass

1. **Bare-name-exec / PATH-substitution census over the SAME package the fix touched** (not the whole repo the
   fix's finding already surveyed) — enumerated every `exec.Command` first-arg with no leading slash across
   `services cmd core api`; the sandbox package's own watchdog `ps` (`sandbox.go:593`) is the one bare-name
   exec the pass-141 census in this file did not name. THE FINDING is that class.
2. **Fix-holds bite-check (what I could NOT break)** — ran `G-SJB` livegate: `G-SJB-a` PASS (network BLOCKED
   despite a decoy `sandbox-exec` leading PATH → the genuine pinned jail was used), `G-SJB-b` PASS (real jail
   denies network). The `sandbox-exec` pin is genuinely sound. **Recorded as cleared.**
3. **Watchdog-blinding angle** — measured that the decoy's controllable `ps` output also nullifies the RSS/OOM
   cap (pgid mismatch → sum 0 → no kill), tying the bare-exec to a containment property rather than only to
   code-execution.
4. **Tripwire re-execution** (§3).

## §3 — tripwires

- **T2 — the sandbox denies network, by enforcement, on real hardware:** **GREEN, RUN.** `G-SJB-b` (real jail
  denies network, 0.06s) + `G-SJB-a` (network blocked despite decoy, 0.09s) + `gates/L1.2`
  `TestG12a/TestG12b/TestG12j` **ok 2.665s** (network denial, write-outside-scratch denial, read-scoping, all
  by enforcement). **NOTE the finding above:** T2's *network* half is enforced by the pinned jail binary and
  holds; the RSS/OOM half of containment is the one `24SBOX-P4` shows is silently defeatable via the same PATH
  premise — a tripwire-adjacent gap, not a T2 network breach.
- **T1 — the seal fails closed:** **unreachable-by-prover** (needs live SE; the ephemeral-SEP twins have been
  unreachable since pass 138 per pass-141 — screen-lock/SE session). Last genuinely proven pass 138.
- **T3 — provenance never launders / T4 — record append-only / T5 — no unauthenticated loopback file read:**
  **not re-run this pass** — the delta is confined to `services/sandbox` and touches none of them; last proven
  green at pass 141 (T3-tier LIVE, T5 fuller than 140). Flagged as not-re-run rather than cleared.

## §4b — intent

`24SBOX-P3`/`P4` both reach `docs/00` §2/§3 directly (COMPUTE contained; fail-closed, never a silent
unsandboxed execution). Intent-CONVERGENT: the fix under-applies the design's own rule and this finding is the
same rule applied to a sibling. **No OPERATOR-lane / drift row.**

## Probe sources (torn down; live tree carries only this file + the OPEN-FINDINGS row)

- `/tmp/psprobe/` — `main.go` = verbatim `exec.Command("ps","-axo","pgid=,rss=").Output()`; `ps` = decoy
  (writes `DECOY_FIRED`, emits `99999 4`); measured both PATH arms above.
- `/tmp/sbox-audit/` — HEAD clone; `G-SJB` + `L1.2` livegates run here.
