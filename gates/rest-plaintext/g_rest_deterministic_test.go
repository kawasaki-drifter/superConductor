//go:build gate

// G-REST-a and G-REST-b — the deterministic arms. CONTRACT.md §3.
//
// These run EVERY exam round. They drive the REAL product mechanisms over a REAL run directory and then
// SEARCH for the mission marker, rather than reasoning about which writers exist.

package restplaintext

import (
	"context"
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"superconductor/api/envelope"
	"superconductor/core/cryptoshred"
	"superconductor/services/knowledge"
)

// G-REST-a — plant the mission marker where the appliance's own writers put it, run the appliance's own
// destruction, and sweep the footprint. ZERO hits.
//
// WHAT IT PLANTS AND WHY EACH ONE. Every plant is a place a MEASURED finding put mission plaintext:
//
//   - the sealed store's record            — the real Append path (the marker lands base64 in `data`)
//   - <staging>/corpus.db                  — 24STAGE-P1: what os.Rename promotes and a failed reopen left
//   - <staging>/corpus.db.staging-wal      — 24STAGE-P2: the WAL is not debris beside the plaintext, it IS
//     the plaintext (measured at 1330792 B with the mission's paragraphs recoverable by `strings`)
//   - <runDir>/compute/run-*/scratch       — CENSUS §4: the compute job's writable scratch
//   - <runDir>/compute/run-*/l12run-*/job.py — CENSUS §4: the MODEL-GENERATED CODE, measured on disk
//
// It does NOT plant in target.log. See CONTRACT §5: the correct state of the durable diagnostic channel is
// clean, so planting there would assert the appliance tolerates the defect instead of detecting it.
func TestGRestA_NoMissionPlaintextSurvivesZeroize(t *testing.T) {
	base := t.TempDir()
	runDir := filepath.Join(base, "run")
	stagingDir := filepath.Join(runDir, "staging")
	computeRoot := filepath.Join(runDir, "compute")
	sealedPath := filepath.Join(runDir, "store.db")
	for _, d := range []string{runDir, stagingDir, computeRoot} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}

	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		t.Fatal(err)
	}
	ss, err := knowledge.OpenSealed(sealedPath, dek, "rest-plaintext", 64)
	if err != nil {
		t.Skipf("G-REST-a: OpenSealed unavailable (%v) — the RAM scratch needs macOS hdiutil", err)
	}
	zeroized := false
	t.Cleanup(func() { // a leaked RAM device IS a plaintext leak; tear down even on a failing path
		if !zeroized {
			_ = ss.Zeroize()
		}
	})

	// (1) THE SEALED STORE'S RECORD, through the real Append path.
	e, nerr := envelope.New("rest-plaintext-probe", time.Now(), envelope.Answer, envelope.Measured,
		envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, []byte(missionMarker))
	if nerr != nil {
		t.Fatalf("G-REST-a: build envelope: %v", nerr)
	}
	if aerr := ss.Append(context.Background(), e); aerr != nil {
		t.Fatalf("G-REST-a: append: %v", aerr)
	}

	// (2) THE PROVISIONING STAGING TREE — the promoted corpus and its WAL sidecar.
	for _, name := range []string{"corpus.db", "corpus.db.staging", "corpus.db.staging-wal"} {
		if werr := os.WriteFile(filepath.Join(stagingDir, name),
			[]byte("sqlite-ish\x00"+missionMarker+"\x00tail"), 0o600); werr != nil {
			t.Fatal(werr)
		}
	}

	// (3) THE COMPUTE WORKING ROOT — a run that died without its cleanup, which is the case a `defer`
	// structurally cannot cover and the reason the compute root needs a half at all.
	crashed := filepath.Join(computeRoot, "run-crashed")
	jobDir := filepath.Join(crashed, "l12run-1")
	if err := os.MkdirAll(jobDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(crashed, "scratch"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(jobDir, "job.py"), []byte("# "+missionMarker+"\nprint(1)\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(crashed, "scratch", "result.txt"), []byte(missionMarker), 0o600); err != nil {
		t.Fatal(err)
	}

	// ANTI-VACUITY (CONTRACT §5). The marker MUST be findable now, or the zero-hit sweep below proves
	// nothing and this is INCONCLUSIVE, never a pass.
	pre := sweepFootprint(t, footprintRoots(runDir, sealedPath, ss.WorkingDir())...)
	if len(pre) == 0 {
		t.Fatal("G-REST-a INCONCLUSIVE: the mission marker is NOT in the footprint BEFORE the destruction. " +
			"Nothing was planted where the sweep looks, so a zero-hit sweep afterwards would be vacuous — " +
			"which is exactly the failure mode this unit exists to replace (CONTRACT §1).")
	}
	t.Logf("G-REST-a: %d planted location(s) before zeroize:%s", len(pre), describeHits(pre))

	// THE DESTRUCTION, composed as cmd/scd/main.go composes it. G-REST-b asserts that correspondence —
	// this arm cannot, and CONTRACT §3 says so rather than leaving it to be discovered.
	halves := []cryptoshred.Half{
		ss.ShredHalf(),
		knowledge.StagingHalf(stagingDir),
		knowledge.ComputeHalf(computeRoot),
	}
	serr := cryptoshred.Shred(halves...)
	zeroized = true
	if serr != nil {
		t.Logf("G-REST-a: the composition reported survivors %v — the sweep below is the adjudication",
			cryptoshred.Survived(serr))
	}

	// THE SWEEP. Every root, in full, every encoding.
	hits := sweepFootprint(t, footprintRoots(runDir, sealedPath, ss.WorkingDir())...)
	if len(hits) > 0 {
		t.Fatalf("G-REST-a FAILED: mission plaintext SURVIVED a completed zeroize, in %d location(s) on the "+
			"durable volume:%s\n\nThe seal's promise (docs/00 §3) is that one zeroize renders the whole "+
			"workspace unrecoverable. A path above is a writer no half reaches — either a half is missing "+
			"from the composition, or a destruction returned nil over something it did not destroy. If the "+
			"path is one this unit does not plant, it is a NEW WRITER and this gate has just done its job.",
			len(hits), describeHits(hits))
	}
	t.Logf("G-REST-a PASS: %d planted location(s) before, ZERO after — every encoding, every root.", len(pre))
}

// footprintRoots is the appliance's durable footprint (CONTRACT §4). It is a LIST, stated by its safe side,
// and it is a maintained artefact: when CENSUS-TRACKB-SEAL-S1.md gains a durable root, this gains it too or
// the sweep silently narrows.
//
// The sealed store's own directory is included because that is where the ciphertext and the wrapped DEK
// live — plaintext appearing there is the seal failing, not merely a stray writer. The RAM scratch is
// included because a zeroize that leaves the device attached has not finished, and this is the one place
// the WORKING plaintext genuinely exists while the box is up.
// Roots are DEDUPED and nested roots collapsed into their ancestor: on the shipped layout the sealed store
// lives inside the run dir, so the naive list walks the same tree twice and reports every hit twice. A
// failure that double-counts is a failure whose numbers cannot be trusted, and this sweep's numbers are the
// evidence.
func footprintRoots(runDir, sealedPath, scratchDir string) []string {
	candidates := []string{runDir, filepath.Dir(sealedPath), scratchDir}
	var out []string
	for _, c := range candidates {
		if c == "" {
			continue
		}
		clean := filepath.Clean(c)
		covered := false
		for _, kept := range out {
			if clean == kept || strings.HasPrefix(clean, kept+string(filepath.Separator)) {
				covered = true
				break
			}
		}
		if !covered {
			// Drop any already-kept root that this one now covers, so ordering cannot change the result.
			var pruned []string
			for _, kept := range out {
				if !strings.HasPrefix(kept, clean+string(filepath.Separator)) {
					pruned = append(pruned, kept)
				}
			}
			out = append(pruned, clean)
		}
	}
	return out
}

// G-REST-b — THE HALF CENSUS. Does cmd/scd/main.go compose the same zeroize halves this unit does?
//
// It is a SOURCE check inside an effect unit and that is deliberate (CONTRACT §3). G-REST-a assembles its
// own half list, so a half main() forgets is invisible to it — which is 24STAGE-P1's shape exactly (a
// destruction enumerated per-exit is short by whichever exit is added next) and r56's law that a hermetic
// fixture cannot express the defect its own absence creates. This is the arm that notices the drift.
//
// It asserts the correspondence in BOTH directions. A half in main() that this unit does not exercise means
// the effect arm's coverage is narrower than the product's destruction; a half here that main() does not
// compose means the effect arm is proving a destruction the appliance never performs — the more dangerous
// direction, and the one that reads as a pass.
func TestGRestB_TheProductComposesTheHalvesThisUnitSweeps(t *testing.T) {
	mainGo := filepath.Join(repoRoot(t), "cmd", "scd", "main.go")
	src, err := os.ReadFile(mainGo)
	if err != nil {
		t.Fatalf("G-REST-b: cannot read %s: %v", mainGo, err)
	}
	text := string(src)

	// The composition site, not merely a mention: the halves must be appended to the slice that becomes
	// shredEffect. Anchoring on `shredHalves` is what keeps a half named only in a comment from counting.
	compose := text
	if i := strings.Index(text, "shredHalves :="); i >= 0 {
		if j := strings.Index(text[i:], "shredEffect :="); j > 0 {
			compose = text[i : i+j]
		}
	}

	type half struct{ name, token string }
	required := []half{
		{"the mission's working plaintext (the RAM scratch)", "sealed.ShredHalf()"},
		{"the provisioned staging corpus", "knowledge.StagingHalf("},
		{"the compute working root", "knowledge.ComputeHalf("},
	}
	var missing []string
	for _, h := range required {
		if !strings.Contains(compose, h.token) {
			missing = append(missing, h.name+" ("+h.token+")")
		}
	}
	if len(missing) > 0 {
		t.Fatalf("G-REST-b FAILED: cmd/scd/main.go's zeroize composition does not include:\n    %s\n\n"+
			"G-REST-a sweeps for the plaintext these halves destroy, so it would keep passing while the "+
			"SHIPPED zeroize no longer reaches it — a gate green over the defect it was written for. "+
			"docs/00 §3: one zeroize renders the WHOLE workspace unrecoverable.",
			strings.Join(missing, "\n    "))
	}

	// The other direction: a half composed by the product that this unit's effect arm does not exercise.
	// Detected by counting the appends rather than by naming them, so a NEW half is noticed on the round it
	// lands rather than the round something leaks past it.
	appends := strings.Count(compose, "shredHalves = append(")
	// keyHalves enters by `shredHalves := append([]cryptoshred.Half{}, keyHalves...)` — a SPREAD at the
	// declaration, not a `shredHalves = append(` statement — so it is outside this count. That is correct
	// and not a convenience: the key halves destroy KEY MATERIAL, which has no plaintext for a byte sweep
	// to find, so they are out of this unit's property by construction.
	//
	// The three that ARE counted are exactly `required` above: ShredHalf, StagingHalf, ComputeHalf. (This
	// count was written as len(required)-1 on the first draft, on a mis-reading of which half was spread,
	// and this arm failed on its own arithmetic before it ever saw a product defect. Left recorded because
	// it is the cheapest possible demonstration that the count is load-bearing rather than decorative.)
	if appends != len(required) {
		t.Fatalf("G-REST-b FAILED: cmd/scd/main.go composes %d appended zeroize half/halves, this unit "+
			"exercises %d. A half the product destroys that this gate does not plant for is a region of the "+
			"volume nothing here observes — extend footprintRoots and G-REST-a's plants, then update this "+
			"count. Do NOT relax the count: it is the only thing that notices a new half.",
			appends, len(required))
	}
	t.Logf("G-REST-b PASS: main.go composes exactly the %d halves this unit sweeps for.", len(required))
}
