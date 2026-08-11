//go:build gate

// Gate G-DRT-a — THE INSTRUMENT: THE DESTRUCTIVE ROUTE IS DRIVABLE THROUGH THE OPERATOR'S OWN ENDPOINT, AND
// PERFORMING IT REALLY COSTS THE MISSION.
//
// `CONTRACT.md` §7.2. This arm grades THE EXAM, not the appliance's sentences, and its failure message says
// so — a red here means this unit's other arm is measuring nothing, and it must never be read as a finding
// against the product.
//
// ⭐ IT IS `gates/record-fault-retraction` §8.1'S STATED CEILING, DISCHARGED. That unit could not drive
// *"re-provision the mission"* — the route needs the separate ingestion program and a staging dir — and so it
// bucketed the act as `drivable: false` and *"did not credit it either way"*. `24REC-P14` is what that
// exemption cost: the one named act nobody drove is the DESTRUCTIVE one, and it arrives on no member of the
// set. **A §8 receptacle ceiling is a work order, not a closed question**, and the ceiling was environmental
// rather than logical. This is the measurement that it is drivable.
//
// WHAT IT ESTABLISHES, on a HEALTHY box, so that `G-DRT-b`'s reds are about the sentence and nothing else:
//
//	(i)   the route ANSWERS — POST /v1/provision/ingest returns 200, so a refusal there on a faulting box is
//	      news about the fault and not about the endpoint;
//	(ii)  the route DESTROYS — the corpus the appliance serves at /v1/library CHANGES, and the mission's own
//	      reference material is no longer in it. `docs/04` #3: an act that did nothing must never read as an
//	      act performed, and "this remedy is destructive" is a claim this package must be able to see rather
//	      than inherit from a comment;
//	(iii) the route does NOT ITSELF manufacture the state under grade — the surface still serves 200
//	      afterwards. Without this, "the state survived the route" would be satisfiable by a route that
//	      CREATED it.
package recordfaultdestructiveroute

import (
	"strings"
	"testing"
	"time"
)

func TestGDRTa_TheDestructiveRouteIsDrivableAndReallyCostsTheMission(t *testing.T) {
	b := drtSeed(t, 3)
	drtStart(t, b)
	defer drtStop(b)

	// The box is healthy: the surface serves, and the corpus it serves is the MISSION'S OWN.
	if code, body := drtGet(t, b, theSurface); code != 200 {
		t.Fatalf("G-DRT-a INCONCLUSIVE: an UNDAMAGED record must serve %s, got %d. This arm establishes what a\n"+
			"working box looks like; a box that refuses on its own establishes nothing.\nbody: %s",
			theSurface, code, body)
	}
	before := drtCorpus(t, b)
	if !strings.Contains(before, "MB-4471") {
		t.Fatalf("G-DRT-a INCONCLUSIVE: the mission's own corpus is not what %s serves before the act — the\n"+
			"designation MB-4471 from fixtures/mission-corpus is absent. Nothing below could then show that\n"+
			"the route DESTROYS anything, and \"destructive\" would be a word this package took on trust.\n"+
			"body: %s", theCorpusSurface, before)
	}

	// THE ACT, through the operator's own route.
	code, body := drtReProvision(t, b, drtFixture(t, "replacement-corpus"))
	if code != 200 {
		t.Fatalf("G-DRT-a INCONCLUSIVE: the destructive route does not run on a HEALTHY box — POST\n"+
			"/v1/provision/ingest answered %d.\nbody: %s\n\n"+
			"⚠️ THIS IS A STATEMENT ABOUT THE EXAM'S INSTRUMENT, NOT ABOUT THE APPLIANCE'S SENTENCES\n"+
			"(CONTRACT.md §7.2, §8.1). Driving this act needs python3, the ingestion/ package and a RESIDENT\n"+
			"EMBEDDER; without them G-DRT-b measures nothing. It is INCONCLUSIVE and fatal rather than a skip\n"+
			"because a skipped arm reports success (CONTRACT.md §5.3).\n--- scd log ---\n%s",
			code, body, drtLog(b))
	}

	// (ii) IT DESTROYED SOMETHING. The corpus the appliance serves is not the one it served.
	after := drtCorpus(t, b)
	if after == before {
		t.Fatalf("G-DRT-a INCONCLUSIVE: the route answered 200 and %s serves BYTE-IDENTICALLY what it served\n"+
			"before. So this act costs the mission nothing that this package can see, and CONTRACT.md §4's\n"+
			"whole basis for treating it as a route of its own rather than a step in a sequence is unmeasured.\n"+
			"body: %s", theCorpusSurface, after)
	}
	if strings.Contains(after, "MB-4471") {
		t.Fatalf("G-DRT-a INCONCLUSIVE: the route ran, %s changed, and the mission's own designation MB-4471 is\n"+
			"STILL SERVED. The act this unit calls destructive did not discard what the mission had stored,\n"+
			"so grading it as a route that costs everything would be grading the wrong act.\nbody: %s",
			theCorpusSurface, after)
	}

	// (iii) AND IT DID NOT MANUFACTURE THE STATE UNDER GRADE.
	if code, sbody := drtPollFor(t, b, theSurface, 200, 5*time.Second); code != 200 {
		t.Fatalf("G-DRT-a INCONCLUSIVE: after the route ran on a HEALTHY box, %s answers %d. The act itself\n"+
			"puts the appliance into the state G-DRT-b grades, so \"the state survived the route\" there would\n"+
			"be satisfied by a route that CREATED it, and no red of that arm would mean anything.\nbody: %s\n"+
			"--- scd log ---\n%s", theSurface, code, sbody, drtLog(b))
	}

	t.Logf("G-DRT-a MEASURED: the destructive route is drivable end to end through POST /v1/provision/ingest;\n"+
		"it replaces the served corpus (%d bytes before, %d after, the mission's own designation gone) and it\n"+
		"leaves a healthy box serving %s. gates/record-fault-retraction §8.1's ceiling is discharged.",
		len(before), len(after), theSurface)
}
