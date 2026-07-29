//go:build gate

// G-L23k — OPEN-FINDINGS 24SEAL-P2 fix-properties (3) and (4): THE ROUND MUST OBSERVE THE SEAL FAMILY THE
// PRODUCT ACTUALLY SHIPS, or say out loud that it did not.
//
// The defect this exists for, measured: `justfile`'s tripwire #1 prints
//     seal-fails-closed (§3 #1) -> L2.3/TestG_L23{a,b,c,d} ... green (4/4 EXECUTED this round)
// and those four gates exercise NewSEKey / NewSoftwareKey / SealDEK / UnsealDEK — the EPHEMERAL family.
// `go tool nm` on the shipping `scd` binary shows all four are dead-code-eliminated: they are not in the
// product. The linked seal functions are LoadOrCreatePersistentKey, SealDEKPersistent,
// UnsealDEKPersistent and DeletePersistentKey. So the round certifies docs/00 §3 — the property the
// appliance is sold on — over four symbols the binary does not contain, and reads as green while the
// shipping path is observed by nothing.
//
// THE ORACLE IS THE LINKER, NOT A REGEX OVER SOURCE. "which seal functions does the product use" is
// answered by building cmd/scd and reading its symbol table: Go's linker prunes what main cannot reach, so
// a `T` symbol in the binary is a function the product genuinely carries. docs/04's "a regex over source
// text that checked constructors existed, not that they were registered" is the failure this avoids — the
// artefact is the evidence, and a call that is deleted, commented out or refactored away disappears from
// it automatically.
//
// The claim side IS text, because the claim is text: the damage 24SEAL-P2 names is an overclaiming line in
// the tripwire index. So the assertion is: every seal function the shipping binary links must be NAMED on
// a tripwire line that either observes it (`obs`) or declares it UNREACHABLE-PER-ROUND. Naming it in a
// comment does not count — a self-check fooled by a comment has already happened once in this repo
// (docs/04 #5), so comment lines are stripped before matching.
//
// Whether the persistent family CAN run in the loop is not this gate's business and must not be its
// escape hatch: the honest line is "UNREACHABLE-PER-ROUND (persistent SE family: SealDEKPersistent,
// UnsealDEKPersistent, ...)" — never a green line naming the ephemeral one. Both discharge this gate;
// silence does not.
//
// ---------------------------------------------------------------------------------------------------
// CHANGE, 2026-07-29, OPEN-FINDINGS 24SEAL-P4 fix-property (4). RECORDED REASON (gates are frozen once the
// unit's code exists; §4 requires the reason be written down).
//
// The paragraph directly above is where this gate went wrong, and it went wrong in the sentence that
// disclaims going wrong. "Both discharge this gate" made UNREACHABLE an UNMEASURED ESCAPE TOKEN: the
// overclaim direction was checked with real rigour (the linker, dead-code elimination, an anti-vacuity
// floor, a bounded recipe scan) and the UNDERCLAIM direction was taken on the author's word. The very next
// round, the 24SEAL-P2 remediation used it — printing, unconditionally and in the round's own voice, that
// wrap/unwrap fail-closed for the shipping family "cannot be observed on any host in the loop" — and this
// gate printed PASS over it. The prover then observed both refusals on an unbundled host in 0.01 s each.
// A gate whose header says the token "must not be its escape hatch" and whose code accepts the token is
// the instruction-as-armour-over-the-blind-spot shape docs/06 names; the header was not the defect, the
// `||` was.
//
// So the token is now MEASURED against the one fact that can falsify it: an UNREACHABLE-PER-ROUND
// declaration about a symbol that a DETERMINISTIC gate in this repo actually calls is FALSE, because that
// gate runs in every round. The measurement is a scan of `gates/` for real code references — comments,
// string literals (interpreted and raw) and `livegate`-constrained files all excluded, because none of
// them is an observation.
//
// THE SCAN UNDER-COUNTS, DELIBERATELY, AND THAT IS THE SAFE DIRECTION FOR *THIS* RULE BUT NOT A FREE ONE.
// A gate can observe a seal function without naming it — G-L23j boots the real `scd`, which calls the
// persistent family in-process — so a symbol observed only through the product binary still looks
// uncalled here and may keep an UNREACHABLE label. That residual is named rather than hidden. The reverse
// rule ("an `obs` line may not name a symbol no gate calls") is deliberately NOT imposed, for exactly that
// reason: it would red on a legitimate through-the-binary observation.
// ---------------------------------------------------------------------------------------------------

package l23gate

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// A top-level exported func in services/seal: `T` (text/code, not `D` data — that excludes the Err vars),
// and no further dot after the name (that excludes closures and cgo trampolines).
var l23kSymRE = regexp.MustCompile(`^[0-9a-fA-F]+\s+T\s+superconductor/services/seal\.([A-Z][A-Za-z0-9_]*)$`)

func TestG_L23k_RoundObservesTheShippedSealFamily(t *testing.T) {
	repo := repoRootL23j(t)

	shipped := l23kShippedSealFuncs(t, repo)
	// Anti-vacuity, half one: a rule that finds nothing passes everything. If the product links no seal
	// function at all, this gate has no referent and must say VACUOUS rather than pass.
	if len(shipped) == 0 {
		t.Fatalf("VACUOUS: the shipping scd binary links NO exported services/seal function. Either the "+
			"seal is no longer wired into cmd/scd (a docs/00 §3 regression far larger than this gate), or "+
			"the symbol filter %q no longer matches `go tool nm` output. Either way this gate is observing "+
			"nothing and must not report green.", l23kSymRE.String())
	}

	recipe := l23kTripwireRecipe(t, repo)

	// 24SEAL-P4 fix-property (4). Both halves of the scanner, on synthesized input, BEFORE the repo is
	// trusted to it — a scanner that finds nothing would silently restore the "UNREACHABLE discharges
	// everything" behaviour this change exists to remove, and it would do it while reporting PASS.
	l23kCheckRefScanner(t)

	// The measurement: which shipped symbols does a deterministic gate actually call, here, in this repo.
	callers := l23kDeterministicSealCallers(t, repo, shipped)
	if len(callers) == 0 {
		t.Fatalf("VACUOUS: no deterministic gate under gates/ calls ANY of the seal functions the shipping "+
			"binary links (%s).\n"+
			"Then every UNREACHABLE-PER-ROUND declaration below is accepted on the author's word, which is "+
			"exactly the unmeasured escape token 24SEAL-P4 measured false — and this gate would report PASS "+
			"while checking nothing. Either the L2.3 gates that exercise the shipping family were deleted "+
			"(a docs/00 §3 regression), or the reference scan stopped resolving the services/seal import.",
			strings.Join(shipped, ", "))
	}

	// A declaration that the loop cannot see a symbol, about a symbol the loop demonstrably runs.
	var falselyParked []string
	for _, sym := range shipped {
		if l23kDeclaredUnreachable(recipe, sym) && len(callers[sym]) > 0 {
			falselyParked = append(falselyParked,
				fmt.Sprintf("  %-28s called by: %s", sym, strings.Join(callers[sym], ", ")))
		}
	}
	if len(falselyParked) > 0 {
		t.Fatalf("FAIL (24SEAL-P4): the tripwire recipe declares these seal functions UNREACHABLE-PER-ROUND, "+
			"and a DETERMINISTIC gate calls each of them in every round:\n\n%s\n\n"+
			"UNREACHABLE-PER-ROUND is a capability statement — 'no automated round can see this' — and the "+
			"whole never-fired-vs-working distinction (docs/06) rests on it being true. These are seen, "+
			"here, every round. This is how 24SEAL-P2 was closed: by declaring the shipping seal family "+
			"unobservable, in a sentence carrying the word `measured`, while both of its fail-closed "+
			"refusals execute on an unbundled host in 0.01s. A hole that is merely undiscovered gets found; "+
			"a hole documented as impossible to close is a signpost pointing away from it.\n\n"+
			"Fix: give each of these an `obs` line, and NARROW the unreachable declaration to what is "+
			"genuinely unreachable — the POSITIVE wrap/unwrap round-trip and LoadOrCreatePersistentKey's "+
			"post-create residency check, both of which need the signed bundle. Never the family wholesale "+
			"(24SEAL-P4 fix-property 3). Adding an `obs` line while leaving the sweeping declaration in "+
			"place does NOT discharge this: the operator still reads the false sentence.",
			strings.Join(falselyParked, "\n"))
	}

	var unobserved []string
	for _, sym := range shipped {
		if !l23kNamedInAClaim(recipe, sym) {
			unobserved = append(unobserved, sym)
		}
	}
	if len(unobserved) > 0 {
		t.Fatalf("FAIL (24SEAL-P2): the shipping scd binary links these seal functions, and NO tripwire "+
			"line names them:\n    %s\n"+
			"The round therefore says nothing about the seal path the product actually uses. The whole "+
			"linked set is:\n    %s\n"+
			"Fix: each must be named on a line that either observes it (`obs --label ...`) or declares it "+
			"UNREACHABLE-PER-ROUND. If the persistent family cannot execute outside the signed bundle, the "+
			"honest line is an UNREACHABLE-PER-ROUND naming THAT family — never a green line naming the "+
			"ephemeral one (docs/06 never-fired-vs-working).",
			strings.Join(unobserved, "\n    "), strings.Join(shipped, ", "))
	}

	t.Logf("G-L23k PASS: every seal function linked into the shipping scd binary is named by a tripwire "+
		"claim (observed, or declared unreachable and measured to be so): %s", strings.Join(shipped, ", "))
	for _, sym := range shipped {
		if len(callers[sym]) > 0 {
			t.Logf("  %-28s observed by %s", sym, strings.Join(callers[sym], ", "))
		}
	}
}

// --- 24SEAL-P4 fix-property (4): the UNREACHABLE token, measured. ------------------------------------

// l23kDeclaredUnreachable: some recipe line names sym AND declares it unreachable per round.
func l23kDeclaredUnreachable(recipe []string, sym string) bool {
	for _, line := range recipe {
		if strings.Contains(line, sym) && strings.Contains(strings.ToUpper(line), "UNREACHABLE") {
			return true
		}
	}
	return false
}

// l23kDeterministicSealCallers maps each shipped symbol to the gate files that CALL it in a deterministic
// round. Keys with no callers are absent, so len(result) is the number of shipped symbols the loop can be
// shown to touch.
func l23kDeterministicSealCallers(t *testing.T, repo string, shipped []string) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	gatesDir := filepath.Join(repo, "gates")
	err := filepath.Walk(gatesDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, rerr := os.ReadFile(path) // os.ReadFile, not a subprocess — see l23kTripwireRecipe.
		if rerr != nil {
			return rerr
		}
		rel, _ := filepath.Rel(repo, path)
		for _, sym := range l23kSealRefsIn(string(src), shipped) {
			out[sym] = append(out[sym], rel)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("setup: walk gates/: %v", err)
	}
	for sym := range out {
		sort.Strings(out[sym])
	}
	return out
}

var l23kSealImportRE = regexp.MustCompile(`(?m)^\s*(?:([A-Za-z_][A-Za-z0-9_]*)\s+)?"superconductor/services/seal"`)

// l23kSealRefsIn returns which of syms the Go source src references in CODE. A file that does not import
// services/seal, or that is constrained to `livegate`, references nothing for this purpose: the first
// cannot name the package, and the second does not run in a deterministic round.
func l23kSealRefsIn(src string, syms []string) []string {
	m := l23kSealImportRE.FindStringSubmatch(src)
	if m == nil {
		return nil
	}
	alias := m[1]
	if alias == "" {
		alias = "seal"
	}
	if alias == "_" || alias == "." {
		return nil // blank import names nothing; a dot import is not used anywhere in gates/
	}
	if l23kIsLivegate(src) {
		return nil
	}
	code := l23kStripCommentsAndStrings(src)
	var out []string
	for _, s := range syms {
		re := regexp.MustCompile(`\b` + regexp.QuoteMeta(alias) + `\.` + regexp.QuoteMeta(s) + `\b`)
		if re.MatchString(code) {
			out = append(out, s)
		}
	}
	return out
}

// l23kIsLivegate reads the //go:build constraint. Only lines before `package` count — a `//go:build`
// spelled inside the body is prose.
func l23kIsLivegate(src string) bool {
	for _, l := range strings.Split(src, "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "package ") {
			return false
		}
		if strings.HasPrefix(t, "//go:build") && strings.Contains(t, "livegate") {
			return true
		}
	}
	return false
}

// l23kStripCommentsAndStrings removes comments and string/rune literals, leaving code. A symbol named in a
// comment is not an observation (docs/04 #5 — a self-check in this repo has already been fooled by one),
// and a symbol named in a string literal is a message about it, not a call. Raw strings are stripped too:
// `verify_coverage`'s `grep '^func Test'` matched inside one, which is the same mistake one layer down.
// Newlines are preserved so nothing merges across lines.
func l23kStripCommentsAndStrings(src string) string {
	const (
		stCode = iota
		stLine
		stBlock
		stStr
		stRaw
		stRune
	)
	var b strings.Builder
	state := stCode
	for i := 0; i < len(src); i++ {
		c := src[i]
		switch state {
		case stCode:
			switch {
			case c == '/' && i+1 < len(src) && src[i+1] == '/':
				state, i = stLine, i+1
			case c == '/' && i+1 < len(src) && src[i+1] == '*':
				state, i = stBlock, i+1
			case c == '"':
				state = stStr
			case c == '`':
				state = stRaw
			case c == '\'':
				state = stRune
			default:
				b.WriteByte(c)
			}
		case stLine:
			if c == '\n' {
				state = stCode
				b.WriteByte(c)
			}
		case stBlock:
			if c == '\n' {
				b.WriteByte(c)
			} else if c == '*' && i+1 < len(src) && src[i+1] == '/' {
				state, i = stCode, i+1
			}
		case stStr:
			if c == '\\' {
				i++
			} else if c == '"' {
				state = stCode
			} else if c == '\n' {
				state = stCode // unterminated: do not swallow the rest of the file
				b.WriteByte(c)
			}
		case stRaw:
			if c == '`' {
				state = stCode
			} else if c == '\n' {
				b.WriteByte(c)
			}
		case stRune:
			if c == '\\' {
				i++
			} else if c == '\'' {
				state = stCode
			} else if c == '\n' {
				state = stCode
				b.WriteByte(c)
			}
		}
	}
	return b.String()
}

// l23kCheckRefScanner — both halves, on synthesized input. Half one: a real call is FOUND, under a plain
// import and under an alias. Half two: the rule does not fire on the four things that look like references
// and are not — a line comment, a block comment, an interpreted string, a raw string — nor inside a
// livegate-constrained file, nor for a file that does not import the package at all. A scanner that finds
// everything would force `obs` lines onto genuinely unreachable symbols and get loosened until it found
// nothing; a scanner that finds nothing restores the escape token in silence.
func l23kCheckRefScanner(t *testing.T) {
	t.Helper()
	syms := []string{"SealDEKPersistent", "SealDEK"}
	const head = "//go:build gate && darwin && cgo\n\npackage l23gate\n\nimport (\n\t\"testing\"\n\n\t\"superconductor/services/seal\"\n)\n\n"

	find := func(body string) []string { return l23kSealRefsIn(head+body, syms) }

	if got := find("func f() { seal.SealDEKPersistent(p, dek) }\n"); len(got) != 1 || got[0] != "SealDEKPersistent" {
		t.Fatalf("G-L23k FAILED (negative control): a plain call to seal.SealDEKPersistent was not found (%v).\n"+
			"Then no UNREACHABLE declaration could ever be caught and the token is unmeasured again.", got)
	}
	// The prefix trap: SealDEK is a prefix of SealDEKPersistent, and a substring match would credit both.
	if got := find("func f() { seal.SealDEKPersistent(p, dek) }\n"); len(got) != 1 {
		t.Fatalf("G-L23k FAILED (negative control): a call to seal.SealDEKPersistent also credited the "+
			"prefix symbol SealDEK (%v). Then a gate covering one function discharges another's "+
			"declaration.", got)
	}
	if got := l23kSealRefsIn(strings.Replace(head, `"superconductor/services/seal"`,
		`sealpkg "superconductor/services/seal"`, 1)+"func f() { sealpkg.SealDEK(k, dek) }\n", syms); len(got) != 1 || got[0] != "SealDEK" {
		t.Fatalf("G-L23k FAILED (negative control): an ALIASED import hid a real call (%v).", got)
	}
	for _, c := range []struct{ name, body string }{
		{"line comment", "// seal.SealDEKPersistent is the shipping wrap path.\nfunc f() {}\n"},
		{"block comment", "/*\nseal.SealDEKPersistent(p, dek)\n*/\nfunc f() {}\n"},
		{"interpreted string", "func f() { t.Fatalf(\"want seal.SealDEKPersistent to refuse\") }\n"},
		{"raw string", "func f() { s := `seal.SealDEKPersistent(p, dek)`; _ = s }\n"},
	} {
		if got := find(c.body); len(got) != 0 {
			t.Fatalf("G-L23k FAILED (negative control, %s): a MENTION of seal.SealDEKPersistent was counted "+
				"as a call (%v). docs/04 #5 — a self-check in this repo has already been fooled by a comment, "+
				"and crediting a mention would let a gate discharge a declaration it never exercises.",
				c.name, got)
		}
	}
	if got := l23kSealRefsIn("//go:build gate && livegate\n\npackage l23gate\n\nimport \"superconductor/services/seal\"\n\nfunc f() { seal.SealDEK(k, d) }\n", syms); len(got) != 0 {
		t.Fatalf("G-L23k FAILED (negative control): a LIVEGATE file was counted as a deterministic caller "+
			"(%v). A livegate test does not run in the round, so it cannot falsify an unreachable claim.", got)
	}
	if got := l23kSealRefsIn("package d0\n\nfunc f() { seal.SealDEK(k, d) }\n", syms); len(got) != 0 {
		t.Fatalf("G-L23k FAILED (negative control): a file that does not import services/seal was counted "+
			"as a caller (%v) — `seal` there is some other package.", got)
	}
}

// l23kShippedSealFuncs builds cmd/scd and reads its symbol table. Dead-code elimination is the point: what
// survives is what main can reach.
func l23kShippedSealFuncs(t *testing.T, repo string) []string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "scd.l23k")
	build := exec.Command("go", "build", "-o", bin, "./cmd/scd")
	build.Dir = repo
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("setup: build cmd/scd: %v\n%s", err, out)
	}
	nm := exec.Command("go", "tool", "nm", bin)
	nm.Dir = repo
	out, err := nm.CombinedOutput()
	if err != nil {
		t.Fatalf("setup: go tool nm: %v\n%s", err, out)
	}
	seen := map[string]bool{}
	for _, line := range strings.Split(string(out), "\n") {
		if m := l23kSymRE.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
			seen[m[1]] = true
		}
	}
	var syms []string
	for s := range seen {
		syms = append(syms, s)
	}
	sort.Strings(syms)
	return syms
}

// l23kTripwireRecipe returns the `tripwire` recipe's lines with full-line comments stripped. It is BOUNDED
// at the next recipe header — scanning to EOF sweeps the following recipes' bodies in and is exactly the
// mis-bounding 24TRIP-P11 measured in gates/D0 (justfile:256, the `test:` body, read as a tripwire).
func l23kTripwireRecipe(t *testing.T, repo string) []string {
	t.Helper()
	// os.ReadFile, NOT a subprocess: `go test`'s cache invalidates on files the TEST BINARY opens, and a
	// file read inside a subprocess is invisible to it. Reading the justfile through `cat` would let
	// `just gates` (which passes no -count=1) report this gate cached-green over an edited justfile.
	raw, err := os.ReadFile(filepath.Join(repo, "justfile"))
	if err != nil {
		t.Fatalf("setup: read justfile: %v", err)
	}
	header := regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*\s*:`)
	var body []string
	var cur strings.Builder
	in := false
	for _, line := range strings.Split(string(raw), "\n") {
		if !in {
			if strings.HasPrefix(line, "tripwire:") {
				in = true
			}
			continue
		}
		if header.MatchString(line) { // bounded: the next recipe begins
			break
		}
		// CONTINUATIONS ARE JOINED, and they were not until this round (REPORT-24SEAL-P5 H-1, the
		// builder's, and it was right). A `\`-continued shell command is ONE command; a scanner that reads
		// it as several makes a rule about the recipe's CONTENT depend on where its author pressed
		// backslash. Measured cost of the old behaviour: G-L23n's fix-property-(3) half (b) demanded `obs`
		// and the test name on one PHYSICAL line, its own printed remediation prescribed the wrapped form,
		// and the gate then rejected the text it had just told the builder to paste. Worse, gates/D0's
		// G0.10 scanner DOES join (`executedJoinedLines`), so the two gates disagreed about what a line is
		// and a form that satisfied one could fail the other. This makes them agree.
		t := strings.TrimRight(line, " \t")
		if strings.HasSuffix(t, `\`) {
			cur.WriteString(strings.TrimSuffix(t, `\`))
			cur.WriteString(" ")
			continue
		}
		cur.WriteString(t)
		joined := cur.String()
		cur.Reset()
		if strings.HasPrefix(strings.TrimSpace(joined), "#") { // a comment is not a claim (docs/04 #5)
			continue
		}
		body = append(body, joined)
	}
	if cur.Len() > 0 { // a trailing continuation with nothing after it — keep it rather than drop it
		body = append(body, cur.String())
	}
	// Anti-vacuity, half two: if the parser found no recipe, every symbol would be "unobserved" and this
	// gate would red for the wrong reason — or, had the check been inverted, pass for the wrong one.
	if !in {
		t.Fatal("VACUOUS: no `tripwire:` recipe found in justfile — this gate parsed nothing.")
	}
	if len(body) == 0 {
		t.Fatal("VACUOUS: the `tripwire:` recipe parsed to zero non-comment lines.")
	}
	// The bound is load-bearing, so prove it held rather than trusting it: the `test:` recipe follows
	// tripwire, and its body must not be inside what we extracted.
	for _, l := range body {
		if strings.Contains(l, "go test ./...") {
			t.Fatalf("VACUOUS: the tripwire recipe extraction ran past its own end and swept in a "+
				"following recipe's body (%q). The bound is wrong; every claim below is unreliable.", strings.TrimSpace(l))
		}
	}
	return body
}

// l23kNamedInAClaim: the symbol must appear on a line that makes a claim about it — an observation or an
// explicit unreachable declaration. Merely appearing somewhere in the recipe is not a claim.
func l23kNamedInAClaim(recipe []string, sym string) bool {
	for _, line := range recipe {
		if !strings.Contains(line, sym) {
			continue
		}
		if strings.Contains(line, "obs ") || strings.Contains(strings.ToUpper(line), "UNREACHABLE") {
			return true
		}
	}
	return false
}
