# TODO — `24SPILL-P19` + `24SPILL-P20` (builder)

**Unit:** `gates/hostile-job` (new, r60, gate-first). **Gated rows:** `24SPILL-P19` (HIGH, `G-HJ-a`),
`24SPILL-P20` (HIGH, `G-HJ-c`). `24SPILL-P21` is **REVIEWER-lane and already discharged by r60**
(`G-REST-e` + `TestA03Ledger_…`, both GREEN at HEAD with mutants) — **no builder work**, and the line it
protects (`cmd/scd/compute.go:167`) must not be touched.

**State at start** (`0c3c5488`, tree clean, MEASURED here not read off the rows):

```
go test -tags gate -count=1 ./gates/hostile-job/
  G-HJ-a  FAIL  Destroy() err="…is a regular file with 2 names (hard links)…" (BOTH names) · Gone()=false
                the job's bytes still readable through a held descriptor: answer=true second-name=true
  G-HJ-b  PASS
  G-HJ-c  FAIL  Destroy()=<nil>, Gone()=true over an empty tree; 9s later …/scratch/late.txt carries the
                marker; the detached child (own session) still alive
```

---

## 1. `24SPILL-P19` — the shape

**The property (CONTRACT §3):** *a destruction of a tree the product owns exclusively must not refuse on the
grounds that it cannot prove it owns the tree.*

**Where it lives.** `services/knowledge/staging_shred.go:283` `containmentRefusal` refuses EVERY regular file
with `st_nlink > 1`, and `services/knowledge/seal_db.go:489` `descriptorRefusal` refuses again on the OPEN
DESCRIPTOR. **Both must move or nothing changes** — the second is the one that actually stops the overwrite,
and it is shared with the five fixed-name `ShredCorpusFile` sites where the refusal is `G-PT-k`'s and MUST
STAY.

**The chosen mechanism: containment PROVED BY CENSUS, not by an ownership flag.**

> A destruction bounded by a directory is bounded by the INODES that directory names. If the traversal finds
> **as many names for an inode inside the root as the inode has**, then every name is inside the root and
> overwriting those bytes cannot reach anything the destruction is not scoped to. That is a PROOF, and it is
> what `24SPILL-P19`'s "all names inside ⇒ destroy" asks for.

Consequences that make this the right shape rather than a convenient one:

- it needs **no** notion of "an owned root", so there is no second policy list to drift (`24TRIP-P6`);
- `G-HJ-b` stays green **for the same reason it is green today** — one name inside, two on the inode, census
  short ⇒ refuse. The refusal is not deleted; it is given the one case it can discharge;
- the census is **re-proved on the descriptor** at destruction time (`descriptorRefusal` compares the fstat's
  `st_nlink` against the count the traversal accounted for), so a name that appears BETWEEN the walk and the
  open still refuses. That is `identityRefusal`'s discipline on a second axis.

**Ordered work.**

1. `classifiedEntry` carries `names` (the link count the traversal read).            [blocks 2,3]
2. `scanStagingDir`: regular files are decided AFTER the walk, in walk order, against a per-identity tally.
   The census is only usable when it is COMPLETE — any `sc.unknown` (a place the walk could not look) or any
   entry whose IDENTITY could not be read means the count may be short, so the refusal stands.
3. `destructionTarget.namesInRoot` + `descriptorRefusal(… , namesInRoot)`: refuse when
   `names > 1 && names > namesInRoot`. Zero = nothing counted them = today's behaviour, which is what the
   five fixed-name sites and `G-PT-k` need.
4. Refusal text: keep the entry NAME (`G-STG-j` greps for it) and say how many names were accounted for.

**Cross-checks owed before this is called done:** `gates/zeroize-staging` (`G-STG-j` is the authority on the
staging tree), `gates/zeroize-plaintext` (`G-PT-k`, obligation 12), `gates/rest-plaintext`, `gates/L2.3`.

## 2. `24SPILL-P20` — the timing

**The property (CONTRACT §4):** *a run is over when nothing it started can still write.*

**Why "reap the descendants" is not available on this platform, stated before choosing.** The job
`setsid()`s: its pgid is its own, so `killGroup` cannot name it; the parent then exits and the child is
reparented to `launchd`, so no ancestry links it to the run either. There is no unprivileged, race-free way
to enumerate "the processes this run started" AFTER the fact. A best-effort `ps` sweep would be a
**measurement-shaped guess**, and the one thing worse than the finding is a reap that reports success.

**The chosen mechanism: the kernel denies the detach.** `services/sandbox/sandbox.go:472`'s
`(allow process-fork)` goes. This package's own doctrine is *"Containment is by ENFORCEMENT, not by
absence"*, and `CONTRACT` §4 anti-vacuity 1 names it as one of the two fix shapes: *"the profile denied the
detach … a run nothing can outlive is the property holding, not the instrument breaking."*

**MEASURED before it was chosen** (`/tmp/forkprobe`, real `sandbox-exec`, real interpreter, profile without
`(allow process-fork)`): `STARTED` → `FORK denied: PermissionError(1, 'Operation not permitted')`. The
interpreter starts and runs; only the fork is refused.

**Ordered work.**

1. Drop `(allow process-fork)`; the comment above it names `process-fork` and is `docs/04` #3 bait — rewrite
   it to what the profile now says, with the reason.                                  [blocks 2]
2. Re-run `gates/hostile-job` (`G-HJ-c` must PASS-by-refusal at anti-vacuity 1) and **`gates/L1.2` LIVE**
   (`-tags 'gate livegate'`) — `G1.2c` is the anti-vacuity that a job still runs.

## 3. Sequencing

`1` and `2` are independent (different packages, different findings) but `G-HJ-a`'s job and `G-HJ-c`'s job
both run through the jail, so the sandbox change is done SECOND and `G-HJ-a` is re-measured after it.

Then: full serial sweep, **with the package count printed and compared** (66 total / 65 minus D0 at r60);
`gates/D0`; `REPORT-24SPILL-P19-P20-builder.md`.

---

## HOLES

**`H-P1920-1` — `gates/L1.2` CONTRACT's Mechanism bullet names `process-fork` in the allow-list, and after
this fix that clause is FALSE.** `gates/L1.2/CONTRACT.md:70`: *"allow `process-exec*`/`process-fork`/
`mach-lookup`/`sysctl-read`"*. It is prose in the frozen Mechanism section, not an arm, so nothing reds — and
that is exactly the shape this project keeps finding (`a gate's prose is load-bearing`, r40). **I have not
touched it**: `gates/` is not mine, including a "documentation row". The correction is argued in the report
and the row is the reviewer's to land.

**`H-P1920-2` — denying the fork makes `G1.2b`'s CHILD half vacuous, and that is a real cost, not a
technicality.** `G1.2b` asserts a shelled-out child cannot write outside scratch, which observed *"the
sandbox is inherited"* (`docs/01` §8, the 2026-07-23 spike). With fork denied, `subprocess.run` raises and
the arm passes **because no child was ever created**. The property it observed is not false — it is
UNREACHABLE, which is a strictly stronger state and a WEAKER observation. Same for `docs/01` §8's *"a bomb in
a shelled-out child is caught too"* (`rssKB` sums the process group; there is now nothing else in it).
Recorded rather than discovered later. This is `24SPILL-P20`'s remedy eating a live arm's anti-vacuity, and
the reviewer should decide whether `G1.2b` gets a row saying so.

**`H-P1920-3` — the census's completeness rests on `filepath.Walk` seeing every name inside the root, and
one of its blind spots is deliberate.** `filesystemRefusal` returns `SkipDir` for a mount point, so a subtree
on another device is never walked. That is SOUND for this proof — **a hard link cannot cross a filesystem**,
so no name for an inode inside the root can live in a subtree on a different device — but it is a fact about
POSIX I am relying on rather than measuring, and it is the one place the census could be short without
`sc.unknown` recording anything. Named here so it is contestable.

**`H-P1920-4` — `ShredStagingDir` removes FILES and link entries, never DIRECTORIES**, so after a "complete"
destruction the run root's directory skeleton is still on disk. `G-HJ-c` reads the tree with a
non-directory filter, so the arm and the product agree today; but *"nothing under the run root"* is a
statement about files only, and a fix for `24SPILL-P20` that relied on the scratch directory being GONE (so
the job could not re-create a file in it) would have been resting on something that is not true. It is why
mechanism §2 is the kernel's and not the tree's. UNGATED and, as far as I can tell, unfiled.

**`H-P1920-5` — `24SPILL-P19`'s two harms have one fix here, and the second harm is the one with no way
out.** The permanent HTTP 500 is discharged by the same change (the refusal no longer fires), but nothing in
the exam asserts *"the appliance is still zeroizable after a job has run"* over more than one run. `G-HJ-a`
drives ONE run and ONE destruction. A second job that reached a shape the census cannot discharge would brick
it again, and that is the class rather than the instance. UNGATED.
