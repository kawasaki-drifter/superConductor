//go:build gate

// A05's `ops/*-evidence/` exemption (DECISIONS-LOG D-3, delegated 2026-09-19), and the two halves that
// make it mean something.
//
// THE RULING'S PREMISE IS A FACT ABOUT THE TREE, NOT ABOUT THIS FILE. Python under `ops/<name>-evidence/`
// is outside TestA05_PythonZoning's scope *because no product or build path reads or executes a file under
// ops/*-evidence/*. A name-keyed exemption whose premise is only written in a comment is the `gate/`
// (singular) shape: drop Python under `ops/zzz-evidence/` and A05 stays green forever. So:
//
//   - a05EvidenceDir is EXACT-SEGMENT (`ops` / `<x>-evidence`, nothing deeper, nothing elsewhere) and its
//     mutants put a `.py` under every product root and under the look-alikes, each of which must still red;
//   - TestA05_ProductTreeNamesNoOpsPath OBSERVES the premise: no non-test, non-comment Go or Swift source
//     names an `ops/` path, and neither does the justfile or the Xcode project.
//
// WHAT THE PREMISE GATE CANNOT SEE — stated so nobody reads "green" as "proved":
//   - a path assembled at runtime (`"o" + "ps/"`, an env var, a flag). It reads STRING LITERALS. The
//     defect it targets is the one that actually arises — a probe path written into product source, the
//     way `24RETR-P19/P20` first wrote theirs into comments — not an adversary who obfuscates.
//   - scripts/. Three files legitimately name `ops/` (lineage.sh and hooks/guard-paths.sh as governance
//     tooling, conduct.sh as the driver); none is a build or ship step. Measured 2026-09-19, not gated.
package antipattern

import (
	"go/scanner"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// a05EvidenceDir reports whether `rel` (repo-relative, any separator) is EXACTLY `ops/<x>-evidence` — first
// segment `ops`, second segment ending in `-evidence`, and no third. `services/x-evidence`, `ops/some-note`,
// a bare `ops`, `ops/x-evidence-old` and `opsx/y-evidence` are all NOT exempt.
//
// Depth is not a hole: WalkDir returns SkipDir at the two-segment directory, so nothing below it is ever
// visited; and `ops/a/b-evidence` (a third segment) is rejected here, so Python there still reds.
func a05EvidenceDir(rel string) bool {
	parts := strings.Split(filepath.ToSlash(rel), "/")
	return len(parts) == 2 && parts[0] == "ops" && strings.HasSuffix(parts[1], "-evidence")
}

// The shape of the exemption, as a table. The mutants observe the EFFECT (Python placed there goes red);
// this pins the predicate's boundary cases so a loosening to HasPrefix("ops") is red without a mutant.
func TestA05_EvidenceExemptionIsExactSegment(t *testing.T) {
	cases := []struct {
		rel  string
		want bool
	}{
		{"ops/24RETR-P21-evidence", true},
		{"ops/x-evidence", true},
		// NOT exempt — each is a distinct way to loosen the rule into a name-keyed hole.
		{"ops", false},
		{"ops/some-note", false},
		{"ops/x-evidence-old", false},
		{"ops/evidence", false},
		{"ops/a/b-evidence", false},
		{"opsx/y-evidence", false},
		{"services/x-evidence", false},
		{"cmd/ops/x-evidence", false},
		{"x-evidence", false},
		{".", false},
	}
	for _, c := range cases {
		if got := a05EvidenceDir(c.rel); got != c.want {
			t.Errorf("a05EvidenceDir(%q) = %v, want %v — the A05 exemption must be exact-segment "+
				"`ops/<x>-evidence` (D-3 binding 1).", c.rel, got, c.want)
		}
	}
}

// ---------------------------------------------------------------------------------------------------
// The premise: the product tree names no ops/ path.
// ---------------------------------------------------------------------------------------------------

// a05OpsPath is path-shaped: `ops/` at a word boundary, so `ops/x`, `./ops/x`, `/abs/ops/x` and a multi-line
// literal's `\nops/x` match while `devops/x`, `stops/x` and `dev-ops/x` do not.
var a05OpsPath = regexp.MustCompile(`(^|[^A-Za-z0-9_-])ops/`)

// namesOpsPath: a literal that IS the directory (`filepath.Join("ops", …)`) or a path inside it.
func namesOpsPath(lit string) bool { return lit == "ops" || a05OpsPath.MatchString(lit) }

// goStringLiterals returns the value of every string literal in Go source. It uses go/scanner, so comments
// are skipped by the TOKENISER and not by a regex: `//` inside a string ("https://x", "ops/y" after it on
// the same line) cannot hide a literal, and a quote inside a comment cannot invent one.
func goStringLiterals(src []byte) []string {
	fset := token.NewFileSet()
	var s scanner.Scanner
	s.Init(fset.AddFile("", fset.Base(), len(src)), src, nil, 0) // mode 0: comments are skipped
	var out []string
	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			return out
		}
		if tok != token.STRING {
			continue
		}
		if u, err := strconv.Unquote(lit); err == nil {
			out = append(out, u)
		} else {
			out = append(out, lit)
		}
	}
}

// swiftStringLiterals returns the text of every string literal in Swift source, skipping `//` and nested
// `/* */` comments. It is a small state machine, not a regex, for the same reason goStringLiterals is a
// tokeniser: `"https://a" + "ops/x"` must yield two literals, and a `"` inside a comment must yield none.
// Handles `"…"`, `"""…"""`, `\"` escapes and `\( … )` interpolation (whose nested literals are returned too).
// Known approximation: a raw string `#"…"#` is read as an ordinary one — its content is still captured.
func swiftStringLiterals(src []byte) []string {
	var out []string
	i, n := 0, len(src)
	for i < n {
		switch {
		case src[i] == '/' && i+1 < n && src[i+1] == '/':
			for i < n && src[i] != '\n' {
				i++
			}
		case src[i] == '/' && i+1 < n && src[i+1] == '*':
			depth := 1
			i += 2
			for i < n && depth > 0 {
				switch {
				case src[i] == '/' && i+1 < n && src[i+1] == '*':
					depth++
					i += 2
				case src[i] == '*' && i+1 < n && src[i+1] == '/':
					depth--
					i += 2
				default:
					i++
				}
			}
		case src[i] == '"':
			i = swiftReadString(src, i, &out)
		default:
			i++
		}
	}
	return out
}

// swiftReadString reads the literal opening at src[i] == '"', appends its text (and any literal nested in an
// interpolation) to *out, and returns the index just past it.
func swiftReadString(src []byte, i int, out *[]string) int {
	n := len(src)
	triple := i+2 < n && src[i+1] == '"' && src[i+2] == '"'
	if triple {
		i += 3
	} else {
		i++
	}
	var b strings.Builder
	for i < n {
		c := src[i]
		switch {
		case c == '\\' && i+1 < n && src[i+1] == '(':
			// Interpolation: skip to the matching ')', reading nested literals so a `)` or `"` in one
			// does not end this string early.
			b.WriteString("\\(")
			i += 2
			depth := 1
			for i < n && depth > 0 {
				switch src[i] {
				case '"':
					i = swiftReadString(src, i, out)
				case '(':
					depth++
					i++
				case ')':
					depth--
					i++
				default:
					i++
				}
			}
			b.WriteString(")")
		case c == '\\' && i+1 < n:
			b.WriteByte(src[i+1])
			i += 2
		case triple && c == '"' && i+2 < n && src[i+1] == '"' && src[i+2] == '"':
			*out = append(*out, b.String())
			return i + 3
		case !triple && c == '"':
			*out = append(*out, b.String())
			return i + 1
		case !triple && c == '\n':
			// Unterminated single-line literal: stop at the line break rather than swallow the file.
			*out = append(*out, b.String())
			return i
		default:
			b.WriteByte(c)
			i++
		}
	}
	*out = append(*out, b.String())
	return i
}

// The scanners' own both-halves: they must SEE a literal in every position a probe path could be written
// (else the premise gate is a proxy that passes over the defect) and must NOT see one in comments or
// look-alike words (else it reds on prose and gets exempted, which is how a gate dies).
func TestA05_OpsLiteralScannersSeeCodeNotComments(t *testing.T) {
	type c struct {
		name string
		src  string
		want bool
	}
	goCases := []c{
		{"literal", `package p; var x = "ops/24RETR-P21-evidence/probe.py"`, true},
		{"literal after https on the same line", `package p; var x, y = "https://a", "ops/x"`, true},
		{"raw string", "package p; var x = `ops/x`", true},
		{"bare ops segment", `package p; var x = filepath.Join("ops", "y")`, true},
		{"dotted-relative", `package p; var x = "./ops/y"`, true},
		{"absolute", `package p; var x = "/Users/me/repo/ops/y"`, true},
		{"line comment", "package p\n// see ops/24RETR-P21-evidence/x.py\nvar x = 1", false},
		{"block comment with a quote", "package p\n/* \"ops/x\" */\nvar x = 1", false},
		{"devops", `package p; var x = "devops/x"`, false},
		{"stops", `package p; var x = "stops/x"`, false},
		{"hyphen ops", `package p; var x = "dev-ops/x"`, false},
		{"unrelated", `package p; var x = "opsec"`, false},
	}
	swiftCases := []c{
		{"literal", `let p = "ops/24RETR-P21-evidence/probe.py"`, true},
		{"literal after https on the same line", `let a = "https://a" + "ops/x"`, true},
		{"triple-quoted", "let p = \"\"\"\nline\nops/x\n\"\"\"", true},
		{"interpolation nested literal", `let p = "\(base + "ops/x")"`, true},
		{"bare ops segment", `let p = base.appendingPathComponent("ops")`, true},
		{"line comment", "// see ops/x\nlet p = 1", false},
		{"block comment", "/* ops/x \"ops/y\" */\nlet p = 1", false},
		{"nested block comment", "/* a /* \"ops/x\" */ \"ops/y\" */\nlet p = 1", false},
		{"devops", `let p = "devops/x"`, false},
		{"escaped quote does not end the literal early", `let p = "a\"b" // "ops/x"`, false},
	}
	check := func(lang string, cs []c, scan func([]byte) []string) {
		for _, tc := range cs {
			hit := false
			for _, lit := range scan([]byte(tc.src)) {
				hit = hit || namesOpsPath(lit)
			}
			if hit != tc.want {
				t.Errorf("%s scanner, %q: namesOpsPath over the literals = %v, want %v\n  src: %s",
					lang, tc.name, hit, tc.want, tc.src)
			}
		}
	}
	check("go", goCases, goStringLiterals)
	check("swift", swiftCases, swiftStringLiterals)
}

// a05ProductSources returns every non-test Go and Swift file outside the zones that are not the product.
//
// DEFAULT-IN, not an allowlist of product dirs: a new top-level directory is scanned until someone excludes
// it, which is the safe direction (an allowlist that forgets a new dir is the `gate/` shape). The exclusions
// are each a zone that legitimately names ops/ or is a deliberate violation:
//
//	.git vendor node_modules  — not ours
//	gates/                    — the exam names what it forbids (walkGo's own rule)
//	eval/                     — measurement harnesses, outside the product tree (walkGo's own rule)
//	ops/                      — the thing being protected FROM the product; its own files name themselves
//	build/                    — untracked scratch
//	testdata/ fixtures/       — deliberately violating (any depth, as walkGo)
//
// Top-level `ops`/`gates`/`eval`/`build` are matched by relative path, not by name: `services/ops/` (a Go
// package that happens to be called ops) must still be scanned.
func a05ProductSources(t *testing.T) []string {
	t.Helper()
	root := repoRoot(t)
	var out []string
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			switch {
			case rel == "ops", rel == "gates", rel == "eval", rel == "build":
				return filepath.SkipDir
			case d.Name() == ".git", d.Name() == "vendor", d.Name() == "node_modules",
				d.Name() == "testdata", d.Name() == "fixtures":
				return filepath.SkipDir
			}
			return nil
		}
		isGo := strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go")
		if isGo || strings.HasSuffix(p, ".swift") {
			out = append(out, rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(out)
	return out
}

// TestA05_ProductTreeNamesNoOpsPath observes the D-3 exemption's premise: nothing that ships or builds names
// an `ops/` path, so the archived probes under ops/*-evidence/ cannot be reached by the product.
//
// If this reds, the ruling's premise is false. DECISIONS-LOG D-3: "stop and PARK" — that is an operator
// question, not a reason to reword the literal.
func TestA05_ProductTreeNamesNoOpsPath(t *testing.T) {
	root := repoRoot(t)
	files := a05ProductSources(t)

	// The half that makes green mean something: the walk must actually have reached each product root, in
	// both languages, and the scanners must have found literals to look at. A walker that scans nothing
	// passes this gate.
	seen := map[string]int{}
	literals := map[string]int{}
	var hits []string
	for _, rel := range files {
		b, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatalf("A05 premise: cannot read %s: %v", rel, err)
		}
		var lits []string
		lang := "swift"
		if strings.HasSuffix(rel, ".go") {
			lang, lits = "go", goStringLiterals(b)
		} else {
			lits = swiftStringLiterals(b)
		}
		seen[strings.SplitN(rel, "/", 2)[0]]++
		literals[lang] += len(lits)
		for _, lit := range lits {
			if namesOpsPath(lit) {
				hits = append(hits, rel+"  "+strconv.Quote(lit))
			}
		}
	}
	for _, dir := range []string{"cmd", "services", "api", "core", "superConductor"} {
		if seen[dir] == 0 {
			t.Errorf("A05 premise gate is VACUOUS over %s/: the walk reached no source file there — "+
				"a gate that scans nothing certifies nothing.", dir)
		}
	}
	for _, lang := range []string{"go", "swift"} {
		if literals[lang] == 0 {
			t.Errorf("A05 premise gate is VACUOUS for %s: the scanner found no string literal in the whole "+
				"product tree, so an `ops/` literal could not have been seen.", lang)
		}
	}
	if len(hits) > 0 {
		t.Fatalf("A05 FAILED — product source names an ops/ path:\n  %s\n"+
			"D-3's premise (\"no product or build path reads or executes a file under ops/*-evidence/\") is now "+
			"false, so the `ops/*-evidence/` Python exemption is unjustified. DECISIONS-LOG D-3: stop and PARK "+
			"to the operator; do not reword the literal to pass.", strings.Join(hits, "\n  "))
	}

	// The build paths. Full-line `#` comments are stripped from the justfile; the Xcode project has no
	// comment form that carries a path. Measured zero `ops/` in both on 2026-09-19.
	for _, f := range []string{"justfile", "superConductor.xcodeproj/project.pbxproj"} {
		b, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			t.Fatalf("A05 premise: cannot read %s: %v", f, err)
		}
		var code []string
		for _, line := range strings.Split(string(b), "\n") {
			if f == "justfile" && strings.HasPrefix(strings.TrimSpace(line), "#") {
				continue
			}
			code = append(code, line)
		}
		if a05OpsPath.MatchString(strings.Join(code, "\n")) {
			t.Errorf("A05 FAILED — %s names an ops/ path: a build step that touches ops/ falsifies D-3's "+
				"premise. Stop and PARK to the operator.", f)
		}
	}
}
