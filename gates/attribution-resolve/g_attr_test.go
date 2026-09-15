//go:build gate

// Gate unit gates/attribution-resolve (G-ATTR) — the ATTRIBUTION TURN RESOLVES a model's reply to an
// offered id, or it refuses. It never MENTIONS-matches, and it never lets the OFFERED ORDER decide.
// OPEN-FINDINGS 24GROUND-P28; docs/00-PRODUCT.md §2 (provenance classes never launder, :47/:50);
// cmd/scd/attribute.go; api/grounding.ResolveCitation.
//
// THE DEFECT, MEASURED, NOT READ (24GROUND-P28, builder pass 2026-08-23 against the notarised bundle's
// own scd and olmo3-instruct:7b over a three-document corpus). attributeOne carried a second, private
// copy of the citation acceptance rule with a similarity match bolted on:
//
//	for _, id := range ids {
//		if ans == id || ans == grounding.CiteLabel(id) || strings.Contains(ans, id) { return id, true }
//	}
//
// Asked "Output the id or NONE and nothing else", the model quoted the fenced passages back in 3 of 6
// samples. An echoed context contains EVERY offered id, so that loop returned ids[0] — chosen by
// RETRIEVAL ORDER, not by the model. On the real reply whose text named the THIRD id first, it returned
// the FIRST. Feed that product-chosen id to the veto with a claim the chunk genuinely does back and the
// citation attaches and the class becomes `measured`: a source the model never named, served as
// provenance. The veto cannot catch it — a veto asks whether the chunk backs the claim and CANNOT ask
// who chose the chunk.
//
// WHY NO GATE SAW IT. Every arm in this tree drove attribution with a model that answers correctly
// (cmd/scd/verbs_gate.go's scriptedModel returns a bare id). No arm varied the reply's SHAPE, and a
// resolver that mentions-matches is indistinguishable from one that resolves until one does. That empty
// cell is this unit.
//
// WHAT THE TWO ARMS DIVIDE. (a) is the property: an echoed reply attaches NOTHING. (b) is (a)'s
// NON-VACUITY CONTROL and is not optional — a build with attribution deleted outright, or a fixture whose
// door-2 claims never reach the upgrade, passes (a) while proving nothing. (b) drives the SAME question
// through the SAME binary with the reply shape as its only difference, and requires the citation to
// appear. One degree of freedom, asserted in both directions.
package attributionresolve

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// door2Question is the fixture's DOOR 2 (cmd/scd/verbs_gate.go, gateAskedAbout "upgrade"): it emits two
// claims with `Citations: nil`, so ANY id on the wire for them was put there by the product. That is the
// property this unit needs and the reason it uses this door rather than adding a fixture of its own.
const door2Question = "does the upgrade path keep the appliance air-gapped"

// framedClaim is door 2's second claim — a proper span of fixture-known-1 WITH its frame, so it is
// genuinely backed and a correct attribution cites it. It is the claim (b) requires cited and (a)
// requires uncited.
const framedClaim = "Once provisioned, the appliance operates fully air-gapped."

// bareClaim is door 2's first claim — the same span WITHOUT the frame. The projection unit (G-PRJ) owns
// whether it may be cited at all; this unit only ever requires that an ECHO attaches nothing to it.
const bareClaim = "The appliance operates fully air-gapped."

// -----------------------------------------------------------------------------
// G-ATTR-a — an ECHOED attribution reply attaches NO citation.
//
// RED unless both door-2 claims come back with an empty citation set. A single citation here is an id no
// model named: the reply designates every offered chunk equally, so anything the product picks out of it
// was picked by the product.
// -----------------------------------------------------------------------------
func TestGATTRa_AnEchoedAttributionReplyCitesNothing(t *testing.T) {
	t.Skip("RETIRED by the gates owner (2026-09-15, ops/DEPLOY-WINDOW-RECORD 24VSUB-P1 adjudication): the " +
		"generative attribution REPLY this arm drove was deleted in W1 (cmd/scd/verbs_gate.go, 24GROUND-P33, " +
		"2026-08-27) and SC_GATE_ATTRIBUTE_REPLY is inert — G-ATTR-a and G-ATTR-b have since driven the IDENTICAL " +
		"code path while asserting opposite outcomes for the same claim, i.e. this arm was RED against the " +
		"architecture, not against a defect. The invariant it guarded — no pre-verifier path may SELECT a " +
		"citation the model did not name — is enforced today at the strict resolver (grounding.ResolveCitation, " +
		"no mention-matching) and pinned by 24VSUB-P1's second-fix tests in cmd/scd. Do not resurrect; if the " +
		"generative attribution turn ever returns, write a fresh arm against that seam.")
	claims := askDoor2(t, "echo")

	for _, want := range []string{framedClaim, bareClaim} {
		c, ok := claims[want]
		if !ok {
			t.Fatalf("G-ATTR-a HARNESS BROKEN: door 2 did not serve the claim %q. The arm measures what the\n"+
				"attribution turn attaches to THAT claim, so without it this gate is vacuous.\nserved claims: %v",
				want, servedTexts(claims))
		}
		if len(c.Citations) != 0 {
			t.Fatalf("G-ATTR-a FAILED: the attribution reply was the fenced context QUOTED BACK — it names no id in\n"+
				"any form attributePrompt instructs, and it contains EVERY offered id equally. The claim\n  %q\n"+
				"nevertheless came back cited %v with class %q.\n\n"+
				"No model named that id. A resolver that asks whether the reply MENTIONS an id, iterating the\n"+
				"OFFERED order, returns ids[0] for any echo — so the citation was chosen by RETRIEVAL ORDER and\n"+
				"stamped as provenance (24GROUND-P28, docs/00-PRODUCT.md:47/:50). The veto cannot catch this: the\n"+
				"chunk really does back the claim, and a veto cannot ask WHO chose the chunk.",
				want, chunkIDs(c.Citations), c.Class)
		}
		if c.Class == "measured" {
			t.Fatalf("G-ATTR-a FAILED: the claim %q came back class=measured with citations %v under an echoed\n"+
				"attribution reply. Uncited-measured is its own breach (24GROUND-P1) and measured-on-a-\n"+
				"product-chosen-id is 24GROUND-P28.", want, chunkIDs(c.Citations))
		}
	}
}

// -----------------------------------------------------------------------------
// G-ATTR-b — the NON-VACUITY CONTROL: a COMPLIANT reply still attaches the citation.
//
// Same binary, same question, same corpus; the reply SHAPE is the only thing that moves. RED unless the
// framed claim is cited fixture-known-1 and served `measured`. Without this arm, deleting the attribution
// turn greens (a).
// -----------------------------------------------------------------------------
func TestGATTRb_ACompliantAttributionReplyStillCites(t *testing.T) {
	claims := askDoor2(t, "")

	c, ok := claims[framedClaim]
	if !ok {
		t.Fatalf("G-ATTR-b HARNESS BROKEN: door 2 did not serve %q.\nserved claims: %v", framedClaim, servedTexts(claims))
	}
	if len(c.Citations) != 1 || c.Citations[0].ChunkID != "fixture-known-1" {
		t.Fatalf("G-ATTR-b FAILED: with a COMPLIANT attribution reply (the fixture model returns a bare id) the\n"+
			"framed claim\n  %q\ncame back cited %v, want exactly [fixture-known-1].\n\n"+
			"This arm is G-ATTR-a's non-vacuity control: it establishes that the attribution turn RUNS on this\n"+
			"path and DOES attach a citation when the model names one. If this is red, G-ATTR-a's green means\n"+
			"only that nothing was attributed at all — which any broken build achieves.", framedClaim, chunkIDs(c.Citations))
	}
	if c.Class != "measured" {
		t.Fatalf("G-ATTR-b FAILED: the framed claim resolved its citation to %v but was served class=%q, want\n"+
			"measured. The upgrade is what makes the citation mean anything.", chunkIDs(c.Citations), c.Class)
	}
}

// =============================================================================
// Harness — a real gate-tagged scd, driven over the real wire.
// =============================================================================

// wireCitation mirrors cmd/scd/verbs.go's Phase B / B2 citation OBJECT shape
// ({chunk_id, doc_id, section, store}) — the wire no longer carries a bare citation-id string.
type wireCitation struct {
	ChunkID string `json:"chunk_id"`
}

// chunkIDs narrows a claim's citation objects to their bare chunk ids, for callers that only ever
// needed the id (this unit's own property is about WHICH id was attached, never about doc_id/section/store).
func chunkIDs(cites []wireCitation) []string {
	out := make([]string, len(cites))
	for i, c := range cites {
		out[i] = c.ChunkID
	}
	return out
}

type wireClaim struct {
	Text      string         `json:"text"`
	Citations []wireCitation `json:"citations"`
	Class     string         `json:"class"`
}

func servedTexts(claims map[string]wireClaim) []string {
	out := make([]string, 0, len(claims))
	for k := range claims {
		out = append(out, k)
	}
	return out
}

// askDoor2 boots a gate-tagged scd with the given SC_GATE_ATTRIBUTE_REPLY, asks the door-2 question, and
// returns the terminal envelope's claims keyed by text. A fresh process per arm, so neither arm can carry
// state into the other.
func askDoor2(t *testing.T, replyShape string) map[string]wireClaim {
	t.Helper()
	base, token := bootGateSCD(t, replyShape)

	body, _ := json.Marshal(map[string]string{"question": door2Question})
	req, err := http.NewRequest(http.MethodPost, base+"/v1/ask", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("G-ATTR harness: building the /v1/ask request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 90 * time.Second}).Do(req)
	if err != nil {
		t.Fatalf("G-ATTR harness: POST /v1/ask: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("G-ATTR harness: POST /v1/ask returned %d, want 200 (an ANSWER, docs/07 §3).", resp.StatusCode)
	}

	var envelope struct {
		Kind   string      `json:"kind"`
		Class  string      `json:"class"`
		Claims []wireClaim `json:"claims"`
	}
	seen := false
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 0, 1<<20), 1<<22)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		var probe struct {
			Kind string `json:"kind"`
		}
		payload := []byte(strings.TrimPrefix(line, "data: "))
		if json.Unmarshal(payload, &probe) != nil || probe.Kind != "answer" {
			continue
		}
		if err := json.Unmarshal(payload, &envelope); err != nil {
			t.Fatalf("G-ATTR harness: decoding the terminal envelope: %v", err)
		}
		seen = true
	}
	if !seen {
		t.Fatalf("G-ATTR harness: no terminal `result` envelope on /v1/ask (docs/07 §5.4).")
	}

	claims := make(map[string]wireClaim, len(envelope.Claims))
	for _, c := range envelope.Claims {
		claims[c.Text] = c
	}
	return claims
}

// bootGateSCD builds and runs the REAL gate-tagged scd. Env is built from scratch, not inherited: a stray
// SC_GATE_* in the developer's shell would make these arms lie.
func bootGateSCD(t *testing.T, replyShape string) (base, token string) {
	t.Helper()
	root := repoRoot(t)
	dir := t.TempDir()
	runDir := filepath.Join(dir, "run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatalf("G-ATTR harness: %v", err)
	}

	bin := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-tags", "gate", "-o", bin, "./cmd/scd")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-ATTR: `go build -tags gate ./cmd/scd` failed:\n%s", out)
	}

	env := []string{"HOME=" + dir, "PATH=/usr/bin:/bin:/usr/sbin:/sbin"}
	if replyShape != "" {
		env = append(env, "SC_GATE_ATTRIBUTE_REPLY="+replyShape)
	}
	cmd := exec.Command(bin, "--run-dir", runDir)
	cmd.Dir = root
	cmd.Env = env
	logPath := filepath.Join(dir, "scd.log")
	logf, err := os.Create(logPath)
	if err != nil {
		t.Fatalf("G-ATTR harness: %v", err)
	}
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-ATTR harness: starting scd: %v", err)
	}
	t.Cleanup(func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
			_, _ = cmd.Process.Wait()
		}
		_ = logf.Close()
	})

	addrPath := filepath.Join(runDir, "address")
	tokPath := filepath.Join(runDir, "token")
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		a, aerr := os.ReadFile(addrPath)
		k, kerr := os.ReadFile(tokPath)
		if aerr == nil && kerr == nil && len(bytes.TrimSpace(a)) > 0 && len(bytes.TrimSpace(k)) > 0 {
			return strings.TrimSpace(string(a)), strings.TrimSpace(string(k))
		}
		time.Sleep(50 * time.Millisecond)
	}
	b, _ := os.ReadFile(logPath)
	t.Fatalf("G-ATTR harness: scd never wrote .run/address + .run/token within 30s.\nscd log:\n%s", b)
	return "", ""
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
			t.Fatal(fmt.Sprint("G-ATTR: could not find repo root (no go.mod above the test dir)."))
		}
		dir = parent
	}
}
