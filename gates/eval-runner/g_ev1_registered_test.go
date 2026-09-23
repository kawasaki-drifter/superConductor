//go:build gate

// G-EV1 (CONTRACT.md §2) — registered evals only: `--eval <id>` must resolve in HEAD's `eval/registry.json`
// AND its `script` must exist under `--root`. Both halves: an id that clears both actually starts.
package evalrunner

import (
	"path/filepath"
	"testing"
	"time"
)

func TestGEV1_UnregisteredIDRefused(t *testing.T) {
	fx := newFixture(t) // seeded with an empty, committed registry
	r := run(t, fx, nil, "--eval", "nope", "--out", "ops/ev1-evidence/a.txt")
	wantRefused(t, r, "unregistered")
}

func TestGEV1_UncommittedRegistrationRefused(t *testing.T) {
	fx := newFixture(t)
	fx.setRegistry([]registryEntry{{
		ID: "foo", Script: "eval/scripts/ok.py", InputSet: "eval/goldset/basic.json",
		Models: []string{"gpt-oss:20b"},
	}}) // written, NOT committed — HEAD still has the seeded empty array
	r := run(t, fx, nil, "--eval", "foo", "--out", "ops/ev1-evidence/b.txt")
	wantRefused(t, r, "unregistered")
}

func TestGEV1_RemovedFromHEADRefused(t *testing.T) {
	fx := newFixture(t)
	fx.registerAndCommit([]registryEntry{{
		ID: "foo", Script: "eval/scripts/ok.py", InputSet: "eval/goldset/basic.json",
		Models: []string{"gpt-oss:20b"},
	}})
	fx.registerAndCommit(nil) // a later commit removes it
	r := run(t, fx, nil, "--eval", "foo", "--out", "ops/ev1-evidence/c.txt")
	wantRefused(t, r, "unregistered")
}

func TestGEV1_ScriptMissingRefused(t *testing.T) {
	fx := newFixture(t)
	fx.registerAndCommit([]registryEntry{{
		ID: "ghost", Script: "eval/scripts/does-not-exist.py", InputSet: "eval/goldset/basic.json",
		Models: []string{"gpt-oss:20b"},
	}})
	r := run(t, fx, nil, "--eval", "ghost", "--out", "ops/ev1-evidence/d.txt")
	wantRefused(t, r, "unregistered")
}

// Control: a registered id, committed, whose script exists and whose model is resident actually starts.
func TestGEV1_RegisteredRunsControl(t *testing.T) {
	fx := newFixture(t)
	fx.setResident(map[string]string{"gpt-oss:20b": "sha-abc123"})
	fx.registerAndCommit([]registryEntry{{
		ID: "basic-ok", Script: "eval/scripts/ok.py", InputSet: "eval/goldset/basic.json",
		Models: []string{"gpt-oss:20b"}, Decode: map[string]any{"temp": 0},
	}})
	r := run(t, fx, nil, "--eval", "basic-ok", "--out", "ops/ev1-evidence/e.txt")
	wantStarted(t, r)
	if _, ok := waitForFile(filepath.Join(fx.root, "ops/ev1-evidence/e.txt"), 15*time.Second); !ok {
		t.Errorf("registered id, committed, resident model — evidence never appeared")
	}
}
