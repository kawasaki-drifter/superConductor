package knowledge

// The read side of the promoted staging corpus, and it exists because the WRITE side already had this
// bound and the read side three metres away did not (OPEN-FINDINGS 24COST-P1,
// gates/zeroize-staging/CONTRACT.md §13). `os.ReadFile` sizes its buffer from the artefact's APPARENT
// size, so an artefact that costs its author one block cost the appliance its address space: 1 PiB
// apparent / 8 KiB allocated at the staging path produced `makeslice: cap out of range` out of
// ReopenCorpus, which is not one of the seven exits its contract enumerates.

import (
	"fmt"
	"io"
	"os"
)

// readStagedCorpus reads the operator-supplied staging corpus into memory with the read BOUNDED BEFORE IT
// IS ATTEMPTED (obligation 12). corpusDir is the directory the corpus will be WRITTEN ONTO — the mission's
// RAM-backed scratch — because that is what makes the bound a question about this box rather than a number
// somebody chose.
//
// EVERY DECISION IS MADE ON THE OPEN DESCRIPTOR, never on a re-derived pathname: the size the bound is
// computed from and the bytes the read consumes then come from the same object, with no window for the
// staging path to be swapped between them. That is the same rule the destruction learned in 24STAGE-P6
// (gates/zeroize-plaintext/CONTRACT.md §6) and it costs nothing here — the descriptor is already open.
//
// The open's error keeps the *"read ingested corpus"* wording the caller has always used for it, because a
// missing or unreadable staging path is the same refusal it was before this bound existed.
func readStagedCorpus(path, corpusDir string) ([]byte, error) {
	f, err := os.Open(path) // #nosec G304 -- provision staging path, operator-scoped; sized before it is read
	if err != nil {
		return nil, fmt.Errorf("knowledge: reopen: read ingested corpus %q: %w", path, err)
	}
	defer func() { _ = f.Close() }()

	fi, serr := f.Stat()
	if serr != nil {
		return nil, fmt.Errorf("knowledge: reopen: read ingested corpus %q: it could not be SIZED, so the read "+
			"cannot be bounded and was not attempted: %w", path, serr)
	}
	if berr := readInfeasible(path, fi, corpusDir); berr != nil {
		return nil, fmt.Errorf("knowledge: reopen: %w", berr)
	}
	// The bound has passed, so this allocation is one the box can carry. io.ReadAll rather than a single
	// make([]byte, fi.Size()) deliberately: it grows incrementally, so if the bound above were ever wrong
	// the cost is paid gradually and observably instead of in one refused allocation. The bound is what
	// prevents the growth from being unbounded; this is the second line, not the first.
	corpus, rerr := io.ReadAll(f)
	if rerr != nil {
		return nil, fmt.Errorf("knowledge: reopen: read ingested corpus %q: %w", path, rerr)
	}
	return corpus, nil
}

// readInfeasible reports why this staging artefact cannot be read onto this box, or nil when it can. It is
// obligation 12 (gates/zeroize-staging/CONTRACT.md §13) made COMPUTABLE, and it is deliberately the same
// shape as overwriteInfeasible one path over: A SIZE THIS BOX CANNOT HOLD IS NOT A CORPUS; A SIZE IT CAN IS.
//
// THE BOUND IS THE VOLUME THE CORPUS MUST LAND ON, and that is not a proxy for the memory question — it is
// the stronger form of it. ReopenCorpus reads the artefact into memory and then os.WriteFile's it onto the
// mission's scratch, which is a RAM DISK THIS PROCESS ALREADY MADE. So free space there is memory the box
// has already committed and proven it has: an artefact that fits on the scratch fits in this box's memory,
// and an artefact that does not was never servable no matter how the read behaved. One statfs answers both.
//
// WHY THAT MATTERS FOR THE REGIME NOBODY CAN TEST: §13 records that the executed finding used an apparent
// size above Go's maxAlloc (a recoverable panic) while the MORE SEVERE arm — an apparent size between
// available memory and maxAlloc — throws `runtime: out of memory`, which no recover() catches and which
// would kill the daemon before the deferred shred runs at all. A scratch is orders of magnitude below that
// window on any box that can run this appliance, so this bound refuses the throw regime too, and it does so
// without the gate having to enter it. That is the whole argument for freezing a mechanism here.
//
// WHY NOT A CONSTANT CEILING: §9's answer, unchanged. Any constant is either below a legitimate corpus —
// bricking POST /v1/provision/ingest, which is 24STAGE-P4's refusal-used-as-an-excuse (CONTRACT.md §9) —
// or above nothing worth refusing. G-STG-s is the arm that holds this honest.
//
// A NUMBER THAT CANNOT BE READ IS A REFUSAL HERE, and that is the OPPOSITE of overwriteInfeasible's answer
// to the same question. The direction follows the input, exactly as that helper's own comment says: its
// ordinary input is the product's own working DB and declining to destroy plaintext because a statfs failed
// is the wrong way to be wrong. THIS artefact is OPERATOR-SUPPLIED at a path the whole 24STAGE family
// graded HIGH five times, and the cost of being wrong here is an unbounded allocation from a number the
// artefact chose — so it takes stagingScan's answer and refuses what it cannot establish.
func readInfeasible(path string, fi os.FileInfo, corpusDir string) error {
	if !fi.Mode().IsRegular() {
		// A size bound cannot bind a FIFO: its apparent size is 0 and its content is unbounded, so the read
		// would block or grow forever with every arithmetic check above it passing. Measured on the
		// destruction side of the same artefact class — ShredCorpusFile over a FIFO NEVER RETURNS
		// (REPORT-24STAGE-P6-builder.md) — which is why descriptorRefusal takes this same answer.
		return fmt.Errorf("%s: the reopen opened it and it is a %s, not a regular file — a corpus is a file, "+
			"and the size of anything else is not a bound on what reading it would cost. It was NOT read: "+
			"take it out of the directory the appliance was pointed at", path, entryKindName(fi.Mode()))
	}
	available, ok := availableBytes(corpusDir)
	if !ok {
		return fmt.Errorf("%s: the free space on the mission's working volume could not be read, so it cannot "+
			"be shown that reading this corpus is something this box can carry out. It was NOT read — for an "+
			"operator-supplied artefact, \"I could not establish it\" is not permission to allocate whatever "+
			"size it claims", path)
	}
	if fi.Size() > available {
		return fmt.Errorf("%s: the ingested corpus claims %d bytes and the mission's working volume has %d "+
			"available, so it cannot be read onto this box and was NOT read. A corpus is read into memory and "+
			"then written onto the mission's RAM-backed scratch, so an artefact larger than that scratch was "+
			"never servable — this refusal costs one statfs and reports it, where reading first costs the "+
			"apparent size and reports nothing. If this is the mission's corpus, give the mission a larger "+
			"scratch and re-ingest; if it is a SPARSE file that is not the product's (a file that claims a "+
			"size it does not occupy), take it out of the path the appliance was pointed at",
			path, fi.Size(), available)
	}
	return nil
}
