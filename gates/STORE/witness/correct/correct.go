//go:build storewitness

// Witness for G-STOREj — the CORRECT wiring. A LoadoutPin (the operator's bare-hex attestation of an
// artefact's identity, exactly what provision-loadout.sh emits) is what VerifyArtefact wants, so
// passing one MUST compile. This is the anti-vacuous half of the compile-negative gate: it proves the
// witness directory is a place where the RIGHT wiring builds, so a green on ../miswire's "must not
// build" is not merely "nothing here compiles."
//
// This file is `//go:build storewitness`, so no normal `go build ./...` ever sees it; only G-STOREj,
// which passes `-tags storewitness` explicitly, compiles it. It is `package witness` (a library, not
// `main`), so `go build` typechecks it and writes nothing — a build error here is a type error, never
// a missing-`main` link error.
package witness

import "superconductor/services/inference"

// wire differs from ../miswire's wire ONLY in the final argument handed to VerifyArtefact, so the
// gate's "correct builds, miswire does not" isolates exactly the pin/identity type distinction.
func wire(s *inference.OllamaStore, tag string, pin inference.LoadoutPin) error {
	return s.VerifyArtefact(tag, pin)
}
