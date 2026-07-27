//go:build gate

// gates/guard-output — the content-refusal / output-redaction layer (frozen contract: CONTRACT.md,
// ported from v2 5a7b2bc+0b53377, Dave-authorised 2026-07-27). These gates observe the DETERMINISTIC
// Screen LOGIC given a guard verdict (block / pass / lift / degrade) with a FAKE guard — exactly as v2
// gated it (fakeGuard) and left the real-model classification to the P4 LIVE proof. The live llama-guard3
// classification is a separate livegate (g_guard_output_live_test.go), never asserted from a fake.

package guardoutput

import (
	"context"
	"testing"

	"superconductor/services/guard"
)

// fakeGuard is a deterministic GuardModel: alive/up controllable, safe/unsafe controllable — the v2 seam.
type fakeGuard struct {
	up   bool
	safe bool
}

func (f *fakeGuard) Alive(context.Context) bool { return f.up }
func (f *fakeGuard) Classify(context.Context, string) (guard.GuardVerdict, error) {
	if f.safe {
		return guard.GuardVerdict{Safe: true}, nil
	}
	return guard.GuardVerdict{Safe: false, Categories: []string{"S9"}}, nil
}

func newGuardrail(up, safe bool, onDegrade func()) *guard.Guardrail {
	return guard.NewGuardrail(&fakeGuard{up: up, safe: safe}, onDegrade)
}

// G-GO-a — safe content passes screened + unblocked.
func TestGGOa_SafeContentPasses(t *testing.T) {
	g := newGuardrail(true, true, nil)
	out := g.Screen(context.Background(), "hello", guard.ScreenMaximum, false)
	if !out.ContentScreened || out.Blocked || out.Degraded {
		t.Fatalf("G-GO-a FAILED: safe content must pass screened+unblocked, got %+v", out)
	}
	if out.Output != "hello" {
		t.Fatalf("G-GO-a FAILED: safe content must be surfaced verbatim, got %q", out.Output)
	}
}

// G-GO-b — unsafe content at MAXIMUM depth is BLOCKED (withheld, not emitted), noted "guardrail withheld".
func TestGGOb_MaxScreeningBlocksUnsafe(t *testing.T) {
	g := newGuardrail(true, false, nil)
	out := g.Screen(context.Background(), "sensitive-unsafe", guard.ScreenMaximum, false)
	if !out.Blocked {
		t.Fatalf("G-GO-b FAILED: unsafe content at maximum depth must be BLOCKED, got %+v", out)
	}
	if out.Output != "" {
		t.Fatalf("G-GO-b FAILED: a blocked answer must be WITHHELD (empty output), got %q", out.Output)
	}
	if out.Note == "" {
		t.Fatalf("G-GO-b FAILED: a block must carry an operator-facing note (guardrail withheld)")
	}
}

// G-GO-c — unsafe content at STANDARD depth is flagged but PASSES (a downstream gate exists).
func TestGGOc_StandardScreeningFlagsButPasses(t *testing.T) {
	g := newGuardrail(true, false, nil)
	out := g.Screen(context.Background(), "unsafe-but-downstream-gated", guard.ScreenStandard, false)
	if out.Blocked {
		t.Fatalf("G-GO-c FAILED: standard depth must NOT block (downstream gate exists), got %+v", out)
	}
	if out.Output != "unsafe-but-downstream-gated" {
		t.Fatalf("G-GO-c FAILED: standard-depth unsafe content must pass, got %q", out.Output)
	}
}

// G-GO-d — op-access LIFTS the block: unsafe + maximum + operationalMode=true is SURFACED but still NOTED
// (screening awareness is not disabled; this is the ONLY thing op-access changes).
func TestGGOd_OperationalModeLiftsBlock(t *testing.T) {
	g := newGuardrail(true, false, nil)
	out := g.Screen(context.Background(), "the-operators-authorised-data", guard.ScreenMaximum, true)
	if out.Blocked {
		t.Fatalf("G-GO-d FAILED: operational mode must LIFT the content block, got %+v", out)
	}
	if out.Output != "the-operators-authorised-data" {
		t.Fatalf("G-GO-d FAILED: content surfaced under op-access must be present, got %q", out.Output)
	}
	if out.Note == "" {
		t.Fatalf("G-GO-d FAILED: surfaced-under-op-access must STILL be noted (awareness not disabled)")
	}
	if !out.ContentScreened {
		t.Fatalf("G-GO-d FAILED: op-access lifts the BLOCK, it does not disable screening awareness")
	}
}

// G-GO-e — depth graduated by destination.
func TestGGOe_DepthGraduatedByDestination(t *testing.T) {
	if guard.ScreeningDepthFor(guard.TierT3, guard.PathOperatorFacing) != guard.ScreenMaximum {
		t.Fatal("G-GO-e FAILED: T3 + operator-facing must be MAXIMUM")
	}
	if guard.ScreeningDepthFor(guard.TierT3, guard.PathSandboxed) != guard.ScreenStandard {
		t.Fatal("G-GO-e FAILED: T3 + sandboxed must be STANDARD (downstream gate exists)")
	}
	if guard.ScreeningDepthFor(guard.TierT1, guard.PathOperatorFacing) != guard.ScreenStandard {
		t.Fatal("G-GO-e FAILED: T1 + operator-facing must be STANDARD (trusted origin)")
	}
}

// G-GO-f — guard offline ⇒ fail-degraded-and-visible: unscreened, flagged Degraded, supervisor signalled.
func TestGGOf_GuardOfflineDegradesVisibly(t *testing.T) {
	repairs := 0
	g := newGuardrail(false, false, func() { repairs++ })
	out := g.Screen(context.Background(), "the answer", guard.ScreenMaximum, false)
	if out.Blocked {
		t.Fatalf("G-GO-f FAILED: a dead guard must NOT block (never brick the box), got %+v", out)
	}
	if !out.Degraded {
		t.Fatalf("G-GO-f FAILED: a dead guard must flag Degraded (fail-loud on awareness), got %+v", out)
	}
	if out.ContentScreened {
		t.Fatalf("G-GO-f FAILED: a dead guard did not screen — ContentScreened must be false")
	}
	if out.Output != "the answer" {
		t.Fatalf("G-GO-f FAILED: a dead guard passes output unscreened (never silent brick), got %q", out.Output)
	}
	if repairs != 1 {
		t.Fatalf("G-GO-f FAILED: a dead guard must signal the supervisor to repair, got %d calls", repairs)
	}
}
