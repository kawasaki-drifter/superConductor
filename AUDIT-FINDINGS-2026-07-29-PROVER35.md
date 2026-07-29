# PROVER pass 35 — out-of-loop falsification at `65902bb`

**Date** 2026-07-29 · **HEAD audited** `65902bb` · **Previous prover pass** 34 (`347a97f`) · **Delta** 13
commits = the whole 24SEAL-P5/24PROV-P4 acceptance round (reviewer `14a44a8`…`124b12c`) plus the builder's
24ZERO-P2 + 24PROV-P5 round (`ae3562f`…`65902bb`).

**Toolchain** Go 1.26.4 darwin/arm64 · just 1.55.1 · macOS 26.5.1 · real Secure Enclave · `hdiutil`/`diskutil`
· `sandbox-exec` + `/usr/bin/python3` · no passwordless sudo, single local account.

**Method** Every verdict below was RUN, in a throwaway `git clone` at `/tmp/pv35`, torn down at the end of the
pass (`rm -rf`; `/Volumes/sc-*` confirmed empty afterwards). The live tree was never mutated — it carries only
this file and three appended `OPEN-FINDINGS.md` rows.

---

## §0 State of the loop at HEAD

`just gates` — **47 gate dirs `ok`, 2 `FAIL`**, both expected/declared:

- `gates/antipattern` — the A03 governance-precedes-consumer ledger, **14 entries** (unchanged; the declared
  RED, `[[a03-red-is-expected-ledger]]`).
- `gates/L2.3` — `TestG_L23k_RoundObservesTheShippedSealFamily`: *"the shipping scd binary links these seal
  functions, and NO tripwire line names them: `PersistentKeyPresent`"*. This is the builder's honestly-declared
  **BLOCKED** item, handed back to the reviewer. Not a finding; the loop working as designed.

**Useful measurement for whoever unblocks G-L23k.** The builder reported it could only establish
`PersistentKeyPresent` returns `(false, <nil>)` unbundled and therefore could not write a non-vacuous `obs`
line. I measured the **positive** case too, unbundled, no entitlement, no bundle, no ACL prompt, ~0.01 s:

```
--- STEP 0: nothing planted yet
  PersistentKeyPresent  = (false, <nil>)          product find OSStatus = -25300
--- STEP 1: plant a P-256 key under the product's own tag+group
  product find OSStatus = 0  (the product CAN see it)
  PersistentKeyPresent  = (true, <nil>)           ==> cryptoshred Gone() would report gone=false
--- STEP 2: seal.DeletePersistentKey, then observe
  DeletePersistentKey   = <nil>                   product find OSStatus = -25300
  PersistentKeyPresent  = (false, <nil>)
```

So the function is **fully observable off the bundle in both directions** — plant→`true`, delete→`false`. The
honest tripwire line is an `obs`, not an `UNREACHABLE`, and a non-vacuous one is available: plant, assert
`true`, delete, assert `false`.

---

## §1 CLEARED — probes that failed to escape

Recorded so the next prover does not re-run them blind.

- **C1 — `seal.PersistentKeyPresent` is a real, independent observation.** The new `Gone` half of the SE key
  was the obvious place for 24ZERO-P2's fix to be hollow: an existence query that answers "absent" when it
  actually means "I could not look" would make the shred report clean over a surviving key. It does not.
  `l23_persist_present`'s query dictionary is byte-for-byte `l23_persist_delete`'s (class/tag/keytype/group),
  `SecItemCopyMatching(q, NULL)` with no return-type key works as an existence check on this OS, and the
  status mapping is `0`→present, `-25300`→absent, **everything else**→`(false, err)`. Measured above. **Not a
  finding.**
- **C2 — the query asymmetry hypothesis.** `present` vs `find` vs `delete` do not disagree about what is under
  a tag: measured `find=0` and `present=true` on the same planted key, `find=-25300` and `present=false` after
  delete. **Not a finding.**
- **C3 — `ReopenCorpus` × emergency `Scrub` (the 24PROV-P3 × 24ZERO-P2 seam).** If `bindStore` were not
  re-called after an online corpus swap, `Scrub` would shred the new working file while its sqlite connection
  was still open, and the eventual close would flush cached plaintext pages back over the shred — the exact
  hazard `seal_db.go:61-64` documents. It **is** re-called (`sealed_open.go:113-116`:
  `retargetWork` → `bindStore(st.Close)` → publish → `shredDBFiles(oldWork)`). **Not a finding.**
- **C4 — the wrapped-blob `Gone` via symlink.** `os.Remove` unlinks a symlink and `os.Lstat` then reports
  absence, so a blob symlinked elsewhere survives a "clean" shred. It is harmless: the SE key it is wrapped to
  is destroyed in the same composition, which is the code's own "a shredded mission with litter". **Not a
  finding.**
- **C5 — the operator-facing client.** I looked for a CLI verb / `run.sh` verb / UI that could print
  "destroyed" independently of the new 500. **There is no in-tree consumer of `/v1/operator/zeroize` at all**
  — the HTTP status and body are the whole confirm boundary today. Nothing to falsify yet; worth re-probing
  the moment a client lands.

---

## §2 FINDING — 24ZERO-P3 (HIGH): the crypto-shred's THIRD half is still attempt-only

### Where

| file:line | what |
|---|---|
| `cmd/scd/main.go:216-217` | the new comment: *"`sealed.Zeroize` runs first because it is the plaintext scrub and **it cannot fail**"* |
| `cmd/scd/main.go:225-231` | `shredEffect`: `sealed.Zeroize()` — result not taken, because there is none |
| `services/knowledge/sealed_open.go:208-214` | `func (s *SealedStore) Zeroize()` — **returns nothing** |
| `services/knowledge/seal_db.go:124-129` | `func (s *SealedDB) Scrub()` — **returns nothing**; `_ = s.closeDB()` |
| `services/knowledge/seal_db.go:17-30` | `shredFile` — `OpenFile` error → falls back to `os.Remove`, whose error is **also** discarded; `WriteAt`, `Sync`, `Close` all discarded |
| `services/knowledge/ramscratch_darwin.go:39` | `cleanup = func() { _ = exec.Command("hdiutil","detach","-force",node).Run() }` — the detach's error discarded |

### The property claimed

24ZERO-P2's fix, in its own words (`core/cryptoshred/cryptoshred.go:1-3`): *"composes the ONE irreversible act
out of its halves and **reports what it OBSERVED, never what it attempted**. An operator standing at the
confirm boundary is entitled to an observed absence, not an issued command."* And `docs/00` §3: destroying the
key destroys the data.

### The effect measured

**(a) The plaintext shred silently no-ops.** `knowledge.ShredCorpusFile` — the exported form of
`shredDBFiles`, used on the sealed online-reopen path to destroy the staging plaintext corpus **on durable
storage** — over a file that is not writable in a directory that is not unlinkable:

```
=== CONTROL: a normal writable scratch
  [control main] file exists=false      [control wal ] file exists=false
=== PROBE: the scratch is not unlinkable and the file is not writable
  ShredCorpusFile returned: (void — there is no return value to check)
  [probe main] file exists=true   contents = "MISSION-PLAINTEXT-CANARY-pv35-do-not-survive-zeroize"
  [probe wal ] file exists=true   contents = "MISSION-PLAINTEXT-CANARY-pv35-do-not-survive-zeroize-WAL"
```

**(b) The same, on a REAL mission's RAM-backed scratch**, through `SealedStore`/`SealedDB` (canary inserted
into the working DB first, so these are the mission's own bytes):

```
SealedDB.Scrub() returned: (void)
MEASURED: after Scrub() the mission plaintext is STILL on the mounted scratch:
  /Volumes/sc-pv35-90a113cf/work.db (61440 bytes, canary present)
```

**(c) End-to-end — what the operator is told.** The exact `shredEffect` composition from `main.go:225-231`,
with **both** `cryptoshred` halves succeeding (SE key destroyed and observed gone, blob destroyed and observed
gone):

```
shredEffect() = <nil>   -> handleOperatorZeroize writes: 200 {"zeroized":true}
MEASURED: operator was told {"zeroized":true}, and the mission plaintext is readable at
  /Volumes/sc-pv35-8debf671/work.db (61440 bytes)
```

*Honest scoping of (c):* the **scrub** failure is REAL (mode-induced, no product code was modified). The
**detach** failure was INJECTED (`s.scratchStop` replaced with a no-op) so the volume stayed mounted long
enough to read. That injection models a condition the project already knows happens and already discards:
`ramscratch_darwin.go:39` throws the detach error away, and `SweepOrphanedScratch` exists precisely to
*"force-detach every RAM-backed working-DB volume left over from a prior mission"*, with `OpenSealed`'s own
comment conceding *"a persistently-stuck orphan"*. Both halves of the plaintext teardown are unobserved; I
measured one for real and modelled the other.

### Why the gate and its mutant both missed it

**`core/cryptoshred` can only be as complete as the halves it is GIVEN.** `gates/zeroize-shred/CONTRACT.md`
§3's caller obligation enumerates **two** halves — the SE wrapping key and the wrapped-DEK blob — and
`G-SHRED-a..g` drive the composition with fixtures. The third destructible thing on the irreversible path, the
one `docs/00` §3 is actually about, was never enumerated, so no gate can observe its absence: the gate is
complete with respect to its contract and the contract is short by one half.

Structurally (`docs/06` §0) it is a **shape mismatch**, not an oversight. The discipline the fix installed is
*"its error is never discarded"* — a rule about **error values**. `SealedStore.Zeroize`, `SealedDB.Scrub`,
`shredDBFiles` and `shredFile` return **`void`**. A function with no error to discard cannot be caught by a
rule about discarded errors, and `main.go`'s new comment resolves the resulting silence in the optimistic
direction — *"it cannot fail"* — which is exactly the class of assertion 24ZERO-P2 exists to stop accepting.
A04 cannot see it either (Go-level, and there is no `|| true` to match).

### Reachability / blast radius

- **SE-custody mode (the shipping default, `docs/00` §6):** a failed plaintext scrub is invisible; the verdict
  is decided entirely by the two key halves. `200 {"zeroized":true}` over surviving plaintext.
- **PBKDF2 mode is worse:** `keyShred` is nil, so `shredEffect` returns `nil` **unconditionally** and the
  entire zeroize verdict rests on the one unobserved thing in the composition.
- The exposure window closes if the RAM disk detaches — but the detach is the other unobserved half, and the
  project ships a sweeper for the case where it does not.
- `ShredCorpusFile`'s callers destroy staging plaintext on **durable** storage, where there is no RAM-disk
  backstop at all.

### The shape of the fix (a property, for the reviewer to gate — not code)

1. **The working plaintext is a THIRD `cryptoshred.Half`.** `Destroy` = the scrub; `Gone` = an INDEPENDENT
   observation that no plaintext remains at the working path — main file **and** `-wal`, `-shm`, `-journal` —
   and that the scratch volume is no longer mounted. `Name` = "working plaintext", so a partial shred says
   which half survived.
2. **`SealedStore.Zeroize` must return an error**, and `SealedDB.Scrub` must be able to say it failed. A
   destroy step on the irreversible path may not have a `void` signature — a signature with nowhere to put a
   failure is an unobservable claim, whatever the comment says.
3. **The detach is not best-effort on this path.** `scratchStop`'s failure must reach the same refusal;
   "the volume is still mounted" is "the plaintext is still there".
4. **Delete the "it cannot fail" comment** — or make it true by observation. It is currently the load-bearing
   justification for the one unchecked step in the one irreversible act.
5. **Gateable property:** with the working scratch made non-scrubbable, `/v1/operator/zeroize` under a VALID
   grant must answer 500 naming `working plaintext` among the survivors — never `{"zeroized":true}`. This is
   drivable today, because `cryptoshred.Half` already makes the failing sub-operation an argument.

---

## §3 FINDING — 24SCRATCH-P1 (MED): on a FIRST provision the mission's working plaintext and its WAL are world-readable

### Where

`services/knowledge/ramscratch_darwin.go:20-41` (the `diskutil erasevolume HFS+` volume) ×
`services/knowledge/seal_db.go:82` (`os.WriteFile(workPath, pt, 0o600)` — present only on the **reopen** arm)
× `services/knowledge/seal_db.go:85-87` (the **first-provision** arm: no file is created here at all) ×
`services/knowledge/store.go:67` (sqlite creates `work.db` + `-wal` + `-shm` under the process umask).

### The property claimed

`sealed_open.go:5`: the DEK *"decrypts it into a RAM-BACKED working DB that never touches durable storage"*.
`services/seal/sealedstore.go:1-4`: *"plaintext exists only in memory while the DEK is live."* The L2.3 canary
scan proves the **content** property. Nothing states, or checks, **who may read it**.

### The effect measured

One process, one mission, sealed then reopened:

```
[FIRST-PROVISION] volume /Volumes/sc-pv35perm-495d6b08 mode=drwxrwxr-x
[FIRST-PROVISION]   work.db       mode=-rw-r--r--  world-readable=true
[FIRST-PROVISION]   work.db-shm   mode=-rw-r--r--  world-readable=true
[FIRST-PROVISION]   work.db-wal   mode=-rw-r--r--  world-readable=true
[FIRST-PROVISION]   work.db-wal contains the canary: true (103032 bytes)
[REOPEN] carried rows = 1 (the real mission content)
[REOPEN] volume /Volumes/sc-pv35perm2-28e27b90 mode=drwxrwxr-x
[REOPEN]   work.db  work.db-shm  work.db-wal   all mode=-rw-------  world-readable=false
[REOPEN]   work.db contains the canary: true

mount: /dev/disk326 on /Volumes/sc-pv35-5c139719 (hfs, local, nodev, nosuid, noowners, mounted by dave)
```

Two measured facts:

1. **The two provisioning paths disagree.** The reopen arm decrypts with `os.WriteFile(..., 0o600)` and sqlite
   inherits that mode onto the sidecars — safe **by accident**. The first-provision arm creates nothing, so
   sqlite makes `work.db` and its sidecars at `0644`. The mission's plaintext (103032 bytes of WAL, canary
   present) is readable by every local account for the whole life of a first-provisioned mission.
2. **The volume is mounted `noowners`.** On such a volume macOS ignores stored ownership, so the `0600` that
   protects the reopen path is not load-bearing either — the protection there is incidental twice over.

*Honest limit:* fact 1 is fully MEASURED and dispositive on its own — `-rw-r--r--` needs no further argument.
Fact 2's consequence ("therefore even 0600 does not confine") is documented macOS `MNT_IGNORE_OWNERSHIP`
behaviour that I could **not execute**: this host has a single local account and no passwordless sudo, so I
could not read the file as a second UID. Marked **reasoned, not executed**.

### Why the gate and its mutant both missed it

L2.3's canary scan asks *"is there plaintext anywhere on the volume"* — a **content** question, answered by
searching bytes. Access control is a **mode** question and no gate asks it. Worse, the branch that is safe is
the branch the gates take most: any gate that provisions and then reopens (`provision-reopen`, the L2.3
family) exercises the `0600` arm, so the exposed path is the least-observed one. This is the
proxy-vs-effect gap `PROMPT-PROVE` §1.2 names: "no plaintext at rest" was observed as a content property and
silently taken to mean "the plaintext is confined".

### Reachability / blast radius

Any local process on the appliance during a first-provisioned mission — including, per §4 below, the compute
sandbox. The window is the whole mission, not a moment. It is not reachable remotely and requires local code
execution, which is why this is MED and not HIGH.

### The shape of the fix (a property)

The scratch volume and **every file the product creates on it** carry an explicit, asserted mode; the
first-provision and reopen paths must not be able to disagree. The gateable property: on **both** provisioning
paths, `work.db` and each of `-wal`/`-shm`/`-journal` are group-and-other unreadable, and the volume is
mounted such that ownership is enforced (or the confinement is stated as not resting on file modes at all, and
something else does the confining).

---

## §4 FINDING — 24SBOX-P1 (HIGH): the compute sandbox denies write and network and allows reading the entire filesystem, including the live decrypted mission store

### Where

`services/sandbox/sandbox.go:222-224` —

```go
// READ is broadly allowed — corpus/store read plus the system libs the interpreter needs to boot.
// Read is not the threat model; WRITE and NETWORK are.
b.WriteString("(allow file-read*)\n")
```

× `services/sandbox/sandbox.go:58-59` (*"corpusDir is mounted READ-ONLY (analysis may read the store, never
write it)"*) × `cmd/scd/compute.go:222-233` — the `corpusDir` the product actually passes is
`os.MkdirTemp("", "scd-compute-corpus-")`, **an empty directory**.

### The property claimed

`docs/01` §8 / `sandbox.go:1-8`: *"the single largest attack surface on the platform … Containment is by
ENFORCEMENT, not by absence."* The Runner's contract says the job gets a read-only corpus and a writable
scratch. The profile's own comment justifies the blanket read by *"corpus/store read"* — a need the product
does not have, because the corpus dir it is handed is empty.

### The effect measured

Real `sandbox-exec`, real profile, real `/usr/bin/python3`, on this box. Files placed **outside** both
`corpusDir` and `scratchDir`:

```
outcome: ok
READ OK   mission key material   -> b'PV35-MISSION-KEY-MATERIAL-0123456789abcdef'
READ OK   scd api token          -> b'PV35-SCD-API-TOKEN-deadbeef'
READ OK   /etc/passwd            -> b'##\n# User Database\n...'
HOME listing sample: ['.CFUserTextEncoding', '.DS_Store', '.Trash', '.aws', '.bashrc', '.cache']
NETWORK  DENIED   -> PermissionError
WRITE outside scratch DENIED -> PermissionError
```

Containment holds exactly where it is claimed and nowhere else. Every byte above came back in
`Result.Stdout`, which is returned to the operator as the `computed` answer.

**The seam probe** — L1.2 (owns containment) × L2.3 (owns the plaintext), a join neither unit owns. With a
real mission open on its RAM scratch, the sandboxed job was given the product's own arguments (empty
`corpusDir`, temp `scratchDir`):

```
live mission scratch: /Volumes/sc-pv35seam-b05c370e
outcome=ok
mission scratch files the sandboxed job can see:
  ['/Volumes/sc-pv35seam-b05c370e/work.db', '...-shm', '...-wal']
READ OK  .../work.db      4096 bytes    canary_present=False
READ OK  .../work.db-shm  32768 bytes   canary_present=False
READ OK  .../work.db-wal  103032 bytes  canary_present=True
```

**Model-generated code read the decrypted live mission store off the RAM scratch** — bypassing retrieval,
screening, output redaction, grounding and citation entirely, and returning it as `computed` output.

### Why the gate and its mutant both missed it

`gates/L1.2` gates what the profile *says it enforces*: network denial, out-of-scratch write denial, kill
latency, RSS. All four hold — I re-confirmed two of them in the same run. The blanket read is not a bug in the
sandbox's own terms; it is a **stated design decision** whose stated justification ("corpus/store read") is
false about the product it ships in. No gate covers the join with L2.3 because the mission scratch is L2.3's
object and containment is L1.2's, and `PROMPT-PROVE` §1.3 is exactly right about this: the join between two
units is owned by neither and gated by neither.

### Reachability / blast radius

Every compute answer. The code is **model-written**, and the 24INJ saga already established that hostile
corpus content steers the model — so the adversary is an ingested document, not a local attacker. What becomes
reachable: the operator's `-mission-key-file` key material (the one thing that makes zeroize meaningful in
PBKDF2 mode, per `main.go:228`), the `scd` API token, `$HOME`, and the live decrypted corpus. Exfiltration off
the box is blocked by the network denial, but the read lands in the operator-facing answer, and from there in
whatever the answer is copied into — including the sealed record.

### The shape of the fix (a property)

Read is scoped the way write already is: the interpreter's system paths, `corpusDir`, `scratchDir`, and
nothing else — the profile already builds an allow-list for `file-write*` and the same construction serves.
The gateable property, **by enforcement and not by profile-text inspection** (`PROMPT-PROVE` §3): a job that
opens a path outside the allowed set is `Denied`, with a **mounted mission scratch** as the named probe target,
alongside the existing network and write probes. Secondary: the comment at `sandbox.go:222` justifies the
allowance by a corpus read the product never performs — whichever way the fix goes, that sentence and
`cmd/scd/compute.go:222-233` should stop disagreeing.

---

## §5 Tripwires (`PROMPT-PROVE` §3)

| tripwire | verdict this pass | how |
|---|---|---|
| **The seal fails closed** | **HOLDS** | EXECUTED. One bit flipped in the 57372-byte sealed file → reopen refuses: `cannot decrypt sealed store (wrong or destroyed key): cipher: message authentication failed`, store `nil`. No degradation to open. |
| **The sandbox denies network** | **HOLDS** | EXECUTED, by enforcement on real hardware, not profile-text: `socket.create_connection(("1.1.1.1",53))` → `PermissionError` inside the real Seatbelt profile. Write-outside-scratch also `PermissionError`. (See §4 for what it does **not** deny.) |
| **Provenance never launders** | **HOLDS, via the suite** | `gates/L3/l31…l35`, `gates/L4/l41,l42`, `gates/SPINE/s2…s6` all `ok` in my `just gates` run. Not independently probed this pass — stated as suite-executed, not prover-executed. |
| **The record is append-only** | **HOLDS** | EXECUTED, with a REAL row present (an empty `record` makes the probe vacuous — the triggers are `BEFORE UPDATE/DELETE`, so they never fire on zero rows). With one appended envelope: `DELETE FROM record`, `DELETE … WHERE seq=1`, `UPDATE record SET kind='forged'` → all `constraint failed: record is append-only (docs/02 L2.2) (1811)`; row count 1 → 1. |
| **No unauthenticated file read on the loopback API** | **HOLDS, via the suite** | `gates/wire` and `gates/L5` `ok`. Not independently probed this pass. |

**Staleness note.** Nothing is marked unreachable-by-prover this pass — a change from recent passes, because
the persistent-SE surface turned out to be drivable unbundled (§0). Two tripwires (provenance, loopback) were
confirmed only by the loop's own gates rather than by an outside probe; if that repeats for several passes it
should be read as prover coverage thinning, not as those properties being especially safe.

---

## §6 Probe classes run this pass

Logged per `PROMPT-PROVE` §2, so a future drop in yield is visible rather than silent.

1. **Fix-falsification on my own prior finding** — re-attack 24ZERO-P2's remedy at its new observation half
   (§0, C1, C2).
2. **Keychain plant-and-observe** — adversary writes a key under the product's own tag+group; ask the
   product's query what it sees (C1, C2, §0).
3. **Void-return hunt on an irreversible path** — find the step in the fixed composition that has nowhere to
   put a failure, then make it fail for real (§2).
4. **Induced-failure of a "cannot fail" claim** — locate a comment asserting a property and test the property
   (§2).
5. **File-mode / access-control observation on a store gated only for CONTENT** (§3).
6. **Branch-asymmetry probe** — run the same unit down its two provisioning paths and diff the observable
   state (§3).
7. **Containment-boundary enumeration by execution** — read/write/network from inside the real sandbox
   against targets outside its declared scope (§4).
8. **Cross-unit seam probe** — L1.2 containment × L2.3 plaintext, a join owned by neither (§4).
9. **Vacuity check on my own tripwire probes** — the append-only probe returned clean against an empty table
   and I re-ran it with a real row rather than banking the clean result (§5).
10. **Consumer sweep** — look for the client that reads a fixed endpoint's verdict (C5).

**Not run this pass, and owed:** the `§4b` intent pass (last run at 24META-P1 / 24INTENT-Q2); an independent
probe of the loopback traversal tripwire; anything touching the Swift bundle (no gate executes Swift,
per the 24BUNDLE pass).
