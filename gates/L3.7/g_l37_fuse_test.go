//go:build gate

// Gate T10 — `gates/L3.7` CONTRACT.md §1 T10, added 2026-10-14 against `OPEN-FINDINGS.md` `24THREAD-P2`
// (operator LIVE read, 2026-10-13 21:10: a threaded follow-up's own ORDINARY retrieval runs on the bare
// follow-up text alone, so a passage the thread's prior question points at — never previously cited —
// never reaches the drafting context at all, regardless of whether the drafting model could have made
// the connection). Written against the CURRENT `retrieveKnown` (`cmd/scd/verbs.go:841`,
// `e.retrieveKnown(question, e.threadChunks(tc.turns))` — `question` is the bare current-turn string,
// read in full) WITHOUT reading any fix — none exists. CONTRACT.md §2 item 7 names the owed fixture (one
// chunk reachable via `e.retrieve` only under a query carrying the thread's own trigger term, plus one
// reserved keyword); until the builder adds both the fixture AND the real query-fusion fix, this test
// fails at HARNESS SETUP (the echo never carries the sentinel, in either arm), which is the correct
// RED-by-construction starting state, same idiom CONTRACT.md §1's own note on T1-T9 uses.
//
// DISTINCT FROM T9 (gates/L3.7/g_l37_scale_test.go): T9 is about a chunk the thread ALREADY CITED
// surviving a capped re-fetch BY ID. T10 is about a chunk NEVER CITED becoming reachable through FRESH
// retrieval, only because the query itself was fused with thread-carried text. A fix that only satisfies
// T9's mechanism cannot satisfy T10 — threadFuseNewID is never cited by turn 1, so threadChunks's re-fetch
// (whatever its own cap) has nothing to re-fetch here.
package l37

import (
	"strings"
	"testing"
)

func TestL37T10_ThreadedRetrievalFusion(t *testing.T) {
	t.Run("threaded follow-up surfaces the thread-fused chunk", func(t *testing.T) {
		base, token := bootFixtureBinary(t)

		before := transparency(t, base, token)
		seed := postSSE(t, base, "/v1/ask", token, `{"question":`+jsonStr(fuseSeedQuestion)+`}`)
		r1 := terminalOf(t, seed)
		if r1.Thread == "" {
			t.Fatalf("T10 setup FAILED: turn 1 did not return a thread id to continue. Events: %s",
				summarize(seed))
		}
		afterSeed := transparency(t, base, token)
		// Turn 1 needs no scripted branch (CONTRACT.md §2 item 7) — only its own recorded question text
		// must carry the trigger term. Confirm that landed in the record before trusting turn 2 at all.
		e1 := onlyNewEnvelope(t, before, afterSeed)
		if !strings.Contains(strings.ToLower(domainString(e1, "question")), threadFuseTrigger) {
			t.Fatalf("T10 setup FAILED: turn 1's own recorded Domain[\"question\"] does not contain %q — "+
				"cannot test fusion if the trigger term never entered the thread's record. Domain: %+v",
				threadFuseTrigger, e1.Domain)
		}

		followup := postSSE(t, base, "/v1/ask", token,
			`{"question":`+jsonStr(fuseFollowupQuestion)+`,"thread":`+jsonStr(r1.Thread)+`}`)
		_ = terminalOf(t, followup)
		afterFollowup := transparency(t, base, token)
		e2 := onlyNewEnvelope(t, afterSeed, afterFollowup)
		c2 := bodyClaims(t, e2)
		echo := bodyEchoText(c2)
		if echo == "" {
			t.Fatalf("T10 setup INCONCLUSIVE: no ECHO claim found in the follow-up's own recorded "+
				"envelope — CONTRACT.md §2 item 7's `threadfuse echo` branch is not in place yet.")
		}
		if !strings.Contains(echo, threadFuseSentinelText) {
			t.Fatalf("T10 FAILED: the follow-up's own drafting context does not contain the thread-fused "+
				"chunk (%q) — ordinary retrieval for this turn never saw a query carrying %q, which can "+
				"only mean `retrieveKnown` passed the bare follow-up text to e.retrieve and never fused "+
				"the thread's own prior-turn text in first. `fuseFollowupQuestion`'s own bare text shares "+
				"no token with the trigger or the chunk, by construction (CONTRACT.md §2 item 7), so the "+
				"ONLY path in is query fusion, and it did not arrive. This is 24THREAD-P2, reproduced "+
				"without the operator's own 44,954-passage corpus. Echo: %s", threadFuseNewID,
				threadFuseTrigger, echo)
		}
	})

	t.Run("CONTROL: the identical follow-up with no thread does not surface it", func(t *testing.T) {
		base, token := bootFixtureBinary(t)

		before := transparency(t, base, token)
		solo := postSSE(t, base, "/v1/ask", token, `{"question":`+jsonStr(fuseFollowupQuestion)+`}`)
		_ = terminalOf(t, solo)
		after := transparency(t, base, token)
		e := onlyNewEnvelope(t, before, after)
		c := bodyClaims(t, e)
		echo := bodyEchoText(c)
		if echo == "" {
			t.Fatalf("T10 CONTROL setup INCONCLUSIVE: no ECHO claim found for the solo follow-up — "+
				"CONTRACT.md §2 item 7's `threadfuse echo` branch is not in place yet.")
		}
		if strings.Contains(echo, threadFuseSentinelText) {
			t.Fatalf("T10 CONTROL FAILED: the IDENTICAL follow-up text, sent with NO thread at all, "+
				"still surfaced the thread-fused chunk (%q). With no thread there is no prior-turn text "+
				"to fuse, so this proves whatever admitted the chunk was NOT genuine thread fusion — a "+
				"blanket widening of what ordinary retrieval always returns (CONTRACT.md §5 item 8(b), "+
				"the mutant this control exists to catch). Echo: %s", threadFuseNewID, echo)
		}
	})
}
