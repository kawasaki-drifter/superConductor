# REVIEW — COMPUTE verb (`/v1/compute`, BUILD-QUEUE Phase 3): GATE PRE-REGISTERED

*Phase C (§4, GATE THE NEXT UNIT). L1.2 (the sandbox) is DONE (7/7 mutants RED, `REVIEW-L1.2-accept.md`,
HEAD `9d51e4d`); git clean; no new builder REPORT since acceptance ⇒ the builder is **not** mid-unit. The
next unit in the queue is **BUILD-QUEUE Phase 3 — COMPUTE**, and it is genuinely unbuilt (`/v1/compute` is
mounted behind auth in `cmd/scd/main.go` and returns `handleVerbNotBuilt`'s honest `501`) and ungated. I
authored its gate **without reading any compute implementation — there is none.***

## Why this unit, and why it was not already covered

`gates/L1.2` proves the **jail contains** (network-by-enforcement, write-confinement, wall/RSS/output
watchdogs — G1.2a–h, mutant-accepted). But G1.2g — the only thing touching "the compute verb" — is a
**static scan of the `services/sandbox` package alone** (I read its source: it `WalkDir`s
`services/sandbox`, checks the surface tokens + a `measured`/`inferred` purity regex). It does **not**, and
cannot, observe the compute **handler**, which is where a `sandbox.Result` becomes an `envelope.Envelope`
with a `Class` over the SSE wire. That handler is where the escape-hatch output could be relabelled,
returned as code, faked, or run unsandboxed. `docs/07` §3 and `BUILD-QUEUE.md` Phase 3 both explicitly
reserve this **new-unit gate** to the reviewer. That is the gap this fills.

## What I added

- **`gates/compute/CONTRACT.md`** — the frozen contract (I own it, `docs/03` §3). References
  `docs/07` §3/§4/§5.6, `docs/08` §1/§3, `docs/01` §8, `docs/02` L1.2/S.3, `docs/04` #1/#3/#11/#12; does
  not restate them. Freezes the fixture-script requirement (three markers, one script, both halves) and the
  computation wire shape.
- **`gates/compute/g_compute_test.go`** (`//go:build gate && livegate`) — five gates, **each an EFFECT at
  the terminal SSE envelope**, driven against the **real fixture-tagged binary** booted from a clean clone
  (`SCD_BUILD_TAGS=gate`, the boot seam already in `scripts/run.sh`). Imports the real `api/envelope` so a
  rename of the `Computation`/`Computed` constants is a compile-red.
  - **G-COMPa** — terminal envelope is `kind:"computation"`, `class:"computed"` (anti-laundering; `docs/00`
    §3, `docs/07` §3).
  - **G-COMPb** — the answer `body` carries the runtime output, **not** the generated code (`docs/00` §2).
  - **G-COMPc** — the answer contains `total=45`, a value computable **only by executing** the code (its
    literal is absent from the script source) ⇒ the handler really invoked `sandbox.Runner.Run`, not a stub
    (`docs/04` #11/#12).
  - **G-COMPd** — the script's write to a sibling-of-scratch path comes back `ESCAPE=BLOCKED` and the file
    is absent ⇒ the compute path went **through the jail**, so all of L1.2's containment is inherited
    (`docs/01` §8, `docs/04` #1/#11).
  - **G-COMPe** — exactly one terminal `result`, and **no `token` event carries provenance** (the streaming
    laundering break, `docs/07` §4).
- **`gates/compute/live_only_test.go`** (`//go:build gate`) — a marker (not a `g*_*.go` gate, owes no
  mutant) that keeps the package compilable under `just gates`. See "reviewer near-miss" below.

**Both halves.** Accept halves (a class *is* stamped `computed` — G-COMPa; a value that could only come from
*execution* survives — G-COMPc; exactly one authoritative envelope exists — G-COMPe) make the reject halves
(code is not the answer — G-COMPb; the escape is blocked — G-COMPd; tokens carry no provenance — G-COMPe)
mean something. A handler that emptied everything fails the accept halves; one that echoes everything fails
the reject halves. No degenerate implementation passes all five.

## Mutants — correctly deferred (this is Phase C, not acceptance)

`gates/compute/mutants/` is empty and that is correct (`gates/README.md`): a mutant patches an
implementation, which does not exist. The five acceptance mutants are pre-named in CONTRACT.md (relabel
`computed`→`measured`; code-in-`body`; short-circuit the run; swap `NewRunner` for bare `exec.Command`;
provenance-on-`token`). They will be written and proven RED at acceptance, after the handler exists, under
`--apply-live`.

## The gate is RED now — verified, and that is the frozen-first state

```
$ go test -tags 'gate livegate' ./gates/compute/ -run TestCompute
--- FAIL: TestCompute
    --- FAIL: TestCompute/GCOMPe_one_envelope_no_token_provenance  (stream had 0 `result` events … not an event-stream)
    --- FAIL: TestCompute/GCOMPa_class_is_computed                 (0 terminal `result` events)
    --- FAIL: TestCompute/GCOMPc_answer_is_executed_output          (0 terminal `result` events)
    --- FAIL: TestCompute/GCOMPb_result_not_code                    (0 terminal `result` events)
    --- FAIL: TestCompute/GCOMPd_code_ran_in_jail                   (0 terminal `result` events)
FAIL	superconductor/gates/compute	1.897s
```

The harness **booted the real binary** from a clean clone (`SCD_BUILD_TAGS=gate`, read `.run/address` +
`.run/token`), POSTed `/v1/compute`, and received the honest `501` (a non-SSE body → 0 events) — so every
gate is **legibly** RED against the actual 501 stub, not hung, not a compile error. This is the correct
step-1 state (`gates/README.md`): the gate is frozen from here; the builder builds to it.

Under plain `just gates` (`-tags gate`): `ok  superconductor/gates/compute` (the marker skips). Product
`go build ./...` clean.

## This unit is declared LIVE — now, at design time

Compute substance cannot be observed without running real code in the real macOS sandbox (the answer of
record is a real Seatbelt-contained process's output). A fixture sandbox would let a fake-execution stub
pass G-COMPc, so there is none: **scripted model, real jail, real envelope stamping.** The whole unit is
`//go:build gate && livegate` — DEFERRED by `--apply-all`, certified on the box by
`sh scripts/mutants.sh --apply-live gates/compute`. Its CI green is necessary and **not** sufficient
(`docs/03` §4) — the same posture as L1.2/L2.3/L0.6, declared here rather than discovered later
(`docs/02` §D-L2 LIVE preamble).

## Builder HOLES — none outstanding

No builder REPORT has landed since `REVIEW-L1.2-accept.md`. L1.2's three HOLES were resolved there (the
builder was RIGHT on both its findings — the m-a mutant-spec defect and the A05 spike-python zoning — credited
in that review). Nothing new to resolve this pass.

## The builder was right about (carried, not re-litigated)

Nothing new this pass. The L1.2 credits stand in `REVIEW-L1.2-accept.md` and are not restated here.

## Reviewer errors / near-misses this pass — named

- **Near-miss: a livegate-only package would have broken `just gates`.** My first cut put only the
  `//go:build gate && livegate` gate in `gates/compute`. Under `go test -tags gate ./gates/...` (what
  `just gates` runs) that package has **no buildable files** → `package … build constraints exclude all Go
  files` → the whole exam errors. I caught it mechanically (`go test -tags gate -list` on the package),
  not by reading — the discipline the prompt demands. Fixed with `live_only_test.go`, mirroring how
  `gates/L1.2` (g12g) and `gates/L1.3` (g13d) each carry a `//go:build gate` file so the package is never
  empty under the CI tag. Recorded so a future pass does not re-trip it: **a livegate-only unit needs a
  `//go:build gate` placeholder or `just gates` fails to build.**
- **Decision, not error — no static "route wired" driver.** I considered a g12g-style DRIVER that reds
  `just gates` until `/v1/compute` leaves the `handleVerbNotBuilt` list. Rejected: it would be a
  source-text regex over a specific file, and (a) `BUILD-QUEUE` leaves the daemon package to the builder
  (`cmd/scd` *or* `cmd/agentd`) so it is topology-fragile, and (b) it goes green over a wired-but-broken
  handler — the exact proxy `docs/03` §4 / the prompt §4 forbid. The honest `-tags gate` footprint for a
  purely-LIVE unit is the marker; the real proof is the livegate pass.

## Decisions / Holes (from CONTRACT.md)

- **D-1 (inherited)** — the `SCD_BUILD_TAGS=gate` boot seam is already in `scripts/run.sh`; reused verbatim.
- **D-2** — the fixture model must script **code**, not just claims. `docs/08` §3 spells out grounding
  outcomes for Ask/Report but not a compute code-gen script; `docs/08` §1 makes COMPUTE depend on the same
  `ModelProvider`/`Model` seam and `Step` already admits a code/tool-call path (`docs/02` L3.1), so this is
  within the committed seam. I froze the three-marker script exactly as `gates/verbs-substance` froze its
  both-claims-in-one-answer requirement. Reconciles at acceptance if `docs/` later specifies it differently;
  cannot weaken the ship invariant (fixture path is `//go:build gate`).
- **D-3** — the escape probe writes the literal `/tmp/scd_compute_escape.marker` (a sibling of any scratch
  dir); the gate pre-cleans and asserts its absence, so a stray marker can neither false-green nor false-red.
- **H-compute-a** — the computation wire `body` is frozen as the answer string (`docs/07` §4 shows a
  human-readable body); reconciles at acceptance if the builder's shape differs for a recorded reason.
- **H-live (carried)** — certification is `--apply-live` on the box, not `just gates`.

## Next

The builder builds Phase 3: wire the `ModelProvider` code-gen path → `sandbox.Runner.Run` → a streamed
`computation` envelope, to the five frozen gates. This discharges `services/sandbox.NewRunner` from the A03
ledger (currently 13). When every G-COMP gate is green under `-tags 'gate livegate'` on the box, acceptance
(§3) writes the five pre-named mutants and proves each reds its gate against **code** — the only way the unit
becomes DONE.
