package main

import (
	"log"
	"os"
)

// exitSealFailed is what an appliance that served a mission and could not put it away exits with
// (OPEN-FINDINGS 24SPILL-P39 (P-c), gates/seal-space/CONTRACT.md §2 P2 and §3.6).
//
// ⚠️ NOT 1, AND THE DISTINCTION IS THE POINT. 1 is what log.Fatalf gives every refusal to BOOT — a box that
// never served, whose mission is untouched and whose remedy is named in the refusal it printed. This is the
// other event: a box that served a whole mission and could not seal it at the end. A supervisor may restart
// the first; restarting the second into the same full volume repeats the shutdown that just failed.
const exitSealFailed = 3

// exitStoreLocked is what a second `scd` against an already-open store exits with (hardening arc
// STEP 1, the single-instance store lock — OPEN-FINDINGS "single-instance store lock", HIGH).
//
// ⚠️ NOT 1, for the same reason exitSealFailed is not 1: this IS a boot refusal (the store was never
// opened, nothing served), so log.Fatalf's ordinary exit 1 would even be defensible — but a
// supervisor that cannot tell "lock contention against a live sibling" apart from "this box's boot
// sequence is broken" has no way to know retrying is futile rather than merely unlucky. A DISTINCT
// code lets whatever reaps this process (superd, an operator's own shell) recognise the specific
// shape and choose not to hot-loop a restart against a store another process is legitimately serving.
const exitStoreLocked = 4

// shutdownVerdict is what this process learned at its own shutdown, and it exists because there was nowhere
// for that to go: `cmd/scd/main.go` closed the sealed store as `defer func() { _ = sealed.Close() }()`, so
// every sentence 24SPILL-P24, -P25, -P27, -P28, -P36 and -P37 spent six rounds composing — joined at the
// bottom of Seal rather than returned early SO THAT THE OPERATOR IS TOLD ALL OF IT — went to `_`. Measured
// by prover pass 107 on the built binary with the volume full: not one line on stderr, exit code 0.
//
// ⭐ TWO DELIVERIES, NOT ONE, AND THEY ARE INDEPENDENT. The stderr line is for the operator and for the
// diagnostics file superd hands its children (24OPLOG-P1); the exit status is for whatever reaps this
// process. A fix that printed and exited 0 would be invisible to a supervisor, and one that exited non-zero
// and printed nothing would tell nobody why — so G-SPC-b asserts them separately and so does this type.
//
// ⚠️ THIS IS NOT 24OPLOG-P1. That row is a channel wired to /dev/null behind log.Printf; this is upstream of
// any channel — nothing was put into one at all, and fixing that row leaves this silent.
type shutdownVerdict struct {
	// failed is set by the deferred close: the mission's seal reported something.
	failed bool
	// normal is set by the last statement of main. Deferred functions also run while a panic unwinds, and
	// os.Exit taken there would swallow the panic's own report — turning a crash into a quiet status, which
	// is this finding's shape arriving by the other door.
	normal bool
}

// sealReported takes the value main used to discard. It is called with the result of SealedStore.Close
// whichever way that went, so the clean path stays clean: a nil error prints nothing and changes no status,
// which is the half of §2 P2 that makes the other half mean anything — an appliance that announces at every
// shutdown has told the operator nothing.
func (v *shutdownVerdict) sealReported(missionID, storePath string, err error) {
	if err == nil {
		return
	}
	v.failed = true
	// One line for the fact and the consequence, then the whole joined report. It names the exit status in
	// the text as well as setting it, because an operator reading a log has no other way to know that the
	// status they are about to see is this event and not a crash.
	log.Printf("scd: THE SHUTDOWN SEAL OF MISSION %q REPORTED A FAILURE, and this process is exiting %d "+
		"rather than 0 so that a supervisor can tell this shutdown from a clean one (24SPILL-P39). The "+
		"sealed store is %s and everything the seal had to say about it follows:\n%v",
		missionID, exitSealFailed, storePath, err)
}

// exit is registered as the FIRST defer in main so that it runs LAST. os.Exit does not run deferred
// functions, so an exit taken from inside one must be the final defer to run — and the only way to
// guarantee that against a main that grows another defer next round is to sit at the bottom of the stack.
func (v *shutdownVerdict) exit() {
	if !v.normal || !v.failed {
		return
	}
	os.Exit(exitSealFailed)
}
