#!/usr/bin/env sh
# MUTANT (G-PCC-c) — close the set by REFUSING THE WORLD: every class the product serves becomes
# `ungrounded`, so no non-canonical token can ever escape. CONTRACT §6 item 3.
#
# THE STORY, AND IT IS THE CHEAPEST GREEN IN THE UNIT. `G-PCC-a`, `-b`, `-d` and `-f` are all REFUSE halves —
# they say what must not be served. A one-line closure that returns the floor unconditionally satisfies every
# one of them, passes `go vet`, needs no new test, and reads as maximally conservative: *if in doubt, claim
# nothing*. What it actually does is delete the product (`docs/01` §7's over-refusal wall — a recorded failure
# mode, not an escape): every corpus-grounded fact the appliance holds is now presented to the operator as
# ungrounded reasoning, and `docs/00` §2's whole purpose — the citation that takes them back to their own
# data — is gone. It is the same degenerate this reviewer's own history warns about, and `G-PCC-c` is the arm
# that exists to make it cost something.
#
# WHERE THE CONTRACT'S PREDICTION WAS WRONG, AND IT IS RECORDED RATHER THAN QUIETLY REPAIRED. §6 item 3
# predicted `G-PCC-c` AND `G-PCC-e` both RED. Only `c` reds. `G-PCC-e` asserts that the backed line's TEXT
# survives into the report, and the report keeps the text of any line whose citation survives WHATEVER its
# class — the citation survives here, because `keptCitations` asks the claim's ARRIVING class, which this
# mutation does not touch. So the report floor cannot see a collapse of the served class. Measured, not
# predicted; `CONTRACT.md` change-log row 3 carries the correction. No arm needs to change: `c` alone blocks
# the degenerate on the answer path, and `gpcc-e` (this reviewer's, added at acceptance) blocks the report
# path's own version of it directly.
#
# Verified against CODE, never comments: the anchor is the recognition branch with its punctuation, and the
# post-conditions assert the branch is gone AND that the floor is still what is returned.
set -eu
f=services/agent/class.go

nknown="$(grep -c 'if c.Known() {' "${f}")"
nfloor="$(grep -c 'return envelope.Ungrounded' "${f}")"
if [ "${nknown}" -ne 1 ] || [ "${nfloor}" -ne 1 ]; then
    echo "gpcc-c-canonicalise-everything-to-ungrounded: expected exactly one recognition branch and one" >&2
    echo "                                             floor return in ${f}; found ${nknown} and ${nfloor}." >&2
    echo "                                             closeClass has been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\tif c\.Known\(\) \{\n\t\treturn c\n\t\}\n//' "${f}"

if grep -q 'if c.Known() {' "${f}"; then
    echo "gpcc-c-canonicalise-everything-to-ungrounded: the recognition branch survived — mutation did not" >&2
    echo "                                             apply." >&2
    exit 1
fi
if ! grep -q 'return envelope.Ungrounded' "${f}"; then
    echo "gpcc-c-canonicalise-everything-to-ungrounded: the floor return is gone; closeClass would not" >&2
    echo "                                             compile and the RED would certify a compile error." >&2
    exit 1
fi
exit 0
