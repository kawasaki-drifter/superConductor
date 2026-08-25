package main

import (
	"os"
	"testing"
	"time"
)

// TestVerifyPDFExtractionPayload_RealPayload is a manual, developer-machine-only measurement, not a unit
// test: it verifies the ACTUAL provisioned Docling payload built by scripts/build-docling-payload.sh
// against the ACTUAL manifest scripts/provision-docling.sh produced, timing the walk over ~34,500 real
// files (24INGEST-P6 Step 2 acceptance: report real figures, not extrapolation). Skips when the payload
// or its pin are absent, so it never fails CI or another developer's box.
func TestVerifyPDFExtractionPayload_RealPayload(t *testing.T) {
	root := os.Getenv("SC_DOCLING_TEST_ROOT")
	digest := os.Getenv("SC_DOCLING_TEST_MANIFEST_SHA256")
	if root == "" || digest == "" {
		t.Skip("SC_DOCLING_TEST_ROOT/SC_DOCLING_TEST_MANIFEST_SHA256 not set — this is a manual measurement, not a CI test")
	}
	t0 := time.Now()
	if err := verifyPDFExtractionPayload(root, digest); err != nil {
		t.Fatalf("real payload failed verification: %v", err)
	}
	t.Logf("verified real payload at %s in %s", root, time.Since(t0))
}
