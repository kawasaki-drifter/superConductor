# REVIEW r216 — close `24EVAL-P2` and `24CONF-P23`: both of D-20's own closure conditions are met, and were already met when the prior round said otherwise

## Lane and phase

Reviewer, under the standing P21 pin (`ops/conductor/ADDENDUM.md` §4). Picked up from `58979025d`
(REVIEW-r215): the P21 pin's own next actionable step (HOLE-1, the `corpus-p19-copy.db` rebuild) is
builder-lane and blocked on an unanswered operator sandbox-disable go/no-go — nothing new for the reviewer
on P21 itself this round. Per §2 case D I looked for other reviewer-lane work rather than inventing P21
work that doesn't exist; `24EVAL-P2` (HIGH, reopened `r213`) is directly about the P21 pin's own eval-runner
tooling and was left dangling by the immediately-prior adjudicator round, so working it does not violate
"P21 first" — it *is* P21-adjacent work, and it was the only actionable item.

## What I found

`6f2376d21` (this session's own predecessor round, "ADJUDICATOR: land D-20 ... + rule D-21") landed D-20
verbatim in `DECISIONS-LOG.md` and updated `24EVAL-P2`'s and `24CONF-P23`'s rows to say condition (a)
(D-20 landed) was now satisfied but condition (b) (the operator applying the `docs/00-PRODUCT.md`
prepared-diff) "remains outstanding" / "is unaffected and still outstanding."

**That claim was already false when it was written, not merely soon overtaken.** I checked, not trusted:

```
git merge-base --is-ancestor b8753e7a2 6f2376d21 && echo yes
yes
git log --format='%h %ad %s' --date=iso -1 b8753e7a2   # 2026-09-23 11:45:11 +0100
git log --format='%h %ad %s' --date=iso -1 6f2376d21   # 2026-09-23 12:23:19 +0100
```

`b8753e7a2` — "docs/00 §6: apply D-20 prepared-diff … (operator-pen)" — was committed 38 minutes *before*
`6f2376d21`, and is a direct ancestor of it. The operator had already applied the diff by the time the
adjudicator round wrote "line 139 is unedited at this commit." This is not a hypothetical — I read
`docs/00-PRODUCT.md` at HEAD directly:

- No occurrence of "mechanically impossible" anywhere in the file (`grep -n` clean).
- Line 139 (the 2026-09-23 eval-runner row) reads the corrected narrower claim verbatim, matching the
  prepared-diff's wording exactly.
- Line 140 carries the appended dated explanatory row the prepared-diff specified, in place, immediately
  after it.
- `git log --oneline -- docs/00-PRODUCT.md` confirms `b8753e7a2` is the commit that made this edit, labelled
  "operator-pen" (the constitution-doc pen the delegation reserves to the operator, `docs/00` §6 / ADDENDUM
  §2).

So both of D-20's own stated closure binds — (a) landed in `DECISIONS-LOG.md`, verified at line 96, full
text, by a session `guard-paths.sh` itself round-tripped as `adjudicator` (D-21's own check); (b) the
operator applying the prepared-diff, verified above — are met, and have been met since 11:45 this morning.
Neither prior round (`r215`, nor `6f2376d21` itself) re-checked the tree before asserting (b) was open.

## What I did

- Independently re-ran the unit's own mutant pass rather than relying on `r213`'s prior "9/9 RED" or the
  CONTRACT's own claim that the prose-only §3 correction changed no gate behaviour:
  `sh scripts/mutants.sh --apply-all gates/eval-runner` → **9/9 RED**, unchanged.
- Closed `24EVAL-P2` (`delegated`, reviewer lane) — appended the correction above plus the independent
  re-verification, in place in its own Status cell, not overwriting the prior (wrong) update — the record
  keeps its own history, per this file's append discipline.
- Closed `24CONF-P23` (`delegated`, reviewer lane) on the same grounds — its routed remedy named exactly
  these two conditions; both are met, so the routing this finding exists to track is complete.
- `sh scripts/citations.sh --check` → `violations=0`.
- `sh scripts/lineage.sh --check` → `violations=0` (391 files, 10 json-bindings, evidence-zone bindings=2).
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`.
- `wc -l OPEN-FINDINGS.md`: 353 → 368 (both rows grew via append; no row deleted or rewritten).

## What the prior round got right, and what it got wrong

`6f2376d21` got the *hard* part right — it actually landed D-20 correctly this time (`D-21`'s own
diagnosis of the Agent-tool-subagent role-propagation gap was correct, and this session's own
`guard-paths.sh classify` round-trip, described in `D-21`'s text, is real verification, not assertion). It
got the *easy* part wrong — it asserted a file's content without reading the file at HEAD in that same
round, when the ground truth was one `grep` away. This is the same lesson `docs/03`/this charter keeps
re-teaching in different clothes: a claim about tree state is only as good as the check that produced it,
and "I ruled X three commits ago" is not the same fact as "X is true right now, in this file, unread."

## Next, per the pin

No change to the P21 pin's own next step: `HOLE-1` (the `corpus-p19-copy.db` rebuild) is still builder-lane,
still blocked on the operator's unanswered sandbox-disable go/no-go in `AWAITING-OPERATOR.md`. This round's
work was orthogonal to that — it closed out tooling-integrity debt on the eval runner the pin's own steps
rely on, not a substitute for it. No new `gates/` unit authored or accepted this round; `24EVAL-P1` stays
frozen and green.
