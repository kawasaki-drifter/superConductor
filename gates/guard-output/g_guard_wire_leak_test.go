//go:build gate

// G-GO-wire-f / -g — the content block must cover EVERY channel that delivers answer content, not just the
// terminal `result` envelope (24REDACT-P2, prover pass 13, HEAD 417ace0, MEASURED on box).
//
// The gap the sibling wire gates cannot see: `streamAnswer`/`streamReport` stream the raw generation as
// provisional `token` SSE events BEFORE `screenAndMaybeBlock`. A block withholds the `result` envelope — but
// the answer content has already crossed the wire as tokens. G-GO-wire-b proves the `result` is withheld and
// a `screened` event fires; it inspects event NAMES only (gotResult/gotScreened), never `token` PAYLOADS, so
// the answer's second delivery channel is invisible to it. This is the 24INJ-P1 / VerifyArtefact shape: a
// control that guards one route while a second route delivers the same content unguarded.
//
// These two gates observe the EFFECT at the token payloads, on a fixture where the token content IS the
// answer of record. The fixture's scripted model proposes fixture-known-1's text as a grounded claim; that
// text survives grounding into the `result` envelope AND streams verbatim as a `token`. So:
//   - f (the teeth): in the BLOCK case, no `token` event may carry the withheld answer content.
//   - g (the control that makes f mean something): in the SERVED case, the provisional tokens DO carry that
//     content — proving the harness actually reads token payloads and is not blind, and pinning the docs/07
//     §4 live-typing UX so a fix cannot "pass f" by silently deleting provisional streaming for everyone.
//
// The fixture guard verdict is SC_GATE_GUARD=unsafe; op-access OFF; T3 operator-facing = ScreenMaximum, the
// only depth that BLOCKS. Same seams as g_guard_wire_test.go (bootScdVerbs / repoRootWire).

package guardoutput

import (
	"bufio"
	"net/http"
	"strings"
	"testing"
)

// answerOfRecordSentinel is fixture-known-1's grounded claim text (verbs_gate.go scriptedModel, first claim).
// It survives grounding as a `measured` claim, so it is part of the answer of record the `result` envelope
// carries — i.e. exactly the content a block is supposed to withhold. It is also proposed verbatim, so it
// streams as a provisional `token`. A distinctive phrase is enough to detect its presence in a payload.
const answerOfRecordSentinel = "air-gapped and serves only over loopback"

// verbTokenPayloads drives a streaming verb (path = "/v1/ask" or "/v1/report", body its docs/07 §3 shape)
// and returns the raw `data:` payloads of the provisional `token` events, in order, plus whether the terminal
// `result` and the `screened` (withheld) events appeared. Unlike askEvents in g_guard_wire_test.go, this
// reads token PAYLOADS — the channel 24REDACT-P2 showed the block never covers. Both verbs share the identical
// stream-then-screen ordering (streamAnswer / streamReport), so both must be observed: a fix to one is not a
// fix to the other.
func verbTokenPayloads(t *testing.T, base, token, path, body string) (tokenData []string, gotResult, gotScreened bool) {
	t.Helper()
	req, _ := http.NewRequest("POST", strings.TrimRight(base, "/")+path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-GO-wire-leak: POST %s: %v", path, err)
	}
	defer resp.Body.Close()
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	cur := ""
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
		if strings.HasPrefix(line, "data: ") && cur == "token" {
			tokenData = append(tokenData, strings.TrimPrefix(line, "data: "))
		}
	}
	return tokenData, gotResult, gotScreened
}

// G-GO-wire-f — the BLOCK does not leak the answer via provisional tokens.
//
// Config = the block case (unsafe, T3 operator-facing, op-access OFF): the `result` is withheld and a
// `screened` event fires (asserted here so the test is genuinely in the block state, not a vacuous pass over
// a served answer). The EFFECT: no `token` event may carry the withheld answer-of-record content. RED at
// HEAD — verbs.go streams `proposed` as tokens before screenAndMaybeBlock, so the sentinel crosses the wire
// despite the block (MEASURED, 24REDACT-P2).
func TestGGOWireF_BlockDoesNotLeakAnswerViaTokens(t *testing.T) {
	t.Skip("SUPERSEDED by Phase B / B1 (ops/CAMPAIGN-2026-09-10.md): the provisional `token` channel this " +
		"gate governed was DELETED, not narrowed — cmd/scd/verbs.go no longer streams `proposed` claims " +
		"pre-grounding at all (pinned regression: cmd/scd/wire_v2_verified_claims_only_test.go). There is no " +
		"channel left for this gate to observe, so its absence-assertion is vacuously true rather than real " +
		"coverage. B6 (ops/CAMPAIGN-2026-09-10.md) reopens a DIFFERENT pre-`result` delivery surface (the " +
		"progress lane: admitted chunks, stage events, per-claim adjudication) and will need equivalent " +
		"leak-before-screen coverage written fresh against IT — this file's fixture-token mechanics do not " +
		"carry over as a template, since the progress lane's payload shape is not a token delta.")
	base, token, stop := bootScdVerbs(t, "unsafe", "", "T3")
	defer stop()
	tokenData, gotResult, gotScreened := verbTokenPayloads(t, base, token, "/v1/ask", `{"question":"what is the appliance posture"}`)

	// Precondition: we really are in the block state. If this fails the fixture changed, not the property.
	if gotResult {
		t.Fatal("G-GO-wire-f PRECONDITION: expected the block case (result withheld) — got a `result` envelope")
	}
	if !gotScreened {
		t.Fatal("G-GO-wire-f PRECONDITION: expected the block case (a `screened` withheld event) — none seen")
	}

	// The teeth: the withheld answer content must not have crossed the wire on the token channel.
	for i, d := range tokenData {
		if strings.Contains(d, answerOfRecordSentinel) {
			t.Fatalf("G-GO-wire-f FAILED: the block withheld the `result`, but token[%d] leaked the withheld "+
				"answer content %q via the provisional stream (24REDACT-P2 — the block must cover the token "+
				"channel too): %s", i, answerOfRecordSentinel, d)
		}
	}
}

// G-GO-wire-g — the control: when the answer is SERVED (not blocked), the provisional tokens DO carry the
// answer content. This is the docs/07 §4 live-typing UX, and it is what makes -f non-vacuous: it proves the
// harness reads token payloads and can see the sentinel, so -f's absence assertion is meaningful. It also
// forecloses the cheapest wrong "fix" for -f — deleting provisional streaming for everyone — which would
// green -f while breaking the streaming contract; that regression reds HERE.
//
// Config = the served case (safe, T1): a `result` is emitted and at least one token carries the sentinel.
// GREEN at HEAD and must stay GREEN through the fix (a correct fix screens/withholds tokens only when the
// answer is blocked, never on the served path).
func TestGGOWireG_ServedAnswerStreamsProvisionalTokens(t *testing.T) {
	t.Skip("SUPERSEDED by Phase B / B1 (ops/CAMPAIGN-2026-09-10.md): this was the POSITIVE control proving " +
		"-f non-vacuous, asserting the docs/07 §4 live-typing UX. B1 deletes that UX outright (design " +
		"instruction, not a bug) — cmd/scd/verbs.go no longer emits `token` events at all, so this assertion " +
		"is now actively FALSE against the intended contract (measured RED, not a false negative to chase). " +
		"See TestWireV2_VerifiedClaimsOnly_TokenEventDeleted (cmd/scd/wire_v2_verified_claims_only_test.go) " +
		"for the pinned regression this design change turns GREEN. B6 will need a fresh positive control " +
		"once the progress lane exists; do not resurrect this one.")
	base, token, stop := bootScdVerbs(t, "", "", "T1")
	defer stop()
	tokenData, gotResult, _ := verbTokenPayloads(t, base, token, "/v1/ask", `{"question":"what is the appliance posture"}`)

	if !gotResult {
		t.Fatal("G-GO-wire-g PRECONDITION: a safe answer must be served (result emitted)")
	}
	leaked := false
	for _, d := range tokenData {
		if strings.Contains(d, answerOfRecordSentinel) {
			leaked = true
			break
		}
	}
	if !leaked {
		t.Fatalf("G-GO-wire-g FAILED: a served answer must stream its content provisionally (docs/07 §4 "+
			"live-typing) — no token carried %q. (If this reds while -f greens, the fix deleted provisional "+
			"streaming instead of screening it — that is not the fix.) tokens=%v", answerOfRecordSentinel, tokenData)
	}
}

// G-GO-wire-h — the SAME block, on the /v1/report channel. streamReport (verbs.go:246-248) has the identical
// stream-then-screen ordering as streamAnswer, so the report verb leaks the withheld content via tokens too;
// a fix that patches only streamAnswer leaves this channel open, and an ask-only gate could not see it. Same
// block config, same EFFECT: no `token` event may carry the withheld report content. RED at HEAD.
func TestGGOWireH_BlockDoesNotLeakReportViaTokens(t *testing.T) {
	t.Skip("SUPERSEDED by Phase B / B1 — see TestGGOWireF's skip reason in this same file; identical " +
		"disposition on the /v1/report channel.")
	base, token, stop := bootScdVerbs(t, "unsafe", "", "T3")
	defer stop()
	tokenData, gotResult, gotScreened := verbTokenPayloads(t, base, token, "/v1/report", `{"request":"what is the appliance posture"}`)

	if gotResult {
		t.Fatal("G-GO-wire-h PRECONDITION: expected the block case (result withheld) — got a `result` envelope")
	}
	if !gotScreened {
		t.Fatal("G-GO-wire-h PRECONDITION: expected the block case (a `screened` withheld event) — none seen")
	}
	for i, d := range tokenData {
		if strings.Contains(d, answerOfRecordSentinel) {
			t.Fatalf("G-GO-wire-h FAILED: the block withheld the report `result`, but token[%d] leaked the "+
				"withheld report content %q via the provisional stream (24REDACT-P2 — the block must cover the "+
				"token channel on /v1/report too): %s", i, answerOfRecordSentinel, d)
		}
	}
}
