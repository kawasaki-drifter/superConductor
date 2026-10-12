//go:build gate

// Gate G-L36-e7 — E7: "the export is a recorded event in the append-only record: operator, envelope id,
// artifact hashes, destination, timestamp... one record entry per artifact; the record is what the audit
// reads." (docs/design/L2.7-L3.6-classification-export.md; gates/L3.6/CONTRACT.md §2/§4.)
//
// RecordFunc's "artifact hashes" are two: Artifact has no separate PDF hash field (CONTRACT.md §2 only
// names SidecarHash), so Shell must derive pdfHash itself from the PDF bytes the renderer actually
// returned — never trust a renderer to self-report it — while sidecarHash is the renderer's own
// Artifact.SidecarHash (CONTRACT.md §2: "computed from Sidecar", E6's own property, checked independently
// in g36e3469_renderfunc_contract_test.go). This gate checks Shell's PLUMBING is faithful to whatever the
// renderer actually returned, not E6's correctness.
//
// Imports `superconductor/services/export`, which does not exist yet — RED by non-compilation, the
// correct starting state (gates/README.md).
package l36

import (
	"crypto/sha256"
	"errors"
	"testing"

	"superconductor/api/envelope"
	"superconductor/core/auth"
	"superconductor/services/classification"
	"superconductor/services/export"
)

// TestG36E7_RecordRunsExactlyOnceWithTheArtifactsOwnHashes — a successful Export must call record
// exactly once, with pdfHash/sidecarHash DERIVED FROM THE BYTES ACTUALLY RETURNED by this call's
// renderer (not a hard-coded or memoised value from some other call), and the envelope id it was asked
// to export.
func TestG36E7_RecordRunsExactlyOnceWithTheArtifactsOwnHashes(t *testing.T) {
	pub, priv := l36Keypair(t)
	env := l36Envelope(t, "env-e7-a", l36MixedClaims())
	dest, err := export.NewLocalDestination(t.TempDir())
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	pdfBytes := []byte("pdf-bytes-for-e7")
	sidecarBytes := []byte("sidecar-bytes-for-e7")
	sidecarHash := sha256.Sum256(sidecarBytes)
	render := func(e envelope.Envelope, banner classification.Mark) (export.Artifact, error) {
		return export.Artifact{PDF: pdfBytes, Sidecar: sidecarBytes, SidecarHash: sidecarHash}, nil
	}

	var recordCalls int
	var gotOperatorID, gotEnvelopeID string
	var gotPDFHash, gotSidecarHash [32]byte
	record := func(operatorID, envelopeID string, pdfHash, sidecarHash [32]byte, d export.Destination) error {
		recordCalls++
		gotOperatorID, gotEnvelopeID = operatorID, envelopeID
		gotPDFHash, gotSidecarHash = pdfHash, sidecarHash
		return nil
	}

	s := export.NewShell(pub, render, record)
	grant, sig := l36GrantSig(priv, auth.Export, []byte(env.ID))
	confirm := export.Confirm{Held: true, Grant: grant, Sig: sig}

	if _, err := s.Export(env, classification.Mark("SECRET"), dest, confirm); err != nil {
		t.Fatalf("setup: authorised Export was refused: %v", err)
	}
	if recordCalls != 1 {
		t.Fatalf("G-L36-e7 FAILED: record ran %d times for one artifact, want exactly 1 (one event per artifact).", recordCalls)
	}
	if gotOperatorID == "" {
		t.Fatal("G-L36-e7 FAILED: record received an EMPTY operator identity — the audit record cannot say who exported.")
	}
	if gotEnvelopeID != env.ID {
		t.Fatalf("G-L36-e7 FAILED: record received envelopeID %q, want %q.", gotEnvelopeID, env.ID)
	}
	if gotPDFHash != sha256.Sum256(pdfBytes) {
		t.Fatalf("G-L36-e7 FAILED: record's pdfHash does not match sha256 of the PDF bytes this call's renderer "+
			"actually returned — the record can be forged or stale (got %x).", gotPDFHash)
	}
	if gotSidecarHash != sidecarHash {
		t.Fatalf("G-L36-e7 FAILED: record's sidecarHash %x does not match the artifact's own SidecarHash %x.",
			gotSidecarHash, sidecarHash)
	}
}

// TestG36E7_RecordDoesNotRunOnRefusal — paired with G-L36-e1: an unauthorised export must leave NO
// record entry, not just return an error (docs/04 #14 — a silent effect behind a refused call).
func TestG36E7_RecordDoesNotRunOnRefusal(t *testing.T) {
	pub, _ := l36Keypair(t)
	env := l36Envelope(t, "env-e7-b", l36MixedClaims())
	dest, err := export.NewLocalDestination(t.TempDir())
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	render := func(e envelope.Envelope, banner classification.Mark) (export.Artifact, error) {
		return export.Artifact{}, nil
	}
	var recordCalls int
	record := func(operatorID, envelopeID string, pdfHash, sidecarHash [32]byte, d export.Destination) error {
		recordCalls++
		return nil
	}
	s := export.NewShell(pub, render, record)

	// No hold, no grant at all.
	if _, err := s.Export(env, classification.Mark("SECRET"), dest, export.Confirm{}); err == nil {
		t.Fatal("setup: an empty Confirm should have been refused.")
	}
	if recordCalls != 0 {
		t.Fatalf("G-L36-e7 FAILED: record ran %d times on a refused export — an unauthorised attempt left an audit trail entry as if it succeeded.", recordCalls)
	}
}

// TestG36E7_ARecordFailureIsNotReportedAsSuccess — same shape as gates/operator's G-OP-e (24ZERO-P2): a
// write that happened (render ran, bytes exist) but whose append-only record FAILED must not be reported
// as a successful export — the operator would believe an unaudited artifact is on the record.
func TestG36E7_ARecordFailureIsNotReportedAsSuccess(t *testing.T) {
	pub, priv := l36Keypair(t)
	env := l36Envelope(t, "env-e7-c", l36MixedClaims())
	dest, err := export.NewLocalDestination(t.TempDir())
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	boom := errors.New("record: append-only log is full")
	render := func(e envelope.Envelope, banner classification.Mark) (export.Artifact, error) {
		return export.Artifact{PDF: []byte("p"), Sidecar: []byte("s"), SidecarHash: sha256.Sum256([]byte("s"))}, nil
	}
	var recordRan bool
	record := func(operatorID, envelopeID string, pdfHash, sidecarHash [32]byte, d export.Destination) error {
		recordRan = true
		return boom
	}
	s := export.NewShell(pub, render, record)
	grant, sig := l36GrantSig(priv, auth.Export, []byte(env.ID))

	_, err = s.Export(env, classification.Mark("SECRET"), dest, export.Confirm{Held: true, Grant: grant, Sig: sig})
	if !recordRan {
		t.Fatal("G-L36-e7 SETUP: record never ran, so this gate is not observing a failing record.")
	}
	if err == nil {
		t.Fatal("G-L36-e7 FAILED: record failed and Export still returned success — an unaudited artifact " +
			"would be indistinguishable from a recorded one.")
	}
	if !errors.Is(err, boom) {
		t.Fatalf("G-L36-e7 FAILED: Export's error (%v) does not wrap the record's own cause (%v) — an operator "+
			"cannot tell a full log from any other failure.", err, boom)
	}
}
