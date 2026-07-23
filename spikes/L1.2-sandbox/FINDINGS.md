# L1.2 Sandbox Spike — Findings

**Date:** 2026-07-23
**Hardware/OS:** macOS 26.5.1 (build 25F80), Apple silicon.
**Question (docs/02 §D-L1.2):** Is there a macOS mechanism that runs generated code with
**network denied by enforcement, not absence**, plus read-only store, scratch-only write, and
timeout / memory / output caps — on this hardware? If none clears the bar, the honest output is
"not deliverable on macOS as specified."

**Verdict: DELIVERABLE on macOS 26 via `sandbox-exec` (Seatbelt), with two recorded caveats
(memory cap and deprecation, below).** The load-bearing clause — *no network, enforced* — holds,
and holds against child-process escape.

This was a time-boxed spike. It proves the *mechanism*; it is not the L1.2 unit. The unit is still
built gate-first against these findings.

---

## What was proven, and how

Every claim is a paired result: the same code runs **unsandboxed** (control) and **under the
profile**, against a **genuinely live** loopback endpoint (Ollama `:11434`, confirmed OPEN). A
denial is therefore enforcement, never absence. Harness: `probe.py`, `escape.py`, `policy.sb`
(this dir).

| Property | Control (no sandbox) | Under `sandbox-exec` | Enforced? |
|---|---|---|---|
| Connect to live `:11434` | SUCCEEDED | **FAILED — EPERM** (not ECONNREFUSED) | **yes** |
| Read corpus file | SUCCEEDED | SUCCEEDED | job still works |
| Write to scratch | SUCCEEDED | SUCCEEDED | job still works |
| Write outside scratch | SUCCEEDED | **DENIED — EPERM** | **yes** |
| Child `curl` to `:11434` (exfil) | — | **exit 7, couldn't connect** | **inherited** |
| Child `sh` write outside scratch | — | **"Operation not permitted"**, no file | **inherited** |

`EPERM` ("operation not permitted"), not `ECONNREFUSED`, is the enforcement signature: the endpoint
answered in the control run, so the sandbox is what stopped it. The Seatbelt sandbox is **inherited
by child processes**, so the obvious escapes (shell out to `curl`, redirect through a child shell)
are contained without extra work.

### Resource caps

| Cap | Mechanism | Result |
|---|---|---|
| Timeout (wall-clock) | external watchdog → SIGKILL | killed at 2 s, exit 137 |
| CPU (defense in depth) | `ulimit -t` | SIGXCPU, exit 152 |
| Output | truncate at the wrapper (`head -c`) | 1,000,000 chars → 200 bytes |
| **Memory** | **RSS-polling watchdog → SIGKILL** | killed at ~1.5 GB vs 800 MB cap, exit 137 |

---

## Caveat 1 — memory cap needs a watchdog, not `ulimit` (MEASURED)

Darwin does **not** honor `setrlimit` address-space / data limits: both `ulimit -v` (RLIMIT_AS) and
`ulimit -d` (RLIMIT_DATA) return *"cannot modify limit: Invalid argument"*, and a 2 GB allocation
succeeds anyway. The Linux reflex (`ulimit -v`) is a no-op here.

The working mechanism is an **external monitor** that polls the child's RSS (`ps -o rss=`) and
`SIGKILL`s on breach — the *same watchdog shape* the timeout already requires, so it is one
component, not two. Note the cap is **soft/approximate**: between polls the child can overshoot
(observed 1.5 GB against an 800 MB cap). On a 64 GB box a sub-second overshoot is immaterial, but
the appliance must size the poll interval + headroom deliberately; it is not a hard fault-in limit.

## Caveat 2 — `sandbox-exec` is Apple-deprecated (standing risk)

`sandbox-exec` is documented by Apple as deprecated. On macOS 26 it still runs and emits **no
runtime deprecation warning**; the underlying Seatbelt kernel mechanism (`sandbox_init`) is what
macOS itself uses for its own services and is not going away near-term. Mitigation: the product is
an **appliance that pins its OS version**, so a future removal is a controlled upgrade event, not a
silent break. If a pinned OS ever ships without it, the fallback per §8 is a VM boundary (heavier),
and that day's honest status would move to `00-PRODUCT §6`.

---

## Profile shape used (`policy.sb`)

Whitelist per docs/01 §8: `(deny default)`, then permit only exec/fork/mach-lookup/sysctl and broad
`file-read*` (read is not the threat model — network and write are), contain `file-write*` to the
scratch subpath only, and `(deny network*)`. Reads are broad on purpose: the corpus/store is
read-only and the interpreter needs system libraries to boot.

## For the L1.2 unit (gate-first, later)

- The mechanism is the wrapper: `sandbox-exec -f <profile>` + a single watchdog enforcing
  wall-clock timeout **and** RSS cap + output truncation at the pipe.
- Gate must observe the **effect**: a recorded mutant that neuters `(deny network*)` must let the
  live-endpoint probe reconnect (RED), and a mutant that widens the write subpath must let the
  off-limits write land (RED). Absence of a reachable target would make the network gate vacuous —
  point it at a live loopback, as this spike does.
- Corpus/store is mounted read-only into the profile's read set; scratch is the only writable path;
  the `computed` provenance class never merges into `measured`.
