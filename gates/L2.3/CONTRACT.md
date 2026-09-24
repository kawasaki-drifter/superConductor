# L2.3 — sealed at rest + crypto-shred (SE-wrapped DEK)

**docs/02 L2.3; docs/00 §3.** The store is sealed under a Secure-Enclave-held key; destroying the key
destroys the data (crypto-shred). Capture-response passive, zeroize scope total under one key (§3, frozen).

## What is gated

**Deterministic gate (runs in the loop, no signing):**
- **G-L23e — zeroize whole-volume canary scan.** Write a canary through the sealed store, zeroize
  (crypto-shred the DEK), then scan EVERY file on the volume (DB, WAL, journal, temp, scratch) — zero
  plaintext hits. "Don't reason where plaintext might be; search for it." Mutant `g-l23e-plaintext-wal`
  (a plaintext-WAL store) verified RED — the gate has teeth against the classic SQLite leak.

- **G-L23q — the SWEEP releases the DEVICE, not just the mount point** (added 2026-07-29, `24SWEEP-P1`).
  After `SweepOrphanedScratch` reports a volume detached, that volume's device node is no longer in
  `hdiutil info`'s attached set — and, if it is, the gate proves the harm by remounting the device
  unprivileged and reading the canary back. Observes the DEVICE because `os.Stat(/Volumes/…)` was the
  "gone" oracle in three places at once and `diskutil unmount` satisfies all three while doing half the job.
- **G-L23r — the MISSION'S OWN teardown releases the device, and `ShredHalf().Gone` will not disagree with
  it** (added 2026-07-29, `24SWEEP-P1`; **GREEN at authoring** — the clean path already detaches, so this
  gate locks in a working property rather than driving a fix). Reds if `Zeroize` ever degrades to an
  unmount, and reds in the other direction if `Gone` can never say yes.
- **G-L23s — the census: a clean open-and-zeroize cycle is device-neutral** (added 2026-07-29, `24SWEEP-P1`
  fix property 4; **GREEN at authoring**). A whole-box `ram://` count either side of one cycle, as a delta,
  so the 345 images already leaked neither fail it nor hide a new leak behind them. This is the crudest
  gate in the unit and the only one that asks the question no per-device gate can.
- **G-L23t — the sweep FINDS an orphan that is attached and UNMOUNTED** (added 2026-07-29, `24SWEEP-P2`;
  the enumeration, which `G-L23q` starts one step after). **G-L23u — and it leaves a FOREIGN RAM device
  alone** (its anti-vacuity control: the cheapest way to pass `G-L23t` is to detach every `ram://` image on
  the box).
- **G-L23v — and it does not release a scratch something is SERVING off** (added 2026-07-29, `24SWEEP-P3`).
  Two scratches minted by the product's own `newRAMScratch`, identical in everything the sweep examines and
  differing only in whether a handle is held: the live one stays attached, mounted, writable and NAMED; the
  dead one is released by the same call. **Varies LIVENESS while holding the volume NAME constant** — the
  axis `G-L23u` varies, which is why `G-L23u` cannot see this. Fix-agnostic: the gate requires an
  observation of liveness and does not say which one.

**Effect gates (LIVE — `//go:build livegate`, signed Apple-Development binary on Apple Silicon):**
- **G-L23a — software wrapping key REFUSED.** A software P-256 key with the right shape is rejected
  (`ErrNotSEResident`), never accepted-and-logged-as-SE. This is the v1 defect (accepted a software key,
  logged "Secure Enclave" over it), closed by discriminating on `kSecAttrTokenID == SecureEnclave`.
- **G-L23b — SE seal round-trip.** A DEK wrapped under a genuinely SE-resident key (ECIES to the SE pubkey)
  unwraps to the same bytes via the non-extractable SE privkey; the sealed blob ≠ plaintext.
- **G-L23c — tamper fails closed.** A byte-flipped sealed blob REFUSES to unwrap (`ErrUnsealTamper`), never
  degrades to open.
- **G-L23d — crypto-shred.** A blob sealed under a destroyed SE key cannot be unwrapped by any other key.

**Deterministic gates over the SHIPPING seal family (24SEAL-P2):**
- **G-L23j — the SE-custody decision tracks the actual availability of an SE-resident persistent key.**
  `-se-custody` is the shipping default (`docs/00` §6, operator-decided 2026-07-27). When the persistent SE
  key cannot be obtained, `scd` must REFUSE — never downgrade to the PBKDF2 interim while reporting the
  mission provisioned (Forbidden #3 below), and never leave a half-provisioned run dir behind. When it can
  be obtained, `scd` must not refuse. The gate measures host capability with **its own probe key**, then
  runs the real binary twice differing only in the flag; **the control run is the cause oracle**, not the
  refusal's spelling.
- **G-L23k — the round observes the seal family the product actually ships.** The oracle is the linker:
  `go tool nm` over a built `cmd/scd`. Every exported `services/seal` function the binary links must be
  NAMED on a `tripwire` line that either observes it or declares it `UNREACHABLE-PER-ROUND`. Comments are
  stripped before matching; the recipe scan is bounded at the next recipe header. **Since 24SEAL-P4 the
  `UNREACHABLE-PER-ROUND` half is MEASURED, not taken on the word:** a symbol declared unreachable while a
  deterministic gate calls it is a FALSE declaration and reds.
- **G-L23m — the shipping seal family's fail-closed refusals, observed by EXECUTION every deterministic
  round (24SEAL-P4, and 24SEAL-P3).** `SealDEKPersistent` refuses a non-SE-resident wrapping key
  (`ErrNotSEResident`, zero bytes); `UnsealDEKPersistent` fails closed on a blob it cannot unwrap
  (`ErrUnsealTamper`, zero bytes, caller's buffer unmutated) and on a **zero-length** blob (which panicked
  — `wrapped[0]` on an empty slice — until 24SEAL-P3 was fixed). No signing identity, no Secure Enclave, no
  keychain: **0.01 s.** These are G-L23a's and G-L23c's properties moved onto the family the linker keeps.

### Persistent fail-closed — FROZEN test seam

`gates/` cannot construct a `*PersistentKey`: the field is unexported, and **cgo is not permitted in
`_test.go` files**, so no test can name the C type. `services/seal` therefore owes exactly this, in an
ordinary (non-`_test.go`) file under `//go:build darwin && cgo`:

```go
// PersistentKeyFromEphemeralForTest returns the shipping *PersistentKey type carrying e's key reference,
// so gates/L2.3 can execute SealDEKPersistent/UnsealDEKPersistent outside a signed bundle. It creates
// nothing, wraps nothing, and bypasses no check: every refusal inside those two functions runs unchanged.
func PersistentKeyFromEphemeralForTest(e *EphemeralKey) *PersistentKey
```

| | |
|---|---|
| ownership | the returned value **BORROWS** `e`'s `SecKeyRef`. The caller releases via `e.Release()` and must NOT call `Close()` on the returned key, or the ref is freed twice. |
| `e == nil` | return `nil`. G-L23m fails on a nil return rather than panicking, so a hollow seam is visible. |
| cost | **one row on the standing A03 ledger (floor 13 → 14)** — exported, no production caller, the same trade `MakeOrphanScratchForTest` already carries. Accepted deliberately: the alternative is a `docs/00` §3 safety control observed by nobody. |

**Forbidden in this seam:** any exported wrap-without-the-residency-check. A fixture that produces a sealed
blob under a software key would be the v1 fail-open with a `ForTest` suffix on it, and A03 does not protect
against it — gaining a production caller *removes* a symbol from the A03 list. The seam therefore hands back
a key and nothing else, which is why G-L23m's tamper half observes only the fail-closed direction (below).

### SE custody — FROZEN surface

`cmd/scd/provision.go` must agree with these; drift makes G-L23j red.

| | |
|---|---|
| keychain tag | `com.superconductor.mission-dek` (mission key: `<tag>:<missionID>`) |
| access group | `$SC_SE_ACCESS_GROUP`, default `com.superconductor.app` |
| flag | `-se-custody` — the operator asserting the binary is a properly-signed bundle |
| on key unavailable | **REFUSE.** No PBKDF2 fallback, no run-dir writes. |

**[MEASURED 2026-07-29]** The persistent family is unreachable outside a signed bundle, three ways:
unsigned → `LoadOrCreatePersistentKey` OSStatus **-25308**; signed with a plain Apple Development identity
(what tripwire #1 does for the ephemeral family) → **-25308**; signed with a `keychain-access-groups`
entitlement but no provisioning profile → **AMFI SIGKILL 137** before `main`. An *unsigned* binary
requesting the group gets an ordinary error, not a kill — which is why G-L23j's probe is safe in the loop.

**REVIVAL CONDITION (24SEAL-P2, bundle mode).** G-L23j's `hostCanMint && served` branch is a deliberate
**RED**, not a pass: on a host that can mint the key, the gate cannot yet prove the mission DEK is wrapped
by the SE-resident key rather than by a coincidental fallback. That discriminator is only executable inside
the signed bundle (24SIGN-P1 / 24BUNDLE-P1). **When the bundle exists, author the bundle-mode assertion
before certifying a bundled round.** Until then the bundled round is UNCERTIFIED and says so out loud.

## Proven, and honest scope

**[MEASURED 2026-07-26, M5 Pro / macOS 26.5.1, identity DUQ6HW6GK5]** all four PASS on real Enclave hardware
(`docs/loadout-artifacts/se-hardware-runs/se-l23-seal-M5-2026-07-26.txt`). The seal SECURITY PROPERTY is
proven: wrap-to-SE, refuse-software-impostor, fail-closed-on-tamper, crypto-shred.

**Uses an EPHEMERAL SE wrapping key** (in-process, `isPermanent=false`) so it needs no entitlement/profile.
Therefore NOT yet proven, and still owed:
1. **Persistence across reboot** — the production key is `isPermanent=true` (keychain), which needs a
   provisioning profile carrying `2Y3P7V649D`. Same `kSecAttrTokenIDSecureEnclave` call; a provisioning-time
   packaging concern, not a property gap. **UAT: build the signed .app + profile, prove a key survives a
   reboot.**
2. **~~The zeroize canary scan~~ — DONE (G-L23e, 2026-07-26).** Deterministic, mutant-proven RED against a
   plaintext-WAL store. `services/seal.SealedStore` models the invariant the real wiring must satisfy.
3. **Wiring the seal into services/knowledge** — the store's DEK actually sealed by services/seal at rest.

## Forbidden
- Accepting a non-SE-resident wrapping key (G-L23a).
- Any unseal path that returns plaintext for a tampered/foreign blob (G-L23c).
- A software-fallback that seals with a software key and reports it as SE (the v1 lie).

## Change log
| Date | Change | Reason |
|---|---|---|
| 2026-07-26 | Created. Seal security property PROVEN on M5 (G-L23a–d), ephemeral SE key. | First hardware proof of docs/00 §3's core claim. |
| 2026-07-26 | **Seal WIRED into the real knowledge store** (ported from v2: `seal_crypto.go` mlock'd DEK, `seal_db.go` SealedDB, `ramscratch_*` RAM-backed scratch, `sealed_open.go` OpenSealed/Close/Zeroize). **G-L23f green**: canary through the REAL Append path, sealed on Close, zero plaintext (raw+base64) at rest. Two findings: 24L23-F1 (scan must cover base64), 24L23-F2 (abnormal-exit RAM-disk leak). | The seal now protects real mission data, not a reference store. Ports v2's proven sidecar-shred + close-before-shred + RLIMIT/mlock. |
| 2026-07-27 | **CORRECTION (audit F2 / 24SEAL-P1):** the 2026-07-26 row above overstates. `OpenSealed` seals real data *when called* — but `cmd/scd/main.go` opens `knowledge.Open` (UNSEALED), so the SHIPPING binary does NOT protect served mission data at rest (24WIRE-P1). G-L23f proves the isolated `OpenSealed` call, a PROXY for the served effect — it never observes `main`'s store. **Added** `G-L23h` (`//go:build gate && pending`), the receptacle gate that scans the SERVED store on disk: it REDS today (served store is plaintext — verified: 'QX-1187' etc. in `.run/store.db` raw bytes) and becomes GREEN only when the served provision path seals. `pending`-tagged so it is runnable + honest without a permanently-red baseline. The accurate claim: the seal is proven as a UNIT (G-L23a–g) and protects real data ONCE WIRED (24WIRE-P1), not now. `REPORT-COMPLETION.md` "at-rest core PROVEN" similarly corrected to "proven as a unit; wiring into serving is 24WIRE-P1." |
| 2026-07-29 | **24SEAL-P2 — G-L23j + G-L23k added, and the "Forbidden" list gains a mechanical owner.** MEASURED with `go tool nm` on the shipping `scd`: the EPHEMERAL family (`NewSEKey`/`NewSoftwareKey`/`SealDEK`/`UnsealDEK`) is **dead-code-eliminated — absent from the product**, while `LoadOrCreatePersistentKey`/`SealDEKPersistent`/`UnsealDEKPersistent`/`DeletePersistentKey` are linked. Tripwire #1 prints `seal-fails-closed (§3 #1) … green (4/4 EXECUTED)` over the four absent symbols, so `docs/00` §3 — the property the appliance is sold on — was certified every round over code the binary does not contain. **G-L23j** gates the product property that was reachable all along and that nothing observed: `-se-custody` fails closed when the SE key is unobtainable (green here; two mutants RED). **G-L23k** gates the round's honesty about which family it ran (RED at authoring — gate-first; the justfile fix is the builder's). Contract extended with the frozen SE-custody surface + the bundle-mode revival condition. | The gated half was the half being retired at packaging; the un-gated half carries `docs/00` §3. `g-l23a-software-key-accepted.sh` had *protected* the persistent refusal as an over-application guard without ever asking who reds if that line goes — a mutant certifies its own gate, and no gate owned the persistent path. |
| 2026-07-26 | **G-L23e zeroize canary scan built + mutant-proven** (deterministic). | docs/02 L2.3 gate 2. `SealedStore` invariant: everything at rest is ciphertext; zeroize = crypto-shred; whole-volume scan finds zero plaintext. Catches the plaintext-WAL leak. Remaining: persistence (profile) + wire seal into services/knowledge. |
| 2026-07-29 | **24SEAL-P4 — `G-L23m` ADDED, and `G-L23k` REOPENED (frozen gate, changed with reason).** `G-L23m` executes the SHIPPING family's two fail-closed refusals every deterministic round: `SealDEKPersistent` refuses a non-SE-resident key (`ErrNotSEResident`, 0 bytes), `UnsealDEKPersistent` refuses a foreign blob (`ErrUnsealTamper`, 0 bytes, caller's buffer unmutated) and a **zero-length** blob (24SEAL-P3 — it PANICKED, measured). **0.01 s, no signing identity, no Enclave, no keychain.** Mutants `g-l23m-persistent-wrap-accepts-software-key` and `g-l23m-persistent-unseal-degrades-to-open`, both bite-tested RED (113 bytes returned, `err=<nil>`). `G-L23k`'s `UNREACHABLE-PER-ROUND` half is now MEASURED: a symbol declared unreachable while a **deterministic gate calls it** is a false declaration and reds. New frozen test seam `PersistentKeyFromEphemeralForTest` (above), cost **one A03 row, 13 → 14, measured**. | The 24SEAL-P2 remediation closed its finding by declaring this family unobservable — *"Wrap/unwrap fail-closed for this family needs the SIGNED BUNDLE and cannot be observed on any host in the loop"* — printed unconditionally, every round, with the word *measured* attached. It is false, and `G-L23k` printed PASS over it because its header forbade the escape hatch while its code (`obs \|\| UNREACHABLE`) granted it. A hole that is merely undiscovered gets found; a hole documented as impossible to close is a signpost pointing away from it. What is genuinely bundle-bound — the POSITIVE round-trip and `LoadOrCreatePersistentKey`'s post-create check — is now declared NARROWLY, never the family wholesale. |
| 2026-07-29 | **24SEAL-P5 — `G-L23n` ADDED: the loader's REOPEN branch, and the two `G-L23k` mutants that came due.** `LoadOrCreatePersistentKey` checks SE-residency on the branch that MINTS a key (`seal_darwin.go:282`) and not on the branch that REOPENS one (`:270-272`); the find query does not constrain `kSecAttrTokenID`, so an Enclave key and a software key under one tag are the same key to it. `G-L23n` plants a permanent SOFTWARE P-256 key under the product's own tag (`com.superconductor.mission-dek:<id>`) and access group (`com.superconductor.app`), wraps a chosen DEK to it, and asks the shipping loader — **RED at authoring, 0.06 s, unbundled: 32 bytes back, `err=<nil>`, recovered == chosen**. The fixture is GATE-LOCAL cgo (`g_l23n_plant.go`), so no new product seam and **A03 stays at 14**. Its second test mechanises fix-property (3): a parked "residency check" must name its BRANCH, and the recipe must carry an `obs` line selecting `TestG_L23n_` (declared in `gates/D0` `declaredIndex`, `--want 2`). Owed `G-L23k` mutants written: `g-l23k-sweeping-unreachable-restored`, `g-l23k-tidy-the-symbols-out-of-the-labels` — **both RED, GREEN before mutation.** | `OPEN-FINDINGS` **24SEAL-P5**. A software wrapping key is EXPORTABLE (96 bytes extracted, prover pass 33), so `DeletePersistentKey` shreds nothing and `docs/00` §3's *"destroying the key destroys the data — mathematically, not physically"* is void for any mission reopened under one, while the box reports SE custody throughout. **No adversary is required**: the create-time check protects only the first boot, so a wrong-kind key that ever lands under that tag is accepted on every reopen thereafter — a transient defect frozen into permanent state. The gate asserts the PROPERTY (no route reaches an unwrap under a non-Enclave key), not one of its three permitted implementations; **both the loader-side and the unseal-side fix shapes were verified to flip it GREEN in a throwaway clone**, so it gates the appliance's behaviour rather than the builder's judgement. Two controls bound the refuse-everything direction: the refusal must leave the key ON DISK, and the fixture must still be visible to the product's own query afterwards — a loader that deleted a key it disliked would be an automatic, unconfirmed wipe, which `docs/00` §3 forbids. |
| 2026-07-29 | **24ZERO-P2 (observation half) — `G-L23p` ADDED, and it unblocks `G-L23k`.** `seal.PersistentKeyPresent` was frozen by `gates/zeroize-shred/CONTRACT.md` §3 as `cryptoshred.Half.Gone` for the Secure-Enclave half; it now links into the shipping `scd`, so `G-L23k` requires a tripwire line naming it. `G-L23p` plants a permanent SOFTWARE P-256 key under the product's own tag, access group and key type — a key `SecItemDelete` destroys, which is exactly what `l23_persist_present`'s query must see — and walks **absent → present → absent**, with the shipping query and an INDEPENDENT replay of the product's find agreeing at every step. Two top-level tests, **green, 0.05 s, unbundled, no Enclave / entitlement / identity / network**. Fixture reuses `g_l23n_plant.go`, so **no new product seam and A03 stays at 14**. Mutant `g-l23p-present-key-reads-absent` **RED, GREEN before mutation**. `declaredIndex` #22 declared in `gates/D0` (`--want 2`, `sec3: 1`); **G0.10 is RED until the builder writes the justfile `obs` line** — the same order as #21. | **The builder had the 24ZERO-P2 fix finished and BLOCKED itself here rather than route around the mechanism, and both of its refusals were correct** (`REPORT-24ZERO-P2` §3). An `obs` line without a reviewer declaration is G0.10 `smuggled-in`; `UNREACHABLE` would have been **false and it measured it false** — the symbol answers in 0.01 s on this unbundled host — making it the fifth declared-unreachable-but-actually-runs in this repo, authored by the remediation for the finding it discharges. The property is not decorative: the whole of `core/cryptoshred` is a rule about what to do with an OBSERVATION, and a `PersistentKeyPresent` hard-wired to `false` makes the rule perfectly correct over nothing. **MEASURED with the mutant applied: `gates/zeroize-shred` reports `ok` — all eight gates and all nine certified mutants stay green while `/v1/operator/zeroize` answers `200 {"zeroized":true}` over a key still in the keychain.** 24ZERO-P2 verbatim, one layer below its own fix, and `G-L23p` is the only thing that sees it. |
| 2026-07-29 | **`g_l23e_canary_scan_test.go` gains its missing `//go:build gate` line.** No change to what `G-L23e` observes: the file only ever ran under `-tags gate`, and it compiles there exactly as before. | Builder hole **`H-l23e`**, OPEN for FOUR rounds and reported in every `REPORT-*` since — `gates/` is the reviewer's, so the builder could not close it. Without the tag the file compiled into the UNTAGGED build, where `scanVolumeForCanary` (a `//go:build gate` file) does not exist, so **`just test` and `golangci-lint run ./...` were permanently RED** with `undefined: scanVolumeForCanary`. A red that is always red is read as background noise, which is how a real one stops being read (`docs/06`, never-fired vs working). The gate's SUBSTANCE is separately OPEN as `24CANARY-P1` — the "whole-volume" scan walks a `t.TempDir()` over an A03-dead store — and this line neither fixes nor forecloses it. |
| 2026-07-29 | **24SWEEP-P1 — `G-L23q`/`G-L23r`/`G-L23s` ADDED: the "gone" oracle moves from the MOUNT POINT to the DEVICE.** `SweepOrphanedScratch` runs `diskutil unmount force` under a comment claiming it *"detaches the underlying RAM disk image too"*. **MEASURED at authoring, this box, `G-L23q` RED:** the sweep reported `detached=[/Volumes/sc-orphan-fixture-3e2ead2e] errs=[]`, the mount point was gone, and `/dev/disk373` was still attached — *"Unprivileged recovery: YES — the canary came back verbatim off the remounted device."* **`G-L23r` and `G-L23s` were GREEN at authoring and are recorded as such**: the mission's OWN teardown (`ramscratch_darwin.go`'s `hdiutil detach -force`) does release the device, and one clean open-and-zeroize cycle is device-neutral (363 → 364 → 363). **That narrows the finding, and the narrowing is the reviewer's to state:** fix property (1) named three defective sites and only ONE is defective today — `ShredHalf().Gone` reads a proxy but is not currently WRONG, because the path underneath it really detaches. The two green gates are not decoration; they are `G-L23q`'s anti-vacuity partners, since the cheapest way to green `G-L23q` is a teardown that detaches indiscriminately or a `Gone` that can never say yes, and each of those reds one of them. | OPEN-FINDINGS **`24SWEEP-P1`** (HIGH, prover pass 36). **THE LESSON, and it is not "someone typed the wrong verb":** `os.Stat` on `/Volumes/…` was the gone-oracle in `G-L23g`'s assertion, in the product's `SealedStore.ShredHalf().Gone`, AND in the fixture's own cleanup net — **one proxy, three observers, no mutant between them** (`docs/06` §0). A mutant that downgrades detach to unmount was unwritable because every observer would have agreed with it. 345 unmounted-but-attached `ram://` images, ~34 GB nominal, were on the box when the finding was filed — 239 of them created by `G-L23g` itself, whose net fires only `if os.Stat(dir) != nil`, i.e. is skipped exactly when the sweep "succeeds". These gates therefore carry their OWN unconditional `hdiutil detach -force` on the device node; measured leak of the three of them together: **delta 0**. |
| 2026-07-29 | **24SWEEP-P2 — `G-L23t`/`G-L23u` ADDED: the ENUMERATION, not just the release verb.** `G-L23t` builds an orphan that is **attached and UNMOUNTED before the sweep runs** — the state the product's own release verb manufactures — and requires `SweepOrphanedScratch` to FIND and release it; `G-L23u` is its anti-vacuity control, a foreign (non-`sc-`) RAM device the sweep must leave alone. RED / GREEN respectively at `04168b1`, with the canary recovered unprivileged off `/dev/disk385` after `detached=[] errs=[]`. | **`G-L23q` is not sufficient and that is the reviewer's defect, twice over.** Its fixture builds a MOUNTED orphan, so `filepath.Glob("/Volumes/sc-*")` — the enumeration — is never under test; the gate starts one step after the step that fails. Worse, `G-L23q`'s own failure text prescribes the remedy (*"`hdiutil detach -force` releases the DEVICE"*), so **a builder who swaps the verb passes it and fixes nothing** — a gate that tells the builder the answer and then checks only that half. Measured in the wild: **345 → 363 → 372** attached `ram://` devices, none mounted, therefore unreachable by any future sweep; the sweep is a ratchet manufacturing exactly the state it cannot see. Same shape as `24STAGE-P1`/`24STAGE-P3`: **a destruction gated on the things it finds, never on whether finding them is the whole extension.** `G-L23u` exists because the cheapest way to pass `G-L23t` is to detach every `ram://` image on the box, which is `24STAGE-P3`'s too-strong direction in another subsystem. |
| 2026-07-29 | **24SWEEP-P3 — `G-L23v` ADDED: the sweep must not release a scratch something is SERVING off.** The fixture is two scratches minted by the product's own `newRAMScratch` — identical in every respect the sweep examines (RAM-backed, `sc-`-named) — differing ONLY in whether an open read/write handle is held. The live one must be left ATTACHED, MOUNTED, writable through the held handle and NAMED in the sweep's notes; the dead one must be released by the SAME call (anti-vacuity, so no fix can pass by sweeping nothing). **RED at `ad0e1e3`, measured on this box:** `detached=[<live> <orphan>]`, the live mount point gone, `write to the held handle: input/output error`. **The property is known to be SATISFIABLE, not merely required** — probed while authoring: with one handle held, `hdiutil detach <dev>` (no `-force`) fails `Resource busy` (rc 16) and the device stays attached; with it closed the same command ejects. | OPEN-FINDINGS `24SWEEP-P3` (MED), prover pass 39. **The reviewer's defect, and it is the same one as the row above rotated onto LIFETIME.** `G-L23t` and `G-L23u` both construct their subject as an orphan BY FIXTURE, so the leave-it-alone direction is gated only for FOREIGN-NAMED devices: `G-L23u` varies the NAME, which is precisely why it cannot see a defect about the name being the wrong question. The volume prefix is a proxy for *"belongs to a dead predecessor"* — a NAME standing in for a LIFETIME property — and the sweep's safety otherwise rests on a call-ordering argument that lives in a comment and **no mutant can perturb an argument**. The class is PRE-EXISTING (`diskutil unmount force` over `/Volumes/sc-*` would also have broken a live sibling) but `64264a3` AMPLIFIED it from *unmounted, recoverable unprivileged* to *device gone, handles dead*, and `main.go:139` added a second, earlier caller that runs even in the COLD state with no mission key. Consequence at shutdown is not an I/O error but silent staleness: `Close()` → `Seal()` reads the working file off that scratch. |
| 2026-09-24 | **24SEAL-P6 — two new `declaredIndex` entries (`gates/D0/g10_tripwire_membership_test.go`), RED at authoring for the honest reason (the justfile lines are the builder's to write).** `services/seal/profile.go`'s `ParseProfileExpiry`/`ClassifyProfileExpiry`/`ProvisioningProfileExpiry` (`39343bc05`, 2026-08-16) link into the shipping `scd` binary and `G-L23k` has required every linked seal symbol to be named on a tripwire line since 24SEAL-P2 — this trio was not, for 39 days. **Decision (the fix's shape, not its code):** `ParseProfileExpiry`/`ClassifyProfileExpiry` are called deterministically today by `TestGSEPROF_ExpiryParseAndClassify` (`gates/se-custody-default`, no signing/SE/keychain) — `UNREACHABLE-PER-ROUND` would be FALSE for them, the exact 24SEAL-P4 mistake one layer down, so they get a plain `obs` line (`declaredIndex` entry "seal-profile-expiry-observability…", `--want 1`). `ProvisioningProfileExpiry` is called by nothing under `gates/` today (only by `cmd/scd/main.go:781`, and only meaningfully once a real `embedded.provisionprofile` sits next to the running binary) — no deterministic gate reaches it, so `UNREACHABLE-PER-ROUND` (a plain hand-printed line, same shape as the POSITIVE-round-trip line above) is the honest declaration for it; left to the builder to add, not `declaredIndex`-tracked (it is not an `obs` call). **Second decision:** `TestG_L23k` itself gets its own scoped `declaredIndex` entry ("seal-family-ledger-integrity…", `-run 'TestG_L23k_'`) so the meta-gate joins `just tripwire`'s fast subset, same shape already used for G0.9/G0.10/G0.11/G0.12 (24TRIP-P16/P17) — the root cause named in the finding ("the meta-gate that watches for ledger drift is itself silently un-watched, only under `just gates`") is closed by the same fix pattern, not re-argued. Mechanically re-verified this round: `go test -tags gate -run 'TestG_L23k'  ./gates/L2.3/` reproduces the finding's own three-symbol list exactly (`ClassifyProfileExpiry`, `ParseProfileExpiry`, `ProvisioningProfileExpiry`); `go test -tags gate -run 'TestG10_\|TestG11_' ./gates/D0/` shows `G0.10` RED naming both new labels missing from the recipe (`G0.11` unaffected, PASS) — the honest, expected state until the builder lands the three justfile lines. | `OPEN-FINDINGS` **24SEAL-P6** (MED, prover pass 197, RUN not READ, not yet reviewer-adjudicated before this round). No code/gate-behaviour change — the underlying seal controls (`G-L23j`/`G-L23m`/`G-L23n`/`G-L23p`) were independently re-run GREEN this pass, unaffected. This is a coverage-completeness fix to the round's own ledger, same category as 24SEAL-P2/P4: a hole here is not a safety breach today, but it is exactly the kind of silent drift `G-L23k` exists to catch and, per its own finding, had itself gone unwatched on the fast path for 39 days. |
