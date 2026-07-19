#!/usr/bin/env sh
# MUTANT (G-L4.2a, POSITIVE half) — newGrant never copies the declaration: the Grant denies EVERYTHING.
#
# G-L4.2a's negative half (fail-open, the two mutants above) is satisfied VACUOUSLY by a Grant that
# denies every capability and scope — a predicate that always says "no" trivially never fails open.
# This mutant IS that Grant: newGrant drops the two loops that copy m.caps / m.scopes into the sets,
# so every Allows/MayTouch returns false, INCLUDING a declared capability. That is why the positive
# checks in the gate (g.Allows(router.Reason), g.MayTouch(plugin.CorpusRead)) are load-bearing:
# without them, deny-all would pass. A real slip: newGrant forgets to populate from the manifest.
# TestGL42a_GrantFailsClosed must go RED at the FIRST check (a declared capability is denied).
#
# Verified against CODE: the population loops are gone. Explicit if/then.
set -eu

perl -0pi -e 's/\tfor _, c := range m\.caps \{\n\t\tg\.caps\[c\] = true\n\t\}\n\tfor _, s := range m\.scopes \{\n\t\tg\.scopes\[s\] = true\n\t\}\n//s' services/plugin/grant.go

if grep -q 'g.caps\[c\] = true' services/plugin/grant.go; then
    echo "g-l42a-grant-deny-all: newGrant still populates the sets — mutation did not apply" >&2
    exit 1
fi
exit 0
