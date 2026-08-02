//go:build gate

// ADDED 2026-07-29 (H-l23e, the builder's, open for FOUR rounds and reported in every REPORT since —
// gates/ is the reviewer's, so the builder could not close it). Without this line the file compiles into
// the UNTAGGED build, where `scanVolumeForCanary` — which lives in a `//go:build gate` file — does not
// exist, so `just test` and `golangci-lint run ./...` were permanently RED with `undefined:
// scanVolumeForCanary`. A red that is always red is read as background noise, which is how a real one
// stops being read (docs/06, never-fired vs working).
//
// Nothing about WHAT this gate observes changes: it only ever ran under `-tags gate`, where it compiles
// exactly as before. Its substance was separately raised as `24CANARY-P1` — see the SCOPE note below.
//
// SCOPE CORRECTED 2026-08-02 (r58). Not one executable line of this gate changed; the doc comment below
// CLAIMED a scope this gate has never had, and a false claim in a gate is worth more than a false claim
// anywhere else because a gate is what the project believes instead of reading the code.
//
//	⭐ A GATE THAT OBSERVES A FIXTURE OBSERVES THE FIXTURE'S PROPERTIES. The claim in a gate's prose is
//	  not what it measures; the object it is pointed at is.
//
// WHAT IT ACTUALLY OBSERVES: one `t.TempDir()` holding a `seal.NewSealedStore` — a constructor with NO
// production caller (it is in `gates/antipattern`'s A03 zero-caller ledger; the appliance seals via
// `knowledge.OpenSealed` + `seal.SealDEKPersistent`). So this is a UNIT proof that the ephemeral sealed
// store does not leak into its own directory. That is a real property and this gate proves it.
//
// WHAT IT DOES NOT OBSERVE, and what does: the APPLIANCE's durable footprint. Every member of the
// `24SPILL`/`24STAGE` family was mission plaintext on the real volume and this gate was structurally
// incapable of seeing any of them. `gates/rest-plaintext` (`G-REST-a/b/c`, authored during TRACKB-SEAL
// Session 1) stands beside it and observes the appliance — including a live arm that boots the shipped
// binary and fires a real signed zeroize. Read that unit's CONTRACT §1 before trusting any sentence here
// about volumes.
//
// `24CANARY-P1` itself is CLOSED (operator adjudication, 2026-08-02, OPEN-FINDINGS normalization batch) —
// so this note narrows a CLAIM to the truth and changes no assertion; it does not reopen or foreclose a
// row whose status is the operator's.

package l23gate

import (
	"superconductor/services/seal"
	"testing"
)

// G-L23e — docs/02 L2.3 gate 2, AT UNIT SCOPE: write a canary, zeroize, and scan every file under the
// EPHEMERAL SEALED STORE'S OWN DIRECTORY — ZERO hits. "Don't reason about where plaintext might be; search
// for it." The scan root is this test's temp dir; it is NOT the volume, NOT the RAM scratch, and NOT the
// appliance's run directory (see the SCOPE note above — `docs/02` L2.3's word *scratch* has no referent
// here, and `gates/rest-plaintext` is where the appliance-scope half lives).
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

	// The scan: EVERY file under the store's own directory, no exceptions. NOT the volume — see SCOPE.
	hits := scanVolumeForCanary(t, dir, canary)
	if hits > 0 {
		t.Fatalf("FAIL: plaintext canary survived zeroize in %d file(s) under the sealed store's directory — docs/02 L2.3 gate 2 violated at unit scope", hits)
	}
	t.Log("G-L23e PASS: canary written, zeroized, store-directory scan (DB+WAL+all files) = ZERO plaintext " +
		"hits. UNIT SCOPE — the appliance-scope half of this property is gates/rest-plaintext.")
}
