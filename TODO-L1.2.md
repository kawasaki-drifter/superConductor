# TODO — L1.2 sandbox (services/sandbox)

Reviewer handed back (REVIEW-L1.2-builder-up.md): gates frozen, unit unbuilt, my move.
Frozen contract: gates/L1.2/CONTRACT.md. Gates: G1.2a-f,h (livegate) + G1.2g (static).
Mechanism proven: spikes/L1.2-sandbox/FINDINGS.md (macOS 26, sandbox-exec/Seatbelt).

## Surface to satisfy (frozen, gates/L1.2/CONTRACT.md)
- `type Outcome string` + consts OK/Denied/Timeout/OOM/Errored
- `type Limits struct { Wall time.Duration; MaxRSSKB int64; MaxOutput int }`
- `type Result struct { Outcome; Stdout; Code; Notice }`
- `type Runner interface { Run(ctx, code, corpusDir, scratchDir, lim) (Result, error) }`
- `func NewRunner() (Runner, error)` — fail closed (no sandbox-exec / no interp / zero Limits => refuse)

## Mechanism (implement EXACTLY the spike shape)
- wrapper: `sandbox-exec -f <profile> /usr/bin/python3 <script>`
- profile: (deny default); allow exec/fork/mach-lookup/sysctl-read/signal-self; broad file-read*;
  file-write* ONLY under scratchDir (add raw AND EvalSymlinks-resolved /private form); (deny network*)
- ONE watchdog: poll child-group RSS (ps) + wall timer -> SIGKILL group on breach
- output truncation at the wrapper (cappedWriter, max MaxOutput)
- raised exception: Outcome=error, Notice honest, traceback SWALLOWED (never in Notice/envelope)
- child containment inherited (Setpgid; kill -pgid)

## Build order
1. [ ] services/sandbox/sandbox.go — types + NewRunner (fail-closed) -> makes G1.2g surface present
2. [ ] Run: profile gen + sandbox-exec + capped stdout
3. [ ] watchdog: wall + RSS poll, kill group
4. [ ] outcome classification (ok/timeout/oom/error; denied best-effort)
5. [ ] `go test -tags gate ./gates/L1.2/` GREEN (G1.2g)
6. [ ] `go test -tags "gate livegate" ./gates/L1.2/` GREEN (a-f,h) on THIS box
7. [ ] `go build ./...` clean; A03 unaffected
8. [ ] REPORT-L1.2.md + HOLES; hand to reviewer for mutant pass

## HOLES
- CONTRACT says "NewRunner refuses a zero field" but Limits is a Run() param, not NewRunner().
  Resolving: validate zero Limits in Run() (only place Limits is visible). Note for reviewer.
- Outcome=Denied is not exercised by any gate (probes catch OSError -> exit 0 -> OK+BLOCKED-in-scratch,
  or uncaught -> traceback -> Errored). Implementing Denied best-effort via EPERM signature in stderr;
  the load-bearing containment is proven by EFFECT (G1.2a live listener, G1.2b out-of-scratch write),
  not by the Denied label. Flag to reviewer.
- G1.2g scans only services/sandbox; the "computed envelope" / compute-verb wiring named in the
  CONTRACT prose is NOT part of this unit's gated surface. services/sandbox stays provenance-pure
  (never names measured/inferred/computed). Wiring is a later phase.
