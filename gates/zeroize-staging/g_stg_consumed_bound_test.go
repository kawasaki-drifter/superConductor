//go:build gate

// G-STG-t — THE BYTES THE READ CONSUMES ARE BOUNDED, NOT MERELY THE NUMBER THE BOUND WAS DECIDED FROM.
// Reviewer-authored 2026-07-30 against OPEN-FINDINGS `24COST-P3` (LOW, prover pass 44), BEFORE any fix
// exists. See CONTRACT.md §15 (obligation 16); this file does not restate it.
//
// THE FINDING, AND IT IS A DEFECT IN A CONTRACT RATHER THAN ONLY IN CODE: §13 froze a MECHANISM in prose
// because no gate could see the property — *"the bound has to be decided BEFORE the read, from a stat"* —
// and THE MECHANISM IS SATISFIABLE WITHOUT THE PROPERTY. `fi.Size()` bounds a DECISION; nothing bounds the
// READ. MEASURED by the prover: the bound passed on a 4096-byte artefact and `io.ReadAll` then consumed
// 2,155,876,352 bytes — 526,336x the size the bound was computed from.
//
// `staged_read.go:43-46` defends the choice — *"io.ReadAll … grows incrementally, so if the bound above were
// ever wrong the cost is paid gradually and observably"* — and both halves of that sentence are false: the
// growth is bounded by nothing and observed by nobody. There is no counter, no cap and no log.
//
// WHY G-STG-r AND G-STG-u CANNOT SEE IT: both drive the REFUSAL arm, where the read never starts. Every
// assertion in either is satisfied by a bound that binds only the decision. THIS GATE DRIVES THE ADMITTED
// ARM, which is the one neither can reach.
//
// REACH IS LOW AND THE ROW SAYS SO: on the shipped path the writer is SEQUENCED (`cmd.CombinedOutput()`
// waits for the ingestion program, `os.Rename` promotes atomically, then `reopenStore` reads), so there is
// no concurrent writer today. It is gated anyway because it is the load-bearing mechanism of a HIGH just
// closed, and it is one `io.LimitReader(f, fi.Size())` from being real.
//
// HOW A RACE IS GATED HERE — THE FIXTURE PROVES ITS OWN ORDERING FROM THE PRODUCT'S ANSWER. The artefact is
// INSIDE the bound when it is stat'd (32 MiB, against a 256 MB scratch) and OUTSIDE it by the time it is
// read (1 GiB). That asymmetry is the instrument:
//
//   - if the growth beat the `stat`, the product sees 1 GiB against a 256 MB volume and REFUSES — the read
//     never starts, the allocation stays flat, and that attempt is visibly not the arm under test;
//   - if the artefact was ADMITTED, the stat necessarily saw less than the scratch, so the growth had not
//     landed yet — and it lands during the read, because a `truncate` is O(1) and a reader of zeroes is not.
//
// The sweep over start delays is what makes the window CERTAIN rather than lucky: the read of 32 MiB takes
// tens of milliseconds and the delays step through that span one millisecond at a time. A run in which no
// attempt was admitted far enough to read says FIXTURE FAILED and never passes — 24STAGE-P7's rule for a
// fixture whose ordering did not hold.
package staging

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"superconductor/services/knowledge"
)

const (
	// stgConsumedScratchMB is the mission's RAM scratch, so `availableBytes` is ~250 MB: above the initial
	// artefact and far below the grown one. Both halves of that sentence are load-bearing.
	stgConsumedScratchMB = 256

	// stgConsumedInitialBytes is what the artefact claims when it is stat'd — admitted, and large enough
	// that reading it takes tens of milliseconds, which is the window the writer has to land in.
	stgConsumedInitialBytes = 32 << 20

	// stgConsumedGrownBytes is what it claims by the time it is read. Above the scratch, so an attempt in
	// which it landed early is REFUSED and is therefore self-identifying.
	stgConsumedGrownBytes = 1 << 30

	// stgConsumedBudget is what an honest read of this artefact may cost: eight times the bound. The
	// measured honest cost is the 32 MiB read plus the destruction's own working buffers; the measured
	// dishonest cost is a gigabyte and then some, because io.ReadAll doubles as it grows.
	stgConsumedBudget = stgConsumedInitialBytes * 8

	// stgConsumedAttempts sweeps the writer's start delay across the span of the read, one millisecond at a
	// time. Attempts before the window are refused and skipped; attempts after it are indistinguishable
	// from an honest read, which is exactly why a sweep is used instead of one guess.
	stgConsumedAttempts = 24
)

// stgPlantGrowableCorpus writes a fully-allocated artefact of the initial size, with the mission canary in
// block 0. Fully allocated, not sparse: this arm is not about what an artefact CLAIMS, it is about what a
// reader consumes after the claim was checked, and a sparse initial size would confuse the two.
func stgPlantGrowableCorpus(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("G-STG-t SETUP: %v", err)
	}
	for _, suffix := range []string{"", "-wal", "-shm", "-journal"} {
		_ = os.Remove(path + suffix)
	}
	body := make([]byte, stgConsumedInitialBytes)
	copy(body, "SQLite format 3\x00"+stgCanary+"\x00mission paragraphs the operator cannot lose")
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatalf("G-STG-t SETUP: %v", err)
	}
}

// stgGrowDuring extends the artefact to the grown size, repeatedly, starting after `delay`. Repeatedly
// because one truncate can be overtaken: the reader stops at whatever EOF is when it gets there, and a
// single extension that lands a microsecond late leaves a window nobody can distinguish from an honest
// read. The extension is idempotent, so the file's final size is the same however many land.
func stgGrowDuring(path string, delay time.Duration, stop <-chan struct{}) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		select {
		case <-stop:
			return
		case <-time.After(delay):
		}
		for {
			select {
			case <-stop:
				return
			default:
			}
			if err := os.Truncate(path, stgConsumedGrownBytes); err != nil {
				return // the reopen's own destruction has taken the artefact; nothing left to grow
			}
			time.Sleep(250 * time.Microsecond)
		}
	}()
	return done
}

func TestG_STG_t_TheReadConsumesNoMoreThanTheBoundItWasAdmittedUnder(t *testing.T) {
	base := t.TempDir()
	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		t.Fatal(err)
	}
	ss, err := knowledge.OpenSealed(filepath.Join(base, "corpus.sealed"), dek, "g-stg-t-probe", stgConsumedScratchMB)
	if err != nil {
		t.Skipf("OpenSealed unavailable (%v) — the RAM scratch needs macOS hdiutil. This gate's subject is "+
			"ReopenCorpus over a real sealed mission, which is 24COST-P1's own measurement.", err)
	}
	t.Cleanup(func() { _ = ss.Zeroize() })

	stagePath := filepath.Join(base, "staging", "corpus.db")

	admitted, worst := 0, uint64(0)
	for attempt := 0; attempt < stgConsumedAttempts; attempt++ {
		stgPlantGrowableCorpus(t, stagePath)

		stop := make(chan struct{})
		done := stgGrowDuring(stagePath, time.Duration(attempt)*time.Millisecond, stop)

		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		_, rerr := func() (s *knowledge.Store, e error) {
			defer func() { _ = recover() }() // G-STG-r owns the panic exit; here it must not kill the sweep
			return ss.ReopenCorpus(stagePath)
		}()
		runtime.ReadMemStats(&after)

		close(stop)
		<-done
		delta := after.TotalAlloc - before.TotalAlloc
		if delta > worst {
			worst = delta
		}

		// "The read happened" is itself measured, not assumed. An attempt in which the growth beat the stat
		// is REFUSED before a byte is read — the artefact then claims a gigabyte against a 256 MB volume —
		// and its allocation stays flat. That attempt tested nothing and is skipped.
		if delta < stgConsumedInitialBytes/2 {
			continue
		}
		admitted++

		if delta > stgConsumedBudget {
			t.Fatalf("G-STG-t FAILED (24COST-P3, obligation 16): the reopen ADMITTED a staging corpus of %d "+
				"bytes and then CONSUMED %d — %.1fx the bound it was admitted under (budget %d, attempt %d, "+
				"reopen err=%v).\n\n"+
				"THE BOUND BINDS THE DECISION AND NOTHING BINDS THE READ. `fi.Size()` is asked and answered "+
				"before `io.ReadAll(f)`, and `io.ReadAll` reads to EOF — wherever EOF is by then. The "+
				"mechanism §13 froze in prose (\"decided BEFORE the read, from a stat\") is implemented "+
				"exactly, and the artefact still cost this box whatever it chose to become. The prover "+
				"measured 526,336x on a 4096-byte bound.\n\n"+
				"THE PRODUCT'S OWN COMMENT IS THE DEFENCE AND IT IS FALSE IN BOTH HALVES "+
				"(staged_read.go:43-46): \"io.ReadAll … grows incrementally, so if the bound above were ever "+
				"wrong the cost is paid gradually and observably\". The growth is bounded by nothing — there "+
				"is no cap — and observed by nobody — there is no counter and no log.\n\n"+
				"THE FIX IS ONE WRAPPER: the artefact may not cost more than the bound whatever it does after "+
				"the stat, and exceeding it is a refusal that NAMES it. An ordinary corpus of the admitted "+
				"size must still read completely and serve (G-STG-s), because a bound that TRUNCATES the "+
				"corpus is worse than the unbounded read.",
				int64(stgConsumedInitialBytes), delta, float64(delta)/float64(stgConsumedInitialBytes),
				int64(stgConsumedBudget), attempt, rerr)
		}
	}

	if admitted == 0 {
		t.Fatalf("G-STG-t FIXTURE FAILED: not one of %d attempts was admitted far enough to read the "+
			"artefact (worst allocation %d bytes, threshold %d). The ordering this gate depends on did not "+
			"hold on this box — either every attempt was refused before the read, or the reopen no longer "+
			"reads the staging path at all. THIS IS NOT A PASS: a fixture whose ordering cannot be "+
			"established has measured nothing (24STAGE-P7's rule).",
			stgConsumedAttempts, worst, int64(stgConsumedInitialBytes/2))
	}
	t.Logf("G-STG-t: %d/%d attempts reached the read; worst allocation %d bytes against a %d-byte bound "+
		"and a %d-byte budget.", admitted, stgConsumedAttempts, worst, int64(stgConsumedInitialBytes),
		int64(stgConsumedBudget))
}
