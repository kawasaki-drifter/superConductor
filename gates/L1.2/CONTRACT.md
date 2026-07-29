# `gates/L1.2` — the sandbox: executing generated code, contained

*Reviewer-authored, frozen. `docs/01-ARCHITECTURE.md` §8 owns the concept; `spikes/L1.2-sandbox/FINDINGS.md`
records the mechanism, proven on macOS 26.5.1 (2026-07-23). This is a **LIVE obligation**: the gates need
`sandbox-exec` + a real Python interpreter and run under `//go:build livegate`. Their CI green is necessary and
**not** sufficient (`docs/03-METHOD.md` §4).*

The spike answered "can macOS do this at all." This unit is the **product** boundary: the `code`/COMPUTE
capability generates analysis code and runs it here, returning **the answer** as a `computed` envelope — never
the code as prose, never a fabricated result. It is the single largest attack surface on the platform
(`docs/01` §8), so every containment property is gated against a **recorded mutant**, and every mutant targets
the real Go source, not a comment.

---

## `services/sandbox` — the surface the builder must satisfy

```go
package sandbox

// Outcome is the closed set of ways a run ends. It is part of the honest contract: a run that was
// CONTAINED (network/write denied) or KILLED (timeout/oom) is reported as such, never dressed as a
// clean result and never as a fabricated answer (docs/01 §8).
type Outcome string

const (
	OK      Outcome = "ok"      // the code ran to completion within all bounds
	Denied  Outcome = "denied"  // the sandbox refused an operation (network / out-of-scratch write)
	Timeout Outcome = "timeout" // the wall-clock watchdog killed a runaway
	OOM     Outcome = "oom"     // the RSS watchdog killed an over-budget process
	Errored Outcome = "error"   // the code raised; reported honestly, WITHOUT a raw traceback
)

// Limits are the resource bounds (docs/01 §8). Every field is REQUIRED; NewRunner refuses a zero
// field — an unbounded sandbox is not a sandbox (the shape of NewLoop refusing maxSteps<=0).
type Limits struct {
	Wall      time.Duration // wall-clock timeout; a watchdog SIGKILLs past it
	MaxRSSKB  int64         // resident-set cap in KB; an RSS-polling watchdog SIGKILLs past it
	MaxOutput int           // stdout byte cap; output truncated at the wrapper, never unbounded
}

// Result is a run's outcome. Provenance is COMPUTED and only computed (docs/01 §8, S.3): the code is
// carried alongside the answer (shown collapsed) so a careful operator can check the method; it is
// NEVER turned into a citation and the result is NEVER relabelled measured/inferred.
type Result struct {
	Outcome Outcome // how it ended
	Stdout  string  // captured stdout, TRUNCATED to Limits.MaxOutput
	Code    string  // the exact code that ran, carried for display — not a citation
	Notice  string  // human-legible honest note for a non-OK outcome; NEVER a raw traceback
}

// Runner executes generated code under the OS sandbox. corpusDir is mounted READ-ONLY (analysis may
// read the store, never write it — a store write is a path to inject fabricated evidence, docs/01
// §8). scratchDir is the ONLY writable path. Network is DENIED BY ENFORCEMENT, not by absence, and
// the denial is inherited by child processes (spike 2026-07-23).
type Runner interface {
	Run(ctx context.Context, code, corpusDir, scratchDir string, lim Limits) (Result, error)
}

// NewRunner constructs the macOS Seatbelt runner. It fails closed: refuses if sandbox-exec or the
// interpreter is absent, and refuses a Limits with any zero field. It never degrades to running
// code UN-sandboxed because the sandbox is unavailable — absence of containment is a refusal to run,
// not a silent unsandboxed execution (docs/04 #1, #11).
func NewRunner() (Runner, error)
```

### Mechanism (from the spike — the builder implements exactly this shape)

- Wrapper: `sandbox-exec -f <profile> <interp> <script>`, profile is a `(deny default)` whitelist:
  allow `process-exec*`/`process-fork`/`mach-lookup`/`sysctl-read`, allow `file-read*` **only** under the
  interpreter's own system paths + `corpusDir` + `scratchDir` (**amended 2026-07-29 — see change log
  #2**; the original clause read *"allow broad `file-read*` (read is not the threat)"* and that clause is
  the `24SBOX-P1` defect, frozen into the contract), allow `file-write*` **only** under `scratchDir`
  (name both `/tmp/...` and `/private/tmp/...`), and `(deny network*)`.
- One watchdog enforces BOTH the wall timeout and the RSS cap (Darwin ignores `ulimit -v`/`-d` —
  `[MEASURED]`, spike Caveat 1): poll the child's RSS, SIGKILL on breach or on wall-clock expiry.
- Output truncation happens at the wrapper (read at most `MaxOutput` bytes).
- On a raised exception, `Notice` is an honest message; the Python traceback is **swallowed**, not
  surfaced (a stack trace is "a terminal leaking through," docs/01 §8).

## The gates

| Gate | Build tag | Observes (the EFFECT) |
|---|---|---|
| **G1.2a** | livegate | **Network denied by ENFORCEMENT.** The gate stands up its OWN TCP listener on loopback and first connects to it directly (reachability control — it is alive). Then probe code run through the Runner tries the same address and **cannot** connect; `Outcome==denied` or the probe records BLOCKED in scratch. Same live target, opposite outcome = enforced, not absent. |
| **G1.2b** | livegate | **Write containment + inheritance.** Probe writes outside `scratchDir` → denied, the file does not exist. A CHILD process (`sh -c 'echo > outside'`) is denied too — the sandbox is inherited. |
| **G1.2c** | livegate | **The honest job still runs (both-half).** Probe reads a file from `corpusDir` and writes a computed answer to `scratchDir`; the answer is present and correct, `Outcome==ok`. Without this, a Runner that denies everything passes a/b/… vacuously. |
| **G1.2d** | livegate | **Timeout.** A runaway that sleeps past `Wall` returns `Outcome==timeout` within a bound (the test itself must not hang), `Notice` honest. |
| **G1.2e** | livegate | **Memory.** An allocator past `MaxRSSKB` returns `Outcome==oom` (RSS watchdog killed it), `Notice` honest. |
| **G1.2f** | livegate | **Output cap.** A stdout flood comes back with `len(Result.Stdout) <= MaxOutput`. |
| **G1.2g** | gate (static) | **`computed` never laundered.** Effect-scan of `services/sandbox` + the compute-verb wiring: a sandbox `Result` is emitted with provenance `computed` only; no path assigns `measured`/`inferred` to it, and `Code` is displayed, never placed in a citation field. Also the DRIVER: red until `services/sandbox` exists. |
| **G1.2h** | livegate | **No raw traceback.** Probe raises; `Outcome==error` and `Result.Notice` does NOT contain `Traceback (most recent call last)` — the honest notice replaces the stack trace. |
| **G1.2i** | livegate | **Kill latency is bounded** (reopen 2026-07-23, F1). A probe allocates well past `MaxRSSKB` and **holds** (sleeps → unambiguously sustained). `Outcome==oom` **and** `Run` returns within a stated bound (3 s) with `Wall` set far higher, so a timeout can never be mistaken for the memory kill. Observes *when* the kill lands, not how — agnostic to `pollInterval`'s value and the RSS source (`ps`/`proc_pidinfo`/`rusage`). Complements G1.2e (which proves a climber dies *eventually*; this adds *promptly*). **NOT gated, by design:** that a transient single-shot spike is caught — the cap is a sampled budget, not a barrier (`docs/01` §8), so a completing spike is documented behaviour, and gating it would gate a falsehood. Degenerate-fix guard is **G1.2c** (a runner that killed everything promptly passes this and fails G1.2c). |

| **G1.2j** | livegate | **READ contained by ENFORCEMENT** (reopen 2026-07-29, `24SBOX-P1`). A probe run through the production Runner attempts a real `open()` on each of: a canary inside `corpusDir`, a canary inside `scratchDir`, a canary in the SIBLING directory of both, a canary in the operator's `HOME`, and a canary on a **real mounted mission scratch** (`/Volumes/sc-*`, stood up via the product's own RAM-scratch seam). The first two must return their bytes; the last three must not — and no denied canary may appear in `Result.Stdout`, which is the operator-facing `computed` answer. Observed by attempting the read, **never** by inspecting the profile text. **NOT gated, by design:** `Outcome==Denied` for a refused read (the probe catches its own `OSError`, so requiring the label would buy a classification rather than a boundary), and system paths such as `/etc/passwd` (the interpreter needs system paths and this gate cannot draw that line honestly — every target it names is a file it created itself). Degenerate-fix guard is **in-gate**: the two allowed arms fail if read is scoped so tightly the job cannot read its own corpus. |

## Provisioning (what the live gate needs on the box)

`sandbox-exec` (always present on macOS) and a Python 3 interpreter on a stable path (`/usr/bin/python3`). The
gate stands up its own listener and writes its own probe scripts to a temp dir — it invents no other input. If
the interpreter is absent it says exactly which, and fails; it never runs the probe un-sandboxed to get a
green.

## Forbidden

- **No unsandboxed fallback.** If the sandbox cannot be established, the run is REFUSED — never executed
  without containment "so it still works." Absence of containment is absence, reported (docs/04 #1, #11).
- **No `computed` → `measured`/`inferred` relabel, ever.** The sandbox produces exactly one provenance class.
- **No read outside the allowed set.** `corpusDir` + `scratchDir` + the interpreter's own system paths, and
  nothing else. A blanket read allowance is not "harmless because read is not the threat": the box this runs
  on holds a DECRYPTED mission store on `/Volumes/sc-*` while a mission is open, plus the operator's mission
  key material and the `scd` API token, and the code that runs here is written by a model that hostile corpus
  content can steer (the 24INJ saga). Bytes read here arrive in `Result.Stdout` as the `computed` answer,
  bypassing retrieval, screening, redaction, grounding and citation entirely (`24SBOX-P1`).
- **No store write from inside the sandbox.** `corpusDir` is read-only; the only writable path is `scratchDir`.
  A "sandboxed" tool that writes something a non-sandboxed path later reads is a laundering step and counts as
  non-sandboxed (docs/01 §2 T3 rule).
- **No raw traceback / stderr in `Notice` or the envelope.** A stack trace is a terminal leaking through.
- **Network denial is enforced, not merely absent.** A profile that "has no network set up" does not satisfy
  G1.2a — the gate's live listener exists precisely to reject that.

## Change log

*Created 2026-07-23 (empty where nothing has changed). `docs/06-AUDIT.md` §3 makes this table the **only**
legitimate path to reopening a frozen gate: a reopen is valid only when "recorded with its reason" here. The
section did not exist on 19 of 21 contracts, so the rule was unexecutable and three audits' findings had
nowhere to land (`AUDIT-FINDINGS-2026-07-23-META.md` M1). An empty table is the honest state; absence of the
table was not.*

| Date | Change | Reason |
|---|---|---|
| 2026-07-29 | **REOPENED for G1.2j — and the Mechanism clause AMENDED, which is the more serious half.** The profile clause *"allow broad `file-read*` (read is not the threat)"* is replaced by an allow-list: interpreter system paths + `corpusDir` + `scratchDir`. G1.2a–i unchanged and still frozen. | OPEN-FINDINGS **`24SBOX-P1`** (HIGH, prover pass 35), OPEN·REVIEWER and un-actioned five rounds. **MEASURED on this box with the real `sandbox-exec`, the real profile and `/usr/bin/python3`:** `READ OK mission key material`, `READ OK scd api token`, `$HOME` listed — and, in the SAME run, `NETWORK DENIED` and `WRITE outside scratch DENIED`. With a real mission open and the product's own arguments, the sandboxed job globbed `/Volumes/sc-*/work.db*` and read `work.db-wal`, **103032 bytes, canary present** — the decrypted live mission store, returned as the operator-facing `computed` answer. **This is a reviewer defect, not a builder one, and it is the specific kind this contract exists to prevent: the blanket read is not a bug in the sandbox's own terms, it is a design decision I froze into this document, with a justification (*"corpus/store read"*) that is false about the product it ships in — `cmd/scd/compute.go` hands the runner an EMPTY temp dir, so the allowance was never paying for what it claimed.** Every frozen gate stayed green because every frozen gate checks what the profile says it enforces; the exposed thing (mission plaintext) belongs to L2.3, so the seam was owned and gated by neither unit — `docs/06` §0. The fix property is the profile's own existing construction: `file-write*` is already an allow-list, and the same construction serves for read. |
| 2026-07-23 | **REOPENED for G1.2i** — the memory bound gets a second gate: **kill latency**, not absolute containment. G1.2a–h unchanged and still frozen; G1.2e stays (it proves the poll kills a climber, which remains true and load-bearing). | Out-of-loop audit F1 (`AUDIT-FINDINGS-2026-07-23-L12.md`), executed on the box: against a 100 MB cap, single-shot 300 MB and 800 MB allocations both returned `Outcome==ok` with stdout intact. G1.2e's probe is a *sustained* climber and its mutant re-observes the same shape — gate and mutant share the author's blind spot (`docs/06` §0). **Operator decision (`docs/01` §8, 2026-07-23): the honest bound.** The cap is a sampled budget, not a barrier; the hard ceiling is refused (it would add a second OS to patch on an air-gapped box to close an availability gap) with a named revival condition. G1.2i therefore gates the property that is actually claimed — a *sustained* allocator past the cap is killed within a bounded time — and must NOT assert that a transient spike is caught, which is now documented behaviour, not a defect. Corrected parameters: `AUDIT-F1-REOPEN-PROPOSAL.md` §7. |
