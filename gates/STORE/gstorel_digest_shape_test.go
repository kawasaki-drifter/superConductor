//go:build gate

// Gate STORE — G-STOREl. OPEN-FINDINGS 24SEC-2 (HIGH), the SHAPE-AT-SOURCE half.
//
// 24SEC-2's fix property has TWO halves THAT FAIL DIFFERENTLY, and this is the first: a value that
// is not a digest is not a digest, and the manifest is where that is decided — the same place
// loadManifest already judges a manifest for zero-blob-ness (G-STOREf). The second half is
// containment at the derivation (G-STOREk).
//
// WHY TWO GATES AND NOT ONE. The two halves are defence in depth, and G-STOREi's acceptance recorded
// the ceiling that creates: an EFFECT gate over a doubly-guarded escape stays green when either
// guard survives, so no single-guard mutant can red it. Splitting the halves buys back the
// attribution — this gate drives a malformed digest that is NOT a traversal (`sha256:not-a-digest`
// joins to a path INSIDE the root), so the containment check cannot satisfy it and a mutant on the
// shape check reds HERE and only here. That is the docs/04 lesson from REVIEW-f-r13-1: under
// defence in depth the mutant's unit is the INVARIANT, so leave the sibling guard standing and let
// the RED attribute.
//
// SCOPE, deliberately not widened. This gate asserts refusal only for values that are
// UNAMBIGUOUSLY not a sha256 digest: a path, non-hex characters, and an empty hex. It does NOT
// assert a length, a lowercase requirement, or a fixed algorithm name — those are strictness
// questions the measured finding does not require, and freezing them here would make the gate about
// syntax taste rather than about the primitive. Recorded so a later round does not read the
// omission as an oversight.
//
// NO SUBTESTS, on purpose. OPEN-FINDINGS 24MUT-P15 measured that the exam's coverage route judges
// only `${pattern%%/*}` — the head of a `-run` pattern — so a `.gate` naming a subtest carries a
// tail nothing in this repository has ever checked. A flat test has no tail.
package storegate

import (
	"path/filepath"
	"strings"
	"testing"

	"superconductor/services/inference"
)

// G-STOREl — A MANIFEST WHOSE NAMED DIGEST IS NOT A DIGEST IS REFUSED, NOT CARRIED.
//
// Observed through Resolve, which is the cheap manifest-parse path every public method reaches the
// filesystem through (loadManifest). The pre-fix store parses these manifests happily and hands the
// caller an Artefact whose BlobRef.Digest is a filesystem path fragment — the value blobPath then
// joins. Refusing at the parse is what makes the class closed rather than this instance.
func TestGStoreL_AManifestDigestThatIsNotADigestIsRefused(t *testing.T) {
	cases := []struct {
		name   string
		digest string
		why    string
	}{
		{
			"traversal",
			"sha256:../../../../etc/hosts",
			"a path fragment welded to the algorithm prefix — 24SEC-2's measured primitive",
		},
		{
			"relative-path-no-prefix",
			"../../../../etc/hosts",
			"no algorithm at all; joins under blobs/ and climbs straight out",
		},
		{
			"non-hex",
			"sha256:not-a-digest",
			"stays INSIDE the root, so ONLY a shape check can see it — this is the case that " +
				"attributes a shape-guard mutant",
		},
		{
			"empty-hex",
			"sha256:",
			"an empty content address; blobs/sha256- names a directory-adjacent file, and a manifest " +
				"that names nothing is docs/04 #6 one level below G-STOREf",
		},
		{
			// ADDED AT ACCEPTANCE, 2026-07-31, on the builder's H-24SEC-2-4 (gates/STORE/CONTRACT.md
			// records the reason; docs/03 §6). The builder flagged that validateDigest now refuses a
			// LAYER whose digest is the empty string — a behaviour change no gate and no finding asked
			// for — and flagged it rather than hiding it. It is the right behaviour and it had no
			// observer: BEFORE the fix an empty layer digest entered the blob set as a BlobRef naming
			// nothing, blobPath joined "" onto the blobs directory and derived THE DIRECTORY ITSELF,
			// os.Stat succeeded on it with a non-zero size, and Available reported TRUE. That is
			// docs/04 #6 — a manifest naming a blob that is nothing reads as loadable — one level
			// below G-STOREf's blobless-manifest guard, exactly as the builder argued.
			"empty-layer-digest",
			"",
			"a layer naming nothing at all; it derived the blobs DIRECTORY, which stats non-empty, so " +
				"the routing oracle read TRUE over an artefact with no weights",
		},
		{
			"absolute",
			"sha256:/etc/hosts",
			"an absolute path; filepath.Join drops the leading separator and reasoning about that is " +
				"exactly the reasoning-without-execution 24SEC-2 warns about",
		},
	}

	for _, c := range cases {
		base := t.TempDir()
		store := filepath.Join(base, "store")

		manifest := writeManifestNaming(t, store, "olmo3-malformed", []jsonLayer{
			{MediaType: mtModel, Digest: c.digest, Size: 1},
		})
		pin := inference.LoadoutPin(sha256Hex(manifest))

		s, err := inference.NewOllamaStore(store)
		if err != nil {
			t.Fatalf("[%s] setup: %v", c.name, err)
		}

		art, err := s.Resolve("olmo3-malformed")
		if err == nil {
			t.Errorf("[%s] Resolve succeeded on a manifest naming %q, which is not a digest (%s). "+
				"24SEC-2 half (1): the shape belongs at the source — loadManifest, where the manifest is "+
				"already judged. Resolve returned %d blob(s), digests %v: every downstream consumer now "+
				"holds a filesystem path fragment the store will join.",
				c.name, c.digest, c.why, len(art.Blobs), digestsOf(art.Blobs))
		}
		if s.Available("olmo3-malformed") {
			t.Errorf("[%s] Available==true over a manifest naming %q — the routing oracle advertised an "+
				"artefact whose named blob is not a content address", c.name, c.digest)
		}
		if err := s.VerifyArtefact("olmo3-malformed", pin); err == nil {
			t.Errorf("[%s] VerifyArtefact returned nil against the manifest's true pin over a named "+
				"digest %q — an artefact verified without a content address to verify against",
				c.name, c.digest)
		}
	}

	// BOTH HALVES — an ordinary content-addressed digest must still resolve, be available and
	// verify. A shape check that refused every digest (or one anchored on the wrong string) passes
	// every arm above and dies here.
	base := t.TempDir()
	store := filepath.Join(base, "store")
	weights := []byte("legitimate-weights-INSIDE-the-store")
	digest := "sha256:" + sha256Hex(weights)
	writeFile(t, blobPath(store, digest), weights)
	manifest := writeManifestNaming(t, store, "olmo3-legit", []jsonLayer{
		{MediaType: mtModel, Digest: digest, Size: len(weights)},
	})
	pin := inference.LoadoutPin(sha256Hex(manifest))

	s, err := inference.NewOllamaStore(store)
	if err != nil {
		t.Fatalf("both-half setup: %v", err)
	}
	art, err := s.Resolve("olmo3-legit")
	if err != nil {
		t.Fatalf("Resolve failed on an ordinary content-addressed artefact: %v — the shape check must "+
			"refuse a non-digest, not every digest", err)
	}
	if !hasDigest(digestsOf(art.Blobs), digest) {
		t.Fatalf("Resolve dropped the ordinary layer digest %q; got %v", digest, digestsOf(art.Blobs))
	}
	if !s.Available("olmo3-legit") {
		t.Fatalf("Available==false on an ordinary content-addressed artefact")
	}
	if err := s.VerifyArtefact("olmo3-legit", pin); err != nil {
		t.Fatalf("VerifyArtefact failed on an ordinary artefact against its true pin: %v", err)
	}
	// And the ordinary digest must still be lowercase-hex-shaped, so the both-half arm is not
	// quietly asserting something weaker than the arms above reject.
	if _, hex, ok := strings.Cut(digest, ":"); !ok || len(hex) != 64 {
		t.Fatalf("both-half fixture is not a real sha256 digest: %q", digest)
	}
}

// digestsOf projects a resolved blob set onto its digest strings.
func digestsOf(blobs []inference.BlobRef) []string {
	out := make([]string, 0, len(blobs))
	for _, b := range blobs {
		out = append(out, b.Digest)
	}
	return out
}
