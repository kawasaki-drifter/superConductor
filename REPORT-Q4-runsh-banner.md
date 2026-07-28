# REPORT — Q4 `gates/runsh-banner`: the dead `cd app && swift run` instruction is gone

*Builder pass, 2026-07-28. Gate authored RED at `0ce7dc1` (`REVIEW-Q3-superd-resolve-accept-Q4-gate.md` §6).
Built at `bb7a1a8`. `gates/runsh-banner` 3/3 green.*

---

## 1. What I built

Two lines deleted from `scripts/run.sh`, nothing else in the repository:

```diff
@@ -210,7 +210,5 @@ printf '  address : %s   (.run/address)\n' "${addr}"
  printf '  corpus  : %s\n' "$([ -n "${corpus}" ] && ... )"
-printf '\nLaunch the operator app (it discovers .run/ by climbing to the repo root):\n'
-printf '  cd app && swift run\n'
  printf '\nStop everything:\n'
```

**Why the heading went too, and why that is a judgement rather than a gate requirement.** Neither scanner
observes line 213: `cdTarget` finds no `cd` in it and `swiftLaunch` finds no `swift run`. The gate would be
equally green with an orphan heading left behind. I deleted it because it asserts *"it discovers `.run/` by
climbing to the repo root"* — the claim `24BUNDLE-P1` measured false for the shipped shell — and a heading
with no instruction under it is a stale claim that has lost even the tell that made this one findable.
Recorded as `H-q4-b-heading` so a future round can see that the gate did not decide this.

## 2. Gate state — the exact commands

```
$ go test -tags gate ./gates/runsh-banner/ -count=1 -v
  --- PASS: TestGQ4A_NoInstructionCdsIntoAMissingDirectory (0.00s)
  --- PASS: TestGQ4B_NoInstructionLaunchesTheSwiftShell     (0.00s)
  --- PASS: TestGQ4C_BannerStillTellsTheOperatorWhatItMust  (0.00s)
  ok  superconductor/gates/runsh-banner  0.227s
```

At `0ce7dc1`, before the edit, (a) and (b) failed naming exactly one line —
`instruction `cd app` but app/ does not exist: printf '  cd app && swift run\n'` — and (c) passed. So each
red moved, and moved for the line it named.

**Standing checks:**

| check | result |
|---|---|
| `go build -tags gate ./gates/...` | exit **0** |
| `just tripwire` | **deterministic subset GREEN** (LIVE/unbuilt tripwires listed as box work, as always) |
| `gates/antipattern` A03 | **RED at exactly 13** — the recorded floor, symbol-for-symbol unchanged by Q4 |
| `just mutants` | **RED, once: `MISSING mutants for: g`** — `gates/runsh-banner`. The reviewer predicted this verbatim in §7 of its review: it is the gate-first state and clears when the mutants are written at acceptance. Every other gate directory reports coverage. |
| `sh -n` / `bash -n scripts/run.sh` | both clean |
| banner rendered in isolation | the blank line before `Stop everything:` survives (it is `:215`'s leading `\n`, not `:213`'s) |

## 3. The three acceptance obligations, measured

**(1) The diff touches the final banner block ONLY.** This is the 24LOADOUT precedent and I treated it as a
measurement, not a reading:

```
$ git diff --stat c09049c..HEAD -- scripts/run.sh
 scripts/run.sh | 2 --
 1 file changed, 2 deletions(-)
```

One hunk, `@@ -210,7 +210,5 @@`. Step-7b's serve probe lives at `:177-203` and is outside it. Whole-tree:
`git diff --stat` before commit showed `1 file changed, 2 deletions(-)` and nothing else.

**(2) `gates/L1.3` unmodified, deterministic set green.** `git diff c09049c..HEAD -- gates/L1.3` → **empty**,
byte-unmodified. `go test -tags gate ./gates/L1.3/ -count=1 -p 1` → `ok 0.347s`.

**A correction owed to that obligation, because the measurement is thinner than it sounds.** L1.3's
deterministic set is **exactly one test** — `TestG13d_EngineIsNotAControl`. Every other file in the package
is `//go:build livegate`. "`gates/L1.3` deterministic green" therefore observes almost nothing about the
run.sh edit on its own, and reporting it as a discharge of the queue's *"the LOADOUT observer gates (G1.3k
etc.) must be green after"* would be the green-lie shape. So:

**(3) The LIVE half — NOT deferred. I ran it.** The contract expected `--apply-all` to DEFER these and asked
that the deferral be recorded rather than counted. Ollama and a resident `olmo3-instruct:7b` are present on
this box, so the honest thing was to execute rather than record an excuse:

```
$ go test -tags 'gate livegate' ./gates/L1.3/ -run TestG13k -count=1 -p 1 -v -timeout 20m
  --- PASS: TestG13k_NonServeableLoadoutFailsClosed        (1.90s)
  --- PASS: TestG13k_control_ServeableLoadoutReportsUp     (7.10s)
$ go test -tags 'gate livegate' ./gates/L1.3/ -run TestG13j -count=1 -p 1 -v -timeout 25m
  --- PASS: TestG13j_JustRunHonorsCallerLoadout            (4.75s)
  --- PASS: TestG13j_control_DirectBootServesSentinel      (5.94s)
```

This matters more than the three scanners do. `TestG13k_control_ServeableLoadoutReportsUp` executes
`just run` end to end and asserts the box **prints the banner** and leaves a live `.run/address`; `G1.3k`'s
main half asserts the banner is **absent** for a non-serveable loadout. So the block I edited is observed by
something that runs `run.sh`, not only by something that reads it — which is the one thing `H-q4-textual`
says the Q4 gates cannot do for themselves. **I committed before running them**, because these gates drive
the repo and an uncommitted `run.sh` is not what they would have executed.

Still box-deferred and NOT claimed: `G13a/b/c`, `G13e/f`, `G13g/h/i` (the swap and grounding observers) —
not run this pass.

## 4. HOLES

### H-q4-b-heading — the gates do not observe the line I chose to delete
Stated in §1. The gate is green either way; the deletion of `:213` is builder judgement.

### H-q4-c-blind-to-extent — G-Q4-c cannot tell a two-line deletion from a fifteen-line one
As long as `.run/address`, `.run/token`, `.run/scd.log` and `scripts/run-stop.sh` survive somewhere in the
instruction text, any amount of other banner text may vanish. The only thing bounding that is acceptance
obligation 1 (the diff), which lives in prose, not in a gate. Not asking for a widened gate —
`H-q4-banner-shape` already records the cost of freezing banner tokens — but the bound should be known to be
extra-gate.

### F-Q4-1 — the same measured-false claim survives at `scripts/run.sh:6`, and I did not touch it
`run.sh`'s header comment reads:

```
# ... write .run/{address,token,pids} at the repo root, where the
# app discovers it by walking up (Wire.swift) or via SC_RUN_DIR.
```

Measured, not assumed: `superConductor/Wire.swift:54-70` really does prefer `SC_RUN_DIR` and otherwise walk
up from `currentDirectoryPath`, so the comment is an **accurate description of the algorithm**. What it is
stale about is the **outcome** — for the shipped shell, `ENABLE_APP_SANDBOX = YES` puts that CWD inside the
container and `launchctl setenv` is refused, so neither branch reaches the repo root (`24BUNDLE-P1`,
`REPORT-BUNDLE-SKELETON.md`). It is the identical claim to the one I deleted from `:213`, one comment
character away.

**I did not fix it, deliberately, and there are two reasons rather than one:**

1. Acceptance obligation 1 says the diff must touch the **final banner block only**. Editing `:6` would red
   the obligation with my own remediation — the 24LOADOUT precedent applied to itself.
2. It is a comment, and `docs/04` #5 is that the comment is not the check. `G-Q4-a`/`b` scan
   `printf|say|die|warn` lines by design; a scanner widened to comment prose is the antipattern, not the
   catch — the reviewer made exactly this argument for `F-Q3-1`'s plist comment.

So it is the **third** instance of one shape: `F-Q3-1` (the plist comment describing an impossible
injection), `24BUNDLE-P2` (a shipped Swift string naming a terminal), and now `F-Q4-1`. Each was
individually deferred for a good reason; together they say the project has no channel at all for *a comment
that has become false*, and the reviewer's own §2 note applies — recorded in a `REPORT-*.md`, it rots,
because no prompt reads these files. **It needs an `OPEN-FINDINGS.md` row and I cannot write one.**

### H-q4-scope — what Q4 does not and should not claim
`run.sh` no longer says how to launch the operator surface, and nothing else does either. That is the
correct state today (`24BUNDLE-P1/P3` are open, Track B is NOT-QUEUED), but it means the repo now documents
*no* way to run the shell. If `24BUNDLE-P3` is ruled such that the shell gets a governed launch path, the
place to put it is a Track B artifact, not this banner — and `G-Q4-b` will red for whoever tries the latter,
which is what makes the ruling overturnable only through the change log. Working as designed; recorded so
the red is legible when it arrives.

## 5. Anything in `GATES.md` / `CONTRACT.md` I think is wrong

**Nothing.** Two notes, neither a defect:

- There is **no `GATES.md`** in `gates/runsh-banner/` — the gate table is in `CONTRACT.md` §The gates.
  `gates/superd-resolve` is the same shape, so this is the local convention and not an omission. Flagged
  only because `PROMPT-BUILD.md` §1 names `GATES.md` as *"the definition of done"*, and a future builder
  will look for a file that is not there.
- The contract's acceptance obligation 3 predicts `--apply-all` will DEFER the LIVE half. On this box it
  does not have to — see §3. The obligation is not wrong; it was written to prevent a deferral being
  counted as a pass, and running them satisfies it more strongly than recording it would have.

## 6. State

`gates/runsh-banner` 3/3 green at `bb7a1a8`; `mutants/` correctly empty, awaiting the reviewer's pass —
the contract pre-registers four: re-add a `cd <missing-dir>` (a red), repoint at the Xcode scheme (b red),
delete the whole banner (c red), and defeat each scanner's negative control (both halves red).

**I cannot declare this done.** Green is not the verdict; the mutant pass is.
