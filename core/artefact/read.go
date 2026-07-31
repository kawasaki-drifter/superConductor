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
// AND THE OPEN ITSELF IS A DECISION, WHICH IS WHERE THIS WENT WRONG TWICE. `os.Open` is `O_RDONLY` with no
// `O_NONBLOCK`, and `open(2)` on a FIFO blocks until a peer appears — so `f.Stat()` never ran and the
// entry-type refusal was never REACHED (OPEN-FINDINGS `24COST-P4`, HIGH, prover pass 45: it fired for every
// entry type except the one it was written for, and on the boot path the appliance HUNG and leaked a mounted
// scratch). That was fixed HERE, welded to this function's `io.ReadAll` — and `24COST-P7` (HIGH, pass 47)
// then measured the identical hang at a streaming Merkle hash that could not call this function at all,
// because it must never buffer its artefact. **Both decisions have therefore MOVED to `OpenRegular`
// (open.go), which is BR-7's one home and this function's first line.** What is enumerated below is what is
// left: the two decisions that are genuinely about reading the WHOLE of something.
//
// FOUR THINGS ARE DECIDED ACROSS THE TWO FUNCTIONS, AND THREE OF THEM ARE DECIDED ON THE OPEN DESCRIPTOR
// rather than on a re-derived pathname. That is `24STAGE-P6`'s rule arriving on the read side: the size the
// bound is computed from and the bytes the read consumes come from the same object, with no window for the
// path to be swapped between them, and it costs nothing because the descriptor is already open.
//
//  1. IT IS A REGULAR FILE — `OpenRegular`. A size bound cannot bind a FIFO: its apparent size is 0 and its
//     content is unbounded, so every arithmetic check below it passes and the read grows forever. Measured
//     on the DESTRUCTION side of the same artefact class: `ShredCorpusFile` over a fifo never returned
//     (`REPORT-24STAGE-P6-builder.md`), which is why `descriptorRefusal` takes this same answer.
//  2. IT CAN BE SIZED — `OpenRegular`. A bound that cannot be computed is not a bound, and *"I could not
//     establish it"* is never permission to allocate whatever size the artefact claims. The `FileInfo` that
//     answered it is handed back rather than re-derived, so decision 3 below binds THAT answer.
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
//
// AND THIS FUNCTION FOLLOWS SYMLINKS, WHICH IS A DECISION AND NOT AN OVERSIGHT — BR-9, and it is stated
// HERE rather than only at the sibling because this is the name a future caller will reach for by default.
// Most of these artefacts the OPERATOR named, and a symlink at a loadout or a pubkey on the boot path is
// their configuration; refusing it buys no confidentiality and stops the appliance coming up (MEASURED —
// see ReadWholeNoFollow). A caller whose artefact's name THE APPLIANCE DERIVED ITSELF is the opposite case
// and asks for ReadWholeNoFollow, one open at a time. Containment of the NAME says nothing about this:
// `filepath.Clean`+`HasPrefix` judges the name, `open(2)` resolves the object, and `24SEC-5` is what
// happens when the two are confused at a derived path.
func ReadWhole(path string, max int64) ([]byte, error) {
	// DECISIONS 1 AND 2 ARE NOT MADE HERE ANY MORE, AND THAT IS BR-7 (24COST-P7). They are the same
	// questions asked by every open in the class, including two this function's allocation makes it useless
	// to — a streaming Merkle hash over a 21 GB blob, and an append to a boot-time log — so they live in
	// OpenRegular (open.go) and this function is a caller like the others. What is left here is the part
	// that is genuinely about reading the WHOLE of something: the bound, and the read that respects it.
	//
	// Keeping a second copy of the entry-type decision would have been the fix re-arming the finding it was
	// closing: BR-3's one home is a claim about the CLASS, and a precondition is part of the answer the
	// class inherits.
	f, fi, err := OpenRegular(path)
	if err != nil {
		return nil, err
	}
	return readWholeOpened(f, fi, path, max)
}

// ReadWholeNoFollow is ReadWhole for an artefact whose NAME THE APPLIANCE DERIVED ITSELF, and it
// additionally refuses when the final component of path is a symbolic link —
// `gates/bounded-read/CONTRACT.md` §6 obligation BR-9, `gates/STORE` (G-STOREo), OPEN-FINDINGS `24SEC-5`
// (MED, prover pass 59).
//
// IT IS A SECOND ENTRY POINT AND NOT A SECOND HOME, and that sentence is `OpenRegularNoFollow`'s, taken
// deliberately rather than by analogy. Everything below the flag is unchanged and SHARED: the same bound,
// the same LimitReader, the same +1 overshoot detector, the same three refusals, reached through the same
// implementation this function and ReadWhole both call. What differs is one bit in the direction of travel,
// chosen by the caller. The alternative shape — `OpenRegularNoFollow` plus the bound arithmetic written out
// again at the call site — was BUILT AND PRICED rather than argued (builder r27, reviewer round 28), and it
// puts a second copy of `fi.Size() > max` in the tree, which is the exact state BR-3 and this file's own
// header exist to forbid: *the fix that created the second copy would have re-armed the finding it was
// closing* (`24COST-P7`).
//
// WHO IT IS FOR, AND WHY IT IS NOT EVERYONE — AND THIS IS THE HALF THAT IS MEASURED, NOT THE OTHER ONE.
// `ReadWhole` KEEPS FOLLOWING LINKS. Six of its eleven production callers read artefacts the OPERATOR
// named — a loadout, a pubkey, a mission key, a config on the boot path — and a symlink there is their
// configuration, not an attack. Putting O_NOFOLLOW inside `ReadWhole` or `OpenRegular` for the whole class
// is the cheapest way to make G-STOREo's defect arms green, and the reviewer MEASURED it: it passes every
// defect clause in that file and dies on `inference.LoadManifest` through the operator's own symlinked
// loadout, which `cmd/scd/verbs_prod.go:44` `log.Fatalf`s on under launchd `KeepAlive`. That is a crash
// loop, not a degraded appliance. `TestGStoreO_AnOperatorNamedArtefactMayStillBeASymlink` is the gate that
// refuses that shape, and it sits in the same file as the arms it constrains so that whoever satisfies the
// refusal reads the permission in the same breath.
//
// WHAT IT COSTS TO OMIT IT, MEASURED at `d4fec4e1` over the store's manifest derivation rather than argued:
// a symlink planted at `manifests/<registry>/<namespace>/<name>/<version>` — a path the appliance derives
// itself, defaulting registry and namespace ITSELF, from a tag the operator merely names — was followed out
// of the store root. `Available` returned TRUE, `Resolve` returned the OUTSIDE file's own sha256 as the
// artefact's identity, `Open` handed back its bytes verbatim through the seam `router.NewVerifying` is
// wired with, and `VerifyArtefact` returned NIL. The manifest is the Merkle root `docs/01` §2.3 hangs the
// whole identity chain from, so this is an out-of-root IDENTITY read and not merely a content one. Beside
// it and operator-visible: an EXACT-SIZE oracle over any path the box can stat (this file's own bound
// refusal, a virtue over a contained path and a disclosure over an uncontained one), a FIRST-BYTE oracle
// through `encoding/json`'s message, and an EXISTENCE oracle. `24SEC-3` taught the store's OTHER derivation
// — the content-addressed blob — to ask the kernel this question at its own open; the manifest derivation,
// in the same file and reached by the same four public methods, still resolved the NAME.
//
// THE REFUSAL IS THE KERNEL'S, AND THAT IS WHY THE SIZE ORACLE CLOSES. O_NOFOLLOW on a link gives ELOOP at
// the OPEN, so no `fstat` is reached, there is no size to report, and the four probes above become
// indistinguishable — which is the property G-STOREo asserts, rather than any wording. A shape that
// refused AFTER opening would have had to suppress the bound's own message to satisfy the row, and that is
// a weakening of `24COST-P2`'s virtue dressed as a security fix; the size must still be named for an
// artefact the appliance really did open, which is what
// `TestGStoreO_TheBoundStillNamesWhatItRefusedInsideTheRoot` holds it to.
//
// EXACTLY ONE CALLER IS POINTED AT THIS TODAY — `services/inference/ollama_store.go`'s manifest read, the
// one that was measured and handed over. The other five appliance-derived callers are NOT converted here:
// a second entry point pointed at one of six is a hypothesis about a class, and *a fix at one site is a
// hypothesis about a CLASS* is the law that produced `24SEC-5` out of `24SEC-3` in the first place. That
// census needs a measurement per site and it is recorded as owed (`H-r27-1`), not closed by invention.
func ReadWholeNoFollow(path string, max int64) ([]byte, error) {
	f, fi, err := OpenRegularNoFollow(path)
	if err != nil {
		return nil, err
	}
	return readWholeOpened(f, fi, path, max)
}

// readWholeOpened is the whole of what BR-9 means by "the same bound": both entry points above reach it
// with a descriptor already opened and already decided, and NEITHER of them carries a copy of anything
// below. The direction-of-travel bit is the caller's; the arithmetic is not, and it lives here once.
//
// fi is the FileInfo the open already paid for and it is NOT re-derived — `24STAGE-P6`'s rule on the read
// side: the size the bound is computed from and the bytes the read consumes come from the same object,
// with no window for the path to be swapped between them. path is carried in for the refusals alone, which
// must name what was refused (`24STAGE-P5`, `24COST-P2`): the operator cannot remove what they are not
// told about.
func readWholeOpened(f *os.File, fi os.FileInfo, path string, max int64) ([]byte, error) {
	defer func() { _ = f.Close() }()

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
