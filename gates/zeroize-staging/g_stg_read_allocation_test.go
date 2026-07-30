//go:build gate

// G-STG-u — THE READ IS NOT ATTEMPTED. Reviewer-authored 2026-07-30 AT THE ACCEPTANCE of 24COST-P1, which
// is a departure from the protocol and is recorded as one (docs/03-METHOD.md §4; the reason is in
// REVIEW-24COST-P1-24CITE-P1-accept.md §4).
//
// WHY IT EXISTS: `G-STG-r`'s own header says what it cannot tell apart — *"a recover() around the read
// satisfies every assertion below"* — and §13 froze obligation 12 in PROSE for that reason. THE BUILDER
// THEN MEASURED THE CONSEQUENCE (REPORT-24COST-P1-24CITE-P1-builder.md §3) instead of arguing it:
//
//	both halves (HEAD)                                          G-STG-r GREEN
//	bound present, recover() deleted                            G-STG-r GREEN
//	recover() present, THE FROZEN MECHANISM DELETED             G-STG-r GREEN   <- obligation 12 is dead
//	                                                                               code as far as the exam
//	                                                                               can tell
//
// A CONTRACT THAT FREEZES A MECHANISM *BECAUSE* NO GATE CAN SEE IT SHOULD BE ASKED WHETHER A DIFFERENT AXIS
// CAN. The builder found the axis and handed it over MEASURED, which is the highest-value line in its
// report: the discriminator is not the return value, it is ALLOCATION. A bound decided before the read
// allocates nothing; a read attempted first allocates the artefact's APPARENT size. Measured by the builder
// across `ss.ReopenCorpus`, `runtime.ReadMemStats().TotalAlloc` delta:
//
//	bound present (HEAD)                1,059,576 B  (1.01 MiB)   the read was NOT attempted
//	bound deleted, recover() only   2,148,555,472 B  (2049 MiB)   the apparent size was allocated
//
// A 2000x separation with no wall-clock heuristic and no memory-pressure regime. This gate is that
// measurement, frozen.
//
// THE APPARENT SIZE IS IN THE MIDDLE REGIME AND THAT IS THE WHOLE FIXTURE: 2 GiB is BELOW Go's maxAlloc, so
// nothing panics and `G-STG-r`'s 1 PiB lever is blind here, and ABOVE the mission's 64 MB scratch, so the
// bound must refuse it. Both states RETURN an error — with the bound gone the 2 GiB of zeroes is read
// successfully and then fails to fit the scratch — SO THE RETURN VALUE IS NOT THE DISCRIMINATOR AND THIS
// GATE DOES NOT ASSERT ON IT. What separates them is whether the box paid for the read.
//
// WHAT THIS GATE STILL CANNOT SEE, said out loud: obligation 13's `recover()`. Once the bound lands there is
// no reachable panic left to drive it with, so its deletion is invisible to every fixture — it is
// defence-in-depth against the exit nobody has found yet, and the honest record is that no mutant reds a
// gate for it alone (REVIEW §4). That is a residual, not a covered obligation.
package staging

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"

	"superconductor/services/knowledge"
)

// stgAllocApparentBytes is 2 GiB: below maxAlloc (so the allocation SUCCEEDS if it is attempted — the whole
// point) and far above the 64 MB scratch the bound is computed from (so a bound that is asked refuses it).
// It is the size the builder measured the 2000x separation at, frozen here unchanged.
const stgAllocApparentBytes = 2 << 30

// stgAllocScratchMB is the mission's RAM scratch. The bound is the free space on it, so it is also the
// number the refusal must be decided from.
const stgAllocScratchMB = 64

// stgAllocBudget is what "the read was not attempted" is allowed to cost. The measured honest value is
// ~1 MiB and the measured dishonest value is ~2049 MiB; half a gigabyte sits three orders of magnitude
// above the first and a factor of four below the second, so neither GC timing nor a future refactor of the
// refusal's error text can move a verdict across it.
const stgAllocBudget = stgAllocApparentBytes / 4

// stgPlantSparseCorpusOfSize is stgPlantSparseCorpus with the apparent size as an argument. It is a second
// helper rather than a change to the first because g_stg_reopen_cost_test.go is FROZEN and green, and a
// gate added at an acceptance must not be able to alter what the gates it joins are measuring.
func stgPlantSparseCorpusOfSize(t *testing.T, path string, apparent int64) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("G-STG-u SETUP: %v", err)
	}
	body := []byte("SQLite format 3\x00" + stgCanary + "\x00mission paragraphs the operator cannot lose")
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatalf("G-STG-u SETUP: %v", err)
	}
	f, err := os.OpenFile(path, os.O_RDWR, 0o600)
	if err != nil {
		t.Fatalf("G-STG-u SETUP: %v", err)
	}
	if terr := f.Truncate(apparent); terr != nil {
		_ = f.Close()
		t.Skipf("G-STG-u: this filesystem will not extend a file to %d bytes (%v) — the property is real; the "+
			"host cannot express it.", apparent, terr)
	}
	if cerr := f.Close(); cerr != nil {
		t.Fatalf("G-STG-u SETUP: %v", cerr)
	}

	fi, serr := os.Lstat(path)
	if serr != nil {
		t.Fatalf("G-STG-u SETUP: %v", serr)
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		t.Skip("G-STG-u: allocated size is not readable on this platform, so the fixture cannot assert that " +
			"it is SPARSE — and a fixture that might really be 2 GiB would fill the operator's disk.")
	}
	allocated := int64(st.Blocks) * 512
	if fi.Size() != apparent {
		t.Fatalf("G-STG-u FIXTURE FAILED: %s claims %d bytes, expected %d", path, fi.Size(), apparent)
	}
	if allocated > 1<<20 {
		t.Fatalf("G-STG-u FIXTURE FAILED: %s occupies %d bytes — it is NOT sparse, so 'the apparent size was "+
			"allocated' and 'the artefact was read' are no longer different statements and the gate is "+
			"measuring nothing.", path, allocated)
	}
	t.Logf("G-STG-u fixture: %s apparent=%d allocated=%d", path, fi.Size(), allocated)
}

func TestG_STG_u_TheBoundIsDecidedBeforeTheReadNotAfterIt(t *testing.T) {
	base := t.TempDir()
	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		t.Fatal(err)
	}
	ss, err := knowledge.OpenSealed(filepath.Join(base, "corpus.sealed"), dek, "g-stg-u-probe", stgAllocScratchMB)
	if err != nil {
		t.Skipf("OpenSealed unavailable (%v) — the RAM scratch needs macOS hdiutil. This gate's subject is "+
			"ReopenCorpus over a real sealed mission, which is 24COST-P1's own measurement.", err)
	}
	t.Cleanup(func() { _ = ss.Zeroize() })

	stagePath := filepath.Join(base, "staging", "corpus.db")
	stgPlantSparseCorpusOfSize(t, stagePath, stgAllocApparentBytes)

	// The measurement. TotalAlloc is cumulative and monotonic, so the delta is every byte this goroutine's
	// allocator handed out across the call — it cannot be hidden by a GC and it does not depend on when one
	// runs. runtime.GC() first only so the reading is taken from a settled heap.
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	_, rerr, escaped := func() (s *knowledge.Store, e error, escaped any) {
		defer func() {
			if r := recover(); r != nil {
				escaped = r
			}
		}()
		s, e = ss.ReopenCorpus(stagePath)
		return s, e, nil
	}()
	runtime.ReadMemStats(&after)
	delta := after.TotalAlloc - before.TotalAlloc

	t.Logf("G-STG-u: TotalAlloc delta across ReopenCorpus = %d bytes over an artefact claiming %d (err=%v)",
		delta, int64(stgAllocApparentBytes), rerr)

	if escaped != nil {
		// Not this gate's finding — G-STG-r owns the panic exit — but a panic mid-read makes the delta
		// unreadable, so say which gate to look at rather than reporting a number nobody can use.
		t.Fatalf("G-STG-u FIXTURE FAILED: ReopenCorpus panicked (%v). The allocation delta cannot be read "+
			"across an unwind; G-STG-r is the gate that owns that exit.", escaped)
	}

	if delta > stgAllocBudget {
		t.Errorf("G-STG-u FAILED (24COST-P1 obligation 12): ReopenCorpus ALLOCATED %d bytes over a staging "+
			"artefact that claims %d and occupies one block.\n\n"+
			"THE READ WAS ATTEMPTED. A bound decided BEFORE the read costs one stat and one statfs — measured "+
			"at ~1 MiB; a read attempted first costs the APPARENT SIZE, whatever the artefact chose to claim "+
			"— measured at ~2049 MiB. The budget here is %d.\n\n"+
			"THIS IS THE OBLIGATION §13 COULD ONLY FREEZE IN PROSE. G-STG-r cannot see it: with the bound "+
			"deleted and the defer's recover() in place, the 1 PiB panic is caught, `err` names the staging "+
			"path and the canary is readable, so every arm of that gate passes over a product that reads "+
			"whatever it is handed. The middle regime is where the two mechanisms separate — BELOW maxAlloc, "+
			"so nothing panics and a recover() has nothing to catch, and ABOVE the mission's scratch, so a "+
			"bound that is asked refuses it.\n\n"+
			"AND THE REGIME THIS PROTECTS IS THE ONE NO FIXTURE CAN ENTER: an apparent size between available "+
			"memory and maxAlloc throws `runtime: out of memory`, which no recover() catches and which kills "+
			"the daemon before the deferred shred runs at all — the mission's plaintext then survives on "+
			"durable storage with the process that would have destroyed it dead. That arm is unreachable by "+
			"construction; THIS one is its observable shadow.",
			delta, int64(stgAllocApparentBytes), int64(stgAllocBudget))
	}
}
