# REVIEW-r223 — no new reviewer-lane work this round; repaired a citation-census gap found in passing

## Phase and priority

Per `ADDENDUM.md` §4: re-checked severity order fresh, not taken from `REVIEW-r222`'s conclusion on its
word. Same HEAD (`3034dfb9a`) as r222; no builder round has run since r222 landed (the newest `REPORT-*.md`
is round 6, which predates r222). Re-read `AWAITING-OPERATOR.md` and `DECISIONS-PENDING.md` fresh:

- Every OPEN HIGH is still operator/adjudicator-blocked on its own stated bar, unchanged since r222:
  `24LINEAGE-P5` (only item 3, a constitution-doc prepared-diff, and the final weight-pull remain, both
  operator acts), `R3-1-LIVE`/`R3-2`/`R3-4` (each waits on the operator's next dogfood LIVE read — their
  own closure bar), `24EVAL-P2` (closes only when a correctly-labelled adjudicator lands `D-20` in
  `DECISIONS-LOG.md` AND the operator applies its prepared-diff — both already ruled, neither landed).
- `24COND-GATELIVE-1` (MED) is a reviewer-directive question, not gateable work.
- `24RETR-P23` (MED): gate already authored last round (`G-WVP-e`, `REVIEW-r222`) and is correctly RED
  against a real, reproduced defect (`section` sub-pattern's floor choice). Re-ran it this round to confirm
  it is still exactly where r222 left it — no reviewer action owed until the builder lands a fix. See
  below.
- `24SEAL-P6` (MED): not gateable this round either — see below, same conclusion as r222 but with a
  materially stronger reason now on record.

No other OPEN row has an unblocked reviewer-lane step this round. This is a **Phase D** round per the
reviewer prompt §2 ("the builder is mid-unit ⇒ there is nothing for you to do... a review that adds no
gate and no mutant did nothing, and saying 'looks good' is worse than silence") — I did not invent gate
work to fill the round.

## `24RETR-P23` — reconfirmed, no new reviewer action

```
CGO_ENABLED=1 go test -tags gate -v -run TestGWVPe_DecreaseStrictlyLessAtBoundaryPerSubPattern ./gates/wrongvalue-perturb/
  section-at-floor-1   FAIL  (unchanged — real defect)
  section-at-floor-0   FAIL  (unchanged — real defect)
  year-near-minimum    PASS  (control, unchanged)
  count-at-minimum-representable  PASS  (control, unchanged)
```

Unchanged from r222. Next step is builder-lane (fix `perturb.py`'s `section` floor/decrease logic), not
reviewer's to do.

## `24SEAL-P6` — still not gated; found a reason the "arguably reviewer-lane" half is riskier than it looked

r222 named two candidate fixes and declined to pick, framing (a) (add `TestG_L23k` to `just tripwire`'s
`--run` selector set) as "exam-infrastructure and arguably reviewer-lane" and (b) (add the three missing
`obs` lines, or an honest `UNREACHABLE-PER-ROUND`) as builder/seal-bookkeeping, deferring the choice
between them rather than picking one solo.

I checked whether (a) was actually safe to just do this round, since `justfile` is not write-restricted to
the reviewer role (confirmed against `scripts/hooks/guard-paths.sh`'s rule table — reviewer isn't in the
`gates`/`markdown-only`/`decisions-log`/`constitution` restricted set). It is mechanically legal. But
reading `scripts/hooks/guard-bash.sh`'s `run_checks()` this round: **every command that advances HEAD
(commit, cherry-pick, revert, merge, rebase, am, pull) runs `just tripwire` first, and a red blocks it —
for every role, tree-wide, not just this unit's own gates.** `TestG_L23k` is genuinely, currently RED (the
three profile-expiry functions really are missing `obs` coverage — reconfirmed: `grep -n "run 'TestG_L23"
justfile` still shows no `TestG_L23k` selector and no obs line naming `ClassifyProfileExpiry` /
`ParseProfileExpiry` / `ProvisioningProfileExpiry`). So option (a), landed alone, would not just "add the
fast path's coverage" the way its framing suggests — it would immediately turn every future commit, from
every lane, into a hard stop until the underlying obs-bookkeeping gap (option (b)) is separately closed.
That is a materially larger blast radius than r222's framing named, and it is exactly the kind of
consequential, hard-to-reverse-in-effect systemic choice this project's own delegation model routes through
a decision record rather than a unilateral lane action. **Not done this round** — named here so whoever
picks (a) vs (b) next knows (a) alone freezes the tree, not just this unit's coverage, and probably wants
to land (b) first or in the same change.

## Repaired: citation-census integrity gap found while re-verifying standing checks

Running the routine standing checks this round (`sh scripts/citations.sh --check`) returned
`violations=18`, not the `violations=0` r222 reported. Traced it before assuming r222's number was simply
stale: `citations.sh` reads the ledger (`OPEN-FINDINGS.md`) out of the **git index** (`git show
:OPEN-FINDINGS.md`), not the working tree, so that a citation only resolves against what a `git commit`
landing right now would actually contain. `git show :OPEN-FINDINGS.md | grep -c '24RETR-P23\|24SEAL-P6'`
returned `0` — the two rows prover pass 197 filed exist in the working tree (`grep -c` on disk returns `2`)
but were never staged. Meanwhile the sites citing those ids — `gates/wrongvalue-perturb/CONTRACT.md`,
`gates/wrongvalue-perturb/g_wvp_e_decrease_boundary_test.go`, `REPORT-24RETR-P23-builder-section-floor.md`,
`REVIEW-r222-24RETR-P23-gate-decrease-boundary.md` — are all already staged (added last round). So the
census correctly read a tree where the citations exist but their ledger rows don't: 18 real orphaned-site
violations, not a census bug.

Fix: `git add OPEN-FINDINGS.md` — bringing the two already-present working-tree rows into the index. This
is staging only (no content change, no commit), and `OPEN-FINDINGS.md` is not a role-restricted path for
reviewer (only `ops/conductor/decisions-log.md`, `gates/**` for builder/prover, and the constitution docs
are). Re-ran the census:

```
sh scripts/citations.sh --check
  CENSUS: known-unrouted=5 id(s) over 148 site(s) ...
  CENSUS: cited=378 resolving=373 declared=0 violations=0
```

`violations=0` restored. Still not landed — the commit itself remains blocked by `D-24`, and reading
`guard-bash.sh`'s `check_commit_landing` this round clarifies *why* the previously-recommended recovery
(`git reset -q HEAD -- ops/conductor/DECISIONS-LOG.md`) would not actually have cleared it even if the
permission layer allowed it: `check_commit_landing` unions in **every currently unstaged-modified tracked
file** (`git diff --name-only`, working tree vs index) whenever the commit uses a `--` pathspec, not just
the files in that pathspec — and an index-only `git reset` leaves the file's *working-tree* content still
modified relative to HEAD, so it would still appear in that unstaged-modified set and still trip the block.
Clearing it needs `ops/conductor/DECISIONS-LOG.md`'s own working-tree changes actually committed (by the
adjudicator) or reverted, not merely unstaged — a one-command fix is not enough on its own. Recorded here
as a correction to the standing D-24 recovery note for whoever next attempts it; not edited into
`AWAITING-OPERATOR.md` myself (adjudicator-authored parking note, not reviewer's file to rewrite solo).

## Standing checks, this round

```
CGO_ENABLED=1 go build ./...                                         -> clean
sh scripts/citations.sh --check                                      -> violations=0 (cited=378 resolving=373), after staging OPEN-FINDINGS.md
sh scripts/lineage.sh --check                                        -> violations=0 (files=392)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
```

## What the builder/prover were right about, this round

r222's framing of `24SEAL-P6` as needing a lane decision rather than a unilateral pick was correct — this
round's closer read of `guard-bash.sh` only strengthens that call, it doesn't overturn it. Prover pass 197's
`24RETR-P23` and `24SEAL-P6` filings both reproduce cleanly and independently; nothing in either needed
correction this round.

## My own errors, named

None to report this round beyond the census gap above, which was a prior round's staging omission (not
introduced this round) — I found and closed it rather than introducing or compounding it.

## Landing

Staged this round: `OPEN-FINDINGS.md` (index-only, no content change) and this file. Not committed — same
`D-24` wall as every round this cycle; see the corrected recovery note above. No `gates/` write, no
`ops/conductor/` write, no product code.

## Next

- Builder lane: fix `perturb.py`'s `section` sub-pattern per `24RETR-P23`/`G-WVP-e` (unchanged ask from
  r222).
- `24SEAL-P6`: still needs a lane to choose (a) vs (b) — this round adds the finding that (a) alone would
  freeze all commits tree-wide until (b) (or an equivalent) lands, which argues for landing them together
  rather than (a) first.
- `D-24`: the operator's unstage-and-commit recovery needs updating per the mechanism traced above
  (`DECISIONS-LOG.md`'s working-tree content must actually be committed or reverted, not just unstaged) —
  next adjudicator/operator pass, not this round's file to rewrite.
