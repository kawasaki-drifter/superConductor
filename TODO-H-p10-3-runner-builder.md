# TODO — builder round 11, over reviewer HEAD `e575a185`

*Written PHASE 1, before any implementation. `docs/03` §5.*

---

## 0. THE ROUND HAS NO GATED PRODUCT WORK, AND THAT IS THE FIRST FINDING

`REVIEW-24COST-P2-24STAGE-P8-accept.md` **ACCEPTS** last round and **gates nothing new**. Measured, not read:

```
$ git log --oneline -5
e575a185 reviewer: REVIEW — 24COST-P2/P3 + 24STAGE-P8 + CITE-3 ACCEPTED ...
59264dd6 reviewer: CITE-3 mutants ...                 (mutants only)
68731c67 reviewer: H-r10-5 fixed + three contract amendments ...   (a gate CHANGE + CONTRACT prose)
46fc5626 reviewer: the mutant pass ...                (mutants only)

$ git show --stat 68731c67 59264dd6 46fc5626 e575a185 | grep 'gates/.*_test.go'
gates/bounded-read/g_br_scratch_test.go   (H-r10-5: G-BR-b/c mission ids — a CHANGE, not a new gate)
```

Every prover row is appended `OPEN · REVIEWER lane`, and the reviewer's pass is where a row becomes a frozen
obligation + a RED gate the builder builds to. That happened for `24COST-P1` (`06ed5d66`/`076fa5a4` gated →
`cf6365e1`/`ce3dc504` built) and for `24COST-P2`/`P3`/`24STAGE-P8` (`26fec860` gated → `ce3dc504` built). It
has **not** happened for prover pass 45's four rows:

| row | sev | gate at this HEAD | measured |
|---|---|---|---|
| `24COST-P4` — `ReadWhole`'s fifo refusal is UNREACHABLE, the boot path HANGS | **HIGH** | **none** | `grep -rln 'Mkfifo\|O_NONBLOCK' gates/` returns only the two DESTRUCTION units (`zeroize-staging`, `zeroize-plaintext`). No read-side fifo fixture exists — exactly as the row says. |
| `24GUARD-P1` — `HasPrefix(text,"safe")` classifies `"Safety: … violates policy S1"` SAFE | **HIGH** | **none** | no gate in `gates/guard-output/` drives a verdict STRING; every deterministic gate substitutes `gateGuardModel{alive, safe bool}`. |
| `24COST-P5` — two unbounded `io.ReadAll(resp.Body)` | MED | **none** | `gates/bounded-read`'s only lever is `brPlantSparse`, a regular FILE. |
| `24COST-P6` — `ReadWhole` costs 2.06× the bound that admitted the artefact | LOW | **none** | `G-STG-t`/`G-STG-u` measure the REFUSAL; nothing measures an ADMISSION. |

**So I do not build them.** *A unit built before its gate exists is a unit whose gate learns its shape* —
and `24COST-P4`'s fix property (3) (*"the scratch teardown holds for an invocation that never returns at
all"*) is precisely the kind of property whose gate must be authored blind, or it will be authored to fit
whatever I wrote. Parked and logged as `H-r11-1`, with what the reviewer needs to do next.

**Second thing, and it is why the routing failed rather than why the work is hard:** rows 157–160 of
`OPEN-FINDINGS.md` have an **EMPTY Status cell**. Every other prover row in the file carries
`*OPEN · REVIEWER lane — prover pass N, HEAD x, RUN not READ*`, and the file's own rules say *"Every `OPEN`
row carries its lane"* and *"the row's lane decides who does the work"*. Four rows, two HIGH, are in no lane.
`H-r11-2`.

## 1. WHAT IS UNBLOCKED AND MINE — the instrument

`scripts/` is the builder's file (`docs/03` §3; precedent `d2d04eeb`, the `scripts/` half of `H-r9-7`). The
reviewer handed back one item explicitly and two more stand from three earlier reviews:

| # | item | source | why now |
|---|---|---|---|
| **1** | **`--verify-coverage <treeroot>` reports SUCCESS over a rotted tree** | `H-p10-3`, reviewer §7 — *"It is `scripts/`, so it is the builder's"* | `docs/03` §3 makes this the mechanism for *done*, and **the reviewer's own baseline for this acceptance was measured with it and reported success over three known rots.** Reachable by typing the obvious argument. |
| **2** | **`verify_coverage` counts `func Test` declared inside raw-string literals** | `F-fd-2`, standing since `a027d83`, recorded STANDS by `REVIEW-24TRIP-P7-P8-P9`, `REVIEW-24TRIP-P10` §4 and two `REPORT-frontier-dry-*` | its stated live-condition — *"live the moment the per-GATE form generalises"* — **has been met**: `F-vc-1` (2026-07-29) deleted the `gate_count -eq 1` condition, so the per-GATE scanner now runs in every directory. |
| **3** | `verify_coverage`'s fallback comment records *"all 18 single-gate-file dirs"*; measured 32 | `F-fd-3`, same three reviews | the number is the recorded evidence for a landed change, and comments are not evidence — but a wrong one is worse than none. |

### Item 1 — MEASURED FIRST (this HEAD, before any edit)

```
$ sh scripts/mutants.sh --verify-coverage gates
  all gates in gates have a recorded mutant that still applies      EXIT=0
$ sh scripts/mutants.sh --verify-coverage ""
  all gates in  have a recorded mutant that still applies           EXIT=0
$ sh scripts/mutants.sh --verify-coverage gates/does-not-exist
  all gates in gates/does-not-exist have a recorded mutant …        EXIT=0
```

**The class is wider than `H-p10-3` records it.** The reviewer found the tree-root case; the same hole
answers COVERED for **a directory that does not exist**, which is what a MISSPELLED UNIT NAME is. A green
light for `gates/zeroise-staging` is the same defect with a shorter path to it.

Mechanism: `verify_coverage` globs `${gates_dir}/g*_test.go`; at a tree root or a typo it matches nothing, so
`gate_count=0`, the per-gate loop never executes, `missing` stays empty, and the function falls through to its
success line. `coverage_and_rot` then skips `verify_applies` too, because `<treeroot>/mutants` does not exist.
**A directory containing 54 units judges as one unit containing zero gates.** The function already carries the
correct rule for exactly this shape one level down — *"A directory this cannot enumerate gates from must NOT
be reported covered by a rule whose entire premise is enumerating them"* — and it is applied to the
zero-`func Test` FILE and not to the zero-gate-FILE DIRECTORY.

Fix property: **a directory the check cannot enumerate gates from is REFUSED, never reported covered**, with
a diagnosis that says which of the three states it is in (empty argument / no such directory / a directory of
units rather than a unit) and, for the tree-root case, names the target that does the right thing.

Blast-radius check, MEASURED before writing a line: `just mutants` walks
`find gates -name 'g*_*.go' -not -path '*/mutants/*' -exec dirname` → **54 dirs, every one of which holds at
least one `g*_test.go`** (loop run, zero hits for the no-test-gate case). So the refusal cannot fire on any
directory the loop's own target passes it. `G0.3b`'s scratch holds `g99_synthetic_test.go` → one gate file →
unaffected in both halves. `G0.3c`/`G0.3d` use `--apply-all`/`--apply`, not this path.

### Item 2 — MEASURED FIRST, and it is LATENT, not live

AST truth vs the scanner, all 143 `g*_test.go` files in the tree (throwaway `go/parser` program):

```
MISMATCH gates/D0/g03d_runner_baseline_test.go  grep=4 ast=1  id="g03d"
… and nothing else.
```

`g03d` writes a whole synthetic gate package as a raw-string literal, so `TestA01Sound`, `TestA02AlreadyRed`
and `TestA03Skips` are counted as gates of `gates/D0`. **It is masked today** and I checked why rather than
assuming: the file's name carries an id (`g03d`), so `id_evidence` finds `mutants/g03d-*.sh`, the primary
match short-circuits, and the per-GATE scanner never reads the file. The mask is one rot deep — if either
`g03d` mutant stops applying, the file falls through to the per-GATE scan and the unit reports MISSING for
three gates **that do not exist**, in the same line as one that does. A coverage check that cries wolf gets
its output skimmed; that argument is already written in this function, at `F-vc-1`.

**Direction matters and it decides the fix.** Phantom names can only ADD to `uncovered` (a false ACCUSATION).
A scanner that mis-tracks state can SKIP a real declaration (a false COVER), which is strictly worse. So a
naive backtick-parity tracker is not admissible: **measured**, `gates/retraction/g_ret_sweep_test.go` contains
`"```"` inside an ordinary double-quoted string and `gates/D0/g09_finding_routing_test.go` has an unpaired
backtick in a comment; a parity tracker ends both files in the wrong state. Either the scanner is a real Go
lexer over comments / interpreted strings / raw strings, verified to agree with the AST on all 143 files, or
this item does not land. **Un-landable-as-specified is an outcome I record, not one I route around.**

## 2. ORDER

1. Item 1 (live, load-bearing, the reviewer's own false success).
2. Item 2 — only if the scanner agrees with `go/parser` on 143/143 files; else park with the measurement.
3. Item 3 (one number).
4. `REPORT-*.md`: `H-r11-1` (four rows ungated — what the reviewer must author, per row), `H-r11-2` (four
   rows with no lane), plus whatever items 1–3 leave behind.

**Every check I write gets probed against a real violation before its green is trusted** — for item 1 that
means a rotted tree measured through the tree-root argument, not a reasoned claim that it would now fail.

---

## OUTCOME (measured, 2026-07-30)

**All three items DONE, plus the caller half of item 1 that the plan had not identified.**

| | |
|---|---|
| item 1 `H-p10-3` | `212ff450` — refusal on a tree root / a typo / an empty argument, exit **2**. Proved on a rotted tree in a clone: OLD tree-root **exit 0 "all gates covered"** vs NEW **exit 2 REFUSED**, unit path byte-identical. |
| item 1, caller | `8df40fdb` — `just mutants` counts a REFUSAL apart from a FINDING (otherwise the distinct exit code was decorative). Measured on a clone carrying an unenumerable unit. |
| item 2 `F-fd-2` | `c0107dbb` — a five-state Go lexer, **143/143 agreement with `go/parser`**, six adversarial probes, and the naive parity form MEASURED failing in the false-COVER direction on two real files in this tree. Landed, not parked. |
| item 3 `F-fd-3` | same commit — **33**, not 18, of 54 dirs. |
| `just gates` | **52 ok / 1 FAIL** (`antipattern`, A03 = **14**, item for item the recorded ledger) |
| `just mutants` | 0 ROT · 7 MISSING · **0 REFUSING** · `MISSING` set **byte-identical** to a baseline clone at `e575a185` |
| `gates/D0` | **ok** after each of the two changes (114.8s, 116.6s) |
| product code | **untouched.** Not one non-gate `*.go` file changed this pass. |

**And both landed properties are UNGATED, measured as two self-mutants rather than assumed** — reverting
either leaves `gates/D0` **ok**. That is `H-r11-5` and it is the report's most important line.

## HOLES

- **`H-r11-1`** — prover pass 45's four rows (`24COST-P4` HIGH, `24GUARD-P1` HIGH, `24COST-P5`, `24COST-P6`)
  are **ungated**. Not buildable by me. Two are HIGH and one HANGS the boot path under launchd `KeepAlive`.
- **`H-r11-2`** — those same four rows carry **no lane** in `OPEN-FINDINGS.md` (empty Status cell) where all
  ~40 earlier prover rows carry one. The lane is the routing mechanism; the file's own rules say confusing
  Status-ownership with WORK-ownership stalls the loop, and it has a MEASURED precedent for exactly that.
- **`H-r11-3`** — `--verify-coverage <nonexistent>` reports COVERED (item 1's widened class). Recorded
  separately from `H-p10-3` because the reviewer's row names only the tree root.
- **`H-r11-4`** — `F-fd-2`'s live-condition is met and the population is exactly one file, masked by one
  `id_evidence` hit. See item 2.
