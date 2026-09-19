//go:build gate

// G-LIN-a2 (CONTRACT.md §1a) — six BARE ollama-library-tag spellings named in `24CONF-P7`
// (OPEN-FINDINGS, conformance audit 2026-09-19) are the family's own real-world tag, not the
// org-prefixed Hugging Face form `g_lin_ab_spelling_test.go`'s `published` table already covers, and
// the census misses every one of them.
//
// MEASURED LIVE against the real `scripts/lineage.sh` before this file was written (build/lintest,
// removed): a 34-file clean fixture stays violations=0 with each of these six dropped into an
// `ollama_tag` J-binding, one at a time. Not inferred from the pattern text — run.
//
//	minimax-m2   — MiniMax's own ollama-style tag; DENY_LONG's "minimaxai" token requires the "ai"
//	               suffix, which this bare form lacks.
//	yi1.5:9b     — 01.AI's Yi-1.5 line; DENY_SHORT's `yi[-:][0-9]` requires a `-` or `:` immediately
//	               after "yi", and "yi1.5" has "1" there instead.
//	bge:large    — BAAI's bge; DENY_SHORT's short-tier bge rule is `bge-` or `bge_`, colon not covered.
//	gte:base     — the gte embedder family; same gap, colon form of `gte-`/`gte_`.
//	ling-mini:2b — inclusionAI's Ling line; only the org-prefixed "inclusionAI/Ling-mini-2.0" is caught
//	               (via the "inclusionai" token) — the bare ollama tag carries no org token at all.
//	ring-1t      — inclusionAI's Ring line; same gap as ling-mini, bare form has no "inclusionai" token.
//
// SCOPE, DELIBERATE: only J (ollama_tag JSON binding) and S (`ollama pull` in a .sh) are asserted. A
// bare ollama-library tag is exactly the spelling that appears in those two contexts (a loadout
// manifest, a pull script) — the P (Python `MODEL = "…"` constant) context is what the org-prefixed HF
// form in the existing `published` table already exists to cover, and adding these short tags there
// too would risk reding ordinary code the way `bge`/`gte`/`yi` already have to be held to a short tier
// for. That scoping choice, not an oversight, is why this file does not touch `contextsFor`.
//
// This is a NEW file, not an edit to the frozen `g_lin_ab_spelling_test.go` — `gates/lineage-census`
// was ACCEPTED at r156 (`77de8f16d`) and its existing table stays exactly as certified. Precedent:
// r138 "repair the arc's own exam" for the same shape of post-acceptance hole. See CONTRACT.md's
// change log for the recorded reason and `REVIEW-r158-*.md` for this round's account.
//
// A mutant for this gate is owed at the NEXT acceptance of this unit (`docs/03` §3) — one does not
// exist yet because the fix (widening DENY to catch these six) has not been built. Until then this
// test is RED against the live `scripts/lineage.sh`, which is the correct and intended state: the gate
// precedes the fix.
package lineagecensus

import (
	"fmt"
	"testing"
)

// missedSpelling is a bare ollama-library tag the census does not catch today, paired with the family
// it belongs to (for the failure message only — the DENY family list is not read by this test).
type missedSpelling struct {
	family string
	tag    string
}

var missedBareTags = []missedSpelling{
	{"minimax", "minimax-m2"},
	{"yi", "yi1.5:9b"},
	{"bge", "bge:large"},
	{"gte", "gte:base"},
	{"inclusionai (ling)", "ling-mini:2b"},
	{"inclusionai (ring)", "ring-1t"},
}

// TestGLin_a2_BareOllamaTagsAreCaught — each family's real ollama-library tag, dropped into a J
// binding (an `ollama_tag` line in a loadout JSON) and an S binding (`ollama pull <tag>` in a shell
// script), must be caught (exit 1, a `BOUND-…` line naming the file) exactly like the org-prefixed
// Hugging Face form the existing table already asserts.
func TestGLin_a2_BareOllamaTagsAreCaught(t *testing.T) {
	root := newBase(t)
	baseClean(t, root)

	if len(missedBareTags) == 0 {
		t.Fatal("the missed-spelling table is empty — an emptied table passes vacuously")
	}

	for _, m := range missedBareTags {
		m := m
		t.Run("J_"+sane(m.family)+"__"+sane(m.tag), func(t *testing.T) {
			body := fmt.Sprintf("{\n  \"models\": [\n    {\n      \"role\": \"probe\",\n      \"ollama_tag\": %q\n    }\n  ]\n}\n", m.tag)
			wantCaught(t, probe(t, root, "provisioning/zz_probe_a2.json", body), "provisioning/zz_probe_a2.json")
		})
		t.Run("S_"+sane(m.family)+"__"+sane(m.tag), func(t *testing.T) {
			body := fmt.Sprintf("#!/bin/sh\nollama pull %s\n", m.tag)
			wantCaught(t, probe(t, root, "scripts/zz_probe_a2.sh", body), "scripts/zz_probe_a2.sh")
		})
	}
}
