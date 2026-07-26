# L2.3 — sealed at rest + crypto-shred (SE-wrapped DEK)

**docs/02 L2.3; docs/00 §3.** The store is sealed under a Secure-Enclave-held key; destroying the key
destroys the data (crypto-shred). Capture-response passive, zeroize scope total under one key (§3, frozen).

## What is gated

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
2. **The zeroize canary scan** — docs/02 L2.3's second gate: write a canary, zeroize, scan the whole volume
   (DB, journal, WAL, temp, scratch) → zero hits. *Don't reason where plaintext might be; search for it.*
   This is a deterministic filesystem gate, buildable next, not blocked on hardware.
3. **Wiring the seal into services/knowledge** — the store's DEK actually sealed by services/seal at rest.

## Forbidden
- Accepting a non-SE-resident wrapping key (G-L23a).
- Any unseal path that returns plaintext for a tampered/foreign blob (G-L23c).
- A software-fallback that seals with a software key and reports it as SE (the v1 lie).

## Change log
| Date | Change | Reason |
|---|---|---|
| 2026-07-26 | Created. Seal security property PROVEN on M5 (G-L23a–d), ephemeral SE key. | First hardware proof of docs/00 §3's core claim. Persistence (profile), zeroize canary scan, and store wiring remain — recorded, not hidden. |
