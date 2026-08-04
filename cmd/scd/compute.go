package main

// The COMPUTE verb substance — BUILD-QUEUE Phase 3 (docs/07-APP-API.md §3/§4/§5.6, docs/08 §1, docs/01 §8).
//
// This file is SHARED production wiring, identical across the production and the //go:build gate builds —
// only the ENGINE's inputs differ (compute_prod.go vs compute_gate.go). It calls the real code-gen model
// boundary (agent.ModelProvider.For → agent.Model, driven through agent.NewLoop/Run), the real OS sandbox
// (services/sandbox.Runner.Run — the L1.2 jail, DONE), the real content-derived prompt version
// (prompts.VersionOf, inside the served prompt), the real envelope algebra (envelope.New stamps the
// `computed` class), and the SSE encoder in verbs.go. The pipeline is:
//
//     model generates CODE  ->  code runs THROUGH the jail  ->  the OUTPUT is stamped `computed`
//
// The answer of record is the sandboxed process's STDOUT — never the generated code (docs/00 §2). The
// code is carried only in a collapsed display field so a careful operator can check the method (L1.2
// CONTRACT: Result.Code is display, NEVER a citation). The class is `computed`, produced by ad-hoc code,
// and can never be silently cited as measured corpus evidence (docs/02 S.3, docs/00 §3).
//
//   - production (`just build`, //go:build !gate): wireCompute leaves s.compute == nil unless a loadout
//     is provisioned (SC_LOADOUT); the LIVE Ollama code-gen provider is deferred (docs/08 §2), so the
//     verb answers an honest 501 (handleVerbNotBuilt). No fabrication path is compiled in.
//   - gate (SCD_BUILD_TAGS=gate, //go:build gate): wireCompute injects a fixture code-gen model — a
//     scripted agent.Model that emits one deterministic Python script — behind the SAME real sandbox and
//     the SAME envelope stamping. Only the generated code is scripted; the jail and the wire are real.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"superconductor/api/envelope"
	"superconductor/api/prompts"
	"superconductor/services/agent"
	"superconductor/services/knowledge"
	"superconductor/services/router"
	"superconductor/services/sandbox"
)

// computeEngine runs the code-generate → sandbox → computed-envelope pipeline for /v1/compute. It is nil
// in an unprovisioned build (honest 501); when non-nil every field is a real running dependency — a
// scripted model under gate, the LIVE Ollama provider in production, but the runner is ALWAYS the real
// Seatbelt jail (a fixture sandbox would let a fake-execution stub pass, so there is none).
type computeEngine struct {
	// provider binds a verified router.Session to a driveable code-gen model (docs/08 §1). Scripted under
	// gate, the LIVE Ollama client in production. The verb depends on this INTERFACE, never a concrete engine.
	provider agent.ModelProvider
	// rtr resolves and artefact-verifies the code model (router.Serve, §2.3) at the Code capability.
	rtr *router.Router
	// class is the classification the router serves at (docs/01 §2.1).
	class string
	// prompt is the served, versioned compute prompt (api/prompts). Its derived version stamps
	// producer.prompt_version (docs/07 §4) — provenance from content, never a hand-bumped integer.
	prompt prompts.Prompt
	// runner is the REAL OS sandbox (sandbox.NewRunner) — the L1.2 jail. The compute path runs generated
	// code THROUGH it, so every L1.2 containment property is inherited by the one call it makes (G-COMPd).
	// It is never a fixture: the answer of record is the output of a genuinely contained process.
	runner sandbox.Runner
	// limits bound each run (wall/RSS/output). Every field is required non-zero — an unbounded sandbox is
	// not a sandbox (sandbox.Run refuses a zero field).
	limits sandbox.Limits
	// runDir is the appliance's run directory, and it is here for ONE reason: it is what computeRoot()
	// derives the compute plaintext root from. The engine holds it rather than reading a flag or a global
	// so that the root the runs are created under is the same value main() hands the boot sweep and the
	// zeroize half — three users, one derivation (see computeRoot).
	runDir string
	// now/newID stamp each envelope's identity. Injected so the pipeline holds no clock/rng of its own.
	now   func() time.Time
	newID func() string
}

// --- the wire envelope (docs/07 §4 shape; json tags are the app-facing contract) ---------------------

// wireComputation is the terminal `result` envelope for /v1/compute (docs/07 §4). Body is the answer of
// record as a UTF-8 string — the sandboxed run's stdout, what the app renders (CONTRACT.md H-compute-a).
// Code is the generated method, carried COLLAPSED for display only; it is never Body and never a
// citation (there are no citations on a computed answer — a computed result grounds nothing).
type wireComputation struct {
	Kind     string       `json:"kind"`
	Class    string       `json:"class"`
	Producer wireProducer `json:"producer"`
	Body     string       `json:"body"`
	Code     string       `json:"code"`
}

// handleCompute is the /v1/compute verb. It runs behind s.product (the per-run token is already checked).
// Without an engine wired it is the honest 501 (production, LIVE code-gen provider deferred).
func (s *server) handleCompute(w http.ResponseWriter, r *http.Request) {
	if s.compute == nil {
		s.handleVerbNotBuilt(w, r)
		return
	}
	var req struct {
		Question string `json:"question"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "compute: malformed request body (docs/07 §3: {question})", http.StatusBadRequest)
		return
	}
	s.compute.streamComputation(w, r, req.Question, s.recordEnvelope)
}

// streamComputation runs the compute pipeline and streams exactly one authoritative `result` envelope
// (docs/07 §3-§4). Unlike Ask/Report it emits NO provisional token deltas: the answer is the output of a
// run that completes at once, not a token-by-token generation, so there is no honest provisional text to
// stream — and a fabricated one would be a stub. The terminal envelope carries the computed answer and
// the derived prompt version; provenance lives ONLY there.
//
// It records the computed envelope before serving it (OPEN-FINDINGS 24REC-P4), by the same rule as the
// other two verbs — docs/01 names computations among *"every question, answer, citation set, computation
// and report"*, and a `computed` result is the class an operator most needs to be able to go back and
// check, since it can never be cited as measured evidence.
func (e *computeEngine) streamComputation(w http.ResponseWriter, r *http.Request, question string, record recordFunc) {
	ctx := r.Context()

	// Resolve + artefact-verify + bind the code model BEFORE opening the stream. A router REFUSAL (the
	// §2.3 artefact mismatch) or a bind failure is a refusal-to-serve, NOT an answer: a non-200, never a
	// 200-SSE stream that then carries an error (docs/07 §3 governs an ANSWER; a model that fails
	// verification produced none).
	model, sess, err := e.bind(ctx)
	if err != nil {
		http.Error(w, "compute: cannot serve a verified code model: "+err.Error(), http.StatusServiceUnavailable)
		return
	}

	sw, ok := newSSEWriter(w)
	if !ok {
		http.Error(w, "compute: streaming unsupported", http.StatusInternalServerError)
		return
	}

	// The model's job is to GENERATE the code (docs/07 §3). The returned string is the MODEL's script,
	// parsed by nothing — it is the exact code the jail will run.
	code, err := e.generate(ctx, model, question)
	if err != nil {
		sw.event("error", map[string]string{"error": err.Error()})
		return
	}

	// A read-only corpus mount and the ONE writable scratch dir, both fresh per run (docs/01 §8). The
	// scratch dir is where the generated code may write; everything else — including a sibling of scratch
	// like /tmp/scd_compute_escape.marker — is denied by the L1.2 profile. Empty corpus until Phase-4
	// provisioning exports one (REPORT HOLE H-compute-corpus).
	runRoot, corpusDir, scratchDir, cleanup, err := runDirs(e.runDir)
	if err != nil {
		sw.event("error", map[string]string{"error": err.Error()})
		return
	}
	defer cleanup()

	// Rebase the jail's private work dir onto THIS run's root, so <runRoot>/l12run-*/job.py — the generated
	// code — is inside the tree cleanup() shreds. The runner is constructed once at wiring time and writes
	// its work dir to the PROCESS TEMP DIR by default; without this line the per-run destruction misses the
	// one artefact that IS the mission-derived code, and $TMPDIR is the durable volume (CENSUS §4).
	//
	// FAIL-CLOSED, and it is the same rule the runner itself follows one layer down: absence of containment
	// is a refusal to run. Here the containment being established is the DESTRUCTION's reach rather than
	// the sandbox's, and an appliance that cannot say where it is about to write the operator's generated
	// code must not write it. The code has already been generated by this point, but it is still only IN
	// MEMORY — Run is what puts it on a disk — so the refusal costs a result and spills nothing, which is
	// the trade this whole session is about.
	runner, err := sandbox.WithWorkBase(e.runner, runRoot)
	if err != nil {
		sw.event("error", map[string]string{"error": "compute: refusing to run — " + err.Error()})
		return
	}

	// Run the generated code THROUGH the jail. This is the wiring G-COMPd observes: a contained write to
	// a sibling-of-scratch path is DENIED (ESCAPE=BLOCKED); an unsandboxed run would let it escape.
	res, err := runner.Run(ctx, code, corpusDir, scratchDir, e.limits)
	if err != nil {
		// A refusal-to-run (no sandbox-exec, bad limits) is an honest error event, NOT a fabricated answer
		// and NEVER an unsandboxed fallback (docs/04 #1): the runner already refused rather than degrade.
		sw.event("error", map[string]string{"error": "compute: the sandbox refused to run the generated code: " + err.Error()})
		return
	}

	// The answer of record is the sandboxed process's OUTPUT — never the code (docs/00 §2). A non-OK
	// outcome (denied/timeout/oom/error) surfaces its honest Notice as the answer, never a raw traceback
	// (docs/01 §8): the code ran and this is what it produced, contained.
	answer := res.Stdout
	if res.Outcome != sandbox.OK {
		answer = res.Stdout + "\n" + res.Notice
	}

	// Stamp the computation envelope. envelope.New refuses an unknown/zero class, so `computed` is stamped
	// through the one door — an ad-hoc code result can never reach the wire as `measured`/`inferred`
	// (docs/00 §3). Provenance is the VERIFIED session — the artefact that was established, the tier that
	// was ESTABLISHED rather than the roster row's (24LOADOUT-P5/-P7, router.Session.AttestedTier) — plus
	// the content-derived prompt version. A generated program is not a safer thing to get from unattested
	// weights than a sentence is, so this verb makes the same claim, to the same depth, as the other two.
	env, err := envelope.New(e.newID(), e.now(), envelope.Computation, envelope.Computed,
		envelope.Producer{Model: sess.Model.Name, Tier: sess.AttestedTier(), PromptVersion: e.prompt.Version,
			Artefact: sess.Model.Digest, Attestation: sess.Attestation()},
		[]byte(answer))
	if err != nil {
		sw.event("error", map[string]string{"error": "compute: stamping the computed envelope: " + err.Error()})
		return
	}

	// THE RECORD, before the one channel this verb has (24REC-P4). Compute emits no provisional tokens, so
	// the terminal `result` IS the delivery — recording first makes "served ⇒ recorded" hold here by the
	// same ordering the Ask/Report path uses, with no window in between.
	if rerr := record(ctx, env); rerr != nil {
		sw.event("error", map[string]string{"error": "compute: the computed answer could not be recorded, so it " +
			"is not served — an ad-hoc computation the appliance cannot account for is the one class of answer " +
			"that must never be un-auditable: " + rerr.Error()})
		return
	}

	// The one authoritative envelope. Body is the answer (output); Code is the collapsed display method,
	// never a citation. Provenance lives ONLY here — no token event carried it (none were emitted).
	sw.event("result", wireComputation{
		Kind:     string(env.Kind),
		Class:    string(env.Class),
		Producer: wireProducer(env.Producer),
		Body:     answer,
		Code:     res.Code,
	})
}

// bind resolves + ARTEFACT-VERIFIES the code model (router.Serve at the Code capability, §2.3) and binds
// it to a driveable agent.Model (provider.For). Called BEFORE the SSE stream opens so a router refusal
// becomes a non-200 refusal-to-serve. It returns the callable model and the whole SESSION — provenance is
// stamped from what was actually established, never from a name that could point elsewhere, and the roster
// row and what an ask established about it are two different sentences (router.Session.AttestedTier).
func (e *computeEngine) bind(ctx context.Context) (agent.Model, router.Session, error) {
	sess, err := e.rtr.Serve(ctx, router.Code, e.class)
	if err != nil {
		return nil, router.Session{}, fmt.Errorf("routing a code model: %w", err)
	}
	model, err := e.provider.For(ctx, sess)
	if err != nil {
		return nil, router.Session{}, fmt.Errorf("binding the model: %w", err)
	}
	return model, sess, nil
}

// generate drives the bound model through the real agent loop (agent.NewLoop/Run) and returns the
// model's proposed code — the Final of its turn. The loop is bounded; the code returned is the MODEL's,
// never fabricated by the handler. It runs after the stream is open, so a generation failure is a stream
// error event.
func (e *computeEngine) generate(ctx context.Context, model agent.Model, question string) (string, error) {
	loop, err := agent.NewLoop(model, agent.NewToolRegistry(), 4)
	if err != nil {
		return "", fmt.Errorf("constructing the agent loop: %w", err)
	}
	task := e.prompt.Text + "\n\nQuestion: " + question
	code, err := loop.Run(ctx, task)
	if err != nil {
		return "", fmt.Errorf("running the agent loop: %w", err)
	}
	if code == "" {
		return "", fmt.Errorf("the code model produced no script")
	}
	return code, nil
}

// computeRootName is the appliance-owned directory, under the run dir, that every compute run's plaintext
// lives beneath. It is a FIXED name and not a temp path because two mechanisms have to be able to NAME it
// without having seen the run that created it: the boot sweep (a crashed predecessor's leftovers) and the
// zeroize half (knowledge.ComputeHalf). A root nobody can name is a root nothing can destroy.
const computeRootName = "compute"

// computeRoot is where this appliance's compute plaintext lives. One place, derived once, so the runner,
// the sweep and the half cannot disagree about it — the 24SPILL-P14 lesson (ONE endpoint, resolved in ONE
// place) pointed at a directory instead of a URL.
func computeRoot(runDir string) string { return filepath.Join(runDir, computeRootName) }

// runDirs makes a fresh read-only corpus mount and the single writable scratch dir for one run, and a
// cleanup that DESTROYS them. Two distinct dirs so scratch is the ONLY writable path (a sibling like
// /tmp/scd_compute_escape.marker is outside it, hence denied). The corpus is empty until provisioning
// exports one — the honest cold state (REPORT HOLE H-compute-corpus).
//
// BOTH NOW LIVE UNDER THE APPLIANCE'S OWN ROOT, NOT $TMPDIR (CENSUS-TRACKB-SEAL-S1.md §4). They held
// mission-derived plaintext on the same durable device as the sealed store — measured, `/dev/disk3s5`
// `/System/Volumes/Data` for both — and `os.MkdirTemp("")` put them somewhere no sweep and no zeroize half
// could name. The move is not tidiness: it is what makes the destruction NAMEABLE.
//
// THE CLEANUP IS A SHRED AND ITS ERROR IS NOT DISCARDED. What stood here was `_ = os.RemoveAll(...)` twice
// — three defects in one line, and they are 24STAGE-P2's three exactly: no OVERWRITE (the bytes outlive the
// unlink), no report (a total failure is silent), and behind a `defer` that an abnormal exit never reaches.
// ShredStagingDir is the one hardened destruction of a directory of mission plaintext this product has;
// ComputeHalf's doc says why it is reused rather than reinvented. The third defect — the abnormal exit — is
// not fixable HERE by any means, which is why the fix is three mechanisms and not one: the boot sweep in
// main() catches what a crash left, and the zeroize half catches what a capture would otherwise keep.
func runDirs(runDir string) (runRoot, corpusDir, scratchDir string, cleanup func(), err error) {
	root := computeRoot(runDir)
	// 0o700: the run dir itself is 0o755 (it carries the address file the app reads), and this subtree is
	// not the app's business. os.MkdirTemp below creates each run dir 0o700 of its own accord.
	if err = os.MkdirAll(root, 0o700); err != nil {
		return "", "", "", nil, fmt.Errorf("compute: cannot create the compute root %s: %w", root, err)
	}
	runRoot, err = os.MkdirTemp(root, "run-")
	if err != nil {
		return "", "", "", nil, fmt.Errorf("compute: cannot create run dir under %s: %w", root, err)
	}
	corpusDir = filepath.Join(runRoot, "corpus")
	scratchDir = filepath.Join(runRoot, "scratch")
	for _, d := range []string{corpusDir, scratchDir} {
		if err = os.MkdirAll(d, 0o700); err != nil {
			// The half-built run dir is destroyed on the way out rather than unlinked: it may already
			// carry whichever of the two was created first, and this is the failure path — the one this
			// whole family keeps finding plaintext on.
			//
			// ShredOwnedRoot, not ShredStagingDir (OPEN-FINDINGS 24SPILL-P22/P23): this tree is one THIS
			// PROCESS just created, three lines up, and its only other writer will be model-generated code in
			// the jail. See knowledge.ShredOwnedRoot and gates/hostile-job/CONTRACT.md §3.5/§3.6.
			if serr := knowledge.ShredOwnedRoot(runRoot); serr != nil {
				err = errors.Join(err, serr)
			}
			return "", "", "", nil, fmt.Errorf("compute: cannot create run dirs under %s: %w", runRoot, err)
		}
	}
	return runRoot, corpusDir, scratchDir, func() {
		// ONE call over the run root. It covers the corpus and scratch dirs because they are inside it, and
		// it covers the sandbox's own l12run-* work dir — job.py, THE GENERATED CODE — because the handler
		// rebases the runner onto this same runRoot (sandbox.WithWorkBase) before running.
		//
		// THAT REBASE IS LOAD-BEARING AND IT WAS NOT HERE FIRST. Wiring alone puts the runner's base at the
		// COMPUTE ROOT, which makes l12run-* a SIBLING of this tree, not a child — so this call missed the
		// generated code entirely while this comment claimed otherwise. Caught by driving the fix rather
		// than by reading it. If the rebase is ever removed, job.py silently leaves this destruction's
		// reach and stays readable until the next boot sweep or zeroize.
		//
		// AND THE REBASE IS ONLY HALF OF WHY THE SECOND SENTENCE IS TRUE — THE OTHER HALF IS IN THE JAIL
		// (OPEN-FINDINGS 24SPILL-P18). Being inside this tree does not put job.py within reach of this call
		// if something removes it before this call runs, and for the whole of the rebase's first life
		// something did: `sandbox.Run`'s own `defer os.RemoveAll(work)` fires when RUN returns, and this
		// cleanup fires when the HANDLER returns. MEASURED: l12run-* dirs still present here, 0. So this
		// comment was correct about every run that DIED and false about every run that finished — the
		// normal path — and no sweep in the product could see the difference, because an unlinked inode has
		// no name for a filepath.Walk to find. `Run` now leaves the removal to this call whenever it was
		// given a base. TWO LINES IN TWO PACKAGES ARE WHAT MAKE THE SENTENCE ABOVE TRUE, AND REMOVING EITHER
		// ONE RESTORES THE FINDING — BUT A DIFFERENT ARM TELLS FOR EACH, WHICH IS NOT WHAT THIS COMMENT USED
		// TO SAY (OPEN-FINDINGS 24SPILL-P21, prover pass 93; gates/rest-plaintext/CONTRACT.md §9). It said
		// "only the gate holding a descriptor across this call can tell", and that is TRUE OF THE JAIL'S LINE
		// AND FALSE OF THIS ONE:
		//
		//   - the JAIL's line (sandbox.Run's conditional teardown) → G-REST-d, the EFFECT arm that holds a
		//     descriptor on job.py across the destruction. Revert that line and it FAILS, as written here.
		//   - THIS handler's line (the WithWorkBase rebase above) → G-REST-e, an AST-identity arm over THIS
		//     FILE. G-REST-d is structurally blind to it, because it calls sandbox.NewRunner() and
		//     sandbox.WithWorkBase() ITSELF: it composes the rebase, so it can only ever observe a rebased
		//     runner, whatever this handler does.
		//
		//	⭐ AN ARM THAT OBSERVES A COMPOSITION MUST NOT COMPOSE IT.
		//
		// MEASURED, both arms in ONE run, with the rebase above deleted (`runner := e.runner`, a mutation
		// that COMPILES — gates/rest-plaintext/mutants/g-rest-e-the-handler-does-not-rebase-the-jail.sh):
		// G-REST-d PASS (1.59s), G-REST-e FAIL, G-REST-a PASS, G-REST-b PASS. Before G-REST-e existed the
		// prover ran the whole exam under that mutation: 65 packages, 64 ok, and the only movement anywhere
		// was the permanently-RED A03 ledger going 14 → 15.
		//
		// AND G-REST-e IS A SOURCE ARM, WHICH IS THE HONEST BOUND ON THIS PARAGRAPH: it observes that the
		// composition is WRITTEN, never that it is REACHED at run time. The EFFECT observation of this line
		// — a real compute request driven end to end — is OWED AND UNBUILT (CONTRACT §9; it belongs to
		// G-REST-c and lands on the hardware day). Until then, deleting the rebase above is caught by a
		// parser, not by bytes.
		//
		// AND IT IS ShredOwnedRoot, WHICH IS THE THIRD LINE IN A THIRD PACKAGE THAT MAKES THE SENTENCE ABOVE
		// TRUE (OPEN-FINDINGS 24SPILL-P22 HIGH / 24SPILL-P23 MED). Being inside this tree does not put the
		// generated code within reach of this call if the JOB can make this call refuse — and it could, with
		// one `os.chmod(d, 0)` or one `mkfifo` in its own scratch: the destruction refused, this log line
		// fired, and the plaintext stayed readable until a boot sweep or a zeroize that were refusing for the
		// same reason. This tree is appliance-created and jail-written, so a mode the job set is restored and
		// litter it left is removed. See knowledge.ShredOwnedRoot; the OPERATOR's staging dir must never be
		// routed here (gates/hostile-job G-HJ-f).
		if serr := knowledge.ShredOwnedRoot(runRoot); serr != nil {
			log.Printf("scd: compute run plaintext SURVIVED its destruction at %s — the generated code and the "+
				"job's scratch are readable on durable storage until the next boot sweep or zeroize "+
				"(CENSUS-TRACKB-SEAL-S1 §4): %v", runRoot, serr)
		}
	}, nil
}

// computeLimits is the resource bound each compute run carries (docs/01 §8). Concrete but generous: a
// scripted analysis completes in well under the wall, and the RSS/output caps are the L1.2 watchdogs'
// domain — this gate proves the path goes THROUGH the jail (G-COMPd), not that it re-enforces each cap.
var computeLimits = sandbox.Limits{
	Wall:      10 * time.Second,
	MaxRSSKB:  512 * 1024, // 512 MiB
	MaxOutput: 64 * 1024,  // 64 KiB of stdout
}
