# mutant: g-l23e-base64-wal-leak (verified RED 2026-07-26)

Make the reference SealedStore leak the canary as BASE64 into its -wal (mimicking the real knowledge
store's JSON []byte→base64 encoding, the form that bit G-L23f). Before 24L23-F1's fix, G-L23e's raw-only
scan would MISS this — a false pass. With the canonical `canaryNeedles`/`scanVolumeForCanary` scanner,
G-L23e now goes RED and names the base64 HIT. Proves the shared scanner has base64 teeth; both canary
gates (G-L23e reference, G-L23f real store) inherit the same encoding coverage from one place.
