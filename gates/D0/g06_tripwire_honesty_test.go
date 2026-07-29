//go:build gate

// G0.6 — the tripwire index does not park a tripwire this round could have observed.
//
// OPEN-FINDINGS 24TRIP-P5. `just tripwire` prints two blocks: the ones it EXECUTED, and the ones it could
// not reach, each with the on-box command. The second heading is a capability statement — "no automated
// round can see this" — and the whole never-fired-vs-working distinction (`docs/06`) rests on it being
// true. Four DETERMINISTIC content-guard gates sat under it printing `-tags gate` commands: measured on
// the box, rc=0 ran=1 skip=0 for all four, 2.75 s total. They were unobserved on every unmanned round
// while the operator read a list that said they could not be observed.
//
// It is the SECOND occurrence in the SAME list. 24MUT-P2 fixed it for `worthalook` and the correction is
// recorded verbatim in the recipe; that fix moved two entries up and left four where they were. No mutant
// can catch a mislabelled index — the mutant certifies the gate, and nothing owned the label. So the
// durable invariant gets a gate of its own, which is what should have happened the first time.
//
// THE EFFECT, NOT THE SPELLING. The cheap version of this check is "every parked entry must say
// livegate", which observes a build tag — a token. A `-tags gate` test can still be genuinely
// unreachable (the L2.3 seal family needs a codesigning identity and an unlocked SEP, and is handled
// above the heading with runtime state detection, which is the pattern this pushes future cases into).
// So the parked entries that do NOT declare livegate are RUN, and the gate reds only if one of them
// actually executes green here. A parked entry that skips or reds is honestly parked and is left alone.
package d0

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The parked block starts at the printed HEADING, which is the line carrying both markers. Matching the
// phrase alone is not enough and that is measured, not guessed: this gate's first draft did, and the
// recipe's own comments quote the phrase while explaining the 24MUT-P2 correction, so the block started 100
// lines early and three EXECUTED tripwires were reported as offenders. Same shape as the path rule that
// `gate/` (singular) walked around — the marker has to be the thing itself, not a mention of it.
const (
	parkedHeading = "unreachable-per-round"
	headingMarker = "== TRIPWIRES"
)

func isParkedHeading(l string) bool {
	return strings.Contains(l, headingMarker) && strings.Contains(l, parkedHeading)
}

// tripCmd is one `go test` invocation printed in the tripwire index.
type tripCmd struct {
	raw  string
	tags string
	run  string
	pkg  string
}

func (c tripCmd) declaresLive() bool { return strings.Contains(c.tags, "livegate") }

func TestG06_ParkedTripwiresAreGenuinelyUnreachable(t *testing.T) {
	root := repoRoot(t)
	b, err := os.ReadFile(filepath.Join(root, "justfile"))
	if err != nil {
		t.Fatalf("G0.6 FAILED: no justfile: %v", err)
	}
	recipe := justRecipe(t, string(b), "tripwire")
	if recipe == "" {
		t.Fatal("G0.6 FAILED: no `tripwire` recipe in the justfile. That recipe IS the per-round observation;\n" +
			"without it there is no list to be honest about.")
	}

	// --- Both halves, on a synthesized recipe, before the real one is trusted. -------------------
	//
	// Half one: a deterministic entry parked under the heading is FOUND, however it is laid out. The
	// defect this gate exists for was written across two lines; a scanner that only understood that
	// layout would be defeated by an author who put the command on the index line — which is the
	// `gate/` (singular) lesson, one directory over.
	for _, c := range []struct{ name, body string }{
		{"command on its own line", `
    echo "== TRIPWIRES — unreachable-per-round (LIVE hardware / unbuilt) =="
    echo "  parked-thing -> guard-output/TestX (LIVE)"
    echo "        go test -tags gate -count=1 -run TestX ./gates/guard-output/"
`},
		{"command on the index line", `
    echo "== TRIPWIRES — unreachable-per-round (LIVE hardware / unbuilt) =="
    echo "  parked-thing -> guard-output/TestX   go test -tags gate -count=1 -run TestX ./gates/guard-output/"
`},
		{"tags spelled as a quoted single tag", `
    echo "== TRIPWIRES — unreachable-per-round (LIVE hardware / unbuilt) =="
    echo "        go test -tags 'gate' -count=1 -run TestX ./gates/guard-output/"
`},
	} {
		got := parkedCommands(c.body)
		if len(got) != 1 {
			t.Fatalf("G0.6 FAILED (negative control, %s): the scanner found %d parked commands, want 1.\n"+
				"A check that cannot see the entry it exists to judge reports green forever (docs/04 #3).",
				c.name, len(got))
		}
		if got[0].declaresLive() {
			t.Fatalf("G0.6 FAILED (negative control, %s): a `-tags gate` entry was read as declaring livegate.", c.name)
		}
	}
	// Half two: the rule must not reject everything. An entry that declares livegate is not an offender,
	// and a command ABOVE the heading is not parked at all — the executed block is full of `-tags gate`.
	live := parkedCommands(`
    echo "        go test -tags gate -count=1 -run TestExecuted ./gates/guard-output/"
    echo "== TRIPWIRES — unreachable-per-round (LIVE hardware / unbuilt) =="
    echo "        go test -tags 'gate livegate' -count=1 -run TestG12a ./gates/L1.2/"
`)
	if len(live) != 1 {
		t.Fatalf("G0.6 FAILED (negative control): %d parked commands, want 1 — a command printed ABOVE the\n"+
			"heading is executed, not parked, and counting it would make every recipe fail.", len(live))
	}
	if !live[0].declaresLive() {
		t.Fatal("G0.6 FAILED (negative control): `-tags 'gate livegate'` was not read as declaring livegate.\n" +
			"A rule that flags everything proves nothing about the recipe.")
	}
	// ...and a comment that QUOTES the heading while explaining a past correction does not open the block.
	// This is not hypothetical: it is what this gate's first draft did, and the recipe carries exactly such
	// a comment (the 24MUT-P2 note). It reported three EXECUTED tripwires as parked offenders.
	mention := parkedCommands(`
    # These were PARKED below under "unreachable-per-round (LIVE)" while printing -tags gate commands.
    go test -tags gate -count=1 -run TestGWALd_PullOnly ./gates/worthalook/
    echo "== TRIPWIRES — unreachable-per-round (LIVE hardware / unbuilt) =="
    echo "        go test -tags 'gate livegate' -count=1 -run TestG12a ./gates/L1.2/"
`)
	if len(mention) != 1 {
		t.Fatalf("G0.6 FAILED (negative control): a comment quoting %q opened the parked block — %d commands\n"+
			"found, want 1. A marker that matches a mention of itself flags the whole recipe, and a check\n"+
			"that flags everything gets its assertion loosened until it flags nothing.", parkedHeading, len(mention))
	}
	// ...and the executor itself, both directions, without hardware: a real deterministic gate must be
	// seen to RUN, and a pattern that matches nothing must NOT — the `ran == 0` blindness 24RUN-P1
	// measured one layer down, where a test that never ran still emitted `=== RUN`.
	if !runsGreenHere(t, root, tripCmd{tags: "gate", run: "TestG02b_NoSecondGateDirectory", pkg: "./gates/D0/"}) {
		t.Fatal("G0.6 FAILED (negative control): a known-deterministic gate was not observed to run.\n" +
			"Then no parked entry could ever be caught and this gate is decoration.")
	}
	if runsGreenHere(t, root, tripCmd{tags: "gate", run: "TestG06NoSuchGateAnywhere", pkg: "./gates/D0/"}) {
		t.Fatal("G0.6 FAILED (negative control): a -run pattern matching NO test was reported as running.\n" +
			"`go test` exits 0 with nothing to run; counting that as an observation is exactly the vacuity\n" +
			"this whole list exists to make visible.")
	}

	// --- The recipe itself. ----------------------------------------------------------------------
	if !strings.Contains(recipe, parkedHeading) {
		t.Fatalf("G0.6 FAILED: the tripwire recipe no longer prints an %q heading.\n"+
			"If every tripwire really is observed every round, that is the best possible outcome — delete\n"+
			"this gate and record why. Until then, a missing heading means the distinction between\n"+
			"never-fired and working stopped being printed (docs/06).", parkedHeading)
	}
	parked := parkedCommands(recipe)
	if len(parked) == 0 {
		t.Fatal("G0.6 FAILED: the parked block prints no command at all.\n\n" +
			"Either every tripwire is now observed every round — in which case delete the heading and this\n" +
			"assertion together, and say so in gates/D0/CONTRACT.md — or an edit emptied the block while\n" +
			"leaving the heading, and the operator is reading a capability statement about nothing. The\n" +
			"anti-vacuity half: with no parked entries there is nothing for this gate to judge, and a check\n" +
			"with an empty input set reports success forever.")
	}

	var offenders []string
	for _, c := range parked {
		if c.declaresLive() {
			continue
		}
		if runsGreenHere(t, root, c) {
			offenders = append(offenders, "  "+c.raw)
		}
	}
	if len(offenders) > 0 {
		t.Fatalf("G0.6 FAILED: %d tripwire(s) parked under %q RUN GREEN in this round:\n\n%s\n\n"+
			"That heading is a capability statement — 'no automated round can see this'. These were seen,\n"+
			"here, just now. A gate parked as unreachable is a gate nobody looks at, and the list says it\n"+
			"could not be looked at, so nobody goes looking. Move them into the executed block with their\n"+
			"mutants named (OPEN-FINDINGS 24MUT-P2 did exactly this for worthalook; 24TRIP-P5 is the second\n"+
			"occurrence in the same list).\n\n"+
			"If an entry genuinely needs hardware despite not declaring livegate, it must classify itself at\n"+
			"RUNTIME the way the seal block above the heading does — three distinguishable states, never a\n"+
			"static label.", len(offenders), parkedHeading, strings.Join(offenders, "\n"))
	}
}

// parkedCommands returns every `go test` invocation printed AFTER the unreachable heading.
//
// Deliberately position-based, not line-shape-based: any occurrence of "go test" anywhere in a parked
// line is an entry. A parenthetical note that happens to contain one is judged the same way as an index
// entry — it either runs green here, in which case the reader was told something false, or it does not.
// There is no exemption list, because an exemption list is where the next one hides.
func parkedCommands(recipe string) []tripCmd {
	lines := strings.Split(recipe, "\n")
	start := -1
	for i, l := range lines {
		if isParkedHeading(l) {
			start = i
			break
		}
	}
	if start < 0 {
		return nil
	}
	var out []tripCmd
	for _, l := range lines[start+1:] {
		rest := l
		for {
			k := strings.Index(rest, "go test")
			if k < 0 {
				break
			}
			cmd := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(rest[k:]), `"`))
			out = append(out, parseTripCmd(cmd))
			rest = rest[k+len("go test"):]
		}
	}
	return out
}

func parseTripCmd(cmd string) tripCmd {
	c := tripCmd{raw: cmd}
	f := shellFields(cmd)
	for i := 0; i < len(f); i++ {
		switch {
		case f[i] == "-tags" && i+1 < len(f):
			c.tags = f[i+1]
			i++
		case strings.HasPrefix(f[i], "-tags="):
			c.tags = strings.TrimPrefix(f[i], "-tags=")
		case f[i] == "-run" && i+1 < len(f):
			c.run = f[i+1]
			i++
		case strings.HasPrefix(f[i], "-run="):
			c.run = strings.TrimPrefix(f[i], "-run=")
		case strings.HasPrefix(f[i], "./"):
			c.pkg = f[i]
		}
	}
	return c
}

// shellFields splits on whitespace, honouring single and double quotes — `-tags 'gate livegate'` is one
// argument and a splitter that did not know it would read the tags as just "gate".
func shellFields(s string) []string {
	var out []string
	var cur strings.Builder
	var quote byte
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	for i := 0; i < len(s); i++ {
		ch := s[i]
		switch {
		case quote != 0:
			if ch == quote {
				quote = 0
			} else {
				cur.WriteByte(ch)
			}
		case ch == '\'' || ch == '"':
			quote = ch
		case ch == ' ' || ch == '\t':
			flush()
		default:
			cur.WriteByte(ch)
		}
	}
	flush()
	return out
}

// runsGreenHere executes a printed tripwire command and reports whether it actually OBSERVED something in
// this round: at least one test PASSED and none skipped. A skip, a failure, a build error or an empty
// -run set are all "not observed" — this gate judges the label, not the gate behind it.
func runsGreenHere(t *testing.T, root string, c tripCmd) bool {
	t.Helper()
	if c.pkg == "" || c.run == "" {
		return false // not a runnable index entry (a compile, a fragment) — nothing is claimed about it
	}
	tags := c.tags
	if tags == "" {
		tags = "gate"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "test", "-tags", tags, "-count=1", "-v", "-run", c.run, c.pkg)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		return false
	}
	s := string(out)
	return strings.Contains(s, "--- PASS") && !strings.Contains(s, "--- SKIP")
}
