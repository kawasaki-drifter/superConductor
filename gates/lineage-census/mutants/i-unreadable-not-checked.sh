#!/usr/bin/env sh
# MUTANT i-unreadable-not-checked (gates/lineage-census, G-LIN-i, CONTRACT.md §9): the readability check on
# the attestation manifest is dropped. An unreadable ops/conductor/MBOM-ATTESTATION.md (chmod'd, a
# permissions bug) no longer CANNOT ANSWERs -- `grep` on an unreadable file just reads nothing, so every
# binding silently reports `un-attested=0` as if the ledger had attested it, exactly the false-clean §9
# forbids.
#
# Mutates scripts/lineage.sh. Runs from the repo root. The anchor must occur exactly 1 time(s) -- if the
# script was reworded the mutant refuses (RE-DERIVE it, never re-point it) -- and the result is verified
# against the FILE and against `git diff`, never against a comment.
set -eu
f="scripts/lineage.sh"
if [ ! -f "${f}" ]; then
    echo "mutant i-unreadable-not-checked: ${f} is missing" >&2
    exit 1
fi
python3 - "${f}" <<'PY'
import sys
p = sys.argv[1]
old = '''    if [ ! -r "${manifest_rel}" ]; then
        cannot "the attestation manifest ${manifest_rel} exists but is not readable — a binding's attested status cannot be known if the ledger that would say so cannot be read"
    fi
'''
new = ""
want = 1
s = open(p, encoding="utf-8").read()
n = s.count(old)
if n != want:
    sys.exit("mutant i-unreadable-not-checked: anchor occurs %d time(s), want %d -- the script was reworded; RE-DERIVE" % (n, want))
t = s.replace(old, new)
if t == s:
    sys.exit("mutant i-unreadable-not-checked: replacement is a no-op")
open(p, "w", encoding="utf-8").write(t)
r = open(p, encoding="utf-8").read()
if r != t or old in r:
    sys.exit("mutant i-unreadable-not-checked: the mutation did not land in the file")
PY
if git diff --quiet -- "${f}"; then
    echo "mutant i-unreadable-not-checked: git sees no change in ${f} -- the mutation did not take (docs/04 #3)" >&2
    exit 1
fi
echo "mutant i-unreadable-not-checked applied: ${f}"
