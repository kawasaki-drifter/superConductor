//go:build gate

// G-STG-l — AN ARTEFACT THE DESTRUCTION CANNOT PROCESS IS A REFUSAL, NOT A DEAD APPLIANCE. Reviewer-authored
// 2026-07-30 against OPEN-FINDINGS 24STAGE-P5 (HIGH, prover pass 40), BEFORE any fix exists. See CONTRACT.md §9;
// this file does not restate it.
//
// THE FINDING at THIS half. `shredFile` allocates the artefact's APPARENT size (seal_db.go:59), and this half is
// the one pointed at operator-supplied durable storage with no documented constraint on its contents. Past the
// allocator it is not an error but a PANIC — `panic: runtime error: makeslice: len out of range` — and there is
// no `recover()` anywhere in `cmd/scd`, `services/knowledge` or `core/cryptoshred`. MEASURED, both call sites,
// against the real binaries (prover pass 40):
//
//	BOOT    scd dies at main.go:120 — before the registry, before /v1/status, before it BINDS. Run dir empty,
//	        no `address` file, the artefact untouched. Under superd's launchd KeepAlive that is a PERMANENT
//	        CRASH LOOP with the mission plaintext still readable — exactly the outcome the comment eleven lines
//	        above that call says it deliberately avoided by refusing log.Fatalf ("converts a leak into an
//	        appliance that can never come up — the worse version").
//	ZEROIZE the staging half is LAST (main.go:293-306), so the key halves have already run; net/http recovers
//	        per connection and the operator gets a bare `EOF` — no status, no body, no survivor list — with the
//	        key canary exists=false and the staging corpus exists=true.
//
// Re-measured while authoring this gate, at HEAD, unprivileged, through the exported API: a file extended to
// 1<<52 bytes on an ordinary APFS temp dir panicked `makeslice: len out of range` inside
// `knowledge.ShredCorpusFile`, and a 512 MiB sparse file occupying 4096 bytes on disk returned `<nil>` having
// allocated 536,805,248 bytes.
//
// WHY G-STG-a … G-STG-k CANNOT SEE IT, and it is the reviewer's blind spot: **the contract specifies the EFFECT
// and never the COST, and "is it gone" is SCALE-INVARIANT.** Every fixture artefact in this unit is a ~40-byte
// literal, so no fixture here can tell a bounded destruction from an unbounded one, and all fourteen certified
// mutants perturb classification, containment or the report — the code that EXISTS. A cost is not a mutable line,
// the same way a missing half (row 1) and a missing containment axis (row 4) were not.
//
// AND THE CLASS IS NEW: **when a caller repoints a helper at a new INPUT DOMAIN, nothing re-examines the
// helper's IMPLICIT PRECONDITIONS.** The size-proportional buffer was SOUND while its only input was `work.db`
// on a RAM scratch whose size the product itself chose. 24STAGE-P1/P2 — this unit — pointed it at an
// operator-supplied path. The helper did not change; its precondition silently stopped holding, and no mutant
// can perturb a precondition that was never written down.
//
// WHAT THIS GATE REQUIRES, and it is FIX-AGNOSTIC on mechanism: an artefact this destruction cannot process gets
// the treatment obligations 4 and 5 already chose — REFUSED, NAMED, not destroyed, the process alive, the
// ordinary artefacts beside it still destroyed, and `Gone` reporting it is NOT gone. The one thing it may not do
// is stop. The TIME bound is part of the property and not a convenience: an unbounded overwrite of an artefact
// whose apparent size exceeds the volume is a destruction that fills the operator's disk and then fails, on the
// one irreversible path in the product, with no timeout anywhere on it (the same reason G-STG-k exists for a
// fifo). A refusal costs one Stat.
//
// THE COMPANION HALF is `gates/zeroize-plaintext/g_pt_bounded_overwrite_test.go` (G-PT-j), which pins the other
// end: a 512 MiB artefact must still be DESTROYED, with allocation that does not scale. The two together say
// what "cannot process" is allowed to mean — a bound that refuses ordinary multi-gigabyte corpora would brick
// `provision_ingest.go`, which shreds a prior run's complete corpus at the start of every ingest.

package staging

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"superconductor/core/cryptoshred"
	"superconductor/services/knowledge"
)

const (
	// stgAbsurdSize is an apparent size no allocator on any host will satisfy: past the Go runtime's maxAlloc,
	// so `make([]byte, n)` is a PANIC rather than a slow success or an OOM kill. MEASURED at HEAD on this box:
	// both 1<<50 and 1<<52 are accepted by APFS as sparse extents and both panic `makeslice: len out of range`.
	// It is the pathological end deliberately: a file this size CANNOT be a legitimate corpus, because it does
	// not fit on the volume, which is what makes a refusal here honest rather than an excuse.
	stgAbsurdSize = int64(1) << 52

	// stgLargeSize is the LEGITIMATE end, and the control: big on paper, cheap on disk, and a size the product
	// must handle rather than refuse.
	stgLargeSize = int64(512 << 20)

	// stgShredDeadline bounds the one irreversible act. A refusal is one Stat; a streaming overwrite of a
	// 512 MiB artefact measured 238 ms. Twenty seconds is four orders of magnitude of headroom for anything
	// that is not unbounded.
	//
	// HAZARD, recorded because it was considered rather than missed: an implementation that streams over
	// stgAbsurdSize keeps writing after this deadline fires (a goroutine cannot be killed), so it will allocate
	// disk blocks until the test binary exits. The artefact is inside t.TempDir() and its entry is removed at
	// cleanup, so the blocks are freed when the process ends — transient, self-clearing, and the alternative
	// (no deadline) is a gate that HANGS instead of reporting, which on macOS has no timeout(1) to rescue it.
	stgShredDeadline = 20 * time.Second
)

// stgPlantSparse writes real mission plaintext at offset 0 and then extends the file to `size` without
// allocating blocks. The result is a bona fide regular file with exactly ONE name and the mission's bytes in it —
// everything the traversal classifies on, including 24STAGE-P4's link count — whose apparent size is decoupled
// from what it costs on disk. That decoupling is the finding, and sparse files are routine on macOS
// (`.sparseimage`, container VM disks, simulator images), so it needs no adversary.
func stgPlantSparse(t *testing.T, path string, size int64) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		t.Fatalf("G-STG-l SETUP: %v", err)
	}
	defer func() { _ = f.Close() }()
	if _, err := f.WriteString("sqlite pages\x00" + stgCanary + "\x00more pages"); err != nil {
		t.Fatalf("G-STG-l SETUP: %v", err)
	}
	if err := f.Truncate(size); err != nil {
		t.Skipf("G-STG-l: this filesystem will not extend a file to %d bytes (%v) — the property is real; this "+
			"host cannot express it.", size, err)
	}
	fi, serr := os.Stat(path)
	if serr != nil || fi.Size() != size {
		t.Fatalf("G-STG-l SETUP: apparent size is %v (want %d, err %v) — the fixture did not build the thing "+
			"under test.", fi, size, serr)
	}
}

// stgShredWithin runs ONE cryptoshred.Shred over the fourth half and reports what happened to the CALL: its
// verdict, a panic that escaped it, or the fact that it did not return in time. The recover is in the FIXTURE and
// it is not there to be kind to the product — `escaped` is the first thing asserted on. It exists because an
// escaping panic kills the test binary and prints a stack trace instead of a finding, and because the real boot
// call site has no recover at all: there, this is scd dying before it binds.
func stgShredWithin(t *testing.T, dir string, d time.Duration) (err error, escaped any, timedOut bool) {
	t.Helper()
	type outcome struct {
		err     error
		escaped any
	}
	done := make(chan outcome, 1)
	go func() {
		var o outcome
		defer func() {
			if r := recover(); r != nil {
				o.escaped = r
			}
			done <- o
		}()
		o.err = cryptoshred.Shred(knowledge.StagingHalf(dir))
	}()
	select {
	case o := <-done:
		return o.err, o.escaped, false
	case <-time.After(d):
		return nil, nil, true
	}
}

func TestG_STG_l_AnArtefactTheDestructionCannotProcessIsARefusalNotADeadAppliance(t *testing.T) {
	// THE FINDING, on the fourth half, in the shape the boot sweep meets it: one artefact the destruction
	// cannot process, and one ordinary one beside it that is mission plaintext.
	t.Run("an_unprocessable_artefact_is_refused_and_named_and_the_appliance_survives", func(t *testing.T) {
		dir := t.TempDir()
		absurd := filepath.Join(dir, "corpus.db.staging")
		stgPlantSparse(t, absurd, stgAbsurdSize)
		ordinary := filepath.Join(dir, "corpus.db")
		plantCorpusAt(t, ordinary)

		serr, escaped, timedOut := stgShredWithin(t, dir, stgShredDeadline)

		if escaped != nil {
			t.Fatalf("G-STG-l FAILED (24STAGE-P5): the destruction DIED on the irreversible path — %v.\n\n"+
				"seal_db.go:59 is `buf := make([]byte, fi.Size())`, and fi.Size() is what the file CLAIMS. Past "+
				"the allocator that is a panic, and there is no recover() in cmd/scd, services/knowledge or "+
				"core/cryptoshred, so the two call sites DIVERGE and both were measured on the real "+
				"binaries:\n\n"+
				"  BOOT (cmd/scd/main.go:120, every boot, unauthenticated): scd dies before the registry, "+
				"before /v1/status, before it BINDS — run dir empty, no address file, the artefact untouched. "+
				"With superd under launchd KeepAlive that is a permanent crash loop with the mission plaintext "+
				"still readable, which is the outcome the comment eleven lines above that call claims to have "+
				"avoided by refusing log.Fatalf.\n\n"+
				"  ZEROIZE (main.go:293-306): this half is LAST, so the key halves have already run. net/http "+
				"recovers per connection, so the operator receives a bare EOF — no status, no body, no "+
				"survivor list — with the key destroyed and this corpus readable.\n\n"+
				"An artefact this destruction cannot process is a REFUSAL that names it: the treatment "+
				"obligations 4 and 5 already chose for an entry the shred may not touch. It is not an "+
				"appliance that cannot come up.", escaped)
		}
		if timedOut {
			t.Fatalf("G-STG-l FAILED (24STAGE-P5): the destruction did not RETURN within %s over an artefact "+
				"whose apparent size is %d bytes and whose real size is a few blocks.\n\n"+
				"An overwrite that streams this artefact writes bytes the volume cannot hold: it fills the "+
				"operator's disk and then fails, on the ONE irreversible path in the product, with no timeout "+
				"anywhere on it (the same reason G-STG-k exists for a fifo — CONTRACT.md §8, the destruction "+
				"TERMINATES). A refusal costs one Stat.", stgShredDeadline, stgAbsurdSize)
		}

		if serr == nil {
			t.Fatalf("G-STG-l FAILED: the zeroize reported the staging directory CLEAN (nil) with %s still "+
				"there. /v1/operator/zeroize answers 200 {\"zeroized\":true}, and an operator told the "+
				"workspace is unrecoverable does not go looking for it again (docs/00 §3).", absurd)
		}
		if !strings.Contains(serr.Error(), absurd) && !strings.Contains(serr.Error(), "corpus.db.staging") {
			t.Errorf("G-STG-l FAILED: the refusal does not name the artefact it could not process (%v). The "+
				"operator's remedy is to go and look at that path; a refusal they cannot act on is a 500 with "+
				"no instruction in it (gates/zeroize-shred/CONTRACT.md Forbidden #4).", serr)
		}

		// THE OBSERVATION MUST AGREE WITH THE DISK, and independently — this is the half that turns a refusal
		// into a report the confirm boundary can use (CONTRACT.md §3). "I could not process it" is never "it is
		// gone", and it is the direction in which being wrong is unrecoverable.
		gone, gerr := knowledge.StagingHalf(dir).Gone()
		if gone {
			t.Errorf("G-STG-l FAILED: stagingPlaintextGone reports the directory EMPTY while %s is still there "+
				"(err=%v). An absence inferred from a failure to process is 24STAGE-P3 obligation 2 in a new "+
				"place: the bytes are the subject, not the attempt.", absurd, gerr)
		}
		if _, lerr := os.Lstat(absurd); lerr != nil {
			t.Errorf("G-STG-l FAILED: the artefact the destruction could not process was UNLINKED anyway "+
				"(%v). An entry removed without its bytes being overwritten is 24STAGE-P2 — the plaintext "+
				"stays on the medium and nothing is left to name; refusing means leaving it there and SAYING "+
				"so.", lerr)
		}

		// ...and the ordinary artefact beside it is still destroyed. EVERY artefact is attempted, including the
		// ones after a failure — the rule this file's ShredStagingDir already states and the one a panic makes
		// impossible to keep. Half a shred reported honestly beats no shred reported honestly, and this half is
		// the mission's actual corpus.
		if b, cerr := os.ReadFile(ordinary); cerr == nil && strings.Contains(string(b), stgCanary) {
			t.Errorf("G-STG-l FAILED: the mission's corpus at %s is STILL READABLE. Whatever the product does "+
				"about the artefact it cannot process, the ordinary one beside it must still be destroyed — "+
				"and at HEAD the destruction never reaches it, because it stopped.", ordinary)
		}
	})

	// ANTI-VACUITY, and it is the half that stops the fix being "refuse anything big". A 512 MiB corpus is the
	// ORDINARY case on this box, not the pathological one: docs/00 §1 is 64 GB with a ~18-20 GB resident model
	// (docs/01 §1), and provision_ingest.go:74 shreds a prior run's COMPLETE ingested corpus at the start of
	// EVERY ingest. A bound that refuses it is 24STAGE-P4's refusal used as an excuse, and it takes the ingest
	// path down with it.
	t.Run("a_large_but_legitimate_artefact_is_still_destroyed_and_reported_clean", func(t *testing.T) {
		dir := t.TempDir()
		big := filepath.Join(dir, "corpus.db")
		stgPlantSparse(t, big, stgLargeSize)
		plantCorpusAt(t, filepath.Join(dir, "corpus.db-wal"))

		serr, escaped, timedOut := stgShredWithin(t, dir, stgShredDeadline)
		if escaped != nil || timedOut {
			t.Fatalf("G-STG-l FAILED (anti-vacuity CONTROL): the shred did not complete over a %d-byte "+
				"artefact (escaped=%v timedOut=%v).", stgLargeSize, escaped, timedOut)
		}
		if serr != nil {
			t.Fatalf("G-STG-l FAILED (anti-vacuity CONTROL): the zeroize REFUSED a large but perfectly "+
				"ordinary corpus: %v (Survived=%v). A bound on the working set is not permission to refuse the "+
				"artefacts the product itself creates.", serr, cryptoshred.Survived(serr))
		}
		if hits := canaryHits(t, dir); len(hits) > 0 {
			t.Fatalf("G-STG-l FAILED (anti-vacuity CONTROL): the zeroize reported the staging directory clean "+
				"and the mission's text is readable in %v. A bounded overwrite that skips what it cannot fit "+
				"in one buffer is a bare os.Remove over the rest.", hits)
		}
	})
}
