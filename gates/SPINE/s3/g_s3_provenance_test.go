//go:build gate

// Gate SPINE S.3 — provenance non-laundering.  docs/02-DELIVERABLES.md §D-SPINE S.3 · docs/00 §3
//
// Written before the implementation, against ../CONTRACT.md, without reading any code.
// "No class may launder into another." measured is the unique top — the only class citable as a
// grounded fact. An output is NEVER more authoritative than its weakest source, and you cannot
// manufacture a grounded fact from inference, computation, or general reasoning.
package s3

import (
	"testing"

	"superconductor/api/envelope"
	"superconductor/api/grounding"
)

// G-S3a — mixing a non-measured input taints the whole. No laundering UP to measured.
//
// This is the core of "computed-by-ad-hoc-code can never be silently cited as a grounded
// observation" and "an inferred conclusion cannot be relabelled as a measured fact."
func TestGS3a_DeriveDoesNotLaunderUpToMeasured(t *testing.T) {
	cases := []struct {
		name string
		in   []envelope.Class
	}{
		{"measured+inferred", []envelope.Class{envelope.Measured, envelope.Inferred}},
		{"measured+computed", []envelope.Class{envelope.Measured, envelope.Computed}},
		{"measured+ungrounded", []envelope.Class{envelope.Measured, envelope.Ungrounded}},
	}
	for _, c := range cases {
		if got := grounding.Derive(c.in...); got == envelope.Measured {
			t.Fatalf("G-S3a FAILED (%s): Derive returned measured from a mix containing a non-measured input.\n"+
				"An output is never more authoritative than its weakest source. Deriving measured from "+
				"inference/computation/general-reasoning is laundering a guess into a grounded fact — docs/00 §3.",
				c.name)
		}
	}
}

// G-S3b — all-measured survives as measured. Vacuity guard.
//
// If this fails, Derive is just "always downgrade", and G-S3a passed for the wrong reason. The
// non-laundering rule must not destroy legitimately grounded provenance either.
func TestGS3b_AllMeasuredStaysMeasured(t *testing.T) {
	if got := grounding.Derive(envelope.Measured, envelope.Measured); got != envelope.Measured {
		t.Fatalf("G-S3b FAILED: Derive(measured, measured) = %q, not measured.\n"+
			"A rule that downgrades even all-grounded material is not preventing laundering, it is erasing "+
			"provenance. measured survives IFF every input is measured.", got)
	}
}

// G-S3c — CanCiteAs refuses every promotion to measured.
//
// You cannot present inference, computation, or general reasoning in an output that CLAIMS to be
// a measured fact. This is the predicate the report writer must consult before citing.
func TestGS3c_CannotCiteNonMeasuredAsMeasured(t *testing.T) {
	for _, src := range []envelope.Class{envelope.Inferred, envelope.Computed, envelope.Ungrounded} {
		if grounding.CanCiteAs(src, envelope.Measured) {
			t.Fatalf("G-S3c FAILED: CanCiteAs(%q, measured) == true. A non-measured source may not be "+
				"presented as a grounded fact — that is the laundering the provenance classes exist to stop.", src)
		}
	}
}

// G-S3d — CanCiteAs permits identity and the measured downgrade. THE OTHER HALF.
//
// A predicate that refuses everything trivially passes G-S3c and blocks all legitimate citation.
// Quoting a measured fact inside an inferred conclusion is a downgrade, not a promotion, and is
// allowed; a class cited as itself is always allowed.
func TestGS3d_PermitsIdentityAndDowngrade(t *testing.T) {
	if !grounding.CanCiteAs(envelope.Inferred, envelope.Inferred) {
		t.Fatal("G-S3d FAILED: CanCiteAs(inferred, inferred) == false. A class cited as itself must be " +
			"allowed, or the predicate rejects everything and G-S3c is vacuous.")
	}
	if !grounding.CanCiteAs(envelope.Measured, envelope.Inferred) {
		t.Fatal("G-S3d FAILED: CanCiteAs(measured, inferred) == false. Quoting a measured fact inside an " +
			"inferred output is a DOWNGRADE, not laundering — it must be permitted.")
	}
}
