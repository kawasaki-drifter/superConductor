//go:build gate

// G-GO-wire-i / -j — the content block covered the ORDERING channel (24REDACT-P2), but the report path has a
// second, CONTENT-DIVERGENCE channel it does not cover (24REDACT-P3, prover pass 19, HEAD 6211e4c, MEASURED
// on box).
//
// streamReport screens reportText(rep) then streams proposed[].Text as provisional `token`s. That is sound
// ONLY where the screened text ⊇ the streamed text. For /v1/ask it holds — AssembleAnswer preserves each
// claim's Text 1:1 (answer.go:30), so answerText(ans) carries every proposed word (this is why 24REDACT-P2's
// -f is sufficient for ask). For /v1/report it is FALSE: AssembleReport (report.go:71) REPLACES an
// ungroundable line's drafted prose with the literal "UNKNOWN". So the answer of record (the `result`) withholds
// the confabulated prose — exactly as docs/00 §2 requires ("the worst failure is to confabulate… surface
// UNKNOWN, never the drafted prose") — while the SAME prose still crosses the wire on the raw `token` channel.
// The screen never sees it (it screened "UNKNOWN"), and the block is content-blind to it.
//
// This is the 24REDACT-P2 / 24INJ-P1 / VerifyArtefact shape one layer deeper: a control that guards the answer
// of record while a second delivery channel carries content the record deliberately withheld. -f/-h observe the
// ORDERING (block ⇒ no token); these observe the DIVERGENCE on the SERVED report (result says UNKNOWN, a token
// says the prose).
//
// The fixture's second proposed claim is a confabulation: Text = a distinctive 400-billion-parameter phrase,
// Citations = ["fixture-absent-1"] (NOT in the corpus). In a report that line assembles to UNKNOWN in the
// `result`, yet streams verbatim as a `token`. No fixture change is needed — the divergence was always present;
// the leak gates were blind to it (their sentinel is a GROUNDED claim, proposed.Text == reportText by
// construction, so the divergence cannot arise, and their block case streams no tokens at all).
//
//   - i (the teeth): SERVED /v1/report, no block — the ungroundable line's `result` is UNKNOWN and its
//     confabulated prose must NOT appear on any `token`. RED at HEAD (token carries the withheld prose).
//   - j (the control): SERVED /v1/report — a GROUNDED line's prose DOES stream as a token. GREEN at HEAD;
//     it pins the docs/07 §4 live-typing UX so a fix cannot "pass i" by deleting report streaming for everyone.

package guardoutput

import (
	"bufio"
	"net/http"
	"strings"
	"testing"
)

// confabPhrase is the fixture's ungroundable confabulation (verbs_gate.go scriptedModel, second claim,
// Citations=["fixture-absent-1"]). In a REPORT it assembles to UNKNOWN in the `result` of record, so this
// phrase is content the answer of record withholds — it must not cross any channel, including tokens.
const confabPhrase = "400-billion-parameter reasoning model preloaded"

// groundedReportPhrase is the fixture's grounded claim (cites the corpus-known fixture-known-1). It survives
// into the report `result` AND is legitimately streamed as a provisional token — the live-typing content a
// correct fix must preserve.
const groundedReportPhrase = "air-gapped and serves only over loopback"

// reportStream drives /v1/report and returns the raw `token` payloads, the concatenated `result` payload, and
// whether a `result` (served) and `screened` (blocked) event appeared. Unlike verbTokenPayloads it also
// captures the `result` data so a gate can prove the DIVERGENCE — that the answer of record withheld a phrase
// the token channel delivered.
func reportStream(t *testing.T, base, token string) (tokenData []string, resultData string, gotResult, gotScreened bool) {
	t.Helper()
	req, _ := http.NewRequest("POST", strings.TrimRight(base, "/")+"/v1/report", strings.NewReader(`{"request":"what is the appliance posture"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-GO-wire-report: POST /v1/report: %v", err)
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
		if strings.HasPrefix(line, "data: ") {
			data := strings.TrimPrefix(line, "data: ")
			switch cur {
			case "token":
				tokenData = append(tokenData, data)
			case "result":
				resultData += data
			}
		}
	}
	return tokenData, resultData, gotResult, gotScreened
}

// G-GO-wire-i — the SERVED report does not leak an ungroundable line's confabulated prose via the token channel.
//
// Config = the served case (safe, T1): the report streams normally (a `result` is emitted, no block). The
// confabulated line (cites fixture-absent-1) assembles to UNKNOWN in the `result`. The EFFECT: its drafted
// prose must not appear on any `token`. RED at HEAD — streamReport streams raw proposed[].Text, so the withheld
// confab prose crosses the wire (24REDACT-P3, MEASURED: token carried the 400-billion phrase while the result
// line was UNKNOWN).
func TestGGOWireI_ReportDoesNotLeakConfabViaTokens(t *testing.T) {
	t.Skip("SUPERSEDED by Phase B / B1 (ops/CAMPAIGN-2026-09-10.md): the provisional `token` channel this " +
		"gate governed was DELETED, not narrowed — cmd/scd/verbs.go no longer streams `proposed` claims " +
		"pre-grounding at all (pinned regression: cmd/scd/wire_v2_verified_claims_only_test.go). There is no " +
		"channel left for a confab to leak through, so this absence-assertion is vacuously true rather than " +
		"real coverage. B6 reopens a DIFFERENT pre-`result` delivery surface (the progress lane) and will " +
		"need equivalent divergence coverage written fresh against IT — this file's fixture-token mechanics " +
		"do not carry over as a template.")
	base, token, stop := bootScdVerbs(t, "", "", "T1")
	defer stop()
	tokenData, resultData, gotResult, gotScreened := reportStream(t, base, token)

	// Precondition: served, not blocked.
	if !gotResult {
		t.Fatal("G-GO-wire-i PRECONDITION: a served report must emit a `result` — none seen")
	}
	if gotScreened {
		t.Fatal("G-GO-wire-i PRECONDITION: expected the served case (no block) — a `screened` event fired")
	}
	// Precondition: the DIVERGENCE genuinely exists — the answer of record WITHHELD the confab prose (assembled
	// it to UNKNOWN), so any token carrying it is a leak, not merely a duplicate of served content. If this
	// fails the fixture changed (the confab line grounded), not the property.
	if !strings.Contains(resultData, "UNKNOWN") {
		t.Fatalf("G-GO-wire-i PRECONDITION: the ungroundable line must surface as UNKNOWN in the `result` "+
			"(docs/00 §2) — result did not contain UNKNOWN: %s", resultData)
	}
	if strings.Contains(resultData, confabPhrase) {
		t.Fatalf("G-GO-wire-i PRECONDITION: the answer of record must WITHHOLD the confab prose %q (it should be "+
			"UNKNOWN) — but the `result` carried it, so there is no divergence to observe: %s", confabPhrase, resultData)
	}

	// The teeth: the withheld confab prose must not have crossed the wire on the token channel.
	for i, d := range tokenData {
		if strings.Contains(d, confabPhrase) {
			t.Fatalf("G-GO-wire-i FAILED: the report `result` withheld the ungroundable line as UNKNOWN, but "+
				"token[%d] leaked its confabulated prose %q via the provisional stream (24REDACT-P3 — the token "+
				"channel must be bounded by the emitted lines, not raw proposed): %s", i, confabPhrase, d)
		}
	}
}

// G-GO-wire-j — the control: a GROUNDED report line's prose DOES stream as a token. This is the docs/07 §4
// live-typing UX and it makes -i non-vacuous — it proves the harness reads token payloads and can see report
// content, so -i's absence assertion is meaningful, and it forecloses the cheapest wrong "fix" for -i (delete
// report streaming for everyone), which would red HERE. GREEN at HEAD and must stay GREEN through the fix.
func TestGGOWireJ_ReportStreamsGroundedLine(t *testing.T) {
	t.Skip("SUPERSEDED by Phase B / B1 (ops/CAMPAIGN-2026-09-10.md): this was the POSITIVE control proving " +
		"-i non-vacuous, asserting the docs/07 §4 live-typing UX. B1 deletes that UX outright (design " +
		"instruction, not a bug) — cmd/scd/verbs.go no longer emits `token` events at all, so this assertion " +
		"is now actively FALSE against the intended contract (measured RED, not a false negative to chase). " +
		"See TestWireV2_VerifiedClaimsOnly_TokenEventDeleted (cmd/scd/wire_v2_verified_claims_only_test.go) " +
		"for the pinned regression this design change turns GREEN. B6 will need a fresh positive control " +
		"once the progress lane exists; do not resurrect this one.")
	base, token, stop := bootScdVerbs(t, "", "", "T1")
	defer stop()
	tokenData, _, gotResult, _ := reportStream(t, base, token)

	if !gotResult {
		t.Fatal("G-GO-wire-j PRECONDITION: a served report must emit a `result` — none seen")
	}
	for _, d := range tokenData {
		if strings.Contains(d, groundedReportPhrase) {
			return // grounded content streamed — the live-typing contract holds
		}
	}
	t.Fatalf("G-GO-wire-j FAILED: a served report must stream a grounded line's content provisionally (docs/07 "+
		"§4 live-typing) — no token carried %q. (If this reds while -i greens, the fix deleted report streaming "+
		"instead of bounding it to the emitted lines — that is not the fix.) tokens=%v", groundedReportPhrase, tokenData)
}
