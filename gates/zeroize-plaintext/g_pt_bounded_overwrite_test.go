//go:build gate

// G-PT-j — THE OVERWRITE IS BOUNDED BY A BUFFER, NOT BY THE ARTEFACT. Reviewer-authored 2026-07-30 against
// OPEN-FINDINGS 24STAGE-P5 (HIGH, prover pass 40), BEFORE any fix exists. See CONTRACT.md §5; this file does
// not restate it.
//
// THE FINDING: `shredFile` (seal_db.go:59) allocates `make([]byte, fi.Size())` — the artefact's APPARENT size —
// and fills it from crypto/rand before writing it back. MEASURED, peak RSS tracking apparent size exactly over
// SPARSE artefacts that occupy 0 bytes on disk:
//
//	  64 MB -> 74.6 MB      256 MB -> 266.7 MB      1 GB -> 1035.8 MB      8 GB -> 8212.6 MB
//
// all returning `<nil>`. Re-measured while authoring this gate, at HEAD, through the exported
// `knowledge.ShredCorpusFile`: a 512 MiB sparse file occupying 4096 bytes on disk cost 536,805,248 bytes of
// allocation more than a 64 KiB one, and returned nil in 238 ms.
//
// WHY NO EXISTING GATE IN THIS UNIT CAN SEE IT, and it is the reviewer's blind spot named precisely: the
// contract specifies the EFFECT and never the COST, and *"is it gone"* is SCALE-INVARIANT. Every fixture
// artefact in G-PT-a … G-PT-i is a ~30-40 byte literal, so no fixture in the unit can distinguish a bounded
// destruction from an unbounded one, and no correctness mutant can perturb a cost — the eleven certified
// mutants of the neighbouring 24STAGE-P4 row all perturb classification, which is where the code is.
//
// AND THE PRECONDITION IS THE REAL LESSON (row §3): the size-proportional buffer was SOUND when its only input
// was `work.db` on a RAM scratch whose size the PRODUCT chose (`OpenSealed(..., scratchSizeMB)`). 24STAGE-P1/P2
// repointed the same helper at durable storage under an OPERATOR-supplied path with no documented constraint on
// its contents, and five production call sites now reach it — including `provision_ingest.go:74`, which shreds a
// prior run's COMPLETE ingested corpus at the start of EVERY ingest. The helper did not change; its precondition
// silently stopped holding. **No mutant can perturb a precondition that was never written down** — which is why
// this gate exists rather than a mutant on the old contract.
//
// WHY THE ORACLE IS THE ALLOCATOR AND NOT THE WALL CLOCK. Wall clock is noisy and machine-dependent; an
// allocation count is deterministic and it is the thing that kills the process. `runtime.MemStats.TotalAlloc` is
// cumulative and monotonic, so the delta across one call is exactly what that call asked the heap for, GC or no
// GC. A sparse fixture makes the large case free on disk, so the gate measures the defect without needing a
// 512 MiB corpus to exist — which is also the reach: sparse files are routine on macOS (`.sparseimage`,
// container VM disks, simulator images), so this needs no adversary.
//
// WHAT IT IS FIX-AGNOSTIC ABOUT: everything except the two numbers. Stream through a fixed buffer, mmap in
// windows, write in chunks — the gate observes the peak allocation and the outcome, not the mechanism.
//
// AND THE HALF THAT MAKES IT MEAN ANYTHING is in the same subtest: the artefact must STILL BE DESTROYED and
// reported clean. A bound achieved by refusing large files is 24STAGE-P4's refusal used as an excuse, and it
// bricks the ordinary ingest path — docs/00 §1 is a 64 GB box and docs/01 §1 a ~18-20 GB resident model, so a
// multi-gigabyte corpus is the ORDINARY case, not the pathological one. The pathological one (an artefact whose
// apparent size no buffer can process at all) is gated at the fourth half, in
// gates/zeroize-staging/g_stg_cost_test.go — the boot path where it was measured.

package zeroizeplaintext

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"

	"superconductor/services/knowledge"
)

const (
	// ptSmallSize is an ordinary artefact: the scale every other fixture in this unit works at.
	ptSmallSize = int64(64 << 10)
	// ptSparseSize is an artefact whose APPARENT size is large and whose on-disk size is a few blocks. It is
	// deliberately a size the product must handle rather than refuse — a corpus this big is unremarkable.
	ptSparseSize = int64(512 << 20)
	// ptAllocBound is how much MORE the big artefact may cost than the small one. Generous by two orders of
	// magnitude against the defect (which costs the whole 512 MiB) and generous against any sane fix (a 32 KiB
	// or 1 MiB streaming buffer, plus the errors and strings the report is built from). It is a bound on
	// SCALING, not a budget: what it forbids is allocation that is a function of fi.Size().
	ptAllocBound = int64(8 << 20)
	// ptMultiWindowSize is an artefact of SEVERAL windows, whatever the product's window is: ptAllocBound
	// above forbids a peak allocation that scales with the artefact, so a conforming window is smaller than
	// 8 MiB and this is 12. Fully allocated, so the only reason a byte of it is still readable after the
	// shred is that nothing wrote over it.
	ptMultiWindowSize = 12 << 20
	ptCostCanary      = "PT-J-MISSION-CANARY-this-is-the-plaintext-2f81"
)

// ptPlantSparse writes a real canary at offset 0 and then extends the file to `size` WITHOUT allocating blocks.
// The result is a bona fide regular file, one name, mission plaintext genuinely in it — everything the shred
// looks at — whose apparent size is decoupled from its cost on disk. That decoupling is the finding.
func ptPlantSparse(t *testing.T, path string, size int64) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		t.Fatalf("G-PT-j SETUP: %v", err)
	}
	defer func() { _ = f.Close() }()
	if _, err := f.WriteString(ptCostCanary); err != nil {
		t.Fatalf("G-PT-j SETUP: %v", err)
	}
	if err := f.Truncate(size); err != nil {
		t.Skipf("G-PT-j: this filesystem will not extend a file to %d bytes (%v) — the property is real; this "+
			"host cannot express it.", size, err)
	}
	fi, serr := os.Stat(path)
	if serr != nil || fi.Size() != size {
		t.Fatalf("G-PT-j SETUP: apparent size is %v (want %d), err=%v — the fixture did not build the thing "+
			"under test.", fi, size, serr)
	}
}

// ptDiskBytes is what the artefact actually occupies, from the stat block count. Reported in the failure so the
// message can say the thing that makes the defect a defect: the process paid for bytes that are not there.
func ptDiskBytes(path string) int64 {
	var st syscall.Stat_t
	if err := syscall.Lstat(path, &st); err != nil {
		return -1
	}
	return st.Blocks * 512
}

// ptAllocDelta reports how many bytes the heap was asked for across one call. TotalAlloc is cumulative and
// never decreases, so this is unaffected by whether a GC ran in between.
func ptAllocDelta(f func()) int64 {
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	f()
	runtime.ReadMemStats(&after)
	return int64(after.TotalAlloc - before.TotalAlloc)
}

func TestGPTj_TheOverwriteIsBoundedByABufferNotByTheArtefact(t *testing.T) {
	dir := t.TempDir()

	// ---- the control artefact, at the scale every other fixture in this unit uses --------------------------
	small := filepath.Join(dir, "small.db")
	ptPlantSparse(t, small, ptSmallSize)
	var smallErr error
	smallAlloc := ptAllocDelta(func() { smallErr = knowledge.ShredCorpusFile(small) })

	// ---- and the same thing, 8192 times bigger on paper and 0 bytes bigger on the disk --------------------
	big := filepath.Join(dir, "big.db")
	ptPlantSparse(t, big, ptSparseSize)
	bigOnDisk := ptDiskBytes(big)
	var bigErr error
	bigAlloc := ptAllocDelta(func() { bigErr = knowledge.ShredCorpusFile(big) })

	// THE ANTI-VACUITY HALF FIRST, deliberately: a bound achieved by refusing to destroy is not a bound, it is
	// 24STAGE-P1 with a reason. Both artefacts must be GONE and both calls must report clean, and the oracle is
	// the filesystem (CONTRACT.md §3 — never the return of the destruction).
	for _, c := range []struct {
		path string
		err  error
		what string
	}{{small, smallErr, "ordinary 64 KiB"}, {big, bigErr, "512 MiB sparse"}} {
		if c.err != nil {
			t.Errorf("G-PT-j FAILED (anti-vacuity): the %s artefact was NOT destroyed cleanly: %v.\n\n"+
				"Whatever bounds the overwrite, an artefact of this size is the ORDINARY case on this box "+
				"(docs/00 §1: 64 GB, docs/01 §1: a ~18-20 GB resident model, and provision_ingest.go:74 shreds "+
				"a prior run's COMPLETE ingested corpus at the start of every ingest). A shred that refuses "+
				"large files brings down the ingest path and leaves the plaintext where it was.", c.what, c.err)
		}
		if _, serr := os.Lstat(c.path); serr == nil {
			t.Errorf("G-PT-j FAILED (anti-vacuity): the %s artefact is STILL THERE after the shred (%s).",
				c.what, c.path)
		}
	}

	// THE FINDING. Allocation must not be a function of the artefact's apparent size.
	//
	// t.Errorf and not t.Fatalf, deliberately: the anti-vacuity halves and the finding must all be visible in
	// ONE run, or a fix that trades one for the other reads as progress (G-L23v's rule, and it applies here —
	// a Fatalf on this line would abort the parent and the subtest below would never run).
	if bigAlloc-smallAlloc > ptAllocBound {
		t.Errorf("G-PT-j FAILED (24STAGE-P5): the destruction's allocation SCALES WITH THE ARTEFACT'S APPARENT "+
			"SIZE.\n\n"+
			"  64 KiB artefact   -> %d bytes allocated\n"+
			"  %d-byte artefact  -> %d bytes allocated   (it occupies %d bytes ON DISK)\n"+
			"  difference        -> %d bytes, bound is %d\n\n"+
			"seal_db.go:59 is `buf := make([]byte, fi.Size())`, filled from crypto/rand and written back in "+
			"one WriteAt. fi.Size() is what the file CLAIMS, not what it costs, so a sparse file is a free "+
			"lever: measured 64 MB->74.6 MB, 256 MB->266.7 MB, 1 GB->1035.8 MB, 8 GB->8212.6 MB peak RSS, all "+
			"returning <nil>. Past the allocator it is `panic: makeslice: len out of range` with no recover() "+
			"anywhere in cmd/scd, services/knowledge or core/cryptoshred.\n\n"+
			"THE REACH NEEDS NO ADVERSARY AND NO SPARSE FILE: provision_ingest.go:74 shreds a prior run's "+
			"COMPLETE ingested corpus at the start of EVERY ingest, so a 10 GB corpus is a 10 GB allocation "+
			"plus 10 GB of crypto/rand on a box with a ~18-20 GB model resident. And the boot sweep "+
			"(cmd/scd/main.go:120, unauthenticated, every boot) reaches every regular file under the staging "+
			"path unbidden — which is what makes the process death self-sustaining: the one artefact that "+
			"kills the process is the one the process would have had to destroy to stop killing itself.\n\n"+
			"The overwrite must stream through a FIXED buffer: peak allocation O(1) in fi.Size(). The bytes "+
			"still have to be overwritten before the unlink — that is this unit's whole reason for existing "+
			"(CONTRACT.md §1) — so this is a bound on the WORKING SET, not permission to skip the overwrite, "+
			"and the anti-vacuity half above is what says so.",
			smallAlloc, ptSparseSize, bigAlloc, bigOnDisk, bigAlloc-smallAlloc, ptAllocBound)
	}

	// The overwrite must still have HAPPENED, AND IT MUST HAVE REACHED THE WHOLE ARTEFACT. A bounded buffer
	// that is never written is a bare os.Remove, which is 24STAGE-P2 in one character; a bounded buffer
	// written ONCE is 24STAGE-P2 for everything past the first window, with a clean report and a bounded
	// allocation. Both leave mission plaintext on the medium after the unlink.
	//
	// AMENDED AT ACCEPTANCE, 2026-07-30, and recorded in REVIEW-24STAGE-P5-accept.md §3 — twice mine:
	//
	//  (1) THE FIXTURE WAS SMALLER THAN ONE WINDOW (builder hole H-p5-2, the highest-value hole in its
	//      report and measured GREEN against its own defect class: canary still readable at offsets 1574912
	//      and 3149794 of a 3149824-byte artefact). A ~40-byte artefact cannot distinguish an overwrite that
	//      streams from one that writes its first window and stops. The artefact is now MULTI-WINDOW with
	//      canaries at the START, the MIDDLE and the END, and the two halves of this gate INTERLOCK to make
	//      that true without observing the window size: the allocation half above forbids a peak that scales,
	//      so any conforming window is under ptAllocBound (8 MiB), and this artefact is 12 MiB. A product
	//      that made one window big enough to swallow it in one pass would fail the half above.
	//
	//  (2) THE INSTRUMENT WAS A SECOND NAME (os.Link). The row that this acceptance hands to the builder
	//      (24STAGE-P6, §6 obligations 11 and 12) requires the destruction to REFUSE an artefact whose bytes
	//      have more than one name — decided on the descriptor it is about to write through. A gate whose
	//      own fixture hard-links the artefact would then assert the opposite of the contract it belongs to:
	//      it would require the product to destroy a multi-named file. The instrument is now a HELD
	//      DESCRIPTOR — an unlinked inode stays readable through an open fd — which observes exactly the
	//      same bytes, needs no second name, and is what the product's own callers cannot avoid anyway.
	t.Run("the_bounded_overwrite_is_still_an_overwrite_everywhere", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), "work.db")
		body, offsets := ptMultiWindowBody()
		if err := os.WriteFile(p, body, 0o600); err != nil {
			t.Fatal(err)
		}
		// The instrument: ONE name, one open descriptor. The bytes outlive the unlink because the inode
		// does, so this reads what the overwrite actually did rather than what it reported.
		held, herr := os.Open(p)
		if herr != nil {
			t.Fatalf("G-PT-j SETUP: %v", herr)
		}
		defer func() { _ = held.Close() }()

		if err := knowledge.ShredCorpusFile(p); err != nil {
			t.Fatalf("G-PT-j FAILED: the shred did not complete over an ordinary %d-byte artefact: %v",
				len(body), err)
		}

		var survived []string
		for name, off := range offsets {
			buf := make([]byte, len(ptCostCanary)+len(name)+8)
			n, rerr := held.ReadAt(buf, off)
			if n == 0 && rerr != nil {
				t.Fatalf("G-PT-j SETUP: could not read offset %d back through the held descriptor: %v", off, rerr)
			}
			if strings.Contains(string(buf[:n]), ptCostCanary) {
				survived = append(survived, name)
			}
		}
		if len(survived) > 0 {
			t.Errorf("G-PT-j FAILED: the artefact was UNLINKED and %v of it was NEVER OVERWRITTEN — the "+
				"mission canary is still readable off the inode at %v (artefact %d bytes, canaries planted at "+
				"%v).\n\n"+
				"An overwrite that runs one window and stops is 24STAGE-P2 for everything past that window: "+
				"the directory entry goes, the plaintext stays on the medium, and the report is clean and the "+
				"allocation bounded. A bound on the WORKING SET is not permission to overwrite less than the "+
				"artefact — CONTRACT.md §5 obligation 5 says so in its second sentence, and §1 is the whole "+
				"reason this unit exists.", survived, survived, len(body), offsets)
		}
	})
}

// ptMultiWindowBody builds an artefact of several windows with the mission canary at the START, the MIDDLE
// and the END, and returns the offsets by name so a failure can say WHICH part of the artefact survived.
// Filler is a repeating non-canary pattern rather than zeros: a hole in a sparse region and an unwritten
// region are different things, and this fixture must be fully allocated so the only reason a canary is
// readable afterwards is that nothing overwrote it.
func ptMultiWindowBody() ([]byte, map[string]int64) {
	body := make([]byte, ptMultiWindowSize)
	for i := range body {
		body[i] = byte('a' + i%26)
	}
	offsets := map[string]int64{
		"the START":  0,
		"the MIDDLE": int64(ptMultiWindowSize/2) &^ 0xF,
		"the END":    int64(ptMultiWindowSize - len(ptCostCanary) - 16),
	}
	for name, off := range offsets {
		copy(body[off:], ptCostCanary+name)
	}
	return body, offsets
}
