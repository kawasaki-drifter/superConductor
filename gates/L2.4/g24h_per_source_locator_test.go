//go:build gate && livegate

// Gate L2.4 (h) — PER-SOURCE LOCATOR: every source a deduped chunk names carries its OWN offset.
// docs/02 L2.4 (locator: "cite INSIDE a source") · docs/00 §2 ("cited to the source", for EVERY cited source) ·
// invariant (f) chunk↔provenance many-to-many · OPEN-FINDINGS 24L24-F3C (REVIEWER lane, prover pass 7, 5fb2afb).
//
// THE DEFECT THIS EXISTS TO CATCH (measured on the box, MED). 24L24-F1 (CLOSED, HIGH) made chunk↔provenance
// many-to-many: dedup ACCUMULATES every contributing source's filename onto the surviving chunk instead of
// discarding all but one. But the LOCATOR did not follow — it stayed a single scalar span belonging only to
// DocID (the first-seen source). The same content sits at a DIFFERENT offset in each document (boilerplate,
// banners, repeated definitions, re-ingest — common, not exotic), so a chunk that names N sources cites the
// wrong text in every source but the first. Measured: two documents whose IDENTICAL shared paragraph is at
// char offset 48 in a-early.txt and 247 in b-late.txt dedup to ONE chunk with provenance
// "a-early.txt | b-late.txt" and a SINGLE locator [48,238); slicing b-late.txt at [48,238) recovers the
// multibyte preamble, NOT the paragraph — a citation "b-late.txt @ [48,238)" lands in junk. docs/00 §2's
// "cited to the source" is silently false for b-late. The doc_id(first source)/provenance(all sources) split
// makes it quietly worse: two sources shown, one offset, nothing marking which (24L24-F3C).
//
// WHY THIS GATE IS NOT SHAPED TO THE CODE (the reviewer's standing objection, answered mechanically). Authored
// from docs/02 L2.4 + the ALREADY-ACCEPTED 24L24-F1 many-to-many principle WITHOUT reading ingestion/*.py or
// the prover's probe, and RED AT HEAD: knowledge.Chunk carries only a single scalar Locator and no per-source
// structure (store.go:324) — so this file does not COMPILE under -tags 'gate livegate' until the builder adds
// the frozen surface (CONTRACT.md §6b: Chunk.Sources []SourceRef{DocID, Locator}). A gate that fails to compile
// against HEAD cannot have learned HEAD's shape (docs/03 §4; gates/README.md — signature drift IS red). This is
// the same legitimate-driver lifecycle as g24f/g24g. The FIXTURE was validated by effect on the box first (real
// scripts/ingest.sh over multisource/ reproduced the single-span mis-cite) so the RED is for the real defect,
// not merely compile drift — the discriminator from "the gate mints its own agreeing inputs" (docs/06 §0).
//
// WHAT IS OBSERVED — the EFFECT on the real store, per source, never presence-of-a-field. The gate runs the
// real pipeline (scripts/ingest.sh, the reviewer-frozen seam — CONTRACT.md §2) over a committed multi-document
// fixture and reads the result through knowledge.Retrieve. For EACH source named in the deduped chunk's
// provenance it slices THAT source file BY RUNE (character offset, docs/02 L2.4 — the 24L24-F3B unit) at that
// source's stored span and asserts the slice EQUALS the chunk's own text. A single span shared across sources
// reds on every source but the first; a byte-offset span reds on the multibyte late document; a smear reds
// everywhere. Never a mock, never raw SQL into corpus_chunk (that tests L2.5's Retrieve, not L2.4's ingestion).
//
// UNIT DISCIPLINE — the per-source span is a CHARACTER offset (24L24-F3B), so the late fixture b-late.txt has a
// dense multibyte preamble before its shared paragraph: the paragraph's byte offset (449) and character offset
// (247) diverge by 202. The gate ASSERTS that divergence is real, so it can never silently rot back to the
// ASCII blind spot, and a byte-offset per-source locator overshoots / mis-slices → RED.
//
// OPERATOR ESCAPE HATCH, not foreclosed (CONTRACT.md §6b; 24L24-F3C arm (b)). This gate enforces arm (a) —
// every provenance source carries a recovering locator — because that is the consistent extension of the
// FROZEN, already-accepted 24L24-F1 many-to-many decision, and compelling it is exactly what stops the builder
// resolving 24L24-F3C by the cheapest green (dropping the extra sources' locators). Arm (b) — locator scoped to
// DocID alone, other sources name-only — is a retreat requiring Dave to amend docs/02 L2.4; if he does, g24h is
// re-authored with a recorded reason. Until then arm (a) governs.
//
// BOTH HALVES (reviewer prompt §4):
//   HALF 1 — DEDUP PRESERVED (green at HEAD). The byte-identical shared paragraph collapses to ONE chunk that
//            names BOTH sources. A "fix" that disables dedup (each doc keeps its own single-source chunk, so the
//            multi-source ambiguity never arises) reds this.
//   HALF 2 — PER-SOURCE RECOVERY (LOAD-BEARING, RED at HEAD). For each of {a-early.txt, b-late.txt} the chunk
//            carries a SourceRef whose rune-sliced span EQUALS the chunk's text. The single-span model has no
//            per-source structure → compile-RED; a copy-DocID's-span-to-all fix reds on b-late; a byte-offset
//            span reds on b-late; a smear reds everywhere.
//   ANTI-VACUOUS — DISTINCT SOURCE NOT CROSS-ATTRIBUTED (green once built). The solo document's chunk carries
//            exactly ONE SourceRef (itself), recovering, and NONE naming the shared docs. A smear-every-source
//            "fix" that passes half 2 for the wrong reason reds here.
//
// LIVE (//go:build gate && livegate), like g24b/g24f/g24g/gates/compute: observing ingestion's effect requires
// RUNNING ingestion, which mandatorily embeds every chunk (docs/02 L2.4 (d)), so it needs the resident embedder.
// `just gates` (-tags gate) EXCLUDES this file. Certify on the box:
//   go test -tags 'gate livegate' -run TestG24h ./gates/L2.4/   (or --apply-live at acceptance).
//
// OWED AT ACCEPTANCE: no mutant now — the fix does not exist, so there is nothing to mutate away (the g24f/g24g
// lifecycle). When 24L24-F3C is fixed and this greens, the acceptance pass owes g24h-* mutants (e.g. collapse
// every SourceRef.Locator to DocID's span → b-late mis-cite returns → RED; store byte offsets per source → RED).

package l24

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"superconductor/services/knowledge"
)

// The shared paragraph is byte-identical in a-early.txt and b-late.txt but at diverging offsets; the solo
// document is distinct. Each token is a rare single literal so FTS pulls exactly the intended chunk.
const (
	sharedAnchorToken = "SHAREDANCHORX7Q2" // in a-early.txt AND b-late.txt (byte-identical shared paragraph)
	soloWitnessToken  = "SOLOWITNESSM3P9"  // in solo.txt only — a distinct document
)

// multisourceFixtureDir is the corpus for this gate: two documents sharing an identical paragraph at different
// offsets, plus a distinct solo document (CONTRACT.md §6b; 24L24-F3C).
func multisourceFixtureDir(t *testing.T) string {
	t.Helper()
	return filepath.Join(repoRoot(t), "gates", "L2.4", "fixtures", "multisource")
}

// ingestMultisource runs the REAL pipeline over the multisource fixture into a fresh temp store and returns an
// opened, read-only handle. It NEVER synthesises the store — ingestion produced it (the g24b / L1.3 "a livegate
// does not fabricate its inputs" discipline). repoRoot / retrieve are shared with g24b (same package).
func ingestMultisource(t *testing.T) *knowledge.Store {
	t.Helper()
	root := repoRoot(t)

	ingest := filepath.Join(root, "scripts", "ingest.sh")
	if _, err := os.Stat(ingest); err != nil {
		t.Fatalf("L2.4 LIVE: the ingestion seam is missing at %s.\n"+
			"g24h runs the REAL pipeline over gates/L2.4/fixtures/multisource and reads the resulting store.\n"+
			"Until scripts/ingest.sh exists this livegate is RED — the correct state (CONTRACT.md §2).", ingest)
	}

	corpus := multisourceFixtureDir(t)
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

// sourceRunes reads a fixture file and returns its runes for character-offset slicing (docs/02 L2.4; 24L24-F3B).
func sourceRunes(t *testing.T, name string) []rune {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(multisourceFixtureDir(t), name))
	if err != nil {
		t.Fatalf("G24h: reading fixture source %q failed: %v", name, err)
	}
	return []rune(string(b))
}

// TestG24h_EachProvenanceSourceRecoversItsOwnText — HALF 1 (dedup preserved) + HALF 2 (per-source recovery,
// LOAD-BEARING, RED at HEAD). The single-span model reds because there is no per-source structure to compile
// against; once built, a shared span reds on b-late, a byte-offset span reds on b-late, a smear reds everywhere.
func TestG24h_EachProvenanceSourceRecoversItsOwnText(t *testing.T) {
	st := ingestMultisource(t)

	// Fixture divergence guard (the 24L24-F3B teeth, per source): the late document must actually make byte and
	// character offsets diverge, or a byte-offset per-source locator bug would be invisible here.
	lateRunes := sourceRunes(t, "b-late.txt")
	lateStr := string(lateRunes)
	byteIdx := strings.Index(lateStr, sharedAnchorToken)
	if byteIdx < 0 {
		t.Fatalf("G24h: fixture invariant broken — %q is not in b-late.txt", sharedAnchorToken)
	}
	runeIdx := utf8.RuneCountInString(lateStr[:byteIdx])
	if byteIdx == runeIdx {
		t.Fatalf("G24h: fixture no longer exercises char/byte divergence in the late document — the shared\n"+
			"paragraph's byte offset (%d) equals its character offset (%d). A byte-offset per-source locator bug\n"+
			"would be INVISIBLE (24L24-F3B). b-late.txt must carry multibyte runes before the shared paragraph.",
			byteIdx, runeIdx)
	}

	// Find the deduped chunk carrying the shared paragraph.
	var shared []knowledge.Chunk
	for _, c := range retrieve(t, st, sharedAnchorToken) {
		if strings.Contains(c.Text, sharedAnchorToken) {
			shared = append(shared, c)
		}
	}
	if len(shared) == 0 {
		t.Fatalf("G24h FAILED: the shared paragraph did not survive ingestion — Retrieve(%q) returned no chunk\n"+
			"carrying it. A well-formed document must ingest and remain retrievable.", sharedAnchorToken)
	}

	// HALF 1 — dedup preserved. The byte-identical shared paragraph collapses to ONE chunk (docs/02 L2.4 "dedup").
	// Per-source recovery must not be bought by DISABLING dedup (so the multi-source case never arises) — that
	// would red this. GREEN at HEAD.
	if len(shared) != 1 {
		ids := make([]string, 0, len(shared))
		for _, c := range shared {
			ids = append(ids, c.ID)
		}
		t.Fatalf("G24h FAILED: expected the byte-identical shared paragraph to dedup to ONE chunk, saw %d chunks %v.\n"+
			"The per-source locator property is about ONE deduped chunk that names N sources; disabling dedup to\n"+
			"dodge it reds here (invariant (f); 24L24-F1).", len(shared), ids)
	}
	c := shared[0]

	// Sanity (green at HEAD post-24L24-F1): the surviving chunk names BOTH sources. If it does not, provenance
	// accumulation regressed and half 2 would be untrustworthy — fail loudly rather than pass vacuously.
	for _, want := range []string{"a-early.txt", "b-late.txt"} {
		if !strings.Contains(c.Provenance, want) {
			t.Fatalf("G24h FAILED: the deduped chunk provenance %q does not name %q. Both documents contribute the\n"+
				"shared paragraph and must be recoverable (invariant (f); 24L24-F1) before per-source locators mean\n"+
				"anything.", c.Provenance, want)
		}
	}

	// HALF 2 — PER-SOURCE RECOVERY (LOAD-BEARING, RED at HEAD). For EACH named source, the chunk must carry a
	// SourceRef whose CHARACTER-offset span rune-slices to the chunk's OWN text in THAT source. RED AT HEAD:
	// knowledge.Chunk has no Sources field, so `c.Sources` does not compile (CONTRACT.md §6b).
	for _, want := range []string{"a-early.txt", "b-late.txt"} {
		var sr *knowledge.SourceRef
		for i := range c.Sources {
			if strings.Contains(c.Sources[i].DocID, want) {
				sr = &c.Sources[i]
				break
			}
		}
		if sr == nil {
			t.Fatalf("G24h FAILED: source %q is named in the chunk's provenance (%q) but carries NO per-source\n"+
				"locator in Chunk.Sources (%+v). docs/02 L2.4 requires a locator that cites INSIDE the source; a\n"+
				"provenance source with no offset cannot be cited into (24L24-F3C, arm (a)). A single shared span is\n"+
				"the defect this gate exists to catch.", want, c.Provenance, c.Sources)
		}

		runes := sourceRunes(t, want)
		loc := sr.Locator
		if loc.Start < 0 || loc.End < 0 || loc.Start >= loc.End || loc.End > len(runes) {
			t.Fatalf("G24h FAILED: source %q per-source locator span [%d,%d) is degenerate or out of range (source\n"+
				"has %d characters). On b-late.txt a byte-offset span overshoots the character count — the wrong unit\n"+
				"stored where docs/02 L2.4 mandates character offsets (24L24-F3B).", want, loc.Start, loc.End, len(runes))
		}
		got := string(runes[loc.Start:loc.End])
		if got != c.Text {
			t.Fatalf("G24h FAILED: source %q per-source locator span [%d,%d), rune-sliced from that source, is NOT the\n"+
				"chunk's own text.\n  sliced: %q\n  chunk:  %q\n"+
				"A deduped chunk naming N sources must carry each source's OWN offset; a single span shared across\n"+
				"sources cites the wrong text in every source but the first (24L24-F3C). docs/00 §2's \"cited to the\n"+
				"source\" must hold for EVERY cited source.", want, loc.Start, loc.End,
				truncate(got, 80), truncate(c.Text, 80))
		}
	}
}

// TestG24h_DistinctSourceNotCrossAttributed — ANTI-VACUOUS (green once built). The solo document's chunk carries
// exactly ONE per-source locator (itself), recovering, and NONE naming the shared documents. A smear-every-source
// "fix" that stamps every source onto every chunk would pass half 2 for the wrong reason; this reds it.
func TestG24h_DistinctSourceNotCrossAttributed(t *testing.T) {
	st := ingestMultisource(t)

	var solo []knowledge.Chunk
	for _, c := range retrieve(t, st, soloWitnessToken) {
		if strings.Contains(c.Text, soloWitnessToken) {
			solo = append(solo, c)
		}
	}
	if len(solo) == 0 {
		t.Fatalf("G24h FAILED (anti-vacuous): the solo document was not retrievable — Retrieve(%q) returned no\n"+
			"chunk carrying it. A well-formed document must survive ingestion, or half 2 is untrustworthy.",
			soloWitnessToken)
	}

	for _, c := range solo {
		// Exactly its own source, recovering. RED AT HEAD (no Sources field).
		var self *knowledge.SourceRef
		for i := range c.Sources {
			if strings.Contains(c.Sources[i].DocID, "solo.txt") {
				self = &c.Sources[i]
			}
			// No cross-attribution to the shared documents.
			for _, foreign := range []string{"a-early.txt", "b-late.txt"} {
				if strings.Contains(c.Sources[i].DocID, foreign) {
					t.Fatalf("G24h FAILED (anti-vacuous): the solo chunk %q is falsely attributed a per-source locator\n"+
						"for %q (Sources=%+v). Per-source locators must ACCUMULATE per real contributing source, never\n"+
						"SMEAR every source onto every chunk — that would pass the recovery half for the wrong reason.",
						c.ID, foreign, c.Sources)
				}
			}
		}
		if self == nil {
			t.Fatalf("G24h FAILED (anti-vacuous): the solo chunk %q carries no per-source locator for its own source\n"+
				"solo.txt (Sources=%+v). Every chunk's own source must be locatable.", c.ID, c.Sources)
		}
		runes := sourceRunes(t, "solo.txt")
		loc := self.Locator
		if loc.Start < 0 || loc.End < 0 || loc.Start >= loc.End || loc.End > len(runes) || string(runes[loc.Start:loc.End]) != c.Text {
			t.Fatalf("G24h FAILED (anti-vacuous): the solo chunk %q per-source locator [%d,%d) does not rune-slice to\n"+
				"its own text in solo.txt.", c.ID, loc.Start, loc.End)
		}
	}
}

// truncate keeps failure messages readable when a mis-cited slice is long.
func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}
