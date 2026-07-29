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
//
// REOPENED 2026-07-29 (OPEN-FINDINGS 24RET-P1, 24RET-P2; change log rows 1 and 2). Both holes were
// measured by the reviewer before the fix, on a clean HEAD clone:
//
//   - the scan was LINE-oriented, so the same claim restored verbatim but WRAPPED across two comment
//     lines passed GREEN — and 110-column wrapping is this codebase's normal presentation of a
//     40-character sentence, not an exotic case;
//   - `unsweepable` required live == 0 across a directive's whole path list, and every directive names
//     the DECLARING unit's own directory as its second path, so it could never fire: `core/bundlepath`
//     renamed away, claim carried into the renamed file on one line, still GREEN.
//
// Both mutants missed it for the same reason, and it is the reason worth recording: each was written to
// the scanner's predicate rather than to the contract's failure mode, so the mutation and the blind spot
// shared an assumption (docs/06 §0). The negative controls did too — they wrote single-line bodies on
// both sides, putting the whole anti-vacuity proof inside the hole.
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
// proof-reads. "Exact" is about the WORDS: source formatting (a comment marker, an indent, the newline a
// wrap inserted) is normalised away on both sides before matching. See normalise.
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

	// The scanner's teeth, both directions, on synthesized trees — before it is trusted on the repo.
	//
	// Positive #1: the claim on one line. Positive #2: the SAME claim wrapped across two comment lines,
	// which is what 24RET-P1 measured green. Negative #1: a genuine sweep. Negative #2: a real
	// paraphrase, which must STILL pass — normalising whitespace must not quietly become a fuzzy match,
	// because the contract's exact-substring floor is what makes this gate auditable.
	for _, c := range []struct {
		name string
		body string
	}{
		{"one line", "// the appliance rendezvous is byte-identical to the shell's"},
		{"wrapped across two comment lines", "// the appliance rendezvous is\n// byte-identical to the shell's"},
		{"wrapped mid-word-boundary with an indent", "\t// the appliance rendezvous\n\t//   is byte-identical to the shell's"},
	} {
		dirty := synthTree(t, c.body)
		if v := violations(dirty, parseAll(t, dirty)); len(v) == 0 {
			t.Fatalf("G-RET-a FAILED (negative control, %s): the scanner did not flag a retracted sentence\n"+
				"that is sitting in a declared path. A check that cannot see the defect it exists to catch\n"+
				"makes every green it reports meaningless (docs/04 #3).\nbody was:\n%s", c.name, c.body)
		}
	}
	for _, c := range []struct {
		name string
		body string
	}{
		{"genuinely swept", "// the rendezvous is derived by one owner and observed end to end"},
		{"a real paraphrase, which the contract does NOT claim to catch",
			"// the appliance rendezvous matches the shell's byte for byte"},
	} {
		clean := synthTree(t, c.body)
		if v := violations(clean, parseAll(t, clean)); len(v) != 0 {
			t.Fatalf("G-RET-a FAILED (negative control, %s): the scanner flagged %v.\n"+
				"A check that rejects everything proves nothing about the repo.", c.name, v)
		}
	}

	// ...and the exclusion that makes the rule satisfiable: the declaring change log quotes the retracted
	// sentence, and must not be flagged for doing so. This needs the declaring CONTRACT.md to be INSIDE a
	// declared path — which is the real tree's shape (every directive names gates/superd-resolve) and
	// which the pre-24RET control did not build, so it re-ran the previous case and proved nothing.
	selfDecl := synthTreeDeclaring(t, "// already swept", "core/synth", "gates/synthunit")
	if v := violations(selfDecl, parseAll(t, selfDecl)); len(v) != 0 {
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
// G-RET-b — every path a directive names must sweep something real. The anti-vacuity half: without it,
// the unit passes by declaring nothing at all, or by naming a path that has since been renamed.
// -----------------------------------------------------------------------------
func TestGRetB_EveryDirectiveSweepsSomethingReal(t *testing.T) {
	root := repoRoot(t)

	// Both directions on synthesized trees. Every path is checked SEPARATELY (24RET-P2): the pre-fix
	// predicate asked only whether the directive had one surviving path, and since every live directive
	// names its own declaring directory it had one forever.
	for _, c := range []struct {
		name  string
		paths []string
	}{
		{"no declared path exists", []string{"core/gone/vanished.go"}},
		{"one of two declared paths is dead — the renamed-package case", []string{"core/synth", "core/gone"}},
		{"a declared path that resolves to nothing but the declaring change log",
			[]string{"core/synth", "gates/synthunit/CONTRACT.md"}},
	} {
		broken := synthTreeDeclaring(t, "// harmless", c.paths...)
		if u := unsweepable(broken, parseAll(t, broken)); len(u) == 0 {
			t.Fatalf("G-RET-b FAILED (negative control, %s): a directive naming %v was not flagged.\n"+
				"That is the whole failure mode — a retraction that sweeps nothing reads exactly like a\n"+
				"retraction that swept everything.", c.name, c.paths)
		}
	}
	// ...and a directive whose every path sweeps a real file must not be.
	live := synthTreeDeclaring(t, "// already swept", "core/synth", "gates/synthunit")
	if u := unsweepable(live, parseAll(t, live)); len(u) != 0 {
		t.Fatalf("G-RET-b FAILED (negative control): live paths were reported unsweepable: %v.", u)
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
		t.Fatalf("G-RET-b FAILED: %d declared path(s) sweep nothing:\n\n%s\n\n"+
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
//
// The match is over the NORMALISED file, not over its lines: 24RET-P1 measured the retracted sentence
// restored verbatim but broken across two comment lines and this scan reporting a clean sweep. The only
// difference between the caught and the uncaught restoration was a newline inside a Go comment.
func violations(root string, rs []retraction) []string {
	var out []string
	for _, r := range rs {
		claim := collapse(r.claim)
		if claim == "" {
			continue
		}
		for _, p := range r.paths {
			for _, f := range filesUnder(root, p) {
				if f == filepath.Join(root, r.declBy) {
					continue // the change log must quote what it retracts
				}
				b, err := os.ReadFile(f)
				if err != nil {
					continue
				}
				src := strings.Split(string(b), "\n")
				hay, at := normalise(string(b))
				for _, ln := range matchLines(hay, at, claim) {
					rel, _ := filepath.Rel(root, f)
					out = append(out, "  "+rel+":"+itoa(ln)+"  still asserts \""+r.claim+"\"\n"+
						"      retracted by "+r.declBy+":"+itoa(r.lineNum)+"\n"+
						"      line: "+strings.TrimSpace(src[ln-1]))
				}
			}
		}
	}
	return out
}

// unsweepable returns every DECLARED PATH that sweeps nothing — it does not exist, or it resolves to no
// file the scan would actually read once the declaring change log is excluded.
//
// Per-path, not per-directive (24RET-P2). The previous predicate flagged a directive only when NONE of
// its paths existed; every live directive names the declaring unit's own directory as its second path,
// and that directory cannot vanish while the directive inside it exists, so the check could not fail for
// any directive in the tree. A path that has stopped existing can only be a rename the sweep is silently
// skipping — there is no legitimate reason to declare one.
func unsweepable(root string, rs []retraction) []string {
	var out []string
	for _, r := range rs {
		for _, p := range r.paths {
			where := "  " + r.declBy + ":" + itoa(r.lineNum) + "  retracts \"" + r.claim + "\" FROM " + p
			if _, err := os.Stat(filepath.Join(root, p)); err != nil {
				out = append(out, where+" — which does not exist")
				continue
			}
			swept := 0
			for _, f := range filesUnder(root, p) {
				if f == filepath.Join(root, r.declBy) {
					continue
				}
				swept++
			}
			if swept == 0 {
				out = append(out, where+" — which sweeps no file at all: the only thing under it is the\n"+
					"      declaring change log, and that is excluded from its own sweep")
			}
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
// Normalisation — the words are the claim; the formatting is not
// =============================================================================

// collapse reduces a string to its words joined by single spaces. Applied to the CLAIM side.
func collapse(s string) string { return strings.Join(strings.Fields(s), " ") }

// normalise reduces a file the same way, and additionally strips the comment-continuation marker that
// starts a wrapped line, so `// foo\n// bar` and `// foo bar` compare equal. It returns the collapsed
// text and, for each byte of it, the 1-based SOURCE line that byte came from — a match is still reported
// at the line a human will find it on.
//
// Only a LEADING marker is stripped, so `x := a // note` is untouched. This changes no word of any claim:
// a paraphrase still does not match, which the G-RET-a negative controls assert.
func normalise(s string) (string, []int) {
	var b strings.Builder
	var at []int
	space := true // suppress leading separators and collapse runs
	emit := func(c byte, line int) {
		b.WriteByte(c)
		at = append(at, line)
	}
	for i, line := range strings.Split(s, "\n") {
		ln := i + 1
		t := stripMarker(strings.TrimLeft(line, " \t"))
		for j := 0; j < len(t); j++ {
			switch c := t[j]; c {
			case ' ', '\t', '\r':
				if !space {
					emit(' ', ln)
					space = true
				}
			default:
				emit(c, ln)
				space = false
			}
		}
		// The newline becomes a single space. That is the whole point of this function.
		if !space {
			emit(' ', ln)
			space = true
		}
	}
	return b.String(), at
}

// stripMarker removes a leading comment-continuation marker. `//` unconditionally (Go writes `//text` as
// often as `// text`); `#` and `*` only when they are followed by space, so a markdown `**bold**` and a
// shell shebang keep their bytes.
func stripMarker(t string) string {
	if strings.HasPrefix(t, "//") {
		return t[2:]
	}
	for _, m := range []string{"#", "*"} {
		if t == m {
			return ""
		}
		if strings.HasPrefix(t, m+" ") || strings.HasPrefix(t, m+"\t") {
			return t[1:]
		}
	}
	return t
}

// matchLines returns the source line of every occurrence of the collapsed claim in the normalised text.
func matchLines(hay string, at []int, claim string) []int {
	var out []int
	for off := 0; off < len(hay); {
		k := strings.Index(hay[off:], claim)
		if k < 0 {
			break
		}
		abs := off + k
		out = append(out, at[abs])
		off = abs + 1
	}
	return out
}

// =============================================================================
// Synthetic trees — how both halves of both gates are proven without touching the repo
// =============================================================================

// synthTree builds a throwaway repo: gates/synthunit/CONTRACT.md declaring a retraction over core/synth,
// and one implementation file under core/synth carrying `body` verbatim (newlines included, so a wrapped
// restoration can be built).
func synthTree(t *testing.T, body string) string {
	t.Helper()
	return synthTreeDeclaring(t, body, "core/synth")
}

// synthTreeDeclaring is the same tree with the directive's path list under the caller's control — the
// renamed-path and declares-only-its-own-change-log cases.
func synthTreeDeclaring(t *testing.T, body string, declaredPaths ...string) string {
	t.Helper()
	root := t.TempDir()
	const claim = "the appliance rendezvous is byte-identical"
	write(t, filepath.Join(root, "gates", "synthunit", "CONTRACT.md"),
		"# synth unit\n\n## Change log\n\n"+
			"| 2026-07-28 | The byte-identity claim is MEASURED FALSE. | prover measurement |\n\n"+
			"RETRACTED \""+claim+"\" FROM "+strings.Join(declaredPaths, ", ")+"\n")
	// A second file in the declaring unit's own directory, because that is the real tree's shape: the
	// directives name gates/superd-resolve, which holds a contract AND a gate. Without it, "the declaring
	// directory" and "the declaring change log" are the same path and the G-RET-b cases collapse.
	write(t, filepath.Join(root, "gates", "synthunit", "g_synth_test.go"),
		"package synthunit\n\n// the sweep reaches the gate's own prose too\n")
	write(t, filepath.Join(root, "core", "synth", "synth.go"), "package synth\n\n"+body+"\n")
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
