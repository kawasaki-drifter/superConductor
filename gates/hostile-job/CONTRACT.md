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

## §6 What must go RED (the recorded mutants)

**None yet, and that is the correct state (`gates/README.md`).** `G-HJ-a` and `G-HJ-c` are **RED at HEAD** —
they reproduce two open findings — and **a mutant cannot be written against a RED gate** (`H-r38-4`): a red
that goes redder certifies nothing. `G-HJ-b` is **GREEN at HEAD by design** (§5) and a mutant *could* be
written for it today; it is deliberately deferred to the same acceptance, because the mutant that matters for
it is *"the fix deleted the refusal"* and that mutation cannot be authored before the fix exists.

The mutants are **OWED at the acceptance that follows the fix**, and are named here now so they are not
re-derived from whatever shape the fix happens to take:

| owed mutant | must red |
|---|---|
| the ownership distinction is deleted — whatever `24SPILL-P19`'s remedy is, remove the arm that lets the compute root destroy a both-names-inside entry | `G-HJ-a` |
| the refusal is deleted outright (`containmentRefusal`'s `names > 1` arm removed) | `G-HJ-b` **and** `G-STG-j` — and NOT `G-HJ-a`, which is the whole point of §5 |
| whatever reaps or waits out the run's descendants is removed | `G-HJ-c` |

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
