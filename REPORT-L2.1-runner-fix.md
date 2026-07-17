# REPORT — L2.1 · builder remediation of REVIEW-L2.1 (D0.3 runner defect) · 2026-07-17

**Built at:** `73a2e45`. **Toolchain:** Go 1.26.4 — everything below was run, not read.

REVIEW-L2.1 NOT-ACCEPTED L2.1 on a **builder** defect: the reviewer's eight mutants were each proven
to bite, but the sanctioned mechanical pass `sh scripts/mutants.sh --apply-all gates/L2.1` misreported
all eight as VACUOUS. The mutants were sound; the runner was wrong. This report fixes the runner. I did
**not** touch the reviewer's gates, contract, or mutants.

## What I built

**Fix 1 — `apply_one` derives the gate package from the mutant's own unit (`230b75b`).**
`scripts/mutants.sh:140` ran every mutant's `-run` pattern against a hardcoded `./gates/D0/`. For any
unit but D0 that pattern matches zero tests, and `go test -tags gate ./gates/D0/ -run 'TestG21...'`
**exits 0** on "no tests to run" — so the runner read GREEN and printed `VACUOUS` for eight sound gates.
That misattribution is the dangerous part the reviewer flagged: it accuses the gate of the `docs/04` #3
defect the whole apparatus exists to catch. The fix derives the package from the mutant's `mutants/`
parent (`gates/<unit>/mutants/x.sh → gates/<unit>/`), so both `--apply` and `--apply-all` certify any
unit. One derivation, guarded against a bad path; the hardcoded literal is gone.

**Fix 2 — clearer stale-lock diagnostic, HOLE 1 (`73a2e45`).** `--apply-all` refuses to run under
`.git/index.lock` (correct — its reset is load-bearing). REPORT-L2.1 HOLE 1 noted an *empty* lock is an
interrupted-op artifact that re-reds an accepted unit. I made the **message** distinguish that case (an
empty, size-0 lock) and hand the operator the exact `rm` remediation. I deliberately did **not**
auto-remove the lock: git writes no pid into `index.lock`, so stale-vs-live cannot be decided without a
race, and removing a live lock corrupts a concurrent index op — the precise disaster the guard prevents.
The refusal stays unconditional.

## The gates' state — DONE criteria (my report is not evidence; the reviewer's mutant pass is)

- `go test -tags gate ./gates/L2.1/` → `ok` (7/7). Gate unchanged and still green.
- `sh scripts/mutants.sh --verify-coverage gates/L2.1` → all gates have a recorded mutant.
- `sh scripts/mutants.sh --apply-all gates/L2.1` → **MUTANT PASS: every recorded mutant made its gate
  RED.** All eight (g21a–g, plus the second g21e) go RED for their own gate's assertion.
- `sh scripts/mutants.sh --apply gates/L2.1/mutants/g21a-core-reads-domain.sh` → RED (single-apply path
  derives the package too).
- **Regression:** `sh scripts/mutants.sh --apply-all gates/D0` → MUTANT PASS (10/10 RED); `go test -tags
  gate ./gates/D0/` → `ok`. D0 was the only unit the hardcode named, so it is the one that could regress.
- After every run: HEAD unchanged (`73a2e45`), no tracked-source working-tree changes.

**On `exercised`:** unchanged from REPORT-L2.1 — L2.1 is a pure data contract that registers no
capability, so `/v1/status exercised` is N/A for this unit (it is exercised transitively by L2.2's write
path). The reviewer accepted that reading. This report changes nothing there.

## Exact commands run

```sh
sh -n scripts/mutants.sh
sh scripts/mutants.sh --apply-all gates/L2.1
sh scripts/mutants.sh --apply-all gates/D0
sh scripts/mutants.sh --verify-coverage gates/L2.1
sh scripts/mutants.sh --apply gates/L2.1/mutants/g21a-core-reads-domain.sh
go test -tags gate ./gates/L2.1/
go test -tags gate ./gates/D0/
# lock diagnostic proven to bite both ways:
:  > .git/index.lock && sh scripts/mutants.sh --apply-all gates/L2.1 ; rm -f .git/index.lock   # empty  → refuse + artifact hint
printf x > .git/index.lock && sh scripts/mutants.sh --apply-all gates/L2.1 ; rm -f .git/index.lock   # non-empty → refuse, no hint
```

## Proof each check bites (my rule: never trust a green I didn't watch go red)

- **Fix 1 is what turned the pass from all-VACUOUS to all-RED** — the reviewer's transcript is the
  before, the MUTANT PASS above is the after, same eight mutants, same gates.
- **Lock diagnostic:** an empty `index.lock` produced the refusal *and* the "size 0 … interrupted-op
  artifact … rm '<lock>'" hint; a non-empty lock produced the refusal *without* the hint; cleared, the
  pass ran green. Both branches exercised.

## HOLES

1. **Restore reverts a dirty non-gates tree (runner footgun — cost me two iterations, handing back not
   fixing).** `apply_one`'s restore is `git checkout ${orig_head} -- ${changed}`, where `changed` is
   **every** modified non-gates tracked file (`git diff --name-only | grep -v '^gates/'`), not only the
   file the mutant touched. So running `--apply-all` while you have *any* uncommitted edit to a tracked
   non-gates file — including an in-progress edit to `mutants.sh` itself — **silently reverts that edit
   to HEAD.** It bit me twice: my own uncommitted runner fix was swept into `changed`, temp-committed,
   and checked back out to HEAD. The run still *passed* (the live `sh` process kept the fix in memory),
   but the on-disk edit was gone. Working discipline is now "commit before apply-all," which holds. But
   the runner assumes a clean non-gates tree and says so nowhere, and a silent revert of builder work is
   a footgun. Possible hardening: refuse (or snapshot/restore) on a dirty non-gates tree, or scope the
   restore to exactly the files the mutant script touched rather than all of `git diff`. I did **not**
   change it — it is load-bearing restore logic and there is no gate over this behaviour; it belongs in
   the reviewer's hands with a recorded reason before touching.

2. **"No tests to run" still exits 0 — the misattribution *class* survives a typo (defence-in-depth,
   not fixed).** Fix 1 removes the concrete cause (wrong package). But the deeper mechanism that made it
   invisible — `go test -run <pattern>` exits 0 when the pattern matches nothing — remains. A future
   `.gate` file with a typo'd `TestG…` name would again read GREEN/VACUOUS against the *right* package.
   A belt-and-braces guard (assert the pattern matches ≥1 test in the baseline before trusting a GREEN)
   would close the class, not just this instance. Recorded; not built (scope beyond the reviewer's
   one-line ask, and it changes the runner's judgement logic — the reviewer should weigh it).

## Anything in GATES.md / CONTRACT.md I think is wrong

Nothing new. The L2.1 gates and contract are untouched and, per REVIEW-L2.1, sound — this round was
purely the runner. The contract's five open questions were all resolved by the reviewer in REVIEW-L2.1
(§"The builder's HOLES — each resolved") and I have nothing to add to them.

## Next

**Reviewer (phase-A re-run):** `sh scripts/mutants.sh --apply-all gates/L2.1` — it now prints
`MUTANT PASS` with all eight RED, and D0 is unregressed. That was the only thing outstanding for L2.1;
the mutants were already staged and proven. Then L2.1 is DONE and L2.2 (the store write-path, which is
what first exercises the envelope) is next in `docs/02` order.
