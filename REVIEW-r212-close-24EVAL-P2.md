# REVIEW r212 — close `24EVAL-P2` (delegated), P21/shell pins still idle

## What this round is

Not a gate, not an acceptance. `D-20` was ruled (option 3, `92678d2d5`/`f24f56dbf`) since `REVIEW-r211`:
the EV2 overclaim `24EVAL-P2` found (`gates/eval-runner`'s "grades only a COMMITTED test set... making
the `24CONF-P21` self-verification breach mechanically impossible") is corrected in the reviewer-owned
files, not defended. This round independently re-verifies that correction against the tree — not the
ruling's own account of itself — and closes the finding.

## Independent re-verification (not asserted from the ruling commit's message)

- `gates/eval-runner/CONTRACT.md` §3: read directly. States the narrower true claim ("bars same-pass
  uncommitted grading; does not prove actor/session independence") with a dated §11 change-log row
  citing `D-20`/`24EVAL-P2`.
- `docs/design/eval-runner.md`: read directly. Matching correction present (lines 28/32/34).
- `sh scripts/mutants.sh --apply-all gates/eval-runner` — re-run in full this session, foreground:
  9/9 recorded mutants (EV0–EV8) made their gate RED. Confirms the commit's own "no test/gate behaviour
  changed" claim rather than trusting it.
- `sh scripts/citations.sh --check` → `violations=0`. `sh scripts/lineage.sh --check` → `violations=0`.
- `ops/conductor/prepared-diffs/D-20-docs00-eval-runner-ev2-correction.md`: present, complete, correctly
  scoped (constitution-doc half only; reviewer-owned half explicitly NOT gated on its landing).

## Action

Closed `24EVAL-P2` in `OPEN-FINDINGS.md` (delegated, reviewer lane, `docs/00` §6 2026-07-28 — see that
file's own rules section on `Status` delegation). Residual named in the closure, not blocking it:
`docs/00-PRODUCT.md` §6's live row is still the pre-correction text until the operator applies the staged
diff (constitution doc, mechanically denied to every conductor role); a bounded commit-age-gap predicate
is optional follow-on, not required. Line count unchanged (347); `citations.sh` still clean after the
edit.

## Other reviewer-lane work this round: none found

- **P21 pin:** unchanged since r211. Step 1 (runner) done, step 2 (D-18 re-derivation) done, step 3 (the
  120-control instrument) still blocked on `HOLE-1` — the operator go/no-go for a ~78-minute live pipeline
  run with the sandbox disabled (`TODO-24RETR-P21-builder.md`), a physical/live operator act, not a
  reviewer or builder action. No new operator word found in `ops/conductor/AWAITING-OPERATOR.md` or
  `ops/conductor/DECISIONS-LOG.md` since r211's check.
- **Shell pin fallback (`ADDENDUM.md` §4: "only when P21 is at its own idle point"):** P21 is at its own
  idle point (nothing reviewer-actionable remains today), so checked the three named items:
  - `R3-1-LIVE` (HIGH): gate reopened and accepted at r200 (`G-WALR-c`). Row's own bar for closure is an
    operator LIVE dogfood re-read post-fix, not recorded yet — no reviewer/builder work owed.
  - `R3-4` (HIGH): prepared-diff already staged (`ops/conductor/prepared-diffs/R3-4-docs07-library-chunk-order.md`);
    checked `docs/07-APP-API.md` for `loc_start` — not present, so the diff has not been applied yet.
    Reviewer's next step (author the reader-assembly gate) is explicitly gated on that landing.
  - `24COND-GATELIVE-1` (MED): a standing-practice question ("whether this becomes a standing line in
    §4 of the reviewer prompt... is not this session's call to ratify alone") — no concrete gate work
    is owed by this row today; it already names its own scope limit.
  Both HIGHs in the shell pin are genuinely operator-blocked through no missing reviewer sub-step; the
  one MED is a ratification question, not gate work. Per the work-selection rule, nothing lower-severity
  was substituted in their place.

## Builder's HOLES: none new this round (no builder round ran between r211 and this one)
