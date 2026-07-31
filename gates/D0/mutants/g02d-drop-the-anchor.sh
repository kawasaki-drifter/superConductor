#!/usr/bin/env sh
# MUTANT (G0.2d) — the ACCEPT half. The match is widened until it hits INSIDE a quoted path.
#
# THIS IS THE CHEAPEST WRONG FIX TO 24EXAM-P1, AND IT PASSES EVERY REJECT ARM THERE IS. Faced with
# `?? "gates/D0/caf\303\251_test.go"` walking past `grep '^gates/'`, the obvious move is to stop
# anchoring — then the quote no longer matters and all seven encoding probes go green. It is wrong:
# `notgates/D0/x_test.go` and `docs/gates/README.md` are ordinary work and are now REFUSED, so the
# build loop cannot land a file whose path merely contains the substring.
#
# A REAL BUG SOMEONE COULD SHIP: a one-character edit that turns every reject probe green is exactly
# what a hurried fix looks like, and nothing but the accept arms distinguishes it from the real one.
# `gates/` MEANS THE EXAM DIRECTORY, NOT THE SUBSTRING — the rule has already been defeated once by a
# directory named `gate/`, which is this same confusion in the other direction.
#
# It must NOT red the reject arms: this mutation makes the rule STRICTER, so plain, space, non-ASCII,
# tab, backslash, double-quote and both renames all stay refused. A mutant that reddens both halves
# would not tell you which half broke.
#
# Verified against CODE: the glob is a case arm inside the record loop, exactly one occurrence.
set -eu

f=scripts/check-gates-protected.sh
before="$(grep -cF '      gates/*) printf "%s\n" "${p}" ;;' "${f}")"
if [ "${before}" -ne 1 ]; then
    echo "g02d-drop-the-anchor: expected exactly 1 path-match case arm in ${f}, found ${before}." >&2
    echo "                      The record loop has been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's{      gates/\*\) printf "%s\\n" "\$\{p\}" ;;}{      *gates/*) printf "%s\\n" "\$\{p\}" ;; # MUTANT g02d-drop-the-anchor}' "${f}"

if grep -qF '      gates/*) printf "%s\n" "${p}" ;;' "${f}"; then
    echo "g02d-drop-the-anchor: the anchored glob survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '      *gates/*) printf "%s\n" "${p}" ;; # MUTANT g02d-drop-the-anchor' "${f}"; then
    echo "g02d-drop-the-anchor: the widened glob is not present — mutation did not apply" >&2
    exit 1
fi
exit 0
