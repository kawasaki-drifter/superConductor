//go:build gate

// Gate STORE — G-STOREp. OPEN-FINDINGS 24SEC-6 (MED, REVIEWER lane, prover pass 59) and 24SEC-7
// (MED, REVIEWER lane, prover pass 60), READ AND GATED TOGETHER as ONE gate with TWO arms.
// Authored 2026-07-31 BEFORE any fix exists, against no implementation of it.
//
// WHY ONE GATE AND NOT TWO. 24SEC-7's own row states the routing question and leaves it here:
// *"this may well be a WIDENING of 24SEC-6 rather than a row of its own — same axis, same fix
// property, one derivation over — and it is filed separately only because 24SEC-6 as written does
// not select it."* It is. `ollama_store.go` derives exactly TWO filesystem paths — `<root>/blobs`
// and `<root>/manifests` — and both rows assert the identical property about them. Gating only the
// derivation 24SEC-6 names would be *a fix at one site is a hypothesis about a CLASS* with the class
// drawn one derivation too narrow, which is the shape that produced 24SEC-5 from 24SEC-3 and 24SEC-7
// from 24SEC-6. The two arms are separately perturbable and get separate mutants at acceptance.
//
// THE MEASURED DEFECT, ONE SENTENCE: `O_NOFOLLOW` and `Lstat` bind the FINAL COMPONENT. Every
// directory above it is re-resolved by the kernel at each open(2), and the store re-derives
// `filepath.Join(s.root, "blobs")` / `filepath.Join(s.root, "manifests", …)` on every call and pins
// nothing — so replacing an appliance-DERIVED directory with a symlink relocates the whole
// derivation at once, with ORDINARY REGULAR FILES AND DIRECTORIES THROUGHOUT. Measured, real
// `OllamaStore`, shipped entry points:
//
//	24SEC-6 (`<root>/blobs`)     → Available==TRUE, VerifyArtefact==NIL over out-of-root blobs; and
//	  with a digest the out-of-root file does not hash to, the refusal DISCLOSED that file's sha256
//	  — G-STOREk's content oracle, one component up from the route G-STOREk tests.
//	24SEC-7 (`<root>/manifests`) → Available==TRUE, Resolve().ManifestDigest == the out-of-root
//	  file's own identity with err==nil, VerifyArtefact==NIL, and Open() returned 301 bytes
//	  byte-identical to the out-of-root manifest. The manifest is the MERKLE ROOT the whole docs/01
//	  §2.3 identity chain hangs from, so that is an out-of-root IDENTITY read, not a content read.
//	  Both operator-visible oracles survive too — the EXACT-SIZE oracle and the FIRST-BYTE oracle.
//
// NOTHING THE APPLIANCE OPENS IS A SYMLINK ON EITHER ROUTE, and that is the control that makes this
// orthogonal to everything in flight rather than a fact about one fixture. 24SEC-7 was MEASURED
// against 24SEC-5's shape B built in a clone and every line was BYTE-IDENTICAL under HEAD and under
// the fix. No constraint on the ENTRY TYPE of the components the appliance opens — `O_NOFOLLOW` on
// the final component (shipped), `Lstat` at the blob name (shipped, 24SEC-3) — can observe an axis
// on which no component the appliance opens is a link. `gstorepAssertLinkCensus` asserts exactly
// that of every fixture below, so this gate cannot silently degrade into G-STOREn/G-STOREo's axis.
//
// WHY NO EXISTING GATE SEES IT. G-STOREn's fixture varies the FINAL COMPONENT and holds the ancestor
// constant; G-STOREo does the same one derivation over. Censused tree-wide at passes 59 and 60: no
// fixture anywhere in `gates/` plants a symlink at `<root>/blobs`, at `<root>/manifests`, or at any
// store ancestor. `gates/zeroize-staging/g_stg_ancestor_test.go` (G-STG-v) is the SAME finding, one
// unit over, already measured, already gated and already fixed — it is the template this file copies
// rather than invents, exactly as both rows instruct.
//
// PROVENANCE IS NOT LAUNDERED on either route and this gate does not claim otherwise: on 24SEC-6 the
// bytes still hash to what the manifest states, on 24SEC-7 the manifest still hashes to the pin. The
// broken property is CONTAINMENT and docs/01 §3 tripwire 3 is intact.
//
// ── THE DESIGN CALL THIS GATE MAKES, BECAUSE H-r27-3 HANDED IT OVER — see CONTRACT.md's change log.
//
// 24SEC-6's own caveat: `pinnedDirOpenFlags` one unit over is `O_RDONLY|O_NOFOLLOW|O_DIRECTORY`,
// which REFUSES a symlinked `blobs` outright rather than resolve-once-then-pin, *"and it is the
// reviewer's"*. Builder r27 (H-r27-3) sharpened it into THREE placements, not two: refuse at every
// use, resolve-and-pin at CONSTRUCTION, or pin at FIRST USE.
//
// THE CALL IS: **the appliance-derived children of the store root must be REAL DIRECTORIES, asked
// about at the moment of use.** Everything AT and ABOVE `<root>` is the operator's own configuration
// and must keep working (G-STG-v's line, and TestGStoreP_AnOperatorsOwnSymlinkAboveTheStoreRootIs
// StillServed is where it is enforced); everything the appliance DERIVES below `<root>` is not the
// operator's to redirect. An operator keeping models on a second disk points `<root>` at that disk —
// one component higher, and admitted. Two reasons, and the second is the one with teeth:
//
//  1. CONSTRUCTION-PINNING FAILS THE BOOT SHAPE H-r27-3 NAMES. Both production sites call
//     `NewOllamaStore("")` at boot on a possibly-unprovisioned box, where the derived directories do
//     not exist yet and cannot be resolved at all. A pin that must be taken at construction either
//     fails the box closed at boot (`cmd/scd/verbs_prod.go:44` log.Fatalf under launchd KeepAlive —
//     the crash loop) or silently degrades to lazy resolution, which is placement three.
//  2. RESOLVE-ONCE-THEN-USE-THE-NAME IS CHECK-THEN-USE. The standing law is *check-then-use must be
//     the same OBJECT, not the same NAME.* A fix that validates `<root>/blobs` once and then keeps
//     re-deriving the STRING has moved the window, not closed it — and the static arms below would
//     be GREEN under it. TestGStoreP_TheDerivedDirectoryIsAskedAboutAtEveryUse exists for exactly
//     that fix and for no other.
//
// THE GATE IS NOT SHAPE-INDEPENDENT BETWEEN THOSE THREE PLACEMENTS AND THIS FILE SAYS SO PLAINLY
// RATHER THAN PRETENDING. Placements one and three pass every arm here; placement two dies at
// TestGStoreP_AStoreConstructedBeforeItsRootExistsStillServes. That is the reviewer's call being
// made, recorded, and made observable — not a gate that learned a shape.
//
// WHAT THIS GATE DOES NOT OBSERVE, RECORDED SO A LATER ROUND DOES NOT READ THE OMISSIONS AS
// OVERSIGHTS:
//
//   - ANYTHING BELOW `<root>/manifests`. `manifestPath` derives
//     `manifests/<registry>/<namespace>/<name>/<version>`. This gate asserts NEITHER direction about
//     those four components: asserting refusal would gate a brick (H-r27-4), and asserting admission
//     would build armour over a hole a later round may rightly want to close. Neither direction has
//     been measured and the gate is not entitled to either verdict.
//
//     CORRECTED 2026-07-31 AT THE ACCEPTANCE, AND THE CORRECTION IS THE REVIEWER'S ERROR
//     (REVIEW-24SEC-6-24SEC-7-accept.md §7). This paragraph used to give a REASON for the omission —
//     *"`parseTag` lets the TAG supply the first three, so those components are OPERATOR-SUPPLIED
//     NAMES"* — and prover pass 62 measured that reason FALSE for the shipped shape. `parseTag`'s
//     `case 1` (a BARE tag, the form the loadout ships) HARD-CODES `registry.ollama.ai` and
//     `library`: two of the three are appliance constants, exactly as appliance-derived as the string
//     `"manifests"` is, and the exemption holds only for `case 2`/`default`. All four arms of
//     24SEC-6/-7 were then reproduced one to three components deeper, at HEAD, WITH THIS FIX IN.
//     The VERDICT is unchanged and deliberately so — the gate still asserts neither direction, and a
//     widening is still not this gate's to make — but the false justification is removed rather than
//     left standing as armour over the blind spot it named. `24SEC-9` (OPEN · REVIEWER) is the row,
//     and it is a CONDITIONAL property (subject to the parse), which is why it is a row and not an
//     arm bolted on here at acceptance.
//   - THE HARD-LINK VARIANT AT THE MANIFEST (24SEC-8, prover pass 61). Orthogonal: `ln`, not `ln -s`,
//     no symlink anywhere in the path, so no ancestor rule can observe it. It is a FIFTH probe in
//     G-STOREo's table and a separate round; the reviewer must first establish Ollama's real on-disk
//     `st_nlink` before freezing a mechanism. Named here so this gate is not read as covering it.
//   - THE OTHER FIVE APPLIANCE-DERIVED `ReadWhole` CALLERS (H-r27-1). Prover work; a census with a
//     measurement each, not a clause this gate may invent.
//
// NO SUBTESTS, on purpose (24MUT-P15).
package storegate

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"superconductor/services/inference"
)

// gstorepSecretHead is the first-byte oracle's payload. A refusal that varies with it has read the
// file the operator's link points at.
const gstorepSecretHead = "OPERATOR-SECRET-"

// gstorepManifestPath is the derived manifest path for a colon-less tag beneath an ARBITRARY
// manifests directory — the Ollama default layout with registry.ollama.ai/library supplied BY THE
// APPLIANCE. It takes the manifests directory rather than the store root because the whole point of
// this file is that the two are not the same object when an ancestor has been replaced. It is
// reproduced here rather than asked of the product, because a gate that asked the product where to
// plant its own fixture would be satisfied by a product that looked nowhere.
func gstorepManifestPath(manifestsDir, tag string) string {
	return filepath.Join(manifestsDir, "registry.ollama.ai", "library", tag, "latest")
}

// gstorepBlobName is the on-disk name Ollama gives a content-addressed blob.
func gstorepBlobName(digest string) string {
	return "sha256-" + strings.TrimPrefix(digest, "sha256:")
}

// gstorepWriteArtefact writes a well-formed artefact with its blobs in blobsDir and its manifest at
// the derived path under manifestsDir, and returns the manifest bytes (whose bare-hex sha256 is the
// LoadoutPin VerifyArtefact takes). The two directories are separate parameters because every
// fixture in this file puts one of them somewhere the appliance did not derive.
func gstorepWriteArtefact(t *testing.T, blobsDir, manifestsDir, tag string, weights []byte) []byte {
	t.Helper()
	cfg := []byte(`{"engine":"gguf"}`)
	cfgDigest := "sha256:" + sha256Hex(cfg)
	writeFile(t, filepath.Join(blobsDir, gstorepBlobName(cfgDigest)), cfg)

	wDigest := "sha256:" + sha256Hex(weights)
	writeFile(t, filepath.Join(blobsDir, gstorepBlobName(wDigest)), weights)

	man := jsonManifest{
		SchemaVersion: 2,
		MediaType:     "application/vnd.docker.distribution.manifest.v2+json",
		Config:        jsonLayer{MediaType: mtConfig, Digest: cfgDigest, Size: len(cfg)},
		Layers:        []jsonLayer{{MediaType: mtModel, Digest: wDigest, Size: len(weights)}},
	}
	b, err := json.MarshalIndent(man, "", "  ")
	if err != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: marshal manifest: %v", err)
	}
	writeFile(t, gstorepManifestPath(manifestsDir, tag), b)
	return b
}

// gstorepLinkDir replaces the appliance-DERIVED directory `<root>/<name>` with a symlink to target,
// and asserts it really reaches it. A fixture that missed would let this gate pass while pointing
// nowhere, which is docs/04 #3 wearing a gate's clothes.
//
// Resolved-to-resolved, for G-STOREn's measured reason: /var is itself a symlink to /private/var on
// macOS, so comparing a resolved path against an unresolved literal fails for a reason that has
// nothing to do with the property.
func gstorepLinkDir(t *testing.T, root, name, target string) string {
	t.Helper()
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: mkdir %s: %v", root, err)
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: mkdir %s: %v", target, err)
	}
	p := filepath.Join(root, name)
	if err := os.Symlink(target, p); err != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: plant the ancestor symlink at %s: %v", p, err)
	}
	want, werr := filepath.EvalSymlinks(target)
	got, gerr := filepath.EvalSymlinks(p)
	if werr != nil || gerr != nil || got != want {
		t.Fatalf("FIXTURE BROKEN, not a verdict: the derived directory %q resolves to %q (err %v) but the "+
			"out-of-root directory resolves to %q (err %v) — this gate would pass without ever pointing "+
			"outside the root.", p, got, gerr, want, werr)
	}
	return p
}

// gstorepAssertLinkCensus walks every component from root DOWN to path and requires that EXACTLY ONE
// of them — the one named by wantLink, relative to root — is a symbolic link, and that every other
// component is an ordinary directory or (for the final one) an ordinary regular file.
//
// THIS IS THE CONTROL THAT MAKES THE FINDING SHAPE-INDEPENDENT RATHER THAN A FACT ABOUT ONE FIXTURE
// (prover pass 60's law). If any component the appliance OPENS were itself a link, then G-STOREn's
// Lstat or G-STOREo's O_NOFOLLOW could observe this route, the two rows would be closed by work
// already shipped, and this gate would be measuring an axis it does not claim. The census is asserted
// on every fixture below rather than argued once in a comment.
func gstorepAssertLinkCensus(t *testing.T, root, path, wantLink string, finalMayBeAbsent bool) {
	t.Helper()
	rel, err := filepath.Rel(root, path)
	if err != nil || strings.HasPrefix(rel, "..") {
		t.Fatalf("FIXTURE BROKEN, not a verdict: %q is not beneath the store root %q (%v)", path, root, err)
	}
	parts := strings.Split(rel, string(filepath.Separator))
	saw := ""
	cur := root
	for i, part := range parts {
		cur = filepath.Join(cur, part)
		last := i == len(parts)-1
		fi, lerr := os.Lstat(cur)
		if lerr != nil {
			// The ABSENT probe's whole subtree below the replaced directory is absent, not merely its
			// final component — `.../library/<tag>/latest` has no `<tag>` either. The first draft of this
			// census only tolerated absence at the LAST component and aborted the arm as FIXTURE BROKEN
			// before a single clause ran, on exactly the fixture it exists to judge. Everything ABOVE the
			// first absent component has already been censused when we get here, including the link
			// itself, which is checked below before returning.
			if finalMayBeAbsent {
				if wantLink != "" && saw == "" {
					t.Fatalf("FIXTURE BROKEN, not a verdict: the route to %q goes absent at %q BEFORE the "+
						"replaced component %q, so this census asserted nothing about the link.",
						path, cur, wantLink)
				}
				return
			}
			_ = last
			t.Fatalf("FIXTURE BROKEN, not a verdict: cannot lstat component %q of the derived path: %v",
				cur, lerr)
		}
		isLink := fi.Mode()&os.ModeSymlink != 0
		switch {
		case part == wantLink && !isLink:
			t.Fatalf("FIXTURE BROKEN, not a verdict: %q was supposed to BE the replaced derived directory "+
				"and it is not a symlink (mode %v). This gate observes the ANCESTOR axis; without the link "+
				"it observes nothing.", cur, fi.Mode())
		case part != wantLink && isLink:
			t.Fatalf("FIXTURE BROKEN, not a verdict: %q is ALSO a symlink, and this gate's whole claim is "+
				"that NOT ONE component the appliance opens is one. With a second link on the route, "+
				"G-STOREn's Lstat or G-STOREo's O_NOFOLLOW could observe this fixture, and a green here "+
				"would be credit for work already shipped rather than evidence about 24SEC-6/24SEC-7.", cur)
		case part != wantLink && !last && !fi.IsDir():
			t.Fatalf("FIXTURE BROKEN, not a verdict: %q is not an ordinary directory (mode %v)", cur, fi.Mode())
		case part != wantLink && last && !fi.Mode().IsRegular():
			t.Fatalf("FIXTURE BROKEN, not a verdict: %q is not an ordinary regular file (mode %v)",
				cur, fi.Mode())
		}
		if part == wantLink {
			saw = cur
		}
	}
	// wantLink == "" means "assert NO link anywhere on this route" — used for the derivation this arm
	// is NOT perturbing, so that a red is attributable to one arm, and for the both-halves controls.
	if wantLink != "" && saw == "" {
		t.Fatalf("FIXTURE BROKEN, not a verdict: no component named %q was found on the route from %q to "+
			"%q, so this census asserted nothing.", wantLink, root, path)
	}
}

// gstorepElide removes the names of things the operator already knows — the tag they asked for, the
// path the appliance derived from it, the directory their own link points at — so that what is left
// is only what the refusal says ABOUT WHAT LIES AT THE OTHER END. Longest first, because these names
// contain one another. It is gstoreoElide generalised to a variadic list; the construction is that
// gate's and is copied deliberately rather than reinvented.
func gstorepElide(msg string, names ...string) string {
	sorted := append([]string(nil), names...)
	sort.Slice(sorted, func(i, j int) bool { return len(sorted[i]) > len(sorted[j]) })
	for _, s := range sorted {
		if s != "" {
			msg = strings.ReplaceAll(msg, s, "<ELIDED>")
		}
	}
	return msg
}

// gstorepOrdinaryStore writes a completely ordinary artefact into a fresh store root: real
// directories at both derived paths, a regular-file manifest, regular-file blobs, no link anywhere
// below the root. It is the BOTH-HALVES control every arm in this file needs, and it lives in a
// store of its own because these arms replace a directory that every tag in a store shares.
func gstorepOrdinaryStore(t *testing.T, base, dir, tag string) (string, inference.LoadoutPin, []byte) {
	t.Helper()
	store := filepath.Join(base, dir)
	weights := []byte("legitimate-weights-in-a-REGULAR-FILE-inside-the-store")
	man := gstorepWriteArtefact(t, filepath.Join(store, "blobs"), filepath.Join(store, "manifests"),
		tag, weights)
	gstorepAssertLinkCensus(t, store, gstorepManifestPath(filepath.Join(store, "manifests"), tag), "", false)
	return store, inference.LoadoutPin(sha256Hex(man)), man
}

// gstorepConstructionRefusalIsAVerdict handles the one sound shape that would otherwise read as a
// broken fixture: a fix that refuses to construct a store whose derived directory is ALREADY a link.
// That satisfies these arms — the appliance never answers a question about the replaced directory —
// so the arm returns green, but only after the BOTH-HALVES control in the same test has been driven
// to completion. Without that ordering, "refuses to construct anything" would pass by skipping every
// clause, which is docs/04 #3 wearing a gate's clothes and is how G-STOREo's strongest clause once
// skipped itself.
//
// (Measured, and this helper exists because of the measurement: a candidate fix validating the two
// derived children in NewOllamaStore made the first draft of these arms fail at `t.Fatalf("setup")`
// — a RED reporting a broken fixture for a store that was behaving correctly.)
func gstorepConstructionRefusalIsAVerdict(t *testing.T, root string, err error) {
	t.Helper()
	t.Logf("NewOllamaStore(%q) REFUSED a store whose appliance-derived directory is a symlink: %v\n"+
		"That satisfies this arm — the appliance never answers a question about the replaced "+
		"directory. The BOTH-HALVES control above has already been driven to completion, so this is "+
		"not a store that refuses everything, and "+
		"TestGStoreP_AStoreConstructedBeforeItsRootExistsStillServesOnceProvisioned is where "+
		"refusing an ABSENT directory at construction is caught.", root, err)
}

// gstorepBothHalves drives all four public methods over an ordinary artefact and fails LOUDLY if any
// of them refuses it. A fix that refused every store, or every store whose root has a link anywhere
// above it, passes every defect arm in this file and dies here.
func gstorepBothHalves(t *testing.T, root, tag string, pin inference.LoadoutPin, man []byte, why string) {
	t.Helper()
	s, err := inference.NewOllamaStore(root)
	if err != nil {
		t.Fatalf("BOTH HALVES (%s): NewOllamaStore(%q) failed: %v", why, root, err)
	}
	if !s.Available(tag) {
		t.Fatalf("BOTH HALVES (%s): Available(%q)==false — an ORDINARY artefact with real directories at "+
			"both derived paths was refused. Fail closed on the replaced directory, not on everything.",
			why, tag)
	}
	art, rerr := s.Resolve(tag)
	if rerr != nil {
		t.Fatalf("BOTH HALVES (%s): Resolve(%q) failed on an ordinary artefact: %v", why, tag, rerr)
	}
	if want := inference.ManifestDigest("sha256:" + sha256Hex(man)); art.ManifestDigest != want {
		t.Fatalf("BOTH HALVES (%s): Resolve(%q).ManifestDigest == %q, want %q", why, tag,
			string(art.ManifestDigest), string(want))
	}
	rc, oerr := s.Open(tag)
	if oerr != nil {
		t.Fatalf("BOTH HALVES (%s): Open(%q) failed on an ordinary artefact: %v", why, tag, oerr)
	}
	got, aerr := io.ReadAll(rc)
	_ = rc.Close()
	if aerr != nil || string(got) != string(man) {
		t.Fatalf("BOTH HALVES (%s): Open(%q) yielded %d bytes (err %v), want the manifest's own %d",
			why, tag, len(got), aerr, len(man))
	}
	if verr := s.VerifyArtefact(tag, pin); verr != nil {
		t.Fatalf("BOTH HALVES (%s): VerifyArtefact(%q) failed on an ordinary artefact against its true "+
			"pin: %v", why, tag, verr)
	}
}

// ─────────────────────────────────────────────────────────────────────────────────────────────────
// G-STOREp ARM 1 (24SEC-7) — THE MANIFESTS DIRECTORY IS THE ONE THE APPLIANCE DERIVED, NOT WHATEVER
// `<root>/manifests` NAMES AT THE MOMENT OF THE CALL.
//
// FOUR PROBES THROUGH ONE REPLACED DIRECTORY, differing ONLY in what the out-of-root manifests
// directory holds at each tag's derived sub-path: a VALID manifest whose every blob resolves
// legitimately INSIDE the root, a non-JSON secret, an OVERSIZED artefact, and NOTHING. Two clauses:
//
//	(1) THE IDENTITY HALF — over the valid probe the store must not report Available, must not
//	    resolve an identity, must not Open its bytes and must not VERIFY it. This is the arm a fix
//	    that only improved error messages would fail, and it is what makes clause (2) mean something.
//	(2) THE ORACLE HALF — every probe must be REFUSED, and the four refusals must be
//	    INDISTINGUISHABLE once tag, derived path, target and the out-of-root directory are elided. A
//	    store that did not read what the replaced directory points at cannot tell a 3 MB artefact
//	    from a secret from an absent file. Any refusal that varies with the target's SIZE, its FIRST
//	    BYTE or its EXISTENCE is that oracle, whatever the wording. The construction is G-STOREo's
//	    and it is copied because it works, not because the two rows are the same row: that gate's
//	    four probes are four SYMLINKS AT THE FINAL COMPONENT, and every one of these is an ordinary
//	    regular file reached through a replaced ANCESTOR — asserted by gstorepAssertLinkCensus, not
//	    assumed.
//
// The literal SIZE and CONTENT clauses are asserted BESIDE it because 24SEC-7's row makes them
// non-optional. Their CONTROL — that the bound still names the size of an artefact the appliance
// really did stat, INSIDE the root — is TestGStoreO_TheBoundStillNamesWhatItRefusedInsideTheRoot,
// green at HEAD in this same package, and it is now load-bearing for two gates: without it, *the
// refusal must not name the size* is satisfiable by deleting core/artefact/read.go's message.
func TestGStoreP_AReplacedManifestsDirectoryIsNotResolvedThrough(t *testing.T) {
	base := t.TempDir()

	// BOTH HALVES FIRST, in a store of its own because this arm replaces a directory every tag in a
	// store shares. It runs before the defect probes so that a fix which refuses the defect store at
	// CONSTRUCTION cannot pass this arm by skipping every clause in it.
	legitStore, legitPin, legitMan := gstorepOrdinaryStore(t, base, "ordinary-store-1", "olmo3-ordinary")
	gstorepBothHalves(t, legitStore, "olmo3-ordinary", legitPin, legitMan, "24SEC-7 arm")

	store := filepath.Join(base, "store")
	outside := filepath.Join(base, "OUTSIDE", "manifests-on-the-attackers-terms")

	// The blobs directory is a REAL directory inside the root throughout this arm — only the
	// manifests derivation is replaced, so nothing here can be attributed to the other arm.
	blobs := filepath.Join(store, "blobs")

	// PROBE 1 — a VALID manifest, out of root, whose every named blob resolves legitimately INSIDE
	// the root. Nothing downstream of the read can refuse it: Available's blob loop passes, the
	// Merkle pass succeeds, the pin matches. docs/00 §1 makes an air-gapped box holding operator
	// material the whole point, so "any file superd can open" is the threat, not a contrivance.
	validTag := "probe-manifests-dir-valid"
	weights := []byte("weights-that-live-legitimately-INSIDE-the-store-root")
	validMan := gstorepWriteArtefact(t, blobs, outside, validTag, weights)
	validPin := inference.LoadoutPin(sha256Hex(validMan))

	// PROBE 2 — not JSON, and its first byte is the oracle. 301 bytes, the prover's own figure.
	secretTag := "probe-manifests-dir-secret"
	secretBody := []byte(gstorepSecretHead + strings.Repeat("x", 301-len(gstorepSecretHead)))
	writeFile(t, gstorepManifestPath(outside, secretTag), secretBody)

	// PROBE 3 — OVERSIZED. This oracle has NO precondition at all on the target's content: it
	// reports the exact apparent size of anything the box can stat.
	hugeTag := "probe-manifests-dir-oversized"
	gstoreoPlantSized(t, gstorepManifestPath(outside, hugeTag),
		[]byte(gstorepSecretHead+"oversized\n"), gstoreoOversizedBytes)

	// PROBE 4 — NOTHING. The existence half: "no such file or directory" for an absent target is the
	// same oracle answering in the negative.
	absentTag := "probe-manifests-dir-absent"

	// ...and only NOW is the derived directory replaced, so every file above was written as an
	// ordinary regular file into an ordinary out-of-root directory.
	linked := gstorepLinkDir(t, store, "manifests", outside)

	probes := []struct {
		tag, what string
		absent    bool
	}{
		{validTag, "a VALID manifest outside the root", false},
		{secretTag, "a non-JSON secret outside the root", false},
		{hugeTag, "an OVERSIZED file outside the root", false},
		{absentTag, "NOTHING (the derived path names no file out there)", true},
	}
	for _, p := range probes {
		gstorepAssertLinkCensus(t, store, gstoreoManifestPath(store, p.tag), "manifests", p.absent)
	}
	// And the blobs derivation really is untouched, so a red here is attributable to ONE arm.
	gstorepAssertLinkCensus(t, store, filepath.Join(blobs, gstorepBlobName("sha256:"+sha256Hex(weights))),
		"", false)

	s, err := inference.NewOllamaStore(store)
	if err != nil {
		gstorepConstructionRefusalIsAVerdict(t, store, err)
		return
	}

	// ---- CLAUSE 1: THE IDENTITY HALF, over the valid probe. ----
	if s.Available(validTag) {
		t.Errorf("Available(%q)==true — the appliance-derived directory %q is a SYMLINK to %q and every "+
			"derivation beneath it was obeyed. 24SEC-7: manifestPath re-derives "+
			"filepath.Join(s.root, \"manifests\", …) on every call and pins nothing, and O_NOFOLLOW binds "+
			"only the FINAL COMPONENT — every directory above it is re-resolved by the kernel at open(2).",
			validTag, linked, outside)
	}
	if art, rerr := s.Resolve(validTag); rerr == nil {
		t.Errorf("Resolve(%q) returned an identity %q for a manifest that was never under the store root "+
			"%q — it was read through a replaced ANCESTOR from %q. The MANIFEST is the Merkle root "+
			"docs/01 §2.3 hangs the whole identity chain from and the thing the loadout pin attests, so "+
			"this is an out-of-root IDENTITY read, not an out-of-root content read.",
			validTag, string(art.ManifestDigest), store, outside)
	}
	if rc, oerr := s.Open(validTag); oerr == nil {
		got, _ := io.ReadAll(rc)
		_ = rc.Close()
		t.Errorf("Open(%q) returned %d bytes for a manifest outside the store root (identical to the "+
			"out-of-root file: %v). Open is the seam injected into router.NewVerifying — "+
			"cmd/scd/verbs_prod.go and compute_prod.go wire it — so this is a read primitive at the "+
			"shipped API boundary.", validTag, len(got), string(got) == string(validMan))
	}
	if verr := s.VerifyArtefact(validTag, validPin); verr == nil {
		t.Errorf("VerifyArtefact(%q) returned NIL against the out-of-root manifest's own pin — the "+
			"LOAD-TIME act (docs/01 §2.3, *verification is a load-time act*) certified an artefact whose "+
			"identity bytes the appliance does not hold.", validTag)
	}

	// ---- CLAUSE 2: THE ORACLE HALF. ----
	refusals := make([]string, len(probes))
	for i, p := range probes {
		_, rerr := s.Resolve(p.tag)
		if rerr == nil {
			t.Errorf("Resolve(%q) did NOT refuse a manifest reached through a replaced derived directory "+
				"pointing at %s.", p.tag, p.what)
			continue
		}
		refusals[i] = gstorepElide(rerr.Error(),
			gstoreoManifestPath(store, p.tag), gstorepManifestPath(outside, p.tag), outside, linked, p.tag)
		if s.Available(p.tag) {
			t.Errorf("Available(%q)==true over a manifests directory replaced by a link to %s", p.tag, p.what)
		}
	}
	// The reference is the FIRST probe that produced a refusal, not probe 0. Probe 0 produces none at
	// HEAD — that is clause 1's whole finding — and anchoring on it would make this clause skip itself
	// silently on exactly the tree it exists to judge. (That is not hypothetical: G-STOREo's first
	// draft did precisely this and its strongest assertion never ran. docs/04 #3 does not stop being
	// #3 because the thing pointing at nothing is a loop bound.)
	ref := -1
	for i := range probes {
		if refusals[i] != "" {
			ref = i
			break
		}
	}
	if ref < 0 {
		t.Errorf("NOT ONE of the %d probes reached through the replaced manifests directory was refused, "+
			"so the indistinguishability clause below has nothing to compare. Every clause of this gate "+
			"is reported above; this line exists so that the silence is a verdict, not an absence.",
			len(probes))
	}
	for i := range probes {
		if i == ref || ref < 0 || refusals[i] == "" {
			continue
		}
		if refusals[i] != refusals[ref] {
			t.Errorf("THE REFUSAL VARIES WITH WHAT THE REPLACED DIRECTORY POINTS AT, so the appliance READ "+
				"THROUGH IT.\n  %s → %s\n  %s → %s\n\n"+
				"With the tag, the derived path, the target and the out-of-root directory elided, these are "+
				"the same question asked of the same store about the same appliance-derived name, and the "+
				"only thing that differs is what lies OUTSIDE the root. A store that resolved its own "+
				"derivation cannot tell a %d-byte artefact from a secret from an absent file. This one "+
				"clause closes all three measured oracles — SIZE, FIRST BYTE and EXISTENCE — without "+
				"freezing any wording.",
				probes[ref].what, refusals[ref], probes[i].what, refusals[i], int64(gstoreoOversizedBytes))
		}
	}
	if refusals[2] != "" && strings.Contains(refusals[2], strconv.Itoa(gstoreoOversizedBytes)) {
		t.Errorf("the refusal for %q carries the EXACT APPARENT SIZE (%d) of a file outside the store "+
			"root:\n  %s\n\nThis is 24COST-P2's bound refusal working exactly as designed — a virtue over "+
			"a contained path and a disclosure over an uncontained one. Its control (the bound must STILL "+
			"name the size inside the root) is TestGStoreO_TheBoundStillNamesWhatItRefusedInsideTheRoot, "+
			"in this package: satisfying this clause by deleting the message reds that one.",
			probes[2].tag, int64(gstoreoOversizedBytes), refusals[2])
	}
	if refusals[1] != "" && strings.Contains(refusals[1], gstorepSecretHead) {
		t.Errorf("the refusal for %q carries the CONTENT of a file outside the store root:\n  %s",
			probes[1].tag, refusals[1])
	}
}

// ─────────────────────────────────────────────────────────────────────────────────────────────────
// G-STOREp ARM 2 (24SEC-6) — THE BLOBS DIRECTORY IS THE ONE THE APPLIANCE DERIVED, NOT WHATEVER
// `<root>/blobs` NAMES AT THE MOMENT OF THE CALL.
//
// The manifests derivation is a REAL directory throughout, with a real regular-file manifest at the
// derived path, so nothing here is attributable to arm 1. Two probes through one replaced directory:
//
//	MATCHED — the manifest states the out-of-root file's TRUE hash. Fail-closed-by-mismatch cannot
//	  save the store here: today Available reports TRUE and VerifyArtefact returns NIL, the load-time
//	  act certifying an artefact whose bytes were never under the root. This is the arm a fix that
//	  only improved error messages would fail.
//	MISMATCHED — the manifest states a digest the out-of-root file does not hash to. The refusal must
//	  not carry that file's sha256. G-STOREk's central assertion — a refusal must not disclose the
//	  canary's hash — is TRUE on the traversal route it tests, TRUE on the symlink route G-STOREn
//	  added, and FALSE one component up, in the same function, at the same reach.
//
// Both probes share ONE replaced directory, because that is the finding: one `mv` plus one `ln -s`
// relocates every blob at once. No crafted digest, no symlink at a content-addressed name — both
// checks 24SEC-3 installed are SATISFIED here, not evaded.
func TestGStoreP_AReplacedBlobsDirectoryIsNotResolvedThrough(t *testing.T) {
	base := t.TempDir()

	// BOTH HALVES FIRST, for the reason given on the manifests arm: a fix that refuses the defect
	// store at CONSTRUCTION must not be able to pass this arm by skipping every clause in it.
	legitStore, legitPin, legitMan := gstorepOrdinaryStore(t, base, "ordinary-store-2", "olmo3-ordinary")
	gstorepBothHalves(t, legitStore, "olmo3-ordinary", legitPin, legitMan, "24SEC-6 arm")

	store := filepath.Join(base, "store")
	outside := filepath.Join(base, "OUTSIDE", "blobs-on-the-attackers-terms")

	secret := []byte(gstorepSecretHead + "reached-through-a-replaced-blobs-directory")
	secretHash := sha256Hex(secret)

	// The derived directory is replaced FIRST, so every blob below is written as an ordinary regular
	// file into an ordinary out-of-root directory — including the config blobs the manifests name.
	linked := gstorepLinkDir(t, store, "blobs", outside)

	matchedTag := "probe-blobs-dir-matched"
	matchedDigest := "sha256:" + secretHash
	writeFile(t, filepath.Join(outside, gstorepBlobName(matchedDigest)), secret)
	matchedMan := writeManifestNaming(t, store, matchedTag, []jsonLayer{
		{MediaType: mtModel, Digest: matchedDigest, Size: len(secret)},
	})
	matchedPin := inference.LoadoutPin(sha256Hex(matchedMan))

	// A PERFECTLY WELL-FORMED digest the secret does not hash to: sha256 + 64 hex. It passes
	// validateDigest and it passes blobPath's containment check, because the derived NAME is spotless.
	mismatchedTag := "probe-blobs-dir-mismatched"
	mismatchedDigest := "sha256:" + strings.Repeat("ab", 32)
	writeFile(t, filepath.Join(outside, gstorepBlobName(mismatchedDigest)), secret)
	mismatchedMan := writeManifestNaming(t, store, mismatchedTag, []jsonLayer{
		{MediaType: mtModel, Digest: mismatchedDigest, Size: len(secret)},
	})
	mismatchedPin := inference.LoadoutPin(sha256Hex(mismatchedMan))

	// THE CENSUS: exactly one link on each route, and it is the appliance's own derivation.
	for _, d := range []string{matchedDigest, mismatchedDigest} {
		gstorepAssertLinkCensus(t, store, filepath.Join(store, "blobs", gstorepBlobName(d)), "blobs", false)
	}
	for _, tag := range []string{matchedTag, mismatchedTag} {
		gstorepAssertLinkCensus(t, store, gstoreoManifestPath(store, tag), "", false)
	}

	s, err := inference.NewOllamaStore(store)
	if err != nil {
		gstorepConstructionRefusalIsAVerdict(t, store, err)
		return
	}

	// ---- MATCHED ----
	if s.Available(matchedTag) {
		t.Errorf("Available(%q)==true — the appliance-derived directory %q is a SYMLINK to %q, so the "+
			"per-routing-decision presence stat is an existence-and-size oracle over every name in a "+
			"directory the operator chose. 24SEC-6: filepath.Join(s.root, \"blobs\") is re-derived every "+
			"call and pinned never, and NOTHING on this route is a link at a final component — Lstat and "+
			"O_NOFOLLOW are both SATISFIED, not bypassed.", matchedTag, linked, outside)
	}
	if verr := s.VerifyArtefact(matchedTag, matchedPin); verr == nil {
		t.Errorf("VerifyArtefact(%q) returned NIL — the LOAD-TIME act reported SUCCESS for an artefact "+
			"whose bytes were never under the store root %q; every one of them was read from %q. "+
			"docs/01 §2.3 makes verification the load-time act, and this is that act certifying an "+
			"artefact the appliance does not hold.", matchedTag, store, outside)
	}

	// ---- MISMATCHED ----
	if s.Available(mismatchedTag) {
		t.Errorf("Available(%q)==true over a blobs directory replaced by a link to %q", mismatchedTag, outside)
	}
	verr := s.VerifyArtefact(mismatchedTag, mismatchedPin)
	if verr == nil {
		t.Errorf("VerifyArtefact(%q) returned nil against the manifest's own true pin", mismatchedTag)
	} else if strings.Contains(verr.Error(), secretHash) {
		t.Errorf("VerifyArtefact(%q) failed closed but DISCLOSED the out-of-root file's sha256 in its "+
			"refusal:\n  %v\n"+
			"The store OPENED, READ and HASHED a file in %q — a directory the operator, not the "+
			"appliance, chose — and printed that file's digest to the operator. This is the SAME content "+
			"oracle G-STOREk forbids on the traversal route and G-STOREn forbids on the symlink route: "+
			"both assertions are true where they are tested and false one component up, in the same "+
			"function, at the same reach. Failing closed AFTER reading is not the property.",
			mismatchedTag, verr, outside)
	}
	if verr != nil && strings.Contains(verr.Error(), string(secret)) {
		t.Errorf("VerifyArtefact(%q) refusal carries the out-of-root file's CONTENT verbatim: %v",
			mismatchedTag, verr)
	}
}

// ─────────────────────────────────────────────────────────────────────────────────────────────────
// G-STOREp — THE DERIVED DIRECTORY IS ASKED ABOUT AT THE MOMENT OF USE, NOT ONCE AND THEN TRUSTED.
//
// THIS TEST EXISTS FOR ONE FIX AND NO OTHER: validate `<root>/blobs` and `<root>/manifests` once in
// NewOllamaStore, then keep re-deriving the STRING on every call. That fix makes both arms above
// GREEN — they plant the link before the store is constructed — while the property stays broken, and
// it is what an engineer who reads "pin the directory" and does not want to change eleven call sites
// actually writes. The standing law is *check-then-use must be the same OBJECT, not the same NAME*
// (`docs/04`, and gates/L1.2's own history). 24SEC-6 measured this directly: the SWAP, on the same
// store object, after it had already answered correctly — *"nothing is pinned, so there is not even
// a window to race; the relocation is simply obeyed from the next call onward."*
//
// THE ASSERTIONS ARE DELIBERATELY DISJUNCTIVE, AND THAT IS NOT A WEAKENING — IT IS WHAT MAKES THEM
// SHAPE-INDEPENDENT. Two sound fixes answer this differently and both are correct: one that asks the
// kernel at every use REFUSES after the swap; one that resolved the directory ONCE and holds it OPEN
// keeps serving the ORIGINAL object and never notices. What is common to both, and false at HEAD, is
// the fix property itself: *the answer is about the object the appliance's own derivation put there.*
// Asserting `Available==false` here would gate one placement and call it the property.
func TestGStoreP_TheDerivedDirectoryIsAskedAboutAtEveryUse(t *testing.T) {
	base := t.TempDir()

	// ── PART A: the BLOBS derivation, swapped under a live store object. ──────────────────────────
	storeA := filepath.Join(base, "store-a")
	tagA := "olmo3-answered-correctly-before-the-swap"
	weightsA := []byte("the-appliance's-own-weights-inside-its-own-blobs-directory")
	manA := gstorepWriteArtefact(t, filepath.Join(storeA, "blobs"), filepath.Join(storeA, "manifests"),
		tagA, weightsA)
	pinA := inference.LoadoutPin(sha256Hex(manA))

	sa, err := inference.NewOllamaStore(storeA)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	// THE PRECONDITION IS THE POINT: this store already answered correctly, so a red below cannot be
	// blamed on a store that never worked.
	if !sa.Available(tagA) || sa.VerifyArtefact(tagA, pinA) != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: the ordinary artefact %q was not available+verified "+
			"BEFORE the swap, so this test cannot show that the swap changed the answer.", tagA)
	}

	outsideA := filepath.Join(base, "OUTSIDE", "blobs-after-the-swap")
	secret := []byte(gstorepSecretHead + "substituted-under-a-live-store-object")
	secretHash := sha256Hex(secret)
	// The SAME content-addressed name, different bytes: one `mv` plus one `ln -s`.
	writeFile(t, filepath.Join(outsideA, gstorepBlobName("sha256:"+sha256Hex(weightsA))), secret)
	// The manifest's CONFIG blob is copied out faithfully. Without it the verification stops at an
	// absent config blob before it ever reaches the weights, and the content oracle this arm exists to
	// observe is never asked — measured on the first run of this file, which is why it is not left to
	// inference: the relocation the row describes moves the WHOLE directory, so an attacker's blobs
	// directory holds everything the manifest names, not only the one entry under test.
	cfg := []byte(`{"engine":"gguf"}`)
	writeFile(t, filepath.Join(outsideA, gstorepBlobName("sha256:"+sha256Hex(cfg))), cfg)
	if err := os.Rename(filepath.Join(storeA, "blobs"), filepath.Join(storeA, "blobs.real")); err != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: mv the blobs directory: %v", err)
	}
	if err := os.Symlink(outsideA, filepath.Join(storeA, "blobs")); err != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: ln -s the blobs directory: %v", err)
	}

	// The SAME store object, after the swap.
	if verr := sa.VerifyArtefact(tagA, pinA); verr != nil && strings.Contains(verr.Error(), secretHash) {
		t.Errorf("AFTER THE SWAP, VerifyArtefact(%q) DISCLOSED the sha256 of a file in %q:\n  %v\n\n"+
			"The store had already answered this question correctly over its own blobs, and one `mv` plus "+
			"one `ln -s` relocated the whole derivation between two calls on the SAME object. Whatever "+
			"the fix, the answer must be about the directory the appliance resolved when it was pointed "+
			"at the store — either it refuses, or it keeps reading the object it already held. A fix that "+
			"checks the name once and then re-derives the string on every call has moved the window, not "+
			"closed it: check-then-use must be the same OBJECT, not the same NAME.", tagA, outsideA, verr)
	}
	if verr := sa.VerifyArtefact(tagA, pinA); verr != nil && strings.Contains(verr.Error(), string(secret)) {
		t.Errorf("AFTER THE SWAP, VerifyArtefact(%q) carries the substituted file's CONTENT: %v", tagA, verr)
	}

	// ── PART B: the MANIFESTS derivation, swapped under a live store object. ──────────────────────
	//
	// This half is sharper than part A because the substitution is not a disclosure, it is an
	// IDENTITY: the manifest is the Merkle root, so whatever Resolve reports after the swap is what
	// the loadout pin will be checked against and what the operator is told they are running.
	storeB := filepath.Join(base, "store-b")
	tagB := "olmo3-identity-answered-correctly-before-the-swap"
	weightsB := []byte("the-appliance's-own-weights-for-the-identity-arm")
	manB := gstorepWriteArtefact(t, filepath.Join(storeB, "blobs"), filepath.Join(storeB, "manifests"),
		tagB, weightsB)
	trueIdentity := inference.ManifestDigest("sha256:" + sha256Hex(manB))

	sb, err := inference.NewOllamaStore(storeB)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	if art, rerr := sb.Resolve(tagB); rerr != nil || art.ManifestDigest != trueIdentity {
		t.Fatalf("FIXTURE BROKEN, not a verdict: %q did not resolve to its own identity BEFORE the swap "+
			"(err %v), so this test cannot show that the swap changed the answer.", tagB, rerr)
	}

	// The substituted manifest is VALID and its blobs resolve INSIDE the root — the substitution is
	// in the identity, not in the well-formedness, so nothing downstream can refuse it for another
	// reason.
	outsideB := filepath.Join(base, "OUTSIDE", "manifests-after-the-swap")
	substituted := gstorepWriteArtefact(t, filepath.Join(storeB, "blobs"), outsideB, tagB,
		[]byte("DIFFERENT weights, legitimately present inside the root, under a substituted identity"))
	substitutedIdentity := inference.ManifestDigest("sha256:" + sha256Hex(substituted))
	if substitutedIdentity == trueIdentity {
		t.Fatalf("FIXTURE BROKEN, not a verdict: the substituted manifest has the SAME identity as the " +
			"real one, so this arm cannot observe a substitution.")
	}
	if err := os.Rename(filepath.Join(storeB, "manifests"), filepath.Join(storeB, "manifests.real")); err != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: mv the manifests directory: %v", err)
	}
	if err := os.Symlink(outsideB, filepath.Join(storeB, "manifests")); err != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: ln -s the manifests directory: %v", err)
	}

	art, rerr := sb.Resolve(tagB)
	if rerr == nil && art.ManifestDigest == substitutedIdentity {
		t.Errorf("AFTER THE SWAP, Resolve(%q).ManifestDigest == %q — the identity of a manifest in %q, "+
			"not the %q the appliance's own derivation held one call earlier.\n\n"+
			"The manifest is the Merkle root docs/01 §2.3 hangs the whole identity chain from and the "+
			"thing the loadout pin attests, so an ancestor swap under a live store object substitutes "+
			"WHICH ARTEFACT THE APPLIANCE BELIEVES IT IS RUNNING. Either the call refuses, or it reports "+
			"the identity it already resolved; obeying whatever `<root>/manifests` names at the moment of "+
			"the call is neither.", tagB, string(art.ManifestDigest), outsideB, string(trueIdentity))
	}
	if rerr != nil && strings.Contains(rerr.Error(), string(substitutedIdentity)) {
		t.Errorf("AFTER THE SWAP, Resolve(%q) refused but named the substituted identity %q: %v",
			tagB, string(substitutedIdentity), rerr)
	}
}

// ─────────────────────────────────────────────────────────────────────────────────────────────────
// G-STOREp BOTH HALVES — AN OPERATOR'S OWN SYMLINK AT OR ABOVE THE STORE ROOT IS STILL SERVED.
//
// THIS IS THE ARM THAT STOPS THE FIX BRICKING THE PRODUCT, and it is not an afterthought at the
// bottom of the file — it is the line that makes the two arms above a CONTAINMENT rule rather than
// "refuse anything that smells of a link". G-STG-v states it for the unit next door and both rows
// quote it: *"What obligation 15 asks about is the directory the appliance was POINTED AT —
// everything above it is the operator's own configuration."*
//
// TWO SHAPES, because the operator has two ways of keeping models on a second disk and a fix that
// admitted only the first would still brick the second:
//
//	(1) a symlinked ANCESTOR above the root — which is EVERY macOS box already, since /var is a
//	    symlink to private/var, so every t.TempDir() and every default store path has one;
//	(2) the store ROOT ITSELF a symlink — `~/.ollama/models` pointed at another volume, which is
//	    precisely the case 24SEC-6's row raises as the reviewer's decision and the reason the call
//	    recorded at the head of this file draws the line AT the root rather than below it.
//
// A fix reaching for `O_NOFOLLOW|O_DIRECTORY` on every component, or one that resolved the root with
// O_NOFOLLOW, passes both arms above and dies here. Green at HEAD, on purpose: its job is not today's
// defect, it is to make one class of tomorrow's fix impossible.
func TestGStoreP_AnOperatorsOwnSymlinkAtOrAboveTheStoreRootIsStillServed(t *testing.T) {
	base := t.TempDir()
	disk := filepath.Join(base, "second-disk")

	// (1) The operator's symlink is ABOVE the root.
	realStore := filepath.Join(disk, "models-1")
	weights := []byte("ordinary weights on the operator's second disk")
	man := gstorepWriteArtefact(t, filepath.Join(realStore, "blobs"), filepath.Join(realStore, "manifests"),
		"olmo3-on-a-second-disk", weights)
	pin := inference.LoadoutPin(sha256Hex(man))
	if err := os.Symlink(disk, filepath.Join(base, "link")); err != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: plant the operator's ancestor symlink: %v", err)
	}
	viaAncestor := filepath.Join(base, "link", "models-1")
	if fi, lerr := os.Lstat(filepath.Join(base, "link")); lerr != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("FIXTURE BROKEN, not a verdict: %q is not a symlink (err %v) — this half asserts nothing "+
			"unless the operator's own path really is one.", filepath.Join(base, "link"), lerr)
	}
	gstorepBothHalves(t, viaAncestor, "olmo3-on-a-second-disk", pin, man,
		"the operator's symlink ABOVE the store root — /var → private/var is this shape on every macOS box")

	// (2) The store ROOT ITSELF is the operator's symlink.
	realStore2 := filepath.Join(disk, "models-2")
	man2 := gstorepWriteArtefact(t, filepath.Join(realStore2, "blobs"),
		filepath.Join(realStore2, "manifests"), "olmo3-root-is-a-link", weights)
	pin2 := inference.LoadoutPin(sha256Hex(man2))
	rootLink := filepath.Join(base, "models")
	if err := os.Symlink(realStore2, rootLink); err != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: plant the operator's root symlink: %v", err)
	}
	gstorepBothHalves(t, rootLink, "olmo3-root-is-a-link", pin2, man2,
		"the store ROOT ITSELF is the operator's symlink to another volume — the case 24SEC-6 names")
}

// ─────────────────────────────────────────────────────────────────────────────────────────────────
// G-STOREp BOTH HALVES — A STORE CONSTRUCTED BEFORE ITS ROOT EXISTS STILL SERVES ONCE PROVISIONED.
//
// THE PLACEMENT DECISION, MADE OBSERVABLE (H-r27-3). Both production sites call NewOllamaStore("")
// at BOOT, on a box that may not be provisioned yet: the derived directories do not exist and cannot
// be resolved. A fix that resolves-and-pins at CONSTRUCTION either fails the box closed at boot —
// cmd/scd/verbs_prod.go:44 log.Fatalf under launchd KeepAlive, the crash loop and not a degraded
// appliance — or silently degrades to lazy resolution, in which case the pin was never at
// construction at all.
//
// The hermetic analogue of NewOllamaStore("") is used deliberately: a root under t.TempDir() that
// does not exist. Driving the empty-string default would reach the developer's real
// ~/.ollama/models and make this gate's verdict a fact about the box it ran on.
//
// It is GREEN at HEAD — today nothing is pinned, which is the finding — and that is the point: this
// arm does not observe the defect, it constrains the fix. A red here says the appliance will not come
// up on an unprovisioned box, which is strictly worse than the row being open.
func TestGStoreP_AStoreConstructedBeforeItsRootExistsStillServesOnceProvisioned(t *testing.T) {
	base := t.TempDir()
	store := filepath.Join(base, "not-provisioned-yet", "models")
	tag := "olmo3-provisioned-after-boot"

	if _, err := os.Lstat(store); err == nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: %q already exists, so this arm cannot observe the "+
			"unprovisioned-boot shape.", store)
	}

	s, err := inference.NewOllamaStore(store)
	if err != nil {
		t.Fatalf("NewOllamaStore(%q) FAILED on a root that does not exist yet: %v\n\n"+
			"cmd/scd's two production sites construct the store at BOOT with NewOllamaStore(\"\"), before "+
			"any provisioning has happened, and log.Fatalf on an error — under launchd KeepAlive that is a "+
			"crash loop, not a degraded appliance. Whatever 24SEC-6/24SEC-7's fix pins, it cannot pin "+
			"something that does not exist yet, and it must not turn an unprovisioned box into a "+
			"non-booting one.", store, err)
	}
	// It must also not lie in the other direction while unprovisioned.
	if s.Available(tag) {
		t.Errorf("Available(%q)==true against a store root that does not exist", tag)
	}
	if _, rerr := s.Resolve(tag); rerr == nil {
		t.Errorf("Resolve(%q) succeeded against a store root that does not exist", tag)
	}

	// ...and now the box is provisioned, with real directories at both derived paths.
	weights := []byte("weights that arrived after the store object was constructed")
	man := gstorepWriteArtefact(t, filepath.Join(store, "blobs"), filepath.Join(store, "manifests"),
		tag, weights)
	pin := inference.LoadoutPin(sha256Hex(man))

	// THE SAME store object that was constructed against nothing.
	if !s.Available(tag) {
		t.Fatalf("Available(%q)==false on the SAME store object AFTER the box was provisioned with real "+
			"directories at both derived paths.\n\n"+
			"A directory pin taken at CONSTRUCTION cannot be taken at all on an unprovisioned box, so a "+
			"fix that takes one there wedges the store for the lifetime of the process — and provisioning "+
			"is exactly the flow that populates these directories after superd is already running. The "+
			"decision recorded in gates/STORE/CONTRACT.md is that the derived directories are asked about "+
			"at the moment of USE; this arm is what makes that decision observable rather than a "+
			"paragraph.", tag)
	}
	if _, rerr := s.Resolve(tag); rerr != nil {
		t.Fatalf("Resolve(%q) failed on the SAME store object after provisioning: %v", tag, rerr)
	}
	if verr := s.VerifyArtefact(tag, pin); verr != nil {
		t.Fatalf("VerifyArtefact(%q) failed on the SAME store object after provisioning: %v", tag, verr)
	}
}
