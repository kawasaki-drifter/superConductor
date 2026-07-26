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
| 2026-07-26 | **G-L23e zeroize canary scan built + mutant-proven** (deterministic). | docs/02 L2.3 gate 2. `SealedStore` invariant: everything at rest is ciphertext; zeroize = crypto-shred; whole-volume scan finds zero plaintext. Catches the plaintext-WAL leak. Remaining: persistence (profile) + wire seal into services/knowledge. |
