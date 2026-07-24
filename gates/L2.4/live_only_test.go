//go:build gate

// gates/L2.4 is a LIVE unit — this marker keeps the package compilable under `just gates` (-tags gate)
// while the real gates live under `//go:build gate && livegate`.
//
// L2.4's effect CANNOT be observed without RUNNING the real ingestion pipeline (scripts/ingest.sh, the
// reviewer-frozen seam — gates/L2.4/CONTRACT.md §2) over a fixture corpus and reading the resulting SQLite
// artefact. Ingestion mandatorily embeds every chunk (docs/02 L2.4 (d), fail-closed), so a real run needs
// the resident embedder — there is no SOUND, topology-independent static check to run here. A source scan
// of ingestion/*.py would be the token-not-effect proxy docs/06 §2 and the reviewer prompt §4 forbid (the
// 23-F1 / G1.3d lesson). CI green is necessary and NOT sufficient (docs/03 §4): the L2.4 gates are DEFERRED
// by `--apply-all` and certified on the box by `--apply-live gates/L2.4`.
//
// This file is intentionally NOT a `g*_*.go` gate (no mutant is owed for it — see `just mutants`); it
// asserts nothing about ingestion — it only prevents `go test -tags gate ./gates/...` from erroring on an
// otherwise livegate-only package (the same reason gates/compute carries live_only_test.go and gates/L1.3
// carries g13d). Reviewer-authored.

package l24

import "testing"

func TestL24IsLiveOnly(t *testing.T) {
	t.Skip("gates/L2.4 is LIVE (runs the real ingestion pipeline): the real gates are //go:build gate && livegate.\n" +
		"Certify on the box:  sh scripts/mutants.sh --apply-live gates/L2.4\n" +
		"Or run directly:     go test -tags 'gate livegate' ./gates/L2.4/")
}
