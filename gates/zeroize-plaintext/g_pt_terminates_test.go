//go:build gate

// G-PT-l — THE DESTRUCTION TERMINATES AT EVERY ENTRY POINT. Reviewer-authored 2026-07-30 at the 24STAGE-P6
// acceptance, closing the builder's hole `H-p6-1`. See CONTRACT.md §7.
//
// GREEN AT AUTHORING, deliberately, and that is what it is for. `docs/03` §4 permits adding a gate at
// acceptance exactly when the acceptance exposes a hole in the protocol, and this is the second time that
// clause has been used for the same shape at a different entry point: `G-STG-k` was authored green in the
// other unit for the builder's `H-p3-2`, and the change log there records why.
//
// WHAT THE BUILDER MEASURED AND HANDED OVER (REPORT-24STAGE-P6-builder.md §5, at HEAD, before it changed a
// character of product code):
//
//	ShredCorpusFile over a FIFO at <staging>/corpus.db.staging   ->   HAS NOT RETURNED after 8s
//
// `G-STG-k` gates precisely this hang — IN THE TRAVERSAL. `ShredCorpusFile` performs no traversal, so the ONE
// IRREVERSIBLE ACT IN THE PRODUCT hung forever, with no timeout, context or deadline anywhere on the path, over
// an entry planted at a FIXED PREDICTABLE NAME by anyone able to write the operator-supplied staging directory.
// `provision_ingest.go:74` runs that helper at the start of EVERY ingest, so `/v1/provision/ingest` never
// answers; at boot the same helper is reached before the daemon binds, so the appliance never serves and
// `KeepAlive` cannot tell a wedged process from a working one.
//
// IT IS THE SEVENTH ROTATION OF ONE DIAGNOSIS AND IT IS THE ROW'S OWN SENTENCE: a bound in the TRAVERSAL does
// not travel to the DESTRUCTION. The property became true as a SIDE EFFECT of obligation 12 — `O_NONBLOCK` is
// what turns the block into `ENXIO`, and `descriptorRefusal`'s first clause is what refuses the object once it
// does open — which is exactly the state `24STAGE-P5` §5 says no fix may be left in: a property that is only
// true by accident is one commit from being false again, and the flag it rests on looks like a performance
// preference to anyone who did not read the measurement.
//
// THE BOUND IS IN THE GATE, not in the product. This test runs the destruction on a goroutine and gives up on
// it, so a regression FAILS in fifteen seconds instead of hanging the exam — `mutants.sh` has no timeout and
// there is no `timeout(1)` on macOS. The builder cannot write this gate; it is under gates/.
//
// THE THIRD ARM IS THE ONE THAT SEPARATES THE TWO DECISIONS, and it is the builder's suggestion: a fifo WITH A
// READER opens successfully, so the open cannot refuse it and only the `fstat` on the descriptor can. Without it
// this gate would observe `O_NONBLOCK` twice and obligation 12's entry-type clause never.
package zeroizeplaintext

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"superconductor/services/knowledge"
)

// ptShredBound is generous on purpose: the property is TERMINATION, not speed. The measured defect was
// infinite (8 s and counting on a 40-byte directory), so no legitimate implementation is near this.
const ptShredBound = 15 * time.Second

// ptShredCorpusWithin runs the destruction on a goroutine and reports whether it came back at all. A panic is
// caught and returned rather than allowed to take the process down, because `24STAGE-P5` measured this exact
// path panicking with no `recover()` anywhere above it.
func ptShredCorpusWithin(path string, d time.Duration) (verdict error, escaped any, timedOut bool) {
	done := make(chan struct{})
	go func() {
		defer func() {
			if r := recover(); r != nil {
				escaped = r
			}
			close(done)
		}()
		verdict = knowledge.ShredCorpusFile(path)
	}()
	select {
	case <-done:
		return verdict, escaped, false
	case <-time.After(d):
		return nil, nil, true
	}
}

// ptlAssertRefusedAndLeftAlone is obligation 13 in one place: the entry came back, it was NOT reported clean,
// the refusal NAMES it, and it is STILL THERE. The last of those is the half that is easy to lose — an entry
// the destruction may not overwrite is one it may not unlink, and a fifo removed without being overwritten is
// 24STAGE-P2's shape applied to something that was never the mission's plaintext in the first place.
func ptlAssertRefusedAndLeftAlone(t *testing.T, entry, how string, verdict error, timedOut bool) {
	t.Helper()
	if timedOut {
		t.Fatalf("G-PT-l FAILED (H-p6-1): ShredCorpusFile(%s) HAS NOT RETURNED after %s, and it is not going "+
			"to — %s.\n\n"+
			"The destruction opens each artefact O_WRONLY to overwrite it, and open(2) O_WRONLY on a named "+
			"pipe with NO READER BLOCKS UNTIL ONE ARRIVES. There is no timeout, no context and no deadline "+
			"anywhere on this path, so the ONE IRREVERSIBLE ACT IN THE PRODUCT hangs forever over an entry it "+
			"must refuse: POST /v1/provision/ingest never answers (provision_ingest.go:74 runs this helper at "+
			"the start of EVERY ingest), /v1/operator/zeroize never answers, and at boot the same helper is "+
			"reached before the daemon binds — so the appliance never serves and launchd's KeepAlive cannot "+
			"tell a wedged process from a working one.\n\n"+
			"MEASURED by the builder at 2b80fce (REPORT-24STAGE-P6-builder.md §5): HAS NOT RETURNED after 8s, "+
			"at the exact name provision_ingest.go constructs. The planter needs no token — only the ability "+
			"to write the directory the operator gave the appliance.", entry, ptShredBound, how)
	}
	if verdict == nil {
		t.Errorf("G-PT-l FAILED: the destruction reported the path CLEAN (nil) with %s still at %s. Every "+
			"production caller treats nil as \"the plaintext is gone\": provision_ingest.go proceeds with the "+
			"ingest, sealed_open.go completes the reopen, and the boot sweep prints nothing at all. \"There is "+
			"something here I could not handle\" is never \"it is gone\".", how, entry)
	} else if !strings.Contains(verdict.Error(), entry) && !strings.Contains(verdict.Error(), filepath.Base(entry)) {
		t.Errorf("G-PT-l FAILED: the refusal does not name the entry it declined (%v). The operator's remedy is "+
			"to go and look at that path and take it out; a refusal they cannot act on is a 500 with no "+
			"instruction in it (gates/zeroize-shred/CONTRACT.md Forbidden #4).", verdict)
	}
	if _, serr := os.Lstat(entry); serr != nil {
		t.Errorf("G-PT-l FAILED: the entry the destruction refused was REMOVED anyway (%v). An artefact it may "+
			"not overwrite is one it may not unlink — and this one it never even opened, so removing it is a "+
			"write to the operator's directory performed on the strength of a question nobody answered.", serr)
	}
}

func TestGPTl_TheDestructionTerminatesOverAnUnopenableEntry(t *testing.T) {
	// ---- OBLIGATION 13: a pipe with NO READER at the artefact's own name ---------------------------------
	//
	// The name is `<staging>/corpus.db.staging`, constructed exactly as provision_ingest.go does. This is the
	// arm the builder measured hanging.
	t.Run("a_pipe_with_no_reader_at_the_artefacts_own_name_is_refused_not_waited_on", func(t *testing.T) {
		staging := t.TempDir()
		entry := filepath.Join(staging, "corpus.db.staging")
		if err := syscall.Mkfifo(entry, 0o600); err != nil {
			t.Skipf("G-PT-l: this host cannot create a named pipe (%v) — the property is real; this host "+
				"cannot express it.", err)
		}

		verdict, escaped, timedOut := ptShredCorpusWithin(entry, ptShredBound)
		if escaped != nil {
			t.Fatalf("G-PT-l FAILED: the destruction PANICKED over a named pipe: %v. A panic on the "+
				"irreversible path takes scd down before it binds (24STAGE-P5, measured: permanent KeepAlive "+
				"crash loop) and the operator gets a bare EOF.", escaped)
		}
		ptlAssertRefusedAndLeftAlone(t, entry, "a named pipe with no reader", verdict, timedOut)
	})

	// ---- OBLIGATION 13 at a SIDECAR name, with the mission's corpus beside it ----------------------------
	//
	// shredDBFiles walks FOUR fixed paths per call, so a caller that names one artefact hands four names to the
	// destruction — and a hang at ANY of them hangs the whole call. The corpus at the main name is the
	// anti-vacuity half IN THE SAME CALL: whatever the destruction does about the pipe, the mission's own
	// plaintext beside it must still be destroyed. Half a shred reported honestly beats no shred reported
	// honestly, and this half is mission plaintext.
	t.Run("a_pipe_at_a_sidecar_name_does_not_hang_the_call_and_the_corpus_beside_it_is_still_destroyed", func(t *testing.T) {
		staging := t.TempDir()
		corpus := filepath.Join(staging, "corpus.db")
		if err := os.WriteFile(corpus, []byte("sqlite pages\x00"+ptCostCanary+"\x00more pages"), 0o600); err != nil {
			t.Fatal(err)
		}
		wal := corpus + "-wal"
		if err := syscall.Mkfifo(wal, 0o600); err != nil {
			t.Skipf("G-PT-l: this host cannot create a named pipe (%v).", err)
		}

		verdict, escaped, timedOut := ptShredCorpusWithin(corpus, ptShredBound)
		if escaped != nil {
			t.Fatalf("G-PT-l FAILED: the destruction PANICKED: %v.", escaped)
		}
		ptlAssertRefusedAndLeftAlone(t, wal, "a named pipe with no reader at the -wal SIDECAR name", verdict, timedOut)

		if b, rerr := os.ReadFile(corpus); rerr == nil && strings.Contains(string(b), ptCostCanary) {
			t.Errorf("G-PT-l FAILED (anti-vacuity): the mission's corpus at %s is STILL READABLE. Whatever the "+
				"destruction does about an entry it cannot open, the ordinary artefact beside it must still be "+
				"destroyed — every path is attempted, including the ones after a failure.", corpus)
		}
	})

	// ---- THE ARM THAT SEPARATES THE TWO DECISIONS: a pipe WITH a reader ----------------------------------
	//
	// This one OPENS. `O_NONBLOCK` cannot refuse it and neither can `O_NOFOLLOW` — there is nothing to follow —
	// so the ONLY thing that can is the `fstat` on the descriptor the overwrite would use, which is obligation
	// 12's entry-type clause. Without this arm the gate would observe the open flag twice and that clause never.
	// It is also the naturally occurring case: a reader is whatever the operator left running.
	t.Run("a_pipe_with_a_reader_opens_and_is_refused_on_the_descriptor", func(t *testing.T) {
		staging := t.TempDir()
		entry := filepath.Join(staging, "corpus.db.staging")
		if err := syscall.Mkfifo(entry, 0o600); err != nil {
			t.Skipf("G-PT-l: this host cannot create a named pipe (%v).", err)
		}

		// O_RDONLY|O_NONBLOCK opens the read end without blocking, and holding it open is what makes the
		// destruction's own O_WRONLY open SUCCEED. The fixture asserts that, because if the write end still
		// failed to open, this arm would silently be a duplicate of the first.
		reader, rerr := os.OpenFile(entry, os.O_RDONLY|syscall.O_NONBLOCK, 0)
		if rerr != nil {
			t.Skipf("G-PT-l: could not hold the read end of the pipe open (%v).", rerr)
		}
		defer func() { _ = reader.Close() }()
		probe, perr := os.OpenFile(entry, os.O_WRONLY|syscall.O_NONBLOCK, 0)
		if perr != nil {
			t.Skipf("G-PT-l: with a reader held open, the write end still would not open (%v) — this arm "+
				"cannot express the property on this host.", perr)
		}
		_ = probe.Close()

		verdict, escaped, timedOut := ptShredCorpusWithin(entry, ptShredBound)
		if escaped != nil {
			t.Fatalf("G-PT-l FAILED: the destruction PANICKED over a pipe it could open: %v.", escaped)
		}
		ptlAssertRefusedAndLeftAlone(t, entry, "a named pipe WITH a reader (the open succeeds)", verdict, timedOut)
	})

	// ---- ANTI-VACUITY, and it is the half that makes all three arms mean something ------------------------
	//
	// A destruction that refuses everything terminates beautifully. The ordinary in-bound corpus and its
	// sidecars, at the exact paths the product constructs, must still be destroyed and still report nil.
	t.Run("an_ordinary_corpus_and_every_sidecar_are_still_destroyed_and_reported_clean", func(t *testing.T) {
		staging := t.TempDir()
		corpus := filepath.Join(staging, "corpus.db")
		paths := []string{corpus, corpus + "-wal", corpus + "-shm", corpus + "-journal"}
		for _, p := range paths {
			if err := os.WriteFile(p, []byte("sqlite pages\x00"+ptCostCanary+"\x00"+filepath.Base(p)), 0o600); err != nil {
				t.Fatal(err)
			}
		}

		verdict, escaped, timedOut := ptShredCorpusWithin(corpus, ptShredBound)
		if escaped != nil || timedOut {
			t.Fatalf("G-PT-l FAILED (anti-vacuity CONTROL): the destruction did not complete over an ORDINARY "+
				"corpus (panic %v, timed out %v).", escaped, timedOut)
		}
		if verdict != nil {
			t.Fatalf("G-PT-l FAILED (anti-vacuity CONTROL): the destruction REFUSED an ordinary in-bound "+
				"corpus and its sidecars: %v. A destruction that refuses everything terminates perfectly and "+
				"bricks provision_ingest.go:74, which shreds a prior run's COMPLETE ingested corpus at the "+
				"start of every ingest.", verdict)
		}
		for _, p := range paths {
			if _, serr := os.Lstat(p); serr == nil {
				t.Errorf("G-PT-l FAILED (anti-vacuity CONTROL): %s is still there after the shred.", p)
			}
		}
	})
}
