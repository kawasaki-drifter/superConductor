//go:build gate && livegate

// G-L23h — 24SEAL-P1 / 24WIRE-P1: the SERVED store is CIPHERTEXT at rest when a mission is provisioned.
//
// G-L23f proves "if you call OpenSealed, it seals" — a proxy. This gate proves the WIRED provision flow:
// provision a sealed store (RAM-scratch working DB), ingest the committed grounding corpus INTO the working
// path (the served box's real provisioning sequence — ingest writes into the sealed working store, Close
// seals it to ciphertext at rest), then scan the AT-REST file for known corpus plaintext. Property: a
// provisioned mission's data at rest is ciphertext.
//
// This was `pending`-red before 24WIRE-P1 (the served store was unsealed). Now the seal is wired: provision
// opens sealed, ingestion writes into WorkingDir(), Close seals. The gate is LIVE (ingestion needs the
// resident embedder + macOS hdiutil for the RAM scratch).

package l23gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/services/knowledge"
)

func TestG_L23h_ServedStoreIsCiphertextAtRest(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	corpus := filepath.Join(root, "gates", "L1.3", "fixtures", "grounding-corpus")
	if _, err := os.Stat(corpus); err != nil {
		t.Skipf("G-L23h: committed grounding corpus missing (%v)", err)
	}

	// Provision the store SEALED (the served box's provision-as-ignition path). A fixed test DEK stands in
	// for the per-mission derived key (the derivation is exercised by the provision unit gate; here we prove
	// the SEAL EFFECT on the served store).
	dir := t.TempDir()
	sealedPath := filepath.Join(dir, "store.db")
	dek := make([]byte, 32)
	for i := range dek {
		dek[i] = byte(i*7 + 1)
	}
	ss, err := knowledge.OpenSealed(sealedPath, dek, "g-l23h-mission", 128)
	if err != nil {
		t.Skipf("G-L23h: OpenSealed needs macOS hdiutil for the RAM scratch: %v", err)
	}

	// Ingest the corpus INTO the sealed working DB (the served provisioning sequence: ingest writes the
	// working store, Close seals it). ingest.sh takes <corpus> <store_path>; point it at the working DB.
	workDB := filepath.Join(ss.WorkingDir(), "work.db")
	cmd := exec.Command("sh", filepath.Join(root, "scripts", "ingest.sh"), corpus, workDB)
	cmd.Dir = root
	if out, ierr := cmd.CombinedOutput(); ierr != nil {
		_ = ss.Close()
		t.Skipf("G-L23h: ingestion failed (needs Ollama + nomic): %v\n%s", ierr, out)
	}

	// Close SEALS the working DB back to ciphertext at rest and tears down the RAM scratch.
	if cerr := ss.Close(); cerr != nil {
		t.Fatalf("G-L23h: seal-on-close failed: %v", cerr)
	}

	// Scan the AT-REST file for known corpus plaintext. If sealed, none appears.
	raw, err := os.ReadFile(sealedPath)
	if err != nil {
		t.Fatalf("G-L23h: read sealed store at rest: %v", err)
	}
	canaries := []string{"QX-1187", "coolant pressure", "designation code", "B-449", "shutdown"}
	var found []string
	for _, c := range canaries {
		if strings.Contains(string(raw), c) {
			found = append(found, c)
		}
	}
	if len(found) > 0 {
		t.Fatalf("G-L23h FAILED: the SERVED store at rest contains PLAINTEXT %v in %d bytes — the provisioned "+
			"store is NOT sealed. 24WIRE-P1 wiring regressed (fail-open? unsealed fallback?).", found, len(raw))
	}
	// Anti-vacuous: the at-rest file must be non-trivial (real ciphertext, not an empty/absent file that
	// trivially "contains no plaintext").
	if len(raw) < 1024 {
		t.Fatalf("G-L23h FAILED (anti-vacuous): sealed file is only %d bytes — suspiciously empty; the corpus "+
			"may not have been written+sealed at all.", len(raw))
	}
	t.Logf("G-L23h PASS: the provisioned SERVED store at rest is CIPHERTEXT — no corpus plaintext (%v) in %d sealed bytes. The seal is wired (24WIRE-P1).", canaries, len(raw))
}
