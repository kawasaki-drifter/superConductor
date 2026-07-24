//go:build storewitness

// Witness for G-STOREj — the 23STORE-F5 MIS-WIRE. Resolve(tag).ManifestDigest is a resolved identity
// the store COMPUTES from the manifest bytes ("sha256:"+hex); VerifyArtefact wants a LoadoutPin, the
// operator's bare-hex ATTESTATION. The natural line
//     s.VerifyArtefact(tag, s.Resolve(tag).ManifestDigest)
// is exactly 23STORE-F4/F5: two identical-looking hex facts, one prefixed and one bare, one produced
// and one attested — a verifier fed the wrong one fails closed on EVERY real loadout. At HEAD^ (both
// were plain `string`) this compiled and the bug was a runtime fail-closed; once ManifestDigest and
// LoadoutPin are DISTINCT named types, the compiler refuses it here. G-STOREj asserts that refusal.
//
// `//go:build storewitness` + `package witness` (a library) for the same reasons as ../correct: never
// seen by a normal build; a build failure is a type error, not a missing-main link error.
package witness

import "superconductor/services/inference"

// wire differs from ../correct's wire ONLY in the final argument: it feeds the COMPUTED ManifestDigest
// where a LoadoutPin is wanted. `pin` is intentionally unused (Go permits unused parameters) so the two
// witnesses keep identical signatures and differ by exactly the one mis-wired argument.
func wire(s *inference.OllamaStore, tag string, pin inference.LoadoutPin) error {
	a, _ := s.Resolve(tag)
	return s.VerifyArtefact(tag, a.ManifestDigest)
}
