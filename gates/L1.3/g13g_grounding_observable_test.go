//go:build gate && livegate

// G1.3g — 23-F2 revival: the grounding EFFECT is now exercisable against a PROVISIONED corpus.
//
// 23-F2 deferred tightening G1.3a (which accepts class:"ungrounded") because with an EMPTY store /v1/ask
// returns ungrounded HONESTLY — rejecting it would conflate "grounding broken" with "nothing to ground
// against". This gate removes that ambiguity: it ingests a small COMMITTED corpus (gates/L1.3/fixtures/
// grounding-corpus, distinctive operational facts) through the FROZEN ingestion seam (scripts/ingest.sh)
// into a store, then drives the REAL retrieval funnel and asserts the corpus is now GROUNDABLE — a query
// for a corpus fact returns the chunk that contains it, with provenance (a real citation source). Against
// THIS store, an ungrounded result would mean grounding is broken, not that the store is empty — which is
// exactly the condition 23-F2 said had to exist before the grounding effect could be exercised.
//
// LIVE: ingestion mandatorily embeds (needs the resident Nomic model), so this is //go:build gate && livegate,
// run on the box with the embedder up.

package l13

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/services/knowledge"
)

func TestG13g_GroundingObservableAgainstProvisionedCorpus(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	corpus := filepath.Join(root, "gates", "L1.3", "fixtures", "grounding-corpus")
	if _, err := os.Stat(corpus); err != nil {
		t.Fatalf("G1.3g: committed grounding corpus missing at %s: %v", corpus, err)
	}
	store := filepath.Join(t.TempDir(), "grounding.db")

	// Ingest through the FROZEN seam — the same path production provisioning uses.
	ingest := filepath.Join(root, "scripts", "ingest.sh")
	cmd := exec.Command("sh", ingest, corpus, store)
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("G1.3g: ingestion failed (needs Ollama + nomic-embed-text): %v\n%s", err, out)
	}

	s, err := knowledge.Open(store)
	if err != nil {
		t.Fatalf("G1.3g: open provisioned store: %v", err)
	}
	defer s.Close()

	// A query for a distinctive corpus fact must retrieve the chunk that contains it — grounding OBSERVABLE.
	// "QX-1187" is the primary coolant pump code, present in exactly one chunk of coolant-spec.txt.
	got, err := s.Retrieve(context.Background(), knowledge.RetrieveQuery{Text: "primary coolant pump designation code", TopK: 5})
	if err != nil {
		t.Fatalf("G1.3g: retrieve: %v", err)
	}
	if len(got) == 0 {
		t.Fatal("G1.3g FAILED: retrieval returned ZERO chunks against a NON-EMPTY provisioned corpus — grounding is broken (not empty-store). This is the 23-F2 condition made observable.")
	}

	// The grounding effect: a retrieved chunk carries the fact AND a provenance (a real citation source).
	var grounded bool
	for _, c := range got {
		if strings.Contains(c.Text, "QX-1187") {
			if c.Provenance == "" {
				t.Fatalf("G1.3g FAILED: the chunk carrying the fact has EMPTY provenance — a measured claim could not cite a source (docs/00 §27).")
			}
			if !strings.Contains(c.Provenance, "coolant-spec.txt") {
				t.Fatalf("G1.3g FAILED: the fact's chunk cites %q, not its true source coolant-spec.txt", c.Provenance)
			}
			grounded = true
		}
	}
	if !grounded {
		var ids []string
		for _, c := range got {
			ids = append(ids, c.ID[:8])
		}
		t.Fatalf("G1.3g FAILED: the fact-bearing chunk (QX-1187) was NOT retrieved for its own query — grounding does not surface the relevant chunk. Got: %v", ids)
	}
	t.Logf("G1.3g PASS: grounding OBSERVABLE — a corpus-fact query retrieves the fact-bearing chunk with its real source (coolant-spec.txt). 23-F2's grounding effect is now exercisable; ungrounded against THIS store would mean broken, not empty.")
}
