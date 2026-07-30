package knowledge

// The crypto-shred's FOURTH half: the PROVISIONING STAGING DIRECTORY (OPEN-FINDINGS 24STAGE-P1 HIGH,
// 24STAGE-P2 MED; gates/zeroize-staging/CONTRACT.md, authored before this file existed).
//
// 24ZERO-P3 finished with a crypto-shred that is a complete and correct composition over THREE halves. The
// prover then asked a different question — is three all of them? `cmd/scd/provision_ingest.go` os.Renames
// the ingested corpus onto <staging>/corpus.db, which is mission plaintext on DURABLE storage. No half
// named it, nothing at boot swept it, and `cryptoshred.Shred` answered <nil> over a canary that was still
// readable at the staging path. THIS IS NOT A BROKEN HALF; IT IS A MISSING ONE — and the distinction is
// the whole finding, because every one of 24ZERO-P3's thirteen mutants perturbs a half that EXISTS, and a
// missing half is not a mutable line.
//
// It lives in services/knowledge (which everything can import) rather than in cmd/scd (which nothing can)
// for the reason CONTRACT.md §2 gives: the two-unit seam — cmd/scd owning the staging lifecycle and
// services/knowledge owning the shred — was compared by nothing, and that is the second reason the finding
// survived five reviewer rounds.

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"superconductor/core/cryptoshred"
)

// stagingScan is the CLASSIFIED extension of the provisioning staging directory, and the classification IS
// the fix for OPEN-FINDINGS 24STAGE-P3 (HIGH, prover pass 38; gates/zeroize-staging/CONTRACT.md §6).
//
// WHAT WENT WRONG, because it is worth keeping in the file rather than only in the review: the traversal's
// only question used to be info.IsDir(), so every non-directory entry was taken to BE the plaintext it
// appeared to be. A symlink is neither. Measured: a --provision-staging-dir whose final component is a
// symlink gave Destroy()=<nil> having unlinked THE LINK, then Gone()=(true,<nil>) because the re-walk got
// ErrNotExist and read it as an absence — cryptoshred.Shred returned nil, /v1/operator/zeroize answered
// 200 {"zeroized":true}, and <target>/corpus.db was readable with the mission's paragraphs in it.
//
// AND THE SHARED TRAVERSAL IS NOT THE BUG, WHICH IS THE PART THAT MATTERS. The doc comment below used to
// sell one traversal shared by the destruction and the observation as the safety property — "an artefact
// can never be shredded but not looked for, or looked for but not shredded" — and CONTRACT.md §6 is right
// that this bought the property at the cost of the independence §3 demands of Gone: two observers cannot
// disagree about a class of entry they both misclassify. But the answer is not to duplicate the walk into
// two subtly different ones; it is that a SHARED classification must be a CORRECT one. So the traversal
// stays single and this type is what it returns — the entries split by KIND, so that "what may be
// destroyed", "what may be pruned" and "what must be refused" are three different fields and no caller has
// to re-derive the distinction from a mode bit.
type stagingScan struct {
	// plaintext is every REGULAR file under the resolved root: the mission's bytes, and the ONLY class
	// shredFile is ever pointed at.
	plaintext []string

	// prunable is every entry that is not a file but whose removal destroys nothing outside the root and
	// hides nothing: a symlink whose target is INSIDE the staging dir (the walk reaches that target on its
	// own entry and shreds it there), or a dangling one (there is nothing behind it at all). Only the
	// directory ENTRY is removed — os.Remove on a symlink never touches its target.
	prunable []string

	// refusals is every entry the destruction may not reach and the observation may not guess about: a
	// symlink pointing OUT of the staging dir, a link whose target cannot be resolved, a device node, a
	// socket, a fifo. These are not artefacts to destroy; they are reasons the directory cannot be
	// certified clean, and they are reported rather than skipped.
	refusals []error

	// unknown is every place the traversal could not look. "I could not look" is never "it is gone".
	unknown []error
}

// entryKindName names an entry's type in a word an operator can act on. os.FileMode.Type() renders a
// regular file as "----------" and a fifo as "p---------" — a mode string pretending to be a noun — and
// 24STAGE-P3 obligation 4 requires an unsweepable path to be a LEGIBLE refusal, not merely a non-silent one.
func entryKindName(m os.FileMode) string {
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

// withinDir reports whether target is root itself or lies beneath it. BOTH sides are already
// EvalSymlinks-resolved by every caller, which is the only thing that makes a lexical comparison sound
// here — an unresolved lexical containment check is the mistake this project has now made twice with greps
// and once with mount points.
func withinDir(root, target string) bool {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false // different volumes, or unrelatable: not within, and never assumed to be
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

// resolveStagingRoot turns the configured --provision-staging-dir into the real directory the traversal
// will walk, and into the BOUND the destruction may not cross. It returns ("", nil) when there is nothing
// there, and an error — never a destruction — when the path cannot be swept safely.
//
// It resolves the path even when it is an ordinary directory, and that is deliberate on two counts. The
// staging path itself may BE a symlink, which is 24STAGE-P3's measured defect; and on macOS an ordinary
// /var/folders/... path ALREADY has a symlinked ancestor (/var -> /private/var), so a bound that was not
// resolved would read every link inside the directory as pointing out of it and the destruction would
// refuse to do its job over a perfectly normal staging dir. Measured, not assumed — that is what
// G-STG-h's anti-vacuity half turns on.
//
// OBLIGATION 4 (CONTRACT.md §6): a staging path the product cannot sweep safely is a CONFIGURATION
// REFUSAL, and never a silent deletion of the operator's path. Nothing in here removes anything.
func resolveStagingRoot(dir string) (string, error) {
	if _, err := os.Lstat(dir); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", nil // nothing is there, which is the question being asked
		}
		return "", fmt.Errorf("staging dir %q: cannot tell what is in it: %w", dir, err)
	}

	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			// A dangling staging path: a link with no directory behind it, so there is no mission plaintext
			// behind it either. The configuration is broken and provisioning will say so when it tries to
			// WRITE there; this function's question is only whether the mission's bytes are present, and
			// refusing here would make the boot sweep fatal over a path that holds nothing.
			return "", nil
		}
		return "", fmt.Errorf("staging dir %q cannot be resolved, so it cannot be swept safely — it has NOT "+
			"been destroyed; fix --provision-staging-dir: %w", dir, err)
	}

	fi, err := os.Lstat(root)
	if err != nil {
		return "", fmt.Errorf("staging dir %q (resolved to %q): cannot tell what is in it: %w", dir, root, err)
	}
	if !fi.IsDir() {
		return "", fmt.Errorf("staging dir %q (resolved to %q) is not a directory but a %s — it cannot be "+
			"swept, and it has NOT been destroyed; fix --provision-staging-dir", dir, root, entryKindName(fi.Mode()))
	}
	return root, nil
}

// classifyLink decides what a symlink under the staging dir IS. It is the narrowest and most consequential
// function in this file, because both directions of being wrong have been measured on this box.
func (sc *stagingScan) classifyLink(root, p string) {
	target, err := filepath.EvalSymlinks(p)
	switch {
	case err == nil && withinDir(root, target):
		// The target is under the staging dir, so the walk reaches it on its own entry and shreds it
		// there. Removing this entry therefore destroys nothing that is not already being destroyed, and
		// it is what lets Gone reach `true` at all.
		sc.prunable = append(sc.prunable, p)
	case errors.Is(err, fs.ErrNotExist):
		// Dangling. There is nothing behind it, so the entry is all there is.
		sc.prunable = append(sc.prunable, p)
	case err != nil:
		sc.refusals = append(sc.refusals, fmt.Errorf("%s: is a symlink whose target cannot be resolved, so "+
			"it cannot be told apart from one leading out of the staging directory; it was NOT followed and "+
			"NOT destroyed: %w", p, err))
	default:
		// OBLIGATION 3, and it is the whole of G-STG-h. shredFile opens O_WRONLY and open(2) FOLLOWS a
		// link, so following this would overwrite a file outside the directory this function is scoped to
		// with random bytes and report nil — measured verbatim: 83 bytes of the operator's notes.
		//
		// It is refused rather than merely skipped, and that is the other half. If the ingestion program
		// wrote the corpus THROUGH this link, mission plaintext is sitting on durable storage at a path the
		// zeroize cannot reach, and answering nil over it would be 24STAGE-P1 exactly — {"zeroized":true}
		// with the mission readable. docs/00 §3: "one zeroize renders the whole workspace unrecoverable."
		sc.refusals = append(sc.refusals, fmt.Errorf("%s: is a symlink to %q, which is OUTSIDE the staging "+
			"directory %q — it was NOT followed (whatever is at the far end is untouched) and NOT destroyed. "+
			"The staging directory cannot be certified free of mission plaintext while a path out of it "+
			"exists: remove the link, or point --provision-staging-dir at a directory the product owns",
			p, target, root))
	}
}

// containmentRefusal decides whether a REGULAR file's bytes can be shown to lie inside the staging root, and
// returns the refusal when they cannot. It is the fix for OPEN-FINDINGS 24STAGE-P4 (HIGH, prover pass 39;
// gates/zeroize-staging/CONTRACT.md §7 obligation 5).
//
// WHAT §6's FIX GOT WRONG, and it is worth keeping in the file because it is the THIRD rotation of one
// diagnosis: obligation 3 says the destruction is bounded by dir, and this file answered PATH — withinDir,
// applied only to symlink TARGETS. A HARD LINK is not path-contained and has no target to resolve. os.Link
// instead of os.Symlink, one character in the plant, and the entry is a bona fide regular file, so
// IsRegular() is not wrong about it — IT IS RIGHT. Measured: ShredStagingDir returned <nil>, the operator's
// file OUTSIDE the staging dir was overwritten with random bytes, Gone was (true,<nil>), and
// /v1/operator/zeroize answered 200 {"zeroized":true} over it, on every zeroize AND at every boot.
//
// A LINK COUNT GREATER THAN ONE MEANS ANOTHER NAME FOR THESE BYTES EXISTS, and nothing here can prove that
// name lies inside the root — so the entry takes the treatment obligation 4 already chose for a link leading
// out: refused, NAMED, not destroyed, with the ordinary artefacts beside it still destroyed. §7 records the
// one alternative this forecloses (unlink the extra name without overwriting and report clean) and why: the
// bytes it would leave readable are, from inside the product, indistinguishable from the mission's own corpus.
//
// A count that could not be READ is refused on the same sentence, not waved through. See hardLinkCount.
//
// A hard link whose other name is also INSIDE the staging dir is refused too, and §7 leaves that case
// deliberately ungated ("the product may destroy it or refuse it") because it is the unresolved question of
// whether the product owns --provision-staging-dir exclusively. Refusing is the answer that needs no second
// traversal to justify itself, and it is chosen here rather than fallen into.
func containmentRefusal(root, p string, info os.FileInfo) error {
	names, ok := hardLinkCount(info)
	if !ok {
		return fmt.Errorf("%s: is a regular file whose NUMBER OF NAMES cannot be read on this platform, so it "+
			"cannot be shown to lie inside the staging directory %q — it was NOT overwritten and NOT "+
			"destroyed, and the directory cannot be certified free of mission plaintext while it is there",
			p, root)
	}
	if names > 1 {
		return fmt.Errorf("%s: is a regular file with %d names (hard links), so these bytes are reachable from "+
			"somewhere this destruction is not scoped to and %q cannot be shown to contain them — the file was "+
			"NOT overwritten and NOT destroyed. Overwriting it would land random bytes on every other name for "+
			"it, wherever on the box those are; unlinking only this name would leave the bytes readable at a "+
			"name the product cannot tell apart from the mission's own corpus. Remove the extra name, or point "+
			"--provision-staging-dir at a directory the product owns", p, names, root)
	}
	return nil
}

// filesystemRefusal decides whether an entry's bytes can be shown to lie on the SAME FILESYSTEM as the
// resolved staging root, and returns the refusal when they cannot. It is the fix for OPEN-FINDINGS
// 24STAGE-P5's fifth axis (gates/zeroize-staging/CONTRACT.md §10 obligation 10), found by measurement
// rather than by inspection.
//
// WHAT §7's FIX GOT WRONG, and it is the FIFTH rotation of one diagnosis: containment was described by
// PATH, then by PATH and NAME-COUNT, and never by FILESYSTEM. **A DIRECTORY TREE IS NOT A FILESYSTEM.**
// An operator who mounts a volume — a DMG, a network share, a Time Machine disk, an external drive —
// anywhere under the path they gave the appliance gets a mount point that is an ORDINARY DIRECTORY, so
// filepath.Walk descends into it; the files on it are regular files (§6's IsRegular is RIGHT about them)
// with exactly one name (§7's link count is right too); and withinDir is lexical, so it agrees. Every
// bound this file had said CONTAINED. Measured, unprivileged, no sudo, with §7's fix in place:
// ShredStagingDir returned <nil>, Gone was (true,<nil>), and the operator's file on the other volume was
// UNLINKED — a whole volume as the blast radius, on every zeroize and at every boot.
//
// THE OTHER DIRECTION IS WHY THE COMPARISON IS AGAINST THE RESOLVED ROOT and why nothing here compares
// paths: macOS firmlinks and APFS volume groups mean two paths can differ without an operator mount, and
// /var -> /private/var already cost this contract one round. resolveStagingRoot has already
// EvalSymlinks'd the root, and a device comparison done wrong refuses EVERY staging dir on the box —
// which is the worse version of 24STAGE-P1, not a cautious one. Measured on this host: a t.TempDir, /tmp
// and the repo working directory are one device.
//
// A device that could not be READ is refused on the same sentence as a link count that could not be read:
// "I could not establish it" is never "it is gone". This is the OPPOSITE reading from shredFile's
// overwriteInfeasible, deliberately and for the reason recorded there — the artefacts here are
// OPERATOR-supplied and the question is whether this directory can be certified clean.
func filesystemRefusal(root, p string, info os.FileInfo, rootDev uint64) error {
	dev, ok := deviceOf(info)
	if !ok {
		return fmt.Errorf("%s: is a %s whose FILESYSTEM cannot be read on this platform, so it cannot be shown "+
			"to lie on the same filesystem as the staging directory %q — it was NOT overwritten and NOT "+
			"destroyed, and the directory cannot be certified free of mission plaintext while it is there",
			p, entryKindName(info.Mode()), root)
	}
	if dev != rootDev {
		return fmt.Errorf("%s: is a %s on a DIFFERENT FILESYSTEM (device %d) from the staging directory %q "+
			"(device %d) — something is mounted under the path this appliance was pointed at. It was NOT "+
			"overwritten, NOT removed and NOT descended into: a directory tree is not a filesystem, and these "+
			"bytes cannot be shown to be the mission's. Unmount it, or point --provision-staging-dir at a "+
			"directory the product owns", p, entryKindName(info.Mode()), dev, root, rootDev)
	}
	return nil
}

// scanStagingDir is the ONE traversal, and it now classifies. See stagingScan.
//
// A dir that does not exist yields nothing and no error: nothing is there, which is the question being
// asked. A dir that cannot be READ is an error, because "I could not look" is never "it is gone".
func scanStagingDir(dir string) stagingScan {
	var sc stagingScan
	if dir == "" {
		return sc
	}

	root, rerr := resolveStagingRoot(dir)
	if rerr != nil {
		sc.unknown = append(sc.unknown, rerr)
		return sc
	}
	if root == "" {
		return sc
	}

	// The BOUND for obligation 10, read once from the resolved root. A root whose own filesystem cannot be
	// established is not a bound at all, so nothing under it may be destroyed — the same treatment
	// obligation 5 gives a link count that cannot be read, for the same reason.
	rootInfo, rierr := os.Lstat(root)
	if rierr != nil {
		sc.unknown = append(sc.unknown, fmt.Errorf("staging dir %q (resolved to %q): cannot tell what it is: %w",
			dir, root, rierr))
		return sc
	}
	rootDev, rootDevOK := deviceOf(rootInfo)
	if !rootDevOK {
		sc.unknown = append(sc.unknown, fmt.Errorf("staging dir %q (resolved to %q): its FILESYSTEM cannot be "+
			"read on this platform, so nothing under it can be shown to belong to it and nothing was "+
			"destroyed", dir, root))
		return sc
	}

	// filepath.Walk, not one ReadDir: a subdirectory is as durable as the top level, and an artefact moved
	// into one is exactly the rename-instead-of-destroy that a name list cannot catch. Walk does not follow
	// symlinks, which is what makes the classification below the only place link-following is decided.
	werr := filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			// A directory we cannot descend into may hold mission plaintext. Recorded, never skipped
			// silently — this is the branch where an absence would be inferred from a failure to look.
			sc.unknown = append(sc.unknown, fmt.Errorf("%s: cannot be examined for mission plaintext: %w", p, err))
			return nil
		}
		if info == nil {
			return nil
		}

		// OBLIGATION 10, and it is asked of EVERY entry rather than only of the regular files. A symlink on
		// a mounted volume is removed by the prune loop, and os.Remove on it writes to that volume's
		// directory; a mount POINT is where the tree stops being one filesystem, so it is refused and NOT
		// descended into — walking it would drag a network share or a Time Machine volume into a boot sweep
		// that runs unauthenticated at every boot. The root itself is the bound and cannot be outside it.
		if p != root {
			if refusal := filesystemRefusal(root, p, info, rootDev); refusal != nil {
				sc.refusals = append(sc.refusals, refusal)
				if info.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
		}

		if info.IsDir() {
			return nil
		}
		switch {
		case info.Mode().IsRegular():
			// IsRegular, not !IsDir. That one word is 24STAGE-P3.
			//
			// ...and being right about the KIND is not being right about the BOUND, which is 24STAGE-P4: a
			// second name for these bytes puts them outside this destruction's scope while the entry itself
			// stays a perfectly ordinary regular file. The check sits HERE, between the classification and
			// the append, because sc.plaintext is the only set shredFile is ever pointed at and this is the
			// only place a regular file joins it — so the destruction and the observation inherit the bound
			// from the one traversal instead of each deciding it.
			if refusal := containmentRefusal(root, p, info); refusal != nil {
				sc.refusals = append(sc.refusals, refusal)
				break // NOT plaintext this destruction may touch. See containmentRefusal.
			}
			sc.plaintext = append(sc.plaintext, p)
		case info.Mode()&os.ModeSymlink != 0:
			sc.classifyLink(root, p)
		default:
			// A device node, a socket or a fifo. None of them is the mission's plaintext, and a fifo is
			// actively hostile to the destruction: shredFile's os.OpenFile(p, O_WRONLY, 0) BLOCKS FOREVER
			// on a named pipe with no reader, which would hang the one irreversible act in the product
			// with no timeout anywhere on the path. Reported, because "there is something here I did not
			// handle" is not "it is gone".
			sc.refusals = append(sc.refusals, fmt.Errorf("%s: is a %s, not a file — it was NOT opened and "+
				"NOT destroyed, and the staging directory cannot be certified clean while it is there",
				p, entryKindName(info.Mode())))
		}
		return nil
	})
	if werr != nil {
		sc.unknown = append(sc.unknown, fmt.Errorf("walking staging dir %q: %w", root, werr))
	}
	return sc
}

// ShredStagingDir destroys every mission-plaintext artefact under the provisioning staging directory: the
// promoted corpus (<staging>/corpus.db, os.Rename'd there by provision_ingest.go), any partially-written
// temp corpus the separate ingestion program left behind, and EVERY sqlite sidecar of each — the measured
// survivor of the bare `_ = os.Remove(tmpPath)` was corpus.db.staging-wal, 1330792 bytes, canary_hits=476,
// mode -rw-r--r--, with the mission's paragraphs recoverable by `strings`.
//
// Destruction is shredFile's — overwrite, then unlink — not a bare os.Remove, which names no sidecar,
// performs no overwrite, and leaves the bytes on the medium until something else happens to write over
// them. That is 24STAGE-P2 in one character.
//
// ITS ERROR IS NEVER DISCARDED: it names every path that was still there afterwards, and it returns nil IF
// AND ONLY IF nothing carrying mission content remains anywhere under dir. A dir that does not exist is
// nil; a dir that cannot be read is an error.
//
// EVERY artefact is attempted, including the ones after a failure — the same rule shredDBFiles applies to
// the sidecars and core/cryptoshred applies to the halves, for the same reason: an artefact that cannot be
// unlinked is not a reason to leave the one beside it readable, and the refusal cannot name every survivor
// unless every path was tried. Half a shred reported honestly beats no shred reported honestly.
//
// IT IS BOUNDED BY dir (24STAGE-P3 obligation 3, CONTRACT.md §6). Only REGULAR files are ever handed to
// shredFile, because shredFile opens O_WRONLY and open(2) follows a symlink — so a link inside the staging
// dir used to have its target overwritten with random bytes wherever on the box that target lived, and the
// whole call reported nil. A destruction that is too STRONG destroys the operator's own data and claims
// success; on an appliance whose one irreversible act is this one, that is not the smaller failure. See
// stagingScan and classifyLink for what happens to everything that is not a file.
func ShredStagingDir(dir string) error {
	// Scan BEFORE destroying: removing entries from a directory that filepath.Walk is mid-read of is a
	// race with the readdir buffer, and the traversal is also the thing this function must not get wrong.
	sc := scanStagingDir(dir)

	var survivors []error
	for _, p := range sc.plaintext {
		if err := shredFile(p); err != nil {
			survivors = append(survivors, err)
		}
	}
	// The link entries LAST, so their targets under dir have already been shredded on their own walk
	// entries. os.Remove, never shredFile: there are no bytes here to overwrite, and shredFile's open(2)
	// would follow the link back out of the bound this loop exists to respect.
	for _, p := range sc.prunable {
		if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
			survivors = append(survivors, fmt.Errorf("%s: the entry could not be removed: %w", p, err))
		}
	}
	survivors = append(survivors, sc.refusals...)
	survivors = append(survivors, sc.unknown...)
	return errors.Join(survivors...)
}

// stagingPlaintextGone reports whether ANYTHING remains under dir. It is the fourth half's INDEPENDENT
// observation (gates/zeroize-staging/CONTRACT.md §3): it must not consult, cache or be derived from
// whatever the destruction returned, and it must be able to DISAGREE with it — which is why it re-walks the
// filesystem rather than being handed a result. "Destroy returned nil" is precisely the evidence
// 24ZERO-P2/P3 exist to stop accepting, and it is what the pass-37 measurement caught: Shred returned
// <nil>, Survived was empty, and the canary was still readable.
//
// It reports (false, nil) for something still present, and a non-nil error when it cannot tell — which is
// never "it is gone". It never returns (true, err). This is the direction in which being wrong is
// unrecoverable: a confirm boundary that answers {"zeroized":true} because it could not look is worse than
// one that answers nothing.
//
// 24STAGE-P3 obligation 2 — A VANISHED LINK IS NOT A VANISHED CORPUS. The measured defect was here as much
// as in the destruction: the staging path was a symlink, the destruction unlinked it, and this function's
// re-walk then got ErrNotExist over the path and returned (true, nil) — an absence inferred from the
// disappearance of a NAME rather than of the mission's bytes. It cannot happen now for a structural reason
// rather than a careful one: resolveStagingRoot never treats the configured path as an artefact, so there
// is nothing for the destruction to unlink out from under this observation.
func stagingPlaintextGone(dir string) (bool, error) {
	sc := scanStagingDir(dir)
	if len(sc.unknown) > 0 {
		return false, errors.Join(sc.unknown...) // "I cannot tell" is never "it is gone"
	}
	if len(sc.refusals) > 0 {
		// This is the DISAGREEMENT CONTRACT.md §3 requires Gone to be capable of, on the axis §6 says it
		// must now be tested: the destruction may have returned nil over everything it could REACH, and
		// reachability is precisely what is in question. A path leading out of the staging dir is somewhere
		// this observation is not allowed to look and not allowed to guess about.
		return false, errors.Join(sc.refusals...)
	}
	if len(sc.plaintext) > 0 || len(sc.prunable) > 0 {
		return false, nil
	}
	return true, nil
}

// StagingHalf returns the provisioning staging directory as the crypto-shred's FOURTH half, alongside the
// Secure-Enclave wrapping key, the wrapped-DEK blob (24ZERO-P2) and the mission's working plaintext
// (24ZERO-P3, SealedStore.ShredHalf).
//
// WHY IT IS A HALF AT ALL. The promoted staging corpus is mission plaintext on DURABLE storage, and it has
// no destroyer anywhere else in the product on the paths that matter: all six of ReopenCorpus's fail-closed
// exits sit upstream of the only ShredCorpusFile call, so an operator who gets a 500 keeps a decrypted
// corpus on the disk; process death between the promote and the reopen leaves it with no destroyer at all;
// and docs/00 §3 says "one zeroize renders the whole workspace unrecoverable". A zeroize that does not
// reach it makes that sentence false.
//
// The reopen's own destroy-on-every-exit obligation (ReopenCorpus) closes the window BETWEEN the promote
// and the reopen; this half is what makes the ZEROIZE whole. Both, or the finding is only half closed —
// CONTRACT.md §2, recorded there so the decision stays contestable.
func StagingHalf(dir string) cryptoshred.Half {
	return cryptoshred.Half{
		// Verbatim and operator-facing: this is what an operator reads in the 500 body when this half
		// survives, and it is the only thing telling them WHICH copy of their mission is still on the box.
		// "provisioned staging corpus" and "working plaintext" have different remedies.
		Name:    "provisioned staging corpus",
		Destroy: func() error { return ShredStagingDir(dir) },
		Gone:    func() (bool, error) { return stagingPlaintextGone(dir) },
	}
}
