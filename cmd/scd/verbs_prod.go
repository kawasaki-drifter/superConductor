//go:build !gate

package main

// Production composition of the verbs (docs/08 §2). Two honest states, chosen by whether a loadout is
// provisioned — never a stub, never a fabricated answer:
//
//   - UNPROVISIONED (no SC_LOADOUT): s.verbs stays nil and the verbs answer an honest 501
//     (handleVerbNotBuilt). The shippable binary contains no path that could fabricate a model answer
//     when nothing is provisioned — absence is the only honest representation of absence (docs/04 #11/#12).
//   - PROVISIONED (SC_LOADOUT set): the LIVE Ollama ModelProvider (services/inference, docs/08 §2) drives
//     REAL weights. The router opens each tag's model-layer blob and hash-verifies it against the signed
//     loadout digest (§2.3), so a swapped tag fails closed. This is the production engine, NOT a fixture:
//     the scripted //go:build gate provider is compiled OUT of this build (the NATSEC invariant, docs/08 §3).
//
// The SC_LOADOUT / SC_OLLAMA_ENDPOINT seam is how the LIVE conformance gate (gates/L1.3, //go:build
// livegate) boots the real stack against a real, operator-provisioned loadout on the box.

import (
	"strings"
	"superconductor/services/guard"
	"context"
	"log"
	"os"
	"time"

	"superconductor/api/prompts"
	"superconductor/services/inference"
	"superconductor/services/knowledge"
	"superconductor/services/router"
)

func (s *server) wireVerbs() {
	loadoutPath := os.Getenv("SC_LOADOUT")
	if loadoutPath == "" {
		return // unprovisioned: honest 501, no engine, no fabrication path (docs/04 #11/#12)
	}

	// The signed loadout the operator provisioned on the box (real weights digests, §2.3).
	manifest, err := inference.LoadManifest(loadoutPath)
	if err != nil {
		log.Fatalf("scd: LIVE loadout: %v", err)
	}

	// The router's injected seams read the real Ollama content-addressed store: Open yields the tag's
	// manifest bytes (the identity Serve hashes = §2.3 step 1), Available reports whether the tag
	// resolves, VerifyArtefact hashes every named blob's content against the manifest (§2.3 step 2,
	// docs/01 §2.3 H1 — the two-tier load-path verify, run once per (tag, manifest-digest) for the
	// process lifetime). All fail closed. NewVerifying (not New) is what makes this the PRODUCTION
	// caller of VerifyArtefact — the wiring 23STORE-F3 found built-but-unwired: a blob altered in place
	// with the manifest untouched is now refused, not served on the strength of its name.
	//
	// THE ROOT COMES FROM THE APPLIANCE'S ONE RESOLUTION (store.go, 24LOADOUT-P4 AB-3), not from a second
	// silent read of the environment here. It is resolved once per process and LOGGED, so the store this
	// appliance's T1 attestation is about is a thing the operator can see.
	storeRoot, err := applianceStoreRoot()
	if err != nil {
		log.Fatalf("scd: LIVE ollama store: %v", err)
	}
	store, err := inference.NewOllamaStore(storeRoot)
	if err != nil {
		log.Fatalf("scd: LIVE ollama store: %v", err)
	}
	// The appliance's ONE endpoint, resolved in ONE place (endpoint.go, 24SPILL-P14): the guard client
	// below, the artefact binding just above and the spawned ingestion seam all take this same value, so no
	// two halves of this appliance can resolve the engine differently.
	endpoint := applianceEndpoint()

	// AND THE ARTEFACT VERIFIED ON DISK IS BOUND TO THE ARTEFACT THAT WILL ANSWER (24LOADOUT-P4, AB-1).
	// BindStoreToEngine returns the appliance's ONE artefact binding — the bare-hex→LoadoutPin conversion
	// (23STORE-F5) that used to be an inline closure here is inside it, at inference's own boundary: the
	// engine at THIS endpoint must hold the artefact this store just hashed, under the same tag, or Serve
	// refuses before a Session exists and therefore before the first token. It is handed the SAME endpoint
	// string the provider below is given, which is what makes it a check at the engine that will actually
	// generate rather than at some other host.
	//
	// AND ITS TWO ENDS ARE WIRED ON THEIR TWO CLOCKS (24LOADOUT-P6, AA-1). VerifyOnDisk is §2.3 step (2),
	// the ~9 s hash, and keeps router.verifyOnce's per-boot cache — LV-3/LV-4 own that and it is not
	// reopened here. EstablishAtEngine is the far end and Serve runs it on EVERY ask, because it is a fact
	// about somebody else's process that can change between two asks with nothing here moving, and because
	// it costs a metadata round trip rather than a Merkle hash. One closure was one clock; two ends need two.
	binding, err := inference.BindStoreToEngine(store, endpoint)
	if err != nil {
		log.Fatalf("scd: LIVE artefact binding: %v", err)
	}
	rtr, err := router.NewAttesting(manifest, store.Available, store.Open,
		binding.VerifyOnDisk, binding.EstablishAtEngine)
	if err != nil {
		log.Fatalf("scd: LIVE router: %v", err)
	}

	provider, err := inference.NewOllamaProvider(endpoint)
	if err != nil {
		log.Fatalf("scd: LIVE provider: %v", err)
	}

	ask, err := prompts.Get("ask")
	if err != nil {
		log.Fatalf("scd: LIVE verbs: %v", err)
	}
	report, err := prompts.Get("report")
	if err != nil {
		log.Fatalf("scd: LIVE verbs: %v", err)
	}

	// The content-refusal/output-redaction layer (docs/01 §6, 24REDACT-P1): llama-guard3:1b via Ollama,
	// screening the assembled answer before the terminal envelope. Same endpoint as the reasoning provider.
	// SC_GUARD_MODEL overrides the resident guard tag. op-access reads the operator shell's engaged state
	// (defaults not-engaged until the 24OPACC engage-trigger wires it — the honest screening posture).
	guardModel := os.Getenv("SC_GUARD_MODEL")
	if guardModel == "" {
		guardModel = "llama-guard3:1b"
	}
	// LlamaGuard uses Ollama's NATIVE /api/chat + /api/version (root-relative), not the OpenAI-compatible
	// /v1 base the reasoning provider uses — strip the /v1 suffix so the guard resolves the right host.
	guardBase := strings.TrimSuffix(strings.TrimRight(endpoint, "/"), "/v1")
	contentGuard := guard.NewGuardrail(guard.NewLlamaGuard(guardBase, guardModel), func() {
		log.Printf("scd: content guard degraded — outputs unscreened, structural gates intact (24REDACT-P1)")
	})

	s.verbs = &verbEngine{
		corpus:       s.provisionedCorpus(),
		retrieve:     s.queryAwareRetrieve, // 24RET-P1: dense+BM25→RRF→trim over the real store, per query
		provider:     provider,
		rtr:          rtr,
		class:        "unclassified",
		askPrompt:    ask,
		reportPrompt: report,
		now:          time.Now,
		newID:        genID,
		guard:        contentGuard,
		path:         guard.PathOperatorFacing, // Ask/Report are operator-facing (docs/01 §6)
		opAccess:     s.opAccessEngaged,
	}
}

// opAccessEngaged reports whether operational access mode is engaged — passed into the content guard to
// lift ONLY the block (docs/01 §6). Until the 24OPACC engage-trigger is wired to the operator shell, this
// is the honest default: not engaged (the screening posture holds).
func (s *server) opAccessEngaged() bool {
	// Reads the operator shell's engaged op-access state (24OPACC-P1). When no shell is armed (no operator
	// key), op-access cannot be engaged — the honest default screening posture.
	if s.opShell == nil {
		return false
	}
	return s.opShell.OpAccessEngaged()
}

// provisionedCorpus snapshots the retrievable corpus from the knowledge store at boot — the real chunks
// the funnel grounds against in the field. An unprovisioned store reads empty (Phase-4 ingestion is a
// deferred unit), which is the honest cold state: answers come back grounded against nothing, i.e.
// `ungrounded`, never a fabricated citation. It is a boot snapshot, not a live view (see REPORT HOLES).
// queryAwareRetrieve is the served retrieval funnel (24RET-P1, docs/01 §7): it runs store.Retrieve with the
// QUERY TEXT so the dense+BM25 ranking foregrounds the chunks relevant to this question, bounded to k. This
// is the query-aware caller the served path was missing — retrieveKnown grounded against a query-blind
// snapshot before, so a fact present in the corpus could return "not in the corpus". Fail-closed: an error
// yields an empty kept-set (ungrounded, never a fabricated citation), logged.
// BOTH, each store with its OWN budget (self-knowledge corpus arc, step 4). The mission side is
// UNCHANGED from before the arc — same query, same k (knowledge.FinalMax), same fail-closed-to-nil
// on error — so a mission ask's grounding does not shift. The self-knowledge side is retrieved and
// cut SEPARATELY, at selfKnowledgeBudget, and its chunks are APPENDED after the mission chunks,
// never merged into one candidate set before the cut: that merge-then-cut shape is exactly
// 24INGEST-P5's crowding defect (appliance documentation taking slots a mission answer needed), and
// this arc exists in part to avoid reintroducing it at the store boundary.
func (s *server) queryAwareRetrieve(query string, k int) []knowledge.Chunk {
	chunks, err := s.store.Load().Retrieve(context.Background(), knowledge.RetrieveQuery{Text: query, TopK: k})
	if err != nil {
		log.Printf("scd: queryAwareRetrieve: %v", err)
		return nil
	}
	// Tagged HERE, at the retrieval seam, not derived later from the id (self-knowledge corpus arc,
	// step 3): this caller only ever reads the mission store here, so every chunk from THIS call IS
	// a mission chunk.
	for i := range chunks {
		chunks[i].Store = storeMission
	}

	if s.selfStore != nil {
		selfChunks, serr := s.selfStore.Retrieve(context.Background(),
			knowledge.RetrieveQuery{Text: query, TopK: selfKnowledgeBudget})
		if serr != nil {
			// Fail-open for JUST this half: a self-knowledge retrieval error costs appliance
			// self-knowledge for this ask, not the whole answer — the mission chunks above still
			// ground whatever they can. Never fabricated either way.
			log.Printf("scd: queryAwareRetrieve (self-knowledge): %v", serr)
		} else {
			for i := range selfChunks {
				selfChunks[i].Store = storeAppliance
			}
			chunks = append(chunks, selfChunks...)
		}
	}
	return chunks
}

// MISSION-ONLY: this is the fallback path used only when e.retrieve is nil (24RET-P1's own bug
// shape — production always wires retrieve). Left mission-only rather than widened, so that bug
// shape stays confined to the mission corpus instead of silently gaining a self-knowledge leak too.
func (s *server) provisionedCorpus() []knowledge.Chunk {
	chunks, err := s.store.Load().Retrieve(context.Background(), knowledge.RetrieveQuery{TopK: knowledge.MaxLimit})
	if err != nil {
		log.Fatalf("scd: LIVE corpus: %v", err)
	}
	return chunks
}
