//go:build gate && pending

// G-L23h — 24SEAL-P1 / audit F2: observe the SERVED store AT REST, not OpenSealed in isolation.
//
// G-L23f proves "if you call OpenSealed, it seals" — a PROXY for the served effect. It never observes what
// `scd main` actually opens (`knowledge.Open(.run/store.db)`, an UNSEALED store — 24WIRE-P1). This gate
// closes that gap: it provisions the store exactly as the served box does (ingest the committed grounding
// corpus through the frozen seam into the run-dir store), then scans the ON-DISK store file for known
// plaintext from the corpus. The property: a provisioned mission's data at rest must be CIPHERTEXT.
//
// STATUS TODAY: this gate REDS — the served store is plaintext (24WIRE-P1: the seal is proven as a unit but
// not wired into main). That is the correct, honest state: the gate names the real gap and will pass ONLY
// when the served provision path actually seals (OpenSealed wired into main). It is the receptacle gate the
// audit noted 24WIRE-P1 was missing — a fail-open wiring (OpenSealed then fall back to Open on error) would
// keep this RED, unlike G-L23f which would go green on the isolated call.
//
// BUILD TAG 'pending': this gate is EXPECTED-RED until 24WIRE-P1 wires the seal into the served path. It is
// deliberately NOT in the default gate/livegate green baseline (a permanently-red gate in the green suite
// would normalise red / block CI). Run it explicitly with -tags pending to DEMONSTRATE the gap; it reds on
// the real served store today and becomes the receptacle that 24WIRE-P1 must turn GREEN (also needs the
// resident embedder for ingestion). Recorded in the L2.3 CONTRACT as the known-pending served-store gate.

package l23gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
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
	// Provision the store the SERVED way: the frozen ingest seam into a run-dir-shaped store path.
	runDir := t.TempDir()
	store := filepath.Join(runDir, "store.db")
	cmd := exec.Command("sh", filepath.Join(root, "scripts", "ingest.sh"), corpus, store)
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("G-L23h: ingestion failed (needs Ollama + nomic-embed-text): %v\n%s", err, out)
	}

	// Read the ON-DISK store file as raw bytes and scan for known corpus plaintext. These strings are in
	// the committed corpus (coolant-spec.txt "QX-1187", "coolant pressure"); if the served store were
	// sealed, none would appear in the ciphertext at rest.
	raw, err := os.ReadFile(store)
	if err != nil {
		t.Fatalf("G-L23h: read store file: %v", err)
	}
	canaries := []string{"QX-1187", "coolant pressure", "designation code", "B-449"}
	var found []string
	for _, c := range canaries {
		if strings.Contains(string(raw), c) {
			found = append(found, c)
		}
	}

	if len(found) > 0 {
		t.Fatalf("G-L23h RED (EXPECTED until 24WIRE-P1): the SERVED store at rest contains PLAINTEXT %v — "+
			"`scd main` opens knowledge.Open (unsealed), so a provisioned mission's data is readable on disk. "+
			"This is the real gap 24WIRE-P1 names; G-L23f's OpenSealed-in-isolation proof does NOT cover it. "+
			"The gate goes GREEN only when the served provision path seals (OpenSealed wired into main).", found)
	}
	t.Logf("G-L23h PASS: the served store at rest is ciphertext — no corpus plaintext (%v) found in %d bytes on disk.", canaries, len(raw))
}
