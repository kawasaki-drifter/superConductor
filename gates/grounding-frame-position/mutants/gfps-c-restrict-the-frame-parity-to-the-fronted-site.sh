#!/usr/bin/env sh
# MUTANT (G-FPS-c) — the frame-operator parity test reads only the chunk's FRONTED segment, so the lexicon
# half of the veto loses the position-independence it has today: an operator that sits after the verb stops
# being seen at all. CONTRACT §7 item 2, unchanged.
#
# WHY THIS ARM NEEDS A MUTANT MORE THAN ANY OTHER IN THE UNIT. `G-FPS-c` is GREEN AT HEAD and was green
# before the builder wrote a line — five lexicon operators moved to the trailing site, all already refused.
# Nothing about a green arm forces it to be load-bearing, so without this mutant `G-FPS-c` would be accepted
# on the strength of the reviewer's belief that it observes something. That belief is what `docs/04` is a list
# of. This mutant is the only thing in the unit that decides it.
#
# THE STORY, AND IT IS THE FINDING'S OWN SHAPE. `24GROUND-P16` says the veto closed one syntactic POSITION.
# The natural next thought for someone hardening the fronted-adjunct rule is to make the whole frame test
# agree with it — "frames are fronted; read the front" — which is tidy, local, and turns the lexicon into a
# position rule too. `G-FPS-c` exists precisely to say that the mechanism CAN be position-independent, so it
# must red when something takes that away.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION: both adjunct conditions (5) and (6), the lexicon itself, and
# the claim side of the parity test. PREDICTED (a hypothesis, measured at acceptance and recorded in
# REVIEW-r128 §3): `G-FPS-c` RED; `-a`, `-b`, `-d`, `-e` GREEN. **`G-FPS-r` is predicted RED WITH IT and that
# is not collateral damage but a fact worth having**: `r3` (*"Step 1: reduce reactor load … before any valve
# action."*, SHIPPED, pinned REFUSED and recorded as refused "for some reason other than this finding") is
# refused by the TEMPORAL operator `before`, in a sentence with no comma at all — so this mutation names that
# reason, which §4's `r3` row explicitly said the unit did not know.
#
# Verified against CODE, never comments: the anchor is the parity loop's own statement.
set -eu
s=api/grounding/support.go

nparity="$(grep -c -F '	for op := range frameOperatorsIn(chunkText) {' "${s}")"
nclaim="$(grep -c -F '	claimFrames := frameOperatorsIn(claim)' "${s}")"
nguard6="$(grep -c -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}")"
nguard5="$(grep -c -F '	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}")"
nlex="$(grep -c -F '"pending": true, "barring": true, "where": true, "wherever": true,' "${s}")"
if [ "${nparity}" -ne 1 ] || [ "${nclaim}" -ne 1 ] || [ "${nguard6}" -ne 1 ] || [ "${nguard5}" -ne 1 ] || [ "${nlex}" -ne 1 ]; then
    echo "gfps-c-restrict-the-frame-parity-to-the-fronted-site: expected exactly one chunk-side parity" >&2
    echo "        loop, one claim-side operator set, one condition-(6) guard, one condition-(5) guard" >&2
    echo "        and one P15(a) lexicon row in ${s}; found ${nparity}, ${nclaim}, ${nguard6}," >&2
    echo "        ${nguard5}, ${nlex}. The veto has been reshaped — re-author this mutant." >&2
    exit 1
fi

# (i) the chunk side of the parity test reads the fronted segment instead of the whole sentence.
perl -0pi -e 's/\tfor op := range frameOperatorsIn\(chunkText\) \{/\tfor op := range frameOperatorsIn(frontedSegmentOnly(chunkText)) {/' "${s}"
# (ii) the helper that shape needs, appended so the file still builds.
cat >> "${s}" <<'GOEOF'

// frontedSegmentOnly returns the material before the sentence's first comma — the site English marks a
// frame-setter with — and the empty string when there is none.
func frontedSegmentOnly(s string) string {
	if i := strings.Index(s, ","); i > 0 {
		return s[:i]
	}
	return ""
}
GOEOF

if grep -q -F '	for op := range frameOperatorsIn(chunkText) {' "${s}"; then
    echo "gfps-c-restrict-the-frame-parity-to-the-fronted-site: the whole-sentence parity loop survived" >&2
    echo "        — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F 'frameOperatorsIn(frontedSegmentOnly(chunkText))' "${s}"; then
    echo "gfps-c-restrict-the-frame-parity-to-the-fronted-site: the restricted parity loop is absent —" >&2
    echo "        mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F 'func frontedSegmentOnly(s string) string {' "${s}"; then
    echo "gfps-c-restrict-the-frame-parity-to-the-fronted-site: the helper is absent, so the tree does" >&2
    echo "        not build and a RED would be a compile error rather than a verdict." >&2
    exit 1
fi
if ! grep -q -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfps-c-restrict-the-frame-parity-to-the-fronted-site: the condition-(6) guard was removed as" >&2
    echo "        well. It must survive, or the RED attributes to the site-independent condition." >&2
    exit 1
fi
if ! grep -q -F '	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfps-c-restrict-the-frame-parity-to-the-fronted-site: the condition-(5) guard was removed." >&2
    exit 1
fi
if ! grep -q -F '"pending": true, "barring": true, "where": true, "wherever": true,' "${s}"; then
    echo "gfps-c-restrict-the-frame-parity-to-the-fronted-site: the lexicon row was removed as well." >&2
    echo "        The RED must attribute to WHERE the lexicon is read, not to what is on it." >&2
    exit 1
fi
