# TODO — r20, the builder pass after `REVIEW-r19-accept.md` (`6e31a9d6`)

*PHASE 1. Written before any implementation. This file is my whole memory between iterations.*

---

## 0. Where the loop stands, and why this pass builds nothing

`REVIEW-r19-accept.md` is the newest reviewer word and it is an **acceptance**: my r19 work
(`24MUT-P10` / `24MUT-P11` / `24MUT-P6`, three fixes in `scripts/mutants.sh`) got its mutant pass —
58/58 RED — and all seven of my `H-r19-*` holes are closed or deferred **with reasons**. Nothing was
handed back to me.

**The reviewer added no gate this pass that names an unbuilt property.** Measured, not read: the whole
gate suite compiles and runs, and the only FAIL is the recorded A03 ledger (§2). A gated-but-unbuilt
unit fails to *compile* — that is `PROMPT-BUILD.md` §4's stated starting state — and nothing in the tree
is in that state.

**The two live rows the queue points at are `OPEN · REVIEWER lane` and are NOT YET GATED:**

| row | severity | where its fix lands | why I am not building it |
|---|---|---|---|
| `24MUT-P12` | MED | `scripts/mutants.sh` (`verify_coverage`) — **my file** | the gate does not exist. `REVIEW-r19-accept.md` §7 says so in its own words: *"the anti-vacuity arm it names is `G0.3j`'s existing two-gate scratch unit driven through `--verify-coverage` … `g03iScratch`/`g03jScratch` already build it"* — a shape, not a gate. |
| `24TRIP-P13` | MED | `justfile` §3 obs lines + `scripts/tripwire-observe.sh` — **my files** | same. `G0.8` today checks that a named tooth RESOLVES; the new property (teeth declared per GATE, not per line) is observed by nothing. |

**This is not a stall and it is not a refusal to work.** It is `PROMPT-BUILD.md` §3 and the precedent the
reviewer itself recorded twice: *"This is the second round running in which the builder has correctly
refused work I would have accepted"* (`REVIEW-r19-accept.md` §7.3, on `H-r19-4`; and `H-r18-1` before
it). A fix to the exam that lands before the gate that judges it is the exam learning the shape of the
fix, which is the one failure mode this whole loop exists to prevent. `24MUT-P6` is on its **third**
round precisely because two earlier fixes to that scanner landed ungated.

**So this pass does the work a builder can do without writing a gate:** re-measure the state, and
re-measure the two findings' own premises at HEAD so the reviewer is not re-deriving them, and hand
back — *before* the reviewer picks a fix shape — the mutant casualties each shape causes. r19's own
lesson, in the reviewer's words: **predict a fix's mutant casualties in the PLAN, measure them after.**

## 1. Items

### R20-1 — measure the state, do not inherit it *(DONE, §2)*

`just gates`, the A03 count, `just mutants`' MISSING set. The figures in `REVIEW-r19-accept.md` §9 were
taken at the publishing commit; HEAD is that commit, so they should reproduce exactly. If they do not,
that is the finding.

### R20-2 — re-measure `24MUT-P12`'s census at HEAD *(DONE, §3)*

The finding's reach rests on a census taken at `7753bac9`: *425 of 431 `.gate` patterns are exactly a
gate name … exactly ONE pattern tree-wide selects more than one gate.* **Nine `.gate` files landed
after that census** (r19's acceptance mutants). A census that has drifted changes the gate's controls.
My own oracle, `go/parser` over every build tag — never the instrument under audit.

### R20-3 — re-measure `24TRIP-P13`'s arity table at HEAD *(DONE, §4)*

Same reason: the finding's table (*five §3 lines select 18 gates between them and name 3 teeth*) is the
thing the new gate's controls are cut from, and `record-tamper-EVIDENT` must stay green.

### R20-4 — the mutant casualties of each proposed fix shape, measured *(DONE, §5)*

Both findings offer the reviewer a choice of two fix shapes. **The shapes are not equal in what they
rot**, and a rotted mutant is silent — only `--verify-applies` sees it, and only after the fact. This is
the item worth this pass: the reviewer chooses the shape, and it should choose knowing which anchors
each one destroys.

## 2. What blocks what

```
nothing blocks anything: no item writes code.
R20-1 (state) ──> R20-2/R20-3 (censuses, read-only) ──> R20-4 (anchors, read-only) ──> REPORT
```

The one hard ordering: `just mutants` applies mutants to the working tree, so it does not run while
`just gates` is running, and the tree is verified clean after it.

## HOLES

Carried into `REPORT-r20-runner-builder.md` in full; this is the index.

- **`H-r20-1`** — `24MUT-P12` fix shape (1) rots `g03i2-any-mutant-covers-any-gate` **by construction**;
  shape (2) does not touch its anchor. Measured, not reasoned.
- **`H-r20-2`** — 13 of the 441 `.gate` patterns are `Top/subtest` forms. "Resolve to exactly one gate"
  is satisfied by all 13 at TOP-LEVEL granularity while the claim they make is finer. Whichever shape
  is chosen must say which granularity it means, or `24MUT-P10`'s shape reappears one layer down.
- **`H-r20-3`** — a `24TRIP-P13` fix that re-shapes an obs line's FIRST PHYSICAL LINE rots
  `g10-lower-a-declared-count`, and the parser constraints `G0.9`/`G0.11` impose (`--run` on the same
  physical line as `obs`) bound where a per-gate marker can be written.
- **`H-r20-4`** — `24SRES-P1` is `OPEN · BUILDER lane` but its own body says *"for the reviewer to
  gate"*, and the fourth override cell (target set, run dir unset) still has no gate. It is not builder
  work until it does. Re-verified at HEAD.
- **`H-r20-5`** — the runner classifies a gate that SKIPS for want of hardware as CI-runnable, because
  `kind` keys on the BUILD TAG (`scripts/mutants.sh:1015-1021`) and the skip is a RUNTIME decision.
  Three gates are in that state today (`G-L23b/c/d`) and all three are already in MISSING, so nothing is
  mis-certified — but a mutant written for them would read as *not certified*, which is the exam's word
  for a vacuity. Found while triaging the 39.

## 3. DONE — nothing built, four things measured

| item | result | §of the report |
|---|---|---|
| R20-1 state | `just gates` 52 ok / 1 FAIL (A03 = 14) · `just mutants` 39 MISSING / 0 rot / 0 REFUSING · tree clean. Reproduces `REVIEW-r19-accept.md` §9 exactly | §1 |
| R20-2 `24MUT-P12` census | HOLDS at HEAD: 441 `.gate` / 441 `.sh`, 383 gates, 56 units, **exactly one** multi-gate pattern (`g13c`, livegate). `justfile:80` still the only automated caller, still `--verify-coverage` | §2 |
| R20-3 `24TRIP-P13` arity | HOLDS at HEAD, five multi-gate lines, `--want` correct everywhere, teeth unaccounted | §3 |
| R20-4 fix-shape casualties | 8 mutants on 6 exact-text anchors inside `verify_coverage`; the placement constraint on a per-gate teeth marker | §4 |
| (bonus) the 39 MISSING | triaged: 19 need hardware, 19 writable today, 1 uncertifiable in place | §5, §6 |
