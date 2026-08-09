package main

// THE OPERATOR'S REPAIR, AND THE ONE LINE THAT DELIVERS IT.
//
// OPEN-FINDINGS 24SPILL-P29 (HIGH), gated by gates/seal-repair. A box whose sealed store is intact and whose
// 106-byte companion has been removed or overwritten — ONE unprivileged write, no key, no DEK, no decryption,
// no SQL — refuses permanently, and until this file the only acts it named were "put the companion back from
// the backup you restored from" (which the two routine routes into this state do not have) and "remove BOTH
// files", which the prover measured as `opens=true, mission ABSENT`.
//
// ⭐ A RECOVERY ROUTE GRADED BY WHETHER THE BOX OPENS IS NOT GRADED AT ALL — THE VERDICT IS WHETHER THE
// MISSION SURVIVED.
//
// WHY THE ACT IS A COMMAND LINE AND NOT A PROMPT. docs/00 §5 is "no terminal, ever" and docs/02 L5.6's
// recovery shell (Repair / Restart / Zeroize) is Track B and not built. gates/seal-repair/CONTRACT.md §3.5
// freezes the shape that works in both worlds: exactly one machine-readable line carrying a complete,
// absolute, non-interactive command. An operator can run it at the box today; an L5.6 Repair button can
// execute it unchanged tomorrow, which is why it is a command and not a sentence.
//
// WHY THE BOX PRINTS IT AND THE LIBRARY DOES NOT. services/knowledge composes the refusal, and it knows the
// two artefacts and nothing else — not which binary is running, not where the operator's key material is,
// not whether this mission is in SE custody. Those are this process's own flags. Composing the line here is
// also what makes "EXACTLY ONE `SC-REPAIR-ACT:` line" (§3.5) a property of the code rather than of a count:
// there is one emitter in the product, and it emits once per refusal.
//
// WHY IT IS NOT PRINTED FOR EVERY REFUSAL. knowledge.RepairableCommitment is the discriminator, and it says
// no for the rollback — a store standing BEHIND a commitment that still opens under this mission's key. That
// companion is evidence, not damage, and an act that republished over it would launder the rollback
// 24SPILL-P27 exists to catch. ⭐ A REFUSAL THAT NAMES AN ACT IT SHOULD NOT TAKE IS WORSE THAN ONE THAT
// NAMES NONE.

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"superconductor/core/artefact"
	"superconductor/services/knowledge"
)

// repairFlagName is the flag main registers and the flag the act line carries. ONE spelling, because a
// refusal that names a flag the binary does not have is a brick with a sentence in front of it, and
// 24ZERO-P2 was a destroy and an observation keyed by two spellings of one string.
const repairFlagName = "repair-mission-commitment"

// repairActMarker is the one signature gates/seal-repair/CONTRACT.md §3.5 freezes. It is a constant so the
// emitter and the contract cannot drift apart silently.
const repairActMarker = "SC-REPAIR-ACT:"

// nameRepairAct prints the way back, if this refusal has one. It prints NOTHING otherwise — including when
// the line cannot be composed, in which case it says why WITHOUT the marker, so an act that could not be
// built is never mistaken for an act that can be run.
func nameRepairAct(refusal error, keyFile, missionID string, seCustody bool) {
	rep, ok := knowledge.RepairableCommitment(refusal)
	if !ok {
		return
	}
	act, aerr := repairActLine(rep.SealedPath, keyFile, missionID, seCustody)
	if aerr != nil {
		log.Printf("scd: this refusal HAS a way back that keeps the mission, and this process could not "+
			"compose the command for it (%v). The repair republishes the mission commitment beside %q at the "+
			"generation that store's own header carries; it does not touch the store. Run this binary with "+
			"-%s pointed at that path, with the same mission key material and mission id this box was started "+
			"with (24SPILL-P29).", aerr, rep.SealedPath, repairFlagName)
		return
	}
	log.Printf("scd: THE MISSION IS STILL AT %q AND THIS BOX HOLDS THE KEY. What is damaged is the artefact "+
		"beside it, and the way back republishes that artefact at the generation the STORE ITSELF carries "+
		"(generation %d) — it reads the store, it never writes it, and it invents nothing. It is an act you "+
		"TAKE: this box will not perform it on its own behalf, because a box that re-minted the missing half "+
		"on sight would serve any ciphertext of this mission left at that path (OPEN-FINDINGS 24SPILL-P27). "+
		"Run exactly this, from anywhere:\n%s %s",
		rep.SealedPath, rep.StoreGen, repairActMarker, act)
}

// repairActLine composes the command. ABSOLUTE and SHELL-QUOTED throughout: §3.5 requires it to be runnable
// as printed from any working directory, and an operator at a recovery surface has no shell state to bring.
//
// It carries the flags that DECIDE THE MISSION KEY and nothing else — no -run-dir, no staging directory, no
// loadout: the repair names the sealed store outright, so every other flag this box was started with is
// irrelevant to it, and a flag in a recovery command that does not affect the recovery is a thing an
// operator has to decide about at the worst possible moment.
func repairActLine(sealedPath, keyFile, missionID string, seCustody bool) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("this process cannot name its own binary: %w", err)
	}
	absExe, err := filepath.Abs(exe)
	if err != nil {
		return "", fmt.Errorf("absolute path of %q: %w", exe, err)
	}
	absStore, err := filepath.Abs(sealedPath)
	if err != nil {
		return "", fmt.Errorf("absolute path of the sealed store %q: %w", sealedPath, err)
	}
	parts := []string{shellQuote(absExe)}
	if seCustody {
		// The mission's DEK is unwrapped from the blob beside the store rather than derived from material,
		// so an act that dropped this flag would derive a DIFFERENT key and refuse at the decrypt.
		parts = append(parts, "-se-custody")
	}
	if keyFile != "" {
		absKey, kerr := filepath.Abs(keyFile)
		if kerr != nil {
			return "", fmt.Errorf("absolute path of the mission key material %q: %w", keyFile, kerr)
		}
		parts = append(parts, "-mission-key-file", shellQuote(absKey))
	}
	// The mission id SALTS the key derivation, so it is part of the key and not a label.
	parts = append(parts, "-mission-id", shellQuote(missionID))
	parts = append(parts, "-"+repairFlagName, shellQuote(absStore))
	return strings.Join(parts, " "), nil
}

// shellQuote renders one argument so `sh -c` passes it through unchanged. Single quotes and the
// close-escape-reopen idiom, which is the only form with no escape sequences inside it at all — a path
// containing a space, a quote or a `$` is an operator's directory name, not an attack, and a recovery
// command that mangles it is a recovery command that does not run.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// runCommitmentRepair is the act. It returns the process exit status: 0 when the repair is done or there was
// nothing to do, non-zero when it could not be (CONTRACT.md §3.5).
//
// IT DOES NOT SERVE, AND THAT IS THE HALF THAT MATTERS. main dispatches here before it creates the run
// directory, before the boot sweeps, before the capability registry and before anything binds — so a repair
// invocation provisions nothing, publishes no address or token, mounts no scratch and leaves no state behind
// but the one artefact it republished. gates/seal-generation's G-GEN-e asserts that a box in this family's
// refusal state does not come up serving; nothing here weakens that, because nothing here serves.
//
// IDEMPOTENT BY CONSTRUCTION: the states where there is nothing to repair exit 0 with a sentence saying so
// (knowledge.RepairMissionCommitment's table). A Track-B Repair button whose second press reported failure
// over a healthy box is a surface nobody would trust the first press of.
func runCommitmentRepair(sealedPath, keyFile, missionID string, seCustody bool) int {
	log.Printf("scd: REPAIR — republishing the mission commitment beside %q. This reads the sealed store and "+
		"never writes it; it is an operator act (24SPILL-P29, gates/seal-repair).", sealedPath)
	dek, derr := repairMissionDEK(sealedPath, keyFile, missionID, seCustody)
	if derr != nil {
		log.Printf("scd: repair REFUSED: the mission key could not be established: %v", derr)
		return 1
	}
	defer scrub(dek)

	out, rerr := knowledge.RepairMissionCommitment(sealedPath, dek, provisionScratchMB)
	if rerr != nil {
		log.Printf("scd: repair REFUSED: %v", rerr)
		return 1
	}
	if !out.Published {
		log.Printf("scd: repair: nothing to do — %s.", out.Note)
		return 0
	}
	log.Printf("scd: repair DONE — %s. The commitment at %q has been republished at generation %d, taken from "+
		"the sealed store's own header. Start the box normally; if it still refuses, the refusal it prints is "+
		"about something else.", out.Note, out.CommitmentPath, out.Gen)
	return 0
}

// repairMissionDEK establishes the mission key for the repair, through the SAME two helpers the provision
// path uses — deriveMissionDEK and provisionDEKWithSE. It is not an extraction of provisionSealedStore's
// branch and does not touch it: that function's four-value signature is bound by gates/L2.3's
// g-l23j-se-custody-falls-back-to-pbkdf2, and a refactor to share four lines would rot a frozen mutant to
// buy nothing. What must not be duplicated is the DERIVATION itself, and it is not: both spellings of the
// key live in exactly one function each.
//
// SE CUSTODY CANNOT MINT HERE, and that is a property of the state rather than of a flag. The repair runs
// with the sealed store PRESENT, so dekblob.Inspect returns Reopen and provisionDEKWithSE unwraps the
// existing blob; the first-provision branch is only reachable on positive evidence that neither the blob nor
// the store exists (24PROV-P4). A repair that minted a fresh DEK would seal a commitment no future boot
// could open. It is REASONED and not MEASURED — no arm in this exam boots in SE mode (H-b66-2).
func repairMissionDEK(sealedPath, keyFile, missionID string, seCustody bool) ([]byte, error) {
	if seCustody {
		dek, _, err := provisionDEKWithSE(missionID, sealedPath, sealedPath+".dek")
		if err != nil {
			return nil, err
		}
		return dek, nil
	}
	if keyFile == "" {
		return nil, fmt.Errorf("this mission is sealed under key material the operator supplies, and no "+
			"-mission-key-file was given. The repair needs the SAME material and the SAME -mission-id the box "+
			"was started with: the two together derive the key that opens %q", sealedPath)
	}
	material, err := artefact.ReadWhole(keyFile, artefact.ControlFileMax)
	if err != nil {
		return nil, fmt.Errorf("read mission key material %q for the repair: %w", keyFile, err)
	}
	defer scrub(material)
	return deriveMissionDEK(material, missionID)
}
