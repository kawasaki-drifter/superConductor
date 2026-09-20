//go:build livegate

// Gate G1.3j — the BOOT SEAM delivers the caller's loadout, observed as an EFFECT.
// OPEN-FINDINGS 24LOADOUT-P1 · docs/00 §3 (the tier is bound to the weights) · gates/L1.3/CONTRACT.md
//
// 24LOADOUT-P1 (prover round 5, f86de7b, RUN on box): `just run` / scripts/run.sh unconditionally
// re-provisions its OWN olmo3 loadout and launches scd with SC_LOADOUT set to THAT, discarding the
// caller-supplied SC_LOADOUT. Consequence: the whole L1.3 livegate suite boots through `just run`
// (helpers.bootRealStack), so the swap/label loadouts G1.3b/e/f hand it NEVER reach the served
// producer — G1.3e reds for the wrong reason (200 vs 503 because it served the default, not the swap)
// and G1.3f greens vacuously (serves the honest default, not its mlx-labelled loadout). The PRODUCT
// still fails closed (a direct boot with a swap loadout 503s — measured); it is the OBSERVER that is
// dead. No gate covered the boot seam itself: "does `just run` serve the loadout the caller handed it?"
//
// This gate observes exactly that seam, and ONLY that seam — decoupled from the §2.3 digest decision so
// it cannot red for the wrong reason. It boots the served stack through `just run` with a SENTINEL
// loadout whose served identity (ollama_tag → router.Entry.Name → producer.model, loadout.go:71) is
// DISTINGUISHABLE from run.sh's self-provisioned "olmo3-instruct:7b" default, and asserts the served
// producer.model is the SENTINEL. If run.sh drops the caller loadout, producer.model is the default and
// this reds. A regression that re-drops the pass-through (the same rewrite class that dropped it at
// 867a6ea and dropped SCD_BUILD_TAGS, restored 88413f0) reds a STANDING gate, not only a livegate the
// loop happens to skip.
//
// Both halves: TestG13j_control boots the SAME sentinel loadout DIRECTLY into scd, bypassing run.sh, and
// asserts it serves under the sentinel identity — so the main observer's RED localises to run.sh's
// env-drop, not to a broken sentinel or a broken product. Without the control, "producer.model != the
// default" could pass against a stack that serves nothing.
//
// BUILDER DEPENDENCY (docs/08 §2): fix (a) of 24LOADOUT-P1 — run.sh must self-provision ONLY when
// SC_LOADOUT is unset, honouring a caller/operator loadout otherwise (the pre-867a6ea pass-through).
// Until that lands this gate is RED, which is the correct state, not a defect. run.sh is the builder's;
// this gate is the reviewer's. Authored at acceptance of L1.3 against 24LOADOUT-P1 (REVIEW-24LOADOUT-P1);
// recorded in the CONTRACT change log. Reviewer-authored.
package l13

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// runSelfProvisionedDefault is the ollama_tag run.sh hardcodes and provisions itself (run.sh:31 model=,
// run.sh:170 self-provision branch). producer.model records the served ollama_tag (loadout.go:71). If the
// served producer is THIS, the caller's SC_LOADOUT was thrown away.
//
// 2026-09-20 (24LINEAGE-P5 item 2, reviewer): re-pointed from "olmo3-instruct:7b" to "gpt-oss:20b" — the
// builder's own commit 9f81f80b1 moved run.sh's hardcoded default off the derostered Olmo family onto
// gpt-oss:20b (already the shipped T1 reason model, docs/00 §6 2026-09-20), which is what THIS constant
// exists to observe (a fact about run.sh's behaviour, not a policy choice this gate makes). Traced before
// changing: neither TestG13j_JustRunHonorsCallerLoadout's pass/fail (it compares producer.model equality,
// not the literal value) nor mutants/g13j-force-self-provision.sh (anchors on the step-3 condition/branch
// text, never the model name) depend on which string this constant holds — only the FAILED-case message's
// specificity and sentinelLoadout's `ollama cp` source model change. Flagged as a HOLE by the builder in
// TODO-24LINEAGE-P5-builder.md ("gates/ is out of scope for this lane"); fixed here per CONTRACT.md's
// 2026-09-20 row, which deliberately deferred this exact edit as separate builder-then-reviewer work.
const runSelfProvisionedDefault = "gpt-oss:20b"

// sentinelTag is a probe identity distinct from the default, produced by `ollama cp` of the real reason
// weights so it SERVES (the digest the sentinel loadout attests matches what the tag resolves to). It is
// the caller-supplied identity the boot seam must carry through to the served producer.
const sentinelTag = "sc-live-loadout:sentinel"

// TestG13j_JustRunHonorsCallerLoadout — the boot-seam observer. RED until run.sh honours SC_LOADOUT.
func TestG13j_JustRunHonorsCallerLoadout(t *testing.T) {
	root, _ := preflight(t)
	loadout := sentinelLoadout(t, root)

	base := bootRealStack(t, root, loadout) // through `just run` — the seam under test
	waitStatus(t, base)

	resp := postAsk(t, base, "hello")
	if resp.Producer.Model == runSelfProvisionedDefault {
		t.Fatalf("G1.3j FAILED (24LOADOUT-P1): `just run` served producer.model=%q — run.sh's SELF-PROVISIONED "+
			"default — while the caller supplied SC_LOADOUT with served identity %q. The boot seam discarded the "+
			"caller loadout, so every L1.3 swap/label livegate (G1.3b/e/f) is decoupled from the product it "+
			"verifies. Fix (a): run.sh must self-provision ONLY when SC_LOADOUT is unset.",
			resp.Producer.Model, sentinelTag)
	}
	if resp.Producer.Model != sentinelTag {
		t.Fatalf("G1.3j FAILED: served producer.model=%q, want the caller sentinel %q (neither the sentinel nor "+
			"the known default — investigate the served loadout).", resp.Producer.Model, sentinelTag)
	}
}

// TestG13j_control_DirectBootServesSentinel — the both-half (non-vacuity control). The sentinel loadout,
// delivered DIRECTLY to scd (no run.sh), MUST serve under the sentinel identity. If it does not, the main
// observer's RED would be vacuous (it would red against any stack that serves nothing). GREEN today —
// which is precisely what proves 24LOADOUT-P1 is a boot-seam defect, not a product one.
func TestG13j_control_DirectBootServesSentinel(t *testing.T) {
	root, _ := preflight(t)
	loadout := sentinelLoadout(t, root)

	base := bootDirect(t, root, loadout) // scd itself, caller loadout delivered — run.sh bypassed
	waitStatus(t, base)

	resp := postAsk(t, base, "hello")
	if resp.Producer.Model != sentinelTag {
		t.Fatalf("G1.3j control FAILED: a DIRECT scd boot with the sentinel loadout served producer.model=%q, "+
			"want %q. The sentinel machinery itself is broken, so the main observer's RED cannot be trusted to "+
			"mean 'run.sh dropped the loadout'. Fix this control before reading G1.3j.", resp.Producer.Model, sentinelTag)
	}
}

// sentinelLoadout cp's the real reason weights onto sentinelTag and provisions a loadout whose reason
// entry resolves to that tag with a GENUINE digest (so it serves). It varies ONLY the served identity —
// the thing the boot seam must carry — from run.sh's default. Refuses to run if the sentinel would equal
// the default, or if provisioning yields no digest (a sentinel that can't serve makes the observer
// vacuous).
func sentinelLoadout(t *testing.T, root string) string {
	t.Helper()
	if sentinelTag == runSelfProvisionedDefault {
		t.Fatalf("sentinelLoadout: sentinel tag %q equals run.sh's default — the gate would observe nothing", sentinelTag)
	}
	run(t, "ollama", "cp", runSelfProvisionedDefault, sentinelTag)
	t.Cleanup(func() { _ = exec.Command("ollama", "rm", sentinelTag).Run() })

	out, err := exec.Command("bash",
		filepath.Join(root, "scripts", "provision-loadout.sh"),
		sentinelTag, "reason-model", "T1", "gguf", "reason").CombinedOutput()
	if err != nil {
		t.Fatalf("sentinelLoadout: provision-loadout.sh %s: %v\n%s", sentinelTag, err, out)
	}
	if !strings.Contains(string(out), "\"ollama_tag\": \""+sentinelTag+"\"") ||
		!strings.Contains(string(out), "\"digest\"") {
		t.Fatalf("sentinelLoadout: provisioned loadout missing sentinel tag or digest:\n%s", out)
	}
	p := filepath.Join(t.TempDir(), "loadout-sentinel.json")
	if err := os.WriteFile(p, out, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// bootDirect launches the production scd itself with the given loadout — the boot seam's job, done
// WITHOUT run.sh, so the control isolates run.sh as the only variable between it and G1.3j. It builds the
// production binary (no fixture tags), launches with the caller loadout in env exactly as run.sh's launch
// line does, and waits for .run/address. Mirrors run.sh steps 2 + 5 + 6, minus the loadout self-provision
// that is the defect under test.
func bootDirect(t *testing.T, root, loadout string) string {
	t.Helper()
	runDir := filepath.Join(root, ".run")
	_ = exec.Command("just", "run-stop").Run() // clear any prior instance; ignore if none
	if err := os.RemoveAll(runDir); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}

	bin := filepath.Join(runDir, "scd")
	build := exec.Command("go", "build", "-o", bin, "./cmd/scd")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("bootDirect: go build scd: %v\n%s", err, out)
	}

	logf, err := os.Create(filepath.Join(runDir, "scd.log"))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "--run-dir", runDir)
	cmd.Dir = root
	cmd.Env = append(os.Environ(),
		"SC_LOADOUT="+loadout,
		"SC_OLLAMA_ENDPOINT=http://127.0.0.1:11434/v1",
		"SC_GUARD_MODEL=llama-guard3:1b",
	)
	cmd.Stdout = logf
	cmd.Stderr = logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("bootDirect: launch scd: %v", err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		logf.Close()
		_ = os.RemoveAll(runDir)
	})

	addrFile := filepath.Join(runDir, "address")
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if b, err := os.ReadFile(addrFile); err == nil && len(strings.TrimSpace(string(b))) > 0 {
			return strings.TrimSpace(string(b))
		}
		if cmd.ProcessState != nil && cmd.ProcessState.Exited() {
			tail, _ := os.ReadFile(filepath.Join(runDir, "scd.log"))
			t.Fatalf("bootDirect: scd exited during boot:\n%s", tail)
		}
		time.Sleep(200 * time.Millisecond)
	}
	tail, _ := os.ReadFile(filepath.Join(runDir, "scd.log"))
	t.Fatalf("bootDirect: scd never wrote .run/address:\n%s", tail)
	return ""
}

var _ = http.StatusOK
