# mutant: g-l23e-plaintext-wal (verified RED 2026-07-26)

A store that seals the DB but writes its WAL in PLAINTEXT (the classic SQLite leak, the exact trap
docs/02 L2.3 "don't reason where plaintext might be; search for it" guards) MUST make G-L23e red.
Proven: TestMutant_PlaintextWALIsCaught writes the canary to `corpus.db-wal` in plaintext; the
whole-volume scan finds 1 hit; G-L23e's assertion (zero hits) fails. Gate has teeth, not vacuous.
