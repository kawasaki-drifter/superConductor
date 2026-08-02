# REPORT — 24SPILL-P18 (builder)

**Gated by** `REVIEW-r59-…-gate-24SPILL-P18-repair-the-rot.md` §2/§8 · `gates/rest-plaintext` CONTRACT
amendment 1 §7 (`G-REST-d`).
**HEAD at start:** `1ea493dd`, tree clean. **HEAD at end:** `9ee7fbd0`, tree clean.
**Unit:** `gates/rest-plaintext` — **GREEN, 4/4 arms** (`G-REST-c` is livegate and was not run; see HOLES).

---

## 1. What I built

**One conditional, in the jail.** `services/sandbox`'s `Run` no longer removes the private work dir when it
was created under a **caller-supplied base**:

```go
if r.workBase == "" {
    defer os.RemoveAll(work)
}
```

Plus the three comments that were load-bearing and are now false or half-true: `Run`'s own justification at
`sandbox.go:215-218`, `WithWorkBase`'s *"what this fixes is the LOCATION, and only the location"*, and
`compute.go:317`'s claim that the per-run shred *"covers the sandbox's own l12run-\* work dir"*.

### 1.1 The defect, restated from the measurement rather than from the row

`Run`'s `defer` fires when **`Run`** returns. `cmd/scd`'s `defer cleanup()` fires when the **handler**
returns. `Run` returns first, so every mechanism the fix names — the per-run shred, the boot sweep, the
fifth zeroize half — walked a tree `l12run-*` had already left. The generated code was overwritten only on
the runs that **died**. On the normal path it was **unlinked**, which is worse than not destroyed: the bytes
stay on the medium and there is no longer a name for any sweep in the product to find them by. Every
existence-based arm reports clean.

`G-REST-d` reproduced this here before I touched anything — `Destroy() err=<nil> · Gone()=true`, the control
in the same tree overwritten by the same call, and the marker still readable through a descriptor held
across the destruction.

### 1.2 Why this shape and not the other one — the decision worth arguing

Two fixes green the gate. They are not equivalent.

**Chosen: the jail leaves the region to whoever owns it.** `workBase != ""` is not an inference about the
caller's habits. A non-empty base can only have come from `WithWorkBase`, whose stated purpose is *to bring
the generated code inside the caller's destroyable tree* — so **supplying a base IS the act of taking
responsibility for destroying the region**, and the condition in the code and the property's second clause
("no best-effort unlink may run inside a region whose destruction another component has taken
responsibility for") are the same sentence. The obligation is now written at **both** ends, because it was
implicit and unmet for the whole of `WithWorkBase`'s life and that gap is what `24SPILL-P18` cost.

**Rejected: the jail overwrites its own work dir before unlinking.** It greens the same gate and would cover
the unrebased path too. I did not take it because it puts a **second destroyer with its own idea of "gone"**
on the same bytes — exactly what `WithWorkBase`'s own doc argues against and what `ComputeHalf` avoids by
reusing `ShredStagingDir` — and that second destroyer would not carry `shredFile`'s pinned-descriptor,
`O_NOFOLLOW` and re-proved-identity discipline (`24STAGE-P3/-P7/-P8/-P9`, nine rotations). A naive
`crypto/rand` overwrite in `services/sandbox` is **a weaker destruction wearing the same word**, and the
difference is invisible to every existence-based arm in the tree — i.e. it would be this family's next
member, not its fix. It would also make `services/sandbox` — a package with **zero** superconductor imports
today — depend on `services/knowledge`, inverting jail-under-store.

**The cost of the chosen shape, stated up front.** Between `Run` returning and `cleanup()` running, `job.py`
is at a path instead of unlinked. That window is *strictly better* than HEAD: today the bytes are
unlinked-and-recoverable and reachable by **nothing**; after the fix they are at a path reachable by the
per-run shred, the boot sweep **and** the zeroize half. A SIGKILL inside the window leaves a named file,
which is the condition all three mechanisms exist for — and the same trade `CENSUS-TRACKB-SEAL-S1` §4
already made when it moved the work dir into the swept tree.

### 1.3 My own driver was scoring the defect as the fix

`cmd/scd/compute_plaintext_test.go` (mine, not a gate) ended with *"And it is gone after the run"* — a
`filepath.Glob` for `job.py` immediately after `Run` returned, expecting **zero hits**. Zero hits is
precisely what an unlink produces. **The instrument that measured the defect scored it as the fix**, and it
had been green through a session, a report and a review.

Re-derived rather than moved. It now holds a **descriptor taken while the run is live**, asserts the code is
still **at a path** when `Run` returns (the fix, asserted in the inverted direction on purpose), drives
`cleanup()` — the per-run shred, which is the mechanism `compute.go:317` actually names and which
**`G-REST-d` does not drive** — and asserts the canary is gone **from the bytes**, with an anti-vacuity read
before the destruction. Two mechanisms at one seam, measured separately instead of one assumed from the
other.

---

## 2. The gates' state, and the exact commands

**Every number below was produced by running the command, on this machine, in this session.**

### 2.1 The subject gate, both directions

```
$ go test -tags gate -count=1 -run TestGRestD ./gates/rest-plaintext/     # at 1ea493dd, before any edit
  G-REST-d: a REAL Seatbelt run completed "ok"; …/compute/run-1/l12run-2833855455/job.py
  G-REST-d: compute working plaintext — Destroy() err=<nil> · Gone()=true (err=<nil>)
  G-REST-d CONTROL OK: …/run-1/scratch/result.txt was OVERWRITTEN in place
  G-REST-d FAILED: THE MODEL-GENERATED CODE'S BYTES SURVIVED THE APPLIANCE'S OWN DESTRUCTION.
  FAIL  superconductor/gates/rest-plaintext  1.983s

$ go test -tags gate -count=1 -run TestGRestD ./gates/rest-plaintext/     # after the fix
  G-REST-d PASS: the generated code's bytes were OVERWRITTEN, not merely unlinked — read back through a
  descriptor held across the destruction, with …/run-1/scratch/result.txt as the calibrating control.
  ok  superconductor/gates/rest-plaintext  1.800s
```

### 2.2 THE FIX BITES — a green I have not watched go red is a green I have not tested

The one-line condition restored to an unconditional `defer os.RemoveAll(work)` by hand, gate run, product
restored from a copy taken first:

```
$ go test -tags gate -count=1 -run TestGRestD ./gates/rest-plaintext/
  --- FAIL: TestGRestD_… (1.58s)
      G-REST-d FAILED: THE MODEL-GENERATED CODE'S BYTES SURVIVED THE APPLIANCE'S OWN DESTRUCTION.
```

So the RED is caused by that line and by nothing else in the change.

### 2.3 The unit, and the units that drive the same seam

```
$ go test -tags gate -count=1 -p 1 ./gates/rest-plaintext/ ./gates/compute/ ./gates/zeroize-staging/ \
      ./gates/zeroize-plaintext/ ./gates/L2.3/
  ok  gates/rest-plaintext      3.954s     ← 4/4 deterministic arms
  ok  gates/compute             0.368s
  ok  gates/zeroize-staging    36.007s
  ok  gates/zeroize-plaintext   6.740s
  ok  gates/L2.3               26.290s

$ go test -tags livegate -count=1 ./gates/L1.2/     ok 5.260s   ← THE UNREBASED PATH, which must be unaffected
$ go test -tags gate     -count=1 ./gates/L1.2/     ok 0.282s
$ go test -count=1 ./services/sandbox/ ./cmd/scd/ ./services/knowledge/    all ok
$ go test -count=1 -run TestDrive_Compute -v ./cmd/scd/                    6/6 PASS (3.533s)
    job.py's bytes were OVERWRITTEN by cleanup() … read back through a descriptor held across the
    destruction, not inferred from the path being gone.
```

`gates/L1.2` is the only caller in the tree that takes the unrebased path (`NewRunner` without a rebase),
and it is the arm that would catch me if the condition were inverted. Run under **both** tag sets.

### 2.4 Tree-wide deterministic sweep — with its package count printed

r59 §7's durable fix, used as intended: the count is compared, not assumed.

```
$ go list -tags gate ./gates/... | grep -v '/gates/D0' > /tmp/p18pkgs.txt
  PACKAGE COUNT: 64          ← ls -d gates/*/ = 53 dirs; the rest are subunits (L3/l33, L4/l41, …)
$ go test -tags gate -count=1 -p 1 $(cat /tmp/p18pkgs.txt | tr '\n' ' ')
  ok lines: 63               ← r59 measured 62; the one that moved is rest-plaintext
  --- FAIL: TestA03_NoTestOnlyExports    gates/antipattern   ← the standing expected-RED ledger
```

**A03 counted from the failure body, not assumed: 14 entries. Unmoved.**

`gates/D0` was **not** run (tree-mutating, ~295 s, run alone) — see HOLES.

### 2.5 Rot — every fix is a candidate rot event for every mutant in the tree

I changed `services/sandbox/sandbox.go` and `cmd/scd/compute.go`. Sixteen mutant scripts name those files.
On a **committed** tree, one unit per invocation:

```
$ sh scripts/mutants.sh --verify-applies gates/L1.2          all 10 recorded mutant(s) still apply
$ sh scripts/mutants.sh --verify-applies gates/compute       all  5 recorded mutant(s) still apply
$ sh scripts/mutants.sh --verify-applies gates/remote-host   all 25 recorded mutant(s) still apply
```

And the subject unit's own two, **executed** rather than trusted — and now meaningful, because the unit is
green at HEAD so "GREEN before the mutation" is a real precondition and not a re-statement of a red:

```
$ sh scripts/mutants.sh --apply-all gates/rest-plaintext
  g-rest-a-main-drops-the-compute-half.sh:      RED  (TestGRestB caught it; GREEN before the mutation)
  g-rest-b-the-compute-half-destroys-nothing.sh: RED  (TestGRestA caught it; GREEN before the mutation)
  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

### 2.6 The owed mutant — measured POST-FIX, so the reviewer inherits a fact

`CONTRACT` §6 names `G-REST-d`'s owed mutant: `ComputeHalf.Destroy` → bare `os.RemoveAll`. r59 measured it
against the **pre-fix** tree. The tree it will actually be recorded against is this one, so I applied it by
hand here and restored the product:

```
Destroy: func() error { return os.RemoveAll(dir) }     (staging_shred.go:721)
  G-REST-d              FAIL   "THE DESTRUCTION IS AN UNLINK, NOT A DESTRUCTION"   ← the CONTROL branch
  G-REST-a + G-REST-b   ok  2.577s                                                 ← still blind to it
```

It still reds post-fix, and it reds through the **control** discrimination (`bytes survive + path GONE` =
product failure) rather than the main assertion — which is what §7.1's design predicts, now measured on the
tree it will be committed against. Product restored; `git status` clean.

---

## 3. What I did NOT do

- **I did not touch `gates/`.** Not the contract, not a test, not a change-log row, not the mutants dir.
  Everything I think is owed there is in §4 as an argument.
- **I did not extend the descriptor instrument to `ShredHalf`/`StagingHalf`** (CONTRACT §7's own closing
  paragraph). That is `gates/`.
- **I did not run `gates/D0` or the livegates.** See HOLES.

---

## 4. HOLES

### H-P18-1 — the owed mutant is named for a defect this fix does not contain, and the seam has no mutant at all

CONTRACT §6 names one owed mutant: `ComputeHalf.Destroy` → bare `os.RemoveAll`. **It is the right mutant and
I measured it still reds (§2.6).** But it mutates `services/knowledge`, and the defect this fix repairs is
in `services/sandbox`. Nothing in the recorded set touches the line that was actually wrong.

That matters more than it sounds, because §7.1 argues **there is no wrong line for a mutant to express — the
defect is the ORDER of two correct ones**. That was true of the tree at r59. **It stopped being true when
the fix landed**: there is now a single line whose removal restores the finding exactly, and I have measured
it doing so (§2.2). A fix converts an unexpressible defect into an expressible one, and the mutant set is
what stops it silently reverting.

**Argument for a second owed mutant** (the reviewer's pen, the reviewer's call):
`services/sandbox/sandbox.go` — `if r.workBase == "" { defer os.RemoveAll(work) }` → `defer
os.RemoveAll(work)`. **Measured RED, through the MAIN assertion** rather than the control, so the two
mutants discriminate the two halves of the property: the knowledge one asks *does the destroyer overwrite*,
the sandbox one asks *does anything unlink before it arrives*. I am not asking for §6 to be rewritten — I am
recording that a mutant on `ComputeHalf` alone cannot see this fix regress.

⚠️ Its over-apply self-check needs care: `defer os.RemoveAll(work)` appears **three times** in the file
after this change (`grep -n` → 135, 231, 264) — **once as live code and twice inside comments**, and one of
those comments (`:135`, in `WithWorkBase`'s own doc) was already there before this session. A
`grep -qF 'defer os.RemoveAll(work)'` is satisfied **before** the mutation runs. That is the
reviewer's own historic mutant #3 and `gvsub-e`'s repair from r59 §3, verbatim, and I have left the quoted
text in place deliberately (the provenance of the corrected claim is what stops it being re-corrected back)
rather than removing it to make a mutant easier to write.

### H-P18-2 — `24REST-P1`'s reach is five halves; this fix touches one seam

CONTRACT §7's closing paragraph already says `ShredHalf` and `StagingHalf` are graded on existence alone by
every arm. Nothing in `24SPILL-P18` changes that, and I have not extended the instrument because it is
`gates/`. Recorded so the row is not read as closing more than it does.

### H-P18-3 — the unrebased path still ends in an unlink, and it is the smaller half of a real asymmetry

`workBase == ""` keeps `os.RemoveAll`. The property's **first** clause ("the last writer must be a destroyer
that OVERWRITES") is unconditional; this fix satisfies it only where a caller-owned tree exists. My
justification is that the shipped appliance never takes that path — `compute.go:167` **refuses to run**
rather than fall back — and the only caller that does is the `gates/L1.2` livegate. **That justification is
of exactly the kind this project keeps finding to be false later** ("no production caller" was `H-S2-1` last
session, and it was wrong), so I am flagging it rather than resting on it. I ran the census
(`grep -rn 'sandbox.NewRunner\|WithWorkBase'`, non-gate): one production construction site
(`compute_prod.go:96`), one production rebase (`compute.go:167`), and it refuses on error. **A census of
two, which is better than a census of one and is still a census.**

### H-P18-4 — `gates/D0` and every livegate arm are UNRUN by me, and one of them is this unit's own

- **`gates/D0`** — not run. Tree-mutating, ~295 s, must run alone on a committed tree. r59 ran it GREEN at
  `1b407bbc`; my change is three files later. **Not claimed either way.**
- **`G-REST-c`** (`-tags 'gate livegate'`) is the arm of this very unit with no fixture in it — it boots the
  real `scd` and fires a real signed zeroize. It is the arm that would observe `main()`'s **actual** half
  composition against my change, and I did not run it. `gates/L1.3`, `gates/L2.3`'s RAM-scratch sweep and
  `G13e` (needs a resident Ollama manifest digest) are likewise unrun.
- **`gates/compute`'s `g-compd` mutant** remains livegate-DEFERRED from r59 (applies; RED unverified). My
  change is in the same seam it names, and `--verify-applies` says it still applies. **Its RED is still
  owed on the hardware day and this session did not reduce that debt.**

### H-P18-5 — an operational note the record does not have, in the shape of the last two sessions'

r59 §7 and `H-S2-5` are both *a sweep that never ran, reported as a result*. This one is adjacent and is
about the **rot check**, not the gate sweep: `go list -tags gate -deps <pkg>` returns **nothing** for a gate
package, because every gate package is entirely `_test.go` files and `-deps` does not follow test imports.
My first attempt at "which gate packages depend on `services/sandbox`?" printed **an empty list and exited
0** — which reads as *"nothing depends on it, no regression possible"*, when the true answer is
`gates/L1.2` and `gates/rest-plaintext`, i.e. the two that matter most here. I caught it by checking the
count (65 packages, 53 dirs) before believing the answer, which is r59's own mechanical fix applied one
tool over. `grep -rln` on the gate sources is the reliable form. **Operator's file to update; recorded
here.**

---

## 5. Nothing in `GATES.md`/`CONTRACT.md` I believe is wrong

The contract's §7 property is stated without naming an implementation and both shapes I weighed satisfy its
letter; §1.2 above is why I chose one. The one thing I would add is in `H-P18-1`, and it is an addition, not
a correction.

`OPEN-FINDINGS.md` untouched — Dave sets `Status`. `24SPILL-P18` stays **OPEN** until the reviewer's mutant
pass.

## 6. Commit

```
9ee7fbd0  24SPILL-P18: the jail stops disarming the destroyer that comes after it
  services/sandbox/sandbox.go · cmd/scd/compute.go · cmd/scd/compute_plaintext_test.go
  TODO-24SPILL-P18-builder.md      (paths added explicitly, never `git add -A`)
```
