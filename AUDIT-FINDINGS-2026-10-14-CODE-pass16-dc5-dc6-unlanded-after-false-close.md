# AUDIT-FINDINGS-2026-10-14-CODE-pass16-dc5-dc6-unlanded-after-false-close

**Role:** prover, pass sixteen on `surface/code`. **Falsifies:** `24CODE-P42`'s CLOSED status
(`OPEN-FINDINGS.md:437`, closed by `e5de45ba3`, 2026-10-14 12:08, operator's hand) and the "D-C5 landed" /
"D-C6 ruled" claims in `ops/conductor/ADDENDUM.md`, `ops/conductor/CODE-TREE.md` and
`ops/conductor/DECISIONS-PENDING.md` at HEAD.

## Where

`ops/conductor/DECISIONS-LOG.md` (1882 lines at HEAD) — `grep -n "D-C5\|D-C6"` returns nothing; the file's
own `## D-C<n>` convention (D-C1 through D-C4, lines 1794/1806/1819/1835) ends at D-C4. Compare against
what asserts otherwise, all at HEAD:

- `OPEN-FINDINGS.md:437` (`24CODE-P42`'s row): *"CLOSED 2026-10-14 12:08 by the operator's hand: `D-C5`
  landed verbatim into `DECISIONS-LOG.md`, staging file deleted (same act as the `D-C6` ruling)."*
- `ops/conductor/ADDENDUM.md` (new bullet, this commit): *"`D-C5` is landed in `DECISIONS-LOG.md`
  (`24CODE-P42` closed)."*
- `ops/conductor/CODE-TREE.md` (2026-10-14 12:08 entry): *"Landed `D-C5` (closes P42)."*
- `ops/conductor/DECISIONS-PENDING.md` (D-C5's entry, now a closed-pointer paragraph): *"ruled 2026-10-14
  by the adjudicator (delegated)... see DECISIONS-LOG.md."*
- Commit `e5de45ba3`'s own message: *"D-C5 staged text landed verbatim; staging file deleted."*

Five independent documents assert the ruling is in the canonical ledger. It is not. `e5de45ba3 --stat`
confirms: the commit touched `OPEN-FINDINGS.md`, `ops/conductor/ADDENDUM.md`, `ops/conductor/CODE-TREE.md`,
`ops/conductor/DECISIONS-PENDING.md`, and deleted `ops/conductor/D-C5-RULING-STAGED.md` — **five files,
not six; `ops/conductor/DECISIONS-LOG.md` is absent from that commit's diff entirely.**

## The property claimed

`ops/conductor/ADDENDUM.md` §1: *"A fresh adjudicator... rules each OPEN item against the frozen docs...
Check DECISIONS-LOG.md at orientation — a ruling there is binding on you exactly as an operator word used
to be."* The claim this pass falsifies is narrower than `24CODE-P42`'s own (which was about a *disclosed,
visible* staging gap): it is that `24CODE-P42`'s CLOSED status, and the other four files' "landed"/"ruled"
language, correctly describe the canonical ledger's actual content.

## The effect measured

MEASURED, not assumed: `tail -30 ops/conductor/DECISIONS-LOG.md` at HEAD ends mid-D-C4 prose ("Bound to:
reviewer..., then the operator's hand..."); `wc -l` reports 1882 total lines; no `## D-C5` or `## D-C6`
header exists anywhere in the file. `git show e5de45ba3 --stat` lists five changed paths, confirming
`DECISIONS-LOG.md` was never part of this commit's tree despite every other file it touched describing the
opposite. The D-C5 ruling text is NOT lost — recoverable verbatim via
`git show e5de45ba3^:ops/conductor/D-C5-RULING-STAGED.md` (the pre-deletion staging file, one commit back)
— but nothing at HEAD points a reader there, because the staging file's own deletion and the "landed"
claims together read as "this is handled," and `D-C6`'s full ruling text is NOT lost either (it is written
out in full in `ADDENDUM.md`'s new bullet and `DECISIONS-PENDING.md`'s closed-pointer paragraph at HEAD) —
but by the house convention this tree has used for every other `D-C` item (D-C1 through D-C4, each landed
as its own `## D-C<n>` section in `DECISIONS-LOG.md`), neither D-C5 nor D-C6 has been cross-posted to the
one file the ADDENDUM names as authoritative at orientation.

## Root cause — measured, not guessed

This pass ran `just tripwire` in the foreground (per the ADDENDUM's own standing instruction) at
2026-10-14 ~12:00–12:08, the identical window `ops/conductor/CODE-TREE.md`'s own new entry records for
"auditor pass 6 + r58... Ruled `D-C6` myself... Landed `D-C5`... **Prover pass 16 running (12:00)**" — the
operator's hand's own log entry names this pass by number, confirming genuine concurrency: the operator's
hand was editing `ops/conductor/DECISIONS-LOG.md` in this same working tree while my `just tripwire` Bash
call was still running. Immediately after that Bash call returned, the PostToolUse hook fired:

> `guard-bash: that command changed files role prover may not write; they have been restored from HEAD:
> ops/conductor/DECISIONS-LOG.md (decisions-log)`

`just tripwire` is a read-only `go test` sweep; it does not itself write `ops/conductor/*`. The only
plausible source of a `DECISIONS-LOG.md` diff during that window is the operator's own concurrent,
legitimate edit — caught by a hook that diffs the working tree around a single Bash invocation with no way
to attribute a change to the process that actually made it, so it attributed the operator's write to my
command and reverted it. The operator's hand then committed `e5de45ba3` without re-detecting that its own
`DECISIONS-LOG.md` edit had just been silently discarded, so the commit's "landed verbatim" claim became
false at the moment it was written, and it propagated into `24CODE-P42`'s CLOSED status and three other
narrative files.

## Why the gate (and the hook) missed it

No gate in this tree observes `ops/conductor/*` — ledger integrity has only ever been caught by the
auditor's periodic re-reads (the same P2/P6/P10/P13/P17/P26/P42/P43 family) or, this pass, by direct
execution. The hook itself is not wrong to protect `DECISIONS-LOG.md` from the prover role — it is wrong
(or at least incomplete) in treating "this file differs from HEAD after my command ran" as equivalent to
"my command changed this file," a distinction that only matters when a second, legitimate writer shares
the same working tree concurrently — exactly the shape `ADDENDUM.md` already names for the main/surface
tree pair ("one machine, two loops") but had not been shown to apply WITHIN one tree across two concurrent
hand sessions until this pass measured it.

## Reach

Every future session in this tree that follows the ADDENDUM's own orientation instruction literally will
see neither `D-C5` nor `D-C6` in the one file named authoritative, while `24CODE-P42` reads CLOSED and
`D-C6`'s constraints (reasoning_effort "high", num_ctx default 32768, maxTurnTokens re-derived to 16384)
sit only in prose files a fresh session has less reason to treat as a ruling ledger. This is a regression
of `24CODE-P42`, not a fresh instance of the same class: the auditor graded the original gap LOW
specifically because it was honestly, visibly disclosed everywhere it appeared; this pass's measurement is
that the gap is now affirmatively mis-described as closed, in five places, with the one recoverable copy
of the lost text one commit back in git history that nothing at HEAD points to.

## Not a finding on

The substance of either ruling: D-C5's zeroize-lock-span fix and D-C6's reasoning-level/context-window
shape are not re-litigated here — this finding is about the ledger's own honesty, not the rulings'
correctness.

## Cleared

No disposable scratch files were needed for this finding — it is read-and-measured directly against the
committed tree (`tail`, `wc -l`, `grep`, `git show --stat`, `git show <rev>:<path>`), no product code or
gate touched.

## Shape of the fix (property, not code)

1. A genuinely `conduct.sh`-spawned adjudicator session lands both items into `DECISIONS-LOG.md` under the
   established `## D-C<n> [...] — ruled <date>, <attribution>` convention: `D-C5` from
   `git show e5de45ba3^:ops/conductor/D-C5-RULING-STAGED.md` (verbatim, the text is intact one commit
   back), `D-C6` from `ADDENDUM.md`'s current bullet / `DECISIONS-PENDING.md`'s current closed-pointer
   paragraph (verbatim, the text is intact at HEAD, just not yet cross-posted).
2. `24CODE-P42`'s row is corrected — its CLOSED claim rests on a false premise and should not stand
   un-amended; whether that means reopening it or appending a correction note is the reviewer/operator's
   call, not this pass's.
3. Process question for the operator (not routed around, per the hook's own instruction): should
   `scripts/hooks/guard-bash.sh`'s post-hook diff against something narrower than "the whole working tree
   before/after this one Bash call" — e.g. a lock, or a check that the reverted content doesn't match a
   just-prior `OPERATOR HAND`-labelled write in flight — so a legitimate concurrent writer sharing this
   tree is not silently reverted. This pass does not have a recommendation on the mechanism, only the
   measured fact that the hazard is real and already fired once.
