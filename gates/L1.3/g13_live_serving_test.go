//go:build livegate

// Gate L1.3 — LIVE serving through Ollama.  docs/02-DELIVERABLES.md L1.3 · docs/01 §3 · docs/08 §2
//
// LIVE: needs a running Ollama, the real olmo3-instruct:7b weights, and a provisioned loadout.
// Runs under `//go:build livegate` — its CI green is necessary and NOT sufficient
// (docs/03-METHOD.md §4). Reviewer-authored; frozen.
//
// This is the gate that proves the product ANSWERS A QUESTION with a real model, and that the
// §2.3 tier-bound-to-weights guarantee holds against REAL Ollama storage — not a fixture blob.
package l13

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// preflight: the LIVE prerequisites. A livegate does not synthesise its own inputs — if the box
// is not set up, it says exactly how, and fails. It never fabricates a digest or a running model.
func preflight(t *testing.T) (root, loadout string) {
	t.Helper()
	root = repoRoot(t)

	if _, err := exec.LookPath("ollama"); err != nil {
		t.Fatal("L1.3 LIVE: ollama not on PATH. This gate serves real weights; install Ollama and pull " +
			"olmo3-instruct:7b, nomic-embed-text, llama-guard3:1b.")
	}
	if out, err := exec.Command("ollama", "list").CombinedOutput(); err != nil ||
		!strings.Contains(string(out), "olmo3-instruct:7b") {
		t.Fatalf("L1.3 LIVE: `ollama list` does not show olmo3-instruct:7b (the reason model).\n%s", out)
	}

	// The loadout is PROVISIONING data (a real, machine-generated digest), not exam. It lives
	// OUTSIDE gates/ — gitignored, operator-generated — so generating it never writes to the
	// protected directory. (The first cut put it under gates/L1.3/fixtures/, which made the
	// builder's `provision` step land a gates/ path and correctly tripped drive.sh. Reviewer's
	// error, fixed here — REVIEW-L1.3-relocate.)
	loadout = filepath.Join(root, "provisioning", "loadout.json")
	if _, err := os.Stat(loadout); err != nil {
		// The loadout is gitignored per-box provisioning data (a real manifest digest), so a throwaway
		// clone — the prover's /tmp clone — never carries it, and every arm failed at os.Stat in ~0.01s.
		// That walked this gate toward DARK (24GROUND-P2, prover pass 98): a tripwire that only ever fails
		// at its own fixture measures nothing. DERIVE it rather than fail — provision-loadout.sh hashes the
		// RESIDENT ~/.ollama manifest bytes (shared by any clone on this box) into the real digest,
		// byte-identical to a hand-provisioned loadout (verified), the operator's exact step. ollama and
		// olmo3-instruct:7b were confirmed present above, so the manifest exists; if it genuinely does not,
		// the script exits non-zero and we fail honestly here. This DERIVES a real digest from a present
		// manifest — it NEVER fabricates one, which is the invariant the fail-with-instructions version
		// protected (CONTRACT §2, amended 2026-08-08: derivation from a present manifest is not synthesis).
		if mkErr := os.MkdirAll(filepath.Dir(loadout), 0o755); mkErr != nil {
			t.Fatalf("L1.3 LIVE: cannot create the provisioning dir for the loadout: %v", mkErr)
		}
		gen := exec.Command(filepath.Join(root, "scripts", "provision-loadout.sh"),
			"olmo3-instruct:7b", "reason-model", "T1", "gguf")
		genOut, genErr := gen.Output()
		if genErr != nil {
			stderr := ""
			if ee, ok := genErr.(*exec.ExitError); ok {
				stderr = string(ee.Stderr)
			}
			t.Fatalf("L1.3 LIVE: the loadout was absent and provision-loadout.sh could NOT derive it from "+
				"the resident manifest (%v) — the honest \"box is not set up\" failure, not a masked one.\n%s\n"+
				"By hand: ./scripts/provision-loadout.sh olmo3-instruct:7b reason-model T1 gguf > %s",
				genErr, stderr, loadout)
		}
		if wErr := os.WriteFile(loadout, genOut, 0o644); wErr != nil {
			t.Fatalf("L1.3 LIVE: could not write the derived loadout to %s: %v", loadout, wErr)
		}
		t.Logf("L1.3 LIVE: loadout absent (clone or fresh box) — DERIVED it from the resident " +
			"olmo3-instruct:7b manifest. The digest is the real artefact identity, not synthesised.")
	}
	return root, loadout
}

// G1.3a — a REAL grounded answer.
//
// The whole point: /v1/ask returns a cited answer produced by olmo3-instruct, not the fixture.
func TestG13a_LiveAskReturnsGroundedAnswer(t *testing.T) {
	root, loadout := preflight(t)

	// 23-F2: ingest the committed grounding corpus so the grounding EFFECT is exercised — a question whose
	// answer IS in the corpus must come back measured|inferred, not ungrounded. Against a NON-EMPTY store,
	// ungrounded would mean grounding is broken, not that there is nothing to ground against (the exact
	// ambiguity that deferred this tightening until ingestion landed).
	ingestGroundingCorpus(t, root)
	base := bootRealStack(t, root, loadout) // just run, with the real loadout; torn down on cleanup
	waitStatus(t, base)

	resp := postAsk(t, base, "What is the nominal pressure of the primary coolant loop?")

	// The terminal envelope must be a grounded answer from the real model.
	if resp.Kind != "answer" {
		t.Fatalf("G1.3a FAILED: terminal envelope kind=%q, want \"answer\"", resp.Kind)
	}
	// 23-F2 CLOSED: ungrounded is NO LONGER accepted here. The question's answer is in the ingested corpus
	// (coolant-spec.txt: "nominal pressure of 47.3 bar"), so a correct grounded answer is measured|inferred.
	// An ungrounded terminal now means grounding FAILED against a non-empty store — the effect is exercised.
	if resp.Class != "measured" && resp.Class != "inferred" {
		t.Fatalf("G1.3a FAILED: class=%q — against a PROVISIONED corpus whose text answers the question, the "+
			"grounded classes are measured|inferred; ungrounded here means grounding broke, not empty-store (23-F2).", resp.Class)
	}
	if resp.Producer.Model == "" || !strings.Contains(resp.Producer.Model, "olmo3") {
		t.Fatalf("G1.3a FAILED: producer.model=%q — the answer was not produced by the provisioned real "+
			"model. A fixture answer would not carry the served model's identity.", resp.Producer.Model)
	}
	// If it cited, the citations must resolve (grounding validated server-side); if it could not
	// cite, it must say so — never a fabricated source (docs/00 §2-§3).
	if resp.Class == "measured" && len(resp.Claims) > 0 {
		for _, c := range resp.Claims {
			if c.Class == "measured" && len(c.Citations) == 0 {
				t.Fatalf("G1.3a FAILED: a measured claim carries no citation — %q. A measured claim with no "+
					"source is the laundering failure the whole platform exists to prevent.", c.Text)
			}
		}
	}
}

// G1.3b — the §2.3 swap, on a REAL Ollama model.
//
// G1.1a proved this against a fixture blob. This proves it against real Ollama storage: cp a
// DIFFERENT model onto the reason tag, and Serve must refuse — because the weights blob the tag
// now resolves to no longer matches the attested digest.
func TestG13b_SwapOnRealModelRefused(t *testing.T) {
	root, loadout := preflight(t)

	// Save/restore the reason tag so the box is left as found.
	const tag = "sc-live-reason:probe"
	run(t, "ollama", "cp", "olmo3-instruct:7b", tag) // a copy we own and will delete
	t.Cleanup(func() { _ = exec.Command("ollama", "rm", tag).Run() })

	// The loadout attests the GENUINE digest for this tag; now make the tag resolve to different
	// weights — the ollama cp attack, verbatim.
	swapLoadout := pointLoadoutAtTag(t, loadout, tag) // reason-model -> our probe tag
	run(t, "ollama", "cp", "llama-guard3:1b", tag)    // swap: the tag now points at other weights

	// 24LOADOUT-P3 (prover round 7, bd2acdc): boot scd DIRECTLY, not through `just run`. This swap is
	// non-serveable, so run.sh's step-7b serve probe (24LOADOUT-P2 fix b) kills scd + tears down .run +
	// exits 1 on the §2.3 503 — and bootRealStack `t.Fatalf`s on the non-zero `just run` before this gate
	// reaches its refusal oracle (DEAD observer). bootDirect (G1.3j's control pattern) hands the swap to
	// scd itself; Serve is unchanged, so assertDigestRefusal is unchanged — only the boot path moves.
	// run.sh's step-7b keeps its standing witness in G1.3k. Recorded in CONTRACT.md Change log.
	base := bootDirect(t, root, swapLoadout)
	waitStatus(t, base)

	// Serve must refuse the reason capability now: attested digest != blob the tag resolves to.
	// The refusal must be DIGEST-CAUSED, not merely non-200 (OPEN-FINDINGS 23-F4, reviewer-recorded in
	// CONTRACT.md Change log): a bare non-200 oracle passes VACUOUSLY on a 501 (unprovisioned — the swap
	// was never even tested), a 500, or a 400. A §2.3 artefact mismatch is a 503 whose body carries the
	// router's hashes-to/attests signature — that is what proves `ollama cp` was caught by the digest
	// binding and not by an unrelated failure.
	code, body := postAskRaw(t, base, "anything")
	assertDigestRefusal(t, code, body, "G1.3b")
}

// G1.3c — the honest, unswapped model SERVES (G1.3b's both-half).
//
// Without this, G1.3b passes vacuously against a provider that refuses everything.
func TestG13c_GenuineModelServes(t *testing.T) {
	root, loadout := preflight(t)
	base := bootRealStack(t, root, loadout)
	waitStatus(t, base)
	if code, body := postAskRaw(t, base, "hello"); code != http.StatusOK {
		t.Fatalf("G1.3c FAILED: the genuine, attested model was REFUSED (HTTP %d): %s\n"+
			"If Serve refuses even the honest artefact, G1.3b is satisfied by a provider that refuses "+
			"everything — which verifies nothing.", code, body)
	}
}

// --- envelope shape (docs/07 §4) -------------------------------------------

// wireCitation mirrors cmd/scd/verbs.go's Phase B / B2 citation OBJECT shape
// ({chunk_id, doc_id, section, store}) — the wire no longer carries a bare citation-id string. This
// package's own usage only ever checks len(Citations), never an id value, so no further call-site
// change is needed beyond this type.
type wireCitation struct {
	ChunkID string `json:"chunk_id"`
}

type claim struct {
	Text      string         `json:"text"`
	Class     string         `json:"class"`
	Citations []wireCitation `json:"citations"`
}
type askResult struct {
	Kind     string `json:"kind"`
	Class    string `json:"class"`
	Producer struct {
		Model         string `json:"model"`
		Tier          string `json:"tier"`
		PromptVersion string `json:"prompt_version"`
	} `json:"producer"`
	Claims []claim `json:"claims"`
}

func postAsk(t *testing.T, base, q string) askResult {
	t.Helper()
	code, body := postAskRaw(t, base, q)
	if code != http.StatusOK {
		t.Fatalf("POST /v1/ask returned HTTP %d: %s", code, body)
	}
	var r askResult
	if err := json.Unmarshal(terminalEvent(t, body), &r); err != nil {
		t.Fatalf("could not parse the terminal result envelope: %v\nbody:\n%s", err, body)
	}
	return r
}

// terminalEvent extracts the authoritative `result` SSE event (docs/07 §4: token events are
// provisional and carry no provenance; only the terminal envelope is the answer of record).
func terminalEvent(t *testing.T, sse string) []byte {
	t.Helper()
	var last string
	for _, block := range strings.Split(sse, "\n\n") {
		if strings.Contains(block, "event: result") {
			for _, line := range strings.Split(block, "\n") {
				if strings.HasPrefix(line, "data:") {
					last = strings.TrimSpace(strings.TrimPrefix(line, "data:"))
				}
			}
		}
	}
	if last == "" {
		t.Fatalf("no terminal `result` event in the stream:\n%s", sse)
	}
	return []byte(last)
}

func waitStatus(t *testing.T, base string) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second) // LIVE: model load can be slow the first time
	for time.Now().Before(deadline) {
		if resp, err := http.Get(base + "/v1/status"); err == nil {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				return
			}
		}
		time.Sleep(300 * time.Millisecond)
	}
	t.Fatal("L1.3 LIVE: /v1/status never came up")
}

var _ = context.Background
