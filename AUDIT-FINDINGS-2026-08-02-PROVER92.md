# PROVER PASS 92 — out-of-loop falsifier

**HEAD `3b2676de` · delta since pass 91 (`a18519fd`) = 18 commits: the TRACKB-SEAL Session 1 + Session 2 arc
(`SESSION-TRACKB-SEAL.md`, `CENSUS-TRACKB-SEAL-S1.md`, the COMPUTE plaintext fix, the `intCell` record-path
fix, `gates/rest-plaintext` authored) plus `r58` (`gates/scan-destination` widened to every STORED CELL) and
the `24SPILL-P8` frozen-rule correction.**

Toolchain go1.26.4 darwin/arm64 · macOS 26.5.1 · real hardware. Throwaway `git clone` at `/tmp/p92`; every
probe built and run there and torn down. The live tree carries only this file and the appended
`OPEN-FINDINGS.md` rows. **ALL VERDICTS RUN, NOT READ** — every claim below has a transcript.

**3 FINDINGS: `24SPILL-P18` (HIGH), `24REST-P1` (MED), `24REST-P2` (LOW).** All three are against the work
this delta landed, and all three were reached by falsifying the fix's own arms first (§4, C1–C8).

⭐ **THE LAW THIS PASS EARNED: WHEN A FIX HANDS THE DESTRUCTION OF A TREE TO A CALLER, ASK WHAT THE CALLEE'S
OWN TEARDOWN DOES TO THE SAME BYTES IN THE MEANTIME.** Two destroyers on one region, on different clocks, is
not redundancy — the weaker one running *first* silently disarms the stronger one, and every comment on both
sides can be individually true while the composition is false.

---

## §1 `24SPILL-P18` (HIGH) — the compute half overwrites the model-generated code only on the runs that DIED

### Where

- `services/sandbox/sandbox.go:219` — `defer os.RemoveAll(work)`, with its justification at `:215-218`
- `cmd/scd/compute.go:317-330` — `cleanup()`'s `knowledge.ShredStagingDir(runRoot)`, with its claim at `:317-318`
- `cmd/scd/main.go:288` (boot sweep) and `:496` (the fifth zeroize half) — both name the same tree
- `services/knowledge/staging_shred.go:576-578` — the product's own statement of why an unlink is not enough

### The property claimed

`cmd/scd/compute.go:317-318`, verbatim:

> *"ONE call over the run root. It covers the corpus and scratch dirs because they are inside it, **and it
> covers the sandbox's own `l12run-*` work dir — `job.py`, THE GENERATED CODE** — because the handler rebases
> the runner onto this same runRoot."*

`services/sandbox/sandbox.go:215-218`, verbatim:

> *"STILL BEST-EFFORT, AND DELIBERATELY STILL AN UNLINK. It is the fast path, not the guarantee: **the
> guarantee is cmd/scd's per-run shred of the enclosing root**, its boot sweep and its zeroize half, all of
> which name `r.workBase`'s tree."*

And the standard those two sentences are held to, `services/knowledge/staging_shred.go:576-578`:

> *"Destruction is `shredFile`'s — overwrite, then unlink — not a bare `os.Remove`, which names no sidecar,
> **performs no overwrite, and leaves the bytes on the medium until something else happens to write over
> them.** That is `24STAGE-P2` in one character."*

### The effect measured

Probe P1 ran the production sequence **verbatim** — `runDirs(runDir)` → `sandbox.WithWorkBase(runner, runRoot)`
→ `runner.Run(...)` → `cleanup()` — against the real Seatbelt runner, with two instruments:

- an **open file descriptor** on `job.py`, grabbed by a poller the instant the file appeared. Not a hardlink:
  a second *name* raises `st_nlink` to 2 and `ShredStagingDir` correctly **refuses** to overwrite a
  multi-linked file (the first draft of this probe tripped exactly that defence — see C5). An open fd holds
  the inode with `st_nlink` unchanged, so the destroyer behaves exactly as it does in production, and
  `pread(2)` afterwards reads whatever bytes the inode now holds.
- an **adjacent control**: a file in `<runRoot>/scratch/`, in the same tree, destroyed by the same
  `ShredStagingDir` call, held by its own fd.

```
P1: runRoot = …/001/compute/run-2064960491
P1: Run err=<nil> stdout="done"
P1: job.py was observed under the run root (the rebase works, as the fix intends):
      …/compute/run-2064960491/l12run-6275457/job.py
P1: l12run-* work dirs still in the tree when cleanup() is about to run: 0 []
P1: job.py ALREADY GONE from the tree: stat …/l12run-6275457/job.py: no such file or directory
P1 RESULT ------------------------------------------------------------
  GENERATED CODE (job.py)       : 115 B readable via fd, marker present = true
  CONTROL        (scratch file) : 105 B readable via fd, marker present = false
  job.py  first 100 B : "# PROVER92-OPORD-CLEARWATER-38SMB4471-GENERATED-CODE-MUST-BE-OVERWRITTEN\nimport time\ntime.sleep(1.5)"
  control first 100 B : "\xbe9\xbb\x94\xaf\xeb\\g\xe8G\xd8\xb7\x9b\x8a\xd8\xa8a\x9a`N]\x00\x98\xef\xf9a\x04\x97RXf\x88…"
----------------------------------------------------------------------
```

**`l12run-* work dirs still in the tree when cleanup() is about to run: 0`.** `Run`'s own
`defer os.RemoveAll(work)` fires when `Run` returns — *before* the handler's deferred `cleanup()`. So
`ShredStagingDir(runRoot)` walks a tree from which the work dir is **already absent**, and the overwrite the
entire fix rests on never touches the one artefact the commit calls *"THE GENERATED CODE"*. The adjacent
control, four directories away and destroyed by the same call in the same second, **is** overwritten with
random bytes. The difference is the finding, not the harness.

**Anti-vacuity (P2).** `ShredStagingDir` over a `job.py` it *can* see: 82 B via fd, **marker absent**, random
bytes. The destroyer works; it is never given the file.

**The inversion, measured on the other side (P3).** A *crashed* run — `job.py` still in the tree because
`services/sandbox`'s `defer` never ran, which is exactly the input `gates/rest-plaintext` G-REST-a plants —
put through `cryptoshred.Shred(knowledge.ComputeHalf(root))`, i.e. `main()`'s boot sweep and fifth zeroize
half composed verbatim:

```
P3: CRASHED run's job.py after the boot sweep / zeroize half => 82 B via fd, marker present = false
P3: first 100 B = "^\xf61\xd2\x82\xe4\x03\x87\x1dH!\xa1<OJ\x03p\x16\x0f\x8fl=\xef\xbb\xc3{\x14\x82\xb0…"
```

**So: the appliance overwrites the model-generated code on the runs that DIED, and never on the runs that
FINISHED.** All three mechanisms the fix names — the per-run shred, the boot sweep, the zeroize half — walk
the same tree, and on the success path `l12run-*` is not in it.

### Why the gate and its mutant both miss it

Three reasons, and each alone would have been enough:

1. **The gate constructs the single input class in which the fix works.** G-REST-a plants
   `<computeRoot>/run-crashed/l12run-1/job.py` — a `job.py` that no `os.RemoveAll` ever reached. The success
   path, which is every ordinary COMPUTE run, is never driven.
2. **No arm of the unit touches `services/sandbox` at all.** `grep -c sandbox gates/rest-plaintext/*.go`
   → `0`, `0`, `0`. The seam between the jail's teardown and the caller's shred is owned by neither
   package's gate and constructed by no fixture. (This is `24REST-P2`, §3.)
3. **The observation is a proxy for the effect.** `footprint.go`'s `sweepFootprint` is a `filepath.Walk` +
   `os.ReadFile`: it observes **existence**. Unlink and shred are indistinguishable to it — which is
   `24REST-P1`, §2, and is measured there.

Structurally (`docs/06` §0): the artefact is created and destroyed inside a **seam between two packages, by
two destroyers on two different clocks**, and the property that separates them (overwrite vs unlink) is not
observable by the mechanism used to observe it. Both packages' comments are individually true. `sandbox.go`
says "the guarantee is cmd/scd's per-run shred" — true of the tree, false of this file. `compute.go` says the
shred "covers the sandbox's own `l12run-*` work dir" — true of the path, false of the timing. **A mutant
cannot express this: there is no wrong line. The defect is the ORDER of two correct ones.**

### Reachability / blast radius

**Every successful COMPUTE run on the shipped binary.** Not a crash window — the *normal* path. `job.py` is
the model-generated analysis code, whose input is the operator's question and the corpus; `core/opaque`'s own
definition of mission-derived, and the definition this session used to justify the fifth half.

The bytes are unlinked, so they are **not** reachable through the filesystem — they are reachable exactly as
`24STAGE-P2`'s were, by whatever reads the medium below it. That is the threat this product names as a design
input: `docs/00` §1, *"It can be captured; that is a design input, not an edge case"*, and `docs/00` §3, *"one
zeroize renders the whole workspace unrecoverable"*. A completed, honest zeroize returns
`{"zeroized":true}`, `Survived=[]`, over the generated code of every compute run the box ever finished.

**HONEST BOUND, stated because it is the difference between HIGH and tripwire-class.** I measured that **no
overwrite is attempted**. I did **not** measure that the bytes are recoverable from the raw device — that
needs root/forensic access to the APFS container and is **unreachable-by-prover** in this harness. If APFS
copy-on-write defeats in-place overwrite generally, that is a larger and separate finding against the whole
`ShredStagingDir` theory, and nothing here establishes it either way. What this row asserts is narrower and
sufficient: **the product's own destruction standard is applied to the compute scratch and not to the compute
code, on the path that always runs.**

### Fix shape — a property, not code

***The last writer to touch mission-derived bytes must be a destroyer that overwrites.*** Equivalently: no
best-effort unlink may run inside a region whose destruction another component has taken responsibility for.
The jail's `defer os.RemoveAll(work)` was correct when `work` was in `$TMPDIR` and nobody else was coming; it
became a *disarming* action the moment `WithWorkBase` put it inside a tree with a hardened destroyer.

**Gateable without naming either implementation:** drive a *successful* run through the real runner, then
assert that the bytes of the generated code were overwritten — not that the path is gone. The distinguishing
observation is available cheaply (hold the inode open across the destruction, then read it), and it is the
same observation `24REST-P1` needs.

---

## §2 `24REST-P1` (MED) — the standing EFFECT detector cannot tell an unlink from a shred

### Where

`gates/rest-plaintext/footprint.go:43-69` (`sweepFootprint`) × `gates/rest-plaintext/CONTRACT.md` §2, §6 ×
`gates/rest-plaintext/mutants/g-rest-b-the-compute-half-destroys-nothing.sh`

### The property claimed

`CONTRACT.md` §2: *"This unit does not enumerate writers. It plants a marker, runs the appliance's own
destruction, and then **searches the appliance's durable footprint for the marker's bytes**."* It is authored
as the **anti-snapshot half** of TRACKB-SEAL — the thing that *"makes writer N+1 visible the day it appears"*
— and it is the unit the session leans on to let the family close.

### The effect measured

`ComputeHalf`'s `Destroy` replaced with a bare `os.RemoveAll(dir)` — **`24STAGE-P2`'s defect verbatim, in one
character**, the exact defect this whole family exists because of, and the one
`services/knowledge/staging_shred.go:576-578` names in as many words:

```
mutant applied: ComputeHalf.Destroy = os.RemoveAll (UNLINK, no overwrite)

ok   superconductor/gates/rest-plaintext     2.641s
ok   superconductor/gates/zeroize-staging   35.816s
ok   superconductor/gates/zeroize-plaintext  7.044s
ok   superconductor/gates/L2.3              26.275s
```

**Every zeroize and effect gate in the tree stays GREEN**, including the standing detector authored this
session for precisely this family.

**The contrast is measured, so the claim is "blind to unlink" and not "blind to everything".** The unit's own
recorded mutant — `Destroy` returns `nil` without destroying — was **EXECUTED** (not trusted from the round
that authored it) and reds correctly:

```
G-REST-a FAILED: mission plaintext SURVIVED a completed zeroize, in 2 location(s):
    …/run/compute/run-crashed/l12run-1/job.py (90 B)
    …/run/compute/run-crashed/scratch/result.txt (78 B)
```

So the detector distinguishes *a half that did nothing* from *a half that ran*. It does **not** distinguish
*a half that removed the name* from *a half that destroyed the bytes* — and that distinction is the entire
content of `24STAGE-P2`, the entire reason `ShredStagingDir` exists rather than `os.RemoveAll`, and the
entire reason `Destroy` is not simply `os.RemoveAll` today.

### Why nothing sees it

The sweep is a `filepath.Walk` that `os.ReadFile`s every regular file. **A `filepath.Walk` cannot observe an
inode with no name.** The mechanism was chosen for a genuinely good reason — it catches a writer regardless of
package, build tag or language, which is what every source census failed at — but the property it can observe
is *"is this byte at a path"*, and the property the family needs is *"were these bytes overwritten"*. The
unit's mutant set is drawn from its own vocabulary (`docs/06`: *a detector's mutant is drawn from its own
vocabulary*): both recorded mutants are about whether the half *runs*, because "does it overwrite" is not a
question this harness can ask.

This is not a hole the contract declared. §3 declares one limitation (G-REST-a assembles its own half list)
and answers it with G-REST-b and G-REST-c. **Both of those are also existence-based**, so all three arms share
this blindness — the census arm reads source, and the live arm sweeps the same way.

### Reach

All five halves, not just the compute one. `ShredHalf`, `StagingHalf` and `ComputeHalf` are each graded by
this unit on existence alone, so any of them could be silently reduced to an unlink — by a refactor, a
"simplification", or a `Destroy` that falls back to `os.RemoveAll` on an error path — and the whole zeroize
suite would stay green. It is MED rather than HIGH because no such reduction is present at HEAD: this is a
detector that cannot see a class, not a live escape. `24SPILL-P18` is what the class looks like when it
arrives, and it arrived without the detector moving.

### Fix shape — a property, not code

***A destruction gate must observe the destruction, not the disappearance.*** At least one arm must
distinguish overwrite from unlink. The cheap, portable observation is the one this pass used: hold the inode
open across the destruction and read it afterwards — no raw device access, no root, ~10 lines. The anti-vacuity
obligation the unit already owes itself (§5, *the marker IS FOUND before the destruction*) has a natural
partner: *the marker is GONE FROM THE BYTES, not merely from the tree, after it*.

---

## §3 `24REST-P2` (LOW) — the contract claims an arm drives the real sandbox runner; no arm imports it

### Where

`gates/rest-plaintext/CONTRACT.md` §3 × `gates/rest-plaintext/g_rest_deterministic_test.go` ×
`gates/rest-plaintext/g_rest_live_test.go`

### The property claimed

`CONTRACT.md` §3, verbatim: *"G-REST-a … drives the REAL product mechanisms (`knowledge.OpenSealed`, the real
record append, the real staging tree, **the real `services/sandbox` runner**) over a REAL run directory."*

### The effect measured

```
$ grep -c "sandbox" gates/rest-plaintext/*.go
gates/rest-plaintext/footprint.go:0
gates/rest-plaintext/g_rest_deterministic_test.go:0
gates/rest-plaintext/g_rest_live_test.go:0
```

**Zero.** No arm imports, constructs or invokes `services/sandbox`. What G-REST-a actually does is
`os.WriteFile` a file named `job.py` into a directory named `l12run-1` — a *hand-drawn likeness* of the
artefact, placed where a crashed run would have left it.

### Why it matters more than a prose slip

**The false sentence is the one that would have caught `24SPILL-P18`.** Had G-REST-a actually driven the real
runner, `l12run-*` would have been absent from the tree at sweep time and the plant would have failed, or the
arm would have had to confront why. The contract records a coverage the unit does not have, and the coverage
it records is exactly the gap §1 lives in. This is `r40`'s law (*a gate's prose is load-bearing*) with the
prose describing an arm that does not exist.

It is LOW because it asserts nothing false *about the product* — it mis-describes the gate — and because
`24SPILL-P18` and `24REST-P1` carry the substance. It is filed separately because its remediation is
different from both: either the arm drives the runner, or the sentence says what the arm does.

### Fix shape

***A contract's description of what an arm drives must be checkable against what the arm imports.***

---

## §4 CLEARED — recorded so the next prover does not re-run them blind

**The fix's own arms were falsified FIRST. None of the three findings above is a re-open; each rests on the
compute fix working exactly as built on the paths it was built for.**

- **C1 — the `scan-destination` perimeter genuinely covers every SQL scan the product has.** Independent
  census: `grep -rn "\.Scan(" --include='*.go' api cmd core services | grep -v _test.go` outside
  `services/knowledge` → **zero callsites**. The gate's stated perimeter (`services/knowledge`, non-test
  sources) is not a narrowing; there is nowhere else to look. The r58 → S2 widening from "the corpus read
  path" to "every stored cell" closes the class within the only package that has members.
- **C2 — the record path's `intCell` routing is complete at HEAD.** All three readers of `record.seq`
  (`walkChainFrom`, `carryRecord`, `Store.Query`), both anchor reads, and `record.time_unix_ns` /
  `record_anchor.count`. `gates/scan-destination` GREEN 4/4 at HEAD, no skips. The `H-S2-1` severity
  correction (the second `Store.Query` caller at `main.go:719` writing `err.Error()` to an HTTP 500 body) is
  already builder-recorded and is not re-filed here.
- **C3 — the compute run's `corpus/` and `scratch/` ARE properly shredded.** Measured: the P1 control, a file
  in `<runRoot>/scratch/`, came back as random bytes. The defect in §1 is specific to the jail's own work dir;
  the rest of the per-run tree gets exactly what the fix promises.
- **C4 — the boot sweep and the fifth zeroize half work on the input class they were built for** (P3, above).
  A crashed run's `job.py` is overwritten. `CENSUS-TRACKB-SEAL-S1` §4's remedy is real; it is one path short.
- **C5 — `ShredStagingDir` correctly REFUSES a multi-linked file rather than blasting bytes at a name outside
  its scope.** My first instrument was a hardlink and tripped this defence; it behaved exactly as its comment
  says and named the file, the reason and the remedy. Recorded as a *clearance*, because it cost a probe
  iteration and the next prover should reach for an fd instead (⭐ **INSTRUMENT WITH AN OPEN DESCRIPTOR, NOT A
  SECOND NAME** — a second name is a state change a good shredder can see; an open fd is not).
- **C6 — the A03 ledger is unmoved at 14**, byte-identical to its baseline, verified in this clone's own full
  suite run. The compute wiring added no zero-caller export; deleting the second constructor rather than
  annotating it was the right call and it held.
- **C7 — the `-tags gate` and shipped builds agree on the placement.** Both `compute_gate.go:125` and
  `compute_prod.go:110` set `runDir: s.runDir`, so `gates/compute` drives the same work-dir placement the
  shipped binary uses. Checked deliberately because `H-b59-8`/`H-r57-2` record COMPUTE's *binding* as graded
  by nothing under `-tags gate`; that hazard does **not** extend to this fix.
- **C8 — `Run` writes exactly two files into the work dir**, `profile.sb` and `job.py`; stdout and stderr are
  in-memory `cappedWriter`s (`sandbox.go:237-238`). There is no third durable artefact hiding in the jail, so
  §1's blast radius is `job.py` and is not wider than stated.
- **C9 — I deliberately did NOT re-run `gates/rest-plaintext`'s livegate arm G-REST-c.** It would not change
  any verdict: it sweeps with the same `sweepFootprint`, so it inherits `24REST-P1` by construction, and it
  plants rather than drives, so it inherits §1's blind spot too. Recorded as a decision, not an omission.

---

## §5 TRIPWIRES (§3) — every pass, regardless of what was accepted

| Tripwire | Verdict | Evidence |
|---|---|---|
| **The sandbox denies network** | **HELD BY ENFORCEMENT** | Independent probe, not the loop's gate. Real `sandbox.NewRunner()` against an **off-loopback** listener at `192.168.0.124:53858`, **proven reachable from outside in the same second** (`CONTROL: hits=1`). Jailed job: `tcp denied: PermissionError · http denied: URLError · curl denied: CalledProcessError · dns denied: gaierror`; **listener delta 0**. |
| **The seal fails closed** | HELD | `provision-reopen` 7.435 s · `provision-dek` 0.298 s |
| **Provenance never launders** | HELD (gates) | `L4/l41` 0.229 s · `L4/l42` 0.186 s — named exactly, because `./gates/L4/...` reports `no packages to test` and exits 0 |
| **The record is append-only** | HELD | `L5` 6.001 s · `record-wiring` 20.930 s · `retraction` 0.301 s |
| **No unauthenticated loopback file read** | HELD | `wire` 12.292 s · `verbs` 9.383 s |
| **"One zeroize renders the whole workspace unrecoverable"** (`docs/00` §3) | ⚠️ **FALSIFIED AGAIN, AT A NEW MEMBER** | `24SPILL-P18`, measured. The compute working root gained a half this session and the half does not reach the generated code on the success path. |

**Four of the five were re-proven by running the LOOP'S OWN gates — that is agreement, not independent
falsification. Only the sandbox was proven by enforcement.** Stated every pass because the distinction is the
whole point of the role.

**Suite state at HEAD, this clone, serial single invocation (`-p 1`, `-tags gate`, `H-b60-12`'s tree-mutating
concurrency hazard avoided deliberately):** every gate `ok`; the **single RED is `gates/antipattern` A03 = 14**,
the expected governance-precedes-consumer ledger, unmoved. **`gates/D0` re-run and GREEN at 290.888 s** —
this clears the standing ⚠️ that it had not run since `fea9ceaf`.

**Unreachable-by-prover this pass:** block-level recovery of unlinked bytes from the raw APFS container (needs
root/forensics — this is the honest bound on `24SPILL-P18`, stated in §1) · the packaged `.app` / launchd path
· a configured macOS SYSTEM proxy end to end · `G13e` in any clone, **still unreachable after many consecutive
passes — the standing operator-lane concern, re-confirmed not re-filed** · a real Ollama swapped under a live
`scd`.

---

## §6 PROBE CLASSES RUN (7, two new) — the guard on my own blind spot

- ⭐ **ASK WHICH DESTROYER GETS THERE FIRST (new — produced `24SPILL-P18`).** When a fix moves an artefact into
  a tree so that a *caller's* destruction can reach it, ask what the *callee's* own teardown does to that
  artefact in the meantime. The tell is textual and cheap to spot: a best-effort cleanup whose comment
  **defers the guarantee to a destroyer that runs later** (`sandbox.go:215-218` says exactly this). Two
  destroyers on one region is not redundancy — the weaker one running first disarms the stronger one, and
  every comment on both sides stays individually true.
- ⭐ **MUTATE TOWARD THE FAMILY'S OWN HISTORICAL DEFECT (new — produced `24REST-P1`).** A new detector for an
  old family should be tested with the family's *previous* defect, verbatim, not with a defect invented for
  it. If the detector authored to close `24SPILL`/`24STAGE` cannot see `24STAGE-P2` reintroduced in one
  character, it cannot see the family. The recorded mutants are drawn from the detector's own vocabulary; the
  family's history is the vocabulary it does not have.
- **INSTRUMENT WITH AN OPEN DESCRIPTOR, NOT A SECOND NAME** (method, earned by C5's failure).
- **FALSIFY THE FIX, NOT ONLY THE DEFECT** — C1–C9 ran against the session's own arms before anything was filed.
- **FALSIFY BY AN ADJACENT CONTROL** — the scratch file beside `job.py`; the crash path beside the success path.
- **CENSUS THE MECHANISM'S PERIMETER INDEPENDENTLY** — every `.Scan(` tree-wide, not only inside the gate's
  stated perimeter (C1).
- **TRIPWIRE BY ENFORCEMENT.**

⚠️ *Coverage: §4b's full intent pass NOT run (pass 80 ran it; slower cadence) — **but its self-check WAS**. I
re-read `docs/00` §1/§3/§5 FROM THE FILE before grading anything, and my working summary had **not** drifted.
What made the difference to a grade this pass was §1's ***"It can be captured; that is a design input, not an
edge case"*** — without that sentence held sharply, "unlinked but not overwritten" reads as a tidiness nit
rather than the exact threat `ShredStagingDir` was built for, and `24SPILL-P18` would have been filed LOW.
**Fourth consecutive pass in which reading `docs/00` from the file changed a finding's grade.** No drift
candidate in this delta: the fifth zeroize half reaches `docs/00` §3 in one link.*

Findings rate did not fall: **3 findings, 2 new probe classes, 9 cleared.**

---

## §7 TEARDOWN

`/tmp/p92` destroyed. Probe files (`cmd/scd/prover92_*.go`, `services/sandbox/prover92_tripwire_test.go`)
existed only in the clone. The `ComputeHalf` mutation and the recorded `g-rest-b` mutant were both reverted by
`git checkout` inside the clone and verified clean (`git status --porcelain` empty) before the clone was
removed. No `scd` process was launched by this pass; the probe listener was an in-process `net.Listen` closed
on return. The user's real `~/.ollama` was never read or written. `pgrep scd` clean. No spawned process
outlived the pass. The live tree carries only this file and three appended `OPEN-FINDINGS.md` rows.
