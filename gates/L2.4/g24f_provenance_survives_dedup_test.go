//go:build gate && livegate

// Gate L2.4 (f) — PROVENANCE SURVIVES DEDUP: every source document that contributed a chunk is recoverable.
// docs/02 L2.4 ("mandatory provenance", "dedup") · PROPOSAL-L2.4-GATEABLE.md §2(a),(c) · OPEN-FINDINGS 24L24-F1 (REVIEWER lane).
//
// THE DEFECT THIS EXISTS TO CATCH (measured, HIGH). Two byte-identical source documents are ingested. Dedup
// correctly collapses the duplicated CONTENT to one corpus chunk — but the surviving chunk is attributed to
// only ONE of the two source documents; the other vanishes from the store. An operator asking which documents
// assert a fact gets one when two did: an omission presented as complete, against docs/00's citations-trace-
// to-source invariant and the substrate S.6's citation accuracy is computed over. Content is genuinely
// duplicated; SOURCES are distinct facts and one is discarded (24L24-F1).
//
// WHY THIS GATE IS NOT SHAPED TO THE CODE (the reviewer's own standing objection, answered mechanically). It
// was authored from docs/02 L2.4 + PROPOSAL §2(a),(c) WITHOUT reading ingestion/*.py, and it is RED AT HEAD:
// a gate that FAILS the current implementation cannot have learned that implementation's shape (docs/03 §4).
// The recovery half below reds against the real, built pipeline today; the fix greens it.
//
// WHAT IS OBSERVED — the EFFECT on the real store, never a mechanism. The gate runs the real ingestion
// pipeline (scripts/ingest.sh, the reviewer-frozen seam — CONTRACT.md §2) over a committed fixture corpus and
// reads the result through knowledge.Retrieve (L2.5's own read primitive). It asserts recoverability by
// substring over the frozen Chunk.Provenance field — exactly the audit's `provenance LIKE '%name%'` measure —
// so it is BLIND to whether the fix accumulates provenance as a delimited string on one chunk or as a
// many-to-many join surfacing multiple rows: either greens it, the discard reds it. It never prescribes the
// schema (docs/06 §2; the 23-F1 / G1.3d token-not-effect lesson). It does NOT depend on 24L24-F2 (richer
// provenance fields) — a bare filename remaining a substring survives any locator/ingest-identity F2 adds.
//
// THREE HALVES, so a red cannot be bought cheaply (reviewer prompt §4 — both halves, always):
//   1. DEDUP PRESERVED  — the byte-identical twins still collapse to ONE corpus chunk. Buying provenance
//      recovery by DISABLING dedup (which no gate currently catches — invariant (c) is measured-not-gated)
//      would red this. GREEN at HEAD (dedup is correct at HEAD).
//   2. RECOVERY          — BOTH source filenames are recoverable from the surviving chunk's provenance. This
//      is the load-bearing half and the one that is RED AT HEAD.
//   3. ACCURACY (anti-vacuous) — a DISTINCT document's chunk is attributed to ITSELF and NOT to the twins.
//      Smearing every filename onto every chunk would pass the recovery half for the wrong reason; this reds
//      it. GREEN at HEAD (provenance is accurate at HEAD, just lossy under dedup).
//
// LIVE (//go:build gate && livegate), like g24b and gates/compute: observing ingestion's effect requires
// RUNNING ingestion, which mandatorily embeds every chunk (docs/02 L2.4 (d)), so it needs the resident
// embedder. `just gates` does NOT run this. Certify on the box:
//   go test -tags 'gate livegate' -run TestG24f ./gates/L2.4/   (or --apply-live at acceptance).
//
// OWED AT ACCEPTANCE: no mutant is authored now — the fix does not exist, so there is nothing yet to mutate
// away (the same lifecycle g24b had: authored gate-first RED, mutant written once the code greens it). When
// 24L24-F1 is fixed and this greens, the acceptance pass owes `g24f-*` mutants (e.g. revert the provenance
// accumulation → the discard returns → RED).

package l24

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/services/knowledge"
)

// Rare literals, each present exactly ONCE and in exactly one place, so FTS returns precisely the intended
// chunk and a chunk-splitting change cannot inflate the distinct-chunk count under half 1.
const (
	dedupTwinToken = "DEDUPTWIN7K2X" // in twin-a.txt AND its byte-identical copy twin-b.txt
	dedupSoloToken = "SOLOWITNESS4Q" // in solo.txt only — a distinct document
)

// ingestDedupCorpus runs the REAL pipeline over gates/L2.4/fixtures/dedup into a fresh temp store and returns
// an opened, read-only handle. It NEVER synthesises the store — the whole point is that ingestion produced it
// (the g24b / L1.3 "a livegate does not fabricate its inputs" discipline). repoRoot / retrieve are shared with
// g24b (same package).
func ingestDedupCorpus(t *testing.T) *knowledge.Store {
	t.Helper()
	root := repoRoot(t)

	ingest := filepath.Join(root, "scripts", "ingest.sh")
	if _, err := os.Stat(ingest); err != nil {
		t.Fatalf("L2.4 LIVE: the ingestion seam is missing at %s.\n"+
			"This gate runs the REAL pipeline over gates/L2.4/fixtures/dedup and reads the resulting store.\n"+
			"Until scripts/ingest.sh exists this livegate is RED — the correct state (CONTRACT.md §2).", ingest)
	}

	corpus := filepath.Join(root, "gates", "L2.4", "fixtures", "dedup")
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

// TestG24f_EveryContributingSourceRecoverable — halves 1 (dedup preserved) and 2 (recovery, RED at HEAD).
func TestG24f_EveryContributingSourceRecoverable(t *testing.T) {
	st := ingestDedupCorpus(t)

	chunks := retrieve(t, st, dedupTwinToken)

	ids := map[string]bool{}
	var provenance []string
	for _, c := range chunks {
		if !strings.Contains(c.Text, dedupTwinToken) {
			continue // FTS may surface weak matches; only the token-bearing chunk is the twins' chunk
		}
		ids[c.ID] = true
		provenance = append(provenance, c.Provenance)
	}
	if len(ids) == 0 {
		t.Fatalf("G24f FAILED: the deduped twin content did not survive ingestion — Retrieve(%q) returned no\n"+
			"chunk carrying it. Byte-identical documents must ingest and remain retrievable.", dedupTwinToken)
	}

	// HALF 1 — dedup preserved. The byte-identical twins collapse to ONE corpus chunk (docs/02 L2.4 "dedup";
	// PROPOSAL §2(c)). Recovery must not be bought by turning dedup off — no gate else catches that today.
	if len(ids) != 1 {
		t.Fatalf("G24f FAILED: expected the byte-identical twins to dedup to ONE corpus chunk, saw %d distinct\n"+
			"chunk IDs %v. Provenance recovery must accumulate onto the SURVIVING chunk, not be faked by\n"+
			"disabling dedup (PROPOSAL §2(c)).", len(ids), keysOf(ids))
	}

	// HALF 2 — recovery. BOTH contributing source documents are recoverable from the surviving chunk's
	// provenance (24L24-F1). RED AT HEAD: dedup keeps only one source's filename.
	joined := strings.Join(provenance, " | ")
	for _, want := range []string{"twin-a.txt", "twin-b.txt"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("G24f FAILED: source document %q contributed the deduped chunk but is NOT recoverable from\n"+
				"the store — provenance across the surviving chunk was: [%s]\n"+
				"Dedup collapsed the CONTENT and discarded a distinct SOURCE (24L24-F1). Every contributing source\n"+
				"document must be recoverable; chunk↔provenance is many-to-many and dedup accumulates provenance.",
				want, joined)
		}
	}
}

// TestG24f_ProvenanceStaysAccurate — half 3 (anti-vacuous). A distinct document is attributed to itself and
// NOT to the twins. A smear-all "fix" that stamps every filename onto every chunk would pass the recovery
// half for the wrong reason; this reds it. GREEN at HEAD.
func TestG24f_ProvenanceStaysAccurate(t *testing.T) {
	st := ingestDedupCorpus(t)

	chunks := retrieve(t, st, dedupSoloToken)

	matched := false
	for _, c := range chunks {
		if !strings.Contains(c.Text, dedupSoloToken) {
			continue
		}
		matched = true
		if !strings.Contains(c.Provenance, "solo.txt") {
			t.Fatalf("G24f FAILED (anti-vacuous): the solo document's chunk does not carry its own provenance\n"+
				"(got %q). Mandatory provenance is broken.", c.Provenance)
		}
		for _, foreign := range []string{"twin-a.txt", "twin-b.txt"} {
			if strings.Contains(c.Provenance, foreign) {
				t.Fatalf("G24f FAILED (anti-vacuous): the solo document's chunk (provenance %q) is falsely\n"+
					"attributed to %q. Recovery must ACCUMULATE per contributing source, never SMEAR every filename\n"+
					"onto every chunk — that would pass the recovery half for the wrong reason.", c.Provenance, foreign)
			}
		}
	}
	if !matched {
		t.Fatalf("G24f FAILED (anti-vacuous): the solo fixture was not retrievable — Retrieve(%q) returned no\n"+
			"chunk carrying it. A well-formed document must survive ingestion, or half 2 is untrustworthy.",
			dedupSoloToken)
	}
}

func keysOf(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
