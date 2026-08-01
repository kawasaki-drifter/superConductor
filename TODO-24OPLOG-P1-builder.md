# TODO — `24OPLOG-P1` (builder, round b49)

*Unit: `gates/operator-log`. Gate landed by the reviewer at `e3fb8710`; this row was gate-blocked five rounds
(`H-b44-5` / `H-b46-2`) and is now the gated builder row.*

---

## 0. Baseline — MEASURED BEFORE ANY EDIT, at `28d16c7a`

```
go test -tags gate -count=1 -p 1 ./gates/operator-log/
FAIL  superconductor/gates/operator-log  24.244s
  TestGOPLOGa_TheSupervisedChildsDescriptorsAreNotTheNullDevice  FAIL (fd1 AND fd2)
  TestGOPLOGb_TheSupervisedChildsOutputArrivesSomewhereTheProductPutIt  FAIL (fd 2 AND fd 1 markers)
```

The child's own self-measurement, taken **inside the supervised process** on the descriptor the PRODUCT
provided:

```
fd1   3364206962 336 Character Device
fd2   3364206962 336 Character Device
null  3364206962 336 Character Device   <- live control, same process, same instant
```

Byte-identical in dev+ino to `/dev/null` on both. The finding reproduces through the production spawn.
**`dev` here is `3364206962`, not the prover's `200`** — the gate was right to read the control live rather
than freeze a constant (`CONTRACT.md` §3).

Arm 1 of `G-OPLOG-b` (the control) PASSED, so the target really does emit both markers and the red is this
property and not a silent script.

## 1. The defect, exactly

`cmd/superd/main.go:343-347`, `supervised.spawn()`:

```go
c := exec.Command(s.cmd[0], s.cmd[1:]...)
if err := c.Start(); err != nil { ... }
```

`Stdout`/`Stderr` are never assigned. **A nil there is not "inherit"** — `os/exec` opens `/dev/null` for the
child. Every `log.Printf` in the supervised service is discarded.

## 2. Scope — MY LANE IS FIX PROPERTY 1 ONLY

`OPEN-FINDINGS` `24OPLOG-P1` splits three ways and says so:

| | | |
|---|---|---|
| **(1)** a supervisor must not silently discard its child's diagnostic output | `cmd/superd` | **BUILDER — mine** |
| (2) a message an operator must ACT on may not be gated on a terminal | the sink / UI | operator scope — **SURFACE TO DAVE** |
| (3) the gate property that would have caught it | the gate | reviewer — **already landed at `e3fb8710`** |

Property 2 turns on which reading of `docs/00` line 110 applies. **I do not choose it and I have not.**

## 3. The plan

- [x] **B1 — baseline the gate RED** and confirm the child's self-measurement equals the live null control.
- [x] **B2 — check the sink is free to pick.** `CONTRACT.md` §5: a run-dir file, the daemon's own stream and
      a UI channel are all accepted. §5's ⚠️ names the trap: forwarding into superd's OWN stream turns the
      gate green while the operator still receives nothing, because neither committed plist sets
      `StandardErrorPath`. **So: a file under the run dir, NOT superd's own stream.** That is the only one of
      the three that survives launchd, and picking it is the difference between fixing the row and greening
      the gate.
- [x] **B3 — check a new run-dir file breaks nothing.** No gate asserts an exhaustive listing of
      `SUPERD_RUN_DIR` (`grep ReadDir|WalkDir` over `gates/superd`, `gates/superd-deploy`: no hits), and the
      product already writes `served` and reads `deploy.json` beyond `gates/superd/CONTRACT.md:83`'s
      descriptive two-file list — so that list is already non-exhaustive at HEAD. No frozen contract is
      reopened and no `docs/06` §3 row is owed.
- [x] **B4 — open the sink with `artefact.OpenAppend`.** Not `os.OpenFile`. BR-7 / `24COST-P7`: a fifo at
      this name with no reader blocks `open(2)` in both directions, at boot, before there is a daemon to
      report it — the identical hazard the flight record 40 lines below was hardened against, and this open
      is on the same boot path. Failure is `log.Fatalf`, matching the flight record: a supervisor that cannot
      preserve its child's diagnostics is exactly the condition this row forbids, so booting anyway would
      reinstate the finding silently.
- [x] **B5 — wire it as an `*os.File`, not a pipe.** `os/exec` passes an `*os.File` writer to the child as a
      raw descriptor with no copying goroutine. An `io.Writer` that is not an `*os.File` makes exec build a
      pipe **that somebody must drain** — and "a pipe nobody drains" is the exact mutant `CONTRACT.md` §6
      says the reviewer will write, passing `G-OPLOG-a` while losing every byte and wedging the child when
      the buffer fills. The `*os.File` shape makes that failure mode structurally unavailable rather than
      handled.
      > ⚠️ **B5 AS WRITTEN ABOVE IS FALSE, AND I MEASURED IT FALSE — see `REPORT` §3, P2a.** Hiding the
      > `*os.File` behind another `io.Writer` does **not** lose output: `os/exec` builds the pipe **and
      > drains it with its own copying goroutine**, and both arms stay GREEN (`ok 1.763s`, isolated clone,
      > guard-verified). I reasoned a mutation instead of measuring it, in the plan for the round whose gate
      > exists because a channel nobody measured was assumed to work. The real undrained-pipe defect is
      > `c.StderrPipe()` (P2b), and the surviving reason to keep the concrete type is durability across a
      > killed supervisor, not byte loss. **Left standing rather than rewritten, because a plan edited to
      > match its outcome is not a record of what I believed.**
- [x] **B6 — one descriptor for the daemon's lifetime, shared across incarnations.** `spawn()` is the
      Restart playbook's real effect and is called again on every restart. Append mode + one fd means
      restarts accumulate rather than truncate, and there is no per-spawn open to fail halfway.
- [x] **B7 — re-measure both arms; prove the fix bites** by reverting it in a scratch copy.
- [x] **B8 — `gates/superd` + `gates/superd-deploy` must stay green** (the frozen supervision units).
- [x] **B9 — tree-wide `just gates`** — 54 ok / 2 FAIL / 0 skips over 56 packages, in the ISOLATED clone (the live run was killed, `H-b49-1`). Both FAILs attributed: `antipattern` (A03, still exactly 14) and `D0` (the leftover temp-mutant).
- [x] **B10 — `REPORT-24OPLOG-P1-builder.md`** written and committed.

## 4. Nil-writer trap to avoid (noted before writing it)

`c.Stdout` is an `io.Writer`. Assigning a **nil `*os.File`** to it gives a non-nil interface holding a nil
pointer — `os/exec` then treats it as a real writer and calls `Write` on nil. The struct field must be set at
construction from a descriptor `main` has already `Fatalf`'d on, so the nil window never exists.

## HOLES

- **`H-b49-1` — THE TREE AT HEAD CARRIES AN APPLIED MUTANT, AND IT IS COMMITTED TO `main`.** `28d16c7a`
  *"temp-mutant g06-park-on-the-index-line.sh"* commits `gates/D0/mutants/g06-park-on-the-index-line.sh`'s
  mutation into the tracked `justfile`: line 461 is a fabricated parked entry for
  `guard-wire-withholds-block`, a gate that legitimately executes at line 243. **Measured:**
  `go test -tags gate -run TestG06 ./gates/D0/` is **FAIL**, and the failure names exactly that one entry.
  So `gates/D0` is RED at HEAD for a cause that is not any builder's work, and the r46 headline law applies
  in its sharpest form — *every fix is a candidate rot event*, and here the tree itself is the rotted object.
  **REVIEWER LANE — not touched.** A mutant pass that stopped mid-run is the reviewer's state to unwind;
  reverting it could destroy an in-flight measurement, and the commit subject is self-announcing. Recorded
  here so the next round finds it rather than re-deriving it. **Anyone baselining `just gates` at or after
  `28d16c7a` must attribute D0's red to this and not to their own change.**
  > 🚨 **REVISED TWICE — READ `REPORT` `H-b49-1` FOR THE FINAL VERSION.** The mutation is still applied at
  > HEAD and D0 is red because of it (measured before I ran anything) — that part stands. But my mid-round
  > claim that a REVIEWER PASS was running concurrently with this builder pass was **WRONG and is
  > withdrawn**: `just gates` runs `gates/D0`, whose tests invoke `scripts/mutants.sh`, which commits
  > temp-mutants and reverts tracked files. Those processes and commits were MY OWN run. My uncommitted
  > edit was swept by my own `just gates` — the documented gotcha, walked into despite having read it.
- **`H-b49-2` — the sink choice is mine only because §5 declined to make it, and it is reversible.** I picked
  a run-dir file on the argument in B2. If Dave's reading of `docs/00` line 110 makes the UI the sink
  (property 2), this file becomes *a* copy rather than *the* copy — which is what property 2 asks for anyway
  (*"stderr must not be the only copy"*). Nothing I wrote forecloses it.
- **`H-b49-3` — the launcher half stays open and this fix does not touch it** (`H-oplog-2`). Neither plist
  sets `StandardErrorPath`, so superd's OWN fd 2 is still the null device under launchd. **My green means
  the supervisor no longer discards. It does not mean the operator now receives.** Choosing a run-dir file
  rather than superd's stream is what stops this fix from being green-and-useless, but it does not close the
  plist half, which is property 2/3 and Dave's.
- **`H-b49-4` — `cmd/scd`'s 26 `log.Printf` sites are unchanged.** They write to fd 2; what fd 2 IS is the
  supervisor's doing, and that is what moved. `dropped` still reaches no wire (`H-r43-1`), which is a
  different row.
