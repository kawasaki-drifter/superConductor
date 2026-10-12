//go:build gate

// Gate G-L36-e8 — E8: "no editable (DOCX/RTF) writer exists in the code" (docs/design/
// L2.7-L3.6-classification-export.md: "editable means a cited line can be altered and an UNKNOWN
// deleted, and the provenance guarantee dies at the first keystroke"; gates/L3.6/CONTRACT.md §4: "a code
// census, no signature — a census needs no seam").
//
// This is the one E-property gateable with NO services/export import at all — it is a census over the
// WHOLE tree, and it is deliberately written to compile and run today (RED-by-non-compilation is not
// available as a crutch here the way it is for the other eight; this one must actually walk the tree and
// find nothing, every single round, including this one, before any of services/export exists).
//
// A regression this exists to catch: a builder (or a dependency) adding an OOXML (.docx) or RTF
// serializer anywhere under production source — not under gates/, not in a _test.go file (a test fixture
// asserting absence may legitimately mention the word), not vendored (go.mod already pins the
// dependency set; vendor/ is third-party code this gate does not police), not in this repo's own design
// docs (docs/ discusses the format by name, which is not a defect).
package l36

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// l36EditableWriterPattern matches the vocabulary an OOXML/RTF *writer* would use — not the format name
// alone (docs/ saying "no DOCX" must not trip this), but code shapes: a MIME type, a package import, or a
// zip-based OOXML part path. Case-insensitive.
var l36EditableWriterPattern = regexp.MustCompile(
	`(?i)wordprocessingml|application/vnd\.openxmlformats|application/rtf|\{\\rtf1|word/document\.xml`)

// l36CensusRoots are the production source trees this unit's prepared-diff/addendum §0 scope could
// plausibly touch or that a dependency could land in. Deliberately NOT superConductor/*.swift (no shell
// work in this tree, addendum §0) and not docs/ (prose naming the format is not the defect this gates).
var l36CensusRoots = []string{"api", "cmd", "core", "services", "ingestion", "eval"}

func TestG36E8_NoEditableDocumentWriterExists(t *testing.T) {
	root := l36RepoRoot(t)
	var hits []string
	for _, rel := range l36CensusRoots {
		dir := filepath.Join(root, rel)
		if _, err := os.Stat(dir); err != nil {
			continue
		}
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			if !strings.HasSuffix(path, ".go") {
				return nil
			}
			if strings.HasSuffix(path, "_test.go") {
				// A test fixture asserting the ABSENCE of this vocabulary (this file itself, or a future
				// one) is not a writer. Production code never ships in a _test.go file.
				return nil
			}
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if l36EditableWriterPattern.MatchString(string(b)) {
				hits = append(hits, path)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("G-L36-e8: walking %s: %v", dir, err)
		}
	}
	if len(hits) > 0 {
		t.Fatalf("G-L36-e8 FAILED: %d file(s) outside gates/ and outside _test.go reference editable-document "+
			"writer vocabulary (OOXML wordprocessingml / RTF):\n  %s\n\n"+
			"docs/design's own reasoning: \"editable means a cited line can be altered and an UNKNOWN deleted, "+
			"and the provenance guarantee dies at the first keystroke.\" If one of these is a legitimate new "+
			"need, it is a DECISIONS-PENDING item (addendum §1), not a silent addition.",
			len(hits), strings.Join(hits, "\n  "))
	}
}

// l36RepoRoot walks up from the test's working directory to find go.mod — same idiom as
// gates/L2.7/g27c1c5_wire_test.go's l27RepoRoot, one copy per unit rather than a shared cross-unit import.
func l36RepoRoot(t *testing.T) string {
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
			t.Fatal("G-L36-e8: go.mod not found above the test dir")
		}
		dir = parent
	}
}
