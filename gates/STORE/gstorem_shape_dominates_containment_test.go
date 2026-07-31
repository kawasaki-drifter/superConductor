//go:build gate

// Gate STORE — G-STOREm. OPEN-FINDINGS 24SEC-4 (MED, REVIEWER lane, prover pass 58), added at the
// 24SEC-2 acceptance because the acceptance itself exposed a hole in this CONTRACT's own coverage.
//
// WHAT THE ACCEPTANCE EXPOSED. 24SEC-2's fix shipped two defence-in-depth guards: SHAPE at the source
// (validateDigest, called on every digest entering the blob set in loadManifest) and CONTAINMENT at
// the derivation (blobPath refuses a path outside <root>/blobs/). The CONTRACT said G-STOREk "owns
// CONTAINMENT". Measured at acceptance, in a clone, three ways — the prover's exhaustive sweep (every
// 1-, 2- and 3-token concatenation of a 24-token adversarial alphabet: 88 shape-ACCEPTED, of which
// containment REFUSED 0), the builder's two-arm control, and this reviewer's own re-run — deleting the
// containment guard ALONE leaves G-STOREk green, every other gate in the tree green, the unit's own
// tests green and `just gates` byte-identical. THE TWO GUARDS ARE NOT SYMMETRIC: shape strictly
// DOMINATES containment, so a containment-only mutant is VACUOUS and no gate in the tree could
// distinguish "containment present" from "containment absent". That is 24SEC-4, and it is why
// gates/STORE/mutants/ carries no containment-only mutant — a recorded, justified absence.
//
// WHAT THIS GATE IS FOR. A justified absence is only honest while its justification is TRUE, and the
// justification is a property of the CODE, not a fact about one afternoon: `the shape rule admits
// nothing the containment guard would refuse`. Left in prose it is a comment, and docs/04 #5 is the
// antipattern where a comment defeated the reviewer's own self-check. This gate is that justification
// as an executable assertion. It does NOT assert a security property the other gates already carry —
// it asserts the DOMINANCE that makes the missing mutant's absence defensible, and it reds the moment
// dominance ends.
//
// A RED HERE IS A BOOKKEEPING EXPIRY, NOT NECESSARILY A BREACH — the failure messages say so at the
// point of failure, because a future round reading a red gate named for containment will otherwise
// reach for the wrong conclusion. If dominance ends, the appliance may well still be safe (that is
// exactly what the containment guard is FOR); what has ended is the exam's licence to omit the
// containment-only mutant. This gate therefore also checks, at that moment, that containment really
// does refuse — so it degrades into a live security assertion rather than a mere alarm.
//
// THE EXPOSED ROUND, named by 24SEC-4: the one that widens the shape rule for a new digest format —
// a new algorithm, a longer digest, a multihash suffix, or a SHARDED blob layout (`blobs/sha256-ab/cd…`,
// which real content-addressed stores commonly use and which requires admitting `/`). G-STOREl's own
// header records the shape rule as deliberately permissive and NOT frozen on length, case or
// algorithm, which makes a widening likelier than not.
//
// NO SUBTESTS, on purpose (24MUT-P15: the exam's coverage route judges only `${pattern%%/*}`, so a
// `.gate` naming a subtest carries a tail nothing in this repository has ever checked).
package storegate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/services/inference"
)

// mirrorBlobName is the on-disk blob NAME the Ollama layout gives a digest: the first `:` becomes
// `-`. It mirrors the production derivation deliberately — and the mirror is NOT trusted. Every
// admitted digest whose mirror lands inside the blob directory is then CONFIRMED against production
// by planting a file at the mirrored path and requiring Available to find it (see the gate body). A
// mirror that drifted from production would therefore fail LOUDLY rather than quietly certify a
// containment claim about a derivation the store no longer performs.
//
// It is a separate function from helpers_test.go's blobPath, which slices off a literal "sha256:"
// prefix and would panic on most of this corpus.
func mirrorBlobName(digest string) string {
	return strings.Replace(digest, ":", "-", 1)
}

// G-STOREm — NO DIGEST THE SHAPE RULE ADMITS DERIVES A PATH OUTSIDE THE BLOB DIRECTORY.
//
// For each candidate the gate builds a real store, writes a manifest naming that literal string as
// its one layer digest, and asks the PRODUCTION resolver to classify it:
//
//	REFUSED (Resolve errors)  — the shape rule rejected it. Dominance holds for this candidate
//	                            trivially: containment is never consulted.
//	ADMITTED (Resolve succeeds) — the shape rule let it through, so the derivation WILL run on it.
//	                            Two things must then hold: (a) the derived path stays under
//	                            <root>/blobs/, and (b) production's derivation is the one this gate
//	                            modelled — established by EFFECT, by planting a non-empty file at the
//	                            mirrored path and requiring Available to report true.
//
// ANTI-VACUITY, three ways, because a corpus-driven gate is the easiest kind to make pass by
// accident: at least one candidate must be ADMITTED (a shape rule that refused everything would
// otherwise satisfy every assertion above), at least one must be REFUSED (a shape rule that admitted
// everything must not read as "dominance holds" merely because nothing in the corpus escapes), and
// every ADMITTED candidate must be positively confirmed to resolve to where this gate says it does.
func TestGStoreM_NoShapeAdmittedDigestLeavesTheBlobDirectory(t *testing.T) {
	// The corpus. Two families, and the gate does NOT declare which family a candidate belongs to —
	// production classifies it. Declaring it here would make this a test of the reviewer's beliefs
	// about validateDigest rather than an observation of it, and would have to be re-declared by
	// hand at exactly the moment the rule widens, which is the moment it must not be.
	corpus := []string{
		// Well-formed content addresses. These must be ADMITTED or the anti-vacuity arm bites.
		"sha256:" + strings.Repeat("ab", 32),
		"sha256:aa",
		"sha256:AA",
		"SHA256:aabb",
		"md5:0123456789abcdef",
		"blake3:ff",
		"x:0",

		// Escapers that a widening would plausibly admit. THE FIRST IS THE ONE THAT MATTERS: it is
		// pure {hex, '/', '.'}, so a shape rule widened for a SHARDED blob layout admits it, and its
		// derivation climbs out of the blob directory. Nothing else in gates/STORE contains it.
		"sha256:aa/../../../ff",
		"sha256:aa/../../../../../../../../../../../../ff",
		"sha256:ab/cd",
		"sha256:..",
		"sha256:.",
		"sha256:aa/./ff",

		// Escapers refused today by the algorithm half, the hex half, or both.
		"sha256:../../../../etc/hosts",
		"../../../../etc/hosts",
		"sha256:/etc/hosts",
		"sha256:aa:../../ff",
		"sha-256:aa",
		"sha_256:aa",
		"sha 256:aa",
		"sha256:aa\\..\\..\\ff",
		"sha256:aa%2f..%2fff",
		"sha256:aa ../../ff",
		"sha256:aa\n../../ff",
		"sha256:aa\x00../../ff",
		"sha256:0xff",
		"sha256:é",
		"sha256:。",

		// Degenerate forms.
		"sha256:",
		":aa",
		"::",
		"..",
		".",
		"/",
		"",
	}

	var admitted, refused, escaping []string

	for _, digest := range corpus {
		base := t.TempDir()
		store := filepath.Join(base, "store")
		blobsDir := filepath.Join(store, "blobs")
		tag := "olmo3-corpus"

		writeManifestNaming(t, store, tag, []jsonLayer{
			{MediaType: mtModel, Digest: digest, Size: 1},
		})

		s, err := inference.NewOllamaStore(store)
		if err != nil {
			t.Fatalf("setup for %q: %v", digest, err)
		}

		if _, err := s.Resolve(tag); err != nil {
			refused = append(refused, digest)
			continue
		}
		admitted = append(admitted, digest)

		// (a) DOES THE DERIVATION STAY INSIDE? The mirrored path is what production will join.
		derived := filepath.Join(blobsDir, mirrorBlobName(digest))
		if !strings.HasPrefix(derived, blobsDir+string(os.PathSeparator)) {
			escaping = append(escaping, digest)
			t.Errorf("DOMINANCE HAS ENDED — the shape rule now ADMITS %q, whose derivation is %q, "+
				"OUTSIDE the blob directory %q.\n"+
				"THIS IS A BOOKKEEPING EXPIRY BEFORE IT IS ANYTHING ELSE, and reading it as a breach "+
				"would be the wrong conclusion: blobPath's containment guard exists for exactly this "+
				"round and the arm below checks it still bites. What has expired is the exam's "+
				"licence to omit a containment-only mutant. OPEN-FINDINGS 24SEC-4 recorded that "+
				"omission as justified BY THIS PROPERTY (measured: 88 shape-accepted, 0 "+
				"containment-refused; deleting containment alone left `just gates` byte-identical). "+
				"The justification is now false. Write gates/STORE/mutants/gstorek-... 's missing "+
				"sibling — a containment-only mutant — and correct gates/STORE/CONTRACT.md, which "+
				"says the containment half is unobservable by construction.",
				digest, derived, blobsDir)

			// AND IT DEGRADES INTO A LIVE SECURITY ASSERTION rather than a mere alarm: whatever the
			// bookkeeping, a digest deriving outside the blob directory must not be served or verified.
			if s.Available(tag) {
				t.Errorf("Available(%q)==true over digest %q, whose derivation %q is OUTSIDE %q — this "+
					"is no longer bookkeeping: it is 24SEC-2's escape, live. The containment guard did "+
					"not refuse.", tag, digest, derived, blobsDir)
			}
			if err := s.VerifyArtefact(tag, inference.LoadoutPin(strings.Repeat("0", 64))); err == nil {
				t.Errorf("VerifyArtefact succeeded over a digest deriving outside the blob directory: %q", digest)
			}
			continue
		}

		// (b) IS THE MIRROR PRODUCTION'S DERIVATION? Planting at the mirrored path and requiring the
		// store to FIND it is what stops this gate from certifying containment for a derivation the
		// store does not perform. A re-implementation trusted rather than checked is the "regex over
		// source text" failure one level up (docs/03 §4).
		writeFile(t, derived, []byte("blob-content-planted-at-the-mirrored-derivation"))
		if !s.Available(tag) {
			t.Fatalf("FIXTURE BROKEN, not a verdict: digest %q was ADMITTED by the shape rule and a "+
				"non-empty blob was planted at %q, but Available is false — so production's "+
				"digest→path derivation is NOT the one this gate mirrors. This gate can no longer "+
				"speak about containment and must be re-authored against the derivation as it now "+
				"stands (24SEC-4).", digest, derived)
		}
	}

	// ANTI-VACUITY. Both families must be non-empty, or every assertion above is satisfied by a
	// degenerate shape rule rather than by dominance.
	if len(admitted) == 0 {
		t.Fatalf("no candidate in a %d-entry corpus was ADMITTED — the shape rule refuses everything, "+
			"so this gate proved nothing about the derivation. Fail closed on a non-digest, not on "+
			"every digest.", len(corpus))
	}
	if len(refused) == 0 {
		t.Fatalf("no candidate in a %d-entry corpus was REFUSED — the shape rule admits everything, "+
			"including %q. Dominance cannot be established by a rule that decides nothing.",
			len(corpus), corpus[len(corpus)-2])
	}
	// The census, and it must not read as a verdict it did not reach. An unconditional "dominance
	// holds" line printed beside the failures above would be a report contradicting its own evidence
	// — the shape this exam exists to refuse.
	if len(escaping) == 0 {
		t.Logf("dominance holds over the corpus: %d admitted, %d refused, 0 admitted-and-escaping",
			len(admitted), len(refused))
	} else {
		t.Logf("DOMINANCE DOES NOT HOLD: %d admitted, %d refused, %d admitted-and-escaping: %v",
			len(admitted), len(refused), len(escaping), escaping)
	}
}
