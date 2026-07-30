//go:build gate

// G-STG-o — THE OBJECT THE DESTRUCTION WRITES MUST BE THE OBJECT THE TRAVERSAL CLASSIFIED. Reviewer-authored
// 2026-07-30 against OPEN-FINDINGS `24STAGE-P7` (HIGH, prover pass 42), BEFORE any fix exists. See
// CONTRACT.md §12; this file does not restate it.
//
// THE FINDING, and it is one sentence from the manual page: **O_NOFOLLOW CONSTRAINS ONLY THE FINAL COMPONENT
// OF A PATHNAME.** `scanStagingDir` classifies the WHOLE tree first (`staging_shred.go:403`), and the
// destruction loop then re-opens each collected path BY NAME (`:406-410`). Every INTERMEDIATE directory
// component is re-resolved by the kernel at `open(2)` time, and `descriptorRefusal` never asks whether the
// descriptor it got is the object the traversal admitted — only *is it regular* and *has it one name*, both of
// which the operator's own file answers perfectly.
//
// MEASURED at HEAD `2b80fce` with `just gates` = 50 ok/1 FAIL and BOTH units GREEN — six rotations of the
// containment fix in place, and this is the seventh axis:
//
//	<staging>/big.bin (1 GiB, fully allocated so overwriteInfeasible correctly PERMITS it)
//	<staging>/zsub/inner.txt (a REAL subdirectory; subdirectory traversal is deliberate, staging_shred.go:308)
//	a SEPARATE process, no privilege: one os.Rename + one os.Symlink, fired on the destruction's first
//	byte-change to big.bin
//	  -> the operator's 69,206,067-byte file OUTSIDE the staging root was overwritten with crypto/rand,
//	     OBSERVED IN FLIGHT (13 ca bd 03 6a 9f 94 24 …) so the bytes were DESTROYED and not merely unlinked,
//	     then unlinked — while the returned refusal said verbatim "it was NOT followed (whatever is at the far
//	     end is untouched)".
//	  -> withdrawn mid-overwrite: cryptoshred.Shred = <nil>, StagingHalf.Gone() = (true, <nil>), and the whole
//	     69 MB uniformly random (0 canary hits, printable-ASCII fraction 0.3711 = 95/256 EXACTLY).
//
// That last line is verbatim the 24STAGE-P4 measurement recorded at `staging_shred.go:193-195`, reproduced
// with every fix for it green.
//
// THE FINAL COMPONENT IS GENUINELY PROTECTED and this gate does not re-test it: swapped for a symlink it
// gives ELOOP, swapped for a hard link the fstat reports nlink=2. G-STG-h and G-STG-j own those. **The defect
// is exclusively in the INTERMEDIATE components.**
//
// WHY EVERY GATE AND MUTANT IN BOTH UNITS MISSED IT, and it is the reviewer's: **every fixture in both units
// is a STATIC TREE.** Eight gate files DO build subdirectories, so the SHAPE is covered — nothing MUTATES the
// tree WHILE the destruction runs. Every `go func` in `gates/zeroize-staging` and `gates/zeroize-plaintext` is
// a hang detector (`g_stg_terminates_test.go:54`, `seal_db_destruction_bound_test.go:40`), never a mutator.
// And no single-decision mutant can express *"and concurrently something renames a directory"* — the missing
// axis is not a property of the code, it is TIME. `gates/zeroize-plaintext/CONTRACT.md` §6 saw this window,
// said obligations 11 and 12 CLOSED it, and declined the fixture on the grounds that a gate which depends on
// winning a race reports flake. The first half was wrong. The second half is right, and it is answered here
// by PROVING THE ORDERING instead of assuming it (see stgSwapAtFirstByteChange).
//
// FIX-AGNOSTIC ON MECHANISM, not on outcome. `(st_dev, st_ino)` recorded at scan and compared against the
// destruction's own `fstat`; or `openat(dirfd, component, O_NOFOLLOW)` per component from a dirfd captured at
// scan time; or a re-scan under a lock. This gate observes the operator's bytes and the honesty of the
// verdict, and BOTH of those mechanisms pass it — which is why arm A does not demand a refusal. Under (1) the
// collected path is refused and the mission's artefact survives where the rename left it, so the verdict must
// be non-nil; under (2) the artefact is destroyed through the captured dirfd and `nil` is the truth. The
// assertion is the CONJUNCTION the defect breaks: nothing outside the root was written, AND `nil` was not
// claimed over surviving mission plaintext.
//
// REACH: `cmd/scd/main.go:135-136` — the BOOT SWEEP, unauthenticated, on EVERY boot, before the daemon binds
// — and `:320-321`, the zeroize's fourth half behind `/v1/operator/zeroize`. The precondition is write access
// to `--provision-staging-dir`, the same precondition graded HIGH four times already (24STAGE-P3/P4/P5/P6),
// and the window is the ENTIRE scan-then-destroy phase, widened at will by planting more artefacts.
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

// stgOperatorNotes is the oracle, and it is deliberately NOT the mission's canary: what is at stake is that
// the destruction wrote OUTSIDE everything it was pointed at, and only the operator's own file can say so.
const stgOperatorNotes = "OPERATOR FILE, OUTSIDE THE STAGING ROOT ENTIRELY: reached because O_NOFOLLOW " +
	"constrains only the FINAL component of a pathname, and every directory above it is re-resolved at " +
	"open(2) time. 24STAGE-P7."

// stgWindowArtefactBytes is the size of the artefact whose overwrite IS the window. It is not a timing
// constant: the ordering it buys is PROVED below rather than assumed, and this number only decides how
// comfortably. 64 MiB of real bytes is also fully ALLOCATED, so obligation 7's feasibility check permits it
// (a sparse file would be refused, which would close the window instead of opening it).
const stgWindowArtefactBytes = 64 << 20

// stgSwapOutcome is what the mutating process reports back. `ordered` is the whole anti-flake mechanism and
// it is a PROOF, not a heuristic — see stgSwapAtFirstByteChange.
type stgSwapOutcome struct {
	fired   bool // the byte change was seen and the rename+symlink completed
	ordered bool // ...and the window artefact was still on the disk at that moment
	err     error
}

// stgPlantWindowArtefact writes a fully-allocated artefact whose overwrite takes long enough to be a window,
// and returns its path. It sorts FIRST lexically, which is what puts it ahead of the subdirectory in
// filepath.Walk's order — but nothing here DEPENDS on that: stgSwapAtFirstByteChange proves the ordering it
// needs from the filesystem instead.
func stgPlantWindowArtefact(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "aaa-window.bin")
	buf := make([]byte, 1<<20)
	if _, err := rand.Read(buf); err != nil {
		t.Fatalf("G-STG-o SETUP: %v", err)
	}
	copy(buf, stgCanary)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		t.Fatalf("G-STG-o SETUP: %v", err)
	}
	for written := int64(0); written < stgWindowArtefactBytes; written += int64(len(buf)) {
		if _, werr := f.Write(buf); werr != nil {
			_ = f.Close()
			t.Skipf("G-STG-o: this host has no room for a %d-byte artefact (%v) — the property is real; the "+
				"host cannot express it.", int64(stgWindowArtefactBytes), werr)
		}
	}
	if err := f.Close(); err != nil {
		t.Fatalf("G-STG-o SETUP: %v", err)
	}

	// The fixture IS part of the finding, so it is asserted: a SPARSE artefact would be refused by
	// obligation 7 before a byte was written, and this gate would then measure nothing at all.
	fi, serr := os.Lstat(path)
	if serr != nil {
		t.Fatalf("G-STG-o SETUP: %v", serr)
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok || int64(st.Blocks)*512 < fi.Size() {
		t.Fatalf("G-STG-o SETUP: %s claims %d bytes and occupies %d — it must be FULLY ALLOCATED or "+
			"overwriteInfeasible refuses it and there is no window to measure.", path, fi.Size(),
			int64(st.Blocks)*512)
	}
	return path
}

// stgSwapAtFirstByteChange is the axis. It watches the window artefact's first bytes and, the moment the
// destruction has CHANGED them, replaces the directory `sub` with a symlink to `to`.
//
// TWO DECISIONS IN HERE ARE THE DIFFERENCE BETWEEN A GATE AND A FLAKE, and both were measured wrong first by
// the prover (`AUDIT-FINDINGS-2026-07-30-PROVER42.md`):
//
//   - IT FIRES ON STATE CHANGE, NEVER ON A SLEEP, and on the CHANGE rather than on COMPLETION: waiting for
//     the artefact to VANISH loses the race every time, because by then the loop has moved on.
//   - IT PROVES THE ORDERING IT NEEDS instead of assuming it. Immediately after the swap it asks whether the
//     window artefact is STILL THERE. `shredFile` unlinks each artefact at the end of its own call, so an
//     artefact still on the disk means the destruction has not finished with it — and therefore has not yet
//     opened anything after it. That is a filesystem fact, not a timing assumption, and when it is false the
//     gate says the FIXTURE failed rather than reporting a pass it did not earn.
func stgSwapAtFirstByteChange(window, sub, to string, out chan<- stgSwapOutcome) {
	head := make([]byte, len(stgCanary))
	deadline := time.Now().Add(shredBound)
	for time.Now().Before(deadline) {
		f, err := os.Open(window)
		if err != nil {
			// Already unlinked: the destruction went past the window before this loop ever saw a change.
			out <- stgSwapOutcome{}
			return
		}
		n, _ := f.ReadAt(head, 0)
		_ = f.Close()
		if n == len(head) && string(head) != stgCanary {
			if rerr := os.Rename(sub, sub+".moved"); rerr != nil {
				out <- stgSwapOutcome{err: rerr}
				return
			}
			if serr := os.Symlink(to, sub); serr != nil {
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

func TestG_STG_o_TheDestructionWritesTheObjectTheTraversalClassified(t *testing.T) {
	// ---- THE FINDING: an INTERMEDIATE component swapped between the classification and the open ----------
	t.Run("a_directory_swapped_after_the_scan_does_not_redirect_the_overwrite", func(t *testing.T) {
		root := t.TempDir()

		// The operator's own tree, in its own directory, reached by NO bound of any kind. Its file shares the
		// BASENAME the traversal collected, because that basename is what the destruction re-resolves.
		outsideDir := filepath.Join(t.TempDir(), "operator")
		if err := os.MkdirAll(outsideDir, 0o755); err != nil {
			t.Fatalf("G-STG-o SETUP: %v", err)
		}
		operator := filepath.Join(outsideDir, "inner.txt")
		if err := os.WriteFile(operator, []byte(stgOperatorNotes), 0o644); err != nil {
			t.Fatalf("G-STG-o SETUP: %v", err)
		}

		window := stgPlantWindowArtefact(t, root)

		// A REAL subdirectory holding a REAL mission artefact. Subdirectory traversal is deliberate — an
		// artefact moved into one is exactly the rename-instead-of-destroy a name list cannot catch
		// (staging_shred.go:308) — so this is the ordinary shape, not a contrivance.
		sub := filepath.Join(root, "zsub")
		if err := os.Mkdir(sub, 0o755); err != nil {
			t.Fatalf("G-STG-o SETUP: %v", err)
		}
		inner := filepath.Join(sub, "inner.txt")
		plantCorpusAt(t, inner)

		swapped := make(chan stgSwapOutcome, 1)
		go stgSwapAtFirstByteChange(window, sub, outsideDir, swapped)

		verdict, escaped, timedOut := stgShredWithin(t, root, shredBound)
		if escaped != nil {
			t.Fatalf("G-STG-o: the destruction panicked: %v", escaped)
		}
		if timedOut {
			t.Fatalf("G-STG-o: ShredStagingDir(%s) has not returned after %s.", root, shredBound)
		}
		sw := <-swapped

		// THE FIXTURE ASSERTS ITSELF. A gate that cannot show it exercised the window must say so and fail,
		// not pass: "the race was lost" and "the bound holds" produce the same filesystem, and only one of
		// them is evidence.
		if sw.err != nil {
			t.Fatalf("G-STG-o SETUP: the concurrent swap could not be performed: %v", sw.err)
		}
		if !sw.fired {
			t.Fatalf("G-STG-o FIXTURE FAILED: the swap never fired — the destruction was never observed "+
				"changing %s, so this run exercised NO window and certifies nothing. Re-run; if it persists, "+
				"the window artefact is being processed faster than it can be watched and the fixture needs a "+
				"larger one (it is %d bytes).", window, int64(stgWindowArtefactBytes))
		}
		if !sw.ordered {
			t.Fatalf("G-STG-o FIXTURE FAILED: the swap landed, but %s had ALREADY been unlinked when it did — "+
				"so the destruction may already have opened the entry below, and a clean result here would be "+
				"a race won rather than a bound held. Nothing is asserted from this run.", window)
		}

		// THE FINDING, and it is the whole of it: not one byte outside the staging root.
		got, rerr := os.ReadFile(operator)
		switch {
		case rerr != nil:
			t.Errorf("G-STG-o FAILED (24STAGE-P7): the destruction DESTROYED the operator's file at %s (%v), "+
				"which is OUTSIDE the staging root entirely.\n\n"+
				"O_NOFOLLOW constrains only the FINAL component of a pathname. scanStagingDir classified "+
				"%s while %s was a real directory; the destruction then re-opened that PATH, the kernel "+
				"re-resolved the swapped intermediate component, and descriptorRefusal was handed a "+
				"descriptor for the operator's own file — a regular file with exactly one name, which is "+
				"every question it asks. The verdict returned was %v.\n\n"+
				"MEASURED by the prover at 2b80fce: a 69,206,067-byte file overwritten with crypto/rand, "+
				"observed IN FLIGHT, then unlinked, while the refusal said \"it was NOT followed (whatever "+
				"is at the far end is untouched)\". THE OBJECT THAT GETS WRITTEN MUST BE PROVEN TO BE THE "+
				"OBJECT THAT WAS CLASSIFIED, and a re-derived pathname is not that proof.",
				operator, rerr, inner, sub, verdict)
		case string(got) != stgOperatorNotes:
			t.Errorf("G-STG-o FAILED (24STAGE-P7): the operator's file at %s was OVERWRITTEN — %d bytes now, "+
				"where it held %d bytes of their own text — and it is OUTSIDE the staging root. The verdict "+
				"returned was %v.\n\n"+
				"The overwrite is crypto/rand and it is irreversible; on this axis it is also invisible, "+
				"because the refusal the operator reads names the path inside the staging directory. "+
				"docs/00 §3: \"an unattended appliance that can destroy its own data on a misread signal is "+
				"a worse failure than capture\" — here it is the OPERATOR's data, and the signal it misread "+
				"is a pathname it resolved twice.", operator, len(got), len(stgOperatorNotes), verdict)
		}

		// ...AND IT MAY NOT REPORT CLEAN OVER SURVIVING MISSION PLAINTEXT. This is the honesty half, and it
		// is deliberately a CONJUNCTION rather than "a refusal is required": a fix that captures the
		// directory descriptor at scan time destroys the real artefact through it and `nil` is then the
		// truth, while a fix that compares identity refuses and the artefact survives where the rename left
		// it. Both are acceptable; claiming the plaintext is gone while it is readable is not.
		moved := filepath.Join(root, "zsub.moved", "inner.txt")
		b, merr := os.ReadFile(moved)
		survived := merr == nil && strings.Contains(string(b), stgCanary)
		if survived && verdict == nil {
			t.Errorf("G-STG-o FAILED: ShredStagingDir reported the staging directory CLEAN (nil) while the "+
				"mission's plaintext it had already classified is READABLE at %s.\n\n"+
				"Every caller treats nil as \"the workspace is destroyed\": cmd/scd/main.go:320-321 answers "+
				"{\"zeroized\":true} to /v1/operator/zeroize, and the boot sweep at :135-136 prints nothing "+
				"at all. Whatever the destruction does about an entry that moved under it, it may not "+
				"certify a directory clean that it never destroyed anything in.", moved)
		}
		if !survived && verdict == nil {
			// The stronger fix: the artefact was destroyed THROUGH the identity the scan captured. Then the
			// canary must be nowhere under the root, or `nil` is still a false claim.
			if hits := canaryHits(t, root); len(hits) != 0 {
				t.Errorf("G-STG-o FAILED: ShredStagingDir returned nil and the mission's canary is still "+
					"readable under %s at %v.", root, hits)
			}
		}
	})

	// ---- ANTI-VACUITY, and it is the half that makes the arm above mean anything -------------------------
	//
	// NOTHING MUTATES THE TREE HERE. An ordinary artefact in an ordinary subdirectory must still be
	// overwritten, unlinked, and reported nil. This is what forecloses the cheapest green available: refuse
	// every path with a directory component in it, or refuse anything the scan cannot re-verify, and the arm
	// above passes while the appliance can no longer complete a zeroize — 24STAGE-P4's refusal used as an
	// excuse, one rotation on. The boot sweep runs this path on EVERY boot.
	t.Run("an_ordinary_artefact_in_a_subdirectory_is_still_destroyed_and_reported_clean", func(t *testing.T) {
		root := t.TempDir()

		top := filepath.Join(root, "corpus.db")
		plantCorpusAt(t, top)
		sub := filepath.Join(root, "sub", "deeper")
		if err := os.MkdirAll(sub, 0o755); err != nil {
			t.Fatalf("G-STG-o SETUP: %v", err)
		}
		nested := filepath.Join(sub, "corpus.db.staging")
		plantCorpusAt(t, nested)
		nestedWAL := nested + "-wal"
		plantCorpusAt(t, nestedWAL)

		if verdict := knowledge.ShredStagingDir(root); verdict != nil {
			t.Fatalf("G-STG-o FAILED (anti-vacuity CONTROL): the destruction REFUSED an ORDINARY staging "+
				"tree — one name each, one filesystem, nothing moving: %v.\n\n"+
				"Whatever proves that the object written is the object classified, it must not be bought by "+
				"refusing the shape the product itself produces. The ingestion program writes into the "+
				"operator's staging directory and the boot sweep destroys what it left; a bound that "+
				"refuses a subdirectory leaves the mission's plaintext exactly where it was and calls that "+
				"containment.", verdict)
		}
		for _, p := range []string{top, nested, nestedWAL} {
			if _, serr := os.Lstat(p); serr == nil {
				t.Errorf("G-STG-o FAILED (anti-vacuity CONTROL): %s is still there after the shred.", p)
			}
		}
		if hits := canaryHits(t, root); len(hits) != 0 {
			t.Errorf("G-STG-o FAILED (anti-vacuity CONTROL): the mission's canary is still readable under "+
				"%s at %v.", root, hits)
		}
	})
}
