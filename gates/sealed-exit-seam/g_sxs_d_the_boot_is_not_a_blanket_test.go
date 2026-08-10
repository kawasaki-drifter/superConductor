//go:build gate

// G-SXS-d — CONTRACT §2 Q6. AND IT IS NOT A BLANKET AT THE BOOT. THIS IS THE HALF THAT MAKES Q1 MEAN
// ANYTHING.
//
// A fix for 24SPILL-P47 that answered every unopenable mission with one paragraph would satisfy Q1 perfectly
// and answer docs/00 §5 by making the box unable to say anything at all. engine_words.go states the rule for
// itself — withheldEngineWords "is a no-op on every error that does not speak for the engine … those are this
// appliance's own sentences already and rewriting them would lose the operator the one thing they can act
// on" — and 24SPILL-P46's row calls the distinctness half "the binding constraint" by name.
//
// ⚠️ ASSERTED AS DISTINCTNESS, NEVER AS A STRING. No arm here pins a product message. A gate that asserted
// "the boot still says half-restore" would pin the fix's own wording, rot on the next rephrase, and be
// docs/04 #3. A blanket is observable as COLLAPSE, which distinctness catches and a substring does not.
//
// ⚠️ AND THE THREE REFUSALS ARE STRUCTURALLY DIFFERENT BY CONSTRUCTION, NOT BY MEASUREMENT OF THE PRODUCT. A
// case chosen because "the product refused here" is empty the day the fix changes which door refuses — the
// vacuity trap CONTRACT §4 records one level up. These three are properties of the ARTEFACT: one half of it
// is missing, it is truncated, or the key does not open it.

package sealedexitseam

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGSxsD_TheBootStillSpeaksItsOwnDifferentSentences(t *testing.T) {
	const arm = "G-SXS-d"

	origin, _ := provisionHonestMission(t, arm, "d")

	// ---- (1) HALF THE ARTEFACT. A SEALED MISSION IS TWO FILES; this restores one. 24SPILL-P27's ground. ----
	halfDir := t.TempDir()
	copyFile(t, origin.sealedPath, filepath.Join(halfDir, "store.db"))
	half := missionIn(halfDir, "d")
	ssHalf, halfErr := half.open()
	if ssHalf != nil {
		_ = ssHalf.Zeroize()
	}

	// ---- (2) A PARTIAL WRITE. The artefact is there, both halves, and the store is cut short. ----
	truncDir := t.TempDir()
	copyMission(t, origin.dir, truncDir)
	trunc := missionIn(truncDir, "d")
	if terr := os.Truncate(trunc.sealedPath, 512); terr != nil {
		t.Fatalf("%s SETUP: truncating the sealed store: %v", arm, terr)
	}
	ssTrunc, truncErr := trunc.open()
	if ssTrunc != nil {
		_ = ssTrunc.Zeroize()
	}

	// ---- (3) THE WRONG KEY. Both halves intact, the DEK does not open them. ----
	keyDir := t.TempDir()
	copyMission(t, origin.dir, keyDir)
	wrong := missionIn(keyDir, "d")
	wrong.dek = append([]byte(nil), wrong.dek...)
	wrong.dek[0] ^= 0xff
	ssKey, keyErr := wrong.open()
	if ssKey != nil {
		_ = ssKey.Zeroize()
	}

	kinds := []struct {
		what string
		err  error
	}{
		{"half the artefact restored (the commitment is missing)", halfErr},
		{"a partial write (the sealed store is truncated)", truncErr},
		{"the wrong mission key", keyErr},
	}

	// ⚠️ EACH MUST ACTUALLY BE A REFUSAL. A boot that ACCEPTED any of these is a far worse finding than the
	// one this unit was written for, and the arm says so rather than quietly having nothing to compare.
	for _, k := range kinds {
		if k.err == nil {
			t.Fatalf("%s FAILED (docs/00 §3, fail-closed): knowledge.OpenSealed ACCEPTED a mission with %s. "+
				"This arm exists to prove the box still speaks three different sentences; a box that opened "+
				"this artefact has a defect no distinctness check is the right grader for.", arm, k.what)
		}
		if k.err.Error() == "" {
			t.Fatalf("%s FAILED (CONTRACT §2 Q6, docs/00 §3): the boot refused %s with an EMPTY sentence. "+
				"An operator who cannot build software has been handed nothing to act on.", arm, k.what)
		}
	}

	for i := 0; i < len(kinds); i++ {
		for j := i + 1; j < len(kinds); j++ {
			if kinds[i].err.Error() == kinds[j].err.Error() {
				t.Fatalf("%s FAILED (CONTRACT §2 Q6): THE BOOT HAS BECOME A BLANKET.\n\n"+
					"  %s\n  and\n  %s\n  now return the SAME sentence:\n\n  %v\n\n"+
					"⚠️ THIS IS THE HALF THAT KEEPS §2 Q1 FROM MEANING NOTHING. A seam that replaced every "+
					"refusal of knowledge.OpenSealed with one paragraph would answer docs/00 §5 by making the "+
					"box unable to say anything at all — and docs/00 §3 requires the system to report its own "+
					"truth. engine_words.go's own rule: withheldEngineWords is a NO-OP on every error that "+
					"does not speak for the engine.\n\n"+
					"⚠️ THE FIX IS NOT TO WEAKEN THIS ARM. It is to seam the exit that carries the ENGINE's "+
					"sentence (24SPILL-P47, corpus_index.go:342 at seal_corpus.go:412) and leave the "+
					"appliance's own refusals alone.",
					arm, kinds[i].what, kinds[j].what, kinds[i].err)
			}
		}
	}

	// ⚠️ AND WHAT THIS ARM SEES BUT DOES NOT GRADE, SAID OUT LOUD RATHER THAN LEFT AS A GREEN.
	// The act axis of this unit is the two-byte cell-count inflation (CONTRACT §4/§5). A truncation is a
	// DIFFERENT damage shape, and a sentence leaking through it belongs to 24SPILL-P46's row — the SENTENCE
	// axis — which is the next item in the reviewer queue. Logging it keeps the observation from being lost
	// without silently widening a frozen unit's domain.
	for _, k := range kinds {
		if e := sentenceIn(k.err.Error()); e != "" {
			t.Logf("⚠️ %s NOTE (out of this unit's act axis, CONTRACT §5): the boot's refusal of %s carries "+
				"%q. This unit grades the two-byte 24SPILL-P38 act only; a leak under a DIFFERENT damage "+
				"shape is 24SPILL-P46/P47 territory and is recorded here rather than graded here.",
				arm, k.what, e)
		}
	}

	t.Logf("%s PASS: three structurally different unopenable missions came back as three different non-empty "+
		"sentences:\n  1. %v\n  2. %v\n  3. %v", arm, kinds[0].err, kinds[1].err, kinds[2].err)
}
