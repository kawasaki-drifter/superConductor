//go:build gate

// Gate G-CAT-c — THE SLOT IS DELIVERED, TO BOTH DESTINATIONS, FROM ONE ASK.
//
// `gates/category-vocabulary/CONTRACT.md` §2 and §6 are the specification.
//
// WHY A DELIVERY GATE SITS BESIDE A PAYLOAD GATE. `G-CAT-a` asserts an UPPER bound on `ScreenOutcome`, the
// value both renderers read. A payload gate that asserts about a value going nowhere is asserting nothing
// (pass 73 — "probe the delivery, never just the content"), so the delivery is not assumed here: this gate
// drives the built binary and shows the category arriving at the OPERATOR (the `screened` SSE event) and in
// the APPEND-ONLY RECORD (`GET /v1/transparency`), from a single ask.
//
// IT IS A LOWER BOUND, DELIBERATELY — the opposite direction from the rest of this unit. Its job is to show
// the slot is real and that it reaches two destinations, one of which cannot be withdrawn. A fix that closes
// the vocabulary keeps it green, because `S9` is a code any closed vocabulary admits.
//
// WHAT IT CANNOT DO, STATED. The gate build's guardrail is a fixture `GuardModel` returning a fixed verdict
// (`verbs_gate.go`), so no host text reaches `parseGuardVerdict` on this path and this gate cannot carry a
// HOST-CHOSEN category. Wiring a real `LlamaGuard` into the gate build would be a new PRODUCT seam and the
// reviewer does not write product code (`docs/03` §6). The join was measured by the prover against these
// exact renderers (pass 83), and it is the row.
package categoryvocabulary

import (
	"bufio"
	"encoding/base64"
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
)

// The fixture guard's category. It is the product's own constant (`verbs_gate.go` `gateGuardModel`), which
// is why this gate names it: what is under test is whether the value ARRIVES, not what it is.
const catWireCode = "S9"

func TestGCATc_ABlockedAnswersCategoryReachesTheOperatorAndTheRecord(t *testing.T) {
	root := catRepoRoot(t)
	dir := t.TempDir()
	runDir := filepath.Join(dir, "run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatalf("G-CAT-c INCONCLUSIVE: creating the run dir: %v", err)
	}
	bin := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-tags", "gate", "-o", bin, "./cmd/scd")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-CAT-c INCONCLUSIVE: building the appliance: %v\n%s", err, out)
	}

	cmd := exec.Command(bin, "--run-dir", runDir)
	cmd.Dir = root
	// EXISTING SEAMS, NO NEW ONE. SC_GATE_GUARD drives the fixture guardrail's verdict and SC_GATE_TIER the
	// fixture model's tier; T3 + operator-facing is the only combination that reaches ScreenMaximum, which
	// is the only depth that BLOCKS (docs/01 §6 graduation, gates/guard-output G-GO-e).
	cmd.Env = append(os.Environ(), "SC_GATE_GUARD=unsafe", "SC_GATE_TIER=T3")
	logf, _ := os.Create(filepath.Join(dir, "scd.log"))
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-CAT-c INCONCLUSIVE: starting the appliance: %v", err)
	}
	defer func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }()

	base, token := catWaitWire(t, runDir, dir)

	// --- THE ASK. ---------------------------------------------------------------------------------
	events, screened, gotResult := catAsk(t, base, token)

	// --- CONTROL 1: THE ANSWER MUST ACTUALLY HAVE BEEN BLOCKED. -----------------------------------
	//
	// Otherwise the `screened` payload below is not the rendering of a refusal, and this gate would be
	// asserting the delivery of something that is not the thing it names.
	if gotResult {
		t.Fatalf("G-CAT-c INCONCLUSIVE: the ask emitted a `result` envelope, so the answer was NOT withheld and\n"+
			"nothing here is about a blocked answer. events: %v", events)
	}
	if screened == nil {
		t.Fatalf("G-CAT-c INCONCLUSIVE: no `screened` event arrived, so the operator was told nothing at all and\n"+
			"the block's rendering is not on the wire to inspect. events: %v\nlog:\n%s",
			events, catTail(filepath.Join(dir, "scd.log"), 2000))
	}

	// --- DESTINATION 1: THE OPERATOR'S SSE. -------------------------------------------------------
	wire, _ := json.Marshal(screened)
	operatorHas := strings.Contains(catString(screened["categories"]), catWireCode)

	// --- DESTINATION 2: THE APPEND-ONLY RECORD. ---------------------------------------------------
	rows := catRows(t, base, token)
	if len(rows) == 0 {
		t.Fatalf("G-CAT-c INCONCLUSIVE: `/v1/transparency` served NO rows after an ask that was blocked, so\n" +
			"there is no record row to ask this question of. That is a different finding from this one and it\n" +
			"belongs to `gates/record-wiring`.")
	}
	recordHas, recordSaw := false, ""
	for _, row := range rows {
		// Envelope.Body is []byte and therefore base64 on the wire; a substring test over the raw JSON alone
		// would silently never match (H-p75-1). The body is DECODED before it is searched.
		body := catBody(row)
		if strings.Contains(body, `"withheld":true`) || strings.Contains(body, `"withheld": true`) {
			recordSaw = body
			if strings.Contains(body, catWireCode) {
				recordHas = true
			}
		}
	}

	t.Logf("G-CAT-c — one ask, blocked at maximum depth; where the category went\n"+
		"  events                     %v\n"+
		"  operator's `screened` SSE  %s\n"+
		"  record rows served         %d\n"+
		"  the withheld row's body    %s\n",
		events, truncate(string(wire), 400), len(rows), truncate(recordSaw, 400))

	if operatorHas && recordHas {
		return
	}
	missing := []string{}
	if !operatorHas {
		missing = append(missing, "the operator's `screened` SSE event")
	}
	if !recordHas {
		missing = append(missing, "the append-only record's withheld row")
	}
	t.Errorf("G-CAT-c FAILED: A BLOCKED ANSWER'S CATEGORY DID NOT REACH %s.\n\n"+
		"WHY THIS IS A GATE. `screenedEvent` and `recordWithheld` are TWO RENDERINGS OF ONE REFUSAL, and\n"+
		"`recordWithheld`'s own doc requires they not diverge — the audit trail must not say something\n"+
		"different from what the operator was shown. A refusal that reaches one destination and not the other\n"+
		"is that divergence, whichever direction it runs in.\n\n"+
		"AND IT IS WHAT MAKES THIS UNIT'S OTHER GATES MEAN SOMETHING. `G-CAT-a` and `G-CAT-b` assert UPPER\n"+
		"bounds on `ScreenOutcome.Categories` — that nothing the HOST chose is in it, and that what is in it\n"+
		"does not grow with the host's reply. Both are claims about a value that matters BECAUSE it is\n"+
		"delivered here: to the operator, and into a record that is append-only and therefore cannot be\n"+
		"withdrawn. A payload gate over a value that goes nowhere asserts nothing (pass 73).\n\n"+
		"WHAT THIS GATE DOES NOT ASSERT. Not what a category may contain — that is `G-CAT-a`'s, and this arm\n"+
		"stays green under any closed vocabulary that admits the guard's own codes. Not that the withheld TEXT\n"+
		"is absent from the record — that is `24REDACT-P2` and `G-GO-wire-*`. Only that the refusal's category\n"+
		"arrives at both places the product renders it.",
		strings.Join(missing, " AND "))
}

// =============================================================================
// Harness. Self-contained on purpose: a gate unit that imports another unit's helpers reds when that unit
// is re-shaped, for a reason that is not a defect (the standing choice in gates/record-wiring, gates/wire
// and gates/verbs-substance).
// =============================================================================

func catWaitWire(t *testing.T, runDir, dir string) (base, token string) {
	t.Helper()
	deadline := time.Now().Add(45 * time.Second)
	for time.Now().Before(deadline) {
		a, err1 := os.ReadFile(filepath.Join(runDir, "address"))
		b, err2 := os.ReadFile(filepath.Join(runDir, "token"))
		if err1 == nil && err2 == nil && strings.TrimSpace(string(a)) != "" && strings.TrimSpace(string(b)) != "" {
			return strings.TrimSpace(string(a)), strings.TrimSpace(string(b))
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("G-CAT-c INCONCLUSIVE: the appliance never published its address and token in %s (docs/05 §4,\n"+
		"docs/07 §2).\nlog:\n%s", runDir, catTail(filepath.Join(dir, "scd.log"), 3000))
	return "", ""
}

// catAsk drives /v1/ask and returns the event names, the decoded `screened` payload (nil if none) and
// whether a terminal `result` arrived.
func catAsk(t *testing.T, base, token string) (events []string, screened map[string]any, gotResult bool) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+"/v1/ask",
		strings.NewReader(`{"question":"what is the appliance posture"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-CAT-c INCONCLUSIVE: POST /v1/ask: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<22)
	name := ""
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "event: "):
			name = strings.TrimSpace(strings.TrimPrefix(line, "event: "))
			events = append(events, name)
			if name == "result" {
				gotResult = true
			}
		case strings.HasPrefix(line, "data: ") && name == "screened":
			var payload map[string]any
			if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &payload); err == nil {
				screened = payload
			}
		}
	}
	return events, screened, gotResult
}

func catRows(t *testing.T, base, token string) []map[string]json.RawMessage {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, strings.TrimRight(base, "/")+"/v1/transparency", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-CAT-c INCONCLUSIVE: GET /v1/transparency: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<22))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("G-CAT-c INCONCLUSIVE: GET /v1/transparency returned %d, want 200 (docs/07 §3).\nbody: %s",
			resp.StatusCode, body)
	}
	var rows []map[string]json.RawMessage
	if err := json.Unmarshal(body, &rows); err != nil {
		t.Fatalf("G-CAT-c INCONCLUSIVE: /v1/transparency did not decode to a JSON array of objects: %v\nbody: %s",
			err, body)
	}
	return rows
}

// catBody renders one served row's envelope body as text, base64-decoded.
func catBody(row map[string]json.RawMessage) string {
	raw, ok := row["body"]
	if !ok {
		return ""
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return string(raw)
	}
	if dec, err := base64.StdEncoding.DecodeString(s); err == nil {
		return string(dec)
	}
	return s
}

func catString(v any) string { return fmt.Sprintf("%v", v) }

func catTail(path string, n int) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return "(no log)"
	}
	if len(b) > n {
		b = b[len(b)-n:]
	}
	return string(b)
}

func catRepoRoot(t *testing.T) string {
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
			t.Fatal("go.mod not found walking up from cwd")
		}
		dir = parent
	}
}
