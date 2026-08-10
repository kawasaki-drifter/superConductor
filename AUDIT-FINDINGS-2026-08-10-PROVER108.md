# PROVER PASS 108 — the exit that is not a return

**HEAD `5b44d1e1`.** New since pass 107 (`dd6630b2`): reviewer `r77`'s `gates/seal-space` (four arms, gate
first) and the builder's `24SPILL-P39`/`-P40` fix (`92b99d80` → `5b44d1e1`, four arms green).

**ONE FINDING: `24SPILL-P41` (MED, REVIEWER lane).** All five tripwires executed and held.

---

## §1 `24SPILL-P41` — the publish removes its temp on every path it RETURNS by, and the one that killed it is not a return

**Where.** `services/knowledge/seal_db.go:1052` — `publishSealedCiphertext`, the `24SPILL-P39` fix's own new
function:

```go
tmp, err := os.CreateTemp(dir, filepath.Base(sealedPath)+".tmp-*")
…
defer func() { _ = os.Remove(tmpName) }()
```

**The property claimed — in the fix's own comment, at the line above that defer:**

> *"On EVERY path including the successful one, where the rename has already consumed the name: a leftover
> temp is a second copy of the whole mission's ciphertext at rest, under a name nothing reads, nothing
> removes, and no zeroize reaches."*

The comment **names the hazard exactly** and then closes it for every path this function *returns* by. ⭐ **AND
THE EXIT IT IS SHORT BY IS NOT A RETURN AT ALL** — which is `24COST-P1`'s own recorded law, quoted verbatim
in `sealed_open.go` thirty lines above the sibling call site, arriving here by the other door.

### The effect measured

Driven on the product's own route — `OpenSealed` → `Append` → `SealedStore.Close()` — with a **real
fixed-size 220 MB durable volume** (`hdiutil attach -nomount ram://` + `diskutil erasevolume HFS+`, the
product's own two commands; named `p108d-…`, never `sc-`, because `SweepOrphanedScratch` runs at the top of
every `OpenSealed`). A child process runs the shutdown; the parent polls the sealed directory and `SIGKILL`s
it while the temp is open.

```
BOOT 1 (clean):  artefact 41 922 752 B, 183 328 768 B free, temps beside it: []

⭐ AFTER ONE KILLED SHUTDOWN:
   the orphan "store.db.tmp-2330356424" is 42 275 072 B
   the mission's artefact is INTACT at 41 922 752 B   ← the publish IS whole-or-nothing; the fix works
   free 183 328 768 B → 141 049 856 B

BOOT 3: opened, served 5 rows, sealed cleanly.  Orphan still present: true
BOOT 4: opened, served 5 rows, sealed cleanly.  Orphan still present: true
BOOT 5: opened, served 5 rows, sealed cleanly.  Orphan still present: true

ROUND 3: killed shutdown left "store.db.tmp-3357180773"; temps 2; free 98 770 944 B   → still seals
ROUND 4: killed shutdown left "store.db.tmp-1872859519"; temps 3; free 56 492 032 B   → still seals
ROUND 5: killed shutdown left "store.db.tmp-2473788111"; temps 4; free 14 213 120 B

🚨 THE SEAL NOW REFUSES, PERMANENTLY. 4 orphaned ciphertext temps hold the volume;
   14 213 120 B free beside a 41 922 752 B mission.  Close() =>
   THE MISSION WAS NOT SEALED, AND THE PREVIOUS SEAL IS INTACT: … writing the new ciphertext for
   /Volumes/p108d-…/store.db: write /Volumes/p108d-…/store.db.tmp-4043956033: no space left on device
   a further clean boot+shutdown: Close() => still refuses
```

**Three measured facts, in order of what they cost:**

1. **One interrupted shutdown leaves a FULL COPY of the mission's ciphertext** — 42 275 072 B beside a
   41 922 752 B artefact — under a name nothing reads.
2. **Nothing on this box ever takes it away.** Three complete boots of the product over it — `OpenSealed`,
   serve, `Close()`, seal clean — and the orphan is there after every one. It is not swept at boot, not
   swept at seal, not swept at open. **The only three `.tmp-*` creators in the tree are
   `core/dekblob/dekblob.go:274`, `seal_commitment.go:189` and this one, and there is no reaper for any of
   them** (`grep` over `ReadDir`/`Glob`/`tmp-` across `services/knowledge`, `cmd/scd`, `core/dekblob`: the
   only glob in the tree is `scratch_sweep_other.go`'s `/dev/shm/sc-*`, which is volumes).
3. **They accumulate until the mission can never be sealed again.** Four events on this volume and every
   subsequent `Close()` refuses — correctly and safely, because `24SPILL-P39`'s fix holds and the previous
   seal is intact, but *permanently*: each session's work is lost at every shutdown from then on, and the
   sentence the operator gets is **`no space left on device` about an internal temp path** — which is
   `24SPILL-P40`'s own sentence, verbatim, arriving on the **other** volume. `gates/seal-space` §3.2 said it
   in advance: *"§6 must state the new peak, for both volumes, or `24SPILL-P40` has simply moved."* The peak
   was stated (`REPORT` §6.1, `OLD+NEW`). **The residue that reaches the peak by accumulation was not.**

⭐ **AND THE CONTRAST IS THE GRADE.** The *same* `SIGKILL` also orphans the mission's mounted `sc-*` RAM
scratch — and the product **does** reclaim that: `SweepOrphanedScratch` runs at the top of every
`OpenSealed`, and after eleven killed children this pass, `/Volumes/sc-*` is empty. **The box already has
the discipline. The artefact the `-P39` fix introduced is outside it**, on the one volume that is durable.

### Reachability — no attacker, and the product's own teardown is the route

| | |
|---|---|
| attacker | **none** |
| precondition | the process dies between `os.CreateTemp` and `os.Rename` |
| window | the whole encrypt-write-fsync of the mission's ciphertext. **11 of 11 kill attempts landed inside it** for a 42 MB mission on a RAM disk, from an ordinary `ReadDir`+`Stat` poll |
| what is lost | one full mission's worth of durable space per event, unbounded, unreclaimable without a terminal |
| what is NOT lost | the mission. The publish is genuinely whole-or-nothing and the previous seal reopens and serves — measured at boots 3–5 |

The routes that end in that kill are the appliance's ordinary ones, not exotic:
`packaging/launchagents/com.superconductor.superd.plist` sets **no `ExitTimeOut`**, so launchd's default
grace applies before it `SIGKILL`s the job's process group — and `cmd/superd/main.go:476` records that scd is
deliberately left *"in superd's own process group (no Setpgid) so the supervising group-kill reaps them at
teardown."* Add lid-close/power-off/restart on a MacBook appliance and OOM. ⚠️ **The launchd grace value
itself is READ, not RUN** — I measured the kill, not launchd's timer.

⚠️ **AND `docs/00` §5 IS THE REASON THIS IS NOT MERELY UNTIDY.** *"No terminal, ever."* The remedy for four
files the product will not name and will not remove is `rm`, and `docs/02` L5.6's recovery shell — the one
surface allowed to act on this — is Track B and unbuilt.

### Why the gate and its mutants both miss it

1. **`gates/seal-space` §5's first bullet names crash-ATOMICITY and this is crash-RESIDUE.** It says: *"These
   arms observe a failed **write**, not a process killed between two writes. A fix that writes a temp and
   copies it over the original satisfies every arm here and is not crash-safe."* The shipped fix uses
   `os.Rename` and **is** crash-atomic — the bullet's own hazard is closed. What the bullet does not ask is
   what the killed process **leaves behind**, and no arm boots the product over a directory an interrupted
   publish touched.
2. ⭐ **NO MUTANT CAN EXPRESS AN ABSENT SWEEP.** The missing thing is a reaper that does not exist, and a
   statement that is absent cannot be deleted or inverted. **The thirteenth consecutive instance in this
   family.**
3. ⚠️ **AND THE BUILDER'S OWN RESIDUE CHECK LOOKED AT THE CLASS THE PRODUCT ALREADY SWEEPS.**
   `REPORT-seal-space-builder.md:64` is `ls -d /Volumes/gspc-* /Volumes/sc-*` — **volumes**, "no matches — no
   volume residue". Correct, and it is the one residue class with a reaper. The word "orphan", "leftover",
   "residue" or "SIGKILL" appears nowhere else in that report.

### The shape of the fix — a property, not code

- **(P-a) A boot of a mission reclaims what an interrupted publish of THAT MISSION left at its own sealed
  path.** The discipline already exists and has a home: `SweepOrphanedScratch` at the top of every
  `OpenSealed`, and the staging sweep beside it. The property is that the durable publish's residue joins
  them, and that the reclaim is **observed** (how many, how much) rather than best-effort and silent —
  `24ZERO-P3`'s law.
- ⚠️ **(P-b) AND THE RECLAIM MUST BE PROVABLY UNABLE TO TAKE THE MISSION.** A sweep beside the sealed store
  is one predicate away from removing `sealedPath` itself, or a temp a concurrently-publishing `scd` is
  mid-write on. This family's recorded failure mode is *a correct fix converting a soft failure into a
  permanent denial*, four times; answering an availability finding with a destruction would be the fifth.
  The gate must assert the negative direction on the same run.
- **(P-c) AND THE DURABLE VOLUME'S PEAK MUST BE ENFORCED THE WAY THE SCRATCH'S NOW IS.**
  `refuseCorpusThisMissionCannotSeal` is the shape and it exists only for the scratch. `OLD+NEW` was
  *measured* into the report; nothing on the durable side *checks* it, so the shortfall arrives by
  accumulation and is reported as an internal temp path.
- ⚠️ **AND THE ARM MUST KILL A PROCESS, NOT FAIL A WRITE.** `gates/seal-space` is the first unit in this
  repository to make a write fail; this one needs the next thing nothing here has done — **observe what a
  killed publish leaves and boot the product over it.** A `t.TempDir()` and a clean `Close()` cannot express
  it, and neither can the ENOSPC fixture.

---

## §2 Cleared — what I could not break

- ⭐ **THE `24SPILL-P39` FIX ITSELF HOLDS AT ITS OWN PROPERTY.** `publishSealedCiphertext` really is
  whole-or-nothing: across five killed publishes the artefact stayed byte-exact at 41 922 752 B and the
  mission reopened and served at every subsequent boot. The 0-byte state pass 107 measured cannot be
  produced this way any more.
- **`24SPILL-P40`'s guard is arithmetically honest at the promotion.** `available + workingSetBytes(oldWork)
  ≥ 2 × corpus` is exactly the post-promotion condition for `certifySealedImage`'s second copy to fit; the
  old working set really is released by `shredDBFiles(oldWork)` after the swap, so counting it as headroom is
  right rather than optimistic. The record-growth hole is real and **the builder priced it** in
  `seal_image.go`'s own comment and in the REPORT — not re-filed.
- **The `.mission` commitment is consulted as evidence and the key is not accused when it is fine.** Over an
  intact artefact with the *wrong* key the refusal still names the key (T1 below); over a damaged artefact
  with the *right* key it names the store.
- **`superd` discards `scd`'s exit status** (`cmd/superd/main.go:510`, `_ = c.Wait()`) — confirmed by
  reading, **and already handed back by the builder as `H-spc-4`** (`REPORT` §6.4: *"superd does NOT treat it
  as a crash, because superd does not read it at all"*). Not re-filed; it is disclosed and owed.
- **No `/Volumes/sc-*` or fixture volume survived any probe**, including the eleven runs that ended in
  `SIGKILL` — `SweepOrphanedScratch` reclaimed every one.

⚠️ **OBSERVED, NOT FILED — I could not make it fire.** `sealed_open.go`'s `SealedStore.Close` opens with
`if err := s.Store.Close(); err != nil { return err }`, **above** the teardown `8693f157` deliberately made
unconditional. On that one exit there is no `Seal`, no shred **and no `detachScratch`** — the mission's
plaintext stays on a *mounted* RAM volume, which is `gates/seal-space` §2 P5's exact words. I could not drive
`sql.DB.Close()` to fail without an adversary, so this is **reasoned, not measured**, and I am not filing a
row on it. Recorded so the next prover does not re-run it blind and so it is not mistaken for tested ground.

---

## §3 The tripwires — all five EXECUTED, all five HELD

Positive control first on every one, because a tripwire that passes vacuously is worse than none.

| | | |
|---|---|---|
| **T1** the seal fails closed | ✅ HELD | Control: untampered mission reopened and served 1 row (artefact 57 587 B). **Six states, six refusals:** REMOVED (full `absentStoreRefusal` naming the commitment) · 0 BYTES (`ciphertext too short`) · TRUNCATED TO HALF · ONE BIT FLIPPED · REPLACED BY GARBAGE · INTACT + WRONG KEY (all `message authentication failed`). Nothing degraded to open. |
| **T2** the sandbox denies network | ✅ HELD | **Non-vacuous by construction:** the prover's own `127.0.0.1` listener; the *same* code under the *same* `/usr/bin/python3` **unsandboxed ARRIVED** (`P108-REACHED-THE-NETWORK`, python printed `CONNECTED`); under `sandbox.Run` with **real `Limits{Wall:20s, MaxRSSKB:512Mi, MaxOutput:64Ki}`** (never the vacuous zero) ⇒ `outcome="denied"`, **nothing arrived** in 3 s, no `CONNECTED` on stdout. |
| **T3** provenance never launders | ✅ HELD | 4 rows appended `T3/T3/T2/T1` with classes `computed/computed/computed/measured`, sealed, reopened, read back at **`Store.Query`** — the seam `24SPILL-P35` shipped — every tier and every class **as appended**, none promoted. `Store.Retrieve` served 0 chunks over an un-provisioned corpus: no record row is reachable through the grounded path. |
| **T4** the record is append-only | ✅ HELD | Control: a **separate `sql.Open` connection** to the live mission scratch sees 3 rows. Five mutating statements — `UPDATE … data`, `DELETE … WHERE id`, `UPDATE … class`, `UPDATE … row_hash`, bare `DELETE FROM record` — **all five** `constraint failed: record is append-only (docs/02 L2.2)`; 3/3 rows intact and served. ⭐ **AND THE DDL HALF, WHICH THE TRIGGERS DELIBERATELY DO NOT PREVENT:** the same connection `DROP`ped the record table on the scratch (`24SPILL-P25`'s own route), the mission sealed over it, and **the next boot REFUSED** — *"sealed attesting 3 record row(s) (tail 561050d408fb) and the store inside it carries 0"*. `24SPILL-P25`'s fix is prover-verified end to end this pass. |
| **T5** no unauthenticated file read on loopback | ✅ HELD | Against the **built binary**. Two controls: `/v1/status` (the deliberate carve-out) 200 `{"status":"never-fired"}`, and `/v1/wire` **with** the run token 200 — so the 401s are auth and not a dead server. **13 routes × {GET,POST} = 26 requests unauthenticated ⇒ 401, every one.** Five `24SEC-1`-template traversals (dot-dot, `%2e%2e%2f`, `....//`, a query-parameter carrier) ⇒ 404/`[]`, no `/etc/passwd` content. **Zero request-derived filesystem paths** in `cmd/scd`. |

---

## §4 Probe classes run this pass — 5, TWO NEW

1. ⭐ **NEW — FALSIFY THE EXIT, NOT THE PATH.** Pass 107 asked what happens when the box cannot *write*. This
   pass asked what happens when the box **stops** — mid-syscall-sequence, on an exit no `return` statement
   models. Every `defer`-based cleanup in this tree is a claim about the exits its author enumerated, and
   `SIGKILL` is in none of them. **This is the generalisation to run next: for every `defer`ed removal in the
   product, what does the process dying at that instant leave, and who reclaims it?**
2. ⭐ **NEW — THE RESIDUE LEDGER: WHO CREATES, WHO REAPS.** Enumerate every artefact-creating construction of
   a class (`.tmp-*`: three sites) and every reaper of that class (none), rather than checking the one site
   in front of you. It is `24COST-P2`'s law — *a fix landed at one call site is a hypothesis about a class* —
   turned around and pointed at **cleanup**: the fix installed a third creator into a class with zero
   reapers, and the class's other two members were small enough that nobody noticed there were none.
3. **THE FIX'S OWN COMMENT AS THE HYPOTHESIS.** `publishSealedCiphertext` states the hazard by name and in
   full; the probe was simply to test the sentence it asserts (`docs/06`'s standing law, earned again).
4. **THE ARM'S NAMED NON-OBSERVATION, READ ADVERSARIALLY.** `gates/seal-space` §5 bullet 1 is a *precise*
   disclosure — crash-atomicity of the publish — and the fix closes exactly what it names. The finding lives
   in the half-step the disclosure does not cover. **A named blind spot narrows where to look; it does not
   mean the neighbourhood was looked at.**
5. **THE CONSEQUENCE DRIVEN TO ITS FIXED POINT.** Not "an orphan exists" but "repeat until the box can no
   longer do its job" — the loop that turns a hygiene observation into a measured permanent denial.

⚠️ **A NOTE ON MY OWN COVERAGE.** Pass 107 recorded that its findings all came from *failure-of-the-machinery*
classes after several uniformly attacker-shaped passes. **This pass is the same shape again — no adversary,
the appliance's own teardown.** Two consecutive passes in one register is now the thing to watch: it is
plausible the machinery vein is genuinely rich right now (two space findings and a fix have landed in it),
and equally plausible I have stopped writing attacker-shaped probes. **T4's DDL arm was the only adversarial
probe this pass and it held.** Named so the asymmetry is visible rather than silent.

## §5 §4b — NOT re-run

`24INTENT-Q6` (2026-07-23 H1 declined the live-scratch attacker by name, and that adversary is the premise of
six consecutive gated units) is **still un-adjudicated**, and a second operator question would not resolve the
first. `24SPILL-P41` does not rest on it — there is no second process anywhere in this finding — so it routes
without waiting on the ruling. On re-reading `docs/00` from the file before judging anything: **my working
summary of the intent and the file did not disagree.**

---

## §6 How to reproduce

Disposable clone at `/tmp/p108` (probes are NOT in the live tree). Two files:
`services/knowledge/p108_orphan_probe_test.go` (§1), `services/knowledge/p108_tripwire_test.go` (T1/T3/T4),
`services/sandbox/p108_t2_test.go` (T2), `p108probe/t5_test.go` (T5).

⚠️ **The probe's volumes are named `p108d-…`/`p108s-…`, NEVER `sc-…`** — `SweepOrphanedScratch` runs at the
top of every `OpenSealed` and would detach a durable volume named to the product's own convention between two
boots of the probe's own mission, and the arm would report a finding it manufactured (`gates/seal-space` §4,
and `p39_durable_peak_probe_test.go`'s same note).

The kill is aimed by **size**, not by existence: the parent polls for `store.db.tmp-*` and fires `SIGKILL`
only once the temp exceeds 20 MB. **Aimed at existence instead, the kill lands between `CreateTemp` and the
first `Write` and every orphan is 0 bytes** — seven of them accumulated in the first run and the volume never
moved. ⭐ **The same defect at the same site costs nothing or costs a whole mission depending on which
microsecond the process dies in, and only the second one is the finding.** Recorded because it is exactly the
kind of thing that makes a re-run report "no effect".
