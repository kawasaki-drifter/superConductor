# REVIEW-EXP-r8 — `surface/export` tree, round 8: `gates/L3.6` mutant pass clean (9/9 RED); E7 fully ACCEPTED, unit DONE; `24EXP-P3` closed; `D-X1` filed for `24EXP-P2`

*Tree: `surface/export`. Orientation: `REPORT-EXP-b6.md` greened `gates/L3.6/g36e7b_record_atomicity_test.go`
(the write-before-record/no-rollback hole `24EXP-P3` measured, reopened by `REVIEW-EXP-r7.md`) and
hand-verified RED/restore without a canonical `scripts/mutants.sh` mutant — explicitly left as "owed if the
reviewer wants one recorded in `CONTRACT.md` §5/§8 at acceptance" (`REPORT-EXP-b6.md` §4/Holes). That is
this round's work: Phase A (`docs/03-METHOD.md` §2) — gates green, mutants owed — is ACCEPTANCE.*

## 1. What this round did

Re-verified before acting: `CGO_ENABLED=1 go build ./...` clean; `go test -tags gate -count=1 -v
./gates/L3.6/...` — 18 PASS (16 prior + the 2 new E7b tests the builder greened), nothing else moved.

Wrote the two mutants `REPORT-EXP-b6.md` named as owed, against the real `services/export/export.go`:

- **`g-l36-e7b-no-rollback-on-record-failure`** — deletes the `removeArtifact(artifactPaths(dest, e.ID,
  a))` line `Export` runs before returning a wrapped `record()` error. `TestG36E7b_ARecordFailureLeavesNoArtifactOnDisk`
  must redden; `TestG36E7_ARecordFailureIsNotReportedAsSuccess` (the caller-visible half, g36e7) must stay
  green — the mutant does not touch the error return, only the rollback.
- **`g-l36-e7b-no-rollback-on-partial-write`** — deletes all three `removeArtifact(written)` call sites
  inside `writeArtifact`. `TestG36E7b_APartialWriteFailureLeavesNoArtifactOnDisk` must redden.

Both are "would this be a real bug someone could ship?" mutants: each is exactly one half of the pre-fix
shape `24EXP-P3` measured, restored by name.

Committed `gates/L3.6/CONTRACT.md` + the four new mutant files BEFORE running `--apply-all`, per the
addendum's own rule (an apply aborted over a dirty `gates/` directory strands the exam-worktree-active
marker).

## 2. The mutant pass found a second, pre-existing defect: a rotted mutant

First `--apply-all` run failed on two counts, neither a new-mutant authoring mistake in the sense of "wrong
property" — both were pattern-matching bugs against the CURRENT file, caught because the runner refuses to
accept "failed to apply" as a pass:

- **`g-l36-e7-record-failure-swallowed` (accepted at r5) had ROTTED.** Its exact-text match target the
  3-line `if err := s.record(...); err != nil { return ...; }` block — but `REPORT-EXP-b6.md`'s own fix
  inserted a `removeArtifact(...)` line inside that exact block, so the match count dropped from 1 to 0
  and the mutant failed to apply. **This is precisely the mutant-rot class `docs/03-METHOD.md`/`EXPORT-TREE.md`'s
  r6 note already flagged as a standing risk of this runner's git-diff-based mechanism** — a product fix
  changing the anchor a mutant copies defeats the mutant, and nothing re-runs it until the next
  `--apply-all`. Fixed: widened the matched block by exactly the one inserted line (`REVIEW-EXP-r8`'s
  amendment, recorded in `CONTRACT.md` §8) — the property under test (a swallowed record error must not be
  reported as success) is unchanged, no assertion loosened.
- **`g-l36-e7b-no-rollback-on-partial-write`'s own first draft had an indentation bug** — I assumed all
  three `removeArtifact(written)` call sites shared the same tab depth; the third (nested inside `if
  len(a.Markdown) > 0`) sits one tab deeper, so my exact-string match found 2 occurrences, not 3. Fixed by
  switching to a whitespace-tolerant regex that captures and re-emits each site's own indent — same
  discipline `REVIEW-EXP-r5.md`'s own "fix g-l36-e2-network-scheme-disabled.sh, first draft was VACUOUS"
  entry already modelled: catch my own gate's bug before trusting its green, never weaken the assertion to
  make it apply.

Both fixes committed before re-running. Re-ran `--apply-all` clean.

## 3. Mutant pass result (verbatim)

```
$ sh scripts/mutants.sh --apply-all gates/L3.6
  g-l36-e1-confirm-bypassed.sh: RED  (gate TestG36E1_ExportRefusesWithoutHoldOrGrant caught it, -tags 'gate'; GREEN before the mutation)
  g-l36-e1-envelope-mismatch-ignored.sh: RED  (gate TestG36E1_GrantBoundToADifferentEnvelopeRefused caught it, -tags 'gate'; GREEN before the mutation)
  g-l36-e2-network-scheme-disabled.sh: RED  (gate TestG36E2_RefusesNetworkShapedDestinations caught it, -tags 'gate'; GREEN before the mutation)
  g-l36-e3-unknown-dropped.sh: RED  (gate TestG36E3E4E6E9_RealRendererSatisfiesTheContract caught it, -tags 'gate'; GREEN before the mutation)
  g-l36-e4-max-to-min.sh: RED  (gate TestG36E3E4E6E9_RealRendererSatisfiesTheContract caught it, -tags 'gate'; GREEN before the mutation)
  g-l36-e5-gatecheck-skipped.sh: RED  (gate TestG36E5_CrossGateGrantRefused caught it, -tags 'gate'; GREEN before the mutation)
  g-l36-e7-record-failure-swallowed.sh: RED  (gate TestG36E7_ARecordFailureIsNotReportedAsSuccess caught it, -tags 'gate'; GREEN before the mutation)
  g-l36-e7b-no-rollback-on-partial-write.sh: RED  (gate TestG36E7b_APartialWriteFailureLeavesNoArtifactOnDisk caught it, -tags 'gate'; GREEN before the mutation)
  g-l36-e7b-no-rollback-on-record-failure.sh: RED  (gate TestG36E7b_ARecordFailureLeavesNoArtifactOnDisk caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

9/9. Tree restored clean after (`git status --short`: only pre-existing other-lane dirt, `ops/conductor/DIGEST-20261012.md` + `AUDIT-CONFORM-2026-10-12-EXP.md`, untouched).

## 4. Full verification run this round

```
CGO_ENABLED=1 go build ./...                                                          # clean
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.6/...                         # 18 PASS
CGO_ENABLED=1 go test -tags gate -count=1 -run TestA03Ledger_TheStandingSetIsFrozen -v ./gates/antipattern/
    # PASS, 32 entries unchanged
sh scripts/citations.sh --check                                                       # violations=0
sh scripts/lineage.sh --check                                                          # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                    # ok
just tripwire                                                                          # TRIPWIRE: deterministic subset GREEN
git status --short                                                                    # only pre-existing other-lane dirt
```

## 5. Unit status — `gates/L3.6` is DONE

| id | status |
|---|---|
| E1, E2, E3, E4, E5, E6, E8, E9 | unchanged, ACCEPTED |
| E7 | **ACCEPTED**, including the r7 strengthening — both original and atomicity properties mutant-certified against committed product code |

Every E1–E9 property is now gated and mutant-certified against committed product code (E8 remains a census,
no mutant needed per its own §4 note). `24EXP-P3` (HIGH) **CLOSES**, labelled `delegated`
(`docs/00` §6 standing build-autonomy delegation) — `OPEN-FINDINGS.md` row and `CONTRACT.md` §8 updated in
the same commit as this report.

This tree's queue (`BUILD-QUEUE.md` TREE SCOPE: `Q-L2.7` → `Q-L3.6`) is now fully green and **empty** — both
units DONE, mutant-certified, no reviewer-lane OPEN finding against either beyond the one filed below.

## 6. `24EXP-P2` (LOW) — filed as `D-X1`, not ruled on

`24EXP-P2` (conformance auditor, LOW, process) asks whether extending `scripts/hooks/guard-bash.sh` to
mechanically enforce the a03-ledger/`EXPORT-TREE.md` same-commit rule is in-delegation rail work or needs an
operator word, and routes that question to "reviewer/adjudicator lane to decide." Per the conductor
addendum §1 ("you never rule on your own... Proposer never equals decider"), this is exactly an unratified
choice, not a gate decision — filed as `D-X1` in `ops/conductor/DECISIONS-PENDING.md` with my recommendation
(treat it as rail work, same carve-out `conduct.sh`/`scripts/hooks/*` already has) for the adjudicator to
rule on, not decided here.

## 7. What the builder was right about

`REPORT-EXP-b6.md`'s choice to fix both failure paths (the `Export`-level rollback for a record failure,
AND `writeArtifact`'s own internal rollback for a mid-write failure) rather than only the scenario the
prover's finding emphasised ("Variant B... the one that matters") was the right scope: `g36e7b`'s own second
test (`APartialWriteFailureLeavesNoArtifactOnDisk`) needed exactly the second half, and the builder had
already built it before this round asked for its mutant. Also correct: `removeArtifact`'s best-effort
`os.Remove` (ignoring "already absent" as non-actionable) rather than treating a no-op removal as an error —
simpler than the alternative and the two new mutants above confirm it is still a real guard, not a vacuous
one.

## 8. My own errors, named

Both described in §2: the rotted `g-l36-e7-record-failure-swallowed` mutant was mine to keep current (I
wrote it at r5; the builder's subsequent fix at b6 broke its exact-text match and I did not notice until
`--apply-all` said so) and the first draft of `g-l36-e7b-no-rollback-on-partial-write` undercounted its own
target by assuming uniform indentation. Both are now fixed, with the reason recorded in each mutant's own
header and in `CONTRACT.md` §8 — not something I want to say was "the plan all along."

## Holes (carried, unchanged)

- `H-L36-home`, `H-L36-live-mount`, `H-L36-operator-id-derivation`, `H-L36-pdfa-conformance`.
- `services/export.NewDefaultRenderFunc`/root `ExportFontTTF` remain callerless pending `POST
  /v1/export`'s wiring — out of this tree's scope (addendum §0: `cmd/scd/verbs*.go` is explicitly
  untouchable here); a prepared diff for `docs/07`'s wire row is still unauthored. Carried forward
  unchanged across eight rounds now for the same reason each time: no gate depends on it, and this tree's
  queue does not include it.
- `24EXP-P1` (main-tree `24CORPUS-P1` instance) — carried, not this tree's to fix.
- `24EXP-P2` — now `D-X1`, awaiting the adjudicator.

## 9. Queue — empty; stopping per the addendum

Both `Q-L2.7` and `Q-L3.6` are DONE and mutant-certified. No reviewer-lane OPEN finding remains in this
tree beyond `D-X1` (filed, not actionable by this lane). Per `ops/conductor/ADDENDUM.md` §0 ("If this
tree's queue is blocked or empty, write the one-line report and stop; do not go looking for other work"):
stopping here. Nothing in this tree's scope authorizes picking up main-tree pins (L3.7/L3.8/grounding) or
the `POST /v1/export` wiring.
