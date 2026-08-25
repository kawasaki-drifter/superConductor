//go:build gate

// A03-LEDGER — THE PERMANENTLY-RED LEDGER IS MADE TO CARRY A SIGNAL.
//
// Authored r60 (2026-08-03) for `OPEN-FINDINGS` `24SPILL-P21` (MED, REVIEWER lane), second remedy:
//
//	⭐ A PERMANENTLY-RED LEDGER CANNOT CARRY A SIGNAL.
//
// WHAT THIS COSTS WHEN IT IS MISSING, MEASURED. `24SPILL-P21` applied a real product mutation that COMPILES
// — `cmd/scd/compute.go`'s `sandbox.WithWorkBase(e.runner, runRoot)` reduced to `runner := e.runner` — and
// swept the whole exam serially: **65 packages, 64 `ok`**, `gates/rest-plaintext ok`, `gates/compute ok`,
// `gates/zeroize-plaintext ok`. It restores TWO closed findings at once (`CENSUS-TRACKB-SEAL-S1 §4` and
// `24SPILL-P18`): the generated code lands in the PROCESS TEMP DIR, on the durable volume, outside every
// destroyer's reach, and is unlinked rather than overwritten. **The only detector in the entire tree that
// moved was `TestA03_NoTestOnlyExports`, from 14 entries to 15** — because `WithWorkBase` lost its one
// production caller — and A03 is **COMMITTED RED BY DESIGN**. Its verdict cannot change. Its only signal was
// the length of a list inside a failure body, which a human would have had to count.
//
// SO THIS GATE ASSERTS THE LEDGER'S MEMBERSHIP, NOT ITS EMPTINESS. It is GREEN when the standing set is
// exactly the frozen set below, and RED — naming the entries and the DIRECTION — when it moves. A03's own
// red is untouched and must stay red: it is the governance-precedes-consumer ledger (`24HOME-P1`), its
// predicate is *at least one production caller*, and greening it is not the goal and never was.
//
// ⚠️ BOTH DIRECTIONS RED, AND DELIBERATELY. An ADDED entry is a new zero-caller export — the regression this
// exists to surface. A REMOVED entry is good news (something got wired or deleted) and it STILL reds,
// because a governance ledger that shrinks silently is the same defect facing the other way: the frozen list
// is only evidence while updating it is a deliberate act with a recorded reason.
//
// ONE LIST, NOT TWO. The census is `a03DeadSet`, extracted verbatim out of `TestA03_NoTestOnlyExports` and
// shared. Two lists that can drift is `24TRIP-P6`'s defect, which this project has already paid for once.
//
// KEYED WITHOUT POSITIONS. `<pkg dir>/<Name>`, never `file:line` — a line number moves on every unrelated
// edit, and a gate that reds on an unrelated edit is a gate that gets weakened.

package antipattern

import (
	"sort"
	"strings"
	"testing"
)

// a03Ledger is the standing set of exported symbols with no production caller, FROZEN at r60
// (2026-08-03, HEAD `7a75cae6`) and measured, not asserted: `go test -tags gate -run
// TestA03_NoTestOnlyExports ./gates/antipattern/` printed exactly these 14.
//
// Each entry is a live governance question, not an accepted state. They are not annotated here on purpose —
// the argument for each belongs in the row or the review that put it there, and a rationale column in a
// frozen list is a place for a stale justification to hide (`the reason present is not the reason true`,
// pass 73).
//
// DISCHARGED 2026-08-22: "services/entail/Activate" acquired its production caller and is REMOVED from the
// ledger, returning it to the 14 frozen at r60. The consumer the ADDED note named as NOT YET LANDED — the
// Phase-4 provisioning step that calls `Activate` in production — is now `cmd/scd/main.go`'s activation
// block (immediately after `s.wireVerbs()`), gated on `SC_ENTAIL_BIN` and falling back to the lexical veto
// when the artifacts are absent. Measured, not assumed: this gate itself reds on the removal, which is what
// this discharge records.
var a03Ledger = []string{
	// ADDED 2026-08-25, reviewer, with reason — the deliberate act this frozen list requires.
	//
	// `ChunkBacksClaim` lost its last production caller to the no-truncated-premise invariant. Every
	// production entailment now goes through the wrapper that (a) prefers a chunk's PARENT span as the
	// premise and (b) REFUSES a premise the tokenizer would truncate, falling back to child-only rather
	// than reasoning over text the model half-read. Unifying those call shapes was the point: a second
	// bare caller is a second place the invariant can be forgotten.
	//
	// It stays EXPORTED because `gates/grounding-support` drives it directly — G-SUP's seven
	// contradiction arms test the veto itself, not the wrapper around it, and a gate that could only
	// reach the veto through production plumbing would be testing two things and blaming one.
	//
	// So this is a genuine zero-production-caller export, which is what this ledger is FOR. It is not a
	// regression to fix; removing the row would mean the veto had grown a second call path.
	"api/grounding/ChunkBacksClaim",
	"api/grounding/CanCiteAs",
	"api/grounding/Validate",
	"api/prompts/Names",
	"services/agent/NewTool",
	"services/guard/Unspotlight",
	"services/knowledge/MakeOrphanScratchForTest",
	"services/plugin/Load",
	"services/plugin/NewManifest",
	"services/seal/NewSEKey",
	"services/seal/NewSealedStore",
	"services/seal/NewSoftwareKey",
	"services/seal/PersistentKeyFromEphemeralForTest",
	"services/seal/SealDEK",
	"services/seal/UnsealDEK",
}

func TestA03Ledger_TheStandingSetIsFrozen(t *testing.T) {
	want := make(map[string]bool, len(a03Ledger))
	for _, k := range a03Ledger {
		want[k] = true
	}
	got := a03DeadSet(t)

	var added, removed []string
	for k, pos := range got {
		if !want[k] {
			added = append(added, k+"   ("+pos+")")
		}
	}
	for k := range want {
		if _, ok := got[k]; !ok {
			removed = append(removed, k)
		}
	}
	sort.Strings(added)
	sort.Strings(removed)

	if len(added) > 0 {
		t.Errorf("A03-LEDGER FAILED — %d exported symbol(s) LOST OR NEVER HAD A PRODUCTION CALLER since this "+
			"ledger was frozen:\n\n  ADDED\n    %s\n\n"+
			"The ledger went from %d to %d.\n\n"+
			"AN ADDITION HERE IS USUALLY NOT A NEW STUB — IT IS AN EXISTING SYMBOL WHOSE CALLER WAS REMOVED.\n"+
			"That is `24SPILL-P21`'s measured shape: a one-line change in `cmd/scd` that COMPILES, leaves 64 of\n"+
			"65 exam packages `ok`, restores two closed HIGH findings, and whose ONLY trace anywhere is this\n"+
			"list getting one entry longer. Before deciding this is bookkeeping, find what stopped calling it.\n\n"+
			"If the addition is intended (a symbol landed ahead of its consumer, which docs/04 #11/#12 permits\n"+
			"only as a recorded governance decision), add it to `a03Ledger` in this file WITH the reason in the\n"+
			"REVIEW that does it. Do not edit this list to make a sweep quiet.",
			len(added), strings.Join(added, "\n    "), len(want), len(got))
	}
	if len(removed) > 0 {
		t.Errorf("A03-LEDGER FAILED — %d entry/entries are NO LONGER in the standing set:\n\n  REMOVED\n    %s\n\n"+
			"The ledger went from %d to %d.\n\n"+
			"THIS IS PROBABLY GOOD NEWS and it still reds. Something acquired a production caller or was\n"+
			"deleted — a discharge, which is what this ledger exists to be worked down toward. Update\n"+
			"`a03Ledger` in this file and say in the REVIEW which row it discharged.\n\n"+
			"It reds because a governance ledger that shrinks SILENTLY is the same defect as one that grows\n"+
			"silently: the frozen list is only evidence while changing it is a deliberate act. A mass removal\n"+
			"is also what a BROKEN CENSUS looks like — if every entry vanished at once, suspect `a03DeadSet`\n"+
			"and `walkGo` before believing the tree got wired.",
			len(removed), strings.Join(removed, "\n    "), len(want), len(got))
	}

	if len(added) == 0 && len(removed) == 0 {
		t.Logf("A03-LEDGER: the standing zero-production-caller set is unchanged at %d entries. A03 itself is "+
			"still RED, by design — this gate reports the ledger's MOVEMENT, which A03's own verdict cannot.",
			len(got))
	}
}
