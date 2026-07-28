# TODO — Q4 `gates/runsh-banner`

*Builder memory. Unit: `BUILD-QUEUE.md` Q4, gated RED at `0ce7dc1` by the reviewer
(`REVIEW-Q3-superd-resolve-accept-Q4-gate.md` §6). Reviewer's ruling: **DELETE, do not repoint.***

## Measured starting state (2026-07-28, HEAD `0ce7dc1`)

```
$ go test -tags gate ./gates/runsh-banner/ -count=1
  TestGQ4A_NoInstructionCdsIntoAMissingDirectory  FAIL  (`cd app` but app/ does not exist)
  TestGQ4B_NoInstructionLaunchesTheSwiftShell     FAIL  (`swift run`)
  TestGQ4C_BannerStillTellsTheOperatorWhatItMust  PASS  (green by design — anti-vacuity half)
```

Both reds name **one** line: `scripts/run.sh:214` `printf '  cd app && swift run\n'`.
Its heading is `:213` `printf '\nLaunch the operator app (it discovers .run/ by climbing to the repo root):\n'`.

## Gap analysis vs `GATES.md`-equivalent (`CONTRACT.md` §The gates)

There is **no `GATES.md`** in `gates/runsh-banner/` — the gate table lives in `CONTRACT.md`. Not a hole:
`gates/superd-resolve` is the same shape. Recorded so a later round does not read the absence as a miss.

| gate | needs | blocked by |
|---|---|---|
| G-Q4-a | no literal `cd <missing-dir>` in any `printf`/`say`/`die`/`warn` line | delete `:214` |
| G-Q4-b | no `swift run`/`swift build`/`xcodebuild`/`.xcodeproj` in instruction text | delete `:214` |
| G-Q4-c | banner still names `.run/address`, `.run/token`, `.run/scd.log`, `scripts/run-stop.sh` | already green — **must stay green**; it is the reason the fix is a deletion of two lines and not of the block |

**Seam: none.** No Go, no package. One shell artifact edit.

## Plan (ordered)

1. Delete `scripts/run.sh:213-214` — the dead instruction **and its heading**. The heading is not
   collateral: it asserts *"it discovers `.run/` by climbing to the repo root"*, which is measured FALSE
   for the shipped sandboxed shell (`24BUNDLE-P1`). Leaving it would leave a false claim with no
   instruction under it. `:215`'s leading `\n` preserves the blank line before `Stop everything:`.
2. Run `go test -tags gate ./gates/runsh-banner/ -count=1` → expect 3/3.
3. Acceptance obligation 1 (the 24LOADOUT precedent): `git diff -- scripts/run.sh` must touch the banner
   block ONLY. **Measure it, do not assert it.**
4. Acceptance obligation 2: `gates/L1.3` byte-unmodified + its deterministic set green.
5. Acceptance obligation 3: the LIVE half (`G1.3k`, the swap observers — `//go:build livegate`) is
   **box-deferred**, recorded as deferred, never counted as passed.
6. Commit. Then `REPORT-Q4-runsh-banner.md`.

## HOLES

*(filled as they are found; the report carries them to the reviewer)*

- **H-q4-b-heading — the gates do not observe the heading I am deleting.** G-Q4-a and G-Q4-b both key on
  `:214`; `:213` matches no scanner. So deleting it is a *builder judgement*, not a gate requirement, and
  the gate would be equally green if I left the orphan heading in. Recorded because "the gate is green"
  will not distinguish the two states for any future round.
- **H-q4-c-blind-to-both — G-Q4-c cannot tell a two-line deletion from a fifteen-line one** as long as the
  four tokens survive. The diff measurement in step 3 is the only thing that bounds this, and it lives in
  the acceptance, not in a gate.
