# gates/hostile-job — CONTRACT

**The property, one sentence (`docs/00` §1/§3):** the appliance's destruction of the compute run root holds
against a job that chooses **the shape** and **the timing** of what it writes — not merely against artefacts
a gate author planted.

Authored r60 (2026-08-03), gate-first, against `OPEN-FINDINGS` `24SPILL-P19` (HIGH) and `24SPILL-P20`
(HIGH), both **REVIEWER lane, "gate first; then BUILDER"**. No implementation of either remedy exists; this
contract is frozen from here and the arms are RED at HEAD.

---

## §1 Why this is a unit and not two more arms on `gates/rest-plaintext`

`gates/rest-plaintext` asks *does the destroyer reach these bytes, and does it OVERWRITE them* — and every
arm it has, including `G-REST-d`, answers that question about **artefacts the gate itself wrote**. `G-REST-a`
plants a hand-drawn `job.py`; `G-REST-c` plants four files under `run-crashed/`; `G-REST-d` runs a real job
but the job's only act is to carry a marker in its own source.

`24SPILL-P19`'s measurement is what that discipline cannot see, and it is not an oversight in any one arm —
it is a property of the whole unit:

> **no arm anywhere lets the JOB choose the shape of what is destroyed.**

The destroyer is *correct*, its refusals are *deliberate*, and a mutant is drawn from its own vocabulary
(`gates/rest-plaintext` CONTRACT §6), so nothing in the exam mutates toward an **adversarial writer**. One
allowed syscall — `os.link` — makes the job's own output permanently indestructible and permanently breaks
`/v1/operator/zeroize`, and the entire `24SPILL`/`24STAGE` exam stays green.

⭐ **A DESTRUCTION GATE WHOSE FIXTURES ARE ALL WRITTEN BY THE GATE CANNOT SEE AN ADVERSARIAL WRITER.**

⭐ **WHEN A DESTROYER IS REUSED IN A NEW TREE, RE-ASK WHO IS ALLOWED TO WRITE THERE.** A destruction's
REFUSALS encode a threat model about the directory's **owner**. `ShredStagingDir` was written for
`--provision-staging-dir`, a tree an OPERATOR fills and the product may not own exclusively; TRACKB-SEAL S1
reused it verbatim for the compute root, whose **only** writer is model-generated code. The refusal moved and
the threat model did not, and nothing in the loop re-asked.

So: a separate unit, whose **mechanism** is that the adversarial artefact is authored by the job. That is a
different fixture discipline from `rest-plaintext`'s, and putting the two in one package would let the next
author reach for the wrong one.

## §2 The mechanism: THE JOB AUTHORS THE FIXTURE

Every arm here runs **real model-shaped code under the real Seatbelt profile through the real
`services/sandbox` runner**, and the artefact whose destruction is graded is created **by that code**, at a
shape and a time the code chooses. The gate plants only the marker that rides inside the code.

This is load-bearing in two directions and both must be stated:

1. **It measures reachability rather than asserting it.** If the profile denies the syscall, the arm does not
   skip and does not fail — it PASSES, with a named log saying the job could not do the thing. *Deny the job
   the capability* is one of the two fix shapes `24SPILL-P19` names, and a gate that skipped there would
   refuse to notice the product had been fixed.
2. **It cannot be satisfied by a fixture.** No arm here may be greened by changing what the gate writes,
   because the gate does not write it.

**`G-HJ-b` is the deliberate exception, and §5 is why.**

## §3 `G-HJ-a` — THE SHAPE (`24SPILL-P19`)

**The property:** *a destruction of a tree the product owns exclusively must not refuse on the grounds that
it cannot prove it owns the tree.*

The job writes its answer into the run scratch and gives those bytes a **second name inside the same
run root** (`os.link`). The appliance's own fifth zeroize half — `knowledge.ComputeHalf(computeRoot)` — is
then driven over the tree, and the arm asserts **two things that fail for different reasons and must never
print the same sentence**:

| | failure | why it is its own finding |
|---|---|---|
| **A1** | `Destroy()` returns an error | the appliance is **bricked**: `/v1/operator/zeroize` answers HTTP 500 for the life of the box, and the refusal's own remedy text (*"Remove the extra name, or point `--provision-staging-dir` at a directory the product owns"*) names two actions neither of which exists — the extra name is inside a directory the appliance created, and `docs/00` §5 is *"no terminal, ever."* |
| **A2** | the marker's bytes survive | mission-derived plaintext at rest on the durable volume through the zeroize `docs/00` §3 says renders the workspace unrecoverable |

A1 is checked first because A1 **causes** A2 at HEAD, and a failure message that reported only the surviving
bytes would send a reader looking for a missing sweep rather than for a refusal.

**How A2 is observed: the descriptor, not the walk.** `24REST-P1`'s law holds here too — a `filepath.Walk`
cannot observe an inode with no name, so the bytes are read back through a **descriptor held across the
destruction**, exactly as `G-REST-d` does. The unit also sweeps the tree, but the sweep is a *second*,
weaker observation and never the one that decides.

⚠️ **The hardlink here is the SUBJECT, not the INSTRUMENT.** `gates/rest-plaintext` §7 forbids a hardlink as
an instrument, because a second name raises `st_nlink` and would manufacture the refusal being looked for.
That warning is about a gate author reaching for `os.Link` to observe an overwrite. Here the second name is
the thing under test and it is made by the job, which is the opposite move.

**Anti-vacuity, three obligations.** (1) The marker is readable through the held descriptor BEFORE the
destruction, or INCONCLUSIVE. (2) An **adjacent control** — an ordinary, single-named file written by the
**same job** into the **same tree**, destroyed by the **same call** — must come back OVERWRITTEN, or this
instrument cannot see an overwrite at all. (3) The control's two failure modes are kept apart by its path,
`G-REST-d` §7 obligation 3 verbatim: bytes survive + path gone = the half is an unlink (a product failure);
bytes survive + path present = the destruction never ran (a broken precondition).

## §4 `G-HJ-c` — THE TIMING (`24SPILL-P20`)

**The property:** *a run is over when nothing it started can still write.*

The job `fork()`s, `setsid()`s out of the process group `killGroup` kills, closes the stdio the parent's
`cmd.Wait()` is draining, and the parent exits. `Run` returns `outcome=ok` against its wall; the caller's
destruction walks the tree and returns `<nil>`; `Gone()` is truthfully `true`. **Then the detached child
writes mission-derived plaintext back**, at a name with no destroyer left scheduled — so
`cmd/scd/compute.go:331`'s honest *"plaintext SURVIVED its destruction"* log never fires, because nothing
survived the destruction: the write happened after it.

**THE OBSERVATION IS A SECOND LOOK AT THE TREE, AND THAT IS THE ENTIRE DESIGN OF THIS ARM.**

> `G-REST-d` — the arm r59 wrote to observe exactly this destruction — asks *"were these bytes
> overwritten?"* **once, immediately**, which is the only moment the answer is yes. **No arm anywhere in the
> exam looks at the tree again after a destruction returned `<nil>`**, because over an empty tree that IS
> success everywhere else in the product.

⭐ **A DESTRUCTION THAT REPORTS SUCCESS OVER AN EMPTY TREE HAS ANSWERED A QUESTION ABOUT ONE INSTANT. ASK
AGAIN LATER.**

**What is NOT claimed, because the prover measured it and the row says so.** This is **not a jailbreak**.
Seatbelt IS inherited across `fork`+`setsid`: the detached process was measured getting
`tcp denied / dns denied / write-outside-scratch denied / read-home denied`, and `listener connections: 0`.
What escapes is what the **Go parent** enforces — the watchdog, the resource caps, and the destruction. This
arm gates the destruction. **The resource caps escaping in the same move (`rss burn ok, len=209715200`,
20 s after `Run` returned, against a 64 MiB `MaxRSSKB`) is NOT gated here** — see §7.

**Anti-vacuity, and it is the hard part of this arm.** Under a correct fix the late write never happens, so
"nothing appeared" must be distinguishable from "nothing was ever going to appear":

1. the parent's stdout must report `FORKED child=<pid>` — the fork was permitted and returned a pid. If it
   does **not**, the arm PASSES with a named log: the profile denied the detach, and a run nothing can
   outlive is the property holding, not the instrument breaking (§2.1);
2. the detached child must have written its **EARLY** marker into the scratch dir before the destruction —
   proving the detached writer is real, ran, and could write there. This is written by the child immediately
   while the parent still sleeps, so it is present under **both** the defect and every fix that reaps at
   `Run`'s return;
3. the destruction must report success — `Destroy()` `<nil>` and `Gone()` `true` — over an empty tree. If it
   does not, this arm has measured `24SPILL-P19` or some third thing and says so as INCONCLUSIVE rather than
   claiming this one.

Only then is the second look taken, and only then does a hit mean what this arm says it means.

**The arm also asserts no descendant survives**, separately from the tree, because *"the run root is empty
later"* and *"nothing the run started is still alive"* are not the same claim and a fix could satisfy the
first by luck of timing. The tree is the load-bearing observation (it is the EFFECT); the liveness check is
reported beside it and fails on its own.

## §3.5 `G-HJ-d` — THE CENSUS'S PRECONDITION (`24SPILL-P22`)

**The property:** *a destruction of a tree the product owns exclusively must not have a precondition the
tree's adversarial writer can deny.*

`24SPILL-P19`'s fix (§3) was right — it replaced an unconditional multi-name refusal with a **census**: as
many names for an object inside the root as the object has ⇒ every name is inside ⇒ destroy. The prover (pass
94) tried four ways to break the *proof* and failed. But the proof has a **precondition** — `censusComplete`,
one tree-global boolean, false the instant `filepath.Walk` cannot descend somewhere. The compute root's only
writer is model-generated code, which under the real profile may `os.chmod(d, 0)` a directory it created in
its own scratch. One such directory, anywhere under the root, and `containmentRefusal` refuses **every**
multi-named object in the whole tree — restoring both `24SPILL-P19` harms: plaintext survives on the durable
volume, and every future `/v1/operator/zeroize` is a standing 500.

⭐ **A PROOF'S PRECONDITION IS AS ATTACKER-CONTROLLED AS THE PROPOSITION IT DISCHARGES.**

⭐ **THE TELL IS A FAIL-SAFE WHOSE TRIGGER IS AN ABSENCE (could-not-look) RATHER THAN A PRESENCE.**

**THE JOB AUTHORS THE FIXTURE**, which is why the arm is here and not on `gates/rest-plaintext`: the
census-blinding directory is made by model-shaped code (`os.mkdir` + `os.chmod(d,0)`) beside the same
`os.link` trigger §3 uses. If the profile denies the chmod, the arm PASSES with a named log — a job that
cannot blind the census is the property holding (§2.1). RED at HEAD (measured: `Gone()=false`, three files
readable).

**The property, no implementation named:** for a tree the product owns exclusively, the destroyer must render
it clean with NO precondition the writer can deny — it owns the tree, so it may restore a descendability the
job removed (chmod the dir back, re-descend) and only a descend failure that SURVIVES that stands as "I could
not look." The bound (§5.5, `G-HJ-f`) is that the OPERATOR staging half must NOT gain this power.

## §3.6 `G-HJ-e` — THE DENIAL ARMS (`24SPILL-P23`, gate WITH `24SPILL-P22`)

**The property:** *a destruction of a tree the product owns exclusively must not be PERMANENTLY DENIED by a
single entry a job left behind that carries no mission plaintext.*

`stagingPlaintextGone` returns `(false, err)` — never "it is gone" — for ANY refusal, and a refusal joins the
survivors unconditionally. So each of `mkfifo`, `symlink-out`, `chmod000-dir`, `chmod000-file` left by a job
makes `ComputeHalf.Gone()` permanently false and every future zeroize a standing 500 — with **no mission
plaintext at stake**, so the harm is DENIAL only (the row is MED). The prover measured `mkfifo`/`symlink-out`/
`chmod000` ALLOWED and `unix-socket` denied under the real profile; this unit runs `chmod000-file` in the
socket's place so all four arms are live RED rather than one skip.

⭐ **A FIX AT ONE SITE IS A HYPOTHESIS ABOUT A CLASS.** `24SPILL-P19` fixed the hard link; the class is any
job-authored entry the destroyer will neither overwrite nor remove.

Each arm is a real run leaving exactly one such entry; a denied syscall reports the harm unreachable-here
(named log), never a silent skip. **Controls** — `clean`, `symlink-dangling`, `hardlink-inside` (§3's
now-destroyed case) — must ALSO end `Destroy()=nil, Gone()=true`, or the denial arms are vacuous. RED at HEAD
(all four); controls GREEN at HEAD.

**The property:** an entry holding no bytes to overwrite (a fifo, a socket, an unreadable node) is the JOB'S
LITTER in an owned root, not mission plaintext to preserve — it is `os.Remove`d (following no link, reading no
bytes), and its removal is what lets the census complete. A symlink is never followed; the link is removed
from inside, its target outside untouched (`G-HJ-g`).

## §5 `G-HJ-b` — THE OTHER HALF: the refusal must survive where it is RIGHT

**A rule that rejects everything passes *"rejects a `gates/` diff"*.** The cheapest green for `G-HJ-a` is to
delete `containmentRefusal`'s `names > 1` arm — which restores `24STAGE-P4` (HIGH, prover pass 39, MEASURED:
`ShredStagingDir` returned `<nil>`, the operator's file OUTSIDE the staging dir was overwritten with random
bytes, `Gone` was `(true,<nil>)`, and `/v1/operator/zeroize` answered 200 `{"zeroized":true}` over it).

So `24SPILL-P19`'s remedy is a **DISCRIMINATION, not a deletion** — and this unit asserts both sides of it,
one per arm. `G-HJ-a` owns the first row and is RED at HEAD; `G-HJ-b` owns the second row and is **GREEN at
HEAD**, which is the whole of its value: **a unit whose arms all fail in the same direction cannot tell a fix
from a deletion.**

| the tree | the extra name | required | arm | at HEAD |
|---|---|---|---|---|
| the **compute root** (`knowledge.ComputeHalf`) — the product owns it exclusively; its only writer is model-generated code | inside the same root | **DESTROY** | `G-HJ-a` | RED |
| the **staging root** (`knowledge.StagingHalf`) — `--provision-staging-dir`, an OPERATOR-filled tree | outside the root | **REFUSE, NAMED, and leave the outside bytes intact** | `G-HJ-b` | GREEN |

Both are driven through the **halves**, not through `ShredStagingDir` directly, because the halves are the
product's own declaration of which tree is which — and if the remedy for `24SPILL-P19` is a distinction
between owned and un-owned roots, the halves are where that distinction has to become visible.

**`G-STG-j` in `gates/zeroize-staging` already owns the second row** and is not duplicated: it is the
authority on the refusal, this arm is the authority on the **discrimination**. If the two ever disagree,
`G-STG-j` is right about the staging tree and this contract is the bug.

**This is the one arm whose fixture the GATE plants**, and deliberately: the second row's threat model is an
operator's file outside a tree the operator filled, so a job cannot author it and the gate legitimately plays
the operator. §2's discipline is about the **compute** root, where the only writer is the model.

## §5.5 `G-HJ-f` and `G-HJ-g` — THE BOUND ON THE OWNED-ROOT POWER (`24SPILL-P22`/`P23`)

The `24SPILL-P22`/`P23` fix gives the OWNED root a power the refusal never had: restore a descendability the
job removed, and REMOVE job litter it will not overwrite. That power is legal ONLY because the compute root's
sole writer is sandboxed model code and the appliance created the root. The cheapest wrong ship is to give
`ShredStagingDir` that power unconditionally — restoring `24STAGE-P4` on the operator's tree. These two arms
are the bound.

⭐ **A FIX THAT WIDENS A DESTROYER'S REACH MUST NAME THE TREE IT WIDENED IT FOR.** The power is the caller's,
fixed at the call site (which half is invoked), never a tree-global flag an adversary or a later author can
flip — `24TRIP-P6`'s two-lists-that-drift defect, already paid for.

| arm | asserts | at HEAD |
|---|---|---|
| `G-HJ-f` | the owned-root RESTORE-AND-DESCEND power is NOT reachable through the OPERATOR staging half: an operator's mode-0 directory (and the canary behind it) is left UNTOUCHED — path A refuses and never rewrites a mode the operator set | **GREEN**, and **RED under `g-hj-f`**. NOTE: the FIRST fixture (an out-of-bound hard link) was **VACUOUS** — see §5.6. |
| `G-HJ-g` | the FILESYSTEM BOUND holds under remove-don't-refuse: a symlink OUT of the compute root has its LINK removed from inside (census completes, `Gone()` true) but is NEVER followed (canary outside byte-identical) | **RED** (at HEAD the link is refused not removed, so the tree is bricked — the `24SPILL-P23` denial; the canary is already untouched, so only the denial half is red) |

`G-HJ-f` GREEN + `G-HJ-g` RED at HEAD is the same one-red-one-green discipline §5 gives `G-HJ-a`/`G-HJ-b`: it
lets the acceptance tell a fix (owned root clears the litter, operator root still refuses, neither follows a
link out) from a collapse (one destroyer for both trees).

## §5.6 THE `g-hj-f` VACUITY FINDING AND THE CORRECTED BOUND (2026-08-04, reviewer/prover hand)

The first `G-HJ-f` fixture asserted an out-of-bound HARD LINK's target survives when the operator half is
routed through the owned-root destroyer. **The `g-hj-f` mutant proved it VACUOUS: the gate stayed GREEN
under the very mutation it exists to catch.** containmentRefusal + the no-follow rule protect an out-of-bound
target in BOTH threat models — path A and path B reach outside the root identically (not at all) — so the
fixture tested containment, which is path-independent, not the A/B boundary.

⭐ **'24STAGE-P4 RESTORED' WAS AN OVERCLAIM.** Routing the operator half through path B does NOT overwrite a
file OUTSIDE the root — neither of path B's two added powers (restore-a-mode, remove-litter) follows a link or
leaves the root. The bound is REAL but NARROWER: in an operatorSupplied tree the destroyer must not silently
RESTORE a mode the operator set and descend to destroy what is behind it. On the operator's own tree a mode-0
directory is a fact the operator is TOLD about (a refusal), not a wall the product quietly removes. The
corrected fixture asserts exactly that: GREEN at HEAD, RED under `g-hj-f`.

**Owed to the builder (code, not this lane):** `StagingHalf`'s comment in staging_shred.go still says routing
through `ShredOwnedRoot` 'is 24STAGE-P4 restored' — the same overclaim; correct it to the mode-preservation
framing. Flagged, not edited, to keep lane hygiene.

## §6 What must go RED (the recorded mutants)

**ALL EIGHT ARMS ARE COVERED AND ALL EIGHT MUTANTS ARE RED (r61, 2026-08-04).** `sh scripts/mutants.sh
--apply-all gates/hostile-job` → *"MUTANT PASS: every recorded mutant made its gate RED (each GREEN before
its mutation)"*; `--verify-coverage` → *"all gates in gates/hostile-job have a recorded mutant that still
applies."* The paragraph this replaces said *"None yet, and that is the correct state"* — true while
`G-HJ-a` and `G-HJ-c` were RED at HEAD, because **a mutant cannot be written against a RED gate**
(`H-r38-4`), and discharged the moment the `24SPILL-P19`/`P20` and `P22`/`P23` fixes flipped them.

| recorded mutant | must red | measured |
|---|---|---|
| `g-hj-a` — the ownership distinction is deleted: `containmentRefusal`'s census discharge removed, so every multi-named regular file is refused again | `G-HJ-a` | **RED** 2026-08-04. Also reds `G-HJ-d` and the `HLINK` control (same discharge); **`G-HJ-b` stays GREEN**, which is §5 |
| `g-hj-b` — the refusal is deleted outright | `G-HJ-b` **and** `G-STG-j` — and NOT `G-HJ-a`, which is the whole point of §5 | **RED** 2026-08-04, and `G-HJ-a`/`G-HJ-d` measured GREEN under it. ⚠️ **IT TAKES TWO SITES — see §6.1** |
| `g-hj-c` — the profile permits `process-fork` again | `G-HJ-c` | **RED** 2026-08-04, at the second look. See §6.2: this mutant is the only thing that has ever executed this arm's assertions |
| `g-hj-d` — the census's precondition is left adversary-armed: the owned-root destroyer treats a job's `chmod(d,0)` as `censusComplete=false` instead of restoring descendability and re-descending | `G-HJ-d` | **RED** 2026-08-04 |
| `g-hj-e` — a job-authored fifo / socket / unreadable node in the owned root is REFUSED instead of removed | `G-HJ-e` | **RED** 2026-08-04 |
| `g-hj-e-controls` — a DANGLING symlink is refused instead of pruned, so an ordinary owned tree never comes back clean | `G-HJ-e`'s CONTROLS | **RED** 2026-08-04 at the `DANGLING` sub-case; the four denial arms measured GREEN under it |
| `g-hj-f` — the owned-root power is given to the OPERATOR staging half | `G-HJ-f` (the operator's mode-0 dir restored + the canary behind it destroyed) | **RED** 2026-08-04; first fixture was vacuous, see §5.6 |
| `g-hj-g` — the litter-removal FOLLOWS a symlink out of the root instead of removing the link from inside | `G-HJ-g` (the outside canary is touched) | **RED** 2026-08-04 |

### §6.1 THE REFUSAL IS ENFORCED TWICE, AND THE ONE-SITE MUTANT PROVED IT (r61)

The first `g-hj-b` deleted `containmentRefusal`'s arm **alone** — the only site this contract, the
`24SPILL-P19` row and `staging_shred.go`'s own commentary ever name — and **`G-HJ-b` STAYED GREEN.** The
destruction still refused, still named the entry, still left the operator's bytes intact and still reported
`Gone()=false`; the refusal simply came from `seal_db.go:502` instead, where `descriptorRefusal` re-proves
`nlink == 1` **on the fstat of the descriptor the overwrite is about to write**.

⭐ **A RULE ENFORCED AT TWO SITES NEEDS A MUTANT THAT DELETES BOTH — AND UNTIL ONE IS WRITTEN, NOTHING IN
THE EXAM KNOWS THERE ARE TWO.** The green was not vacuity: the product was still correct in every respect
`G-HJ-b` asserts, so green was the right answer. What the one-site run measured is the *product's* defence
in depth, and it is worth having in writing — `24SPILL-P19`'s fix never relaxed the descriptor's proof, it
made it unreachable for the case it legalised, by removing the surplus names FIRST so the object really does
have one name by the time it is written (`stagingScan.surplusNames`, *"THE ORDER"*). The recorded mutant now
deletes both guards and `G-HJ-b` reds with `24STAGE-P4` verbatim: the operator's file outside the root
overwritten, `Destroy()` `<nil>`, `Gone()` `true`.

### §6.2 `g-hj-c` IS THE ONLY THING THAT HAS EVER RUN THIS ARM'S ASSERTIONS (r61)

`G-HJ-c` passes at HEAD **by refusal** (§4 anti-vacuity 1): the profile denies the fork, the arm logs it and
returns in about a second, and the destruction, the 9 s wait and the re-walk — the whole subject of the arm —
are never reached. That is the correct behaviour and it is the property holding. It also means the arm's
load-bearing half is **dead code on this box until something permits the fork again**, and the recorded
mutant is the only thing that does. A gate whose assertions have never executed is certified by nothing, so
this mutant is not a formality on a green arm: it is the arm's first and only execution.
| the census's precondition is left adversary-armed — the owned-root destroyer treats a job's `chmod(d,0)` as `censusComplete=false` instead of restoring descendability and re-descending | `G-HJ-d` |
| a job-authored fifo / socket / unreadable node in the owned root is REFUSED instead of removed (route the litter to `refusals` not `os.Remove`) | `G-HJ-e` |
| the owned-root power is given to the OPERATOR staging half — route `ShredStagingDir` through the owned-root threat model (`g-hj-f`) | `G-HJ-f` (operator's mode-0 dir restored + canary destroyed) — VERIFIED RED 2026-08-04; first fixture was vacuous, see §5.6 |
| the litter-removal FOLLOWS a symlink out of the root instead of removing the link from inside | `G-HJ-g` (the outside canary is touched) |

⭐ **RE-ASK "CAN A MUTANT EXPRESS THIS?" *AFTER* THE FIX** — `gates/rest-plaintext` AMENDMENT 2 earned this
one round ago, on this same seam, and these three rows exist so it is not re-earned.

## §7 What this unit does NOT cover, stated so it is not discovered later

- **The resource caps.** `24SPILL-P20` measured 200 MB burned by a detached child 20 s after `Run` returned,
  against a 64 MiB `MaxRSSKB`, one such child per request, unwatched. That is the **same escape** — the Go
  parent's enforcement, not the kernel's — but it is a different property (`docs/01` §8's bound), it belongs
  to `gates/L1.2`'s watchdog vocabulary, and gating it here would put two properties behind one verdict. It
  is **UNGATED**, named here, and owed to `gates/L1.2`.
- **`Run` served `outcome=ok` while the job was still executing**, so the compute answer is not bounded by
  the wall it advertises. Same measurement, third property, also ungated.
- **The composition.** These arms construct the runner and rebase it themselves, so — exactly as
  `24SPILL-P21` says of `G-REST-d` — they are structurally blind to whether `cmd/scd` performs the rebase.
  That is `rest-plaintext`'s `G-REST-e` to observe, not this unit's.
- **The blast radius `24SPILL-P19` × `24SPILL-P20` compose into** (a late write that is itself hard-linked ⇒
  post-destruction *and* permanently indestructible) is not a fourth arm. Each half is gated; the product of
  two gated halves is not a third finding, and an arm asserting it would red for either.

## §8 Change log (`docs/06` §3)

| date | change | reason |
|---|---|---|
| 2026-08-03 (r60) | created — `G-HJ-a` (RED at HEAD), `G-HJ-b` (GREEN at HEAD, by design), `G-HJ-c` (RED at HEAD); no mutants | `OPEN-FINDINGS` `24SPILL-P19` (HIGH) and `24SPILL-P20` (HIGH), both REVIEWER-lane, gate-first |

| 2026-08-03 (operator) | added `G-HJ-d` (RED), `G-HJ-e` + controls (RED / GREEN), `G-HJ-f` (GREEN), `G-HJ-g` (RED); §3.5/§3.6/§5.5; four owed mutants named | `OPEN-FINDINGS` `24SPILL-P22` (HIGH) + `24SPILL-P23` (MED), prover pass 94, operator-promoted to TRACKB-SEAL — same destroyer, one threat-model axis wider than P19: the census's PRECONDITION and the refusal SINK |

| 2026-08-04 (reviewer/prover) | authored + RAN the four owed mutants (`g-hj-d/e/f/g`, each RED on its arm); rewrote `G-HJ-f` after `g-hj-f` proved the hard-link fixture VACUOUS; corrected the '24STAGE-P4 restored' overclaim (§5.6) | the mutant step catching a vacuous gate is the step working; the bound is real but narrower (mode preservation, not outside-reach) |

| 2026-08-04 (r61, ACCEPTANCE) | authored + RAN the **remaining four** mutants (`g-hj-a`, `g-hj-b`, `g-hj-c`, `g-hj-e-controls`); §6 rewritten from "none yet, and that is the correct state" to the measured 8/8 table; §6.1 and §6.2 added | the `24SPILL-P19`/`P20` fixes flipped `G-HJ-a`/`G-HJ-c` to GREEN, which is what `H-r38-4` was waiting for. §6.1 records that the one-site `g-hj-b` left `G-HJ-b` green because the refusal is enforced twice; §6.2 records that `g-hj-c` is the only thing that has ever executed `G-HJ-c`'s assertions |
### §8.2 The state after `24SPILL-P19`/`P20` landed AND `24SPILL-P22`/`P23` authored (2026-08-03, operator)

`G-HJ-a` and `G-HJ-c` are **GREEN now** — the `24SPILL-P19`/`P20` remedy they were authored RED against
landed (commit `80bda2bf` and its chain), which is the fix CLOSING those two findings, exactly as a
gate-first arm is supposed to flip. `G-HJ-b` stays GREEN (the discrimination held). The four new arms are
RED/GREEN as §3.5/§3.6/§5.5 require:

```
G-HJ-a  PASS   24SPILL-P19 fixed — the compute root destroys a both-names-inside object
G-HJ-b  PASS   the operator staging tree still refuses an out-of-bound name (discrimination holds)
G-HJ-c  PASS   24SPILL-P20 fixed — nothing the run started writes after it is destroyed
G-HJ-d  FAIL   24SPILL-P22 — a job's chmod(d,0) blinds the census; Gone()=false, plaintext survives
G-HJ-e  FAIL   24SPILL-P23 — fifo/symlink-out/chmod000-dir/chmod000-file each brick zeroize (denial)
G-HJ-e controls PASS   clean/dangling/hardlink-inside all clear to Destroy=nil,Gone=true (non-vacuous)
G-HJ-f  PASS   the owned-root power does not reach the operator staging half (bound holds; mutant owed)
G-HJ-g  FAIL   symlink-out is refused not removed — tree bricked; canary outside already byte-identical
```

### §8.1 The state at authoring, MEASURED (`go test -tags gate -count=1 ./gates/hostile-job/`, 2026-08-03)

Both findings reproduced by these arms independently, not read off their rows:

```
G-HJ-a  FAIL  the JOB gave its own output a second name inside the run root (…/scratch/.a -> …/answer.txt)
              with one allowed syscall, under the real Seatbelt profile
              compute working plaintext — Destroy() err=…"is a regular file with 2 names (hard links)…"
                                          (BOTH names refused) · Gone()=false
              the job's bytes still readable through a held descriptor: answer=true second-name=true

G-HJ-b  PASS  the destruction REFUSED the entry whose other name lies outside the tree, NAMED it, left the
              operator's bytes intact, and still destroyed the ordinary artefact beside it

G-HJ-c  FAIL  Run returned after 644ms — outcome="ok"; the detached child (own session) is real
              compute working plaintext — Destroy() err=<nil> · Gone()=true
              [immediately after the destruction] nothing under …/compute
              9s later  files under the run root: […/scratch/late.txt]  carrying the marker: […/late.txt]
              the detached child still alive: true
```
