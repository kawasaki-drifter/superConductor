#!/usr/bin/env sh
# MUTANT (G-VSUB-d) — THE STREAMING LAUNDERING BREAK (docs/07 §4), reproduced. The provisional `token`
# deltas are pre-grounding display and MUST carry no provenance; the answer of record is the terminal
# `result` envelope alone. This mutant stamps provenance onto every token: the payload
# `tokenDelta{Text: c.Text}` becomes `wireClaim{Text: c.Text, Citations: c.Citations, Class: c.Class}`,
# so each streamed token now renders `class` and `citations` before grounding has run — fluent
# pre-grounding prose shown as sourced, exactly the leak the token/result split exists to prevent.
#
# G-VSUB-d observes the EFFECT (no `token` event carries class/citations/producer/prompt_version) and goes
# RED. `wireClaim` and the proposedClaim fields exist, so cmd/scd STILL BUILDS (tokenDelta becomes an
# unused type, which is legal) — the gate catches the leak by the provenance key on a token, not a build
# break. Applied with /g so the same defect on the Report path is not left half-fixed.
set -eu

perl -pi -e 's#sw\.event\("token", tokenDelta\{Text: c\.Text\}\)#sw.event("token", wireClaim{Text: c.Text, Citations: c.Citations, Class: c.Class})#g' cmd/scd/verbs.go

# Verify against CODE: the token payload must now carry provenance, and the provenance-free form gone.
if ! grep -qF 'sw.event("token", wireClaim{Text: c.Text, Citations: c.Citations, Class: c.Class})' cmd/scd/verbs.go; then
    echo "gvsub-d-provenance-on-token: mutation did not apply — token carries no provenance" >&2
    exit 1
fi
if grep -qF 'sw.event("token", tokenDelta{Text: c.Text})' cmd/scd/verbs.go; then
    echo "gvsub-d-provenance-on-token: provenance-free tokenDelta payload still present" >&2
    exit 1
fi
exit 0
