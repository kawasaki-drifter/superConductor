//go:build !gate

package main

import (
	"fmt"
	"os"
	"strings"

	"superconductor/services/router"
)

// applyGeneratorChallenger is the generator's own version of the challenger-env pattern
// (24RETR-P4 Phase 1's SC_ENTAIL_CHALLENGER_BIN, 24RETR-P4's generator-swap phase). It exists
// because the ROUTER BUILDS FROM THE SIGNED MANIFEST (services/router.NewAttesting verifies every
// Entry's Digest via the SAME §2.3 two-tier check the primary loadout gets) — a bake-off candidate
// generator therefore CANNOT be swapped in through an unsigned side-door the way a bare env var
// would be for a plain HTTP client. This function does not weaken that check: it ADDS an entry to
// the manifest BEFORE Verify/NewAttesting run, and that entry is verified through the identical
// on-disk-hash + live-engine-agreement path every other entry gets. A wrong tag or a wrong digest
// fails exactly the way a tampered primary entry would — fail closed, not a bypass.
//
// SINGLE-SOURCED (the 24RETR-P7 ticket's own principle, applied here from the start rather than
// retrofitted after a divergence is measured): called exactly once, in wireVerbs(), before the
// manifest is handed to router.NewAttesting — there is no second call site to drift out of sync
// with this one, unlike SC_ENTAIL_CHALLENGER_BIN's own multi-call-site history.
//
// TWO ENV VARS, BOTH OR NEITHER. SC_GENERATOR_CHALLENGER_TAG names the Ollama tag; SC_GENERATOR_
// CHALLENGER_DIGEST is the bare lowercase hex sha256 of that tag's manifest file — the SAME
// artefact-identity `provision-loadout.sh`'s hexdigest() computes for every other loadout entry,
// computed the same way for a challenger (see eval/decomposition or the generator-swap phase's own
// runbook for the exact command). Setting one without the other is refused outright: a tag with no
// verifiable digest is the unsigned side-door this function exists to close, not a convenience.
// Unset in every real deployed configuration, matching every other challenger seam this arc has
// built.
func applyGeneratorChallenger(m router.Manifest) (router.Manifest, error) {
	tag := strings.TrimSpace(os.Getenv("SC_GENERATOR_CHALLENGER_TAG"))
	digest := strings.TrimSpace(os.Getenv("SC_GENERATOR_CHALLENGER_DIGEST"))
	if tag == "" && digest == "" {
		return m, nil // unset: every existing configuration, unchanged
	}
	if tag == "" || digest == "" {
		return m, fmt.Errorf("scd: SC_GENERATOR_CHALLENGER_TAG and SC_GENERATOR_CHALLENGER_DIGEST " +
			"must both be set or both be unset — a challenger tag with no verifiable digest is an " +
			"unsigned side-door around the signed loadout's own artefact-binding check, refused before " +
			"any router is built")
	}

	kept := m.Entries[:0:0]
	for _, e := range m.Entries {
		if e.Capability == router.Reason {
			continue // replaced below — never left in place to be picked as a lower-priority survivor
		}
		kept = append(kept, e)
	}
	kept = append(kept, router.Entry{
		Name:       tag,
		Capability: router.Reason,
		Tier:       router.T1,
		Digest:     digest,
		Priority:   1,
		Resident:   false, // matches every reason-capability entry this loadout has shipped so far
	})
	m.Entries = kept
	return m, nil
}
