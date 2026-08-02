package main

import (
	"log"
	"os"
	"sync"

	"superconductor/services/inference"
)

// applianceStoreRoot is THE APPLIANCE'S ONE MODEL STORE, resolved ONCE, and SAID OUT LOUD.
//
// OPEN-FINDINGS `24LOADOUT-P4` (HIGH, tripwire-class, prover pass 89), `gates/artefact-binding/CONTRACT.md`
// §2 AB-3. It is `endpoint.go`'s sentence — *"THERE IS ONE RESOLUTION AND EVERY HALF OBEYS IT"* — applied to
// the half that did not have one.
//
// WHAT WAS WRONG, IN ONE SENTENCE. `inference.NewOllamaStore("")` was called TWICE in the shipped
// composition — `verbs_prod.go` and `compute_prod.go` — and each call re-read `$OLLAMA_MODELS` on its own
// and SILENTLY. Two independent resolutions of the same thing is the shape `24SPILL-P14` measured false at
// the endpoint; and the silence is `24LOADOUT-P4`'s AB-3, whose damage mode has no adversary in it at all:
// an operator who keeps models on an external volume — the documented reason Ollama's `OLLAMA_MODELS`
// exists — while the daemon attests something else, and is shown a green box with nothing telling them.
//
// SO IT IS RESOLVED ONCE PER PROCESS AND LOGGED ONCE PER PROCESS. `sync.Once` rather than a re-derivation
// per caller, because "there is one resolution" is the property and a function that re-reads the
// environment on every call merely has one COPY of the derivation. Both halves take the same string from
// here and hand it to `inference.NewOllamaStore(root)`, so the two stores cannot disagree about which
// directory this appliance's T1 attestation is about.
//
// AND IT NAMES THE ROOT ITSELF, NOT THE CHANNEL THAT CHOSE IT. The line an operator needs says WHICH
// DIRECTORY was verified; which environment variable pointed at it is the second half of the same sentence
// and is included, but the path is what tracks. A disclosure that named only the mechanism ("OLLAMA_MODELS
// was set") would be satisfied by an appliance that then verified somewhere else entirely.
//
// THE PATH IS CONFIGURATION, NOT MISSION-DERIVED. It is the operator's own launch environment, identical on
// a blank box, and therefore outside `core/opaque`'s perimeter by that package's own definition — the same
// argument `endpoint.go` makes for the endpoint it logs, and `transportFailure` for the endpoint in its
// message.
var (
	storeRootOnce sync.Once
	storeRoot     string
	storeRootErr  error
)

func applianceStoreRoot() (string, error) {
	storeRootOnce.Do(func() {
		storeRoot, storeRootErr = inference.ResolveStoreRoot()
		if storeRootErr != nil {
			return
		}
		if os.Getenv("OLLAMA_MODELS") != "" {
			log.Printf("scd: model store root %s — adopted from the ambient OLLAMA_MODELS; this is the store "+
				"whose artefacts this appliance hash-verifies for EVERY half of it, and the store its T1 "+
				"attestation is about (24LOADOUT-P4)", storeRoot)
			return
		}
		log.Printf("scd: model store root %s — Ollama's default derivation; OLLAMA_MODELS is unset. This is "+
			"the store whose artefacts this appliance hash-verifies for EVERY half of it, and the store its "+
			"T1 attestation is about (24LOADOUT-P4)", storeRoot)
	})
	return storeRoot, storeRootErr
}
