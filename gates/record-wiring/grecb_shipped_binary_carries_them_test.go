//go:build gate

// Gate G-REC-b — THE SHIPPED PRODUCTION BINARIES CONTAIN THE RECORD'S WRITER AND ITS VERIFIER.
//
// OPEN-FINDINGS 24REC-P4 and 24REC-P5 (both HIGH), the structural half. gates/record-wiring/CONTRACT.md §3.
//
// WHAT THIS ASKS THAT THE BEHAVIOURAL GATES CANNOT. G-REC-a and G-REC-c drive the daemon built with
// SCD_BUILD_TAGS=gate, because that is the only build whose model answers deterministically. A writer or a
// verifier wired ONLY into that build would satisfy both of them and ship nothing. This gate links the
// PRODUCTION build — no tag, the artifact `just build` produces — and asks the linker.
//
// WHY THE LINKER IS THE ORACLE. `24REC-P5` was measured three ways and this was the first: a symbol absent
// from a linked binary is unreachable from `main`. The compiler alone is weaker (renaming proves nothing
// about a caller that is itself dead) and `grep` is weaker still — every reference to VerifyRecord in this
// tree is under gates/ or in prose, and a census by grep cannot tell those from a production call.
//
// AND THE TRAP, PAID FOR ONCE ALREADY. Without `-gcflags='all=-l'` the oracle LIES: Go inlines small
// functions and their symbols vanish from the binary, so an ALIVE function reads as absent. The prover's
// first census called 77 exported symbols dead; with inlining disabled the honest number was 42. That is why
// every build below passes `-l`, and why the first thing this gate asserts is a KNOWN-ALIVE control in the
// same package — an oracle that cannot see a symbol it must see is INCONCLUSIVE, never a pass.
//
// RED at authoring time, measured by the reviewer at 93db1454 over the production link of ./cmd/scd:
// `(*Store).Query` 1, `(*Store).Retrieve` 1, `(*Store).InstallAnchorKey` 1, 127 knowledge symbols in all —
// and `(*Store).Append` 0, `(*Store).VerifyRecord` 0.
package recordwiring

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The shipped commands (docs/05 §3). Either may legitimately be the one that carries the record's wiring:
// 24REC-P5 names `superd` boot fail-closed and an scd-side store-open/per-read/operator-verb path as design
// FORKS, so the requirement is "in at least one shipped binary", never "in scd".
var shippedCommands = []string{"./cmd/scd", "./cmd/superd"}

const knowledgePkg = "superconductor/services/knowledge"

// The two symbols the findings are about.
var required = []struct{ sym, why string }{
	{knowledgePkg + ".(*Store).Append",
		"the record's ONLY INSERT (24REC-P4). Absent from every shipped binary, the append-only record has " +
			"no production writer and `[]` is its fixed point."},
	{knowledgePkg + ".(*Store).VerifyRecord",
		"the whole of *raw DDL is DETECTED* (24REC-P5) — the hash chain and the MAC'd anchor, the payload of " +
			"24REC-P1/-P2/-P3 and 24WIRE-P1. Absent from every shipped binary, nothing the appliance ships " +
			"ever checks the record it serves."},
}

// aliveControl is a method on the SAME type in the SAME package that is known to be reached from main
// (cmd/scd's handleTransparency and handleWorthALook both Query the store). If the census cannot see THIS,
// the census is broken — wrong build, wrong flags, wrong symbol form — and the run is inconclusive.
const aliveControl = knowledgePkg + ".(*Store).Query"

// productionOnly is a symbol that exists ONLY under //go:build gate (cmd/scd/verbs_gate.go's fixture
// retrieval seam). Its PRESENCE would mean this census linked a fixture build and is therefore not looking
// at what the appliance ships — the one way this gate could go green over the defect.
const productionOnly = "main.fixtureRetrieve"

func TestGRECb_ShippedBinariesCarryTheRecordWiring(t *testing.T) {
	clone := cloneHEAD(t)
	out := t.TempDir()

	symbolsPerBinary := map[string]string{}
	for _, cmdPath := range shippedCommands {
		bin := filepath.Join(out, strings.TrimPrefix(cmdPath, "./cmd/"))
		// NO build tag: this is the production artifact. -gcflags='all=-l' disables inlining tree-wide so
		// that ABSENCE means unreachable rather than folded away.
		if o, err := runIn(t, clone, nil, "go", "build", "-gcflags=all=-l", "-o", bin, cmdPath); err != nil {
			t.Fatalf("G-REC-b INCONCLUSIVE: the production build of %s failed, so no census was taken.\n%v\n%s",
				cmdPath, err, o)
		}
		if fi, err := os.Stat(bin); err != nil || fi.Size() == 0 {
			t.Fatalf("G-REC-b INCONCLUSIVE: %s produced no binary at %s.", cmdPath, bin)
		}
		nm, err := runIn(t, clone, nil, "go", "tool", "nm", bin)
		if err != nil {
			t.Fatalf("G-REC-b INCONCLUSIVE: `go tool nm %s` failed: %v\n%s", bin, err, nm)
		}
		symbolsPerBinary[cmdPath] = nm
	}

	// --- Anti-vacuity 1: the census reads a real symbol table. ---------------------------------------
	scd := symbolsPerBinary["./cmd/scd"]
	if n := strings.Count(scd, "superconductor/"); n < 100 {
		t.Fatalf("G-REC-b INCONCLUSIVE: the ./cmd/scd census found only %d `superconductor/` symbols. A symbol\n"+
			"table this thin is not the appliance; an empty input set reports success forever.", n)
	}

	// --- Anti-vacuity 2: it is a PRODUCTION link, not a fixture one. ---------------------------------
	for cmdPath, nm := range symbolsPerBinary {
		if strings.Contains(nm, productionOnly) {
			t.Fatalf("G-REC-b INCONCLUSIVE: %s was linked with the `gate` build tag — %q is present. This census\n"+
				"must ask what the appliance SHIPS; a fixture build is the one thing that could satisfy it while\n"+
				"the shipped artifact carries nothing (docs/08 §3: a path that fabricates model output must not\n"+
				"exist in a production build).", cmdPath, productionOnly)
		}
	}

	// --- Anti-vacuity 3: a KNOWN-ALIVE symbol of the same shape is found. ----------------------------
	//
	// This is the control the prover's own first census lacked, and lacking it is what made 77 symbols
	// read as dead when 35 of them were merely inlined.
	if !strings.Contains(scd, aliveControl) {
		t.Fatalf("G-REC-b INCONCLUSIVE: the control symbol %q is ABSENT from the production ./cmd/scd link.\n"+
			"cmd/scd's handleTransparency and handleWorthALook both call it, so it must be there. Its absence\n"+
			"means the oracle cannot see methods of this type at all — wrong flags, wrong symbol form, or\n"+
			"inlining still on — and NOTHING below would mean anything. This gate does not pass on a blind\n"+
			"oracle.", aliveControl)
	}

	// --- The assertions. ----------------------------------------------------------------------------
	for _, r := range required {
		var found []string
		for cmdPath, nm := range symbolsPerBinary {
			if strings.Contains(nm, r.sym) {
				found = append(found, cmdPath)
			}
		}
		if len(found) == 0 {
			t.Errorf("G-REC-b FAILED: %s is in NO shipped binary (%s), built without the gate tag and with\n"+
				"inlining disabled.\n\n  why it matters: %s\n\n"+
				"The control %q IS present in the same link, so this is not a blind census: the symbol is not\n"+
				"there because nothing reachable from `main` refers to it. Every reference in the tree is under\n"+
				"gates/ or in prose — which is to say the EXAM is the only thing that has ever called it.\n\n"+
				"Until a production path reaches it, this is correctly RED.",
				r.sym, strings.Join(shippedCommands, ", "), r.why, aliveControl)
		}
	}
}
