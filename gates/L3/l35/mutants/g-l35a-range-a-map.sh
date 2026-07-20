#!/usr/bin/env sh
# MUTANT (G-L3.5a) — the ranked list is BUILT BY RANGING A GO MAP, so its order is randomized per call.
#
# This is the exact defect that killed v1's broker (docs/01 §2.4, §4.1): a record set collected into a
# map[id]env and then emitted by ranging that map. The deterministic sort still runs, but its result is
# thrown away — the emitted order follows Go's randomized map-iteration seed, so the SAME input yields a
# DIFFERENT order on the next call. A real bug someone could ship (dedupe-into-a-map is a natural reflex).
# G-L3.5a (reproducible order across 16 calls on identical input) must go RED.
#
# Verified against CODE: keyed on the emit loop that writes `out[i] = Surfaced{...}` in salience.go —
# not on any comment or on the docstring's mention of "map" (a comment is not evidence, docs/04 #5).
set -eu

perl -0777 -pi -e 's/\tout := make\(\[\]Surfaced, len\(ranked\)\)\n\tfor i, e := range ranked \{\n\t\tout\[i\] = Surfaced\{Entry: e, Why: whySurfaced\(now, e\)\}\n\t\}\n\treturn out/\tm := make(map[string]envelope.Envelope, len(ranked)) \/\/ MUTANT g-l35a\n\tfor _, e := range ranked {\n\t\tm[e.ID] = e\n\t}\n\tout := make([]Surfaced, 0, len(m))\n\tfor _, e := range m { \/\/ MUTANT g-l35a: range a Go map — randomized iteration order\n\t\tout = append(out, Surfaced{Entry: e, Why: whySurfaced(now, e)})\n\t}\n\treturn out/' services/agent/salience.go

if grep -qF 'out[i] = Surfaced{Entry: e, Why: whySurfaced(now, e)}' services/agent/salience.go; then
    echo "g-l35a: the deterministic sorted-emit loop is still present — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'for _, e := range m { // MUTANT g-l35a' services/agent/salience.go; then
    echo "g-l35a: the map-range emit was not written — mutation did not apply" >&2
    exit 1
fi
exit 0
