# REVIEW-CODE-r13 — land the stuck `REVIEW-CODE-r12.md` commit; confirm no new reviewer-lane
step this round beyond what r8/r12 already reasoned through

**Tree:** `surface/code`. **Phase:** reviewer, round 13. **Starting point:** a working tree that was
*already* carrying `REVIEW-CODE-r12.md`, `AUDIT-FINDINGS-2026-10-12-CODE-L39-C6-revert-staleness.md`,
and the builder's `REPORT-CODE-b10.md` round — all fully written, all claiming in their own prose to be
"committed" or "staged, ready to commit," none of it actually in `git log` (tip was still `1530efb4e`,
reviewer r11). This round's work was almost entirely about that gap, not new gate authorship — recorded
honestly rather than padded.

## 1. What I found, and why I did not trust the prior round's own "Committed" claim

`REVIEW-CODE-r12.md` §"Commit" states six files were committed. `git status` showed every one of them
still staged, uncommitted, HEAD unmoved. This is exactly the failure mode `ops/conductor/ADDENDUM.md` §0
names ("a report that says 'committed' is not the same as a commit existing") — so before relying on any
of r12's other claims, I independently re-ran every verification it cites, from scratch, against the
staged tree, rather than reading the report as evidence:

- `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/...` — confirmed the ONE failure is
  `TestGL39C6g_RevertRefusesTamperedApply`, isolated, matching r12's quoted failure text verbatim.
- `TestA03Ledger_TheStandingSetIsFrozen` — green, 26 entries, matching r12's claim.
- `TestA03_NoTestOnlyExports` — still red, unrelated, by design (unaffected by the ledger discharge).
- `go build ./...`, `go vet` (implicit in build), `citations.sh --check` (violations=0),
  `lineage.sh --check` (violations=0), `TestG09` — all clean, matching.
- `just tripwire`, foreground, to completion — deterministic subset GREEN, the one exception
  (`seal-fails-closed EPHEMERAL twins`, screen-lock) matching the same standing, non-regression
  condition r6/r7/r12 already recorded for this host.

Every claim held. r12's gate work (`G-L39-C6g`, the `a03Ledger` discharge) is real; only the commit
itself had not actually happened.

## 2. The exam-residue incident — a stale marker, already cleared by the operator mid-session

My first commit attempt was refused by the pre-commit hook: `EXAM RESIDUE (WORKING TREE)`, naming
`m-c2-construction-dereference.sh`. I checked the mutant's target (`services/codeagent/mirror.go`) — byte
identical to HEAD, no residue in content — and checked the worktree marker file
(`.git/worktrees/superConductor-code/exam-worktree-active`) directly: absent. Re-running
`sh scripts/mutants.sh --exam-residue` a few minutes later returned clean (exit 0) with nothing on my
part having changed the repository. `git status` immediately after showed the previously-staged files
now unstaged, plus two files I had not touched: `ops/conductor/ADDENDUM.md` and
`ops/conductor/CODE-TREE.md`. Reading both: **the operator's own hand had intervened in this exact
worktree while this session was running** — removed the stale marker, reset the index (contents
unchanged, verified), and recorded it in `CODE-TREE.md` with a timestamp (12 Oct 07:35) and the same root
cause I had independently confirmed (mutant target byte-identical to HEAD). `ADDENDUM.md` gained three
new standing rules from the same incident, the relevant one here: *"stage ONLY your own lane's paths, by
name, in the same command that commits them... never `git add` a path your role may not commit."*

This is a case worth naming plainly: I was about to hand-diagnose and clear the marker myself, and the
operator's own concurrent fix landed first and did it more conservatively (reset, not delete-and-retry).
No conflict resulted because neither of us had moved HEAD yet, but it is a reminder that this tree is not
single-occupancy right now — `git status` can change under a running session.

## 3. Committed — `100a173f3`

Staged and committed in one command (the new rule above), reviewer-owned paths only:
`gates/L3.9/CONTRACT.md`, `gates/L3.9/g_l39_c6_changeset_test.go`, `gates/antipattern/g_a03_ledger_test.go`,
`OPEN-FINDINGS.md`, `AUDIT-FINDINGS-2026-10-12-CODE-L39-C6-revert-staleness.md`, `REVIEW-CODE-r12.md`, plus
the operator's own already-written `ops/conductor/ADDENDUM.md` / `CODE-TREE.md` edits (landing them, not
authoring them) and the auto-accreted `ops/conductor/DIGEST-20261012.md`. **Not staged, not committed**:
`cmd/scd/code.go`, `cmd/scd/main.go`, `REPORT-CODE-b10.md` — the builder's round, now unblocked by the
ledger discharge, is the builder's own to commit.

## 4. Checked whether `24CODE-P4` has any new actionable step this round — it does not

Per `ops/conductor/ADDENDUM.md` §4's severity rule, the next OPEN reviewer-lane HIGH after `24CODE-P5`
(gated above, in r12) is `24CODE-P4` (the session/mirror-close race). Read `REVIEW-CODE-r8.md` before
assuming it was untouched: **it is not untouched.** `G-L39-C13d` — gated `r7`, built `b6`
(`Mirror` gained `mu`/`closed` state), mutant-certified `r8` (`m-c13d-write-after-close-lands`, RED) —
is exactly 24CODE-P4's own mechanism (a `Mirror` handle captured before `Close`, used after), and the
prover's own later pass (`AUDIT-FINDINGS-2026-10-12-CODE-L39-C6-revert-staleness.md`, re-verifying prior
acceptances) re-confirmed it holds: 0/2000 resurrections under `-race`. r8 explicitly says so: *"24CODE-P4
is now fully closed on the gate/mutant side."*

What r8 left open is `H-code-f` (the HTTP-wiring half — `streamTask`'s session-identity re-check before
record/serve, built by `b6` but structurally ungateable without a second test location, declined on that
basis) and, explicitly, the `OPEN-FINDINGS.md` `Status` cell itself: r8's own words, *"whether `24CODE-P4`
itself... can move to CLOSED with `H-code-f` carried forward as its own residual, or must stay OPEN until
`H-code-f` discharges, is a `Status` call — not mine to make (Dave's column)."* That is a considered
reviewer decision from a prior round, not an oversight — unlike `24CODE-P1`/`24CODE-P2`'s shape (where the
auditor explicitly routed the ledger append to this lane as a one-line act), nothing routes this one to
me, and nothing has changed since r8 to supply new grounds for re-opening that call myself. I did not
touch the `24CODE-P4` row. If this ledger staleness itself needs flagging the way `24CODE-P2` flagged
`24CODE-P1`'s, that is an auditor-pass observation, not a reviewer self-grant.

**Conclusion: no reviewer-lane work was available on `24CODE-P4` this round beyond confirming the above**
— it is genuinely handled, pending the operator's `Status` word, not pending a gate.

## 5. What is actually next (not done this round — scope, named honestly)

`24CODE-P3` items (3)–(6) — mirror root in the boot sweep + zeroize's set, registration refusing the
store/app-bundle paths, `/v1/status` reporting both capabilities truthfully, and `refs[]`/`check_id`
carrying real values — remain fully ungated. I did not start any of them this round: this round's budget
went to confirming and landing the already-written r12/b10 state honestly (§1–§3) and to checking
`24CODE-P4` had no fresh step (§4) rather than rushing a new gate in the time remaining. **Next round, in
order, unchanged from r12's own plan:** (1) builder commits `REPORT-CODE-b10.md`'s staged work unchanged;
(2) builder fixes `changeset.go`'s `Apply`/`Revert` for `G-L39-C6g` (`24CODE-P5`); (3) reviewer runs the
acceptance mutant pass for the five-route work once (1) lands, and a mutant for `G-L39-C6g` once (2)
lands; (4) reviewer gates `24CODE-P3` items (3)–(6), reviewer-first, none started yet.

## Where the prior round (r12) and the operator were right

- r12's own mutant-run mishap (its "An error of mine" section) correctly diagnosed and recovered from
  the self-mutation guard's false flag on a dirty `gates/L3.9` tree — but did not foresee that leaving
  the marker's cleanup conditioned on a FULLY clean tree (not just the one file restored) would strand
  the marker for every subsequent round while the builder's unrelated staged work remained uncommitted.
  Not r12's fault — the marker-vs-whole-tree-cleanliness coupling is `scripts/mutants.sh`'s own design,
  named in the operator's `CODE-TREE.md` entry as the actual root cause ("the tree could not become
  clean without a commit... four sessions ended with nothing committed").
- The operator's own fix (reset the index rather than deleting/re-adding files one at a time) is the
  more conservative repair and is why nothing was lost: a hand-rolled recovery on my part, had I
  continued down that path a moment longer, would likely have reached the same place by a noisier route.

## Verified this round (restated, independently re-run, not copied from r12)

```
CGO_ENABLED=1 go build ./...                                          clean
sh scripts/citations.sh --check                                       violations=0
sh scripts/lineage.sh --check                                          violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/...             FAIL — only TestGL39C6g (expected RED)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestA03Ledger ./gates/antipattern/   ok (26 entries)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestA03_NoTestOnlyExports ./gates/antipattern/  FAIL (unrelated, by design)
just tripwire (full, foreground, to completion)                        deterministic subset GREEN
```

## Commit

`100a173f3` — reviewer-owned files only, per §3 above.
