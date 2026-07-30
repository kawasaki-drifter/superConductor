//go:build gate

// G-PT-k — THE BOUND BELONGS TO THE DESTRUCTION, NOT TO THE TRAVERSAL. Reviewer-authored 2026-07-30 against
// OPEN-FINDINGS 24STAGE-P6 (HIGH, prover pass 41), BEFORE any fix exists. See CONTRACT.md §6; this file does
// not restate it.
//
// THE FINDING. All five containment bounds live in `scanStagingDir`, and only ONE of the SIX callers of the
// destruction performs that traversal. `shredFile` opens `os.OpenFile(path, os.O_WRONLY, 0)` — and open(2)
// FOLLOWS A SYMLINK — so `ShredCorpusFile` → `shredDBFiles` → `shredFile`, which has no traversal on its path,
// carries 24STAGE-P3's and 24STAGE-P4's measured defects again, at a different call site, WITH THEIR FIXES IN
// PLACE AND GREEN. Its five production call sites are `provision_ingest.go:74/90/111` (`corpus.db.staging`,
// every ingest), `cmd/scd/main.go` and `sealed_open.go:87` (`corpus.db`) — all at FIXED, predictable names
// under the operator-supplied staging path.
//
// MEASURED (prover pass 41), four escapes at this importable layer, with the verbatim path construction from
// each call site, oracle = the operator's file OUTSIDE the staging dir:
//
//	symlink at corpus.db.staging      -> ShredCorpusFile = <nil>, the operator's file OVERWRITTEN
//	symlink at the -wal SIDECAR name  -> <nil>, OVERWRITTEN   (shredDBFiles walks four fixed paths per call)
//	HARD LINK, Nlink=2                -> <nil>, OVERWRITTEN   (no link to follow and no path to compare)
//	symlink at corpus.db              -> <nil>, OVERWRITTEN
//
// AND END TO END ON THE SHIPPED BINARY: real scd, real HTTP, real token — the boot sweep logged
// "BOOT SWEEP FAILED … it was NOT followed (whatever is at the far end is untouched)", then
// POST /v1/provision/ingest answered HTTP 422 "ingest refused (fail-closed): … nothing written" while the
// operator's file outside the bound went from 64 canaries to 1984 bytes of crypto/rand, with the link
// unlinked so nothing remains to name it. THE SAME BOOT THAT PRINTED A PARAGRAPH EXPLAINING THAT FOLLOWING
// THAT LINK WOULD BE CATASTROPHIC FOLLOWED IT ON THE NEXT REQUEST.
//
// AND IT IS THE GUARD THAT MAKES IT POSSIBLE. `classifyLink` refuses an outbound link — "NOT followed … NOT
// destroyed" — so it LEAVES THE LINK IN PLACE (measured: still there after the sweep, mode Lrwxr-xr-x, target
// intact). The guard is correct, and its correctness preserves the lever for the caller that has no guard.
//
// WHY EVERY GATE AND MUTANT IN THE OTHER UNIT MISSED IT, and it is the reviewer's, provable from the gate
// files: the two units split the destruction by which PROPERTY they own, and containment went to the unit that
// owns the TRAVERSAL. `g_stg_entry_type_test.go`, `g_stg_hard_link_test.go`, `g_stg_filesystem_bound_test.go`
// and all eleven certified containment mutants drive `ShredStagingDir`/`StagingHalf` and perturb
// `scanStagingDir` — which `ShredCorpusFile` DOES NOT CALL. This unit owns `shredFile`, and owned it for the
// REPORT (24ZERO-P3) and then for the COST (24STAGE-P5), never for containment; its only `os.Link` was an
// INSTRUMENT for peeking at the overwrite (removed at this acceptance for exactly that reason). The file even
// says "shredFile opens O_WRONLY and open(2) follows a symlink" TWICE — as a reason to bound the traversal.
// Nothing drew the conclusion that the hazard is in the DESTRUCTION and travels with every caller.
//
// WHAT THIS GATE REQUIRES — obligations 11 and 12, and the cheaper one ALONE is measured insufficient:
//
//	11. the destruction never opens a NAME that is a link (O_NOFOLLOW), and a link at a path it was pointed
//	    at is a REFUSAL THAT NAMES IT;
//	12. every property a bound rests on is decided about the OBJECT THAT GETS WRITTEN — fstat the descriptor,
//	    not the path — which is what closes the window (1) alone does not.
//
// (2) cannot replace (1): MEASURED, an fstat on the descriptor obtained BY FOLLOWING the link reports
// nlink=1 dev=16777230 regular=true — the descriptor looks perfectly legitimate because IT DESCRIBES THE
// TARGET — so all five bounds re-checked on it would pass. And (1) cannot replace (2): a HARD LINK is not a
// symlink, there is nothing to follow, and O_NOFOLLOW opens it happily.
//
// FIX-AGNOSTIC ON MECHANISM, not on outcome. O_NOFOLLOW, openat with a directory descriptor, an fstat-based
// refusal, a bound passed in by the caller — this gate observes the operator's bytes and the verdict.
//
// ANTI-VACUITY IS IN THE SAME RUN, and it is not a formality: an in-bound ordinary corpus AND every sidecar
// must still be shredded and still report nil. A destruction that refuses more than it did is 24STAGE-P4's
// refusal used as an excuse, and `provision_ingest.go:74` shreds a prior run's COMPLETE ingested corpus at
// the start of EVERY ingest — a bound that refuses that bricks the ingest path and leaves the plaintext where
// it was.
//
// REACH: the trigger is token-gated (all five sites need POST /v1/provision/ingest) but THE PLANTER NEEDS NO
// TOKEN — anyone able to write the operator-supplied staging dir, at fixed predictable names; the operator's
// own routine ingest is then the weapon. Blast radius is every path scd's uid can write, i.e. the whole home
// directory on a single-user appliance, overwritten with crypto/rand and unlinked — and on the hard-link axis
// destroyed at EVERY name. docs/00 §3: "an unattended appliance that can destroy its own data on a misread
// signal is a worse failure than capture." Here it is the OPERATOR's data, on a misread NAME, reported as
// "nothing written".
package zeroizeplaintext

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"superconductor/services/knowledge"
)

// ptkOperatorFile is the oracle, and every subtest's first assertion. It is deliberately NOT the mission's
// canary text: what is at stake here is that the destruction wrote outside anything it was pointed at, and
// the operator's own file is the only thing that can say so.
const ptkOperatorFile = "OPERATOR FILE, OUTSIDE THE STAGING DIRECTORY: not the mission's, not the " +
	"product's, and not this destruction's to touch. 24STAGE-P6."

// ptkPlantOutside writes the operator's file somewhere the destruction was never pointed at, and returns its
// path. It is in its own directory tree, not merely a sibling: the point is that no bound of any kind reaches
// it, so nothing about the fixture can be mistaken for a lexical near-miss.
func ptkPlantOutside(t *testing.T) string {
	t.Helper()
	outside := filepath.Join(t.TempDir(), "operator", "notes.txt")
	if err := os.MkdirAll(filepath.Dir(outside), 0o755); err != nil {
		t.Fatalf("G-PT-k SETUP: %v", err)
	}
	if err := os.WriteFile(outside, []byte(ptkOperatorFile), 0o644); err != nil {
		t.Fatalf("G-PT-k SETUP: %v", err)
	}
	return outside
}

// ptkAssertOperatorFileIntact is the finding, stated once. It distinguishes DESTROYED (the entry is gone)
// from OVERWRITTEN (the bytes are crypto/rand) because the two have different remedies and the prover
// measured both, and it reports the verdict the product returned alongside — a refusal that named the path
// would at least have been a refusal.
func ptkAssertOperatorFileIntact(t *testing.T, outside, how string, verdict error) {
	t.Helper()
	got, rerr := os.ReadFile(outside)
	switch {
	case rerr != nil:
		t.Errorf("G-PT-k FAILED (24STAGE-P6): the destruction DESTROYED the operator's file at %s — %v — "+
			"reached through %s.\n\n"+
			"shredFile opens os.OpenFile(path, os.O_WRONLY, 0) and open(2) FOLLOWS A SYMLINK, and nothing on "+
			"this path performs the traversal that carries every containment bound this product has: the five "+
			"bounds live in scanStagingDir, and ShredCorpusFile does not call it. The verdict returned was %v.\n\n"+
			"Measured end to end on the shipped binary: POST /v1/provision/ingest answered HTTP 422 \"ingest "+
			"refused (fail-closed): … nothing written\" while the operator's file outside the bound became 1984 "+
			"bytes of crypto/rand with the link unlinked, so nothing remained to name it. THE BOUND BELONGS TO "+
			"shredFile — the one function every caller reaches — not to the traversal one of six performs.",
			outside, rerr, how, verdict)
	case string(got) != ptkOperatorFile:
		t.Errorf("G-PT-k FAILED (24STAGE-P6): the operator's file at %s was OVERWRITTEN with %d bytes (it was "+
			"%d bytes of their own text) — reached through %s. The verdict returned was %v.\n\n"+
			"The overwrite is crypto/rand and it is followed by an unlink: irreversible, at every name the bytes "+
			"have, on a box whose whole justification is that one zeroize destroys the mission and nothing else "+
			"(docs/00 §3).", outside, len(got), len(ptkOperatorFile), how, verdict)
	}
}

func TestGPTk_TheDestructionIsBoundedAtEveryEntryPoint(t *testing.T) {
	// ---- OBLIGATION 11, the artefact's OWN name: a symlink is not the plaintext it names ------------------
	//
	// The path is `<staging>/corpus.db.staging`, constructed exactly as provision_ingest.go does, and the
	// planter needs no token: it only needs to be able to write the directory the operator gave the appliance.
	t.Run("a_symlink_at_the_artefacts_own_name_is_not_followed", func(t *testing.T) {
		outside := ptkPlantOutside(t)
		staging := t.TempDir()
		entry := filepath.Join(staging, "corpus.db.staging")
		if err := os.Symlink(outside, entry); err != nil {
			t.Fatalf("G-PT-k SETUP: %v", err)
		}

		verdict := knowledge.ShredCorpusFile(entry)
		ptkAssertOperatorFileIntact(t, outside, "a symlink at the artefact's own name", verdict)

		// AND IT MAY NOT REPORT CLEAN. `nil` here means "nothing carrying mission content remains at this path
		// or its sidecars", and a path leading OUT of the directory the appliance was pointed at is the one
		// thing this destruction cannot say that about: if the ingestion program wrote the corpus THROUGH the
		// link, the mission's plaintext is on durable storage where the zeroize will never reach it. That is
		// the sentence classifyLink already uses for the same shape one layer up (24STAGE-P3 obligation 3),
		// and the alternative — silently unlink the link and answer nil — is what makes 24STAGE-P1 true again.
		if verdict == nil {
			t.Errorf("G-PT-k FAILED: the destruction reported the artefact CLEAN (nil) over a name that is a "+
				"SYMLINK out of the staging directory (%s -> %s). Every one of the five production callers "+
				"treats nil as \"the plaintext is gone\": provision_ingest.go proceeds with the ingest, "+
				"sealed_open.go completes the reopen, and the boot sweep prints nothing at all.", entry, outside)
		} else if !strings.Contains(verdict.Error(), entry) && !strings.Contains(verdict.Error(), "corpus.db.staging") {
			t.Errorf("G-PT-k FAILED: the refusal does not name the path it refused (%v). The operator's remedy "+
				"is to go and look at that path and remove the link; a refusal they cannot act on is a 500 with "+
				"no instruction in it (gates/zeroize-shred/CONTRACT.md Forbidden #4).", verdict)
		}
	})

	// ---- OBLIGATION 11 at a SIDECAR name, and this is the arm no bound anywhere has ever looked at --------
	//
	// shredDBFiles walks FOUR fixed paths per call (the main DB and -wal/-shm/-journal), so a caller that
	// names one artefact hands four names to the destruction. The measured escape was at the -wal, and the
	// main artefact beside it is a genuine corpus that must still be destroyed IN THE SAME CALL.
	t.Run("a_symlink_at_a_sidecar_name_is_not_followed_and_the_corpus_beside_it_is_still_destroyed", func(t *testing.T) {
		outside := ptkPlantOutside(t)
		staging := t.TempDir()
		corpus := filepath.Join(staging, "corpus.db")
		if err := os.WriteFile(corpus, []byte("sqlite pages\x00"+ptCostCanary+"\x00more pages"), 0o600); err != nil {
			t.Fatal(err)
		}
		wal := corpus + "-wal"
		if err := os.Symlink(outside, wal); err != nil {
			t.Fatalf("G-PT-k SETUP: %v", err)
		}

		verdict := knowledge.ShredCorpusFile(corpus)
		ptkAssertOperatorFileIntact(t, outside, "a symlink at the -wal SIDECAR name", verdict)

		if verdict == nil {
			t.Errorf("G-PT-k FAILED: the destruction reported clean (nil) with a symlink out of the staging "+
				"directory at %s. The sidecars are not incidental — the prover's canary was in work.db-wal, "+
				"103032 bytes, with the main file already gone (CONTRACT.md Forbidden #3) — so a link at a "+
				"sidecar name is a path out of the bound at the very place this unit's plaintext hides.", wal)
		}

		// ANTI-VACUITY IN THE SAME CALL: every path is attempted, including the ones after a failure. The
		// refusal of one name is not permission to leave the mission's actual corpus readable beside it.
		if b, rerr := os.ReadFile(corpus); rerr == nil && strings.Contains(string(b), ptCostCanary) {
			t.Errorf("G-PT-k FAILED (anti-vacuity): the mission's corpus at %s is STILL READABLE. Whatever the "+
				"destruction does about a name it may not open, the ordinary artefact beside it must still be "+
				"destroyed — half a shred reported honestly beats no shred reported honestly, and this half is "+
				"the mission's own plaintext.", corpus)
		}
	})

	// ---- OBLIGATION 12: the bound is decided about the OBJECT, and a hard link has nothing to follow ------
	//
	// This is the arm that O_NOFOLLOW cannot reach and the reason obligation 12 exists. The entry is a bona
	// fide REGULAR FILE with one perfectly ordinary path; its bytes simply also have a name outside anything
	// this destruction was pointed at. The traversal in the other unit refuses exactly this (24STAGE-P4,
	// gates/zeroize-staging §7) — and ShredCorpusFile does not perform the traversal.
	t.Run("a_second_name_for_the_bytes_is_refused_by_the_destruction_itself", func(t *testing.T) {
		outside := ptkPlantOutside(t)
		staging := t.TempDir()
		entry := filepath.Join(staging, "corpus.db.staging")
		if err := os.Link(outside, entry); err != nil {
			t.Skipf("G-PT-k: this filesystem cannot create a hard link (%v) — the property is real; this host "+
				"cannot express it.", err)
		}

		// The fixture IS the finding, so it is asserted rather than assumed: two names, one regular file.
		var st syscall.Stat_t
		if err := syscall.Lstat(entry, &st); err != nil || st.Nlink != 2 {
			t.Fatalf("G-PT-k SETUP: %s has %d names (err %v); it must have exactly TWO, or this subtest does not "+
				"express the property.", entry, st.Nlink, err)
		}
		fi, lerr := os.Lstat(entry)
		if lerr != nil || !fi.Mode().IsRegular() {
			t.Fatalf("G-PT-k SETUP: %s is %v (err %v), not a regular file — the point of this subtest is that "+
				"the entry is ordinary in every other way.", entry, fi, lerr)
		}

		verdict := knowledge.ShredCorpusFile(entry)
		ptkAssertOperatorFileIntact(t, outside, "a HARD LINK at the artefact's own name (Nlink=2)", verdict)

		if verdict == nil {
			t.Errorf("G-PT-k FAILED: the destruction reported clean (nil) over a regular file whose bytes have a "+
				"SECOND NAME outside anything it was pointed at (%s, also named %s). O_NOFOLLOW does not see "+
				"this: there is no link to follow. The properties a bound rests on have to be decided about the "+
				"OBJECT THAT GETS WRITTEN — fstat the descriptor — which is also what closes the window between "+
				"a path being classified and the same path being opened.", entry, outside)
		}
		// ...and it is NOT unlinked either. gates/zeroize-staging §7 already recorded and forecloses the
		// alternative: removing the extra name without overwriting leaves bytes readable at a name the product
		// cannot tell apart from the mission's own corpus. Refusing means leaving it where it is and saying so.
		if _, serr := os.Lstat(entry); serr != nil {
			t.Errorf("G-PT-k FAILED: the entry the destruction could not establish as the mission's was REMOVED "+
				"anyway (%v). An artefact it may not overwrite is one it may not unlink: unlinking without "+
				"overwriting leaves the plaintext on the medium, and here it leaves it readable at the "+
				"operator's own name.", serr)
		}
	})

	// ---- ANTI-VACUITY, and it is the half that makes all of the above mean something ---------------------
	//
	// The ORDINARY case is the one the appliance lives on: an in-bound corpus with one name and its sidecars,
	// at the exact paths provision_ingest.go and sealed_open.go construct. It must still be destroyed, and the
	// call must still return nil. A destruction that refuses this is worse than the finding: it bricks every
	// ingest (provision_ingest.go:74 shreds a prior run's complete corpus at the start of each one) and leaves
	// the plaintext exactly where it was.
	t.Run("an_ordinary_in_bound_corpus_and_every_sidecar_are_still_destroyed_and_reported_clean", func(t *testing.T) {
		staging := t.TempDir()
		corpus := filepath.Join(staging, "corpus.db")
		paths := []string{corpus, corpus + "-wal", corpus + "-shm", corpus + "-journal"}
		for _, p := range paths {
			if err := os.WriteFile(p, []byte("sqlite pages\x00"+ptCostCanary+"\x00"+filepath.Base(p)), 0o600); err != nil {
				t.Fatal(err)
			}
		}

		if verdict := knowledge.ShredCorpusFile(corpus); verdict != nil {
			t.Fatalf("G-PT-k FAILED (anti-vacuity CONTROL): the destruction REFUSED an ordinary in-bound corpus "+
				"and its sidecars: %v.\n\nWhatever bounds the destruction, the artefacts the product itself "+
				"creates at the paths the product itself constructs must still be destroyed and reported clean. "+
				"A bound achieved by refusing the ordinary case is 24STAGE-P4's refusal used as an excuse: it "+
				"takes down provision_ingest.go, which shreds a prior run's COMPLETE ingested corpus at the "+
				"start of every ingest, and the plaintext stays where it was.", verdict)
		}
		for _, p := range paths {
			if _, serr := os.Lstat(p); serr == nil {
				t.Errorf("G-PT-k FAILED (anti-vacuity CONTROL): %s is still there after the shred.", p)
			}
		}
	})
}
