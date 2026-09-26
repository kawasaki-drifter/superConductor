# REVIEW — `24RETR-P21` Phase E harness (`gates/phase-e-harness/`)

**STATUS: ACCEPTED (this addendum, 2026-09-26, same session).** Builder landed the owed `gradelib`
extraction (`fd7492193`), exact frozen signature from `CONTRACT.md` §2 — independently re-verified below,
not trusted from the builder's own report. Both sub-units are now green with a complete, verified mutant
pass: 5/5 in `compare/`, 2/2 in `tally/`, 7/7 overall. See §7 for the acceptance record; §§0-6 are the
original gate-authoring pass, unchanged.

Direct task from the conductor loop, 2026-09-26 (not a `docs/02-DELIVERABLES.md` queue unit and not an
`OPEN-FINDINGS.md` row of its own — it is the exam for a tool the operator is about to make a real go/no-go
call off, so it got exam-first treatment before Phase 2 training proceeds). Code under exam: builder commit
`6dc34c0ec` (`eval/phase2/grade/main.go`, `eval/phase2/compare/main.go`), already landed — an explicit
deviation from the normal "gate before code exists" sequencing, recorded per `PROMPT-REVIEW.md` §4's own
requirement to record any gate-timing deviation, with the reason: the builder's own handoff named itself as
"not independent" testing and asked for exactly this closure.

## §0 Reuse verification (read, not gated — a one-time fact about the code as written)

Confirmed `eval/phase2/grade/main.go`'s `veto.ChunkBacksClaim(ctx, c.Passage, c.Claim)` call and
`eval/goldset/verifier/run_test.go`'s `TestVerifierCases_OnBox` call the identical exported method,
`func (v Veto) ChunkBacksClaim(ctx context.Context, chunkText, claim string) bool` (`api/grounding/support.go:790`)
— same `entail.NewClient(...)` construction, same `grounding.Veto{Entailer: ..., Threshold:
grounding.CalibratedThreshold}` wrapping. Real reuse, not a look-alike reimplementation. Also confirmed no
`-label`-keyed branch exists anywhere in `grade/main.go` today (`*label` used exactly twice: the flag
declaration and the `Label: *label` JSON-output field) — recorded in `CONTRACT.md` §0.

## §1 What was gated

`gates/phase-e-harness/CONTRACT.md`, split into two Go packages (own-package-per-sub-concern, same pattern
as `gates/L3/l31..l35` / `gates/L4/l41,l42`):

- **`gates/phase-e-harness/compare/`** — black-box CLI tests against the real, built `compare_grades`
  binary (no ONNX involved, no refactor needed): `G-PEH-compare-b/c/d` (the three refusal properties:
  `cases_sha256`, `threshold`, case-totals mismatch) and `G-PEH-compare-e` (the six-quadrant — now seven,
  see below — SHIPS/INCUMBENT-STANDS verdict table).
- **`gates/phase-e-harness/tally/`** — imports `superconductor/eval/phase2/gradelib`, which does not exist.
  RED by non-compilation, the correct starting state. This is the **owed builder-side refactor**
  (`CONTRACT.md` §2): extract `grade/main.go`'s inline counting loop into an importable, pure
  `gradelib.Tally(cases []gradelib.Case, backs func(passage, claim string) bool) gradelib.Result` — frozen
  signature, no `label`/model-identity parameter of any kind, so "one code path for both models" becomes a
  property of the type signature rather than something a future edit could quietly break. Three tests
  already written against that frozen signature (never-conflated false-refused/false-accepted counting,
  rate denominators keyed on the expected class not the raw total, per-shape sums agreeing with the overall
  tally) — they will run the moment the package exists; I did not write it, since the reviewer never writes
  product code, including a refactor of already-shipped code.

## §2 RED/GREEN measurements

- `gates/phase-e-harness/compare/...`: **GREEN at authoring**, against the real unpatched
  `eval/phase2/compare/main.go` — no refactor needed, this half needed no code change to reach green.
- `gates/phase-e-harness/tally/...`: **RED at authoring, by non-compilation** (`gradelib` package does not
  exist) — verified directly:
  ```
  gates/phase-e-harness/tally/g_peh_tally_test.go:19:2: package superconductor/eval/phase2/gradelib is not in std
  FAIL	superconductor/gates/phase-e-harness/tally [setup failed]
  ```
  This is the "measure RED against the current, unpatched code" the task asked for — the honest RED is
  "the seam this gate needs isn't there yet," not a contrived defect.

## §3 Mutant pass — `gates/phase-e-harness/compare` (the only half currently buildable)

`sh scripts/mutants.sh --apply-all gates/phase-e-harness/compare`, verbatim, final run:

```
g-peh-compare-b applied: cases_sha256 mismatch refusal removed — compare_grades now compares mismatched eval-set runs as if they were the same exam
  g-peh-compare-b-drop-sha256-refusal.sh: RED  (gate TestGPEHCompareB_RefusesMismatchedCasesSHA256 caught it, -tags 'gate'; GREEN before the mutation)
g-peh-compare-c applied: threshold mismatch refusal removed — compare_grades now compares runs graded at different thresholds as if they were the same harness
  g-peh-compare-c-drop-threshold-refusal.sh: RED  (gate TestGPEHCompareC_RefusesMismatchedThreshold caught it, -tags 'gate'; GREEN before the mutation)
g-peh-compare-d applied: case-totals mismatch refusal removed — compare_grades now compares runs that scored a different number of cases
  g-peh-compare-d-drop-totals-refusal.sh: RED  (gate TestGPEHCompareD_RefusesMismatchedTotals caught it, -tags 'gate'; GREEN before the mutation)
g-peh-compare-e1 applied: false-refused strict improvement loosened from < to <= — a tied student now counts as 'improved'
  g-peh-compare-e1-loosen-refused-comparison.sh: RED  (gate TestGPEHCompareE_VerdictQuadrants caught it, -tags 'gate'; GREEN before the mutation)
g-peh-compare-e2 applied: false-accepted half dropped from the SHIPS condition — a student that regresses false-accepted still ships as long as false-refused improved
  g-peh-compare-e2-drop-false-accepted-half.sh: RED  (gate TestGPEHCompareE_VerdictQuadrants caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Post-sweep: `git status --porcelain` clean, `sh scripts/mutants.sh --exam-residue` exits 0.

**My own errors, named, not smoothed over:**

1. Two mutant scripts (`b`, `d`) **over-applied on the first run** — `main.go`'s three refusal blocks have
   no blank line between them (only after the third, before `fmt.Printf`), so my first regex, anchored on
   `\}\n\n`, matched non-greedily all the way through to the THIRD block's trailing blank line, deleting two
   or three blocks at once instead of one. `--apply-all` caught this immediately as "over-applied" (a real
   check, not theatre) and refused to certify it. Fixed by anchoring each removal on a lookahead for the
   next block's known first line instead of assuming a blank-line separator.
2. **`g-peh-compare-e2`'s mutant (drops the false-accepted half of the verdict) came back GREEN on its
   gate the first time — vacuous.** My original six-row verdict table never actually exercised
   `refusedDown=true AND acceptedNotUp=false` (false-refused improved, false-accepted regressed) — the exact
   quadrant that mutant defeats — so dropping that check changed nothing any row could observe. Added a
   seventh row (`refused_better_accepted_worse` → INCUMBENT STANDS) to both the test table and
   `CONTRACT.md`'s frozen table; re-ran, RED. This is precisely the failure mode `gates/README.md` and
   `PROMPT-REVIEW.md` §3 warn about ("a mutant that mutated nothing and reported success... expect to be
   wrong, say so when you are") and it is recorded here rather than quietly fixed and left unmentioned.
3. A stray build artifact: the mutant scripts' compile-verification step ran a bare `go build
   ./eval/phase2/compare/`, which (with no `-o`) writes an executable named `compare` into whatever the
   current directory is — it landed at the repo root. Fixed to `go build -o /dev/null ...`; the stray binary
   was deleted before committing (never committed).

None of these three were caught by me reading my own work; the first two were caught by the mutant runner
itself doing exactly what it exists to do (`--apply-all`'s own "over-applied" check, and its GREEN-under-
mutation report). That channel worked as designed.

## §4 What is NOT yet accepted, and why

This unit is **not** fully accepted. `gates/phase-e-harness/tally/` cannot go green, and therefore cannot be
mutant-tested, until the builder lane lands the `gradelib.Tally` extraction frozen in `CONTRACT.md` §2. This
is the refactor the task itself anticipated ("that's fine, it's still builder-touchable code outside
`gates/`, but note it in your report since I (builder) would need to apply that refactor, not you"). Concrete
ask: extract `grade/main.go`'s per-case loop (lines ~136-168 as landed) into
`superconductor/eval/phase2/gradelib` with exactly the signature in `CONTRACT.md` §2 — no behavior change to
the shipped `grade_entailer` binary's JSON schema, stdout line, or exit codes, only moving the arithmetic
behind a seam. Once that lands: re-run `CGO_ENABLED=1 go test -tags gate ./gates/phase-e-harness/tally/...`
(should go green with no test changes needed — they're already written against the frozen signature), then
I owe two more mutants there (swap the false-refused/false-accepted counters; count a miss without
incrementing either bucket) before this unit is fully accepted.

## §5 Standing checks, this session

```
sh scripts/citations.sh --check   → violations=0
sh scripts/lineage.sh --check     → violations=0
go test -tags gate -run TestG09 ./gates/D0/   → ok
CGO_ENABLED=1 go build ./...      → clean
```

Two commits: `a8dbb94fe` (initial gate authoring) and `99de3bd22` (mutant-script fixes + the missing
quadrant, both found by the mutant runner itself, per §3 above).

## §6 Not done

Did not touch `docs/00`/`02`/`03`/`04`, did not write to any other unit's `gates/`, did not run the actual
Phase 2 student training.

## §7 Acceptance pass (2026-09-26, continuation — builder landed `fd7492193`)

**Independently re-verified, not trusted from the builder's report:**

- Read `eval/phase2/gradelib/gradelib.go` directly. Signature is exactly `CONTRACT.md` §2's frozen form:
  `func Tally(cases []Case, backs func(passage, claim string) bool) Result` — no label/model-identity
  parameter anywhere in the package.
- Read `eval/phase2/grade/main.go` directly. Confirmed it is now a thin wrapper: builds the real veto,
  passes `func(passage, claim string) bool { return veto.ChunkBacksClaim(ctx, passage, claim) }` as `backs`,
  copies `gradelib.Result` into the unchanged `gradeResult` JSON struct. No behavior change to the shipped
  `grade_entailer`'s schema, stdout line, or exit codes.
- `CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/phase-e-harness/tally/...` → 3/3 PASS, run myself.
- `CGO_ENABLED=1 go build ./...`, `sh scripts/citations.sh --check` (violations=0),
  `sh scripts/lineage.sh --check` (violations=0), `go test -tags gate -run TestG09 ./gates/D0/` (ok) — all
  re-run myself, all clean.

**Gate-strengthening hole found and fixed before writing the mutants, recorded per the "adding/changing a
gate at acceptance is legitimate only when the acceptance itself exposed a hole" allowance:**
`TestGPEHTallyA`'s original fixture used exactly ONE false-refused case and ONE false-accepted case. I
hand-simulated the "swap the two counters" mutant before committing to it and found this fixture is
SYMMETRIC-BLIND to a swap: both buckets read 1 either way, so the test titled "counted separately" could not
actually have caught the defect it claims to guard. Verified this by literally applying the swap by hand
against a scratch copy and running the suite — `TestGPEHTallyA` stayed green, only `TestGPEHTallyB` (whose
fixture happens to be asymmetric, 1-of-4 vs. 0-of-1) caught it. Rather than ship a mutant whose `.gate`
points at a test that only accidentally catches it, I strengthened `TestGPEHTallyA`'s fixture to 2
false-refused / 1 false-accepted (asymmetric by construction) so the test that names the property is the one
that verifies it. Re-ran against real `gradelib.Tally` after the change: still green (behavior unchanged,
only the fixture got more discriminating).

**The two owed mutants, written and run against real `eval/phase2/gradelib/gradelib.go`:**

```
$ sh scripts/mutants.sh --apply-all gates/phase-e-harness/tally
g-peh-tally-a applied: false-refused/false-accepted counters swapped — a wrongly-refused case now counts as false-accepted and vice versa
  g-peh-tally-a-swap-false-refused-false-accepted.sh: RED  (gate TestGPEHTallyA_FalseRefusedAndFalseAcceptedAreCountedSeparately caught it, -tags 'gate'; GREEN before the mutation)
g-peh-tally-b applied: false-refused/false-accepted increments removed entirely — a miss is recorded but lands in neither named bucket
  g-peh-tally-b-drop-miss-into-neither-bucket.sh: RED  (gate TestGPEHTallyA_FalseRefusedAndFalseAcceptedAreCountedSeparately caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Re-confirmed `compare/`'s 5 mutants still pass in the same session (no regression from the strengthening
above, which touched only `tally/`):

```
$ sh scripts/mutants.sh --apply-all gates/phase-e-harness/compare
[all 5: g-peh-compare-b/c/d/e1/e2 — RED, each GREEN before its mutation]
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Post-sweep: `git status --porcelain` clean (only a pre-existing, unrelated untracked
`ops/conductor/DIGEST-20260925.md` from before this session started), `sh scripts/mutants.sh --exam-residue`
exits 0. Full `CGO_ENABLED=1 go test -tags gate -v ./gates/phase-e-harness/...` re-run once more after both
sweeps: 8 compare tests + 3 tally tests, all PASS.

**Commits this continuation:** `fa1ec3cae` (tally mutants + the strengthened fixture).

**Verdict: `gates/phase-e-harness` is ACCEPTED.** Both sub-units green against real code, 7/7 recorded
mutants certified RED by the mechanical runner (not by my own reading), all standing integrity checks
violations=0. Phase 2 student training is unblocked from this gate's side.
