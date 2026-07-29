# PROVER pass 36 — the sweep unmounts, it never detaches: a prior mission's plaintext is still on this box

**Out-of-loop falsifier.** HEAD `db786f6`. Delta since pass 35 (`65902bb`) = 15 commits — the reviewer's
24ZERO-P2 + 24PROV-P5 acceptance round (`3f5f9a4`…`a9017c9`) and the builder's 24ZERO-P3 build
(`d2e4f4e`…`db786f6`).

Toolchain: Go 1.26.4 darwin/arm64, just 1.55.1, macOS 26.5.1, real hardware. **All verdicts RUN, not READ**,
in a throwaway clone `/tmp/pv36` (`git clone` of HEAD). The live tree carries only this file and the
`OPEN-FINDINGS.md` rows. Probe RAM devices created by this pass were torn down (`hdiutil detach -force`);
verified `no sc-* volumes remain`.

**Suite state at HEAD:** `just gates` in the clone — every gate `ok`, including `gates/L2.3` (9.914s),
`gates/zeroize-plaintext` (2.699s) and `gates/zeroize-shred` (0.272s). The single RED is `A03`
(14 exported symbols with no production caller — the expected governance ledger).

---

## 24SWEEP-P1 — HIGH — the orphan sweep unmounts the volume and leaves the RAM disk attached

### Where

| file:line | what is there |
|---|---|
| `services/knowledge/scratch_sweep_darwin.go:29` | `exec.Command("diskutil", "unmount", "force", vol)` — comment on `:28` says *"force-unmount the volume (**detaches the underlying RAM disk image too**)"* |
| `services/knowledge/ramscratch_darwin.go:45` | the mission's OWN teardown, for contrast: `exec.Command("hdiutil", "detach", "-force", node)` |
| `services/knowledge/sealed_open.go:156-162` | the only production caller; `for _, e := range serrs { _ = e }` under a comment saying *"it **IS logged** so a persistently-stuck orphan is visible rather than silent"* |
| `gates/L2.3/g_l23g_orphan_sweep_test.go:43-58` | the gate: asserts `os.Stat(dir)` fails and the dir is in `detached`, then logs *"plaintext canary **unreachable**"* |
| `services/knowledge/scratch_testseam.go:22` | the fixture's safety net: `if _, statErr := os.Stat(d); statErr == nil { cleanup() }` — runs the real detach **only if the mount point still exists** |

### The property claimed

`docs/00` §3: *"one zeroize renders the whole workspace unrecoverable — which is exactly what the whole-volume
canary scan (`02-DELIVERABLES.md` L2.3) proves."*
`scratch_sweep_darwin.go:12-15`: any `/Volumes/sc-*` at startup *"is an orphan from a crashed/killed/power-cut
predecessor whose plaintext working WAL would otherwise sit mounted until reboot — finding 24L23-F2."*
`gates/zeroize-plaintext/CONTRACT.md` §1 cites this sweep as settled prior art (*"already sweeps for a
persistently-stuck orphan"*) when justifying that the working plaintext is a half of the crypto-shred.

### The effect measured

**(1) The product's own sweep reports success and leaves the device attached.**

```
$ hdiutil attach -nomount ram://131072   ->  /dev/disk353
$ diskutil erasevolume HFS+ sc-pv36probe-aa11 /dev/disk353
$ echo "CANARY-PV36-mission-plaintext-must-not-survive-the-sweep-7e21" \
      > /Volumes/sc-pv36probe-aa11/work.db-wal

$ go run ./cmd/pv36sweep          # calls knowledge.SweepOrphanedScratch() verbatim
detached=[/Volumes/sc-pv36probe-aa11]
errs=[]

$ ls -d /Volumes/sc-pv36probe-aa11
ls: /Volumes/sc-pv36probe-aa11: No such file or directory      <-- what G-L23g asserts

$ hdiutil info | grep /dev/disk353
/dev/disk353
$ diskutil list /dev/disk353
/dev/disk353 (disk image):
   0:   sc-pv36probe-aa11   +67.1 MB   disk353                  <-- STILL ATTACHED, still named, still HFS+
```

Recovered two ways, neither privileged:

```
$ dd if=/dev/disk353 bs=1m count=64 | strings | grep CANARY-PV36
CANARY-PV36-mission-plaintext-must-not-survive-the-sweep-7e21          <-- raw read, no remount

$ diskutil mount /dev/disk353
Volume sc-pv36probe-aa11 on /dev/disk353 mounted
$ cat /Volumes/sc-pv36probe-aa11/work.db-wal
CANARY-PV36-mission-plaintext-must-not-survive-the-sweep-7e21
```

For contrast, on the same device, the call the mission's own cleanup uses:
`hdiutil detach -force /dev/disk353` → `"disk353" ejected` → device gone from `hdiutil info`, `/dev/disk353`
gone. **The two teardown paths do different things and only one of them releases the RAM.**

**(2) The full crash → restart → zeroize chain, end to end** (`cmd/pv36chain`, real RAM scratches, real
`knowledge.OpenSealed`, real `cryptoshred.Shred`):

```
STEP 1  mission A crashed: /Volumes/sc-missionA-5823087e/work.db-wal holds 42 bytes of plaintext, device /dev/disk353
STEP 2  mission B open on /Volumes/sc-missionB-7f7d3509; the restart's sweep has run
        mission A mount point gone after sweep (what G-L23g asserts)
STEP 3  cryptoshred.Shred(working plaintext) = <nil>
        half.Gone() = (true, <nil>)   <- the operator's evidence
STEP 4  is mission A recoverable?
        Volume sc-missionA-5823087e on /dev/disk353 mounted
        READ BACK /Volumes/sc-missionA-5823087e/work.db-wal: "CANARY-MISSION-A-PLAINTEXT-pv36-chain-4d9b"
```

`half.Gone()` — the *independent* observation 24ZERO-P3 was built so the operator could trust — returns
`(true, <nil>)`. One `diskutil mount`, no key, no privilege, and mission A is back.

**(3) This is not hypothetical. It has already happened on Dave's box, produced by the project's own gates.**
Snapshot taken this pass:

```
$ hdiutil info | grep -c "image-path      : ram://"
345

$ hdiutil info | grep "image-path      : ram://" | sort | uniq -c
 239 image-path      : ram://65536       (32 MB — G-L23g's own sc-orphan-fixture-* volumes)
 105 image-path      : ram://524288      (256 MB = provisionScratchMB — sc-g-l23j-gate-prob* mission scratches)
   1 image-path      : ram://131072
```

**345 unmounted-but-attached RAM disk images**, ~34 GB of nominal capacity, every one a survivor of
`SweepOrphanedScratch`. And the project's own canary is still readable in them:

```
$ diskutil mount readOnly /dev/disk11
Volume sc-orphan-fixture-6008e224 on /dev/disk11 mounted
$ ls -l /Volumes/sc-orphan-fixture-6008e224
-rw-------@ 1 dave  staff  51 Jul 26 20:37 work.db-wal
$ cat /Volumes/sc-orphan-fixture-6008e224/work.db-wal
ORPHAN-CANARY-plaintext-must-not-survive-sweep-9f1c
```

That is `G-L23g`'s canary, written **2026-07-26**, on a device `G-L23g` certified PASS with the words
*"plaintext canary unreachable"*, still readable three days and many green suites later. *(Restored to
unmounted-but-attached, as found — the leftovers are evidence and were not cleaned up.)*

**Why the fixture leaks, mechanically:** `scratch_testseam.go:22` fires the real `hdiutil detach` safety net
only `if os.Stat(d) == nil`. When the sweep *succeeds* the mount point is gone, so the safety net is skipped —
the net is keyed on the same proxy the gate is. Sweep success is exactly the condition under which the device
is guaranteed to leak.

### Why the gate and its mutant both missed it

`docs/06` §0, the proxy-for-the-effect gap, in its purest form. **The effect is "the plaintext bytes are
released"; the observation is `os.Stat(mountpoint)`.** Every observer in the chain reads the same proxy —
`G-L23g`'s assertion, `SealedStore.ShredHalf().Gone`'s `os.Stat(s.scratchDir)`, and the fixture's own cleanup
guard — so `diskutil unmount` satisfies all three simultaneously while doing half the job. A mutant that
breaks the unmount reddens the gate; there is no mutation of *"unmount instead of detach"* because the author
believed, as the comment on `:28` states, that unmount **is** detach.

Structurally it is also a **seam**: `SweepOrphanedScratch` (in `scratch_sweep_darwin.go`, gated by
`gates/L2.3`) and `newRAMScratch`'s cleanup (in `ramscratch_darwin.go`, gated by `gates/zeroize-plaintext`)
are two teardowns of the same resource, owned by different units, and nothing compares them. 24ZERO-P3 audited
every teardown *it* introduced and cited the sweep as already-solved prior art rather than re-measuring it.

Secondarily: `sealed_open.go:160`'s `_ = e` means a sweep that genuinely fails is **silent**, contradicting the
comment two lines above it. `swept` is discarded too. So neither a stuck orphan nor a successful-but-incomplete
one produces a single line of output.

### Reachability / blast radius

- **Trigger:** any `scd` termination that skips `SealedStore.Close`/`Zeroize` while the box stays powered —
  a crash, a `SIGKILL`, an OOM, an operator force-quit. `superd`/launchd `KeepAlive` (docs/00, 2026-07-27
  vehicle row) then restarts `scd`, which calls `OpenSealed`, which runs the sweep. **The restart is the
  design; the sweep is on the restart path.**
- **Result:** the prior mission's decrypted working DB and WAL persist in an attached RAM device for the rest
  of the boot, invisible to every observation the product makes, and untouched by a subsequent zeroize.
- **Against the threat model:** `docs/00` §1 — *"It can be captured; that is a design input, not an edge
  case."* A captured **powered** appliance (battery, carried, seized) whose operator fired zeroize and read
  `{"zeroized":true}` still carries recoverable plaintext. The crypto-shred is irrelevant here because this
  content was never ciphertext.
- **Honest bound:** RAM disks do **not** survive a power cycle. The window is crash → capture with power
  maintained. That is precisely the field posture the RAM scratch was chosen for
  (`ramscratch_darwin.go:15-18`: *"a field device is exactly the thing whose power is yanked"*) — the control
  holds for power-off and fails for stay-powered.
- **Second consequence, measured:** unbounded accumulation. One 256 MB device leaked per crash-restart cycle,
  never released. At 345 devices the box is already carrying the residue of its own test suite.

### The shape of the fix — properties, not code

1. **A scratch teardown is complete only when the backing DEVICE is released, not when the mount point is
   gone.** The observation must be the device (`hdiutil info` / the `/dev/diskN` node), never `os.Stat` on
   `/Volumes/...`. This is one property with three sites: the sweep, `ShredHalf().Gone`, and the test fixture's
   safety net — and a gate that only fixes the sweep leaves the other two reading the same proxy.
2. **A canary written to an orphaned scratch must be unreadable by RAW DEVICE READ after the sweep**, not
   merely unreachable by path. The existing G-L23g fixture already writes the canary; the assertion is what
   needs to change, and the mutant that must go RED is *"detach downgraded to unmount"*.
3. **A sweep that could not fully release a volume must be reported, not discarded.** `sealed_open.go:160`'s
   `_ = e` is the 24ZERO-P2 discipline (*"its error is never discarded"*) unapplied one call site over — and
   here the value already exists, so this is strictly smaller than the 24ZERO-P3 signature work.
4. **The count of `ram://` devices attributable to this product should be zero after a clean teardown**, and
   that is directly assertable in a gate.

---

## 24CANARY-P1 — MED — the whole-volume canary scan is neither whole-volume nor the production store

### Where

`gates/L2.3/g_l23e_canary_scan_test.go:14-43` × `gates/L2.3/canary_needles.go:31-54` ×
`services/seal/sealedstore.go:24` × `docs/02-DELIVERABLES.md` L2.3 × `docs/00-PRODUCT.md` §3.

### The property claimed

`docs/02` L2.3, gate 2, quoted verbatim: *"write a canary, zeroize, **scan the whole volume — DB, journal,
WAL, temp, scratch — zero hits**. Don't reason about where plaintext might be; search for it."*
`docs/00` §3 names this scan as what *proves* one zeroize renders the whole workspace unrecoverable.
The gate's own header repeats it: *"scan the WHOLE volume (DB, journal, WAL, temp, scratch)"* … *"walk EVERY
file under the store dir"*.

### The effect measured

- The scan's root is `dir := t.TempDir()` (`g_l23e_canary_scan_test.go:15`), handed to
  `scanVolumeForCanary`, which is a `filepath.Walk` of that one directory. **It is a directory scan, not a
  volume scan.** It never touches `/Volumes/sc-*`, never touches the RAM scratch where the mission's
  decrypted plaintext actually lives, and cannot see an attached-but-unmounted device at all — so the residue
  in 24SWEEP-P1 is outside its reach by construction. The word *"scratch"* in both the deliverable and the
  gate's own comment has no corresponding code.
- The store under test is `seal.NewSealedStore` — which **`A03` reports, in this same suite run, as having no
  production caller** (`/tmp/pv36/services/seal/sealedstore.go:24:1 NewSealedStore`). It mints its own
  in-memory DEK (`sealedstore.go:28-32`); production seals via `knowledge.OpenSealed` +
  `seal.SealDEKPersistent`. Confirmed by execution: `grep -rn "seal.NewSealedStore" cmd/ api/ services/`
  excluding tests returns **nothing**.
- `st.Zeroize()` at `:35` is called with its return value discarded — the ephemeral store's zeroize, not
  `SealedStore.Zeroize`, and therefore not the composition 24ZERO-P3 built.

So the artefact `docs/00` §3 cites as the proof of the product's most irreversible guarantee exercises a
constructor the product never calls, over a temp directory that is not the volume, and would pass identically
if the entire RAM-scratch plaintext path leaked.

### Why the gate and its mutant both missed it

The gate is self-consistent and its mutants (`g-l23e-plaintext-wal.md`, `g-l23e-base64-wal-leak.md`) test
whether the *ephemeral* store leaks into its own temp dir — which it correctly catches. Nothing in the loop
compares a gate's **scope** against the sentence in `docs/02` it claims to discharge; A03 flags the dead
export but draws no conclusion about the gate resting on it. The name `scanVolumeForCanary` asserts the scope
the function does not have, and the name is what every later reader trusted — including
`gates/zeroize-plaintext/CONTRACT.md`, which builds on the assumption that the volume-level scan is covered
elsewhere.

### Reachability / blast radius

Not a runtime defect — an **evidence** defect, and it is what let 24SWEEP-P1 live undetected across the whole
24ZERO series. The named proof of `docs/00` §3 is unable to observe the place the plaintext is.

### The shape of the fix — properties, not code

1. **The L2.3 canary scan must run against the store the product actually constructs** (`OpenSealed` +
   persistent DEK), not `seal.NewSealedStore`.
2. **Its scan root must be the mission's RAM scratch volume and every RAM device the process created**, so
   that "scratch" in `docs/02` L2.3 has a referent in code; a scan whose root is a `t.TempDir()` cannot
   discharge a sentence containing the word *volume*.
3. **A gate that names a `docs/0x` sentence should fail if its scan root cannot reach the storage that
   sentence names** — the generalisable property, and the one that would have caught this without anybody
   suspecting the sweep.

---

## Tripwires (§3) — checked this pass

| Tripwire | Verdict this pass |
|---|---|
| **The seal fails closed** | **HOLDS** for the ciphertext-at-rest path — `gates/L2.3` ok (9.914s), `gates/provision-dek` ok, `gates/provision-reopen` ok (8.324s), all RUN in the clone. |
| **One zeroize renders the workspace unrecoverable** (`docs/00` §3) | **FALSIFIED — see 24SWEEP-P1.** Measured: `cryptoshred.Shred(...) = <nil>`, `half.Gone() = (true, <nil>)`, prior mission plaintext read back from an attached device. |
| **The sandbox denies network** | **HOLDS by enforcement** — `gates/compute` ok, `gates/L1.2` ok. **Staleness flag: `24SBOX-P1` (HIGH, prover pass 35) is still OPEN and un-actioned for 3 rounds** — network is denied, `(allow file-read*)` is not, and model-written code read mission key material and the API token. Network-denial and read-denial are being conflated by the tripwire's own framing. |
| **Provenance never launders** | **HOLDS** — `gates/SPINE/s1…s6` ok, `gates/verbs-substance` ok, `gates/guard-output` ok (13.251s). |
| **The record is append-only** | **HOLDS** — `gates/L2.2` ok, `gates/retraction` ok, the 24REC family green. |
| **No unauthenticated file read on the loopback API** | **HOLDS** — `gates/wire` ok (12.402s), `gates/verb-injection` ok, `gates/L5` ok. |

---

## Cleared — probes that failed to escape containment

Recorded so the next prover does not re-run them blind, and so "nothing found" stays distinguishable from
"stopped looking".

- **C1 — sqlite sidecar completeness.** Hypothesis: sqlite leaves plaintext beyond `-wal`/`-shm`/`-journal`
  (`etilqs_*` temp files, sort spill) that `dbSidecars` misses. **Measured** over a live `OpenSealed` mission
  with writes: the scratch held exactly `work.db`, `work.db-shm`, `work.db-wal` plus `.fseventsd` (102 bytes,
  filesystem metadata). No extra sqlite artefact. **Not broken.**
- **C2 — happy-path Zeroize.** `SealedStore.Zeroize()` returned `<nil>` and the scratch dir was genuinely
  gone (`stat: no such file or directory`) — the mount-point-level teardown does work on the clean path.
  The defect is in the *sweep*'s teardown, not the mission's own. **Not broken.**
- **C3 — the staging-corpus plaintext.** `ReopenCorpus`'s plaintext source is shredded at
  `cmd/scd/main.go:188` with its error checked (`knowledge.ShredCorpusFile`), and the prior working DB is
  shredded at the commit point with `closeErr`/`shredErr` joined and reported. **Not broken.**
- **C4 — the reopen basename alternation.** `work.db` ↔ `work.reopen.db`: after a swap, `WorkingPlaintextGone`
  tracks the retargeted path and the old path is shredded on the committing branch with its failure surfaced.
  No orphaned working file in the alternation. **Not broken.**
- **C5 — `Seal()` vs WAL mode.** Hypothesis: `Seal` reads only `work.db` while committed pages sit in an
  uncheckpointed `-wal`, so the seal captures a stale DB and then shreds the real content. `Store.Close()`
  runs before `Seal()` and sqlite checkpoints on last-connection close; no divergence observed.
  **Not broken — but only observed on the clean path, not under a forced non-checkpointing close.**

## Probe classes run this pass

1. **Seam probe** — two teardowns of one resource owned by different units (`SweepOrphanedScratch` vs
   `newRAMScratch`'s cleanup). *This is what produced 24SWEEP-P1.*
2. **Proxy-vs-effect probe** — take every "gone" assertion in the shred path and ask what physical fact it
   actually reads. *Produced 24SWEEP-P1 and 24CANARY-P1.*
3. **Comment-as-claim probe** — test the property an annotation asserts (`"detaches the underlying RAM disk
   image too"`, `"it IS logged"`, `"plaintext canary unreachable"`, `"scan the WHOLE volume"`). *Four hits,
   four false.*
4. **Gate-scope-vs-docs probe** — compare a gate's actual scan root/subject against the `docs/0x` sentence it
   claims to discharge. *Produced 24CANARY-P1.*
5. **In-the-wild residue probe** — inspect the real machine for accumulated artefacts of the defect rather
   than only constructing one. *Produced the 345-device measurement and the 2026-07-26 canary.*
6. **End-to-end chain probe** — crash → restart → sweep → zeroize, through real product entry points, with the
   operator-visible verdict recorded at each step.
7. **Filesystem-inventory probe** — enumerate what a live mission actually writes rather than reasoning about
   it (C1).

---

## §4b — intent check (self first)

**Re-read `docs/00-PRODUCT.md` from the file before judging anything.** My working summary of the intent —
three verbs; single air-gapped appliance; provenance never launders; crypto-shred total under one key; no
terminal, ever — matched the file. **No drift to report in my own compression this pass.**

**No drift candidate found in the delta.** 24ZERO-P2/P5 and 24ZERO-P3 all trace directly to a `docs/00` §3
sentence — *"Crypto-shred zeroize… Destroying the key destroys the data"* and *"one zeroize renders the whole
workspace unrecoverable"* — in one link, not a chain through loop-introduced scaffolding. The 24ZERO-P3 build
is a correction **toward** intent, which `docs/06` §4b names as the healthy signature.

Worth noting rather than flagging: `gates/zeroize-plaintext/CONTRACT.md` §1 justifies its scope partly by
citing `SweepOrphanedScratch` as settled prior art. That is a contract leaning on another unit's mechanism
rather than on `docs/00` — and it is precisely the link that turned out to be false. Not drift; a reminder
that *"already handled elsewhere"* is a claim, not a citation.
