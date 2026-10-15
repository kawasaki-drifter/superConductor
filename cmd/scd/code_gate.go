//go:build gate

package main

// The //go:build gate composition of the CODE verb — the fixture code-agent injection
// gates/code/CONTRACT.md D-2 freezes. Mirrors compute_gate.go's own posture exactly: ONLY the
// generated plan (which tool to call, when to stop) is scripted; the tool registry, the REAL jail
// `run_check` drives, the envelope stamping, the record and the wire are the SAME production code a
// real build runs.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"superconductor/api/envelope"
	"superconductor/api/prompts"
	"superconductor/services/agent"
	"superconductor/services/codeagent"
	"superconductor/services/inference"
	"superconductor/services/router"
	"superconductor/services/sandbox"
)

// codeGateProviderEndpointEnv is D-20's own frozen name (gates/code/CONTRACT.md, Amendment round
// 34/r69, `D-C11`/`24CODE-P50`): gate-build-only, read ONLY here. When non-empty at wireCode time, it
// points codeEngine.codeProvider at the REAL inference.NewOllamaCodeProvider factory — the identical
// shape code_prod.go's codeProviderFactory already uses — instead of leaving it nil (the scripted
// fixture model fallback every other gate in this package still depends on). A real, !gate production
// build never compiles this file at all, so this lever can never fire outside a test binary.
const codeGateProviderEndpointEnv = "SC_CODE_GATE_PROVIDER_ENDPOINT"

// codeGateProviderModelEnv is D-21's own frozen name (gates/code/CONTRACT.md, Amendment round 75/r75,
// `24CODE-P54`): gate-build-only, read ONLY here, and only consulted when the endpoint lever above is
// ALSO set — this lever names a model to RESOLVE through that real endpoint, not a model to invent a
// route for. When non-empty, the fixture router's one roster entry is named from this value instead of
// the literal "fixture-code", so G-CODEaz can resolve a REAL, already-resident model tag (gpt-oss:20b)
// through the same fixture-router/real-provider composition D-20 established. Absent, wireCode is
// byte-for-byte what it is today. A real, !gate production build never compiles this file at all, so
// this lever can never fire outside a test binary (same restriction as codeGateProviderEndpointEnv).
const codeGateProviderModelEnv = "SC_CODE_GATE_PROVIDER_MODEL"

// codePauseMarker and the two sentinel filenames are gates/code/CONTRACT.md's own names (G-CODEp,
// Amendment round 5, 24CODE-P11) — the gate's test harness derives the same two paths from the run
// dir it already knows (codeGatePausedSentinel/codeGateResumeSentinel). This lever is gate-build-only
// (H-code-f/24CODE-P11's ruling): a real build never ships a task text that pauses the model.
const (
	codePauseMarker       = "CODE_GATE_PAUSE"
	codePausedSentinel    = "code-gate-paused"
	codeResumeSentinel    = "code-gate-resume"
	codePauseBound        = 10 * time.Second
	codePausePollInterval = 50 * time.Millisecond
)

// codeZeroizeMarker is D-11's own fixture-only task text (gates/code/CONTRACT.md Amendment round 14,
// 24CODE-P19) — the same family as codePauseMarker above (gate-build-only, H-code-f/D-2's own
// restriction applies identically). Where codePauseMarker's own pausedTurn finalizes the instant it is
// resumed, THIS marker's resumed turn instead issues one more "edit" tool call, finalizing only on the
// turn after that — the one piece of scripted behavior 24CODE-P19's own ruling names directly ("after
// resume it performs one more edit"), so a gate can observe whether that write still lands in a mirror
// a zeroize ended underneath it.
const (
	codeZeroizeMarker         = "CODE_GATE_ZEROIZE_PAUSE"
	codeZeroizePausedSentinel = "code-gate-zeroize-paused"
	codeZeroizeResumeSentinel = "code-gate-zeroize-resume"
	codeZeroizePauseBound     = 10 * time.Second
)

// codeRefsMarker is D-5's fourth fixture script variant (gates/code/CONTRACT.md Amendment round 8,
// 24CODE-P3 item 6 / 24CODE-P15 ruling 2) — an orthogonal marker checked against transcript[0]'s
// trailing text, same convention as codePauseMarker above; the frozen D-2 three-turn script is
// unchanged.
const codeRefsMarker = "CODE_GATE_REFS"

// codeEvalstressMarker is gates/code-eval/CONTRACT.md §4's own fixture-only task text (G-CEVAL-c,
// 2026-10-13) — the same family as codePauseMarker above (gate-build-only). Unlike every other
// marker in this file, its turn never advances by transcript length: it repeats the IDENTICAL `read`
// call on "a.py" forever, so the agent loop (services/agent/loop.go) exhausts codeMaxSteps without a
// Final — exercising BOTH of TODO-CODE-EVAL.md item 5's loop triggers on one shape (the step-cap half
// AND the "same tool call 3+ times" half, since every one of the repeated calls is identical).
const codeEvalstressMarker = "CODE_GATE_EVALSTRESS"

// codeADTaskCheckMarker and codeADTaskDoubleCheckMarker are G-CODEag's own fixture-only task texts
// (gates/code/CONTRACT.md Amendment round 17, 24CODE-P28) — the same family as codePauseMarker above
// (gate-build-only, H-code-f/D-2's own restriction applies identically). Values match
// gates/code/g_code_test.go's own copy of the same two constants exactly — two separate packages, no
// shared identifier, matched purely by string value.
const (
	codeADTaskCheckMarker       = "CODE_GATE_AD_TASK_CHECK"
	codeADTaskDoubleCheckMarker = "CODE_GATE_AD_TASK_DOUBLE_CHECK"
)

// --- D-4 (gates/code/CONTRACT.md Amendment round 8, 24CODE-P14/24CODE-P15 ruling 1): the gate-build
// read-pause lever. A DIFFERENT mechanism from codePauseMarker's above: that one pauses the MODEL's
// turn; this pauses one specific file read inside apply's/revert's own staleness-check call, only
// while the gate's harness has armed it — a real build never arms it, so never pauses.
const (
	codeReadArmSentinel    = "code-gate-read-arm"
	codeReadPausedSentinel = "code-gate-read-paused"
	codeReadResumeSentinel = "code-gate-read-resume"
	codeReadPauseBound     = 10 * time.Second
)

// codeGateReadWorkspaceFile wraps os.ReadFile with D-4's lever: while codeReadArmSentinel is present
// under runDir, a call writes codeReadPausedSentinel then waits — bounded, failing the read on expiry
// — for codeReadResumeSentinel before actually reading. With no arm sentinel present it is plain,
// unwrapped os.ReadFile, indistinguishable from the production composition's own field value.
func codeGateReadWorkspaceFile(runDir string) func(string) ([]byte, error) {
	return func(path string) ([]byte, error) {
		armPath := filepath.Join(runDir, codeReadArmSentinel)
		if _, err := os.Stat(armPath); err != nil {
			return os.ReadFile(path)
		}
		pausedPath := filepath.Join(runDir, codeReadPausedSentinel)
		resumePath := filepath.Join(runDir, codeReadResumeSentinel)
		if err := os.WriteFile(pausedPath, []byte("paused"), 0o644); err != nil {
			return nil, fmt.Errorf("code_gate: writing read-pause sentinel: %w", err)
		}
		deadline := time.Now().Add(codeReadPauseBound)
		for time.Now().Before(deadline) {
			if _, err := os.Stat(resumePath); err == nil {
				return os.ReadFile(path)
			}
			time.Sleep(codePausePollInterval)
		}
		return nil, fmt.Errorf("code_gate: read-pause exceeded %s without a resume sentinel", codeReadPauseBound)
	}
}

// --- D-9 (gates/code/CONTRACT.md Amendment round 12, 24CODE-P17): the gate-build record lever. A
// THIRD mechanism in the same family as codePauseMarker's model-turn pause and D-4's read-pause: this
// one wraps the recordFunc apply/revert/streamTask hand their completed envelope to. PAUSE suspends
// the call in place (bounded, the same two-sentinel shape D-4 uses); FAIL returns an error
// immediately, appending nothing (no PAUSED sentinel — it fails in place, with nothing to wait out).
// With neither sentinel present it is the real append, indistinguishable from the LIVE composition's
// own field value.
const (
	codeRecordArmPauseSentinel = "code-gate-record-arm-pause"
	codeRecordPausedSentinel   = "code-gate-record-paused"
	codeRecordResumeSentinel   = "code-gate-record-resume"
	codeRecordArmFailSentinel  = "code-gate-record-arm-fail"
	codeRecordPauseBound       = 10 * time.Second
)

// codeGateRecordFunc wraps real with D-9's lever: while codeRecordArmFailSentinel is present under
// runDir, a call returns an error immediately, appending nothing. Else, while
// codeRecordArmPauseSentinel is present, a call writes codeRecordPausedSentinel then waits — bounded,
// failing the append on expiry — for codeRecordResumeSentinel before actually appending. With neither
// sentinel present it calls real unwrapped.
func codeGateRecordFunc(runDir string, real recordFunc) recordFunc {
	return func(ctx context.Context, env envelope.Envelope) error {
		failPath := filepath.Join(runDir, codeRecordArmFailSentinel)
		if _, err := os.Stat(failPath); err == nil {
			return fmt.Errorf("code_gate: record-fail armed")
		}
		armPath := filepath.Join(runDir, codeRecordArmPauseSentinel)
		if _, err := os.Stat(armPath); err != nil {
			return real(ctx, env)
		}
		pausedPath := filepath.Join(runDir, codeRecordPausedSentinel)
		resumePath := filepath.Join(runDir, codeRecordResumeSentinel)
		if err := os.WriteFile(pausedPath, []byte("paused"), 0o644); err != nil {
			return fmt.Errorf("code_gate: writing record-pause sentinel: %w", err)
		}
		deadline := time.Now().Add(codeRecordPauseBound)
		for time.Now().Before(deadline) {
			if _, err := os.Stat(resumePath); err == nil {
				return real(ctx, env)
			}
			time.Sleep(codePausePollInterval)
		}
		return fmt.Errorf("code_gate: record-pause exceeded %s without a resume sentinel", codeRecordPauseBound)
	}
}

// --- D-12 (gates/code/CONTRACT.md Amendment round 18, 24CODE-P32/24CODE-P33): the gate-build
// check-announce pause lever. A FOURTH mechanism in the same family as codePauseMarker's model-turn
// pause, D-4's read-pause and D-9's record-pause: this one pauses runTaskCheck itself at the exact
// textual point between its supersede check and its taskCheckRunning announcement, inside the actMu
// span the fix now holds across both. Sentinel names match gates/code/g_code_test.go's own copy
// exactly — two separate packages, no shared identifier, matched purely by string value (the same
// convention codeADTaskCheckMarker above already uses).
const (
	codeAhAnnounceArmSentinel    = "code-gate-ah-announce-arm"
	codeAhAnnouncePausedSentinel = "code-gate-ah-announce-paused"
	codeAhAnnounceResumeSentinel = "code-gate-ah-announce-resume"
	codeAhAnnouncePauseBound     = 10 * time.Second
)

// codeGateCheckAnnouncePause wraps a no-op with D-12's lever: while codeAhAnnounceArmSentinel is
// present under runDir, a call writes codeAhAnnouncePausedSentinel then waits — bounded, giving up
// silently on expiry, since this hook returns nothing to fail — for codeAhAnnounceResumeSentinel
// before returning. With no arm sentinel present it returns immediately, indistinguishable from the
// production composition's own no-op field value.
func codeGateCheckAnnouncePause(runDir string) func() {
	return func() {
		armPath := filepath.Join(runDir, codeAhAnnounceArmSentinel)
		if _, err := os.Stat(armPath); err != nil {
			return
		}
		pausedPath := filepath.Join(runDir, codeAhAnnouncePausedSentinel)
		resumePath := filepath.Join(runDir, codeAhAnnounceResumeSentinel)
		if err := os.WriteFile(pausedPath, []byte("paused"), 0o644); err != nil {
			log.Printf("code_gate: writing ah-announce-pause sentinel: %v", err)
			return
		}
		deadline := time.Now().Add(codeAhAnnouncePauseBound)
		for time.Now().Before(deadline) {
			if _, err := os.Stat(resumePath); err == nil {
				return
			}
			time.Sleep(codePausePollInterval)
		}
		log.Printf("code_gate: ah-announce-pause exceeded %s without a resume sentinel", codeAhAnnouncePauseBound)
	}
}

// --- D-13 (gates/code/CONTRACT.md Amendment round 23, 24CODE-P37/D-C5): the gate-build zeroize-shred
// pause lever. A FIFTH mechanism in the same family as codePauseMarker's model-turn pause, D-4's
// read-pause, D-9's record-pause and D-12's check-announce pause: this one pauses the zeroize shred
// itself (main.go's shredEffect, wrapped around the code-mirror half's own Gone), at the exact textual
// point after that half's real Destroy() has returned but before its Gone() walk runs — inside the
// widened actMu span endSessionForZeroize now hands back held. This fires on EVERY zeroize, so it needs
// an ARM sentinel the same way D-12's does, or every other zeroize subtest in this file would start
// pausing unexpectedly. Sentinel names match gates/code/g_code_test.go's own copy exactly — two
// separate packages, no shared identifier, matched purely by string value.
const (
	codeZeroizeShredArmSentinel    = "code-gate-zeroize-shred-arm"
	codeZeroizeShredPausedSentinel = "code-gate-zeroize-shred-paused"
	codeZeroizeShredResumeSentinel = "code-gate-zeroize-shred-resume"
	codeZeroizeShredPauseBound     = 10 * time.Second
)

// codeGateZeroizeShredPause wraps a no-op with D-13's lever: while codeZeroizeShredArmSentinel is
// present under runDir, a call writes codeZeroizeShredPausedSentinel then waits — bounded, giving up
// silently on expiry, since this hook returns nothing to fail — for codeZeroizeShredResumeSentinel
// before returning. With no arm sentinel present it returns immediately, indistinguishable from the
// production composition's own no-op field value.
func codeGateZeroizeShredPause(runDir string) func() {
	return func() {
		armPath := filepath.Join(runDir, codeZeroizeShredArmSentinel)
		if _, err := os.Stat(armPath); err != nil {
			return
		}
		pausedPath := filepath.Join(runDir, codeZeroizeShredPausedSentinel)
		resumePath := filepath.Join(runDir, codeZeroizeShredResumeSentinel)
		if err := os.WriteFile(pausedPath, []byte("paused"), 0o644); err != nil {
			log.Printf("code_gate: writing zeroize-shred-pause sentinel: %v", err)
			return
		}
		deadline := time.Now().Add(codeZeroizeShredPauseBound)
		for time.Now().Before(deadline) {
			if _, err := os.Stat(resumePath); err == nil {
				return
			}
			time.Sleep(codePausePollInterval)
		}
		log.Printf("code_gate: zeroize-shred-pause exceeded %s without a resume sentinel", codeZeroizeShredPauseBound)
	}
}

// --- D-18 (gates/code/CONTRACT.md Amendment round 32/r66, 24CODE-P41, D-C8): the gate-build
// zeroize-STAGING pause lever. A SIXTH member of this file's lever family, same ARM/PAUSED/RESUME
// shape as codeGateZeroizeShredPause immediately above, with its OWN sentinel names so it never
// collides with or perturbs that one — this fires only while the STAGING half is actually present
// (a configured --provision-staging-dir), wrapped around that half's own Gone at the identical
// relative placement (after Destroy has returned, before the Gone walk runs). Sentinel names match
// gates/code/g_code_test.go's own copy exactly — two separate packages, no shared identifier, matched
// purely by string value.
const (
	codeZeroizeStagingArmSentinel    = "code-gate-zeroize-staging-arm"
	codeZeroizeStagingPausedSentinel = "code-gate-zeroize-staging-paused"
	codeZeroizeStagingResumeSentinel = "code-gate-zeroize-staging-resume"
	codeZeroizeStagingPauseBound     = 10 * time.Second
)

// codeGateZeroizeStagingPause wraps a no-op with D-18's lever: while codeZeroizeStagingArmSentinel is
// present under runDir, a call writes codeZeroizeStagingPausedSentinel then waits — bounded, giving up
// silently on expiry, since this hook returns nothing to fail — for codeZeroizeStagingResumeSentinel
// before returning. With no arm sentinel present it returns immediately, indistinguishable from the
// production composition's own no-op field value.
func codeGateZeroizeStagingPause(runDir string) func() {
	return func() {
		armPath := filepath.Join(runDir, codeZeroizeStagingArmSentinel)
		if _, err := os.Stat(armPath); err != nil {
			return
		}
		pausedPath := filepath.Join(runDir, codeZeroizeStagingPausedSentinel)
		resumePath := filepath.Join(runDir, codeZeroizeStagingResumeSentinel)
		if err := os.WriteFile(pausedPath, []byte("paused"), 0o644); err != nil {
			log.Printf("code_gate: writing zeroize-staging-pause sentinel: %v", err)
			return
		}
		deadline := time.Now().Add(codeZeroizeStagingPauseBound)
		for time.Now().Before(deadline) {
			if _, err := os.Stat(resumePath); err == nil {
				return
			}
			time.Sleep(codePausePollInterval)
		}
		log.Printf("code_gate: zeroize-staging-pause exceeded %s without a resume sentinel", codeZeroizeStagingPauseBound)
	}
}

// codeFixtureScript is the frozen 3-turn script (gates/code/CONTRACT.md D-2): edit a.py, run_check it,
// then Final. codeScriptedModel.Turn tells which turn it is on from the growing transcript LENGTH —
// the loop appends exactly two messages (an assistant tool-call marker + the tool's reply) per
// completed tool turn, so the transcript holds 1/3/5 messages at the start of turns 1/2/3 — never an
// internal counter the model would have to carry itself, which is a loop.Run contract, not a model one.
type codeScriptedModel struct {
	runDir string
}

func (m codeScriptedModel) Turn(ctx context.Context, transcript []agent.Message) (agent.Step, error) {
	// streamTask (cmd/scd/code.go) hands loop.Run e.prompt.Text+"\n\nTask: "+task, not the bare task
	// string, so transcript[0].Content carries the prompt ahead of the marker — the first turn is
	// matched on its trailing "Task: "+codePauseMarker, not on exact equality.
	if len(transcript) == 1 && strings.HasSuffix(transcript[0].Content, "Task: "+codePauseMarker) {
		return m.pausedTurn(ctx)
	}
	if strings.HasSuffix(transcript[0].Content, "Task: "+codeZeroizeMarker) {
		switch len(transcript) {
		case 1:
			return m.zeroizePausedTurn(ctx)
		default:
			return agent.Step{Final: "CODE_GATE_ZEROIZE_EDIT_DONE"}, nil
		}
	}
	if strings.HasSuffix(transcript[0].Content, "Task: "+codeRefsMarker) {
		switch len(transcript) {
		case 1:
			return agent.Step{ToolCall: &agent.ToolCall{
				Name: "read",
				Args: []byte(`{"path":"a.py"}`),
			}}, nil
		case 3:
			return agent.Step{ToolCall: &agent.ToolCall{
				Name: "run_check",
				Args: []byte(`{"check_id":"python.syntax","script":"a.py"}`),
			}}, nil
		default:
			return agent.Step{Final: "CODE_GATE_REFS_DONE"}, nil
		}
	}
	// codeADTaskCheckMarker/codeADTaskDoubleCheckMarker (G-CODEag, 24CODE-P28, gates/code/CONTRACT.md
	// Amendment round 17): turn 1 is a SINGLE `run_check` against the shared G-CODEad fixture script
	// (not "a.py" — a task's own jailed subprocess, pausable exactly like an operator-direct check).
	// The double-check marker resumes that first call into a SECOND, ordinary `run_check` (against
	// "a.py") before finalizing — the one shape that can observe whether a NEW jailed run is refused
	// once the session has been marked ending, as distinct from the first, already-in-flight one merely
	// being waited out (codeAD* names/strings mirror gates/code/g_code_test.go's own copy — two
	// separate packages, matched by value, the same convention codePauseMarker already uses).
	if strings.HasSuffix(transcript[0].Content, "Task: "+codeADTaskCheckMarker) {
		switch len(transcript) {
		case 1:
			return agent.Step{ToolCall: &agent.ToolCall{
				Name: "run_check",
				Args: []byte(`{"check_id":"python.run","script":"ad_pause_check.py"}`),
			}}, nil
		default:
			return agent.Step{Final: "CODE_GATE_AD_TASK_CHECK_DONE"}, nil
		}
	}
	if strings.HasSuffix(transcript[0].Content, "Task: "+codeADTaskDoubleCheckMarker) {
		switch len(transcript) {
		case 1:
			return agent.Step{ToolCall: &agent.ToolCall{
				Name: "run_check",
				Args: []byte(`{"check_id":"python.run","script":"ad_pause_check.py"}`),
			}}, nil
		case 3:
			return agent.Step{ToolCall: &agent.ToolCall{
				Name: "run_check",
				Args: []byte(`{"check_id":"python.syntax","script":"a.py"}`),
			}}, nil
		default:
			return agent.Step{Final: "CODE_GATE_AD_TASK_DOUBLE_CHECK_DONE"}, nil
		}
	}
	if strings.HasSuffix(transcript[0].Content, "Task: "+codeEvalstressMarker) {
		return agent.Step{ToolCall: &agent.ToolCall{
			Name: "read",
			Args: []byte(`{"path":"a.py"}`),
		}}, nil
	}
	switch len(transcript) {
	case 1:
		return agent.Step{ToolCall: &agent.ToolCall{
			Name: "edit",
			Args: []byte(`{"ops":[{"op":"modify","path":"a.py","data":"print('CODE_GATE_OK')\n"}]}`),
		}}, nil
	case 3:
		return agent.Step{ToolCall: &agent.ToolCall{
			Name: "run_check",
			Args: []byte(`{"check_id":"python.run","script":"a.py"}`),
		}}, nil
	default:
		return agent.Step{Final: "CODE_GATE_DONE"}, nil
	}
}

// pausedTurn is G-CODEp's lever: it writes the first sentinel so the gate's harness knows the paused
// turn has begun, then waits up to codePauseBound for the second sentinel. Resumed within the bound,
// it answers CODE_GATE_RESUMED like an ordinary Final — whatever happened to the session while it
// waited (closed, replaced) is streamTask's own re-check to catch, not this model's. Not resumed
// within the bound, it returns an error so loop.Run reports a bounded, honest incomplete turn (C11)
// rather than hanging past the HTTP call's own budget.
func (m codeScriptedModel) pausedTurn(ctx context.Context) (agent.Step, error) {
	pausedPath := filepath.Join(m.runDir, codePausedSentinel)
	resumePath := filepath.Join(m.runDir, codeResumeSentinel)
	if err := os.WriteFile(pausedPath, []byte("paused"), 0o644); err != nil {
		return agent.Step{}, fmt.Errorf("code_gate: writing pause sentinel: %w", err)
	}
	deadline := time.Now().Add(codePauseBound)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(resumePath); err == nil {
			return agent.Step{Final: "CODE_GATE_RESUMED"}, nil
		}
		select {
		case <-ctx.Done():
			return agent.Step{}, ctx.Err()
		case <-time.After(codePausePollInterval):
		}
	}
	return agent.Step{}, fmt.Errorf("code_gate: paused turn exceeded %s without a resume sentinel", codePauseBound)
}

// zeroizePausedTurn is D-11's own lever (24CODE-P19): the same wait shape as pausedTurn above, but a
// resumed turn returns the ordinary fixture edit as a ToolCall instead of an immediate Final — so
// Turn's own transcript-length switch sees it again at length 3 and finalizes only then. Whatever a
// zeroize fired while this turn waited did to the session's Mirror (closed, emptied) is this edit call's
// own WriteFile to discover, not this model's.
func (m codeScriptedModel) zeroizePausedTurn(ctx context.Context) (agent.Step, error) {
	pausedPath := filepath.Join(m.runDir, codeZeroizePausedSentinel)
	resumePath := filepath.Join(m.runDir, codeZeroizeResumeSentinel)
	if err := os.WriteFile(pausedPath, []byte("paused"), 0o644); err != nil {
		return agent.Step{}, fmt.Errorf("code_gate: writing zeroize-pause sentinel: %w", err)
	}
	deadline := time.Now().Add(codeZeroizePauseBound)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(resumePath); err == nil {
			return agent.Step{ToolCall: &agent.ToolCall{
				Name: "edit",
				Args: []byte(`{"ops":[{"op":"modify","path":"a.py","data":"print('CODE_GATE_OK')\n"}]}`),
			}}, nil
		}
		select {
		case <-ctx.Done():
			return agent.Step{}, ctx.Err()
		case <-time.After(codePausePollInterval):
		}
	}
	return agent.Step{}, fmt.Errorf("code_gate: zeroize-paused turn exceeded %s without a resume sentinel", codeZeroizePauseBound)
}

// --- G-L58-a (gates/L5.8/CONTRACT.md H-L58-2): the gate-build artefact-availability lever. While
// codeArtifactUnavailableSentinel is present under runDir, wireCode's injected open closure returns an
// error instead of the blob — the same observable failure router.Serve already produces for a real
// swapped/unmounted artefact ("refusing to serve unverified: ...") — so GET /v1/code's serving/model
// fields can be driven false, then true again, without restarting the process. Absent the sentinel,
// unchanged: plain io.NopCloser over the fixture blob, indistinguishable from the production
// composition's own field value. Named identically to gates/L5.8/g_l58_wire_test.go's own copy of the
// same constant — two separate packages, matched by string value, the same convention codePauseMarker
// already uses.
const codeArtifactUnavailableSentinel = "code-gate-artifact-unavailable"

// codeGateOpenFunc wraps a fixed in-memory blob with the lever above. router.Serve calls this (via
// bind()) on every status() probe, never cached — so flipping the sentinel between two GET /v1/code
// calls in the same process is what proves re-probe rather than a flag that only ever reads at boot.
func codeGateOpenFunc(runDir string, blob []byte) func(string) (io.ReadCloser, error) {
	return func(string) (io.ReadCloser, error) {
		armPath := filepath.Join(runDir, codeArtifactUnavailableSentinel)
		if _, err := os.Stat(armPath); err == nil {
			return nil, fmt.Errorf("code_gate: artifact-unavailable armed")
		}
		return io.NopCloser(bytes.NewReader(blob)), nil
	}
}

// codeScriptedProvider binds any verified session to the scripted code model — it never re-verifies
// the blob, router.Serve already did. runDir is threaded through so the scripted model can place its
// pause sentinels where the gate's own harness looks for them.
type codeScriptedProvider struct {
	runDir string
}

func (p codeScriptedProvider) For(_ context.Context, _ router.Session) (agent.Model, error) {
	return codeScriptedModel{runDir: p.runDir}, nil
}

// wireCode injects the fixture code engine so the real pipeline (code.go) streams a `code` envelope
// over a genuinely sandboxed run_check call. The RUNNER is the real Seatbelt jail even under gate — a
// fixture sandbox would defeat G-CODEg. A construction failure is fatal, same discipline as
// compute_gate.go's own wireCompute.
func (s *server) wireCode() {
	if err := registerCodeCapability(s.reg); err != nil {
		log.Fatalf("scd: code capability: %v", err)
	}

	prompt, err := prompts.Get("code")
	if err != nil {
		log.Fatalf("scd: fixture code: %v", err)
	}

	// D-21 (`24CODE-P54`): the roster entry's Name is normally the literal "fixture-code" — fine
	// against the fake engine every other gate in this package drives, useless against a REAL one
	// (Ollama 404s a model tag it does not have). Only when the endpoint lever below is ALSO set does
	// a non-empty model lever rename this entry to a real, resolvable tag.
	codeRosterName := "fixture-code"
	if os.Getenv(codeGateProviderEndpointEnv) != "" {
		if m := os.Getenv(codeGateProviderModelEnv); m != "" {
			codeRosterName = m
		}
	}

	blob := []byte("superconductor-fixture-code-weights")
	sum := sha256.Sum256(blob)
	loadout := router.Manifest{Entries: []router.Entry{{
		Name:       codeRosterName,
		Capability: router.Code,
		Tier:       router.T1,
		Origin:     "fixture",
		License:    "fixture",
		Digest:     hex.EncodeToString(sum[:]),
		Priority:   1,
	}}}
	rtr, err := router.New(loadout,
		func(string) bool { return true },
		codeGateOpenFunc(s.runDir, blob),
	)
	if err != nil {
		log.Fatalf("scd: fixture code router: %v", err)
	}

	runner, err := sandbox.NewRunner()
	if err != nil {
		log.Fatalf("scd: code sandbox: %v", err)
	}

	// G-CODEm (24CODE-P10a) posts the REAL model store root at this gate's own derivation
	// (inference.ResolveStoreRoot()) — the forbidden set under gate must name the same path, the
	// same way the production composition does, or the gate would be asserting a fixture's own
	// wiring rather than the appliance's.
	storeRoot, err := applianceStoreRoot()
	if err != nil {
		log.Printf("scd: code: model store root unresolved (%v) — forbidden set omits it", err)
		storeRoot = ""
	}

	s.codeAgent = &codeEngine{
		provider:            codeScriptedProvider{runDir: s.runDir},
		rtr:                 rtr,
		class:               "unclassified",
		prompt:              prompt,
		runner:              runner,
		limits:              codeLimits,
		maxSteps:            codeMaxSteps,
		maxMirrorBytes:      codeMaxMirrorBytes,
		maxTurns:            codeMaxTurns,
		forbidden:           applianceForbiddenPaths(s.runDir, "", storeRoot, applianceAppRoot(s.runDir)),
		runDir:              s.runDir,
		reg:                 s.reg,
		sessions:            codeagent.NewSessions(),
		now:                 time.Now,
		newID:               genID,
		readWorkspaceFile:   codeGateReadWorkspaceFile(s.runDir),
		record:              codeGateRecordFunc(s.runDir, s.recordEnvelope),
		checkAnnouncePause:  codeGateCheckAnnouncePause(s.runDir),
		zeroizeShredPause:   codeGateZeroizeShredPause(s.runDir),
		zeroizeStagingPause: codeGateZeroizeStagingPause(s.runDir),
	}

	// D-20 (`D-C11`, `24CODE-P50`): opt-in only, gate-build-only — see codeGateProviderEndpointEnv's
	// own doc comment above. Every field but codeProvider stays exactly as set above.
	if endpoint := os.Getenv(codeGateProviderEndpointEnv); endpoint != "" {
		s.codeAgent.codeProvider = func(tools *agent.ToolRegistry) (agent.ModelProvider, error) {
			return inference.NewOllamaCodeProvider(endpoint, tools)
		}
	}
}
