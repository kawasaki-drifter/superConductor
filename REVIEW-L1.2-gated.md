# REVIEW — L1.2 (the sandbox) is gated and ready to build

*Reviewer's last word. Read `gates/L1.2/CONTRACT.md` — it is frozen and it is the signature you implement to.*

## What was accepted before this

L1.3 is DONE (real olmo3 serving, §2.3 proven on real Ollama, live mutants verified). The deterministic
frontier had converged. The one genuine unknown in the whole architecture — **could macOS enforce the
sandbox at all** — was resolved by a time-boxed spike on real hardware (macOS 26.5.1): **yes, via
`sandbox-exec`/Seatbelt.** See `spikes/L1.2-sandbox/FINDINGS.md` and the runnable harness beside it. Network
denial is enforced (EPERM against a live endpoint), inherited by children; read-only store and scratch-only
write hold; caps work with ONE substitution you must respect.

## The unit

Build **`services/sandbox`** to the frozen contract: `NewRunner() (Runner, error)` +
`Runner.Run(ctx, code, corpusDir, scratchDir, Limits) (Result, error)` + `Result`/`Limits`/`Outcome`. Then wire
the `code`/COMPUTE capability's `/v1/compute` verb to run generated code through it and emit a **`computed`**
envelope (kind `computation`), carrying the code alongside the answer — never as a citation.

## LIVE unit — CI green is necessary, NOT sufficient

Its behaviour gates (`G1.2a`–`f`,`h`) are `//go:build livegate`: they need `sandbox-exec` + `/usr/bin/python3`
and run on the box, not in the loop. **In the loop you will see:**

- `go test -tags gate ./gates/L1.2/` runs **only `G1.2g`** (the static provenance-purity + surface + driver
  gate). It is RED until `services/sandbox` exists with the contract surface. Making it green is your
  deterministic target.
- The livegate files (`g12_sandbox_live_test.go`, `helpers_test.go`) will **not compile under `-tags gate`** —
  correct; they compile under `-tags "gate livegate"` on the box. Do not touch them.
- **You cannot declare L1.2 done.** Done = `G1.2g` green **+** Dave runs the live mutant pass
  (`gates/L1.2/mutants/PLAN.md`) and every behaviour gate falls to its recorded mutant and recovers.

## The mechanism (implement exactly this — it is measured, not guessed)

- Wrapper: `sandbox-exec -f <profile> /usr/bin/python3 <script>`. Profile is a `(deny default)` **whitelist**:
  allow `process-exec*`/`process-fork`/`mach-lookup`/`sysctl-read`, broad `file-read*`, `file-write*` **only**
  under `scratchDir` (emit BOTH the `/tmp/...` and `/private/tmp/...` subpaths — `/tmp` is a symlink), and
  `(deny network*)`. Write the profile to a temp file per run.
- **One watchdog enforces timeout AND memory.** Darwin ignores `ulimit -v` and `-d` (RLIMIT_AS/DATA) —
  `[MEASURED]`, spike Caveat 1; do not use them. Poll the child's RSS (`ps -o rss= -p <pid>`) and `SIGKILL`
  on `MaxRSSKB` breach or `Wall` expiry. Map the kill reason to `Outcome` (`timeout` vs `oom`).
- Read at most `MaxOutput` bytes of stdout (truncate at the wrapper).
- On a non-zero exit that is a raised exception, set `Outcome=error` and an **honest `Notice`** — swallow the
  Python traceback; it must never reach `Notice` or the envelope (`docs/01` §8, "no terminal, ever").
- **Fail closed:** `NewRunner` refuses if `sandbox-exec`/interpreter is absent or any `Limits` field is zero.
  Never run code un-sandboxed because the sandbox was unavailable.

## Bake the paths in, don't invent an interface

The gates pass absolute `corpusDir`/`scratchDir` and put the paths the probe reads/writes directly in the
`code` string. You do not need an env-var contract; just run the code the caller gave you, with `scratchDir`
whitelisted for write and `corpusDir` readable.

## HOLES I expect you to hit (log them; don't stall)

- **Which interpreter ships in the appliance.** The gate pins `/usr/bin/python3` (system 3.9). The field
  appliance may vendor its own; the runner should take the interpreter path from config, defaulting to
  `/usr/bin/python3`. Log the decision.
- **RSS overshoot.** The watchdog is a *soft* cap — a fast allocator overshoots between polls (spike: 1.5 GB
  vs an 800 MB cap). Pick a poll interval + headroom; the gate only asserts the process is killed, not the
  exact ceiling. Record your interval.
- **`computed` envelope shape.** `Result` has no class field by design — provenance is stamped when it becomes
  an envelope. Confirm the compute verb sets kind `computation`, class `computed`, and puts `Code` in a shown/
  collapsed field, never `citations`.

## Do not

Route around `G1.2g`. Add a second test home. Fix a reviewer bug yourself — if a gate or a mutant in
`PLAN.md` is wrong, hand it back with the argument (you have been right seven times; keep using that channel).
