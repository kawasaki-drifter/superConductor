package knowledge

// THE OPERATOR NEVER READS A DATABASE ENGINE'S DIAGNOSTICS.
//
// OPEN-FINDINGS 24SPILL-P38 (P-f), gates/seal-readback/CONTRACT.md §2 P4. docs/00 §5, verbatim: "no
// terminal, ever. Not in the recovery UI, NOT IN AN ERROR MESSAGE, not as a stack trace leaking through a
// failure path."
//
// ⭐ THE PRODUCT HAD ALREADY DECIDED THIS AND WIRED IT TO EXACTLY ONE PLACE. seal_image.go's
// engineImageSentences is sqlite's own list of "I will not read this", it is used there to CLASSIFY, and it
// is never emitted — and unopenableSealedMission, the sentence that classification composes, was reachable
// from sealed_open.go's working-store open ALONE. Over 24SPILL-P38's payload the box OPENS, so that one call
// site is never reached, and every OTHER reader of the same image handed the operator "database disk image
// is malformed (11)" verbatim. Measured at three of them (Store.Query, Store.VerifyRecord, Store.Retrieve)
// by prover pass 106, and again by gates/seal-readback's G-RBK-d at HEAD.
//
// ⚠️ SO THIS IS A SECOND SEAM AND NOT A WIDENING OF THE FIRST. unopenableSealedMission stays exactly as it
// is: it answers the boot that CANNOT open, it names the artefact and it tells the operator not to remove
// it, and gates/seal-image's arms are frozen over it. What is added here answers the readers of a mission
// that DID open, which is the domain that one had no statement about.
//
// 🚨 AND IT REPLACES THE TEXT RATHER THAN WRAPPING IT. ⭐ A FIX THAT ONLY ADDS A WRAPPER LEAVES THAT SENTENCE
// IN PLACE — fmt.Errorf("%w") and errors.Join both compose the wrapped error's Error() into their own, so a
// wrapper is a longer message with the engine's words still in it. The cause is kept for errors.Is/As and is
// never printed.

import (
	"fmt"
	"strings"
)

// The operator's words for the two halves of a mission, used to say WHICH read could not be answered. They
// are the roles missionTableRole names, in the same voice, because an operator does not have a `record`
// table — they have a record of what the box has done.
const (
	roleRecord = "THE RECORD OF WHAT IT HAS DONE"
	roleCorpus = "THE CORPUS IT WAS PROVISIONED WITH"

	// ⭐ AND A THIRD ROLE, BECAUSE THE EXITS 24SPILL-P47 NAMES READ BOTH HALVES AND A SINGLE-HALF ROLE WOULD
	// BE FALSE ON THE OTHER ONE'S FAILURE (gates/sealed-exit-seam §3.5, contested there and answered here with
	// a measurement rather than an argument). That contract's §3.5 says "the role is the CORPUS's, not the
	// record's", reasoning from the one leak prover 113 measured — corpus_index.go, at the boot. The unit's
	// own G-SXS-a then measured THREE leaking exits on ONE fixture, and the other two leak through
	// carryRecord, which is the RECORD: "knowledge: reopen (unsealed): carry record: carry record: read
	// source anchor: …". OpenSealed, ReopenUnsealed and ReopenCorpus each read the record AND the corpus, so
	// whichever single half were named would be a lie on the other half's page — and telling the operator that
	// the wrong half of their mission is unreadable is precisely the truthfulness defect §3.5 warns about.
	//
	// ⚠️ IT IS NOT A FORK OF THE SEAM. §3.1 protects ONE list (engineImageSentences) and ONE replacement
	// (withheldEngineWords); the role is that replacement's PARAMETER and always was. Nothing here grows the
	// list — "database disk image is malformed" was already on it — and no arm pins a role string (§3.5).
	roleMission = "WHAT THIS MISSION IS MADE OF"
)

// engineWordsWithheld is an error whose text is this appliance's, and whose cause is the engine's and is
// never rendered.
//
// ⭐ Error() DOES NOT INCLUDE THE CAUSE, AND THAT IS THE WHOLE MECHANISM. Unwrap keeps errors.Is and
// errors.As working for any caller that needs to reason about the failure programmatically; nothing that
// renders an error to a human can reach the sentence, because rendering goes through Error().
type engineWordsWithheld struct {
	sentence string
	cause    error
}

func (e *engineWordsWithheld) Error() string { return e.sentence }

func (e *engineWordsWithheld) Unwrap() error { return e.cause }

// speaksForTheEngine reports whether an error's COMPOSED text carries any of sqlite's own sentences.
//
// ⚠️ IT ASKS THE COMPOSED TEXT AND NOT THE LEAF, because that is what the operator is shown. By the time an
// error reaches a reader's return it has usually been through two or three fmt.Errorf("%w") frames, and a
// check that unwrapped to the bottom and tested only the leaf would pass an error whose rendering still
// carries the words. The list is engineImageSentences — ONE list, shared with the classification
// seal_image.go already does, so a sentence added there is answered in both places by construction.
func speaksForTheEngine(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	for _, s := range engineImageSentences {
		if strings.Contains(msg, s) {
			return true
		}
	}
	return false
}

// withheldEngineWords is what every reader of a mission's database returns instead of the engine's report.
//
// It is a no-op on every error that does not speak for the engine — a bad cursor, a Limit over the cap, a
// custody refusal, a chain-hash verdict. Those are this appliance's own sentences already and rewriting them
// would lose the operator the one thing they can act on. ⚠️ THAT IS DELIBERATE AND IT IS THE HALF THAT KEEPS
// THIS FROM BECOMING A BLANKET: a seam that replaced every error with one paragraph would answer docs/00 §5
// by making the box unable to say anything at all.
func withheldEngineWords(role string, err error) error {
	if !speaksForTheEngine(err) {
		return err
	}
	return &engineWordsWithheld{
		sentence: fmt.Sprintf("knowledge: THIS APPLIANCE CANNOT READ %s OUT OF THIS MISSION'S DATABASE "+
			"(24SPILL-P38). The question was asked correctly and there is nothing wrong with it — what "+
			"cannot be read is the stored data itself, and it was damaged BEFORE it was written, on the RAM "+
			"scratch, while the mission was live. ⚠️ TWO BYTES AT ONE OFFSET IS ENOUGH, and that needs no "+
			"mission key, no DEK and no decryption — only write access to the scratch, or a scratch that "+
			"failed a write, which needs nobody at all.\n"+
			"⚠️ WHAT IS STILL IN THESE BYTES IS STILL IN THEM. This is not a report that the mission is "+
			"empty, it is this appliance saying it cannot read this part of it, and the two are different: "+
			"anything that answers is still being answered truthfully. This is the state docs/02 L5.6's "+
			"recovery shell exists for (Repair / Restart / Zeroize, always alive, no terminal); L5.6 is "+
			"Track B and not built, so there is no in-product act that returns this mission today.", role),
		cause: err,
	}
}
