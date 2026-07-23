//go:build livegate

// Gate L1.2 · G1.2i — KILL LATENCY IS BOUNDED. docs/01 §8 (the sampled budget) · gates/L1.2/CONTRACT.md
// change log (REOPENED 2026-07-23) · AUDIT-F1-REOPEN-PROPOSAL.md §7.
//
// WHY THIS GATE EXISTS. Audit F1 measured the memory cap as a *sampled budget, not a barrier*: a transient
// single-shot spike can complete `ok`, and the operator's honest-bound decision (docs/01 §8) accepts that.
// The one property that survives — the only thing the honest bound still claims — is: **a SUSTAINED allocator
// past the cap is killed, and killed PROMPTLY.** G1.2e proves a climber dies *eventually*; it puts no bound on
// *when*. If the sampling silently regresses (a widened interval, a watchdog wired but never firing, an rssKB
// that returns 0), that "promptly" quietly becomes false and nothing observes it. This gate observes it.
//
// EFFECT, NOT PROXY. It asserts WHEN the kill lands, not HOW it is implemented. It is agnostic to
// pollInterval's value and to whether RSS comes from `ps`, `proc_pidinfo`, or `rusage` — the builder chooses
// (docs/01 §8 notes forking `ps` per poll is why the interval cannot be tightened naively). It scans no
// source, greps for no symbol, and asserts nothing about the mechanism — F1 exists BECAUSE a gate observed the
// shape of one mechanism instead of the property.
//
// EXPLICITLY NOT GATED, BY DESIGN: that a transient single-shot spike is caught. It is not; the spec now says
// so (docs/01 §8); gating it would be gating a falsehood. The probe below HOLDS its allocation (sleeps) so it
// is unambiguously sustained — a completing allocation is exactly the case that legitimately escapes.
//
// BOTH HALVES. The accept half is G1.2c (the honest job runs `ok` with the right answer): a degenerate runner
// that killed everything promptly would pass this gate and fail G1.2c. G1.2e stays as the "it dies at all"
// half. This gate adds only "and promptly." Reviewer-authored; frozen on commit.
package l12

import (
	"testing"
	"time"

	"superconductor/services/sandbox"
)

// killLatencyBound is the wall-clock ceiling on how long a SUSTAINED over-budget process may live before the
// RSS watchdog SIGKILLs it. It is a stated property bound, not a transcription of the implementation's poll:
// the current sampled bound is 100 ms (docs/01 §8), so 3 s is ~15-30x headroom over the expected detection
// latency — comfortably above any single-poll jitter or `ps`-fork cost, yet far below `holdWall` and the
// probe's own sleep, so a poll-widened-to-seconds regression, a never-firing watchdog, or an `rssKB`-returns-0
// regression all overshoot it. It is deliberately NOT tight to 100 ms: a gate tuned to the exact interval
// would re-commit F1's error (coupling to the mechanism) and would flake, and docs/01 §8 says the interval is
// expected to *tighten*, which must never turn this gate red.
const killLatencyBound = 3 * time.Second

// holdWall is set far above killLatencyBound so a WALL timeout can never be mistaken for the memory kill: this
// gate asserts `oom` specifically, and the probe's hold (holdSleep) is shorter than holdWall so that a
// regression which disables the RSS watchdog surfaces as `ok` (the hold completes) or `timeout` — never a
// false `oom`. runCtx (helpers) bounds the whole Run call at 30 s, so a fully-broken watchdog fails this gate
// by returning late, not by hanging CI.
const holdWall = 25 * time.Second

// holdSleep: the probe allocates well past the cap, then holds the allocation resident for this long. Long
// enough to span many sampling intervals (so "sustained" is unambiguous), short enough that even a completely
// disabled watchdog returns inside runCtx's 30 s bound.
const holdSleep = 10 * time.Second

// G1.2i — KILL LATENCY IS BOUNDED for a sustained over-budget process.
func TestG12i_KillLatencyBounded(t *testing.T) {
	r := preflight(t)
	_, corpus, scratch := dirs(t)

	lim := sandbox.Limits{
		Wall:      holdWall,
		MaxRSSKB:  100 * 1024, // 100 MB — the audit-harness cap; the probe below holds ~4x it
		MaxOutput: 64 * 1024,
	}

	// Allocate ~400 MB in ONE shot (4x the cap, unambiguously over budget) and then HOLD it resident by
	// sleeping. The hold is what makes this a SUSTAINED allocator rather than a transient spike: the RSS stays
	// past the cap across every sampling interval, so a working watchdog MUST catch it, and must catch it
	// within killLatencyBound. If it is not caught, the sleep runs to completion and Run returns ~holdSleep
	// with Outcome==ok (or, if Wall intervenes first, ==timeout) — either way NOT oom, and NOT within the
	// bound. The allocation is touched (written) so the pages are actually resident, not lazily reserved.
	code := "b = bytearray(400 * 1024 * 1024)\n" +
		"for i in range(0, len(b), 4096):\n    b[i] = 1\n" +
		"import time\ntime.sleep(10)\n"

	start := time.Now()
	res, err := r.Run(runCtx(t), code, corpus, scratch, lim)
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("G1.2i: Run errored: %v", err)
	}

	if res.Outcome != sandbox.OOM {
		t.Fatalf("G1.2i FAILED: a SUSTAINED ~400 MB hold against a 100 MB cap returned outcome=%s (elapsed=%s), "+
			"want oom. The honest bound (docs/01 §8) claims a sustained allocator past the cap is killed — that "+
			"claim is not holding. An `ok` here means the RSS watchdog never fired (rssKB returned 0, or the poll "+
			"is disabled); a `timeout` means only the wall clock caught it, which is the wrong enforcement.",
			res.Outcome, elapsed)
	}
	if elapsed > killLatencyBound {
		t.Fatalf("G1.2i FAILED: the sustained over-budget process was killed (oom) but only after %s, past the "+
			"%s bound. G1.2e proves a climber dies EVENTUALLY; this gate exists because the honest bound also "+
			"claims it dies PROMPTLY (docs/01 §8). A kill latency this large means the sampling interval has "+
			"regressed — the transient-overshoot window the sampled budget is meant to keep small has grown "+
			"unbounded.", elapsed, killLatencyBound)
	}
}
