package main

import (
	"fmt"
	"os"

	"superconductor"
)

// extractBundledIngestor materialises the appliance's embedded ingestion seam (scripts/ingest.sh + the
// ingestion/ Python package) into a fresh private directory this process owns, and returns the root under
// which scripts/ingest.sh can be found. It exists so provision resolves the ingestor from the APPLIANCE
// ITSELF (the embedded bytes) and never from the process CWD — OPEN-FINDINGS 24PROV-P6, the launchd field
// box (CWD=/) that could not find its own relatively-named provisioner.
//
// The extracted files are product code (the frozen seam), not mission data: the corpus is written to the
// staging path by the pipeline, never here, so this temp dir carries nothing mission-derived and is removed
// by cleanup on the caller's return.
func extractBundledIngestor() (root string, cleanup func(), err error) {
	dir, err := os.MkdirTemp("", "scd-ingestor-*")
	if err != nil {
		return "", func() {}, fmt.Errorf("could not create a workspace for the embedded ingestion program: %w", err)
	}
	if xerr := superconductor.ExtractIngestor(dir); xerr != nil {
		_ = os.RemoveAll(dir)
		return "", func() {}, fmt.Errorf("could not materialise the embedded ingestion program: %w", xerr)
	}
	return dir, func() { _ = os.RemoveAll(dir) }, nil
}
