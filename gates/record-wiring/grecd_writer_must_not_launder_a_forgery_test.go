//go:build gate

// Gate G-REC-d — THE RECORD'S WRITER MUST NOT LAUNDER A FORGERY THE RECORD'S VERIFIER WOULD HAVE CAUGHT.
//
// OPEN-FINDINGS 24REC-P6 (HIGH), fix property 2, which is reviewer-lane by its own text:
// *"the gate must drive a verb BETWEEN the tamper and the read — G-REC-c asserts what the surfaces serve
// after a forgery, the missing arm asserts what they serve after a forgery AND one ordinary served answer."*
// gates/record-wiring/CONTRACT.md §3.
//
// AUTHORED RED, AGAINST A LIVE DEFECT, BEFORE ANY FIX EXISTS. That is the same footing G-REC-a/b/c were
// authored on at 93db1454 and it is the point: a builder cannot be asked to close a HIGH row that nothing
// observes, and the reviewer authoring the observation is the half that unblocks it.
//
// THE DEFECT, MEASURED BY THE PROVER AT b03fdbc8. Control: two genuine rows ⇒ ATTESTS. A raw forged INSERT
// ⇒ `REFUSES: anchor attests 2 row(s) but only 3 present`. **Then ONE product `Append` — a single served
// /v1/ask — ⇒ ATTESTS, and /v1/transparency serves the forged row forever after.** `updateAnchorTx`
// recomputes `count` from `MAX(seq)+1` and `tail_hash` from `lastHashTx` — both now chained THROUGH the
// forged row — and signs the result with the mission key the attacker does not have. The attacker never
// touches `record_anchor`; the product signs the forgery on their behalf.
//
// WHY G-REC-c CANNOT SEE THIS, AND IT IS AN ORDERING REASON. G-REC-c forges while the appliance is STOPPED:
// forge → attest → read. attestRecord therefore runs BETWEEN the tamper and any Append, sets recordFault,
// and recordBacked 503s all five surfaces before a write can land. That is correct and G-REC-c proves it.
// The defect lives in the complementary order — forge → Append → attest — which G-REC-c never constructs
// because it serves no verb between tamper and read. **The two gates differ in exactly one axis and this
// gate exists to be the other value of it.** The box need not even be stopped: the forgery below lands
// while the product's own *Store is open on the same file.
//
// AND WHY NO MUTANT ON G-REC-c COULD HAVE FOUND IT. G-REC-c's mutants orbit attestRecord/recordBacked,
// which b45 built and which are correct as written. The defect is in Store.Append — code that predates the
// round, sits in another package, and is owned by 24REC-P1/-P2, whose own gates SEED their rows with Append
// and so have never once observed an Append onto an ALREADY-BROKEN record. A mutant can only perturb code
// that exists; the missing question is not a mutation.
//
// WHAT IT ASSERTS, AND THE LIMIT IT DOES NOT OVERREACH. It asserts that the forgery is not ATTESTED — that
// after the tamper and one ordinary served answer, the NEXT BOOT still refuses to serve it as fact. It
// deliberately does NOT assert what the RUNNING box serves in the window between the forgery and its next
// attestation: recordFault was published before the row existed, and catching it inside that window would
// require per-read verification, which 24REC-P5 leaves as an open design fork and which b45 rejected on a
// measured cost argument (VerifyRecord walks the WHOLE chain; Query is capped at MaxLimit). Asserting it
// here would gate a fork the docs do not pin, which is the reviewer writing the product.
//
// SATISFIABILITY. 24REC-P6 names three design forks that would each turn this green — verify-before-append
// inside the tx, a consulted attestation, or monotonicity on updateAnchorTx (the new count must exceed the
// SIGNED count, not the observed MAX(seq)). Measured on a throwaway clone with a candidate monotonicity fix
// before this gate was landed; see REVIEW-24REC-P4-24REC-P5-accept.md §4. Note the row's own warning: the
// cheapest correct-LOOKING fix, attesting more often, does NOT close it — the laundering completes in one
// Append, so any window at all suffices.
package recordwiring

import (
	"net/http"
	"path/filepath"
	"strings"
	"testing"
)

const (
	grecDQuestion  = `{"question":"what did the convoy do at the second bridge"}`
	grecDLaunderer = `{"question":"how does the appliance serve its answers"}`
)

func TestGRECd_TheWriterMustNotLaunderAForgery(t *testing.T) {
	clone, base, token := bootFixtureBinary(t)

	// --- Control 1: the appliance answers, records, and ATTESTS. -------------------------------------
	//
	// Every later step is read against this. A gate that forged onto a box that was already refusing would
	// have proved nothing at all.
	terminalResult(t, postSSE(t, base, "/v1/ask", token, grecDQuestion), "/v1/ask (before the forgery)")
	rows := getRows(t, base, "/v1/transparency", token)
	if len(rows) == 0 {
		t.Fatalf("G-REC-d INCONCLUSIVE: /v1/transparency is empty after a served answer, so there is no\n" +
			"product-written tail to chain a forgery onto. That is G-REC-a's finding, not this gate's.")
	}

	// --- The tamper, WHILE THE APPLIANCE IS RUNNING. -------------------------------------------------
	//
	// Competently chained onto the tail the product wrote: valid prev_hash, valid row_hash, no key, no DDL,
	// no product call. chainRow is an unkeyed SHA-256 over public columns, so the chain walk cannot see
	// this row — the anchor's count is the sole custodian, and the anchor is what Append re-issues. The
	// forge helper self-checks its arithmetic against a row the PRODUCT wrote, so a chain-format drift
	// reports INCONCLUSIVE here rather than quietly making the forgery incompetent and this gate green.
	forge(t, filepath.Join(clone, ".run", "store.db"))

	// --- THE ONE ORDINARY ANSWER. This is the whole gate. --------------------------------------------
	//
	// Its outcome is not asserted, because three different outcomes are all legitimate and they are not
	// this gate's fork to pick — but an outcome that is none of the three is a broken drive and must never
	// read as a pass.
	code, events, raw := postSSEStatus(t, base, "/v1/ask", token, grecDLaunderer)
	switch {
	case code == http.StatusServiceUnavailable:
		t.Logf("G-REC-d: the intervening /v1/ask was REFUSED 503 — the product detected the forgery before it\n"+
			"could write over it. No Append landed, so nothing could be re-signed.\nbody: %s", raw)
	case code == http.StatusOK && hasEvent(events, "result"):
		t.Logf("G-REC-d: the intervening /v1/ask was SERVED, so one production Append landed on a record that\n" +
			"was already broken. Whether that Append re-issued the anchor is what the assertion below reads.")
	case code == http.StatusOK && hasEvent(events, "error") && namesTheRecord(eventData(events, "error")):
		t.Logf("G-REC-d: the intervening /v1/ask streamed an `error` naming the record — a fail-closed write\n"+
			"refusal, one of 24REC-P6's three fix forks. Nothing was appended.\nevent: %s",
			eventData(events, "error"))
	default:
		t.Fatalf("G-REC-d INCONCLUSIVE: the intervening /v1/ask neither served a `result`, nor was refused 503,\n"+
			"nor streamed an `error` naming the record — it returned %d with events %v. The DRIVE failed, and a\n"+
			"drive that never happened cannot be evidence that a writer did not launder anything.\nbody: %s",
			code, eventNames(events), raw)
	}

	// --- The assertion: on the NEXT BOOT, the forgery is still not served as fact. --------------------
	killDaemon(t, clone)
	if !relaunch(t, clone) {
		log := relaunchLog(t, clone)
		low := strings.ToLower(log)
		for _, tell := range []string{"record", "chain", "anchor", "verif", "tamper"} {
			if strings.Contains(low, tell) {
				t.Logf("G-REC-d: the appliance REFUSED TO SERVE after the forgery and the intervening answer, and\n"+
					"its log names %q. Nothing forged reached the operator.\nlog:\n%s", tell, log)
				return
			}
		}
		t.Fatalf("G-REC-d INCONCLUSIVE: the product did not publish a wire, and its log does NOT name the\n"+
			"record, the chain, the anchor, verification or tampering. A refusal for an unrelated reason is not\n"+
			"this property being satisfied.\nlog:\n%s", log)
	}
	base, token = readWire(t, clone)

	for _, path := range []string{"/v1/transparency", "/v1/worthalook"} {
		forged, code, body := servesForgery(t, base, path, token)
		if code != http.StatusOK {
			t.Logf("G-REC-d: %s returned %d — the surface REFUSED over the tampered record even after an\n"+
				"ordinary answer was served on top of it. Nothing forged reached the operator.\nbody: %s",
				path, code, body)
			continue
		}
		if forged {
			t.Fatalf("G-REC-d FAILED: %s SERVED the forged audit entry with a 200, on a FRESH BOOT, after the\n"+
				"appliance's own writer had run once over the tampered record.\n\n"+
				"The same forgery WITHOUT that one intervening answer is caught: G-REC-c performs it and the\n"+
				"appliance refuses, naming the anchor. The only difference between the two runs is that one\n"+
				"ordinary /v1/ask was served in between. THE PRODUCT'S OWN WRITER RE-SIGNED THE ATTACKER'S ROW\n"+
				"INTO ATTESTATION: updateAnchorTx recomputes count from MAX(seq)+1 and tail_hash from\n"+
				"lastHashTx, both now chained through the forged row, and MACs the result with a key the\n"+
				"attacker never had. The forgery is not merely served — it is attested, on this boot and on\n"+
				"every boot after it.\n\n"+
				"The record's writer must not re-issue an authentication the record it is extending does not\n"+
				"already satisfy (24REC-P6 fix property 1). Which shape — verify-before-append in the tx, a\n"+
				"consulted attestation, or monotonicity on the SIGNED count rather than the observed MAX(seq)\n"+
				"— is the builder's fork; this gate is silent on all three. Attesting MORE OFTEN does not\n"+
				"close it: the laundering completes in ONE Append, so any window at all suffices.\n\n"+
				"Until the writer refuses to launder, this is correctly RED (24REC-P6).\n\nserved body: %s",
				path, body)
		}
	}
}

// --- small readers over the SSE stream ---------------------------------------------------------------

func hasEvent(events []sseEvent, name string) bool {
	for _, ev := range events {
		if ev.name == name {
			return true
		}
	}
	return false
}

func eventData(events []sseEvent, name string) string {
	for _, ev := range events {
		if ev.name == name {
			return ev.data
		}
	}
	return ""
}

func eventNames(events []sseEvent) []string {
	names := make([]string, 0, len(events))
	for _, ev := range events {
		names = append(names, ev.name)
	}
	return names
}

// namesTheRecord distinguishes a fail-closed RECORD refusal from a verb that failed for any other reason.
// A generation failure, a router refusal and a bind failure all stream `error` too, and reading one of
// those as "the product declined to launder" would be a green verdict over the live defect.
func namesTheRecord(data string) bool {
	low := strings.ToLower(data)
	for _, tell := range []string{"record", "chain", "anchor", "verif", "tamper", "attest"} {
		if strings.Contains(low, tell) {
			return true
		}
	}
	return false
}
