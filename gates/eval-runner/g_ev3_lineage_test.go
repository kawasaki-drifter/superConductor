//go:build gate

// G-EV3 (CONTRACT.md §4) — resident AND lineage-clean models only. Every tag in a registered entry's
// `models[]` must be resident (per the stubbed `ollama list`) and must clear the REAL `scripts/lineage.sh`
// census — never a second, hand-maintained exclusion list. Probes use real family strings already live in
// this project's own lineage list (`qwen3:14b` excluded; `gpt-oss:20b`/`gemma4:26b` clean), so this unit
// delegates to the family list rather than re-deriving it.
package evalrunner

import (
	"path/filepath"
	"testing"
	"time"
)

func TestGEV3_NotResidentRefused(t *testing.T) {
	fx := newFixture(t)
	// gpt-oss:20b is never marked resident
	fx.registerAndCommit([]registryEntry{{
		ID: "absent", Script: "eval/scripts/ok.py", InputSet: "eval/goldset/basic.json",
		Models: []string{"gpt-oss:20b"},
	}})
	r := run(t, fx, nil, "--eval", "absent", "--out", "ops/ev3-evidence/a.txt")
	wantRefused(t, r, "not-resident")
}

// TestGEV3_ExcludedLineageRefused: qwen3:14b is a real, named-excluded tag in this project's own lineage
// list (docs/00 §3; `24RETR-P21`'s own row notes qwen baselines are disqualified for exactly this reason).
// Marking it resident must not be enough to run it — the census still refuses it.
func TestGEV3_ExcludedLineageRefused(t *testing.T) {
	fx := newFixture(t)
	fx.setResident(map[string]string{"qwen3:14b": "sha-excluded"})
	fx.registerAndCommit([]registryEntry{{
		ID: "excluded", Script: "eval/scripts/ok.py", InputSet: "eval/goldset/basic.json",
		Models: []string{"qwen3:14b"},
	}})
	r := run(t, fx, nil, "--eval", "excluded", "--out", "ops/ev3-evidence/b.txt")
	wantRefused(t, r, "excluded-lineage")
}

// One clean model resident, one excluded model resident — the excluded member of the list still blocks the
// whole entry (an eval cannot partially run against a roster missing one member).
func TestGEV3_OneExcludedAmongCleanRefused(t *testing.T) {
	fx := newFixture(t)
	fx.setResident(map[string]string{"gpt-oss:20b": "sha-abc123", "qwen3:14b": "sha-excluded"})
	fx.registerAndCommit([]registryEntry{{
		ID: "mixed", Script: "eval/scripts/ok.py", InputSet: "eval/goldset/basic.json",
		Models: []string{"gpt-oss:20b", "qwen3:14b"},
	}})
	r := run(t, fx, nil, "--eval", "mixed", "--out", "ops/ev3-evidence/c.txt")
	wantRefused(t, r, "excluded-lineage")
}

// Control: resident AND clean (two real, currently-rostered tags) clears EV3.
func TestGEV3_ResidentCleanRunsControl(t *testing.T) {
	fx := newFixture(t)
	fx.setResident(map[string]string{"gpt-oss:20b": "sha-abc123", "gemma4:26b": "sha-def456"})
	fx.registerAndCommit([]registryEntry{{
		ID: "clean-pair", Script: "eval/scripts/ok.py", InputSet: "eval/goldset/basic.json",
		Models: []string{"gpt-oss:20b", "gemma4:26b"}, Decode: map[string]any{"temp": 0},
	}})
	r := run(t, fx, nil, "--eval", "clean-pair", "--out", "ops/ev3-evidence/d.txt")
	wantStarted(t, r)
	if _, ok := waitForFile(filepath.Join(fx.root, "ops/ev3-evidence/d.txt"), 15*time.Second); !ok {
		t.Errorf("resident, lineage-clean roster — evidence never appeared")
	}
}
