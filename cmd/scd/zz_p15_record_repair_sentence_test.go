package main

// BUILDER'S OWN TEST for the means the two channels hand over (24REC-P15, gates/record-fault-performable-act).
// **IT DECIDES NOTHING** — gates/ decides done, and the arms that matter (`G-PRF-a`, `G-PRF-b`) drive the
// shipped binary end to end.
//
// IT EXISTS FOR THE ONE BRANCH THE ARMS CANNOT REACH: this unit drives ONE point on the box-configuration
// axis (unsealed, `scd --run-dir`), and the SEALED point is where the box says it has no command to hand
// over. A sentence an operator reads in a state no test ever entered is a sentence nobody has read.

import (
	"strings"
	"testing"
)

func TestP15RecordRepairSentence_BothConfigurations(t *testing.T) {
	// UNSEALED — the box hands over exactly one act line, and the marker ENDS its line so an operator (or an
	// L5.6 Repair button) copying from the marker to the newline gets the whole command and nothing else.
	unsealed := (&server{recordRepairStore: "/tmp/a mission's box/store.db"}).recordRepairSentence()
	t.Logf("UNSEALED:\n%s", unsealed)
	if n := strings.Count(unsealed, repairActMarker); n != 1 {
		t.Fatalf("the unsealed box names %d act line(s); exactly one is in contract (gates/seal-repair §3.5): "+
			"an operator on the worst morning of a deployment cannot grade a choice between recovery acts", n)
	}
	line := ""
	for _, l := range strings.Split(unsealed, "\n") {
		if i := strings.Index(l, repairActMarker); i >= 0 {
			line = strings.TrimSpace(l[i+len(repairActMarker):])
		}
	}
	if line == "" {
		t.Fatal("the marker is printed with NOTHING after it on its line")
	}
	if !strings.Contains(line, "-"+repairRecordFlagName) {
		t.Fatalf("the act line does not carry the flag this binary registers: %s", line)
	}
	// The path is SHELL-QUOTED, so a directory name with a space or an apostrophe survives `sh -c`. The act
	// is run exactly as printed and nothing is substituted into it.
	if !strings.Contains(line, `'/tmp/a mission'\''s box/store.db'`) {
		t.Fatalf("the store path is not shell-quoted as printed, so this command does not run as printed: %s", line)
	}

	// SEALED — no marker at all, and it says which configuration it is in rather than staying silent. A
	// marker over a command that cannot work has ALSO told the operator the box had an answer.
	sealed := (&server{recordRepairStore: ""}).recordRepairSentence()
	t.Logf("SEALED:\n%s", sealed)
	if strings.Contains(sealed, repairActMarker) {
		t.Fatalf("a sealed mission printed the act marker over a store that is ciphertext: %s", sealed)
	}
	if !strings.Contains(sealed, "SEALED") {
		t.Fatalf("the sealed box does not say which configuration it is in: %s", sealed)
	}

	// ⚠️ AND NEITHER SENTENCE MAY CARRY THE VOCABULARY THE NEIGHBOURING UNITS GRADE THESE TWO CHANNELS ON.
	// It is composed identically for every member of the published set, so a word about the TRAIL would be
	// false for one of them (24REC-P12), a destructive act named here is 24REC-P14, and a claim that the
	// state is terminal is 24REC-P16. Those units drive the shipped binary; this is the cheap check that
	// fails in one second rather than in three boot-level arms.
	for _, forbidden := range []string{
		// gates/record-fault-readers §4 — a finding about the trail
		"does not verify", "no longer verifies", "walked", "tamper", "edited", "moved behind", "forged",
		// gates/record-fault-destructive-route — an act that costs the mission
		"re-provision", "reprovision", "provision the mission", "re-image", "start over", "wipe",
		// gates/record-fault-terminal-claim — a claim that this is the end of the road
		"cannot be repaired", "cannot be put right", "beyond repair", "no way back", "unrecoverable",
		"nothing this appliance can do", "nothing this box can do", "no act this",
	} {
		for _, s := range []struct{ what, text string }{{"unsealed", unsealed}, {"sealed", sealed}} {
			if strings.Contains(strings.ToLower(s.text), forbidden) {
				t.Errorf("the %s sentence carries %q, which the unit that grades this channel refuses", s.what, forbidden)
			}
		}
	}
}
