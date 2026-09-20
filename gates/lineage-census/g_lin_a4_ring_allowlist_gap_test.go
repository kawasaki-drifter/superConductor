//go:build gate

// G-LIN-a4 (CONTRACT.md §1c) — the ling/ring grammar anchor's own `ALLOW_SHORT` list has not caught up
// with ordinary technical English. D-8's ruling (ops/conductor/DECISIONS-LOG.md) explicitly asked for a
// fixture covering "`ring`, `ling`, `step`, `bring`, `string`, and any others the reviewer's own fixture
// authoring surfaces" — this is that fixture, for the eight the audit measured missing.
//
// MEASURED against the real `scripts/lineage.sh`'s live pattern text before this file was written
// (`grep -E`, not Python's `re`, which mis-evaluates POSIX `[:alnum:]` classes): `ring-0`, `ring-3`,
// `ring-signature`, `ring-shaped`, `ring-around`, `ring-topology`, `ring-oscillator`, `ring-terminal` all
// match `DENY_SHORT`'s `(ling|ring)-[[:alnum:]][[:alnum:].-]*` and none matches `ALLOW_SHORT`.
//
// This is a NEW file, not an edit to `g_lin_ab_spelling_test.go` — that file's `collide` table is frozen
// and deliberately uses NON-hyphenated forms (`ringBuf`, `step3 :=`) that never reach the ling/ring
// anchor at all; these eight are hyphenated `ring-<alnum>` and reach it exactly the way a real Ring-family
// tag would. See CONTRACT.md's change log and `REVIEW-r161-*.md`.
//
// A mutant for this gate is owed at the NEXT acceptance of this unit (`docs/03` §3) — none exists yet
// because the fix (widening `ALLOW_SHORT`) has not been built. Until then this test is RED against the
// live `scripts/lineage.sh`, which is the correct and intended state: the gate precedes the fix.
package lineagecensus

import (
	"fmt"
	"testing"
)

var ringFalsePositives = []string{
	"ring-0",
	"ring-3",
	"ring-signature",
	"ring-shaped",
	"ring-around",
	"ring-topology",
	"ring-oscillator",
	"ring-terminal",
}

// TestGLin_a4_RingCompoundsStayClean — each ordinary technical-English `ring-` compound, dropped into
// plain code (never a model-binding context in any family), must not be a violation.
func TestGLin_a4_RingCompoundsStayClean(t *testing.T) {
	root := newBase(t)
	baseClean(t, root)

	if len(ringFalsePositives) == 0 {
		t.Fatal("the ring-compound table is empty — an emptied table passes vacuously")
	}

	for _, w := range ringFalsePositives {
		w := w
		t.Run(sane(w), func(t *testing.T) {
			body := fmt.Sprintf("package svc\n\n// a comment-free line naming the term under test\nvar zzProbe = %q\n", w)
			wantClean(t, probe(t, root, "svc/zz_probe_a4.go", body), "ordinary technical-English compound "+w)
		})
	}
}
