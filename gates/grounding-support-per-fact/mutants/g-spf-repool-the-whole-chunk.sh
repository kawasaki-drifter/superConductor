#!/usr/bin/env sh
# CERTIFYING MUTANT for gates/grounding-support-per-fact (G-SPF), owed at ACCEPTANCE (CONTRACT.md §4).
#
# THE FINDING'S OWN OWED MUTANT, named verbatim in CONTRACT.md §4 and REPORT-24GROUND-P9 H3: "revert the
# per-fact scoping to whole-chunk aggregation — pool the token set / polarity / bigram set across the whole
# chunk again". 24GROUND-P9 is that ChunkBacksClaim decided support over the WHOLE PARAGRAPH pooled into one
# token bag / one negation parity / one bigram set, so a claim that RECOMBINES two facts of the paragraph
# ("valve A's subject with valve B's number", or a "not" borrowed from a neighbouring sentence) passed all
# three necessary conditions though no single fact stated it and one fact CONTRADICTS it — the shipped
# `measured`, cited fabrication (docs/00:47 IMMUTABLE, :50 provenance classes never launder).
#
# The fix decides support PER FACT: ChunkBacksClaim splits the chunk into sentences and ORs sentenceBacksClaim
# over them (backs iff SOME single sentence backs it). This mutant reverts that in ONE edit: it replaces the
# per-sentence iteration with a single "sentence" that IS the whole chunk, so sentenceBacksClaim runs once
# over the pooled paragraph — the exact pre-fix behaviour.
#
# Against it, the four recombination arms (G-SPF-a A-subject/B-number, G-SPF-b B-subject/A-number, G-SPF-c
# three-fact, G-SPF-d borrowed-polarity) come back backs=true against want=false and TestGSPF goes RED. It
# was GREEN before (the shipped per-fact veto refuses all four). The two per-fact controls (ctl-pos, ctl-neg)
# STAY GREEN — a claim one sentence genuinely states is covered/polarity-consistent/bigram-contained over the
# whole pool too — so the mutant reintroduces cross-fact pooling and nothing else, which is exactly what the
# four RED arms must observe (and NOT "rejects paragraphs").
#
# Anchored on the wrapper's own iteration expression (the decision — split then OR), not a comment.
set -eu

F="api/grounding/support.go"

# Replace the per-sentence iteration with a single whole-chunk "sentence": pool the paragraph again.
perl -0777 -pi -e 's/range splitSentences\(chunkText\)/range []string{chunkText} \/* g-spf mutant: repool whole chunk (24GROUND-P9) *\//' "$F"

# Verify it applied, against CODE (comments are not evidence): the loop now iterates the whole chunk as one
# segment, and the call to splitSentences from the wrapper is gone.
if ! grep -q 'range \[\]string{chunkText} /\* g-spf mutant: repool whole chunk' "$F"; then
	echo "MUTANT DID NOT APPLY: ChunkBacksClaim no longer iterates the pooled whole chunk" >&2
	exit 1
fi
if grep -q 'range splitSentences(chunkText)' "$F"; then
	echo "MUTANT DID NOT APPLY: the per-sentence iteration is still present" >&2
	exit 1
fi
