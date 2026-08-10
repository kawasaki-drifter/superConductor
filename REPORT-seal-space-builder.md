# REPORT — `gates/seal-space` (`24SPILL-P39` HIGH, `24SPILL-P40` MED)

Builder pass against the unit `REVIEW-r77` authored gate-first. **All four arms were RED at HEAD; all four
are GREEN.** `TODO-seal-space.md` is the working memory; this is the hand-back.

| commit | what |
|---|---|
| `96ad1de7` | PHASE 1 — the plan, and the two frozen things the P39 fix has to thread |
| `92b99d80` | **`24SPILL-P39`(a)** the publish is whole or not at all — `G-SPC-a` |
| `b427e2fe` | **`24SPILL-P39`(d)** a present-but-unreadable store is diagnosed at least as well as a removed one — `G-SPC-c` |
| `1a275f48` | **`24SPILL-P40`** a mission the appliance accepts is a mission it can seal — `G-SPC-d` |
| `13a63bf0` | **`24SPILL-P39`(c)** the shutdown verdict and the exit status — `G-SPC-b` |
| `d9df2e35` | the same properties in the shape that does not rot two frozen mutants |
| `ee216970` | the rename's own comment carried the literal it was avoiding |
| `1f717c70` | the probe for `§6.1`'s number |

---

## §1 What I built

**`24SPILL-P39`(a) — the publish.** `services/knowledge/seal_db.go`: `os.WriteFile(s.sealedPath, ct, 0o600)`
is gone; `publishSealedCiphertext` is temp + `Chmod` + `Write` + `Sync` + `Rename` in the same directory,
with the temp removed on every path including the successful one. Rename and not `os.Link`, and the argument
is `publishCommitmentPlaintext`'s own, one artefact over: `dekblob.Create` must NEVER replace and this must
ALWAYS replace, so the primitive that refuses in the kernel is the wrong one here.

**And its failure is joined rather than returned**, which is `§3.3`: the old shape returned from that line
past the shred, so the working plaintext survived on the scratch and only the unconditional teardown took
it. Now the shred runs whichever way the publish went, and `Seal` stops **after the shred and before the
commitment** — publishing a commitment at a generation the store never reached would put the pair one apart
in the direction `checkSealGeneration` refuses, over a mission whose previous seal is intact.

**And what is reported over a failed publish is the failure** — not `merr`, `cmerr` and `ferr`, each of which
opens with the words *"sealed at rest"* about a seal that did not happen. `serr` and `ierr` are kept: they
are claims about what this shutdown did.

**`24SPILL-P39`(d) — the diagnosis.** `unreadableStoreRefusal` in the same file, on the arm where the
artefact demonstrably exists. It consults the commitment **as evidence rather than as classification**: the
commitment is sealed under the same mission key, so one that opens is a demonstration, in this run, that the
key this process holds is the mission's and the store is the damaged half. A commitment that does not open
under it either is the wrong-key case and says so. **`absentStoreRefusal` and `missionWasSealedHere` are
untouched** (`§3.7`).

**`24SPILL-P40` — the promotion.** `refuseCorpusThisMissionCannotSeal` in `seal_image.go`, called from
`ReopenCorpus` above the staging write. `sealScratchCopies = 2` names the seal's peak on the scratch — the
working database and `certifySealedImage`'s materialisation of the exact bytes — and the check is expressed
against **the volume the mission is actually on**, never against `provisionScratchMB`. The working files the
promotion replaces are credited as headroom, because the swap releases them.

**`24SPILL-P39`(c) — the delivery.** `cmd/scd/shutdown.go` (new) and one line of `main.go`. The verdict is
logged and the process exits **3**; the clean path prints nothing and still exits 0. The exit defer is
registered **first** so it runs last, and it fires only on a normal return so that a panic's own report is
never swallowed by an `os.Exit` taken during unwinding.

## §2 The gates

```
go vet -tags gate ./gates/seal-space/                                rc=0, no output
go test -tags gate -count=1 ./gates/seal-space/                      ok 51.117s   ← 4 arms, 4 GREEN
  -run TestGSpcA   PASS   roomy control green; full volume: 57534 B -> 57534 B, Close reported
  -run TestGSpcB   PASS   boots 1-3 exit 0 and identical; boot 4 exit 3, 2 novel lines
  -run TestGSpcC   PASS   all five artefact states; the standard is met by both damaged ones
  -run TestGSpcD   PASS   rungs 3000 and 6000 accepted and sealed; 9000 REFUSED at the promotion
ls -d /Volumes/gspc-* /Volumes/sc-*   after every run                no matches — no volume residue
```

`G-SPC-a`, verbatim, and the differential is the whole finding:

```
[roomy]: artefact 57534 B before boot 2, 8462591 B after; Close() => <nil>
PRECONDITION: /Volumes/gspc-a-full-… is full — 49020928 B of ballast written and the next write was refused.
[full]:  artefact 57534 B before boot 2, 57534 B after; Close() => THE MISSION WAS NOT SEALED, AND THE
         PREVIOUS SEAL IS INTACT: … no space left on device
```

`G-SPC-d`: `3000 chunks (6500352 B) ACCEPTED, Close() => <nil>` · `6000 (12931072 B) ACCEPTED, Close() =>
<nil>` · `9000 (19357696 B) REFUSED at the promotion — in contract`.

**Regression sweep, all green** (`-p 1`, serial):

```
seal-image 82.3s · seal-absence 38.6s · seal-checkpoint 17.6s · seal-corpus 30.5s · seal-generation 30.9s
seal-repair 77.5s · corpus-index 45.5s · corpus-inventory 40.9s · corpus-address 108.5s · corpus-live 17.8s
corpus-schema 31.4s · provision-reopen 9.9s · provision-dek 0.3s · record-custody 17.8s · record-wiring 22.5s
zeroize-plaintext 8.2s · zeroize-staging 41.8s · zeroize-shred 0.3s · bounded-read 7.0s · knowledge-spill 1.2s
STORE 0.5s · rest-plaintext 5.6s · artefact-attestation 2.9s · artefact-binding 2.9s · L2.2 0.3s · L2.3 27.5s
wire 13.9s · verbs 10.4s · worthalook 4.5s · operator-log 6.6s · superd 14.7s · category-vocabulary,
durable-channel, guard-output, hostile-job, known-set, loadverify, opaque, scan-destination, verb-cite,
verb-injection, verbs-substance, compute — all ok
go test -count=1 ./...                                               EVERY PACKAGE ok — zero red
```

⚠️ **Two packages could not be run and neither is mine:** `gates/provision` and `gates/operator-runtime`
answer *"build constraints exclude all Go files"* under `-tags gate` (they need `livegate`).
⚠️ **`gates/antipattern` is RED and was RED at `762590db`** — `TestA03_NoTestOnlyExports`, the committed A03
ledger, size still 14. Verified by checking out r77's HEAD and re-running it, not by assuming.
⚠️ **`gates/D0`, `L1.2`, `L1.3` were deliberately not run** (`D0`'s temp-mutant commit destroys a concurrent
commit; the others need `livegate`).

## §3 The rot debt this pass created, and the two thirds of it I paid

⭐ **EVERY FIX IS A CANDIDATE ROT EVENT FOR EVERY MUTANT IN THE TREE.** `--verify-applies`, one unit per
invocation, over a **clean** tree, on all 21 units whose mutants touch the four files I changed:

```
bounded-read 11 · hostile-job 8 · seal-checkpoint 5 · seal-corpus 5 · seal-generation 5 · seal-image 5
seal-repair 7 · zeroize-plaintext 22 · zeroize-staging 34 · corpus-inventory 4 · corpus-live 4
provision-reopen 7 · record-custody 4 · record-wiring 12 · rest-plaintext 5 · operator-runtime 1 · verbs 3
wire 6 · worthalook 3 · L2.3 19 · L5 5             — all still apply
seal-absence                                        — 5 of 6 apply, 1 ROTTED
```

**Three rots were measured. Two were mine to avoid and I avoided them; one is forced by the finding.**

**PAID — `g-gen-a-only-the-store-advances`.** It anchors on `cerr := publishSealCommitment(s.sealedPath,
s.key, next)` **at one tab**. My first shape wrapped that call in `if perr == nil { … }` to keep the
commitment off a generation the store never reached, and rotted it. The shred and the commitment are
independent, so the shred moved above the commitment and the publish's refusal returns **between** them:
same property, no conditional, anchor intact — and the plaintext goes sooner, which is the safe direction.
`seal_db.go`'s own `applianceWorkingCopies` comment settled the identical fork the same way (`H-r46-1`).

**PAID — `g-gen-a-the-comparison-is-deleted`.** It mutates `OpenSealedDB`'s binding of `readSealCommitment`
and then asserts, by grep of the whole **file**, that the old spelling is gone. My new refusal introduced a
second copy of that spelling (`H-r10-1`'s COUNT COLLISION class) and the mutant reported ROTTED over a tree
it applied to. Renamed to `attested` — **and then it still reported ROTTED, because the comment explaining
the rename quoted the old spelling verbatim.** ⭐ **A GREP CANNOT TELL CODE FROM PROSE, IN BOTH DIRECTIONS —
`docs/04` #5's rule has a mirror image and this is it.** Measured, twice, not reasoned.

**UNPAID AND FORCED — `g-abs-d-the-refusal-is-computed-and-the-box-serves-anyway`.** Its edit (B) anchors on
`defer func() { _ = sealed.Close() }() // seals working DB back to ciphertext, scrubs RAM scratch` — **the
exact line `24SPILL-P39`(c) is about**. No formulation of the fix can keep that literal, because the `_` is
the defect. The mutation itself is unaffected in intent; only the anchor moved. The mutant is the
reviewer's file and I have not touched it. The re-authoring is one pattern:

```perl
# gates/seal-absence/mutants/g-abs-d-…sh, edit (B) — replace the \Q…\E body with the line as it now stands:
s#\Qdefer func() { shutdown.sealReported(*missionID, storePath, sealed.Close()) }() // seals working DB back to ciphertext, scrubs RAM scratch\E#if sealed != nil {\n\t\t\tdefer func() { shutdown.sealReported(*missionID, storePath, sealed.Close()) }() // seals working DB back to ciphertext, scrubs RAM scratch\n\t\t}#s
```

Its `grep -cF 'if sealed != nil {' == 2` self-check is unaffected: `main.go` still carries exactly one before
the mutation. Everything else in that file — the (A) edit, all six over-apply checks — applies unchanged;
I re-ran them.

## §4 The obligations `CONTRACT.md` §6 puts on this report

### 6.1 The peak space requirement on BOTH volumes, before and after

**The scratch: 2× the mission, before and after, and it is now NAMED and ENFORCED rather than implicit.**
`sealScratchCopies` is that number, and `refuseCorpusThisMissionCannotSeal` is where it is asked. Unchanged
in magnitude — what changed is that the appliance now knows it.

**The durable volume: from `max(OLD, NEW)` to `OLD + NEW` at one instant — up to 2× the mission.** `§5`'s
second bullet says no arm can see this, so I measured it and committed the measurement
(`services/knowledge/p39_durable_peak_probe_test.go`, `TestProbeTheDurablePeakThisPublishCosts`, a real
48 MB volume). ⭐ **The measurement is the BAND in which the two shapes disagree — `free < new ≤ free +
old`** — because `O_TRUNC` hands the old artefact's blocks back before the first byte is written:

```
  the previous sealed artefact:          1929407 B
  free space at the moment of the seal:  1060864 B
  the shipped shape had to write into:   2990271 B   (free + the old artefact's own blocks)
  Close() => THE MISSION WAS NOT SEALED, AND THE PREVIOUS SEAL IS INTACT: … no space left on device
  the artefact after the seal:           1929407 B
  boot 3 after the refused seal: the mission opened and served all 400 chunks.
```

⚠️ **So the fix has a cost and it is not zero: a durable volume without room for one further copy of the
mission now REFUSES to seal where it previously succeeded.** It refuses safely — previous seal intact,
mission reopenable, failure reported — and that is the trade `§3.1` asks for. **It is gateable now that it
is a number**, which is `REVIEW-r77` §5's last bullet asking to be answered: an arm at `1×+ε` free would pin
the construction, but an arm at **`free = old/2` with `new > free`** pins only the property, and this probe
is its fixture.

### 6.2 How the fix knows the ciphertext landed, and where that value is used

`perr := publishSealedCiphertext(s.sealedPath, ct)` — the return of the publish itself, not a free-space
check taken before it and not an error class. It is used in exactly three places, all in `Seal`:
`if perr == nil { s.generation = next }`, `if perr != nil { return errors.Join(perr, serr, ierr) }` above the
commitment, and the commitment call that the early return guards. ⭐ **The discriminator is "the write did
not happen", which is a fact about this write rather than a prediction about the volume.**

### 6.3 What the fix does on a failure that is NOT ENOSPC — measured, not reasoned

**EPERM, measured through the built binary, and it is `G-SPC-b`'s own arm:** `chflags uchg` on the sealed
store makes the `rename` fail with *"operation not permitted"*. The fix behaves identically to the ENOSPC
case — nothing is truncated, nothing is removed, the temp is cleaned up, the shred still runs, the joined
answer reaches `cmd/scd`, the box says two things it does not say at a clean shutdown and exits 3. **There is
no error-class branch anywhere in the publish**, so EIO, EDQUOT, EROFS and a vanished directory take the same
path by construction: the temp is written and the name is switched, or neither happens.

### 6.4 What `cmd/scd` exits with, per outcome — and whether `superd` treats it as a crash

| shutdown | measured |
|---|---|
| clean seal (boots 2 and 3 of `G-SPC-b`) | **exit 0**, and nothing said that was not said last time |
| the seal could not write (boot 4) | **exit 3**, plus the joined report on stderr |
| refusal to BOOT (`log.Fatalf`) | **exit 1**, unchanged — and `defer`s do not run at all |

**3 and not 1 deliberately:** a box that never served is a different event from a box that served a whole
mission and could not put it away, and 1 is already spoken for by every boot refusal.

⚠️ **`superd` does NOT treat it as a crash, because `superd` does not read it at all.**
`cmd/superd/main.go:510` is `_ = c.Wait()`; liveness is a non-blocking read of a per-incarnation `done`
channel, so a child that exits 3 is classified exactly as a child that exits 0 — **Down**, one Restart. There
is no new restart loop and no new escalation path. What that also means is stated as `H-spc-4` below: **the
exit-status half of §2 P2 has, today, no reader inside the product.** The stderr half does — `superd`'s
`spawn` hands every incarnation a real descriptor (`24OPLOG-P1`'s fix), so the report lands in the
diagnostics file.

### 6.5 What P3's answer cost `gates/seal-absence`

**Nothing moved.** `absentStoreRefusal`, `missionWasSealedHere`, `commitmentRecoveryRoute` and the
`fs.ErrNotExist` arm are byte-identical; the new refusal is an addition on the arm where `ReadWhole`
succeeded, which the absent branch never reaches. `readSealCommitment` gained a second caller and is
otherwise untouched. Re-ran: **`gates/seal-absence` ok 38.560s**, and 5 of its 6 mutants still apply (the
sixth is `g-abs-d`, §3, and it rotted on `main.go` rather than on anything P3 did).

### 6.6 `24SPILL-P40`'s ratio after the fix

**Still about half, and that is a finding rather than a failure to fix one — but it is now said at the
ingest instead of at every shutdown.** The usable fraction is `(free + the working files being replaced) / 2`
measured on the mission's own volume. On `G-SPC-d`'s 32 MB scratch: **12 931 072 B accepted (≈ 39 % of the
volume, sealed clean, reopened whole)**; **19 357 696 B refused at the promotion** with a sentence about the
box's own sizing. Scaled to the shipped `provisionScratchMB = 256`, a fresh mission may carry roughly
**≤ 128 MB** of corpus.

⚠️ **The third copy is not priced.** `foldWalIntoImage` writes a recovered serialization when the WAL could
not be folded in — a 3× peak — and that limb fires only when something else held an sqlite connection across
the shutdown, which the same seal already reports through `ferr`. Charging every mission a third of its
capacity to insure against a state that is itself a reported fault seemed the wrong trade; it is recorded
here rather than left to be discovered.

### 6.7 The six owed mutants — I wrote all six as probes and RAN them. Four cannot be red.

`CONTRACT.md` §6.7 says: *"If any of them cannot be red by these arms, say so plainly — that is a hole in
this contract, not in your fix."* Taking that up, measured on this tree, restoring after each:

| # | owed mutant | contract expects | **MEASURED** |
|---|---|---|---|
| 1 | `the-publish-is-atomic-only-for-enospc` | `G-SPC-a` **must** catch it, *"and if it cannot, §2 P1 is words"* | 🚨 **NOT CAUGHT.** `G-SPC-a` **and** `G-SPC-b` both GREEN |
| 2 | `the-old-artefact-is-removed-before-the-new-one-is-published` | `G-SPC-a` must catch | ✅ **CAUGHT.** RED: *"THE SEALED ARTEFACT IS SHORTER … −1 B where there were 57534 B"* |
| 3 | `the-teardown-is-conditional-on-the-seal-again` | `G-SPC-a` must catch on P5 | 🚨 **NOT CAUGHT** (was catchable before this fix — see below) |
| 4 | `the-shutdown-verdict-is-logged-and-the-exit-stays-0` | `G-SPC-b` must catch | ✅ **CAUGHT.** RED: *"THE SEAL FAILED AND THE BOX EXITED 0"* |
| 5 | `the-empty-artefact-is-answered-as-an-absent-one` | `G-SPC-c`'s truncated state must catch | 🚨 **NOT CAUGHT.** `G-SPC-c` GREEN over the widening §3.7 forbids |
| 6 | `the-certification-copy-is-taken-when-there-is-room-for-it` | `gates/seal-image`'s `G-IMG-b` must catch | 🚨 **NOT CAUGHT.** `gates/seal-image` **ok 81.342s** with the skip in |

**1 — and this is the one the reviewer said would matter.** The plausible shipped shape is not
`errors.Is(err, syscall.ENOSPC)` around a repair — there is nothing to repair from once `O_TRUNC` has run —
it is the *prediction*: `if avail, ok := availableBytes(dir); ok && avail < len(ct) { refuse }; return
os.WriteFile(...)`. I built exactly that and ran both arms. `G-SPC-a`'s volume is **full**, so the prediction
is right and the mutant refuses safely. `G-SPC-b`'s artefact is **immutable**, so `os.WriteFile`'s `O_TRUNC`
open fails with EPERM *before* truncating and nothing is destroyed there either. ⭐ **A CHECK-THEN-USE
DEFECT IS INVISIBLE TO EVERY ARM IN WHICH THE CHECK HAPPENS TO BE RIGHT**, and both of this unit's failure
modes are ones the check predicts correctly. What would separate them is a write whose failure the statfs
cannot foresee: **a sealed path whose FILE resolves to a different volume than its DIRECTORY** — a symlink
into a full volume. The prediction passes (it measures the roomy directory), `os.WriteFile` follows the link
and truncates on the full one, and the mission dies; the whole-or-nothing publish writes its temp in the
roomy directory and switches the name. ⚠️ **I have not built that arm and I am not claiming it works** — it
also collides with `H-spc-5`, since `rename` would replace the operator's symlink with a real file. A
`SIGSTOP`-and-fill race would drive it too, at the cost of being a Bernoulli arm like `G-STG-w`.

**3 — and the cause is my own fix, which is why it is stated rather than left.** With the teardown made
conditional again (the revert of `8693f157`), `G-SPC-a` stays **GREEN**. The reason is `§3.3`: `Seal` now
shreds on the failed-publish path, where it used to return above the shred — so the RAM volume the revert
leaves mounted holds **no mission text**, and `requireNoPlaintextSurvives` walks a scratch with nothing in
it. The revert is still worse (an undetached device, and a plaintext survival whenever the shred itself
fails), but P5's observable is the TEXT and the revert's damage is now the VOLUME. ⭐ **A FIX THAT SATISFIES
ONE CLAUSE OF A CONTRACT CAN REMOVE THE EFFECT A DIFFERENT CLAUSE'S MUTANT WAS GOING TO BE CAUGHT BY.** The
arm that would hold it is `os.Stat(scratchDir)` after `Close` — `§5`'s last bullet already prices the fixture
cost. **`g-img-b` is unaffected and I executed it: RED, and the tree restored clean** — its edit (1) returns
above the shred, so its red is attributable to that half.

**5** — routing a 0-byte store into `absentStoreRefusal` (the widening `§3.7` forbids by name) leaves
`G-SPC-c` GREEN, because that refusal names the commitment too and naming the commitment is the whole
assertion. An arm that would catch it without freezing any wording: **the refusal over a PRESENT artefact
must not be, normalised, the SAME text as the refusal over a REMOVED one** — the same differential shape
`G-SPC-b` already uses for the boot log.

**6** — `gates/seal-image`'s fixtures use a 64 MB scratch and a 1–3 row corpus, so a certification that
skips *when the scratch is tight* is never asked to skip there. The interlock `CONTRACT.md` §6.7 relies on
("this contract says so explicitly because it is the cheapest green for `G-SPC-d`") **is not present**. It
did not matter this round — the fix takes the promotion route and the certification is unconditional — but
it would have.

## §5 The fix I did not make, and why

⭐ **THE OBVIOUS `24SPILL-P40` FIX IS FORECLOSED BY AN ACCEPTED MUTANT OF ANOTHER UNIT, AND THE CONSTRAINT IS
ON AN ORDERING THAT NEITHER CONTRACT STATES.** The doubling exists because `certifySealedImage` materialises
`pt` while the working database is still on the volume. Shredding the working plaintext **before** the
certification removes it outright — peak 1×, no capacity lost, no refusal needed — and it costs nothing,
because `SealedStore.Close` detaches the scratch immediately afterwards either way.

It is not available. `gates/seal-image`'s `g-img-b-the-seal-refuses-instead-of-completing` reds **by effect**
on plaintext still being on the scratch when its early return fires; shredding earlier makes that mutant
GREEN over the defect it was written to catch. Its self-check also pins
`line(certifySealedImage) < line(shredDBFiles)`, so the certification cannot move down either. The other two
routes are worse: certifying the file in place under a before/after hash weakens `24SPILL-P36` (whose whole
content is that the certified thing is `pt` and not a path), and skipping the certification when the scratch
is tight is §6.7's forbidden mutant.

So the fix is the one `§2 P4` and `§3.10` explicitly permit — refuse at the promotion, say what it costs —
and the better one is handed back as `H-spc-2`. **`sealScratchCopies` is one constant away from it**: if the
reviewer re-authors `g-img-b` against an ordering that shreds first, this becomes a two-line change and the
appliance's usable capacity doubles.

⚠️ **And a second, smaller instance of the same class:** `publishSealedCiphertext` is a **second copy** of
`publishCommitmentPlaintext`'s temp-then-rename rather than a shared helper, because
`g-abs-a-commitment-published-under-a-name-nothing-reads` asserts `os.Rename(tmpName, path)` **in
`seal_commitment.go`**. Hoisting the construction into one home would rot it. Two publishers of durable
artefacts now carry the same twenty lines; that is the wrong shape for a rule about *every* artefact this
appliance publishes, and it is the reviewer's call.

## §6 `## HOLES`

**`H-spc-1` — the durable peak is 2× and no arm enforces it.** §4/6.1. Measured and committed as a probe;
`REVIEW-r77` §5 asked whether the answer is gateable — **it is, and the probe is the fixture**.

**`H-spc-2` — an accepted mutant of `gates/seal-image` forecloses the `24SPILL-P40` fix that would remove
the doubling.** §5. A frozen artefact of one unit constraining the shape of a fix in another, on an ordering
neither contract states as a property. This is the one I would most like ruled on.

**`H-spc-3` — the promotion check cannot see the record's growth.** Rows appended after the promotion land
on the same working DB and nothing re-asks, so a mission accepted at ingest can still outgrow its scratch
through use. `G-SPC-d` drives the promotion only. The honest arm is a mission that appends until it crosses
the line — and `gates/seal-checkpoint` §5's wall applies: the only production writers of a record row are
the three verbs.

**`H-spc-4` — `superd` discards `scd`'s exit status** (`cmd/superd/main.go:510`, `_ = c.Wait()`), so the
exit-status half of §2 P2 has no reader inside the product today. `G-SPC-b` reads it; launchd and an
operator at the box read it; the supervisor does not. Not a defect of this fix — a fact about where the
verdict currently stops, one layer further out than `24SPILL-P39` reached.

**`H-spc-5` — `os.Rename` over a symlinked sealed path replaces the LINK; `os.WriteFile` followed it.**
Nothing in the tree symlinks `store.db`, and `dekblob.Create` chose `os.Link` partly for this reason
(*"link does not follow a symlink at the destination"*). It is a behaviour change on a path no arm drives,
and it interacts with the arm §4/6.7 proposes for owed mutant 1.

**`H-spc-6` — four of the six owed mutants cannot be red by these arms**, and one of the four
(`the-certification-copy-is-taken-when-there-is-room-for-it`) is owed by a **different** unit that also
cannot red it. §4/6.7 has the measurement and a proposed shape for each. `CONTRACT.md` §6.7 asked for
exactly this and it is the highest-value thing in this report.

**`H-spc-7` — `gates/provision` and `gates/operator-runtime` cannot be run under `-tags gate` at all**
(*"build constraints exclude all Go files"*), so `just gates` reports `[setup failed]` for them and no
`--verify-applies` run covers their arms. `gates/operator-runtime` has a recorded mutant against
`cmd/scd/main.go`, which I changed. It still **applies**; whether it still **reds** is unmeasurable without
the `livegate` box.

**`H-spc-8` — `gates/antipattern`'s `TestA03_NoTestOnlyExports` is committed-RED and nothing in the loop
distinguishes it from a regression.** I only established it was pre-existing by checking out `762590db` and
re-running. `A03 LEDGER SIZE: 14`, unmoved. This is `H-b77-1`'s shape one file over: the arm has a reader,
but its expected verdict is recorded only in a memory file.

## §7 What I think is wrong, with the argument

1. **`CONTRACT.md` §6.7's first owed mutant is stated as a requirement on `G-SPC-a` and `G-SPC-a` cannot
   meet it.** §4/6.7. The contract's own words — *"If it cannot, §2 P1 is words"* — are the right test and
   the answer is that it cannot, for a reason the contract could not have known: **both of this unit's
   failure modes are ones a free-space prediction gets right.** I do not think §2 P1 is words — mutant 2
   reds hard, and the property is held by construction rather than by prediction — but the unit cannot
   *demonstrate* the difference between those two, and that is worth a sentence in the change log rather
   than a mutant nobody can write.
2. **`§6.7`'s sixth mutant names `G-IMG-b` as the guard and `G-IMG-b` is not one.** Measured. If the
   reviewer wants that interlock to exist it needs a tight-scratch fixture in `gates/seal-image`, and until
   it does, "another unit holds this" should not appear in a contract as a reason.
3. **`§5`'s second bullet ("the durable volume's peak … enforced by §6.1's REPORT obligation and by no arm")
   can be closed now.** The band `free < new ≤ free + old` pins the property without pinning the
   construction, and `TestProbeTheDurablePeakThisPublishCosts` is a working fixture for it.

Nothing in `GATES.md`/`CONTRACT.md` needs correcting for the arms themselves: all four are non-vacuous, all
four have their anti-vacuity halves, and the two decisions I most expected to argue with — `G-SPC-b` driving
EPERM rather than ENOSPC, and P4 being a ratio by construction — are both right, and the second one is what
made `24SPILL-P40` fixable without pinning `provisionScratchMB`.
