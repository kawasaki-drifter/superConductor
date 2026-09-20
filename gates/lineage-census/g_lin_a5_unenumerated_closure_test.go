//go:build gate

// G-LIN-a5 (CONTRACT.md §1d) — the grammar anchor's own closure bet, measured. D-8 moved MiniMax,
// inclusionAI's Ling/Ring, and StepFun off per-tag enumeration specifically so that a family's next,
// not-yet-published tag would be caught without a new gate row. That bet was never itself gated:
// `g_lin_a3_…`'s table (CONTRACT §1b, frozen) only proves the SEVEN tags `24LINEAGE-P3` named are
// caught — a property per-tag enumeration could equally have satisfied, one row at a time. This gate
// asserts the property enumeration could NOT satisfy: a sibling tag in NO fixture table anywhere in this
// unit is still caught.
//
// MEASURED against the live, shipped grammar-anchored `scripts/lineage.sh` before this file was written:
// all eight fixture tags below are `DENY`-positive today. This gate is GREEN on arrival — no builder work
// is owed — and gets its mutant in this same round, same as `G-LIN-h` (CONTRACT §8): a regression that
// narrows the anchor back toward enumeration (the exact failure this arc has hit twice already, at
// `24CONF-P7` and `24LINEAGE-P3`) would otherwise pass every existing gate in this unit.
//
// SCOPE, DELIBERATE: J and S contexts only, same reasoning as `g_lin_a2_…`/`g_lin_a3_…`.
package lineagecensus

import (
	"fmt"
	"testing"
)

var unenumeratedSiblingTags = []siblingSpelling{
	{"inclusionai (ling)", "ling-2.0"},
	{"inclusionai (ling)", "ling-pro-1.5"},
	{"inclusionai (ring)", "ring-2t"},
	{"inclusionai (ring)", "ring-mini-2"},
	{"minimax", "minimax-audio-01"},
	{"minimax", "minimax-flash-2"},
	{"stepfun", "step-9"},
	{"stepfun", "step2x"},
}

// TestGLin_a5_UnenumeratedSiblingTagsAreCaught — a tag named in NO fixture table anywhere in this unit,
// from each of the three grammar-anchored families, must still be caught: the anchor's reason to exist.
func TestGLin_a5_UnenumeratedSiblingTagsAreCaught(t *testing.T) {
	root := newBase(t)
	baseClean(t, root)

	if len(unenumeratedSiblingTags) == 0 {
		t.Fatal("the unenumerated-sibling-tag table is empty — an emptied table passes vacuously")
	}

	for _, m := range unenumeratedSiblingTags {
		m := m
		for _, tag := range siblingBareTags {
			if tag.tag == m.tag {
				t.Fatalf("%q is already in g_lin_a3_…'s frozen table — this gate exists to test tags NO table names", m.tag)
			}
		}
		t.Run("J_"+sane(m.family)+"__"+sane(m.tag), func(t *testing.T) {
			body := fmt.Sprintf("{\n  \"models\": [\n    {\n      \"role\": \"probe\",\n      \"ollama_tag\": %q\n    }\n  ]\n}\n", m.tag)
			wantCaught(t, probe(t, root, "provisioning/zz_probe_a5.json", body), "provisioning/zz_probe_a5.json")
		})
		t.Run("S_"+sane(m.family)+"__"+sane(m.tag), func(t *testing.T) {
			body := fmt.Sprintf("#!/bin/sh\nollama pull %s\n", m.tag)
			wantCaught(t, probe(t, root, "scripts/zz_probe_a5.sh", body), "scripts/zz_probe_a5.sh")
		})
	}
}
