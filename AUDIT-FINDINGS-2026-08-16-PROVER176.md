# AUDIT FINDINGS — PROVER PASS 176 (out-of-loop falsifier), 2026-08-16

At HEAD `f0fd7738a` (previous pass: 175 at `c7f0909fd`).

## Gap since pass 175

2 commits, neither gates a new unit: `15e17b34e` (review round 148, triage only — confirms `24ENTAIL-P1/P2`
and `24GROUND-P23` are already done, corrects a stale `Next`-pointer, and records that `24WIRE-P2` is **not**
gateable yet — it sits on an unratified `se-custody-default` and forks on an unresolved
supervisor-vs-bundle-variant architecture choice, both named as Dave's to resolve); `f0fd7738a` (operator
decision, doc-only — the shipping bundle is signed **Developer ID + notarized**, not development-signed,
which resolves the *specific* expired/missing-profile brick class `24WIRE-P2` measured at its root: a
Developer ID provisioning profile is valid ~15 years, versus the ~7-day/1-year development profile that was
the brick source. `24WIRE-P1`, `24WIRE-P2` and `24SEDEF-P1` are recontextualized in the ledger — "the
self-check-can't-catch-the-brick" critique is real but now patches a root that is designed out; scoped as
dev-path/backstop, not brick-prevention).

**No newly-accepted units this gap** — per §1, nothing new to falsify at the unit level. Both commits are
doc-only, ratified-decision landings, not gate-freezing acceptances.

## §1 — falsification: none available (no new unit accepted)

Confirmed via `git log --oneline ce30ba15e..HEAD` — two commits, both doc-only (one review triage, one
operator ledger update), zero diffs under `gates/`, `core/`, `services/`, `cmd/`, `api/`. §1's per-unit
falsification pass has nothing to run against.

## §2 — seam probe: does `superd` observe a repeatedly-SIGKILLed child, and what does it capture?

Pass 175's `24WIRE-P2` named this explicitly as **NOT RUN**: *"Did not check whether `superd` (the
launchd-level supervisor) observes repeated exit-137 children and could itself be the diagnostic layer
neither `scd` process can be."* `24WIRE-P2`'s own proposed fix option (a) is *"an OUT-OF-PROCESS supervisor
(`superd` or launchd itself) that can observe the child's exit code/signal and surface THAT as the
operator-visible diagnostic (the only layer that survives the kill)."* This pass answers that gap by
execution, on this box, reusing pass 175's exact fault.

**Setup.** Rebuilt pass 175's throwaway probe (`packaging/seent-probe/main.go`, still not committed — a
one-line call to `seal.ClaimsKeychainEntitlement()`), signed it **with** the `keychain-access-groups`
entitlement and **no** authorizing provisioning profile — the identical mis-provisioned-bundle scenario —
and reproduced the control first:

```
$ codesign --force --sign "Apple Development: dave@davehill.org (DUQ6HW6GK5)" \
    --entitlements /tmp/seent-ent.plist /tmp/seent-probe
$ /tmp/seent-probe; echo EXIT:$?
EXIT:137   (no output)
```

Matches pass 175 exactly — deterministic, every launch.

**Then pointed `cmd/superd` at this exact binary as its supervised target** (the real daemon, built from
source, not the gate's synthetic worker):

```
$ go build -o /tmp/superd-probe ./cmd/superd
$ SUPERD_RUN_DIR=/tmp/superd-scratch SUPERD_TARGET_CMD=/tmp/seent-probe \
  SUPERD_TICK=200ms SUPERD_HYST_N=2 SUPERD_HYST_WINDOW=5s /tmp/superd-probe
```

**Measured, real hardware, this box:**

```
=== superd's own stdout ===
superd: 2026/08/16 20:35:44 supervising [/tmp/seent-probe] out of /tmp/superd-scratch
superd: 2026/08/16 20:35:44 hysteresis tripped on restart — escalating and halting ALL remediation (docs/01 §5.6)

=== flight.jsonl (the durable, offline-auditable record) ===
{"id":"restart","at":"2026-08-16T20:35:44.335967+01:00"}
{"id":"restart","at":"2026-08-16T20:35:44.535257+01:00"}
{"escalated":true}

=== target.log (the child's own fd1/fd2, forwarded by superd) ===
(empty — 0 bytes)
```

Two restarts within ~200ms (matching `SUPERD_HYST_N=2`), then escalation, then no further respawn attempts
for the remainder of the observation window (verified by waiting past the tick interval with no new
`restart` line and no new incarnation).

**The answer to pass 175's gap: NOT silent at the process-supervision level.** `superd`'s
`c.Wait()`-per-incarnation design (`cmd/superd/main.go:508-517`) does notice the death — every launch of the
mis-provisioned binary is a real `exec` that the OS kills post-launch, and `Wait()` returns on that exit
exactly as it would for any other process death. `superd` respawns it, hits hysteresis, escalates, and
**correctly stops** re-spawning (matching `G-SUPERD-c`'s already-accepted property, which this pass is the
first to exercise with `24WIRE-P2`'s actual real-world fault rather than a synthetic worker).

**But the diagnostic content that fix option (a) requires does not exist yet — measured, not inferred, at
three separate points:**

1. **The exit status is thrown away at the one place it is available.** `cmd/superd/main.go:510`:
   `_ = c.Wait() // reap this incarnation exactly once`. `c.Wait()`'s return value — which on this box would
   report "signal: killed" — is discarded, not logged, not carried into the `done` channel, not attached to
   the firing record. `alive()` only ever reduces the incarnation to a boolean.
2. **The flight record schema has no field for it.** `firingLine{ID, At}` and `escalatedLine{Escalated}`
   (`cmd/superd/main.go:665-672`) are the entire schema `flight.jsonl` can express — confirmed against the
   measured output above: two bare `{"id":"restart",...}` lines and one bare `{"escalated":true}`,
   indistinguishable from a crash loop caused by a bug, an OOM kill, or a manual `kill -9`. An operator (or
   any future L5.6 reader) staring at this file cannot tell "AMFI killed it at exec" from any other repeated
   death.
3. **`superd`'s own human-readable log line is swallowed under the real shipped configuration.** The
   `"hysteresis tripped on restart — escalating…"` line above printed because I ran `superd` directly, with
   an inherited terminal. Under the actual committed LaunchAgent
   (`packaging/launchagents/com.superconductor.superd.plist`) there is no `StandardOutPath` /
   `StandardErrorPath` key — confirmed by reading the committed file — so `superd`'s own fd 2 is the null
   device, same as the child-forwarding gap `gates/operator-log/CONTRACT.md` §5 already names as
   `H-oplog-2`: *"Neither committed plist sets `StandardErrorPath`, so under launchd `superd`'s own fd 2 is
   the null device too."* `H-oplog-2` was written about the **child's** forwarded output degrading into
   `superd`'s stream; this measurement shows the identical hole also swallows `superd`'s **own** log lines
   about its own escalation decision — the same named, open, Dave's-to-place hole, one call site further.

**Also confirmed: nothing in the tree reads `flight.jsonl` at all**, outside `cmd/superd` (the writer) and
`gates/superd` (the gate that proves the writer): `grep -rln "flight.jsonl" api/ services/ cmd/ app/` returns
only `cmd/superd/main.go`. This is **not** a fresh gap — `docs/02-DELIVERABLES.md` L5.6 (the recovery shell
that would be the natural reader) is explicitly not-yet-built, and `24ZERO-P4`'s 2026-08-16 ruling already
accepts the interim vulnerability window until L5.6 lands. Recorded here only so the schema gap above is not
mistaken for something L5.6, once built, would automatically fix — it would not: L5.6 reading `flight.jsonl`
as it stands today would let an operator see "the daemon gave up," never why.

**Reach, given the 2026-08-16 recontextualization (`f0fd7738a`).** The *specific* entitlement/profile brick
`24WIRE-P2` measured is now designed out at the root by the Developer ID decision — a ~15-year profile
essentially never expires in the field. This measurement's value is **not** scoped to that one brick: the
schema gap (no exit code/signal captured anywhere in the supervision chain) applies to **any** cause of a
`scd` crash loop — a panic, an OOM kill, a future regression — not just AMFI. `superd` is the layer that
*would* survive any of those kills, exactly as `24WIRE-P2`'s fix option (a) already proposed; what this pass
adds is that the layer exists and reacts correctly, but currently reports nothing more than "I gave up,"
regardless of cause.

**Why no gate caught this.** `gates/superd`'s own contract (`CONTRACT.md` §"the effects") freezes the flight
schema as exactly `{"id": "restart"|"thermal-govern", "at": ...}` / `{"escalated": true}` — the gate's own
three accepted effects (`G-SUPERD-a/b/c`) ask only "did a restart happen" / "did escalation happen," never
"what did the record preserve about *why*." A gate that never asked the schema to carry a reason cannot red
on the reason being absent — the same class `24WIRE-P2` already names (a property proven true of the
*function*, silent on the *deployment's* diagnostic value).

**Not filed as a new OPEN-FINDINGS row.** This is additional, more targeted measurement of the property
`24WIRE-P2` already names and the fix option it already proposes — the same convention prior passes used for
widening an existing row's own named gap (pass 173→172's `G-DNW` widening; pass 174's confirmation that
byte-identical code meant no new measurement was needed). `24WIRE-P2`'s row is not edited by this pass (audits
append rows, `docs/06-AUDIT.md` §3; they do not rewrite an existing one) — this measurement is recorded here
and in `AUDIT-LOG.md`, flagged for whoever eventually works `24WIRE-P2`'s BUILDER+REVIEWER lane: **the
observation layer exists and works; the missing piece, now measured rather than assumed, is narrowly the
exit-code/signal field in the flight schema and the plist's `StandardErrorPath`/`StandardOutPath` — both
small, both already-named-adjacent (`H-oplog-2`), neither requiring new architecture.**

## §3 — standing tripwire mandate

`just tripwire` in the disposable `/tmp` clone, foreground, to completion — deterministic block **entirely
GREEN**, every named line printed its own observed count, no re-rot (`17.24s` user / `19.94s` system,
`37.7s` wall). The `seal-persistent POSITIVE round-trip` note and the two `NO RUNNABLE MUTANT` markers are
unchanged from prior passes, not fresh.

Both LIVE tripwires re-run directly, outside the recipe, **fourteenth consecutive pass** both hold:

- `sandbox-denies-network` (`TestG12a_NetworkDeniedByEnforcement`) — **PASS 0.08s**
- `provenance-never-launders` (tier) (`TestG13e_MlxLabelledSwapStillRefused`) — **PASS 1.62s**

## §4b — light intent check

Re-read `docs/00-PRODUCT.md` in full before writing §2 (not just the two lines it touches). No contradiction:
the escalation-diagnostic gap traces directly to §5's "no terminal, ever… not as a stack trace leaking
through a failure path" and §3's "the system reports its own truth… `never-fired` is a runtime state, visible
in the product" — a supervisor that silently swallows its own reason for giving up is the second half of the
same product invariant `24WIRE-P2` already anchors on, not a fresh chain through loop-introduced scaffolding.
The two gap commits (`15e17b34e`, `f0fd7738a`) are, respectively, honest triage (declining to gate something
not yet ratified) and docs catching up to a real operator decision — the healthy direction. No drift
candidate this pass. My own working summary of `24WIRE-P2`'s status matched the file exactly (I had it as
"still open, Dave's to resolve," and the file confirms exactly that, now with the added recontextualization
note) — no self-drift to record either.

## Probe classes run this pass

(1) ⭐⭐ seam probe carrying a pass-175 real-hardware fault (a specific, deterministic, reproduced AMFI kill)
through a layer proposed as its own fix, driving the REAL `cmd/superd` binary (not the gate's synthetic
worker) against it — closing a gap pass 175 explicitly named as NOT RUN. (2) ⭐ source-level tracing of
exactly where the diagnostic content is discarded (`main.go:510`) and where the schema has no field for it
(`main.go:665-672`), tied to the measured `flight.jsonl` output rather than argued from reading alone. (3)
cross-check against the committed LaunchAgent plist (no `StandardErrorPath`/`StandardOutPath`) to confirm the
human-readable log line's fate under the actual shipped configuration, not just the interactive run. (4) full
tree-wide `just tripwire` to completion. (5) both LIVE tripwires re-run directly, fourteenth consecutive
pass. (6) full re-read of `docs/00-PRODUCT.md`, no drift.

**NOT RUN (gap visible, carried):** expired-but-present provisioning profile sub-case (no profile available
on this box — now lower-priority given `f0fd7738a`'s Developer ID resolution, but not formally retired);
`G-DNW` marker-vocabulary coverage beyond "false" (builder's own named hole, carried since `24ENTAIL-P2`
acceptance — deliberately not picked up this pass in favour of the superd seam, which was more directly
responsive to pass 175's own named gap); `cmd/scd-entail`'s native-onnxruntime crash surface under malformed
input (carried since 172); tree-wide `just gates` (still not attempted); tree-wide `just mutants`/
`--apply-all` (carried, `24GATE-P1`/`P2` — tens of minutes, foreground-only, deliberately not run this pass
per the standing guidance not to force it every round).
