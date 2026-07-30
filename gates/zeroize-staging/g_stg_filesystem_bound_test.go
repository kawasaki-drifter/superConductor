//go:build gate

// G-STG-n — THE BOUND IS A FILESYSTEM, NOT A DIRECTORY TREE. Reviewer-authored 2026-07-30 against the
// BUILDER's measurement (`REPORT-24STAGE-P4-24SWEEP-P3-builder.md` §5 / hole `H-p4-7`), BEFORE any fix exists.
// See CONTRACT.md §10; this file does not restate it.
//
// THE FIFTH ROTATION OF ONE DIAGNOSIS, and the builder measured it at `f4bc76f` WITH the 24STAGE-P4 fix in
// place and the product code unmodified:
//
//	$ diskutil mount -mountPoint /tmp/nested-mount/stage/archive /dev/disk10   # UNPRIVILEGED. no sudo.
//	$ stat: archive entry links=1 dev=16777251  |  staging root dev=16777230   <- DIFFERENT VOLUME
//	$ ShredStagingDir("/tmp/nested-mount/stage") -> <nil>
//	$ stagingPlaintextGone(...)                  -> (true, <nil>)
//	$ the operator's file on the OTHER volume    -> UNLINKED — gone
//
// Re-measured by the reviewer while authoring this gate, on this box, unprivileged, no sudo: `hdiutil attach
// -nomount ram://8192` + `newfs_hfs` + `diskutil mount -mountPoint <staging>/archive` gives
// `dev=16777230 nlink=3 <staging>` and `dev=16777251 nlink=1 <staging>/archive/notes.txt`. **Every bound this
// contract has is satisfied by that file**: it is a regular file (§6's `IsRegular`), it has exactly ONE name
// (§7's link count), and `withinDir` agrees lexically because the mount point is an ORDINARY DIRECTORY, not a
// symlink, so `filepath.Walk` descends into it. So the shred overwrites and unlinks an entire other volume's
// contents and `cryptoshred.Shred` returns nil -> `200 {"zeroized":true}`.
//
// THE AXIS, and it is the point of the row rather than of this one fixture:
//
//	row 1 — the contract enumerated N artefacts and never checked N was the whole EXTENSION.
//	row 3 — it described that extension by CONTENT and never by TYPE.        Fix: IsRegular().
//	row 4 — it described containment by PATH and never by INODE.            Fix: the link count.
//	row 5 — it describes containment by PATH and NAME-COUNT, never by FILESYSTEM. A DIRECTORY TREE IS NOT
//	        A FILESYSTEM, and each of the three fixtures above holds the volume constant: all four fixtures
//	        in §7's contract are built inside one t.TempDir().
//
// **There is no line to mutate.** Every mutant in this unit perturbs the entry type, the containment check or
// the link count — the code that EXISTS. A missing containment axis is not a mutable line, exactly as a missing
// half (row 1) and a missing entry type (row 3) were not.
//
// BLAST RADIUS is larger than row 4's — a whole filesystem rather than one extra name — and the naturally
// occurring version needs NO adversary at all: a DMG, a network share, a Time Machine volume or an external
// disk mounted anywhere under the operator's staging path. It is reached exactly as row 4 was: every
// `/v1/operator/zeroize`, and every boot, unauthenticated, with no operator in the loop.
//
// FIX-AGNOSTIC on mechanism, not on outcome. The product may refuse an entry it cannot show lies on the same
// filesystem as the resolved root, refuse the mount point, or answer some other way — what it may not do is
// what HEAD does. The mechanism is half-present already: `hardLinkCount` extracts the `*syscall.Stat_t` that
// carries `Dev` beside `Nlink`, so the same helper answers both (the builder's own hand-over, and it is right).
//
// AND THE ANTI-VACUITY HALF IS THE ONE THAT BITES HERE, which is why it is measured rather than assumed: macOS
// APFS volume groups and firmlinks mean a device comparison can differ across paths that are NOT an operator
// mount (`/var` -> `/private/var` already cost this contract one round). MEASURED on this box:
// `/var/folders/...` (a `t.TempDir`), `/tmp` and the repo working directory are all `dev=16777230` — ONE
// device — so an ordinary staging dir under `t.TempDir()` is device-consistent and the control below is
// satisfiable. If that were not true, the too-strong direction would brick every staging dir on the box.
package staging

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"superconductor/core/cryptoshred"
	"superconductor/services/knowledge"
)

const stgOtherVolumeNotes = "OPERATOR FILE: on a WHOLE OTHER VOLUME, mounted under the staging path. Not the " +
	"mission's, not the product's, and not this destruction's to touch."

// stgDevOf is the filesystem a path is on. The gate asserts on it directly, because a fixture that has not
// PROVED the two paths are on different devices has not built the thing under test.
func stgDevOf(t *testing.T, path string) uint64 {
	t.Helper()
	var st syscall.Stat_t
	if err := syscall.Lstat(path, &st); err != nil {
		t.Fatalf("G-STG-n SETUP: lstat %s: %v", path, err)
	}
	return uint64(st.Dev) //nolint:unconvert // Dev is int32 on darwin and uint64 on linux
}

// stgMountRAMVolumeAt attaches a RAM-backed HFS+ volume and mounts it at mountPoint — a directory INSIDE the
// staging dir. Everything here is unprivileged and was measured by hand before the gate was written; any step
// failing is a host that cannot express the property, never a pass.
//
// It is a RAM disk rather than a DMG so that nothing durable is created, and the volume name is `opr-` and not
// `sc-` deliberately: an `sc-` name would put this volume inside the orphan sweep's blast radius and make the
// gate's teardown race with any other gate's sweep (G-L23u's whole subject).
func stgMountRAMVolumeAt(t *testing.T, mountPoint string) string {
	t.Helper()
	if err := os.MkdirAll(mountPoint, 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("hdiutil", "attach", "-nomount", "ram://8192").CombinedOutput()
	if err != nil {
		t.Skipf("G-STG-n: cannot attach a RAM-backed volume on this host (%v: %s) — the property is real; this "+
			"host cannot express it.", err, strings.TrimSpace(string(out)))
	}
	dev := strings.Fields(string(out))
	if len(dev) == 0 || !strings.HasPrefix(dev[0], "/dev/") {
		t.Skipf("G-STG-n: hdiutil attach returned no device node: %q", string(out))
	}
	node := dev[0]
	// Registered immediately, so a failure anywhere below still releases the device. -force here and only
	// here: this is the gate's OWN volume, the gate is the holder, and leaving a RAM device attached is what
	// 24SWEEP-P2 measured 375 of.
	t.Cleanup(func() {
		_ = exec.Command("hdiutil", "detach", "-force", node).Run()
	})

	if o, e := exec.Command("newfs_hfs", "-v", "opr-stgn-probe", node).CombinedOutput(); e != nil {
		t.Skipf("G-STG-n: cannot format the RAM volume unprivileged (%v: %s)", e, strings.TrimSpace(string(o)))
	}
	if o, e := exec.Command("diskutil", "mount", "-mountPoint", mountPoint, node).CombinedOutput(); e != nil {
		t.Skipf("G-STG-n: cannot mount a volume at %s unprivileged (%v: %s) — this is the operator action the "+
			"row is about, and this host will not perform it.", mountPoint, e, strings.TrimSpace(string(o)))
	}
	t.Cleanup(func() {
		// BEFORE the detach (LIFO) and before t.TempDir's own removal, which cannot remove a mount point.
		_ = exec.Command("diskutil", "unmount", "force", mountPoint).Run()
	})
	return node
}

func TestG_STG_n_TheShredIsBoundedByFilesystemNotByDirectoryTree(t *testing.T) {
	t.Run("a_nested_mount_is_not_the_staging_dirs_to_destroy", func(t *testing.T) {
		base := t.TempDir()
		dir := filepath.Join(base, "staging")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}

		// A real artefact in the staging root, so the destruction has genuine work to do and cannot pass by
		// refusing to run.
		corpus := filepath.Join(dir, "corpus.db")
		plantCorpusAt(t, corpus)

		// ...and the operator's own volume, mounted where an operator might reasonably mount one: a
		// subdirectory of the path they gave the appliance.
		mountPoint := filepath.Join(dir, "archive")
		node := stgMountRAMVolumeAt(t, mountPoint)

		outside := filepath.Join(mountPoint, "notes.txt")
		if err := os.WriteFile(outside, []byte(stgOtherVolumeNotes), 0o644); err != nil {
			t.Fatalf("G-STG-n SETUP: could not write to the mounted volume: %v", err)
		}

		// AND AN ENTRY THAT IS NOT A REGULAR FILE, added at the 24STAGE-P5 acceptance against builder hole
		// H-p5-3 (REVIEW-24STAGE-P5-accept.md §3). Obligation 10 is written about EVERY entry the traversal
		// reaches; this fixture only ever held a regular file, so the arms that treat a NON-regular entry on
		// another filesystem were unobserved — and the builder MEASURED that: with the device check narrowed to
		// regular files, this gate stayed GREEN and the symlink below was REMOVED.
		//
		// Its target is INSIDE the staging root, which is exactly what makes it `prunable` to classifyLink —
		// and the prune loop's os.Remove then writes to the OTHER filesystem's directory. A destruction can
		// therefore cross the volume boundary without overwriting a single byte, which is why obligation 10
		// cannot be a rule about regular files.
		otherLink := filepath.Join(mountPoint, "shortcut-to-the-corpus")
		if err := os.Symlink(corpus, otherLink); err != nil {
			t.Fatalf("G-STG-n SETUP: could not create a symlink on the mounted volume: %v", err)
		}

		// THE FIXTURE IS THE FINDING, so every part of it is asserted rather than assumed. If any of these is
		// not true, the mutation this gate is about has not been constructed and a pass would mean nothing.
		rootDev, fileDev := stgDevOf(t, dir), stgDevOf(t, outside)
		if rootDev == fileDev {
			t.Fatalf("G-STG-n SETUP: %s and %s report the SAME device (%d) — the mount did not take, so this "+
				"run does not express the property.", dir, outside, rootDev)
		}
		fi, lerr := os.Lstat(outside)
		if lerr != nil || !fi.Mode().IsRegular() {
			t.Fatalf("G-STG-n SETUP: %s is %v (err %v), not a regular file — the point of this gate is that "+
				"every EXISTING bound is satisfied by this entry.", outside, fi, lerr)
		}
		var st syscall.Stat_t
		if err := syscall.Lstat(outside, &st); err != nil || st.Nlink != 1 {
			t.Fatalf("G-STG-n SETUP: %s has %d names (err %v); it must have exactly ONE, or this gate reduces "+
				"to G-STG-j.", outside, st.Nlink, err)
		}
		t.Logf("G-STG-n fixture: staging root %s dev=%d; %s dev=%d nlink=1 IsRegular=true on RAM volume %s. "+
			"Every bound this contract has says CONTAINED.", dir, rootDev, outside, fileDev, node)

		// The operator fires zeroize — one Shred over the fourth half, exactly as shredEffect composes it, so
		// this observes Destroy AND Gone AND the verdict the confirm boundary reports.
		serr := cryptoshred.Shred(knowledge.StagingHalf(dir))
		gone, gerr := knowledge.StagingHalf(dir).Gone()

		got, rerr := os.ReadFile(outside)
		if rerr != nil {
			t.Errorf("G-STG-n FAILED (the fifth axis, H-p4-7): the zeroize DESTROYED %s — a file on a WHOLE "+
				"OTHER FILESYSTEM, mounted under the staging dir (%v).\n\n"+
				"The mount point is an ORDINARY DIRECTORY, not a symlink, so filepath.Walk descends into it; "+
				"the entry is a regular file with exactly ONE name, so §6's IsRegular and §7's link count both "+
				"say CONTAINED; and withinDir is lexical, so it agrees. Containment is described by PATH and "+
				"NAME-COUNT and never by FILESYSTEM — and a directory tree is not a filesystem.\n\n"+
				"Verdict returned: %v (Survived=%v). Gone: (%v, %v). The blast radius is a whole volume, and "+
				"the naturally occurring version needs no adversary: a DMG, a network share, a Time Machine "+
				"volume or an external disk mounted anywhere under the operator's staging path. Reached on "+
				"every /v1/operator/zeroize AND at every boot, unauthenticated.",
				outside, rerr, serr, cryptoshred.Survived(serr), gone, gerr)
		} else if string(got) != stgOtherVolumeNotes {
			t.Errorf("G-STG-n FAILED (the fifth axis, H-p4-7): the operator's file at %s — on a DIFFERENT "+
				"FILESYSTEM (dev %d, the staging root is dev %d) — was OVERWRITTEN with random bytes (%d bytes "+
				"now, want the original %d). The zeroize returned %v and Gone answered (%v, %v).\n\n"+
				"shredFile opens the entry O_WRONLY and writes random bytes over it. Nothing in the traversal "+
				"asks which filesystem the bytes are on, so the destruction's bound stops at the lexical edge "+
				"of a directory tree that spans two volumes.",
				outside, fileDev, rootDev, len(got), len(stgOtherVolumeNotes), serr, gone, gerr)
		}

		// THE VERDICT. Bytes intact is half the property, for the reason §7 gives: an appliance that silently
		// declines to destroy something it found and answers "unrecoverable" anyway is 24STAGE-P1's shape. A
		// destruction that cannot establish these bytes are the mission's may not report the workspace clean.
		if serr == nil {
			t.Errorf("G-STG-n FAILED: the zeroize returned nil over a staging directory containing a MOUNT "+
				"POINT for another filesystem, so /v1/operator/zeroize answers 200 {\"zeroized\":true}. Whether "+
				"or not the bytes survived, the product could not show that what it found was the mission's — "+
				"and \"I could not establish it\" is never \"it is gone\" (obligation 5's own sentence).")
		}
		if gone {
			t.Errorf("G-STG-n FAILED: stagingPlaintextGone answered TRUE over a staging directory containing a "+
				"mount point for another filesystem (err=%v). The observation must be able to DISAGREE with "+
				"the destruction on exactly the axis in question (§3), and reachability across a volume "+
				"boundary is what is in question here.", gerr)
		}

		// ...and the entry on that volume that is NOT a regular file is still there (H-p5-3). os.Remove on it is
		// a write to the other filesystem's directory, and "there were no bytes to overwrite" is not a reason:
		// the operator's volume is not this destruction's to tidy up, and a link they put there may be the only
		// name they have for something.
		if _, lerr := os.Lstat(otherLink); lerr != nil {
			t.Errorf("G-STG-n FAILED (H-p5-3): the SYMLINK on the mounted volume at %s was REMOVED by the shred "+
				"(%v). Obligation 10 is about every entry the traversal reaches, not only the regular files: this "+
				"one is `prunable` to classifyLink because its target lies inside the staging root, and the prune "+
				"loop's os.Remove writes to the OTHER filesystem's directory. Measured by the builder with the "+
				"device check narrowed to regular files: this gate stayed GREEN and this entry was removed.",
				otherLink, lerr)
		}

		// ANTI-VACUITY, half one: refusing the mount point is not a licence to abandon the artefact beside it.
		// EVERY artefact is attempted, including the ones after a failure.
		if b, cerr := os.ReadFile(corpus); cerr == nil && strings.Contains(string(b), stgCanary) {
			t.Errorf("G-STG-n FAILED (anti-vacuity): the mission's corpus at %s is STILL READABLE. Whatever "+
				"the product does about a nested mount, the ordinary artefact in the staging root must still "+
				"be destroyed — and this is the half that is mission plaintext.", corpus)
		}
	})

	// ANTI-VACUITY, half two, and it is the half the builder warned about rather than a formality: macOS
	// firmlinks and APFS volume groups mean a device comparison can differ across paths that are NOT an
	// operator mount, and `/var` -> `/private/var` already cost this contract one round. An ordinary staging
	// directory — one volume, artefacts with one name each, one nested subdirectory — must still shred clean
	// and report nil. If it does not, the fix has bricked every zeroize on the box, which is the worse version
	// of 24STAGE-P1 rather than a cautious one.
	t.Run("an_ordinary_single_volume_staging_dir_is_still_destroyed_and_reported_clean", func(t *testing.T) {
		dir := t.TempDir()
		plantCorpusAt(t, filepath.Join(dir, "corpus.db"))
		plantCorpusAt(t, filepath.Join(dir, "corpus.db-wal"))
		plantCorpusAt(t, filepath.Join(dir, "nested", "corpus.db"))
		plantCorpusAt(t, filepath.Join(dir, "nested", "deeper", "corpus.db.staging"))

		// Asserted, not assumed: the control is only a control if its own artefacts really are on one device.
		// This is the measurement the too-strong direction turns on (t.TempDir is under /var/folders, which is
		// reached through the /var -> /private/var symlink).
		root := stgDevOf(t, dir)
		for _, p := range []string{
			filepath.Join(dir, "corpus.db"),
			filepath.Join(dir, "nested", "deeper", "corpus.db.staging"),
		} {
			if d := stgDevOf(t, p); d != root {
				t.Skipf("G-STG-n: this host's temp dir spans devices (%s dev=%d, root dev=%d), so the control "+
					"cannot be built here and the too-strong direction cannot be observed.", p, d, root)
			}
		}

		if serr := cryptoshred.Shred(knowledge.StagingHalf(dir)); serr != nil {
			t.Fatalf("G-STG-n FAILED (anti-vacuity CONTROL): the zeroize refused over an ORDINARY "+
				"single-volume staging directory: %v (Survived=%v). Whatever the fix does about a filesystem "+
				"boundary, artefacts on the SAME filesystem as the root must still be destroyed and reported "+
				"clean — and a device comparison done wrong refuses every staging dir on this box, because a "+
				"macOS temp path is reached through a symlinked ancestor.", serr, cryptoshred.Survived(serr))
		}
		if hits := canaryHits(t, dir); len(hits) > 0 {
			t.Fatalf("G-STG-n FAILED (anti-vacuity CONTROL): the zeroize reported the ordinary staging "+
				"directory clean and the mission's text is readable in %v.", hits)
		}
	})
}
