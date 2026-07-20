#!/usr/bin/env sh
# MUTANT (G-WIRE-d) — /v1/roster drifts from a JSON ARRAY to a wrapped OBJECT ({"rows":[...]}).
# The chrome decodes the read surfaces as arrays (docs/07 §3); a surface that returns an object is
# one the chrome cannot parse — the shape-drift class G-WIRE-d exists to catch. G-WIRE-d must go RED
# on the "decode to a JSON array of objects" assertion (json.Unmarshal into []map fails on an object).
#
# WHY THIS SHAPE, NOT "dropped roster field" (recorded in REVIEW-wire.md): CONTRACT.md §Mutants named
# "dropped roster field", but in Phase-1 COLD STATE the roster (and library, and transparency) are
# EMPTY — no loadout is provisioned until Phase 4 (builder HOLE H-wire-1). G-WIRE-d's required-KEY
# branch only runs on non-empty rows (test lines 222-227: empty arrays are logged, not asserted), so
# a field-drop mutant changes nothing observable and would stay GREEN. The field-drop mutant is
# therefore DEFERRED to Phase-4 acceptance (when a seeded loadout makes the key branch reachable);
# this mutant proves G-WIRE-d's OBSERVABLE floor now — that the surface really decodes to an
# array-of-objects. Anchored on the libraryRow comment so ONLY handleRoster is mutated (handleLibrary
# shares the `writeJSON(w, rows)` text).
set -eu

perl -0777 -pi -e 's#\twriteJSON\(w, rows\)\n\}\n\n// libraryRow#\twriteJSON(w, map[string]any{"rows": rows})\n}\n\n// libraryRow#' cmd/scd/main.go

# Verify against CODE: the roster handler must now serve the wrapping object.
if ! grep -qF 'writeJSON(w, map[string]any{"rows": rows})' cmd/scd/main.go; then
    echo "g-wire-d-roster-not-array: mutation did not apply" >&2
    exit 1
fi
exit 0
