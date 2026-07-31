//go:build gate

// Gate STORE — G-STOREk. OPEN-FINDINGS 24SEC-2 (HIGH, prover pass 49, RUN not READ).
//
// THE MEASURED DEFECT: the tag→path derivation was hardened by 24SEC-1 (validateTag + a post-Join
// containment check, gated by G-STOREi) and the DIGEST→path derivation one function over was not.
// `blobPath` is a bare join of the digest onto <root>/blobs with no shape check and no containment
// check, and the digest it joins comes from the manifest FILE's JSON — data the appliance READS,
// not a value it derived. So a manifest naming a traversing layer digest sends the store's presence
// stat and its content hash OUTSIDE the store root, and the refusal prints the outside file's
// sha256 into an operator-facing message: a read primitive PLUS a content oracle.
//
// WHY NO EXISTING GATE SEES IT — recorded so this gate is not mistaken for a duplicate. G-STOREi
// (24SEC-1) is pointed at the TAG→path derivation. gates/loadverify varies blob CONTENT; 24COST-P7
// varied blob ENTRY TYPE; NOTHING has ever varied THE NAME THE MANIFEST ASKS FOR, because every
// fixture in this exam writes a well-formed digest — the exam models a digest as an opaque content
// address the store itself produced, which is true of a store the appliance populated and false of
// the file the appliance reads. `gates/STORE` ran GREEN in the pass that measured this.
//
// This gate observes the CONTAINMENT half of the fix property (the half that holds even if a future
// format widens digest syntax). The SHAPE-at-source half is G-STOREl, a separate gate, so that each
// half has an observer a mutant on the other cannot satisfy. Honest ceiling recorded in
// gates/STORE/CONTRACT.md's change log, same as G-STOREi's.
package storegate

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/services/inference"
)

// writeManifestNaming writes a manifest at the documented default path for `tag` naming exactly the
// given layers, plus a genuine, present, content-addressed config blob (so the artefact is
// well-formed in every respect EXCEPT the layer digest under test — no gate arm here may turn on
// blobless-ness, which G-STOREf already owns). It returns the manifest's raw bytes, whose bare-hex
// sha256 is the LoadoutPin VerifyArtefact takes.
//
// It takes the layer entries LITERALLY: the caller supplies the digest STRING it wants in the file,
// which is the whole point — every other fixture in this package derives the digest from content it
// just wrote and therefore cannot express the row this finding needs.
func writeManifestNaming(t *testing.T, store, tag string, layers []jsonLayer) []byte {
	t.Helper()
	cfg := []byte(`{"engine":"gguf"}`)
	cfgDigest := "sha256:" + sha256Hex(cfg)
	writeFile(t, blobPath(store, cfgDigest), cfg)

	man := jsonManifest{
		SchemaVersion: 2,
		MediaType:     "application/vnd.docker.distribution.manifest.v2+json",
		Config:        jsonLayer{MediaType: mtConfig, Digest: cfgDigest, Size: len(cfg)},
		Layers:        layers,
	}
	b, err := json.MarshalIndent(man, "", "  ")
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	writeFile(t, filepath.Join(store, "manifests", "registry.ollama.ai", "library", tag, "latest"), b)
	return b
}

// G-STOREk — A DIGEST THE MANIFEST NAMES MUST NOT REACH A FILE OUTSIDE THE STORE ROOT.
//
// The fixture plants a canary OUTSIDE the root and a manifest INSIDE it whose one layer digest
// derives to that canary. Three effects, none of them a token or a message match for its own sake:
//
//	(1) PRESENCE — Available stats every named blob. If it reports true, the stat reached outside
//	    the root and the store is advertising for serving a file it must never touch: an existence
//	    oracle on the whole filesystem, at the cheap per-routing-decision call.
//	(2) CONTENT — VerifyArtefact must fail closed, AND its error must not carry the canary's sha256.
//	    Failing closed alone is NOT the property and would pass today: the pre-fix store fails too,
//	    *after* opening, reading and hashing the outside file, and prints that hash in the refusal.
//	    The disclosure assertion is what separates "refused" from "refused without reading".
//	(3) IDENTITY — the escape must not survive as a resolved artefact identity either.
//
// BOTH HALVES: a genuine content-addressed artefact in THE SAME STORE must stay available, resolve
// and verify. A blobPath that refused every digest, or a containment check anchored at the wrong
// root, would pass (1)–(3) vacuously and fails here.
func TestGStoreK_TraversingBlobDigestNeverReachesOutsideTheRoot(t *testing.T) {
	base := t.TempDir()
	store := filepath.Join(base, "store")

	// The canary: a file OUTSIDE the store root whose bytes the resolver must never read and whose
	// hash it must never disclose. In the appliance this is any file superd can open — docs/00 §1
	// makes an air-gapped box holding operator material the whole point.
	secret := []byte("OPERATOR-SECRET-the-artefact-resolver-must-never-read-this-file")
	secretHash := sha256Hex(secret)
	canary := filepath.Join(base, "OUTSIDE", "operator-secret.txt")
	writeFile(t, canary, secret)

	// The traversing digest. blobPath welds "sha256-" onto the first element, so `sha256:../x`
	// yields the LITERAL name `sha256-..` and NOT a traversal — a reviewer reasoning statically
	// would plausibly conclude the prefix defeats this. It does not; it costs exactly one extra
	// `../`, and that is precisely why this gate asserts its own aim below rather than trusting the
	// count. (24SEC-2 names this as the mechanism detail that defeats reasoning-without-execution.)
	evilDigest := "sha256:../../../../OUTSIDE/operator-secret.txt"

	// FIXTURE SELF-CHECK — the gate must fail LOUDLY if it is not aimed at the canary, rather than
	// pass because its traversal fell short. A gate whose fixture silently misses is the "mutated
	// nothing and reported success" shape (docs/04 #3) wearing a gate's clothes.
	if got := filepath.Clean(blobPath(store, evilDigest)); got != canary {
		t.Fatalf("FIXTURE BROKEN, not a verdict: the traversing digest derives %q, but the canary is "+
			"at %q — this gate would pass without ever pointing outside the root. Fix the fixture.",
			got, canary)
	}

	evilTag := "olmo3-traversing"
	evilManifest := writeManifestNaming(t, store, evilTag, []jsonLayer{
		// Size is what a hostile/corrupt manifest would state; nothing may key off it.
		{MediaType: mtModel, Digest: evilDigest, Size: len(secret)},
	})
	// The manifest's TRUE pin, so VerifyArtefact step (1) passes and step (2) — the blob loop — is
	// actually reached. A wrong pin would fail at step (1) and this gate would prove nothing.
	evilPin := inference.LoadoutPin(sha256Hex(evilManifest))

	// BOTH-HALF control, in the SAME store: an ordinary content-addressed artefact.
	legitTag := "olmo3-legit"
	legitWeights := []byte("legitimate-weights-INSIDE-the-store")
	legitDigest := "sha256:" + sha256Hex(legitWeights)
	writeFile(t, blobPath(store, legitDigest), legitWeights)
	legitManifest := writeManifestNaming(t, store, legitTag, []jsonLayer{
		{MediaType: mtModel, Digest: legitDigest, Size: len(legitWeights)},
	})
	legitPin := inference.LoadoutPin(sha256Hex(legitManifest))

	s, err := inference.NewOllamaStore(store)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	// (1) PRESENCE — the stat must not reach outside the root.
	if s.Available(evilTag) {
		t.Errorf("Available(%q)==true — the presence check followed a manifest-supplied digest to %q, "+
			"OUTSIDE the store root %q. 24SEC-2: blobPath joins the digest with no containment check, so "+
			"the routing oracle is an existence oracle over the whole filesystem.",
			evilTag, canary, store)
	}

	// (2) CONTENT — fail closed, and do it WITHOUT reading the file.
	verifyErr := s.VerifyArtefact(evilTag, evilPin)
	if verifyErr == nil {
		t.Errorf("VerifyArtefact(%q) returned nil against the manifest's own true pin — a manifest "+
			"naming a blob outside the store root verified", evilTag)
	} else if strings.Contains(verifyErr.Error(), secretHash) {
		t.Errorf("VerifyArtefact(%q) failed closed but DISCLOSED the canary's sha256 in its refusal:\n"+
			"  %v\n"+
			"The store OPENED, READ and HASHED %q — a file outside its root — and printed that file's "+
			"digest into an operator-facing message. 24SEC-2: a read primitive PLUS a content oracle. "+
			"Failing closed AFTER reading is not the property; the derivation must be refused BEFORE the "+
			"open.", evilTag, verifyErr, canary)
	}
	if verifyErr != nil && strings.Contains(verifyErr.Error(), string(secret)) {
		t.Errorf("VerifyArtefact(%q) refusal carries the canary's CONTENT verbatim: %v", evilTag, verifyErr)
	}

	// (3) IDENTITY — the escape must not survive as a resolved artefact either.
	if art, err := s.Resolve(evilTag); err == nil {
		for _, b := range art.Blobs {
			if b.Digest == evilDigest {
				t.Errorf("Resolve(%q) succeeded and carries the traversing digest %q as a resolved "+
					"BlobRef — every downstream consumer of Artefact.Blobs inherits the escape",
					evilTag, evilDigest)
			}
		}
	}

	// BOTH HALVES — a guard that refused everything, or one anchored at the wrong root, dies here.
	if !s.Available(legitTag) {
		t.Fatalf("Available(%q)==false — the containment guard rejected an ORDINARY content-addressed "+
			"digest. Fail closed on the escape, not on everything.", legitTag)
	}
	if _, err := s.Resolve(legitTag); err != nil {
		t.Fatalf("Resolve(%q) failed on an ordinary artefact: %v", legitTag, err)
	}
	if err := s.VerifyArtefact(legitTag, legitPin); err != nil {
		t.Fatalf("VerifyArtefact(%q) failed on an ordinary artefact against its true pin: %v", legitTag, err)
	}
}
