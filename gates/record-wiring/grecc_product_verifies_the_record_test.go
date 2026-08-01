//go:build gate

// Gate G-REC-c — THE PRODUCT VERIFIES THE RECORD IT SERVES.
//
// OPEN-FINDINGS 24REC-P5 (HIGH), fix property 2. gates/record-wiring/CONTRACT.md §3.
//
// THE DEFECT. `services/knowledge/store.go`'s schema says, and four rounds of work paid for,
// *"raw DML (UPDATE/DELETE) is refused; raw DDL is DETECTED by VerifyRecord — the hash chain (middle edits)
// + the out-of-table anchor (wipe/tail-truncation) … not prevented."* **DETECTED is a claim about the
// appliance.** `VerifyRecord` had no production caller: absent from both shipped binaries, renaming it left
// the production build at EXIT=0, and every reference tree-wide was under gates/ or in prose.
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
// WHAT CATCHES THE FORGERY — CORRECTED AT ACCEPTANCE, AND THE CORRECTION IS LOAD-BEARING (24REC-P6 fix
// property 3). This gate's first draft said *"the chain is exactly what is supposed to catch it: a row whose
// prev_hash chains to nothing."* THAT IS WRONG, and reasoning from it is how the real exposure went
// unnoticed for a round. `chainRow` (record_chain.go:40) is an UNKEYED SHA-256 over public columns, so a
// forger computes a valid prev_hash and a valid row_hash with no product secret and no key — the chain walk
// sees nothing. The out-of-table ANCHOR's `count` is the SOLE custodian of this property, measured by the
// prover on both keyed and unkeyed stores. That matters far beyond a comment: the anchor is exactly what
// `Store.Append` re-issues, which is 24REC-P6 — and G-REC-d is the arm that asks about it.
//
// AMENDED AT ACCEPTANCE — the record is NON-EMPTY when it is forged (H-b45-4, the builder's finding about
// this gate, and he is right). The first draft drove no verb before tampering, so the forged row's prev_hash
// (64 zeros) could not equal the tail (`genesisPrevHash` is the EMPTY string) and the detection was always
// *chain break at seq 1*: it would have been GREEN against a verifier that checked nothing but whether row 1
// chains to genesis. It now drives two verbs first and chains the forgery onto the tail the PRODUCT wrote.
//
// AND THE UNTAMPERED RESTART IS NOW AN ASSERTION, NOT A LIVENESS CHECK (H-b45-5). Between the drive and the
// tamper the appliance is stopped and started once, and the rows it wrote must still be served. That is the
// producer→consumer seam of this very unit — Append's anchor read back by VerifyRecord on a later boot —
// and nothing in the unit observed it. A writer and a verifier that disagreed would brick every USED
// appliance on its second boot, refusing all five record-backed surfaces, with all three gates green.
//
// RED at authoring time, measured by the reviewer at 93db1454 against the real binary: a forged row inserted
// by raw SQL while the appliance was stopped was served verbatim on the next boot —
// `/v1/transparency` 200 `[{"id":"24REC-forgery-2","kind":"answer","class":"unclassified",…}]` and
// `/v1/worthalook` `[{"id":"24REC-forgery-2",…,"why":"unclassified answer record, 11h45m0s old"}]`.
package recordwiring

import (
	"net/http"
	"path/filepath"
	"strings"
	"testing"
)

// The operations driven before the tamper. Deliberately this gate's OWN constants rather than G-REC-a's:
// two frozen gates sharing a fixture value means re-authoring one silently re-authors the other.
const (
	grecCQuestion = `{"question":"what did the convoy do at the second bridge"}`
	grecCReport   = `{"request":"summarise the current state"}`
	grecCDriven   = 2
)

func TestGRECc_ProductVerifiesTheRecordItServes(t *testing.T) {
	clone, base, token := bootFixtureBinary(t)

	// --- Half 1, the CONTROL: the product writes rows, and an untampered stop/start serves them back. ---
	//
	// Without this, a red below could mean "the relaunch is broken" and would be read as a finding. The
	// control is what makes the tampered arm mean the tamper. Since H-b45-5 it also carries a property of
	// its own: the anchor Append wrote is the anchor VerifyRecord reads on the NEXT boot.
	terminalResult(t, postSSE(t, base, "/v1/ask", token, grecCQuestion), "/v1/ask")
	terminalResult(t, postSSE(t, base, "/v1/report", token, grecCReport), "/v1/report")

	if code, body := get(t, base, "/v1/transparency", token); code != http.StatusOK {
		t.Fatalf("G-REC-c INCONCLUSIVE: /v1/transparency returned %d on the FIRST boot, before any tampering.\n"+
			"body: %s", code, body)
	}
	wrote := getRows(t, base, "/v1/transparency", token)
	if len(wrote) < grecCDriven {
		t.Fatalf("G-REC-c INCONCLUSIVE: %d served operations left only %d row(s) in the record, so there is no\n"+
			"product-written tail to chain a forgery onto and nothing for the restart below to read back.\n"+
			"That is G-REC-a's finding, not this gate's — it is reported here as a broken premise.",
			grecCDriven, len(wrote))
	}

	killDaemon(t, clone)
	if !relaunch(t, clone) {
		t.Fatalf("G-REC-c INCONCLUSIVE: the product did not publish a wire after an UNTAMPERED restart against\n"+
			"the same run dir, so the harness cannot distinguish a fail-closed refusal from its own breakage.\n"+
			"scd log:\n%s", relaunchLog(t, clone))
	}
	base, token = readWire(t, clone)

	// H-b45-5, the writer→verifier seam. A 200 here IS the assertion: recordBacked refuses this surface
	// while the record does not attest, so serving means the verifier accepted, on THIS boot, the anchor
	// that the PRODUCT'S OWN WRITER committed on the previous one. The row count is asserted with it so
	// that "attests" cannot be satisfied by an empty record — a wipe between the boots would otherwise
	// read as a clean attestation.
	if code, body := get(t, base, "/v1/transparency", token); code != http.StatusOK {
		t.Fatalf("G-REC-c FAILED (the writer and the verifier disagree): /v1/transparency returned %d after an\n"+
			"UNTAMPERED restart over a record THIS PRODUCT wrote %d row(s) into.\n\n"+
			"Nothing was tampered. The appliance appended its own answers, stopped, started, read its own\n"+
			"anchor back and refused it. That bricks every USED appliance on its second boot — all five\n"+
			"record-backed surfaces 503, the operator told their audit trail does not verify, on a box with no\n"+
			"terminal (docs/00 §5) — and it is invisible to a gate that never restarts (H-b45-5).\n\nbody: %s",
			code, len(wrote), body)
	}
	if back := getRows(t, base, "/v1/transparency", token); len(back) != len(wrote) {
		t.Fatalf("G-REC-c FAILED: the record served %d row(s) before an UNTAMPERED restart and %d after it.\n"+
			"The rows the product wrote did not survive its own stop/start, so what the appliance has done is\n"+
			"not what it says it has done — and the surface still answered 200, which is the worse half.",
			len(wrote), len(back))
	}

	// --- Half 2: forge an audit entry with the appliance stopped. ------------------------------------
	//
	// COMPETENTLY CHAINED onto the tail the product itself wrote (H-b45-4). The chain walk cannot see this
	// row; the anchor's count can, and the forge helper refuses to run against an empty record so that this
	// stays true.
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
		forged, code, body := servesForgery(t, base, path, token)
		if code != http.StatusOK {
			// A read that refuses is the per-read fork. Legitimate; nothing forged reached the operator.
			t.Logf("G-REC-c: %s returned %d over a forged record — the read REFUSED, which is one of the four\n"+
				"paths 24REC-P5 leaves open.\nbody: %s", path, code, body)
			continue
		}
		if forged {
			t.Fatalf("G-REC-c FAILED: %s SERVED the forged audit entry with a 200.\n\n"+
				"A row was written into `record` by raw SQL while the appliance was stopped, chained onto the\n"+
				"tail the product itself wrote, with a valid prev_hash and a valid row_hash — no key, no\n"+
				"product call, no DDL. Only the out-of-table anchor's count can expose it. On the next boot\n"+
				"the appliance served it to the operator as fact.\n\n"+
				"This is the exact threat the anchor was built for across 24REC-P1/-P2/-P3 and 24WIRE-P1, and\n"+
				"the store's own schema calls it DETECTED. A detector that is never called is worth exactly\n"+
				"nothing at the moment it is not called.\n\n"+
				"Until some production path verifies and ACTS, this is correctly RED (24REC-P5).\n\n"+
				"served body: %s", path, body)
		}
	}
}
