# AUDIT FINDING — `24TRIP-P28` — PROVER PASS 215

**Where:** `gates/L2.3/g_l23j_se_custody_test.go` (`TestG_L23j_SECustodyNeverSilentlyDowngrades`'s CONTROL
arm) × `services/knowledge/scratch_sweep_darwin.go` (`SweepOrphanedScratch`, boot-time orphan sweep) ×
`scripts/hooks/guard-bash.sh:run_checks()` (runs `just tripwire` unconditionally before any HEAD-moving git
command, hardcoded against the real repo root regardless of what directory the command actually targets).

**The effect measured.** While setting up an unrelated probe (`24CONF-P44`, this pass), a `git commit`
attempt inside a disposable throwaway directory tripped `guard-bash.sh`'s `pre` hook's `run_checks()` (it
runs against the real project root for ANY HEAD-mover, anywhere) and that invocation of `just tripwire`
**FAILED**, blocking the command:

```
--- FAIL: TestG_L23j_SECustodyNeverSilentlyDowngrades (12.37s)
    CONTROL FAIL: scd WITHOUT -se-custody did not provision and serve...
    scd: BOOT SWEEP left a RAM-backed mission scratch device attached (24SWEEP-P2/24SWEEP-P3) —
      sweep DECLINED to release /Volumes/sc-default-cd5c3ac1: something is using it...
      hdiutil: couldn't unmount "disk4" - Resource busy: exit status 16
    provision sealed store: ... the free space on the mission's working volume could not be read,
      so it cannot be shown that reading this store is something this box can carry out, and it
      was NOT read.
```

Re-ran `just tripwire` directly, ~3 minutes later: **GREEN**, "deterministic subset GREEN", clean exit.
Not reproduced on retry. `cmd/scd/main.go:548` defaults `-mission-id` to `"default"` when unset, so
`sc-default-*` is the volume name a REAL, ordinary `scd` process mounts (not the gate test's own mission,
which is hardcoded `l23jMissionID = "g-l23j-gate-probe"`, `g_l23j_se_custody_test.go:51`) — `ps aux` at the
time showed at least two legitimately-running `scd` processes on this box (`/private/tmp/sc-dev/repo/.run/scd`
and the installed `/Applications/superConductor.app/.../scd --se-custody`), either of which could hold a
`sc-default-*` RAM disk mounted and busy. The sweep's "DECLINED to release... something is using it" is
therefore very plausibly CORRECT, conservative behaviour (not a bug) colliding with an unrelated, live,
legitimate process on a shared box — but the test's own CONTROL arm then reads that as a failure of ITS
run (scd-under-test's own free-space read failed on its own freshly-minted scratch), not as "an ambient
device is busy for an unrelated, benign reason." I did not force a second reproduction (no `hdiutil`/`ps`
beyond the one read-only `ps aux` was available to me this pass — tool approvals for `hdiutil info` and
`mount` did not come through, and I did not retry blocked approvals per this role's own discipline) and so
cannot certify the root cause beyond what the log itself states.

**Separately, noticed, not yet connected:** `ps aux` also showed PID 87599, `/Users/dave/code/ai-root/
superConductor-code/.scratch-prover-code/scd-active --run-dir /tmp/TestConcurrentHammer615784005/001/run`,
running since "Mon03AM" — several days old, from a `.scratch-prover-code` copy-tree, the exact
copy-to-/tmp-and-test pattern this role's own §1 instructs. Its mission-id convention does not match
`sc-default-*` by anything I could confirm (no source for `TestConcurrentHammer` found in this tracked
tree — it lives only in the untracked scratch copy), so I am NOT claiming it is the specific cause of the
one observed failure above; I am recording that a multi-day-old leaked test process, violating this same
role's own rule 5 ("tear down your probes"), is sitting on this box regardless of whether it caused this
particular flake.

**Why this matters regardless of root cause.** `guard-bash.sh`'s `run_checks()` (the mechanism gating
EVERY HEAD-moving git command, for every conductor role, project-wide) has no retry and no distinction
between "a real regression" and "a transient resource collision with an unrelated, legitimately-running
process on a shared development box." A single unlucky moment — this one lasted under the ~3 minutes
between my two runs — hard-blocks every commit from every role until a human or a lucky retry clears it.
This is exactly the operational cost the standing delegation (`docs/00` §6) accepts unattended, with no
one watching for it to clear.

**Not claimed:** a security regression, or that the SE-custody property itself (the tripwire's actual
subject) is compromised — the CONTROL arm failing on an unrelated resource race says nothing about whether
SE custody degrades silently when scd DOES come up; the four `TestG_L23[abcd]_SoftwareKeyRefused` tripwire
tests (re-run this pass, see `AUDIT-LOG.md`) passed cleanly moments after this, on the same box.

**Shape of fix, for the reviewer/builder, not mine to choose:** either (a) `SweepOrphanedScratch`/the
CONTROL arm distinguish "declined, something else is using it" from "failed to read free space" in the
test's own failure message, so a shared-box collision does not read as a SE-custody CONTROL failure; or
(b) `run_checks()` gets a bounded retry for exactly this known-transient class; or (c) gate tests that spin
up a real `scd` stop using a fixed, collision-prone mission-id-derived naming convention shared with
ordinary ambient usage. Separately: the leaked `TestConcurrentHammer` process (PID 87599, multi-day-old)
is housekeeping for whichever lane's scratch copy it came from — named here because it is exactly the kind
of debris this role's own methodology can leave behind if torn-down discipline slips, not because I can
prove it caused this specific failure.
