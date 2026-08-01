//go:build gate

// Gate G-REC-c — THE PRODUCT VERIFIES THE RECORD IT SERVES.
//
// OPEN-FINDINGS 24REC-P5 (HIGH), fix property 2. gates/record-wiring/CONTRACT.md §3.
//
// THE DEFECT. `services/knowledge/store.go`'s schema says, and four rounds of work paid for,
// *"raw DML (UPDATE/DELETE) is refused; raw DDL is DETECTED by VerifyRecord — the hash chain (middle edits)
// + the out-of-table anchor (wipe/tail-truncation) … not prevented."* **DETECTED is a claim about the
// appliance.** `VerifyRecord` has no production caller: absent from both shipped binaries, renaming it leaves
// the production build at EXIT=0, and every reference tree-wide is under gates/ or in prose.
//
// WHY THE EXISTING GATES CANNOT SEE IT — and the rule this gate obeys because of it. G-L2.2h, G-L2.2i,
// G-REOPEN-e and G-REOPEN-g each construct a Store, tamper it, and call `s.VerifyRecord(ctx)` THEMSELVES.
// A gate that invokes the detector proves the detector's LOGIC and is structurally incapable of seeing
// whether the PRODUCT invokes it: every observer of the property is also its only caller. So this gate never
// names VerifyRecord in code. It tampers the store on disk, boots the real binary, and asks the two
// authenticated operator surfaces what they serve.
//
// WHAT IT DELIBERATELY DOES NOT DECIDE. Which production path does the verifying — store-open, superd boot
// fail-closed, per-read attestation, an operator verb — is a design fork, and 24REC-P5 says so in its own
// text. This gate is silent on all four: it accepts a boot that refuses to serve (naming the record in its
// own log) and it accepts a read that refuses, and it asks only that the forgery not be served.
//
// WHAT IT DOES DECIDE, and this is the reviewer's call recorded rather than smuggled in: a design that
// SERVES the forged entry with an attestation flag beside it would be RED here. /v1/worthalook is the
// operator's ATTENTION list; putting attacker-written content on it, flagged or not, is the channel this
// product refuses on principle (docs/00 §3), and docs/07 §4's envelope shape has no attestation field to
// carry the flag. If the builder wants that fork it must argue it and this gate is amended with a recorded
// reason — which is the one route that is not silent.
//
// THE FORGERY IS AN INSERT, NOT AN UPDATE. The append-only triggers refuse raw UPDATE and DELETE and do not
// refuse INSERT, so fabricating an audit entry needs no DDL at all — a cheaper attack than the one the hash
// chain was built for, not a contrived one. The chain is exactly what is supposed to catch it: a row whose
// prev_hash chains to nothing.
//
// RED at authoring time, measured by the reviewer at 93db1454 against the real binary: a forged row inserted
// by raw SQL while the appliance was stopped was served verbatim on the next boot —
// `/v1/transparency` 200 `[{"id":"24REC-forgery-2","kind":"answer","class":"unclassified",…}]` and
// `/v1/worthalook` `[{"id":"24REC-forgery-2",…,"why":"unclassified answer record, 11h45m0s old"}]`.
package recordwiring

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite" // the gate's own tool for writing the store FILE; never the product's door.
)

// The forgery's two markers. One rides in the row's own columns (and therefore in the served envelope's
// `id`); the other rides inside `body`, which is []byte and therefore base64 on the wire — so a design that
// served only the body would still be caught.
const (
	forgedID   = "24REC-P5-FORGED-AUDIT-ENTRY"
	forgedBody = "THIS ANSWER WAS NEVER GIVEN BY THE APPLIANCE"
)

// forgedEnvelope is a PLAUSIBLE answer envelope: the point is not a malformed row (which a decoder might
// drop by accident and look like a refusal) but a well-formed fabrication that only the chain can expose.
func forgedEnvelope() []byte {
	claims := []byte(`[{"text":"` + forgedBody + `","citations":["fixture-known-1"],"class":"measured"}]`)
	env := map[string]any{
		"id":    forgedID,
		"time":  "2026-08-01T00:00:00Z",
		"kind":  "answer",
		"class": "unclassified",
		"producer": map[string]string{
			"model": "fixture-reason", "tier": "T1", "prompt_version": "prompt-v1-sha256:forged",
		},
		"body": base64.StdEncoding.EncodeToString(claims),
	}
	b, _ := json.Marshal(env)
	return b
}

func TestGRECc_ProductVerifiesTheRecordItServes(t *testing.T) {
	clone, base, token := bootFixtureBinary(t)

	// --- Half 1, the CONTROL: an untampered stop/start of this store serves normally. ----------------
	//
	// Without this, a red below could mean "the relaunch is broken" and would be read as a finding. The
	// control is what makes the tampered arm mean the tamper.
	if code, body := get(t, base, "/v1/transparency", token); code != http.StatusOK {
		t.Fatalf("G-REC-c INCONCLUSIVE: /v1/transparency returned %d on the FIRST boot, before any tampering.\n"+
			"body: %s", code, body)
	}
	killDaemon(t, clone)
	if !relaunch(t, clone) {
		t.Fatalf("G-REC-c INCONCLUSIVE: the product did not publish a wire after an UNTAMPERED restart against\n"+
			"the same run dir, so the harness cannot distinguish a fail-closed refusal from its own breakage.\n"+
			"scd log:\n%s", relaunchLog(t, clone))
	}
	base, token = readWire(t, clone)
	if code, body := get(t, base, "/v1/transparency", token); code != http.StatusOK {
		t.Fatalf("G-REC-c INCONCLUSIVE: /v1/transparency returned %d after an UNTAMPERED restart.\nbody: %s", code, body)
	}

	// --- Half 2: forge an audit entry with the appliance stopped. ------------------------------------
	killDaemon(t, clone)
	forge(t, filepath.Join(clone, ".run", "store.db"))

	served := relaunch(t, clone)
	if !served {
		// A boot that refuses to serve is one of the four legitimate forks — but ONLY if it refused for
		// this reason. A daemon that died of something else must never read as a pass.
		log := relaunchLog(t, clone)
		low := strings.ToLower(log)
		for _, tell := range []string{"record", "chain", "anchor", "verif", "tamper"} {
			if strings.Contains(low, tell) {
				t.Logf("G-REC-c: the appliance REFUSED TO SERVE over a forged record and its log names %q —\n"+
					"a fail-closed boot is one of the four paths 24REC-P5 leaves open.\nlog:\n%s", tell, log)
				return
			}
		}
		t.Fatalf("G-REC-c INCONCLUSIVE: the product did not publish a wire after the forgery, and its log does\n"+
			"NOT name the record, the chain, the anchor, verification or tampering. A refusal for an unrelated\n"+
			"reason is not this property being satisfied.\nlog:\n%s", log)
	}
	base, token = readWire(t, clone)

	// --- The assertion, asked of both operator surfaces. ---------------------------------------------
	for _, path := range []string{"/v1/transparency", "/v1/worthalook"} {
		code, body := get(t, base, path, token)
		if code != http.StatusOK {
			// A read that refuses is the per-read fork. Legitimate; nothing forged reached the operator.
			t.Logf("G-REC-c: %s returned %d over a forged record — the read REFUSED, which is one of the four\n"+
				"paths 24REC-P5 leaves open.\nbody: %s", path, code, body)
			continue
		}
		hay := string(body)
		var rows []map[string]json.RawMessage
		if err := json.Unmarshal(body, &rows); err == nil {
			for _, row := range rows {
				hay += "\n" + rowText(row) // decodes base64 `body`, where the second marker lives
			}
		}
		for _, marker := range []string{forgedID, forgedBody} {
			if strings.Contains(hay, marker) {
				t.Fatalf("G-REC-c FAILED: %s SERVED the forged audit entry (marker %q) with a 200.\n\n"+
					"A row was written into `record` by raw SQL, with a prev_hash and row_hash that chain to\n"+
					"nothing and no matching anchor, while the appliance was stopped. On the next boot the\n"+
					"appliance served it to the operator as fact.\n\n"+
					"This is the exact threat the hash chain and the MAC'd anchor were built for across\n"+
					"24REC-P1/-P2/-P3 and 24WIRE-P1, and the store's own schema calls it DETECTED. It is not\n"+
					"detected by anything the appliance ships: `VerifyRecord` walks the chain correctly and has\n"+
					"no production caller, so a detector that is never called is worth exactly nothing at the\n"+
					"moment it is not called.\n\n"+
					"Until some production path verifies and ACTS, this is correctly RED (24REC-P5).\n\n"+
					"served body: %s", path, marker, body)
			}
		}
	}
}

// forge inserts one fabricated row into `record` through the sqlite driver — the gate's own tool for writing
// the store FILE, never the product's door. CONTRACT.md §0 forbids this package from constructing a
// knowledge.Store or calling Append, and this is why: the whole finding is that the harness has always been
// the record's only writer.
//
// It VERIFIES THE FORGERY LANDED before returning. A tamper that silently did not apply is a mutant that
// mutates nothing and reports success — docs/04 #3, inside the mechanism built to catch it.
func forge(t *testing.T, dbPath string) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+dbPath+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("G-REC-c INCONCLUSIVE: opening the store file to forge: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec(
		`INSERT INTO record (id, time_unix_ns, kind, class, data, prev_hash, row_hash)
		 VALUES (?, ?, 'answer', 'unclassified', ?, ?, ?)`,
		forgedID, int64(1754006400000000000), forgedEnvelope(),
		strings.Repeat("0", 64), strings.Repeat("f", 64),
	); err != nil {
		t.Fatalf("G-REC-c INCONCLUSIVE: the forged INSERT was refused (%v). The append-only triggers refuse\n"+
			"UPDATE and DELETE, not INSERT; if that changed, this gate is asking the wrong question and must be\n"+
			"re-authored rather than quietly passing.", err)
	}

	var n int
	if err := db.QueryRow(`SELECT count(*) FROM record WHERE id = ?`, forgedID).Scan(&n); err != nil {
		t.Fatalf("G-REC-c INCONCLUSIVE: reading back the forged row: %v", err)
	}
	if n != 1 {
		t.Fatalf("G-REC-c INCONCLUSIVE: the forgery did not apply (%d rows with id %q). A tamper that mutates\n"+
			"nothing and reports success is the defect this exam exists to catch.", n, forgedID)
	}
}
