# AUDIT-FINDINGS-2026-10-13-CODE-runtaskcheck-flag-gap.md

**Prover pass 11 on `surface/code`.** Per the ADDENDUM's own instruction this pass, the first order of
business was falsifying-by-execution the two closed findings no prover pass had yet touched:
`24CODE-P27` (`G-CODEaf`) and `24CODE-P28` (`G-CODEag`), both closed at round r44 (`5b4b3627a`,
`70fff5ffe`, `SWEEP-CODE-20261013-1401.md`, PASS 51/51 mutants RED) — the closure itself was never
measured by a pass from outside the loop. `G-CODEaf` (the operator-direct check path, D-10 frozen
refusal) held up under probing. `G-CODEag` (the task-check wait-not-refuse path, D-C2) did not: its own
synchronization has a gap its own fixture structurally cannot see.

## Where

`cmd/scd/code.go:1010-1022` (`runTaskCheck`):

```go
func (e *codeEngine) runTaskCheck(session *codeagent.Session, invoke func() ([]byte, error)) ([]byte, error) {
	e.mu.Lock()
	superseded := e.session != session
	e.mu.Unlock()
	if superseded {
		return nil, fmt.Errorf("code: the workspace session ended or was replaced — refusing a new jailed run")
	}

	e.actMu.Lock()
	done := make(chan struct{})
	e.taskCheckRunning = true
	e.taskCheckDone = done
	e.actMu.Unlock()

	result, err := invoke()
	...
```

against `cmd/scd/code.go:666-708` (`closeSession`) and `:586-664` (`openWorkspace`), both of which decide
whether to wait by reading `e.taskCheckRunning` under `e.actMu` — the SAME flag `runTaskCheck` sets, two
lines later than the check above, under a DIFFERENT mutex (`e.mu` for the read, `e.actMu` for the write).

## The property claimed

`gates/code/CONTRACT.md` `G-CODEag`'s own ruling text (`24CODE-P28`, quoted in `OPEN-FINDINGS.md`):
*"nothing removes or shreds a mirror while a jailed process that can write it is alive"* — specifically
its case (2): *"A task whose own `run_check` tool call is in flight, then workspace switch or close: NOT
refused ... The engine marks the session as ending ... WAITS for the jailed process already running to
exit ... and only then closes the mirror and removes it."* This is `gates/L3.9/CONTRACT.md` C13 ("an
ended session has no mirror and cannot be resumed") restated for the task-check actor.

## The effect measured

**MEASURED**, two ways, via a disposable `cmd/scd/zz_prover11_probe_test.go` (same package — internal
test, no `gates/` touched), deleted before filing; `git status --porcelain -- cmd/scd services/codeagent
gates` confirmed clean both before writing it and after deleting it.

**(1) Natural race, 3,300 trials total (300 + 3,000), real goroutines, no code modified:** a fresh
`codeEngine` per trial, `openWorkspace` a real folder, then `e.runTaskCheck(session, invoke)` and
`e.closeSession()` launched as two concurrent goroutines with no artificial delay, `invoke` performing a
**raw `os.WriteFile` straight into `mirror.Root()`** (never through `Mirror.WriteFile`) — the same shape
`RunCheck`'s real external subprocess uses, and the same shape `24CODE-P27`'s own measurement used.
Result: **0/3,300 hits.** 3,269 trials correctly refused at `runTaskCheck`'s own top-level `superseded`
check (`closeSession` had already finished tearing the session down before `runTaskCheck` ever read
`e.session`); the remainder show `closeSession` correctly waiting on `taskCheckDone` and tearing down
only after `invoke` returns. **The natural-scheduling probability of landing in the gap is not merely
low in this sample — it is structurally tiny**: the window is two CPU instructions with no function call,
channel operation, or syscall inside it (`e.mu.Unlock()` then an `if` that falls through), so neither
Go's cooperative scheduling points nor its ~10ms async-preemption tick land there in practice; a
genuine hit needs the OS to preempt the `runTaskCheck` goroutine at that exact instruction boundary
while `closeSession`'s goroutine is independently scheduled to run its *entire* body (lock, two flag
reads, `e.mu.Lock`, mirror teardown, unlock) inside it.

**(2) Forced sequence — not scheduler luck, consequence-if-hit** (same methodology this tree's passes 4
and 5 used for the session-identity-recheck family: calling the real, unmodified production segments
verbatim, in the exact adversarial order, rather than hoping a goroutine race lands there): built a real
session via `e.openWorkspace`, then executed `runTaskCheck`'s own lines 1011-1013 verbatim (`e.mu.Lock();
superseded := e.session != session; e.mu.Unlock()`, confirming `superseded == false`), **then called the
real, unmodified `e.closeSession()` to completion** in the gap those three lines leave, confirmed via
`os.ReadDir(mirrorRoot)` that the mirror was correctly emptied (`len(entries) == 0` — C13's own "ended
session has no mirror" state, reached honestly, not faked), **then executed `runTaskCheck`'s own
remaining lines 1018-1040 verbatim** (set `taskCheckRunning`, call `invoke`, clear it, close `done`).
`invoke` performed the same raw `os.WriteFile` into `mirrorRoot`. Result: **100% reproduction.** The
write landed on disk — `os.ReadFile(filepath.Join(mirrorRoot, "resurrected.txt"))` returned the 17 bytes
`invoke` wrote — *after* `closeSession` had already returned `nil` and reported the mirror empty. The
session is superseded (`e.session` for this root is `nil`), the write is unreachable through the
`Sessions` registry, and nothing will ever clean it up: exactly C13's "ended session has no mirror and
cannot be resumed," violated by the real subprocess the ending-wait mechanism was built specifically to
make closers wait for.

## Why the gate and its mutant both missed it

`G-CODEag`'s own fixture (`ad_pause_check.py` plus `waitForPauseSentinel`/`waitForHeartbeatAdvance`,
`gates/code/g_code_test.go:3075-3133`) fires `close`/`workspace` only **after** confirming the real
subprocess has already written its PAUSED marker and its heartbeat is advancing — i.e., only after
`taskCheckRunning` is already observably `true`. That is the fixture's own synchronization device, and
it is structurally incapable of exercising the window *before* `taskCheckRunning` becomes true, because
confirming the subprocess is "already running" **is** confirming the flag is already set. The three
named mutants (`g-codeag-closesession-skips-wait.sh`, `g-codeag-zeroize-skips-wait.sh`,
`g-codeag-runtaskcheck-skips-ending-handoff.sh`) each remove or short-circuit an *existing* wait/hand-off
— none of them can represent "the wait never had anything to observe yet," because the gate's own setup
never reaches that state. A gate built around "wait until the subprocess is confirmed running" cannot, by
its own construction, probe the instant *before* that confirmation — the general shape this tree's own
prover charter names: *"where a gate proves a sustained case, probe the instant one."*

A second, independent reason: the fix composes two different mutexes (`e.mu` for session identity,
`e.actMu` for the exclusion flags) across the SAME logical check in `runTaskCheck`, unlike every other
actor in this exclusion family (`runCheck`, `apply`, `revert`, `streamTask`'s own top-of-call check),
which each perform their check-and-set as one atomic span under a single mutex. `runTaskCheck` is the
one actor in the whole table that does not.

## Reachability / blast radius

**Honestly narrow, not zero.** Unlike `24CODE-P27`'s own operator-check hazard (reproduced at double-digit
percentages by plain concurrent goroutines) or the apply/revert session-race family (`24CODE-P12`/`P14`,
reproduced in 80%+ of swept-delay trials), this window measured at **0/3,300 under ordinary concurrent
scheduling** — it requires either a forced/adversarial interleaving (demonstrated above) or a real-world
perturbation landing with nanosecond precision (OS thread preemption, GC safepoint, hyperthread
contention) exactly between `e.mu.Unlock()` and `e.actMu.Lock()`, with no attacker model and no
amplification available to a caller to widen it. **Trigger is still an entirely ordinary action** — a
task whose own `run_check` tool call is executing, raced by the operator closing or switching the
workspace at that moment — the same action `G-CODEag`'s own gate exercises, just at a different instant
in it. Consequence if hit is total and unrecoverable within the run: a live write past the mirror's own
"ended" state, invisible to the registry, matching C13's exact violation. Generalizes by inspection
(not independently re-run) to `openWorkspace` and `endSessionForZeroize`, which read the identical
`taskCheckRunning` flag under the identical pattern — the root cause is entirely inside `runTaskCheck`,
shared by all three callers, not duplicated per-caller logic.

## Shape of the fix (property, not code)

`runTaskCheck`'s own supersession check and its own announcement of `taskCheckRunning` must be one
atomic span under one mutex — either move the supersession check inside the same `e.actMu`-held span
that sets the flag (matching how `runCheck` does its own check-and-set in one span under `actMu`), or
otherwise guarantee that no closer can observe `taskCheckRunning == false` for any session whose
supersession has not YET been decided relative to this call. The three existing `G-CODEag` mutants do
not exercise this — a fourth mutant/gate would need to force the adversarial order (forced-sequence
calling, as in measurement (2) above, not a timing race) since natural scheduling cannot be relied on to
land there either for the exploit or for a gate trying to prove the fix.

## Cleared this pass

- `G-CODEaf` (operator-direct `checkRunning`, `24CODE-P27`'s own closed half): `runCheck` sets
  `checkRunning` atomically within one `actMu`-held span before releasing it (`cmd/scd/code.go:825-837`)
  — no equivalent gap exists; not probed further than reading the code, since the structural shape that
  caused this pass's finding (two mutexes across one logical check) is simply absent there.
- The natural-race harness itself: swept to 3,300 trials specifically to confirm the near-zero hit rate
  was not an artifact of too few trials (300 alone could plausibly be "just unlucky"; 3,300 with the same
  0 result is a meaningfully stronger negative).

## Probe classes run this pass

(1) Orientation — compared `OPEN-FINDINGS.md`'s `24CODE-P27`/`P28` rows and `git log` against the
ADDENDUM's own instruction that no prover pass had yet measured either closure; confirmed both closed
at r44 (`5b4b3627a`), after prover pass 10 (`02618962d`), so genuinely unmeasured by this role. (2) Direct
reading of the real, unmodified `closeSession`/`openWorkspace`/`endSessionForZeroize`/`runTaskCheck`
bodies to find the seam between the two mutexes. (3) Natural-race execution (3,300 trials, two sample
sizes) of the real, unmodified `runTaskCheck` against the real, unmodified `closeSession`, with a
raw-syscall `invoke` standing in for the real jailed subprocess's own write shape. (4) Forced-sequence
execution of the real, unmodified production segments in the exact adversarial order, to separate "is
this reachable by chance" from "is this consequential if reached." (5) Re-ran the standing integrity
checks (below) both before and after the probe files existed, confirming no residue.

**NOT run:** did not build/sweep `gates/code` itself (reviewer-owned; this pass never touched `gates/`).
Did not independently reproduce the same gap against `openWorkspace`/`endSessionForZeroize` directly —
generalized by inspection only (see Reachability above), named as a gap in this pass's own coverage, not
assumed clear. Did not attempt to manufacture a higher natural hit rate via scheduler noise (extra
contending goroutines, `GOMAXPROCS` tuning) — the forced-sequence proof made that additional effort
lower-value than other open work this pass could reach.

## Tripwires (§3)

`sh scripts/citations.sh --check` → `violations=0` (`cited=428 resolving=423`). `sh scripts/lineage.sh
--check` → `violations=0` (`files=453 json-bindings=9`). `CGO_ENABLED=1 go test -tags gate -count=1 -run
TestG09 ./gates/D0/` → `ok`. `just tripwire` → foreground, to completion: deterministic subset GREEN,
every line EXECUTED; `seal-fails-closed EPHEMERAL twins` reported `UNREACHABLE-THIS-ROUND` because the
screen is locked on this box right now (SEP will not issue a key) — named, not treated as a pass, same
discipline every prior pass in this tree has followed; all other named LIVE/unbuilt tripwires
(`sandbox-denies-network`, `provenance-never-launders` (tier), `zeroize-RUNTIME-trigger`, the three
`provision-*` tripwires, both `opaccess-*` tripwires) stay unreachable-by-prover in this sandboxed
session, same standing set every pass in this tree has named.

## Section 4b

Not run this pass — no whole-tier landing since the last read, and the ADDENDUM's own explicit
instruction ("pass eleven: `24CODE-P27`'s fix ... and `24CODE-P28`'s ... have had no completed pass —
they come first") made the differential-use call for this pass's budget. Flagging the omission, per the
project's standing rule.
