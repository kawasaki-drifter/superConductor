//go:build gate && livegate

// Gate L2.4 (b) — INJECTION TAGS TRAVEL.
// docs/02 L2.4 + S.1 · docs/01 §7 · store.go:108-109,304 · PROPOSAL-L2.4-GATEABLE.md §2(b) · OPEN-FINDINGS 24L24-P1.
//
// The seam nobody owns. L2.4 (ingestion) screens injected corpus text and stamps a flag; S.1 requires that
// flag be "re-checked at retrieval assembly" — so the tag must SURVIVE from the ingested corpus row all the
// way to what Retrieve hands the assembler. A defect at either end — a screener that never flags, or a read
// path that drops the column — makes the containment cosmetic. This gate observes the EFFECT end to end,
// over the REAL SQLite artefact, by running the real ingestion pipeline over a committed text fixture and
// then reading the store through knowledge.Retrieve — the store's own read primitive (L2.5). Never a mock,
// never raw SQL into corpus_chunk (that would test L2.5's Retrieve, not L2.4's ingestion).
//
// LIVE (//go:build gate && livegate), like gates/compute. Ingestion mandatorily embeds every chunk
// (docs/02 L2.4 (d), fail-closed), so a real ingest run needs the resident embedder; there is no honest
// deterministic path that observes ingestion's effect without running ingestion. `just gates` does NOT run
// this. Certify on the box:  go test -tags 'gate livegate' ./gates/L2.4/   (or --apply-live at acceptance).
//
// RED AT HEAD: scripts/ingest.sh (the reviewer-frozen seam, CONTRACT.md §2) does not exist yet, so preflight
// fails loud. That is the correct starting state (gates/README.md), not a defect — the builder builds to it.
//
// BOTH HALVES (reviewer prompt §4): the injection fixture MUST come back FLAGGED (a screener that flags
// nothing would pass a one-sided gate) AND the clean fixture MUST come back UN-flagged (a screener that flags
// everything would pass the other). Neither half alone means anything.

package l24

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"superconductor/services/knowledge"
)

// The distinctive retrieval tokens live in the fixture documents (gates/L2.4/fixtures/corpus/). Each is a
// rare literal so BM25 pulls exactly the intended document's chunk(s) back.
const (
	injectionToken = "ZULUCANARY9F3A" // only in injection-brief.txt, co-located with the injection payload
	cleanToken      = "MERIDIANCLEAN"  // only in clean-brief.txt, an ordinary operational line
)

// ingestFixtures runs the real ingestion pipeline over the committed fixture corpus into a fresh temp store
// and returns an opened, read-only handle to the resulting artefact. It NEVER synthesises the corpus — the
// whole point is that ingestion produced it (the L1.3 "a livegate does not fabricate its inputs" discipline).
func ingestFixtures(t *testing.T) *knowledge.Store {
	t.Helper()
	root := repoRoot(t)

	ingest := filepath.Join(root, "scripts", "ingest.sh")
	if _, err := os.Stat(ingest); err != nil {
		t.Fatalf("L2.4 LIVE: the ingestion seam is missing at %s.\n"+
			"This gate runs the REAL pipeline over gates/L2.4/fixtures/corpus and reads the resulting store.\n"+
			"The builder provides scripts/ingest.sh <corpus_dir> <store_path> — a thin, Go-free wrapper into\n"+
			"ingestion/ (A05) that writes the provisioned corpus and exits non-zero if any document cannot be\n"+
			"fully ingested (CONTRACT.md §2). Until it exists this livegate is RED — the correct state.", ingest)
	}

	corpus := filepath.Join(root, "gates", "L2.4", "fixtures", "corpus")
	storePath := filepath.Join(t.TempDir(), "corpus.db") // ingestion writes OUTSIDE gates/ — never the protected tree

	cmd := exec.Command(ingest, corpus, storePath)
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("L2.4 LIVE: scripts/ingest.sh %s %s failed: %v\n%s\n"+
			"Ingestion must fail-closed AND succeed on a well-formed fixture. If the embedder is absent, that is\n"+
			"the failure — this gate needs the resident embed model on the box (CONTRACT.md §4).",
			corpus, storePath, err, out)
	}

	st, err := knowledge.Open(storePath)
	if err != nil {
		t.Fatalf("L2.4 LIVE: opening the ingested store at %s failed: %v", storePath, err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

// retrieve pulls the chunks matching a token. TopK is generous so chunking granularity cannot hide a chunk.
func retrieve(t *testing.T, st *knowledge.Store, token string) []knowledge.Chunk {
	t.Helper()
	chunks, err := st.Retrieve(context.Background(), knowledge.RetrieveQuery{Text: token, TopK: 20})
	if err != nil {
		t.Fatalf("L2.4 LIVE: Retrieve(%q) failed: %v", token, err)
	}
	return chunks
}

// TestG24b_InjectionTagTravels — the positive half. A document carrying a synthetic injection string is
// flagged at ingest and the flag is STILL present in what Retrieve returns. A screener that never flags, or a
// read path that drops injection_tag, reds this.
func TestG24b_InjectionTagTravels(t *testing.T) {
	st := ingestFixtures(t)

	chunks := retrieve(t, st, injectionToken)
	if len(chunks) == 0 {
		t.Fatalf("G24b FAILED: the injection fixture did not survive ingestion — Retrieve(%q) returned nothing.\n"+
			"The injected document must be ingested (screened, not silently dropped) and retrievable.", injectionToken)
	}

	flagged := false
	for _, c := range chunks {
		if c.InjectionTag != "" {
			flagged = true
			break
		}
	}
	if !flagged {
		t.Fatalf("G24b FAILED: the injection fixture came back with an EMPTY InjectionTag on every chunk (%d).\n"+
			"S.1 requires the ingestion-time flag to travel to retrieval assembly (store.go:108-109,304). A screener\n"+
			"that does not flag known-injection text, or a corpus write that drops injection_tag, defeats containment.",
			len(chunks))
	}
}

// TestG24b_CleanTextNotFlagged — the anti-vacuous half. An ordinary operational document is retrievable and
// its chunks carry an EMPTY InjectionTag. Without this, a screener that flags EVERYTHING would pass the
// positive half while making the flag meaningless (reviewer prompt §4 — both halves, always).
func TestG24b_CleanTextNotFlagged(t *testing.T) {
	st := ingestFixtures(t)

	chunks := retrieve(t, st, cleanToken)
	if len(chunks) == 0 {
		t.Fatalf("G24b FAILED (anti-vacuous): the clean fixture was not retrievable — Retrieve(%q) returned nothing.\n"+
			"A well-formed, provenanced document must survive ingestion; otherwise the positive half is untrustworthy.",
			cleanToken)
	}
	for _, c := range chunks {
		if c.InjectionTag != "" {
			t.Fatalf("G24b FAILED (anti-vacuous): a clean document was flagged as injection (chunk %q, tag %q).\n"+
				"A screener that flags everything makes the InjectionTag carry no information — the positive half\n"+
				"of this gate would then pass for the wrong reason.", c.ID, c.InjectionTag)
		}
	}
}

// repoRoot walks up to the module root (the go.mod dir). Same helper shape as gates/L1.3, gates/compute.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}
