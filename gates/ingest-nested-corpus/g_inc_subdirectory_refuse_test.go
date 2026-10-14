//go:build gate

// G-INC — a nested subdirectory must not silently vanish from a provisioned corpus (24INGEST-P7, HIGH).
//
// docs/00 §2: absence is honestly represented; fail-closed, not silent partial behaviour. docs/04 #14:
// "silent loss reported as success." ingestion/ingest.py's ingest_dir() enumerates corpus_dir with
// os.listdir — one level, no tree walk — and a non-file entry (a subdirectory) is `continue`d with zero
// record: not raised, not counted, not even added to the `skipped` list 24INGEST-P4 already returns for
// dotfiles. If the corpus also has a valid top-level document, the run completes successfully, silently
// omitting every document the operator placed in a subfolder — measured on the real appliance 2026-09-10
// (a 69-document corpus ingested as the 2 top-level PDFs, destroying the previously-served 69-document
// corpus in the same whole-store-REPLACE call).
//
// CONTRACT.md picks REFUSE over WALK (see "The fix direction this CONTRACT commits to"): minimal, consistent
// with the function's own existing fail-closed shape, and does not reopen doc_id/locator invariants gates/
// L2.4 already froze for the flat case.
//
// Deterministic, not livegate: the property is entirely in the initial enumeration loop (ingest.py:590-597),
// which runs before any chunk is read or embedded. Per the same reasoning gates/L2.4/g24i already uses to
// split deterministic-stage invariants from live end-to-end ones, this gate monkeypatches
// ingestion.embed.embed to a fixed vector — stubbing a producer this property does not exercise — and runs
// the real ingest_dir, unmocked, over a real on-disk fixture tree each test builds.
package incorpus

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	abs, err := filepath.Abs(filepath.Join(wd, "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

// runIngestDir builds corpusDir via build(corpusDir), then runs the REAL ingestion.ingest.ingest_dir over
// it (embed.embed stubbed, everything else real) and reports what happened: whether it raised IngestError
// (and the message), or succeeded, and whether a store file exists afterward.
func runIngestDir(t *testing.T, build func(corpusDir string)) (refused bool, message string, storeExists bool) {
	t.Helper()
	work := t.TempDir()
	corpusDir := filepath.Join(work, "corpus")
	if err := os.MkdirAll(corpusDir, 0o755); err != nil {
		t.Fatal(err)
	}
	build(corpusDir)
	storePath := filepath.Join(work, "store.db")

	const py = `
import sys
from ingestion import embed as _e
_e.embed = lambda text: [0.1, 0.2, 0.3, 0.4]
from ingestion.ingest import ingest_dir, IngestError
try:
    n, skipped, p = ingest_dir(sys.argv[1], sys.argv[2])
    print("@@RESULT@@ OK:%d:%d:%d" % (n, len(skipped), p))
except IngestError as e:
    print("@@RESULT@@ REFUSED:" + str(e))
`
	cmd := exec.Command("python3", "-c", py, corpusDir, storePath)
	cmd.Dir = repoRoot(t)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("G-INC: python3 invocation itself failed (not an IngestError — a harness problem): %v\n%s", err, out)
	}
	var resultLine string
	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(line, "@@RESULT@@ ") {
			resultLine = strings.TrimPrefix(line, "@@RESULT@@ ")
		}
	}
	if resultLine == "" {
		t.Fatalf("G-INC: no @@RESULT@@ line in output (progress lines interleave stdout):\n%s", out)
	}
	if strings.HasPrefix(resultLine, "REFUSED:") {
		refused = true
		message = strings.TrimPrefix(resultLine, "REFUSED:")
	}
	if _, statErr := os.Stat(storePath); statErr == nil {
		storeExists = true
	}
	return refused, message, storeExists
}

// buildTopPlusNestedDoc — top.txt at the top level, notes/nested.txt one level down. The 2026-09-10 shape:
// a corpus with content both at the top and in a subfolder.
func buildTopPlusNestedDoc(corpusDir string) {
	writeFileNoT(filepath.Join(corpusDir, "top.txt"), "Top level document about the appliance.\n")
	writeFileNoT(filepath.Join(corpusDir, "notes", "nested.txt"), "A nested document that must not be silently dropped.\n")
}

func writeFileNoT(path, content string) {
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	_ = os.WriteFile(path, []byte(content), 0o644)
}

// TestGINCa_NestedDocumentRefusesTheRun — THE FINDING.
// RED at HEAD: measured directly — ingest_dir on this exact tree returns (1, [], 1) and writes a store;
// notes/nested.txt vanishes with no trace, not even in the skipped list.
func TestGINCa_NestedDocumentRefusesTheRun(t *testing.T) {
	refused, message, _ := runIngestDir(t, buildTopPlusNestedDoc)
	if !refused {
		t.Fatalf("G-INC-a FAILED (24INGEST-P7): a corpus with a document inside a subdirectory ('notes/nested.txt') alongside a top-level document ('top.txt') did NOT refuse — ingest_dir completed successfully, silently omitting the nested document. This is docs/04 #14: a drop reported as a clean run. Message was: %q", message)
	}
	t.Logf("G-INC-a PASS: nested document present -> refused: %s", message)
}

// TestGINCb_RefusalNamesTheSubdirectory — the refusal must name WHICH subdirectory, not a generic opaque
// message; otherwise an operator who hits this still cannot tell what to flatten before re-provisioning.
func TestGINCb_RefusalNamesTheSubdirectory(t *testing.T) {
	refused, message, _ := runIngestDir(t, buildTopPlusNestedDoc)
	if !refused {
		t.Fatalf("G-INC-b FAILED: run did not refuse at all (see G-INC-a) — cannot check the message names the subdirectory.")
	}
	if !strings.Contains(message, "notes") {
		t.Fatalf("G-INC-b FAILED (24INGEST-P7): the refusal message does not name the offending subdirectory ('notes') — got %q. A generic refusal leaves the operator unable to tell which folder to flatten.", message)
	}
	t.Logf("G-INC-b PASS: refusal names the offending subdirectory: %s", message)
}

// buildTopPlusEmptySubdir — a top-level doc plus a subdirectory with NOTHING in it at all.
func buildTopPlusEmptySubdir(corpusDir string) {
	writeFileNoT(filepath.Join(corpusDir, "top.txt"), "Top level document.\n")
	if err := os.MkdirAll(filepath.Join(corpusDir, "empty"), 0o755); err != nil {
		panic(err)
	}
}

// TestGINCc_EmptySubdirectoryDoesNotBlockIngest — CONTROL (anti-vacuous half). An empty subdirectory
// carries no document to lose, so refusing here would be "rejects every directory unconditionally" —
// theatre, not the property. Must succeed, both at HEAD and after the fix.
func TestGINCc_EmptySubdirectoryDoesNotBlockIngest(t *testing.T) {
	refused, message, storeExists := runIngestDir(t, buildTopPlusEmptySubdir)
	if refused {
		t.Fatalf("G-INC-c FAILED: an EMPTY subdirectory ('empty/', no entries at all) caused a refusal (%q) — this is 'reject every directory unconditionally', not the finding's property. A corpus with no content to lose must still ingest.", message)
	}
	if !storeExists {
		t.Fatalf("G-INC-c FAILED: the top-level document failed to ingest even though the only sibling was an empty subdirectory.")
	}
	t.Log("G-INC-c PASS: an empty subdirectory does not block ingest of the top-level document")
}

// buildTopPlusDotfileOnlySubdir — a top-level doc plus a subdirectory holding ONLY a dotfile
// (the same .DS_Store shape 24INGEST-P4 already rules is filesystem noise, not a document).
func buildTopPlusDotfileOnlySubdir(corpusDir string) {
	writeFileNoT(filepath.Join(corpusDir, "top.txt"), "Top level document.\n")
	writeFileNoT(filepath.Join(corpusDir, "noise", ".DS_Store"), "\x00\x01")
}

// TestGINCd_DotfileOnlySubdirectoryDoesNotBlockIngest — CONTROL. A subdirectory containing only dotfile
// noise is itself noise (24INGEST-P4's own ruling, one level down). Must succeed, both at HEAD and after.
func TestGINCd_DotfileOnlySubdirectoryDoesNotBlockIngest(t *testing.T) {
	refused, message, storeExists := runIngestDir(t, buildTopPlusDotfileOnlySubdir)
	if refused {
		t.Fatalf("G-INC-d FAILED: a subdirectory containing ONLY a dotfile ('noise/.DS_Store') caused a refusal (%q) — 24INGEST-P4 already rules dotfiles are filesystem noise, not documents; a subdirectory holding only noise is itself noise and must not block an otherwise good corpus.", message)
	}
	if !storeExists {
		t.Fatalf("G-INC-d FAILED: the top-level document failed to ingest even though the only sibling was a dotfile-only subdirectory.")
	}
	t.Log("G-INC-d PASS: a dotfile-only subdirectory does not block ingest of the top-level document")
}

// TestGINCe_RefusalLeavesNoStoreFile — the refusal must happen BEFORE corpus.write, not after: a caller
// (cmd/scd/provision_ingest.go) must never find a store file at the path it asked for when ingest_dir
// raised. Vacuous at HEAD (nothing raises there — see G-INC-a) by construction; kept as its own assertion
// so a future mutant that refuses correctly but writes first is caught, not just "it errors somewhere."
func TestGINCe_RefusalLeavesNoStoreFile(t *testing.T) {
	refused, message, storeExists := runIngestDir(t, buildTopPlusNestedDoc)
	if !refused {
		t.Skip("G-INC-e: run did not refuse (see G-INC-a) — nothing to check about what a refusal leaves behind")
	}
	if storeExists {
		t.Fatalf("G-INC-e FAILED (24INGEST-P7): ingest_dir refused (%q) but a store file was still written to store_path — a caller could mistake this for a completed provision. The refusal must happen before corpus.write, leaving nothing on disk.", message)
	}
	t.Log("G-INC-e PASS: a refused run leaves no store file behind")
}
