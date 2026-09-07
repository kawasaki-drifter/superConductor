//go:build !gate

package main

import (
	"regexp"
	"slices"
	"strings"

	"superconductor/services/knowledge"
)

// Phase 3, STEP 1 (24RETR-P4): TIER 2 of the deterministic attribution ranking designed on paper in
// this arc's own STEP 0 checkpoint (TASKS.md) — section-scope affinity. TIER 1 (entity evidence) is
// NOT new code: it is the EXISTING `ChunkOrDocumentMentionsAllEntities` filter already inside
// attributeByArgmax's own loop. TIER 3 (verifier score) is the EXISTING argmax, also unchanged. This
// file is the one new piece: a NARROWLY-scoped preference, among candidates that already survive
// TIER 1, for the chunk whose own section matches an EXPLICIT structural reference the question
// itself names ("the introduction", "table 3") — never a general keyword-overlap match against the
// whole heading text, which STEP 0's own paper-check measured would have ACTIVELY REGRESSED
// `isc-china-1` (the wrong chunk's real heading, "## Scale", coincidentally matches the question's
// own word "scale").

// extractHeadingPrefix returns the portion of retrievalText that precedes the chunk's own verbatim
// text — the section-heading path (and, for a table row, its header row) ingestion prepends
// (ingestion/ingest.py's own retrieval_text construction: "heading_path + \n + text", or
// "heading_path + \n + header_row + \n + row_text" for a table row, or bare text with no prefix at
// all when the chunk carries no heading). Verified against the real store this phase's own STEP 0
// checkpoint (TASKS.md) — not assumed from reading ingest.py alone.
//
// ok=false is an EXPLICIT no-parse fallback, never a guess: retrievalText that matches NEITHER known
// shape (this phase's own directive: "skip the tier, never guess") returns ok=false, and the caller
// treats that chunk as carrying no heading affinity signal at all — it can still win TIER 2 by
// default if EVERY candidate fails to parse (see sectionScopeFilter below), but never through a
// fabricated match.
func extractHeadingPrefix(retrievalText, text string) (prefix string, ok bool) {
	if retrievalText == text {
		return "", true // no heading path at all -- a real, recognized shape, not a parse failure
	}
	suffix := "\n" + text
	if strings.HasSuffix(retrievalText, suffix) {
		return retrievalText[:len(retrievalText)-len(suffix)], true
	}
	return "", false // matches neither known shape -- skip, never guess
}

// sectionMarkerRe matches ONE of a deliberately short, enumerated set of structural-reference words —
// the `absenceMarkers`/`denialMarkers` posture (cmd/scd/attribute.go, api/grounding/support.go): named
// self-referential structure words, not a general keyword-overlap detector. "executive summary" is
// the one two-word marker; the rest are single words. A trailing number (`\s*(\d+)`) is captured for
// the four countable structure types ("chapter 3", "table 12", "annex A" is NOT covered -- digits
// only, no measured need yet for lettered annexes).
var sectionMarkerRe = regexp.MustCompile(`(?i)\b(introduction|foreword|executive summary|conclusion|abstract|chapter|table|annex|appendix)\b\s*(\d+)?`)

type sectionMarker struct {
	word string // lowercased marker word
	num  string // "" for an unnumbered marker (introduction/foreword/executive summary/conclusion/abstract)
}

// extractSectionMarkers finds every marker occurrence in s, deduplicated.
func extractSectionMarkers(s string) []sectionMarker {
	var out []sectionMarker
	seen := map[sectionMarker]bool{}
	for _, m := range sectionMarkerRe.FindAllStringSubmatch(s, -1) {
		sm := sectionMarker{word: strings.ToLower(m[1]), num: m[2]}
		if !seen[sm] {
			seen[sm] = true
			out = append(out, sm)
		}
	}
	return out
}

// questionSectionMarker reports the ONE structural marker the question names, or ok=false if the
// question names none OR more than one (ambiguous — never guess which one governs).
func questionSectionMarker(question string) (sectionMarker, bool) {
	ms := extractSectionMarkers(question)
	if len(ms) != 1 {
		return sectionMarker{}, false
	}
	return ms[0], true
}

// headingMatchesMarker reports whether headingPrefix itself names the SAME marker (word AND number,
// where the marker carries one) the question named.
func headingMatchesMarker(headingPrefix string, want sectionMarker) bool {
	return slices.Contains(extractSectionMarkers(headingPrefix), want)
}

// sectionScopeFilter is TIER 2 itself: given candidates that already survived TIER 1 (entity
// evidence — the caller's own job, unchanged), narrow to the subset whose OWN heading affinity
// matches the question's named structural marker — but ONLY when at least one candidate actually
// matches. A NO-OP in every other case: no marker in the question, no candidate's heading parses, or
// no candidate matches the marker that IS present — falls back to the full input set unchanged, by
// design (STEP 0's own invariant: this tier can only PREFER among ties, never manufacture a new
// refusal reason the entity/verifier tiers didn't already produce).
func sectionScopeFilter(candidates []knowledge.Chunk, question string) []knowledge.Chunk {
	marker, ok := questionSectionMarker(question)
	if !ok {
		return candidates
	}
	var matched []knowledge.Chunk
	for _, c := range candidates {
		prefix, ok := extractHeadingPrefix(c.RetrievalText, c.Text)
		if !ok {
			continue // no-parse fallback: this candidate contributes no signal, never guessed at
		}
		if headingMatchesMarker(prefix, marker) {
			matched = append(matched, c)
		}
	}
	if len(matched) == 0 {
		return candidates // no candidate matched -- fall back to the unnarrowed set, never over-refuse
	}
	return matched
}
