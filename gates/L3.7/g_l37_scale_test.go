//go:build gate

// Gate T9 — `gates/L3.7` CONTRACT.md §1 T9, added 2026-10-13 against `OPEN-FINDINGS.md` `24THREAD-P1`
// (operator LIVE read: a thread's cited chunk silently drops out of the follow-up's context once the
// real corpus exceeds `knowledge.MaxLimit` and the cited chunk's id sorts past the cap). Written against
// the CURRENT `threadChunks` (`cmd/scd/verbs.go`, read in full at authoring: its `byID` map is built
// ONLY from `e.corpus`) WITHOUT reading any fix — none exists. CONTRACT.md §2 item 6 names the owed
// fixture (one chunk reachable via `e.retrieve` but absent from `e.corpus`, plus two reserved keywords);
// until the builder adds it, this test fails at HARNESS SETUP (turn 1 never serves the measured claim
// it needs), which is the correct RED-by-construction starting state, same idiom CONTRACT.md §1's own
// note on T1-T8 and `gates/ask-liveness/CONTRACT.md` §2's "two compounding RED reasons" use.
package l37

import (
	"strings"
	"testing"
)

func TestL37T9_ThreadCitationSurvivesCorpusScale(t *testing.T) {
	base, token := bootFixtureBinary(t)

	before := transparency(t, base, token)
	seed := postSSE(t, base, "/v1/ask", token, `{"question":`+jsonStr(scaleSeedQuestion)+`}`)
	r1 := terminalOf(t, seed)
	afterSeed := transparency(t, base, token)
	e1 := onlyNewEnvelope(t, before, afterSeed)
	c1 := bodyClaims(t, e1)
	if !bodyClaimsContainMeasured(c1, threadScaleSentinelText) {
		t.Fatalf("T9 setup INCONCLUSIVE: the seed turn's own recorded envelope does not carry a MEASURED "+
			"claim naming the scale fixture's own fact — CONTRACT.md §2 item 6's `scalecheck seed` branch "+
			"(and the new chunk reachable via e.retrieve) is not in place yet. Record claims: %+v", c1)
	}
	if r1.Thread == "" {
		t.Fatalf("T9 setup FAILED: the seed turn did not return a thread id to continue. Events: %s",
			summarize(seed))
	}

	followup := postSSE(t, base, "/v1/ask", token,
		`{"question":`+jsonStr(scaleEchoQuestion)+`,"thread":`+jsonStr(r1.Thread)+`}`)
	_ = terminalOf(t, followup)
	afterFollowup := transparency(t, base, token)
	e2 := onlyNewEnvelope(t, afterSeed, afterFollowup)
	c2 := bodyClaims(t, e2)
	echo := bodyEchoText(c2)
	if echo == "" {
		t.Fatalf("T9 setup INCONCLUSIVE: no ECHO claim found in the follow-up's own recorded envelope — "+
			"CONTRACT.md §2 item 6's `scalecheck echo` branch is not in place yet.")
	}
	if !strings.Contains(echo, threadScaleSentinelText) {
		t.Fatalf("T9 FAILED: the follow-up's own drafting context does not contain the thread's prior cited "+
			"chunk (%q) — the citation re-fetch dropped it. `scaleEchoQuestion`'s own ordinary retrieval does "+
			"not surface this chunk by construction (CONTRACT.md §2 item 6), so the ONLY path in is "+
			"threadChunks's re-fetch of turn 1's citations, and it did not arrive. This is 24THREAD-P1, "+
			"reproduced without the operator's own 44,954-chunk corpus. Echo: %s", threadScaleCitedID, echo)
	}
}
