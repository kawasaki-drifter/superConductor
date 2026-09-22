# REVIEW r198 — correct `H-L57-2`'s stale ledger row, accept `24DISP-P2` (`gates/ask-dispatch`, 21-row census)

**HEAD at start:** `edbc7c58a` (`AUDIT-CONFORM-2026-09-22B`, tenth conformance pass). Pinned unit per
`ops/conductor/ADDENDUM.md` §4: `H-L57-1` is blocked on the operator applying `D-15`'s prepared diff;
`R3-1`/`R3-2` are blocked on the operator's next dogfood observation; `L5.7-R2` is builder-lane (SwiftUI
ROUND 2). The only actionable pinned reviewer-lane item this round was `H-L57-2`'s own row — the audit
pass found it stale.

## 1. `H-L57-2` — ledger correction, not build work

`24CONF-P20` (this pass's own predecessor audit) measured, by re-running `git show 0ebfd646f --
OPEN-FINDINGS.md`, that the row's `Status: OPEN` cell (line 325) was never written back when
`gates/ask-dispatch` was reviewer-accepted at `REVIEW-r188` (5/5 mutants RED) — the acceptance commit's
diff to `OPEN-FINDINGS.md` is empty. Five subsequent reviewer/builder rounds (`REVIEW-r193`, `r195`,
`r196`, the pin-exhaustion builder note) each correctly cross-referenced the acceptance in their own prose
without correcting the row itself.

Per `24CONF-P20`'s own routing recommendation, corrected the row's `Status` cell to
`CLOSED (delegated) 2026-09-22`, citing `f37a3b7f9` (dispatcher landed) and `0ebfd646f`/`REVIEW-r188`
(acceptance), with a one-line note on why the correction was needed. No other text in the row changed.
`OPEN-FINDINGS.md` line count unchanged (337, no reflow) — verified `wc -l` before/after.

**Aside caught mid-edit:** my first backup copy of `OPEN-FINDINGS.md` (a precaution before editing, since
`/tmp` is blocked on this box) landed under `ops/conductor/.scratch/`, inside the tree `citations.sh`
walks — it duplicated two synthetic fixture ids that two existing rows (`24LEDGER-P4`, `24CONF-P11`) name
in their own prose as test/example tokens, not as findings with rows of their own; those mentions resolve
cleanly inside the real ledger file but, copied into a second file, read as fresh unrouted citations and
tripped `TestG09` red. Deleted the scratch copy; G0.9 green again. No product/ledger content was at risk
(the backup was read-only reference), but worth naming since it is exactly the kind of self-inflicted red
`24LEDGER-P4` already catalogued once (a reviewer's own prose re-triggering the citation-routing trap it
was describing) and the runner is right to catch.

## 2. `24DISP-P2` acceptance — `gates/ask-dispatch` `G-DISP-f`, 21-row census

`REPORT-24DISP-P2-ask-dispatch-builder.md` (landed `81a1912c0`) reported `G-DISP-f` green at the widened
21-row census: `rangeContextWords`/`hasArithmeticHyphen` now disambiguate a spaced hyphen range
("pages 12 - 13") from subtraction by governing word; `hasArithmeticVerb` now excludes a
possessive-prefixed or node-suffixed `calculate`/`compute` occurrence ("Node 7's compute usage", "compute
node 7") from the digit-proximity rule. `CONTRACT.md` §3 named the acceptance step owed: re-run
`census-narrowing-regresses` and `overfit-to-the-fifteen` against the widened census, plus at least one new
mutant per residual cause.

**Both `24DISP-P1`-era mutants had rotted.** The builder's fix restructured `calculationSignal` from one
package-level `var` block into seven distinct declarations (`calculationSignal`, `hyphenRangeSignal`,
`rangeContextWords`, `hasArithmeticHyphen`, `calcVerbSignal`, `digitAnywhere`, `hasArithmeticVerb`) — the
old mutants' exact-match `BEFORE` blocks no longer occur anywhere in `cmd/scd/verbs.go` (confirmed:
`count=0` before repair). Repaired both against the current shape, same semantics as originally authored:

- **`g-disp-f-census-narrowing-regresses.sh`** — now reverts the WHOLE calculation-detection subsystem
  (all seven declarations, lines 333–397) to the naive pre-P1 baseline: one regex, bare digit-adjacency
  hyphen, unrestricted `\b(calculate|compute)\b`.
- **`g-disp-f-overfit-to-the-fifteen.sh`** — same revert, plus the literal `overfitFifteen` table —
  **unchanged, still only the ORIGINAL 15 fixture strings**, deliberately not extended to the 6
  `24DISP-P2` added, per `CONTRACT.md`'s own prediction that this mutant should now redden precisely
  because it does not cover them.

Before running, verified each repaired `BEFORE` block occurs exactly once in `cmd/scd/verbs.go`
(`python3`, exact substring count — not eyeballed) to rule out a transcription error masquerading as a
correct repair.

**Two new mutants, one per residual cause** (`CONTRACT.md` §3: "at minimum one... targeting whichever of
the two residual causes... the fix addresses structurally" — wrote one for each, since the fix addressed
both structurally and a single blunt revert would not distinguish which):

- **`g-disp-f-hyphen-range-context-emptied.sh`** — empties `rangeContextWords`, so every spaced hyphen
  range reads as subtraction again. A real, shippable bug shape: a config/data swap or bad merge that
  drops the exclusion list's contents while leaving the lookup call intact.
- **`g-disp-f-node-possessive-exclusion-removed.sh`** — drops the two `continue` guards in
  `hasArithmeticVerb` (possessive-suffix, node-prefix), falling straight to digit-proximity for every
  `calculate`/`compute` occurrence. Same shape: an over-eager cleanup or a wrong merge-conflict resolution
  deleting the guards.

**Commit-before-`--apply-all` note:** the first sweep attempt flagged all nine mutants `SELF-MUTATION` —
my own edits to `g-disp-f-census-narrowing-regresses.sh`/`g-disp-f-overfit-to-the-fifteen.sh` were sitting
uncommitted inside `gates/ask-dispatch` alongside each temp-committed product mutation, and the runner
(correctly) cannot tell a reviewer's own in-flight gate edit from a mutant's side effect. Committed the
ledger fix and the mutant work as two separate commits, then re-ran clean.

`sh scripts/mutants.sh --apply-all gates/ask-dispatch`, foreground, to completion:

```
g-disp-a-b-stuck-on-answer: RED
g-disp-a-bait-leaks-through-the-new-door: RED
g-disp-d-kind-not-stamped: RED
g-disp-e-compute-door-touched: RED
g-disp-e-report-door-touched: RED
g-disp-f-census-narrowing-regresses: RED
g-disp-f-hyphen-range-context-emptied: RED
g-disp-f-node-possessive-exclusion-removed: RED
g-disp-f-overfit-to-the-fifteen: RED
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**9/9 RED.** Notably `overfit-to-the-fifteen` — VACUOUS at the 15-row census in `REVIEW-r196` — turned RED
this time, exactly as `CONTRACT.md` §4's widening row predicted: its table still only names the original
15 strings, so it now fails on `24DISP-P2`'s 6 added rows by construction. That VACUOUS result from r196 is
now closed, not by strengthening the mutant, but by the census having grown past what it covers — the
fix `CONTRACT.md` §2 recommended in the first place.

Tree clean before and after (`git status --short` — only pre-existing driver bookkeeping
`ops/conductor/DIGEST-20260922.md`/`.driver.lock/`, neither mine).

**`gates/ask-dispatch` (`G-DISP-a` through `f`, 21-row census) is ACCEPTED.** `CONTRACT.md` §3/§4 updated
with this round's record. `OPEN-FINDINGS.md` `24DISP-P2` closed (delegated) on that basis — the row also
notes the CONTRACT's own permanent mechanism-blind limit (§2) is unaffected: a future disjoint census could
still find a 22nd misrouting shape, and that is not this row's gap to close.

## 3. Where the builder was right

`REPORT-24DISP-P2-ask-dispatch-builder.md` flagged, unprompted, that `REVIEW-r197`'s commit message claimed
to leave "the builder's uncommitted fix... untouched" while its own diff actually included the 79-line
`cmd/scd/verbs.go` change — a commit-message/diff discrepancy the builder could have silently absorbed
(the fix itself was correct) but chose to hand back explicitly instead. Verified: `git show 81a1912c0 --
cmd/scd/verbs.go` does show the fix landed in that commit. Not this round's to resolve (the fix is correct
and already live; rewriting commit history is not a reviewer act), but recorded so the channel stays
honoured, and named here for whoever next touches that history.

## 4. Errors of mine, named

- Left a full backup copy of `OPEN-FINDINGS.md` under `ops/conductor/.scratch/` (a workaround for `/tmp`
  being blocked) before realizing `citations.sh` walks that path too and would flag its stale PROSPECTIVE
  citations as unrouted. Caught before committing anything, but it cost a G0.9 red I had to explain to
  myself before finding the cause.
- First `--apply-all` run on the mutants hit `SELF-MUTATION` because I ran it before committing my own
  mutant-file edits — same sequencing lesson `REVIEW-r196` already recorded once (commit gate-dir changes
  before running the sweep), reproduced by me not re-reading it carefully enough beforehand.
- One heredoc-delimiter typo while hand-assembling `g-disp-f-overfit-to-the-fifteen.sh` (closed a
  `tmp_classify_after` heredoc with the wrong marker, `BEFORE_EOF` instead of `AFTER_EOF`) — caught by
  inspection before any run, not by the runner.

## 5. Verification

```
wc -l OPEN-FINDINGS.md                                                # 337 before and after
sh scripts/citations.sh --check                                       # violations=0 (cited=366 resolving=361)
sh scripts/lineage.sh --check                                         # violations=0, files=388
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     # ok
sh scripts/mutants.sh --apply-all gates/ask-dispatch                  # 9/9 RED, MUTANT PASS
CGO_ENABLED=1 go build ./...                                          # clean
git status --short                                                    # clean (driver bookkeeping only)
```
