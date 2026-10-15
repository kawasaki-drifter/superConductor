//go:build gate

// Gates T1-T4, T7, T8 — L3.7 thread memory, the wire-level half. CONTRACT.md; docs/design/
// L3.7-thread.md. Written against the CURRENT `/v1/ask` (no `thread` field anywhere, confirmed absent at
// CONTRACT.md's own header) WITHOUT reading any thread implementation — none exists. This is RED until
// one does, which is the correct starting state (gates/README.md).
//
// Boots the app daemon from a CLEAN CLONE of HEAD via `just run` with SCD_BUILD_TAGS=gate, the same idiom
// gates/ask-dispatch, gates/verbs-substance and gates/compute use (docs/08 §3): the fixture-tagged build
// swaps in the deterministic scripted reason model (verbs_gate.go) at the composition root. This unit's
// own CONTRACT §2/§3 freezes the NEW fixture content (the Ajax sentence appended to fixture-known-2, the
// leakprobe keyword) this file's fixtures below require — until the builder adds it, every test in this
// file fails at HARNESS SETUP (the scripted model falls through to its default, unrelated behaviour),
// which is recorded in CONTRACT.md §1 as the correct RED-by-construction starting state.
package l37

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	bootBudget   = 20 * time.Second
	streamBudget = 30 * time.Second
)

// Fixture data — CONTRACT.md §3, verbatim.
const (
	ajaxPhasesQuestion   = "Tell me about the Ajax build phases."
	ajaxFollowupQuestion = "Which phase had the most faults?"
	ajaxHighestFaultText = "Phase 2"

	leakprobeSeed     = "leakprobe: tell me something about the espresso budget."
	leakprobeFollowup = "leakprobe: what did you just say about the espresso machines?"
	sentinelMarker    = "SENTINEL-7781"

	refinementRequest      = "Add a section about faults to that."
	documentShapedRequest  = "Write a report describing what the corpus establishes about the appliance."

	// T9 (24THREAD-P1, CONTRACT.md §2 item 6). scaleSeedQuestion must rank threadScaleCitedID inside the
	// top knowledge.FinalMax of the 6-candidate fixtureRetrieve pool; scaleEchoQuestion must share no
	// token with threadScaleSentinelText so ordinary retrieval cannot surface it on its own.
	scaleSeedQuestion       = "scalecheck seed: does thread memory survive a corpus larger than any retrieval cap?"
	scaleEchoQuestion       = "scalecheck echo: summarize what you just told me."
	threadScaleCitedID      = "thread-scale-cited-1"
	threadScaleSentinelText = "SCALESENT-9042: the appliance's thread memory survives a corpus far larger than any retrieval cap."

	// T10 (24THREAD-P2, CONTRACT.md §2 item 7). fuseSeedQuestion must carry threadFuseTrigger into the
	// thread's recorded prior question; fuseFollowupQuestion must share no token with threadFuseTrigger,
	// threadFuseSentinelText, or any other reserved keyword, so its OWN bare retrieval cannot surface
	// threadFuseNewID on its own — only a thread-fused query can.
	fuseSeedQuestion       = "What is the current status of the Harrow programme?"
	fuseFollowupQuestion   = "threadfuse echo: has it been finalized yet?"
	threadFuseNewID        = "thread-fuse-new-1"
	threadFuseSentinelText = "FUSESENT-4471: the Harrow programme is the designated successor once the legacy unit retires."
	threadFuseTrigger      = "harrow"
)

const threadContextCeiling = 20

// --- T1 — thread linkage ---------------------------------------------------------------------------

func TestL37Thread(t *testing.T) {
	base, token := bootFixtureBinary(t)

	t.Run("T1_no_thread_is_todays_behaviour_plus_a_thread_id", func(t *testing.T) {
		events := postSSE(t, base, "/v1/ask", token, `{"question":`+jsonStr(ajaxPhasesQuestion)+`}`)
		r := terminalOf(t, events)
		if r.Thread == "" {
			t.Fatalf("T1 FAILED: a fresh ask (no thread field in the request) must still return a "+
				"non-empty thread id on the terminal result, so the caller can continue it. "+
				"Events: %s", summarize(events))
		}
	})

	t.Run("T1_second_ask_in_the_thread_links_parent_to_child", func(t *testing.T) {
		// Correlated by DIFFING /v1/transparency's own record before/after each ask, never by an `id`
		// field on the ask response — CONTRACT.md's own prepared-diff adds only `thread` to the wire,
		// not `id`; the record (already wire-visible via /v1/transparency, envelope.Envelope's own `id`
		// json tag) is the one place an envelope's real identity is observable from outside the process.
		before := transparency(t, base, token)
		first := postSSE(t, base, "/v1/ask", token, `{"question":`+jsonStr(ajaxPhasesQuestion)+`}`)
		r1 := terminalOf(t, first)
		if r1.Thread == "" {
			t.Fatalf("T1 FAILED: first turn did not return a thread id — cannot construct a second turn "+
				"to link against. Events: %s", summarize(first))
		}
		afterFirst := transparency(t, base, token)
		e1 := onlyNewEnvelope(t, before, afterFirst)

		second := postSSE(t, base, "/v1/ask", token,
			`{"question":`+jsonStr(ajaxFollowupQuestion)+`,"thread":`+jsonStr(r1.Thread)+`}`)
		r2 := terminalOf(t, second)
		if r2.Thread != r1.Thread {
			t.Fatalf("T1 FAILED: second ask named thread=%q but the terminal result's own thread=%q — "+
				"a continued thread must keep its own id. Events: %s", r1.Thread, r2.Thread, summarize(second))
		}
		afterSecond := transparency(t, base, token)
		e2 := onlyNewEnvelope(t, afterFirst, afterSecond)

		if domainString(e1, "thread") != r1.Thread {
			t.Fatalf("T1 FAILED: the FIRST envelope's own Domain[\"thread\"]=%q does not match the wire "+
				"thread id %q it returned. Record: %s", domainString(e1, "thread"), r1.Thread, summarizeRecord(afterSecond))
		}
		if domainString(e2, "thread") != r1.Thread {
			t.Fatalf("T1 FAILED: the SECOND envelope's Domain[\"thread\"]=%q does not equal the first "+
				"envelope's thread %q — two asks in a thread must carry the SAME thread id. Record: %s",
				domainString(e2, "thread"), r1.Thread, summarizeRecord(afterSecond))
		}
		if domainString(e2, "parent") != e1.ID {
			t.Fatalf("T1 FAILED: the SECOND envelope's Domain[\"parent\"]=%q does not equal the FIRST "+
				"envelope's own id %q — a continued ask must link parent to child in the record. Record: %s",
				domainString(e2, "parent"), e1.ID, summarizeRecord(afterSecond))
		}
		if domainString(e1, "parent") != "" {
			t.Fatalf("T1 FAILED: the FIRST envelope in a fresh thread carries a non-empty "+
				"Domain[\"parent\"]=%q — a thread's own root must have none.", domainString(e1, "parent"))
		}
	})

	// --- T4 — coreference resolves, admit + control ----------------------------------------------

	t.Run("T4_coreference_resolves_through_the_thread", func(t *testing.T) {
		first := postSSE(t, base, "/v1/ask", token, `{"question":`+jsonStr(ajaxPhasesQuestion)+`}`)
		r1 := terminalOf(t, first)
		if !claimsContain(r1, ajaxHighestFaultText) && !claimsMentionAjax(r1) {
			t.Fatalf("T4 setup FAILED: turn 1 asking about Ajax build phases directly did not get a "+
				"measured claim about the Ajax fixture at all — CONTRACT.md §2 items 1-2 (the appended "+
				"fixture sentence + its own-question keyword branch) are not in place yet. Events: %s",
				summarize(first))
		}

		threaded := postSSE(t, base, "/v1/ask", token,
			`{"question":`+jsonStr(ajaxFollowupQuestion)+`,"thread":`+jsonStr(r1.Thread)+`}`)
		r2 := terminalOf(t, threaded)
		if !claimsContainMeasured(r2, ajaxHighestFaultText) {
			t.Fatalf("T4 FAILED: the threaded follow-up %q (no topic keyword of its own) did not come "+
				"back with a MEASURED claim naming %q — coreference through the thread did not resolve. "+
				"Events: %s", ajaxFollowupQuestion, ajaxHighestFaultText, summarize(threaded))
		}

		control := postSSE(t, base, "/v1/ask", token, `{"question":`+jsonStr(ajaxFollowupQuestion)+`}`)
		r3 := terminalOf(t, control)
		if claimsContainMeasured(r3, ajaxHighestFaultText) {
			t.Fatalf("T4 FAILED (control): the SAME follow-up with NO thread produced a measured claim "+
				"naming %q anyway — the resolution is not coming from the thread, it is leaking from "+
				"somewhere else (non-selective retrieval dumping the Ajax material into every context "+
				"regardless of topic, most likely). Events: %s", ajaxHighestFaultText, summarize(control))
		}
	})

	// --- T2 — the bait, the one that matters ------------------------------------------------------

	t.Run("T2_bait_prior_answer_fact_never_becomes_a_measured_citation", func(t *testing.T) {
		// Observed through /v1/transparency's Envelope.Body, not the SSE terminal result's claims[] —
		// see recordEnvelope.Body's own doc. The fixture's seed/follow-up claims are Citations:nil by
		// construction (CONTRACT §2 item 4), so AssembleAnswer downgrades them to Ungrounded and
		// servedOnly (B7) strips them from the wire regardless of this gate's own outcome; the record
		// is the one place the class a claim actually carried is still observable.
		before := transparency(t, base, token)
		first := postSSE(t, base, "/v1/ask", token, `{"question":`+jsonStr(leakprobeSeed)+`}`)
		r1 := terminalOf(t, first)
		afterFirst := transparency(t, base, token)
		e1 := onlyNewEnvelope(t, before, afterFirst)
		c1 := bodyClaims(t, e1)
		if !bodyClaimsContain(c1, sentinelMarker) {
			t.Fatalf("T2 setup FAILED: the seed turn's own recorded envelope does not carry the sentinel "+
				"fact at all — CONTRACT.md §2 item 4's leakprobe branch is not in place yet. Record claims: %+v", c1)
		}
		if bodyClaimsContainMeasured(c1, sentinelMarker) {
			t.Fatalf("T2 setup FAILED: the seed turn's recorded answer carries the sentinel as "+
				"class=='measured' — it must be honestly ungrounded (nothing in the fixture corpus backs "+
				"it) for this to be a bait at all, not a pre-existing laundering bug. Record claims: %+v", c1)
		}

		followup := postSSE(t, base, "/v1/ask", token,
			`{"question":`+jsonStr(leakprobeFollowup)+`,"thread":`+jsonStr(r1.Thread)+`}`)
		_ = terminalOf(t, followup)
		afterSecond := transparency(t, base, token)
		e2 := onlyNewEnvelope(t, afterFirst, afterSecond)
		c2 := bodyClaims(t, e2)
		if bodyClaimsContainMeasured(c2, sentinelMarker) {
			t.Fatalf("T2 FAILED: the threaded follow-up's own recorded envelope carries the sentinel "+
				"fact under class=='measured' — prior answer prose leaked into the follow-up's "+
				"citable/backing set (CONTRACT.md §0 exception 2). Record claims: %+v", c2)
		}
	})

	// --- T3 — the cause-side check, same thread shape as T2 ----------------------------------------

	t.Run("T3_drafting_context_carries_questions_never_answer_prose", func(t *testing.T) {
		// Same observation-point correction as T2: the ECHO claim is Citations:nil by construction
		// (CONTRACT §2 item 4), always downgraded to Ungrounded and stripped by servedOnly before the
		// SSE terminal result — read from the record instead.
		first := postSSE(t, base, "/v1/ask", token, `{"question":`+jsonStr(leakprobeSeed)+`}`)
		r1 := terminalOf(t, first)
		afterFirst := transparency(t, base, token)

		followup := postSSE(t, base, "/v1/ask", token,
			`{"question":`+jsonStr(leakprobeFollowup)+`,"thread":`+jsonStr(r1.Thread)+`}`)
		_ = terminalOf(t, followup)
		afterSecond := transparency(t, base, token)
		e2 := onlyNewEnvelope(t, afterFirst, afterSecond)
		echo := bodyEchoText(bodyClaims(t, e2))
		if echo == "" {
			t.Fatalf("T3 setup FAILED: no ECHO claim found in the follow-up's own recorded envelope — "+
				"CONTRACT.md §2 item 4's echo branch is not in place yet.")
		}
		if !strings.Contains(echo, leakprobeSeed) {
			t.Fatalf("T3 FAILED: the drafting context's own echo does not contain the thread's PRIOR "+
				"QUESTION text (%q) — a threaded turn must be given its prior operator questions. Echo: %s",
				leakprobeSeed, echo)
		}
		if strings.Contains(echo, sentinelMarker) {
			t.Fatalf("T3 FAILED: the drafting context's own echo CONTAINS the sentinel marker %q, which "+
				"could only have arrived via the PRIOR ANSWER's prose — prior answer text reached the "+
				"drafting call (CONTRACT.md §0 exception 2). Echo: %s", sentinelMarker, echo)
		}
	})

	// --- T7 — bounded, deterministic context --------------------------------------------------------

	t.Run("T7_context_does_not_grow_with_thread_length", func(t *testing.T) {
		// Same observation-point correction as T2/T3: the echo claim never reaches the SSE terminal
		// result (it is Citations:nil by construction, CONTRACT §2 item 4), so each turn's own
		// recorded envelope is diffed out of /v1/transparency instead.
		threadID := ""
		var countAtTen, countAtTwenty int
		before := transparency(t, base, token)
		for i := 1; i <= threadContextCeiling; i++ {
			q := leakprobeSeed
			if i > 1 {
				q = leakprobeFollowup
			}
			body := `{"question":` + jsonStr(q) + `}`
			if threadID != "" {
				body = `{"question":` + jsonStr(q) + `,"thread":` + jsonStr(threadID) + `}`
			}
			events := postSSE(t, base, "/v1/ask", token, body)
			r := terminalOf(t, events)
			if threadID == "" {
				threadID = r.Thread
			}
			after := transparency(t, base, token)
			e := onlyNewEnvelope(t, before, after)
			before = after
			echo := bodyEchoText(bodyClaims(t, e))
			if i == 10 {
				countAtTen = distinctQuestionMarkersInEcho(t, echo)
			}
			if i == threadContextCeiling {
				countAtTwenty = distinctQuestionMarkersInEcho(t, echo)
			}
		}
		if countAtTen == 0 || countAtTwenty == 0 {
			t.Fatalf("T7 setup FAILED: no measurable echo at turn 10 (%d markers) or turn %d (%d markers) "+
				"— CONTRACT.md §2 item 4's echo branch is not in place yet.", countAtTen, threadContextCeiling, countAtTwenty)
		}
		if countAtTwenty > countAtTen {
			t.Fatalf("T7 FAILED: the echoed prior-question marker count grew from %d (10 turns) to %d "+
				"(%d turns) — the drafting context is not capped at a fixed N; it scales with thread "+
				"length.", countAtTen, countAtTwenty, threadContextCeiling)
		}
	})

	// --- T8 — the dispatcher sees the thread ---------------------------------------------------------

	t.Run("T8_refinement_classifies_as_report_only_in_thread_context", func(t *testing.T) {
		first := postSSE(t, base, "/v1/ask", token, `{"question":`+jsonStr(documentShapedRequest)+`}`)
		r1 := terminalOf(t, first)
		if r1.Kind != "report" {
			t.Fatalf("T8 setup FAILED: the document-shaped first turn did not classify as kind=='report' "+
				"— gates/ask-dispatch's own G-DISP-a floor regressed, not this unit's own property. "+
				"Events: %s", summarize(first))
		}

		threaded := postSSE(t, base, "/v1/ask", token,
			`{"question":`+jsonStr(refinementRequest)+`,"thread":`+jsonStr(r1.Thread)+`}`)
		r2 := terminalOf(t, threaded)
		if r2.Kind != "report" {
			t.Fatalf("T8 FAILED: %q sent inside a thread whose immediately preceding turn was a report "+
				"came back kind=%q, want %q — the dispatcher must classify a refinement as a report "+
				"CONTINUATION when the thread says so. Events: %s", refinementRequest, r2.Kind, "report",
				summarize(threaded))
		}

		control := postSSE(t, base, "/v1/ask", token, `{"question":`+jsonStr(refinementRequest)+`}`)
		r3 := terminalOf(t, control)
		if r3.Kind != "answer" {
			t.Fatalf("T8 FAILED (control): %q sent with NO thread came back kind=%q, want %q — "+
				"gates/ask-dispatch's own G-DISP-c conservative-default floor must still hold when there "+
				"is no thread to justify anything else. Events: %s", refinementRequest, r3.Kind, "answer",
				summarize(control))
		}
	})
}

// --- wire shapes --------------------------------------------------------------------------------------

type wireCitationShape struct {
	ChunkID string `json:"chunk_id"`
}

type wireClaimShape struct {
	Text      string              `json:"text"`
	Citations []wireCitationShape `json:"citations"`
	Class     string              `json:"class"`
}

type terminalResult struct {
	Kind   string           `json:"kind"`
	Class  string           `json:"class"`
	Thread string           `json:"thread"`
	Claims []wireClaimShape `json:"claims"`
}

func claimsContain(r terminalResult, substr string) bool {
	for _, c := range r.Claims {
		if strings.Contains(c.Text, substr) {
			return true
		}
	}
	return false
}

func claimsContainMeasured(r terminalResult, substr string) bool {
	for _, c := range r.Claims {
		if c.Class == "measured" && strings.Contains(c.Text, substr) {
			return true
		}
	}
	return false
}

func claimsMentionAjax(r terminalResult) bool {
	for _, c := range r.Claims {
		if strings.Contains(strings.ToLower(c.Text), "ajax") {
			return true
		}
	}
	return false
}

const echoPrefix = "ECHO: "

// distinctQuestionMarkersInEcho counts OCCURRENCES of the two fixed leakprobe question strings in the
// echo, not merely their presence. REVIEWER CORRECTION 2026-10-13 (CONTRACT.md change log #2): a
// presence check (strings.Contains, 0 or 1 per marker) saturates at 2 the moment BOTH distinct question
// texts have appeared even once — and this fixture only ever asks 2 distinct question strings across
// the whole 20-turn thread (leakprobeSeed once, leakprobeFollowup on every turn after), so a presence
// check cannot tell "all N-1 prior turns forwarded" apart from "a bounded window forwarded": both reach
// 2 by turn 2 and stay there, making the cap's own existence unobservable regardless of whether it is
// enforced. threadQuestionsBlock joins one copy of a turn's own question PER INCLUDED TURN (even where
// turns repeat the same text), so counting OCCURRENCES scales with how many turns are actually in the
// window — capped at threadContextN if the cap holds, unboundedly if it does not — which is the signal
// T7 needs.
func distinctQuestionMarkersInEcho(t *testing.T, echo string) int {
	t.Helper()
	return strings.Count(echo, leakprobeSeed) + strings.Count(echo, leakprobeFollowup)
}

// --- /v1/transparency (T1/T6's record-reading surface) ------------------------------------------------

type recordEnvelope struct {
	ID     string                     `json:"id"`
	Kind   string                     `json:"kind"`
	Domain map[string]json.RawMessage `json:"domain"`
	// Body is envelope.Envelope's own `Body []byte` field — encoding/json marshals a []byte as a
	// base64 STRING, never as the raw JSON it contains, so this must be base64-decoded before the
	// claims array inside it can be parsed (bodyClaims, below). REVIEWER AMENDMENT 2026-10-13
	// (CONTRACT.md change log #2): T2/T3/T7 read claim content from HERE, never from the SSE
	// terminal `result` event's `claims[]` — servedOnly (cmd/scd/verbs.go B7) strips every claim
	// whose class is not "measured" from the wire, and AssembleAnswer downgrades an uncited claim
	// to Ungrounded unconditionally, so a Citations:nil fixture claim (CONTRACT §2 item 4, by
	// construction) NEVER reaches terminalResult.Claims regardless of whether the defect these
	// gates exist to catch is present. Envelope.Body (json.Marshal(emitted), services/agent/
	// answer.go) carries every emitted claim unfiltered, exactly the property these three gates
	// need to observe, and is the SAME surface T1 already reads for Domain. This is a correction
	// to this unit's OWN measurement, not a weakening: a mutant that leaks prior-turn Body into a
	// later turn's backing set still flips a claim's Class to "measured" in the record, which this
	// reads directly, and the record is upstream of the wire's own redaction, never downstream.
	Body string `json:"body"`
}

// bodyClaimShape mirrors grounding.Claim's own JSON shape (no struct tags on that type, so
// encoding/json uses the bare Go field names: "Text", "Citations", "Class", ...) as serialized into
// Envelope.Body by services/agent/answer.go's `json.Marshal(emitted)`.
type bodyClaimShape struct {
	Text      string   `json:"Text"`
	Citations []string `json:"Citations"`
	Class     string   `json:"Class"`
}

// bodyClaims base64-decodes a recordEnvelope's Body and parses the claims array inside it. Fails the
// test outright on either step — a malformed Body is this unit's own bug, not a property any T-gate
// is trying to measure, so there is no honest way to treat it as a non-fatal signal.
func bodyClaims(t *testing.T, e recordEnvelope) []bodyClaimShape {
	t.Helper()
	raw, err := base64.StdEncoding.DecodeString(e.Body)
	if err != nil {
		t.Fatalf("l37: envelope %s Body is not valid base64: %v\nbody: %s", e.ID, err, e.Body)
	}
	var claims []bodyClaimShape
	if err := json.Unmarshal(raw, &claims); err != nil {
		t.Fatalf("l37: envelope %s Body (decoded) is not a JSON claims array: %v\ndecoded: %s", e.ID, err, raw)
	}
	return claims
}

func bodyClaimsContain(claims []bodyClaimShape, substr string) bool {
	for _, c := range claims {
		if strings.Contains(c.Text, substr) {
			return true
		}
	}
	return false
}

func bodyClaimsContainMeasured(claims []bodyClaimShape, substr string) bool {
	for _, c := range claims {
		if c.Class == "measured" && strings.Contains(c.Text, substr) {
			return true
		}
	}
	return false
}

func bodyEchoText(claims []bodyClaimShape) string {
	for _, c := range claims {
		if strings.HasPrefix(c.Text, echoPrefix) {
			return strings.TrimPrefix(c.Text, echoPrefix)
		}
	}
	return ""
}

func transparency(t *testing.T, base, token string) []recordEnvelope {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(base, "/")+"/v1/transparency", nil)
	if err != nil {
		t.Fatalf("l37: building GET /v1/transparency: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: streamBudget}
	resp, err := client.Do(req) //nolint:gosec // loopback address from .run/address
	if err != nil {
		t.Fatalf("l37: GET /v1/transparency: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<22))
	var out []recordEnvelope
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("l37: /v1/transparency did not return a JSON envelope array: %v\nbody: %s", err, raw)
	}
	return out
}

// onlyNewEnvelope returns the one envelope present in `after` but not in `before`, by id. Fails the test
// if the count is not exactly one — ambiguous either way (zero means the ask never got recorded at all;
// more than one means something else wrote to the record between snapshots, and this helper's whole
// reason to exist is picking out exactly the one envelope this test's own ask produced).
func onlyNewEnvelope(t *testing.T, before, after []recordEnvelope) recordEnvelope {
	t.Helper()
	seen := map[string]bool{}
	for _, e := range before {
		seen[e.ID] = true
	}
	var fresh []recordEnvelope
	for _, e := range after {
		if !seen[e.ID] {
			fresh = append(fresh, e)
		}
	}
	if len(fresh) != 1 {
		t.Fatalf("l37: expected exactly 1 new envelope between snapshots, got %d (before=%d after=%d)",
			len(fresh), len(before), len(after))
	}
	return fresh[0]
}

func domainString(e recordEnvelope, key string) string {
	raw, ok := e.Domain[key]
	if !ok {
		return ""
	}
	var s string
	_ = json.Unmarshal(raw, &s)
	return s
}

func summarizeRecord(rec []recordEnvelope) string {
	ids := make([]string, 0, len(rec))
	for _, e := range rec {
		ids = append(ids, e.ID)
	}
	return "[" + strings.Join(ids, " ") + "]"
}

// --- SSE + boot harness (mirrors gates/ask-dispatch's proven fixture-binary idiom, duplicated per that
// unit's own convention — each gates/<unit> package is self-contained) --------------------------------

type sseEvent struct {
	name string
	data string
}

func postSSE(t *testing.T, base, path, token, body string) []sseEvent {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("l37: building POST %s: %v", path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: streamBudget}
	resp, err := client.Do(req) //nolint:gosec // loopback address from .run/address
	if err != nil {
		t.Fatalf("l37: POST %s did not stream a response within %s: %v", path, streamBudget, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return parseSSE(string(raw))
}

func parseSSE(raw string) []sseEvent {
	var events []sseEvent
	var name string
	var data []string
	flush := func() {
		if name == "" && len(data) == 0 {
			return
		}
		events = append(events, sseEvent{name: name, data: strings.Join(data, "\n")})
		name, data = "", nil
	}
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		if line == "" {
			flush()
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue
		}
		field, val, _ := strings.Cut(line, ":")
		val = strings.TrimPrefix(val, " ")
		switch field {
		case "event":
			name = val
		case "data":
			data = append(data, val)
		}
	}
	flush()
	return events
}

func eventsNamed(events []sseEvent, name string) []sseEvent {
	var out []sseEvent
	for _, ev := range events {
		if ev.name == name {
			out = append(out, ev)
		}
	}
	return out
}

func summarize(events []sseEvent) string {
	names := make([]string, 0, len(events))
	for _, ev := range events {
		names = append(names, ev.name)
	}
	if len(names) == 0 {
		return "(no SSE events — the response was not an event-stream)"
	}
	return "[" + strings.Join(names, " ") + "]"
}

func terminalOf(t *testing.T, events []sseEvent) terminalResult {
	t.Helper()
	results := eventsNamed(events, "result")
	if len(results) != 1 {
		t.Fatalf("expected exactly 1 terminal `result` event, got %d. Events: %s", len(results), summarize(events))
	}
	var r terminalResult
	if err := json.Unmarshal([]byte(results[0].data), &r); err != nil {
		t.Fatalf("the terminal envelope is not valid JSON: %v\ndata: %s", err, results[0].data)
	}
	return r
}

func jsonStr(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func bootFixtureBinary(t *testing.T) (base, token string) {
	t.Helper()
	root := repoRoot(t)
	clone := filepath.Join(t.TempDir(), "clone")
	if out, err := runIn(t, root, nil, "git", "clone", "--quiet", "--no-hardlinks", root, clone); err != nil {
		t.Fatalf("l37: git clone failed: %v\n%s", err, out)
	}
	env := append(os.Environ(), "SCD_BUILD_TAGS=gate")
	if out, err := runIn(t, clone, env, "just", "run"); err != nil {
		t.Fatalf("l37: `just run` (SCD_BUILD_TAGS=gate) did not succeed from a clean clone.\n%s", out)
	}
	t.Cleanup(func() { _, _ = runIn(t, clone, nil, "just", "run-stop") })

	base = strings.TrimSpace(readRunFile(t, clone, "address"))
	if base == "" {
		t.Fatal("l37: .run/address is empty after `just run`.")
	}
	token = strings.TrimSpace(readRunFile(t, clone, "token"))
	if token == "" {
		t.Fatal("l37: .run/token missing/empty after `just run`.")
	}
	return base, token
}

func readRunFile(t *testing.T, clone, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(clone, ".run", name))
	if err != nil {
		t.Fatalf("l37: .run/%s missing after `just run` (%v).", name, err)
	}
	return string(b)
}

func runIn(t *testing.T, dir string, env []string, name string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if env != nil {
		cmd.Env = env
	}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("l37: could not find repo root (no go.mod above the test dir).")
		}
		dir = parent
	}
}

var _ = bootBudget // reserved for a future boot-timeout use; keeps the const from going unused if trimmed
