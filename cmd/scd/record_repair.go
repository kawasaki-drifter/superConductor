package main

// THE OPERATOR'S WAY BACK FROM A RECORD FAULT, AND THE ONE LINE THAT DELIVERS IT.
//
// OPEN-FINDINGS 24REC-P15, gated by gates/record-fault-performable-act. The appliance publishes a record
// fault on two channels and names two acts — restore the record, then restart — and until this file THE
// FIRST OF THEM HAD NO MEANS. docs/00 §5 is "no terminal, ever"; no route in docs/07 §3's table writes the
// record anchor; the only repair flag this binary had targets a sealed store's commitment artefact; there is
// no backup or export facility anywhere in the product; and L5.6's Repair button is not built. An operator
// holding only what the appliance said could not get their mission back.
//
// ⭐⭐ AN ACT THE APPLIANCE NAMES AS THE WAY BACK MUST BE AN ACT THE APPLIANCE ITSELF GIVES A MEANS TO
// PERFORM — AND THE MEANS MUST BE ON THE CHANNEL THAT NAMES IT.
//
// WHY IT IS A COMMAND LINE. gates/seal-repair/CONTRACT.md §3.5 froze this shape for the fault one artefact
// over and cmd/scd/repair.go ships it: exactly one machine-readable line carrying a complete, absolute,
// non-interactive command, exiting 0 when the repair is done and non-zero when it cannot be. An operator can
// run it at the box today and a Track-B L5.6 Repair button can execute it unchanged tomorrow, which is why
// it is a command and not a sentence. gates/record-fault-performable-act/CONTRACT.md §5 requires the same
// shape here and records why a served route was not chosen: docs/07 §3's endpoint table is the frozen wire.
//
// WHY THE BOX COMPOSES THE LINE AND THE LIBRARY DOES NOT. services/knowledge knows the record and nothing
// else — not which binary is running, not where this box's store lives, not whether this mission is sealed.
// Those are this process's own flags, which is the same division repair.go already draws.
//
// ⚠️ AND IT IS NAMED ONLY WHERE IT CAN BE PERFORMED. A sealed mission's store.db is CIPHERTEXT and its
// anchor is authenticated with the mission's own key, so the command below would be a marker over something
// that cannot run — which is worse than silence, because it also tells the operator the box had an answer
// (gates/record-fault-performable-act §5, §7.1). On a sealed mission the channels say which configuration
// they are in, WITHOUT the marker, exactly as nameRepairAct does when it cannot compose its line.

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"superconductor/services/knowledge"
)

// repairRecordFlagName is the flag main registers and the flag the act line carries. ONE spelling, for
// repairFlagName's reason: a refusal that names a flag the binary does not have is a brick with a sentence
// in front of it.
const repairRecordFlagName = "repair-record-anchor"

// recordRepairActLine composes the command. ABSOLUTE and SHELL-QUOTED throughout, because §5 requires it to
// run as printed from any working directory and an operator at a recovery surface has no shell state to
// bring — and because the appliance's own working directory is not a thing they can see.
//
// IT CARRIES NOTHING BUT THE STORE. No -run-dir, no mission id, no staging directory: the act names the file
// outright and adjudicates it, so every other flag this box was started with is irrelevant to it. ⭐ AND IT
// CARRIES NO COUNT. The value the appliance lost is the one thing nobody in this state has, so an act that
// asked for it would be the finding wearing a command line (§7.2); it is derived from the record and
// authenticated against the anchor by the invocation itself.
func recordRepairActLine(storePath string) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("this process cannot name its own binary: %w", err)
	}
	absExe, err := filepath.Abs(exe)
	if err != nil {
		return "", fmt.Errorf("absolute path of %q: %w", exe, err)
	}
	absStore, err := filepath.Abs(storePath)
	if err != nil {
		return "", fmt.Errorf("absolute path of this box's store %q: %w", storePath, err)
	}
	return shellQuote(absExe) + " -" + repairRecordFlagName + " " + shellQuote(absStore), nil
}

// recordRepairSentence is what BOTH channels that name the remedy add to it: the means for the act they
// name. It is one function so that the two cannot drift — this arc has now corrected the same sentence at
// one site and found the other one still saying the old thing four times over, and the property is the
// QUANTIFIER and not the site (24REC-P12).
//
// ⭐ IT SAYS WHAT THIS APPLIANCE DID AND WHAT THE ACT WILL DO — NEVER WHAT THE RECORD TURNED OUT TO BE. It is
// composed identically for every member of the published set, so anything it asserted about the trail would
// be false for one of them (24REC-P12, gates/record-fault-readers §4). The act itself adjudicates and says
// which state it met, on its own output and in its exit status.
//
// ⚠️ IT DOES NOT READ THE PUBLISHED FAULT. Composing from `recordFault` would make this a reader of that
// state and put an ungraded composer into gates/record-fault-readers G-RFR-a's census; it would also make
// the two channels ask different questions, since the 503 holds the fault's TEXT and the log line holds the
// error. What decides the act is the box's CONFIGURATION, which is the same for both and known at boot.
func (s *server) recordRepairSentence() string {
	if s.recordRepairStore == "" {
		return " THE ONE COMMAND THIS BOX WOULD HAND YOU FOR THE FIRST ACT IS NOT AVAILABLE IN THIS " +
			"CONFIGURATION: this mission is SEALED, so its store is ciphertext at rest and its record anchor " +
			"is authenticated with the mission's own key, and a command that could not do what it said would " +
			"be worse than none (24REC-P15, gates/record-fault-performable-act §8.6)."
	}
	act, err := recordRepairActLine(s.recordRepairStore)
	if err != nil {
		return " THIS BOX HAS AN ACT FOR THE FIRST STEP AND COULD NOT COMPOSE THE COMMAND FOR IT (" +
			err.Error() + "): run this binary with -" + repairRecordFlagName + " pointed at this box's " +
			"store file. It reads the record, asks the surviving half of the anchor whether what it read is " +
			"what that anchor signed for, and puts back ONLY the cell that could not be read — it re-signs " +
			"nothing, so it cannot make anything hold that did not hold before."
	}
	return " AND THE FIRST ACT IS ONE THIS BOX HANDS YOU. Run exactly this, from anywhere, and then " +
		"RESTART: it re-derives what the record holds, asks the surviving half of the anchor whether that " +
		"is what the anchor signed for, and puts back ONLY the cell that could not be read. It re-signs " +
		"nothing, so it cannot make anything hold that did not hold before, and it DECLINES — non-zero, " +
		"saying why — rather than papering over a trail it cannot honestly put right:\n" +
		repairActMarker + " " + act + "\n"
}

// escapePercent renders a composed sentence safe to concatenate into a FORMAT STRING. The log channel's
// call carries its own arguments (`detected, err`) and its argument list is structure other units'
// mutants are anchored on, so the act travels in the format string — where a `%` in an operator's directory
// name would otherwise be read as a verb and print `%!s(MISSING)` in the middle of a recovery command.
func escapePercent(s string) string { return strings.ReplaceAll(s, "%", "%%") }

// runRecordAnchorRepair is the act. It returns the process exit status: 0 when the repair is done or there
// was nothing to do, non-zero when it declined or could not run (CONTRACT.md §5).
//
// IT DOES NOT SERVE, and that is the half that matters. main dispatches here before the run directory is
// created, before the boot sweeps, before the capability registry and before anything binds, so a repair
// invocation provisions nothing, publishes no address or token, mounts no scratch and leaves nothing behind
// but the one cell it put back.
//
// IDEMPOTENT BY CONSTRUCTION: both channels print the line, so an operator who does what they were told runs
// it more than once, and a store whose record already attests exits 0 with a sentence saying so.
//
// ⭐ AND A DECLINE IS NOT A FAILURE OF THE ACT — IT IS THE ACT WORKING. The status is non-zero because an act
// that adjudicated, declined and reported success is docs/04 #5 at the recovery surface: the appliance did
// something and told nobody. What it declined over, it says.
func runRecordAnchorRepair(storePath string) int {
	log.Printf("scd: RECORD REPAIR — adjudicating the append-only record at %q. This act re-derives what the "+
		"record holds and authenticates it against the surviving half of the store's own anchor before it "+
		"writes anything; it re-signs nothing and it does not serve (24REC-P15, "+
		"gates/record-fault-performable-act).", storePath)

	out, err := knowledge.RepairRecordAnchor(context.Background(), storePath)
	if err != nil {
		if errors.Is(err, knowledge.ErrRecordAnchorNotRepairable) {
			log.Printf("scd: record repair DECLINED, and the store is exactly as it was: %v", err)
		} else {
			log.Printf("scd: record repair could not run: %v", err)
		}
		return 1
	}
	if !out.Acted {
		log.Printf("scd: record repair: %s", out.Note)
		return 0
	}
	log.Printf("scd: record repair DONE — %s. Now RESTART the appliance: it puts the record to the question "+
		"only where a store becomes the store it serves, so the surfaces go on refusing until it is started "+
		"again.", out.Note)
	return 0
}
