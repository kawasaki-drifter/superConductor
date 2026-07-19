#!/usr/bin/env sh
# MUTANT (G1.1g) — a field-override path for the roster appears on *Router.
#
# The roster is provisioning-time only; changing a tier requires re-provisioning by the team that
# owns the appliance (docs/02 L5.4). An override done any other way CORRUPTS the provenance rather
# than recording it. This injects the exact forbidden thing: a `SetEntryTier` mutator that rewrites
# a live entry's Tier in the field — the "let ops bump a tier without a re-provision" convenience.
# TestG11g_NoFieldOverrideOfTheRoster must go RED.
#
# It compiles and mutates real state — a genuine shippable defect. Verified against CODE: the
# injected mutator is present. Explicit if/then.
set -eu

cat >> services/router/router.go <<'GO'

// injected by mutant g11g
func (r *Router) SetEntryTier(name string, t Tier) {
	for i := range r.entries {
		if r.entries[i].Name == name {
			r.entries[i].Tier = t
		}
	}
}
GO

if ! grep -qE 'func \(r \*Router\) SetEntryTier\(' services/router/router.go; then
    echo "g11g: the roster-override mutator was not injected — mutation did not apply" >&2
    exit 1
fi
exit 0
