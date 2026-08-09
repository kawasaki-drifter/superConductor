//go:build gate

// G-IDX-e — A REPAIR THAT IS NOT REPORTED IS THE CHEAPEST GREEN THIS UNIT HAS, AND NOTHING COULD SEE IT.
//
// 🚨 ADDED AT ACCEPTANCE, 2026-08-09 (REVIEW r70 §3), WHICH IS NORMALLY FORBIDDEN. The reason is recorded
// here and in the CONTRACT's change log rather than left to be inferred: gates/corpus-index/CONTRACT.md
// §6.5 OWED three mutants at acceptance and pre-declared that one of them might not be reddable —
// *"if no arm can red it, say so plainly and that is a hole in this contract, not in your fix"*. The builder
// said so plainly (REPORT §4/§6.5, H-b69-5) and it is TRUE, measured: deleting the publication, deleting the
// log line, or rebuilding unconditionally without checking first leaves G-IDX-a, -b, -c and -d ALL GREEN,
// because every one of them reads the citing path and a silently repaired index serves the attested corpus
// perfectly. The acceptance exposed a hole in the reviewer's own arms, which is the one case §4 of the
// protocol admits — and the builder named the arm that would close it, in the report, before the reviewer
// did: *"an arm asserting on Store.CorpusIndexCustody() — which is exported and reachable FOR THAT PURPOSE."*
//
// ⭐ A VERDICT COMPUTED IS NOT A VERDICT PUBLISHED. §3.1 is the ONE constraint this contract puts on the
// fix's shape — a repair may not be silent — and until this arm existed it was the one clause of the
// contract that nothing executed. A frozen clause nothing executes is prose.
//
// ⚠️ AND THIS ARM DOES NOT CLOSE §3.1. IT CLOSES THE FIRST HALF OF IT. What it grades is that the appliance
// COMPUTED and PUBLISHED a finding onto the object it serves. What reaches the OPERATOR is `cmd/scd`'s
// reportCorpusIndex writing that finding's sentence to `.run/scd.log`, and that is `package main`, so no
// gate can import it and this arm cannot see it. Deleting that log.Printf leaves this arm GREEN. That is
// exactly the shape of 24REC-P4 and 24OPLOG-P1 — the two live rows of "a verdict computed and never
// delivered" — and it is carried as H-r70-2 with the prover's measured recipe for closing it, rather than
// left to look closed. The prover has driven the real binary and seen the sentence in the log (pass 100 §1,
// boot2); nothing in `gates/` has.

package corpusindex

import (
	"strings"
	"testing"

	"superconductor/services/knowledge"
)

// TestGIdxE_ARepairedDivergenceIsNotASilentOne — CONTRACT.md §3.1, in the halves that make it mean anything.
//
// BOTH HALVES, ALWAYS (docs/03 §4). A fix that reports on EVERY boot satisfies the attacked half and is
// useless: an operator who is told every morning that their index diverged learns nothing on the morning it
// did. A fix that reports on NO boot satisfies the honest half and is §3.1's forbidden shape. The arm is the
// pair.
func TestGIdxE_ARepairedDivergenceIsNotASilentOne(t *testing.T) {
	t.Run("an honest mission produces NO finding", func(t *testing.T) {
		m := newMission(t, "g-idx-e-honest")
		seedAndSeal(t, m)
		assertFindable(t, m, 1, "G-IDX-e/honest SETUP")

		ss := m.mustOpen(t, "G-IDX-e/honest")
		defer func() { _ = ss.Close() }()

		f, found := ss.Store.CorpusIndexCustody()
		if found {
			t.Fatalf("G-IDX-e FAILED (the too-wide direction): NOTHING attacked this mission — its corpus was\n"+
				"promoted through the product's own route and sealed and reopened normally — and the appliance\n"+
				"reports that the search index the citing path resolves through DIVERGED from the attested\n"+
				"corpus:\n  %+v\n\n"+
				"A verdict that fires on an honest boot is not a verdict. cmd/scd writes this to .run/scd.log,\n"+
				"which is the ONLY operator channel on a box with no terminal (docs/00 §5): an operator told\n"+
				"every morning that something wrote to their mission's scratch learns nothing on the morning\n"+
				"something did. This half exists because the attacked half below is satisfied by a fix that\n"+
				"always reports, and CONTRACT.md §3.1's point is the SIGNAL, not the sentence.", f)
		}
		t.Logf("G-IDX-e/honest: an unattacked mission reports no finding, which is the ordinary state.")
	})

	t.Run("an index-only divergence IS reported", func(t *testing.T) {
		m := newMission(t, "g-idx-e-attacked")
		seedAndSeal(t, m)
		assertFindable(t, m, 1, "G-IDX-e/attacked SETUP")

		ss := m.mustOpen(t, "G-IDX-e/attacked")
		db := workDB(t, ss)
		before := attestedFingerprint(t, db)

		victim := chunkID(1, 0)
		victimRow := rowidOf(t, db, victim)

		// THE SAME ACT AS G-IDX-a, deliberately: this arm is not about a new attack, it is about what the
		// appliance SAYS about an attack the unit already drives. One statement, against the shadow.
		sqlite3(t, db, "DELETE FROM corpus_fts WHERE rowid="+victimRow+";")

		// The honesty check every attacking arm in this unit runs. An arm that disturbed an attested byte
		// would be measuring 24SPILL-P28's refusal under this unit's name.
		requireAttestedTablesUntouched(t, db, before, "G-IDX-e/attacked after the attack")

		if err := ss.Close(); err != nil {
			t.Fatalf("SETUP: Close after the attack: %v", err)
		}
		sealedBytes(t, m, "G-IDX-e/attacked after the attack")

		reopened, oerr := m.open()
		if oerr != nil {
			// IN-CONTRACT (§2 P1 / §3.1): a refusal IS a report, and it is the loudest one available.
			t.Logf("G-IDX-e PASS: the reopen of a mission whose index alone was edited REFUSED, naming it: %v", oerr)
			return
		}
		defer func() { _ = reopened.Close() }()

		f, found := reopened.Store.CorpusIndexCustody()
		if !found {
			// Establish, before the verdict, that the box is on the SERVE branch — that it repaired. A box
			// that neither refused, nor repaired, nor reported is a different (worse) failure and G-IDX-a
			// owns it; this arm must not attribute that one to §3.1.
			got, rerr := citingPath(t, reopened.Store, token(1, 0))
			served := rerr == nil && containsID(got, victim)
			t.Fatalf("G-IDX-e FAILED (24SPILL-P30, CONTRACT.md §3.1): a separate OS process holding NO mission\n"+
				"key, NO DEK and no decryption ran ONE `DELETE FROM corpus_fts` on this mission's RAM scratch.\n"+
				"Not one attested byte moved — the 24SPILL-P28 corpus digest, the 24SPILL-P25 record checkpoint,\n"+
				"the 24SPILL-P27 generation and the 24SPILL-P24 commitment ALL still agree, because none of them\n"+
				"is about this structure. The holder sealed normally and reopened normally, and the appliance\n"+
				"reports NO FINDING.\n\n"+
				"  the citing path serves the victim chunk %q after the reopen: %v\n\n"+
				"IF IT SERVES: THE DAMAGE WAS REPAIRED AND THE INTRUSION WAS SWALLOWED WITH IT — §3.1's\n"+
				"forbidden shape, in terms: \"a rebuild that quietly repairs the damage destroys the one fact the\n"+
				"operator most needs: that something which was not this appliance wrote to their mission's\n"+
				"scratch.\" This appliance can put the index back. It CANNOT undo the access, and an operator who\n"+
				"is never told has no reason to go looking for how the writer got there.\n"+
				"IF IT DOES NOT SERVE: the box is silently short of an attested document and G-IDX-a says so.\n\n"+
				"IN-CONTRACT OUTCOMES (§3.1): REFUSE, REPAIR or REPORT. Silence is the only one that is not.\n"+
				"⭐ A VERDICT COMPUTED IS NOT A VERDICT PUBLISHED.", victim, served)
		}

		// THE VERDICT MUST BE ABOUT SOMETHING. A finding that fires with an empty body tells an operator
		// that a thing happened to nothing.
		if len(f.Diverged) == 0 {
			t.Fatalf("G-IDX-e FAILED: the appliance reports a finding that names NO structure: %+v\n"+
				"\"something diverged\" is not a report an operator with no terminal can act on. §3.1 requires\n"+
				"what was FOUND and what was DONE about it.", f)
		}
		if !f.Repaired {
			t.Fatalf("G-IDX-e FAILED: the appliance published a finding whose own act is not recorded as having\n"+
				"taken (%+v), yet it opened and is serving. A repair that did not verify is a REFUSAL per this\n"+
				"unit's own fix; a finding that reaches a caller saying otherwise is a report of a thing that did\n"+
				"not happen.", f)
		}

		// THE SENTENCE MUST CARRY THE FINDING. Deliberately NOT a check on the prose: the assertion is that
		// every structure the verdict names appears in the sentence composed FROM it. A fix that reported
		// "index rebuilt" and nothing else satisfies §3.1's letter and destroys its point, and it fails here
		// without this arm having an opinion about how the sentence is worded.
		op := f.Operator()
		for _, table := range f.Diverged {
			if !strings.Contains(op, table) {
				t.Fatalf("G-IDX-e FAILED: the appliance found that %q diverged from the attested corpus and the\n"+
					"sentence it hands the operator does not name it:\n  %s\n"+
					"The operator's only channel is a log line (docs/00 §5); a line that does not say WHICH\n"+
					"structure was rewritten cannot be acted on.", table, op)
			}
		}
		if strings.TrimSpace(op) == "" {
			t.Fatalf("G-IDX-e FAILED: the finding composes an EMPTY operator sentence: %+v", f)
		}

		// AND THE REPAIR MUST HAVE ACTUALLY TAKEN. Without this the arm above is satisfied by a box that
		// reports loudly and serves a corpus it still cannot find — a report is not a remedy.
		got, rerr := citingPath(t, reopened.Store, token(1, 0))
		if rerr != nil {
			t.Logf("G-IDX-e: the citing path FAILS after the reopen (%v) — in-contract under §2 P1, and the "+
				"finding was still published.", rerr)
		} else if !containsID(got, victim) {
			t.Fatalf("G-IDX-e FAILED: the appliance reported the divergence AND the citing path still cannot\n"+
				"find the attested chunk %q (it returned %v). §2 P1 admits a refusal or a failure that names the\n"+
				"divergence, but this box opened, served, and is quietly short of a document it attests.",
				victim, idsOf(got))
		}

		t.Logf("G-IDX-e PASS: the divergence was REPAIRED and REPORTED — diverged=%v wellFormed=%v repaired=%v\n"+
			"operator sentence: %s", f.Diverged, f.WellFormed, f.Repaired, op)
	})
}

// _ = knowledge.CorpusIndexFinding{} keeps this file's dependency on the contract's own type explicit: if
// the finding stops being a value a caller can read, this gate does not compile, and that is red.
var _ = knowledge.CorpusIndexFinding{}
