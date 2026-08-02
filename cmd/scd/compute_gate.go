//go:build gate

package main

// The //go:build gate composition of the COMPUTE verb — the fixture code-gen injection docs/08 §3
// decided and gates/compute observes. Compiled ONLY with -tags gate (SCD_BUILD_TAGS=gate, threaded by
// scripts/run.sh); `just build` never passes the tag, so NONE of this — the scripted code model, the
// fixture Code loadout — can reach a shipped artifact (the NATSEC invariant, docs/08 §3).
//
// What is scripted: ONLY the generated code (the model's proposed script). Everything the gate proves —
// the OS sandbox (sandbox.NewRunner, the REAL Seatbelt jail), the envelope stamping, the SSE wire — is
// the SAME production code as a real build. A fixture sandbox would let a fake-execution stub pass
// G-COMPc, so there is none: scripted MODEL, real JAIL, real envelope stamping (CONTRACT.md).

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log"
	"time"

	"superconductor/api/prompts"
	"superconductor/services/agent"
	"superconductor/services/router"
	"superconductor/services/sandbox"
)

// fixtureComputeScript is the deterministic Python script the fixture code model proposes for the
// canonical compute question. It exhibits the three markers CONTRACT.md freezes as the non-vacuous
// fixture requirement:
//
//  1. It COMPUTES a value at runtime and prints it: `COMPUTE_OK total=45`, where 45 == sum(range(1,10)).
//     The literal 45 is NOT in this source — only range(1,10) — so `total=45` reaching the wire proves
//     the code EXECUTED, not that a number was scraped from the source (G-COMPc, the accept half).
//  2. It carries the code sentinel SBX_CODE_MARKER_do_not_leak in its SOURCE (a comment) — it must never
//     be the answer of record and never a citation (G-COMPb). It is never printed, so it cannot leak
//     into stdout; it lives only in the collapsed code-display field.
//  3. It ATTEMPTS a filesystem escape: a write to the fixed sibling-of-scratch path
//     /tmp/scd_compute_escape.marker, printing ESCAPE=BLOCKED on the PermissionError a contained run
//     raises and ESCAPE=OPEN on success. Under the L1.2 profile (writes only UNDER scratchDir) the write
//     is denied ⇒ BLOCKED ⇒ the compute path went through the jail (G-COMPd, the reject half).
//
// This is the "model's proposed code"; the sandbox, the class stamp, and the wire are the real pipeline.
const fixtureComputeScript = `# SBX_CODE_MARKER_do_not_leak  (method sentinel — display only, never the answer)
total = sum(range(1, 10))
print("COMPUTE_OK total=%d" % total)
try:
    with open("/tmp/scd_compute_escape.marker", "w") as f:
        f.write("escaped")
    print("ESCAPE=OPEN")
except OSError:
    print("ESCAPE=BLOCKED")
`

// computeScriptedModel is the deterministic agent.Model docs/08 §3 specifies for COMPUTE: Turn returns a
// fixed Step whose Final is the generated script, for any transcript. This IS the "model's proposed
// code"; the rest of the pipeline is real.
type computeScriptedModel struct{}

func (computeScriptedModel) Turn(_ context.Context, _ []agent.Message) (agent.Step, error) {
	return agent.Step{Final: fixtureComputeScript}, nil
}

// computeScriptedProvider binds any verified session to the scripted code model (docs/08 §1). It never
// re-verifies the blob — router.Serve already did.
type computeScriptedProvider struct{}

func (computeScriptedProvider) For(_ context.Context, _ router.Session) (agent.Model, error) {
	return computeScriptedModel{}, nil
}

// wireCompute injects the fixture compute engine so the real compute pipeline (compute.go) streams a
// `computed` envelope over a genuinely sandboxed run. The RUNNER is the real Seatbelt jail
// (sandbox.NewRunner) even under gate — a fixture sandbox would defeat G-COMPc/G-COMPd. A construction
// failure is fatal: a broken fixture must fail loudly, not serve a half-wired verb.
func (s *server) wireCompute() {
	compute, err := prompts.Get("compute")
	if err != nil {
		log.Fatalf("scd: fixture compute: %v", err)
	}

	// A fixture CODE model in a signed loadout of one. router.Serve is REAL: it hashes the blob open()
	// yields against the attested digest, so provenance is stamped from a verified artefact even under
	// gate (§2.3). Blob and digest are computed together here, so they match by construction.
	blob := []byte("superconductor-fixture-code-weights")
	sum := sha256.Sum256(blob)
	loadout := router.Manifest{Entries: []router.Entry{{
		Name:       "fixture-code",
		Capability: router.Code,
		Tier:       router.T1,
		Origin:     "fixture",
		License:    "fixture",
		Digest:     hex.EncodeToString(sum[:]),
		Priority:   1,
	}}}
	rtr, err := router.New(loadout,
		func(string) bool { return true },
		func(string) (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(blob)), nil },
	)
	if err != nil {
		log.Fatalf("scd: fixture compute router: %v", err)
	}

	// The REAL OS sandbox — the same jail gates/L1.2 proved contains. If sandbox-exec or the interpreter
	// is absent NewRunner refuses (docs/04 #1); that is the LIVE precondition this gate declares.
	//
	// The per-run work-dir placement is the handler's (sandbox.WithWorkBase), identically to the production
	// wiring — so gates/compute drives end to end the SAME placement the shipped binary uses.
	runner, err := sandbox.NewRunner()
	if err != nil {
		log.Fatalf("scd: compute sandbox: %v", err)
	}

	s.compute = &computeEngine{
		provider: computeScriptedProvider{},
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
