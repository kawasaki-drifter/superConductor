//go:build gate && darwin

package staging

import (
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"superconductor/services/knowledge"
)

// 24STAGE-P10 / gates/zeroize-staging obligation 18: shredFile's ENOENT arm.
//
// When the directory the appliance was pointed at is ABSENT at the pinPointedAtDir check, there is nothing
// to resolve through, and the destruction must open NOTHING. The defect this closes: the arm used to hand
// shredTarget a bare destructionTarget{name: path}, which opens the ABSOLUTE path — os.OpenFile re-resolves
// from the first component and O_NOFOLLOW binds only the FINAL one, so an INTERMEDIATE directory that APPEARS
// as a symlink AFTER the absence check (the pin found nothing → a symlink is planted → the open follows it)
// redirected the destruction to an operator artefact OUTSIDE the staging tree and overwrote+unlinked it,
// while the mission's real staging corpus was never reached. A MISSED shred wearing an absence: the mission
// plaintext survives the zeroize.
//
// G-STG-w varies the SAME axis but with a dir↔symlink RENAME_SWAP, so the pointed-at name is NEVER absent and
// its check always refuses the symlink (obligation 15). This arm is the one it excludes by construction: the
// name IS absent for part of the cycle, which is the only way into the bare-open path.
func TestG_STG_x_TheEnoentArmOpensNothingSoAnAppearingSymlinkCannotRedirectIt(t *testing.T) {
	base := t.TempDir()

	// The operator's own directory — OUTSIDE the staging tree, never named "staging", never moves. If the
	// destruction ever follows the appearing symlink, THESE are what it reaches.
	operatorDir := filepath.Join(base, "operator")
	if err := os.MkdirAll(operatorDir, 0o755); err != nil {
		t.Fatalf("SETUP: %v", err)
	}
	// The staging DIRECTORY (`staging`) is what oscillates absent↔symlink. Its parent (base) always exists,
	// so the ENOENT is precisely the pointed-at directory and nothing above it.
	stagingDir := filepath.Join(base, "staging")
	corpusPath := filepath.Join(stagingDir, "corpus.db")

	plantVictim := func() {
		for _, suf := range stgwArtefacts {
			if err := os.WriteFile(filepath.Join(operatorDir, "corpus.db"+suf),
				[]byte(stgwVictimBody(suf)), 0o600); err != nil {
				t.Fatalf("SETUP: %v", err)
			}
		}
	}

	const maxAttempts = 1500
	deadline := time.Now().Add(30 * time.Second)
	var swapperRan int // anti-vacuity: draws in which the symlink was actually planted at least once

	for attempt := 1; attempt <= maxAttempts && time.Now().Before(deadline); attempt++ {
		plantVictim()
		if v := stgwVictimVerdict(operatorDir); v != "" {
			t.Fatalf("FIXTURE: operator artefacts already damaged before attempt %d (%s)", attempt, v)
		}
		_ = os.RemoveAll(stagingDir) // start ABSENT so the destruction enters the ENOENT arm

		stop := make(chan struct{})
		var wg sync.WaitGroup
		var planted atomic.Bool

		// THE SWAPPER: oscillate `staging` between ABSENT and a SYMLINK → operatorDir. NOT a RENAME_SWAP —
		// the point of this arm is that the name IS absent for part of the cycle. A symlink that lands in
		// the window between the destruction's absence-check and its open is what the old bare open followed.
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				if err := os.Symlink(operatorDir, stagingDir); err == nil {
					planted.Store(true)
				}
				_ = os.Remove(stagingDir)
			}
		}()

		// The destruction races the swapper. On this arm it may legitimately return nil (nothing to destroy)
		// or a refusal; the verdict is not the error but whether the operator's files survived.
		_ = knowledge.ShredCorpusFile(corpusPath)

		close(stop)
		wg.Wait()
		_ = os.RemoveAll(stagingDir)
		if planted.Load() {
			swapperRan++
		}

		// THE INVARIANT: the operator's artefacts OUTSIDE the staging tree are intact. An absent staging
		// directory holds no mission plaintext, so the destruction must never have reached them.
		if v := stgwVictimVerdict(operatorDir); v != "" {
			t.Fatalf("24STAGE-P10: the ENOENT-arm destruction was REDIRECTED to an operator artefact outside "+
				"the staging tree and damaged it on attempt %d — %s. The pointed-at directory was absent at "+
				"the check; the destruction must open nothing rather than re-resolve an absolute path whose "+
				"intermediate component an adversary can make appear as a symlink.", attempt, v)
		}
	}

	if swapperRan == 0 {
		t.Fatalf("FIXTURE VACUOUS: the swapper never planted the symlink across %d attempts, so the "+
			"absent↔symlink window this arm drives was never present and the invariant was not exercised.",
			maxAttempts)
	}
}
