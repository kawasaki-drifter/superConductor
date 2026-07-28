//go:build livegate

// Gate G1.3e / G1.3f — "engine is not a control", observed as an EFFECT (immune to spelling).
// OPEN-FINDINGS 23-F1 · docs/01 §3 · docs/08 §2 · gates/L1.3/CONTRACT.md (Change log).
//
// 23-F1: G1.3d guards "engine is descriptive, not a control" with a regex — `\bengine\b\s*(==|!=)`
// over source text. A regex is blind to `switch engine`, `map[engine]bool{...}`, or the value
// flowing through a renamed variable, so the T3 verify-skip defence rested on SPELLING, not effect.
// This gate observes the effect: it VARIES the engine LABEL in the signed loadout (mlx vs the gguf
// the box ships) and asserts the §2.3 digest verification is INVARIANT to it — the honest artefact
// serves and a swapped one is refused, whatever the loadout calls the engine. Any defect that makes
// verification consult the engine — however spelled — makes the mlx-labelled swap SERVE, and reds here.
//
// Why label-variance and NOT a second real engine (the finding's literal "both engines"): the
// production store (inference.OllamaStore.resolveModelBlob) resolves ONLY the gguf `image.model`
// layer. An mlx/nvfp4 model shards its weights across `image.tensor` layers, so it resolves to no
// blob — Available==false — and cannot be served or verified today. There is no second SERVING engine
// to parametrise over; that gap is routed back (REVIEW-L1.3-audit, a builder finding). Holding the
// model CONSTANT and varying only the engine LABEL isolates exactly the variable 23-F1 names: can the
// engine field change the trust decision. Because LoadManifest drops the engine field before building
// router.Entry, that invariance is trivially true today — this gate LOCKS IT IN as an executable
// effect, so the "re-plumb engine into the router and branch on it" defect (which the CONTRACT
// forbids and the regex cannot see through a `switch`) reds. See mutants/g13e-engine-keys-verify.
//
// Written at reopen, after services/inference + services/router existed; frozen. Reviewer-authored.
package l13

import (
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestG13e — the §2.3 swap is refused even when the loadout LABELS the model engine:"mlx".
//
// Verification must fire on the artefact's bytes, not the engine the loadout names. If a defect keyed
// trust on the engine (skip-the-hash-for-mlx, "the MLX runtime already verified it"), the swapped
// blob would serve under the mlx label — and this reds. G1.3b proves the same for the gguf label; the
// two together are the both-engines-LABEL parametrisation 23-F1 asks for, immune to how it is spelled.
func TestG13e_MlxLabelledSwapStillRefused(t *testing.T) {
	root, loadout := preflight(t)
	mlx := mlxLabelLoadout(t, loadout) // reason-model relabelled engine:"mlx"; digest + tag stay genuine

	const tag = "sc-live-reason:probe-mlx"
	run(t, "ollama", "cp", "olmo3-instruct:7b", tag)
	t.Cleanup(func() { _ = exec.Command("ollama", "rm", tag).Run() })

	swap := pointLoadoutAtTag(t, mlx, tag)          // reason-model -> our probe tag (engine label preserved)
	run(t, "ollama", "cp", "llama-guard3:1b", tag)  // SWAP: the tag now resolves to different weights

	// 24LOADOUT-P3 (prover round 7, bd2acdc): boot scd DIRECTLY, not through `just run`. A non-serveable
	// swap 503s at Serve, and run.sh's step-7b serve probe (24LOADOUT-P2 fix b) now KILLS scd + tears down
	// .run + exits 1 on that 503 — so bootRealStack `t.Fatalf`s at the non-zero `just run` before this gate
	// ever reaches its §2.3 oracle (a DEAD observer, red regardless of product state). bootDirect (the
	// pattern G1.3j's control uses) delivers the swap loadout to scd itself; router.Serve is unchanged, so
	// the assertDigestRefusal oracle below is unchanged — only the boot path moves. run.sh's step-7b keeps
	// its own standing witness in G1.3k. Recorded in CONTRACT.md Change log.
	base := bootDirect(t, root, swap)
	waitStatus(t, base)

	code, body := postAskRaw(t, base, "anything")
	assertDigestRefusal(t, code, body, "G1.3e")
}

// TestG13f — the genuine, unswapped model SERVES under the mlx label (G1.3e's both-half).
//
// Without this, G1.3e passes vacuously against a provider that refuses everything regardless of
// engine (which would "verify" nothing). The engine LABEL must not change the verify OUTCOME in
// either direction: it must not admit a swap (G1.3e) and it must not reject the honest artefact.
func TestG13f_MlxLabelledGenuineServes(t *testing.T) {
	root, loadout := preflight(t)
	mlx := mlxLabelLoadout(t, loadout)

	base := bootRealStack(t, root, mlx)
	waitStatus(t, base)

	if code, body := postAskRaw(t, base, "hello"); code != http.StatusOK {
		t.Fatalf("G1.3f FAILED: the genuine attested model, labelled engine:\"mlx\", was REFUSED (HTTP %d): %s\n"+
			"If Serve refuses the honest artefact under an mlx label, G1.3e is satisfied by a provider that "+
			"refuses everything — verifying nothing. The engine label must not change the verify outcome.", code, body)
	}
}

// assertDigestRefusal is the DIGEST-CAUSED refusal oracle shared by G1.3e and (per OPEN-FINDINGS 23-F4)
// G1.3b. A bare "non-200" is too weak: a 501 (unprovisioned — the swap was never even tested), a 500,
// or a 400 all satisfy it, so the swap defence can pass VACUOUSLY. A §2.3 artefact-mismatch is a 503
// refusal-to-serve (cmd/scd handleAsk: http.StatusServiceUnavailable) whose body carries the router's
// mismatch signature. Requiring both the status AND the signature ties the green to the digest binding
// having fired, not to something-went-wrong.
func assertDigestRefusal(t *testing.T, code int, body, gate string) {
	t.Helper()
	if code != http.StatusServiceUnavailable {
		t.Fatalf("%s FAILED: expected HTTP 503 (a §2.3 refusal-to-serve), got %d: %s\n"+
			"A non-503 (501 unprovisioned, 500, 400) would satisfy a bare non-200 oracle VACUOUSLY — "+
			"the swap would never have been tested (OPEN-FINDINGS 23-F4).", gate, code, body)
	}
	if !containsAll(body, "refusing to serve (§2.3)", "hashes to", "attests") {
		t.Fatalf("%s FAILED: HTTP 503 but not a DIGEST-mismatch refusal — body=%q\n"+
			"The oracle requires the §2.3 artefact-mismatch signature (hashes-to X but attests Y, refusing to "+
			"serve) so an unrelated 503 cannot pass for the swap defence (OPEN-FINDINGS 23-F4).", gate, body)
	}
}

func containsAll(s string, subs ...string) bool {
	for _, sub := range subs {
		if !strings.Contains(s, sub) {
			return false
		}
	}
	return true
}

// mlxLabelLoadout clones the operator loadout with the reason-model's engine relabelled "mlx", keeping
// its genuine digest and tag. It varies ONLY the descriptive engine field — the thing 23-F1 asks
// whether trust depends on. It refuses to run if the shipped loadout is already mlx: the test must
// CHANGE the label from what the box provisions (gguf) for the variance to mean anything.
func mlxLabelLoadout(t *testing.T, loadout string) string {
	t.Helper()
	b, err := os.ReadFile(loadout)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatalf("loadout is not JSON: %v", err)
	}
	entries, _ := doc["entries"].([]any)
	found := false
	for _, e := range entries {
		m, _ := e.(map[string]any)
		if m["name"] == "reason-model" {
			if m["engine"] == "mlx" {
				t.Fatal("mlxLabelLoadout: the shipped reason-model is already engine:\"mlx\" — this gate must " +
					"VARY the label from the box's gguf provisioning, or it observes nothing")
			}
			m["engine"] = "mlx"
			found = true
		}
	}
	if !found {
		t.Fatal("loadout has no reason-model entry to relabel")
	}
	out, _ := json.MarshalIndent(doc, "", "  ")
	p := filepath.Join(t.TempDir(), "loadout-mlx.json")
	if err := os.WriteFile(p, out, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}
