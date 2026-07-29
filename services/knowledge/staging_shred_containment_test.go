package knowledge

// BUILDER'S OWN TESTS — they do not count as a gate (PROMPT-BUILD.md §3) and they are not evidence of
// anything. They exist because the 24STAGE-P4 fix decides three things that NO gate observes:
//
//	(1) a hard link whose OTHER name is also INSIDE the staging dir. CONTRACT.md §7 leaves this
//	    deliberately ungated — "the product may destroy it or refuse it" — because it turns on the
//	    unresolved question of whether the product owns --provision-staging-dir exclusively (H-stg-1). I
//	    chose REFUSE, and a choice nothing observes is a choice the next edit can reverse silently.
//	(2) that hardLinkCount actually ANSWERS on this platform. If fi.Sys() ever stopped yielding a
//	    *syscall.Stat_t, every regular file would take the !ok refusal and the zeroize could never
//	    complete — the "appliance that can never finish" shape §7's anti-vacuity control exists to forbid.
//	    G-STG-j's control would catch it, but it would catch it as a mysterious refusal; this names it.
//	(3) that the refusal is the SCAN's, not the destruction's — the entry is never opened at all. G-STG-j
//	    observes the operator's bytes, which is the property that matters; this observes the mechanism, so
//	    a future "refuse it, but overwrite it first" cannot pass by leaving the far end byte-identical for
//	    some other reason.
//
// See REPORT-24STAGE-P4-24SWEEP-P3-builder.md.

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

const containmentCanary = "STG-CONTAINMENT-CANARY-4c81"

func plantContainmentFixture(t *testing.T, p string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("pages\x00"+containmentCanary+"\x00pages"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// (1) Both names inside the staging dir: REFUSED, and the refusal names the path. Ungated by choice.
func TestStagingContainment_BothNamesInsideTheDirAreRefused(t *testing.T) {
	d := t.TempDir()
	first := filepath.Join(d, "corpus.db")
	plantContainmentFixture(t, first)
	second := filepath.Join(d, "corpus.db.staging")
	if err := os.Link(first, second); err != nil {
		t.Skipf("this filesystem cannot create a hard link: %v", err)
	}

	err := ShredStagingDir(d)
	if err == nil {
		t.Fatalf("a multiply-linked entry was reported clean. CONTRACT.md §7 permits destroying or refusing "+
			"this case; it does not permit answering nil without doing either, because the shred cannot show "+
			"that BOTH names are inside %s without a second traversal it does not have.", d)
	}
	if !strings.Contains(err.Error(), "corpus.db") {
		t.Errorf("the refusal does not name the entry the operator has to go and look at: %v", err)
	}
	// The bytes are still there — which is the cost of the choice, stated rather than discovered. An
	// operator whose ingestion program hard-links inside the staging dir must remove the extra name.
	if _, serr := os.Stat(second); serr != nil {
		t.Errorf("the entry was refused AND removed (%v) — refused means not destroyed, or the report is "+
			"wrong about what it did.", serr)
	}
}

// (2) The link count is READABLE here, so the refusal branch is not the normal path.
func TestStagingContainment_LinkCountIsAnswerableOnThisPlatform(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "corpus.db")
	plantContainmentFixture(t, p)

	fi, err := os.Lstat(p)
	if err != nil {
		t.Fatal(err)
	}
	n, ok := hardLinkCount(fi)
	if !ok {
		t.Fatalf("hardLinkCount could not read a link count for an ordinary file (%T from Sys()). Every "+
			"regular file would then be REFUSED and no zeroize could ever complete — the shape CONTRACT.md "+
			"§7's anti-vacuity control forbids.", fi.Sys())
	}
	if n != 1 {
		t.Fatalf("a freshly written file has %d names, want 1 — the containment test's threshold is wrong "+
			"about this filesystem and every artefact would be refused.", n)
	}
	if refusal := containmentRefusal(d, p, fi); refusal != nil {
		t.Fatalf("an ordinary single-named artefact was refused: %v", refusal)
	}
}

// (3) The refusal happens in the SCAN: the entry is never opened, so nothing outside can be written even by
// accident. Observed on the inode's own metadata rather than on the far end's bytes.
func TestStagingContainment_TheRefusedEntryIsNeverOpened(t *testing.T) {
	base := t.TempDir()
	d := filepath.Join(base, "staging")
	outside := filepath.Join(base, "operator", "notes.txt")
	plantContainmentFixture(t, outside)
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	entry := filepath.Join(d, "corpus.db.staging")
	if err := os.Link(outside, entry); err != nil {
		t.Skipf("this filesystem cannot create a hard link: %v", err)
	}
	before, err := os.Stat(outside)
	if err != nil {
		t.Fatal(err)
	}

	if serr := ShredStagingDir(d); serr == nil {
		t.Fatal("a hard link out of the staging dir was reported clean — that is 24STAGE-P4 verbatim.")
	}

	after, err := os.Stat(outside)
	if err != nil {
		t.Fatalf("the operator's file is gone: %v", err)
	}
	if before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) {
		t.Errorf("the operator's file was TOUCHED: %d bytes at %v became %d bytes at %v. The refusal is "+
			"supposed to happen in the scan, before anything is opened.",
			before.Size(), before.ModTime(), after.Size(), after.ModTime())
	}
	// And the inode is unchanged in the one way an overwrite-then-refuse would show up.
	if bs, ok := before.Sys().(*syscall.Stat_t); ok {
		if as, ok2 := after.Sys().(*syscall.Stat_t); ok2 && bs.Ino != as.Ino {
			t.Errorf("the operator's file is a DIFFERENT inode after the shred (%d -> %d)", bs.Ino, as.Ino)
		}
	}
}
