#!/usr/bin/env sh
# MUTANT (RSW-1 of CONTRACT.md §6) -- delete retrieveKnown's `len(docIDs) > 0` case entirely, so a
# scoped request falls straight through to the unscoped `e.retrieve != nil` branch -- a scope named on
# the wire is silently ignored, the exact "silently widened" docs/07 §3 forbids. Under this mutant, RSW-2
# (ask, scoped away from the citing document) and RSW-4 (report, same) must wrongly keep admitting
# knownText `measured`, because the scope was never applied. RSW-1/RSW-3 (correctly-scoped) stay green:
# the unscoped corpus still contains knownID's own chunk, so it is still admitted either way -- this
# mutant is only visible on the WRONG-scope arm, which is why RSW-2/RSW-4's own mutant (this one) is
# distinct from RSW-1/RSW-3's (g-rsw-2, the swap).
set -eu
f=cmd/scd/verbs.go

n="$(grep -c 'case len(docIDs) > 0:' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-rsw-1-drop-scoped-branch: expected exactly one 'case len(docIDs) > 0:' line in ${f}; found" >&2
    echo "                            ${n}. retrieveKnown has been reshaped -- re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\tcase len\(docIDs\) > 0:\n\t\tkept = e\.retrieveScoped\(query, knowledge\.RerankedMax, docIDs\)\n//' "${f}"

if grep -qF 'case len(docIDs) > 0:' "${f}"; then
    echo "g-rsw-1-drop-scoped-branch: the scoped case survived -- mutation did not apply" >&2
    exit 1
fi
if grep -qF 'kept = e.retrieveScoped(query, knowledge.RerankedMax, docIDs)' "${f}"; then
    echo "g-rsw-1-drop-scoped-branch: the retrieveScoped call survived -- mutation did not apply as" >&2
    echo "                            expected." >&2
    exit 1
fi
exit 0
