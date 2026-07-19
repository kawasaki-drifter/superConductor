#!/usr/bin/env sh
# MUTANT (G-L5a) — the app-facing surface reports NOTHING. The status capability emits an empty
# object `{}` instead of the appliance's real capability map. The appliance always has at least
# its own status capability (gates/D0/CONTRACT.md); an empty status is a surface the chrome would
# render as a blank rather than a state. G-L5a must go RED on the len==0 check.
set -eu

perl -pi -e 's{return json\.Marshal\(reg\.Status\(\)\)}{return json.Marshal(map[string]string{})}' cmd/scd/main.go

# Verify against CODE: the empty-object marshal must now be present.
if ! grep -qF 'json.Marshal(map[string]string{})' cmd/scd/main.go; then
    echo "g-l5a-empty-status: mutation did not apply" >&2
    exit 1
fi
