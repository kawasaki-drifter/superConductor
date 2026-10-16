# REVIEW r351 — accept `24GROUND-P66` (impersonal-branch referent-aware fix), re-anchor rotted mutants

## Phase

ACCEPTANCE (§2 case A): `gates/grounding-absence-cap`'s `G-ABSCAP-n/o/p/q` and `gates/grounding-absence-
scope`'s `G-ABSSCO-n/o` were green at HEAD (`a6744b890`) with `mutants/` owing new rows per the builder's
own report (`REPORT-24GROUND-P66-builder.md`). Mutant pass, now run.

## What I found before writing anything new

Reading the builder's fix (`impersonalClauseAssertsSelfSilence`, `cmd/scd/attribute.go:369-399`) against
the EXISTING mutants in both units, three per unit — `G-ABSCAP-g/-h/-i` and `G-ABSSCO-g/-h/-i` — target a
line that no longer exists: `if claimHasSelfReference {`. The builder's refactor replaced that inline
guard with a call site, `if impersonalClauseAssertsSelfSilence(clause, claimHasSelfReference) {`, to make
room for the new referent-aware branch. All six mutants' own `grep -c` precondition (`expected exactly
one ... found ${n}`) would have failed with `found 0` and refused to apply — ROT, the same class
`24CODE-P29`/`24CODE-P39`/`24STAGE-P5` already name in this repo, caught here before `--apply-all` ran
rather than after.

This is NOT the builder's fault — `CONTRACT.md` §4 freezes no mechanism, and the refactor is a legitimate,
additive-in-intent change to the function's own internals; nothing in either CONTRACT asked the builder to
preserve a mutant's own anchor text. It is exactly the gap `--verify-applies` exists to catch, and I am
catching it at the pass that would otherwise have silently certified nothing for six already-accepted
rows.

## What I did

**Re-anchored, not re-authored** (same discipline amendment #4's `G-ABSCAP-j` re-point used, `CONTRACT.md`
§6 amendment #4's own change-log entry): all six mutants (`g-abscap-g/h/i`, `g-absco-g/h/i`) now mutate the
call site's second argument — `impersonalClauseAssertsSelfSilence(clause, claimHasSelfReference)` →
`impersonalClauseAssertsSelfSilence(clause, clauseHasSelfReference(clause))` — reverting the claim-wide
self-reference lookup back to a clause-scoped one, the identical INTENT the original mutants had. Verified
by hand before running the sweep that this reproduces (g)/(h)/(i)'s own defect (their governed object is
always empty, so the function falls through unconditionally to its second argument) and does NOT touch
(n)-(q) (their governed object is non-empty, so the return path never reads that argument at all) — traced
through `impersonalGovernedObject` for each fixture's own text, not assumed.

**Authored the owed mutant for the amendment's own new rows**: `g-abscap-n-drop-impersonal-referent.sh`
(gate: the four-way alternation `TestGABSCAPn|o|p|q`) and `g-absco-n-drop-impersonal-referent.sh` (gate:
`TestGABSSCOn|o`), both reverting `impersonalClauseAssertsSelfSilence`'s own `return
clauseHasSelfReference(obj)` line to `return claimHasSelfReference` — the referent check amendment #6
introduces, dropped back to the claim-wide, referent-blind test it replaces. One product-code target,
shared across both units exactly as `G-ABSCAP-g`/`G-ABSSCO-g` already share one.

## Mutant pass — verbatim

```
sh scripts/mutants.sh --apply-all gates/grounding-absence-cap
```
```
g-abscap-a-drop-passive-marker.sh: RED
g-abscap-b-drop-barenegation.sh: RED
g-abscap-c-drop-existential.sh: RED
g-abscap-d-drop-selfreference.sh: RED
g-abscap-e-drop-citationwithheld-wire.sh: RED
g-abscap-f-collapse-clause-split.sh: RED
g-abscap-g-revert-impersonal-clause-scope.sh: RED
g-abscap-h-revert-impersonal-clause-scope.sh: RED
g-abscap-i-revert-impersonal-clause-scope.sh: RED
g-abscap-j-collapse-both-guards.sh: RED
g-abscap-k-collapse-subject-scope.sh: RED
g-abscap-n-drop-impersonal-referent.sh: RED
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

```
sh scripts/mutants.sh --apply-all gates/grounding-absence-scope
```
```
g-absco-a-drop-these-determiner.sh: RED
g-absco-b-drop-source-qualifier.sh: RED
g-absco-c-drop-supplied-qualifier.sh: RED
g-absco-d-drop-selfreference.sh: RED
g-absco-e-drop-citationwithheld-wire.sh: RED
g-absco-f-collapse-clause-split.sh: RED
g-absco-g-revert-impersonal-clause-scope.sh: RED
g-absco-h-revert-impersonal-clause-scope.sh: RED
g-absco-i-revert-impersonal-clause-scope.sh: RED
g-absco-j-collapse-both-guards.sh: RED
g-absco-k-collapse-subject-scope.sh: RED
g-absco-n-drop-impersonal-referent.sh: RED
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Every mutant in both units — the eleven pre-existing (six re-anchored, five untouched) plus the one new
one each — is RED under its mutation and GREEN before it. `git status --porcelain` clean after the sweep.

Sibling regression, all green:
```
go test -tags gate -p 1 -parallel 1 \
  ./gates/grounding-frame-clause-boundary/... ./gates/grounding-frame-precision/... \
  ./gates/grounding-frame-class/... ./gates/grounding-frame-position/... \
  ./gates/grounding-frame-punctuation/... ./gates/grounding-fronted-redundancy/... \
  ./gates/grounding-coordinated-disjunct/... ./gates/grounding-projection/... \
  ./gates/verb-injection/... ./gates/verbs-substance/...
```
all `ok`.

Integrity: `CGO_ENABLED=1 go build ./...` clean; `sh scripts/citations.sh --check` → `violations=0`;
`sh scripts/lineage.sh --check` → `violations=0`; `TestG09` → `ok`; `just tripwire` → deterministic subset
GREEN.

Commits: `f52d9b6aa` (mutant files, committed before the sweep per the exam's own self-mutation guard).

## The builder's HOLES

The builder named one residual, explicitly not gated: a FRONTED or SEMICOLON-SEPARATED self-reference
clause on the impersonal branch (the direct mirror of (g)/(h)/(i), on an impersonal rather than active-
transitive absence verb). The builder's own prediction — that `impersonalGovernedObject`'s extraction is
delimiter-blind, so this should already work correctly — is plausible from reading the mechanism (it only
looks at what follows the verb within the SAME clause, regardless of what precedes or how clauses are
split), but I am not certifying it on a reading either. Deferred, not gated this round: a seventh
amendment (`G-ABSCAP-r`/`G-ABSSCO-p`, say) would measure it. Recording here rather than inventing a gate
for an untested case.

## Anything the builder was right about

The mechanism choice — mirroring `activeTransitiveSubject`'s existing clause-governed-object pattern
rather than adding a sixth punctuation/word-anchored patch — is exactly right, and it is why the re-anchor
above was a clean one-argument change rather than a rewrite: the new code's shape made isolating "the
referent check" from "the fallback to claim-wide" mechanical.

## My own error, named

I did not run `--verify-applies` before diagnosing the rot — I found it by reading the fix against the old
mutants' own `grep` targets, which happened to be fast here but is exactly the manual process
`--verify-applies` exists to replace with a mechanical one. Should have run
`sh scripts/mutants.sh --verify-applies gates/grounding-absence-cap gates/grounding-absence-scope` first;
got the right answer, by the slower route.

## Disposition

`gates/grounding-absence-cap` (amendment #6) and `gates/grounding-absence-scope` (amendment #6) both
ACCEPTED. `OPEN-FINDINGS.md` `24GROUND-P66` row updated accordingly (append-only, per that file's own
discipline).
