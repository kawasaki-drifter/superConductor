#!/usr/bin/env sh
# MUTANT (G-SBL-a) — valueFlagWords, the three-word lexicon SBL-1's whole carve-out is gated on, is
# emptied. The guard's code, baselineConditionMarkers, and the hasValueFlag computation loop are all
# untouched — but with nothing left in valueFlagWords, that loop can never set hasValueFlag true, so the
# guard's first conjunct is permanently false and the carve-out never fires, on any input.
#
# THE STORY. This is the data-side twin of gsbl-a-delete-the-carve-out: instead of short-circuiting the
# guard's code, it starves the guard of the one thing that could ever make it true. A lexicon that ships
# empty — a merge conflict resolved wrong, a config file swapped for a stub, a rename that left the three
# literals in a table nothing reads anymore — reproduces this exactly, and unlike the code-level mutant it
# would compile, vet and even pass a review that only diffs the guard line, because the guard line itself
# never changes.
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION: the guard line itself, baselineConditionMarkers, the
# hasValueFlag loop's own code (`for w := range valueFlagWords`), and every other condition. Only the map
# literal's three entries are removed. PREDICTED: G-SBL-a RED (all four rows revert to REFUSED — hasValueFlag
# is never true, so the guard's marker check is never reached); G-SBL-b/-c GREEN, unchanged (neither arm's
# verdict at HEAD depended on hasValueFlag ever being true: -b's rows are refused by falling through the
# guard either way, -c never reaches condition (6)'s drop test).
#
# Verified against CODE, never comments: the anchor is the map literal's own entry line.
set -eu
s=api/grounding/support.go

nentries="$(grep -c -F '	"nominal": true, "rated": true, "typical": true,' "${s}")"
nguard="$(grep -c -F '		if hasValueFlag && i+n < len(clean) && baselineConditionMarkers[clean[i+n]] {' "${s}")"
if [ "${nentries}" -ne 1 ] || [ "${nguard}" -ne 1 ]; then
    echo "gsbl-a-empty-the-flag-lexicon: expected exactly one valueFlagWords entry line and one guard" >&2
    echo "        line in ${s}; found ${nentries}, ${nguard}. The lexicon or guard has been reshaped —" >&2
    echo "        re-author this mutant." >&2
    exit 1
fi

perl -pi -e 's/\t"nominal": true, "rated": true, "typical": true,\n//' "${s}"

if grep -q -F '	"nominal": true, "rated": true, "typical": true,' "${s}"; then
    echo "gsbl-a-empty-the-flag-lexicon: the entry line survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F 'var valueFlagWords = map[string]bool{' "${s}"; then
    echo "gsbl-a-empty-the-flag-lexicon: the map declaration itself was removed as well — it must SURVIVE" >&2
    echo "        empty, so the RED attributes to an empty lexicon, not a missing variable (a compile" >&2
    echo "        error, not a mutant)." >&2
    exit 1
fi
if ! grep -q -F '		if hasValueFlag && i+n < len(clean) && baselineConditionMarkers[clean[i+n]] {' "${s}"; then
    echo "gsbl-a-empty-the-flag-lexicon: the guard line was changed as well. It must SURVIVE, so the RED" >&2
    echo "        attributes to the lexicon being empty, not to the guard's own code changing." >&2
    exit 1
fi
