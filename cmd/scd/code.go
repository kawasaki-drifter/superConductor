package main

// The CODE verb substance — BUILD-QUEUE Q-L3.9 step 2 (docs/design/L3.9-L5.8-code-surface.md C9-C13,
// docs/07-APP-API.md "Code (L3.9 / L5.8)", gates/code/CONTRACT.md, gates/L3.9/CONTRACT.md).
//
// This file is SHARED production wiring (identical across production and //go:build gate builds —
// only the ENGINE's model differs, compute_prod.go-shaped: wireCode in code_prod.go/code_gate.go). It
// drives services/codeagent's registered tool set (C4/C5) over a session's Mirror/ChangeSet (C2/C6)
// through a bound, verified model and a bounded agent.Loop, and stamps the Code envelope (C8) — never
// the generator's own claim about kind/class. The sandbox the `run_check` tool drives is the SAME real
// L1.2 jail services/codeagent already proved contained, never a fixture (same discipline compute.go's
// own header states for its runner).
//
//   - production (//go:build !gate): code_prod.go leaves s.codeAgent == nil unless a loadout is
//     provisioned; the verb answers an honest 501 (handleVerbNotBuilt) until then.
//   - gate (SCD_BUILD_TAGS=gate, //go:build gate): code_gate.go injects a fixture agent.Model scripted
//     to the frozen 3-turn task (gates/code/CONTRACT.md D-2) behind the SAME real tool registry, the
//     SAME real jail, and the SAME envelope/record/status wiring as production.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"superconductor/api/envelope"
	"superconductor/api/prompts"
	"superconductor/core/capability"
	"superconductor/services/agent"
	"superconductor/services/codeagent"
	"superconductor/services/router"
	"superconductor/services/sandbox"
)

// codeEngine runs the register-tools -> bound-agent-loop -> record -> envelope pipeline for the CODE
// verb. nil in an unprovisioned build (honest 501); when non-nil every field is a real running
// dependency, mirroring computeEngine's own doc note.
type codeEngine struct {
	provider agent.ModelProvider
	rtr      *router.Router
	class    string
	prompt   prompts.Prompt
	runner   sandbox.Runner
	limits   sandbox.Limits
	maxSteps int

	maxMirrorBytes int64
	maxTurns       int
	forbidden      []string // appliance paths NewWorkspace must refuse (C1) — the caller's to supply
	runDir         string

	reg *capability.Registry // marks the "code" capability exercised on an honest Finished:true result

	now   func() time.Time
	newID func() string

	mu       sync.Mutex
	sessions *codeagent.Sessions
	ws       codeagent.Workspace
	session  *codeagent.Session
}

// --- the wire shapes (docs/07 "Code (L3.9/L5.8)") -----------------------------------------------------

type wireCodeWorkspace struct {
	Root   string   `json:"root"`
	Files  []string `json:"files"`
	Checks []string `json:"checks"`
}

// wireCodeResult is the Code envelope's wire rendering for the SSE terminal `result` event — the
// envelope's own fields alongside Result's, flattened (docs/07's one shape), never the raw
// envelope.Envelope struct (whose Body is opaque bytes the app is not asked to decode itself).
type wireCodeResult struct {
	ID       string                   `json:"id"`
	Time     time.Time                `json:"time"`
	Kind     string                   `json:"kind"`
	Class    string                   `json:"class"`
	Producer wireProducer             `json:"producer"`
	Session  string                   `json:"session"`
	Body     string                   `json:"body"`
	Refs     []codeagent.Ref          `json:"refs"`
	Changes  *codeagent.ChangeSetView `json:"change_set"`
	Checks   []codeagent.CheckSummary `json:"checks"`
	Finished bool                     `json:"finished"`
	Reason   string                   `json:"reason"`
}

// codeStage is the closed stage vocabulary a `stage` event may carry (docs/07, gates/code G-CODEb) —
// never the model's own free text.
type codeStage string

const (
	stagePlanning codeStage = "planning"
	stageReading  codeStage = "reading"
	stageEditing  codeStage = "editing"
	stageChecking codeStage = "checking"
	stageResult   codeStage = "result"
)

func (s *sseWriter) codeStage(st codeStage) {
	s.event("stage", map[string]string{"stage": string(st)})
}

// --- handlers (run behind s.product; the per-run token is already checked) ----------------------------

func (s *server) handleCodeWorkspace(w http.ResponseWriter, r *http.Request) {
	if s.codeAgent == nil {
		s.handleVerbNotBuilt(w, r)
		return
	}
	var req struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "code: malformed request body (docs/07: {path})", http.StatusBadRequest)
		return
	}
	resp, err := s.codeAgent.openWorkspace(req.Path)
	if err != nil {
		http.Error(w, "code: "+err.Error(), http.StatusUnprocessableEntity)
		return
	}
	writeJSON(w, resp)
}

func (s *server) handleCodeTask(w http.ResponseWriter, r *http.Request) {
	if s.codeAgent == nil {
		s.handleVerbNotBuilt(w, r)
		return
	}
	var req struct {
		Task string `json:"task"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "code: malformed request body (docs/07: {task})", http.StatusBadRequest)
		return
	}
	s.codeAgent.streamTask(w, r, req.Task, s.recordEnvelope)
}

func (s *server) handleCodeClose(w http.ResponseWriter, r *http.Request) {
	if s.codeAgent == nil {
		s.handleVerbNotBuilt(w, r)
		return
	}
	s.codeAgent.closeSession()
	w.WriteHeader(http.StatusNoContent)
}

// --- the engine ----------------------------------------------------------------------------------------

// openWorkspace registers ws as the one open workspace+session (C1, C13), closing any session already
// open — "registering a new folder closes any open session" (docs/07).
func (e *codeEngine) openWorkspace(path string) (wireCodeWorkspace, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.session != nil {
		_ = e.sessions.Close(e.session)
		e.session = nil
	}

	ws, err := codeagent.NewWorkspace(path, e.forbidden)
	if err != nil {
		return wireCodeWorkspace{}, fmt.Errorf("registering the workspace: %w", err)
	}
	base, err := os.MkdirTemp(e.codeRoot(), "mirror-")
	if err != nil {
		return wireCodeWorkspace{}, fmt.Errorf("preparing the session mirror: %w", err)
	}
	sess, err := e.sessions.Open(ws, base, e.maxMirrorBytes, e.maxTurns)
	if err != nil {
		return wireCodeWorkspace{}, fmt.Errorf("opening the session: %w", err)
	}
	e.ws = ws
	e.session = sess

	files, err := codeagent.DigestTree(sess.Mirror().Root())
	if err != nil {
		return wireCodeWorkspace{}, fmt.Errorf("listing the workspace: %w", err)
	}
	paths := make([]string, 0, len(files))
	for rel := range files {
		paths = append(paths, rel)
	}
	checks := []string{string(codeagent.PythonSyntax), string(codeagent.PythonUnittest), string(codeagent.PythonRun)}
	return wireCodeWorkspace{Root: ws.Root(), Files: paths, Checks: checks}, nil
}

func (e *codeEngine) closeSession() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.session != nil {
		_ = e.sessions.Close(e.session)
		e.session = nil
	}
}

// codeRootName mirrors computeRootName's reasoning: a FIXED, nameable directory under the run dir so a
// boot sweep / zeroize can find every session mirror this appliance ever created, never a bare
// os.TempDir() path nothing durable can enumerate (CENSUS-TRACKB-SEAL-S1 §4's argument, reused).
const codeRootName = "code"

func (e *codeEngine) codeRoot() string {
	root := filepath.Join(e.runDir, codeRootName)
	_ = os.MkdirAll(root, 0o700)
	return root
}

// bind resolves + artefact-verifies the code model (router.Serve at the Code capability) and binds it
// to a driveable agent.Model — BEFORE the SSE stream opens, so a router refusal is a non-200
// refusal-to-serve (C11, G-CODEd), never a 200 that then errors mid-stream.
func (e *codeEngine) bind(ctx context.Context) (agent.Model, router.Session, error) {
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

// streamTask runs one bounded agent.Loop turn over the open session's registered tools and streams
// exactly one authoritative terminal event (C10, C11): `stage`/`tool` events (never a `token` event —
// the laundering rule B6 already applies to Ask/Report, restated here for a new verb), then one
// `result` or one `error`.
//
// It records the terminal envelope BEFORE serving it (C9, the 24REC-P4 shape, reused): a record append
// that fails serves nothing, the same ordering compute.go's own streamComputation already follows.
func (e *codeEngine) streamTask(w http.ResponseWriter, r *http.Request, task string, record recordFunc) {
	ctx := r.Context()

	e.mu.Lock()
	session := e.session
	ws := e.ws
	e.mu.Unlock()
	if session == nil {
		http.Error(w, "code: no workspace is registered — POST /v1/code/workspace first", http.StatusUnprocessableEntity)
		return
	}

	model, sess, err := e.bind(ctx)
	if err != nil {
		http.Error(w, "code: cannot serve a verified code model: "+err.Error(), http.StatusServiceUnavailable)
		return
	}

	sw, ok := newSSEWriter(w)
	if !ok {
		http.Error(w, "code: streaming unsupported", http.StatusInternalServerError)
		return
	}
	sw.codeStage(stagePlanning)

	var checks []codeagent.CheckSummary
	emit := func(ev codeagent.ToolEvent) {
		sw.codeStage(stageOf(ev.Tool))
		sw.event("tool", ev)
		if ev.Tool == "run_check" {
			checks = append(checks, codeagent.NewCheckSummary(codeagent.CheckID(""), ev.Outcome, ev.Outcome))
		}
	}

	reg := agent.NewToolRegistry()
	mirror := session.Mirror()
	changes := session.ChangeSet()
	if err := codeagent.RegisterTools(reg, ws, mirror, changes, e.runner, e.limits, emit); err != nil {
		sw.event("error", map[string]string{"error": "code: wiring the tool registry: " + err.Error()})
		return
	}

	loop, err := agent.NewLoop(model, reg, e.maxSteps)
	if err != nil {
		sw.event("error", map[string]string{"error": "code: constructing the agent loop: " + err.Error()})
		return
	}

	result := codeagent.Result{}
	text, runErr := loop.Run(ctx, e.prompt.Text+"\n\nTask: "+task)
	if runErr != nil {
		// The honest incomplete terminal (C11): a bounded loop that did not reach Final is a RESULT,
		// never an SSE `error` event and never an empty body (docs/07).
		result.Finished = false
		result.Reason = runErr.Error()
	} else {
		result.Finished = true
		result.Text = text
	}

	if files, ferr := changes.Files(mirror); ferr == nil && len(files) > 0 {
		id, iderr := changes.ID(mirror)
		if iderr != nil {
			sw.event("error", map[string]string{"error": "code: deriving change-set id: " + iderr.Error()})
			return
		}
		result.ChangeSet = &codeagent.ChangeSetView{ID: id, Files: files}
	}
	result.Checks = checks

	env, err := codeagent.NewEnvelope(e.newID(), e.now(),
		envelope.Producer{Model: sess.Model.Name, Tier: sess.AttestedTier(), PromptVersion: e.prompt.Version,
			Artefact: sess.Model.Digest, Attestation: sess.Attestation()},
		result)
	if err != nil {
		sw.event("error", map[string]string{"error": "code: stamping the code envelope: " + err.Error()})
		return
	}

	// Re-check the session this task ran against is still the CURRENT one (H-code-f,
	// gates/code/CONTRACT.md): `session` was captured under e.mu before this call did any work; if
	// openWorkspace/closeSession replaced or ended it while the task was in flight, the result above
	// is for a workspace this engine no longer serves and must not be recorded or presented as an
	// ordinary success — G-L39-C13d already stops the stale write from landing, this stops the
	// resulting (now-failed or stale) turn from being recorded/served as if nothing happened.
	e.mu.Lock()
	superseded := e.session != session
	e.mu.Unlock()
	if superseded {
		sw.event("error", map[string]string{"error": "code: the workspace session ended or was replaced " +
			"while this task was running — the result is discarded, not recorded or served"})
		return
	}

	// THE RECORD, before the one channel this verb has (C9, 24REC-P4).
	if rerr := record(ctx, env); rerr != nil {
		sw.event("error", map[string]string{"error": "code: the result could not be recorded, so it is " +
			"not served: " + rerr.Error()})
		return
	}

	if result.Finished && e.reg != nil {
		// Marks the "code" capability exercised — only an honest Finished:true completion counts
		// (docs/04 #14: "it executed" is not "it worked"). The handler is a trivial always-succeeding
		// no-op; the real work already happened above.
		_, _ = e.reg.Invoke(ctx, "code", nil)
	}

	sw.codeStage(stageResult)
	sw.event("result", wireCodeResult{
		ID: env.ID, Time: env.Time, Kind: string(env.Kind), Class: string(env.Class),
		Producer: wireProducer(env.Producer), Session: "", Body: result.Text, Refs: result.Refs,
		Changes: result.ChangeSet, Checks: result.Checks, Finished: result.Finished, Reason: result.Reason,
	})
}

// stageOf maps a completed tool's name to the closed stage vocabulary (G-CODEb) — never the tool
// name itself, which is carried separately on the `tool` event.
func stageOf(tool string) codeStage {
	switch tool {
	case "list", "read", "search":
		return stageReading
	case "edit":
		return stageEditing
	case "run_check":
		return stageChecking
	default:
		return stagePlanning
	}
}

// codeLimits bounds every run_check call the CODE verb's tool registry drives (C7's own obligation,
// applied here exactly as computeLimits applies it for COMPUTE).
var codeLimits = sandbox.Limits{
	Wall:      10 * time.Second,
	MaxRSSKB:  512 * 1024,
	MaxOutput: 64 * 1024,
}

const (
	codeMaxMirrorBytes = int64(256 << 20) // 256 MiB — generous for a source workspace, still a real cap (C2)
	codeMaxTurns       = 50               // capped turn history (C13)
	codeMaxSteps       = 8                // the agent loop's own bound (C11) — the fixture script needs 3
)

// applianceForbiddenPaths is the caller-supplied forbidden set NewWorkspace's registration refuses
// (C1): the run dir (status ledger, session mirrors), the provisioned loadout path, and the operator's
// own appliance config directory. This list is a provisional first cut, named here rather than hidden
// — the CONTRACT names the run dir/store/loadout/app-bundle/~/.superconductor as the caller's to know;
// the store path and app bundle path are not reachable from this wiring seam today (see REPORT's HOLES).
func applianceForbiddenPaths(runDir, loadoutPath string) []string {
	forbidden := []string{runDir}
	if loadoutPath != "" {
		forbidden = append(forbidden, loadoutPath)
	}
	if home, err := os.UserHomeDir(); err == nil {
		forbidden = append(forbidden, filepath.Join(home, ".superconductor"))
	}
	return forbidden
}

// registerCodeCapability registers the "code" capability's own trivial, always-succeeding handler —
// the real work happens in streamTask; this handler exists only so capability.Registry.Invoke can mark
// it exercised (C12, /v1/status) on an honest Finished:true completion. Registered once, regardless of
// whether a loadout is provisioned, so /v1/status reports "code":"never-fired" rather than omitting the
// key entirely — the same "absence is the only honest representation of absence" rule applied to a
// capability NAME rather than to its wiring.
func registerCodeCapability(reg *capability.Registry) error {
	c, err := capability.New("code", func(context.Context, []byte) ([]byte, error) {
		return nil, nil
	})
	if err != nil {
		return err
	}
	return reg.Register(c)
}
