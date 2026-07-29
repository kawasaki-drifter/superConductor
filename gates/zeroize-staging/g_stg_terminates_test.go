//go:build gate

// G-STG-k — THE DESTRUCTION TERMINATES. Reviewer-authored 2026-07-29 at the 24STAGE-P3 acceptance, closing
// the builder's hole `H-p3-2`. See CONTRACT.md §8.
//
// GREEN AT AUTHORING, deliberately, and that is what it is for. The 24STAGE-P3 fix removed an UNBOUNDED HANG
// from the one irreversible act in the product — as a side effect of obligation 1 rather than because
// anything asked for it — and the builder measured it and then reported that nothing gates it: `shredFile`'s
// `os.OpenFile(p, O_WRONLY, 0)` on a named pipe with no reader BLOCKS FOREVER (measured >4s and unbounded),
// and the pre-fix traversal handed it every non-directory entry. There is no timeout anywhere on that path,
// no context, and no way for an operator to tell a shred that is slow from one that will never return.
//
// A property that is only true by accident is one commit from being false again, which is the whole reason
// G-L23r and G-L23s were also authored green. The builder cannot write this gate; it is under gates/.
//
// THE BOUND IS IN THE GATE, not in the product: this test runs the destruction on a goroutine and gives up
// on it, so a regression FAILS in fifteen seconds instead of hanging the exam. A gate that hangs is not a
// red gate — it is a runner that never finishes, and `mutants.sh` has no timeout (there is no `timeout(1)`
// on macOS either).
package staging

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"superconductor/services/knowledge"
)

// shredBound is generous on purpose: the property is TERMINATION, not speed. The pre-fix defect was
// infinite, so no legitimate implementation is anywhere near this.
const shredBound = 15 * time.Second

func TestG_STG_k_TheShredTerminatesOverAnUnopenableEntry(t *testing.T) {
	dir := t.TempDir()

	// A real artefact, so the gate cannot be passed by a destruction that does nothing at all.
	corpus := filepath.Join(dir, "corpus.db")
	plantCorpusAt(t, corpus)

	// A named pipe with NO READER, at the name the ingestion program's temp corpus uses — an operator
	// artefact exactly as G-STG-h's symlink and G-STG-j's hard link are (the product writes none of the
	// three, and no doc constrains what --provision-staging-dir may contain: the builder's H-stg-1).
	fifo := filepath.Join(dir, "corpus.db.staging")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Skipf("G-STG-k: this host cannot create a named pipe (%v) — the property is real; this host "+
			"cannot express it.", err)
	}

	done := make(chan error, 1)
	go func() { done <- knowledge.ShredStagingDir(dir) }()

	select {
	case err := <-done:
		// TERMINATION, the property. Everything below is about the REPORT.
		if err == nil {
			t.Errorf("G-STG-k: ShredStagingDir returned nil with a named pipe still at %s. The directory "+
				"holds something the destruction did not handle, and \"there is something here I did not "+
				"handle\" is not \"it is gone\" (CONTRACT.md §6 obligation 1).", fifo)
		} else if !strings.Contains(err.Error(), fifo) && !strings.Contains(err.Error(), "corpus.db.staging") {
			t.Errorf("G-STG-k: the refusal does not name the entry it declined to open (%v). The operator's "+
				"remedy is to go and look at that path (§6 obligation 4: a LEGIBLE refusal, not merely a "+
				"non-silent one).", err)
		}

		// ANTI-VACUITY: an entry it will not open is not a reason to leave the mission's corpus beside it
		// readable. This is what stops "refuse the whole directory on the first odd entry" from passing, and
		// it is the same half G-STG-h and G-STG-j each carry.
		if b, cerr := os.ReadFile(corpus); cerr == nil && strings.Contains(string(b), stgCanary) {
			t.Errorf("G-STG-k FAILED (anti-vacuity): the mission's corpus at %s is STILL READABLE after the "+
				"shred returned. Whatever it does about the pipe beside it, the ordinary artefact must be "+
				"destroyed.", corpus)
		}

	case <-time.After(shredBound):
		t.Fatalf("G-STG-k FAILED: ShredStagingDir(%s) HAS NOT RETURNED after %s, and it is not going to.\n\n"+
			"shredFile opens each artefact O_WRONLY to overwrite it (seal_db.go:53), and open(2) on a named "+
			"pipe with no reader BLOCKS UNTIL ONE ARRIVES. There is no timeout, no context and no deadline "+
			"anywhere on this path, so the ONE IRREVERSIBLE ACT in the product hangs forever over an entry it "+
			"should have refused: /v1/operator/zeroize never answers, the operator does not know whether the "+
			"workspace was destroyed, and neither does the daemon. At boot the same call hangs before the "+
			"daemon can serve.\n\n"+
			"MEASURED by the builder at 4597e00 (>4s and unbounded, REPORT-24STAGE-P3-24SWEEP-P2-builder.md "+
			"§1): the pre-fix traversal classified on !info.IsDir(), so every non-regular entry was handed to "+
			"shredFile. A fifo is not the mission's plaintext and must be REFUSED, not opened.", dir, shredBound)
	}
}
