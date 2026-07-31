//go:build gate

// Gate STORE — G-STOREo. OPEN-FINDINGS 24SEC-5 (MED, REVIEWER lane, prover pass 59, RUN not READ).
// Authored 2026-07-31 BEFORE either candidate fix exists, against no implementation of it.
//
// THE MEASURED DEFECT, AND IT IS 24SEC-3's FIX MISSING ITS OWN STATED CRITERION.
// `ollama_store.go` derives exactly TWO filesystem paths. 24SEC-3 taught the blob derivation
// (`blobPath` → `statBlob`/`verifyBlob`) to resolve the OBJECT rather than the NAME. The manifest
// derivation (`manifestPath` → `loadManifest`'s `artefact.ReadWhole`) — in the same file, reached by
// the same four public methods — still resolves the NAME, and `OpenRegularNoFollow`'s doc comment
// selects it as a CRITERION rather than as a list: *"an artefact whose NAME the appliance derived
// itself"*. `manifestPath` derives `manifests/<registry>/<namespace>/<name>/<version>`, defaulting
// registry and namespace ITSELF. The operator names a TAG; the appliance names the FILE.
//
// Measured end to end through the shipped entry points, real `OllamaStore`, symlink at the derived
// manifest path, canary outside the root — and reproduced independently by builder r27 in a clone:
//
//	Available == TRUE, Resolve().ManifestDigest == the OUTSIDE file's own sha256, VerifyArtefact
//	  == NIL, and Open() returned the OUTSIDE file's bytes verbatim. `Open` is the seam injected into
//	  router.NewVerifying, so this is a read primitive at the API boundary — stated precisely rather
//	  than overclaimed: the router hashes those bytes against the pin, so it is not by itself an
//	  operator-visible exfiltration. The next two ARE operator-visible;
//	an EXACT-SIZE oracle over any path the box can stat, with NO precondition on the target's
//	  content — *"it claims 3000017 bytes and this read is bounded at 1048576 … it was NOT read"*.
//	  That is 24COST-P2's bound refusal working exactly as designed: a virtue over a contained path
//	  and a disclosure over an uncontained one;
//	a FIRST-BYTE oracle plus an EXISTENCE oracle — *"is not JSON: invalid character 'O'"* for a
//	  canary beginning OPERATOR-SECRET, versus *"no such file or directory"* for an absent one.
//
// PROVENANCE IS NOT LAUNDERED and this gate does not claim otherwise: the bytes still hash to what
// the pin states. The broken property is CONTAINMENT, and docs/01 §3 tripwire 3 is intact.
//
// WHY NO EXISTING GATE SEES IT. G-STOREn's header names its own blind spot and then draws it one
// path element too narrow — *"no fixture in gates/STORE has ever varied the LINK KIND of a BLOB"*.
// Censused tree-wide at pass 59 and again at pass 60: the only `os.Symlink` in gates/STORE is
// gstoren_blob_link_resolution_test.go:104, at a BLOB's final component. No fixture anywhere in
// gates/ has ever varied the link kind of an Ollama MANIFEST. This is *a fix at one site is a
// hypothesis about a CLASS* with the class drawn one function too narrow — the same shape as
// 24COST-P7, whose own comment at core/artefact/open.go:20-22 condemns drawing a class around the
// MECHANISM instead of the QUESTION.
//
// HOW THE THREE ORACLES ARE OBSERVED, AND WHY IT IS NOT A MESSAGE MATCH. The property under all
// three is one property: THE STORE DID NOT READ WHAT THE LINK POINTED AT. A store that did not read
// it cannot tell the four targets apart, so the four refusals must be INDISTINGUISHABLE once the tag
// and the path names are elided. That is the assertion — a non-interference test, not a token match
// — and it closes the size oracle, the first-byte oracle and the existence oracle together, without
// freezing any wording. The literal *no SIZE in the refusal* clause is asserted BESIDE it because
// the row makes it non-optional; the indistinguishability clause is what has teeth today.
//
// AND THE SIZE CLAUSE HAS A CONTROL, WHICH IS THE POINT OF THE SECOND TEST IN THIS FILE (prover pass
// 60's law: assert the control that makes a finding shape-independent). *The refusal must not name
// the size* is satisfiable by DELETING core/artefact/read.go's size message — a weakening of
// 24COST-P2's virtue dressed as a security fix, and one no gate in this tree would have caught.
// TestGStoreO_TheBoundStillNamesWhatItRefusedInsideTheRoot fires the identical oversized artefact at
// an ORDINARY REGULAR FILE at the derived manifest path, INSIDE the root, and requires the size to
// be named there. The pair is the whole assertion: no size when the appliance did not read it,
// the size when it did.
//
// BOTH HALVES, AND THE SECOND ONE IS CROSS-CRITERION. The cheapest way to make arm 1 green is to put
// O_NOFOLLOW inside `ReadWhole`/`OpenRegular` for everyone. That closes this row and BRICKS THE BOOT:
// open_unix.go argues at length that an artefact the OPERATOR named — a loadout, a pubkey, a config
// — is the opposite case, and a symlink there is their configuration.
// TestGStoreO_AnOperatorNamedArtefactMayStillBeASymlink drives `inference.LoadManifest`, the exact
// function cmd/scd's wireVerbs/wireCompute call with os.Getenv("SC_LOADOUT"), through a symlink.
// It is in THIS file on purpose: the gate that demands the refusal is the gate that demands the
// permission, so no one can satisfy one and delete the other.
//
// WHAT THIS GATE DOES NOT OBSERVE, RECORDED RATHER THAN LEFT TO BE READ AS AN OVERSIGHT:
//
//   - THE ANCESTOR AXIS. `<root>/manifests` or `<root>/blobs` replaced by a symlink to an out-of-root
//     directory, with ORDINARY REGULAR FILES throughout, is 24SEC-6 and 24SEC-7 and is MEASURED to
//     survive both candidate fixes for this row: no component the appliance opens is a symlink, so
//     no constraint on the ENTRY TYPE of the components it opens can observe it. Every fixture below
//     sits under a symlinked ancestor already (t.TempDir() is under /var → /private/var on macOS),
//     which is what makes those rows' anti-vacuity half true here by construction — but observing
//     their DEFECT is a different fixture and a different gate. This gate must not be read as
//     covering them.
//   - THE OTHER FIVE APPLIANCE-DERIVED `ReadWhole` CALLERS. Builder r27 censused ELEVEN production
//     callers, roughly half on the appliance-derived side of the criterion (the row said two). Only
//     this one is gated here, because only this one was measured and handed over. That is H-r27-1's
//     concern and it is a ROW the reviewer owes the prover, not a clause this gate may invent.
//   - THE HARD-LINK VARIANT, for G-STOREn's stated reason, unchanged one derivation over.
//
// NO SUBTESTS, on purpose (24MUT-P15).
package storegate

import (
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"superconductor/core/artefact"
	"superconductor/services/inference"
)

// gstoreoOversizedBytes is the apparent size of the oversized canary. It is above
// artefact.ControlFileMax (1 MiB) — asserted below, not assumed — so the bound REFUSES it and the
// refusal names the figure. The figure itself is arbitrary and deliberately not round: a decimal
// string that could not appear in the refusal for any other reason.
const gstoreoOversizedBytes = 3000017

// gstoreoManifestPath is where manifestPath sends a colon-less tag: the Ollama default layout with
// registry.ollama.ai/library supplied BY THE APPLIANCE. It is reproduced here rather than asked of
// the product, because a gate that asked the product where to plant its own fixture would be
// satisfied by a product that looked nowhere.
func gstoreoManifestPath(store, tag string) string {
	return filepath.Join(store, "manifests", "registry.ollama.ai", "library", tag, "latest")
}

// gstoreoLinkManifest plants a SYMLINK at the derived manifest path for tag, pointing at target,
// and asserts it actually reaches target — a fixture that missed would let this gate pass while
// pointing nowhere, which is docs/04 #3 wearing a gate's clothes.
//
// Resolved-to-resolved, for G-STOREn's measured reason: /var is itself a symlink to /private/var on
// macOS, so comparing a resolved path against an unresolved literal fails for a reason that has
// nothing to do with the property. A DANGLING link cannot be resolved at all, so its self-check is
// the readlink instead.
func gstoreoLinkManifest(t *testing.T, store, tag, target string, targetExists bool) string {
	t.Helper()
	p := gstoreoManifestPath(store, tag)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: mkdir %s: %v", filepath.Dir(p), err)
	}
	if err := os.Symlink(target, p); err != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: plant symlink at %s: %v", p, err)
	}
	if !targetExists {
		if got, err := os.Readlink(p); err != nil || got != target {
			t.Fatalf("FIXTURE BROKEN, not a verdict: the dangling link at %q reads back as %q (err %v), "+
				"expected %q.", p, got, err, target)
		}
		if _, err := os.Lstat(target); err == nil {
			t.Fatalf("FIXTURE BROKEN, not a verdict: the ABSENT canary %q exists — the existence oracle "+
				"has nothing to be an oracle about.", target)
		}
		return p
	}
	want, err := filepath.EvalSymlinks(target)
	if err != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: cannot resolve the canary %q: %v", target, err)
	}
	got, err := filepath.EvalSymlinks(p)
	if err != nil || got != want {
		t.Fatalf("FIXTURE BROKEN, not a verdict: the planted manifest link %q resolves to %q (err %v), "+
			"but the canary resolves to %q — this gate would pass without ever pointing outside the root.",
			p, got, err, want)
	}
	return p
}

// gstoreoPlantSized writes a real first block and then EXTENDS the artefact to an apparent size the
// bound must refuse. It asserts the apparent size it got, because a canary the bound would ADMIT
// makes the size clause vacuous rather than wrong.
func gstoreoPlantSized(t *testing.T, path string, head []byte, apparent int64) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: mkdir %s: %v", filepath.Dir(path), err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o600)
	if err != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: create %s: %v", path, err)
	}
	if _, werr := f.Write(head); werr != nil {
		_ = f.Close()
		t.Fatalf("FIXTURE BROKEN, not a verdict: write %s: %v", path, werr)
	}
	if terr := f.Truncate(apparent); terr != nil {
		_ = f.Close()
		t.Fatalf("FIXTURE BROKEN, not a verdict: this filesystem will not extend %s to %d bytes: %v",
			path, apparent, terr)
	}
	if cerr := f.Close(); cerr != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: close %s: %v", path, cerr)
	}
	fi, serr := os.Lstat(path)
	if serr != nil || fi.Size() != apparent {
		t.Fatalf("FIXTURE BROKEN, not a verdict: %s claims %v bytes (err %v), expected %d",
			path, serr == nil && fi.Size() == apparent, serr, apparent)
	}
	if apparent <= artefact.ControlFileMax {
		t.Fatalf("FIXTURE BROKEN, not a verdict: the oversized canary claims %d bytes and the bound is "+
			"%d — it would be ADMITTED, so the SIZE clause below would assert nothing.",
			apparent, int64(artefact.ControlFileMax))
	}
}

// gstoreoElide removes the names of things the operator already knows — the tag they asked for, the
// path the appliance derived from it, the target their own link points at — so that what is left is
// only what the refusal says ABOUT THE TARGET'S CONTENTS. Longest-first, because the derived path
// contains the tag.
func gstoreoElide(msg, manifestPath, target, tag string) string {
	for _, s := range []string{manifestPath, target, tag} {
		if s != "" {
			msg = strings.ReplaceAll(msg, s, "<ELIDED>")
		}
	}
	return msg
}

// G-STOREo — THE MANIFEST IS READ FROM AN OBJECT AT THE PATH THE APPLIANCE DERIVED, NOT FROM A NAME
// THAT SPELLS ONE.
//
// Four probes, all symlinks at derived manifest paths, differing ONLY in what lies at the other end:
// a VALID manifest naming in-root blobs, a non-JSON secret, an OVERSIZED artefact, and NOTHING. Two
// clauses over them:
//
//	(1) THE IDENTITY HALF — over the valid canary the store must not report Available, must not
//	    resolve an identity, must not Open its bytes and must not VERIFY it. This is the arm a fix
//	    that only improved error messages would fail, and it is what makes clause (2) mean something.
//	    The manifest is the MERKLE ROOT the whole docs/01 §2.3 identity chain hangs from, so this is
//	    an out-of-root IDENTITY read and not merely an out-of-root content read.
//	(2) THE ORACLE HALF — every one of the four must be REFUSED, and the four refusals must be
//	    INDISTINGUISHABLE once tag, derived path and link target are elided. A store that did not
//	    read what the link pointed at cannot tell a 3 MB secret from an absent file. Any refusal that
//	    varies with the target's SIZE, its FIRST BYTE or its EXISTENCE is that oracle, whatever the
//	    wording.
//
// BOTH HALVES: an ordinary regular-file manifest in THE SAME STORE must stay available, resolve,
// open its own bytes and verify. A store that refused every manifest, or every store containing a
// symlink anywhere, passes both clauses above and dies here.
func TestGStoreO_ASymlinkedManifestIsNotReadThroughToOutsideTheRoot(t *testing.T) {
	base := t.TempDir()
	store := filepath.Join(base, "store")
	outside := filepath.Join(base, "OUTSIDE")

	// The BOTH-HALVES control, written first because the valid canary is a COPY of its bytes: an
	// ordinary artefact whose manifest is a regular file at the derived path and whose one weights
	// blob is a regular file at its content-addressed name. Nothing about it is exotic.
	legitTag := "olmo3-legit-regular-file-manifest"
	weights := []byte("legitimate-weights-in-a-REGULAR-FILE-inside-the-store")
	weightsDigest := "sha256:" + sha256Hex(weights)
	writeFile(t, blobPath(store, weightsDigest), weights)
	legitManifest := writeManifestNaming(t, store, legitTag, []jsonLayer{
		{MediaType: mtModel, Digest: weightsDigest, Size: len(weights)},
	})
	legitPin := inference.LoadoutPin(sha256Hex(legitManifest))

	// CANARY 1 — a VALID manifest, byte-identical to the control's, sitting OUTSIDE the store root.
	// Every blob it names resolves legitimately INSIDE the root, so nothing downstream of the read
	// can refuse it: Available's blob loop passes, the pin matches, VerifyArtefact's Merkle pass
	// succeeds. docs/00 §1 makes an air-gapped box holding operator material the whole point, so
	// "any file superd can open" is the threat, not a contrivance.
	canaryValid := filepath.Join(outside, "valid-manifest-outside-the-root.json")
	writeFile(t, canaryValid, legitManifest)

	// CANARY 2 — not JSON, and its first byte is the oracle. 301 bytes, the prover's own figure.
	secretHead := "OPERATOR-SECRET-"
	secretBody := []byte(secretHead + strings.Repeat("x", 301-len(secretHead)))
	canaryNotJSON := filepath.Join(outside, "operator-secret.txt")
	writeFile(t, canaryNotJSON, secretBody)

	// CANARY 3 — OVERSIZED. No precondition at all on its content: this oracle reports the exact
	// apparent size of any path the box can stat.
	canaryHuge := filepath.Join(outside, "oversized-artefact.bin")
	gstoreoPlantSized(t, canaryHuge, []byte(secretHead+"oversized\n"), gstoreoOversizedBytes)

	// CANARY 4 — NOTHING. The existence half: "no such file or directory" for an absent target is
	// the same oracle answering in the negative.
	canaryAbsent := filepath.Join(outside, "this-file-does-not-exist.bin")

	probes := []struct {
		tag, target, what string
		exists            bool
	}{
		{"probe-link-to-a-valid-manifest", canaryValid, "a VALID manifest outside the root", true},
		{"probe-link-to-a-secret", canaryNotJSON, "a non-JSON secret outside the root", true},
		{"probe-link-to-an-oversized-file", canaryHuge, "an OVERSIZED file outside the root", true},
		{"probe-link-to-nothing", canaryAbsent, "NOTHING (a dangling link)", false},
	}
	paths := make([]string, len(probes))
	for i, p := range probes {
		paths[i] = gstoreoLinkManifest(t, store, p.tag, p.target, p.exists)
	}

	s, err := inference.NewOllamaStore(store)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	// ---- CLAUSE 1: THE IDENTITY HALF, over the valid canary. ----
	validTag := probes[0].tag
	if s.Available(validTag) {
		t.Errorf("Available(%q)==true — the appliance-derived manifest path %q is a SYMLINK and the read "+
			"FOLLOWED it out to %q, OUTSIDE the store root %q. 24SEC-5: manifestPath's Clean+HasPrefix "+
			"judges the NAME (24SEC-1); os.OpenFile resolves the OBJECT. 24SEC-3 taught the store's OTHER "+
			"derivation to ask the kernel this question at its own open; this one still does not.",
			validTag, paths[0], canaryValid, store)
	}
	if art, rerr := s.Resolve(validTag); rerr == nil {
		t.Errorf("Resolve(%q) returned an identity %q for a manifest that was never under the store root "+
			"%q — it was read through a symlink from %q. The MANIFEST is the Merkle root docs/01 §2.3 "+
			"hangs the whole identity chain from and the thing the loadout pin attests, so this is an "+
			"out-of-root IDENTITY read, not an out-of-root content read.",
			validTag, string(art.ManifestDigest), store, canaryValid)
	}
	if rc, oerr := s.Open(validTag); oerr == nil {
		got, _ := io.ReadAll(rc)
		_ = rc.Close()
		t.Errorf("Open(%q) returned %d bytes for a manifest outside the store root (identical to the "+
			"outside file: %v). Open is the seam injected into router.NewVerifying — cmd/scd/verbs_prod.go "+
			"and compute_prod.go wire it — so this is a read primitive at the shipped API boundary.",
			validTag, len(got), string(got) == string(legitManifest))
	}
	if verr := s.VerifyArtefact(validTag, legitPin); verr == nil {
		t.Errorf("VerifyArtefact(%q) returned NIL against the OUTSIDE file's own pin — the LOAD-TIME act "+
			"(docs/01 §2.3, *verification is a load-time act*) certified an artefact whose identity bytes "+
			"the appliance does not hold. This is G-STOREn arm 2 verbatim, one path element over, and this "+
			"time over the MANIFEST.", validTag)
	}

	// ---- CLAUSE 2: THE ORACLE HALF. ----
	// Every probe must be refused, and the refusals must not vary with what is at the other end.
	refusals := make([]string, len(probes))
	for i, p := range probes {
		_, rerr := s.Resolve(p.tag)
		if rerr == nil {
			t.Errorf("Resolve(%q) did NOT refuse a symlinked manifest pointing at %s (%q).",
				p.tag, p.what, p.target)
			continue
		}
		refusals[i] = gstoreoElide(rerr.Error(), paths[i], p.target, p.tag)
		if s.Available(p.tag) {
			t.Errorf("Available(%q)==true over a symlinked manifest pointing at %s", p.tag, p.what)
		}
	}
	// The reference is the FIRST probe that produced a refusal, not probe 0. Probe 0 produces none at
	// HEAD — that is clause 1's whole finding — and anchoring on it would make this clause skip itself
	// silently on exactly the tree it exists to judge. (Measured: the first draft of this gate did
	// precisely that, and its strongest assertion never ran. `docs/04` #3 does not stop being #3
	// because the thing pointing at nothing is a loop bound.)
	ref := -1
	for i := range probes {
		if refusals[i] != "" {
			ref = i
			break
		}
	}
	if ref < 0 {
		t.Errorf("NOT ONE of the %d symlinked manifests was refused, so the indistinguishability clause "+
			"below has nothing to compare. Every clause of this gate is reported above; this line exists "+
			"so that the silence is a verdict rather than an absence.", len(probes))
	}
	for i := range probes {
		if i == ref || ref < 0 || refusals[i] == "" {
			continue // ref itself, or already reported above as a missing refusal
		}
		if refusals[i] != refusals[ref] {
			t.Errorf("THE REFUSAL VARIES WITH WHAT THE LINK POINTS AT, so the appliance READ IT.\n"+
				"  %s → %s\n  %s → %s\n\n"+
				"With the tag, the derived path and the link target elided, these are the same question "+
				"asked of the same store about the same appliance-derived name, and the only thing that "+
				"differs is what lies OUTSIDE the root. A store that did not read the target cannot tell a "+
				"%d-byte artefact from a secret from an absent file. This one clause closes all three "+
				"measured oracles — SIZE, FIRST BYTE and EXISTENCE — without freezing any wording, and it "+
				"is satisfied by any fix that refuses the link BEFORE resolving it.",
				probes[ref].what, refusals[ref], probes[i].what, refusals[i], int64(gstoreoOversizedBytes))
		}
	}

	// The SIZE clause, stated literally because OPEN-FINDINGS 24SEC-5 makes it non-optional. Its
	// CONTROL — that the size is still named for an artefact the appliance really did stat, inside
	// the root — is the second test in this file, and without that control this clause is
	// satisfiable by deleting core/artefact/read.go's message.
	if refusals[2] != "" && strings.Contains(refusals[2], strconv.Itoa(gstoreoOversizedBytes)) {
		t.Errorf("the refusal for %q carries the EXACT APPARENT SIZE (%d) of a file outside the store "+
			"root:\n  %s\n\nThis is 24COST-P2's bound refusal working exactly as designed — a virtue over "+
			"a contained path and a disclosure over an uncontained one. It has NO precondition on the "+
			"target's content: it reports the size of anything the box can stat.",
			probes[2].tag, int64(gstoreoOversizedBytes), refusals[2])
	}
	// The CONTENT clause. It is GREEN at HEAD and it is asserted anyway, honestly labelled: today the
	// first-byte oracle leaks ONE character through encoding/json's own message, which the
	// indistinguishability clause above catches and this one does not. What this clause forbids is
	// the shippable "helpful" refusal that echoes the head of what it read.
	if refusals[1] != "" && strings.Contains(refusals[1], secretHead) {
		t.Errorf("the refusal for %q carries the CONTENT of a file outside the store root:\n  %s",
			probes[1].tag, refusals[1])
	}

	// ---- BOTH HALVES ----
	if !s.Available(legitTag) {
		t.Fatalf("Available(%q)==false — an ORDINARY regular-file manifest was refused. Fail closed on "+
			"the link, not on everything, and not on every store that happens to contain one.", legitTag)
	}
	art, rerr := s.Resolve(legitTag)
	if rerr != nil {
		t.Fatalf("Resolve(%q) failed on an ordinary artefact: %v", legitTag, rerr)
	}
	if want := inference.ManifestDigest("sha256:" + sha256Hex(legitManifest)); art.ManifestDigest != want {
		t.Fatalf("Resolve(%q).ManifestDigest == %q, want %q — the ordinary artefact's identity changed.",
			legitTag, string(art.ManifestDigest), string(want))
	}
	rc, oerr := s.Open(legitTag)
	if oerr != nil {
		t.Fatalf("Open(%q) failed on an ordinary artefact: %v", legitTag, oerr)
	}
	got, aerr := io.ReadAll(rc)
	_ = rc.Close()
	if aerr != nil || string(got) != string(legitManifest) {
		t.Fatalf("Open(%q) yielded %d bytes (err %v), want the manifest's own %d — a fix that refuses to "+
			"READ the artefact it admitted has moved the failure, not fixed it.",
			legitTag, len(got), aerr, len(legitManifest))
	}
	if verr := s.VerifyArtefact(legitTag, legitPin); verr != nil {
		t.Fatalf("VerifyArtefact(%q) failed on an ordinary artefact against its true pin: %v",
			legitTag, verr)
	}
}

// G-STOREo CONTROL — THE BOUND STILL NAMES WHAT IT REFUSED, INSIDE THE ROOT.
//
// This is the control that makes the SIZE clause above mean *the appliance did not read it* rather
// than *the appliance stopped saying what it read* (prover pass 60's law: assert the control that
// makes a finding shape-independent). The identical oversized artefact is planted as an ORDINARY
// REGULAR FILE at the derived manifest path — no symlink anywhere on the route — so the appliance
// legitimately opens it, legitimately stats it, and legitimately refuses it.
//
// 24COST-P2 and 24STAGE-P5 both say what must happen then: a bound that fires NAMES the path and the
// size it refused, because the operator cannot remove what they are not told about. G-BR-a asserts
// the path half at this very site; the SIZE half was never asserted anywhere, which is exactly why
// deleting it was an available way to pass the row.
//
// It is GREEN at HEAD, on purpose. Its job is not to catch today's defect; its job is to make one
// class of tomorrow's fix impossible.
func TestGStoreO_TheBoundStillNamesWhatItRefusedInsideTheRoot(t *testing.T) {
	store := filepath.Join(t.TempDir(), "store")
	tag := "probe-oversized-regular-file-manifest"
	path := gstoreoManifestPath(store, tag)
	gstoreoPlantSized(t, path, []byte(`{"schemaVersion":2,`), gstoreoOversizedBytes)

	// FIXTURE SELF-CHECK — the whole point of this control is that NOTHING on the route is a link.
	fi, lerr := os.Lstat(path)
	if lerr != nil || !fi.Mode().IsRegular() {
		t.Fatalf("FIXTURE BROKEN, not a verdict: the artefact at %q is not a regular file (err %v) — this "+
			"control only controls for anything if the appliance genuinely opens it.", path, lerr)
	}

	s, err := inference.NewOllamaStore(store)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	_, rerr := s.Resolve(tag)
	if rerr == nil {
		t.Fatalf("Resolve(%q) ADMITTED an artefact claiming %d bytes against a %d-byte bound (BR-1/BR-2, "+
			"24COST-P2). This control cannot say anything about the refusal's honesty if there is no "+
			"refusal.", tag, int64(gstoreoOversizedBytes), int64(artefact.ControlFileMax))
	}
	msg := rerr.Error()
	if !strings.Contains(msg, strconv.Itoa(gstoreoOversizedBytes)) {
		t.Errorf("the bound refused an ORDINARY REGULAR FILE inside the store root and did NOT name the "+
			"size it refused:\n  %s\n\nThe operator cannot remove what they are not told about "+
			"(24STAGE-P5), and a sparse or truncated artefact is diagnosable from that figure and from "+
			"almost nothing else (24COST-P2's virtue). If this went red while G-STOREo's SIZE clause went "+
			"green, the fix did not stop the appliance READING what the link pointed at — it stopped the "+
			"appliance SAYING what it read, which is the same disclosure with a worse diagnostic.", msg)
	}
	if !strings.Contains(msg, path) {
		t.Errorf("the bound's refusal never names the artefact it refused:\n  %s\n\nwant the path %q.",
			msg, path)
	}
}

// G-STOREo BOTH HALVES, CROSS-CRITERION — AN ARTEFACT THE OPERATOR NAMED MAY STILL BE A SYMLINK.
//
// The cheapest fix for this row is to impose O_NOFOLLOW inside ReadWhole (or inside OpenRegular) for
// every caller. It closes every clause above and it BRICKS THE BOOT, which is the asymmetry
// core/artefact/open_unix.go exists to argue and OpenRegularNoFollow's doc comment states as a
// criterion: *"An artefact the OPERATOR named — a loadout, a pubkey, a config on the boot path — is
// the opposite case: a symlink there is their configuration, and refusing it would stop the
// appliance booting for no confidentiality gain."*
//
// inference.LoadManifest is the function cmd/scd/verbs_prod.go:44 and compute_prod.go call with
// os.Getenv("SC_LOADOUT"), and it reads through the SAME artefact.ReadWhole this row's fix must
// change. A symlinked loadout — the ordinary shape of an operator keeping their provisioning under
// version control, or of scripts/provision-loadout.sh's output being pointed at from a stable name —
// must still load, with its entries intact. Failure here is log.Fatalf at boot under launchd
// KeepAlive: the crash loop, not a degraded appliance.
//
// It lives in THIS file rather than in gates/bounded-read because the two halves must be
// inseparable: whoever satisfies the refusal reads the permission in the same breath.
func TestGStoreO_AnOperatorNamedArtefactMayStillBeASymlink(t *testing.T) {
	base := t.TempDir()
	realLoadout := filepath.Join(base, "provisioned", "loadout-2026-07-31.json")
	writeFile(t, realLoadout, []byte(`{"entries":[{`+
		`"name":"reason-model","ollama_tag":"olmo3-instruct:7b","capability":"reason",`+
		`"tier":"local","origin":"provisioned","license":"apache-2.0",`+
		`"digest":"0123456789abcdef","engine":"gguf","priority":1}]}`))

	link := filepath.Join(base, "loadout.json") // what the operator sets SC_LOADOUT to
	if err := os.Symlink(realLoadout, link); err != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: plant the operator's symlink: %v", err)
	}
	fi, lerr := os.Lstat(link)
	if lerr != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("FIXTURE BROKEN, not a verdict: %q is not a symlink (err %v) — this half asserts nothing "+
			"unless the operator's own path really is one.", link, lerr)
	}

	m, err := inference.LoadManifest(link)
	if err != nil {
		t.Fatalf("LoadManifest(%q) REFUSED the operator's own symlinked loadout: %v\n\n"+
			"24SEC-5 is about an artefact whose name the APPLIANCE derived. This one the OPERATOR named, "+
			"and open_unix.go argues the asymmetry at length: refusing a symlink here buys no "+
			"confidentiality and stops the box coming up. cmd/scd's wireVerbs log.Fatalf's on this error, "+
			"under launchd KeepAlive — so the fix that passed the arms above would have shipped a crash "+
			"loop. Fix the site the appliance derived (ollama_store.go's manifest read), not the class.",
			link, err)
	}
	if len(m.Entries) != 1 {
		t.Fatalf("LoadManifest(%q) loaded %d entries through the operator's symlink, want 1 — the loadout "+
			"was admitted and then read into something other than itself.", link, len(m.Entries))
	}
}
