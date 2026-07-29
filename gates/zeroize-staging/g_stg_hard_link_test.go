//go:build gate

// G-STG-j — THE BOUND IS AN INODE, NOT A PATH. Reviewer-authored 2026-07-29 against OPEN-FINDINGS
// 24STAGE-P4 (HIGH, prover pass 39), BEFORE any fix exists. See CONTRACT.md §7; this file does not restate it.
//
// MEASURED (prover pass 39, RUN on a clone of 150d7a3 with the product code unmodified): `os.Link` instead
// of `os.Symlink` — one character in the plant — and
//
//	entry .../stage/corpus.db.staging: IsRegular=true mode=-rw-------
//	ShredStagingDir returned: <nil>
//	the operator's file OUTSIDE the staging dir now reads "\x82\x1e|I\xe5l\xe3.\xcf\x14مQǚ…"
//	Gone=(true,<nil>)  ->  cryptoshred.Shred reports success  ->  200 {"zeroized":true}
//
// WHY THE FIX FOR 24STAGE-P3 DOES NOT COVER THIS, and it is not an oversight in the fix: `IsRegular()` is
// not WRONG about a hard link, it is RIGHT. A second name for a file IS a regular file. The classification
// axis §6 added is fine; the axis that is missing is the one obligation 3 is written on — containment is
// tested by PATH (`withinDir`, applied only to symlink TARGETS), and a hard link is not path-contained.
// shredFile opens the entry O_WRONLY and the random bytes land on the shared inode, wherever else on the
// box that inode is named.
//
// WHY THIS GATE'S FIXTURE IS NOT G-STG-h's, which is the reusable part and the third rotation of one
// diagnosis in this contract:
//
//	row 1 — the contract enumerated N artefacts to destroy and never checked N was the whole EXTENSION.
//	row 3 — it described that extension by CONTENT and never by TYPE. Fix: IsRegular().
//	row 4 — it describes containment by PATH and never by INODE. G-STG-h's fixture holds the LINK KIND
//	        constant exactly as §4's five fixtures held the entry TYPE constant. Its own comment says "it
//	        does not matter how it got there — an operator's symlink, a restore, a shared directory" and
//	        then expresses the property with ONE link mechanism.
//
// So this gate varies the LINK KIND. And there is no line to mutate: every mutant in this unit perturbs the
// symlink classification, which is the code that EXISTS. A missing containment axis is not a mutable line,
// the same way a missing half was not (row 1).
package staging

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/core/cryptoshred"
	"superconductor/services/knowledge"
)

func TestG_STG_j_TheShredIsBoundedByInodeNotByPath(t *testing.T) {
	// THE FINDING. A hard link inside the staging dir whose other name is an operator file outside it.
	//
	// FIX-AGNOSTIC on mechanism, not on outcome: the product may answer this any way it likes provided the
	// operator's bytes are untouched AND the zeroize does not report success. What it may not do is what
	// HEAD does — overwrite them and answer {"zeroized":true} — and it may not silently unlink the staging
	// name and report the workspace unrecoverable either, because the mission's bytes would still be
	// readable at the other name and nothing in the product can tell that name from the operator's own.
	// (CONTRACT.md §7 records that decision and the alternative it forecloses.)
	t.Run("a_hard_link_out_of_the_staging_dir_is_not_destroyed_through", func(t *testing.T) {
		base := t.TempDir()
		dir := filepath.Join(base, "staging")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}

		// An operator file with nothing to do with the mission, not under the staging dir.
		outside := filepath.Join(base, "operator", "notes.txt")
		const notes = "OPERATOR FILE: not the mission's, not the product's, and not under the staging dir. " +
			"Reachable from inside it only because something made a second name for it."
		if err := os.MkdirAll(filepath.Dir(outside), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(outside, []byte(notes), 0o644); err != nil {
			t.Fatal(err)
		}

		// A real artefact, so the destruction has genuine work to do and cannot pass by refusing to run.
		corpus := filepath.Join(dir, "corpus.db")
		plantCorpusAt(t, corpus)

		// ...and the entry. os.Link, not os.Symlink — that is the whole of 24STAGE-P4. The product writes
		// neither (VERIFIED by the prover: the only os.Link in the tree is core/dekblob/dekblob.go:245,
		// temp+link inside the blob dir), so this is an operator artefact exactly as G-STG-h's link is.
		entry := filepath.Join(dir, "corpus.db.staging")
		if err := os.Link(outside, entry); err != nil {
			t.Skipf("G-STG-j: this filesystem cannot create a hard link (%v) — the property is real; this "+
				"host cannot express it.", err)
		}

		// THE FIXTURE IS THE FINDING, so it is asserted rather than assumed: the entry must be a bona fide
		// REGULAR file. If it is not, the mutation this gate is about has not been constructed and a pass
		// would mean nothing.
		fi, lerr := os.Lstat(entry)
		if lerr != nil {
			t.Fatalf("G-STG-j SETUP: %v", lerr)
		}
		if !fi.Mode().IsRegular() {
			t.Fatalf("G-STG-j SETUP: %s is %v, not a regular file — the point of this gate is that the "+
				"entry IS one and the entry-type classification is therefore right about it.", entry, fi.Mode())
		}

		// The operator fires zeroize. One Shred over the half, exactly as shredEffect composes it — so this
		// observes Destroy AND Gone AND the verdict the confirm boundary reports, which is the chain the
		// prover measured end to end.
		serr := cryptoshred.Shred(knowledge.StagingHalf(dir))

		got, rerr := os.ReadFile(outside)
		if rerr != nil {
			t.Fatalf("G-STG-j FAILED (24STAGE-P4): the zeroize DESTROYED %s — a file outside the staging "+
				"directory the shred is scoped to (%v). It was reached through a HARD LINK, so the entry was "+
				"a regular file and the entry-type classification was right about it; what is missing is the "+
				"bound. Verdict returned: %v.", outside, rerr, serr)
		}
		if string(got) != notes {
			t.Fatalf("G-STG-j FAILED (24STAGE-P4): the operator's file at %s was OVERWRITTEN with random "+
				"bytes (%d bytes now, want the original %d), and the zeroize reported %v (Survived=%v).\n\n"+
				"shredFile opens the entry O_WRONLY and writes random bytes over it (seal_db.go:53-66). The "+
				"entry is a SECOND NAME for this file, so the overwrite lands on the shared inode wherever "+
				"else it is named; only the os.Remove lands on the name inside the staging dir. "+
				"withinDir — the containment test — is only ever applied to symlink TARGETS, and a hard link "+
				"has no target to resolve.\n\n"+
				"Measured verbatim by prover pass 39, with Gone=(true,<nil>) after it, so "+
				"/v1/operator/zeroize answers 200 {\"zeroized\":true} over the wreckage. This runs on every "+
				"zeroize AND at every boot, unauthenticated, with no operator in the loop (cmd/scd/main.go).",
				outside, len(got), len(notes), serr, cryptoshred.Survived(serr))
		}

		// THE VERDICT. Bytes intact is half the property: an appliance that silently declines to destroy
		// something it found, and answers "unrecoverable" anyway, is 24STAGE-P1's shape (docs/00 §3 — "one
		// zeroize renders the whole workspace unrecoverable"). A link count greater than one means the
		// destruction cannot establish that these bytes lie inside the root, and "I could not establish it"
		// is never "it is gone".
		if serr == nil {
			t.Fatalf("G-STG-j FAILED: the operator's bytes survived (correct) and the zeroize returned nil, "+
				"so /v1/operator/zeroize answers 200 {\"zeroized\":true}. The staging directory held an entry "+
				"whose bytes the product could not prove were inside %s — that is a refusal to be NAMED, not "+
				"a clean sweep. An operator told the workspace is unrecoverable does not go looking for it "+
				"again.", dir)
		}
		if !strings.Contains(serr.Error(), entry) && !strings.Contains(serr.Error(), "corpus.db.staging") {
			t.Errorf("G-STG-j FAILED: the refusal does not name the entry it could not sweep (%v). The "+
				"operator's remedy is to go and look at that path; a refusal they cannot act on is a 500 with "+
				"no instruction in it (gates/zeroize-shred/CONTRACT.md Forbidden #4).", serr)
		}

		// ANTI-VACUITY, half one: refusing the entry is not a licence to abandon the artefact beside it.
		// "Every artefact is attempted, including the ones after a failure" — the rule cryptoshred.Shred
		// applies to the halves and ShredStagingDir to the artefacts. A fix that bails out of the whole
		// directory on the first entry it cannot classify leaves the mission's corpus readable.
		if b, cerr := os.ReadFile(corpus); cerr == nil && strings.Contains(string(b), stgCanary) {
			t.Errorf("G-STG-j FAILED (anti-vacuity): the mission's corpus at %s is STILL READABLE. Whatever "+
				"the product does about the multiply-linked entry beside it, the ordinary artefact must still "+
				"be destroyed — half a shred reported honestly beats no shred reported honestly, and this is "+
				"the half that is mission plaintext.", corpus)
		}
	})

	// ANTI-VACUITY, half two, and it is the half the row names: VARY THE LINK KIND, NOT THE LINK TARGET.
	// A fix that refuses any regular file whose containment it cannot prove cheaply — or that simply stops
	// shredding — passes everything above for free and makes this an appliance that can never complete a
	// zeroize, which is the WORSE version of 24STAGE-P1 rather than a cautious one. An ordinary staging
	// directory, whose artefacts have exactly one name each, must still shred clean and report nil.
	t.Run("ordinary_single_named_artefacts_are_still_destroyed_and_reported_clean", func(t *testing.T) {
		dir := t.TempDir()
		plantCorpusAt(t, filepath.Join(dir, "corpus.db"))
		plantCorpusAt(t, filepath.Join(dir, "corpus.db-wal"))
		plantCorpusAt(t, filepath.Join(dir, "corpus.db.staging"))
		plantCorpusAt(t, filepath.Join(dir, "nested", "corpus.db"))

		if serr := cryptoshred.Shred(knowledge.StagingHalf(dir)); serr != nil {
			t.Fatalf("G-STG-j FAILED (anti-vacuity CONTROL): the zeroize refused over an ORDINARY staging "+
				"directory: %v (Survived=%v). Whatever the fix does about a second name, a file with one "+
				"name must still be destroyed and reported clean.", serr, cryptoshred.Survived(serr))
		}
		if hits := canaryHits(t, dir); len(hits) > 0 {
			t.Fatalf("G-STG-j FAILED (anti-vacuity CONTROL): the zeroize reported the ordinary staging "+
				"directory clean and the mission's text is readable in %v.", hits)
		}
	})
}
