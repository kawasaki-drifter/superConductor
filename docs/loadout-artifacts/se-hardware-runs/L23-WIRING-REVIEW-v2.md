# L2.3 store-wiring — reviewed against v2-deprecated (do not re-derive; PORT)

**Finding:** v2 already built and real-binary-proved the sealed-store wiring I was about to design fresh.
Reviewing there (Dave's instruction) surfaced three subtleties a fresh build would very likely have shipped
wrong. The wiring is a **PORT of proven code**, adapting v2's `MissionKey` to the current repo's
`services/seal` SE-wrapped DEK (already hardware-proven, `se-l23-seal-M5-2026-07-26.txt`).

## The v2 design (proven by real-binary integration tests, `79a9162`/`7f98531`)

- **Working DB on a RAM-backed scratch (`hdiutil ram://`), fail-closed default** (`ramscratch_darwin.go`).
  A SECURITY control, not convenience: a seized/power-pulled field device is cleared by PHYSICS on power
  loss, so no plaintext on durable storage even when the clean-shutdown shred never fires. Shred is the
  *backstop*, RAM-backing is the *primary* control. This is the crash-survival hole I flagged as a risk —
  v2 closed it structurally.
- **`SealedDB` (`sealed.go`):** sealed file = ciphertext at rest under the DEK; decrypt to the working
  path at open; `Seal()` re-encrypts + shreds working plaintext; `Zeroize` destroys the key ⇒ GCM auth
  fails ⇒ sealed file permanently unrecoverable (crypto-shred falls out of authenticated encryption).

## The three subtleties a fresh build would have missed (all already fixed in v2)

1. **Shred the plaintext SIDECARS, not just the DB.** `shredDBFiles` overwrites `-journal`, `-wal`, `-shm`
   too — sqlite writes plaintext pages there. This is the exact WAL-leak my own G-L23e canary gate catches;
   v2 closes it in the shred path.
2. **Close the sqlite handle BEFORE shredding.** `Scrub` calls `closeDB()` first — "shredding while sqlite
   is still open lets the eventual close flush cached plaintext pages back to disk, undoing the shred." An
   ordering bug invisible until forensic examination.
3. **`RLIMIT_CORE=0` + `mlock` on the key-holder** (`79a9162` "DEK in freed heap"): the key can't swap to
   disk and a core dump can't capture it.

## Port plan (verified, not bulk-copied)

1. `services/knowledge/sealed.go` ← v2 `sealed.go`, `MissionKey` → `services/seal` DEK (Encrypt/Decrypt via
   AES-GCM under the SE-unwrapped DEK, which `services/seal` already provides).
2. `services/knowledge/ramscratch_{darwin,other}.go` ← v2, verbatim (platform-split, no adaptation needed).
3. `knowledge.Open` grows a sealed variant: `OpenSealed(sealedPath, dek)` → RAM scratch → `OpenSealedDB` →
   existing `Open` on the working path. The plaintext `Open` stays for tests/non-sealed use.
4. Wire `Store.Close`→`Seal()`, add `Zeroize()`→`Scrub()` + SE-key delete.
5. Re-prove: G-L23e (canary scan) now run against the REAL knowledge store, not the reference SealedStore;
   plus port `TestSealedStoreCryptoShredSEWrapped` (correct key reopens, rotated/destroyed key CANNOT).

**Not bulk-porting in one commit** — each file adapted + built + the canary gate re-run against the real
store, so a porting error surfaces as a red gate, not a silent plaintext leak.
