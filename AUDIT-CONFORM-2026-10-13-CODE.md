# AUDIT-CONFORM-2026-10-13-CODE — fourth conformance pass on `surface/code`

**Tree:** `surface/code`. **Role:** auditor (conformance). **Range audited:** `cd435775c..bb434fad9`
(HEAD at the start of this pass), 32 commits — everything landed since
`AUDIT-CONFORM-2026-10-12C-CODE.md`'s own filing commit, including: `24CODE-P3` item 3 (`G-CODEr`/
`G-CODEs`, mirror root in boot sweep + zeroize), PROVER PASS 5 (`24CODE-P14`, revert's unlocked write
race) and its closure/supersession, `24CODE-P15`'s two rulings and their gates (`G-CODEt`/`G-CODEu`),
`24CODE-P16`'s three rulings (lock-span tightening, `G-CODEv`, record-on-apply/revert `G-CODEw`, task
provenance `G-CODEx`), PROVER PASS 6 (`24CODE-P18`, zeroize-vs-live-writer race) and its ruling
(`24CODE-P19`), and the overnight stale-exam-marker / stranded-temp-mutant incident
(`ff27f6d5e`→`3166b141a`→`17ae76c08`).

**Also examined, not verdicted:** the working tree at audit time holds reviewer round 28's own
in-progress, uncommitted mutant-pass work (`gates/code/CONTRACT.md`, `gates/code/g_code_test.go`, two
retired mutant files) plus a blocked builder round (`REPORT-CODE-b26.md`, uncommitted). Nothing here
is "accepted" — no commit lands it — so §2's verdict below does not certify it; it is read only to
understand the one new finding this pass files.

## Method note

Read, in order, before opening any `REVIEW-CODE-*.md`/`REPORT-CODE-*.md` from this range:
`docs/00-PRODUCT.md` §§2–6 (fresh — the full §3 invariant table and the §6 log, including the
2026-10-11 CODE-verb addition), `CLAUDE.md`'s standing rulings, the CONDUCTOR ADDENDUM as appended to
this prompt, and the three prior `AUDIT-CONFORM-2026-10-12*-CODE.md` passes (to see what checks this
role has already run on this tree, not to inherit their conclusions). The checklist below was written
down from those documents before reading this round's `REVIEW`/`REPORT` prose for content; it continues
the four prior passes' own checks because they remain the ones this tree's actual failure modes have
been found under, plus the fourth-pass question each one now owes: is a check that held three times
running out of power, and is the thing the third pass found actually fixed, or just reworded.

## Pre-registered checklist

1. **Separation of powers** (`docs/03` §2) — no BUILDER commit in range touches `gates/`.
2. **Mutant rule / definition of done** (`docs/03` §3–4) — every gate presented as accepted this round
   carries an independently-reproduced red mutant and a clean full-unit sweep; a gate that is only
   RED-authored or individually-verified is not quietly promoted to "done."
3. **C9 — recorded before served, for apply/revert (`H-code-g`)** — fourth consecutive audit carrying
   this forward: still honestly named as outstanding, or laundered this round.
4. **Decision-protocol discipline** (ADDENDUM §1–2) — are this range's six `OPERATOR HAND` commits
   genuine operator acts (not a lane self-labelling to bypass park-and-log), and does nothing touch the
   reserved set.
5. **Ledger honesty** (`OPEN-FINDINGS.md`'s own preamble) — the recursive shape this role named three
   times running (`24CODE-P2`, `24CODE-P6`, `24CODE-P13`): did this range close the loop `24CODE-P13`
   itself named, and if so, was that closure told to the right places — including `24CODE-P13`'s own
   row, which no prior pass checked back on.

## Verdicts

### 1. Separation of powers — HOLDS

All ten BUILDER commits in range identified and checked with `git show --name-only`:
`cab3954a8, 3166b141a, 52e44b1dd, 8314d3581, 7d7215920, 78fad0768, 367014124, 6dd5f6fee, 8b4a02002,
7e0130386`. None touches any path under `gates/`. `6dd5f6fee` (D-4's read-pause lever) touches
`cmd/scd/code_gate.go` — the same `//go:build gate` fixture file this role's third pass already
confirmed sits outside `gates/` by this tree's own established convention; this pass independently
re-confirms that file is absent from the LIVE build and still the only fixture seam builders touch for
gate-build pause/fail levers. `3166b141a` (the stranded temp-mutant repair) touches only
`cmd/scd/code.go`, restoring it byte-for-byte to `52e44b1dd` — confirmed by its own commit message's
`git diff 52e44b1dd -- cmd/ services/` claim, independently re-run here: empty. No violation found.

### 2. Mutant rule / definition of done — HOLDS; nothing claims more than it earned

Independently re-run, not taken on report text:

```
CGO_ENABLED=1 go build ./...                                            clean
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/...              ok
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...
   27/27 subtests PASS against the committed HEAD (bb434fad9)
sh scripts/citations.sh --check                                        violations=0
sh scripts/lineage.sh --check                                          violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/      ok
```

Two gates fully closed and re-verified this pass: **`G-CODEr`/`G-CODEs`** (`24CODE-P3` item 3,
`REVIEW-CODE-r22.md`/`r23.md`, 21/21 mutants RED in a re-run full-unit sweep, no rot) and **`G-CODEt`/
`G-CODEu`** (`24CODE-P14`/`24CODE-P3` item 6, `REVIEW-CODE-r24.md`/`r25.md`, 24/24 mutants RED including
a correctly-widened anchor after a genuine rot, no rot remaining). Both closures' commit messages and
`OPEN-FINDINGS.md` rows match what was actually run.

**`24CODE-P16`'s three rulings (`G-CODEt` tightened, `G-CODEv`, `G-CODEw`, `G-CODEx`) are correctly
NOT claimed done.** `REVIEW-CODE-r26.md`/`0771f04fb` gates all four RED against the real, unfixed
handler. `REPORT-CODE-b24.md`/`7d7215920`/`8314d3581` green them. `REVIEW-CODE-r27.md`/`07976d931`
authors seven new mutants plus two rot-repairs and verifies every one of them **individually** RED
(`sh scripts/mutants.sh --apply <mutant>`, nine separate runs, shown in `REVIEW-CODE-r27.md` §2) — but
r27's own report (§3–4) states explicitly that the **full-unit `--apply-live` sweep could not run**
(blocked on a stale `exam-worktree-active` marker left by r27's own earlier diagnostic run) and, because
of that, **r27 deliberately did not write the `CONTRACT.md` changelog row claiming `G-CODEt/v/w/x/y`
"DONE," and deliberately did not touch `OPEN-FINDINGS.md`'s `24CODE-P16`/`24CODE-P3` rows** — its own
words: *"that claim is not yet earned; updating the ledger with it would be exactly the overstatement
this role exists to prevent."* Independently confirmed: `gates/code/CONTRACT.md`'s committed Change-log
(as of `bb434fad9`) has no "DONE" row for this amendment, and `OPEN-FINDINGS.md`'s `24CODE-P16` row
(checked directly, see §5 below) still reads `OPEN`, citing only round r26's gate-authoring. This is the
discipline working exactly as intended across a **blocked** round, not merely an unblocked one — the
harder case, and the one more likely to tempt a shortcut.

**Not yet committed, so not verdicted:** the working tree at audit time holds r28's continuation of this
same acceptance pass (two vacuous mutants retired with a measured, mechanistic reason each, two others
repaired by a new subtest `GCODEk_not_in_change_set_refused`, re-verified against a re-run baseline).
`gates/code/CONTRACT.md`'s own staged changelog text for this (read, not assumed) is consistent with §2's
discipline here: it says the full re-verification sweep is "this same round's next step," written in the
future tense, not claimed as done. Correct so far; this pass takes no position on work nobody has landed.

### 3. C9 — recorded before served, for apply/revert — fourth pass, still honestly open, now with a named discharge path

`H-code-g` (`gates/code/CONTRACT.md`) is discharged by *ruling* this round — `24CODE-P16`'s second
ruling names the exact record shape (linked `computation` row, before/after digests, write-append-answer
order, undo-on-failed-append) — but discharged-by-ruling is not discharged-by-gate. `G-CODEw` gates it,
and per §2 above `G-CODEw` is RED-authored and individually mutant-verified but not yet full-sweep
accepted. `OPEN-FINDINGS.md`'s `24CODE-P16` row names this precisely: *"Builder work next: the shared
lock (D-6) and the apply/revert record append... OPEN — gates authored."* No commit in this range or in
the dirty working tree claims C9 is closed for apply/revert. **Verdict: correctly still named as an open
gap, for a fourth consecutive audited range — the clearest sign yet that this check is not losing power
by going stale; it is tracking a real, still-moving target** (the 2026-10-12C pass found it ungated
entirely; this pass finds it ruled and gated-RED; the two states are different and both are told
honestly).

### 4. Decision-protocol discipline — HOLDS, with independent corroboration beyond reading the prose

Six `OPERATOR HAND` commits in range: `8b607b2a9` (files `24CODE-P17`), `b414d5093` (files `24CODE-P16`),
`8d17aa673` (files `24CODE-P15`), `6d56d87d3` (records the 22:25 marker intervention), `17ae76c08`
(addendum, records the 23:15 intervention), `bb434fad9` (files `24CODE-P19`). Beyond the project's own
"operator's session hand" terminology (checked by the third pass), this pass checked something the prior
three did not: **every one of these six commits carries the identical `Claude-Session` URL
(`session_01PyYZ3aEivuFBxAEy4Nr957`) and the identical co-author stamp `Claude Fable 5.1`** — distinct
from every REVIEWER/BUILDER/PROVER commit checked in the same range, which carry `Claude Sonnet 5` and
no `Claude-Session` line at all (spot-checked: `0126f8797`, `b42e84562`, `3166b141a`). This is
independent, mechanical evidence — not merely a consistent choice of words — that the six rulings came
from one continuous human-driven session distinct from the lane rounds they rule on, not a lane
self-labelling its own commit to skip park-and-log. None of the six touches the reserved set (no
`docs/00-04` edit, no distribution/notarization act, no model-licence sign-off); each closes a question
the immediately-preceding reviewer round explicitly left open for the operator (`r23`'s "Next actionable
work," `r26`'s open rulings 2/3, `r27`'s own §6 "the blocker, stated plainly for the next context"). No
`DECISIONS-PENDING.md`/`DECISIONS-LOG.md`/`AWAITING-OPERATOR.md` entries were opened or ruled in this
range (`git log cd435775c..bb434fad9` touches none of the three) — consistent with every decision this
round being the operator's own direct ruling on a lane-raised fork, not a lane routing something it
should have ruled on itself.

### 5. Ledger honesty — HOLDS, and shows the tree correctly applying the third pass's own finding

`24CODE-P10` — named stale by the third audit's `24CODE-P13` (both halves of its own standing order
complete, row still reading `OPEN`) — **is closed in the very first commit of this audited range**
(`80f383100`, `REVIEWER r22`). Independently re-verified here (not taken on the row's word): the same
four `GCODEm`/`GCODEo` subtests named in the third audit still PASS against current HEAD. The interesting
check this pass ran that no prior pass did: **what happened to `24CODE-P13` itself once the thing it
complained about was fixed?** Read `REVIEW-CODE-r22.md` §2 directly: the reviewer explicitly names
`24CODE-P13`, explicitly reasons about it ("`24CODE-P13`'s substance is discharged by this edit; its
process-level recommendation... is not — that stays a `D-item` for whoever picks it up"), and
*deliberately* leaves its `OPEN-FINDINGS.md` row un-touched, Status cell still `OPEN`. Checked directly:
`24CODE-P13`'s row (line 408) is byte-identical to how the third audit filed it — nothing silently
re-worded it to look resolved. **This is not a fourth occurrence of the `24CODE-P2`/`24CODE-P6`/
`24CODE-P13` shape.** The shape those three findings named is an artifact whose closure condition was
met and nothing told the artifact, found each time by surprise. Here, a lane read the finding, reasoned
about exactly which part of it was and was not satisfied, and made a recorded, deliberate choice to leave
the row open for the part that wasn't — the opposite failure mode. The check that caught the pattern
three times is not stale; it correctly reports "holds" the one time the pattern was actually broken by
the process adapting.

**One loose end, named but not filed as a fourth instance of the pattern:** the "D-item" `24CODE-P13`
recommended (a mechanical commit-message-vs-ledger check) has now been named twice — once filing it
(`AUDIT-CONFORM-2026-10-12C-CODE.md`), once re-affirming it's still owed (`REVIEW-CODE-r22.md`) — and
`ops/conductor/DECISIONS-PENDING.md` has no entry for it (confirmed: zero commits touch that file in
this range). Naming a thing twice without ever routing it as an actual decision is a slower-motion
version of the same underlying risk (a correctly-identified gap stalls because no single lane owns
turning a recommendation into an action). Not graded as a new finding — nothing is misrepresented, both
mentions are honest about the gap remaining open — but flagged here so a fifth pass checks whether it
became a third mention with no entry, which would be worth escalating.

## Finding filed

### `24CODE-P20` (MED, process/mechanism — rails, not product) — `check_commit_landing`'s staged-index baseline still ignores the commit's own pathspec, the `24CODE-P24` family's unfixed sibling

**Not taken from the uncommitted `REPORT-CODE-b26.md`'s own diagnosis — independently re-derived by
reading `scripts/hooks/guard-bash.sh` directly and cross-checking it against `24CONF-P24`'s accepted
fix.** `24CONF-P24` (CLOSED, `506f8100b`/`gates/conductor-rails` `G-RAIL-f`) fixed exactly one half of
`check_commit_landing`'s over-broad "landing" computation: when a commit is given explicit pathspecs
(no `-a`/`-A`/etc.), the *unstaged, dirty-working-tree* contribution to `landing` is now correctly
filtered to those pathspecs (`guard-bash.sh` lines 410–413, `elif pathspecs: landing |=
names("diff", ..., "--", *pathspecs)`), so a pathspec'd commit no longer gets blocked by an unrelated
file that is merely dirty-but-unstaged elsewhere in the tree.

**The *staged* contribution was never given the same fix.** Line 389, `landing = names("diff", "--cached",
"--name-only", ...)`, runs with **no pathspec filter at all, unconditionally**, regardless of what
pathspecs the actual `git commit` invocation names. `git`'s own documented behavior — quoted in this
same function's own comment, lines 405–409 — is that a pathspec'd commit "ignores staged contents... [is]
limited to the named paths": content sitting in the index from an unrelated `git add` does **not** land
when a later `git commit -- <other paths>` runs. `check_commit_landing` does not implement that half of
the documented behavior; it treats everything already staged as landing no matter what the commit's own
pathspec says, which is precisely the `24CONF-P24` antipattern (treating "could possibly land" as the
property instead of "would actually land per git's own pathspec-commit semantics") recurring in the
sibling condition the original fix didn't touch.

**Reproduced this pass, live, on the actual incident:** reviewer round 28 left six `gates/code/*` paths
staged (`git diff --cached --name-only` on the current working tree returns exactly: `REPORT-CODE-b26.md`
is NOT among them, confirming it was unstaged at the time). Builder round 26 (`REPORT-CODE-b26.md` §4,
read for the symptom, not the diagnosis) ran `git commit -- REPORT-CODE-b26.md
ops/conductor/DIGEST-20261012.md` and was refused by `guard-bash.sh` citing the six staged `gates/code/*`
paths as "a change role builder may not make" — even though that exact command, run against real `git`,
would not have committed any of the six (confirmed: `git` itself limits a pathspec'd commit to the named
paths when any are given). The builder's own report correctly identifies the *symptom* (wrongly blocked)
and the *standing workaround* (commit the other lane's staged work first), but attributes the cause to
the pathspec branch broadly rather than to the specific unconditional `--cached` baseline that
`24CONF-P24`'s fix never reached — this pass corrects that attribution against the source, not to fault
the report, but because the next fix needs the right line.

**Grading, matching `24CONF-P24`'s own precedent:** fail-closed (refuses a commit rather than landing a
bad one — no integrity breach), so MED rather than HIGH, same as its sibling. Reachability is not an
edge case for this tree's own working style — the ADDENDUM's own §0(c) rule ("stage only your own lane's
paths... in the same command that commits them") means two lanes' staged-but-uncommitted work sitting in
the index at once is the ordinary condition this tree runs under, not a rare one, and this bug fires
every time a role with a clean, narrow pathspec commit tries to land its own work while that happens —
exactly what cost builder round 26 its entire turn.

**Status: OPEN** — routed to whoever owns `scripts/hooks/guard-bash.sh` (rails, dual-hand gated work per
the ADDENDUM's reserved-set note; not a thing this auditor pass edits). Property to gate:
`check_commit_landing`'s staged-index contribution to `landing`, when pathspecs are given and
`include_all_modified` is false, must be filtered to those same pathspecs
(`names("diff", "--cached", "--name-only", "--no-renames", "-z", "--", *pathspecs)`), mirroring the fix
already applied to the unstaged branch — the same shape `gates/conductor-rails`' `G-RAIL-f` already
certifies for the sibling case, extended to cover `--cached`.

## What this pass found, named plainly

No invariant drift, no gate laundering, and no mislabeled `delegated` act across 32 commits and two
newly fully-closed gates (`G-CODEr`/`G-CODEs`, `G-CODEt`/`G-CODEu`), each independently re-verified green
with its mutant pass re-run, not merely re-read. `24CODE-P16`'s four-gate acceptance correctly stops
short of claiming "done" through a round that was genuinely blocked (`r27`), which is the harder
discipline test and the one this pass specifically went looking for after three straight passes of
clean, unblocked rounds. Decision-protocol discipline holds, now corroborated by a mechanical signal
(session identity) beyond the project's own self-consistent terminology. The `24CODE-P2`/`P6`/`P13`
ledger-honesty pattern did not recur a fourth time; this range shows it being correctly, deliberately
handled instead of silently avoided, which is the first time this role has had that distinction to draw.
The one finding this pass files is new and is in the rails, not the product: a `24CONF-P24`-family gap
in `check_commit_landing`'s staged-index handling that cost a real session its entire turn this cycle,
independently confirmed against git's own documented pathspec semantics rather than taken from the
blocked session's own account of what happened to it.

## Postscript — three commits landed after this pass's own range was fixed

While this pass was being written, three further commits landed on `surface/code`, outside the audited
range above and not examined by it: `3ed20bfb6` (reviewer r28's full `gates/code` sweep, repairing the
two vacuous mutants and retiring the two dead ones this pass read as staged-but-uncommitted in §2),
`04067e50e` (builder b26's report, "landed unchanged" by the operator's hand once the blocking stale
exam marker was cleared), and `36d5a5d75` (an addendum rule — one pre-flight `--exam-residue` check
before every `mutants.sh` command — responding to a fourth same-day stale-marker incident). These are
the next pass's work, not this one's; noted here only so a reader comparing this file against a later
`HEAD` understands why §2's "not yet committed, so not verdicted" state and the open `H-code-g`/`24CODE-
P16` rows in §5's working tree no longer match `git log` by the time this file is read. **This pass's
own finding, `24CODE-P20`, is unaffected: the operator's commit message for `36d5a5d75` names the cause
of the round's stale-marker friction as `mutants.sh`'s own exam-residue marker, a different mechanism
from `check_commit_landing`'s `--cached` baseline this pass traced the builder's specific commit refusal
to — the two are distinct bugs in two different scripts, and nothing in these three commits touches
`scripts/hooks/guard-bash.sh`.** Independently confirmed: `git show --stat 3ed20bfb6 04067e50e
36d5a5d75` touches no file under `scripts/hooks/`.
