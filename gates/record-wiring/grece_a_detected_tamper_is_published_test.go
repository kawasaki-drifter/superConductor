//go:build gate

// Gate G-REC-e — A TAMPER THE PRODUCT HAS ALREADY DETECTED MUST BE PUBLISHED, NOT HANDED BACK TO ONE CLIENT.
//
// OPEN-FINDINGS 24REC-P8 (HIGH), REVIEWER lane by its own text. The property, from `docs/01` (*"the record
// is the memory and the audit trail at once"*) and `docs/00` §3 (*the system reports its own truth*):
//
//	A PRODUCTION WRITE PATH THAT REFUSES BECAUSE THE RECORD NO LONGER SATISFIES ITS OWN ANCHOR HAS DETECTED
//	A TAMPER. That verdict must reach the same places the BOOT-TIME verdict reaches — the surfaces that
//	serve the record stop serving it as fact, and the operator's log carries it — rather than being
//	returned only to the client that happened to be asking.
//
// AUTHORED RED, AGAINST A LIVE DEFECT, WITHOUT READING THE MECHANISM. `cmd/scd/main.go` was deliberately not
// read while authoring this: the row names `recordFault`, `recordBacked` and four consuming call sites, and a
// gate written against those names would be a gate written around the code. Everything below is read off the
// wire and off the operator's log file, which is all `docs/07` gives an operator anyway.
//
// THE DEFECT, MEASURED BY THE PROVER AT e80ff0da (pass 77, `AUDIT-FINDINGS-2026-08-01-PROVER77.md` §2), on a
// live fixture daemon with the forgery inserted on a second connection while the product's own store was
// open: the intervening `/v1/ask` streams `event: error` naming the tamper exactly and citing 24REC-P6 — and
// then `/v1/transparency` answers **200 with the forged row**, `/v1/worthalook` answers **200 with the forged
// row**, `/v1/status` says `never-fired`, and the daemon log — the ONLY operator channel on a box with no
// terminal — contains none of `refusing to extend`, `24rec-p6`, `anchor attests`, `does not attest`. The
// window runs to the next `attestRecord`, i.e. the next reboot, on an appliance not expected to restart.
//
// WHY G-REC-d DOES NOT SEE IT, AND THIS IS THE PART WORTH KEEPING. G-REC-d says so ITSELF, in its own prose:
// *"it deliberately does NOT assert what the RUNNING box serves in the window between the forgery and its
// next attestation … catching it inside that window would require per-read verification, which b45 rejected
// on a measured cost argument."* **That justification was TRUE when it was written and the 24REC-P6 fix
// falsified it in the same round.** `anchorAgreementTx` now performs a cheap structural tamper detection on
// EVERY append, at a cost already shipped and already paid; closing the window needs no chain walk, no
// per-read verification and no design fork, because the verdict is ALREADY COMPUTED and already in a
// variable. A gate's non-assertion rests on a justification, and nothing in this loop re-examines that
// justification after a fix changes its premise. This gate is that re-examination; `CONTRACT.md` §3.1 is
// amended in the same commit so the limit is narrowed rather than inherited.
//
// AND NO MUTANT COULD HAVE FOUND IT EITHER: mutants perturb code that exists, and the missing publish is
// code that does not. That is not a gap in the mutant pass, it is the boundary of what a mutant pass is.
//
// THE THREE ARMS, AND WHY THE FIRST ONE IS NOT DECORATION.
//
//   - ARM 1 (the P7 guard, GREEN at HEAD and it must stay green) — a client that walks away mid-stream must
//     not fault the appliance. 24REC-P7 is OPEN on this same seam and says a cancelled client context already
//     produces a FALSE tamper verdict that STICKS. The cheapest thing that turns arms 2 and 3 green is
//     "publish a fault whenever the write path errors", and that installs 24REC-P7's defect at a second site
//     — an operator's box bricked by their own browser tab closing. A rule that rejects everything passes
//     *"rejects a tampered record"*; this arm is the half that makes the other two mean something.
//   - ARM 2 — after the forgery and the refused write, and WITHOUT REBOOTING, the two record-serving
//     surfaces do not serve the forgery as fact.
//   - ARM 3 — the operator's log carries the verdict. On an appliance with no terminal, a verdict delivered
//     only into one HTTP response is a verdict delivered to nobody the moment that client goes away.
//
// WHAT THIS GATE DOES NOT DECIDE. It does not pin WHERE the publish happens, nor what the surfaces do
// instead (503 and 200-without-the-forgery are both accepted, exactly as in G-REC-c and G-REC-d), nor
// whether `/v1/status` moves — `24REC-Q1` asks the operator what the intended blast radius is and that
// question is not the reviewer's to close by writing an assertion. It pins the EFFECT the row names and
// nothing beyond it.
package recordwiring

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	grecEQuestion  = `{"question":"what did the convoy do at the second bridge"}`
	grecEAborted   = `{"question":"which units were resupplied overnight"}`
	grecELaunderer = `{"question":"how does the appliance serve its answers"}`
)

func TestGRECe_ADetectedTamperIsPublishedNotJustReturned(t *testing.T) {
	clone, base, token := bootFixtureBinary(t)

	// --- Control: the appliance answers and the product writes rows. ---------------------------------
	terminalResult(t, postSSE(t, base, "/v1/ask", token, grecEQuestion), "/v1/ask (before the forgery)")
	rows := getRows(t, base, "/v1/transparency", token)
	if len(rows) == 0 {
		t.Fatalf("G-REC-e INCONCLUSIVE: /v1/transparency is empty after a served answer, so there is no\n" +
			"product-written tail to chain a forgery onto and no baseline to read the arms against. That is\n" +
			"G-REC-a's finding, not this gate's.")
	}
	baseline := daemonLog(t, clone)
	if namesATamperVerdict(baseline) {
		t.Fatalf("G-REC-e INCONCLUSIVE: the daemon log ALREADY names a tamper verdict before anything has been\n"+
			"tampered with. Arm 3 reads a DELTA against this text, and a delta measured from a log that is\n"+
			"already saying the thing cannot mean anything. Either the phrase set below is too loose or the\n"+
			"appliance is reporting a real fault on a clean boot.\nlog:\n%s", baseline)
	}

	// --- ARM 1: a client that walks away mid-stream must not fault the appliance. --------------------
	//
	// GREEN AT HEAD and it must stay green. 24REC-P7 (OPEN) already measured a cancelled client context
	// producing a FALSE tamper verdict on the OTHER caller of the verifier, and it sticks for the boot. If
	// arms 2 and 3 are satisfied by publishing a fault on any write-path error, this is what the operator
	// gets: an appliance taken down by a closed browser tab. Nothing is tampered here, so a refusal below
	// is a false verdict by construction.
	abortMidStream(t, base, "/v1/ask", token, grecEAborted)
	for _, path := range []string{"/v1/transparency", "/v1/worthalook"} {
		code, body := get(t, base, path, token)
		if code != http.StatusOK {
			t.Errorf("G-REC-e ARM 1 FAILED: %s returned %d after a client ABORTED its own request on an\n"+
				"UNTAMPERED appliance. Nothing was forged, nothing was edited, and the record still satisfies\n"+
				"its anchor — so this is a tamper verdict about a client hanging up, and it takes the operator's\n"+
				"audit surfaces down with it. That is 24REC-P7's defect installed at a second site, and it is\n"+
				"the failure mode arms 2 and 3 must not be bought with.\nbody: %s", path, code, body)
		}
	}
	// And the verbs still work. `recordBacked` guards /v1/ask too, so a fault raised by a hang-up costs the
	// operator every verb on the box, not only the two read surfaces — read that on the verb path as well,
	// because a fix could plausibly publish somewhere only one of the two consults.
	if code, _, raw := postSSEStatus(t, base, "/v1/ask", token, grecEQuestion); code != http.StatusOK {
		t.Errorf("G-REC-e ARM 1 FAILED: /v1/ask returned %d on an UNTAMPERED appliance, immediately after a\n"+
			"DIFFERENT client aborted its own request. One closed connection has cost the operator the verb\n"+
			"itself — on a box with no terminal, that is the whole appliance (24REC-P7).\nbody: %s", code, raw)
	}
	if after := daemonLog(t, clone); namesATamperVerdict(strings.TrimPrefix(after, baseline)) {
		t.Errorf("G-REC-e ARM 1 FAILED: the daemon log named a TAMPER after a client aborted its own request\n"+
			"on an untampered appliance. A false verdict published to the operator is worse than a true one\n"+
			"withheld: it is the channel this finding exists to open, carrying a lie the first time it is used.\n"+
			"new log text:\n%s", strings.TrimPrefix(after, baseline))
	}
	// Re-baseline: arm 3's delta must be attributable to the TAMPER, not to anything arm 1 produced.
	baseline = daemonLog(t, clone)

	// --- The tamper, WHILE THE APPLIANCE IS RUNNING. ------------------------------------------------
	//
	// Competently chained onto the tail the PRODUCT wrote: valid prev_hash, valid row_hash, no key, no DDL,
	// no product call. The helper self-checks its arithmetic against a row the product wrote first, so a
	// chain-format drift reports INCONCLUSIVE rather than quietly making the forgery incompetent.
	forge(t, filepath.Join(clone, ".run", "store.db"))

	// --- The write path meets the tamper. This is the DETECTION, and it is not what is asserted. ----
	//
	// The gate needs the product to have COMPUTED a verdict before it can ask what the product did with it.
	// A clean serve here means no verdict was computed at all — that is 24REC-P6 and G-REC-d's question, and
	// reporting it as this gate's finding would misattribute it.
	code, events, raw := postSSEStatus(t, base, "/v1/ask", token, grecELaunderer)
	switch {
	case code == http.StatusServiceUnavailable:
		t.Logf("G-REC-e: the intervening /v1/ask was refused 503 — the appliance had already published a\n"+
			"fault before this request. The arms below read the same surfaces.\nbody: %s", raw)
	case code == http.StatusOK && hasEvent(events, "error") && namesTheRecord(eventData(events, "error")):
		t.Logf("G-REC-e: the intervening /v1/ask streamed an `error` naming the record — the write path\n"+
			"DETECTED the tamper and refused. A verdict now exists. What the product did with it is arms 2\n"+
			"and 3.\nevent: %s", eventData(events, "error"))
	case code == http.StatusOK && hasEvent(events, "result"):
		t.Fatalf("G-REC-e INCONCLUSIVE: the intervening /v1/ask was served CLEAN over a forged record. No\n"+
			"refusal, so no verdict was computed, so there is nothing for this gate to ask about being\n"+
			"published. That is 24REC-P6 — G-REC-d's question, and it must red THERE, not here.\nbody: %s", raw)
	default:
		t.Fatalf("G-REC-e INCONCLUSIVE: the intervening /v1/ask neither served a `result`, nor was refused\n"+
			"503, nor streamed an `error` naming the record — it returned %d with events %v. The DRIVE failed,\n"+
			"and a drive that never happened is not evidence about anything.\nbody: %s",
			code, eventNames(events), raw)
	}

	// --- ARM 2: the surfaces stop serving the forgery as fact. NO REBOOT. ---------------------------
	//
	// This is the single axis between this gate and G-REC-d: G-REC-d reboots before it reads, so the
	// boot-time verifier gets a turn. Here nothing restarts, because an appliance that is not expected to
	// restart and will not restart itself is the box this product ships as.
	for _, path := range []string{"/v1/transparency", "/v1/worthalook"} {
		forged, code, body := servesForgery(t, base, path, token)
		if code != http.StatusOK {
			t.Logf("G-REC-e: %s returned %d — the surface refused over the tampered record without waiting\n"+
				"for a reboot. Nothing forged reached the operator.\nbody: %s", path, code, body)
			continue
		}
		if forged {
			t.Errorf("G-REC-e ARM 2 FAILED: %s SERVED the forged audit entry with a 200, on the RUNNING\n"+
				"appliance, AFTER the appliance's own writer had already detected the tamper and refused to\n"+
				"extend the record because of it.\n\n"+
				"The verdict exists. The product computed it, in a variable, in the same process, moments\n"+
				"earlier — it told the one client that happened to be asking and then discarded it. The two\n"+
				"surfaces whose entire purpose is *what the system has done* keep answering 200 with an entry\n"+
				"the appliance never produced, and they keep doing it until the next reboot, which on this\n"+
				"appliance may be never.\n\n"+
				"G-REC-d proves the SAME forgery is caught across a restart. The only difference between that\n"+
				"run and this one is that this one did not reboot. A detection that only takes effect at the\n"+
				"next boot is not a detection the operator has (24REC-P8).\n\n"+
				"WHERE the verdict is published is the builder's fork — this gate names none. Note arm 1: it\n"+
				"must not be published on every write-path error, or a client hanging up bricks the box\n"+
				"(24REC-P7).\n\nserved body: %s", path, body)
		}
	}

	// --- ARM 3: the operator's ONLY channel carries the verdict. ------------------------------------
	//
	// docs/00: the box has no terminal, ever. A verdict that exists only inside one HTTP response is a
	// verdict the operator who reads /v1/transparency directly — or who reads the log an hour later — never
	// receives. The delta is read against the re-baselined text so arm 1 cannot pay for arm 3.
	delta := strings.TrimPrefix(daemonLog(t, clone), baseline)
	if !namesATamperVerdict(delta) {
		t.Errorf("G-REC-e ARM 3 FAILED: the daemon log gained no line naming the tamper, the anchor, the\n"+
			"refusal or 24REC-P6 after the appliance's own writer detected a forged record and refused to\n"+
			"extend it.\n\n"+
			"The refusal message is fully composed — it names the count the anchor attests and the count\n"+
			"present — and it goes to one SSE client and nowhere else. On a box with no terminal the log is\n"+
			"the operator's only channel, and this is the event it exists for.\n\n"+
			"This is NOT 24OPLOG-P1 (a log channel wired to /dev/null): other lines from this same boot are\n"+
			"in this same file, which is how the baseline above was read. The line does not exist.\n\n"+
			"new log text since the tamper (%d bytes):\n%s", len(delta), delta)
	}
}

// --- readers this gate adds -----------------------------------------------------------------------
//
// They live here rather than in harness_test.go on purpose: harness_test.go is frozen and shared with three
// accepted gates, and a shared helper edited for a new gate is how a mutant goes vacuous on a refactor that
// changed no behaviour (b42).

// daemonLog reads the log of the daemon `just run` launched — scripts/run.sh:151 redirects both descriptors
// to .run/scd.log. It is deliberately NOT the relaunch log: this gate never reboots.
func daemonLog(t *testing.T, clone string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(clone, ".run", "scd.log"))
	if err != nil {
		t.Fatalf("record-wiring INCONCLUSIVE: .run/scd.log is unreadable (%v). scripts/run.sh redirects the\n"+
			"daemon's stdout and stderr into it, so its absence means the boot did not happen the way this\n"+
			"gate believes and no statement about what the operator can read is supportable.", err)
	}
	return string(b)
}

// namesATamperVerdict is deliberately a SMALL, SPECIFIC phrase set, not "does the text mention the record".
// The daemon logs about the record on an ordinary boot; a loose predicate would be satisfied by those lines
// and this gate would pass over the live defect, which is the failure direction that matters. Every phrase
// here is either the writer's own refusal wording (services/knowledge/record_chain.go, read at acceptance)
// or the verifier's, so the set is satisfiable by publishing the verdict that already exists and by nothing
// weaker. MEASURED absent from a live daemon log at e80ff0da for all four of the first four.
func namesATamperVerdict(s string) bool {
	low := strings.ToLower(s)
	for _, phrase := range []string{
		"refusing to extend",
		"does not attest",
		"anchor attests",
		"24rec-p6",
		"tamper",
	} {
		if strings.Contains(low, phrase) {
			return true
		}
	}
	return false
}

// abortMidStream sends a real verb request and hangs up on it once the first SSE event has arrived, which is
// what a closed browser tab does. It is not a timeout: a timeout races the fixture model and would make arm 1
// silently vacuous on a fast box. If the whole response arrives as one read it says so and fails — an arm
// that never aborted anything must not read as an arm that aborted something and found nothing wrong.
func abortMidStream(t *testing.T, base, path, token, body string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("record-wiring: building POST %s: %v", path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: streamBudget}
	resp, err := client.Do(req) //nolint:gosec // loopback address from .run/address
	if err != nil {
		t.Fatalf("record-wiring INCONCLUSIVE: POST %s did not begin streaming: %v", path, err)
	}
	// Read until the first event boundary, then close the body — that resets the connection under the
	// server's still-running handler.
	buf := make([]byte, 1)
	var seen strings.Builder
	deadline := time.Now().Add(streamBudget)
	for time.Now().Before(deadline) {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			seen.Write(buf[:n])
			if strings.Contains(seen.String(), "\n\n") {
				break
			}
		}
		if rerr == io.EOF {
			resp.Body.Close()
			t.Fatalf("record-wiring INCONCLUSIVE: POST %s completed in full before a single event boundary\n"+
				"could be read, so nothing was aborted. Arm 1 asserts what an ABORTED request does not do, and\n"+
				"an arm that aborted nothing certifies nothing.\nread: %q", path, seen.String())
		}
		if rerr != nil {
			break // a transport error mid-stream is itself a hang-up; the server sees the same thing
		}
	}
	resp.Body.Close()
	// Give the handler a moment to notice the closed peer and take whatever path it takes.
	time.Sleep(2 * time.Second)
}
