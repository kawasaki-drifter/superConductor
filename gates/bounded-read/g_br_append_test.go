//go:build gate

// G-BR-j — THE OPEN THAT BLOCKS IS NOT ALWAYS A READ. Reviewer-authored 2026-07-30 at `24COST-P7`'s
// acceptance. See CONTRACT.md §5 (BR-7) and change log #6; this file does not restate them.
//
// WHY THIS GATE ARRIVES AT AN ACCEPTANCE RATHER THAN BEFORE THE FIX, SAID PLAINLY BECAUSE IT IS THE ONE
// RULE THIS ROLE EXISTS TO FOLLOW. `docs/03` §4 freezes a unit's gates once its code exists, and admits a
// new one at acceptance only where the acceptance exposed a hole in the protocol. It did, and the builder
// is the one who exposed it: **`H-r14-5` — `OpenAppend`'s refusal has no anti-vacuity arm that any gate can
// run.** Both callers are `package main`, his four-arm probe is deleted, and `flight.jsonl` is opened on the
// BOOT path — so if that refusal is wrong the appliance does not come up and nothing in this tree says so.
// BR-7 has covered the append since it was frozen; what was missing was never the obligation, it was an
// OBSERVER.
//
// AND THE RISK IN WRITING IT NOW IS NAMED RATHER THAN WAVED AT: the reviewer has read `open.go` by this
// point in the pass, and a gate written after reading the implementation is the disease `docs/03` §4 exists
// to prevent. So this gate is built from three things that all predate the implementation — BR-7's frozen
// sentence, the row, and the reviewer's OWN pre-fix measurement:
//
//	MEASURED (reviewer, 2026-07-30, Darwin 25.5, 3 s watchdog):
//	  os.OpenFile(<fifo>, O_CREATE|O_APPEND|O_WRONLY, 0600), no reader  ->  DID NOT RETURN within 3s
//
// It asserts no error text, no flag, no constant, no call shape and no function that BR-7 did not already
// name. Every assertion below is an EFFECT: did the call come back, did the audit line land in a stranger's
// pipe, and does an ordinary log still work.
//
// THE HALF THIS STILL CANNOT SEE, so that nobody reads it as more than it is: that `cmd/superd/main.go` and
// `cmd/scd/main.go` actually CALL this function. They are `package main` and no gate in this tree can
// import them. A grep would be a proxy over source text, which is the reviewer's own recorded failure mode
// (`REVIEW-24COST-P7-gate.md` §4, and the import-check that went green over a regression). That half stays
// where the builder put it — `H-r14-5`, carried by BR-3, owed to `gates/D0`'s or `gates/superd`'s harness.
package boundedread

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"superconductor/core/artefact"
)

// G-BR-j — THE OBLIGATION AND ITS ANTI-VACUITY ARM, in one gate, because the whole point of the append side
// is that the two constrain each other: a refusal that bricked the boot log would be worse than the hang it
// replaced.
func TestG_BR_j_TheAppendOpenReachesItsEntryTypeDecisionAndTheLogStillWorks(t *testing.T) {
	// ARM 1 — AN ENTRY WITH NO PEER. This is the reviewer's own measurement, turned into a gate. An
	// `O_WRONLY` open of a fifo with no reader waits exactly as an `O_RDONLY` open with no writer does, and
	// this one waits on the boot path with nobody to notice (`docs/00` §5).
	t.Run("a_fifo_with_no_reader_does_not_wedge_the_boot_log", func(t *testing.T) {
		path := brMkfifo(t, filepath.Join(t.TempDir(), "flight.jsonl"))

		err, returned := brBoundedCall(func() error {
			f, e := artefact.OpenAppend(path, 0o600)
			if f != nil {
				_ = f.Close()
			}
			return e
		}, brNoPeerBound)

		if !returned {
			t.Errorf("G-BR-j FAILED (24COST-P7, BR-7): opening the append log at %s DID NOT RETURN within %s "+
				"with a FIFO planted at its name and no reader attached.\n\n"+
				"MEASURED before this gate existed, 3 s watchdog: `os.OpenFile(<fifo>, "+
				"O_CREATE|O_APPEND|O_WRONLY, 0600)` with no reader DID NOT RETURN. `open(2)` on a fifo blocks "+
				"in BOTH directions and it does not care which way the bytes were going to go.\n\n"+
				"THIS IS THE BOOT PATH. `cmd/superd/main.go` opens `flight.jsonl` before there is a daemon to "+
				"report anything, and under launchd `KeepAlive` a hang is no crash, no restart, no exit code "+
				"and no log line — the appliance is simply never up, and `/v1/status` is never reachable to "+
				"say so.", path, brNoPeerBound)
			return
		}
		if err == nil {
			t.Errorf("G-BR-j FAILED: the append log at %s was a FIFO and the open reported SUCCESS. An entry "+
				"with no size and no end is not somewhere an audit trail can be written.", path)
		}
	})

	// ARM 2 — THE DECISION, NOT THE FLAG. This is the arm that makes arm 1 mean something, and it is the
	// append side of exactly what `G-BR-i` measures on the read side: a fifo WITH a peer opens perfectly
	// well under a non-blocking open. Making the open return is not the same as deciding what it opened.
	//
	// The observation is an EFFECT and it is the operator's own: **did the appliance's audit trail land in
	// somebody else's pipe.** The gate does what the caller does — if the open hands back a descriptor, it
	// writes the line — and then asks the pipe's own reader what arrived.
	t.Run("a_fifo_with_a_reader_is_refused_and_the_audit_line_does_not_land_in_it", func(t *testing.T) {
		path := brMkfifo(t, filepath.Join(t.TempDir(), "flight.jsonl"))

		// The rendezvous is explicit and not a race: the reader is opened non-blocking and held for the
		// whole call, so the product's own open cannot be the one that waits.
		reader, rerr := syscall.Open(path, syscall.O_RDONLY|syscall.O_NONBLOCK, 0)
		if rerr != nil {
			t.Fatalf("G-BR-j FIXTURE FAILED: could not hold a read end open on %s: %v", path, rerr)
		}
		t.Cleanup(func() { _ = syscall.Close(reader) })

		line := []byte(`{"event":"G-BR-j","note":"this line must never reach a stranger's pipe"}` + "\n")
		err, returned := brBoundedCall(func() error {
			f, e := artefact.OpenAppend(path, 0o600)
			if f != nil {
				_, _ = f.Write(line)
				_ = f.Close()
			}
			return e
		}, brNoPeerBound)

		if !returned {
			t.Errorf("G-BR-j FAILED: opening the append log at %s DID NOT RETURN within %s with a reader "+
				"attached to the FIFO.", path, brNoPeerBound)
			return
		}
		if err == nil {
			t.Errorf("G-BR-j FAILED: the append log at %s was a FIFO WITH A READER and the open reported "+
				"SUCCESS. A non-blocking open is a PRECONDITION of the entry-type decision, not the decision: "+
				"it makes the question askable and it does not ask it.", path)
		}

		// THE EFFECT. Whatever the call reported, nothing may have been written into the stranger's pipe.
		got := make([]byte, len(line)+16)
		n, readErr := syscall.Read(reader, got)
		if readErr == nil && n > 0 {
			t.Errorf("G-BR-j FAILED: %d bytes of the appliance's audit line arrived in a pipe it does not "+
				"own:\n  %q\n\n"+
				"An audit trail written into somebody else's pipe is not an audit trail — it is a disclosure "+
				"of what the appliance is doing to whoever planted the entry, and a log the operator will "+
				"never find. The refusal is the entry-type DECISION on the descriptor; the flag only makes it "+
				"reachable.", n, string(got[:n]))
		}
	})

	// ARM 3 — ANTI-VACUITY, AND IT IS THE HALF WITH THE BOOT PATH BEHIND IT. **A rule that refuses
	// everything passes "refuses a FIFO."** Sites carrying this call are `flight.jsonl` and `scd`'s audit
	// line; a refusal that caught them would not degrade the appliance, it would stop it coming up — which
	// is `24STAGE-P4`'s refusal-used-as-an-excuse arriving on the append side.
	t.Run("an_ordinary_log_is_created_appended_and_never_truncated", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "flight.jsonl")

		first := []byte(`{"event":"boot"}` + "\n")
		f, err := artefact.OpenAppend(path, 0o600)
		if err != nil {
			t.Fatalf("G-BR-j FAILED (anti-vacuity CONTROL): the append log at %s could not be CREATED: %v.\n\n"+
				"This open is on the boot path. A bound achieved by refusing the appliance's own log does not "+
				"degrade it, it stops it starting.", path, err)
		}
		if _, werr := f.Write(first); werr != nil {
			t.Fatalf("G-BR-j FAILED (anti-vacuity CONTROL): writing the first line failed: %v", werr)
		}
		if cerr := f.Close(); cerr != nil {
			t.Fatalf("G-BR-j FIXTURE FAILED: close: %v", cerr)
		}

		second := []byte(`{"event":"reopen"}` + "\n")
		f2, err2 := artefact.OpenAppend(path, 0o600)
		if err2 != nil {
			t.Fatalf("G-BR-j FAILED (anti-vacuity CONTROL): the EXISTING append log at %s was refused on "+
				"reopen: %v.", path, err2)
		}
		if _, werr := f2.Write(second); werr != nil {
			t.Fatalf("G-BR-j FAILED (anti-vacuity CONTROL): appending to the existing log failed: %v", werr)
		}
		if cerr := f2.Close(); cerr != nil {
			t.Fatalf("G-BR-j FIXTURE FAILED: close: %v", cerr)
		}

		// APPEND, not truncate. An audit trail that starts again on every boot is not an audit trail, and
		// `O_APPEND` is the log's own property — the entry-type decision has no business touching it.
		body, berr := os.ReadFile(path)
		if berr != nil {
			t.Fatalf("G-BR-j FIXTURE FAILED: reading %s back: %v", path, berr)
		}
		if want := string(first) + string(second); string(body) != want {
			t.Errorf("G-BR-j FAILED (anti-vacuity CONTROL): the log holds\n  %q\nand the two lines written to "+
				"it were\n  %q\n\nA reopen that TRUNCATES the audit trail destroys the record of the boot "+
				"before the one being diagnosed, and it does it silently.", string(body), want)
		}
	})
}
