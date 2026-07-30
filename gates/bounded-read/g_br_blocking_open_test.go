//go:build gate

// G-BR-e / G-BR-f / G-BR-g — THE READ REACHES ITS ENTRY-TYPE DECISION FOR AN ENTRY WITH NO PEER, AND THE
// SCRATCH TEARDOWN HOLDS FOR AN INVOCATION THAT NEVER RETURNS AT ALL. Reviewer-authored 2026-07-30 against
// OPEN-FINDINGS `24COST-P4` (HIGH, prover pass 45), BEFORE any fix exists. See CONTRACT.md §4 (BR-5, BR-6);
// this file does not restate it.
//
// THE FINDING: `read.go:85` opens with plain `os.Open` — `O_RDONLY`, no `O_NONBLOCK` — and `open(2)` on a
// FIFO BLOCKS until a peer appears. So `f.Stat()` and the `!IsRegular()` refusal at `:96-101` are never
// reached: **the refusal fires for every entry type EXCEPT the one it was written for.** `read.go:58-61`
// cites `ShredCorpusFile` hanging on a fifo as the reason that defence exists — it imported the destruction
// side's CONCLUSION and not its PRECONDITION. `staging_links_unix.go:29` carries the precondition and says
// what it is worth: `destructionOpenFlags = O_NOFOLLOW | O_NONBLOCK`, because `O_NONBLOCK` *"is the
// difference between a refusal and a HANG… an fstat that decides the bound is never reached."*
//
// MEASURED by the prover with a 10 s watchdog: regular file `READ 51 bytes` · directory `REFUSED` ·
// **fifo, no writer `>10s DID NOT RETURN`** · fifo, writer attached `REFUSED`. And on the BOOT PATH:
// `OpenSealed HAS NOT RETURNED after 20s`, leaving `/Volumes/sc-p45boot-a6d574f1` mounted with nobody
// holding a handle.
//
// THE TRAP, NAMED BY THE BUILDER TWICE BEFORE THIS FILE EXISTED (`REPORT-H-p10-3-runner-builder.md` §5):
// **a fifo fixture must attach a writer to get any answer at all, and attaching the writer is what hides the
// defect.** `grep -rl Mkfifo gates/` finds only the two DESTRUCTION units and both of their fixtures do
// exactly that. So the arms here are deliberately asymmetric: **G-BR-e is the NO-PEER arm and it is the
// obligation; G-BR-f attaches the writer and is the control that proves the refusal exists at all.** Without
// -f, -e's red could be read as "this product has no entry-type refusal"; without -e, -f is the green that
// has been available all along.
//
// AND THE BOUND IS IN THE GATE, NOT IN THE RUNNER. `timeout(1)` does not exist on macOS: a target wrapped in
// it exits 127 and the runner reads exit 0 — a suite that NEVER RAN reading as a clean pass, a recorded
// gotcha that has cost this project a whole pass. `gates/zeroize-staging/g_stg_terminates_test.go` solved
// the same problem for the destruction side and its header says why. **A non-return is observed by the gate
// itself or it is not observed.**
package boundedread

import (
	"fmt"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"superconductor/core/dekblob"
	"superconductor/services/inference"
)

// brNoPeerBound is how long a whole-file read of an artefact with no peer may take before the appliance is
// judged to have hung. It is enormous next to any real read (the prover measured 51 bytes returning
// instantly) and small next to launchd's patience, which is infinite.
const brNoPeerBound = 8 * time.Second

// brBoundedCall runs fn with a bound and reports whether it RETURNED AT ALL. `returned == false` is the
// finding; there is nothing to inspect in that case, which is precisely the point — a hang produces no
// error, no exit code, and no diagnosis.
//
// The goroutine is left blocked when it does not return. That is deliberate and it is honest: it is what the
// daemon does, and a fixture that could cancel it would be measuring a call the product does not make.
func brBoundedCall(fn func() error, bound time.Duration) (err error, returned bool) {
	done := make(chan error, 1)
	go func() {
		e, escaped := brCall(fn)
		if escaped != nil {
			e = fmt.Errorf("PANIC: %v", escaped)
		}
		done <- e
	}()
	select {
	case e := <-done:
		return e, true
	case <-time.After(bound):
		return nil, false
	}
}

func brMkfifo(t *testing.T, path string) string {
	t.Helper()
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Fatalf("G-BR-e FIXTURE FAILED: mkfifo %s: %v — this arm cannot plant the entry type it exists to "+
			"vary, so it has measured nothing.", path, err)
	}
	return path
}

// The two sites driven here are both reachable from a gate and they are on DIFFERENT trees, because BR-3's
// ONE HOME is a claim about the class: a fix at `LoadManifest` that leaves `dekblob.Inspect` blocking is a
// second bespoke bound, which BR-3 exists to forbid. One of the two is on the boot path.
type brNoPeerSite struct {
	what string
	site string
	boot bool
	call func(path string) func() error
}

func brNoPeerSites(base string) []brNoPeerSite {
	return []brNoPeerSite{
		{
			what: "the loadout manifest", site: "services/inference/loadout.go:53 (LoadManifest)", boot: true,
			call: func(p string) func() error {
				return func() error { _, err := inference.LoadManifest(p); return err }
			},
		},
		{
			what: "the wrapped-DEK blob", site: "core/dekblob/dekblob.go:127 (Inspect)",
			call: func(p string) func() error {
				return func() error {
					_, _, err := dekblob.Inspect(filepath.Join(base, "corpus.sealed"), p)
					return err
				}
			},
		},
	}
}

// G-BR-e — THE OBLIGATION. An entry with NO PEER must still reach the decision that refuses it.
func TestG_BR_e_AnEntryWithNoPeerStillReachesTheEntryTypeDecision(t *testing.T) {
	base := t.TempDir()

	for i, c := range brNoPeerSites(base) {
		t.Run(strings.ReplaceAll(c.what, " ", "_"), func(t *testing.T) {
			path := brMkfifo(t, filepath.Join(base, fmt.Sprintf("noPeer-%d", i)))

			err, returned := brBoundedCall(c.call(path), brNoPeerBound)

			if !returned {
				bootNote := ""
				if c.boot {
					bootNote = "\n\nAND THIS ONE IS ON THE BOOT PATH, under superd/launchd `KeepAlive`. A hang " +
						"there is WORSE than pass 40's crash loop: no crash, no restart, no exit code, no log " +
						"line, and `docs/00` §5 forbids the terminal an operator would use to find it. The " +
						"appliance is simply never up, and `/v1/status` is never reachable to say so."
				}
				t.Errorf("G-BR-e FAILED (24COST-P4): reading %s at %s DID NOT RETURN within %s.\n\n"+
					"SITE: %s.\n\n"+
					"`os.Open` is `O_RDONLY` with no `O_NONBLOCK`, and `open(2)` on a FIFO blocks until a peer "+
					"appears — so `f.Stat()` never runs and the `!IsRegular()` refusal this read has, and "+
					"names in its own longest paragraph, is UNREACHABLE. **The refusal fires for every entry "+
					"type except the one it was written for.**\n\n"+
					"The product already owns the precondition it needs: "+
					"`services/knowledge/staging_links_unix.go:29` opens with `O_NOFOLLOW | O_NONBLOCK` under "+
					"the comment that `O_NONBLOCK` \"is the difference between a refusal and a HANG… an fstat "+
					"that decides the bound is never reached\". `read.go:58-61` cites THAT function's fifo "+
					"behaviour as the reason its own refusal exists — it imported the conclusion and left the "+
					"precondition behind.\n\n"+
					"A REFUSAL PRESENT IS NOT A REFUSAL REACHED (BR-5). And a hang is a THIRD exit: BR-4's "+
					"`defer`/`recover` covers the unwind, and **a hang unwinds nothing**, so a per-exit "+
					"enumeration is short by the case that is not an exit — `24COST-P1`'s own lesson, one "+
					"round on.%s",
					c.what, path, brNoPeerBound, c.site, bootNote)
				return
			}
			if err == nil {
				t.Errorf("G-BR-e FAILED: reading %s at %s returned NO ERROR over a FIFO. Whatever it read, an "+
					"artefact with no size and no end is not one it may report having read whole.", c.what, path)
				return
			}
			if !strings.Contains(err.Error(), path) {
				t.Errorf("G-BR-e FAILED (the honesty half): %s was refused and the refusal never names the "+
					"artefact: %v.\n\nThe operator cannot remove what they are not told about — the same rule "+
					"`G-BR-a` and `24STAGE-P5`'s refusal already follow.", c.what, err)
			}
		})
	}
}

// G-BR-f — THE CONTROL, AND IT IS THE ONE THE TRAP WOULD HAVE MADE THE WHOLE GATE.
//
// With a writer attached the open completes, `Stat` runs, and the entry-type refusal fires. This arm proves
// the refusal EXISTS, so that G-BR-e's red is unambiguously about it being UNREACHED rather than absent —
// and it forecloses the reading in which the product has no defence here at all. It is also the arm every
// existing fifo fixture in this tree accidentally wrote INSTEAD of G-BR-e.
//
// [AMENDED 2026-07-30 AT ACCEPTANCE — THE REVIEWER'S OWN DEFECT, FOUND BY THE REVIEWER'S OWN MUTANT, and it
// is the third time a gate in this project has been vacuous in the direction its author was not looking.]
//
// THIS ARM ASSERTED `err != nil` AND NOTHING ELSE, AND `err != nil` IS NOT THE PROPERTY. Measured:
// `g-br-f-nothing-asks-what-it-opened` deletes the entry-type refusal outright and this gate STAYED GREEN.
// The reason is one the fixture author (me) did not know and did not check: **`O_NONBLOCK` survives the open
// and reaches the READ.** `read(2)` on an empty non-blocking fifo returns `EAGAIN`, so with the refusal gone
// `io.ReadAll` does not hang and does not succeed — it comes back with *"resource temporarily unavailable"*,
// which is an error, so the assertion passed. **A gate that accepts ANY error accepts the absence of the
// thing it exists to prove exists.** That is `docs/04` #1 wearing a control's badge: a report about a
// refusal standing in for the refusal.
//
// THE REPAIR IS AN EFFECT AND NOT A MESSAGE. Pinning the refusal's prose would swap one proxy for another
// and would pin wording a contract amendment may reword. What the refusal CLAIMS is *"It was NOT read"*, and
// that is observable: a writer puts a known payload into the pipe, and after the call every byte of it must
// still be there. A product that refuses on the entry type consumes NOTHING; a product that reads first
// consumes at least one byte, whatever error it eventually returns. So the assertion is now the claim.
//
// THE RENDEZVOUS IS EXPLICIT AND NOT A RACE. The fixture holds its OWN read fd (opened `O_NONBLOCK`, so it
// returns at once with no peer), which is what lets the writer's blocking `O_WRONLY` open complete BEFORE
// the call under test starts. Without that, "with a writer attached" would be a hope rather than a
// precondition, and this arm's whole job is to be the precondition G-BR-e lacks.
func TestG_BR_f_TheEntryTypeRefusalExistsWhenTheOpenCompletes(t *testing.T) {
	base := t.TempDir()
	path := brMkfifo(t, filepath.Join(base, "withPeer"))

	// The fixture's own reader, held and never read from. It exists so the writer's open below cannot block,
	// and so that the pipe's contents survive the call under test for the census at the end.
	holder, herr := syscall.Open(path, syscall.O_RDONLY|syscall.O_NONBLOCK, 0)
	if herr != nil {
		t.Fatalf("G-BR-f FIXTURE FAILED: could not hold a read end open on %s: %v", path, herr)
	}
	t.Cleanup(func() { _ = syscall.Close(holder) })

	w, werr := syscall.Open(path, syscall.O_WRONLY, 0)
	if werr != nil {
		t.Fatalf("G-BR-f FIXTURE FAILED: could not attach a writer to %s: %v — this arm cannot establish "+
			"that the open completes, so it cannot establish that the refusal exists.", path, werr)
	}
	t.Cleanup(func() { _ = syscall.Close(w) })

	// Well under PIPE_BUF, so the write is atomic and cannot block against the holder never draining it.
	payload := []byte("G-BR-f: sc-fifo-payload-24cost-p4 — every one of these bytes must survive the refusal.")
	if n, wrerr := syscall.Write(w, payload); wrerr != nil || n != len(payload) {
		t.Fatalf("G-BR-f FIXTURE FAILED: wrote %d of %d bytes into %s (%v), so 'the read consumed nothing' "+
			"cannot be observed.", n, len(payload), path, wrerr)
	}

	err, returned := brBoundedCall(func() error {
		_, lerr := inference.LoadManifest(path)
		return lerr
	}, brNoPeerBound)

	if !returned {
		t.Fatalf("G-BR-f FIXTURE FAILED: the read did not return within %s even WITH a writer attached, so "+
			"this arm cannot establish that an entry-type refusal exists and G-BR-e's verdict cannot be "+
			"attributed to the missing peer. That is a different and larger finding than 24COST-P4.",
			brNoPeerBound)
	}
	if err == nil {
		t.Fatalf("G-BR-f FAILED: a FIFO with a writer attached was READ as a whole artefact and returned no "+
			"error. The entry-type refusal the class depends on does not exist, so BR-5 has nothing to make "+
			"reachable.")
	}

	// THE OBLIGATION. The refusal says "It was NOT read", and this is that sentence checked rather than
	// believed. Draining the holder is safe here because the call under test has already returned.
	got := make([]byte, len(payload)+16)
	n, rerr := syscall.Read(holder, got)
	if rerr != nil {
		t.Fatalf("G-BR-f FIXTURE FAILED: could not read the pipe back (%v), so what the call consumed cannot "+
			"be established.", rerr)
	}
	if n != len(payload) || string(got[:n]) != string(payload) {
		t.Errorf("G-BR-f FAILED: the refusal came back (%v) — and %d of the %d bytes in the pipe had already "+
			"been CONSUMED.\n\n"+
			"An entry-type refusal is decided on the `fstat` of the open descriptor and reads nothing. A "+
			"product that reaches `io.ReadAll` first and reports whatever that fails with has no entry-type "+
			"refusal — it has an error, and `err != nil` is not the property.\n\n"+
			"THIS ASSERTION EXISTS BECAUSE THIS GATE WAS VACUOUS WITHOUT IT (measured at acceptance, "+
			"2026-07-30): `O_NONBLOCK` reaches the READ, an empty non-blocking fifo gives `EAGAIN`, and the "+
			"old `err != nil` check passed with the refusal deleted outright. G-BR-e's finding is that a "+
			"defence PRESENT was never REACHED; that claim means nothing unless something establishes the "+
			"defence is present, and this is the something.",
			err, len(payload)-n, len(payload))
		return
	}
	t.Logf("G-BR-f: the refusal exists, is legible, and consumed none of the %d bytes in the pipe: %v",
		len(payload), err)
}

// G-BR-g — THE THIRD EXIT: the teardown must hold for an invocation that NEVER RETURNS.
//
// BR-4 was frozen against the UNWINDING exit and its gate (`G-BR-c`) recovers a panic and then censuses. A
// hang recovers nothing and reaches no `defer`, so the enumeration BR-4 describes is short by exactly one
// case — and it is the case the prover measured on the boot path, where the appliance is not merely down but
// down while holding a RAM disk nobody can find.
//
// THE CENSUS IS THE OBSERVATION AND THE SWEEP IS THE CLEANUP, in that order, as `G-BR-c` established.
func TestG_BR_g_ANonReturningOpenLeavesNoMountedVolume(t *testing.T) {
	const missionID = "gbrgprobe" // its own id: a census that cannot tell another gate's scratch from a leak is noise
	base := t.TempDir()
	sealedPath := brMkfifo(t, filepath.Join(base, "corpus.sealed"))

	t.Cleanup(func() { brSweep(t, missionID) })

	if before := brVolumeCensus(missionID); len(before) != 0 {
		t.Fatalf("G-BR-g FIXTURE FAILED: %v was already mounted before this gate ran, so nothing observed "+
			"after the call can be attributed to it.", before)
	}

	_, returned := brBoundedCall(func() error {
		err, escaped := brOpenSealedSafely(sealedPath, missionID)
		if escaped != nil {
			return fmt.Errorf("PANIC: %v", escaped)
		}
		return err
	}, 20*time.Second)

	after := brVolumeCensus(missionID)

	if !returned && len(after) > 0 {
		t.Errorf("G-BR-g FAILED (24COST-P4, the third exit): `OpenSealed` DID NOT RETURN over a sealed path "+
			"with no peer, and it left %v mounted with nobody holding a handle.\n\n"+
			"The RAM scratch is mounted BEFORE the ciphertext is read, and `detachOnFailure()` is joined into "+
			"every RETURN-based refusal. A hang takes none of them: it does not return, it does not unwind, "+
			"and no `defer` in the call ever runs. `24ZERO-P3` fix property 3 — no `sc-*` volume left mounted "+
			"that nobody holds a handle to — is stated per-EXIT, and this is not an exit.\n\n"+
			"On the boot path under launchd `KeepAlive` the device stays mounted for as long as the box is "+
			"up, and the operator has no terminal (`docs/00` §5) to find it with.", after)
		return
	}
	if !returned {
		t.Errorf("G-BR-g FAILED (24COST-P4): `OpenSealed` DID NOT RETURN over a sealed path with no peer. "+
			"No volume leaked — the teardown half holds — but the appliance is hung on the BOOT PATH with no "+
			"crash, no restart and no diagnosis. BR-5 is what closes this; BR-6 is what makes it safe when "+
			"something else reaches it.")
		return
	}
	if len(after) > 0 {
		t.Errorf("G-BR-g FAILED (BR-6): the call RETURNED and still left %v mounted. Whatever exit a refusal "+
			"takes, the scratch is detached on the way out.", after)
	}
}
