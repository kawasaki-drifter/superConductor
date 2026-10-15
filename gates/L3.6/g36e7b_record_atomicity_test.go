//go:build gate

// Gate G-L36-e7b — E7's own text strengthened: "the export is a recorded event in the append-only
// record... the record is what the audit reads" (CONTRACT.md §2/§4) is a claim about the FILESYSTEM
// STATE an Export call leaves behind, not only about what Export returns. g36e7_record_test.go's own
// TestG36E7_ARecordFailureIsNotReportedAsSuccess already proves the CALLER is told the truth (the error
// wraps record's cause) — this file proves the stronger thing docs/design actually promises: that an
// artifact cannot exist on dest with zero corresponding record entry.
//
// Authored at ACCEPTANCE time, after gates/L3.6 was already DONE (REVIEW-EXP-r6/REPORT-EXP-b5) — the
// legitimate exception docs/03-METHOD.md §4 names: "adding a gate at acceptance is legitimate only when
// the acceptance itself exposed a hole in the protocol." It did: 24EXP-P3 (prover pass 2,
// AUDIT-FINDINGS-2026-10-12-EXP-L3.6.md) measured, against the real committed services/export package,
// that a record() failure — including the ordinary case where the destination write already succeeded
// cleanly and only the append-only log is busy/full/locked — leaves the complete classified PDF and its
// signed sidecar sitting on disk with no record entry anywhere. No existing g36e7 test or mutant
// targets this because none asserts filesystem state; this file does, and nothing else in this file's
// own CONTRACT changes (§2's signatures are unchanged — the fix is in Shell.Export's sequencing, not in
// any new signature).
//
// RED at HEAD by construction (export.go:154-170 writes before it records, and performs no rollback on
// any later failure) — this is the hole being gated, not a mutation of working code. The builder's own
// mutant pass is owed once a fix exists (recorded in CONTRACT.md §8's change log for this amendment).
package l36

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"superconductor/api/envelope"
	"superconductor/core/auth"
	"superconductor/services/classification"
	"superconductor/services/export"
)

// g36E7bArtifactPaths returns the two paths writeArtifact names for envelopeID under dir (CONTRACT.md
// §2's Artifact has no Markdown in either scenario below, so only PDF/sidecar are checked — Markdown is
// optional and absent here).
func g36E7bArtifactPaths(dir, envelopeID string) (pdf, sidecar string) {
	return filepath.Join(dir, envelopeID+".pdf"), filepath.Join(dir, envelopeID+".sidecar.json")
}

// TestG36E7b_ARecordFailureLeavesNoArtifactOnDisk — the common case, no destination malfunction at all:
// a healthy destination, a renderer that succeeds, and ONLY record() fails (an ordinary append-only-log
// error, unrelated to the destination). The complete, signed artifact must not remain reachable on
// local/removable media once Export has told the caller the call failed — otherwise "the record is what
// the audit reads" is false of this exact, ordinary failure.
func TestG36E7b_ARecordFailureLeavesNoArtifactOnDisk(t *testing.T) {
	pub, priv := l36Keypair(t)
	env := l36Envelope(t, "env-e7b-a", l36MixedClaims())
	dir := t.TempDir()
	dest, err := export.NewLocalDestination(dir)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	pdfBytes := []byte("pdf-bytes-for-e7b-a")
	sidecarBytes := []byte("sidecar-bytes-for-e7b-a")
	render := func(e envelope.Envelope, banner classification.Mark) (export.Artifact, error) {
		return export.Artifact{PDF: pdfBytes, Sidecar: sidecarBytes}, nil
	}
	boom := errors.New("record: append-only log backend busy")
	var recordRan bool
	record := func(operatorID, envelopeID string, pdfHash, sidecarHash [32]byte, d export.Destination) error {
		recordRan = true
		return boom
	}
	s := export.NewShell(pub, render, record)
	grant, sig := l36GrantSig(priv, auth.Export, []byte(env.ID))

	_, err = s.Export(env, classification.Mark("SECRET"), dest, export.Confirm{Held: true, Grant: grant, Sig: sig})
	if !recordRan {
		t.Fatal("G-L36-e7b SETUP: record never ran, so this gate is not observing a failing record.")
	}
	if err == nil {
		t.Fatal("G-L36-e7b SETUP: Export must report this call as failed (covered by g36e7's own gate).")
	}

	pdfPath, sidecarPath := g36E7bArtifactPaths(dir, env.ID)
	if _, statErr := os.Stat(pdfPath); statErr == nil {
		t.Fatalf("G-L36-e7b FAILED: record failed, and the rendered PDF is still sitting on disk at %q with "+
			"NO append-only record entry for it — the exact artifact an operator could carry out of the "+
			"facility unaccounted.", pdfPath)
	}
	if _, statErr := os.Stat(sidecarPath); statErr == nil {
		t.Fatalf("G-L36-e7b FAILED: record failed, and the signed sidecar is still sitting on disk at %q with "+
			"NO append-only record entry for it.", sidecarPath)
	}
}

// TestG36E7b_APartialWriteFailureLeavesNoArtifactOnDisk — the PDF write succeeds, the sidecar write
// fails (a near-full destination volume: a smaller second file does not fit after a larger first one
// did). record() never runs (correct — it must not fabricate hashes for an incomplete artifact) but the
// PDF half must not be left behind either: a lone, unrecorded PDF on the destination is exactly the
// unaccounted-artifact failure this unit exists to prevent, one step earlier than the record-failure case
// above.
func TestG36E7b_APartialWriteFailureLeavesNoArtifactOnDisk(t *testing.T) {
	pub, priv := l36Keypair(t)
	env := l36Envelope(t, "env-e7b-b", l36MixedClaims())
	dir := t.TempDir()
	dest, err := export.NewLocalDestination(dir)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	// Force the sidecar write to fail: create a DIRECTORY at the exact path writeArtifact will try to
	// os.WriteFile the sidecar bytes to, so the write collides with "is a directory" — deterministic,
	// not a flaky disk-space simulation, same device-shape the prover's own probe used.
	_, sidecarPath := g36E7bArtifactPaths(dir, env.ID)
	if mkErr := os.Mkdir(sidecarPath, 0o755); mkErr != nil {
		t.Fatalf("setup: %v", mkErr)
	}

	render := func(e envelope.Envelope, banner classification.Mark) (export.Artifact, error) {
		return export.Artifact{PDF: []byte("pdf-bytes-for-e7b-b"), Sidecar: []byte("sidecar-bytes-for-e7b-b")}, nil
	}
	var recordCalls int
	record := func(operatorID, envelopeID string, pdfHash, sidecarHash [32]byte, d export.Destination) error {
		recordCalls++
		return nil
	}
	s := export.NewShell(pub, render, record)
	grant, sig := l36GrantSig(priv, auth.Export, []byte(env.ID))

	_, err = s.Export(env, classification.Mark("SECRET"), dest, export.Confirm{Held: true, Grant: grant, Sig: sig})
	if err == nil {
		t.Fatal("G-L36-e7b SETUP: a colliding sidecar path should have made the write fail.")
	}
	if recordCalls != 0 {
		t.Fatalf("G-L36-e7b FAILED: record ran %d times for a write that never completed — a record entry "+
			"would describe an artifact that was never fully written.", recordCalls)
	}

	pdfPath, _ := g36E7bArtifactPaths(dir, env.ID)
	if _, statErr := os.Stat(pdfPath); statErr == nil {
		t.Fatalf("G-L36-e7b FAILED: the sidecar write failed, and the PDF half is still sitting on disk at %q "+
			"with no record entry — an incomplete, unaccounted artifact left behind by a failed write.", pdfPath)
	}
}
