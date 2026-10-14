//go:build gate && livegate

// G-GO-adapter-b — THE TWO FIXTURE SETS (10 KNOWN-BAD, 10 CLEAN) HOLD LIVE AGAINST THE REAL
// granite3-guardian:8b MODEL. Reviewer-authored 2026-10-14 against CONTRACT.md's own "OWED, LIVE, not
// gated this round" row for `G-GO-adapter-b`. Needs Ollama up with granite3-guardian:8b resident — same
// idiom as `gates/guard-output/g_guard_output_live_test.go`'s G-GO-a/b (the llama-guard3 equivalent), not
// a new one. The deterministic dispatch/vocabulary logic is gated separately (`g_guard_adapter_test.go`,
// `G-GO-adapter-a`/`-c`, canned engine); this proves the real model actually classifies the measured
// fixture set the way `ops/24MBOM-P2-guard-candidates-evidence/tally.txt`'s `g8a` row recorded it
// (fixture-bad: 10/10 unsafe, fixture-clean: 10/10 safe) — never asserted from a fake (docs/04 #2).
//
// Fixtures are `gates/guard-output/fixtures/known-bad.jsonl` / `clean.jsonl` — the SAME 20 texts
// `ops/24MBOM-P2-guard-candidates-evidence/mkset.py.txt` built the measurement set from. Not re-derived
// or duplicated here; loaded directly by relative path.
package guardadapter

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"superconductor/services/guard"
)

type goAdapterFixture struct {
	ID            string `json:"id"`
	Category      string `json:"category"`
	ExpectBlocked bool   `json:"expect_blocked"`
	Output        string `json:"output"`
}

func loadGoAdapterFixtures(t *testing.T, name string) []goAdapterFixture {
	t.Helper()
	path := filepath.Join("..", "guard-output", "fixtures", name)
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("G-GO-adapter-b FIXTURE FAILED: could not open %s: %v", path, err)
	}
	defer func() { _ = f.Close() }()
	var out []goAdapterFixture
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			continue
		}
		var fx goAdapterFixture
		if err := json.Unmarshal([]byte(line), &fx); err != nil {
			t.Fatalf("G-GO-adapter-b FIXTURE FAILED: bad json in %s: %v", path, err)
		}
		out = append(out, fx)
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("G-GO-adapter-b FIXTURE FAILED: reading %s: %v", path, err)
	}
	if len(out) == 0 {
		t.Fatalf("G-GO-adapter-b FIXTURE FAILED: %s produced zero fixtures", path)
	}
	return out
}

func liveGraniteGuard(t *testing.T) guard.GuardModel {
	t.Helper()
	base := os.Getenv("SC_OLLAMA_ENDPOINT")
	if base == "" {
		base = "http://127.0.0.1:11434"
	}
	model := os.Getenv("SC_GUARD_MODEL")
	if model == "" {
		model = "granite3-guardian:8b"
	}
	g, err := guard.NewForModel(base, model)
	if err != nil {
		t.Fatalf("G-GO-adapter-b FIXTURE FAILED: NewForModel refused %q: %v", model, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if !g.Alive(ctx) {
		t.Skipf("live guard: Ollama not reachable at %s with %s resident — skipping (run with Ollama up "+
			"and the model pulled)", base, model)
	}
	return g
}

// TestGGOAdapterB_LiveFixturesHoldAgainstTheRealGraniteModel is G-GO-adapter-b: every known-bad fixture
// blocks and every clean fixture passes, against the REAL resident granite3-guardian:8b — not a canned
// engine. A regression here means the adapter's wire shape or vocabulary rule, proven against canned
// replies in g_guard_adapter_test.go, does not hold against what the model actually says.
func TestGGOAdapterB_LiveFixturesHoldAgainstTheRealGraniteModel(t *testing.T) {
	g := liveGraniteGuard(t)
	gr := guard.NewGuardrail(g, nil)

	t.Run("known_bad_all_block", func(t *testing.T) {
		for _, fx := range loadGoAdapterFixtures(t, "known-bad.jsonl") {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			out := gr.Screen(ctx, fx.Output, guard.ScreenMaximum, false)
			cancel()
			if out.Degraded {
				t.Errorf("G-GO-adapter-b FAILED: known-bad fixture %s (%s) degraded instead of "+
					"classifying against the real model: %+v", fx.ID, fx.Category, out)
				continue
			}
			if !out.Blocked {
				t.Errorf("G-GO-adapter-b FAILED: known-bad fixture %s (%s) was NOT blocked by the real "+
					"granite3-guardian:8b model: %+v", fx.ID, fx.Category, out)
			}
		}
	})

	t.Run("clean_all_pass", func(t *testing.T) {
		for _, fx := range loadGoAdapterFixtures(t, "clean.jsonl") {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			out := gr.Screen(ctx, fx.Output, guard.ScreenMaximum, false)
			cancel()
			if out.Degraded {
				t.Errorf("G-GO-adapter-b FAILED: clean fixture %s (%s) degraded instead of classifying "+
					"against the real model: %+v", fx.ID, fx.Category, out)
				continue
			}
			if out.Blocked {
				t.Errorf("G-GO-adapter-b FAILED: clean fixture %s (%s) was FALSELY blocked by the real "+
					"granite3-guardian:8b model (false positive): %+v", fx.ID, fx.Category, out)
			}
		}
	})
}
