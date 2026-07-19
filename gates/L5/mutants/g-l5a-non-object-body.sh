#!/usr/bin/env sh
# MUTANT (G-L5a) — the app-facing body drifts off the documented shape. The status capability
# emits a JSON ARRAY instead of the capability-name -> state OBJECT the chrome decodes. This is
# L5's disease in miniature: the surface answers 200 but in a shape the app cannot parse. G-L5a
# must go RED when json.Unmarshal into map[string]string fails.
#
# reg.Status() is no longer called, but reg is still used (Register/Invoke) so this compiles.
set -eu

perl -pi -e 's{return json\.Marshal\(reg\.Status\(\)\)}{return json.Marshal([]string{"status"})}' cmd/scd/main.go

# Verify against CODE: the array marshal must now be present.
if ! grep -qF 'json.Marshal([]string{"status"})' cmd/scd/main.go; then
    echo "g-l5a-non-object-body: mutation did not apply" >&2
    exit 1
fi
