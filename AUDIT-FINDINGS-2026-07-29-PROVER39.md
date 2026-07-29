# PROVER — out-of-loop pass 39

**HEAD audited:** `150d7a3` (delta since pass 38's `dec273c`: reviewer `78d65b6`→`d77b35e`, builder `2dcd8b1`→`150d7a3`).
**Units in the delta:** `gates/zeroize-staging` accepted 8/8; builder fixes for `24STAGE-P3` (`6f974ce`) and `24SWEEP-P2` (`64264a3`).
**Method:** `git clone` of HEAD to `/tmp/p39`, probes RUN against unmodified product code at the importable layer, probe files deleted before any gate run. **RUN, not READ.**

**The loop's GREEN is real and I reproduced it:** `zeroize-staging`, `L2.3`, `zeroize-plaintext`, `zeroize-shred`, `provision-reopen` all `ok` at this HEAD; `just tripwire` deterministic subset GREEN with every line printing its own observed count. **Both findings below sit underneath that green.** The `ram://` census is **0** — the sweep fix genuinely discharged the 375-device backlog four passes had watched climb, and my own probes leaked nothing (census 0 after teardown).

---

## 1. `24STAGE-P4` (HIGH) — the staging shred's bound is PATH containment, and a hard link is not path-contained

**Where:** `services/knowledge/staging_shred.go:218` (`case info.Mode().IsRegular():` — the entry is classified plaintext and nothing further is asked of it) × `:272-276` (every `sc.plaintext` entry is handed to `shredFile`) × `:98-104` (`withinDir`, the containment test, which is only ever applied to *symlink targets*) × `gates/zeroize-staging/CONTRACT.md` §6 obligation 3 (*"the destruction is bounded by `dir`"*) × `gates/zeroize-staging/g_stg_entry_type_test.go:177` (G-STG-h, which plants a **symlink** at `<dir>/corpus.db.staging`).

**The property claimed.** Obligation 3, frozen 2026-07-29, and restated in the code's own doc comment at `:260-265`: *"IT IS BOUNDED BY dir … a destruction that is too STRONG destroys the operator's own data and claims success; on an appliance whose one irreversible act is this one, that is not the smaller failure."*

**The effect measured.** A hard link in the staging dir, to a file outside it. `os.Link`, not `os.Symlink` — one character of difference in the plant, and the entry is a *bona fide regular file*:

```
entry .../stage/corpus.db.staging: IsRegular=true mode=-rw-------
ShredStagingDir returned: <nil>
outside file read err=<nil>
outside file bytes now: "\x82\x1e|I\xe5l\xe3.\xcf\x14مQǚ\xf7\x9f\xb3\xfd\xdc#\x87\xdeN\x06\x92}o\xa7\x97[&0…"
ESCAPED THE BOUND: .../operator-notes.txt was destroyed by a shred scoped to .../stage.
                   ShredStagingDir err=<nil>; Gone=(true,<nil>)
```

The operator's file outside the staging directory is **overwritten with random bytes**, `ShredStagingDir` returns **`nil`**, and the independent observer answers **`(true, nil)`** — so `cryptoshred.Shred` reports success and `/v1/operator/zeroize` answers `200 {"zeroized":true}`. The plaintext-class shred is *correct* about the mission's own bytes; it is the bound that is not there.

**Why the gate and its mutant both missed it — the structural reason.** This is the contract's own row-3 diagnosis, rotated ninety degrees for the **third** time:

- Row 1 learned: *a contract enumerating N things to destroy needs a check that N is the whole extension.*
- Row 3 learned: *this contract described its whole extension by CONTENT and never by TYPE* — §4's five fixtures held the entry type constant, so the fix was `IsRegular()`, not `!IsDir()`.
- **Row 4 is this:** the fix now describes containment by **PATH** and never by **INODE**. G-STG-h's fixture holds the *link kind* constant exactly as §4's held the entry type constant. Its own comment says *"It does not matter how it got there — an operator's symlink, a restore, a shared directory … What matters is what the product does when it finds one"* — and then expresses the property with one link mechanism only.
- **And there is no line to mutate.** `Mode().IsRegular()` is not *wrong* on a hard link; it is *right*. The reviewer's mutants perturb the symlink classification, which is the code that exists. This is `24STAGE-P1`'s lesson at the containment axis: **a missing containment axis is not a mutable line**, the same way a missing half was not.

**Reachability / blast radius.** The plant precondition is *identical in class* to the symlink case the loop just graded HIGH — the product writes neither, and `H-stg-1` records that no doc constrains what `--provision-staging-dir` may point at. Verified: **nothing in the product creates a hard link into staging** (the only `os.Link` is `core/dekblob/dekblob.go:245`, temp+link within the blob dir), so a refuse-and-name treatment breaks no product path. Blast radius is arbitrary-file overwrite-then-unlink outside the bound, at `scd`'s privilege, reported as success — and it is reached **twice**: on every `/v1/operator/zeroize` (the fourth half) and on **every boot, unauthenticated, with no operator in the loop** (`cmd/scd/main.go:120`, the boot sweep). Unlike `24STAGE-P3` this does *not* leave mission plaintext readable; it destroys the operator's data instead, which the code's own comment at `:263` argues is not the smaller failure.

**Fix property (REVIEWER — not code).** The destruction must not modify any byte reachable only from *outside* the resolved staging root, and for a regular file **path containment does not establish that**. A regular file with a link count greater than one has another name, and the shred cannot prove that name lies inside the root; so it takes the treatment obligation 3 already chose for a link leading out — **refused, named, and NOT destroyed**, never silently shredded. Gateable by effect today: plant a hard link in the staging dir to a canary outside it, run the shred, assert the outside canary is **byte-identical** afterwards and that the call **named the entry** rather than returning `nil`, with the ordinary artefact beside it still destroyed as the anti-vacuity half. The mutant that must go RED: *"treat a multiply-linked regular file as ordinary plaintext."* Anti-vacuity for the fixture itself: **vary the link KIND, not the link target** — that is the axis both prior fixtures held constant.

---

## 2. `24SWEEP-P3` (MED — latent, no in-process path) — the orphan sweep's ownership test cannot tell a predecessor's orphan from a LIVE mission

**Where:** `services/knowledge/scratch_sweep_darwin.go:177` (`strings.HasPrefix(name, scratchVolumePrefix)` — the entire ownership test) × `:184` (`hdiutil detach -force`) × `:12-14` (the invariant the file cites: *"any mission scratch that exists at startup CANNOT belong to a live mission"*) × `cmd/scd/main.go:139` (the **new** boot-seam caller added by this commit, which runs unconditionally and *before* the mission-key branch at `:179`) × `gates/L2.3/g_l23t_unmounted_orphan_test.go:192` (G-L23u, whose bound fixture is a **non-`sc-`** device).

**The property claimed.** `64264a3`'s message and the file header: the sweep *"is BOUNDED … a device is released only when it is BOTH RAM-backed AND carries a mission-scratch volume name"*, guarding against *"a destruction with no upper bound — an operator's own RAM disk … gone at every boot."*

**The effect measured.** A live mission's scratch is RAM-backed and carries an `sc-` name, so it satisfies the bound exactly:

```
LIVE mission scratch mounted at /Volumes/sc-p39live-5ab32e91
holding an open read/write handle on /Volumes/sc-p39live-5ab32e91/work.db (the live working store)
SweepOrphanedScratch -> detached=[/Volumes/sc-p39live-5ab32e91] errs=[]
the live mount point is GONE: stat …: no such file or directory
write to the live open handle after the sweep: write …/work.db: input/output error
device still attached? false
```

The sweep reports it as a successfully released orphan. The serving process's open handle on its working store returns **`input/output error`**. Consequence at shutdown: `SealedStore.Close()` (`sealed_open.go:256-266`) runs `Store.Close()` → `Seal()` → `detachScratch()`, and `Seal()` reads the working file *off that scratch* — so a mid-flight detach means **the mission's data since the last seal is never sealed to ciphertext**, and the at-rest store is silently stale.

**Why the gate and its mutant both missed it.** Both new gates construct their subject as an orphan *by fixture*: `MakeOrphanScratchForTest` makes an orphan, G-L23t asserts an unmounted `sc-` orphan **is** released, G-L23u asserts a **non-`sc-`** device is **not**. So the "leave it alone" direction is gated only for *foreign-named* devices. **Liveness is never observed by anything** — the volume-name prefix is a proxy for "belongs to a dead predecessor", and the sweep's safety rests entirely on a *call-ordering argument* (`OpenSealed` sweeps before it attaches its own scratch) which is sound in-process and says nothing about any other process. No mutant can perturb an ordering argument that lives in a comment.

**Reachability.** No in-process path: `provisionSealedStore` is called once, from `main.go:180`, after the boot sweep at `:139`. Reach is **cross-process overlap**, and the supervisor's own recovery path creates it: `superd` is under launchd `KeepAlive` (`packaging/launchagents/com.superconductor.superd.plist:22`) and spawns `scd` with **no `Setpgid`** (`cmd/superd/main.go:330` — children stay in the group for a teardown group-kill that only runs if something kills the group). `scd` does not watch its parent — no `Getppid`, no `SIGHUP` handling. So a SIGKILLed `superd` leaves a **live, serving, orphaned `scd`** with its scratch mounted; launchd restarts `superd`; the new `superd` spawns a new `scd`; that `scd`'s boot sweep detaches the live one's working store. `scripts/run.sh:60` guards the shell path by pidfile; nothing guards this one. Note the class is **pre-existing** (the old `diskutil unmount force` over `/Volumes/sc-*` would also have broken a live sibling) but the fix **amplifies the effect** from "unmounted, device recoverable by an unprivileged `diskutil mount`" to "device destroyed, handles dead" — and `main.go:139` adds a second, earlier caller that runs **even in the COLD state with no mission key**, widening the window.

**Fix property (REVIEWER — not code).** "Is this scratch an orphan?" must be answered by an observation of **liveness**, not by an inference from the volume NAME — a name-shaped proxy for a lifetime property is the shape this project has now paid for at the mount point (`24SWEEP-P1`), at the device layer (`24SWEEP-P2`) and here. Two candidate observables, both testable today: a holder check on the device before releasing it, or a single-instance interlock the sweep is downstream of, so "no other appliance process is alive" is *established* rather than asserted in a comment. Gateable by effect: with a scratch this process is serving off — a canary written and an open handle held — a call to `SweepOrphanedScratch` must **leave it attached and name it**, while an orphan beside it is still released (the anti-vacuity half, so the gate cannot pass by sweeping nothing). Mutant: *"drop the liveness check and fall back to the name prefix"* → RED. **The fixture must vary LIVENESS while holding the volume name constant** — G-L23u varies the name, which is why it cannot see this.

---

## 3. `24INTENT-Q3` (QUESTION — OPERATOR lane, §4b) — the boot sweep is an automatic destruction, and `docs/00` §3 says there is no automatic trigger

**§4b self-check first, per the section's own instruction.** I re-read `docs/00-PRODUCT.md` §1 and §3 **from the file** before judging. My working summary matched it on the one-workspace invariant, the capture-with-power-maintained threat model and *"one zeroize renders the whole workspace unrecoverable"*. **No self-drift to report this pass.** But re-reading §3 surfaced a clause my compressed summary had *not* carried, and it bears directly on both findings above.

**The chain.** `docs/00` §3: *"a captured box is sealed, not readable; **the only wipe is operator-initiated zeroize behind the confirm boundary. No automatic trigger** — no duress, dead-man, or failed-auth auto-shred."*

`cmd/scd/main.go:119-125` — the boot sweep — is an **automatic, unauthenticated, every-boot destruction**: `ShredStagingDir` *overwrites and unlinks* every regular file under an operator-configured path, with no operator, no grant and no confirm boundary. Its justification chain is: `24STAGE-P1` (a promoted staging corpus has no destroyer) → the reviewer's `gates/zeroize-staging/CONTRACT.md` §3 caller obligation → the boot sweep. That reaches `docs/00` §3's *"one zeroize renders the whole workspace unrecoverable"* — a real invariant — but the **last link is loop-introduced**: a boot-time sweep is a mechanism the reviewer's contract asked for, and the sentence it serves is about what a *zeroize* must reach, not about what a *boot* may destroy unbidden.

**Why this is a question and not a routed lane.** Two readings are both defensible and I cannot adjudicate between them from a compressed context. (a) The staging dir is the product's own scratch; cleaning it is housekeeping, not a wipe, and §3's clause is plainly about *auto-shred of the mission* — duress, dead-man, failed-auth. (b) The clause is a hard rule about *what may destroy bytes without an operator*, and the boot sweep is literally an automatic shred on a path the operator supplies and may share (`H-stg-1`: no doc constrains what `--provision-staging-dir` may point at). Reading (b) is what makes `24STAGE-P4` above sting: the automatic path is precisely the one that reaches *outside* the bound, on every boot, unattended.

**For Dave.** Does *"no automatic trigger — the only wipe is operator-initiated"* govern the boot sweep, or only mission zeroize? If it governs, the boot sweep should **report and refuse** rather than destroy unbidden, and `docs/00` §3 wants a sentence distinguishing the two; if it does not, `docs/00` §3 wants that said explicitly, because the next builder to read that clause beside `main.go:120` will find them in tension. Related standing rows: `24INTENT-P1`, `24INTENT-Q1`, `24INTENT-Q2`.

---

## 4. Cleared — what I could NOT break

Recorded so the next prover does not re-run these blind, and so "found nothing there" is distinguishable from "never looked".

- **C1 — the sweep's `hdiutil info` parse.** Measured a real scratch built exactly as `newRAMScratch` does: the device line is `/dev/disk10\t\t/Volumes/sc-p39layout-aa11` (empty middle field → `strings.Split` gives 3 fields → mount point read correctly), `image-path` precedes the `/dev` lines in every block, and the whole-disk-first assumption holds. **Sound.**
- **C2 — `deviceVolumeName` on the whole disk.** A real RAM scratch is whole-disk HFS+ with **no partition scheme**: `diskutil info /dev/disk10` → `Whole: Yes`, `Volume Name: sc-p39layout-aa11`. The ownership read is not lucky; it is correct for the layout the product mints. **Sound.**
- **C3 — `withinDir` lexical containment.** Probed the prefix-sibling case (`root=/…/stage`, `target=/…/stagex` → `../stagex` → not within) and the root-itself case (`rel == "."` → within). Both sides are `EvalSymlinks`-resolved by every caller. **Sound.**
- **C4 — `stagingPlaintextGone` inferring absence from a vanished name.** `24STAGE-P3` obligation 2 holds structurally: `resolveStagingRoot` never treats the configured path as an artefact, so there is nothing for the destruction to unlink out from under the observation.
- **C5 — the sweep detaching a non-mission RAM device.** The `ram://` discriminator and the `sc-` prefix together did keep my foreign-named RAM image attached. The bound works in the direction G-L23u gates; it fails in the direction nothing gates (§2).
- **C6 — device leakage from my own probes.** `ram://` census **0** before and **0** after. Unlike passes 35-38, this pass leaked nothing, and the fixed sweep is why.
- **Not run (named so the gap is visible, not silent):** the scan-then-destroy **TOCTOU** on `ShredStagingDir` (a regular file swapped for an out-of-bound symlink between `scanStagingDir` and the `shredFile` loop). Structurally present; it needs a racing writer with staging-dir write access, and the separate ingestion program is the only candidate. **Un-probed this pass**, graded LOW on reach, recorded rather than dropped.

## 5. Standing tripwires (§3)

| Tripwire | This pass | How |
|---|---|---|
| The seal fails closed | **HOLDS** | deterministic block GREEN — ephemeral twins 4/4 signed, persistent wrap/unwrap refusals 3/3, loader REOPEN branch 2/2 |
| The sandbox denies network | **HOLDS by enforcement** | `TestG12a_NetworkDeniedByEnforcement` RUN this pass, `ok` — the target parks it as LIVE; it is executable on this host and I executed it |
| Provenance never launders | **unreachable-by-prover** | `TestG13e` needs a real MLX model swap. Last genuinely proven: pass 24 (`e344b5d`, 24LOADOUT-P3) |
| The record is append-only | **HOLDS** | `gates/L2.4` `ok` |
| No unauthenticated loopback file read | **HOLDS** | `gates/wire` `ok`; `gates/store` `ok` |
| *"one zeroize renders the whole workspace unrecoverable"* | **the three pass-38 falsifications are CLOSED** — `24SWEEP-P1`, `24SWEEP-P2`, `24STAGE-P3` all measured fixed at this HEAD (`ram://` 375→0; symlinked staging dir refused, not falsely certified). **Newly falsified in the OTHER direction by `24STAGE-P4`:** the zeroize now destroys *more* than the workspace and still reports success. |
| Sandbox contains READS | **still FALSIFIED** — `24SBOX-P1` HIGH, OPEN **seven** rounds; `24SBOX-P2` records that its gate `G1.2j` is `//go:build livegate` and no target executes it |

## 6. Probe classes run this pass

**New this pass:** *entry-type vs entry-IDENTITY* (§1 — the axis after type: two names, one inode); *ownership-by-name vs liveness* (§2 — a lifetime property answered by a string prefix); *supervisor-overlap reach tracing* (§2 — `Setpgid`/`Getppid`/`KeepAlive` as the reachability question for a single-instance assumption).
**Repeated:** control probe (the ordinary artefact beside the hostile one); end-to-end effect measurement at the importable layer with the product's own `StagingHalf`; in-the-wild residue re-measurement (`ram://` census); seam probing across the two-unit join (`cmd/scd` lifecycle × `services/knowledge` destruction); `docs/00` clause comparison; device-layer layout measurement; six negative probes (§4).
**§4b run in full** (not self-check only): `docs/00` re-read from the file first; no self-drift; one drift candidate surfaced as a question (§3).
**Honest note on coverage:** both findings this pass came from a *single* generative move — "the fix names an axis; what is the axis after it?" That is one kind of probe, and a pass that only ever finds defects of the shape the previous pass found is a pass running out of kinds. The TOCTOU I named-and-did-not-run in §4 is the visible edge of that.
