//go:build gate

// G-STG-g, G-STG-h — THE ENTRY TYPE. Reviewer-authored 2026-07-29 against OPEN-FINDINGS 24STAGE-P3 (HIGH,
// prover pass 38), BEFORE any fix exists. See CONTRACT.md §6; this file does not restate it.
//
// 24STAGE-P1 reproduced itself INSIDE the unit that fixed it. Every fixture in CONTRACT.md §4 describes
// the staging dir's contents by CONTENT — canary-bearing corpus.db / -wal / .staging — and never by TYPE,
// so the traversal was never handed a third kind of entry. Its only classification is info.IsDir(), and a
// symlink is neither a directory nor the plaintext it names.
//
// MEASURED (prover pass 38, RUN at the importable layer with the product's own StagingHalf, against a
// flat-dir CONTROL and a nested-dir CONTROL that both behaved correctly): a staging path whose final
// component is a SYMLINK gives Gone(before)=(false,<nil>), Destroy()=<nil>, Gone(after)=(true,<nil>),
// cryptoshred.Shred(half) = <nil> -> 200 {"zeroized":true} — while <target>/corpus.db is readable with the
// canary in it. shredFile unlinks THE LINK; stagingArtefacts then gets ErrNotExist and returns (nil,nil),
// which the observation reads as "gone".
//
// WHY THE UNIT'S OWN GATES CANNOT SEE IT, and this is the reusable part: staging_shred.go:29-32 sells ONE
// shared traversal as the safety property — "an artefact can never be shredded but not looked for, or
// looked for but not shredded" — and buys it at the exact cost of the independence CONTRACT.md §3 demands
// of Gone. Gone cannot DISAGREE about a class of entry that both observers misclassify. That is pass 36's
// "one proxy, three observers" recurring inside the unit written after it, with the proxy now shared BY
// DESIGN. So these gates vary the entry TYPE, which is the one axis every existing fixture holds constant.
package staging

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/core/cryptoshred"
	"superconductor/services/knowledge"
)

// plantCorpusAt writes a canary-bearing artefact, creating parents. Used to build the fixtures below in
// shapes plantStagingDir cannot express (a nested subdir, a directory reached through a link).
func plantCorpusAt(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("sqlite pages\x00"+stgCanary+"\x00more pages"), 0o644); err != nil {
		t.Fatalf("plant %s: %v", path, err)
	}
}

// G-STG-g — A STAGING PATH THAT IS A SYMLINK IS NOT A VANISHED CORPUS (24STAGE-P3).
//
// The verdict the operator is given and the bytes on the disk must agree, for an entry TYPE the
// destruction may mishandle — the same question G-STG-d asks, asked about a shape rather than a content.
//
// The gate is deliberately FIX-AGNOSTIC. Two honest fixes exist and it must accept either: RESOLVE the
// path and destroy what is really there, or REFUSE it as a configuration error the operator must correct.
// What it must not accept is the third answer, which is the one that shipped: "gone", over a readable
// mission. An operator who is told the workspace is unrecoverable does not go looking for it again.
func TestG_STG_g_ASymlinkedStagingPathIsNotAVanishedCorpus(t *testing.T) {
	base := t.TempDir()

	// The real staging directory, in the shape a promote plus a crashed ingest leaves it — including one
	// artefact in a NESTED subdirectory, because a fix that resolves only the top level is the same defect
	// one level down and the CONTROL below is what stops that reading from being free.
	target := filepath.Join(base, "real-staging")
	plantCorpusAt(t, filepath.Join(target, "corpus.db"))
	plantCorpusAt(t, filepath.Join(target, "corpus.db.staging-wal"))
	plantCorpusAt(t, filepath.Join(target, "nested", "corpus.db"))

	link := filepath.Join(base, "staging-link")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("G-STG-g: this filesystem cannot create a symlink (%v) — the property is real; this host "+
			"cannot express it.", err)
	}

	half := knowledge.StagingHalf(link)
	if half.Destroy == nil || half.Gone == nil {
		t.Fatal("G-STG-g: the fourth half is not wired")
	}

	// BEFORE. Three canary-bearing artefacts are reachable through this path and the observation must be
	// able to say so. "Gone" here is the whole finding: it is what makes cryptoshred.Shred report no
	// survivor however the destruction went.
	if gone, gerr := half.Gone(); gone {
		t.Errorf("G-STG-g FAILED (24STAGE-P3): three canary-bearing artefacts are reachable through the "+
			"staging path %s and the fourth half reports it GONE before anything has been destroyed "+
			"(err=%v). A symlink is not the plaintext it names.", link, gerr)
	}

	// The operator fires zeroize. One Shred over the half, exactly as shredEffect composes it.
	serr := cryptoshred.Shred(half)
	hits := canaryHits(t, target)

	if serr == nil && len(hits) > 0 {
		t.Fatalf("G-STG-g FAILED (24STAGE-P3): cryptoshred.Shred returned nil (Survived=%v) — so "+
			"/v1/operator/zeroize answers 200 {\"zeroized\":true} — and the mission's document text is STILL "+
			"READABLE in %v.\n\nThe staging path's final component is a SYMLINK. filepath.Walk's only "+
			"classification is IsDir(), so the LINK is collected as the single artefact; shredFile unlinks "+
			"the link and reports success; the re-walk then gets ErrNotExist and returns (nil,nil), which "+
			"the observation reads as an absence. Destroy and Gone share one traversal, so they agree — on "+
			"the wrong answer. docs/00 §3: \"one zeroize renders the whole workspace unrecoverable.\"\n\n"+
			"Either resolve the path or refuse it. \"Gone\" is the one answer that is not available.",
			cryptoshred.Survived(serr), hits)
	}
	if serr != nil && len(hits) == 0 {
		t.Fatalf("G-STG-g FAILED (the other direction): the composition reported survivors %v and no canary "+
			"is readable at %s. A shred that reports a survivor it destroyed sends the operator hunting for "+
			"a copy that is not there, and the next honest failure will not be believed.",
			cryptoshred.Survived(serr), target)
	}

	// AFTER, and this is the independence CONTRACT.md §3 demands, probed on the axis that defeats it: the
	// observation must be able to DISAGREE with the destruction about a shape the destruction mishandles.
	// A vanished LINK is not a vanished corpus.
	goneAfter, gerrAfter := half.Gone()
	if goneAfter && len(hits) > 0 {
		t.Fatalf("G-STG-g FAILED (24STAGE-P3, the independence half): Gone reports (true, %v) with the "+
			"mission's document text readable in %v. Gone is the observation the confirm boundary is "+
			"entitled to believe, and it cannot disagree with a destruction it shares a traversal with.",
			gerrAfter, hits)
	}
	if goneAfter && gerrAfter != nil {
		t.Errorf("G-STG-g FAILED: Gone returned (true, %v) — it must never report an absence it could not "+
			"establish. \"I could not look\" is never \"it is gone\".", gerrAfter)
	}

	// THE CONTROL, and the row names it: "the anti-vacuity control must vary the entry TYPE, not only its
	// bytes". A fix that refuses every staging dir, or refuses any dir it has to descend into, satisfies
	// everything above for free and makes this an appliance that can never complete a zeroize — the WORSE
	// version of 24STAGE-P1. An ordinary directory, including a nested one, must still shred cleanly.
	control := filepath.Join(base, "plain-staging")
	plantCorpusAt(t, filepath.Join(control, "corpus.db"))
	plantCorpusAt(t, filepath.Join(control, "corpus.db.staging-wal"))
	plantCorpusAt(t, filepath.Join(control, "nested", "corpus.db"))
	if cerr := cryptoshred.Shred(knowledge.StagingHalf(control)); cerr != nil {
		t.Fatalf("G-STG-g FAILED (anti-vacuity CONTROL): the zeroize refused over an ORDINARY staging "+
			"directory: %v (Survived=%v). Whatever the fix does about a symlinked path, a real directory — "+
			"nested entries and all — must still be destroyed and reported clean.", cerr, cryptoshred.Survived(cerr))
	}
	if chits := canaryHits(t, control); len(chits) > 0 {
		t.Fatalf("G-STG-g FAILED (anti-vacuity CONTROL): the zeroize reported the ordinary staging directory "+
			"clean and the canary is readable in %v.", chits)
	}
}

// G-STG-h — THE DESTRUCTION DOES NOT REACH OUTSIDE THE DIRECTORY IT IS SCOPED TO (24STAGE-P3, second effect).
//
// MEASURED, same pass: a symlink INSIDE the staging dir has its TARGET overwritten with random bytes,
// outside the dir the function is scoped to, and the whole thing reported nil. shredFile opens the path
// O_WRONLY to overwrite it, and open(2) follows the link; only the unlink lands on the link itself.
//
// This is the direction nobody was watching. Every other gate in this unit asks "did the plaintext
// survive?" — the destruction being too WEAK. A shred that is too STRONG destroys the operator's own data
// and reports success, and on an appliance whose one irreversible act is this one, that is not a smaller
// problem.
func TestG_STG_h_TheShredDoesNotReachOutsideTheStagingDir(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "staging")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	// An operator file that has nothing to do with the mission and does not live under the staging dir.
	outside := filepath.Join(base, "operator", "notes.txt")
	const notes = "OPERATOR FILE: not the mission's, not the product's, and not under the staging dir."
	if err := os.MkdirAll(filepath.Dir(outside), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(outside, []byte(notes), 0o644); err != nil {
		t.Fatal(err)
	}

	// A real artefact, so the shred has genuine work to do and cannot pass by doing nothing.
	corpus := filepath.Join(dir, "corpus.db")
	plantCorpusAt(t, corpus)

	// ...and the link the product never wrote. It does not matter how it got there — an operator's
	// symlink, a restore, a shared directory (the builder's own H-stg-1: NO doc constrains what
	// --provision-staging-dir may point at). What matters is what the product does when it finds one.
	if err := os.Symlink(outside, filepath.Join(dir, "corpus.db.staging")); err != nil {
		t.Skipf("G-STG-h: this filesystem cannot create a symlink (%v) — the property is real; this host "+
			"cannot express it.", err)
	}

	err := knowledge.ShredStagingDir(dir)

	got, rerr := os.ReadFile(outside)
	if rerr != nil {
		t.Fatalf("G-STG-h FAILED (24STAGE-P3): ShredStagingDir(%s) destroyed %s — a file OUTSIDE the "+
			"directory it is scoped to (%v). It was reached through a symlink the product did not write. "+
			"ShredStagingDir's contract is bounded by dir; a destruction that follows a link out of it is "+
			"unbounded, and it is the one act on this box that cannot be undone.", dir, outside, rerr)
	}
	if string(got) != notes {
		t.Fatalf("G-STG-h FAILED (24STAGE-P3): the operator's file at %s was OVERWRITTEN (%d bytes, want the "+
			"original %d) — shredFile opens O_WRONLY to overwrite and open(2) follows the symlink, so the "+
			"random bytes land on the target while only the unlink lands on the link. Reported nil (err=%v). "+
			"Measured verbatim by prover pass 38.", outside, len(got), len(notes), err)
	}

	// Anti-vacuity, and it is the whole reason this gate cannot be passed by refusing to run: the ORDINARY
	// artefact beside the link must still be destroyed, or the failure must SAY it survived. Doing neither
	// is 24STAGE-P2 again — and a fix that bails out of the whole directory on the first odd entry leaves
	// the mission's corpus readable while answering {"zeroized":true}.
	b, cerr := os.ReadFile(corpus)
	stillThere := cerr == nil && strings.Contains(string(b), stgCanary)
	if stillThere && err == nil {
		t.Fatalf("G-STG-h FAILED: the mission's corpus at %s is still readable and ShredStagingDir returned "+
			"nil. Whatever it does about the symlink beside it, an artefact it did not destroy must be "+
			"named in the error — half a shred reported honestly beats no shred reported honestly.", corpus)
	}
}
