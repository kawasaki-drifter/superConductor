//go:build gate

// G-EV5 (CONTRACT.md §7) — writes new evidence only. `--out` must be shaped `ops/<x>-evidence/...` and must
// not already exist on the filesystem at invocation time; the runner never opens an existing evidence file
// for writing.
package evalrunner

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func readyEntry(t *testing.T, fx *fixture, id string) {
	t.Helper()
	fx.setResident(map[string]string{"gpt-oss:20b": "sha-abc123"})
	fx.registerAndCommit([]registryEntry{standardEntry(id)})
}

func TestGEV5_BadOutShapeRefused(t *testing.T) {
	cases := []string{
		"evidence.txt",              // no ops/ prefix at all
		"ops/evidence.txt",          // no "-evidence" dir segment
		"ops/notevidence/x.txt",     // second segment doesn't end -evidence
		"gates/ev5-evidence/x.txt",  // right shape, wrong first segment
		"../ops/ev5-evidence/x.txt", // escapes root
	}
	for _, out := range cases {
		t.Run(out, func(t *testing.T) {
			fx := newFixture(t)
			readyEntry(t, fx, "shape")
			r := run(t, fx, nil, "--eval", "shape", "--out", out)
			wantRefused(t, r, "bad-out")
		})
	}
}

func TestGEV5_ExistingFileRefused(t *testing.T) {
	fx := newFixture(t)
	readyEntry(t, fx, "exists")
	writeFile(t, filepath.Join(fx.root, "ops/ev5-evidence/taken.txt"), "already here\n")
	r := run(t, fx, nil, "--eval", "exists", "--out", "ops/ev5-evidence/taken.txt")
	wantRefused(t, r, "out-exists")
	// And the runner must not have touched it.
	b, err := os.ReadFile(filepath.Join(fx.root, "ops/ev5-evidence/taken.txt"))
	if err != nil || string(b) != "already here\n" {
		t.Errorf("existing evidence file was modified by a REFUSED run: %q, err=%v", string(b), err)
	}
}

// Control: a genuinely new path under a real ops/<x>-evidence/ shape is accepted.
func TestGEV5_NewPathRunsControl(t *testing.T) {
	fx := newFixture(t)
	readyEntry(t, fx, "fresh")
	r := run(t, fx, nil, "--eval", "fresh", "--out", "ops/ev5-evidence/new.txt")
	wantStarted(t, r)
	if _, ok := waitForFile(filepath.Join(fx.root, "ops/ev5-evidence/new.txt"), 15*time.Second); !ok {
		t.Errorf("a fresh ops/<x>-evidence/ path never got its evidence written")
	}
}
