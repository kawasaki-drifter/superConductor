//go:build gate

// Gate G-PRF-c — AN UNDAMAGED MISSION IS UNAFFECTED, ACROSS A RESTART.
//
// `CONTRACT.md` §6. GREEN at HEAD and it must STAY green: this is the arm that says a red in `G-PRF-a` or
// `G-PRF-b` is about the appliance and not about the seeding, the canary encoding, the restart, or the
// neutral working directory this unit boots the box from.
//
// ⭐ IT IS ALSO THE ONLY PLACE THE RESTART ITSELF IS GRADED. `G-PRF-a` performs a restart as the operator's
// act and reads the surface afterwards; if a restart were destructive — and the DEV `run-stop.sh` path in
// this repo ends `rm -rf .run`, which would make exactly that true of a differently-wired box — every red
// above would be about the restart and would read as being about the remedy. Here the same restart runs with
// nothing damaged, and the mission must come through it whole.
package recordfaultperformableact

import (
	"strings"
	"testing"
)

func TestGPRFc_AnUndamagedMissionIsUnaffected(t *testing.T) {
	b := prfSeed(t, "unaffected")
	prfStart(t, b)

	code, body := prfGet(t, b, theSurface)
	if code != 200 {
		t.Fatalf("G-PRF-c FAILED: an undamaged mission must serve %s, got %d.\nbody: %s", theSurface, code, body)
	}
	if missing := prfMissingCanaries(b, body); len(missing) > 0 {
		t.Fatalf("G-PRF-c FAILED: on the FIRST boot, %d of the %d seeded rows are not on the wire: %s\nbody: %s",
			len(missing), missionRows, strings.Join(missing, ", "), body)
	}

	// The one act this exam may perform, with nothing wrong. A mission that does not survive a restart makes
	// every measurement in this unit unreadable.
	prfRestart(t, b)

	code, body = prfPollFor(t, b, theSurface, 200, settleWindow)
	if code != 200 {
		t.Fatalf("G-PRF-c FAILED: an undamaged mission must serve %s after a RESTART, got %d (polled %s).\n"+
			"Every red in this unit would then be about the restart rather than about the way back.\n"+
			"body: %s\n--- scd log ---\n%s", theSurface, code, settleWindow, body, prfLog(b))
	}
	if missing := prfMissingCanaries(b, body); len(missing) > 0 {
		t.Fatalf("G-PRF-c FAILED: the box came back 200 after a restart and %d of the %d seeded rows did not:\n"+
			"%s\n⭐ THE VERDICT IS WHETHER THE MISSION SURVIVED, NEVER WHETHER THE BOX OPENED.\nbody: %s",
			len(missing), missionRows, strings.Join(missing, ", "), body)
	}

	t.Logf("G-PRF-c MEASURED: an undamaged mission serves %s with all %d rows across two boots.",
		theSurface, missionRows)
}
