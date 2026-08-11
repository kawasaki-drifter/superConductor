//go:build gate

// Gate G-RFT-a — AT EVERY DETECTOR THAT CAN PUBLISH A RECORD FAULT, THE ERROR IT PUBLISHES ON MUST SAY
// WHETHER IT IS A STATEMENT ABOUT THE RECORD.
//
// OPEN-FINDINGS `24REC-P10` (HIGH · REVIEWER). `gates/record-fault-truth/CONTRACT.md` §1, §3, §4.
//
// THE DEFECT, MEASURED BY THE PROVER AT `9742797f` (pass 117) end to end through the real ingest handler:
// a client hangs up on `POST /v1/provision/ingest`; the ingest COMPLETES; the served store swaps; and then
// `attestRecord` — handed `r.Context()` — publishes `record verify: query: context canceled` as a TAMPER.
// `/v1/transparency` 503, `/v1/worthalook` 503, all three verbs 503, until reboot, on a box `cmd/scd`'s own
// comments call "not expected to restart". The operator's log carries `RECORD DOES NOT ATTEST … the
// BOOT-TIME verifier walked the append-only record's hash chain and its out-of-table anchor … and they do
// not verify` — a sentence that is false in its particulars, because it never read them — immediately
// before `provision/ingest OK`. The named remedy, *"restore the record or re-provision the mission"*, points
// at a destructive act against an undamaged mission.
//
// ⭐ THE TWO DETECTORS AGREE ON WHAT A TAMPER COSTS AND NOT ON WHAT A TAMPER IS. `publishRecordFault`'s own
// comment claims both route through it *"so the two cannot drift on what a tamper costs"*. The WRITER asks
// `errors.Is(err, ErrRecordUnattested)` — *"did the appliance learn something about the RECORD, or did it
// merely fail to write?"* — and the BOOT/SEAM verifier does not ask it at all. It cannot: `verifyRecord`
// (`services/knowledge/record_chain.go:694-701`) already branches on `errors.As(werr, &verdict)` and renders
// BOTH branches into the same untyped `fmt.Errorf`. The discrimination exists in the package, one level
// down, in `recordVerdict` — and is composed away at `VerifyRecord`'s boundary.
//
// ⭐⭐ WHY `gates/L2.2` `G-L2.2j` CANNOT SEE THIS, AND IT ALREADY HAS THE CANCEL CASE, THE DEADLINE CASE AND
// THE CLOSED-STORE CASE: AN ORACLE IS EXEMPT FROM THE RULE IT ENFORCES. That gate grades `Append` AGAINST
// `VerifyRecord`, which it names in its own prose as *"the ORACLE THE PRODUCT ALREADY SHIPS AND THIS GATE
// DOES NOT AUTHOR"*. The question *"does `VerifyRecord`'s own error distinguish a verdict from a failure to
// read?"* is unaskable inside an exam that has made `VerifyRecord` the definition of the answer. Grading it
// against `Append` here would rotate the exemption by one seat and nothing else. So THIS arm's ground truth
// is its own construction: a record is tampered iff THIS PACKAGE damaged it, and healthy iff this package
// did nothing to it (CONTRACT.md §3).
//
// AND NO MUTANT WOULD HAVE FOUND IT: a mutant deleting the sentinel check from `attestRecord` finds NOTHING
// TO DELETE — the absence IS the shipped state. That is the boundary of a mutant pass, not a gap in one.
//
// WHAT IT ASSERTS, PER CELL OF `{detector} × {record} × {read}` — and only two of the four quadrants are
// determinate (CONTRACT.md §3.1):
//
//	healthy record  × any read      → the detector detected NOTHING; an error MUST NOT be publishable
//	tampered record × healthy read  → the detector detected a TAMPER;  an error MUST be publishable
//	tampered record × broken read   → INDETERMINATE. Observed, printed, NOT GRADED.
//
// WHAT IT DOES NOT ASSERT. It does not require any detector to FAIL on every tamper class — that is the
// converse, `G-L2.2j` refuses it for the same reason and `G-REC-f` owns the relation. Cells returning nil
// are counted and printed, never graded. It does not pin where the discrimination is carried, nor what a
// caller does with it (`G-RFT-c`), nor the blast radius (`24REC-Q1`).
//
// RED AT AUTHORING TIME, and the red is the whole `attestRecord × tampered × healthy-read` column: five
// genuine tampers, all correctly REFUSED by the verifier, none of them distinguishable from a closed laptop.
package recordfaulttruth

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// rftCell is what one drive established. `graded` is false for the indeterminate quadrant.
type rftCell struct {
	err        error
	publish    bool
	graded     bool
	wantPublic bool
	ok         bool
}

// rftKey addresses one cell of the printed grid.
type rftKey struct{ rec, read int }

func TestGRFTa_APublishedRecordFaultIsAStatementAboutTheRecord(t *testing.T) {
	var (
		anyPublishable bool
		failures       []string
	)

	for _, det := range rftDetectors {
		cells := map[rftKey]rftCell{}
		var gradedMustPublish, gradedMustNot int

		for ri, rec := range rftRecords {
			for wi, read := range rftReads {
				name := fmt.Sprintf("%s/%s/%s", det.publisher, rec.name, read.name)
				path := filepath.Join(t.TempDir(), "store.db")

				s := rftSeed(t, path, rec)
				rftDamage(t, path, rec.damage)
				ctx := read.prepare(t, s)

				err := det.ask(t, ctx, s)
				_ = s.Close() // idempotent enough; the closed-store read already closed it.

				cell := rftCell{err: err, publish: publishable(err)}
				if cell.publish {
					anyPublishable = true
				}

				// ANTI-VACUITY clause 3 (CONTRACT.md §4). A BROKEN READ that read fine measured nothing —
				// the shape no longer produces the failure it names, or the detector no longer consults
				// what it names. Either way it must not read as a pass.
				//
				// A HEALTHY read of a damaged record that the detector did not mind is NOT inconclusive:
				// that a detector sees every tamper class is the converse this unit refuses to assert
				// (G-L2.2j's reason, G-REC-f's property). It is counted and printed as `ok`.
				if err == nil && !read.healthy {
					t.Fatalf("G-RFT-a INCONCLUSIVE (%s): this cell exists to make the read FAIL and it\n"+
						"SUCCEEDED, so nothing was classified. Either the shape no longer produces the\n"+
						"failure it names or the detector no longer consults it.", name)
				}

				switch {
				case err == nil:
					// Nothing to classify. Printed as `ok`, graded as nothing.
				case !rec.tampered:
					// DETERMINATE: this gate did nothing to the record and it verified healthy before the
					// drive. Whatever went wrong, the detector learned nothing ABOUT THE RECORD.
					cell.graded, cell.wantPublic = true, false
					cell.ok = !cell.publish
					gradedMustNot++
				case read.healthy:
					// DETERMINATE: this gate broke the record, the read was healthy, and the detector
					// refused. It detected a tamper.
					cell.graded, cell.wantPublic = true, true
					cell.ok = cell.publish
					gradedMustPublish++
				default:
					// INDETERMINATE (CONTRACT.md §3.1).
				}

				if cell.graded && !cell.ok {
					failures = append(failures, fmt.Sprintf("  %-14s | %-52s | %-42s | %s\n      error: %v",
						det.publisher, rec.name, read.name, rftWhy(rec.tampered), err))
				}
				cells[rftKey{ri, wi}] = cell
			}
		}

		t.Logf("G-RFT-a MATRIX — %s, which publishes on the error of %s\n%s",
			det.publisher, det.oracle, rftGrid(cells))

		// ANTI-VACUITY clause 2 (CONTRACT.md §4): a detector that only ever landed in one bucket was never
		// asked to discriminate.
		if gradedMustPublish == 0 || gradedMustNot == 0 {
			t.Fatalf("G-RFT-a INCONCLUSIVE: detector %s occupied only one graded bucket — %d cell(s) that\n"+
				"must publish and %d that must not. A discriminator that is never shown both sides is not\n"+
				"under test. Re-author the axes rather than letting this read as a pass.",
				det.publisher, gradedMustPublish, gradedMustNot)
		}
	}

	// ANTI-VACUITY clause 1 (CONTRACT.md §4): THE INSTRUMENT MUST BITE. If nothing in the whole matrix is
	// publishable, then `publishable()` is dead — and every "must NOT be publishable" cell above passed for
	// a reason that has nothing to do with the appliance.
	if !anyPublishable {
		t.Fatalf("G-RFT-a INCONCLUSIVE: NOT ONE cell in the whole matrix was publishable. The discriminator\n" +
			"this gate reads — knowledge.ErrRecordUnattested, cmd/scd/main.go:135's guard, frozen by\n" +
			"gates/L2.2 G-L2.2j — never returned true, so every negative cell above is vacuous. Either the\n" +
			"sentinel is no longer what the appliance discriminates on (CONTRACT.md §2: then BOTH detectors\n" +
			"and G-L2.2j moved, and this unit must be re-authored, not widened) or the writer's own\n" +
			"discrimination has regressed, which is 24REC-P8 re-opened.")
	}

	if len(failures) > 0 {
		t.Fatalf("G-RFT-a FAILED (24REC-P10) — %d cell(s):\n%s\n\n"+
			"THE PROPERTY (CONTRACT.md §1): the appliance publishes a record fault ONLY on a statement about\n"+
			"the record, at EVERY detector that can publish one — never on a failure to read it, and still on\n"+
			"every tamper it actually detects.\n\n"+
			"A cell marked 'must be publishable' that is not: the detector REFUSED a record this gate\n"+
			"genuinely broke, under a healthy read, and handed back an error indistinguishable from a closed\n"+
			"laptop. Its caller cannot tell them apart, so it must either publish on both — five surfaces\n"+
			"refused until reboot because a browser tab closed (24REC-P7's defect at a second site) — or on\n"+
			"neither, and serve the attacker's rows 200 as fact (24REC-P8, one detector over).\n\n"+
			"A cell marked 'must not be publishable' that is: an error saying nothing about the record is\n"+
			"about to become the appliance's published state, and the sentence the operator gets names a\n"+
			"DESTRUCTIVE remedy against an undamaged mission.\n\n"+
			"⚠️ NOT 'check for context.Canceled' — that passes one column and fails the other two, and it is\n"+
			"the message-match ErrRecordUnattested's own doc rejects by name. The distinction already exists\n"+
			"one level down (services/knowledge/record_chain.go:586, recordVerdict) and is composed away at\n"+
			"verifyRecord:694-701.", len(failures), strings.Join(failures, "\n"))
	}
}

func rftWhy(tampered bool) string {
	if tampered {
		return "MUST be publishable (a tamper this gate made, read healthily)"
	}
	return "must NOT be publishable (nothing was done to this record)"
}

// rftGrid renders the printed matrix CONTRACT.md §4 requires. `✓`/`✗` are graded cells; `·` is the
// indeterminate quadrant, printed precisely so the blind spot is visible rather than absent.
func rftGrid(cells map[rftKey]rftCell) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("  %-54s", "record \\ read"))
	for _, r := range rftReads {
		b.WriteString(fmt.Sprintf("| %-20s ", rftShort(r.name)))
	}
	b.WriteString("\n")
	for ri, rec := range rftRecords {
		b.WriteString(fmt.Sprintf("  %-54s", rftShort54(rec.name)))
		for wi := range rftReads {
			c := cells[rftKey{ri, wi}]
			b.WriteString(fmt.Sprintf("| %-20s ", rftCellText(c)))
		}
		b.WriteString("\n")
	}
	b.WriteString("  legend: ok = no error · PUB = publishable · not-pub = not publishable · " +
		"✓ graded pass · ✗ GRADED FAIL · · not graded (§3.1)")
	return b.String()
}

func rftCellText(c rftCell) string {
	switch {
	case c.err == nil:
		return "ok"
	case !c.graded && c.publish:
		return "PUB ·"
	case !c.graded:
		return "not-pub ·"
	case c.ok && c.publish:
		return "PUB ✓"
	case c.ok:
		return "not-pub ✓"
	case c.publish:
		return "PUB ✗"
	default:
		return "not-pub ✗"
	}
}

func rftShort(s string) string {
	if i := strings.Index(s, " ("); i > 0 {
		s = s[:i]
	}
	if len(s) > 20 {
		s = s[:20]
	}
	return s
}

func rftShort54(s string) string {
	if len(s) > 54 {
		return s[:51] + "..."
	}
	return s
}
