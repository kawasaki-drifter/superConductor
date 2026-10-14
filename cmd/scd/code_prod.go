//go:build !gate

package main

// Production composition of the CODE verb (mirrors compute_prod.go's own posture exactly):
//
//   - UNPROVISIONED (no SC_LOADOUT): s.codeAgent stays nil and the verb answers an honest 501. The
//     shippable binary contains no path that fabricates a code-agent result when nothing is
//     provisioned. The "code" capability is still registered (never-fired) — absence of a loadout is
//     not absence of the name.
//   - PROVISIONED (SC_LOADOUT set): the LIVE Ollama code-gen ModelProvider drives REAL weights at the
//     Code capability (the SAME capability COMPUTE's code-gen already serves at — one model family,
//     two agent surfaces), and the REAL OS sandbox runs every `run_check` call.

import (
	"log"
	"os"
	"time"

	"superconductor/api/prompts"
	"superconductor/services/agent"
	"superconductor/services/codeagent"
	"superconductor/services/inference"
	"superconductor/services/router"
	"superconductor/services/sandbox"
)

func (s *server) wireCode() {
	if err := registerCodeCapability(s.reg); err != nil {
		log.Fatalf("scd: code capability: %v", err)
	}

	loadoutPath := os.Getenv("SC_LOADOUT")
	if loadoutPath == "" {
		return // unprovisioned: honest 501, no engine, no fabrication path
	}

	manifest, err := inference.LoadManifest(loadoutPath)
	if err != nil {
		log.Fatalf("scd: LIVE code loadout: %v", err)
	}
	storeRoot, err := applianceStoreRoot()
	if err != nil {
		log.Fatalf("scd: LIVE code ollama store: %v", err)
	}
	store, err := inference.NewOllamaStore(storeRoot)
	if err != nil {
		log.Fatalf("scd: LIVE code ollama store: %v", err)
	}
	endpoint := applianceEndpoint()
	binding, err := inference.BindStoreToEngine(store, endpoint)
	if err != nil {
		log.Fatalf("scd: LIVE code artefact binding: %v", err)
	}
	rtr, err := router.NewAttesting(manifest, store.Available, store.Open,
		binding.VerifyOnDisk, binding.EstablishAtEngine)
	if err != nil {
		log.Fatalf("scd: LIVE code router: %v", err)
	}
	provider, err := inference.NewOllamaProvider(endpoint)
	if err != nil {
		log.Fatalf("scd: LIVE code provider: %v", err)
	}
	// codeProvider is D-16's (`D-C7`, `24CODE-P46`) Code-bound provider factory: a fresh
	// NewOllamaCodeProvider per streamTask call, bound to that task's own registered tool set at
	// construction (never per Turn, never mutated after). `provider` above stays wired to
	// e.bind/status() unchanged — it answers "is a model servable" without needing a live tool set.
	codeProviderFactory := func(tools *agent.ToolRegistry) (agent.ModelProvider, error) {
		return inference.NewOllamaCodeProvider(endpoint, tools)
	}
	prompt, err := prompts.Get("code")
	if err != nil {
		log.Fatalf("scd: LIVE code prompt: %v", err)
	}
	runner, err := sandbox.NewRunner()
	if err != nil {
		log.Fatalf("scd: LIVE code sandbox: %v", err)
	}

	s.codeAgent = &codeEngine{
		provider:            provider,
		codeProvider:        codeProviderFactory,
		rtr:                 rtr,
		class:               "unclassified",
		prompt:              prompt,
		runner:              runner,
		limits:              codeLimits,
		maxSteps:            codeMaxSteps,
		maxMirrorBytes:      codeMaxMirrorBytes,
		maxTurns:            codeMaxTurns,
		forbidden:           applianceForbiddenPaths(s.runDir, loadoutPath, storeRoot, applianceAppRoot(s.runDir)),
		runDir:              s.runDir,
		reg:                 s.reg,
		sessions:            codeagent.NewSessions(),
		now:                 time.Now,
		newID:               genID,
		readWorkspaceFile:   os.ReadFile,
		record:              s.recordEnvelope,
		checkAnnouncePause:  func() {},
		zeroizeShredPause:   func() {},
		zeroizeStagingPause: func() {},
	}
}
