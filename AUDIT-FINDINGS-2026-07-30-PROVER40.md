# PROVER out-of-loop pass 40 — HEAD `aa43666`

*Delta since pass 39 (`150d7a3`): reviewer accepted 24STAGE-P3 + 24SWEEP-P2 + 24SWEEP-P1 and gated
24STAGE-P4 + 24SWEEP-P3 (`f7cf8e9`, `b082610`, `ad0e1e3`, `027c136`, `a36608f`); the builder built both
(`225d2c7`, `965bc37`, `f4bc76f`, `aa43666`).*

All measurements RUN on this box, in a `git clone` of `aa43666` at `/tmp/p40`, with the product code
**unmodified**. `ram://` census 0 before and 0 after every probe.

---

## 0. The generative move this pass, and why it changed

Pass 39 closed with a warning about its own coverage: *"both findings came from ONE generative move — 'the fix
names an axis; what is the axis after it?' A pass that only finds defects of the shape the previous pass found
is a pass running out of kinds."* The builder has since rotated that same axis a fifth time themselves
(`st_Dev`, measured and unfixed in `aa43666`), which means the move is now inside the loop and no longer needs
a prover.

So this pass asked two different questions of the same two units:

1. **What does this destruction COST?** Every gate observes *whether the artefact is gone*. Nothing observes
   what it took to get there. "Is it gone" is scale-invariant — it reads identically for a 35-byte fixture and
   a 512-terabyte artefact — so no correctness-mutation of the classification lines can reach a cost defect.
2. **How does this destruction FAIL?** Not "does it report failure honestly" (24ZERO-P2/P3 settled that) but
   *what happens when the destroying code itself dies* — and whether the composition's survivor report, the
   whole reason `core/cryptoshred` exists, survives that.

Question 1 produced §1 (HIGH). Question 2 produced the two measured call-site behaviours inside §1 that make
it a HIGH rather than an availability nit. §2 is the residual of 24SWEEP-P3, measured and graded honestly:
**the fix works** in both directions that matter, and what is left is a 1.56-second window I could put a
number on.

---

## 1. `24STAGE-P5` (HIGH) — the destruction allocates the artefact's whole apparent size, so a zero-byte file kills the appliance and the shred's own refusal never gets assembled

### Where

`services/knowledge/seal_db.go:59` — `buf := make([]byte, fi.Size())`, inside `shredFile`.

Reached from **five production call sites**, all of them now pointed at DURABLE storage of unbounded size:

| call site | artefact | trigger |
|---|---|---|
| `cmd/scd/main.go:120` | every regular file under `--provision-staging-dir` | **every boot**, unauthenticated |
| `cmd/scd/main.go:305` → `StagingHalf` | same | `/v1/operator/zeroize` |
| `cmd/scd/provision_ingest.go:74` | a **prior run's complete temp corpus** | start of **every** `POST /v1/provision/ingest` |
| `cmd/scd/provision_ingest.go:90` / `:111` | the partially-written / unpromoted corpus | ingest refusal / failed promote |
| `services/knowledge/sealed_open.go:87` | the plaintext staging corpus | sealed reopen (24PROV-P1) |

### The property claimed

`gates/zeroize-staging/CONTRACT.md` §3: `ShredStagingDir` "returns nil IF AND ONLY IF nothing carrying mission
content remains anywhere under dir", and a path it cannot destroy is "reported rather than skipped".
`core/cryptoshred`'s entire premise (`cryptoshred.go:41-55`, `ShredError.Error`): *"A partial shred that does
not say WHICH half survived is not legible."* And `cmd/scd/main.go:113-118`, verbatim, on this exact call:

> *"It is deliberately NOT `log.Fatalf`: a refusal to boot does not destroy the survivor either, and it
> converts a leak into an appliance that can never come up — **the worse version**."*

### The effect measured

`shredFile` budgets against `fi.Size()` — the artefact's **apparent** size. Peak RSS is that size, exactly:

```
artefact apparent    on disk    elapsed        peak RSS     TotalAlloc
   67,108,864 B      0.0 MB     62.9ms          74.6 MB       67.9 MB
  268,435,456 B      0.0 MB    198.7ms         266.7 MB      259.9 MB
1,073,741,824 B      0.0 MB    397.2ms       1,035.8 MB    1,027.9 MB
8,589,934,592 B      0.0 MB      2.685s       8,212.6 MB    8,195.9 MB
```

Every one of those artefacts occupies **zero bytes on disk** — a sparse file is a free lever on the
destruction's memory budget. `ShredStagingDir` returned `<nil>` for all four.

Past the allocator's reach it is not an error, it is a **panic**:

```
$ ./probe 536870912          # a 512 TB sparse corpus.db — 0 bytes on disk
artefact: apparent=562949953421312 bytes  blocks=0 (0.0 MB on disk)
panic: runtime error: makeslice: len out of range

goroutine 1 [running]:
superconductor/services/knowledge.shredFile({0xaef3e62a060, 0x56})
	/tmp/p40/services/knowledge/seal_db.go:59 +0x220
superconductor/services/knowledge.ShredStagingDir(...)
	/tmp/p40/services/knowledge/staging_shred.go:327 +0xd4
```

There is **no `recover()` anywhere in the chain** (`grep -rn 'recover()' cmd/scd services/knowledge
core/cryptoshred` → nothing), so the two call sites diverge, and both were run against the real binaries.

**(a) The boot sweep — the appliance never comes up, and the plaintext is never destroyed.**

```
$ ./scd -run-dir /tmp/p40probe/run -provision-staging-dir /tmp/p40probe/stage
panic: runtime error: makeslice: len out of range
	.../services/knowledge.shredFile(...) seal_db.go:59
	.../services/knowledge.ShredStagingDir(...) staging_shred.go:327
	main.main() /tmp/p40/cmd/scd/main.go:120

$ ls /tmp/p40probe/run/          # empty — no `address` file: it never bound a socket
$ ls -ls /tmp/p40probe/stage/
total 0
0 -rw-r--r--@ 1 dave wheel 562949953421312 Jul 30 00:33 corpus.db
```

`scd` dies at `main.go:120` **before the registry, before `/v1/status`, before it binds**. The artefact is
untouched, so the next boot repeats it — and `superd` is under launchd `KeepAlive`
(`packaging/launchagents/com.superconductor.superd.plist:22`). That is a permanent crash loop with the mission
plaintext still readable: **precisely the outcome the comment eleven lines above the call says it deliberately
avoided by refusing `log.Fatalf`.** The comment is honest about the trade-off it made and blind to the fact
that the code takes the other branch anyway.

**(b) The zeroize — the key is destroyed, the plaintext survives, and the operator is told nothing.**

`cmd/scd/main.go:293-306` orders the halves `keyHalves…, sealed.ShredHalf(), StagingHalf(dir)` — the staging
half is **last**. Measured with the product's own `cryptoshred.Shred` behind an `http.HandlerFunc`, a key-material
canary standing in for the SE/DEK halves, and the artefact arriving after boot (which is exactly what
`provision/ingest`'s promote does):

```
2026/07/30 00:34:12 http: panic serving 127.0.0.1:58438: runtime error: makeslice: len out of range

=== OPERATOR'S VIEW AT THE CONFIRM BOUNDARY ===
http error: Post "http://127.0.0.1:58437/v1/operator/zeroize": EOF

=== WHAT ACTUALLY HAPPENED ON THE BOX ===
key material   /var/folders/.../p40-keycanary       : exists=false  (the EARLIER half)
staging corpus /var/folders/.../p40zs-.../corpus.db : exists=true size=562949953421312  (the LATER half)
daemon still alive: yes (this line printed)
```

`net/http` recovers the panic per-connection, so here the daemon survives and the operator gets **`EOF`** — no
status, no body, neither `{"zeroized":true}` nor the 500 that names survivors. The mission key is gone; the
plaintext corpus is readable; and `cryptoshred`'s `ShredError`, `survivors`, `Unwrap` and the whole
"name every half that survived" apparatus **never get assembled**, because the panic unwinds past the point
where the report is built. This is a third failure mode the composition has no vocabulary for: not
"destroyed", not "survived and named", but *"the destroyer died holding the pen."*

### Why the gate and its mutants both missed it

Three independent reasons, and the third is the one that generalises:

1. **The contract specifies the EFFECT and never the COST.** `gates/zeroize-staging/CONTRACT.md` §3/§6/§7 are
   about *what must be gone* and *what must be refused*. Every fixture artefact in the unit is a short
   literal — `[]byte("sqlite pages\x00"+stgCanary+"\x00more pages")` and siblings, ~30-40 bytes, the largest
   file in any fixture. "Is it gone" is **scale-invariant**, so a fixture cannot distinguish a bounded
   destruction from an unbounded one however many times it is run.
2. **The defect is in a DIFFERENT unit from the one under review.** `make([]byte, fi.Size())` is
   `gates/zeroize-plaintext`'s `seal_db.go`, green, accepted, and untouched by this row. 24STAGE-P4's eleven
   certified mutants perturb `IsRegular`, `withinDir` and `Nlink` — the classification axis — because that is
   where the fix is. None of them can reach a line in a unit nobody was reviewing.
3. **THE INPUT DOMAIN WIDENED AND NOTHING RE-EXAMINED THE PRECONDITIONS.** `shredFile`'s size-proportional
   buffer was *sound* when its only input was `work.db` on a RAM scratch whose size the product itself chose
   (`OpenSealed(..., scratchSizeMB)`, `sealed_open.go:184`). 24STAGE-P1/P2 repointed the same helper at
   durable storage under an **operator-supplied path with no documented constraint on its contents**
   (`H-stg-1`, pass 39). The helper did not change; **its precondition silently stopped holding.** This is the
   recorded gap *"nothing re-runs a unit's mutants when its product file moves"* one level up: nothing
   re-examines a helper's **implicit preconditions** when a new caller widens its input domain, and no mutant
   can perturb a precondition that was never written down.

### Reachability / blast radius

**No adversary and no sparse file are needed for the memory spike.** `provision_ingest.go:74` shreds a prior
run's *complete ingested corpus* at the start of every ingest; `docs/00` §1 is a 64 GB box and `docs/01` §1/§69
puts a ~18-20 GB model resident on it. A 10 GB mission corpus is a 10 GB allocation plus 10 GB of
`crypto/rand` on top of that resident model, on a box whose stated premise is the memory and bandwidth budget.

**Process death needs an artefact whose apparent size exceeds available memory**, which a sparse file achieves
at zero disk cost. Who can put one under `--provision-staging-dir`: the operator (nothing constrains the path
— `H-stg-1`), anything else sharing that directory, and any local process running as the appliance user.
Sparse files are not exotic on macOS — `.sparseimage`/`.sparsebundle`, container VM disks and simulator images
are all routinely tens of GB apparent, ~0 on disk. **The boot sweep reaches every regular file under that path
unbidden on every boot**, which is what makes the crash-loop variant self-sustaining: the one artefact that
kills the process is the one the process would have had to destroy to stop killing itself.

Interaction with pass 39's still-open rows: `24STAGE-P4`'s hard-link refusal and `24INTENT-Q3`'s
"automatic every-boot destruction" both sit on this same path, and reading (b) of `24INTENT-Q3` is sharpened
again — the unattended automatic path is the one that bricks the box.

### The shape of the fix — a property, for the reviewer to gate

**The peak resource cost of the irreversible act must be bounded independently of the artefact's size, and the
act must never terminate the process.** Three sub-properties, each gateable by effect:

1. **Bounded working set.** The overwrite streams through a fixed-size buffer; peak allocation is O(1) in
   `fi.Size()`. Gateable without a huge file: shred artefacts of two very different apparent sizes and assert
   the destruction's allocation does not scale with them (`runtime.ReadMemStats` deltas, or
   `testing.AllocsPerRun`-style measurement around the call). A sparse artefact makes the large case free.
   Anti-vacuity: the shred must still *succeed* — a bound achieved by refusing large files is 24STAGE-P4's
   refusal used as an excuse, and would brick the ordinary ingest path.
2. **No panic on the irreversible path.** An artefact the destruction cannot process is a **refusal that names
   it** — the treatment obligations 4 and 5 already chose — never a `panic`. Gateable directly: the process
   survives, `ShredStagingDir` returns non-nil, the survivor is named, and `stagingPlaintextGone` reports
   `(false, err)`. Mutant: *"restore the whole-size allocation"* → RED.
3. **The composition's report survives the worst half.** `cryptoshred.Shred` must produce a `ShredError`
   naming survivors even when a half fails catastrophically — the operator must never receive `EOF` at the
   confirm boundary after the earlier halves have already destroyed the key. Whether that is a `recover()` at
   the composition boundary or the elimination of every panicking path is the builder's call; the *property*
   is that no reachable half can prevent the report from being assembled. **This is the sub-property with the
   longest reach** — it is not about buffer sizing at all, and it currently holds for zero of the four halves.

The gate must use the **apparent** size (sparse), not a real large file, or the unit becomes a disk hog and a
slow test. And note that sub-property 1 alone does not close (b): a bounded buffer stops the panic from *this*
line, and 3 is what stops the next panicking line from eating the report.

---

## 2. `24SWEEP-P4` (MED) — 24SWEEP-P3's liveness observation is a held descriptor, and every provisioning spends 1.56 s with no descriptor held

**24SWEEP-P3 is measured EFFECTIVE. This is its residual, not a reopening**, and I ran the two probes that
could have shown it ineffective before I ran the one that shows the gap.

### Where

`services/knowledge/scratch_sweep_darwin.go:243` — `exec.Command("hdiutil", "detach", img.dev)`, the
release-verb-as-liveness-observation.

### The property claimed

The file's own block comment: *"SO LIVENESS IS OBSERVED, AND THE RELEASE VERB IS THE OBSERVATION … the gentle
detach releases exactly the devices nothing is using and refuses exactly the ones something is."*

### The effect measured

Three states, real RAM disks created exactly as `newRAMScratch` does (`hdiutil attach -nomount ram://`, then
`diskutil erasevolume HFS+ "sc-<id>-<4 random bytes>"`), each swept with the product's own
`knowledge.SweepOrphanedScratch()`:

```
STATE 1 — live mission, the product's Store OPEN on the scratch
  BEFORE: /dev/disk10 attached=true  /Volumes/sc-p40live-bf0c39e0 present=true (store open, query run)
  sweep detached=[]
  sweep errs: sweep DECLINED to release /Volumes/sc-p40live-bf0c39e0: something is using it, so it is NOT
              an orphan of a crashed predecessor and it was left attached…
  AFTER:  /dev/disk10 attached=true   mount present=true
  VERDICT: LEFT ALONE  ← the fix works. This is pass 39's finding, CLOSED.

STATE 3 — a REAL orphan: holder SIGKILLed, aged ~2 min, .fseventsd on the volume, live sqlite WAL
  canary off the orphan: MISSION PLAINTEXT P40-ORPHAN-CANARY
  -rw-------  canary 35 B   -rw-r--r--  work.db 4096 B   work.db-wal 90672 B   work.db-shm 32768 B
  detached=[/Volumes/sc-p40orph-d7de409c]
  AFTER: ram:// images still attached: 0
  VERDICT: RELEASED  ← the fix does NOT resurrect 24SWEEP-P2's accumulation.

STATE 2 — mission scratch mounted and sc-named, but NO descriptor open on it right now
  BEFORE: /dev/disk10 attached=true  /Volumes/sc-p40window-e6169293 present=true (no open fd)
  sweep detached=[/Volumes/sc-p40window-e6169293]
  AFTER:  /dev/disk10 attached=false  mount present=false
  VERDICT: RELEASED (destroyed)  ← a live mission's scratch, taken out from under it.
```

STATE 2 is a real product state, twice over — `sealed_open.go:206→231` (`newRAMScratch` returns a mounted,
`sc-`-named volume; `OpenSealedDB` opens `work.db` some time later) and `SealedStore.Close()` (`Store.Close()`
drops the sqlite descriptor before `Seal()` opens the working file). **How wide is it?** Measured three times,
faithful to the real sequence:

```
volume visible under its sc- name at   t+279ms / t+274ms / t+278ms
diskutil erasevolume returned at       t+1.844s / t+1.838s / t+1.849s
first descriptor open on the volume    t+1.844s / t+1.838s / t+1.849s

WINDOW (sc-named + mounted + no descriptor held):  1.564s / 1.564s / 1.571s
  of which BEFORE erasevolume even returns:        1.564s / 1.564s / 1.570s
```

**~1.56 seconds on every single provisioning, and 99.98 % of it elapses before `erasevolume` returns to the
caller.** This is not a tight race to be lost occasionally: the volume is `sc-`-named and mounted for a second
and a half while the calling Go code has not yet been handed control and *cannot* open anything on it. No
amount of care in `sealed_open.go` shortens it — which is the important part for the fix's shape.

### Why the gate and its mutants missed it

`G-L23v` constructs its live subject **by holding a descriptor** — that is how a test makes a volume busy, and
it is the only way to make one busy on purpose. So the fixture varies *whether a descriptor is held* while the
property in question is *whether a mission is alive*, and the two coincide in every fixture that can be
written cheaply. `G-L23u` varies the volume NAME (pass 39's diagnosis). Nothing varies **liveness while
holding descriptor-state constant at zero**, because "a live mission that currently holds no descriptor" is a
state you can only produce by reproducing the provisioning sequence and catching it mid-flight. The
`detachBusyExit` constant and `detachRefusedAsBusy` are honest and correct; they answer a question one step
away from the one asked.

The recurring shape, one rotation on: `sc-` prefix was a **name** standing in for a lifetime (pass 39). A held
descriptor is a **momentary I/O state** standing in for a lifetime. Both are cheap observables that correlate
with liveness and are not it. The comment in the file anticipates half of this — it rejects a separate holder
check because *"a check followed by a destruction has a window in which a mission can open the scratch"* —
without noticing that folding the check into the verb removes the window between check and destruction while
leaving the window in which **there is nothing to check**.

### Reachability / blast radius

Unchanged from pass 39, and inherited wholesale: the cross-process overlap manufactured by the supervisor's
own recovery path — `superd` under launchd `KeepAlive`, spawning `scd` with no `Setpgid`
(`cmd/superd/main.go:330`), `scd` never watching its parent — so a SIGKILLed `superd` leaves a live `scd` and
launchd starts a second one whose boot sweep (`main.go:139`) runs over the first one's devices. What changed is
the *size of the target*: pass 39's window was the whole mission; this one is 1.56 s per provisioning. Effect
if hit is identical to pass 39's measurement — `input/output error` on the live handle, or silent staleness if
it lands before a `Seal()`.

Severity MED, and deliberately not higher: the mission-lifetime case (STATE 1) is closed, the orphan case
(STATE 3) is clean, the reach needs the same unfixed supervisor overlap, and the window is bounded.

### The shape of the fix — a property, for the reviewer to gate

Pass 39 named two candidate observables and the builder took the holder-check one. The measurement above says
the *other* one is what closes this: **"no other appliance process is alive" must be ESTABLISHED before the
sweep runs, not inferred from any per-device observation** — a single-instance interlock the sweep is
downstream of (the `sweepError` text already tells operators that a busy device means "another appliance
process may be alive", which is that signal arriving one step too late to act on). A per-device observation
cannot close it, because during those 1.56 s there is genuinely nothing on the device to observe.

Gateable by effect, and the fixture must **hold descriptor-state at zero while varying liveness** — the exact
inverse of `G-L23v`: with a second appliance instance holding the interlock and a scratch mounted, `sc-`-named
and with *no descriptor open on it*, the sweep must LEAVE IT ATTACHED and name it, while a genuine orphan
beside it (no interlock holder) is still released by the same call — anti-vacuity, so it cannot pass by
sweeping nothing. Mutant: *"drop the interlock and fall back to the detach's exit status"* → RED. Note this
also gives `docs/00`'s one-workspace invariant its first actual enforcement rather than its first *signal*.

---

## 3. Cleared — RUN, and recorded so the next prover does not re-run them blind

- **`hdiutil detach` without `-force` releases a REAL aged orphan.** My hypothesis going in was that macOS
  volume holders would accumulate on a long-mounted volume and block the gentle detach, resurrecting
  24SWEEP-P2's 375-device ratchet with the plaintext recoverable. **Wrong.** A scratch whose holder was
  SIGKILLed, aged ~2 minutes, carrying `.fseventsd` (written by the OS daemon, not by us), a live
  `work.db-wal` of 90,672 bytes and a readable mission canary, was released cleanly; census returned to 0.
  `fseventsd` is not a dissenter to this unmount. **The 24SWEEP-P3 fix does not trade orphan-release away.**
- **STATE 1: the fix's headline case holds** — a live mission with the product's `Store` open is declined,
  left attached, left mounted, and named with the right one of the two messages.
- **The `sweepError` message split works as designed**: the in-use decline produced the "another appliance
  process may be alive" text, not the "prior mission's plaintext is recoverable" text.
- **`just gates` = 50 ok / 1 FAIL** at `aa43666`, the single FAIL being `gates/antipattern` — the intended
  committed-RED A03 ledger. The builder's claimed green is **CONFIRMED by execution**, including
  `gates/zeroize-staging` (15.1s) and `gates/L2.3` (in the ok set).
- **A03 = 14 exported symbols, unchanged** and matching the ledger: `grounding.Validate`,
  `grounding.CanCiteAs`, `prompts.Names`, `agent.NewTool`, `guard.Unspotlight`,
  `MakeOrphanScratchForTest`, `plugin.Load`, `plugin.NewManifest`, and the 6-symbol
  `services/seal` ephemeral family. No drift.
- **`ram://` census 0 before and after every probe** (checked 4×). No device leaked by this pass.

**Named and NOT run** (the visible edge of this pass's coverage):

- **Does the overwrite overwrite?** `shredFile` writes random bytes over the file in place and `Sync`s. On a
  copy-on-write filesystem that may land on *new* blocks, leaving the plaintext blocks intact on the medium;
  on flash, TRIM and wear-levelling make in-place overwrite unobservable from userspace anyway. `docs/00` §3
  is explicit that the real control is destroying the key (*"Destroying the key destroys the data —
  mathematically, not physically. On flash, nothing else works"*) — but the staging corpus is **plaintext with
  no key over it**, so for the fourth half the overwrite IS the whole mechanism. Testable unprivileged with
  `fcntl(F_LOG2PHYS_EXT)` before and after the overwrite. **Not run this pass.**
- **The scan-then-destroy TOCTOU in `ShredStagingDir`** — inherited un-run from pass 39, and now with a second
  edge: `containmentRefusal` reads `Nlink` at scan time and `shredFile` overwrites later, so a link created in
  between defeats the 24STAGE-P4 bound. LOW reach (needs a racing writer with access to the staging dir).
- **The `st_Dev` / filesystem axis** — measured by the builder in `aa43666`, unfixed, reviewer's to gate. Not
  re-measured here; no point duplicating a live in-loop measurement.
- **`core/dekblob/dekblob.go:245`'s temp + `os.Link`** leaves an `Nlink==2` window in the blob directory. Not
  probed; different unit, and the blob is not under the staging root.

---

## 4. §3 tripwires

| tripwire | this pass | how |
|---|---|---|
| **The seal fails closed** | **HOLDS** | `gates/L2.3` green by execution (`-count=1`), incl. `G-L23h`'s no-unsealed-fallback |
| **The sandbox denies network** | **HOLDS** | `gates/L1.2` green by execution on this host |
| **The record is append-only** | **HOLDS** | `gates/L2.2` green by execution |
| **No unauthenticated file read on the loopback API** | **HOLDS** | `gates/wire` + `gates/STORE` green (24SEC-1 traversal template) |
| **Provenance never launders** | **UNREACHABLE-BY-PROVER** | see below |

**Provenance never launders — unreachable for a 16th consecutive pass.** Last genuinely proven **pass 24,
`e344b5d`**. Re-confirmed mechanically this pass: `gates/L1.3/g13_live_serving_test.go` and
`gates/L1.3/g13e_engine_effect_test.go` both carry `//go:build livegate`, so neither is in the deterministic
suite, and `just gates`' green says nothing about either. Per §3 this staleness is itself the finding, and it
is sharper than a build tag: **`api/grounding/provenance.go:65 CanCiteAs` — the function that decides whether
a tier may be cited — is on the A03 ledger, i.e. declared with no production caller.** So the tier-launder
tripwire is guarded by a live-only observer over an enforcement function nothing in production calls. Already
standing as `24SBOX-P2`-adjacent and `24INTENT-P1`; recorded again rather than re-rowed, because the fact has
not changed and a new row would only dilute the count.

**Sandbox contains READS: still FALSIFIED** — `24SBOX-P1`, HIGH, now **OPEN eight rounds**. Unchanged.

**Re-measured in passing, not a new row:** the orphan's `work.db` and `work.db-shm` were `-rw-r--r--` (0644) —
the standing `24SCRATCH-P1` (MED, OPEN) observed again on a real scratch at this HEAD.

**Pass 38's three falsifications of "one zeroize renders the whole workspace unrecoverable" remain CLOSED.**
Pass 39's falsification in the *other* direction (24STAGE-P4: the zeroize destroys more than the workspace) is
built and awaiting the reviewer's mutant pass. §1 above is a **third** direction: the zeroize cannot complete
*and cannot report that it did not*.

---

## 5. §4b intent pass — light, not full

Run in full at pass 39 (`docs/00` re-read from the file first, no self-drift, one drift candidate surfaced as
`24INTENT-Q3`). This pass I re-read `docs/00` §3 **from the file** again because both findings turn on it, and
record two things:

- **No self-drift.** My working summary matched the file on the crypto-shred clause, *"one zeroize renders the
  whole workspace unrecoverable"*, the passive-capture-response decision, and the *"No automatic trigger — the
  only wipe is operator-initiated"* clause that pass 39 surfaced.
- **§1 sharpens `24INTENT-Q3` rather than adding a new question.** Reading (b) of that row — that the clause is
  a hard rule about what may destroy bytes without an operator — now has a second cost attached: the automatic
  every-boot path is not only the one that reaches *outside* the bound (24STAGE-P4), it is the one that
  **bricks the appliance** and leaves the plaintext (§1a). No new OPERATOR row; `24INTENT-Q3` should be read
  with §1 beside it.

No drift candidate found in 24STAGE-P4 or 24SWEEP-P3 themselves: both trace directly to `docs/00` §3's
crypto-shred clause and the one-workspace invariant, without passing through a loop-introduced link.

---

## 6. Probe classes run this pass

**New:**

- **Resource-boundedness of an irreversible act** — peak RSS / `TotalAlloc` as a function of the artefact's
  *apparent* size, with a sparse file as a zero-disk-cost lever on the destruction's memory budget.
- **Failure-mode class of the destroyer's own death** — panic vs returned error; whether the composition's
  survivor report survives the crash; and the observation that `net/http`'s per-connection `recover` makes
  **two call sites of one function behave differently** (process death at `main()`, silent `EOF` in a handler).
- **Input-domain widening audit** — when a new caller repoints an existing helper at a new input domain,
  re-derive the helper's *implicit preconditions*. Generalises the recorded gap "nothing re-runs a unit's
  mutants when its product file moves" from mutants to preconditions.
- **Window-width measurement on a liveness proxy** — timing the state the proxy cannot see, and locating
  which part of the window the calling code has no control over (here: 99.98 % of it).
- **OS-holder accumulation on an aged orphan** — `fseventsd`/Spotlight as a possible dissenter to a gentle
  unmount. NEGATIVE result, cleared.

**Repeated:** end-to-end effect at the importable layer via the product's own exported entry points
(`ShredStagingDir`, `StagingHalf`, `SweepOrphanedScratch`, `knowledge.Open`); the real `scd` binary booted
against a planted artefact; product-faithful reproduction of an unexported helper (`newRAMScratch`); real RAM
disks on this box with a census before and after; two-unit seam probing (`cmd/scd` ↔ `services/knowledge`,
`seal_db.go` ↔ `staging_shred.go`); `docs/00` clause comparison; whole-suite + A03 re-measurement; six
negative probes.

**Coverage note, honestly.** Both findings came from the two cost/failure questions in §0, which is a
deliberate change of kind from passes 38–39's containment-axis rotation — but they are still *two* questions,
and §1's three sub-properties are all the same generative move applied to one function. The un-run
"does the overwrite overwrite?" probe is the visible edge, and it is the one I would run first next pass,
because it is the only listed probe that could falsify the fourth half's *mechanism* rather than its cost.
