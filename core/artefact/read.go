// Package artefact is THE ONE HOME of one question: what does it cost to read the whole of a file this
// process did not create?
//
// It exists because that question was answered correctly at ONE call site and the defect was a CLASS.
// OPEN-FINDINGS `24COST-P1` (HIGH, prover pass 43) closed the eighth exit of `ReopenCorpus`, where a staging
// corpus of 1 PiB APPARENT size and one allocated block turned `os.ReadFile` into `makeslice: cap out of
// range`. `24COST-P2` (MED, prover pass 44) then fired the identical lever at the reads that fix did not
// visit and found it unchanged at every one of them — including two on the boot path, one of them THE SEAL
// TRIPWIRE'S OWN READ (`gates/bounded-read/CONTRACT.md` §1). The law the round wrote down for itself is that
// **a fix landed at one call site is a hypothesis about a class, and the class is enumerable by grep**; this
// package is that law given somewhere to live, so that the NEXT such read inherits the answer instead of
// remembering it (BR-3).
//
// `os.ReadFile` sizes its buffer from the artefact's APPARENT size, and that is the whole mechanism: a file
// that cost its author one block costs the appliance its address space. There is nothing subtle to defend
// against — a truncated write or a stray `.sparseimage` does it, and no adversary is required.
//
// WHY THIS IS `core/` AND NOT A HELPER IN ONE OF THE PACKAGES THAT NEEDS IT. The class spans
// `services/knowledge`, `services/inference`, `core/dekblob`, `core/capability` and two `main` packages. L0 is
// the only layer all six may import (`docs/05` §1, and the depguard rule that enforces it).
package artefact

import (
	"fmt"
	"io"
	"os"
)

// ControlFileMax bounds the artefacts whose whole purpose is to be small: a signed loadout, an Ollama
// manifest, a wrapped-DEK blob, an operator public key, a supervisor probe, a status ledger.
//
// THE NUMBER IS THE PRODUCT'S OWN, not one chosen here. `cmd/scd/provision_refresh_dark.go:28` already reads
// an inbound loadout with `io.ReadAll(io.LimitReader(r.Body, 1<<20))` under the comment *"1 MiB cap — a
// loadout manifest is small"* — and then, fifty lines later, read the same document off DISK with no cap at
// all. Reusing the figure is deliberate: two different bounds on the same document would be a claim that the
// two paths disagree about what a loadout is, and they do not.
//
// It is generous rather than tight ON PURPOSE. A bound exists to stop an artefact costing the appliance
// whatever it feels like claiming; it is not a schema check, and a bound tuned so finely that a legitimate
// artefact grows into it is `24STAGE-P4`'s refusal-used-as-an-excuse — on three of these sites (the sealed
// store, the operator pubkey, the mission key) that does not degrade the appliance, it stops it booting.
const ControlFileMax = 1 << 20

// ReadWhole reads all of the artefact at path, WITH THE READ BOUNDED BEFORE IT IS ATTEMPTED and the bytes it
// consumes bounded too. It is `gates/bounded-read/CONTRACT.md` obligations BR-1, BR-2 and BR-3, and
// `gates/zeroize-staging/CONTRACT.md` §15 obligation 16, in one place because they are one question.
//
// max is what the CALLER knows and this function cannot: how big an artefact of this kind may legitimately be
// on this box. Most callers pass ControlFileMax. The mission's sealed store passes the free space on the
// volume its plaintext will land on, because that is a fact about THIS box rather than a number somebody
// chose (`services/knowledge/staged_read.go`).
//
// AND THE OPEN ITSELF IS A DECISION, WHICH IS WHERE THIS WENT WRONG ONCE ALREADY. The four questions below
// are asked of a descriptor, so a descriptor has to be obtainable: `os.Open` is `O_RDONLY` with no
// `O_NONBLOCK`, and `open(2)` on a FIFO blocks until a peer appears — so `f.Stat()` never ran, and refusal 1
// below, the defence the longest paragraph here is about, WAS NEVER REACHED (OPEN-FINDINGS `24COST-P4`,
// HIGH, prover pass 45: the refusal fired for every entry type except the one it was written for, and on the
// boot path the appliance HUNG and leaked a mounted scratch). `readOpenFlags` carries the precondition — see
// open_unix.go, which is also where the reason it is a named constant lives.
//
// FOUR THINGS ARE DECIDED, AND THREE OF THEM ARE DECIDED ON THE OPEN DESCRIPTOR rather than on a re-derived
// pathname. That is `24STAGE-P6`'s rule arriving on the read side: the size the bound is computed from and the
// bytes the read consumes then come from the same object, with no window for the path to be swapped between
// them, and it costs nothing because the descriptor is already open.
//
//  1. IT IS A REGULAR FILE. A size bound cannot bind a FIFO — its apparent size is 0 and its content is
//     unbounded, so every arithmetic check below it passes and the read grows forever. Measured on the
//     DESTRUCTION side of the same artefact class: `ShredCorpusFile` over a fifo never returned
//     (`REPORT-24STAGE-P6-builder.md`), which is why `descriptorRefusal` takes this same answer.
//  2. IT CAN BE SIZED. A bound that cannot be computed is not a bound, and *"I could not establish it"* is
//     never permission to allocate whatever size the artefact claims.
//  3. IT CLAIMS NO MORE THAN max. This is the refusal that costs one `fstat` where reading first costs the
//     artefact's claim — and it RETURNS, which is BR-2 and the half that decides the grade. The
//     confidentiality property held on the panic exit; what failed was that nothing was reported, and
//     `docs/00` §5 is explicit that the operator's diagnosis is not a stack trace on a failure path.
//  4. IT DOES NOT GROW PAST WHAT IT CLAIMED. `fi.Size()` bounds a DECISION; only a `LimitReader` bounds a
//     READ — OPEN-FINDINGS `24COST-P3`, and it is the sharpest thing this round measured: *"the bound has to
//     be decided BEFORE the read, from a stat"* was implemented exactly, and the read then consumed 526,336x
//     the size the bound was computed from, because `io.ReadAll` reads to EOF and EOF is wherever the
//     artefact has got to by then. A CONTRACT THAT FREEZES A MECHANISM HAS NOT FROZEN THE PROPERTY.
//
// The limit is size+1 rather than size, and the extra byte is the whole point: reading exactly the promised
// number of bytes cannot tell a complete artefact from a TRUNCATION of a larger one, and silently truncating
// an artefact is worse than refusing it — a half-read loadout verifies a roster that was never provisioned, a
// half-read DEK blob is key material that unwraps nothing. So the read is allowed to overshoot by one byte
// purely so that overshooting can be DETECTED and REPORTED.
//
// The open's error is returned UNWRAPPED. `*os.PathError` already names the path and already satisfies
// `errors.Is(err, fs.ErrNotExist)`, and callers turn on exactly that: `OpenSealedDB` selects fresh-working-DB
// versus decrypt on it, and `dekblob.Inspect` must be able to keep ENOENT distinguishable because reading it
// as *"there is no mission"* mints a new DEK over a provisioned one (`24PROV-P4`).
func ReadWhole(path string, max int64) ([]byte, error) {
	// O_NONBLOCK is BR-5 and it is not a performance flag: without it this open never returns on a fifo and
	// every decision below it is unreachable (readOpenFlags, open_unix.go).
	f, err := os.OpenFile(path, os.O_RDONLY|readOpenFlags, 0) // #nosec G304 -- bounding a caller's artefact path IS this function's purpose
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()

	fi, serr := f.Stat()
	if serr != nil {
		return nil, fmt.Errorf("%s: it was opened and could not be SIZED, so the read cannot be bounded and "+
			"was NOT attempted: %w", path, serr)
	}
	if !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: it is a %s and not a regular file, and the size of anything else is not a "+
			"bound on what reading it would cost — a named pipe reports 0 bytes and delivers as many as it "+
			"likes. It was NOT read: take it out of the path the appliance was pointed at",
			path, kindName(fi.Mode()))
	}
	if fi.Size() > max {
		return nil, fmt.Errorf("%s: it claims %d bytes and this read is bounded at %d, so reading it is not "+
			"something this box can be asked to carry out and it was NOT read. This refusal costs one fstat "+
			"and reports it, where reading first costs the size the artefact chose and reports nothing. If it "+
			"is a SPARSE file — one claiming a size it does not occupy on disk — it is not the artefact the "+
			"appliance provisioned: take it out of the path the appliance was pointed at",
			path, fi.Size(), max)
	}

	// The bound has passed, so this allocation is one the box can carry — but only if the artefact is still
	// the size it just said it was. LimitReader is what makes that a fact rather than an expectation.
	body, rerr := io.ReadAll(io.LimitReader(f, fi.Size()+1))
	if rerr != nil {
		return nil, fmt.Errorf("%s: it was admitted at %d bytes and the read failed part way through: %w",
			path, fi.Size(), rerr)
	}
	if int64(len(body)) > fi.Size() {
		return nil, fmt.Errorf("%s: it was admitted at %d bytes and there were still more when the read "+
			"reached that bound — IT GREW AFTER IT WAS SIZED, so what it cost is not what it claimed. It was "+
			"NOT read, because a truncation of an artefact this appliance then acts on is worse than a "+
			"refusal: something is writing to the path the appliance was pointed at while the appliance is "+
			"reading it", path, fi.Size())
	}
	return body, nil
}

// kindName names the entry type for the operator. It is a copy of services/knowledge's entryKindName and
// deliberately so: L0 may not import L1 (docs/05 §1), and the alternative — exporting it from knowledge and
// having core depend upward — is the layer inversion the depguard rule exists to stop.
func kindName(m os.FileMode) string {
	switch {
	case m&os.ModeSymlink != 0:
		return "symlink"
	case m&os.ModeDir != 0:
		return "directory"
	case m&os.ModeNamedPipe != 0:
		return "named pipe (fifo)"
	case m&os.ModeSocket != 0:
		return "socket"
	case m&os.ModeCharDevice != 0:
		return "character device"
	case m&os.ModeDevice != 0:
		return "block device"
	case m&os.ModeIrregular != 0:
		return "irregular file"
	default:
		return "regular file"
	}
}
