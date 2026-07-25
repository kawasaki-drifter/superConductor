//go:build gate && livegate

// Gate L2.4 (g) — LOCATOR + INGEST IDENTITY: the two provenance fields docs/02 L2.4 mandates that g24f does
// not cover.
// docs/02 L2.4 (amended 2026-07-24: "mandatory provenance" = source + locator + ingest identity) ·
// docs/00 §2 ("cited to the source", "every line is cited or says UNKNOWN") · OPEN-FINDINGS 24L24-F3 (REVIEWER lane).
//
// THE GAP THIS EXISTS TO CLOSE (measured, MED). docs/02 L2.4 was amended so "mandatory provenance" means
// three fields per retained chunk: (1) SOURCE — the contributing documents, gated by g24f — plus (2) LOCATOR:
// a character-offset span (text) / page (paginated) that points INSIDE the source, "enough to cite inside a
// source, not merely name it"; and (3) INGEST IDENTITY: the provisioning-run id and timestamp that admitted
// the chunk. Only source is gated. Without a locator a citation names a document but cannot point into it, so
// docs/00 §2's "cited to the source" is false for a report line; without ingest identity the corpus cannot say
// when or by which run a chunk entered. Decided-but-ungated is the docs/04 #15 shape — an unmanned builder
// extending ingestion has nothing compelling it to populate them, so it won't.
//
// WHY THIS GATE IS NOT SHAPED TO THE CODE (the reviewer's standing objection, answered mechanically). It is
// authored from docs/02 L2.4 + docs/00 §2 WITHOUT reading ingestion/*.py, and it is RED AT HEAD: the current
// pipeline stores NEITHER field — knowledge.Chunk carries only {ID,DocID,Text,Provenance,InjectionTag}
// (store.go:305) — so this file does not even COMPILE under -tags 'gate livegate' until the builder adds the
// frozen surface (CONTRACT.md §6a). A gate that fails to compile against HEAD cannot have learned HEAD's shape
// (docs/03 §4; gates/README.md — signature drift IS red). Once the fields exist but are mis-populated the
// EFFECT halves below red; the honest pipeline greens them. (This is the same legitimate-driver lifecycle as
// g24f: RED-at-HEAD is the discriminator from the shaped-to-code disease.)
//
// WHAT IS OBSERVED — the EFFECT on the real store, never presence-of-a-field. The gate runs the real
// ingestion pipeline (scripts/ingest.sh, the reviewer-frozen seam — CONTRACT.md §2) over a committed fixture
// and reads the result through knowledge.Retrieve (L2.5's own read primitive). It never trusts that a locator
// field is merely POPULATED — it slices the real source BY THE STORED UNIT (character offset / rune, docs/02
// L2.4) and asserts the sliced text is the chunk's OWN text and brackets the marker (a locator that points at
// the wrong place, at the whole document degenerately, or in the wrong unit, reds). It never trusts that an
// ingest-id is merely non-empty — it ingests the SAME corpus in two separate runs and asserts the two runs
// carry DIFFERENT ids (a hardcoded constant reds), and that the timestamp falls in the wall-clock window of
// the run that produced it (a frozen literal reds). Never a mock, never raw SQL into corpus_chunk (that would
// test L2.5's Retrieve, not L2.4's ingestion) — CONTRACT.md §1.
//
// UNIT DISCIPLINE — the 24L24-F3B fix (prover pass 6, 2026-07-25; re-authored at acceptance, REVIEW-24L24-F3B).
// docs/02 L2.4 mandates a CHARACTER-offset span; ingest.py stores Python str indices (character offsets). The
// ORIGINAL g24g read the source as bytes and byte-sliced src[Start:End] — identical to character slicing on
// ASCII, WRONG on any UTF-8 document with non-ASCII before the chunk (the prover measured a 35-byte mis-cite
// on a multilingual doc; the gate was green only because its fixture was near-ASCII, so char offset == byte
// offset by construction — the "gate mints its own agreeing inputs" shape, docs/06 §0). This version slices
// by RUNE and asserts the sliced text EQUALS the chunk's own text (ingest.py's own promise
// text[start:end]==chunk_text), and the fixture (located.txt) now carries a dense multibyte block before the
// marker so byte-offset and character-offset DIVERGE by hundreds of positions — the gate itself asserts that
// divergence, so it can never silently regress to the ASCII blind spot. Storage was RIGHT; the GATE was wrong.
//
// BOTH HALVES, per field (reviewer prompt §4):
//   LOCATOR — positive: the stored span brackets the marker's real CHARACTER offset in the source.
//             anti-vacuous, load-bearing: the rune-sliced span EQUALS the chunk's own text — so a smear like
//             (0, len) (whole doc != chunk text), a degenerate empty span (P,P), or a byte-offset span on this
//             multibyte fixture (wrong region / overshoots the rune count) all red.
//   INGEST  — positive: every chunk carries a non-empty id and an in-window timestamp (RED at HEAD pre-build).
//             anti-vacuous: two independent runs carry DIFFERENT ids — a constant "unknown" would pass the
//             non-empty half while carrying no run information; this reds it.
//
// "REFUSED, NOT STORED UNLABELLED" (docs/02 L2.4) is observed POSITIVELY here: every chunk Retrieve returns
// must carry a valid locator and a non-empty ingest identity — an unlabelled chunk surfacing at all reds the
// gate. The format-level refusal (a source that genuinely cannot yield a locator — e.g. a corrupt PDF page) is
// a paginated/binary concern and stays LIVE with OCR/Whisper (CONTRACT.md §4); the text path always can supply
// all three, so there is no honest deterministic "cannot supply" fixture to contrive.
//
// LIVE (//go:build gate && livegate), like g24b/g24f/gates/compute: observing ingestion's effect requires
// RUNNING ingestion, which mandatorily embeds every chunk (docs/02 L2.4 (d)), so it needs the resident
// embedder. `just gates` (-tags gate) EXCLUDES this file and stays green. Certify on the box:
//   go test -tags 'gate livegate' -run TestG24g ./gates/L2.4/   (or --apply-live at acceptance).
//
// MUTANTS (acceptance pass, gates/L2.4/mutants/, certified via `--apply-live gates/L2.4`):
//   g24g-byte-offset-locator     — ingest.py stores BYTE offsets instead of character offsets. On this
//                                  multibyte fixture the span slices the WRONG runes / overshoots the rune
//                                  count → LocatorPointsInsideSource RED. (This is 24L24-F3B reproduced as a
//                                  shippable bug; it would be INVISIBLE on the old ASCII fixture — the reason
//                                  the fixture had to change.)
//   g24g-smear-locator-full-doc  — ingest.py stores (0, len(text)) for every chunk. The rune-slice is the
//                                  whole document, != the chunk's own text → LocatorPointsInsideSource RED.
//   g24g-constant-ingest-id      — ingest.py stamps a constant id. Two runs share it → IngestIdentity RED.
//   g24g-frozen-timestamp        — ingest.py stamps a frozen literal time. Out of window → IngestIdentity RED.

package l24

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"superconductor/services/knowledge"
)

// locatorMarker is present exactly once, at a NON-ZERO offset, in gates/L2.4/fixtures/provenance/located.txt.
const locatorMarker = "LOCATORPROBE8H4K"

// provenanceFixtureDir is the single-document corpus for this gate. One document, so every chunk maps to it
// without needing a DocID→file table, and the gate can slice the source bytes directly to check the locator.
func provenanceFixtureDir(t *testing.T) string {
	t.Helper()
	return filepath.Join(repoRoot(t), "gates", "L2.4", "fixtures", "provenance")
}

// ingestProvenance runs the REAL pipeline over the provenance fixture into a fresh temp store and returns an
// opened handle plus the wall-clock window [before, after] that brackets the run — the ingest timestamp the
// pipeline stamps MUST fall inside it. It never synthesises the store (the g24b / L1.3 "a livegate does not
// fabricate its inputs" discipline). Mirrors ingestFixtures (g24b) but bracketed for the timestamp assertion;
// kept local so g24b/g24f stay frozen.
func ingestProvenance(t *testing.T) (st *knowledge.Store, before, after time.Time) {
	t.Helper()
	root := repoRoot(t)

	ingest := filepath.Join(root, "scripts", "ingest.sh")
	if _, err := os.Stat(ingest); err != nil {
		t.Fatalf("L2.4 LIVE: the ingestion seam is missing at %s.\n"+
			"g24g runs the REAL pipeline over gates/L2.4/fixtures/provenance and reads the resulting store.\n"+
			"Until scripts/ingest.sh exists this livegate is RED — the correct state (CONTRACT.md §2).", ingest)
	}

	corpus := provenanceFixtureDir(t)
	storePath := filepath.Join(t.TempDir(), "corpus.db") // ingestion writes OUTSIDE gates/ — never the protected tree

	before = time.Now().UTC()
	cmd := exec.Command(ingest, corpus, storePath)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	after = time.Now().UTC()
	if err != nil {
		t.Fatalf("L2.4 LIVE: scripts/ingest.sh %s %s failed: %v\n%s\n"+
			"Ingestion must fail-closed AND succeed on a well-formed fixture. If the embedder is absent, that is\n"+
			"the failure — this gate needs the resident embed model on the box (CONTRACT.md §4).",
			corpus, storePath, err, out)
	}

	st, err = knowledge.Open(storePath)
	if err != nil {
		t.Fatalf("L2.4 LIVE: opening the ingested store at %s failed: %v", storePath, err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st, before, after
}

// markerChunks returns the retrieved chunks whose TEXT actually carries the marker — FTS may surface weak
// matches, and only the marker-bearing chunk is the one whose locator we can check against the source.
func markerChunks(t *testing.T, st *knowledge.Store) []knowledge.Chunk {
	t.Helper()
	var out []knowledge.Chunk
	for _, c := range retrieve(t, st, locatorMarker) {
		if strings.Contains(c.Text, locatorMarker) {
			out = append(out, c)
		}
	}
	if len(out) == 0 {
		t.Fatalf("G24g FAILED: the marker %q did not survive ingestion — no retrieved chunk carries it.\n"+
			"A well-formed document must ingest and remain retrievable, or the locator/identity checks are\n"+
			"untrustworthy.", locatorMarker)
	}
	return out
}

// TestG24g_LocatorPointsInsideSource — LOCATOR, both halves, in the STORED UNIT (character offset, docs/02
// L2.4). The stored span must bracket the marker's real CHARACTER offset, lie within the source's rune count,
// and — the load-bearing anti-vacuous half — the RUNE-sliced span must EQUAL the chunk's own text. A smear
// (0,len), a degenerate (P,P) span, or a BYTE offset stored on this multibyte fixture all red. (24L24-F3B.)
func TestG24g_LocatorPointsInsideSource(t *testing.T) {
	st, _, _ := ingestProvenance(t)

	srcBytes, err := os.ReadFile(filepath.Join(provenanceFixtureDir(t), "located.txt"))
	if err != nil {
		t.Fatalf("G24g: reading the fixture source failed: %v", err)
	}
	src := string(srcBytes)
	// docs/02 L2.4 stores a CHARACTER-offset span, so slice the source by RUNE — never by byte. On a UTF-8
	// document these differ; the original gate byte-sliced and mis-cited every multibyte doc (24L24-F3B).
	runes := []rune(src)

	byteIdx := strings.Index(src, locatorMarker)
	if byteIdx < 0 {
		t.Fatalf("G24g: fixture invariant broken — %q is not in located.txt", locatorMarker)
	}
	markerRunePos := utf8.RuneCountInString(src[:byteIdx]) // the marker's CHARACTER offset — the unit the locator stores

	// Fixture guard (the 24L24-F3B teeth): this gate can only observe a byte-vs-character bug if the two units
	// actually diverge in the fixture. An ASCII fixture makes them equal and the whole property invisible — so
	// assert the divergence is real, or the gate has silently rotted back to the blind spot it was filed for.
	if byteIdx == markerRunePos {
		t.Fatalf("G24g: fixture no longer exercises char/byte divergence — the marker's byte offset (%d) equals\n"+
			"its character offset (%d). A byte-slicing locator bug would be INVISIBLE here (24L24-F3B). located.txt\n"+
			"must carry multibyte runes before the marker.", byteIdx, markerRunePos)
	}

	for _, c := range markerChunks(t, st) {
		loc := c.Locator // RED AT HEAD (pre-build): knowledge.Chunk has no Locator field until CONTRACT §6a lands.

		// Not stored unlabelled: a real interior span, not an empty/degenerate one.
		if loc.Start < 0 || loc.End < 0 || loc.Start >= loc.End {
			t.Fatalf("G24g FAILED: chunk %q (provenance %q) carries a degenerate locator span [%d,%d).\n"+
				"docs/02 L2.4 mandates a locator that points INSIDE the source; a chunk that cannot supply one\n"+
				"is refused, not stored unlabelled.", c.ID, c.Provenance, loc.Start, loc.End)
		}
		// Within the source, in CHARACTER units. A byte-offset End on a multibyte source overshoots the rune
		// count — the direct signature of the wrong unit stored where docs/02 L2.4 mandates character offsets.
		if loc.End > len(runes) {
			t.Fatalf("G24g FAILED: chunk %q locator End=%d exceeds the source CHARACTER length %d. On a multibyte\n"+
				"source this is a BYTE offset stored where a character offset is mandated (docs/02 L2.4; 24L24-F3B).",
				c.ID, loc.End, len(runes))
		}
		// Positive half — the span brackets the marker's real CHARACTER offset in the source.
		if !(loc.Start <= markerRunePos && markerRunePos < loc.End) {
			t.Fatalf("G24g FAILED: chunk %q carries the marker %q (at character offset %d) but its locator span\n"+
				"[%d,%d) does not bracket it. On a multibyte source a byte-offset span brackets the wrong region\n"+
				"(docs/02 L2.4: cite INSIDE, not merely name; 24L24-F3B).", c.ID, locatorMarker, markerRunePos,
				loc.Start, loc.End)
		}
		// Anti-vacuous, LOAD-BEARING — the span recovers the chunk's EXACT text when sliced in the stored unit
		// (rune). This is ingest.py's own promise `text[start:end] == chunk_text`, observed through the store.
		// A (0,len) smear (whole doc != chunk text), a shifted byte-offset span, or any off-by span reds here.
		got := string(runes[loc.Start:loc.End])
		if got != c.Text {
			t.Fatalf("G24g FAILED: chunk %q locator span [%d,%d) sliced from the source BY CHARACTER is not the\n"+
				"chunk's own text.\n  sliced: %q\n  chunk:  %q\n"+
				"The locator must recover the chunk's real text region in the unit it is stored (character offset,\n"+
				"docs/02 L2.4). A byte-offset span, or a smear over the whole document, fails here (24L24-F3B).",
				c.ID, loc.Start, loc.End, got, c.Text)
		}
	}
}

// TestG24g_IngestIdentityNamesRunAndTime — INGEST IDENTITY, both halves. Every chunk carries a non-empty id
// and an in-window timestamp (positive, RED at HEAD); two independent runs carry DIFFERENT ids (anti-vacuous:
// a hardcoded constant reds).
func TestG24g_IngestIdentityNamesRunAndTime(t *testing.T) {
	st1, before1, after1 := ingestProvenance(t)
	id1 := assertUniformIdentity(t, st1, "run 1", before1, after1)

	st2, before2, after2 := ingestProvenance(t)
	id2 := assertUniformIdentity(t, st2, "run 2", before2, after2)

	// Anti-vacuous, load-bearing: a fresh provisioning run gets a fresh id. A pipeline that stamps a constant
	// (e.g. "" made non-empty as "unknown", or a build-time literal) passes the per-run checks yet carries no
	// run information — this reds it.
	if id1 == id2 {
		t.Fatalf("G24g FAILED: two independent ingestion runs produced the SAME ingest id %q. The ingest identity\n"+
			"must name the RUN that admitted a chunk (docs/02 L2.4: run-id + timestamp); a constant id cannot say\n"+
			"which provisioning run a chunk entered by.", id1)
	}
}

// assertUniformIdentity checks every marker-bearing chunk in a store carries the same non-empty ingest id and
// an in-window RFC3339 timestamp, and returns that id.
func assertUniformIdentity(t *testing.T, st *knowledge.Store, label string, before, after time.Time) string {
	t.Helper()
	var runID string
	for _, c := range markerChunks(t, st) {
		if c.IngestID == "" { // RED AT HEAD: knowledge.Chunk has no IngestID field until the builder adds it.
			t.Fatalf("G24g FAILED (%s): chunk %q carries an EMPTY ingest id. Every admitted chunk must name the\n"+
				"provisioning run that ingested it (docs/02 L2.4); a chunk that cannot is refused, not stored\n"+
				"unlabelled.", label, c.ID)
		}
		if runID == "" {
			runID = c.IngestID
		} else if c.IngestID != runID {
			t.Fatalf("G24g FAILED (%s): one ingestion run produced two ingest ids (%q and %q). A single run admits\n"+
				"its chunks under ONE identity.", label, runID, c.IngestID)
		}

		ts, err := time.Parse(time.RFC3339, c.IngestTime) // RED AT HEAD: no IngestTime field.
		if err != nil {
			t.Fatalf("G24g FAILED (%s): chunk %q ingest timestamp %q is not RFC3339: %v. The identity must name\n"+
				"WHEN the chunk was admitted (docs/02 L2.4: run-id + timestamp).", label, c.ID, c.IngestTime, err)
		}
		// In-window (anti-vacuous against a frozen literal): the stamp must fall inside the run's wall-clock
		// window, with a minute of slack for clock coarseness. A hardcoded date reds here.
		lo, hi := before.Add(-time.Minute), after.Add(time.Minute)
		if ts.Before(lo) || ts.After(hi) {
			t.Fatalf("G24g FAILED (%s): chunk %q ingest timestamp %s falls outside the run's window [%s, %s].\n"+
				"The timestamp must be the admission time, not a constant.", label, c.ID,
				ts.Format(time.RFC3339), lo.Format(time.RFC3339), hi.Format(time.RFC3339))
		}
	}
	return runID
}
