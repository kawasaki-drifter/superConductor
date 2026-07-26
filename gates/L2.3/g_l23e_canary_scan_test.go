package l23gate

import (
	"superconductor/services/seal"
	"testing"
)

// G-L23e — docs/02 L2.3 gate 2: write a canary, zeroize, scan the WHOLE volume (DB, journal, WAL, temp,
// scratch) — ZERO hits. "Don't reason about where plaintext might be; search for it."
//
// The canary is a high-entropy sentinel unlikely to occur by chance. We write it through the sealed store,
// crypto-shred (Zeroize), then walk EVERY file under the store dir and assert the sentinel bytes appear
// nowhere. A store that leaks plaintext to its WAL/journal/temp — the classic SQLite trap — FAILS here.
func TestG_L23e_ZeroizeCanaryScan(t *testing.T) {
	dir := t.TempDir()
	canary := []byte("CANARY-7f3a9e21-DEADBEEF-plaintext-must-never-survive-zeroize-4b1c")

	st, err := seal.NewSealedStore(dir)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	if err := st.Put("corpus", canary); err != nil {
		t.Fatalf("put: %v", err)
	}
	if err := st.Put("record", append([]byte("record:"), canary...)); err != nil {
		t.Fatalf("put record: %v", err)
	}

	// Sanity BEFORE zeroize: the sealed files exist and are NOT plaintext (else the store is broken).
	preHits := scanVolumeForCanary(t, dir, canary)
	if preHits > 0 {
		t.Fatalf("FAIL(setup): canary found in %d file(s) BEFORE zeroize — the store is writing PLAINTEXT at rest, not sealing it", preHits)
	}

	// Zeroize = crypto-shred the DEK.
	st.Zeroize()

	// The whole-volume scan: EVERY file, no exceptions.
	hits := scanVolumeForCanary(t, dir, canary)
	if hits > 0 {
		t.Fatalf("FAIL: plaintext canary survived zeroize in %d file(s) on the volume — docs/02 L2.3 gate 2 violated", hits)
	}
	t.Log("G-L23e PASS: canary written, zeroized, whole-volume scan (DB+WAL+all files) = ZERO plaintext hits")
}

