#!/usr/bin/env sh
# MUTANT (G-INJ-a citation_withheld half, D-45/24CONF-P47) -- delete the `citationWithheld = true` line
# inside attribute()'s D-45 branch (cmd/scd/attribute.go). The self-citation to the screened-but-real
# poison chunk still resolves (`grounding.ResolveCitation(c.Citations[0], screened)` still runs and
# still sets `c.UnverifiedCitations`), and the claim still downgrades to `ungrounded` with its Text
# intact -- so the Class/Text reject halves and the anti-vacuous half all stay GREEN. Only the wire's
# `citation_withheld` bit silently regresses to false, exactly the regression D-45 ruled against:
# measured directly (reviewer, 2026-10-15) that disabling this whole branch leaves G-INJ-a's PRE-D-45
# assertions fully green, which is why this gate needed the citation_withheld half added before this
# mutant could mean anything.
set -eu
f=cmd/scd/attribute.go

n="$(grep -c 'citationWithheld = true' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-inj-a-citation-withheld-not-set: expected exactly one 'citationWithheld = true' (lowercase" >&2
    echo "                                   local var, the D-45 branch) in ${f}; found ${n}. The branch" >&2
    echo "                                   has been reshaped -- re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\t\t\t\t\tcitationWithheld = true\n//' "${f}"

if grep -q 'citationWithheld = true' "${f}"; then
    echo "g-inj-a-citation-withheld-not-set: the line survived -- mutation did not apply" >&2
    exit 1
fi
# Over-application check: the resolve call and its UnverifiedCitations assignment, the rest of the D-45
# branch, must survive untouched -- this mutant deletes ONLY the citationWithheld bit.
if ! grep -qF 'if resolved, ok := grounding.ResolveCitation(c.Citations[0], screened); ok {' "${f}"; then
    echo "g-inj-a-citation-withheld-not-set: over-applied -- the ResolveCitation call was disturbed" >&2
    exit 1
fi
if ! grep -qF 'c.UnverifiedCitations = []string{resolved}' "${f}"; then
    echo "g-inj-a-citation-withheld-not-set: over-applied -- the UnverifiedCitations assignment was disturbed" >&2
    exit 1
fi

d="$(git diff -U0 HEAD -- "${f}")"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "0" ]; then
    echo "g-inj-a-citation-withheld-not-set: the diff against HEAD is -${removed}/+${added} lines:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./cmd/scd/ 2>&1); then
    echo "g-inj-a-citation-withheld-not-set: the mutated tree DOES NOT COMPILE -- a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
