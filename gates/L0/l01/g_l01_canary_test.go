//go:build gate

// Gate L0.1 — recovery supervisor: liveness + semantic canary.
// docs/02-DELIVERABLES.md §D-L0 L0.1 · docs/01-ARCHITECTURE.md §5.1.
//
// Written before the implementation, against ../CONTRACT.md, without reading any code.
//
// LOGIC-ONLY, declared so at design time (docs/02 §0, docs/03 §4). The canary's real producer is
// a served model answering a fixed-prompt/fixed-seed probe (LIVE, L0.6-adjacent). What is gated
// here is the property INDEPENDENT of the model: the health predicate can reject a degenerate
// answer and a throttled (too-slow) one, and still accept the golden. The gate references
// PRODUCTION's own Golden — it never supplies its own expected answer (docs/04 #1).
package l01

import (
	"testing"
	"time"

	"superconductor/core/supervisor"
)

// within returns a latency comfortably inside the bound; over returns one past it.
func within() time.Duration { return supervisor.LatencyBound - time.Nanosecond }
func over() time.Duration   { return supervisor.LatencyBound + time.Second }

// G-L01a — "PORT RESPONDS" MUST NOT PASS. A live-but-degenerate model returns a response that is
// not the golden answer; the canary must reject it. This is the whole reason the health check is
// semantic and not a ping (docs/01 §5.1), and docs/04 #8 verbatim: a predicate that cannot say
// "no" is not a predicate.
//
// Mutant at acceptance: Canary body → `return true`. This test reddens.
func TestGL01a_DegenerateResponseIsCaught(t *testing.T) {
	degenerate := supervisor.Golden + " …and then everything melted into an ocean of nothing, nothing, nothing"
	if supervisor.Canary(degenerate, within()) {
		t.Fatalf("G-L01a FAILED: Canary accepted a degenerate response (not the golden answer) as healthy.\n"+
			"The port answered but the model is loaded-but-degenerate — the exact state a semantic canary "+
			"exists to catch and a liveness ping misses (docs/01 §5.1). A canary that cannot reject garbage "+
			"is a constant-true predicate wearing a health badge (docs/04 #8).\n"+
			"golden=%q degenerate=%q", supervisor.Golden, degenerate)
	}
	// A distinct, obviously-wrong response — guards against a Canary that merely checks "non-empty".
	if supervisor.Canary("OK", within()) {
		t.Fatal("G-L01a FAILED: Canary accepted the response \"OK\" as healthy. It is not the golden answer; " +
			"a canary that passes any non-empty string is not checking the answer.")
	}
}

// G-L01b — THE GOLDEN MUST PASS. The other direction: a health check that is never healthy is as
// useless as one that is always healthy. A correct, within-bound response is healthy.
//
// Mutant at acceptance: Canary body → `return false`. This test reddens.
func TestGL01b_GoldenWithinBoundIsHealthy(t *testing.T) {
	if !supervisor.Canary(supervisor.Golden, within()) {
		t.Fatalf("G-L01b FAILED: Canary rejected the GOLDEN answer within the latency bound as unhealthy.\n"+
			"A canary that is never healthy triggers endless restarts against a working model. golden=%q "+
			"bound=%s", supervisor.Golden, supervisor.LatencyBound)
	}
}

// G-L01c — THE LATENCY BOUND IS ENFORCED. A correct answer that arrives too slowly is a
// throttled/degenerate state, not a healthy one (docs/01 §5.1: the canary is asserted "within a
// latency bound"). Without this, a model crawling at shed-level-5 clock reads as healthy.
//
// Mutant at acceptance: drop the `latency <= LatencyBound` check. This test reddens.
func TestGL01c_OverLatencyBoundIsNotHealthy(t *testing.T) {
	if supervisor.Canary(supervisor.Golden, over()) {
		t.Fatalf("G-L01c FAILED: Canary accepted the golden answer that breached the latency bound (%s) as "+
			"healthy. A correct-but-too-slow answer is a throttled model, not a healthy one; ignoring latency "+
			"lets a thermally-throttled service read green.", supervisor.LatencyBound)
	}
}
