//go:build gate

// Gate G1.2g — the sandbox's provenance is `computed`, and it cannot be born measured/inferred.
// docs/01 §8 · docs/02 S.3 · gates/L1.2/CONTRACT.md
//
// NOT live: a static scan, runs in `just gates` on every commit. Two jobs:
//
//  1. DRIVER. It fails until `services/sandbox` exists with the frozen contract surface, so landing
//     this gate turns the exam red and the build is not "done" until the package is real. (The deep
//     behaviour — network denial, the watchdogs — is livegate; its green is necessary, not
//     sufficient, docs/03 §4. This gate only forces the surface to exist and stay provenance-pure.)
//  2. PURITY. `services/sandbox` must never name `measured` or `inferred`. The sandbox emits exactly
//     one provenance class — computed — assigned when its Result becomes an envelope. A sandbox that
//     references the grounded classes is reaching toward the one laundering the platform forbids:
//     ad-hoc code output dressed as measured corpus evidence (docs/02 S.3, "no class may launder").
//
// Reviewer-authored; frozen.
package l12

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestG12g_SandboxProvenanceIsComputedOnly(t *testing.T) {
	root := repoRootG12g(t)
	pkg := filepath.Join(root, "services", "sandbox")

	// (1) DRIVER — the package must exist with Go source. Absent => red, which is the correct state
	// until the builder implements the contract (mirrors gates/L1.3 being red until the LIVE provider).
	files := goFilesG12g(pkg)
	if len(files) == 0 {
		t.Fatalf("G1.2g: services/sandbox has no Go source yet — the L1.2 unit is unbuilt.\n"+
			"Implement the frozen contract (gates/L1.2/CONTRACT.md): NewRunner + Runner.Run + Result/Limits/"+
			"Outcome, the sandbox-exec wrapper, and the timeout+RSS watchdog. Path scanned: %s", pkg)
	}

	// (2) SURFACE — the contract's names must be present, so the builder cannot satisfy the exam with
	// an empty package. These are the tokens the livegate binds to.
	surface := map[string]bool{
		"func NewRunner(": false, "type Runner": false, "type Result": false,
		"type Limits": false, "type Outcome": false,
	}
	var all strings.Builder
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		all.Write(stripCommentsG12g(b))
		all.WriteByte('\n')
	}
	src := all.String()
	var missing []string
	for tok := range surface {
		if !strings.Contains(src, tok) {
			missing = append(missing, tok)
		}
	}
	if len(missing) > 0 {
		t.Fatalf("G1.2g: services/sandbox is missing contract surface: %s\n"+
			"The gate binds to these (gates/L1.2/CONTRACT.md); implement them exactly.", strings.Join(missing, ", "))
	}

	// (3) PURITY — no `measured` / `inferred` anywhere in the sandbox package (comments stripped).
	pat := regexp.MustCompile(`(?i)\b(measured|inferred)\b`)
	var hits []string
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		rel, _ := filepath.Rel(root, f)
		for i, line := range strings.Split(string(stripCommentsG12g(b)), "\n") {
			if pat.MatchString(line) {
				hits = append(hits, rel+":"+itoaG12g(i+1)+"  "+strings.TrimSpace(line))
			}
		}
	}
	if len(hits) > 0 {
		t.Fatalf("G1.2g FAILED — services/sandbox names a grounded provenance class:\n  %s\n"+
			"The sandbox produces `computed` and nothing else. Any reach toward measured/inferred is the "+
			"laundering step S.3 forbids — ad-hoc code output must never be dressed as cited corpus evidence.",
			strings.Join(hits, "\n  "))
	}
}

func goFilesG12g(dir string) []string {
	var out []string
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go") {
			out = append(out, p)
		}
		return nil
	})
	return out
}

func repoRootG12g(t *testing.T) string {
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

var lineCommentG12g = regexp.MustCompile(`(?m)//.*$`)
var blockCommentG12g = regexp.MustCompile(`(?s)/\*.*?\*/`)

func stripCommentsG12g(b []byte) []byte {
	return lineCommentG12g.ReplaceAll(blockCommentG12g.ReplaceAll(b, nil), nil)
}

func itoaG12g(i int) string {
	if i == 0 {
		return "0"
	}
	var out []byte
	for i > 0 {
		out = append([]byte{byte('0' + i%10)}, out...)
		i /= 10
	}
	return string(out)
}
