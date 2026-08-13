//go:build gate

// G0.13 — the tripwire VERDICT carries the membership meta-gate; a set-membership checker cannot
// certify its own presence in the set that runs it, so the round's GREEN emission must run it.
//
// OPEN-FINDINGS 24TRIP-P18 (prover 149). G0.10 (TestG10_EverySection3TripwireHasALine) is the membership
// meta-gate: it scans the `tripwire` recipe and reds when any `declaredIndex` line has no `obs`
// observation — the deletion vector 24TRIP-P7 opened. r119 put G0.10 on the per-round wire as its own
// `obs` line, `meta-gate-membership`, and claimed a fixed point: "removing any of the three new lines is
// caught by the run that still happens." That claim is FALSE for one of the three. G0.10 runs per round
// ONLY via the `meta-gate-membership` obs line and NOTHING ELSE in the recipe invokes it. Delete that one
// line (keep its `declaredIndex` entry — an asymmetric deletion) and G0.10 never runs: the membership
// invariant is unchecked, `just tripwire` still exits 0 and still prints `deterministic subset GREEN`, and
// the disappearance is silent — the 24TRIP-P7/P16/P17 camouflage class at the ROOT of the fixed point.
// MEASURED by the prover (Case C): asymmetric deletion of `meta-gate-referent` (runs G0.11) reds — G0.10
// still runs and catches it; asymmetric deletion of `meta-gate-membership` (runs G0.10 itself) exits 0
// GREEN. A membership checker models "a line is missing from the set it checks", not "the checker is
// missing from the set that runs it".
//
// WHY r119's MUTANTS MISSED IT (`docs/06` §0). Each `g10-delete-the-*-observation` mutant deletes an obs
// line and then hand-runs `go test -run TestG10 ./gates/D0/` DIRECTLY — it measures "does G0.10, when run,
// notice the deletion", never "does the per-round RECIPE still run G0.10 after the deletion". The
// membership mutant deletes the membership line and then runs the very test whose per-round invocation it
// deleted, observing a red the actual round never reaches.
//
// THE TERMINATING FIX, AND WHY IT IS NOT ANOTHER TOWER LEVEL. r118/r119 refused a per-round G0.13 CARRIER
// that watches G0.10, because that carrier would itself be an unobserved gates/D0 meta-gate and would need
// watching in turn — the infinite tower. This gate is NOT that. It adds NO per-round obs line and NO
// `declaredIndex` entry; it is a FROZEN acceptance gate that asserts a structural property of the round's
// VERDICT: the terminal step that emits `deterministic subset GREEN` must first RUN the membership
// meta-gate and refuse GREEN if it reds. That collapses the self-reference — G0.10's execution is carried
// by the one act every passing round performs (emitting the verdict), not by a deletable sibling line — so
// removing the membership observation cannot yield a green round: the verdict run scans the recipe, finds
// `meta-gate-membership` declared with no obs line, and reds. The only silent removal left is a hostile
// edit to the verdict block AND this gate together, a frozen-harness edit under gates/D0/CONTRACT.md +
// PROMPT-REVIEW §4 — the irreducible bottom the prover named ("the terminating shape is
// verdict-carries-membership, not one-more-line").
//
// WHY THE RUN IS INDIRECTED THROUGH A SCRIPT. The membership run cannot be a bare `go test` line in the
// `tripwire` recipe body: G0.6's `parkedCommands` extracts EVERY `go test` substring below the parked
// heading (where the verdict lives) and reds if it runs green, so a bare `go test` in the verdict would
// red G0.6. The run therefore lives in `scripts/tripwire-membership.sh` (reviewer-authored, like
// `scripts/tripwire-observe.sh`), and the verdict calls that script coupled to `exit 1`. This gate checks
// BOTH ends: the verdict CALLS the backstop and gates GREEN on it, and the backstop RUNS the membership
// meta-gate.
package d0

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The load-bearing referents, verbatim. `membershipTest` is the meta-gate the verdict must run;
// `backstopScript` is the reviewer script it runs it through; `membershipLabel` is the obs line whose
// asymmetric deletion is the finding.
const (
	membershipTest  = "TestG10_EverySection3TripwireHasALine"
	backstopScript  = "scripts/tripwire-membership.sh"
	membershipLabel = "meta-gate-membership"
	greenVerdict    = "deterministic subset GREEN"
	detVerdict      = `"$det" -ne 0`
)

// verdictGuardPrefix is the canonical, unconditional shape the verdict's membership call must take: the
// backstop invocation is the FIRST token on the line (so `if false; then bash …` — a neutered guard on
// one line — does not match), and the line couples failure to `exit 1`. Anything cleverer than the
// canonical shape reads as absent, which is the safe direction: a verdict that does not obviously run the
// membership backstop is treated as not running it.
const verdictGuardPrefix = "bash " + backstopScript

// indentOf returns the leading whitespace of a line — the nesting probe. The verdict's own `if [ "$det"
// … ]` sits at the recipe's base indentation; a guard nested inside a control block (`if false; then` on
// its own line) is indented deeper, and a guard at a different indent than its sibling verdict statements
// is not the unconditional gate on GREEN it claims to be.
func indentOf(l string) string {
	return l[:len(l)-len(strings.TrimLeft(l, " \t"))]
}

// verdictProblems reports every way the `tripwire` recipe's verdict could reach `deterministic subset
// GREEN` WITHOUT having run the membership meta-gate. It reads the joined recipe (continuations folded)
// exactly as G0.7/G0.10 do, and it is deliberately position-aware: a membership call after the GREEN echo
// gates nothing.
func verdictProblems(recipe string) []string {
	var problems []string
	lines := recipeLines(recipe)

	greenIdx, detIdx := -1, -1
	for i, l := range lines {
		if greenIdx < 0 && strings.Contains(l, greenVerdict) {
			greenIdx = i
		}
		if detIdx < 0 && strings.Contains(l, detVerdict) {
			detIdx = i
		}
	}
	if greenIdx < 0 {
		return []string{"the recipe prints no `" + greenVerdict + "` verdict — there is no green emission " +
			"for the membership run to gate, which means the verdict this gate is about is gone"}
	}
	if detIdx < 0 {
		return []string{"the recipe has no `" + detVerdict + "` verdict check — the verdict block G0.7 and " +
			"this gate both anchor on is gone"}
	}
	base := indentOf(lines[detIdx])

	// Scan the verdict region — everything before the GREEN echo — for the unconditional membership call.
	found := false
	for i := 0; i < greenIdx; i++ {
		l := lines[i]
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "#") {
			continue // a comment describing the mechanism is not the mechanism (docs/04 #5)
		}
		if !strings.HasPrefix(t, verdictGuardPrefix) {
			continue
		}
		// It is the canonical call. Now it must be unconditional (base indent, not nested) and must
		// couple failure to exit — otherwise the round runs the membership check and ignores its verdict.
		if indentOf(l) != base {
			problems = append(problems, "the membership backstop call is indented deeper than the verdict "+
				"("+detVerdict+" sits at "+itoa(len(base))+" columns) — a call nested inside a control "+
				"block is not the unconditional gate on GREEN it must be")
			continue
		}
		if !strings.Contains(l, "exit 1") {
			problems = append(problems, "the verdict calls the membership backstop but does not `exit 1` on "+
				"its failure — the round would run the check and then print GREEN regardless: "+t)
			continue
		}
		found = true
	}
	if !found && len(problems) == 0 {
		problems = append(problems, "the `tripwire` verdict does not run the membership meta-gate before it "+
			"prints `"+greenVerdict+"`. G0.10 runs per round only via the deletable `"+membershipLabel+
			"` obs line, so deleting that line silently retires the membership check for every tripwire "+
			"(24TRIP-P18). The verdict must call `"+verdictGuardPrefix+" … || { …; exit 1; }` at base "+
			"indentation before the GREEN echo, so a recipe missing any declared observation cannot go green.")
	}
	return problems
}

// backstopProblems reports every way `scripts/tripwire-membership.sh` could fail to run the membership
// meta-gate — the far end of the wiring. A verdict that faithfully calls a script that runs nothing is a
// verdict that gates GREEN on nothing.
func backstopProblems(root string) []string {
	b, err := os.ReadFile(filepath.Join(root, backstopScript))
	if err != nil {
		return []string{"there is no `" + backstopScript + "` for the verdict to call — the membership " +
			"backstop the fix installs is missing, so the verdict's call fails closed (correct) but the " +
			"mechanism is not present: " + err.Error()}
	}
	// Read only the EXECUTABLE lines. This script's own comments mention `go test`, the membership test
	// name and `./gates/D0/` (they explain the mechanism), so a substring check over the whole file is
	// fooled by a mutation that neuters the executing line while leaving the prose — the `docs/04` #5
	// shape, and the mutant pass caught exactly this in the first draft of this gate (REVIEW-r120 §errors).
	var code []string
	for _, l := range strings.Split(string(b), "\n") {
		t := strings.TrimSpace(l)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		code = append(code, l)
	}
	s := strings.Join(code, "\n")
	var problems []string
	if !strings.Contains(s, "go test") {
		problems = append(problems, backstopScript+" never runs `go test` on an executable line — it cannot run the membership meta-gate")
	}
	if !strings.Contains(s, membershipTest) {
		problems = append(problems, backstopScript+" does not select `"+membershipTest+"` on an executable line — it runs some other "+
			"test (or all of them), not the membership meta-gate the verdict needs")
	}
	if !strings.Contains(s, "./gates/D0/") {
		problems = append(problems, backstopScript+" does not target `./gates/D0/` on an executable line — the membership meta-gate "+
			"lives there, and a run against another package observes nothing about membership")
	}
	return problems
}

// dropObsBlock removes the physical `obs --label "…labelSub…"` line and its backslash continuations from a
// recipe — the exact asymmetric deletion the finding is about, so the effect half can prove the meta-gate
// the verdict runs actually reds on it.
func dropObsBlock(recipe, labelSub string) string {
	phys := strings.Split(recipe, "\n")
	var out []string
	i := 0
	for i < len(phys) {
		t := strings.TrimSpace(phys[i])
		if strings.HasPrefix(t, "obs ") && strings.Contains(phys[i], `--label`) && strings.Contains(phys[i], labelSub) {
			// skip this line and every continuation line
			for i < len(phys) && strings.HasSuffix(strings.TrimRight(phys[i], " \t"), `\`) {
				i++
			}
			if i < len(phys) {
				i++ // the final (non-continued) physical line of the block
			}
			continue
		}
		out = append(out, phys[i])
		i++
	}
	return strings.Join(out, "\n")
}

// itoa is a tiny local int->string so the problem strings need no fmt import churn.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var d []byte
	for n > 0 {
		d = append([]byte{byte('0' + n%10)}, d...)
		n /= 10
	}
	if neg {
		d = append([]byte{'-'}, d...)
	}
	return string(d)
}

func TestG13_VerdictCarriesMembership(t *testing.T) {
	root := repoRoot(t)
	b, err := os.ReadFile(filepath.Join(root, "justfile"))
	if err != nil {
		t.Fatalf("G0.13 FAILED: no justfile: %v", err)
	}
	recipe := justRecipe(t, string(b), "tripwire")
	if recipe == "" {
		t.Fatal("G0.13 FAILED: no `tripwire` recipe in the justfile. That recipe IS the per-round\n" +
			"observation; with it gone there is no verdict for this gate to be about.")
	}

	// --- Half one: the scanner, on synthesized verdicts. Every control is a way this gate could report
	// green over the defect it exists for, or red over a legitimate verdict. ----------------------------
	base := "    " // the recipe's base indentation
	guard := verdictGuardPrefix + ` || { echo "TRIPWIRE FAILED: membership meta-gate G0.10 red (24TRIP-P18)."; exit 1; }`
	mkVerdict := func(mid string) string {
		return "" +
			base + `echo "== TRIPWIRES — unreachable-per-round (LIVE hardware / unbuilt), NOT proven ==="` + "\n" +
			mid +
			base + `if [ "$det" -ne 0 ]; then` + "\n" +
			base + `  echo "TRIPWIRE FAILED: a property regressed."; exit 1` + "\n" +
			base + `fi` + "\n" +
			base + `echo "TRIPWIRE: ` + greenVerdict + ` — every line above printed its own OBSERVED count."` + "\n"
	}
	for _, c := range []struct {
		name    string
		mid     string
		wantBad bool
	}{
		{"the legitimate shape: unconditional call, exit 1, before GREEN", base + guard + "\n", false},
		{"no membership call at all (the state at HEAD before the fix)", "", true},
		{"the call is commented out", base + "# " + guard + "\n", true},
		{"the call runs but ignores the verdict (no exit 1)", base + verdictGuardPrefix + " || true\n", true},
		{"the call is neutered on one line by `if false`", base + "if false; then " + guard + "; fi\n", true},
		{"the call is nested (indented) inside a control block", base + "  " + guard + "\n", true},
		{"the call is AFTER the GREEN echo (gates nothing)",
			"", false}, // handled specially below
	} {
		if c.name == "the call is AFTER the GREEN echo (gates nothing)" {
			after := mkVerdict("") + base + guard + "\n"
			if len(verdictProblems(after)) == 0 {
				t.Fatalf("G0.13 FAILED (negative control, %s): a membership call printed AFTER the GREEN\n"+
					"echo gates nothing, yet the scanner accepted the verdict. Position is load-bearing.", c.name)
			}
			continue
		}
		got := verdictProblems(mkVerdict(c.mid))
		if c.wantBad && len(got) == 0 {
			t.Fatalf("G0.13 FAILED (negative control, %s): the scanner accepted a verdict that does NOT\n"+
				"unconditionally run the membership meta-gate before GREEN. A gate that cannot see this\n"+
				"defect reports green over exactly the round the finding is about.", c.name)
		}
		if !c.wantBad && len(got) > 0 {
			t.Fatalf("G0.13 FAILED (negative control, %s): the scanner rejected a LEGITIMATE verdict: %v\n"+
				"A gate that flags the correct shape gets loosened until it flags nothing (docs/04 #5).", c.name, got)
		}
	}

	// --- Half two: the meta-gate the verdict runs actually has teeth. Reusing G0.10's own membership
	// scan (observedIndex + membershipProblems), the asymmetric deletion of `meta-gate-membership` must
	// red it, and the intact recipe must not — so the verdict's `go test TestG10` will red on the finding
	// and pass otherwise. This is the effect the verdict wiring is FOR. -----------------------------------
	if p := membershipProblems(recipe, declaredIndex); len(p) > 0 {
		t.Fatalf("G0.13 FAILED (effect control): the intact recipe already reports membership problems, so\n"+
			"the teeth demonstration below cannot distinguish the deletion from the baseline: %v", p)
	}
	deleted := dropObsBlock(recipe, membershipLabel)
	if deleted == recipe {
		t.Fatalf("G0.13 FAILED (effect control): could not find the `%s` obs block to delete — the label\n"+
			"this gate anchors on has moved; re-point it and record the reason in gates/D0/CONTRACT.md.", membershipLabel)
	}
	if p := membershipProblems(deleted, declaredIndex); len(p) == 0 {
		t.Fatalf("G0.13 FAILED (effect control): deleting the `%s` obs line did NOT red the membership scan.\n"+
			"Then running G0.10 at the verdict would not catch the deletion and the fix is inert.", membershipLabel)
	}

	// --- The recipe itself, and the backstop script. This is the RED-at-HEAD assertion: at HEAD the
	// verdict runs no membership check and the backstop script does not exist. -----------------------------
	if problems := verdictProblems(recipe); len(problems) > 0 {
		t.Fatalf("G0.13 FAILED — the tripwire verdict does not carry the membership meta-gate (24TRIP-P18):\n\n"+
			"  - %s\n\n"+
			"The verdict must call `%s … || { …; exit 1; }` at base indentation before it prints `%s`, and\n"+
			"`%s` must run `go test -run %s ./gates/D0/`. See gates/D0/CONTRACT.md's 24TRIP-P18 row.",
			strings.Join(problems, "\n  - "), verdictGuardPrefix, greenVerdict, backstopScript, membershipTest)
	}
	if problems := backstopProblems(root); len(problems) > 0 {
		t.Fatalf("G0.13 FAILED — the membership backstop the verdict calls does not run the meta-gate:\n\n  - %s",
			strings.Join(problems, "\n  - "))
	}
}
