//go:build !gate

package main

// Production composition of the COMPUTE verb (docs/08 §2). Two honest states, chosen by whether a loadout
// is provisioned — never a stub, never a fabricated answer:
//
//   - UNPROVISIONED (no SC_LOADOUT): s.compute stays nil and the verb answers an honest 501
//     (handleVerbNotBuilt). The shippable binary contains no path that fabricates a computed answer when
//     nothing is provisioned — absence is the only honest representation of absence (docs/04 #11/#12).
//   - PROVISIONED (SC_LOADOUT set): the LIVE Ollama code-gen ModelProvider drives REAL weights at the
//     Code capability, and the REAL OS sandbox (sandbox.NewRunner) runs the generated code. The router
//     hash-verifies each tag's blob against the signed loadout digest (§2.3); the scripted //go:build
//     gate model is compiled OUT of this build (the NATSEC invariant, docs/08 §3).
//
// This is the PRODUCTION caller of sandbox.NewRunner — the seam whose absence held it on the A03
// dead-export ledger. A real code-gen path that runs generated code THROUGH the jail is what discharges
// it (docs/04 #12: a capability is discharged by a production caller, not by a test).

import (
	"log"
	"os"
	"time"

	"superconductor/api/prompts"
	"superconductor/services/inference"
	"superconductor/services/router"
	"superconductor/services/sandbox"
)

func (s *server) wireCompute() {
	loadoutPath := os.Getenv("SC_LOADOUT")
	if loadoutPath == "" {
		return // unprovisioned: honest 501, no engine, no fabrication path (docs/04 #11/#12)
	}

	// The signed loadout the operator provisioned on the box (real weights digests, §2.3).
	manifest, err := inference.LoadManifest(loadoutPath)
	if err != nil {
		log.Fatalf("scd: LIVE compute loadout: %v", err)
	}

	// The router's injected seams read the real Ollama content-addressed store: Open yields the tag's
	// manifest bytes (the identity Serve hashes = §2.3 step 1), Available reports whether the tag
	// resolves, VerifyArtefact hashes every named blob's content against the manifest (§2.3 step 2,
	// docs/01 §2.3 H1 — once per (tag, manifest-digest) for the process lifetime). All fail closed.
	// NewVerifying (not New) makes this a PRODUCTION caller of VerifyArtefact (23STORE-F3): a Code
	// blob altered in place with the manifest untouched is refused, not served on its name.
	//
	// THE SAME ROOT THE VERB HALF USES, from the appliance's one resolution (store.go, 24LOADOUT-P4 AB-3).
	// This call site is the reason that resolution exists: two independent reads of $OLLAMA_MODELS is two
	// stores that can disagree about which directory this appliance's attestation is about.
	storeRoot, err := applianceStoreRoot()
	if err != nil {
		log.Fatalf("scd: LIVE compute ollama store: %v", err)
	}
	store, err := inference.NewOllamaStore(storeRoot)
	if err != nil {
		log.Fatalf("scd: LIVE compute ollama store: %v", err)
	}
	// The appliance's ONE endpoint, resolved in ONE place (endpoint.go, 24SPILL-P14).
	endpoint := applianceEndpoint()

	// AND THE ARTEFACT VERIFIED ON DISK IS BOUND TO THE ARTEFACT THAT WILL ANSWER (24LOADOUT-P4, AB-1).
	// The Code capability carries the same obligation as the Reason one, for a reason the row makes plainly:
	// the tier is bound to the weights and not the name, and a generated program is not a safer thing to get
	// from unattested weights than a sentence is. Same seam, same one home (verbs_prod.go carries the full
	// argument).
	// AND ITS TWO ENDS ARE WIRED ON THEIR TWO CLOCKS (24LOADOUT-P6, AA-1): the ~9 s local blob hash keeps
	// verifyOnce's per-boot cache, and the engine end is established on every ask.
	binding, err := inference.BindStoreToEngine(store, endpoint)
	if err != nil {
		log.Fatalf("scd: LIVE compute artefact binding: %v", err)
	}
	rtr, err := router.NewAttesting(manifest, store.Available, store.Open,
		binding.VerifyOnDisk, binding.EstablishAtEngine)
	if err != nil {
		log.Fatalf("scd: LIVE compute router: %v", err)
	}

	provider, err := inference.NewOllamaProvider(endpoint)
	if err != nil {
		log.Fatalf("scd: LIVE compute provider: %v", err)
	}

	compute, err := prompts.Get("compute")
	if err != nil {
		log.Fatalf("scd: LIVE compute prompt: %v", err)
	}

	// The REAL OS sandbox — the jail generated code runs through (docs/01 §8, L1.2). NewRunner fails
	// closed if sandbox-exec or the interpreter is absent (docs/04 #1): never an unsandboxed fallback.
	//
	// Where it puts the run's work dir — which holds job.py, the model-generated code — is decided PER RUN
	// by sandbox.WithWorkBase in the handler, not here (CENSUS-TRACKB-SEAL-S1 §4).
	runner, err := sandbox.NewRunner()
	if err != nil {
		log.Fatalf("scd: LIVE compute sandbox: %v", err)
	}

	s.compute = &computeEngine{
		provider: provider,
		rtr:      rtr,
		class:    "unclassified",
		prompt:   compute,
		runner:   runner,
		limits:   computeLimits,
		now:      time.Now,
		newID:    genID,
		runDir:   s.runDir,
	}
}
