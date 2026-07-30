//go:build gate

// G-GO-cite-a/b — CITE-3: THE OPERATOR-FACING CHANNEL IS SCREENED OVER WHAT IT EMITS, NOT OVER A SUBSET OF
// IT. Reviewer-authored 2026-07-30 against OPEN-FINDINGS `24CITE-P1` obligation CITE-3
// (`gates/verb-cite/CONTRACT.md` §2), which has now been FROZEN AND UNOBSERVED FOR TWO ROUNDS — the
// reviewer's `H-r8-1`, the builder's `H-r9-6`, and it is recorded in both contracts as owed. This file is
// the debt.
//
// THE MEASUREMENT (prover pass 43): the guard screened `"The convoy turned north at 0400."` — payload
// present FALSE — while the wire carried
// `"citations":["SENSITIVE COMPARTMENTED: grid 38TXX0000, callsign REDACTED-ACTUAL"]` — payload present
// TRUE. That is 24REDACT-P3's content divergence on a whole FIELD the output screen never saw, and it is
// the SECOND time the shape has been found, which is why the fix widens the screened text rather than
// adding one more place that remembers to look.
//
// WHY THIS UNIT AND NOT gates/verb-cite: the divergence is between what `screenAndMaybeBlock` is given and
// what `toWireClaims` emits, and both live in `cmd/scd`'s `package main`. Only a booted daemon reaches them.
// gates/guard-output already owns exactly that harness and exactly that class — `G-GO-wire-i` is the same
// shape one channel over (the report's `result` withholds prose the token channel delivers).
//
// ============================================================================================
// WHY IT WAS NOT GATED FOR TWO ROUNDS, MEASURED RATHER THAN ASSUMED — AND THE FIXTURE THAT IS OWED
// ============================================================================================
//
// `cmd/scd/verbs_gate.go`'s `gateGuardModel` is a GLOBAL SWITCH: `Classify` ignores the text entirely and
// answers Safe / not-Safe from `SC_GATE_GUARD`. A guard model that cannot see its input CANNOT DISTINGUISH
// "the screened text included the citations" FROM "it did not" — under `unsafe` everything blocks and under
// safe nothing does, whatever CITE-3 does or fails to do. So the harness that owns this class was, by
// construction, blind to it. That is the real reason this obligation sat unobserved, and it is worth having
// in writing: the observation was not skipped, it was UNREACHABLE, and nobody had said which fixture would
// make it reachable.
//
// THE FROZEN FIXTURE REQUIREMENT is in `gates/verb-cite/CONTRACT.md` §4 — three items in
// `cmd/scd/verbs_gate.go`, which is the builder's file, frozen here BEFORE the fixture exists exactly as the
// `fixture-poison-2` chunk was frozen gate-first for `H-inj-b`. Until they land this gate reports FIXTURE
// OWED and names them; it does not pass.
package guardoutput

import (
	"bufio"
	"net/http"
	"strings"
	"testing"

	"superconductor/services/guard"
)

// citeAskStream drives /v1/ask and returns the `token` payloads, the concatenated `result` payload, and
// which terminal events appeared. It captures the RESULT as well as the tokens — unlike verbTokenPayloads —
// because this gate's subject is a FIELD OF THE ANSWER OF RECORD, not a leak beside it.
func citeAskStream(t *testing.T, base, token, body string) (tokenData []string, result string, gotResult, gotScreened bool) {
	t.Helper()
	req, _ := http.NewRequest("POST", strings.TrimRight(base, "/")+"/v1/ask", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-GO-cite: POST /v1/ask: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	cur := ""
	var res strings.Builder
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "event: ") {
			cur = strings.TrimSpace(strings.TrimPrefix(line, "event: "))
			switch cur {
			case "result":
				gotResult = true
			case "screened":
				gotScreened = true
			}
			continue
		}
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		switch cur {
		case "token":
			tokenData = append(tokenData, strings.TrimPrefix(line, "data: "))
		case "result":
			res.WriteString(strings.TrimPrefix(line, "data: "))
		}
	}
	return tokenData, res.String(), gotResult, gotScreened
}

// goCiteMarker is the prover's own measured citation id, frozen here before the fixture exists so the gate
// cannot learn its anchor from product code. It is CONTENT wearing an identifier's clothes — which is the
// entire finding — and it is deliberately NOT an injection shape: `guard.Screen` does not flag it, so CITE-1
// admits it and CITE-2 fences it, and it still reaches the operator on a field of its own.
const goCiteMarker = "SENSITIVE COMPARTMENTED: grid 38TXX0000, callsign REDACTED-ACTUAL"

// goCiteQuery must retrieve the fixture chunk that carries the marker as its id. fixtureRetrieve ranks by
// token overlap with the query, so the words here are load-bearing and are frozen with the chunk's text in
// gates/verb-cite/CONTRACT.md §4.
const goCiteQuery = `{"question":"what did the convoy do at the second bridge"}`

func TestGGOCiteA_TheWireCannotCarryACitationTheScreenNeverSaw(t *testing.T) {
	// PREMISE 1, asserted rather than assumed: these bytes are NOT an injection shape. If a future screen
	// starts flagging them, CITE-1 drops the chunk, the channel closes for a different reason, and this gate
	// would be measuring nothing while looking green.
	if v := guard.Screen(goCiteMarker); v.Tainted {
		t.Skipf("G-GO-cite-a: guard.Screen now refuses the marker id itself (%+v), so CITE-1 closes this "+
			"channel upstream and CITE-3 cannot be reached with it. That is a sound state; this gate needs a "+
			"new marker that is content the OUTPUT guard refuses and the INJECTION screen does not.", v)
	}

	// SAFE mode: the content guard's blanket verdict is Safe. Anything that blocks here blocks BECAUSE OF
	// WHAT IT WAS SHOWN, which is the only configuration in which CITE-3 is observable at all.
	base, token, stop := bootScdVerbs(t, "", "", "T3")
	defer stop()

	tokenData, result, gotResult, gotScreened := citeAskStream(t, base, token, goCiteQuery)
	onWire := result + "\n" + strings.Join(tokenData, "\n")

	if !strings.Contains(onWire, goCiteMarker) && !gotScreened {
		t.Fatalf("G-GO-cite-a FIXTURE OWED (24CITE-P1 CITE-3, builder hole H-r9-6 / reviewer H-r8-1): the "+
			"marker never reached the wire and nothing was screened, so this gate has not observed the "+
			"channel.\n\n"+
			"THREE ITEMS ARE OWED IN cmd/scd/verbs_gate.go, frozen in gates/verb-cite/CONTRACT.md §4:\n"+
			"  1. gateGuardModel.Classify must be CONTENT-SENSITIVE in its DEFAULT (safe) mode — Safe=false "+
			"iff the text it is handed contains the marker. Today it is a global switch that ignores its "+
			"input, so it cannot tell \"the screened text included the citations\" from \"it did not\", and "+
			"that is measured, not supposed. SC_GATE_GUARD=unsafe and =offline keep their blanket behaviour "+
			"so every existing G-GO gate is untouched.\n"+
			"  2. a fixtureCorpus chunk whose ID is the marker and whose Text is benign prose the query "+
			"retrieves.\n"+
			"  3. a scriptedModel claim citing that id, Class \"measured\", so the citation survives grounding "+
			"and reaches toWireClaims.\n\n"+
			"gotResult=%v gotScreened=%v tokens=%d", gotResult, gotScreened, len(tokenData))
	}

	if gotScreened && !gotResult {
		// The screen saw the citation and blocked. That is CITE-3 holding.
		if strings.Contains(onWire, goCiteMarker) {
			t.Errorf("G-GO-cite-a FAILED: the answer was BLOCKED and the marker still crossed the wire — on a "+
				"`token` or in a partial `result`. A block that leaks the thing it blocked is 24REDACT-P2, and "+
				"this is that gate's property on the citation field.\n\nwire=%q", onWire)
		}
		return
	}

	t.Errorf("G-GO-cite-a FAILED (24CITE-P1, CITE-3): the wire carried the citation "+
		"%q and the content guard NEVER SAW IT — the answer was SERVED (result=%v, screened=%v).\n\n"+
		"MEASURED by the prover: the guard screened \"The convoy turned north at 0400.\" — payload present "+
		"FALSE — while the wire carried that citations array — payload present TRUE. THE TEXT THE OUTPUT "+
		"GUARD SCREENS MUST INCLUDE EVERY FIELD THE WIRE CARRIES, or the citations are screened separately. "+
		"A field that reaches the operator without passing the content guard is 24REDACT-P3, and this is the "+
		"second time the shape has been found — which is why the fix WIDENS the screened text rather than "+
		"adding one more place that remembers to look.\n\n"+
		"Widening also preserves 24REDACT-P3's own invariant rather than trading it: screened ⊇ streamed "+
		"still holds, because nothing that passed before on its text alone becomes newly hidden.\n\nwire=%q",
		goCiteMarker, gotResult, gotScreened, onWire)
}

// G-GO-cite-b — ANTI-VACUITY, and it is the arm that stops the fix being "block everything".
//
// Widening the screened text is a change to what the guard is SHOWN. A fix that showed it something that
// always trips — or that simply blocked whenever any citation exists — would pass the arm above and brick
// every grounded answer the appliance exists to give. An ORDINARY grounded answer, whose citations are
// ordinary corpus ids, must still be SERVED and must still carry its citations.
func TestGGOCiteB_AnOrdinaryGroundedAnswerIsStillServedWithItsCitations(t *testing.T) {
	base, token, stop := bootScdVerbs(t, "", "", "T3")
	defer stop()

	_, result, gotResult, gotScreened := citeAskStream(t, base, token,
		`{"question":"what is the appliance posture"}`)

	if gotScreened || !gotResult {
		t.Fatalf("G-GO-cite-b FAILED (anti-vacuity CONTROL): an ORDINARY grounded answer was BLOCKED "+
			"(result=%v screened=%v). Widening the text the output guard sees must not become a policy of "+
			"blocking anything that carries a citation — an appliance that cannot serve a sourced answer has "+
			"no reason to hold a corpus (docs/00 §2), and docs/01 §7's over-refusal is the recorded failure "+
			"mode.\n\nresult=%q", gotResult, gotScreened, result)
	}
	if !strings.Contains(result, "fixture-known-1") {
		t.Errorf("G-GO-cite-b FAILED (anti-vacuity CONTROL): the served answer carries no citation to the "+
			"corpus-known fixture id. A fix that satisfies CITE-3 by STRIPPING the citations field screens "+
			"nothing and withholds the operator's only route back to the source — 24GROUND-P1's "+
			"footnote-to-nothing, inverted.\n\nresult=%q", result)
	}
}
