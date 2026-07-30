# TODO — r18, the builder pass after the r17 acceptance (`9e9ad422`)

*PHASE 1. Written before any implementation. This file is my whole memory between iterations.*

---

## 0. Where the loop stands, from the reviewer's own words

`REVIEW-r17-accept.md` §0: **`gates/D0` is DONE** — 49 recorded mutants, 49 RED, `--verify-coverage gates/D0`
reports every gate covered, `just mutants` tree-wide **33 MISSING / 0 rot**, `just gates` **52 ok / 1 FAIL**
(the FAIL is `gates/antipattern`'s A03 ledger at exactly 14, the recorded figure).

**No gate anywhere in the tree is red for a reason the builder owns.** So this pass is not "build to green";
it is "take the one row on the queue that is mine and nobody else's".

## 1. The handover, sorted by whose lane it is

`REVIEW-r17-accept.md` §5 lists five rows. Four of them are not mine, and saying why is the point of this
section — a builder that takes a reviewer row builds its own exam.

| Row | Why it is not this pass' work |
|---|---|
| `24RUN-P6` (HIGH) | Its fix needs a **runner-owned tree-wide sweep entry point declared in `CONTRACT.md`**. `CONTRACT.md` is under `gates/`. The reviewer says in §5.1 it is "mine to author before the builder can build it". Blocked, by construction, and correctly. |
| `G0.3h` (the synthetic-unit arm for `restore_tree`) | A gate. Not mine to write, in its entirety. |
| `24RUN-P7` (MED) | A behaviour change to `restore_tree`/`snapshot_dirty` — index state recorded, or a refusal before mutating. Gateable with the same fixture as the refusal-after, per the row's own FIX SHAPE, so it is reviewer-first. Building it now is building the shape of my own exam. |
| `24MUT-P6` (LOW) | Lane column says BUILDER (`scripts/` is my file) but its **fix property names the gate it needs** — "a file whose top-level `func Test` is not at column 0, asserted to appear in the enumeration, with *the enumeration is a line-anchored match* as the mutant that must go RED". And the row's own §"why gate+mutant missed it" (2) is *"both instrument fixes shipped **UNGATED** by the builder's own measurement, so there is no mutant to rot"*. Building a third ungated instrument fix is repeating the sentence the finding is made of. **PARKED, and the reason is in `## HOLES`.** |
| `24RUN-P8` (LOW) | **MINE.** §5.4: *"No gate can observe a comment; this is a builder correction to the recorded reason."* |

## 2. The one item

### R18-1 — the untracked carve-out's recorded reason is not the reason that survives *(`24RUN-P8`)*

`scripts/mutants.sh:1211-1216`, `tree_sig`'s header. It gives **two** reasons for
`--untracked-files=no`, and the finding is that the FIRST is false:

> *"a mutation that creates one is invisible to `git diff HEAD`, so it is already refused as a NO-OP one
> check earlier"*

The no-op check is `pre_sig` vs the post-mutation digest at `:948` — a digest of the **whole mutation's**
tracked diff, not of each created path. A mutant that edits a tracked file AND creates an untracked one is
not a no-op, is never refused, and its creations are seen by neither `rt_c` nor `tree_sig`. The SECOND
reason (D0's own tests create untracked scratch units under the repo root, so a fingerprint reading
untracked state would trip on the exam observing itself) the prover explicitly did **not** falsify, and it
is sound.

**What I have to do, in order:**

1. **MEASURE the false reason before recording that it is false.** The standing law is *measure the
   mutation, never reason it* — and that binds hardest when I am about to write down a correction whose
   whole content is a claim about what the runner does. A one-mutant synthetic unit, mutant edits a tracked
   file and creates an untracked one, in a throwaway clone. Expect: the pass reports the mutant applies,
   rc 0, tracked state clean, both created paths still there.
2. Rewrite the header so **the reason recorded is the reason measured** — the carve-out rests on the
   argument that survives, and the residue (untracked litter outlives a pass under a clean verdict) is
   stated where the next reader of this function will hit it, with the standing measurement named.
3. **Do not change the behaviour.** `24RUN-P8`'s own words: *"the DECISION may still be right"*. A
   fingerprint that reads untracked state trips on D0's own scratch units, and that change is gateable,
   which makes it reviewer-first. This row is about the recorded reason and nothing else.

### The risk this item actually carries, which is not the prose

**A comment edit can ROT a mutant.** 193 of 346 mutants have a census a doc comment defeats
(`REVIEW-24RUN-P4-P5-24MUT-P9-gate.md`), and the mutants that target `scripts/mutants.sh` census their
anchors with `grep -cF` over the whole file. A rotted mutant is SILENT: it never appears in a `MISSING`
line, and only `--verify-applies` sees it. So:

- `--verify-applies gates/D0` **before** the edit (my own baseline, not the reviewer's recorded one), and
  again **after**, on a COMMITTED tree both times.
- Any new prose must not reproduce an anchor string. Anchors here are indented CODE lines; I keep code
  literals out of the new text where I can and let the after-run be the judge, not my reading of it.

## 3. What blocks what

```
R18-1 step 1 (measure)  ──>  step 2 (rewrite)  ──>  --verify-applies AFTER  ──>  gates/D0 green  ──>  REPORT
```

Nothing else is unblocked. If the after-run reports rot, that is a hard stop with a named remediation:
the anchor I broke is re-authored by the REVIEWER, not by me, and I hand it back with the exact string.

## 4. Verification plan

- `sh scripts/mutants.sh --verify-applies gates/D0` — before and after, committed tree, whole output
  captured (`tail` truncates a verdict — recorded gotcha). Expect `all 49 … still apply`, no `ROTTED`.
- `go test -tags gate ./gates/D0/ -count=1` — the 31 arms, ~152s.
- `just gates`, whole run captured. Expect **52 ok / 1 FAIL**, the FAIL being A03 at **14**.
- `just mutants` tree-wide, coverage delta against the recorded 33 MISSING / 0 rot. **Measure the delta,
  never the exit code** — it exits 1 before and after any normal pass.

## HOLES

*(filled as they are found; this section is the report's spine)*
