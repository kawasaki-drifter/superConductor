//go:build gate

// Gates G-RET-a, G-RET-b — a claim a CONTRACT.md change log has RETRACTED does not survive in the unit it
// was retracted from. OPEN-FINDINGS 24SRES-P2; gates/retraction/CONTRACT.md.
//
// The class, measured four times: F-Q3-1, F-Q3-2, F-Q4-1 (parked), 24BUNDLE-P2, and 24SRES-P2 itself —
// a sentence that has become false, left in place because each individual instance was a comment, or was
// out of the current unit's diff, or belonged to the other role's files. The project reds on "the comment
// asserts a property the code lacks" (docs/04 #5) everywhere except in its own governance prose.
//
// RED at authoring time: core/bundlepath/bundlepath.go carries all three of gates/superd-resolve's
// retracted claims verbatim.
package retractiongate

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// directive is the machine-readable form a change-log row takes when it retracts a claim:
//
//	RETRACTED "<the exact string>" FROM <path>[, <path>...]
//
// Exact substring, case-sensitive, not a regex — a regex in a governance file is a second language nobody
// proof-reads.
var directive = regexp.MustCompile(`^RETRACTED "([^"]+)" FROM (.+?)\s*$`)

// sweepable are the file kinds a directory-valued path is walked for.
var sweepable = map[string]bool{
	".go": true, ".md": true, ".sh": true, ".swift": true,
	".plist": true, ".entitlements": true, ".pbxproj": true,
}

type retraction struct {
	claim   string
	paths   []string
	declBy  string // repo-relative path of the CONTRACT.md that declared it — excluded from its own sweep
	lineNum int
}

// -----------------------------------------------------------------------------
// G-RET-a — no retracted string survives in any path its directive names.
// -----------------------------------------------------------------------------
func TestGRetA_RetractedClaimsAreSweptFromTheWholeUnit(t *testing.T) {
	root := repoRoot(t)

	// The scanner's teeth, both directions, on a synthesized tree — before it is trusted on the repo.
	dirty := synthTree(t, "the appliance rendezvous is byte-identical")
	if v := violations(dirty, parseAll(t, dirty)); len(v) == 0 {
		t.Fatal("G-RET-a FAILED (negative control): the scanner did not flag a retracted sentence that is\n" +
			"sitting in a declared path. A check that cannot see the defect it exists to catch makes every\n" +
			"green it reports meaningless (docs/04 #3).")
	}
	clean := synthTree(t, "the rendezvous is derived by one owner and observed end to end")
	if v := violations(clean, parseAll(t, clean)); len(v) != 0 {
		t.Fatalf("G-RET-a FAILED (negative control): the scanner flagged a swept unit: %v.\n"+
			"A check that rejects everything proves nothing about the repo.", v)
	}
	// ...and the exclusion that makes the rule satisfiable: the declaring change log quotes the retracted
	// sentence, and must not be flagged for doing so.
	if v := violations(clean, parseAll(t, clean)); len(v) != 0 {
		t.Fatalf("G-RET-a FAILED (negative control): the declaring CONTRACT.md was flagged for quoting its\n"+
			"own retraction: %v. That rule cannot be satisfied, and an unsatisfiable rule gets deleted.", v)
	}

	if v := violations(root, parseAll(t, root)); len(v) != 0 {
		t.Fatalf("G-RET-a FAILED: a claim a change log RETRACTED is still asserted, in %d place(s):\n\n%s\n\n"+
			"docs/06 §3 makes the change log the record of what this project has measured. A retraction that\n"+
			"reaches the contract and stops there leaves the next reader of the seam learning the invariant\n"+
			"the project already disproved — which is the docs/04 #5 shape, applied to governance prose\n"+
			"instead of to code. The sweep is the WHOLE unit: contract, gate strings, implementation.",
			len(v), strings.Join(v, "\n"))
	}
}

// -----------------------------------------------------------------------------
// G-RET-b — a directive must sweep something. The anti-vacuity half: without it, the unit passes by
// declaring nothing at all, or by naming a path that has since been renamed.
// -----------------------------------------------------------------------------
func TestGRetB_EveryDirectiveSweepsSomethingReal(t *testing.T) {
	root := repoRoot(t)

	// Both directions on synthesized trees: a directive pointing at nothing must be flagged...
	broken := synthTreeWithPath(t, "core/gone/vanished.go")
	if len(unsweepable(broken, parseAll(t, broken))) == 0 {
		t.Fatal("G-RET-b FAILED (negative control): a directive naming a path that does not exist was not\n" +
			"flagged. That is the whole failure mode — a retraction that sweeps nothing reads exactly like a\n" +
			"retraction that swept everything.")
	}
	// ...and a live one must not be.
	live := synthTree(t, "already swept")
	if u := unsweepable(live, parseAll(t, live)); len(u) != 0 {
		t.Fatalf("G-RET-b FAILED (negative control): a live path was reported unsweepable: %v.", u)
	}

	all := parseAll(t, root)
	if len(all) == 0 {
		t.Fatal("G-RET-b FAILED: there is not one RETRACTED directive in gates/*/CONTRACT.md.\n\n" +
			"This gate was created because the project has retracted claims and no mechanism to sweep them\n" +
			"(24SRES-P2, the fourth instance of the class). Zero directives means the convention has no\n" +
			"producer, and G-RET-a is then a check that checks nothing while reporting success — which is\n" +
			"the defect this project has already shipped twice inside its own verification machinery.")
	}
	if u := unsweepable(root, all); len(u) != 0 {
		t.Fatalf("G-RET-b FAILED: %d directive(s) name no path that exists:\n\n%s\n\n"+
			"A path that was renamed after the retraction was recorded turns the sweep green without\n"+
			"sweeping. Update the directive to where the text lives now.", len(u), strings.Join(u, "\n"))
	}
}

// =============================================================================
// The scanner
// =============================================================================

// parseAll reads every gates/*/CONTRACT.md under root and returns the retraction directives declared.
func parseAll(t *testing.T, root string) []retraction {
	t.Helper()
	var out []retraction
	entries, err := os.ReadDir(filepath.Join(root, "gates"))
	if err != nil {
		t.Fatalf("G-RET FAILED: cannot read gates/: %v", err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		rel := filepath.Join("gates", e.Name(), "CONTRACT.md")
		b, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			continue // a unit without a contract declares no retractions
		}
		fenced := false
		for i, line := range strings.Split(string(b), "\n") {
			// A fenced block is where the convention DOCUMENTS itself. Parsing the syntax example as a
			// live directive is not hypothetical — it happened on this gate's first run, and G-RET-b
			// caught it, which is the only reason it is recorded here rather than shipped.
			if strings.HasPrefix(strings.TrimSpace(line), "```") {
				fenced = !fenced
				continue
			}
			if fenced {
				continue
			}
			m := directive.FindStringSubmatch(strings.TrimSpace(line))
			if m == nil {
				continue
			}
			var paths []string
			for _, p := range strings.Split(m[2], ",") {
				if p = strings.TrimSpace(p); p != "" {
					paths = append(paths, p)
				}
			}
			out = append(out, retraction{claim: m[1], paths: paths, declBy: rel, lineNum: i + 1})
		}
	}
	return out
}

// violations returns every place a retracted claim still appears inside a declared path.
func violations(root string, rs []retraction) []string {
	var out []string
	for _, r := range rs {
		for _, p := range r.paths {
			for _, f := range filesUnder(root, p) {
				b, err := os.ReadFile(f)
				if err != nil {
					continue
				}
				if f == filepath.Join(root, r.declBy) {
					continue // the change log must quote what it retracts
				}
				for i, line := range strings.Split(string(b), "\n") {
					if strings.Contains(line, r.claim) {
						rel, _ := filepath.Rel(root, f)
						out = append(out, "  "+rel+":"+itoa(i+1)+"  still asserts \""+r.claim+"\"\n"+
							"      retracted by "+r.declBy+":"+itoa(r.lineNum)+"\n"+
							"      line: "+strings.TrimSpace(line))
					}
				}
			}
		}
	}
	return out
}

// unsweepable returns every directive that names no path that exists.
func unsweepable(root string, rs []retraction) []string {
	var out []string
	for _, r := range rs {
		live := 0
		for _, p := range r.paths {
			if _, err := os.Stat(filepath.Join(root, p)); err == nil {
				live++
			}
		}
		if live == 0 {
			out = append(out, "  "+r.declBy+":"+itoa(r.lineNum)+"  retracts \""+r.claim+
				"\" from "+strings.Join(r.paths, ", ")+" — none of which exists")
		}
	}
	return out
}

// filesUnder resolves a declared path to the files it sweeps: itself if a file, its sweepable descendants
// if a directory, nothing if absent (G-RET-b is what makes absence visible).
func filesUnder(root, p string) []string {
	full := filepath.Join(root, p)
	st, err := os.Stat(full)
	if err != nil {
		return nil
	}
	if !st.IsDir() {
		return []string{full}
	}
	var out []string
	_ = filepath.Walk(full, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		if sweepable[filepath.Ext(path)] {
			out = append(out, path)
		}
		return nil
	})
	return out
}

// =============================================================================
// Synthetic trees — how both halves of both gates are proven without touching the repo
// =============================================================================

// synthTree builds a throwaway repo: one gates/<unit>/CONTRACT.md declaring a retraction, and one
// implementation file under core/ carrying `body`.
func synthTree(t *testing.T, body string) string {
	t.Helper()
	return buildSynth(t, "core/synth/synth.go", "core/synth", body)
}

// synthTreeWithPath builds a tree whose directive points at `declared`, while the real file lives
// elsewhere — the renamed-after-retraction case.
func synthTreeWithPath(t *testing.T, declared string) string {
	t.Helper()
	return buildSynth(t, "core/synth/synth.go", declared, "harmless")
}

func buildSynth(t *testing.T, realFile, declaredPath, body string) string {
	t.Helper()
	root := t.TempDir()
	const claim = "the appliance rendezvous is byte-identical"
	write(t, filepath.Join(root, "gates", "synthunit", "CONTRACT.md"),
		"# synth unit\n\n## Change log\n\n"+
			"| 2026-07-28 | The byte-identity claim is MEASURED FALSE. | prover measurement |\n\n"+
			"RETRACTED \""+claim+"\" FROM "+declaredPath+"\n")
	write(t, filepath.Join(root, realFile), "package synth\n\n// "+body+"\n")
	return root
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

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
			t.Fatal("go.mod not found walking up from cwd")
		}
		dir = parent
	}
}
