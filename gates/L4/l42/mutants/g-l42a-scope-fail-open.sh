#!/usr/bin/env sh
# MUTANT (G-L4.2a, negative half) — the Grant FAILS OPEN on data scopes.
#
# docs/04 #13, and the direction that matters most for L2.2: MayTouch returns true for ANY scope, so
# a pack may touch data its manifest never declared. This is the fail-open twin of the missing
# CorpusWrite const — the const's absence stops corpus-write being NAMED, but a fail-open MayTouch
# would grant every scope a pack asked for and more. Allows is untouched (a separate code path), so
# the gate reaches its scope check: g.MayTouch(plugin.RecordAppend) — undeclared — now returns true.
# TestGL42a_GrantFailsClosed must go RED.
#
# Distinct from g-l42a-cap-fail-open: a fail-open bug can live in one predicate and not the other,
# so each is mutated independently. Verified against CODE. Explicit if/then.
set -eu

perl -pi -e 's/MayTouch\(s DataScope\) bool \{ return g\.scopes\[s\] \}/MayTouch(s DataScope) bool { return true }/' services/plugin/grant.go

if ! grep -q 'MayTouch(s DataScope) bool { return true }' services/plugin/grant.go; then
    echo "g-l42a-scope-fail-open: MayTouch was not forced open — mutation did not apply" >&2
    exit 1
fi
exit 0
