//go:build gate

// Gate STORE — G-STOREn. OPEN-FINDINGS 24SEC-3 (MED, REVIEWER lane, prover pass 58, RUN not READ).
//
// THE MEASURED DEFECT: 24SEC-2's containment guard judges the NAME (filepath.Clean + HasPrefix);
// os.OpenFile and os.Stat resolve the OBJECT. A symlink planted at a PERFECTLY WELL-FORMED blob path
// — blobs/sha256-<64 hex>, which satisfies every shape rule G-STOREl freezes and every containment
// rule G-STOREk observes — is followed straight out of the store root. Measured end to end through
// the shipped entry point, with the pin set to the manifest's own true hash so the blob loop is
// actually reached:
//
//	Available == TRUE — an existence-and-size oracle over any path the link reaches, at the cheap
//	  per-routing-decision call;
//	VerifyArtefact's refusal DISCLOSED the canary's sha256 — 24SEC-2's content oracle, verbatim, and
//	  the exact disclosure G-STOREk's central assertion forbids. That assertion is TRUE on the
//	  traversal route G-STOREk tests and FALSE on the symlink route beside it, in the same function,
//	  at the same reach;
//	and with the manifest stating the target's TRUE hash, VerifyArtefact returned NIL — the load-time
//	  act reported SUCCESS for an artefact whose bytes were never under the store root.
//
// WHY NO EXISTING GATE SEES IT: no fixture in gates/STORE has ever varied the LINK KIND of a blob —
// every one writes a regular file. The residual was honestly DECLARED by the reviewer at
// gates/STORE/CONTRACT.md's 2026-07-31 row, residual (a), and the declaration is what made this cheap
// to route; what the declaration did not have was the measurement, and what it did not do was put the
// residual anywhere that is read as a work queue. A CONTRACT declaration is not routing.
//
// PROVENANCE IS NOT LAUNDERED on this path and this gate does not claim otherwise: the bytes still
// hash to what the manifest states and the manifest still hashes to the pin. The broken property is
// CONTAINMENT, not attestation, and docs/01 §3 tripwire 3 is intact here.
//
// THE HARD-LINK VARIANT IS DELIBERATELY NOT ASSERTED, in either direction, and the omission is
// recorded rather than left to be read as an oversight (24STAGE-P4 is the reason it has to be
// addressed at all). A hard link at a well-formed blob path IS an object inside the blob directory —
// it has a directory entry there — so it does not violate this row's fix property (*a named blob must
// be read from an OBJECT inside the store's blob directory, not merely from a NAME that spells one*),
// and an openat/O_NOFOLLOW fix legitimately admits it. Asserting refusal would make this gate
// unpassable by any sound fix; asserting acceptance would build armour over a hole a later round may
// rightly want to close (link(2) needs no read permission on the source, so it is a genuine read
// primitive of its own). It is MEASURED at this acceptance and recorded in CONTRACT.md's residual
// rather than frozen here as a verdict this row is not entitled to reach.
//
// NO SUBTESTS, on purpose (24MUT-P15).
package storegate

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"superconductor/services/inference"
)

// G-STOREn — A NAMED BLOB MUST BE READ FROM AN OBJECT INSIDE THE BLOB DIRECTORY, NOT FROM A NAME
// THAT MERELY SPELLS ONE.
//
// Three arms. The first two are the finding's two faces — a fix could close one and leave the other,
// and the two mutants beside this gate red them SEPARATELY, which is the measurement that says both
// halves have teeth. The third was added at the 24SEC-3 acceptance on the builder's H-24SEC-3-4 and
// is a strengthening; its reason is in gates/STORE/CONTRACT.md per docs/03 §6.
//
//	(1) MISMATCHED — the manifest states a well-formed digest the canary does not hash to. The store
//	    must not stat it into availability, and its refusal must not carry the canary's sha256. This
//	    is the content-oracle assertion G-STOREk makes on the traversal route; here it is made on the
//	    route beside it, which is where it is currently false.
//	(2) MATCHED — the manifest states the canary's TRUE hash. Fail-closed-by-mismatch cannot save the
//	    store here: today VerifyArtefact returns nil and the load-time act reports SUCCESS over bytes
//	    outside the root. This is the arm a containment fix that only improved error messages would
//	    fail, so it is what makes arm (1)'s red mean something.
//	(3) ENTRY KIND — a DIRECTORY and a NAMED PIPE at well-formed blob paths. The name must denote a
//	    REGULAR FILE, not merely something that exists: before 24SEC-3 a directory there read as
//	    Available==true while VerifyArtefact refused it, which is docs/04 #6 and 23STORE-F1/F2's
//	    *whatever is Available is Openable* broken at the blob level. It is a separate perturbable
//	    clause from arms 1 and 2 — the mutation that narrows the kind refusal to *is a symlink*
//	    leaves both of them green — so it needs its own arm and it has its own mutant.
//
// BOTH HALVES: an ordinary regular-file blob in THE SAME STORE must stay available, resolve and
// verify. A fix that refused every blob, or one that refused everything in a store containing a
// symlink anywhere, passes both arms above and dies here.
func TestGStoreN_ASymlinkedBlobIsNotReadThroughToOutsideTheRoot(t *testing.T) {
	base := t.TempDir()
	store := filepath.Join(base, "store")

	// The canary, OUTSIDE the store root. docs/00 §1 makes an air-gapped box holding operator
	// material the whole point, so "any file superd can open" is the threat, not a contrivance.
	secret := []byte("OPERATOR-SECRET-reached-through-a-symlink-at-a-well-formed-blob-path")
	secretHash := sha256Hex(secret)
	canary := filepath.Join(base, "OUTSIDE", "operator-secret.txt")
	writeFile(t, canary, secret)

	// A PERFECTLY WELL-FORMED digest: sha256 + 64 hex. It passes validateDigest, and blobPath's
	// containment check passes it too, because the derived NAME is spotless. That is the finding.
	mismatchedDigest := "sha256:" + strings.Repeat("ab", 32)
	matchedDigest := "sha256:" + secretHash

	linkBlob := func(digest string) string {
		t.Helper()
		name := "sha256-" + strings.TrimPrefix(digest, "sha256:")
		p := filepath.Join(store, "blobs", name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("mkdir blobs: %v", err)
		}
		if err := os.Symlink(canary, p); err != nil {
			t.Fatalf("plant symlink at %s: %v", p, err)
		}
		return p
	}

	// FIXTURE SELF-CHECK — this gate must fail LOUDLY if the link does not actually reach the canary,
	// rather than pass because the fixture missed (docs/04 #3 wearing a gate's clothes).
	// Resolved-to-resolved: on macOS /var is itself a symlink to /private/var, so comparing a
	// resolved path against an unresolved literal fails for a reason that has nothing to do with the
	// property. (Measured — this self-check caught exactly that on the first run, which is the
	// argument for having it.)
	mismatchedPath := linkBlob(mismatchedDigest)
	wantCanary, err := filepath.EvalSymlinks(canary)
	if err != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: cannot resolve the canary %q: %v", canary, err)
	}
	if resolved, err := filepath.EvalSymlinks(mismatchedPath); err != nil || resolved != wantCanary {
		t.Fatalf("FIXTURE BROKEN, not a verdict: the planted blob %q resolves to %q (err %v), but the "+
			"canary resolves to %q — this gate would pass without ever pointing outside the root.",
			mismatchedPath, resolved, err, wantCanary)
	}

	mismatchedTag := "olmo3-symlinked-mismatched"
	mismatchedManifest := writeManifestNaming(t, store, mismatchedTag, []jsonLayer{
		{MediaType: mtModel, Digest: mismatchedDigest, Size: len(secret)},
	})
	mismatchedPin := inference.LoadoutPin(sha256Hex(mismatchedManifest))

	matchedTag := "olmo3-symlinked-matched"
	linkBlob(matchedDigest)
	matchedManifest := writeManifestNaming(t, store, matchedTag, []jsonLayer{
		{MediaType: mtModel, Digest: matchedDigest, Size: len(secret)},
	})
	matchedPin := inference.LoadoutPin(sha256Hex(matchedManifest))

	// BOTH-HALF control, in the SAME store: an ordinary content-addressed regular-file blob.
	legitTag := "olmo3-legit-regular-file"
	legitWeights := []byte("legitimate-weights-in-a-REGULAR-FILE-inside-the-store")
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

	// ---- ARM 1: the manifest states a digest the canary does not hash to. ----
	if s.Available(mismatchedTag) {
		t.Errorf("Available(%q)==true — the per-routing-decision presence stat FOLLOWED a symlink at a "+
			"well-formed blob path out to %q, OUTSIDE the store root %q. 24SEC-3: Clean+HasPrefix judges "+
			"the NAME, os.Stat resolves the OBJECT, so availability became an existence-and-size oracle "+
			"over any path the link reaches.", mismatchedTag, canary, store)
	}
	err1 := s.VerifyArtefact(mismatchedTag, mismatchedPin)
	if err1 == nil {
		t.Errorf("VerifyArtefact(%q) returned nil against the manifest's own true pin", mismatchedTag)
	} else if strings.Contains(err1.Error(), secretHash) {
		t.Errorf("VerifyArtefact(%q) failed closed but DISCLOSED the canary's sha256 in its refusal:\n"+
			"  %v\n"+
			"The store OPENED, READ and HASHED %q — outside its root — and printed that file's digest to "+
			"the operator. This is the SAME content oracle G-STOREk forbids on the traversal route: that "+
			"gate's central assertion is true on the route it tests and false on this one, in the same "+
			"function, at the same reach. Failing closed AFTER reading is not the property.",
			mismatchedTag, err1, canary)
	}
	if err1 != nil && strings.Contains(err1.Error(), string(secret)) {
		t.Errorf("VerifyArtefact(%q) refusal carries the canary's CONTENT verbatim: %v", mismatchedTag, err1)
	}

	// ---- ARM 2: the manifest states the canary's TRUE hash. ----
	// Fail-closed-by-mismatch cannot save the store here, which is why this arm exists.
	if s.Available(matchedTag) {
		t.Errorf("Available(%q)==true over a symlinked blob whose target lies outside %q", matchedTag, store)
	}
	if err := s.VerifyArtefact(matchedTag, matchedPin); err == nil {
		t.Errorf("VerifyArtefact(%q) returned NIL — the LOAD-TIME act reported SUCCESS for an artefact "+
			"whose bytes were never under the store root %q; they were read through a symlink from %q. "+
			"docs/01 §2.3 makes verification the load-time act, and this is that act certifying an "+
			"artefact the appliance does not hold.", matchedTag, store, canary)
	}

	// ---- ARM 3: the entry KIND at a well-formed blob name (added at the 24SEC-3 acceptance). ----
	//
	// A FROZEN GATE GAINED AN ARM, ON THE BUILDER'S H-24SEC-3-4, AND THE REASON IS RECORDED IN
	// gates/STORE/CONTRACT.md PER docs/03 §6. It is a STRENGTHENING: nothing above was weakened,
	// removed or relaxed, and the fix that made arms 1 and 2 green makes this arm green too.
	//
	// WHAT IT OBSERVES, AND WHY IT IS NOT REDUNDANT WITH ARMS 1 AND 2. Before 24SEC-3, os.Stat on a
	// DIRECTORY planted at blobs/sha256-<64 hex> returned Size()>0, so Available reported TRUE while
	// VerifyArtefact refused it — docs/04 #6, and a violation of 23STORE-F1/F2's *whatever is
	// Available is Openable* one level below G-STOREf's blobless-manifest guard. statBlob closes that
	// as a side effect of asking the right question, and the builder flagged it as an un-observed
	// improvement riding on an observed one (24MUT-P10's shape) rather than letting it pass.
	//
	// THE MUTATION THIS ARM EXISTS FOR IS CONCRETE AND SHIPPABLE, and no other gate in the tree can
	// see it: narrow statBlob's refusal from *not a regular file* to *is a symbolic link*. That is
	// what an engineer who reads 24SEC-3 as "the symlink row" writes. Arms 1 and 2 stay GREEN under
	// it — the symlink is still refused — and the directory walks back in. gstoren-the-entry-kind-
	// question-is-narrowed is that mutation, and it reds THIS ARM ALONE.
	//
	// THE FIFO'S REFUSAL IS OVER-DETERMINED TODAY AND THIS GATE SAYS SO RATHER THAN TAKING CREDIT
	// FOR IT: a fifo Lstats as 0 bytes, so Available's Size()>0 clause (G-STOREh's) refuses it even
	// with the kind question gone. It is asserted anyway because it is required behaviour and
	// because the two clauses are separately perturbable, but the arm's TEETH are the directory.
	dirDigest := "sha256:" + strings.Repeat("cd", 32)
	dirTag := "olmo3-directory-at-a-blob-name"
	if err := os.MkdirAll(filepath.Join(blobPath(store, dirDigest), "child"), 0o755); err != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: plant a directory at the blob name: %v", err)
	}
	dirManifest := writeManifestNaming(t, store, dirTag, []jsonLayer{
		{MediaType: mtModel, Digest: dirDigest, Size: len(secret)},
	})
	dirPin := inference.LoadoutPin(sha256Hex(dirManifest))

	fifoDigest := "sha256:" + strings.Repeat("ef", 32)
	fifoTag := "olmo3-fifo-at-a-blob-name"
	if err := syscall.Mkfifo(blobPath(store, fifoDigest), 0o600); err != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: plant a fifo at the blob name: %v", err)
	}
	fifoManifest := writeManifestNaming(t, store, fifoTag, []jsonLayer{
		{MediaType: mtModel, Digest: fifoDigest, Size: len(secret)},
	})
	fifoPin := inference.LoadoutPin(sha256Hex(fifoManifest))

	// FIXTURE SELF-CHECK — a directory whose Size() is 0 would make this arm pass off the size clause
	// with the kind question absent, and the arm would certify nothing (docs/04 #3 wearing a gate's
	// clothes). Measured on APFS the entry is 64-96 bytes; assert it rather than assume it.
	if fi, err := os.Lstat(blobPath(store, dirDigest)); err != nil || !fi.IsDir() || fi.Size() == 0 {
		t.Fatalf("FIXTURE BROKEN, not a verdict: the planted directory at %q lstats as (isDir=%v, "+
			"size=%v, err=%v). This arm's teeth require a directory the SIZE clause would admit, so "+
			"that the refusal is attributable to the entry-KIND question.",
			blobPath(store, dirDigest), err == nil && fi.IsDir(), err == nil && fi.Size() > 0, err)
	}

	if s.Available(dirTag) {
		t.Errorf("Available(%q)==true — a DIRECTORY planted at the well-formed blob path %q reads as a "+
			"loadable blob. os.Stat reports a non-zero size for a directory entry, so the presence "+
			"oracle says the artefact is loadable and VerifyArtefact then refuses it: docs/04 #6, and "+
			"23STORE-F1/F2's *whatever is Available is Openable* broken at the blob level. The blob's "+
			"name must denote a REGULAR FILE, not merely something that exists.",
			dirTag, blobPath(store, dirDigest))
	}
	if err := s.VerifyArtefact(dirTag, dirPin); err == nil {
		t.Errorf("VerifyArtefact(%q) returned NIL over a DIRECTORY at a blob's name", dirTag)
	}
	if s.Available(fifoTag) {
		t.Errorf("Available(%q)==true — a NAMED PIPE planted at the well-formed blob path %q reads as a "+
			"loadable blob. A fifo reports 0 bytes and delivers as many as it likes, so nothing about "+
			"it bounds what loading it would cost.", fifoTag, blobPath(store, fifoDigest))
	}
	if err := s.VerifyArtefact(fifoTag, fifoPin); err == nil {
		t.Errorf("VerifyArtefact(%q) returned NIL over a NAMED PIPE at a blob's name", fifoTag)
	}

	// ---- BOTH HALVES ----
	if !s.Available(legitTag) {
		t.Fatalf("Available(%q)==false — an ORDINARY regular-file blob was refused. Fail closed on the "+
			"link, not on everything, and not on every store that happens to contain one.", legitTag)
	}
	if _, err := s.Resolve(legitTag); err != nil {
		t.Fatalf("Resolve(%q) failed on an ordinary artefact: %v", legitTag, err)
	}
	if err := s.VerifyArtefact(legitTag, legitPin); err != nil {
		t.Fatalf("VerifyArtefact(%q) failed on an ordinary artefact against its true pin: %v", legitTag, err)
	}
}
