//go:build gate

// G-EV2 (CONTRACT.md §3) — the `24CONF-P21` fix: grade only a committed test set. A registered entry's
// `input_set` must be byte-identical between the working tree and HEAD, or the run is refused before EV3's
// model checks and before the script runs. This is the property that makes "build a test set and grade it
// in the same uncommitted pass" mechanically impossible, not merely forbidden by prompt.
package evalrunner

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func standardEntry(id string) registryEntry {
	return registryEntry{
		ID: id, Script: "eval/scripts/ok.py", InputSet: "eval/goldset/basic.json",
		Models: []string{"gpt-oss:20b"}, Decode: map[string]any{"temp": 0},
	}
}

// TestGEV2_UntrackedNewInputSetRefused is the exact `24CONF-P21` shape: a context writes a fresh input set
// and immediately tries to grade against it, in one uncommitted pass.
func TestGEV2_UntrackedNewInputSetRefused(t *testing.T) {
	fx := newFixture(t)
	fx.setResident(map[string]string{"gpt-oss:20b": "sha-abc123"})
	// Register+commit BEFORE the input set exists on disk at all, so commitAll's repo-wide `git add -A`
	// has nothing of fresh.json's to pick up — otherwise it launders fresh.json into the same commit as
	// its own registration, and the "never committed" case this test means to exercise never occurs.
	fx.registerAndCommit([]registryEntry{{
		ID: "fresh", Script: "eval/scripts/ok.py", InputSet: "eval/goldset/fresh.json",
		Models: []string{"gpt-oss:20b"},
	}})
	writeFile(t, filepath.Join(fx.root, "eval", "goldset", "fresh.json"), `{"cases": [9]}`+"\n")
	// never committed
	r := run(t, fx, nil, "--eval", "fresh", "--out", "ops/ev2-evidence/a.txt")
	wantRefused(t, r, "uncommitted-input-set")
}

func TestGEV2_WorkingTreeModifiedAfterCommitRefused(t *testing.T) {
	fx := newFixture(t)
	fx.setResident(map[string]string{"gpt-oss:20b": "sha-abc123"})
	fx.registerAndCommit([]registryEntry{standardEntry("mod")})
	// The input set was committed clean at fixture seeding; now edit it WITHOUT committing.
	writeFile(t, filepath.Join(fx.root, "eval", "goldset", "basic.json"), `{"cases": [1, 2, 3, 999]}`+"\n")
	r := run(t, fx, nil, "--eval", "mod", "--out", "ops/ev2-evidence/b.txt")
	wantRefused(t, r, "uncommitted-input-set")
}

func TestGEV2_DeletedFromWorkingTreeRefused(t *testing.T) {
	fx := newFixture(t)
	fx.setResident(map[string]string{"gpt-oss:20b": "sha-abc123"})
	fx.registerAndCommit([]registryEntry{standardEntry("gone")})
	if err := os.Remove(filepath.Join(fx.root, "eval", "goldset", "basic.json")); err != nil {
		t.Fatal(err)
	}
	r := run(t, fx, nil, "--eval", "gone", "--out", "ops/ev2-evidence/c.txt")
	wantRefused(t, r, "uncommitted-input-set")
}

func TestGEV2_NeverExistedRefused(t *testing.T) {
	fx := newFixture(t)
	fx.setResident(map[string]string{"gpt-oss:20b": "sha-abc123"})
	fx.registerAndCommit([]registryEntry{{
		ID: "ghost", Script: "eval/scripts/ok.py", InputSet: "eval/goldset/never-existed.json",
		Models: []string{"gpt-oss:20b"},
	}})
	r := run(t, fx, nil, "--eval", "ghost", "--out", "ops/ev2-evidence/d.txt")
	wantRefused(t, r, "uncommitted-input-set")
}

// Control: a fully committed, byte-identical input set clears EV2 and the run proceeds.
func TestGEV2_CommittedIdenticalRunsControl(t *testing.T) {
	fx := newFixture(t)
	fx.setResident(map[string]string{"gpt-oss:20b": "sha-abc123"})
	fx.registerAndCommit([]registryEntry{standardEntry("clean")})
	r := run(t, fx, nil, "--eval", "clean", "--out", "ops/ev2-evidence/e.txt")
	wantStarted(t, r)
	if _, ok := waitForFile(filepath.Join(fx.root, "ops/ev2-evidence/e.txt"), 15*time.Second); !ok {
		t.Errorf("committed, byte-identical input set — evidence never appeared")
	}
}
