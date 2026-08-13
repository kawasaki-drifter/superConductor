// Package superconductor is the appliance's top-level package. Its one job today is to carry — embedded in
// the binary — the Go-free ingestion seam (scripts/ingest.sh + the ingestion/ Python package), so the
// appliance OWNS its ingestion program rather than depending on files that happen to sit beside the
// executable or on the process's working directory.
//
// OPEN-FINDINGS 24PROV-P6 (HIGH), gates/provision-owns-its-ingestor. The ingestor used to be resolved by a
// RELATIVE path (filepath.Join("scripts","ingest.sh")), which resolves against the process CWD. A launchd-
// spawned field box has CWD=/ (measured, prover pass 125), so the box docs/00 §1 says provisions itself
// could not find its own provisioner — nor perform the re-provision remedy it names to an operator with no
// terminal (docs/00 §5). Embedding the seam makes it resolvable regardless of where the daemon stands or
// from what install location it runs: the program travels inside the appliance, which is what "the
// appliance owns its ingestor" means.
package superconductor

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
)

// ingestorAssets is the frozen ingestion seam, embedded verbatim from the tree that is also driven directly
// by gates/remote-host and scripts/run.sh — one source, no copy. scripts/ingest.sh is the Go-free wrapper
// (gates/L2.4 §2, docs/05 §2); ingestion/*.py is the deterministic text-only pipeline it runs with
// `python -m ingestion.ingest` from the extracted root. Only *.py is embedded — no __pycache__, and the
// package reads no data files of its own (verified: its imports are stdlib + intra-package, and its only
// runtime input is the operator's corpus).
//
//go:embed scripts/ingest.sh
//go:embed ingestion/*.py
var ingestorAssets embed.FS

// ExtractIngestor materialises the embedded ingestion seam under destRoot, preserving the scripts/ +
// ingestion/ layout that ingest.sh depends on: it computes its own root as `dirname($0)/..` and runs
// `-m ingestion.ingest` from there, so ingestion/ must sit as a sibling of scripts/. scripts/ingest.sh is
// written executable; the .py files 0644. destRoot must already exist and be a directory this process owns.
func ExtractIngestor(destRoot string) error {
	return fs.WalkDir(ingestorAssets, ".", func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		out := filepath.Join(destRoot, p)
		if d.IsDir() {
			return os.MkdirAll(out, 0o755)
		}
		data, err := ingestorAssets.ReadFile(p)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		// p uses forward slashes (io/fs convention), regardless of the host separator.
		mode := fs.FileMode(0o644)
		if p == "scripts/ingest.sh" {
			mode = 0o755
		}
		return os.WriteFile(out, data, mode)
	})
}
