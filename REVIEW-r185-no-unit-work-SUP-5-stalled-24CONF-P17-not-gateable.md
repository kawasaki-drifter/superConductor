# REVIEW-r185 — no reviewer-lane unit work this pass

**Phase:** neither A (accept) nor C (gate next). This is a Phase-D pass ("the builder is mid-unit ⇒ there is
nothing for you to do") plus one MED finding assessed and declined as ungateable. No `gates/` file touched,
no mutant written, no product code touched.

## 1. `SUP-5` (`24GROUND-P39`, HIGH) — found stalled, NOT accepted this pass

`REVIEW-r184` (`9ff425a31`) froze `G-SUP-v/w/x/y/z` RED-at-HEAD per `CONTRACT.md` §14-16 and named the fix
as owed-next, with the certifying mutant explicitly owed at acceptance, not authoring.

On starting this pass the working tree was **dirty**, with no corresponding commit or builder `REPORT`:

```
M api/grounding/support.go       (admitsBlockRelocation: adds `len(rest) >= 2 &&`, comment cites "SUP-5
                                   (24GROUND-P39, CONTRACT.md §14)")
M ops/conductor/DIGEST-20260921.md
```

`ops/conductor/DIGEST-20260921.md` itself records the cause: arc 3's builder and prover passes both exited 0
with **no new commits** (`dirty:2`) at 18:25 — a stalled/incomplete builder round, not a crash signature I can
otherwise diagnose from this side.

I verified the *content* of the uncommitted change on its merits, without altering it:

```
CGO_ENABLED=1 go build ./...                                          # clean
CGO_ENABLED=1 go test -tags gate -count=1 -run TestGSUP -v ./gates/grounding-support/   # 28/28 PASS
sh scripts/citations.sh --check                                       # violations=0
sh scripts/lineage.sh --check                                         # violations=0
```

`G-SUP-v/w/x` now refuse (was: admit), `G-SUP-y/z` still admit, and all 25 frozen `a..u` arms are unmoved —
exactly the shape CONTRACT §16 asks for. The fix is a plausible, well-targeted candidate.

**Why I am not accepting it this pass.** Every prior acceptance in this thread (`r174`, `r177`, `r181`,
`r183`) certified a mutant against a fix the builder had already **committed and reported** — the reviewer's
mutant/`REVIEW` commit never itself carried product code (verified: `e14d7e703`'s diff touches only
`REVIEW-*.md` + `gates/**/mutants/*`, zero lines in `api/`). Folding an uncommitted, unreported change into my
own commit would be the first exception to that, and it would do so for exactly the reason the split exists:
I cannot cite a builder `HOLES` section, cannot know if `go vet`/the wider package suite were run, and cannot
attribute the change to anyone accountable for it in the history. Mechanical correctness against my own
frozen gate is necessary but is not the whole bar this pass has always required. Left untouched, uncommitted,
for the next builder round to finish (commit + `REPORT`) — flagged here so it is not silently redone or lost.

## 2. `24CONF-P17` (MED) — assessed, not gateable as a `gates/<unit>` unit

`r184`'s own "Next" section named this the only other OPEN reviewer-lane finding. I read it fully
(`api/grounding/zz_p17_punctuation_cost_probe_test.go`, `admittedBySBLCarveOut`) before concluding no gate
belongs here:

- The function under fire is **unexported and lives in a `_test.go` file**, in-package (`package grounding`),
  explicitly headed "NOT A GATE" (its own file comment, line 3). `gates/<unit>` tests are a separate package
  under `//go:build gate` that import only the **production** `superconductor/api/grounding` package — they
  cannot see or call an unexported symbol defined in another package's test file, gate tag or not. There is
  no import path from `gates/` to `admittedBySBLCarveOut`.
- It is not a product property in the first place: it is a diagnostic probe's own bookkeeping, run by
  `go test ./api/grounding/...`, never by the shipped binary. The finding's own text confirms the gap is
  **dormant** — the real path (`ChunkBacksClaim` → `numericGuard`) already independently refuses the one
  adversarial pair named (`"470 bar"` vs `"47.3 bar"`).
- Precedent for this exact file: `24CONF-P16`'s fix (`a8a856739`, "name the SBL-1/SBLF-1 exception") edited
  this same probe file directly, as builder work, with no `gates/` unit gating it first — because there was
  none to write. That precedent is consistent with the analysis above, not an exception to it.

**Conclusion:** no `gates/` unit fits this finding's shape. Routing it as direct builder work against the
probe file (adjust `admittedBySBLCarveOut` to call the real `dropsScopeAdjunct`/`dropsFrontedAdjunct` on the
span's content tokens, per the finding's own named fix shape) is correct and requires no reviewer gate ahead
of it. Not filed as a `D-item` — this is an ordinary application of "gates observe product properties via the
public API," not an unratified scope question.

## 3. Nothing else actionable

No other OPEN, unblocked, reviewer-lane HIGH is known (`r184`'s own survey; re-checked `24GROUND-P36`, still
blocked on the two-shape fix-axis choice named in its own row, not newly actionable this pass). Per the
work-selection rule (`ADDENDUM` §4): the only HIGH in the tree that touches reviewer lane at all
(`24GROUND-P39`) is blocked on the builder finishing its own round, not on anything reviewer can do further
right now — named, not worked around.

**Per `docs/03`/this prompt's own §2 Phase D: do not invent work.** Stopping here.
