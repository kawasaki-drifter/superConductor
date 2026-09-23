//go:build gate

// G-EV8 (CONTRACT.md §10) — determinism recorded. Two runs of the same registered id against the same
// (committed) input produce byte-identical evidence once START:/END: timestamps are stripped, UNLESS the
// entry opts out with `nondeterministic_note` — in which case the header must carry the note, not silently
// allow the difference.
package evalrunner

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestGEV8_TwoRunsByteIdenticalAfterTimestamps(t *testing.T) {
	fx := newFixture(t)
	fx.setResident(map[string]string{"gpt-oss:20b": "sha-abc123"})
	fx.registerAndCommit([]registryEntry{standardEntry("det")})

	r1 := run(t, fx, nil, "--eval", "det", "--out", "ops/ev8-evidence/run1.txt")
	wantStarted(t, r1)
	e1, ok := waitForFinished(filepath.Join(fx.root, "ops/ev8-evidence/run1.txt"), 15*time.Second)
	if !ok {
		t.Fatalf("first run never finished")
	}

	r2 := run(t, fx, nil, "--eval", "det", "--out", "ops/ev8-evidence/run2.txt")
	wantStarted(t, r2)
	e2, ok := waitForFinished(filepath.Join(fx.root, "ops/ev8-evidence/run2.txt"), 15*time.Second)
	if !ok {
		t.Fatalf("second run never finished")
	}

	if stripTimestamps(e1) != stripTimestamps(e2) {
		t.Errorf("two runs of the same deterministic eval differ once timestamps are stripped:\n--- run1 ---\n%s\n--- run2 ---\n%s", e1, e2)
	}
	if !regexp.MustCompile(`(?m)^DECODE: .*"temp":\s*0`).MatchString(e1) {
		t.Errorf("no DECODE: line carrying the registry entry's decode params:\n%s", e1)
	}
}

func TestGEV8_NondeterministicNoteExcusesDifference(t *testing.T) {
	fx := newFixture(t)
	fx.setResident(map[string]string{"gpt-oss:20b": "sha-abc123"})
	const note = "output includes a random per-run identifier by design"
	fx.registerAndCommit([]registryEntry{{
		ID: "rand", Script: "eval/scripts/randomval.py", InputSet: "eval/goldset/basic.json",
		Models: []string{"gpt-oss:20b"}, NondeterministicNote: note,
	}})

	r1 := run(t, fx, nil, "--eval", "rand", "--out", "ops/ev8-evidence/r1.txt")
	wantStarted(t, r1)
	e1, ok := waitForFinished(filepath.Join(fx.root, "ops/ev8-evidence/r1.txt"), 15*time.Second)
	if !ok {
		t.Fatalf("first run never finished")
	}
	r2 := run(t, fx, nil, "--eval", "rand", "--out", "ops/ev8-evidence/r2.txt")
	wantStarted(t, r2)
	e2, ok := waitForFinished(filepath.Join(fx.root, "ops/ev8-evidence/r2.txt"), 15*time.Second)
	if !ok {
		t.Fatalf("second run never finished")
	}

	if stripTimestamps(e1) == stripTimestamps(e2) {
		t.Fatalf("FIXTURE INVALID: the random-suffix script produced identical output twice — this run does not exercise the opt-out")
	}
	for _, e := range []string{e1, e2} {
		if !strings.Contains(e, "NOTE: "+note) {
			t.Errorf("no `NOTE: %s` line excusing the difference:\n%s", note, e)
		}
		if idx1, idx2 := strings.Index(e, "DECODE:"), strings.Index(e, "NOTE: "+note); idx1 < 0 || idx2 < idx1 {
			t.Errorf("NOTE: line is not immediately after DECODE: as CONTRACT.md §10 requires:\n%s", e)
		}
	}
}
