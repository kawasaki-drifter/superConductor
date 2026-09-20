#!/usr/bin/env sh
# MUTANT i-anchor-not-column-one (gates/lineage-census, G-LIN-i, CONTRACT.md §9, `24LINEAGE-P6`): the
# `^` column-one anchor is dropped from the ATTESTED: marker read, so `ATTESTED:` is recognized anywhere on
# a line -- a table cell (`| ATTESTED: x |`), a bullet (`- ATTESTED: x`), a blockquote (`> ATTESTED: x`), or
# backtick-wrapping (`` `ATTESTED: x` ``) would all silently start attesting again, exactly the false
# promise CONTRACT §9 used to make before this round corrected it ("regardless of ... surrounding markdown
# table syntax") and exactly the shape that silently broke the two real, already-committed
# ops/conductor/MBOM-ATTESTATION.md rows when they were hand-written backtick-wrapped.
#
# Mutates scripts/lineage.sh. Runs from the repo root. The anchor must occur exactly 1 time(s) -- if the
# script was reworded the mutant refuses (RE-DERIVE it, never re-point it) -- and the result is verified
# against the FILE and against `git diff`, never against a comment.
set -eu
f="scripts/lineage.sh"
if [ ! -f "${f}" ]; then
    echo "mutant i-anchor-not-column-one: ${f} is missing" >&2
    exit 1
fi
python3 - "${f}" <<'PY'
import sys
p = sys.argv[1]
old = "grep -Ei '^ATTESTED:[[:space:]]' \"${manifest_rel}\" > \"${manihits}\" 2> /dev/null"
new = "grep -Ei 'ATTESTED:[[:space:]]' \"${manifest_rel}\" > \"${manihits}\" 2> /dev/null"
want = 1
s = open(p, encoding="utf-8").read()
n = s.count(old)
if n != want:
    sys.exit("mutant i-anchor-not-column-one: anchor occurs %d time(s), want %d -- the script was reworded; RE-DERIVE" % (n, want))
t = s.replace(old, new)
if t == s:
    sys.exit("mutant i-anchor-not-column-one: replacement is a no-op")
open(p, "w", encoding="utf-8").write(t)
r = open(p, encoding="utf-8").read()
if r != t or old in r:
    sys.exit("mutant i-anchor-not-column-one: the mutation did not land in the file")
PY
if git diff --quiet -- "${f}"; then
    echo "mutant i-anchor-not-column-one: git sees no change in ${f} -- the mutation did not take (docs/04 #3)" >&2
    exit 1
fi
echo "mutant i-anchor-not-column-one applied: ${f}"
