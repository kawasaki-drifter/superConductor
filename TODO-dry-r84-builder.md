# TODO — BUILDER dry pass at `3dd60995` (after the `gates/sealed-exit-seam` acceptance)

**Nothing is gated for me.** `gates/sealed-exit-seam` is GREEN at HEAD including `G-SXS-e`, the arm the
acceptance added; every other `gates/<unit>/` directory carries mutants, i.e. has been built and accepted.
`PROMPT-BUILD.md` §2: *"If no un-built unit is gated, stop and say so."* Said — and then, per the dry-pass
precedent (`REPORT-frontier-dry-builder-9918f63a.md`), the pass spends itself measuring the **domain of the
next gate**, because that is the only moment the domain is cheap.

## ORIENTATION — measured, not assumed

| check | result |
|---|---|
| `git symbolic-ref --short HEAD` | `main` |
| `git status` | clean at start |
| `./scripts/mutants.sh --exam-residue` | rc=0, no output — `main` is NOT parked on an applied mutant |
| `go test -tags gate ./gates/sealed-exit-seam/` | **`ok 82.150s`** — all five arms, `G-SXS-e` included |
| newest `REVIEW-*.md` | `REVIEW-r83` — **STALE at HEAD**: it describes the gate as RED and names the builder's next unit as `gates/sealed-exit-seam`, which was built (`43c5e069`), repaired (`db2dfa30`) and ACCEPTED (`3dd60995`) after it was written. The acceptance wrote no `REVIEW-*.md`. Logged as `H-b85-1`. |
| `BUILD-QUEUE.md` | Track-B only; no QUEUED un-built unit with a gate directory |
| reviewer queue (`OPEN-FINDINGS`) | `24SPILL-P48` · `-P49` · `-P50` · `-P46` · `H-rbk-9` · `-P44` · `-P41` · `-P42` — **every one of them `OPEN · REVIEWER (gate first; then BUILDER)`.** None of them is mine to build. |

## PLAN — in order

1. **[ ]** Choose the measurement. Head of the reviewer queue is **`24SPILL-P48`**: the seam at
   `sealed_open.go:148` **replaces** an error the appliance had already composed facts into, so the fix
   DESTROYS the recover limb's unwinding report. The prover measured **one destroyed fact at one exit**.
   The question a gate must be frozen over is whether that is a class — and the builder wrote these eleven
   seam call sites, so this is the cheapest hour anyone will ever spend on it.
2. **[ ]** The instrument. `engineWordsWithheld` keeps the pre-seam error as its `cause`, so **the destroyed
   message is recoverable verbatim from the returned error** — no product edit, no restatement, no second
   run. Nothing to infer.
3. **[ ]** The discriminator, and it must be mechanical. A `%w` chain is ONE event described at rising
   altitude (replacing it is the seam's whole point); an `errors.Join` composes **independent** facts about
   **different events** (the shred, the detach, the unwinding). Detect it by the `Unwrap() []error`
   interface — never by parsing text.
4. **[ ]** The SITE axis is a class: `go/parser` over the package for every `withheldEngineWords` call site;
   each must be driven or excluded with a reason. **Never a grep** (r79: a grep cannot tell code from prose).
5. **[ ]** Three controls, all driven and read: benign (no destruction manufactured) · join (the detector
   bites) · `%w` chain (the detector discriminates). Anti-vacuity inside the probe, not beside it.
6. **[ ]** Run over the whole damage class, commit, report.
7. **[ ]** Rot debt: my own commit is a candidate rot event (`H-r46-1`). `--verify-applies` tree-wide,
   `--exam-residue`, and the scoped gates over the units this probe's package can rot.

## STANDING HAZARDS RE-READ BEFORE TOUCHING ANYTHING

- 🚨 **A full-tree `go test -tags gate ./gates/...` DESTROYS uncommitted working-tree edits** (measured twice
  last pass; `git status` clean afterwards). **COMMIT FIRST, THEN SWEEP.**
- 🚨 Nothing may `git commit` while a `gates/D0` run is in flight.
- 🚨 The mutant runner and any RAM-scratch probe must not run concurrently.
- ⚠️ `git add` explicit paths only — `git add -A` has swept the reviewer's untracked gates in twice.
- ⚠️ Gate runs need `-tags gate`.

## HOLES

See `REPORT-frontier-dry-builder-3dd60995.md` `## HOLES` — that is the copy the reviewer reads.
