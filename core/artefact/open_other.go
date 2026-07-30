//go:build !unix

package artefact

// entryTypeOpenFlags asks for nothing here, and the consequence is stated rather than discovered: this platform
// has no O_NONBLOCK, so BR-5 (gates/bounded-read/CONTRACT.md §4) is not enforced at the open and a whole-file
// read of a named pipe with no peer would block exactly as it did before OPEN-FINDINGS 24COST-P4.
//
// AND SINCE 24COST-P7 THE HOLE IS WIDER THAN IT WAS, WHICH IS WHY THIS FILE IS BEING RE-STATED RATHER THAN
// LEFT. BR-7 makes the class every OPEN — buffered, streaming, or for append — so what is unenforced here is
// no longer one function's read: it is `verifyBlob`'s Merkle hash and both boot-path append logs as well,
// each of which was MEASURED to block on a fifo on the platform this appliance actually ships on.
//
// Nothing backstops it — the entry-type refusal it exists to make reachable is BELOW the open, so on this
// platform that refusal keeps the property it was measured to have: present, correct, and unreachable for
// the one entry type it names.
//
// It costs nothing today for the same reason the destruction's seam records: this platform cannot provision a
// mission at all (`newRAMScratch` needs /dev/shm, services/knowledge/ramscratch_other.go), so no artefact in
// the class is read on it. It is a hole with a name, not a silence.
const entryTypeOpenFlags = 0
