//go:build gate

// G-LIN-a3 (CONTRACT.md §1b) — seven BARE ollama-library-tag spellings named in `24LINEAGE-P3`
// (OPEN-FINDINGS, prover pass 179) are the SAME three families `24CONF-P7`'s fix (`g_lin_a2_…`) just
// named — MiniMax, inclusionAI's Ling/Ring, StepFun — publishing SIBLING tags the widened `DENY` still
// misses, because the fix enumerated the six tags it was shown rather than the families' shape.
//
// MEASURED against the real `scripts/lineage.sh`, post-`24CONF-P7`-fix, before this file was written
// (a throwaway `re.search` replay of the live `DENY_LONG`/`DENY_SHORT` text — not inferred, run):
//
//	minimax-text-01 — MiniMax's other foundation-model line; DENY_SHORT's `minimax-m[0-9]` requires
//	                  literal "-m" then a digit, which "-text-01" does not contain.
//	minimax-vl-01   — MiniMax, multimodal variant; same gap.
//	minimax-01      — MiniMax, bare; same gap.
//	ling-flash-2.0  — inclusionAI's Ling line; DENY_LONG has the literal string "ling-mini" only —
//	                  no substring match for "ling-flash".
//	ring-flash      — inclusionAI's Ring line; DENY_LONG has the literal string "ring-1t" only — same
//	                  gap, sibling tag.
//	step-3          — StepFun; DENY_LONG has the org token "stepfun", not the bare tag family "step".
//	step1x          — StepFun; same gap.
//
// SCOPE, DELIBERATE: J and S contexts only, same reasoning as `g_lin_a2_missed_spellings_test.go`.
//
// This is a NEW file, not an edit to `g_lin_a2_missed_spellings_test.go` — that file's own six rows
// stay exactly as they measured `24CONF-P7`'s gap and are frozen. Precedent: `g_lin_a2_…` itself,
// added post-acceptance for the same reason. See CONTRACT.md's change log and `REVIEW-r159-*.md`.
//
// THE OPEN QUESTION `24LINEAGE-P3` RAISES — enumerated tags vs. a grammar-anchored short tier — is
// NOT decided by this gate. This gate asserts the EFFECT (these seven strings are caught) regardless
// of which strategy the builder picks to reach it; see `REVIEW-r159-*.md` and `ops/conductor/
// DECISIONS-PENDING.md` D-8 for that separate, non-blocking design question.
//
// A mutant for this gate is owed at the NEXT acceptance of this unit (`docs/03` §3) — none exists yet
// because the fix has not been built. Until then this test is RED against the live
// `scripts/lineage.sh`, which is the correct and intended state: the gate precedes the fix.
package lineagecensus

import (
	"fmt"
	"testing"
)

// siblingSpelling is a bare ollama-library tag the post-24CONF-P7 census still does not catch, from a
// family DENY already names (for the failure message only — DENY is not read by this test).
type siblingSpelling struct {
	family string
	tag    string
}

var siblingBareTags = []siblingSpelling{
	{"minimax", "minimax-text-01"},
	{"minimax", "minimax-vl-01"},
	{"minimax", "minimax-01"},
	{"inclusionai (ling)", "ling-flash-2.0"},
	{"inclusionai (ring)", "ring-flash"},
	{"stepfun", "step-3"},
	{"stepfun", "step1x"},
}

// TestGLin_a3_SiblingOllamaTagsAreCaught — each family's other real ollama-library tag, dropped into a
// J binding and an S binding, must be caught exactly like the six `g_lin_a2_…` already asserts.
func TestGLin_a3_SiblingOllamaTagsAreCaught(t *testing.T) {
	root := newBase(t)
	baseClean(t, root)

	if len(siblingBareTags) == 0 {
		t.Fatal("the sibling-spelling table is empty — an emptied table passes vacuously")
	}

	for _, m := range siblingBareTags {
		m := m
		t.Run("J_"+sane(m.family)+"__"+sane(m.tag), func(t *testing.T) {
			body := fmt.Sprintf("{\n  \"models\": [\n    {\n      \"role\": \"probe\",\n      \"ollama_tag\": %q\n    }\n  ]\n}\n", m.tag)
			wantCaught(t, probe(t, root, "provisioning/zz_probe_a3.json", body), "provisioning/zz_probe_a3.json")
		})
		t.Run("S_"+sane(m.family)+"__"+sane(m.tag), func(t *testing.T) {
			body := fmt.Sprintf("#!/bin/sh\nollama pull %s\n", m.tag)
			wantCaught(t, probe(t, root, "scripts/zz_probe_a3.sh", body), "scripts/zz_probe_a3.sh")
		})
	}
}
