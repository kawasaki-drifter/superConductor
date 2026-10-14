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
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"superconductor/api/envelope"
	"superconductor/api/prompts"
	"superconductor/core/capability"
	"superconductor/services/agent"
	"superconductor/services/codeagent"
	"superconductor/services/guard"
	"superconductor/services/router"
	"superconductor/services/sandbox"
)

// codeEngine runs the register-tools -> bound-agent-loop -> record -> envelope pipeline for the CODE
// verb. nil in an unprovisioned build (honest 501); when non-nil every field is a real running
// dependency, mirroring computeEngine's own doc note.
type codeEngine struct {
	provider agent.ModelProvider
	// codeProvider is D-16's (`D-C7`, `24CODE-P46`) per-task Code-bound provider factory: nil in the
	// //go:build gate composition (code_gate.go's provider field is already a complete, tool-agnostic
	// fixture), set in the LIVE composition (code_prod.go) to construct
	// `inference.NewOllamaCodeProvider(endpoint, tools)` fresh for each streamTask call, since the tool
	// set differs by session and D-16 binds it at construction, never per Turn. See bindCode.
	codeProvider func(tools *agent.ToolRegistry) (agent.ModelProvider, error)
	rtr          *router.Router
	class        string
	prompt       prompts.Prompt
	runner       sandbox.Runner
	limits       sandbox.Limits
	maxSteps     int

	maxMirrorBytes int64
	maxTurns       int
	forbidden      []string // appliance paths NewWorkspace must refuse (C1) — the caller's to supply
	runDir         string

	reg *capability.Registry // marks the "code" capability exercised on an honest Finished:true result

	now   func() time.Time
	newID func() string

	// readWorkspaceFile is D-4 (gates/code/CONTRACT.md Amendment round 8, 24CODE-P14/24CODE-P15 ruling
	// 1): the one seam apply's capture-after-write read and revert's staleness read call instead of
	// os.ReadFile directly, so a //go:build gate build can pause a specific file read without touching
	// this file. The LIVE composition (code_prod.go) sets this to plain os.ReadFile.
	readWorkspaceFile func(string) ([]byte, error)

	// record is D-9 (gates/code/CONTRACT.md Amendment round 12, 24CODE-P17): the one seam apply,
	// revert and streamTask hand their completed envelope to instead of taking a recordFunc per call —
	// so a //go:build gate build can pause or fail one named record append without a call-site change
	// in this file. The LIVE composition (code_prod.go) sets this to s.recordEnvelope directly.
	record recordFunc

	// checkAnnouncePause is D-12 (gates/code/CONTRACT.md Amendment round 18, 24CODE-P32/24CODE-P33):
	// called unconditionally from runTaskCheck at the exact textual point between its supersede check
	// and its taskCheckRunning announcement, both now inside the same actMu span — so a //go:build gate
	// build can pause exactly there (driving G-CODEah) without a call-site change in this file. The
	// LIVE composition (code_prod.go) sets this to a no-op.
	checkAnnouncePause func()

	// zeroizeShredPause is D-13 (gates/code/CONTRACT.md Amendment round 23, 24CODE-P37/D-C5): called
	// unconditionally from main.go's shredEffect, at the exact point after the code-mirror half's real
	// Destroy() has returned but before its Gone() walk runs — actMu is held across exactly that span
	// (D-18 below narrows it to only this half; see main.go's own wiring) — so a //go:build gate build
	// can pause exactly there (driving G-CODEaj) without a call-site change outside main.go. The LIVE
	// composition (code_prod.go) sets this to a no-op.
	zeroizeShredPause func()

	// zeroizeStagingPause is D-18's (gates/code/CONTRACT.md Amendment round 32/r66, 24CODE-P41, D-C8)
	// own lever, the sixth in this family: called unconditionally from main.go's zeroize composition,
	// wrapping the STAGING half's Gone (knowledge.StagingHalf, only present when a staging dir is
	// configured) — at the identical relative placement zeroizeShredPause uses for the code-mirror half,
	// after that half's own Destroy() has returned but before its Gone() walk runs. Unlike
	// zeroizeShredPause, actMu is NOT held here (narrowed to the code-mirror half alone, obligation 1) —
	// the `zeroizing` flag below is what a concurrent openWorkspace refuses on during this half instead.
	// The LIVE composition (code_prod.go) sets this to a no-op.
	zeroizeStagingPause func()

	// actMu is D-6 (gates/code/CONTRACT.md Amendment round 9, 24CODE-P16 ruling 1): apply and revert
	// hold it from their session check through their last effect (folder write, record append,
	// e.applies insert/delete); openWorkspace and closeSession hold it for their whole body too — so
	// a workspace registration or close never completes while an apply or revert is mid-flight, and
	// the reverse (an apply/revert starting mid-reopen) cannot happen either. Acquired BEFORE mu in
	// every one of these four functions, never the reverse, so the two mutexes never deadlock.
	actMu sync.Mutex

	// taskRunning is D-8 (gates/code/CONTRACT.md Amendment round 11, 24CODE-P22 ruling (iii)): set and
	// cleared under actMu only. apply/revert check it at the top of their actMu-held span and refuse
	// errCodeTaskRunning immediately if set, never reaching the change-set-id check or the write.
	// streamTask does not hold actMu for its whole body (a task runs for minutes; D-6 already refuses
	// to make apply/revert wait that long) — instead it acquires actMu twice, briefly: once at the very
	// top to check-and-set this flag (refusing the same way if already set), once more on every exit
	// path (via defer) to clear it. Because the three actors' checks and the two mutations all happen
	// under the SAME mutex, whichever reaches actMu first wins and the other two cannot observe a state
	// the first has not yet committed — the "one writer at a time" exclusion 24CODE-P22 ruled.
	taskRunning bool

	// checkRunning is D-10 (gates/code/CONTRACT.md Amendment round 13, 24CODE-P24 ruling): the
	// exclusion's fourth member, same mechanism as taskRunning, not a fourth one. runCheck sets it
	// (check-and-set under actMu, refusing errCodeTaskRunning/errCodeCheckRunning immediately if either
	// is already set) before the real sandboxed run and clears it via defer when the run ends — never
	// held for the run's whole duration under actMu itself (that would make apply/revert/streamTask
	// block for as long as the check runs; 24CODE-P24 ruled refuse, not wait). apply/revert/streamTask's
	// own existing taskRunning checks gain a sibling check against this flag, in both directions.
	checkRunning bool

	// checkDone is runCheck's own done-channel sibling to checkRunning: created (under actMu) when
	// checkRunning is set true, closed when runCheck's own defer clears it. G-CODEaf's own ordinary
	// close/openWorkspace keep refusing on checkRunning outright (frozen) and never read this; only the
	// zeroize ending path below (G-CODEag, 24CODE-P28) needs a channel to WAIT on rather than refuse.
	checkDone chan struct{}

	// taskCheckRunning/taskCheckDone (G-CODEag, 24CODE-P28, D-C2) are checkRunning/checkDone's sibling
	// for a TASK's own run_check tool call: true, with a fresh channel, only around the real sandboxed
	// subprocess runTaskCheck drives — not the whole task turn's span, which taskRunning above already
	// covers. Set/cleared under actMu by runTaskCheck itself. Lets an ending closer (closeSession,
	// openWorkspace, the zeroize path) WAIT for that real subprocess to exit rather than refusing it
	// (refusing would reopen G-CODEp, which requires close/a new workspace to succeed while a task sits
	// paused) or racing it (24CODE-P27's own hazard one level down).
	taskCheckRunning bool
	taskCheckDone    chan struct{}

	// zeroizing is D-18 (gates/code/CONTRACT.md Amendment round 32/r66, 24CODE-P41, D-C8): set true
	// (under actMu) before endSessionForZeroize's own teardown runs, cleared (under actMu, via
	// main.go's shredEffect defer) only after cryptoshred.Shred(shredHalves...) has fully returned.
	// This is what makes it SAFE to narrow actMu's span to the code-mirror half alone (obligation 1):
	// during the sealed/staging/compute halves, actMu is free, but openWorkspace's very first check
	// (before checkRunning/taskCheckRunning) is this flag, so a concurrent registration still refuses
	// rather than racing a root that is about to be shredded a few halves later.
	zeroizing bool

	// endingDone (G-CODEag, 24CODE-P28) is non-nil for exactly as long as a closer is between marking
	// this session ending and finishing its own teardown. runTaskCheck, once the real subprocess it
	// wrapped exits, waits on this (if set) before returning control to the agent loop — so the loop's
	// NEXT step (another tool call, or streamTask's own superseded re-check) never races the teardown
	// it is ending into; by the time it runs, the teardown has already landed. Closers release actMu
	// while THEY wait on taskCheckDone/checkDone (the named hazard: the finishing jail's own wrapper
	// needs actMu to clear its own flag) and only re-acquire it to finish and signal this.
	endingDone chan struct{}

	mu        sync.Mutex
	sessions  *codeagent.Sessions
	ws        codeagent.Workspace
	session   *codeagent.Session
	sessionID string // D-3 (gates/code/CONTRACT.md Amendment 2026-10-12): minted at openWorkspace,
	// cleared alongside the session it names. The one identity every one of the five routes below
	// checks a request's `session`/`apply_id` against before acting.
	applies map[string]codeApplyRecord // apply_id -> what was applied, same lifetime as the session
}

// codeApplyRecord pairs the package's codeagent.ApplyRecord with the bytes it ACTUALLY wrote, captured
// immediately after Apply returns. services/codeagent.ApplyRecord's own doc comment (and
// gates/L3.9/CONTRACT.md's Revert row) describe a byte-mismatch refusal — "refusing ... if the
// workspace's current bytes at any applied path no longer match what Apply itself wrote" — that
// Revert's own frozen implementation does not perform (it only os.Stats for existence, never compares
// content: ApplyRecord's unexported `before` field is PRE-apply bytes only, with no "after" counterpart
// to check against). Recorded as a HOLE for the reviewer against gates/L3.9 (not fixed there — frozen,
// reviewer-owned); this wiring layer performs the equivalent check itself, BEFORE ever calling
// codeagent.Revert, so G-CODEl's behavior ("a second concurrent edit after apply is itself refused") is
// correct end to end regardless of which layer ends up owning the check permanently.
type codeApplyRecord struct {
	rec           codeagent.ApplyRecord
	before        map[string][]byte // path -> the exact bytes present immediately BEFORE Apply wrote
	beforeExisted map[string]bool   // path -> whether `before[path]` is real content vs. "did not exist"
	after         map[string][]byte // path -> the exact bytes Apply wrote there
	afterExisted  map[string]bool   // path -> whether `after[path]` is real content vs. "Apply deleted it"
	session       string            // the sessionID this apply ran under (24CODE-P12, G-CODEq) — stamped only
	// at the insert step below, under e.mu, after re-confirming that session is still e.session; never
	// read back by revert today (revert's own lookup is already scoped by e.applies being replaced
	// wholesale at openWorkspace/closeSession), but recorded so the record itself names its own
	// provenance rather than relying solely on the insert-time check having run correctly.
	changeSetID string // the change-set id this apply applied (G-CODEw's own LINK field) — carried so
	// revert's own record row can name the same id without re-deriving it from a ChangeSet this
	// wiring layer no longer necessarily has a live handle on by the time revert runs.
}

// readOptionalFile reads path through read, returning existed=false (never an error) for a path
// that does not exist — the one ambiguity-free way to tell "empty file" from "no file" that this
// unit's before/after digest bookkeeping (G-CODEw, D-7) depends on; a nil-slice sentinel convention
// could not distinguish the two cases for a real zero-byte file.
func readOptionalFile(read func(string) ([]byte, error), path string) (data []byte, existed bool, err error) {
	data, err = read(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return data, true, nil
}

// codeDigestPtr is D-7's own digest convention (readRefFromMirror's SHA-256, hex) as a *string —
// docs/07: "null for a side where the file does not exist."
func codeDigestPtr(data []byte, existed bool) *string {
	if !existed {
		return nil
	}
	sum := sha256.Sum256(data)
	s := hex.EncodeToString(sum[:])
	return &s
}

// codeRecordFile is one file row of an apply/revert record (D-7, docs/07's amended shape).
type codeRecordFile struct {
	Path         string  `json:"path"`
	BeforeDigest *string `json:"before_digest"`
	AfterDigest  *string `json:"after_digest"`
}

// codeActRecord is the body of the one `computation` envelope apply/revert each append before
// answering (C9, D-7, 24CODE-P16 ruling 2, H-code-g discharge): docs/07's
// `{act, session, apply_id, change_set, files[], refused[]}`.
type codeActRecord struct {
	Act       string             `json:"act"`
	Session   string             `json:"session"`
	ApplyID   string             `json:"apply_id"`
	ChangeSet string             `json:"change_set"`
	Files     []codeRecordFile   `json:"files"`
	Refused   []wireApplyRefusal `json:"refused"`
}

// recordCodeAct stamps and appends codeActRecord as a computation/computed envelope, the SAME
// producer-tier convention runCheck's own operator-direct computed envelope already uses — never a
// draft, never attributed to the code model itself (D-7: this is wiring-layer bookkeeping, not a
// model claim).
func (e *codeEngine) recordCodeAct(ctx context.Context, body codeActRecord) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("code: marshaling the %s record: %w", body.Act, err)
	}
	env, err := envelope.New(e.newID(), e.now(), envelope.Computation, envelope.Computed,
		envelope.Producer{Model: "codeagent." + body.Act, Tier: router.TierUnattested}, raw)
	if err != nil {
		return fmt.Errorf("code: stamping the %s record envelope: %w", body.Act, err)
	}
	return e.record(ctx, env)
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

// --- the five routes' wire shapes (docs/07 "Code (L3.9/L5.8)", gates/code/CONTRACT.md Amendment
// 2026-10-12) ------------------------------------------------------------------------------------------

// wireCodeStatus is GET /v1/code's response. Session is *string (never a plain string) because
// docs/07 names it "null or the open session id" (D-3) — a plain string would collapse "no session"
// to "" indistinguishably from a session literally named "".
type wireCodeStatus struct {
	Serving   bool               `json:"serving"`
	Model     string             `json:"model"`
	Workspace *wireCodeWorkspace `json:"workspace"`
	Session   *string            `json:"session"`
}

// wireCheckResult is POST /v1/code/check's response — a computed envelope (docs/07), independent of
// the Code envelope's own kind/class (it is never `code`/`inferred`: an operator-direct check is
// `computation`/`computed`, the same class a sandboxed run always stamps, C7).
type wireCheckResult struct {
	ID       string       `json:"id"`
	Time     time.Time    `json:"time"`
	Kind     string       `json:"kind"`
	Class    string       `json:"class"`
	Producer wireProducer `json:"producer"`
	CheckID  string       `json:"check_id"`
	Outcome  string       `json:"outcome"`
	Body     string       `json:"body"`
}

// wireCodeFile is GET /v1/code/file's response — the file pane (docs/07): paged, root-confined,
// digest-identified content from either side of the apply boundary.
type wireCodeFile struct {
	Path   string   `json:"path"`
	Side   string   `json:"side"`
	Digest string   `json:"digest"`
	From   int      `json:"from"`
	Lines  []string `json:"lines"`
}

// wireApplyResult is POST /v1/code/apply's AND POST /v1/code/revert's response — docs/07: "the same
// shape as apply." Refused mirrors codeagent.ApplyRefusal verbatim (gates/L3.9 C6, frozen) with the
// wire's own lowercase field names — the HTTP layer's job is to carry that struct onto the wire
// unchanged, never to invent a second reason set (CONTRACT.md Amendment 2026-10-12).
type wireApplyResult struct {
	ApplyID string             `json:"apply_id"`
	Applied []string           `json:"applied"`
	Refused []wireApplyRefusal `json:"refused"`
}

type wireApplyRefusal struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

// wireCheckOutcome maps sandbox.Outcome's five-member closed set onto docs/07's three-member wire
// enum (passed|failed|limit): OK is the only passing outcome; a resource-bound kill (Timeout/OOM) is
// `limit`; a denied operation or a raised error is `failed` — neither is a resource bound, both are
// the run ending badly rather than running out of budget.
func wireCheckOutcome(o sandbox.Outcome) string {
	switch o {
	case sandbox.OK:
		return "passed"
	case sandbox.Timeout, sandbox.OOM:
		return "limit"
	default:
		return "failed"
	}
}

func nonNilStrings(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

func toWireRefusals(in []codeagent.ApplyRefusal) []wireApplyRefusal {
	out := make([]wireApplyRefusal, 0, len(in))
	for _, r := range in {
		out = append(out, wireApplyRefusal{Path: r.Path, Reason: r.Reason})
	}
	return out
}

// --- handlers (run behind s.product; the per-run token is already checked) ----------------------------

// handleCodeStatus is GET /v1/code (docs/07, S1: "what the Code surface may draw").
func (s *server) handleCodeStatus(w http.ResponseWriter, r *http.Request) {
	if s.codeAgent == nil {
		s.handleVerbNotBuilt(w, r)
		return
	}
	writeJSON(w, s.codeAgent.status(r.Context()))
}

// handleCodeCheck is POST /v1/code/check — an operator-started check (C7), reaching the SAME real
// jail run_check already proved contained, a second way in.
func (s *server) handleCodeCheck(w http.ResponseWriter, r *http.Request) {
	if s.codeAgent == nil {
		s.handleVerbNotBuilt(w, r)
		return
	}
	var req struct {
		Session string `json:"session"`
		CheckID string `json:"check_id"`
		Target  string `json:"target"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "code: malformed request body (docs/07: {session, check_id, target?})", http.StatusBadRequest)
		return
	}
	resp, err := s.codeAgent.runCheck(r.Context(), req.Session, req.CheckID, req.Target)
	if err != nil {
		if errors.Is(err, errCodeTaskRunning) {
			writeCodeTaskRunningRefusal(w)
			return
		}
		if errors.Is(err, errCodeCheckRunning) {
			writeCodeCheckRunningRefusal(w)
			return
		}
		http.Error(w, "code: "+err.Error(), http.StatusUnprocessableEntity)
		return
	}
	writeJSON(w, resp)
}

// handleCodeFile is GET /v1/code/file — the file pane (C1, C2): root-confined, paged, never the whole
// of a large file.
func (s *server) handleCodeFile(w http.ResponseWriter, r *http.Request) {
	if s.codeAgent == nil {
		s.handleVerbNotBuilt(w, r)
		return
	}
	q := r.URL.Query()
	from, _ := strconv.Atoi(q.Get("from"))
	count, _ := strconv.Atoi(q.Get("count"))
	resp, err := s.codeAgent.readFile(r.Context(), q.Get("session"), q.Get("path"), q.Get("side"), from, count)
	if err != nil {
		http.Error(w, "code: "+err.Error(), http.StatusUnprocessableEntity)
		return
	}
	writeJSON(w, resp)
}

// handleCodeApply is POST /v1/code/apply — the operator's act (C6). Recorded before it answers is
// H-code-g (gates/code/CONTRACT.md), named there as an open hole: the record's apply row shape is not
// named anywhere in docs/ yet, so this does not yet append to the record.
func (s *server) handleCodeApply(w http.ResponseWriter, r *http.Request) {
	if s.codeAgent == nil {
		s.handleVerbNotBuilt(w, r)
		return
	}
	var req struct {
		Session   string   `json:"session"`
		ChangeSet string   `json:"change_set"`
		Files     []string `json:"files"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "code: malformed request body (docs/07: {session, change_set, files[]})", http.StatusBadRequest)
		return
	}
	resp, err := s.codeAgent.apply(r.Context(), req.Session, req.ChangeSet, req.Files)
	if err != nil {
		if errors.Is(err, errCodeTaskRunning) {
			writeCodeTaskRunningRefusal(w)
			return
		}
		if errors.Is(err, errCodeCheckRunning) {
			writeCodeCheckRunningRefusal(w)
			return
		}
		http.Error(w, "code: "+err.Error(), http.StatusUnprocessableEntity)
		return
	}
	writeJSON(w, resp)
}

// handleCodeRevert is POST /v1/code/revert — undo an apply while the session is open (C6).
func (s *server) handleCodeRevert(w http.ResponseWriter, r *http.Request) {
	if s.codeAgent == nil {
		s.handleVerbNotBuilt(w, r)
		return
	}
	var req struct {
		ApplyID string `json:"apply_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "code: malformed request body (docs/07: {apply_id})", http.StatusBadRequest)
		return
	}
	resp, err := s.codeAgent.revert(r.Context(), req.ApplyID)
	if err != nil {
		if errors.Is(err, errCodeTaskRunning) {
			writeCodeTaskRunningRefusal(w)
			return
		}
		if errors.Is(err, errCodeCheckRunning) {
			writeCodeCheckRunningRefusal(w)
			return
		}
		http.Error(w, "code: "+err.Error(), http.StatusUnprocessableEntity)
		return
	}
	writeJSON(w, resp)
}

func (s *server) handleCodeWorkspace(w http.ResponseWriter, r *http.Request) {
	if s.codeAgent == nil {
		s.handleVerbNotBuilt(w, r)
		return
	}
	var req struct {
		Path       string `json:"path"`
		Supersedes string `json:"supersedes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "code: malformed request body (docs/07: {path})", http.StatusBadRequest)
		return
	}
	resp, err := s.codeAgent.openWorkspace(req.Path, req.Supersedes)
	if err != nil {
		if errors.Is(err, errCodeCheckRunning) {
			writeCodeCheckRunningRefusal(w)
			return
		}
		if errors.Is(err, errCodeZeroizing) {
			writeCodeZeroizingRefusal(w)
			return
		}
		writeCodeWorkspaceRefusal(w, err)
		return
	}
	writeJSON(w, resp)
}

// wireWorkspaceRefusal is POST /v1/code/workspace's 422 body (docs/07 rev 4, 24CODE-P10a):
// {error, refusal}, refusal a CLOSED code — appliance-path · not-a-directory · over-cap — so a gate
// or the surface can tell the three refusals apart mechanically, never by parsing `error`'s prose.
// Distinct from wireApplyRefusal's {path, reason}: apply/revert's refusal is per-FILE, this one is
// for the single path the whole workspace call named.
type wireWorkspaceRefusal struct {
	Error   string `json:"error"`
	Refusal string `json:"refusal"`
}

// writeCodeWorkspaceRefusal answers a workspace registration error with its closed refusal code.
// codeagent.NewWorkspace/NewMirror wrap ErrAppliancePath/ErrNotADirectory/ErrOverCap with %w
// specifically so errors.Is sees through openWorkspace's own "registering the workspace: %w" /
// "opening the session: %w" wraps.
func writeCodeWorkspaceRefusal(w http.ResponseWriter, err error) {
	refusal := ""
	switch {
	case errors.Is(err, codeagent.ErrAppliancePath):
		refusal = "appliance-path"
	case errors.Is(err, codeagent.ErrNotADirectory):
		refusal = "not-a-directory"
	case errors.Is(err, codeagent.ErrOverCap):
		refusal = "over-cap"
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnprocessableEntity)
	_ = json.NewEncoder(w).Encode(wireWorkspaceRefusal{Error: "code: " + err.Error(), Refusal: refusal})
}

// writeCodeTaskRunningRefusal is the 409 docs/07's "one writer at a time" amendment names for
// /v1/code/task, /v1/code/apply and /v1/code/revert while a task is in flight (D-8). Reuses
// wireWorkspaceRefusal's {error, refusal} shape verbatim (docs/07 names it as the same shape) rather
// than inventing a parallel type.
func writeCodeTaskRunningRefusal(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(wireWorkspaceRefusal{Error: errCodeTaskRunning.Error(), Refusal: "task-running"})
}

// writeCodeCheckRunningRefusal is D-10's (gates/code/CONTRACT.md Amendment round 13, 24CODE-P24) 409
// for /v1/code/task, /v1/code/apply, /v1/code/revert and a second /v1/code/check while an operator-
// started check is in flight. Reuses wireWorkspaceRefusal's {error, refusal} shape, same as
// writeCodeTaskRunningRefusal.
func writeCodeCheckRunningRefusal(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(wireWorkspaceRefusal{Error: errCodeCheckRunning.Error(), Refusal: "check-running"})
}

// writeCodeZeroizingRefusal is D-18's (gates/code/CONTRACT.md Amendment round 32/r66, 24CODE-P41,
// D-C8) 503 for /v1/code/workspace while an operator zeroize is in progress. 503, not 409: this is not
// "retry once the other actor finishes" — the session this call would have superseded is already gone
// and will not come back.
func writeCodeZeroizingRefusal(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusServiceUnavailable)
	_ = json.NewEncoder(w).Encode(wireWorkspaceRefusal{Error: errCodeZeroizing.Error(), Refusal: "zeroize-in-progress"})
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
	s.codeAgent.streamTask(w, r, req.Task)
}

func (s *server) handleCodeClose(w http.ResponseWriter, r *http.Request) {
	if s.codeAgent == nil {
		s.handleVerbNotBuilt(w, r)
		return
	}
	var req struct {
		Session string `json:"session"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "code: malformed request body (docs/07: {session})", http.StatusBadRequest)
		return
	}
	if err := s.codeAgent.closeSession(req.Session); err != nil {
		if errors.Is(err, errCodeCheckRunning) {
			writeCodeCheckRunningRefusal(w)
			return
		}
		http.Error(w, "code: "+err.Error(), http.StatusUnprocessableEntity)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- the engine ----------------------------------------------------------------------------------------

// openWorkspace registers ws as the one open workspace+session (C1, C13), closing any session already
// open — "registering a new folder closes any open session" (docs/07). D-3 extended (G-CODEai,
// 24CODE-P34/P35, total per D-C4's corrected ruling): supersedes must name the CURRENTLY open session
// while one is open — ABSENT/empty is refused exactly like a wrong name, not tolerated — or be empty
// while none is open. D-C3 ruled the rule total; D-C4 (ops/conductor/DECISIONS-LOG.md) corrected D-C3's
// own site count (an order of magnitude short — 33/58 TestCode subtests touch this, not six) and bound
// the reviewer to amend every one before this flip, which r49 (REVIEW-CODE-r49.md) did. This is that
// flip, now safe: every bare-{path}-while-open site in g_code_test.go either names supersedes or is
// confirmed closed at call time.
func (e *codeEngine) openWorkspace(path, supersedes string) (wireCodeWorkspace, error) {
	e.actMu.Lock() // D-6: wait for any in-flight apply/revert before superseding its session.
	// D-18 (24CODE-P41, D-C8): refuse on the flag FIRST, before anything else below — a zeroize in
	// progress means codeRoot() is mid-shred (or about to be), and with actMu narrowed off the
	// sealed/staging/compute halves (obligation 1), the flag — not the lock — is what stops a
	// concurrent registration from racing it.
	if e.zeroizing {
		e.actMu.Unlock()
		return wireCodeWorkspace{}, errCodeZeroizing
	}
	// D-10 (24CODE-P27, G-CODEaf): an OPERATOR-DIRECT check's real sandboxed subprocess writes
	// mirror.Root() directly, bypassing Mirror's own mu/closed guard entirely — superseding the session
	// while it runs would orphan the directory it is still writing into. Refuse, not wait (24CODE-P24's
	// own choice for the same flag) — frozen, unchanged by G-CODEag below.
	if e.checkRunning {
		e.actMu.Unlock()
		return wireCodeWorkspace{}, errCodeCheckRunning
	}
	// G-CODEag (24CODE-P28, D-C2): a TASK's own run_check tool call is a jailed, mirror-writing
	// subprocess exactly like an operator-direct check, but refusing it would reopen G-CODEp (close/a
	// new workspace must SUCCEED while a task sits paused). The ruling's answer is WAIT: mark the
	// session ending (so runTaskCheck refuses any further jailed run for it, see its own doc comment),
	// release actMu while we wait — the finishing jail's own runTaskCheck needs actMu to clear
	// taskCheckRunning, so holding it here would deadlock — then re-acquire it once the real subprocess
	// has exited (bounded by the jail's own wall limit, so this cannot hang) before touching the mirror.
	var endingDone chan struct{}
	if e.taskCheckRunning {
		endingDone = make(chan struct{})
		e.endingDone = endingDone
		taskDone := e.taskCheckDone
		e.actMu.Unlock()

		select {
		case <-taskDone:
		case <-time.After(e.endingWaitBound()):
		}

		e.actMu.Lock()
	}
	defer e.actMu.Unlock()
	if endingDone != nil {
		// Registered AFTER the actMu-unlock defer above, so it fires BEFORE it (LIFO) — the field write
		// stays under actMu, and runTaskCheck's own wait (if any) only wakes once this whole call,
		// including the new session now live below, has fully landed.
		defer func() {
			e.endingDone = nil
			close(endingDone)
		}()
	}
	// D-3 extended (G-CODEai, 24CODE-P34/P35): re-read identity now that actMu is actually held — a
	// caller that waited behind another closer/switcher above must be re-checked here, not trusted to
	// a comparison made before the wait, or the window 24CODE-P34 measured just moves rather than
	// closes. Deliberately NOT a defer-guarded early return: errCodeSessionMismatch must release e.mu
	// before returning, same as the ordinary teardown path below does via its own defer.
	e.mu.Lock()
	openSessionID := e.sessionID
	sessionIsOpen := e.session != nil
	if (sessionIsOpen && supersedes != openSessionID) ||
		(!sessionIsOpen && supersedes != "") {
		e.mu.Unlock()
		return wireCodeWorkspace{}, errCodeSessionMismatch
	}
	defer e.mu.Unlock()

	if e.session != nil {
		_ = e.sessions.Close(e.session)
		e.session = nil
		e.sessionID = ""
		e.applies = nil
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
	e.sessionID = e.newID() // D-3: the one identity every one of the five routes refuses a stale request against
	e.applies = map[string]codeApplyRecord{}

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

// closeSession ends the currently open session. D-3 extended (G-CODEai, 24CODE-P34/P35): a NON-EMPTY
// reqSession that does not name the currently open session is refused errCodeSessionMismatch, nothing
// torn down (the ruling's scenarios (b)/(c)/(e)). An EMPTY reqSession is not itself a mismatch — several
// frozen pre-D-3-extended gates (G-CODEp/af/ag/ah) close with a bare {} and require 204/the wait-then-
// 204 behavior unconditionally; requiring a name always would regress them. Named in
// DECISIONS-PENDING.md D-C3, not silently decided here.
func (e *codeEngine) closeSession(reqSession string) error {
	e.actMu.Lock() // D-6: wait for any in-flight apply/revert before ending its session.
	// D-10 (24CODE-P27, G-CODEaf): same refusal as openWorkspace above — an OPERATOR-DIRECT check's
	// real subprocess is still writing directly into the mirror this call is about to remove. Frozen,
	// unchanged by G-CODEag below. A caller that must end the session unconditionally regardless of a
	// running check (the zeroize shred effect, main.go) calls endSessionForZeroize instead, not this.
	if e.checkRunning {
		e.actMu.Unlock()
		return errCodeCheckRunning
	}
	// G-CODEag (24CODE-P28, D-C2): see openWorkspace's own comment for the full argument — a task's own
	// run_check is waited out, not refused or raced, bounded by the jail's wall limit.
	var endingDone chan struct{}
	if e.taskCheckRunning {
		endingDone = make(chan struct{})
		e.endingDone = endingDone
		taskDone := e.taskCheckDone
		e.actMu.Unlock()

		select {
		case <-taskDone:
		case <-time.After(e.endingWaitBound()):
		}

		e.actMu.Lock()
	}
	defer e.actMu.Unlock()
	if endingDone != nil {
		defer func() {
			e.endingDone = nil
			close(endingDone)
		}()
	}
	// D-3 extended (G-CODEai, 24CODE-P34/P35): re-read identity now that actMu is actually held — see
	// openWorkspace's own identical comment for why this cannot be a check made before the wait above.
	e.mu.Lock()
	openSessionID := e.sessionID
	if reqSession != "" && reqSession != openSessionID {
		e.mu.Unlock()
		return errCodeSessionMismatch
	}
	defer e.mu.Unlock()
	if e.session != nil {
		_ = e.sessions.Close(e.session)
		e.session = nil
		e.sessionID = ""
		e.applies = nil
	}
	return nil
}

// endSessionForZeroize is the zeroize shred path's own ending call (main.go's shredEffect, D-11,
// 24CODE-P19/24CODE-P28) — the SAME wait-don't-refuse-or-race property closeSession observes for a
// task's own check, extended to an OPERATOR-DIRECT check too: zeroize must complete regardless, so it
// cannot answer the ordinary route's refusal (errCodeCheckRunning, G-CODEaf, frozen) — it waits for
// whichever real subprocess is in flight (bounded by the jail's own wall limit), then tears the
// session down exactly like closeSession. No error to return: there is nothing left to report to once
// the root is about to be shredded wholesale either way.
//
// D-18 (gates/code/CONTRACT.md Amendment round 32/r66, 24CODE-P41, D-C8) narrows actMu's span: unlike
// the D-13 shape this replaced, actMu is released normally when this call returns, not handed back
// held — what excludes a fresh openWorkspace from the sealed/staging/compute halves that run next is
// the `zeroizing` flag, set true here (under actMu, before anything else) and cleared only after
// cryptoshred.Shred(shredHalves...) has fully returned (main.go's shredEffect, via defer). actMu is
// re-acquired separately, around only the code-mirror half's own Destroy and Gone (see main.go's own
// wiring of that half) — the one physical operation on codeRoot() a concurrent openWorkspace could
// still race if left unlocked.
func (e *codeEngine) endSessionForZeroize() {
	e.actMu.Lock()
	e.zeroizing = true
	defer e.actMu.Unlock()
	var endingDone chan struct{}
	if e.checkRunning || e.taskCheckRunning {
		endingDone = make(chan struct{})
		e.endingDone = endingDone
		opDone := e.checkDone
		taskDone := e.taskCheckDone
		e.actMu.Unlock()

		bound := e.endingWaitBound()
		if opDone != nil {
			select {
			case <-opDone:
			case <-time.After(bound):
			}
		}
		if taskDone != nil {
			select {
			case <-taskDone:
			case <-time.After(bound):
			}
		}

		e.actMu.Lock()
	}
	if endingDone != nil {
		defer func() {
			e.endingDone = nil
			close(endingDone)
		}()
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.session != nil {
		mirrorRoot := e.session.Mirror().Root()
		_ = e.sessions.Close(e.session)
		// D-13 (24CODE-P37/D-C5): Mirror.Close only EMPTIES Root()'s contents, by Mirror's own
		// documented design — a caller elsewhere holding the base path can still observe "nothing left
		// behind" without the directory vanishing out from under it. The zeroize path has no such
		// caller: the root is about to be shredded wholesale regardless (this function's own doc
		// comment above), and G-CODEaj's own race assertion requires the OLD session's directory gone
		// ENTIRELY — not merely emptied — before a fresh openWorkspace may register a new one into
		// codeRoot(). Close has already emptied it, so this removes an empty directory only.
		_ = os.Remove(mirrorRoot)
		e.session = nil
		e.sessionID = ""
		e.applies = nil
	}
}

// clearZeroizing is D-18's own counterpart to endSessionForZeroize (gates/code/CONTRACT.md Amendment
// round 32/r66, 24CODE-P41, D-C8): called exactly once, via defer in main.go's shredEffect, after
// cryptoshred.Shred(shredHalves...) has fully returned. By that point the code-mirror half's own
// Destroy wrapper (main.go) has already locked actMu and held it through Gone — this clears the flag
// and releases actMu in that SAME hold, so there is no window where the flag is false but actMu is
// still held, or the flag is true but actMu is free past the point the shred has actually finished.
func (e *codeEngine) clearZeroizing() {
	e.zeroizing = false
	e.actMu.Unlock()
}

// endingWaitBound bounds how long an ending closer (closeSession, openWorkspace, endSessionForZeroize)
// waits for a real jailed subprocess already in flight to exit, and how long that subprocess's own
// wrapper (runTaskCheck) waits, in turn, for the closer's own teardown to land before returning
// control to the agent loop — both the SAME sandbox wall-clock limit (C7, codeLimits.Wall) plus
// headroom for the HTTP round trip, so neither side can hang past it (G-CODEag, 24CODE-P28).
func (e *codeEngine) endingWaitBound() time.Duration {
	return e.limits.Wall + 2*time.Second
}

// checkSession returns the currently open session/workspace iff reqSession names the CURRENTLY open
// one (D-3) — refusing a stale/wrong id independently of the e.mu race the session POINTER comparison
// already covers (one more backstop on the session-race family H-code-f/G-L39-C13d name).
func (e *codeEngine) checkSession(reqSession string) (*codeagent.Session, codeagent.Workspace, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.session == nil || e.sessionID == "" || reqSession == "" || reqSession != e.sessionID {
		return nil, codeagent.Workspace{}, false
	}
	return e.session, e.ws, true
}

// status is GET /v1/code's substance (docs/07, S1). serving/model are probed by the same bind() every
// task call makes — router.Serve is documented as "every Serve, never cached," so a repeated call here
// costs a blob hash, not a generation, and the GET route must not report `serving:true` from a stale
// memory of a past bind that may since have failed.
func (e *codeEngine) status(ctx context.Context) wireCodeStatus {
	e.mu.Lock()
	session := e.session
	ws := e.ws
	sessionID := e.sessionID
	e.mu.Unlock()

	serving := false
	model := ""
	if _, sess, err := e.bind(ctx); err == nil {
		serving = true
		model = sess.Model.Name
	}

	var workspace *wireCodeWorkspace
	var sessionPtr *string
	if session != nil {
		checks := []string{string(codeagent.PythonSyntax), string(codeagent.PythonUnittest), string(codeagent.PythonRun)}
		var paths []string
		if files, err := codeagent.DigestTree(session.Mirror().Root()); err == nil {
			paths = make([]string, 0, len(files))
			for rel := range files {
				paths = append(paths, rel)
			}
		}
		workspace = &wireCodeWorkspace{Root: ws.Root(), Files: paths, Checks: checks}
		id := sessionID
		sessionPtr = &id
	}
	return wireCodeStatus{Serving: serving, Model: model, Workspace: workspace, Session: sessionPtr}
}

// runCheck is POST /v1/code/check's substance (C7) — an operator-direct check through the SAME
// RunCheck the tool-driven path already uses, a second door into the same real jail.
func (e *codeEngine) runCheck(ctx context.Context, reqSession, checkID, target string) (wireCheckResult, error) {
	// D-10 (24CODE-P24): check-and-set under actMu, before checkSession or the real sandboxed run —
	// the same fast-refusal shape streamTask's own top uses for e.taskRunning, restated for the fourth
	// member of the exclusion. Held only long enough to flip the flag, never for the run's whole
	// duration (that would make apply/revert/streamTask block for as long as the check runs; 24CODE-P24
	// ruled refuse, not wait) — the deferred clear below acquires actMu again, briefly, at the end.
	e.actMu.Lock()
	if e.taskRunning {
		e.actMu.Unlock()
		return wireCheckResult{}, errCodeTaskRunning
	}
	if e.checkRunning {
		e.actMu.Unlock()
		return wireCheckResult{}, errCodeCheckRunning
	}
	e.checkRunning = true
	done := make(chan struct{})
	e.checkDone = done
	e.actMu.Unlock()
	defer func() {
		e.actMu.Lock()
		e.checkRunning = false
		e.checkDone = nil
		e.actMu.Unlock()
		close(done) // G-CODEag, 24CODE-P28: lets endSessionForZeroize wait on this rather than refuse it.
	}()

	session, _, ok := e.checkSession(reqSession)
	if !ok {
		return wireCheckResult{}, fmt.Errorf("no open session named %q — register a workspace first", reqSession)
	}
	res, err := codeagent.RunCheck(ctx, e.runner, codeagent.CheckID(checkID), session.Mirror(), target, e.limits)
	if err != nil {
		return wireCheckResult{}, err
	}
	env, err := envelope.New(e.newID(), e.now(), envelope.Computation, envelope.Computed,
		envelope.Producer{Model: "codeagent.run_check", Tier: router.TierUnattested}, []byte(res.Stdout))
	if err != nil {
		return wireCheckResult{}, fmt.Errorf("stamping the computed check envelope: %w", err)
	}
	return wireCheckResult{
		ID: env.ID, Time: env.Time, Kind: string(env.Kind), Class: string(env.Class),
		Producer: wireProducer(env.Producer), CheckID: checkID, Outcome: wireCheckOutcome(res.Outcome), Body: res.Stdout,
	}, nil
}

// readFile is GET /v1/code/file's substance — the file pane (C1, C2). The workspace side is read
// directly, root-confined by the already-frozen Workspace.Resolve; the mirror side has no exported
// read accessor in gates/L3.9 (its Mirror type exposes only Root/WriteFile/Remove/Close — frozen,
// reviewer-owned), so it goes through the SAME real, already-gated `read` tool RegisterTools builds
// (C4/C5), confined by that handler's own internal confine(), and recovered from the tool's
// spotlight framing via guard.Unspotlight (the exact inverse of guard.Spotlight, exported for this).
// Reusing the real tool rather than reimplementing mirror confinement here means there is exactly one
// algorithm in the whole product that decides "is this ref inside the mirror" — the package's own, not
// a second one grown at the wiring layer.
func (e *codeEngine) readFile(ctx context.Context, reqSession, path, side string, from, count int) (wireCodeFile, error) {
	session, ws, ok := e.checkSession(reqSession)
	if !ok {
		return wireCodeFile{}, fmt.Errorf("no open session named %q — register a workspace first", reqSession)
	}

	var content []byte
	switch side {
	case "workspace":
		target, err := ws.Resolve(path)
		if err != nil {
			return wireCodeFile{}, fmt.Errorf("file: %w", err)
		}
		data, err := os.ReadFile(target)
		if err != nil {
			return wireCodeFile{}, fmt.Errorf("file: reading %q: %w", path, err)
		}
		content = data
	case "mirror":
		data, err := e.readMirrorFile(ctx, session, ws, path)
		if err != nil {
			return wireCodeFile{}, fmt.Errorf("file: %w", err)
		}
		content = data
	default:
		return wireCodeFile{}, fmt.Errorf(`file: side must be "workspace" or "mirror", got %q`, side)
	}

	sum := sha256.Sum256(content)
	digest := hex.EncodeToString(sum[:])

	lines := []string{}
	if len(content) > 0 {
		lines = strings.Split(strings.TrimSuffix(string(content), "\n"), "\n")
	}
	if from < 0 {
		from = 0
	}
	if from > len(lines) {
		from = len(lines)
	}
	end := len(lines)
	if count > 0 && from+count < end {
		end = from + count
	}
	return wireCodeFile{Path: path, Side: side, Digest: digest, From: from, Lines: lines[from:end]}, nil
}

// readMirrorFile drives the real, already-gated `read` tool (RegisterTools, C4/C5) over a throwaway
// registry built just for this one call — the same construction streamTask makes per task turn, here
// with a no-op emit (a file-pane read is not a tool call the operator asked the AGENT to make, so it
// has no `tool` event to carry). Unspotlight recovers the exact bytes the real confine()'d read
// returned, undoing the model-facing datamarking frame that a human-facing file pane must not show.
func (e *codeEngine) readMirrorFile(ctx context.Context, session *codeagent.Session, ws codeagent.Workspace, path string) ([]byte, error) {
	reg := agent.NewToolRegistry()
	noop := func(codeagent.ToolEvent) {}
	if err := codeagent.RegisterTools(reg, ws, session.Mirror(), session.ChangeSet(), e.runner, e.limits, noop); err != nil {
		return nil, fmt.Errorf("wiring the read-only tool registry: %w", err)
	}
	args, err := json.Marshal(struct {
		Path string `json:"path"`
	}{Path: path})
	if err != nil {
		return nil, err
	}
	out, err := reg.Invoke(ctx, "read", args)
	if err != nil {
		return nil, err
	}
	var res struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(out, &res); err != nil {
		return nil, fmt.Errorf("decoding the read tool's result: %w", err)
	}
	raw, ok := guard.Unspotlight(res.Text)
	if !ok {
		return nil, fmt.Errorf("the read tool's spotlight framing did not parse")
	}
	return []byte(raw), nil
}

// codeMaxRefs is D-5's cap (gates/code/CONTRACT.md Amendment round 8, 24CODE-P3 item 6).
const codeMaxRefs = 64

// readRefFromMirror independently re-derives a Ref for a completed `read` tool call (D-5): ToolEvent
// is frozen (gates/L3.9 C4) at {tool,path,outcome} — no content field — so the digest/line_end
// streamTask stamps onto the terminal result come from re-reading the SAME mirror-confined bytes
// through the SAME real tool readFile's own mirror-side pane already uses (readMirrorFile), never a
// second confinement algorithm. false if the re-read itself fails — the read tool call already
// reported "ok", so this is not expected in practice; treated as "no ref" rather than aborting an
// otherwise-successful task over a best-effort instrumentation path.
func (e *codeEngine) readRefFromMirror(ctx context.Context, session *codeagent.Session, ws codeagent.Workspace, path string) (codeagent.Ref, bool) {
	raw, err := e.readMirrorFile(ctx, session, ws, path)
	if err != nil {
		return codeagent.Ref{}, false
	}
	lines := 0
	if len(raw) > 0 {
		lines = len(strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n"))
	}
	sum := sha256.Sum256(raw)
	return codeagent.Ref{Path: path, LineStart: 1, LineEnd: lines, Digest: hex.EncodeToString(sum[:])}, true
}

// appendCodeRef applies D-5's dedup/cap rule: first-read order, deduplicated on
// (path, line_start, line_end), capped at codeMaxRefs — not exercised by G-CODEu's own one-read
// fixture script (named as a hole in CONTRACT.md), implemented anyway per "own the contract, not just
// the assertion."
func appendCodeRef(refs []codeagent.Ref, ref codeagent.Ref) []codeagent.Ref {
	if len(refs) >= codeMaxRefs {
		return refs
	}
	for _, r := range refs {
		if r.Path == ref.Path && r.LineStart == ref.LineStart && r.LineEnd == ref.LineEnd {
			return refs
		}
	}
	return append(refs, ref)
}

// runTaskCheck is G-CODEag's own wrapper (24CODE-P28) around a task's own run_check tool call — the
// SAME real jailed subprocess an operator-direct check drives (services/codeagent.RunCheck), but
// dispatched from inside the agent loop rather than through runCheck's own HTTP door. Refuses before
// ever calling invoke if session has already been superseded (closed or replaced) — this single check
// covers both a call arriving after supersession has already landed AND, via the hand-off at the
// bottom, a SECOND call from the SAME task issued right after an in-flight close/workspace-switch
// marked the session ending and has since finished tearing it down (24CODE-P28's own "no new jailed
// run once ending has begun" clause): that second call is never reached until the first call's own
// wait below has resolved, by which point the closer's teardown has already landed, so this refuses it
// before invoke ever runs — exactly "never reach the real sandbox at all." While invoke runs,
// taskCheckRunning/taskCheckDone let an ending closer WAIT for it rather than racing or refusing it
// (D-C2's own ruling: refuse is wrong for a task's own check). After invoke returns, if a closer is
// mid-ending (endingDone != nil), this blocks until that closer's own teardown has fully landed —
// bounded by the same jail wall limit — so the agent loop's NEXT step (another tool call, or
// streamTask's own superseded re-check) never races the teardown it is about to run into.
//
// D-12 (24CODE-P32/24CODE-P33): the supersede check and the taskCheckRunning announcement are ONE
// atomic span under actMu — e.mu's session read nested inside it, the same order closeSession/
// openWorkspace/endSessionForZeroize already take the two locks (actMu outer, mu inner) — so there is
// no instant at which one of those closers can observe taskCheckRunning still false while this call is
// about to start the real jailed run. checkAnnouncePause fires at the exact point between the two,
// regardless of which lock is held there — a no-op in the LIVE composition, a gate-build-only pause
// lever (G-CODEah) otherwise.
func (e *codeEngine) runTaskCheck(session *codeagent.Session, invoke func() ([]byte, error)) ([]byte, error) {
	e.actMu.Lock()
	e.mu.Lock()
	superseded := e.session != session
	e.mu.Unlock()
	if superseded {
		e.actMu.Unlock()
		return nil, fmt.Errorf("code: the workspace session ended or was replaced — refusing a new jailed run")
	}

	e.checkAnnouncePause()

	done := make(chan struct{})
	e.taskCheckRunning = true
	e.taskCheckDone = done
	e.actMu.Unlock()

	result, err := invoke()

	e.actMu.Lock()
	e.taskCheckRunning = false
	e.taskCheckDone = nil
	ending := e.endingDone
	e.actMu.Unlock()
	close(done)

	if ending != nil {
		select {
		case <-ending:
		case <-time.After(e.endingWaitBound()):
		}
	}

	return result, err
}

// wrapCodeToolsForCheckID builds an OUTER registry that intercepts "run_check" calls to capture the
// check_id a dispatch actually requested (D-5): ToolEvent is frozen (gates/L3.9 C4) at
// {tool,path,outcome} — no check_id field — so this reads it from the SAME args bytes the model's
// call carries, before the call reaches the real handler, never from a second parse of anything the
// handler produces. It ALSO routes "run_check" through e.runTaskCheck (G-CODEag, 24CODE-P28) so an
// ending closer can observe and wait out this task's own jailed subprocess. Every other tool passes
// straight through unchanged. Neither services/agent nor services/codeagent is touched — this composes
// entirely from their existing exported API. D-20 (`D-C11`, `24CODE-P50`): inner's schema (D-17, where
// present) is carried across to outer via RegisterWithSchema — this wrapper predates D-17 and had been
// silently dropping every tool's schema on the way through, which is invisible to e.bind/status() (no
// schema involved) but fatal to inference.NewOllamaCodeProvider, which refuses an unschemed tool.
func wrapCodeToolsForCheckID(inner *agent.ToolRegistry, lastCheckID *string, e *codeEngine, session *codeagent.Session) (*agent.ToolRegistry, error) {
	outer := agent.NewToolRegistry()
	for _, name := range inner.Names() {
		tool, _ := inner.Lookup(name)
		h := func(ctx context.Context, args []byte) ([]byte, error) {
			return inner.Invoke(ctx, name, args)
		}
		if name == "run_check" {
			h = func(ctx context.Context, args []byte) ([]byte, error) {
				var a struct {
					CheckID string `json:"check_id"`
				}
				if err := json.Unmarshal(args, &a); err == nil {
					*lastCheckID = a.CheckID
				}
				return e.runTaskCheck(session, func() ([]byte, error) {
					return inner.Invoke(ctx, name, args)
				})
			}
		}
		wrapped, err := agent.NewTool(name, tool.Description(), h)
		if err != nil {
			return nil, err
		}
		if schema, ok := inner.Schema(name); ok {
			if err := outer.RegisterWithSchema(wrapped, schema); err != nil {
				return nil, err
			}
		} else if err := outer.Register(wrapped); err != nil {
			return nil, err
		}
	}
	return outer, nil
}

// errCodeTaskRunning is D-8 (gates/code/CONTRACT.md Amendment round 11): the sentinel apply and
// revert return when the in-flight task flag is already set. The handlers match it via errors.Is,
// never a string compare, so apply's/revert's own "%w" wrap does not break the match.
var errCodeTaskRunning = errors.New("code: a task is running for this session — only one writer at a time")

// errCodeCheckRunning is D-10 (gates/code/CONTRACT.md Amendment round 13, 24CODE-P24): the sentinel
// runCheck/apply/revert/streamTask return when the in-flight check flag is already set. Matched via
// errors.Is, never a string compare, same discipline errCodeTaskRunning's own doc comment states.
var errCodeCheckRunning = errors.New("code: a check is running for this session — only one writer at a time")

// errCodeSessionMismatch is D-3 extended (gates/code/CONTRACT.md Amendment round 19, G-CODEai,
// 24CODE-P34/24CODE-P35): the sentinel closeSession/openWorkspace return when the caller names a
// session (close's {session}, workspace's {supersedes}) that is not the one currently open. Matched
// via errors.Is, never a string compare, same discipline errCodeTaskRunning's own doc comment states.
// An ABSENT/empty name is not a mismatch — it names nothing to compare against, so close proceeds the
// same unconditional way it always has (the pre-D-3 callers this tree's own gates still exercise), and
// workspace proceeds as an ordinary fresh registration.
var errCodeSessionMismatch = errors.New("code: named session is not the one currently open")

// errCodeZeroizing is D-18 (gates/code/CONTRACT.md Amendment round 32/r66, 24CODE-P41, D-C8): the
// sentinel openWorkspace returns when an operator zeroize is in progress. Matched via errors.Is, same
// discipline errCodeTaskRunning's own doc comment states. Unlike errCodeCheckRunning/errCodeTaskRunning
// (a 409 "retry once the other actor finishes"), this session is not coming back, so the HTTP mapping
// is 503, not 409 — see writeCodeZeroizingRefusal.
var errCodeZeroizing = errors.New("code: an operator zeroize is in progress — the code root is being destroyed")

// apply is POST /v1/code/apply's substance (C6, the exact defect 24CODE-P3 names: an apply with no
// staleness check). codeagent.Apply already performs the per-file staleness/outside-root/not-in-change-
// set refusal (gates/L3.9 C6, frozen) — this wiring's own job is session identity (D-3) and minting the
// apply_id that makes revert possible, plus capturing the bytes actually written (see codeApplyRecord)
// so revert can enforce the staleness rule its own package does not yet implement.
func (e *codeEngine) apply(ctx context.Context, reqSession, changeSetID string, files []string) (wireApplyResult, error) {
	e.actMu.Lock() // D-6: session check through last effect (24CODE-P16 ruling 1, restated as D-6).
	defer e.actMu.Unlock()

	if e.taskRunning { // D-8 (24CODE-P22 ruling (iii)): refused before the session/change-set-id check.
		return wireApplyResult{}, errCodeTaskRunning
	}
	if e.checkRunning { // D-10 (24CODE-P24): a check is a mirror writer too — same refusal, sibling flag.
		return wireApplyResult{}, errCodeCheckRunning
	}

	session, ws, ok := e.checkSession(reqSession)
	if !ok {
		return wireApplyResult{}, fmt.Errorf("no open session named %q — register a workspace first", reqSession)
	}
	mirror := session.Mirror()
	changes := session.ChangeSet()

	// G-CODEy (C6, D-3, 24CODE-P3 item 2): the change-set id binds the bytes — an apply naming an id
	// that is not the session's own CURRENT change-set does not apply anything, exactly like the
	// per-file "stale" refusal codeagent.Apply already performs for a file whose BASE digest no
	// longer matches (reason "stale" is the closed vocabulary's own best fit: the operator's named
	// change-set is stale relative to the session's live one). Answered as an ordinary 200 with every
	// requested path refused, NOT a whole-call error: ChangeSet.ID is deliberately never cached
	// (recomputed from Files(m) on every call, docs comment on (*ChangeSet).ID), and Files' own Diff
	// rendering re-reads the WORKSPACE live for its "before" side (workspaceBaseBytes) — so the SAME
	// workspace tamper that makes G-CODEk's per-file staleness check fire also changes the session's
	// recomputed id out from under a caller who captured it before the tamper. A whole-call error here
	// would refuse that already-accepted case too; folding this into the ordinary refused[] path
	// keeps the two checks consistent instead of fighting each other.
	currentChangeSetID, err := changes.ID(mirror)
	if err != nil {
		return wireApplyResult{}, fmt.Errorf("apply: deriving the session's current change-set id: %w", err)
	}
	if changeSetID != currentChangeSetID {
		refused := make([]wireApplyRefusal, 0, len(files))
		for _, path := range files {
			refused = append(refused, wireApplyRefusal{Path: path, Reason: "stale"})
		}
		return wireApplyResult{ApplyID: "", Applied: []string{}, Refused: refused}, nil
	}

	// D-7: the pre-apply bytes, read BEFORE Apply writes anything — codeagent.ApplyRecord's own
	// equivalent (`before`) is unexported (gates/L3.9, frozen), so this wiring layer independently
	// re-reads it, the same "own the contract, not just the assertion" discipline D-5's refs/checks
	// already use. Plain os.ReadFile, not the D-4 lever: D-4's own two documented call sites are
	// apply's capture-AFTER-write read (below) and revert's staleness read — this is a third, earlier
	// read this amendment does not extend the lever to.
	before := make(map[string][]byte, len(files))
	beforeExisted := make(map[string]bool, len(files))
	for _, path := range files {
		target, rerr := ws.Resolve(path)
		if rerr != nil {
			continue // outside-root — codeagent.Apply refuses it below; nothing to capture here.
		}
		data, existed, rerr := readOptionalFile(os.ReadFile, target)
		if rerr != nil {
			return wireApplyResult{}, fmt.Errorf("apply: reading %q before applying: %w", path, rerr)
		}
		before[path] = data
		beforeExisted[path] = existed
	}

	rec, err := codeagent.Apply(ws, changes, mirror, files)
	if err != nil {
		return wireApplyResult{}, fmt.Errorf("apply: %w", err)
	}

	applyID := ""
	if len(rec.Applied) > 0 {
		after := make(map[string][]byte, len(rec.Applied))
		afterExisted := make(map[string]bool, len(rec.Applied))
		for _, path := range rec.Applied {
			target, rerr := ws.Resolve(path)
			if rerr != nil {
				return wireApplyResult{}, fmt.Errorf("apply: capturing written bytes for %q: %w", path, rerr)
			}
			data, existed, rerr := readOptionalFile(e.readWorkspaceFile, target)
			if rerr != nil {
				return wireApplyResult{}, fmt.Errorf("apply: capturing written bytes for %q: %w", path, rerr)
			}
			after[path] = data
			afterExisted[path] = existed
		}
		applyID = e.newID()
		e.mu.Lock()
		// D-6 makes this always true now: actMu excludes any openWorkspace/closeSession for the
		// whole span, so e.session cannot have changed since checkSession returned it. Kept as a
		// defensive recheck rather than an assumption — the same shape 24CODE-P12/G-CODEq's own
		// original (pre-D-6) fix already established for this insert step.
		current := e.session == session
		if current {
			if e.applies == nil {
				e.applies = map[string]codeApplyRecord{}
			}
			e.applies[applyID] = codeApplyRecord{
				rec: rec, before: before, beforeExisted: beforeExisted, after: after, afterExisted: afterExisted,
				session: e.sessionID, changeSetID: changeSetID,
			}
		}
		e.mu.Unlock()

		if current {
			// D-7 (G-CODEw, H-code-g discharge): the record append is itself part of apply's "last
			// effect" D-6 protects — it happens BEFORE this call answers, under the same actMu span.
			recFiles := make([]codeRecordFile, 0, len(rec.Applied))
			for _, path := range rec.Applied {
				recFiles = append(recFiles, codeRecordFile{
					Path:         path,
					BeforeDigest: codeDigestPtr(before[path], beforeExisted[path]),
					AfterDigest:  codeDigestPtr(after[path], afterExisted[path]),
				})
			}
			if rerr := e.recordCodeAct(ctx, codeActRecord{
				Act: "apply", Session: reqSession, ApplyID: applyID, ChangeSet: changeSetID,
				Files: recFiles, Refused: toWireRefusals(rec.Refused),
			}); rerr != nil {
				// H-code-l (D-9, 24CODE-P17 ruling 2): a record append that fails must leave nothing
				// behind — undo the write (codeagent.Revert restores exactly the pre-call bytes this
				// same rec already carries) and drop the now-orphaned e.applies entry before answering.
				e.mu.Lock()
				delete(e.applies, applyID)
				e.mu.Unlock()
				if uerr := codeagent.Revert(ws, rec); uerr != nil {
					return wireApplyResult{}, fmt.Errorf("apply: the result could not be recorded (%v), "+
						"and undoing the write failed too: %w", rerr, uerr)
				}
				return wireApplyResult{}, fmt.Errorf("apply: the result could not be recorded, so it is not served: %w", rerr)
			}
		}

		if e.reg != nil {
			// Marks the "apply" capability exercised — only a call that actually wrote at least one
			// file counts (docs/04 #14: "it executed" is not "it worked"); an all-refused call (zero
			// Applied, applyID stays "") must not flip it (C12, G-CODEn). This fires regardless of the
			// supersede check above: the write to disk happened for real, under the session that was
			// open at the time; whether the resulting apply_id is later revertable is independent of
			// whether the capability was exercised.
			_, _ = e.reg.Invoke(context.Background(), "apply", nil)
		}
	}

	return wireApplyResult{ApplyID: applyID, Applied: nonNilStrings(rec.Applied), Refused: toWireRefusals(rec.Refused)}, nil
}

// revert is POST /v1/code/revert's substance (C6). apply_id is its only lookup key (D-3); the lookup
// itself scopes revert to the CURRENTLY open session, because e.applies is cleared whenever the
// session changes (openWorkspace/closeSession) — an apply_id from an ended session is simply absent,
// never resolvable (C13: "an ended session cannot be resumed").
func (e *codeEngine) revert(ctx context.Context, applyID string) (wireApplyResult, error) {
	e.actMu.Lock() // D-6: session check through last effect (24CODE-P16 ruling 1, restated as D-6).
	defer e.actMu.Unlock()

	if e.taskRunning { // D-8 (24CODE-P22 ruling (iii)): refused before the apply lookup/staleness check.
		return wireApplyResult{}, errCodeTaskRunning
	}
	if e.checkRunning { // D-10 (24CODE-P24): a check is a mirror writer too — same refusal, sibling flag.
		return wireApplyResult{}, errCodeCheckRunning
	}

	e.mu.Lock()
	ws := e.ws
	session := e.session
	sessionID := e.sessionID
	capp, ok := e.applies[applyID]
	e.mu.Unlock()
	if session == nil {
		return wireApplyResult{}, fmt.Errorf("no workspace session is open")
	}
	if !ok {
		return wireApplyResult{}, fmt.Errorf("no open apply named %q", applyID)
	}

	// The staleness check codeagent.Revert's own doc comment names but its frozen implementation does
	// not perform (see codeApplyRecord's doc) — all-or-nothing, matching Revert's own all-or-nothing
	// design (gates/code CONTRACT.md Amendment 2026-10-12, "What these five gates CANNOT see"): if ANY
	// applied path was touched since apply, the WHOLE revert is refused, touching nothing.
	var refused []wireApplyRefusal
	for _, path := range capp.rec.Applied {
		target, err := ws.Resolve(path)
		if err != nil {
			return wireApplyResult{}, fmt.Errorf("revert: %w", err)
		}
		cur, err := e.readWorkspaceFile(target)
		if err != nil && !os.IsNotExist(err) {
			return wireApplyResult{}, fmt.Errorf("revert: reading %q: %w", path, err)
		}
		if !bytes.Equal(cur, capp.after[path]) {
			refused = append(refused, wireApplyRefusal{Path: path, Reason: "stale"})
		}
	}

	// Re-check the session this revert ran under is still the CURRENT one (24CODE-P14, G-CODEt — the
	// same H-code-f/24CODE-P12 shape apply's own insert-step recheck already uses). D-6 makes this
	// always false now (actMu excludes any openWorkspace/closeSession for this whole call's span, so
	// the staleness read's pause above cannot be raced), kept as a defensive recheck rather than an
	// assumption — the same discipline apply's own insert-step recheck above keeps.
	e.mu.Lock()
	superseded := e.session != session
	e.mu.Unlock()
	if superseded {
		return wireApplyResult{}, fmt.Errorf("revert: the workspace session ended or was replaced while this revert was running")
	}

	if len(refused) > 0 {
		return wireApplyResult{ApplyID: applyID, Applied: []string{}, Refused: refused}, nil
	}

	if err := codeagent.Revert(ws, capp.rec); err != nil {
		return wireApplyResult{}, fmt.Errorf("revert: %w", err)
	}

	// D-7: the restored (post-revert) bytes, read AFTER Revert writes them — the same "read it back,
	// never assume" discipline apply's own capture-after-write read already uses. Plain os.ReadFile,
	// not the D-4 lever: the lever's one call site in revert stays the staleness read above.
	after := make(map[string][]byte, len(capp.rec.Applied))
	afterExisted := make(map[string]bool, len(capp.rec.Applied))
	for _, path := range capp.rec.Applied {
		target, rerr := ws.Resolve(path)
		if rerr != nil {
			return wireApplyResult{}, fmt.Errorf("revert: capturing restored bytes for %q: %w", path, rerr)
		}
		data, existed, rerr := readOptionalFile(os.ReadFile, target)
		if rerr != nil {
			return wireApplyResult{}, fmt.Errorf("revert: capturing restored bytes for %q: %w", path, rerr)
		}
		after[path] = data
		afterExisted[path] = existed
	}

	e.mu.Lock()
	delete(e.applies, applyID)
	e.mu.Unlock()

	// D-7 (G-CODEw, H-code-g discharge): before_digest is the bytes this revert STARTED from (the
	// applied bytes apply's own capture already recorded, capp.after); after_digest is the restored
	// bytes just re-read above. The record append is part of revert's "last effect" D-6 protects —
	// it happens BEFORE this call answers, under the same actMu span.
	recFiles := make([]codeRecordFile, 0, len(capp.rec.Applied))
	for _, path := range capp.rec.Applied {
		recFiles = append(recFiles, codeRecordFile{
			Path:         path,
			BeforeDigest: codeDigestPtr(capp.after[path], capp.afterExisted[path]),
			AfterDigest:  codeDigestPtr(after[path], afterExisted[path]),
		})
	}
	if rerr := e.recordCodeAct(ctx, codeActRecord{
		Act: "revert", Session: sessionID, ApplyID: applyID, ChangeSet: capp.changeSetID,
		Files: recFiles, Refused: []wireApplyRefusal{},
	}); rerr != nil {
		// H-code-l (D-9, 24CODE-P17 ruling 2): a record append that fails must leave nothing behind —
		// undo the restore (write back the APPLIED bytes this revert started from, never the pre-apply
		// bytes it just wrote) and put e.applies[applyID] back so a retry can still find it.
		for _, path := range capp.rec.Applied {
			target, terr := ws.Resolve(path)
			if terr != nil {
				return wireApplyResult{}, fmt.Errorf("revert: the result could not be recorded (%v), "+
					"and undoing the restore failed too: %w", rerr, terr)
			}
			if capp.afterExisted[path] {
				if werr := os.WriteFile(target, capp.after[path], 0o644); werr != nil {
					return wireApplyResult{}, fmt.Errorf("revert: the result could not be recorded (%v), "+
						"and undoing the restore failed too: %w", rerr, werr)
				}
			} else if werr := os.Remove(target); werr != nil && !os.IsNotExist(werr) {
				return wireApplyResult{}, fmt.Errorf("revert: the result could not be recorded (%v), "+
					"and undoing the restore failed too: %w", rerr, werr)
			}
		}
		e.mu.Lock()
		e.applies[applyID] = capp
		e.mu.Unlock()
		return wireApplyResult{}, fmt.Errorf("revert: the result could not be recorded, so it is not served: %w", rerr)
	}

	return wireApplyResult{ApplyID: applyID, Applied: nonNilStrings(capp.rec.Applied), Refused: []wireApplyRefusal{}}, nil
}

// codeRootName mirrors computeRootName's reasoning: a FIXED, nameable directory under the run dir so a
// boot sweep / zeroize can find every session mirror this appliance ever created, never a bare
// os.TempDir() path nothing durable can enumerate (CENSUS-TRACKB-SEAL-S1 §4's argument, reused).
const codeRootName = "code"

// codeRoot is computeRoot's own free-function shape (compute.go): main()'s boot sweep and zeroize
// composition both need to name this root without a codeEngine instance — the engine is nil in an
// unprovisioned build (C11) exactly when the boot sweep still needs to run (24CODE-P3 item 3).
func codeRoot(runDir string) string { return filepath.Join(runDir, codeRootName) }

func (e *codeEngine) codeRoot() string {
	root := codeRoot(e.runDir)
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

// bindCode is bind's Code-bound analogue (D-16, `D-C7`, `24CODE-P46`): the same router verification,
// but the model it binds is built from tools' own registered set, bound at construction, never
// recomputed per Turn and never mutated after (`inference.NewOllamaCodeProvider`'s own invariant) —
// the Code capability's native tool-calling (C11), not e.bind's ask/report-shaped provider wearing the
// Code verb's clothes. e.codeProvider is nil in the //go:build gate composition (code_gate.go's
// codeScriptedProvider is a complete, tool-agnostic agent.ModelProvider already — the scripted fixture
// gates the LOOP's dispatch, not the wire shape D-16 is about), in which case this falls back to
// e.provider exactly as bind does.
func (e *codeEngine) bindCode(ctx context.Context, tools *agent.ToolRegistry) (agent.Model, router.Session, error) {
	sess, err := e.rtr.Serve(ctx, router.Code, e.class)
	if err != nil {
		return nil, router.Session{}, fmt.Errorf("routing a code model: %w", err)
	}
	provider := e.provider
	if e.codeProvider != nil {
		p, perr := e.codeProvider(tools)
		if perr != nil {
			return nil, router.Session{}, fmt.Errorf("building the code-bound provider: %w", perr)
		}
		provider = p
	}
	model, err := provider.For(ctx, sess)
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
func (e *codeEngine) streamTask(w http.ResponseWriter, r *http.Request, task string) {
	ctx := r.Context()

	// D-8 (24CODE-P22 ruling (iii)): check-and-set the in-flight flag under actMu, before anything
	// else. Blocking here (rather than failing fast) is deliberate on the SECOND leg — apply/revert
	// hold actMu for their whole body (D-6), so an in-flight apply/revert simply makes this Lock wait
	// until it releases, which is how 24CODE-P21's race closes: this task cannot even start running
	// until the apply/revert that could have landed in its window has already finished. The FIRST leg
	// (another task already running) is a fast refusal: streamTask only holds actMu briefly, so this
	// Lock is never held long by a sibling task — only by its own check/clear.
	e.actMu.Lock()
	if e.taskRunning {
		e.actMu.Unlock()
		writeCodeTaskRunningRefusal(w)
		return
	}
	if e.checkRunning { // D-10 (24CODE-P24): a check is a mirror writer too — same refusal, sibling flag.
		e.actMu.Unlock()
		writeCodeCheckRunningRefusal(w)
		return
	}
	e.taskRunning = true
	e.actMu.Unlock()
	defer func() {
		e.actMu.Lock()
		e.taskRunning = false
		e.actMu.Unlock()
	}()

	e.mu.Lock()
	session := e.session
	ws := e.ws
	sessionID := e.sessionID
	e.mu.Unlock()
	if session == nil {
		http.Error(w, "code: no workspace is registered — POST /v1/code/workspace first", http.StatusUnprocessableEntity)
		return
	}

	// D-16 (D-C7, 24CODE-P46): the Code-bound provider binds its tool set AT CONSTRUCTION, so the
	// registry must exist before e.bindCode is called — the reverse of this function's pre-D-16 order,
	// where e.bind (no tools involved) ran first and the registry was built only after. sw is declared
	// here, still nil, and assigned below AFTER the bind succeeds (C11/G-CODEd: a router/provider
	// refusal must stay a non-200 refusal-to-serve, never a 200 that then errors mid-stream) — emit
	// closes over the variable itself, not its value at this point, so every call it makes once the
	// loop is actually running (always after sw is assigned) sees the real writer.
	var sw *sseWriter
	var checks []codeagent.CheckSummary
	var refs []codeagent.Ref
	var toolCalls []codeagent.ToolCallSummary
	var lastCheckID string // set by wrapCodeToolsForCheckID just before a run_check dispatch (D-5)
	emit := func(ev codeagent.ToolEvent) {
		sw.codeStage(stageOf(ev.Tool))
		sw.event("tool", ev)
		// G-CODEx (C9, 24CODE-P16 ruling 3): every completed tool call is recorded by name, target
		// path, argument digest and outcome — the SAME content-digest convention refs[]/checks[]
		// already use (readRefFromMirror's own re-read of the mirror-confined bytes a call actually
		// touched), re-derived here rather than assumed from the call's own self-reported success.
		digest := ""
		if ev.Path != "" && ev.Outcome == "ok" {
			if raw, rerr := e.readMirrorFile(ctx, session, ws, ev.Path); rerr == nil {
				sum := sha256.Sum256(raw)
				digest = hex.EncodeToString(sum[:])
			}
		}
		toolCalls = append(toolCalls, codeagent.ToolCallSummary{Name: ev.Tool, Path: ev.Path, Digest: digest, Outcome: ev.Outcome})
		switch ev.Tool {
		case "run_check":
			checks = append(checks, codeagent.NewCheckSummary(codeagent.CheckID(lastCheckID), ev.Outcome, ev.Outcome))
		case "read":
			if ev.Outcome == "ok" {
				if ref, ok := e.readRefFromMirror(ctx, session, ws, ev.Path); ok {
					refs = appendCodeRef(refs, ref)
				}
			}
		}
	}

	inner := agent.NewToolRegistry()
	mirror := session.Mirror()
	changes := session.ChangeSet()
	if err := codeagent.RegisterTools(inner, ws, mirror, changes, e.runner, e.limits, emit); err != nil {
		http.Error(w, "code: wiring the tool registry: "+err.Error(), http.StatusInternalServerError)
		return
	}
	reg, err := wrapCodeToolsForCheckID(inner, &lastCheckID, e, session)
	if err != nil {
		http.Error(w, "code: wrapping the tool registry: "+err.Error(), http.StatusInternalServerError)
		return
	}

	model, sess, err := e.bindCode(ctx, reg)
	if err != nil {
		http.Error(w, "code: cannot serve a verified code model: "+err.Error(), http.StatusServiceUnavailable)
		return
	}

	var ok bool
	sw, ok = newSSEWriter(w)
	if !ok {
		http.Error(w, "code: streaming unsupported", http.StatusInternalServerError)
		return
	}
	sw.codeStage(stagePlanning)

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
	result.Refs = refs
	result.Task = task // C9, 24CODE-P16 ruling 3: the operator's own request text, record-only.
	result.ToolCalls = toolCalls

	env, err := codeagent.NewEnvelope(e.newID(), e.now(),
		envelope.Producer{Model: sess.Model.Name, Tier: sess.AttestedTier(), PromptVersion: e.prompt.Version,
			Artefact: sess.Model.Digest, Attestation: sess.Attestation()},
		result)
	if err != nil {
		sw.event("error", map[string]string{"error": "code: stamping the code envelope: " + err.Error()})
		return
	}

	// Re-check the session this task ran against is still the CURRENT one (H-code-f, H-code-k, D-9,
	// gates/code/CONTRACT.md): `session` was captured under e.mu before this call did any work. This
	// re-check and the record append below now move under the SAME lock openWorkspace/closeSession
	// take (actMu, D-6) — held from here until the append has landed — so neither can complete in the
	// window between "not superseded" being observed and the append actually landing (24CODE-P17
	// ruling 1). If openWorkspace/closeSession replaced or ended the session while the task was in
	// flight, the result above is for a workspace this engine no longer serves and must not be
	// recorded or presented as an ordinary success — G-L39-C13d already stops the stale write from
	// landing, this stops the resulting (now-failed or stale) turn from being recorded/served as if
	// nothing happened.
	e.actMu.Lock()
	e.mu.Lock()
	superseded := e.session != session
	e.mu.Unlock()
	if superseded {
		e.actMu.Unlock()
		sw.event("error", map[string]string{"error": "code: the workspace session ended or was replaced " +
			"while this task was running — the result is discarded, not recorded or served"})
		return
	}

	// THE RECORD, before the one channel this verb has (C9, 24REC-P4).
	if rerr := e.record(ctx, env); rerr != nil {
		e.actMu.Unlock()
		sw.event("error", map[string]string{"error": "code: the result could not be recorded, so it is " +
			"not served: " + rerr.Error()})
		return
	}
	e.actMu.Unlock()

	if result.Finished && e.reg != nil {
		// Marks the "code" capability exercised — only an honest Finished:true completion counts
		// (docs/04 #14: "it executed" is not "it worked"). The handler is a trivial always-succeeding
		// no-op; the real work already happened above.
		_, _ = e.reg.Invoke(ctx, "code", nil)
	}

	sw.codeStage(stageResult)
	sw.event("result", wireCodeResult{
		ID: env.ID, Time: env.Time, Kind: string(env.Kind), Class: string(env.Class),
		Producer: wireProducer(env.Producer), Session: sessionID, Body: result.Text, Refs: result.Refs,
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
// (C1, 24CODE-P10a): the run dir (status ledger, session mirrors), the provisioned loadout path, the
// model store root, the app root, and the operator's own appliance config directory — every name the
// CONTRACT gives this caller to know.
func applianceForbiddenPaths(runDir, loadoutPath, storeRoot, appRoot string) []string {
	forbidden := []string{runDir}
	if loadoutPath != "" {
		forbidden = append(forbidden, loadoutPath)
	}
	if storeRoot != "" {
		forbidden = append(forbidden, storeRoot)
	}
	if appRoot != "" {
		forbidden = append(forbidden, appRoot)
	}
	if home, err := os.UserHomeDir(); err == nil {
		forbidden = append(forbidden, filepath.Join(home, ".superconductor"))
	}
	return forbidden
}

// applianceAppRoot answers the app-bundle path NewWorkspace's forbidden set names (C1, 24CODE-P10a):
// the nearest ancestor of the running executable whose name ends ".app" (self_knowledge.go's own
// two-bundles-deep nesting), or — when there is no such ancestor, a bare dev/fixture binary — the
// directory that holds the executable itself, docs/07 rev 4's named fallback leg.
//
// runDir is the SAME run directory applianceForbiddenPaths already forbids in its own right: a
// fixture binary built by `scripts/run.sh` lives AT `<runDir>/scd` (built to `.run.bin.scd`, then
// moved under `.run/`), so "the directory holding the executable" collapses onto the run dir itself
// — already covered by that separate entry, not what "app root" is for. When the executable's own
// directory IS runDir, the fallback steps one level further out, to the project directory the run
// dir sits in, which is genuinely a distinct path from the run dir. "" if the executable's own path
// cannot be read.
func applianceAppRoot(runDir string) string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	dir := filepath.Dir(exe)
	for d, prev := dir, ""; d != prev; prev, d = d, filepath.Dir(d) {
		if strings.HasSuffix(d, ".app") {
			return d
		}
	}
	if runDir != "" && filepath.Clean(dir) == filepath.Clean(runDir) {
		return filepath.Dir(dir)
	}
	return dir
}

// registerCodeCapability registers the "code" and "apply" capabilities' own trivial,
// always-succeeding handlers — the real work happens in streamTask/apply; these handlers exist only
// so capability.Registry.Invoke can mark each exercised (C12, /v1/status) on its own honest
// completion. "apply" is its own capability with its own state (docs/design C12) — distinct from
// "code" because an apply can happen without a fresh task run (G-CODEk/G-CODEl's apply/revert reuse a
// change_set from an earlier task). Both registered once, regardless of whether a loadout is
// provisioned, so /v1/status reports "never-fired" rather than omitting the key entirely — the same
// "absence is the only honest representation of absence" rule applied to a capability NAME rather
// than to its wiring.
func registerCodeCapability(reg *capability.Registry) error {
	code, err := capability.New("code", func(context.Context, []byte) ([]byte, error) {
		return nil, nil
	})
	if err != nil {
		return err
	}
	if err := reg.Register(code); err != nil {
		return err
	}
	apply, err := capability.New("apply", func(context.Context, []byte) ([]byte, error) {
		return nil, nil
	})
	if err != nil {
		return err
	}
	return reg.Register(apply)
}
