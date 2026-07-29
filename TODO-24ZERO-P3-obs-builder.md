# TODO — the `obs` line owed for `declaredIndex` #23 (24ZERO-P3's per-round observer)

**Round opened at `abe57c2`** (`REVIEW-24ZERO-P3-accept.md`). 24ZERO-P3 was ACCEPTED, 13/13 mutants RED.
The acceptance landed the reviewer's declaration and left exactly one action to this builder.

---

## PHASE 1 — gap analysis

### What the round is

`REVIEW-24ZERO-P3-accept.md` §5: `gates/D0/g10_tripwire_membership_test.go`'s `declaredIndex` grew entry
**#23** —

```go
{label: "zeroize-destroys-the-WORKING-PLAINTEXT (§3 #1): ShredCorpusFile, WorkingPlaintextGone", want: 6, sec3: 1,
    run: "TestGPT[abcdef]_", pkg: "./gates/zeroize-plaintext/"},
```

— and **no `obs` line in the justfile's `tripwire` recipe answers it**. That is the mechanism in its
designed order, third round running: a builder may not add an `obs` line the reviewer has not declared
(G0.10 `smuggled-in`), so the declaration lands first and the exam stays RED until the observation exists.

**MEASURED at `abe57c2`, before any edit** (`go test -tags gate -count=1 -p 1 ./gates/D0/`):

```
--- FAIL: TestG10_EverySection3TripwireHasALine
    G0.10 FAILED: the tripwire index no longer matches the reviewer's declaration:
      the recipe makes NO observation for declared tripwire
      "zeroize-destroys-the-WORKING-PLAINTEXT (§3 #1): ShredCorpusFile, WorkingPlaintextGone"
      — and it carries PROMPT-PROVE §3 #1, the seal fails closed
```

and downstream of it, G0.3c's three `g10-*` mutants report **INCONCLUSIVE** (`g10-delete-a-tripwire-line`,
`g10-drop-the-parked-sec3-entry`, `g10-lower-a-declared-count`) — an already-red gate certifies nothing.
Both REDs are the ones the review names as INTENDED.

### What is NOT this round

- **No new unit.** `BUILD-QUEUE.md` Q1–Q4 are all landed and converged ("do not rebuild"); every un-built
  `gates/` directory belongs to a NOT-QUEUED (operator-deferred) item.
- **`24SBOX-P1`, `24SWEEP-P1`, `24CANARY-P1`, `24SCRATCH-P1`, `H-pt-1`, `H-pt-2`, `H-pt-3`, `H-runner-1`** —
  every one is REVIEWER-lane or reviewer-owned per `REVIEW-24ZERO-P3-accept.md` §6 / §9. No builder can open
  them, and opening one by writing a gate for it is the failure mode this loop exists to prevent.

---

## PHASE 2 — the work, in order

| # | item | blocks | state |
|---|---|---|---|
| **B0** | Re-measure `--want` rather than copy it from the review | B1 | **DONE** — `sh scripts/tripwire-observe.sh --label probe --want 6 --run 'TestGPT[abcdef]_' --pkg ./gates/zeroize-plaintext/` → `green (6/6 EXECUTED this round)`, exit 0. `G-PT-d`'s three subtests do not count; `--want 9` would have been wrong. |
| **B1** | Write the `obs` line, verbatim to the declaration: label, `--want 6`, `--run 'TestGPT[abcdef]_'`, `--pkg ./gates/zeroize-plaintext/`, **unconditional, no `--skip`** | B2 | **DONE** |
| **B2** | `--teeth 'g-pt-a-a-survivor-is-reported-as-a-shred'` — verify the named mutant exists **in this unit's own** `mutants/` (G0.11 reds on teeth borrowed from another unit) | B3 | **DONE** — `gates/zeroize-plaintext/mutants/g-pt-a-a-survivor-is-reported-as-a-shred.{sh,gate}` both present. |
| **B3** | `--run` on the **same physical line** as the `obs` call (G0.9 keys on the row's first column) | B4 | **DONE** |
| **B4** | `just tripwire` — the line prints, and the deterministic subset is still GREEN | B5 | **DONE** |
| **B5** | `go test -tags gate -count=1 -p 1 ./gates/D0/` — G0.10 green, G0.3c's three `g10-*` mutants back from INCONCLUSIVE to RED | B6 | **DONE** |
| **B6** | `just gates` — RED in exactly ONE place (`antipattern` A03 = 14, the standing ledger) | — | **DONE** |

## Constraints held

- The `obs` line is justfile bookkeeping, not `gates/`. Nothing under `gates/` is touched this round —
  not `declaredIndex`, not a CONTRACT change-log row, not a comment.
- `git add` by explicit path. `git add -A` has swept the reviewer's untracked gates into a builder commit
  twice, and there are four untracked `drive-unmanned-*.log` files sitting in the tree right now.

## HOLES

### `H-obs-1` — `--want 6` is measured today and nothing re-measures it when the gate file changes

`G0.10` compares the recipe's `--want` against `declaredIndex`'s, and `tripwire-observe.sh` reds if fewer
than `want` top-level tests EXECUTE. Both are satisfied by 6 while `gates/zeroize-plaintext` has six
top-level `TestGPT[abcdef]_` tests. Adding `TestGPTj_` to the a–f range would make the round observe seven
and claim six, and **nothing objects** — the observer's check is `executed >= want`, not `==`. Not this
round's fix and not the builder's file; recorded because the same arithmetic now appears on 23 lines.

### `H-obs-2` — the selection stops at `f`, and the reason is worth keeping visible

`G-PT-g/h/i` are the three gates that run on a real `/Volumes/sc-*` — including `G-PT-h`, the gate for the
defect class the exam could not see (`Zeroize` returning `nil` unconditionally). They are excluded from the
line **because including them would force `--skip unreachable` onto it**, which is 24SEAL-P4's escape token.
So the round's strongest observers of this unit are the ones the round does not claim. That is the right
trade and the review argues it explicitly (§5), but the consequence is that a regression in `G-PT-h` is
invisible per-round on a host with hdiutil, where it would in fact run. Reviewer's, if anyone's.
