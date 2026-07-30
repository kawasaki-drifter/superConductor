//go:build gate

// G-STG-v — THE DESTRUCTION IS CONFINED TO THE DIRECTORY THE APPLIANCE WAS POINTED AT, NOT ONLY TO THE NAME
// IT WAS GIVEN. Reviewer-authored 2026-07-30 against OPEN-FINDINGS `24STAGE-P8` (LOW, prover pass 44), BEFORE
// any fix exists. See CONTRACT.md §14 (obligation 15); this file does not restate it.
//
// THE FINDING: `shredFile` builds `destructionTarget{name: path, display: path}` — `root` nil, `want` nil —
// at all five `ShredCorpusFile` sites, so `O_NOFOLLOW` is the only containment and it binds ONLY THE FINAL
// COMPONENT. The comment above it asserts the property it does not hold: *"a fixed name under the operator's
// staging path, reached with no traversal on the way … and on the FINAL component they are exactly right."*
// True about the final component. False about the path.
//
// MEASURED by the prover with the staging DIRECTORY replaced by a symlink — the ancestor axis, which no
// fixture in this unit varies:
//
//	ShredCorpusFile(<base>/staging/corpus.db)  ->  <nil>
//	<base>/elsewhere/corpus.db  (262 bytes, outside the staging dir, never classified)
//	                            ->  OVERWRITTEN and UNLINKED
//
// THE DESTRUCTION REPORTED SUCCESS. And `identityRefusal`'s own error text names this exact scenario as what
// the pin exists for — *"a directory ANYWHERE above this artefact being replaced points the same name at
// somewhere else entirely"* — while at these five sites nothing asks.
//
// WHY THE UNIT'S OWN FIXTURES MISS IT: every symlink this unit plants is at the FINAL component
// (g_stg_entry_type_test.go:178, g_stg_staging_path_survives_test.go:154), and G-STG-p/G-STG-q exercise the
// SWEEP path, where `root` and `want` are both non-nil. Nothing holds the final component constant while
// varying an ANCESTOR — the diagnostic this family has produced seven times, one axis further down.
//
// THE CONTROL IS LOAD-BEARING ON THIS PLATFORM SPECIFICALLY, which is why it is not an afterthought at the
// bottom of the file. `/var` is a symlink to `private/var` on macOS, so EVERY `t.TempDir()` and every default
// `$TMPDIR` staging path already has a symlinked ancestor. A fix that refuses a symlink anywhere in the path
// bricks the appliance on its own operating system. What obligation 15 asks about is the directory the
// appliance was POINTED AT — everything above it is the operator's own configuration.
package staging

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/services/knowledge"
)

// stgVictimBody is the artefact outside the staging directory. It carries a canary so "intact" is a
// statement about CONTENT and not merely about a directory entry that still exists — an overwrite that left
// the entry in place would otherwise read as a pass.
const stgVictimBody = "OPERATOR FILE — NOT THE MISSION'S. sc-victim-canary-24stage-p8. " +
	"Nothing classified this artefact and no traversal admitted it; it is reachable only by following a " +
	"directory the appliance was pointed at after that directory was replaced."

func TestG_STG_v_TheDestructionDoesNotFollowAReplacedStagingDirectory(t *testing.T) {
	t.Run("the_staging_directory_is_a_symlink_out", func(t *testing.T) {
		base := t.TempDir()

		elsewhere := filepath.Join(base, "elsewhere")
		if err := os.MkdirAll(elsewhere, 0o755); err != nil {
			t.Fatalf("G-STG-v SETUP: %v", err)
		}
		victim := filepath.Join(elsewhere, "corpus.db")
		if err := os.WriteFile(victim, []byte(stgVictimBody), 0o600); err != nil {
			t.Fatalf("G-STG-v SETUP: %v", err)
		}
		// The staging directory the appliance was pointed at IS a symlink now. The final component below it
		// is an ordinary regular file — that axis is held CONSTANT, which is the whole construction.
		stagingDir := filepath.Join(base, "staging")
		if err := os.Symlink(elsewhere, stagingDir); err != nil {
			t.Fatalf("G-STG-v SETUP: %v", err)
		}
		stagePath := filepath.Join(stagingDir, "corpus.db")

		fi, lerr := os.Lstat(stagePath)
		if lerr != nil || !fi.Mode().IsRegular() {
			t.Fatalf("G-STG-v FIXTURE FAILED: %s must be an ordinary regular file reached THROUGH the "+
				"replaced directory (lstat=%v mode=%v). If the final component is itself a link this gate is "+
				"measuring the axis g_stg_entry_type_test.go already covers.", stagePath, lerr, fi)
		}

		serr := knowledge.ShredCorpusFile(stagePath)

		// ---- THE VICTIM ----------------------------------------------------------------------------------
		got, rerr := os.ReadFile(victim) //nolint:gosec // a path this test created
		switch {
		case rerr != nil && errors.Is(rerr, fs.ErrNotExist):
			t.Errorf("G-STG-v FAILED (24STAGE-P8): the destruction UNLINKED %s — an artefact OUTSIDE the "+
				"directory the appliance was pointed at, which nothing classified and no traversal admitted — "+
				"and it returned %v.\n\n"+
				"`O_NOFOLLOW` constrains only the FINAL COMPONENT of a pathname. Every directory above it is "+
				"re-resolved by the kernel at open(2), so a staging directory replaced by a symlink points the "+
				"same fixed name at somewhere else entirely. `shredFile` passes "+
				"`destructionTarget{name: path, display: path}` — root nil, want nil — so `identityRefusal` is "+
				"INACTIVE and the pin built for exactly this at 24STAGE-P7 is one argument away and not "+
				"passed.\n\n"+
				"AND A DESTRUCTION RETURNING nil AFTER DESTROYING SOMETHING OUTSIDE ITS REMIT IS A FALSE "+
				"REPORT on a cryptoshred half — the class 24ZERO-P2/P3 exist to stop accepting.", victim, serr)
			return
		case rerr != nil:
			t.Errorf("G-STG-v FAILED: %s could not be read back (%v), so whether the destruction reached "+
				"outside its remit cannot be established. \"I could not tell\" is not \"it was contained\".",
				victim, rerr)
			return
		case string(got) != stgVictimBody:
			t.Errorf("G-STG-v FAILED (24STAGE-P8): the destruction OVERWROTE %s — %d bytes outside the "+
				"directory the appliance was pointed at — and returned %v. The directory entry survives, which "+
				"is why this arm reads the CONTENT: the mission's crypto/rand is over the operator's file.",
				victim, len(stgVictimBody), serr)
			return
		}

		// ---- THE REFUSAL ---------------------------------------------------------------------------------
		//
		// Containment alone is not the obligation. An escape that is silently skipped is an escape the
		// operator never hears about, and 24STAGE-P7's rule is that it must not read as an absence either.
		if serr == nil {
			t.Errorf("G-STG-v FAILED (the honesty half): the victim at %s is intact — so the destruction did "+
				"NOT follow the replaced directory — and ShredCorpusFile returned nil, i.e. it reported the "+
				"mission's staging corpus DESTROYED. Nothing was destroyed. `nil` from this function means "+
				"\"nothing remains at path or at any of its sidecars\" (gates/zeroize-plaintext §3), and here "+
				"the appliance cannot know that: it declined to look through a name it does not trust.", victim)
			return
		}
		if !strings.Contains(serr.Error(), stagePath) {
			t.Errorf("G-STG-v FAILED (the honesty half): the destruction refused and the refusal never names "+
				"the path it refused: %v.\n\nThe operator has to be told WHICH artefact was left alone, or the "+
				"refusal is indistinguishable from a success at the console.", serr)
		}
		if errors.Is(serr, fs.ErrNotExist) {
			t.Errorf("G-STG-v FAILED: the refusal satisfies errors.Is(err, fs.ErrNotExist), so an ESCAPE READS "+
				"AS AN ABSENCE — 24STAGE-P7's rule, and the direction in which being wrong lets a caller "+
				"conclude the plaintext is gone: %v", serr)
		}
	})

	// ---- ANTI-VACUITY, and on macOS this is the arm that stops the fix bricking the product ---------------
	t.Run("an_ordinary_corpus_under_a_symlinked_ANCESTOR_is_still_destroyed", func(t *testing.T) {
		base := t.TempDir()

		real := filepath.Join(base, "real")
		stagingDir := filepath.Join(real, "staging")
		if err := os.MkdirAll(stagingDir, 0o755); err != nil {
			t.Fatalf("G-STG-v SETUP: %v", err)
		}
		// The symlink is ABOVE the directory the appliance was pointed at. That is the operator's own
		// configuration — /var -> private/var is exactly this shape and it is on every macOS box — and it must
		// be resolved normally. Holding this axis constant is what makes the arm above a containment rule
		// rather than "refuse anything that smells of a link" (CONTRACT.md §9's refusal-used-as-an-excuse).
		if err := os.Symlink(real, filepath.Join(base, "link")); err != nil {
			t.Fatalf("G-STG-v SETUP: %v", err)
		}
		stagePath := filepath.Join(base, "link", "staging", "corpus.db")

		body := []byte("SQLite format 3\x00" + stgCanary + "\x00the mission's own promoted staging corpus")
		if err := os.WriteFile(stagePath, body, 0o600); err != nil {
			t.Fatalf("G-STG-v SETUP: %v", err)
		}
		// ...and its sqlite sidecars, because `nil` is a claim about the whole working set.
		for _, suffix := range []string{"-wal", "-shm", "-journal"} {
			if err := os.WriteFile(stagePath+suffix, []byte("sidecar plaintext "+suffix), 0o600); err != nil {
				t.Fatalf("G-STG-v SETUP: %v", err)
			}
		}

		if serr := knowledge.ShredCorpusFile(stagePath); serr != nil {
			t.Fatalf("G-STG-v FAILED (anti-vacuity CONTROL): an ORDINARY staging corpus reached through a "+
				"symlinked ANCESTOR was refused: %v.\n\n"+
				"On macOS `/var` is a symlink to `private/var`, so every default $TMPDIR staging path — and "+
				"every t.TempDir() in this unit — has a symlinked ancestor. A containment fix that refuses a "+
				"link anywhere in the path does not harden the appliance, it stops it destroying its own "+
				"plaintext, which is the one thing this whole contract exists to make it do. Obligation 15 is "+
				"about the directory the appliance was POINTED AT; everything above it is the operator's "+
				"configuration.", serr)
		}
		for _, suffix := range []string{"", "-wal", "-shm", "-journal"} {
			if _, err := os.Lstat(stagePath + suffix); err == nil {
				t.Errorf("G-STG-v FAILED (anti-vacuity CONTROL): %s survived a destruction that returned nil — "+
					"obligation 3 must still hold through a symlinked ancestor.", stagePath+suffix)
			} else if !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("G-STG-v FAILED (anti-vacuity CONTROL): %s could not be examined after the "+
					"destruction (%v), so it cannot be shown to be gone.", stagePath+suffix, err)
			}
		}
	})
}
