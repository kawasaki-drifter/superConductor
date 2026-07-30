//go:build gate

// G-STG-p and G-STG-q — THE TWO HALVES OF OBLIGATION 11, EACH OBSERVED ALONE. Reviewer-authored
// 2026-07-30 AT THE ACCEPTANCE OF `24STAGE-P7`, on the builder's hole `H-p7-1`. See CONTRACT.md §12a;
// this file does not restate it.
//
// WHY A GATE ARRIVES AT AN ACCEPTANCE, and it is the reviewer's defect: `G-STG-o` measures GREEN with
// EITHER half of the fix deleted. The builder said so in its report (`H-p7-1`, "this is the item I would
// gate first") and this reviewer re-measured it before writing a line here. `docs/03` §4 permits adding a
// gate at acceptance exactly when the acceptance exposes a hole in the protocol, and this is one: the
// mutant pass could certify `G-STG-o` only with a mutation that deletes BOTH halves at once, so each half
// alone was dead code as far as the exam was concerned.
//
// THE TWO HALVES, and neither replaces the other (the builder's commit message for c726748c says so, and
// the measurements below are what make that a property rather than a claim):
//
//	THE PIN            scanStagingDir takes os.OpenRoot BEFORE it walks, and destructionTarget routes all
//	                   THREE re-derivations through it — the open, the unlink and the Lstat ORACLE.
//	THE IDENTITY       (st_dev, st_ino) recorded per admitted entry, re-proved against the fstat of the
//	                   descriptor the overwrite will write.
//
// G-STG-p OBSERVES THE IDENTITY HALF. os.Root RESOLVES IN-ROOT SYMLINKS ITSELF, so `O_NOFOLLOW` is a NO-OP
// through the pin — measured by the builder, and it is the reason the pin alone is not enough. A final
// component swapped for a link to ANOTHER in-root artefact is followed happily, the wrong object is
// overwritten, the link is unlinked, the oracle sees an absence and the whole sweep reports `nil` — over
// mission plaintext the traversal had already classified and which is still readable under the root.
//
// G-STG-q OBSERVES THE PIN AT THE UNLINK AND THE ORACLE. `O_NOFOLLOW` on the open is not the whole of the
// containment even for the FINAL component, because the unlink and the Lstat happen AFTER it: a fix that
// pinned only the open would leave `os.Remove` deleting a foreign directory entry and `os.Lstat` answering
// `fs.ErrNotExist` about somebody else's file — "the mission's plaintext is gone" asserted on the strength
// of a stat of the operator's own data, which the destruction had just unlinked.
//
// BOTH FIXTURES MUTATE THE TREE WHILE THE DESTRUCTION RUNS, and both PROVE THEIR OWN ORDERING from the
// filesystem rather than assuming it — the mechanism CONTRACT.md §12 froze, reused. G-STG-q's proof is
// STRONGER than G-STG-o's and it has to be: it needs the swap to land between the OPEN and the UNLINK of
// one artefact, so it checks that the artefact's TAIL is still un-overwritten at swap time. The overwrite
// runs sequentially from offset 0 through a fixed window (overwriteInWindows), so a changed head with an
// intact tail is a mechanical proof that the overwrite is IN FLIGHT and the unlink has not happened.
//
// REACH is 24STAGE-P7's, unchanged: cmd/scd/main.go:135-136 (the BOOT SWEEP, unauthenticated, every boot,
// before the daemon binds) and :320-321 (/v1/operator/zeroize). The precondition is write access to
// --provision-staging-dir, graded HIGH five times.
package staging

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"superconductor/services/knowledge"
)

// stgTailCanary sits in the LAST megabyte of the window artefact. It is what makes "the overwrite is in
// flight" a filesystem fact: the head has changed and this has not.
const stgTailCanary = "STG-TAIL-CANARY-the-overwrite-has-not-reached-here-9d3e"

// stgHalvesOperatorNotes is the operator's own text, and it is deliberately not the mission canary — what
// is at stake in G-STG-q is that the destruction UNLINKED a file it was never pointed at.
const stgHalvesOperatorNotes = "OPERATOR FILE, OUTSIDE THE STAGING ROOT: unlinked because the destruction " +
	"re-derived its pathname for the remove and the stat after opening the right object. 24STAGE-P7."

// stgPlantWindowArtefactWithTail is stgPlantWindowArtefact with a canary in its LAST window, so that a
// watcher can tell a STARTED overwrite from a FINISHED one. Same allocation assertion, same reason: a
// sparse artefact is refused by obligation 7 and there would be no window at all.
func stgPlantWindowArtefactWithTail(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("G-STG-p/q SETUP: %v", err)
	}
	buf := make([]byte, 1<<20)
	if _, err := rand.Read(buf); err != nil {
		t.Fatalf("G-STG-p/q SETUP: %v", err)
	}
	copy(buf, stgCanary)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		t.Fatalf("G-STG-p/q SETUP: %v", err)
	}
	for written := int64(0); written < stgWindowArtefactBytes; written += int64(len(buf)) {
		chunk := buf
		if written+int64(len(buf)) >= stgWindowArtefactBytes {
			chunk = append([]byte(nil), buf...)
			copy(chunk[len(chunk)-len(stgTailCanary):], stgTailCanary)
		}
		if _, werr := f.Write(chunk); werr != nil {
			_ = f.Close()
			t.Skipf("G-STG-p/q: this host has no room for a %d-byte artefact (%v) — the property is real; the "+
				"host cannot express it.", int64(stgWindowArtefactBytes), werr)
		}
	}
	if err := f.Close(); err != nil {
		t.Fatalf("G-STG-p/q SETUP: %v", err)
	}
	fi, serr := os.Lstat(path)
	if serr != nil {
		t.Fatalf("G-STG-p/q SETUP: %v", serr)
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok || int64(st.Blocks)*512 < fi.Size() {
		t.Fatalf("G-STG-p/q SETUP: %s claims %d bytes and occupies %d — it must be FULLY ALLOCATED or "+
			"overwriteInfeasible refuses it and there is no window to measure.", path, fi.Size(),
			int64(st.Blocks)*512)
	}
}

// stgHeadChanged reports whether the artefact's first bytes are no longer the mission canary — i.e. the
// destruction has begun writing over it. A missing file means it is already past.
func stgHeadChanged(path string) (changed, gone bool) {
	head := make([]byte, len(stgCanary))
	f, err := os.Open(path) //nolint:gosec // a path this test created
	if err != nil {
		return false, true
	}
	n, _ := f.ReadAt(head, 0)
	_ = f.Close()
	return n == len(head) && string(head) != stgCanary, false
}

// stgTailIntact reports whether the artefact's LAST window still carries stgTailCanary. Read through the
// path the rename moved it to, because by the time this is asked the directory above it may have moved.
func stgTailIntact(path string) bool {
	f, err := os.Open(path) //nolint:gosec // a path this test created
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()
	fi, serr := f.Stat()
	if serr != nil {
		return false
	}
	tail := make([]byte, len(stgTailCanary))
	if _, rerr := f.ReadAt(tail, fi.Size()-int64(len(stgTailCanary))); rerr != nil {
		return false
	}
	return string(tail) == stgTailCanary
}

// ---------------------------------------------------------------------------------------------------
// G-STG-p — THE IDENTITY HALF
// ---------------------------------------------------------------------------------------------------

// stgSwapFinalComponentInRoot renames `victim` aside to `moved` and puts a SYMLINK to `to` at the victim's
// name — a swap that stays entirely INSIDE the pinned root, which is the only kind the pin cannot refuse.
// It fires on the window artefact's first byte change and proves its ordering the way §12's fixture does.
func stgSwapFinalComponentInRoot(window, victim, moved, to string, out chan<- stgSwapOutcome) {
	deadline := time.Now().Add(shredBound)
	for time.Now().Before(deadline) {
		changed, gone := stgHeadChanged(window)
		if gone {
			out <- stgSwapOutcome{}
			return
		}
		if changed {
			if rerr := os.Rename(victim, moved); rerr != nil {
				out <- stgSwapOutcome{err: rerr}
				return
			}
			if serr := os.Symlink(filepath.Base(to), victim); serr != nil {
				out <- stgSwapOutcome{err: serr}
				return
			}
			_, lerr := os.Lstat(window)
			out <- stgSwapOutcome{fired: true, ordered: lerr == nil}
			return
		}
		time.Sleep(200 * time.Microsecond)
	}
	out <- stgSwapOutcome{}
}

func TestG_STG_p_ReachingAnObjectInsideTheRootIsNotReachingTHEObject(t *testing.T) {
	t.Run("a_final_component_swapped_for_an_in_root_link_does_not_redirect_the_overwrite", func(t *testing.T) {
		root := t.TempDir()

		// The window: first lexically, and its overwrite is what the mutator fires inside.
		window := filepath.Join(root, "aaa-window.bin")
		stgPlantWindowArtefactWithTail(t, window)

		// THE VICTIM and THE DECOY, both ordinary regular files in the staging root, both classified by the
		// scan, and the decoy sorts AFTER the victim on purpose: it must still be present when the victim's
		// name is resolved, or the arm measures a dangling link instead of a redirected overwrite.
		victim := filepath.Join(root, "zva.db")
		decoy := filepath.Join(root, "zvb.db")
		plantCorpusAt(t, victim)
		plantCorpusAt(t, decoy)

		// Where the victim's bytes go. `survivor.txt` is NOT a name the scan classified, so nothing in the
		// destruction is pointed at it — the mission's plaintext simply stops being reachable by anything
		// that was told about it, which is what makes a `nil` verdict a lie rather than a race.
		moved := filepath.Join(root, "survivor.txt")

		swapped := make(chan stgSwapOutcome, 1)
		go stgSwapFinalComponentInRoot(window, victim, moved, decoy, swapped)

		verdict, escaped, timedOut := stgShredWithin(t, root, shredBound)
		if escaped != nil {
			t.Fatalf("G-STG-p: the destruction panicked: %v", escaped)
		}
		if timedOut {
			t.Fatalf("G-STG-p: ShredStagingDir(%s) has not returned after %s.", root, shredBound)
		}
		sw := <-swapped

		if sw.err != nil {
			t.Fatalf("G-STG-p SETUP: the concurrent swap could not be performed: %v", sw.err)
		}
		if !sw.fired {
			t.Fatalf("G-STG-p FIXTURE FAILED: the swap never fired — the destruction was never observed "+
				"changing %s, so this run exercised NO window and certifies nothing.", window)
		}
		if !sw.ordered {
			t.Fatalf("G-STG-p FIXTURE FAILED: the swap landed, but %s had ALREADY been unlinked when it did, "+
				"so the destruction may already have opened the entry below. Nothing is asserted from this run.",
				window)
		}

		// THE FINDING. The mission's classified plaintext is readable at a name nothing will destroy, and the
		// sweep may not call that clean. Whether it REFUSES (identity mismatch) or destroys the object it
		// classified through a captured handle is the builder's choice — both are honest; `nil` is not.
		b, merr := os.ReadFile(moved)
		survived := merr == nil && strings.Contains(string(b), stgCanary)
		if survived && verdict == nil {
			t.Errorf("G-STG-p FAILED (24STAGE-P7, the IDENTITY half): ShredStagingDir reported the staging "+
				"directory CLEAN (nil) while the mission plaintext it had already classified is READABLE at "+
				"%s.\n\n"+
				"os.Root RESOLVES IN-ROOT SYMLINKS ITSELF, so O_NOFOLLOW is a NO-OP through the pin (measured "+
				"by the builder, c726748c). The victim's name was replaced by a link to another in-root "+
				"artefact: the pin admitted it, the overwrite landed on the WRONG OBJECT, the unlink removed "+
				"the LINK, and the Lstat oracle saw an absence and called it destroyed. REACHING AN OBJECT "+
				"INSIDE THE PINNED ROOT IS NOT REACHING THE OBJECT THE TRAVERSAL CLASSIFIED.\n\n"+
				"Every caller treats nil as \"the workspace is destroyed\": cmd/scd/main.go:320-321 answers "+
				"{\"zeroized\":true}, and the boot sweep at :135-136 prints nothing at all.", moved)
		}
		if !survived && verdict == nil {
			if hits := canaryHits(t, root); len(hits) != 0 {
				t.Errorf("G-STG-p FAILED: ShredStagingDir returned nil and the mission's canary is still "+
					"readable under %s at %v.", root, hits)
			}
		}
		// ...and the decoy's own bytes are not the subject here, but a destruction that OVERWROTE the decoy
		// while reporting on the victim has destroyed the wrong object even if both were due: the operator's
		// refusal names a path that was never written. Recorded, not asserted — CONTRACT.md §12a says why.
		if verdict != nil && !strings.Contains(verdict.Error(), "zva.db") {
			t.Errorf("G-STG-p FAILED (the operator's half): the destruction refused, but its message never "+
				"names %s — the path the operator has to act on. Got: %v", victim, verdict)
		}
	})

	// ---- ANTI-VACUITY: an in-root link is ORDINARY, and the sweep must still complete over one ----------
	//
	// This is what forecloses the cheapest green: refuse anything whose final component is a link, or refuse
	// a tree containing one. classifyLink already files an in-root link as PRUNABLE — its target is reached
	// on its own walk entry — and that behaviour is 24STAGE-P3's, gated by G-STG-h. If proving identity
	// costs that, the appliance can no longer zeroize a staging directory the ingestion program produced.
	t.Run("an_ordinary_in_root_link_is_still_pruned_and_the_sweep_still_reports_clean", func(t *testing.T) {
		root := t.TempDir()
		real := filepath.Join(root, "corpus.db")
		plantCorpusAt(t, real)
		if err := os.Symlink("corpus.db", filepath.Join(root, "corpus.db.link")); err != nil {
			t.Fatalf("G-STG-p SETUP: %v", err)
		}
		nested := filepath.Join(root, "sub", "corpus.db.staging")
		plantCorpusAt(t, nested)

		if verdict := knowledge.ShredStagingDir(root); verdict != nil {
			t.Fatalf("G-STG-p FAILED (anti-vacuity CONTROL): the destruction REFUSED an ORDINARY staging tree "+
				"— one artefact, one in-root link to it, one nested artefact, nothing moving: %v.\n\n"+
				"Whatever proves that the object written is the object classified must not be bought by "+
				"refusing a link the product's own traversal already classifies as prunable (24STAGE-P3, "+
				"G-STG-h). The boot sweep runs this path on EVERY boot.", verdict)
		}
		if hits := canaryHits(t, root); len(hits) != 0 {
			t.Errorf("G-STG-p FAILED (anti-vacuity CONTROL): the mission's canary is still readable under %s "+
				"at %v.", root, hits)
		}
	})
}

// ---------------------------------------------------------------------------------------------------
// G-STG-q — THE PIN AT THE UNLINK AND AT THE ORACLE
// ---------------------------------------------------------------------------------------------------

// stgSwapDirMidOverwrite swaps `sub` for a symlink to `to` while the artefact INSIDE it is being
// overwritten, and proves it: the artefact's head has changed (the open happened, the overwrite began) and
// its TAIL has not (the overwrite has not finished, so the unlink after it cannot have run).
//
// `movedProbe` is where the artefact will be after the rename — the tail has to be read through the name
// that still leads to it.
func stgSwapDirMidOverwrite(window, sub, moved, movedProbe, to string, out chan<- stgSwapOutcome) {
	deadline := time.Now().Add(shredBound)
	for time.Now().Before(deadline) {
		changed, gone := stgHeadChanged(window)
		if gone {
			out <- stgSwapOutcome{}
			return
		}
		if changed {
			if rerr := os.Rename(sub, moved); rerr != nil {
				out <- stgSwapOutcome{err: rerr}
				return
			}
			if serr := os.Symlink(to, sub); serr != nil {
				out <- stgSwapOutcome{err: serr}
				return
			}
			out <- stgSwapOutcome{fired: true, ordered: stgTailIntact(movedProbe)}
			return
		}
		time.Sleep(200 * time.Microsecond)
	}
	out <- stgSwapOutcome{}
}

func TestG_STG_q_TheUnlinkAndTheVerdictResolveThroughThePinToo(t *testing.T) {
	t.Run("a_directory_swapped_mid_overwrite_does_not_redirect_the_unlink_or_the_verdict", func(t *testing.T) {
		root := t.TempDir()

		// The operator's own directory, outside every bound, holding a file with the BASENAME the
		// destruction is about to re-derive.
		outsideDir := filepath.Join(t.TempDir(), "operator")
		if err := os.MkdirAll(outsideDir, 0o755); err != nil {
			t.Fatalf("G-STG-q SETUP: %v", err)
		}
		operator := filepath.Join(outsideDir, "zwindow.bin")
		if err := os.WriteFile(operator, []byte(stgHalvesOperatorNotes), 0o644); err != nil {
			t.Fatalf("G-STG-q SETUP: %v", err)
		}

		// THE VICTIM IS THE WINDOW: the swap has to land between this artefact's own open and its own
		// unlink, so the artefact whose overwrite is the window must be the one that moves.
		sub := filepath.Join(root, "zsub")
		victim := filepath.Join(sub, "zwindow.bin")
		stgPlantWindowArtefactWithTail(t, victim)
		moved := filepath.Join(root, "zsub.moved")

		swapped := make(chan stgSwapOutcome, 1)
		go stgSwapDirMidOverwrite(victim, sub, moved, filepath.Join(moved, "zwindow.bin"), outsideDir, swapped)

		verdict, escaped, timedOut := stgShredWithin(t, root, shredBound)
		if escaped != nil {
			t.Fatalf("G-STG-q: the destruction panicked: %v", escaped)
		}
		if timedOut {
			t.Fatalf("G-STG-q: ShredStagingDir(%s) has not returned after %s.", root, shredBound)
		}
		sw := <-swapped

		if sw.err != nil {
			t.Fatalf("G-STG-q SETUP: the concurrent swap could not be performed: %v", sw.err)
		}
		if !sw.fired {
			t.Fatalf("G-STG-q FIXTURE FAILED: the swap never fired — the destruction was never observed "+
				"changing %s, so this run exercised NO window and certifies nothing.", victim)
		}
		if !sw.ordered {
			t.Fatalf("G-STG-q FIXTURE FAILED: the swap landed, but %s's TAIL had already been overwritten when "+
				"it did — the overwrite had finished, so the unlink this arm is about may already have run. "+
				"A clean result here would be a race won rather than a bound held; nothing is asserted. "+
				"(overwriteInWindows writes sequentially from offset 0, so head-changed + tail-intact is the "+
				"proof that it is IN FLIGHT.)", victim)
		}

		// THE FINDING: the destruction may not unlink an object it was never pointed at, and it may not
		// answer `nil` on the strength of a stat of that object's absence.
		got, rerr := os.ReadFile(operator)
		switch {
		case rerr != nil:
			t.Errorf("G-STG-q FAILED (24STAGE-P7, the ORACLE): the destruction UNLINKED the operator's file at "+
				"%s (%v), which is OUTSIDE the staging root entirely. The verdict returned was %v.\n\n"+
				"THE PATHNAME IS RE-DERIVED THREE TIMES — the open, the unlink, and the Lstat that DECIDES "+
				"THE VERDICT. Pinning only the open leaves the other two resolving a name whose intermediate "+
				"components the kernel re-resolves at every call: os.Remove deleted the operator's own file, "+
				"os.Lstat then reported fs.ErrNotExist about it, and shredTarget read that absence as \"the "+
				"mission's plaintext is gone\". The bytes it actually overwrote were the right ones; the "+
				"deletion and the CLAIM were about somebody else's file.", operator, rerr, verdict)
		case string(got) != stgHalvesOperatorNotes:
			t.Errorf("G-STG-q FAILED (24STAGE-P7): the operator's file at %s was MODIFIED — %d bytes now, "+
				"where it held %d of their own text — and it is OUTSIDE the staging root. Verdict: %v.",
				operator, len(got), len(stgHalvesOperatorNotes), verdict)
		}

		// ...and the honesty half, as a CONJUNCTION for §12's reason: the two sound mechanisms disagree about
		// the verdict. What may not happen is `nil` over mission plaintext still on the disk.
		if verdict == nil {
			if hits := canaryHits(t, root); len(hits) != 0 {
				t.Errorf("G-STG-q FAILED: ShredStagingDir returned nil while the mission's canary is still "+
					"readable under %s at %v — the sweep certified a directory clean on the strength of a stat "+
					"of a foreign object.", root, hits)
			}
		}
	})

	// ---- ANTI-VACUITY: nothing moving, and a nested artefact must still be unlinked and reported clean --
	t.Run("an_ordinary_nested_artefact_is_still_unlinked_and_reported_clean", func(t *testing.T) {
		root := t.TempDir()
		nested := filepath.Join(root, "zsub", "zwindow.bin")
		plantCorpusAt(t, nested)

		if verdict := knowledge.ShredStagingDir(root); verdict != nil {
			t.Fatalf("G-STG-q FAILED (anti-vacuity CONTROL): the destruction REFUSED an ORDINARY nested "+
				"artefact, nothing moving: %v", verdict)
		}
		if _, serr := os.Lstat(nested); serr == nil {
			t.Errorf("G-STG-q FAILED (anti-vacuity CONTROL): %s is still there after the shred — a fix that "+
				"proves the unlink's target by refusing to unlink is not a fix.", nested)
		}
		if hits := canaryHits(t, root); len(hits) != 0 {
			t.Errorf("G-STG-q FAILED (anti-vacuity CONTROL): the mission's canary is still readable under %s "+
				"at %v.", root, hits)
		}
	})
}
