# L2.3 — sealed at rest + crypto-shred (SE-wrapped DEK)

**docs/02 L2.3; docs/00 §3.** The store is sealed under a Secure-Enclave-held key; destroying the key
destroys the data (crypto-shred). Capture-response passive, zeroize scope total under one key (§3, frozen).

## What is gated

**Deterministic gate (runs in the loop, no signing):**
- **G-L23e — zeroize whole-volume canary scan.** Write a canary through the sealed store, zeroize
  (crypto-shred the DEK), then scan EVERY file on the volume (DB, WAL, journal, temp, scratch) — zero
  plaintext hits. "Don't reason where plaintext might be; search for it." Mutant `g-l23e-plaintext-wal`
  (a plaintext-WAL store) verified RED — the gate has teeth against the classic SQLite leak.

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
  stripped before matching; the recipe scan is bounded at the next recipe header.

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
   provisioning profile carrying `AJSNGY33QQ`. Same `kSecAttrTokenIDSecureEnclave` call; a provisioning-time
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
