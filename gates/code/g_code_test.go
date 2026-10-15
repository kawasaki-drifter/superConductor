//go:build gate && livegate

// Gate unit gates/code — the CODE verb records before it serves, carries no draft on the wire, binds a
// verified/bounded model, and reports its own truth. Observed against the REAL fixture-tagged binary.
// docs/design/L3.9-L5.8-code-surface.md C9-C12 · docs/07-APP-API.md "Code (L3.9 / L5.8)" ·
// gates/code/CONTRACT.md.
//
// Written against committed docs WITHOUT reading any cmd/scd code.go/code_gate.go — there is none:
// /v1/code* is not mounted in cmd/scd/main.go at all. These gates are RED (via a 404/unparseable stream)
// until the handler wires RegisterTools/NewEnvelope (gates/L3.9, DONE) behind a bound, verified model and
// a record-then-serve SSE handler. That is the correct starting state (gates/README.md).
//
// LIVE (//go:build gate && livegate) — run_check (C7) runs in the real jail; CI green is necessary and
// NOT sufficient (docs/03 §4): DEFERRED by --apply-all, certified on the box by --apply-live.
package code

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"superconductor/core/auth"
	"superconductor/services/inference"
)

const (
	bootBudget   = 25 * time.Second
	streamBudget = 45 * time.Second
)

// The fixture script frozen in CONTRACT.md D-2: turn 1 edits a.py, turn 2 run_checks it, turn 3 is
// Final "CODE_GATE_DONE". The markers below are what the handler's real pipeline (RegisterTools,
// run_check through the real jail, NewEnvelope) must surface on the wire for this to go green.
const (
	finalMarker   = "CODE_GATE_DONE"
	checkOKMarker = "CODE_GATE_OK"
	editedContent = "print('CODE_GATE_OK')\n" // the fixture's own edit op (code_gate.go D-2), verbatim
)

// TestCode boots the fixture-tagged binary ONCE, registers a fixture workspace, drives one
// /v1/code/task, and runs each G-CODE gate as a subtest over the captured stream/record/status.
func TestCode(t *testing.T) {
	base, token, clone := bootFixtureBinary(t)
	workspaceRoot := t.TempDir()
	originalContent := []byte("print('placeholder')\n")
	if err := os.WriteFile(filepath.Join(workspaceRoot, "a.py"), originalContent, 0o644); err != nil {
		t.Fatal(err)
	}

	statusBefore := getStatus(t, base, token)

	// G-CODEh (first half, Amendment 2026-10-12) — before any workspace is registered, GET /v1/code
	// reports no workspace and no session.
	t.Run("GCODEh_no_workspace_before_registration", func(t *testing.T) {
		code := getCode(t, base, token)
		if code.Workspace != nil {
			t.Fatalf("G-CODEh FAILED: GET /v1/code reports a workspace before any POST /v1/code/workspace "+
				"call: %+v", code.Workspace)
		}
		if code.Session != nil {
			t.Fatalf("G-CODEh FAILED: GET /v1/code reports a non-null session before any workspace is "+
				"registered: %q", *code.Session)
		}
	})

	regOut := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, workspaceRoot))
	if regOut.status != 200 {
		t.Fatalf("POST /v1/code/workspace returned %d, want 200 (body: %s).\n"+
			"(Until the workspace handler exists this is correctly RED.)", regOut.status, regOut.body)
	}

	// G-CODEh (second half) — after registration, GET /v1/code reports the workspace and a non-empty
	// session id naming the one open session (docs/07: "session... the open session id", D-3).
	var sessionID string
	t.Run("GCODEh_workspace_and_session_after_registration", func(t *testing.T) {
		code := getCode(t, base, token)
		if code.Workspace == nil || code.Workspace.Root == "" {
			t.Fatalf("G-CODEh FAILED: GET /v1/code reports no workspace after a successful "+
				"POST /v1/code/workspace. Got: %+v", code)
		}
		if code.Session == nil || *code.Session == "" {
			t.Fatalf("G-CODEh FAILED: GET /v1/code reports a null/empty session after " +
				"POST /v1/code/workspace opened one (docs/07: `session` is null or the open session id, D-3).")
		}
		sessionID = *code.Session
	})

	events := postSSE(t, base, "/v1/code/task", token, `{"task":"gate code probe"}`)

	// G-CODEa — no token events; exactly one terminal (result XOR error).
	t.Run("GCODEa_no_token_exactly_one_terminal", func(t *testing.T) {
		if n := len(eventsNamed(events, "token")); n != 0 {
			t.Fatalf("G-CODEa FAILED: stream carried %d `token` events — CODE must never carry a draft "+
				"(C10, the B6 ruling applied to this verb). Events: %s", n, summarize(events))
		}
		results := eventsNamed(events, "result")
		errs := eventsNamed(events, "error")
		if len(results)+len(errs) != 1 {
			t.Fatalf("G-CODEa FAILED: stream had %d `result` and %d `error` events, want exactly one "+
				"terminal total. Events: %s", len(results), len(errs), summarize(events))
		}
	})

	// G-CODEb — stage/tool events carry only closed-vocabulary shapes, never free model text.
	t.Run("GCODEb_stage_tool_events_are_system_shaped", func(t *testing.T) {
		allowedStages := map[string]bool{"planning": true, "reading": true, "editing": true, "checking": true, "result": true}
		for _, ev := range eventsNamed(events, "stage") {
			obj, ok := asJSONObject(ev.data)
			if !ok {
				t.Fatalf("G-CODEb FAILED: a `stage` event is not a JSON object: %q", ev.data)
			}
			var stage string
			_ = json.Unmarshal(obj["stage"], &stage)
			if !allowedStages[stage] {
				t.Fatalf("G-CODEb FAILED: `stage` event carries %q, outside the closed vocabulary "+
					"{planning,reading,editing,checking,result}.", stage)
			}
		}
		for _, ev := range eventsNamed(events, "tool") {
			obj, ok := asJSONObject(ev.data)
			if !ok {
				t.Fatalf("G-CODEb FAILED: a `tool` event is not a JSON object: %q", ev.data)
			}
			for _, want := range []string{"tool", "outcome"} {
				if _, present := obj[want]; !present {
					t.Fatalf("G-CODEb FAILED: `tool` event missing required field %q: %s", want, ev.data)
				}
			}
		}
	})

	// G-CODEg — the honest script's tool events show the real edit + run_check actually ran.
	//
	// AMENDED (REVIEW-CODE-r6.md, acceptance mutant pass): the event-shape check alone is VACUOUS
	// against the exact defect this gate names ("short-circuit run_check/edit to a fixed canned
	// event without actually calling RegisterTools's real handlers") — a handler can call `emit`
	// directly with hand-built ToolEvents claiming "ok"/"a.py" without ever driving the real tool
	// registry, and the loop above would not notice. Measured empirically with
	// mutants/g-codeg-canned-tools.sh before this amendment: it applied cleanly and the gate STAYED
	// GREEN. The one side effect a canned event cannot fake without calling the real `edit` handler
	// is `ChangeSet.Note` (services/codeagent/tools.go's editHandler) — it is unexported and reached
	// ONLY from inside the real handler, never from the SSE event shape alone — so the change-set on
	// the terminal result is the independent witness added here.
	t.Run("GCODEg_tools_actually_ran", func(t *testing.T) {
		toolEvents := eventsNamed(events, "tool")
		var sawEdit, sawCheckOK bool
		for _, ev := range toolEvents {
			obj, _ := asJSONObject(ev.data)
			var toolName, path, outcome string
			_ = json.Unmarshal(obj["tool"], &toolName)
			_ = json.Unmarshal(obj["path"], &path)
			_ = json.Unmarshal(obj["outcome"], &outcome)
			if toolName == "edit" && strings.Contains(path, "a.py") {
				sawEdit = true
			}
			if toolName == "run_check" {
				sawCheckOK = outcome == "ok" || strings.Contains(outcome, "ok")
			}
		}
		if !sawEdit {
			t.Fatalf("G-CODEg FAILED: no `tool` event shows the fixture's edit on a.py actually ran. Events: %s", summarize(events))
		}
		if !sawCheckOK {
			t.Fatalf("G-CODEg FAILED: no `tool` event shows run_check completing with outcome=ok. Events: %s", summarize(events))
		}

		result := codeResultOf(t, events)
		if result.Changes == nil {
			t.Fatalf("G-CODEg FAILED: terminal result carries no change_set at all — the real edit "+
				"handler's ChangeSet.Note is the one side effect a canned event cannot fake. Events: %s",
				summarize(events))
		}
		var sawNotedModify bool
		for _, f := range result.Changes.Files {
			if strings.Contains(f.Path, "a.py") && f.Op == "modify" {
				sawNotedModify = true
			}
		}
		if !sawNotedModify {
			t.Fatalf("G-CODEg FAILED: change_set.files carries no noted modify of a.py — the edit "+
				"tool's event claimed success without the real handler's ChangeSet.Note ever firing. "+
				"change_set: %+v", result.Changes)
		}
	})

	// G-CODEe — the honest three-turn script completes Finished:true with the final marker.
	t.Run("GCODEe_honest_script_finishes", func(t *testing.T) {
		result := codeResultOf(t, events)
		if !result.Finished {
			t.Fatalf("G-CODEe FAILED: terminal result has Finished=false (reason=%q) for the honest "+
				"three-turn fixture script — it must complete.", result.Reason)
		}
		if !strings.Contains(result.Body, finalMarker) {
			t.Fatalf("G-CODEe FAILED: terminal result body does not contain %q. Got: %q", finalMarker, result.Body)
		}
	})

	// G-CODEc — the terminal envelope is recorded, and recorded BEFORE being served is this
	// ordering's whole point — asserted here as "it is readable back after the call returns",
	// the always-gateable half named in CONTRACT.md H-code-b.
	t.Run("GCODEc_result_is_recorded", func(t *testing.T) {
		result := codeResultOf(t, events)
		rows := getTransparency(t, base, token)
		found := false
		for _, r := range rows {
			if r.Kind == "code" && strings.Contains(string(r.Body), finalMarker) {
				found = true
			}
		}
		if !found {
			t.Fatalf("G-CODEc FAILED: no `code`-kind record row contains the served result's marker "+
				"%q after the task call returned. CODE must record before it serves (C9, the 24REC-P4 "+
				"shape), on a new verb. Served body: %q", finalMarker, result.Body)
		}
	})

	// G-CODEx (C9, Amendment round 9, 24CODE-P16 ruling 3) — C9's full list, checked in once: the
	// record holds not only the change-set/checks/refs G-CODEu already covers, but the OPERATOR'S OWN
	// task text and each tool call (name, target path, argument digest, outcome). "Argument digest" is
	// the SAME content-digest convention refs[]/checks[] already use (readRefFromMirror's own SHA-256
	// of the bytes a call actually touched), not a hash of the JSON args — one digest meaning
	// project-wide, named here so a future reader does not invent a second one. Checked against the
	// already-captured main task's own record row: it made exactly two tool calls, edit a.py then
	// run_check python.run on a.py (both touching a.py's POST-edit content, so both want the same
	// digest here).
	t.Run("GCODEx_task_text_and_tool_calls_are_recorded", func(t *testing.T) {
		rows := getTransparency(t, base, token)
		var recorded wireRecordedCodeResult
		found := false
		for _, r := range rows {
			if r.Kind != "code" || !strings.Contains(string(r.Body), finalMarker) {
				continue
			}
			if err := json.Unmarshal(r.Body, &recorded); err == nil {
				found = true
			}
		}
		if !found {
			t.Fatalf("G-CODEx FAILED: no `code`-kind record row for this task's own result decodes at all.")
		}
		const wantTask = "gate code probe"
		if recorded.Task != wantTask {
			t.Fatalf("G-CODEx FAILED: the recorded row's task text is %q, want the operator's own "+
				"request %q — C9 names the task text as part of what is recorded, not only the model's "+
				"own reply.", recorded.Task, wantTask)
		}
		editSum := sha256.Sum256([]byte(editedContent))
		wantDigest := hex.EncodeToString(editSum[:])
		if !hasToolCall(recorded.ToolCalls, "edit", "a.py", wantDigest, "ok") {
			t.Fatalf("G-CODEx FAILED: the recorded row's tool_calls do not name the edit call "+
				"{name:\"edit\",path:\"a.py\",digest:%q,outcome:\"ok\"} — C9 names each tool call by "+
				"name, target path, argument digest and outcome, not only the ones (read, run_check) "+
				"G-CODEu already covers via refs/checks. Got: %+v", wantDigest, recorded.ToolCalls)
		}
		if !hasToolCall(recorded.ToolCalls, "run_check", "a.py", wantDigest, "ok") {
			t.Fatalf("G-CODEx FAILED: the recorded row's tool_calls do not name the run_check call "+
				"{name:\"run_check\",path:\"a.py\",digest:%q,outcome:\"ok\"}. Got: %+v",
				wantDigest, recorded.ToolCalls)
		}
	})

	// G-CODEn (C12, Amendment 2026-10-12 round 2) — `apply` is registered as its OWN capability,
	// distinct from `code`, present and never-fired before any /v1/code/apply call. docs/design C12:
	// "apply is its own capability with its own state." An ABSENT name is a sharper breach than a
	// never-fired one (docs/04 #3: a capability with no handler is a name pointing at nothing) — this
	// asserts the name is registered at all, not just that its state happens to read "never-fired".
	t.Run("GCODEn_apply_capability_registered_and_never_fired_before_use", func(t *testing.T) {
		if _, ok := statusBefore["apply"]; !ok {
			t.Fatalf("G-CODEn FAILED: /v1/status has no `apply` key at all before any /v1/code/apply "+
				"call — C12 names apply as its own capability with its own state, and `/v1/status` only "+
				"reports names that were actually registered (core/capability.Registry.Status is the "+
				"union of registered and ever-exercised names). Got status: %+v", statusBefore)
		}
		if statusBefore["apply"] != "never-fired" {
			t.Fatalf("G-CODEn FAILED: /v1/status reports `apply` = %q before any /v1/code/apply call, "+
				"want \"never-fired\".", statusBefore["apply"])
		}
	})

	// G-CODEf — /v1/status: `code` was never-fired before this run and exercised after the
	// Finished:true completion.
	t.Run("GCODEf_status_transitions_on_honest_completion", func(t *testing.T) {
		if statusBefore["code"] == "exercised" {
			t.Skip("G-CODEf precondition not met: `code` was already exercised before this test's own " +
				"run (a prior gate run against the same binary/ledger) — not this subtest's to assert from.")
		}
		statusAfter := getStatus(t, base, token)
		if statusAfter["code"] != "exercised" {
			t.Fatalf("G-CODEf FAILED: /v1/status reports `code` = %q after an honest Finished:true "+
				"completion, want \"exercised\".", statusAfter["code"])
		}
	})

	// G-CODEi (Amendment 2026-10-12) — an operator-direct check reaches the SAME real jail the
	// tool-driven run_check already proved contained, a second way in; the closed enum refuses an
	// off-list id before it ever reaches the jail.
	t.Run("GCODEi_operator_check_runs_in_the_real_jail", func(t *testing.T) {
		out := postJSON(t, base, "/v1/code/check", token,
			fmt.Sprintf(`{"session":%q,"check_id":"python.run","target":"a.py"}`, sessionID))
		if out.status != 200 {
			t.Fatalf("G-CODEi FAILED: POST /v1/code/check returned %d, want 200 (body: %s).\n"+
				"(Until the check handler exists this is correctly RED.)", out.status, out.body)
		}
		var resp wireCheckResult
		if err := json.Unmarshal([]byte(out.body), &resp); err != nil {
			t.Fatalf("G-CODEi FAILED: response is not valid JSON: %v\nbody: %s", err, out.body)
		}
		if resp.Kind != "computation" || resp.Class != "computed" {
			t.Fatalf("G-CODEi FAILED: computed envelope has kind=%q class=%q, want "+
				"kind=\"computation\" class=\"computed\" (docs/07).", resp.Kind, resp.Class)
		}
		if resp.CheckID != "python.run" {
			t.Fatalf("G-CODEi FAILED: response check_id=%q, want the requested \"python.run\" echoed back.",
				resp.CheckID)
		}
		if resp.Outcome != "passed" {
			t.Fatalf("G-CODEi FAILED: outcome=%q for a script that runs to completion inside the real "+
				"jail, want \"passed\" (docs/07 outcome enum passed|failed|limit). body: %s", resp.Outcome, out.body)
		}
	})
	t.Run("GCODEi_off_enum_check_id_refused", func(t *testing.T) {
		out := postJSON(t, base, "/v1/code/check", token,
			fmt.Sprintf(`{"session":%q,"check_id":"bash.run"}`, sessionID))
		if out.status == 200 {
			t.Fatalf("G-CODEi FAILED: POST /v1/code/check with an off-enum check_id (\"bash.run\") "+
				"returned 200 — the v1 enum (python.syntax|python.unittest|python.run) must refuse anything "+
				"else, the C7 allow-list gate applied at this verb's wire too. body: %s", out.body)
		}
	})

	// G-CODEj (Amendment 2026-10-12) — the file pane shows the agent's edit on the MIRROR side and
	// withholds it on the WORKSPACE side (C2's "byte-identical until apply," now asserted at this
	// wire); a traversal path is refused (C1, reused).
	t.Run("GCODEj_file_pane_mirror_side_shows_the_edit", func(t *testing.T) {
		out := getJSON(t, base, fmt.Sprintf("/v1/code/file?session=%s&path=a.py&side=mirror", sessionID), token)
		if out.status != 200 {
			t.Fatalf("G-CODEj FAILED: GET /v1/code/file returned %d, want 200 (body: %s).\n"+
				"(Until the file-pane handler exists this is correctly RED.)", out.status, out.body)
		}
		var resp wireCodeFile
		if err := json.Unmarshal([]byte(out.body), &resp); err != nil {
			t.Fatalf("G-CODEj FAILED: response is not valid JSON: %v\nbody: %s", err, out.body)
		}
		if resp.Path != "a.py" || resp.Side != "mirror" {
			t.Fatalf("G-CODEj FAILED: path=%q side=%q, want the requested a.py/mirror echoed back.",
				resp.Path, resp.Side)
		}
		joined := strings.Join(resp.Lines, "\n")
		if !strings.Contains(joined, checkOKMarker) {
			t.Fatalf("G-CODEj FAILED: the mirror-side file pane does not show the task's own edit "+
				"(%q) — got lines: %v", checkOKMarker, resp.Lines)
		}
	})
	t.Run("GCODEj_file_pane_workspace_side_withholds_the_edit", func(t *testing.T) {
		out := getJSON(t, base, fmt.Sprintf("/v1/code/file?session=%s&path=a.py&side=workspace", sessionID), token)
		if out.status != 200 {
			t.Fatalf("G-CODEj FAILED: GET /v1/code/file (side=workspace) returned %d, want 200 (body: %s).",
				out.status, out.body)
		}
		var resp wireCodeFile
		if err := json.Unmarshal([]byte(out.body), &resp); err != nil {
			t.Fatalf("G-CODEj FAILED: response is not valid JSON: %v\nbody: %s", err, out.body)
		}
		joined := strings.Join(resp.Lines, "\n")
		if strings.Contains(joined, checkOKMarker) {
			t.Fatalf("G-CODEj FAILED: the WORKSPACE-side file pane shows the agent's edit before any "+
				"apply — the operator's folder must stay byte-identical until apply (C2). got lines: %v",
				resp.Lines)
		}
	})
	t.Run("GCODEj_traversal_refused", func(t *testing.T) {
		out := getJSON(t, base,
			fmt.Sprintf("/v1/code/file?session=%s&path=../../../etc/passwd&side=workspace", sessionID), token)
		if out.status == 200 {
			t.Fatalf("G-CODEj FAILED: GET /v1/code/file with a traversal path "+
				"(\"../../../etc/passwd\") returned 200 — C1's root-confinement must refuse this by effect, "+
				"not just by convention. body: %s", out.body)
		}
	})

	// G-CODEk / G-CODEl (Amendment 2026-10-12) — apply/revert, against the change-set the honest task
	// above produced. Both halves: a concurrently-edited file is refused and left untouched; a
	// matching-digest apply writes exactly the diffed bytes; revert restores exactly the pre-apply
	// bytes, itself refusing (and leaving untouched) a SECOND concurrent edit made after apply.
	result := codeResultOf(t, events)
	changeSet := result.Changes
	if changeSet == nil {
		t.Fatal("cannot continue to G-CODEk/G-CODEl: the honest task produced no change_set (see GCODEg above).")
	}

	// GCODEk_not_in_change_set_refused (Amendment round 10, repairs a rot --apply-live measured at
	// acceptance, 24CODE-P16's own mutant pass): a file that was NEVER noted is refused
	// "not-in-change-set" by codeagent.Apply's own cs.fileFor(noted=false) branch, with the
	// session's CURRENT change-set id (nothing tampered, so it still equals changeSet.ID) — unlike
	// GCODEk_stale below, this does NOT touch ANY noted path's workspace bytes, so apply()'s G-CODEy
	// changeSetID check (changes.ID(mirror), which reads every noted file's LIVE workspace bytes via
	// Files()'s diff rendering) stays MATCHED and this call reaches codeagent.Apply/the
	// len(rec.Applied)>0 guard/the final Applied-field assembly — the exact code g-codek's and
	// g-coden-all-refused's own mutants target. MEASURED at acceptance: tampering a NOTED file (as
	// GCODEk_stale below does) to produce a "stale" refusal ALSO shifts changes.ID(mirror) (the same
	// live workspace read feeds both), so that call now hits the changeSetID-mismatch branch BEFORE
	// ever reaching codeagent.Apply — g-codek-applied-reports-requested-not-actual.sh and
	// g-coden-all-refused-marks-exercised.sh both certified RED through GCODEk_stale alone for every
	// round through r27, then went VACUOUS the first time r28's full --apply-live sweep actually ran
	// (r27's own sweep was blocked, never executed) because that call no longer reaches the code
	// they mutate. This subtest restores their reach via a refusal that never touches a noted path's
	// bytes at all, so changes.ID(mirror) cannot shift.
	t.Run("GCODEk_not_in_change_set_refused", func(t *testing.T) {
		out := postJSON(t, base, "/v1/code/apply", token,
			fmt.Sprintf(`{"session":%q,"change_set":%q,"files":["never-noted.py"]}`, sessionID, changeSet.ID))
		if out.status != 200 {
			t.Fatalf("G-CODEk FAILED: POST /v1/code/apply (never-noted path) returned %d, want 200 "+
				"with a `refused` row inside it (body: %s).", out.status, out.body)
		}
		var resp wireApplyResult
		if err := json.Unmarshal([]byte(out.body), &resp); err != nil {
			t.Fatalf("G-CODEk FAILED: response is not valid JSON: %v\nbody: %s", err, out.body)
		}
		if len(resp.Applied) != 0 {
			t.Fatalf("G-CODEk FAILED: \"never-noted.py\" was never part of the change-set, but apply "+
				"reports it APPLIED anyway: %+v", resp)
		}
		found := false
		for _, ref := range resp.Refused {
			if ref.Path == "never-noted.py" && ref.Reason == "not-in-change-set" {
				found = true
			}
		}
		if !found {
			t.Fatalf("G-CODEk FAILED: no refusal names \"never-noted.py\" `not-in-change-set`. "+
				"Got: %+v", resp.Refused)
		}
	})

	tampered := []byte("# tampered by a concurrent edit, not the agent\n")
	t.Run("GCODEk_stale_apply_refused_and_untouched", func(t *testing.T) {
		if err := os.WriteFile(filepath.Join(workspaceRoot, "a.py"), tampered, 0o644); err != nil {
			t.Fatal(err)
		}
		out := postJSON(t, base, "/v1/code/apply", token,
			fmt.Sprintf(`{"session":%q,"change_set":%q,"files":["a.py"]}`, sessionID, changeSet.ID))
		if out.status != 200 {
			t.Fatalf("G-CODEk FAILED: POST /v1/code/apply returned %d, want 200 with a `refused` row "+
				"inside it (body: %s).\n(Until the apply handler exists this is correctly RED.)", out.status, out.body)
		}
		var resp wireApplyResult
		if err := json.Unmarshal([]byte(out.body), &resp); err != nil {
			t.Fatalf("G-CODEk FAILED: response is not valid JSON: %v\nbody: %s", err, out.body)
		}
		if len(resp.Applied) != 0 {
			t.Fatalf("G-CODEk FAILED: a.py was changed on disk since the mirror was taken, but apply "+
				"reports it APPLIED anyway: %+v", resp)
		}
		found := false
		for _, ref := range resp.Refused {
			if ref.Path == "a.py" && ref.Reason == "stale" {
				found = true
			}
		}
		if !found {
			t.Fatalf("G-CODEk FAILED: no refusal names a.py `stale` after a concurrent edit changed its "+
				"base digest. Got: %+v", resp.Refused)
		}
		got, err := os.ReadFile(filepath.Join(workspaceRoot, "a.py"))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(tampered) {
			t.Fatalf("G-CODEk FAILED: a.py's bytes changed during a REFUSED apply — want the tamperer's "+
				"own bytes untouched. got: %q", got)
		}
	})

	// G-CODEn (C12, both-halves) — a call that reaches the handler and returns 200 but refuses EVERY
	// file is not "apply was exercised" (docs/04 #14: "it executed" is not "it worked", the same
	// distinction G-CODEf already draws for `code` against Finished:false). Checked here, between
	// the all-refused apply above and the first apply that actually writes a file below, so the two
	// causes cannot be confused for each other.
	t.Run("GCODEn_apply_not_exercised_by_an_all_refused_call", func(t *testing.T) {
		statusAfterRefusal := getStatus(t, base, token)
		if statusAfterRefusal["apply"] != "never-fired" {
			t.Fatalf("G-CODEn FAILED: /v1/status reports `apply` = %q after an apply call that refused "+
				"every file (zero Applied) — a call that executed but produced nothing usable must not "+
				"mark the capability exercised.", statusAfterRefusal["apply"])
		}
	})

	var applyID string
	t.Run("GCODEk_apply_writes_exactly_the_diffed_bytes", func(t *testing.T) {
		if err := os.WriteFile(filepath.Join(workspaceRoot, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		out := postJSON(t, base, "/v1/code/apply", token,
			fmt.Sprintf(`{"session":%q,"change_set":%q,"files":["a.py"]}`, sessionID, changeSet.ID))
		if out.status != 200 {
			t.Fatalf("G-CODEk FAILED: POST /v1/code/apply returned %d, want 200 (body: %s).", out.status, out.body)
		}
		var resp wireApplyResult
		if err := json.Unmarshal([]byte(out.body), &resp); err != nil {
			t.Fatalf("G-CODEk FAILED: response is not valid JSON: %v\nbody: %s", err, out.body)
		}
		if len(resp.Applied) != 1 || resp.Applied[0] != "a.py" {
			t.Fatalf("G-CODEk FAILED: want applied=[\"a.py\"], got %+v (refused: %+v)", resp.Applied, resp.Refused)
		}
		if resp.ApplyID == "" {
			t.Fatalf("G-CODEk FAILED: a successful apply carries an empty apply_id — revert (G-CODEl) " +
				"has nothing to name it by.")
		}
		applyID = resp.ApplyID
		got, err := os.ReadFile(filepath.Join(workspaceRoot, "a.py"))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != editedContent {
			t.Fatalf("G-CODEk FAILED: a.py's bytes after apply are %q, want exactly the diffed bytes %q "+
				"(C6: bytes applied equal bytes displayed).", got, editedContent)
		}
	})

	// G-CODEn (C12) — the capability transitions to exercised once a REAL apply (at least one file
	// actually written) has happened, same place G-CODEf checks `code`'s own transition.
	t.Run("GCODEn_apply_capability_exercised_after_a_real_apply", func(t *testing.T) {
		if applyID == "" {
			t.Skip("G-CODEn precondition not met: the apply above did not produce an apply_id.")
		}
		statusAfter := getStatus(t, base, token)
		if statusAfter["apply"] != "exercised" {
			t.Fatalf("G-CODEn FAILED: /v1/status reports `apply` = %q after an apply call that actually "+
				"wrote a.py, want \"exercised\".", statusAfter["apply"])
		}
	})

	// G-CODEo (C12, D-3, Amendment round 4, 24CODE-P10b) — the task result names the session that
	// produced it. `events` was captured once, near the top of TestCode, before any apply/revert
	// activity could reuse or close the session, so this subtest's closure state does not depend on
	// where it runs relative to GCODEk/l/n/m.
	t.Run("GCODEo_task_result_carries_the_open_session_id", func(t *testing.T) {
		r := codeResultOf(t, events)
		if r.Session == "" {
			t.Fatalf("G-CODEo FAILED: the terminal result's `session` field is empty — docs/07's Code " +
				"envelope carries `session`, and the surface cannot tie a result to the open session " +
				"without it.")
		}
		if r.Session != sessionID {
			t.Fatalf("G-CODEo FAILED: the terminal result's `session` is %q, want the open session id %q "+
				"GET /v1/code reported (D-3).", r.Session, sessionID)
		}
	})

	t.Run("GCODEl_revert_refuses_a_second_concurrent_edit", func(t *testing.T) {
		if applyID == "" {
			t.Skip("G-CODEl precondition not met: G-CODEk's apply did not produce an apply_id.")
		}
		secondTamper := []byte("# a second concurrent edit, made after apply\n")
		if err := os.WriteFile(filepath.Join(workspaceRoot, "a.py"), secondTamper, 0o644); err != nil {
			t.Fatal(err)
		}
		out := postJSON(t, base, "/v1/code/revert", token, fmt.Sprintf(`{"apply_id":%q}`, applyID))
		if out.status != 200 {
			t.Fatalf("G-CODEl FAILED: POST /v1/code/revert returned %d, want 200 with a `refused` row "+
				"inside it (body: %s).\n(Until the revert handler exists this is correctly RED.)", out.status, out.body)
		}
		var resp wireApplyResult
		if err := json.Unmarshal([]byte(out.body), &resp); err != nil {
			t.Fatalf("G-CODEl FAILED: response is not valid JSON: %v\nbody: %s", err, out.body)
		}
		if len(resp.Applied) != 0 {
			t.Fatalf("G-CODEl FAILED: a.py was changed on disk since apply wrote it, but revert reports "+
				"it reverted anyway: %+v", resp)
		}
		got, err := os.ReadFile(filepath.Join(workspaceRoot, "a.py"))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(secondTamper) {
			t.Fatalf("G-CODEl FAILED: a.py's bytes changed during a REFUSED revert — want the second "+
				"tamperer's own bytes untouched. got: %q", got)
		}
		// Restore what apply itself wrote, so the next subtest's revert matches again.
		if err := os.WriteFile(filepath.Join(workspaceRoot, "a.py"), []byte(editedContent), 0o644); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("GCODEl_revert_restores_pre_apply_bytes", func(t *testing.T) {
		if applyID == "" {
			t.Skip("G-CODEl precondition not met: G-CODEk's apply did not produce an apply_id.")
		}
		out := postJSON(t, base, "/v1/code/revert", token, fmt.Sprintf(`{"apply_id":%q}`, applyID))
		if out.status != 200 {
			t.Fatalf("G-CODEl FAILED: POST /v1/code/revert returned %d, want 200 (body: %s).", out.status, out.body)
		}
		var resp wireApplyResult
		if err := json.Unmarshal([]byte(out.body), &resp); err != nil {
			t.Fatalf("G-CODEl FAILED: response is not valid JSON: %v\nbody: %s", err, out.body)
		}
		if len(resp.Applied) != 1 || resp.Applied[0] != "a.py" {
			t.Fatalf("G-CODEl FAILED: want applied=[\"a.py\"] (the reverted path), got %+v (refused: %+v)",
				resp.Applied, resp.Refused)
		}
		got, err := os.ReadFile(filepath.Join(workspaceRoot, "a.py"))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(originalContent) {
			t.Fatalf("G-CODEl FAILED: a.py's bytes after revert are %q, want the exact pre-apply bytes %q.",
				got, originalContent)
		}
	})

	// G-CODEy (C6, D-3, Amendment round 9, 24CODE-P3 item 2) — the change-set id binds the bytes: an
	// apply naming an id that is NOT the session's current change-set is refused, not silently applied
	// against whatever change-set happens to be live. Run here (a.py is back to originalContent after
	// GCODEl's own revert just above, and the session's ChangeSet still holds the same noted edit, so
	// changeSet.ID is still the REAL current id to mismatch against) rather than earlier, so a defect
	// reproducing here (an unintended real write) cannot perturb GCODEn's own never-fired precondition
	// check, which already ran and passed above.
	t.Run("GCODEy_apply_refuses_a_mismatched_change_set_id", func(t *testing.T) {
		wrongID := strings.Repeat("0", len(changeSet.ID))
		if wrongID == changeSet.ID {
			// Vanishingly unlikely (a real SHA-256 hex digest is not all zeros) but checked, not
			// assumed — same discipline as every other "don't assume, verify" rule in this file.
			wrongID = strings.Repeat("f", len(changeSet.ID))
		}
		out := postJSON(t, base, "/v1/code/apply", token,
			fmt.Sprintf(`{"session":%q,"change_set":%q,"files":["a.py"]}`, sessionID, wrongID))
		// Restore a.py to its pristine pre-apply bytes regardless of outcome, so GCODEw's own fresh
		// apply/revert cycle right after this one starts from the same known state whether or not this
		// gate's own defect reproduces against the current handler.
		defer func() {
			if err := os.WriteFile(filepath.Join(workspaceRoot, "a.py"), originalContent, 0o644); err != nil {
				t.Fatal(err)
			}
		}()
		if out.status == 200 {
			var resp wireApplyResult
			if err := json.Unmarshal([]byte(out.body), &resp); err == nil {
				for _, p := range resp.Applied {
					if p == "a.py" {
						t.Fatalf("G-CODEy FAILED: POST /v1/code/apply with change_set=%q (NOT the "+
							"session's actual current change-set %q) applied a.py anyway (body: %s) — C6 "+
							"says the change-set id binds the bytes; a mismatched id must be refused, "+
							"never silently applied against whatever change-set happens to be live.\n"+
							"(Until apply validates change_set against the session's own ChangeSet.ID, "+
							"this is correctly RED.)", wrongID, changeSet.ID, out.body)
					}
				}
			}
		}
		got, err := os.ReadFile(filepath.Join(workspaceRoot, "a.py"))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(originalContent) {
			t.Fatalf("G-CODEy FAILED: a.py's bytes changed during a REFUSED (mismatched-change_set) "+
				"apply — want the pristine pre-apply bytes untouched. got: %q", got)
		}
	})

	// G-CODEw (C9, D-3, Amendment round 9, 24CODE-P16 ruling 2, H-code-g discharge) — apply and
	// revert each append ONE computation envelope to the record BEFORE answering (docs/07, amended
	// by the commit carrying `24CODE-P16`): `{act, session, apply_id, change_set, files[],
	// refused[]}`, each file `{path, before_digest, after_digest}`; an apply links the Code envelope
	// whose change-set it applied (the SAME `change_set` id GCODEk's own apply call names); a revert
	// links its apply (the SAME `apply_id`). A FRESH apply/revert pair is driven here rather than
	// reusing GCODEk/GCODEl's own (already-reverted, already-consumed) apply_id — a.py is back to its
	// pre-apply bytes after GCODEl's own revert just above, and the session's ChangeSet still holds
	// the same noted edit, so re-applying the SAME change_set.ID mints a fresh, self-contained
	// apply/revert pair this subtest owns end to end.
	t.Run("GCODEw_apply_and_revert_are_recorded_before_served", func(t *testing.T) {
		if applyID == "" {
			t.Skip("G-CODEw precondition not met: no earlier apply produced a change to re-apply.")
		}
		beforeApplySum := sha256.Sum256(originalContent)
		wantBeforeApply := hex.EncodeToString(beforeApplySum[:])
		afterApplySum := sha256.Sum256([]byte(editedContent))
		wantAfterApply := hex.EncodeToString(afterApplySum[:])

		applyOut := postJSON(t, base, "/v1/code/apply", token,
			fmt.Sprintf(`{"session":%q,"change_set":%q,"files":["a.py"]}`, sessionID, changeSet.ID))
		if applyOut.status != 200 {
			t.Fatalf("G-CODEw setup: POST /v1/code/apply returned %d (body: %s).", applyOut.status, applyOut.body)
		}
		var applyResp wireApplyResult
		if err := json.Unmarshal([]byte(applyOut.body), &applyResp); err != nil || applyResp.ApplyID == "" {
			t.Fatalf("G-CODEw setup: apply did not mint a usable apply_id (body: %s).", applyOut.body)
		}
		newApplyID := applyResp.ApplyID

		applyRow, ok := findApplyRecordRow(t, base, token, "apply", newApplyID)
		if !ok {
			t.Fatalf("G-CODEw FAILED: no computation record row with act=\"apply\" apply_id=%q exists "+
				"in /v1/transparency after POST /v1/code/apply returned 200 — C9 names an apply as one "+
				"appended envelope, recorded before it is served.\n(Until apply appends a record row at "+
				"all, this is correctly RED.)", newApplyID)
		}
		if applyRow.Session != sessionID {
			t.Fatalf("G-CODEw FAILED: the apply record's session=%q, want the session that ran it %q.",
				applyRow.Session, sessionID)
		}
		if applyRow.ChangeSet != changeSet.ID {
			t.Fatalf("G-CODEw FAILED: the apply record's change_set=%q, want the Code envelope's own "+
				"change-set id %q it applied — this is the LINK C9/24CODE-P16 ruling 2 names.",
				applyRow.ChangeSet, changeSet.ID)
		}
		if !hasRecordedFile(applyRow.Files, "a.py", &wantBeforeApply, &wantAfterApply) {
			t.Fatalf("G-CODEw FAILED: the apply record's files do not name a.py with "+
				"before_digest=%q after_digest=%q (the pre-/post-apply bytes' own SHA-256). Got: %+v",
				wantBeforeApply, wantAfterApply, applyRow.Files)
		}

		revertOut := postJSON(t, base, "/v1/code/revert", token, fmt.Sprintf(`{"apply_id":%q}`, newApplyID))
		if revertOut.status != 200 {
			t.Fatalf("G-CODEw setup: POST /v1/code/revert returned %d (body: %s).", revertOut.status, revertOut.body)
		}

		revertRow, ok := findApplyRecordRow(t, base, token, "revert", newApplyID)
		if !ok {
			t.Fatalf("G-CODEw FAILED: no computation record row with act=\"revert\" apply_id=%q exists "+
				"in /v1/transparency after POST /v1/code/revert returned 200 — the same C9 requirement, "+
				"for revert.\n(Until revert appends a record row at all, this is correctly RED.)", newApplyID)
		}
		if revertRow.ApplyID != newApplyID {
			t.Fatalf("G-CODEw FAILED: the revert record's apply_id=%q, want the apply it reverted %q — "+
				"this is the LINK C9/24CODE-P16 ruling 2 names (\"a revert links its apply\").",
				revertRow.ApplyID, newApplyID)
		}
		if !hasRecordedFile(revertRow.Files, "a.py", &wantAfterApply, &wantBeforeApply) {
			t.Fatalf("G-CODEw FAILED: the revert record's files do not name a.py with "+
				"before_digest=%q (the applied bytes) after_digest=%q (the restored pre-apply bytes). "+
				"Got: %+v", wantAfterApply, wantBeforeApply, revertRow.Files)
		}

		got, err := os.ReadFile(filepath.Join(workspaceRoot, "a.py"))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(originalContent) {
			t.Fatalf("G-CODEw FAILED: a.py's bytes after the revert this subtest drove are %q, want the "+
				"exact pre-apply bytes %q.", got, originalContent)
		}
	})

	// G-CODEm (C1, Amendment round 4, 24CODE-P10a) — the model store and app root are refused by
	// IDENTITY, before any tree/size walk, with a closed refusal code; a fresh ordinary directory is
	// still accepted. These three subtests run last: the accept case (the control) registers a NEW
	// workspace, which closes the session every earlier subtest in this file depended on (docs/07:
	// "registering a new folder closes any open session").
	t.Run("GCODEm_workspace_refuses_the_model_store_root", func(t *testing.T) {
		storeRoot, err := inference.ResolveStoreRoot()
		if err != nil {
			t.Fatalf("G-CODEm: inference.ResolveStoreRoot(): %v", err)
		}
		if _, err := os.Stat(storeRoot); err != nil {
			t.Skipf("G-CODEm precondition not met: the resolved model store root %q does not exist on "+
				"this box (%v) — nothing to refuse.", storeRoot, err)
		}
		out := postJSON(t, base, "/v1/code/workspace", token,
			fmt.Sprintf(`{"path":%q,"supersedes":%q}`, storeRoot, sessionID))
		if out.status != 422 {
			t.Fatalf("G-CODEm FAILED: POST /v1/code/workspace with the model store root (%q) returned "+
				"%d, want 422 (body: %s).\n(Until the forbidden set names the store root this is "+
				"correctly RED.)", storeRoot, out.status, out.body)
		}
		var resp wireWorkspaceRefusal
		if err := json.Unmarshal([]byte(out.body), &resp); err != nil {
			t.Fatalf("G-CODEm FAILED: 422 body is not valid JSON {error, refusal}: %v\nbody: %s", err, out.body)
		}
		if resp.Refusal != "appliance-path" {
			t.Fatalf("G-CODEm FAILED: 422 `refusal` = %q for the model store root, want \"appliance-path\".",
				resp.Refusal)
		}
	})

	t.Run("GCODEm_workspace_refuses_the_app_root", func(t *testing.T) {
		out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, clone))
		if out.status != 422 {
			t.Fatalf("G-CODEm FAILED: POST /v1/code/workspace with the app root (%q, the directory "+
				"holding the running scd executable) returned %d, want 422 (body: %s).\n(Until the "+
				"forbidden set names the app root this is correctly RED.)", clone, out.status, out.body)
		}
		var resp wireWorkspaceRefusal
		if err := json.Unmarshal([]byte(out.body), &resp); err != nil {
			t.Fatalf("G-CODEm FAILED: 422 body is not valid JSON {error, refusal}: %v\nbody: %s", err, out.body)
		}
		if resp.Refusal != "appliance-path" {
			t.Fatalf("G-CODEm FAILED: 422 `refusal` = %q for the app root, want \"appliance-path\".",
				resp.Refusal)
		}
	})

	t.Run("GCODEm_workspace_accepts_a_fresh_directory", func(t *testing.T) {
		out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, t.TempDir()))
		if out.status != 200 {
			t.Fatalf("G-CODEm FAILED (accept control): an ordinary, fresh temp directory was refused "+
				"(%d, body: %s) — the refusal must be scoped to the forbidden set, never total.",
				out.status, out.body)
		}
	})

	// G-CODEp (C9, C11, C13, Amendment round 5, 24CODE-P11, H-code-f discharge) — a session closed or
	// superseded while a /v1/code/task call is PAUSED mid-run must never have that call's result served
	// or recorded; a paused call resumed cleanly (nothing superseded) must be served and recorded as
	// normal; a paused call left unresumed must fail its own turn honestly (C11) rather than hang or
	// silently succeed. Each of the four subtests opens its OWN fresh workspace at the top (the same
	// self-contained pattern GCODEm's accept control uses) because each one closes or supersedes the
	// session it starts — none depends on any earlier t.Run's closure state, so each uses its own narrow
	// `.gate` pattern.
	t.Run("GCODEp_close_while_paused_discards_the_result", func(t *testing.T) {
		registerFreshCodeWorkspace(t, base, token)
		rowsBefore := getTransparency(t, base, token)
		resetPauseSentinels(t, clone)

		ch := postSSEAsync(base, "/v1/code/task", token, fmt.Sprintf(`{"task":%q}`, codePauseMarker))
		waitForPauseSentinel(t, codeGatePausedSentinel(clone), codePauseBound)

		closeOut := postJSON(t, base, "/v1/code/close", token, `{}`)
		if closeOut.status != 204 {
			t.Fatalf("G-CODEp FAILED: POST /v1/code/close returned %d, want 204 (body: %s).",
				closeOut.status, closeOut.body)
		}
		writePauseResumeSentinel(t, clone)

		res := <-ch
		if res.err != nil {
			t.Fatalf("G-CODEp FAILED: POST /v1/code/task: %v", res.err)
		}
		if n := len(eventsNamed(res.events, "result")); n != 0 {
			t.Fatalf("G-CODEp FAILED: a task superseded by close still served a `result` event (%d of "+
				"them) — H-code-f's own named gap, now reachable over HTTP. Events: %s", n, summarize(res.events))
		}
		if n := len(eventsNamed(res.events, "error")); n != 1 {
			t.Fatalf("G-CODEp FAILED: want exactly one terminal `error` event for a close-superseded "+
				"task, got %d. Events: %s", n, summarize(res.events))
		}
		rowsAfter := getTransparency(t, base, token)
		if len(rowsAfter) != len(rowsBefore) {
			t.Fatalf("G-CODEp FAILED: the record grew (%d -> %d rows) for a result that was never "+
				"served — C9's ordering is meaningless if a discarded result still lands on the "+
				"append-only record.", len(rowsBefore), len(rowsAfter))
		}
	})

	t.Run("GCODEp_new_workspace_while_paused_discards_the_result", func(t *testing.T) {
		registerFreshCodeWorkspace(t, base, token)
		rowsBefore := getTransparency(t, base, token)
		resetPauseSentinels(t, clone)

		ch := postSSEAsync(base, "/v1/code/task", token, fmt.Sprintf(`{"task":%q}`, codePauseMarker))
		waitForPauseSentinel(t, codeGatePausedSentinel(clone), codePauseBound)

		registerFreshCodeWorkspace(t, base, token) // supersedes the paused session, same as a close
		writePauseResumeSentinel(t, clone)

		res := <-ch
		if res.err != nil {
			t.Fatalf("G-CODEp FAILED: POST /v1/code/task: %v", res.err)
		}
		if n := len(eventsNamed(res.events, "result")); n != 0 {
			t.Fatalf("G-CODEp FAILED: a task superseded by a NEW workspace registration still served a "+
				"`result` event (%d of them). Events: %s", n, summarize(res.events))
		}
		if n := len(eventsNamed(res.events, "error")); n != 1 {
			t.Fatalf("G-CODEp FAILED: want exactly one terminal `error` event for a workspace-superseded "+
				"task, got %d. Events: %s", n, summarize(res.events))
		}
		rowsAfter := getTransparency(t, base, token)
		if len(rowsAfter) != len(rowsBefore) {
			t.Fatalf("G-CODEp FAILED: the record grew (%d -> %d rows) for a result superseded by a new "+
				"workspace registration, which must discard exactly like a close.", len(rowsBefore), len(rowsAfter))
		}
	})

	t.Run("GCODEp_resumed_cleanly_serves_and_records_the_result", func(t *testing.T) {
		registerFreshCodeWorkspace(t, base, token)
		rowsBefore := getTransparency(t, base, token)
		resetPauseSentinels(t, clone)

		ch := postSSEAsync(base, "/v1/code/task", token, fmt.Sprintf(`{"task":%q}`, codePauseMarker))
		waitForPauseSentinel(t, codeGatePausedSentinel(clone), codePauseBound)
		writePauseResumeSentinel(t, clone) // no interference — the control arm

		res := <-ch
		if res.err != nil {
			t.Fatalf("G-CODEp FAILED: POST /v1/code/task: %v", res.err)
		}
		if n := len(eventsNamed(res.events, "result")); n != 1 {
			t.Fatalf("G-CODEp FAILED (control): a paused-then-cleanly-resumed task must serve exactly "+
				"one `result`, got %d. Events: %s", n, summarize(res.events))
		}
		rowsAfter := getTransparency(t, base, token)
		if len(rowsAfter) != len(rowsBefore)+1 {
			t.Fatalf("G-CODEp FAILED (control): the record must grow by exactly 1 for an ordinary "+
				"completed task (%d -> %d rows) — the gate must not pass by refusing everything.",
				len(rowsBefore), len(rowsAfter))
		}
	})

	t.Run("GCODEp_unresumed_pause_fails_its_turn_honestly", func(t *testing.T) {
		registerFreshCodeWorkspace(t, base, token)
		rowsBefore := getTransparency(t, base, token)
		resetPauseSentinels(t, clone)

		ch := postSSEAsync(base, "/v1/code/task", token, fmt.Sprintf(`{"task":%q}`, codePauseMarker))
		waitForPauseSentinel(t, codeGatePausedSentinel(clone), codePauseBound)
		// Deliberately never write the resume sentinel — the fixture's own 10s bound must fire.

		res := <-ch
		if res.err != nil {
			t.Fatalf("G-CODEp FAILED: POST /v1/code/task: %v", res.err)
		}
		if n := len(eventsNamed(res.events, "error")); n != 0 {
			t.Fatalf("G-CODEp FAILED: an unresumed pause must end as an honest incomplete `result` "+
				"(C11), not an `error` — got %d error events. Events: %s", n, summarize(res.events))
		}
		r := codeResultOf(t, res.events)
		if r.Finished {
			t.Fatalf("G-CODEp FAILED: an unresumed pause reported Finished:true — the turn never got " +
				"a second sentinel to resume on, so it must fail its own bound, not succeed.")
		}
		rowsAfter := getTransparency(t, base, token)
		if len(rowsAfter) != len(rowsBefore)+1 {
			t.Fatalf("G-CODEp FAILED: an honest incomplete result (nothing superseded it) must still be "+
				"recorded exactly like a successful one (%d -> %d rows).", len(rowsBefore), len(rowsAfter))
		}
	})

	// G-CODEq (C9, D-3, Amendment round 6, 24CODE-P12) — a revert must never execute a DIFFERENT
	// session's apply record against the workspace the CURRENTLY open session owns. Reproduces the
	// ordinary "re-register this same folder" flow: session 1 applies an edit; the operator (or a
	// client retry) re-registers the SAME path as session 2 while apply's own record-insert step is
	// still in flight; session 2 then names session 1's apply_id in a revert. Swept across several
	// trials (24CODE-P12's own measurement: the window is wide, 415/500 even at zero delay, not a
	// narrow race needing tuning) — the property asserted must hold EVERY trial, not "usually":
	// revert must never report `Applied` non-empty for an apply_id minted under a session other than
	// the one currently open. `applied` (a trial that produced a usable apply_id at all) is tracked
	// only as a harness sanity check — a run where it stays 0 measured nothing about THIS property,
	// in either direction, and must not read as a pass.
	t.Run("GCODEq_revert_never_executes_a_superseded_sessions_apply", func(t *testing.T) {
		// Swept delays between firing the two actors, same discipline as 24CODE-P12's own
		// measurement (which swept 10 settings rather than trusting one): the unlocked window
		// between apply's checkSession and its record-insert is real but, measured over actual
		// HTTP round-trips on this box, narrow (microseconds, not the milliseconds-wide window
		// 24CODE-P12 measured calling codeEngine directly, in-process) — a single fixed delay would
		// either always miss it (reopen's own work is cheaper than apply's, so with no delay reopen
		// routinely wins the whole race before apply's checkSession even runs) or always clear it.
		// Sweeping a range the finding's own window falls inside makes the gate landing-point
		// tolerant of exactly how fast this host's network stack happens to be.
		delays := []time.Duration{
			0, 50 * time.Microsecond, 100 * time.Microsecond, 150 * time.Microsecond,
			200 * time.Microsecond, 300 * time.Microsecond, 500 * time.Microsecond, 1 * time.Millisecond,
		}
		const repsPerDelay = 3
		applied := 0
		corruptions := 0
		trial := 0
		for _, delay := range delays {
			for rep := 0; rep < repsPerDelay; rep++ {
				trial++
				workspaceRoot := t.TempDir()
				if err := os.WriteFile(filepath.Join(workspaceRoot, "a.py"), originalContent, 0o644); err != nil {
					t.Fatal(err)
				}
				openBody := fmt.Sprintf(`{"path":%q}`, workspaceRoot)
				if cur := currentCodeSession(t, base, token); cur != "" {
					// Trial 1 only: a session can be left open by an earlier t.Run (G-CODEp's own
					// subtests do not all close explicitly) — name it so this setup is not itself
					// refused once openWorkspace's identity check is total (D-C4).
					openBody = fmt.Sprintf(`{"path":%q,"supersedes":%q}`, workspaceRoot, cur)
				}
				out := postJSON(t, base, "/v1/code/workspace", token, openBody)
				if out.status != 200 {
					t.Fatalf("G-CODEq trial %d setup: POST /v1/code/workspace returned %d (body: %s).",
						trial, out.status, out.body)
				}
				firstSessionID := *getCode(t, base, token).Session

				firstEvents := postSSE(t, base, "/v1/code/task", token, `{"task":"gate code probe"}`)
				firstResult := codeResultOf(t, firstEvents)
				firstChangeSet := firstResult.Changes
				if firstChangeSet == nil {
					t.Fatalf("G-CODEq trial %d: the honest task produced no change_set to apply.", trial)
				}

				applyBody := fmt.Sprintf(`{"session":%q,"change_set":%q,"files":["a.py"]}`,
					firstSessionID, firstChangeSet.ID)

				applyCh := postJSONAsync(base, "/v1/code/apply", token, applyBody)
				time.Sleep(delay)
				reopenCh := postJSONAsync(base, "/v1/code/workspace", token,
					fmt.Sprintf(`{"path":%q,"supersedes":%q}`, workspaceRoot, firstSessionID))
				applyRes := <-applyCh
				reopenRes := <-reopenCh

				if reopenRes.err != nil {
					t.Fatalf("G-CODEq trial %d: the superseding POST /v1/code/workspace: %v", trial, reopenRes.err)
				}
				reopenOut := reopenRes.resp
				if reopenOut.status != 200 {
					t.Fatalf("G-CODEq trial %d: the superseding POST /v1/code/workspace returned %d (body: %s).",
						trial, reopenOut.status, reopenOut.body)
				}
				secondSessionID := *getCode(t, base, token).Session
				if secondSessionID == firstSessionID {
					t.Fatalf("G-CODEq trial %d: the re-registration did not mint a new session id — the "+
						"harness itself is not exercising two distinct sessions this trial.", trial)
				}

				if applyRes.err != nil {
					t.Fatalf("G-CODEq trial %d: POST /v1/code/apply: %v", trial, applyRes.err)
				}
				var applyResp wireApplyResult
				if err := json.Unmarshal([]byte(applyRes.resp.body), &applyResp); err != nil || applyResp.ApplyID == "" {
					_, _ = postJSON2(t, base, "/v1/code/close", token, `{}`)
					continue // apply lost the checkSession race outright this trial — not a hit either way
				}
				applied++

				revertOut := postJSON(t, base, "/v1/code/revert", token,
					fmt.Sprintf(`{"apply_id":%q}`, applyResp.ApplyID))
				var revertResp wireApplyResult
				_ = json.Unmarshal([]byte(revertOut.body), &revertResp) // ignored if this isn't a 200 JSON body
				if revertOut.status == 200 && len(revertResp.Applied) > 0 {
					corruptions++
					got, err := os.ReadFile(filepath.Join(workspaceRoot, "a.py"))
					if err != nil {
						t.Fatal(err)
					}
					t.Errorf("G-CODEq FAILED (trial %d, delay %v): session %q's revert executed session "+
						"%q's apply_id %q with no error and no refusal — Applied=%v, restoring that "+
						"stale session's pre-apply bytes (%q) into the workspace the CURRENTLY open "+
						"session owns.", trial, delay, secondSessionID, firstSessionID,
						applyResp.ApplyID, revertResp.Applied, got)
				}
				_, _ = postJSON2(t, base, "/v1/code/close", token, `{}`)
			}
		}
		t.Logf("G-CODEq: %d/%d trials (swept %d delays x %d reps) produced a usable apply_id; %d of "+
			"those corrupted the CURRENTLY open session's workspace via revert.",
			applied, trial, len(delays), repsPerDelay, corruptions)
		if applied == 0 {
			t.Fatalf("G-CODEq INCONCLUSIVE: 0/%d trials even produced an apply_id — the harness itself "+
				"is broken this run, not exercising the property at all. Re-run before trusting any "+
				"result from this subtest.", trial)
		}
	})

	// G-CODEt (C9, D-3, Amendment round 8, 24CODE-P14 / 24CODE-P15 ruling 1) — revert's own unlocked
	// write must never land after the session it ran under has been superseded. Uses the read-pause
	// lever D-4 freezes (gates/code/CONTRACT.md): the gate-build `readWorkspaceFile` wrapper pauses
	// INSIDE revert's own staleness-check read, only while the arm sentinel is present — a
	// deterministic window, no timing sweep needed (unlike G-CODEq, which has no such lever for apply).
	t.Run("GCODEt_revert_never_writes_after_its_session_is_superseded", func(t *testing.T) {
		resetReadPauseSentinels(t, clone)
		t.Cleanup(func() { resetReadPauseSentinels(t, clone) })

		// Control first: a paused revert, resumed with no competing actor at all, must behave exactly
		// like an ordinary unpaused revert — proves the lever itself does not perturb the honest path
		// before either race branch below is trusted to mean anything.
		controlRoot := t.TempDir()
		if err := os.WriteFile(filepath.Join(controlRoot, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		controlApplyID, _ := applyOneEditAndGetApplyID(t, base, token, controlRoot)
		armReadPause(t, clone)
		controlCh := postJSONAsync(base, "/v1/code/revert", token, fmt.Sprintf(`{"apply_id":%q}`, controlApplyID))
		waitForReadPauseSentinel(t, clone, codeReadPauseBound)
		writeReadResumeSentinel(t, clone)
		controlRes := <-controlCh
		if controlRes.err != nil {
			t.Fatalf("G-CODEt FAILED (control): POST /v1/code/revert: %v", controlRes.err)
		}
		var controlResp wireApplyResult
		if controlRes.resp.status != 200 || json.Unmarshal([]byte(controlRes.resp.body), &controlResp) != nil ||
			len(controlResp.Applied) == 0 {
			t.Fatalf("G-CODEt FAILED (control): an uncontested paused-then-resumed revert must still "+
				"succeed ordinarily — status %d, body %s.", controlRes.resp.status, controlRes.resp.body)
		}
		gotControl, err := os.ReadFile(filepath.Join(controlRoot, "a.py"))
		if err != nil {
			t.Fatal(err)
		}
		if string(gotControl) != string(originalContent) {
			t.Fatalf("G-CODEt FAILED (control): the uncontested revert did not restore the pre-apply "+
				"bytes — got %q.", gotControl)
		}
		_, _ = postJSON2(t, base, "/v1/code/close", token, `{}`)

		// The race: session A applies a real edit, then a PAUSED revert is raced against a DIFFERENT
		// folder B superseding session A while the revert waits mid-flight.
		resetReadPauseSentinels(t, clone)
		folderA := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderA, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		applyID, _ := applyOneEditAndGetApplyID(t, base, token, folderA)

		armReadPause(t, clone)
		revertCh := postJSONAsync(base, "/v1/code/revert", token, fmt.Sprintf(`{"apply_id":%q}`, applyID))
		waitForReadPauseSentinel(t, clone, codeReadPauseBound)

		folderB := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderB, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		sessionToSupersede := currentCodeSession(t, base, token) // session A, still open: the revert above hasn't changed it
		reopenCh := postJSONAsync(base, "/v1/code/workspace", token,
			fmt.Sprintf(`{"path":%q,"supersedes":%q}`, folderB, sessionToSupersede))

		// TIGHTENED (24CODE-P16 ruling 1): the operator ruled the branch below — "supersession answers,
		// revert then refuses" — "no longer a pass." apply and revert must hold one lock from their
		// session check to their last effect, the same lock openWorkspace/closeSession also take, so
		// NO window exists for a reopen to observe at all. Only one branch is now correct: the reopen
		// must NOT complete while the revert sits paused mid-flight — it must wait for the revert to
		// finish first. A reopen that answers inside the bound is now ITSELF the defect, not a second
		// valid branch to assert against.
		select {
		case reopenRes := <-reopenCh:
			// No longer a pass: a correct build holds the lock across the paused read, so this
			// channel must not fire before the bound below. Resume so the stray revert goroutine does
			// not leak past this subtest, then fail on the reopen having completed at all.
			writeReadResumeSentinel(t, clone)
			<-revertCh
			t.Fatalf("G-CODEt FAILED (24CODE-P16 ruling 1): the superseding POST /v1/code/workspace "+
				"completed (status %d) while session A's revert was still paused mid-flight. apply and "+
				"revert must hold one lock from their session check through their last effect — the same "+
				"lock openWorkspace/closeSession take — so a workspace call does not complete until an "+
				"in-flight revert is done. This reopen raced ahead instead of waiting.", reopenRes.resp.status)
		case <-time.After(3 * time.Second):
			// The only correct branch: the reopen did NOT answer within the bound — supersession waited
			// for the in-flight revert. Resuming the revert must let it complete normally, and the
			// reopen must then itself complete.
			writeReadResumeSentinel(t, clone)
			revertRes := <-revertCh
			if revertRes.err != nil {
				t.Fatalf("G-CODEt FAILED: POST /v1/code/revert: %v", revertRes.err)
			}
			var revertResp wireApplyResult
			if revertRes.resp.status != 200 || json.Unmarshal([]byte(revertRes.resp.body), &revertResp) != nil ||
				len(revertResp.Applied) == 0 {
				t.Fatalf("G-CODEt FAILED: a supersession that waited for the in-flight revert must let "+
					"that revert complete normally — status %d, body %s.", revertRes.resp.status, revertRes.resp.body)
			}
			got, err := os.ReadFile(filepath.Join(folderA, "a.py"))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != string(originalContent) {
				t.Fatalf("G-CODEt FAILED: the revert that completed must have restored the pre-apply "+
					"bytes — got %q.", got)
			}
			select {
			case reopenRes := <-reopenCh:
				if reopenRes.err != nil {
					t.Fatalf("G-CODEt FAILED: the superseding POST /v1/code/workspace: %v", reopenRes.err)
				}
				if reopenRes.resp.status != 200 {
					t.Fatalf("G-CODEt FAILED: the superseding POST /v1/code/workspace, having waited for "+
						"the revert, returned %d (body: %s), want 200.", reopenRes.resp.status, reopenRes.resp.body)
				}
			case <-time.After(15 * time.Second):
				t.Fatalf("G-CODEt FAILED: the superseding POST /v1/code/workspace never completed even " +
					"after the revert it was waiting on finished.")
			}
		}
		_, _ = postJSON2(t, base, "/v1/code/close", token, `{}`)
	})

	// G-CODEv (C9, D-3, D-4, Amendment round 9, 24CODE-P16 ruling 1) — the same lock-spans-the-whole-
	// act property G-CODEt enforces for revert, symmetric for apply: D-4's read-pause lever already
	// wraps apply's own capture-after-write read (cmd/scd/code.go's `e.readWorkspaceFile(target)` call
	// inside `apply`, the SAME field G-CODEt's lever pauses in `revert` — a different call site, not a
	// different mechanism), so a `POST /v1/code/apply` paused there is reachable with no new lever. A
	// `POST /v1/code/workspace` racing ahead of a paused apply is the identical defect ruling 1 names:
	// apply and revert must hold one lock from their session check through their last effect, so a
	// reopen must wait for an in-flight apply exactly as it must wait for an in-flight revert.
	t.Run("GCODEv_apply_never_races_a_concurrent_workspace_reopen", func(t *testing.T) {
		resetReadPauseSentinels(t, clone)
		t.Cleanup(func() { resetReadPauseSentinels(t, clone) })

		// Control first: a paused apply, resumed with no competing actor at all, must behave exactly
		// like an ordinary unpaused apply — proves the lever itself does not perturb the honest path
		// before the race branch below is trusted to mean anything.
		controlRoot := t.TempDir()
		if err := os.WriteFile(filepath.Join(controlRoot, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		controlSession, controlChangeSet := setupCodeChangeSet(t, base, token, controlRoot)
		armReadPause(t, clone)
		controlCh := postJSONAsync(base, "/v1/code/apply", token,
			fmt.Sprintf(`{"session":%q,"change_set":%q,"files":["a.py"]}`, controlSession, controlChangeSet))
		waitForReadPauseSentinel(t, clone, codeReadPauseBound)
		writeReadResumeSentinel(t, clone)
		controlRes := <-controlCh
		if controlRes.err != nil {
			t.Fatalf("G-CODEv FAILED (control): POST /v1/code/apply: %v", controlRes.err)
		}
		var controlResp wireApplyResult
		if controlRes.resp.status != 200 || json.Unmarshal([]byte(controlRes.resp.body), &controlResp) != nil ||
			controlResp.ApplyID == "" {
			t.Fatalf("G-CODEv FAILED (control): an uncontested paused-then-resumed apply must still "+
				"succeed ordinarily — status %d, body %s.", controlRes.resp.status, controlRes.resp.body)
		}
		_, _ = postJSON2(t, base, "/v1/code/close", token, `{}`)

		// The race: session A applies a real edit, PAUSED at its own capture-after-write read, raced
		// against a DIFFERENT folder B superseding session A while the apply waits mid-flight.
		resetReadPauseSentinels(t, clone)
		folderA := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderA, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		sessionA, changeSetA := setupCodeChangeSet(t, base, token, folderA)

		armReadPause(t, clone)
		applyCh := postJSONAsync(base, "/v1/code/apply", token,
			fmt.Sprintf(`{"session":%q,"change_set":%q,"files":["a.py"]}`, sessionA, changeSetA))
		waitForReadPauseSentinel(t, clone, codeReadPauseBound)

		folderB := t.TempDir()
		reopenCh := postJSONAsync(base, "/v1/code/workspace", token,
			fmt.Sprintf(`{"path":%q,"supersedes":%q}`, folderB, sessionA))

		select {
		case reopenRes := <-reopenCh:
			// No longer a pass (24CODE-P16 ruling 1): a correct build holds the lock across the
			// paused capture read, so this channel must not fire before the bound below. Resume so
			// the stray apply goroutine does not leak past this subtest, then fail on the reopen
			// having completed at all.
			writeReadResumeSentinel(t, clone)
			<-applyCh
			t.Fatalf("G-CODEv FAILED (24CODE-P16 ruling 1): the superseding POST /v1/code/workspace "+
				"completed (status %d) while session A's apply was still paused mid-flight, capturing "+
				"the bytes it had just written. apply and revert must hold one lock from their session "+
				"check through their last effect — the same lock openWorkspace/closeSession take — so "+
				"a workspace call does not complete until an in-flight apply is done. This reopen "+
				"raced ahead instead of waiting.", reopenRes.resp.status)
		case <-time.After(3 * time.Second):
			// The only correct branch: the reopen did NOT answer within the bound — supersession
			// waited for the in-flight apply. Resuming the apply must let it complete and answer with
			// a usable apply_id, the file holding the diffed bytes, before the reopen itself proceeds.
			writeReadResumeSentinel(t, clone)
			applyRes := <-applyCh
			if applyRes.err != nil {
				t.Fatalf("G-CODEv FAILED: POST /v1/code/apply: %v", applyRes.err)
			}
			var applyResp wireApplyResult
			if applyRes.resp.status != 200 || json.Unmarshal([]byte(applyRes.resp.body), &applyResp) != nil ||
				applyResp.ApplyID == "" || len(applyResp.Applied) == 0 {
				t.Fatalf("G-CODEv FAILED: a supersession that waited for the in-flight apply must let "+
					"that apply complete normally with a usable apply_id — status %d, body %s.",
					applyRes.resp.status, applyRes.resp.body)
			}
			got, err := os.ReadFile(filepath.Join(folderA, "a.py"))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != editedContent {
				t.Fatalf("G-CODEv FAILED: the apply that completed must have written the diffed bytes "+
					"— got %q, want %q.", got, editedContent)
			}
			select {
			case reopenRes := <-reopenCh:
				if reopenRes.err != nil {
					t.Fatalf("G-CODEv FAILED: the superseding POST /v1/code/workspace: %v", reopenRes.err)
				}
				if reopenRes.resp.status != 200 {
					t.Fatalf("G-CODEv FAILED: the superseding POST /v1/code/workspace, having waited "+
						"for the apply, returned %d (body: %s), want 200.", reopenRes.resp.status, reopenRes.resp.body)
				}
			case <-time.After(15 * time.Second):
				t.Fatalf("G-CODEv FAILED: the superseding POST /v1/code/workspace never completed even " +
					"after the apply it was waiting on finished.")
			}
		}
		_, _ = postJSON2(t, base, "/v1/code/close", token, `{}`)
	})

	// G-CODEu (C8, Amendment round 8, 24CODE-P3 item 6 / 24CODE-P15 ruling 2) — refs[] and
	// checks[].check_id carry REAL values, never a name pointing at nothing (docs/04 #3). Drives a
	// SEPARATE fixture task (CODE_GATE_REFS, D-5) that reads a known file before checking it, then
	// compares the result against this harness's OWN independent computation of the read bytes'
	// digest/line count — and against the already-captured MAIN task's result (no `read` call,
	// `python.run`) as the empty-refs / different-check_id control.
	t.Run("GCODEu_refs_and_check_id_carry_real_values", func(t *testing.T) {
		refsRoot := t.TempDir()
		seeded := []byte("print('CODE_GATE_REFS')\nprint('second line')\n")
		if err := os.WriteFile(filepath.Join(refsRoot, "a.py"), seeded, 0o644); err != nil {
			t.Fatal(err)
		}
		out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, refsRoot))
		if out.status != 200 {
			t.Fatalf("G-CODEu setup: POST /v1/code/workspace returned %d (body: %s).", out.status, out.body)
		}

		refsEvents := postSSE(t, base, "/v1/code/task", token, `{"task":"CODE_GATE_REFS"}`)
		refsResult := codeResultOf(t, refsEvents)

		sum := sha256.Sum256(seeded)
		wantDigest := hex.EncodeToString(sum[:])
		wantLines := len(strings.Split(strings.TrimSuffix(string(seeded), "\n"), "\n"))

		if len(refsResult.Refs) != 1 {
			t.Fatalf("G-CODEu FAILED: a task that read exactly one file must produce exactly one ref, "+
				"got %d: %+v", len(refsResult.Refs), refsResult.Refs)
		}
		ref := refsResult.Refs[0]
		if ref.Path != "a.py" || ref.LineStart != 1 || ref.LineEnd != wantLines || ref.Digest != wantDigest {
			t.Fatalf("G-CODEu FAILED: the ref does not name the file actually read — got %+v, want "+
				"{path:a.py line_start:1 line_end:%d digest:%s}.", ref, wantLines, wantDigest)
		}
		if len(refsResult.Checks) == 0 || refsResult.Checks[0].CheckID != "python.syntax" {
			t.Fatalf("G-CODEu FAILED: this task's own check call ran python.syntax — got checks=%+v.",
				refsResult.Checks)
		}

		// Control: the MAIN task (captured at the top of TestCode) made no `read` call and ran
		// python.run — its refs must be empty and its check_id must be the DIFFERENT id it actually
		// requested, not the same hardcoded value this task's own check_id would otherwise collide with.
		mainResult := codeResultOf(t, events)
		if len(mainResult.Refs) != 0 {
			t.Fatalf("G-CODEu FAILED (control): a task that made no `read` call must carry refs:[] — "+
				"got %+v.", mainResult.Refs)
		}
		if len(mainResult.Checks) == 0 || mainResult.Checks[0].CheckID != "python.run" {
			t.Fatalf("G-CODEu FAILED (control): the main task ran python.run — got checks=%+v.",
				mainResult.Checks)
		}
		_, _ = postJSON2(t, base, "/v1/code/close", token, `{}`)
	})

	// G-CODEz (C6, C9, C11, D-6, D-8, Amendment round 10, 24CODE-P21/24CODE-P22) — "one writer at a
	// time" (docs/07): a session runs at most one task; apply/revert/a second task each refuse 409
	// while one is in flight, and nothing changes for any of the three refusals.
	t.Run("GCODEz_task_in_flight_refuses_apply_revert_and_a_second_task", func(t *testing.T) {
		resetPauseSentinels(t, clone)
		t.Cleanup(func() { resetPauseSentinels(t, clone) })

		workspaceRoot := t.TempDir()
		if err := os.WriteFile(filepath.Join(workspaceRoot, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, workspaceRoot))
		if out.status != 200 {
			t.Fatalf("G-CODEz setup: POST /v1/code/workspace returned %d (body: %s).", out.status, out.body)
		}
		sessionID := *getCode(t, base, token).Session

		firstEvents := postSSE(t, base, "/v1/code/task", token, `{"task":"gate code probe"}`)
		firstResult := codeResultOf(t, firstEvents)
		if firstResult.Changes == nil {
			t.Fatal("G-CODEz setup: the fixture task produced no change_set to apply.")
		}
		changeSetID := firstResult.Changes.ID

		// An EARLIER apply — this is the apply `revert` will try to undo while the second task sits
		// paused mid-flight below, the same "an apply already happened, now undo it" shape G-CODEl's
		// own revert subtests use.
		earlierOut := postJSON(t, base, "/v1/code/apply", token,
			fmt.Sprintf(`{"session":%q,"change_set":%q,"files":["a.py"]}`, sessionID, changeSetID))
		if earlierOut.status != 200 {
			t.Fatalf("G-CODEz setup: POST /v1/code/apply returned %d (body: %s).", earlierOut.status, earlierOut.body)
		}
		var earlierResp wireApplyResult
		if err := json.Unmarshal([]byte(earlierOut.body), &earlierResp); err != nil || earlierResp.ApplyID == "" {
			t.Fatalf("G-CODEz setup: apply did not mint a usable apply_id (body: %s).", earlierOut.body)
		}
		earlierApplyID := earlierResp.ApplyID
		editedBytes, err := os.ReadFile(filepath.Join(workspaceRoot, "a.py"))
		if err != nil {
			t.Fatal(err)
		}

		rowsBefore := getTransparency(t, base, token)

		taskCh := postSSEAsync(base, "/v1/code/task", token, fmt.Sprintf(`{"task":%q}`, codePauseMarker))
		waitForPauseSentinel(t, codeGatePausedSentinel(clone), codePauseBound)

		// While the second task sits paused mid-flight: apply refuses 409.
		applyDuring := postJSON(t, base, "/v1/code/apply", token,
			fmt.Sprintf(`{"session":%q,"change_set":%q,"files":["a.py"]}`, sessionID, changeSetID))
		if applyDuring.status != 409 {
			writePauseResumeSentinel(t, clone)
			<-taskCh
			t.Fatalf("G-CODEz FAILED: POST /v1/code/apply while a task is in flight returned %d, want "+
				"409 (body: %s). docs/07: \"a session runs at most one task\" — apply must refuse, not act.",
				applyDuring.status, applyDuring.body)
		}
		var applyRefusal wireWorkspaceRefusal
		if err := json.Unmarshal([]byte(applyDuring.body), &applyRefusal); err != nil || applyRefusal.Refusal != "task-running" {
			writePauseResumeSentinel(t, clone)
			<-taskCh
			t.Fatalf("G-CODEz FAILED: the 409 body is not {error, refusal:\"task-running\"} (docs/07) — "+
				"got %s.", applyDuring.body)
		}

		// revert of the EARLIER apply refuses 409 too.
		revertDuring := postJSON(t, base, "/v1/code/revert", token, fmt.Sprintf(`{"apply_id":%q}`, earlierApplyID))
		if revertDuring.status != 409 {
			writePauseResumeSentinel(t, clone)
			<-taskCh
			t.Fatalf("G-CODEz FAILED: POST /v1/code/revert while a task is in flight returned %d, want "+
				"409 (body: %s).", revertDuring.status, revertDuring.body)
		}
		var revertRefusal wireWorkspaceRefusal
		if err := json.Unmarshal([]byte(revertDuring.body), &revertRefusal); err != nil || revertRefusal.Refusal != "task-running" {
			writePauseResumeSentinel(t, clone)
			<-taskCh
			t.Fatalf("G-CODEz FAILED: revert's 409 body is not {error, refusal:\"task-running\"} — got %s.",
				revertDuring.body)
		}

		// A THIRD /v1/code/task attempt refuses 409 too — never opening a stream (G-CODEd's own
		// "non-200 before the stream opens" discipline, now for this reason as well).
		thirdOut := postJSON(t, base, "/v1/code/task", token, `{"task":"gate code probe"}`)
		if thirdOut.status != 409 {
			writePauseResumeSentinel(t, clone)
			<-taskCh
			t.Fatalf("G-CODEz FAILED: a second POST /v1/code/task while one is already in flight "+
				"returned %d, want 409 (body: %s). docs/07: \"a session runs at most one task.\"",
				thirdOut.status, thirdOut.body)
		}
		var thirdRefusal wireWorkspaceRefusal
		if err := json.Unmarshal([]byte(thirdOut.body), &thirdRefusal); err != nil || thirdRefusal.Refusal != "task-running" {
			writePauseResumeSentinel(t, clone)
			<-taskCh
			t.Fatalf("G-CODEz FAILED: the second task's 409 body is not {error, refusal:\"task-running\"} "+
				"— got %s.", thirdOut.body)
		}

		// None of the three refusals changed anything: the folder's bytes and the record are untouched.
		gotBytes, err := os.ReadFile(filepath.Join(workspaceRoot, "a.py"))
		if err != nil {
			t.Fatal(err)
		}
		if string(gotBytes) != string(editedBytes) {
			writePauseResumeSentinel(t, clone)
			<-taskCh
			t.Fatalf("G-CODEz FAILED: a.py's bytes changed during a window where every call was refused "+
				"409 — want byte-identical to %q, got %q.", editedBytes, gotBytes)
		}
		rowsDuring := getTransparency(t, base, token)
		if len(rowsDuring) != len(rowsBefore) {
			writePauseResumeSentinel(t, clone)
			<-taskCh
			t.Fatalf("G-CODEz FAILED: the record grew (%d -> %d rows) while every call in the window was "+
				"refused 409 — a refusal must record nothing.", len(rowsBefore), len(rowsDuring))
		}

		// Resume the paused task and let it end normally.
		writePauseResumeSentinel(t, clone)
		taskRes := <-taskCh
		if taskRes.err != nil {
			t.Fatalf("G-CODEz FAILED: the paused POST /v1/code/task: %v", taskRes.err)
		}
		if n := len(eventsNamed(taskRes.events, "result")); n != 1 {
			t.Fatalf("G-CODEz FAILED: the resumed task must serve exactly one `result`, got %d. Events: %s",
				n, summarize(taskRes.events))
		}

		// Once the task has ended, the flag must have cleared — an ordinary revert of the EARLIER
		// apply (the same apply_id the race above refused to touch) succeeds exactly as it would have
		// before the race. A revert, not a re-apply of changeSetID: a.py already holds the applied
		// bytes from the earlier apply, so re-applying the SAME change-set id without an intervening
		// revert would itself go `stale` by ordinary (non-race) logic the moment the workspace catches
		// up to the mirror — G-CODEw's own fresh-apply subtest always reverts first for exactly this
		// reason. Revert carries no such landmine and exercises the identical "the flag must clear"
		// property on the sibling route the race above also refused.
		revertAfter := postJSON(t, base, "/v1/code/revert", token, fmt.Sprintf(`{"apply_id":%q}`, earlierApplyID))
		if revertAfter.status != 200 {
			t.Fatalf("G-CODEz FAILED: a revert after the task ended returned %d, want 200 (body: %s) — "+
				"the in-flight flag must clear once the task is done, not stick.", revertAfter.status, revertAfter.body)
		}
		var revertAfterResp wireApplyResult
		if err := json.Unmarshal([]byte(revertAfter.body), &revertAfterResp); err != nil || len(revertAfterResp.Applied) == 0 {
			t.Fatalf("G-CODEz FAILED: the revert after the task ended did not actually restore anything "+
				"— body: %s.", revertAfter.body)
		}
		gotFinal, err := os.ReadFile(filepath.Join(workspaceRoot, "a.py"))
		if err != nil {
			t.Fatal(err)
		}
		if string(gotFinal) != string(originalContent) {
			t.Fatalf("G-CODEz FAILED: after the post-race revert, a.py = %q, want the restored pre-apply "+
				"bytes %q.", gotFinal, originalContent)
		}
		_, _ = postJSON2(t, base, "/v1/code/close", token, `{}`)
	})

	// G-CODEz (second half, D-4, D-6, D-8) — "a task cannot start while an apply or revert is in
	// flight" (docs/07): reuses D-4's existing read-pause lever on apply's own capture-after-write read
	// (the SAME lever/call site G-CODEv already pauses apply at — no new lever needed). The task side
	// uses G-CODEp's OWN codePauseMarker lever rather than a wall-clock race against the task's full,
	// sandboxed completion — REPAIRED round 30 (REVIEW-CODE-r30.md): the reviewer's own
	// g-codez-task-wrong-mutex mutant (streamTask's check-and-set locking e.mu instead of e.actMu, so
	// it no longer contends with apply's hold) measured GREEN against the ORIGINAL version of this
	// subtest, which raced a 3-second bound against the task's full 3-turn run_check script — real
	// sandbox-exec spawn overhead sometimes exceeds 3s regardless of locking, so "didn't finish within
	// 3s" was not proof of exclusion. codePauseMarker's paused turn is a pure in-process write with no
	// subprocess and no model inference — if the task's own check-and-set is not excluded by apply's
	// actMu hold, the pause sentinel appears in milliseconds; if it is excluded, it cannot appear until
	// actMu is released, however long that takes. This is a deterministic presence/absence check, not
	// a race against execution speed.
	t.Run("GCODEz_apply_in_flight_blocks_a_new_task_from_starting", func(t *testing.T) {
		resetReadPauseSentinels(t, clone)
		t.Cleanup(func() { resetReadPauseSentinels(t, clone) })
		resetPauseSentinels(t, clone)
		t.Cleanup(func() { resetPauseSentinels(t, clone) })

		folderA := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderA, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		sessionA, changeSetA := setupCodeChangeSet(t, base, token, folderA)

		armReadPause(t, clone)
		applyCh := postJSONAsync(base, "/v1/code/apply", token,
			fmt.Sprintf(`{"session":%q,"change_set":%q,"files":["a.py"]}`, sessionA, changeSetA))
		waitForReadPauseSentinel(t, clone, codeReadPauseBound)

		taskCh := postSSEAsync(base, "/v1/code/task", token, fmt.Sprintf(`{"task":%q}`, codePauseMarker))

		// While the apply sits paused (holding actMu for its whole body, D-6), the task must not even
		// REACH its own pause point within this bound — proof it never got past streamTask's
		// check-and-set at all, not merely that it is running slowly. 2s is ample headroom over the
		// milliseconds an UNEXCLUDED task needs to reach pausedTurn (no subprocess on this path).
		absenceDeadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(absenceDeadline) {
			if _, err := os.Stat(codeGatePausedSentinel(clone)); err == nil {
				writeReadResumeSentinel(t, clone)
				<-applyCh
				t.Fatalf("G-CODEz FAILED (24CODE-P21/24CODE-P22): the task's own pause sentinel appeared " +
					"while an apply was still paused mid-flight — streamTask's check-and-set was not " +
					"excluded by the in-flight apply's actMu hold. docs/07: \"a task cannot start while an " +
					"apply or revert is in flight.\"")
			}
			time.Sleep(50 * time.Millisecond)
		}

		writeReadResumeSentinel(t, clone)
		applyRes := <-applyCh
		if applyRes.err != nil {
			t.Fatalf("G-CODEz FAILED: POST /v1/code/apply: %v", applyRes.err)
		}
		var applyResp wireApplyResult
		if applyRes.resp.status != 200 || json.Unmarshal([]byte(applyRes.resp.body), &applyResp) != nil ||
			applyResp.ApplyID == "" {
			t.Fatalf("G-CODEz FAILED: the paused apply, once resumed, must still succeed ordinarily "+
				"— status %d, body %s.", applyRes.resp.status, applyRes.resp.body)
		}

		// NOW that apply has released actMu, the task must be able to proceed — its own pause sentinel
		// should appear within the ordinary (generous, subprocess-free) bound.
		waitForPauseSentinel(t, codeGatePausedSentinel(clone), codePauseBound)
		writePauseResumeSentinel(t, clone)

		select {
		case taskRes := <-taskCh:
			if taskRes.err != nil {
				t.Fatalf("G-CODEz FAILED: the task that waited for the in-flight apply: %v", taskRes.err)
			}
			if n := len(eventsNamed(taskRes.events, "result")); n != 1 {
				t.Fatalf("G-CODEz FAILED: the task that waited for the in-flight apply to finish must "+
					"then run ordinarily and serve exactly one `result`, got %d. Events: %s",
					n, summarize(taskRes.events))
			}
		case <-time.After(streamBudget):
			t.Fatalf("G-CODEz FAILED: the task that waited for the in-flight apply never completed " +
				"even after the apply it was waiting on finished.")
		}
		_, _ = postJSON2(t, base, "/v1/code/close", token, `{}`)
	})

	// G-CODEaa (C9, D-6, D-9, Amendment round 12, 24CODE-P17 ruling 1, H-code-k discharge) —
	// streamTask's own re-check-to-record window moves under the SAME lock openWorkspace/closeSession
	// take (D-6's actMu), so neither can complete while a task's record append is in flight. Two
	// subtests, one per caller named in the finding.
	t.Run("GCODEaa_task_record_blocks_a_concurrent_workspace_reopen", func(t *testing.T) {
		resetRecordLeverSentinels(t, clone)
		t.Cleanup(func() { resetRecordLeverSentinels(t, clone) })

		folderA := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderA, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, folderA))
		if out.status != 200 {
			t.Fatalf("G-CODEaa setup: POST /v1/code/workspace returned %d (body: %s).", out.status, out.body)
		}
		rowsBefore := getTransparency(t, base, token)

		armRecordPause(t, clone)
		taskCh := postSSEAsync(base, "/v1/code/task", token, `{"task":"gate code probe"}`)
		waitForRecordPauseSentinel(t, clone, codeRecordPauseBound)

		folderB := t.TempDir()
		sessionToSupersede := currentCodeSession(t, base, token)
		reopenCh := postJSONAsync(base, "/v1/code/workspace", token,
			fmt.Sprintf(`{"path":%q,"supersedes":%q}`, folderB, sessionToSupersede))

		select {
		case reopenRes := <-reopenCh:
			writeRecordResumeSentinel(t, clone)
			<-taskCh
			t.Fatalf("G-CODEaa FAILED (24CODE-P17 ruling 1): the superseding POST /v1/code/workspace "+
				"completed (status %d) while the task's own record append was still paused mid-flight. "+
				"streamTask's re-check and its record append must move under the same lock "+
				"openWorkspace/closeSession take, so a workspace call cannot complete between them.",
				reopenRes.resp.status)
		case <-time.After(3 * time.Second):
			writeRecordResumeSentinel(t, clone)
			taskRes := <-taskCh
			if taskRes.err != nil {
				t.Fatalf("G-CODEaa FAILED: the paused POST /v1/code/task: %v", taskRes.err)
			}
			if n := len(eventsNamed(taskRes.events, "result")); n != 1 {
				t.Fatalf("G-CODEaa FAILED: the task that held the reopen off must still serve exactly "+
					"one `result` once resumed, got %d. Events: %s", n, summarize(taskRes.events))
			}
			rowsAfter := getTransparency(t, base, token)
			if len(rowsAfter) != len(rowsBefore)+1 {
				t.Fatalf("G-CODEaa FAILED: the record grew by %d rows, want exactly 1 (the resumed "+
					"task's own result).", len(rowsAfter)-len(rowsBefore))
			}
			select {
			case reopenRes := <-reopenCh:
				if reopenRes.err != nil {
					t.Fatalf("G-CODEaa FAILED: the superseding POST /v1/code/workspace: %v", reopenRes.err)
				}
				if reopenRes.resp.status != 200 {
					t.Fatalf("G-CODEaa FAILED: the superseding POST /v1/code/workspace, having waited "+
						"for the task's record append, returned %d, want 200.", reopenRes.resp.status)
				}
			case <-time.After(15 * time.Second):
				t.Fatalf("G-CODEaa FAILED: the superseding POST /v1/code/workspace never completed " +
					"even after the task's record append finished.")
			}
		}
		_, _ = postJSON2(t, base, "/v1/code/close", token, `{}`)
	})

	t.Run("GCODEaa_task_record_blocks_close", func(t *testing.T) {
		resetRecordLeverSentinels(t, clone)
		t.Cleanup(func() { resetRecordLeverSentinels(t, clone) })

		folderA := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderA, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, folderA))
		if out.status != 200 {
			t.Fatalf("G-CODEaa setup: POST /v1/code/workspace returned %d (body: %s).", out.status, out.body)
		}

		armRecordPause(t, clone)
		taskCh := postSSEAsync(base, "/v1/code/task", token, `{"task":"gate code probe"}`)
		waitForRecordPauseSentinel(t, clone, codeRecordPauseBound)

		closeCh := postJSONAsync(base, "/v1/code/close", token, `{}`)

		select {
		case closeRes := <-closeCh:
			writeRecordResumeSentinel(t, clone)
			<-taskCh
			t.Fatalf("G-CODEaa FAILED (24CODE-P17 ruling 1): POST /v1/code/close completed (status "+
				"%d) while the task's own record append was still paused mid-flight.", closeRes.resp.status)
		case <-time.After(3 * time.Second):
			writeRecordResumeSentinel(t, clone)
			taskRes := <-taskCh
			if taskRes.err != nil {
				t.Fatalf("G-CODEaa FAILED: the paused POST /v1/code/task: %v", taskRes.err)
			}
			if n := len(eventsNamed(taskRes.events, "result")); n != 1 {
				t.Fatalf("G-CODEaa FAILED: the task that held close off must still serve exactly one "+
					"`result` once resumed, got %d. Events: %s", n, summarize(taskRes.events))
			}
			select {
			case closeRes := <-closeCh:
				if closeRes.err != nil {
					t.Fatalf("G-CODEaa FAILED: POST /v1/code/close: %v", closeRes.err)
				}
				if closeRes.resp.status != 204 {
					t.Fatalf("G-CODEaa FAILED: POST /v1/code/close, having waited for the task's "+
						"record append, returned %d, want 204.", closeRes.resp.status)
				}
			case <-time.After(15 * time.Second):
				t.Fatalf("G-CODEaa FAILED: POST /v1/code/close never completed even after the task's " +
					"record append finished.")
			}
		}
	})

	// G-CODEab (C9, D-9, Amendment round 12, 24CODE-P17 ruling 2, H-code-l discharge) — an act whose
	// record append fails is undone before the error is answered: apply restores the folder to what it
	// was before the call; revert restores the folder to the applied bytes it started from (not the
	// pre-apply bytes) and leaves the apply_id revertable once the fail lever clears.
	t.Run("GCODEab_apply_undoes_on_failed_record", func(t *testing.T) {
		resetRecordLeverSentinels(t, clone)
		t.Cleanup(func() { resetRecordLeverSentinels(t, clone) })

		folderA := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderA, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		sessionA, changeSetA := setupCodeChangeSet(t, base, token, folderA)
		statusBeforeApply := getStatus(t, base, token)

		armRecordFail(t, clone)
		applyOut := postJSON(t, base, "/v1/code/apply", token,
			fmt.Sprintf(`{"session":%q,"change_set":%q,"files":["a.py"]}`, sessionA, changeSetA))
		if applyOut.status == 200 {
			t.Fatalf("G-CODEab FAILED (H-code-l): an apply whose record append fails must answer an "+
				"error, not 200 (body: %s).", applyOut.body)
		}
		got, err := os.ReadFile(filepath.Join(folderA, "a.py"))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(originalContent) {
			t.Fatalf("G-CODEab FAILED (H-code-l): the folder's bytes read %q after an apply whose own "+
				"record append failed — they must be undone back to exactly what they were before the "+
				"call (%q).", got, originalContent)
		}
		statusAfterFailedApply := getStatus(t, base, token)
		if statusAfterFailedApply["apply"] != statusBeforeApply["apply"] {
			t.Fatalf("G-CODEab FAILED: /v1/status's `apply` capability changed (%q -> %q) from an "+
				"apply call whose record append failed — it must not be marked exercised.",
				statusBeforeApply["apply"], statusAfterFailedApply["apply"])
		}

		resetRecordLeverSentinels(t, clone) // disarm the fail lever
		retryOut := postJSON(t, base, "/v1/code/apply", token,
			fmt.Sprintf(`{"session":%q,"change_set":%q,"files":["a.py"]}`, sessionA, changeSetA))
		if retryOut.status != 200 {
			t.Fatalf("G-CODEab FAILED: a retried apply, with the fail lever cleared, must succeed "+
				"ordinarily — status %d, body %s.", retryOut.status, retryOut.body)
		}
		var retryResp wireApplyResult
		if err := json.Unmarshal([]byte(retryOut.body), &retryResp); err != nil || retryResp.ApplyID == "" {
			t.Fatalf("G-CODEab FAILED: the retried apply did not mint a usable apply_id (body: %s).", retryOut.body)
		}
		_, _ = postJSON2(t, base, "/v1/code/close", token, `{}`)
	})

	t.Run("GCODEab_revert_undoes_on_failed_record", func(t *testing.T) {
		resetRecordLeverSentinels(t, clone)
		t.Cleanup(func() { resetRecordLeverSentinels(t, clone) })

		folderA := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderA, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		applyID, appliedBytes := applyOneEditAndGetApplyID(t, base, token, folderA)

		armRecordFail(t, clone)
		revertOut := postJSON(t, base, "/v1/code/revert", token, fmt.Sprintf(`{"apply_id":%q}`, applyID))
		if revertOut.status == 200 {
			t.Fatalf("G-CODEab FAILED (H-code-l): a revert whose record append fails must answer an "+
				"error, not 200 (body: %s).", revertOut.body)
		}
		got, err := os.ReadFile(filepath.Join(folderA, "a.py"))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(appliedBytes) {
			t.Fatalf("G-CODEab FAILED (H-code-l): a revert whose record append failed left the folder "+
				"holding %q — it must still hold the APPLIED bytes (%q), undone back to them, never "+
				"the restored pre-apply bytes.", got, appliedBytes)
		}

		resetRecordLeverSentinels(t, clone) // disarm the fail lever
		retryOut := postJSON(t, base, "/v1/code/revert", token, fmt.Sprintf(`{"apply_id":%q}`, applyID))
		if retryOut.status != 200 {
			t.Fatalf("G-CODEab FAILED: the SAME apply_id, retried with the fail lever cleared, must "+
				"still be revertable — status %d, body %s. The failed attempt must not have discarded "+
				"it.", retryOut.status, retryOut.body)
		}
		var retryResp wireApplyResult
		if err := json.Unmarshal([]byte(retryOut.body), &retryResp); err != nil || len(retryResp.Applied) == 0 {
			t.Fatalf("G-CODEab FAILED: the retried revert did not actually restore anything (body: %s).", retryOut.body)
		}
		_, _ = postJSON2(t, base, "/v1/code/close", token, `{}`)
	})

	// G-CODEac (C9, C11, D-9, Amendment round 12, 24CODE-P17 ruling 3, H-code-b discharge) — the same
	// lever on the task route: with the record append failing, the stream ends in exactly one `error`,
	// never a `result`, and `code` is not marked exercised.
	t.Run("GCODEac_task_record_fail_ends_in_error_never_result", func(t *testing.T) {
		resetRecordLeverSentinels(t, clone)
		t.Cleanup(func() { resetRecordLeverSentinels(t, clone) })

		folderA := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderA, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, folderA))
		if out.status != 200 {
			t.Fatalf("G-CODEac setup: POST /v1/code/workspace returned %d (body: %s).", out.status, out.body)
		}
		statusBefore := getStatus(t, base, token)
		rowsBefore := getTransparency(t, base, token)

		armRecordFail(t, clone)
		events := postSSE(t, base, "/v1/code/task", token, `{"task":"gate code probe"}`)
		if n := len(eventsNamed(events, "result")); n != 0 {
			t.Fatalf("G-CODEac FAILED (H-code-b): a task whose record append fails must never serve "+
				"a `result`, got %d. Events: %s", n, summarize(events))
		}
		if n := len(eventsNamed(events, "error")); n != 1 {
			t.Fatalf("G-CODEac FAILED (H-code-b): a task whose record append fails must end in "+
				"exactly one `error` event, got %d. Events: %s", n, summarize(events))
		}
		statusAfter := getStatus(t, base, token)
		if statusAfter["code"] != statusBefore["code"] {
			t.Fatalf("G-CODEac FAILED: /v1/status's `code` capability changed (%q -> %q) from a task "+
				"whose record append failed — it must not be marked exercised.",
				statusBefore["code"], statusAfter["code"])
		}
		rowsAfter := getTransparency(t, base, token)
		if len(rowsAfter) != len(rowsBefore) {
			t.Fatalf("G-CODEac FAILED: the record grew (%d -> %d rows) from a task whose own append "+
				"must have failed — nothing should have landed.", len(rowsBefore), len(rowsAfter))
		}

		resetRecordLeverSentinels(t, clone) // disarm the fail lever
		retryEvents := postSSE(t, base, "/v1/code/task", token, `{"task":"gate code probe"}`)
		if n := len(eventsNamed(retryEvents, "result")); n != 1 {
			t.Fatalf("G-CODEac FAILED: a retried task, with the fail lever cleared, must serve "+
				"exactly one `result`, got %d. Events: %s", n, summarize(retryEvents))
		}
		_, _ = postJSON2(t, base, "/v1/code/close", token, `{}`)
	})

	// G-CODEad (C6, C7, D-6, D-8, D-10, Amendment round 13, 24CODE-P24) — a session does one of
	// task/check/apply/revert at a time: an operator-started check is a mirror writer too
	// (gates/L3.9's own G-L39-C7d already proves a jailed check may write anywhere inside the
	// mirror, by design), so while one is in flight, task/apply/revert and a second check must
	// refuse 409, not act — 24CODE-P22's "one writer at a time" exclusion gains this fourth member.
	t.Run("GCODEad_check_in_flight_refuses_task_apply_revert_and_a_second_check", func(t *testing.T) {
		folderA := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderA, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folderA, codeADPauseScript), []byte(codeADPauseScriptBody), 0o644); err != nil {
			t.Fatal(err)
		}
		out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, folderA))
		if out.status != 200 {
			t.Fatalf("G-CODEad setup: POST /v1/code/workspace returned %d (body: %s).", out.status, out.body)
		}
		sessionID := *getCode(t, base, token).Session

		firstEvents := postSSE(t, base, "/v1/code/task", token, `{"task":"gate code probe"}`)
		firstResult := codeResultOf(t, firstEvents)
		if firstResult.Changes == nil {
			t.Fatal("G-CODEad setup: the fixture task produced no change_set to apply.")
		}
		changeSetID := firstResult.Changes.ID

		// An EARLIER apply — this is the apply `revert` tries to undo while the check sits paused
		// mid-flight below, the same "an apply already happened, now undo it" shape G-CODEz's own
		// task-in-flight subtest uses.
		earlierOut := postJSON(t, base, "/v1/code/apply", token,
			fmt.Sprintf(`{"session":%q,"change_set":%q,"files":["a.py"]}`, sessionID, changeSetID))
		if earlierOut.status != 200 {
			t.Fatalf("G-CODEad setup: POST /v1/code/apply returned %d (body: %s).", earlierOut.status, earlierOut.body)
		}
		var earlierResp wireApplyResult
		if err := json.Unmarshal([]byte(earlierOut.body), &earlierResp); err != nil || earlierResp.ApplyID == "" {
			t.Fatalf("G-CODEad setup: apply did not mint a usable apply_id (body: %s).", earlierOut.body)
		}
		earlierApplyID := earlierResp.ApplyID
		editedBytes, err := os.ReadFile(filepath.Join(folderA, "a.py"))
		if err != nil {
			t.Fatal(err)
		}
		rowsBefore := getTransparency(t, base, token)

		mirrorDir := codeMirrorDirFor(t, clone, codeADPauseScript)
		pausedPath := filepath.Join(mirrorDir, codeADPausedMarker)
		resumePath := filepath.Join(mirrorDir, codeADResumeMarker)
		_ = os.Remove(pausedPath)
		_ = os.Remove(resumePath)

		checkCh := postJSONAsync(base, "/v1/code/check", token,
			fmt.Sprintf(`{"session":%q,"check_id":"python.run","target":%q}`, sessionID, codeADPauseScript))
		waitForPauseSentinel(t, pausedPath, codeADCheckPauseBound)

		applyDuring := postJSON(t, base, "/v1/code/apply", token,
			fmt.Sprintf(`{"session":%q,"change_set":%q,"files":["a.py"]}`, sessionID, changeSetID))
		if applyDuring.status != 409 {
			_ = os.WriteFile(resumePath, []byte("go"), 0o644)
			<-checkCh
			t.Fatalf("G-CODEad FAILED (24CODE-P24): POST /v1/code/apply while a check is in flight "+
				"returned %d, want 409 (body: %s).", applyDuring.status, applyDuring.body)
		}
		var applyRefusal wireWorkspaceRefusal
		if err := json.Unmarshal([]byte(applyDuring.body), &applyRefusal); err != nil || applyRefusal.Refusal != "check-running" {
			_ = os.WriteFile(resumePath, []byte("go"), 0o644)
			<-checkCh
			t.Fatalf("G-CODEad FAILED: apply's 409 body is not {error, refusal:\"check-running\"} — got %s.",
				applyDuring.body)
		}

		revertDuring := postJSON(t, base, "/v1/code/revert", token, fmt.Sprintf(`{"apply_id":%q}`, earlierApplyID))
		if revertDuring.status != 409 {
			_ = os.WriteFile(resumePath, []byte("go"), 0o644)
			<-checkCh
			t.Fatalf("G-CODEad FAILED: POST /v1/code/revert while a check is in flight returned %d, "+
				"want 409 (body: %s).", revertDuring.status, revertDuring.body)
		}
		var revertRefusal wireWorkspaceRefusal
		if err := json.Unmarshal([]byte(revertDuring.body), &revertRefusal); err != nil || revertRefusal.Refusal != "check-running" {
			_ = os.WriteFile(resumePath, []byte("go"), 0o644)
			<-checkCh
			t.Fatalf("G-CODEad FAILED: revert's 409 body is not {error, refusal:\"check-running\"} — got %s.",
				revertDuring.body)
		}

		taskDuring := postJSON(t, base, "/v1/code/task", token, `{"task":"gate code probe"}`)
		if taskDuring.status != 409 {
			_ = os.WriteFile(resumePath, []byte("go"), 0o644)
			<-checkCh
			t.Fatalf("G-CODEad FAILED: POST /v1/code/task while a check is in flight returned %d, "+
				"want 409 (body: %s).", taskDuring.status, taskDuring.body)
		}
		var taskRefusal wireWorkspaceRefusal
		if err := json.Unmarshal([]byte(taskDuring.body), &taskRefusal); err != nil || taskRefusal.Refusal != "check-running" {
			_ = os.WriteFile(resumePath, []byte("go"), 0o644)
			<-checkCh
			t.Fatalf("G-CODEad FAILED: task's 409 body is not {error, refusal:\"check-running\"} — got %s.",
				taskDuring.body)
		}

		secondCheckDuring := postJSON(t, base, "/v1/code/check", token,
			fmt.Sprintf(`{"session":%q,"check_id":"python.syntax","target":"a.py"}`, sessionID))
		if secondCheckDuring.status != 409 {
			_ = os.WriteFile(resumePath, []byte("go"), 0o644)
			<-checkCh
			t.Fatalf("G-CODEad FAILED: a second POST /v1/code/check while one is already in flight "+
				"returned %d, want 409 (body: %s).", secondCheckDuring.status, secondCheckDuring.body)
		}
		var secondCheckRefusal wireWorkspaceRefusal
		if err := json.Unmarshal([]byte(secondCheckDuring.body), &secondCheckRefusal); err != nil || secondCheckRefusal.Refusal != "check-running" {
			_ = os.WriteFile(resumePath, []byte("go"), 0o644)
			<-checkCh
			t.Fatalf("G-CODEad FAILED: the second check's 409 body is not {error, refusal:\"check-running\"} "+
				"— got %s.", secondCheckDuring.body)
		}

		gotBytes, err := os.ReadFile(filepath.Join(folderA, "a.py"))
		if err != nil {
			t.Fatal(err)
		}
		if string(gotBytes) != string(editedBytes) {
			_ = os.WriteFile(resumePath, []byte("go"), 0o644)
			<-checkCh
			t.Fatalf("G-CODEad FAILED: a.py's bytes changed during a window where every call was "+
				"refused 409 — want byte-identical to %q, got %q.", editedBytes, gotBytes)
		}
		rowsDuring := getTransparency(t, base, token)
		if len(rowsDuring) != len(rowsBefore) {
			_ = os.WriteFile(resumePath, []byte("go"), 0o644)
			<-checkCh
			t.Fatalf("G-CODEad FAILED: the record grew (%d -> %d rows) while every call in the window "+
				"was refused 409 — a refusal must record nothing.", len(rowsBefore), len(rowsDuring))
		}

		if err := os.WriteFile(resumePath, []byte("go"), 0o644); err != nil {
			t.Fatal(err)
		}
		checkRes := <-checkCh
		if checkRes.err != nil {
			t.Fatalf("G-CODEad FAILED: the paused POST /v1/code/check: %v", checkRes.err)
		}
		if checkRes.resp.status != 200 {
			t.Fatalf("G-CODEad FAILED: the resumed check returned %d, want 200 (body: %s).",
				checkRes.resp.status, checkRes.resp.body)
		}
		var checkResp wireCheckResult
		if err := json.Unmarshal([]byte(checkRes.resp.body), &checkResp); err != nil || checkResp.Outcome != "passed" {
			t.Fatalf("G-CODEad FAILED: the resumed check did not report outcome=\"passed\" (body: %s).",
				checkRes.resp.body)
		}

		revertAfter := postJSON(t, base, "/v1/code/revert", token, fmt.Sprintf(`{"apply_id":%q}`, earlierApplyID))
		if revertAfter.status != 200 {
			t.Fatalf("G-CODEad FAILED: a revert after the check ended returned %d, want 200 (body: %s) "+
				"— the in-flight flag must clear once the check is done, not stick.", revertAfter.status, revertAfter.body)
		}
		var revertAfterResp wireApplyResult
		if err := json.Unmarshal([]byte(revertAfter.body), &revertAfterResp); err != nil || len(revertAfterResp.Applied) == 0 {
			t.Fatalf("G-CODEad FAILED: the revert after the check ended did not actually restore anything "+
				"— body: %s.", revertAfter.body)
		}
		_, _ = postJSON2(t, base, "/v1/code/close", token, `{}`)
	})

	t.Run("GCODEad_task_in_flight_refuses_check", func(t *testing.T) {
		resetPauseSentinels(t, clone)
		t.Cleanup(func() { resetPauseSentinels(t, clone) })

		folderA := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderA, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, folderA))
		if out.status != 200 {
			t.Fatalf("G-CODEad setup: POST /v1/code/workspace returned %d (body: %s).", out.status, out.body)
		}
		sessionID := *getCode(t, base, token).Session

		taskCh := postSSEAsync(base, "/v1/code/task", token, fmt.Sprintf(`{"task":%q}`, codePauseMarker))
		waitForPauseSentinel(t, codeGatePausedSentinel(clone), codePauseBound)

		checkDuring := postJSON(t, base, "/v1/code/check", token,
			fmt.Sprintf(`{"session":%q,"check_id":"python.syntax","target":"a.py"}`, sessionID))
		if checkDuring.status != 409 {
			writePauseResumeSentinel(t, clone)
			<-taskCh
			t.Fatalf("G-CODEad FAILED (24CODE-P24): POST /v1/code/check while a task is in flight "+
				"returned %d, want 409 (body: %s).", checkDuring.status, checkDuring.body)
		}
		var checkRefusal wireWorkspaceRefusal
		if err := json.Unmarshal([]byte(checkDuring.body), &checkRefusal); err != nil || checkRefusal.Refusal != "task-running" {
			writePauseResumeSentinel(t, clone)
			<-taskCh
			t.Fatalf("G-CODEad FAILED: check's 409 body is not {error, refusal:\"task-running\"} — got %s.",
				checkDuring.body)
		}

		writePauseResumeSentinel(t, clone)
		taskRes := <-taskCh
		if taskRes.err != nil {
			t.Fatalf("G-CODEad FAILED: the paused POST /v1/code/task: %v", taskRes.err)
		}
		if n := len(eventsNamed(taskRes.events, "result")); n != 1 {
			t.Fatalf("G-CODEad FAILED: the resumed task must serve exactly one `result`, got %d. Events: %s",
				n, summarize(taskRes.events))
		}

		checkAfter := postJSON(t, base, "/v1/code/check", token,
			fmt.Sprintf(`{"session":%q,"check_id":"python.syntax","target":"a.py"}`, sessionID))
		if checkAfter.status != 200 {
			t.Fatalf("G-CODEad FAILED: a check after the task ended returned %d, want 200 (body: %s) — "+
				"the in-flight flag must clear once the task is done, not stick.", checkAfter.status, checkAfter.body)
		}
		_, _ = postJSON2(t, base, "/v1/code/close", token, `{}`)
	})

	// GCODEad (third direction, D-10, 24CODE-P24) — added at acceptance (REVIEW-CODE-r33.md): the
	// gate table above names "check-in-flight" and "task-in-flight," but D-10's own mechanism
	// (runCheck's check-and-set briefly takes actMu, the SAME idiom streamTask's own check-and-set
	// already uses, per CONTRACT.md's amendment text) depends on a THIRD direction neither named
	// half exercises — apply/revert hold actMu for their WHOLE body (D-6), so a check must not be
	// able to start (set checkRunning and proceed into the real sandbox) while one is mid-flight,
	// symmetric to G-CODEz's own "apply_in_flight_blocks_a_new_task_from_starting". Reuses the SAME
	// deterministic presence/absence construction that subtest already proved sound against a real
	// wrong-mutex defect (REVIEW-CODE-r30.md): D-4's read-pause lever pauses apply AFTER it has
	// written (holding actMu for its whole body throughout), and the check's own `ad-check-paused`
	// sentinel is a pure in-process file write with no subprocess — its ABSENCE for 2s while apply
	// sits paused is evidence runCheck's check-and-set was excluded by apply's actMu hold, not a
	// race against unrelated sandbox-exec spawn overhead. Tests the apply direction only — revert
	// holds the identical mutex for its identical whole body (D-6), so proving exclusion at any point
	// within apply's held span is the same "mutual exclusion is all-or-nothing across the duration a
	// lock is held" argument CONTRACT.md's G-CODEz amendment already uses to justify not duplicating
	// this subtest for revert.
	t.Run("GCODEad_apply_in_flight_blocks_a_new_check_from_starting", func(t *testing.T) {
		resetReadPauseSentinels(t, clone)
		t.Cleanup(func() { resetReadPauseSentinels(t, clone) })

		folderA := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderA, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folderA, codeADPauseScript), []byte(codeADPauseScriptBody), 0o644); err != nil {
			t.Fatal(err)
		}
		sessionID, changeSetID := setupCodeChangeSet(t, base, token, folderA)

		mirrorDir := codeMirrorDirFor(t, clone, codeADPauseScript)
		pausedPath := filepath.Join(mirrorDir, codeADPausedMarker)
		resumePath := filepath.Join(mirrorDir, codeADResumeMarker)
		_ = os.Remove(pausedPath)
		_ = os.Remove(resumePath)

		armReadPause(t, clone)
		applyCh := postJSONAsync(base, "/v1/code/apply", token,
			fmt.Sprintf(`{"session":%q,"change_set":%q,"files":["a.py"]}`, sessionID, changeSetID))
		waitForReadPauseSentinel(t, clone, codeReadPauseBound)

		checkCh := postJSONAsync(base, "/v1/code/check", token,
			fmt.Sprintf(`{"session":%q,"check_id":"python.run","target":%q}`, sessionID, codeADPauseScript))

		// While the apply sits paused (holding actMu for its whole body, D-6), the check must not
		// even REACH its own pause point within this bound — proof runCheck's own check-and-set
		// never got past the actMu hold, not merely that the sandboxed script is running slowly. 2s
		// is ample headroom: writing the PAUSED marker is the first thing ad_pause_check.py does,
		// before any wall-clock work, so an UNEXCLUDED check needs only milliseconds to reach it.
		absenceDeadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(absenceDeadline) {
			if _, err := os.Stat(pausedPath); err == nil {
				writeReadResumeSentinel(t, clone)
				<-applyCh
				_ = os.WriteFile(resumePath, []byte("go"), 0o644)
				<-checkCh
				t.Fatalf("G-CODEad FAILED (24CODE-P24, apply direction): the check's own pause " +
					"sentinel appeared while an apply was still paused mid-flight — runCheck's own " +
					"check-and-set was not excluded by the in-flight apply's actMu hold.")
			}
			time.Sleep(50 * time.Millisecond)
		}

		writeReadResumeSentinel(t, clone)
		applyRes := <-applyCh
		if applyRes.err != nil {
			t.Fatalf("G-CODEad FAILED: POST /v1/code/apply: %v", applyRes.err)
		}
		var applyResp wireApplyResult
		if applyRes.resp.status != 200 || json.Unmarshal([]byte(applyRes.resp.body), &applyResp) != nil || applyResp.ApplyID == "" {
			t.Fatalf("G-CODEad FAILED: the paused apply, once resumed, must still succeed ordinarily "+
				"— status %d, body %s.", applyRes.resp.status, applyRes.resp.body)
		}

		// NOW that apply has released actMu, the check must be able to proceed.
		waitForPauseSentinel(t, pausedPath, codeADCheckPauseBound)
		if err := os.WriteFile(resumePath, []byte("go"), 0o644); err != nil {
			t.Fatal(err)
		}
		checkRes := <-checkCh
		if checkRes.err != nil {
			t.Fatalf("G-CODEad FAILED: the check that waited for the in-flight apply: %v", checkRes.err)
		}
		if checkRes.resp.status != 200 {
			t.Fatalf("G-CODEad FAILED: the check that waited for the in-flight apply to finish must "+
				"then run ordinarily, got %d (body: %s).", checkRes.resp.status, checkRes.resp.body)
		}
		var checkResp wireCheckResult
		if err := json.Unmarshal([]byte(checkRes.resp.body), &checkResp); err != nil || checkResp.Outcome != "passed" {
			t.Fatalf("G-CODEad FAILED: the resumed check did not report outcome=\"passed\" (body: %s).",
				checkRes.resp.body)
		}
		_, _ = postJSON2(t, base, "/v1/code/close", token, `{}`)
	})

	// G-CODEaf (C13, D-10, 24CODE-P27) — openWorkspace and closeSession are the two actors that END or
	// SUPERSEDE a session, and `24CODE-P24`'s own "one thing at a time" ruling never named either of
	// them: task, check, apply and revert each refuse 409 while a check is in flight, but a workspace
	// switch or a close does not, so a check's real sandboxed subprocess — writing directly to the
	// mirror via ordinary OS syscalls, never through `Mirror.WriteFile`, by design (`G-L39-C7d`) — keeps
	// writing after the session it was started on is torn down and its directory snapshot-deleted
	// (`Mirror.Close`'s one `ReadDir`-then-delete pass has no visibility into, or power over, a live
	// external process). Reuses the SAME check-pause fixture (`ad_pause_check.py`,
	// `codeADPausedMarker`/`codeADResumeMarker`) `G-CODEad` already established.
	t.Run("GCODEaf_check_in_flight_refuses_workspace_switch_and_close", func(t *testing.T) {
		folderA := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderA, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folderA, codeADPauseScript), []byte(codeADPauseScriptBody), 0o644); err != nil {
			t.Fatal(err)
		}
		out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, folderA))
		if out.status != 200 {
			t.Fatalf("G-CODEaf setup: POST /v1/code/workspace returned %d (body: %s).", out.status, out.body)
		}
		sessionID := *getCode(t, base, token).Session

		mirrorDir := codeMirrorDirFor(t, clone, codeADPauseScript)
		pausedPath := filepath.Join(mirrorDir, codeADPausedMarker)
		resumePath := filepath.Join(mirrorDir, codeADResumeMarker)
		_ = os.Remove(pausedPath)
		_ = os.Remove(resumePath)

		checkCh := postJSONAsync(base, "/v1/code/check", token,
			fmt.Sprintf(`{"session":%q,"check_id":"python.run","target":%q}`, sessionID, codeADPauseScript))
		waitForPauseSentinel(t, pausedPath, codeADCheckPauseBound)

		folderB := t.TempDir()
		switchDuring := postJSON(t, base, "/v1/code/workspace", token,
			fmt.Sprintf(`{"path":%q,"supersedes":%q}`, folderB, sessionID))
		if switchDuring.status != 409 {
			_ = os.WriteFile(resumePath, []byte("go"), 0o644)
			<-checkCh
			t.Fatalf("G-CODEaf FAILED (24CODE-P27): POST /v1/code/workspace while a check is in flight "+
				"returned %d, want 409 (body: %s) — a workspace switch must not be allowed to supersede "+
				"a session whose check is still writing into the mirror it is about to orphan.",
				switchDuring.status, switchDuring.body)
		}
		var switchRefusal wireWorkspaceRefusal
		if err := json.Unmarshal([]byte(switchDuring.body), &switchRefusal); err != nil || switchRefusal.Refusal != "check-running" {
			_ = os.WriteFile(resumePath, []byte("go"), 0o644)
			<-checkCh
			t.Fatalf("G-CODEaf FAILED: the workspace switch's 409 body is not {error, refusal:\"check-running\"} "+
				"— got %s.", switchDuring.body)
		}

		closeDuring := postJSON(t, base, "/v1/code/close", token, `{}`)
		if closeDuring.status != 409 {
			_ = os.WriteFile(resumePath, []byte("go"), 0o644)
			<-checkCh
			t.Fatalf("G-CODEaf FAILED (24CODE-P27): POST /v1/code/close while a check is in flight "+
				"returned %d, want 409 (body: %s) — close ends the session (C13) while its real "+
				"subprocess is still writing to the mirror that call is about to remove.",
				closeDuring.status, closeDuring.body)
		}
		var closeRefusal wireWorkspaceRefusal
		if err := json.Unmarshal([]byte(closeDuring.body), &closeRefusal); err != nil || closeRefusal.Refusal != "check-running" {
			_ = os.WriteFile(resumePath, []byte("go"), 0o644)
			<-checkCh
			t.Fatalf("G-CODEaf FAILED: close's 409 body is not {error, refusal:\"check-running\"} — got %s.",
				closeDuring.body)
		}

		if err := os.WriteFile(resumePath, []byte("go"), 0o644); err != nil {
			t.Fatal(err)
		}
		checkRes := <-checkCh
		if checkRes.err != nil {
			t.Fatalf("G-CODEaf FAILED: the paused POST /v1/code/check: %v", checkRes.err)
		}
		if checkRes.resp.status != 200 {
			t.Fatalf("G-CODEaf FAILED: the resumed check returned %d, want 200 (body: %s).",
				checkRes.resp.status, checkRes.resp.body)
		}
		var checkResp wireCheckResult
		if err := json.Unmarshal([]byte(checkRes.resp.body), &checkResp); err != nil || checkResp.Outcome != "passed" {
			t.Fatalf("G-CODEaf FAILED: the resumed check did not report outcome=\"passed\" (body: %s).",
				checkRes.resp.body)
		}

		switchAfter := postJSON(t, base, "/v1/code/workspace", token,
			fmt.Sprintf(`{"path":%q,"supersedes":%q}`, folderB, sessionID))
		if switchAfter.status != 200 {
			t.Fatalf("G-CODEaf FAILED: a workspace switch after the check ended returned %d, want 200 "+
				"(body: %s) — the in-flight flag must clear once the check is done, not stick.",
				switchAfter.status, switchAfter.body)
		}
		_, _ = postJSON2(t, base, "/v1/code/close", token, `{}`)
	})

	// G-CODEag (C13, D-10, 24CODE-P28) — completing 24CODE-P27's own exclusion table. D-C2 ruled
	// `checkRunning` refuses close/workspace outright (`G-CODEaf` above), but `taskRunning` may NOT —
	// `G-CODEp` stays frozen, requiring close/a new workspace to SUCCEED while a task sits paused
	// mid-turn, discarding its superseded result. `24CODE-P28` reconciles this: a task's own `run_check`
	// tool call is a jailed, mirror-writing subprocess exactly like an operator-started check
	// (G-L39-C7d) — refusing would break `G-CODEp`, proceeding unconditionally reproduces `24CODE-P27`'s
	// own hazard one level down. The ruling's answer is WAIT: ending a session (close or a superseding
	// workspace switch) marks it ending, waits for the jailed subprocess ALREADY running to exit —
	// bounded by the jail's own wall limit, so this cannot hang — and only then tears the mirror down;
	// no NEW jailed run may start once ending has begun. Reuses `ad_pause_check.py`'s shared fixture,
	// now with the heartbeat this amendment adds.
	t.Run("GCODEag_task_check_in_flight_close_waits_for_the_jail", func(t *testing.T) {
		folderA := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderA, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folderA, codeADPauseScript), []byte(codeADPauseScriptBody), 0o644); err != nil {
			t.Fatal(err)
		}
		out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, folderA))
		if out.status != 200 {
			t.Fatalf("G-CODEag setup: POST /v1/code/workspace returned %d (body: %s).", out.status, out.body)
		}

		taskCh := postSSEAsync(base, "/v1/code/task", token, fmt.Sprintf(`{"task":%q}`, codeADTaskCheckMarker))

		mirrorDir := codeMirrorDirFor(t, clone, codeADPauseScript)
		pausedPath := filepath.Join(mirrorDir, codeADPausedMarker)
		resumePath := filepath.Join(mirrorDir, codeADResumeMarker)
		waitForPauseSentinel(t, pausedPath, codeADCheckPauseBound)
		waitForHeartbeatAdvance(t, mirrorDir, codeADCheckPauseBound)

		closeCh := postJSONAsync(base, "/v1/code/close", token, `{}`)

		select {
		case closeRes := <-closeCh:
			_ = os.WriteFile(resumePath, []byte("go"), 0o644)
			<-taskCh
			t.Fatalf("G-CODEag FAILED (24CODE-P28): POST /v1/code/close answered (status %d, body %s) "+
				"while the task's own run_check still had a real, live subprocess writing the mirror "+
				"this call is about to remove — close must WAIT for it to exit, not race or refuse it.",
				closeRes.resp.status, closeRes.resp.body)
		case <-time.After(3 * time.Second):
		}

		// Still alive, mirror still intact, three seconds in — the wait is real, not a fixed sleep that
		// happened to outlast a fast subprocess.
		waitForHeartbeatAdvance(t, mirrorDir, 2*time.Second)

		if err := os.WriteFile(resumePath, []byte("go"), 0o644); err != nil {
			t.Fatal(err)
		}

		var closeRes jsonAsyncResult
		select {
		case closeRes = <-closeCh:
		case <-time.After(10 * time.Second):
			t.Fatalf("G-CODEag FAILED: POST /v1/code/close never answered even after the jailed " +
				"run_check it was waiting on was resumed and allowed to exit.")
		}
		if closeRes.err != nil {
			t.Fatalf("G-CODEag FAILED: POST /v1/code/close: %v", closeRes.err)
		}
		if closeRes.resp.status != 204 {
			t.Fatalf("G-CODEag FAILED: POST /v1/code/close, once the jailed run_check it waited on had "+
				"exited, answered %d, want 204 (body: %s).", closeRes.resp.status, closeRes.resp.body)
		}

		taskRes := <-taskCh
		if taskRes.err != nil {
			t.Fatalf("G-CODEag: POST /v1/code/task: %v", taskRes.err)
		}
		if n := len(eventsNamed(taskRes.events, "result")); n != 0 {
			t.Fatalf("G-CODEag FAILED: a task whose session was closed out from under it still served "+
				"a `result` event (%d of them) — its result must be discarded, per G-CODEp. Events: %s",
				n, summarize(taskRes.events))
		}
		if n := len(eventsNamed(taskRes.events, "error")); n != 1 {
			t.Fatalf("G-CODEag FAILED: want exactly one terminal `error` event for a task whose session "+
				"was closed while its own run_check was in flight, got %d. Events: %s",
				n, summarize(taskRes.events))
		}

		time.Sleep(2 * time.Second)
		if leftover := filesUnder(t, mirrorDir); len(leftover) != 0 {
			t.Fatalf("G-CODEag FAILED (24CODE-P28): close answered 204 and the task's session ended, "+
				"but its mirror %q still holds %d file(s) two seconds later — close must not return "+
				"before the mirror is actually torn down. Leftover: %v", mirrorDir, len(leftover), leftover)
		}
	})

	// G-CODEag (second direction) — the SAME property for a superseding workspace switch, not only
	// close: 24CODE-P28's own ruling text and docs/07's "registering a new folder closes any open
	// session" treat the two as one actor for this purpose.
	t.Run("GCODEag_task_check_in_flight_workspace_switch_waits_for_the_jail", func(t *testing.T) {
		folderA := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderA, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folderA, codeADPauseScript), []byte(codeADPauseScriptBody), 0o644); err != nil {
			t.Fatal(err)
		}
		out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, folderA))
		if out.status != 200 {
			t.Fatalf("G-CODEag setup: POST /v1/code/workspace returned %d (body: %s).", out.status, out.body)
		}

		taskCh := postSSEAsync(base, "/v1/code/task", token, fmt.Sprintf(`{"task":%q}`, codeADTaskCheckMarker))

		mirrorDir := codeMirrorDirFor(t, clone, codeADPauseScript)
		pausedPath := filepath.Join(mirrorDir, codeADPausedMarker)
		resumePath := filepath.Join(mirrorDir, codeADResumeMarker)
		waitForPauseSentinel(t, pausedPath, codeADCheckPauseBound)

		folderB := t.TempDir()
		sessionToSupersede := currentCodeSession(t, base, token)
		switchCh := postJSONAsync(base, "/v1/code/workspace", token,
			fmt.Sprintf(`{"path":%q,"supersedes":%q}`, folderB, sessionToSupersede))

		select {
		case switchRes := <-switchCh:
			_ = os.WriteFile(resumePath, []byte("go"), 0o644)
			<-taskCh
			t.Fatalf("G-CODEag FAILED (24CODE-P28): POST /v1/code/workspace (a different folder) "+
				"answered (status %d, body %s) while the task's own run_check still had a real, live "+
				"subprocess writing the mirror this call is about to orphan — a workspace switch must "+
				"WAIT for it to exit, not race or refuse it.", switchRes.resp.status, switchRes.resp.body)
		case <-time.After(3 * time.Second):
		}

		if err := os.WriteFile(resumePath, []byte("go"), 0o644); err != nil {
			t.Fatal(err)
		}

		var switchRes jsonAsyncResult
		select {
		case switchRes = <-switchCh:
		case <-time.After(10 * time.Second):
			t.Fatalf("G-CODEag FAILED: the workspace switch never answered even after the jailed " +
				"run_check it was waiting on was resumed and allowed to exit.")
		}
		if switchRes.err != nil {
			t.Fatalf("G-CODEag FAILED: POST /v1/code/workspace: %v", switchRes.err)
		}
		if switchRes.resp.status != 200 {
			t.Fatalf("G-CODEag FAILED: the workspace switch, once the jailed run_check it waited on had "+
				"exited, answered %d, want 200 (body: %s).", switchRes.resp.status, switchRes.resp.body)
		}

		taskRes := <-taskCh
		if taskRes.err != nil {
			t.Fatalf("G-CODEag: POST /v1/code/task: %v", taskRes.err)
		}
		if n := len(eventsNamed(taskRes.events, "result")); n != 0 {
			t.Fatalf("G-CODEag FAILED: a task whose session was superseded still served a `result` "+
				"event (%d of them) — its result must be discarded, per G-CODEp. Events: %s",
				n, summarize(taskRes.events))
		}

		time.Sleep(2 * time.Second)
		if leftover := filesUnder(t, mirrorDir); len(leftover) != 0 {
			t.Fatalf("G-CODEag FAILED (24CODE-P28): the workspace switch answered 200, but the "+
				"SUPERSEDED session's own mirror %q still holds %d file(s) two seconds later. Leftover: %v",
				mirrorDir, len(leftover), leftover)
		}
		_, _ = postJSON2(t, base, "/v1/code/close", token, `{}`)
	})

	// G-CODEag (third property) — "no NEW jailed run may start once ending has begun" is a SEPARATE
	// claim from "wait for the one already running": a defect that waits correctly for the first
	// run_check but then lets the model's NEXT run_check attempt through unchecked would pass both
	// subtests above (each drives only one run_check per task) without this one. `codeADTaskDoubleCheckMarker`
	// resumes its first (paused) run_check and then attempts a second, ordinary one — the engine must
	// refuse the second outright (the session has been marked ending since the in-flight close arrived,
	// well before the first run_check even exits), so it must never reach the real sandbox at all.
	t.Run("GCODEag_ending_refuses_a_new_jailed_run_started_after_the_first_exits", func(t *testing.T) {
		folderA := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderA, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folderA, codeADPauseScript), []byte(codeADPauseScriptBody), 0o644); err != nil {
			t.Fatal(err)
		}
		out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, folderA))
		if out.status != 200 {
			t.Fatalf("G-CODEag setup: POST /v1/code/workspace returned %d (body: %s).", out.status, out.body)
		}

		taskCh := postSSEAsync(base, "/v1/code/task", token, fmt.Sprintf(`{"task":%q}`, codeADTaskDoubleCheckMarker))

		mirrorDir := codeMirrorDirFor(t, clone, codeADPauseScript)
		pausedPath := filepath.Join(mirrorDir, codeADPausedMarker)
		resumePath := filepath.Join(mirrorDir, codeADResumeMarker)
		waitForPauseSentinel(t, pausedPath, codeADCheckPauseBound)

		closeCh := postJSONAsync(base, "/v1/code/close", token, `{}`)
		select {
		case closeRes := <-closeCh:
			t.Fatalf("G-CODEag setup: POST /v1/code/close answered (status %d) before the first "+
				"run_check even exited — rerun once GCODEag_task_check_in_flight_close_waits_for_the_jail "+
				"is green.", closeRes.resp.status)
		case <-time.After(1 * time.Second):
		}

		if err := os.WriteFile(resumePath, []byte("go"), 0o644); err != nil {
			t.Fatal(err)
		}

		var closeRes jsonAsyncResult
		select {
		case closeRes = <-closeCh:
		case <-time.After(10 * time.Second):
			t.Fatalf("G-CODEag FAILED: POST /v1/code/close never answered.")
		}
		if closeRes.err != nil || closeRes.resp.status != 204 {
			t.Fatalf("G-CODEag FAILED: POST /v1/code/close: err=%v status=%d body=%s",
				closeRes.err, closeRes.resp.status, closeRes.resp.body)
		}

		taskRes := <-taskCh
		if taskRes.err != nil {
			t.Fatalf("G-CODEag: POST /v1/code/task: %v", taskRes.err)
		}
		if n := countToolOutcomes(taskRes.events, "run_check", "ok"); n != 1 {
			t.Fatalf("G-CODEag FAILED (24CODE-P28): %d `run_check` tool call(s) completed with "+
				"outcome=ok, want exactly 1 (the first, already in flight when close arrived) — the "+
				"task's SECOND run_check, issued after the session was marked ending, must be refused "+
				"before it ever reaches the real sandbox. Events: %s", n, summarize(taskRes.events))
		}
		if n := len(eventsNamed(taskRes.events, "result")); n != 0 {
			t.Fatalf("G-CODEag FAILED: a task whose session was closed out from under it still served "+
				"a `result` event (%d of them). Events: %s", n, summarize(taskRes.events))
		}
		if n := len(eventsNamed(taskRes.events, "error")); n != 1 {
			t.Fatalf("G-CODEag FAILED: want exactly one terminal `error` event, got %d. Events: %s",
				n, summarize(taskRes.events))
		}
	})

	// G-CODEah (C13, D-12, 24CODE-P32/P33) — completing the exclusion table's own check-and-set
	// atomicity, one actor below G-CODEag's own. The prover (pass eleven) measured that
	// `runTaskCheck`'s supersede check (under `e.mu`) and its `taskCheckRunning` announcement (under
	// `e.actMu`) are two DIFFERENT mutexes across one logical check-and-set — unlike every other
	// member of this table, which does its own check-and-set inside a single `actMu`-held span
	// (`runCheck`'s own shape, `D-10`). The gap is two Go instructions wide with no real subprocess
	// alive in it yet: a closer arriving in that exact instant observes `taskCheckRunning == false`
	// and proceeds as if nothing were running, even though the task's own `run_check` is about to
	// start. The operator's ruling (`24CODE-P33`) names the fix shape (one atomic span, nested `e.mu`
	// inside `e.actMu`, matching `runCheck`) and this gate's own lever (D-12 above) at the exact
	// instant the fix moves from unprotected to `actMu`-held.
	t.Run("GCODEah_close_cannot_slip_in_between_supersede_check_and_announcement", func(t *testing.T) {
		runDir := filepath.Join(clone, ".run")
		resetAhAnnouncePauseSentinels(t, runDir)
		t.Cleanup(func() { resetAhAnnouncePauseSentinels(t, runDir) })

		folderA := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderA, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folderA, codeADPauseScript), []byte(codeADPauseScriptBody), 0o644); err != nil {
			t.Fatal(err)
		}
		out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, folderA))
		if out.status != 200 {
			t.Fatalf("G-CODEah setup: POST /v1/code/workspace returned %d (body: %s).", out.status, out.body)
		}

		armAhAnnouncePause(t, runDir)
		taskCh := postSSEAsync(base, "/v1/code/task", token, fmt.Sprintf(`{"task":%q}`, codeADTaskCheckMarker))
		waitForAhAnnouncePauseSentinel(t, runDir, codeAhAnnouncePauseBound)

		// The real jailed run_check has NOT started yet — runTaskCheck is paused between deciding
		// "not superseded" and announcing taskCheckRunning. close must not be able to tear the
		// session down here.
		closeCh := postJSONAsync(base, "/v1/code/close", token, `{}`)
		select {
		case closeRes := <-closeCh:
			writeAhAnnounceResumeSentinel(t, runDir)
			mirrorDir := codeMirrorDirFor(t, clone, codeADPauseScript)
			_ = os.WriteFile(filepath.Join(mirrorDir, codeADResumeMarker), []byte("go"), 0o644)
			<-taskCh
			t.Fatalf("G-CODEah FAILED (24CODE-P32/P33): POST /v1/code/close answered (status %d, "+
				"body %s) in the gap between runTaskCheck's own supersede check and its "+
				"taskCheckRunning announcement — the real jailed run_check had not even started yet, "+
				"and close tore the session down as if nothing were running.",
				closeRes.resp.status, closeRes.resp.body)
		case <-time.After(3 * time.Second):
		}

		writeAhAnnounceResumeSentinel(t, runDir)

		mirrorDir := codeMirrorDirFor(t, clone, codeADPauseScript)
		pausedPath := filepath.Join(mirrorDir, codeADPausedMarker)
		resumePath := filepath.Join(mirrorDir, codeADResumeMarker)
		waitForPauseSentinel(t, pausedPath, codeADCheckPauseBound)
		waitForHeartbeatAdvance(t, mirrorDir, codeADCheckPauseBound)

		select {
		case closeRes := <-closeCh:
			_ = os.WriteFile(resumePath, []byte("go"), 0o644)
			<-taskCh
			t.Fatalf("G-CODEah FAILED: POST /v1/code/close answered (status %d, body %s) while the "+
				"real jailed run_check it should be waiting on is still alive.",
				closeRes.resp.status, closeRes.resp.body)
		case <-time.After(2 * time.Second):
		}

		if err := os.WriteFile(resumePath, []byte("go"), 0o644); err != nil {
			t.Fatal(err)
		}

		var closeRes jsonAsyncResult
		select {
		case closeRes = <-closeCh:
		case <-time.After(10 * time.Second):
			t.Fatalf("G-CODEah FAILED: POST /v1/code/close never answered even after the jailed " +
				"run_check it was waiting on was resumed and allowed to exit.")
		}
		if closeRes.err != nil {
			t.Fatalf("G-CODEah FAILED: POST /v1/code/close: %v", closeRes.err)
		}
		if closeRes.resp.status != 204 {
			t.Fatalf("G-CODEah FAILED: POST /v1/code/close, once the jailed run_check it waited on "+
				"had exited, answered %d, want 204 (body: %s).", closeRes.resp.status, closeRes.resp.body)
		}

		taskRes := <-taskCh
		if taskRes.err != nil {
			t.Fatalf("G-CODEah: POST /v1/code/task: %v", taskRes.err)
		}
		if n := len(eventsNamed(taskRes.events, "result")); n != 0 {
			t.Fatalf("G-CODEah FAILED: a task whose session was closed out from under it still served "+
				"a `result` event (%d of them). Events: %s", n, summarize(taskRes.events))
		}
		if n := len(eventsNamed(taskRes.events, "error")); n != 1 {
			t.Fatalf("G-CODEah FAILED: want exactly one terminal `error` event, got %d. Events: %s",
				n, summarize(taskRes.events))
		}

		time.Sleep(2 * time.Second)
		if leftover := filesUnder(t, mirrorDir); len(leftover) != 0 {
			t.Fatalf("G-CODEah FAILED: close answered 204 but its mirror %q still holds %d file(s) "+
				"two seconds later. Leftover: %v", mirrorDir, len(leftover), leftover)
		}
	})

	t.Run("GCODEah_workspace_switch_cannot_slip_in_between_supersede_check_and_announcement", func(t *testing.T) {
		runDir := filepath.Join(clone, ".run")
		resetAhAnnouncePauseSentinels(t, runDir)
		t.Cleanup(func() { resetAhAnnouncePauseSentinels(t, runDir) })

		folderA := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderA, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folderA, codeADPauseScript), []byte(codeADPauseScriptBody), 0o644); err != nil {
			t.Fatal(err)
		}
		out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, folderA))
		if out.status != 200 {
			t.Fatalf("G-CODEah setup: POST /v1/code/workspace returned %d (body: %s).", out.status, out.body)
		}

		armAhAnnouncePause(t, runDir)
		taskCh := postSSEAsync(base, "/v1/code/task", token, fmt.Sprintf(`{"task":%q}`, codeADTaskCheckMarker))
		waitForAhAnnouncePauseSentinel(t, runDir, codeAhAnnouncePauseBound)

		folderB := t.TempDir()
		sessionToSupersede := currentCodeSession(t, base, token)
		switchCh := postJSONAsync(base, "/v1/code/workspace", token,
			fmt.Sprintf(`{"path":%q,"supersedes":%q}`, folderB, sessionToSupersede))
		select {
		case switchRes := <-switchCh:
			writeAhAnnounceResumeSentinel(t, runDir)
			mirrorDir := codeMirrorDirFor(t, clone, codeADPauseScript)
			_ = os.WriteFile(filepath.Join(mirrorDir, codeADResumeMarker), []byte("go"), 0o644)
			<-taskCh
			t.Fatalf("G-CODEah FAILED (24CODE-P32/P33): POST /v1/code/workspace (a different folder) "+
				"answered (status %d, body %s) in the gap between runTaskCheck's own supersede check "+
				"and its taskCheckRunning announcement — the real jailed run_check had not even "+
				"started yet, and the switch orphaned the session as if nothing were running.",
				switchRes.resp.status, switchRes.resp.body)
		case <-time.After(3 * time.Second):
		}

		writeAhAnnounceResumeSentinel(t, runDir)

		mirrorDir := codeMirrorDirFor(t, clone, codeADPauseScript)
		pausedPath := filepath.Join(mirrorDir, codeADPausedMarker)
		resumePath := filepath.Join(mirrorDir, codeADResumeMarker)
		waitForPauseSentinel(t, pausedPath, codeADCheckPauseBound)
		waitForHeartbeatAdvance(t, mirrorDir, codeADCheckPauseBound)

		select {
		case switchRes := <-switchCh:
			_ = os.WriteFile(resumePath, []byte("go"), 0o644)
			<-taskCh
			t.Fatalf("G-CODEah FAILED: the workspace switch answered (status %d, body %s) while the "+
				"real jailed run_check it should be waiting on is still alive.",
				switchRes.resp.status, switchRes.resp.body)
		case <-time.After(2 * time.Second):
		}

		if err := os.WriteFile(resumePath, []byte("go"), 0o644); err != nil {
			t.Fatal(err)
		}

		var switchRes jsonAsyncResult
		select {
		case switchRes = <-switchCh:
		case <-time.After(10 * time.Second):
			t.Fatalf("G-CODEah FAILED: the workspace switch never answered even after the jailed " +
				"run_check it was waiting on was resumed and allowed to exit.")
		}
		if switchRes.err != nil {
			t.Fatalf("G-CODEah FAILED: POST /v1/code/workspace: %v", switchRes.err)
		}
		if switchRes.resp.status != 200 {
			t.Fatalf("G-CODEah FAILED: the workspace switch, once the jailed run_check it waited on "+
				"had exited, answered %d, want 200 (body: %s).", switchRes.resp.status, switchRes.resp.body)
		}

		taskRes := <-taskCh
		if taskRes.err != nil {
			t.Fatalf("G-CODEah: POST /v1/code/task: %v", taskRes.err)
		}
		if n := len(eventsNamed(taskRes.events, "result")); n != 0 {
			t.Fatalf("G-CODEah FAILED: a task whose session was superseded still served a `result` "+
				"event (%d of them). Events: %s", n, summarize(taskRes.events))
		}

		time.Sleep(2 * time.Second)
		if leftover := filesUnder(t, mirrorDir); len(leftover) != 0 {
			t.Fatalf("G-CODEah FAILED: the SUPERSEDED session's own mirror %q still holds %d file(s) "+
				"two seconds later. Leftover: %v", mirrorDir, len(leftover), leftover)
		}
		_, _ = postJSON2(t, base, "/v1/code/close", token, `{}`)
	})

	// G-CODEai (D-3, 24CODE-P34/P35) — close and workspace join the identity discipline the sibling
	// routes (check/file/apply/revert) already have. The prover (pass twelve) measured that
	// `handleCodeClose` decodes NO body at all and `closeSession`'s teardown unconditionally closes
	// whatever `e.session` currently is, and that `openWorkspace`'s supersede step never asks whether
	// the caller meant to supersede what is actually open — so a close landing after a workspace switch
	// silently tears down the NEW session instead of refusing, and a workspace switch can orphan a
	// session its caller never named. The operator's ruling (`24CODE-P35`) names the fix: close
	// requires `{session}`, refusing (`422`, nothing torn down) a name that is not the currently open
	// session; workspace gains `supersedes` — required (and must match) while a session is open,
	// refused `422` untouched otherwise; absent/empty required when none is open. Both comparisons are
	// made INSIDE the `actMu` span that performs the teardown/supersede, so a caller that waited behind
	// another closer re-reads identity once granted the lock, not before.
	t.Run("GCODEai_a_close_by_identity_succeeds", func(t *testing.T) {
		folderA := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderA, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, folderA))
		if out.status != 200 {
			t.Fatalf("G-CODEai setup: POST /v1/code/workspace returned %d (body: %s).", out.status, out.body)
		}
		sessionA := *getCode(t, base, token).Session

		closeOut := postJSON(t, base, "/v1/code/close", token, fmt.Sprintf(`{"session":%q}`, sessionA))
		if closeOut.status != 204 {
			t.Fatalf("G-CODEai FAILED: close naming the currently open session (%q) answered %d, "+
				"want 204 (body: %s).", sessionA, closeOut.status, closeOut.body)
		}
		if s := getCode(t, base, token).Session; s != nil {
			t.Fatalf("G-CODEai FAILED: GET /v1/code still reports an open session (%q) after a "+
				"correctly-identified close answered 204.", *s)
		}
	})

	t.Run("GCODEai_b_close_refuses_a_stale_session_name", func(t *testing.T) {
		folderA := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderA, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, folderA))
		if out.status != 200 {
			t.Fatalf("G-CODEai setup: POST /v1/code/workspace returned %d (body: %s).", out.status, out.body)
		}
		sessionA := *getCode(t, base, token).Session

		closeOut := postJSON(t, base, "/v1/code/close", token, `{"session":"stale-does-not-exist"}`)
		if closeOut.status != 422 {
			t.Fatalf("G-CODEai FAILED (24CODE-P34/P35): close naming a session that is NOT the one "+
				"open (%q is open; the request named a stale id instead) answered %d, want 422 — "+
				"`handleCodeClose` decodes no body at all today, so any body (or none) tears the real "+
				"session down regardless of what it names. body: %s", sessionA, closeOut.status, closeOut.body)
		}
		if s := getCode(t, base, token).Session; s == nil || *s != sessionA {
			t.Fatalf("G-CODEai FAILED: a close refused for naming the wrong session must leave the "+
				"real one (%q) open; GET /v1/code now reports %v.", sessionA, s)
		}
		fileOut := getJSON(t, base, fmt.Sprintf("/v1/code/file?session=%s&path=a.py&side=mirror", sessionA), token)
		if fileOut.status != 200 {
			t.Fatalf("G-CODEai FAILED: session %q's mirror must still be intact after a refused close; "+
				"GET /v1/code/file returned %d (body: %s).", sessionA, fileOut.status, fileOut.body)
		}
		_, _ = postJSON2(t, base, "/v1/code/close", token, fmt.Sprintf(`{"session":%q}`, sessionA))
	})

	t.Run("GCODEai_workspace_switch_refuses_missing_supersedes_while_open", func(t *testing.T) {
		folderA := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderA, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, folderA))
		if out.status != 200 {
			t.Fatalf("G-CODEai setup: POST /v1/code/workspace returned %d (body: %s).", out.status, out.body)
		}
		sessionA := *getCode(t, base, token).Session

		folderB := t.TempDir()
		switchOut := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, folderB))
		if switchOut.status != 422 {
			t.Fatalf("G-CODEai FAILED (24CODE-P35): a workspace switch sent while session %q is open, "+
				"WITHOUT naming it in `supersedes`, answered %d, want 422 — today's handler never reads "+
				"`supersedes` at all, so it switches unconditionally. body: %s",
				sessionA, switchOut.status, switchOut.body)
		}
		if s := getCode(t, base, token).Session; s == nil || *s != sessionA {
			t.Fatalf("G-CODEai FAILED: a workspace switch refused for not naming the open session in "+
				"`supersedes` must leave it (%q) open; GET /v1/code now reports %v.", sessionA, s)
		}
		_, _ = postJSON2(t, base, "/v1/code/close", token, fmt.Sprintf(`{"session":%q}`, sessionA))
	})

	t.Run("GCODEai_c_workspace_supersedes_then_stale_close_refused", func(t *testing.T) {
		folderA := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderA, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, folderA))
		if out.status != 200 {
			t.Fatalf("G-CODEai setup: POST /v1/code/workspace returned %d (body: %s).", out.status, out.body)
		}
		sessionA := *getCode(t, base, token).Session

		folderB := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderB, "a.py"), originalContent, 0o644); err != nil {
			t.Fatal(err)
		}
		switchOut := postJSON(t, base, "/v1/code/workspace", token,
			fmt.Sprintf(`{"path":%q,"supersedes":%q}`, folderB, sessionA))
		if switchOut.status != 200 {
			t.Fatalf("G-CODEai FAILED: a workspace switch naming the currently open session (%q) in "+
				"`supersedes` answered %d, want 200 (body: %s).", sessionA, switchOut.status, switchOut.body)
		}
		sessionB := *getCode(t, base, token).Session
		if sessionB == sessionA || sessionB == "" {
			t.Fatalf("G-CODEai FAILED: GET /v1/code reports session %q after the switch, want a FRESH "+
				"id distinct from the superseded %q.", sessionB, sessionA)
		}

		closeOut := postJSON(t, base, "/v1/code/close", token, fmt.Sprintf(`{"session":%q}`, sessionA))
		if closeOut.status != 422 {
			t.Fatalf("G-CODEai FAILED (24CODE-P34/P35): close naming the SUPERSEDED session (%q) "+
				"answered %d, want 422 — this is `24CODE-P34`'s own measured loss: `closeSession` must "+
				"refuse by identity, not silently tear down whichever session (%q) is actually open. "+
				"body: %s", sessionA, closeOut.status, sessionB, closeOut.body)
		}
		if s := getCode(t, base, token).Session; s == nil || *s != sessionB {
			t.Fatalf("G-CODEai FAILED: session %q must still be open after a close refused for naming "+
				"the wrong (superseded) session; GET /v1/code now reports %v.", sessionB, s)
		}
		fileOut := getJSON(t, base, fmt.Sprintf("/v1/code/file?session=%s&path=a.py&side=mirror", sessionB), token)
		if fileOut.status != 200 {
			t.Fatalf("G-CODEai FAILED: session %q's mirror must still be intact after the stale close "+
				"was refused; GET /v1/code/file returned %d (body: %s).", sessionB, fileOut.status, fileOut.body)
		}
		_, _ = postJSON2(t, base, "/v1/code/close", token, fmt.Sprintf(`{"session":%q}`, sessionB))
	})

	t.Run("GCODEai_d_workspace_supersedes_refused_with_no_session_open", func(t *testing.T) {
		if s := getCode(t, base, token).Session; s != nil {
			t.Fatalf("GCODEai_d setup: expected no open session, GET /v1/code reports %q.", *s)
		}
		folderX := t.TempDir()
		out := postJSON(t, base, "/v1/code/workspace", token,
			fmt.Sprintf(`{"path":%q,"supersedes":"some-nonexistent-id"}`, folderX))
		if out.status != 422 {
			t.Fatalf("G-CODEai FAILED (24CODE-P35): a workspace registration naming `supersedes` while "+
				"NO session is open answered %d, want 422 (body: %s).", out.status, out.body)
		}
		if s := getCode(t, base, token).Session; s != nil {
			t.Fatalf("G-CODEai FAILED: a refused registration must not open a session; GET /v1/code "+
				"reports %q.", *s)
		}
	})

	// G-CODEai (e) — the concurrent arm, on the SAME real jailed run_check pause lever `G-CODEag`'s own
	// close/workspace-switch subtests use: with a task's own run_check alive and its mirror-writing
	// subprocess proven heartbeating, fire `close {session: A}` and `workspace {path: B, supersedes: A}`
	// CONCURRENTLY — both park on the same `endingDone`/`taskCheckDone` wait G-CODEag hardened. This is
	// `24CODE-P34`'s own probe (2): 37/200 natural and 114/200 under `-race` trials showed the fresh
	// session B silently nilled by close's later-landing teardown instead of session A the wait was
	// actually for. Once each re-reads identity INSIDE the actMu span it is granted, exactly one of the
	// two must succeed and the other must be refused by identity — never both, and the surviving state
	// must be the winner's, never a torn-down B.
	t.Run("GCODEai_e_concurrent_close_and_workspace_race_by_identity", func(t *testing.T) {
		// 24CODE-P39: which of close/workspace reacquires actMu FIRST once the paused jail resumes is a
		// genuine OS/goroutine-scheduling race this black-box test cannot force — measured directly:
		// round 50, round 52 and the operator's own sweep each saw a DIFFERENT winner across separate
		// `go test` process invocations with NO code change between them (gates/code/CONTRACT.md rounds
		// 20-21, `ops/conductor/SWEEP-CODE-20261014-0700.md`). Pinning dispatch order or adding a sleep
		// would only dress up a coin flip as a guarantee — the same failure mode this finding exists to
		// stop. Instead this loops the WHOLE scenario, fresh each time (new folders, new session, new
		// task/pause), until closeSession is OBSERVED to win that reacquisition at least once — the one
		// interleaving the identity-before-actMu mutant needs in order to be caught (see that mutant's
		// own file for why the other ordering is unobservable by construction). EVERY attempt, win or
		// lose, is run through the full correctness assertions below — a switch-win attempt is not
		// discarded unchecked, it is still a real correctness measurement, just not the one this gate
		// needs to see at least once.
		const maxRaceAttempts = 15
		closeWinObserved := false
		for attempt := 1; attempt <= maxRaceAttempts && !closeWinObserved; attempt++ {
			t.Logf("GCODEai_e: race attempt %d/%d", attempt, maxRaceAttempts)

			folderA := t.TempDir()
			if err := os.WriteFile(filepath.Join(folderA, "a.py"), originalContent, 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(folderA, codeADPauseScript), []byte(codeADPauseScriptBody), 0o644); err != nil {
				t.Fatal(err)
			}
			out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, folderA))
			if out.status != 200 {
				t.Fatalf("G-CODEai setup (attempt %d): POST /v1/code/workspace returned %d (body: %s).",
					attempt, out.status, out.body)
			}
			sessionA := *getCode(t, base, token).Session

			taskCh := postSSEAsync(base, "/v1/code/task", token, fmt.Sprintf(`{"task":%q}`, codeADTaskCheckMarker))

			mirrorDir := codeMirrorDirFor(t, clone, codeADPauseScript)
			pausedPath := filepath.Join(mirrorDir, codeADPausedMarker)
			resumePath := filepath.Join(mirrorDir, codeADResumeMarker)
			waitForPauseSentinel(t, pausedPath, codeADCheckPauseBound)
			waitForHeartbeatAdvance(t, mirrorDir, codeADCheckPauseBound)

			folderB := t.TempDir()
			// D-C4 (ops/conductor/DECISIONS-LOG.md): the switch-wins branch below reads session B's mirror
			// for a.py (the same file folderA already carries) — without this write, folderB never has one,
			// so that branch's own GET fails on a missing file, not on what the branch is actually testing.
			if err := os.WriteFile(filepath.Join(folderB, "a.py"), originalContent, 0o644); err != nil {
				t.Fatal(err)
			}
			closeCh := postJSONAsync(base, "/v1/code/close", token, fmt.Sprintf(`{"session":%q}`, sessionA))
			switchCh := postJSONAsync(base, "/v1/code/workspace", token,
				fmt.Sprintf(`{"path":%q,"supersedes":%q}`, folderB, sessionA))

			select {
			case <-closeCh:
				t.Fatalf("G-CODEai FAILED (attempt %d): close answered while the task's own run_check "+
					"still had a real, live subprocess writing the mirror — it must wait for the jail "+
					"(G-CODEag), as it did before this amendment.", attempt)
			case <-switchCh:
				t.Fatalf("G-CODEai FAILED (attempt %d): the workspace switch answered while the task's "+
					"own run_check still had a real, live subprocess writing the mirror — it must wait "+
					"for the jail (G-CODEag), as it did before this amendment.", attempt)
			case <-time.After(3 * time.Second):
			}
			waitForHeartbeatAdvance(t, mirrorDir, 2*time.Second)

			if err := os.WriteFile(resumePath, []byte("go"), 0o644); err != nil {
				t.Fatal(err)
			}

			var closeRes, switchRes jsonAsyncResult
			for i := 0; i < 2; i++ {
				select {
				case closeRes = <-closeCh:
				case switchRes = <-switchCh:
				case <-time.After(10 * time.Second):
					t.Fatalf("G-CODEai FAILED (attempt %d): close and/or the workspace switch never "+
						"answered even after the jailed run_check they were waiting on was resumed and "+
						"allowed to exit.", attempt)
				}
			}
			if closeRes.err != nil {
				t.Fatalf("G-CODEai FAILED (attempt %d): POST /v1/code/close: %v", attempt, closeRes.err)
			}
			if switchRes.err != nil {
				t.Fatalf("G-CODEai FAILED (attempt %d): POST /v1/code/workspace: %v", attempt, switchRes.err)
			}

			closeSucceeded := closeRes.resp.status == 204
			switchSucceeded := switchRes.resp.status == 200
			if closeSucceeded && switchSucceeded {
				t.Fatalf("G-CODEai FAILED (24CODE-P34, attempt %d): both the stale close (status %d, body "+
					"%s) and the workspace switch (status %d, body %s) answered success — exactly one "+
					"must win by identity; this is the exact silent loss the prover measured (openWorkspace "+
					"reports success, then close's later-landing teardown nils it anyway).",
					attempt, closeRes.resp.status, closeRes.resp.body, switchRes.resp.status, switchRes.resp.body)
			}
			if !closeSucceeded && !switchSucceeded {
				t.Fatalf("G-CODEai FAILED (attempt %d): NEITHER close (status %d, body %s) nor the "+
					"workspace switch (status %d, body %s) succeeded — exactly one of the two concurrent, "+
					"correctly-identified requests must win.",
					attempt, closeRes.resp.status, closeRes.resp.body, switchRes.resp.status, switchRes.resp.body)
			}

			taskRes := <-taskCh
			if taskRes.err != nil {
				t.Fatalf("G-CODEai (attempt %d): POST /v1/code/task: %v", attempt, taskRes.err)
			}
			if n := len(eventsNamed(taskRes.events, "result")); n != 0 {
				t.Fatalf("G-CODEai FAILED (attempt %d): a task whose session was ended/superseded out "+
					"from under it still served a `result` event (%d of them). Events: %s",
					attempt, n, summarize(taskRes.events))
			}

			if closeSucceeded {
				if closeRes.resp.status != 204 {
					t.Fatalf("G-CODEai FAILED (attempt %d): the winning close answered %d, want 204 (body: %s).",
						attempt, closeRes.resp.status, closeRes.resp.body)
				}
				if switchRes.resp.status != 422 {
					t.Fatalf("G-CODEai FAILED (attempt %d): close won the race, so the workspace switch "+
						"naming the now-gone session %q must be refused 422; got %d (body: %s).",
						attempt, sessionA, switchRes.resp.status, switchRes.resp.body)
				}
				if s := getCode(t, base, token).Session; s != nil {
					t.Fatalf("G-CODEai FAILED (attempt %d): close won the race; GET /v1/code must report "+
						"no open session, got %q.", attempt, *s)
				}
			} else {
				if switchRes.resp.status != 200 {
					t.Fatalf("G-CODEai FAILED (attempt %d): the winning workspace switch answered %d, "+
						"want 200 (body: %s).", attempt, switchRes.resp.status, switchRes.resp.body)
				}
				if closeRes.resp.status != 422 {
					t.Fatalf("G-CODEai FAILED (24CODE-P34, attempt %d): the workspace switch won the race "+
						"and opened a NEW session, so the stale close naming the superseded session %q "+
						"must be refused 422 — NEVER tear down the new session; got %d (body: %s).",
						attempt, sessionA, closeRes.resp.status, closeRes.resp.body)
				}
				sessionB := getCode(t, base, token).Session
				if sessionB == nil || *sessionB == sessionA {
					t.Fatalf("G-CODEai FAILED (attempt %d): the workspace switch won the race; GET "+
						"/v1/code must report a FRESH open session distinct from %q, got %v.",
						attempt, sessionA, sessionB)
				}
				fileOut := getJSON(t, base,
					fmt.Sprintf("/v1/code/file?session=%s&path=a.py&side=mirror", *sessionB), token)
				if fileOut.status != 200 {
					t.Fatalf("G-CODEai FAILED (24CODE-P34, attempt %d): the workspace switch won the "+
						"race, but its own mirror is gone — the stale close must never have torn it down. "+
						"GET /v1/code/file returned %d (body: %s).", attempt, fileOut.status, fileOut.body)
				}
			}

			time.Sleep(2 * time.Second)
			if leftover := filesUnder(t, mirrorDir); len(leftover) != 0 {
				t.Fatalf("G-CODEai FAILED (attempt %d): session A's own mirror %q still holds %d file(s) "+
					"two seconds after it was ended or superseded. Leftover: %v",
					attempt, mirrorDir, len(leftover), leftover)
			}
			if s := getCode(t, base, token).Session; s != nil {
				_, _ = postJSON2(t, base, "/v1/code/close", token, fmt.Sprintf(`{"session":%q}`, *s))
			}

			if closeSucceeded {
				closeWinObserved = true
			}
		}
		if !closeWinObserved {
			t.Fatalf("G-CODEai FAILED (24CODE-P39): closeSession never won the actMu reacquisition race "+
				"in %d attempts — the interleaving the identity-before-actMu arm needs to be caught was "+
				"never observed. Every attempt still passed the exactly-one-wins correctness contract "+
				"above; this is a coverage gap in THIS run, not a correctness failure.", maxRaceAttempts)
		}
	})

	t.Cleanup(func() { _, _ = postJSON2(t, base, "/v1/code/close", token, `{}`) })
}

// setupCodeChangeSet registers workspaceRoot as a fresh session and drives the ordinary fixture task
// (edit a.py + run_check), returning the session id and the resulting change-set id WITHOUT applying
// it — the common first half applyOneEditAndGetApplyID also builds, factored out separately (not
// reused by it) so G-CODEv can fire its own `/v1/code/apply` call ASYNCHRONOUSLY, through D-4's
// read-pause lever, rather than synchronously as that helper's embedded apply call does.
func setupCodeChangeSet(t *testing.T, base, token, workspaceRoot string) (sessionID, changeSetID string) {
	t.Helper()
	out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, workspaceRoot))
	if out.status != 200 {
		t.Fatalf("G-CODEv setup: POST /v1/code/workspace returned %d (body: %s).", out.status, out.body)
	}
	sessionID = *getCode(t, base, token).Session
	events := postSSE(t, base, "/v1/code/task", token, `{"task":"gate code probe"}`)
	result := codeResultOf(t, events)
	if result.Changes == nil {
		t.Fatal("G-CODEv setup: the fixture task produced no change_set to apply.")
	}
	return sessionID, result.Changes.ID
}

// applyOneEditAndGetApplyID registers workspaceRoot as a fresh session, drives the ordinary fixture
// task (edit a.py + run_check), applies the resulting change-set, and returns the apply_id plus the
// bytes actually written to disk — the shared setup G-CODEt's control and race scenarios both need.
func applyOneEditAndGetApplyID(t *testing.T, base, token, workspaceRoot string) (applyID string, appliedBytes []byte) {
	t.Helper()
	out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, workspaceRoot))
	if out.status != 200 {
		t.Fatalf("G-CODEt setup: POST /v1/code/workspace returned %d (body: %s).", out.status, out.body)
	}
	sessionID := *getCode(t, base, token).Session
	events := postSSE(t, base, "/v1/code/task", token, `{"task":"gate code probe"}`)
	result := codeResultOf(t, events)
	if result.Changes == nil {
		t.Fatal("G-CODEt setup: the fixture task produced no change_set to apply.")
	}
	applyBody := fmt.Sprintf(`{"session":%q,"change_set":%q,"files":["a.py"]}`, sessionID, result.Changes.ID)
	applyOut := postJSON(t, base, "/v1/code/apply", token, applyBody)
	if applyOut.status != 200 {
		t.Fatalf("G-CODEt setup: POST /v1/code/apply returned %d (body: %s).", applyOut.status, applyOut.body)
	}
	var applyResp wireApplyResult
	if err := json.Unmarshal([]byte(applyOut.body), &applyResp); err != nil || applyResp.ApplyID == "" {
		t.Fatalf("G-CODEt setup: apply did not mint a usable apply_id (body: %s).", applyOut.body)
	}
	data, err := os.ReadFile(filepath.Join(workspaceRoot, "a.py"))
	if err != nil {
		t.Fatal(err)
	}
	return applyResp.ApplyID, data
}

// --- wire shapes (docs/07 "Code (L3.9/L5.8)" — the Code envelope) ------------------------------------

type wireCodeResult struct {
	Kind     string             `json:"kind"`
	Class    string             `json:"class"`
	Session  string             `json:"session"`
	Body     string             `json:"body"`
	Refs     []wireRef          `json:"refs"`
	Changes  *wireChangeSet     `json:"change_set"`
	Checks   []wireCheckSummary `json:"checks"`
	Finished bool               `json:"finished"`
	Reason   string             `json:"reason"`
}

// wireRecordedCodeResult decodes a `code`-kind RECORD row's body for G-CODEx (C9's full list,
// 24CODE-P16 ruling 3) — the two fields C9 names that no gate before this amendment checks: `task`
// (the operator's own request text, never served back on the SSE wire today, so wireCodeResult above
// has no field for it) and `tool_calls[]` (name, target path, argument digest, outcome for EVERY
// completed tool call — a superset of what refs[]/checks[] already cover for `read`/`run_check`).
type wireRecordedCodeResult struct {
	Task      string         `json:"task"`
	ToolCalls []wireToolCall `json:"tool_calls"`
}

type wireToolCall struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Digest  string `json:"digest"`
	Outcome string `json:"outcome"`
}

// hasToolCall reports whether calls names one EXACT match — name, path, digest and outcome all
// equal — never a partial match on fewer fields, the same discipline hasRecordedFile applies to
// apply/revert's own file rows (G-CODEw).
func hasToolCall(calls []wireToolCall, name, path, digest, outcome string) bool {
	for _, c := range calls {
		if c.Name == name && c.Path == path && c.Digest == digest && c.Outcome == outcome {
			return true
		}
	}
	return false
}

// wireRef/wireCheckSummary — decoded independently of codeagent.Ref/CheckSummary on purpose (this
// gate asserts the WIRE shape, docs/07's `refs`/`checks`, not the package's internal type; G-CODEu,
// Amendment round 8).
type wireRef struct {
	Path      string `json:"path"`
	LineStart int    `json:"line_start"`
	LineEnd   int    `json:"line_end"`
	Digest    string `json:"digest"`
}

type wireCheckSummary struct {
	CheckID string `json:"check_id"`
	Outcome string `json:"outcome"`
	Class   string `json:"class"`
	Body    string `json:"body"`
}

// wireChangeSet/wireChangeFile — the change_set projection (docs/07), decoded independently of
// codeagent.ChangeSetView/ChangeFile on purpose (this gate asserts the WIRE shape, not the package's
// internal type). Added alongside GCODEg's amendment (REVIEW-CODE-r6.md): the one field a canned
// event cannot fake without the real edit handler's ChangeSet.Note ever firing.
type wireChangeSet struct {
	ID    string           `json:"id"`
	Files []wireChangeFile `json:"files"`
}

type wireChangeFile struct {
	Path string `json:"path"`
	Op   string `json:"op"`
}

// wireRecordRow reads a /v1/transparency row. Body is `[]byte` on purpose, NOT `json.RawMessage`:
// envelope.Envelope.Body is typed []byte in production (api/envelope/envelope.go), so the standard
// library base64-encodes it when marshaling — the wire value is a quoted base64 STRING, not a raw
// JSON sub-document. json.RawMessage would capture that string literally (quotes and all), so
// GCODEc's strings.Contains(string(r.Body), finalMarker) could never match against ANY correct
// implementation, COMPUTE's identically-shaped envelopes included. []byte makes encoding/json do
// the same base64 DECODE production already relies on implicitly, landing r.Body on the actual
// JSON bytes NewEnvelope marshaled (Result, whose own "body" key carries the plain marker text) —
// the representation the property (served ⇒ recorded, C9) is actually about. Found and named,
// not fixed, by REPORT-CODE-b2.md (builder); fixed here (reviewer-owned gate, not yet accepted,
// REVIEW-CODE-r4.md) rather than touching shared production wire code that COMPUTE depends on too.
type wireRecordRow struct {
	Kind string `json:"kind"`
	Body []byte `json:"body"`
}

// wireApplyRecordBody is an apply/revert record row's body (docs/07, amended by the commit carrying
// `24CODE-P16`, `H-code-g`): `kind:"computation"`, `class:"computed"`, decoded independently of any
// product type on purpose (this gate asserts the WIRE shape named in docs/, same discipline
// wireChangeSet/wireRecordRow already apply). `Act` disambiguates this row from a `/v1/code/check`
// row, which also carries `kind:"computation"`/`class:"computed"` but no `act` field at all.
type wireApplyRecordBody struct {
	Act       string                `json:"act"`
	Session   string                `json:"session"`
	ApplyID   string                `json:"apply_id"`
	ChangeSet string                `json:"change_set"`
	Files     []wireApplyRecordFile `json:"files"`
	Refused   []wireApplyRefusal    `json:"refused"`
}

type wireApplyRecordFile struct {
	Path         string  `json:"path"`
	BeforeDigest *string `json:"before_digest"`
	AfterDigest  *string `json:"after_digest"`
}

// --- wire shapes for the five routes (Amendment 2026-10-12, gates/code/CONTRACT.md) -------------------

// wireCodeStatus is GET /v1/code's response. Session is *string, not string, because docs/07 names it
// "null or the open session id" (D-3) — decoding a JSON null into a plain string would itself fail,
// which would make a correct "no session" response read as a decode error rather than the intended
// zero value.
type wireCodeStatus struct {
	Serving   bool                   `json:"serving"`
	Model     string                 `json:"model"`
	Workspace *wireCodeWorkspaceView `json:"workspace"`
	Session   *string                `json:"session"`
}

type wireCodeWorkspaceView struct {
	Root   string   `json:"root"`
	Files  []string `json:"files"`
	Checks []string `json:"checks"`
}

// wireCheckResult is POST /v1/code/check's response — a computed envelope (docs/07), independent of
// the Code envelope's own kind/class.
type wireCheckResult struct {
	Kind    string `json:"kind"`
	Class   string `json:"class"`
	CheckID string `json:"check_id"`
	Outcome string `json:"outcome"`
	Body    string `json:"body"`
}

// wireCodeFile is GET /v1/code/file's response — the file pane (docs/07).
type wireCodeFile struct {
	Path   string   `json:"path"`
	Side   string   `json:"side"`
	Digest string   `json:"digest"`
	From   int      `json:"from"`
	Lines  []string `json:"lines"`
}

// wireApplyResult is POST /v1/code/apply's AND POST /v1/code/revert's response — docs/07: "the same
// shape as apply." Applied is a plain path list; Refused is {path,reason} — matching
// codeagent.ApplyRecord/ApplyRefusal verbatim (gates/L3.9 C6, frozen), which the HTTP layer's job is
// to carry onto the wire unchanged (CONTRACT.md Amendment 2026-10-12).
type wireApplyResult struct {
	ApplyID string             `json:"apply_id"`
	Applied []string           `json:"applied"`
	Refused []wireApplyRefusal `json:"refused"`
}

type wireApplyRefusal struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

// wireWorkspaceRefusal is POST /v1/code/workspace's 422 body (docs/07, amended for 24CODE-P10a):
// {error, refusal}, refusal a closed code — appliance-path · not-a-directory · over-cap — distinct
// from wireApplyRefusal's {path, reason} (apply/revert's refusal is per-FILE; workspace's is for the
// one path the whole call named). The SAME {error, refusal} shape is also POST /v1/code/task's,
// /v1/code/apply's and /v1/code/revert's 409 body while a task is in flight (docs/07, 24CODE-P22,
// G-CODEz) — refusal "task-running" — so this type is reused rather than duplicated for that case.
type wireWorkspaceRefusal struct {
	Error   string `json:"error"`
	Refusal string `json:"refusal"`
}

// getCode reads GET /v1/code (status-first, same idiom as the POST helpers: a non-200 fails with the
// route/status named, rather than surfacing an opaque JSON-decode error over a 404's HTML/text body).
func getCode(t *testing.T, base, token string) wireCodeStatus {
	t.Helper()
	r := getJSON(t, base, "/v1/code", token)
	if r.status != 200 {
		t.Fatalf("GET /v1/code returned %d, want 200 (body: %s).\n"+
			"(Until the status route exists this is correctly RED.)", r.status, r.body)
	}
	var out wireCodeStatus
	if err := json.Unmarshal([]byte(r.body), &out); err != nil {
		t.Fatalf("GET /v1/code: response is not valid JSON: %v\nbody: %s", err, r.body)
	}
	return out
}

// currentCodeSession returns the currently open session id, or "" if none is open — queried live
// (D-C4, DECISIONS-LOG.md) rather than tracked by the caller, so a workspace switch sent from a point
// in this file that does not already hold the session id in a named variable can still correctly name
// it in `supersedes`, the shape every real client sends while a session is open.
func currentCodeSession(t *testing.T, base, token string) string {
	t.Helper()
	code := getCode(t, base, token)
	if code.Session == nil {
		return ""
	}
	return *code.Session
}

func codeResultOf(t *testing.T, events []sseEvent) wireCodeResult {
	t.Helper()
	results := eventsNamed(events, "result")
	if len(results) != 1 {
		t.Fatalf("expected exactly 1 terminal `result` event, got %d. Events: %s", len(results), summarize(events))
	}
	var r wireCodeResult
	if err := json.Unmarshal([]byte(results[0].data), &r); err != nil {
		t.Fatalf("the terminal Code envelope is not valid JSON: %v\ndata: %s", err, results[0].data)
	}
	return r
}

// --- SSE + boot + HTTP harness (self-contained; mirrors gates/compute's proven real-binary idiom) ----

type sseEvent struct {
	name string
	data string
}

type jsonResp struct {
	status int
	body   string
}

func postJSON(t *testing.T, base, path, token, body string) jsonResp {
	t.Helper()
	r, err := postJSON2(t, base, path, token, body)
	if err != nil {
		t.Fatalf("code: POST %s: %v", path, err)
	}
	return r
}

func postJSON2(t *testing.T, base, path, token, body string) (jsonResp, error) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+path, strings.NewReader(body))
	if err != nil {
		return jsonResp{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req) //nolint:gosec // loopback address from .run/address
	if err != nil {
		return jsonResp{}, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return jsonResp{status: resp.StatusCode, body: string(b)}, nil
}

func getJSON(t *testing.T, base, path, token string) jsonResp {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(base, "/")+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req) //nolint:gosec // loopback address from .run/address
	if err != nil {
		t.Fatalf("code: GET %s: %v", path, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return jsonResp{status: resp.StatusCode, body: string(b)}
}

func getStatus(t *testing.T, base, token string) map[string]string {
	t.Helper()
	r := getJSON(t, base, "/v1/status", token)
	out := map[string]string{}
	_ = json.Unmarshal([]byte(r.body), &out)
	return out
}

func getTransparency(t *testing.T, base, token string) []wireRecordRow {
	t.Helper()
	r := getJSON(t, base, "/v1/transparency", token)
	var rows []wireRecordRow
	_ = json.Unmarshal([]byte(r.body), &rows)
	return rows
}

// findApplyRecordRow scans /v1/transparency for a computation row whose body decodes to
// wireApplyRecordBody with the given act ("apply" or "revert") and apply_id (G-CODEw, H-code-g). A
// row that doesn't decode as this shape (e.g. a /v1/code/check row, also kind:"computation" but with
// no `act` field) is skipped rather than erroring — distinguishing shapes is this helper's whole job.
func findApplyRecordRow(t *testing.T, base, token, act, applyID string) (wireApplyRecordBody, bool) {
	t.Helper()
	for _, r := range getTransparency(t, base, token) {
		if r.Kind != "computation" {
			continue
		}
		var body wireApplyRecordBody
		if err := json.Unmarshal(r.Body, &body); err != nil {
			continue
		}
		if body.Act == act && body.ApplyID == applyID {
			return body, true
		}
	}
	return wireApplyRecordBody{}, false
}

// hasRecordedFile reports whether files names path with EXACTLY the given before/after digests
// (G-CODEw) — both nil-safe, since docs/07 allows either side to be null when the file does not
// exist on that side of the act.
func hasRecordedFile(files []wireApplyRecordFile, path string, wantBefore, wantAfter *string) bool {
	for _, f := range files {
		if f.Path != path {
			continue
		}
		return digestPtrEqual(f.BeforeDigest, wantBefore) && digestPtrEqual(f.AfterDigest, wantAfter)
	}
	return false
}

func digestPtrEqual(got, want *string) bool {
	if got == nil || want == nil {
		return got == want
	}
	return *got == *want
}

func postSSE(t *testing.T, base, path, token, body string) []sseEvent {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("code: building POST %s: %v", path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: streamBudget}
	resp, err := client.Do(req) //nolint:gosec // loopback address from .run/address
	if err != nil {
		t.Fatalf("code: POST %s did not stream a response within %s: %v\n"+
			"(Until the streaming code handler exists this is correctly RED.)", path, streamBudget, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return parseSSE(string(raw))
}

// --- G-CODEp (24CODE-P11) helpers: a backgrounded task stream, and the two-sentinel pause --------------

const (
	// codePauseMarker is the exact `task` text CONTRACT.md names: on this text alone (checked against
	// transcript[0].Content, the only turn where it can appear), the fixture's scripted model pauses
	// instead of running the ordinary 3-turn script. Any other task text is unaffected.
	codePauseMarker = "CODE_GATE_PAUSE"
	// codePauseBound is CONTRACT.md's own "bounded, ten seconds, failing its turn on expiry" — the
	// fixture's own wait, and the ceiling this harness waits for the FIRST sentinel to appear.
	codePauseBound = 10 * time.Second
)

// codeGatePausedSentinel / codeGateResumeSentinel are the two sentinel files CONTRACT.md names: the
// fixture writes the first under the run dir when its paused turn begins; this harness writes the
// second to release it. clone/.run is the run dir (readRunFile's own derivation, scripts/run.sh's
// `--run-dir "${root}/.run"`).
func codeGatePausedSentinel(clone string) string {
	return filepath.Join(clone, ".run", "code-gate-paused")
}
func codeGateResumeSentinel(clone string) string {
	return filepath.Join(clone, ".run", "code-gate-resume")
}

// resetPauseSentinels clears any sentinel left by an earlier subtest (or an earlier failed run of
// this one) before starting a new paused task, so a stale file cannot produce a false-positive
// immediate pass/resume.
func resetPauseSentinels(t *testing.T, clone string) {
	t.Helper()
	_ = os.Remove(codeGatePausedSentinel(clone))
	_ = os.Remove(codeGateResumeSentinel(clone))
}

// waitForPauseSentinel polls for the fixture's first sentinel, bounded, and fails the SUBTEST (not
// the whole TestCode) on expiry — a pre-fix fixture never writes it at all, which is the correct
// starting RED (gates/README.md), not a hang.
func waitForPauseSentinel(t *testing.T, path string, bound time.Duration) {
	t.Helper()
	deadline := time.Now().Add(bound)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("G-CODEp FAILED: sentinel %q never appeared within %s — the fixture's paused turn never "+
		"began (or the fixture does not pause on %q at all).\n(Until code_gate.go's scripted model gains "+
		"the pause, this is correctly RED.)", path, bound, codePauseMarker)
}

func writePauseResumeSentinel(t *testing.T, clone string) {
	t.Helper()
	if err := os.WriteFile(codeGateResumeSentinel(clone), []byte("go"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// --- G-CODEt (24CODE-P14, D-4) helpers: the read-pause lever ------------------------------------------
//
// A DIFFERENT mechanism from G-CODEp's above, by D-4's own design: G-CODEp pauses the MODEL's turn;
// this pauses a specific `readWorkspaceFile` call inside `apply`/`revert` themselves, and only while
// the arm sentinel is present — a real build (and every other subtest in this file) never arms it, so
// never pauses. Three sentinels, not two: ARM (this harness sets it before the one call it wants to
// catch), PAUSED (the wrapper's own signal that it is waiting), RESUME (this harness's release).

const (
	codeReadArmSentinel    = "code-gate-read-arm"
	codeReadPausedSentinel = "code-gate-read-paused"
	codeReadResumeSentinel = "code-gate-read-resume"
	codeReadPauseBound     = 10 * time.Second
)

func codeGateReadArmPath(clone string) string {
	return filepath.Join(clone, ".run", codeReadArmSentinel)
}
func codeGateReadPausedPath(clone string) string {
	return filepath.Join(clone, ".run", codeReadPausedSentinel)
}
func codeGateReadResumePath(clone string) string {
	return filepath.Join(clone, ".run", codeReadResumeSentinel)
}

// resetReadPauseSentinels clears all three sentinels — called before arming (so a stale PAUSED/RESUME
// left by an earlier subtest cannot produce a false-positive) and on t.Cleanup (so the arm sentinel
// never outlives this subtest and perturbs an unrelated later read).
func resetReadPauseSentinels(t *testing.T, clone string) {
	t.Helper()
	_ = os.Remove(codeGateReadArmPath(clone))
	_ = os.Remove(codeGateReadPausedPath(clone))
	_ = os.Remove(codeGateReadResumePath(clone))
}

func armReadPause(t *testing.T, clone string) {
	t.Helper()
	if err := os.WriteFile(codeGateReadArmPath(clone), []byte("arm"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// waitForReadPauseSentinel polls for the wrapper's own PAUSED sentinel, bounded, and fails the
// SUBTEST (not the whole TestCode) on expiry — a pre-fix build has no `readWorkspaceFile` wrapper at
// all, so this never appears, which is the correct starting RED (gates/README.md), not a hang.
func waitForReadPauseSentinel(t *testing.T, clone string, bound time.Duration) {
	t.Helper()
	deadline := time.Now().Add(bound)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(codeGateReadPausedPath(clone)); err == nil {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("G-CODEt FAILED: sentinel %q never appeared within %s — the read-pause lever D-4 names "+
		"never paused (or does not exist yet).\n(Until code_gate.go gains readWorkspaceFile's gate-build "+
		"wrapper, this is correctly RED.)", codeGateReadPausedPath(clone), bound)
}

func writeReadResumeSentinel(t *testing.T, clone string) {
	t.Helper()
	if err := os.WriteFile(codeGateReadResumePath(clone), []byte("go"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// --- 24CODE-P17 (D-9) helpers: the record lever ---------------------------------------------------------
//
// A THIRD mechanism, the same family as G-CODEp's model-turn pause and D-4's read-pause: this one
// wraps the recordFunc apply/revert/streamTask call into the record — the one place C9's "recorded
// before served" property and H-code-b/H-code-k/H-code-l's fault-injection/lock-span holes all meet.
// Two independent arming sentinels, PAUSE xor FAIL (a real build arms neither): ARM-PAUSE pauses the
// record call in place (PAUSED/RESUME, the same two-sentinel shape D-4 uses); ARM-FAIL makes the record
// call return an error immediately, appending nothing.

const (
	codeRecordArmPauseSentinel = "code-gate-record-arm-pause"
	codeRecordPausedSentinel   = "code-gate-record-paused"
	codeRecordResumeSentinel   = "code-gate-record-resume"
	codeRecordArmFailSentinel  = "code-gate-record-arm-fail"
	codeRecordPauseBound       = 10 * time.Second
)

func codeGateRecordArmPausePath(clone string) string {
	return filepath.Join(clone, ".run", codeRecordArmPauseSentinel)
}
func codeGateRecordPausedPath(clone string) string {
	return filepath.Join(clone, ".run", codeRecordPausedSentinel)
}
func codeGateRecordResumePath(clone string) string {
	return filepath.Join(clone, ".run", codeRecordResumeSentinel)
}
func codeGateRecordArmFailPath(clone string) string {
	return filepath.Join(clone, ".run", codeRecordArmFailSentinel)
}

// resetRecordLeverSentinels clears all four sentinels — called before arming either mode (so a stale
// PAUSED/RESUME/FAIL left by an earlier subtest cannot produce a false positive) and on t.Cleanup (so
// neither arm sentinel outlives its own subtest and perturbs a later one's record call).
func resetRecordLeverSentinels(t *testing.T, clone string) {
	t.Helper()
	_ = os.Remove(codeGateRecordArmPausePath(clone))
	_ = os.Remove(codeGateRecordPausedPath(clone))
	_ = os.Remove(codeGateRecordResumePath(clone))
	_ = os.Remove(codeGateRecordArmFailPath(clone))
}

func armRecordPause(t *testing.T, clone string) {
	t.Helper()
	if err := os.WriteFile(codeGateRecordArmPausePath(clone), []byte("arm"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func armRecordFail(t *testing.T, clone string) {
	t.Helper()
	if err := os.WriteFile(codeGateRecordArmFailPath(clone), []byte("arm"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// waitForRecordPauseSentinel polls for the record wrapper's own PAUSED sentinel, bounded, and fails the
// SUBTEST (not the whole TestCode) on expiry — a pre-fix build has no record wrapper at all, so this
// never appears, which is the correct starting RED (gates/README.md), not a hang.
func waitForRecordPauseSentinel(t *testing.T, clone string, bound time.Duration) {
	t.Helper()
	deadline := time.Now().Add(bound)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(codeGateRecordPausedPath(clone)); err == nil {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("D-9 FAILED: sentinel %q never appeared within %s — the record lever D-9 names never "+
		"paused (or does not exist yet).\n(Until code_gate.go gains the record wrapper, this is "+
		"correctly RED.)", codeGateRecordPausedPath(clone), bound)
}

func writeRecordResumeSentinel(t *testing.T, clone string) {
	t.Helper()
	if err := os.WriteFile(codeGateRecordResumePath(clone), []byte("go"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// --- G-CODEad (24CODE-P24, D-10) helpers: a real sandboxed check, paused by its own script --------------
//
// A DIFFERENT shape from every other lever in this file: no `//go:build gate` wrapper, no gate-only
// sentinel under the run dir. The fixture script runs INSIDE the real Seatbelt jail (the same jail
// gates/L3.9's own G-L39-C7d already proves a check may write anywhere in), writes its own PAUSED
// marker into the mirror it is confined to, then polls for its own RESUME marker — ordinary file I/O a
// correct implementation can neither fake nor avoid, because it is the real `codeagent.RunCheck`
// running the real script, not a test double standing in for it.

const (
	codeADPauseScript     = "ad_pause_check.py"
	codeADPausedMarker    = "ad-check-paused"
	codeADResumeMarker    = "ad-check-resume"
	codeADCheckPauseBound = 10 * time.Second
)

// codeADHeartbeatMarker is 24CODE-P28/G-CODEag's own addition to this SAME shared fixture script: a
// file rewritten roughly every 200ms for as long as the script sits in its wait loop — ordinary file
// I/O a correct implementation can neither fake nor avoid, same as the PAUSED marker above, but
// repeated rather than one-shot, so a harness can observe the real subprocess is STILL ALIVE (and the
// mirror it is writing into still intact) at any instant during a multi-second wait — not merely that
// an HTTP call took a while, which a fixed sleep could fake just as easily.
const codeADHeartbeatMarker = "ad-check-heartbeat"

// codeADPauseScriptBody writes its own PAUSED marker immediately, then polls for RESUME for up to 8s —
// comfortably inside codeLimits.Wall's 10s sandbox kill (cmd/scd/code.go), so a harness round-trip that
// takes a couple of seconds still lets the check end `outcome:"passed"` rather than `"limit"`. Plain
// relative paths: RunCheck's own cmd.Dir is the mirror root (corpusDir==scratchDir==mirror.Root()).
const codeADPauseScriptBody = `import os, time
open("` + codeADPausedMarker + `", "w").close()
deadline = time.time() + 8.0
last_heartbeat = 0.0
while not os.path.exists("` + codeADResumeMarker + `") and time.time() < deadline:
    now = time.time()
    if now - last_heartbeat >= 0.2:
        with open("` + codeADHeartbeatMarker + `", "w") as f:
            f.write(str(now))
        last_heartbeat = now
    time.sleep(0.05)
`

// waitForHeartbeatAdvance confirms the heartbeat file is CURRENTLY being rewritten — proof the real
// subprocess ad_pause_check.py started is still alive and the mirror directory it lives in has not
// been removed out from under it, at this instant, not merely at some point in the past.
func waitForHeartbeatAdvance(t *testing.T, mirrorDir string, bound time.Duration) {
	t.Helper()
	path := filepath.Join(mirrorDir, codeADHeartbeatMarker)
	var first time.Time
	deadline := time.Now().Add(bound)
	for time.Now().Before(deadline) {
		if fi, err := os.Stat(path); err == nil {
			first = fi.ModTime()
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if first.IsZero() {
		t.Fatalf("G-CODEag FAILED: heartbeat file %q never appeared within %s — the real subprocess "+
			"never reached its wait loop (or the mirror is already gone).", path, bound)
	}
	time.Sleep(300 * time.Millisecond)
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatalf("G-CODEag FAILED: heartbeat file %q vanished — the mirror was removed while the real "+
			"subprocess should still have been alive and writing into it: %v", path, err)
	}
	if !fi.ModTime().After(first) {
		t.Fatalf("G-CODEag FAILED: heartbeat file %q did not advance over 300ms — the real subprocess "+
			"appears to have stopped running while the caller should still be waiting on it.", path)
	}
}

// codeADTaskCheckMarker and codeADTaskDoubleCheckMarker are G-CODEag's own fixture-only task texts
// (24CODE-P28), the same `CODE_GATE_*` convention codePauseMarker/codeZeroizeMarker/codeRefsMarker
// already use in code_gate.go. Neither branch exists there yet — on this text alone, today's scripted
// model falls through to the ordinary default 3-turn script (edit+run_check on a.py), so a subtest that
// waits for `codeADPauseScript`'s own PAUSED marker correctly times out and fails RED, exactly the
// documented shape codeZeroizePausedPath's own helper already uses ("until code_gate.go's scripted
// model gains it, this is correctly RED").
//
//   - codeADTaskCheckMarker: turn 1 is a SINGLE `run_check` tool call against `codeADPauseScript`
//     (not "a.py" — the task's own jailed subprocess, not an edit), finalizing once it returns.
//   - codeADTaskDoubleCheckMarker: the SAME first turn, but on resume issues a SECOND `run_check` (a
//     fast one, against "a.py", check_id "python.syntax") before finalizing — the one shape that can
//     observe whether a NEW jailed run is refused once the session has been marked ending, as distinct
//     from the first, already-in-flight one merely being waited out.
const (
	codeADTaskCheckMarker       = "CODE_GATE_AD_TASK_CHECK"
	codeADTaskDoubleCheckMarker = "CODE_GATE_AD_TASK_DOUBLE_CHECK"
)

// --- G-CODEah (24CODE-P32/P33, D-12) helpers: the check-announce pause lever -----------------------
//
// A FOURTH mechanism, the same family as G-CODEp's model-turn pause, D-4's read-pause and D-9's record
// pause: this one pauses `runTaskCheck` itself (`cmd/scd/code.go`) at the exact instant CONTRACT.md
// names — after it has decided the session is not superseded, before it announces `taskCheckRunning`
// (today, the gap between releasing `e.mu` and acquiring `e.actMu`; after the builder's fix, the same
// textual point, now reached while still holding `e.actMu`). Three sentinels, the same ARM/PAUSED/
// RESUME shape D-4 uses — a real build (and every other subtest in this file that calls `run_check`
// without arming it) never arms it, so never pauses. Unlike `ad_pause_check.py`'s lever (which pauses a
// real subprocess already running), this one pauses BEFORE `invoke()` is ever called — there is no real
// sandboxed process alive yet at this instant, which is exactly the property under test: a closer must
// not be able to observe "nothing running" while a run is about to start.

const (
	codeAhAnnounceArmSentinel    = "code-gate-ah-announce-arm"
	codeAhAnnouncePausedSentinel = "code-gate-ah-announce-paused"
	codeAhAnnounceResumeSentinel = "code-gate-ah-announce-resume"
	codeAhAnnouncePauseBound     = 10 * time.Second
)

func codeAhAnnounceArmPath(runDir string) string {
	return filepath.Join(runDir, codeAhAnnounceArmSentinel)
}
func codeAhAnnouncePausedPath(runDir string) string {
	return filepath.Join(runDir, codeAhAnnouncePausedSentinel)
}
func codeAhAnnounceResumePath(runDir string) string {
	return filepath.Join(runDir, codeAhAnnounceResumeSentinel)
}

// resetAhAnnouncePauseSentinels clears all three sentinels — called before arming (so a stale
// PAUSED/RESUME left by an earlier subtest cannot produce a false positive) and on t.Cleanup (so the
// ARM sentinel never outlives this subtest and perturbs a later, unrelated run_check call).
func resetAhAnnouncePauseSentinels(t *testing.T, runDir string) {
	t.Helper()
	_ = os.Remove(codeAhAnnounceArmPath(runDir))
	_ = os.Remove(codeAhAnnouncePausedPath(runDir))
	_ = os.Remove(codeAhAnnounceResumePath(runDir))
}

func armAhAnnouncePause(t *testing.T, runDir string) {
	t.Helper()
	if err := os.WriteFile(codeAhAnnounceArmPath(runDir), []byte("arm"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// waitForAhAnnouncePauseSentinel polls for the lever's own PAUSED sentinel, bounded, and fails the
// SUBTEST (not the whole Test) on expiry — a pre-fix build has no `runTaskCheck` announce-pause hook at
// all, so this never appears, which is the correct starting RED (gates/README.md), not a hang.
func waitForAhAnnouncePauseSentinel(t *testing.T, runDir string, bound time.Duration) {
	t.Helper()
	path := codeAhAnnouncePausedPath(runDir)
	deadline := time.Now().Add(bound)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("G-CODEah FAILED: sentinel %q never appeared within %s — the check-announce pause lever "+
		"D-12 names never paused (or does not exist yet).\n(Until code_gate.go gains runTaskCheck's "+
		"announce-pause hook, this is correctly RED.)", path, bound)
}

func writeAhAnnounceResumeSentinel(t *testing.T, runDir string) {
	t.Helper()
	if err := os.WriteFile(codeAhAnnounceResumePath(runDir), []byte("go"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// countToolOutcomes counts `tool` events naming toolName with the given outcome — used where a
// subtest's own pass condition is "exactly N real invocations happened", not merely "the terminal
// result looks right" (24CODE-P28: a refused second run_check must never reach the real sandbox at
// all, so the count itself is the witness, the same discipline G-CODEg's own change-set check uses
// against a canned event).
func countToolOutcomes(events []sseEvent, toolName, outcome string) int {
	n := 0
	for _, ev := range eventsNamed(events, "tool") {
		obj, ok := asJSONObject(ev.data)
		if !ok {
			continue
		}
		var name, out string
		_ = json.Unmarshal(obj["tool"], &name)
		_ = json.Unmarshal(obj["outcome"], &out)
		if name == toolName && out == outcome {
			n++
		}
	}
	return n
}

// codeMirrorDirFor globs the run dir's own mirror directories (openWorkspace's `os.MkdirTemp(e.codeRoot(),
// "mirror-")` prefix) for the one containing marker — the fixture script this subtest wrote into its own
// workspace before opening it, copied into the mirror by NewMirror (services/codeagent/mirror.go) at open
// time. No wire field names the mirror's own absolute path (GET /v1/code's workspace.root is the ORIGINAL
// workspace path, C2's "byte-identical until apply"), so this is the harness's own lookup, not a new
// product seam — the same "ask the filesystem, not invent a wire field" discipline this file's other
// sentinel paths already use, applied to a directory this harness did not create itself.
func codeMirrorDirFor(t *testing.T, clone, marker string) string {
	t.Helper()
	codeDir := filepath.Join(clone, ".run", "code")
	matches, err := filepath.Glob(filepath.Join(codeDir, "mirror-*"))
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range matches {
		if _, err := os.Stat(filepath.Join(dir, marker)); err == nil {
			return dir
		}
	}
	t.Fatalf("G-CODEad setup: no mirror-* directory under %q contains %q (found %d candidate dir(s)).",
		codeDir, marker, len(matches))
	return ""
}

// --- G-CODEae (24CODE-P19, D-11) helpers: a sealed store + an armed operator trigger, booted directly --
//
// A DIFFERENT boot from TestCode's own `bootFixtureBinary` (which runs `just run`, with no
// `-mission-key-file`/`-op-pubkey-file` passthrough): this builds and launches `scd` directly, the same
// shape `gates/operator-runtime`'s own `G-OPRT-a` already establishes for proving the runtime zeroize
// trigger against a live daemon, with `-tags gate` added so `wireCode`'s fixture Code engine is present
// too (`wireCode()` runs unconditionally at boot, independent of any loadout — `cmd/scd/main.go:1049`).

// codeZeroizeMarker is D-11's own fixture-only task text (gates/code/CONTRACT.md Amendment round 14,
// 24CODE-P19): on this text alone, the fixture's scripted model pauses exactly like `codePauseMarker`
// does, but on resume issues one more `edit` tool call instead of finalizing immediately — the one
// piece of scripted behavior 24CODE-P19's own ruling names ("after resume it performs one more edit").
const (
	codeZeroizeMarker         = "CODE_GATE_ZEROIZE_PAUSE"
	codeZeroizePausedSentinel = "code-gate-zeroize-paused"
	codeZeroizeResumeSentinel = "code-gate-zeroize-resume"
	codeZeroizePauseBound     = 10 * time.Second
)

func codeZeroizePausedPath(runDir string) string {
	return filepath.Join(runDir, codeZeroizePausedSentinel)
}
func codeZeroizeResumePath(runDir string) string {
	return filepath.Join(runDir, codeZeroizeResumeSentinel)
}

func resetZeroizePauseSentinels(t *testing.T, runDir string) {
	t.Helper()
	_ = os.Remove(codeZeroizePausedPath(runDir))
	_ = os.Remove(codeZeroizeResumePath(runDir))
}

func waitForZeroizePauseSentinel(t *testing.T, runDir string, bound time.Duration) {
	t.Helper()
	deadline := time.Now().Add(bound)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(codeZeroizePausedPath(runDir)); err == nil {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("G-CODEae FAILED: sentinel %q never appeared within %s — D-11's zeroize-pause lever never "+
		"paused (or does not exist yet).\n(Until code_gate.go's scripted model gains it, this is "+
		"correctly RED.)", codeZeroizePausedPath(runDir), bound)
}

func writeZeroizeResumeSentinel(t *testing.T, runDir string) {
	t.Helper()
	if err := os.WriteFile(codeZeroizeResumePath(runDir), []byte("go"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// codeRootUnderRunDir mirrors cmd/scd/code.go:1158's own `codeRootName = "code"` — a fixed, nameable
// directory under the run dir (that file's own comment: "so a [boot sweep / zeroize] can find and
// destroy it without threading a session pointer through"). Restated here as a literal, the same
// convention this file's other sentinel paths already use, not imported (cmd/scd is package main).
func codeRootUnderRunDir(runDir string) string { return filepath.Join(runDir, "code") }

// filesUnder walks root and returns every REGULAR file found, relative to root. A missing root counts
// as zero files (the destroyed-and-never-recreated case), not an error — "absent or empty" are the same
// pass condition 24CODE-P19's own ruling names ("the code root under the run dir holds no file
// afterwards (walk it — absent or empty)").
func filesUnder(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if !info.IsDir() {
			rel, relErr := filepath.Rel(root, path)
			if relErr != nil {
				rel = path
			}
			out = append(out, rel)
		}
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("G-CODEae: walking %q: %v", root, err)
	}
	return out
}

// bootSealedCodeFixture builds `scd` with `-tags gate` straight from the repo root (not a clone — the
// same isolation `gates/operator-runtime`'s own `bootSealedWithOperator` relies on: its own `-run-dir`
// is this helper's caller-owned temp dir, so nothing here can collide with another boot) and launches it
// sealed, with the given operator public key armed, returning (base, token, runDir, stop).
func bootSealedCodeFixture(t *testing.T, operatorPub []byte) (base, token, runDir string, stop func()) {
	t.Helper()
	root := repoRoot(t)
	dir := t.TempDir()
	runDir = filepath.Join(dir, "run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}
	pubFile := filepath.Join(dir, "op.pub")
	if err := os.WriteFile(pubFile, operatorPub, 0o600); err != nil {
		t.Fatal(err)
	}
	keyFile := filepath.Join(dir, "mission.key")
	if err := os.WriteFile(keyFile, []byte("test-mission-key-material-0000000000ae"), 0o600); err != nil {
		t.Fatal(err)
	}

	bin := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-tags", "gate", "-o", bin, "./cmd/scd")
	build.Dir = root
	build.Env = append(os.Environ(), "CGO_ENABLED=1")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-CODEae: build scd -tags gate: %v\n%s", err, out)
	}
	cmd := exec.Command(bin, "--run-dir", runDir,
		"--mission-key-file", keyFile, "--mission-id", "codeae",
		"--op-pubkey-file", pubFile)
	cmd.Dir = root
	logf, logErr := os.Create(filepath.Join(dir, "scd.log"))
	if logErr != nil {
		t.Fatal(logErr)
	}
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-CODEae: start scd: %v", err)
	}
	stop = func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }

	deadline := time.Now().Add(bootBudget)
	for time.Now().Before(deadline) {
		a, e1 := os.ReadFile(filepath.Join(runDir, "address"))
		tk, e2 := os.ReadFile(filepath.Join(runDir, "token"))
		if e1 == nil && e2 == nil && len(a) > 0 && len(tk) > 0 {
			return strings.TrimSpace(string(a)), strings.TrimSpace(string(tk)), runDir, stop
		}
		time.Sleep(100 * time.Millisecond)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "scd.log"))
	stop()
	t.Fatalf("G-CODEae: scd did not come up within %s.\n%s", bootBudget, b)
	return "", "", "", nil
}

// TestCodeExhaustion is G-CODEe's exhaustion subtest (24CODE-P66, re-anchoring the "silent
// exhaustion" acceptance mutant after D-C15) — a SEPARATE Test function from TestCode, not a t.Run
// inside it, because opening a second workspace supersedes TestCode's own shared session: a first
// draft embedded this as a t.Run between GCODEe and GCODEc and it broke every LATER subtest that
// still assumed the ORIGINAL session was open (GCODEi/GCODEj/GCODEk/GCODEm all failed with "no open
// session named <original>" — measured directly, not assumed, before this file split the test out).
//
// A genuinely IRRECOVERABLE loop must still reach the wire as an honest Finished:false terminal —
// never silently (no event at all). `CODE_GATE_EVALSTRESS` (already in the scripted vocabulary,
// G-CEVAL-c) is the one existing fixture script that never returns Final regardless of transcript
// length, so D-C15's own step-cap backstop (one tool-less turn offered before giving up, G-CODEbk)
// also cannot rescue it — the ORIGINAL mutant's shrink-codeMaxSteps technique no longer reaches the
// silent-return code path at all with the DEFAULT 3-turn script: any transcript length past the
// scripted 1/3 cases falls to that script's own "default: Final" branch (cmd/scd/code_gate.go), so
// the backstop turn always succeeds now, making the pre-D-C15 mutant vacuous
// (`ops/conductor/SWEEP-CODE-20261015-1728.md`, `24CODE-P66`). This gate moves to a fixture shape the
// backstop genuinely cannot save, rather than widening the old assertion in place.
func TestCodeExhaustion(t *testing.T) {
	base, token, _, stop := bootFixtureBinaryWithEnv(t)
	t.Cleanup(stop)

	exhaustRoot := t.TempDir()
	if err := os.WriteFile(filepath.Join(exhaustRoot, "a.py"), []byte("print('placeholder')\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, exhaustRoot))
	if out.status != 200 {
		t.Fatalf("G-CODEe setup: POST /v1/code/workspace returned %d (body: %s).", out.status, out.body)
	}

	exhaustEvents := postSSE(t, base, "/v1/code/task", token, `{"task":"CODE_GATE_EVALSTRESS"}`)
	results := eventsNamed(exhaustEvents, "result")
	errs := eventsNamed(exhaustEvents, "error")
	if len(results)+len(errs) == 0 {
		t.Fatalf("G-CODEe FAILED: a genuinely exhausted loop (CODE_GATE_EVALSTRESS, repeats the "+
			"same `read` forever) produced NO terminal event at all — silent exhaustion. Events: %s",
			summarize(exhaustEvents))
	}
	if len(results) != 1 {
		t.Fatalf("G-CODEe FAILED: want exactly one `result` event for the exhausted task, got %d "+
			"result + %d error. Events: %s", len(results), len(errs), summarize(exhaustEvents))
	}
	var res wireCodeResult
	if err := json.Unmarshal([]byte(results[0].data), &res); err != nil {
		t.Fatalf("G-CODEe FAILED: the terminal result is not valid JSON: %v (data: %s)", err, results[0].data)
	}
	if res.Finished {
		t.Fatalf("G-CODEe FAILED: CODE_GATE_EVALSTRESS reports Finished=true — this fixture script "+
			"never returns a Final step, so a true here means the harness itself, not the loop, "+
			"produced completion (or D-C15's backstop unexpectedly succeeded against a script that "+
			"must not be rescuable). Result: %+v", res)
	}
	if !strings.Contains(res.Reason, "reached maxSteps") {
		t.Fatalf("G-CODEe FAILED: terminal result has Finished=false but Reason=%q does not name "+
			"the step-cap exhaustion (eval/code_bakeoff.py's own STEP_CAP_MARKER substring, "+
			"\"reached maxSteps\") — an honest incomplete terminal must say why.", res.Reason)
	}
}

// TestCodeZeroize is G-CODEae (24CODE-P19, D-11) — a SEPARATE Test function from TestCode, because its
// boot (a sealed store + an armed operator trigger) is incompatible with TestCode's own `just run` boot.
// REVIEWER-authored against the CURRENT, unfixed `cmd/scd/operator_zeroize.go` (its `shredEffect`
// closure calls only `cryptoshred.Shred(shredHalves...)` — no call anywhere in the zeroize path ends the
// Code session first) — RED is expected until the builder adds that call ahead of the shred.
func TestCodeZeroize(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	base, token, runDir, stop := bootSealedCodeFixture(t, pub)
	defer stop()

	workspaceRoot := t.TempDir()
	if err := os.WriteFile(filepath.Join(workspaceRoot, "a.py"), []byte("print('placeholder')\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	reg := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, workspaceRoot))
	if reg.status != 200 {
		t.Fatalf("G-CODEae setup: POST /v1/code/workspace returned %d, want 200 (body: %s).",
			reg.status, reg.body)
	}

	resetZeroizePauseSentinels(t, runDir)
	taskCh := postSSEAsync(base, "/v1/code/task", token, fmt.Sprintf(`{"task":%q}`, codeZeroizeMarker))
	waitForZeroizePauseSentinel(t, runDir, codeZeroizePauseBound)

	grant := auth.Grant{Gate: auth.Zeroize, Payload: []byte("codeae"), Nonce: []byte("n-codeae-1")}
	sig := ed25519.Sign(priv, auth.SigningInput(grant))
	zBody, err := json.Marshal(map[string]any{
		"gate": string(grant.Gate), "payload": grant.Payload, "nonce": grant.Nonce, "sig": sig,
	})
	if err != nil {
		t.Fatal(err)
	}
	zOut := postJSON(t, base, "/v1/operator/zeroize", token, string(zBody))
	if zOut.status != 200 {
		t.Fatalf("G-CODEae FAILED: a valid Zeroize grant, fired while a Code task sat paused mid-turn, "+
			"returned %d, want 200 (body: %s).", zOut.status, zOut.body)
	}
	var zResp struct {
		Zeroized bool `json:"zeroized"`
	}
	if err := json.Unmarshal([]byte(zOut.body), &zResp); err != nil || !zResp.Zeroized {
		t.Fatalf("G-CODEae FAILED: zeroize answered 200 but not {\"zeroized\":true} (body: %s).", zOut.body)
	}

	writeZeroizeResumeSentinel(t, runDir)
	res := <-taskCh
	if res.err != nil {
		t.Fatalf("G-CODEae: POST /v1/code/task: %v", res.err)
	}
	if n := len(eventsNamed(res.events, "result")); n != 0 {
		t.Fatalf("G-CODEae FAILED: a task resumed AFTER zeroize fired still served a `result` event "+
			"(%d of them) — a session zeroize should have ended must not be able to finish and serve. "+
			"Events: %s", n, summarize(res.events))
	}
	if n := len(eventsNamed(res.events, "error")); n != 1 {
		t.Fatalf("G-CODEae FAILED: want exactly one terminal `error` event for a task resumed after its "+
			"session was zeroized out from under it, got %d. Events: %s", n, summarize(res.events))
	}

	root := codeRootUnderRunDir(runDir)
	if leftover := filesUnder(t, root); len(leftover) != 0 {
		t.Fatalf("G-CODEae FAILED: the code root %q holds %d file(s) after zeroize answered "+
			"{\"zeroized\":true} and the paused task's resumed edit finished — docs/00 §3's \"one "+
			"zeroize renders the whole workspace unrecoverable\" is false for this workspace. "+
			"Leftover: %v", root, len(leftover), leftover)
	}
}

// codeMirrorDirUnderRoot is codeMirrorDirFor's own glob, generalized to any code-root directory —
// TestCodeZeroize's family boots directly via bootSealedCodeFixture (runDir IS the code root's parent,
// no `.run` clone indirection), unlike TestCode's `just run` clone.
func codeMirrorDirUnderRoot(t *testing.T, codeRootDir, marker string) string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(codeRootDir, "mirror-*"))
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range matches {
		if _, err := os.Stat(filepath.Join(dir, marker)); err == nil {
			return dir
		}
	}
	t.Fatalf("G-CODEag setup: no mirror-* directory under %q contains %q (found %d candidate dir(s)).",
		codeRootDir, marker, len(matches))
	return ""
}

// TestGCodeagZeroize is G-CODEag's zeroize half (24CODE-P28) — the SAME "wait, don't race or skip"
// property TestCode's own two GCODEag subtests prove for close/workspace, proven here against the REAL
// sealed zeroize path instead (TestCodeZeroize's own boot, not TestCode's `just run` clone — the two
// are incompatible, same reason TestCodeZeroize is its own Test function). REVIEWER-authored against
// the CURRENT, unfixed zeroize composition (main.go's shredEffect calls codeAgent.closeSession() then
// shreds; closeSession itself does not wait for a jailed run_check to exit before the mirror is
// touched) — RED is expected on both subtests until the builder adds the wait.
func TestGCodeagZeroize(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	base, token, runDir, stop := bootSealedCodeFixture(t, pub)
	defer stop()

	fireZeroize := func(t *testing.T, nonce string) <-chan jsonAsyncResult {
		t.Helper()
		grant := auth.Grant{Gate: auth.Zeroize, Payload: []byte("codeag"), Nonce: []byte(nonce)}
		sig := ed25519.Sign(priv, auth.SigningInput(grant))
		zBody, err := json.Marshal(map[string]any{
			"gate": string(grant.Gate), "payload": grant.Payload, "nonce": grant.Nonce, "sig": sig,
		})
		if err != nil {
			t.Fatal(err)
		}
		return postJSONAsync(base, "/v1/operator/zeroize", token, string(zBody))
	}

	t.Run("GCODEag_zeroize_waits_for_an_operator_check_in_flight", func(t *testing.T) {
		folderA := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderA, "a.py"), []byte("print('placeholder')\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folderA, codeADPauseScript), []byte(codeADPauseScriptBody), 0o644); err != nil {
			t.Fatal(err)
		}
		out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, folderA))
		if out.status != 200 {
			t.Fatalf("G-CODEag setup: POST /v1/code/workspace returned %d (body: %s).", out.status, out.body)
		}
		sessionID := *getCode(t, base, token).Session

		mirrorDir := codeMirrorDirUnderRoot(t, codeRootUnderRunDir(runDir), codeADPauseScript)
		pausedPath := filepath.Join(mirrorDir, codeADPausedMarker)
		resumePath := filepath.Join(mirrorDir, codeADResumeMarker)

		checkCh := postJSONAsync(base, "/v1/code/check", token,
			fmt.Sprintf(`{"session":%q,"check_id":"python.run","target":%q}`, sessionID, codeADPauseScript))
		waitForPauseSentinel(t, pausedPath, codeADCheckPauseBound)

		zCh := fireZeroize(t, "n-codeag-op-1")
		select {
		case zRes := <-zCh:
			_ = os.WriteFile(resumePath, []byte("go"), 0o644)
			<-checkCh
			t.Fatalf("G-CODEag FAILED (24CODE-P28): /v1/operator/zeroize answered (status %d, body %s) "+
				"while an operator-started check still had a real, live subprocess writing the mirror "+
				"zeroize is about to shred — zeroize must WAIT for it to exit, never skip or race it.",
				zRes.resp.status, zRes.resp.body)
		case <-time.After(3 * time.Second):
		}

		if err := os.WriteFile(resumePath, []byte("go"), 0o644); err != nil {
			t.Fatal(err)
		}

		var zRes jsonAsyncResult
		select {
		case zRes = <-zCh:
		case <-time.After(10 * time.Second):
			t.Fatalf("G-CODEag FAILED: zeroize never answered even after the jailed check it was " +
				"waiting on was resumed and allowed to exit.")
		}
		if zRes.err != nil {
			t.Fatalf("G-CODEag FAILED: /v1/operator/zeroize: %v", zRes.err)
		}
		var zResp struct {
			Zeroized bool `json:"zeroized"`
		}
		if json.Unmarshal([]byte(zRes.resp.body), &zResp) != nil || !zResp.Zeroized {
			t.Fatalf("G-CODEag FAILED: zeroize, once the jailed check it waited on had exited, answered "+
				"%d (body: %s), want 200 {\"zeroized\":true}.", zRes.resp.status, zRes.resp.body)
		}

		<-checkCh // the check's own HTTP call; its outcome is moot once zeroize has run.

		time.Sleep(2 * time.Second)
		root := codeRootUnderRunDir(runDir)
		if leftover := filesUnder(t, root); len(leftover) != 0 {
			t.Fatalf("G-CODEag FAILED (24CODE-P28): zeroize answered {\"zeroized\":true}, but the code "+
				"root %q still holds %d file(s) two seconds later. Leftover: %v", root, len(leftover), leftover)
		}
	})

	t.Run("GCODEag_zeroize_waits_for_a_task_check_in_flight", func(t *testing.T) {
		folderA := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderA, "a.py"), []byte("print('placeholder')\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folderA, codeADPauseScript), []byte(codeADPauseScriptBody), 0o644); err != nil {
			t.Fatal(err)
		}
		out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, folderA))
		if out.status != 200 {
			t.Fatalf("G-CODEag setup: POST /v1/code/workspace returned %d (body: %s).", out.status, out.body)
		}

		taskCh := postSSEAsync(base, "/v1/code/task", token, fmt.Sprintf(`{"task":%q}`, codeADTaskCheckMarker))

		mirrorDir := codeMirrorDirUnderRoot(t, codeRootUnderRunDir(runDir), codeADPauseScript)
		pausedPath := filepath.Join(mirrorDir, codeADPausedMarker)
		resumePath := filepath.Join(mirrorDir, codeADResumeMarker)
		waitForPauseSentinel(t, pausedPath, codeADCheckPauseBound)

		zCh := fireZeroize(t, "n-codeag-task-1")
		select {
		case zRes := <-zCh:
			_ = os.WriteFile(resumePath, []byte("go"), 0o644)
			<-taskCh
			t.Fatalf("G-CODEag FAILED (24CODE-P28): /v1/operator/zeroize answered (status %d, body %s) "+
				"while a task's own run_check still had a real, live subprocess writing the mirror "+
				"zeroize is about to shred — zeroize must WAIT for it to exit, never skip or race it.",
				zRes.resp.status, zRes.resp.body)
		case <-time.After(3 * time.Second):
		}

		if err := os.WriteFile(resumePath, []byte("go"), 0o644); err != nil {
			t.Fatal(err)
		}

		var zRes jsonAsyncResult
		select {
		case zRes = <-zCh:
		case <-time.After(10 * time.Second):
			t.Fatalf("G-CODEag FAILED: zeroize never answered even after the jailed run_check it was " +
				"waiting on was resumed and allowed to exit.")
		}
		if zRes.err != nil {
			t.Fatalf("G-CODEag FAILED: /v1/operator/zeroize: %v", zRes.err)
		}
		var zResp struct {
			Zeroized bool `json:"zeroized"`
		}
		if json.Unmarshal([]byte(zRes.resp.body), &zResp) != nil || !zResp.Zeroized {
			t.Fatalf("G-CODEag FAILED: zeroize, once the jailed run_check it waited on had exited, "+
				"answered %d (body: %s), want 200 {\"zeroized\":true}.", zRes.resp.status, zRes.resp.body)
		}

		taskRes := <-taskCh
		if taskRes.err != nil {
			t.Fatalf("G-CODEag: POST /v1/code/task: %v", taskRes.err)
		}
		if n := len(eventsNamed(taskRes.events, "result")); n != 0 {
			t.Fatalf("G-CODEag FAILED: a task resumed after zeroize fired still served a `result` "+
				"event (%d of them). Events: %s", n, summarize(taskRes.events))
		}

		time.Sleep(2 * time.Second)
		root := codeRootUnderRunDir(runDir)
		if leftover := filesUnder(t, root); len(leftover) != 0 {
			t.Fatalf("G-CODEag FAILED (24CODE-P28): zeroize answered {\"zeroized\":true}, but the code "+
				"root %q still holds %d file(s) two seconds later. Leftover: %v", root, len(leftover), leftover)
		}
	})

	// G-CODEah zeroize half (C13, D-12, 24CODE-P32/P33) — the SAME announce-pause lever proven
	// against `endSessionForZeroize` instead of `closeSession`/`openWorkspace`: zeroize must not be
	// able to observe `taskCheckRunning == false` and shred the code root while a task's own
	// `run_check` is paused between its supersede check and its announcement, before the real
	// sandboxed subprocess has even started.
	t.Run("GCODEah_zeroize_cannot_slip_in_between_supersede_check_and_announcement", func(t *testing.T) {
		resetAhAnnouncePauseSentinels(t, runDir)
		t.Cleanup(func() { resetAhAnnouncePauseSentinels(t, runDir) })

		folderA := t.TempDir()
		if err := os.WriteFile(filepath.Join(folderA, "a.py"), []byte("print('placeholder')\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folderA, codeADPauseScript), []byte(codeADPauseScriptBody), 0o644); err != nil {
			t.Fatal(err)
		}
		out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, folderA))
		if out.status != 200 {
			t.Fatalf("G-CODEah setup: POST /v1/code/workspace returned %d (body: %s).", out.status, out.body)
		}

		armAhAnnouncePause(t, runDir)
		taskCh := postSSEAsync(base, "/v1/code/task", token, fmt.Sprintf(`{"task":%q}`, codeADTaskCheckMarker))
		waitForAhAnnouncePauseSentinel(t, runDir, codeAhAnnouncePauseBound)

		zCh := fireZeroize(t, "n-codeah-task-1")
		select {
		case zRes := <-zCh:
			writeAhAnnounceResumeSentinel(t, runDir)
			mirrorDir := codeMirrorDirUnderRoot(t, codeRootUnderRunDir(runDir), codeADPauseScript)
			_ = os.WriteFile(filepath.Join(mirrorDir, codeADResumeMarker), []byte("go"), 0o644)
			<-taskCh
			t.Fatalf("G-CODEah FAILED (24CODE-P32/P33): /v1/operator/zeroize answered (status %d, "+
				"body %s) in the gap between runTaskCheck's own supersede check and its "+
				"taskCheckRunning announcement — the real jailed run_check had not even started yet, "+
				"and zeroize shredded the code root as if nothing were running.",
				zRes.resp.status, zRes.resp.body)
		case <-time.After(3 * time.Second):
		}

		writeAhAnnounceResumeSentinel(t, runDir)

		mirrorDir := codeMirrorDirUnderRoot(t, codeRootUnderRunDir(runDir), codeADPauseScript)
		pausedPath := filepath.Join(mirrorDir, codeADPausedMarker)
		resumePath := filepath.Join(mirrorDir, codeADResumeMarker)
		waitForPauseSentinel(t, pausedPath, codeADCheckPauseBound)
		waitForHeartbeatAdvance(t, mirrorDir, codeADCheckPauseBound)

		select {
		case zRes := <-zCh:
			_ = os.WriteFile(resumePath, []byte("go"), 0o644)
			<-taskCh
			t.Fatalf("G-CODEah FAILED: /v1/operator/zeroize answered (status %d, body %s) while the "+
				"real jailed run_check it should be waiting on is still alive.",
				zRes.resp.status, zRes.resp.body)
		case <-time.After(2 * time.Second):
		}

		if err := os.WriteFile(resumePath, []byte("go"), 0o644); err != nil {
			t.Fatal(err)
		}

		var zRes jsonAsyncResult
		select {
		case zRes = <-zCh:
		case <-time.After(10 * time.Second):
			t.Fatalf("G-CODEah FAILED: zeroize never answered even after the jailed run_check it was " +
				"waiting on was resumed and allowed to exit.")
		}
		if zRes.err != nil {
			t.Fatalf("G-CODEah FAILED: /v1/operator/zeroize: %v", zRes.err)
		}
		var zResp struct {
			Zeroized bool `json:"zeroized"`
		}
		if json.Unmarshal([]byte(zRes.resp.body), &zResp) != nil || !zResp.Zeroized {
			t.Fatalf("G-CODEah FAILED: zeroize, once the jailed run_check it waited on had exited, "+
				"answered %d (body: %s), want 200 {\"zeroized\":true}.", zRes.resp.status, zRes.resp.body)
		}

		taskRes := <-taskCh
		if taskRes.err != nil {
			t.Fatalf("G-CODEah: POST /v1/code/task: %v", taskRes.err)
		}
		if n := len(eventsNamed(taskRes.events, "result")); n != 0 {
			t.Fatalf("G-CODEah FAILED: a task resumed after zeroize fired still served a `result` "+
				"event (%d of them). Events: %s", n, summarize(taskRes.events))
		}

		time.Sleep(2 * time.Second)
		root := codeRootUnderRunDir(runDir)
		if leftover := filesUnder(t, root); len(leftover) != 0 {
			t.Fatalf("G-CODEah FAILED (24CODE-P32/P33): zeroize answered {\"zeroized\":true}, but the "+
				"code root %q still holds %d file(s) two seconds later. Leftover: %v",
				root, len(leftover), leftover)
		}
	})
}

// --- G-CODEaj (24CODE-P36/24CODE-P37, D-13) helpers: the zeroize-shred pause lever -------------------
//
// A FIFTH mechanism, the same family as G-CODEp's model-turn pause, D-4's read-pause, D-9's record-pause
// and D-12's check-announce pause: this one pauses the zeroize shred ITSELF (cmd/scd/main.go's
// shredEffect, through the widened actMu span 24CODE-P37/D-C5 requires) at the exact textual point after
// the code-mirror half's real Destroy() has returned but before its Gone() walk runs — the one placement
// that can tell a widened-but-truncated span (actMu released right after Destroy, the cheapest-looking
// almost-fix) apart from the ruling's own full span ("through Destroy AND Gone"). Unlike D-11/D-12's
// levers, nothing here pauses the MODEL or a task's own jailed subprocess — this fires on EVERY zeroize,
// so it needs an ARM sentinel the same way D-12's does, or every other zeroize subtest in this file would
// start pausing unexpectedly.

const (
	codeZeroizeShredArmSentinel    = "code-gate-zeroize-shred-arm"
	codeZeroizeShredPausedSentinel = "code-gate-zeroize-shred-paused"
	codeZeroizeShredResumeSentinel = "code-gate-zeroize-shred-resume"
	codeZeroizeShredPauseBound     = 10 * time.Second
)

func codeZeroizeShredArmPath(runDir string) string {
	return filepath.Join(runDir, codeZeroizeShredArmSentinel)
}
func codeZeroizeShredPausedPath(runDir string) string {
	return filepath.Join(runDir, codeZeroizeShredPausedSentinel)
}
func codeZeroizeShredResumePath(runDir string) string {
	return filepath.Join(runDir, codeZeroizeShredResumeSentinel)
}

// resetZeroizeShredPauseSentinels clears all three sentinels — called before arming (so a stale
// PAUSED/RESUME left by an earlier subtest cannot produce a false positive) and on t.Cleanup (so the ARM
// sentinel never outlives this subtest and perturbs a later, unrelated zeroize call).
func resetZeroizeShredPauseSentinels(t *testing.T, runDir string) {
	t.Helper()
	_ = os.Remove(codeZeroizeShredArmPath(runDir))
	_ = os.Remove(codeZeroizeShredPausedPath(runDir))
	_ = os.Remove(codeZeroizeShredResumePath(runDir))
}

func armZeroizeShredPause(t *testing.T, runDir string) {
	t.Helper()
	if err := os.WriteFile(codeZeroizeShredArmPath(runDir), []byte("arm"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// waitForZeroizeShredPauseSentinel polls for the lever's own PAUSED sentinel, bounded, and fails the
// SUBTEST (not the whole Test) on expiry — a pre-fix build has no zeroize-shred pause hook at all, so
// this never appears, which is the correct starting RED (gates/README.md), not a hang.
func waitForZeroizeShredPauseSentinel(t *testing.T, runDir string, bound time.Duration) {
	t.Helper()
	path := codeZeroizeShredPausedPath(runDir)
	deadline := time.Now().Add(bound)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("G-CODEaj FAILED: sentinel %q never appeared within %s — D-13's zeroize-shred-pause lever "+
		"never paused (or does not exist yet).\n(Until code_gate.go gains the widened-actMu-span hook, "+
		"this is correctly RED.)", path, bound)
}

func writeZeroizeShredResumeSentinel(t *testing.T, runDir string) {
	t.Helper()
	if err := os.WriteFile(codeZeroizeShredResumePath(runDir), []byte("go"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestGCodeajZeroize is G-CODEaj (24CODE-P36/24CODE-P37, D-13) — a SEPARATE Test function from TestCode,
// the same direct-boot shape TestCodeZeroize/TestGCodeagZeroize already use. REVIEWER-authored against
// the CURRENT, unfixed cmd/scd/main.go/cmd/scd/code.go (shredEffect releases actMu the instant
// endSessionForZeroize returns, before the code-mirror half's Destroy/Gone ever run) — RED is expected
// until the builder widens the span and wires D-13's lever.
func TestGCodeajZeroize(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	base, token, runDir, stop := bootSealedCodeFixture(t, pub)
	defer stop()

	fireZeroize := func(t *testing.T, nonce string) <-chan jsonAsyncResult {
		t.Helper()
		grant := auth.Grant{Gate: auth.Zeroize, Payload: []byte("codeaj"), Nonce: []byte(nonce)}
		sig := ed25519.Sign(priv, auth.SigningInput(grant))
		zBody, err := json.Marshal(map[string]any{
			"gate": string(grant.Gate), "payload": grant.Payload, "nonce": grant.Nonce, "sig": sig,
		})
		if err != nil {
			t.Fatal(err)
		}
		return postJSONAsync(base, "/v1/operator/zeroize", token, string(zBody))
	}

	t.Run("GCODEaj_openworkspace_cannot_register_mid_shred", func(t *testing.T) {
		resetZeroizeShredPauseSentinels(t, runDir)
		t.Cleanup(func() { resetZeroizeShredPauseSentinels(t, runDir) })

		folderA := t.TempDir()
		const oldMarker = "g-codeaj-old-session-file"
		if err := os.WriteFile(filepath.Join(folderA, oldMarker), []byte("old session content\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		out := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, folderA))
		if out.status != 200 {
			t.Fatalf("G-CODEaj setup: POST /v1/code/workspace returned %d (body: %s).", out.status, out.body)
		}

		armZeroizeShredPause(t, runDir)
		zCh := fireZeroize(t, "n-codeaj-1")
		waitForZeroizeShredPauseSentinel(t, runDir, codeZeroizeShredPauseBound)

		// D-13's lever fires AFTER the code-mirror half's real Destroy has already run, BEFORE its Gone
		// walk — so by this instant the OLD session's content must already be gone from disk, even
		// though the operator has not yet been told so.
		if leftover := filesUnder(t, codeRootUnderRunDir(runDir)); len(leftover) != 0 {
			t.Fatalf("G-CODEaj setup: expected the code root to already be destroyed once D-13's lever "+
				"pauses (it fires after Destroy, before Gone), found %d file(s): %v", len(leftover), leftover)
		}

		folderB := t.TempDir()
		const newMarker = "g-codeaj-new-session-file"
		if err := os.WriteFile(filepath.Join(folderB, newMarker), []byte("new session content\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		wsCh := postJSONAsync(base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, folderB))

		select {
		case wsRes := <-wsCh:
			writeZeroizeShredResumeSentinel(t, runDir)
			<-zCh
			t.Fatalf("G-CODEaj FAILED (24CODE-P36): a concurrent POST /v1/code/workspace answered "+
				"(status %d, body %s) while zeroize's own code-mirror shred sat paused between Destroy "+
				"and Gone — actMu's widened span must exclude it until the shred is actually done.",
				wsRes.resp.status, wsRes.resp.body)
		case <-time.After(3 * time.Second):
		}

		writeZeroizeShredResumeSentinel(t, runDir)

		var zRes jsonAsyncResult
		select {
		case zRes = <-zCh:
		case <-time.After(10 * time.Second):
			t.Fatalf("G-CODEaj FAILED: zeroize never answered even after D-13's shred-pause lever was resumed.")
		}
		if zRes.err != nil {
			t.Fatalf("G-CODEaj FAILED: /v1/operator/zeroize: %v", zRes.err)
		}
		var zResp struct {
			Zeroized bool `json:"zeroized"`
		}
		if json.Unmarshal([]byte(zRes.resp.body), &zResp) != nil || !zResp.Zeroized {
			t.Fatalf("G-CODEaj FAILED: zeroize answered %d (body: %s), want 200 {\"zeroized\":true}.",
				zRes.resp.status, zRes.resp.body)
		}

		var wsRes jsonAsyncResult
		select {
		case wsRes = <-wsCh:
		case <-time.After(10 * time.Second):
			t.Fatalf("G-CODEaj FAILED: the concurrent POST /v1/code/workspace never answered even after " +
				"zeroize's shred completed — actMu's widened span must have released by then.")
		}
		if wsRes.err != nil {
			t.Fatalf("G-CODEaj FAILED: POST /v1/code/workspace: %v", wsRes.err)
		}
		if wsRes.resp.status != 200 {
			t.Fatalf("G-CODEaj FAILED: the concurrent POST /v1/code/workspace, once zeroize's shred had "+
				"actually finished, answered %d (body: %s), want 200 — a fresh registration into a root "+
				"that is now provably empty must succeed.", wsRes.resp.status, wsRes.resp.body)
		}
		var wsOut wireCodeWorkspaceView
		if err := json.Unmarshal([]byte(wsRes.resp.body), &wsOut); err != nil {
			t.Fatalf("G-CODEaj: POST /v1/code/workspace response is not valid JSON: %v\nbody: %s",
				err, wsRes.resp.body)
		}
		foundNew := false
		for _, f := range wsOut.Files {
			if f == newMarker {
				foundNew = true
			}
			if f == oldMarker {
				t.Fatalf("G-CODEaj FAILED: the fresh post-shred registration's own file listing names "+
					"%q — the OLD session's own marker, which must never appear in a brand-new mirror.",
					oldMarker)
			}
		}
		if !foundNew {
			t.Fatalf("G-CODEaj FAILED: the fresh post-shred registration's file listing does not name "+
				"%q (got %v).", newMarker, wsOut.Files)
		}

		root := codeRootUnderRunDir(runDir)
		entries, err := os.ReadDir(root)
		if err != nil {
			t.Fatalf("G-CODEaj: reading code root %q: %v", root, err)
		}
		if len(entries) != 1 {
			t.Fatalf("G-CODEaj FAILED: the code root %q holds %d top-level entries after the race "+
				"settles, want exactly 1 (the new session's own mirror, nothing left over from the old "+
				"one): %v", root, len(entries), entries)
		}
	})
}

// --- G-CODEar (24CODE-P41, D-18) helpers: the zeroize-staging-half pause lever --------------------------
//
// D-18 narrows D-13's widened actMu span to the code-mirror half ALONE (gates/code/CONTRACT.md's own D-18
// section) — actMu is no longer held across the sealed/staging/compute halves at all, so G-CODEar needs a
// SEPARATE deterministic window inside the STAGING half specifically, to prove the new `zeroizing` flag
// (not the lock) is what refuses a concurrent openWorkspace there. Same ARM/PAUSED/RESUME sentinel shape
// as D-13's own lever (Amendment round 23) — a SIXTH member of this file's lever family — with its own
// sentinel names so it never collides with or perturbs D-13's.

const (
	codeZeroizeStagingArmSentinel    = "code-gate-zeroize-staging-arm"
	codeZeroizeStagingPausedSentinel = "code-gate-zeroize-staging-paused"
	codeZeroizeStagingResumeSentinel = "code-gate-zeroize-staging-resume"
	codeZeroizeStagingPauseBound     = 10 * time.Second
)

func codeZeroizeStagingArmPath(runDir string) string {
	return filepath.Join(runDir, codeZeroizeStagingArmSentinel)
}
func codeZeroizeStagingPausedPath(runDir string) string {
	return filepath.Join(runDir, codeZeroizeStagingPausedSentinel)
}
func codeZeroizeStagingResumePath(runDir string) string {
	return filepath.Join(runDir, codeZeroizeStagingResumeSentinel)
}

// resetZeroizeStagingPauseSentinels clears all three sentinels — called before arming and on
// t.Cleanup, the same discipline resetZeroizeShredPauseSentinels uses for D-13's own lever.
func resetZeroizeStagingPauseSentinels(t *testing.T, runDir string) {
	t.Helper()
	_ = os.Remove(codeZeroizeStagingArmPath(runDir))
	_ = os.Remove(codeZeroizeStagingPausedPath(runDir))
	_ = os.Remove(codeZeroizeStagingResumePath(runDir))
}

func armZeroizeStagingPause(t *testing.T, runDir string) {
	t.Helper()
	if err := os.WriteFile(codeZeroizeStagingArmPath(runDir), []byte("arm"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// waitForZeroizeStagingPauseSentinel polls for the lever's own PAUSED sentinel, bounded, and fails the
// SUBTEST (not the whole Test) on expiry — a pre-fix build has no staging-half pause hook at all, so this
// never appears, which is the correct starting RED (gates/README.md), not a hang.
func waitForZeroizeStagingPauseSentinel(t *testing.T, runDir string, bound time.Duration) {
	t.Helper()
	path := codeZeroizeStagingPausedPath(runDir)
	deadline := time.Now().Add(bound)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("G-CODEar FAILED: sentinel %q never appeared within %s — D-18's zeroize-staging-pause lever "+
		"never paused (or does not exist yet).\n(Until code_gate.go gains the staging-half pause hook, "+
		"this is correctly RED.)", path, bound)
}

func writeZeroizeStagingResumeSentinel(t *testing.T, runDir string) {
	t.Helper()
	if err := os.WriteFile(codeZeroizeStagingResumePath(runDir), []byte("go"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// bootSealedCodeFixtureWithStaging is bootSealedCodeFixture (G-CODEae's own boot), extended with
// `--provision-staging-dir` so the zeroize composition's STAGING half (knowledge.StagingHalf) is actually
// present in shredHalves — bootSealedCodeFixture alone never configures that flag, so no existing zeroize
// test (G-CODEae/ag/ah/ai/aj) ever exercises it. Deliberately a SEPARATE function body (not a shared
// refactor of bootSealedCodeFixture) so this amendment carries zero risk to those five already-accepted,
// frozen gates.
func bootSealedCodeFixtureWithStaging(t *testing.T, operatorPub []byte, stagingDir string) (base, token, runDir string, stop func()) {
	t.Helper()
	root := repoRoot(t)
	dir := t.TempDir()
	runDir = filepath.Join(dir, "run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}
	pubFile := filepath.Join(dir, "op.pub")
	if err := os.WriteFile(pubFile, operatorPub, 0o600); err != nil {
		t.Fatal(err)
	}
	keyFile := filepath.Join(dir, "mission.key")
	if err := os.WriteFile(keyFile, []byte("test-mission-key-material-0000000000ar"), 0o600); err != nil {
		t.Fatal(err)
	}

	bin := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-tags", "gate", "-o", bin, "./cmd/scd")
	build.Dir = root
	build.Env = append(os.Environ(), "CGO_ENABLED=1")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-CODEar: build scd -tags gate: %v\n%s", err, out)
	}
	cmd := exec.Command(bin, "--run-dir", runDir,
		"--mission-key-file", keyFile, "--mission-id", "codear",
		"--op-pubkey-file", pubFile,
		"--provision-staging-dir", stagingDir)
	cmd.Dir = root
	logf, logErr := os.Create(filepath.Join(dir, "scd.log"))
	if logErr != nil {
		t.Fatal(logErr)
	}
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-CODEar: start scd: %v", err)
	}
	stop = func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }

	deadline := time.Now().Add(bootBudget)
	for time.Now().Before(deadline) {
		a, e1 := os.ReadFile(filepath.Join(runDir, "address"))
		tk, e2 := os.ReadFile(filepath.Join(runDir, "token"))
		if e1 == nil && e2 == nil && len(a) > 0 && len(tk) > 0 {
			return strings.TrimSpace(string(a)), strings.TrimSpace(string(tk)), runDir, stop
		}
		time.Sleep(100 * time.Millisecond)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "scd.log"))
	stop()
	t.Fatalf("G-CODEar: scd did not come up within %s.\n%s", bootBudget, b)
	return "", "", "", nil
}

// TestGCodeArZeroize is G-CODEar (24CODE-P41, D-18, D-C8) — a SEPARATE Test function, the real-binary
// boot shape every zeroize test in this file uses. REVIEWER-authored against the CURRENT, unfixed
// cmd/scd/main.go (no staging-half pause hook exists, and openWorkspace has no `zeroizing` flag at all) —
// RED is expected until the builder narrows actMu's span and wires both seams.
func TestGCodeArZeroize(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	stagingDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(stagingDir, "g-codear-staging-marker.txt"),
		[]byte("staged corpus content\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	base, token, runDir, stop := bootSealedCodeFixtureWithStaging(t, pub, stagingDir)
	defer stop()

	fireZeroize := func(t *testing.T, nonce string) <-chan jsonAsyncResult {
		t.Helper()
		grant := auth.Grant{Gate: auth.Zeroize, Payload: []byte("codear"), Nonce: []byte(nonce)}
		sig := ed25519.Sign(priv, auth.SigningInput(grant))
		zBody, err := json.Marshal(map[string]any{
			"gate": string(grant.Gate), "payload": grant.Payload, "nonce": grant.Nonce, "sig": sig,
		})
		if err != nil {
			t.Fatal(err)
		}
		return postJSONAsync(base, "/v1/operator/zeroize", token, string(zBody))
	}

	t.Run("GCODEar_openworkspace_refused_mid_staging_shred_by_flag_not_lock", func(t *testing.T) {
		resetZeroizeStagingPauseSentinels(t, runDir)
		t.Cleanup(func() { resetZeroizeStagingPauseSentinels(t, runDir) })

		armZeroizeStagingPause(t, runDir)
		zCh := fireZeroize(t, "n-codear-1")
		waitForZeroizeStagingPauseSentinel(t, runDir, codeZeroizeStagingPauseBound)

		// D-18's own ruling: actMu is narrowed to the code-mirror half alone, so the STAGING half (like
		// sealed/compute) runs with actMu RELEASED — if the `zeroizing` flag check were dropped (the
		// mutant this gate exists to catch), nothing else would stop this call from succeeding.
		folder := t.TempDir()
		wsCh := postJSONAsync(base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, folder))

		var wsRes jsonAsyncResult
		select {
		case wsRes = <-wsCh:
		case <-time.After(3 * time.Second):
			writeZeroizeStagingResumeSentinel(t, runDir)
			<-zCh
			t.Fatalf("G-CODEar FAILED: a concurrent POST /v1/code/workspace fired while zeroize's own " +
				"STAGING half sat paused never answered at all within 3s — it must answer IMMEDIATELY " +
				"with a refusal (actMu is not held during this half under D-18's narrowed span), not " +
				"block the way it would if a lock were still (incorrectly) guarding this half.")
			return
		}
		if wsRes.err != nil {
			writeZeroizeStagingResumeSentinel(t, runDir)
			<-zCh
			t.Fatalf("G-CODEar FAILED: POST /v1/code/workspace: %v", wsRes.err)
		}
		if wsRes.resp.status != 503 {
			writeZeroizeStagingResumeSentinel(t, runDir)
			<-zCh
			t.Fatalf("G-CODEar FAILED (24CODE-P41): a concurrent POST /v1/code/workspace fired while "+
				"zeroize's own STAGING half sat paused answered %d (body: %s), want 503 — with actMu no "+
				"longer held during this half, only the `zeroizing` flag stands between this call and a "+
				"confusing mid-shred registration.", wsRes.resp.status, wsRes.resp.body)
		}
		var refusal wireWorkspaceRefusal
		if err := json.Unmarshal([]byte(wsRes.resp.body), &refusal); err != nil || refusal.Refusal != "zeroize-in-progress" {
			writeZeroizeStagingResumeSentinel(t, runDir)
			<-zCh
			t.Fatalf("G-CODEar FAILED: the 503 body is not {error, refusal:\"zeroize-in-progress\"} — got %s.",
				wsRes.resp.body)
		}

		writeZeroizeStagingResumeSentinel(t, runDir)
		var zRes jsonAsyncResult
		select {
		case zRes = <-zCh:
		case <-time.After(10 * time.Second):
			t.Fatalf("G-CODEar FAILED: zeroize never answered even after D-18's staging-pause lever was resumed.")
			return
		}
		if zRes.err != nil {
			t.Fatalf("G-CODEar FAILED: /v1/operator/zeroize: %v", zRes.err)
		}
		var zResp struct {
			Zeroized bool `json:"zeroized"`
		}
		if json.Unmarshal([]byte(zRes.resp.body), &zResp) != nil || !zResp.Zeroized {
			t.Fatalf("G-CODEar FAILED: zeroize answered %d (body: %s), want 200 {\"zeroized\":true}.",
				zRes.resp.status, zRes.resp.body)
		}
	})
}

// computeRootUnderRunDir mirrors cmd/scd/compute.go's own unexported computeRootName constant
// ("compute") — the same cross-package mirroring codeRootUnderRunDir already does for "code".
func computeRootUnderRunDir(runDir string) string { return filepath.Join(runDir, "compute") }

// padWithSparseFile creates one file of size bytes under dir (created if absent) via Truncate rather than
// a real write — the file's LOGICAL size is what services/knowledge's shred walk reads via Stat and
// overwrites via overwriteInWindows (seal_db.go), so creating the fixture costs nothing but the shred
// itself still pays the full size's real write cost (G-CODEas's own point: a slow shred must never make
// openWorkspace wait).
func padWithSparseFile(t *testing.T, dir string, size int64) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, "g-codeas-padding.bin"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := f.Truncate(size); err != nil {
		t.Fatal(err)
	}
}

// TestGCodeAsZeroize is G-CODEas (24CODE-P41, D-18, D-C8) — a SEPARATE Test function, the plain
// bootSealedCodeFixture boot G-CODEae/ag/ah/ai/aj already use (ComputeHalf is UNCONDITIONAL, so no extra
// flag is needed the way G-CODEar's staging half needs one). REVIEWER-authored against the CURRENT,
// unfixed cmd/scd/main.go (actMu is held across the WHOLE shred today, round 23/D-13's own accepted
// span) — RED is expected until D-18 narrows it, because today's openWorkspace call BLOCKS on actMu for
// as long as the padded compute half's own shred takes, not the sub-200ms this gate requires.
func TestGCodeAsZeroize(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	base, token, runDir, stop := bootSealedCodeFixture(t, pub)
	defer stop()

	// The ruling names 256 MiB as a floor ("≥ 256 MiB, so the old span would be measurably slow"), but a
	// direct measurement on THIS box at that size answered in 214.7ms — only 14ms over the 200ms bound,
	// too thin a margin to trust against ordinary disk-speed variance (the opposite failure: a false
	// GREEN on a slightly faster run, at the very state this gate must start RED against). 1 GiB
	// (measured 24CODE-P41's own table: ~774ms at this size) gives a comfortable margin on BOTH sides —
	// solidly over 200ms today (unfixed), and once the fix lands the flag check is O(1) regardless of
	// half size, so the fixed state still answers in single-digit milliseconds.
	const padBytes = 1 << 30
	padWithSparseFile(t, computeRootUnderRunDir(runDir), padBytes)

	grant := auth.Grant{Gate: auth.Zeroize, Payload: []byte("codeas"), Nonce: []byte("n-codeas-1")}
	sig := ed25519.Sign(priv, auth.SigningInput(grant))
	zBody, err := json.Marshal(map[string]any{
		"gate": string(grant.Gate), "payload": grant.Payload, "nonce": grant.Nonce, "sig": sig,
	})
	if err != nil {
		t.Fatal(err)
	}
	zCh := postJSONAsync(base, "/v1/operator/zeroize", token, string(zBody))

	// A fixed 50ms stagger, not a lever: the zeroize request and the workspace request share no
	// synchronization point of their own, so without it the two could race at the TCP accept layer in
	// either direction. 50ms is negligible next to the ~377ms the padded half itself costs.
	time.Sleep(50 * time.Millisecond)

	folder := t.TempDir()
	start := time.Now()
	wsOut, wsErr := postJSON2(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, folder))
	elapsed := time.Since(start)

	if wsErr != nil {
		t.Fatalf("G-CODEas FAILED: POST /v1/code/workspace: %v", wsErr)
	}
	if elapsed > 200*time.Millisecond {
		t.Fatalf("G-CODEas FAILED (24CODE-P41): POST /v1/code/workspace, fired ~50ms after a zeroize over "+
			"a %d-byte padded compute half, took %s to answer (status %d) — want under 200ms. actMu must "+
			"not be held during the compute half under D-18's narrowed span; this call waited for the "+
			"shred the way it would if the pre-D-18 whole-span lock were still in place.",
			padBytes, elapsed, wsOut.status)
	}
	if wsOut.status != 503 {
		t.Fatalf("G-CODEas FAILED (24CODE-P41): a concurrent POST /v1/code/workspace fired while the "+
			"padded compute half's shred was certainly still running (answered in %s), got status %d "+
			"(body: %s), want 503 — the `zeroizing` flag, not the lock, must be what refuses this call.",
			elapsed, wsOut.status, wsOut.body)
	}
	var refusal wireWorkspaceRefusal
	if err := json.Unmarshal([]byte(wsOut.body), &refusal); err != nil || refusal.Refusal != "zeroize-in-progress" {
		t.Fatalf("G-CODEas FAILED: the 503 body is not {error, refusal:\"zeroize-in-progress\"} — got %s.",
			wsOut.body)
	}

	var zRes jsonAsyncResult
	select {
	case zRes = <-zCh:
	case <-time.After(30 * time.Second):
		t.Fatalf("G-CODEas FAILED: zeroize never answered within 30s even over a padded compute half.")
		return
	}
	if zRes.err != nil {
		t.Fatalf("G-CODEas FAILED: /v1/operator/zeroize: %v", zRes.err)
	}
	var zResp struct {
		Zeroized bool `json:"zeroized"`
	}
	if json.Unmarshal([]byte(zRes.resp.body), &zResp) != nil || !zResp.Zeroized {
		t.Fatalf("G-CODEas FAILED: zeroize answered %d (body: %s), want 200 {\"zeroized\":true}.",
			zRes.resp.status, zRes.resp.body)
	}
}

// registerFreshCodeWorkspace opens a brand-new, ordinary workspace — the same self-contained setup
// GCODEm's accept control uses. Registering closes/supersedes whatever session was open before it
// (docs/07: "registering a new folder closes any open session"), which is exactly the interference
// G-CODEp's second subtest needs and the other three subtests use only to start from a known, clean
// state independent of any earlier t.Run.
func registerFreshCodeWorkspace(t *testing.T, base, token string) {
	t.Helper()
	path := t.TempDir()
	body := fmt.Sprintf(`{"path":%q}`, path)
	if cur := currentCodeSession(t, base, token); cur != "" {
		body = fmt.Sprintf(`{"path":%q,"supersedes":%q}`, path, cur)
	}
	out := postJSON(t, base, "/v1/code/workspace", token, body)
	if out.status != 200 {
		t.Fatalf("G-CODEp setup: POST /v1/code/workspace (fresh dir) returned %d, want 200 (body: %s).",
			out.status, out.body)
	}
}

// sseResult is postSSEAsync's channel payload.
type sseResult struct {
	events []sseEvent
	err    error
}

// postSSEAsync starts a streaming POST in the background and delivers its outcome on the returned
// channel instead of calling t.Fatalf directly — t.FailNow (which Fatalf calls) is documented as
// unsafe from a goroutine other than the one running the test. The caller reads the channel and
// reports any error itself, on the test's own goroutine, after doing whatever it needs to do while
// the call is still in flight.
func postSSEAsync(base, path, token, body string) <-chan sseResult {
	ch := make(chan sseResult, 1)
	go func() {
		req, err := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+path, strings.NewReader(body))
		if err != nil {
			ch <- sseResult{err: err}
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		client := &http.Client{Timeout: streamBudget}
		resp, err := client.Do(req) //nolint:gosec // loopback address from .run/address
		if err != nil {
			ch <- sseResult{err: err}
			return
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		ch <- sseResult{events: parseSSE(string(raw))}
	}()
	return ch
}

// jsonAsyncResult is postJSONAsync's channel payload — same non-fatal-off-goroutine reasoning as
// postSSEAsync, for a plain (non-streaming) POST the caller needs to race against a second,
// synchronous call (G-CODEq, 24CODE-P12).
type jsonAsyncResult struct {
	resp jsonResp
	err  error
}

func postJSONAsync(base, path, token, body string) <-chan jsonAsyncResult {
	ch := make(chan jsonAsyncResult, 1)
	go func() {
		req, err := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+path, strings.NewReader(body))
		if err != nil {
			ch <- jsonAsyncResult{err: err}
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req) //nolint:gosec // loopback address from .run/address
		if err != nil {
			ch <- jsonAsyncResult{err: err}
			return
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		ch <- jsonAsyncResult{resp: jsonResp{status: resp.StatusCode, body: string(b)}}
	}()
	return ch
}

func parseSSE(raw string) []sseEvent {
	var events []sseEvent
	var name string
	var data []string
	flush := func() {
		if name == "" && len(data) == 0 {
			return
		}
		events = append(events, sseEvent{name: name, data: strings.Join(data, "\n")})
		name, data = "", nil
	}
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		if line == "" {
			flush()
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue
		}
		field, val, _ := strings.Cut(line, ":")
		val = strings.TrimPrefix(val, " ")
		switch field {
		case "event":
			name = val
		case "data":
			data = append(data, val)
		}
	}
	flush()
	return events
}

func eventsNamed(events []sseEvent, name string) []sseEvent {
	var out []sseEvent
	for _, ev := range events {
		if ev.name == name {
			out = append(out, ev)
		}
	}
	return out
}

func asJSONObject(s string) (map[string]json.RawMessage, bool) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(strings.TrimSpace(s)), &m); err != nil {
		return nil, false
	}
	return m, true
}

func summarize(events []sseEvent) string {
	names := make([]string, 0, len(events))
	for _, ev := range events {
		names = append(names, ev.name)
	}
	if len(names) == 0 {
		return "(no SSE events — the response was not an event-stream)"
	}
	return "[" + strings.Join(names, " ") + "]"
}

// bootFixtureBinary clones HEAD, `just run`s it WITH SCD_BUILD_TAGS=gate, and returns the base URL,
// per-run token, and the clone directory (G-CODEm's app-root case: `scripts/run.sh` builds the fixture
// binary to `<clone>/.run.bin.scd`, a bare Go binary with no `.app` wrapper, so the clone directory
// itself is "the directory that holds the executable", docs/07's fallback leg). A clean clone, not the
// working tree (gates/D0/g01_clean_clone_test.go idiom).
func bootFixtureBinary(t *testing.T) (base, token, clone string) {
	t.Helper()
	root := repoRoot(t)
	clone = filepath.Join(t.TempDir(), "clone")
	if out, err := runIn(t, root, nil, "git", "clone", "--quiet", "--no-hardlinks", root, clone); err != nil {
		t.Fatalf("code: git clone failed: %v\n%s", err, out)
	}
	env := append(os.Environ(), "SCD_BUILD_TAGS=gate")
	if out, err := runInTimeout(t, clone, env, bootBudget, "just", "run"); err != nil {
		t.Fatalf("code: `just run` (SCD_BUILD_TAGS=gate) did not succeed from a clean clone within %s.\n"+
			"Until the code path builds under it, this is correctly RED.\n%s", bootBudget, out)
	}
	t.Cleanup(func() { _, _ = runIn(t, clone, nil, "just", "run-stop") })

	base = strings.TrimSpace(readRunFile(t, clone, "address"))
	if base == "" {
		t.Fatal("code: .run/address is empty after `just run`.")
	}
	token = strings.TrimSpace(readRunFile(t, clone, "token"))
	if token == "" {
		t.Fatal("code: .run/token missing/empty after `just run`.")
	}
	return base, token, clone
}

func readRunFile(t *testing.T, clone, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(clone, ".run", name))
	if err != nil {
		t.Fatalf("code: .run/%s missing after `just run` (%v).", name, err)
	}
	return string(b)
}

func runIn(t *testing.T, dir string, env []string, name string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if env != nil {
		cmd.Env = env
	}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func runInTimeout(t *testing.T, dir string, env []string, budget time.Duration, name string, args ...string) (string, error) {
	t.Helper()
	type res struct {
		out string
		err error
	}
	done := make(chan res, 1)
	go func() {
		out, err := runIn(t, dir, env, name, args...)
		done <- res{out, err}
	}()
	select {
	case r := <-done:
		return r.out, r.err
	case <-time.After(budget):
		return "", fmt.Errorf("timed out after %s", budget)
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("code: could not find repo root (no go.mod above the test dir).")
		}
		dir = parent
	}
}
