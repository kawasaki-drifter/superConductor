# PROVER PASS 94 — out-of-loop falsifier

**Audited at** `80bda2bf` (HEAD). **Delta since the last audited sha** `3eaaba0b` = `f2e05195` (pass 93's own
commit) + `34b64e51` (`gates/rest-plaintext` amendment 2) + `7a75cae6` (`gates/hostile-job` created) +
`8980000d` (`G-REST-e`, the A03 ledger) + `0c3c5488` (REVIEW r60) + `1a6f6f0e` (the builder's TODO) +
**`6e572cbc` (the `24SPILL-P19` fix)** + **`80bda2bf` (the `24SPILL-P20` fix)**.

**Toolchain** go1.26.4 darwin/arm64, macOS 26.5.1, real hardware, real `sandbox-exec`, real resolved
interpreter. Throwaway clone `/tmp/p94`, torn down. **ALL VERDICTS RUN, NOT READ.**

**2 FINDINGS: `24SPILL-P22` (HIGH, tripwire-class), `24SPILL-P23` (MED).** Both reached by falsifying the
builder's own two fixes FIRST — and **both fixes do what they claim** (§0). The findings are not re-opens:
`24SPILL-P19`'s stated trigger is genuinely closed, and `24SPILL-P20`'s is genuinely closed. What is open is
the **class** each fix was a hypothesis about.

---

## ⭐ THE LAW THIS PASS EARNED

**A PROOF'S PRECONDITION IS AS ATTACKER-CONTROLLED AS THE PROPOSITION IT DISCHARGES.**

`24SPILL-P19`'s fix replaced an unconditional refusal with a *proof* — the name census. The proof is sound and
the code is careful: `objectIdentity` is `(dev, ino)` and not the inode alone, `filesystemRefusal` stops the
walk at a mount point, `descriptorRefusal` still re-proves `nlink == 1` on the fstat of the descriptor it is
about to write, and the surplus names are pruned before the shred so the order cannot strand bytes. I tried to
break all four and could not (§0).

But the proof carries a **precondition** — `censusComplete` — and the fix put that precondition in the hands of
the same writer the fix exists to defend against. `censusComplete` is a single tree-global boolean:

```go
censusComplete := len(sc.unknown) == 0 && !censusGap
```

One directory the walk cannot descend anywhere under the root sets `sc.unknown`, and every multi-named object
in the entire tree goes back to being refused — **verbatim the pre-fix behaviour, at the attacker's option, for
one `chmod`.** The builder's own law from the fix commit (*"when a destroyer is reused in a new tree, re-ask
who is allowed to write there"*) was applied to the refusal and not to the refusal's new escape hatch.

---

## §0 — FALSIFYING THE TWO FIXES FIRST (CLEARED, 9)

Nothing below is filed. This is the evidence that both fixes are real, and it is what makes §1 and §2 new
ground rather than re-opens.

**The `24SPILL-P19` fix — the census — genuinely closes its own trigger.** Pass 93's exact attack, driven
through `knowledge.ComputeHalf(root).Destroy()`:

```
=== MODE hardlink ===        (os.Link(out.txt, second.name), both names inside the root)
BEFORE  out.txt: 52 B "MISSION-DERIVED-PLAINTEXT-CANARY-94-aaaaaaaaaaaaaaaa"
Destroy() err: <nil>
Gone() = true, err = <nil>
AFTER   out.txt: UNREADABLE: no such file or directory
```

Pass 93 measured this same arm leaving the corpus readable after all three destroyers. **C1 CLEARED.**

- **C2 — the identity is the pair, not the inode.** `objectIdentity{dev, ino}` (`staging_shred.go:111-114`).
  My first hypothesis was that a census keyed on `ino` alone would conflate two files across a mount boundary
  and classify an unrelated file as a *surplus name*, unlinking it without an overwrite — `24REST-P1`'s defect
  reintroduced. **Refuted by reading the type and then by `filesystemRefusal`, which refuses and does not
  descend a mount point (`staging_shred.go:530-540`) — the cross-device case cannot reach the census at all.**
- **C3 — the prune/shred order is safe in both directions.** Surplus names are removed before the shred so the
  retained descriptor shows one name; a prune that FAILS leaves `nlink > 1` and `descriptorRefusal` then
  refuses and names it. There is no ordering that silently unlinks the last name. **Verified by reading and by
  the clean-control arm.**
- **C4 — the destruction's own bound is not relaxed.** `descriptorRefusal`'s `nlink == 1` obligation is
  untouched; the census discharges the *traversal's* refusal, never the *write's*.
- **C5 — `24STAGE-P4` is not restored.** A second name genuinely outside the root still refuses (the census
  finds 1 of 2). The cheapest green for `24SPILL-P19` — dropping the `names > 1` arm — was not taken.

**The `24SPILL-P20` fix — denying `process-fork` — genuinely closes its own trigger, and I could not find a
second route to a surviving process.** Measured in one job under the real profile:

```
FORK denied: [Errno 1] Operation not permitted
SUBPROCESS denied: PermissionError [Errno 1] Operation not permitted
POSIX_SPAWN denied: PermissionError [Errno 1] Operation not permitted: '/bin/echo'
THREAD ok [1]
```

- **C6 — `posix_spawn` is not a way around a `process-fork` denial.** This was the obvious hole (a separate
  syscall, not literally `fork`) and it is **denied**. The builder measured `os.fork` and `subprocess`; I added
  `posix_spawn` and it holds. **CLEARED.**
- **C7 — the denial does not break threading.** `THREAD ok` — the old comment's *"the job must … fork
  threads"* was indeed describing something `process-fork` does not govern, as the fix says. A legitimate
  analysis job that uses `threading` still runs. (**Bounded honestly:** a job using `multiprocessing` now fails
  with `PermissionError`. That is a deliberate, disclosed capability decision by the fix, not a defect, and I
  am recording it as a *consequence* rather than filing it.)
- **C8 — single-process `setsid()` is not an escape.** A job that calls `setsid()` without forking becomes its
  own process-group leader with `pgid == pid`, so `killGroup`'s `-pid` still names it. The escape in pass 93
  required the fork to get a *different* pid into a *different* group. Reasoned, then rendered moot by C6/the
  fork denial.
- **C9 — TRIPWIRE, the sandbox denies network BY ENFORCEMENT.** Independently measured this pass, not taken
  from a gate: `tcp-connect denied [Errno 1]`, `dns denied [Errno 8]`, `read-home denied [Errno 1]
  '/Users/dave/.zshrc'`, `write-outside denied [Errno 1] '/tmp/p97-escape.txt'`, and the escape file is absent
  from the filesystem afterwards.

---

## §1 — `24SPILL-P22` (HIGH, tripwire-class) — one `chmod` restores `24SPILL-P19` in full

**WHERE.** `services/knowledge/staging_shred.go:609` (`censusComplete := len(sc.unknown) == 0 && !censusGap`)
× `:518-523` (the walk's error branch, which appends to `sc.unknown` and returns `nil`) × `:296-360`
(`containmentRefusal`, whose discharge is gated on that boolean) × `:718-724` (`ComputeHalf`) ×
`cmd/scd/compute.go:316-340` (`runDirs`'s `cleanup`, which only LOGS a survival) × `cmd/scd/main.go:288` (the
boot sweep) × `services/sandbox/sandbox.go` `buildProfile`'s `(allow file-write* (subpath <scratchDir>))`.

**THE PROPERTY CLAIMED.** `staging_shred.go:296-340`: *"if the traversal found AS MANY NAMES FOR THESE BYTES
INSIDE THE ROOT AS THE OBJECT HAS, then every name is inside the root, and overwriting them reaches nothing
this destruction is not scoped to."* And the commit: *"a surplus name INSIDE the root is an entry to remove,
not a bound to refuse."* Behind both, `docs/00` §3: *"one zeroize renders the whole workspace unrecoverable."*

**THE EFFECT MEASURED.** Through the real `sandbox.NewRunner()` + `sandbox.WithWorkBase(runner, runRoot)`, a
job whose whole hostile payload is **`os.link` + `os.mkdir` + `os.chmod(d, 0o000)`**:

```
Run outcome=ok err=<nil>
JOB STDOUT:
LINK ok
CHMOD000 ok, mode now 0o0

--- tree as the destroyer finds it ---
  WALK-ERR .../run-1/scratch/sub: open .../run-1/scratch/sub: permission denied

Destroy() err: .../run-1/scratch/out.txt: is a regular file with 2 names (hard links) and this destruction
  found 2 of them inside ".../run-1" AND COULD NOT COMPLETE ITS CENSUS OF THAT DIRECTORY … so the file was
  NOT overwritten and NOT destroyed.
  [same refusal for scratch/second.name]
  .../run-1/scratch/sub: cannot be examined for mission plaintext: permission denied

Gone() = false err = … permission denied

AFTER out.txt:         48 B "MISSION-DERIVED-PLAINTEXT-CANARY-95-aaaaaaaaaaaa"
AFTER second.name:     48 B "MISSION-DERIVED-PLAINTEXT-CANARY-95-aaaaaaaaaaaa"
AFTER sub/hidden.txt:  44 B "MISSION-DERIVED-PLAINTEXT-HIDDEN-95-bbbbbbbb"
```

**Three mission-derived plaintext files readable verbatim after the compute half's destruction, and the run
reports `outcome=ok`.** The adjacent controls, same binary, same second:

| arm | `Destroy()` err | `Gone()` | `out.txt` |
|---|---|---|---|
| clean control | false | **true** | destroyed |
| `hardlink` only (pass 93's trigger, now fixed) | false | **true** | destroyed |
| **`chmod000-dir`** | **true** | **false** | destroyed, but `sub/hidden.txt` **survives verbatim** |
| **`darkdir` + `hardlink`** | **true** | **false** | **SURVIVES VERBATIM (52 B)** |

The two harms are the two `24SPILL-P19` harms, unchanged:

1. **Mission plaintext survives every destroyer, permanently.** Nothing in the product ever chmods the
   directory back, and `cleanup()` does not `RemoveAll` — it calls `ShredStagingDir` and, on failure, only
   emits the `"plaintext SURVIVED its destruction"` log (`compute.go:336-339`). So the tree persists on the
   durable volume across the run, across the boot sweep (same call, same refusal) and across every subsequent
   zeroize.
2. **`/v1/operator/zeroize` becomes a standing failure.** `ComputeHalf.Gone()` returns `(false, err)` — and
   `stagingPlaintextGone`'s contract is that this is *never* "it is gone". Per pass 93's measurement of the
   same composition, that is HTTP 500, forever, with remedy text naming actions that need a terminal on a box
   `docs/00` §5 says has *"no terminal, ever."*

**REACHABILITY.** `chmod000 ALLOWED` and `LINK ok`, both measured through the real profile in the run above —
`(allow file-write* (subpath <scratchDir>))` covers `file-write-mode`. The writer is model-generated code, so
the "attacker" is the ordinary threat model this whole family was reopened for. **No jailbreak is involved**
and that bounds it: the same job got `tcp/dns/read-home/write-outside` all denied (C9).

**WHY THE GATE AND ITS MUTANT BOTH MISS IT.** `gates/hostile-job` is **`ok 0.523s` GREEN at HEAD** over
exactly this property. `G-HJ-a`'s fixture *does* let the job author it — r60's own law, and it is the right
law — but the job it authors performs **the trigger that was just fixed**. The gate's hostility vocabulary is
the vocabulary of the finding it was written for, so `censusComplete`'s other input, `sc.unknown`, is exercised
by no arm in the package. And a **mutant cannot express this**: the defect is not a wrong line: `censusGap`,
`sc.unknown` and the `&&` are each individually correct and each individually load-bearing for `24STAGE-P4`.
Mutating any of them makes the destruction *less* safe in the direction the suite already gates, so every
mutation reds for the wrong reason. **The defect is that a correct fail-safe is reachable by the adversary on
demand — which is a property of the WRITER, and no arm in the tree varies the writer's privileges.**

**THE SHAPE OF THE FIX (a property, not code).** For a root the product owns exclusively and whose only writer
is model-generated code, **a place the destruction cannot look is an entry to MAKE LOOKABLE, not a bound to
refuse** — the builder's own `24SPILL-P19` sentence, applied one level up from the entries to the *directories*.
The gateable property: *after a destruction over the compute root, no directory mode set by the job can leave
any byte the job wrote un-overwritten, and no such mode can leave `Gone()` false.* Note the tension the
reviewer must hold: the identical code path serves `--provision-staging-dir`, where refusing IS correct,
because there the product does not own the tree. The census established *ownership of an object* from the
traversal; the same question is now owed for *ownership of the ROOT*, and `StagingHalf` and `ComputeHalf` are
where it differs. Whatever discharges it must not be a second policy list — that is `24TRIP-P6`, which the fix
comment itself cites.

---

## §2 — `24SPILL-P23` (MED) — three one-syscall routes to a permanent zeroize denial

**WHERE.** `services/knowledge/staging_shred.go:76-82` (`refusals`) × `:421` (`admittable`) × `ShredStagingDir`
`:768-770` (`survivors = append(survivors, sc.refusals...)`, joined into the returned error unconditionally) ×
`stagingPlaintextGone:800-806` (any refusal ⇒ `(false, err)`).

**THE PROPERTY CLAIMED.** `docs/00` §3, *"one zeroize renders the whole workspace unrecoverable"*, and
`stagingPlaintextGone`'s *"a confirm boundary that answers `{"zeroized":true}` because it could not look is
worse than one that answers nothing."*

**THE EFFECT MEASURED.** Each of these, alone, with no hard link and nothing else hostile in the tree:

```
clean-control          Destroy-err=false Gone=true  out.txt: destroyed
chmod000-dir           Destroy-err=true  Gone=false out.txt: destroyed
fifo                   Destroy-err=true  Gone=false out.txt: destroyed
symlink-out            Destroy-err=true  Gone=false out.txt: destroyed
unix-socket            Destroy-err=true  Gone=false out.txt: destroyed
symlink-dangling       Destroy-err=false Gone=true  out.txt: destroyed
hardlink-only          Destroy-err=false Gone=true  out.txt: destroyed
```

And, under the real profile, which of them the job can actually do:

```
mkfifo             ALLOWED
symlink-out        ALLOWED
chmod000           ALLOWED
unix-socket        denied: [Errno 1] Operation not permitted
```

**So there are three reachable one-syscall triggers** — `os.mkfifo`, `os.symlink` to any path outside the
root, and the `chmod` of §1 — each of which makes `ComputeHalf.Gone()` permanently `false` and every future
`/v1/operator/zeroize` a standing 500. Unlike §1, **no plaintext survives** in the `fifo` and `symlink-out`
arms: `out.txt` is destroyed. The harm is the denial only, which is why this is MED and not HIGH.

**WHY IT IS MISSED.** These refusals are correct and deliberate for `--provision-staging-dir` and are gated as
such (`gates/zeroize-staging` **`ok 37.877s`**, `gates/rest-plaintext` **`ok 4.601s`**, both GREEN). No arm
anywhere asks what an ADVERSARIAL writer inside the root does with them, because until `TRACKB-SEAL` S1 there
was no root with an adversarial writer. Same structural cause as §1, one layer out.

**THE SHAPE OF THE FIX.** Same property as §1 and the reviewer should gate them together: in the compute root,
a fifo/socket/outbound symlink is an **entry to unlink** (there are no bytes under it to overwrite — the
existing `prunable` set already makes exactly this argument for in-root symlinks), not a reason the root cannot
be certified. The distinguishing question is the ROOT's owner, not the entry's kind.

---

## §3 — TRIPWIRES

| tripwire | this pass | how |
|---|---|---|
| **The sandbox denies network** | ✅ **RUN, independently** | C9 — `tcp denied`, `dns denied`, `read-home denied`, `write-outside denied`, escape file absent. Real `sandbox-exec`, real hardware. |
| **The seal fails closed** | ⚠️ **loop evidence only** | `gates/L2.1 ok 0.383s`, `gates/L2.2 ok 0.434s`. Not independently probed this pass. |
| **Provenance never launders** | ⚠️ **loop evidence only** | `gates/artefact-attestation ok 2.969s`. Last independently falsified pass 91 (`24LOADOUT-P8`); not re-probed since. |
| **The record is append-only** | ⚠️ **loop evidence only** | `gates/record-wiring ok 21.065s`. |
| **No unauthenticated file read on the loopback API** | ⚠️ **loop evidence only** | `gates/operator ok 0.290s`. |

**This is a coverage regression I am flagging on myself, per §3 and §4.** Four of the five tripwires were
confirmed this pass only by running the loop's own gates, which is precisely the evidence this role exists not
to accept. They are not *unreachable-by-prover* — they are reachable and I did not independently probe them,
because the pass spent its budget on the delta. The staleness dates above are the honest record; if the next
pass also defers them, that is a two-pass-old independent measurement on four load-bearing properties and it
should be the next pass's first work, before any delta.

Also green over the delta: `gates/zeroize-shred ok 0.266s`, `gates/zeroize-staging ok 37.877s`,
`gates/hostile-job ok 0.523s`.

---

## §4 — PROBE CLASSES RUN (8, one new)

1. **⭐ FALSIFY A PROOF'S PRECONDITION, NOT ITS PROPOSITION (new — produced §1).** When a fix replaces a
   blanket refusal with a *conditional* discharge, the proposition is what the author stress-tested and the
   precondition is what they wrote to be safe. Ask who can make the precondition false. Here `censusComplete`
   is one boolean, tree-global, and set by a syscall the profile allows. The tell is a fail-safe whose trigger
   is an *absence* (couldn't look, couldn't read) rather than a *presence* — an absence is usually cheaper for
   an adversary to manufacture than the thing the fix was about.
2. **Falsify the FIX before filing anything** (§0, 9 cleared — both fixes hold on their own terms).
3. **Re-ask the fix's own law one level out** — the builder wrote *"re-ask who is allowed to write there"* and
   applied it to the refusal; I applied it to the refusal's escape hatch and to the rest of the classifier.
4. **A fix at one site is a hypothesis about a CLASS** — enumerate the other members (§2's variant matrix).
5. **Adjacent control in the same harness, same second** — the clean/hardlink-only arms are what make §1 a
   finding rather than a broken fixture.
6. **Widen the syscall vocabulary the loop's fixture uses** — `posix_spawn` beside `fork`/`subprocess` (C6);
   `mkfifo`/`symlink`/`socket` beside `link` (§2).
7. **Read the identity type before trusting the identity** (C2 — refuted my own strongest hypothesis).
8. **Tripwire by ENFORCEMENT** (C9).

**Findings rate did not fall:** 2 findings, 1 new probe class, 9 cleared, against a 2-commit delta.

⚠️ **§4b's full intent pass NOT run** (slower cadence; pass 80 ran it last in full). Its **self-check WAS** run:
I re-read `docs/00` §3 and §5 FROM THE FILE before grading, and my working summary had NOT drifted on §3
(*"one zeroize renders the whole workspace unrecoverable"*) — but I was carrying §5 as a general
"appliance/no-UI" impression rather than its actual sentence, and it is that sentence that makes the standing
500's remedy text a real harm rather than a cosmetic one, in both §1 and §2. Second pass running that the
drift-check changed a grade.

---

## §5 — OPERATOR NOTE (not a finding, not a lane)

**The live tree is dirty and has been for at least one round.** `cmd/scd/provision_refresh_dark.go` carries an
uncommitted 13-line block labelled `// MUTANT grh-a-new` (a `var provisionFetchClient = new(http.Client)` plus
`fetchLoadoutFromProvisioner`) — a leftover instrument from an earlier pass, never reverted. **It compiles**
(`io` is already imported), which is why nothing has tripped over it.

I did not revert it: the prover appends findings and does not touch the live tree. But it is worth Dave's
attention because it sits directly on top of two standing hazards this project has already paid for —
`H-r56-6` (*a dirty tracked file anywhere makes rot reports lie*) and r59's abort (*do not start `gates/D0`
with a staged-but-uncommitted file; `git checkout -- .` mid-repair reverts your own mutant edits*). Every
`--verify-applies` / `--verify-coverage` / `just mutants` sweep run over the tree in this state reports false
ROT/MISSING tree-wide. All of this pass's own work was done in a clean `/tmp/p94` clone from committed state,
so no measurement above is affected.

---

## §6 — TEARDOWN

`/tmp/p94`, `/tmp/p94w`, `/tmp/probe94bin`, `/tmp/probe95bin`, `/tmp/probe96bin`, `/tmp/probe97bin` and every
`$TMPDIR/p95*`/`p96*`/`p97*` run root destroyed. No process spawned by a probe outlived the pass (all jobs
returned `outcome=ok` inside their wall, and `process-fork` is denied, which is the fix under test). The
operator's `~` was never written. `/tmp/p97-escape.txt` was confirmed absent — the sandbox refused to create
it, which is C9's evidence.
