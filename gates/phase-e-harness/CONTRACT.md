# G-PEH — the Phase-E grading harness (`24RETR-P21` Phase E, `eval/phase2/grade` + `eval/phase2/compare`)

Authored by the reviewer lane under the standing build-autonomy delegation (`docs/00` §6, 2026-09-19) —
**delegated**, not operator-reviewed. Direct task from the conductor loop, 2026-09-26: gate the ONNX
head-to-head harness the operator is about to make a real go/no-go call off, before Phase 2 training
proceeds. Row: `OPEN-FINDINGS` `24RETR-P21`, Phase 2/Phase E, builder commit `6dc34c0ec`.

**The code under exam already exists** (`eval/phase2/grade/main.go`, `eval/phase2/compare/main.go`) —
unusual for this exam's normal sequencing, and recorded here as a deviation with a reason: the builder's own
handoff says plainly *"that's MY testing, not independent, and I'm the one who wrote it — the exact
'proposer never equals decider' gap this project's whole method exists to close."* This unit is that
closure. Per §3 of `PROMPT-REVIEW.md`, reading the implementation is safe once acceptance is the question
being asked, which is exactly the question here — there is no code yet unwritten to leak a shape into.

## §0 What was verified by reading, before any gate was written

**Reuse is real, not a look-alike.** `eval/phase2/grade/main.go:116-138` constructs
`entail.NewClient(pin(*entailBin), pin(*ortLib), pin(*model), pin(*tokenizer))`, wraps it in
`grounding.Veto{Entailer: client, Threshold: grounding.CalibratedThreshold}`, and calls
`veto.ChunkBacksClaim(ctx, c.Passage, c.Claim)` inside the per-case loop. `eval/goldset/verifier/run_test.go`
(`TestVerifierCases_OnBox`, lines 70-82) constructs the identical `entail.NewClient(...)` /
`grounding.Veto{...}` / `veto.ChunkBacksClaim(ctx, c.Passage, c.Claim)` call. Both call the SAME exported
method, `func (v Veto) ChunkBacksClaim(ctx context.Context, chunkText, claim string) bool`
(`api/grounding/support.go:790`) — one function, not two implementations that happen to agree today. A
future change to `ChunkBacksClaim`'s decision logic changes both call sites identically, by construction,
not by discipline someone has to remember to keep in sync.

**No `-label`-keyed asymmetry exists today.** `grep -n label eval/phase2/grade/main.go` (verified 2026-09-26)
shows exactly two uses: the `flag.String("label", ...)` declaration and `Label: *label` in the
`gradeResult{...}` literal. No `if`/`switch`/map keyed on `*label`'s value anywhere in the file — the
counting loop (lines 136-168) never reads `*label` at all. §2 below freezes this property structurally
going forward (the extracted counting function takes no label parameter, so it has no way to see which
artifact set is being graded), rather than re-deriving it by re-reading source on every future change.

## §1 Scope split — two sub-units, two Go packages, because they compile in different states today

- **`gates/phase-e-harness/compare/`** — `eval/phase2/compare/main.go`'s three refusal properties and its
  verdict logic. Tested BLACK-BOX, by building and running the real `compare_grades` binary against synthetic
  JSON fixture files and reading its exit code + stdout/stderr — no ONNX runtime involved (compare never
  touches an entailer), so this needs no refactor and runs against the CURRENT code today. **Green at
  authoring, against the real unpatched binary** — the mutant pass (§3) is what proves it is not vacuous.
- **`gates/phase-e-harness/tally/`** — the per-case classification tally inside `grade/main.go`'s `main()`
  (false-refused vs. false-accepted vs. plain-incorrect, never conflated). This logic is currently INLINE in
  `func main()`, reachable only by constructing a real `entail.Client` (native ONNX Runtime dylib via
  `purego`), which a gate must not require to compile and run on every mutant sweep. **This sub-unit is
  RED BY NON-COMPILATION at authoring** — `superconductor/eval/phase2/gradelib` does not exist yet. That is
  the correct starting state (`gates/README.md`: "gates do not compile until the implementation exists").

Two directories, two packages, so the tally package's compile failure cannot mask the compare package's
already-green, already-mutant-tested result — the same pattern `gates/L3/l31`..`l35` and `gates/L4/l41`/`l42`
already use for one unit's several sub-concerns.

## §2 Owed refactor (builder lane, NOT done by the reviewer — reviewer never writes product code)

Extract the counting loop out of `eval/phase2/grade/main.go`'s `func main()` into an importable package,
frozen here so the gate that imports it cannot learn its shape from the refactor:

```go
// package gradelib, at eval/phase2/gradelib/gradelib.go (or grade/gradelib.go — either import path is fine,
// the reviewer does not care which, ONLY the exported signature below is frozen)
package gradelib

type Case struct {
	ID                 string
	Claim              string
	Passage            string
	ExpectedVerdict    string // "accept" or "reject"
	Shape              string
	KnownInstrumentGap string
}

type ShapeTally struct {
	Correct int
	Total   int
}

type Result struct {
	Total             int
	Correct           int
	ExpectAcceptTotal int
	ExpectRejectTotal int
	FalseRefused      int // expected accept, got reject
	FalseAccepted     int // expected reject, got accept
	FalseRefusedRate  float64
	FalseAcceptedRate float64
	ByShape           map[string]ShapeTally
	Misses            []string
}

// Tally scores every case in cases through backs (the veto decision — production code passes
// veto.ChunkBacksClaim bound to a real *entail.Client; a gate test passes a synthetic fake). Tally takes
// NO label/model-identity parameter of any kind — by construction, the counting logic has no way to
// special-case which artifact set produced backs, which is what makes the harness's "one code path for
// both models" claim a property of the TYPE SIGNATURE, not a promise about today's if-statements.
func Tally(cases []Case, backs func(passage, claim string) bool) Result
```

`grade/main.go` then becomes a thin wrapper: build the real veto, call
`gradelib.Tally(convertedCases, func(p, c string) bool { return veto.ChunkBacksClaim(ctx, p, c) })`, copy the
result into the existing `gradeResult` JSON-output struct alongside the metadata fields (`Label`, `EntailBin`,
`OrtLib`, `Model`, `Tokenizer`, `CasesFile`, `CasesSHA256`, `Threshold`) that `Tally` never sees. This changes
NO observable behaviour of the shipped `grade_entailer` binary — same JSON schema, same stdout line, same
exit codes — it only moves the arithmetic behind a seam a gate can call without an ONNX runtime.

The gate in `gates/phase-e-harness/tally/g_peh_tally_test.go` imports this package and calls `Tally` directly
with synthetic `Case`s and a fake `backs` closure that returns exactly the accept/reject pattern the test
dictates — never a real entailer. **Until this lands, `gates/phase-e-harness/tally/...` does not compile —
that is this unit's honest RED, not a runner defect.**

## §3 `gates/phase-e-harness/compare/` — the three refusals and the verdict, black-box

Every test in this package builds the real `eval/phase2/compare` binary once (`go build`, no `-tags gate` —
`compare`'s own source is an ordinary buildable package) and runs it against synthetic JSON files written to
`t.TempDir()`, reading `cmd.ProcessState.ExitCode()` and `CombinedOutput()`. It never reads or greps
`compare/main.go`'s source — this is an EFFECT test of the shipped binary, not a proxy over its text.

**G-PEH-compare-b** (`cases_sha256` mismatch): two synthetic grade JSONs, identical in every field except
`cases_sha256`. Must exit non-zero, and stdout+stderr combined must NOT contain the substring `"VERDICT"` —
refusal must mean no comparison was printed, not merely a warning alongside one.

**G-PEH-compare-c** (`threshold` mismatch): same shape, differing only in `threshold`. Same assertion.

**G-PEH-compare-d** (case-total mismatch): same `cases_sha256` and `threshold`, differing `total` (equivalently
`expect_accept_total`/`expect_reject_total`). Same assertion — this is the one refusal that can trigger even
when the digest matches, so it needs its own fixture, not a corollary of G-PEH-compare-b.

**G-PEH-compare-e** (verdict quadrants): six fixture pairs, matching `cases_sha256`/`threshold`/totals,
varying only the two rate fields:

| student vs. incumbent | false-refused | false-accepted | want |
|---|---|---|---|
| ties on both | `==` | `==` | INCUMBENT STANDS |
| refused worse | higher | `==` | INCUMBENT STANDS |
| accepted worse | `==` | higher | INCUMBENT STANDS |
| both worse | higher | higher | INCUMBENT STANDS |
| refused better, accepted equal | lower | `==` | SHIPS |
| refused better, accepted better | lower | lower | SHIPS |
| refused better, accepted WORSE | lower | higher | INCUMBENT STANDS |

The `==`/lower boundary in the last two rows is the mutant target named in the task: a mutant loosening the
verdict's `<` to `<=` on false-refused, or dropping the false-accepted half of the condition entirely, must
flip one or more of the first four rows from INCUMBENT STANDS to a false SHIPS.

Assertion reads the printed `VERDICT: SHIPS` / `VERDICT: INCUMBENT STANDS` line from stdout — the same text
an operator reading the tool's own output sees, not an internal field.

## §4 Acceptance

Green requires: `gates/phase-e-harness/compare/...` passes today, AND `gates/phase-e-harness/tally/...`
compiles and passes once `gradelib.Tally` (§2) lands with the frozen signature. Mutants (recorded in each
sub-package's own `mutants/`):

- compare: delete each of the three refusal checks (three mutants, b/c/d); loosen `<` to `<=` and drop the
  false-accepted half of the verdict condition (two mutants, e1/e2) — each must re-red exactly its own
  `G-PEH-compare-*` test and leave the others green.
- tally: swap the false-refused/false-accepted counters (proving the "never conflated" property is actually
  checked, not just asserted in prose); count a miss without incrementing either bucket (the "conflated with
  plain incorrect" failure mode named in the task) — both owed once `gradelib` exists and the sub-package is
  green.

## §5 Additive extension — `Result.PerCase` (2026-09-26, reviewer, minimal gate)

`Result` gained `PerCase []CaseRecord` (`CaseRecord{CaseID, TrueLabel, Prediction, Correct}`, one row per
input case, same order as `cases`, always populated — not just misses) so a grade run's summary counts can
be re-diagnosed later against WHICH cases flipped. Additive and backward-compatible; no existing field's
shape or semantics changed, so §2–§4 above stand unmodified.

**Gated property** (`TestGPEHTallyD_PerCaseRowsMatchOrderCountAndTally`,
`gates/phase-e-harness/tally/g_peh_tally_test.go`): `len(PerCase) == Total` with `CaseID` in input order;
every row's `Correct` reduces to `TrueLabel == Prediction`; and — the check that actually catches a
`Prediction`/`TrueLabel` field swap, since that swap is invisible to the same-row equality check above —
summing `PerCase` by outcome (`!Correct` cases split by `TrueLabel`) reproduces the already-tested
`Correct`/`FalseRefused`/`FalseAccepted` totals exactly. Mutant `G-PEH-tally-d`
(`mutants/g-peh-tally-d-swap-percase-prediction-truelabel.sh`) swaps the `TrueLabel`/`Prediction` field
assignments in the `CaseRecord{}` literal; confirmed RED against this test, GREEN on the unmutated tree.
