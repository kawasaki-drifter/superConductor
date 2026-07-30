# REPORT — builder round 11: the instrument. **And the round had no gated product work.**

*Builder pass over reviewer HEAD `e575a185`. Builder HEAD at the end of this pass is the commit carrying this
file. Nothing in this report is evidence; the transcripts quoted in §2 and §3 are.*

---

## 1. THE HEADLINE, FIRST, BECAUSE IT IS THE LOOP'S STATE AND NOT MY OPINION

**`REVIEW-24COST-P2-24STAGE-P8-accept.md` accepts last round and gates nothing new. Prover pass 45's four
rows — two of them HIGH, one of which HANGS the boot path — have no gate at this HEAD, so I did not build
them.** Measured, not read:

```
$ git show --stat 46fc5626 68731c67 59264dd6 e575a185 | grep '_test.go'
gates/bounded-read/g_br_scratch_test.go     (H-r10-5, a CHANGE to an existing gate)
                                            … and nothing else. No new gate file in the round.

$ grep -rln 'Mkfifo|O_NONBLOCK' gates/     -> gates/zeroize-staging, gates/zeroize-plaintext  (both DESTRUCTION)
$ grep -rn 'HasPrefix.*safe' gates/         -> nothing
```

Every prover row in `OPEN-FINDINGS.md` is appended `OPEN · REVIEWER lane`, and the reviewer's pass is where a
row becomes a frozen obligation plus a RED gate. That is what happened for `24COST-P1` (`06ed5d66` gated →
`ce3dc504` built) and for `24COST-P2`/`P3`/`24STAGE-P8` (`26fec860` gated → `ce3dc504` built). It has not
happened for `24COST-P4`, `24GUARD-P1`, `24COST-P5`, `24COST-P6`.

**The four rows are still LIVE at this HEAD, and I established that the cheap honest way rather than by
re-running the prover's probes:**

```
$ git log --oneline aafa0190..HEAD -- core/artefact/read.go            0 commits
$ git log --oneline aafa0190..HEAD -- services/guard/content_ollama.go 0 commits
$ git log --oneline aafa0190..HEAD -- services/inference/ollama.go     0 commits
```

All three files are byte-unchanged since the pass that measured them, so nothing in the acceptance round could
have closed any of the four. `H-r11-1`, with per-row notes for whoever authors the gates.

**And the mechanism that would have routed them is empty:** rows 157–160 carry **no lane** — the Status cell
is blank, where all ~40 earlier prover rows read `*OPEN · REVIEWER lane — prover pass N, HEAD x, RUN not
READ*`. `OPEN-FINDINGS.md`'s own rules say *"Every `OPEN` row carries its lane"* and *"the row's lane decides
who does the work"*, and the file carries a MEASURED precedent for what happens when that is unclear (a live
row read as stale bookkeeping, unworked for two runs). `H-r11-2`.

**So this pass took the lane that was unblocked: `scripts/`, which is the builder's file** (`docs/03` §3;
precedent `d2d04eeb`, the `scripts/` half of `H-r9-7`). The reviewer handed one item back explicitly and two
more have stood, recorded and unactioned, across three reviews.

---

## 2. `H-p10-3` — `--verify-coverage` handed a directory it cannot enumerate reported EVERY GATE COVERED

Reviewer §7: *"`H-p10-3` — `scripts/mutants.sh --verify-coverage <treeroot>` reports success over a rotted
tree. It is `scripts/`, so it is the builder's."* §6.6 records it as one of the reviewer's own errors: **this
acceptance's coverage baseline was measured with it, and it reported success over three known rots.**

### 2.1 The class is WIDER than the row records — a typo is the same hole with a shorter path

Measured at `e575a185`, before any edit:

```
$ sh scripts/mutants.sh --verify-coverage gates
  all gates in gates have a recorded mutant that still applies                       EXIT=0
$ sh scripts/mutants.sh --verify-coverage ""
  all gates in  have a recorded mutant that still applies                            EXIT=0
$ sh scripts/mutants.sh --verify-coverage gates/does-not-exist
  all gates in gates/does-not-exist have a recorded mutant that still applies         EXIT=0
```

The third is the one I would draw attention to: **a directory that does not exist answers COVERED, and that is
what a misspelled unit name is.** `gates/zeroise-staging` was a clean pass for a unit nobody had checked.
Recorded as `H-r11-3` because the reviewer's row names only the tree root.

Mechanism, one sentence: `verify_coverage` globs `${gates_dir}/g*_test.go`; where that matches nothing the
per-gate loop never runs, `missing` stays empty, and the function falls through to its success line — **a
directory holding 54 units judges as one unit holding zero gates** — while `coverage_and_rot` skips the apply
sweep on the same argument because `<treeroot>/mutants` does not exist either.

**The rule was already in the file, one level down, applied to the wrong noun.** `verify_coverage`'s own
comment says: *"A directory this cannot enumerate gates from must NOT be reported covered by a rule whose
entire premise is enumerating them."* It was written for a zero-`func Test` **FILE** and never applied to a
zero-gate-file **DIRECTORY**.

### 2.2 PROVED ON A ROTTED TREE, not reasoned about — one clone, one rot, four arguments

The rot was produced by the **real mechanism** (a legitimate fix rewriting the line a mutant's anchor copies),
not by editing a mutant: `if int64(len(body)) > fi.Size()` → `if fi.Size() < int64(len(body))` in
`core/artefact/read.go`, which is exactly what rots `g-br-d`.

```
$ git clone . /tmp/hp103 && (rot committed)

  OLD  --verify-coverage gates                    "all gates in gates have a recorded mutant"   EXIT 0
  OLD  --verify-coverage gates/bounded-read       ROTTED g-br-d + MISSING TestG_BR_d…           EXIT 1
       ^^ the reviewer's §1 failure, reproduced: the same tree, two arguments, two verdicts

  NEW  --verify-coverage gates                    REFUSED; names the 54 units and `just mutants` EXIT 2
  NEW  --verify-coverage ""                       REFUSED                                       EXIT 2
  NEW  --verify-coverage gates/zeroise-staging    REFUSED ("a typo is not coverage")             EXIT 2
  NEW  --verify-coverage gates/bounded-read       ROTTED + MISSING, output byte-identical        EXIT 1
```

**The refusal exits 2, never 1.** `1` is the verdict *"this unit has a rot or an uncovered gate"*; a caller
that cannot tell a refusal from a finding is eventually written to tolerate one of them.

### 2.3 Anti-vacuity, because a check that refuses everything is the same uselessness one door along

```
$ sh scripts/mutants.sh --verify-coverage gates/bounded-read   all 4 apply / all gates covered   EXIT 0
$ sh scripts/mutants.sh --verify-coverage gates/D0             covered                           EXIT 0
$ sh scripts/mutants.sh --verify-coverage gates/SPINE/s1       MISSING TestGS1f_…                EXIT 1
```

**And it cannot fire on the loop's own target — measured before the code was written, not after.** All **54**
directories `just mutants` walks hold at least one `g*_test.go` (loop over all 54, zero hits for the
no-test-gates case). `G0.3b`'s synthetic scratch holds exactly one, so both of its halves are untouched
(re-run: `gates/D0` **ok**).

### 2.4 THE CALLER HALF, or the distinct exit code would have been decorative

`just mutants` collapsed every non-zero into `fail=1`, so a refusal would have printed *"a gate has no recorded
mutant"* **about a unit nobody examined** — a confident diagnosis of a check that did not run, which is the
class of lie the refusal exists to stop. The two are now counted and reported separately, both hard stops.

Measured in a clone carrying one directory the loop's own `find()` picks up but whose gates cannot be
enumerated (a non-test gate seam, `gates/L2.3/g_l23n_plant.go`'s shape):

```
$ just mutants
  mutants: gates/probe-unenumerable holds no gate files (g*_test.go) — REFUSING to judge its coverage.
  …
  mutants: could not JUDGE 1 directory/-ies at all (see the REFUSING lines above).
  That is not a coverage verdict in either direction — nothing was certified and nothing was cleared.

  mutants: a gate has no recorded mutant, or its recorded mutant no longer APPLIES. …   (the 7 real findings)
  EXIT 1
```

---

## 3. `F-fd-2` — the coverage scanner is now a Go lexer. **It has stood since `a027d83`; its live-condition was met on 2026-07-29.**

Recorded STANDS and unactioned by `REVIEW-24TRIP-P7-P8-P9`, `REVIEW-24TRIP-P10` §4 and two
`REPORT-frontier-dry-*.md`. Its own stated live-condition was *"latent; live the moment the per-GATE form
generalises"* — and `F-vc-1` (2026-07-29) deleted the `gate_count -eq 1` condition, which is precisely that.

### 3.1 The population is exactly one file, and I measured it against `go/parser` rather than grepping for it

A throwaway `go/parser` oracle over all **143** `g*_test.go` files in the tree:

```
MISMATCH gates/D0/g03d_runner_baseline_test.go   grep = 4   AST = 1
  phantoms: TestA01Sound, TestA02AlreadyRed, TestA03Skips     (the synthetic fixture's own source text)
… and nothing else in 143 files.
```

**It is masked today, and the mask is one rot deep — which is why it lands rather than waits.** `g03d` carries
an id, so `id_evidence` finds `mutants/g03d-*.sh` and the primary match short-circuits before the per-GATE
scanner ever reads the file. If either `g03d` mutant stops applying, `gates/D0` reports MISSING for **three
gates that do not exist** beside one that does — and *a coverage check that cries wolf gets its output
skimmed* is `F-vc-1`'s own argument, already in this function.

### 3.2 WHY A LEXER AND NOT A PARITY TRACKER — the two directions are not symmetric, and I measured the cheap fix failing

A phantom name can only ADD to `uncovered` (a false **ACCUSATION**). A scanner that mis-tracks its state SKIPS
a real declaration (a false **COVER**) — the failure the whole mechanism exists to prevent. I wrote the
backtick-parity form first and it fails in the dangerous direction **on real files in this tree**:

```
gates/retraction/g_ret_sweep_test.go:195   "```"  — three backticks in an ORDINARY double-quoted string
gates/D0/g09_finding_routing_test.go:19    an unpaired backtick inside a `// comment`
   (both files end the scan in the WRONG state)

and on three minimal probes — a backtick in a comment / in a "…" string / as a '`' rune — the parity form
returned ZERO top-level tests where the AST returns ONE. Zero tests in a file reads as
"nothing here to certify", and the unit's coverage question is never asked.
```

So the scan tracks the five states Go actually has (code · `//` · `/* */` · `"…"` with escapes · `'…'` ·
`` `…` ``) and counts a line only if it **begins** in CODE state.

### 3.3 Validated, not asserted

```
143/143 g*_test.go files: the runner's own gate_tests() agrees with go/parser, name for name, including g03d
6/6 adversarial probes agree with the AST:
    raw-string decoy (phantom dropped)      block-comment decoy (phantom dropped)
    odd backtick in a comment (kept)        "```" (kept)        '`' rune (kept)        \" then ` (kept)
unterminated raw string / block comment -> exit 3, and verify_coverage REFUSES the unit rather than
    judging it off a guessed gate list
```

**`F-fd-3`** (same three reviews, same non-action): the fallback's comment claimed *"all 18 single-gate-file
dirs"*. Re-measured at `e575a185`: **33** of the 54 dirs holding gates, by either reading (exactly one
`g*_test.go`, or exactly one `g*_*.go` — both are 33). The claim it supports still holds; the figure is the
recorded evidence for a landed change and it was wrong by 15.

---

## 4. THE STATE OF THE GATES — verbatim, and the instrument's verdict set is UNCHANGED

```
$ just gates
  52 ok / 1 FAIL      (gates/antipattern — A03 = 14, item for item the recorded ledger:
                       grounding.Validate, CanCiteAs, prompts.Names, agent.NewTool, Unspotlight,
                       MakeOrphanScratchForTest, plugin.Load, plugin.NewManifest, and the 6-symbol seal
                       family. No new item.)
$ go test -tags gate -count=1 -p 1 ./gates/D0/                    ok  114.8s   (twice: after §2 and after §3)
$ go test -tags gate -count=1 -run 'TestA04|TestA05' ./gates/antipattern/    ok
$ just mutants                                                    EXIT 1   0 ROT   7 MISSING   0 REFUSING
```

**The delta measured the way the ledger requires — a clone at the reviewer's HEAD, its own per-unit loop, the
two `MISSING` sets diffed — not by reading an exit code:**

```
$ git clone . /tmp/base45 && git checkout e575a185 && (per-unit loop)
  baseline   0 ROT   7 MISSING lines   33 uncovered gate names
  mine       0 ROT   7 MISSING lines   33 uncovered gate names
  $ diff baseline mine     ->  IDENTICAL, byte for byte
```

That is the claim I want to be held to: **three changes to the instrument, and not one unit's verdict moved in
either direction.** The 33 are the livegate/box-deferred families `24MUT-P4`, `24MUT-P5` and `24TRIP-P12`
already carry.

---

## 5. WHAT I DID NOT DO, AND WHY — the four rows

I am not routing around a missing gate, and I am not going to be the reason a gate learns the shape of a fix.
Each row below states what I would need frozen, and the one trap I can see in it from here. **These are
observations for whoever authors the gate; they are not gate designs and no fixture of mine exists.**

- **`24COST-P4` (HIGH, the boot HANGS).** Fix property (3) — *"the scratch teardown holds for an invocation
  that never returns at all"* — is the hard half, and it is the half a gate written after the fix will quietly
  drop: BR-4's `defer`/`recover` covers the unwind, and **a hang unwinds nothing**, so a per-exit enumeration
  is short by the case that is not an exit. The trap the row already names is the one I would flag twice: a
  fifo fixture must attach a writer to get any answer at all, **and attaching a writer is what hides the
  defect** — `grep -rl Mkfifo gates/` finds only the two DESTRUCTION units, and both of their fixtures do
  exactly that. A gate here needs a bound on NOT-RETURNING, and `timeout(1)` does not exist on macOS
  (a target wrapped in it exits 127 and the runner reads exit 0 — the recorded gotcha that has cost a pass).
  `gates/zeroize-staging/g_stg_terminates_test.go` already solved the same problem for the destruction side
  and says in its header why the bound is in the GATE and not in the mutant.
- **`24GUARD-P1` (HIGH).** The row's own diagnosis is the gate's hardest constraint: **every deterministic
  gate substitutes `gateGuardModel{alive, safe bool}`, so no text reaches the parser and no mutant of it can
  red anything**, while the one LIVE gate drives the real `llama-guard3:1b`, whose two documented output
  shapes are exactly the strings the prefix parser handles correctly. A gate that feeds a real model cannot
  see this; a gate that feeds the boolean stub cannot either. Whatever reaches the verdict parser has to be a
  **string** that is neither of those two shapes, and if the fixture seam is the gate guard model then the
  seam itself is what needs the frozen requirement (that is the shape CITE-3's §4 took, and I built that
  fixture in `cmd/scd/verbs_gate.go` last round, so the precedent for who lands which half exists).
- **`24COST-P5` (MED).** `gates/bounded-read`'s only lever is `brPlantSparse`, a regular FILE with a size to
  lie about; a response body has neither. The unit's CONTRACT §1 defines its class as whole-**FILE** reads, so
  this is a class boundary to be re-frozen, not a violation of what is frozen — and the row is right that the
  property is *whole-object reads of things this process did not produce*.
- **`24COST-P6` (LOW).** The row is an unsound ARGUMENT rather than a live defect, and the argument is
  load-bearing because it is what `gates/zeroize-staging` §13 offers **in place of** gating the un-testable
  `runtime: out of memory` regime. `G-STG-t`/`G-STG-u` measure what a REFUSAL costs; nothing measures what an
  ADMISSION costs, which is the row's whole point.

---

## HOLES

**`H-r11-1` — prover pass 45's four rows are UNGATED, and two are HIGH.** §1, §5. `24COST-P4` hangs the boot
path under launchd `KeepAlive` and leaks a mounted scratch; `24GUARD-P1` is a fail-open in a `docs/00` §6
ratified safety control. All three implicated files are byte-unchanged since the prover measured them, so no
row can have been closed incidentally. **The loop cannot converge through the builder from here** — the next
move is the reviewer's, and it is gating, not accepting.

**`H-r11-2` — those four rows carry NO LANE** (blank Status cell) where every earlier prover row carries one.
The lane is the routing mechanism, `OPEN-FINDINGS.md` says so in its own rules, and it has a MEASURED
precedent for exactly this stall. `OPEN-FINDINGS.md` is Dave's file and append-only, so I have not touched it.

**`H-r11-3` — the `H-p10-3` class is wider than the row: a NONEXISTENT directory answered COVERED**, so a
misspelled unit name was a green light. Fixed and measured (§2.1, §2.2), recorded separately so the row's
scope and the fix's scope do not silently diverge.

**`H-r11-4` — `F-fd-2` was masked by ONE `id_evidence` hit, one rot deep.** §3.1. Recorded because the general
lesson is the interesting part: **the primary id match can hide a defect in the per-GATE rule indefinitely**,
and the two arms of `verify_coverage` are not independent observers of each other.

**`H-r11-5` — BOTH PROPERTIES I LANDED ARE UNGATED, AND I MEASURED THAT RATHER THAN INFERRING IT. This is the
most important hole in the report.** `G0.3b` observes the two directions that matter *inside* an enumerable
directory (a gate with no mutant reports MISSING; a gate with one reports covered). Nothing in `gates/`
observes either of this pass's properties. **Measured as two mutants of my own work, each committed in a
throwaway clone so the git-cloning gates would see it, then the whole owning unit run:**

```
revert enumerable_or_refuse's two call sites   -> --verify-coverage gates: "all gates … " EXIT 0 (the hole is BACK)
                                                 go test -tags gate ./gates/D0/   ->  ok  116.6s
revert gate_tests to grep -c '^func Test'      -> go test -tags gate ./gates/D0/   ->  ok  116.2s
```

**So the defect that shipped — and that the reviewer's own coverage baseline was measured through — can be
re-introduced with a two-line deletion and nothing in the exam notices.** Measurement in a clone is not a
gate: it does not run again next round. `gates/D0` is not mine, so what I can do is name what it would take.
For the refusal, a third half of `G0.3b` in the synthetic-scratch style it already uses: a scratch dir holding
a SUBDIRECTORY that contains the gate file, so the parent has none, asserting the runner exits non-zero and
says so — plus the empty-argument and nonexistent-directory arms, which need no fixture at all. Its mutant is
the one-line deletion measured above. For `F-fd-2`, the fixture is a scratch gate file declaring one real
`func Test` and one inside a raw-string literal, asserting the phantom is not reported MISSING — and note it
must be a directory the **per-GATE** rule reaches, because `id_evidence` is what masks this in the live tree
(`H-r11-4`). **Satisfiability is already answered for every arm** — each is measured green in §2.2/§2.3/§3.3 —
so this is not the "OWED but unproven" shape `docs/03` warns about; it is a fixture whose green has been seen.

**`H-r11-6` — `just mutants`'s walk and `verify_coverage`'s glob disagree by one character**, and after this
pass the disagreement is loud instead of silent. The target finds directories by `g*_*.go`; the coverage check
enumerates gates by `g*_test.go`. A directory holding only a non-test gate seam (`gates/L2.3/g_l23n_plant.go`
is the only such file in the tree, and it has eleven `_test.go` siblings) would now be REFUSED rather than
false-covered, which is the correct direction. **No such directory exists today** (measured: all 54 hold at
least one `g*_test.go`), so this is a note about a latch, not a defect. I did not unify the two patterns
because `g*_*.go` is what makes the walk find `gates/L2.3` at all, and narrowing either one is a change to
which units are examined — too consequential to fold into a pass about a refusal.

**`H-r11-7` — my own quoting bug, recorded because it EXECUTED something.** A `git commit -m` message of mine
contained `` `just mutants` `` in double quotes, so the shell ran the target as command substitution: the
commit was refused with `error: recipe mutants failed with exit code 1`, which reads exactly like a hook
rejecting the commit and is not one. The tree was unharmed (the runner restores, and my staged change
survived), but **an accidental full instrument run inside a commit is a way to get a `temp-mutant` commit as
`HEAD` while `git status` reads clean** — the recorded gotcha, reachable from a message body. Commit messages
in this repo go through a file, not `-m`.

---

## 6. `GATES.md` / `CONTRACT.md` — one thing, and it is §5's shape, not a correction

I have no contract or gate to argue with this round; I built no product code. The one thing worth putting in
front of the reviewer is **`H-r11-5`**: `gates/D0`'s `G0.3b` is the gate for *"a gate with no recorded mutant
is not done"*, and the runner it certifies had a state — *handed something it cannot enumerate* — in which it
answered that question with **success** for every gate in the tree. `G0.3b` could not see it because both of
its halves hand the runner a directory that HAS a gate file. That is not a criticism of the gate as written; it
is the observation that **the fixture that establishes the check's competence is also the fixture that cannot
reach its blind spot**, which is `gates/verb-cite` §4's shape and `24GUARD-P1`'s shape, in the instrument.

---

*Commands, in the order run: the three `--verify-coverage` probes at `e575a185` · the `/tmp/hp103` rotted-tree
clone (old vs new, four arguments each) · `go/parser` oracle vs the runner's scanner over 143 files · six
adversarial scanner probes · `/tmp/refprobe` unenumerable-unit clone through `just mutants` · `gates/D0`
(twice) · `TestA04|TestA05` · `just gates` · `just mutants` · the `/tmp/base45` baseline clone at `e575a185`
and the `MISSING`-set diff · the `/tmp/revprobe` clone, two self-mutants (`H-r11-5`), `gates/D0` after each.
All probe clones removed; `git status` clean but for the five pre-existing untracked driver logs and one
untracked memory file that were there when the pass began.*
