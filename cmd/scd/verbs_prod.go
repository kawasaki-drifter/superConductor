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
	"context"
	"log"
	"os"
	"strconv"
	"strings"
	"superconductor/services/guard"
	"time"

	"superconductor/api/grounding"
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

	// 24RETR-P4 generator-swap phase: the challenger-env seam, applied ONCE, before the manifest is
	// verified — see generator_challenger.go for why this cannot be a bare env-var bypass. Unset in
	// every real deployed configuration; a bake-off run sets both SC_GENERATOR_CHALLENGER_TAG and
	// _DIGEST, and the replaced entry goes through the identical §2.3 verification every other entry
	// gets, below.
	manifest, err = applyGeneratorChallenger(manifest)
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
	s.engine = binding // read-only use by GET /v1/inventory (inventory.go)
	rtr, err := router.NewAttesting(manifest, store.Available, store.Open,
		binding.VerifyOnDisk, binding.EstablishAtEngine)
	if err != nil {
		log.Fatalf("scd: LIVE router: %v", err)
	}

	provider, err := inference.NewOllamaProvider(endpoint)
	if err != nil {
		log.Fatalf("scd: LIVE provider: %v", err)
	}

	// The funnel's dense arm needs a query embedding, and nothing before this arc could produce one
	// (24RETR-P3's A1/A2 finding: corpus_embedding was written at ingest and read by nothing). SAME
	// model ingestion pins (SCD_EMBED_MODEL, defaulting to nomic-embed-text — ingestion/embed.py's own
	// default) is REQUIRED, not a preference: a query embedded by a different model than the corpus
	// produces a cosine similarity over two unrelated vector spaces, silently wrong rather than refused.
	embedModel := os.Getenv("SCD_EMBED_MODEL")
	if embedModel == "" {
		embedModel = "nomic-embed-text"
	}
	embedder, err := inference.NewOllamaEmbedder(endpoint, embedModel)
	if err != nil {
		log.Fatalf("scd: LIVE embedder: %v", err)
	}
	s.embedder = embedder

	// 24RETR-P4: the decomposition phase SHIPPED (three full runs vs. the frozen champion, positive
	// on every pre-stated metric but one named criterion's own literal hold rate — see
	// eval/decomposition/README.md's STEP 2/3). "ask-decompose" is the base, not "ask" behind a
	// challenger flag: shipping the winner of a bake-off means the challenger seam moves on to the
	// NEXT bake-off, the same posture applyGeneratorChallenger took when gpt-oss shipped. "ask"
	// stays registered (a rollback target, reachable via SC_ASK_PROMPT_CHALLENGER=ask if ever
	// needed) but is no longer what a real deployment serves by default.
	ask, err := prompts.Get("ask-decompose")
	if err != nil {
		log.Fatalf("scd: LIVE verbs: %v", err)
	}
	ask, err = applyAskPromptChallenger(ask)
	if err != nil {
		log.Fatalf("scd: LIVE verbs: %v", err)
	}
	report, err := prompts.Get("report")
	if err != nil {
		log.Fatalf("scd: LIVE verbs: %v", err)
	}
	compose, err := prompts.Get("compose")
	if err != nil {
		log.Fatalf("scd: LIVE verbs: %v", err)
	}

	// The content-refusal/output-redaction layer (docs/01 §6, 24REDACT-P1): llama-guard3:1b via Ollama,
	// screening the assembled answer before the terminal envelope. Same endpoint as the reasoning provider.
	// SC_GUARD_MODEL overrides the resident guard tag. op-access reads the operator shell's engaged state
	// (defaults not-engaged until the 24OPACC engage-trigger wires it — the honest screening posture).
	//
	// 24GUARD-P2 (f): absent an SC_GUARD_MODEL override, the loadout's OWN guard-capability entry chooses
	// the resident tag — not the hardcoded default — so the attested provenance record (24MBOM-P2) and
	// the tag actually serving content guard never drift apart (GET /v1/inventory, gates/guard-adapter's
	// G-GO-pin-f). A loadout with no guard entry falls through to the hardcoded default unchanged
	// (G-GO-pin-g's already-honest cold state).
	guardModel := os.Getenv("SC_GUARD_MODEL")
	if guardModel == "" {
		guardModel = "llama-guard3:1b"
		for _, e := range manifest.Entries {
			if e.Capability == router.Guard {
				guardModel = e.Name
				break
			}
		}
	}
	// LlamaGuard uses Ollama's NATIVE /api/chat + /api/version (root-relative), not the OpenAI-compatible
	// /v1 base the reasoning provider uses — strip the /v1 suffix so the guard resolves the right host.
	s.guardModel = guardModel // the tag in use, for GET /v1/inventory
	guardBase := strings.TrimSuffix(strings.TrimRight(endpoint, "/"), "/v1")
	// NewForModel dispatches on the tag's own family (24GUARD-P2, gates/guard-adapter) rather than
	// constructing LlamaGuard unconditionally — an unregistered SC_GUARD_MODEL is refused, not run
	// through another family's parser. A refused tag degrades the guardrail (nil model: G-GO-f's
	// existing fail-degraded-and-visible path) rather than bricking the appliance.
	guardAdapter, guardAdapterErr := guard.NewForModel(guardBase, guardModel)
	if guardAdapterErr != nil {
		log.Printf("scd: SC_GUARD_MODEL %q has no registered adapter — guardrail will report degraded (24GUARD-P2): %v", guardModel, guardAdapterErr)
	}
	contentGuard := guard.NewGuardrail(guardAdapter, func() {
		log.Printf("scd: content guard degraded — outputs unscreened, structural gates intact (24REDACT-P1)")
	})

	s.verbs = &verbEngine{
		corpus:         s.provisionedCorpus(),
		retrieve:       s.queryAwareRetrieve,       // 24RET-P1: dense+BM25→RRF→trim over the real store, per query
		retrieveScoped: s.queryAwareRetrieveScoped, // 24REPORT-P1: the same funnel, restricted to `documents`
		knownDocIDs:    s.missionDocIDs,            // 24REPORT-P1: validates a scope request before any stream opens
		chunksByID:     s.threadChunksByID,         // 24THREAD-P1: targeted, uncapped re-fetch for thread citations
		provider:       provider,
		rtr:            rtr,
		class:          "unclassified",
		askPrompt:      ask,
		reportPrompt:   report,
		composePrompt:  compose,
		now:            time.Now,
		newID:          genID,
		guard:          contentGuard,
		path:           guard.PathOperatorFacing, // Ask/Report are operator-facing (docs/01 §6)
		opAccess:       s.opAccessEngaged,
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
//
// wideK is how many candidates EACH arm (BM25, dense) retrieves before fusion — the review's "retrieve
// wide per arm (~75 each), not 5", so FuseRRF finally has two real lists to fuse instead of one arm's
// output fused with itself. This is unrelated to the funnel's KEPT count (k, the caller's argument,
// resolved to knowledge.RerankedMax at the one call site, verbs.go's retrieveKnown) — wideK only bounds
// how much of the corpus is a CANDIDATE for reranking, never how much survives it.
const wideK = 75

// queryAwareRetrieve is the served retrieval funnel (24RET-P1, docs/01 §7; rewired 24RETR-P3 review §3):
// BM25 + dense, retrieved wide, fused by FuseRRF, reranked by the interim cross-encoder, trimmed to k —
// against BOTH stores, each run through the SAME funnel independently and never merged into one candidate
// set before its own cut (24INGEST-P5's crowding shape: appliance documentation taking slots a mission
// answer needed). selfKnowledgeBudget's hand-tuned cut is retired (A9): the self-knowledge side now gets
// the identical wide-retrieve→fuse→rerank→trim treatment the mission side does, at the SAME k, because a
// reranker deciding what is relevant makes a separately-tuned budget constant unnecessary — the two sides
// were never given different QUALITY, only a different quantity trial-and-error had converged on for lack
// of a mechanism to do better.
//
// A3 (ops/CAMPAIGN-2026-09-10.md, ticket #7): the appliance side is now GATED, not unconditional. Ticket
// #7's own measured defect — a contextless mission follow-up ("expand on the answer") retrieved into the
// appliance store and served six `measured` claims undistinguished from mission grounding — happened
// because this funnel ran the appliance side on EVERY question, weak mission retrieval included. The
// gate is opt-in: silence (the question names no appliance identity) means appliance-OFF, the safe
// default per the invariant this ticket names ("mission asks never silently ground in appliance docs") —
// a question that DOES name an appliance doc's own identity (s.applianceDocIDs, queried once at boot
// from the store itself) runs the appliance funnel exactly as before, unconditionally alongside the
// mission funnel; each citation's wireCitation.Store (self-knowledge corpus arc, step 3; Phase B / B2)
// still discloses which store backs which claim once either funnel is allowed to run.
func (s *server) queryAwareRetrieve(query string, k int) []knowledge.Chunk {
	chunks := s.retrieveFunnel(s.store.Load(), query, k, storeMission, nil)
	if s.selfStore != nil && grounding.QuestionMatchesAnyDocIdentity(query, s.applianceDocIDs) {
		selfChunks := s.retrieveFunnel(s.selfStore, query, k, storeAppliance, nil)
		chunks = append(chunks, selfChunks...)
	}
	return chunks
}

// queryAwareRetrieveScoped is the MISSION-store-only, document-scoped sibling of queryAwareRetrieve
// (24REPORT-P1, gates/report-scoped-wire/CONTRACT.md §1 residual 1): the appliance self-knowledge store
// is a NAMED RESIDUAL, not wired here — it stays reachable only via queryAwareRetrieve's own
// question-content opt-in, unchanged, never through `documents`.
func (s *server) queryAwareRetrieveScoped(query string, k int, docIDs []string) []knowledge.Chunk {
	return s.retrieveFunnel(s.store.Load(), query, k, storeMission, docIDs)
}

// missionDocIDs is the mission store's distinct document-id identity set (CONTRACT §2's knownDocIDs
// seam) — the mission store's own DistinctDocIDs (A3), queried fresh per call so a newly-ingested
// document is validatable without a restart. A read error degrades to "no id is known" (fail closed,
// CONTRACT §2's own nil-knownDocIDs rule), never to "every id is known."
func (s *server) missionDocIDs() []string {
	ids, err := s.store.Load().DistinctDocIDs(context.Background())
	if err != nil {
		log.Printf("scd: missionDocIDs: %v", err)
		return nil
	}
	return ids
}

// retrieveFunnel runs the two-arm funnel against ONE store and tags every returned chunk with which
// store it came from (self-knowledge corpus arc, step 3) — tagged HERE, at the retrieval seam, not
// derived later from the id, so a caller can never mix up which store a chunk answers for.
//
// FAIL-CLOSED PER ARM, NOT PER CALL: a BM25 error, a dense-embed error, or a dense-retrieve error each
// degrade to "this arm contributed nothing" (logged), never abort the whole ask — the surviving arm(s)
// still ground whatever they can, and an ask that would have grounded on BM25 alone before this arc must
// not start failing now because the NEW arm had a bad moment. RerankAndTrim's own degrade-to-fused-order
// posture (services/knowledge/rerank.go) is the same principle one stage later.
//
// docIDs is 24REPORT-P1's additive scoping seam (gates/report-scoped-wire/CONTRACT.md §2): nil/empty is
// byte-identical to today (RSW-6) — RetrieveQuery.DocIDs treats that as unscoped (G-RSR's own RSR-3). A
// non-empty docIDs restricts BOTH arms' candidate sets BEFORE fusion: the BM25 arm via the same
// RetrieveQuery field either way, the dense arm via RetrieveDenseScoped instead of RetrieveDense — the
// two are NOT interchangeable on an empty scope (RetrieveDenseScoped treats that as "scoped to nothing"
// and returns zero rows, never "unscoped"), so the dense arm branches explicitly rather than passing
// docIDs through a single call.
func (s *server) retrieveFunnel(store *knowledge.Store, query string, k int, tag string, docIDs []string) []knowledge.Chunk {
	ctx := context.Background()

	bm25Chunks, err := store.Retrieve(ctx, knowledge.RetrieveQuery{Text: query, TopK: wideK, DocIDs: docIDs})
	if err != nil {
		log.Printf("scd: queryAwareRetrieve (bm25, %s): %v", tag, err)
		bm25Chunks = nil
	}

	var denseChunks []knowledge.Chunk
	if s.embedder != nil {
		queryVec, everr := s.embedder.Embed(ctx, query)
		if everr != nil {
			log.Printf("scd: queryAwareRetrieve (embed query, %s): %v", tag, everr)
		} else if len(docIDs) > 0 {
			if denseChunks, err = store.RetrieveDenseScoped(ctx, queryVec, wideK, docIDs); err != nil {
				log.Printf("scd: queryAwareRetrieve (dense scoped, %s): %v", tag, err)
				denseChunks = nil
			}
		} else if denseChunks, err = store.RetrieveDense(ctx, queryVec, wideK); err != nil {
			log.Printf("scd: queryAwareRetrieve (dense, %s): %v", tag, err)
			denseChunks = nil
		}
	}

	if len(bm25Chunks) == 0 && len(denseChunks) == 0 {
		return nil
	}

	byID := make(map[string]knowledge.Chunk, len(bm25Chunks)+len(denseChunks))
	bm25Cands := make([]knowledge.Candidate, len(bm25Chunks))
	for i, c := range bm25Chunks {
		bm25Cands[i] = knowledge.Candidate{ChunkID: c.ID}
		byID[c.ID] = c
	}
	denseCands := make([]knowledge.Candidate, len(denseChunks))
	for i, c := range denseChunks {
		denseCands[i] = knowledge.Candidate{ChunkID: c.ID}
		byID[c.ID] = c // identical content either arm found it under; last write is a no-op, not a conflict
	}

	fused := make([]knowledge.Chunk, 0, len(byID))
	for _, id := range knowledge.FuseRRF(denseCands, bm25Cands) {
		fused = append(fused, byID[id])
	}

	// Observability only (26AUG-RET sampled-read measurement, item 3): the reranker scores every
	// candidate in `fused` one at a time, so ITS length distribution — not kept's — is what the
	// per-question wall clock actually pays for. Logged, never altered: this line reports what the
	// funnel above already computed and changes no score, order, or timing of its own.
	var textBytes, maxTextBytes int
	for _, c := range fused {
		n := len(c.RetrievalText)
		if n == 0 {
			n = len(c.Text)
		}
		textBytes += n
		if n > maxTextBytes {
			maxTextBytes = n
		}
	}
	log.Printf("scd: funnel-instrument store=%s bm25=%d dense=%d fused=%d retrieval_text_total_bytes=%d retrieval_text_max_bytes=%d",
		tag, len(bm25Chunks), len(denseChunks), len(fused), textBytes, maxTextBytes)

	// The interim cross-encoder reranker is RETIRED FROM THE FUNNEL (26AUG-RET, Dave's DIRECTIVE
	// 2026-08-31 step 3), pending a fine-tuned replacement — not deleted: services/rerank,
	// cmd/scd-rerank and the loadout's rerank pins all stay wired and provisioned, so swapping a
	// fine-tuned model back in is a call-site change here, not a re-build of the activation path.
	//
	// WHY. Chunk-identity tracing (step 0) measured it discarding 2 of 3 sampled gold passages that
	// were RANK-1 AFTER FUSION BY BOTH ARMS — isa1994-4 (rrf_rank=1 -> rerank_rank=44) and
	// rusi-gbad-c2-3 (rrf_rank=1 -> rerank_rank=20) — not a marginal call on either. The A/B on the
	// identical 55-sample then measured Arm B (this RRF-only path) at 92.7% FalseRefused against Arm
	// A's own two identical-config runs at 92.7%/94.5% — indistinguishable from Arm A's OWN measured
	// repeat-run noise floor (5/55 questions flip between two runs of the SAME config; table alone
	// swings 12.5pp on n=8) — while running ~3.5x faster (13.0s vs ~45s mean per question) and,
	// directly, letting rusi-gbad-c2-3 ground correctly again. An interim component that cannot
	// clear its own measurement's noise floor while actively losing gold passages the arms upstream
	// already found is not earning the cost — see eval/baselines/README.md's Step 3 A/B for the full
	// numbers this call rests on.
	kept, full := knowledge.FusedOnlyTrim(fused, k)
	logFunnelTrace(tag, bm25Chunks, denseChunks, fused, full, kept)
	for i := range kept {
		kept[i].Store = tag
	}
	return kept
}

// logFunnelTrace is per-candidate chunk-ID + rank instrumentation at every funnel stage (26AUG-RET
// chunk-identity instrumentation, Dave's DIRECTIVE 2026-08-31 step 0) — score-neutral: it reports ranks
// the funnel above already produced (bm25Chunks/denseChunks are each already in that arm's own returned
// order; `full` is RerankAndTrimTraced's own post-score order) and computes nothing that could feed back
// into ordering or trimming. One line per fused candidate, since the fused set is the union any candidate
// could reach the generator through — a candidate absent from an arm's own top-wideK simply has no rank
// there, which is the honest "not in this arm's list" rather than a sentinel that could be mistaken for
// rank 0.
func logFunnelTrace(tag string, bm25Chunks, denseChunks, fused []knowledge.Chunk, full []knowledge.ScoredChunk, kept []knowledge.Chunk) {
	rankOf := func(chunks []knowledge.Chunk) map[string]int {
		m := make(map[string]int, len(chunks))
		for i, c := range chunks {
			m[c.ID] = i + 1
		}
		return m
	}
	bm25Rank := rankOf(bm25Chunks)
	denseRank := rankOf(denseChunks)
	rrfRank := rankOf(fused)
	keptSet := make(map[string]bool, len(kept))
	for _, c := range kept {
		keptSet[c.ID] = true
	}
	rankStr := func(m map[string]int, id string) string {
		if r, ok := m[id]; ok {
			return strconv.Itoa(r)
		}
		return "-"
	}
	for i, sc := range full {
		id := sc.Chunk.ID
		log.Printf("scd: funnel-trace store=%s chunk=%s bm25_rank=%s dense_rank=%s rrf_rank=%s rerank_rank=%d rerank_score=%.4f kept=%v",
			tag, id, rankStr(bm25Rank, id), rankStr(denseRank, id), rankStr(rrfRank, id), i+1, sc.Score, keptSet[id])
	}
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

// threadChunksByID is `threadChunks`'s production seam (`24THREAD-P1`): a TARGETED, uncapped re-fetch of
// exactly the cited ids a thread names, via `knowledge.Store.ChunksByID` — never a lookup over
// `provisionedCorpus`'s own `MaxLimit`-bounded boot snapshot, which is the capped structure the live defect
// was found in (a cited chunk whose id sorted past the cap was permanently unreachable on the follow-up).
// MISSION-ONLY, same discipline as `provisionedCorpus`: thread memory is mission-scoped (CONTRACT T5;
// docs/00 §3), and the self-knowledge store carries no thread data of its own.
func (s *server) threadChunksByID(ids []string) []knowledge.Chunk {
	chunks, err := s.store.Load().ChunksByID(context.Background(), ids)
	if err != nil {
		log.Printf("scd: threadChunks by-id lookup: %v", err)
		return nil
	}
	return chunks
}
