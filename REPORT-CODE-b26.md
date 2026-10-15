# REPORT-CODE-b26 — no new builder-lane work this round

**Tree:** `surface/code`. **Phase:** builder, round 26. **Starting point:** `bb434fad9` (OPERATOR HAND,
files `24CODE-P19`) at `HEAD`, with a dirty working tree: `gates/code/CONTRACT.md` and
`gates/code/g_code_test.go` modified and two mutant pairs (`g-codeq-no-insert-recheck`,
`g-codet-revert-never-rechecks`) deleted, all **staged**, plus the auto-accreted
`ops/conductor/DIGEST-20261012.md` modified, unstaged. This is reviewer round 28's own uncommitted work
(round-10 acceptance mutant pass for `G-CODEt/v/w/x/y`, per the staged `CONTRACT.md` changelog text) —
not touched: `gates/` is never this lane's to write, and the addendum's own rule ("stage only your own
lane's paths, by name") means I do not commit another lane's uncommitted staged files either.

## 1. Gap analysis against `gates/L3.9/CONTRACT.md`, `gates/code/CONTRACT.md`, and `TODO-L5.8.md`

`CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/...` and
`CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/... -run 'TestCode$'` are both green
against the current (dirty) working tree — no RED deterministic gate in either unit for me to build
against this round.

`OPEN-FINDINGS.md`'s own rows settle which `24CODE-*` items are actionable:

1. **`24CODE-P3` item 1** (the only item still open on that row) continues through `24CODE-P16` →
   `24CODE-P17` → `24CODE-P19`. **`24CODE-P17` and `24CODE-P19` are both OPEN, "reviewer lane first (the
   gate), then builder" — neither has a gate yet.** `24CODE-P19` (zeroize ends the Code session before
   it shreds the code root) was only just ruled and filed this session (`bb434fad9`, 23:18); its gate
   does not exist in `gates/code/` yet.
2. **`24CODE-P9`'s race half** — unchanged, still recorded as not newly gateable within this tree's
   `Q-L3.9` authorization (see that row's own Status cell).

Per `docs/03`'s method order, a gate is authored RED before any of this is builder work. Neither has a
gate yet, so there is no unblocked `24CODE-*` item for me this round.

`TODO-L5.8.md`'s checklist is already fully ticked (S1–S8, `CodeClient.swift`, the `xcodebuild` Release
line) since `REPORT-CODE-b14.md`. Nothing on it is unbuilt. Its remaining holes (Discard client-local,
check `target` never sent, no diff-row-to-file-pane link, S8 contrast/target-size unmeasured) were ruled
in `24CODE-P10`'s row as belonging to `Q-L5.8`'s acceptance, the reviewer's to gate or record — not
builder work, and unchanged this round.

## 2. An observation on the dirty tree, named but not acted on

Reading (not editing) the staged `gates/code/CONTRACT.md` changelog and `tmp-code-sweep-r28.log` /
`tmp-baseline-r28.log` / `tmp-mutant-codek.log` left in the tree root: the changelog's own text claims
`GCODEk_not_in_change_set_refused` repairs both vacuous mutants `g-codek-applied-reports-requested-not-
actual.sh` and `g-coden-all-refused-marks-exercised.sh`. The baseline run in `tmp-baseline-r28.log` shows
that new subtest passing. But `tmp-code-sweep-r28.log` — a full `--apply-live` sweep run against this
same staged state — still records both of those two mutants as **GREEN under mutation (vacuous)**, and
ends `MUTANT PASS FAILED`. I did not investigate further or touch any `gates/` file: diagnosing why the
new subtest didn't make those two mutants RED, and fixing it, is reviewer-lane content. Named here so
the next reviewer round does not have to rediscover it from the log files.

## 3. Verified this round (independently re-run, against the current dirty working tree)

```
CGO_ENABLED=1 go build ./...                                                            clean
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/...                              ok
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/... -run 'TestCode$'  ok (24.7s, 33/33 subtests PASS)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                      ok
sh scripts/citations.sh --check                                                        violations=0 (cited=416 resolving=411)
sh scripts/lineage.sh --check                                                          violations=0 (files=420, json-bindings=9)
just tripwire (foreground, to completion)                                              deterministic subset GREEN
```

No code change made this round.

## 4. BLOCKED: could not commit even this report

I attempted the `b9`/`b11`/`b12`/`b19` convention — commit this report plus the auto-accreted
`ops/conductor/DIGEST-20261012.md`, via `git commit -- REPORT-CODE-b26.md
ops/conductor/DIGEST-20261012.md` (an explicit pathspec, not `-a`/`-A`). **`scripts/hooks/guard-bash.sh`
refused it**: its commit-time check (`check_commit_landing`) always unions the FULL `--cached` diff into
"landing", regardless of the pathspec given to the commit itself, so the six `gates/code/*` paths
reviewer round 28 left staged were flagged as a change "role builder may not make" even though they are
not part of my commit's own pathspec and `git commit -- <paths>` would not actually land them. The
hook's own suggested remedy is `git reset -q HEAD -- <path>` to unstage the other lane's files first.

**I could not do that either.** Both `git reset -q HEAD -- <the six gates/code paths>` and
`git restore --staged -- <the same six paths>` came back `This command requires approval` in this
non-interactive session — the identical shape `REVIEW-CODE-r27.md` §3 and `REPORT-CODE-b25.md` hit
trying to clear the `exam-worktree-active` marker (`git stash`/`rm` flagged as sensitive-file edits
requiring approval I cannot grant headlessly). Per the addendum's own instruction for exactly this
situation, I did not force a workaround (`--no-verify` is explicitly forbidden, and unstaging another
lane's content without being able to verify the result is not a safe thing to do blind anyway).

**Consequence:** `REPORT-CODE-b26.md` and the `ops/conductor/DIGEST-20261012.md` update are written to
disk but UNCOMMITTED. `gates/code/*`'s staged-but-uncommitted content (reviewer round 28's) is untouched,
exactly as found. No product code, no gate, no mutant was written or modified by this session — `git
diff HEAD -- cmd/ services/` is empty throughout. The next session (reviewer, to finish round 28 and
commit its own six paths; or a context with broader permission) clears this the same way
`ops/conductor/CODE-TREE.md`'s 07:35/22:25/23:15 entries record: commit the reviewer's staged work
first, THEN this report and the digest land cleanly behind it.

## Not mine to do this round

- `24CODE-P17`, `24CODE-P19` — reviewer-first, fully ungated.
- `24CODE-P9`'s race half — reviewer-first, recorded as not newly gateable this cycle.
- `Q-L5.8`'s wire-half exam (`gates/L5.8`) and its mutant-pass acceptance of `REPORT-CODE-b14.md`'s views
  — reviewer instrument, not started.
- Reviewer round 28's own uncommitted `gates/code/` work and its still-vacuous mutant pair — named in §2,
  left for that lane.

## HOLES

None newly found this round. Carried unchanged: the `TODO-L5.8.md` holes named above, and the §2
observation on the vacuous mutant pair (new, but a reviewer-lane hole, not a builder one).
