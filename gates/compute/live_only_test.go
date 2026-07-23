//go:build gate

// gates/compute is a LIVE unit — this marker keeps the package compilable under `just gates` (-tags gate)
// while the real gates live under `//go:build gate && livegate`.
//
// COMPUTE substance CANNOT be observed without RUNNING code in the real macOS sandbox (sandbox-exec +
// /usr/bin/python3): the answer of record is the OUTPUT of a real Seatbelt-contained process
// (docs/01 §8, services/sandbox, gates/L1.2). A fixture sandbox would let a fake-execution stub pass, so
// there is none — see gates/compute/CONTRACT.md. There is therefore no SOUND, topology-independent static
// check to run here (the handler package legitimately names measured/inferred for Ask/Report, and the daemon
// package is the builder's choice per BUILD-QUEUE — a source scan would be the brittle proxy docs/03 §4/the
// reviewer prompt §4 forbid). CI green is necessary and NOT sufficient (docs/03 §4): the compute gates are
// DEFERRED by `--apply-all` and certified on the box by `--apply-live gates/compute`.
//
// This file is intentionally NOT a `g*_*.go` gate (no mutant is owed for it); it asserts nothing about
// compute — it only prevents `go test -tags gate ./gates/...` from erroring on an otherwise livegate-only
// package (the same reason gates/L1.2 carries the static g12g and gates/L1.3 carries g13d). Reviewer-authored.
package compute

import "testing"

func TestComputeIsLiveOnly(t *testing.T) {
	t.Skip("gates/compute is LIVE (runs real sandboxed code): the real gates are //go:build gate && livegate.\n" +
		"Certify on the box:  sh scripts/mutants.sh --apply-live gates/compute\n" +
		"Or run directly:     go test -tags 'gate livegate' ./gates/compute/")
}
