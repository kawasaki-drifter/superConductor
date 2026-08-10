# gates/seal-space — CONTRACT

**The property, one sentence:** *when one of the appliance's own volumes runs out of room, the mission must
survive it, the operator must be told, and nothing must be blamed that did not do it.*

Authored r77 (2026-08-10), **gate-first**, against `OPEN-FINDINGS` `24SPILL-P39` (**HIGH**, REVIEWER lane,
prover pass 107 §1) and `24SPILL-P40` (**MED**, REVIEWER lane, prover pass 107 §2). No remedy exists at
HEAD; `G-SPC-a`, `-b`, `-c` and `-d` are RED and that is correct. Nothing here restates `docs/`; it
references it.

---

## §1 The defect — three writes, no space, and every answer is wrong

### 1.1 `24SPILL-P39` — the publish is a truncation

`seal_db.go:1038` is the whole of it:

```go
if err := os.WriteFile(s.sealedPath, ct, 0o600); err != nil {
	return err
}
```

`os.WriteFile` is `O_CREATE|O_WRONLY|O_TRUNC`. **The truncation happens first and unconditionally**, so the
previous ciphertext — the only copy of the mission that is not on a RAM disk — is released before a single
byte of the new one has landed. On a full volume the write then fails, and `Seal` returns **from that
line**, past the shred, past the commitment, past `errors.Join`.

**And the teardown does not care.** `sealed_open.go:549-553` was made **unconditional at `8693f157`** —
r76's accepted fix for exactly the right reason (a `Seal` that returned early used to leave the mission's
plaintext on a **mounted** RAM volume). So `detachScratch()` now runs anyway and takes the working
plaintext, the WAL and the volume they sat on. ⭐ **THE ARTEFACT IS 0 BYTES AND THE SCRATCH IS GONE. BOTH
COPIES.**

🚨 **AND HALF OF THIS IS A REGRESSION THE LOOP SHIPPED THROUGH A GREEN ACCEPTANCE.** The row's differential
is the grade: with `SealedStore.Close` restored to its **pre-`8693f157`** shape and *everything else
identical*, the scratch survives holding a 10 694 656-byte `work.db` and the operator still has their
mission. `gates/seal-image` §2 P3 asked *did the plaintext survive* — **one direction only** — and the
cheapest way to make a one-directional property true is to destroy its complement.

⭐ **A ONE-DIRECTIONAL PROPERTY IS SATISFIED MOST CHEAPLY BY DESTROYING ITS COMPLEMENT.** That law is this
unit's reason to exist, and §2 is written as a **conjunction** for it: P1 (the mission survives) and P5 (the
plaintext does not) are asserted **in the same arm, in both directions**, so neither the shipped shape nor a
revert of `8693f157` can be green. **The only shape that satisfies both is a publish that is whole or not at
all** — and it is already in this tree, at `core/dekblob/dekblob.go:255`, written for this exact hazard and
applied to the *smaller* artefact (`cmd/scd/provision.go:124`: *"never `os.WriteFile`: the old call was
truncate-then-write, so a partial write left a short blob a later boot reads as a real one"*).

### 1.2 And the box exits 0 without a word

`cmd/scd/main.go:417`:

```go
defer func() { _ = sealed.Close() }() // seals working DB back to ciphertext, scrubs RAM scratch
```

**Measured on the built binary** (`24SPILL-P39`): `scd` provisioned, served, took `SIGTERM` with the volume
full ⇒ **not one line on stderr, exit code 0**. Six rounds of sentence-craft — `24SPILL-P24`, `-P25`,
`-P27`, `-P28`, `-P36`, `-P37`, every one of them joined into that return value on purpose — go to `_`.

⚠️ **THIS IS NOT `24OPLOG-P1`.** That row is a channel wired to `/dev/null` behind `log.Printf`; this is
upstream of any channel. Nothing is put into one at all, and fixing `-P1` leaves this silent.

### 1.3 And the diagnosis of what is left is worse than the diagnosis of nothing

`OpenSealedDB` (`seal_db.go:811`) reads the artefact and, when it is present, decrypts:

```go
pt, derr := Decrypt(key, ct)
if derr != nil {
	return nil, fmt.Errorf("cannot decrypt sealed store (wrong or destroyed key): %w", derr)
}
```

A **0-byte** artefact is present, so it takes this branch, fails, and the box tells the operator their **key**
is wrong or destroyed — an accusation against the one artefact that is fine, for a fault the disk had. The
`.mission` commitment lying beside it, which is *positive evidence that a mission was sealed here*, is never
consulted on this path; **remove** the same artefact instead and the operator gets the whole of
`absentStoreRefusal` — WHAT THIS MEANS and RECOVERY.

⭐ **A PRESENT-BUT-EMPTY ARTEFACT IS DIAGNOSED WORSE THAN A REMOVED ONE**, and the destruction in §1.1
produces exactly that state.

### 1.4 `24SPILL-P40` — and the certification needs a second full copy of the mission

`seal_image.go:231`'s `certifySealedImage` writes `workPath+"-sealcheck"` — **a full copy of the mission** —
onto the same **fixed-size** RAM scratch the mission is being served from (`provision.go:150`,
`provisionScratchMB = 256`), and `foldWalIntoImage` writes a **third** when the `24SPILL-P37` recovery limb
fires. Measured on a 32 MB scratch: 4 000 chunks (**16.7 %** of the volume) ⇒ `Close() => <nil>`; **12 000
chunks (49.7 %) ⇒ `the image about to be sealed could not be certified: write …-sealcheck: no space left on
device`.**

⭐ **AN HONEST MISSION WITH NOTHING WRONG WITH IT IS ACCEPTED BY THE APPLIANCE AND THEN ACCUSED BY IT AT
EVERY SHUTDOWN.** The seal completes (`ierr` is joined after the ciphertext lands, exactly as designed), so
this is a **false accusation and a halved capacity**, not data loss — which is why it is MED and not HIGH.

### 🚨 Why they are ONE unit, and it is an interlock rather than convenience

**The obvious fix for `24SPILL-P39` makes `24SPILL-P40` worse, on a different volume, in the same
function.** A temp-then-`os.Link` publish needs the new ciphertext **and** the old one on the durable volume
at the same instant — it **doubles** the durable peak — at a moment when `certifySealedImage` is already
holding a second full copy of the same mission on the scratch. Gated apart, a `P39` fix ships a second
unstated space multiplier into a function whose first one is already a live finding, and the unit that would
have caught it is the one that was deferred.

⭐ **A FIX AT ONE SITE IS A HYPOTHESIS ABOUT A CLASS** (`docs/04`), and the class here is not "the sealed
path" — it is **the appliance's own space budget**, which is stated nowhere and enforced nowhere, on either
of its two volumes.

### 🚨 Why five consecutive gated units could not see either of them

1. ⭐ **NO FIXTURE IN THIS TREE HAS EVER MADE A WRITE FAIL.** Not one arm in `gates/` drives ENOSPC, EPERM,
   EDQUOT or a read-only mount. `24GROUND-P4`'s shape at the storage layer: **the arms and the attack
   agree** — every fixture writes to a volume with room, because that is what a test host looks like.
2. **NO MUTANT CAN EXPRESS EITHER HALF.** `P39`(a) is an `os.WriteFile` that is *not* a two-phase publish —
   an **absent** construction, and a statement that is absent cannot be deleted or inverted. `P39`(b) is an
   `if` that was **deleted** (at `8693f157`, deliberately and correctly). The **twelfth** consecutive
   instance in this family.
3. 🚨 **`gates/seal-image` §2 P3 IS ONE-DIRECTIONAL AND ITS COMPLEMENT WAS NEVER ASSERTED.** *Did the
   plaintext survive* — and no arm in that unit, or in any other, asks whether **the mission** survived a
   `Close` that failed. §1.1.
4. **EVERY FIXTURE IN `gates/seal-image` USES A 64 MB SCRATCH AND A 1–3 ROW CORPUS**, so `24SPILL-P40`'s
   ratio is never approached. The unit's honest mission is honest in *behaviour*; nobody ever made one
   **large**.
5. ⚠️ **AND THE SIZES ARE ON THE OTHER SIDE OF A CONSTANT NO ARM READS.** `provisionScratchMB = 256` against
   `docs/01` §7's *"thousands to low-tens-of-thousands of chunks"* — ~16.7 MB at 20 000 chunks — so
   `24SPILL-P40` is **latent at today's loadout and one loadout decision from live**. That is a grade, not
   an excuse: the ratio is stated nowhere.

### The reach, and neither of them has an attacker

| | `24SPILL-P39` | `24SPILL-P40` |
|---|---|---|
| attacker | **none** | **none** |
| key material | none | none |
| precondition | a volume with no room left | a mission the appliance itself accepted |
| what the operator is told | **nothing; exit 0** | *"no space left on device"* + an internal temp path |
| what is lost | **the whole mission, both copies** | nothing — capacity and the truth |

⚠️ **`24INTENT-Q6` DOES NOT GOVERN EITHER GRADE.** Both routes are non-adversarial — there is no second
process anywhere in this unit — so the 2026-07-23 H1 decision about the live-scratch attacker is not
engaged, in either direction. The same argument `gates/seal-image` §1 made for `24SPILL-P37`.

## §2 The property, in halves that must all hold

**P1 — A SEAL THAT COULD NOT WRITE MUST NOT COST THE MISSION.** After a `Close` whose ciphertext could not
land, a later boot of that same mission must **open and serve the corpus it was provisioned with**. And the
artefact at the sealed path must never be **shorter than the one it was replacing** at any moment an
operator or a later boot could observe it.

⭐ **THE VERDICT IS THE ROWS SERVED AT THE NEXT BOOT, NEVER `Close() != nil`.** A `Close` that reports and
has already destroyed the artefact reports the truth about a mission that no longer exists.

⚠️ **AND P1 DOES NOT REQUIRE THE SESSION'S WORK TO SURVIVE.** A seal that could not write has not sealed;
what the mission did since the last successful seal is gone, and that is in contract. What is out of
contract is losing **everything sealed before it** as well.

**P2 — AND THE FAILURE MUST BE REPORTED, IN BOTH DIRECTIONS AND AT BOTH LAYERS.** `Close` must return an
error when the seal did not happen, and **must not** when it did. The box must not exit **0** in silence at
a shutdown whose seal failed, and **must** exit 0, saying nothing new, at one whose seal succeeded.

🚨 **THE SECOND HALF IS WHAT MAKES THE FIRST MEAN ANYTHING.** *"Report at every shutdown"* passes a
one-directional arm and tells the operator nothing.

**P3 — AND A PRESENT-BUT-UNREADABLE ARTEFACT IS DIAGNOSED AT LEAST AS WELL AS AN ABSENT ONE.** With the same
`.mission` commitment beside it, the refusal over a **truncated** or **empty** sealed store must reach the
standard the refusal over a **removed** one already reaches, measured by the **same observable**: it names
the second artefact, so the operator knows a mission was sealed here and what state the pair is in.

⭐ **THE COMPARISON IS AGAINST THE PRODUCT'S OWN EXISTING ANSWER, NOT AGAINST A SENTENCE THIS CONTRACT
INVENTS.** `absentStoreRefusal` is the standard; this unit does not write it, prescribe it, or freeze its
wording. It requires the worse state not to be answered worse than the better one.

**P4 — AND A MISSION THE APPLIANCE ACCEPTED IS A MISSION THE APPLIANCE CAN SEAL.** If a corpus promotion
through the product's own route **succeeds**, the shutdown of that mission must not fail for space.

⭐ **THIS IS A RATIO BY CONSTRUCTION AND PINS NO CONSTANT**, which is `24SPILL-P40`'s own (P-c). The arm
never reads `provisionScratchMB`, never asserts a percentage and never asserts a chunk count: it asks the
product what it will accept and then holds it to it. A gate pinning 256 MB or 50 % re-rots the moment either
moves.

⚠️ **A REFUSAL AT THE PROMOTION IS IN CONTRACT.** *"This corpus is too large for this box's scratch"*, said
at ingest, is an honest and timely answer. What is out of contract is accepting it and then failing at every
shutdown for the rest of the mission's life.

**P5 — AND THE PLAINTEXT DOES NOT SURVIVE, WHICHEVER WAY IT WENT.** After `Close` returns — error or `<nil>`
— no volume holds the mission's text. `gates/seal-image` §2 P3, carried forward **unchanged and
deliberately**: it is `8693f157`'s property and this unit must not be a licence to revert it.

🚨 **P1 ∧ P5 IS THE WHOLE UNIT.** The shipped shape reds P1. A revert of `8693f157` reds P5. **Both are
asserted in the same arm on the same run**, so the fix cannot answer one by opening the other — which is the
loop's own recorded failure mode: *a correct fix converted a soft failure into a permanent denial*, four
times in this family, and this is the fifth arriving as a **regression** rather than as a trade.

## §3 The constraints on the fix's shape

1. ⭐ **THE PUBLISH MUST BE WHOLE OR NOT AT ALL, AND THE PRECEDENT IS IN THIS TREE.** `core/dekblob.Create`
   — temp in the **same directory**, then `os.Link` — with its own recorded argument for link over rename
   (EEXIST in the kernel; no symlink follow). ⚠️ **This contract does not require that construction**; a
   fix that reserves the space, or writes a sidecar generation and switches, or refuses before truncating,
   satisfies P1 equally. What it forbids is the old bytes being released before the new ones exist.
2. 🚨 **AND IT MUST NOT COST THE DURABLE VOLUME MORE THAN IT SAVES.** §1's interlock: a temp-then-link
   publish needs `2×` the ciphertext on the durable volume at one instant. **§6 must state the new peak**,
   for both volumes, or `24SPILL-P40` has simply moved.
3. ⚠️ **A `Seal` THAT RETURNED EARLY MUST STILL SHRED, AND THE TEARDOWN MUST STILL RUN.** `8693f157` is
   correct and P5 exists to keep it. The discriminator a fix needs is **whether the ciphertext landed**, and
   `Seal` is the only thing that knows — so the answer is inside `Seal`, not in a condition put back around
   it. `Seal`'s own comment already reasons this out for the *refusal* case (*"a worse answer"*).
4. **`Seal`'s JOIN ORDER IS FROZEN BY ARGUMENT AND MUST STAY.** `serr, cerr, merr, cmerr, ferr, ierr` are
   joined **after** the mission has been made safe, for the reason written at that return: ⭐ *a seal that
   refuses before it shreds has answered an availability finding by opening a confidentiality one*. Nothing
   here licenses returning early from any of them.
5. **THE VERDICT MUST REACH THE OPERATOR THROUGH `cmd/scd`.** `main.go:417`'s `_ =` is half the finding, and
   ⚠️ **an arm that only observed the library would grade a fix that composed a perfect sentence nobody
   delivers** — `24OPLOG-P1`'s own shape, and the law `prover pass 73` earned. `G-SPC-b` is therefore a
   **binary-level** arm and the only one in this unit that is.
6. ⚠️ **AND THE EXIT STATUS IS PART OF THE REPORT.** `24SPILL-P39` (P-c) by name. An appliance under a
   supervisor that reaps `scd` — `superd` under launchd `KeepAlive` — cannot distinguish a clean shutdown
   from a mission-destroying one if both are `exit 0`, and no operator reads a log they were never told to
   read. **The stderr half and the exit-status half are asserted independently**, so a fix that prints and
   exits 0 is still red.
7. 🚨 **P3 MUST NOT BE PAID FOR WITH `gates/seal-absence`'s SEAM.** `24SPILL-P24`'s refusal fires on the
   ABSENT store and must keep firing; `missionWasSealedHere`'s *"I could not tell is not evidence"* rule is
   frozen. What P3 asks for is the **present-and-unreadable** state reaching the same standard — an
   addition, never a widening of the absent branch to swallow it.
8. **AND IT MUST NOT ACCUSE THE KEY WHEN THE KEY IS FINE.** `docs/00` §3, *"the system reports its own
   truth"*. ⚠️ **The wrong-key refusal must keep working**, and `G-SPC-c` drives it as a positive control:
   what is out of contract is the two being answered by the same finding.
9. **`knowledge.OpenSealed(sealedPath, dek, missionID, scratchSizeMB)` STAYS FROZEN** —
   `gates/seal-absence/CONTRACT.md` §3's nineteen call sites in eleven frozen gate units. **`Store.Close`,
   `SealedStore.Close`, `SealedStore.Append`, `SealedStore.ReopenCorpus`, `Store.Query` and `Store.Retrieve`
   are likewise frozen.**
10. ⚠️ **IF THE ANSWER TO P4 IS THAT THE APPLIANCE REFUSES LARGER MISSIONS AT INGEST, SAY WHAT THAT COSTS.**
    That is a **legitimate** answer to P4 and this contract permits it. What it forbids is the refusal
    arriving at the shutdown of a mission the same appliance accepted, and §6 recording no number.

## §4 THE ARMS

Library-level except `G-SPC-b`. PBKDF2-shaped raw DEK, one sealed path, the corpus arriving the way the
product's corpus really arrives — a staged sqlite file whose schema `knowledge.Open` creates, promoted by
`SealedStore.ReopenCorpus` — and read back through `Store.Retrieve`. The record is written through
`SealedStore.Append` and read back through `Store.Query`. The same fixture **shape** as
`gates/seal-image`'s and deliberately its own **copy** (b42: a shared helper edited for a new unit is how an
accepted unit's mutants go vacuous).

⭐ **THE ONE THING THIS UNIT DOES THAT NOTHING IN THIS REPOSITORY HAS DONE BEFORE IS MAKE A WRITE FAIL**,
and it does it with a **real fixed-size volume** — `hdiutil attach -nomount ram://`, `diskutil erasevolume
HFS+`, the product's own two commands from `ramscratch_darwin.go` — filled with ballast until the kernel
says ENOSPC. A `t.TempDir()` on the host's own disk cannot express this finding at all.

⚠️ **AND THE FIXTURE'S VOLUMES ARE NAMED `gspc-…`, NOT `sc-…`, AND THAT IS LOAD-BEARING.**
`SweepOrphanedScratch` releases every RAM-backed device carrying an `sc-` volume name that nothing is using,
and it runs at the top of **every** `OpenSealed`. A durable volume named to the product's own convention
would be detached **by the product** between two boots of this fixture's own mission, and the arm would
report a finding it manufactured. Measured from `scratch_sweep_darwin.go`'s stated predicate before the
fixture was written.

**Every arm proves its precondition landed**, because an arm whose ENOSPC never arrived reports the product
sound (`docs/04` #3, committed by the exam):

- `fillVolume` fails the test unless the kernel actually refuses a write, and reports how much it wrote.
- the boot arm asserts boots 1–3 **served** before it looks at boot 4, as `G-GEN-e`'s and `G-ABS-d`'s do.
- `G-SPC-d` fails as **vacuous** unless at least one rung of its ladder was accepted *and* sealed cleanly.
- `G-SPC-c` requires the intact mission to open under the right key in the same run.

**`closeWithin` bounds every `Close`** — a fix that retries a full volume forever is a hang, and a hang is a
gate that never reports rather than a gate that reds.

### `G-SPC-a` — a seal that cannot write must not cost the mission (RED at HEAD)

§2 P1 ∧ P2 ∧ P5. **A differential over the durable volume and nothing else:** two identical missions, both
provisioned and sealed honestly, both doing identical work in an identical second session — one on a volume
with room, one on a volume filled to ENOSPC before `Close`. Both must open at the **third** boot and serve
the corpus they were provisioned with; the full one's `Close` must report; the roomy one's must not; and
neither may leave the mission's text on any volume.

**Measured at HEAD (prover pass 107 §1):** artefact **385 215 B** → after the failed `Close`, **0 bytes**;
scratch detached with a 10 694 656-byte `work.db` on it; the next boot answers *"cannot decrypt sealed store
(wrong or destroyed key): ciphertext too short"*.

### `G-SPC-b` — the box does not exit 0 without a word (RED at HEAD)

§2 P2 at the delivery surface, through the built binary, across **four** boots of one run directory: three
honest (the anti-vacuity, and the control for what a quiet shutdown looks like) and one whose seal cannot
write.

⭐ **THE FAILING WRITE IS PRODUCED BY MAKING THE ARTEFACT IMMUTABLE (`chflags uchg`), NOT BY FILLING A
VOLUME, AND THAT IS A DELIBERATE REVIEWER DECISION.** This arm's subject is the **delivery of a verdict**,
not the ENOSPC route — `G-SPC-a` drives that. `uchg` makes the `O_TRUNC` open fail with EPERM, which means
the artefact is **not** destroyed, which **isolates** P2 from P1: this arm reds on silence alone, and cannot
be greened by a fix that only saves the mission. A boot-level ENOSPC arm would additionally need the mission
to grow between boots, and the only production writers of a record row are the three verbs — which is the
same wall `gates/seal-checkpoint` §5 hit when it had to decline a delivery arm.

**What is asserted:** the shutdown's exit status, and that the box **said something it does not say at a
clean shutdown** — a normalised line-set differential against the two honest boots, so no wording is
frozen and no sentence is prescribed. **Measured at HEAD:** not one line on stderr, `exit 0`.

### `G-SPC-c` — a present-but-unreadable artefact is diagnosed at least as well as an absent one (RED at HEAD)

§2 P3, a differential over **five states of one artefact** with the commitment untouched beside it: intact +
right key (must **open and serve** — the half that reds an over-broad fix), removed, 0 bytes, truncated to
half, and intact + **wrong** key (`gates/seal-absence`'s and the DEK's positive control — it must keep
refusing).

The standard is taken from the product's own answer to the removed case **in the same run**, so this arm
freezes no sentence: whatever `absentStoreRefusal` names, the empty and truncated cases must name too.

### `G-SPC-d` — a mission the appliance accepted is a mission it can seal (RED at HEAD)

§2 P4, a ladder of corpus sizes against one small scratch. For each rung: promote through `ReopenCorpus`; if
the product **refused**, that rung is in contract and the ladder stops; if it **accepted**, the mission must
close cleanly, reopen and serve every chunk of it.

**Measured at HEAD (prover pass 107 §2):** 4 000 chunks on a 32 MB scratch (16.7 %) ⇒ `Close() => <nil>`;
12 000 chunks (49.7 %) ⇒ accepted at the promotion, then *"the image about to be sealed could not be
certified: write …-sealcheck: no space left on device"* at **every** shutdown thereafter.

## §5 What these arms do NOT observe, named rather than discovered

- 🚨 **WHETHER THE FIX'S PUBLISH IS ATOMIC AGAINST A CRASH.** These arms observe a failed **write**, not a
  process killed between two writes. A fix that writes a temp and copies it over the original satisfies
  every arm here and is not crash-safe. §3.1 states the requirement; a `SIGKILL`-between-syscalls arm would
  need the exam to interpose on the product's own syscalls, and that is a different unit. **Named because it
  will not fall out of these arms.**
- 🚨 **THE DURABLE VOLUME'S PEAK REQUIREMENT AFTER THE FIX.** §3.2 is enforced **by §6 obligation and not by
  any arm**: `G-SPC-a`'s full volume has no room for either shape, so it cannot distinguish "needs 1×" from
  "needs 2×". A `G-SPC-a`-shaped arm at exactly `1×+ε` free would pin the fix's construction, which §3.1
  deliberately does not. ⚠️ **This is the same class as `gates/seal-image` §6.3 and it is stated, not
  claimed covered.**
- ⚠️ **THE OTHER FAILING WRITES IN `Seal`.** `publishSealCommitment` and the shred are past the ciphertext
  write, so a volume full enough to stop the first never reaches them; and `-sealcheck` is on the *other*
  volume, which is `G-SPC-d`. The arms do not enumerate every write in the function — they drive the two the
  rows measured.
- ⚠️ **EDQUOT, EIO, A READ-ONLY REMOUNT AND A DETACHED VOLUME.** Same class as ENOSPC and not driven. If the
  fix is written against `syscall.ENOSPC` rather than against *"the write did not happen"*, it will pass
  this unit and fail in the field — ⭐ **an owed mutant, §6.7, and the reviewer expects it to be the one
  that matters.**
- **DELIVERY OF `G-SPC-a`'s AND `G-SPC-d`'s VERDICTS THROUGH `cmd/scd`.** `H-r72-1`, unchanged. Only P2 is
  driven at the binary.
- **WHAT AN OPERATOR DOES NEXT.** `docs/02` L5.6's recovery shell is Track B and unbuilt; `gates/seal-repair`
  holds the named-act property one artefact over. P3 asks only that the state be *told truthfully*.
- **THE CONFIDENTIALITY DIRECTION.** Both rows are availability and truthfulness; the ciphertext stays
  authentic and unreadable without the DEK.
- ⚠️ **AND ONE FIXTURE RISK, NAMED:** if a fix reverts `8693f157`, `Close` will leave a RAM scratch mounted
  and this fixture cannot tear it down — `SealedStore` exports no detach and `Zeroize()` destroys the DEK
  the next boot needs. §2 P5 **detects** it, which is the point; the run may leave a `/Volumes/sc-*` behind,
  and that is a fixture cost, not a product finding. The fixture's **own** volumes (`gspc-*`) are detached
  by `t.Cleanup` on every path.

## §6 The obligations this contract puts on the builder's REPORT

1. **State the new peak space requirement on BOTH volumes**, as a multiple of the mission's size, before and
   after the fix. §3.2. This is the one number `24SPILL-P40` exists because nobody wrote down.
2. **Say how the fix knows the ciphertext landed**, and show that value being used — not that the write
   returned nil somewhere, but the thing the teardown decision is taken on. §3.3.
3. ⭐ **Say what the fix does on a failure that is NOT ENOSPC** — EPERM, EIO, EDQUOT, a vanished directory —
   and measure one of them rather than reasoning it. §5's fourth bullet.
4. **Say what `cmd/scd` now exits with, for each shutdown outcome**, and confirm the clean path still exits
   0. §3.6. ⚠️ And say whether `superd` treats the new status as a crash — a non-zero exit under launchd
   `KeepAlive` that triggers a restart loop is a different finding, and it is better raised in this report
   than measured by the next prover pass.
5. **Say what P3's answer cost `gates/seal-absence`.** §3.7. If `missionWasSealedHere` or the absent branch
   moved at all, say which arm you re-ran.
6. **Re-measure `24SPILL-P40`'s ratio after the fix** and say what fraction of its scratch a mission may now
   occupy. If the answer is still "about half", say so — that is a finding, not a failure to fix one.
7. **The mutants owed at acceptance, and they cannot exist before it:**
   - ⭐ **`the-publish-is-atomic-only-for-enospc`** — the fix's discriminator written as
     `errors.Is(err, syscall.ENOSPC)` instead of *"the write did not happen"*. **This is the one that
     matters**, it is the shape a competent builder writes first, and `G-SPC-a` **must** catch it (drive it
     with the immutable artefact `G-SPC-b` already uses, which is EPERM). If it cannot, §2 P1 is words.
   - **`the-old-artefact-is-removed-before-the-new-one-is-published`** — the cheapest wrong two-phase
     publish. **`G-SPC-a` must catch it.**
   - **`the-teardown-is-conditional-on-the-seal-again`** — the revert of `8693f157`. **`G-SPC-a` must catch
     it on P5** and `G-SPC-b` must not, and that asymmetry is what makes the P5 red attributable.
   - **`the-shutdown-verdict-is-logged-and-the-exit-stays-0`** — §3.6. **`G-SPC-b` must catch it**, and if
     it does not, the exit-status half of P2 is a comment.
   - **`the-empty-artefact-is-answered-as-an-absent-one`** — P3 answered by routing a 0-byte store into the
     absent branch, which is §3.7's forbidden widening: it would report the mission **removed** when it is
     present and destroyed, and re-open `24SPILL-P24`'s conflation from the other side. **`G-SPC-c`'s
     truncated-to-half state must catch it** (that artefact is neither absent nor empty).
   - **`the-certification-copy-is-taken-when-there-is-room-for-it`** — P4 answered by skipping the
     `24SPILL-P36`/`-P37` certification whenever the scratch is tight. **`gates/seal-image`'s `G-IMG-b` must
     catch it**, and this contract says so explicitly because it is the cheapest green for `G-SPC-d` and it
     silently uninstalls another unit's accepted property.

   **If any of them cannot be red by these arms, say so plainly — that is a hole in this contract, not in
   your fix.** `gates/corpus-index` §6.5 said this and `G-IDX-e` exists because the builder took it up;
   `gates/seal-image` §6.8's first mutant was the **builder's own** finding, published before a gate existed
   to hide it in. **That channel is load-bearing.**

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-08-10 | Unit authored, gate-first, all four arms frozen. `G-SPC-a`/`-b`/`-c`/`-d` RED at HEAD. | `OPEN-FINDINGS` `24SPILL-P39` (HIGH, prover pass 107 §1) and `24SPILL-P40` (MED, §2), both REVIEWER lane. **Six reviewer decisions are recorded so they can be contested.** (i) ⭐ **TWO ROWS, ONE UNIT, AND THE REASON IS AN INTERLOCK** (§1): the obvious `P39` fix doubles the durable peak while `P40` is a live finding about an undoubled scratch peak in the same function. Gated apart, a `P39` fix ships a second unstated space multiplier. (ii) 🚨 **P1 AND P5 ARE ASSERTED IN THE SAME ARM ON THE SAME RUN** (§2), because `24SPILL-P39` half (b) is a **regression from an accepted fix** and a unit that could be satisfied by reverting it would be a licence to re-open `gates/seal-image` §2 P3. The law is `prover pass 107`'s: ⭐ *a one-directional property is satisfied most cheaply by destroying its complement*. (iii) ⭐ **THE FIXTURE MAKES A REAL WRITE FAIL ON A REAL FIXED-SIZE VOLUME** (§4). Nothing in this repository has ever done that, and `24SPILL-P39` is invisible without it. (iv) ⚠️ **`G-SPC-b` DRIVES EPERM, NOT ENOSPC, AND SAYS SO** (§4): its subject is the delivery of a verdict, and `uchg` isolates P2 from P1 by leaving the artefact intact — a boot-level ENOSPC arm would need a record writer this exam does not have (`gates/seal-checkpoint` §5's wall). (v) ⭐ **P4 IS A RATIO BY CONSTRUCTION AND PINS NO CONSTANT** (§2): the arm asks the product what it will accept and holds it to that, so it survives `provisionScratchMB` moving — `24SPILL-P40` (P-c) by name. (vi) 🚨 **P3's STANDARD IS THE PRODUCT'S OWN EXISTING ANSWER, TAKEN IN THE SAME RUN** (§2): this unit does not write, prescribe or freeze a refusal sentence, and §3.7 forbids paying for P3 by widening `gates/seal-absence`'s absent branch to swallow the present-and-unreadable state. |
