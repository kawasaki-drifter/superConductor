//go:build gate

package main

import "superconductor/services/router"

// The //go:build gate counterpart to generator_challenger.go's applyGeneratorChallenger — same
// pattern verbs_prod.go/verbs_gate.go and compute_prod.go/compute_gate.go already use for a function
// name shared across both tags. The //go:build gate composition has never needed a bake-off
// challenger seam (its manifest is the fixture composition verbs_gate.go builds, not a signed
// loadout), so this stub returns the manifest unchanged — 24INV-P3: inventory.go calls
// applyGeneratorChallenger with no build tag of its own, so both tags need a definition.
func applyGeneratorChallenger(m router.Manifest) (router.Manifest, error) {
	return m, nil
}
