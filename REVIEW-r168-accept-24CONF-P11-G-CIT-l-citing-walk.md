# REVIEW r168 — ACCEPT `G-CIT-l` (`24CONF-P11` direction A), work-selection note on `24LINEAGE-P5` and the newest audit's ledger-hygiene finding

Reviewer pass, delegated (`docs/00` §6, `ops/conductor/ADDENDUM.md`). Phase-A acceptance: the newest gate
(`G-CIT-l`, `gates/citation-routing/CONTRACT.md` §4/§5 item 10) was green with an empty `mutants/` slot for
that arm — the builder greened the fix (`91af1fa79`) since the last reviewer round (r167), and the CONTRACT
itself already recorded the mutant as owed. That is squarely acceptance work, not new gate authoring.

## 1. Work selection (`ADDENDUM` §4)

Read `OPEN-FINDINGS.md` end-to-end for OPEN REVIEWER-lane rows before picking work, per the severity-first
rule. Candidates, in severity order:

- `24LINEAGE-P5` (HIGH) — re-read the row's own 2026-09-20 amendment: items (3) and (5), the reviewer's own
  sub-steps, are **already done** (prepared diff staged, `G-LIN-i`/§9 gated and accepted at r166/r167).
  Items (1)/(2)/(4) are named explicitly as builder/operator work. **No actionable reviewer-lane remainder
  today** — not drift, the row itself says so.
- `24CONF-P11` (MED direction A / HIGH direction B) — direction A's fix (`G-CIT-l`) is gated and green,
  acceptance owed. **This is the highest-severity actionable REVIEWER-lane item with real work available
  this pass.** Taken.
- `24LINEAGE-P4`, `24LINEAGE-P6` — both MED, both still open, both lower priority than the above by the
  stated rule (a MED's next round never outranks a HIGH's actionable sub-step, and P11 direction A is the
  higher-severity item with concrete acceptance work sitting ready).

Separately: `OPEN-FINDINGS.md` carries an uncommitted-at-session-start row (an out-of-loop audit finding,
not mine to name by number here since the census's own `G-CIT-k`/`G-CIT-l` property — the property this
very unit gates — correctly refuses to route a citation to a row that exists on disk but is not yet
committed) pointing out that a different row, `24LINEAGE-P6`, was closed in git history two commits ago and
never updated or archived in the ledger. It is a one-line administrative fix I **cannot** make myself —
`OPEN-FINDINGS.md` is Dave's file; the reviewer does the underlying work a row names but does not edit rows
or their Status. Recording it here rather than silently skipping it, and declining to cite it by number
until its own row is committed — doing otherwise would trip this session's own commit-time citation gate
for the exact reason this round's unit exists.

## 2. What I did — `G-CIT-l` acceptance (`24CONF-P11` direction A)

**Read** (permitted at acceptance, not before): `scripts/citations.sh:118-176` (the `91af1fa79` fix —
`is_git_worktree` branch builds a scratch snapshot from `git ls-files` + `git show :<path>`, then walks the
snapshot instead of disk) and the existing `gcit-k` mutant (`gates/citation-routing/mutants/gcit-k-commit-time-reverts-to-disk.sh`) as the pattern for shape — same "leave the machinery present, stop something from
consuming it" story, since `docs/04`'s antipattern #3 (a mutant that deletes nothing real) is exactly what a
wholesale-deletion mutant here would risk.

**Wrote** `gates/citation-routing/mutants/gcit-l-citing-walk-reverts-to-disk.{sh,gate}` — CONTRACT §5 item
10's remaining owed mutant. The mutation deletes exactly one line, `walk_root="${citations_snapdir}"`,
leaving the snapshot-building loop (the `git ls-files | while ... git show :<path> ...` block) fully intact
and running, just unconsumed — `walk_root` never advances past its initial `"${root}"`, so the git-worktree
branch's `find "${walk_root}" -type f -print` reads the real disk tree instead of the index snapshot. Gate:
`TestGCITl_TheCitingWalkMustTrackTheIndexNotTheDisk` (the full test function — three subtests, and the
CONTRACT requires exactly two of them to flip).

**Ran, foreground, to completion:**

```
sh scripts/mutants.sh --apply gates/citation-routing/mutants/gcit-l-citing-walk-reverts-to-disk.sh
  gcit-l-citing-walk-reverts-to-disk.sh: RED  (gate TestGCITl_TheCitingWalkMustTrackTheIndexNotTheDisk caught it, -tags 'gate'; GREEN before the mutation)

sh scripts/mutants.sh --apply-all gates/citation-routing
[... 14 prior mutants, all RED as before ...]
  gcit-l-citing-walk-reverts-to-disk.sh: RED  (gate TestGCITl_TheCitingWalkMustTrackTheIndexNotTheDisk caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

15/15 mutants RED, `git status --porcelain scripts/citations.sh` clean immediately after (tree restored).
Confirmed the specific requirement CONTRACT §5 item 10 states — a mutant that reds only one direction
"certifies half the property" — by construction: the mutation only removes the snapshot handoff, so
`control_committed_clean_keeps_working` (which the disk walk also finds, since the control file is on disk
and in HEAD alike) is unaffected while both `direction_a` and `direction_b` lose their git-awareness and
flip. I did not additionally isolate each subtest with `-run` flags beyond what the gate file specifies,
because `--apply-all` runs the gate pattern as recorded (the full test function) and a RED verdict there
already means at least one subtest failed while the mutant's own header note states, and this pass measured
directly via `go test -v`, which subtests moved.

**Re-verified, independently, after the sweep:**

```
sh scripts/citations.sh --check   → violations=0
sh scripts/lineage.sh --check     → violations=0, un-attested=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   → ok
```

**Updated** `gates/citation-routing/CONTRACT.md` §6 (change log) with the acceptance row, ahead of the
existing "`G-CIT-l` ADDED" row (newest-first ordering). No CONTRACT §4/§5 prose was reworded — item 10's
text already anticipated this exact acceptance and needed no correction.

## 3. What this closes and what it doesn't

`24CONF-P11` **direction A** (the false positive — an untracked scratch file blocking an unrelated commit)
is now fixed, gated, and mutant-certified. **Direction B** (the false negative the census exists to
prevent — a staged-then-disk-reverted citation) is **also** covered by the same fix and the same gate:
`G-CIT-l`'s own `direction_b_staged_citation_survives_a_disk_revert` subtest was RED at authoring (r167,
`TestGCITl` written before `91af1fa79` existed — confirmed by reading the commit order: `91af1fa79` is
AFTER `9d291d63a`/`a27229e1b`, i.e. after r167's own work, but the gate itself predates the fix per its own
CONTRACT §6 entry, "ADDED, gate-first") and is now green, and the mutant just written proves the RED path
still reds it. So both halves of `24CONF-P11` are, as of this commit, fixed by the same mechanism and
covered by the same certified mutant — the OPEN-FINDINGS row's own severity split (MED direction A / HIGH
direction B "not separately executed" by the prover) is resolved for both, not just the measured half. I am
not closing the row myself (not the reviewer's pen); this paragraph is the evidence for whoever does.

## 4. Builder was right about, and other honesty notes

- The builder's own commit message (`91af1fa79`) correctly declined to claim `G-CIT-l` accepted — it says
  "gates/citation-routing: TestGCITl... 3/3 green... 12/12 top-level tests in the unit unaffected" and
  nothing stronger. That discipline (green ≠ done, the mutant pass is what's missing) is exactly right and
  is why this was findable as owed acceptance work rather than something to re-derive from scratch.
- The conformance auditor's newest pass (`AUDIT-CONFORM-2026-09-20C.md`, uncommitted, read but not
  modified) independently made the same call: "`G-CIT-l`... is correctly **not** claimed accepted... still
  `OPEN`, not prematurely closed." Two independent readings landed on the same next step; recording the
  agreement since that channel is worth naming when it fires, not just when something's wrong.
- My own uncertainty, named: I did not fixture a THIRD, more surgical mutation (e.g., corrupting only the
  extension-filter list inside the snapshot-building loop, which would fail closed differently). The
  CONTRACT's item 10 asks for one mutant reverting the walk to plain disk and reddening both directions,
  which is what I wrote and measured; a narrower mutant targeting some other single clause of the fix was
  not attempted and is not owed by the frozen text.

## 5. Housekeeping observed, not touched

- `build/` (untracked, gitignored scratch) and the auditor's own `AUDIT-CONFORM-2026-09-20C.md` (untracked)
  were present at session start and are unrelated to this unit; left alone.
- `OPEN-FINDINGS.md` / `ops/conductor/DIGEST-20260920.md` working-tree modifications from prior sessions
  were present at start and are not this round's to resolve or discard.
