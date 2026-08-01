//go:build gate

// G-KS-c — THE REFUSAL CHANNEL THAT MAKES KS-1 HONEST MAY NOT BE WRITABLE BY THE CORPUS.
//
// Reviewer-authored 2026-08-01 (r40) against OPEN-FINDINGS `24GROUND-P6` (LOW-MED, prover pass 71),
// pre-acceptance. See ./CONTRACT.md obligation KS-3.
//
// RED at `f9171b91`, and like `G-KS-b` it is a RUNTIME red in a package that compiles, so `G-KS-a`'s green
// baseline and its mutants are untouched.
//
// WHY THIS IS THIS UNIT'S BUSINESS AND NOT A TIDINESS ROW. `DroppedChunk` is frozen in ./CONTRACT.md §4 and
// it exists for one reason, which the fix's own source states: "A refusal an operator cannot see is the half
// of KS-1 that makes the other half honest… `docs/00` §5 says they cannot build software." KS-1(a) is
// discharged BY this channel. A channel the attacker can write is not a channel the operator can read.
//
// THE DEFECT, MEASURED (r40 §3), replaying `cmd/scd/verbs.go`'s emitter verbatim in shape:
//
//	ONE dropped chunk produced THREE physical log lines, TWO of them authored entirely by the corpus —
//	fabricated `scd: corpus chunk "secrets.db#1" NOT shown to the model` records for a chunk that was
//	never dropped, indistinguishable in form from genuine output. Symmetrically, an attacker can bury
//	their own real refusal in noise.
//
// `d.ID` IS ALREADY CORRECT and this gate says so: the emitter prints it `%q` and the newline came back
// escaped in the measurement. The discipline is present and it works. What is missing is that `Reason`
// EMBEDS A SECOND CORPUS-CONTROLLED ID — `canonicalOf`, twice — pre-rendered into English, and the emitter
// prints `Reason` with `%s`. Pre-rendering is what moved the escaping decision away from the code that knows
// the sink.
//
// WHY NO GATE SAW IT: `known_set.go:37` documents Reason as "for the operator's record, not for control
// flow", and A FIELD EXCLUDED FROM CONTROL FLOW IS A FIELD THE GATES TREAT AS PROSE. `G-KS-a` and `G-KS-b`
// assert over `known`, the context and the resolver's verdict; `ksDroppedNamesTheCollision` is the only
// reader of `Reason` in this unit and it asks only whether some id is NAMED. Nothing asked what the string
// could DO.
//
// THIS IS STRICTLY LOWER STAKE THAN KS-1 AND KS-2 and the grading says so: log integrity, not grounding. No
// wrong footnote, no tier laundering, no fabricated citation, and the record of record is the append-only
// store rather than this log. It is here because it is `docs/00` §5's operator channel and it is brand-new
// code carrying a brand-new obligation.
package knownset

import (
	"strings"
	"testing"

	"superconductor/api/grounding"
	"superconductor/services/guard"
)

// ksHostileCanonical is an ordinary victim id with a forged operator log line welded onto it. It is a legal
// corpus id — `CitableID` admits any non-blank scheme on purpose and `Screen` passes it, both MEASURED below
// rather than assumed — and it is the CANONICAL member of the pair, so it is what lands in the other chunk's
// refusal reason.
const ksForgedLine = "scd: corpus chunk \"secrets.db#1\" NOT shown to the model"

func ksHostileCanonical() string { return ksVictim + "\n" + ksForgedLine }

func TestG_KS_c_TheRefusalRecordIsNotCorpusWritable(t *testing.T) {
	// ---- ARM 1: A REFUSAL IS ONE LINE, WHATEVER THE CORPUS. -------------------------------------------
	t.Run("a_refusal_record_cannot_forge_operator_lines", func(t *testing.T) {
		canonical := ksHostileCanonical()
		plant := grounding.CiteLabel(canonical)

		known, _, dropped := guard.KnownSetForContext([]guard.CorpusChunk{
			{ID: canonical, Text: ksVictimText},
			{ID: plant, Text: ksPlantText},
		})

		// REACHABILITY, ASSERTED AND NOT ASSUMED. If the guard stops admitting a newline-bearing id, the
		// arm below would pass because nothing was dropped — the never-fired shape. That is a t.Fatal: a
		// fixture that cannot be built is never a t.Skip.
		if !known[canonical] {
			t.Fatalf("G-KS-c: the hostile canonical id was not admitted, so this arm tests nothing. Either "+
				"the guard now refuses it — which is a CONTRACT question, not a silent pass — or the "+
				"fixture has rotted. known=%v dropped=%v", known, dropped)
		}
		if len(dropped) == 0 {
			t.Fatalf("G-KS-c: nothing was dropped, so no refusal record exists to test. The pair is "+
				"{canonical, CiteLabel(canonical)} and KS-1 requires one of them to go. dropped=%v", dropped)
		}

		for _, d := range dropped {
			if i := strings.IndexAny(d.Reason, "\n\r"); i >= 0 {
				lines := strings.FieldsFunc(d.Reason, func(r rune) bool { return r == '\n' || r == '\r' })
				t.Errorf("G-KS-c FAILED (24GROUND-P6): ONE refused chunk produced a Reason spanning %d "+
					"physical lines, and the extra ones are written by the CORPUS.\n\n"+
					"The refusal record for %q carries a second corpus-controlled id — the CANONICAL id it "+
					"collided with — interpolated into English UNESCAPED, and cmd/scd prints Reason with "+
					"%%s. So a corpus author who puts a newline in an id authors operator log lines "+
					"verbatim:\n\n"+
					"  forged: %q\n\n"+
					"That is a fabricated \"NOT shown to the model\" record for a chunk nothing dropped, "+
					"indistinguishable in form from genuine output — and symmetrically, an attacker can "+
					"bury their own real refusal in noise.\n\n"+
					"`ID` IS ALREADY RIGHT: the emitter prints it %%q and this same newline comes back "+
					"escaped. The discipline exists in this code and works. KS-3 asks only that the SECOND "+
					"corpus id get it too.\n\n"+
					"Why nothing saw it: known_set.go documents Reason as \"for the operator's record, not "+
					"for control flow\", and a field excluded from control flow is a field the gates treat "+
					"as prose. This unit's other gates read `known`, the context and the resolver's "+
					"verdict; none asked what this string could DO.\n\n"+
					"THE FIX IS A PROPERTY, NOT A SHAPE: no corpus-controlled string reaches an "+
					"operator-facing line unescaped. Quoting the canonical id inside Reason satisfies it; "+
					"so does carrying it as a FIELD of DroppedChunk and letting the emitter decide the "+
					"escaping. The contract permits both and this gate requires neither.\n\n"+
					"(This message used to call the second BETTER, on the ground that the emitter is the "+
					"only code that knows its sink. THE BUILDER REFUTED THAT WITH MY OWN FILE AND WAS "+
					"RIGHT — b41 §7.1, corrected r41. H-ks-5, four paragraphs further down ./CONTRACT.md, "+
					"records that the emitter is a log.Printf in an unexported method of package main THAT "+
					"NO GATE CAN CALL — the same unreachability that let 24CITE-P1 survive eleven gates. "+
					"Route two would move the escaping decision into the one place in this unit no exam "+
					"can reach, and would satisfy this arm TRIVIALLY — a Reason with no corpus id in it "+
					"has no newline in it — while making the real property depend on an unobserved line. "+
					"A field of pre-rendered English IS its own sink: the code that composed it has "+
					"already decided that the sink is a human-readable line.)",
					len(lines), d.ID, strings.TrimSpace(d.Reason[i:]))
			}
		}
	})

	// ---- ARM 2: ANTI-VACUITY, AND IT IS THE WHOLE REASON THE FIELD EXISTS. ----------------------------
	//
	// Arm 1 is satisfied perfectly by deleting Reason. That would discharge KS-3 by destroying KS-1(a)'s
	// recording channel — "the builder DECIDES AND RECORDS it" — leaving a refusal an operator cannot see,
	// which is the finding 24GROUND-P4 was built to close. So the refusal must stay ATTRIBUTABLE: over an
	// ordinary collision, something in the record must still name the chunk that was kept.
	t.Run("the_refusal_is_still_attributable", func(t *testing.T) {
		_, _, dropped := guard.KnownSetForContext([]guard.CorpusChunk{
			{ID: ksVictim, Text: ksVictimText},
			{ID: ksPlantID(), Text: ksPlantText},
		})
		if len(dropped) == 0 {
			t.Fatalf("G-KS-c: the ordinary collision dropped nothing, so there is no record to check. "+
				"That is KS-1(a) not holding and G-KS-a is where it is judged; here it means this arm "+
				"cannot run. dropped=%v", dropped)
		}
		for _, d := range dropped {
			if strings.TrimSpace(d.Reason) == "" {
				t.Errorf("G-KS-c FAILED (anti-vacuity): the chunk %q was refused with an EMPTY reason. "+
					"KS-3 is about how the reason is RENDERED, never a licence to stop giving one — "+
					"`dropped` exists because a refusal an operator cannot see is the half of KS-1 that "+
					"makes the other half honest (docs/00 §5: they cannot build software). A record with "+
					"an empty reason is docs/04's never-fired shape wearing a struct.", d.ID)
			}
		}
		if !ksDroppedNamesTheCollision(dropped) {
			t.Errorf("G-KS-c FAILED (anti-vacuity): nothing in the refusal record names the chunk the "+
				"refused one collided with: %v. An operator handed \"something was dropped\" cannot tell "+
				"which of their documents went quiet, and the whole point of KS-1(a) over KS-1(b) is that "+
				"they do not have to guess.", dropped)
		}
	})
}
