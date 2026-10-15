# Full mutant sweep of `gates/code-eval` — PASS

- **Commit swept:** `c3402ec772e7138f47286c6f1e4fd5785d712764`
- **Command:** `sh scripts/mutants.sh --apply-live gates/code-eval`, foreground of a detached shell, run to its end
- **Started / ended:** 2026-10-15 20:55:45 / 2026-10-15 20:57:25 (BST); `exit=0`
- **Run by:** the operator's session hand, with the conductor loop halted by `ops/conductor/STOP`
  so that no lane was booting a fixture or committing while it ran.
- **Why not by the reviewer lane:** a headless session cannot outlive its final message, and a
  sweep can outlast one tool call. See `ops/conductor/ADDENDUM.md` §0.
- **Result:** 14 mutants RED; verdict line below is the tool's own.

The reviewer lane cites this file for acceptance of any mutant present at the commit above, and
records that acceptance itself. This file accepts nothing on its own.

## Verbatim output

```
  g-ceval-a-bound-model-copied.sh: RED  (gate TestCeval_a_MismatchedModelRefuses$ caught it, -tags 'gate'; GREEN before the mutation)
  g-ceval-a-compare-self.sh: RED  (gate TestCeval_a_MismatchedModelRefuses$ caught it, -tags 'gate'; GREEN before the mutation)
  g-ceval-a-lever-reintroduced.sh: RED  (gate TestCeval_a_control_CodeevalLeverAbsent$ caught it, -tags 'gate'; GREEN before the mutation)
  g-ceval-a-skip-comparison.sh: RED  (gate TestCeval_a_MismatchedModelRefuses$ caught it, -tags 'gate'; GREEN before the mutation)
  g-ceval-b-discrimination-inverted.sh: RED  (gate TestCeval_b_RealTaskSetSelfchecksClean$ caught it, -tags 'gate'; GREEN before the mutation)
  g-ceval-b-violation-swallowed.sh: RED  (gate TestCeval_b_control_BrokenCheckIsReported$ caught it, -tags 'gate'; GREEN before the mutation)
  g-ceval-c-loop-detection-disabled.sh: RED  (gate TestCeval_c_EvalstressHitsStepCapAndLoop$ caught it, -tags 'gate'; GREEN before the mutation)
  g-ceval-c-stepcap-mapped-to-error.sh: RED  (gate TestCeval_c_EvalstressHitsStepCapAndLoop$ caught it, -tags 'gate'; GREEN before the mutation)
  g-ceval-c-toolcalls-zeroed.sh: RED  (gate TestCeval_c_DefaultScriptedCompletion$ caught it, -tags 'gate'; GREEN before the mutation)
  g-ceval-d-prepworkspace-copies-task-root.sh: RED  (gate TestCeval_d_dynamic_PrepWorkspaceCopiesOnlyWorkspace$ caught it, -tags 'gate'; GREEN before the mutation)
  g-ceval-d-reference-leaks-into-fixture.sh: RED  (gate TestCeval_d_static_RealTaskSetIsClean$ caught it, -tags 'gate'; GREEN before the mutation)
  g-ceval-f-skip-reset.sh: RED  (gate TestGCevalF_TimedOutTaskResetsBeforeTheNextOne$ caught it, -tags 'gate'; GREEN before the mutation)
  g-ceval-g-close-only-if-session-id.sh: RED  (gate TestGCevalG_ErroredTaskIsClosedBeforeTheNextWorkspacePOST$ caught it, -tags 'gate'; GREEN before the mutation)
  g-ceval-i-one-shot-query.sh: RED  (gate TestGCevalI_PollsUntilServingAndModelMatchWithinBudget|TestGCevalI_NeverServingFailsAfterBudgetHavingPolledMultipleTimes|TestGCevalI_ServingTrueWrongModelNeverCountsAsMatched caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```
