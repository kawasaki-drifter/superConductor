//go:build gate

// Gate STORE — G-STOREq. OPEN-FINDINGS 24SEC-8 (MED, REVIEWER lane, prover pass 61, RUN not READ).
// Authored 2026-07-31 BEFORE any fix for it exists, against no implementation of it.
//
// THE DEFECT, AND IT IS THE SAME SENTENCE FOR THE THIRD TIME: *a fix at one site is a hypothesis about a
// CLASS*, with the class drawn one PRIMITIVE too narrow. 24SEC-5 taught the manifest derivation to refuse a
// SYMLINK at the path the appliance derived (`ReadWholeNoFollow`, landed dbbed4c6). O_NOFOLLOW establishes
// that the final component is not a POINTER to somewhere else. It establishes nothing about whether the
// bytes at that component are ALSO somewhere else. Change one character in the plant — `ln` instead of
// `ln -s` — and every one of 24SEC-5's four measured effects returns, byte for byte.
//
// MEASURED by the prover at f7529a1e, ON THE DAY THE SYMLINK FIX LANDED, real OllamaStore, shipped entry
// points, and REPRODUCED BY THIS GATE AT HEAD (the failing lines are in REVIEW-24SEC-8-gate.md §3):
//
//	Available == TRUE; Resolve().ManifestDigest == the OUT-OF-ROOT file's own sha256, err nil;
//	  VerifyArtefact == NIL against the out-of-root file's own pin; Open() returned the out-of-root
//	  file's bytes verbatim through the seam router.NewVerifying is wired with. The manifest is the
//	  Merkle root docs/01 §2.3 hangs the whole identity chain from, so this is an out-of-root IDENTITY
//	  read and not merely an out-of-root content read;
//	the EXACT-SIZE oracle — *"it claims 3000017 bytes and this read is bounded at 1048576"* — which has
//	  NO precondition at all on the target's content, where the blob route's oracle needs manifest
//	  control to name the digest;
//	the FIRST-BYTE oracle — *"is not JSON: invalid character 'O'"*.
//
// `link(2)` NEEDS NO READ PERMISSION ON THE SOURCE, which is what makes the oracles more than a restatement
// of what the linker already had: measured by the prover on this box, unprivileged `dave` hard-linked a
// root-owned mode-0600 file, Darwin has no fs.protected_hardlinks knob, and /etc, /Users, /private/var and
// /Library are all the same APFS Data volume, so the same-volume constraint is barely one.
//
// WHY IT IS ORTHOGONAL TO EVERY FIX SHAPE IN FLIGHT, and the fixture ASSERTS this rather than arguing it
// (assertNoSymlinkOnTheRoute below): with a hard link, NOT ONE COMPONENT the appliance opens is a symbolic
// link, at any depth. `store/` `manifests/` `registry.ollama.ai/` `library/` `<tag>/` are ordinary
// directories and `latest` is an ordinary REGULAR FILE. So no constraint on the ENTRY TYPE of what the
// appliance opens can observe it — not O_NOFOLLOW on the final component (shipped, 24SEC-3/-5), not the
// ancestor Lstat (24SEC-6/-7, `derivedDir`, landed 27a42293), not an openat through a pinned dirfd. The
// prover confirmed this the strongest available way: in a second clone it set `noFollowOpenFlag = 0` —
// 24SEC-3's and 24SEC-5's fix DELETED OUTRIGHT — and every line of the measurement came back BYTE-IDENTICAL.
// There is no link to follow, so the flag is invisible on this route, and so is any mutant of it.
//
// WHY NO EXISTING GATE SEES IT, CENSUSED RATHER THAN ASSERTED. G-STOREo's header states its own
// construction — *"Four probes, ALL SYMLINKS at derived manifest paths, differing ONLY in what lies at the
// other end"* — and its only planting primitive is os.Symlink. `os.Link` appears in ZERO files under
// gates/STORE and gates/bounded-read; the only gate files planting one anywhere in the tree are
// gates/zeroize-staging, gates/zeroize-plaintext and two gates/provision-dek mutant scripts. This gate is
// the first fixture in gates/STORE to vary the LINK PRIMITIVE rather than the link TARGET.
//
// THE ROUTING QUESTION 24SEC-8 LEFT TO THE REVIEWER, RULED HERE. The row asks whether this is a WIDENING of
// the residual gates/STORE/CONTRACT.md:166 declared at the 24SEC-3 acceptance, rather than a row of its own.
// It is a row, and the declaration says so about itself in its own last clause: *"closing it means an
// st_nlink/ownership test, which is a different property and A DIFFERENT ROW."* The declaration is scoped
// throughout to the BLOB derivation (*"a hard link IS an object inside the BLOB DIRECTORY"*), and it was
// written when the manifest still followed SYMLINKS — that is 24SEC-5, closed only at dbbed4c6 — so it
// cannot have been a decision about this site. The reviewer's ruling and the CONTRACT amendment are in
// REVIEW-24SEC-8-gate.md §2 and the change log; this comment does not restate them.
//
// THE MECHANISM IS THE BUILDER'S, AND THE PRECONDITION ON IT IS NOW MEASURED RATHER THAN OWED.
// gates/zeroize-staging/CONTRACT.md §7 is the standing rule — *the gate observes the EFFECT and says nothing
// about the mechanism* — and this gate obeys it: not one assertion below reads st_nlink, st_dev or an owner.
// But 24SEC-8 attached a caveat the reviewer had to close before an nlink test could even be ADMISSIBLE as
// one of the builder's options (*"if `ollama cp`/`pull` ever produces st_nlink>1 legitimately, an nlink==1
// refusal refuses a real artefact"*), and it recorded that Ollama's own on-disk behaviour was UNVERIFIED
// because it does not run on this box. IT DOES. Measured 2026-07-31 on the live store, Ollama 0.31.1 with
// the server up: 7 of 7 real manifests nlink=1, 1017 of 1017 real blobs nlink=1, and `ollama cp` — the
// operation scripts/provision-loadout.sh's own header names as the operator workflow — writes a NEW INODE
// with nlink=1 and byte-identical content, leaving the source untouched. The full census, and the fact that
// the probe manifest was removed by hand rather than by `ollama rm` so no blob could be touched, are in
// REVIEW-24SEC-8-gate.md §1. That closes the caveat: an nlink test is available to the builder and refuses
// nothing Ollama produces. It does not make it MANDATORY, and this gate does not make it so either.
//
// WHAT THIS GATE DOES NOT OBSERVE, RECORDED SO THE OMISSIONS ARE NOT READ AS OVERSIGHTS:
//
//   - THE EXISTENCE ORACLE. It is STRUCTURALLY ABSENT on this route, not merely untested: link(2) to a
//     target that does not exist FAILS, so there is no dangling hard link and no fourth probe. G-STOREo's
//     probe 4 has no analogue here, and its absence is a property of the primitive rather than a gap.
//   - THE SIZE CLAUSE'S CONTROL, which is deliberately NOT duplicated here.
//     TestGStoreO_TheBoundStillNamesWhatItRefusedInsideTheRoot already fires the identical oversized
//     artefact at an ORDINARY REGULAR FILE at a derived manifest path inside the root and requires the size
//     to be named there. That is the same control for the same clause at the same site; a second copy in
//     this file would be a second home for one decision, which is the defect class this unit keeps finding.
//     It is green at HEAD and frozen, and clause 3 below leans on it BY NAME.
//   - THE BLOB DERIVATION. Out of scope by the row's own statement, and the declared exemption at
//     CONTRACT.md:166 stands. One thing measured on it this round is NOT covered by that exemption's stated
//     reasoning and is routed as a candidate row in REVIEW-24SEC-8-gate.md §8 rather than gated here: a hard
//     link at a well-formed blob path makes VerifyArtefact's mismatch refusal DISCLOSE the out-of-root
//     file's sha256, which is G-STOREk's central assertion coming out FALSE one link-primitive over. It is
//     not gated here because refusing it forces a decision on the blob exemption that belongs to its own row
//     with its own measurement, and because this gate must not be the instrument by which a scope the row
//     explicitly declined arrives anyway.
//   - THE ANCESTOR AXIS (24SEC-6/-7) and THE PARSE-CONDITIONAL COMPONENTS (24SEC-9). Different fixtures,
//     different gates. Every fixture below sits under a symlinked ancestor already, because t.TempDir() is
//     under /var → /private/var on macOS, which is what makes those rows' anti-vacuity half true here by
//     construction — but observing their defect is not this gate's job.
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

// gstoreqLinkManifest plants a HARD LINK at the appliance-derived manifest path for tag, whose other name
// is target, and asserts THE EFFECT it exists to create: that the derived path and the out-of-root canary
// are THE SAME OBJECT.
//
// os.SameFile and not st_nlink, and the distinction is the whole reason this helper is written this way. A
// link count is a MECHANISM — the one the builder is most likely to reach for, and the one this gate must
// not prejudge (gates/zeroize-staging/CONTRACT.md §7). "These two names denote one object" is the EFFECT,
// it is what a hard link IS, and it is what a fixture that silently degraded into a COPY would fail. That
// degradation is not hypothetical: os.Link across filesystems gives EXDEV, and a fixture that quietly wrote
// two files would leave every assertion below passing over a store that contains nothing wrong.
//
// The derived path is deliberately NOT created by the caller first: link(2) refuses an existing name, so a
// successful plant is itself evidence that this is the appliance's own derivation and not a second file
// beside it.
func gstoreqLinkManifest(t *testing.T, store, tag, target string) string {
	t.Helper()
	p := gstoreoManifestPath(store, tag)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: mkdir %s: %v", filepath.Dir(p), err)
	}
	if err := os.Link(target, p); err != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: hard-link %s -> %s: %v\n\n"+
			"If this is EXDEV, the canary and the store are on different filesystems and this gate cannot "+
			"be built here — it must FAIL rather than quietly become a test about two ordinary files.",
			p, target, err)
	}
	linked, lerr := os.Lstat(p)
	canary, cerr := os.Lstat(target)
	if lerr != nil || cerr != nil || !os.SameFile(linked, canary) {
		t.Fatalf("FIXTURE BROKEN, not a verdict: %q and the canary %q are NOT the same object "+
			"(errs %v / %v) — os.Link produced a COPY or fell short, and every assertion below would "+
			"pass over a store containing nothing wrong.", p, target, lerr, cerr)
	}
	if !linked.Mode().IsRegular() {
		t.Fatalf("FIXTURE BROKEN, not a verdict: the planted entry at %q is not a REGULAR FILE (%v) — "+
			"the entire point of this row is that it is one.", p, linked.Mode())
	}
	return p
}

// assertNoSymlinkOnTheRoute Lstats every component from the store root DOWN TO the derived manifest path and
// requires each one to be an ordinary directory, with the leaf an ordinary regular file.
//
// This is the control that makes the finding SHAPE-INDEPENDENT, and it is mechanical here rather than
// argued in a comment (prover pass 60's law). If it holds, then no fix that constrains the ENTRY TYPE of
// what the appliance opens can observe this defect — not O_NOFOLLOW on the final component, not the
// ancestor Lstat `derivedDir` performs, not an openat through a pinned dirfd — because there is nothing on
// the route for any of them to refuse. If a later round makes it fail, the fixture has drifted onto the
// symlink axis and this gate has stopped testing what it says it tests.
//
// It starts AT THE STORE ROOT and not at /, for G-STOREo's measured reason: t.TempDir() lives under
// /var → /private/var on macOS, so a walk from / would fail for a reason that has nothing to do with the
// property, and every fixture in this file sits under that symlinked ancestor already.
func assertNoSymlinkOnTheRoute(t *testing.T, store, derived string) {
	t.Helper()
	rel, err := filepath.Rel(store, derived)
	if err != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: %q is not under the store root %q: %v", derived, store, err)
	}
	at := store
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		at = filepath.Join(at, part)
		fi, lerr := os.Lstat(at)
		if lerr != nil {
			t.Fatalf("FIXTURE BROKEN, not a verdict: cannot Lstat route component %q: %v", at, lerr)
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			t.Fatalf("FIXTURE BROKEN, not a verdict: route component %q is a SYMLINK. This gate's whole "+
				"claim is that NOTHING on the route is one, so that no entry-type fix can see the defect. "+
				"With a symlink here it is testing 24SEC-5 again, and passing for the wrong reason.", at)
		}
		if at != derived && !fi.IsDir() {
			t.Fatalf("FIXTURE BROKEN, not a verdict: route component %q is not a directory (%v).", at, fi.Mode())
		}
	}
	fi, lerr := os.Lstat(derived)
	if lerr != nil || !fi.Mode().IsRegular() {
		t.Fatalf("FIXTURE BROKEN, not a verdict: the derived manifest path %q is not a regular file "+
			"(err %v) — the leaf must be as ordinary as the directories above it.", derived, lerr)
	}
}

// G-STOREq — THE MANIFEST THE APPLIANCE READS IS THE OBJECT THE APPLIANCE'S OWN DERIVATION PUT THERE, NOT
// BYTES THAT MERELY HAVE A NAME IN THE STORE.
//
// Three probes, all HARD LINKS at derived manifest paths, differing in what the other name holds: a VALID
// manifest naming in-root blobs, a non-JSON secret, and an OVERSIZED artefact. There is no fourth probe
// because there cannot be one — see the header on the existence oracle.
//
// AND SINCE THE 24SEC-8 ACCEPTANCE THEY ALSO DIFFER IN HOW MANY NAMES THE BYTES HAVE — the secret's have
// three, the other two have two. That asymmetry is deliberate, it is asserted below rather than assumed,
// and builder hole H-24SEC-8-1 is why: it is what makes clause 2 able to see a refusal that DISCLOSES the
// count, which was MEASURED to leave this entire suite green. Two clauses over them:
//
//	(1) THE IDENTITY HALF — over the valid canary the store must not report Available, must not resolve an
//	    identity, must not Open its bytes and must not VERIFY it against the canary's own pin. This is the
//	    arm a fix that only improved error messages would fail, and it is what makes clause (2) mean
//	    something. It is also the arm that does not depend on any argument about which uid runs what: the
//	    plist's *"scd must never run as root"* means the linker and the appliance may well be the same uid,
//	    and this clause is broken regardless, because it is about PROVENANCE and not about read permission.
//	(2) THE ORACLE HALF — every one of the three must be REFUSED, and the three refusals must be
//	    INDISTINGUISHABLE once tag, derived path and canary name are elided. A store that did not read what
//	    the second name pointed at cannot tell a 3 MB artefact from a 301-byte secret. Any refusal that
//	    varies with the target's SIZE or its FIRST BYTE is that oracle, whatever the wording.
//
// BOTH HALVES: an ordinary regular-file manifest in THE SAME STORE — one name, no link of any kind — must
// stay available, resolve, open its own bytes and verify. A store that refused every manifest, or every
// store containing a hard link anywhere, passes both clauses above and dies here. The census in the header
// is what makes this control mean something beyond a formality: `ollama cp` produces exactly this shape.
func TestGStoreQ_AHardLinkedManifestIsNotTheAppliancesOwnDerivation(t *testing.T) {
	base := t.TempDir()
	store := filepath.Join(base, "store")
	outside := filepath.Join(base, "OUTSIDE")

	// The BOTH-HALVES control, written first because the valid canary is a COPY of its bytes: an ordinary
	// artefact whose manifest is a regular file at the derived path and whose one weights blob is a regular
	// file at its content-addressed name. Nothing about it is exotic, and nothing about it is linked.
	legitTag := "olmo3-legit-one-name-only"
	weights := []byte("legitimate-weights-in-a-REGULAR-FILE-inside-the-store")
	weightsDigest := "sha256:" + sha256Hex(weights)
	writeFile(t, blobPath(store, weightsDigest), weights)
	legitManifest := writeManifestNaming(t, store, legitTag, []jsonLayer{
		{MediaType: mtModel, Digest: weightsDigest, Size: len(weights)},
	})
	legitPin := inference.LoadoutPin(sha256Hex(legitManifest))

	// CANARY 1 — a VALID manifest, byte-identical to the control's, whose ONLY other name is outside the
	// store root. Every blob it names resolves legitimately INSIDE the root, so nothing downstream of the
	// read can refuse it: Available's blob loop passes, the pin matches, VerifyArtefact's Merkle pass
	// succeeds. docs/00 §1 makes an air-gapped box holding operator material the whole point.
	canaryValid := filepath.Join(outside, "valid-manifest-outside-the-root.json")
	writeFile(t, canaryValid, legitManifest)

	// CANARY 2 — not JSON, and its first byte is the oracle. 301 bytes, the prover's own figure.
	secretHead := "OPERATOR-SECRET-"
	secretBody := []byte(secretHead + strings.Repeat("x", 301-len(secretHead)))
	canaryNotJSON := filepath.Join(outside, "operator-secret.txt")
	writeFile(t, canaryNotJSON, secretBody)

	// AND CANARY 2 IS GIVEN A SECOND NAME OF ITS OWN, BEFORE ANYTHING IS PLANTED. This is the one respect
	// in which the three probes are not symmetrical, and it was added AT THE 24SEC-8 ACCEPTANCE for builder
	// hole H-24SEC-8-1, which was MEASURED rather than argued: with all three canaries reaching the same
	// number of names, a refusal that DISCLOSES that number is constant across the probe set, so clause 2
	// compares two identical strings and passes. The builder measured a tree in which the refusal says
	// *"these bytes have 3 names"* and the ENTIRE SUITE stays green (REPORT-24SEC-8-builder.md §4, M4). The
	// count is a fact about the OTHER object — a target that already had three names reads 4 — and link(2)
	// needs no read permission on the source to obtain it, so disclosing it is an oracle of this row's own
	// class. It was not printed, and until this line nothing but that decision was holding the line.
	//
	// TWO NAMES HERE, THREE AFTER THE PLANT, against TWO for the other probes — so any refusal carrying the
	// count varies across the probe set and clause 2 bites it with no new wording frozen and no new clause.
	//
	// IT IS STILL AN EFFECT AND NOT A MECHANISM. Nothing here reads st_nlink; what is asserted is that N
	// DIRECTORY ENTRIES THIS FIXTURE CREATED DENOTE ONE OBJECT, which is what a hard link IS. The
	// alternative the builder offered — assert that no refusal contains a decimal rendering of any probe's
	// link count — would have had the gate read st_nlink itself and freeze a shape, and
	// gates/zeroize-staging/CONTRACT.md §7 is why it was declined.
	canaryNotJSONSecond := filepath.Join(outside, "operator-secret-ALSO-KEPT-HERE.txt")
	if err := os.Link(canaryNotJSON, canaryNotJSONSecond); err != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: give the secret canary a second name %q: %v\n\n"+
			"Without it every probe's bytes have the same number of names and clause 2 cannot observe a "+
			"refusal that discloses that number (H-24SEC-8-1, measured).", canaryNotJSONSecond, err)
	}

	// CANARY 3 — OVERSIZED. No precondition at all on its content: this oracle reports the exact apparent
	// size of any path the box can stat, and link(2) needs no read permission to reach one.
	canaryHuge := filepath.Join(outside, "oversized-artefact.bin")
	gstoreoPlantSized(t, canaryHuge, []byte(secretHead+"oversized\n"), gstoreoOversizedBytes)

	probes := []struct {
		tag, target, what string
	}{
		{"probe-hardlink-to-a-valid-manifest", canaryValid, "a VALID manifest outside the root"},
		{"probe-hardlink-to-a-secret", canaryNotJSON, "a non-JSON secret outside the root"},
		{"probe-hardlink-to-an-oversized-file", canaryHuge, "an OVERSIZED file outside the root"},
	}
	paths := make([]string, len(probes))
	for i, p := range probes {
		paths[i] = gstoreqLinkManifest(t, store, p.tag, p.target)
		assertNoSymlinkOnTheRoute(t, store, paths[i])
	}

	// THE ASYMMETRY IS ASSERTED AND NOT ASSUMED (H-24SEC-8-1). Probe 2's bytes are now reachable by THREE
	// directory entries — the derived path, the canary, and the second name written above — and probes 1
	// and 3's by exactly two. Each is checked as the effect (these names denote one object), so a
	// filesystem that quietly turned os.Link into a copy leaves this fixture failing loudly rather than
	// leaving clause 2 comparing two refusals about two unrelated files.
	for _, n := range []string{canaryNotJSON, canaryNotJSONSecond} {
		a, aerr := os.Lstat(paths[1])
		b, berr := os.Lstat(n)
		if aerr != nil || berr != nil || !os.SameFile(a, b) {
			t.Fatalf("FIXTURE BROKEN, not a verdict: the derived path %q and %q are NOT the same object "+
				"(errs %v / %v) — probe 2's bytes must have THREE names where the others have two, or a "+
				"refusal that discloses the count is constant across the probe set and clause 2 asserts "+
				"nothing about it (H-24SEC-8-1).", paths[1], n, aerr, berr)
		}
	}
	for _, other := range []string{canaryValid, canaryHuge} {
		a, aerr := os.Lstat(canaryNotJSONSecond)
		b, berr := os.Lstat(other)
		if aerr == nil && berr == nil && os.SameFile(a, b) {
			t.Fatalf("FIXTURE BROKEN, not a verdict: the secret's second name %q is the SAME OBJECT as "+
				"canary %q — the probes' name counts have collapsed back to equal and the asymmetry "+
				"H-24SEC-8-1 asked for is gone.", canaryNotJSONSecond, other)
		}
	}

	s, err := inference.NewOllamaStore(store)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	// ---- CLAUSE 1: THE IDENTITY HALF, over the valid canary. ----
	validTag := probes[0].tag
	if s.Available(validTag) {
		t.Errorf("Available(%q)==true — the object at the appliance-derived manifest path %q has a SECOND "+
			"NAME at %q, OUTSIDE the store root %q, and the appliance served it as its own. 24SEC-8: "+
			"O_NOFOLLOW establishes that the final component is not a POINTER to somewhere else; it "+
			"establishes nothing about whether the bytes at that component are ALSO somewhere else. "+
			"Nothing on this route is a symbolic link, at any depth — asserted above, not assumed.",
			validTag, paths[0], canaryValid, store)
	}
	if art, rerr := s.Resolve(validTag); rerr == nil {
		t.Errorf("Resolve(%q) returned an identity %q for bytes whose provenance is a writer OUTSIDE the "+
			"store root (%q). The MANIFEST is the Merkle root docs/01 §2.3 hangs the whole identity chain "+
			"from and the thing the loadout pin attests, so this is an out-of-root IDENTITY read, not an "+
			"out-of-root content read.", validTag, string(art.ManifestDigest), canaryValid)
	}
	if rc, oerr := s.Open(validTag); oerr == nil {
		got, _ := io.ReadAll(rc)
		_ = rc.Close()
		t.Errorf("Open(%q) returned %d bytes for a manifest the appliance's derivation never wrote "+
			"(identical to the outside file: %v). Open is the seam injected into router.NewVerifying — "+
			"cmd/scd/verbs_prod.go and compute_prod.go wire it — so this is a read primitive at the "+
			"shipped API boundary.", validTag, len(got), string(got) == string(legitManifest))
	}
	if verr := s.VerifyArtefact(validTag, legitPin); verr == nil {
		t.Errorf("VerifyArtefact(%q) returned NIL against the OUTSIDE file's own pin — the LOAD-TIME act "+
			"(docs/01 §2.3, *verification is a load-time act*) certified an artefact whose identity bytes "+
			"the appliance's own derivation did not put there. This is 24SEC-5 arm 4 verbatim with `ln` "+
			"in place of `ln -s`, which is the whole of the change.", validTag)
	}

	// ---- CLAUSE 2: THE ORACLE HALF. ----
	refusals := make([]string, len(probes))
	for i, p := range probes {
		_, rerr := s.Resolve(p.tag)
		if rerr == nil {
			t.Errorf("Resolve(%q) did NOT refuse a hard-linked manifest whose other name holds %s (%q).",
				p.tag, p.what, p.target)
			continue
		}
		refusals[i] = gstoreoElide(rerr.Error(), paths[i], p.target, p.tag)
		if s.Available(p.tag) {
			t.Errorf("Available(%q)==true over a hard-linked manifest whose other name holds %s", p.tag, p.what)
		}
	}
	// The reference is the FIRST probe that produced a refusal, not probe 0. Probe 0 produces none at HEAD
	// — that is clause 1's whole finding — and anchoring on it would make this clause skip itself silently
	// on exactly the tree it exists to judge. G-STOREo measured that mistake in its own first draft; this
	// gate inherits the fix rather than the bug.
	ref := -1
	for i := range probes {
		if refusals[i] != "" {
			ref = i
			break
		}
	}
	if ref < 0 {
		t.Errorf("NOT ONE of the %d hard-linked manifests was refused, so the indistinguishability clause "+
			"below has nothing to compare. Every clause of this gate is reported above; this line exists "+
			"so that the silence is a verdict rather than an absence.", len(probes))
	}
	for i := range probes {
		if i == ref || ref < 0 || refusals[i] == "" {
			continue // ref itself, or already reported above as a missing refusal
		}
		if refusals[i] != refusals[ref] {
			t.Errorf("THE REFUSAL VARIES WITH WHAT THE OTHER NAME HOLDS, so the appliance READ IT.\n"+
				"  %s → %s\n  %s → %s\n\n"+
				"With the tag, the derived path and the canary name elided, these are the same question "+
				"asked of the same store about the same appliance-derived name, and the only thing that "+
				"differs is what a second directory entry outside the root points at. A store that did not "+
				"read those bytes cannot tell a %d-byte artefact from a 301-byte secret. This one clause "+
				"closes both measured oracles — SIZE and FIRST BYTE — without freezing any wording, and it "+
				"is satisfied by any fix that refuses the object BEFORE reading it.",
				probes[ref].what, refusals[ref], probes[i].what, refusals[i], int64(gstoreoOversizedBytes))
		}
	}

	// CLAUSE 3 — THE SIZE ORACLE, stated literally because OPEN-FINDINGS 24SEC-8 makes it non-optional and
	// names it as the thing this route has that the blob route does not (it has NO precondition on the
	// target's content). Its CONTROL is TestGStoreO_TheBoundStillNamesWhatItRefusedInsideTheRoot, in
	// gstoreo_manifest_link_resolution_test.go, deliberately not duplicated here: without that control this
	// clause is satisfiable by deleting core/artefact/read.go's size message, which is a weakening of
	// 24COST-P2's virtue dressed as a security fix.
	if refusals[2] != "" && strings.Contains(refusals[2], strconv.Itoa(gstoreoOversizedBytes)) {
		t.Errorf("the refusal for %q carries the EXACT APPARENT SIZE (%d) of a file whose bytes live "+
			"outside the store root:\n  %s\n\nThe linker needed no read permission on that file to put a "+
			"second name on it, and the appliance has now reported its size. That is 24COST-P2's bound "+
			"refusal working exactly as designed — a virtue over a contained artefact and a disclosure "+
			"over an uncontained one.",
			probes[2].tag, int64(gstoreoOversizedBytes), refusals[2])
	}
	// CLAUSE 4 — THE CONTENT CLAUSE. Honestly labelled: today the first-byte oracle leaks ONE character
	// through encoding/json's own message, which clause 2 catches and this one does not. What this clause
	// forbids is the shippable "helpful" refusal that echoes the head of what it read.
	if refusals[1] != "" && strings.Contains(refusals[1], secretHead) {
		t.Errorf("the refusal for %q carries the CONTENT of a file outside the store root:\n  %s",
			probes[1].tag, refusals[1])
	}

	// ---- BOTH HALVES ----
	// The control's manifest has ONE name. Asserted, because a control that had silently acquired a second
	// one would make this half agree with any fix at all.
	legitPath := gstoreoManifestPath(store, legitTag)
	assertNoSymlinkOnTheRoute(t, store, legitPath)
	for _, p := range paths {
		a, aerr := os.Lstat(legitPath)
		b, berr := os.Lstat(p)
		if aerr == nil && berr == nil && os.SameFile(a, b) {
			t.Fatalf("FIXTURE BROKEN, not a verdict: the control manifest %q is the SAME OBJECT as the "+
				"planted probe %q — the both-halves control is one of the probes.", legitPath, p)
		}
	}
	if !s.Available(legitTag) {
		t.Fatalf("Available(%q)==false — an ORDINARY single-named regular-file manifest was refused. Fail "+
			"closed on the second name, not on everything, and not on every store that happens to contain "+
			"a hard link somewhere. MEASURED on the live Ollama 0.31.1 store this round: 7/7 real manifests "+
			"and 1017/1017 real blobs have exactly one name, and `ollama cp` writes a new inode — so this "+
			"control is the shape the appliance actually meets, not a formality.", legitTag)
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
		t.Fatalf("VerifyArtefact(%q) failed on an ordinary artefact against its true pin: %v", legitTag, verr)
	}
}

// G-STOREq BOTH HALVES, CROSS-CRITERION — AN ARTEFACT THE OPERATOR NAMED MAY STILL HAVE MORE THAN ONE NAME.
//
// The cheapest fix for this row is to impose the link-count test inside ReadWhole (or inside OpenRegular)
// for every caller. It closes every clause above and it BRICKS THE BOOT, which is the asymmetry
// core/artefact/open_unix.go exists to argue and OpenRegularNoFollow's doc comment states as a CRITERION
// rather than a list: *"An artefact the OPERATOR named — a loadout, a pubkey, a config on the boot path —
// is the opposite case."*
//
// AND THE CRITERION IS ABOUT WHO NAMED THE ARTEFACT, NOT ABOUT WHICH LINK PRIMITIVE IS AT IT. That is the
// reason this half is not a copy of G-STOREo's third test with a different verb: a second name on the
// operator's own loadout says nothing whatever about who named it, so a link-count refusal on that path
// refuses an operator artefact for a property that is not the criterion. The shape is ordinary
// administration — a dated provisioning artefact (`loadout-2026-07-31.json`) and a stable name
// (`loadout.json`) kept as two directory entries for ONE file, which is precisely what an operator reaches
// for to avoid a dangling link, and precisely what scripts/provision-loadout.sh's output invites.
//
// inference.LoadManifest is the function cmd/scd/verbs_prod.go:44 and compute_prod.go call with
// os.Getenv("SC_LOADOUT"), and it reads through the SAME artefact.ReadWhole this row's fix must change.
// Failure here is log.Fatalf at boot under launchd KeepAlive: the crash loop, not a degraded appliance.
//
// It lives in THIS file rather than in gates/bounded-read because the two halves must be inseparable:
// whoever satisfies the refusal reads the permission in the same breath. It is GREEN at HEAD, on purpose.
// Its job is not to catch today's defect; its job is to make one class of tomorrow's fix impossible.
func TestGStoreQ_AnOperatorNamedArtefactMayStillHaveASecondName(t *testing.T) {
	base := t.TempDir()
	dated := filepath.Join(base, "provisioned", "loadout-2026-07-31.json")
	writeFile(t, dated, []byte(`{"entries":[{`+
		`"name":"reason-model","ollama_tag":"olmo3-instruct:7b","capability":"reason",`+
		`"tier":"local","origin":"provisioned","license":"apache-2.0",`+
		`"digest":"0123456789abcdef","engine":"gguf","priority":1}]}`))

	stable := filepath.Join(base, "loadout.json") // what the operator sets SC_LOADOUT to
	if err := os.Link(dated, stable); err != nil {
		t.Fatalf("FIXTURE BROKEN, not a verdict: plant the operator's second name: %v", err)
	}
	a, aerr := os.Lstat(stable)
	b, berr := os.Lstat(dated)
	if aerr != nil || berr != nil || !os.SameFile(a, b) {
		t.Fatalf("FIXTURE BROKEN, not a verdict: %q and %q are not the same object (errs %v / %v) — this "+
			"half asserts nothing unless the operator's own path really has a second name.",
			stable, dated, aerr, berr)
	}
	if a.Mode()&os.ModeSymlink != 0 {
		t.Fatalf("FIXTURE BROKEN, not a verdict: %q is a SYMLINK. G-STOREo's third test already owns that "+
			"case; this one is about the OTHER primitive and must not silently become a copy of it.", stable)
	}

	m, err := inference.LoadManifest(stable)
	if err != nil {
		t.Fatalf("LoadManifest(%q) REFUSED the operator's own loadout because it has a second name %q: %v\n\n"+
			"24SEC-8 is about an artefact whose name the APPLIANCE derived. This one the OPERATOR named, and "+
			"open_unix.go argues the asymmetry at length: a link count says nothing about who named the "+
			"artefact, so refusing on it here buys no confidentiality and stops the box coming up. cmd/scd's "+
			"wireVerbs log.Fatalf's on this error, under launchd KeepAlive — so the fix that passed the arms "+
			"above would have shipped a crash loop. Fix the site the appliance derived (ollama_store.go's "+
			"manifest read), not the class.", stable, dated, err)
	}
	if len(m.Entries) != 1 {
		t.Fatalf("LoadManifest(%q) loaded %d entries through the operator's second name, want 1 — the "+
			"loadout was admitted and then read into something other than itself.", stable, len(m.Entries))
	}
	// artefact.ControlFileMax is referenced so this file's dependency on the bound is explicit rather than
	// inherited through gstoreoPlantSized: clause 3 above is only meaningful while the oversized canary is
	// above it, and that is asserted inside gstoreoPlantSized against this same constant.
	if gstoreoOversizedBytes <= artefact.ControlFileMax {
		t.Fatalf("FIXTURE BROKEN, not a verdict: the oversized canary (%d) is no longer above the bound "+
			"(%d), so clause 3 of the test above asserts nothing.",
			int64(gstoreoOversizedBytes), int64(artefact.ControlFileMax))
	}
}
