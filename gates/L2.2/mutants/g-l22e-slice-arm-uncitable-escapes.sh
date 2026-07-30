#!/usr/bin/env sh
# MUTANT (G2.2e) — the BOUNDED-SLICE arm stops filtering, and the Go re-check goes with it.
#
# The mirror of g-l22e-fts-arm-uncitable-escapes, and the arm that matters more than it looks. The
# empty-Text branch is what serves a caller that has no query text — the boot snapshot path
# `retrieveKnown` takes (24RET-P1), and any consumer that asks the store for "the corpus" rather
# than for an answer. It is the arm a gate is least likely to drive, because writing a query string
# is the natural thing to do, and it is exactly the arm the vacuous G2.2e never touched.
#
# The FTS arm's guard is deliberately LEFT STANDING here, so a RED verdict attributes to this
# statement and not to the other one. As with its sibling, the Go re-check goes in the same mutation
# because the two defences are in depth: deleting one alone leaves the invariant intact and would be
# misread as a vacuous gate rather than as correct belt-and-suspenders.
#
# Verified against CODE: the anchor carries `WHERE ... ORDER BY id`, which appears only in the slice
# statement — the FTS statement orders by bm25 and the prose above both says `provenance <> ''` with
# no WHERE, so neither can satisfy it.
set -eu
f=services/knowledge/store.go

nsl="$(grep -c "WHERE provenance <> '' ORDER BY id LIMIT ?" "${f}")"
if [ "${nsl}" -ne 1 ]; then
    echo "g-l22e-slice-arm-uncitable-escapes: expected exactly 1 slice-arm provenance guard in ${f}," >&2
    echo "                                    found ${nsl}. Retrieve has been reshaped — re-author." >&2
    exit 1
fi
if ! perl -0ne 'exit(/\t\tif c\.Provenance == "" \{\n(\t\t\t\/\/[^\n]*\n)+\t\t\tcontinue\n\t\t\}\n/ ? 0 : 1)' "${f}"; then
    echo "g-l22e-slice-arm-uncitable-escapes: the Go re-check does not match its recorded shape in ${f}" >&2
    echo "                                    — re-author this mutant against it." >&2
    exit 1
fi

perl -0pi -e "s/WHERE provenance <> '' ORDER BY id LIMIT \?/ORDER BY id LIMIT ?/" "${f}"
perl -0pi -e 's/\t\tif c\.Provenance == "" \{\n(?:\t\t\t\/\/[^\n]*\n)+\t\t\tcontinue\n\t\t\}\n//' "${f}"

if grep -q "WHERE provenance <> '' ORDER BY id" "${f}"; then
    echo "g-l22e-slice-arm-uncitable-escapes: the slice-arm guard survived — mutation did not apply" >&2
    exit 1
fi
if grep -q 'if c.Provenance == "" {' "${f}"; then
    echo "g-l22e-slice-arm-uncitable-escapes: the Go re-check survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -q "AND c.provenance <> ''" "${f}"; then
    echo "g-l22e-slice-arm-uncitable-escapes: the FTS arm's guard was removed too — this mutant must" >&2
    echo "                                    leave it standing, or it cannot attribute to the slice arm." >&2
    exit 1
fi
exit 0
