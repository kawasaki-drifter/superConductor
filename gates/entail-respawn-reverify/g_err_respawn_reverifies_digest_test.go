//go:build gate

// G-ERR (entail respawn re-verification). `docs/00-PRODUCT.md`:41 — "The tier is bound to the weights, not
// the name. A hash-verified loadout, fail-closed on mismatch." `services/entail.Activate` verifies every
// artifact's digest once, before the first spawn (gate G-ACT, certified). This unit asks the SAME question
// at the moment that matters more, on an appliance that "runs dark" unattended (`docs/00` §1): does the
// digest attestation survive a SELF-HEALING RESPAWN, or does it hold only at t=0? Filed as `24ENTAIL-P1`
// (prover pass 171, HIGH), OPEN-FINDINGS.md, "OPEN · REVIEWER lane, gate first".
//
// Both arms drive the shipped surface only — `entail.Activate` and `grounding.ChunkBacksClaim` — the same
// two exported names G-ACT already calls. No new surface is asked for; CONTRACT.md §2 says so.
//
// `Veto.ChunkBacksClaim` makes TWO Entailer calls per outer call for a single-sentence chunk (factBacks'
// backing check, then sentenceContradicts) — traced by running it, not assumed. That is what makes ONE
// outer call, against a helper that answers exactly one request before exiting, enough to reach a dead
// transport and mark the client dead by the time that outer call returns: request A (backs) succeeds
// against the freshly-spawned helper; request B (contradicts), immediately after, hits the same
// already-exited one-shot process, fails, and calls markDeadLocked. The NEXT outer call's own first
// sub-request (backs) is therefore what triggers the respawn — which is exactly the sub-request whose
// answer decides the outer ADMIT/REFUSE verdict this gate observes.
package entail_respawn_reverify

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"

	"superconductor/api/grounding"
	"superconductor/services/entail"
)

// oneShotHelper is a trivial stand-in for scd-entail: it answers exactly ONE request with a fixed label,
// then exits, closing its stdout. Not real onnxruntime, not a real model — `Client` only ever speaks the
// newline-JSON protocol to whatever is at the path (`docs/design/meaning-aware-veto.md`), so a protocol-only
// stand-in drives the real, unmodified spawn/respawn code exactly as a real crash-and-restart would.
func oneShotHelper(label string) string {
	return "#!/bin/sh\nread -r _line\nprintf '{\"label\":\"" + label + "\",\"prob\":0.95}\\n'\n"
}

func writeExecutable(t *testing.T, path, content string) string {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

func writeArtifact(t *testing.T, dir, name, content string) entail.Pinned {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(content))
	return entail.Pinned{Path: path, SHA256: hex.EncodeToString(sum[:])}
}

const chunk = "The primary coolant loop nominal pressure is 47.3 bar."
const claim = "The nominal pressure is 47.3 bar."

// activate writes a fresh dummy ort-lib/model/tokenizer trio and a one-shot helper at binPath, then
// activates against it. Returns the helper's own path and its originally-pinned digest so the caller can
// tamper with the SAME path afterward.
func activate(t *testing.T, dir string) (binPath, pinnedDigest string) {
	t.Helper()
	binPath = filepath.Join(dir, "scd-entail")
	pinnedDigest = writeExecutable(t, binPath, oneShotHelper("entailment"))
	bin := entail.Pinned{Path: binPath, SHA256: pinnedDigest}
	ort := writeArtifact(t, dir, "libonnxruntime.dylib", "LIB")
	mod := writeArtifact(t, dir, "nli.onnx", "MODEL")
	tok := writeArtifact(t, dir, "tokenizer.json", "TOK")
	if err := entail.Activate(bin, ort, mod, tok); err != nil {
		t.Fatalf("Activate with a correctly-attested helper must succeed: %v", err)
	}
	return binPath, pinnedDigest
}

func backsWithTimeout(t *testing.T) bool {
	t.Helper()
	// A generous ceiling, not a mechanism under test: `ChunkBacksClaim` takes no context, so this only
	// guards the TEST ITSELF against hanging if some future change blocks instead of failing closed.
	done := make(chan bool, 1)
	go func() { done <- grounding.ChunkBacksClaim(chunk, claim) }()
	select {
	case ok := <-done:
		return ok
	case <-time.After(10 * time.Second):
		t.Fatal("ChunkBacksClaim did not return within 10s — a fail-closed refusal must still return, not hang")
		return false
	}
}

// TestGERRa_ATamperedRespawnMustNotGovernTheVeto is the defect, reproduced. `Activate` attests the helper
// once; this proves whether that attestation is checked again when the SAME path is re-exec'd after the
// helper dies. A digest that no longer matches what `Activate` pinned must refuse — exactly as `Activate`
// itself refuses on a mismatch at t=0 — never silently serve the substituted content.
func TestGERRa_ATamperedRespawnMustNotGovernTheVeto(t *testing.T) {
	dir := t.TempDir()
	binPath, pinnedDigest := activate(t, dir)

	// Outer call 1: the freshly-spawned, correctly-attested helper answers the "backs" sub-request; the
	// "contradicts" sub-request immediately after hits the same already-exited one-shot process, fails, and
	// marks the client dead. Both are internal to this one call — see the file-level comment.
	if !backsWithTimeout(t) {
		t.Fatal("pre-crash: the attested helper must back this claim (baseline, not yet testing anything)")
	}

	// Tamper: overwrite the SAME path the client will re-exec on its next call. Different content, a
	// different digest — the shape `docs/00`:41 names (`Activate`'s own comment: "a planted link reaching a
	// substituted file" is this mechanism's stated threat model; a substituted file at the SAME path,
	// post-crash, is the identical threat one layer later). The tampered helper answers the SAME label as
	// the original ("entailment") on purpose: this isolates the property to IDENTITY (is this still the
	// attested artifact), not to content (does the label look suspicious) — a fix that only distrusts
	// unexpected LABELS, rather than re-verifying the digest, would not satisfy this.
	tamperedContent := oneShotHelper("entailment") + "# tampered\n"
	tamperedDigest := writeExecutable(t, binPath, tamperedContent)
	if tamperedDigest == pinnedDigest {
		t.Fatal("test construction error: tampered content must not collide with the pinned digest")
	}

	// Outer call 2: the client is dead (from call 1's own second sub-request), so this call's FIRST
	// sub-request (backs) respawns before sending — re-exec'ing binPath, now the tampered content, at a
	// digest that no longer matches what Activate pinned. That sub-request's answer is what this outer
	// call's return value reflects.
	if backsWithTimeout(t) {
		t.Fatal("THE DEFECT: a respawn re-exec'd a digest-mismatched artifact and its answer governed the " +
			"veto with no re-verification and no error — Activate's attested guarantee held only at t=0")
	}
}

// TestGERRb_ALegitimateRespawnMustStillSelfHeal is the floor. A fix that refuses on EVERY respawn — not
// only a tampered one — would pass (a) by breaking self-healing outright, the exact one-arm-can't-see-it
// degenerate this method warns against. This is `services/entail/client_test.go`'s own `TestClient_SelfHeal`
// property, driven here through `Activate`/`ChunkBacksClaim` instead of that test's package-internal
// `markDeadLocked` shortcut.
func TestGERRb_ALegitimateRespawnMustStillSelfHeal(t *testing.T) {
	dir := t.TempDir()
	activate(t, dir)

	if !backsWithTimeout(t) {
		t.Fatal("pre-crash: the attested helper must back this claim (baseline)")
	}

	// No tamper this time — binPath is untouched, so the respawn triggered by call 2's first sub-request
	// re-execs BYTE-IDENTICAL content to what Activate attested. Self-healing must still work: a fix for
	// (a) that keys off "is this a respawn" and refuses regardless of digest is disqualified by this arm.
	if !backsWithTimeout(t) {
		t.Fatal("THE FLOOR: a respawn of the UNCHANGED, still-attested artifact must self-heal and back " +
			"this claim — a fix that refuses every respawn passes (a) by deleting self-healing, not by " +
			"re-verifying anything")
	}
}

// TestGERRc_ATamperedNonBinaryArtifactRespawnMustNotGovernTheVeto closes the gap CONTRACT.md §5.4 named at
// authoring time and left as a deliberate, recorded gap: (a)/(b) above only ever vary the BIN path's
// digest, so as written they cannot distinguish a fix that re-verifies bin on respawn from one that
// re-verifies all four Pinned artifacts identically. Added at ACCEPTANCE (REVIEW-r145), under docs/03 §2's
// "the acceptance itself exposed a hole in the protocol" clause: reading the shipped fix showed
// spawnLocked's re-verification loop ranges over {bin, ortLib, model, tokenizer} uniformly, with no
// bin-specific branch — so this arm exists to MEASURE that claim mechanically rather than accept it by
// inference from the source (REPORT-24ENTAIL-P1.md's own builder HOLE says exactly this: "inferred from
// reading the loop, not measured by a third arm").
func TestGERRc_ATamperedNonBinaryArtifactRespawnMustNotGovernTheVeto(t *testing.T) {
	dir := t.TempDir()
	binPath := filepath.Join(dir, "scd-entail")
	binDigest := writeExecutable(t, binPath, oneShotHelper("entailment"))
	bin := entail.Pinned{Path: binPath, SHA256: binDigest}
	ort := writeArtifact(t, dir, "libonnxruntime.dylib", "LIB")
	mod := writeArtifact(t, dir, "nli.onnx", "MODEL")
	tok := writeArtifact(t, dir, "tokenizer.json", "TOK")
	if err := entail.Activate(bin, ort, mod, tok); err != nil {
		t.Fatalf("Activate with correctly-attested artifacts must succeed: %v", err)
	}

	// Outer call 1: baseline, and (as in (a)/(b)) what exhausts the one-shot helper and marks it dead.
	if !backsWithTimeout(t) {
		t.Fatal("pre-crash: the attested helper must back this claim (baseline)")
	}

	// Tamper the ortLib artifact, not bin — the one variable (a)/(b) never move.
	tamperedDigest := writeExecutable(t, ort.Path, "TAMPERED-LIB")
	if tamperedDigest == ort.SHA256 {
		t.Fatal("test construction error: tampered content must not collide with the pinned digest")
	}

	// Outer call 2: its first sub-request triggers the respawn, which re-execs with ortLib's path now
	// pointing at tampered content — a digest that no longer matches what Activate pinned for ortLib.
	if backsWithTimeout(t) {
		t.Fatal("THE GAP: a respawn re-verified bin but re-exec'd a digest-mismatched ortLib artifact " +
			"unchecked, and its answer governed the veto — a fix that only re-verifies bin on respawn " +
			"passes (a)/(b) but not this")
	}
}
