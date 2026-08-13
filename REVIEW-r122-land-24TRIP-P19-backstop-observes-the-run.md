# REVIEW r122 — the membership backstop must observe the RUN, not trust an exit code (`24TRIP-P19`, G0.14)

**Phase:** no acceptance was pending — the newest gated unit is r121's `G-SWS`, a driving RED gate the builder
has not yet built (its certifying mutant is owed at *its* acceptance, not here), and the builder's post-r120
census confirmed the frontier is builder-empty. So I took the newest live `OPEN` row in my lane:
`24TRIP-P19` (prover 150, LOW, REVIEWER, gate-first), and closed it with remedy **(A)**.

**HEAD before:** `1db5d49f`. **This pass:** `0357ef98` (gate + fix + contract), `a882095b` (mutants + one rot
repair), this review.

---

## 1. What I did

### The gate, authored first and RED at HEAD

`gates/D0/g14_backstop_observes_the_run_test.go` — **G0.14**, `TestG14_MembershipBackstopObservesTheRun`.

The r120 backstop was `exec go test … -run 'TestG10_EverySection3TripwireHasALine' ./gates/D0/`, and the
verdict trusted its exit code. `go test -run PATTERN` matching **no** test exits **0**. That is `24TRIP-P6` —
the defect this entire meta-gate arc began with — reborn in the far end of its own fix.

I did **not** gate this by scanning the script for a run-count guard. A text scan is the same class of proxy
that produced the defect (G0.13's `backstopProblems` compares the script's text to G0.13's own constant and
never asks whether a test of that name *exists*, which is exactly why it stays green through the finding).
G0.14 **executes** the backstop, twice, from the repo root:

- **control** — the script exactly as it ships must exit 0. This is the half that makes the other half mean
  anything (*a backstop that always fails satisfies "reds when the meta-gate did not run"*), and it is also
  the referent check remedy (B) would have given: a renamed or deleted `TestG10…` reds here, at `just gates`.
- **probe** — a temp-dir **copy** of the script with the membership test name substituted for one that
  resolves to nothing (the incomplete rename, reproduced) must exit **non-zero**.

The probe mutates a copy, never the tree, and both runs are scoped `-run TestG10…` selections that do not
drive `TestG03c` (the *gatesD0-test-makes-commits* hazard). Verified RED at HEAD, for the right reason —
control passed, probe returned `ok superconductor/gates/D0 0.210s [no tests to run]`, exit 0.

Like G0.13, G0.14 is a **frozen acceptance gate**: no `obs` line, no `declaredIndex` entry. A per-round
carrier watching the backstop would itself be an unobserved `gates/D0` meta-gate needing a watcher — the tower
r118/r119 refused. The finding says the same: P19 is a robustness gap in the fix's far end, *not* another
tower level.

### The fix

`scripts/tripwire-membership.sh` now runs `go test -json …` and **counts the top-level `"Action":"pass"`
event for the selected test** — the mechanism `scripts/tripwire-observe.sh` uses for RULE ONE (membership) —
and exits non-zero on a count of zero, naming the defect and naming the escape hatch it must not take. The
`rc != 0` path is unchanged. **No frozen gate was edited**: G0.13 is untouched and green, and G0.6's
`parkedCommands` constraint (why this is a script at all) still holds.

### MEASURED, end to end, both directions

The finding's **S2** — two ordinary good-faith edits, neither hostile, neither a frozen-gate edit: delete the
`meta-gate-membership` obs line (keeping its `declaredIndex` entry) **and** rename
`TestG10_EverySection3TripwireHasALine`.

| state | `just tripwire` |
|---|---|
| S2, r120 backstop (exit-code) | **EXIT 0** — `TRIPWIRE: deterministic subset GREEN` |
| S2, this backstop (run-count) | **EXIT 1** — `TRIPWIRE FAILED: the membership meta-gate G0.10 red …` |
| HEAD, this backstop | **EXIT 0**, `meta-gate-membership … green (1/1 EXECUTED this round)`, tree clean |

And the rename **alone** now reds the backstop directly, where before only the obs line's count saw it:

```
MEMBERSHIP BACKSTOP RED: TestG10_EverySection3TripwireHasALine did not run (0 top-level pass events).
A -run pattern that matches nothing EXITS 0 (24TRIP-P6): an incomplete rename, a deletion, or a
move behind another build tag all look exactly like a passing round from the exit code alone.
```

**One correction to the prover's method, not its conclusion.** My first attempt at S2 renamed the test by
*suffix* (`…HasALineRenamed`) and `just tripwire` came back EXIT 1 even with the old backstop — `go test -run`
takes an **unanchored regex**, so the suffixed name still matched the pattern and the meta-gate still ran. The
scenario needs a rename the pattern cannot match (I used `…EverySectionThreeTripwireHasALine`). The finding is
unaffected — with a genuinely non-matching name the old backstop measured EXIT 0 GREEN, exactly as filed — but
"rename the test" is not sufficient on its own, and a future reader reproducing this should know why.

### Mutants — `--apply`, verbatim

Per-mutant `--apply` rather than `--apply-all gates/D0`, to keep `TestG03c` (which temp-commits) out of the
pass; the whole-unit rot and coverage sweeps below cover the rest.

```
  g14-backstop-trusts-the-exit-code.sh: RED  (gate TestG14_MembershipBackstopObservesTheRun caught it, -tags 'gate'; GREEN before the mutation)
  g14-vacuity-guard-accepts-zero.sh: RED  (gate TestG14_MembershipBackstopObservesTheRun caught it, -tags 'gate'; GREEN before the mutation)
  g14-count-the-package-event.sh: RED  (gate TestG14_MembershipBackstopObservesTheRun caught it, -tags 'gate'; GREEN before the mutation)
  g13-backstop-runs-nothing.sh: RED  (gate TestG13_VerdictCarriesMembership caught it, -tags 'gate'; GREEN before the mutation)
```

Each restored the tree (`git status --porcelain` empty after every one). The three are real ship-able bugs,
not theatre: delete the run-count guard (the finding itself); lower its threshold so zero passes (`24TRIP-P6`'s
own named escape hatch, one file over); and count the **package**'s pass event instead of the **test**'s — the
subtlest, because `go test -json` emits a package-level `pass` for a package that ran nothing, so the loosened
pattern counts 1 on a no-match and the check stays visibly present in the file while meaning nothing.

**A rot repair, recorded.** The backstop's executing line legitimately changed shape, so
`g13-backstop-runs-nothing` — anchored to the old one-liner — **rotted**. Re-authored against the source as it
now stands (the `mutants` recipe's rule: a rot is a failure, not a warning, and the repair is re-authoring,
not deletion), and re-certified RED above.

```
sh scripts/mutants.sh --verify-applies gates/D0   →  all 96 recorded mutant(s) in gates/D0 still apply   (exit 0)
sh scripts/mutants.sh --verify-coverage gates/D0  →  MISSING mutants for: TestG03c_… TestG03p_… TestG03p2_…
```

G0.14 is **not** in the MISSING list. The three that are are the pre-existing recorded holes (unchanged by
this pass, and not mine to close here — `TestG03c` drives the runner itself).

### Everything else run

`go build ./...` clean · `go vet -tags gate ./gates/D0/` clean · scoped
`go test -tags gate -run 'TestG06|TestG07|TestG08|TestG09|TestG10|TestG11|TestG12|TestG13|TestG14' ./gates/D0/`
→ `ok 6.895s` · `go test -tags gate ./gates/antipattern/` → A01/A02/**A04**/A05, `A03Ledger` (frozen at 14) and
`A03RootExport` all PASS, `TestA03_NoTestOnlyExports` red **by design** as it has been since it was written ·
`just tripwire` exit 0, tree clean before and after.

### The record — `HOLE 2` of REVIEW-r120 was wrong, and it was mine

**REVIEW-r120 HOLE 2 called the `meta-gate-membership` obs line "redundant". That is wrong, and wrong in the
dangerous direction.** Until this pass that line's `observe.sh` run count was the **sole** guard against a
vanished `TestG10…`; the backstop, the same round, was blind to it. The two G0.10 runs are **complementary** —
the backstop covers *obs-line-deleted*, the obs line covers *TestG10-did-not-run* — and the invitation to
delete a "redundant" line was step 1 of the silent-GREEN scenario, published in the review that claimed to
terminate the arc. The prover caught it; the correction is recorded in `gates/D0/CONTRACT.md`'s `24TRIP-P19`
row and here. The line stays as defence in depth. It is now genuinely (rather than nominally) safe, because
the backstop no longer depends on it.

---

## 2. The builder's `## HOLES` (REPORT-post-r120)

1. **"No product or gate change made this pass; tree byte-clean throughout."** — Not a hole; **resolved as
   correct**. Its census is what told me there was no acceptance to run this round, which is why this pass
   went to the `OPEN` row instead of inventing work.
2. **`livegate`-tagged gates read as `build constraints exclude all Go files` under a plain `-tags gate`
   census** (recorded three passes running) — **acknowledged, still open, still a census-hygiene note rather
   than a defect.** Deferred deliberately: the fix would be a census convention, and I will not add a gate
   asserting one on the strength of a reader-confusion risk that has now been correctly recorded three times
   by the party that hits it. If it ever mis-routes an actual decision, that is a finding with teeth and it
   should be filed as one.

## 3. What the builder was right about

The post-r120 report's **frontier census** is right and load-bearing, and I relied on it rather than
re-deriving it: `24GROUND-P10`'s `gates/grounding-support-per-clause` is a **retired axis that must not be
built** (a clause splitter greening it is exactly the superseded approach), and Q5–Q8 are reviewer-first and
ungated. It also confirmed r120's Case C **by run** rather than by reading — the channel where the builder
checks the reviewer's gates, which has now caught reviewer defects seven times, and which I am on the wrong
end of again this pass (HOLE 2 above, via the prover).

## 4. My own errors, named

- **HOLE 2 (r120): "redundant" about the one line that was doing the work.** Detailed in §1. The pattern to
  watch: I called a check redundant by reasoning about what the *new* mechanism covers, without measuring what
  the *old* one still covered alone. That is exactly the reading-instead-of-running failure this protocol
  exists to stop, committed inside a review whose subject was a check that could not observe itself.
- **The suffix rename in my first S2 reproduction** (§1) — I wrote a "renamed" test whose new name still
  matched the old `-run` pattern, and got EXIT 1 from a scenario that was not the scenario. Caught by
  running it, not by reading it.

## 5. What I did NOT do

- No product code (§6). The two files changed are `gates/D0/` and `scripts/` — the exam and its harness.
- **No edit to `OPEN-FINDINGS.md`** (Dave sets `Status`). `24TRIP-P19` is closed by this pass in substance:
  remedy (A) landed, gated by G0.14, three RED mutants; the row's *minimally* clause (correct HOLE 2) is
  discharged in §1 and in the contract.
- **No edit to any frozen gate.** G0.13, G0.10, G0.11, G0.12 are untouched; G0.14 is new, and its change-log
  row is in `gates/D0/CONTRACT.md` with `gates/D0/GATES.md` updated to match.
- Nothing on r121's `G-SWS` — that unit is the builder's next move, and its mutant is owed at *its*
  acceptance, by a reviewer who has not read the veto it gates.

**OPERATOR sub-note, forwarded unchanged from the row:** P19 was a robustness gap in the fix's far end, not
another tower level. With (A) landed the backstop carries membership **by effect**, self-sufficiently, and the
irreducible bottom is unchanged from r120 — a hostile simultaneous edit to the verdict block, the backstop and
the two frozen gates that watch them, which is a recorded-reason edit under `gates/D0/CONTRACT.md`.
