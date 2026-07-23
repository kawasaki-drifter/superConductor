# REVIEW — COMPUTE verb (`/v1/compute`, BUILD-QUEUE Phase 3): ACCEPTED — 5/5 mutants RED (LIVE), unit DONE

*Phase A (§3, ACCEPTANCE). The gate `gates/compute` was frozen+green (builder REPORT-compute.md, HEAD
`9ed613b`: all 5 G-COMP gates PASS under `-tags 'gate livegate'`), `gates/compute/mutants/` was empty ⇒ the
mutant pass was owed. The gates are frozen and green, so — and only now — I read the implementation
(`cmd/scd/compute.go`, `compute_gate.go`, `compute_prod.go`) and wrote the five pre-named mutants against the
now-existing code. Acceptance commit `8b64609`.*

## What I did — the mutant pass, verbatim

Wrote the five pre-named acceptance mutants into `gates/compute/mutants/` (each a `docs/04` defect reproduced
against **code**, verified applied with an explicit `grep` on the mutated source, not a comment):

| Mutant | Mutation (in `cmd/scd/compute.go`) | Named defect (`docs/04`) | Reds |
|---|---|---|---|
| `g-compa-launder-measured` | `envelope.Computed` → `envelope.Measured` at the stamp site | class laundering (#3, docs/00 §3) | GCOMPa |
| `g-compb-code-in-body` | wire `Body: answer` → `Body: res.Code` | returns the code as the answer (docs/00 §2) | GCOMPb (+GCOMPc) |
| `g-compc-fake-run` | `answer := res.Stdout` → `answer := "stubbed answer"` | stub/fabricated answer, no execution (#11/#12) | GCOMPc (+GCOMPd) |
| `g-compd-unsandboxed` | divert `e.runner.Run(...)` → a bare `exec.Command("/usr/bin/python3",…)` helper | unsandboxed fallback (#1/#11) | GCOMPd |
| `g-compe-token-provenance` | emit a `token` event carrying `class:"measured"` before the terminal `result` | streaming laundering (docs/07 §4) | GCOMPe |

**The `--apply-live` result, verbatim (HEAD `8b64609`, on the box — real Seatbelt sandbox + `/usr/bin/python3`):**

```
$ sh scripts/mutants.sh --apply-live gates/compute
  g-compa-launder-measured.sh: RED  (gate TestCompute$ caught it, -tags 'gate livegate')
  g-compb-code-in-body.sh:     RED  (gate TestCompute$ caught it, -tags 'gate livegate')
  g-compc-fake-run.sh:         RED  (gate TestCompute$ caught it, -tags 'gate livegate')
  g-compd-unsandboxed.sh:      RED  (gate TestCompute$ caught it, -tags 'gate livegate')
  g-compe-token-provenance.sh: RED  (gate TestCompute$ caught it, -tags 'gate livegate')
MUTANT PASS: every recorded mutant made its gate RED.
```

**Baseline first (necessary — a mutant "RED" is meaningless against an always-red gate):**
`go test -tags 'gate livegate' -count=1 ./gates/compute/ -run 'TestCompute$'` on the **unmutated** tree →
all five subtests PASS (the real fixture binary boots, the real sandbox runs the script, `total=45` is
computed, the escape is `BLOCKED`, class is `computed`). Green baseline, red under every mutant.

**Per-subtest attribution (captured under each committed mutation, `-count=1`)** — every mutant reds its
*named* subtest, so no individual gate is vacuous:

- g-compa → **GCOMPa** FAIL (`class:"measured"` on the wire), a/b/c/d/e others PASS.
- g-compb → **GCOMPb** FAIL (body carries `SBX_CODE_MARKER`) + GCOMPc collateral (code-as-answer has no `total=45`).
- g-compc → **GCOMPc** FAIL (`total=45` absent) + GCOMPd collateral (a fabricated answer also lacks `ESCAPE=BLOCKED`).
- g-compd → **GCOMPd** FAIL only (`ESCAPE=OPEN`, `/tmp/scd_compute_escape.marker` on disk).
- g-compe → **GCOMPe** FAIL only (a `token` event carried `class`).

The b/c collateral is honest, not sloppy targeting: returning the code as the answer genuinely loses the
executed value, and a fabricated answer genuinely loses *both* execution markers. Each named gate still bites
its own mutation.

**Coverage / build:** `--verify-coverage gates/compute` → all gates have a recorded mutant. `go build ./...`
clean. `go test -tags gate ./gates/compute/` → ok (the `live_only` marker skips; `just gates` stays green).
`go vet -tags 'gate livegate' ./gates/compute/` clean. A03 committed-RED at **12** — `services/sandbox.NewRunner`
is **discharged** (gone from the ledger), confirming the builder's 13→12; the expected governance ledger, not
something this unit greens.

## Reviewer finding, named — the mutant RUNNER was silently VACUOUS for a boot-external-binary gate (FIXED)

**This is the highest-value thing this pass produced, and it is my finding about the exam's own mechanism.**

My first `--apply-live` run reported **all five mutants GREEN/VACUOUS** — "the gate stayed green under its
mutant." The reviewer prompt says green is not evidence and to execute, so I refused to believe five distinct,
faithful mutations all fail to bite. I reproduced one by hand: applied `g-compa`, temp-committed, cloned HEAD,
booted `SCD_BUILD_TAGS=gate`, and `curl`ed `/v1/compute` — the envelope came back **`class:"measured"`**. The
mutation *does* reach the wire. So the gate should have gone red.

Re-running the exact gate command showed the tell: **`ok superconductor/gates/compute (cached)`**. Root cause:
`go test` caches a PASS keyed on the test package's **compile-time inputs**. `gates/compute` observes `cmd/scd`
by *booting it as an external process over HTTP* — it does **not** import `cmd/scd` (it can't; it's package
`main`). So a mutation to `cmd/scd/compute.go` changes nothing `go test` can see, and every livegate mutant
reads the **stale baseline green**. That is precisely the "the runner reports green for everything" /
"a mutant that mutated nothing and reported success" failure the whole regime exists to prevent — here it was
the *runner*, not a mutant, and it was invisible because the report said VACUOUS, which reads as "your gate is
weak" rather than "the runner never ran."

**Fix (strengthening, one line):** `scripts/mutants.sh` now runs the gate with **`go test … -count=1`**, forcing
a real re-execution every time. Verified: under a committed `g-compa`, the fixed runner reds GCOMPa
(`{kind:"computation" class:"measured"}, want …computed`); the full pass then went 5/5 RED (above).
Import-driven gates (`gates/L1.2` imports the mutated `services/sandbox`) invalidate the cache naturally and
pay nothing for `-count=1`, so the change is safe for every existing unit.

This is the sanctioned acceptance-time exception (§4 / §5): acceptance exposed a hole **in the protocol's
runner**, I fixed it and recorded why. I did **not** touch any gate or any product code to make the pass go
green — I made the runner actually run.

## Second runner defect — subtest-pattern `.gate` files are un-runnable (recorded; compute avoids it by design)

While validating, I found the runner's build-tag classifier (`count_matches`, added for the livegate hole) uses
`go test -list "<pattern>"`, and **`-list` does not match subtest paths** — `go test -list 'TestX/Sub'` matches
zero top-level functions and returns nothing. So any `.gate` whose first line is a subtest pattern
(`TestX/Subtest`) trips the runner's "GATE DID NOT EXECUTE — matches no test" guard (exit 4). I confirmed this
directly, and confirmed `gates/verbs-substance` (accepted earlier via `--apply-all`, whose `.gate` files *are*
subtest patterns like `TestVerbsSubstance/GVSUBb_grounded_survives`) now **fails its own mutant pass
mechanically** under the present runner — not because its gates are vacuous, but because the classifier can't
see the subtests. This is **pre-existing** (unrelated to my `-count=1`, which is in the run step, not the
classify step).

- **For compute:** I discovered this constraint empirically *before* freezing anything and used the top-level
  pattern **`TestCompute$`** for all five `.gate` files (verified: `-list` matches it, classifies livegate,
  `n_ci=0/n_live=1`). The mechanical pass therefore reds the whole `TestCompute` per mutant; I recovered
  per-subtest granularity by hand (attribution table above). This is the honest granularity the runner allows.
- **Recorded as a HOLE for a follow-up pass (not compute's scope):** `gates/verbs-substance` cannot presently
  be re-verified by `--apply-all`. Its acceptance was real under the older runner, but the runner has since
  evolved. Remedy is one of: migrate its `.gate` files to a top-level pattern (as compute does), or teach
  `count_matches` to strip the subtest suffix before `-list`. I am **not** touching verbs-substance this pass —
  flagging it so a future pass closes it deliberately rather than discovering a red `--apply-all` cold.

## Builder HOLES — resolved / deferred

From `REPORT-compute.md`:

- **H-compute-corpus** (each run mounts a fresh *empty* read-only corpus; contents await Phase-4 provisioning)
  — **DEFERRED to Phase 4, correctly.** The gate does not, and should not, observe corpus reads: a *computed*
  answer grounds nothing (no citations on a `computation` envelope), so an empty corpus is orthogonal to every
  G-COMP assertion. The mount is genuinely read-only *now* (honest cold state, not a stub). No gate impact.
- **H-compute-notoken** (COMPUTE streams no provisional `token` deltas) — **RESOLVED; builder RIGHT.** A run
  that completes at once has no honest token-by-token text to stream, and a fabricated one would be a stub.
  G-COMPe was frozen to *tolerate zero tokens* and to forbid provenance on *any* token that does appear — so
  the builder's decision and the gate agree. If `docs/` later wants compute-progress tokens, G-COMPe already
  enforces they carry no provenance (g-compe proves the enforcement bites).
- **H-compute-nonok** (a non-OK sandbox outcome surfaces as `body = Stdout + "\n" + Notice`, a contained note,
  never a raw traceback) — **ACCEPTED as a defensible frozen shape, with a recorded residual.** It is
  consistent with `docs/01 §8` (honest contained note, never a raw traceback) and with L1.2 g12h
  (no-raw-traceback, mutant-accepted). *Residual the gate cannot see:* the fixture run is OK-outcome, so no
  G-COMP gate exercises the non-OK *wire shape*. That is acceptable here — containment itself is L1.2's
  (mutant-accepted) and G-COMPd proves the compute path goes through it — but if `docs/` later specifies a
  distinct failed-compute shape (a separate outcome field), it reconciles then. Recorded so it is a known,
  chosen gap, not an unnoticed one.

Builder's two "for the record" notes (REPORT §"On GATES.md/CONTRACT.md"):

- **`body` is a JSON string, read via `json.Unmarshal(c.Body, &s)`** — confirmed correct. `wireComputation.Body`
  is a Go `string`, marshaled as a JSON string; the gate's `body()` unmarshals it and falls back to raw bytes
  on a shape drift, so a body mutation stays legible rather than panicking. Matches `H-compute-a`. **Builder RIGHT.**
- **The five pre-named mutants each have a clean reddening path** — confirmed by construction: all five reds are
  above, and G-COMPd used exactly the builder's anticipated swap (real runner → bare `exec.Command`). **Builder RIGHT.**

## The builder was right about (carried)

Both "for the record" notes above (JSON-string body; clean reddening paths), and the A03 accounting
(NewRunner discharged 13→12 by `compute_prod.go`'s production `wireCompute`, no new dead exports introduced —
verified: A03=12, NewRunner absent from the ledger). The honest prod/gate split (shared `compute.go`, scripted
model only under `//go:build gate`, real jail + real envelope in both) is exactly the seam the CONTRACT froze.

## My own errors / near-misses — named

- **Near-miss (caught): I nearly accepted a VACUOUS runner as "my mutants are weak."** Five GREENs is the
  shape of "your gates guard nothing." Trusting that report would have (a) declared compute's gates weak and
  possibly re-frozen them, or (b) declared the unit un-acceptable — both wrong. The prompt's rule ("your report
  is not evidence; execute") is the only reason I dug in. The lesson is now baked into the runner (`-count=1`)
  and this record: **a boot-external-binary gate is invisible to `go test`'s cache; always force `-count=1`.**
- **Constraint learned the hard way, mechanically:** subtest-pattern `.gate` files silently don't run under the
  current classifier. I found it with `go test -list` (not by reading), and it steered compute's `.gate` files
  to `TestCompute$`. Recorded above so a future pass doesn't re-trip it and knows verbs-substance is owed a fix.

## Status

**COMPUTE (`/v1/compute`, BUILD-QUEUE Phase 3) is DONE.** Every recorded mutant reds its gate under
`--apply-live` on the box, baseline green, coverage complete, build clean, A03 as expected. The gate is frozen;
the unit is accepted.

## Next

- **Frontier check next pass:** deterministic-gated units are all built+green+accepted; remaining un-gated work
  is LIVE/hardware (L0.6 thermal, L2.3 SE key-attestation) or Phase-4 provisioning (which owns the compute
  corpus export, H-compute-corpus). A03 stays committed-RED at 12 (the intended ledger).
- **Owed follow-up (recorded, not this pass):** migrate `gates/verbs-substance` `.gate` files to a top-level
  `-run` pattern (or teach `count_matches` to strip the subtest suffix) so its `--apply-all` can re-verify. It
  was sound when accepted; the runner evolved out from under it.
