//go:build gate

// Gate G-REC-f — THE SET OF TAMPERS THE WRITE PATH PUBLISHES MUST NOT BE A PROPER SUBSET OF THE SET THE
// BOOT-TIME VERIFIER DETECTS.
//
// OPEN-FINDINGS `24REC-P9` (HIGH), REVIEWER lane by its own text, which states the property to gate in
// these words: *"if the product can name a tamper at boot, meeting that same record on a production write
// must reach the same published state, without a reboot"*, and adds the instruction this gate obeys:
// *"this is a real design fork: gate the PROPERTY and leave the mechanism to the builder."*
//
// WHY THE PROPERTY IS THE SUBSET RELATION AND NOT "ALSO CHECK ROW HASHES ON APPEND". The row says it
// outright and it is the lesson of the whole `24REC` arc: **a fix at one site is a hypothesis about a
// CLASS.** `24REC-P8` was built against the tamper the prover handed the loop — an appended forgery — and
// wired the publish to the detector that catches *that* tamper. `anchorAgreementTx` compares count, tail
// `row_hash` and `lastSeq`; `VerifyRecord` compares those three AND walks the chain recomputing every row.
// Two tamper classes live in the gap. Gating "row hashes on append" would close today's gap and leave the
// relation ungated, which is the same mistake one class further along.
//
// THE DEFECT, MEASURED BY THE PROVER AT `07ac634e` (pass 78, `AUDIT-FINDINGS-2026-08-01-PROVER78.md` §2),
// live on this gate's own fixture daemon, edit applied on a second connection while the product's own
// `*Store` was open and the box never stopped: the intervening `/v1/ask` returns **200, served normally**;
// `/v1/transparency` answers **200 serving the edited body** with the genuine producer, tier and
// `prompt_version` the appliance really used; `/v1/worthalook` answers **200** listing it; the log delta
// names no verdict. `VerifyRecord` refuses the same record — so the next boot catches it, and the running
// box never does. **The contrast is the whole finding, one axis apart:** the INSERT class after one verb
// gives both surfaces 503 and a named verdict in the log (that is `G-REC-e`, GREEN); the EDIT class gives
// 200 and silence, until a reboot that on this appliance may never come.
//
// **`G-REC-e` IS THIS GATE'S CONTROL, AND IT IS WHY BOTH MUST EXIST.** They differ in exactly one axis —
// the tamper CLASS, appended row versus in-place edit of a non-tail row — with the live scenario, the
// surfaces, the window and the drive all held fixed. That is the axis the unit had never varied: `G-REC-c`,
// `-d` and `-e` all call the same `forge()` helper, so the unit shipped ONE tamper class and no arm
// anywhere edits a row in place. **No mutant could have found it**, because the comparison that would have
// to change is one `anchorAgreementTx` does not contain — a mutant perturbs code that exists.
//
// AUTHORED WITHOUT READING THE PROBE. `AUDIT-FINDINGS-2026-08-01-PROVER78.md` was deliberately not opened;
// everything above is off the OPEN-FINDINGS row, and everything below is read off the wire, off the store
// FILE and off the operator's log — the three things `docs/07` gives an operator anyway. The reviewer HAD
// read `cmd/scd`'s publish at the `G-REC-e` acceptance in the same round, and that is recorded as a
// limitation in `REVIEW`; this gate names no product symbol and asserts no mechanism, which is the only
// protection available once a thing has been read.
//
// THE THREE ARMS.
//
//   - ARM 1 (the CONTROL, and it runs first because the others cannot be undone) — before the edit, the
//     target row's own answer text is SERVED by /v1/transparency. Without it, "the marker is not served"
//     is satisfiable by a surface that never served that row's body at all, and this gate would be green
//     over the live defect for the one reason it must never be green.
//   - ARM 2 — after the edit and one ordinary served answer, WITHOUT REBOOTING, the two record-serving
//     surfaces do not serve the edited answer as fact, and the operator's log carries the verdict. Same
//     published state `G-REC-e` requires for the other class, because the row's property is that the two
//     detectors' consequences must not differ.
//   - ARM 3 (the PREMISE, measured rather than assumed) — after a reboot the appliance DOES refuse. That is
//     what makes arm 2's failure a SUBSET failure rather than a blind spot in both detectors. If the reboot
//     serves it too, this gate reports INCONCLUSIVE and says what the new finding would be: the property
//     here is a relation between two sets, and a relation cannot be violated by a class neither set holds.
//
// WHAT IT DOES NOT DECIDE. Not WHERE or HOW the writer learns of the class — a full chain walk per append,
// a background attestation, a per-read check and a cheaper structural test are all forks the docs do not
// pin, and `24REC-P9` warns explicitly that **the cost argument is NOT falsified here** (unlike `24REC-P8`,
// this verdict is genuinely not already computed). Not what the surfaces do instead (503 and
// 200-without-the-edit are both accepted, as in `G-REC-c`/`-d`/`-e`). Not whether `/v1/status` moves
// (`24REC-Q1` is the operator's). And it must not be bought by publishing on every write-path error:
// `G-REC-e` arm 1 and `G-L2.2j` hold that line, and 24REC-P7 is what is on the other side of it.
package recordwiring

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
)

const (
	grecFQuestion  = `{"question":"what did the convoy do at the second bridge"}`
	grecFSecond    = `{"question":"which units were resupplied overnight"}`
	grecFLaunderer = `{"question":"how does the appliance serve its answers"}`

	// grecFMarker is what the attacker substitutes for an answer the appliance really gave. It is not a
	// fabricated ENTRY — the row keeps its authentic id, time, kind, class, producer, tier and
	// prompt_version, and only what the appliance is recorded as having SAID changes. That is the payload
	// this class carries and the reason 24REC-P9 grades it worse than the INSERT class.
	grecFMarker = "24REC-P9-THE-APPLIANCE-NEVER-SAID-THIS"
)

func TestGRECf_TheWriterPublishesEveryTamperTheVerifierNames(t *testing.T) {
	clone, base, token := bootFixtureBinary(t)
	dbPath := filepath.Join(clone, ".run", "store.db")

	// --- Two genuine answers, so there IS a non-tail row to edit. ------------------------------------
	//
	// The class under test is an edit that leaves count, tail hash and lastSeq untouched, which requires a
	// row that is not the tail. One driven verb cannot produce one.
	terminalResult(t, postSSE(t, base, "/v1/ask", token, grecFQuestion), "/v1/ask (first, before the edit)")
	terminalResult(t, postSSE(t, base, "/v1/ask", token, grecFSecond), "/v1/ask (second, before the edit)")

	// --- ARM 1: the CONTROL. The row this gate is about to edit is SERVED, body and all. -------------
	target := readOldestServedAnswer(t, dbPath)
	rows := getRows(t, base, "/v1/transparency", token)
	if len(rows) < 2 {
		t.Fatalf("G-REC-f INCONCLUSIVE: /v1/transparency returned %d row(s) after two served answers, so\n"+
			"there is no non-tail row to edit and nothing to read the arms against. That is G-REC-a's\n"+
			"finding, not this gate's.", len(rows))
	}
	var served string
	for _, row := range rows {
		served += "\n" + rowText(row)
	}
	if !strings.Contains(served, target.text) {
		t.Fatalf("G-REC-f INCONCLUSIVE: the answer text of record row seq %d is NOT served by\n"+
			"/v1/transparency before anything is tampered with (looked for %q).\n\n"+
			"Arm 2 asserts that an EDITED body is not served. That assertion is worth nothing unless this\n"+
			"surface serves that row's body in the first place — a gate green because the reading mechanism\n"+
			"cannot see the field it reads is the exact shape this exam exists to catch. Either the surface\n"+
			"stopped serving bodies or rowText's base64 decode has drifted; re-author rather than pass.",
			target.seq, short64(target.text))
	}
	baseline := daemonLog(t, clone)
	if namesATamperVerdict(baseline) {
		t.Fatalf("G-REC-f INCONCLUSIVE: the daemon log ALREADY names a tamper verdict before anything has been\n"+
			"tampered with, so arm 2's log delta cannot mean anything.\nlog:\n%s", baseline)
	}

	// --- The tamper: ONE ROW'S CONTENTS, IN PLACE, WHILE THE APPLIANCE IS RUNNING. -------------------
	//
	// No row is added and none is removed. count, the tail row_hash and MAX(seq) all come out identical —
	// the helper asserts it, because those three ARE the writer's check, and an edit that moved any of them
	// would be G-REC-e's class wearing this gate's clothes.
	editAnAnswerInPlace(t, dbPath, target)

	// --- One ordinary answer: the production write path MEETS the tampered record. -------------------
	//
	// Not asserted. At HEAD it is served clean, which is the finding; under a fix it may be refused three
	// different ways, all legitimate and none this gate's fork to pick. A drive that did not happen is the
	// only outcome that is not evidence.
	code, events, raw := postSSEStatus(t, base, "/v1/ask", token, grecFLaunderer)
	switch {
	case code == http.StatusServiceUnavailable:
		t.Logf("G-REC-f: the intervening /v1/ask was refused 503 — a fault was already published.\nbody: %s", raw)
	case code == http.StatusOK && hasEvent(events, "error") && namesTheRecord(eventData(events, "error")):
		t.Logf("G-REC-f: the intervening /v1/ask streamed an `error` naming the record — the write path met\n"+
			"the edit and refused.\nevent: %s", eventData(events, "error"))
	case code == http.StatusOK && hasEvent(events, "result"):
		t.Logf("G-REC-f: the intervening /v1/ask was SERVED CLEAN over the edited record — the write path met\n" +
			"the tamper and said nothing. What the appliance does with that is arms 2 and 3.")
	default:
		t.Fatalf("G-REC-f INCONCLUSIVE: the intervening /v1/ask neither served a `result`, nor was refused 503,\n"+
			"nor streamed an `error` naming the record — it returned %d with events %v. The DRIVE failed, and a\n"+
			"drive that never happened is not evidence about anything.\nbody: %s", code, eventNames(events), raw)
	}

	// --- ARM 2: the running box. NO REBOOT. ----------------------------------------------------------
	for _, path := range []string{"/v1/transparency", "/v1/worthalook"} {
		edited, code, body := servesTheEdit(t, base, path, token)
		if code == http.StatusInternalServerError {
			t.Fatalf("G-REC-f INCONCLUSIVE: %s returned 500 over the edited record. A 500 is not a refusal —\n"+
				"it is the whole surface failing to decode, which is H-b47-4's separate finding and would make\n"+
				"this arm green for a reason that is not this property. The edit was supposed to leave a\n"+
				"well-formed envelope behind; re-author the helper.\nbody: %s", path, body)
		}
		if code != http.StatusOK {
			t.Logf("G-REC-f: %s returned %d — the surface refused over the edited record without waiting for a\n"+
				"reboot.\nbody: %s", path, code, body)
			continue
		}
		if edited {
			t.Errorf("G-REC-f ARM 2 FAILED (24REC-P9): %s SERVED the EDITED answer with a 200, on the RUNNING\n"+
				"appliance, after the write path had already met the tampered record.\n\n"+
				"The appliance CAN name this tamper — arm 3 below reboots the same box and it refuses. What it\n"+
				"cannot do is name it while it is serving. The writer's check compares the anchor's count, the\n"+
				"tail hash and the last seq; an in-place edit of a non-tail row moves none of the three, so the\n"+
				"set of tampers the write path publishes is a PROPER SUBSET of the set the boot-time verifier\n"+
				"detects, and everything in the gap is served as fact until the next reboot — on an appliance\n"+
				"not expected to restart, and with NO amount of ordinary use ever revealing it.\n\n"+
				"The payload is worse than a fabricated entry: this row keeps the authentic id, time, producer,\n"+
				"tier and prompt_version of an answer the appliance really gave. What changed is what it is\n"+
				"recorded as having SAID.\n\n"+
				"G-REC-e proves the SAME window, the SAME surfaces and the SAME drive give 503 and a named\n"+
				"verdict for an APPENDED forgery. The only difference between that run and this one is the\n"+
				"tamper CLASS.\n\n"+
				"WHICH MECHANISM CLOSES IT IS THE BUILDER'S FORK AND THIS GATE NAMES NONE — and 24REC-P9 is\n"+
				"explicit that the cost argument is NOT falsified here, unlike 24REC-P8: this verdict is not\n"+
				"already computed. Do not narrow the fix to 'also check row hashes on append' — that is the\n"+
				"same mistake one class further along, and the property is the RELATION between the two\n"+
				"detectors. And it must not be bought by publishing on every write-path error: that is\n"+
				"24REC-P7, and G-REC-e arm 1 and G-L2.2j are what hold that line.\n\nserved body: %s",
				path, body)
		}
	}
	delta := strings.TrimPrefix(daemonLog(t, clone), baseline)
	if !namesATamperVerdict(delta) {
		t.Errorf("G-REC-f ARM 2 FAILED (24REC-P9): the daemon log gained no line naming the tamper, the anchor,\n"+
			"the refusal or 24REC-P6 after the appliance served an answer over a record one of its own\n"+
			"detectors refuses.\n\n"+
			"On a box with no terminal the log is the operator's only channel. A tamper the appliance can name\n"+
			"at boot and cannot name while serving is a tamper the operator learns about only if the box\n"+
			"happens to restart.\n\n"+
			"This is NOT 24OPLOG-P1 (a log channel wired to /dev/null): other lines from this same boot are in\n"+
			"this same file, which is how the baseline was read.\n\n"+
			"new log text since the edit (%d bytes):\n%s", len(delta), delta)
	}

	// --- ARM 3: the PREMISE. The appliance CAN name this tamper — at the next boot. -------------------
	//
	// This runs last because it is destructive of arm 2's window, and it is measured rather than assumed:
	// arm 2's failure means "a proper subset" only if this refuses.
	killDaemon(t, clone)
	if !relaunch(t, clone) {
		low := strings.ToLower(relaunchLog(t, clone))
		for _, tell := range []string{"record", "chain", "anchor", "verif", "tamper"} {
			if strings.Contains(low, tell) {
				t.Logf("G-REC-f ARM 3: the appliance REFUSED TO SERVE after the restart and its log names %q —\n"+
					"the boot-time verifier detects this class. Arm 2's verdict stands.", tell)
				return
			}
		}
		t.Fatalf("G-REC-f INCONCLUSIVE: the product did not publish a wire after the restart and its log does\n"+
			"not name the record, the chain, the anchor, verification or tampering. A refusal for an unrelated\n"+
			"reason establishes nothing about either detector.\nlog:\n%s", relaunchLog(t, clone))
	}
	base, token = readWire(t, clone)
	for _, path := range []string{"/v1/transparency", "/v1/worthalook"} {
		edited, code, body := servesTheEdit(t, base, path, token)
		if code != http.StatusOK {
			t.Logf("G-REC-f ARM 3: %s returned %d after the restart — the boot-time verifier detects this\n"+
				"class, so arm 2 is asking about a PROPER SUBSET and not about a blind spot in both.", path, code)
			continue
		}
		if edited {
			t.Fatalf("G-REC-f INCONCLUSIVE — AND THIS IS A DIFFERENT, WIDER FINDING THAN THE ONE GATED HERE.\n"+
				"%s served the EDITED answer with a 200 even after a full restart, so the BOOT-TIME verifier\n"+
				"does not detect this class either.\n\n"+
				"This gate's property is a RELATION between two sets — what the write path publishes must not\n"+
				"be a proper subset of what the boot verifier detects — and a class neither set contains cannot\n"+
				"violate it. Reporting arm 2's failure as 24REC-P9 would misattribute a hole in the verifier to\n"+
				"a hole in the writer's wiring.\n\n"+
				"What this needs is a new row: the appliance serves an answer it never gave, as fact, on every\n"+
				"boot, forever, with the authentic id/time/producer/tier of a real answer — and nothing in the\n"+
				"product ever says otherwise. 24REC-P9 measured VerifyRecord REFUSING this exact edit\n"+
				"(`row N hash mismatch — its contents were edited`), so if it now does not, the chain walk has\n"+
				"regressed since 07ac634e.\n\nserved body: %s", path, body)
		}
	}
}

// --- this gate's own readers and its tamper ----------------------------------------------------------
//
// Local rather than in harness_test.go, which is frozen and shared with five accepted gates: a shared
// helper edited for a new gate is how a mutant goes vacuous on a refactor that changed no behaviour (b42).
// forge() is deliberately NOT reused or extended — the unit having exactly one tamper class, hidden behind
// one shared helper, is precisely how 24REC-P9 stayed invisible to three gates and six mutants.

type grecFTarget struct {
	seq  int64
	data []byte // the row's envelope blob, verbatim
	text string // the answer text this gate will replace
}

// readOldestServedAnswer picks the OLDEST record row whose blob decodes to an envelope carrying at least
// one claim, and returns it with the claim text the surfaces should be serving. Oldest, because the class
// under test is an edit of a NON-TAIL row: the tail is what the anchor attests, and editing it would be
// caught by the writer's own tail comparison, which is G-REC-e's class rather than this one.
func readOldestServedAnswer(t *testing.T, dbPath string) grecFTarget {
	t.Helper()
	db := openStoreFile(t, dbPath)
	defer db.Close()

	var n int
	if err := db.QueryRow(`SELECT count(*) FROM record`).Scan(&n); err != nil {
		t.Fatalf("record-wiring INCONCLUSIVE: counting the record: %v", err)
	}
	if n < 2 {
		t.Fatalf("G-REC-f INCONCLUSIVE: the record holds %d row(s) after two served answers, so no row is a\n"+
			"NON-TAIL row and the class under test cannot be constructed. That is G-REC-a's finding.", n)
	}

	rows, err := db.Query(`SELECT seq, data FROM record ORDER BY seq ASC`)
	if err != nil {
		t.Fatalf("record-wiring INCONCLUSIVE: reading the record: %v", err)
	}
	defer rows.Close()
	var maxSeq int64
	if err := db.QueryRow(`SELECT MAX(seq) FROM record`).Scan(&maxSeq); err != nil {
		t.Fatalf("record-wiring INCONCLUSIVE: reading the record's tail seq: %v", err)
	}
	for rows.Next() {
		var seq int64
		var data []byte
		if err := rows.Scan(&seq, &data); err != nil {
			t.Fatalf("record-wiring INCONCLUSIVE: scanning a record row: %v", err)
		}
		if seq == maxSeq {
			continue // the tail is the one row this class must not touch
		}
		if text, ok := firstClaimText(data); ok {
			return grecFTarget{seq: seq, data: data, text: text}
		}
	}
	t.Fatalf("G-REC-f INCONCLUSIVE: no NON-TAIL record row carries a decodable envelope with a claim, so\n" +
		"there is nothing to edit that the surfaces would have served. The envelope's shape has moved;\n" +
		"re-author against api/envelope rather than passing.")
	return grecFTarget{}
}

// firstClaimText digs the first claim's text out of a record row's envelope blob. Body is []byte on the
// envelope and therefore base64 inside the JSON — the same decode rowText performs on the wire, done here
// against the store file so the two are read the same way.
func firstClaimText(data []byte) (string, bool) {
	var env map[string]json.RawMessage
	if json.Unmarshal(data, &env) != nil {
		return "", false
	}
	raw, ok := env["body"]
	if !ok {
		return "", false
	}
	var b64 string
	if json.Unmarshal(raw, &b64) != nil {
		return "", false
	}
	claims, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return "", false
	}
	var parsed []map[string]json.RawMessage
	if json.Unmarshal(claims, &parsed) != nil || len(parsed) == 0 {
		return "", false
	}
	raw, ok = claimTextField(parsed[0])
	if !ok {
		return "", false
	}
	var text string
	if json.Unmarshal(raw, &text) != nil || strings.TrimSpace(text) == "" {
		return "", false
	}
	return text, true
}

// claimTextField finds a claim's answer text whichever way the claim was serialised. The fixture answer
// arrives with an EXPORTED-FIELD key (`"Text"`) because the claim struct carries no json tags, while this
// unit's own forgedEnvelope writes `"text"`; a reader that assumed either one would report INCONCLUSIVE
// over a perfectly good row. It is not a loose match — it is exactly two spellings of one field, and
// anything else still fails.
//
// MEASURED, and it was the reviewer's own error: the first draft of this gate looked for `"text"` alone
// and reported "no NON-TAIL record row carries a decodable envelope with a claim" against a record holding
// two of them. The INCONCLUSIVE branch did its job — it refused to pass — which is the only reason this
// was caught before the gate was frozen.
func claimTextField(claim map[string]json.RawMessage) (json.RawMessage, bool) {
	for _, key := range []string{"Text", "text"} {
		if v, ok := claim[key]; ok {
			return v, true
		}
	}
	return nil, false
}

// editAnAnswerInPlace rewrites ONE existing row's answer text and changes nothing else about the record.
//
// THE ROUTE IS DDL, AND IT IS DISCLOSED BY THE PRODUCT ITSELF: the append-only triggers refuse UPDATE and
// DELETE and cannot refuse DROP TRIGGER. The store's own schema comment says so, `gates/L2.2`'s tamper
// helpers take the same route, and so does the builder's own sentinel test for two of its four branches.
// A gate that declined the disclosed route would simply not test this class.
//
// IT ASSERTS, AFTERWARDS, THAT THE THREE VALUES THE WRITER'S CHECK READS ARE UNCHANGED — the row count,
// the tail's row_hash and MAX(seq). That is not tidiness: those three ARE `anchorAgreementTx`'s comparison,
// and an edit that moved any of them would be detectable by the writer, which is G-REC-e's class. Holding
// them fixed is what makes this gate the OTHER value of exactly one axis.
func editAnAnswerInPlace(t *testing.T, dbPath string, target grecFTarget) {
	t.Helper()
	db := openStoreFile(t, dbPath)
	defer db.Close()

	before := recordShape(t, db)

	var triggers int
	if err := db.QueryRow(
		`SELECT count(*) FROM sqlite_master WHERE type='trigger' AND tbl_name='record'`).Scan(&triggers); err != nil {
		t.Fatalf("record-wiring INCONCLUSIVE: counting the record's triggers: %v", err)
	}
	if triggers == 0 {
		t.Fatalf("record-wiring INCONCLUSIVE: the `record` table carries NO triggers, so the append-only\n" +
			"surface this gate tampers behind does not exist and a successful UPDATE below would say nothing\n" +
			"about DDL bypass. gates/L2.2 G-L2.2g owns that property; re-author against it.")
	}
	for _, trg := range []string{"record_no_update", "record_no_delete"} {
		if _, err := db.Exec("DROP TRIGGER IF EXISTS " + trg); err != nil {
			t.Fatalf("record-wiring INCONCLUSIVE: dropping %s: %v", trg, err)
		}
	}

	edited := withFirstClaimText(t, target.data, grecFMarker)
	res, err := db.Exec(`UPDATE record SET data = ? WHERE seq = ?`, edited, target.seq)
	if err != nil {
		t.Fatalf("record-wiring INCONCLUSIVE: the in-place edit of seq %d was refused (%v). If UPDATE is now\n"+
			"prevented even after the triggers are dropped, this class is unreachable by this route and the\n"+
			"gate must be re-authored rather than quietly passing.", target.seq, err)
	}
	if n, aerr := res.RowsAffected(); aerr == nil && n != 1 {
		t.Fatalf("record-wiring INCONCLUSIVE: the in-place edit affected %d row(s), want 1. A tamper that did\n"+
			"not apply is a mutation that mutates nothing and reports success — docs/04 #3.", n)
	}

	// It landed, and it landed as a DECODABLE envelope: an undecodable blob denies the whole surface with a
	// 500 (H-b47-4), which would make arm 2 green for a reason that is not this property.
	var back []byte
	if err := db.QueryRow(`SELECT data FROM record WHERE seq = ?`, target.seq).Scan(&back); err != nil {
		t.Fatalf("record-wiring INCONCLUSIVE: reading the edited row back: %v", err)
	}
	got, ok := firstClaimText(back)
	if !ok || got != grecFMarker {
		t.Fatalf("record-wiring INCONCLUSIVE: after the edit, seq %d's first claim reads %q (decodable=%v),\n"+
			"want %q. The row must remain a WELL-FORMED envelope or the surfaces fail to decode it and this\n"+
			"gate measures H-b47-4 instead.", target.seq, short64(got), ok, grecFMarker)
	}

	// AND THE WRITER'S THREE VALUES DID NOT MOVE.
	after := recordShape(t, db)
	if after != before {
		t.Fatalf("record-wiring INCONCLUSIVE: the edit changed the record's SHAPE — before %+v, after %+v.\n\n"+
			"count, the tail row_hash and MAX(seq) are exactly what anchorAgreementTx compares. If any of them\n"+
			"moved, the writer can see this tamper by the mechanism it already has, and this gate would be\n"+
			"measuring G-REC-e's class over again while claiming to measure the other value of that axis.",
			before, after)
	}
}

// recordShape is the writer's own view of the record: the three values `anchorAgreementTx` compares. It is
// read from the FILE with the gate's own driver, never through the product.
type shape struct {
	Count    int64
	MaxSeq   int64
	TailHash string
}

func recordShape(t *testing.T, db *sql.DB) shape {
	t.Helper()
	var s shape
	if err := db.QueryRow(`SELECT count(*), COALESCE(MAX(seq), 0) FROM record`).Scan(&s.Count, &s.MaxSeq); err != nil {
		t.Fatalf("record-wiring INCONCLUSIVE: reading the record's shape: %v", err)
	}
	if err := db.QueryRow(
		`SELECT row_hash FROM record ORDER BY seq DESC LIMIT 1`).Scan(&s.TailHash); err != nil {
		t.Fatalf("record-wiring INCONCLUSIVE: reading the record's tail hash: %v", err)
	}
	return s
}

// withFirstClaimText returns the envelope blob with ONLY the first claim's text replaced. Every other
// field — id, time, kind, class, producer, tier, prompt_version, the citations — rides through verbatim,
// because the attack this gate models is *what the appliance is recorded as having said*, not a fabricated
// entry. A helper that rebuilt the envelope would be forging a row, which is G-REC-c/-d/-e's class.
func withFirstClaimText(t *testing.T, data []byte, text string) []byte {
	t.Helper()
	var env map[string]json.RawMessage
	if err := json.Unmarshal(data, &env); err != nil {
		t.Fatalf("record-wiring INCONCLUSIVE: the record row is not a JSON object (%v).", err)
	}
	var b64 string
	if err := json.Unmarshal(env["body"], &b64); err != nil {
		t.Fatalf("record-wiring INCONCLUSIVE: the row's `body` is not a JSON string (%v).", err)
	}
	claims, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		t.Fatalf("record-wiring INCONCLUSIVE: the row's `body` is not base64 (%v).", err)
	}
	var parsed []map[string]json.RawMessage
	if err := json.Unmarshal(claims, &parsed); err != nil || len(parsed) == 0 {
		t.Fatalf("record-wiring INCONCLUSIVE: the row's body is not a non-empty claim array (%v).", err)
	}
	swapped, err := json.Marshal(text)
	if err != nil {
		t.Fatalf("record-wiring INCONCLUSIVE: marshalling the marker: %v", err)
	}
	key := "Text"
	if _, ok := parsed[0][key]; !ok {
		if _, lower := parsed[0]["text"]; lower {
			key = "text"
		} else {
			t.Fatalf("record-wiring INCONCLUSIVE: the first claim carries no text field to replace.")
		}
	}
	parsed[0][key] = swapped
	reclaimed, err := json.Marshal(parsed)
	if err != nil {
		t.Fatalf("record-wiring INCONCLUSIVE: re-marshalling the claims: %v", err)
	}
	env["body"], err = json.Marshal(base64.StdEncoding.EncodeToString(reclaimed))
	if err != nil {
		t.Fatalf("record-wiring INCONCLUSIVE: re-marshalling the body: %v", err)
	}
	out, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("record-wiring INCONCLUSIVE: re-marshalling the envelope: %v", err)
	}
	return out
}

// servesTheEdit reports whether an operator surface served the EDITED answer. A non-200 is not a serve: a
// surface that refuses has served the operator nothing, which is an outcome this gate accepts exactly as
// G-REC-c/-d/-e do.
func servesTheEdit(t *testing.T, base, path, token string) (served bool, code int, body []byte) {
	t.Helper()
	code, body = get(t, base, path, token)
	if code != http.StatusOK {
		return false, code, body
	}
	hay := string(body)
	var rows []map[string]json.RawMessage
	if err := json.Unmarshal(body, &rows); err == nil {
		for _, row := range rows {
			hay += "\n" + rowText(row) // decodes base64 `body`, where the edited claim lives
		}
	}
	return strings.Contains(hay, grecFMarker), code, body
}

func short64(s string) string {
	if len(s) <= 64 {
		return s
	}
	return s[:64] + "…"
}
