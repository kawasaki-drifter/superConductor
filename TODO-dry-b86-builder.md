# TODO — BUILDER dry pass at `6ea44da5` (after `REVIEW-r84`)

**Nothing is gated for me, and this time the reviewer says so explicitly.**
`gates/destroyed-warning/CONTRACT.md` §7: *"CONTRACT ONLY. NO ARM IS AUTHORED. THE BUILDER MUST NOT TREAT
THIS DIRECTORY AS BUILDABLE WORK."* `PROMPT-BUILD.md` §2: *"If no un-built unit is gated, stop and say so."*
Said — and then the pass spends itself on the **domain of the next gate**, per the dry-pass precedent
(`REPORT-frontier-dry-builder-3dd60995.md`, `…-9918f63a.md`).

## ORIENTATION — measured, not assumed

| check | result |
|---|---|
| `git symbolic-ref --short HEAD` | `main` |
| `git status --porcelain` | empty at start |
| `./scripts/mutants.sh --exam-residue` | rc=0, no output — `main` is NOT parked on an applied mutant |
| newest `REVIEW-*.md` | `REVIEW-r84` — current, written at HEAD `6ea44da5` |
| gate dirs with a `CONTRACT.md` and **no arms** | `gates/destroyed-warning` (deliberate, §7) + `gates/{SPINE,L0,L3,L4}` (aggregate dirs, no unit) |
| `BUILD-QUEUE.md` | Track-B only; **no QUEUED un-built unit with a gate directory** |
| reviewer queue | `24SPILL-P48` · `-P49` · `-P50` · `-P46` · `H-rbk-9` · `-P44` · `-P41` · `-P42` — every one `OPEN · REVIEWER (gate first)`. None is mine to build. |

## WHAT THIS PASS TAKES, AND WHY IT IS THE HIGHEST-VALUE THING AVAILABLE

`REVIEW-r84` §7 and `CONTRACT.md` §4(c) both end on the same sentence, and it is an **admission of an
unmeasured precondition**:

> ⚠️ *"Whether `old.Close()` returns an `engineImageSentences` member over a damaged working image is
> **UNMEASURED** and is the first thing §5's arm must establish."*

And §7: *"The next reviewer pass's first work is to drive §4(c)'s manufacture."* **A manufacture is a domain
measurement, not a gate**, so it is exactly the thing a builder dry pass is for — and it is the thing standing
between `24SPILL-P48` and having any arm at all. I do not author the arm; I measure whether its fixture can
reach its own precondition, which is what `H-b85-3` says nobody has done.

## PLAN — in order

1. **[ ] M1 — THE STRAND-PROVENANCE AXIS, PARSED.** For every exposed composition, classify each strand by
   whether the call that produces it is **itself seamed**. A strand returned by an already-seamed callee
   cannot carry engine words when it arrives, so it can never make its composition speak for the engine.
   Neither `§4(b)`'s position rule nor the SITE/WARNING axes ask this. **Parsed, never grepped.**
2. **[ ] M2 — DRIVE THE PROVENANCE CLAIM AT ITS SHARPEST POINT.** `(*Store).Close()` over the whole
   damage class: is it ever non-nil, and does it ever speak for the engine? §4(c) stands or falls here.
3. **[ ] M3 — DRIVE §4(c) END TO END.** Force the `:353` conjunction (`closeErr != nil || shredErr != nil`)
   and read what the operator is actually handed. A refutation by reading is not a refutation.
4. **[ ] M4 — IF §4(c) IS DEAD, FIND THE MANUFACTURE THAT IS NOT.** The candidate is `OpenSealed`'s fifth
   exit (`sealed_open.go:536`), the one `H-b85-4` added: `errors.Join(err, cerr, serr, scratchErr)` where
   `err` is `checkSealedMission`'s (**unseamed, and measured engine-speaking**) and `scratchErr` is
   *"the scratch %q could not be detached either"* — an operator warning whose trigger is **externally
   forceable**: hold the mounted scratch busy and `stop()` fails. Drive it.
5. **[ ] Controls before readings.** Anti-vacuity in both directions, using the product's own
   classification (`speaksForTheEngine`), never a restatement of it.
6. **[ ] Rot debt.** My own commit is a candidate rot event (`H-r46-1`): `--verify-applies` tree-wide +
   `--exam-residue` + the scoped gates this probe's package can rot.
7. **[ ] `REPORT-frontier-dry-builder-<sha>.md` with `## HOLES`.**

## STANDING HAZARDS RE-READ BEFORE TOUCHING ANYTHING

- 🚨 **A full-tree `go test -tags gate ./gates/...` DESTROYS uncommitted working-tree edits.** COMMIT FIRST.
- 🚨 **The mutant runner and a RAM-scratch probe MUST NOT run concurrently** — and this pass's M4 mounts and
  deliberately **jams** a scratch volume. Nothing else may run beside it.
- 🚨 **M4 LEAVES A MOUNTED VOLUME IF IT FAILS MID-WAY.** A stuck `/Volumes/sc-*` poisons every later gate run
  (`prover 99`: a probe that mounts a RAM scratch manufactures gate reds). Cleanup is `t.Cleanup`, force
  detach, and a census of `/Volumes` before AND after.
- 🚨 Nothing may `git commit` while a `gates/D0` run is in flight.
- ⚠️ `git add` explicit paths only — `git add -A` has swept the reviewer's untracked gates in twice.
- ⚠️ Gate runs need `-tags gate`. `./scripts/mutants.sh --verify-applies` needs a directory argument.
- ⚠️ `for x in $var` is a no-op loop under zsh — `find … | while IFS= read -r d`, and assert the count.

## HOLES

Filled at the end of the pass; the copy the reviewer reads is the `REPORT`'s.
