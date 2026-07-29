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

package l23gate

import (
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
		"claim (observed or declared unreachable): %s", strings.Join(shipped, ", "))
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
		if strings.HasPrefix(strings.TrimSpace(line), "#") { // a comment is not a claim (docs/04 #5)
			continue
		}
		body = append(body, line)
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
