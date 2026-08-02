# AUDIT — PROVER PASS 93 (out-of-loop falsifier)

**Audited at** `3eaaba0b`. **Delta since pass 92 (`3b2676de`)** = `r59` (the owed `G-CELL-b` mutant, the new
`G-REST-d` arm, 8 rotted mutants re-authored) + the builder's `24SPILL-P18` fix (`9ee7fbd0`/`3eaaba0b`).

**Toolchain** go1.26.4 darwin/arm64, macOS 26.5.1, real hardware. Throwaway clone `/tmp/p93`, torn down.
**ALL VERDICTS RUN, NOT READ**, except where a clearance says "census" in as many words.

**3 FINDINGS: `24SPILL-P19` (HIGH), `24SPILL-P20` (HIGH), `24SPILL-P21` (MED). 8 CLEARED.**

⭐ **THE LAW OF THIS PASS: WHEN A DESTROYER IS REUSED IN A NEW TREE, RE-ASK WHO IS ALLOWED TO WRITE THERE.**
A destruction's refusals are calibrated to the threat model of the directory it was written for. Move it to a
directory with a different *writer*, and every refusal it makes on the operator's behalf becomes a tool in
the writer's hand. `ShredStagingDir` was written for `--provision-staging-dir`, a tree an **operator** fills
and the product may not own exclusively; its refusals protect the operator's files. `TRACKB-SEAL` Session 1
reused it verbatim for the compute root — a tree the product owns absolutely and whose only writer is
**model-generated code**, which `docs/00` §3 says is steerable by a poisoned corpus. The reuse was correct
about the destruction and silent about the writer.

---

## 1. `24SPILL-P19` (HIGH — tripwire-class)

### A compute job makes its own output permanently indestructible, and permanently breaks zeroize, with one allowed syscall

**Where.** `services/knowledge/staging_shred.go:283-300` (`containmentRefusal`, the `names > 1` arm) ×
`services/knowledge/staging_shred.go:718-724` (`ComputeHalf`) × `cmd/scd/compute.go:315-335` (`runDirs`'s
cleanup) × `cmd/scd/main.go:288` (the boot sweep) × `services/sandbox/sandbox.go` `buildProfile`'s
`(allow file-write* (subpath <scratchDir>))`.

**The property claimed.** `docs/00` §3: *"the single SE-wrapped DEK seals BOTH stores … so **one zeroize
renders the whole workspace unrecoverable**."* `cmd/scd/compute.go:275-291`: the compute run's plaintext is
destroyed by three mechanisms that all name the compute root — the per-run shred, the boot sweep, and
`knowledge.ComputeHalf`.

**The effect measured.** The generated program is the only writer of `scratch/`, and the Seatbelt profile
grants it `file-write*` there — which includes `link(2)`. A job that parks its output under **two names
inside its own scratch dir** is refused by all three destroyers, forever. Driven through the real
`sandbox.NewRunner()` + `WithWorkBase`, with a provisioned corpus file standing in for the state Phase-4
export creates:

```
RUN outcome=ok err=<nil> stdout="exfil parked under two names"

1) the per-run destruction — cmd/scd's `defer cleanup()`:
   ShredStagingDir -> …/scratch/.a: is a regular file with 2 names (hard links), so these bytes are
                      reachable from somewhere this destruction is not scoped to
   [after per-run shred] MISSION CORPUS READABLE AT …/scratch/.a (59 B, verbatim)
   [after per-run shred] MISSION CORPUS READABLE AT …/scratch/answer.txt (59 B, verbatim)

2) the boot sweep — main.go:288, the half a crash leaves to:
   Shred -> cryptoshred: 1 half(s) survived | Survived=[compute working plaintext]
   [after boot sweep] MISSION CORPUS READABLE AT …/scratch/.a (59 B, verbatim)
   [after boot sweep] MISSION CORPUS READABLE AT …/scratch/answer.txt (59 B, verbatim)

3) /v1/operator/zeroize's compute half — the appliance's last resort:
   Shred -> cryptoshred: 1 half(s) survived | Survived=[compute working plaintext]
   => handler answers: 500 "the crypto-shred did NOT complete", surviving: compute working plaintext
   [after zeroize] MISSION CORPUS READABLE AT …/scratch/.a (59 B, verbatim)
   [after zeroize] MISSION CORPUS READABLE AT …/scratch/answer.txt (59 B, verbatim)
```

The job's `os.link()` returned success under the real profile (`LINK ok`), so the write permission is not
theoretical. **ADJACENT CONTROL, same call, same second:** an ordinary single-named answer file is destroyed
correctly — `SHRED returned in 14ms: <nil>`, tree empty. The refusal is the whole difference.

**Two harms, and the second is the one with no way out.**

1. *Plaintext at rest.* Mission-derived bytes stay readable at a name on `/dev/disk3s5`
   `/System/Volumes/Data` — the durable volume — through the zeroize that `docs/00` §3 says renders the
   workspace unrecoverable. `docs/00` §1: *"It can be captured; that is a design input, not an edge case."*
2. *A permanently un-zeroizable appliance.* Every subsequent zeroize returns **HTTP 500** naming the
   surviving half, for the life of the box. The refusal's own remedy text is *"Remove the extra name, or
   point `--provision-staging-dir` at a directory the product owns"* — neither is available: the extra name
   is inside a directory the product created for one run, and `docs/00` §5 is *"no terminal, ever."* The
   operator is told their mission may still be recoverable and given no action that changes it.

**Honest bound, stated rather than discovered later.** The zeroize **fails loudly** — 500, naming the half,
never `{"zeroized":true}` (`cmd/scd/operator_zeroize.go:70-80`, verified by reading the handler and by
driving `cryptoshred.Shred` to the same error). This is not a silent tripwire falsification; `24ZERO-P2`'s
fix is doing its job. The mission **key** half still destroys, so the sealed stores still go. What survives
is the compute half's plaintext — which is exactly the class `TRACKB-SEAL` exists for. Today's corpus is
empty until Phase-4 provisioning exports one (`REPORT HOLE H-compute-corpus`), so the corpus-exfil arm is
cold; **the job's own computed output is not cold, and the permanent-500 denial needs no corpus at all.**

**Why the gate and its mutant both missed it (`docs/06` §0).** Every arm of every gate on this class plants
its own fixtures, as an **ordinary single-named regular file**, and then destroys them: `G-REST-a`/`-b`
compose the halves and plant; `G-REST-c` plants four locations under a `run-crashed/` tree; pass 92's own
clearance measured `scratch/` with an ordinary-file control. **No arm has the JOB do the planting** — so no
arm can express a file whose *shape* was chosen by the adversary rather than by the gate author. The mutant
vocabulary is drawn from the destroyer (`A DETECTOR'S MUTANT IS DRAWN FROM ITS OWN VOCABULARY`), and the
destroyer is *correct*: `containmentRefusal` does exactly what its comment says, and its comment is right for
the tree it was written for. The hard-link case **is** gated — in `gates/zeroize-staging`, where refusing is
the right answer. What is ungated is the *reuse*: `staging_shred.go:279-282` says in as many words that a
hard link with both names **inside** the dir is *"deliberately ungated … because it is the unresolved
question of whether the product owns `--provision-staging-dir` exclusively."* For the compute root that
question is not unresolved, and nothing re-asked it when the destroyer moved.

**Reachability / blast radius.** The writer is model-generated code. `docs/00` §3: *"The corpus is untrusted
text; a poisoned document is an attack, not a use case"*, and the `24INJ` saga established that an ingested
document can steer the model. One `os.link` in generated code — or one plausible-looking backup/atomic-write
idiom a model emits on its own — reaches it. No operator action, no network, no escape from the jail.

**FIX SHAPE (a property, not code).** *A destruction of a tree the product owns exclusively must not refuse
on the grounds that it cannot prove it owns the tree.* The compute root's destroyer needs a containment
answer derived from **who may write there**, not inherited from the staging dir's. Two properties for the
reviewer to choose between and gate: either the compute root's destruction resolves multi-linked entries
within a root it provably owns (all names inside ⇒ destroy), or the jail denies the job the ability to create
a second name at all. **And the gate that observes it must let the JOB choose the shape of what is
destroyed** — a destruction gate whose fixtures are all authored by the gate cannot see an adversarial
writer.

---

## 2. `24SPILL-P20` (HIGH — tripwire-class)

### The job outlives the jail's watchdog *and* the caller's destroyer, and writes plaintext back after a clean `<nil>` shred

**Where.** `services/sandbox/sandbox.go` `buildProfile`'s `(allow process-fork)` × `sandbox.go:305-327` (the
watchdog loop, `killGroup(pid)`) × `sandbox.go:249-265` (the `24SPILL-P18` fix's own comment) ×
`cmd/scd/compute.go:154` (`defer cleanup()`).

**The property claimed.** The `24SPILL-P18` fix's load-bearing sentence, `sandbox.go:155-157`: *"So `Run` no
longer removes a work dir it created under a base given here — **the caller's destroyer is the last writer,
by construction**, and it overwrites."* And `docs/01` §8's per-run bounds, wired at
`cmd/scd/compute.go:349-353` (`Wall`, `MaxRSSKB`, `MaxOutput`).

**The effect measured.** `(allow process-fork)` is in the profile because the interpreter needs it. A job
that forks, calls `setsid()` out of the process group `killGroup` kills, and closes its stdio so `cmd.Wait()`
does not block on the pipe, is **not** the last writer's problem — it is the last writer:

```
Run returned after 0s: outcome=ok err=<nil> stdout="forked a detached grandchild"
cleanup(): ShredStagingDir -> <nil>
   [immediately after the destruction] nothing under the run root
   [10s after the destruction] /scratch/late.txt (33 B) canary=true
```

`Run` reported `ok` in **0 s** against a 3 s wall. The destruction ran, walked a clean tree and returned
**`<nil>`** — so the honest *"plaintext SURVIVED its destruction"* log at `compute.go:331` never fires, and
`Gone()` was truthfully `true` at the moment it was asked. Ten seconds later the detached process wrote
mission-derived plaintext back into the run root, at a name, with no destroyer left scheduled.

**The resource bounds are escaped in the same move.** With `MaxRSSKB` set to 64 MiB, 20 s after `Run`
returned:

```
--- what the DETACHED process did, 20s after Run returned ---
rss burn ok, len=209715200
```

200 MB allocated, unwatched, on a 64 GB appliance, one detached process per compute request.

**THE CONTAINMENT ITSELF IS INHERITED, AND THAT IS THE CLEARANCE THAT BOUNDS THIS FINDING.** The same
detached process, in the same run, against a real off-loopback listener:

```
tcp denied: PermissionError
dns denied: gaierror
write-outside-scratch denied: PermissionError
read-home denied: PermissionError
escape.marker outside scratch exists: false
listener connections from the detached process: 0
```

Seatbelt survives `fork`+`setsid`. This is **not** a jailbreak: network stays denied, writes stay confined to
scratch, the operator's home stays unreadable. What escapes is the **watchdog**, the **resource caps**, and
the **destruction** — three things enforced by the Go parent, not by the kernel profile.

**Why the gate and its mutant both missed it.** `G-REST-d` — the arm r59 wrote precisely to observe this
destruction — holds a descriptor across `cleanup()` and asks *"were these bytes overwritten?"* It asks
**once, immediately**, which is the only moment at which the answer is yes. There is no arm anywhere that
looks at the tree again *after* the destruction returned `<nil>`, because a destruction that returns `<nil>`
over an empty tree is the definition of success everywhere else in this product. `L1.2`'s watchdog arms
(`G1.2i` kill latency) drive a job that *stays in its process group* — the mutant vocabulary is "does the
watchdog kill", not "is there something left to kill". And the fix's own sentence names the failure mode it
guarded against — *"a caller that supplies a base and does not destroy the tree"* — which is the caller's
half; the callee's job outliving both is not in either package's vocabulary.

**Reachability / blast radius.** Same reachability as `24SPILL-P19`: model-generated code, steerable per
`docs/00` §3. Composes with P19 — the detached write can itself be hard-linked, at which point it is both
post-destruction *and* permanently indestructible. Also note, separately from the spill: `Run` returned
`outcome=ok` and served an answer while the job was still executing, so the compute verb's answer is not
bounded by the wall it advertises.

**FIX SHAPE (a property, not code).** *A run is over when nothing it started can still write.* The property
for the reviewer to gate is the negative one, observed **after** the destruction reports success: no process
descended from the run survives `Run`'s return, and the run root is still empty some bounded time later. The
mechanism is the builder's — a session/PID-namespace-equivalent reap, or a destruction that is scheduled
after the last descendant is confirmed gone — but the observation must be *a second look at the tree*, not a
first look at the moment the destroyer chooses.

---

## 3. `24SPILL-P21` (MED)

### One of the two lines the `24SPILL-P18` fix names is observed by nothing; the exam is green without it

**Where.** `cmd/scd/compute.go:167` (`runner, err := sandbox.WithWorkBase(e.runner, runRoot)`) ×
`services/sandbox/sandbox.go:249-265` (the fix's comment) × `gates/rest-plaintext/g_rest_bytes_test.go:60,81`.

**The property claimed.** The fix's comment, `sandbox.go:264-265`: *"**TWO LINES IN TWO PACKAGES ARE WHAT
MAKE THE SENTENCE ABOVE TRUE; removing either one restores the finding, and only the gate holding a
descriptor across this call can tell.**"* The same claim is restated at `cmd/scd/compute.go:326-330`.

**The effect measured.** The first half of the sentence is true. The second half is false for one of the two
lines, and the asymmetry is total.

**MUTANT M1 — revert the jail's half** (`if r.workBase == "" { defer os.RemoveAll(work) }` →
unconditional `defer os.RemoveAll(work)`):

```
--- FAIL: TestGRestD_TheGeneratedCodesBytesAreDestroyedNotMerelyUnlinked (1.58s)
--- PASS: TestGRestA_NoMissionPlaintextSurvivesZeroize (2.71s)
--- PASS: TestGRestB_TheProductComposesTheHalvesThisUnitSweeps (0.00s)
FAIL  superconductor/gates/rest-plaintext  4.660s
```

Load-bearing, exactly as recorded — and `G-REST-a`/`-b` stay green under it, which is what makes the new arm
worth its keep.

**MUTANT M2 — remove the handler's half** (`sandbox.WithWorkBase(e.runner, runRoot)` → `e.runner`), a
mutation that **compiles**:

```
=== MUTANT M2 — full serial sweep, -tags gate -p 1, 65 packages ===
ok  superconductor/gates/rest-plaintext   4.629s
ok  superconductor/gates/compute          0.271s
ok  superconductor/gates/zeroize-plaintext 6.760s
… 64 ok, 1 FAIL
--- FAIL: TestA03_NoTestOnlyExports — 15 exported symbols with no production caller,
    including /tmp/p93/services/sandbox/sandbox.go:164:1 WithWorkBase
```

**The only thing that moved in 65 packages is the A03 ledger, from 14 to 15** — a gate that is
**committed RED by design** and whose movement is a number a human must count from the body. `G-REST-d`, the
arm the comment says is the one that can tell, is **green under M2**: it calls `sandbox.NewRunner()` at
`g_rest_bytes_test.go:60` and `sandbox.WithWorkBase(runner, runRoot)` at `:81` — it composes the rebase
**itself**, so it observes the jail's half and is structurally blind to the handler's.

**What M2 actually does to the bytes** (measured, real runner, no rebase):

```
process temp dir = /var/folders/64/f4wgkk2x0p536kq4z8l_tlmm0000gn/T/
l12run-* dirs remaining in the process temp dir after Run: 0
is the process temp dir inside the appliance's compute root? false
/dev/disk3s5 … /System/Volumes/Data
```

The generated code lands outside the compute root, on the durable volume, and is **unlinked, not
overwritten** — `CENSUS-TRACKB-SEAL-S1 §4` and `24SPILL-P18` restored *simultaneously*, with a green exam.

**Why the gate and its mutant both missed it.** The unit's whole fixture discipline is to compose the product
mechanisms rather than boot the product (`G-REST-a` composes the halves; `G-REST-d` composes the runner). That
is what makes the arms fast and hermetic, and it is exactly `H-r56-1`'s law — **a hermetic fixture cannot
express the defect its own absence creates**. The one arm with no fixture in it, `G-REST-c`, plants into a
`run-crashed/` tree rather than driving a live compute request, so it too never reaches `compute.go:167`. And
no mutant can be owed here, because the mutant would have to be written against a line whose removal the unit
cannot observe.

**Reachability / blast radius.** Latent — the line is present and correct at HEAD. Graded MED on the class:
this is a load-bearing product line, named by two comments as load-bearing, protected by nothing, one edit
from restoring two closed HIGH findings at once, with the only signal being `A03` ticking from 14 to 15
inside a permanently-failing ledger.

**FIX SHAPE (a property, not code).** *An arm that observes a composition must not compose it.* The property:
the destruction's reach over the generated code is observed on a path that reaches
`cmd/scd`'s handler wiring — the runner the arm drives must be the one the **product** rebased, not one the
arm rebased for it. Secondarily, and separately: *a permanently-RED ledger cannot carry a signal*, because a
count that must be read out of a failure body is a count nobody reads (`H-S2-5`'s family; the mechanical fix
is the same one `r59` earned — make the number print itself).

---

## 4. CLEARED (8) — the fix's own arms falsified first

| # | Cleared | How |
|---|---|---|
| C1 | **The `24SPILL-P18` fix genuinely works on the normal path** | Real Seatbelt runner + `WithWorkBase` + real `ShredStagingDir`, descriptor held across the destruction: `BEFORE: 47 B, canary present=true` → `AFTER: 47 B, canary present=false, verbatim=false`, `path still exists after shred: false`. Adjacent control in `scratch/` overwritten in the same call. The defect pass 92 filed is closed. |
| C2 | **`G-REST-d` is load-bearing, and the owed mutant (`H-P18-1`) is real** | M1 above: reds in 1.58 s while `G-REST-a`/`-b` stay green. MEASURED, not reasoned — the reviewer's owed mutant will red. |
| C3 | **The destroyer is FIFO-safe** | A job's `os.mkfifo` in scratch (`FIFO ok` — the profile allows it) is refused **by name without being opened**: `SHRED returned in 13ms`, no block, and the answer file beside it was still destroyed. `24COST-P1`'s *"no size bound binds a FIFO"* lesson is absorbed here; the destroyer does not open what it cannot classify. |
| C4 | **`WithWorkBase` cannot cross-contaminate concurrent runs** | `rebased := *sr` (`sandbox.go:175`) — a value copy, never a receiver mutation. Census + read: no path leaves `e.runner` pointing at a destroyed tree, so compute cannot break itself after the first request. |
| C5 | **The fix's stated reciprocal is discharged on every path** | `defer cleanup()` is established at `compute.go:154`, *before* the rebase and before every subsequent return (`WithWorkBase` refusal, `Run` refusal, envelope failure, record failure) and during panic unwinding. Census of the handler, stated as census not drive. |
| C6 | **A03 = 14, unmoved, and `WithWorkBase` absent from it at HEAD** | Which is what makes M2's `+1` attributable to that one line and nothing else. |
| C7 | **`G-REST-c` — the arm the loop has never run — PASSES for real** | `-tags 'gate livegate'`: `4 planted location(s) before the zeroize`, *"left ZERO of 4 planted locations readable, swept in every encoding"*, `--- PASS (4.28s)`. **Not a `t.Skipf`** — checked, because a SKIP reading `ok` is on the standing hazard list. The standing ⚠️ is cleared. |
| C8 | **The kill paths reap before returning** | Every watchdog branch (`ctx.Done`, `wall.C`, RSS) does `killGroup(pid)` then `<-done` before `break loop`, so a job that stays in its process group is dead before the caller's destroyer runs. `24SPILL-P20` is the escape from this, not a hole in it. |

---

## 5. TRIPWIRES (`docs/06` §3 — checked every pass)

| Tripwire | Verdict |
|---|---|
| **The sandbox denies network** | **HELD BY ENFORCEMENT.** Off-loopback listener at `192.168.0.124:57289`, proven reachable from outside in the same second (`CONTROL dial err=<nil> hits=1`); jailed job got `tcp denied: PermissionError / http denied: URLError / curl denied: CalledProcessError / dns denied: gaierror`, **listener delta 0**. Re-proven for the **detached** process too (§2) — `hits=0`. |
| **The seal fails closed** | HELD — `gates/provision-reopen` 7.376 s, `gates/provision-dek` 0.296 s. |
| **Provenance never launders** | HELD — `gates/L4/l41` 0.366 s, `gates/L4/l42` 0.326 s, named exactly (`./gates/L4/...` reports `no packages to test` and exits 0). |
| **The record is append-only** | HELD — `gates/L5` 6.071 s, `gates/record-wiring` 20.348 s, `gates/retraction` 0.306 s. |
| **No unauthenticated loopback file read** | HELD — `gates/wire` 12.272 s, `gates/verbs` 9.230 s. |
| **"One zeroize renders the whole workspace unrecoverable"** (`docs/00` §3) | ⚠️ **FALSIFIED AT A NEW MEMBER, AND THIS TIME PERMANENTLY** — `24SPILL-P19`. Unlike `24SPILL-P18` it does not merely leave bytes behind: it leaves them behind through *every* future zeroize, and converts the operator's zeroize into a standing 500 with no remedy available on a box with no terminal. |

**Four of the five were re-proven by running the LOOP'S OWN gates — agreement, not independent
falsification; only the sandbox was proven by enforcement.** Suite at HEAD: one serial invocation,
`-tags gate -p 1`, **65 packages, 64 `ok`, single RED is A03 = 14**, the expected ledger
(`H-b60-12`'s tree-mutating concurrency hazard avoided deliberately; package count printed before the run,
per `r59`'s own mechanical fix).

**Unreachable-by-prover this pass:** raw-APFS block recovery of unlinked bytes · the packaged `.app`/launchd
path · a configured macOS SYSTEM proxy end to end · `L2.3`'s RAM scratch (`hdiutil`) — **noted with force
this pass, because `docs/00` §3 names L2.3's whole-volume canary scan as the *proof* of the sentence
`24SPILL-P19` falsifies** · **`G13e` in any clone, still unreachable after many consecutive passes — the
standing operator-lane concern, re-confirmed not re-filed** · a real Ollama swapped under a live `scd`.

---

## 6. PROBE CLASSES RUN (6, two new)

1. ⭐ **ASK WHO IS ALLOWED TO WRITE IN THE TREE A DESTROYER WAS MOVED INTO (new — produced `24SPILL-P19`).**
   A destruction's *refusals* encode a threat model about the directory's owner. Reuse moves the destruction
   and leaves the threat model behind. The tell is textual and was sitting in the source: a comment saying a
   case is *"deliberately ungated … because it is the unresolved question of whether the product owns
   [this directory] exclusively"* — reused, verbatim, into a directory whose ownership is not in question and
   whose writer is the adversary.
2. ⭐ **LOOK AT THE TREE AGAIN AFTER THE DESTRUCTION SAYS `<nil>` (new — produced `24SPILL-P20`).** Every
   destruction gate in this product asks its question at the moment the destroyer chooses. A job that outlives
   its own jail writes after that moment, and a `<nil>` return over an empty tree is indistinguishable from
   success right up until it is not. Probe by sleeping and re-walking.
3. **Falsify the FIX, not only the defect** — C1, C2, C5, C8 all ran against the builder's own arms before
   anything was filed; `24SPILL-P18` is genuinely closed.
4. **Measure the mutation, never reason it** — M1 and M2 were applied and executed, not argued. M2's
   green-across-65-packages is the whole of `24SPILL-P21`.
5. **Falsify by an ADJACENT CONTROL** — ordinary file beside hard-linked; FIFO beside answer file; honest job
   beside detached job; jailed process beside the same jail's detached descendant.
6. **Tripwire by ENFORCEMENT** — the off-loopback listener, run twice (parent and detached descendant).

**Findings rate did not fall:** 3 findings, 2 new classes, 8 cleared.

⚠️ *Coverage note (§4b): the full intent pass was NOT run (pass 80 ran it; slower cadence) — but its
**self-check was**, re-reading `docs/00` §1/§3/§5 from the file before grading anything. My working summary
had **not** drifted. What reading from the file changed: §3's crypto-shred bullet names **L2.3's whole-volume
canary scan as its own proof**, and L2.3 is precisely the gate no prover pass can execute in a clone — so the
sentence `24SPILL-P19` falsifies cites as evidence a measurement the out-of-loop role has never been able to
make. That moved P19 from "a leak" to tripwire-class. §5's *"no terminal, ever"* is what turned P19's
permanent 500 from an availability nit into the half of the finding with no way out. **Fifth consecutive pass
in which reading `docs/00` from the file changed a finding's grade.** No drift candidate in this delta: the
`24SPILL-P18` fix reaches `docs/00` §3 in one link.*

**Teardown.** `/tmp/p93` and every probe work dir destroyed; both mutations (`services/sandbox/sandbox.go`,
`cmd/scd/compute.go`) reverted and `git status` verified clean inside the clone before removal; all probe
sources deleted from the clone before the HEAD sweep. No `scd` launched (`pgrep scd` shows only the user's
own GnuPG `scdaemon`). Probe listeners were in-process `net.Listen`. The user's real `~/.ollama` was never
read or written. Detached probe processes exited on their own `os._exit(0)` and were confirmed gone
(`pgrep -f l12run` → 0).
